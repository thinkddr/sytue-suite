/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El informe por dentro (ADR 0103): qué objetos lleva una página, dónde caen en el lienzo y
 * qué cambia al pulsar un campo o elegir otro tipo de gráfico. Puro: cada operación devuelve
 * una página nueva y no toca la anterior, que es lo que guarda deshacer.
 *
 * Los límites y las reglas repiten los de `apps/nucleo/bases/dominio/informe.go` para no
 * dejar escribir algo que el servicio vaya a rechazar; el que manda es el servicio.
 */
import type {
  BasesDimension,
  BasesField,
  BasesMeasure,
  BasesReportContent,
  BasesReportPage,
  BasesTable,
  BasesVisual,
  BasesVisualType,
} from '@sytue/api-clients/bases';
import { calcularRedimension, clamp, type Rectangulo, type TiradorRedimension } from '@sytue/ui';
import { efectivo } from '../lib/formulas.js';

/** El lienzo, de 16:9, se coloca sobre esta rejilla. */
export const COLUMNAS = 64;
export const FILAS = 36;
export const MIN_ANCHO = 4;
export const MIN_ALTO = 3;
export const MAX_PAGINAS = 20;
export const MAX_VISUALES = 40;
export const MAX_MEDIDAS = 10;
export const MAX_COLUMNAS_TABLA = 20;
export const MAX_FILTROS_INFORME = 20;

/** Los sitios de un objeto en los que se puede poner un campo. */
export type Pozo = 'category' | 'series' | 'values' | 'columns';

/** Qué sitios tiene cada tipo y, en los valores, cuántos caben. */
const POZOS: Record<BasesVisualType, Partial<Record<Pozo, number>>> = {
  column: { category: 1, values: MAX_MEDIDAS, series: 1 },
  bar: { category: 1, values: MAX_MEDIDAS, series: 1 },
  line: { category: 1, values: MAX_MEDIDAS, series: 1 },
  area: { category: 1, values: MAX_MEDIDAS, series: 1 },
  pie: { category: 1, values: 1 },
  donut: { category: 1, values: 1 },
  scatter: { values: 2, category: 1, series: 1 },
  card: { values: MAX_MEDIDAS },
  table: { columns: MAX_COLUMNAS_TABLA },
  matrix: { category: 1, series: 1, values: MAX_MEDIDAS },
  slicer: { category: 1 },
  text: {},
};

/** Los sitios de un tipo, en el orden en que se enseñan. */
export const pozosDe = (tipo: BasesVisualType): Pozo[] => Object.keys(POZOS[tipo]) as Pozo[];

const cabenEn = (tipo: BasesVisualType, pozo: Pozo): number => POZOS[tipo][pozo] ?? 0;

/** Lo que mide un objeto recién puesto. */
const TAMANO: Partial<Record<BasesVisualType, [number, number]>> = {
  card: [14, 7],
  slicer: [14, 12],
  text: [32, 4],
  table: [32, 16],
  matrix: [32, 16],
};

export const nuevoId = (): string => crypto.randomUUID();

export function informeNuevo(nombreDePagina: string): BasesReportContent {
  return { pages: [paginaNueva(nombreDePagina)] };
}

export function paginaNueva(nombre: string): BasesReportPage {
  return { id: nuevoId(), name: nombre, visuals: [] };
}

// --- Campos ---

export const esNumero = (c: BasesField): boolean => efectivo(c).kind === 'number';
export const esFecha = (c: BasesField): boolean => efectivo(c).kind === 'date';
/** Se puede agrupar por cualquier campo menos por los ficheros adjuntos. */
export const agrupable = (c: BasesField): boolean => c.kind !== 'attachment';

/** Una fecha se reparte por meses mientras nadie diga otra cosa: por días, casi todo son picos. */
export const dimensionDe = (c: BasesField): BasesDimension =>
  esFecha(c) ? { field: c.id, bucket: 'month' } : { field: c.id };

/** Cómo se mide un campo de primeras: un número se suma; lo demás se cuenta. */
export function medidaDe(c: BasesField): BasesMeasure {
  if (c.kind === 'rating') return { field: c.id, agg: 'avg' };
  return { field: c.id, agg: esNumero(c) ? 'sum' : 'count' };
}

/** Los cálculos que admite un campo como valor. */
export function calculosDeMedida(c: BasesField | undefined): BasesMeasure['agg'][] {
  if (!c) return ['count'];
  return esNumero(c) ? ['sum', 'avg', 'min', 'max', 'count', 'distinct'] : ['count', 'distinct'];
}

const medible = (c: BasesField): boolean => c.kind !== 'link' && c.kind !== 'attachment';

/** Si un campo cabe, por su tipo, en ese sitio. */
export function admite(v: BasesVisual, pozo: Pozo, c: BasesField): boolean {
  if (cabenEn(v.type, pozo) === 0) return false;
  if (pozo === 'columns') return true;
  if (pozo === 'values') return v.type === 'scatter' ? esNumero(c) : medible(c);
  return agrupable(c);
}

// --- Objetos ---

/** Si un objeto ya sabe qué preguntar. */
export function completo(v: BasesVisual): boolean {
  if (v.type === 'text') return true;
  if (!v.table) return false;
  switch (v.type) {
    case 'table':
      return (v.columns ?? []).length > 0;
    case 'card':
      return (v.values ?? []).length > 0;
    case 'scatter':
      return (v.values ?? []).length === 2 && v.category !== undefined;
    default:
      return v.category !== undefined;
  }
}

/** Los campos que usa un objeto. */
export function camposUsados(v: BasesVisual): Set<string> {
  return new Set(
    [
      v.category?.field,
      v.series?.field,
      ...(v.values ?? []).map((m) => m.field),
      ...(v.columns ?? []),
    ].filter((x): x is string => Boolean(x)),
  );
}

/** Quita las claves vacías: el informe guardado no lleva `undefined` ni listas sin nada. */
function limpio(v: BasesVisual): BasesVisual {
  const out = { ...v } as Record<string, unknown>;
  for (const [k, x] of Object.entries(out))
    if (x === undefined || (Array.isArray(x) && x.length === 0)) delete out[k];
  return out as unknown as BasesVisual;
}

/** Cambia algunas partes de un objeto; `undefined` borra la parte. */
export function cambiar(
  v: BasesVisual,
  cambio: { [K in keyof BasesVisual]?: BasesVisual[K] | undefined },
): BasesVisual {
  return limpio({ ...v, ...cambio } as BasesVisual);
}

/** Lo que un objeto pregunta, vacío: al pasar a otra tabla, sus campos ya no significan nada. */
const SIN_CAMPOS = {
  category: undefined,
  series: undefined,
  values: undefined,
  columns: undefined,
  filters: undefined,
  sort: undefined,
  limit: undefined,
} as const;

/**
 * Pone un campo en un sitio concreto (se ha soltado ahí). Si el campo es de otra tabla, el
 * objeto cambia de tabla y empieza de cero: un objeto lee UNA tabla.
 */
export function ponerEn(
  v: BasesVisual,
  pozo: Pozo,
  campo: BasesField,
  tabla: string = campo.table_id,
): BasesVisual {
  const base = v.table && v.table !== tabla ? cambiar(v, SIN_CAMPOS) : v;
  if (!admite(base, pozo, campo)) return v;
  switch (pozo) {
    case 'category':
      return cambiar(base, { table: tabla, category: dimensionDe(campo) });
    case 'series':
      return cambiar(base, { table: tabla, series: dimensionDe(campo) });
    case 'columns': {
      const cols = base.columns ?? [];
      if (cols.includes(campo.id) || cols.length >= cabenEn(base.type, pozo)) return base;
      return cambiar(base, { table: tabla, columns: [...cols, campo.id] });
    }
    case 'values': {
      const vals = base.values ?? [];
      const tope = cabenEn(base.type, pozo);
      // Donde solo cabe uno, el nuevo sustituye al que había.
      const antes = vals.length < tope ? vals : vals.slice(0, tope - 1);
      return cambiar(base, { table: tabla, values: [...antes, medidaDe(campo)] });
    }
  }
}

/**
 * Pulsar un campo de la lista: va al sitio que le corresponde. Un número, a los valores; lo
 * demás, al eje y, si está ocupado, a la leyenda.
 */
export function conCampo(v: BasesVisual, campo: BasesField): BasesVisual {
  const deOtra = Boolean(v.table && v.table !== campo.table_id);
  const cat = !deOtra && v.category;
  const orden: Pozo[] =
    v.type === 'table'
      ? ['columns']
      : v.type === 'card'
        ? ['values']
        : esNumero(campo) && cabenEn(v.type, 'values') > 0
          ? ['values', 'category']
          : cat && cabenEn(v.type, 'series') > 0
            ? ['series', 'category']
            : ['category', 'values'];
  const pozo = orden.find((p) => admite(v, p, campo));
  return pozo ? ponerEn(v, pozo, campo) : v;
}

/** Quita un campo de todos los sitios de un objeto. */
export function sinCampo(v: BasesVisual, campo: string): BasesVisual {
  return cambiar(v, {
    category: v.category?.field === campo ? undefined : v.category,
    series: v.series?.field === campo ? undefined : v.series,
    values: (v.values ?? []).filter((m) => m.field !== campo),
    columns: (v.columns ?? []).filter((c) => c !== campo),
  });
}

/** El objeto que se crea al pulsar un campo sin tener ninguno elegido. */
export function tipoPara(campo: BasesField): BasesVisualType {
  if (esNumero(campo)) return 'card';
  if (esFecha(campo)) return 'line';
  if (campo.kind === 'attachment') return 'table';
  return ['select', 'multiselect', 'checkbox', 'link'].includes(campo.kind) ? 'column' : 'table';
}

/**
 * El mismo objeto con otro tipo, conservando lo que el nuevo sabe enseñar: de tabla a
 * columnas, el primer campo que agrupa pasa al eje y los números a los valores.
 */
export function cambiarTipo(
  v: BasesVisual,
  tipo: BasesVisualType,
  campos: readonly BasesField[],
): BasesVisual {
  if (tipo === v.type) return v;
  const dims = [v.category, v.series].filter((d): d is BasesDimension => d !== undefined);
  let vals = v.values ?? [];
  let cols = v.columns ?? [];
  if (tipo === 'table') {
    cols = [...new Set([...dims.map((d) => d.field), ...vals.flatMap((m) => m.field ?? [])])];
  } else if (cols.length > 0) {
    const suyos = cols.flatMap((id) => campos.find((c) => c.id === id) ?? []);
    dims.push(...suyos.filter((c) => !esNumero(c) && agrupable(c)).map(dimensionDe));
    vals = suyos.filter(esNumero).map(medidaDe);
  }
  if (tipo === 'scatter')
    vals = vals.filter((m) => campos.some((c) => c.id === m.field && esNumero(c)));
  if (tipo === 'card' && vals.length === 0 && v.table) vals = [{ agg: 'count' }];
  const caben = (p: Pozo): boolean => cabenEn(tipo, p) > 0;
  return cambiar(v, {
    type: tipo,
    category: caben('category') ? dims[0] : undefined,
    series: caben('series') ? dims[1] : undefined,
    values: vals.slice(0, cabenEn(tipo, 'values')),
    columns: caben('columns') ? cols.slice(0, MAX_COLUMNAS_TABLA) : undefined,
    sort: undefined,
    limit: undefined,
  });
}

// --- Lienzo ---

const seCruzan = (a: Rectangulo, b: Rectangulo): boolean =>
  a.x < b.x + b.w && b.x < a.x + a.w && a.y < b.y + b.h && b.y < a.y + a.h;

/** El primer hueco libre de ese tamaño, de arriba abajo; sin hueco, en cascada. */
export function hueco(
  visuales: readonly BasesVisual[],
  w: number,
  h: number,
): { x: number; y: number } {
  for (let y = 0; y <= FILAS - h; y++)
    for (let x = 0; x <= COLUMNAS - w; x++)
      if (!visuales.some((v) => seCruzan({ x, y, w, h }, v))) return { x, y };
  const n = visuales.length % 8;
  return { x: Math.min(n, COLUMNAS - w), y: Math.min(n, FILAS - h) };
}

/** Un objeto nuevo en el primer hueco. `null`: en esta página ya no caben más. */
export function anadirVisual(
  p: BasesReportPage,
  tipo: BasesVisualType,
  en?: { x: number; y: number },
): { pagina: BasesReportPage; visual: BasesVisual } | null {
  if (p.visuals.length >= MAX_VISUALES) return null;
  const [w, h] = TAMANO[tipo] ?? [24, 14];
  const sitio = en
    ? { x: clamp(Math.round(en.x), 0, COLUMNAS - w), y: clamp(Math.round(en.y), 0, FILAS - h) }
    : hueco(p.visuals, w, h);
  const visual: BasesVisual = { id: nuevoId(), type: tipo, ...sitio, w, h, options: {} };
  return { pagina: { ...p, visuals: [...p.visuals, visual] }, visual };
}

/** Sustituye un objeto por otro con el mismo id. */
export const conVisual = (p: BasesReportPage, v: BasesVisual): BasesReportPage => ({
  ...p,
  visuals: p.visuals.map((x) => (x.id === v.id ? v : x)),
});

export const sinVisual = (p: BasesReportPage, id: string): BasesReportPage => ({
  ...p,
  visuals: p.visuals.filter((v) => v.id !== id),
});

/** Una copia al lado del original. */
export function duplicarVisual(
  p: BasesReportPage,
  id: string,
): { pagina: BasesReportPage; visual: BasesVisual } | null {
  const v = p.visuals.find((x) => x.id === id);
  if (!v || p.visuals.length >= MAX_VISUALES) return null;
  const visual = {
    ...v,
    id: nuevoId(),
    x: clamp(v.x + 1, 0, COLUMNAS - v.w),
    y: clamp(v.y + 1, 0, FILAS - v.h),
  };
  return { pagina: { ...p, visuals: [...p.visuals, visual] }, visual };
}

/** Lo pasa delante o detrás de todos: se pintan en el orden de la lista. */
export function alFrente(p: BasesReportPage, id: string, delante: boolean): BasesReportPage {
  const v = p.visuals.find((x) => x.id === id);
  if (!v) return p;
  const resto = p.visuals.filter((x) => x.id !== id);
  return { ...p, visuals: delante ? [...resto, v] : [v, ...resto] };
}

/** Un objeto movido unas casillas, sin salirse. */
export const mover = (r: Rectangulo, dx: number, dy: number): Rectangulo => ({
  ...r,
  x: clamp(r.x + Math.round(dx), 0, COLUMNAS - r.w),
  y: clamp(r.y + Math.round(dy), 0, FILAS - r.h),
});

/** Un objeto estirado desde un tirador, sin salirse ni quedarse en nada. */
export function estirar(
  r: Rectangulo,
  dx: number,
  dy: number,
  tirador: TiradorRedimension,
): Rectangulo {
  // Cada eje tiene su tope y su mínimo, y la función compartida lleva uno: se llama por ejes.
  const a = calcularRedimension(r, Math.round(dx), 0, MIN_ANCHO, COLUMNAS, tirador);
  const b = calcularRedimension(r, 0, Math.round(dy), MIN_ALTO, FILAS, tirador);
  return { x: a.x, w: a.w, y: b.y, h: b.h };
}

/** El orden de lectura del lienzo: de arriba abajo y de izquierda a derecha. */
export const enOrdenDeLectura = (vs: readonly BasesVisual[]): BasesVisual[] =>
  [...vs].sort((a, b) => a.y - b.y || a.x - b.x);

/** Los campos de la tabla de un objeto; vacío si la tabla ya no está. */
export const camposDe = (tablas: readonly BasesTable[], id: string | undefined): BasesField[] =>
  tablas.find((t) => t.id === id)?.fields ?? [];
