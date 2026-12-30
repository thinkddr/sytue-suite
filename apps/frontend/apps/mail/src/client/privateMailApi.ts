/* SPDX-License-Identifier: Apache-2.0 */
import { createContext } from 'preact';
import { useContext } from 'preact/hooks';
import { type PrivateMailClient } from './privateMail.js';
import { toEmailSummary, type RawMessage } from './mailPresentation.js';
import { fusionEnCurso, rechazoDelServidor } from '@sytue/offline/vault';
import * as legacyMailApi from './mailApi.js';
import { addressToField } from '../lib/direcciones.js';
import type { Respuesta } from '../lib/invitacion.js';
import {
  MailHttpError,
  RETAINED_ALREADY,
  RETAINED_PENDING,
  RETAINED_REMOVED,
  RETAINED_REMOVED_DRAFT,
  SEND_AFTER_MERGE,
  SEND_CANCELED,
  SEND_REJECTED,
  SEND_UNCONFIRMED,
  TEMPLATE_BODY_MAX_BYTES,
  TEMPLATE_NAME_MAX,
  TEMPLATES_MAX,
  contestarInvitacionLeida,
  remoteImageProxyUrl,
  resolveIntent,
  searchContacts,
  cargarLibreta,
} from './mailApi.js';
import type {
  Alias,
  AttachmentMeta,
  DraftInput,
  DraftReadResult,
  EmailChange,
  FolderResult,
  Label,
  Mailbox,
  MailFilter,
  MailFilterInput,
  MessageBody,
  PurgeResult,
  ReplyTemplate,
  RetainedSend,
  ScheduledItem,
  SendInput,
  SituacionRetenido,
  SkippedSend,
  StorageQuota,
  Vacation,
} from './mailApi.js';

interface RawMailbox {
  id: string;
  name: string;
  role?: string;
  parent_id?: string;
  total_emails: number;
  unread_emails: number;
}
interface RawLabel {
  id: string;
  name: string;
  color: string;
  total_emails: number;
  unread_emails: number;
}
interface RawFilter {
  id: string;
  name: string;
  enabled: boolean;
  priority: number;
  match_from: string;
  match_subject: string;
  move_to?: string;
  mark_read: boolean;
  mark_flagged: boolean;
  revision: string;
}
interface RawVacation {
  enabled: boolean;
  subject: string;
  body: string;
  starts_at?: string;
  ends_at?: string;
  revision: string;
}
interface View {
  text: string;
  html: string;
  to: string[];
  cc: string[];
  bcc: string[];
  /** Los nombres de `to`, `cc` y `bcc`, por su dirección en minúsculas. */
  names?: Record<string, string>;
  /** El iCalendar del mensaje, si trae uno. */
  calendar?: string;
  subject: string;
  attachments: AttachmentMeta[];
  unsubscribe?: { url?: string; mailto?: string; subject?: string };
}
interface RawScheduled {
  id: string;
  from: string;
  recipients: string[] | null;
  subject: string;
  release_at: string;
  created_at: string;
}
interface RawSkipped extends RawScheduled {
  descartable: boolean;
  motivo?: string;
}
const programado = (v: RawScheduled): ScheduledItem => ({
  id: v.id,
  from: v.from,
  recipients: v.recipients ?? [],
  subject: v.subject,
  releaseAt: v.release_at,
  createdAt: v.created_at,
});
interface RawRetained {
  source: { id: string };
  from: string;
  recipients: string[] | null;
  subject?: string;
  state: string;
  release_at: string;
  eligible: boolean;
  situation?: string;
  prepared?: boolean;
  unconfirmed?: boolean;
}
/** Una situación que esta versión no conoce se dice como la que no se sabe. */
const situacionRetenido = (v: RawRetained): SituacionRetenido =>
  v.situation === 'enviar' || v.situation === 'no_llego' || v.situation === 'dudoso'
    ? v.situation
    : v.eligible
      ? 'enviar'
      : 'dudoso';
const retenido = (v: RawRetained): RetainedSend => ({
  id: v.source.id,
  from: v.from,
  recipients: v.recipients ?? [],
  subject: v.subject ?? '',
  state: v.state,
  releaseAt: v.release_at,
  eligible: v.eligible,
  situation: situacionRetenido(v),
  prepared: v.prepared ?? false,
  unconfirmed: v.unconfirmed ?? false,
});
/** El motivo fijo de un rechazo del núcleo: solo trae `crypto_rejected` y ese motivo. */
const motivoDelNucleo = (error: unknown): string | undefined => {
  const motivo = (error as { coreReason?: unknown } | null)?.coreReason;
  return typeof motivo === 'string' ? motivo.split('.').at(-1) : undefined;
};
/**
 * El núcleo dice «ya está programado o ya salió» con el motivo fijo `envio_empezado`
 * (`retenidoYaPedido` en Go): sin mirarlo la pantalla diría «no se pudo enviar» de algo
 * que ya salió.
 */
const yaPedido = (error: unknown): boolean => motivoDelNucleo(error) === 'envio_empezado';
/** Otro dispositivo lo quitó o lo canceló: el núcleo lo dice con `envio_quitado`. */
const quitadoFuera = (error: unknown): boolean => motivoDelNucleo(error) === 'envio_quitado';
/**
 * Cancelar un envío que ya salió o empezó a salir: el núcleo lo dice con
 * `demasiado_tarde` (`envioYaSalido` en Go), también cuando lo contesta el relevo.
 */
export const envioYaSalido = (error: unknown): boolean =>
  motivoDelNucleo(error) === 'demasiado_tarde';
/** Cancelar una operación que el núcleo no conoce: nunca llegó a prepararse. */
export const envioNoPedido = (error: unknown): boolean =>
  motivoDelNucleo(error) === 'no_encontrado';

/**
 * Lo preparado se canceló mientras tanto (`SEND_CANCELED`): `draftId` es el borrador al
 * que el núcleo lo devolvió entero, para que el redactor lo adopte como suyo en vez de
 * dejar dos copias de lo mismo en Borradores.
 */
export class EnvioCancelado extends MailHttpError {
  constructor(readonly draftId: string | undefined) {
    super(409, SEND_CANCELED);
  }
}

/**
 * Un envío que salió solo para algunas direcciones: las que el servidor de destino
 * rechazó (`failed`) y aquellas de las que no consta la entrega. Las demás lo aceptaron.
 */
export interface EntregaParcial {
  readonly rechazados: string[];
  readonly sinConfirmar: string[];
  /** Si alguna dirección lo aceptó; si no, nada consta como enviado. */
  readonly algunaSalio: boolean;
}

/**
 * La entrega parcial del recibo de un envío ya intentado, o nada si todas las
 * direcciones lo aceptaron. `destinos` son las del envío, en el orden en que se
 * prepararon: el recibo trae un estado por cada una, en ese orden
 * (`SubmissionReceipt.States`). Antes la web solo miraba si TODAS lo rechazaban; con unas
 * sí y otras no decía «Correo enviado» y nadie sabía que a parte de las direcciones no
 * había llegado.
 *
 * Sin confirmar es todo lo que no es aceptado ni rechazado: `uncertain` (no se sabe si
 * llegó), `ready` (tras intentarlo, un fallo temporal del destino que el núcleo vuelve a
 * intentar) y `sending` (lo está entregando otro). Contar los dos últimos como salidos
 * decía «Correo enviado» de lo que aún no había llegado. Lo que espera su hora (`Queued`)
 * no se ha intentado y no pasa por aquí.
 */
export function entregaParcial(
  destinos: readonly string[],
  estados: readonly string[],
): EntregaParcial | undefined {
  if (estados.every((estado) => estado === 'accepted')) return undefined;
  // Sin un estado por dirección no se sabe cuál falló: se dice que no llegó a todas, sin
  // nombrar ninguna, antes que nombrar la que no es.
  const cuadra = destinos.length === estados.length;
  const sinConfirmar = (estado: string | undefined): boolean =>
    estado !== 'accepted' && estado !== 'failed';
  return {
    rechazados: cuadra ? destinos.filter((_, i) => estados[i] === 'failed') : [],
    sinConfirmar: cuadra ? destinos.filter((_, i) => sinConfirmar(estados[i])) : [],
    algunaSalio: estados.includes('accepted'),
  };
}
/** Un motivo que esta versión no conoce se enseña como el genérico («No sale desde aquí»). */
const motivoSaltado = (v: string | undefined): SkippedSend['motivo'] =>
  v === 'traspaso' || v === 'dudoso' || v === 'cancelando' || v === 'salio' ? v : '';
interface DraftAttempt {
  scope: Record<string, string>;
  epoch: string;
  editor: string;
  revision: string;
  id: string;
}
interface OutgoingAttempt {
  scope: Record<string, string>;
  epoch: string;
  operation: string;
}
interface OutgoingStatus {
  Attempt: OutgoingAttempt;
  ReleaseAt: string;
  Queued: boolean;
  /**
   * El recibo del servidor de envío: `canceled`, no sale y volvió a Borradores; con
   * todos sus `states` en `failed`, todos los destinos lo rechazaron (`Failed` en Go).
   */
  Receipt?: { canceled?: boolean; states?: string[] | null };
  /** Con el recibo cancelado, el borrador al que volvió el mensaje (`OutboundMessageID`). */
  draft?: string;
}
export interface DraftIntent {
  readonly editor: string;
  readonly revision: string;
}
export interface SendIntent {
  readonly operation: string;
}

/**
 * Si dos envíos piden lo mismo: los mismos campos y los mismos adjuntos. El redactor
 * reintenta con la MISMA operación solo si lo que pide no ha cambiado; si cambió, es
 * otra operación (`SendIntent`), porque el núcleo rechaza para siempre la misma con otro
 * contenido. Los adjuntos van aparte para no serializar su contenido entero en cada
 * comparación: las cadenas se comparan por valor.
 */
export function mismoEnvio(a: SendInput, b: SendInput): boolean {
  const { attachments: x = [], ...restoA } = a;
  const { attachments: y = [], ...restoB } = b;
  return (
    JSON.stringify(restoA) === JSON.stringify(restoB) &&
    x.length === y.length &&
    x.every((v, i) => {
      const w = y[i]!;
      return (
        v.name === w.name &&
        v.type === w.type &&
        v.contentId === w.contentId &&
        v.contentBase64 === w.contentBase64
      );
    })
  );
}
interface RawTemplate {
  id: string;
  name: string;
  body: string;
  updated_at: string;
}
const replyTemplate = (v: RawTemplate): ReplyTemplate => ({
  id: v.id,
  name: v.name,
  body: v.body,
  updatedAt: v.updated_at,
});
type LegacyAPI = typeof legacyMailApi;
const unavailable = (..._args: unknown[]): Promise<never> =>
  Promise.reject(new MailHttpError(409, 'private_mail_operation_unavailable'));
const box = (v: RawMailbox): Mailbox => ({
  id: v.id,
  name: v.name,
  ...(v.role ? { role: v.role } : {}),
  ...(v.parent_id ? { parentId: v.parent_id } : {}),
  totalEmails: v.total_emails,
  unreadEmails: v.unread_emails,
});
const label = (v: RawLabel): Label => ({
  id: v.id,
  name: v.name,
  color: v.color,
  totalEmails: v.total_emails,
  unreadEmails: v.unread_emails,
});
const filter = (v: RawFilter): MailFilter => ({
  id: v.id,
  name: v.name,
  enabled: v.enabled,
  priority: v.priority,
  matchFrom: v.match_from,
  matchSubject: v.match_subject,
  moveTo: v.move_to ?? null,
  markRead: v.mark_read,
  markFlagged: v.mark_flagged,
  revision: v.revision,
});
const change = (v: RawMessage & { mailbox_id: string }): EmailChange => ({
  ...toEmailSummary(v),
  mailboxId: v.mailbox_id,
});
/** El keyword JMAP de una marca en lote → el flag IMAP con que la guarda el núcleo. */
const FLAG_IMAP = {
  $seen: '\\Seen',
  $flagged: '\\Flagged',
  $answered: '\\Answered',
} as const;

const folderReason = (v: string): FolderResult =>
  v === ''
    ? 'ok'
    : v === 'forbidden'
      ? 'system'
      : v === 'mailboxHasEmail'
        ? 'notEmpty'
        : v === 'alreadyExists'
          ? 'exists'
          : 'invalid';

/** Captures one application. Display DTO adaptation is the only policy here;
 * MIME, immutable attempts, CAS revisions and content authority stay in Go. */
/** Una dirección como la lee el núcleo (RFC 5322), con su nombre entre comillas. */
const paraElNucleo = (v: { name?: string | undefined; email: string }): string =>
  v.name ? `${JSON.stringify(v.name)} <${v.email}>` : v.email;

/** `nombre` es el de la persona: sale en «De» cuando escribe desde su dirección. */
export function createPrivateMailApi(client: PrivateMailClient, nombre = '') {
  const call = <T>(action: string, params: Record<string, unknown> = {}, body?: Uint8Array) =>
    client.call<T>(action, params, body);
  /**
   * Un cambio idempotente (mover, marcar, etiquetar) a varios mensajes, uno por llamada y en
   * orden. El núcleo solo acepta UNO por cambio: `changeMessage` rechaza los lotes para no
   * aplicarlos nunca a medias por su cuenta, y archivar una conversación de varios mensajes
   * fallaba entera. Se acepta aquí solo porque repetirlos no cambia nada: si uno falla se
   * para y se lanza, lo anterior se queda hecho y volver a pedirlo termina el resto. Es el
   * `deUnoEnUno` de `api.Mail` en Go, y lo que ya hacía `markMailboxRead`.
   */
  const deUnoEnUno = async (ids: string[], cambio: (uno: string[]) => Promise<unknown>) => {
    for (const id of ids) await cambio([id]);
  };
  /** Elimina varios del todo. El núcleo lo parte en tandas y no elimina nada a medias. */
  const purgeEmails = async (ids: string[]): Promise<PurgeResult> => {
    const total = { deleted: 0, failed: 0 };
    // Lo que se le pasa al núcleo de una vez tiene un tope (2 MiB).
    for (let at = 0; at < ids.length; at += 20_000) {
      const { deleted, failed } = await call<Required<PurgeResult>>('messages.delete', {
        ids: ids.slice(at, at + 20_000),
      });
      total.deleted += deleted;
      total.failed += failed;
    }
    return total;
  };
  const checkTemplate = async (id: string | undefined, name: string, body: string) => {
    const trimmed = name.trim();
    // Code points, as Go's utf8.RuneCountInString counts the service's limit.
    const runes = Array.from(trimmed);
    if (
      !trimmed ||
      runes.length > TEMPLATE_NAME_MAX ||
      runes.some((c) => c.charCodeAt(0) < 0x20 || c.charCodeAt(0) === 0x7f) ||
      body.includes('\u0000') ||
      new TextEncoder().encode(body).byteLength > TEMPLATE_BODY_MAX_BYTES
    )
      throw new MailHttpError(400, 'invalid_template');
    const current = (await call<RawTemplate[] | null>('templates')) ?? [];
    if (id !== undefined && !current.some((v) => v.id === id))
      throw new MailHttpError(404, 'not_found');
    const lower = trimmed.toLowerCase();
    if (current.some((v) => v.id !== id && v.name.toLowerCase() === lower))
      throw new MailHttpError(409, 'template_exists');
    if (id === undefined && current.length >= TEMPLATES_MAX)
      throw new MailHttpError(409, 'template_limit');
  };
  const composeInput = (input: DraftInput | SendInput, draft: boolean) => ({
    from: 'from' in input ? input.from : undefined,
    from_name: nombre,
    to: input.to.map(paraElNucleo),
    cc: (input.cc ?? []).map(paraElNucleo),
    bcc: (input.bcc ?? []).map(paraElNucleo),
    subject: input.subject,
    text: input.textBody ?? '',
    html: input.htmlBody ?? '',
    draft,
    attachments: (input.attachments ?? []).map((v) => ({
      name: v.name,
      type: v.type,
      body: v.contentBase64,
      cid: v.contentId ?? '',
    })),
  });
  const download = (body: Uint8Array<ArrayBuffer>, name: string, type: string): void => {
    let url: string | undefined;
    try {
      url = client.objectURL(body, type);
      const link = document.createElement('a');
      link.href = url;
      link.download = name;
      link.click();
    } finally {
      client.releaseBody(body);
      if (url) {
        const held = url;
        setTimeout(() => client.releaseURL(held), 0);
      }
    }
  };
  const readView = async (id: string): Promise<MessageBody> => {
    const value = await call<View>('mime.view', { id });
    const urls: string[] = [];
    try {
      const attachments = await Promise.all(
        (value.attachments ?? []).map(async (meta, index) => {
          if (!meta.cid && !meta.inline) return meta;
          const tipo = (meta.type || '').split(';')[0]!.trim().toLowerCase();
          if (
            !/^image\/(jpeg|jpg|pjpeg|png|x-png|gif|webp|avif|bmp|x-icon|vnd\.microsoft\.icon)$/.test(
              tipo,
            )
          ) {
            return meta;
          }
          const tipoNorm =
            tipo === 'image/jpg' || tipo === 'image/pjpeg'
              ? 'image/jpeg'
              : tipo === 'image/x-png'
                ? 'image/png'
                : tipo;
          const body = await client.attachment(id, index);
          try {
            const url = client.objectURL(body, tipoNorm);
            urls.push(url);
            return { ...meta, url };
          } finally {
            client.releaseBody(body);
          }
        }),
      );
      return {
        text: value.text,
        html: value.html,
        ...(value.calendar ? { calendar: value.calendar } : {}),
        attachments,
        ...(value.unsubscribe?.url || value.unsubscribe?.mailto ? { baja: value.unsubscribe } : {}),
        release: () => {
          for (const url of urls) client.releaseURL(url);
          urls.length = 0;
        },
      };
    } catch (error) {
      for (const url of urls) client.releaseURL(url);
      throw error;
    }
  };
  const draftEntries = new Map<
    string,
    {
      input: DraftInput;
      composed?: Awaited<ReturnType<PrivateMailClient['compose']>>;
      attempt?: DraftAttempt;
    }
  >();
  const outboundEntries = new Map<
    string,
    {
      input: SendInput;
      composed?: Awaited<ReturnType<PrivateMailClient['compose']>>;
      attempt?: OutgoingAttempt;
      release: string;
      /**
       * Las direcciones tal como se prepararon, en su orden: el recibo trae un estado por
       * cada una. Lo compuesto se suelta tras preparar, y un reintento ya no lo tiene.
       */
      destinos?: string[];
    }
  >();
  const soltarEnvio = (intent: SendIntent): void => {
    const entry = outboundEntries.get(intent.operation);
    outboundEntries.delete(intent.operation);
    if (entry?.composed) client.releaseBody(entry.composed.body);
    if (entry) delete entry.composed;
  };
  const api = {
    listMailboxes: async () => {
      return { mailboxes: ((await call<RawMailbox[] | null>('mailboxes')) ?? []).map(box) };
    },
    // Cuánto hay en el buzón que no se puede leer, y por eso no sale (`Ilegibles` del núcleo).
    countUnreadable: async (): Promise<number> => (await call<number | null>('unreadable')) ?? 0,
    listEmails: async (id: string, opts?: { limit?: number; cursor?: string }) => {
      const v = await call<{ messages: RawMessage[] | null; cursor: string }>('messages', {
        id,
        cursor: opts?.cursor ?? '',
        limit: opts?.limit ?? 50,
      });
      return { emails: (v.messages ?? []).map(toEmailSummary), nextCursor: v.cursor };
    },
    listLabelEmails: async (id: string, opts?: { limit?: number; cursor?: string }) => {
      const v = await call<{ messages: RawMessage[] | null; cursor: string }>('label.messages', {
        id,
        cursor: opts?.cursor ?? '',
        limit: opts?.limit ?? 50,
      });
      return { emails: (v.messages ?? []).map(toEmailSummary), nextCursor: v.cursor };
    },
    searchEmails: async (
      query: string,
      opts?: { mailboxId?: string; limit?: number; position?: number },
    ) => {
      if (opts?.mailboxId) throw new MailHttpError(409, 'private_mail_scoped_search_unavailable');
      return {
        emails: (
          (await call<RawMessage[] | null>('search', {
            query,
            offset: opts?.position ?? 0,
            limit: opts?.limit ?? 50,
          })) ?? []
        ).map(toEmailSummary),
      };
    },
    // El modo privado no tiene posponer ni silenciar (son del servicio): el hilo llega
    // sin ese estado, con el mismo tipo que el de mailApi para que MailApp lo lea igual.
    listThreadEmails: async (id: string): ReturnType<LegacyAPI['listThreadEmails']> => {
      return {
        emails: (
          (await call<Array<RawMessage & { mailbox_id: string }> | null>('thread', { id })) ?? []
        ).map(change),
      };
    },
    // Posponer y silenciar son del servicio, que mueve los hilos al vencer: el modo
    // privado no los tiene. Nada pospuesto, y las órdenes se rechazan sin tocar la red:
    // por `mailApi` irían al servicio en claro, con hilos que no son los de esta vista.
    admitePosponer: false as boolean,
    listSnoozes: (): ReturnType<LegacyAPI['listSnoozes']> => Promise.resolve({ snoozes: [] }),
    snoozeThread: unavailable as LegacyAPI['snoozeThread'],
    unsnoozeThread: unavailable as LegacyAPI['unsnoozeThread'],
    muteThread: unavailable as LegacyAPI['muteThread'],
    fetchChanges: async (since: string) => {
      const v = await call<{
        changed: Array<RawMessage & { mailbox_id: string }> | null;
        destroyed: string[] | null;
        state: string;
        has_more: boolean;
      }>('changes', { since });
      return {
        changed: (v.changed ?? []).map(change),
        destroyed: v.destroyed ?? [],
        state: v.state,
        hasMore: v.has_more,
      };
    },
    createMailbox: async (name: string): Promise<FolderResult> => {
      await call('mailbox.create', { name });
      return 'ok';
    },
    renameMailbox: async (id: string, name: string) => {
      return folderReason((await call<{ reason: string }>('mailbox.rename', { id, name })).reason);
    },
    deleteMailbox: async (id: string) => {
      return folderReason((await call<{ reason: string }>('mailbox.delete', { id })).reason);
    },
    batchMove: async (ids: string[], mailbox: string) => {
      await deUnoEnUno(ids, (uno) => call('messages.move', { ids: uno, mailbox }));
      return { moved: ids.length };
    },
    batchSetFlag: async (
      ids: string[],
      keyword: '$seen' | '$flagged' | '$answered',
      add: boolean,
    ) => {
      await deUnoEnUno(ids, (uno) =>
        call('messages.flag', { ids: uno, flag: FLAG_IMAP[keyword], add }),
      );
      return { updated: ids.length };
    },
    // «Marcar todo como leído» de una carpeta. El servicio lo hace de una vez
    // (`readAllIn`), pero esa orden va en claro y no conoce los mensajes de la
    // bóveda; el núcleo no la tiene y solo acepta UN mensaje por cambio
    // (`changeMessage` rechaza los lotes). Se recorre la carpeta página a página y
    // cada no leído se marca por su lado. Lo ya marcado se queda si algo falla a
    // medias: poner leído dos veces no cambia nada.
    markMailboxRead: async (mailboxId: string): Promise<{ updated: number }> => {
      let cursor = '';
      let updated = 0;
      for (let vuelta = 0; vuelta < 1000; vuelta++) {
        const v = await call<{ messages: RawMessage[] | null; cursor: string }>('messages', {
          id: mailboxId,
          cursor,
          limit: 50,
        });
        for (const m of (v.messages ?? []).map(toEmailSummary)) {
          if (m.keywords.$seen) continue;
          await call('messages.flag', { ids: [m.id], flag: FLAG_IMAP.$seen, add: true });
          updated++;
        }
        if (!v.cursor || v.cursor === cursor) break;
        cursor = v.cursor;
      }
      return { updated };
    },
    purgeEmails,
    // Se juntan antes todos y se eliminan de una vez: cada operación del núcleo vuelve a
    // leer el buzón entero, y página a página costaría una lectura por página.
    emptyMailbox: async (mailboxId: string): Promise<PurgeResult> => {
      const ids = new Set<string>();
      let cursor = '';
      do {
        const v = await call<{ messages: RawMessage[] | null; cursor: string }>('messages', {
          id: mailboxId,
          cursor,
          limit: 100,
        });
        for (const m of v.messages ?? []) ids.add(m.id);
        if (v.cursor === cursor) break;
        cursor = v.cursor;
      } while (cursor);
      return purgeEmails([...ids]);
    },
    listLabels: async () => {
      return { labels: ((await call<RawLabel[] | null>('labels')) ?? []).map(label) };
    },
    createLabel: async (name: string, color: string) => {
      return { label: label(await call<RawLabel>('label.create', { name, color })) };
    },
    updateLabel: async (id: string, name: string, color: string) => {
      await call('label.update', { id, name, color });
      return { ok: true };
    },
    deleteLabel: async (id: string) => {
      await call('label.delete', { id });
      return { ok: true };
    },
    applyLabel: async (id: string, ids: string[], add: boolean) => {
      await deUnoEnUno(ids, (uno) => call('label.apply', { id, ids: uno, add }));
      return { ok: true };
    },
    listAliases: async () => {
      return await call<{ primary: string; aliases: Alias[] }>('aliases.refresh');
    },
    createAlias: async (address: string) => {
      return { alias: await call<Alias>('alias.create', { address }) };
    },
    deleteAlias: async (id: string) => {
      await call('alias.delete', { id });
      return { ok: true };
    },
    getStorageQuota: async (): Promise<StorageQuota> => {
      const v = await call<{
        used_bytes: number;
        quota_bytes: number;
        external_used_bytes?: number;
        pending_delete_bytes?: number;
        ciphertext_bytes?: number;
      }>('quota');
      return {
        usedBytes: v.used_bytes,
        quotaBytes: v.quota_bytes,
        externalUsedBytes: v.external_used_bytes ?? 0,
        pendingDeleteBytes: v.pending_delete_bytes ?? 0,
        ciphertextBytes: v.ciphertext_bytes ?? 0,
      };
    },
    getSignature: async () => {
      return { signature: await call<string>('signature') };
    },
    saveSignature: async (value: string) => {
      await call('signature.set', { value });
      return { ok: true };
    },
    listFilters: async () => {
      return { filters: ((await call<RawFilter[] | null>('filters')) ?? []).map(filter) };
    },
    saveFilter: async (input: MailFilterInput & { id?: string; revision?: string }) => {
      const params = {
        id: input.id ?? '',
        name: input.name ?? '',
        enabled: input.enabled ?? true,
        priority: input.priority ?? 0,
        match_from: input.matchFrom ?? '',
        match_subject: input.matchSubject ?? '',
        move_to: input.moveTo ?? '',
        mark_read: input.markRead ?? false,
        mark_flagged: input.markFlagged ?? false,
        revision: input.revision ?? '',
      };
      if (input.id) {
        await call('filter.update', params);
        return { ok: true };
      }
      return { filter: filter(await call<RawFilter>('filter.create', params)) };
    },
    deleteFilter: async (id: string) => {
      await call('filter.delete', { id });
      return { ok: true };
    },
    /**
     * «Aplicar a lo que ya tengo»: el núcleo recorre el buzón en este dispositivo. Lo que
     * la persona haya movido a mano no se vuelve a mover (`ApplyFilter` en Go), y repetirlo
     * no cambia nada. El servicio sin bóveda no tiene esta orden.
     */
    applyFilter: async (id: string) =>
      await call<{ matched: number; changed: number; skipped: number }>('filter.apply', { id }),
    // Reply templates are private text, like the signature. Go enforces the
    // limits again; checking here first gives the dialog the service's reasons.
    listTemplates: async (): Promise<{ templates: ReplyTemplate[] }> => {
      return {
        templates: ((await call<RawTemplate[] | null>('templates')) ?? []).map(replyTemplate),
      };
    },
    createTemplate: async (name: string, body: string): Promise<{ template: ReplyTemplate }> => {
      await checkTemplate(undefined, name, body);
      return {
        template: replyTemplate(await call<RawTemplate>('template.save', { id: '', name, body })),
      };
    },
    updateTemplate: async (
      id: string,
      name: string,
      body: string,
    ): Promise<{ template: ReplyTemplate }> => {
      await checkTemplate(id, name, body);
      return {
        template: replyTemplate(await call<RawTemplate>('template.save', { id, name, body })),
      };
    },
    deleteTemplate: async (id: string): Promise<{ ok: boolean }> => {
      const current = (await call<RawTemplate[] | null>('templates')) ?? [];
      if (!current.some((v) => v.id === id)) throw new MailHttpError(404, 'not_found');
      await call('template.delete', { id });
      return { ok: true };
    },
    getVacation: async (): Promise<Vacation> => {
      const v = await call<RawVacation>('vacation');
      return {
        enabled: v.enabled,
        subject: v.subject,
        body: v.body,
        ...(v.starts_at ? { startsAt: v.starts_at } : {}),
        ...(v.ends_at ? { endsAt: v.ends_at } : {}),
        revision: v.revision,
      };
    },
    saveVacation: async (v: Vacation) => {
      await call('vacation.set', {
        enabled: v.enabled,
        subject: v.subject,
        body: v.body,
        starts_at: v.startsAt || null,
        ends_at: v.endsAt || null,
        revision: v.revision ?? '',
      });
      return { ok: true };
    },
    getMessageBody: readView,
    /** El servidor no puede leer el mensaje: la invitación se le da descifrada, al contestar. */
    responderInvitacion: async (id: string, partstat: Respuesta) =>
      contestarInvitacionLeida((await call<View>('mime.view', { id })).calendar ?? '', partstat),
    listAttachments: async (id: string) => {
      return { attachments: (await call<View>('mime.view', { id })).attachments ?? [] };
    },
    downloadAttachment: async (id: string, index: number, name: string, type: string) => {
      download(await client.attachment(id, index), name, type);
    },
    /** Los bytes del adjunto, descifrados aquí: «Guardar en Drive» los cifra para Drive. */
    attachmentBlob: async (id: string, index: number, type: string): Promise<Blob> =>
      new Blob([await client.attachment(id, index)], { type: type || 'application/octet-stream' }),
    /** El .eml entero, para verlo o reenviarlo: quien lo pide borra su copia al acabar. */
    originalBytes: async (id: string): Promise<Uint8Array<ArrayBuffer>> => await client.raw(id),
    downloadOriginal: async (id: string, subject: string) => {
      download(await client.raw(id), subject + '.eml', 'message/rfc822');
    },
    readDraft: async (id: string): Promise<DraftReadResult> => {
      const v = await call<View>('mime.view', { id });
      const attachments = await Promise.all(
        (v.attachments ?? []).map(async (meta, index) => {
          const body = await client.attachment(id, index);
          try {
            let raw = '';
            for (let offset = 0; offset < body.length; offset += 8192)
              raw += String.fromCharCode(...body.subarray(offset, offset + 8192));
            return {
              name: meta.name,
              type: meta.type,
              contentBase64: btoa(raw),
              ...(meta.cid ? { contentId: meta.cid } : {}),
            };
          } finally {
            client.releaseBody(body);
          }
        }),
      );
      const campo = (correos: string[] | null) =>
        (correos ?? [])
          .map((email) => addressToField({ name: v.names?.[email.toLowerCase()] ?? '', email }))
          .join(', ');
      return {
        to: campo(v.to),
        cc: campo(v.cc),
        bcc: campo(v.bcc),
        subject: v.subject,
        textBody: v.text,
        htmlBody: v.html,
        attachments,
      };
    },
    deleteDraft: async (id: string) => {
      await call('message.delete', { id });
    },
    saveDraft: async (
      input: DraftInput,
      intent: DraftIntent = { editor: crypto.randomUUID(), revision: crypto.randomUUID() },
    ) => {
      let entry = draftEntries.get(intent.revision);
      if (!entry) {
        entry = { input: structuredClone(input) };
        draftEntries.set(intent.revision, entry);
      }
      if (!entry.composed) entry.composed = await client.compose(composeInput(entry.input, true));
      try {
        for (let repetido = false; ; repetido = true) {
          if (!entry.attempt)
            entry.attempt = await call<DraftAttempt>(
              'draft.prepare',
              {
                editor: intent.editor,
                revision: intent.revision,
                id: entry.input.id ?? '',
                from: entry.composed.from,
              },
              entry.composed.body,
            );
          try {
            const message = await call<RawMessage>('draft.commit', { attempt: entry.attempt });
            draftEntries.delete(intent.revision);
            return { id: message.id };
          } catch (error) {
            if (motivoDelNucleo(error) !== 'no_encontrado') throw error;
            // Eliminaron el borrador en otro dispositivo con el redactor abierto aquí: el
            // núcleo ya soltó lo preparado y confirmarlo otra vez fallaría siempre. Lo
            // escrito sigue en pantalla, así que se prepara de nuevo, una sola vez.
            delete entry.attempt;
            if (repetido) throw error;
          }
        }
      } finally {
        if (entry.attempt && entry.composed) {
          client.releaseBody(entry.composed.body);
          delete entry.composed;
        }
      }
    },
    sendEmail: async (
      input: SendInput,
      intent: SendIntent = { operation: crypto.randomUUID() },
    ) => {
      let entry = outboundEntries.get(intent.operation);
      if (!entry) {
        // «Deshacer el envío» con la bóveda PROGRAMA la salida a ahora + la ventana, y
        // «Deshacer» la cancela (`cancelScheduled`); no retiene el envío aquí esos
        // segundos antes de entregarlo. Retenerlo en la pestaña haría que cerrarla
        // durante la espera dejase un «Enviado» que nunca sale. Programado, el mensaje
        // ya es del núcleo antes de que se cierre el redactor: queda cifrado en
        // «Programados», registrado en el relé y con su consentimiento, y lo entrega el
        // primer dispositivo con la bóveda abierta que pase por la cola tras esa hora
        // (`RunOutbound`: esta pestaña, otra, o la app de Fyne). Si se cierra la pestaña
        // en la espera, el correo no se pierde ni sale dos veces: sale cuando vuelva a
        // abrirse la bóveda en algún dispositivo, y mientras tanto se ve en
        // «Programados», donde se puede cancelar o cambiar de hora. Es la misma vía que
        // la app de Fyne (`confirmarEnvioPrivado`) y que la cola del servicio sin bóveda.
        entry = {
          input: structuredClone(input),
          release:
            input.sendAt ??
            (input.undoSeconds
              ? new Date(Date.now() + input.undoSeconds * 1000).toISOString()
              : '0001-01-01T00:00:00Z'),
        };
        outboundEntries.set(intent.operation, entry);
      }
      try {
        if (!entry.attempt) {
          try {
            entry.composed ??= await client.compose(composeInput(entry.input, false));
            entry.destinos = [...entry.composed.recipients];
            entry.attempt = await call<OutgoingAttempt>(
              'outbound.prepare',
              {
                operation: intent.operation,
                draft_id: entry.input.draftId ?? '',
                from: entry.composed.from,
                recipients: entry.composed.recipients,
                consent: 'smtp-transit-v1',
                release_at: entry.release,
              },
              entry.composed.body,
            );
          } catch (error) {
            // Una fusión no deja ni empezar a preparar (la valla está antes de escribir
            // nada en el diario): no hay nada pedido, y lo compuesto se suelta.
            if (fusionEnCurso(error)) soltarEnvio(intent);
            // Con otro fallo, el núcleo pudo dejar la intención escrita en su diario
            // antes de fallar (`prepareOutboundLocked` la escribe antes de guardar el
            // mensaje). Esa operación solo se completa con los MISMOS bytes y la MISMA
            // hora de salida: compuesto otra vez lleva otra fecha y otro Message-ID, y el
            // núcleo la rechazaba para siempre (`ErrConflict`). Así que se quedan aquí
            // mientras viva la operación; si el redactor cambia lo escrito, usa otra y
            // suelta esta (`forgetSend`).
            throw error;
          }
        }
        let status: OutgoingStatus;
        try {
          status = await call<OutgoingStatus>('outbound.commit', { attempt: entry.attempt });
        } catch (error) {
          // Preparado ya está pedido: el diario del núcleo lo tiene y `RunOutbound` lo
          // confirma solo cuando la fusión deja escribir. No es «inténtalo luego»:
          // repetirlo con otra operación lo mandaría dos veces.
          if (fusionEnCurso(error)) {
            soltarEnvio(intent);
            throw new MailHttpError(202, SEND_AFTER_MERGE);
          }
          // Un servidor lo rechazó tal cual (el «De» que ya no vale, un mensaje demasiado
          // grande): repetirlo no lo arregla, y decir «puede que ya haya salido» era
          // falso y no dejaba corregirlo. Lo preparado se queda: el redactor lo cancela,
          // y solo si se cancela dice que no salió (el rechazo pudo llegar después de
          // salir, al apuntarlo en Enviados).
          const rechazo = rechazoDelServidor(error);
          if (rechazo !== undefined) throw new MailHttpError(rechazo, SEND_REJECTED);
          // Con otro fallo también está pedido, y `RunOutbound` lo puede confirmar por su
          // cuenta: puede que ya haya salido. Lo preparado se queda aquí, y el redactor
          // reintenta con la misma operación, que solo vuelve a confirmar.
          throw new MailHttpError(202, SEND_UNCONFIRMED);
        }
        // Cancelado mientras tanto (desde «Programados» o desde otro dispositivo): el
        // núcleo lo devolvió a Borradores. Decir «Enviado» era falso. Se dice a qué
        // borrador volvió, para que el redactor lo adopte.
        if (status.Receipt?.canceled) {
          soltarEnvio(intent);
          throw new EnvioCancelado(status.draft);
        }
        // Todos los destinos lo rechazaron: no salió. Como el rechazo de arriba, el
        // redactor lo cancela antes de dejar corregirlo.
        const estados = status.Receipt?.states ?? [];
        if (estados.length > 0 && estados.every((estado) => estado === 'failed'))
          throw new MailHttpError(422, SEND_REJECTED);
        // Lo que espera su hora (la ventana de deshacer, o programado) aún no se ha
        // intentado: sus destinos siguen en `ready` y no es ningún fallo.
        const parcial = status.Queued ? undefined : entregaParcial(entry.destinos ?? [], estados);
        soltarEnvio(intent);
        return {
          ok: true,
          id: status.Attempt.operation,
          releaseAt: status.ReleaseAt,
          status: status.Queued ? 'queued' : 'accepted',
          ...(parcial ? { parcial } : {}),
        };
      } finally {
        if (entry.attempt && entry.composed) {
          client.releaseBody(entry.composed.body);
          delete entry.composed;
        }
      }
    },
    /**
     * Suelta lo que este API guarda de un envío (lo compuesto, su hora de salida, lo
     * preparado): el redactor ya no lo va a reintentar, porque acabó o porque lo escrito
     * cambió y el siguiente intento es otra operación. No toca el diario del núcleo.
     */
    forgetSend: (intent: SendIntent): void => soltarEnvio(intent),
    listScheduled: async (_cursor?: string) => {
      return {
        scheduled: ((await call<RawScheduled[] | null>('scheduled')) ?? []).map(programado),
        nextCursor: '',
      };
    },
    // «No saldrán»: lo que estaba en la cola y no sale (`EnviosSaltados` del núcleo).
    listSkippedSends: async (): Promise<SkippedSend[]> =>
      ((await call<RawSkipped[] | null>('outbound.skipped')) ?? []).map((v) => ({
        ...programado(v),
        motivo: motivoSaltado(v.motivo),
        descartable: v.descartable,
      })),
    discardSkippedSend: async (id: string): Promise<void> => {
      await call('outbound.skipped.discard', { id });
    },
    // «Del servidor, sin enviar»: lo que se quedó en la cola del servidor al traspasar.
    listRetainedOutbound: async (): Promise<RetainedSend[]> =>
      ((await call<RawRetained[] | null>('retained.outbound')) ?? []).map(retenido),
    // Enviar uno es un consentimiento nuevo, el mismo que al enviar (`smtp-transit-v1`):
    // el núcleo lo prepara con su MIME exacto y su hora, y se confirma como cualquier
    // envío. Si la confirmación se corta, pedirlo otra vez repite la misma operación:
    // no sale dos veces.
    sendRetained: async (id: string): Promise<{ releaseAt: string }> => {
      let attempt: OutgoingAttempt;
      try {
        attempt = await call<OutgoingAttempt>('retained.outbound.prepare', {
          id,
          consent: 'smtp-transit-v1',
        });
      } catch (error) {
        if (quitadoFuera(error)) throw new MailHttpError(409, RETAINED_REMOVED);
        if (yaPedido(error)) throw new MailHttpError(409, RETAINED_ALREADY);
        throw error;
      }
      // Preparado ya está pedido: si la confirmación falla, el núcleo lo sigue intentando.
      // Se dice así, no como un envío fallido.
      let status: OutgoingStatus;
      try {
        status = await call<OutgoingStatus>('outbound.commit', { attempt });
      } catch {
        throw new MailHttpError(202, RETAINED_PENDING);
      }
      // Otro dispositivo lo quitó mientras estaba preparado aquí: no sale, y el núcleo
      // lo devolvió a Borradores. Decir «saldrá a su hora» era falso.
      if (status.Receipt?.canceled) throw new MailHttpError(409, RETAINED_REMOVED_DRAFT);
      return { releaseAt: status.ReleaseAt };
    },
    // Quitar uno de la lista sin enviarlo, en todos los dispositivos: el núcleo lo
    // cancela en el servidor de envío. Lo que ya se pidió enviar no se quita: está en
    // «Programados», y se cancela allí.
    discardRetained: async (id: string): Promise<void> => {
      try {
        await call('retained.outbound.discard', { id });
      } catch (error) {
        if (yaPedido(error)) throw new MailHttpError(409, RETAINED_ALREADY);
        throw error;
      }
    },
    // Cancelar no tira el mensaje: el núcleo lo devuelve entero a Borradores y dice
    // cuál es, para que «Deshacer» reabra ESE borrador (`handleUndoSend` en MailApp).
    cancelScheduled: async (id: string): Promise<{ canceled: boolean; draftId?: string }> => {
      const v = await call<{ draft?: string } | null>('scheduled.cancel', { id });
      return { canceled: true, ...(v?.draft ? { draftId: v.draft } : {}) };
    },
    rescheduleScheduled: async (id: string, when: string) => {
      await call('scheduled.reschedule', { id, when });
      return { id, releaseAt: when };
    },
    getUnsubscribe: unavailable as LegacyAPI['getUnsubscribe'],
    unsubscribe: unavailable as LegacyAPI['unsubscribe'],
    listSharedMailboxes: unavailable as LegacyAPI['listSharedMailboxes'],
    listSharedFolders: unavailable as LegacyAPI['listSharedFolders'],
    listSharedEmails: unavailable as LegacyAPI['listSharedEmails'],
    createSharedMailbox: unavailable as LegacyAPI['createSharedMailbox'],
    listGrants: unavailable as LegacyAPI['listGrants'],
    grantAccess: unavailable as LegacyAPI['grantAccess'],
    revokeAccess: unavailable as LegacyAPI['revokeAccess'],
    listDelegation: unavailable as LegacyAPI['listDelegation'],
    delegateAccess: unavailable as LegacyAPI['delegateAccess'],
    revokeDelegation: unavailable as LegacyAPI['revokeDelegation'],
    resolveIntent,
    remoteImageProxyUrl,
    searchContacts,
    cargarLibreta,
  };
  return api;
}
export type PrivateMailApi = ReturnType<typeof createPrivateMailApi>;
export const PrivateMailApiContext = createContext<PrivateMailApi | null>(null);
export function usePrivateMailApi(): PrivateMailApi {
  const value = useContext(PrivateMailApiContext);
  return value ?? (legacyMailApi as unknown as PrivateMailApi);
}

/**
 * Si el buzón que se ve está en la bóveda. Lo pone la puerta de la bóveda
 * (`VaultMailGate`), y no el API, porque lo que depende de ello no es el correo sino
 * lo que va por el SERVIDOR al lado: con el correo en la bóveda, «Clientes de correo»
 * falla siempre (deuda `mail-privado-drive-importar-imap`,
 * `packages/config/src/paridad.ts`) y no se ofrece, como en la app de Fyne: un cliente
 * IMAP lee el buzón del servidor y no puede abrir lo cifrado sin un puente local. Drive
 * sí: va contra el Drive de la bóveda (`DriveDeLaBovedaContext`, en
 * `driveDeLaBoveda.ts`). Y «Trae tus datos» también, desde el 2026-12-06: lo importado
 * entra por la cola cifrada de la cuenta.
 */
export const CorreoEnBovedaContext = createContext(false);
export function useCorreoEnBoveda(): boolean {
  return useContext(CorreoEnBovedaContext);
}
