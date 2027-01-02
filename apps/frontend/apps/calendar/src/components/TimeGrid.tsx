/**
 * TimeGrid — rejilla horaria REAL de las vistas semana/día (sustituye a la lista
 * anterior). Eje de horas 0–24 a la izquierda; cada evento se POSICIONA por su
 * hora y se DIMENSIONA por su duración; los que se solapan se reparten en
 * columnas lado a lado (timeLayout). Franja aparte para «todo el día», línea de
 * «hora actual» y arrastre para CREAR (pintar el rango), MOVER (incl. cambio de
 * día en semana) y REDIMENSIONAR (borde inferior). Imantado a 15 min. Los
 * eventos de una serie recurrente no se arrastran (mover una instancia suelta es
 * otra ola): se editan con clic/Intro como hasta ahora. Solo Tailwind/tokens
 * @sytue/ui — hairlines 1px, sin degradados ni sombras pesadas (anti AI-slop).
 *
 * EN EL TELÉFONO (`telefono`) es la vista Día y va bajo la hoja de MesCompacto, que ya
 * dice qué día es: sin cabecera de días ni conmutador de imantado, que con el dedo no hay
 * qué imantar. El dedo desplaza en vertical, pasa de día en horizontal, abre un evento y,
 * en un hueco, crea en esa media hora; el ratón sigue arrastrando como en escritorio. Lo
 * que ocupa el día entero sube a la franja de arriba. Su pareja en Fyne es
 * `apps/fyne/calendario/vistadiacompacta.go`.
 */
import type { CSSProperties, JSX, TargetedPointerEvent } from 'preact';
import type { Locale } from '@sytue/i18n';
import { useEffect, useLayoutEffect, useMemo, useRef, useState } from 'preact/hooks';
import { Icon, cx, decidirDeslizamiento, usePointerDrag, useToast } from '@sytue/ui';
import type { GridEvent } from './CalendarGrid.js';
import {
  dayMonthLabel,
  eventInstant,
  hourLabel,
  isSameDay,
  isToday,
  parseTzid,
  semanaDe,
  timeLabel,
  zoneHourLabel,
} from './dates.js';
import { DiaDeSemana } from './DiaDeSemana.js';
import { parseTransp, tieneRepeticion } from '../lib/ical.js';
import {
  cubreElDia,
  dayMinutes,
  encuadreDia,
  layoutTimed,
  minutoTocado,
  snapMin,
  DAY_MINUTES,
  MIN_EVENT_MIN,
  SNAP_MIN,
} from './timeLayout.js';
import {
  barSpan,
  assignRows,
  sliceWeeks,
  rowCount,
  type Bar,
  type Segment,
} from './multiDayLayout.js';
import { useT } from '../i18n/index.js';
import { pinturaBarra } from '../lib/apagados.js';
import { useTransicionPeriodo } from './transicionMes.js';

/** Alto de una hora en px: fija la escala minuto→píxel de toda la rejilla. */
const HOUR_PX = 48;
const PX_PER_MIN = HOUR_PX / 60;
/** Lo que el encuadre de al abrir sube sobre la raya de la primera hora, para que su
 *  etiqueta —centrada en la raya y, si va en dos líneas, de 22 de alto— no salga cortada
 *  por la mitad bajo la cabecera. Fyne, igual (`AireEncuadre`). */
const AIRE_ENCUADRE = 12;
/** Alto a partir del cual un bloque enseña su lugar: una hora, donde caben las tres líneas. */
const ALTO_CON_LUGAR = HOUR_PX;
/** Alto a partir del cual, en el teléfono, el título puede ocupar dos líneas sin echar
 *  fuera la hora y el lugar. Fyne, igual (`AltoDosLineas`). */
const ALTO_DOS_LINEAS = 64;
/** Lo que pide el título arriba sin que el borde de abajo le pise la letra: borde, `py-0.5`,
 *  una línea de `text-xs leading-tight` (15) y otra vez `py-0.5` y borde. Uno de 20 minutos
 *  ocupa 16 px: por debajo, el título va centrado. Fyne, igual (`yTituloBloque`). */
const ALTO_TITULO_HOLGADO = 21;
const TOTAL_PX = DAY_MINUTES * PX_PER_MIN;
/** Más cerca que esto de la hora actual, el rótulo de la hora en punto se quita: la
 *  pastilla lo pisaría a medias. Fyne, igual (`colocarHoraActual`). */
const MIN_ENTRE_ROTULOS = 13;

// Geometría de las barras de la franja «todo el día».
// 24 de alto, como las barras del mes y las fichas con hora (WCAG 2.5.8).
const STRIP_BAR_H = 26; // alto de una fila de barras, con separación
const STRIP_BAR_INNER_H = 24; // alto pintado de la barra
const STRIP_PAD = 4; // relleno vertical de la franja

type PE = TargetedPointerEvent<HTMLDivElement>;

/** Lo que la rejilla necesita saber cuando es el día del teléfono. */
export interface DiaTelefono {
  /** Un deslizamiento: 1 al día siguiente, −1 al anterior. */
  onMoverDia: (delta: -1 | 1) => void;
  /** Los eventos en pantalla aún no son los de este día: no se encuadra con ellos. */
  cargando: boolean;
}

interface Props {
  /** Idioma ya negociado en el servidor: fechas y horas salen en su convención. */
  locale: Locale;
  /** Vista horaria activa: decide si la transición compara por semana o por día. */
  mode?: 'week' | 'days' | 'day' | undefined;
  /** Días de la vista: 7 o 5 (semana), de 2 a 6 (varios días) o 1 (día). */
  days: Date[];
  events: GridEvent[];
  /** Color de reserva si un evento no trae el de su calendario. */
  accentColor: string;
  /** Abre la vista rápida del evento anclada a su rectángulo (viewport). */
  onSelectEvent: (event: GridEvent, anchor: DOMRect) => void;
  /** Crear con el rango pintado (o 1 h por clic simple). `anchor`: dónde quedó pintado. */
  onCreateRange: (start: Date, end: Date, anchor: DOMRect) => void;
  /** Persistir un mover/redimensionar; el llamador recarga al terminar. */
  onMoveResize: (event: GridEvent, start: Date, end: Date) => Promise<void>;
  /**
   * Jornada laboral [inicio, fin) en horas: la rejilla se abre en su comienzo y las
   * horas de fuera se atenúan. Por defecto, de 9 a 18.
   */
  jornada?: readonly [number, number] | undefined;
  /** Minutos del evento que nace de un clic sin arrastre. Por defecto, una hora. */
  duracion?: number | undefined;
  /** Número de semana ISO en la esquina de la cabecera (vista semana). */
  numeroSemana?: boolean | undefined;
  /**
   * Abre ese día en la vista de día. Con él (y más de un día), la cabecera de cada
   * columna es un botón, como el número del día en el mes (`NumeroDia`).
   */
  onOpenDay?: ((day: Date) => void) | undefined;
  /** Zona IANA de un segundo eje de horas, a la izquierda del propio. Vacía: ninguno. */
  zonaExtra?: string | undefined;
  /** El hueco con la creación rápida abierta: sigue pintado mientras se escribe. */
  borrador?: { start: Date; end: Date } | null | undefined;
  /** El día del teléfono, bajo la hoja de MesCompacto. `days` es entonces uno solo. */
  telefono?: DiaTelefono | undefined;
}

interface TimedBlock {
  event: GridEvent;
  recurring: boolean;
  startMin: number;
  endMin: number;
  col: number;
  cols: number;
}

interface DayLayout {
  day: Date;
  timed: TimedBlock[];
}

type Drag =
  | { kind: 'create'; dayIdx: number; anchorMin: number; curMin: number }
  | {
      kind: 'move';
      event: GridEvent;
      dayIdx: number;
      startMin: number;
      durMin: number;
      grabOffMin: number;
      col: number;
      cols: number;
      moved: boolean;
      /** Rectángulo del bloque al agarrar; ancla la vista rápida si fue un clic. */
      rect: DOMRect;
    }
  | {
      kind: 'resize';
      event: GridEvent;
      dayIdx: number;
      startMin: number;
      endMin: number;
      col: number;
      cols: number;
    };

interface Pending {
  event: GridEvent;
  dayIdx: number;
  startMin: number;
  endMin: number;
  col: number;
  cols: number;
}

/** Date en el minuto `min` (desde 00:00) del día `day`. min puede pasar de 1440. */
function dateAtMinute(day: Date, min: number): Date {
  const d = new Date(day);
  d.setHours(0, 0, 0, 0);
  d.setMinutes(min);
  return d;
}

function currentMinutes(): number {
  const n = new Date();
  return n.getHours() * 60 + n.getMinutes();
}

export function TimeGrid({
  locale,
  mode,
  days,
  events,
  accentColor,
  onSelectEvent,
  onCreateRange,
  onMoveResize,
  jornada = [9, 18],
  duracion = 60,
  numeroSemana = false,
  onOpenDay,
  zonaExtra = '',
  borrador = null,
  telefono,
}: Props): JSX.Element {
  const t = useT(locale);
  const toast = useToast();
  const enTelefono = telefono !== undefined;
  const scrollRef = useRef<HTMLDivElement | null>(null);
  const franjaRef = useRef<HTMLDivElement | null>(null);
  const regionRef = useRef<HTMLDivElement | null>(null);
  const [drag, setDrag] = useState<Drag | null>(null);
  const [pending, setPending] = useState<Pending | null>(null);
  const [nowMin, setNowMin] = useState(currentMinutes);
  const [mounted, setMounted] = useState(false);
  // Paso de imantado del arrastre (crear/mover/redimensionar): conmutable 15↔30.
  const [snap, setSnap] = useState<number>(SNAP_MIN);

  const vistaHoraria = mode ?? (days.length === 1 ? 'day' : days.length >= 5 ? 'week' : 'days');
  const transicionPeriodo = useTransicionPeriodo(
    days[0]!,
    vistaHoraria === 'week' ? 'semana' : 'dia',
    enTelefono ? `${vistaHoraria}-movil` : vistaHoraria,
    true,
    'mes',
  );

  const daysKey = days.map((d) => d.getTime()).join(',');

  // Layout por día: separa «todo el día» (franja) de los cronometrados (rejilla)
  // y reparte estos en columnas de solape. No depende del arrastre → no recalcula
  // en cada pointermove.
  const layout = useMemo<DayLayout[]>(() => {
    // Resuelve cada evento a la ZONA DE VISUALIZACIÓN (instante real según su
    // TZID) UNA vez; timeLayout recibe ya esos instantes y reparte por columnas.
    const resolved = events.map((ev) => {
      const tz = parseTzid(ev.ical);
      return {
        ev,
        start: eventInstant(ev.start, tz),
        end: ev.end ? eventInstant(ev.end, tz) : null,
        allDay: /^\d{8}$/.test(ev.start),
        recurring: tieneRepeticion(ev.ical),
      };
    });
    return days.map((day) => {
      const timedInput: Array<{
        startMin: number;
        endMin: number;
        event: GridEvent;
        recurring: boolean;
      }> = [];
      for (const r of resolved) {
        if (!r.start) continue;
        if (r.allDay) continue; // todo el día → barra en la franja, no en la rejilla
        const iv = dayMinutes(r.start, r.end, day);
        if (!iv) continue;
        // En el teléfono, lo que ocupa el día entero va a la franja: aquí sería una
        // columna de 24 horas que estrecha a todas las demás.
        if (enTelefono && cubreElDia(iv)) continue;
        timedInput.push({ ...iv, event: r.ev, recurring: r.recurring });
      }
      return { day, timed: layoutTimed(timedInput) };
    });
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [events, daysKey, enTelefono]);

  // Barras de la franja «todo el día»: los eventos de todo el día como barras
  // continuas que abarcan sus días del rango (apiladas sin solape). Memoizado.
  const allDayBars = useMemo<Segment<GridEvent>[]>(() => {
    const bars: Bar<GridEvent>[] = [];
    for (const ev of events) {
      const allDay = /^\d{8}$/.test(ev.start);
      if (!allDay && !enTelefono) continue;
      const tz = parseTzid(ev.ical);
      const start = eventInstant(ev.start, tz);
      if (!start) continue;
      const end = ev.end ? eventInstant(ev.end, tz) : null;
      if (!allDay) {
        const iv = dayMinutes(start, end, days[0]!);
        if (!iv || !cubreElDia(iv)) continue;
      }
      const sp = barSpan(days, start, end);
      if (!sp) continue;
      bars.push({ item: ev, start: sp.start, end: sp.end });
    }
    return sliceWeeks(assignRows(bars), 1, days.length)[0] ?? [];
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [events, daysKey, enTelefono]);

  const stripRows = rowCount(allDayBars);
  const hasAllDay = allDayBars.length > 0;

  // La hora actual avanza mientras la vista está abierta. `mounted` evita el
  // desajuste de hidratación (reloj del servidor ≠ del navegador).
  useEffect(() => {
    setMounted(true);
    const id = setInterval(() => setNowMin(currentMinutes()), 60_000);
    return () => clearInterval(id);
  }, []);

  // Un mover/redimensionar en vuelo se descarta cuando llegan datos frescos del
  // padre (la recarga trae la posición ya guardada).
  useEffect(() => {
    setPending(null);
  }, [events]);

  // Al abrir, encuadra la franja laboral: hoy → hora actual; si no, una hora antes
  // del comienzo de la jornada (por defecto, las 08:00).
  useLayoutEffect(() => {
    const el = scrollRef.current;
    if (!el || enTelefono) return;
    const focusMin = days.some(isToday) ? currentMinutes() : (jornada[0] - 1) * 60;
    el.scrollTop = Math.max(0, (focusMin - 60) * PX_PER_MIN - AIRE_ENCUADRE);
    // Solo al montar; navegar de semana conserva el desplazamiento.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  // En el teléfono se encuadra CADA día, una vez y con sus eventos ya delante: si lo que
  // importa se ve, no se mueve nada (`encuadreDia`). Mientras llegan los datos, la primera
  // vez se pone en su sitio por defecto y así no arranca a medianoche.
  const encuadradoRef = useRef<string | null>(null);
  const abiertoRef = useRef(false);
  const cargandoDia = telefono?.cargando ?? false;
  useLayoutEffect(() => {
    const el = scrollRef.current;
    if (!el || !enTelefono || encuadradoRef.current === daysKey) return;
    if (cargandoDia && abiertoRef.current) return;
    const alto = el.clientHeight - (franjaRef.current?.offsetHeight ?? 0);
    const visible =
      encuadradoRef.current === null
        ? null
        : { startMin: el.scrollTop / PX_PER_MIN, endMin: (el.scrollTop + alto) / PX_PER_MIN };
    const arriba = encuadreDia(
      cargandoDia ? [] : layout[0]!.timed,
      isToday(days[0]!) ? currentMinutes() : null,
      visible,
      Math.max(0, (jornada[0] - 1) * 60),
    );
    if (arriba !== null) el.scrollTop = Math.max(0, arriba * PX_PER_MIN - AIRE_ENCUADRE);
    abiertoRef.current = true;
    if (!cargandoDia) encuadradoRef.current = daysKey;
    // `days` va en `daysKey`; la jornada solo decide el sitio de un día sin eventos.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [enTelefono, daysKey, layout, cargandoDia]);

  // --- El dedo en el teléfono ---------------------------------------------------
  // `touch-pan-y`: lo vertical lo desplaza el navegador (y manda `pointercancel`); lo
  // horizontal llega aquí y pasa de día. Ni crea arrastrando ni mueve eventos: eso es del
  // ratón. Un toque sin deslizar acaba en su `click`, que abre el evento o crea en el hueco.
  const dedoRef = useRef(false);
  const gestoRef = useRef<{ x: number; y: number; t: number } | null>(null);
  const anularClicRef = useRef(false);
  function onDedoAbajo(e: PointerEvent): void {
    dedoRef.current = enTelefono && e.pointerType !== 'mouse';
    anularClicRef.current = false;
    gestoRef.current = dedoRef.current ? { x: e.clientX, y: e.clientY, t: e.timeStamp } : null;
  }
  function onDedoArriba(e: PointerEvent): void {
    const g = gestoRef.current;
    gestoRef.current = null;
    if (!g) return;
    const ancho = regionRef.current?.getBoundingClientRect().width ?? 0;
    const paso = decidirDeslizamiento(e.clientX - g.x, e.clientY - g.y, ancho, e.timeStamp - g.t);
    if (paso === 0) return;
    anularClicRef.current = true;
    telefono?.onMoverDia(paso);
  }
  function onClicCaptura(e: MouseEvent): void {
    if (!anularClicRef.current) return;
    anularClicRef.current = false;
    e.preventDefault();
    e.stopPropagation();
  }
  function onClicHueco(e: MouseEvent, dayIdx: number): void {
    if (dedoRef.current) crearDesde(dayIdx, minutoTocado(locate(e).min));
  }

  /** Coordenadas del puntero → (columna de día, minuto crudo del día). */
  function locate(e: Pick<MouseEvent, 'clientX' | 'clientY'>): { dayIdx: number; min: number } {
    const el = regionRef.current;
    if (!el) return { dayIdx: 0, min: 0 };
    const r = el.getBoundingClientRect();
    const colW = r.width / days.length;
    const dayIdx = Math.max(0, Math.min(days.length - 1, Math.floor((e.clientX - r.left) / colW)));
    const min = (e.clientY - r.top) / PX_PER_MIN;
    return { dayIdx, min };
  }

  // --- Inicio de gestos --------------------------------------------------------

  function startCreate(e: PE, dayIdx: number): void {
    if (dedoRef.current) return;
    if (!arrastre.iniciarArrastre(e, null)) return;
    const anchor = snapMin(locate(e).min, snap);
    setDrag({ kind: 'create', dayIdx, anchorMin: anchor, curMin: anchor });
  }

  function startMove(e: PE, block: TimedBlock, dayIdx: number): void {
    // Botón no primario: sin arrastre. Recurrentes SÍ se arrastran; al soltar, el
    // padre pregunta el alcance (este / este y siguientes / todos). Los eventos de
    // un calendario de SOLO LECTURA (suscripción ICS) no se mueven.
    if (block.event.readOnly || dedoRef.current) return;
    if (!arrastre.iniciarArrastre(e, null)) return;
    const rect = e.currentTarget.getBoundingClientRect();
    setDrag({
      kind: 'move',
      event: block.event,
      dayIdx,
      startMin: block.startMin,
      durMin: block.endMin - block.startMin,
      grabOffMin: locate(e).min - block.startMin,
      col: block.col,
      cols: block.cols,
      moved: false,
      rect,
    });
  }

  function startResize(e: PE, block: TimedBlock, dayIdx: number): void {
    if (block.event.readOnly || dedoRef.current) return; // suscripción ICS: no redimensionable
    if (!arrastre.iniciarArrastre(e, null)) return;
    setDrag({
      kind: 'resize',
      event: block.event,
      dayIdx,
      startMin: block.startMin,
      endMin: block.endMin,
      col: block.col,
      cols: block.cols,
    });
  }

  // --- Seguimiento y cierre ----------------------------------------------------

  function onRegionMove(e: PointerEvent): void {
    if (!drag) return;
    const { dayIdx, min } = locate(e);
    setDrag((d) => {
      if (!d) return d;
      if (d.kind === 'create') return { ...d, curMin: snapMin(min, snap) };
      if (d.kind === 'move') {
        const startMin = Math.max(
          0,
          Math.min(DAY_MINUTES - MIN_EVENT_MIN, snapMin(min - d.grabOffMin, snap)),
        );
        return { ...d, dayIdx, startMin, moved: true };
      }
      return {
        ...d,
        endMin: Math.min(DAY_MINUTES, Math.max(d.startMin + MIN_EVENT_MIN, snapMin(min, snap))),
      };
    });
  }

  async function commit(
    event: GridEvent,
    dayIdx: number,
    startMin: number,
    endMin: number,
    col: number,
    cols: number,
  ): Promise<void> {
    const day = days[dayIdx]!;
    // Mantén el bloque en el sitio soltado hasta que la recarga traiga el dato
    // guardado (evita el parpadeo de vuelta a la posición anterior).
    setPending({ event, dayIdx, startMin, endMin, col, cols });
    try {
      await onMoveResize(event, dateAtMinute(day, startMin), dateAtMinute(day, endMin));
    } catch {
      setPending(null);
      toast.notify({ tone: 'danger', title: t('cal.error.updateEvent') });
    }
  }

  /** Crea en ese hueco; sin `hasta`, con la duración de los ajustes. */
  function crearDesde(
    dayIdx: number,
    lo: number,
    hasta: number = Math.min(DAY_MINUTES, lo + duracion),
  ): void {
    const day = days[dayIdx]!;
    const r = regionRef.current!.getBoundingClientRect();
    const ancho = r.width / days.length;
    onCreateRange(
      dateAtMinute(day, lo),
      dateAtMinute(day, hasta),
      new DOMRect(
        r.left + dayIdx * ancho,
        r.top + lo * PX_PER_MIN,
        ancho,
        (hasta - lo) * PX_PER_MIN,
      ),
    );
  }

  function onRegionUp(): void {
    const d = drag;
    if (!d) return;
    setDrag(null);
    if (d.kind === 'create') {
      const lo = Math.min(d.anchorMin, d.curMin);
      const hi = Math.max(d.anchorMin, d.curMin);
      // Clic sin arrastre → evento de la duración de los ajustes; arrastre → el rango pintado.
      crearDesde(d.dayIdx, lo, hi - lo < snap ? undefined : hi);
      return;
    }
    if (d.kind === 'move') {
      if (!d.moved) {
        onSelectEvent(d.event, d.rect); // clic sin mover = vista rápida
        return;
      }
      void commit(d.event, d.dayIdx, d.startMin, d.startMin + d.durMin, d.col, d.cols);
      return;
    }
    void commit(d.event, d.dayIdx, d.startMin, d.endMin, d.col, d.cols);
  }

  // href del evento que se está arrastrando/guardando: su bloque «normal» se
  // omite y se pinta el de arrastre en su lugar.
  const activeHref = drag && 'event' in drag ? drag.event.href : (pending?.event.href ?? null);
  const arrastre = usePointerDrag<null>({
    scrollContainer: () => scrollRef.current,
    onMove: (_, e) => onRegionMove(e),
    onEnd: onRegionUp,
    onCancel: () => setDrag(null),
  });

  // La hora de la otra zona se calcula con el día que se mira (hoy, si está): dos países no
  // cambian de hora el mismo domingo, y la diferencia de esa semana no es la de siempre.
  const diaDeZona = days.find(isToday) ?? days[0]!;
  const pisaAhora = (h: number): boolean =>
    mounted &&
    days.some(isToday) &&
    Math.abs(h * HOUR_PX - nowMin * PX_PER_MIN) < MIN_ENTRE_ROTULOS;
  const rotuloZona = zonaExtra ? (
    <div
      data-zona-extra=""
      title={zonaExtra}
      class="bg-surface sytue-meta-dense relative z-[1] flex w-14 shrink-0 items-end justify-end px-1.5 py-1 text-right leading-tight break-words"
    >
      <span class="line-clamp-2 max-w-full">{zonaExtra.split('/').at(-1)!.replace(/_/g, ' ')}</span>
    </div>
  ) : null;

  return (
    <div class="bg-surface flex h-full flex-col overflow-x-clip">
      {/* `sytue-reserva-flotante`: las últimas horas se bajan por encima del «+» flotante. */}
      <div ref={scrollRef} class="sytue-reserva-flotante min-h-0 flex-1 overflow-y-auto">
        {/* Cabecera de días + franja de todo-el-día: fijas arriba al desplazar. Cristal,
            como la barra superior: en el traslúcido `bg-surface` es un velo, y las horas
            que pasan por debajo («07:00») se leían a través, encima de «15 min». */}
        <div ref={franjaRef} class="sytue-glass-surface bg-surface sticky top-0 z-30">
          <div class={cx('border-border border-b', enTelefono ? 'hidden' : 'flex')}>
            {enTelefono ? null : rotuloZona}
            <div class="bg-surface relative z-[1] flex w-14 shrink-0 flex-col items-center justify-center">
              <button
                type="button"
                onClick={() => setSnap((s) => (s === SNAP_MIN ? 30 : SNAP_MIN))}
                aria-label={t('grid.snapAria', { count: snap })}
                title={t('grid.snapTitle', { count: snap })}
                class={cx(
                  'sytue-meta-dense hover:text-text hover:bg-bg-subtle inline-flex items-center justify-center rounded px-1.5 py-0.5 font-medium tabular-nums transition-colors pointer-coarse:min-h-[max(44px,2.75rem)] pointer-coarse:min-w-[max(44px,2.75rem)]',
                  'sytue-focus-ring',
                )}
              >
                {t('grid.snapValue', { count: snap })}
              </button>
              {numeroSemana && days[0] ? (
                <span data-numero-semana="" class="sytue-meta-dense tabular-nums">
                  <span aria-hidden="true">{semanaDe(days)}</span>
                  <span class="sr-only">{t('grid.weekNumber', { week: semanaDe(days) })}</span>
                </span>
              ) : null}
            </div>
            <div
              class={cx('grid flex-1', transicionPeriodo.clase)}
              style={{ gridTemplateColumns: `repeat(${days.length}, minmax(0, 1fr))` }}
            >
              {days.map((day) => {
                const hoy = isToday(day);
                const finDeSemana = day.getDay() === 0 || day.getDay() === 6;
                return (
                  // LA CABECERA SIGUE AL ANCHO DE SU COLUMNA (consulta de contenedor), no al
                  // de la ventana: una semana mide 38 px por día en un móvil, 63 en una
                  // tableta con el menú puesto y 137 en un portátil; un día suelto, todo el
                  // ancho. Con sitio (≥110 px), «LUN 5» en una línea. Con menos, apilada: el
                  // día encima del número —en una línea, el número del último día se salía
                  // de la rejilla y toda la semana desplazaba de lado—. Y si ni apilada cabe
                  // la abreviatura, la inicial (ver `DiaDeSemana`).
                  <div
                    key={day.getTime()}
                    class={cx(
                      'border-border @container min-w-0 border-l first:border-l-0',
                      hoy ? 'bg-selected/70' : finDeSemana && 'sytue-cal-weekend-col',
                    )}
                  >
                    {/* En la semana, pulsar la cabecera abre ESE día, como el número del
                      día en el mes. El día suelto no se abre a sí mismo. */}
                    {(() => {
                      const clase =
                        'flex items-center gap-1.5 px-3 py-2 @max-[110px]:flex-col @max-[110px]:items-center @max-[110px]:gap-0.5 @max-[110px]:px-0.5';
                      const dentro = (
                        <>
                          <span
                            class={cx(
                              'sytue-overline max-w-full truncate',
                              hoy ? 'text-primary-text' : 'text-text-subtle',
                            )}
                          >
                            <DiaDeSemana locale={locale} dia={(day.getDay() + 6) % 7} />
                          </span>
                          <span
                            class={cx(
                              'inline-flex h-6 w-6 shrink-0 items-center justify-center rounded-full text-sm font-semibold tabular-nums',
                              hoy
                                ? 'bg-primary text-[var(--sytue-on-primary)] shadow-[var(--shadow-xs)]'
                                : 'text-text',
                            )}
                          >
                            {day.getDate()}
                          </span>
                        </>
                      );
                      return onOpenDay && days.length > 1 ? (
                        <button
                          type="button"
                          data-abre-dia=""
                          aria-label={t('grid.openDay', { date: dayMonthLabel(locale, day) })}
                          onClick={() => onOpenDay(day)}
                          class={cx(
                            clase,
                            'sytue-focus-ring hover:bg-surface-sunken w-full text-left transition-colors duration-150 pointer-coarse:min-h-[max(44px,2.75rem)]',
                          )}
                        >
                          {dentro}
                        </button>
                      ) : (
                        <div class={clase}>{dentro}</div>
                      );
                    })()}
                  </div>
                );
              })}
            </div>
          </div>
          {/* En el teléfono, sin fila de días, la ciudad de la otra zona va aquí: sin ella
              serían dos ejes de horas sin nombre. */}
          {hasAllDay || (enTelefono && zonaExtra) ? (
            <div class="border-border flex border-b">
              {enTelefono ? (
                rotuloZona
              ) : zonaExtra ? (
                <div class="bg-surface relative z-[1] w-14 shrink-0" />
              ) : null}
              <div class="bg-surface sytue-meta-dense relative z-[1] flex w-14 shrink-0 items-start justify-end px-1.5 py-1.5 text-right leading-tight">
                {hasAllDay ? t('event.allDay') : null}
              </div>
              {/* Barras continuas: cada evento de todo el día abarca sus días del
                  rango en una fila propia (apilado sin solape). */}
              <div
                class={cx('relative flex-1', transicionPeriodo.clase)}
                style={{ height: `${stripRows * STRIP_BAR_H + 2 * STRIP_PAD}px` }}
              >
                {allDayBars.map((seg) => (
                  <AllDayBar
                    key={seg.item.href}
                    locale={locale}
                    seg={seg}
                    cols={days.length}
                    color={accentColor}
                    onSelect={onSelectEvent}
                  />
                ))}
              </div>
            </div>
          ) : null}
        </div>

        {/* Cuerpo horario: eje de horas + región de columnas de día. */}
        <div class="flex" style={{ height: `${TOTAL_PX}px` }}>
          {zonaExtra ? (
            <div data-eje-extra="" class="bg-surface relative z-[1] w-14 shrink-0">
              {Array.from({ length: 24 }, (_, h) =>
                h === 0 ? null : (
                  <span
                    key={h}
                    class="sytue-meta-dense absolute right-1.5 max-w-11 -translate-y-1/2 text-right leading-none tabular-nums"
                    style={{ top: `${h * HOUR_PX}px` }}
                  >
                    {zoneHourLabel(locale, dateAtMinute(diaDeZona, h * 60), zonaExtra)}
                  </span>
                ),
              )}
            </div>
          ) : null}
          <div class="bg-surface relative z-[1] w-14 shrink-0">
            {Array.from({ length: 24 }, (_, h) =>
              h === 0 || pisaAhora(h) ? null : (
                <span
                  key={h}
                  class="sytue-meta-dense absolute right-1.5 max-w-11 -translate-y-1/2 text-right leading-none tabular-nums"
                  style={{ top: `${h * HOUR_PX}px` }}
                >
                  {hourLabel(locale, h)}
                </span>
              ),
            )}
            {/* Etiqueta viva de la hora actual en el margen de horas, alineada con la línea roja. */}
            {mounted && days.some(isToday) ? (
              <span
                aria-hidden="true"
                class="bg-danger absolute right-1 z-20 max-w-[calc(100%-4px)] -translate-y-1/2 truncate rounded-sm px-1.5 py-px text-[10px] leading-tight font-semibold text-white tabular-nums shadow-[var(--shadow-xs)]"
                style={{ top: `${nowMin * PX_PER_MIN}px` }}
              >
                {/* Con 12 h, «03:07 p. m.» no cabe: van las cifras, y la mitad del día la dice el eje. */}
                {
                  timeLabel(locale, dateAtMinute(days.find(isToday)!, nowMin)).match(
                    /\d+\D\d+/,
                  )?.[0]
                }
              </span>
            ) : null}
          </div>
          <div
            ref={regionRef}
            class={cx('relative grid flex-1', enTelefono && 'touch-pan-y', transicionPeriodo.clase)}
            data-transicion-periodo={transicionPeriodo.marca}
            onAnimationEnd={transicionPeriodo.onAnimationEnd}
            style={{ gridTemplateColumns: `repeat(${days.length}, minmax(0, 1fr))` }}
            onPointerDownCapture={onDedoAbajo}
            onPointerUpCapture={onDedoArriba}
            onPointerCancelCapture={() => (gestoRef.current = null)}
            onClickCapture={onClicCaptura}
            onPointerMove={arrastre.onPointerMove}
            onPointerUp={arrastre.onPointerUp}
            // En táctil, deslizar para DESPLAZAR la rejilla empieza siempre por un
            // pointerdown en una columna, o sea por un arrastre de «crear»; cuando
            // el navegador se queda el gesto para el scroll manda `pointercancel`.
            // Sin recogerlo, el arrastre quedaba vivo: el rectángulo azul se quedaba
            // pintado y el SIGUIENTE toque —el que iba a abrir un evento— caía en
            // este `pointerup` y abría «Nuevo evento» con un rango inventado.
            onPointerCancel={arrastre.onPointerCancel}
            onLostPointerCapture={arrastre.onLostPointerCapture}
          >
            {layout.map(({ day, timed }, di) => {
              const hoyCol = isToday(day);
              const finDeSemanaCol = day.getDay() === 0 || day.getDay() === 6;
              return (
                // El clic es el toque en un hueco; con el teclado se crea con la «c» o el «+».
                // oxlint-disable-next-line jsx-a11y/no-static-element-interactions, jsx-a11y/click-events-have-key-events
                <div
                  key={day.getTime()}
                  class={cx(
                    'border-border relative border-l first:border-l-0',
                    hoyCol ? 'sytue-cal-today-col' : finDeSemanaCol && 'sytue-cal-weekend-col',
                  )}
                  style={{
                    // Hairline sólido por hora + guía tenue de media hora sin DOM extra.
                    backgroundImage: `repeating-linear-gradient(to bottom, var(--sytue-border) 0, var(--sytue-border) 1px, transparent 1px, transparent ${HOUR_PX / 2}px, color-mix(in srgb, var(--sytue-border) 42%, transparent) ${HOUR_PX / 2}px, color-mix(in srgb, var(--sytue-border) 42%, transparent) ${HOUR_PX / 2 + 1}px, transparent ${HOUR_PX / 2 + 1}px, transparent ${HOUR_PX}px)`,
                  }}
                  onPointerDown={(e) => startCreate(e, di)}
                  onClick={(e) => onClicHueco(e, di)}
                >
                  {/* Fuera de la jornada, la columna se atenúa: no se puede pulsar
                    distinto, solo se lee qué horas son de trabajo. */}
                  {jornada[0] > 0 ? (
                    <div
                      aria-hidden="true"
                      data-fuera-de-jornada=""
                      class="bg-bg-subtle/50 pointer-events-none absolute inset-x-0 top-0"
                      style={{ height: `${jornada[0] * HOUR_PX}px` }}
                    />
                  ) : null}
                  {jornada[1] < 24 ? (
                    <div
                      aria-hidden="true"
                      data-fuera-de-jornada=""
                      class="bg-bg-subtle/50 pointer-events-none absolute inset-x-0 bottom-0"
                      style={{ top: `${jornada[1] * HOUR_PX}px` }}
                    />
                  ) : null}
                  {timed.map((block) =>
                    block.event.href === activeHref ? null : (
                      <EventBlock
                        locale={locale}
                        key={block.event.href}
                        block={block}
                        day={day}
                        color={accentColor}
                        enTelefono={enTelefono}
                        porToque={() => dedoRef.current}
                        onSelect={(rect) => onSelectEvent(block.event, rect)}
                        onPointerDownBlock={(e) => startMove(e, block, di)}
                        onPointerDownResize={(e) => startResize(e, block, di)}
                      />
                    ),
                  )}

                  {/* Bloque en arrastre (mover/redimensionar) en su columna activa. */}
                  {drag && drag.kind === 'move' && drag.dayIdx === di ? (
                    <DragBlock
                      locale={locale}
                      startMin={drag.startMin}
                      endMin={drag.startMin + drag.durMin}
                      col={drag.col}
                      cols={drag.cols}
                      color={accentColor}
                      label={drag.event.summary}
                      day={day}
                    />
                  ) : null}
                  {drag && drag.kind === 'resize' && drag.dayIdx === di ? (
                    <DragBlock
                      locale={locale}
                      startMin={drag.startMin}
                      endMin={drag.endMin}
                      col={drag.col}
                      cols={drag.cols}
                      color={accentColor}
                      label={drag.event.summary}
                      day={day}
                    />
                  ) : null}

                  {/* Persistencia optimista tras soltar (atenuado mientras guarda). */}
                  {pending && pending.dayIdx === di ? (
                    <DragBlock
                      locale={locale}
                      startMin={pending.startMin}
                      endMin={pending.endMin}
                      col={pending.col}
                      cols={pending.cols}
                      color={accentColor}
                      label={pending.event.summary}
                      day={day}
                      saving
                    />
                  ) : null}

                  {/* Rango pintado al crear. */}
                  {drag && drag.kind === 'create' && drag.dayIdx === di ? (
                    <CreateDraft
                      locale={locale}
                      anchorMin={drag.anchorMin}
                      curMin={drag.curMin}
                      day={day}
                    />
                  ) : null}

                  {!drag && borrador && isSameDay(borrador.start, day) ? (
                    <CreateDraft
                      locale={locale}
                      anchorMin={borrador.start.getHours() * 60 + borrador.start.getMinutes()}
                      curMin={minutoFinal(borrador)}
                      day={day}
                    />
                  ) : null}

                  {/* Línea de hora actual. */}
                  {mounted && isToday(day) ? (
                    <div
                      class="pointer-events-none absolute inset-x-0 z-10"
                      style={{ top: `${nowMin * PX_PER_MIN}px` }}
                      aria-hidden="true"
                    >
                      <div class="bg-danger absolute top-0 -left-[4px] h-2 w-2 -translate-y-1/2 rounded-full ring-2 ring-[var(--sytue-surface)]" />
                      <div class="bg-danger h-[2px] w-full" />
                    </div>
                  ) : null}
                </div>
              );
            })}
          </div>
        </div>
      </div>
    </div>
  );
}

/** El minuto en que acaba el hueco, contado desde el día en que empieza (medianoche: 1440). */
function minutoFinal({ start, end }: { start: Date; end: Date }): number {
  const min = end.getHours() * 60 + end.getMinutes();
  return isSameDay(start, end) ? min : DAY_MINUTES;
}

/** Estilo de posición/tamaño de un bloque a partir de sus minutos y su columna. */
function blockStyle(startMin: number, endMin: number, col: number, cols: number): CSSProperties {
  const top = startMin * PX_PER_MIN;
  const height = Math.max(MIN_EVENT_MIN, endMin - startMin) * PX_PER_MIN;
  return {
    top: `${top}px`,
    height: `${height}px`,
    left: `${(col / cols) * 100}%`,
    width: `calc(${100 / cols}% - 3px)`,
  };
}

function rangeLabel(locale: Locale, day: Date, startMin: number, endMin: number): string {
  return `${timeLabel(locale, dateAtMinute(day, startMin))} – ${timeLabel(locale, dateAtMinute(day, endMin))}`;
}

function EventBlock({
  locale,
  block,
  day,
  color,
  enTelefono,
  porToque,
  onSelect,
  onPointerDownBlock,
  onPointerDownResize,
}: {
  locale: Locale;
  block: TimedBlock;
  day: Date;
  color: string;
  /** El día del teléfono: con alto de sobra, el título va en dos líneas. */
  enTelefono: boolean;
  /** ¿Lo ha pulsado un dedo? Entonces lo abre el clic: no hubo arrastre que lo hiciera. */
  porToque: () => boolean;
  /** Abre la vista rápida anclada al rectángulo del bloque. */
  onSelect: (anchor: DOMRect) => void;
  onPointerDownBlock: (e: PE) => void;
  onPointerDownResize: (e: PE) => void;
}): JSX.Element {
  const t = useT(locale);
  const { event, startMin, endMin, col, cols } = block;
  const height = Math.max(MIN_EVENT_MIN, endMin - startMin) * PX_PER_MIN;
  const evColor = event.color ?? color;
  const libre = parseTransp(event.ical) === 'TRANSPARENT';
  // Instante resuelto a la zona de visualización (honra TZID) para las etiquetas.
  const startAt = eventInstant(event.start, parseTzid(event.ical)) ?? dateAtMinute(day, startMin);
  return (
    <div
      role="button"
      tabIndex={0}
      aria-label={`${event.summary || t('event.untitled')}, ${timeLabel(locale, startAt)}${event.rechazado ? ` · ${t('guests.status.declined')}` : ''}`}
      title={event.summary}
      onPointerDown={onPointerDownBlock}
      // Solo lectura (suscripción ICS): no arrastra, así que el clic nativo abre la
      // vista rápida. Los editables la abren por el gesto (clic sin mover), salvo con el
      // dedo en el teléfono, que no arrastra. Ese clic no baja al hueco: ahí se crea.
      onClick={(e) => {
        if (porToque()) e.stopPropagation();
        if (event.readOnly || porToque())
          onSelect((e.currentTarget as HTMLElement).getBoundingClientRect());
      }}
      onKeyDown={(e) => {
        if (e.key === 'Enter' || e.key === ' ') {
          e.preventDefault();
          onSelect((e.currentTarget as HTMLElement).getBoundingClientRect());
        }
      }}
      class={cx(
        'group sytue-cal-event text-text absolute overflow-hidden rounded-md border select-none',
        'transition-[background-color,border-color,box-shadow] duration-150 hover:z-10 hover:shadow-[var(--shadow-sm)]',
        'sytue-focus-ring focus-visible:z-10',
        event.pasado && 'sytue-cal-event--past',
        libre && 'sytue-cal-event--free',
        // Suscripción ICS (solo lectura): no se arrastra; cursor de solo apertura.
        event.readOnly ? 'cursor-pointer' : 'cursor-grab active:cursor-grabbing',
      )}
      style={{
        ...blockStyle(startMin, endMin, col, cols),
        '--cal-ev': evColor,
      }}
    >
      <span
        class={cx('absolute inset-y-0 left-0 w-[3.5px]', event.pasado && 'opacity-50')}
        style={{ backgroundColor: evColor }}
        aria-hidden="true"
      />
      <div
        class={cx(
          'min-w-0 pr-1.5 pl-2.5',
          height < ALTO_TITULO_HOLGADO ? 'flex h-full flex-col justify-center' : 'py-0.5',
        )}
      >
        <div class="flex min-w-0 items-center gap-1">
          <div
            class={cx(
              'min-w-0 flex-1 text-xs leading-tight font-semibold',
              enTelefono && height >= ALTO_DOS_LINEAS ? 'line-clamp-2' : 'truncate',
              event.pasado && 'text-text-muted font-medium',
              event.rechazado && 'line-through',
            )}
          >
            {event.summary || t('event.untitled')}
          </div>
          {event.conferenceUrl ? (
            <Icon
              name="video"
              size={11}
              class="text-text-muted shrink-0 opacity-80"
              aria-hidden="true"
            />
          ) : null}
        </div>
        {height >= 34 ? (
          <div class="text-text-muted text-2xs truncate leading-tight tabular-nums">
            {rangeLabel(locale, startAt, startMin, endMin)}
          </div>
        ) : null}
        {/* Con una hora de alto o más, el lugar en una tercera línea: así se sabe ADÓNDE
            hay que ir sin abrir el evento. Fyne, igual (`AltoConLugar`). */}
        {height >= ALTO_CON_LUGAR && event.location?.trim() ? (
          <div data-lugar="" class="text-text-muted text-2xs truncate leading-tight">
            {event.location.trim()}
          </div>
        ) : null}
      </div>
      {height >= 24 && !event.readOnly ? (
        <div
          onPointerDown={onPointerDownResize}
          class="absolute inset-x-0 bottom-0 flex h-2.5 cursor-ns-resize items-end justify-center pb-0.5"
          aria-hidden="true"
        >
          <span class="bg-text-subtle/50 h-[2.5px] w-7 rounded-full opacity-0 transition-opacity duration-150 group-hover:opacity-100" />
        </div>
      ) : null}
    </div>
  );
}

/** Bloque «fantasma» durante el arrastre o el guardado optimista. */
function DragBlock({
  locale,
  startMin,
  endMin,
  col,
  cols,
  color,
  label,
  day,
  saving,
}: {
  locale: Locale;
  startMin: number;
  endMin: number;
  col: number;
  cols: number;
  color: string;
  label: string;
  day: Date;
  saving?: boolean;
}): JSX.Element {
  const t = useT(locale);
  return (
    <div
      class={cx(
        'border-border bg-surface text-text pointer-events-none absolute z-20 overflow-hidden rounded-sm border shadow-[var(--shadow-sm)]',
        saving && 'opacity-70',
      )}
      style={blockStyle(startMin, endMin, col, cols)}
      aria-hidden="true"
    >
      <span class="absolute inset-y-0 left-0 w-[3px]" style={{ backgroundColor: color }} />
      <div class="min-w-0 py-0.5 pr-1 pl-2">
        <div class="truncate text-xs leading-tight font-medium">{label || t('event.untitled')}</div>
        <div class="text-text-muted text-2xs truncate leading-tight tabular-nums">
          {rangeLabel(locale, day, startMin, endMin)}
        </div>
      </div>
    </div>
  );
}

/** Rectángulo del rango que se está pintando al crear. */
function CreateDraft({
  locale,
  anchorMin,
  curMin,
  day,
}: {
  locale: Locale;
  anchorMin: number;
  curMin: number;
  day: Date;
}): JSX.Element {
  const lo = Math.min(anchorMin, curMin);
  const hi = Math.max(anchorMin, curMin);
  const top = lo * PX_PER_MIN;
  const height = Math.max(MIN_EVENT_MIN, hi - lo) * PX_PER_MIN;
  return (
    <div
      class="border-primary bg-primary/10 pointer-events-none absolute inset-x-0.5 z-20 rounded-sm border"
      style={{ top: `${top}px`, height: `${height}px` }}
      aria-hidden="true"
    >
      <div class="text-primary-text text-2xs px-2 py-0.5 font-medium tabular-nums">
        {rangeLabel(locale, day, lo, hi === lo ? lo + 60 : hi)}
      </div>
    </div>
  );
}

/**
 * Barra de un evento de todo el día en la franja superior: rectángulo con el
 * color del evento que abarca sus días del rango, con texto de contraste AA y
 * bordes rectos en los cortes de continuación (evento que empieza/termina fuera
 * del rango). Clic/Intro abre la vista rápida.
 */
function AllDayBar({
  locale,
  seg,
  cols,
  color,
  onSelect,
}: {
  locale: Locale;
  seg: Segment<GridEvent>;
  /** Nº de columnas de la franja (7 en semana, 1 en día). */
  cols: number;
  color: string;
  onSelect: (event: GridEvent, anchor: DOMRect) => void;
}): JSX.Element {
  const t = useT(locale);
  const event = seg.item;
  const pintura = pinturaBarra(event.color ?? color, event.pasado);
  const inL = seg.continuesLeft ? 0 : 3;
  const inR = seg.continuesRight ? 0 : 3;
  return (
    <button
      type="button"
      title={event.summary}
      aria-label={`${event.summary || t('event.untitled')}${event.rechazado ? ` · ${t('guests.status.declined')}` : ''}`}
      onClick={(e) => {
        e.stopPropagation();
        onSelect(event, e.currentTarget.getBoundingClientRect());
      }}
      onKeyDown={(e) => {
        if (e.key === 'Enter' || e.key === ' ') {
          e.preventDefault();
          e.stopPropagation();
          onSelect(event, (e.currentTarget as HTMLElement).getBoundingClientRect());
        }
      }}
      class={cx(
        'absolute flex items-center overflow-hidden px-1.5 text-left',
        'transition-[filter] duration-150 hover:brightness-95',
        'sytue-focus-ring focus-visible:z-10',
        seg.continuesLeft ? 'rounded-l-none' : 'rounded-l-[3px]',
        seg.continuesRight ? 'rounded-r-none' : 'rounded-r-[3px]',
        pintura.clase,
      )}
      style={{
        top: `${STRIP_PAD + seg.row * STRIP_BAR_H}px`,
        left: `calc(${(seg.col / cols) * 100}% + ${inL}px)`,
        width: `calc(${(seg.span / cols) * 100}% - ${inL + inR}px)`,
        height: `${STRIP_BAR_INNER_H}px`,
        ...pintura.estilo,
      }}
    >
      <span
        class={cx('truncate text-xs leading-none font-medium', event.rechazado && 'line-through')}
      >
        {event.summary || t('event.untitled')}
      </span>
    </button>
  );
}
