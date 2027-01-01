/**
 * CalendarApp — isla raiz de Sytue Calendar. Monta la Sytue Shell y, debajo, el
 * AppShell canonico (sidebar de calendarios + barra de control de vista + rejilla
 * mes/semana/dia). Multi-calendario: la sidebar conmuta la visibilidad de cada
 * calendario (checkbox con su color), los eventos de los visibles se cargan en
 * paralelo y se superponen en la rejilla, y cada calendario se crea/renombra/
 * recolorea/borra desde aqui (CalendarModal + kebab). Crea/edita eventos via
 * EventModal -> BFF CalDAV (servicio Go Sytue Calendar). Estetica Sytue, modo
 * claro/oscuro. docs/CONVENTIONS.md §1, §5.
 */
import type { JSX } from 'preact';
import { translate, type Locale } from '@sytue/i18n';
import { useCallback, useEffect, useMemo, useRef, useState } from 'preact/hooks';
import {
  SytueShell,
  ImportData,
  LinkedServices,
  FranjaPeticion,
  abrirHojaDeAtajos,
  alCambiarDatos,
  useAtajosDeApp,
} from '@sytue/shell';
import { MatrixStorageGate } from '@sytue/shell/vault';
import { useConnectivity } from '@sytue/offline/preact';
import {
  AppShell,
  Sidebar,
  Badge,
  Button,
  Dropdown,
  FILA_UNICA_EN_MOVIL,
  MenuItem,
  MenuSeparator,
  FlechasTira,
  mascaraScrollX,
  Icon,
  Skeleton,
  EmptyState,
  esAtajoDeApp,
  useToast,
  ToastProvider,
  cx,
  useScrollRestante,
  BotonFlotante,
  SidebarAction,
  SidebarItem,
  SidebarSection,
  Checkbox,
  Glifo,
  useEstrecha,
  DURACION_DESHACER,
  marcarAppLista,
  useUltimo,
} from '@sytue/ui';
import type { SytueUser } from '@sytue/auth';
import {
  calendarIcsUrl,
  listCalendars,
  listEventsOf,
  listInvitations,
  listSharedWithMe,
  refreshSubscription,
  saveEvent,
  deleteEvent,
  restoreEvent,
  type Calendar,
  type CalendarEvent,
  type EventInput,
  type RecurrenceScope,
} from '../client/calendarApi.js';
import {
  applyRecurringEdit,
  applyRecurringDelete,
  permiteSiguientes,
  type RecurTarget,
} from '../lib/recurrence.js';
import { getAccessToken } from '@sytue/auth/client';
import {
  type ViewMode,
  AGENDA_DAYS,
  addDays,
  addMonthsClamped,
  ajustarFechas,
  compactTitle,
  compactTitleNarrow,
  daysGrid,
  diasDeVista,
  enOrdenDeSemana,
  monthGrid,
  weekGrid,
  startOfDay,
  titleFor,
  toIcalUtc,
  toDatetimeLocal,
  parseIcalDate,
  parseTzid,
  eventInstant,
  timeLabel,
  isToday,
  isSameDay,
  dayMonthLabel,
  dayMonthYearLabel,
  periodLabel,
  weekdayNarrowLabels,
  finInclusivo,
} from './dates.js';
import { accionDeTecla, gruposDeAtajos } from '../lib/atajos.js';
import { entradaConHorario, horarioAnterior, puedeDeshacerBorrado } from '../lib/deshacer.js';
import { copiaEnDia } from '../lib/copias.js';
import { diasDelPeriodo, listaImpresa } from '../lib/listaImpresa.js';
import { Conjuntos } from './Conjuntos.js';
import { CreacionRapida, type Hueco } from './CreacionRapida.js';
import { ImportarIcs } from './ImportarIcs.js';
import { IrAFecha } from './IrAFecha.js';
import { ListaImpresa, useImpresion } from './ListaImpresa.js';
import { puntosPorDia } from './modeloMesCompacto.js';
import { browserZone } from '@sytue/api-clients/zonas';
import {
  guestPartstats,
  miRespuesta,
  buildAlarm,
  parseAlarms,
  parseAttendees,
  parseColor,
  parseRecurrence,
  parseTransp,
  rruleCruda,
  tieneRepeticion,
} from '../lib/ical.js';
import { CalendarGrid, DEFAULT_ACCENT, diasDeSemana, type GridEvent } from './CalendarGrid.js';
import { EventModal, type EditingEvent } from './EventModal.js';
import { EventPopover } from './EventPopover.js';
import { CalendarModal, DeleteCalendarModal } from './CalendarModal.js';
import { ShareCalendarModal } from './ShareCalendarModal.js';
import { ResourcesModal } from './ResourcesModal.js';
import { SubscribeModal } from './SubscribeModal.js';
import { InvitationsModal } from './InvitationsModal.js';
import { ScopeDialog } from './ScopeDialog.js';
import { ReminderCenter, useRecordatorios } from './ReminderCenter.js';
import { AccionesBarraCompacta, BloqueVistaMovil, MesCompacto } from './MesCompacto.js';
import { posicionDeVista, vistaDePosicion } from './asaMes.js';
import { useTransicionMes } from './transicionMes.js';
import { SelectorVista } from './SelectorVista.js';
import { SearchPanel } from './SearchPanel.js';
import { fechaDelEnlace } from '../lib/search.js';
import {
  guardarAjustes,
  guardarOcultos,
  guardarVista,
  leerAjustes,
  leerOcultos,
  leerVista,
  ocultoPorRechazo,
  visiblesTrasCarga,
  type AjustesCalendario,
} from '../lib/preferencias.js';
import { msHastaElProximoFin, yaTermino } from '../lib/apagados.js';
import { conservarIguales, refrescarSolo, siCambia } from '../lib/refrescoSolo.js';
import { destinatariosDe, enlaceEscribir } from '../lib/escribirInvitados.js';
import { CalendarSettings } from './CalendarSettings.js';
import { Disponibilidad } from './Disponibilidad.js';
import { useT, type T } from '../i18n/index.js';
import { I18nProvider } from '@sytue/i18n/preact';
import { appUrl, colorDeUsuario } from '@sytue/config';

interface Props {
  /** Idioma ya negociado en el servidor (middleware): baja a las vistas. */
  locale: Locale;
  user: SytueUser;
  hubBaseUrl: string;
}

/**
 * Rango iCalendar que cubre la vista actual (para la consulta CalDAV). En el teléfono
 * (`compacto`) la semana y el día son el mes plegado con el asa: piden el MES, que es lo
 * que la hoja enseña al desplegarse con el dedo, y pasar de mes a semana, o de un día a
 * otro, no vuelve a la red.
 */
function rangeFor(mode: ViewMode, cursor: Date, compacto = false): { start: string; end: string } {
  // Agenda: [cursor, cursor+AGENDA_DAYS) local — ventana rodante de próximos días.
  if (mode === 'agenda') {
    const start = startOfDay(cursor);
    return { start: toIcalUtc(start), end: toIcalUtc(addDays(start, AGENDA_DAYS)) };
  }
  let days: Date[];
  if (mode === 'month' || compacto) days = monthGrid(cursor);
  else if (mode === 'week') days = weekGrid(cursor);
  else if (mode === 'days') days = daysGrid(cursor);
  // Dia: [00:00, 24:00) local, como mes/semana (sus grids ya van a medianoche).
  else days = [startOfDay(cursor)];
  const start = days[0]!;
  const end = addDays(days[days.length - 1]!, 1);
  return { start: toIcalUtc(start), end: toIcalUtc(end) };
}

// Controles de la cabecera de CONTENIDO, sobre SUPERFICIE clara (bg-surface):
// hover/active como hundido (bg-surface-sunken), texto de tinta (text-text) y
// anillo de foco global (--sytue-focus-ring).
const HEADER_FOCUS = 'sytue-focus-ring';
const HEADER_ICON_BTN =
  'grid h-8 w-8 place-items-center rounded-control text-text transition-colors duration-150 hover:bg-surface-sunken active:bg-surface-sunken pointer-coarse:min-h-[max(44px,2.75rem)] pointer-coarse:min-w-[max(44px,2.75rem)]';

/**
 * Kebab (tres puntos) — no existe en el set de @sytue/ui; SVG local. Es el
 * gemelo VERTICAL del glifo `ellipsis` del set: misma geometría (rejilla 24,
 * puntos a 6/12/18, trazo 2 con cap redondo, currentColor), para que no pese
 * distinto que el resto de iconos de la misma superficie.
 */
function KebabGlyph(): JSX.Element {
  return <Glifo d="M12 6h.01M12 12h.01M12 18h.01" size={16} />;
}

/** Impresora: la misma de «Imprimir» en Mail (`glyphs.tsx`). */
function PrintGlyph(): JSX.Element {
  return (
    <Glifo
      d="M6 9V3h12v6M6 18H4a2 2 0 0 1-2-2v-5a2 2 0 0 1 2-2h16a2 2 0 0 1 2 2v5a2 2 0 0 1-2 2h-2M6 14h12v7H6z"
      size={18}
    />
  );
}

/** Validación mínima de email para sanear los invitados del deep-link. */
const EMAIL_RE = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;

/** Fecha redondeada a la siguiente hora en punto (inicio por defecto sin hora dada). */
function roundToNextHour(d: Date): Date {
  const r = new Date(d);
  r.setMinutes(0, 0, 0);
  r.setHours(r.getHours() + 1);
  return r;
}

/**
 * Lee y SANEA el intent «crear evento desde correo» de la query (el Hub la compone;
 * docs/CONVENTIONS.md §11). Devuelve el evento prerellenado o null si no aplica.
 * Todo se trata como dato no confiable: título/descripción se recortan (Preact ya
 * los escapa al pintarlos como texto, sin inyección), `start` se parsea de forma
 * estricta (se ignora si no es una fecha válida) y `attendees` se filtra a emails
 * válidos, deduplicados y acotados. Nunca se interpola HTML.
 */
function readCreateIntent(search: string): EditingEvent | null {
  const p = new URLSearchParams(search);
  if (p.get('action') !== 'create') return null;
  const summary = (p.get('title') ?? '').slice(0, 500);
  const description = (p.get('description') ?? '').slice(0, 5000);
  const startRaw = p.get('start') ?? '';
  const parsed = startRaw ? new Date(startRaw) : null;
  const start = parsed && !Number.isNaN(parsed.getTime()) ? parsed : roundToNextHour(new Date());
  const end = new Date(start.getTime() + 60 * 60 * 1000);
  const invitees = Array.from(
    new Set(
      (p.get('attendees') ?? '')
        .split(',')
        .map((s) => s.trim().toLowerCase())
        .filter((s) => EMAIL_RE.test(s)),
    ),
  ).slice(0, 100);
  return {
    href: null,
    summary,
    start,
    end,
    ...(description ? { description } : {}),
    ...(invitees.length ? { invitees } : {}),
  };
}

export function CalendarApp(props: Props): JSX.Element {
  return (
    <MatrixStorageGate
      actor={props.user.id}
      tenant={props.user.tenant}
      locale={props.locale}
      product="calendar"
    >
      <CalendarAppBody {...props} />
    </MatrixStorageGate>
  );
}

function CalendarAppBody(props: Props): JSX.Element {
  return (
    <I18nProvider locale={props.locale}>
      <ToastProvider key={JSON.stringify([props.user.id, props.user.tenant])}>
        <CalendarView {...props} />
      </ToastProvider>
    </I18nProvider>
  );
}

function CalendarView({ user, hubBaseUrl, locale }: Props): JSX.Element {
  const t = useT(locale);
  const offline = useConnectivity() === 'offline';
  const [calendars, setCalendars] = useState<Calendar[]>([]);
  // Calendarios compartidos CON el usuario («Compartido conmigo»): se pintan por
  // el mismo camino CalDAV que los propios (su URL es la del dueño). Un reader es
  // readOnly (arrastrar/editar bloqueado, como una suscripción ICS); un writer es
  // editable.
  const [sharedCalendars, setSharedCalendars] = useState<Calendar[]>([]);
  // Calendario propio cuyo diálogo «Compartir» está abierto (solo el dueño), o null.
  const [sharingCal, setSharingCal] = useState<Calendar | null>(null);
  // Conjunto de calendarios visibles (por URL): sus eventos se superponen.
  const [visible, setVisible] = useState<ReadonlySet<string>>(new Set());
  // URLs ya vistas: al recargar la lista, solo los calendarios NUEVOS se marcan
  // visibles; los desmarcados por el usuario conservan su estado.
  const knownUrls = useRef<Set<string>>(new Set());
  // La fila de la cabecera, para saber si queda contenido a la derecha (máscara).
  const cabecera = useScrollRestante<HTMLElement>();
  // Secuencia de cargas de calendarios: descarta respuestas fuera de orden. En un
  // arranque en frío el primer GET /api/calendars (compilación de la ruta) puede
  // tardar y resolver DESPUÉS del GET disparado tras crear/renombrar/borrar; sin
  // este guardia esa respuesta rancia pisaría la lista fresca y la sidebar
  // mostraría el nombre viejo indefinidamente (bug de renombrar). Igual que el
  // efecto de eventos, solo la última carga aplica su resultado.
  const calLoadSeq = useRef(0);
  // Para ponerse al día solo (`leerPorDetras`): cuándo se leyó lo que se ve, qué carga de
  // eventos es la última y cuántos arrastres se están guardando.
  const leidoEn = useRef(0);
  const evLoadSeq = useRef(0);
  const moviendo = useRef(0);
  // Cache de eventos por calendario, valida solo para su rango (clave `range`).
  const [eventsByCal, setEventsByCal] = useState<{
    range: string;
    byCal: Record<string, CalendarEvent[]>;
  }>({
    range: '',
    byCal: {},
  });
  const [seq, setSeq] = useState(0); // fuerza la recarga de eventos (guardar/reintentar)
  // La vista con la que se quedó esta persona la última vez (lib/preferencias.ts). Un
  // enlace profundo (`?date=`, un recordatorio) la cambia después de montar sin
  // guardarla: manda sobre lo guardado, pero no lo pisa.
  const [mode, setMode] = useState<ViewMode>(() => leerVista(user.id) ?? 'month');
  // Los ajustes de la persona (duración, recordatorio, jornada, fines de semana y
  // número de semana) y si su página ocupa ahora el sitio de la rejilla.
  const [ajustes, setAjustes] = useState<AjustesCalendario>(() => leerAjustes(user.id));
  // Antes de pintar nada: el formato de la hora y el primer día de la semana los leen
  // `timeLabel` y `startOfWeek` desde todas las piezas de abajo.
  ajustarFechas(ajustes);
  const [ajustesOpen, setAjustesOpen] = useState(false);
  function cambiarAjustes(nuevos: AjustesCalendario): void {
    setAjustes(nuevos);
    guardarAjustes(user.id, nuevos);
  }
  // Cambiar de vista por decisión de quien mira (selector, teclas, asa del teléfono) es
  // lo único que se recuerda.
  const elegirVista = useCallback(
    (v: ViewMode) => {
      setMode(v);
      guardarVista(user.id, v);
    },
    [user.id],
  );
  const [cursor, setCursor] = useState(new Date());
  // El teléfono por debajo de `sm:` (640): en TODAS las vistas la barra móvil hace de
  // cabecera (mes + «Hoy» + aviso de pendientes en ☰) y el cajón lleva arriba el selector
  // de vista, buscar, recordatorios e invitaciones. Mes, semana, día y agenda usan además
  // la hoja del mes compacto (`compacto`), cuyo asa ES la vista; los varios días siguen
  // pintando su rejilla horaria con una subcabecera limpia (`‹ ›` + rango), sin duplicar
  // el selector de vista ni el resto de controles de escritorio arriba.
  const estrecha = useEstrecha();
  const posicion = estrecha ? posicionDeVista(mode) : null;
  const compacto = posicion !== null;
  const [loadingCals, setLoadingCals] = useState(true);
  const [loadingEvents, setLoadingEvents] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [modal, setModal] = useState<{ open: boolean; editing: EditingEvent | null }>({
    open: false,
    editing: null,
  });
  const [calModal, setCalModal] = useState<{ open: boolean; editing: Calendar | null }>({
    open: false,
    editing: null,
  });
  // El hueco pulsado, con su panel de creación rápida (CreacionRapida.tsx).
  const [hueco, setHueco] = useState<Hueco | null>(null);
  const [importarOpen, setImportarOpen] = useState(false);
  const { imprimiendo, imprimir } = useImpresion();
  const [subscribeOpen, setSubscribeOpen] = useState(false);
  const [resourcesOpen, setResourcesOpen] = useState(false);
  // «Compartir mi disponibilidad» (Disponibilidad.tsx).
  const [disponibilidadOpen, setDisponibilidadOpen] = useState(false);
  // Solo los administradores del tenant dan de alta/gestionan salas y recursos.
  const canManageResources = user.roles.includes('admin') || user.roles.includes('owner');
  const [searchOpen, setSearchOpen] = useState(false);
  // La hoja de atajos de teclado («?») es la de la suite: Calendar declara los suyos y
  // la shell los enseña junto a ⌘K.
  useAtajosDeApp(gruposDeAtajos(t));
  const [irAFechaOpen, setIrAFechaOpen] = useState(false);
  const [deleting, setDeleting] = useState<Calendar | null>(null);
  const [invitesOpen, setInvitesOpen] = useState(false);
  const [pendingInvites, setPendingInvites] = useState(0);
  // Arrastre de una instancia recurrente pendiente de elegir alcance.
  const [dragScope, setDragScope] = useState<{
    event: GridEvent;
    start: Date;
    end: Date;
    /** Se cambia el color desde la vista rápida, no la hora. '' lo quita. */
    color?: string;
  } | null>(null);
  // Vista rápida (popover) del evento pulsado, anclada a su rectángulo.
  const [quickView, setQuickView] = useState<{ event: GridEvent; anchor: DOMRect } | null>(null);
  // Borrado de una serie recurrente desde la vista rápida, pendiente de alcance.
  const [deleteScope, setDeleteScope] = useState<GridEvent | null>(null);
  const toast = useToast();
  // Los recordatorios se sondean UNA vez aquí: la campana de la cabecera y la fila del
  // cajón (en el mes del teléfono) son dos presentaciones del mismo estado.
  const recordatorios = useRecordatorios({
    t,
    locale,
    onDeepLink: (d) => {
      setCursor(d);
      setMode('day');
    },
  });

  // Nº de invitaciones pendientes para el badge de la cabecera: al cargar y tras
  // responder desde un evento, que también contesta su invitación.
  function contarInvitaciones(): void {
    void listInvitations(true)
      .then(({ invitations }) => setPendingInvites(invitations.length))
      .catch(() => {});
  }
  // Solo al montar: luego lo pide quien cambia el número.
  useEffect(() => {
    contarInvitaciones();
    // oxlint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  // Deep-link «crear evento desde correo» (intent del Hub): abre el modal de
  // creación prerellenado con los datos saneados de la query. Se lee UNA vez al
  // montar y se limpia la URL (un refresco/volver no debe reabrirlo con datos
  // rancios). Los calendarios pueden llegar después: EventModal fija el destino
  // por defecto en cuanto cargan.
  useEffect(() => {
    const editing = readCreateIntent(window.location.search);
    if (!editing) return;
    window.history.replaceState(null, '', window.location.pathname);
    if (!offline) setModal({ open: true, editing });
  }, [offline]);

  // Enlace a un evento (el que compone el buscador global de la suite): la vista se
  // abre en su día, igual que un resultado de la búsqueda propia. Una vez al montar,
  // y la fecha sale de la URL para que volver o refrescar no la reaplique.
  useEffect(() => {
    const dia = fechaDelEnlace(window.location.search);
    if (!dia) return;
    window.history.replaceState(null, '', window.location.pathname);
    setCursor(dia);
    setMode('day');
  }, []);

  // El aviso de una petición de edición (`hubnotify.EnlaceCalendario`) trae el
  // calendario: si es mío, su franja me enseña quién lo pide y me deja concederlo.
  const [calendarioDelAviso] = useState(() =>
    typeof window === 'undefined'
      ? null
      : new URLSearchParams(window.location.search).get('calendar'),
  );

  // El aviso de una invitación (`hubnotify.EnlaceInvitaciones`) abre la bandeja: el
  // evento aún está en el calendario de quien invita y aquí no se puede leer.
  useEffect(() => {
    const q = new URLSearchParams(window.location.search);
    if (!q.get('invitations')) return;
    q.delete('invitations');
    const resto = q.toString();
    window.history.replaceState(null, '', window.location.pathname + (resto ? `?${resto}` : ''));
    setInvitesOpen(true);
  }, []);

  // Una pérdida de red convierte Calendar en consulta. Cierra cualquier flujo
  // de escritura que estuviera abierto, pero conserva búsqueda y vista rápida.
  useEffect(() => {
    if (!offline) return;
    setModal({ open: false, editing: null });
    setCalModal({ open: false, editing: null });
    setHueco(null);
    setImportarOpen(false);
    setSubscribeOpen(false);
    setSharingCal(null);
    setResourcesOpen(false);
    setDeleting(null);
    setInvitesOpen(false);
    setDragScope(null);
    setDeleteScope(null);
  }, [offline]);

  // Primera carga: todos menos los que esta persona dejó ocultos. Después: conserva la
  // selección y enciende solo los recién creados/compartidos.
  function visiblesCon(all: readonly Calendar[]): (prev: ReadonlySet<string>) => Set<string> {
    const conocidos = knownUrls.current;
    const ocultos = conocidos.size === 0 ? leerOcultos(user.id) : new Set<string>();
    const urls = all.map((c) => c.url);
    return (prev) => visiblesTrasCarga(urls, prev, conocidos, ocultos);
  }

  // Carga de calendarios (tambien desde «Reintentar» y tras crear/editar/borrar).
  // Propios y «compartidos conmigo» en paralelo; que fallen los compartidos no debe
  // tumbar la vista (degradan a lista vacía).
  function loadCalendars(): void {
    const seq = ++calLoadSeq.current;
    setLoadingCals(true);
    void Promise.all([
      listCalendars(),
      listSharedWithMe().catch(() => ({ calendars: [] as Calendar[] })),
    ])
      .then(([{ calendars: cals }, { calendars: shared }]) => {
        if (seq !== calLoadSeq.current) return; // respuesta obsoleta: llegó otra carga después
        setCalendars(cals);
        setSharedCalendars(shared);
        const all = [...cals, ...shared];
        const encender = visiblesCon(all);
        setVisible(encender);
        knownUrls.current = new Set(all.map((c) => c.url));
        setError(null);
      })
      .catch(() => {
        if (seq === calLoadSeq.current) setError(t('cal.error.loadCalendars'));
      })
      .finally(() => {
        if (seq === calLoadSeq.current) setLoadingCals(false);
      });
  }

  // Solo al montar; el reintento manual reutiliza la misma funcion. `loadCalendars`
  // se declara en el cuerpo del componente y cambia de identidad en cada render:
  // meterla en las dependencias recargaría los calendarios sin parar.
  useEffect(() => {
    loadCalendars();
    // oxlint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  const range = useMemo(
    () => rangeFor(mode, cursor, compacto),
    // El primer día y los días de la vista los lee `rangeFor` de `dates.ts`.
    // oxlint-disable-next-line react-hooks/exhaustive-deps
    [mode, cursor, compacto, ajustes.primerDia, ajustes.diasVista],
  );
  const rangeKey = `${range.start}..${range.end}`;
  const visibleKey = [...visible].sort().join(',');

  // Propios + compartidos conmigo: ambos se cargan/pintan por el mismo camino.
  const allCalendars = useMemo(
    () => [...calendars, ...sharedCalendars],
    [calendars, sharedCalendars],
  );
  // Destinos válidos para crear/editar eventos: propios + compartidos con permiso de
  // ESCRITURA (writer). Los readers quedan fuera (no editables), como una suscripción.
  const eventTargets = useMemo(
    () => [...calendars, ...sharedCalendars.filter((c) => !c.readOnly)],
    [calendars, sharedCalendars],
  );
  // En cuál nacen los eventos: el de Ajustes («Usar para eventos nuevos»), si sigue
  // estando y se puede escribir; si no, el de siempre.
  const escribibles = useMemo(() => eventTargets.filter((c) => !c.readOnly), [eventTargets]);
  const calendarioNuevo =
    escribibles.find((c) => c.id !== undefined && c.id === ajustes.calendario) ??
    escribibles.find((c) => c.isDefault) ??
    escribibles[0];

  // `sytue:app-ready`: el mes ya enseña sus eventos (o por qué no). Es lo que se
  // presupuesta en vez del LCP, y lo que espera la bóveda para abrirse detrás.
  useEffect(() => {
    if (!loadingCals && !loadingEvents && (eventsByCal.range === rangeKey || error))
      marcarAppLista();
  }, [loadingCals, loadingEvents, eventsByCal.range, rangeKey, error]);

  // Carga de eventos: un listEvents por calendario visible aun no cacheado para
  // el rango actual, en paralelo. Conmutar un checkbox ya cargado es instantaneo.
  useEffect(() => {
    evLoadSeq.current++;
    const byCal = eventsByCal.range === rangeKey ? eventsByCal.byCal : {};
    const missing = allCalendars.filter((c) => visible.has(c.url) && !(c.url in byCal));
    if (missing.length === 0) {
      // Nada que pedir (p. ej. rango nuevo sin visibles, o toggle a apagado):
      // fija la clave de rango y apaga cualquier loading de una carga cancelada.
      if (eventsByCal.range !== rangeKey) setEventsByCal({ range: rangeKey, byCal });
      setLoadingEvents(false);
      return;
    }
    let stale = false;
    setLoadingEvents(true);
    void listEventsOf(missing, range)
      .then(({ byCal: loaded, sinAcceso }) => {
        if (stale) return;
        setEventsByCal((prev) => ({
          range: rangeKey,
          byCal: { ...(prev.range === rangeKey ? prev.byCal : {}), ...loaded },
        }));
        leidoEn.current = Date.now();
        setError(null);
        if (sinAcceso.length === 0) return;
        // Se quita de la vista: si siguiera en la lista, cada cambio de rango lo
        // volvería a pedir para recibir el mismo 403.
        const fuera = new Set(sinAcceso.map((c) => c.url));
        setCalendars((prev) => prev.filter((c) => !fuera.has(c.url)));
        setSharedCalendars((prev) => prev.filter((c) => !fuera.has(c.url)));
        for (const c of sinAcceso)
          toast.notify({
            tone: 'warning',
            title: t('cal.error.noAccess', { name: c.displayName }),
          });
      })
      .catch(() => {
        if (!stale) setError(t('cal.error.loadEvents'));
      })
      .finally(() => {
        if (!stale) setLoadingEvents(false);
      });
    return () => {
      stale = true;
    };
    // La cache (eventsByCal) se lee pero no dispara: solo rango/visibles/lista/seq.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [rangeKey, visibleKey, allCalendars, seq]);

  // Fusion de los eventos visibles, cada uno etiquetado con el color y la URL de
  // su calendario. Ya llegan expandidos: una entrada por ocurrencia, con las fechas
  // del motor del servicio (el de Fyne) y el href/iCal de su maestro.
  //
  // Lo que ya terminó va en tenue (`lib/apagados.ts`). `finVisto` cambia cuando termina
  // el próximo evento de la vista, no cada minuto: solo entonces se vuelve a marcar.
  const [finVisto, setFinVisto] = useState(0);
  function fundir(byCal: Record<string, CalendarEvent[]>): GridEvent[] {
    const ahora = new Date();
    const merged: GridEvent[] = [];
    for (const c of allCalendars) {
      if (!visible.has(c.url)) continue;
      for (const ev of byCal[c.url] ?? []) {
        // «Mostrar los eventos que he rechazado» apagado: lo dicho que no fuera de la
        // vista. Siguen en el calendario (y en la búsqueda) por si se cambia de idea.
        if (ocultoPorRechazo(ajustes, ev.ical, user.email)) continue;
        // Color POR evento (X-APPLE-CALENDAR-COLOR/COLOR del VEVENT) si lo tiene;
        // si no, el color del calendario de origen. readOnly marca los eventos de
        // una suscripción ICS (no arrastrables/editables). Se pinta con el tono de la
        // paleta de usuario más cercano; lo guardado no se toca (mover o editar
        // relee el iCal).
        merged.push({
          ...ev,
          color:
            colorDeUsuario(ev.ical ? parseColor(ev.ical) : undefined) ?? colorDeUsuario(c.color),
          calendarUrl: c.url,
          readOnly: c.readOnly || offline,
          pasado: yaTermino(ev, ahora),
          // Solo llega aquí con «Mostrar los eventos que he rechazado»: se ve, tachado.
          rechazado: miRespuesta(ev.ical, user.email) === 'declined',
        });
      }
    }
    return merged;
  }
  const shownEvents = useMemo<GridEvent[]>(
    () => fundir(eventsByCal.range === rangeKey ? eventsByCal.byCal : {}),
    // `visible` se relee vía `visibleKey` (recomputa al cambiar la selección).
    // eslint-disable-next-line react-hooks/exhaustive-deps
    [eventsByCal, visibleKey, allCalendars, rangeKey, offline, ajustes.rechazados, finVisto],
  );

  // LOS PUNTOS DEL MINI-MES. Si la vista ya trae el mes entero son sus eventos; si no (la
  // semana, el día, la agenda), se pide el mes aparte y una vez. Es un adorno del lateral:
  // si falla, el mini-mes se queda sin puntos y no se avisa de nada.
  const mesRango = useMemo(
    () => rangeFor('month', cursor),
    // oxlint-disable-next-line react-hooks/exhaustive-deps
    [cursor, ajustes.primerDia],
  );
  const mesKey = `${mesRango.start}..${mesRango.end}`;
  const [mesPorCal, setMesPorCal] = useState<{
    range: string;
    byCal: Record<string, CalendarEvent[]>;
  }>({ range: '', byCal: {} });
  useEffect(() => {
    if (mesKey === rangeKey) return;
    const byCal = mesPorCal.range === mesKey ? mesPorCal.byCal : {};
    const faltan = allCalendars.filter((c) => visible.has(c.url) && !(c.url in byCal));
    if (faltan.length === 0) return;
    let stale = false;
    void listEventsOf(faltan, mesRango)
      .then(({ byCal: loaded }) => {
        if (!stale) setMesPorCal({ range: mesKey, byCal: { ...byCal, ...loaded } });
      })
      .catch(() => {});
    return () => {
      stale = true;
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [mesKey, rangeKey, visibleKey, allCalendars, seq]);
  const eventosDelMes = useMemo<GridEvent[]>(
    () =>
      mesKey === rangeKey ? shownEvents : fundir(mesPorCal.range === mesKey ? mesPorCal.byCal : {}),
    // eslint-disable-next-line react-hooks/exhaustive-deps
    [mesKey, rangeKey, shownEvents, mesPorCal, visibleKey, allCalendars, ajustes.rechazados],
  );

  // Vuelve a marcar cuando termina el próximo evento de la vista. `setTimeout` no pasa de
  // 2^31 − 1 ms (24,8 días): más allá, se mira entonces y se vuelve a programar.
  useEffect(() => {
    const ms = msHastaElProximoFin(shownEvents, new Date());
    if (ms === null) return;
    const id = setTimeout(() => setFinVisto((n) => n + 1), Math.min(ms + 250, 2_147_483_647));
    return () => clearTimeout(id);
  }, [shownEvents]);

  /**
   * Relee lista, eventos, puntos del mini-mes e invitaciones y pone SOLO lo que haya
   * cambiado, todo a la vez: ni esqueleto, ni aviso si falla, y lo igual conserva su
   * identidad (la rejilla suelta un arrastre recién soltado en cuanto cambian los eventos).
   * `false`: mientras se leía cambió el rango, la selección o se guardó algo.
   */
  async function leerPorDetras(): Promise<boolean> {
    const antes = `${calLoadSeq.current}.${evLoadSeq.current}`;
    const [cals, shared, invitaciones] = await Promise.all([
      listCalendars().then((r) => r.calendars),
      // Que fallen los compartidos no los quita de la vista: se quedan los de antes.
      listSharedWithMe().then(
        (r) => r.calendars,
        () => sharedCalendars,
      ),
      listInvitations(true).then(
        (r) => r.invitations.length,
        () => pendingInvites,
      ),
    ]);
    const all = [...cals, ...shared];
    const encender = visiblesCon(all);
    const encendidos = encender(visible);
    const aPedir = all.filter((c) => encendidos.has(c.url));
    const [vista, mes] = await Promise.all([
      listEventsOf(aPedir, range),
      mesKey === rangeKey ? null : listEventsOf(aPedir, mesRango),
    ]);
    if (antes !== `${calLoadSeq.current}.${evLoadSeq.current}` || refrescoOcupado()) return false;

    // A lo que ya no se tiene acceso se le quita de la lista sin más.
    const fuera = new Set(vista.sinAcceso.map((c) => c.url));
    const conAcceso = (cs: Calendar[]) => cs.filter((c) => !fuera.has(c.url));
    leidoEn.current = Date.now();
    setCalendars((prev) => siCambia(prev, conAcceso(cals)));
    setSharedCalendars((prev) => siCambia(prev, conAcceso(shared)));
    setVisible(encender);
    knownUrls.current = new Set(all.map((c) => c.url));
    setEventsByCal((prev) => {
      const byCal = conservarIguales(prev.range === rangeKey ? prev.byCal : {}, vista.byCal);
      return prev.range === rangeKey && byCal === prev.byCal ? prev : { range: rangeKey, byCal };
    });
    if (mes)
      setMesPorCal((prev) => {
        const byCal = conservarIguales(prev.range === mesKey ? prev.byCal : {}, mes.byCal);
        return prev.range === mesKey && byCal === prev.byCal ? prev : { range: mesKey, byCal };
      });
    setPendingInvites(invitaciones);
    setError(null);
    return true;
  }
  function refrescoOcupado(): boolean {
    return loadingCals || loadingEvents || dragScope !== null || moviendo.current > 0;
  }
  // El calendario se pone al día solo (lib/refrescoSolo.ts). Sin red no se intenta: al
  // volver, este efecto empieza de nuevo y lo pide.
  const refresco = useUltimo({ leer: leerPorDetras, ocupada: refrescoOcupado });
  const sinRed = useRef(false);
  useEffect(() => {
    if (offline) {
      sinRed.current = true;
      return;
    }
    const solo = refrescarSolo({
      leer: () => refresco.current.leer(),
      ocupada: () => refresco.current.ocupada(),
      leidoEn: () => leidoEn.current,
    });
    const quitar = alCambiarDatos('calendar', solo.pedir);
    if (sinRed.current) solo.pedir();
    sinRed.current = false;
    return () => {
      quitar();
      solo.parar();
    };
  }, [offline, refresco]);

  /** Invalida la cache y relanza la carga (tras guardar/borrar un evento). */
  function reload(): void {
    setEventsByCal({ range: '', byCal: {} });
    setMesPorCal({ range: '', byCal: {} });
    setSeq((s) => s + 1);
  }

  function toggleVisible(url: string): void {
    setVisible((prev) => {
      const next = new Set(prev);
      if (next.has(url)) next.delete(url);
      else next.add(url);
      guardarOcultos(user.id, knownUrls.current, next);
      return next;
    });
  }

  /**
   * «Mostrar solo este calendario» (con `url`) y «Mostrar todos los calendarios» (sin
   * él), del menú «⋮» de cada calendario: con seis calendarios, aislar uno eran cinco
   * casillas que desmarcar y otras cinco que volver a marcar. Se recuerda como
   * cualquier casilla (`guardarOcultos`). Fyne: `App.mostrarSolo`.
   */
  function mostrarSolo(url?: string): void {
    const next = new Set(url ? [url] : knownUrls.current);
    guardarOcultos(user.id, knownUrls.current, next);
    setVisible(next);
  }

  /** Pone un conjunto guardado: enciende los suyos y apaga los demás (`Conjuntos`). */
  function ponerConjunto(ids: readonly string[]): void {
    const next = new Set(
      allCalendars.filter((c) => c.id !== undefined && ids.includes(c.id)).map((c) => c.url),
    );
    guardarOcultos(user.id, knownUrls.current, next);
    setVisible(next);
  }

  // En el mes del teléfono es el mismo paso que deslizar: en la semana (el mes plegado)
  // una semana, que es lo que se ve (`Pantalla.navegar` en Fyne).
  function navigate(delta: number): void {
    setCursor((c) =>
      mode === 'month'
        ? addMonthsClamped(c, delta)
        : mode === 'agenda'
          ? addDays(c, delta * AGENDA_DAYS)
          : addDays(c, delta * (mode === 'week' ? 7 : mode === 'days' ? diasDeVista() : 1)),
    );
  }

  // Atajos de teclado, los mismos que Apple Calendar y Google Calendar: cambiar de
  // vista o de semana sin soltar el teclado es la diferencia entre una agenda y una
  // web con eventos. Se ignoran mientras se escribe, con modificador (⌘D es un
  // marcador del navegador) y con cualquier diálogo abierto, que tiene sus propias
  // teclas. Se enlaza al documento porque la rejilla no siempre tiene el foco.
  useEffect(() => {
    const onKey = (e: KeyboardEvent): void => {
      // `esAtajoDeApp` de @sytue/ui: la misma comprobación que hacían por su
      // cuenta Sytue Mail, Sytue Calendar y el visor de PDF, con tres criterios
      // distintos. Esta además descarta los menús abiertos (`role="menu"`), que
      // aquí no se miraban: con un desplegable desplegado, pulsar «d» cambiaba de
      // vista por detrás del menú.
      if (!esAtajoDeApp(e)) return;
      // La tabla de `lib/atajos.ts` es también la de la hoja de «?».
      const accion = accionDeTecla(e.key);
      if (accion === 'today') setCursor(new Date());
      else if (
        accion === 'month' ||
        accion === 'week' ||
        accion === 'days' ||
        accion === 'day' ||
        accion === 'agenda'
      )
        elegirVista(accion);
      else if (accion === 'next') navigate(1);
      else if (accion === 'prev') navigate(-1);
      else if (accion === 'goto') setIrAFechaOpen(true);
      else if (accion === 'create') openCreate(cursor);
      else if (accion === 'search') setSearchOpen(true);
      else if (accion === 'help') abrirHojaDeAtajos();
      else return;
      e.preventDefault();
    };
    document.addEventListener('keydown', onKey);
    return () => document.removeEventListener('keydown', onKey);
    // `navigate` y `openCreate` se redeclaran en cada render: el oyente se vuelve a
    // enlazar cuando cambia lo que leen del cierre (vista, cursor, conectividad y el
    // mes del teléfono).
    // oxlint-disable-next-line react-hooks/exhaustive-deps
  }, [mode, cursor, offline, compacto, ajustes]);

  // Moverse por el calendario (otra vista, otra fecha) es volver a él: la página de
  // ajustes no se queda tapando la rejilla que se acaba de pedir.
  useEffect(() => {
    setAjustesOpen(false);
  }, [mode, cursor]);

  /**
   * Crear en un día. Desde un hueco de la rejilla llega dónde está (`anchor`) y se abre la
   * creación rápida; desde el «+», el teclado o el teléfono, el formulario.
   */
  function openCreate(day: Date, anchor?: DOMRect): void {
    if (offline) return;
    const start = new Date(day);
    // Mes/agenda no fijan hora al elegir día: por defecto, al comienzo de la jornada de
    // los ajustes. Tampoco la semana del teléfono, que es el mes plegado.
    if (mode === 'month' || mode === 'agenda' || compacto) {
      start.setHours(ajustes.inicioLaboral, 0, 0, 0);
    }
    openCreateRange(start, new Date(start.getTime() + ajustes.duracion * 60_000), anchor);
  }

  /** Crear con el rango ya puesto (el pintado en la rejilla horaria). */
  function openCreateRange(start: Date, end: Date, anchor?: DOMRect): void {
    if (offline) return;
    if (anchor && !estrecha) setHueco({ start, end, anchor });
    else setModal({ open: true, editing: { href: null, summary: '', start, end } });
  }

  /** «Guardar» de la creación rápida. Rechaza si no se pudo: el panel sigue con lo escrito. */
  async function guardarRapido(summary: string): Promise<void> {
    if (!hueco || !calendarioNuevo) return;
    try {
      await saveEvent({
        calendarUrl: calendarioNuevo.url,
        eventInput: {
          summary,
          start: toDatetimeLocal(hueco.start),
          end: toDatetimeLocal(hueco.end),
          tzid: browserZone(),
          ...(ajustes.recordatorio !== null
            ? { alarms: [buildAlarm(ajustes.recordatorio, summary)] }
            : {}),
        },
      });
    } catch (e) {
      toast.notify({ tone: 'danger', title: t('cal.error.saveEvent') });
      throw e;
    }
    setHueco(null);
    toast.notify({ tone: 'success', title: t('toast.eventCreated') });
    reload();
  }

  /**
   * Persistir un mover/redimensionar de la rejilla horaria (semana/día) o un arrastre
   * a otro día en el mes (que puede ser de un día completo): reescribe
   * el evento con su nuevo inicio/fin por el mismo PUT CalDAV que el modal (href +
   * etag), conservando resumen/lugar/descripción y los ATTENDEE/VALARM del maestro
   * que la UI no edita; el BFF funde el resto sobre lo guardado (`recurrenceUnchanged`:
   * un arrastre nunca toca la repetición). Al terminar, `reload()` trae la posición
   * guardada.
   *
   * El aviso de éxito trae «Deshacer»: un arrastre accidental se tira con el mismo
   * PUT, devolviendo el inicio/fin de antes.
   */
  async function moveResizeEvent(event: GridEvent, start: Date, end: Date): Promise<void> {
    if (offline) return;
    if (!event.calendarUrl || !event.href) return;
    if (event.readOnly) return; // suscripción ICS: no se mueve (la rejilla ya lo impide)
    // Recurrente: preguntar el alcance (este / este y siguientes / todos) antes de
    // persistir; el split lo aplica el ScopeDialog. La rejilla mantiene el bloque
    // en su nueva posición (optimista) hasta que la recarga concilie.
    // Cualquier RRULE cuenta, la sepa editar el formulario o no: una serie con BYDAY
    // arrastrada como evento suelto movía TODA la serie a la hora de esta ocurrencia.
    if (tieneRepeticion(event.ical)) {
      setDragScope({ event, start, end });
      return;
    }
    const antes = horarioAnterior(event, start, end);
    moviendo.current++;
    try {
      await saveEvent({
        calendarUrl: event.calendarUrl,
        eventInput: entradaConHorario(event, start, end),
        href: event.href,
        ...(event.etag ? { etag: event.etag } : {}),
      });
    } finally {
      moviendo.current--;
    }
    reload();
    if (!antes) return;
    toast.notify({
      tone: 'success',
      title: t('toast.eventMoved'),
      duration: DURACION_DESHACER,
      action: { label: t('common.undo'), onClick: () => deshacerMovimiento(event, antes) },
    });
  }

  /**
   * Devuelve el bloque a su hora. Sin ETag: el que traía el evento ya no vale tras
   * el arrastre, y el BFF usa el del recurso que acaba de leer para fundir.
   */
  function deshacerMovimiento(event: GridEvent, antes: { start: Date; end: Date }): void {
    if (offline || !event.calendarUrl || !event.href) return;
    void saveEvent({
      calendarUrl: event.calendarUrl,
      eventInput: entradaConHorario(event, antes.start, antes.end),
      href: event.href,
    })
      .then(reload)
      .catch(() => {
        reload();
        toast.notify({ tone: 'danger', title: t('cal.error.updateEvent') });
      });
  }

  /** Aplica el alcance elegido tras arrastrar una instancia recurrente. */
  function confirmDragScope(scope: RecurrenceScope): void {
    const d = dragScope;
    if (!d || !d.event.calendarUrl || !d.event.href) return;
    const cal = allCalendars.find((c) => c.url === d.event.calendarUrl);
    const attendees = d.event.ical ? parseAttendees(d.event.ical) : [];
    const alarms = d.event.ical ? parseAlarms(d.event.ical) : [];
    const color = d.color ?? (d.event.ical ? parseColor(d.event.ical) : undefined);
    const rruleRaw = rruleCruda(d.event.ical);
    // Una serie de días completos arrastrada en el mes sigue siendo de días completos.
    const allDay = /^\d{8}$/.test(d.event.start);
    const edited: EventInput = {
      summary: d.event.summary,
      start: toDatetimeLocal(d.start),
      end: toDatetimeLocal(d.end),
      ...(allDay ? { allDay } : {}),
      ...(d.event.location ? { location: d.event.location } : {}),
      ...(d.event.description ? { description: d.event.description } : {}),
      ...(color ? { color } : {}),
      ...(d.event.conferenceUrl ? { conferenceUrl: d.event.conferenceUrl } : {}),
      ...(attendees.length ? { attendees, partstats: guestPartstats(d.event.ical) } : {}),
      ...(alarms.length ? { alarms } : {}),
      ...(rruleRaw ? { rruleRaw } : {}),
      // Arrastrar mueve la hora, no cambia la regla.
      recurrenceUnchanged: true,
    };
    const target: RecurTarget = {
      calendarId: cal?.id ?? '',
      calendarUrl: d.event.calendarUrl,
      uid: d.event.uid,
      href: d.event.href,
      etag: d.event.etag,
      masterIcal: d.event.ical ?? '',
      recurrenceId: parseIcalDate(d.event.start) ?? d.start,
      allDay,
    };
    const rule = d.event.ical ? (parseRecurrence(d.event.ical) ?? undefined) : undefined;
    setDragScope(null);
    moviendo.current++;
    void applyRecurringEdit(target, scope, edited, rule)
      .finally(() => moviendo.current--)
      .then(reload)
      .catch(() => {
        reload(); // deshace el bloque optimista de la rejilla
        toast.notify({ tone: 'danger', title: t('cal.error.updateEvent') });
      });
  }

  /** Cancela el arrastre recurrente: recarga para devolver el bloque a su sitio. */
  function cancelDragScope(): void {
    setDragScope(null);
    reload();
  }

  function openEdit(event: GridEvent): void {
    setModal({ open: true, editing: editingDe(event) });
  }

  /** El evento de la rejilla, como lo entiende el modal de edición. */
  function editingDe(event: GridEvent): EditingEvent {
    const start = parseIcalDate(event.start) ?? new Date();
    const allDay = /^\d{8}$/.test(event.start);
    const dtend = event.end ? (parseIcalDate(event.end) ?? undefined) : undefined;
    // El DTEND de un día completo es exclusivo; el campo «Fin» enseña el último día,
    // como la rejilla (un «8–10» de Apple se abría con fin el 11).
    const end = allDay ? finInclusivo(start, dtend) : dtend;
    // Recupera la RRULE, los invitados y los VALARM del maestro para no
    // perderlos al guardar (los recordatorios pueden venir de un cliente
    // CalDAV externo; la UI no los edita, solo los preserva).
    const recurrence = event.ical ? (parseRecurrence(event.ical) ?? undefined) : undefined;
    const rruleRaw = rruleCruda(event.ical);
    const invitees = event.ical ? parseAttendees(event.ical) : [];
    const alarms = event.ical ? parseAlarms(event.ical) : [];
    return {
      href: event.href,
      etag: event.etag,
      uid: event.uid,
      summary: event.summary,
      start,
      end,
      allDay,
      ...(parseTzid(event.ical) ? { tzid: parseTzid(event.ical)! } : {}),
      location: event.location,
      description: event.description,
      color: event.ical ? parseColor(event.ical) : undefined,
      conferenceUrl: event.conferenceUrl,
      transp: parseTransp(event.ical),
      recurrence,
      ...(rruleRaw ? { rruleRaw } : {}),
      invitees,
      alarms,
      calendarUrl: event.calendarUrl,
      ical: event.ical,
      readOnly: event.readOnly || offline,
    };
  }

  /**
   * «Duplicar» de la vista rápida: el mismo evento SIN identidad —href, etag y
   * uid nuevos— en el modal de creación, para retocarlo y guardarlo. Vale
   * también para copiarte un evento de una suscripción de solo lectura: la
   * copia nace en tu calendario por defecto, y esa sí es tuya.
   */
  function duplicateFromQuickView(event: GridEvent): void {
    setQuickView(null);
    if (offline) return;
    setModal({
      open: true,
      editing: {
        ...editingDe(event),
        href: null,
        etag: undefined,
        uid: undefined,
        ical: undefined,
        readOnly: false,
        ...(event.readOnly ? { calendarUrl: undefined } : {}),
      },
    });
  }

  /**
   * «Duplicar en otro día» de la vista rápida: la copia se guarda ya, sin formulario
   * (`copiaEnDia`), y el aviso deja quitarla. No lleva invitados, así que ni crearla ni
   * quitarla escribe a nadie.
   */
  function duplicarEn(event: GridEvent, dia: Date): void {
    setQuickView(null);
    if (offline) return;
    const eventInput = copiaEnDia(event, dia);
    const calendarUrl = event.readOnly ? calendarioNuevo?.url : event.calendarUrl;
    if (!eventInput || !calendarUrl) return;
    void saveEvent({ calendarUrl, eventInput })
      .then(({ href }) => {
        toast.notify({
          tone: 'success',
          title: t('toast.duplicated', { date: dayMonthLabel(locale, dia) }),
          duration: DURACION_DESHACER,
          action: {
            label: t('common.undo'),
            onClick: () =>
              void deleteEvent(href)
                .catch(() => toast.notify({ tone: 'danger', title: t('cal.error.deleteEvent') }))
                .finally(reload),
          },
        });
        reload();
      })
      .catch(() => toast.notify({ tone: 'danger', title: t('toast.duplicateFailed') }));
  }

  /** «Cambiar color» de la vista rápida: el evento donde está, con otro color. */
  function cambiarColor(event: GridEvent, color: string): void {
    setQuickView(null);
    if (offline || event.readOnly || !event.calendarUrl || !event.href) return;
    const start = parseIcalDate(event.start);
    if (!start) return;
    const end =
      (event.end ? parseIcalDate(event.end) : null) ??
      (/^\d{8}$/.test(event.start) ? addDays(start, 1) : start);
    // De una serie, ¿esta, las siguientes o todas? El mismo diálogo que al arrastrarla.
    if (tieneRepeticion(event.ical)) {
      setDragScope({ event, start, end, color });
      return;
    }
    const { color: _antes, ...entrada } = entradaConHorario(event, start, end);
    void saveEvent({
      calendarUrl: event.calendarUrl,
      eventInput: color ? { ...entrada, color } : entrada,
      href: event.href,
      ...(event.etag ? { etag: event.etag } : {}),
    })
      .then(reload)
      .catch(() => toast.notify({ tone: 'danger', title: t('cal.error.updateEvent') }));
  }

  /** Clic en un evento (cualquier vista): abre la vista rápida junto a él. */
  function openQuickView(event: GridEvent, anchor: DOMRect): void {
    setHueco(null);
    setQuickView({ event, anchor });
  }

  /** «Editar» de la vista rápida: cierra el popover y abre el modal completo. */
  /**
   * Responder a la invitación desde la vista rápida.
   *
   * El servicio acepta el PARTSTAT desde hace tiempo y hasta ahora solo se podía
   * contestar desde la bandeja de invitaciones — y quien abre una invitación casi
   * nunca viene de la bandeja: viene de ver el hueco en su semana. Aquí no había
   * nada que responder, así que había que salir y buscar el mismo evento otra vez.
   *
   * Se recarga después: el estado de la respuesta se pinta en el evento, y dejarlo
   * sin refrescar haría dudar de si se guardó. Y se recuenta la bandeja: el servicio
   * contesta también la invitación (y avisa a quien organiza), así que deja de estar
   * pendiente.
   */
  function responderInvitacion(
    event: GridEvent,
    status: 'accepted' | 'tentative' | 'declined',
  ): void {
    setQuickView(null);
    if (offline || !event.uid) return;
    void fetch('/api/partstat', {
      method: 'POST',
      headers: { 'content-type': 'application/json' },
      body: JSON.stringify({ id: event.uid, status }),
    })
      .then((r) => {
        if (!r.ok) throw new Error(String(r.status));
        toast.notify({ tone: 'success', title: t('popover.responded') });
        reload();
        contarInvitaciones();
      })
      .catch(() => toast.notify({ tone: 'danger', title: t('popover.respondFailed') }));
  }

  /**
   * ¿Estoy yo entre los asistentes de este evento? Y, si estoy, ¿qué he contestado?
   *
   * Se mira en el iCalendar crudo porque es lo único que trae el evento —no hay
   * lista de asistentes en el modelo—, y se comprueba MI dirección y no solo que
   * haya asistentes: al organizador no se le pregunta «¿vas a ir?» a su propia
   * reunión, y ofrecerle un botón que el servicio va a rechazar con un 404 es
   * exactamente lo que no se hace. null: no me han invitado.
   */
  const respuestaVista = miRespuesta(quickView?.event.ical, user.email);
  // De qué calendario es el evento abierto, para la vista rápida. Con uno solo no se
  // dice: sería decir siempre lo mismo.
  const calendarioVista =
    quickView && allCalendars.length > 1
      ? allCalendars.find((c) => c.url === quickView.event.calendarUrl)?.displayName
      : undefined;
  // «Escribir a las personas invitadas»: el redactor de Mail (con la org de la sesión,
  // ADR 0056) con el organizador y los invitados, sin mí, y el título de asunto. Sin
  // nadie más que yo, no hay botón.
  const destinatariosVista = destinatariosDe(quickView?.event.ical, user.email);
  const escribirVista =
    quickView && destinatariosVista.length > 0
      ? enlaceEscribir(appUrl('mail', '', user.tenant), destinatariosVista, quickView.event.summary)
      : undefined;

  function editFromQuickView(event: GridEvent): void {
    setQuickView(null);
    openEdit(event);
  }

  /**
   * «Eliminar» de la vista rápida. Los eventos de solo lectura no llegan aquí (el
   * popover no muestra la acción). Una serie recurrente pregunta el alcance
   * (este / este y siguientes / todos) antes de borrar, para no perder la serie.
   * Un evento suelto y sin invitados se puede recuperar desde el aviso
   * (`puedeDeshacerBorrado`): se vuelve a escribir su .ics, recordatorios incluidos.
   */
  function deleteFromQuickView(event: GridEvent): void {
    setQuickView(null);
    if (offline || event.readOnly || !event.href) return;
    if (tieneRepeticion(event.ical)) {
      setDeleteScope(event);
      return;
    }
    const href = event.href;
    const ical = puedeDeshacerBorrado(event) ? event.ical : undefined;
    void deleteEvent(href)
      .then(() => {
        toast.notify({
          tone: 'success',
          title: t('toast.eventDeleted'),
          ...(ical
            ? {
                duration: DURACION_DESHACER,
                action: { label: t('common.undo'), onClick: () => deshacerBorrado(href, ical) },
              }
            : {}),
        });
        reload();
      })
      .catch(() => toast.notify({ tone: 'danger', title: t('cal.error.deleteEvent') }));
  }

  /** Recrea el evento recién borrado en su mismo href, con su UID y su .ics. */
  function deshacerBorrado(href: string, ical: string): void {
    if (offline) return;
    void restoreEvent(href, ical)
      .then(() => {
        toast.notify({ tone: 'success', title: t('toast.eventRestored') });
        reload();
      })
      .catch(() => toast.notify({ tone: 'danger', title: t('toast.eventRestoreFailed') }));
  }

  /** Aplica el alcance elegido para borrar una instancia recurrente. */
  function confirmDeleteScope(scope: RecurrenceScope): void {
    if (offline) return;
    const event = deleteScope;
    setDeleteScope(null);
    if (!event || !event.href) return;
    const cal = allCalendars.find((c) => c.url === event.calendarUrl);
    const target: RecurTarget = {
      calendarId: cal?.id ?? '',
      calendarUrl: event.calendarUrl ?? '',
      uid: event.uid ?? '',
      href: event.href,
      etag: event.etag,
      masterIcal: event.ical ?? '',
      recurrenceId: parseIcalDate(event.start) ?? new Date(),
      allDay: /^\d{8}$/.test(event.start),
    };
    void applyRecurringDelete(target, scope)
      .then(() => {
        toast.notify({ tone: 'success', title: t('toast.eventDeleted') });
        reload();
      })
      .catch(() => toast.notify({ tone: 'danger', title: t('cal.error.deleteEvent') }));
  }

  /** Refresca ahora una suscripción ICS y recarga sus eventos. */
  function refreshNow(c: Calendar): void {
    if (offline || !c.id) return;
    void refreshSubscription(c.id)
      .then(() => {
        toast.notify({ tone: 'success', title: t('cal.sub.updated') });
        loadCalendars();
        reload();
      })
      .catch(() => toast.notify({ tone: 'danger', title: t('cal.error.updateSub') }));
  }

  // Lo que se imprime: los días de la vista, sin los del mes vecino.
  const periodo = imprimiendo
    ? diasDelPeriodo(mode, cursor, diasDeSemana(cursor, ajustes.finesDeSemana))
    : [];

  const sidebar = (
    <Sidebar
      // Sin «Crear evento» en la cabecera: es el «+» flotante, en todos los anchos (ver el
      // `BotonFlotante` de abajo). Producto pidió un solo control (2026-11-25).
      // «Trae tus calendarios»: la migración solo tenía puerta en la consola de
      // administración, y quien estrena Sytue con la agenda vacía no va a buscarla ahí.
      // Se pinta solo si la organización tiene conectado un origen.
      footer={
        <div class="space-y-2">
          <LinkedServices
            service="calendar"
            basePath={import.meta.env.BASE_URL}
            labels={{
              create: t('nav.createEvent'),
              title: t('event.title'),
              text: t('event.description'),
              start: t('event.start'),
              end: t('event.end'),
              allDay: t('event.allDay'),
              location: t('event.location'),
              previousMonth: t('nav.prevMonth'),
              nextMonth: t('nav.nextMonth'),
            }}
          />
          <ImportData domains={['calendar']} onFinished={loadCalendars} />
        </div>
      }
    >
      {estrecha ? (
        <BloqueVistaMovil
          t={t}
          mode={mode}
          onMode={elegirVista}
          onBuscar={() => setSearchOpen(true)}
          recordatorios={
            <ReminderCenter t={t} locale={locale} estado={recordatorios} disparador="fila" />
          }
          invitaciones={pendingInvites}
          onInvitaciones={() => setInvitesOpen(true)}
        />
      ) : null}
      <MiniMonth
        locale={locale}
        cursor={cursor}
        onPick={(day) => setCursor(day)}
        onShift={(delta) => setCursor((c) => addMonthsClamped(c, delta))}
        semana={mode === 'week'}
        finesDeSemana={ajustes.finesDeSemana}
        events={eventosDelMes}
      />
      <ProximoEventoHoy
        t={t}
        locale={locale}
        events={shownEvents}
        accentColor={DEFAULT_ACCENT}
        onOpen={openQuickView}
      />
      <div class="mb-4">
        <div class="flex items-center justify-between pt-1 pr-1 pb-1.5 pl-2.5">
          <p class="sytue-overline text-sidebar-fg-muted">{t('nav.myCalendars')}</p>
          {/* Los mismos botones de cabecero que Mail y Notepads (`SidebarAction`);
              antes eran tres <button> a mano con estas mismas clases. */}
          <div class="flex items-center gap-0.5">
            {canManageResources && !offline ? (
              <SidebarAction
                label={t('resources.manage')}
                icon={<Icon name="building" size={16} />}
                onClick={() => setResourcesOpen(true)}
              />
            ) : null}
            <SidebarAction
              label={t('subscribe.byUrl')}
              disabled={offline}
              icon={<Icon name="globe" size={16} />}
              onClick={() => setSubscribeOpen(true)}
            />
            <SidebarAction
              label={t('cal.create')}
              disabled={offline}
              icon={<Icon name="plus" size={16} />}
              onClick={() => setCalModal({ open: true, editing: null })}
            />
          </div>
        </div>
        {loadingCals ? (
          // Esqueleto con la geometría de una fila, tintado para el fondo de
          // marca oscuro (bg-bg-subtle sería un destello claro sobre negro).
          <ul aria-hidden="true" class="flex flex-col gap-0.5">
            <li class="list-none">
              <Skeleton
                height="36px"
                style={{ backgroundColor: 'var(--sytue-sidebar-hover-bg)' }}
              />
            </li>
            <li class="list-none">
              <Skeleton
                height="36px"
                style={{ backgroundColor: 'var(--sytue-sidebar-hover-bg)' }}
              />
            </li>
          </ul>
        ) : calendars.length === 0 ? (
          <p class="text-sidebar-fg-muted px-2.5 py-2 text-sm">{t('nav.noCalendars')}</p>
        ) : (
          <ul class="flex flex-col gap-0.5">
            {calendars.map((c) => (
              <li
                key={c.url}
                class="group hover:bg-sidebar-hover flex items-center gap-1 rounded-md pr-1 transition-colors duration-150"
              >
                <label class="text-sidebar-fg flex min-w-0 flex-1 cursor-pointer items-center gap-2.5 py-2 pl-2.5 text-base font-medium pointer-coarse:min-h-[max(44px,2.75rem)]">
                  <Checkbox
                    ringClass="sytue-focus-ring-chrome"
                    checked={visible.has(c.url)}
                    onChange={() => toggleVisible(c.url)}
                    aria-label={t('nav.showCalendar', { name: c.displayName })}
                    // Aro del color del texto del menú: la casilla lleva el color del
                    // calendario, y uno del tono del carril desaparecía sobre él.
                    class="ring-sidebar-fg h-3.5 w-3.5 shrink-0 cursor-pointer rounded-[2px] ring-[1.5px]"
                    // El checkbox lleva el color del calendario (accent-color
                    // nativo); esquema claro para que el estado sin marcar se
                    // vea sobre el fondo de marca oscuro.
                    style={{
                      accentColor: colorDeUsuario(c.color) ?? 'var(--sytue-primary-500)',
                      colorScheme: 'light',
                    }}
                  />
                  <span class="min-w-0 flex-1 truncate" title={c.displayName}>
                    {c.displayName}
                  </span>
                  {c.readOnly ? (
                    <Icon
                      name="globe"
                      size={14}
                      class="text-sidebar-fg-muted shrink-0"
                      label={t('cal.subscribedReadOnly')}
                    />
                  ) : null}
                </label>
                {!offline ? (
                  <Dropdown
                    cierraAlElegir
                    label={t('nav.calendarOptions', { name: c.displayName })}
                    trigger={(props) => (
                      <button
                        type="button"
                        {...props}
                        // Abre un menú DENTRO de la barra, así que en móvil no
                        // debe cerrar el cajón: se llevaría por delante el menú
                        // que se acaba de abrir. Sus opciones sí lo cierran, y
                        // eso se conserva: el `Dropdown` las monta como hermanas
                        // del disparador, no dentro, así que no heredan la marca.
                        data-mantiene-nav
                        aria-label={t('nav.calendarOptions', { name: c.displayName })}
                        title={t('cal.options')}
                        class={cx(
                          'text-sidebar-fg-muted rounded-control grid h-6 w-6 shrink-0 place-items-center pointer-coarse:min-h-[max(44px,2.75rem)] pointer-coarse:min-w-[max(44px,2.75rem)]',
                          'transition-[color,background-color,opacity] duration-150',
                          'hover:bg-sidebar-hover hover:text-sidebar-fg',
                          'sytue-focus-ring-chrome',
                          // Visible al pasar/enfocar la fila o con el menu abierto; en
                          // puntero grueso, siempre (sin hover era inalcanzable).
                          'opacity-0 group-focus-within:opacity-100 group-hover:opacity-100 pointer-coarse:opacity-100',
                          props['aria-expanded'] && 'opacity-100',
                        )}
                      >
                        <KebabGlyph />
                      </button>
                    )}
                  >
                    <VerCalendarios
                      t={t}
                      url={c.url}
                      visibles={visible}
                      conocidos={knownUrls.current}
                      onMostrar={mostrarSolo}
                    />
                    {c.readOnly ? (
                      <>
                        <MenuItem onClick={() => refreshNow(c)}>{t('cal.refresh')}</MenuItem>
                        <MenuSeparator />
                      </>
                    ) : null}
                    {/* El que ya lo es se dice con la marca, y no se puede quitar: siempre
                        hay uno. */}
                    {!c.readOnly && c.id ? (
                      <MenuItem
                        role="menuitemradio"
                        aria-checked={c === calendarioNuevo}
                        {...(c === calendarioNuevo
                          ? { icon: <Icon name="check" size={16} /> }
                          : {})}
                        onClick={() => {
                          cambiarAjustes({ ...ajustes, calendario: c.id ?? '' });
                          toast.notify({
                            tone: 'success',
                            title: t('toast.defaultCalendarSet', { name: c.displayName }),
                          });
                        }}
                      >
                        {t('cal.useForNew')}
                      </MenuItem>
                    ) : null}
                    <MenuItem onClick={() => setCalModal({ open: true, editing: c })}>
                      {t('nav.rename')}
                    </MenuItem>
                    <MenuItem onClick={() => setCalModal({ open: true, editing: c })}>
                      {t('nav.changeColour')}
                    </MenuItem>
                    {/* Compartir con ACL: solo calendarios propios editables (no las
                      suscripciones ICS de solo lectura). */}
                    {!c.readOnly ? (
                      <MenuItem onClick={() => setSharingCal(c)}>{t('cal.share')}</MenuItem>
                    ) : null}
                    {/* El calendario entero como .ics: para llevárselo a otra app o dárselo
                      a quien no está en la organización. Vale también para una suscripción
                      de solo lectura — es SU copia de esos eventos, no la del origen. Como
                      enlace (`href`) y no `onClick`: es una descarga de verdad (el servicio
                      manda Content-Disposition: attachment) y el navegador ya sabe hacerla;
                      no navega fuera, así que no hace falta `target="_blank"`. */}
                    {c.id ? (
                      <MenuItem href={calendarIcsUrl(c.id)}>{t('cal.downloadIcs')}</MenuItem>
                    ) : null}
                    {!c.isDefault ? (
                      <>
                        <MenuSeparator />
                        <MenuItem danger onClick={() => setDeleting(c)}>
                          {c.readOnly ? t('cal.sub.delete') : t('common.delete')}
                        </MenuItem>
                      </>
                    ) : null}
                  </Dropdown>
                ) : null}
              </li>
            ))}
          </ul>
        )}
      </div>

      {/* «Compartido conmigo»: calendarios que otros han compartido con el usuario
          (color del dueño + badge de permiso con TEXTO). Los reader no son
          editables (readOnly bloquea arrastrar/editar, como una suscripción); los
          writer sí. Se pintan por el mismo camino CalDAV que los propios. */}
      {sharedCalendars.length > 0 ? (
        <div class="mb-4">
          <div class="flex items-center pt-1 pr-1 pb-1.5 pl-2.5">
            <p class="sytue-overline text-sidebar-fg-muted">{t('cal.sharedWithMe')}</p>
          </div>
          <ul class="flex flex-col gap-0.5">
            {sharedCalendars.map((c) => (
              <li
                key={c.url}
                class="hover:bg-sidebar-hover flex items-center gap-1 rounded-md pr-2 transition-colors duration-150"
              >
                <label class="text-sidebar-fg flex min-w-0 flex-1 cursor-pointer items-center gap-2.5 py-2 pl-2.5 text-base font-medium pointer-coarse:min-h-[max(44px,2.75rem)]">
                  <Checkbox
                    ringClass="sytue-focus-ring-chrome"
                    checked={visible.has(c.url)}
                    onChange={() => toggleVisible(c.url)}
                    aria-label={t('nav.showCalendar', { name: c.displayName })}
                    // El mismo aro que en «Mis calendarios».
                    class="ring-sidebar-fg h-3.5 w-3.5 shrink-0 cursor-pointer rounded-[2px] ring-[1.5px]"
                    style={{
                      accentColor: colorDeUsuario(c.color) ?? 'var(--sytue-primary-500)',
                      colorScheme: 'light',
                    }}
                  />
                  <span
                    class="min-w-0 flex-1 truncate"
                    title={c.sharedBy ? t('nav.sharedBy', { name: c.sharedBy }) : c.displayName}
                  >
                    {c.displayName}
                  </span>
                </label>
                <span
                  class={cx(
                    'text-2xs shrink-0 rounded-sm px-1.5 py-0.5 font-semibold',
                    c.permission === 'writer'
                      ? 'bg-sidebar-hover text-sidebar-fg'
                      : 'border-sidebar-fg-muted/40 text-sidebar-fg-muted border',
                  )}
                  title={t(
                    c.permission === 'writer' ? 'nav.permWriterTitle' : 'nav.permReaderTitle',
                  )}
                >
                  {t(c.permission === 'writer' ? 'nav.permWriter' : 'nav.permReader')}
                </span>
              </li>
            ))}
          </ul>
        </div>
      ) : null}
      {/* Con un calendario no hay qué combinar. */}
      {allCalendars.length > 1 ? (
        <Conjuntos
          t={t}
          userId={user.id}
          aLaVista={allCalendars.flatMap((c) => (c.id && visible.has(c.url) ? [c.id] : []))}
          onPoner={ponerConjunto}
        />
      ) : null}
      {/* Una sola puerta a la página de ajustes, como en Mail (design.md §8.4). Encima,
          «Compartir mi disponibilidad»: es de leer tu agenda, así que vale sin red. */}
      <SidebarSection>
        <SidebarItem
          label={t('availability.open')}
          icon={<Icon name="clock" size={18} />}
          onClick={() => setDisponibilidadOpen(true)}
        />
        <SidebarItem
          label={t('import.title')}
          disabled={offline || escribibles.length === 0}
          icon={<Icon name="upload" size={18} />}
          onClick={() => setImportarOpen(true)}
        />
        <SidebarItem
          label={t('print.action')}
          icon={<PrintGlyph />}
          onClick={() => {
            setAjustesOpen(false);
            imprimir();
          }}
        />
        <SidebarItem
          label={t('nav.settings')}
          active={ajustesOpen}
          icon={<Icon name="settings" size={18} />}
          onClick={() => setAjustesOpen(true)}
        />
      </SidebarSection>
    </Sidebar>
  );

  return (
    <SytueShell
      currentApp="calendar"
      user={user}
      hubBaseUrl={hubBaseUrl}
      accessToken={getAccessToken}
      // Sin esto la topbar (buscador global, cuenta, notificaciones, aviso de
      // «sin conexión») se queda en el idioma por defecto mientras el cuerpo va
      // en el del usuario: media pantalla en inglés y media en castellano.
      locale={locale}
    >
      {/* La topbar global ya la pinta la Sytue Shell: el AppShell ocupa el resto del viewport. */}
      <AppShell
        topbar={null}
        class="h-[calc(100dvh-var(--spacing-topbar))]!"
        sidebar={sidebar}
        // En el teléfono el dedo en vertical es del asa (mes · semana · agenda) y del
        // desplazamiento. El del navegador lo apaga `overscroll-behavior-y` en app.css.
        pullToRefresh={false}
        {...(estrecha
          ? {
              // Sin color propio: el de la barra, que en el teléfono es de color.
              mobileBarCenter: (
                <h1
                  class="text-md truncate font-semibold"
                  aria-label={compactTitle(locale, cursor, new Date())}
                >
                  <span class="max-[359px]:hidden">{compactTitle(locale, cursor, new Date())}</span>
                  <span class="min-[360px]:hidden">
                    {compactTitleNarrow(locale, cursor, new Date())}
                  </span>
                </h1>
              ),
              mobileBarActions: (
                <AccionesBarraCompacta
                  t={t}
                  locale={locale}
                  hoy={new Date()}
                  onHoy={() => setCursor(new Date())}
                />
              ),
              // Lo pendiente del cajón (recordatorios e invitaciones), que en el
              // teléfono ya no se ve en ninguna cabecera.
              ...(recordatorios.lista.length + pendingInvites > 0
                ? {
                    mobileNavNotice: t('nav.menuPending', {
                      count: recordatorios.lista.length + pendingInvites,
                    }),
                  }
                : {}),
            }
          : {})}
      >
        {imprimiendo ? (
          <ListaImpresa
            t={t}
            locale={locale}
            titulo={
              mode === 'agenda' ? periodLabel(locale, periodo) : titleFor(mode, cursor, locale)
            }
            dias={listaImpresa(periodo, shownEvents)}
          />
        ) : null}
        <div class="sytue-no-print flex h-full flex-col">
          {/* En móvil la cabecera NO envuelve en dos filas: es UNA fila que se
              desplaza de lado (ver scrollX.ts en @sytue/ui). El salto de línea
              robaba media pantalla al calendario, que es lo caro en un teléfono. */}
          {compacto ? null : (
            <div class="relative">
              <header
                data-scroll-x
                ref={cabecera.ref}
                class={cx(
                  'bg-surface text-text border-border flex flex-wrap items-center gap-x-3 gap-y-2 border-b px-4 py-2.5',
                  FILA_UNICA_EN_MOVIL,
                  mascaraScrollX(cabecera.antes, cabecera.queda),
                  // `useEstrecha` arranca en false para que la hidratación vea el árbol del
                  // servidor: con el mes compacto, por debajo de 640, esta cabecera solo se
                  // pintaría ese primer instante, antes de saltar a él. Se oculta.
                  posicionDeVista(mode) !== null && 'max-sm:hidden',
                )}
              >
                <div class="border-border-strong divide-border rounded-control inline-flex items-center divide-x overflow-hidden border bg-[var(--sytue-surface)] shadow-[var(--shadow-xs)]">
                  {/* El atajo va en el `title`, no en el nombre accesible: un lector de
                  pantalla no navega por teclas de una sola letra y leer «(T)» tras
                  cada botón sería ruido. En móvil («3 días»), «Hoy» ya está en la barra
                  superior como en el resto de vistas. */}
                  {estrecha ? null : (
                    <button
                      type="button"
                      title={t('header.shortcut', { label: t('header.today'), key: 'T' })}
                      onClick={() => setCursor(new Date())}
                      class={cx(
                        'text-text inline-flex h-8 items-center px-3 text-sm font-semibold max-sm:hidden pointer-coarse:min-h-[max(44px,2.75rem)]',
                        'hover:bg-surface-sunken active:bg-surface-sunken transition-colors duration-150',
                        HEADER_FOCUS,
                      )}
                    >
                      {t('header.today')}
                    </button>
                  )}
                  <button
                    type="button"
                    aria-label={t('nav.prev')}
                    title={t('header.shortcut', { label: t('nav.prev'), key: 'P' })}
                    onClick={() => navigate(-1)}
                    class={cx(
                      'text-text-muted hover:text-text hover:bg-surface-sunken grid h-8 w-8 place-items-center transition-colors duration-150 pointer-coarse:min-h-[max(44px,2.75rem)] pointer-coarse:min-w-[max(44px,2.75rem)]',
                      HEADER_FOCUS,
                    )}
                  >
                    <Icon name="chevronLeft" size={16} />
                  </button>
                  <button
                    type="button"
                    aria-label={t('nav.next')}
                    title={t('header.shortcut', { label: t('nav.next'), key: 'N' })}
                    onClick={() => navigate(1)}
                    class={cx(
                      'text-text-muted hover:text-text hover:bg-surface-sunken grid h-8 w-8 place-items-center transition-colors duration-150 pointer-coarse:min-h-[max(44px,2.75rem)] pointer-coarse:min-w-[max(44px,2.75rem)]',
                      HEADER_FOCUS,
                    )}
                  >
                    <Icon name="chevronRight" size={16} />
                  </button>
                </div>
                {/* `basis-48`: una fecha larga se recorta antes que partir la barra en dos filas.
                    En móvil («3 días») el `<h1>` es el título de la barra superior. */}
                {estrecha ? (
                  <h2
                    class="sytue-h3 text-text min-w-0 truncate md:grow md:basis-48"
                    title={titleFor(mode, cursor, locale)}
                  >
                    {titleFor(mode, cursor, locale)}
                  </h2>
                ) : (
                  <h1
                    class="sytue-h3 text-text min-w-0 truncate md:grow md:basis-48"
                    title={titleFor(mode, cursor, locale)}
                  >
                    {titleFor(mode, cursor, locale)}
                  </h1>
                )}
                {/* En móvil (por debajo de `sm:`), buscar, recordatorios, invitaciones y el
                    selector de vista viven siempre en el cajón (`BloqueVistaMovil`), en
                    todas las vistas — también en la de varios días. */}
                {estrecha ? null : (
                  <>
                    <button
                      type="button"
                      aria-label={t('search.events')}
                      title={t('header.shortcut', { label: t('search.events'), key: '/' })}
                      onClick={() => setSearchOpen(true)}
                      class={cx('ml-auto max-sm:hidden', HEADER_ICON_BTN, HEADER_FOCUS)}
                    >
                      <Icon name="search" size={18} />
                    </button>
                    <ReminderCenter
                      t={t}
                      locale={locale}
                      estado={recordatorios}
                      class="max-sm:hidden"
                    />
                    <button
                      type="button"
                      onClick={() => setInvitesOpen(true)}
                      class={cx(
                        'border-border-strong text-text rounded-control inline-flex h-8 items-center gap-1.5 border px-3 text-sm font-semibold max-sm:hidden pointer-coarse:min-h-[max(44px,2.75rem)]',
                        'hover:bg-surface-sunken active:bg-surface-sunken transition-colors duration-150',
                        HEADER_FOCUS,
                      )}
                    >
                      {/* `users`, no `bell`: la campana ya es el centro de recordatorios,
                      que vive justo a la izquierda — dos campanas seguidas con
                      significados distintos no distinguen nada. */}
                      <Icon name="users" size={16} />
                      {t('header.invitations')}
                      {pendingInvites > 0 ? (
                        <Badge
                          count
                          class="ml-1"
                          aria-label={t('header.pending', { count: pendingInvites })}
                        >
                          {pendingInvites}
                        </Badge>
                      ) : null}
                    </button>
                    <SelectorVista t={t} mode={mode} onChange={elegirVista} class="max-sm:hidden" />
                  </>
                )}
              </header>
              <FlechasTira tira={cabecera.ref} antes={cabecera.antes} queda={cabecera.queda} />
            </div>
          )}
          {/* La franja de solo lectura de cada calendario compartido de lector que está a
              la vista, con su «Pedir acceso de edición»; y, para el dueño que llega desde
              el aviso, la de quién se lo pide. Al conceder, el aviso del Hub la quita. */}
          {sharedCalendars
            .filter(
              (c) => c.id && c.permission === 'reader' && !c.subscription && visible.has(c.url),
            )
            .map((c) => (
              <FranjaPeticion
                key={c.id}
                endpoint={`/api/edit-requests?calendar=${encodeURIComponent(c.id ?? '')}`}
                soloLectura={!offline}
                puedeConceder={false}
                pedida={c.editRequested ?? false}
                mensaje={translate(locale, 'readOnly.sharedWithYou', { name: c.displayName })}
                locale={locale}
                concedido="calendar.access.granted"
                recurso={c.id ?? ''}
                alConceder={loadCalendars}
              />
            ))}
          {calendarioDelAviso && calendars.some((c) => c.id === calendarioDelAviso) ? (
            <FranjaPeticion
              endpoint={`/api/edit-requests?calendar=${encodeURIComponent(calendarioDelAviso)}`}
              soloLectura={false}
              puedeConceder
              mensaje=""
              locale={locale}
            />
          ) : null}

          {/* Con los ajustes, lo que desplaza es esto: les deja al final el hueco del «+»
              flotante. Con la rejilla no, que mide la altura entera y desplaza por dentro
              (la semana y la agenda dejan su hueco ahí); el mes no desplaza, y el «+» se
              queda sobre la esquina del último día, que se abre pulsando su número. */}
          <div class={cx('min-h-0 flex-1 overflow-auto', ajustesOpen && 'sytue-reserva-flotante')}>
            {ajustesOpen ? (
              <CalendarSettings
                t={t}
                locale={locale}
                ajustes={ajustes}
                calendars={escribibles}
                onChange={cambiarAjustes}
                onClose={() => setAjustesOpen(false)}
              />
            ) : posicion ? (
              // La geometría no depende de los datos: cargando, la hoja es la misma sin
              // puntos y la lista enseña su esqueleto; el error va en el sitio de la lista.
              <MesCompacto
                t={t}
                locale={locale}
                cursor={cursor}
                hoy={new Date()}
                events={shownEvents}
                posicion={posicion}
                onPosicion={(p) => elegirVista(vistaDePosicion(p))}
                agenda={
                  <CalendarGrid
                    locale={locale}
                    mode="agenda"
                    cursor={cursor}
                    events={shownEvents}
                    onSelectEvent={openQuickView}
                    onCreateAt={openCreate}
                    onCreateRange={openCreateRange}
                    onMoveResize={moveResizeEvent}
                    vista={ajustes}
                  />
                }
                horario={
                  mode === 'day' ? (
                    <CalendarGrid
                      locale={locale}
                      mode="day"
                      cursor={cursor}
                      events={shownEvents}
                      onSelectEvent={openQuickView}
                      onCreateAt={openCreate}
                      onCreateRange={openCreateRange}
                      onMoveResize={moveResizeEvent}
                      vista={ajustes}
                      telefono={{
                        onMoverDia: (d) => setCursor((c) => addDays(c, d)),
                        cargando: loadingCals || loadingEvents || eventsByCal.range !== rangeKey,
                      }}
                    />
                  ) : undefined
                }
                onConmutarHoras={() => elegirVista(mode === 'day' ? 'week' : 'day')}
                cargando={loadingCals || (loadingEvents && shownEvents.length === 0)}
                atenuado={loadingEvents && shownEvents.length > 0}
                panel={
                  !loadingCals && error ? (
                    <div class="flex flex-1 items-start justify-center p-6">
                      <EmptyState
                        title={t('load.error')}
                        description={error}
                        tone="error"
                        spot="errorRetry"
                        action={
                          <Button
                            variant="secondary"
                            size="sm"
                            onClick={() => (calendars.length === 0 ? loadCalendars() : reload())}
                          >
                            {t('common.retry')}
                          </Button>
                        }
                      />
                    </div>
                  ) : undefined
                }
                onElegir={setCursor}
                onMoverMes={(d) =>
                  setCursor((c) =>
                    posicion === 'semana' ? addDays(c, 7 * d) : addMonthsClamped(c, d),
                  )
                }
                onSelectEvent={openQuickView}
              />
            ) : loadingCals ||
              (loadingEvents && shownEvents.length === 0 && eventsByCal.range === '') ? (
              <GridSkeleton locale={locale} mode={mode} finesDeSemana={ajustes.finesDeSemana} />
            ) : error ? (
              <div class="flex h-full items-center justify-center p-6">
                <EmptyState
                  title={t('load.error')}
                  description={error}
                  tone="error"
                  spot="errorRetry"
                  action={
                    <Button
                      variant="secondary"
                      size="sm"
                      onClick={() => (calendars.length === 0 ? loadCalendars() : reload())}
                    >
                      {t('common.retry')}
                    </Button>
                  }
                />
              </div>
            ) : (
              // Refresco con datos previos (cambiar de mes/vista): rejilla atenuada
              // en vez de esqueleto — sin parpadeo de layout en cada navegación.
              <div
                class={cx(
                  'h-full transition-opacity duration-150',
                  loadingEvents && 'pointer-events-none opacity-60',
                )}
                aria-busy={loadingEvents || undefined}
              >
                <CalendarGrid
                  locale={locale}
                  mode={mode}
                  cursor={cursor}
                  events={shownEvents}
                  onSelectEvent={openQuickView}
                  onCreateAt={openCreate}
                  onOpenDay={(d) => {
                    setCursor(d);
                    setMode('day');
                  }}
                  onCreateRange={openCreateRange}
                  onMoveResize={moveResizeEvent}
                  vista={ajustes}
                  borrador={hueco}
                />
              </div>
            )}
          </div>
        </div>
      </AppShell>
      {/* «Crear evento» es el «+» flotante, abajo a la derecha y en todos los anchos: al
          alcance del pulgar en el teléfono, donde el menú lateral es un cajón cerrado, y
          el mismo sitio en escritorio. También en el mes del teléfono, donde era un «+» de
          la barra: crea en el día elegido, que es el cursor. Sin red no se ofrece. El
          atajo, en el tooltip y no en el nombre accesible: un lector de pantalla no navega
          por teclas de una sola letra. */}
      {offline ? null : (
        <BotonFlotante
          label={t('nav.createEvent')}
          title={t('header.shortcut', { label: t('nav.createEvent'), key: 'C' })}
          onClick={() => openCreate(cursor)}
        />
      )}

      <EventModal
        t={t}
        locale={locale}
        open={modal.open}
        calendars={eventTargets}
        editing={modal.editing}
        recordatorioPorDefecto={ajustes.recordatorio}
        calendarioPorDefecto={calendarioNuevo?.url}
        userId={user.id}
        ocupados={shownEvents}
        miCorreo={user.email}
        onClose={() => setModal({ open: false, editing: null })}
        onSaved={reload}
      />

      {hueco ? (
        <CreacionRapida
          t={t}
          locale={locale}
          hueco={hueco}
          calendario={escribibles.length > 1 ? calendarioNuevo?.displayName : undefined}
          onGuardar={guardarRapido}
          onMas={(summary) => {
            setHueco(null);
            setModal({
              open: true,
              editing: { href: null, summary, start: hueco.start, end: hueco.end },
            });
          }}
          onClose={() => setHueco(null)}
        />
      ) : null}

      <ImportarIcs
        t={t}
        open={importarOpen}
        calendars={escribibles}
        porDefecto={calendarioNuevo?.url}
        onClose={() => setImportarOpen(false)}
        onImported={reload}
      />

      <CalendarModal
        t={t}
        open={calModal.open}
        editing={calModal.editing}
        onClose={() => setCalModal({ open: false, editing: null })}
        onSaved={loadCalendars}
      />

      <SubscribeModal
        t={t}
        open={subscribeOpen}
        onClose={() => setSubscribeOpen(false)}
        onSaved={loadCalendars}
      />

      <ShareCalendarModal t={t} calendar={sharingCal} onClose={() => setSharingCal(null)} />

      <ResourcesModal t={t} open={resourcesOpen} onClose={() => setResourcesOpen(false)} />

      <Disponibilidad
        t={t}
        locale={locale}
        open={disponibilidadOpen}
        ajustes={ajustes}
        onClose={() => setDisponibilidadOpen(false)}
      />

      <IrAFecha
        t={t}
        open={irAFechaOpen}
        cursor={cursor}
        onIr={setCursor}
        onClose={() => setIrAFechaOpen(false)}
      />
      <SearchPanel
        t={t}
        locale={locale}
        open={searchOpen}
        onClose={() => setSearchOpen(false)}
        calendars={calendars}
        onOpenResult={(start) => {
          // Navega al día del evento: la rejilla lo muestra en contexto (su
          // popover permite ver detalles/editar/eliminar).
          setCursor(start);
          setMode('day');
        }}
      />

      <DeleteCalendarModal
        t={t}
        calendar={deleting}
        onClose={() => setDeleting(null)}
        onDeleted={loadCalendars}
      />

      <InvitationsModal
        t={t}
        locale={locale}
        open={invitesOpen}
        onClose={() => setInvitesOpen(false)}
        onCountChange={setPendingInvites}
      />

      <ScopeDialog
        t={t}
        open={dragScope !== null}
        op="edit"
        conSiguientes={permiteSiguientes(rruleCruda(dragScope?.event.ical))}
        onConfirm={confirmDragScope}
        onClose={cancelDragScope}
      />

      <ScopeDialog
        t={t}
        open={deleteScope !== null}
        op="delete"
        onConfirm={confirmDeleteScope}
        onClose={() => setDeleteScope(null)}
      />

      <EventPopover
        t={t}
        locale={locale}
        event={quickView?.event ?? null}
        anchor={quickView?.anchor ?? null}
        accentColor={DEFAULT_ACCENT}
        onClose={() => setQuickView(null)}
        onEdit={editFromQuickView}
        onDelete={deleteFromQuickView}
        onDuplicate={duplicateFromQuickView}
        {...(offline ? {} : { onDuplicarEn: duplicarEn, onColor: cambiarColor })}
        calendario={calendarioVista}
        escribir={escribirVista}
        // Solo donde HAY invitación que contestar: si el evento no tiene
        // asistentes, ofrecer «¿vas a ir?» sobre una cita propia no significa nada.
        {...(respuestaVista !== null
          ? { onResponder: responderInvitacion, respuesta: respuestaVista }
          : {})}
      />
    </SytueShell>
  );
}

/**
 * «Mostrar solo este calendario» y «Mostrar todos los calendarios», arriba del menú «⋮»
 * de cada calendario, con su separador. «Solo este» no sale si ya es el único a la
 * vista, ni «Todos» si no falta ninguno; sin ninguna de las dos, nada. `onMostrar` con
 * la URL deja solo ese; sin ella, todos.
 */
export function VerCalendarios({
  t,
  url,
  visibles,
  conocidos,
  onMostrar,
}: {
  t: T;
  url: string;
  visibles: ReadonlySet<string>;
  conocidos: Iterable<string>;
  onMostrar: (url?: string) => void;
}): JSX.Element | null {
  const unico = visibles.size === 1 && visibles.has(url);
  const falta = [...conocidos].some((u) => !visibles.has(u));
  if (unico && !falta) return null;
  return (
    <>
      {!unico ? <MenuItem onClick={() => onMostrar(url)}>{t('nav.showOnly')}</MenuItem> : null}
      {falta ? <MenuItem onClick={() => onMostrar()}>{t('nav.showAll')}</MenuItem> : null}
      <MenuSeparator />
    </>
  );
}

/**
 * MiniMonth — mini-calendario mensual de la barra lateral (sobre el fondo de
 * marca oscuro). Navega el cursor: elegir un dia lo fija, las flechas cambian de
 * mes. "Hoy" en primario, el dia seleccionado con realce sutil. Reutiliza las
 * utilidades de `dates.js`; no mantiene estado propio.
 *
 * Con `semana` (la vista de semana) une con una banda los días que enseña la rejilla —de
 * lunes a viernes sin fines de semana—, para ver de un vistazo qué semana del mes se mira.
 * La banda es UNA pieza detrás de los días, como en Fyne (`MiniMes.Semana`).
 *
 * Con `events`, los días que tienen algo llevan hasta tres puntos del color de sus
 * calendarios, como el mes del teléfono (`puntosDelDia`).
 */
export function MiniMonth({
  locale,
  cursor,
  onPick,
  onShift,
  semana = false,
  finesDeSemana = true,
  events = [],
}: {
  locale: Locale;
  cursor: Date;
  onPick: (day: Date) => void;
  onShift: (delta: number) => void;
  semana?: boolean;
  finesDeSemana?: boolean;
  events?: GridEvent[];
}): JSX.Element {
  const t = useT(locale);
  const days = monthGrid(cursor);
  const puntos = useMemo(
    () => puntosPorDia(monthGrid(cursor), events, DEFAULT_ACCENT),
    [cursor, events],
  );
  // Sin fines de semana la banda es de lunes a viernes, empiece la semana donde empiece.
  const visibles = diasDeSemana(cursor, finesDeSemana);
  const desde = semana ? days.findIndex((d) => isSameDay(d, visibles[0]!)) : -1;
  const largo = visibles.length;
  const enFranja = (i: number): boolean => desde >= 0 && i >= desde && i < desde + largo;
  // El SSR calcula «hoy» con el reloj del servidor (UTC): si el día local del
  // navegador difiere (00:00–02:00 CEST), la hidratación de Preact no repara
  // clases/atributos y el resaltado quedaría pegado al día equivocado. El
  // cambio de `key` tras montar remonta la rejilla ya con la fecha local.
  const [hydrated, setHydrated] = useState(false);
  useEffect(() => setHydrated(true), []);
  const transicionMes = useTransicionMes(cursor, true, 'minimes');
  return (
    <div class="mb-4 overflow-x-clip px-1">
      <div class="mb-1.5 flex items-center justify-between">
        <span class="text-sidebar-fg pl-1.5 text-sm font-semibold">
          {titleFor('month', cursor, locale)}
        </span>
        <div class="flex items-center gap-0.5">
          {/* `SidebarAction` y no dos copias de sus clases: las copias se quedaron en
              `h-6`, que con 1 rem en 14 px eran 21, cuando la pieza subió a 24. */}
          <SidebarAction
            label={t('nav.prevMonth')}
            icon={<Icon name="chevronLeft" size={16} />}
            onClick={() => onShift(-1)}
          />
          <SidebarAction
            label={t('nav.nextMonth')}
            icon={<Icon name="chevronRight" size={16} />}
            onClick={() => onShift(1)}
          />
        </div>
      </div>
      <div class="grid grid-cols-7" aria-hidden="true">
        {enOrdenDeSemana(weekdayNarrowLabels(locale)).map((w, i) => (
          <span
            key={i}
            class="text-sidebar-fg-muted text-2xs grid h-6 place-items-center font-semibold uppercase"
          >
            {w}
          </span>
        ))}
      </div>
      {/* Las semanas van juntas también con el dedo: separarlas hasta los 44 deshacía el
          bloque del mes. */}
      <div
        class={cx('relative grid grid-cols-7', transicionMes.clase)}
        data-transicion-periodo={transicionMes.marca}
        onAnimationEnd={transicionMes.onAnimationEnd}
        key={hydrated ? 'local' : 'ssr'}
      >
        {/* La banda va fuera de la rejilla (absoluta) y antes que los días: los botones,
            `relative`, se pintan encima. Las columnas son `1fr`, así que cinco días son
            5/7 del ancho; y las filas, `h-7`. */}
        {desde >= 0 ? (
          <span
            aria-hidden="true"
            data-franja-semana=""
            class="bg-sidebar-hover rounded-control absolute h-7"
            style={{
              left: `${((desde % 7) / 7) * 100}%`,
              top: `${Math.floor(desde / 7) * 1.75}rem`,
              width: `${(largo / 7) * 100}%`,
            }}
          />
        ) : null}
        {days.map((day, i) => {
          const inMonth = day.getMonth() === cursor.getMonth();
          const today = isToday(day);
          const selected = isSameDay(day, cursor);
          return (
            <button
              key={day.toISOString()}
              type="button"
              aria-label={dayMonthYearLabel(locale, day)}
              aria-current={today ? 'date' : undefined}
              onClick={() => onPick(day)}
              class={cx(
                'rounded-control relative grid h-7 place-items-center text-xs tabular-nums transition-colors',
                'sytue-focus-ring-chrome focus-visible:outline-none',
                today
                  ? 'bg-primary font-semibold text-[var(--sytue-on-primary)]'
                  : enFranja(i)
                    ? // Dentro de la banda, otro fondo encima la doblaría.
                      cx('text-sidebar-fg', selected && 'font-medium')
                    : selected
                      ? 'bg-sidebar-hover text-sidebar-fg font-medium'
                      : inMonth
                        ? 'text-sidebar-fg hover:bg-sidebar-hover'
                        : 'text-sidebar-fg-muted hover:bg-sidebar-hover',
              )}
            >
              {day.getDate()}
              {puntos[i]!.length ? (
                <span aria-hidden="true" class="absolute bottom-0.5 flex gap-[2px]">
                  {puntos[i]!.map((color, j) => (
                    <span
                      key={j}
                      data-punto=""
                      class="h-[3px] w-[3px] rounded-full"
                      // Sobre el relleno de hoy, el color del calendario no se distingue.
                      style={{ backgroundColor: today ? 'var(--sytue-on-primary)' : color }}
                    />
                  ))}
                </span>
              ) : null}
            </button>
          );
        })}
      </div>
    </div>
  );
}

/**
 * Encuentra el evento con hora en curso o el siguiente de HOY entre los ya cargados,
 * descartando rechazados y todo-el-día. Sirve al resumen «A continuación» del lateral.
 */
export function siguienteEventoHoy(
  events: readonly GridEvent[],
  ahora: Date = new Date(),
): { event: GridEvent; start: Date; end: Date; enCurso: boolean; enMin: number } | null {
  const ahoraMs = ahora.getTime();
  let mejor: { event: GridEvent; start: Date; end: Date; enCurso: boolean; enMin: number } | null =
    null;
  for (const event of events) {
    if (event.rechazado || /^\d{8}$/.test(event.start)) continue;
    const tz = parseTzid(event.ical);
    const start = eventInstant(event.start, tz);
    if (!start || !isSameDay(start, ahora)) continue;
    const rawEnd = event.end ? eventInstant(event.end, tz) : null;
    const end =
      rawEnd && rawEnd.getTime() > start.getTime() ? rawEnd : new Date(start.getTime() + 3_600_000);
    if (end.getTime() <= ahoraMs) continue;
    const enCurso = start.getTime() <= ahoraMs;
    const enMin = Math.max(0, Math.round((start.getTime() - ahoraMs) / 60_000));
    if (!mejor || start.getTime() < mejor.start.getTime()) {
      mejor = { event, start, end, enCurso, enMin };
    }
  }
  return mejor;
}

/**
 * Tarjeta discreta en la barra lateral, bajo el MiniMonth, con el evento en curso
 * o siguiente de hoy y acceso directo a la videollamada si tiene enlace.
 */
function ProximoEventoHoy({
  t,
  locale,
  events,
  accentColor,
  onOpen,
}: {
  t: T;
  locale: Locale;
  events: readonly GridEvent[];
  accentColor: string;
  onOpen: (ev: GridEvent, anchor: DOMRect) => void;
}): JSX.Element | null {
  const [ahora, setAhora] = useState<Date | null>(null);
  useEffect(() => {
    setAhora(new Date());
    const id = setInterval(() => setAhora(new Date()), 60_000);
    return () => clearInterval(id);
  }, []);
  const proximo = useMemo(
    () => (ahora ? siguienteEventoHoy(events, ahora) : null),
    [events, ahora],
  );
  if (!proximo) return null;
  const { event, start, enCurso, enMin } = proximo;
  const evColor = event.color ?? accentColor;
  const etiquetaTiempo = enCurso
    ? t('sidebar.happeningNow')
    : enMin <= 90
      ? t('sidebar.inMinutes', { count: Math.max(1, enMin) })
      : timeLabel(locale, start);
  return (
    <div class="border-sidebar-fg-muted/20 bg-sidebar-hover/70 mb-4 rounded-lg border p-2.5">
      <div class="mb-1 flex items-center justify-between gap-2">
        <span class="sytue-overline text-sidebar-fg-muted">{t('sidebar.nextUp')}</span>
        <span
          class={cx(
            'text-2xs inline-flex items-center gap-1 rounded-sm px-1.5 py-px font-semibold tabular-nums',
            enCurso ? 'bg-danger text-white' : 'bg-sidebar-hover text-sidebar-fg',
          )}
        >
          {etiquetaTiempo}
        </span>
      </div>
      <button
        type="button"
        onClick={(e) => onOpen(event, e.currentTarget.getBoundingClientRect())}
        class="sytue-focus-ring-chrome flex w-full min-w-0 items-center gap-2 rounded-md py-1 text-left transition-opacity duration-150 hover:opacity-90 pointer-coarse:min-h-[max(44px,2.75rem)]"
      >
        <span
          class="h-6 w-[3px] shrink-0 rounded-full"
          style={{ backgroundColor: evColor }}
          aria-hidden="true"
        />
        <span class="min-w-0 flex-1">
          <span class="text-sidebar-fg block truncate text-xs font-semibold">
            {event.summary || t('event.untitled')}
          </span>
          <span class="text-sidebar-fg-muted block truncate text-[11px] tabular-nums">
            {timeLabel(locale, start)}
            {event.location ? ` · ${event.location}` : ''}
          </span>
        </span>
      </button>
      {event.conferenceUrl ? (
        <a
          href={event.conferenceUrl}
          target="_blank"
          rel="noreferrer"
          class="bg-primary sytue-focus-ring-chrome mt-1.5 inline-flex h-7 w-full items-center justify-center gap-1.5 rounded-md px-2 text-xs font-semibold text-[var(--sytue-on-primary)] transition-colors duration-150 hover:bg-[var(--sytue-primary-hover)] pointer-coarse:min-h-[max(44px,2.75rem)]"
        >
          <Icon name="video" size={13} aria-hidden="true" />
          {t('popover.join')}
        </a>
      ) : null}
    </div>
  );
}

/** Horas desde arriba del primer bloque de carga de cada columna de la semana: escalonados,
 * como una semana de verdad, y no siete pares en fila. Fyne usa los mismos
 * (`DesfaseCargaHoraria` en `calendario/cargavista.go`). */
const DESFASE_CARGA = [1, 3, 2, 4, 1, 3, 2];
/** Eventos por día de la agenda que carga, y el ancho de cada título. */
const FILAS_AGENDA_CARGA = [3, 2, 2, 1];
const ANCHOS_AGENDA_CARGA = ['45%', '60%', '35%', '50%'];
/** Alto de una hora de la rejilla horaria (`HOUR_PX` de TimeGrid). */
const HORA_PX = 48;

/**
 * GridSkeleton — carga de la rejilla replicando la geometría DE LA VISTA, sin salto de
 * layout: el mes, sus seis semanas; la semana y el día, el eje de horas y sus columnas
 * (cinco sin fines de semana); la agenda, el buscador y la lista por días. Hasta el
 * 2026-12-05 la agenda cargaba con una columna de la semana y la semana sin fines de
 * semana con siete columnas, y todo saltaba al llegar los eventos. Un solo role="status"
 * anuncia la carga; los bloques Skeleton son decorativos (aria-hidden).
 */
export function GridSkeleton({
  mode,
  locale,
  finesDeSemana = true,
}: {
  mode: ViewMode;
  locale: Locale;
  /** El ajuste de la semana: sin fines de semana, cinco columnas como la de verdad. */
  finesDeSemana?: boolean;
}): JSX.Element {
  const t = useT(locale);
  if (mode === 'agenda') {
    return (
      <div
        role="status"
        aria-busy="true"
        aria-label={t('loading.calendar')}
        data-esqueleto="agenda"
        class="bg-surface flex h-full flex-col overflow-hidden"
      >
        <div class="border-border border-b p-2">
          <Skeleton height="2.25rem" />
        </div>
        <div class="divide-border flex flex-col divide-y">
          {FILAS_AGENDA_CARGA.map((n, g) => (
            <div key={g} data-dia-carga="" class="flex gap-3 px-3 py-2.5">
              <div class="flex w-14 shrink-0 flex-col items-center gap-1 pt-0.5">
                <Skeleton width="1.75rem" height="0.625rem" />
                <Skeleton width="1.5rem" height="1.25rem" />
              </div>
              <div class="flex min-w-0 flex-1 flex-col gap-1">
                {Array.from({ length: n }, (_, i) => (
                  <div key={i} data-fila-carga="" class="flex items-center gap-2.5 px-2 py-2">
                    <Skeleton width="0.5rem" height="0.5rem" circle />
                    <Skeleton width="2.75rem" height="0.75rem" />
                    <Skeleton
                      width={ANCHOS_AGENDA_CARGA[(g + i) % ANCHOS_AGENDA_CARGA.length]!}
                      height="0.875rem"
                    />
                  </div>
                ))}
              </div>
            </div>
          ))}
        </div>
      </div>
    );
  }
  if (mode === 'month') {
    return (
      <div
        role="status"
        aria-busy="true"
        aria-label={t('loading.calendar')}
        // Por debajo de 640 el mes es el compacto: esta rejilla de 6×7 solo asomaría el
        // primer instante, antes de que `useEstrecha` resuelva (arranca en false por la
        // hidratación). Se oculta y la geometría no salta.
        class="bg-surface flex h-full flex-col max-sm:hidden"
      >
        <div class="border-border grid grid-cols-7 border-b">
          {Array.from({ length: 7 }, (_, i) => (
            <div key={i} class="px-2.5 py-2.5">
              <Skeleton width="2rem" height="0.75rem" />
            </div>
          ))}
        </div>
        <div class="grid flex-1 grid-cols-7 grid-rows-6">
          {Array.from({ length: 42 }, (_, i) => (
            <div key={i} class="border-border border-r border-b p-1.5">
              <Skeleton width="1.5rem" height="1.5rem" circle />
            </div>
          ))}
        </div>
      </div>
    );
  }
  const cols = mode === 'week' ? (finesDeSemana ? 7 : 5) : mode === 'days' ? diasDeVista() : 1;
  const columnas = { gridTemplateColumns: `repeat(${cols}, minmax(0, 1fr))` };
  return (
    <div
      role="status"
      aria-busy="true"
      aria-label={t('loading.calendar')}
      data-esqueleto="horario"
      // La semana y el día del teléfono son el mes compacto: como el esqueleto del mes, este
      // solo asomaría el primer instante. Los varios días sí son esta rejilla.
      class={cx(
        'bg-surface flex h-full flex-col overflow-hidden',
        mode !== 'days' && 'max-sm:hidden',
      )}
    >
      {/* La cabecera de días, detrás del hueco del eje de horas (`w-14`) como en TimeGrid. */}
      <div class="border-border flex border-b">
        <div class="w-14 shrink-0" />
        <div class="grid flex-1" style={columnas}>
          {Array.from({ length: cols }, (_, i) => (
            <div
              key={i}
              data-columna-carga=""
              class="border-border border-l px-3 py-2.5 first:border-l-0"
            >
              <Skeleton width="3rem" height="0.875rem" />
            </div>
          ))}
        </div>
      </div>
      <div class="flex min-h-0 flex-1">
        <div class="relative w-14 shrink-0">
          {Array.from({ length: 12 }, (_, h) => (
            <div
              key={h}
              class="absolute right-1.5"
              style={{ top: `calc(${(h + 1) * HORA_PX}px - 0.3125rem)` }}
            >
              <Skeleton width="2rem" height="0.625rem" />
            </div>
          ))}
        </div>
        <div class="grid flex-1" style={columnas}>
          {Array.from({ length: cols }, (_, i) => (
            <div
              key={i}
              class="border-border flex flex-col gap-1.5 border-l px-2 first:border-l-0"
              style={{ paddingTop: `${DESFASE_CARGA[i % DESFASE_CARGA.length]! * HORA_PX + 8}px` }}
            >
              <Skeleton height="1.75rem" />
              <Skeleton height="1.75rem" width="80%" />
            </div>
          ))}
        </div>
      </div>
    </div>
  );
}
