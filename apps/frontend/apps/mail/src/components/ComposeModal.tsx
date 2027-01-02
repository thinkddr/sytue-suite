/**
 * ComposeModal — redaccion/respuesta tipo Gmail dentro de un Modal de @sytue/ui.
 * Campos Para/CC/CCO con autocompletado de contactos (Sytue Contacts), asunto y
 * cuerpo RICH-TEXT (HTML). Envio via BFF (EmailSubmission; el CCO va oculto en el
 * sobre) y el intent del Hub "Adjuntar de Drive". Inserta la firma por cuenta al
 * redactar. El remitente lo fija el servidor con el usuario autenticado; el «De» de
 * una cuenta externa sale por su proveedor (remitentes.ts).
 * docs/CONVENTIONS.md §1, §11.
 */
import type { ComponentChildren, JSX } from 'preact';
import { useEffect, useMemo, useRef, useState } from 'preact/hooks';
import {
  Button,
  ConfirmDialog,
  cx,
  Dropdown,
  FieldGroup,
  Input,
  Select,
  MenuItem,
  Modal,
  Icon,
  IconButton,
  Spinner,
  useToast,
  useUltimo,
  atajoDelSistema,
} from '@sytue/ui';
import {
  type EmailAddress,
  type SendInput,
  type ReplyTemplate,
  MailHttpError,
  SEND_AFTER_MERGE,
  SEND_CANCELED,
  SEND_REJECTED,
  SEND_UNCONFIRMED,
} from '../client/mailApi.js';
import {
  EnvioCancelado,
  envioNoPedido,
  envioYaSalido,
  mismoEnvio,
  useCorreoEnBoveda,
  usePrivateMailApi,
  type EntregaParcial,
  type SendIntent,
} from '../client/privateMailApi.js';
import { claveDelMotivo, motivoDe, useDriveDeLaBoveda } from '../client/driveDeLaBoveda.js';
import { fusionEnCurso } from '@sytue/offline/vault';
import { avisoDeFallo, avisoDeFusion } from '@sytue/shell/vault';
import type { PaginaDeFicheros, PickerItem } from '@sytue/shell';
import { restaurarZoomDelViewport } from '@sytue/ui/browser/zoom';
import { formatDateTime, formatList, formatTime, type Locale } from '@sytue/i18n';
import { useT, type T } from '../i18n/index.js';
import {
  addressToField,
  formatBytes,
  parseAddresses,
  fullDate,
  toLocalInput,
  type ComposeDraft,
} from './utils.js';
import { ROTULOS, opcionesDePosponer, type OpcionDePosponer } from './PosponerMenu.js';

/**
 * Clave de catálogo que explica un rechazo del envío, o null si no hay nada mejor
 * que el genérico. Se traduce por el `code` del servicio —su contrato estable— y
 * NO por su texto en inglés, que es solo el respaldo para clientes sin catálogo.
 */
export function motivoDeEnvio(
  error: unknown,
): 'compose.sendForbidden' | 'compose.sendInvalid' | null {
  if (!(error instanceof MailHttpError)) return null;
  if (error.status === 403) return 'compose.sendForbidden';
  if (error.status === 400 || error.status === 422) return 'compose.sendInvalid';
  return null;
}
/**
 * Los segundos enteros que faltan hasta `releaseAt`, la hora de salida que devuelve el
 * envío; 0 si ya pasó o no se sabe. Al volver a confirmar un envío preparado, la
 * ventana de deshacer es lo que queda de la que se pidió, no la entera otra vez.
 */
export function segundosHasta(releaseAt: string | undefined, ahora = Date.now()): number {
  const hora = releaseAt ? Date.parse(releaseAt) : Number.NaN;
  return Number.isFinite(hora) ? Math.max(0, Math.floor((hora - ahora) / 1000)) : 0;
}
import {
  cargarRichText,
  htmlToText,
  richTextCargado,
  sanitizeHtml,
  textToHtml,
} from '../client/richtext.js';
import { LocalComposeDraftStore, type LocalComposeDraft } from '../client/local-draft.js';
import { RichTextEditor, type EditorControl } from './RichTextEditor.js';

/** Clave de localStorage de la barra de formato del compositor. */
const FORMATO_KEY = 'sytue-mail-formato';
import { bloqueDeFirma, cambiarFirma } from '../client/firmas.js';
import { firmaPara, type Firma } from '../client/enElDispositivo.js';
import { AddressField } from './AddressField.js';
import { mencionaAdjunto, sinCitas } from '../client/adjuntos.js';
import {
  TOPE_A_LA_VISTA,
  distintas,
  fichasDe,
  leerDireccion,
  pasarACco,
} from '../lib/direcciones.js';
import { reducirFoto, sePuedeReducir } from '../lib/reducirFoto.js';
import { LibretaModal, type Destinatario } from './LibretaModal.js';
import { DrivePickerModal } from './DrivePickerModal.js';
import { Glyph } from './glyphs.js';
import { fileToAttachment, type FileAttachment } from '../client/attachments.js';
import type { ExternalMailAccount } from '@sytue/api-clients';
import { externalMailClient } from '../client/externalMail.js';
import { enviarPorCuenta, remitenteElegido, remitentes } from './remitentes.js';

export type { ComposeDraft };

interface Attachment {
  name: string;
  url: string;
}

/** Adjunto de fichero real: bytes en base64 + tamaño para el chip. */

/**
 * Tope de una imagen incrustada en el cuerpo.
 *
 * Más bajo que el de un adjunto cualquiera a propósito: una imagen del cuerpo
 * viaja en base64 dentro del mensaje y CADA destinatario la recibe entera, así que
 * una foto de móvil sin recortar infla el correo cuatro megas para todos. Quien
 * necesite mandar el original lo adjunta, que es lo que un adjunto es.
 */
const DEFAULT_MAX_ATTACHMENT_MB = 2048;
const MAX_ATTACHMENT_MB =
  typeof window !== 'undefined' &&
  typeof (window as unknown as { __SYTUE_MAX_ATTACHMENT_MB__?: number })
    .__SYTUE_MAX_ATTACHMENT_MB__ === 'number'
    ? (window as unknown as { __SYTUE_MAX_ATTACHMENT_MB__: number }).__SYTUE_MAX_ATTACHMENT_MB__
    : DEFAULT_MAX_ATTACHMENT_MB;
const MAX_ATTACHMENT_BYTES = MAX_ATTACHMENT_MB * 1024 * 1024;
const MAX_IMAGEN_EMBEBIDA = MAX_ATTACHMENT_BYTES;

const pesoDe = (ficheros: readonly { size: number }[]): number =>
  ficheros.reduce((n, f) => n + f.size, 0);

/**
 * El atajo de enviar, escrito con los símbolos del teclado y no con palabras.
 *
 * Así no hay que traducirlo a cinco idiomas —«Intro», «Enter», «Invio»— para
 * decir algo que ya dice la tecla. «⌘↵» en un Mac y «Ctrl+↵» en lo demás, con el
 * `atajoDelSistema` de la suite: solo decide un rótulo, el atajo escucha las dos.
 */
export const ATAJO_ENVIAR = atajoDelSistema('Ctrl+↵');

/**
 * Dónde quedó el borrador: en Borradores (`server`), solo en este dispositivo por estar
 * sin conexión (`device`), o en ninguna parte más que en pantalla porque la organización
 * se está fusionando y la bóveda no admite escrituras hasta que acabe (`fusion`). Con
 * `fusion` el redactor NO se cierra: la copia del dispositivo es un único hueco por
 * persona que pisa el siguiente redactor y borra el siguiente guardado en Borradores,
 * así que no vale como sitio donde dejar lo escrito.
 */
type DraftSaveResult = 'server' | 'device' | 'fusion' | null;

/**
 * Una fila de la cabecera de redacción: rótulo a la izquierda, campo desnudo a la
 * derecha, pelo debajo.
 *
 * ANTES ERA UN FORMULARIO APILADO —etiqueta en negrita encima, caja con borde,
 * ayuda debajo, repetido cuatro veces— y eso son cuatro bloques de tres alturas
 * cada uno antes de llegar al cuerpo del mensaje: en un portátil, escribir
 * empezaba por debajo de la mitad de la ventana. Ningún cliente de correo lo
 * hace así, y no es capricho: «Para» y «Asunto» son rótulos de una palabra que
 * no necesitan una línea propia.
 *
 * EL ANILLO DE FOCO SE PROMETÍA Y NO SE PINTABA. El campo desnudo apaga el suyo
 * con `focus-visible:!shadow-none` —si no, sale un aro alrededor del texto y otro
 * marco dentro de la fila— y aquí solo quedaba un cambio de gris del pelo:
 * `border-border` → `border-border-strong`, o sea 0,12 → 0,16 de opacidad de
 * tinta. Eso no es un indicador de foco, es un matiz que no se ve ni mirándolo.
 * Quien tabula por la cabecera no sabía en qué campo estaba.
 *
 * Ahora la fila pinta el aro CANÓNICO en su variante interior —la de las filas a
 * ancho completo, styles.css— y solo con `:focus-visible`, igual que
 * `ChoiceCard`: con el ratón no aparece nada, con el teclado se enciende la fila
 * entera. Va acotado a `input` a propósito: el botón «CC/CCO» vive en esta misma
 * fila y trae su propio anillo, y dos aros concéntricos se leen peor que uno.
 *
 * El rótulo mantiene su `<label for>`: cambia dónde se pinta, no lo que anuncia.
 *
 * EL ERROR VA DENTRO DE LA FILA, no detrás de ella. Colgando fuera se lo comían
 * los 16px de separación del contenedor: el aviso quedaba flotando entre dos
 * campos, más cerca del siguiente que del que fallaba, y además empujaba toda la
 * cabecera hacia abajo al aparecer. Y lleva icono además de color, como el
 * `FieldGroup` del sistema: un error que solo se distingue por ser rojo no lo
 * distingue quien no separa el rojo del gris.
 */
function FilaDeCabecera({
  label,
  htmlFor,
  error,
  children,
  extra,
}: {
  label: string;
  htmlFor: string;
  error?: string;
  children: ComponentChildren;
  extra?: ComponentChildren;
}): JSX.Element {
  return (
    <div
      class={cx(
        'border-border focus-within:border-border-strong border-b transition-colors duration-150',
        // `border-danger` y no el token `danger-border`, que NO EXISTE en
        // theme.css, así que la clase no llegaba a generarse y el campo con error
        // se quedaba con el pelo gris de siempre. El aviso decía «indica un
        // destinatario» y el campo al que se refería no se señalaba de ninguna
        // manera.
        error && 'border-danger',
      )}
    >
      <div class="flex items-center gap-2 px-1">
        {/* Un solo tamaño de letra. Con `text-xs sm:text-sm` el rótulo cambiaba de
            cuerpo a mitad de camino sin que nada más lo hiciera, y a 12px contra
            los 16px del valor la pareja se leía descuadrada: en una fila, rótulo y
            contenido comparten línea base y el rótulo se distingue por el COLOR,
            no por ser más pequeño. */}
        <label for={htmlFor} class="text-text-muted w-16 shrink-0 py-2 text-sm">
          {label}
        </label>
        <div class="min-w-0 flex-1">{children}</div>
        {extra}
      </div>
      {error ? (
        <p
          id={`${htmlFor}-error`}
          class="text-danger-text flex items-center gap-1 px-1 pb-1.5 text-xs"
          role="alert"
        >
          <Icon name="danger" size={14} />
          {error}
        </p>
      ) : null}
    </div>
  );
}

/** Título del modal según el asunto prefijado (Re:/Fwd:) o redacción nueva. */
function composeTitle(t: T, subject?: string): string {
  if (/^\s*re:/i.test(subject ?? '')) return t('compose.replyTitle');
  if (/^\s*(fwd?|rv):/i.test(subject ?? '')) return t('compose.forwardTitle');
  return t('compose.newTitle');
}

/**
 * HTML inicial del editor: cuerpo (cita de respuesta) + firma, salvo que ya venga
 * compuesto (un borrador reabierto, «Usar como nuevo» o un envío deshecho).
 */
export function seedHtml(
  initial: ComposeDraft | undefined,
  signature: string,
  isDraft: boolean,
): string {
  // Un borrador reabierto, «Usar como nuevo» o un envío deshecho ya trae su HTML
  // compuesto (con la firma que tuviera, o sin ella si se quitó): convertir `body`
  // aplanaría el formato y volver a añadir `bloqueDeFirma` la duplicaría. Sin
  // `htmlBody` (redactar nuevo, responder…) sigue como antes.
  if (initial?.htmlBody !== undefined) return initial.htmlBody;
  const bodyHtml = textToHtml(initial?.body ?? '');
  return isDraft ? bodyHtml : bodyHtml + bloqueDeFirma(signature);
}

/** Adjunto de un borrador reabierto (ya en base64) → forma interna con tamaño,
 *  para el chip de la lista. El tamaño es una estimación (3/4 de la base64):
 *  no hace falta decodificar solo para enseñar una cifra aproximada. */
function reopenedAttachment(a: {
  name: string;
  type: string;
  contentBase64: string;
  contentId?: string;
}): FileAttachment {
  return {
    name: a.name,
    type: a.type,
    contentBase64: a.contentBase64,
    size: Math.floor((a.contentBase64.length * 3) / 4),
    ...(a.contentId ? { contentId: a.contentId } : {}),
  };
}

interface Props {
  /** Idioma ya negociado en el servidor; llega por props desde la isla raíz. */
  locale: Locale;
  open: boolean;
  /** Ámbito de la copia local: nunca se comparte un borrador entre cuentas. */
  ownerId: string;
  initial?: ComposeDraft | undefined;
  /** Id del mailbox Borradores (role=drafts) necesario para EmailSubmission. */
  draftMailboxId: string | null;
  /** Id del borrador abierto (al reabrir uno de la carpeta Borradores) para editarlo/descartarlo. */
  draftId?: string | null | undefined;
  /** Firma por cuenta; se inserta al redactar (no al reabrir un borrador). */
  signature?: string | undefined;
  /** Las firmas de más de este dispositivo: la de cada dirección «De» y las que se eligen. */
  firmas?: readonly Firma[] | undefined;
  /**
   * Pregunta antes de escribir a un dominio de fuera de la organización por primera vez;
   * dice si se sigue. Ausente, no se pregunta.
   */
  aceptaFuera?: ((correos: string[]) => Promise<boolean>) | undefined;
  /** Se ha minimizado o vuelto a abrir: con él a un lado, el resto de Mail se usa igual. */
  onMinimizar?: ((minimizado: boolean) => void) | undefined;
  /**
   * Cómo cierra el padre un redactor minimizado para abrir otro: guarda lo escrito y dice
   * si pudo. Si no pudo, el redactor vuelve a abrirse con su aviso.
   */
  cerrarRef?: { current: (() => Promise<boolean>) | null } | undefined;
  /**
   * Adjuntos de Drive con los que ABRIR el compositor, ya resueltos a
   * nombre+enlace. Los pone quien llega desde Drive con «Adjuntar a un correo»
   * (intent attach-drive-to-mail): el deep-link solo trae ids y el padre los
   * resuelve antes de abrir, para que aquí no haya que saber nada de Drive.
   */
  initialDriveAttachments?: Attachment[] | undefined;
  /**
   * Direcciones «De» disponibles (enviar-como): la primaria primero, luego los
   * alias verificados. Con más de una se muestra el selector; el servidor valida
   * la propiedad. Vacío/una sola ⇒ se envía desde la primaria (sin selector).
   */
  fromOptions?: string[] | undefined;
  /**
   * Las cuentas externas conectadas (fase B, punto 6): las que pueden enviar salen
   * en el «De» detrás de las de Sytue, y elegir una manda el correo por su proveedor
   * (`/external-mail/{id}/send`, con `expected_address`), sin deshacer ni programar,
   * que son de la cola de Sytue. El borrador se sigue guardando en Sytue.
   */
  externalAccounts?: readonly ExternalMailAccount[] | undefined;
  /** Ventana de deshacer (s) tras «Enviar»; 0 = enviar sin retención (sin undo). */
  undoSeconds?: number | undefined;
  /**
   * Las plantillas de respuesta de la cuenta: el menú «Plantillas» del pie las
   * inserta donde estaba el cursor. Se crean en Ajustes de Mail.
   */
  templates?: readonly ReplyTemplate[] | undefined;
  onClose: () => void;
  /** Se guardó/actualizó o se envió un borrador: el padre refresca la lista. */
  onSaved?: (() => void) | undefined;
  /** Envío con ventana de deshacer: el padre, al deshacer, saca el diferido de la
   * cola (por id) y reabre el compositor con `reopen` (el estado justo enviado). */
  onUndoSend?: ((outboundId: string, reopen: ComposeDraft) => void) | undefined;
  /**
   * Una respuesta (`initial.answers`) ha salido por Sytue: el padre marca el original
   * como respondido cuando el envío deja de poder deshacerse. `outboundId` y
   * `undoSeconds` son los del envío retenido; sin ellos, ya salió.
   */
  onAnswered?:
    ((answers: string, outboundId: string | undefined, undoSeconds: number) => void) | undefined;
  /**
   * «Enviar y archivar» de una respuesta: tras salir, el padre archiva la conversación
   * del correo contestado (`initial.answers`). Sin él, el botón no sale (no se está
   * contestando, o la vista no tiene a dónde archivar).
   */
  onEnviarYArchivar?: ((answers: string) => void) | undefined;
}

/**
 * El redactor se monta la primera vez que se abre, cuando ya está parse5
 * (`cargarRichText`): así no viaja en el JS inicial de Mail. Cerrado no pintaba nada
 * ni corría ningún efecto (todos esperan a `open`), así que montarlo al abrir es
 * lo mismo que tenerlo montado desde el principio. Si el trozo no llega, el redactor
 * se cierra con un aviso y el siguiente «Redactar» lo vuelve a intentar.
 */
export function ComposeModal(props: Props): JSX.Element | null {
  const [listo, setListo] = useState(richTextCargado);
  const toast = useToast();
  const t = useT(props.locale);
  const { open, onClose } = props;
  useEffect(() => {
    if (listo || !open) return;
    let vigente = true;
    cargarRichText().then(
      () => vigente && setListo(true),
      () => {
        if (!vigente) return;
        toast.notify({ tone: 'danger', title: t('compose.openFailed') });
        onClose();
      },
    );
    return () => {
      vigente = false;
    };
  }, [listo, open, onClose, toast, t]);
  return listo ? <Redactor {...props} /> : null;
}

const SIN_FIRMAS: readonly Firma[] = [];

/**
 * El redactor a un lado: una pestaña al pie con su asunto, que lo devuelve entero. A la
 * izquierda del «+» en escritorio y encima de la barra inferior en el teléfono: ninguno de
 * los dos se puede quedar debajo.
 */
function BarraMinimizada({
  t,
  asunto,
  onAbrir,
}: {
  t: T;
  asunto: string;
  onAbrir: () => void;
}): JSX.Element {
  const rotulo = asunto || t('compose.newTitle');
  const boton = useRef<HTMLButtonElement>(null);
  // Al minimizar, el foco viene aquí: si no, se quedaría en un diálogo que ya no está.
  useEffect(() => boton.current?.focus({ preventScroll: true }), []);
  return (
    <button
      ref={boton}
      type="button"
      // Lo que desplaza por debajo deja su hueco al verla, como con el «+».
      data-minimizado=""
      aria-label={t('compose.restore', { subject: rotulo })}
      onClick={onAbrir}
      class="bg-surface-raised border-border-strong text-text sytue-focus-ring hover:bg-bg-subtle fixed right-24 bottom-[max(1rem,var(--sytue-safe-bottom,0px))] z-20 flex h-12 max-w-80 min-w-56 items-center gap-2 rounded-lg border px-4 text-sm font-medium shadow-[var(--shadow-xl)] max-md:inset-x-4 max-md:bottom-[calc(max(1rem,var(--sytue-safe-bottom,0px))+4.5rem)] max-md:max-w-none"
    >
      <Glyph name="compose" size={16} class="shrink-0" />
      <span class="min-w-0 flex-1 truncate text-left">{rotulo}</span>
      <Icon name="chevronUp" size={16} class="shrink-0" aria-hidden="true" />
    </button>
  );
}

function Redactor({
  locale,
  open,
  ownerId,
  initial,
  draftMailboxId,
  draftId: initialDraftId,
  signature = '',
  firmas = SIN_FIRMAS,
  aceptaFuera,
  onMinimizar,
  cerrarRef,
  initialDriveAttachments,
  fromOptions = [],
  externalAccounts = [],
  undoSeconds = 0,
  templates = [],
  onClose,
  onSaved,
  onUndoSend,
  onAnswered,
  onEnviarYArchivar,
}: Props): JSX.Element | null {
  const t = useT(locale);
  const { sendEmail, saveDraft, deleteDraft, cancelScheduled, forgetSend } = usePrivateMailApi();
  const enBoveda = useCorreoEnBoveda();
  const toast = useToast();
  // Dirección «De»: por defecto la primera opción (la primaria). El selector solo
  // aparece si hay alias (más de una opción). `primaryFrom` es un primitivo estable
  // para las deps del efecto (no la lista, que cambia de referencia por render).
  const primaryFrom = fromOptions[0] ?? '';
  // Las opciones del «De»: las de Sytue y, detrás, las cuentas externas que envían.
  const opcionesDe = useMemo(
    () => remitentes(fromOptions, externalAccounts),
    [fromOptions, externalAccounts],
  );
  // «De» inicial: la compartida/delegada o la cuenta externa si el borrador la trae y
  // está disponible (responder desde un buzón compartido o desde la cuenta a la que
  // escribieron); si no, la primaria. El servidor verifica.
  const wantFrom =
    initial?.from && opcionesDe.some((o) => o.valor === initial.from)
      ? initial.from
      : (opcionesDe[0]?.valor ?? '');
  // Desplegada de serie: es la barra que compone el correo, y ocultarla por
  // defecto la escondía justo de quien no sabía que existía. Preferencia por
  // navegador: quien la cierra una vez no vuelve a verla salvo que la reabra.
  const [formatoVisible, setFormatoVisibleEstado] = useState(
    () => typeof localStorage === 'undefined' || localStorage.getItem(FORMATO_KEY) !== '0',
  );
  const setFormatoVisible = (f: (v: boolean) => boolean) =>
    setFormatoVisibleEstado((v) => {
      const n = f(v);
      if (typeof localStorage !== 'undefined') localStorage.setItem(FORMATO_KEY, n ? '1' : '0');
      return n;
    });
  const [from, setFrom] = useState(wantFrom);
  // Lo que enseña el desplegable es lo que se usa: un valor que ya no está (la cuenta
  // se desconectó, o la copia del dispositivo es de antes) se queda en la primera.
  const elegido = remitenteElegido(from, opcionesDe);
  const cuentaDe = elegido?.cuenta
    ? externalAccounts.find((c) => c.instance_id === elegido.cuenta)
    : undefined;
  const externalApi = useMemo(externalMailClient, []);
  const [to, setTo] = useState(initial?.to ?? '');
  const [cc, setCc] = useState(initial?.cc ?? '');
  const [bcc, setBcc] = useState(initial?.bcc ?? '');
  const [showCcBcc, setShowCcBcc] = useState(Boolean(initial?.cc || initial?.bcc));
  const [subject, setSubject] = useState(initial?.subject ?? '');
  const [bodyHtml, setBodyHtml] = useState('');
  // Remonta el editor rich-text al (re)abrir para fijar su contenido inicial sin
  // pelear con el caret de un contenteditable controlado.
  const [editorKey, setEditorKey] = useState(0);
  const [attachments, setAttachments] = useState<Attachment[]>([]);
  const [files, setFiles] = useState<FileAttachment[]>([]);

  /**
   * Inserta una imagen del disco en el cuerpo y devuelve su `cid`.
   *
   * Lo hace el compositor y no el editor porque los adjuntos son suyos: el editor
   * solo sabe escribir el `<img src="cid:…">` que apunta a la parte. Devolver null
   * cuando algo no cuadra permite al editor no dejar un hueco roto en el texto.
   *
   * El tope es el mismo que el de un adjunto cualquiera: una imagen incrustada
   * pesa igual en el mensaje, y quien la pega desde una cámara no distingue una
   * cosa de la otra.
   */
  const insertarImagenLocal = async (file: File): Promise<string | null> => {
    if (!file.type.startsWith('image/')) return null;
    if (file.size > MAX_IMAGEN_EMBEBIDA) {
      toast.notify({
        tone: 'danger',
        title: t('compose.imageTooLarge', { max: Math.round(MAX_IMAGEN_EMBEBIDA / 1024 / 1024) }),
      });
      return null;
    }
    const att = await fileToAttachment(file);
    // Identificador estable y sin caracteres raros: acaba en una cabecera del
    // mensaje, y el BFF además lo valida antes de emitirlo.
    const cid = `img${crypto.randomUUID().replace(/-/g, '')}`;
    setFiles((prev) => [...prev, { ...att, contentId: cid }]);
    return cid;
  };
  const [sending, setSending] = useState(false);
  // Solo el guardado a mano. El automático no apaga nada: «Enviar» lo espera y ya está.
  const [saving, setSaving] = useState(false);
  const [autoguardando, setAutoguardando] = useState(false);
  const [guardadoA, setGuardadoA] = useState<Date | null>(null);
  const enviandoRef = useUltimo(sending);
  // Los adjuntos que se están leyendo o reduciendo, por su nombre: «Enviar» los espera.
  const [preparando, setPreparando] = useState<string[]>([]);
  // Lo que tarda en leerse es de ESTE mensaje: si entretanto se abre otro, no entra en él.
  const apertura = useRef(0);
  const [preguntaFotos, setPreguntaFotos] = useState<{
    peso: number;
    responder: (reducir: boolean) => void;
  } | null>(null);
  const [soltando, setSoltando] = useState(false);
  // Muchas direcciones a la vista: qué se iba a hacer cuando se preguntó.
  const [muchas, setMuchas] = useState<'enviar' | 'programar' | null>(null);
  // Panel «Programar envío»: hora elegida (datetime-local, hora del navegador).
  const [showSchedule, setShowSchedule] = useState(false);
  const [scheduleAt, setScheduleAt] = useState('');
  // Si el envío en curso es «Enviar y archivar»: sobrevive a la pregunta de «¿sin
  // adjuntos?», que vuelve a llamar a `handleSend` por su cuenta.
  const archivarTrasEnviar = useRef(false);
  // El envío de ESTE redactor: la misma operación en todos los reintentos de LO MISMO,
  // como la app de Fyne (`privateOutgoingEditor` en envio_privado.go). Con una nueva en
  // cada pulsación, un envío que se preparó y no se pudo confirmar salía dos veces: el
  // núcleo confirma lo preparado por su cuenta (`RunOutbound`) y el reintento era otro
  // correo. Si lo que se pide cambia antes de quedar preparado (se corrigió tras un
  // fallo), es otra operación: el núcleo rechaza para siempre la misma con otro
  // contenido. Nace con el primer intento y se olvida al reabrir o cuando acaba.
  //
  // `dudoso`: preparar falló sin decir si llegó a quedar en el diario del núcleo (una
  // respuesta perdida a mitad de `outbound.prepare`). Puede estar preparado entero, y
  // entonces `RunOutbound` lo envía por su cuenta: antes de pedir una versión corregida
  // con otra operación hay que cancelarlo (`soltarLoDudoso`), o salían las dos.
  const intentoDeEnvio = useRef<{ intent: SendIntent; envio: SendInput; dudoso?: boolean } | null>(
    null,
  );
  // Lo que quedó preparado sin confirmar (`SEND_UNCONFIRMED`), o rechazado sin poder
  // cancelarlo: lo que se pidió y cómo reabrirlo si se deshace. Mientras esté, enviar
  // solo vuelve a confirmar ESO, y lo escrito no se puede tocar (`inert`): lo preparado
  // ya no cambia, y lo que se corrigiera se perdía al confirmar sin que nadie lo dijera.
  // Es estado y no una ref porque decide lo que se pinta.
  const [preparado, setPreparado] = useState<{ input: SendInput; reopen: ComposeDraft } | null>(
    null,
  );
  /** La operación de `envio`: la de antes si pide lo mismo; si no, otra (y suelta aquella). */
  const intentoPara = (envio: SendInput): { intent: SendIntent; reintento: boolean } => {
    const actual = intentoDeEnvio.current;
    if (actual && mismoEnvio(actual.envio, envio))
      return { intent: actual.intent, reintento: true };
    if (actual) forgetSend(actual.intent);
    const nuevo = { intent: { operation: crypto.randomUUID() }, envio };
    intentoDeEnvio.current = nuevo;
    return { intent: nuevo.intent, reintento: false };
  };
  const olvidarIntento = (): void => {
    if (intentoDeEnvio.current) forgetSend(intentoDeEnvio.current.intent);
    intentoDeEnvio.current = null;
    setPreparado(null);
  };
  // Las fechas fijas de «Programar envío» (las de posponer: más tarde hoy, mañana, el
  // fin de semana, la semana que viene). Se calculan al ABRIR el panel: el render no
  // lee el reloj, y un redactor abierto desde la mañana no debe ofrecer «más tarde hoy»
  // por la noche.
  const [atajosProgramar, setAtajosProgramar] = useState<
    { opcion: OpcionDePosponer; fecha: Date }[]
  >([]);
  // Selector «Adjuntar desde Drive» abierto (modal sobre el compositor).
  const [drivePickerOpen, setDrivePickerOpen] = useState(false);
  // Con el buzón en la bóveda, el Drive de la bóveda, que la puerta del correo abre
  // sola (`null` sin bóveda). Si el Drive de la persona también está en la bóveda, el
  // selector lo lista descifrando aquí y adjunta una COPIA del fichero: el Drive del
  // servidor es entonces una copia congelada, y un enlace a él no lleva a nada. Si no,
  // el selector de siempre, con enlaces al Drive del servidor.
  const driveBoveda = useDriveDeLaBoveda();
  const [drivePickerBoveda, setDrivePickerBoveda] = useState(false);
  const listarBoveda = useMemo(() => {
    if (!driveBoveda) return undefined;
    let listado: Promise<(ruta: string, cursor?: string) => Promise<PaginaDeFicheros>> | null =
      null;
    return async (ruta: string, cursor?: string): Promise<PaginaDeFicheros> => {
      try {
        listado ??= Promise.all([driveBoveda.usar(), import('../client/driveCifrado.js')]).then(
          ([drive, cifrado]) => cifrado.listadoDeDrive(drive),
        );
        return await (
          await listado
        )(ruta, cursor);
      } catch (error) {
        // «Reintentar» vuelve a abrir el Drive si fue eso lo que falló.
        listado = null;
        // Abrir el Drive de la bóveda en un dispositivo nuevo escribe su clave, y una
        // fusión en curso no lo deja: se dice como la puerta y no como un fallo
        // (`aviso`, ver `SelectorDeFicheros`); «Reintentar» sirve cuando acabe.
        if (fusionEnCurso(error))
          throw Object.assign(new Error('drive'), {
            description: avisoDeFusion(locale).title,
            aviso: true,
          });
        const clave = claveDelMotivo(await motivoDe(error));
        throw Object.assign(new Error('drive'), clave ? { description: t(clave) } : {});
      }
    };
  }, [driveBoveda, t, locale]);
  // El icono de Contactos de cada fila abre la libreta y añade lo elegido a ESE
  // campo, con el nombre delante del correo como hace el autocompletado.
  const [libretaPara, setLibretaPara] = useState<'to' | 'cc' | 'bcc' | null>(null);
  // «Te adjunto…» sin adjunto: se pregunta una vez antes de enviar (client/adjuntos.ts).
  const [sinAdjuntos, setSinAdjuntos] = useState(false);
  // Sin asunto: también se pregunta una vez, ANTES que lo de los adjuntos. Un correo
  // sin asunto casi siempre es un olvido, y llega al otro lado como «(Sin asunto)».
  const [sinAsunto, setSinAsunto] = useState(false);
  const anyadirDeLibreta = (elegidos: Destinatario[]) => {
    const texto = elegidos.map(addressToField).join(', ');
    const juntar = (prev: string) => {
      const base = prev.trim().replace(/[,;]\s*$/, '');
      return base ? `${base}, ${texto}, ` : `${texto}, `;
    };
    if (libretaPara === 'to') {
      setTo(juntar);
      if (toError) setToError('');
    } else if (libretaPara === 'cc') setCc(juntar);
    else if (libretaPara === 'bcc') setBcc(juntar);
    setLibretaPara(null);
  };
  // A un lado para seguir leyendo. Lo escrito vive en este componente y no en el diálogo,
  // así que cerrarlo a la vista no lo toca, y se sigue guardando en Borradores.
  const [minimizado, setMinimizado] = useState(false);
  const [toError, setToError] = useState('');
  // Id del borrador en curso: viene del prop al reabrir uno, o se fija al guardar
  // por primera vez, para que un segundo guardado actualice en vez de duplicar. Es una
  // ref y no estado: no se pinta, y quien espera a un guardado en curso y guarda
  // después tiene que leer el id que ese guardado acaba de dar, no el de su cierre (que
  // crearía otro borrador). Lo escriben abrir y guardar.
  const draftIdRef = useRef<string | null>(initialDraftId ?? null);
  // El guardado en curso, para que cerrar con Escape espere a saber si guardó en vez de
  // cerrar a ciegas (`handleClose`).
  const guardadoEnCurso = useRef<Promise<DraftSaveResult> | null>(null);
  const [localReady, setLocalReady] = useState(false);
  const [localDraftBlocked, setLocalDraftBlocked] = useState(false);
  const localDraftStore = useMemo(
    () => (ownerId ? new LocalComposeDraftStore(ownerId) : null),
    [ownerId],
  );
  const fileInput = useRef<HTMLInputElement>(null);
  // Para insertar una plantilla donde estaba el cursor sin volver controlado el editor.
  const editorControl = useRef<EditorControl | null>(null);
  /**
   * Dónde tiene que estar el cursor cuando la ventana termina de montarse.
   *
   * No estaba en ninguna parte útil: el `Modal` da el foco al PRIMER elemento
   * enfocable del panel, y ese es la X de cerrar de su cabecera. Se abría el
   * compositor y había que ir a buscar el campo con el ratón antes de escribir
   * una letra —o pulsar Tab dos veces—, cuando abrir esta ventana significa
   * exactamente una cosa: quiero escribir.
   *
   * A dónde va depende de para qué se abrió: en un mensaje nuevo falta el
   * destinatario, así que al «Para»; al responder o reenviar el destinatario ya
   * está puesto y lo que falta es el texto, así que al cuerpo.
   */
  const destinoDelFoco = useRef<'to' | 'body' | null>('to');

  // La firma solo se usa en el instante de ABRIR (semilla del cuerpo), así que se
  // lee por REF y no entra en las dependencias del efecto de abajo. Desde que la
  // firma vive en el servidor —antes en localStorage, que resolvía en el primer
  // render— puede llegar tarde, y si fuera dependencia ese efecto se volvería a
  // ejecutar con el compositor ABIERTO: resetea todos los campos y se perdería el
  // correo a medio escribir.
  // Con las de cada dirección, por lo mismo.
  const signatureRef = useRef(signature);
  signatureRef.current = firmaPara(firmas, wantFrom, signature);
  // La que se puso en el cuerpo, para cambiarla por otra; null si no se sabe (un borrador).
  const firmaPuesta = useRef<string | null>(null);

  // POR EL MISMO MOTIVO, `t` y `toast` tampoco pueden ser dependencias, y esto no
  // era una precaución: era un BUCLE INFINITO con el compositor abierto.
  //
  // `useT(locale)` devuelve una función NUEVA en cada llamada (createAppTranslator
  // construye la closure al vuelo), así que cambiaba en cada render. El efecto de
  // abajo la tenía como dependencia y hace `setEditorKey(k => k + 1)`: efecto →
  // cambio de estado → render → `t` nueva → efecto otra vez, sin parar. Mientras
  // giraba, cada vuelta reseteaba «Para», «Asunto» y el cuerpo y remontaba el
  // editor, así que no se podía escribir NADA: ni el destinatario, ni el remitente,
  // ni el mensaje. El botón de redactar abría una ventana muerta.
  //
  // Las dos van por ref: se usan dentro del efecto pero no deben dispararlo.
  const tRef = useRef(t);
  tRef.current = t;
  const toastRef = useRef(toast);
  toastRef.current = toast;
  // Los adjuntos que llegan del intent son un array: prop nueva en cada render del
  // padre y, como dependencia, el mismo bucle por otra puerta.
  const driveAttachRef = useRef(initialDriveAttachments);
  driveAttachRef.current = initialDriveAttachments;
  const forgetSendRef = useRef(forgetSend);
  forgetSendRef.current = forgetSend;

  // Al cerrar, lo que el API guardaba de un envío que no salió de aquí (lo compuesto,
  // que con adjuntos pesa) se suelta ya: solo servía para reintentarlo con lo mismo, y
  // volver a abrir el redactor, que también lo soltaba, puede no pasar. Lo preparado en
  // el diario del núcleo no se toca.
  useEffect(() => {
    if (open || !intentoDeEnvio.current) return;
    forgetSendRef.current(intentoDeEnvio.current.intent);
    intentoDeEnvio.current = null;
  }, [open]);

  // Al (re)abrir, sincroniza los campos con el borrador inicial (responder, etc.).
  useEffect(() => {
    if (!open) return;
    let active = true;
    localDraftDismissedRef.current = false;
    apertura.current += 1;
    setPreparando([]);
    setGuardadoA(null);
    setLocalReady(false);
    setLocalDraftBlocked(false);
    setFrom(wantFrom);
    setTo(initial?.to ?? '');
    setCc(initial?.cc ?? '');
    setBcc(initial?.bcc ?? '');
    // Un borrador reabierto con solo CCO tiene que enseñarla: con la fila
    // plegada, la copia oculta seguiría ahí pero invisible hasta enviar.
    setShowCcBcc(Boolean(initial?.cc || initial?.bcc));
    setSubject(initial?.subject ?? '');
    setBodyHtml(seedHtml(initial, signatureRef.current, Boolean(initialDraftId)));
    firmaPuesta.current =
      initialDraftId || initial?.htmlBody !== undefined ? null : signatureRef.current;
    setMinimizado(false);
    destinoDelFoco.current = (initial?.to ?? '').trim() ? 'body' : 'to';
    setEditorKey((k) => k + 1);
    // Los adjuntos que llegan del intent son el punto de partida, no un extra:
    // si aquí se vaciara siempre, abrir desde Drive perdería justo los ficheros
    // por los que se abrió.
    setAttachments(driveAttachRef.current ?? []);
    // Los ficheros de un borrador reabierto son el punto de partida, igual que
    // los de Drive de arriba: antes se vaciaban siempre, así que reabrir un
    // borrador con imágenes incrustadas o adjuntos los enseñaba vacíos — y el
    // siguiente autoguardado los borraba DE VERDAD del servidor.
    setFiles((initial?.attachments ?? []).map(reopenedAttachment));
    setToError('');
    draftIdRef.current = initialDraftId ?? null;
    setShowSchedule(false);
    setScheduleAt('');
    // Un redactor reabierto es otro envío: otra operación. Lo que el API guardaba del
    // anterior se suelta (por ref: el API no es dependencia de este efecto); lo que ya
    // estuviera preparado sigue en el diario del núcleo, que lo confirma solo.
    if (intentoDeEnvio.current) forgetSendRef.current(intentoDeEnvio.current.intent);
    intentoDeEnvio.current = null;
    setPreparado(null);
    if (initial || initialDraftId || (driveAttachRef.current?.length ?? 0) > 0) {
      setLocalReady(true);
      return;
    }
    if (!localDraftStore) {
      setLocalReady(true);
      return;
    }
    void localDraftStore
      .read()
      .then((local) => {
        if (!active || local === null) return;
        setFrom(local.from || wantFrom);
        setTo(local.to);
        setCc(local.cc);
        setBcc(local.bcc);
        setShowCcBcc(Boolean(local.cc || local.bcc));
        setSubject(local.subject);
        setBodyHtml(local.bodyHtml);
        firmaPuesta.current = null;
        setAttachments(local.attachments);
        setFiles(local.files);
        if (local.to.trim()) destinoDelFoco.current = 'body';
        setEditorKey((key) => key + 1);
        toastRef.current.notify({
          tone: 'info',
          title: tRef.current('compose.draftRestoredOffline'),
        });
      })
      .catch(() => {
        if (!active) return;
        setLocalDraftBlocked(true);
        toastRef.current.notify({ tone: 'danger', title: tRef.current('compose.draftFailed') });
      })
      .finally(() => active && setLocalReady(true));
    return () => {
      active = false;
    };
    // Sin `t`, `toast` ni los adjuntos: los tres cambian de identidad en cada
    // render y aquí solo se leen. Ver el bloque de refs de arriba.
  }, [open, initial, initialDraftId, wantFrom, ownerId, localDraftStore]);

  /**
   * Lleva el cursor a donde se escribe, en cuanto hay dónde escribir.
   *
   * Depende de `editorKey` y no solo de `open` porque el efecto de arriba remonta
   * el editor (`key`) al abrir: enfocar antes de ese remonte da el foco a un
   * `contenteditable` que el siguiente render tira, y el cursor acaba otra vez en
   * ninguna parte. `editorKey` cambia exactamente cuando el cuerpo se (re)monta
   * —al abrir y al restaurar la copia local—, así que sirve de señal de «ya está
   * puesto». Fuera de esos dos momentos no se mueve nada: robar el foco a quien
   * está tecleando es peor que no darlo.
   */
  useEffect(() => {
    if (!open || minimizado || destinoDelFoco.current === null) return;
    const id = destinoDelFoco.current === 'body' ? 'compose-body' : 'compose-to';
    document.getElementById(id)?.focus();
  }, [open, editorKey, minimizado]);

  /**
   * ⌘/Ctrl+Intro envía, como en Gmail, Outlook y Mail de macOS.
   *
   * Va en `document` y no en un `onKeyDown` del diálogo porque el cuerpo es un
   * `contenteditable` con su propio manejador y el asunto es un `input`: colgarlo
   * de un `<div>` contenedor convierte un elemento no interactivo en manejador de
   * teclado (y el linter de accesibilidad lo dice con razón).
   *
   * El manejador se lee por REF en cada pulsación en vez de re-registrarse: si
   * fuera dependencia del efecto, el listener se quitaría y pondría en cada
   * tecla que se escribe en el asunto.
   */
  // AL CERRAR EL REDACTOR, LA PÁGINA VUELVE A SU ESCALA.
  //
  // El suelo de 16px evita que iOS amplíe por culpa NUESTRA, pero no repara la
  // sesión de quien ya venía ampliado ni la de quien pellizcó para leer una
  // dirección larga. Al salir del redactor, la escala se restablece.
  //
  // LA DEPENDENCIA ES `open` Y NO `[]`, y no es un detalle de estilo: este
  // componente NO SE DESMONTA. `MailApp` lo pinta siempre y le pasa `open`, así
  // que una limpieza con `[]` solo correría al desmontar Mail entero —es decir,
  // nunca— y el arreglo se quedaría escrito y sin efecto. Con `open`, la
  // limpieza se dispara justo cuando pasa a `false`, que es al cerrar.
  //
  // Cuelga de ahí y no de cada salida a propósito: de aquí se sale por enviar,
  // por programar, por descartar y por la X, y colgarlo de los cuatro son tres
  // oportunidades de olvidarse en el quinto que se añada.
  useEffect(() => {
    if (!open) return;
    return restaurarZoomDelViewport;
  }, [open]);

  const enviarConTeclado = useRef<() => void>(() => undefined);
  enviarConTeclado.current = () => {
    if (sending || saving || preparando.length > 0 || drivePickerOpen || minimizado) return;
    // ⌘/Ctrl+Intro es «Enviar» a secas, aunque antes se probara «Enviar y archivar».
    // Con algo preparado es reintentar lo que ya se pidió, archivar incluido.
    if (!preparado) archivarTrasEnviar.current = false;
    void handleSend();
  };
  useEffect(() => {
    if (!open) return;
    const alPulsar = (e: KeyboardEvent): void => {
      if (e.key !== 'Enter' || !(e.metaKey || e.ctrlKey)) return;
      e.preventDefault();
      enviarConTeclado.current();
    };
    document.addEventListener('keydown', alPulsar);
    return () => document.removeEventListener('keydown', alPulsar);
  }, [open]);

  /**
   * El panel de «Programar envío» nace al final del diálogo, que en un correo con
   * texto ya está por debajo del borde visible: se pulsaba el reloj del pie y
   * aparentemente no pasaba nada. Enfocar su campo lo trae a la vista (el
   * navegador desplaza hasta el foco) y además deja el cursor en lo único que hay
   * que rellenar.
   */
  useEffect(() => {
    if (!showSchedule) return;
    // El foco solo trae el CAMPO, y a ras del borde: el panel entero (rótulo, campo
    // y botón) a la vista, y el foco sin volver a desplazar.
    document.getElementById('compose-schedule')?.scrollIntoView({ block: 'nearest' });
    document.getElementById('compose-schedule-at')?.focus({ preventScroll: true });
  }, [showSchedule]);

  /**
   * Cambia la firma del cuerpo por `nueva`. `elegida`: desde el menú, y entonces se pone
   * aunque no se encuentre la de antes; al cambiar de dirección «De», solo si sigue intacta.
   */
  function ponerFirma(nueva: string, elegida: boolean): void {
    // Elegida otra vez, entra aunque se hubiera borrado a mano.
    if (!elegida && nueva === firmaPuesta.current) return;
    const cuerpo = cambiarFirma(bodyHtml, firmaPuesta.current, nueva, elegida);
    if (cuerpo === null) return;
    firmaPuesta.current = nueva;
    // Desde el menú se sigue escribiendo; desde «De», el foco se queda en el desplegable.
    destinoDelFoco.current = elegida ? 'body' : null;
    setBodyHtml(cuerpo);
    setEditorKey((k) => k + 1); // el editor solo lee su contenido al montarse
  }

  function localDraft(): LocalComposeDraft {
    return { from, to, cc, bcc, subject, bodyHtml, attachments, files };
  }

  async function persistLocalDraft(): Promise<void> {
    if (!localDraftStore) throw new Error('encrypted_offline_unavailable');
    await localDraftStore.write(localDraft());
  }

  const localDraftTimerRef = useRef<number | null>(null);
  const localDraftDismissedRef = useRef(false);

  async function removeLocalDraft(): Promise<void> {
    localDraftDismissedRef.current = true;
    setLocalDraftBlocked(true);
    if (localDraftTimerRef.current !== null) {
      window.clearTimeout(localDraftTimerRef.current);
      localDraftTimerRef.current = null;
    }
    await localDraftStore?.delete().catch(() => undefined);
  }

  // Salvaguarda continua en el dispositivo: protege también un cierre forzado
  // del webview, no solo el botón Guardar o el cierre limpio del modal.
  useEffect(() => {
    if (!open || !localReady || localDraftBlocked || localDraftDismissedRef.current) return;
    const timer = window.setTimeout(() => {
      localDraftTimerRef.current = null;
      if (localDraftDismissedRef.current) return;
      const content = Boolean(
        to.trim() || cc.trim() || bcc.trim() || subject.trim() || htmlToText(bodyHtml).trim(),
      );
      if (content) {
        void localDraftStore
          ?.write({
            from,
            to,
            cc,
            bcc,
            subject,
            bodyHtml,
            attachments,
            files,
          })
          .catch(() => undefined);
      } else {
        void localDraftStore?.delete().catch(() => undefined);
      }
    }, 500);
    localDraftTimerRef.current = timer;
    return () => {
      window.clearTimeout(timer);
      if (localDraftTimerRef.current === timer) localDraftTimerRef.current = null;
    };
  }, [
    open,
    localReady,
    localDraftBlocked,
    ownerId,
    localDraftStore,
    from,
    to,
    cc,
    bcc,
    subject,
    bodyHtml,
    attachments,
    files,
  ]);

  // Adjuntar ficheros del disco (del menú o soltándolos encima): los lee a base64 y los
  // añade a la lista. Entran los que se pueden y se nombran los que no. Dice si entró alguno.
  async function handleFilesChosen(list: FileList | readonly File[] | null): Promise<boolean> {
    const elegidos = Array.from(list ?? []);
    if (fileInput.current) fileInput.current.value = ''; // permite re-elegir el mismo fichero
    if (elegidos.length === 0) return false;
    const vez = apertura.current;
    const caben = elegidos.filter((f) => f.size <= MAX_ATTACHMENT_BYTES);
    const fuera = elegidos.filter((f) => f.size > MAX_ATTACHMENT_BYTES).map((f) => f.name);
    const grandes = caben.filter(sePuedeReducir);
    const reducir =
      grandes.length > 0 &&
      (await new Promise<boolean>((responder) =>
        setPreguntaFotos({ peso: pesoDe(grandes), responder }),
      ));
    setPreguntaFotos(null);
    if (vez !== apertura.current) return false;
    const nombres = caben.map((f) => f.name);
    setPreparando((prev) => [...prev, ...nombres]);
    const nuevos: FileAttachment[] = [];
    const enteras: string[] = []; // se pidió reducirlas y no se ha podido
    let antes = 0;
    let despues = 0;
    // De uno en uno: con diez fotos a la vez, un teléfono se queda sin memoria.
    for (const f of caben) {
      try {
        const listo = reducir && grandes.includes(f) ? await reducirFoto(f) : f;
        nuevos.push(await fileToAttachment(listo));
        if (listo !== f) {
          antes += f.size;
          despues += listo.size;
        } else if (reducir && grandes.includes(f)) enteras.push(f.name);
      } catch {
        fuera.push(f.name);
      }
    }
    if (vez !== apertura.current) return false;
    setPreparando((prev) => prev.slice(nombres.length));
    setFiles((prev) => [...prev, ...nuevos]);
    if (antes > 0)
      toast.notify({
        tone: 'success',
        title: t('compose.photoReduced', {
          before: formatBytes(locale, antes),
          after: formatBytes(locale, despues),
        }),
      });
    // Se había dicho que irían sin la ubicación.
    if (enteras.length > 0)
      toast.notify({
        tone: 'warning',
        title: t('compose.photoKept', { names: formatList(locale, enteras) }),
      });
    if (fuera.length > 0)
      toast.notify({
        tone: 'danger',
        title: t('compose.attachSkipped', { names: formatList(locale, fuera) }),
      });
    return nuevos.length > 0;
  }

  // Soltar ficheros encima del redactor los adjunta. Se escucha en el documento porque
  // soltarlos al lado también cuenta: el navegador los abriría y se iría la página, con lo
  // escrito dentro. Un texto arrastrado sigue su camino.
  const alSoltar = useUltimo((ficheros: File[]) => {
    if (!sending && !saving && !preparado) void handleFilesChosen(ficheros);
  });
  useEffect(() => {
    if (!open || minimizado) return;
    const esDelRedactor = (e: DragEvent): boolean =>
      e.target instanceof Element &&
      Boolean(e.target.closest('[role="dialog"]')?.querySelector('[data-compose-campos]'));
    const conFicheros = (e: DragEvent): boolean => e.dataTransfer?.types.includes('Files') ?? false;
    const encima = (e: DragEvent): void => {
      if (!conFicheros(e)) return;
      e.preventDefault();
      const dentro = esDelRedactor(e);
      if (e.dataTransfer) e.dataTransfer.dropEffect = dentro ? 'copy' : 'none';
      setSoltando(dentro);
    };
    const soltar = (e: DragEvent): void => {
      setSoltando(false);
      if (!conFicheros(e)) return;
      e.preventDefault();
      if (esDelRedactor(e)) alSoltar.current(Array.from(e.dataTransfer?.files ?? []));
    };
    // Sin `relatedTarget` es que se sale de la ventana.
    const salir = (e: DragEvent): void => {
      if (!e.relatedTarget) setSoltando(false);
    };
    document.addEventListener('dragover', encima);
    document.addEventListener('drop', soltar);
    document.addEventListener('dragleave', salir);
    return () => {
      setSoltando(false);
      document.removeEventListener('dragover', encima);
      document.removeEventListener('drop', soltar);
      document.removeEventListener('dragleave', salir);
    };
  }, [open, minimizado, alSoltar]);

  /** Bloque HTML con los enlaces de adjuntos de Drive (si los hay). */
  function driveLinksHtml(): string {
    if (attachments.length === 0) return '';
    const items = attachments
      .map((a) => `<li><a href="${a.url.replace(/"/g, '%22')}">${textToHtml(a.name)}</a></li>`)
      .join('');
    return `<p>${textToHtml(t('compose.driveAttachmentsHeading'))}</p><ul>${items}</ul>`;
  }

  /** Cuerpo HTML final saneado (cuerpo + enlaces de Drive) para enviar. */
  function composedHtml(): string {
    return sanitizeHtml(`${bodyHtml}${driveLinksHtml()}`);
  }

  /** Cuerpo en texto plano (el borrador es text/plain) + enlaces de Drive. */
  function composedTextForDraft(): string {
    const links = attachments.map((a) => `${a.name}: ${a.url}`).join('\n');
    const text = htmlToText(bodyHtml);
    return links ? `${text}\n\n${t('compose.driveAttachmentsHeading')}\n${links}` : text;
  }

  // La copia para uno mismo la puso la app al abrir: por sí sola no es nada escrito.
  const hasContent = (): boolean =>
    [to, cc, bcc].some((campo) =>
      fichasDe(campo).some(
        (f) =>
          leerDireccion(f).correo.toLowerCase() !==
          (initial?.copiaPropia ?? '').trim().toLowerCase(),
      ),
    ) ||
    Boolean(subject.trim() || htmlToText(bodyHtml).trim()) ||
    files.length + attachments.length + preparando.length > 0;

  // Guarda (o actualiza, si ya tiene id) el borrador. Devuelve si se persistió. No
  // exige destinatario, a diferencia de enviar: un borrador puede estar incompleto.
  // Formato enriquecido (negrita, listas…) y ficheros/imágenes incrustadas SÍ se
  // guardan (htmlBody + attachments, igual que el envío): antes se recortaban a
  // texto plano sin adjuntos porque nada llamaba a saveDraft con esos campos, no
  // porque el servicio no supiera guardarlos.
  //
  // La CCO también se guarda: va en la cabecera `Bcc` del borrador (solo ahí; el
  // envío nunca la escribe) y vuelve al reabrirlo. Antes se perdía en el primer
  // autoguardado, y reabrir un borrador la enseñaba vacía — y se enviaba sin ella.
  //
  // `silencioso`: el autoguardado en tiempo real no debe interrumpir con un aviso
  // de fallo en cada tecleo — ya lo intentará el siguiente disparo, y si sigue sin
  // ir al cerrar, ese sí avisa (silencioso=false).
  function doSave(silencioso = false): Promise<DraftSaveResult> {
    // Detrás del que esté en marcha: los dos a la vez, sin id todavía, crearían dos borradores.
    const anterior = guardadoEnCurso.current;
    const enCurso = anterior
      ? anterior.then(
          () => guardar(silencioso),
          () => guardar(silencioso),
        )
      : guardar(silencioso);
    guardadoEnCurso.current = enCurso;
    const fin = (): void => {
      if (guardadoEnCurso.current === enCurso) guardadoEnCurso.current = null;
    };
    enCurso.then(fin, fin);
    return enCurso;
  }
  async function guardar(silencioso: boolean): Promise<DraftSaveResult> {
    const enMarcha = silencioso ? setAutoguardando : setSaving;
    enMarcha(true);
    try {
      const id = draftIdRef.current;
      const res = await saveDraft({
        ...(id ? { id } : {}),
        to: parseAddresses(to),
        ...(cc ? { cc: parseAddresses(cc) } : {}),
        ...(bcc ? { bcc: parseAddresses(bcc) } : {}),
        subject,
        textBody: composedTextForDraft(),
        htmlBody: composedHtml(),
        ...(files.length ? { attachments: files } : {}),
      });
      draftIdRef.current = res.id;
      await removeLocalDraft();
      setGuardadoA(new Date());
      onSaved?.();
      return 'server';
    } catch (error) {
      // Con el buzón en la bóveda, guardar en Borradores escribe en ella, y una fusión
      // de la organización no lo deja hasta que acabe. No es un fallo del borrador: se
      // dice como la puerta, y lo escrito se queda en pantalla para guardarlo cuando
      // acabe (quien llama no cierra con `fusion`). La copia del dispositivo es solo la
      // de siempre contra un cierre forzado, no un sitio donde dejarlo.
      if (fusionEnCurso(error)) {
        await persistLocalDraft().catch(() => undefined);
        if (!silencioso) toast.notify(avisoDeFusion(locale));
        return 'fusion';
      }
      if (!navigator.onLine || error instanceof TypeError) {
        try {
          await persistLocalDraft();
        } catch {
          if (!silencioso) toast.notify({ tone: 'danger', title: t('compose.draftFailed') });
          return null;
        }
        if (!silencioso) toast.notify({ tone: 'info', title: t('compose.draftSavedOffline') });
        return 'device';
      }
      if (!silencioso) toast.notify({ tone: 'danger', title: t('compose.draftFailed') });
      return null;
    } finally {
      enMarcha(false);
    }
  }

  // Botón «Guardar borrador»: guarda y cierra; si falla, o si una fusión no deja
  // guardarlo en Borradores, deja el modal abierto con todo lo escrito.
  async function handleSaveClick(): Promise<void> {
    // Con un envío preparado sin confirmar, cerrar dejaría el borrador en Borradores y
    // el correo saliendo por su cuenta: dos copias de lo mismo. Se repite el aviso.
    if (preparado) {
      avisarSinConfirmar(preparado.input, preparado.reopen);
      return;
    }
    const sinCancelar = await cancelarDudosoAlCerrar();
    if (sinCancelar === null) return;
    const result = await doSave();
    if (result !== null && result !== 'fusion') {
      // El camino local ya explica que la copia vive en ESTE dispositivo. No
      // superponer después un segundo toast genérico que pueda parecer servidor.
      if (sinCancelar) avisarQueNoSeCancelo(result);
      else if (result === 'server') {
        toast.notify({ tone: 'success', title: t('compose.draftSaved') });
      }
      onClose();
    }
  }

  /**
   * Cerrar guardando (Escape, clic fuera, «Guardar borrador») con un intento dudoso:
   * se guardaba como borrador y la versión dudosa, si había quedado preparada, salía sola;
   * reenviar ese borrador la mandaba dos veces. Se cancela antes, y si se cancela, lo
   * escrito queda en la copia que el núcleo devuelve a Borradores (`adoptarBorrador`).
   * Dice si no se pudo cancelar (para avisarlo al cerrar), o `null` si una fusión no deja
   * y el redactor sigue abierto.
   */
  async function cancelarDudosoAlCerrar(): Promise<boolean | null> {
    if (!intentoDeEnvio.current?.dudoso) return false;
    setSending(true);
    try {
      const r = await cancelarPreparado();
      if (r === 'fusion') return null;
      return r === 'salio' || r === 'fallo';
    } finally {
      setSending(false);
    }
  }

  /** Se cierra guardando algo que no se pudo cancelar: puede que salga o que ya saliera. */
  function avisarQueNoSeCancelo(guardado: 'server' | 'device'): void {
    toast.notify({
      tone: 'warning',
      title: t('compose.sendUnconfirmed'),
      description: t(
        guardado === 'server' ? 'compose.unconfirmedKeptDraft' : 'compose.draftSavedOffline',
      ),
    });
  }

  // Autoguardado EN VIVO, como Gmail: unos segundos sin tocar el teclado y el
  // borrador ya está en el servidor, así que cerrar (clic fuera, Escape) no
  // depende de que ese guardado exprés no falle — solo confirma lo que ya está.
  //
  // El primer disparo tras abrir/reabrir se OMITE (el ref `montado`): si no, un
  // borrador que se reabre sin tocar nada se reguarda solo con verse, y con
  // varias pestañas abiertas del mismo borrador cada una lo pisaría a la vez.
  //
  // Con algo preparado sin confirmar, tampoco: lo escrito ya no se puede tocar, y un
  // borrador de lo que puede que ya haya salido son dos copias de lo mismo.
  const montado = useRef(false);
  useEffect(() => {
    montado.current = false;
  }, [open, initialDraftId]);
  useEffect(() => {
    if (!open) return;
    if (!montado.current) {
      montado.current = true;
      return;
    }
    if (sending || saving || preparado || !hasContent()) return;
    const temporizador = setTimeout(() => {
      // Si entretanto se pulsó «Enviar», guardarlo dejaría en Borradores lo que ya sale.
      if (!enviandoRef.current) void doSave(true);
    }, 2000);
    return () => clearTimeout(temporizador);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [open, to, cc, bcc, subject, bodyHtml, files, attachments]);

  // Cerrar con Escape / clic fuera: se autoguarda como borrador si hace falta (no
  // se pierde lo escrito) y, si quedó guardado, cierra sin preguntar — es lo que ya
  // hizo el autoguardado en vivo de arriba la mayor parte de las veces. «Descartar»
  // y «Enviar» NO pasan por aquí.
  //
  // Devuelve si se cerró: quien quiere abrir otro redactor encima de uno minimizado
  // (`cerrarRef`) tiene que saber si lo escrito quedó a salvo.
  async function handleClose(): Promise<boolean> {
    // En pleno envío no se cierra: decide lo que pase con él (si sale, el redactor se
    // cierra solo; si no, lo escrito tiene que seguir en pantalla). Antes se cerraba sin
    // guardar ni mirar nada, y un envío que fallaba después perdía el texto.
    if (sending) return false;
    // Ni con un adjunto a medio leer, que se perdería sin decirlo: es un momento.
    if (preparando.length > 0) return false;
    // Lo mismo que «Guardar borrador»: preparado y sin confirmar no se cierra sin más.
    // Enviar vuelve a confirmarlo; la X, que pregunta, es la forma de irse.
    if (preparado) {
      avisarSinConfirmar(preparado.input, preparado.reopen);
      return false;
    }
    // Un intento dudoso se cancela antes de guardarlo como borrador
    // (`cancelarDudosoAlCerrar`).
    const sinCancelar = await cancelarDudosoAlCerrar();
    if (sinCancelar === null) return false;
    // Con un autoguardado a medias, se espera a que acabe en vez de cerrar a ciegas: si
    // fallaba después (un 500, sin almacén local), lo escrito se perdía sin decirlo. Y
    // luego se guarda lo de ahora, con el id que ese guardado haya dado.
    while (guardadoEnCurso.current) await guardadoEnCurso.current;
    if (hasContent()) {
      const guardado = await doSave(true);
      // Durante una fusión no se puede dejar en Borradores, y cerrar lo dejaría solo en
      // el hueco del dispositivo, que pisa el siguiente redactor: no se cierra, y se
      // dice por qué. Para irse sin guardarlo está la X, que pregunta.
      if (guardado === 'fusion') {
        toast.notify(avisoDeFusion(locale));
        return false;
      }
      // Con cualquier otro fallo, lo mismo: si no quedó ni en Borradores ni en el
      // dispositivo (`null`), cerrar perdía lo escrito sin decirlo. Antes solo la
      // fusión dejaba el redactor abierto; sin almacén local, o con él bloqueado, un
      // 500 al guardar lo cerraba igual. Se queda abierto con el fallo en rojo.
      if (guardado === null) {
        toast.notify({ tone: 'danger', title: t('compose.draftFailed') });
        return false;
      }
      if (sinCancelar) avisarQueNoSeCancelo(guardado);
    }
    onClose();
    return true;
  }
  useEffect(() => {
    if (!cerrarRef) return;
    cerrarRef.current = async () => {
      const habia = hasContent();
      const cerrado = await handleClose();
      if (!cerrado)
        minimizar(false); // con el aviso delante, y todo lo escrito
      // Se fue sin que nadie lo cerrara: se dice dónde ha quedado.
      else if (habia) toast.notify({ tone: 'success', title: t('compose.draftSaved') });
      return cerrado;
    };
    return () => {
      cerrarRef.current = null;
    };
  });
  function minimizar(v: boolean): void {
    // Al volver se sigue escribiendo donde se estaba: en el cuerpo.
    if (!v) destinoDelFoco.current = 'body';
    setMinimizado(v);
    onMinimizar?.(v);
  }

  // Cerrar con la X: a diferencia de clic-fuera/Escape, PREGUNTA. Es el único
  // control que ofrece no guardar — descartar el borrador entero, o borrarlo de
  // Borradores si el autoguardado ya lo había dejado ahí — en vez de autoguardar
  // sin más. Sin contenido no hay nada que preguntar. Con un guardado en curso también
  // pregunta (antes cerraba sin hacerlo); en pleno envío no hace nada, como Escape.
  const [confirmDiscard, setConfirmDiscard] = useState(false);
  function handleCloseButtonClick(): void {
    if (sending) return;
    if (preparado || hasContent()) {
      setConfirmDiscard(true);
      return;
    }
    onClose();
  }
  // La papelera pregunta lo mismo y hace lo mismo que la X. Vacío no pregunta, salvo que ya
  // haya un borrador guardado: quitarlo de Borradores no tiene vuelta atrás.
  function handleDiscardClick(): void {
    if (sending) return;
    if (puedeSalirSolo() || draftIdRef.current || hasContent()) setConfirmDiscard(true);
    else void handleDiscard();
  }
  async function handleDiscard(): Promise<void> {
    setConfirmDiscard(false);
    if (puedeSalirSolo()) {
      const despues = await cancelarParaDescartar();
      if (despues === null) return;
      if (despues === 'cerrar') {
        onClose();
        return;
      }
    }
    // Un autoguardado a medias puede dejar el borrador en Borradores después de
    // descartarlo: se espera a que acabe, y se quita el que haya dejado.
    while (guardadoEnCurso.current) await guardadoEnCurso.current;
    await discardOpenDraft();
    await removeLocalDraft();
    onClose();
  }

  // «Para», validado en línea. null = falta (ya avisó al usuario).
  function destinatarios(): EmailAddress[] | null {
    const recipients: EmailAddress[] = parseAddresses(to);
    if (recipients.length === 0) {
      // Validacion inline (icono + texto en el campo), no un toast. §5.3.
      setToError(t('compose.toRequired'));
      document.getElementById('compose-to')?.focus();
      return null;
    }
    return recipients;
  }

  // Reúne el payload de envío común a «Enviar» y «Programar» (validado).
  // null = falta destinatario o carpeta Borradores (ya avisó al usuario).
  function buildSendInput(): SendInput | null {
    const recipients = destinatarios();
    if (!recipients) return null;
    if (!draftMailboxId) {
      toast.notify({ tone: 'danger', title: t('compose.noDraftsFolder') });
      return null;
    }
    return {
      to: recipients,
      ...(cc ? { cc: parseAddresses(cc) } : {}),
      ...(bcc ? { bcc: parseAddresses(bcc) } : {}),
      // Enviar-como: solo si se eligió un alias (distinto de la primaria). El
      // servidor valida la propiedad; una dirección ajena se rechaza.
      ...(elegido && !elegido.cuenta && elegido.valor !== primaryFrom
        ? { from: elegido.valor }
        : {}),
      subject,
      htmlBody: composedHtml(),
      ...(files.length
        ? {
            attachments: files.map(({ name, type, contentBase64, contentId }) => ({
              name,
              type,
              contentBase64,
              // Con `contentId` la imagen se incrusta en el cuerpo en vez de
              // adjuntarse: es lo que hace que se vea DENTRO del texto.
              ...(contentId ? { contentId } : {}),
            })),
          }
        : {}),
      draftMailboxId,
    };
  }

  // Al enviar/programar un borrador reabierto, se descarta de Borradores (best-effort).
  async function discardOpenDraft(): Promise<void> {
    const id = draftIdRef.current;
    if (id) await deleteDraft(id).catch(() => undefined);
  }

  /**
   * Un envío cancelado vuelve entero a Borradores (`OutboundMessageID` en el núcleo), y
   * el redactor tenía además el suyo: quedaban dos copias de lo mismo, y la de este
   * redactor se quedaba atrás al seguir escribiendo. Ahora el redactor adopta la que
   * devolvió el núcleo como su borrador y quita el suyo.
   *
   * Pero antes guarda en ella lo que hay en pantalla, porque la devuelta no lo tiene todo:
   * es lo que se compuso para ENVIAR, que no lleva la CCO (`eml.Componer` solo escribe
   * `Bcc` en un borrador), y si se cambió una versión dudosa por otra corregida, lleva el
   * texto de antes. Adoptarla sin más dejaba en Borradores, hasta la siguiente tecla, un
   * mensaje sin la copia oculta o con el texto viejo, y la papelera o cerrar la pestaña lo
   * dejaban así. Solo si ese guardado llega al servidor se quita el suyo. Si no, el suyo
   * sigue siendo el borrador del redactor y se quedan los dos (en la duda no se borra);
   * sin borrador propio, el redactor se queda con la devuelta.
   */
  async function adoptarBorrador(id: string | undefined): Promise<void> {
    if (!id) return;
    while (guardadoEnCurso.current) await guardadoEnCurso.current;
    const anterior = draftIdRef.current;
    if (anterior === id) return;
    draftIdRef.current = id;
    if ((await doSave(true)) !== 'server') {
      if (anterior) draftIdRef.current = anterior;
      return;
    }
    if (anterior) await deleteDraft(anterior).catch(() => undefined);
  }

  // Lo de después de un envío que quedó pedido durante una fusión: como uno hecho, el
  // redactor se cierra y la copia del dispositivo se quita. Descartar el borrador
  // reabierto también escribe en la bóveda y es probable que falle (best-effort): si
  // falla, se queda en Borradores.
  async function alPedirloTrasLaFusion(): Promise<void> {
    olvidarIntento();
    await discardOpenDraft();
    await removeLocalDraft();
    onSaved?.();
    onClose();
  }

  /**
   * Lo preparado y sin confirmar se dice como es: puede que ya haya salido, y volver a
   * intentarlo no lo manda otra vez (es la misma operación). Antes era «No se pudo
   * enviar» en rojo, y reenviarlo con otra operación lo mandaba dos veces. Ámbar y no
   * rojo: no se sabe si falló. Desde aquí lo escrito no se puede tocar (`preparado`).
   */
  function avisarSinConfirmar(input: SendInput, reopen: ComposeDraft): void {
    setPreparado({ input, reopen });
    toast.notify({
      tone: 'warning',
      title: t('compose.sendUnconfirmed'),
      description: t(
        input.sendAt ? 'compose.scheduleUnconfirmedBody' : 'compose.sendUnconfirmedBody',
      ),
    });
  }

  /**
   * Cancela lo preparado (o dudoso) de este redactor (`cancelScheduled` con su
   * operación: el núcleo lo devuelve entero a Borradores, y ya no sale). `nada`: no había
   * nada que cancelar, porque el núcleo no conoce la operación (nunca llegó a prepararse)
   * y no puede salir. Si una fusión no lo deja, lo dice como la puerta. `salio`: ya
   * empezó a salir. Con cualquier otro fallo no se sabe si salió: quien llama lo dice.
   */
  async function cancelarPreparado(): Promise<'cancelado' | 'nada' | 'fusion' | 'salio' | 'fallo'> {
    const actual = intentoDeEnvio.current;
    if (!actual) return 'nada';
    let borrador: string | undefined;
    try {
      ({ draftId: borrador } = await cancelScheduled(actual.intent.operation));
    } catch (error) {
      if (envioNoPedido(error)) {
        olvidarIntento();
        return 'nada';
      }
      if (envioYaSalido(error)) return 'salio';
      if (!fusionEnCurso(error)) return 'fallo';
      toast.notify(avisoDeFusion(locale));
      return 'fusion';
    }
    olvidarIntento();
    await adoptarBorrador(borrador);
    return 'cancelado';
  }

  /**
   * ¿Hay algo de este redactor que pueda salir por su cuenta? Lo preparado sin confirmar,
   * o un intento dudoso: preparar falló sin decir si llegó a quedar en el diario, y si
   * quedó, `RunOutbound` lo envía. Descartar o cerrar sin cancelarlo dejaba salir un
   * correo que la persona había tirado o creía guardado como borrador.
   */
  const puedeSalirSolo = (): boolean => Boolean(preparado || intentoDeEnvio.current?.dudoso);

  /**
   * Descartar (la X o la papelera) con algo preparado sin confirmar, o dudoso: cerrar
   * sin más lo dejaba saliendo por su cuenta (`RunOutbound`), aunque la persona lo
   * quisiera tirar. Se cancela primero, como la app de Fyne (`descartarEnvioPrivado`). Dice qué
   * hacer después: `descartar` (se canceló, y se tira como siempre), `cerrar` (no se
   * pudo cancelar: se cierra sin tirar nada) o nada (el redactor sigue abierto).
   *
   * Si cancelar no puede (el núcleo no lo acepta, el relevo contesta un 5xx), antes el
   * redactor se quedaba abierto para siempre con «Reintentar» y la X, y solo recargar lo
   * liberaba. Ahora se cierra conservando el mensaje en Borradores y diciendo que el
   * envío no está confirmado. No se tira: no se sabe si salió, y si no llega a salir es la
   * única copia que se ve.
   *
   * Si ya empezó a salir, se tira como cualquier descarte (lo que pidió la persona): el
   * mensaje está en el núcleo, en «Programados» o en «Enviados», y no se pierde. Antes
   * se cerraba sin tirar nada, y la copia del dispositivo rellenaba el siguiente
   * «Redactar» con el correo que acababa de salir, como si no se hubiera enviado. El aviso
   * no dice que haya salido: `demasiado_tarde` también es un recibo dudoso o en curso.
   */
  async function cancelarParaDescartar(): Promise<'descartar' | 'cerrar' | null> {
    setSending(true);
    try {
      const r = await cancelarPreparado();
      if (r === 'cancelado') {
        toast.notify({ tone: 'success', title: t('scheduled.canceled') });
        return 'descartar';
      }
      if (r === 'nada') return 'descartar';
      if (r === 'fusion') return null;
      if (r === 'salio') {
        toast.notify({ tone: 'warning', title: t('compose.cancelTooLate') });
        return 'descartar';
      }
      const guardado = await doSave(true);
      if (guardado === 'fusion') {
        toast.notify(avisoDeFusion(locale));
        return null;
      }
      if (guardado === null) {
        toast.notify({ tone: 'danger', title: t('compose.draftFailed') });
        return null;
      }
      avisarQueNoSeCancelo(guardado);
      return 'cerrar';
    } finally {
      setSending(false);
    }
  }

  // Lo que se enseña al reabrir si se deshace el envío: el contenido de ahora con su
  // formato, remitente y adjuntos. No depende de recrearlo en el servidor.
  function instantanea(): ComposeDraft {
    return {
      ...(from ? { from } : {}),
      to,
      ...(cc ? { cc } : {}),
      ...(bcc ? { bcc } : {}),
      subject,
      body: composedTextForDraft(),
      htmlBody: composedHtml(),
      ...(files.length
        ? {
            attachments: files.map(({ name, type, contentBase64, contentId }) => ({
              name,
              type,
              contentBase64,
              ...(contentId ? { contentId } : {}),
            })),
          }
        : {}),
      // Deshacer y volver a enviar sigue siendo contestar a ese correo.
      ...(initial?.answers ? { answers: initial.answers } : {}),
    };
  }

  // Lo de después de un envío que salió (o quedó en la ventana de deshacer): se cierra,
  // se quita el borrador y la copia, y el aviso lleva «Deshacer» mientras quede ventana.
  async function alEnviarse(
    res: { id?: string | undefined; parcial?: EntregaParcial | undefined },
    reopen: ComposeDraft,
    segundos: number,
  ): Promise<void> {
    olvidarIntento();
    await discardOpenDraft();
    await removeLocalDraft();
    const undoId = res.id;
    if (initial?.answers) {
      onAnswered?.(initial.answers, undoId, undoId && segundos > 0 ? segundos : 0);
    }
    onSaved?.();
    onClose();
    if (res.parcial) {
      avisarEntregaParcial(res.parcial);
    } else if (undoId && segundos > 0) {
      toast.notify({
        tone: 'success',
        title: t('compose.sent'),
        description: t('compose.sendIn', { count: segundos }),
        duration: segundos * 1000,
        action: { label: t('compose.undo'), onClick: () => onUndoSend?.(undoId, reopen) },
      });
    } else {
      toast.notify({ tone: 'success', title: t('compose.sent') });
    }
    // Después del envío y no antes: si no sale, la conversación se queda donde estaba.
    // Archivar trae su propio «Deshacer» (el del triaje).
    if (archivarTrasEnviar.current && initial?.answers) onEnviarYArchivar?.(initial.answers);
  }

  /**
   * Salió, pero no a todas las direcciones: unas lo aceptaron y otras no. Antes se decía
   * «Correo enviado» y nadie sabía que a parte de ellas no había llegado. Se dice en ámbar,
   * no en rojo (algo salió), con qué direcciones rechazó el servidor de destino y de cuáles
   * no consta la entrega. Si ninguna consta como aceptada, no se dice «enviado».
   */
  function avisarEntregaParcial(parcial: EntregaParcial): void {
    const lista = (direcciones: string[]): string => direcciones.join(', ');
    const porque = [
      parcial.rechazados.length > 0
        ? t('compose.sentPartialRejected', { list: lista(parcial.rechazados) })
        : '',
      parcial.sinConfirmar.length > 0
        ? t('compose.sentPartialUnconfirmed', { list: lista(parcial.sinConfirmar) })
        : '',
    ].filter(Boolean);
    toast.notify({
      tone: 'warning',
      title: t(parcial.algunaSalio ? 'compose.sentPartial' : 'compose.sendUnconfirmed'),
      ...(porque.length > 0 ? { description: porque.join(' ') } : {}),
    });
  }

  async function alProgramarse(when: Date): Promise<void> {
    olvidarIntento();
    await discardOpenDraft();
    await removeLocalDraft();
    toast.notify({
      tone: 'success',
      title: t('compose.scheduled'),
      description: fullDate(locale, when.toISOString()),
    });
    onSaved?.();
    onClose();
  }

  /**
   * Pide `envio` (enviar o programar, por su `sendAt`) con su operación, y dice lo que
   * pasó. Lo usan el primer intento y los reintentos de lo preparado, que vuelven a
   * pedir exactamente lo mismo: lo preparado ya no cambia.
   */
  async function pedirEnvio(envio: SendInput, reopen: ComposeDraft): Promise<void> {
    setSending(true);
    try {
      // Un autoguardado a medias volvería a dejar en Borradores lo que se está enviando.
      while (guardadoEnCurso.current) await guardadoEnCurso.current;
      if (!(await soltarLoDudoso(envio))) return;
      const { intent, reintento } = intentoPara(envio);
      try {
        const res = await sendEmail(envio, intent);
        if (envio.sendAt) await alProgramarse(new Date(envio.sendAt));
        // En un reintento, de la ventana de deshacer queda lo que quede hasta la hora de
        // salida que se fijó la primera vez, no la entera otra vez.
        else await alEnviarse(res, reopen, reintento ? segundosHasta(res.releaseAt) : undoSeconds);
      } catch (error) {
        // Con la bóveda, un fallo sin código del API viene de preparar (los de
        // confirmar llegan todos como `MailHttpError`): no se sabe si quedó en el
        // diario. Una fusión no deja ni empezar a preparar, así que no es dudoso.
        const actual = intentoDeEnvio.current;
        if (enBoveda && actual?.intent === intent && !(error instanceof MailHttpError))
          actual.dudoso = !fusionEnCurso(error);
        await alFallarEnvio(error, envio, reopen);
      }
    } finally {
      setSending(false);
    }
  }

  /**
   * Antes de pedir `envio` con otra operación, lo de antes que quedó dudoso: preparar
   * falló sin decir si llegó a escribirse entero en el diario, y si se escribió,
   * `RunOutbound` lo envía por su cuenta. Corregir el texto y enviar salía dos veces:
   * la versión vieja y la corregida. Se cancela primero, y solo si se puede (o si nunca
   * llegó a prepararse) se sigue. Si ya no se puede, se dice, y la corregida no se envía
   * sola: enviarla otra vez es decidir que salgan las dos. Dice si se puede seguir.
   */
  async function soltarLoDudoso(envio: SendInput): Promise<boolean> {
    const actual = intentoDeEnvio.current;
    if (!enBoveda || !actual?.dudoso || mismoEnvio(actual.envio, envio)) return true;
    let borrador: string | undefined;
    try {
      ({ draftId: borrador } = await cancelScheduled(actual.intent.operation));
    } catch (error) {
      // Nunca llegó a prepararse: no hay nada que pueda salir.
      if (envioNoPedido(error)) return true;
      if (fusionEnCurso(error)) {
        toast.notify(avisoDeFusion(locale));
        return false;
      }
      if (error instanceof TypeError) {
        await persistLocalDraft().catch(() => undefined);
        toast.notify({ tone: 'info', title: t('compose.sendOffline') });
        return false;
      }
      // Ya salió, o no se sabe: se suelta, y lo que se envíe desde aquí es otro correo.
      olvidarIntento();
      const salio = envioYaSalido(error);
      toast.notify({
        tone: 'warning',
        title: t(salio ? 'compose.previousSent' : 'compose.sendUnconfirmed'),
        description: t(salio ? 'compose.previousSentBody' : 'compose.previousUnconfirmedBody'),
      });
      return false;
    }
    // Cancelado: el núcleo lo devolvió a Borradores, y es el borrador de este redactor.
    olvidarIntento();
    await adoptarBorrador(borrador);
    return true;
  }

  async function alFallarEnvio(error: unknown, envio: SendInput, reopen: ComposeDraft) {
    const programar = Boolean(envio.sendAt);
    const codigo = error instanceof MailHttpError ? error.code : undefined;
    if (codigo === SEND_UNCONFIRMED) {
      avisarSinConfirmar(envio, reopen);
      return;
    }
    if (codigo === SEND_AFTER_MERGE) {
      // Se preparó y la fusión solo no dejó confirmarlo: ya está pedido y saldrá (o
      // quedará programado) cuando acabe. Se cierra como un envío, sin «Deshacer»
      // (cancelarlo también escribe en la bóveda) y sin copia en el dispositivo: un
      // borrador de lo que va a salir invita a mandarlo dos veces.
      await alPedirloTrasLaFusion();
      toast.notify(
        envio.sendAt
          ? {
              tone: 'info',
              title: t('compose.scheduleAfterMerge'),
              description: fullDate(locale, envio.sendAt),
            }
          : { tone: 'info', title: t('compose.sendAfterMerge') },
      );
      return;
    }
    if (codigo === SEND_CANCELED) {
      // Se canceló mientras tanto (desde «Programados» o desde otro dispositivo): no
      // salió ni saldrá, y el núcleo lo devolvió entero a Borradores. Decir «Enviado»
      // era falso. Lo escrito sigue aquí y se puede volver a enviar: otra operación. La
      // copia que volvió a Borradores pasa a ser el borrador de este redactor.
      olvidarIntento();
      await adoptarBorrador(error instanceof EnvioCancelado ? error.draftId : undefined);
      toast.notify({ tone: 'info', title: t('scheduled.canceled') });
      return;
    }
    if (codigo === SEND_REJECTED) {
      // Un servidor lo rechazó tal cual (el «De» que ya no vale, un mensaje demasiado
      // grande, todos los destinos): repetirlo no lo arregla, y el núcleo lo seguiría
      // intentando. Se cancela, y solo entonces se dice que no salió y se deja
      // corregir, con otra operación. Si no se puede cancelar, no se sabe si salió: se
      // dice como lo que no se pudo confirmar.
      const r = await cancelarPreparado();
      if (r === 'fusion') setPreparado({ input: envio, reopen });
      else if (r === 'fallo' || r === 'salio') avisarSinConfirmar(envio, reopen);
      else
        toast.notify({
          tone: 'danger',
          title: t(programar ? 'compose.scheduleFailed' : 'compose.sendFailed'),
          ...(motivoDeEnvio(error) ? { description: t(motivoDeEnvio(error)!) } : {}),
        });
      return;
    }
    if (error instanceof TypeError) {
      await persistLocalDraft().catch(() => undefined);
      toast.notify({ tone: 'info', title: t('compose.sendOffline') });
      return;
    }
    if (fusionEnCurso(error)) {
      // La fusión no dejó ni prepararlo (faltaban las carpetas del envío, que se crean
      // en la bóveda): no está pedido. El redactor sigue abierto con todo lo escrito,
      // y se guarda también en este dispositivo por si se cierra antes de reintentarlo.
      await persistLocalDraft().catch(() => undefined);
      toast.notify(avisoDeFusion(locale));
      return;
    }
    // El porqué, cuando el servicio lo da. «No se ha podido enviar» a secas deja a
    // quien escribe sin nada que hacer, y los dos rechazos que más salen —no puedes
    // enviar como esa dirección, y el mensaje es inválido— los arregla quien está
    // delante en diez segundos. Lo escrito sigue editable: si se corrige, el siguiente
    // intento es otra operación (`intentoPara`).
    toast.notify({
      tone: 'danger',
      title: t(programar ? 'compose.scheduleFailed' : 'compose.sendFailed'),
      ...(motivoDeEnvio(error) ? { description: t(motivoDeEnvio(error)!) } : {}),
    });
  }

  /**
   * ¿Se sigue, sabiendo a quién va? Lo último que se pregunta, con asunto y adjuntos ya
   * resueltos: es cuando un «gmial.com» o un destinatario de más todavía tiene arreglo.
   * Por una cuenta externa no: su organización es otra.
   */
  async function pasaPorFuera(): Promise<boolean> {
    if (!aceptaFuera || cuentaDe) return true;
    return aceptaFuera([to, cc, bcc].flatMap((v) => parseAddresses(v).map((a) => a.email)));
  }

  const muchasALaVista = distintas(to, cc).length > TOPE_A_LA_VISTA;
  /** Todas a CCO y la propia en Para. No envía: primero se ve el cambio. */
  function moverACco(): void {
    const r = pasarACco(to, cc, bcc, elegido?.direccion ?? primaryFrom);
    // Con el separador detrás, la última entra como ficha y no como texto a medio escribir.
    const campo = (v: string): string => (v ? `${v}, ` : '');
    setTo(campo(r.para));
    setCc(campo(r.cc));
    setBcc(campo(r.cco));
    setShowCcBcc(true);
    setMuchas(null);
  }

  async function handleSend(
    sinAdjuntosConfirmado = false,
    sinAsuntoConfirmado = false,
    muchasConfirmado = false,
  ): Promise<void> {
    // Con algo preparado sin confirmar, enviar solo vuelve a confirmar ESO.
    if (preparado) {
      await pedirEnvio(preparado.input, preparado.reopen);
      return;
    }
    if (!navigator.onLine) {
      await persistLocalDraft().catch(() => undefined);
      toast.notify({ tone: 'info', title: t('compose.sendOffline') });
      return;
    }
    // Por una cuenta externa no hace falta la carpeta Borradores de Sytue: basta «Para».
    const input = cuentaDe ? undefined : buildSendInput();
    if (input === null || (cuentaDe && !destinatarios())) return;
    if (!sinAsuntoConfirmado && !subject.trim()) {
      setSinAsunto(true);
      return;
    }
    if (
      !sinAdjuntosConfirmado &&
      attachments.length + files.length === 0 &&
      mencionaAdjunto(htmlToText(sinCitas(bodyHtml)))
    ) {
      setSinAdjuntos(true);
      return;
    }
    if (!muchasConfirmado && muchasALaVista) {
      setMuchas('enviar');
      return;
    }
    if (!(await pasaPorFuera())) return;
    if (cuentaDe) {
      await handleSendExternal(cuentaDe);
      return;
    }
    if (!input) return;
    // Ventana de deshacer: el correo queda RETENIDO en la cola undoSeconds s; el
    // toast «Deshacer» lo saca antes del despacho real. Persistido en la cola (no
    // en el navegador): un cierre/caída dentro de la ventana NO pierde el correo.
    await pedirEnvio(undoSeconds > 0 ? { ...input, undoSeconds } : input, instantanea());
  }

  // Desde una cuenta externa: una sola vez por su proveedor, sin ventana de deshacer
  // (no hay cola que retenga nada). Lo que pudo salir sin decirlo no se repite: el
  // redactor se queda abierto y el aviso pide mirar en Enviados.
  async function handleSendExternal(cuenta: ExternalMailAccount): Promise<void> {
    setSending(true);
    try {
      while (guardadoEnCurso.current) await guardadoEnCurso.current;
      const r = await enviarPorCuenta(externalApi, cuenta, {
        to: parseAddresses(to),
        cc: parseAddresses(cc),
        bcc: parseAddresses(bcc),
        subject,
        text: composedTextForDraft(),
        html: composedHtml(),
        files,
      });
      if (r.tipo === 'enviado') {
        await discardOpenDraft();
        await removeLocalDraft();
        onSaved?.();
        onClose();
        toast.notify(
          r.copiaGuardada
            ? { tone: 'success', title: t('externalMail.sent') }
            : { tone: 'warning', title: t('externalMail.sentNoCopy') },
        );
      } else if (r.clave === 'externalMail.sendUnknown') {
        toast.notify({ tone: 'warning', title: t(r.clave) });
      } else {
        toast.notify({ tone: 'danger', title: t('compose.sendFailed'), description: t(r.clave) });
      }
    } finally {
      setSending(false);
    }
  }

  // Programar: retiene el correo hasta la hora elegida (futura). El worker lo
  // libera al llegar la hora; hasta entonces se puede editar/cancelar en «Programados».
  async function handleSchedule(muchasConfirmado = false): Promise<void> {
    // Como enviar: con algo preparado sin confirmar, solo se vuelve a confirmar ESO.
    if (preparado) {
      await pedirEnvio(preparado.input, preparado.reopen);
      return;
    }
    if (!navigator.onLine) {
      await persistLocalDraft().catch(() => undefined);
      toast.notify({ tone: 'info', title: t('compose.sendOffline') });
      return;
    }
    const when = new Date(scheduleAt);
    if (!scheduleAt || Number.isNaN(when.getTime()) || when.getTime() <= Date.now()) {
      toast.notify({ tone: 'danger', title: t('compose.scheduleFuture') });
      return;
    }
    const input = buildSendInput();
    if (!input) return;
    if (!muchasConfirmado && muchasALaVista) {
      setMuchas('programar');
      return;
    }
    if (!(await pasaPorFuera())) return;
    await pedirEnvio({ ...input, sendAt: when.toISOString() }, instantanea());
  }

  // Adjuntar desde Drive (intent attach-drive-to-mail): el selector lista los
  // ficheros del usuario (BFF /api/drive-files, gateado por Drive) y al elegir uno
  // se añade como REFERENCIA (enlace público), no como copia de bytes. El enlace
  // viaja en el cuerpo del correo (driveLinksHtml) al enviar.
  function handleDrivePick(name: string, url: string): void {
    setAttachments((prev) => (prev.some((a) => a.url === url) ? prev : [...prev, { name, url }]));
    setDrivePickerOpen(false);
    toast.notify({ tone: 'success', title: t('compose.driveAttachmentAdded') });
  }

  async function abrirDrive(): Promise<void> {
    setDrivePickerBoveda(driveBoveda ? await driveBoveda.enBoveda() : false);
    setDrivePickerOpen(true);
  }

  // Con el Drive en la bóveda: el fichero se baja cifrado, se descifra aquí y entra
  // como un adjunto más, igual que uno del equipo. El selector espera mientras tanto.
  async function adjuntarDeBoveda(item: PickerItem): Promise<void> {
    if (!driveBoveda || !item.id) return;
    if (item.size !== undefined && item.size > MAX_ATTACHMENT_BYTES) {
      toast.notify({
        tone: 'danger',
        title: t('compose.imageTooLarge', { max: MAX_ATTACHMENT_MB }),
      });
      return;
    }
    try {
      const [drive, cifrado] = await Promise.all([
        driveBoveda.usar(),
        import('../client/driveCifrado.js'),
      ]);
      const fichero = await cifrado.bajarDeDrive(drive, item.id, MAX_ATTACHMENT_BYTES);
      if (!(await handleFilesChosen([fichero]))) return;
      setDrivePickerOpen(false);
      toast.notify({ tone: 'success', title: t('compose.driveAttachmentAdded') });
    } catch (error) {
      const clave = claveDelMotivo(await motivoDe(error));
      toast.notify(
        avisoDeFallo(error, locale, {
          tone: 'danger',
          title: t('compose.attachFailed'),
          ...(clave ? { description: t(clave) } : {}),
        }),
      );
    }
  }

  return (
    <>
      {open && minimizado ? (
        <BarraMinimizada t={t} asunto={subject.trim()} onAbrir={() => minimizar(false)} />
      ) : null}
      <Modal
        open={open && !minimizado}
        onClose={() => void handleClose()}
        onCloseButtonClick={handleCloseButtonClick}
        title={initialDraftId ? t('compose.editDraftTitle') : composeTitle(t, initial?.subject)}
        size="lg"
        // En el teléfono, grande: se abre para escribir, y con el alto de su contenido
        // dejaba media pantalla de bandeja encima y cuatro líneas para el mensaje.
        tallOnPhone
        footer={
          /* `flex-wrap`: sin él este pie NO cabe en un teléfono de 320px y, lo que es
             peor, no se puede alcanzar. El diálogo mide ahí 288px y su cuerpo tiene
             `px-6`, así que quedan 240px para una fila cuyo ancho mínimo son ~312:
             tres botones de icono (32px cada uno), «Guardar borrador» y «Enviar».
             Como el panel del Modal es `overflow-hidden`, el sobrante no daba scroll
             lateral: se RECORTABA, y «Enviar» quedaba fuera de la pantalla — no se
             podía enviar el correo desde el móvil. Al plegarse, las acciones bajan a
             una segunda fila y siguen ahí todas. En escritorio no cambia nada: caben
             en una fila y `flex-wrap` no pliega lo que ya cabe. */
          <div class="flex w-full flex-wrap items-center justify-between gap-3">
            <input
              ref={fileInput}
              type="file"
              multiple
              class="hidden"
              onChange={(e) => void handleFilesChosen(e.currentTarget.files)}
            />
            {/* HERRAMIENTAS A LA IZQUIERDA, SALIDAS A LA DERECHA.
                Antes el pie mezclaba las dos cosas: adjuntar a la izquierda, y a
                la derecha descartar y programar (iconos) pegados a «Guardar
                borrador» y «Enviar» (texto). Cuatro controles seguidos de dos
                especies distintas, y el ojo tenía que leerlos uno a uno para
                encontrar el que manda el correo. Ahora los iconos son lo que se
                le HACE al mensaje y el texto es cómo se SALE del diálogo, que son
                las dos preguntas distintas que se hacen aquí.
                `gap-1` dentro del grupo y `gap-3` entre grupos: la separación es
                lo que dice que son dos cosas, sin necesidad de una raya. */}
            <div class="flex flex-wrap items-center gap-1">
              {/* «Aa»: pliega o despliega la barra de formato, desplegada de serie y
                  recordada por navegador. */}
              <Button
                variant="ghost"
                iconOnly
                aria-pressed={formatoVisible}
                aria-label={t('compose.formatting')}
                title={t('compose.formatting')}
                disabled={sending || saving || Boolean(preparado)}
                leadingIcon={<Icon name="text" />}
                onClick={() => setFormatoVisible((v) => !v)}
              />
              {/* Las dos vías de adjuntar caben en un menú: dos botones de texto
                  seguidos («Adjuntar» / «Adjuntar de Drive») repetían la palabra y
                  en alemán empujaban «Enviar» fuera del pie. */}
              <Dropdown
                cierraAlElegir
                label={t('compose.attach')}
                align="start"
                // Hacia arriba: el disparador vive en el PIE del modal y el menú
                // solo esquiva el viewport, que sí tiene hueco debajo — abriendo
                // hacia abajo se salía por el borde inferior del diálogo.
                side="top"
                trigger={({ onClick, ...aria }) => (
                  <Button
                    {...aria}
                    onClick={onClick}
                    variant="ghost"
                    iconOnly
                    aria-label={t('compose.attach')}
                    title={t('compose.attach')}
                    disabled={sending || saving || Boolean(preparado)}
                    leadingIcon={<Icon name="plus" />}
                  />
                )}
              >
                <MenuItem
                  icon={<Icon name="plus" size={16} />}
                  onClick={() => fileInput.current?.click()}
                >
                  {t('compose.attachFromDevice')}
                </MenuItem>
                <MenuItem icon={<Icon name="grid" size={16} />} onClick={() => void abrirDrive()}>
                  {t('compose.attachFromDrive')}
                </MenuItem>
              </Dropdown>
              {/* Plantillas de respuesta: un menú y no una lista fija, como «Adjuntar».
                  Sin ninguna, el menú dice dónde se crean en vez de esconder el botón:
                  quien no sabe que existen no las va a buscar en Ajustes. */}
              <Dropdown
                cierraAlElegir
                label={t('compose.templates')}
                align="start"
                side="top"
                trigger={({ onClick, ...aria }) => (
                  <Button
                    {...aria}
                    onClick={onClick}
                    variant="ghost"
                    iconOnly
                    aria-label={t('compose.templates')}
                    title={t('compose.templates')}
                    disabled={sending || saving || Boolean(preparado)}
                    leadingIcon={<Icon name="copies" />}
                  />
                )}
              >
                {templates.length === 0 ? (
                  <MenuItem disabled>{t('compose.templatesEmpty')}</MenuItem>
                ) : (
                  templates.map((p) => (
                    <MenuItem
                      key={p.id}
                      onClick={() => {
                        // Texto plano: una plantilla nunca mete marcado en el cuerpo.
                        editorControl.current?.insertarTexto(p.body);
                      }}
                    >
                      {p.name}
                    </MenuItem>
                  ))
                )}
              </Dropdown>
              {/* Las firmas de más. Sin ninguna no sale: la de siempre ya va puesta. */}
              {firmas.length > 0 ? (
                <Dropdown
                  cierraAlElegir
                  label={t('signature.title')}
                  align="start"
                  side="top"
                  trigger={(aria) => (
                    <Button
                      {...aria}
                      variant="ghost"
                      iconOnly
                      aria-label={t('signature.title')}
                      title={t('signature.title')}
                      disabled={sending || saving || Boolean(preparado)}
                      leadingIcon={<Icon name="pen" />}
                    />
                  )}
                >
                  {signature.trim() ? (
                    <MenuItem onClick={() => ponerFirma(signature, true)}>
                      {t('compose.signatureDefault')}
                    </MenuItem>
                  ) : null}
                  {firmas.map((f) => (
                    <MenuItem key={f.id} onClick={() => ponerFirma(f.texto, true)}>
                      <span class="block max-w-72 truncate">{f.nombre}</span>
                    </MenuItem>
                  ))}
                  <MenuItem onClick={() => ponerFirma('', true)}>
                    {t('compose.signatureNone')}
                  </MenuItem>
                </Dropdown>
              ) : null}
              {/* Programar es de la cola de Sytue: desde una cuenta externa no se ofrece. */}
              {cuentaDe ? null : (
                <Button
                  variant="ghost"
                  iconOnly
                  aria-label={t('compose.schedule')}
                  title={t('compose.schedule')}
                  aria-expanded={showSchedule}
                  // `bg-selected`, no `bg-bg-subtle`: en tema oscuro `bg-subtle` es
                  // MÁS OSCURO que la superficie elevada del diálogo, así que el
                  // botón «activo» se veía como un agujero. `selected` es el token
                  // que conmuta con el tema y el mismo que enciende los botones de
                  // la barra de formato (aria-pressed:bg-selected).
                  class={showSchedule ? 'bg-selected text-text' : undefined}
                  disabled={sending || saving || Boolean(preparado)}
                  leadingIcon={<Glyph name="clock" size={16} />}
                  onClick={() => {
                    setShowSchedule((v) => !v);
                    setAtajosProgramar(opcionesDePosponer(new Date()));
                    if (!scheduleAt) setScheduleAt(toLocalInput(new Date(Date.now() + 3_600_000)));
                  }}
                />
              )}
              {/* Descartar: la misma pregunta y el mismo camino que la X. */}
              <Button
                variant="ghost"
                iconOnly
                aria-label={t('compose.discard')}
                title={t('compose.discard')}
                disabled={sending || saving}
                leadingIcon={<Glyph name="trash" size={16} />}
                onClick={handleDiscardClick}
              />
            </div>
            {/* Las dos salidas del diálogo. `flex-1` para quedarse con el hueco que
                dejan las herramientas, y `flex-wrap` por si a 320px no caben en
                una línea. En el teléfono piden 16rem: partiendo de cero cabían en los
                94px que dejan las herramientas a 390, se plegaban por dentro y «Enviar»
                quedaba pequeño bajo el icono de guardar en vez de llenar su fila. */}
            <div class="flex flex-1 flex-wrap items-center justify-end gap-2 max-md:basis-64">
              {/* Sin `aria-live`: cada pocos segundos, taparía lo que se está escribiendo. */}
              {autoguardando || guardadoA ? (
                <span
                  class={cx(
                    'sytue-meta whitespace-nowrap tabular-nums',
                    !guardadoA && 'max-md:hidden',
                  )}
                  data-autoguardado
                >
                  {autoguardando ? (
                    <span class={guardadoA ? 'max-md:hidden' : undefined}>
                      {t('compose.saving')}
                    </span>
                  ) : null}
                  {guardadoA ? (
                    <span class={autoguardando ? 'md:hidden' : undefined}>
                      {t('compose.autosaved', { time: formatTime(locale, guardadoA) })}
                    </span>
                  ) : null}
                </span>
              ) : null}
              <Button
                variant="ghost"
                iconOnly
                loading={saving}
                disabled={sending}
                aria-label={t('compose.saveDraft')}
                title={t('compose.saveDraft')}
                leadingIcon={<Icon name="save" size={16} />}
                onClick={() => void handleSaveClick()}
              />
              {/* El atajo va en el `title` porque un botón que solo se puede pulsar
                  con el ratón obliga a soltar el teclado justo al terminar de
                  escribir. ⌘/Ctrl+Intro es el de Gmail, Outlook y Mail. */}
              {/* En el teléfono, «Enviar» se queda con el resto de la fila: es la
                  acción del diálogo, y el pie del Modal pone las suyas a todo el ancho. */}
              {/* «Enviar y archivar» al contestar: lo que se hace después de responder
                  casi siempre, en un clic. Secundario, para no competir con «Enviar». */}
              {initial?.answers && onEnviarYArchivar && !cuentaDe && !preparado ? (
                <Button
                  variant="secondary"
                  class="max-md:flex-1"
                  disabled={saving || sending || preparando.length > 0}
                  onClick={() => {
                    archivarTrasEnviar.current = true;
                    void handleSend();
                  }}
                >
                  {t('compose.sendAndArchive')}
                </Button>
              ) : null}
              <Button
                variant="primary"
                class="max-md:flex-1"
                loading={sending}
                disabled={saving || preparando.length > 0}
                title={`${t(preparado ? 'common.retry' : 'compose.send')} (${ATAJO_ENVIAR})`}
                onClick={() => {
                  // Con algo preparado es reintentar lo que ya se pidió, archivar incluido.
                  if (!preparado) archivarTrasEnviar.current = false;
                  void handleSend();
                }}
              >
                {/* Con algo preparado sin confirmar, «Enviar» solo vuelve a confirmar lo
                    que ya se pidió (o lo que se programó): se llama por lo que hace. */}
                {t(preparado ? 'common.retry' : 'compose.send')}
              </Button>
            </div>
          </div>
        }
        headerActions={
          onMinimizar ? (
            <Button
              variant="ghost"
              size="sm"
              iconOnly
              aria-label={t('compose.minimize')}
              title={t('compose.minimize')}
              disabled={sending || Boolean(preparado)}
              leadingIcon={<Icon name="minus" size={18} />}
              onClick={() => minimizar(true)}
            />
          ) : undefined
        }
      >
        {/* SIN `gap`. Las filas de la cabecera se separan con SU PELO y con nada
            más: los 16px de separación que había entre ellas dejaban cuatro rayas
            sueltas flotando en el vacío, cada una con su campo, y eso no se lee
            como una cabecera de correo sino como cuatro apartados de un
            formulario. Pegadas, los pelos forman una sola rejilla —De, Para, CC,
            CCO, Asunto, barra de formato— y el ritmo vertical lo marca la altura
            de la fila (36px), que es constante, en vez de la suma de una altura
            más un hueco.

            Y por eso mismo la barra de formato entra aquí sin hueco: su borde
            inferior es el pelo siguiente de la misma serie, y el cuerpo del
            mensaje empieza justo debajo. */}
        {/* Lo preparado sin confirmar se dice también aquí, y no solo en el aviso, que
            se va: lo escrito ya no se puede tocar y «Reintentar» confirma lo pedido. */}
        {preparado ? (
          <p class="text-warning-text px-1 pb-3 text-sm" role="status" data-compose-preparado>
            {t('compose.sendUnconfirmed')}.{' '}
            {t(
              preparado.input.sendAt
                ? 'compose.scheduleUnconfirmedBody'
                : 'compose.sendUnconfirmedBody',
            )}
          </p>
        ) : null}
        {/* Inerte mientras se envía y mientras haya algo preparado sin confirmar: lo que
            se escribiera ahí no iría en el envío (lo preparado ya no cambia), y al
            confirmarlo se perdía sin que nadie lo dijera. */}
        <div
          class={cx(
            'relative flex flex-col max-md:shrink-0 max-md:grow',
            (sending || preparado) && 'opacity-60',
          )}
          inert={sending || Boolean(preparado)}
          data-compose-campos
        >
          {soltando ? (
            <div class="border-primary bg-surface/90 text-primary-text rounded-control pointer-events-none absolute inset-0 z-10 flex items-center justify-center gap-2 border-2 border-dashed text-sm font-medium">
              <Icon name="clip" size={18} />
              {t('compose.dropHint')}
            </div>
          ) : null}
          {opcionesDe.length > 1 ? (
            /* «De» ES UNA FILA MÁS, no un apartado. Era el único campo con
               etiqueta en negrita encima y caja debajo, y encima estaba EL
               PRIMERO: lo primero que se veía al abrir el compositor era un
               formulario, y las cuatro filas de debajo parecían de otra ventana.
               La caja SÍ se queda —a diferencia de los campos de texto, que van
               desnudos—: un desplegable tiene que decir dónde empieza y dónde
               acaba antes de que nadie lo apunte, que es el mismo argumento por
               el que los campos de la barra de edición llevan borde y los botones
               no (cromoDeEditor.ts). Acotado a 16rem porque una dirección de
               correo no mide el ancho del diálogo. */
            <FilaDeCabecera label={t('compose.from')} htmlFor="compose-from">
              {/* Talla `md` (36px), la misma que el `Input` de las demás filas: una
                  fila más baja que las otras rompe el ritmo justo en la primera. */}
              <div class="max-w-64">
                <Select
                  id="compose-from"
                  value={elegido?.valor ?? ''}
                  onChange={(e) => {
                    const valor = e.currentTarget.value;
                    setFrom(valor);
                    if (firmas.length > 0) ponerFirma(firmaPara(firmas, valor, signature), false);
                  }}
                >
                  {opcionesDe.map((o) => (
                    <option key={o.valor} value={o.valor}>
                      {o.direccion}
                    </option>
                  ))}
                </Select>
              </div>
            </FilaDeCabecera>
          ) : null}
          <FilaDeCabecera
            label={t('compose.to')}
            htmlFor="compose-to"
            error={toError}
            extra={
              <>
                <IconButton
                  size="sm"
                  label={t('compose.addressBook')}
                  disabled={sending || saving}
                  onClick={() => setLibretaPara('to')}
                >
                  <Icon name="users" size={16} />
                </IconButton>
                {!showCcBcc ? (
                  <button
                    type="button"
                    class="text-text-muted hover:text-text sytue-focus-ring shrink-0 rounded-sm px-1.5 py-1 text-xs pointer-coarse:min-h-[max(44px,2.75rem)]"
                    onClick={() => setShowCcBcc(true)}
                  >
                    {t('compose.ccBcc')}
                  </button>
                ) : null}
              </>
            }
          >
            {/* `required` en vez del asterisco rojo que había en el rótulo. Ese
                asterisco iba `aria-hidden`, así que no anunciaba NADA a un lector
                de pantalla: era decoración de formulario en una ventana que no lo
                es. El atributo sí se anuncia («obligatorio»), y a la vista se
                queda una cabecera sin marcas de asterisco. */}
            <AddressField
              id="compose-to"
              desnudo
              etiquetaQuitar={(nombre) => t('compose.removeRecipient', { name: nombre })}
              avisoNoValida={t('compose.invalidAddress')}
              avisoRepetida={t('compose.duplicateAddress')}
              otras={[...fichasDe(cc), ...fichasDe(bcc)]}
              required
              value={to}
              invalid={Boolean(toError)}
              {...(toError ? { describedBy: 'compose-to-error' } : {})}
              placeholder={t('compose.toPlaceholder')}
              onChange={(v) => {
                setTo(v);
                if (toError) setToError('');
              }}
            />
          </FilaDeCabecera>
          {showCcBcc ? (
            <>
              <FilaDeCabecera
                label={t('compose.cc')}
                htmlFor="compose-cc"
                extra={
                  <IconButton
                    size="sm"
                    label={t('compose.addressBook')}
                    disabled={sending || saving}
                    onClick={() => setLibretaPara('cc')}
                  >
                    <Icon name="users" size={16} />
                  </IconButton>
                }
              >
                <AddressField
                  id="compose-cc"
                  desnudo
                  etiquetaQuitar={(nombre) => t('compose.removeRecipient', { name: nombre })}
                  avisoNoValida={t('compose.invalidAddress')}
                  avisoRepetida={t('compose.duplicateAddress')}
                  otras={[...fichasDe(to), ...fichasDe(bcc)]}
                  value={cc}
                  placeholder={t('compose.ccPlaceholder')}
                  onChange={setCc}
                />
              </FilaDeCabecera>
              <FilaDeCabecera
                label={t('compose.bcc')}
                htmlFor="compose-bcc"
                extra={
                  <IconButton
                    size="sm"
                    label={t('compose.addressBook')}
                    disabled={sending || saving}
                    onClick={() => setLibretaPara('bcc')}
                  >
                    <Icon name="users" size={16} />
                  </IconButton>
                }
              >
                <AddressField
                  id="compose-bcc"
                  desnudo
                  etiquetaQuitar={(nombre) => t('compose.removeRecipient', { name: nombre })}
                  avisoNoValida={t('compose.invalidAddress')}
                  avisoRepetida={t('compose.duplicateAddress')}
                  otras={[...fichasDe(to), ...fichasDe(cc)]}
                  value={bcc}
                  placeholder={t('compose.bccPlaceholder')}
                  onChange={setBcc}
                />
              </FilaDeCabecera>
            </>
          ) : null}
          <FilaDeCabecera label={t('common.subject')} htmlFor="compose-subject">
            <Input
              id="compose-subject"
              type="text"
              value={subject}
              class="!border-0 !bg-transparent !px-0 !shadow-none focus:!shadow-none focus-visible:!shadow-none"
              placeholder={t('compose.subjectPlaceholder')}
              onInput={(e) => setSubject(e.currentTarget.value)}
            />
          </FilaDeCabecera>
          {/* SIN RÓTULO VISIBLE. «Mensaje» encima del editor ocupaba una línea para
              decir lo que ya dice el cursor parpadeando en el único sitio grande y
              vacío del diálogo. El nombre accesible no se pierde: el editor lo
              lleva en su `ariaLabel`, que es lo que anuncia un lector de pantalla
              al entrar en el `contenteditable`. */}
          <div class="min-h-0 flex-1 max-md:flex max-md:flex-col">
            <RichTextEditor
              key={editorKey}
              locale={locale}
              id="compose-body"
              ariaLabel={t('compose.bodyLabel')}
              placeholder={t('compose.bodyPlaceholder')}
              initialHtml={bodyHtml}
              onChange={setBodyHtml}
              onInsertarImagen={insertarImagenLocal}
              mostrarBarra={formatoVisible}
              controlRef={editorControl}
            />
          </div>
          {attachments.length + files.length + preparando.length > 0 ? (
            /* SIN LÍNEA NI SANGRÍA DE APARTADO: los adjuntos no son otra sección
               del formulario, son parte del mensaje que se está escribiendo, y
               separarlos con un borde y cuatro de margen los convertía en un
               bloque al que había que bajar. Ahora cuelgan del cuerpo. */
            <div class="flex flex-col gap-2 px-1 pt-3">
              {/* Texto normal y no `sytue-overline`. La versaluta con tracking es
                  el rótulo de un APARTADO, y el comentario de aquí arriba dice
                  justo lo contrario: los adjuntos cuelgan del mensaje. Anunciarlos
                  en mayúsculas los volvía a convertir en la sección que se decidió
                  que no eran. */}
              <p class="text-text-subtle text-xs">
                {t('compose.attachmentCount', {
                  count: attachments.length + files.length + preparando.length,
                })}
                {/* Los enlaces de Drive no pesan en el mensaje. */}
                {files.length > 1
                  ? ` · ${t('compose.attachmentTotal', { size: formatBytes(locale, pesoDe(files)) })}`
                  : null}
              </p>
              {/* Las aspas de quitar adjunto son de 24px, que se apunta con el ratón
                  pero no con el dedo: van pegadas al nombre del fichero, así que en
                  el móvil se fallaba el objetivo y se abría el adjunto en vez de
                  quitarlo. `pointer-coarse:min-h-[max(44px,2.75rem)]` las sube a los 44px de WCAG 2.5.8
                  SOLO con puntero grueso —igual que el Button de @sytue/ui—, para no
                  engordar la fila en escritorio. */}
              <ul class="flex flex-wrap gap-2">
                {files.map((a, i) => (
                  <li
                    key={`f${i}`}
                    class="bg-bg-subtle text-text inline-flex max-w-full items-center gap-2 rounded-md py-1 pr-1 pl-3 text-sm"
                  >
                    <span class="truncate" title={a.name}>
                      {a.name}
                    </span>
                    <span class="text-text-subtle shrink-0 tabular-nums">
                      {formatBytes(locale, a.size)}
                    </span>
                    <button
                      type="button"
                      class="text-text-subtle hover:bg-border hover:text-text sytue-focus-ring grid h-6 w-6 shrink-0 place-items-center rounded-sm transition-colors duration-150 pointer-coarse:min-h-[max(44px,2.75rem)] pointer-coarse:min-w-[max(44px,2.75rem)]"
                      aria-label={t('compose.removeAttachment', { name: a.name })}
                      onClick={() => setFiles((prev) => prev.filter((_, j) => j !== i))}
                    >
                      <Icon name="close" size={14} />
                    </button>
                  </li>
                ))}
                {preparando.map((nombre, i) => (
                  <li
                    key={`p${i}`}
                    class="bg-bg-subtle text-text-muted inline-flex max-w-full items-center gap-2 rounded-md px-3 py-1 text-sm"
                    aria-busy="true"
                  >
                    <Spinner size={14} label={t('common.loading')} />
                    <span class="truncate">{nombre}</span>
                  </li>
                ))}
                {attachments.map((a, i) => (
                  <li
                    key={i}
                    class="bg-bg-subtle text-text inline-flex max-w-full items-center gap-2 rounded-md py-1 pr-1 pl-3 text-sm"
                  >
                    <span class="truncate" title={a.url}>
                      {a.name}
                    </span>
                    <button
                      type="button"
                      class="text-text-subtle hover:bg-border hover:text-text sytue-focus-ring grid h-6 w-6 shrink-0 place-items-center rounded-sm transition-colors duration-150 pointer-coarse:min-h-[max(44px,2.75rem)] pointer-coarse:min-w-[max(44px,2.75rem)]"
                      aria-label={t('compose.removeAttachment', { name: a.name })}
                      onClick={() => setAttachments((prev) => prev.filter((_, j) => j !== i))}
                    >
                      <Icon name="close" size={14} />
                    </button>
                  </li>
                ))}
              </ul>
            </div>
          ) : null}
          {showSchedule && !cuentaDe ? (
            /* Sin rótulo de apartado: decía «Programar envío» encima de un botón
               que dice «Programar envío», y el campo de dentro ya se llama «Fecha
               y hora». Tres textos para una sola pregunta. */
            <div id="compose-schedule" class="border-border mt-4 border-t pt-4">
              {/* Las fechas de siempre a un clic: rellenan el campo, que sigue mandando
                  (se puede retocar la hora antes de programar). */}
              {atajosProgramar.length ? (
                <div
                  class="mb-3 flex flex-wrap gap-2"
                  role="group"
                  aria-label={t('compose.scheduleDateTime')}
                >
                  {atajosProgramar.map(({ opcion, fecha }) => (
                    <Button
                      key={opcion}
                      variant="secondary"
                      size="sm"
                      aria-pressed={scheduleAt === toLocalInput(fecha)}
                      onClick={() => setScheduleAt(toLocalInput(fecha))}
                    >
                      {t(ROTULOS[opcion])}
                      {' · '}
                      {formatDateTime(locale, fecha, {
                        weekday: 'short',
                        day: 'numeric',
                        month: 'short',
                        hour: 'numeric',
                        minute: '2-digit',
                      })}
                    </Button>
                  ))}
                </div>
              ) : null}
              <div class="flex flex-wrap items-end gap-3">
                {/* `max-md:min-w-0`: los 240px de `min-w-[15rem]` son EXACTAMENTE el
                    hueco del diálogo a 320px, sin margen para el borde o la barra de
                    desplazamiento. Un mínimo que iguala al contenedor no encoge:
                    empuja. En el móvil se deja encoger y el botón se pliega debajo. */}
                <div class="min-w-[15rem] flex-1 max-md:min-w-0 max-md:basis-full">
                  <FieldGroup label={t('compose.scheduleDateTime')} htmlFor="compose-schedule-at">
                    <Input
                      id="compose-schedule-at"
                      type="datetime-local"
                      value={scheduleAt}
                      min={toLocalInput(new Date(Date.now() + 60_000))}
                      onInput={(e) => setScheduleAt(e.currentTarget.value)}
                    />
                  </FieldGroup>
                </div>
                <Button
                  variant="primary"
                  class="max-md:w-full"
                  loading={sending}
                  disabled={saving || preparando.length > 0 || !scheduleAt}
                  onClick={() => void handleSchedule()}
                >
                  {t('compose.schedule')}
                </Button>
              </div>
            </div>
          ) : null}
        </div>
      </Modal>
      <ConfirmDialog
        open={sinAdjuntos}
        onClose={() => setSinAdjuntos(false)}
        onConfirm={() => {
          setSinAdjuntos(false);
          // Si se llegó a preguntar por los adjuntos, el asunto ya estaba o se confirmó.
          void handleSend(true, true);
        }}
        title={t('compose.noAttachmentTitle')}
        confirmLabel={t('compose.noAttachmentSend')}
      >
        <p class="text-text text-sm leading-relaxed">{t('compose.noAttachmentBody')}</p>
      </ConfirmDialog>
      <ConfirmDialog
        open={sinAsunto}
        onClose={() => setSinAsunto(false)}
        onConfirm={() => {
          setSinAsunto(false);
          void handleSend(false, true);
        }}
        title={t('compose.noSubjectTitle')}
        confirmLabel={t('compose.noSubjectSend')}
      >
        <p class="text-text text-sm leading-relaxed">{t('compose.noSubjectBody')}</p>
      </ConfirmDialog>
      <Modal
        open={muchas !== null}
        onClose={() => setMuchas(null)}
        title={t('compose.manyTitle')}
        size="sm"
        footer={
          <>
            <Button variant="ghost" onClick={() => setMuchas(null)}>
              {t('common.cancel')}
            </Button>
            <Button
              variant="secondary"
              onClick={() => {
                setMuchas(null);
                // Lo de antes (asunto y adjuntos) ya se había preguntado.
                void (muchas === 'programar' ? handleSchedule(true) : handleSend(true, true, true));
              }}
            >
              {t('compose.noSubjectSend')}
            </Button>
            <Button variant="primary" onClick={moverACco}>
              {t('compose.manyMove')}
            </Button>
          </>
        }
      >
        <p class="text-text text-sm leading-relaxed">
          {t('compose.manyBody', { count: distintas(to, cc).length })}
        </p>
      </Modal>
      <ConfirmDialog
        open={preguntaFotos !== null}
        onClose={() => preguntaFotos?.responder(false)}
        onConfirm={() => preguntaFotos?.responder(true)}
        title={t('compose.photoTitle')}
        confirmLabel={t('compose.photoReduce')}
        cancelLabel={t('compose.photoKeep')}
      >
        <p class="text-text text-sm leading-relaxed">
          {t('compose.photoBody', { size: formatBytes(locale, preguntaFotos?.peso ?? 0) })}
        </p>
      </ConfirmDialog>
      <ConfirmDialog
        open={confirmDiscard}
        onClose={() => setConfirmDiscard(false)}
        onConfirm={() => void handleDiscard()}
        title={t('compose.discardTitle')}
        confirmLabel={t('compose.discardConfirm')}
        tone="danger"
      >
        <p class="text-text text-sm leading-relaxed">{t('compose.discardBody')}</p>
      </ConfirmDialog>
      <LibretaModal
        open={libretaPara !== null}
        onClose={() => setLibretaPara(null)}
        onPick={anyadirDeLibreta}
        locale={locale}
        t={t}
      />
      {drivePickerOpen ? (
        <DrivePickerModal
          locale={locale}
          onClose={() => setDrivePickerOpen(false)}
          onPick={handleDrivePick}
          boveda={
            drivePickerBoveda && listarBoveda
              ? { listar: listarBoveda, adjuntar: adjuntarDeBoveda }
              : undefined
          }
        />
      ) : null}
    </>
  );
}
