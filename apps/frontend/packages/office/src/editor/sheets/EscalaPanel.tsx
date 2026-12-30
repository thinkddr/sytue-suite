/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La tarjeta de una escala de tiempo: una regla de años, trimestres, meses o días en la que
 * se elige el tramo que filtra. Pulsar elige un periodo, arrastrar (o Mayús) los coge
 * seguidos, y las flechas de los lados pasan de página. Con el teclado, las flechas se
 * mueven por la regla y con Mayús alargan el tramo. Las cuentas, en `escalaTiempo.ts`.
 */
import type { JSX } from 'preact';
import { useEffect, useRef, useState } from 'preact/hooks';
import type { Slicer } from '../types';
import { useT } from '../context';
import { EditorIcon } from '../icons';
import {
  paginaDe,
  periodoDe,
  periodosDe,
  POR_PAGINA,
  tramoDe,
  tramoEntre,
  type Tramo,
} from './escalaTiempo';
import { formatWithMask } from './numfmt-mask';
import { PIVOT_DATES, type PivotDate, type PivotLabels } from './pivot';
import { TarjetaSegmentacion } from './SlicerPanel';

const FOCUS_RING = 'sytue-focus-ring';

const NOMBRE_NIVEL = {
  years: 'pivot.group.years',
  quarters: 'pivot.group.quarters',
  months: 'pivot.group.months',
  days: 'pivot.group.days',
} as const;

type Rotulos = Pick<PivotLabels, 'quarter' | 'month' | 'day'>;

const conMascara = (mascara: string, i: number, nivel: PivotDate): string =>
  formatWithMask(mascara, tramoDe(nivel, i).from).text;

/** El rótulo de un periodo en la regla, lo más corto que se entiende bajo su grupo. */
export function rotuloCorto(nivel: PivotDate, i: number, r: Rotulos): string {
  if (nivel === 'years') return String(i);
  if (nivel === 'quarters') return r.quarter((i % 4) + 1);
  return nivel === 'months' ? r.month((i % 12) + 1) : conMascara('d', i, nivel);
}

/** El rótulo de un periodo por sí solo («enero 2026»). */
export function rotuloLargo(nivel: PivotDate, i: number, r: Rotulos): string {
  if (nivel === 'years') return String(i);
  if (nivel === 'quarters') return `${r.quarter((i % 4) + 1)} ${Math.floor(i / 4)}`;
  return nivel === 'months' ? conMascara('mmmm yyyy', i, nivel) : r.day(i);
}

/** Bajo qué rótulo va un periodo: su año, o el mes de un día; un año no lleva. */
const grupoDe = (nivel: PivotDate, i: number): string =>
  nivel === 'years' ? '' : conMascara(nivel === 'days' ? 'mmm yyyy' : 'yyyy', i, nivel);

/** El tramo en palabras: por sus periodos si los cubre enteros; si no, por sus días. */
export function rotuloTramo(nivel: PivotDate, t: Tramo, r: Rotulos): string {
  const [a, b] = periodosDe(nivel, t);
  const entero = tramoEntre(nivel, a, b);
  const [x, y] =
    entero.from === t.from && entero.to === t.to
      ? [rotuloLargo(nivel, a, r), rotuloLargo(nivel, b, r)]
      : [r.day(t.from), r.day(t.to)];
  return x === y ? x : `${x} – ${y}`;
}

export interface SheetTimelineProps {
  slicer: Slicer & { dates: PivotDate };
  field: string;
  /** Del primer día al último que hay en el campo; null si no tiene fechas. */
  limites: Tramo | null;
  /** El tramo que filtra ahora; null = todas las fechas. */
  tramo: Tramo | null;
  /** Lo que filtra sigue en la hoja (el autofiltro cubre la columna, o está la tabla). */
  active: boolean;
  rotulos: Rotulos;
  zoom: number;
  onMove: (x: number, y: number) => void;
  onTramo: (t: Tramo | null) => void;
  onNivel: (nivel: PivotDate) => void;
  onRemove: () => void;
}

export function SheetTimeline({
  slicer,
  field,
  limites,
  tramo,
  active,
  rotulos,
  zoom,
  onMove,
  onTramo,
  onNivel,
  onRemove,
}: SheetTimelineProps): JSX.Element {
  const t = useT();
  const nivel = slicer.dates;
  const n = POR_PAGINA[nivel];
  const reglaRef = useRef<HTMLDivElement>(null);
  /** Primer periodo de la página que se ha elegido a mano; null = la de lo elegido. */
  const [pagina, setPagina] = useState<number | null>(null);
  /** El arrastre en curso: de qué periodo a cuál. */
  const [gesto, setGesto] = useState<{ a: number; b: number } | null>(null);
  const gestoRef = useRef<{ a: number; b: number } | null>(null);
  /** El periodo que recibe el foco del teclado, y si hay que llevárselo tras pintar. */
  const [foco, setFoco] = useState<number | null>(null);
  const llevarFocoRef = useRef(false);

  const elegidos = gesto
    ? ([Math.min(gesto.a, gesto.b), Math.max(gesto.a, gesto.b)] as const)
    : tramo
      ? periodosDe(nivel, tramo)
      : null;
  const primero = pagina ?? paginaDe(nivel, elegidos?.[0] ?? periodoDe(nivel, limites?.to ?? 1));
  const periodos = Array.from({ length: n }, (_, k) => primero + k);
  const conFoco = foco !== null && foco >= primero && foco < primero + n ? foco : null;
  const tabulable =
    conFoco ??
    (elegidos && elegidos[0] >= primero && elegidos[0] < primero + n ? elegidos[0] : primero);

  // Hasta dónde se puede pasar de página: las fechas que hay y, si va más allá, lo elegido.
  const desde = Math.min(limites?.from ?? 1, tramo?.from ?? Infinity);
  const hasta = Math.max(limites?.to ?? 1, tramo?.to ?? 1);
  const hayAntes = primero > paginaDe(nivel, periodoDe(nivel, desde));
  const hayDespues = primero < paginaDe(nivel, periodoDe(nivel, hasta));

  useEffect(() => {
    if (!llevarFocoRef.current) return;
    llevarFocoRef.current = false;
    reglaRef.current?.querySelector<HTMLElement>(`[data-periodo="${conFoco}"]`)?.focus();
  });

  const elegir = (a: number, b: number): void => onTramo(tramoEntre(nivel, a, b));

  /** El extremo que se queda quieto al alargar con Mayús hasta `i`: el más lejano. */
  const anclaDe = (i: number): number => {
    if (!tramo) return i;
    const [a, b] = periodosDe(nivel, tramo);
    return i <= a ? b : a;
  };

  const periodoEn = (x: number): number => {
    const r = reglaRef.current!.getBoundingClientRect();
    const k = Math.floor(((x - r.left) / Math.max(1, r.width)) * n);
    return primero + Math.min(n - 1, Math.max(0, k));
  };
  const alBajar = (e: PointerEvent): void => {
    if (e.button !== 0) return;
    const i = periodoEn(e.clientX);
    gestoRef.current = { a: e.shiftKey ? anclaDe(i) : i, b: i };
    setGesto(gestoRef.current);
    setPagina(primero); // que elegir no cambie la página bajo el puntero
    (e.currentTarget as HTMLElement).setPointerCapture(e.pointerId);
  };
  const alMover = (e: PointerEvent): void => {
    const g = gestoRef.current;
    if (!g) return;
    const b = periodoEn(e.clientX);
    if (b === g.b) return;
    gestoRef.current = { ...g, b };
    setGesto(gestoRef.current);
  };
  const alSoltar = (vale: boolean): void => {
    const g = gestoRef.current;
    gestoRef.current = null;
    setGesto(null);
    if (vale && g) elegir(g.a, g.b);
  };

  const alPulsarTecla = (e: KeyboardEvent, i: number): void => {
    const salto = { ArrowLeft: -1, ArrowRight: 1, PageUp: -n, PageDown: n }[e.key];
    if (salto === undefined) return;
    e.preventDefault();
    e.stopPropagation();
    const j = i + salto;
    const { from } = tramoDe(nivel, j);
    if (from < tramoDe(nivel, periodoDe(nivel, 1)).from || j > periodoDe(nivel, 2_958_465)) return;
    setFoco(j);
    setPagina(paginaDe(nivel, j));
    llevarFocoRef.current = true;
    if (e.shiftKey) {
      // Se alarga desde el extremo que no es el del foco.
      const [a, b] = tramo ? periodosDe(nivel, tramo) : [i, i];
      elegir(i === b ? a : i === a ? b : i, j);
    }
  };

  const pasar = (signo: 1 | -1): void => setPagina(paginaDe(nivel, primero + signo * n));
  const flecha = (signo: 1 | -1, hay: boolean): JSX.Element => (
    <button
      type="button"
      class={`text-text-muted hover:bg-bg-subtle hover:text-text inline-flex h-7 w-6 shrink-0 items-center justify-center rounded-sm disabled:pointer-events-none disabled:opacity-40 ${FOCUS_RING}`}
      aria-label={t(signo < 0 ? 'timeline.prev' : 'timeline.next')}
      title={t(signo < 0 ? 'timeline.prev' : 'timeline.next')}
      disabled={!hay}
      onClick={() => pasar(signo)}
    >
      <EditorIcon name={signo < 0 ? 'chevronLeft' : 'chevronRight'} size="sm" />
    </button>
  );

  return (
    <TarjetaSegmentacion
      slicer={slicer}
      label={t('timeline.card.label', { field })}
      field={field}
      icon="timeline"
      ancho="w-96 max-w-[calc(100vw-16px)]"
      filtrado={tramo !== null}
      zoom={zoom}
      onMove={onMove}
      onClear={() => onTramo(null)}
      onRemove={onRemove}
    >
      {!active || !limites ? (
        <div class="sytue-meta-dense px-2 py-3">
          {t(
            active ? 'timeline.noDates' : slicer.pivot ? 'slicer.pivotInactive' : 'slicer.inactive',
          )}
        </div>
      ) : (
        <div class="p-2 pt-1.5">
          <div class="flex items-center gap-2 pb-1.5">
            <span class="text-text min-w-0 flex-1 truncate text-xs" aria-live="polite">
              {tramo ? rotuloTramo(nivel, tramo, rotulos) : t('timeline.all')}
            </span>
            <select
              class={`border-border bg-surface text-text h-6 cursor-pointer rounded-sm border px-1 text-xs ${FOCUS_RING}`}
              aria-label={t('timeline.unit')}
              title={t('timeline.unit')}
              value={nivel}
              onChange={(e) => {
                setPagina(null);
                setFoco(null);
                onNivel(e.currentTarget.value as PivotDate);
              }}
            >
              {PIVOT_DATES.map((x) => (
                <option key={x} value={x}>
                  {t(NOMBRE_NIVEL[x])}
                </option>
              ))}
            </select>
          </div>
          <div class="flex items-end gap-1">
            {flecha(-1, hayAntes)}
            <div class="min-w-0 flex-1">
              <div
                class="text-text-muted grid h-4 text-[10px]"
                style={{ gridTemplateColumns: `repeat(${n}, minmax(0, 1fr))` }}
                aria-hidden="true"
              >
                {periodos.map((i, k) => {
                  const g = grupoDe(nivel, i);
                  if (g === '' || (k > 0 && g === grupoDe(nivel, i - 1))) return null;
                  let largo = 1;
                  while (k + largo < n && grupoDe(nivel, i + largo) === g) largo++;
                  return (
                    <span
                      key={i}
                      class="truncate whitespace-nowrap"
                      style={{ gridColumn: `${k + 1} / span ${largo}` }}
                    >
                      {g}
                    </span>
                  );
                })}
              </div>
              <div
                ref={reglaRef}
                role="group"
                aria-label={t('timeline.dates.label', { field })}
                class="border-border grid cursor-pointer overflow-hidden rounded-sm border"
                style={{
                  gridTemplateColumns: `repeat(${n}, minmax(0, 1fr))`,
                  touchAction: 'none',
                }}
                onPointerDown={alBajar}
                onPointerMove={alMover}
                onPointerUp={() => alSoltar(true)}
                onPointerCancel={() => alSoltar(false)}
              >
                {periodos.map((i) => {
                  const dentro = !!elegidos && i >= elegidos[0] && i <= elegidos[1];
                  return (
                    <button
                      key={i}
                      type="button"
                      data-periodo={i}
                      tabIndex={i === tabulable ? 0 : -1}
                      aria-pressed={dentro}
                      aria-label={rotuloLargo(nivel, i, rotulos)}
                      title={rotuloLargo(nivel, i, rotulos)}
                      class={`border-border h-7 min-w-0 truncate border-r text-[10px] last:border-r-0 ${FOCUS_RING} ${
                        dentro
                          ? 'bg-primary text-on-primary font-medium'
                          : 'text-text hover:bg-bg-subtle'
                      }`}
                      onFocus={() => setFoco(i)}
                      onKeyDown={(e) => alPulsarTecla(e, i)}
                      // Con el puntero elige el arrastre; esto es Intro o Espacio.
                      onClick={(e) => {
                        if (e.detail === 0) elegir(i, i);
                      }}
                    >
                      {rotuloCorto(nivel, i, rotulos)}
                    </button>
                  );
                })}
              </div>
            </div>
            {flecha(1, hayDespues)}
          </div>
        </div>
      )}
    </TarjetaSegmentacion>
  );
}
