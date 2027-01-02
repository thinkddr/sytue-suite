/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Transición visual al cambiar de periodo según la vista —mes, semana, varios días, día,
 * agenda o mini-mes— (pareja en Fyne: apps/fyne/calendario/transicionmes.go).
 *
 * Detecta cambios reales del periodo visible mientras la misma vista está activa y devuelve
 * la clase CSS direccional de entrada (`sytue-cal-mes-sig-*` / `sytue-cal-mes-ant-*` para
 * las vistas principales y `sytue-cal-minimes-*` para el mini-mes). Alterna entre dos pares
 * de @keyframes idénticos (`-a`/`-b`) para reiniciar la animación en pulsaciones rápidas
 * sin desmontar el DOM ni perder foco, desplazamiento o ResizeObserver.
 */
import { useCallback, useState } from 'preact/hooks';
import { startOfWeek, type ViewMode } from './dates.js';

export type DireccionMes = -1 | 0 | 1;
export type TamanoTransicionMes = 'mes' | 'minimes';
export type UnidadPeriodo = 'mes' | 'semana' | 'dia';

/** Índice lineal de mes (año × 12 + mes), para comparar meses sin depender del día. */
export function indiceMes(d: Date): number {
  return d.getFullYear() * 12 + d.getMonth();
}

/** Índice lineal de día local (en UTC mediodía/medianoche, inmune a cambios de horario). */
export function indiceDia(d: Date): number {
  return Math.floor(Date.UTC(d.getFullYear(), d.getMonth(), d.getDate()) / 86_400_000);
}

/** Índice lineal del periodo según la unidad (`mes`, `semana` o `dia`). */
export function indicePeriodo(d: Date, unidad: UnidadPeriodo): number {
  if (unidad === 'mes') return indiceMes(d);
  if (unidad === 'semana') return indiceDia(startOfWeek(d));
  return indiceDia(d);
}

/** Unidad de periodo que gobierna cada vista del calendario. */
export function unidadDeVista(mode: ViewMode): UnidadPeriodo {
  if (mode === 'month') return 'mes';
  if (mode === 'week') return 'semana';
  return 'dia';
}

/** +1 si `ahora` pertenece a un periodo posterior a `antes`, -1 si es anterior, 0 si es el mismo. */
export function direccionPeriodo(antes: Date, ahora: Date, unidad: UnidadPeriodo): DireccionMes {
  const a = indicePeriodo(antes, unidad);
  const b = indicePeriodo(ahora, unidad);
  if (b > a) return 1;
  if (b < a) return -1;
  return 0;
}

/** +1 si `ahora` es un mes posterior a `antes`, -1 si es anterior, 0 si es el mismo mes. */
export function direccionMes(antes: Date, ahora: Date): DireccionMes {
  return direccionPeriodo(antes, ahora, 'mes');
}

export interface EstadoTransicionPeriodo {
  vista: string;
  periodo: number;
  activa: boolean;
  dir: DireccionMes;
  paso: number;
}

export interface EstadoTransicionMes {
  mes: number;
  activa: boolean;
  dir: DireccionMes;
  paso: number;
}

/**
 * Calcula el siguiente estado de transición para un nuevo `(vista, periodo, activa)`.
 * - Si la vista se desactiva, limpia la transición.
 * - Si se acaba de activar o cambió de vista (p. ej. semana → 3 días), sincroniza el
 *   periodo sin animar un deslizamiento horizontal.
 * - Si sigue en la misma vista y cambia de periodo, calcula la dirección e incrementa
 *   `paso` para alternar el par `-a`/`-b`.
 */
export function siguienteTransicionPeriodo(
  prev: EstadoTransicionPeriodo,
  vista: string,
  periodo: number,
  activa: boolean,
): EstadoTransicionPeriodo {
  if (!activa) {
    return prev.activa || prev.vista !== vista || prev.periodo !== periodo || prev.dir !== 0
      ? { vista, periodo, activa: false, dir: 0, paso: prev.paso }
      : prev;
  }
  if (!prev.activa || prev.vista !== vista) {
    return { vista, periodo, activa: true, dir: 0, paso: prev.paso };
  }
  if (periodo === prev.periodo) return prev;
  const dir: -1 | 1 = periodo > prev.periodo ? 1 : -1;
  return { vista, periodo, activa: true, dir, paso: prev.paso + 1 };
}

/** Atajo mensual sobre `siguienteTransicionPeriodo`. */
export function siguienteTransicionMes(
  prev: EstadoTransicionMes,
  mes: number,
  activa: boolean,
): EstadoTransicionMes {
  const sig = siguienteTransicionPeriodo(
    { vista: 'mes', periodo: prev.mes, activa: prev.activa, dir: prev.dir, paso: prev.paso },
    'mes',
    mes,
    activa,
  );
  if (
    sig.periodo === prev.mes &&
    sig.activa === prev.activa &&
    sig.dir === prev.dir &&
    sig.paso === prev.paso
  ) {
    return prev;
  }
  return { mes: sig.periodo, activa: sig.activa, dir: sig.dir, paso: sig.paso };
}

/** Clase CSS de entrada para esa dirección y paso; cadena vacía si no hay transición. */
export function claseTransicionMes(
  tamano: TamanoTransicionMes,
  dir: DireccionMes,
  paso: number,
): string {
  if (dir === 0) return '';
  const sentido = dir > 0 ? 'sig' : 'ant';
  const par = paso % 2 === 0 ? 'a' : 'b';
  return `sytue-cal-${tamano}-${sentido}-${par}`;
}

export interface TransicionMes {
  /** Clase CSS de animación, o cadena vacía en reposo. */
  clase: string;
  /** Dirección en curso: 1 (siguiente), -1 (anterior) o 0 (reposo). */
  direccion: DireccionMes;
  /** Valor de `data-transicion-periodo` mientras dura la entrada, o undefined en reposo. */
  marca: 'siguiente' | 'anterior' | undefined;
  /** Manejador para `onAnimationEnd`: limpia la clase cuando acaba la animación propia. */
  onAnimationEnd: (e: AnimationEvent) => void;
}

/**
 * Hook compartido para todas las vistas del calendario (mes, semana, 3 días, día, agenda,
 * mes compacto, lista del día y mini-mes). Sincroniza el estado en el propio render para
 * que el primer fotograma del periodo nuevo salga ya con su clase de entrada, sin
 * parpadeo previo ni lecturas/escrituras de refs durante el render.
 */
export function useTransicionPeriodo(
  cursor: Date,
  unidad: UnidadPeriodo,
  vista: string,
  activa: boolean,
  tamano: TamanoTransicionMes = 'mes',
): TransicionMes {
  const periodo = indicePeriodo(cursor, unidad);
  const [estado, setEstado] = useState<EstadoTransicionPeriodo>(() => ({
    vista,
    periodo,
    activa,
    dir: 0,
    paso: 0,
  }));
  const actual = siguienteTransicionPeriodo(estado, vista, periodo, activa);
  if (actual !== estado) setEstado(actual);
  const onAnimationEnd = useCallback((e: AnimationEvent) => {
    if (e.target !== e.currentTarget) return;
    setEstado((prev) => (prev.dir === 0 ? prev : { ...prev, dir: 0 }));
  }, []);
  return {
    clase: claseTransicionMes(tamano, actual.dir, actual.paso),
    direccion: actual.dir,
    marca: actual.dir === 0 ? undefined : actual.dir > 0 ? 'siguiente' : 'anterior',
    onAnimationEnd,
  };
}

/** Atajo mensual sobre `useTransicionPeriodo` (p. ej. MiniMonth). */
export function useTransicionMes(
  cursor: Date,
  activa: boolean,
  tamano: TamanoTransicionMes = 'mes',
): TransicionMes {
  return useTransicionPeriodo(cursor, 'mes', tamano, activa, tamano);
}
