/**
 * MessageReader — panel de lectura de CONVERSACIÓN tipo Gmail. Cabecera con el
 * asunto del hilo y la barra de acciones (Responder/Reenviar sobre el último
 * mensaje, intents del Hub, triaje del hilo completo). Debajo, los mensajes del
 * hilo apilados (antiguo→reciente): todos plegados salvo el más reciente
 * (expandido); cada uno se expande/pliega y carga su cuerpo (extracto/HTML del
 * SDK) bajo demanda. Usa solo componentes de @sytue/ui. docs/CONVENTIONS.md §11.
 */
import type { ComponentChildren, JSX } from 'preact';
import { imagenesEnLinea, resolverCidsEnLinea } from '../lib/cid.js';
import { neutralizarProxyEnCuerpo, reescribirImagenesRemotas } from '../lib/remoteImage.js';
import {
  useCallback,
  useContext,
  useEffect,
  useLayoutEffect,
  useMemo,
  useRef,
  useState,
} from 'preact/hooks';
import {
  Avatar,
  Badge,
  Button,
  Card,
  Dropdown,
  EmptyState,
  Icon,
  MenuItem,
  Skeleton,
  useToast,
  InlineHelp,
  cx,
  useTheme,
  Tag,
} from '@sytue/ui';
import { detalleRemitente, resumenRemitente } from '../lib/autenticacionRemitente.js';
import type {
  AttachmentMeta,
  EmailSummary,
  Label,
  Mailbox,
  MessageBody,
  UnsubscribeInfo,
} from '../client/mailApi.js';
import {
  attachmentDownloadUrl,
  rawDownloadUrl,
  remoteImageProxyUrl,
  resolveIntent,
  getMessageBody,
  getUnsubscribe,
  unsubscribe,
  senderLogoUrl,
  anadirAContactos,
  contactoDelRemitente,
  contactosRetenidos,
} from '../client/mailApi.js';
import { nombreDelContacto, ofrecerContacto } from '../lib/contactoRemitente.js';
import { ofrecerBloqueo } from '../lib/bloqueoRemitente.js';
import type { Locale } from '@sytue/i18n';
import type { ExternalMailAttachment } from '@sytue/api-clients';
import { appUrl, orgActual } from '@sytue/config';
import { useT, type T } from '../i18n/index.js';
import {
  addressToField,
  displayName,
  joinAddresses,
  fullDate,
  fechaLargaConHace,
  shortDate,
  formatBytes,
  mailboxLabel,
  conversationLabels,
  hasRemoteContent,
  labelDot,
  textoParaRooms,
  abrirTrasPeticion,
  type Conversation,
  type ReplyMode,
} from './utils.js';
import { Glyph } from './glyphs.js';
import { TextoConCita } from './TextoConCita.js';
import { InvitacionCalendario } from './InvitacionCalendario.js';
import { leerInvitacion } from '../lib/invitacion.js';
import {
  CSP_CUERPO_CORREO,
  documentoDeImpresion,
  imprimirEnMarco,
  type MensajeParaImprimir,
} from './imprimirCorreo.js';
import { atajoConMayus } from './hojaDeAtajos.js';
import { origenExterno, type OrigenExterno } from './vistaExterna.js';
import { usePrivateMailApi, type PrivateMailApi } from '../client/privateMailApi.js';
import { claveDelMotivo, motivoDe, useDriveDeLaBoveda } from '../client/driveDeLaBoveda.js';
import { avisoDeFallo } from '@sytue/shell/vault';
import { PosponerMenu } from './PosponerMenu.js';
import {
  ConfianzaImagenes,
  SIN_CONFIANZA,
  imagenesSinPreguntar,
  remitenteConfiable,
  type ConfianzaDeImagenes,
  type ContextoDelRemitente,
} from './confianzaImagenes.js';

/**
 * Un mensaje de una cuenta externa, leído del proveedor (`GET /external-mail/{id}/message`):
 * su cuerpo y sus adjuntos, que llegan con sus bytes. No hay .eml en Sytue que bajar.
 */
export interface CuerpoExterno extends MessageBody {
  adjuntos: ExternalMailAttachment[];
}

/** Lo que el lector tiene de un mensaje abierto: de Sytue, o de una cuenta externa. */
type CuerpoLeido = MessageBody & { adjuntos?: ExternalMailAttachment[] };

/** Guarda un adjunto externo, que ya trae sus bytes en base64. */
function guardarAdjuntoExterno(adjunto: ExternalMailAttachment): void {
  if (!adjunto.content_base64) return;
  const binario = atob(adjunto.content_base64);
  const bytes = Uint8Array.from(binario, (c) => c.charCodeAt(0));
  const url = URL.createObjectURL(new Blob([bytes], { type: 'application/octet-stream' }));
  const enlace = document.createElement('a');
  enlace.href = url;
  enlace.download = adjunto.name;
  enlace.click();
  window.setTimeout(() => URL.revokeObjectURL(url), 1000);
}

/**
 * Anclas de los atajos «l» (Etiquetar) y «v» (Mover a…): MailApp pulsa el disparador
 * del menú por este atributo. Van aquí, junto a lo que las pinta, para que cambiar el
 * marcado obligue a mirar el atajo.
 */
export const ATAJO_ETIQUETAR = 'etiquetar';
export const ATAJO_MOVER = 'mover';

/** El selector del disparador que pulsa un atajo del lector («l» o «v»); null si no es suyo. */
export function disparadorDeAtajo(tecla: string): string | null {
  const ancla = tecla === 'l' ? ATAJO_ETIQUETAR : tecla === 'v' ? ATAJO_MOVER : null;
  return ancla ? `[data-atajo="${ancla}"]` : null;
}

interface Props {
  /** Lectura pura: responder conserva un borrador, el resto exige servidor. */
  readOnly?: boolean;
  /** Idioma ya negociado en el servidor; llega por props desde la isla raíz. */
  locale: Locale;
  conversation: Conversation | null;
  /**
   * Hilo COMPLETO (reciente→antiguo), atravesando carpetas: incluye lo que
   * `conversation` no puede ver por venir de una sola carpeta —tu respuesta en
   * Enviados, lo archivado—. Ausente ⇒ solo los mensajes de la carpeta.
   *
   * Solo afecta a lo que se MUESTRA. Las acciones (archivar, mover, etiquetar)
   * siguen recibiendo `conversation`, la de la vista: archivar un hilo no debe
   * sacar tu copia de Enviados de su carpeta.
   */
  threadMessages?: EmailSummary[] | null;
  /** Abre el compositor prerelleno para Responder / Responder a todos / Reenviar.
   *  `bodyText` es el cuerpo completo si el lector ya lo cargó (cita íntegra). */
  onReply: (email: EmailSummary, mode: ReplyMode, bodyText?: string) => void;
  /** Abre la redaccion (CTA del estado vacio del lector). */
  onCompose: () => void;
  /**
   * Escribe a una dirección desde Sytue: la de un enlace `mailto:` del cuerpo. Sin
   * ella, el enlace lo abre el programa de correo del sistema.
   */
  onWriteTo?: ((address: string) => void) | undefined;
  /** Triaje del hilo: estrella, no leído, archivar/papelera (null = sin destino) y «Mover a…». */
  onToggleFlag: (conv: Conversation) => void;
  onMarkUnread: (conv: Conversation) => void;
  /** «Crear una regla para este remitente»: abre el asistente de reglas ya relleno. */
  onCreateRule?: ((conv: Conversation) => void) | undefined;
  /**
   * «Bloquear a …»: crea la regla «de esta dirección → Spam» y mueve el hilo a Spam
   * (MAIL-13). Null o ausente donde no aplica: buzón compartido, cuenta externa, Spam.
   */
  onBlock?: ((conv: Conversation) => void) | null | undefined;
  /** «Buscar correos de esta persona»: busca lo que ha mandado esa dirección. */
  onSearchSender?: ((email: string) => void) | undefined;
  onArchive: ((conv: Conversation) => void) | null;
  onTrash: ((conv: Conversation) => void) | null;
  /** «Marcar como spam» (mueve el hilo a Spam); null si no aplica (ya en Spam). */
  onSpam: ((conv: Conversation) => void) | null;
  /** «No es spam» (devuelve el hilo a Recibidos); null salvo en la carpeta Spam. */
  onNotSpam: ((conv: Conversation) => void) | null;
  /** El hilo está en la carpeta de spam: sin logos de remitente, como en la lista. */
  enSpam?: boolean;
  /** Borrado definitivo del hilo (solo en papelera/spam); la confirmación es del padre. */
  onPurge: ((conv: Conversation) => void) | null;
  onMove: (conv: Conversation, dest: Mailbox) => void;
  /** Destinos del menú «Mover a…» (sin la carpeta actual ni Borradores). */
  moveTargets: Mailbox[];
  /** Registro de etiquetas de la cuenta (para el menú «Etiquetar» y los chips). */
  labels: Label[];
  /** Aplica/quita una etiqueta a TODO el hilo abierto (N mensajes, en lote). */
  onToggleLabel: (conv: Conversation, labelId: string, add: boolean) => void;
  /**
   * Lee un mensaje de una cuenta externa (su id sale de `idExterno`). Con uno así
   * abierto, el lector deja fuera lo que solo existe en Sytue: crear un evento, darse
   * de baja, compartir en Rooms, reglas, etiquetas, guardar en Drive y el original.
   */
  cuerpoExterno?: ((origen: OrigenExterno) => Promise<CuerpoExterno>) | undefined;
  /**
   * «Posponer» el hilo hasta una fecha (sale de Recibidos y vuelve entonces, sin
   * leer). null/ausente: no se ofrece (fuera de Recibidos y de Pospuestos, en una
   * cuenta externa, en un buzón compartido).
   */
  onSnooze?: ((conv: Conversation, until: Date) => void) | null | undefined;
  /** Hasta cuándo está pospuesto el hilo abierto (ISO), para la franja; null si no lo está. */
  snoozedUntil?: string | null | undefined;
  /** «Volver a Recibidos»: quita la posposición ya. Sale en la franja del pospuesto. */
  onUnsnooze?: ((conv: Conversation) => void) | null | undefined;
  /** El hilo abierto está silenciado: franja con «Dejar de silenciar». */
  muted?: boolean;
  /** Silenciar o dejar de silenciar el hilo; null/ausente: no se ofrece. */
  onMute?: ((conv: Conversation, muted: boolean) => void) | null | undefined;
  /**
   * Remitentes de confianza de la cuenta y cómo añadir uno: sus imágenes se abren sin
   * preguntar. Ausente, nadie lo es y no se ofrece (ver confianzaImagenes.ts).
   */
  confianza?: ConfianzaDeImagenes | undefined;
  /**
   * Pasar a la conversación de al lado sin volver a la lista: lo que hacen j/k, en
   * dos botones para quien lee con el dedo. `null` en un extremo apaga ese botón;
   * `cargando` es la página siguiente en camino tras pulsar «Más antigua» en la
   * última cargada. Ausente, no se pintan.
   */
  navegacion?: NavegacionDelLector | undefined;
  /**
   * Las direcciones propias (principal, alias, buzones con envío y cuentas externas):
   * a uno mismo no se le ofrece «Añadir a Contactos». Ausente, ninguna.
   */
  propias?: readonly string[] | undefined;
}

const SIN_PROPIAS: readonly string[] = [];

/** Los botones «Más reciente» / «Más antigua» de la cabecera (ver la prop). */
export interface NavegacionDelLector {
  anterior: (() => void) | null;
  siguiente: (() => void) | null;
  cargando?: boolean;
}

export function MessageReader({
  readOnly = false,
  locale,
  conversation,
  threadMessages = null,
  onReply,
  onCompose,
  onWriteTo,
  onToggleFlag,
  onMarkUnread,
  onCreateRule,
  onBlock,
  onSearchSender,
  onArchive,
  onTrash,
  onSpam,
  onNotSpam,
  enSpam = false,
  onPurge,
  onMove,
  moveTargets,
  labels,
  onToggleLabel,
  cuerpoExterno,
  onSnooze = null,
  snoozedUntil = null,
  onUnsnooze = null,
  muted = false,
  onMute = null,
  confianza,
  navegacion,
  propias = SIN_PROPIAS,
}: Props): JSX.Element {
  const t = useT(locale);
  const toast = useToast();
  const [creatingEvent, setCreatingEvent] = useState(false);
  const [sharingRooms, setSharingRooms] = useState(false);
  const [printing, setPrinting] = useState(false);
  // «Expandir todo / Plegar todo»: qué tarjetas del hilo están desplegadas (lo dice
  // cada una al cambiar) y la última orden, que las tarjetas obedecen al llegar.
  const [abiertos, setAbiertos] = useState<ReadonlySet<string>>(() => new Set());
  const [orden, setOrden] = useState<OrdenDelHilo | null>(null);
  const alExpandir = useCallback((id: string, abierto: boolean) => {
    setAbiertos((antes) => {
      if (antes.has(id) === abierto) return antes;
      const ahora = new Set(antes);
      if (abierto) ahora.add(id);
      else ahora.delete(id);
      return ahora;
    });
  }, []);

  // Mensajes que se PINTAN, reciente→antiguo: el hilo completo si el servidor lo
  // dio (atraviesa carpetas), y si no los de la carpeta. Las acciones siguen
  // yendo contra `conversation` (ver la prop threadMessages).
  const shown = threadMessages ?? conversation?.messages ?? [];

  // Último mensaje del hilo (más reciente): define asunto, acciones y cita de la
  // respuesta. Se carga su cuerpo a nivel de lector para la cita y para el
  // mensaje expandido por defecto (evita doble carga: se le pasa como prefetch).
  // Sale del hilo completo: responder cita lo ÚLTIMO que se dijo, aunque lo
  // último fuera tu propia respuesta desde Enviados.
  const latest = shown[0] ?? conversation?.latest ?? null;
  const latestId = latest?.id ?? null;
  // Un mensaje de una cuenta externa: lo de Sytue (eventos, baja, Rooms, etiquetas)
  // no existe para él.
  const externo = latestId !== null && origenExterno(latestId) !== null;
  // Quien escribe el hilo según la carpeta que se mira, como «Crear una regla»: el
  // último del hilo completo podría ser tu propia respuesta desde Enviados.
  const remitente = conversation?.latest.from[0]?.email?.trim() ?? '';
  const nombreRemitente = conversation?.latest.from[0]?.name ?? '';

  // «Añadir a Contactos» / «Ver en Contactos» (MAIL-12). Se pregunta a Contacts al abrir
  // el hilo si ya lo tiene: con ficha, la entrada abre esa ficha; sin ella, la crea.
  // Mientras no contesta se ofrece «Añadir», que no duplica (el BFF mira antes de crear).
  const ofreceContacto = !readOnly && ofrecerContacto(remitente, { enSpam, propias });
  const ofreceBloqueo = !readOnly && !externo && ofrecerBloqueo(remitente, { enSpam, propias });
  const [fichaRemitente, setFichaRemitente] = useState<{ correo: string; id: string } | null>(null);
  const [anadiendoContacto, setAnadiendoContacto] = useState(false);
  const idFicha =
    fichaRemitente && fichaRemitente.correo === remitente.toLowerCase() ? fichaRemitente.id : null;
  useEffect(() => {
    if (!ofreceContacto) return;
    let vigente = true;
    const correo = remitente.toLowerCase();
    void contactoDelRemitente(remitente).then((id) => {
      if (vigente && id) setFichaRemitente({ correo, id });
    });
    return () => {
      vigente = false;
    };
  }, [remitente, ofreceContacto]);
  const [latestBody, setLatestBody] = useState<CuerpoLeido | null>(null);
  // El lector externo por ref: MailApp lo crea en cada pintada, y como dependencia
  // volvería a pedir el cuerpo en cada una.
  const cuerpoExternoRef = useRef(cuerpoExterno);
  useLayoutEffect(() => {
    cuerpoExternoRef.current = cuerpoExterno;
  });
  const api = usePrivateMailApi();
  useEffect(() => {
    setLatestBody(null);
    if (!latestId) return;
    let vigente = true;
    let leido: CuerpoLeido | null = null;
    leerCuerpo(latestId, cuerpoExternoRef.current, api.getMessageBody)
      .then((b) => {
        if (vigente) {
          leido = b;
          setLatestBody(b);
        } else b.release?.();
      })
      .catch(() => {
        /* degrada al extracto */
      });
    return () => {
      vigente = false;
      // Las imágenes que la bóveda descifró para este mensaje se sueltan al dejarlo.
      leido?.release?.();
    };
  }, [latestId, api]);

  // ¿Ofrece el correo darse de baja? (List-Unsubscribe / RFC 8058). Solo booleanos:
  // la URL/dirección nunca llega al navegador; el POST la ejecuta por id en el server.
  const [unsub, setUnsub] = useState<UnsubscribeInfo | null>(null);
  const [unsubBusy, setUnsubBusy] = useState(false);
  useEffect(() => {
    setUnsub(null);
    if (!latestId || origenExterno(latestId)) return;
    let vigente = true;
    getUnsubscribe(latestId)
      .then((u) => vigente && setUnsub(u))
      .catch(() => {
        /* sin método de baja: no se muestra el botón */
      });
    return () => {
      vigente = false;
    };
  }, [latestId]);

  // Darse de baja: el servidor elige el método seguro (one-click https SSRF-safe o
  // enviar el correo al mailto). Muestra el resultado sin romper la vista.
  async function handleUnsubscribe(): Promise<void> {
    if (!latest || unsubBusy) return;
    setUnsubBusy(true);
    try {
      const { status } = await unsubscribe(latest.id);
      if (status === 'failed') {
        toast.notify({ tone: 'danger', title: t('reader.unsubscribeFailed') });
      } else {
        toast.notify({
          tone: 'success',
          title: status === 'sent' ? t('reader.unsubscribeSent') : t('reader.unsubscribeDone'),
        });
        setUnsub(null); // ya no hay acción pendiente: oculta el botón
      }
    } catch {
      toast.notify({ tone: 'danger', title: t('reader.unsubscribeFailed') });
    } finally {
      setUnsubBusy(false);
    }
  }

  /** Sytue Contacts en otra pestaña: la ficha `ruta`, o su portada con `''`. */
  function abrirContactos(ruta: string): void {
    window.open(
      appUrl('contacts', ruta, orgActual(import.meta.env.BASE_URL)),
      '_blank',
      'noopener',
    );
  }

  function verContacto(id: string): void {
    abrirContactos(`/contacts/${encodeURIComponent(id)}`);
  }

  async function handleAnadirContacto(): Promise<void> {
    if (anadiendoContacto || !remitente) return;
    const correo = remitente.toLowerCase();
    setAnadiendoContacto(true);
    try {
      const { id } = await anadirAContactos(
        nombreDelContacto(nombreRemitente, remitente),
        remitente,
      );
      setFichaRemitente({ correo, id });
      toast.notify({
        tone: 'success',
        title: t('reader.addedToContacts'),
        action: { label: t('reader.viewContact'), onClick: () => verContacto(id) },
      });
    } catch (err) {
      if (contactosRetenidos(err)) {
        // La fuente de Contacts está retenida (ADR 0091): la libreta es la copia
        // congelada y no admite altas. Se dice por qué con el texto de las vistas que no
        // sueltan, y se lleva a Contacts, cuya portada ofrece soltar con su casilla. Mail
        // no suelta: solo hay un sitio que suelta por producto. Aviso de advertencia, que
        // se queda hasta cerrarlo: hay que leerlo entero.
        toast.notify({
          tone: 'warning',
          title: t('reader.addToContactsFailed'),
          description: t('vault.releaseElsewhere'),
          action: {
            label: t('compose.addressBookOpenContacts'),
            onClick: () => abrirContactos(''),
          },
        });
      } else {
        toast.notify({ tone: 'danger', title: t('reader.addToContactsFailed') });
      }
    } finally {
      setAnadiendoContacto(false);
    }
  }

  if (!conversation || !latest) {
    return (
      <EmptyState
        class="h-full"
        title={t('reader.emptyTitle')}
        description={t('reader.emptyDescription')}
        spot="emptyMail"
        action={
          <Button
            variant="primary"
            size="sm"
            leadingIcon={<Icon name="plus" />}
            onClick={onCompose}
          >
            {t('nav.compose')}
          </Button>
        }
      />
    );
  }

  // Intent del Hub «crear evento desde correo»: el Hub compone el deep-link al
  // compositor de Sytue Calendar prerellenado (asunto → título, cuerpo → notas,
  // participantes → invitados). Calendar lee la URL, sanea y abre el modal.
  async function handleCreateEvent(): Promise<void> {
    if (!latest) return;
    setCreatingEvent(true);
    try {
      // Invitados = participantes del hilo (remitentes + destinatarios), deduplicados.
      const attendees = Array.from(
        new Set(
          [...latest.from, ...latest.to].map((a) => a.email.trim().toLowerCase()).filter(Boolean),
        ),
      ).join(',');
      // La pestaña se abre en el clic y recibe el deep-link al llegar (ver
      // `abrirTrasPeticion`); sin deep-link el evento ya está creado.
      const abierta = await abrirTrasPeticion(async () => {
        const result = await resolveIntent({
          type: 'create-event-from-mail',
          params: {
            message_id: latest.id,
            subject: latest.subject ?? '',
            body: latest.preview ?? '',
            ...(attendees ? { attendees } : {}),
          },
        });
        return result.url;
      });
      if (!abierta) toast.notify({ tone: 'success', title: t('reader.eventCreated') });
    } catch {
      toast.notify({ tone: 'danger', title: t('reader.eventFailed') });
    } finally {
      setCreatingEvent(false);
    }
  }

  // «Compartir en Rooms» (intent share-to-chat, como Drive): el Hub compone el
  // deep-link a la pantalla de compartir de Sytue Rooms con el asunto y el enlace del
  // correo; allí se elige la sala y se publica. Se abre en otra pestaña, como «Crear
  // evento»: compartir no es motivo para perder el correo que se estaba leyendo.
  async function copiarDireccion(direccion: string): Promise<void> {
    try {
      await navigator.clipboard.writeText(direccion);
      toast.notify({ tone: 'success', title: t('reader.addressCopied') });
    } catch {
      toast.notify({ tone: 'danger', title: t('reader.copyAddressFailed') });
    }
  }

  async function handleShareToRooms(): Promise<void> {
    if (!latest || sharingRooms) return;
    setSharingRooms(true);
    try {
      const abierta = await abrirTrasPeticion(async () => {
        const result = await resolveIntent({
          type: 'share-to-chat',
          params: {
            source: 'mail',
            id: latest.id,
            text: textoParaRooms(
              latest.subject || t('common.noSubject'),
              latest.id,
              orgActual(import.meta.env.BASE_URL),
            ),
          },
        });
        return result.url;
      });
      if (!abierta) throw new Error('sin deep-link');
    } catch {
      toast.notify({ tone: 'danger', title: t('reader.roomsFailed') });
    } finally {
      setSharingRooms(false);
    }
  }

  // Mensajes en orden de lectura (antiguo → reciente). La lista viene reciente→antiguo.
  const ordered = [...shown].reverse();

  // «Imprimir»: el hilo ENTERO, también los mensajes plegados, como Gmail. Los
  // cuerpos que el lector no ha abierto se piden ahora; el que falle sale con su
  // extracto antes que dejar sin imprimir el resto (ver imprimirCorreo.ts).
  async function handlePrint(): Promise<void> {
    if (!latest || printing) return;
    setPrinting(true);
    const soltar: (() => void)[] = [];
    try {
      const mensajes = await Promise.all(
        ordered.map((msg) =>
          mensajeParaImprimir({
            t,
            locale,
            email: msg,
            cuerpo: msg.id === latest.id ? latestBody : null,
            cuerpoExterno: cuerpoExternoRef.current,
            api,
            alSoltar: (f) => soltar.push(f),
            confiados: (confianza ?? SIN_CONFIANZA).confiados,
            enSpam,
          }),
        ),
      );
      await imprimirEnMarco(
        documentoDeImpresion({
          idioma: locale,
          asunto: latest.subject || t('common.noSubject'),
          mensajes,
        }),
      );
    } catch {
      toast.notify({ tone: 'danger', title: t('reader.printFailed') });
    } finally {
      // El documento de impresión ya cargó sus imágenes: lo descifrado para él sobra.
      for (const f of soltar) f();
      setPrinting(false);
    }
  }

  const count = ordered.length;
  const todasAbiertas = ordered.every((m) => abiertos.has(m.id));

  // Etiquetas aplicadas al hilo (unión de las de sus mensajes) y su conjunto de
  // ids, para pintar los chips y marcar el estado en el menú «Etiquetar».
  const appliedLabels = conversationLabels(conversation, labels);
  const appliedIds = new Set(appliedLabels.map((l) => l.id));

  return (
    <div class="flex h-full flex-col">
      {/* `bg-surface`: el mismo fondo que la cabecera de la carpeta (SectionHeader de
          MessageList). Sin ella heredaba el papel del fondo de página, y la cabecera
          del asunto se leía como una franja distinta de la de arriba, aunque las dos
          son la cabecera de la misma vista. */}
      {/* En el teléfono (<640) el canalón es el `px-4` de la lista y no `px-6`: con 24
          por lado a la barra no le cabían sus botones y se partía en cuatro filas —medio
          teléfono— antes de ver el mensaje. */}
      <header class="bg-surface border-border shrink-0 border-b px-4 py-4 sm:px-6 sm:py-5">
        {/* Rejilla y no flex: en el teléfono la cuenta de mensajes baja BAJO el asunto
            (misma columna), y el asunto se queda con todo el ancho que dejan las flechas.
            En línea con él, lo partía en tres renglones de dos palabras. Desde `sm:`,
            los tres en una fila, como estaban. */}
        <div class="grid grid-cols-[minmax(0,1fr)_auto] items-baseline gap-x-2 gap-y-0.5 sm:grid-cols-[minmax(0,1fr)_auto_auto]">
          {/* h2: el h1 de la pagina es la carpeta (SectionHeader de MessageList). */}
          <h2 class="sytue-h3 text-text col-start-1 row-start-1 min-w-0 [overflow-wrap:anywhere]">
            {latest.subject || t('common.noSubject')}
          </h2>
          {count > 1 ? (
            <span class="text-text-subtle col-start-1 row-start-2 text-sm tabular-nums sm:col-start-2 sm:row-start-1">
              {t('reader.messageCount', { count })}
            </span>
          ) : null}
          {/* En la fila del asunto y no en la barra de acciones: la barra ya está al
              límite de ancho (ver el menú «⋯») y dos botones más la partían en otra
              fila en un portátil. Aquí, arriba a la derecha, es donde los ponen Gmail
              y Apple Mail, y caben también en un teléfono, que es quien más los
              necesita: sin ellos, pasar a la siguiente era volver a la lista.
              `self-start`: con `items-baseline` un botón sin texto se apoyaría por
              su borde de abajo en la línea base del asunto. */}
          {navegacion ? (
            <span class="col-start-2 row-start-1 flex shrink-0 gap-1 self-start sm:col-start-3">
              <Button
                size="sm"
                variant="ghost"
                iconOnly
                aria-label={t('reader.newer')}
                // El atajo en el tooltip, como el resto de la cabecera.
                title={`${t('reader.newer')} (K)`}
                leadingIcon={<Icon name="chevronUp" size={16} />}
                disabled={!navegacion.anterior}
                onClick={() => navegacion.anterior?.()}
              />
              <Button
                size="sm"
                variant="ghost"
                iconOnly
                aria-label={t('reader.older')}
                title={`${t('reader.older')} (J)`}
                leadingIcon={<Icon name="chevronDown" size={16} />}
                disabled={!navegacion.siguiente}
                loading={navegacion.cargando ?? false}
                onClick={() => navegacion.siguiente?.()}
              />
            </span>
          ) : null}
        </div>
        {/* En <768px solo «Responder» conserva el rótulo; el resto queda en icono
            con su nombre accesible (`max-md:sr-only`). Con todos los rótulos, la
            barra ocupaba cuatro filas en un iPhone antes de ver el mensaje. */}
        <div class="mt-4 flex flex-wrap gap-2">
          <Button
            size="sm"
            variant="primary"
            onClick={() => onReply(latest, 'reply', latestBody?.text)}
            title={`${t('reader.reply')} (R)`}
            leadingIcon={<Glyph name="reply" />}
          >
            {t('reader.reply')}
          </Button>
          <Button
            size="sm"
            variant="secondary"
            onClick={() => onReply(latest, 'replyAll', latestBody?.text)}
            title={`${t('reader.replyAll')} (A)`}
            leadingIcon={<Glyph name="replyAll" />}
          >
            <span class="max-md:sr-only">{t('reader.replyAll')}</span>
          </Button>
          <Button
            size="sm"
            variant="secondary"
            onClick={() => onReply(latest, 'forward', latestBody?.text)}
            title={`${t('reader.forward')} (F)`}
            leadingIcon={<Glyph name="forward" />}
          >
            <span class="max-md:sr-only">{t('reader.forward')}</span>
          </Button>
          {!readOnly && !externo ? (
            <Button
              size="sm"
              variant="ghost"
              loading={creatingEvent}
              onClick={() => void handleCreateEvent()}
              leadingIcon={<Icon name="plus" />}
            >
              {/* Con rótulo también en el móvil: un «+» a secas junto a responder y
                  reenviar no dice qué añade. */}
              <span>{t('reader.createEvent')}</span>
            </Button>
          ) : null}
          {!readOnly && unsub && (unsub.oneClick || unsub.mailto) ? (
            <Button
              size="sm"
              variant="ghost"
              loading={unsubBusy}
              onClick={() => void handleUnsubscribe()}
              leadingIcon={<Glyph name="unsubscribe" />}
            >
              <span class="max-md:sr-only">{t('reader.unsubscribe')}</span>
            </Button>
          ) : null}

          {/* Triaje del hilo abierto, alineado a la derecha en pantallas anchas. En el
              teléfono va sin hueco —cada diana ya mide 44 y el glifo lleva su aire
              dentro— y «Etiquetar» y «Mover a» sin galón: así los siete caben en UNA
              fila de un teléfono de 360, en vez de dejar «Mover a» solo en otra. */}
          {!readOnly ? (
            <span
              class="ms-auto flex flex-wrap items-center gap-0 sm:gap-1"
              role="group"
              aria-label={t('reader.triageGroup')}
            >
              <Button
                size="sm"
                variant="ghost"
                iconOnly
                class={conversation.flagged ? 'text-warning-text' : undefined}
                aria-pressed={conversation.flagged}
                aria-label={conversation.flagged ? t('action.unstar') : t('action.star')}
                // El atajo va en el tooltip, no en el nombre accesible: un lector
                // de pantalla leería «(S)» en cada botón sin que sirva de nada.
                title={`${conversation.flagged ? t('action.unstar') : t('action.star')} (S)`}
                leadingIcon={<Glyph name="star" filled={conversation.flagged} />}
                onClick={() => onToggleFlag(conversation)}
              />
              {onArchive ? (
                <Button
                  size="sm"
                  variant="ghost"
                  iconOnly
                  aria-label={t('action.archive')}
                  title={`${t('action.archive')} (E)`}
                  leadingIcon={<Glyph name="archive" />}
                  onClick={() => onArchive(conversation)}
                />
              ) : null}
              {/* Posponer, junto a archivar: es la otra forma de sacar algo de la
                  Entrada, con fecha de vuelta. Ya pospuesto, cambia la fecha. */}
              {onSnooze ? (
                <PosponerMenu
                  locale={locale}
                  {...(snoozedUntil ? { rotulo: t('snooze.change') } : {})}
                  onPosponer={(fecha) => onSnooze(conversation, fecha)}
                />
              ) : null}
              {onTrash ? (
                <Button
                  size="sm"
                  variant="ghost"
                  iconOnly
                  aria-label={t('action.trash')}
                  title={`${t('action.trash')} (#)`}
                  leadingIcon={<Glyph name="trash" />}
                  onClick={() => onTrash(conversation)}
                />
              ) : null}
              {onNotSpam ? (
                <Button
                  size="sm"
                  variant="ghost"
                  leadingIcon={<Glyph name="spam" />}
                  onClick={() => onNotSpam(conversation)}
                >
                  {t('action.notSpam')}
                </Button>
              ) : null}
              {/* MENÚ DE DESBORDAMIENTO. Esta cabecera llegó a tener once
                  controles en una sola fila con `flex-wrap`: con el panel del
                  lector entre 600 y 700 px —dos columnas en un portátil— se
                  partía en TRES filas y empujaba el mensaje fuera de la pantalla,
                  que es justo lo que se ha abierto a leer.
                  Se quedan fuera las tres menos frecuentes: marcar como no leído,
                  marcar como spam y borrar definitivamente. Destacar, archivar y
                  papelera siguen a un clic porque son el triaje de todos los días,
                  y las dos primeras tienen además atajo de teclado (E y #). */}
              <Dropdown
                label={t('reader.moreActions')}
                align="end"
                trigger={(props) => (
                  <Button
                    size="sm"
                    variant="ghost"
                    iconOnly
                    aria-label={t('reader.moreActions')}
                    title={t('reader.moreActions')}
                    leadingIcon={<Icon name="ellipsis" size={16} />}
                    {...props}
                  />
                )}
              >
                <MenuItem
                  icon={<Glyph name="unread" />}
                  // Los atajos, en el tooltip como los botones de arriba (Gmail).
                  title={`${t('action.markUnread')} (${atajoConMayus(t, 'U')})`}
                  onClick={() => onMarkUnread(conversation)}
                >
                  {t('action.markUnread')}
                </MenuItem>
                <MenuItem
                  icon={<Glyph name="print" />}
                  disabled={printing}
                  onClick={() => void handlePrint()}
                >
                  {t('reader.print')}
                </MenuItem>
                {!externo ? (
                  <MenuItem
                    icon={<Glyph name="forward" />}
                    disabled={sharingRooms}
                    onClick={() => void handleShareToRooms()}
                  >
                    {t('reader.shareToRooms')}
                  </MenuItem>
                ) : null}
                {onCreateRule && !externo ? (
                  <MenuItem
                    icon={<Glyph name="folder" />}
                    onClick={() => onCreateRule(conversation)}
                  >
                    {t('reader.createRule')}
                  </MenuItem>
                ) : null}
                {onMute ? (
                  <MenuItem
                    icon={<Glyph name="mute" />}
                    onClick={() => onMute(conversation, !muted)}
                  >
                    {muted ? t('mute.unmute') : t('mute.action')}
                  </MenuItem>
                ) : null}
                {/* La búsqueda es la del servicio de Sytue: lo de una cuenta externa no
                    está en ella, y ofrecerlo daría «sin resultados» por respuesta. */}
                {/* La dirección tal cual, para pegarla en otro sitio (un formulario, un
                    chat): el nombre visible no siempre la deja ver. */}
                {remitente ? (
                  <MenuItem
                    icon={<Icon name="copies" size={16} />}
                    onClick={() => void copiarDireccion(remitente)}
                  >
                    {t('reader.copyAddress')}
                  </MenuItem>
                ) : null}
                {onSearchSender && !externo && remitente ? (
                  <MenuItem
                    icon={<Icon name="search" size={16} />}
                    onClick={() => onSearchSender(remitente)}
                  >
                    {t('reader.searchFromSender')}
                  </MenuItem>
                ) : null}
                {/* Ni en Spam, ni a un no-reply, ni a uno mismo (ver contactoRemitente.ts). */}
                {ofreceContacto ? (
                  idFicha ? (
                    <MenuItem
                      icon={<Icon name="userCheck" size={16} />}
                      onClick={() => verContacto(idFicha)}
                    >
                      {t('reader.viewInContacts')}
                    </MenuItem>
                  ) : (
                    <MenuItem
                      icon={<Icon name="user" size={16} />}
                      disabled={anadiendoContacto}
                      onClick={() => void handleAnadirContacto()}
                    >
                      {t('reader.addToContacts')}
                    </MenuItem>
                  )
                ) : null}
                {/* «Bloquear a …» va junto a «Marcar como spam», que es su pariente:
                    esto además manda a Spam lo que esa dirección escriba después. */}
                {onBlock && ofreceBloqueo ? (
                  <MenuItem icon={<Glyph name="spam" />} onClick={() => onBlock(conversation)}>
                    {t('reader.block', { sender: nombreRemitente.trim() || remitente })}
                  </MenuItem>
                ) : null}
                {onSpam ? (
                  <MenuItem
                    icon={<Glyph name="spam" />}
                    title={`${t('action.spam')} (!)`}
                    onClick={() => onSpam(conversation)}
                  >
                    {t('action.spam')}
                  </MenuItem>
                ) : null}
                {/* En la papelera, «mover a la papelera» ya no dice nada: lo que
                    hace falta es borrarlo de verdad, que además es lo único que
                    devuelve espacio de la cuota. Confirma el padre. */}
                {onPurge ? (
                  <MenuItem
                    danger
                    icon={<Glyph name="trash" />}
                    onClick={() => onPurge(conversation)}
                  >
                    {t('action.purge')}
                  </MenuItem>
                ) : null}
              </Dropdown>
              {!externo ? (
                <Dropdown
                  label={t('reader.labelConversation')}
                  align="end"
                  trigger={(p) => (
                    <Button
                      size="sm"
                      variant="ghost"
                      leadingIcon={<Glyph name="tag" />}
                      trailingIcon={<Icon name="chevronDown" size={16} class="max-sm:hidden" />}
                      data-atajo={ATAJO_ETIQUETAR}
                      {...p}
                    >
                      <span class="max-md:sr-only">{t('action.label')}</span>
                    </Button>
                  )}
                >
                  <div class="max-h-72 min-w-[220px] overflow-y-auto">
                    {labels.length === 0 ? (
                      <p class="text-text-subtle px-3 py-2 text-sm">{t('reader.noLabelsYet')}</p>
                    ) : (
                      labels.map((l) => {
                        const on = appliedIds.has(l.id);
                        return (
                          <MenuItem
                            key={l.id}
                            aria-pressed={on}
                            onClick={() => onToggleLabel(conversation, l.id, !on)}
                          >
                            <span class="flex flex-1 items-center gap-2">
                              <span
                                class="h-2.5 w-2.5 shrink-0 rounded-full"
                                style={{ background: labelDot(l.color) }}
                                aria-hidden="true"
                              />
                              <span class="flex-1 truncate">{l.name}</span>
                              {on ? (
                                <>
                                  <span class="sr-only">{t('reader.labelApplied')}</span>
                                  <Icon name="check" size={16} class="text-primary-text" />
                                </>
                              ) : null}
                            </span>
                          </MenuItem>
                        );
                      })
                    )}
                  </div>
                </Dropdown>
              ) : null}
              {moveTargets.length > 0 ? (
                <Dropdown
                  label={t('reader.moveToFolder')}
                  align="end"
                  trigger={(p) => (
                    <Button
                      size="sm"
                      variant="ghost"
                      leadingIcon={<Glyph name="folder" />}
                      trailingIcon={<Icon name="chevronDown" size={16} class="max-sm:hidden" />}
                      data-atajo={ATAJO_MOVER}
                      {...p}
                    >
                      <span class="max-md:sr-only">{t('action.moveTo')}</span>
                    </Button>
                  )}
                >
                  {/* Acotado: puede haber muchas carpetas; el menú hace scroll. */}
                  <div class="max-h-72 overflow-y-auto">
                    {moveTargets.map((m) => (
                      <MenuItem
                        key={m.id}
                        icon={<Glyph name="folder" />}
                        onClick={() => onMove(conversation, m)}
                      >
                        {mailboxLabel(t, m.name, m.role)}
                      </MenuItem>
                    ))}
                  </div>
                </Dropdown>
              ) : null}
            </span>
          ) : (
            // En solo lectura no hay triaje ni menú «Más acciones», pero imprimir
            // no cambia nada en el servidor: se sigue ofreciendo, a la derecha.
            <Button
              size="sm"
              variant="ghost"
              iconOnly
              class="ms-auto"
              aria-label={t('reader.print')}
              title={t('reader.print')}
              loading={printing}
              leadingIcon={<Glyph name="print" />}
              onClick={() => void handlePrint()}
            />
          )}
        </div>

        {/* El estado del hilo, con su salida a mano: sin la franja, un hilo
            pospuesto o silenciado no se distingue de uno cualquiera, y nadie
            recuerda dónde se deshacía. */}
        {snoozedUntil ? (
          <div class="mt-3 flex flex-wrap items-center gap-2">
            <InlineHelp tone="info" class="min-w-0 flex-1">
              {t('snooze.banner', { date: fullDate(locale, snoozedUntil) })}
            </InlineHelp>
            {onUnsnooze ? (
              <Button size="sm" variant="secondary" onClick={() => onUnsnooze(conversation)}>
                {t('snooze.unsnooze')}
              </Button>
            ) : null}
          </div>
        ) : null}
        {muted ? (
          <div class="mt-3 flex flex-wrap items-center gap-2">
            <InlineHelp tone="info" class="min-w-0 flex-1">
              {t('mute.banner')}
            </InlineHelp>
            {onMute ? (
              <Button size="sm" variant="secondary" onClick={() => onMute(conversation, false)}>
                {t('mute.unmute')}
              </Button>
            ) : null}
          </div>
        ) : null}

        {appliedLabels.length > 0 ? (
          <div
            class="mt-3 flex flex-wrap items-center gap-1.5"
            role="group"
            aria-label={t('reader.conversationLabels')}
          >
            {appliedLabels.map((l) =>
              readOnly ? (
                <Tag
                  key={l.id}
                  size="xs"
                  tone="muted"
                  dot={labelDot(l.color)}
                  maxWidth="max-w-[12rem]"
                >
                  {l.name}
                </Tag>
              ) : (
                <Tag
                  key={l.id}
                  size="xs"
                  tone="muted"
                  dot={labelDot(l.color)}
                  maxWidth="max-w-[12rem]"
                  onRemove={() => onToggleLabel(conversation, l.id, false)}
                  removeLabel={t('reader.removeLabel', { label: l.name })}
                >
                  {l.name}
                </Tag>
              ),
            )}
          </div>
        ) : null}
      </header>

      {/* El hilo crece CON el panel, no con un tope fijo. Antes la columna se
          quedaba en 48rem (768px) centrada: en una pantalla de 27" el correo
          ocupaba un tercio del lector y el resto era margen. Ahora el ancho es
          el 92% del panel (unidad de contenedor, no de ventana: la lista y el
          menú lateral ya se han llevado lo suyo), con un suelo de 44rem para que
          en portátiles no se estreche y un techo de 88rem para que en ultra
          panorámicas la línea de texto siga siendo legible. `min(100%, …)`
          evita el desbordamiento cuando el panel es más estrecho que el suelo.
          El fondo es el de la hoja: sobre papel, `bg-bg` es el gris del lienzo. */}
      {/* `sytue-reserva-flotante`: en escritorio el «+» de Redactar flota sobre el lector,
          y sin el hueco el final del último mensaje se quedaba debajo. */}
      <div class="sytue-reserva-flotante @container min-h-0 flex-1 overflow-y-auto bg-[var(--sytue-sheet-bg)] px-4 py-4 sm:px-6 sm:py-6 xl:px-8 2xl:px-10">
        <div class="mx-auto flex w-full max-w-[min(100%,clamp(44rem,92cqw,88rem))] flex-col gap-3">
          {/* En un hilo largo, abrir uno a uno los plegados para leerlo entero eran N
              clics; plegarlos todos, otros tantos. Arriba a la derecha del hilo, como
              «Ver como texto sin formato» en el cuerpo. */}
          {count > 1 ? (
            <div class="flex justify-end">
              <Button
                variant="ghost"
                size="sm"
                onClick={() =>
                  setOrden((antes) => ({ abrir: !todasAbiertas, vez: (antes?.vez ?? 0) + 1 }))
                }
              >
                {todasAbiertas ? t('reader.collapseAll') : t('reader.expandAll')}
              </Button>
            </div>
          ) : null}
          <ConfianzaImagenes.Provider value={confianza ?? SIN_CONFIANZA}>
            {ordered.map((msg) => (
              <ThreadMessage
                key={msg.id}
                t={t}
                locale={locale}
                email={msg}
                defaultExpanded={msg.id === latest.id}
                orden={orden}
                alExpandir={alExpandir}
                prefetchedBody={msg.id === latest.id ? latestBody : null}
                onReply={onReply}
                onWriteTo={onWriteTo}
                cuerpoExterno={cuerpoExterno}
                enSpam={enSpam}
              />
            ))}
          </ConfianzaImagenes.Provider>
        </div>
      </div>
    </div>
  );
}

/** Una orden de «Expandir todo» (abrir) o «Plegar todo»; `vez` la distingue de la anterior. */
interface OrdenDelHilo {
  abrir: boolean;
  vez: number;
}

/**
 * Un mensaje dentro del hilo: cabecera plegable (remitente · fecha · extracto) y,
 * al expandir, el cuerpo completo (cargado bajo demanda), sus adjuntos y acciones
 * compactas (Responder/Reenviar a ESE mensaje).
 */
function ThreadMessage({
  t,
  locale,
  email,
  defaultExpanded,
  orden,
  alExpandir,
  prefetchedBody,
  onReply,
  onWriteTo,
  cuerpoExterno,
  enSpam,
}: {
  /** `t` y `locale` bajan por props desde el lector: nunca se detecta aquí. */
  t: T;
  locale: Locale;
  email: EmailSummary;
  defaultExpanded: boolean;
  /** La última orden de «Expandir todo / Plegar todo» del lector. */
  orden: OrdenDelHilo | null;
  /** Dice al lector si esta tarjeta está desplegada, para el rótulo de esa orden. */
  alExpandir: (id: string, abierto: boolean) => void;
  prefetchedBody: CuerpoLeido | null;
  onReply: (email: EmailSummary, mode: ReplyMode, bodyText?: string) => void;
  onWriteTo?: ((address: string) => void) | undefined;
  cuerpoExterno?: ((origen: OrigenExterno) => Promise<CuerpoExterno>) | undefined;
  enSpam: boolean;
}): JSX.Element {
  const externo = origenExterno(email.id) !== null;
  const cuerpoExternoRef = useRef(cuerpoExterno);
  useLayoutEffect(() => {
    cuerpoExternoRef.current = cuerpoExterno;
  });
  const api = usePrivateMailApi();
  const [expanded, setExpanded] = useState(defaultExpanded);
  // Cada orden NUEVA de «Expandir todo / Plegar todo» manda sobre lo que se plegara a
  // mano; la que ya estaba al montar la tarjeta (otro hilo, o un mensaje que acaba de
  // llegar) no.
  const ordenVistaRef = useRef(orden?.vez ?? 0);
  useEffect(() => {
    if (!orden || orden.vez === ordenVistaRef.current) return;
    ordenVistaRef.current = orden.vez;
    setExpanded(orden.abrir);
  }, [orden]);
  useEffect(() => {
    alExpandir(email.id, expanded);
  }, [alExpandir, email.id, expanded]);
  useEffect(() => () => alExpandir(email.id, false), [alExpandir, email.id]);
  const [body, setBody] = useState<CuerpoLeido | null>(prefetchedBody);
  const [cuerpoFallido, setCuerpoFallido] = useState(false);
  const [attachments, setAttachments] = useState<AttachmentMeta[]>([]);
  // Índice del adjunto que se está guardando en Drive (null = ninguno). El trasvase
  // lo hace el servidor y puede tardar con un adjunto grande: sin esto, la persona
  // vuelve a pulsar y lo guarda dos veces.
  const [savingTo, setSavingTo] = useState<number | null>(null);
  // Con el buzón en la bóveda, el servidor no tiene el adjunto que guardar (y el Drive
  // del servidor está congelado): se guarda en el Drive de la bóveda desde aquí, con el
  // adjunto descifrado de la bóveda del correo (`client/driveCifrado.ts`).
  const driveBoveda = useDriveDeLaBoveda();
  const adjuntoDeBoveda = (api as Partial<PrivateMailApi>).attachmentBlob;
  const toast = useToast();
  const invitacion = useMemo(() => leerInvitacion(body?.calendar), [body?.calendar]);
  const { resolved } = useTheme();

  async function guardarEnDrive(index: number, a: AttachmentMeta): Promise<void> {
    if (savingTo !== null) return;
    setSavingTo(index);
    const enBoveda = !!driveBoveda && !!adjuntoDeBoveda && !origenExterno(email.id);
    try {
      let guardado: string;
      if (enBoveda) {
        // El Drive ya suele estar abierto (la puerta lo abre sola); si no, se espera.
        const [datos, drive, cifrado] = await Promise.all([
          adjuntoDeBoveda(email.id, index, a.type),
          driveBoveda.usar(),
          import('../client/driveCifrado.js'),
        ]);
        guardado = await cifrado.guardarAdjuntoEnDrive(drive, datos, a.name, a.type);
      } else {
        const res = await fetch('/api/attachment-to-drive', {
          method: 'POST',
          credentials: 'include',
          headers: { 'content-type': 'application/json' },
          body: JSON.stringify({ emailId: email.id, index }),
        });
        if (!res.ok) throw new Error(String(res.status));
        guardado = ((await res.json()) as { name: string }).name;
      }
      toast.notify({
        tone: 'success',
        title: t('reader.savedToDrive'),
        // El nombre GUARDADO, que no siempre es el del adjunto: si ya había otro
        // igual se guarda como «informe (2).pdf» y hay que decirlo, o la persona
        // lo busca por el nombre que vio en el correo y no lo encuentra.
        description: t('reader.savedToDriveIn', { name: guardado }),
      });
    } catch (error) {
      const clave = enBoveda ? claveDelMotivo(await motivoDe(error)) : null;
      // Con el Drive de la bóveda, una fusión en curso no deja guardar (ni abrirlo, si
      // la bóveda escribe su clave de firma): no es un fallo, se dice como la puerta.
      toast.notify(
        avisoDeFallo(enBoveda ? error : null, locale, {
          tone: 'danger',
          title: t('reader.saveToDriveFailed'),
          description: clave
            ? t(clave)
            : t('reader.saveToDriveFailedDescription', { name: a.name }),
        }),
      );
    } finally {
      setSavingTo(null);
    }
  }

  // Cuerpo completo bajo demanda al expandir (una vez). El extracto se usa mientras
  // carga o si falla: el mensaje nunca queda en blanco.
  useEffect(() => {
    if (prefetchedBody) setBody(prefetchedBody);
  }, [prefetchedBody]);
  useEffect(() => {
    if (!expanded || body) return;
    let vigente = true;
    leerCuerpo(email.id, cuerpoExternoRef.current, api.getMessageBody)
      .then((b) => {
        if (vigente) setBody(b);
        else b.release?.();
      })
      .catch(() => {
        /* degrada al extracto */
        if (vigente) setCuerpoFallido(true);
      });
    return () => {
      vigente = false;
    };
  }, [expanded, body, email.id, api]);
  // Lo que ESTE mensaje pidió se suelta al irse (el del último lo suelta el lector).
  useEffect(() => {
    if (!body || body === prefetchedBody) return;
    return () => body.release?.();
  }, [body, prefetchedBody]);

  // Metadatos de adjuntos al expandir un mensaje que los tenga. Los de una cuenta
  // externa llegan con el cuerpo, ya con sus bytes. Los de la bóveda también: su
  // cuerpo trae las partes (y las imágenes en línea ya descifradas), y pedirlas
  // aparte descifraría el mensaje otra vez. Por eso se espera a que el cuerpo
  // llegue —o falle— antes de pedirlas.
  useEffect(() => {
    const tieneCid = Boolean(body?.html && /cid:/i.test(body.html));
    if (!expanded || (!email.hasAttachment && !tieneCid) || externo) return;
    if (body?.attachments || (!body && !cuerpoFallido)) return;
    let vigente = true;
    api
      .listAttachments(email.id)
      .then((res) => vigente && setAttachments(res.attachments))
      .catch(() => {
        /* el bloque de adjuntos degrada a vacío */
      });
    return () => {
      vigente = false;
    };
  }, [expanded, email.hasAttachment, email.id, externo, body, cuerpoFallido, api]);
  const partes = useMemo(
    () => body?.attachments ?? (externo ? partesExternas(body?.adjuntos) : attachments),
    [body?.attachments, body?.adjuntos, externo, attachments],
  );

  const unread = !email.keywords.$seen;
  const resumen = resumenRemitente(email.senderAuth);

  // La firma criptográfica es parte del SOBRE, no un fichero que nadie decidiera
  // mandar: ofrecer «signature.asc · 0,8 kB ⬇» invita a bajar algo que no se abre
  // con nada. Se conserva el índice ORIGINAL porque la descarga va por posición
  // dentro del mensaje, y renumerar aquí bajaría el adjunto equivocado.
  const visibles = partes.map((a, i) => [a, i] as const).filter(([a]) => !esFirmaDeSobre(a));
  // Firmado y sin nada más: no hay bloque de adjuntos que enseñar. Sin esto se
  // caería al aviso «este mensaje trae adjuntos», que sería mentira.
  const soloFirmas = partes.length > 0 && visibles.length === 0;
  // En la bóveda el adjunto y el .eml se descifran aquí y se guardan desde la
  // página: un enlace al BFF daría el error del servicio, que no lee ese buzón.
  // Fuera de ella (sin `PrivateMailProvider`) no existen y se queda el enlace.
  const bajarAdjunto = (api as Partial<PrivateMailApi>).downloadAttachment;
  const bajarOriginal = (api as Partial<PrivateMailApi>).downloadOriginal;
  function guardar(bajar: () => Promise<void>, name: string): void {
    bajar().catch(() =>
      toast.notify({
        tone: 'danger',
        title: t('reader.downloadFailed'),
        description: t('reader.downloadFailedDescription', { name }),
      }),
    );
  }

  return (
    <Card
      raised={false}
      class={cx('overflow-hidden p-0', resolved === 'light' && 'sytue-correo-tarjeta-clara')}
    >
      <button
        type="button"
        class="hover:bg-bg-subtle sytue-focus-ring flex w-full items-start gap-3 px-5 py-4 text-left transition-colors duration-150"
        aria-expanded={expanded}
        onClick={() => setExpanded((v) => !v)}
      >
        <Avatar
          name={displayName(t, email.from)}
          src={enSpam ? undefined : senderLogoUrl(email.from[0]?.email)}
          logo
          size={expanded ? 'lg' : 'md'}
        />
        <span class="min-w-0 flex-1">
          <span class="flex items-baseline gap-3">
            {/* 400 y no 500 para el leído: contra el 600 del no leído, un escalón de
                100 no se distingue, y dentro de un hilo largo saber qué mensaje sigue
                sin abrir es justo lo que se busca. Mismo salto que en la lista. */}
            <span
              class={`min-w-0 flex-1 truncate ${unread ? 'text-text font-bold' : 'text-text font-normal'}`}
              title={displayName(t, email.from)}
            >
              {displayName(t, email.from)}
            </span>
            <time
              class={`shrink-0 text-sm whitespace-nowrap tabular-nums ${unread ? 'text-text font-semibold' : 'text-text-subtle font-normal'}`}
              dateTime={email.receivedAt}
              title={fullDate(locale, email.receivedAt)}
            >
              {expanded ? (
                <>
                  {/* La fecha larga solo cabe en escritorio: en el móvil aplastaba el
                      nombre del remitente hasta dejarlo en «D…». */}
                  <span class="max-md:hidden">{fechaLargaConHace(locale, email.receivedAt)}</span>
                  <span class="md:hidden">{shortDate(locale, email.receivedAt)}</span>
                </>
              ) : (
                shortDate(locale, email.receivedAt)
              )}
            </time>
          </span>
          {expanded ? (
            <>
              <span class="flex min-w-0 items-center gap-2">
                <span class="text-text-muted truncate text-sm" title={email.from[0]?.email}>
                  {email.from[0]?.email}
                </span>
                {resumen === 'verificado' && email.senderAuth ? (
                  <Badge
                    tone="success"
                    class="shrink-0 gap-1"
                    title={detalleRemitente(email.senderAuth)}
                  >
                    <Icon name="shield" size={12} aria-hidden="true" />
                    {t('reader.senderVerified')}
                  </Badge>
                ) : null}
              </span>
              {/* Para, Cc y —en lo propio que la traiga— Cco: sin el Cc no se sabía a
                  quién iba a llegar «Responder a todos». Una lista vacía no deja hueco. */}
              {(
                [
                  ['reader.to', email.to],
                  ['reader.cc', email.cc],
                  ['reader.bcc', email.bcc],
                ] as const
              ).map(([clave, lista]) =>
                lista?.length ? (
                  <span
                    key={clave}
                    class="text-text-subtle block truncate text-sm"
                    title={t(clave, { addresses: joinAddresses(lista) })}
                  >
                    {t(clave, { addresses: joinAddresses(lista) })}
                  </span>
                ) : null,
              )}
            </>
          ) : (
            <span class="text-text-subtle block truncate text-sm">
              {email.preview || t('list.noPreview')}
            </span>
          )}
        </span>
        <Icon
          name={expanded ? 'chevronUp' : 'chevronDown'}
          size={18}
          class="text-text-subtle mt-1 shrink-0"
        />
      </button>

      {expanded ? (
        <div class="px-5 pt-1 pb-5">
          {resumen === 'aviso' ? (
            // Antes del cuerpo y no en un tooltip: es lo que hay que leer ANTES de
            // pulsar un enlace del mensaje.
            <InlineHelp tone="warning" class="mb-3">
              {t('reader.senderWarning', {
                domain: email.from[0]?.email.split('@').pop() ?? '',
              })}
            </InlineHelp>
          ) : null}
          {/* Una invitación de fuera se contesta aquí (D-MAIL-04). En spam no: ahí
              no se ofrece actuar sobre lo que mande quien sea. Las cuentas externas
              no pasan por el BFF que relee el mensaje. */}
          {invitacion && !externo && !enSpam ? (
            <InvitacionCalendario
              t={t}
              locale={locale}
              emailId={email.id}
              invitacion={invitacion}
            />
          ) : null}
          <MessageBodyView
            t={t}
            body={body}
            preview={email.preview}
            emailId={email.id}
            adjuntos={partes}
            remitente={email.from[0]?.email}
            contexto={{ enSpam, autenticacion: resumen }}
            onWriteTo={onWriteTo}
          />
          {externo && body?.adjuntos?.length ? (
            <div class="border-border mt-6 border-t pt-4">
              <p class="sytue-overline text-text-subtle mb-2">
                {t('reader.attachmentCount', { count: body.adjuntos.length })}
              </p>
              <ul class="flex flex-col gap-2">
                {body.adjuntos.map((a, i) => (
                  <li key={a.id ?? i} class="flex min-w-0 items-center gap-2">
                    <Button
                      variant="secondary"
                      size="sm"
                      disabled={!a.content_base64}
                      title={t('reader.download', { name: a.name })}
                      trailingIcon={<Glyph name="download" size={16} />}
                      onClick={() => guardarAdjuntoExterno(a)}
                    >
                      <span class="truncate">{a.name}</span>
                      {a.size ? (
                        <span class="text-text-subtle shrink-0 tabular-nums">
                          {formatBytes(locale, a.size)}
                        </span>
                      ) : null}
                    </Button>
                  </li>
                ))}
              </ul>
            </div>
          ) : null}
          {!externo && email.hasAttachment && !soloFirmas ? (
            <div class="border-border mt-6 border-t pt-4">
              <p class="sytue-overline text-text-subtle mb-2">
                {visibles.length
                  ? t('reader.attachmentCount', { count: visibles.length })
                  : t('reader.attachments')}
              </p>
              {visibles.length ? (
                <ul class="flex flex-col gap-2">
                  {visibles.map(([a, i]) => (
                    // `flex-wrap`: si el nombre y «Guardar en Drive» no caben en un
                    // renglón, el botón baja y el nombre se queda con el ancho entero. En
                    // línea, en el teléfono el nombre se quedaba en seis letras.
                    <li key={i} class="flex min-w-0 flex-wrap items-center gap-x-2 gap-y-1">
                      <EnlaceDeDescarga
                        href={attachmentDownloadUrl(email.id, i)}
                        download={a.name}
                        bajar={
                          bajarAdjunto
                            ? () => guardar(() => bajarAdjunto(email.id, i, a.name, a.type), a.name)
                            : undefined
                        }
                        title={t('reader.download', { name: a.name })}
                        class="border-border bg-bg-subtle text-text hover:border-border-strong hover:bg-bg sytue-focus-ring inline-flex max-w-full min-w-0 items-center gap-3 rounded-md border px-3 py-2 text-sm transition-colors duration-150"
                      >
                        <span class="truncate">{a.name}</span>
                        <span class="text-text-subtle shrink-0 tabular-nums">
                          {formatBytes(locale, a.size)}
                        </span>
                        <Glyph name="download" size={16} class="text-text-subtle shrink-0" />
                      </EnlaceDeDescarga>
                      {/* Archivar un adjunto obligaba a bajarlo y volver a subirlo a
                          mano: el correo y el disco están en la misma suite. */}
                      <Button
                        variant="ghost"
                        size="sm"
                        disabled={savingTo === i}
                        loading={savingTo === i}
                        onClick={() => void guardarEnDrive(i, a)}
                        title={t('reader.saveToDrive')}
                      >
                        {t('reader.saveToDrive')}
                      </Button>
                    </li>
                  ))}
                </ul>
              ) : (
                <span class="border-border bg-bg-subtle text-text-muted inline-flex items-center gap-2 rounded-md border px-3 py-2 text-sm">
                  <Icon name="info" size={16} class="shrink-0" />
                  {t('reader.hasAttachments')}
                </span>
              )}
            </div>
          ) : null}
          <div class="mt-4 flex flex-wrap gap-2">
            <Button
              size="sm"
              variant="ghost"
              leadingIcon={<Glyph name="reply" />}
              onClick={() => onReply(email, 'reply', body?.text)}
            >
              {t('reader.reply')}
            </Button>
            <Button
              size="sm"
              variant="ghost"
              leadingIcon={<Glyph name="forward" />}
              onClick={() => onReply(email, 'forward', body?.text)}
            >
              {t('reader.forward')}
            </Button>
            {/* El mensaje ENTERO tal como llegó (.eml): cabeceras, firmas y
                adjuntos incluidos. Sirve para guardarlo como prueba, abrirlo en
                otro cliente o mandárselo a quien lo pida. Es un enlace y no un
                botón porque la descarga la lleva el navegador: sin estado que
                mantener aquí, y funciona con «guardar enlace como». */}
            {!externo ? (
              <EnlaceDeDescarga
                href={rawDownloadUrl(email.id, email.subject)}
                download=""
                bajar={
                  bajarOriginal
                    ? () =>
                        guardar(
                          () => bajarOriginal(email.id, email.subject),
                          t('reader.downloadOriginal'),
                        )
                    : undefined
                }
                class="text-text-muted hover:bg-bg-subtle hover:text-text sytue-focus-ring rounded-control inline-flex items-center gap-2 px-3 py-1.5 text-sm transition-colors duration-150"
                title={t('reader.downloadOriginalHint')}
              >
                <Glyph name="download" size={16} />
                {t('reader.downloadOriginal')}
              </EnlaceDeDescarga>
            ) : null}
          </div>
        </div>
      ) : null}
    </Card>
  );
}

/**
 * El cuerpo de un mensaje: del .eml de Sytue, o del proveedor si es de una cuenta
 * externa (con sus adjuntos). Sin lector externo, uno externo no se pide a Sytue
 * —su id no existe ahí—: se queda el extracto.
 *
 * El de Sytue lo lee `leerPropio`, que es el del buzón abierto (`usePrivateMailApi`):
 * en la bóveda, `mime.view` descifra el .eml en el navegador. Aquí se llamaba a
 * `/api/body` a pelo, y el servicio de correo no lee un buzón que ya está en la
 * bóveda: fallaba siempre, y el lector caía al extracto sin el formato del correo.
 */
function leerCuerpo(
  id: string,
  cuerpoExterno: ((origen: OrigenExterno) => Promise<CuerpoExterno>) | undefined,
  leerPropio: (id: string) => Promise<MessageBody> = getMessageBody,
): Promise<CuerpoLeido> {
  const origen = origenExterno(id);
  if (!origen) return leerPropio(id);
  return cuerpoExterno ? cuerpoExterno(origen) : Promise.reject(new Error('sin lector externo'));
}

/**
 * La URL de la parte `i` para PINTARLA. La bóveda la trae ya descifrada (`url`,
 * un `blob:` de esta página); si no, la sirve el BFF.
 */
function urlDeParte(emailId: string, partes: readonly AttachmentMeta[], i: number): string {
  return partes[i]?.url ?? attachmentDownloadUrl(emailId, i, true);
}

/**
 * Un mensaje del hilo tal como se imprime: lo mismo que pinta el lector al
 * expandirlo. El HTML pasa por los mismos pasos que en `MessageBodyView` y
 * `HtmlBody` (imágenes en línea, proxy neutralizado) y las remotas solo se
 * cargan si el remitente es de confianza: el permiso de «Mostrar imágenes» es de
 * la vista de ese mensaje y no se traslada a otro documento.
 */
async function mensajeParaImprimir({
  t,
  locale,
  email,
  cuerpo,
  cuerpoExterno,
  api,
  alSoltar,
  confiados,
  enSpam,
}: {
  t: T;
  locale: Locale;
  email: EmailSummary;
  /** El cuerpo que el lector ya tiene, si lo tiene: no se vuelve a pedir. */
  cuerpo: CuerpoLeido | null;
  cuerpoExterno: ((origen: OrigenExterno) => Promise<CuerpoExterno>) | undefined;
  /** El del buzón abierto: en la bóveda, el cuerpo y sus partes se descifran aquí. */
  api: Pick<PrivateMailApi, 'getMessageBody' | 'listAttachments'>;
  /** Recibe cómo soltar lo que se descifró para imprimir, una vez impreso. */
  alSoltar: (soltar: () => void) => void;
  confiados: ReadonlySet<string>;
  enSpam: boolean;
}): Promise<MensajeParaImprimir> {
  const externo = origenExterno(email.id) !== null;
  const leido =
    cuerpo ?? (await leerCuerpo(email.id, cuerpoExterno, api.getMessageBody).catch(() => null));
  if (leido && leido !== cuerpo && leido.release) alSoltar(leido.release);
  const body = leido;
  // La bóveda trae las partes con el cuerpo; el BFF, aparte; las cuentas externas en `adjuntos`.
  const tieneCid = Boolean(body?.html && /cid:/i.test(body.html));
  const partes: readonly AttachmentMeta[] =
    body?.attachments ??
    (externo
      ? partesExternas(body?.adjuntos)
      : email.hasAttachment || tieneCid
        ? await api
            .listAttachments(email.id)
            .then((r) => r.attachments)
            .catch(() => [] as AttachmentMeta[])
        : []);
  const remitente = email.from[0]?.email;
  const contexto: ContextoDelRemitente = {
    enSpam,
    autenticacion: resumenRemitente(email.senderAuth),
  };

  let html: string | null = null;
  if (body?.html?.trim()) {
    html = neutralizarProxyEnCuerpo(
      resolverCidsEnLinea(body.html, partes, (i) => urlDeParte(email.id, partes, i)),
    );
    if (imagenesSinPreguntar(remitente, contexto, confiados)) {
      html = reescribirImagenesRemotas(html, remoteImageProxyUrl);
    }
  }
  const imagenes = html
    ? []
    : imagenesEnLinea(partes).map(([a, i]) => ({
        src: urlDeParte(email.id, partes, i),
        alt: a.name || t('reader.attachments'),
      }));
  const nombres = externo
    ? (body?.adjuntos ?? []).map((a) => a.name)
    : partes.filter((a) => !esFirmaDeSobre(a)).map((a) => a.name);

  return {
    remitente: email.from[0]
      ? t('reader.from', { address: addressToField(email.from[0]) })
      : t('reader.unknownSender'),
    fecha: fullDate(locale, email.receivedAt),
    destinatarios: (
      [
        ['reader.to', email.to],
        ['reader.cc', email.cc],
        ['reader.bcc', email.bcc],
      ] as const
    ).flatMap(([clave, lista]) =>
      lista?.length ? [t(clave, { addresses: joinAddresses(lista) })] : [],
    ),
    html,
    texto: body?.text || email.preview,
    imagenes,
    adjuntos: nombres.length
      ? { titulo: t('reader.attachmentCount', { count: nombres.length }), nombres }
      : null,
  };
}

/**
 * Lo que se descarga desde el lector: un enlace al BFF o, en la bóveda, un botón
 * que lo descifra y lo guarda desde la página (`bajar`). Mismo aspecto en los dos.
 */
function EnlaceDeDescarga({
  href,
  download,
  bajar,
  title,
  class: clase,
  children,
}: {
  href: string;
  download: string;
  bajar: (() => void) | undefined;
  title: string;
  class: string;
  children: ComponentChildren;
}): JSX.Element {
  if (bajar) {
    return (
      <button type="button" class={clase} title={title} onClick={bajar}>
        {children}
      </button>
    );
  }
  return (
    <a href={href} download={download} title={title} class={clase}>
      {children}
    </a>
  );
}

/**
 * Cuerpo del correo. Prioridad: HTML completo (aislado en un iframe sandbox, sin
 * scripts) → texto completo → extracto del sobre mientras carga o si falla.
 *
 * El HTML va PRIMERO porque casi todo el correo que llega de fuera es
 * multipart/alternative: trae las dos partes, y la de texto es el respaldo que
 * su autor no escribió ni miró. Al preferirla, una factura, un boletín o
 * cualquier aviso con tablas y botones se veía como un muro de texto con las
 * URL crudas al final, mientras Apple Mail, Gmail y Outlook enseñaban la
 * maqueta. El aislamiento y el bloqueo de contenido remoto no cambian: los pone
 * HtmlBody.
 */
function MessageBodyView({
  t,
  body,
  preview,
  emailId,
  adjuntos,
  remitente,
  contexto,
  onWriteTo,
}: {
  t: T;
  body: MessageBody | null;
  preview: string;
  emailId: string;
  /** Partes del mensaje: de ahí salen las imágenes en línea que el cuerpo cita. */
  adjuntos: readonly AttachmentMeta[];
  /** La dirección del remitente: decide si sus imágenes se abren sin preguntar. */
  remitente?: string | undefined;
  contexto?: ContextoDelRemitente | undefined;
  onWriteTo?: ((address: string) => void) | undefined;
}): JSX.Element {
  // `trim()`: una parte HTML que solo trae saltos de línea no es un cuerpo, y
  // pintaría un marco vacío tapando el texto que sí llegó.
  if (body?.html?.trim()) {
    // LAS IMÁGENES EN LÍNEA SE RESUELVEN AQUÍ. Viajan como partes MIME aparte y
    // el cuerpo las cita con `<img src="cid:…">`; el navegador no sabe pedir un
    // `cid:`, así que se cambia por la URL de la parte. Sin esto la imagen sale
    // rota y el correo parece venir vacío.
    const html = resolverCidsEnLinea(body.html, adjuntos, (i) => urlDeParte(emailId, adjuntos, i));
    return (
      <CuerpoConFormato
        key={emailId}
        t={t}
        emailId={emailId}
        html={html}
        texto={body.text}
        remitente={remitente}
        contexto={contexto}
        onWriteTo={onWriteTo}
      />
    );
  }
  if (body?.text) {
    return (
      <>
        <TextoConCita t={t} texto={body.text} alEscribirA={onWriteTo} />
        <ImagenesDelCuerpo t={t} emailId={emailId} adjuntos={adjuntos} />
      </>
    );
  }
  if (preview) {
    return (
      <div>
        <p class="text-text text-base leading-relaxed [overflow-wrap:anywhere] whitespace-pre-wrap">
          {preview}
        </p>
        {body === null ? (
          // Aún cargando el cuerpo completo: el extracto puede estar truncado.
          <div class="mt-3" aria-hidden="true">
            <Skeleton width="60%" height="0.9rem" />
          </div>
        ) : null}
      </div>
    );
  }
  return (
    <p class="text-text-subtle text-base leading-relaxed italic">
      {body === null ? t('reader.loadingBody') : t('reader.noTextContent')}
    </p>
  );
}

/**
 * El cuerpo HTML con «Ver como texto sin formato»: la parte de texto que el propio
 * correo trae, sin maqueta, sin imágenes y con las direcciones de los enlaces a la
 * vista. Es lo que se mira ante un correo raro (qué dice de verdad, adónde lleva) y lo
 * que lee mejor quien no quiere la maqueta. Solo si el correo trae esa parte: no se
 * inventa desde el HTML. La app nativa lee siempre así.
 */
function CuerpoConFormato({
  t,
  emailId,
  html,
  texto,
  remitente,
  contexto,
  onWriteTo,
}: {
  t: T;
  emailId: string;
  html: string;
  texto?: string | undefined;
  remitente?: string | undefined;
  contexto?: ContextoDelRemitente | undefined;
  onWriteTo?: ((address: string) => void) | undefined;
}): JSX.Element {
  const [plano, setPlano] = useState(false);
  const hayTexto = Boolean(texto?.trim());
  return (
    <div>
      {hayTexto ? (
        <div class="mb-2 flex justify-end">
          <Button
            variant="ghost"
            size="sm"
            aria-pressed={plano}
            onClick={() => setPlano((v) => !v)}
          >
            {plano ? t('reader.viewFormatted') : t('reader.viewPlain')}
          </Button>
        </div>
      ) : null}
      {plano && texto ? (
        <TextoConCita t={t} texto={texto} alEscribirA={onWriteTo} />
      ) : (
        <HtmlBody t={t} emailId={emailId} html={html} remitente={remitente} contexto={contexto} />
      )}
    </div>
  );
}

/**
 * Las imágenes que venían PARA VERSE, cuando no hay HTML que las cite.
 *
 * El iPhone manda las fotos en un `multipart/mixed` junto al texto, marcadas
 * `Content-Disposition: inline`, sin parte HTML y sin `Content-ID` (medido sobre
 * un mensaje real de iPhone Mail 23G83). No hay nada que sustituir: o se pintan
 * aquí, o el correo se ve como un saludo de una línea con tres ficheros al pie,
 * que es como se veía.
 *
 * Van DEBAJO del texto y no intercaladas: `parseMessageBody` devuelve el primer
 * cuerpo de texto, no la secuencia de partes, así que no hay dónde intercalar.
 * Para este mensaje sale igual —las imágenes van después del texto— y para el
 * resto el orden entre ellas se respeta.
 *
 * No se sirven desde el dominio de quien envía: son partes del propio mensaje,
 * ya descargadas, y las pide nuestro BFF. No hay nada que bloquear ni que
 * consentir —el rastreo por imagen remota es otra cosa, y sigue bloqueado en
 * `HtmlBody`—.
 */
function ImagenesDelCuerpo({
  t,
  emailId,
  adjuntos,
}: {
  t: T;
  emailId: string;
  adjuntos: readonly AttachmentMeta[];
}): JSX.Element | null {
  const imagenes = imagenesEnLinea(adjuntos);
  if (imagenes.length === 0) return null;
  return (
    <div class="mt-3 flex flex-col gap-3">
      {imagenes.map(([a, i]) => (
        <img
          key={`${emailId}:${i}`}
          src={urlDeParte(emailId, adjuntos, i)}
          alt={a.name || t('reader.attachments')}
          loading="lazy"
          class="border-border-subtle h-auto max-w-full rounded-md border"
        />
      ))}
    </div>
  );
}

/**
 * HTML del correo en un iframe sandbox: sin scripts, formularios ni popups
 * (atributo sandbox sin allow-scripts). allow-same-origin SOLO para poder medir
 * la altura desde fuera — sin scripts dentro, el contenido no puede tocar al
 * padre. Los enlaces salen con target=_blank via <base>.
 *
 * El contenido REMOTO (imágenes servidas desde el dominio de quien envía) se
 * bloquea por defecto con una CSP dentro del propio documento. No es cosmético:
 * una imagen de 1×1 descargada al abrir el mensaje le confirma al remitente la
 * hora de lectura y la IP desde la que se lee, y es la técnica estándar de
 * rastreo del correo comercial. Se muestra solo si la persona lo pide.
 */

/**
 * ¿El correo trae maqueta propia?
 *
 * Pregunta por COLORES y no por complejidad: quien declara un color de letra o
 * un fondo lo eligió contra un lienzo concreto —casi siempre blanco—. De noche
 * se invierte esa maqueta para que siga siendo legible sobre grafito. El HTML
 * desnudo usa la tinta del tema; en claro ambos dejan ver la superficie neutra
 * de la tarjeta, salvo los fondos que el propio mensaje haya declarado.
 *
 * ANTE LA DUDA, MAQUETADO. Equivocarse de menos pinta la letra negra del
 * remitente sobre grafito, que no se lee.
 */
/**
 * ¿Es este «adjunto» la firma criptográfica del mensaje?
 *
 * PGP y S/MIME firman adjuntando una parte más (`application/pgp-signature`,
 * `application/pkcs7-signature`). Es un detalle del transporte: quien escribe no
 * eligió mandarla y no puede hacer nada con ella. Los clientes serios la usan
 * para pintar «firmado» y no la listan.
 *
 * Se mira el TIPO primero y el nombre solo como red: el tipo puede venir con
 * parámetros (`; name=...`) y hay pasarelas que lo reescriben a
 * `application/octet-stream`, en cuyo caso el nombre canónico es lo único que
 * queda. Al revés no: un fichero que alguien llamó `signature.asc` a mano y
 * mandó con su tipo real se sigue viendo.
 */
export function esFirmaDeSobre(a: AttachmentMeta): boolean {
  const tipo = a.type.split(';')[0]!.trim().toLowerCase();
  return (
    /^application\/(pgp-signature|(x-)?pkcs7-signature)$/.test(tipo) ||
    /^(signature\.asc|smime\.p7s)$/i.test(a.name)
  );
}

export const MAQUETA_PROPIA = /<(?:table|body)\b|bgcolor\s*=|(?:background|color)\s*:/i;

/**
 * Un token del tema, ya resuelto.
 *
 * `srcdoc` no hereda las custom properties de la página —la variable se
 * quedaría sin resolver y el texto caería al negro del navegador—, así que hay
 * que leerlas aquí e inyectar el literal. Se lee en cada pintado: en Mail el
 * tema lo fija el script del `<head>` antes de hidratar y no hay conmutador en
 * caliente, así que con eso basta.
 */
function tokenResuelto(nombre: string, respaldo: string): string {
  if (typeof document === 'undefined') return respaldo;
  return getComputedStyle(document.documentElement).getPropertyValue(nombre).trim() || respaldo;
}

/** La tinta del token en tema CLARO, para el correo que viene maquetado para blanco. */
const TINTA_SOBRE_BLANCO = '#1a3541';

/**
 * Modo noche para el correo maquetado sobre blanco: se invierte el documento
 * entero y se vuelven a invertir las imágenes, que así conservan sus colores.
 * Es lo que hacen Apple Mail y Proton con el correo que no trae tema oscuro
 * propio, y lo que se esperaba aquí: el lienzo blanco de siempre era, de noche,
 * un rectángulo deslumbrante en mitad del grafito (informado el 2026-09-09).
 *
 * `hue-rotate(180deg)` deshace el giro de tono que la inversión aplica a los
 * colores: un enlace azul sigue azul, un aviso rojo sigue rojo; solo cambia la
 * luminosidad. El documento permanece transparente: el filtro transforma la
 * tinta y los fondos internos del remitente, sin añadir otro lienzo sobre la
 * tarjeta. Así también se integra cuando su superficie es translúcida.
 *
 * ponytail: también invierte un correo que YA venía oscuro (raro fuera del
 * marketing); si molesta, medir la luminancia del fondo declarado y saltárselo.
 */
const IMAGEN_EXTERNA_SEGURA =
  /^image\/(jpeg|jpg|pjpeg|png|gif|webp|avif|bmp|x-icon|vnd\.microsoft\.icon)$/;

/** Convierte adjuntos externos en `AttachmentMeta` para resolver `cid:` e inline. */
function partesExternas(adjuntos: readonly ExternalMailAttachment[] | undefined): AttachmentMeta[] {
  if (!adjuntos || adjuntos.length === 0) return [];
  return adjuntos.map((a) => {
    const tipo = (a.type || 'application/octet-stream').split(';')[0]!.trim().toLowerCase();
    const tipoNorm = tipo === 'image/jpg' || tipo === 'image/pjpeg' ? 'image/jpeg' : tipo;
    const url =
      a.content_base64 && IMAGEN_EXTERNA_SEGURA.test(tipo)
        ? `data:${tipoNorm};base64,${a.content_base64}`
        : undefined;
    return {
      name: a.name,
      type: a.type,
      size: a.size ?? 0,
      ...(a.inline ? { inline: true } : {}),
      ...(a.cid ? { cid: a.cid } : {}),
      ...(url ? { url } : {}),
    };
  });
}

function inversionNocturna(): string {
  return (
    `body{filter:invert(1) hue-rotate(180deg)}` +
    `img,video,picture,svg,[style*="background-image"],[background]{filter:invert(1) hue-rotate(180deg)}` +
    `[style*="background-image"] img,[background] img{filter:none}`
  );
}

/**
 * Fusiona un documento HTML completo (`<html><head><body>`) dentro del marco del
 * lector preservando los `<style>` del `<head>` y los atributos del `<body>`
 * (`bgcolor`, `style`, `class`), sin permitir `<base>` ni `<meta http-equiv="content-security-policy">`
 * ajenos que anulen nuestras cabeceras.
 */
function construirDocumentoCorreo(htmlCuerpo: string, cabeceraBase: string): string {
  const sinDoctype = htmlCuerpo.replace(/^\s*<!doctype[^>]*>/i, '');
  const mBody = /<body\b([^>]*)>([\s\S]*?)<\/body>/i.exec(sinDoctype);
  if (!mBody) {
    return `<!doctype html><html><head>${cabeceraBase}</head><body>${htmlCuerpo}</body></html>`;
  }
  let headExtra = '';
  const mHead = /<head\b[^>]*>([\s\S]*?)<\/head>/i.exec(sinDoctype);
  if (mHead?.[1]) {
    headExtra = mHead[1]
      .replace(/<base\b[^>]*>/gi, '')
      .replace(/<meta\b[^>]*http-equiv\s*=\s*["']?content-security-policy["']?[^>]*>/gi, '')
      .replace(/<script\b[^>]*>[\s\S]*?<\/script>/gi, '');
  }
  const attrsBody = (mBody[1] ?? '').replace(/\son[a-z]+\s*=\s*(?:"[^"]*"|'[^']*'|[^\s>]+)/gi, '');
  const cuerpo = mBody[2] ?? '';
  return `<!doctype html><html><head>${cabeceraBase}${headExtra}</head><body${attrsBody}>${cuerpo}</body></html>`;
}

/** Sin contexto (vistas de prueba): nada de qué fiarse. */
const SIN_CONTEXTO: ContextoDelRemitente = { enSpam: true, autenticacion: null };

export function HtmlBody({
  t,
  emailId,
  html,
  remitente,
  contexto = SIN_CONTEXTO,
}: {
  t: T;
  emailId?: string | undefined;
  html: string;
  remitente?: string | undefined;
  contexto?: ContextoDelRemitente | undefined;
}): JSX.Element {
  const frame = useRef<HTMLIFrameElement>(null);
  const limpiarObsRef = useRef<(() => void) | null>(null);
  const [height, setHeight] = useState(240);
  const [permitidoAqui, setPermitidoAqui] = useState(false);
  const remote = hasRemoteContent(html);
  // Remitente de confianza (Ajustes → Lectura): sus imágenes se abren sin pulsar
  // nada. Va SUMADO al permiso de este mensaje y no en su lugar: dejar de confiar
  // con el correo abierto no vuelve a esconder lo que ya se pidió ver.
  const confianza = useContext(ConfianzaImagenes);
  const deConfianza = imagenesSinPreguntar(remitente, contexto, confianza.confiados);
  const remoteAllowed = permitidoAqui || deConfianza;
  const confiar =
    confianza.confiar && remitente && remitenteConfiable(remitente, contexto)
      ? confianza.confiar
      : null;

  // Cambiar de mensaje NO arrastra el permiso del anterior: cada correo se abre
  // bloqueado (el componente se reutiliza entre mensajes del hilo). Se ata a
  // `emailId` cuando llega para que resolver `cid:` en segundo plano no vuelva a
  // bloquear las imágenes remotas que la persona ya pidió ver.
  const claveMensaje = emailId ?? html;
  useEffect(() => setPermitidoAqui(false), [claveMensaje]);
  useEffect(() => () => limpiarObsRef.current?.(), []);

  // `img-src data: blob: 'self'` deja pasar las imágenes incrustadas en el propio
  // mensaje (`/api/attachments`, o descifradas de la bóveda) y, cuando la persona pulsa «Mostrar imágenes»,
  // las remotas reescritas hacia nuestro proxy (`/api/remote-image`), sin abrir
  // nunca `https:` en la CSP ni exponer la IP del navegador al remitente.
  const csp = CSP_CUERPO_CORREO;
  const htmlSeguro = neutralizarProxyEnCuerpo(html);
  const htmlCuerpo = remoteAllowed
    ? reescribirImagenesRemotas(htmlSeguro, remoteImageProxyUrl)
    : htmlSeguro;
  // Tipografía base del sistema dentro del documento aislado + enlaces en
  // pestaña nueva (el iframe no debe navegar dentro del lector).
  //
  // La tinta va en LITERAL y no como `var(--sytue-text)`: ver `tokenResuelto`.
  // Cuál de las dos, lo decide `MAQUETA_PROPIA`.
  const maquetado = MAQUETA_PROPIA.test(html);
  // El tema se lee del proveedor y no del DOM: así el conmutador de apariencia
  // del menú de cuenta vuelve a pintar el correo abierto sin cambiar de mensaje.
  const { resolved } = useTheme();
  const invertido = maquetado && resolved === 'dark';
  const esquema = resolved === 'dark' ? 'dark' : 'light';
  const tinta = maquetado ? TINTA_SOBRE_BLANCO : tokenResuelto('--sytue-text', TINTA_SOBRE_BLANCO);
  const enlace = tokenResuelto('--sytue-primary-text', '#1460a1');
  const cabeceraBase = `<meta charset="utf-8">
<meta http-equiv="Content-Security-Policy" content="${csp}">
<base target="_blank">
<style>html{color-scheme:${esquema}}html,body{background:transparent}body{margin:0;font:15px/1.6 system-ui,-apple-system,sans-serif;color:${tinta};overflow-wrap:break-word}a{color:${enlace}}${invertido ? inversionNocturna() : ''}</style>`;
  const doc = construirDocumentoCorreo(htmlCuerpo, cabeceraBase);

  const measure = () => {
    const d = frame.current?.contentDocument;
    if (!d?.body) return;
    const medir = () => {
      const alto = Math.max(d.body?.scrollHeight ?? 0, d.documentElement?.scrollHeight ?? 0);
      setHeight(Math.min(Math.max(alto + 16, 80), 12000));
    };
    medir();
    limpiarObsRef.current?.();
    const limpiezas: (() => void)[] = [];
    if (typeof ResizeObserver !== 'undefined') {
      const obs = new ResizeObserver(medir);
      obs.observe(d.body);
      limpiezas.push(() => obs.disconnect());
    }
    for (const img of d.querySelectorAll('img')) {
      if (!img.complete) {
        img.addEventListener('load', medir, { once: true });
        img.addEventListener('error', medir, { once: true });
        limpiezas.push(() => {
          img.removeEventListener('load', medir);
          img.removeEventListener('error', medir);
        });
      }
    }
    limpiarObsRef.current = () => {
      for (const fn of limpiezas) fn();
    };
  };

  return (
    <div>
      {remote && !remoteAllowed ? (
        <div class="border-border bg-surface-sunken mb-3 flex flex-wrap items-center gap-3 rounded-md border px-3 py-2">
          <Icon name="shield" size={16} class="text-text-subtle shrink-0" aria-hidden="true" />
          <p class="text-text-subtle min-w-0 flex-1 text-sm">{t('reader.remoteContentBlocked')}</p>
          <div class="flex flex-wrap items-center gap-2">
            <Button variant="secondary" size="sm" onClick={() => setPermitidoAqui(true)}>
              {t('reader.remoteContentShow')}
            </Button>
            {confiar && remitente ? (
              <Button
                variant="ghost"
                size="sm"
                // El rótulo no repite la dirección (ya está en la cabecera del
                // mensaje); el nombre accesible sí, que se oye fuera de contexto.
                aria-label={t('reader.remoteContentAlwaysFor', { address: remitente })}
                onClick={() => confiar(remitente)}
              >
                {t('reader.remoteContentAlways')}
              </Button>
            ) : null}
          </div>
        </div>
      ) : null}
      <iframe
        ref={frame}
        srcdoc={doc}
        sandbox="allow-same-origin allow-popups allow-popups-to-escape-sandbox"
        referrerpolicy="no-referrer"
        title={t('reader.frameTitle')}
        // El iframe deja ver la tarjeta. Los fondos declarados por el remitente
        // siguen dentro del documento y se conservan; un simple `color:` no
        // añade un rectángulo blanco alrededor de todo el mensaje.
        // La inversión nocturna cambia la tinta, manteniendo transparente el lienzo.
        class="sytue-correo-cuerpo w-full"
        // El documento y su marco comparten esquema. Si difieren, Chromium
        // pinta un lienzo blanco aunque ambos declaren background transparente.
        style={{ height: `${height}px`, colorScheme: esquema }}
        onLoad={measure}
      />
    </div>
  );
}
