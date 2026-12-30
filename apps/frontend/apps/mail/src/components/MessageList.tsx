/**
 * MessageList — lista de CONVERSACIONES tipo Gmail/Superhuman con el design
 * system Sytue (List/ListItem de @sytue/ui). Cabecera densa con la carpeta y su
 * conteo; fila de tres lineas (remitente · asunto · extracto) con punto de
 * no-leido, avatar del remitente, contador de mensajes del hilo, fecha y clip de
 * adjunto. Paginacion por scroll infinito (sentinel IntersectionObserver + boton
 * de respaldo accesible). Estados de carga (Skeleton con la geometria real de la
 * fila), error (con reintento) y vacio (EmptyState con accion de redactar).
 * docs/design.md §3.7 / §3.17.
 */
import type { JSX } from 'preact';
import { useEffect, useLayoutEffect, useRef } from 'preact/hooks';
import {
  Avatar,
  Button,
  Dropdown,
  Input,
  List,
  ListItem,
  FlechasTira,
  mascaraScrollX,
  revelarEnTira,
  MenuItem,
  Skeleton,
  Spinner,
  EmptyState,
  Icon,
  SectionHeader,
  cx,
  Checkbox,
  Resaltado,
  useScrollRestante,
} from '@sytue/ui';
import { formatList, type Locale } from '@sytue/i18n';
import { useI18n } from '@sytue/i18n/preact';
import { useT, type MailMessageKey } from '../i18n/index.js';
import { senderLogoUrl, type Label, type Mailbox, type SwipeAction } from '../client/mailApi.js';
import type { AccionDeslizar, SpotName } from '@sytue/ui';
import {
  FILTROS_RAPIDOS,
  ROLES_SALIENTES,
  fullDate,
  grupoDeFecha,
  quienDeLaFila,
  shortDate,
  conversationLabels,
  esDeImportante,
  fechaDeOrden,
  labelDot,
  type Conversation,
  type FiltroRapido,
  type GrupoDeFecha,
} from './utils.js';
import type { Busquedas, Densidad } from '../client/enElDispositivo.js';
import { Glyph } from './glyphs.js';
import { CATEGORIAS_BANDEJA, type CategoriaBandeja } from './categorias.js';
import { AvisoConReintento } from './AvisoConReintento.js';
import { BatchActionBar } from './BatchActionBar.js';
import type { EstadoDeEtiqueta } from './MenusDeDestino.js';
import { PanelOpcionesBusqueda } from './PanelOpcionesBusqueda.js';

/**
 * Lo que hace deslizar una fila con el dedo hacia un lado (Ajustes → Lectura). El
 * padre lo da ya resuelto: null si en esta vista esa acción no existe (no se archiva
 * desde Archivo) o la cuenta eligió «nada».
 */
export interface GestoDeFila {
  accion: Exclude<SwipeAction, 'none'>;
  hacer: (conv: Conversation) => void;
}

interface Props {
  /** Deslizar a la derecha / a la izquierda en el móvil (por defecto archivar / papelera). */
  gestoDerecha?: GestoDeFila | null;
  gestoIzquierda?: GestoDeFila | null;
  /** Oculta cualquier acción que necesite confirmar estado en el servidor. */
  readOnly?: boolean;
  /** La franja de solo lectura del buzón compartido, bajo la cabecera. */
  franja?: JSX.Element | null;
  /** Idioma ya negociado en el servidor; llega por props desde la isla raíz. */
  locale: Locale;
  conversations: Conversation[];
  /** Filtro rápido activo (la lista ya llega filtrada) y su cambio. */
  filtro: FiltroRapido;
  onFiltro: (filtro: FiltroRapido) => void;
  /** Conteos vivos de cada filtro rápido sobre la lista cargada (opcional). */
  filterCounts?: Record<Exclude<FiltroRapido, 'todas'>, number> | undefined;
  /** Los remitentes importantes: su marca en la fila y, si hay alguno, su filtro. */
  importantes?: readonly string[];
  /** Categoría activa de la bandeja de entrada en móvil (estilo modernized). */
  categoria?: CategoriaBandeja | undefined;
  onCategoria?: ((categoria: CategoriaBandeja) => void) | undefined;
  /** No leídos por categoría de la bandeja para pintar el punto indicador. */
  categoriaNoLeidos?: Record<CategoriaBandeja, number> | undefined;
  /** Verdadero en la bandeja de entrada (sin búsqueda): muestra las píldoras de categoría en móvil. */
  enBandejaEntrada?: boolean | undefined;
  /** Barra de búsqueda móvil desplegada desde la lupa inferior. */
  mobileSearchOpen?: boolean | undefined;
  onCloseMobileSearch?: (() => void) | undefined;
  /**
   * El filtro ya pidió sus páginas automáticas sin encontrar nada y quedan más: el
   * vacío ofrece «Cargar más» (otra tanda) en lugar de «Ver todas», que sigue a mano
   * pulsando el filtro activo de la franja.
   */
  onMasFiltro?: (() => void) | null;
  loading: boolean;
  /** Fallo al cargar la carpeta: estado de error con reintento. */
  error: boolean;
  /** No hay red: el fallo al cargar lo dice en vez de parecer del servicio. */
  sinConexion?: boolean;
  selectedThreadId: string | null;
  mailboxName: string;
  /** Los no leídos de la carpeta entera, como en el lateral. null: contar los que se ven. */
  noLeidos?: number | null;
  /** Qué se está viendo (carpeta, etiqueta o búsqueda): cada una recuerda su sitio. */
  vista?: string;
  /** Al cambiar, la lista vuelve arriba (actualizar, o pulsar la carpeta en la que se está). */
  arribaVez?: number;
  /** «Solo en Recibidos», para lo buscado desde una carpeta. null: no se ofrece. */
  ambito?: { carpeta: string; solo: boolean } | null;
  onAmbito?: ((solo: boolean) => void) | undefined;
  /** «Vaciar carpeta» (papelera y spam): borra definitivamente todo lo que hay. */
  onEmptyFolder?: (() => void) | null | undefined;
  /** «Marcar todo como leído» de la carpeta entera; el padre lo da solo si hay no leídos. */
  onMarkAllRead?: (() => void) | null | undefined;
  /** Texto de búsqueda (controlado por el padre). */
  query: string;
  /** Se están mostrando resultados de búsqueda, no la carpeta. */
  searchMode: boolean;
  /** Hay más páginas por cargar (scroll infinito). */
  hasMore: boolean;
  /** Se está cargando la página siguiente. */
  loadingMore: boolean;
  onLoadMore: () => void;
  /** Lo mismo al llegar al final de la lista; sin él, `onLoadMore`. */
  onMasSolo?: (() => void) | undefined;
  /** La página siguiente falló: se dice, y no se vuelve a pedir sola. */
  masFallido?: boolean;
  onQueryChange: (value: string) => void;
  onSelect: (conv: Conversation) => void;
  /** Abre la redaccion (CTA del estado vacio). */
  onCompose: () => void;
  /** Reintenta la carga tras un error. */
  onRetry: () => void;
  /** Acciones de triaje de fila (aparecen al hover/foco); operan sobre el hilo. */
  onToggleFlag: (conv: Conversation) => void;
  onToggleSeen: (conv: Conversation) => void;
  /** null oculta la acción (no hay carpeta destino o ya estamos en ella). */
  onArchive: ((conv: Conversation) => void) | null;
  onTrash: ((conv: Conversation) => void) | null;
  /** «Marcar como spam» / «No es spam» (null oculta la acción según la carpeta). */
  onSpam: ((conv: Conversation) => void) | null;
  onNotSpam: ((conv: Conversation) => void) | null;
  /** La carpeta es la de spam: sin logos de remitente (ver la fila). */
  enSpam?: boolean;
  /**
   * El rol de la carpeta a la vista (ni búsqueda ni etiqueta): en lo que sale (Enviados,
   * Borradores, Salida) la fila dice a quién va, y Recibidos, Spam y la Papelera tienen
   * su propio vacío.
   */
  rolCarpeta?: string | undefined;
  /** Registro de etiquetas de la cuenta, para pintar los chips de cada fila. */
  labels: Label[];
  /**
   * En «Pospuestos»: hasta cuándo está pospuesto cada hilo (threadId → ISO). La fila
   * enseña entonces cuándo VUELVE en lugar de cuándo llegó.
   */
  pospuestos?: Map<string, string> | null | undefined;
  /** Los hilos fijados de esta vista, que ya llegan delante; llevan su propio grupo. */
  fijadas?: ReadonlySet<string> | null | undefined;
  /** Compacta: sin el extracto y con menos aire, para ver más de un vistazo. */
  densidad?: Densidad;
  /** Lo que va encima de las filas y se desplaza con ellas (los envíos sin respuesta). */
  avisos?: JSX.Element | null;
  /** Búsquedas recientes y guardadas, para el panel de opciones. */
  busquedas?: Busquedas | undefined;
  onBusquedas?: ((busquedas: Busquedas) => void) | undefined;
  nombresDeBusqueda?: Readonly<Record<string, string>> | undefined;
  // ---- Multiselección + acciones en lote ----
  /** threadIds seleccionados (para checkbox por fila y barra de lote). */
  selected: Set<string>;
  /** Alterna la selección de un hilo; shift-click selecciona el rango desde el ancla. */
  onToggleSelect: (threadId: string, index: number, shift: boolean) => void;
  /** Alterna «seleccionar todo» (indeterminate cuando hay selección parcial). */
  onToggleSelectAll: () => void;
  /** Selecciona estas en lugar de las que hubiera. */
  onSelectOnly?: (threadIds: string[]) => void;
  /** Limpia la selección. */
  onClearSelection: () => void;
  /** Acciones en lote sobre la selección (null oculta la acción según la vista). */
  onBatchArchive: (() => void) | null;
  onBatchTrash: (() => void) | null;
  onBatchSpam: (() => void) | null;
  /** Borrado definitivo de la selección (solo en papelera/spam). */
  onBatchPurge: (() => void) | null;
  onBatchRead: () => void;
  onBatchUnread: () => void;
  onBatchLabel: (labelId: string, poner: boolean) => void;
  onBatchStar?: () => void;
  batchDestacadas?: boolean;
  /** A dónde puede ir la selección entera. */
  batchDestinos?: readonly Mailbox[];
  onBatchMove?: (carpeta: Mailbox) => void;
  batchEstadoDeEtiqueta?: (labelId: string) => EstadoDeEtiqueta;
  onBatchDownload?: (() => void) | null;
  batchDescarga?: { hechos: number; total: number } | null;
}

/**
 * Dónde se quedó cada vista, mientras dure la página: la primera fila a la vista y cuánto
 * asomaba. Por hilo y no en píxeles, que con correo nuevo encima caería en otra fila.
 */
const lugares = new Map<string, { hilo: string; asoma: number }>();

/**
 * Anclas estables para los atajos de teclado de la app (MailApp los busca por
 * id): el campo de búsqueda («/») y el listbox de conversaciones, cuyas filas
 * recorren j/k. Van aquí, junto a lo que las pinta, para que renombrar el
 * marcado obligue a mirar el atajo.
 */
export const SEARCH_INPUT_ID = 'mail-search';

/**
 * El vacío de las carpetas que dicen algo propio al quedarse sin nada: Recibidos vacío es
 * estar al día, con la ilustración de «hecho»; en Spam y la Papelera «Redactar» no pinta
 * nada —nadie escribe un correo para que acabe ahí—. Las demás llevan el de siempre.
 * Fyne: `vacioDeCarpeta`.
 */
const VACIO_POR_ROL: Partial<
  Record<
    string,
    { titulo: MailMessageKey; descripcion: MailMessageKey; spot: SpotName; redactar: boolean }
  >
> = {
  inbox: {
    titulo: 'list.inboxEmptyTitle',
    descripcion: 'list.inboxEmptyDescription',
    spot: 'allDone',
    redactar: true,
  },
  junk: {
    titulo: 'list.junkEmptyTitle',
    descripcion: 'list.junkEmptyDescription',
    spot: 'emptyMail',
    redactar: false,
  },
  trash: {
    titulo: 'list.trashEmptyTitle',
    descripcion: 'list.trashEmptyDescription',
    spot: 'emptyMail',
    redactar: false,
  },
};

/** Rótulo de cada filtro rápido (el de «todas» no se pinta: es pulsar el activo). */
const ROTULO_FILTRO = {
  todas: 'filter.showAll',
  noLeidas: 'filter.unread',
  destacadas: 'filter.starred',
  conAdjuntos: 'filter.attachments',
  importantes: 'vip.filter',
} as const satisfies Record<FiltroRapido, string>;

const ROTULO_CATEGORIA = {
  principal: 'category.primary',
  social: 'category.social',
  promociones: 'category.promotions',
  boletines: 'category.newsletters',
} as const satisfies Record<CategoriaBandeja, MailMessageKey>;

const GLIFO_CATEGORIA = {
  principal: 'inboxTray',
  social: 'users',
  promociones: 'megaphone',
  boletines: 'newsletter',
} as const;

const ROTULO_GRUPO = {
  today: 'list.group.today',
  yesterday: 'list.group.yesterday',
  thisWeek: 'list.group.thisWeek',
  thisMonth: 'list.group.thisMonth',
  older: 'list.group.older',
  pinned: 'list.group.pinned',
} as const satisfies Record<GrupoDeFecha | 'pinned', MailMessageKey>;
export const CONVERSATION_LIST_ID = 'mail-conversations';

/**
 * Botón de acción de fila: icon-only, para el triaje al hover (no selecciona la fila).
 *
 * `size="xs"` (24 px, el suelo de WCAG 2.5.8 y la talla que Button documenta para el
 * cromo denso) y NO `size="sm"` con un `h-6 w-6` encima. Eso último es lo que había, y
 * no hacía nada: dos utilidades de la misma familia no se resuelven por el orden de la
 * cadena de clases sino por el de la hoja generada, donde `.h-8` va DESPUÉS de `.h-6`.
 * O sea que los botones medían 32 px dentro de una franja de 24 —y el `truncate` del
 * ListItem, que es `overflow:hidden`, les cortaba el borde inferior y el fondo del
 * hover, que salía como un rectángulo partido.
 */
function RowAction({
  label,
  pressed,
  onAct,
  children,
  class: cls,
}: {
  label: string;
  pressed?: boolean | undefined;
  onAct: () => void;
  children: JSX.Element;
  class?: string | undefined;
}): JSX.Element {
  return (
    <Button
      size="xs"
      variant="ghost"
      iconOnly
      class={cls}
      aria-label={label}
      title={label}
      aria-pressed={pressed}
      leadingIcon={children}
      onClick={(e: MouseEvent) => {
        e.stopPropagation(); // no seleccionar la fila al accionar
        onAct();
      }}
    />
  );
}

/** La franja que se descubre al deslizar: rótulo, icono y color de la acción. */
function accionDeslizar(
  t: ReturnType<typeof useT>,
  gesto: GestoDeFila | null | undefined,
  conv: Conversation,
): AccionDeslizar | null {
  if (!gesto) return null;
  const alSoltar = () => gesto.hacer(conv);
  switch (gesto.accion) {
    case 'archive':
      return {
        etiqueta: t('action.archive'),
        icono: <Glyph name="archive" size={18} />,
        tono: 'success',
        alSoltar,
      };
    case 'trash':
      return {
        etiqueta: t('action.trash'),
        icono: <Glyph name="trash" size={18} />,
        tono: 'danger',
        alSoltar,
      };
    case 'read':
      return {
        etiqueta: conv.unread ? t('action.markRead') : t('action.markUnread'),
        icono: <Glyph name={conv.unread ? 'read' : 'unread'} size={18} />,
        tono: 'info',
        alSoltar,
      };
  }
}

const NADIE: readonly string[] = [];
const SIN_CARPETAS: readonly Mailbox[] = [];

/** Las filas pintadas, una por conversación y en el mismo orden. */
const filasDe = (raiz: HTMLElement): NodeListOf<HTMLElement> =>
  raiz.querySelectorAll<HTMLElement>(`#${CONVERSATION_LIST_ID} [role="option"]`);

export function MessageList({
  gestoDerecha = null,
  gestoIzquierda = null,
  readOnly = false,
  franja = null,
  locale,
  conversations,
  filtro,
  onFiltro,
  filterCounts,
  categoria = 'principal',
  onCategoria,
  categoriaNoLeidos,
  enBandejaEntrada = false,
  mobileSearchOpen = false,
  onCloseMobileSearch,
  onMasFiltro,
  importantes = NADIE,
  loading,
  error,
  sinConexion = false,
  selectedThreadId,
  mailboxName,
  noLeidos = null,
  vista = '',
  arribaVez = 0,
  ambito = null,
  onAmbito,
  onEmptyFolder,
  onMarkAllRead,
  query,
  searchMode,
  hasMore,
  loadingMore,
  onLoadMore,
  onMasSolo = onLoadMore,
  masFallido = false,
  onQueryChange,
  onSelect,
  onCompose,
  onRetry,
  onToggleFlag,
  onToggleSeen,
  onArchive,
  onTrash,
  onSpam,
  onNotSpam,
  enSpam = false,
  rolCarpeta,
  labels,
  selected,
  onToggleSelect,
  onToggleSelectAll,
  onSelectOnly = () => undefined,
  onClearSelection,
  onBatchArchive,
  onBatchTrash,
  onBatchSpam,
  onBatchPurge,
  onBatchRead,
  onBatchUnread,
  onBatchLabel,
  onBatchStar = () => undefined,
  batchDestacadas = false,
  batchDestinos = SIN_CARPETAS,
  onBatchMove = () => undefined,
  batchEstadoDeEtiqueta = () => false,
  onBatchDownload = null,
  batchDescarga = null,
  pospuestos = null,
  fijadas = null,
  densidad = 'comoda',
  avisos = null,
  busquedas,
  onBusquedas,
  nombresDeBusqueda,
}: Props): JSX.Element {
  const t = useT(locale);
  const { t: tc } = useI18n();
  const compacta = densidad === 'compacta';
  const unreadCount = noLeidos ?? conversations.reduce((n, c) => (c.unread ? n + 1 : n), 0);
  const name = mailboxName || t('list.fallbackName');
  const heading = searchMode ? t('list.searchResults') : name;
  // Lo buscado se marca en los resultados, como en Notes; fuera de la búsqueda la
  // caja puede tener texto a medio teclear que todavía no ha filtrado nada.
  const resalte = searchMode ? query : '';
  const count = conversations.length;
  const vacioPropio = searchMode ? undefined : VACIO_POR_ROL[rolCarpeta ?? ''];

  // Selección: cuántas de las conversaciones VISIBLES están seleccionadas (ignora
  // ids ya no visibles, p. ej. tras mover). Alimenta el checkbox «seleccionar
  // todo» (indeterminate) y la barra de lote.
  const selectedCount = conversations.reduce((n, c) => (selected.has(c.threadId) ? n + 1 : n), 0);
  const allSelected = count > 0 && selectedCount === count;
  const someSelected = selectedCount > 0 && !allSelected;
  const selectionActive = !readOnly && selectedCount > 0;

  // Scroll infinito: observa un sentinel al final del scroller y pide más al
  // acercarse (rootMargin 200px). El botón de respaldo cubre teclado/sin-IO.
  const scrollRef = useRef<HTMLDivElement>(null);
  const sentinelRef = useRef<HTMLDivElement>(null);
  const barraFiltros = useScrollRestante<HTMLDivElement>();
  const barraCategorias = useScrollRestante<HTMLDivElement>();
  useEffect(() => {
    if (!mobileSearchOpen) return;
    const el = document.getElementById(SEARCH_INPUT_ID);
    if (el instanceof HTMLInputElement) el.focus();
  }, [mobileSearchOpen]);
  // La categoría elegida, a la vista: quedaba detrás del difuminado y nada decía por qué
  // faltaban conversaciones. En Fyne, `ui.TiraDeslizable.Elegido`.
  const { ref: tiraCategorias } = barraCategorias;
  useEffect(() => {
    const tira = tiraCategorias.current;
    const elegida = tira?.querySelector<HTMLElement>('[aria-pressed="true"]');
    if (tira && elegida) revelarEnTira(tira, elegida);
  }, [tiraCategorias, categoria, filtro]);
  useEffect(() => {
    const root = scrollRef.current;
    const target = sentinelRef.current;
    if (!root || !target || !hasMore || loading || masFallido) return;
    const obs = new IntersectionObserver(
      (entries) => {
        if (entries.some((e) => e.isIntersecting)) onMasSolo();
      },
      { root, rootMargin: '200px' },
    );
    obs.observe(target);
    return () => obs.disconnect();
  }, [hasMore, loading, loadingMore, masFallido, count, onMasSolo]);

  // Volver a una carpeta la deja donde estaba. Arriba solo si se pide (`arribaVez`).
  const colocada = useRef<string | null>(null);
  const arribaVista = useRef(arribaVez);
  function recordarSitio(): void {
    const raiz = scrollRef.current;
    // Escondida (el lector en el teléfono) o a medio cargar, lo que mida no vale.
    if (!raiz || loading || raiz.clientHeight === 0) return;
    const tope = raiz.getBoundingClientRect().top;
    const filas = [...filasDe(raiz)];
    const i = filas.findIndex((fila) => fila.getBoundingClientRect().bottom > tope);
    const hilo = conversations[i]?.threadId;
    if (raiz.scrollTop === 0 || !hilo) lugares.delete(vista);
    else lugares.set(vista, { hilo, asoma: filas[i]!.getBoundingClientRect().top - tope });
  }
  useLayoutEffect(() => {
    const raiz = scrollRef.current;
    if (!raiz) return;
    if (arribaVista.current !== arribaVez) {
      arribaVista.current = arribaVez;
      lugares.delete(vista);
      raiz.scrollTop = 0;
    }
    if (loading) {
      colocada.current = null;
      return;
    }
    if (colocada.current === vista || count === 0) return;
    colocada.current = vista;
    const lugar = lugares.get(vista);
    const fila = lugar
      ? filasDe(raiz)[conversations.findIndex((c) => c.threadId === lugar.hilo)]
      : undefined;
    raiz.scrollTop =
      lugar && fila
        ? raiz.scrollTop +
          fila.getBoundingClientRect().top -
          raiz.getBoundingClientRect().top -
          lugar.asoma
        : 0;
    // eslint-disable-next-line react-hooks/exhaustive-deps -- al cambiar de vista o acabar de cargar
  }, [vista, loading, count === 0, arribaVez]);

  const mostrarBusquedaMovil = mobileSearchOpen || query.length > 0;
  const filtroExtraMovil = filtro !== 'todas' && filtro !== 'noLeidas';
  const filtrosDelTelefono = [
    ['destacadas', () => <Glyph name="star" filled={filtro === 'destacadas'} size={15} />],
    ['conAdjuntos', () => <Glyph name="paperclip" size={15} />],
    ...(importantes.length > 0
      ? ([['importantes', () => <Icon name="userCheck" size={15} />]] as const)
      : []),
  ] as const;
  const nombresDe = (ls: readonly Label[]): string =>
    formatList(
      locale,
      ls.map((l) => l.name),
    );
  const seleccionables = [
    ['select.all', conversations],
    ['select.none', []],
    ['select.read', conversations.filter((c) => !c.unread)],
    ['filter.unread', conversations.filter((c) => c.unread)],
    ['filter.starred', conversations.filter((c) => c.flagged)],
  ] as const;

  return (
    <section
      class="bg-surface flex h-full min-w-0 flex-col"
      aria-label={t('list.region', { folder: name })}
    >
      {/* Cabecera de lista (SectionHeader): título de la carpeta + conteo; debajo,
          la barra de búsqueda. En móvil (<768px) el título vive en la cabecera única. */}
      <div class="shrink-0">
        <div class="@container">
          <SectionHeader
            // Titula la vista entera (bandeja/etiqueta/busqueda): es el h1 de la
            // pagina. El asunto del lector es un h2 por debajo de el.
            // Sin raya inferior: queda una sola división bajo los filtros rápidos.
            class="border-b-0! max-md:sr-only"
            level={1}
            title={heading}
            actions={
              // Con un filtro que no deja ver nada la línea se queda, a cero: sin ella la franja
              // de filtros subía bajo el cursor y pulsar otra vez en el mismo sitio ya no lo quitaba.
              !loading && (count > 0 || filtro !== 'todas') ? (
                // El recuento parte en dos líneas antes que bajar un botón, y el que aun así no
                // cabe baja: en un idioma largo, o con los dos, se salían del panel. En el panel
                // estrecho vale con que quepa el RÓTULO del botón, aunque su relleno se salga (29:
                // 16 del margen, 1 del filete y 12 del botón): si «Marcar todo como leído» bajara
                // con «0 conversaciones» y no con «3 sin leer», filtrar movería la franja bajo el
                // cursor. En Fyne, `partirConteo`.
                <span class="flex flex-wrap items-center gap-2 @max-xs:-mr-7.25 @max-xs:w-[calc(100cqw-3px)]">
                  {/* `sytue-meta`, que es el rol del dato accesorio (contadores), y NO
                    `text-header-fg`: ese token es el texto de la BANDA de cabecera, y el
                    SectionHeader se pinta sobre `bg-surface`. Cuando la banda era grafito,
                    «1 234 sin leer» salía en blanco sobre blanco —invisible en tema
                    claro—. Resto de la suite: `text-header-fg` solo aparece junto a
                    `bg-header`.

                    CON LLAVES. Escrito con `//` a pelo esto NO era un comentario: dentro
                    de los hijos de JSX es TEXTO, así que la cabecera de la lista de
                    correo pintaba el comentario entero encima de los mensajes. */}
                  <span class="sytue-meta max-w-max grow basis-[min-content] tabular-nums">
                    {searchMode
                      ? t('list.resultCount', { count })
                      : unreadCount > 0
                        ? t('list.unreadCount', { count: unreadCount })
                        : t('list.conversationCount', { count })}
                  </span>
                  {onMarkAllRead && !searchMode ? (
                    <Button size="sm" variant="ghost" onClick={onMarkAllRead}>
                      <span class="inline-flex items-center gap-1.5">
                        <Glyph name="read" size={14} /> {t('list.markAllRead')}
                      </span>
                    </Button>
                  ) : null}
                  {/* Solo donde borrar es definitivo (papelera, spam): el padre decide. */}
                  {onEmptyFolder && !searchMode ? (
                    <Button size="sm" variant="ghost" onClick={onEmptyFolder}>
                      <span class="text-danger-text inline-flex items-center gap-1.5">
                        <Glyph name="trash" size={14} /> {t('purge.emptyFolder')}
                      </span>
                    </Button>
                  ) : null}
                </span>
              ) : null
            }
          />
        </div>
        {franja}
        <form
          role="search"
          class={cx(
            'flex items-center gap-2 px-4 py-1.5',
            !mostrarBusquedaMovil && 'max-md:hidden',
          )}
          onSubmit={(e: Event) => e.preventDefault()}
        >
          {mostrarBusquedaMovil && onCloseMobileSearch ? (
            <Button
              type="button"
              variant="ghost"
              size="sm"
              iconOnly
              class="shrink-0 rounded-full md:hidden"
              aria-label={t('list.closeSearch')}
              leadingIcon={<Icon name="chevronLeft" size={18} />}
              onClick={() => {
                onQueryChange('');
                onCloseMobileSearch();
              }}
            />
          ) : null}
          {/* El `flex-1` va en esta caja y no en el `Input`: con `leadingIcon` el campo
              va envuelto y la clase caía en el `<input>` de dentro, así que en el
              teléfono el buscador se quedaba a dos tercios del ancho, con un hueco
              muerto a la derecha del embudo. */}
          <div class="min-w-0 flex-1">
            <Input
              // Id estable: es el destino del atajo «/» (buscar), que se dispara
              // desde cualquier parte de la app.
              id={SEARCH_INPUT_ID}
              type="search"
              value={query}
              onInput={(e) => onQueryChange(e.currentTarget.value)}
              placeholder={t('list.searchPlaceholder')}
              aria-label={t('list.searchLabel')}
              title={t('list.searchHint')}
              leadingIcon={<Icon name="search" size={16} />}
            />
          </div>
          {/* Los operadores en lenguaje llano. Antes de «Limpiar» para no cambiar de
              sitio cuando este aparece al escribir. */}
          <PanelOpcionesBusqueda
            locale={locale}
            query={query}
            onBuscar={onQueryChange}
            busquedas={busquedas}
            onBusquedas={onBusquedas}
            nombres={nombresDeBusqueda}
          />
          {query ? (
            <Button
              type="button"
              variant="ghost"
              size="sm"
              aria-label={t('list.clearSearch')}
              onClick={() => onQueryChange('')}
            >
              <Icon name="close" size={16} />
            </Button>
          ) : null}
        </form>
        {/* Píldoras móviles estilo modernized (Principal · Social · Promociones · Boletines
            + Destacados / Con adjuntos desplazando a la derecha). */}
        {!searchMode && !mostrarBusquedaMovil ? (
          <div class="relative md:hidden">
            <div
              ref={barraCategorias.ref}
              role="group"
              aria-label={t('category.group')}
              data-scroll-x
              class={cx(
                'flex [scrollbar-width:none] flex-nowrap items-center gap-2 overflow-x-auto px-4 pt-1 pb-2.5 md:hidden [&::-webkit-scrollbar]:hidden',
                mascaraScrollX(barraCategorias.antes, barraCategorias.queda),
              )}
            >
              {enBandejaEntrada && onCategoria
                ? CATEGORIAS_BANDEJA.map((cat) => {
                    const activa = categoria === cat && !filtroExtraMovil;
                    const conPunto =
                      !activa && cat !== 'principal' && (categoriaNoLeidos?.[cat] ?? 0) > 0;
                    return (
                      <button
                        key={cat}
                        type="button"
                        aria-pressed={activa}
                        onClick={() => {
                          onCategoria(cat);
                          if (filtroExtraMovil) onFiltro('todas');
                        }}
                        class={cx(
                          'sytue-focus-ring rounded-control inline-flex h-9 shrink-0 items-center gap-2 border px-3 text-[14px] whitespace-nowrap transition-colors duration-150 pointer-coarse:min-h-[max(44px,2.75rem)]',
                          activa
                            ? 'bg-primary text-on-primary border-transparent font-semibold'
                            : 'bg-surface-raised border-border-subtle text-text-muted hover:text-text font-medium',
                        )}
                      >
                        <span class="relative inline-flex shrink-0 items-center justify-center">
                          <Glyph name={GLIFO_CATEGORIA[cat]} size={16} />
                          {conPunto ? (
                            <span
                              class="bg-primary ring-surface-raised absolute -top-0.5 -right-0.5 h-[7px] w-[7px] rounded-full ring-2"
                              aria-hidden="true"
                            />
                          ) : null}
                        </span>
                        <span>{t(ROTULO_CATEGORIA[cat])}</span>
                      </button>
                    );
                  })
                : null}
              {filtrosDelTelefono.map(([f, icono]) => {
                const activo = filtro === f;
                return (
                  <button
                    key={f}
                    type="button"
                    aria-pressed={activo}
                    onClick={() => onFiltro(activo ? 'todas' : f)}
                    class={cx(
                      'sytue-focus-ring rounded-control inline-flex h-9 shrink-0 items-center gap-2 border px-3 text-[14px] whitespace-nowrap transition-colors duration-150 pointer-coarse:min-h-[max(44px,2.75rem)]',
                      activo
                        ? 'bg-primary text-on-primary border-transparent font-semibold'
                        : 'bg-surface-raised border-border-subtle text-text-muted hover:text-text font-medium',
                    )}
                  >
                    {icono()}
                    <span>{t(ROTULO_FILTRO[f])}</span>
                  </button>
                );
              })}
            </div>
            <FlechasTira
              tira={barraCategorias.ref}
              antes={barraCategorias.antes}
              queda={barraCategorias.queda}
            />
          </div>
        ) : null}
        {/* Filtros rápidos de escritorio en una sola fila desplazable (cero saltos huérfanos
            en columnas estrechas), con la esquina de cualquier control. */}
        {/* `data-scroll-x`: este desplazamiento lateral es deliberado (la máscara de los
            bordes lo anuncia), y así lo entienden el detector de desbordamientos y el
            gesto de tirar para refrescar. Sin la marca, el barrido de producción contaba
            «Mit Anhängen» fuera de la fila como un defecto (+2 a +76 px). */}
        <div class="relative max-md:hidden">
          <div
            ref={barraFiltros.ref}
            role="group"
            aria-label={t('filter.group')}
            data-scroll-x
            class={cx(
              'border-border-subtle flex [scrollbar-width:none] flex-nowrap items-center gap-1.5 overflow-x-auto border-b px-4 py-1.5 max-md:hidden [&::-webkit-scrollbar]:hidden',
              mascaraScrollX(barraFiltros.antes, barraFiltros.queda),
            )}
          >
            {FILTROS_RAPIDOS.filter(
              (f) => f !== 'todas' && (f !== 'importantes' || importantes.length > 0),
            ).map((f) => {
              const activo = filtro === f;
              const totalFiltro = f === 'todas' ? undefined : filterCounts?.[f];
              return (
                <button
                  key={f}
                  type="button"
                  aria-pressed={activo}
                  onClick={() => onFiltro(activo ? 'todas' : f)}
                  class={cx(
                    'sytue-focus-ring rounded-control inline-flex h-7 shrink-0 items-center gap-1.5 px-2.5 text-xs whitespace-nowrap transition-colors duration-150 pointer-coarse:min-h-[max(44px,2.75rem)] pointer-coarse:px-3',
                    activo
                      ? 'bg-selected text-primary-text font-semibold'
                      : 'text-text-muted hover:bg-bg-subtle hover:text-text bg-transparent font-medium',
                  )}
                >
                  <span>{t(ROTULO_FILTRO[f])}</span>
                  {totalFiltro !== undefined && totalFiltro > 0 ? (
                    <span
                      class={cx(
                        'text-[11px] leading-none tabular-nums',
                        activo
                          ? 'text-primary-text/85 font-semibold'
                          : 'text-text-subtle font-normal',
                      )}
                    >
                      {totalFiltro}
                    </span>
                  ) : null}
                </button>
              );
            })}
          </div>
          <FlechasTira
            tira={barraFiltros.ref}
            antes={barraFiltros.antes}
            queda={barraFiltros.queda}
          />
        </div>
        {ambito && onAmbito ? (
          <div
            role="group"
            aria-label={t('list.scopeGroup')}
            class="border-border-subtle flex flex-wrap items-center gap-1.5 border-b px-4 py-1.5"
          >
            {[false, true].map((solo) => (
              <button
                key={String(solo)}
                type="button"
                aria-pressed={ambito.solo === solo}
                onClick={() => onAmbito(solo)}
                class={cx(
                  'sytue-focus-ring rounded-control inline-flex h-7 max-w-full items-center px-2.5 text-xs transition-colors duration-150 pointer-coarse:min-h-[max(44px,2.75rem)] pointer-coarse:px-3',
                  ambito.solo === solo
                    ? 'bg-selected text-primary-text font-semibold'
                    : 'text-text-muted hover:bg-bg-subtle hover:text-text bg-transparent font-medium',
                )}
              >
                <span class="truncate">
                  {solo ? t('list.scopeFolder', { folder: ambito.carpeta }) : t('list.scopeAll')}
                </span>
              </button>
            ))}
          </div>
        ) : null}
        {/* Barra de acciones en lote: aparece al seleccionar (no ocupa espacio en
            reposo). Trae «seleccionar todo» (indeterminate) + las acciones. */}
        {selectionActive ? (
          <div class="border-border bg-bg-subtle flex items-center gap-2 border-b px-4 py-1.5">
            <label class="grid shrink-0 cursor-pointer place-items-center pointer-coarse:-my-2.5 pointer-coarse:-ml-4 pointer-coarse:py-2.5 pointer-coarse:pl-4">
              <Checkbox
                indeterminate={someSelected}
                checked={allSelected}
                onChange={onToggleSelectAll}
                aria-label={t('list.selectAll')}
                class="border-border-strong accent-primary h-4 w-4 shrink-0 rounded-sm pointer-coarse:h-6 pointer-coarse:w-6"
              />
            </label>
            <Dropdown
              cierraAlElegir
              label={t('select.menu')}
              trigger={(p) => (
                <Button
                  size="xs"
                  variant="ghost"
                  iconOnly
                  class="-ml-1.5 shrink-0 pointer-coarse:min-h-[max(44px,2.75rem)] pointer-coarse:min-w-[max(44px,2.75rem)]"
                  aria-label={t('select.menu')}
                  title={t('select.menu')}
                  leadingIcon={<Icon name="chevronDown" size={14} />}
                  {...p}
                />
              )}
            >
              {seleccionables.map(([rotulo, cuales]) => (
                <MenuItem
                  key={rotulo}
                  disabled={rotulo !== 'select.none' && cuales.length === 0}
                  onClick={() => onSelectOnly(cuales.map((c) => c.threadId))}
                >
                  {t(rotulo)}
                </MenuItem>
              ))}
            </Dropdown>
            <BatchActionBar
              locale={locale}
              count={selectedCount}
              onRead={onBatchRead}
              onUnread={onBatchUnread}
              onStar={onBatchStar}
              destacadas={batchDestacadas}
              onArchive={onBatchArchive}
              onTrash={onBatchTrash}
              onSpam={onBatchSpam}
              onPurge={onBatchPurge}
              onClear={onClearSelection}
              destinos={batchDestinos}
              onMove={onBatchMove}
              labels={labels}
              estadoDeEtiqueta={batchEstadoDeEtiqueta}
              onLabel={onBatchLabel}
              onDownload={onBatchDownload}
              descarga={batchDescarga}
            />
          </div>
        ) : null}
      </div>

      {/* `relative`: el panel DESPLAZA, y el «no leído» de cada fila es un `sr-only`
          (`absolute`). Sin bloque contenedor aquí se anclaba fuera, donde le tocaría sin
          desplazar, y alargaba el documento bajo el armazón: 1113 px con el buzón de
          verdad (v3.11.1). El `main` del AppShell no lo cubre: esto va en su panel
          secundario. */}
      {/* `sytue-reserva-flotante`: la última conversación se puede bajar por encima de la
          barra flotante inferior en el teléfono (y del «+» en escritorio). */}
      <div
        ref={scrollRef}
        class="sytue-reserva-flotante relative min-h-0 flex-1 scroll-pt-8 overflow-x-hidden overflow-y-auto max-md:pb-24 max-md:[body:has([data-minimizado])_&]:pb-36"
        aria-busy={loading}
        onScroll={recordarSitio}
      >
        {avisos}
        {/* Un filtro que aún mira las páginas que faltan está cargando: «Nada de aquí cumple
            este filtro» se dice cuando ya se sabe. */}
        {loading || (count === 0 && loadingMore) ? (
          <>
            <p class="sr-only" role="status">
              {t('list.loading')}
            </p>
            {/* Con la MISMA geometría que la fila real, para que nada salte al llegar los
                datos: 77 px en escritorio (49 en la compacta), con avatar de 32 y tres líneas;
                64 en el teléfono (52), con el de 40 y dos. */}
            <ul class="flex flex-col" aria-hidden="true">
              {Array.from({ length: 8 }).map((_, i) => (
                <li
                  key={i}
                  class={cx(
                    'border-b-border-subtle flex items-center gap-3 border-b border-l-2 border-l-transparent px-3 max-md:gap-3.5 max-md:border-0 max-md:px-4',
                    compacta ? 'h-[49px] max-md:h-[52px]' : 'h-[77px] max-md:h-16',
                  )}
                >
                  <Skeleton width="40px" height="40px" class="shrink-0 rounded-[26%]! md:hidden" />
                  <span class="flex items-center gap-1.5 max-md:hidden">
                    <span class="h-1.5 w-1.5 shrink-0" />
                    <Skeleton circle width="32px" height="32px" />
                  </span>
                  <div class="min-w-0 flex-1">
                    <div class="flex items-center justify-between gap-3">
                      <Skeleton height="14px" width="45%" />
                      <Skeleton height="12px" width="36px" />
                    </div>
                    <Skeleton height="12px" width="80%" class="mt-2" />
                    {compacta ? null : (
                      <Skeleton height="12px" width="65%" class="mt-2 max-md:hidden" />
                    )}
                  </div>
                </li>
              ))}
            </ul>
          </>
        ) : error ? (
          <EmptyState
            class="h-full"
            title={sinConexion ? tc('offline.status') : t('list.errorTitle')}
            description={sinConexion ? tc('offline.description') : t('list.errorDescription')}
            tone="error"
            spot="errorRetry"
            action={
              <Button variant="secondary" size="sm" onClick={onRetry}>
                {t('common.retry')}
              </Button>
            }
          />
        ) : count === 0 ? (
          filtro !== 'todas' || ambito?.solo ? (
            <EmptyState
              class="h-full"
              title={t('filter.emptyTitle')}
              description={t('filter.emptyDescription')}
              spot="emptySearch"
              action={
                ambito?.solo ? (
                  <span class="flex flex-wrap justify-center gap-2">
                    {onMasFiltro ? (
                      <Button variant="secondary" size="sm" onClick={onMasFiltro}>
                        {t('common.loadMore')}
                      </Button>
                    ) : null}
                    <Button variant="secondary" size="sm" onClick={() => onAmbito?.(false)}>
                      {t('list.scopeAll')}
                    </Button>
                  </span>
                ) : onMasFiltro ? (
                  <Button variant="secondary" size="sm" onClick={onMasFiltro}>
                    {t('common.loadMore')}
                  </Button>
                ) : (
                  <Button variant="secondary" size="sm" onClick={() => onFiltro('todas')}>
                    {t('filter.showAll')}
                  </Button>
                )
              }
            />
          ) : searchMode ? (
            <EmptyState
              class="h-full"
              title={t('list.emptySearchTitle', { query: query.trim() })}
              description={t('list.emptySearchDescription')}
              spot="emptySearch"
              action={
                <Button
                  variant="secondary"
                  size="sm"
                  onClick={() => {
                    onQueryChange('');
                    document.getElementById(SEARCH_INPUT_ID)?.focus();
                  }}
                >
                  {t('list.clearSearch')}
                </Button>
              }
            />
          ) : enBandejaEntrada && categoria !== 'principal' && onCategoria ? (
            <EmptyState
              class="h-full"
              title={t('category.emptyTitle', { category: t(ROTULO_CATEGORIA[categoria]) })}
              description={t('category.emptyDescription')}
              spot="allDone"
              action={
                <Button
                  variant="secondary"
                  size="sm"
                  onClick={onMasFiltro ?? (() => onCategoria('principal'))}
                >
                  {t(onMasFiltro ? 'common.loadMore' : 'category.backToPrimary')}
                </Button>
              }
            />
          ) : (
            <EmptyState
              class="h-full"
              // Quedan páginas por mirar: «estás al día» sería mentira.
              title={
                vacioPropio && !onMasFiltro
                  ? t(vacioPropio.titulo)
                  : t('list.emptyTitle', { folder: name })
              }
              description={t(
                (onMasFiltro ? undefined : vacioPropio?.descripcion) ?? 'list.emptyDescription',
              )}
              spot={vacioPropio?.spot ?? 'emptyMail'}
              action={
                onMasFiltro ? (
                  <Button variant="secondary" size="sm" onClick={onMasFiltro}>
                    {t('common.loadMore')}
                  </Button>
                ) : vacioPropio?.redactar === false ? undefined : (
                  <Button
                    variant="primary"
                    size="sm"
                    leadingIcon={<Icon name="plus" />}
                    onClick={onCompose}
                  >
                    {t('nav.compose')}
                  </Button>
                )
              }
            />
          )
        ) : (
          <>
            <List id={CONVERSATION_LIST_ID} selectable label={t('list.region', { folder: name })}>
              {(() => {
                let ultimoGrupo: GrupoDeFecha | 'pinned' | null = null;
                const ahora = new Date();
                const agruparPorFecha = !pospuestos && conversations.length > 1;
                return conversations.map((conv, index) => {
                  const email = conv.latest;
                  const vuelve = pospuestos?.get(conv.threadId);
                  // Lo vuelto de «Pospuestos» está arriba por su hora de vuelta: es la
                  // que se enseña, con el reloj, como la etiqueta «Pospuesto» de Gmail.
                  const volvio = vuelve ? undefined : email.unsnoozedAt;
                  const fecha = fechaDeOrden(email);
                  const fijada = fijadas?.has(conv.threadId) ?? false;
                  const grupo = !agruparPorFecha
                    ? null
                    : fijada
                      ? 'pinned'
                      : grupoDeFecha(fecha, ahora);
                  const mostrarSeparador = grupo !== null && grupo !== ultimoGrupo;
                  if (grupo !== null) ultimoGrupo = grupo;
                  const unread = conv.unread;
                  const quien = quienDeLaFila(t, email, ROLES_SALIENTES.has(rolCarpeta ?? ''));
                  const sender = quien.texto;
                  const subject = email.subject || t('common.noSubject');
                  const convLabels = labels.length ? conversationLabels(conv, labels) : [];
                  const marcada = selected.has(conv.threadId);
                  return (
                    <>
                      {mostrarSeparador ? (
                        <div
                          key={`grp:${grupo}:${index}`}
                          role="presentation"
                          class="sytue-mail-date-group text-text-subtle px-4 pt-3 pb-1 text-[11px] font-semibold tracking-[0.06em] uppercase select-none max-md:hidden"
                        >
                          {t(ROTULO_GRUPO[grupo])}
                        </div>
                      ) : null}
                      <ListItem
                        key={conv.threadId}
                        index={index}
                        // Separador 1px entre filas en escritorio; en móvil (<768px) la lista
                        // estilo modernized va limpia sin filetes ni barra lateral.
                        class={cx(
                          // El filete es un `::after` a todo el ancho del panel; el borde
                          // transparente conserva el píxel de alto que ocupa.
                          "group after:bg-border-subtle relative border-b border-b-transparent after:pointer-events-none after:absolute after:inset-x-0 after:-bottom-px after:h-px after:content-[''] max-md:mx-0 max-md:gap-3.5 max-md:border-b-0 max-md:border-l-0 max-md:px-4 max-md:py-3 max-md:after:hidden",
                          // Tinte sutil en no leídas para separar de un vistazo sin competir con la selección.
                          unread && !marcada && 'sytue-mail-row-unread',
                          // Una fila MARCADA con la casilla se pinta como elegida, igual
                          // que la conversación abierta.
                          marcada && 'bg-selected',
                          compacta && 'py-1! max-md:py-1.5!',
                        )}
                        selected={conv.threadId === selectedThreadId}
                        unread={unread}
                        onClick={() => onSelect(conv)}
                        onLongPress={() => onToggleSelect(conv.threadId, index, false)}
                        // Con la selección en marcha, deslizar no actúa: el dedo está
                        // marcando filas, y archivar una por el camino sería un susto.
                        deslizarDerecha={
                          selectionActive ? null : accionDeslizar(t, gestoDerecha, conv)
                        }
                        deslizarIzquierda={
                          selectionActive ? null : accionDeslizar(t, gestoIzquierda, conv)
                        }
                        onKeyDown={(e: KeyboardEvent) => {
                          // Teclas sobre los botones de acción de la fila: no seleccionar.
                          if (e.target !== e.currentTarget) return;
                          if (e.key === 'Enter' || e.key === ' ') {
                            e.preventDefault();
                            onSelect(conv);
                          }
                        }}
                        leading={
                          <>
                            {/* Móvil (<768px): avatar squircle de 40×40 (logo o inicial única);
                                tocarlo alterna la selección sin abrir el hilo. */}
                            <button
                              type="button"
                              disabled={readOnly}
                              aria-label={t('list.selectConversation', { subject })}
                              aria-pressed={marcada}
                              onClick={(e: MouseEvent) => {
                                e.stopPropagation();
                                if (!readOnly) onToggleSelect(conv.threadId, index, e.shiftKey);
                              }}
                              class="sytue-focus-ring relative inline-flex h-10 w-10 shrink-0 items-center justify-center rounded-[26%] md:hidden pointer-coarse:after:absolute pointer-coarse:after:-inset-0.5 pointer-coarse:after:content-['']"
                            >
                              {marcada ? (
                                <span class="bg-primary text-on-primary flex h-10 w-10 items-center justify-center rounded-[26%]">
                                  <Icon name="check" size={20} />
                                </span>
                              ) : (
                                <Avatar
                                  name={quien.avatar}
                                  src={enSpam ? undefined : senderLogoUrl(quien.correo)}
                                  logo
                                  squircle
                                  size="md"
                                />
                              )}
                            </button>
                            {/* Escritorio (≥768px): punto de no leído + avatar 32px en círculo
                                (`Cuadrado = Movil` en Fyne) con casilla superpuesta al pasar
                                el puntero o con selección activa. */}
                            <span class="flex items-center gap-1.5 max-md:hidden">
                              <span
                                class={`h-1.5 w-1.5 shrink-0 rounded-full ${unread ? 'bg-primary-600' : 'bg-transparent'}`}
                                aria-hidden="true"
                              />
                              <span class="group/avatar relative flex h-8 w-8 shrink-0 items-center justify-center pointer-coarse:-m-1.5 pointer-coarse:h-11 pointer-coarse:w-11">
                                <span
                                  class={cx(
                                    'ring-border-subtle inline-flex rounded-full ring-1 transition-opacity duration-150',
                                    marcada || selectionActive
                                      ? 'opacity-0'
                                      : 'group-focus-within/avatar:opacity-0 group-hover/avatar:opacity-0',
                                  )}
                                >
                                  <Avatar
                                    name={quien.avatar}
                                    src={enSpam ? undefined : senderLogoUrl(quien.correo)}
                                    logo
                                    size="sm"
                                  />
                                </span>
                                {!readOnly ? (
                                  // Encima del avatar: `Checkbox` trae su propio envoltorio, que en la
                                  // fila caería detrás y pondría la casilla sobre el asunto.
                                  <span class="absolute inset-0 grid place-items-center">
                                    <Checkbox
                                      checked={marcada}
                                      aria-label={t('list.selectConversation', { subject })}
                                      class={cx(
                                        'border-border-strong accent-primary h-4 w-4 shrink-0 rounded-sm transition-opacity duration-150 pointer-coarse:h-5 pointer-coarse:w-5',
                                        marcada || selectionActive
                                          ? 'opacity-100'
                                          : 'opacity-0 group-focus-within/avatar:opacity-100 group-hover/avatar:opacity-100 focus-visible:opacity-100',
                                      )}
                                      onClick={(e: MouseEvent) => {
                                        e.stopPropagation(); // no abrir la conversación
                                        onToggleSelect(conv.threadId, index, e.shiftKey);
                                      }}
                                    />
                                  </span>
                                ) : null}
                              </span>
                            </span>
                          </>
                        }
                        title={
                          <span class="relative flex w-full min-w-0 items-center gap-1.5">
                            {unread ? <span class="sr-only">{t('list.unreadPrefix')}</span> : null}
                            <span
                              class={cx(
                                'min-w-0 truncate max-md:text-[15.5px] max-md:leading-[1.3]',
                                unread
                                  ? 'text-text font-bold'
                                  : 'max-md:text-text-muted font-normal',
                              )}
                              title={sender}
                            >
                              <Resaltado texto={sender} consulta={resalte} />
                            </span>
                            {esDeImportante(conv, importantes) ? (
                              <span
                                class="text-primary-text shrink-0"
                                title={t('vip.badge')}
                                role="img"
                                aria-label={t('vip.badge')}
                              >
                                <Icon name="userCheck" size={14} />
                              </span>
                            ) : null}
                            {conv.total > 1 ? (
                              <span
                                class="border-border-subtle bg-surface-sunken text-text-muted rounded-control max-md:border-border-strong inline-flex h-[18px] min-w-[18px] shrink-0 items-center justify-center border px-1 text-[11px] font-semibold tabular-nums max-md:rounded-[5px] max-md:bg-transparent"
                                title={t('list.messagesInThread', { count: conv.total })}
                              >
                                {conv.total}
                              </span>
                            ) : null}
                            <span class="ms-auto flex shrink-0 items-center gap-1.5 pl-2">
                              {fijada ? (
                                <span
                                  class="text-text-subtle shrink-0"
                                  title={t('list.pinned')}
                                  role="img"
                                  aria-label={t('list.pinned')}
                                >
                                  <Glyph name="pin" size={14} />
                                </span>
                              ) : null}
                              {conv.answered ? (
                                <span
                                  class="text-text-subtle shrink-0"
                                  title={t('list.answered')}
                                  role="img"
                                  aria-label={t('list.answered')}
                                >
                                  <Glyph name="reply" size={14} />
                                </span>
                              ) : null}
                              {conv.flagged ? (
                                <span
                                  class="text-warning-text shrink-0 max-md:hidden"
                                  role="img"
                                  aria-label={t('action.starred')}
                                >
                                  <Glyph name="star" filled size={15} />
                                </span>
                              ) : null}
                              {conv.hasAttachment ? (
                                <span
                                  class="text-text-subtle inline-flex shrink-0 md:hidden"
                                  title={t('list.attachment')}
                                  role="img"
                                  aria-label={t('list.attachment')}
                                >
                                  <Glyph name="paperclip" size={14} />
                                </span>
                              ) : null}
                              {vuelve ? (
                                <time
                                  class="sytue-meta text-primary-text inline-flex shrink-0 items-center gap-1 whitespace-nowrap tabular-nums max-md:text-[13px]"
                                  dateTime={vuelve}
                                  title={t('snooze.done', { date: fullDate(locale, vuelve) })}
                                >
                                  <Glyph name="clock" size={14} />
                                  <span aria-hidden="true">{shortDate(locale, vuelve)}</span>
                                  <span class="sr-only">
                                    {t('snooze.done', { date: fullDate(locale, vuelve) })}
                                  </span>
                                </time>
                              ) : (
                                <time
                                  class={cx(
                                    'sytue-meta shrink-0 whitespace-nowrap tabular-nums max-md:text-[13px]',
                                    volvio && 'inline-flex items-center gap-1',
                                    unread
                                      ? 'text-text font-semibold'
                                      : 'text-text-subtle font-normal',
                                  )}
                                  dateTime={fecha}
                                  title={
                                    volvio
                                      ? t('snooze.returned', { date: fullDate(locale, volvio) })
                                      : fullDate(locale, fecha)
                                  }
                                >
                                  {volvio ? (
                                    <>
                                      <Glyph name="clock" size={14} />
                                      <span aria-hidden="true">{shortDate(locale, fecha)}</span>
                                      <span class="sr-only">
                                        {t('snooze.returned', { date: fullDate(locale, volvio) })}
                                      </span>
                                    </>
                                  ) : (
                                    shortDate(locale, fecha)
                                  )}
                                </time>
                              )}
                            </span>
                            {!readOnly ? (
                              <span
                                role="group"
                                aria-label={t('list.rowActions', { subject })}
                                class="bg-surface-raised border-border-subtle rounded-control pointer-events-none invisible absolute top-1/2 right-0 z-10 flex max-w-full -translate-y-1/2 [scrollbar-width:none] items-center gap-0.5 overflow-x-auto border px-0.5 opacity-0 shadow-[var(--shadow-sm)] transition-opacity duration-150 group-focus-within:pointer-events-auto group-focus-within:visible group-focus-within:opacity-100 group-hover:pointer-events-auto group-hover:visible group-hover:opacity-100 pointer-coarse:hidden [&::-webkit-scrollbar]:hidden"
                              >
                                <RowAction
                                  label={conv.flagged ? t('action.unstar') : t('action.star')}
                                  pressed={conv.flagged}
                                  onAct={() => onToggleFlag(conv)}
                                  class={conv.flagged ? 'text-warning-text' : undefined}
                                >
                                  <Glyph name="star" filled={conv.flagged} size={15} />
                                </RowAction>
                                <RowAction
                                  label={unread ? t('action.markRead') : t('action.markUnread')}
                                  onAct={() => onToggleSeen(conv)}
                                >
                                  <Glyph name={unread ? 'read' : 'unread'} size={15} />
                                </RowAction>
                                {onArchive ? (
                                  <RowAction
                                    label={t('action.archive')}
                                    onAct={() => onArchive(conv)}
                                  >
                                    <Glyph name="archive" size={15} />
                                  </RowAction>
                                ) : null}
                                {onTrash ? (
                                  <RowAction label={t('action.trash')} onAct={() => onTrash(conv)}>
                                    <Glyph name="trash" size={15} />
                                  </RowAction>
                                ) : null}
                                {onSpam ? (
                                  <RowAction label={t('action.spam')} onAct={() => onSpam(conv)}>
                                    <Glyph name="spam" size={15} />
                                  </RowAction>
                                ) : null}
                                {onNotSpam ? (
                                  <RowAction
                                    label={t('action.notSpam')}
                                    onAct={() => onNotSpam(conv)}
                                  >
                                    <Glyph name="spam" size={15} />
                                  </RowAction>
                                ) : null}
                              </span>
                            ) : null}
                          </span>
                        }
                        subtitle={
                          <span class="flex w-full min-w-0 flex-col gap-0.5">
                            <span class="flex w-full min-w-0 items-center gap-2">
                              <span
                                class={cx(
                                  'min-w-0 flex-1 truncate max-md:text-[14.5px] max-md:leading-[1.35]',
                                  unread
                                    ? 'text-text font-semibold max-md:font-normal'
                                    : 'text-text-muted font-normal',
                                )}
                                title={subject}
                              >
                                <Resaltado texto={subject} consulta={resalte} />
                              </span>
                              {conv.hasAttachment ? (
                                <span
                                  class="text-text-subtle shrink-0 max-md:hidden"
                                  title={t('list.attachment')}
                                  role="img"
                                  aria-label={t('list.attachment')}
                                >
                                  <Glyph name="paperclip" size={14} />
                                </span>
                              ) : null}
                              {!readOnly ? (
                                <button
                                  type="button"
                                  aria-label={conv.flagged ? t('action.unstar') : t('action.star')}
                                  aria-pressed={conv.flagged}
                                  onClick={(e: MouseEvent) => {
                                    e.stopPropagation();
                                    onToggleFlag(conv);
                                  }}
                                  class={cx(
                                    'sytue-focus-ring -my-1.5 -mr-1.5 inline-flex h-8 w-8 shrink-0 items-center justify-center rounded-full transition-colors md:hidden pointer-coarse:-my-3 pointer-coarse:-mr-3 pointer-coarse:-ml-1.5 pointer-coarse:h-[max(44px,2.75rem)] pointer-coarse:w-[max(44px,2.75rem)]',
                                    conv.flagged
                                      ? 'text-warning-text'
                                      : 'text-text-subtle hover:text-text-muted',
                                  )}
                                >
                                  <Glyph name="star" filled={conv.flagged} size={18} />
                                </button>
                              ) : null}
                            </span>
                            {compacta ? null : (
                              <span class="text-text-subtle block min-w-0 truncate text-[13px] leading-snug font-normal max-md:hidden">
                                {email.preview ? (
                                  <Resaltado texto={email.preview} consulta={resalte} />
                                ) : (
                                  t('list.noPreview')
                                )}
                              </span>
                            )}
                            {convLabels.length > 0 ? (
                              <span class="mt-0.5 flex flex-wrap items-center gap-1">
                                {convLabels.slice(0, 2).map((l) => {
                                  const dot = labelDot(l.color);
                                  return (
                                    <span
                                      key={l.id}
                                      class="sytue-mail-label-chip text-text rounded-control inline-flex max-w-[10rem] items-center gap-1 border px-1.5 py-px text-[11px] leading-tight font-medium"
                                      style={{ '--chip-dot': dot }}
                                      title={l.name}
                                    >
                                      <span
                                        class="h-1.5 w-1.5 shrink-0 rounded-full"
                                        style={{ background: dot }}
                                        aria-hidden="true"
                                      />
                                      <span class="truncate">{l.name}</span>
                                    </span>
                                  );
                                })}
                                {convLabels.length > 2 ? (
                                  <span
                                    class="border-border-subtle bg-surface-sunken text-text-subtle rounded-control inline-flex items-center border px-1.5 py-px text-[11px] leading-tight font-medium tabular-nums"
                                    title={nombresDe(convLabels.slice(2))}
                                  >
                                    <span aria-hidden="true">+{convLabels.length - 2}</span>
                                    <span class="sr-only">{nombresDe(convLabels.slice(2))}</span>
                                  </span>
                                ) : null}
                              </span>
                            ) : null}
                          </span>
                        }
                      />
                    </>
                  );
                });
              })()}
            </List>

            {/* Sentinel + respaldo de paginación. */}
            {hasMore && masFallido && !loadingMore ? (
              <AvisoConReintento
                t={t}
                texto={t('list.loadMoreFailed')}
                alReintentar={onLoadMore}
                class="m-4"
              />
            ) : hasMore ? (
              <div ref={sentinelRef} class="flex items-center justify-center px-4 py-4">
                {loadingMore ? (
                  <span class="text-text-subtle flex items-center gap-2 text-sm">
                    <Spinner size={16} label={t('list.loadingMore')} />
                    <span aria-hidden="true">{t('list.loadingMoreShort')}</span>
                  </span>
                ) : (
                  <Button variant="ghost" size="sm" onClick={onLoadMore}>
                    {t('common.loadMore')}
                  </Button>
                )}
              </div>
            ) : null}
          </>
        )}
      </div>
    </section>
  );
}
