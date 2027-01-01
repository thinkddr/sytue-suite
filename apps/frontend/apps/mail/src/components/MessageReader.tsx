/**
 * MessageReader — panel de lectura de CONVERSACIÓN tipo Gmail. Cabecera con el
 * asunto del hilo y la barra de acciones (Responder/Reenviar sobre el último
 * mensaje, intents del Hub, triaje del hilo completo). Debajo, los mensajes del
 * hilo apilados (antiguo→reciente): todos plegados salvo el más reciente
 * (expandido); cada uno se expande/pliega y carga su cuerpo (extracto/HTML del
 * SDK) bajo demanda. Usa solo componentes de @sytue/ui. docs/CONVENTIONS.md §11.
 */
import { createContext, type ComponentChildren, type JSX } from 'preact';
import { imagenesEnLinea, partesALaVista, resolverCidsEnLinea } from '../lib/cid.js';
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
  Button,
  Card,
  Dropdown,
  EmptyState,
  Icon,
  Kbd,
  MenuItem,
  Skeleton,
  Textarea,
  Toolbar,
  useToast,
  InlineHelp,
  cx,
  useTheme,
  Tag,
  atajoDelSistema,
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
import { translate, type Locale } from '@sytue/i18n';
import type { ExternalMailAttachment } from '@sytue/api-clients';
import { appUrl, orgActual } from '@sytue/config';
import { useT, type T } from '../i18n/index.js';
import {
  addressToField,
  displayName,
  extensionAdjunto,
  joinAddresses,
  fullDate,
  fechaLargaConHace,
  shortDate,
  formatBytes,
  conversationLabels,
  hasRemoteContent,
  labelDot,
  separarCita,
  textoParaRooms,
  abrirTrasPeticion,
  tieneMasDestinatarios,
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
import {
  useCorreoEnBoveda,
  usePrivateMailApi,
  type PrivateMailApi,
} from '../client/privateMailApi.js';
import { claveDelMotivo, motivoDe, useDriveDeLaBoveda } from '../client/driveDeLaBoveda.js';
import { urlDeDesbloqueo } from '@sytue/shell/drive-boveda';
import { avisoDeFallo } from '@sytue/shell/vault';
import { PosponerMenu } from './PosponerMenu.js';
import { codigoVerificacion } from '../lib/codigoVerificacion.js';
import { revisarHtml } from '../lib/revisarHtml.js';
import { TAMANOS_TEXTO, fechaDeAviso, type TamanoTexto } from '../client/enElDispositivo.js';
import {
  AvisoEnlaces,
  BotonCodigo,
  BotonVer,
  DescargarTodo,
  MenuDelMensaje,
  OriginalDelMensaje,
  VistaPrevia,
  seleccionEn,
  type AdjuntoLegible,
} from './AccionesDelMensaje.js';
import {
  DialogoBaja,
  DialogoRecordatorio,
  DialogoSeguimiento,
  maquinaDeBaja,
  type Baja,
} from './DialogosDelLector.js';
import { AdjuntosDelHilo } from './AdjuntosDelHilo.js';
import { AvisoConReintento } from './AvisoConReintento.js';
import { EnlacesDelMensaje } from './EnlacesDelMensaje.js';
import { FragmentosEncontrados, FranjaDeBusqueda } from './BuscarEnHilo.js';
import { MenuDeCarpetas, MenuDeEtiquetas } from './MenusDeDestino.js';
import { useCopiar } from './useCopiar.js';
import { buscarEnTexto, type Fragmento } from '../lib/buscarTexto.js';
import {
  TOPE_PRIMERA_VEZ,
  conversacionComoTexto,
  dondeAbrir,
  esPrimeraVez,
  intermedios,
} from '../lib/conversacion.js';
import { cargarRichText, htmlToText } from '../client/richtext.js';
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

/** Los bytes de un adjunto externo, que ya llegan en base64. */
function blobExterno(adjunto: ExternalMailAttachment): Blob {
  const bytes = Uint8Array.from(atob(adjunto.content_base64 ?? ''), (c) => c.charCodeAt(0));
  return new Blob([bytes], { type: 'application/octet-stream' });
}

/** Guarda un adjunto externo. */
function guardarAdjuntoExterno(adjunto: ExternalMailAttachment): void {
  if (!adjunto.content_base64) return;
  const url = URL.createObjectURL(blobExterno(adjunto));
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
   *  `bodyText` es el cuerpo completo si el lector ya lo cargó (cita íntegra);
   *  `prefix` es el texto ya tecleado en la respuesta rápida al expandir al redactor. */
  onReply: (email: EmailSummary, mode: ReplyMode, bodyText?: string, prefix?: string) => void;
  /** Envía directamente desde la respuesta rápida incrustada al pie del hilo. */
  onQuickReply?:
    | ((
        email: EmailSummary,
        mode: 'reply' | 'replyAll',
        replyText: string,
        bodyText?: string,
      ) => Promise<boolean>)
    | undefined;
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
  /** Reenviar un mensaje entero, adjunto como .eml; recibe sus bytes ya leídos. */
  onReenviarAdjunto?: ((email: EmailSummary, eml: Uint8Array) => void) | undefined;
  /** Volver a enviar algo propio: abre un correo nuevo con su contenido. */
  onUsarComoNuevo?: ((email: EmailSummary) => void) | undefined;
  /** El hilo está fijado arriba de Recibidos en este dispositivo. */
  fijada?: boolean;
  /** Fijarlo o soltarlo; null/ausente: no se ofrece (no está en Recibidos). */
  onFijar?: ((conv: Conversation) => void) | null | undefined;
  /**
   * «Avisar si no responden»: el plazo puesto, en días (null, ninguno), y cómo cambiarlo.
   * null/ausente: no se ofrece (lo último del hilo no es de uno mismo).
   */
  seguimiento?:
    { dias: number | null; desde: string; poner: (dias: number | null) => void } | null | undefined;
  /** «Recordármelo»: la fecha puesta (null, ninguna) y cómo cambiarla o quitarla. */
  recordatorio?: { cuando: string | null; poner: (cuando: Date | null) => void } | null | undefined;
  /** El remitente está entre los importantes de este dispositivo. */
  importante?: boolean;
  /** Marcarlo o desmarcarlo. */
  onImportante?: ((direccion: string) => void) | undefined;
  /** «Limpiar lo de este remitente…»: abre el diálogo del padre. */
  onLimpiar?: ((direccion: string) => void) | null | undefined;
  /** Abre el diálogo de etiquetas para crear una. Sin conexión no se ofrece. */
  onCrearEtiqueta?: (() => void) | undefined;
  /** Con esta preferencia, el botón principal contesta a todos si hay a quién. */
  aTodos?: boolean;
  /** El cuerpo de los mensajes, en tanto por ciento, y cómo cambiarlo. */
  tamanoTexto?: TamanoTexto;
  onTamanoTexto?: ((tamano: TamanoTexto) => void) | undefined;
  /** Lo que estaba sin leer al abrir el hilo: por ahí se empieza a leer. */
  sinLeerAlAbrir?: ReadonlySet<string>;
  /** Cambia con cada pulsación de Mayús+F: abre «Buscar en la conversación». */
  buscarVez?: number;
  /**
   * Darse de baja escribiendo a la lista, con el buzón en la bóveda: desde qué dirección
   * se haría y el envío, que solo se llama tras confirmarlo la persona.
   */
  bajas?:
    | {
        desde: (email: EmailSummary) => string;
        escribir: (baja: Baja, desde: string) => Promise<void>;
      }
    | undefined;
}

const SIN_PROPIAS: readonly string[] = [];
const NADA_SIN_LEER: ReadonlySet<string> = new Set();

/** El tamaño del cuerpo de los mensajes, como factor (1 = tal como llega). */
const TamanoDeLectura = createContext(1);

/**
 * Si una dirección ya había escrito, mientras dure la sesión: lo encontrado del buzón, no la
 * respuesta, que depende del hilo que se mire.
 */
const conocidos = new Map<string, Promise<Parameters<typeof esPrimeraVez>[0]>>();

/** El texto de un mensaje leído, también si solo trae HTML. */
const textoDelCuerpo = (cuerpo: MessageBody | null, extracto: string): string =>
  cuerpo?.text?.trim() ? cuerpo.text : cuerpo?.html ? htmlToText(cuerpo.html) : extracto;

/**
 * Cómo se abre un hilo, decidido UNA vez: lo que se marca como leído un momento después no
 * tiene que mover ni plegar nada bajo los ojos de quien lee.
 */
interface Apertura {
  /** El mensaje que queda arriba. */
  destino: string | null;
  /** Los que se despliegan además del último. */
  sinLeer: ReadonlySet<string>;
  /** Los de en medio, que esperan tras un botón. */
  ocultos: ReadonlySet<string>;
}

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
  onQuickReply,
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
  onReenviarAdjunto,
  onUsarComoNuevo,
  fijada = false,
  onFijar = null,
  seguimiento = null,
  bajas,
  recordatorio = null,
  importante = false,
  onImportante,
  onLimpiar = null,
  onCrearEtiqueta,
  aTodos = false,
  tamanoTexto = 100,
  onTamanoTexto,
  sinLeerAlAbrir = NADA_SIN_LEER,
  buscarVez = 0,
}: Props): JSX.Element {
  const t = useT(locale);
  const toast = useToast();
  const [copiando, setCopiando] = useState(false);
  const copiar = useCopiar();
  const [creatingEvent, setCreatingEvent] = useState(false);
  const [sharingRooms, setSharingRooms] = useState(false);
  const [printing, setPrinting] = useState(false);
  // «Expandir todo / Plegar todo»: qué tarjetas del hilo están desplegadas (lo dice
  // cada una al cambiar) y la última orden, que las tarjetas obedecen al llegar.
  const [abiertos, setAbiertos] = useState<ReadonlySet<string>>(() => new Set());
  const [orden, setOrden] = useState<OrdenDelHilo | null>(null);
  const [abrirRapidaVez, setAbrirRapidaVez] = useState(0);
  // «Deshacer» de «Descartar»: la caja se monta otra vez, con lo recuperado.
  const [vezRapida, setVezRapida] = useState(0);
  const rapidaRef = useRef<HTMLDivElement>(null);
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
  const hiloAbierto = conversation?.threadId ?? null;
  // Se vuelve a decidir solo cuando llega el hilo completo, que trae los de otras carpetas.
  const apertura = useMemo<Apertura>(
    () => {
      const antiguos = [...shown].reverse();
      const leidos = antiguos.map((m) => Boolean(m.keywords.$seen) && !sinLeerAlAbrir.has(m.id));
      const tramo = intermedios(leidos);
      return {
        destino: antiguos.length > 1 ? (antiguos[dondeAbrir(leidos)]?.id ?? null) : null,
        sinLeer: new Set(antiguos.filter((_, i) => !leidos[i]).map((m) => m.id)),
        ocultos: new Set(tramo ? antiguos.slice(tramo[0], tramo[1] + 1).map((m) => m.id) : []),
      };
    },
    // eslint-disable-next-line react-hooks/exhaustive-deps -- una vez por hilo, ver Apertura
    [hiloAbierto, threadMessages !== null],
  );
  // Los de en medio: plegados, a la vista, o a la vista y desplegados («Expandir todo»).
  const [medio, setMedio] = useState<{ hilo: string | null; abiertos: boolean } | null>(null);
  const hayOcultos = apertura.ocultos.size > 0 && medio?.hilo !== hiloAbierto;
  const cajaRef = useRef<HTMLDivElement>(null);
  const quietoRef = useRef(true);
  // Al abrir, lo primero sin leer queda arriba. Mientras la persona no se desplace se
  // mantiene ahí aunque los mensajes de debajo crezcan al llegar su contenido.
  useLayoutEffect(() => {
    const caja = cajaRef.current;
    if (!caja) return;
    quietoRef.current = true;
    caja.scrollTop = 0;
    if (!apertura.destino) return;
    const { destino } = apertura;
    const colocar = (): void => {
      if (quietoRef.current) ponerArriba(caja, destino);
    };
    const parar = (): void => {
      quietoRef.current = false;
    };
    colocar();
    const gestos = ['wheel', 'touchmove', 'pointerdown', 'keydown'] as const;
    for (const g of gestos) caja.addEventListener(g, parar, { passive: true });
    const obs = typeof ResizeObserver === 'undefined' ? null : new ResizeObserver(colocar);
    if (caja.firstElementChild) obs?.observe(caja.firstElementChild);
    return () => {
      obs?.disconnect();
      for (const g of gestos) caja.removeEventListener(g, parar);
    };
  }, [hiloAbierto, apertura]);

  /** Despliega un mensaje, esté donde esté, y lo trae arriba. */
  function irAlMensaje(id: string, enfocar = false): void {
    quietoRef.current = false;
    desplegar(new Set([id]));
    // Tras pintarlo: si estaba entre los de en medio, aún no existe.
    requestAnimationFrame(() => {
      const el = cajaRef.current ? ponerArriba(cajaRef.current, id) : null;
      if (enfocar) el?.querySelector('button')?.focus({ preventScroll: true });
    });
  }
  function desplegar(solo: ReadonlySet<string>): void {
    if (hayOcultos && [...solo].some((id) => apertura.ocultos.has(id)))
      setMedio({ hilo: hiloAbierto, abiertos: false });
    setOrden((antes) => ({ abrir: true, solo, vez: (antes?.vez ?? 0) + 1 }));
  }

  // «Agrandar el texto» sin perder el sitio: el mensaje que se lee cambia de alto, así que
  // se apunta a qué altura de él se iba y se vuelve ahí cuando ha crecido.
  function cambiarTamano(paso: 1 | -1): void {
    const nuevo = TAMANOS_TEXTO[TAMANOS_TEXTO.indexOf(tamanoTexto) + paso];
    const caja = cajaRef.current;
    if (!nuevo || !onTamanoTexto || !caja) return;
    quietoRef.current = false;
    const arriba = caja.getBoundingClientRect().top;
    const leyendo = [...caja.querySelectorAll<HTMLElement>('[data-mensaje]')].find(
      (el) => el.getBoundingClientRect().bottom > arriba,
    );
    const r = leyendo?.getBoundingClientRect();
    const altura = r && r.height > 0 ? (arriba - r.top) / r.height : 0;
    onTamanoTexto(nuevo);
    if (!leyendo || altura <= 0) return;
    requestAnimationFrame(() =>
      requestAnimationFrame(() => {
        const ahora = leyendo.getBoundingClientRect();
        caja.scrollTop += ahora.top + ahora.height * altura - caja.getBoundingClientRect().top;
      }),
    );
  }

  /** Un mensaje leído, también si solo trae HTML; lo pedido para esto se suelta aquí. */
  async function leerMensaje<R>(
    email: EmailSummary,
    usar: (cuerpo: CuerpoLeido, texto: string) => R | Promise<R>,
  ): Promise<R> {
    const yaLeido = email.id === latestId ? latestBody : null;
    const cuerpo =
      yaLeido ?? (await leerCuerpo(email.id, cuerpoExternoRef.current, api.getMessageBody));
    try {
      if (!cuerpo.text?.trim() && cuerpo.html) await cargarRichText();
      return await usar(cuerpo, textoDelCuerpo(cuerpo, email.preview));
    } finally {
      if (cuerpo !== yaLeido) cuerpo.release?.();
    }
  }

  // «Buscar en la conversación»: null, cerrada. Se busca aquí mismo, en el texto de cada
  // mensaje sin la cita, que repetiría lo encontrado en todas las respuestas.
  const [busqueda, setBusqueda] = useState<string | null>(null);
  const [textos, setTextos] = useState<ReadonlyMap<string, string>>(() => new Map());
  const [leyendoTextos, setLeyendoTextos] = useState(false);
  const [encontradoEn, setEncontradoEn] = useState<string | null>(null);
  const buscando = busqueda !== null;
  const buscarVistoRef = useRef(buscarVez);
  useEffect(() => {
    if (buscarVistoRef.current === buscarVez) return;
    buscarVistoRef.current = buscarVez;
    if (hiloAbierto) setBusqueda((b) => b ?? '');
  }, [buscarVez, hiloAbierto]);
  useEffect(() => {
    setBusqueda(null);
    setTextos(new Map());
  }, [hiloAbierto]);
  const leerRef = useRef(leerMensaje);
  leerRef.current = leerMensaje;
  const idsDelHilo = shown.map((m) => m.id).join(' ');
  useEffect(() => {
    if (!buscando) return;
    let vigente = true;
    setLeyendoTextos(true);
    void Promise.all(
      shown.map(async (m) => {
        // El que no se pueda leer se busca por su extracto.
        const texto = await leerRef.current(m, (_, leido) => leido).catch(() => m.preview);
        return [m.id, separarCita(texto).cuerpo] as const;
      }),
    ).then((leidos) => {
      if (!vigente) return;
      setTextos(new Map(leidos));
      setLeyendoTextos(false);
    });
    return () => {
      vigente = false;
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps -- `shown` cambia en cada pintada
  }, [buscando, idsDelHilo]);
  const encontrados = useMemo(() => {
    const por = new Map<string, readonly Fragmento[]>();
    let total = 0;
    if (busqueda)
      for (const [id, texto] of textos) {
        const r = buscarEnTexto(texto, busqueda);
        if (r.total > 0) por.set(id, r.fragmentos);
        total += r.total;
      }
    return { por, total };
  }, [busqueda, textos]);
  const idsEncontrados = [...encontrados.por.keys()].join(' ');
  const desplegarRef = useRef(desplegar);
  desplegarRef.current = desplegar;
  useEffect(() => {
    setEncontradoEn(null);
    if (!idsEncontrados) return;
    // Un respiro: desplegarlos en cada tecla abriría mensajes que la siguiente descarta.
    const vez = setTimeout(() => desplegarRef.current(new Set(idsEncontrados.split(' '))), 250);
    return () => clearTimeout(vez);
  }, [idsEncontrados]);
  function pasarAlEncontrado(siguiente: boolean): void {
    const ids = [...shown]
      .reverse()
      .map((m) => m.id)
      .filter((id) => encontrados.por.has(id));
    if (ids.length === 0) return;
    const en = encontradoEn ? ids.indexOf(encontradoEn) : -1;
    const a =
      en < 0
        ? siguiente
          ? 0
          : ids.length - 1
        : (en + (siguiente ? 1 : -1) + ids.length) % ids.length;
    setEncontradoEn(ids[a]!);
    irAlMensaje(ids[a]!);
  }
  function cerrarBusqueda(): void {
    setBusqueda(null);
    // El «⋯» de la cabecera o el del muelle del teléfono: el que se vea.
    [...document.querySelectorAll<HTMLElement>('[data-mas-acciones]')]
      .find((el) => el.getClientRects().length > 0)
      ?.focus();
  }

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
  // El fallo del último mensaje, y cada «Reintentar».
  const [ultimoFallido, setUltimoFallido] = useState(false);
  const [vezUltimo, setVezUltimo] = useState(0);
  // El lector externo por ref: MailApp lo crea en cada pintada, y como dependencia
  // volvería a pedir el cuerpo en cada una.
  const cuerpoExternoRef = useRef(cuerpoExterno);
  useLayoutEffect(() => {
    cuerpoExternoRef.current = cuerpoExterno;
  });
  const api = usePrivateMailApi();
  useEffect(() => {
    setLatestBody(null);
    setUltimoFallido(false);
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
        // Se queda el extracto, y la tarjeta dice que falta el resto.
        if (vigente) setUltimoFallido(true);
      });
    return () => {
      vigente = false;
      // Las imágenes que la bóveda descifró para este mensaje se sueltan al dejarlo.
      leido?.release?.();
    };
  }, [latestId, api, vezUltimo]);

  // «Es la primera vez que te escribe». Se mira en el buzón abierto —con la bóveda, aquí
  // mismo—, sin retrasar la lectura, y si no se puede saber se calla.
  const direccionUltimo = latest?.from[0]?.email?.trim().toLowerCase() ?? '';
  const preguntaPrimera =
    !readOnly &&
    !externo &&
    !enSpam &&
    hiloAbierto !== null &&
    direccionUltimo !== '' &&
    !propias.some((p) => p.trim().toLowerCase() === direccionUltimo);
  const [primeraVez, setPrimeraVez] = useState<string | null>(null);
  useEffect(() => {
    if (!preguntaPrimera || !hiloAbierto) return;
    let vigente = true;
    let encontrados = conocidos.get(direccionUltimo);
    if (!encontrados) {
      const buscar = (op: string): Promise<{ emails: EmailSummary[] }> =>
        api.searchEmails(`${op}:${direccionUltimo}`, { limit: TOPE_PRIMERA_VEZ });
      encontrados = Promise.all([buscar('from'), buscar('to')]).then((r) =>
        r
          .flatMap((v) => v.emails)
          .map((e) => ({
            hilo: e.threadId,
            de: e.from[0]?.email ?? '',
            para: [...e.to, ...e.cc].map((a) => a.email),
          })),
      );
      conocidos.set(direccionUltimo, encontrados);
    }
    encontrados.then(
      (lista) => {
        if (vigente && esPrimeraVez(lista, hiloAbierto, direccionUltimo))
          setPrimeraVez(`${hiloAbierto} ${direccionUltimo}`);
      },
      () => conocidos.delete(direccionUltimo),
    );
    return () => {
      vigente = false;
    };
  }, [preguntaPrimera, hiloAbierto, direccionUltimo, api]);

  // ¿Ofrece el correo darse de baja? (List-Unsubscribe / RFC 8058). Solo booleanos:
  // la URL/dirección nunca llega al navegador; el POST la ejecuta por id en el server.
  const [unsub, setUnsub] = useState<UnsubscribeInfo | null>(null);
  const [unsubBusy, setUnsubBusy] = useState(false);
  // Con el buzón en la bóveda el servicio no lee el correo: la forma de darse de baja sale
  // del propio mensaje, ya descifrado aquí, y se pregunta antes de hacer nada.
  const enBoveda = useCorreoEnBoveda();
  const [bajaAbierta, setBajaAbierta] = useState<Baja | null>(null);
  const [bajaHecha, setBajaHecha] = useState<string | null>(null);
  const [siguiendo, setSiguiendo] = useState(false);
  const [recordando, setRecordando] = useState(false);
  const [viendoAdjuntos, setViendoAdjuntos] = useState(false);
  // En el teléfono, «Etiquetar» y «Mover a…» salen del «⋯» como hojas.
  const [hojaMovil, setHojaMovil] = useState<'etiquetar' | 'mover' | null>(null);
  useEffect(() => {
    setUnsub(null);
    setBajaAbierta(null);
    setSiguiendo(false);
    setRecordando(false);
    setViendoAdjuntos(false);
    setHojaMovil(null);
    if (!latestId || origenExterno(latestId) || enBoveda) return;
    let vigente = true;
    getUnsubscribe(latestId)
      .then((u) => vigente && setUnsub(u))
      .catch(() => {
        /* sin método de baja: no se muestra el botón */
      });
    return () => {
      vigente = false;
    };
  }, [latestId, enBoveda]);
  // En Spam no: contestar a una lista de spam solo le dice que la dirección existe.
  const suya =
    enBoveda && !enSpam && !externo && latestId !== bajaHecha ? (latestBody?.baja ?? null) : null;
  const bajaDelMensaje = suya && (maquinaDeBaja(suya) || (suya.mailto && bajas)) ? suya : null;
  const ofreceBaja = !readOnly && Boolean(bajaDelMensaje || unsub?.oneClick || unsub?.mailto);

  async function escribirBaja(baja: Baja): Promise<void> {
    if (!latest || !bajas || unsubBusy) return;
    setUnsubBusy(true);
    try {
      await bajas.escribir(baja, bajas.desde(latest));
      toast.notify({ tone: 'success', title: t('reader.unsubscribeSent') });
      setBajaHecha(latest.id);
      setBajaAbierta(null);
    } catch {
      // El diálogo se queda abierto: se puede volver a intentar.
      toast.notify({ tone: 'danger', title: t('reader.unsubscribeFailed') });
    } finally {
      setUnsubBusy(false);
    }
  }

  // Darse de baja: el servidor elige el método seguro (one-click https SSRF-safe o
  // enviar el correo al mailto). Muestra el resultado sin romper la vista.
  async function handleUnsubscribe(): Promise<void> {
    if (!latest || unsubBusy) return;
    if (bajaDelMensaje) {
      setBajaAbierta(bajaDelMensaje);
      return;
    }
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
    const atajos: readonly [string, string][] = [
      ['C', t('shortcuts.compose')],
      ['/', t('shortcuts.search')],
      ['J / K', t('shortcuts.next')],
      ['R', t('shortcuts.reply')],
      ['E', t('shortcuts.archive')],
      ['?', t('shortcuts.help')],
    ];
    return (
      <div class="bg-bg flex h-full flex-col items-center justify-center gap-6 p-6">
        <EmptyState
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
        <div
          class="border-border-subtle bg-surface/80 hidden max-w-md flex-wrap items-center justify-center gap-x-4 gap-y-2 rounded-xl border px-4 py-3 text-xs sm:flex"
          aria-label={t('shortcuts.title')}
        >
          {atajos.map(([tecla, rotulo]) => (
            <span key={tecla} class="text-text-muted inline-flex items-center gap-1.5">
              <Kbd>{tecla}</Kbd>
              <span>{rotulo}</span>
            </span>
          ))}
        </div>
      </div>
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

  /** Los adjuntos de un mensaje que no se ven ya en su cuerpo. */
  async function adjuntosDe(email: EmailSummary): Promise<AdjuntoLegible[]> {
    const pedirCuerpo = (): Promise<CuerpoLeido> =>
      leerCuerpo(email.id, cuerpoExternoRef.current, api.getMessageBody);
    if (origenExterno(email.id) !== null) {
      const c = await pedirCuerpo();
      return legiblesExternos(adjuntosExternosVisibles(c.adjuntos, c.html));
    }
    const deBoveda = (api as Partial<PrivateMailApi>).attachmentBlob;
    // La bóveda trae las partes con el cuerpo: pedirlas aparte lo descifraría dos veces.
    let cuerpo = deBoveda ? await pedirCuerpo() : null;
    try {
      const partes = cuerpo?.attachments ?? (await api.listAttachments(email.id)).attachments;
      if (!cuerpo && partes.some((p) => p.inline || p.cid)) cuerpo = await pedirCuerpo();
      const vistas = partesALaVista(cuerpo?.html, partes);
      return partes.flatMap((a, i) =>
        vistas.has(i) || esFirmaDeSobre(a) ? [] : [adjuntoLegible(email.id, i, a, deBoveda)],
      );
    } finally {
      cuerpo?.release?.();
    }
  }

  // «Copiar la conversación como texto»: entera o nada. A medias, quien la pega no sabría
  // que falta un mensaje.
  async function copiarConversacion(asunto: string): Promise<void> {
    if (copiando) return;
    setCopiando(true);
    try {
      const mensajes = Promise.all(
        ordered.map((m) =>
          leerMensaje(m, async (cuerpo, texto) => {
            const nombres = m.hasAttachment
              ? origenExterno(m.id) !== null
                ? adjuntosExternosVisibles(cuerpo.adjuntos, cuerpo.html).map((a) => a.name)
                : (cuerpo.attachments ?? (await api.listAttachments(m.id)).attachments)
                    .filter((a) => !esFirmaDeSobre(a))
                    .map((a) => a.name)
              : [];
            return {
              cabeceras: [
                m.from[0]
                  ? t('reader.from', { address: addressToField(m.from[0]) })
                  : t('reader.unknownSender'),
                ...(m.to.length ? [t('reader.to', { addresses: joinAddresses(m.to) })] : []),
                ...(m.cc.length ? [t('reader.cc', { addresses: joinAddresses(m.cc) })] : []),
                fullDate(locale, m.receivedAt),
                ...(nombres.length ? [`${t('reader.attachments')}: ${nombres.join(', ')}`] : []),
              ],
              texto: texto.trimEnd(),
            };
          }),
        ),
      );
      await copiar(mensajes.then((leidos) => conversacionComoTexto(asunto, leidos)));
    } catch {
      toast.notify({ tone: 'danger', title: t('reader.bodyFailed') });
    } finally {
      setCopiando(false);
    }
  }

  // Ya comprobados arriba; con nombre propio porque dentro de una función el tipo no
  // recuerda la comprobación.
  const conv = conversation;
  const ultimo = latest;
  // «Responder a todos» por defecto (Ajustes), solo si hay a quién más contestar.
  const principal: ReplyMode =
    aTodos && tieneMasDestinatarios(latest, propias) ? 'replyAll' : 'reply';
  const otroModo: ReplyMode = principal === 'reply' ? 'replyAll' : 'reply';
  const esPropio = propias.some((p) => p.trim().toLowerCase() === remitente.toLowerCase());
  const conAdjuntos = shown.filter((m) => m.hasAttachment);
  const pasoDeTexto = TAMANOS_TEXTO.indexOf(tamanoTexto);
  /** Lo que solo lee, y por eso se ofrece también en solo lectura. */
  function elementosDeLectura(cerrar: () => void): JSX.Element {
    return (
      <>
        <MenuItem
          icon={<Icon name="lupa" size={16} />}
          title={`${t('find.action')} (${atajoConMayus(t, 'F')})`}
          onClick={() => {
            cerrar();
            setBusqueda((b) => b ?? '');
          }}
        >
          {t('find.action')}
        </MenuItem>
        {conAdjuntos.length > 0 ? (
          <MenuItem
            icon={<Glyph name="paperclip" />}
            onClick={() => {
              cerrar();
              setViendoAdjuntos(true);
            }}
          >
            {t('reader.allAttachments')}
          </MenuItem>
        ) : null}
        <MenuItem
          icon={<Icon name="copies" size={16} />}
          disabled={copiando}
          onClick={() => {
            cerrar();
            void copiarConversacion(ultimo.subject || t('common.noSubject'));
          }}
        >
          {t('reader.copyConversation')}
        </MenuItem>
        {/* El menú se queda abierto: suele hacer falta más de un paso. */}
        {onTamanoTexto ? (
          <>
            <MenuItem
              icon={<Icon name="plus" size={16} />}
              disabled={pasoDeTexto >= TAMANOS_TEXTO.length - 1}
              onClick={() => cambiarTamano(1)}
            >
              {t('reader.textLarger')}
            </MenuItem>
            <MenuItem
              icon={<Icon name="minus" size={16} />}
              disabled={pasoDeTexto <= 0}
              onClick={() => cambiarTamano(-1)}
            >
              {t('reader.textSmaller')}
            </MenuItem>
          </>
        ) : null}
      </>
    );
  }
  const menuDeEtiquetas = (cerrar: () => void): JSX.Element => (
    <MenuDeEtiquetas
      t={t}
      etiquetas={labels}
      estado={(id) => appliedIds.has(id)}
      onAlternar={(id, poner) => onToggleLabel(conv, id, poner)}
      onCrear={
        onCrearEtiqueta
          ? () => {
              cerrar();
              onCrearEtiqueta();
            }
          : undefined
      }
    />
  );
  const menuDeCarpetas = (cerrar: () => void): JSX.Element => (
    <MenuDeCarpetas
      t={t}
      carpetas={moveTargets}
      onElegir={(m) => {
        cerrar();
        onMove(conv, m);
      }}
    />
  );
  /**
   * El menú «⋯» de la conversación, en la cabecera y en el muelle del teléfono. Allí lleva
   * además lo que en escritorio tiene botón propio y en el muelle no cabe.
   */
  function elementosDelMenu(movil: boolean, cerrar: () => void): JSX.Element {
    return (
      <>
        {movil ? (
          <>
            <MenuItem
              icon={<Glyph name={otroModo} />}
              onClick={() => {
                cerrar();
                onReply(ultimo, otroModo, latestBody?.text);
              }}
            >
              {t(otroModo === 'reply' ? 'reader.reply' : 'reader.replyAll')}
            </MenuItem>
            <MenuItem
              icon={<Glyph name="forward" />}
              onClick={() => {
                cerrar();
                onReply(ultimo, 'forward', latestBody?.text);
              }}
            >
              {t('reader.forward')}
            </MenuItem>
            {!externo ? (
              <MenuItem
                icon={<Glyph name="tag" />}
                onClick={() => {
                  cerrar();
                  setHojaMovil('etiquetar');
                }}
              >
                {t('action.label')}
              </MenuItem>
            ) : null}
            {moveTargets.length > 0 ? (
              <MenuItem
                icon={<Glyph name="folder" />}
                onClick={() => {
                  cerrar();
                  setHojaMovil('mover');
                }}
              >
                {t('reader.moveToFolder')}
              </MenuItem>
            ) : null}
            {onNotSpam ? (
              <MenuItem
                icon={<Glyph name="spam" />}
                onClick={() => {
                  cerrar();
                  onNotSpam(conv);
                }}
              >
                {t('action.notSpam')}
              </MenuItem>
            ) : null}
            {!externo ? (
              <MenuItem
                icon={<Icon name="calendar" size={16} />}
                disabled={creatingEvent}
                onClick={() => {
                  cerrar();
                  void handleCreateEvent();
                }}
              >
                {t('reader.createEvent')}
              </MenuItem>
            ) : null}
          </>
        ) : null}
        {movil && ofreceBaja ? (
          <MenuItem
            icon={<Glyph name="unsubscribe" />}
            disabled={unsubBusy}
            onClick={() => {
              cerrar();
              void handleUnsubscribe();
            }}
          >
            {t('reader.unsubscribe')}
          </MenuItem>
        ) : null}
        <MenuItem
          icon={<Glyph name="unread" />}
          // Los atajos, en el tooltip como los botones de arriba (Gmail).
          title={`${t('action.markUnread')} (${atajoConMayus(t, 'U')})`}
          onClick={() => {
            cerrar();
            onMarkUnread(conv);
          }}
        >
          {t('action.markUnread')}
        </MenuItem>
        <MenuItem
          icon={<Glyph name="print" />}
          disabled={printing}
          onClick={() => {
            cerrar();
            void handlePrint();
          }}
        >
          {t('reader.print')}
        </MenuItem>
        {elementosDeLectura(cerrar)}
        {!externo ? (
          <MenuItem
            icon={<Glyph name="forward" />}
            disabled={sharingRooms}
            onClick={() => {
              cerrar();
              void handleShareToRooms();
            }}
          >
            {t('reader.shareToRooms')}
          </MenuItem>
        ) : null}
        {onCreateRule && !externo ? (
          <MenuItem
            icon={<Glyph name="folder" />}
            onClick={() => {
              cerrar();
              onCreateRule(conv);
            }}
          >
            {t('reader.createRule')}
          </MenuItem>
        ) : null}
        {onFijar ? (
          <MenuItem
            icon={<Glyph name="pin" />}
            onClick={() => {
              cerrar();
              onFijar(conv);
            }}
          >
            {fijada ? t('action.unpin') : t('action.pin')}
          </MenuItem>
        ) : null}
        {seguimiento ? (
          <MenuItem
            icon={<Glyph name="clock" />}
            onClick={() => {
              cerrar();
              setSiguiendo(true);
            }}
          >
            {t('followUp.action')}
          </MenuItem>
        ) : null}
        {recordatorio ? (
          <MenuItem
            icon={<Icon name="bell" size={16} />}
            onClick={() => {
              cerrar();
              if (recordatorio.cuando) recordatorio.poner(null);
              else setRecordando(true);
            }}
          >
            {t(recordatorio.cuando ? 'remind.remove' : 'remind.action')}
          </MenuItem>
        ) : null}
        {onMute ? (
          <MenuItem
            icon={<Glyph name="mute" />}
            onClick={() => {
              cerrar();
              onMute(conv, !muted);
            }}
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
            onClick={() => {
              cerrar();
              void copiarDireccion(remitente);
            }}
          >
            {t('reader.copyAddress')}
          </MenuItem>
        ) : null}
        {onSearchSender && !externo && remitente ? (
          <MenuItem
            icon={<Icon name="search" size={16} />}
            onClick={() => {
              cerrar();
              onSearchSender(remitente);
            }}
          >
            {t('reader.searchFromSender')}
          </MenuItem>
        ) : null}
        {onImportante && remitente && !esPropio ? (
          <MenuItem
            icon={<Icon name="userCheck" size={16} />}
            onClick={() => {
              cerrar();
              onImportante(remitente);
            }}
          >
            {t(importante ? 'vip.remove' : 'vip.add')}
          </MenuItem>
        ) : null}
        {onLimpiar && remitente && !externo && !esPropio ? (
          <MenuItem
            icon={<Glyph name="archive" />}
            onClick={() => {
              cerrar();
              onLimpiar(remitente);
            }}
          >
            {t('cleanup.action')}
          </MenuItem>
        ) : null}
        {/* Ni en Spam, ni a un no-reply, ni a uno mismo (ver contactoRemitente.ts). */}
        {ofreceContacto ? (
          idFicha ? (
            <MenuItem
              icon={<Icon name="userCheck" size={16} />}
              onClick={() => {
                cerrar();
                verContacto(idFicha);
              }}
            >
              {t('reader.viewInContacts')}
            </MenuItem>
          ) : (
            <MenuItem
              icon={<Icon name="user" size={16} />}
              disabled={anadiendoContacto}
              onClick={() => {
                cerrar();
                void handleAnadirContacto();
              }}
            >
              {t('reader.addToContacts')}
            </MenuItem>
          )
        ) : null}
        {/* «Bloquear a …» va junto a «Marcar como spam», que es su pariente:
            esto además manda a Spam lo que esa dirección escriba después. */}
        {onBlock && ofreceBloqueo ? (
          <MenuItem
            icon={<Glyph name="spam" />}
            onClick={() => {
              cerrar();
              onBlock(conv);
            }}
          >
            {t('reader.block', { sender: nombreRemitente.trim() || remitente })}
          </MenuItem>
        ) : null}
        {onSpam ? (
          <MenuItem
            icon={<Glyph name="spam" />}
            title={`${t('action.spam')} (!)`}
            onClick={() => {
              cerrar();
              onSpam(conv);
            }}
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
            onClick={() => {
              cerrar();
              onPurge(conv);
            }}
          >
            {t('action.purge')}
          </MenuItem>
        ) : null}
      </>
    );
  }

  const count = ordered.length;
  const todasAbiertas = ordered.every((m) => abiertos.has(m.id));
  const tramoOculto = hayOcultos ? ordered.filter((m) => apertura.ocultos.has(m.id)) : [];
  const primerOculto = tramoOculto[0]?.id;
  const cuantosOcultos = tramoOculto.length;

  // Etiquetas aplicadas al hilo (unión de las de sus mensajes) y su conjunto de
  // ids, para pintar los chips y marcar el estado en el menú «Etiquetar».
  const appliedLabels = conversationLabels(conversation, labels);
  const appliedIds = new Set(appliedLabels.map((l) => l.id));

  return (
    <div class="flex h-full flex-col">
      {/* Cabecera editorial sobria: en móvil (<768 px) cede el triaje y la respuesta a la
          barra inferior de pulgar para que el mensaje empiece casi 160 px más arriba. */}
      <header class="bg-surface border-border-subtle shrink-0 border-b px-4 py-3 sm:px-6 sm:py-4">
        <div class="grid grid-cols-[minmax(0,1fr)_auto] items-baseline gap-x-2 gap-y-0.5 sm:grid-cols-[minmax(0,1fr)_auto_auto]">
          {/* h2: el h1 de la pagina es la carpeta (SectionHeader de MessageList). */}
          <h2 class="sytue-h3 text-text col-start-1 row-start-1 min-w-0 text-[1.25rem]! leading-[1.25]! font-semibold tracking-[-0.02em]! [overflow-wrap:anywhere] sm:text-[1.375rem]!">
            {latest.subject || t('common.noSubject')}
          </h2>
          {count > 1 ? (
            <span class="text-text-subtle col-start-1 row-start-2 inline-flex w-fit items-center text-xs font-medium tabular-nums sm:col-start-2 sm:row-start-1">
              · {t('reader.messageCount', { count })}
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
        {/* En escritorio: una sola barra serena sin competir con el botón primario de
            «Enviar» de la respuesta rápida. En <768 px el triaje y responder bajan al
            muelle inferior de pulgar (`sytue-mail-mobile-dock`). */}
        <div class="mt-3 flex flex-wrap gap-1.5 max-md:hidden">
          <Button
            size="sm"
            variant="secondary"
            onClick={() => onReply(latest, principal, latestBody?.text)}
            title={`${t(principal === 'reply' ? 'reader.reply' : 'reader.replyAll')} (R)`}
            leadingIcon={<Glyph name={principal} />}
          >
            {t(principal === 'reply' ? 'reader.reply' : 'reader.replyAll')}
          </Button>
          <Button
            size="sm"
            variant="ghost"
            onClick={() => onReply(latest, otroModo, latestBody?.text)}
            title={otroModo === 'replyAll' ? `${t('reader.replyAll')} (A)` : t('reader.reply')}
            leadingIcon={<Glyph name={otroModo} />}
          >
            <span class="max-md:sr-only">
              {t(otroModo === 'reply' ? 'reader.reply' : 'reader.replyAll')}
            </span>
          </Button>
          <Button
            size="sm"
            variant="ghost"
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
          {ofreceBaja ? (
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
                    data-mas-acciones
                    leadingIcon={<Icon name="ellipsis" size={16} />}
                    {...props}
                  />
                )}
              >
                {(cerrar) => elementosDelMenu(false, cerrar)}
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
                  {menuDeEtiquetas}
                </Dropdown>
              ) : null}
              {moveTargets.length > 0 ? (
                <Dropdown
                  cierraAlElegir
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
                  {menuDeCarpetas}
                </Dropdown>
              ) : null}
            </span>
          ) : (
            // En solo lectura no hay triaje, pero imprimir, buscar o copiar no cambian
            // nada en el servidor: se siguen ofreciendo, a la derecha.
            <span class="ms-auto flex items-center gap-1">
              <Button
                size="sm"
                variant="ghost"
                iconOnly
                aria-label={t('reader.print')}
                title={t('reader.print')}
                loading={printing}
                leadingIcon={<Glyph name="print" />}
                onClick={() => void handlePrint()}
              />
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
                    data-mas-acciones
                    leadingIcon={<Icon name="ellipsis" size={16} />}
                    {...props}
                  />
                )}
              >
                {elementosDeLectura}
              </Dropdown>
            </span>
          )}
        </div>

        {/* El estado del hilo, con su salida a mano: sin la franja, un hilo
            pospuesto o silenciado no se distingue de uno cualquiera, y nadie
            recuerda dónde se deshacía. */}
        {snoozedUntil ? (
          <div class="mt-3 flex flex-wrap items-center gap-2">
            <InlineHelp tone="info" class="min-w-0 flex-1 basis-64">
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
            <InlineHelp tone="info" class="min-w-0 flex-1 basis-64">
              {t('mute.banner')}
            </InlineHelp>
            {onMute ? (
              <Button size="sm" variant="secondary" onClick={() => onMute(conversation, false)}>
                {t('mute.unmute')}
              </Button>
            ) : null}
          </div>
        ) : null}

        {seguimiento?.dias ? (
          <div class="mt-3 flex flex-wrap items-center gap-2">
            <InlineHelp tone="info" class="min-w-0 flex-1 basis-64">
              {t('followUp.banner', {
                date: fullDate(locale, fechaDeAviso(seguimiento.desde, seguimiento.dias)),
              })}
            </InlineHelp>
            <Button size="sm" variant="secondary" onClick={() => seguimiento.poner(null)}>
              {t('followUp.remove')}
            </Button>
          </div>
        ) : null}
        {recordatorio?.cuando ? (
          <div class="mt-3 flex flex-wrap items-center gap-2">
            <InlineHelp tone="info" class="min-w-0 flex-1">
              {t('remind.banner', { date: fullDate(locale, recordatorio.cuando) })}
            </InlineHelp>
            <Button size="sm" variant="secondary" onClick={() => recordatorio.poner(null)}>
              {t('remind.remove')}
            </Button>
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
        {busqueda !== null ? (
          <FranjaDeBusqueda
            t={t}
            consulta={busqueda}
            total={encontrados.total}
            leyendo={leyendoTextos}
            onConsulta={setBusqueda}
            onPaso={pasarAlEncontrado}
            onClose={cerrarBusqueda}
          />
        ) : null}
      </header>

      {/* Medida editorial dual: lienzo de hasta 56 rem (896 px) y prosa de texto plano a
          68 ch; en móvil (<640 px) hoja de borde a borde sin márgenes perdidos. */}
      <div
        ref={cajaRef}
        class="sytue-reserva-flotante bg-bg @container min-h-0 flex-1 overflow-y-auto px-0 py-3 sm:px-6 sm:py-6 xl:px-8 max-md:[body:has([data-minimizado])_&]:pb-24"
      >
        <div class="mx-auto flex w-full max-w-4xl flex-col gap-0 sm:gap-2">
          {count > 1 ? (
            <div class="flex justify-end px-4 pb-1 sm:px-0">
              <Button
                variant="ghost"
                size="sm"
                onClick={() => {
                  if (!todasAbiertas) setMedio({ hilo: hiloAbierto, abiertos: true });
                  setOrden((antes) => ({ abrir: !todasAbiertas, vez: (antes?.vez ?? 0) + 1 }));
                }}
              >
                {todasAbiertas ? t('reader.collapseAll') : t('reader.expandAll')}
              </Button>
            </div>
          ) : null}
          <ConfianzaImagenes.Provider value={confianza ?? SIN_CONFIANZA}>
            <TamanoDeLectura.Provider value={tamanoTexto / 100}>
              {ordered.map((msg, idx) => {
                const oculto = hayOcultos && apertura.ocultos.has(msg.id);
                if (oculto && msg.id !== primerOculto) return null;
                return (
                  <div
                    key={msg.id}
                    data-mensaje={oculto ? undefined : msg.id}
                    class="flex flex-col"
                  >
                    {idx > 0 ? (
                      <div
                        aria-hidden="true"
                        class="bg-border-subtle ms-8 hidden h-3 w-0.5 sm:block"
                      />
                    ) : null}
                    {oculto ? (
                      <Button
                        variant="secondary"
                        size="sm"
                        class="mx-4 my-2 sm:mx-0 sm:my-0 pointer-coarse:min-h-[max(44px,2.75rem)]"
                        trailingIcon={<Icon name="chevronDown" size={16} />}
                        onClick={() => {
                          quietoRef.current = false;
                          setMedio({ hilo: hiloAbierto, abiertos: false });
                        }}
                      >
                        {t('reader.showHidden', { count: cuantosOcultos })}
                      </Button>
                    ) : (
                      <ThreadMessage
                        t={t}
                        locale={locale}
                        email={msg}
                        defaultExpanded={
                          msg.id === latest.id ||
                          apertura.sinLeer.has(msg.id) ||
                          // Los que acaban de salir de en medio llegan ya con la orden dada.
                          (apertura.ocultos.has(msg.id) &&
                            Boolean(medio?.abiertos || orden?.solo?.has(msg.id)))
                        }
                        isLatest={msg.id === latest.id && !readOnly}
                        orden={orden}
                        alExpandir={alExpandir}
                        prefetchedBody={msg.id === latest.id ? latestBody : null}
                        precarga={
                          msg.id === latest.id
                            ? {
                                fallida: ultimoFallido,
                                repetir: () => setVezUltimo((n) => n + 1),
                              }
                            : undefined
                        }
                        fragmentos={encontrados.por.get(msg.id)}
                        primeraVez={
                          msg.id === latest.id &&
                          preguntaPrimera &&
                          primeraVez === `${hiloAbierto} ${direccionUltimo}`
                        }
                        onReply={onReply}
                        onWriteTo={onWriteTo}
                        cuerpoExterno={cuerpoExterno}
                        enSpam={enSpam}
                        onReenviarAdjunto={readOnly ? undefined : onReenviarAdjunto}
                        onUsarComoNuevo={
                          !readOnly && propias.includes(msg.from[0]?.email ?? '')
                            ? onUsarComoNuevo
                            : undefined
                        }
                      />
                    )}
                  </div>
                );
              })}
            </TamanoDeLectura.Provider>
          </ConfianzaImagenes.Provider>
          {!readOnly ? (
            <div ref={rapidaRef} class="mt-3 px-3 sm:px-0">
              <QuickReplyBox
                key={`${latest.id} ${vezRapida}`}
                t={t}
                email={latest}
                propias={propias}
                modoInicial={principal}
                bodyText={latestBody?.text}
                abrirVez={abrirRapidaVez}
                alRecuperar={() => setVezRapida((n) => n + 1)}
                onReply={onReply}
                onQuickReply={onQuickReply}
              />
            </div>
          ) : null}
        </div>
      </div>
      {/* Muelle de pulgar exclusivo de móvil (<768 px): triaje y respuesta rápida al
          alcance del dedo, sin backdrop-filter y respetando el área segura inferior. */}
      {!readOnly ? (
        <Toolbar
          class="sytue-mail-mobile-dock flex shrink-0 items-center gap-1 px-3 pt-2 md:hidden"
          aria-label={t('reader.triageGroup')}
        >
          {onArchive ? (
            <Button
              size="sm"
              variant="ghost"
              iconOnly
              class="min-h-11 min-w-11"
              aria-label={t('action.archive')}
              leadingIcon={<Glyph name="archive" size={18} />}
              onClick={() => onArchive(conversation)}
            />
          ) : null}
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
              class="min-h-11 min-w-11"
              aria-label={t('action.trash')}
              leadingIcon={<Glyph name="trash" size={18} />}
              onClick={() => onTrash(conversation)}
            />
          ) : null}
          <Button
            size="sm"
            variant="ghost"
            iconOnly
            class={cx('min-h-11 min-w-11', conversation.flagged && 'text-warning-text')}
            aria-pressed={conversation.flagged}
            aria-label={conversation.flagged ? t('action.unstar') : t('action.star')}
            leadingIcon={<Glyph name="star" filled={conversation.flagged} size={18} />}
            onClick={() => onToggleFlag(conversation)}
          />
          <Dropdown
            label={t('reader.moreActions')}
            align="end"
            side="top"
            trigger={(props) => (
              <Button
                size="sm"
                variant="ghost"
                iconOnly
                class="min-h-11 min-w-11"
                aria-label={t('reader.moreActions')}
                data-mas-acciones
                leadingIcon={<Icon name="ellipsis" size={18} />}
                {...props}
              />
            )}
          >
            {(cerrar) => elementosDelMenu(true, cerrar)}
          </Dropdown>
          {(['etiquetar', 'mover'] as const).map((cual) => (
            <Dropdown
              key={cual}
              cierraAlElegir={cual === 'mover'}
              label={t(cual === 'mover' ? 'reader.moveToFolder' : 'reader.labelConversation')}
              abiertoEn={hojaMovil === cual ? { x: 0, y: window.innerHeight } : null}
              onCerrar={() => setHojaMovil(null)}
            >
              {cual === 'mover' ? menuDeCarpetas : menuDeEtiquetas}
            </Dropdown>
          ))}
          <Button
            size="sm"
            variant="primary"
            class="ms-auto min-h-11 px-4"
            leadingIcon={<Glyph name={principal} size={16} />}
            onClick={() => {
              setAbrirRapidaVez((n) => n + 1);
              rapidaRef.current?.scrollIntoView({ behavior: 'smooth', block: 'nearest' });
            }}
          >
            {/* Con «Posponer» son cinco iconos: en un teléfono de 390 el rótulo ya no cabe. */}
            <span class={onSnooze || principal === 'replyAll' ? 'max-[26rem]:sr-only' : undefined}>
              {t(principal === 'reply' ? 'reader.reply' : 'reader.replyAll')}
            </span>
          </Button>
        </Toolbar>
      ) : null}
      <DialogoBaja
        t={t}
        baja={bajaAbierta}
        desde={bajas?.desde(latest) ?? ''}
        ocupado={unsubBusy}
        onEscribir={(b) => void escribirBaja(b)}
        onClose={() => setBajaAbierta(null)}
      />
      {seguimiento ? (
        <DialogoSeguimiento
          t={t}
          open={siguiendo}
          dias={seguimiento.dias}
          onGuardar={(dias) => {
            seguimiento.poner(dias);
            setSiguiendo(false);
          }}
          onClose={() => setSiguiendo(false)}
        />
      ) : null}
      {recordatorio ? (
        <DialogoRecordatorio
          t={t}
          locale={locale}
          open={recordando}
          onGuardar={(cuando) => {
            recordatorio.poner(cuando);
            setRecordando(false);
          }}
          onClose={() => setRecordando(false)}
        />
      ) : null}
      <AdjuntosDelHilo
        t={t}
        locale={locale}
        open={viendoAdjuntos}
        mensajes={conAdjuntos}
        asunto={latest.subject || t('common.noSubject')}
        leer={adjuntosDe}
        onIrAlMensaje={(id) => {
          setViendoAdjuntos(false);
          irAlMensaje(id, true);
        }}
        onClose={() => setViendoAdjuntos(false)}
      />
    </div>
  );
}

/** Trae arriba un mensaje del hilo, con un poco de aire, y lo devuelve. */
function ponerArriba(caja: HTMLElement, id: string): HTMLElement | null {
  const el = [...caja.querySelectorAll<HTMLElement>('[data-mensaje]')].find(
    (m) => m.dataset.mensaje === id,
  );
  if (!el) return null;
  caja.scrollTop += el.getBoundingClientRect().top - caja.getBoundingClientRect().top - 8;
  return el;
}

/** Lo escrito en la respuesta rápida de cada hilo, mientras dure la sesión y solo aquí. */
const respuestasAMedias = new Map<string, { texto: string; modo: ModoRapido }>();
type ModoRapido = 'reply' | 'replyAll';

/**
 * Respuesta rápida al pie del hilo: empieza como una barra de una línea que invita
 * a contestar sin tapar la conversación, y al pulsar se despliega en sitio con
 * envío directo (Ctrl/Cmd+Intro) o salto al redactor completo conservando lo escrito.
 */
function QuickReplyBox({
  t,
  email,
  propias,
  modoInicial,
  bodyText,
  abrirVez = 0,
  alRecuperar,
  onReply,
  onQuickReply,
}: {
  t: T;
  email: EmailSummary;
  propias: readonly string[];
  /** El de Ajustes → «Respuesta por defecto». */
  modoInicial: ReplyMode;
  bodyText?: string | undefined;
  abrirVez?: number;
  /** Tras «Deshacer» un «Descartar»: lo escrito ya está otra vez guardado. */
  alRecuperar: () => void;
  onReply: (email: EmailSummary, mode: ReplyMode, bodyText?: string, prefix?: string) => void;
  onQuickReply?:
    | ((
        email: EmailSummary,
        mode: 'reply' | 'replyAll',
        replyText: string,
        bodyText?: string,
      ) => Promise<boolean>)
    | undefined;
}): JSX.Element {
  const toast = useToast();
  const hilo = email.threadId;
  const [guardada] = useState(() => respuestasAMedias.get(hilo));
  const [open, setOpen] = useState(guardada !== undefined);
  // Lo recuperado se enseña, pero no se lleva el foco: nadie ha pedido escribir.
  const [enfocar, setEnfocar] = useState(false);
  const [mode, setMode] = useState<ModoRapido>(
    guardada?.modo ?? (modoInicial === 'replyAll' ? 'replyAll' : 'reply'),
  );
  const [text, setText] = useState(guardada?.texto ?? '');
  const [sending, setSending] = useState(false);
  function abrir(): void {
    setEnfocar(true);
    setOpen(true);
  }
  function guardar(texto: string, modo: ModoRapido): void {
    if (texto.trim()) respuestasAMedias.set(hilo, { texto, modo });
    else respuestasAMedias.delete(hilo);
  }
  function vaciar(): void {
    respuestasAMedias.delete(hilo);
    setText('');
    setOpen(false);
  }
  function elegirModo(modo: ModoRapido): void {
    setMode(modo);
    guardar(text, modo);
  }
  function descartar(): void {
    const antes = { texto: text, modo: mode };
    vaciar();
    if (!antes.texto.trim()) return;
    toast.notify({
      tone: 'info',
      title: t('reader.replyDiscarded'),
      action: {
        label: t('compose.undo'),
        onClick: () => {
          respuestasAMedias.set(hilo, antes);
          alRecuperar();
        },
      },
    });
  }
  // Solo la orden NUEVA: la que ya estaba al montar era de otra conversación.
  const abrirVistoRef = useRef(abrirVez);
  useEffect(() => {
    if (abrirVez === abrirVistoRef.current) return;
    abrirVistoRef.current = abrirVez;
    abrir();
  }, [abrirVez]);
  const nombre = displayName(t, email.from);
  const tieneTodos = email.to.length + email.cc.length > 1;
  const aQuienes =
    mode === 'replyAll'
      ? joinAddresses(
          [...email.from, ...email.to, ...email.cc].filter((a) => !propias.includes(a.email)),
        )
      : nombre;
  const rotulo =
    mode === 'replyAll'
      ? t('reader.replyAll')
      : t('reader.quickReplyPlaceholder', { name: nombre });
  const enviarAtajo = atajoDelSistema('Enter');

  async function enviar(): Promise<void> {
    const limpio = text.trim();
    if (!limpio || sending) return;
    if (!onQuickReply) {
      onReply(email, mode, bodyText, limpio);
      vaciar();
      return;
    }
    setSending(true);
    try {
      const ok = await onQuickReply(email, mode, limpio, bodyText);
      if (ok) vaciar();
    } finally {
      setSending(false);
    }
  }

  if (!open) {
    return (
      <div class="border-border bg-surface hover:border-border-strong flex items-center gap-2 rounded-xl border px-3.5 py-2.5 shadow-[var(--shadow-xs)] transition-colors duration-150">
        <button
          type="button"
          onClick={abrir}
          class="text-text-subtle hover:text-text sytue-focus-ring flex min-h-8 min-w-0 flex-1 items-center gap-2.5 rounded-md text-left text-sm transition-colors duration-150"
        >
          <Glyph name={mode} size={16} class="shrink-0" />
          <span class="truncate">{rotulo}</span>
        </button>
        <Button
          size="xs"
          variant="ghost"
          iconOnly
          aria-label={t('reader.quickReplyExpand')}
          title={t('reader.quickReplyExpand')}
          leadingIcon={<Icon name="maximizar" size={14} />}
          onClick={() => onReply(email, mode, bodyText)}
        />
      </div>
    );
  }

  return (
    <Card
      raised={false}
      class="sytue-mail-quickreply-card border-border bg-surface overflow-hidden p-0 shadow-[var(--shadow-sm)]"
    >
      <div class="border-border-subtle flex flex-wrap items-center justify-between gap-2 border-b px-4 py-2">
        <div class="flex min-w-0 items-center gap-2">
          <span class="border-border-subtle bg-surface-sunken rounded-control inline-flex border p-0.5">
            <button
              type="button"
              aria-pressed={mode === 'reply'}
              onClick={() => elegirModo('reply')}
              class={cx(
                'sytue-focus-ring rounded-[3px] px-2 py-1 text-xs font-medium transition-colors duration-150',
                mode === 'reply'
                  ? 'bg-surface text-text shadow-[var(--shadow-xs)]'
                  : 'text-text-muted hover:text-text',
              )}
            >
              {t('reader.reply')}
            </button>
            {tieneTodos ? (
              <button
                type="button"
                aria-pressed={mode === 'replyAll'}
                onClick={() => elegirModo('replyAll')}
                class={cx(
                  'sytue-focus-ring rounded-[3px] px-2 py-1 text-xs font-medium transition-colors duration-150',
                  mode === 'replyAll'
                    ? 'bg-surface text-text shadow-[var(--shadow-xs)]'
                    : 'text-text-muted hover:text-text',
                )}
              >
                {t('reader.replyAll')}
              </button>
            ) : null}
          </span>
          <span class="text-text-muted truncate text-xs" title={aQuienes}>
            {t('reader.to', { addresses: aQuienes })}
          </span>
        </div>
        <Button
          size="xs"
          variant="ghost"
          leadingIcon={<Icon name="maximizar" size={14} />}
          onClick={() => {
            const borrador = text.trim();
            vaciar();
            onReply(email, mode, bodyText, borrador || undefined);
          }}
        >
          {t('reader.quickReplyExpand')}
        </Button>
      </div>
      <div class="px-4 pt-2.5 pb-3.5">
        <Textarea
          rows={3}
          // eslint-disable-next-line jsx-a11y/no-autofocus -- solo si se acaba de abrir a mano
          autoFocus={enfocar}
          class="border-0! bg-transparent! px-0! shadow-none!"
          value={text}
          placeholder={rotulo}
          aria-label={rotulo}
          onInput={(e) => {
            setText(e.currentTarget.value);
            guardar(e.currentTarget.value, mode);
          }}
          onKeyDown={(e) => {
            if ((e.metaKey || e.ctrlKey) && e.key === 'Enter') {
              e.preventDefault();
              void enviar();
            } else if (e.key === 'Escape' && !text.trim()) {
              e.preventDefault();
              setOpen(false);
            }
          }}
        />
        <div class="mt-3 flex flex-wrap items-center justify-between gap-2">
          <span class="text-text-subtle hidden items-center gap-1.5 text-xs sm:inline-flex">
            <Kbd>{enviarAtajo}</Kbd>
            <span>{t('compose.send')}</span>
          </span>
          <div class="ms-auto flex items-center gap-2">
            <Button size="sm" variant="ghost" disabled={sending} onClick={descartar}>
              {t('compose.discard')}
            </Button>
            <Button
              size="sm"
              variant="primary"
              disabled={!text.trim() || sending}
              loading={sending}
              leadingIcon={<Glyph name="reply" size={14} />}
              onClick={() => void enviar()}
            >
              {t('compose.send')}
            </Button>
          </div>
        </div>
      </div>
    </Card>
  );
}

/** Una orden de «Expandir todo» (abrir) o «Plegar todo»; `vez` la distingue de la anterior. */
interface OrdenDelHilo {
  abrir: boolean;
  /** Solo para estos mensajes; sin ella, para todos. */
  solo?: ReadonlySet<string>;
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
  isLatest = false,
  orden,
  alExpandir,
  prefetchedBody,
  precarga,
  fragmentos,
  primeraVez = false,
  onReply,
  onWriteTo,
  cuerpoExterno,
  enSpam,
  onReenviarAdjunto,
  onUsarComoNuevo,
}: {
  /** `t` y `locale` bajan por props desde el lector: nunca se detecta aquí. */
  t: T;
  locale: Locale;
  email: EmailSummary;
  defaultExpanded: boolean;
  isLatest?: boolean;
  /** La última orden de «Expandir todo / Plegar todo» del lector. */
  orden: OrdenDelHilo | null;
  /** Dice al lector si esta tarjeta está desplegada, para el rótulo de esa orden. */
  alExpandir: (id: string, abierto: boolean) => void;
  prefetchedBody: CuerpoLeido | null;
  /** El último lo lee el lector, que también lo cita: si falló, y cómo pedirlo otra vez. */
  precarga?: { fallida: boolean; repetir: () => void } | undefined;
  /** Lo encontrado aquí al buscar en la conversación. */
  fragmentos?: readonly Fragmento[] | undefined;
  /** Quien lo manda no había escrito nunca. */
  primeraVez?: boolean;
  onReply: (email: EmailSummary, mode: ReplyMode, bodyText?: string) => void;
  onWriteTo?: ((address: string) => void) | undefined;
  cuerpoExterno?: ((origen: OrigenExterno) => Promise<CuerpoExterno>) | undefined;
  enSpam: boolean;
  onReenviarAdjunto?: ((email: EmailSummary, eml: Uint8Array) => void) | undefined;
  onUsarComoNuevo?: ((email: EmailSummary) => void) | undefined;
}): JSX.Element {
  const externo = origenExterno(email.id) !== null;
  const cuerpoExternoRef = useRef(cuerpoExterno);
  useLayoutEffect(() => {
    cuerpoExternoRef.current = cuerpoExterno;
  });
  const api = usePrivateMailApi();
  const [expanded, setExpanded] = useState(defaultExpanded);
  const [detallesSobre, setDetallesSobre] = useState(false);
  // Cada orden NUEVA de «Expandir todo / Plegar todo» manda sobre lo que se plegara a
  // mano; la que ya estaba al montar la tarjeta (otro hilo, o un mensaje que acaba de
  // llegar) no.
  const ordenVistaRef = useRef(orden?.vez ?? 0);
  useEffect(() => {
    if (!orden || orden.vez === ordenVistaRef.current) return;
    ordenVistaRef.current = orden.vez;
    if (!orden.solo || orden.solo.has(email.id)) setExpanded(orden.abrir);
  }, [orden, email.id]);
  useEffect(() => {
    alExpandir(email.id, expanded);
  }, [alExpandir, email.id, expanded]);
  useEffect(() => () => alExpandir(email.id, false), [alExpandir, email.id]);
  const [body, setBody] = useState<CuerpoLeido | null>(prefetchedBody);
  const [falloPropio, setFalloPropio] = useState(false);
  const [vezCuerpo, setVezCuerpo] = useState(0);
  const loLeeElLector = precarga !== undefined;
  const cuerpoFallido = !body && (precarga ? precarga.fallida : falloPropio);
  function reintentarCuerpo(): void {
    if (precarga) return precarga.repetir();
    setFalloPropio(false);
    setVezCuerpo((n) => n + 1);
  }
  const [attachments, setAttachments] = useState<AttachmentMeta[]>([]);
  const [adjuntosFallidos, setAdjuntosFallidos] = useState(false);
  const [vezAdjuntos, setVezAdjuntos] = useState(0);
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
      const motivo = enBoveda ? await motivoDe(error) : 'fallo';
      const clave = claveDelMotivo(motivo);
      // Con el Drive de la bóveda, una fusión en curso no deja guardar (ni abrirlo, si
      // la bóveda escribe su clave de firma): no es un fallo, se dice como la puerta.
      toast.notify(
        avisoDeFallo(enBoveda ? error : null, locale, {
          tone: 'danger',
          title: t('reader.saveToDriveFailed'),
          description: clave
            ? t(clave)
            : t('reader.saveToDriveFailedDescription', { name: a.name }),
          // Lo que falta es la clave: el aviso lleva el botón para ir a por ella.
          ...(motivo === 'entrar'
            ? {
                action: {
                  label: translate(locale, 'matrix.signIn'),
                  onClick: () => window.location.assign(urlDeDesbloqueo()),
                },
              }
            : {}),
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
    if (!expanded || body || loLeeElLector) return;
    let vigente = true;
    leerCuerpo(email.id, cuerpoExternoRef.current, api.getMessageBody)
      .then((b) => {
        if (vigente) setBody(b);
        else b.release?.();
      })
      .catch(() => {
        // Se queda el extracto, con el aviso de que falta el resto.
        if (vigente) setFalloPropio(true);
      });
    return () => {
      vigente = false;
    };
  }, [expanded, body, email.id, api, loLeeElLector, vezCuerpo]);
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
    setAdjuntosFallidos(false);
    api
      .listAttachments(email.id)
      .then((res) => vigente && setAttachments(res.attachments))
      .catch(() => vigente && setAdjuntosFallidos(true));
    return () => {
      vigente = false;
    };
  }, [expanded, email.hasAttachment, email.id, externo, body, cuerpoFallido, api, vezAdjuntos]);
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
  const visibles = useMemo(
    () => partes.map((a, i) => [a, i] as const).filter(([a]) => !esFirmaDeSobre(a)),
    [partes],
  );
  // Firmado y sin nada más: no hay bloque de adjuntos que enseñar. Sin esto se
  // caería al aviso «este mensaje trae adjuntos», que sería mentira.
  const soloFirmas = partes.length > 0 && visibles.length === 0;
  // En la bóveda el adjunto y el .eml se descifran aquí y se guardan desde la
  // página: un enlace al BFF daría el error del servicio, que no lee ese buzón.
  // Fuera de ella (sin `PrivateMailProvider`) no existen y se queda el enlace.
  const bajarAdjunto = (api as Partial<PrivateMailApi>).downloadAttachment;
  const bajarOriginal = (api as Partial<PrivateMailApi>).downloadOriginal;
  const bytesDeBoveda = (api as Partial<PrivateMailApi>).originalBytes;
  // Estable: es lo que vuelve a leer el diálogo del original si cambia.
  const leerOriginal = useCallback(async (): Promise<Uint8Array> => {
    if (bytesDeBoveda) return bytesDeBoveda(email.id);
    const blob = await pedirBlob(rawDownloadUrl(email.id, email.subject));
    return new Uint8Array(await blob.arrayBuffer());
  }, [bytesDeBoveda, email.id, email.subject]);
  const [viendoOriginal, setViendoOriginal] = useState(false);
  const [viendo, setViendo] = useState<AdjuntoLegible | null>(null);
  const cuerpoRef = useRef<HTMLDivElement>(null);
  // Se mira al abrir el mensaje y una sola vez: analizar el HTML en cada pintada pararía
  // el lector con un boletín largo.
  const revision = useMemo(
    () => (body?.html ? revisarHtml(body.html) : { enganosos: [], rastreadores: 0 }),
    [body?.html],
  );
  const codigo = useMemo(
    () => codigoVerificacion(email.subject, body?.text || email.preview),
    [email.subject, email.preview, body?.text],
  );
  const [viendoEnlaces, setViendoEnlaces] = useState(false);
  const enlacesDe = useMemo(
    () => (viendoEnlaces && body ? { html: body.html ?? '', texto: body.text ?? '' } : null),
    [viendoEnlaces, body],
  );
  const externosVisibles = useMemo(
    () => (externo ? adjuntosExternosVisibles(body?.adjuntos, body?.html) : []),
    [externo, body?.adjuntos, body?.html],
  );
  // Siempre los mismos objetos: la vista previa busca entre ellos el que tiene delante.
  const legibles = useMemo(
    () =>
      externo
        ? legiblesExternos(externosVisibles)
        : visibles.map(([a, i]) => adjuntoLegible(email.id, i, a, adjuntoDeBoveda)),
    [externo, externosVisibles, visibles, email.id, adjuntoDeBoveda],
  );
  function reenviarAdjunto(): void {
    leerOriginal().then(
      (eml) => onReenviarAdjunto?.(email, eml),
      () =>
        toast.notify({
          tone: 'danger',
          title: t('reader.downloadFailed'),
          description: t('reader.downloadFailedDescription', { name: email.subject }),
        }),
    );
  }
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
      class={cx(
        'overflow-hidden p-0 transition-shadow duration-150 max-sm:rounded-none max-sm:border-x-0',
        expanded
          ? cx('shadow-[var(--shadow-xs)]', resolved === 'light' && 'sytue-correo-tarjeta-clara')
          : 'sytue-mail-thread-collapsed border-border-subtle',
      )}
    >
      <button
        type="button"
        class={cx(
          'hover:bg-bg-subtle sytue-focus-ring flex w-full items-start gap-3 px-4 text-left transition-colors duration-150 sm:px-5',
          expanded ? 'pt-4' : 'py-3',
        )}
        aria-expanded={expanded}
        onClick={() => setExpanded((v) => !v)}
      >
        <Avatar
          name={displayName(t, email.from)}
          src={enSpam ? undefined : senderLogoUrl(email.from[0]?.email)}
          logo
          squircle="mobile"
          size="md"
        />
        <span class="min-w-0 flex-1">
          <span class="flex items-baseline gap-2.5">
            <span
              class={`min-w-0 flex-1 truncate text-[15px] ${unread ? 'text-text font-bold' : 'text-text font-medium'}`}
              title={displayName(t, email.from)}
            >
              {displayName(t, email.from)}
            </span>
            {!expanded && email.hasAttachment ? (
              <span
                class="text-text-subtle shrink-0"
                title={t('list.attachment')}
                role="img"
                aria-label={t('list.attachment')}
              >
                <Glyph name="paperclip" size={14} />
              </span>
            ) : null}
            <time
              class={`shrink-0 text-xs whitespace-nowrap tabular-nums sm:text-sm ${unread ? 'text-text font-semibold' : 'text-text-subtle font-normal'}`}
              dateTime={email.receivedAt}
              title={fullDate(locale, email.receivedAt)}
            >
              {expanded ? (
                <>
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
              <span class="mt-0.5 flex min-w-0 items-center gap-2 text-xs">
                <span class="text-text-subtle truncate" title={email.from[0]?.email}>
                  {email.from[0]?.email}
                </span>
                {resumen === 'verificado' && email.senderAuth ? (
                  <span
                    class="text-success-text inline-flex shrink-0 items-center gap-1 font-medium"
                    title={detalleRemitente(email.senderAuth)}
                  >
                    <Icon name="shield" size={13} aria-hidden="true" />
                    <span class="max-sm:sr-only">{t('reader.senderVerified')}</span>
                  </span>
                ) : null}
              </span>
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
      {expanded ? <Destinatarios t={t} email={email} /> : null}
      {fragmentos?.length ? <FragmentosEncontrados fragmentos={fragmentos} /> : null}

      {expanded ? (
        <div ref={cuerpoRef} class="px-4 pt-3.5 pb-5 sm:px-5">
          {primeraVez ? (
            <InlineHelp tone="info" class="mb-3">
              {t('firstTime.banner', { address: email.from[0]?.email ?? '' })}
            </InlineHelp>
          ) : null}
          {/* Detalle desplegable de verificación SPF/DKIM/DMARC y fecha completa,
              accesible por teclado y en pantalla táctil en vez de depender de `title`. */}
          {resumen === 'verificado' && email.senderAuth ? (
            <div class="mb-3">
              <button
                type="button"
                aria-expanded={detallesSobre}
                onClick={() => setDetallesSobre((v) => !v)}
                class="text-text-subtle hover:text-text sytue-focus-ring rounded-control inline-flex items-center gap-1.5 text-xs transition-colors"
              >
                <Icon name="shield" size={12} aria-hidden="true" class="text-success-text" />
                <span>{t('reader.senderVerified')}</span>
                <Icon name={detallesSobre ? 'chevronUp' : 'chevronDown'} size={12} />
              </button>
              {detallesSobre ? (
                <div class="border-border-subtle bg-bg-subtle/60 mt-2 flex flex-col gap-1 rounded-md border px-3 py-2 text-xs">
                  <p class="text-text-subtle tabular-nums">{fullDate(locale, email.receivedAt)}</p>
                  <p class="text-success-text font-mono text-[11px]">
                    {detalleRemitente(email.senderAuth)}
                  </p>
                </div>
              ) : null}
            </div>
          ) : null}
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
              responder={api.responderInvitacion}
            />
          ) : null}
          <AvisoEnlaces t={t} enganosos={revision.enganosos} />
          <BotonCodigo t={t} codigo={codigo} />
          <MessageBodyView
            t={t}
            rastreadores={revision.rastreadores}
            body={body}
            alReintentar={cuerpoFallido ? reintentarCuerpo : null}
            preview={email.preview}
            emailId={email.id}
            adjuntos={partes}
            remitente={email.from[0]?.email}
            contexto={{ enSpam, autenticacion: resumen }}
            onWriteTo={onWriteTo}
          />
          {externosVisibles.length > 0 ? (
            <div class="border-border-subtle mt-6 border-t pt-4">
              <div class="mb-2.5 flex flex-wrap items-center justify-between gap-x-3">
                <p class="sytue-overline text-text-subtle">
                  {t('reader.attachmentCount', { count: externosVisibles.length })}
                </p>
                <DescargarTodo t={t} asunto={email.subject} adjuntos={legibles} />
              </div>
              <ul class="grid grid-cols-1 gap-2 sm:grid-cols-2">
                {externosVisibles.map((a, i) => {
                  const tipo = extensionAdjunto(a.name, a.type);
                  const legible = legibles.find((l) => l.name === a.name && l.type === a.type);
                  return (
                    <li
                      key={a.id ?? i}
                      class="border-border bg-surface-sunken/50 hover:border-border-strong flex min-w-0 items-center gap-2.5 rounded-lg border p-2.5 transition-colors duration-150"
                    >
                      <AttachmentExtBadge ext={tipo.ext} tone={tipo.tone} />
                      <div class="min-w-0 flex-1">
                        <p class="text-text truncate text-sm font-medium" title={a.name}>
                          {a.name}
                        </p>
                        {a.size ? (
                          <p class="text-text-subtle text-xs tabular-nums">
                            {formatBytes(locale, a.size)}
                          </p>
                        ) : null}
                      </div>
                      {legible ? <BotonVer t={t} adjunto={legible} onVer={setViendo} /> : null}
                      <Button
                        variant="ghost"
                        size="sm"
                        iconOnly
                        disabled={!a.content_base64}
                        aria-label={t('reader.download', { name: a.name })}
                        title={t('reader.download', { name: a.name })}
                        leadingIcon={<Glyph name="download" size={16} />}
                        onClick={() => guardarAdjuntoExterno(a)}
                      />
                    </li>
                  );
                })}
              </ul>
            </div>
          ) : null}
          {!externo && email.hasAttachment && !soloFirmas ? (
            <div class="border-border-subtle mt-6 border-t pt-4">
              <div class="mb-2.5 flex flex-wrap items-center justify-between gap-x-3">
                <p class="sytue-overline text-text-subtle">
                  {visibles.length
                    ? t('reader.attachmentCount', { count: visibles.length })
                    : t('reader.attachments')}
                </p>
                <DescargarTodo t={t} asunto={email.subject} adjuntos={legibles} />
              </div>
              {visibles.length ? (
                <ul class="grid grid-cols-1 gap-2 sm:grid-cols-2">
                  {visibles.map(([a, i], orden) => {
                    const tipo = extensionAdjunto(a.name, a.type);
                    const legible = legibles[orden];
                    return (
                      <li
                        key={i}
                        class="border-border bg-surface-sunken/50 hover:border-border-strong flex min-w-0 flex-wrap items-center gap-2 rounded-lg border p-2.5 transition-colors duration-150"
                      >
                        <EnlaceDeDescarga
                          href={attachmentDownloadUrl(email.id, i)}
                          download={a.name}
                          bajar={
                            bajarAdjunto
                              ? () =>
                                  guardar(() => bajarAdjunto(email.id, i, a.name, a.type), a.name)
                              : undefined
                          }
                          title={t('reader.download', { name: a.name })}
                          class="text-text sytue-focus-ring flex min-w-0 flex-1 basis-48 items-center gap-2.5 rounded-md text-left"
                        >
                          <AttachmentExtBadge ext={tipo.ext} tone={tipo.tone} />
                          <span class="min-w-0 flex-1">
                            <span class="block truncate text-sm font-medium">{a.name}</span>
                            <span class="text-text-subtle block text-xs tabular-nums">
                              {formatBytes(locale, a.size)}
                            </span>
                          </span>
                          <Glyph name="download" size={16} class="text-text-subtle shrink-0" />
                        </EnlaceDeDescarga>
                        {/* Los botones van juntos y bajan juntos: con el nombre delante no
                            caben en la columna de un teléfono. */}
                        <span class="ms-auto flex shrink-0 items-center gap-1">
                          {legible ? <BotonVer t={t} adjunto={legible} onVer={setViendo} /> : null}
                          {/* Archivar un adjunto obligaba a bajarlo y volver a subirlo a
                              mano: el correo y el disco están en la misma suite. */}
                          <Button
                            variant="ghost"
                            size="xs"
                            class="shrink-0 pointer-coarse:min-h-[max(44px,2.75rem)]"
                            disabled={savingTo === i}
                            loading={savingTo === i}
                            onClick={() => void guardarEnDrive(i, a)}
                            title={t('reader.saveToDrive')}
                          >
                            {t('reader.saveToDrive')}
                          </Button>
                        </span>
                      </li>
                    );
                  })}
                </ul>
              ) : adjuntosFallidos ? (
                <AvisoConReintento
                  t={t}
                  texto={t('reader.attachmentsFailed')}
                  alReintentar={() => setVezAdjuntos((n) => n + 1)}
                />
              ) : (
                <span class="border-border bg-bg-subtle text-text-muted inline-flex items-center gap-2 rounded-md border px-3 py-2 text-sm">
                  <Icon name="info" size={16} class="shrink-0" />
                  {t('reader.hasAttachments')}
                </span>
              )}
            </div>
          ) : null}
          <div class="border-border-subtle/70 mt-4 flex flex-wrap items-center gap-2 border-t pt-3">
            {!isLatest ? (
              <>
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
              </>
            ) : null}
            {/* El mensaje ENTERO tal como llegó (.eml): cabeceras, firmas y
                adjuntos incluidos. */}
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
                class="text-text-subtle hover:bg-bg-subtle hover:text-text sytue-focus-ring rounded-control inline-flex items-center gap-1.5 px-2.5 py-1 text-xs transition-colors duration-150 pointer-coarse:min-h-[max(44px,2.75rem)]"
                title={t('reader.downloadOriginalHint')}
              >
                <Glyph name="download" size={14} />
                {t('reader.downloadOriginal')}
              </EnlaceDeDescarga>
            ) : null}
            <MenuDelMensaje
              t={t}
              seleccion={() => seleccionEn(cuerpoRef.current)}
              onCitar={(texto) => onReply(email, 'reply', texto)}
              onReenviarAdjunto={onReenviarAdjunto && !externo ? reenviarAdjunto : null}
              onUsarComoNuevo={onUsarComoNuevo && !externo ? () => onUsarComoNuevo(email) : null}
              onVerOriginal={externo ? null : () => setViendoOriginal(true)}
              onEnlaces={body ? () => setViendoEnlaces(true) : null}
            />
          </div>
          <EnlacesDelMensaje t={t} mensaje={enlacesDe} onClose={() => setViendoEnlaces(false)} />
          <VistaPrevia
            t={t}
            adjunto={viendo}
            todos={legibles}
            onVer={setViendo}
            onClose={() => setViendo(null)}
          />
          <OriginalDelMensaje
            t={t}
            leer={viendoOriginal ? leerOriginal : null}
            onClose={() => setViendoOriginal(false)}
          />
        </div>
      ) : null}
    </Card>
  );
}

/**
 * Para, CC y CCO de un mensaje: una línea cada uno, y enteros al pulsar. Va fuera del botón
 * de la cabecera para que se puedan seleccionar, que es para lo que se despliegan.
 */
function Destinatarios({ t, email }: { t: T; email: EmailSummary }): JSX.Element | null {
  const [abiertos, setAbiertos] = useState(false);
  const [noCaben, setNoCaben] = useState(false);
  const caja = useRef<HTMLDivElement>(null);
  const filas = (
    [
      ['reader.to', email.to],
      ['reader.cc', email.cc],
      ['reader.bcc', email.bcc],
    ] as const
  ).flatMap(([clave, lista]) =>
    lista?.length ? [{ clave, texto: t(clave, { addresses: joinAddresses(lista) }) }] : [],
  );
  const cuantos = email.to.length + email.cc.length + (email.bcc?.length ?? 0);
  useLayoutEffect(() => {
    const el = caja.current;
    if (!el || abiertos) return;
    const mirar = (): void =>
      setNoCaben([...el.children].some((fila) => fila.scrollWidth > fila.clientWidth));
    mirar();
    if (typeof ResizeObserver === 'undefined') return;
    const obs = new ResizeObserver(mirar);
    obs.observe(el);
    return () => obs.disconnect();
  }, [abiertos, email.id]);
  if (filas.length === 0) return null;
  const rotulo = t(abiertos ? 'reader.hideRecipients' : 'reader.showRecipients');
  return (
    <div class="flex items-start gap-1 ps-[4.25rem] pe-4 sm:ps-[4.5rem] sm:pe-5">
      <div ref={caja} class="min-w-0 flex-1">
        {filas.map(({ clave, texto }) => (
          <p
            key={clave}
            class={cx(
              'text-text-subtle text-xs leading-5',
              abiertos ? '[overflow-wrap:anywhere] select-text' : 'truncate',
            )}
            title={abiertos ? undefined : texto}
          >
            {texto}
          </p>
        ))}
      </div>
      {noCaben || cuantos > 3 ? (
        <button
          type="button"
          aria-expanded={abiertos}
          aria-label={rotulo}
          title={rotulo}
          onClick={() => setAbiertos((v) => !v)}
          class="text-text-subtle hover:text-text sytue-focus-ring rounded-control -my-0.5 grid h-6 w-6 shrink-0 place-items-center pointer-coarse:-my-3 pointer-coarse:h-11 pointer-coarse:w-11"
        >
          <Icon name={abiertos ? 'chevronUp' : 'chevronDown'} size={14} />
        </button>
      ) : null}
    </div>
  );
}

/** El adjunto `i` de un mensaje de Sytue: de la bóveda, descifrado aquí; si no, del BFF. */
function adjuntoLegible(
  emailId: string,
  i: number,
  a: AttachmentMeta,
  deBoveda: PrivateMailApi['attachmentBlob'] | undefined,
): AdjuntoLegible {
  return {
    name: a.name,
    type: a.type,
    size: a.size,
    leer: () =>
      deBoveda ? deBoveda(emailId, i, a.type) : pedirBlob(attachmentDownloadUrl(emailId, i)),
  };
}

/** Los de una cuenta externa, que ya vienen con sus bytes. */
const legiblesExternos = (adjuntos: readonly ExternalMailAttachment[]): AdjuntoLegible[] =>
  adjuntos
    .filter((a) => a.content_base64)
    .map((a) => ({
      name: a.name,
      type: a.type,
      size: a.size ?? 0,
      leer: () => Promise.resolve(blobExterno(a)),
    }));

/** Un fichero del BFF, entero. Un fallo es un fallo, no un fichero con el error dentro. */
export async function pedirBlob(url: string): Promise<Blob> {
  const res = await fetch(url, { credentials: 'include' });
  if (!res.ok) throw new Error(String(res.status));
  return res.blob();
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
 * La URL de la parte `i` para PINTARLA. La bóveda y las cuentas externas la traen ya
 * resuelta (`blob:` o `data:`); los mensajes externos nunca caen al BFF de Sytue
 * (`/api/attachments`), porque ese id no existe en Sytue Mail.
 */
function urlDeParte(emailId: string, partes: readonly AttachmentMeta[], i: number): string {
  if (partes[i]?.url) return partes[i].url;
  if (origenExterno(emailId) !== null) return '';
  return attachmentDownloadUrl(emailId, i, true);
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
    : imagenesEnLinea(partes)
        .map(([a, i]) => ({
          src: urlDeParte(email.id, partes, i),
          alt: a.name || t('reader.attachments'),
        }))
        .filter((img) => Boolean(img.src));
  const nombres = externo
    ? adjuntosExternosVisibles(body?.adjuntos, body?.html).map((a) => a.name)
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

/** Insignia compacta de tipo de fichero sobre pares de tokens AA auditados. */
function AttachmentExtBadge({
  ext,
  tone,
}: {
  ext: string;
  tone: 'danger' | 'success' | 'info' | 'warning' | 'neutral';
}): JSX.Element {
  const clases: Record<typeof tone, string> = {
    danger: 'bg-danger-bg text-danger-text border-danger-text/20',
    success: 'bg-success-bg text-success-text border-success-text/20',
    info: 'bg-info-bg text-info-text border-info-text/20',
    warning: 'bg-warning-bg text-warning-text border-warning-text/20',
    neutral: 'bg-surface-sunken text-text-muted border-border',
  };
  return (
    <span
      aria-hidden="true"
      class={cx(
        'rounded-control grid h-9 w-9 shrink-0 place-items-center border text-[11px] font-semibold tracking-tight',
        clases[tone],
      )}
    >
      {ext}
    </span>
  );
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
  rastreadores,
  alReintentar,
}: {
  t: T;
  body: MessageBody | null;
  /** El cuerpo no se ha podido leer: cómo pedirlo otra vez. */
  alReintentar: (() => void) | null;
  preview: string;
  emailId: string;
  /** Partes del mensaje: de ahí salen las imágenes en línea que el cuerpo cita. */
  adjuntos: readonly AttachmentMeta[];
  /** La dirección del remitente: decide si sus imágenes se abren sin preguntar. */
  remitente?: string | undefined;
  contexto?: ContextoDelRemitente | undefined;
  onWriteTo?: ((address: string) => void) | undefined;
  /** Píxeles de seguimiento que trae el mensaje, para decirlo en el aviso de imágenes. */
  rastreadores: number;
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
        rastreadores={rastreadores}
      />
    );
  }
  if (body?.text) {
    return (
      <>
        <ConSuTamano>
          <TextoConCita t={t} texto={body.text} alEscribirA={onWriteTo} />
        </ConSuTamano>
        <ImagenesDelCuerpo t={t} emailId={emailId} adjuntos={adjuntos} />
      </>
    );
  }
  if (preview) {
    return (
      <div>
        <ConSuTamano>
          <p class="text-text text-base leading-relaxed [overflow-wrap:anywhere] whitespace-pre-wrap">
            {preview}
          </p>
        </ConSuTamano>
        {alReintentar ? (
          <AvisoConReintento
            t={t}
            class="mt-3"
            texto={t('reader.bodyFailed')}
            alReintentar={alReintentar}
          />
        ) : body === null ? (
          // Aún cargando el cuerpo completo: el extracto puede estar truncado.
          <div class="mt-3" aria-hidden="true">
            <Skeleton width="60%" height="0.9rem" />
          </div>
        ) : null}
      </div>
    );
  }
  if (alReintentar)
    return <AvisoConReintento t={t} texto={t('reader.bodyFailed')} alReintentar={alReintentar} />;
  return (
    <p class="text-text-subtle text-base leading-relaxed italic">
      {body === null ? t('reader.loadingBody') : t('reader.noTextContent')}
    </p>
  );
}

/** El texto plano de un mensaje, al tamaño de Ajustes → «Tamaño del texto al leer». */
function ConSuTamano({ children }: { children: ComponentChildren }): JSX.Element {
  const factor = useContext(TamanoDeLectura);
  return <div style={factor === 1 ? undefined : { zoom: String(factor) }}>{children}</div>;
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
  rastreadores,
}: {
  t: T;
  emailId: string;
  html: string;
  texto?: string | undefined;
  remitente?: string | undefined;
  contexto?: ContextoDelRemitente | undefined;
  onWriteTo?: ((address: string) => void) | undefined;
  /** Píxeles de seguimiento que trae el mensaje, para decirlo en el aviso de imágenes. */
  rastreadores: number;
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
        <ConSuTamano>
          <TextoConCita t={t} texto={texto} alEscribirA={onWriteTo} />
        </ConSuTamano>
      ) : (
        <HtmlBody
          t={t}
          emailId={emailId}
          html={html}
          remitente={remitente}
          contexto={contexto}
          rastreadores={rastreadores}
        />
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
  const imagenes = imagenesEnLinea(adjuntos)
    .map(([a, i]) => [a, i, urlDeParte(emailId, adjuntos, i)] as const)
    .filter(([, , src]) => Boolean(src));
  if (imagenes.length === 0) return null;
  return (
    <div class="mt-3 flex flex-col gap-3">
      {imagenes.map(([a, i, src]) => (
        <img
          key={`${emailId}:${i}`}
          src={src}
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
 * Y el enlace (`primary-text` claro), para el correo que se invierte de noche: con el del tema
 * oscuro, ya claro, la inversión lo dejaba azul oscuro sobre negro.
 */
const ENLACE_SOBRE_BLANCO = '#0c636b';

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
  /^image\/(jpeg|jpg|pjpeg|png|x-png|gif|webp|avif|bmp|x-icon|vnd\.microsoft\.icon)$/;

/**
 * Adjuntos externos visibles al pie del mensaje: deja fuera las firmas de sobre
 * y las imágenes `inline` con `cid:` que el propio cuerpo HTML ya pinta dentro.
 */
function adjuntosExternosVisibles(
  adjuntos: readonly ExternalMailAttachment[] | undefined,
  html: string | undefined,
): ExternalMailAttachment[] {
  if (!adjuntos || adjuntos.length === 0) return [];
  const htmlMin = html ? html.toLowerCase() : '';
  return adjuntos.filter((a) => {
    if (esFirmaDeSobre({ name: a.name, type: a.type, size: a.size ?? 0 })) return false;
    if (a.inline && a.cid && htmlMin && htmlMin.includes(`cid:${a.cid.toLowerCase()}`)) {
      return false;
    }
    return true;
  });
}

/** Convierte adjuntos externos en `AttachmentMeta` para resolver `cid:` e inline. */
function partesExternas(adjuntos: readonly ExternalMailAttachment[] | undefined): AttachmentMeta[] {
  if (!adjuntos || adjuntos.length === 0) return [];
  return adjuntos.map((a) => {
    const tipo = (a.type || 'application/octet-stream').split(';')[0]!.trim().toLowerCase();
    const tipoNorm =
      tipo === 'image/jpg' || tipo === 'image/pjpeg'
        ? 'image/jpeg'
        : tipo === 'image/x-png'
          ? 'image/png'
          : tipo;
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

/**
 * `tinta` es la del texto alternativo de una imagen que no se ve: la imagen se invierte dos
 * veces, así que ese texto sale tal cual y necesita la de noche.
 */
function inversionNocturna(tinta: string): string {
  return (
    `img{color:${tinta}}` +
    `body{filter:invert(1) hue-rotate(180deg)}` +
    `img,video,picture,svg,[style*="background-image"],[background]{filter:invert(1) hue-rotate(180deg)}` +
    `[style*="background-image"] img,[background] img{filter:none}`
  );
}

/** El correo ya declara reglas propias para modo oscuro: invertirlo lo dejaría claro. */
const SOPORTA_TEMA_OSCURO = /prefers-color-scheme\s*:\s*dark/i;

/**
 * Quita `<base>`, los `<meta http-equiv>` de CSP o refresco y los `<script>` hasta que
 * no quede ninguno: al retirar uno se pueden juntar los trozos de otro
 * (`<scr<script></script>ipt>`). El cierre admite atributos y espacios (`</script >`).
 * Es defensa en profundidad: el iframe ya va sin `allow-scripts` y con CSP.
 */
function limpiarCabeceraAjena(fragmento: string): string {
  let limpio = fragmento;
  let anterior: string;
  do {
    anterior = limpio;
    limpio = limpio
      .replace(/<base\b[^>]*>/gi, '')
      .replace(
        /<meta\b[^>]*http-equiv\s*=\s*["']?(?:content-security-policy(?:-report-only)?|refresh)["']?[^>]*>/gi,
        '',
      )
      .replace(/<script\b[^>]*>[\s\S]*?<\/script\b[^>]*>/gi, '');
  } while (limpio !== anterior);
  return limpio;
}

/** Quita los manejadores `on…=` de unos atributos, también los que se juntan al quitar otro. */
function sinManejadores(atributos: string): string {
  let limpio = atributos;
  let anterior: string;
  do {
    anterior = limpio;
    limpio = limpio.replace(/\son[a-z]+\s*=\s*(?:"[^"]*"|'[^']*'|[^\s>]+)/gi, '');
  } while (limpio !== anterior);
  return limpio;
}

function atributosSegurosHtml(sinDoctype: string): string {
  const mHtml = /<html\b([^>]*)>/i.exec(sinDoctype);
  if (!mHtml?.[1]) return '';
  const attrs: string[] = [];
  const lang = /\blang\s*=\s*(?:"([a-z0-9-]+)"|'([a-z0-9-]+)'|([a-z0-9-]+))/i.exec(mHtml[1]);
  const langVal = lang?.[1] ?? lang?.[2] ?? lang?.[3];
  if (langVal) attrs.push(`lang="${langVal}"`);
  const dir = /\bdir\s*=\s*(?:"(ltr|rtl|auto)"|'(ltr|rtl|auto)'|(ltr|rtl|auto))/i.exec(mHtml[1]);
  const dirVal = dir?.[1] ?? dir?.[2] ?? dir?.[3];
  if (dirVal) attrs.push(`dir="${dirVal.toLowerCase()}"`);
  return attrs.length > 0 ? ' ' + attrs.join(' ') : '';
}

/**
 * Fusiona un documento HTML completo (`<html><head><body>`) dentro del marco del
 * lector preservando los `<style>` del `<head>` (y los sueltos antes de `<body>`) y
 * los atributos del `<body>` (`bgcolor`, `style`, `class`), sin permitir `<base>`,
 * `<meta http-equiv="content-security-policy|refresh">` ni `<script>` ajenos.
 */
function construirDocumentoCorreo(htmlCuerpo: string, cabeceraBase: string): string {
  const sinDoctype = htmlCuerpo.replace(/^\s*<!doctype[^>]*>/i, '');
  const htmlAttrs = atributosSegurosHtml(sinDoctype);
  const mBodyOpen = /<body\b([^>]*)>/i.exec(sinDoctype);
  if (!mBodyOpen) {
    return `<!doctype html><html${htmlAttrs}><head>${cabeceraBase}</head><body>${limpiarCabeceraAjena(htmlCuerpo)}</body></html>`;
  }
  const antesDelBody = sinDoctype.slice(0, mBodyOpen.index);
  let headExtra = '';
  const mHead = /<head\b[^>]*>([\s\S]*?)<\/head>/i.exec(antesDelBody);
  if (mHead?.[1]) {
    headExtra = limpiarCabeceraAjena(mHead[1]);
    // Algunos boletines ponen bloques `<style>` entre `</head>` y `<body>`.
    const fueraDelHead =
      antesDelBody.slice(0, mHead.index) + antesDelBody.slice(mHead.index + mHead[0].length);
    const estilosSueltos = fueraDelHead.match(/<style\b[^>]*>[\s\S]*?<\/style>/gi);
    if (estilosSueltos) headExtra += estilosSueltos.join('');
  } else {
    const estilosSueltos = antesDelBody.match(/<style\b[^>]*>[\s\S]*?<\/style>/gi);
    if (estilosSueltos) headExtra = estilosSueltos.join('');
  }
  const attrsBody = sinManejadores(mBodyOpen[1] ?? '');
  const trasBodyOpen = sinDoctype.slice(mBodyOpen.index + mBodyOpen[0].length);
  // Se busca el ÚLTIMO `</body>` (no el primero): un comentario HTML o un correo
  // reenviado con `</body>` dentro no debe truncar el resto del mensaje.
  const cierres = Array.from(trasBodyOpen.matchAll(/<\/body>/gi));
  const cierre = cierres.at(-1);
  const cuerpo = limpiarCabeceraAjena(cierre ? trasBodyOpen.slice(0, cierre.index) : trasBodyOpen);
  return `<!doctype html><html${htmlAttrs}><head>${cabeceraBase}${headExtra}</head><body${attrsBody}>${cuerpo}</body></html>`;
}

/** Sin contexto (vistas de prueba): nada de qué fiarse. */
const SIN_CONTEXTO: ContextoDelRemitente = { enSpam: true, autenticacion: null };

export function HtmlBody({
  t,
  emailId,
  html,
  remitente,
  contexto = SIN_CONTEXTO,
  rastreadores = 0,
}: {
  t: T;
  emailId?: string | undefined;
  html: string;
  remitente?: string | undefined;
  contexto?: ContextoDelRemitente | undefined;
  rastreadores?: number;
}): JSX.Element {
  const frame = useRef<HTMLIFrameElement>(null);
  const limpiarObsRef = useRef<(() => void) | null>(null);
  const factor = useContext(TamanoDeLectura);
  const factorRef = useRef(factor);
  factorRef.current = factor;
  const medirRef = useRef<(() => void) | null>(null);
  // «Tamaño del texto al leer» no recarga el documento: solo se vuelve a encajar.
  useLayoutEffect(() => medirRef.current?.(), [factor]);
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
  const soportaOscuro = SOPORTA_TEMA_OSCURO.test(html);
  const invertido = maquetado && resolved === 'dark' && !soportaOscuro;
  const esquema = resolved === 'dark' ? 'dark' : 'light';
  const tinta =
    maquetado && !(resolved === 'dark' && soportaOscuro)
      ? TINTA_SOBRE_BLANCO
      : tokenResuelto('--sytue-text', TINTA_SOBRE_BLANCO);
  const enlace = invertido
    ? ENLACE_SOBRE_BLANCO
    : tokenResuelto('--sytue-primary-text', ENLACE_SOBRE_BLANCO);
  const cabeceraBase = `<meta charset="utf-8">
<meta http-equiv="Content-Security-Policy" content="${csp}">
<base target="_blank">
<style>html{color-scheme:${esquema}}html,body{background:transparent}body{margin:0;font:15px/1.6 system-ui,-apple-system,sans-serif;color:${tinta};overflow-wrap:break-word}a{color:${enlace}}${invertido ? inversionNocturna(tokenResuelto('--sytue-text', '#e5ebec')) : ''}</style>`;
  const doc = construirDocumentoCorreo(htmlCuerpo, cabeceraBase);

  const measure = () => {
    const el = frame.current;
    const d = el?.contentDocument;
    if (!el || !d?.body) return;
    const anchoOriginal = d.body.style.width;
    let ultimo = { disponible: -1, ancho: -1, alto: -1, factor: 1 };
    // Desde que se agranda o se reduce, se mide solo el `body`: el documento nunca mide
    // menos que su marco, así que al volver a un tamaño menor dejaría un hueco.
    let soloBody = false;
    const medir = () => {
      const disponible = el.clientWidth;
      const factor = factorRef.current;
      if (factor !== 1 && !soloBody) {
        soloBody = true;
        for (const nodo of [d.documentElement, d.body]) {
          nodo.style.setProperty('height', 'auto', 'important');
          nodo.style.setProperty('min-height', '0', 'important');
        }
      }
      if (
        factor === ultimo.factor &&
        disponible === ultimo.disponible &&
        d.body.scrollWidth === ultimo.ancho &&
        d.body.scrollHeight === ultimo.alto
      ) {
        return;
      }
      d.body.style.transform = '';
      d.body.style.transformOrigin = '';
      // A otro tamaño, el texto se reparte en el ancho que tendrá al escalarlo.
      d.body.style.width =
        factor === 1 || disponible <= 0 ? anchoOriginal : `${disponible / factor}px`;
      const ancho = Math.max(
        d.body.scrollWidth ?? 0,
        factor === 1 ? (d.documentElement?.scrollWidth ?? 0) : disponible / factor,
      );
      let alto = Math.max(
        d.body.scrollHeight ?? 0,
        soloBody ? 0 : (d.documentElement?.scrollHeight ?? 0),
      );
      // Los boletines con tablas fijas de 600–680 px se recortaban en pantallas estrechas
      // (teléfono o panel partido): si desbordan el marco, se ajustan al ancho disponible.
      if (disponible > 0 && (factor !== 1 || ancho > disponible + 2)) {
        const escala = Math.max(Math.min(factor, disponible / ancho), 0.35);
        d.body.style.width = `${ancho}px`;
        d.body.style.transformOrigin = 'top left';
        d.body.style.transform = `scale(${escala})`;
        alto = Math.ceil(Math.max(d.body.scrollHeight ?? 0, alto) * escala);
      }
      ultimo = { disponible, ancho: d.body.scrollWidth, alto: d.body.scrollHeight, factor };
      setHeight(Math.min(Math.max(alto + 16, 80), 12000));
    };
    medir();
    medirRef.current = medir;
    limpiarObsRef.current?.();
    const limpiezas: (() => void)[] = [];
    if (typeof ResizeObserver !== 'undefined') {
      const obs = new ResizeObserver(medir);
      obs.observe(d.body);
      obs.observe(el);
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
          <p class="text-text-subtle min-w-0 flex-1 text-sm">
            {t('reader.remoteContentBlocked')}
            {rastreadores > 0 ? ` ${t('reader.trackers', { count: rastreadores })}` : null}
          </p>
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
