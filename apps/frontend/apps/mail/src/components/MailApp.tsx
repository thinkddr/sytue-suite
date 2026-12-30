/**
 * MailApp — isla raiz de Sytue Mail. Monta la Sytue Shell (topbar global, app
 * switcher, busqueda, notificaciones, presencia) y, debajo, el AppShell canonico
 * (sidebar de carpetas + lista de CONVERSACIONES + lector de hilo), con el
 * lenguaje visual Sytue. La lista plana del backend se pliega por `threadId` en
 * conversaciones (vista estilo Gmail) y se pagina por KEYSET (scroll infinito).
 * Toda la UI proviene de @sytue/ui; la integracion cross-app, de @sytue/shell +
 * Sytue Hub. docs/CONVENTIONS.md §1, §5, §11.
 */
import type { JSX, RefObject } from 'preact';
import { useEffect, useLayoutEffect, useMemo, useRef, useState } from 'preact/hooks';
import {
  SytueShell,
  ImportData,
  FranjaPeticion,
  abrirHojaDeAtajos,
  useAtajosDeApp,
} from '@sytue/shell';
import { useConnectivity } from '@sytue/offline/preact';
import {
  AppShell,
  Sidebar,
  SidebarSection,
  SidebarItem,
  SidebarAction,
  Button,
  ConfirmDialog,
  Modal,
  Icon,
  Spinner,
  useToast,
  esAtajoDeApp,
  BotonFlotante,
  withBase,
  useUltimo,
  marcarAppLista,
  tituloConNoLeidos,
  type ToastInput,
} from '@sytue/ui';
import { motivoDeRetencion } from '@sytue/offline/vault';
import { avisoDeFallo } from '@sytue/shell/vault';
import {
  isICloudMail,
  type ExternalMailAccount,
  type ExternalMailFolder,
} from '@sytue/api-clients';
import type { SytueUser } from '@sytue/auth';
import { formatList, translate, type Locale } from '@sytue/i18n';
import { useT } from '../i18n/index.js';
import {
  motivoDePosponer,
  listTrustedSenders,
  addTrustedSender,
  rawDownloadUrl,
  removeTrustedSender,
  normalizarRemitente,
  DEFAULT_READING_PREFS,
  DEFAULT_UNDO_SEND,
  type ReadingPrefs,
  type SwipeAction,
  type ReplyTemplate,
  type DraftReadResult,
  type UndoSendSeconds,
  type Mailbox,
  type EmailSummary,
  type EmailChange,
  type Label,
  type SharedMailbox,
} from '../client/mailApi.js';
import type { PrivateMailClient } from '../client/privateMail.js';
import { ajustesDeEnvioYLectura } from '../client/ajustesDelDispositivo.js';
import { almacenDelNavegador } from '../client/almacenCorreo.js';
import {
  CLAVES,
  TOPE_FIJADAS,
  TOPE_IMPORTANTES,
  TOPE_RECORDATORIOS,
  TOPE_SEGUIMIENTOS,
  alternarFijada,
  alternarGuardada,
  alternarImportante,
  anotarBusqueda,
  contestado,
  dominiosDeFuera,
  fechaDeAviso,
  firmaPara,
  nombrarBusqueda,
  normalizarBusquedas,
  normalizarCopiaParaMi,
  normalizarDensidad,
  normalizarDominios,
  normalizarFijadas,
  normalizarFirmas,
  normalizarImportantes,
  normalizarMarcarLeido,
  normalizarNombresDeBusqueda,
  normalizarRecordatorios,
  normalizarRespuesta,
  normalizarSeguimientos,
  normalizarTamanoTexto,
  ponerRecordatorio,
  useEnElDispositivo,
} from '../client/enElDispositivo.js';
import {
  comoMensajes,
  fijadasQueFaltan,
  recordatoriosPorVer,
  sinRespuesta,
  type AvisoDeRecordatorio,
  type AvisoDeRespuesta,
} from '../client/recordatorios.js';
import {
  createPrivateMailApi,
  PrivateMailApiContext,
  useCorreoEnBoveda,
  usePrivateMailApi,
  type PrivateMailApi,
} from '../client/privateMailApi.js';
import { PrivateMailGate } from './PrivateMailGate.js';
import { EsqueletoCorreo } from './EsqueletoCorreo.js';
import { getAccessToken } from '@sytue/auth/client';
import {
  mailboxLabel,
  mailboxGlyph,
  sortMailboxes,
  buildReplyDraft,
  parseAddresses,
  conversacionAbierta,
  groupByThread,
  mergeThread,
  labelDot,
  origenesDeMovimiento,
  filtrarConversaciones,
  atajoDeSeleccion,
  atajoDeTriaje,
  pasoDelFiltroVacio,
  POCOS_RESULTADOS,
  TOPE_PAGINAS_FILTRO,
  esDeImportante,
  tieneMasDestinatarios,
  fusionarPrimeraPagina,
  masReciente,
  deshacerMovimiento,
  fullDate,
  idsDeLaEntrada,
  componerConsulta,
  OPCIONES_BUSQUEDA_VACIAS,
  type Conversation,
  type FiltroRapido,
  type ComposeDraft,
  type ReplyMode,
} from './utils.js';
import { MessageList, SEARCH_INPUT_ID, CONVERSATION_LIST_ID } from './MessageList.js';
import { MessageReader, disparadorDeAtajo, pedirBlob } from './MessageReader.js';
import { disparadorDelLote } from './BatchActionBar.js';
import { guardar } from './AccionesDelMensaje.js';
import { IrA, type DestinoDeIrA } from './IrA.js';
import type { EstadoDeEtiqueta } from './MenusDeDestino.js';
import { LimpiarRemitente } from './LimpiarRemitente.js';
import { LoQueOcupa } from './LoQueOcupa.js';
import { BusquedasGuardadas } from './BusquedasGuardadas.js';
import { TOPE_DESCARGA, nombreDelZipDeCorreos, zipDeCorreos } from '../lib/zipDeCorreos.js';
import { fileToAttachment } from '../client/attachments.js';
import { ComposeModal } from './ComposeModal.js';
import { SignatureModal } from './SignatureModal.js';
import { AvisosDeRespuesta } from './AvisosDeRespuesta.js';
import type { Baja } from './DialogosDelLector.js';
import { abreIrA, destinoDeIr, gruposDeAtajos } from './hojaDeAtajos.js';
import { respuestasRetenidas } from './respondido.js';
import { FiltersModal } from './FiltersModal.js';
import { LabelsModal } from './LabelsModal.js';
import { AliasesModal } from './AliasesModal.js';
import { SharedMailboxesModal } from './SharedMailboxesModal.js';
import { VacationModal } from './VacationModal.js';
import { TemplatesModal } from './TemplatesModal.js';
import { SmimeIdentityModal } from './SmimeIdentityModal.js';
import { ScheduledModal, porRevisar } from './ScheduledModal.js';
import { FoldersModal } from './FoldersModal.js';
import { MailSettings, type AjusteMail, type LecturaDelDispositivo } from './MailSettings.js';
import { conversacionTrasQuitar } from './autoAvance.js';
import { pasoDelCursor, vecinasDeLaAbierta } from './cursorConversaciones.js';
import type { ConfianzaDeImagenes } from './confianzaImagenes.js';
import type { GestoDeFila } from './MessageList.js';
import { StorageMeter } from './StorageMeter.js';
import { Glyph } from './glyphs.js';
import { BarraFlotanteMovil } from './BarraFlotanteMovil.js';
import { filtrarPorCategoria, noLeidosPorCategoria, type CategoriaBandeja } from './categorias.js';
import { bajarAncla } from '../lib/ancla.js';
import { conCopiaParaMi } from '../lib/direcciones.js';
import { bloquearRemitente, deshacerBloqueo, reglaDeBloqueo } from '../lib/bloqueoRemitente.js';
import { ExternalMail } from './ExternalMail.js';
import { enviarPorCuenta, valorExterno } from './remitentes.js';
import { textToHtml } from '../client/richtext.js';
import {
  ExternalAccountsSection,
  MailboxesSection,
  UNIFIED_KEYS,
  useExternalAccounts,
} from './ExternalAccountsSection.js';
import { CUENTA_SYTUE, arbolDeBuzones, type FuenteDeBuzon } from './buzones.js';
import {
  aperturaRecordada,
  esperaALasCuentas,
  leerCarpetaRecordada,
  recordarCarpeta,
  type AperturaCorreo,
  type CarpetaRecordada,
} from './carpetaRecordada.js';
import { externalMailClient } from '../client/externalMail.js';
import { errorKey, type ExternalMailErrorKey } from './externalMailErrors.js';
import { AvisoExterno } from './AvisoExterno.js';
import type { CuerpoExterno } from './MessageReader.js';
import {
  abreRedactor,
  devolverQuitados,
  fuentesDeUnificado,
  mezclarPorFecha,
  origenExterno,
  porPedir,
  quedanEnMezcla,
  sinAccionesExternas,
  sobreExterno,
  vistaSinCuenta,
  type FuenteMezcla,
  type OrigenExterno,
  type RolMezclado,
  type VistaExterna,
} from './vistaExterna.js';

/** «Tras 3 segundos»: lo que hay que tener abierta una conversación para darla por leída. */
const ESPERA_PARA_LEIDO = 3000;

interface Props {
  user: SytueUser;
  hubBaseUrl: string;
  /** Sytue ID: donde se crean las contraseñas de aplicación (clientes de correo). */
  idBaseUrl: string;
  /** Idioma ya negociado en el servidor (middleware). Nunca se detecta aquí. */
  locale: Locale;
  /** Correo privado sobre la bóveda (ADR 0087): `SYTUE_MAIL_BOVEDA=activado`. */
  correoEnBoveda?: boolean;
}

/** Tamaño de página del listado/búsqueda (scroll infinito). */
const PAGE_SIZE = 50;

/**
 * Refresco en vivo de la bandeja abierta (delta incremental estilo JMAP
 * Email/changes): intervalo base del sondeo y tope del backoff tras errores. Sin
 * push nativo del backend, este es el camino real: solo trae lo cambiado desde el
 * último `state`, nunca recarga la bandeja. Se pausa en pestaña oculta.
 */
const POLL_BASE_MS = 10_000;
const POLL_MAX_MS = 120_000;

/**
 * Cada cuánto se vuelve a pedir la carpeta externa a la vista, o el buzón unificado
 * a la vista: el proveedor no avisa de lo que llega, y cada página es una llamada en
 * vivo. Solo la carpeta visible —con «Todos los enviados» abierto no se pide ninguna
 * Entrada— y solo con la lista en reposo (nada abierto, marcado ni cargado de más),
 * como hacía el buzón del diálogo.
 */
const EXTERNAL_POLL_MS = 30_000;

/** La carpeta de una cuenta como un `Mailbox`, para el menú «Mover a…» del lector. */
function buzonDeCarpeta(f: ExternalMailFolder): Mailbox {
  return {
    id: f.id,
    name: f.name,
    role: f.role,
    totalEmails: f.total ?? 0,
    unreadEmails: f.unread ?? 0,
  };
}

/** Lo que trae la primera carga de una vista externa. */
interface PrimeraExterna {
  emails: EmailSummary[];
  cursor: string;
  mezcla: FuenteMezcla<EmailSummary>[];
  /** Alguna carpeta del buzón unificado no contestó. */
  caidas: boolean;
  /** Abierta por la cuenta (sin carpeta): su Entrada, que hay que elegir. */
  entrada?: string;
}

/** El aviso de un borrado que no se hizo, con el porqué del servicio si lo da (la retención legal). */
function avisoDeNegarse(error: unknown, title: string): ToastInput {
  const description = motivoDeRetencion(error);
  return { tone: 'danger', title, ...(description ? { description } : {}) };
}

/** Une dos páginas evitando duplicados por id (la paginación puede solaparse). */
function appendUnique(prev: EmailSummary[], next: EmailSummary[]): EmailSummary[] {
  const seen = new Set(prev.map((e) => e.id));
  return [...prev, ...next.filter((e) => !seen.has(e.id))];
}

/** Un borrador leído entero (`readDraft`), como lo abre el redactor. */
function comoBorrador(d: DraftReadResult): ComposeDraft {
  return {
    to: d.to,
    cc: d.cc,
    ...(d.bcc ? { bcc: d.bcc } : {}),
    subject: d.subject,
    body: d.textBody,
    ...(d.htmlBody ? { htmlBody: d.htmlBody } : {}),
    ...(d.attachments.length ? { attachments: d.attachments } : {}),
  };
}

type ToastApi = ReturnType<typeof useToast>;

/**
 * Puente de toasts: el ToastProvider vive DENTRO de la SytueShell, así que la
 * propia MailApp (que la monta) no puede llamar a useToast. Este hijo, montado
 * bajo la shell, captura el API en un ref para que los handlers de triaje
 * avisen cuando una acción optimista se revierte.
 */
function ToastBridge({ apiRef }: { apiRef: RefObject<ToastApi | null> }): null {
  const api = useToast();
  // Al confirmar y no en el render; los manejadores que lo leen solo corren después.
  useLayoutEffect(() => {
    apiRef.current = api;
  });
  return null;
}

function PrivateMailProvider({
  client,
  nombre,
  children,
}: {
  client: PrivateMailClient;
  nombre: string;
  children: JSX.Element;
}): JSX.Element {
  const api = useMemo(() => createPrivateMailApi(client, nombre), [client, nombre]);
  return <PrivateMailApiContext.Provider value={api}>{children}</PrivateMailApiContext.Provider>;
}

export function MailApp(props: Props): JSX.Element {
  if (!props.user.id) return <MailAppBody {...props} />;
  return (
    <PrivateMailGate
      actor={props.user.id}
      tenant={props.user.tenant}
      locale={props.locale}
      vault={props.correoEnBoveda}
      skeleton={(franja) => (
        <EsqueletoCorreo
          user={props.user}
          hubBaseUrl={props.hubBaseUrl}
          locale={props.locale}
          franja={franja}
        />
      )}
    >
      {(client) => (
        <PrivateMailProvider client={client} nombre={props.user.name}>
          <MailAppBody {...props} />
        </PrivateMailProvider>
      )}
    </PrivateMailGate>
  );
}

function MailAppBody({ user, hubBaseUrl, idBaseUrl, locale }: Props): JSX.Element {
  const t = useT(locale);
  // Con el correo en la bóveda, la ventana de deshacer y la lectura son de este
  // dispositivo (`ajustesDeEnvioYLectura`, abajo).
  const enBoveda = useCorreoEnBoveda();
  const {
    listMailboxes,
    listEmails,
    searchEmails,
    batchMove,
    batchSetFlag,
    saveFilter,
    deleteFilter,
    purgeEmails,
    emptyMailbox,
    fetchChanges,
    readDraft,
    sendEmail,
    cancelScheduled,
    listLabels,
    listLabelEmails,
    applyLabel,
    listAliases,
    listSharedMailboxes,
    listSharedFolders,
    listSharedEmails,
    listThreadEmails,
    getMessageBody,
    getSignature,
    saveSignature,
    listTemplates,
    admitePosponer,
    listSnoozes,
    snoozeThread,
    unsnoozeThread,
    muteThread,
    markMailboxRead,
    listSkippedSends,
    countUnreadable,
    listRetainedOutbound,
    listScheduled,
  } = usePrivateMailApi();
  // Solo está con la bóveda: el servicio da el original por un enlace.
  const { originalBytes } = usePrivateMailApi() as Partial<PrivateMailApi>;
  const offline = useConnectivity() === 'offline';
  const [mailboxes, setMailboxes] = useState<Mailbox[]>([]);
  const [selectedMailbox, setSelectedMailbox] = useState<Mailbox | null>(null);
  // Etiquetas de la cuenta y la seleccionada. Una etiqueta seleccionada tiene
  // prioridad sobre la carpeta (viewKind='label'): su vista cruza carpetas.
  const [labels, setLabels] = useState<Label[]>([]);
  const [selectedLabel, setSelectedLabel] = useState<Label | null>(null);
  const [labelsOpen, setLabelsOpen] = useState(false);
  const [labelsTry, setLabelsTry] = useState(0);
  // Sin etiquetas y sin haberlas podido leer no es lo mismo, y el lateral lo dice.
  const [labelsLeidas, setLabelsLeidas] = useState<'no' | 'si' | 'fallo'>('no');
  const [emails, setEmails] = useState<EmailSummary[]>([]);
  const [selectedThreadId, setSelectedThreadId] = useState<string | null>(null);
  // Multiselección: threadIds seleccionados (una conversación = N mensajes) + el
  // ancla del rango para shift-click. Se limpia al cambiar de vista o tras un lote.
  const [selected, setSelected] = useState<Set<string>>(() => new Set());
  const [anchorIndex, setAnchorIndex] = useState<number | null>(null);
  const [loadingBoxes, setLoadingBoxes] = useState(true);
  const [boxesError, setBoxesError] = useState(false);
  // Empieza cargando: entre elegir la primera carpeta y el efecto que pide su lista hay
  // un pintado, y con `false` ese pintado decía «No hay correos».
  const [loadingList, setLoadingList] = useState(true);
  const [listError, setListError] = useState(false);
  // Paginación keyset de la carpeta: cursor de la próxima página («» = no hay más).
  const [folderCursor, setFolderCursor] = useState('');
  const [loadingMore, setLoadingMore] = useState(false);
  // La página siguiente no llegó: se dice y se repite a mano, no sola al volver a bajar.
  const [masFallido, setMasFallido] = useState(false);
  // Cambia para mandar la lista arriba (actualizar, o pulsar la carpeta en la que se está).
  const [arribaVez, setArribaVez] = useState(0);
  // Contadores de reintento: incrementarlos relanza el efecto de carga.
  const [boxesTry, setBoxesTry] = useState(0);
  const [listTry, setListTry] = useState(0);
  const [compose, setCompose] = useState<{
    open: boolean;
    draft?: ComposeDraft;
    draftId?: string | null;
    /** Adjuntos de Drive ya resueltos, cuando se llega desde «Adjuntar a un correo». */
    driveAttachments?: { name: string; url: string }[];
  }>({
    open: false,
  });
  // El redactor a un lado para seguir leyendo: abierto, pero sin mandar en la pantalla.
  // Por ref también: lo miran avisos que llegan tarde (guardar solo, deshacer un envío).
  const [minimizado, setMinimizado] = useState(false);
  const redactorRef = useRef({ abierto: false, minimizado: false });
  redactorRef.current = { abierto: compose.open, minimizado };
  const cerrarRedactor = useRef<(() => Promise<boolean>) | null>(null);
  // Un redactor nuevo en el sitio de otro empieza de cero, y no con el estado del anterior.
  const [vezRedactor, setVezRedactor] = useState(0);
  /** Guarda lo que hubiera en el redactor y lo cierra; false si no se pudo (y se queda). */
  async function dejarSitio(): Promise<boolean> {
    if (!redactorRef.current.abierto) return true;
    if (!((await cerrarRedactor.current?.()) ?? true)) return false;
    setMinimizado(false);
    setVezRedactor((n) => n + 1);
    return true;
  }
  /** Abre el redactor. Si ya hay uno, lo escrito en él se queda en Borradores. */
  function abrirRedactor(nuevo: typeof compose): void {
    if (!redactorRef.current.abierto) setCompose(nuevo);
    else void dejarSitio().then((sitio) => sitio && setCompose(nuevo));
  }
  // Lo que se elige en este dispositivo (`enElDispositivo.ts`).
  const [densidad, setDensidad] = useEnElDispositivo(CLAVES.densidad, normalizarDensidad, user);
  const [fijadas, setFijadas] = useEnElDispositivo(CLAVES.fijadas, normalizarFijadas, user);
  const [busquedas, setBusquedas] = useEnElDispositivo(CLAVES.busquedas, normalizarBusquedas, user);
  const [firmas, setFirmas] = useEnElDispositivo(CLAVES.firmas, normalizarFirmas, user);
  const [dominiosVistos, setDominiosVistos] = useEnElDispositivo(
    CLAVES.dominios,
    normalizarDominios,
    user,
  );
  const [seguimientos, setSeguimientos] = useEnElDispositivo(
    CLAVES.seguimiento,
    normalizarSeguimientos,
    user,
  );
  const [marcarLeido, setMarcarLeido] = useEnElDispositivo(
    CLAVES.marcarLeido,
    normalizarMarcarLeido,
    user,
  );
  const [tamanoTexto, setTamanoTexto] = useEnElDispositivo(
    CLAVES.tamanoTexto,
    normalizarTamanoTexto,
    user,
  );
  const [respuesta, setRespuesta] = useEnElDispositivo(CLAVES.respuesta, normalizarRespuesta, user);
  const [copiaParaMi, setCopiaParaMi] = useEnElDispositivo(
    CLAVES.copiaParaMi,
    normalizarCopiaParaMi,
    user,
  );
  const [importantes, setImportantes] = useEnElDispositivo(
    CLAVES.importantes,
    normalizarImportantes,
    user,
  );
  const [recordatorios, setRecordatorios] = useEnElDispositivo(
    CLAVES.recordatorios,
    normalizarRecordatorios,
    user,
  );
  const [nombresDeBusqueda, setNombresDeBusqueda] = useEnElDispositivo(
    CLAVES.nombresDeBusqueda,
    normalizarNombresDeBusqueda,
    user,
  );
  function cambiarDispositivo(cambio: Partial<LecturaDelDispositivo>): void {
    if (cambio.marcarLeido) setMarcarLeido(cambio.marcarLeido);
    if (cambio.tamanoTexto) setTamanoTexto(cambio.tamanoTexto);
    if (cambio.respuesta) setRespuesta(cambio.respuesta);
    if (cambio.copiaParaMi) setCopiaParaMi(cambio.copiaParaMi);
    toastRef.current?.notify({ tone: 'success', title: t('settings.readingSaved') });
  }
  // Para lo que vuelve tarde (un «Deshacer»): lo guardado de ahora, no lo de cuando se pulsó.
  const guardado = useUltimo({ seguimientos, recordatorios, busquedas, nombresDeBusqueda });
  const [ocupaOpen, setOcupaOpen] = useState(false);
  const [irAOpen, setIrAOpen] = useState(false);
  // De quién se limpia Recibidos (null, el diálogo está cerrado).
  const [limpiando, setLimpiando] = useState<string | null>(null);
  const [buscarVez, setBuscarVez] = useState(0);
  const [filtersOpen, setFiltersOpen] = useState(false);
  // Hoja de atajos («?»): once teclas que nadie descubría solo. La hoja es la de la
  // suite (`@sytue/shell`), que las enseña junto a ⌘K; Mail solo las declara.
  useAtajosDeApp(gruposDeAtajos(t));
  // Regla a partir del correo abierto: el remitente ya puesto en el asistente.
  const [filtersInitial, setFiltersInitial] = useState<
    { name: string; matchFrom: string } | undefined
  >(undefined);
  const crearReglaDesde = (conv: Conversation) => {
    const remitente = conv.latest.from[0]?.email?.trim() ?? '';
    setFiltersInitial({ name: remitente, matchFrom: remitente });
    setFiltersOpen(true);
  };
  const [foldersOpen, setFoldersOpen] = useState(false);
  // La cuenta que el diálogo abre para volver a iniciar sesión.
  const [externalInstance, setExternalInstance] = useState<string | undefined>();
  const [externalMailOpen, setExternalMailOpen] = useState(
    () =>
      typeof window !== 'undefined' &&
      new URLSearchParams(window.location.search).has('connect-mail'),
  );
  // El lateral se entera de cada lista que carga el diálogo: al volver del
  // proveedor y al conectar o desconectar, no solo al cerrarlo.
  const external = useExternalAccounts();
  // Las cuentas del diálogo: una recién conectada se abre antes de que el resumen la traiga.
  const [cuentasDelDialogo, setCuentasDelDialogo] = useState<ExternalMailAccount[]>([]);
  // Una carpeta de una cuenta externa, o un buzón unificado («Todos los buzones de
  // entrada», «Todos los enviados», «Todos los borradores»), en el panel principal
  // (fase B, puntos 4 y 5): toma la vista como un buzón compartido.
  const [selectedExternal, setSelectedExternal] = useState<VistaExterna | null>(null);
  // Mail se abre en la última carpeta elegida (`carpetaRecordada.ts`). Si es de una
  // cuenta externa, o un buzón unificado, espera al resumen de las cuentas: abrir
  // Recibidos y saltar luego pediría una lista para nada.
  const [esperandoCarpeta, setEsperandoCarpeta] = useState(false);
  // Lo que dijo el proveedor al no poder leer la carpeta: «vuelve a iniciar sesión»
  // no es «inténtalo otra vez», y la lista sola solo sabe decir lo segundo.
  const [externalError, setExternalError] = useState<ExternalMailErrorKey | ''>('');
  // Un buzón unificado: lo pedido y aún no enseñado de cada carpeta, y si alguna no
  // contestó (su correo no está en la lista, y hay que decirlo).
  const [mezcla, setMezcla] = useState<FuenteMezcla<EmailSummary>[]>([]);
  const [mezclaCaida, setMezclaCaida] = useState(false);
  // Se pidió más de una página: el refresco de 30 s ya no reemplaza la lista.
  const [masExternos, setMasExternos] = useState(false);
  const externalApi = useMemo(externalMailClient, []);
  const [aliasesOpen, setAliasesOpen] = useState(false);
  const [vacationOpen, setVacationOpen] = useState(false);
  const [smimeIdentityOpen, setSmimeIdentityOpen] = useState(false);
  const [scheduledOpen, setScheduledOpen] = useState(false);
  // El diálogo de etiquetas se abrió para crear una: el foco va al nombre.
  const [creandoEtiqueta, setCreandoEtiqueta] = useState(false);
  function crearEtiqueta(): void {
    setCreandoEtiqueta(true);
    setLabelsOpen(true);
  }
  const [programados, setProgramados] = useState<{ cuantos: number; hayMas: boolean } | null>(null);
  const [programadosTry, setProgramadosTry] = useState(0);
  const [signatureOpen, setSignatureOpen] = useState(false);
  const [templatesOpen, setTemplatesOpen] = useState(false);
  // La página de ajustes ocupa la lista y el lector (design.md §8.4). Elegir una
  // carpeta, una etiqueta o un buzón en el lateral la cierra: es navegación, como
  // cualquier otra entrada del menú.
  const [ajustesOpen, setAjustesOpen] = useState(false);
  // Conversaciones a la espera de que se confirme su borrado definitivo (null =
  // no hay ninguno pedido). El porqué de la acción, en `confirmPurge`.
  const [purgeTarget, setPurgeTarget] = useState<Conversation[] | null>(null);
  // «Vaciar carpeta»: papelera o spam enteros, página a página (el servicio
  // borra de cien en cien), con confirmación y sin vuelta atrás.
  const [emptyFolderOpen, setEmptyFolderOpen] = useState(false);
  const [emptying, setEmptying] = useState(false);
  const [purging, setPurging] = useState(false);
  const [signature, setSignature] = useState('');
  // De dónde salen la ventana de deshacer y la lectura: de la cuenta, en el servidor,
  // o, con el correo en la bóveda, de este dispositivo (el servidor las tiene
  // congeladas; el porqué, en `ajustesDelDispositivo.ts`).
  const ajustesEnvioLectura = useMemo(
    () => ajustesDeEnvioYLectura(enBoveda, user.id, user.tenant),
    [enBoveda, user.id, user.tenant],
  );
  // Ventana de deshacer el envío. null = aún no leída: el redactor usa entonces la
  // de por defecto (la que había), y el selector de ajustes espera en vez de enseñar
  // un valor que quizá no es el guardado.
  const [undoSend, setUndoSend] = useState<UndoSendSeconds | null>(null);
  // Plantillas de respuesta de la cuenta, para el menú «Plantillas» del redactor. Se
  // vuelven a leer cuando el diálogo que las gestiona dice que cambiaron.
  const [templates, setTemplates] = useState<ReplyTemplate[]>([]);
  // Lectura (de la cuenta o, con la bóveda, del dispositivo): a dónde ir tras archivar
  // y qué hace deslizar una fila. null = aún no leídas: se usan las de por defecto, y
  // los selectores de ajustes esperan en vez de enseñar un valor que quizá no es el
  // guardado.
  const [readingPrefs, setReadingPrefs] = useState<ReadingPrefs | null>(null);
  const lectura = readingPrefs ?? DEFAULT_READING_PREFS;
  // Remitentes cuyas imágenes se enseñan sin preguntar (normalizados). null = sin leer.
  const [confiados, setConfiados] = useState<string[] | null>(null);
  const [templatesTry, setTemplatesTry] = useState(0);
  // Direcciones «De» del redactor: la primaria, los alias y, además, los buzones
  // compartidos/delegados con permiso de envío. Se derivan (useMemo) de estas
  // fuentes; el servidor verifica la autorización de cada identidad.
  const [primaryAddr, setPrimaryAddr] = useState(user.email);
  const [aliasAddrs, setAliasAddrs] = useState<string[]>([]);
  const [aliasesTry, setAliasesTry] = useState(0);
  // Buzones compartidos/delegados accesibles (además del propio): sidebar + «De».
  const [sharedMailboxes, setSharedMailboxes] = useState<SharedMailbox[]>([]);
  const [sharedTry, setSharedTry] = useState(0);
  // El aviso de una petición de acceso (`hubnotify.EnlaceBuzon`): quien gestiona ese
  // buzón ve en su franja quién la pide.
  const [buzonDelAviso] = useState(() =>
    typeof window === 'undefined'
      ? ''
      : (new URLSearchParams(window.location.search).get('mailbox') ?? ''),
  );
  const [sharedOpen, setSharedOpen] = useState(false);
  // Buzón compartido/delegado seleccionado (toma la vista) y el id de su Recibidos.
  const [selectedShared, setSelectedShared] = useState<SharedMailbox | null>(null);
  const [sharedInboxId, setSharedInboxId] = useState<string | null>(null);
  // Búsqueda de correo (Email/query filter.text). Vacía ⇒ se muestra la carpeta.
  const [query, setQuery] = useState('');
  const [results, setResults] = useState<EmailSummary[]>([]);
  const [searching, setSearching] = useState(false);
  // Una búsqueda que FALLA no es una búsqueda sin resultados: sin este estado se
  // pintaba «No hay resultados para “…”», que da por cierto que ese correo no
  // existe. Quien lo lee deja de buscar. `searchTry` relanza el efecto.
  const [searchError, setSearchError] = useState(false);
  const [searchTry, setSearchTry] = useState(0);
  const [searchHasMore, setSearchHasMore] = useState(false);
  const [searchLoadingMore, setSearchLoadingMore] = useState(false);
  const inSearch = query.trim().length > 0;
  // «Solo en esta carpeta», para lo buscado desde ella. Se olvida al dejar de buscar.
  const [soloCarpeta, setSoloCarpeta] = useState(false);
  useEffect(() => {
    if (!inSearch) setSoloCarpeta(false);
  }, [inSearch]);

  // El árbol de buzones al estilo de Apple Mail, con el resumen de las cuentas
  // externas: «Buzones» arriba y cada cuenta con sus carpetas, también las que
  // piden volver a iniciar sesión.
  const arbol = useMemo(
    () => arbolDeBuzones(locale, mailboxes, external.summary),
    [locale, mailboxes, external.summary],
  );
  // Las cuentas por instancia, para la dirección (`expected_address`) y lo que
  // admiten. El resumen manda; el diálogo cubre la que acaba de conectarse.
  const cuentasExternas = useMemo(() => {
    const porId = new Map<string, ExternalMailAccount>();
    for (const c of [...cuentasDelDialogo, ...external.summary]) porId.set(c.instance_id, c);
    return porId;
  }, [cuentasDelDialogo, external.summary]);
  // Las cuentas del «De» del redactor (fase B, punto 6): el resumen primero, que
  // manda, y la recién conectada que aún no trae.
  const cuentasDelRedactor = useMemo(
    () => [...external.summary, ...cuentasDelDialogo],
    [external.summary, cuentasDelDialogo],
  );
  // Lo de esta pintada, para las llamadas que vuelven más tarde.
  const cuentasRef = useRef(cuentasExternas);
  cuentasRef.current = cuentasExternas;
  // Un mensaje de una cuenta POP3, también mezclado en un buzón unificado.
  const sinAcciones = (id: string): boolean =>
    sinAccionesExternas(id, (cuenta) => cuentasRef.current.get(cuenta)?.capabilities.actions);
  const arbolRef = useRef(arbol);
  arbolRef.current = arbol;
  const cuentaVista =
    selectedExternal?.tipo === 'carpeta'
      ? arbol.cuentas.find((c) => c.id === selectedExternal.cuenta)
      : undefined;
  const carpetaVista =
    selectedExternal?.tipo === 'carpeta'
      ? cuentaVista?.carpetas.find((f) => f.id === selectedExternal.carpeta)
      : undefined;
  // Vista actual: etiqueta (prioritaria) o carpeta. viewId/viewKind alimentan el
  // efecto de carga y la paginación; viewName titula la lista.
  // Un buzón compartido/delegado seleccionado toma la vista (prioritario), luego
  // una etiqueta, luego la carpeta. La vista compartida se carga imperativamente
  // (selectShared) por endpoints ACL-gated, no por el efecto reactivo de abajo. Una
  // carpeta externa, o un buzón unificado, la toma como un compartido y la carga su
  // propio efecto, del proveedor.
  const viewKind: 'mailbox' | 'label' | 'shared' | 'external' = selectedShared
    ? 'shared'
    : selectedExternal
      ? 'external'
      : selectedLabel
        ? 'label'
        : 'mailbox';
  const viewId = selectedShared
    ? sharedInboxId
    : selectedExternal
      ? selectedExternal.tipo === 'unificado'
        ? `unificado:${selectedExternal.rol}`
        : `${selectedExternal.cuenta}\n${selectedExternal.carpeta}`
      : selectedLabel
        ? selectedLabel.id
        : (selectedMailbox?.id ?? null);
  const viewName = selectedShared
    ? selectedShared.address
    : selectedExternal
      ? selectedExternal.tipo === 'unificado'
        ? t(UNIFIED_KEYS[selectedExternal.rol])
        : // «Recibidos · ana@gmail.com»: la carpeta sola no dice de qué cuenta es.
          [
            carpetaVista ? mailboxLabel(t, carpetaVista.name, carpetaVista.role) : '',
            cuentaVista?.titulo ?? '',
          ]
            .filter(Boolean)
            .join(' · ')
      : selectedLabel
        ? selectedLabel.name
        : selectedMailbox
          ? mailboxLabel(t, selectedMailbox.name, selectedMailbox.role)
          : '';
  // Sin carpeta elegida todavía, lo que carga son las CARPETAS: la lista también espera
  // por ellas. Recién abierta la bóveda descifrarlas tarda segundos, y decir «No hay
  // correos» mientras tanto es falso.
  const cargandoVista =
    esperandoCarpeta || (viewKind === 'mailbox' && !selectedMailbox ? loadingBoxes : loadingList);
  // Una cuenta POP3 no tiene acciones en el proveedor: se lee, no se tría.
  const readOnly =
    Boolean(selectedShared) ||
    offline ||
    (selectedExternal?.tipo === 'carpeta' &&
      cuentasExternas.get(selectedExternal.cuenta)?.capabilities.actions === false);
  // La vista de ahora y la que tenía la lista, para lo que vuelve tarde.
  const viewIdRef = useRef(viewId);
  viewIdRef.current = viewId;

  const draftsMailboxId = useMemo(
    () => mailboxes.find((m) => m.role === 'drafts')?.id ?? null,
    [mailboxes],
  );

  // Firma por cuenta, en el SERVIDOR. Antes vivía en localStorage, así que no
  // existía al cambiar de equipo ni al abrir el correo desde el móvil: cada
  // navegador tenía la suya, o ninguna. Si la lectura falla se queda vacía (no se
  // interrumpe la bandeja por la firma).
  useEffect(() => {
    let active = true;
    void getSignature()
      .then(({ signature: s }) => active && setSignature(s))
      .catch(() => undefined);
    return () => {
      active = false;
    };
  }, [getSignature]);

  // Si la lectura falla, se queda en null y el envío sigue con la de por defecto:
  // no se bloquea enviar por un ajuste.
  useEffect(() => {
    let active = true;
    void ajustesEnvioLectura
      .getUndoSend()
      .then((s) => active && setUndoSend(s))
      .catch(() => undefined);
    return () => {
      active = false;
    };
  }, [ajustesEnvioLectura]);

  // Si la lectura falla se quedan las de por defecto, y la lista de confianza vacía:
  // en el peor caso se pregunta por unas imágenes, que es lo seguro.
  useEffect(() => {
    let active = true;
    void ajustesEnvioLectura
      .getReadingPrefs()
      .then((p) => active && setReadingPrefs(p))
      .catch(() => undefined);
    void listTrustedSenders()
      .then((l) => active && setConfiados(l))
      .catch(() => undefined);
    return () => {
      active = false;
    };
  }, [ajustesEnvioLectura]);

  // Con la bóveda, una vez por carga: si hay envíos que no saldrán (lo que Matrix o
  // una bóveda vaciada dejó programado y se canceló, o lo que se está cancelando), o
  // envíos que se quedaron en el servidor al traspasar y nadie ha resuelto, se avisa
  // con «Ver», que abre «Programados». Si una lista no se puede leer, cuenta como
  // vacía: no es un fallo de algo que la persona haya hecho.
  //
  // Solo cuenta lo que la persona puede resolver (`porRevisar`).
  useEffect(() => {
    if (!enBoveda) return;
    let active = true;
    Promise.all([listSkippedSends().catch(() => []), listRetainedOutbound().catch(() => [])])
      .then(([saltados, retenidos]) => {
        if (!active || porRevisar(saltados, retenidos) === 0) return;
        toastRef.current?.notify({
          tone: 'warning',
          title: t('scheduled.skippedNotice'),
          action: { label: t('scheduled.skippedView'), onClick: () => setScheduledOpen(true) },
        });
      })
      .catch(() => undefined);
    return () => {
      active = false;
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps -- una vez por carga: `t` no la repite
  }, [enBoveda, listSkippedSends, listRetainedOutbound]);

  // Con la bóveda, y una vez por carga, que hay algo que no se puede leer: no sale en
  // ninguna lista, y callarlo sería decir que está todo.
  useEffect(() => {
    if (!enBoveda) return;
    let active = true;
    countUnreadable()
      .then((n) => {
        if (active && n > 0)
          toastRef.current?.notify({ tone: 'warning', title: t('list.unreadable') });
      })
      .catch(() => undefined);
    return () => {
      active = false;
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps -- una vez por carga: `t` no la repite
  }, [enBoveda, countUnreadable]);

  // Optimista, como la ventana de deshacer: si no se guarda (el servidor, o el
  // almacén del dispositivo con la bóveda), vuelve atrás con un aviso.
  function cambiarLectura(cambio: Partial<ReadingPrefs>): void {
    const anterior = readingPrefs;
    if (!anterior) return;
    const nuevas = { ...anterior, ...cambio };
    setReadingPrefs(nuevas);
    void ajustesEnvioLectura
      .saveReadingPrefs(nuevas)
      .then(() => toastRef.current?.notify({ tone: 'success', title: t('settings.readingSaved') }))
      .catch((error: unknown) => {
        setReadingPrefs(anterior);
        avisarFallo(error, { tone: 'danger', title: t('error.readingSettings') });
      });
  }

  // «Mostrar siempre las imágenes de este remitente»: se apunta al momento (el correo
  // abierto enseña ya sus imágenes) y, si el servidor no lo guarda, se quita.
  function confiarRemitente(direccion: string): void {
    const addr = normalizarRemitente(direccion);
    setConfiados((l) => (l?.includes(addr) ? l : [...(l ?? []), addr].sort()));
    void addTrustedSender(addr)
      .then(() =>
        toastRef.current?.notify({
          tone: 'success',
          title: t('reader.trustedSenderAdded', { address: addr }),
        }),
      )
      .catch((error: unknown) => {
        setConfiados((l) => (l ?? []).filter((a) => a !== addr));
        avisarFallo(error, { tone: 'danger', title: t('error.trustedSender') });
      });
  }

  function dejarDeConfiar(direccion: string): void {
    const addr = normalizarRemitente(direccion);
    setConfiados((l) => (l ?? []).filter((a) => a !== addr));
    void removeTrustedSender(addr).catch((error: unknown) => {
      setConfiados((l) => (l?.includes(addr) ? l : [...(l ?? []), addr].sort()));
      avisarFallo(error, { tone: 'danger', title: t('error.trustedSender') });
    });
  }

  // Si la lectura falla, el menú se queda con las que tenía (o vacío): no se
  // interrumpe la bandeja por un ajuste del redactor. Se relee también al abrir el
  // redactor: así una plantilla creada en otro equipo, o una lectura que falló sin
  // red al cargar la página, llegan al menú sin recargar.
  useEffect(() => {
    let active = true;
    void listTemplates()
      .then(({ templates: lista }) => active && setTemplates(lista))
      .catch(() => undefined);
    return () => {
      active = false;
    };
  }, [templatesTry, listTemplates]);
  useEffect(() => {
    if (compose.open) setTemplatesTry((n) => n + 1);
  }, [compose.open]);

  // Optimista: el selector cambia al momento y, si el servidor no lo guarda, vuelve
  // al valor anterior con un aviso. Sin la vuelta atrás, el siguiente envío usaría
  // una ventana que la cuenta no tiene y en otro equipo saldría otra.
  function cambiarUndoSend(seconds: UndoSendSeconds): void {
    const anterior = undoSend;
    if (seconds === anterior) return;
    setUndoSend(seconds);
    void ajustesEnvioLectura
      .saveUndoSend(seconds)
      .then(() => toastRef.current?.notify({ tone: 'success', title: t('settings.undoSendSaved') }))
      .catch((error: unknown) => {
        setUndoSend(anterior);
        avisarFallo(error, { tone: 'danger', title: t('error.undoSendSettings') });
      });
  }

  // Guardar es el camino que SÍ puede fallar (red, o firma demasiado larga). El
  // modal solo se cierra si el servidor lo confirmó: cerrarlo antes daría por
  // guardado lo que el usuario escribió y no está en ningún sitio. Mientras
  // tanto, `savingSignature` bloquea el botón.
  const [savingSignature, setSavingSignature] = useState(false);
  function persistSignature(value: string): void {
    setSavingSignature(true);
    void saveSignature(value)
      .then(() => {
        setSignature(value);
        setSignatureOpen(false);
      })
      .catch((error: unknown) =>
        avisarFallo(error, { tone: 'danger', title: t('error.signature') }),
      )
      .finally(() => setSavingSignature(false));
  }

  // Conversaciones visibles: la lista plana (carpeta o resultados) plegada por hilo.
  // Lo buscado «solo en Recibidos» se filtra aquí: con el buzón en la bóveda no se puede pedir
  // la búsqueda de una carpeta.
  const puedeAcotar = inSearch && viewKind === 'mailbox' && selectedMailbox !== null;
  const ambito = puedeAcotar && soloCarpeta ? selectedMailbox.id : null;
  const todas = useMemo(
    () =>
      groupByThread(
        !inSearch ? emails : ambito ? results.filter((e) => e.mailboxId === ambito) : results,
      ),
    [inSearch, results, emails, ambito],
  );
  const [esMovil, setEsMovil] = useState<boolean>(() =>
    typeof window !== 'undefined' && typeof window.matchMedia === 'function'
      ? window.matchMedia('(max-width: 767.98px)').matches
      : false,
  );
  useEffect(() => {
    if (typeof window === 'undefined' || typeof window.matchMedia !== 'function') return;
    const mq = window.matchMedia('(max-width: 767.98px)');
    const actualizar = () => setEsMovil(mq.matches);
    actualizar();
    mq.addEventListener('change', actualizar);
    return () => mq.removeEventListener('change', actualizar);
  }, []);
  const enBandejaEntrada =
    !inSearch &&
    ((viewKind === 'mailbox' && selectedMailbox?.role === 'inbox') ||
      (viewKind === 'external' &&
        (selectedExternal?.tipo === 'unificado'
          ? selectedExternal.rol === 'inbox'
          : carpetaVista?.role === 'inbox')));
  // Filtro rápido (no leídos, destacados, con adjuntos) y categoría móvil de bandeja.
  // Lo que se VE —y por tanto lo que recorren j/k, el rango de Mayúsculas y
  // «seleccionar todo»— es la lista filtrada; el lector sigue buscando el hilo en `todas`.
  const [filtro, setFiltro] = useState<FiltroRapido>('todas');
  const [categoria, setCategoria] = useState<CategoriaBandeja>('principal');
  const [mobileSearchOpen, setMobileSearchOpen] = useState(false);
  const categoriaNoLeidos = useMemo(() => noLeidosPorCategoria(todas), [todas]);
  const aplicarCategoriaMovil =
    esMovil && enBandejaEntrada && (filtro === 'todas' || filtro === 'noLeidas');
  const conversacionesDeCategoria = useMemo(
    () => (aplicarCategoriaMovil ? filtrarPorCategoria(todas, categoria, selectedThreadId) : todas),
    [aplicarCategoriaMovil, todas, categoria, selectedThreadId],
  );
  // Las fijadas van delante, y solo en Recibidos: fijar es «que esto no se me baje».
  const enRecibidos = !inSearch && viewKind === 'mailbox' && selectedMailbox?.role === 'inbox';
  const conFijadas = useMemo(
    () => (enRecibidos && fijadas.length > 0 ? new Set(fijadas) : null),
    [enRecibidos, fijadas],
  );
  const conversations = useMemo(() => {
    const lista = filtrarConversaciones(
      conversacionesDeCategoria,
      filtro,
      selectedThreadId,
      importantes,
    );
    if (!conFijadas) return lista;
    const fijada = (c: Conversation): boolean => conFijadas.has(c.threadId);
    return [...lista.filter(fijada), ...lista.filter((c) => !fijada(c))];
  }, [conversacionesDeCategoria, filtro, selectedThreadId, conFijadas, importantes]);
  // Sin remitentes importantes el filtro no se ofrece: dejarlo puesto escondería la lista.
  useEffect(() => {
    if (importantes.length === 0) setFiltro((f) => (f === 'importantes' ? 'todas' : f));
  }, [importantes.length]);
  const filterCounts = useMemo(() => {
    let noLeidas = 0;
    let destacadas = 0;
    let conAdjuntos = 0;
    let deImportantes = 0;
    for (const c of todas) {
      if (c.unread) noLeidas += 1;
      if (c.flagged) destacadas += 1;
      if (c.hasAttachment) conAdjuntos += 1;
      if (esDeImportante(c, importantes)) deImportantes += 1;
    }
    return { noLeidas, destacadas, conAdjuntos, importantes: deImportantes };
  }, [todas, importantes]);
  // El «sin leer» de la cabecera es el del lateral, que cuenta la carpeta entera. Con un
  // filtro, una categoría, una búsqueda o varios buzones mezclados, lo que se ve.
  const noLeidosDeLaVista =
    inSearch || filtro !== 'todas' || aplicarCategoriaMovil
      ? null
      : viewKind === 'mailbox'
        ? (mailboxes.find((m) => m.id === selectedMailbox?.id)?.unreadEmails ?? null)
        : viewKind === 'label'
          ? (labels.find((l) => l.id === selectedLabel?.id)?.unreadEmails ?? null)
          : viewKind === 'external'
            ? (carpetaVista?.unread ?? null)
            : null;
  const unreadBadgeCount = useMemo(() => {
    if (!inSearch && viewKind === 'mailbox' && selectedMailbox) {
      return Math.max(selectedMailbox.unreadEmails, filterCounts.noLeidas);
    }
    if (!inSearch && viewKind === 'external' && selectedExternal?.tipo === 'carpeta') {
      return Math.max(carpetaVista?.unread ?? 0, filterCounts.noLeidas);
    }
    if (
      !inSearch &&
      viewKind === 'external' &&
      selectedExternal?.tipo === 'unificado' &&
      selectedExternal.rol === 'inbox'
    ) {
      const totalUnificado = arbol.unificados.find((u) => u.rol === 'inbox')?.noLeidos ?? 0;
      return Math.max(totalUnificado, filterCounts.noLeidas);
    }
    return filterCounts.noLeidas;
  }, [inSearch, viewKind, selectedMailbox, selectedExternal, carpetaVista, arbol, filterCounts]);
  // Otra vista empieza sin filtro ni categoría secundaria: heredar «No leídos» o
  // «Social» la haría parecer vacía. Solo al cambiar de vista, no al recargarla.
  useEffect(() => {
    setFiltro('todas');
    setCategoria('principal');
    setMobileSearchOpen(false);
  }, [viewKind, viewId]);

  // Hilo COMPLETO del que está abierto. `conversations` pliega la lista de UNA
  // carpeta, así que le faltan los mensajes del hilo que viven en otra —tu
  // respuesta en Enviados, lo archivado—, que es justo lo que hace útil una vista
  // de conversación. Se pide al abrir el hilo; si falla, el lector se queda con
  // los mensajes de la carpeta (degradación, no error visible).
  // Con el hilo llega su estado: silenciado y hasta cuándo está pospuesto.
  const [fullThread, setFullThread] = useState<{
    id: string;
    messages: EmailChange[];
    muted?: boolean;
    snoozedUntil?: string | null;
  } | null>(null);
  const selectedConversation = useMemo(
    () => conversacionAbierta(todas, selectedThreadId, fullThread),
    [todas, selectedThreadId, fullThread],
  );
  useEffect(() => {
    // `msg:` marca un mensaje sin hilo (groupByThread): no hay nada que pedir. En
    // un buzón compartido tampoco: el hilo sería de otra cuenta y el servicio
    // —owner-scoped— devolvería vacío.
    if (!selectedThreadId || selectedThreadId.startsWith('msg:') || selectedShared) return;
    let active = true;
    void listThreadEmails(selectedThreadId)
      .then(({ emails: msgs, muted, snoozedUntil }) => {
        if (active && msgs.length > 0)
          setFullThread({
            id: selectedThreadId,
            messages: msgs,
            muted: muted === true,
            snoozedUntil: snoozedUntil ?? null,
          });
      })
      .catch(() => undefined);
    return () => {
      active = false;
    };
  }, [selectedThreadId, selectedShared, listThreadEmails]);

  // Carpetas que NO se mezclan en la conversación: lo que tiraste a la papelera o
  // marcaste como spam no reaparece dentro de un hilo de Recibidos (Gmail hace lo
  // mismo). Estando EN esas carpetas sí se ve, porque es la vista actual.
  const hiddenInThread = useMemo(() => {
    const ids = new Set<string>();
    for (const m of mailboxes) {
      if ((m.role === 'trash' || m.role === 'junk') && m.id !== selectedMailbox?.id) ids.add(m.id);
    }
    return ids;
  }, [mailboxes, selectedMailbox]);

  // En «Pospuestos», cada fila dice cuándo vuelve, no cuándo llegó: es lo que se
  // busca ahí. Se pide la lista al entrar y al recargar la carpeta.
  const enPospuestos = viewKind === 'mailbox' && !inSearch && selectedMailbox?.role === 'snoozed';
  const [pospuestos, setPospuestos] = useState<Map<string, string> | null>(null);
  useEffect(() => {
    if (!enPospuestos) {
      setPospuestos(null);
      return;
    }
    let active = true;
    void listSnoozes()
      .then(({ snoozes }) => {
        if (active) setPospuestos(new Map(snoozes.map((sn) => [sn.threadId, sn.until])));
      })
      .catch(() => undefined);
    return () => {
      active = false;
    };
  }, [enPospuestos, listTry, listSnoozes]);

  // Mensajes que pinta el lector (ver mergeThread). null ⇒ aún no ha llegado el
  // hilo o no aplica: el lector se queda con los mensajes de la carpeta.
  const threadMessages = useMemo(
    () =>
      selectedConversation && fullThread?.id === selectedConversation.threadId
        ? mergeThread(selectedConversation, fullThread.messages, hiddenInThread)
        : null,
    [selectedConversation, fullThread, hiddenInThread],
  );

  // El diálogo de cuentas: para añadir una, o para volver a iniciar sesión en esa.
  function openExternal(instanceId?: string): void {
    setExternalInstance(instanceId);
    setExternalMailOpen(true);
  }
  // Cerrarlo no pide el resumen otra vez: el diálogo ya no lee correo, y lo que
  // conecta o desconecta ya lo cuenta al lateral por `onAccounts`.
  function closeExternal(): void {
    setExternalMailOpen(false);
    setExternalInstance(undefined);
  }
  // Elegir una carpeta de Sytue, desde «Carpetas» o desde un buzón de «Buzones».
  function selectMailbox(m: Mailbox): void {
    if (viewKind === 'mailbox' && selectedMailbox?.id === m.id) setArribaVez((n) => n + 1);
    recordar({ tipo: 'buzon', id: m.id, ...(m.role ? { rol: m.role } : {}) });
    setAjustesOpen(false);
    setSelectedMailbox(m);
    setSelectedLabel(null);
    setSelectedExternal(null);
    leaveShared();
    setQuery('');
  }
  // Una carpeta de una cuenta externa (sin carpeta: su Entrada), o un buzón unificado,
  // en el panel principal: la lista y el lector de siempre.
  function selectExternal(vista: VistaExterna): void {
    recordar(vista);
    setAjustesOpen(false);
    setSelectedExternal(vista);
    setSelectedMailbox(null);
    setSelectedLabel(null);
    leaveShared();
    setQuery('');
  }

  // La carpeta elegida se recuerda en este dispositivo, para abrir Mail en ella.
  function recordar(carpeta: CarpetaRecordada): void {
    setEsperandoCarpeta(false);
    recordarCarpeta(almacenDelNavegador(), user.id, user.tenant, carpeta);
  }
  // Abre lo recordado SIN volver a guardarlo: lo que cae en Recibidos porque no se
  // pudo abrir no pisa lo guardado, que vale para la próxima vez.
  function abrirApertura(a: AperturaCorreo | null, buzones: readonly Mailbox[]): void {
    if (a && a.tipo !== 'buzon') {
      setSelectedExternal(a);
      setSelectedMailbox(null);
      return;
    }
    setSelectedMailbox((a && buzones.find((m) => m.id === a.id)) ?? null);
  }

  // Carga inicial de carpetas; abre la última elegida (`carpetaRecordada.ts`), y si no
  // hay ninguna, o ya no se puede abrir, Recibidos (role=inbox).
  useEffect(() => {
    let active = true;
    setLoadingBoxes(true);
    setBoxesError(false);
    void listMailboxes()
      .then(({ mailboxes: boxes }) => {
        if (!active) return;
        const sorted = sortMailboxes(locale, boxes);
        setMailboxes(sorted);
        const guardada = leerCarpetaRecordada(almacenDelNavegador(), user.id, user.tenant);
        if (esperaALasCuentas(guardada)) setEsperandoCarpeta(true);
        else abrirApertura(aperturaRecordada(guardada, sorted, null), sorted);
      })
      .catch(() => active && setBoxesError(true))
      .finally(() => active && setLoadingBoxes(false));
    return () => {
      active = false;
    };
  }, [boxesTry, locale, listMailboxes, user.id, user.tenant]);

  // La carpeta recordada de una cuenta externa, o un buzón unificado, en cuanto llega el
  // resumen de las cuentas; si no contesta, Recibidos (y lo guardado sigue ahí). Lo que
  // la persona haya elegido mientras tanto manda.
  useEffect(() => {
    if (!esperandoCarpeta || (!external.loaded && !external.error)) return;
    setEsperandoCarpeta(false);
    if (selectedMailbox || selectedExternal || selectedLabel || selectedShared) return;
    const guardada = leerCarpetaRecordada(almacenDelNavegador(), user.id, user.tenant);
    abrirApertura(
      aperturaRecordada(guardada, mailboxes, external.loaded ? arbol : null),
      mailboxes,
    );
    // Solo cuando llega el resumen (o falla) con la espera puesta.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [esperandoCarpeta, external.loaded, external.error]);

  // Etiquetas de la cuenta (con contadores para el sidebar). Se recargan al
  // reintentar y tras crear/editar/borrar o (re)etiquetar (labelsTry).
  useEffect(() => {
    let active = true;
    void listLabels()
      .then(({ labels: list }) => {
        if (!active) return;
        setLabels(list);
        setLabelsLeidas('si');
      })
      .catch(() => active && setLabelsLeidas('fallo'));
    return () => {
      active = false;
    };
  }, [labelsTry, listLabels]);

  // La lista que falló por no haber red se vuelve a pedir en cuanto la hay.
  const falloSinRed = useRef(false);
  useEffect(() => {
    if (offline) {
      falloSinRed.current ||= listError || searchError || boxesError;
      return;
    }
    if (!falloSinRed.current) return;
    falloSinRed.current = false;
    if (boxesError) setBoxesTry((n) => n + 1);
    if (searchError) setSearchTry((n) => n + 1);
    if (listError) setListTry((n) => n + 1);
  }, [offline, listError, searchError, boxesError]);

  // Cuántos envíos esperan su hora, para el lateral. Si no se puede saber, sin número.
  useEffect(() => {
    if (offline) return;
    let active = true;
    void listScheduled()
      .then(
        ({ scheduled, nextCursor }) =>
          active && setProgramados({ cuantos: scheduled.length, hayMas: nextCursor !== '' }),
      )
      .catch(() => active && setProgramados(null));
    return () => {
      active = false;
    };
  }, [programadosTry, listTry, offline, listScheduled]);
  const contarProgramados = (): void => setProgramadosTry((n) => n + 1);

  // Alias de la cuenta para el selector «De» del redactor. Best-effort: si falla,
  // queda solo la primaria.
  useEffect(() => {
    let active = true;
    void listAliases()
      .then(({ aliases, primary }) => {
        if (!active) return;
        setPrimaryAddr(primary || user.email);
        setAliasAddrs(aliases.map((a) => a.address));
      })
      .catch(() => undefined);
    return () => {
      active = false;
    };
  }, [aliasesTry, user.email, listAliases]);

  // Buzones compartidos/delegados accesibles (además del propio). Alimentan la
  // sección «Compartidos» del sidebar y el selector «De». Best-effort.
  useEffect(() => {
    let active = true;
    void listSharedMailboxes()
      .then(({ sharedMailboxes: list }) => active && setSharedMailboxes(list))
      .catch(() => undefined);
    return () => {
      active = false;
    };
  }, [sharedTry, listSharedMailboxes]);

  // Opciones «De»: primaria + alias + buzones compartidos/delegados con permiso de
  // envío (send/manage). Dedup preservando el orden; el servidor verifica cada
  // identidad (enviar-como / enviar-en-nombre-de) o responde 403.
  const fromOptions = useMemo(() => {
    const sendable = sharedMailboxes.filter((m) => m.permission !== 'read').map((m) => m.address);
    const all = [primaryAddr, ...aliasAddrs, ...sendable];
    return all.filter((a, i) => Boolean(a) && all.indexOf(a) === i);
  }, [primaryAddr, aliasAddrs, sharedMailboxes]);

  // Quién es uno mismo para el lector: a esas direcciones no se les ofrece «Añadir a
  // Contactos» (la respuesta propia desde Enviados, o la de una cuenta externa).
  const direccionesPropias = useMemo(
    () => [...fromOptions, ...cuentasDelRedactor.map((c) => c.address)],
    [fromOptions, cuentasDelRedactor],
  );

  // Llegada desde el buscador global: /messages/{id} resuelve el correo a su hilo y
  // redirige aquí con `?thread=`. Se lee UNA vez y se quita de la URL, para que un
  // refresco no lo vuelva a abrir encima de lo que se esté leyendo; se abre en
  // cuanto carga la primera lista, que es la que antes deja la selección a cero.
  const hiloPedido = useRef<string | null>(null);
  useEffect(() => {
    const url = new URL(window.location.href);
    hiloPedido.current = url.searchParams.get('thread');
    if (!hiloPedido.current) return;
    url.searchParams.delete('thread');
    window.history.replaceState(null, '', url.toString());
  }, []);

  // Carga la primera página al cambiar de vista (carpeta O etiqueta) o al
  // reintentar. La etiqueta usa su propio endpoint keyset (across carpetas). La
  // vista compartida NO pasa por aquí: la carga selectShared (endpoints ACL-gated).
  // La externa tampoco: la carga el efecto de abajo, del proveedor.
  useEffect(() => {
    if (!viewId || viewKind === 'shared' || viewKind === 'external') return;
    let active = true;
    setLoadingList(true);
    setListError(false);
    setSelectedThreadId(null);
    setSelected(new Set());
    setAnchorIndex(null);
    setFolderCursor('');
    atajoCursor.current = 0; // otra carpeta, otra lista: j empieza por arriba
    const loader =
      viewKind === 'label'
        ? listLabelEmails(viewId, { limit: PAGE_SIZE })
        : listEmails(viewId, { limit: PAGE_SIZE });
    loader
      .then(({ emails: list, nextCursor }) => {
        if (!active) return;
        setEmails(list);
        setFolderCursor(nextCursor);
        if (hiloPedido.current) {
          setSelectedThreadId(hiloPedido.current);
          hiloPedido.current = null;
        }
      })
      .catch(() => {
        if (!active) return;
        setEmails([]);
        setListError(true);
      })
      .finally(() => {
        if (!active) return;
        setLoadingList(false);
        // `sytue:app-ready`: la primera carpeta ya enseña sus correos (o el fallo).
        requestAnimationFrame(() => marcarAppLista());
      });
    return () => {
      active = false;
    };
    // Depende del tipo+id de la vista (primitivos); listTry fuerza el reintento.
  }, [viewKind, viewId, listTry, listEmails, listLabelEmails]);

  // ---- Lo guardado en este dispositivo que necesita leer el buzón ----
  // Al cargar Recibidos y no al quitar una fila: leer el hilo mientras se archiva lo
  // devolvería a la lista antes de que el servicio lo hubiera movido.
  const entradaId = mailboxes.find((m) => m.role === 'inbox')?.id ?? '';
  useEffect(() => {
    if (!enRecibidos || loadingList || listError || offline || fijadas.length === 0) return;
    let vigente = true;
    void fijadasQueFaltan(fijadas, emails, entradaId, listThreadEmails).then((r) => {
      if (!vigente) return;
      if (r.mensajes.length > 0)
        setEmails((prev) => appendUnique(prev, r.mensajes).sort(masReciente));
      if (r.sobran.length > 0) setFijadas(fijadas.filter((h) => !r.sobran.includes(h)));
    });
    return () => {
      vigente = false;
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps -- solo al terminar de cargar
  }, [enRecibidos, loadingList, listTry, offline]);

  const [avisosLeidos, setAvisosLeidos] = useState<AvisoDeRespuesta[]>([]);
  useEffect(() => {
    if (!enRecibidos || loadingList || offline || seguimientos.length === 0) return;
    let vigente = true;
    void sinRespuesta(seguimientos, direccionesPropias, Date.now(), listThreadEmails).then((r) => {
      if (!vigente) return;
      setAvisosLeidos(r.avisos);
      if (r.sobran.length > 0)
        setSeguimientos(seguimientos.filter((x) => !r.sobran.includes(x.hilo)));
    });
    return () => {
      vigente = false;
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps -- al cargar, y al cambiar lo que se sigue
  }, [enRecibidos, loadingList, listTry, offline, seguimientos]);
  // Los que se han quitado o contestado con la lista delante ya no se enseñan.
  const avisosDeRespuesta = avisosLeidos.filter(
    (a) =>
      seguimientos.some((x) => x.hilo === a.hilo && x.desde === a.desde) &&
      !contestado(a, comoMensajes(emails.filter((e) => e.threadId === a.hilo)), direccionesPropias),
  );

  const [recordados, setRecordados] = useState<AvisoDeRecordatorio[]>([]);
  useEffect(() => {
    if (!enRecibidos || loadingList || offline || recordatorios.length === 0) return;
    let vigente = true;
    void recordatoriosPorVer(recordatorios, Date.now(), listThreadEmails).then((r) => {
      if (!vigente) return;
      setRecordados(r.avisos);
      if (r.sobran.length > 0)
        setRecordatorios(recordatorios.filter((x) => !r.sobran.includes(x.hilo)));
    });
    return () => {
      vigente = false;
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps -- al cargar, y al cambiar los puestos
  }, [enRecibidos, loadingList, listTry, offline, recordatorios]);
  const recordatoriosALaVista = recordados.filter((a) =>
    recordatorios.some((r) => r.hilo === a.hilo && r.cuando === a.cuando),
  );

  /** Algo hecho al momento que se puede deshacer desde su aviso. */
  function avisarConDeshacer(title: string, onClick: () => void): void {
    toastRef.current?.notify({
      tone: 'success',
      title,
      action: { label: t('compose.undo'), onClick },
    });
  }

  /** «Recordármelo»: `cuando` null lo quita. La conversación no se mueve de donde está. */
  function recordarHilo(hilo: string, cuando: Date | null): void {
    const antes = guardado.current.recordatorios;
    const previo = antes.find((r) => r.hilo === hilo);
    const nuevos = cuando
      ? ponerRecordatorio(antes, { hilo, cuando: cuando.toISOString() })
      : antes.filter((r) => r.hilo !== hilo);
    if (!nuevos) {
      toastRef.current?.notify({
        tone: 'info',
        title: t('remind.limit', { count: TOPE_RECORDATORIOS }),
      });
      return;
    }
    setRecordatorios(nuevos);
    avisarConDeshacer(
      cuando
        ? t('remind.saved', { date: fullDate(locale, cuando.toISOString()) })
        : t('remind.removed'),
      () => {
        const otros = guardado.current.recordatorios.filter((r) => r.hilo !== hilo);
        setRecordatorios(previo ? [previo, ...otros] : otros);
      },
    );
  }

  /** Pone o quita a un remitente de los importantes de este dispositivo. */
  function alternarRemitenteImportante(de: string): void {
    const nuevos = alternarImportante(importantes, de);
    if (nuevos) setImportantes(nuevos);
    else
      toastRef.current?.notify({
        tone: 'info',
        title: t('vip.limit', { count: TOPE_IMPORTANTES }),
      });
  }

  /** Quita una búsqueda guardada; «Deshacer» la devuelve a su sitio, con su nombre. */
  function quitarGuardada(consulta: string): void {
    const { busquedas: antes, nombresDeBusqueda: nombres } = guardado.current;
    const sin = alternarGuardada(antes, consulta);
    setBusquedas(sin);
    setNombresDeBusqueda(nombrarBusqueda(nombres, sin.guardadas, consulta, ''));
    avisarConDeshacer(t('savedSearch.removed'), () => {
      const ahora = guardado.current;
      const guardadas = ahora.busquedas.guardadas.filter((q) => q !== consulta);
      guardadas.splice(antes.guardadas.indexOf(consulta), 0, consulta);
      setBusquedas({ ...ahora.busquedas, guardadas });
      setNombresDeBusqueda(
        nombrarBusqueda(ahora.nombresDeBusqueda, guardadas, consulta, nombres[consulta] ?? ''),
      );
    });
  }
  function guardarBusquedas(nuevas: typeof busquedas): void {
    const guarda = nuevas.guardadas.length > busquedas.guardadas.length;
    setBusquedas(nuevas);
    if (guarda) toastRef.current?.notify({ tone: 'success', title: t('savedSearch.saved') });
  }

  function fijar(conv: Conversation): void {
    const nuevas = alternarFijada(fijadas, conv.threadId);
    if (nuevas) setFijadas(nuevas);
    else
      toastRef.current?.notify({
        tone: 'info',
        title: t('reader.pinLimit', { count: TOPE_FIJADAS }),
      });
  }

  /** Deja de esperar respuesta en ese hilo; «Deshacer» lo devuelve con su fecha y su plazo. */
  function dejarDeSeguir(hilo: string): void {
    const previo = guardado.current.seguimientos.find((x) => x.hilo === hilo);
    if (!previo) return;
    const otros = () => guardado.current.seguimientos.filter((x) => x.hilo !== hilo);
    setSeguimientos(otros());
    avisarConDeshacer(t('followUp.removed'), () => setSeguimientos([previo, ...otros()]));
  }

  /** «Avisar si no responden»: `dias` null quita el aviso. No envía nada: solo avisa aquí. */
  function seguir(email: EmailSummary, dias: number | null): void {
    if (dias === null) {
      dejarDeSeguir(email.threadId);
      return;
    }
    const otros = seguimientos.filter((x) => x.hilo !== email.threadId);
    if (otros.length >= TOPE_SEGUIMIENTOS) {
      toastRef.current?.notify({
        tone: 'info',
        title: t('followUp.limit', { count: TOPE_SEGUIMIENTOS }),
      });
      return;
    }
    setSeguimientos([{ hilo: email.threadId, desde: email.receivedAt, dias }, ...otros]);
    toastRef.current?.notify({
      tone: 'success',
      title: t('followUp.saved', { date: fullDate(locale, fechaDeAviso(email.receivedAt, dias)) }),
    });
  }

  // Cuántos hay sin leer, en la pestaña: es lo que se mira sin venir a ella.
  const sinLeer = mailboxes.find((m) => m.role === 'inbox')?.unreadEmails ?? 0;
  const tituloBase = useRef<string | null>(null);
  useEffect(() => {
    tituloBase.current ??= document.title;
    document.title = tituloConNoLeidos(tituloBase.current, sinLeer);
  }, [sinLeer]);

  // ---- La vista externa: una carpeta de una cuenta, o un buzón unificado ----

  /** Una página de una carpeta de un buzón unificado, de Sytue o de una cuenta. */
  async function paginaDeFuente(
    fuente: FuenteDeBuzon,
    cursor: string,
    signal?: AbortSignal,
  ): Promise<{ items: EmailSummary[]; cursor: string }> {
    if (fuente.cuenta === CUENTA_SYTUE) {
      const r = await listEmails(fuente.carpeta, {
        limit: PAGE_SIZE,
        ...(cursor ? { cursor } : {}),
      });
      return { items: r.emails, cursor: r.nextCursor };
    }
    const page = await externalApi.messages(
      fuente.cuenta,
      fuente.carpeta,
      cursor,
      signal,
      cuentasRef.current.get(fuente.cuenta)?.address,
    );
    return {
      items: page.items.map((m) => sobreExterno(fuente.cuenta, fuente.carpeta, m)),
      cursor: page.next_cursor ?? '',
    };
  }
  /** Las carpetas del buzón unificado de ese rol, por su cuenta: solo las suyas. */
  function fuentesDe(rol: RolMezclado): FuenteDeBuzon[] {
    return fuentesDeUnificado(arbolRef.current.unificados, rol);
  }

  /**
   * La primera página de una vista externa. Una cuenta abierta sin carpeta (desde
   * el diálogo) devuelve solo su Entrada, que se elige y se carga en otra vuelta.
   * Un buzón unificado pide la primera página de la carpeta de su rol de cada cuenta
   * a la vez y las mezcla por fecha; una que no contesta no tumba las demás, pero se
   * dice.
   */
  async function primeraPaginaExterna(
    vista: VistaExterna,
    signal: AbortSignal,
  ): Promise<PrimeraExterna> {
    if (vista.tipo === 'carpeta') {
      const direccion = cuentasRef.current.get(vista.cuenta)?.address;
      if (!vista.carpeta) {
        const { items } = await externalApi.folders(vista.cuenta, signal, direccion);
        const entrada = items.find((f) => f.role === 'inbox') ?? items[0];
        if (entrada)
          return { emails: [], cursor: '', mezcla: [], caidas: false, entrada: entrada.id };
        return { emails: [], cursor: '', mezcla: [], caidas: false };
      }
      const r = await paginaDeFuente({ cuenta: vista.cuenta, carpeta: vista.carpeta }, '', signal);
      return { emails: r.items, cursor: r.cursor, mezcla: [], caidas: false };
    }
    const fuentes = fuentesDe(vista.rol);
    const paginas = await Promise.allSettled(fuentes.map((f) => paginaDeFuente(f, '', signal)));
    const leidas: FuenteMezcla<EmailSummary>[] = [];
    paginas.forEach((r, i) => {
      const fuente = fuentes[i];
      if (r.status === 'fulfilled' && fuente)
        leidas.push({ clave: fuente.cuenta, cursor: r.value.cursor, pendientes: r.value.items });
    });
    if (fuentes.length > 0 && leidas.length === 0) {
      const primera = paginas[0];
      throw primera?.status === 'rejected' ? primera.reason : new Error('sin carpetas');
    }
    const r = mezclarPorFecha(leidas);
    return {
      emails: r.salida,
      cursor: '',
      mezcla: r.fuentes,
      caidas: leidas.length < fuentes.length,
    };
  }

  /** Lo que cuenta de la vista externa al cargarla, para el error del proveedor. */
  function claveDeError(err: unknown): ExternalMailErrorKey {
    const vista = selectedExternalRef.current;
    const cuenta = vista?.tipo === 'carpeta' ? cuentasRef.current.get(vista.cuenta) : undefined;
    return errorKey(err, cuenta ? isICloudMail(cuenta) : false);
  }
  const selectedExternalRef = useRef(selectedExternal);
  selectedExternalRef.current = selectedExternal;

  // Carga la vista externa al elegirla o al reintentar, como el efecto de arriba.
  useEffect(() => {
    const vista = selectedExternal;
    if (!vista || viewKind !== 'external') return;
    const controller = new AbortController();
    setLoadingList(true);
    setListError(false);
    setExternalError('');
    setMezclaCaida(false);
    setSelectedThreadId(null);
    setSelected(new Set());
    setAnchorIndex(null);
    setFolderCursor('');
    setMezcla([]);
    setMasExternos(false);
    setEmails([]);
    atajoCursor.current = 0; // otra carpeta, otra lista: j empieza por arriba
    primeraPaginaExterna(vista, controller.signal)
      .then((r) => {
        if (controller.signal.aborted) return;
        if (r.entrada !== undefined && vista.tipo === 'carpeta') {
          // Su Entrada: la vista cambia de clave y este efecto vuelve a correr.
          setSelectedExternal({ ...vista, carpeta: r.entrada });
          return;
        }
        setEmails(r.emails);
        setFolderCursor(r.cursor);
        setMezcla(r.mezcla);
        setMezclaCaida(r.caidas);
        setLoadingList(false);
        // `sytue:app-ready` también si la primera vista es externa (la recordada).
        requestAnimationFrame(() => marcarAppLista());
      })
      .catch((err: unknown) => {
        if (controller.signal.aborted) return;
        setEmails([]);
        setListError(true);
        setExternalError(claveDeError(err));
        setLoadingList(false);
        requestAnimationFrame(() => marcarAppLista());
      });
    return () => controller.abort();
    // Por la clave de la vista (primitiva); listTry fuerza el reintento.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [viewKind, viewId, listTry]);

  // El proveedor no avisa de lo que llega: cada 30 s se vuelve a pedir la primera
  // página, solo con la lista en reposo y la pestaña a la vista. Un fallo aquí no
  // pinta nada: la lista que hay sigue valiendo y el siguiente intento lo dirá.
  const reposoRef = useRef(false);
  reposoRef.current =
    !selectedThreadId &&
    selected.size === 0 &&
    !loadingList &&
    !loadingMore &&
    !masExternos &&
    (!compose.open || minimizado) &&
    // Tras un error, no: «Reintentar» es quien vuelve a pedir, y el sondeo dejaría la
    // lista debajo de un aviso viejo (Fyne no reprograma el refresco tras un fallo).
    !listError &&
    externalError === '';
  useEffect(() => {
    if (offline || inSearch || viewKind !== 'external') return;
    let controller: AbortController | null = null;
    const timer = window.setInterval(() => {
      const vista = selectedExternalRef.current;
      if (!vista || document.visibilityState !== 'visible' || !reposoRef.current) return;
      if (vista.tipo === 'carpeta' && !vista.carpeta) return;
      controller?.abort();
      const actual = new AbortController();
      controller = actual;
      const clave = viewIdRef.current;
      primeraPaginaExterna(vista, actual.signal)
        .then((r) => {
          if (actual.signal.aborted || clave !== viewIdRef.current || !reposoRef.current) return;
          setEmails(r.emails);
          setFolderCursor(r.cursor);
          setMezcla(r.mezcla);
          setMezclaCaida(r.caidas);
        })
        .catch(() => undefined);
    }, EXTERNAL_POLL_MS);
    return () => {
      window.clearInterval(timer);
      controller?.abort();
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps -- lee la vista por ref
  }, [offline, inSearch, viewKind, viewId]);

  /**
   * «Cargar más» de un buzón unificado: pide la página siguiente de las carpetas que
   * se quedaron sin pendientes y vuelve a mezclar, hasta que salga algo o no quede
   * nada (con un tope de vueltas: una carpeta que devuelve páginas vacías con cursor
   * no puede dejarla pidiendo para siempre). Una que falla deja de pedirse.
   */
  async function masMezclados(
    rol: RolMezclado,
    fuentes: FuenteMezcla<EmailSummary>[],
  ): Promise<{ salida: EmailSummary[]; fuentes: FuenteMezcla<EmailSummary>[]; caida: boolean }> {
    let actuales = fuentes;
    const salida: EmailSummary[] = [];
    let caida = false;
    for (let vuelta = 0; vuelta < 5; vuelta++) {
      const pedir = porPedir(actuales);
      if (pedir.length > 0) {
        const origenes = fuentesDe(rol);
        const paginas = await Promise.allSettled(
          pedir.map((clave) => {
            const fuente = origenes.find((f) => f.cuenta === clave);
            const cursor = actuales.find((f) => f.clave === clave)?.cursor ?? '';
            return fuente
              ? paginaDeFuente(fuente, cursor)
              : Promise.reject(new Error('sin fuente'));
          }),
        );
        actuales = actuales.map((f) => {
          const i = pedir.indexOf(f.clave);
          const r = paginas[i];
          if (i < 0 || !r) return f;
          if (r.status === 'fulfilled')
            return {
              ...f,
              pendientes: [...f.pendientes, ...r.value.items],
              cursor: r.value.cursor,
            };
          caida = true;
          return { ...f, cursor: '' };
        });
      }
      const r = mezclarPorFecha(actuales);
      actuales = r.fuentes;
      salida.push(...r.salida);
      if (salida.length > 0 || !quedanEnMezcla(actuales)) break;
    }
    return { salida, fuentes: actuales, caida };
  }

  // Búsqueda con debounce de 300ms. La query vacía no consulta (se ve la carpeta).
  useEffect(() => {
    const q = query.trim();
    if (!q) {
      setResults([]);
      setSearching(false);
      setSearchError(false);
      setSearchHasMore(false);
      return;
    }
    let active = true;
    setSearching(true);
    setSearchError(false);
    setSelectedThreadId(null);
    const handle = setTimeout(() => {
      searchEmails(q, { limit: PAGE_SIZE })
        .then(({ emails: list }) => {
          if (!active) return;
          setResults(list);
          setSearchHasMore(list.length === PAGE_SIZE);
        })
        .catch(() => {
          if (!active) return;
          setResults([]);
          setSearchError(true);
          setSearchHasMore(false);
        })
        .finally(() => active && setSearching(false));
    }, 300);
    return () => {
      active = false;
      clearTimeout(handle);
    };
  }, [query, searchTry, searchEmails]);

  // La búsqueda se recuerda cuando lleva un momento quieta y ha encontrado algo: así no
  // se apuntan «fac», «factu» y «factura».
  useEffect(() => {
    if (searching || searchError || results.length === 0 || !query.trim()) return;
    const espera = setTimeout(() => setBusquedas(anotarBusqueda(busquedas, query)), 2000);
    return () => clearTimeout(espera);
    // eslint-disable-next-line react-hooks/exhaustive-deps -- solo al asentarse la búsqueda
  }, [query, searching, searchError, results.length]);

  // Scroll infinito: carga la siguiente página de la carpeta (keyset) o de la
  // búsqueda (offset) y la anexa sin duplicar. No-op si ya se está cargando.
  function handleLoadMore(): void {
    if (inSearch) {
      if (searchLoadingMore || !searchHasMore) return;
      setMasFallido(false);
      setSearchLoadingMore(true);
      searchEmails(query.trim(), { limit: PAGE_SIZE, position: results.length })
        .then(({ emails: more }) => {
          setResults((prev) => appendUnique(prev, more));
          setSearchHasMore(more.length === PAGE_SIZE);
        })
        .catch(() => setMasFallido(true))
        .finally(() => setSearchLoadingMore(false));
      return;
    }
    if (viewKind === 'external' && selectedExternal) {
      if (loadingMore) return;
      const clave = viewId;
      if (selectedExternal.tipo === 'unificado') {
        if (!quedanEnMezcla(mezcla)) return;
        setMasFallido(false);
        setLoadingMore(true);
        void masMezclados(selectedExternal.rol, mezcla)
          .then((r) => {
            if (clave !== viewIdRef.current) return;
            // No contestó ninguna: se queda donde estaba, para poder repetirlo.
            if (r.caida && r.salida.length === 0) {
              setMasFallido(true);
              return;
            }
            setEmails((prev) => appendUnique(prev, r.salida));
            setMezcla(r.fuentes);
            setMasExternos(true);
            if (r.caida) setMezclaCaida(true);
          })
          .catch(() => setMasFallido(true))
          .finally(() => setLoadingMore(false));
        return;
      }
      if (!folderCursor) return;
      const { cuenta, carpeta } = selectedExternal;
      setMasFallido(false);
      setLoadingMore(true);
      void paginaDeFuente({ cuenta, carpeta }, folderCursor)
        .then((r) => {
          if (clave !== viewIdRef.current) return;
          setEmails((prev) => appendUnique(prev, r.items));
          setFolderCursor(r.cursor);
          setMasExternos(true);
        })
        .catch(() => setMasFallido(true))
        .finally(() => setLoadingMore(false));
      return;
    }
    if (viewKind === 'shared') {
      if (loadingMore || !folderCursor || !selectedShared || !sharedInboxId) return;
      setMasFallido(false);
      setLoadingMore(true);
      listSharedEmails(selectedShared.accountId, sharedInboxId, {
        limit: PAGE_SIZE,
        cursor: folderCursor,
      })
        .then(({ emails: more, nextCursor }) => {
          setEmails((prev) => appendUnique(prev, more));
          setFolderCursor(nextCursor);
        })
        .catch(() => setMasFallido(true))
        .finally(() => setLoadingMore(false));
      return;
    }
    if (loadingMore || !folderCursor || !viewId) return;
    setMasFallido(false);
    setLoadingMore(true);
    const loader =
      viewKind === 'label'
        ? listLabelEmails(viewId, { limit: PAGE_SIZE, cursor: folderCursor })
        : listEmails(viewId, { limit: PAGE_SIZE, cursor: folderCursor });
    loader
      .then(({ emails: more, nextCursor }) => {
        // Ordenada: una fijada antigua ya podía estar en la lista antes que esta página.
        setEmails((prev) => appendUnique(prev, more).sort(masReciente));
        setFolderCursor(nextCursor);
      })
      .catch(() => setMasFallido(true))
      .finally(() => setLoadingMore(false));
  }

  // Con un filtro que no deja ver NADA de lo cargado, el centinela del scroll no
  // existe y la lista no pediría más: se pide aquí, página a página, hasta que
  // aparezca algo, se acabe la carpeta o se llegue a TOPE_PAGINAS_FILTRO seguidas.
  // Sin tope, «Destacados» en un buzón enorme sin estrellas se lo traía entero; tras
  // el tope el vacío ofrece «Cargar más», que pide otra tanda.
  const hayMas = inSearch
    ? searchHasMore
    : selectedExternal?.tipo === 'unificado'
      ? quedanEnMezcla(mezcla)
      : Boolean(folderCursor);
  const cargandoMas = inSearch ? searchLoadingMore : loadingMore;
  const cargandoLista = inSearch ? searching : cargandoVista;
  const [paginasFiltro, setPaginasFiltro] = useState(0);
  useEffect(() => {
    setPaginasFiltro(0);
    setMasFallido(false);
  }, [filtro, categoria, viewKind, viewId, query, listTry, searchTry, ambito]);
  // Con filtro o sin él: «Social» en el teléfono decía que no había nada con el correo en la
  // segunda página, y archivar la primera entera, que ya estabas al día.
  const filtroSinNada = conversations.length === 0 && hayMas && !masFallido && !cargandoLista;
  const pocasFiltradas =
    (filtro !== 'todas' || ambito !== null || aplicarCategoriaMovil) &&
    conversations.length < POCOS_RESULTADOS;
  const pasoFiltro = pasoDelFiltroVacio({ filtroSinNada, cargandoMas, paginas: paginasFiltro });
  useEffect(() => {
    // Con tres filas el final de la lista está siempre a la vista: sin tope, tres destacados en
    // un buzón enorme se traían la carpeta entera, y una búsqueda acotada, todo lo encontrado.
    if (pasoFiltro === 'reiniciar' && !pocasFiltradas) setPaginasFiltro(0);
    if (pasoFiltro !== 'pedir') return;
    setPaginasFiltro((n) => n + 1);
    handleLoadMore();
    // eslint-disable-next-line react-hooks/exhaustive-deps -- handleLoadMore cambia en cada render
  }, [filtroSinNada, cargandoMas, paginasFiltro]);
  const filtroEnTope = pasoFiltro === 'tope';
  /** La página siguiente al llegar al final de la lista, sin que nadie la pida. */
  function pedirMasSolo(): void {
    if (masFallido || (pocasFiltradas && paginasFiltro >= TOPE_PAGINAS_FILTRO)) return;
    if (pocasFiltradas && !cargandoMas) setPaginasFiltro((n) => n + 1);
    handleLoadMore();
  }

  function handleSelectConversation(conv: Conversation): void {
    // En Borradores, seleccionar una fila reabre el compositor (no el lector) con
    // el contenido del borrador para seguir editándolo o enviarlo. En «Todos los
    // borradores», el de Sytue también; el de una cuenta se lee. Un resultado de
    // búsqueda siempre se lee.
    if (abreRedactor(selectedExternal, selectedMailbox?.role, conv.latest.id, inSearch)) {
      void openDraft(conv.latest);
      return;
    }
    // Vista compartida/delegada: solo lectura. Abre el hilo SIN marcar leído (no se
    // muta el estado del buzón compartido desde aquí). Igual uno de una cuenta POP3.
    if (readOnly || sinAcciones(conv.latest.id)) {
      setSelectedThreadId(conv.threadId);
      return;
    }
    setSelectedThreadId(conv.threadId);
    // Qué estaba sin leer AL ABRIR: por ahí empieza el lector, y un momento después ya
    // está todo marcado.
    setSinLeerAlAbrir(new Set(conv.messages.filter((m) => !m.keywords.$seen).map((m) => m.id)));
    if (marcarLeido === 'abrir') marcarHiloLeido(conv);
    setPorLeer(marcarLeido === 'espera' ? conv : null);
  }

  // Marca el hilo entero como leído (Gmail): solo los no leídos, en una sola llamada en
  // lote (no N).
  function marcarHiloLeido(conv: Conversation): void {
    const unread = conv.messages.filter((m) => !m.keywords.$seen);
    if (unread.length > 0) {
      unread.forEach((m) => patchEmail(m.id, setKeyword('$seen', true)));
      void marcarEnServidor(
        unread.map((m) => m.id),
        '$seen',
        true,
      )
        // Y SE REFRESCAN LOS CONTADORES. El parche de arriba es optimista y solo
        // toca la lista visible; el número rojo del lateral sale de
        // `listMailboxes`, así que sin esto se quedaba con el valor viejo hasta
        // recargar la página. Se pedían al MOVER correo y no al LEERLO, que es
        // justo lo que más se hace.
        .then(refrescarContadores)
        .catch(() => undefined);
    }
  }

  // «Tras 3 segundos»: el reloj es de ESTA conversación y de estar mirándola. Cerrarla,
  // pasar a otra o dejar de ver la app lo para sin marcar nada.
  const [porLeer, setPorLeer] = useState<Conversation | null>(null);
  const [sinLeerAlAbrir, setSinLeerAlAbrir] = useState<ReadonlySet<string>>(() => new Set());
  const marcarHiloRef = useRef(marcarHiloLeido);
  marcarHiloRef.current = marcarHiloLeido;
  useEffect(() => {
    if (!porLeer || porLeer.threadId !== selectedThreadId) return;
    const parar = (): void => {
      if (document.hidden) setPorLeer(null);
    };
    const reloj = setTimeout(() => marcarHiloRef.current(porLeer), ESPERA_PARA_LEIDO);
    document.addEventListener('visibilitychange', parar);
    return () => {
      clearTimeout(reloj);
      document.removeEventListener('visibilitychange', parar);
    };
  }, [porLeer, selectedThreadId]);

  /** La acción de un mensaje externo en su proveedor, con la dirección que se espera. */
  function accionExterna(
    origen: OrigenExterno,
    accion: 'read' | 'unread' | 'flag' | 'unflag' | 'trash' | 'move',
    destino?: string,
  ): Promise<void> {
    return externalApi.action(
      origen.cuenta,
      origen.carpeta,
      origen.id,
      accion,
      destino,
      cuentasRef.current.get(origen.cuenta)?.address ?? '',
    );
  }

  /** Lee un mensaje externo de su proveedor para el lector: cuerpo y adjuntos. */
  function leerExterno(origen: OrigenExterno): Promise<CuerpoExterno> {
    return externalApi
      .message(
        origen.cuenta,
        origen.carpeta,
        origen.id,
        undefined,
        cuentasRef.current.get(origen.cuenta)?.address,
      )
      .then((m) => ({ text: m.text ?? '', html: m.html ?? '', adjuntos: m.attachments ?? [] }));
  }

  /**
   * Pone o quita «leído» o «destacado» en el servidor de cada mensaje: los de Sytue
   * en UNA llamada en lote; los de una cuenta externa, uno a uno en su proveedor (no
   * hay lote). En un buzón unificado van mezclados.
   */
  async function marcarEnServidor(
    ids: string[],
    key: '$seen' | '$flagged',
    value: boolean,
  ): Promise<{ propios: boolean; externos: boolean }> {
    const propios = ids.filter((id) => !origenExterno(id));
    const externos = ids.map(origenExterno).filter((o): o is OrigenExterno => o !== null);
    const accion = key === '$seen' ? (value ? 'read' : 'unread') : value ? 'flag' : 'unflag';
    await Promise.all([
      propios.length > 0 ? batchSetFlag(propios, key, value) : undefined,
      ...externos.map((o) => accionExterna(o, accion)),
    ]);
    return { propios: propios.length > 0, externos: externos.length > 0 };
  }
  /** Los contadores del lateral de quien cambió: las carpetas de Sytue, el resumen externo. */
  function refrescarContadores({
    propios,
    externos,
  }: {
    propios: boolean;
    externos: boolean;
  }): void {
    if (propios) refreshMailboxCounts();
    if (externos) external.settle();
  }

  // Reabre un borrador con su contenido completo (readDraft baja el .eml y extrae
  // To/Cc/Asunto/cuerpo). Si no se puede leer NO se abre: con el extracto y el id del
  // borrador, el autoguardado escribiría el extracto encima del bueno.
  async function openDraft(email: EmailSummary): Promise<void> {
    // Antes de leerlo: el que está minimizado puede ser este mismo borrador.
    if (!(await dejarSitio())) return;
    void readDraft(email.id)
      .then((d) => abrirRedactor({ open: true, draftId: email.id, draft: comoBorrador(d) }))
      .catch((error: unknown) =>
        avisarFallo(error, {
          tone: 'danger',
          title: t('compose.draftOpenFailed'),
          description: t('compose.draftOpenFailedBody'),
          action: { label: t('common.retry'), onClick: () => void openDraft(email) },
        }),
      );
  }

  // Deshacer envío: saca el diferido de la cola dentro de su ventana y reabre el
  // compositor con el contenido justo enviado (`reopen`, del propio ComposeModal).
  // Si el worker ya lo liberó (salió), avisa. El toast con «Deshacer» lo dispara
  // ComposeModal; este handler ejecuta la acción.
  //
  // Con la bóveda, cancelar devuelve el mensaje ENTERO a Borradores (el núcleo lo
  // saca de «Programados» y dice cuál es: `draftId`), así que se reabre ESE borrador,
  // con su formato y sus adjuntos, y lo que se escriba después lo actualiza. Reabrir
  // la instantánea de texto dejaba dos borradores y un redactor sin los adjuntos:
  // volver a enviar salía sin ellos. Sin la bóveda el servicio no guarda lo cancelado
  // y la instantánea es lo único que hay. Si el borrador no se puede leer, también.
  function handleUndoSend(outboundId: string, reopen: ComposeDraft): void {
    void cancelScheduled(outboundId)
      .then(({ canceled, draftId }) => {
        anularRespondido(outboundId, canceled);
        if (canceled) {
          if (draftId) {
            // Deshacer y volver a enviar sigue siendo contestar a ese correo y desde el mismo «De».
            const extra: Partial<ComposeDraft> = {
              ...(reopen.answers ? { answers: reopen.answers } : {}),
              ...(reopen.from ? { from: reopen.from } : {}),
            };
            void readDraft(draftId)
              .then((d) =>
                abrirRedactor({ open: true, draftId, draft: { ...comoBorrador(d), ...extra } }),
              )
              .catch(() => abrirRedactor({ open: true, draft: reopen }));
          } else {
            abrirRedactor({ open: true, draft: reopen });
          }
          toastRef.current?.notify({ tone: 'success', title: t('undo.done') });
        } else {
          toastRef.current?.notify({ tone: 'danger', title: t('error.undoSend') });
        }
      })
      .catch(() =>
        toastRef.current?.notify({
          tone: 'danger',
          title: t('error.undoSendGone'),
        }),
      );
  }

  // ---- Respondido ($answered) ----
  // Contestar desde Sytue marca el original `\Answered`, el flag que leen Thunderbird
  // o el iPhone, y la fila enseña la flecha. Solo cuando el envío SALE: durante la
  // ventana de deshacer el correo sigue en la cola y puede no salir nunca. Si la
  // pestaña se cierra dentro de la ventana, el correo sale igual y la marca no se
  // pone: se pierde un adorno, no un dato.
  const retenidas = useMemo(() => respuestasRetenidas(), []);
  useEffect(() => () => retenidas.parar(), [retenidas]);

  function ponerRespondido(id: string, value: boolean): void {
    const poner = (v: boolean) =>
      patchEmail(id, (e) => ({ ...e, keywords: { ...e.keywords, $answered: v } }));
    poner(value);
    void batchSetFlag([id], '$answered', value).catch(() => poner(!value));
  }

  function handleAnswered(id: string, outboundId: string | undefined, segundos: number): void {
    // Lo de una cuenta externa se contesta por su proveedor, que lleva sus marcas.
    if (origenExterno(id)) return;
    // Ya estaba respondido (se contesta por segunda vez): nada que poner, y deshacer
    // este envío no puede quitar la marca del anterior.
    if ([...emails, ...results].some((e) => e.id === id && e.keywords.$answered)) return;
    retenidas.retener(outboundId, id, segundos, () => ponerRespondido(id, true));
  }

  /** Al deshacer: si el envío no salió, el original vuelve a no estar respondido. */
  function anularRespondido(outboundId: string, cancelado: boolean): void {
    const quitar = retenidas.anular(outboundId, cancelado);
    if (quitar) ponerRespondido(quitar, false);
  }

  // Un borrador guardado/actualizado o enviado cambia la carpeta Borradores:
  // recarga la lista visible (sin tocar la selección de carpeta).
  function refreshList(): void {
    setListTry((n) => n + 1);
  }
  // Lo mismo desde el redactor. Minimizado se guarda solo mientras se lee otra cosa, y
  // `refreshList` cerraría esa conversación.
  function trasGuardarBorrador(): void {
    if (redactorRef.current.minimizado) void recargarListaEnSitio().catch(() => undefined);
    else refreshList();
  }

  // Recarga los contadores de carpeta (no-leídos del sidebar) tras mover correo
  // (spam/archivar/papelera/…). No toca la selección ni recarga la lista visible.
  function refreshMailboxCounts(): void {
    void listMailboxes()
      .then(({ mailboxes: boxes }) => setMailboxes(sortMailboxes(locale, boxes)))
      .catch(() => undefined);
  }

  // ---- Tirar para actualizar ----
  // Sin nadie que absorba `sytue:refresh` (el evento de `usePullToRefresh` del
  // shell), el gesto recargaba la página entera: se rehacía la isla —buzones,
  // cuentas externas, cuota— y se perdía la conversación abierta. Aquí se pide otra
  // vez la primera página de la vista actual SIN pasar por `listTry`, que vacía la
  // selección, y se refrescan los contadores del lateral y la cuota. Es la pareja de
  // `ui.RefrescarAlTirar` en Fyne y de la recarga en sitio de Contacts.
  const [cuotaTry, setCuotaTry] = useState(0);
  // Lo que enseña la lista en la última pintada, para fusionar lo que vuelve tarde.
  const listaRef = useRef({ emails, cursor: folderCursor, results });
  listaRef.current = { emails, cursor: folderCursor, results };

  /** La primera página de la vista de ahora, fusionada con lo ya bajado. */
  async function recargarListaEnSitio(): Promise<void> {
    const clave = viewIdRef.current;
    const vigente = (): boolean => clave === viewIdRef.current;
    if (inSearch) {
      // Con más de una página de resultados bajada, la búsqueda (por posición) no
      // tiene un borde fiable con el que fusionar: se deja como está.
      if (listaRef.current.results.length > PAGE_SIZE) return;
      const q = query.trim();
      const { emails: list } = await searchEmails(q, { limit: PAGE_SIZE });
      if (q !== query.trim() || !vigente()) return;
      setResults(list);
      setSearchHasMore(list.length === PAGE_SIZE);
      return;
    }
    if (viewKind === 'external') {
      const vista = selectedExternalRef.current;
      if (!vista || (vista.tipo === 'carpeta' && !vista.carpeta)) return;
      // Un buzón unificado con más páginas mezcladas no tiene un cursor que conservar.
      if (vista.tipo === 'unificado' && masExternos) return;
      const r = await primeraPaginaExterna(vista, new AbortController().signal);
      if (!vigente() || r.entrada !== undefined) return;
      if (vista.tipo === 'unificado') {
        setEmails(r.emails);
        setMezcla(r.mezcla);
        setMezclaCaida(r.caidas);
        return;
      }
      const f = fusionarPrimeraPagina(listaRef.current, { emails: r.emails, cursor: r.cursor });
      setEmails(f.emails);
      setFolderCursor(f.cursor);
      return;
    }
    if (!viewId) return;
    const pagina =
      viewKind === 'shared'
        ? selectedShared
          ? listSharedEmails(selectedShared.accountId, viewId, { limit: PAGE_SIZE })
          : null
        : viewKind === 'label'
          ? listLabelEmails(viewId, { limit: PAGE_SIZE })
          : listEmails(viewId, { limit: PAGE_SIZE });
    if (!pagina) return;
    const { emails: list, nextCursor } = await pagina;
    if (!vigente()) return;
    const f = fusionarPrimeraPagina(listaRef.current, { emails: list, cursor: nextCursor });
    setEmails(f.emails);
    setFolderCursor(f.cursor);
  }

  // Sin conexión no se absorbe: la recarga en sitio fallaría, y la de la página la
  // sirve la caché offline. Con la lista o los buzones en error, el gesto es su
  // «Reintentar» (no hay conversación abierta que conservar).
  const alRefrescar = useUltimo((ev: Event) => {
    if (offline) return;
    ev.preventDefault();
    if (boxesError) {
      setBoxesTry((n) => n + 1);
      return;
    }
    // El mismo camino que el «Reintentar» de la lista: la búsqueda tiene su propio
    // error y su reintento, y el compartido no pasa por `listTry` (lo carga
    // `selectShared`); por ahí el gesto no hacía nada o dejaba el aviso pintado.
    if (inSearch ? searchError : listError) {
      if (inSearch) setSearchTry((n) => n + 1);
      else if (selectedShared) selectShared(selectedShared);
      else setListTry((n) => n + 1);
      return;
    }
    setLabelsTry((n) => n + 1);
    setCuotaTry((n) => n + 1);
    external.retry();
    // Un fallo aquí no pinta nada: la lista que hay sigue valiendo, como en el sondeo.
    const detalle = (ev as CustomEvent<{ esperar?: (p: Promise<unknown>) => void } | null>).detail;
    detalle?.esperar?.(
      Promise.allSettled([
        recargarListaEnSitio(),
        listMailboxes().then(({ mailboxes: boxes }) => setMailboxes(sortMailboxes(locale, boxes))),
      ]),
    );
  });
  useEffect(() => {
    const oyente = (ev: Event) => alRefrescar.current(ev);
    window.addEventListener('sytue:refresh', oyente);
    return () => window.removeEventListener('sytue:refresh', oyente);
  }, [alRefrescar]);

  // Selecciona un buzón compartido/delegado: carga sus carpetas (ACL-gated en el
  // servicio), localiza su Recibidos y lista sus mensajes. Vista de solo lectura
  // (el triaje y el refresco en vivo se omiten); responder/redactar usan su
  // dirección si hay permiso de envío.
  // Llegar desde el aviso de una petición abre ese buzón, donde está su franja.
  const avisoAbierto = useRef(false);
  useEffect(() => {
    if (avisoAbierto.current || !buzonDelAviso) return;
    const sm = sharedMailboxes.find((m) => m.accountId === buzonDelAviso);
    if (!sm) return;
    avisoAbierto.current = true;
    selectShared(sm);
    // eslint-disable-next-line react-hooks/exhaustive-deps -- solo al llegar la lista
  }, [sharedMailboxes, buzonDelAviso]);

  function selectShared(sm: SharedMailbox): void {
    setAjustesOpen(false);
    setSelectedShared(sm);
    setSelectedExternal(null);
    setSelectedMailbox(null);
    setSelectedLabel(null);
    setQuery('');
    setSelectedThreadId(null);
    clearSelection();
    atajoCursor.current = 0; // otro buzón, otra lista: j empieza por arriba
    setEmails([]);
    setSharedInboxId(null);
    setFolderCursor('');
    setLoadingList(true);
    setListError(false);
    void listSharedFolders(sm.accountId)
      .then(({ mailboxes: boxes }) => {
        const inbox = boxes.find((m) => m.role === 'inbox') ?? boxes[0];
        if (!inbox) throw new Error('sin carpetas');
        setSharedInboxId(inbox.id);
        return listSharedEmails(sm.accountId, inbox.id, { limit: PAGE_SIZE });
      })
      .then(({ emails: list, nextCursor }) => {
        setEmails(list);
        setFolderCursor(nextCursor);
      })
      .catch(() => setListError(true))
      .finally(() => setLoadingList(false));
  }

  // Vuelve a la vista propia (carpeta/etiqueta) desde un buzón compartido.
  function leaveShared(): void {
    setSelectedShared(null);
    setSharedInboxId(null);
  }

  // Las carpetas cambiaron (alta, renombrado o borrado): se recargan para que el
  // lateral cuente la verdad. El diálogo NO se cierra —es un gestor, y lo normal
  // es encadenar varios cambios—, así que la confirmación es verlo aplicado ahí
  // detrás más el aviso del propio diálogo.
  //
  // Si la carpeta abierta ya no existe, se sale de ella: quedarse mirando la
  // lista de algo borrado es peor que volver a Recibidos.
  function handleFoldersChanged(): void {
    void listMailboxes()
      .then(({ mailboxes: boxes }) => {
        const sorted = sortMailboxes(locale, boxes);
        setMailboxes(sorted);
        if (selectedMailbox && !sorted.some((m) => m.id === selectedMailbox.id)) {
          setSelectedMailbox(sorted.find((m) => m.role === 'inbox') ?? sorted[0] ?? null);
          setSelectedThreadId(null);
        }
      })
      .catch(() => undefined);
  }

  /**
   * Empieza un mensaje: nuevo, respuesta o reenvío. Aquí entra «Copia para mí», y solo
   * aquí: un borrador, un envío deshecho o «usar como nuevo» ya traen sus destinatarios.
   */
  function empezarMensaje(draft: ComposeDraft, driveAttachments?: { name: string; url: string }[]) {
    const externa = [...cuentasExternas.values()].find(
      (c) => valorExterno(c.instance_id) === draft.from,
    );
    const propia = externa?.address ?? draft.from ?? primaryAddr;
    const { to = '', cc = '', bcc = '' } = draft;
    const con = conCopiaParaMi(to, cc, bcc, propia, copiaParaMi);
    const puesta = con.cc !== cc || con.cco !== bcc;
    abrirRedactor({
      open: true,
      draft: puesta ? { ...draft, cc: con.cc, bcc: con.cco, copiaPropia: propia } : draft,
      ...(driveAttachments ? { driveAttachments } : {}),
    });
  }

  // Abre el redactor. En un buzón compartido/delegado con permiso de envío,
  // preselecciona esa dirección como «De» (enviar-como / en-nombre-de); el
  // servidor la verifica server-side.
  function openCompose(): void {
    abrirRedactorPara();
  }

  // `to`: la dirección de un enlace `mailto:` del cuerpo de un correo, que se escribe
  // desde Sytue y no desde el programa de correo del sistema.
  function abrirRedactorPara(to?: string): void {
    const para: ComposeDraft = to ? { to } : {};
    // Con la carpeta de una cuenta a la vista, se escribe desde esa cuenta: es su
    // «De», que el redactor envía por su proveedor.
    const cuenta =
      selectedExternal?.tipo === 'carpeta'
        ? cuentasExternas.get(selectedExternal.cuenta)
        : undefined;
    if (cuenta?.capabilities.send) {
      empezarMensaje({ ...para, from: valorExterno(cuenta.instance_id) });
      return;
    }
    if (selectedShared && selectedShared.permission !== 'read') {
      empezarMensaje({ ...para, from: selectedShared.address });
      return;
    }
    empezarMensaje(para);
  }

  // Llegada desde Drive: «Adjuntar a un correo» (intent attach-drive-to-mail).
  // El Hub compone `…/?action=compose&attach_drive=<id>&…` y aquí se materializa
  // abriendo el compositor con esos ficheros ya puestos.
  //
  // SOLO UNA VEZ, y limpiando la query después: sin eso, cualquier re-render
  // —o un refresco de la página— volvería a abrir el compositor encima de lo que
  // la persona estuviera escribiendo.
  //
  // Los ids se resuelven a nombre+enlace en el BFF antes de abrir. Si no se
  // resuelve ninguno (ids inventados, ficheros borrados, sin permiso), NO se abre
  // el compositor vacío fingiendo que funcionó: se dice que no se pudo.
  const intentAtendido = useRef(false);
  const empezarRef = useUltimo(empezarMensaje);
  useEffect(() => {
    if (intentAtendido.current) return;
    const p = new URLSearchParams(window.location.search);
    if (p.get('action') !== 'compose') return;
    const ids = p.getAll('attach_drive').filter(Boolean);
    intentAtendido.current = true;

    const limpiar = (): void => {
      const url = new URL(window.location.href);
      for (const k of ['action', 'attach_drive', 'to', 'subject', 'body'])
        url.searchParams.delete(k);
      window.history.replaceState(null, '', url.toString());
    };
    const draft: ComposeDraft = {
      ...(p.get('to') ? { to: p.get('to') as string } : {}),
      ...(p.get('subject') ? { subject: p.get('subject') as string } : {}),
      // El texto de un correo que otra app deja escrito (el ERP pide así una
      // factura a un proveedor): llega como texto plano y la persona lo revisa.
      ...(p.get('body') ? { body: p.get('body') as string } : {}),
    };

    if (ids.length === 0) {
      empezarRef.current(draft);
      limpiar();
      return;
    }
    const q = new URLSearchParams();
    for (const id of ids) q.append('id', id);
    void fetch(`/api/drive-files?${q.toString()}`, { credentials: 'include' })
      .then((res) => (res.ok ? res.json() : null))
      .then((body: { items?: { name: string; link?: string }[] } | null) => {
        const adjuntos = (body?.items ?? [])
          .filter((i): i is { name: string; link: string } => Boolean(i.link))
          .map((i) => ({ name: i.name, url: i.link }));
        if (adjuntos.length === 0) {
          toastRef.current?.notify({ tone: 'danger', title: t('compose.driveIntentFailed') });
          return;
        }
        empezarRef.current(draft, adjuntos);
      })
      .catch(() =>
        toastRef.current?.notify({ tone: 'danger', title: t('compose.driveIntentFailed') }),
      )
      .finally(limpiar);
  }, [t, empezarRef]);

  function handleReply(
    email: EmailSummary,
    mode: ReplyMode,
    bodyText?: string,
    prefix?: string,
  ): void {
    const conPrefijo = (draft: ComposeDraft): ComposeDraft => {
      const p = prefix?.trim();
      if (!p) return draft;
      return { ...draft, body: draft.body ? `${p}\n\n${draft.body}` : p };
    };
    // Lo de una cuenta externa se contesta desde ella, que es a quien escribieron.
    const origen = origenExterno(email.id);
    const cuenta = origen ? cuentasExternas.get(origen.cuenta) : undefined;
    if (cuenta?.capabilities.send) {
      const draft = conPrefijo(buildReplyDraft(t, locale, email, mode, cuenta.address, bodyText));
      empezarMensaje({ ...draft, from: valorExterno(cuenta.instance_id) });
      return;
    }
    const draft = conPrefijo(buildReplyDraft(t, locale, email, mode, user.email, bodyText));
    if (selectedShared && selectedShared.permission !== 'read') draft.from = selectedShared.address;
    // El original de un buzón compartido es de otra cuenta: la marca en lote solo
    // toca las propias (filtro owner) y la flecha saldría aquí sin llegar al servidor.
    if (selectedShared) delete draft.answers;
    empezarMensaje(draft);
  }

  async function handleQuickReply(
    email: EmailSummary,
    mode: 'reply' | 'replyAll',
    replyText: string,
    bodyText?: string,
  ): Promise<boolean> {
    const origen = origenExterno(email.id);
    const cuenta = origen ? cuentasExternas.get(origen.cuenta) : undefined;
    const base = buildReplyDraft(
      t,
      locale,
      email,
      mode,
      cuenta?.capabilities.send ? cuenta.address : user.email,
      bodyText,
    );
    const fromAddr =
      selectedShared && selectedShared.permission !== 'read' ? selectedShared.address : undefined;
    const suFirma = firmaPara(firmas, fromAddr ?? primaryAddr, signature).trim();
    const firma = suFirma ? `\n\n-- \n${suFirma}` : '';
    const cuerpoTexto = `${replyText.trim()}${firma}${base.body ? `\n\n${base.body}` : ''}`;
    const to = parseAddresses(base.to ?? '');
    const cc = parseAddresses(base.cc ?? '');
    if (to.length === 0) {
      handleReply(email, mode, bodyText, replyText);
      return false;
    }
    if (!cuenta && !(await aceptaFuera([...to, ...cc].map((a) => a.email)))) return false;
    try {
      if (cuenta?.capabilities.send) {
        const r = await enviarPorCuenta(externalApi, cuenta, {
          to,
          cc,
          bcc: [],
          subject: base.subject ?? '',
          text: cuerpoTexto,
          html: textToHtml(cuerpoTexto),
          files: [],
        });
        if (r.tipo !== 'enviado') {
          toastRef.current?.notify(
            r.clave === 'externalMail.sendUnknown'
              ? { tone: 'warning', title: t(r.clave) }
              : { tone: 'danger', title: t('compose.sendFailed'), description: t(r.clave) },
          );
          return false;
        }
        toastRef.current?.notify(
          r.copiaGuardada
            ? { tone: 'success', title: t('externalMail.sent') }
            : { tone: 'warning', title: t('externalMail.sentNoCopy') },
        );
        refreshList();
        return true;
      }
      const undoSecs = undoSend ?? DEFAULT_UNDO_SEND;
      const res = await sendEmail({
        to,
        ...(cc.length ? { cc } : {}),
        subject: base.subject ?? '',
        textBody: cuerpoTexto,
        htmlBody: textToHtml(cuerpoTexto),
        draftMailboxId: draftsMailboxId ?? '',
        ...(fromAddr ? { from: fromAddr } : {}),
        ...(undoSecs > 0 ? { undoSeconds: undoSecs } : {}),
      });
      const outboundId = res.id;
      const reopen: ComposeDraft = {
        ...base,
        body: cuerpoTexto,
        htmlBody: textToHtml(cuerpoTexto),
        ...(fromAddr ? { from: fromAddr } : {}),
      };
      if (base.answers && !selectedShared) {
        handleAnswered(base.answers, outboundId, undoSecs);
      }
      if (outboundId && undoSecs > 0) {
        toastRef.current?.notify({
          tone: 'success',
          title: t('compose.sent'),
          duration: undoSecs * 1000,
          action: {
            label: t('compose.undo'),
            onClick: () => handleUndoSend(outboundId, reopen),
          },
        });
      } else {
        toastRef.current?.notify({ tone: 'success', title: t('compose.sent') });
      }
      refreshList();
      if (selectedThreadId && !selectedThreadId.startsWith('msg:') && !selectedShared) {
        void listThreadEmails(selectedThreadId)
          .then(({ emails: msgs, muted, snoozedUntil }) => {
            if (msgs.length > 0) {
              setFullThread({
                id: selectedThreadId,
                messages: msgs,
                muted: muted === true,
                snoozedUntil: snoozedUntil ?? null,
              });
            }
          })
          .catch(() => undefined);
      }
      return true;
    } catch (error: unknown) {
      avisarFallo(error, { tone: 'danger', title: t('compose.sendFailed') });
      return false;
    }
  }

  // ---- Destinatarios de fuera ----
  // Se enseñan los dominios de fuera de la organización a los que se escribe por primera
  // vez desde este dispositivo, y se sigue solo si la persona lo confirma.
  const [preguntaFuera, setPreguntaFuera] = useState<{
    dominios: string[];
    responder: (sigue: boolean) => void;
  } | null>(null);
  async function aceptaFuera(correos: string[]): Promise<boolean> {
    const dominios = dominiosDeFuera(correos, fromOptions, dominiosVistos);
    if (dominios.length === 0) return true;
    const sigue = await new Promise<boolean>((responder) =>
      setPreguntaFuera({ dominios, responder }),
    );
    setPreguntaFuera(null);
    if (sigue) setDominiosVistos([...dominios, ...dominiosVistos]);
    return sigue;
  }

  // «Reenviar como adjunto»: el mensaje entero, con sus cabeceras y sus adjuntos. Como
  // `octet-stream`: una parte `message/rfc822` no puede ir en base64 (RFC 2046 §5.2.1).
  function reenviarComoAdjunto(email: EmailSummary, eml: Uint8Array): void {
    const asunto = email.subject || t('common.noSubject');
    // Un nombre de fichero en cualquier sistema: sin barras, dos puntos ni controles.
    const nombre = `${asunto.replace(/[\\/:*?"<>|\p{Cc}]+/gu, ' ').trim()}.eml`;
    void fileToAttachment(new File([eml as BlobPart], nombre)).then((adjunto) => {
      eml.fill(0); // es correo descifrado: lo que viaja ya está copiado
      empezarMensaje({
        subject: /^fwd?:/i.test(asunto) ? asunto : `Fwd: ${asunto}`,
        attachments: [{ ...adjunto, type: 'application/octet-stream' }],
      });
    });
  }

  // «Usar como nuevo»: lo mismo que se envió, en un correo aparte. Sin `draftId`, que
  // guardaría encima del original.
  function usarComoNuevo(email: EmailSummary): void {
    void readDraft(email.id)
      .then((d) => abrirRedactor({ open: true, draft: comoBorrador(d) }))
      .catch((error: unknown) =>
        avisarFallo(error, { tone: 'danger', title: t('reader.previewFailed') }),
      );
  }

  // Darse de baja de una lista escribiéndole, con el buzón en la bóveda. Solo se llega
  // aquí desde el botón del diálogo que enseña a quién se escribe y desde qué dirección.
  const bajas = {
    desde: (email: EmailSummary): string => {
      const suyas = new Set([...email.to, ...email.cc].map((a) => a.email.toLowerCase()));
      return fromOptions.find((a) => suyas.has(a.toLowerCase())) ?? primaryAddr;
    },
    escribir: async (baja: Baja, desde: string): Promise<void> => {
      const texto = baja.subject || 'unsubscribe';
      await sendEmail({
        to: [{ email: baja.mailto ?? '' }],
        subject: texto,
        textBody: texto,
        draftMailboxId: draftsMailboxId ?? '',
        ...(desde !== primaryAddr ? { from: desde } : {}),
      });
      refreshMailboxCounts();
    },
  };

  // ---- Multiselección ----
  function clearSelection(): void {
    setSelected(new Set());
    setAnchorIndex(null);
  }

  // Alterna la selección de un hilo. shift-click selecciona el RANGO (en el orden
  // visible) desde el ancla hasta el índice actual; un clic normal (re)fija el ancla.
  function toggleSelect(threadId: string, index: number, shift: boolean): void {
    setSelected((prev) => {
      const next = new Set(prev);
      if (shift && anchorIndex !== null) {
        const [lo, hi] = anchorIndex < index ? [anchorIndex, index] : [index, anchorIndex];
        for (let i = lo; i <= hi; i++) {
          // `id`, no `t`: `t` es la función de traducción del componente y
          // ensombrecerla aquí rompería la traducción sin que el tipo se queje.
          const id = conversations[i]?.threadId;
          if (id) next.add(id);
        }
      } else if (next.has(threadId)) {
        next.delete(threadId);
      } else {
        next.add(threadId);
      }
      return next;
    });
    if (!shift) setAnchorIndex(index);
  }

  // «Seleccionar todo»: si ya están todas, deselecciona; si no, selecciona todas
  // las conversaciones VISIBLES.
  function toggleSelectAll(): void {
    const ids = conversations.map((c) => c.threadId);
    const allOn = ids.length > 0 && ids.every((id) => selected.has(id));
    setSelected(allOn ? new Set() : new Set(ids));
    setAnchorIndex(null);
  }
  /** El menú de «Seleccionar…»: estas en lugar de las que hubiera. */
  function seleccionarHilos(ids: readonly string[]): void {
    setSelected(new Set(ids));
    setAnchorIndex(null);
  }

  // ---- Triaje (estrella / no leído / archivar / papelera / mover) ----
  // Optimista sobre las dos listas visibles (carpeta y resultados). El triaje de
  // una conversación opera sobre TODOS sus mensajes (Gmail): así la fila refleja
  // un estado coherente y archivar/mover retira el hilo completo. Si el servidor
  // rechaza, se revierte y se avisa con un toast (ToastBridge: el provider vive
  // dentro de la shell).
  const toastRef = useRef<ToastApi | null>(null);
  /**
   * Avisa de un cambio que no se pudo hacer. Con el buzón en la bóveda, mover, marcar,
   * etiquetar o borrar escriben en ella, y una fusión de la organización no lo deja
   * hasta que acaba: eso no es un fallo del cambio y se dice como la puerta de la
   * bóveda (`avisoDeFallo`), sin rojo. La lista ya vuelve a como estaba, así que se
   * puede repetir cuando acabe.
   */
  const avisarFallo = (error: unknown, aviso: ToastInput): void => {
    toastRef.current?.notify(avisoDeFallo(error, locale, aviso));
  };
  // El último triaje que se puede deshacer —lo que lleva el «Deshacer» de su aviso—,
  // para «z». Uno solo, como Gmail: «z» deshace el último, no la historia entera.
  const ultimoTriaje = useRef<Map<string, string[]> | null>(null);

  // Cada fila de la página de ajustes abre su editor de siempre. Las claves son las
  // de Fyne (`abrirAjuste` en redactar.go).
  function abrirAjuste(ajuste: AjusteMail): void {
    switch (ajuste) {
      case 'signature':
        setSignatureOpen(true);
        return;
      case 'undo-send':
        // Se elige en la propia fila (un selector), no hay diálogo que abrir.
        return;
      case 'templates':
        setTemplatesOpen(true);
        return;
      case 'vacation':
        setVacationOpen(true);
        return;
      case 'aliases':
        setAliasesOpen(true);
        return;
      case 'shared':
        setSharedOpen(true);
        return;
      case 'rules':
        setFiltersOpen(true);
        return;
      case 'largest':
        setOcupaOpen(true);
        return;
      case 'smime-anchor':
        void descargarAncla();
        return;
      case 'smime-identity':
        setSmimeIdentityOpen(true);
        return;
      case 'mail-clients':
        // Configurar Thunderbird, Outlook, Apple Mail o el móvil pide una CONTRASEÑA
        // DE APLICACIÓN, y se crea en Sytue ID: la del inicio de sesión no vale ahí.
        window.open(`${idBaseUrl}/account#app-passwords`, '_blank', 'noopener');
        return;
    }
  }

  async function descargarAncla(): Promise<void> {
    const r = await bajarAncla();
    if (r === 'missing') {
      toastRef.current?.notify({
        tone: 'warning',
        title: t('smime.anchorMissing'),
        description: t('smime.anchorMissingDescription'),
      });
    } else if (r === 'failed') {
      toastRef.current?.notify({ tone: 'danger', title: t('smime.anchorFailed') });
    }
  }

  function patchEmail(id: string, patch: (e: EmailSummary) => EmailSummary): void {
    const apply = (list: EmailSummary[]): EmailSummary[] =>
      list.map((e) => (e.id === id ? patch(e) : e));
    setEmails(apply);
    setResults(apply);
  }

  const setKeyword =
    (key: '$seen' | '$flagged', value: boolean) =>
    (e: EmailSummary): EmailSummary => ({ ...e, keywords: { ...e.keywords, [key]: value } });

  // Aplica un keyword ($seen/$flagged) a TODOS los mensajes de una o varias
  // conversaciones en UNA sola llamada en lote (id = ANY), no N. Optimista sobre
  // las listas visibles; si el servidor rechaza, revierte y avisa.
  function setKeywordOnConvs(
    convs: Conversation[],
    key: '$seen' | '$flagged',
    value: boolean,
    failTitle: string,
    conDeshacer = false,
  ): void {
    const msgs = convs.flatMap((c) => c.messages).filter((m) => !sinAcciones(m.id));
    if (msgs.length === 0) return;
    const originals = msgs.map((m) => [m.id, Boolean(m.keywords[key])] as const);
    msgs.forEach((m) => patchEmail(m.id, setKeyword(key, value)));
    void marcarEnServidor(
      msgs.map((m) => m.id),
      key,
      value,
    )
      .then((quien) => {
        // SOLO CON `$seen`: es el único keyword que mueve el contador de no
        // leídos. Pedir los buzones al destacar un correo sería una petición por
        // estrella que no cambia ni un número.
        if (key === '$seen') refrescarContadores(quien);
        // Solo vuelve lo que cambió: lo que ya estaba leído no pasa a no leído.
        const cambiados = originals.filter(([, was]) => was !== value).map(([id]) => id);
        if (conDeshacer && cambiados.length > 0)
          avisarConDeshacer(t('batch.done'), () =>
            deshacerMarca(cambiados, key, !value, failTitle),
          );
      })
      .catch((error: unknown) => {
        originals.forEach(([id, was]) => patchEmail(id, setKeyword(key, was)));
        avisarFallo(error, { tone: 'danger', title: failTitle });
      });
  }

  /** «Deshacer» de una marca puesta a varios. «z» no pasa por aquí: deshace lo movido. */
  function deshacerMarca(
    ids: string[],
    key: '$seen' | '$flagged',
    value: boolean,
    failTitle: string,
  ): void {
    ids.forEach((id) => patchEmail(id, setKeyword(key, value)));
    void marcarEnServidor(ids, key, value)
      .then((quien) => {
        if (key === '$seen') refrescarContadores(quien);
        toastRef.current?.notify({ tone: 'success', title: t('triage.reverted') });
      })
      .catch((error: unknown) => {
        ids.forEach((id) => patchEmail(id, setKeyword(key, !value)));
        avisarFallo(error, { tone: 'danger', title: failTitle });
      });
  }

  function handleToggleFlag(conv: Conversation): void {
    if (readOnly || sinAcciones(conv.latest.id)) return; // compartido o POP3: solo lectura
    setKeywordOnConvs([conv], '$flagged', !conv.flagged, t('error.star'));
  }

  function handleToggleSeen(conv: Conversation): void {
    if (readOnly || sinAcciones(conv.latest.id)) return; // compartido o POP3: solo lectura
    const next = conv.unread; // hilo con algún no leído → marcar todo leído, y viceversa
    // Marcar como no leído devuelve a la lista: dejarlo abierto sería contradictorio.
    if (!next && selectedThreadId === conv.threadId) setSelectedThreadId(null);
    setKeywordOnConvs([conv], '$seen', next, t('error.seen'));
  }

  // La conversación abierta sale de la vista (archivada, tirada, movida, borrada):
  // se abre la que toque según Ajustes → Lectura, marcándola leída como al elegirla.
  // `conversations` es aún la lista de ANTES de quitar, que es la que hace falta
  // para saber cuál venía detrás. Un borrador no se abre en el redactor por avanzar.
  function avanzarTrasQuitar(quitadas: ReadonlySet<string>): void {
    if (!selectedThreadId || !quitadas.has(selectedThreadId)) return;
    const id = conversacionTrasQuitar(
      conversations,
      selectedThreadId,
      quitadas,
      lectura.autoAdvance,
    );
    const siguiente = id ? conversations.find((c) => c.threadId === id) : undefined;
    if (
      !siguiente ||
      abreRedactor(selectedExternal, selectedMailbox?.role, siguiente.latest.id, inSearch)
    ) {
      setSelectedThreadId(null);
      return;
    }
    handleSelectConversation(siguiente);
  }

  // Mueve una o varias conversaciones completas a una carpeta en UNA llamada en
  // lote (id = ANY), no N (esto sustituye el antiguo Promise.allSettled por
  // conversación). Optimista + revert; refresca los no-leídos del sidebar al éxito.
  function batchMoveConvs(convs: Conversation[], dest: Mailbox): void {
    moverIds(
      convs.flatMap((c) => c.messages.map((m) => m.id)),
      dest,
      // El origen se calcula ANTES de mover: después, el mensaje ya dice el destino.
      origenesDeMovimiento(
        convs,
        !inSearch && viewKind === 'mailbox' ? (selectedMailbox?.id ?? null) : null,
        dest.id,
      ),
      new Set(convs.map((c) => c.threadId)),
    );
  }

  /**
   * Mueve mensajes sueltos, estén o no en la lista (también los de «Limpiar» y «Qué ocupa
   * más»). `origenes` es a dónde vuelven con «Deshacer»; `volver` se llama si vuelven, porque
   * se deshizo o porque falló.
   */
  function moverIds(
    ids: string[],
    dest: Mailbox,
    origenes: Map<string, string[]>,
    quitadas: ReadonlySet<string> = new Set(
      conversations
        .filter((c) => c.messages.every((m) => ids.includes(m.id)))
        .map((c) => c.threadId),
    ),
    volver?: () => void,
  ): void {
    if (ids.length === 0) return;
    const idSet = new Set(ids);
    const beforeEmails = emails;
    const beforeResults = results;
    const remove = (list: EmailSummary[]): EmailSummary[] => list.filter((e) => !idSet.has(e.id));
    setEmails(remove);
    setResults(remove);
    avanzarTrasQuitar(quitadas);
    clearSelection();
    const carpeta = mailboxLabel(t, dest.name, dest.role);
    void batchMove(ids, dest.id)
      .then(() => {
        refreshMailboxCounts();
        // Archivar, tirar o marcar spam con una tecla se hace sin querer: el aviso
        // lleva «Deshacer», que devuelve cada mensaje a SU carpeta (no a la vista).
        if (origenes.size === 0) return;
        ultimoTriaje.current = origenes;
        toastRef.current?.notify({
          tone: 'success',
          title: t('triage.moved', { folder: carpeta }),
          action: {
            label: t('compose.undo'),
            onClick: () => {
              deshacerMovimientoDelAviso(origenes);
              volver?.();
            },
          },
        });
      })
      .catch((error: unknown) => {
        volver?.();
        // Solo vuelven estos: en un buzón unificado los de una cuenta que
        // se movieron a la vez en su proveedor no deben reaparecer.
        setEmails((ahora) => devolverQuitados(beforeEmails, ahora, idSet));
        setResults((ahora) => devolverQuitados(beforeResults, ahora, idSet));
        avisarFallo(error, {
          tone: 'danger',
          title: t('error.move', { folder: mailboxLabel(t, dest.name, dest.role) }),
        });
      });
  }

  // «Deshacer» del aviso de triaje: devuelve cada mensaje a su carpeta y vuelve a
  // pedir la carpeta, la búsqueda y los contadores (`deshacerMovimiento`, utils.ts).
  function deshacerMovimientoDelAviso(origenes: Map<string, string[]>): void {
    // Deshecho una vez, «z» no lo repite: ni desde el aviso ni desde el teclado.
    if (ultimoTriaje.current === origenes) ultimoTriaje.current = null;
    void deshacerMovimiento(origenes, batchMove, {
      carpeta: refreshList,
      busqueda: () => setSearchTry((n) => n + 1),
      contadores: refreshMailboxCounts,
    }).then(avisarDeshecho);
  }

  /**
   * El aviso de un «Deshacer» (del triaje o del bloqueo). Si una fusión de la
   * organización empezó entre el cambio y el «Deshacer», la bóveda no deja escribir:
   * no es un fallo, y se dice como la puerta (`avisoDeFallo`), con debajo lo que sigue
   * igual. Antes era «No se pudo devolver a donde estaba» en rojo.
   */
  function avisarDeshecho(fallo: { error: unknown } | null): void {
    toastRef.current?.notify(
      fallo === null
        ? { tone: 'success', title: t('triage.undone') }
        : avisoDeFallo(
            fallo.error,
            locale,
            { tone: 'danger', title: t('error.undoMove') },
            t('error.undoMove'),
          ),
    );
  }

  /**
   * «Bloquear a …» (MAIL-13): una regla `from` → Spam y el hilo a Spam, en un clic. Es
   * optimista como el triaje: el hilo sale de la vista al pulsar y vuelve si algo
   * falla (y entonces tampoco queda la regla: ver `bloquearRemitente`). El aviso lleva
   * «Deshacer», que quita la regla y devuelve cada mensaje a su carpeta.
   */
  function bloquearDesde(conv: Conversation, spam: Mailbox): void {
    const remitente = conv.latest.from[0]?.email?.trim() ?? '';
    const ids = conv.messages.map((m) => m.id);
    if (!remitente || ids.length === 0) return;
    const idSet = new Set(ids);
    const beforeEmails = emails;
    const beforeResults = results;
    const remove = (list: EmailSummary[]): EmailSummary[] => list.filter((e) => !idSet.has(e.id));
    const origenes = origenesDeMovimiento(
      [conv],
      !inSearch && viewKind === 'mailbox' ? (selectedMailbox?.id ?? null) : null,
      spam.id,
    );
    setEmails(remove);
    setResults(remove);
    avanzarTrasQuitar(new Set([conv.threadId]));
    clearSelection();
    const regla = reglaDeBloqueo(remitente, spam.id, t('reader.block', { sender: remitente }));
    const llamadas = { guardarRegla: saveFilter, borrarRegla: deleteFilter, mover: batchMove };
    void bloquearRemitente(regla, ids, llamadas)
      .then((reglaId) => {
        refreshMailboxCounts();
        toastRef.current?.notify({
          tone: 'success',
          title: t('reader.blocked', { sender: remitente }),
          action: {
            label: t('compose.undo'),
            onClick: () => {
              void deshacerBloqueo(reglaId, origenes, llamadas).then((fallo) => {
                refreshList();
                setSearchTry((n) => n + 1);
                refreshMailboxCounts();
                avisarDeshecho(fallo);
              });
            },
          },
        });
      })
      .catch((error: unknown) => {
        setEmails((ahora) => devolverQuitados(beforeEmails, ahora, idSet));
        setResults((ahora) => devolverQuitados(beforeResults, ahora, idSet));
        avisarFallo(error, { tone: 'danger', title: t('reader.blockFailed') });
      });
  }

  /**
   * Mueve mensajes de cuentas externas, cada uno en su proveedor (no hay lote): a la
   * carpeta que `destinoDe` dé para su cuenta, o a la papelera, que el servidor
   * resuelve aunque el proveedor no tenga la acción. Sin «Deshacer»: un IMAP o
   * Outlook le dan otro id al mensaje movido, y devolverlo sería adivinar. Si algo
   * falla se vuelve a pedir la lista —lo que sí se movió ya no está ahí— y se avisa.
   */
  function moverExternos(
    convs: Conversation[],
    destinoDe: (cuenta: string) => ExternalMailFolder | null | undefined,
    rotulo: string,
    papelera = false,
  ): void {
    const llamadas: { id: string; origen: OrigenExterno; destino?: string }[] = [];
    let sinDestino = false;
    for (const m of convs.flatMap((c) => c.messages)) {
      const origen = origenExterno(m.id);
      if (!origen) continue;
      const destino = papelera ? undefined : destinoDe(origen.cuenta);
      if (!papelera && !destino) {
        sinDestino = true;
        continue;
      }
      llamadas.push({ id: m.id, origen, ...(destino ? { destino: destino.id } : {}) });
    }
    if (sinDestino)
      toastRef.current?.notify({ tone: 'danger', title: t('error.move', { folder: rotulo }) });
    if (llamadas.length === 0) return;
    const idSet = new Set(llamadas.map((l) => l.id));
    const remove = (list: EmailSummary[]): EmailSummary[] => list.filter((e) => !idSet.has(e.id));
    setEmails(remove);
    setResults(remove);
    avanzarTrasQuitar(new Set(convs.map((c) => c.threadId)));
    clearSelection();
    void Promise.all(
      llamadas.map((l) => accionExterna(l.origen, papelera ? 'trash' : 'move', l.destino)),
    )
      .then(() => {
        external.settle();
        toastRef.current?.notify({ tone: 'success', title: t('triage.moved', { folder: rotulo }) });
      })
      .catch(() => {
        refreshList();
        external.settle();
        toastRef.current?.notify({ tone: 'danger', title: t('error.move', { folder: rotulo }) });
      });
  }

  /** La carpeta con ese rol de una cuenta externa, del resumen. */
  function carpetaExternaDeRol(cuenta: string, rol: string): ExternalMailFolder | undefined {
    return arbolRef.current.cuentas
      .find((c) => c.id === cuenta)
      ?.carpetas.find((f) => f.role === rol);
  }

  /**
   * Archivar, tirar, marcar spam o «No es spam» en una vista externa: cada hilo a la
   * carpeta de ese rol de SU cuenta —en un buzón unificado las de Sytue
   * van a las de Sytue, con su «Deshacer», y las de cada cuenta a las suyas—.
   */
  function moverPorRol(convs: Conversation[], rol: 'archive' | 'trash' | 'junk' | 'inbox'): void {
    const propias = convs.filter((c) => !origenExterno(c.latest.id));
    const ajenas = convs.filter((c) => origenExterno(c.latest.id) && !sinAcciones(c.latest.id));
    const box = mailboxes.find((m) => m.role === rol);
    if (propias.length > 0 && box) batchMoveConvs(propias, box);
    if (ajenas.length > 0)
      moverExternos(
        ajenas,
        (cuenta) => carpetaExternaDeRol(cuenta, rol),
        mailboxLabel(t, '', rol),
        rol === 'trash',
      );
  }

  /** Mueve el hilo completo a una carpeta (archivar/papelera/«Mover a…»). */
  function handleMove(conv: Conversation, dest: Mailbox): void {
    if (origenExterno(conv.latest.id)) {
      if (sinAcciones(conv.latest.id)) return; // POP3: se lee, no se tría
      moverExternos(
        [conv],
        (cuenta) =>
          arbolRef.current.cuentas
            .find((c) => c.id === cuenta)
            ?.carpetas.find((f) => f.id === dest.id),
        mailboxLabel(t, dest.name, dest.role),
      );
      return;
    }
    batchMoveConvs([conv], dest);
  }

  // ---- Posponer y silenciar ----
  // Son del HILO y del buzón propio: ni una cuenta externa ni un mensaje sin hilo
  // (`msg:`) tienen conversación en el servicio que posponer o silenciar.
  const hiloPropio = (c: Conversation): boolean =>
    !origenExterno(c.latest.id) && !c.threadId.startsWith('msg:');

  /** Quita el hilo de la lista visible (optimista) y devuelve cómo deshacerlo. */
  function quitarDeLaLista(conv: Conversation): () => void {
    const idSet = new Set(conv.messages.map((m) => m.id));
    const beforeEmails = emails;
    const beforeResults = results;
    const remove = (list: EmailSummary[]): EmailSummary[] => list.filter((e) => !idSet.has(e.id));
    setEmails(remove);
    setResults(remove);
    if (selectedThreadId === conv.threadId) setSelectedThreadId(null);
    clearSelection();
    return () => {
      setEmails((ahora) => devolverQuitados(beforeEmails, ahora, idSet));
      setResults((ahora) => devolverQuitados(beforeResults, ahora, idSet));
    };
  }

  /** Cambia el estado del hilo abierto sin volver a pedirlo. */
  function estadoDelHilo(
    threadId: string,
    cambio: { muted?: boolean; snoozedUntil?: string | null },
  ): void {
    setFullThread((f) => (f && f.id === threadId ? { ...f, ...cambio } : f));
  }

  // Posponer desde Recibidos saca el hilo de la lista; desde «Pospuestos» solo le
  // cambia la fecha. El aviso lleva «Deshacer», como archivar: se pospone con un
  // clic y se hace sin querer.
  function handleSnooze(conv: Conversation, until: Date): void {
    const cambiaFecha = enPospuestos;
    const devolver = cambiaFecha ? null : quitarDeLaLista(conv);
    void snoozeThread(conv.threadId, until)
      .then(({ snooze }) => {
        refreshMailboxCounts();
        if (cambiaFecha) {
          setPospuestos((m) => new Map(m ?? []).set(conv.threadId, snooze.until));
          estadoDelHilo(conv.threadId, { snoozedUntil: snooze.until });
        }
        toastRef.current?.notify({
          tone: 'success',
          title: t('snooze.done', { date: fullDate(locale, snooze.until) }),
          ...(cambiaFecha
            ? {}
            : {
                action: {
                  label: t('compose.undo'),
                  onClick: () => deshacerPosponer(conv.threadId),
                },
              }),
        });
      })
      .catch((err: unknown) => {
        devolver?.();
        const motivo = motivoDePosponer(err);
        avisarFallo(err, {
          tone: 'danger',
          title: t(
            motivo === 'nothing'
              ? 'snooze.nothing'
              : motivo === 'invalid'
                ? 'snooze.invalid'
                : 'snooze.failed',
          ),
        });
      });
  }

  /** Un hilo que vuelve a Recibidos deja de tener fecha de vuelta: si siguiera en el
   *  mapa, su fila diría «vuelve el…» en vez de su fecha de llegada de siempre. */
  function olvidarVuelta(threadId: string): void {
    setPospuestos((m) => {
      if (!m?.has(threadId)) return m;
      const sin = new Map(m);
      sin.delete(threadId);
      return sin;
    });
  }

  function deshacerPosponer(threadId: string): void {
    void unsnoozeThread(threadId)
      .then(() => {
        olvidarVuelta(threadId);
        refreshList();
        refreshMailboxCounts();
        toastRef.current?.notify({ tone: 'success', title: t('triage.undone') });
      })
      .catch((error: unknown) =>
        avisarFallo(error, { tone: 'danger', title: t('snooze.unsnoozeFailed') }),
      );
  }

  // «Volver a Recibidos»: desde «Pospuestos» el hilo sale de la lista.
  function handleUnsnooze(conv: Conversation): void {
    const devolver = enPospuestos ? quitarDeLaLista(conv) : null;
    void unsnoozeThread(conv.threadId)
      .then(() => {
        olvidarVuelta(conv.threadId);
        refreshMailboxCounts();
        estadoDelHilo(conv.threadId, { snoozedUntil: null });
        toastRef.current?.notify({ tone: 'success', title: t('snooze.unsnoozed') });
      })
      .catch((error: unknown) => {
        devolver?.();
        avisarFallo(error, { tone: 'danger', title: t('snooze.unsnoozeFailed') });
      });
  }

  // Silenciar archiva lo que el hilo tenga en Recibidos: estando ahí, sale de la
  // lista, y «Deshacer» lo deja como estaba (sin silenciar y de vuelta en Recibidos).
  function handleMute(conv: Conversation, muted: boolean): void {
    const enEntrada = viewKind === 'mailbox' && !inSearch && selectedMailbox?.role === 'inbox';
    const devolver = muted && enEntrada ? quitarDeLaLista(conv) : null;
    const entrada = mailboxes.find((m) => m.role === 'inbox') ?? null;
    const ids = entrada ? idsDeLaEntrada(conv, entrada.id, enEntrada) : [];
    void muteThread(conv.threadId, muted)
      .then(({ archived }) => {
        refreshMailboxCounts();
        estadoDelHilo(conv.threadId, { muted });
        const deshacer = (): void => {
          void muteThread(conv.threadId, false)
            .then(() =>
              archived > 0 && entrada && ids.length > 0 ? batchMove(ids, entrada.id) : undefined,
            )
            .then(() => {
              refreshList();
              refreshMailboxCounts();
              estadoDelHilo(conv.threadId, { muted: false });
            })
            .catch((error: unknown) =>
              avisarFallo(error, { tone: 'danger', title: t('mute.failed') }),
            );
        };
        toastRef.current?.notify({
          tone: 'success',
          title: t(muted ? 'mute.done' : 'mute.undone'),
          ...(muted ? { action: { label: t('compose.undo'), onClick: deshacer } } : {}),
        });
      })
      .catch((error: unknown) => {
        devolver?.();
        avisarFallo(error, { tone: 'danger', title: t('mute.failed') });
      });
  }

  // Aplica/quita una etiqueta a TODO el hilo (N mensajes) en una sola llamada en
  // lote. Optimista sobre el keyword (=id de etiqueta) de sus mensajes; si el
  // servidor rechaza, revierte y avisa. Al éxito, refresca los contadores del
  // sidebar. Si se quita la etiqueta que se está viendo, el hilo sale de la lista.
  function handleToggleLabel(conv: Conversation, labelId: string, add: boolean): void {
    if (readOnly) return; // etiquetas: solo en el buzón propio
    const ids = conv.messages.map((m) => m.id);
    const beforeEmails = emails;
    const beforeResults = results;
    const setLabelKw =
      (on: boolean) =>
      (e: EmailSummary): EmailSummary => ({
        ...e,
        keywords: { ...e.keywords, [labelId]: on },
      });
    const idSet = new Set(ids);
    const cambiados = conv.messages
      .filter((m) => Boolean(m.keywords[labelId]) !== add)
      .map((m) => m.id);
    conv.messages.forEach((m) => patchEmail(m.id, setLabelKw(add)));
    if (!add && selectedLabel?.id === labelId) {
      const remove = (list: EmailSummary[]): EmailSummary[] => list.filter((e) => !idSet.has(e.id));
      setEmails(remove);
      setResults(remove);
      if (selectedThreadId === conv.threadId) setSelectedThreadId(null);
    }
    void applyLabel(labelId, ids, add)
      .then(() => {
        setLabelsTry((n) => n + 1);
        const label = labels.find((l) => l.id === labelId)?.name ?? '';
        if (cambiados.length > 0)
          avisarConDeshacer(t(add ? 'triage.labelAdded' : 'triage.labelRemoved', { label }), () =>
            deshacerEtiqueta(labelId, cambiados, !add, () => {
              // Desde la propia etiqueta la conversación se había ido: vuelve a su sitio.
              setEmails((ahora) => devolverQuitados(beforeEmails, ahora, idSet));
              setResults((ahora) => devolverQuitados(beforeResults, ahora, idSet));
            }),
          );
      })
      .catch((error: unknown) => {
        setEmails(beforeEmails);
        setResults(beforeResults);
        avisarFallo(error, { tone: 'danger', title: t('error.label') });
      });
  }

  /** «Deshacer» de una etiqueta puesta o quitada, solo en los mensajes que cambiaron. */
  function deshacerEtiqueta(
    labelId: string,
    ids: string[],
    poner: boolean,
    alVolver: () => void = () => undefined,
  ): void {
    void applyLabel(labelId, ids, poner)
      .then(() => {
        alVolver();
        ids.forEach((id) =>
          patchEmail(id, (e) => ({ ...e, keywords: { ...e.keywords, [labelId]: poner } })),
        );
        setLabelsTry((n) => n + 1);
        toastRef.current?.notify({ tone: 'success', title: t('triage.reverted') });
      })
      .catch((error: unknown) => avisarFallo(error, { tone: 'danger', title: t('error.label') }));
  }

  // ---- El triaje de una vista externa ----
  // Una carpeta de una cuenta: sus destinos son las carpetas de ESA cuenta, y una
  // acción sale si la cuenta tiene la carpeta de su rol y no se está ya en ella. En
  // un buzón unificado cada hilo va a la suya (moverPorRol); «Mover a…» no sale,
  // porque las carpetas de una cuenta no son las de otra.
  const enExterna = viewKind === 'external' && !inSearch && !readOnly;
  const rolExterno =
    selectedExternal?.tipo === 'unificado'
      ? selectedExternal.rol
      : (carpetaVista?.role ?? undefined);
  const destinoExterno = (rol: 'archive' | 'trash' | 'junk' | 'inbox'): boolean =>
    rolExterno !== rol &&
    (selectedExternal?.tipo === 'unificado' ||
      rol === 'trash' ||
      Boolean(cuentaVista?.carpetas.some((f) => f.role === rol)));
  const triajeExterno = (rol: 'archive' | 'trash' | 'junk' | 'inbox') =>
    enExterna && destinoExterno(rol) ? (c: Conversation) => moverPorRol([c], rol) : null;
  const loteExterno = (rol: 'archive' | 'trash' | 'junk') =>
    enExterna && destinoExterno(rol) ? () => moverPorRol(selectedConvs, rol) : null;
  // Destinos de triaje. En búsqueda los resultados pueden venir de cualquier
  // carpeta, así que no se excluye la actual.
  const archiveBox = mailboxes.find((m) => m.role === 'archive') ?? null;
  const trashBox = mailboxes.find((m) => m.role === 'trash') ?? null;
  const currentBoxId = inSearch ? null : (selectedMailbox?.id ?? null);
  const archiveTarget = archiveBox && archiveBox.id !== currentBoxId ? archiveBox : null;
  const trashTarget = trashBox && trashBox.id !== currentBoxId ? trashBox : null;
  const vistaExterna = viewKind === 'external' && !inSearch;
  const onArchive = vistaExterna
    ? triajeExterno('archive')
    : !readOnly && archiveTarget
      ? (c: Conversation) => handleMove(c, archiveTarget)
      : null;
  const onTrash = vistaExterna
    ? triajeExterno('trash')
    : !readOnly && trashTarget
      ? (c: Conversation) => handleMove(c, trashTarget)
      : null;
  // Spam: mover a la carpeta Junk (asegurada por cuenta en el backend). «No es spam»
  // solo dentro de la propia carpeta Spam, devuelve a Recibidos. Reusa handleMove
  // (mismo move optimista + revert + refresco de no-leídos que archivar/papelera).
  const junkBox = mailboxes.find((m) => m.role === 'junk') ?? null;
  const inboxBox = mailboxes.find((m) => m.role === 'inbox') ?? null;
  const spamTarget = junkBox && junkBox.id !== currentBoxId ? junkBox : null;
  const onSpam = vistaExterna
    ? triajeExterno('junk')
    : !readOnly && spamTarget
      ? (c: Conversation) => handleMove(c, spamTarget)
      : null;
  const onNotSpam = vistaExterna
    ? rolExterno === 'junk'
      ? triajeExterno('inbox')
      : null
    : !readOnly && !inSearch && selectedMailbox?.role === 'junk' && inboxBox
      ? (c: Conversation) => handleMove(c, inboxBox)
      : null;
  // «Bloquear a …»: solo en el buzón propio (la regla es de la cuenta de Sytue; una
  // cuenta externa no tiene reglas aquí) y fuera de Spam, donde ya está todo lo suyo.
  const onBlock =
    !vistaExterna && !readOnly && junkBox && selectedMailbox?.role !== 'junk'
      ? (c: Conversation) => bloquearDesde(c, junkBox)
      : null;
  // En spam la fila no pinta logos: ahí abundan los remitentes suplantados.
  const enSpam = vistaExterna ? rolExterno === 'junk' : selectedMailbox?.role === 'junk';
  // «Mover a…»: cualquier carpeta menos la actual y Borradores (un mensaje normal
  // movido a Borradores no sería editable como borrador). En un buzón compartido
  // (solo lectura) no hay destinos de movimiento.
  // Tampoco «Pospuestos»: lo que se mete ahí a mano no tiene fecha de vuelta y se
  // quedaría para siempre. Se entra posponiendo.
  const moveTargetsSytue = readOnly
    ? []
    : mailboxes.filter((m) => m.id !== currentBoxId && m.role !== 'drafts' && m.role !== 'snoozed');

  // Posponer: desde Recibidos (o cambiar la fecha desde «Pospuestos»), solo en el
  // buzón propio. Silenciar: en cualquier carpeta propia, también buscando.
  const rolVisto = !inSearch && viewKind === 'mailbox' ? selectedMailbox?.role : undefined;
  // El rol de la carpeta a la vista, para la lista: en Enviados, Borradores y Salida la
  // fila dice a quién va, y Recibidos, Spam y la Papelera tienen su propio vacío.
  const rolCarpeta = vistaExterna ? rolExterno : rolVisto;
  const conversacionPropia = Boolean(
    selectedConversation &&
    !readOnly &&
    viewKind !== 'external' &&
    hiloPropio(selectedConversation),
  );
  // El modo privado no pospone ni silencia (`admitePosponer`): ni el botón ni el menú.
  const posponible = admitePosponer && conversacionPropia;
  const onSnooze =
    posponible && (rolVisto === 'inbox' || rolVisto === 'snoozed') ? handleSnooze : null;
  const onMute = posponible && viewKind !== 'shared' ? handleMute : null;
  const estadoAbierto =
    selectedConversation && fullThread?.id === selectedConversation.threadId ? fullThread : null;

  const moveTargets =
    viewKind !== 'external' || inSearch
      ? moveTargetsSytue
      : !enExterna || !cuentaVista
        ? []
        : cuentaVista.carpetas
            .filter((f) => f.id !== carpetaVista?.id && f.role !== 'drafts')
            .map(buzonDeCarpeta);

  // ---- Acciones en lote sobre la multiselección ----
  // Conversaciones seleccionadas VISIBLES (ignora ids ya no en la lista). Cada
  // acción reusa el mismo camino en lote que el triaje de un hilo (una llamada
  // id = ANY), aplicada a todos los mensajes de todas las conversaciones elegidas.
  const selectedConvs = conversations.filter((c) => selected.has(c.threadId));
  const onBatchArchive = vistaExterna
    ? loteExterno('archive')
    : !readOnly && archiveTarget
      ? () => batchMoveConvs(selectedConvs, archiveTarget)
      : null;
  const onBatchTrash = vistaExterna
    ? loteExterno('trash')
    : !readOnly && trashTarget
      ? () => batchMoveConvs(selectedConvs, trashTarget)
      : null;
  const onBatchSpam = vistaExterna
    ? loteExterno('junk')
    : !readOnly && spamTarget
      ? () => batchMoveConvs(selectedConvs, spamTarget)
      : null;

  // Borrado DEFINITIVO: solo dentro de la papelera (y de Spam, que es la otra
  // carpeta de la que nadie quiere recuperar nada). Fuera de ahí la acción de
  // borrar es «mover a la papelera», que sí tiene vuelta atrás.
  //
  // Está aquí porque es lo ÚNICO que devuelve espacio: el servicio descuenta los
  // bytes de la cuenta al borrar de verdad y no purga la papelera solo. Sin esta
  // puerta, el medidor del lateral podía marcar el buzón lleno sin remedio.
  const enCarpetaSinVuelta =
    !readOnly &&
    !inSearch &&
    (selectedMailbox?.role === 'trash' || selectedMailbox?.role === 'junk');
  const onPurge = enCarpetaSinVuelta ? (c: Conversation) => setPurgeTarget([c]) : null;
  // Deslizar una fila en el móvil: la acción que eligió la cuenta, si en esta vista
  // existe (no se archiva desde Archivo, ni se toca un buzón de solo lectura).
  function gestoDe(accion: SwipeAction): GestoDeFila | null {
    if (readOnly) return null;
    const hacer =
      accion === 'archive'
        ? onArchive
        : accion === 'trash'
          ? onTrash
          : accion === 'read'
            ? handleToggleSeen
            : null;
    return hacer && accion !== 'none' ? { accion, hacer } : null;
  }
  // Lo que el cuerpo del mensaje necesita para abrir sin preguntar las imágenes de
  // un remitente de confianza, o para ofrecer confiar en él (no en un buzón ajeno).
  const confiadosSet = useMemo(() => new Set(confiados ?? []), [confiados]);
  const confianza: ConfianzaDeImagenes = {
    confiados: confiadosSet,
    confiar: readOnly ? null : confiarRemitente,
  };
  const onEmptyFolder =
    enCarpetaSinVuelta && selectedMailbox && (selectedMailbox.totalEmails ?? 0) > 0
      ? () => setEmptyFolderOpen(true)
      : null;
  // «Marcar todo como leído»: solo en una carpeta propia (no externa, no delegada
  // de solo lectura, no búsqueda) que aún tenga no leídos según su contador, que es
  // el del buzón entero y no el de la página cargada.
  const onMarkAllRead =
    !readOnly &&
    !inSearch &&
    !selectedExternal &&
    selectedMailbox &&
    (selectedMailbox.unreadEmails ?? 0) > 0
      ? () => void marcarCarpetaLeida(selectedMailbox.id)
      : null;
  async function marcarCarpetaLeida(mailboxId: string): Promise<void> {
    try {
      const { updated } = await markMailboxRead(mailboxId);
      // `emails` es la carpeta abierta: lo cargado se pone al día al momento; el
      // resto ya está leído en el servidor y llega así al paginar.
      setEmails((list) => list.map((e) => (e.keywords.$seen ? e : setKeyword('$seen', true)(e))));
      refreshMailboxCounts();
      toastRef.current?.notify({
        tone: 'success',
        title: t('list.markedAllRead', { count: updated }),
      });
    } catch (error) {
      avisarFallo(error, { tone: 'danger', title: t('error.seen') });
    }
  }
  async function vaciarCarpeta(): Promise<void> {
    if (!selectedMailbox || emptying) return;
    setEmptying(true);
    try {
      const { deleted, failed = 0 } = await emptyMailbox(selectedMailbox.id);
      if (failed === 0) setEmails([]);
      setSelectedThreadId(null);
      setEmptyFolderOpen(false);
      setListTry((n) => n + 1);
      toastRef.current?.notify(
        failed === 0
          ? { tone: 'success', title: t('purge.emptied', { count: deleted }) }
          : {
              tone: 'danger',
              title: t('purge.emptyFailed'),
              description: t('purge.done', { count: deleted }),
            },
      );
    } catch (error) {
      setListTry((n) => n + 1);
      avisarFallo(error, avisoDeNegarse(error, t('purge.emptyFailed')));
    } finally {
      setEmptying(false);
    }
  }
  const onBatchPurge = enCarpetaSinVuelta ? () => setPurgeTarget(selectedConvs) : null;

  // Confirmado el borrado: se quitan de la vista, se piden al servidor y se
  // recarga la lista —que es también lo que refresca el medidor de espacio, el
  // motivo por el que la mayoría de la gente llega hasta aquí—. Si falla, vuelven.
  function confirmPurge(): void {
    const convs = purgeTarget ?? [];
    const ids = convs.flatMap((c) => c.messages.map((m) => m.id));
    if (ids.length === 0) {
      setPurgeTarget(null);
      return;
    }
    const idSet = new Set(ids);
    const beforeEmails = emails;
    const beforeResults = results;
    const remove = (list: EmailSummary[]): EmailSummary[] => list.filter((e) => !idSet.has(e.id));
    setPurging(true);
    void purgeEmails(ids)
      .then(({ deleted, failed = 0 }) => {
        // Si alguno no se pudo, no se sabe cuál: lo dice la lista al recargarse.
        if (failed === 0) {
          setEmails(remove);
          setResults(remove);
          avanzarTrasQuitar(new Set(convs.map((c) => c.threadId)));
        }
        clearSelection();
        setPurgeTarget(null);
        refreshList();
        refreshMailboxCounts();
        toastRef.current?.notify(
          failed === 0
            ? { tone: 'success', title: t('purge.done', { count: ids.length }) }
            : {
                tone: 'danger',
                title: t('purge.failed'),
                description: t('purge.done', { count: deleted }),
              },
        );
      })
      .catch((error: unknown) => {
        setEmails(beforeEmails);
        setResults(beforeResults);
        setPurgeTarget(null);
        avisarFallo(error, avisoDeNegarse(error, t('purge.failed')));
      })
      .finally(() => setPurging(false));
  }

  function onBatchSetSeen(value: boolean): void {
    if (readOnly) return; // buzón compartido/delegado en solo lectura
    setKeywordOnConvs(selectedConvs, '$seen', value, t('error.seen'), true);
    clearSelection();
  }
  const todasDestacadas = selectedConvs.length > 0 && selectedConvs.every((c) => c.flagged);
  function onBatchStar(): void {
    if (readOnly) return;
    setKeywordOnConvs(selectedConvs, '$flagged', !todasDestacadas, t('error.star'), true);
    clearSelection();
  }
  // Las etiquetas son de Sytue: lo de una cuenta externa se queda como está.
  const etiquetables = selectedConvs.flatMap((c) => c.messages).filter((m) => !origenExterno(m.id));
  function estadoDeEtiquetaDelLote(labelId: string): EstadoDeEtiqueta {
    const hilos = selectedConvs.filter((c) => !origenExterno(c.latest.id));
    const cuantos = hilos.filter((c) => c.messages.some((m) => m.keywords[labelId])).length;
    return cuantos === 0 ? false : cuantos === hilos.length ? true : 'mixed';
  }
  function onBatchLabel(labelId: string, poner: boolean): void {
    if (readOnly || etiquetables.length === 0) return;
    const ids = etiquetables.map((m) => m.id);
    const cambiados = etiquetables
      .filter((m) => Boolean(m.keywords[labelId]) !== poner)
      .map((m) => m.id);
    const marcar = (cuales: string[], valor: boolean): void =>
      cuales.forEach((id) =>
        patchEmail(id, (e) => ({ ...e, keywords: { ...e.keywords, [labelId]: valor } })),
      );
    marcar(ids, poner);
    clearSelection();
    void applyLabel(labelId, ids, poner)
      .then(() => {
        setLabelsTry((n) => n + 1);
        if (cambiados.length > 0)
          avisarConDeshacer(t('batch.done'), () => deshacerEtiqueta(labelId, cambiados, !poner));
      })
      .catch((error: unknown) => {
        marcar(cambiados, !poner);
        avisarFallo(error, { tone: 'danger', title: t('error.label') });
      });
  }

  // «Mover la selección a…»: los destinos del lector. En una cuenta externa son los de ESA
  // cuenta, así que las marcadas tienen que ser todas suyas; en un buzón unificado no hay
  // destinos (`moveTargets`).
  const cuentasDelLote = new Set(
    selectedConvs.map((c) => origenExterno(c.latest.id)?.cuenta ?? ''),
  );
  const destinosDelLote =
    selectedConvs.some((c) => sinAcciones(c.latest.id)) || cuentasDelLote.size !== 1
      ? []
      : moveTargets;
  function onBatchMove(dest: Mailbox): void {
    const [cuenta = ''] = cuentasDelLote;
    if (!cuenta) {
      batchMoveConvs(selectedConvs, dest);
      return;
    }
    moverExternos(
      selectedConvs,
      () => cuentaVista?.carpetas.find((c) => c.id === dest.id),
      mailboxLabel(t, dest.name, dest.role),
    );
  }

  // «Descargar los seleccionados»: el original de cada mensaje, de toda la conversación y no
  // solo de lo que hay en esta carpeta. Con la bóveda se descifra aquí.
  const [descarga, setDescarga] = useState<{ hechos: number; total: number } | null>(null);
  const descargaVigente = useRef(0);
  useEffect(() => () => void (descargaVigente.current += 1), []);
  function cancelarDescarga(): void {
    descargaVigente.current += 1;
    setDescarga(null);
  }
  async function descargarSeleccion(): Promise<void> {
    if (descarga) return;
    const vez = ++descargaVigente.current;
    const sigue = (): boolean => descargaVigente.current === vez;
    const convs = selectedConvs;
    const nombre = nombreDelZipDeCorreos(new Date());
    let cuantos = convs.reduce((n, c) => n + c.total, 0);
    setDescarga({ hechos: 0, total: cuantos });
    try {
      const mensajes: EmailSummary[] = [];
      for (const c of convs) {
        if (cuantos > TOPE_DESCARGA) break;
        const { emails: enteros } = c.threadId.startsWith('msg:')
          ? { emails: [] }
          : await listThreadEmails(c.threadId);
        if (!sigue()) return;
        mensajes.push(...(enteros.length > 0 ? enteros : c.messages));
        cuantos = Math.max(cuantos, mensajes.length);
      }
      if (cuantos > TOPE_DESCARGA) {
        toastRef.current?.notify({
          tone: 'info',
          title: t('batch.downloadTooMany', { count: TOPE_DESCARGA }),
        });
        return;
      }
      const zip = await zipDeCorreos(
        mensajes,
        t('common.noSubject'),
        async (m) => {
          if (!originalBytes) return pedirBlob(rawDownloadUrl(m.id, m.subject));
          const bytes = await originalBytes(m.id);
          const blob = new Blob([bytes], { type: 'message/rfc822' });
          bytes.fill(0); // correo descifrado: ya está copiado
          return blob;
        },
        (hechos) => {
          if (sigue()) setDescarga({ hechos, total: mensajes.length });
          return sigue();
        },
      );
      if (zip) guardar(zip, nombre);
    } catch {
      if (sigue())
        toastRef.current?.notify({
          tone: 'danger',
          title: t('reader.downloadFailed'),
          description: t('reader.downloadFailedDescription', { name: nombre }),
        });
    } finally {
      if (sigue()) setDescarga(null);
    }
  }
  const descargable =
    !readOnly && !offline && !selectedConvs.some((c) => origenExterno(c.latest.id));

  // ---- Refresco en vivo de la bandeja abierta (delta incremental) ----
  // Sondea /api/changes con backoff, pausa en pestaña oculta, y aplica SOLO lo
  // cambiado/borrado (no recarga la bandeja). No aplica en búsqueda (vista
  // transitoria). Arranque sin hueco: el primer sondeo (state vacío) fija el estado
  // actual del servidor y los siguientes traen el delta; lo llegado durante la
  // carga se reconcilia igual (upsert idempotente por id). No roba foco ni salta el
  // scroll (React reconcilia por key de fila).
  const changesState = useRef('');
  useEffect(() => {
    if (offline || inSearch || !viewId || viewKind === 'shared' || viewKind === 'external') return;
    let active = true;
    let timer: ReturnType<typeof setTimeout> | undefined;
    let backoff = POLL_BASE_MS;
    changesState.current = ''; // rebootstrap al cambiar de vista

    const apply = (changed: EmailChange[], destroyed: string[]): void => {
      const gone = new Set(destroyed);
      const belongs = (e: EmailChange): boolean =>
        viewKind === 'label' ? Boolean(e.keywords[viewId]) : e.mailboxId === viewId;
      setEmails((prev) => {
        const byId = new Map(prev.filter((e) => !gone.has(e.id)).map((e) => [e.id, e] as const));
        for (const c of changed) {
          if (gone.has(c.id)) continue;
          if (belongs(c)) byId.set(c.id, c);
          else byId.delete(c.id); // salió de esta vista (movido a otra carpeta)
        }
        // Por la fecha de orden, como el servicio: lo vuelto de «Pospuestos» no
        // baja a su sitio de antes con el primer delta.
        return [...byId.values()].sort(masReciente);
      });
      // Los cambios pueden alterar los no-leídos del sidebar: refréscalos.
      void listMailboxes()
        .then(({ mailboxes: boxes }) => setMailboxes(sortMailboxes(locale, boxes)))
        .catch(() => undefined);
    };

    const schedule = (ms: number): void => {
      timer = setTimeout(tick, ms);
    };
    const tick = (): void => {
      if (!active) return;
      if (typeof document !== 'undefined' && document.hidden) {
        schedule(POLL_BASE_MS); // pausa: sin trabajo de red mientras esté oculta
        return;
      }
      void fetchChanges(changesState.current)
        .then(({ changed, destroyed, state, hasMore }) => {
          if (!active) return;
          const bootstrapped = changesState.current !== '';
          changesState.current = state;
          if (bootstrapped && (changed.length > 0 || destroyed.length > 0)) {
            apply(changed, destroyed);
          }
          backoff = POLL_BASE_MS; // éxito: resetea el backoff
          // Ráfaga grande (p. ej. un lote de select-all en otra pestaña): drena el
          // resto enseguida en vez de gotear una página por intervalo.
          schedule(hasMore ? 0 : backoff);
        })
        .catch(() => {
          if (!active) return;
          backoff = Math.min(backoff * 2, POLL_MAX_MS);
          schedule(backoff);
        });
    };
    schedule(POLL_BASE_MS);

    // Al volver a la pestaña, sondea enseguida (sin esperar el intervalo).
    const onVisible = (): void => {
      if (!document.hidden && active) {
        if (timer) clearTimeout(timer);
        schedule(0);
      }
    };
    document.addEventListener('visibilitychange', onVisible);

    // PUSH: el servidor avisa de que ha entrado un correo y se sondea YA, en vez
    // de esperar a los diez segundos del ciclo. Baja la latencia de «hasta 10 s»
    // a «inmediato» y quita una petición cada diez segundos por pestaña abierta.
    //
    // ES UN AVISO, NO UN CANAL DE DATOS. Del evento no se saca el mensaje: se
    // llama al mismo `/changes` de siempre. Así el `state` de JMAP no se
    // desincroniza nunca, y si el flujo se cae o el navegador no lo soporta, el
    // sondeo de diez segundos sigue cubriendo —no hay nada que reparar—.
    let flujo: EventSource | null = null;
    if (typeof EventSource !== 'undefined') {
      try {
        // Misma sesión por cookie; EventSource no admite cabeceras.
        flujo = new EventSource(withBase(import.meta.env.BASE_URL, '/api/eventos'), {
          withCredentials: true,
        });
        flujo.addEventListener('llegada', () => {
          if (!active || document.hidden) return;
          if (timer) clearTimeout(timer);
          schedule(0);
        });
        // Sin `onerror`: EventSource reconecta solo, y un log por cada corte de
        // red llenaría la consola sin que haya nada que hacer.
      } catch {
        flujo = null; // sin push; queda el sondeo de siempre
      }
    }

    return () => {
      active = false;
      if (timer) clearTimeout(timer);
      flujo?.close();
      document.removeEventListener('visibilitychange', onVisible);
    };
  }, [offline, viewKind, viewId, inSearch, locale, listMailboxes, fetchChanges]);

  // ---- Atajos de teclado ----
  // Los que cualquiera trae aprendidos de Gmail y Apple Mail: sin ellos hay que
  // ir al ratón para CADA mensaje, y triar cincuenta correos deja de ser posible
  // a la velocidad a la que se leen. Se ignoran mientras se escribe (campo, área
  // de texto o contenteditable), con cualquier modificador —Cmd+R sigue siendo
  // recargar— y con un diálogo abierto, que manda él.
  //
  // El manejador se registra UNA vez y lee el estado fresco por ref: si
  // dependiera de las conversaciones, cada correo que entra reengancharía el
  // listener.
  const atajoCursor = useRef(0);
  const atajosRef = useRef<(e: KeyboardEvent) => void>(() => undefined);
  const modalAbierto =
    ocupaOpen ||
    irAOpen ||
    limpiando !== null ||
    externalMailOpen ||
    (compose.open && !minimizado) ||
    preguntaFuera !== null ||
    filtersOpen ||
    labelsOpen ||
    aliasesOpen ||
    sharedOpen ||
    vacationOpen ||
    smimeIdentityOpen ||
    scheduledOpen ||
    signatureOpen ||
    templatesOpen ||
    foldersOpen ||
    purgeTarget !== null;
  // Lo que enseña la página de ajustes (la autorespuesta) se vuelve a leer al cerrar
  // cualquier editor: lo que se acaba de guardar es lo primero que se mira.
  const enAjustes = ajustesOpen && !offline;
  const [ajustesVersion, setAjustesVersion] = useState(0);
  useEffect(() => {
    if (!modalAbierto) setAjustesVersion((n) => n + 1);
  }, [modalAbierto]);

  // Responder/reenviar con el cuerpo COMPLETO citado, como el botón del lector:
  // con el extracto del sobre la cita saldría cortada a media frase.
  function replyToOpen(mode: ReplyMode): void {
    const email = threadMessages?.[0] ?? selectedConversation?.latest;
    if (!email) return;
    void getMessageBody(email.id)
      .then((b) => handleReply(email, mode, b.text))
      .catch(() => handleReply(email, mode));
  }

  // Volver a la lista deja el foco en la fila de lo que se cerró (o en la primera, si ya no
  // está): al desmontarse el lector caía en el `body` y había que recorrer la página entera.
  function cerrarLector(): void {
    const i = indiceAbierta;
    setSelectedThreadId(null);
    requestAnimationFrame(() => traerFila(Math.max(i, 0), true));
  }

  // La conversación cuyo «Más antigua» pidió la página siguiente: cuando llega, se
  // abre la que viene detrás de ella. Por ref y no por estado: no se pinta.
  const avanceTrasCargar = useRef<string | null>(null);
  const indiceAbierta = selectedConversation
    ? conversations.findIndex((c) => c.threadId === selectedConversation.threadId)
    : -1;

  /**
   * j/k y los botones «Más reciente»/«Más antigua» del lector: el mismo cálculo
   * (`pasoDelCursor`). `enfocar` es del teclado: el foco viaja a la fila. Un botón
   * del lector no se lo lleva —quien lo pulsa sigue leyendo, y en el teléfono la
   * lista ni se ve—; solo trae la fila a la vista.
   */
  function moverCursor(siguiente: boolean, enfocar: boolean): void {
    const paso = pasoDelCursor({
      total: conversations.length,
      actual: indiceAbierta,
      cursor: atajoCursor.current,
      siguiente,
      hayMas,
    });
    if (!paso) return;
    if (paso.tipo === 'cargar') {
      avanceTrasCargar.current = selectedConversation?.threadId ?? null;
      handleLoadMore();
      return;
    }
    const destino = conversations[paso.indice];
    if (!destino) return;
    atajoCursor.current = paso.indice;
    if (destino.threadId !== selectedConversation?.threadId) handleSelectConversation(destino);
    traerFila(paso.indice, enfocar);
  }

  /** Enfoca la fila `indice` de la lista o, sin `enfocar`, solo la trae a la vista. */
  function traerFila(indice: number, enfocar: boolean): void {
    const fila = document.querySelectorAll<HTMLElement>(`#${CONVERSATION_LIST_ID} [role="option"]`)[
      indice
    ];
    if (enfocar) fila?.focus();
    else fila?.scrollIntoView?.({ block: 'nearest' });
  }

  // Cuando la página pedida por «Más antigua» termina (llegue o falle), se sigue a la
  // conversación de detrás si la hay; si no trajo nada nuevo, el pendiente se olvida
  // y el botón queda como diga la lista. Si entretanto se abrió otra, también.
  useEffect(() => {
    const pendiente = avanceTrasCargar.current;
    if (!pendiente || cargandoMas) return;
    avanceTrasCargar.current = null;
    if (selectedThreadId !== pendiente) return;
    const i = conversations.findIndex((c) => c.threadId === pendiente);
    const siguiente = i >= 0 ? conversations[i + 1] : undefined;
    if (!siguiente) return;
    atajoCursor.current = i + 1;
    handleSelectConversation(siguiente);
    // Como `VerFila` en Fyne: la fila recién llegada, a la vista en la lista.
    traerFila(i + 1, false);
    // eslint-disable-next-line react-hooks/exhaustive-deps -- solo al llegar la página
  }, [conversations, cargandoMas]);

  // Fijar, si el hilo tiene algo en Recibidos (o ya está fijado: soltarlo, siempre). Lo de
  // una cuenta externa y lo de un buzón compartido no está en esa lista.
  const propiaAbierta =
    selectedConversation && conversacionPropia && !selectedConversation.threadId.startsWith('msg:')
      ? selectedConversation
      : null;
  const fijable =
    propiaAbierta !== null &&
    (fijadas.includes(propiaAbierta.threadId) ||
      idsDeLaEntrada(propiaAbierta, entradaId, enRecibidos).length > 0);
  // «Avisar si no responden»: solo si lo último del hilo lo ha escrito uno mismo.
  const loUltimo = threadMessages?.[0] ?? propiaAbierta?.latest;
  const seguible =
    propiaAbierta &&
    loUltimo &&
    direccionesPropias.some(
      (a) => a.toLowerCase() === (loUltimo.from[0]?.email ?? '').toLowerCase(),
    )
      ? {
          dias: seguimientos.find((x) => x.hilo === propiaAbierta.threadId)?.dias ?? null,
          desde: loUltimo.receivedAt,
          poner: (dias: number | null) => seguir(loUltimo, dias),
        }
      : null;

  // «Responder a todos por defecto»: solo cambia algo si el mensaje va a más gente.
  const respondeATodos =
    respuesta === 'todos' &&
    loUltimo !== undefined &&
    tieneMasDestinatarios(loUltimo, direccionesPropias);
  const recordatorioAbierto = propiaAbierta
    ? {
        cuando: recordatorios.find((r) => r.hilo === propiaAbierta.threadId)?.cuando ?? null,
        poner: (cuando: Date | null) => recordarHilo(propiaAbierta.threadId, cuando),
      }
    : null;

  // «Ir a…»: los destinos del lateral, en su orden.
  function verEtiqueta(l: Label): void {
    setAjustesOpen(false);
    setSelectedLabel(l);
    setSelectedMailbox(null);
    setSelectedExternal(null);
    leaveShared();
    setQuery('');
  }
  function buscarGuardada(consulta: string): void {
    setAjustesOpen(false);
    setQuery(consulta);
    setSelectedThreadId(null);
  }
  const destinosDeIrA: DestinoDeIrA[] = [
    ...mailboxes.map((m): DestinoDeIrA => ({
      id: `carpeta:${m.id}`,
      rotulo: mailboxLabel(t, m.name, m.role),
      icono: <Glyph name={mailboxGlyph(m.role)} size={16} />,
      ir: () => selectMailbox(m),
    })),
    ...labels.map((l): DestinoDeIrA => ({
      id: `etiqueta:${l.id}`,
      rotulo: l.name,
      icono: 'tag',
      ir: () => verEtiqueta(l),
    })),
    ...busquedas.guardadas.map((q): DestinoDeIrA => ({
      id: `busqueda:${q}`,
      rotulo: nombresDeBusqueda[q] ?? q,
      icono: 'search',
      ...(nombresDeBusqueda[q] ? { pista: q } : {}),
      ir: () => buscarGuardada(q),
    })),
  ];

  // Limpiar lo de un remitente: en el buzón propio, que es donde hay Recibidos que limpiar.
  const onLimpiar =
    !readOnly && !offline && viewKind !== 'external' && viewKind !== 'shared' && entradaId
      ? (direccion: string) => setLimpiando(direccion)
      : null;
  const limpiarHacia = (dest: Mailbox | null) =>
    dest
      ? (ids: string[]) => {
          setLimpiando(null);
          moverIds(ids, dest, new Map([[entradaId, ids]]));
        }
      : null;

  const vecinas = vecinasDeLaAbierta(conversations.length, indiceAbierta, hayMas);

  // Cuándo se pulsó la «g» de «ir a» (0, ninguna): la siguiente tecla decide la carpeta.
  const irPendiente = useRef(0);
  atajosRef.current = (e: KeyboardEvent): void => {
    // `modalAbierto` SIGUE, además de `esAtajoDeApp`: el estado sabe de diálogos
    // que esta app monta y que aún no han pintado su `role="dialog"`, y la
    // utilidad compartida sabe de menús y popovers que este estado no cuenta. Las
    // dos comprobaciones cubren cosas distintas.
    if (modalAbierto || !esAtajoDeApp(e)) return;
    // «g» y la letra de la carpeta («g i», Recibidos): antes que todo lo demás, porque
    // la segunda tecla es también un atajo suelto («a» responde a todos) y aquí manda
    // la «g». Vale también desde los ajustes, que ir a una carpeta cierra.
    const ahora = Date.now();
    const pendiente = irPendiente.current;
    irPendiente.current = 0;
    if (abreIrA(e.key, pendiente, ahora)) {
      e.preventDefault();
      setIrAOpen(true);
      return;
    }
    const rol = destinoDeIr(e.key, pendiente, ahora);
    if (rol) {
      const destino = mailboxes.find((m) => m.role === rol);
      if (destino) {
        e.preventDefault();
        selectMailbox(destino);
      }
      return;
    }
    if (e.key === 'g') {
      e.preventDefault();
      irPendiente.current = ahora;
      return;
    }
    // En la página de ajustes no hay lista ni lector: j/k, archivar o destacar
    // actuarían sobre una conversación que no se ve. Quedan la ayuda y redactar.
    if (enAjustes && e.key !== '?' && e.key !== 'c') return;
    const conv = selectedConversation;
    switch (e.key) {
      // «?» abre la hoja de atajos, que es donde se aprenden los demás. Shift
      // incluido: en un teclado español el signo pide Shift, y `esAtajoDeApp` ya
      // deja pasar la combinación porque no es un modificador de sistema.
      case '?':
        e.preventDefault();
        abrirHojaDeAtajos();
        return;
      case 'c':
        e.preventDefault();
        openCompose();
        return;
      case '/':
        // preventDefault o Firefox se queda con la barra de búsqueda rápida.
        e.preventDefault();
        setMobileSearchOpen(true);
        document.getElementById(SEARCH_INPUT_ID)?.focus();
        return;
      case 'j':
      case 'k': {
        if (conversations.length === 0) return;
        e.preventDefault();
        // Enfocar la fila la trae a la vista y mueve el tabindex de la lista: sin
        // esto, bajar más allá de lo visible sería navegar a ciegas.
        moverCursor(e.key === 'j', true);
        return;
      }
      // Volver a la lista. `u` y no Escape: Escape ya lo escuchan los diálogos y
      // los desplegables de @sytue/ui, y cerrar el hilo ADEMÁS de cerrar el menú
      // que estabas mirando es perder el sitio de dos en dos.
      case 'u':
        if (!conv) return;
        e.preventDefault();
        cerrarLector();
        return;
      case 'r':
      case 'a':
      case 'f':
        if (!conv) return;
        e.preventDefault();
        replyToOpen(
          e.key === 'f' ? 'forward' : e.key === 'a' || respondeATodos ? 'replyAll' : 'reply',
        );
        return;
      case 'F':
        if (!conv) return;
        e.preventDefault();
        setBuscarVez((n) => n + 1);
        return;
      case 's':
        if (!conv) return;
        e.preventDefault();
        handleToggleFlag(conv);
        return;
      case 'e':
        if (!conv || !onArchive) return;
        e.preventDefault();
        onArchive(conv);
        return;
      case '#':
        if (!conv || !onTrash) return;
        e.preventDefault();
        onTrash(conv);
        return;
      // «x» marca la conversación del cursor: la abierta, o la fila donde se quedó
      // j/k. Es la casilla de la fila, así que fija el ancla del rango igual que un clic.
      // Escape SOLO cuando hay algo marcado: los diálogos y menús ya lo escuchan, y
      // `esAtajoDeApp` deja fuera esos casos; sin selección no se toca.
      case 'x':
      case 'Escape': {
        const accion = atajoDeSeleccion(e.key, {
          conversaciones: conversations,
          abierta: conv?.threadId ?? null,
          cursor: atajoCursor.current,
          soloLectura: readOnly,
          marcadas: selected.size,
        });
        if (!accion) return;
        e.preventDefault();
        if (accion.tipo === 'marcar') toggleSelect(accion.threadId, accion.indice, false);
        else clearSelection();
        return;
      }
      // Los de Gmail que completan el triaje: `Mayús+I`/`Mayús+U` (leída/no leída),
      // «!» (spam) y «z» (el «Deshacer» del último aviso). Llegan con Shift, que
      // `esAtajoDeApp` deja pasar; «!» lo pide en casi todos los teclados.
      case 'I':
      case 'U':
      case '!':
      case 'z': {
        const accion = atajoDeTriaje(e.key, {
          conversaciones: conversations,
          abierta: conv ?? null,
          cursor: atajoCursor.current,
          soloLectura: readOnly,
          hayDeshacer: ultimoTriaje.current !== null,
        });
        if (!accion || (accion.tipo === 'spam' && !onSpam)) return;
        e.preventDefault();
        if (accion.tipo === 'deshacer') {
          if (ultimoTriaje.current) deshacerMovimientoDelAviso(ultimoTriaje.current);
        } else if (accion.tipo === 'spam') onSpam?.(accion.conversacion);
        else handleToggleSeen(accion.conversacion);
        return;
      }
      // «l» y «v» abren los menús del lector («Etiquetar», «Mover a…») pulsando su
      // disparador: el foco entra en el menú y las flechas lo recorren como con ratón.
      case 'l':
      case 'v': {
        if (readOnly || (!conv && selected.size === 0)) return;
        // Con algo marcado, los menús son los de la barra de lote.
        const selector = selected.size > 0 ? disparadorDelLote(e.key) : disparadorDeAtajo(e.key);
        const disparador = selector ? document.querySelector<HTMLElement>(selector) : null;
        if (!disparador) return;
        e.preventDefault();
        disparador.click();
        return;
      }
      default:
    }
  };

  useEffect(() => {
    const onKey = (e: KeyboardEvent): void => atajosRef.current(e);
    document.addEventListener('keydown', onKey);
    return () => document.removeEventListener('keydown', onKey);
  }, []);

  const sidebar = (
    <Sidebar
      // Sin «Redactar» en la cabecera: es el «+» flotante, en todos los anchos (ver el
      // `BotonFlotante` de abajo). Dos controles para lo mismo según el ancho era lo que
      // había, y producto pidió uno (2026-11-25).
      // Pie: indicador de cuota de almacenamiento. Se recarga con listTry (que se
      // incrementa tras enviar/guardar borradores), así refleja el uso sin recargar.
      footer={
        <div class="space-y-2">
          {/* «Trae tu correo»: el motor de migración existía entero y solo tenía puerta
              en la consola de administración. Quien abre el buzón vacío no va a pedirle
              a su administración que se lo migre. Se pinta solo si la organización tiene
              conectado un origen; al terminar, la lista se recarga sola. */}
          {/* También con el buzón en la bóveda (desde el 2026-12-06): la pasarela manda
              cada correo a `POST /api/v1/messages/import`, que lo sella en la cola
              cifrada de la cuenta como el SMTP, y el receptor (el núcleo en WASM) lo
              guarda en su carpeta con su fecha y sus marcas. Como en la app de Fyne. */}
          <ImportData domains={['mail', 'contacts']} onFinished={() => setListTry((n) => n + 1)} />
          <StorageMeter
            locale={locale}
            refreshKey={listTry + cuotaTry}
            {...(offline ? {} : { onAbrir: () => setOcupaOpen(true) })}
          />
        </div>
      }
    >
      <MailboxesSection
        t={t}
        mailboxes={arbol.unificados}
        accounts={arbol.cuentas}
        sytueFolders={mailboxes}
        sytueTitle={primaryAddr || t('nav.sytueMailbox')}
        selectedMailbox={
          enAjustes || selectedLabel || selectedShared || selectedExternal
            ? undefined
            : selectedMailbox?.id
        }
        // Con la página de ajustes abierta, la entrada activa es «Ajustes»: dos
        // `aria-current="page"` a la vez no dirían dónde se está.
        selectedExternal={enAjustes ? null : selectedExternal}
        onSelectSytue={(id) => {
          const m = mailboxes.find((box) => box.id === id);
          if (m) selectMailbox(m);
        }}
        onOpenFolder={(cuenta, carpeta) => selectExternal({ tipo: 'carpeta', cuenta, carpeta })}
        onOpenUnified={(rol) => selectExternal({ tipo: 'unificado', rol })}
      />
      <ExternalAccountsSection
        t={t}
        accounts={arbol.cuentas}
        error={external.error}
        selectedExternal={enAjustes ? null : selectedExternal}
        onRetry={external.retry}
        onOpen={(instanceId) => openExternal(instanceId)}
        onOpenFolder={(cuenta, carpeta) => selectExternal({ tipo: 'carpeta', cuenta, carpeta })}
        onAdd={() => openExternal()}
      />
      {/* Gestionar carpetas —crear, renombrar, borrar— va en el ENCABEZADO y no
          como un item más: pintado como carpeta se confundía con una, y la lista
          de carpetas es para carpetas. */}
      <SidebarSection
        title={t('nav.folders')}
        actions={
          !boxesError ? (
            <>
              <SidebarAction
                label={t('goTo.title')}
                icon={<Icon name="search" size={16} />}
                onClick={() => setIrAOpen(true)}
              />
              {!offline ? (
                <SidebarAction
                  label={t('nav.manageFolders')}
                  icon={<Icon name="settings" size={16} />}
                  onClick={() => setFoldersOpen(true)}
                />
              ) : null}
            </>
          ) : undefined
        }
      >
        {loadingBoxes ? (
          <div class="text-sidebar-fg-muted flex items-center justify-center gap-2 py-6">
            <Spinner size={16} label={t('nav.loadingFolders')} />
            {/* El Spinner ya anuncia el estado; el texto visible es redundante para SR. */}
            <span class="text-sm" aria-hidden="true">
              {t('common.loading')}
            </span>
          </div>
        ) : boxesError ? (
          <div class="flex flex-col items-start gap-3 px-2.5 py-3" role="alert">
            <p class="text-sidebar-fg flex items-start gap-2 text-sm">
              <Icon name="warning" size={16} class="mt-0.5 shrink-0" />
              {t('nav.foldersError')}
            </p>
            <Button
              size="sm"
              variant="secondary"
              // Sobre la tinta del menú, el aro del cromo: el azul se queda en 3,4:1.
              class="sytue-focus-ring-chrome"
              onClick={() => setBoxesTry((n) => n + 1)}
            >
              {t('common.retry')}
            </Button>
          </div>
        ) : mailboxes.length === 0 ? (
          <p class="text-sidebar-fg-muted px-2.5 py-3 text-sm">{t('nav.foldersEmpty')}</p>
        ) : (
          mailboxes.map((m) => (
            <SidebarItem
              key={m.id}
              label={mailboxLabel(t, m.name, m.role)}
              active={!enAjustes && selectedMailbox?.id === m.id}
              // «Pospuestos» sin contador: lo que hay ahí se apartó para no verlo
              // hasta su fecha, y un número en el lateral lo volvería a reclamar.
              // Borradores cuenta los que hay: ninguno está «sin leer».
              {...(m.role === 'drafts'
                ? {
                    count: m.totalEmails ?? 0,
                    countLabel: t('folders.messageCount', { count: m.totalEmails ?? 0 }),
                  }
                : m.unreadEmails && m.role !== 'snoozed'
                  ? { count: m.unreadEmails }
                  : {})}
              icon={<Glyph name={mailboxGlyph(m.role)} size={18} />}
              {...(!enAjustes && selectedMailbox?.id === m.id
                ? {
                    // Actualizar, SOLO en la carpeta que se está viendo: es la
                    // única lista que el botón puede recargar, y repetirlo en las
                    // seis convierte la barra en una hilera de iconos que hay que
                    // leer para saber cuál sirve.
                    action: (
                      <SidebarAction
                        label={t('nav.refresh')}
                        icon={
                          <Icon
                            name="rotate"
                            size={16}
                            // Gira mientras carga: sin eso, pulsar sobre una
                            // bandeja que no cambia no se distingue de un botón
                            // que no hace nada, y se pulsa otra vez.
                            class={loadingList ? 'animate-spin' : undefined}
                          />
                        }
                        disabled={loadingList}
                        onClick={() => {
                          setArribaVez((n) => n + 1);
                          setListTry((n) => n + 1);
                        }}
                      />
                    ),
                  }
                : {})}
              onClick={() => selectMailbox(m)}
            />
          ))
        )}
      </SidebarSection>
      <SidebarSection
        title={t('nav.labels')}
        actions={
          !offline ? (
            <SidebarAction
              label={t('nav.manageLabels')}
              icon={<Icon name="settings" size={16} />}
              onClick={() => setLabelsOpen(true)}
            />
          ) : undefined
        }
      >
        {labels.length === 0 && labelsLeidas === 'fallo' ? (
          <div class="flex flex-col items-start gap-2 px-2.5 py-2" role="alert">
            <p class="text-sidebar-fg text-sm">{t('labels.loadError')}</p>
            <Button
              size="sm"
              variant="secondary"
              class="sytue-focus-ring-chrome"
              onClick={() => setLabelsTry((n) => n + 1)}
            >
              {t('common.retry')}
            </Button>
          </div>
        ) : null}
        {labels.length === 0 && labelsLeidas === 'si' && !offline ? (
          <SidebarItem
            label={t('labels.emptyAction')}
            icon={<Icon name="plus" size={18} />}
            onClick={crearEtiqueta}
          />
        ) : null}
        {labels.map((l) => (
          <SidebarItem
            key={l.id}
            label={l.name}
            active={!enAjustes && selectedLabel?.id === l.id}
            {...(l.unreadEmails ? { count: l.unreadEmails } : {})}
            icon={
              <span class="grid h-[18px] w-[18px] place-items-center" aria-hidden="true">
                {/* Aro del color del texto del menú: un punto del tono del carril se
                    perdía sobre él. El par lo mide contraste-paleta.test.ts (≥3:1). */}
                <span
                  class="ring-sidebar-fg h-2.5 w-2.5 rounded-full ring-[1.5px]"
                  style={{ background: labelDot(l.color) }}
                />
              </span>
            }
            onClick={() => {
              if (selectedLabel?.id === l.id) setArribaVez((n) => n + 1);
              verEtiqueta(l);
            }}
          />
        ))}
      </SidebarSection>
      <BusquedasGuardadas
        t={t}
        guardadas={busquedas.guardadas}
        nombres={nombresDeBusqueda}
        activa={!enAjustes && inSearch ? query.trim() : null}
        onBuscar={buscarGuardada}
        onNombrar={(consulta, nombre) =>
          setNombresDeBusqueda(
            nombrarBusqueda(nombresDeBusqueda, busquedas.guardadas, consulta, nombre),
          )
        }
        onQuitar={quitarGuardada}
      />
      {sharedMailboxes.length > 0 ? (
        <SidebarSection title={t('nav.shared')}>
          {sharedMailboxes.map((sm) => (
            <SidebarItem
              key={sm.accountId}
              label={sm.address}
              active={!enAjustes && selectedShared?.accountId === sm.accountId}
              icon={<Icon name={sm.kind === 'shared' ? 'users' : 'user'} size={18} />}
              onClick={() => selectShared(sm)}
            />
          ))}
        </SidebarSection>
      ) : null}
      {!offline ? (
        <SidebarSection title={t('nav.sending')}>
          <SidebarItem
            label={t('nav.scheduled')}
            {...(programados
              ? {
                  count: programados.hayMas ? `${programados.cuantos}+` : programados.cuantos,
                  countLabel: t('folders.messageCount', { count: programados.cuantos }),
                }
              : {})}
            icon={<Glyph name="clock" size={18} />}
            onClick={() => setScheduledOpen(true)}
          />
        </SidebarSection>
      ) : null}
      {!offline ? (
        // Una sola puerta a la página de ajustes, y no las ocho entradas de antes:
        // plegadas se olvidaban y desplegadas hacían el lateral más largo que la
        // lista de carpetas, leyéndose como carpetas (design.md §8.4).
        <SidebarSection>
          <SidebarItem
            label={t('nav.settings')}
            active={enAjustes}
            icon={<Icon name="settings" size={18} />}
            onClick={() => setAjustesOpen(true)}
          />
        </SidebarSection>
      ) : null}
    </Sidebar>
  );

  return (
    <SytueShell
      currentApp="mail"
      user={user}
      hubBaseUrl={hubBaseUrl}
      accessToken={getAccessToken}
      // Sin esto la topbar (buscador global, cuenta, notificaciones, aviso de
      // «sin conexión») se queda en el idioma por defecto mientras el cuerpo va
      // en el del usuario: media pantalla en inglés y media en castellano.
      locale={locale}
    >
      <ToastBridge apiRef={toastRef} />
      {/* La topbar global ya la pinta la Sytue Shell: el AppShell ocupa el resto del viewport. */}
      <AppShell
        topbar={null}
        class="h-[calc(100dvh-var(--spacing-topbar))]!"
        sidebar={sidebar}
        // En <768px lista y lector no caben a la vez: la shell muestra uno u
        // otro, y sin conversación elegida se queda en la lista.
        detailOpen={Boolean(selectedConversation)}
        onBack={cerrarLector}
        title={enAjustes ? t('settings.title') : viewName}
        mobileBarActions={
          !enAjustes && !selectedConversation && !inSearch && (onMarkAllRead || onEmptyFolder) ? (
            <>
              {onMarkAllRead ? (
                <Button
                  size="sm"
                  variant="ghost"
                  iconOnly
                  class="rounded-full pointer-coarse:min-h-[max(44px,2.75rem)] pointer-coarse:min-w-[max(44px,2.75rem)]"
                  aria-label={t('list.markAllRead')}
                  title={t('list.markAllRead')}
                  leadingIcon={<Glyph name="read" size={18} />}
                  onClick={onMarkAllRead}
                />
              ) : null}
              {onEmptyFolder ? (
                <Button
                  size="sm"
                  variant="ghost"
                  iconOnly
                  class="text-danger-text rounded-full pointer-coarse:min-h-[max(44px,2.75rem)] pointer-coarse:min-w-[max(44px,2.75rem)]"
                  aria-label={t('purge.emptyFolder')}
                  title={t('purge.emptyFolder')}
                  leadingIcon={<Glyph name="trash" size={18} />}
                  onClick={onEmptyFolder}
                />
              ) : null}
            </>
          ) : undefined
        }
        secondaryPanelResize={{
          label: viewName || t('list.fallbackName'),
          storageKey: 'sytue.mail.panel-width',
        }}
        // En ajustes no hay lista: la página se lleva todo el ancho, también en el
        // teléfono (sin panel, AppShell enseña el detalle y no el turno lista/lector).
        secondaryPanel={
          enAjustes ? undefined : (
            <MessageList
              readOnly={readOnly}
              franja={
                selectedExternal ? (
                  <AvisoExterno
                    t={t}
                    error={externalError}
                    caidas={selectedExternal.tipo === 'unificado' && mezclaCaida}
                    pop3={
                      selectedExternal.tipo === 'carpeta' &&
                      cuentasExternas.get(selectedExternal.cuenta)?.provider === 'pop3'
                    }
                    onReconnect={
                      selectedExternal.tipo === 'carpeta'
                        ? () => openExternal(selectedExternal.cuenta)
                        : undefined
                    }
                  />
                ) : selectedShared && !offline ? (
                  <FranjaPeticion
                    endpoint={`/api/edit-requests?account=${encodeURIComponent(selectedShared.accountId)}`}
                    soloLectura={selectedShared.permission === 'read'}
                    puedeConceder={
                      selectedShared.permission === 'manage' ||
                      selectedShared.accountId === buzonDelAviso
                    }
                    pedida={selectedShared.editRequested ?? false}
                    mensaje={translate(locale, 'readOnly.sharedWithYou', {
                      name: selectedShared.displayName || selectedShared.address,
                    })}
                    locale={locale}
                    concedido="mail.access.granted"
                    recurso={selectedShared.accountId}
                    alConceder={() => setSharedTry((n) => n + 1)}
                  />
                ) : null
              }
              locale={locale}
              conversations={conversations}
              filtro={filtro}
              filterCounts={filterCounts}
              categoria={categoria}
              categoriaNoLeidos={categoriaNoLeidos}
              enBandejaEntrada={enBandejaEntrada}
              onCategoria={(c) => {
                setCategoria(c);
                clearSelection();
                atajoCursor.current = 0;
              }}
              mobileSearchOpen={mobileSearchOpen}
              onCloseMobileSearch={() => setMobileSearchOpen(false)}
              onFiltro={(f) => {
                setFiltro(f);
                clearSelection();
                atajoCursor.current = 0; // otra lista visible: j empieza por arriba, como en Fyne
              }}
              onMasFiltro={
                filtroEnTope
                  ? () => setPaginasFiltro(0)
                  : masFallido && hayMas
                    ? handleLoadMore
                    : null
              }
              loading={cargandoLista}
              // Si las CARPETAS no cargan, la lista también lo dice: en un teléfono el menú
              // lateral es un cajón cerrado y su aviso no se ve; la lista mostraba «No hay
              // correos en Correo», que es falso (medido el 2026-09-09 a 390 px).
              error={inSearch ? searchError : listError || boxesError}
              selectedThreadId={selectedThreadId}
              mailboxName={viewName}
              noLeidos={noLeidosDeLaVista}
              vista={inSearch ? `buscar:${query.trim()}` : `${viewKind}:${viewId ?? ''}`}
              arribaVez={arribaVez}
              sinConexion={offline}
              ambito={puedeAcotar ? { carpeta: viewName, solo: soloCarpeta } : null}
              onAmbito={(solo) => {
                setSoloCarpeta(solo);
                clearSelection();
                atajoCursor.current = 0;
              }}
              masFallido={masFallido}
              onMasSolo={pedirMasSolo}
              importantes={importantes}
              onEmptyFolder={onEmptyFolder}
              onMarkAllRead={onMarkAllRead}
              // Las etiquetas son de Sytue: una carpeta externa no las lleva.
              labels={selectedExternal?.tipo === 'carpeta' ? [] : labels}
              query={query}
              searchMode={inSearch}
              hasMore={hayMas}
              loadingMore={cargandoMas}
              onLoadMore={() => {
                setPaginasFiltro(0);
                handleLoadMore();
              }}
              onQueryChange={setQuery}
              onSelect={handleSelectConversation}
              onCompose={openCompose}
              onRetry={() =>
                boxesError
                  ? setBoxesTry((n) => n + 1)
                  : inSearch
                    ? setSearchTry((n) => n + 1)
                    : selectedShared
                      ? selectShared(selectedShared)
                      : setListTry((n) => n + 1)
              }
              onToggleFlag={handleToggleFlag}
              onToggleSeen={handleToggleSeen}
              gestoDerecha={gestoDe(lectura.swipeRight)}
              gestoIzquierda={gestoDe(lectura.swipeLeft)}
              onArchive={onArchive}
              onTrash={onTrash}
              onSpam={onSpam}
              onNotSpam={onNotSpam}
              enSpam={enSpam}
              rolCarpeta={rolCarpeta}
              selected={selected}
              onToggleSelect={toggleSelect}
              onToggleSelectAll={toggleSelectAll}
              onSelectOnly={seleccionarHilos}
              onClearSelection={descarga ? cancelarDescarga : clearSelection}
              onBatchStar={onBatchStar}
              batchDestacadas={todasDestacadas}
              batchDestinos={destinosDelLote}
              onBatchMove={onBatchMove}
              batchEstadoDeEtiqueta={estadoDeEtiquetaDelLote}
              onBatchDownload={descargable ? () => void descargarSeleccion() : null}
              batchDescarga={descarga}
              onBatchArchive={onBatchArchive}
              onBatchTrash={onBatchTrash}
              onBatchSpam={onBatchSpam}
              onBatchPurge={onBatchPurge}
              onBatchRead={() => onBatchSetSeen(true)}
              onBatchUnread={() => onBatchSetSeen(false)}
              onBatchLabel={onBatchLabel}
              pospuestos={pospuestos}
              fijadas={conFijadas}
              densidad={densidad}
              busquedas={busquedas}
              onBusquedas={guardarBusquedas}
              nombresDeBusqueda={nombresDeBusqueda}
              avisos={
                enRecibidos ? (
                  <AvisosDeRespuesta
                    t={t}
                    locale={locale}
                    avisos={avisosDeRespuesta}
                    recordatorios={recordatoriosALaVista}
                    onAbrir={setSelectedThreadId}
                    onQuitar={dejarDeSeguir}
                    onQuitarRecordatorio={(hilo) => recordarHilo(hilo, null)}
                  />
                ) : null
              }
            />
          )
        }
      >
        {enAjustes ? (
          <MailSettings
            t={t}
            locale={locale}
            signature={signature}
            version={ajustesVersion}
            undoSend={undoSend}
            onUndoSendChange={cambiarUndoSend}
            lectura={readingPrefs}
            onLecturaChange={cambiarLectura}
            confiados={confiados}
            onDejarDeConfiar={dejarDeConfiar}
            densidad={densidad}
            onDensidadChange={setDensidad}
            dispositivo={{ marcarLeido, tamanoTexto, respuesta, copiaParaMi }}
            onDispositivoChange={cambiarDispositivo}
            importantes={importantes}
            onQuitarImportante={(de) => setImportantes(importantes.filter((i) => i !== de))}
            onOpen={abrirAjuste}
          />
        ) : (
          <MessageReader
            readOnly={
              readOnly ||
              (selectedConversation ? sinAcciones(selectedConversation.latest.id) : false)
            }
            locale={locale}
            conversation={selectedConversation}
            threadMessages={threadMessages}
            onReply={handleReply}
            onQuickReply={handleQuickReply}
            onCompose={openCompose}
            onWriteTo={abrirRedactorPara}
            onToggleFlag={handleToggleFlag}
            onMarkUnread={handleToggleSeen}
            onCreateRule={crearReglaDesde}
            onBlock={onBlock}
            onSearchSender={(email) => {
              setQuery(componerConsulta({ ...OPCIONES_BUSQUEDA_VACIAS, de: email }));
              // Si ya se estaba buscando eso mismo (se abrió el hilo desde esos
              // resultados), la consulta no cambia y el efecto de búsqueda no cierra el
              // hilo: se cierra aquí, como hace Fyne al volver a buscar.
              setSelectedThreadId(null);
            }}
            onArchive={onArchive}
            onTrash={onTrash}
            onSpam={onSpam}
            onNotSpam={onNotSpam}
            enSpam={enSpam}
            onPurge={onPurge}
            onMove={handleMove}
            moveTargets={moveTargets}
            labels={labels}
            onToggleLabel={handleToggleLabel}
            cuerpoExterno={leerExterno}
            onSnooze={onSnooze}
            snoozedUntil={estadoAbierto?.snoozedUntil ?? null}
            onUnsnooze={posponible ? handleUnsnooze : null}
            muted={estadoAbierto?.muted === true}
            onMute={onMute}
            confianza={confianza}
            propias={direccionesPropias}
            onReenviarAdjunto={reenviarComoAdjunto}
            onUsarComoNuevo={usarComoNuevo}
            fijada={Boolean(selectedThreadId && fijadas.includes(selectedThreadId))}
            onFijar={fijable ? fijar : null}
            seguimiento={seguible}
            recordatorio={recordatorioAbierto}
            importante={importantes.includes((loUltimo?.from[0]?.email ?? '').trim().toLowerCase())}
            onImportante={alternarRemitenteImportante}
            onLimpiar={onLimpiar}
            {...(offline || readOnly ? {} : { onCrearEtiqueta: crearEtiqueta })}
            aTodos={respuesta === 'todos'}
            tamanoTexto={tamanoTexto}
            onTamanoTexto={setTamanoTexto}
            sinLeerAlAbrir={sinLeerAlAbrir}
            buscarVez={buscarVez}
            bajas={bajas}
            navegacion={{
              anterior: vecinas.anterior ? () => moverCursor(false, false) : null,
              siguiente: vecinas.siguiente ? () => moverCursor(true, false) : null,
              cargando: cargandoMas && avanceTrasCargar.current !== null,
            }}
          />
        )}
      </AppShell>
      {/* En escritorio (≥768px) Redactar es el «+» flotante habitual; en móvil (<768px)
          vive en la barra inferior flotante estilo modernized junto a «No leídos» y buscar.
          En Ajustes ninguno de los dos: no es la acción de la página, y el «+» tapaba su
          última fila (la «C» sigue redactando). */}
      {!enAjustes ? (
        <BotonFlotante
          label={t('nav.compose')}
          title={`${t('nav.compose')} (C)`}
          onClick={openCompose}
          class="max-md:hidden"
        />
      ) : null}
      {!enAjustes &&
      !selectedConversation &&
      !mobileSearchOpen &&
      !inSearch &&
      selected.size === 0 ? (
        <BarraFlotanteMovil
          locale={locale}
          unreadCount={unreadBadgeCount}
          unreadActive={filtro === 'noLeidas'}
          onToggleUnread={() => {
            setFiltro((f) => (f === 'noLeidas' ? 'todas' : 'noLeidas'));
            clearSelection();
            atajoCursor.current = 0;
          }}
          onSearch={() => setMobileSearchOpen(true)}
          onCompose={openCompose}
        />
      ) : null}

      <ComposeModal
        key={vezRedactor}
        locale={locale}
        open={compose.open}
        ownerId={user.id}
        initial={compose.draft}
        draftId={compose.draftId ?? null}
        draftMailboxId={draftsMailboxId}
        signature={signature}
        initialDriveAttachments={compose.driveAttachments}
        fromOptions={fromOptions}
        externalAccounts={cuentasDelRedactor}
        undoSeconds={undoSend ?? DEFAULT_UNDO_SEND}
        templates={templates}
        firmas={firmas}
        aceptaFuera={aceptaFuera}
        onMinimizar={setMinimizado}
        cerrarRef={cerrarRedactor}
        onClose={() => {
          setMinimizado(false);
          setCompose({ open: false });
        }}
        onSaved={trasGuardarBorrador}
        onUndoSend={handleUndoSend}
        onAnswered={handleAnswered}
        onEnviarYArchivar={
          onArchive
            ? (id) => {
                const conv = conversations.find((c) => c.messages.some((m) => m.id === id));
                if (conv) onArchive(conv);
              }
            : undefined
        }
      />

      <FiltersModal
        locale={locale}
        open={filtersOpen}
        mailboxes={mailboxes}
        initial={filtersInitial}
        onAplicada={() => {
          refreshList();
          refreshMailboxCounts();
        }}
        onClose={() => {
          setFiltersOpen(false);
          setFiltersInitial(undefined);
        }}
      />
      {externalMailOpen ? (
        <ExternalMail
          t={t}
          {...(externalInstance ? { initialInstance: externalInstance } : {})}
          onAccounts={(items) => {
            external.update(items);
            setCuentasDelDialogo(items);
            // La cuenta a la vista se desconectó: se vuelve a la Entrada de Sytue.
            const entrada = mailboxes.find((m) => m.role === 'inbox');
            if (vistaSinCuenta(selectedExternal, items) && entrada) selectMailbox(entrada);
          }}
          onOpenAccount={(account, conectada) => {
            setCuentasDelDialogo((previas) => [
              ...previas.filter((c) => c.instance_id !== account.instance_id),
              account,
            ]);
            closeExternal();
            // Su Entrada en el panel: la carpeta vacía la elige al cargar, y el
            // lateral despliega la cuenta para que se vea elegida.
            selectExternal({ tipo: 'carpeta', cuenta: account.instance_id, carpeta: '' });
            // Al terminar el alta (fase B, punto 7) el diálogo ya no está: se dice
            // qué cuenta quedó conectada, también al volver a iniciar sesión.
            if (conectada)
              toastRef.current?.notify({
                tone: 'success',
                title: t('externalMail.connected', {
                  account: account.address || account.name,
                }),
              });
          }}
          onClose={closeExternal}
        />
      ) : null}

      <LabelsModal
        locale={locale}
        open={labelsOpen}
        paraCrear={creandoEtiqueta}
        onClose={() => {
          setLabelsOpen(false);
          setCreandoEtiqueta(false);
        }}
        onChanged={() => setLabelsTry((n) => n + 1)}
      />

      <AliasesModal
        locale={locale}
        open={aliasesOpen}
        onClose={() => setAliasesOpen(false)}
        onChanged={() => setAliasesTry((n) => n + 1)}
      />

      <SharedMailboxesModal
        locale={locale}
        open={sharedOpen}
        onClose={() => setSharedOpen(false)}
        onChanged={() => setSharedTry((n) => n + 1)}
      />

      <VacationModal locale={locale} open={vacationOpen} onClose={() => setVacationOpen(false)} />
      <TemplatesModal
        locale={locale}
        open={templatesOpen}
        onClose={() => setTemplatesOpen(false)}
        onChanged={() => setTemplatesTry((n) => n + 1)}
      />
      <SmimeIdentityModal
        locale={locale}
        open={smimeIdentityOpen}
        onClose={() => setSmimeIdentityOpen(false)}
      />

      <ScheduledModal
        locale={locale}
        open={scheduledOpen}
        onClose={() => setScheduledOpen(false)}
        onCambio={contarProgramados}
        onIrABorradores={() => {
          setScheduledOpen(false);
          const borradores = mailboxes.find((m) => m.role === 'drafts');
          if (borradores) selectMailbox(borradores);
        }}
      />

      <IrA t={t} open={irAOpen} destinos={destinosDeIrA} onClose={() => setIrAOpen(false)} />
      <LimpiarRemitente
        t={t}
        direccion={limpiando}
        entradaId={entradaId}
        onArchivar={limpiarHacia(archiveBox)}
        onTirar={limpiarHacia(trashBox)}
        onClose={() => setLimpiando(null)}
      />
      <LoQueOcupa
        t={t}
        locale={locale}
        open={ocupaOpen}
        carpetas={mailboxes}
        onAbrir={(m) => {
          setOcupaOpen(false);
          setAjustesOpen(false);
          setSelectedThreadId(m.threadId);
        }}
        onTirar={
          trashBox
            ? (m, volver) =>
                moverIds(
                  [m.id],
                  trashBox,
                  new Map(m.mailboxId ? [[m.mailboxId, [m.id]]] : []),
                  undefined,
                  volver,
                )
            : null
        }
        onClose={() => setOcupaOpen(false)}
      />

      <FoldersModal
        locale={locale}
        open={foldersOpen}
        mailboxes={mailboxes}
        onChanged={handleFoldersChanged}
        onClose={() => setFoldersOpen(false)}
      />

      <SignatureModal
        t={t}
        open={signatureOpen}
        value={signature}
        saving={savingSignature}
        onSave={persistSignature}
        firmas={firmas}
        onFirmas={setFirmas}
        direcciones={fromOptions}
        onClose={() => setSignatureOpen(false)}
      />
      <ConfirmDialog
        open={preguntaFuera !== null}
        onClose={() => preguntaFuera?.responder(false)}
        onConfirm={() => preguntaFuera?.responder(true)}
        title={t('compose.externalTitle')}
        confirmLabel={t('compose.noSubjectSend')}
      >
        <p class="text-text text-sm leading-relaxed [overflow-wrap:anywhere]">
          {t('compose.externalBody', {
            domains: formatList(locale, preguntaFuera?.dominios ?? []),
          })}
        </p>
      </ConfirmDialog>

      {/* Confirmación del borrado definitivo. Se pregunta SIEMPRE, también con un
          solo mensaje: no hay papelera detrás de la papelera y el «deshacer» de la
          barra tampoco alcanza aquí. Dice cuántos van a caer, que es lo que la
          gente no ve cuando borra un hilo entero desde el lector. */}
      <Modal
        open={emptyFolderOpen}
        onClose={() => (emptying ? undefined : setEmptyFolderOpen(false))}
        title={t('purge.emptyFolder')}
        size="sm"
        footer={
          <>
            <Button variant="ghost" disabled={emptying} onClick={() => setEmptyFolderOpen(false)}>
              {t('common.cancel')}
            </Button>
            <Button variant="danger" loading={emptying} onClick={() => void vaciarCarpeta()}>
              {t('purge.emptyFolder')}
            </Button>
          </>
        }
      >
        <p class="text-text text-sm">
          {t('purge.emptyFolderBody', {
            count: selectedMailbox?.totalEmails ?? 0,
            name: viewName,
          })}
        </p>
      </Modal>
      <Modal
        open={purgeTarget !== null}
        onClose={() => (purging ? undefined : setPurgeTarget(null))}
        title={t('purge.title')}
        size="sm"
        footer={
          <>
            <Button variant="ghost" disabled={purging} onClick={() => setPurgeTarget(null)}>
              {t('common.cancel')}
            </Button>
            <Button variant="danger" loading={purging} onClick={confirmPurge}>
              {t('purge.confirm')}
            </Button>
          </>
        }
      >
        <p class="text-text text-sm">
          {t('purge.body', {
            count: (purgeTarget ?? []).reduce((n, c) => n + c.messages.length, 0),
          })}
        </p>
      </Modal>
    </SytueShell>
  );
}
