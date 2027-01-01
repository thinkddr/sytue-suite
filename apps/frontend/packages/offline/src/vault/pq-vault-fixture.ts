/* SPDX-License-Identifier: Apache-2.0 */
/**
 * La bóveda post-cuántica de mentira para las pruebas: un núcleo que «sella» en
 * JSON (sin criptografía real) y un servidor en memoria con las reglas de
 * services/drive que importan al cliente (versión, vaciado con lo visto, marca de
 * copia, publicación idempotente por transacción). Solo datos artificiales.
 */
// Es el doble de las pruebas, sacado de pq-vault.test.ts tal cual: sus `async` sin
// `await` y los cuerpos de `fetch` que lee como texto son lo que imita.
// oxlint-disable typescript/require-await, typescript/no-base-to-string
import { createHash } from 'node:crypto';
import { sessionOwnerHeader } from '@sytue/config/session-owner';
import type { PqcEnvelope, PqcRuntime } from '../pqc/runtime.js';
import {
  pqVaultProfile,
  type PqVaultSecret,
  type PqVaultWrapper,
} from '../matrix/unlock-bridge.js';
import type { PqVaultBridgePort, PqVaultCopyMarker } from './pq-vault.js';
export const encoder = new TextEncoder();
export const decoder = new TextDecoder('utf-8', { fatal: true });

/** Lo que cabe en un mensaje y lo que lleva cada fragmento de uno que no cabe. */
const messageBytes = 40 << 10;
const fragmentBytes = 16 << 10;

export function createMockCore(): PqcRuntime {
  let seq = 0;
  let closed = false;
  const identities = new Map<string, { key_id: string; recipient: string }>();
  /** Un sobre de mentira para `recipient`, y lo que lleva dentro si es para esa identidad. */
  const seal = (request: Record<string, unknown>, value: unknown): PqcEnvelope => {
    const found = [...identities.values()].find((v) => v.recipient === request.recipient);
    if (!found) throw new Error('unknown_recipient');
    return {
      v: 1,
      profile: pqVaultProfile,
      key_id: found.key_id,
      ciphertext: encoder.encode(JSON.stringify(value)),
    };
  };
  const unseal = (request: Record<string, unknown>): Record<string, unknown> => {
    const info = identities.get(decoder.decode(request.identity as Uint8Array));
    const env = request.envelope as PqcEnvelope;
    if (!info || info.key_id !== env.key_id) throw new Error('wrong_key');
    const parsed = JSON.parse(decoder.decode(env.ciphertext)) as Record<string, unknown>;
    if (parsed.room !== request.room) throw new Error('wrong_room');
    return parsed;
  };

  return {
    invoke: async <T>(request: Record<string, unknown>): Promise<T> => {
      if (closed) throw new DOMException('Aborted', 'AbortError');
      const op = request.operation as string;
      if (op === 'identity.create') {
        seq++;
        const idText = `AGE-SECRET-KEY-PQ-MOCK-${seq}`;
        const key_id = `key-${seq}`.padEnd(64, '0');
        const recipient = `age1pq1mockrecipient${seq}`;
        identities.set(idText, { key_id, recipient });
        return {
          profile: pqVaultProfile,
          key_id,
          recipient,
          identity: encoder.encode(idText),
        } as T;
      }
      if (op === 'identity.public') {
        const idText = decoder.decode(request.identity as Uint8Array);
        const info = identities.get(idText);
        if (!info) throw new Error('unknown_identity');
        return { profile: pqVaultProfile, ...info } as T;
      }
      if (op === 'storage.seal') {
        const recipient = request.recipient as string;
        const found = [...identities.values()].find((v) => v.recipient === recipient);
        if (!found) throw new Error('unknown_recipient');
        // Con su aleatoriedad, como el de verdad: el mismo registro sellado dos veces
        // da dos cifrados distintos (de ahí el 409 de un `transaction_id` repetido).
        const payload = JSON.stringify({
          room: request.room,
          record: Buffer.from(request.record as Uint8Array).toString('base64'),
          proof: Buffer.from(request.proof as Uint8Array).toString('base64'),
          nonce: crypto.randomUUID(),
        });
        const env: PqcEnvelope = {
          v: 1,
          profile: pqVaultProfile,
          key_id: found.key_id,
          ciphertext: encoder.encode(payload),
        };
        return env as T;
      }
      if (op === 'storage.message.fits') {
        const env = request.envelope as PqcEnvelope;
        return (Math.ceil(env.ciphertext.length / 3) * 4 + 512 <= messageBytes) as T;
      }
      if (op === 'storage.record.encode') {
        const payload = (request.record as Uint8Array).slice();
        return {
          payload,
          digest: createHash('sha256').update(payload).digest('hex'),
          count: Math.ceil(payload.length / fragmentBytes),
          fragment_bytes: fragmentBytes,
        } as T;
      }
      if (op === 'storage.record.decode') return (request.payload as Uint8Array).slice() as T;
      if (op === 'storage.fragment.seal')
        return seal(request, {
          room: request.room,
          at: [request.digest, request.index, request.count],
          part: Buffer.from(request.payload as Uint8Array).toString('base64'),
        }) as T;
      if (op === 'storage.fragment.open') {
        const parsed = unseal(request);
        if (
          JSON.stringify(parsed.at) !==
          JSON.stringify([request.digest, request.index, request.count])
        )
          throw new Error('wrong_fragment');
        return new Uint8Array(Buffer.from(String(parsed.part), 'base64')) as T;
      }
      if (op === 'storage.fragment.root.seal') {
        const root = request.root as { proof: Uint8Array };
        return seal(request, {
          room: request.room,
          root: { ...root, proof: Buffer.from(root.proof).toString('base64') },
        }) as T;
      }
      if (op === 'storage.fragment.root.open') {
        const root = unseal(request).root as { proof: string };
        return { ...root, proof: new Uint8Array(Buffer.from(root.proof, 'base64')) } as T;
      }
      if (op === 'storage.fragment.assemble')
        return new Uint8Array(Buffer.concat(request.parts as Uint8Array[])) as T;
      if (op === 'storage.message.encode') {
        const env = request.envelope as PqcEnvelope;
        const wire = {
          msgtype: 'm.text',
          body: '',
          'org.sytue.storage_pq': {
            v: 1,
            kind: request.kind,
            profile: env.profile,
            key_id: env.key_id,
            ciphertext: Buffer.from(env.ciphertext).toString('base64'),
          },
        };
        return encoder.encode(JSON.stringify(wire)) as T;
      }
      if (op === 'storage.message.decode') {
        const wire = JSON.parse(decoder.decode(request.message as Uint8Array)) as Record<
          string,
          unknown
        >;
        const pq = wire['org.sytue.storage_pq'] as Record<string, unknown> | undefined;
        if (!pq) return { found: false } as T;
        return {
          found: true,
          kind: pq.kind,
          envelope: {
            v: 1,
            profile: pq.profile,
            key_id: pq.key_id,
            ciphertext: new Uint8Array(Buffer.from(String(pq.ciphertext), 'base64')),
          },
        } as T;
      }
      if (op === 'storage.open') {
        const idText = decoder.decode(request.identity as Uint8Array);
        const info = identities.get(idText);
        const env = request.envelope as PqcEnvelope;
        if (!info || info.key_id !== env.key_id) throw new Error('wrong_key');
        const parsed = JSON.parse(decoder.decode(env.ciphertext)) as {
          room: string;
          record: string;
          proof: string;
        };
        if (parsed.room !== request.room) throw new Error('wrong_room');
        return {
          record: new Uint8Array(Buffer.from(parsed.record, 'base64')),
          proof: new Uint8Array(Buffer.from(parsed.proof, 'base64')),
        } as T;
      }
      throw new Error(`unexpected_op:${op}`);
    },
    close: () => {
      closed = true;
    },
    closeAndDrain: async () => {
      closed = true;
    },
  } as unknown as PqcRuntime;
}

/** El cuerpo de `POST …/erase`, tal como lo manda el cliente. */
export interface HarnessErase {
  vault_id: string;
  version: number;
  commits: { transaction_id: string; payload: Record<string, unknown> }[];
  records: string[];
  blobs: string[];
  source?: { kind: string; id: string }[];
}

export function createHarness(
  options: {
    disabled?: boolean;
    bridgeMode?: 'ok' | 'signin' | 'wrong';
    product?: 'drive' | 'mail' | 'notes';
  } = {},
) {
  let vaultId = '';
  let activeKeyId = '';
  let wrappers: PqVaultWrapper[] = [];
  // Como services/drive: la versión sube con cada registro y cada vaciado, y la
  // marca de copia de otro dispositivo bloquea publicar y vaciar.
  let version = 0;
  let copy: PqVaultCopyMarker | null = null;
  let beforeReset: (() => void) | null = null;
  // La fuente privada de Drive, como `drive_private_storage_states`: `null` es que ya
  // está en `legacy`. Vaciar con `release` la suelta en el mismo paso solo si sigue en
  // la época que se vio (D17); las épocas soltadas así quedan en `releases`.
  let sourceEpoch: string | null = null;
  let releaseNeedsReauth = false;
  // Un servicio anterior a D17: no conoce `release` y lo rechaza al leer el cuerpo.
  let releaseUnknown = false;
  // Una fusión tiene cerrada la organización: soltar no entra (503
  // `private_storage_admission_closed`, soltarfuente.ErrorDeSoltar) y no se toca nada.
  let releaseMerging = false;
  // La organización en plena fusión, para todo: services/drive contesta el mismo 503 a
  // cualquier escritura en la bóveda (un registro, las claves, la marca de copia), no
  // solo al soltar. Leer sigue funcionando.
  let admissionClosed = false;
  const releases: string[] = [];
  const merging = () =>
    Response.json(
      {
        error: {
          code: 'private_storage_admission_closed',
          message: 'The organisation is being merged; try again later.',
        },
      },
      { status: 503 },
    );
  const conflict = (code: string) =>
    Response.json({ error: { code, message: code } }, { status: 409 });
  const wrappedSecrets = new Map<string, PqVaultSecret>();
  // El `seq` crece siempre: tras eliminar registros no se repite ninguno.
  let sequence = 0;
  // Eliminar definitivamente: lo que se pidió, y lo que el servicio contesta si no es un sí.
  const erases: HarnessErase[] = [];
  let eraseAnswer: (() => Response) | null = null;
  const records: Array<{
    event_id: string;
    vault_id: string;
    seq: number;
    tx: string;
    payload: Record<string, unknown>;
  }> = [];

  const bridge: PqVaultBridgePort = {
    wrap: async (_opts, req) => {
      if (options.bridgeMode === 'signin') return { ok: false, error: 'signin' };
      const ct = Buffer.from(JSON.stringify(req.secret)).toString('base64');
      wrappedSecrets.set(ct, req.secret);
      const wrapper: PqVaultWrapper = {
        v: 1,
        kind: 'sytue-id',
        profile: pqVaultProfile,
        key_id: req.keyID,
        recipient: req.recipient,
        kdf: { alg: 'sytue-id-unlock-hkdf-sha256', hint: 'hint-1' },
        nonce: 'YWJjZGVmZ2hpamts',
        ciphertext: ct,
      };
      return { ok: true, wrapper };
    },
    unwrap: async (_opts, req) => {
      if (options.bridgeMode === 'signin') return { ok: false, error: 'signin' };
      if (options.bridgeMode === 'wrong') return { ok: false, error: 'wrong' };
      for (const w of req.wrappers) {
        const secret = wrappedSecrets.get(w.ciphertext);
        if (secret) {
          return {
            ok: true,
            secret,
            keyID: w.key_id,
            recipient: w.recipient,
            profile: pqVaultProfile,
          };
        }
      }
      return { ok: false, error: 'wrong' };
    },
  };

  // Tan estricto como el `fetch` del navegador: llamado como método de otro objeto
  // (`this.fetchImpl(...)`) lanza «Illegal invocation». Bun no lo hace, y por eso
  // las pruebas no vieron que la bóveda guardaba `fetch` sin atar y lo llamaba así:
  // en el navegador Mail y Drive se quedaban en `prepare/network`.
  const fetchImpl = async function (
    this: unknown,
    input: RequestInfo | URL,
    init?: RequestInit,
  ): Promise<Response> {
    if (this !== undefined && this !== globalThis)
      throw new TypeError("Failed to execute 'fetch' on 'Window': Illegal invocation");
    const url = new URL(String(input), 'https://drive.sytue.eu');
    const method = init?.method ?? 'GET';
    if (url.pathname === '/drive/api/pq-vault/bootstrap') {
      if (options.disabled) return Response.json({ cifrado: 'desactivado' });
      return Response.json({
        actor: 'user-1',
        tenant: 'acme',
        product: options.product ?? 'drive',
        id_origin: 'https://id.sytue.eu',
        encryption: pqVaultProfile,
      });
    }
    if (url.pathname === '/drive/api/pq-vault/keys' && method === 'GET') {
      const top = records.at(-1);
      return Response.json({
        vault_id: vaultId,
        active_key_id: activeKeyId,
        keys: wrappers,
        version,
        ...(top ? { head_seq: top.seq, head_event_id: top.event_id } : {}),
        ...(copy ? { copy } : {}),
      });
    }
    if (url.pathname === '/drive/api/pq-vault/copy' && method === 'DELETE') {
      const id = url.searchParams.get('id');
      if (copy && copy.id !== id) return conflict('pq_vault_changed');
      if (admissionClosed) return merging();
      copy = null;
      return Response.json({ vault_id: vaultId, active_key_id: activeKeyId, keys: wrappers });
    }
    if (url.pathname === '/drive/api/pq-vault/keys' && method === 'PUT') {
      const body = JSON.parse(String(init?.body)) as {
        wrapper: PqVaultWrapper;
        set_active?: boolean;
        reset?: boolean;
        expect?: { vault_id: string; version: number };
        release?: { epoch: string; discard_private_writes?: boolean };
      };
      if (body.release && releaseUnknown)
        return Response.json(
          { error: { code: 'bad_request', message: 'Invalid request.' } },
          { status: 400 },
        );
      if (body.release && (!body.reset || !body.expect || !body.release.discard_private_writes))
        return new Response(null, { status: 400 });
      // Como el BFF: soltar va atado a la sesión comprobada.
      if (body.release && !new Headers(init?.headers).has(sessionOwnerHeader))
        return conflict('private_storage_session_required');
      // Como `soltarfuente.Autorizar`: la identificación reciente se pide antes de abrir
      // la transacción, así que un 401 no toca ni la bóveda ni la fuente.
      if (body.release && releaseNeedsReauth)
        return Response.json(
          { error: { code: 'insufficient_user_authentication', message: 'reauth' } },
          { status: 401 },
        );
      if (body.reset) {
        if (!body.expect) return new Response(null, { status: 400 });
        const hook = beforeReset;
        beforeReset = null;
        hook?.();
        if (body.expect.vault_id !== vaultId || body.expect.version !== version)
          return conflict('pq_vault_changed');
        if (copy?.active) return conflict('pq_vault_copy_in_progress');
        if (admissionClosed) return merging();
        if (body.release) {
          if (releaseMerging) return merging();
          if (body.release.epoch !== sourceEpoch) return conflict('private_storage_release_stale');
          sourceEpoch = null;
          releases.push(body.release.epoch);
        }
        version++;
      } else if (admissionClosed) return merging();
      if (!vaultId || body.reset) {
        vaultId = `!pq_${Math.random().toString(16).slice(2, 10)}`;
        wrappers = [];
        records.length = 0;
      }
      wrappers.push(body.wrapper);
      if (body.set_active) activeKeyId = body.wrapper.key_id;
      return Response.json({ vault_id: vaultId, active_key_id: activeKeyId, keys: wrappers });
    }
    if (url.pathname === '/drive/api/pq-vault/erase' && method === 'POST') {
      const body = JSON.parse(String(init?.body)) as HarnessErase;
      if (eraseAnswer) return eraseAnswer();
      if (body.vault_id !== vaultId || body.version !== version)
        return conflict('pq_vault_changed');
      if (copy?.active) return conflict('pq_vault_copy_in_progress');
      if (admissionClosed) return merging();
      const added = body.commits.map((commit) => ({
        event_id: `$pqe_${++sequence}`,
        vault_id: vaultId,
        seq: sequence,
        tx: commit.transaction_id,
        payload: commit.payload,
      }));
      const before = records.length;
      const kept = records.filter((r) => !body.records.includes(r.event_id));
      records.splice(0, records.length, ...kept, ...added);
      version++;
      erases.push(body);
      return Response.json({
        version,
        commits: added.map(({ tx: _tx, ...record }) => record),
        records: before - kept.length,
        blobs: body.blobs.length,
      });
    }
    if (url.pathname === '/drive/api/pq-vault/records' && method === 'POST') {
      const body = JSON.parse(String(init?.body)) as {
        vault_id: string;
        transaction_id: string;
        payload: Record<string, unknown>;
      };
      if (copy?.active) return conflict('pq_vault_copy_in_progress');
      if (admissionClosed) return merging();
      const existing = records.find(
        (r) => r.vault_id === body.vault_id && r.tx === body.transaction_id,
      );
      if (existing) {
        // Como `services/drive`: el mismo `transaction_id` solo vale con el MISMO cuerpo;
        // el mismo registro cifrado otra vez por otro cliente es un 409 `conflict`.
        if (JSON.stringify(existing.payload) !== JSON.stringify(body.payload))
          return conflict('conflict');
        return Response.json({
          event_id: existing.event_id,
          vault_id: existing.vault_id,
          seq: existing.seq,
          payload: existing.payload,
        });
      }
      const seq = ++sequence;
      version++;
      const entry = {
        event_id: `$pqe_${seq}`,
        vault_id: body.vault_id,
        seq,
        tx: body.transaction_id,
        payload: body.payload,
      };
      records.push(entry);
      return Response.json({
        event_id: entry.event_id,
        vault_id: entry.vault_id,
        seq: entry.seq,
        payload: entry.payload,
      });
    }
    if (url.pathname === '/drive/api/pq-vault/records' && method === 'GET') {
      const vid = url.searchParams.get('vault_id');
      // Con `transaction_id`, como el servicio: solo el registro de esa transacción.
      const tx = url.searchParams.get('transaction_id');
      // Como `ListPQVaultRecords`: de más nuevo a más viejo, 50 por defecto y 100 como
      // mucho, con el `seq` del último como cursor si queda más. Antes devolvía todo de
      // una vez, y lo que cuesta recorrer una bóveda grande no se veía en las pruebas.
      const cursor = url.searchParams.get('cursor');
      const minSeqText = url.searchParams.get('min_seq');
      const limitText = url.searchParams.get('limit');
      const before = cursor === null ? Infinity : Number(cursor);
      const minSeq = minSeqText === null ? 0 : Number(minSeqText);
      const limit = limitText === null ? 50 : Number(limitText);
      if (
        tx === null &&
        ((cursor !== null && (!/^[0-9]+$/u.test(cursor) || before <= 0)) ||
          (minSeqText !== null && (!/^[0-9]+$/u.test(minSeqText) || minSeq <= 0)) ||
          !Number.isInteger(limit) ||
          limit < 1 ||
          limit > 100)
      )
        return Response.json({ error: { code: 'bad_request' } }, { status: 400 });
      const found = records
        .filter((r) => r.vault_id === vid && (tx === null || r.tx === tx))
        .filter((r) => tx !== null || (r.seq < before && r.seq >= minSeq))
        .reverse()
        .map((r) => ({
          event_id: r.event_id,
          vault_id: r.vault_id,
          seq: r.seq,
          payload: r.payload,
        }));
      if (tx !== null) return Response.json({ entries: found });
      const entries = found.slice(0, limit);
      return Response.json({
        entries,
        ...(found.length > limit ? { next_cursor: String(entries[entries.length - 1]!.seq) } : {}),
        ...(cursor === null && version > 0 ? { version } : {}),
      });
    }
    if (url.pathname.startsWith('/drive/api/pq-vault/records/') && method === 'GET') {
      // Como en producción: Astro descodifica la ruta con `decodeURI`, que no toca
      // `%24`, y el BFF de entonces no reconocía `records/%24pqe_…`.
      if (url.pathname.includes('%24'))
        return Response.json({ error: 'pq_vault_not_found' }, { status: 404 });
      const eid = decodeURIComponent(url.pathname.slice('/drive/api/pq-vault/records/'.length));
      const found = records.find((r) => r.event_id === eid);
      if (!found) return new Response(null, { status: 404 });
      return Response.json({
        event_id: found.event_id,
        vault_id: found.vault_id,
        seq: found.seq,
        payload: found.payload,
      });
    }
    return new Response(null, { status: 404 });
  } as unknown as typeof fetch;

  return {
    bridge,
    fetchImpl,
    records,
    getWrappers: () => wrappers,
    // Simula que la clave de desbloqueo con la que se envolvió ya no es la de este navegador.
    forgetUnlockKey: () => wrappedSecrets.clear(),
    // Otro cliente publica (el recibo de una importación, por ejemplo).
    appendOther: () => {
      version++;
      sequence++;
      records.push({
        event_id: `$pqe_otro_${sequence}`,
        vault_id: vaultId,
        seq: sequence,
        tx: `otro-${sequence}`,
        payload: {},
      });
    },
    setBeforeReset: (hook: () => void) => {
      beforeReset = hook;
    },
    setCopy: (value: PqVaultCopyMarker | null) => {
      copy = value;
    },
    getCopy: () => copy,
    // La fuente privada (D17): congelarla en una época, pedir identificarse para
    // soltarla, y qué épocas se soltaron al vaciar.
    setSourceEpoch: (epoch: string | null) => {
      sourceEpoch = epoch;
    },
    getSourceEpoch: () => sourceEpoch,
    setReleaseNeedsReauth: (value: boolean) => {
      releaseNeedsReauth = value;
    },
    setReleaseUnknown: (value: boolean) => {
      releaseUnknown = value;
    },
    setReleaseMerging: (value: boolean) => {
      releaseMerging = value;
    },
    setAdmissionClosed: (value: boolean) => {
      admissionClosed = value;
    },
    releases,
    erases,
    setEraseAnswer: (answer: (() => Response) | null) => {
      eraseAnswer = answer;
    },
  };
}
