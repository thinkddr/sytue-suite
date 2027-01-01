/* SPDX-License-Identifier: Apache-2.0 */
/**
 * El espejo local de los registros de una bóveda (ADR 0086).
 *
 * POR QUÉ. Cada operación de un repositorio privado (listar un buzón, abrir una
 * carpeta) recorre el historial ENTERO de su bóveda: así se construye el catálogo. En
 * Matrix eso salía del almacén local del SDK. La bóveda no tenía ninguno: pedía cada
 * página al servidor y descifraba cada registro (ML-KEM + X25519 en el núcleo) en cada
 * recorrido, y después leía cada documento con una petición propia. Con la cuenta de
 * auditoría, Mail tardaba 15 minutos en abrir; con un buzón de verdad no abría.
 *
 * QUÉ SE APROVECHA. En `services/drive`, los registros de una bóveda no cambian nunca
 * y solo se añaden, en serie (la fila de la bóveda se bloquea al publicar), con un
 * `seq` creciente; el historial se pagina de más nuevo a más viejo con ese `seq` como
 * cursor. Así que lo ya visto vale para siempre: basta pedir la cabeza para saber qué
 * hay de nuevo.
 *
 * QUÉ GUARDA. Los registros de ÍNDICE ya abiertos y comprobados (su prueba de la
 * bóveda se verifica al entrar aquí, una vez) y, con tope, los pequeños que no lo
 * son; en memoria y, si hay almacén, en el almacén cifrado del dispositivo:
 * AES-256-GCM con una clave no exportable, atado a la cuenta y a la bóveda, y borrado
 * al cerrar sesión, como el resto de lo que la suite guarda en el equipo. Al servidor
 * no va nada nuevo.
 *
 * POR QUÉ NO TODO. El catálogo es lo único que recorre el historial, y de cada página
 * se queda con los índices. La primera versión guardaba todos los registros de la
 * bóveda —contenidos, manifiestos, miniaturas—: la memoria de la pestaña (y lo
 * guardado en el equipo) crecía con la bóveda entera, y el gemelo nativo cerraba Drive
 * en iOS (v4.0.12). Ahora el recorrido entrega solo los índices; de lo demás se
 * recuerda lo pequeño (el documento de un mensaje, la ficha de un fichero), que es lo
 * que la app lee justo después de recorrer, hasta un tope; y lo grande, o lo que ya no
 * cabe, queda apuntado solo como visto, para no abrirlo otra vez, y se pide al
 * servidor si hace falta.
 *
 * LO ELIMINADO (`erase`). Al eliminar algo definitivamente, sus registros de contenido
 * dejan de estar en el servidor, y aquí también se olvidan: en memoria, en el
 * dispositivo y en las demás pestañas del mismo sitio. Queda su `seq`, sin nada dentro:
 * el tramo sigue sin huecos y no hay que volver a leer la bóveda. Un registro de índice
 * no se olvida nunca.
 *
 * QUÉ NO HACE. No decide nada del dominio: sirve las mismas páginas que serviría el
 * servidor (mismo corte, mismo cursor, mismos registros saltados). Si lo guardado no
 * enlaza con lo que el servidor dice ahora, se tira y se lee todo otra vez. Un fallo
 * del almacén local nunca impide abrir: se sigue solo con la memoria.
 */
import type { MatrixReference, MatrixStorageScope } from '@sytue/config/matrix';
import {
  decodeStorageRecord,
  StorageRecordError,
  type StorageRecord,
  type StorageRecordEntry,
} from '../matrix/storage.js';

/** Un registro tal como lo da el servidor: cifrado, con su `seq`. */
export interface MirrorRawRecord {
  event_id: string;
  vault_id: string;
  seq: number;
  payload: Record<string, unknown>;
}

export interface MirrorRawPage {
  entries: MirrorRawRecord[];
  next: string | null;
  version?: number | undefined;
}

/** Lo que el espejo usa del almacén cifrado del dispositivo (`EncryptedOfflineValues`). */
export interface MirrorStore {
  read: (id: string) => Promise<Uint8Array | null>;
  readMany?: (ids: readonly string[]) => Promise<Array<Uint8Array | null>>;
  write: (id: string, value: Uint8Array) => Promise<void>;
  delete: (id: string) => Promise<void>;
  listIDs: (maximum?: number, prefix?: string) => Promise<string[]>;
}

/** Estado conocido del servidor recibido en `GET /pq-vault/keys` al abrir la bóveda. */
export interface MirrorServerHead {
  version: number;
  headSeq?: number | undefined;
  headEventId?: string | undefined;
}

export interface VaultRecordMirrorOptions {
  vaultId: string;
  scope: MatrixStorageScope;
  /** Una página del historial del servidor, de más nuevo a más viejo. */
  fetchPage: (cursor: string | null, limit: number, minSeq?: number) => Promise<MirrorRawPage>;
  /**
   * Abre y comprueba un registro. `null` si no lleva un registro propio (un fragmento
   * de otro, o algo que no es de la bóveda): cuenta como recorrido y no se entrega.
   * `sibling` da el contenido cifrado de otro registro de la misma página.
   */
  open: (
    raw: MirrorRawRecord,
    sibling: (eventId: string) => Record<string, unknown> | undefined,
  ) => Promise<StorageRecord | null>;
  store?: MirrorStore | null | undefined;
  /** Versión y cabeza leídas en `GET /keys`, para saltar o acotar el primer recorrido. */
  serverHead?: MirrorServerHead | undefined;
}

interface Entry {
  seq: number;
  id: string;
  record: StorageRecord | null;
}

interface StoredMeta {
  v: 1;
  complete: boolean;
  chunks: string[];
  /** Versión de la bóveda en el servidor cuando el espejo estaba al día. */
  vaultVersion?: number | undefined;
}

interface StoredChunk {
  v: 1;
  e: Array<[number, string, StorageRecord | null]>;
}

/** Lo que se pide al servidor de una vez: el máximo que admite. */
const networkPage = 100;
const metaID = 'meta';
const chunkPrefix = 'c/';
/** Registros por trozo al reescribir lo guardado. */
const compactChunk = 100;
/** Con más trozos pequeños que estos, se reescribe en trozos grandes al cargar. */
const compactAbove = 64;
/**
 * Registros leídos sueltos (fuera del historial) que se recuerdan en memoria, y cuánto
 * ocupan como mucho. Es una ayuda para no pedir dos veces seguidas lo mismo, no una
 * copia de la bóveda: con tope de registros pero no de tamaño, las miniaturas de una
 * carpeta grande se quedaban todas en memoria.
 */
const maxLoose = 4096;
const maxLooseBytes = 8 << 20;
/**
 * Lo que se recuerda del historial sin ser índice: cada uno, hasta este tamaño (el
 * documento de un mensaje o la ficha de un fichero rondan 1 KiB; una miniatura o un
 * manifiesto grande no entran), y entre todos, hasta este total.
 */
const maxContentRecordBytes = 4 << 10;
const maxContentBytes = 32 << 20;
/**
 * Lo que entra por arriba se guarda junto: con estos registros pendientes, o pasado
 * este rato sin más. Durante una importación cada publicación va seguida de un
 * recorrido que trae uno o dos registros nuevos; un trozo (y el índice entero) por
 * cada uno eran miles de escrituras.
 */
const pendingTopLimit = 64;
const pendingTopDelayMs = 1500;
/**
 * Registros de una página que se abren a la vez (`ingest`). El worker del núcleo
 * atiende cada petición por su id, así que mientras uno espera su vuelta, el siguiente
 * ya está en camino. Pocos: cada uno lleva su copia de la clave y su registro en claro.
 */
const openLanes = 8;
/** Lo que vale la cabeza pedida al abrir (`warm`): lo que tarda la app en usarla. */
const warmHeadMs = 5000;

const encoder = new TextEncoder();
const decoder = new TextDecoder('utf-8', { fatal: true });

function copy(record: StorageRecord): StorageRecord {
  return {
    ...record,
    scope: { ...record.scope },
    ...(record.previous ? { previous: [...record.previous] } : {}),
  };
}

export class VaultRecordMirror {
  private readonly vaultId: string;
  private readonly scope: MatrixStorageScope;
  private readonly fetchPage: VaultRecordMirrorOptions['fetchPage'];
  private readonly open: VaultRecordMirrorOptions['open'];
  private store: MirrorStore | null;
  /** El tramo conocido, de más nuevo a más viejo, sin huecos. */
  private run: Entry[] = [];
  /** El tramo llega hasta el primer registro de la bóveda. */
  private complete = false;
  private chunks: string[] = [];
  private readonly byId = new Map<string, StorageRecord>();
  private readonly loose = new Map<string, StorageRecord>();
  private looseBytes = 0;
  /** Lo que ocupan los registros del tramo que no son índice. */
  private contentBytes = 0;
  private loaded: Promise<void> | null = null;
  private queue: Promise<void> = Promise.resolve();
  private counter = 0;
  /** Lo nuevo por arriba que aún no está en el dispositivo, de más nuevo a más viejo. */
  private pendingTop: Entry[] = [];
  private pendingTimer: ReturnType<typeof setTimeout> | undefined;
  /** La cabeza del historial pedida al abrir la bóveda, para el primer recorrido. */
  private head: { page: Promise<MirrorRawPage>; until: number } | null = null;
  /** Estado de versión/cabeza conocido de `GET /keys`, válido UNA vez para el primer recorrido. */
  private seededHead: MirrorServerHead | null = null;
  /** Versión de la bóveda confirmada para el estado actual del tramo. */
  private vaultVersion: number | undefined;
  /** Las demás pestañas con esta bóveda abierta, para olvidar a la vez lo eliminado. */
  private tabs: BroadcastChannel | null = null;

  constructor(options: VaultRecordMirrorOptions) {
    this.vaultId = options.vaultId;
    this.scope = options.scope;
    this.fetchPage = options.fetchPage;
    this.open = options.open;
    this.store = options.store ?? null;
    this.seededHead = options.serverHead ?? null;
    if (typeof BroadcastChannel === 'undefined') return;
    this.tabs = new BroadcastChannel('sytue-pq-vault-erased:' + this.vaultId);
    this.tabs.onmessage = (event: MessageEvent<unknown>) => {
      const ids = event.data;
      if (!Array.isArray(ids) || ids.some((id) => typeof id !== 'string')) return;
      // Quien elimina reescribe lo del dispositivo. Lo que esta pestaña apuntó de él ya no
      // vale: si siguiera escribiendo, devolvería el índice de los trozos viejos.
      this.store = null;
      this.pendingTop = [];
      this.cancelPending();
      this.redact(new Set(ids as string[]));
    };
    // En pruebas y en el servidor, un canal abierto no debe retener el proceso.
    (this.tabs as { unref?: () => void }).unref?.();
  }

  /**
   * Comprueba si el espejo cargado en disco ya coincide con la versión y cabeza
   * anunciadas por `GET /keys`: al subir `version` en toda alta, vaciado y borrado,
   * coincidencia exacta prueba que no hubo cambios desde la última sincronización.
   */
  private matchesSeededHead(seeded: MirrorServerHead | null): boolean {
    if (
      !seeded ||
      !this.complete ||
      this.vaultVersion === undefined ||
      this.vaultVersion !== seeded.version
    )
      return false;
    if (seeded.headSeq === undefined) return false;
    if (seeded.headSeq === 0) return this.run.length === 0 && !seeded.headEventId;
    return (
      this.run.length > 0 &&
      this.run[0]!.seq === seeded.headSeq &&
      this.run[0]!.id === seeded.headEventId
    );
  }

  /**
   * Adelanta el primer recorrido: con estado de `GET /keys`, restaura primero el espejo
   * local y solo pide a la red si cambió la versión o hay registros nuevos (usando
   * `min_seq` para traer solo el delta). Sin estado de cabeza (servidor anterior), pide
   * la primera página a la vez que carga el disco, como antes.
   */
  warm(): void {
    if (this.loaded) return;
    const seeded = this.seededHead;
    if (seeded?.headSeq !== undefined && this.store) {
      void this.serial(async () => {
        await this.load();
        if (this.matchesSeededHead(this.seededHead)) return;
        const minSeq =
          this.run.length > 0 && seeded.headSeq !== undefined && seeded.headSeq > this.run[0]!.seq
            ? this.run[0]!.seq
            : undefined;
        const page = this.page(null, minSeq);
        page.catch(() => {});
        this.head = { page, until: Date.now() + warmHeadMs };
      }).catch(() => {});
      return;
    }
    const page = this.page(null);
    page.catch(() => {});
    this.head = { page, until: Date.now() + warmHeadMs };
    void this.serial(() => this.load()).catch(() => {});
  }

  /** Olvida la cabeza adelantada: este equipo acaba de escribir y ya no es la última. */
  dropWarm(): void {
    this.head = null;
    this.seededHead = null;
    this.vaultVersion = undefined;
  }

  /** La cabeza: la adelantada si aún vale, o la que diga el servidor ahora. */
  private async headPage(minSeq?: number): Promise<MirrorRawPage> {
    const head = this.head;
    this.head = null;
    if (!head || Date.now() > head.until) return this.page(null, minSeq);
    // Si aquella petición falló, se pregunta otra vez: era solo un adelanto.
    return head.page.catch(() => this.page(null, minSeq));
  }

  /** Deja de escuchar a las demás pestañas. */
  close(): void {
    this.head = null;
    this.tabs?.close();
    this.tabs = null;
  }

  /**
   * Si TODOS estos registros están en el historial ya recorrido y ninguno es de índice.
   * Es la última comprobación antes de pedir que se borren: en la duda, no.
   */
  onlyContent(events: readonly string[]): Promise<boolean> {
    return this.serial(() => {
      const wanted = new Set(events);
      let found = 0;
      for (const entry of this.run) {
        if (!wanted.has(entry.id)) continue;
        if (entry.record?.role === 'index') return Promise.resolve(false);
        found++;
      }
      return Promise.resolve(found === wanted.size);
    });
  }

  /** Olvida registros eliminados del servidor, en memoria, en el dispositivo y en las demás pestañas. */
  async erase(events: readonly string[]): Promise<void> {
    if (events.length === 0) return;
    this.tabs?.postMessage([...events]);
    await this.serial(async () => {
      await this.load();
      this.redact(new Set(events));
      await this.rewrite();
    });
  }

  /**
   * Todo lo del dispositivo fuera y otra vez dentro, sin lo eliminado: también se van así
   * los trozos sueltos que dejara otra pestaña.
   */
  private async rewrite(): Promise<void> {
    this.pendingTop = [];
    this.cancelPending();
    this.chunks = [];
    await this.wipe();
    if (this.run.length > 0) await this.persist(this.run, 'top');
  }

  private redact(gone: ReadonlySet<string>): void {
    for (const id of gone) this.dropLoose(id);
    for (const entry of this.run) {
      if (!gone.has(entry.id) || !entry.record || entry.record.role === 'index') continue;
      this.contentBytes -= entry.record.payload.length;
      entry.record = null;
      this.byId.delete(entry.id);
    }
  }

  /** El registro, si ya se vio (en el historial o leído suelto). Una copia. */
  get(eventId: string): StorageRecord | undefined {
    const found = this.byId.get(eventId) ?? this.loose.get(eventId);
    return found ? copy(found) : undefined;
  }

  /** Apunta un registro leído suelto del servidor, ya abierto y comprobado. */
  remember(eventId: string, record: StorageRecord): void {
    if (this.byId.has(eventId)) return;
    const size = record.payload.length;
    if (size > maxLooseBytes) return;
    this.dropLoose(eventId);
    // Los más antiguos salen primero, hasta que quepa.
    while (this.loose.size >= maxLoose || this.looseBytes + size > maxLooseBytes) {
      const oldest = this.loose.keys().next();
      if (oldest.done) break;
      this.dropLoose(oldest.value);
    }
    this.loose.set(eventId, copy(record));
    this.looseBytes += size;
  }

  private dropLoose(eventId: string): void {
    const found = this.loose.get(eventId);
    if (!found) return;
    this.looseBytes -= found.payload.length;
    this.loose.delete(eventId);
  }

  /**
   * Lo que se guarda de un registro del historial: él mismo si es de índice, o si no lo
   * es pero es pequeño y aún cabe; si no, nada (queda como visto).
   */
  private retain(record: StorageRecord | null): StorageRecord | null {
    if (!record) return null;
    if (record.role === 'index') return copy(record);
    const size = record.payload.length;
    if (size > maxContentRecordBytes || this.contentBytes + size > maxContentBytes) return null;
    this.contentBytes += size;
    return copy(record);
  }

  /** Guarda lo pendiente y espera a que termine lo que esté en curso. */
  async flush(): Promise<void> {
    await this.serial(() => this.persistPending()).catch(() => {});
  }

  /**
   * Una página del historial, como la daría el servidor para ese cursor y ese límite.
   * Sin cursor se pregunta al servidor qué hay de nuevo; el resto sale del espejo, que
   * solo pide por abajo lo que aún no tenga.
   */
  history(
    cursor: string | null,
    limit: number,
  ): Promise<{ entries: StorageRecordEntry[]; scanned: number; next: string | null }> {
    if (!Number.isSafeInteger(limit) || limit < 1 || limit > networkPage)
      return Promise.reject(new StorageRecordError());
    let before = Infinity;
    if (cursor !== null) {
      if (!/^[1-9][0-9]{0,15}$/u.test(cursor)) return Promise.reject(new StorageRecordError());
      before = Number(cursor);
    }
    return this.serial(async () => {
      await this.load();
      if (cursor === null) await this.refreshHead();
      let start = this.indexBelow(before);
      // Hace falta saber si queda algo después de esta página: uno más, o el final.
      while (!this.complete && this.run.length - start < limit + 1) {
        await this.extendBottom();
        start = this.indexBelow(before);
      }
      const slice = this.run.slice(start, start + limit);
      const more = this.run.length > start + limit;
      const entries: StorageRecordEntry[] = [];
      for (const entry of slice) {
        // Solo los índices: es lo único que el catálogo lee del historial.
        if (entry.record?.role !== 'index') continue;
        const reference: MatrixReference = { room_id: this.vaultId, event_id: entry.id };
        entries.push({ reference, record: copy(entry.record) });
      }
      return {
        entries,
        scanned: slice.length,
        next: more && slice.length > 0 ? String(slice[slice.length - 1]!.seq) : null,
      };
    });
  }

  private serial<T>(action: () => Promise<T>): Promise<T> {
    const turn = this.queue.then(action, action);
    this.queue = turn.then(
      () => undefined,
      () => undefined,
    );
    return turn;
  }

  /** El primer índice del tramo con `seq` menor que `before`. */
  private indexBelow(before: number): number {
    if (before === Infinity) return 0;
    let low = 0;
    let high = this.run.length;
    while (low < high) {
      const middle = (low + high) >> 1;
      if (this.run[middle]!.seq < before) high = middle;
      else low = middle + 1;
    }
    return low;
  }

  /**
   * Abre una página entera; nada de ella se da por bueno hasta que abre toda.
   *
   * Hasta `openLanes` registros a la vez. Abrir uno son varias idas y vueltas al worker
   * del núcleo y a WebCrypto, y el descifrado en sí es la parte pequeña (1,3 ms por
   * registro en WASM, medido en v4.0.17); de uno en uno, una página de 100 costaba
   * alrededor de 1,1 s en el navegador. Se empiezan en orden, se entregan en orden y lo
   * que se recuerda (`retain`) se decide después, en orden, igual que antes. Si uno
   * falla, no se empieza ninguno más, se espera a los que ya iban y se lanza el primer
   * fallo.
   */
  private async ingest(raws: MirrorRawRecord[], page: MirrorRawRecord[]): Promise<Entry[]> {
    const siblings = new Map<string, Record<string, unknown>>();
    for (const raw of page) siblings.set(raw.event_id, raw.payload);
    const opened = new Array<StorageRecord | null>(raws.length);
    let next = 0;
    let failure: { error: unknown } | null = null;
    const lane = async (): Promise<void> => {
      while (failure === null && next < raws.length) {
        const index = next++;
        const raw = raws[index]!;
        try {
          // Lo que este mismo equipo acaba de publicar ya se leyó suelto del servidor
          // (la relectura tras escribir): es el mismo registro, abierto y comprobado.
          opened[index] =
            this.loose.get(raw.event_id) ?? (await this.open(raw, (id) => siblings.get(id)));
        } catch (error) {
          failure ??= { error };
        }
      }
    };
    await Promise.all(Array.from({ length: Math.min(openLanes, raws.length) }, lane));
    if (failure !== null) throw (failure as { error: unknown }).error;
    return raws.map((raw, index) => ({
      seq: raw.seq,
      id: raw.event_id,
      record: this.retain(opened[index] ?? null),
    }));
  }

  /** Una página del servidor, comprobada: de esta bóveda y de más nuevo a más viejo. */
  private async page(cursor: string | null, minSeq?: number): Promise<MirrorRawPage> {
    const page = await this.fetchPage(cursor, networkPage, minSeq);
    if (!page || !Array.isArray(page.entries) || page.entries.length > networkPage)
      throw new StorageRecordError('incomplete');
    let previous = cursor === null ? Infinity : Number(cursor);
    const seen = new Set<string>();
    for (const raw of page.entries) {
      if (
        !raw ||
        raw.vault_id !== this.vaultId ||
        typeof raw.event_id !== 'string' ||
        raw.event_id === '' ||
        seen.has(raw.event_id) ||
        !Number.isSafeInteger(raw.seq) ||
        raw.seq < 1 ||
        raw.seq >= previous ||
        !raw.payload ||
        typeof raw.payload !== 'object' ||
        Array.isArray(raw.payload)
      )
        throw new StorageRecordError('incomplete');
      seen.add(raw.event_id);
      previous = raw.seq;
    }
    const next = page.next || null;
    if (next !== null) {
      // El cursor del servidor es el `seq` del último de la página.
      if (page.entries.length === 0 || next !== String(page.entries[page.entries.length - 1]!.seq))
        throw new StorageRecordError('incomplete');
    }
    return {
      entries: page.entries,
      next,
      ...(typeof page.version === 'number' &&
      Number.isSafeInteger(page.version) &&
      page.version >= 0
        ? { version: page.version }
        : {}),
    };
  }

  /** Pregunta al servidor por la cabeza y enlaza lo nuevo con lo que ya se tenía. */
  private async refreshHead(): Promise<void> {
    const seeded = this.seededHead;
    this.seededHead = null;
    if (this.matchesSeededHead(seeded)) {
      this.head = null;
      return;
    }
    const deltaMinSeq =
      this.run.length > 0 && seeded?.headSeq !== undefined && seeded.headSeq > this.run[0]!.seq
        ? this.run[0]!.seq
        : undefined;
    let triedDelta = deltaMinSeq !== undefined;
    const fresh: Entry[] = [];
    let headVersion: number | undefined;
    let cursor: string | null = null;
    let linked = false;
    let end = false;
    for (;;) {
      let page: MirrorRawPage = await (cursor === null
        ? this.headPage(triedDelta ? deltaMinSeq : undefined)
        : this.page(cursor));
      // Si pedimos solo el delta (`min_seq = top.seq`) y no aparece el ancla (por
      // ejemplo, porque la cima se borró desde otro equipo), caemos al recorrido normal.
      if (
        triedDelta &&
        cursor === null &&
        this.run.length > 0 &&
        page.next === null &&
        !page.entries.some((raw) => raw.seq <= this.run[0]!.seq)
      ) {
        triedDelta = false;
        page = await this.page(null);
      }
      if (cursor === null && page.version !== undefined) headVersion = page.version;
      let news = page.entries;
      if (this.run.length > 0) {
        const top = this.run[0]!;
        const at = page.entries.findIndex((raw) => raw.seq <= top.seq);
        if (at >= 0) {
          const raw = page.entries[at]!;
          const known = this.indexBelow(raw.seq + 1);
          const gone = this.run.slice(0, known);
          if (
            this.run[known]?.seq === raw.seq &&
            this.run[known].id === raw.event_id &&
            gone.every((entry) => entry.record?.role !== 'index')
          ) {
            news = page.entries.slice(0, at);
            linked = true;
            // Lo último que se escribió puede haberse eliminado desde otro equipo: el
            // servidor ya no lo da, pero el resto del historial es el mismo.
            if (gone.some((entry) => entry.record)) {
              this.redact(new Set(gone.map((entry) => entry.id)));
              await this.rewrite();
            }
          } else {
            // Lo guardado no es de este historial (otro servidor, una bóveda rehecha):
            // no vale nada de ello. Se sigue leyendo como si no hubiera espejo.
            await this.forget();
          }
        }
      }
      fresh.push(...(await this.ingest(news, page.entries)));
      if (linked) break;
      if (page.next === null) {
        end = true;
        break;
      }
      // Sin nada con lo que enlazar basta esta página: el resto se pide por abajo
      // cuando haga falta, y cada página queda guardada en cuanto se abre (un
      // recorrido largo que se corta se retoma donde iba).
      if (this.run.length === 0) break;
      cursor = page.next;
    }
    if (!linked && this.run.length > 0) {
      // El servidor se acabó sin llegar a lo guardado: tampoco vale.
      await this.forget();
    }
    const confirmedVersion =
      headVersion !== undefined
        ? headVersion
        : ((): number | undefined => {
            if (!seeded) return undefined;
            const headEntry = fresh[0] ?? this.run[0];
            if (seeded.headSeq === 0 && !headEntry) return seeded.version;
            if (
              headEntry &&
              headEntry.seq === seeded.headSeq &&
              headEntry.id === seeded.headEventId
            )
              return seeded.version;
            return undefined;
          })();
    if (fresh.length === 0) {
      if (!linked && end) this.complete = true;
      if (
        confirmedVersion !== undefined &&
        this.complete &&
        this.vaultVersion !== confirmedVersion
      ) {
        this.vaultVersion = confirmedVersion;
        await this.writeMetaOnly();
      }
      return;
    }
    this.vaultVersion = confirmedVersion;
    if (linked) {
      this.run = [...fresh, ...this.run];
      this.index(fresh);
      this.pendingTop = [...fresh, ...this.pendingTop];
      if (this.pendingTop.length >= pendingTopLimit) await this.persistPending();
      else this.schedulePending();
      return;
    }
    this.run = fresh;
    this.complete = end;
    this.index(fresh);
    await this.persist(fresh, 'top');
  }

  /** Pide la página siguiente por abajo del tramo. */
  private async extendBottom(): Promise<void> {
    if (this.run.length === 0) {
      await this.refreshHead();
      if (this.run.length === 0) this.complete = true;
      return;
    }
    const bottom = this.run[this.run.length - 1]!.seq;
    const page = await this.page(String(bottom));
    const more = await this.ingest(page.entries, page.entries);
    this.run.push(...more);
    this.complete = page.next === null;
    this.index(more);
    await this.persist(more, 'bottom');
  }

  private index(entries: Entry[]): void {
    for (const entry of entries) {
      if (!entry.record) continue;
      this.byId.set(entry.id, entry.record);
      this.dropLoose(entry.id);
    }
  }

  /** Tira el tramo, en memoria y en el dispositivo. */
  private async forget(): Promise<void> {
    this.run = [];
    this.complete = false;
    this.vaultVersion = undefined;
    this.byId.clear();
    this.contentBytes = 0;
    this.chunks = [];
    this.pendingTop = [];
    this.cancelPending();
    await this.wipe();
  }

  private cancelPending(): void {
    if (this.pendingTimer !== undefined) clearTimeout(this.pendingTimer);
    this.pendingTimer = undefined;
  }

  private schedulePending(): void {
    if (this.pendingTimer !== undefined || !this.store) return;
    const timer = setTimeout(() => {
      this.pendingTimer = undefined;
      void this.serial(() => this.persistPending()).catch(() => {});
    }, pendingTopDelayMs);
    // En pruebas y en el servidor, un temporizador pendiente no debe retener el proceso.
    (timer as { unref?: () => void }).unref?.();
    this.pendingTimer = timer;
  }

  private async persistPending(): Promise<void> {
    this.cancelPending();
    if (this.pendingTop.length === 0) return;
    const pending = this.pendingTop;
    this.pendingTop = [];
    await this.persist(pending, 'top');
  }

  private async wipe(): Promise<void> {
    const store = this.store;
    if (!store) return;
    try {
      for (;;) {
        // El máximo que admite: con más trozos que el tope, `listIDs` falla y no se
        // borraría ninguno.
        const ids = await store.listIDs(10_000);
        if (ids.length === 0) break;
        for (const id of ids) await store.delete(id);
        if (ids.length < 10_000) break;
      }
    } catch {
      // Sin poder limpiarlo no se puede fiar de lo que quede: se sigue sin almacén.
      this.store = null;
    }
  }

  private chunkID(): string {
    this.counter++;
    return `${chunkPrefix}${Date.now().toString(36)}-${this.counter.toString(36)}-${crypto
      .randomUUID()
      .slice(0, 8)}`;
  }

  private metaPayload(chunks: string[]): Uint8Array {
    return encodeMeta({
      v: 1,
      complete: this.complete,
      chunks,
      ...(this.vaultVersion !== undefined ? { vaultVersion: this.vaultVersion } : {}),
    });
  }

  private async writeMetaOnly(): Promise<void> {
    const store = this.store;
    if (!store) return;
    try {
      await store.write(metaID, this.metaPayload(this.chunks));
    } catch {
      this.store = null;
    }
  }

  /** Guarda un trozo nuevo y, después, el índice que lo incluye. */
  private async persist(entries: Entry[], where: 'top' | 'bottom'): Promise<void> {
    const store = this.store;
    if (!store) return;
    try {
      const added: string[] = [];
      for (let offset = 0; offset < entries.length; offset += compactChunk) {
        const id = this.chunkID();
        await store.write(id, encodeChunk(entries.slice(offset, offset + compactChunk)));
        added.push(id);
      }
      this.chunks = where === 'top' ? [...added, ...this.chunks] : [...this.chunks, ...added];
      await store.write(metaID, this.metaPayload(this.chunks));
    } catch {
      // El espejo sigue en memoria; lo del dispositivo ya no es de fiar.
      this.store = null;
    }
  }

  /** Lee lo guardado en el dispositivo, una vez. Lo que no cuadre se tira. */
  private load(): Promise<void> {
    this.loaded ??= this.restore();
    return this.loaded;
  }

  private async restore(): Promise<void> {
    const store = this.store;
    if (!store) return;
    let meta: StoredMeta | null;
    try {
      const raw = await store.read(metaID);
      meta = raw ? decodeMeta(raw) : null;
    } catch {
      meta = null;
      await this.wipe();
      return;
    }
    if (!meta) {
      // Trozos sin índice (una escritura cortada): no enlazan con nada.
      await this.wipe();
      return;
    }
    // Lo guardado por la primera versión lleva todos los registros: al cargar se
    // aplica la regla de ahora y, si sobra algo, se reescribe sin ello.
    let sobra = false;
    try {
      const run: Entry[] = [];
      let previous = Infinity;
      const raws = store.readMany
        ? await store.readMany(meta.chunks)
        : await Promise.all(meta.chunks.map((id) => store.read(id)));
      for (const raw of raws) {
        if (!raw) throw new StorageRecordError('incomplete');
        for (const [seq, eventId, record] of decodeChunk(raw).e) {
          if (
            !Number.isSafeInteger(seq) ||
            seq < 1 ||
            seq >= previous ||
            typeof eventId !== 'string' ||
            eventId === ''
          )
            throw new StorageRecordError('incomplete');
          previous = seq;
          const kept =
            record === null ? null : this.retain(decodeStorageRecord(record, this.scope));
          if (record !== null && kept === null) sobra = true;
          run.push({ seq, id: eventId, record: kept });
        }
      }
      this.run = run;
      this.complete = meta.complete && (run.length > 0 || meta.chunks.length === 0);
      this.vaultVersion = meta.vaultVersion;
      this.chunks = [...meta.chunks];
      this.index(run);
    } catch {
      this.run = [];
      this.complete = false;
      this.vaultVersion = undefined;
      this.byId.clear();
      this.contentBytes = 0;
      this.chunks = [];
      await this.wipe();
      return;
    }
    if (sobra || (this.chunks.length > compactAbove && this.run.length / this.chunks.length < 50))
      await this.compact();
  }

  /** Muchos trozos pequeños (uno por cada vez que entró algo): se reescriben juntos. */
  private async compact(): Promise<void> {
    const store = this.store;
    if (!store) return;
    const old = this.chunks;
    try {
      const added: string[] = [];
      for (let offset = 0; offset < this.run.length; offset += compactChunk) {
        const id = this.chunkID();
        await store.write(id, encodeChunk(this.run.slice(offset, offset + compactChunk)));
        added.push(id);
      }
      await store.write(metaID, this.metaPayload(added));
      this.chunks = added;
      for (const id of old) await store.delete(id).catch(() => {});
    } catch {
      this.store = null;
    }
  }
}

function encodeChunk(entries: Entry[]): Uint8Array {
  const chunk: StoredChunk = { v: 1, e: entries.map((e) => [e.seq, e.id, e.record]) };
  return encoder.encode(JSON.stringify(chunk));
}

function decodeChunk(raw: Uint8Array): StoredChunk {
  const value = JSON.parse(decoder.decode(raw)) as StoredChunk | null;
  if (!value || value.v !== 1 || !Array.isArray(value.e)) throw new StorageRecordError();
  for (const item of value.e)
    if (!Array.isArray(item) || item.length !== 3) throw new StorageRecordError();
  return value;
}

function encodeMeta(meta: StoredMeta): Uint8Array {
  return encoder.encode(JSON.stringify(meta));
}

function decodeMeta(raw: Uint8Array): StoredMeta {
  const value = JSON.parse(decoder.decode(raw)) as StoredMeta | null;
  if (
    !value ||
    value.v !== 1 ||
    typeof value.complete !== 'boolean' ||
    !Array.isArray(value.chunks) ||
    value.chunks.some((id) => typeof id !== 'string' || !id.startsWith(chunkPrefix)) ||
    (value.vaultVersion !== undefined &&
      (!Number.isSafeInteger(value.vaultVersion) || value.vaultVersion < 0))
  )
    throw new StorageRecordError();
  return value;
}
