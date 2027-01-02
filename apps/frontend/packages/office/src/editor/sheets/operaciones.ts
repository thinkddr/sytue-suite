/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los cambios de la hoja que hacen los comandos de formato, pegado, series, orden y
 * casillas: cada uno recibe la hoja y devuelve OTRA, entera, para que el lienzo la aplique
 * en un solo paso de deshacer. Puro, sin DOM ni permisos: la protección la mira antes quien
 * llama. La app nativa hace lo mismo en `apps/fyne/calcus`, con los mismos vectores
 * (`test/vectores/calcus-funciones.json`).
 */
import type { CellValue } from '@sytue/formula/motor';
import { formatNumber, textoForzado } from '@sytue/formula/ligero';
import type { CellStyle, DataValidation, NumFmt, SheetData } from '../types';
import {
  DEFINICION_ESTILO,
  conEstiloDeCelda,
  destinoDeFormato,
  estiloCopiado,
  fundirBorde,
  type EstiloCelda,
  type OrdenBorde,
} from './formatoHoja';
import type { CeldaConsolidada } from './consolidar';
import { escribirTexto } from './edicion';
import { LETRA_DE_ESTILO, sinLetraPropia } from './tramos';
import {
  A1,
  escapeHtml,
  formatCellValue,
  isFormula,
  mergeCellStyle,
  parseCell,
  parseEsDate,
  parseRangeRef,
  rawText,
  renderCellHtml,
  shiftCellHtml,
  shiftRefs,
  transposeRefs,
  type RangeRect,
} from './format';
import { fusionARango, parseFusiones, tocan } from './fusiones';
import { operarCelda, transponer, type OrdenPegado } from './pegado';
import {
  esFormatoDeFecha,
  esSerieDeFechas,
  serieArrastrada,
  textosDeSerie,
  valoresDeSerie,
  type OrdenSerie,
} from './serie';
import { columnasDeOrigen, rellenoRapido, zonaDeDatos } from './rapido';
import { MAX_COLS, MAX_ROWS } from './rejilla';
import { withText } from './search';

type Valor = (c: number, r: number) => CellValue;
type Salta = (n: number) => boolean;
const nadie: Salta = () => false;

/** ¿Hay alguna celda combinada que toque el rectángulo? */
export function hayCombinadas(s: SheetData, rc: RangeRect): boolean {
  return parseFusiones(s.merges).some(
    (f) => f.c1 <= rc.c2 && f.c2 >= rc.c1 && f.r1 <= rc.r2 && f.r2 >= rc.r1,
  );
}

const acotado = (rc: RangeRect): RangeRect => ({
  c1: rc.c1,
  r1: rc.r1,
  c2: Math.min(rc.c2, MAX_COLS - 1),
  r2: Math.min(rc.r2, MAX_ROWS - 1),
});

/** Copia de los tres mapas de una hoja, con las tres escrituras que hacen todos. */
function borrador(s: SheetData) {
  const cells = { ...s.cells };
  const formats = { ...s.formats };
  const styles = { ...s.styles };
  return {
    cells,
    formats,
    styles,
    celda(ref: string, html: string): void {
      if (html === '') delete cells[ref];
      else cells[ref] = html;
    },
    formato(ref: string, f: NumFmt | null | undefined): void {
      if (f) formats[ref] = f;
      else delete formats[ref];
    },
    estilo(ref: string, st: CellStyle | null | undefined): void {
      if (st) styles[ref] = st;
      else delete styles[ref];
    },
    hoja: (): SheetData => ({ ...s, cells, formats, styles }),
  };
}

/** El texto de una celda con el envoltorio (negrita, cursiva, alineación) de otra. */
function vestirComo(html: string, modelo: string): string {
  if (html === '') return '';
  return renderCellHtml({ ...parseCell(modelo), inner: parseCell(html).inner });
}

/* ---------- Formato ---------- */

/** Lo que se lleva la brocha: el rango y los mapas de la hoja en ese momento (que nadie
 *  modifica: cada edición hace los suyos). */
export interface FormatoOrigen {
  rect: RangeRect;
  cells: Readonly<Record<string, string>>;
  styles?: Readonly<Record<string, CellStyle>> | undefined;
  formats?: Readonly<Record<string, NumFmt>> | undefined;
}

export const formatoDe = (s: SheetData, rect: RangeRect): FormatoOrigen => ({
  rect,
  cells: s.cells,
  styles: s.styles,
  formats: s.formats,
});

/**
 * Pinta el formato de `o` sobre el rango elegido: en mosaico, o del tamaño del origen si se
 * eligió una sola celda. No toca el contenido, ni la protección de cada celda, ni las filas
 * y columnas que no se ven.
 */
export function pintarFormato(
  s: SheetData,
  o: FormatoOrigen,
  elegido: RangeRect,
  filaOculta: Salta = nadie,
  colOculta: Salta = nadie,
): { hoja: SheetData; rect: RangeRect } {
  const ancho = o.rect.c2 - o.rect.c1 + 1;
  const alto = o.rect.r2 - o.rect.r1 + 1;
  const rect = acotado(destinoDeFormato(elegido, ancho, alto));
  const b = borrador(s);
  for (let r = rect.r1; r <= rect.r2; r++) {
    if (filaOculta(r)) continue;
    for (let c = rect.c1; c <= rect.c2; c++) {
      if (colOculta(c)) continue;
      const de = A1(o.rect.c1 + ((c - rect.c1) % ancho), o.rect.r1 + ((r - rect.r1) % alto));
      const a = A1(c, r);
      b.estilo(a, estiloCopiado(o.styles?.[de], s.styles?.[a]));
      b.formato(a, o.formats?.[de]);
      const html = s.cells[a];
      if (html) b.celda(a, vestirComo(html, o.cells[de] ?? ''));
    }
  }
  return { hoja: b.hoja(), rect };
}

/** Un estilo con nombre sobre todo el rango (lo que se ve de él). */
export function ponerEstiloDeCelda(
  s: SheetData,
  rc: RangeRect,
  e: EstiloCelda,
  filaOculta: Salta = nadie,
): SheetData {
  const b = borrador(s);
  for (let r = rc.r1; r <= rc.r2; r++) {
    if (filaOculta(r)) continue;
    for (let c = rc.c1; c <= rc.c2; c++) {
      const ref = A1(c, r);
      b.estilo(ref, conEstiloDeCelda(s.styles?.[ref], e));
      const html = s.cells[ref];
      if (html) {
        const letra = { b: DEFINICION_ESTILO[e].b, i: false };
        const sinTrozos = sinLetraPropia(html, { ...LETRA_DE_ESTILO, ...letra });
        b.celda(ref, renderCellHtml({ ...parseCell(sinTrozos), ...letra }));
      }
    }
  }
  return b.hoja();
}

/** Los bordes de la orden sobre el rango, encima de los que haya. */
export function ponerBordes(s: SheetData, rc: RangeRect, o: OrdenBorde): SheetData {
  const styles = { ...s.styles };
  for (let r = rc.r1; r <= rc.r2; r++) {
    for (let c = rc.c1; c <= rc.c2; c++) {
      const ref = A1(c, r);
      const previo = s.styles?.[ref];
      const st = mergeCellStyle(previo, { border: fundirBorde(previo?.border, o, c, r, rc) });
      if (st) styles[ref] = st;
      else delete styles[ref];
    }
  }
  return { ...s, styles };
}

/* ---------- Pegado especial ---------- */

/** Una celda copiada. */
export interface CeldaCopiada {
  /** HTML de la celda tal y como está en la hoja. */
  raw: string;
  /** Lo que vale, como se guarda en una celda: el resultado, si es una fórmula. */
  valor: string;
  /** Su resultado, si es un número. */
  num: number | null;
  fmt: NumFmt | null;
  style: CellStyle | null;
}

const HUECO: CeldaCopiada = { raw: '', valor: '', num: null, fmt: null, style: null };

export type ResultadoPegado =
  { hoja: SheetData; rect: RangeRect; saltadas: number } | { error: 'merged' | 'empty' };

/**
 * Pega lo copiado de (`c0`, `r0`) en `ancla` como dice la orden. Las filas que esconde el
 * filtro no se tocan (se cuentan en `saltadas`): escribir donde nadie mira es como se
 * estropean los datos filtrados. Sobre celdas combinadas no se pega nada.
 */
export function pegarEspecial(
  s: SheetData,
  copiado: readonly (readonly CeldaCopiada[])[],
  origen: { c: number; r: number },
  ancla: { c: number; r: number },
  o: OrdenPegado,
  valor: Valor,
  filaOculta: Salta = nadie,
): ResultadoPegado {
  const filas = o.transpose ? transponer(copiado, HUECO) : copiado;
  const ancho = filas.reduce((n, f) => Math.max(n, f.length), 0);
  if (ancho === 0) return { error: 'empty' };
  const rect = acotado({
    c1: ancla.c,
    r1: ancla.r,
    c2: ancla.c + ancho - 1,
    r2: ancla.r + filas.length - 1,
  });
  if (hayCombinadas(s, rect)) return { error: 'merged' };
  const b = borrador(s);
  let saltadas = 0;
  filas.forEach((fila, i) => {
    const r = ancla.r + i;
    if (r > rect.r2) return;
    if (filaOculta(r)) {
      saltadas++;
      return;
    }
    fila.forEach((x, j) => {
      const c = ancla.c + j;
      if (c > rect.c2) return;
      const ref = A1(c, r);
      const hay = s.cells[ref] ?? '';
      if (o.what === 'formats') {
        b.formato(ref, x.fmt);
        b.estilo(ref, estiloCopiado(x.style ?? undefined, s.styles?.[ref]));
        if (hay) b.celda(ref, vestirComo(hay, x.raw));
        return;
      }
      const de = o.transpose
        ? { c: origen.c + i, r: origen.r + j }
        : { c: origen.c + j, r: origen.r + i };
      const formula = o.what !== 'values' && isFormula(x.raw);
      const texto = formula
        ? o.transpose
          ? transposeRefs(rawText(x.raw), de, { c, r })
          : shiftRefs(rawText(x.raw), c - de.c, r - de.r)
        : o.what === 'values' || isFormula(x.raw)
          ? x.num !== null
            ? formatNumber(x.num)
            : x.valor
          : rawText(x.raw);
      if (o.op) {
        const v = valor(c, r);
        const nuevo = operarCelda(
          { texto: rawText(hay), num: typeof v === 'number' ? v : null },
          { texto, num: x.num },
          o.op,
        );
        if (nuevo !== null) b.celda(ref, withText(hay, nuevo));
      } else if (o.what === 'all') {
        const p = parseCell(x.raw);
        if (formula) p.inner = escapeHtml(texto);
        b.celda(ref, renderCellHtml(p));
        b.formato(ref, x.fmt);
        b.estilo(ref, x.style);
      } else {
        b.celda(ref, withText(hay, texto));
      }
    });
  });
  return { hoja: b.hoja(), rect, saltadas };
}

/* ---------- Ordenar ---------- */

/** Lleva cada fila de `orden` a la de `destinos` que está en su mismo puesto, con sus
 *  celdas, su formato y su estilo. Las fórmulas se ajustan como si la fila se copiara allí:
 *  `=C2-B2` que baja a la 5 es `=C5-B5`. Con su texto tal cual restaría lo de otra fila. */
export function moverFilas(
  s: SheetData,
  rc: RangeRect,
  orden: readonly number[],
  destinos: readonly number[],
): SheetData {
  const b = borrador(s);
  orden.forEach((de, i) => {
    const a = destinos[i]!;
    if (de === a) return;
    for (let c = rc.c1; c <= rc.c2; c++) {
      const x = A1(c, de);
      const y = A1(c, a);
      b.celda(y, shiftCellHtml(s.cells[x] ?? '', 0, a - de, s.name));
      b.formato(y, s.formats?.[x]);
      b.estilo(y, s.styles?.[x]);
    }
  });
  return b.hoja();
}

/** Lo mismo con las columnas: ordenar de izquierda a derecha. */
export function moverColumnas(
  s: SheetData,
  rc: RangeRect,
  orden: readonly number[],
  destinos: readonly number[],
): SheetData {
  const b = borrador(s);
  orden.forEach((de, i) => {
    const a = destinos[i]!;
    if (de === a) return;
    for (let r = rc.r1; r <= rc.r2; r++) {
      const x = A1(de, r);
      const y = A1(a, r);
      b.celda(y, shiftCellHtml(s.cells[x] ?? '', a - de, 0, s.name));
      b.formato(y, s.formats?.[x]);
      b.estilo(y, s.styles?.[x]);
    }
  });
  return b.hoja();
}

/** Deja en el rango solo las filas de `quedan`, arriba y en su orden, y vacía el resto. */
export function dejarFilas(s: SheetData, rc: RangeRect, quedan: readonly number[]): SheetData {
  const b = borrador(
    moverFilas(
      s,
      rc,
      quedan,
      quedan.map((_, i) => rc.r1 + i),
    ),
  );
  for (let r = rc.r1 + quedan.length; r <= rc.r2; r++) {
    for (let c = rc.c1; c <= rc.c2; c++) {
      const ref = A1(c, r);
      b.celda(ref, '');
      b.formato(ref, null);
      b.estilo(ref, null);
    }
  }
  return b.hoja();
}

/* ---------- Series ---------- */

/** Hasta dónde baja una serie que sale de una sola celda y tiene final. */
const LARGO_SERIE = 100_000;

export type ResultadoSerie =
  { hoja: SheetData; rect: RangeRect } | { error: 'merged' | 'range' | 'seed' };

/**
 * Rellena la selección siguiendo la serie que empieza en su primera celda: columna a
 * columna, o fila a fila si solo hay una. De una celda suelta con final, hacia abajo hasta
 * llegar a él. Lo que no se ve no se escribe ni gasta puesto. El formato es el de la primera
 * celda (y el de fecha, si la serie es de fechas y no lo tenía).
 */
export function rellenarSerie(
  s: SheetData,
  rc: RangeRect,
  o: OrdenSerie,
  valor: Valor,
  listas: readonly (readonly string[])[],
  filaOculta: Salta = nadie,
  colOculta: Salta = nadie,
): ResultadoSerie {
  const porFila = rc.r1 === rc.r2 && rc.c1 !== rc.c2;
  const suelta = rc.r1 === rc.r2 && rc.c1 === rc.c2;
  if (suelta && o.stop === undefined) return { error: 'range' };
  const hasta = suelta ? Math.min(MAX_ROWS, rc.r1 + LARGO_SERIE) - 1 : rc.r2;
  const puestos: number[] = [];
  if (porFila) {
    for (let c = rc.c1; c <= rc.c2; c++) if (!colOculta(c)) puestos.push(c);
  } else for (let r = rc.r1; r <= hasta; r++) if (!filaOculta(r)) puestos.push(r);
  const carriles: number[] = porFila ? [rc.r1] : [];
  if (!porFila) for (let c = rc.c1; c <= rc.c2; c++) if (!colOculta(c)) carriles.push(c);

  const b = borrador(s);
  const rect = { ...rc };
  let hechas = 0;
  for (const k of carriles) {
    const donde = (p: number): string => (porFila ? A1(p, k) : A1(k, p));
    if (puestos.length === 0) break;
    const sem = donde(puestos[0]!);
    const html = s.cells[sem] ?? '';
    const v = porFila ? valor(puestos[0]!, k) : valor(k, puestos[0]!);
    const fechas = esSerieDeFechas(o.type);
    let textos: string[] | null;
    if (o.type === 'text') {
      textos =
        typeof v === 'string'
          ? (textosDeSerie(v, o.step, puestos.length, listas)?.map(textoForzado) ?? null)
          : null;
    } else {
      const n = typeof v === 'number' ? v : fechas && typeof v === 'string' ? parseEsDate(v) : null;
      textos = n === null ? null : valoresDeSerie(n, o, puestos.length).map(formatNumber);
    }
    if (textos === null) continue;
    hechas++;
    let fmt = s.formats?.[sem];
    if (fechas && !fmt) {
      fmt = { id: 'date' };
      // Un número suelto sin formato se vería como 46000 al lado de sus fechas.
      if (typeof v === 'number') b.formato(sem, fmt);
    }
    for (let i = 1; i < textos.length; i++) {
      const a = donde(puestos[i]!);
      b.celda(a, withText(html, textos[i]!));
      b.formato(a, fmt);
      b.estilo(a, estiloCopiado(s.styles?.[sem], s.styles?.[a]));
    }
    if (suelta) rect.r2 = puestos[textos.length - 1]!;
  }
  if (hechas === 0) return { error: 'seed' };
  if (hayCombinadas(s, rect)) return { error: 'merged' };
  return { hoja: b.hoja(), rect };
}

/* ---------- Relleno rápido ---------- */

/**
 * Rellena la columna de `sel` con el patrón de lo ya escrito en ella (`rapido.ts`), en la zona
 * de datos de la celda o en las `filas` elegidas. `ver` es lo que se lee en una celda: el
 * patrón sale de lo que se ve, y lo que sale se escribe como si se tecleara.
 */
export function rellenarRapido(
  s: SheetData,
  sel: { c: number; r: number },
  filas: { r1: number; r2: number } | null,
  valor: Valor,
  ver: (c: number, r: number) => string,
  filaOculta: Salta = nadie,
): { hoja: SheetData; rect: RangeRect; n: number } | { error: 'none' | 'merged' } {
  const zona = zonaDeDatos((c, r) => (s.cells[A1(c, r)] ?? '') !== '', sel.c, sel.r);
  const rect = { c1: sel.c, c2: sel.c, r1: filas?.r1 ?? zona.r1, r2: filas?.r2 ?? zona.r2 };
  if (hayCombinadas(s, rect)) return { error: 'merged' };
  const cols = columnasDeOrigen(zona, sel.c);
  const visibles: number[] = [];
  for (let r = rect.r1; r <= rect.r2; r++) if (!filaOculta(r)) visibles.push(r);
  const datos = visibles.map((r) => ({
    origen: cols.map((c) => ver(c, r)),
    ejemplo: ver(sel.c, r),
  }));
  const sale = rellenoRapido(datos);
  if (!sale) return { error: 'none' };
  // De unos ejemplos que son texto sale texto: «007» no es un siete.
  const texto = visibles.every((r) => typeof valor(sel.c, r) === 'string');
  const b = borrador(s);
  let n = 0;
  for (const [i, t] of sale.entries()) {
    if (t === '') continue;
    const ref = A1(sel.c, visibles[i]!);
    const antes = s.cells[ref] ?? '';
    const e =
      texto || t.startsWith('=')
        ? { html: withText(antes, textoForzado(t)) }
        : escribirTexto(t, antes, s.formats?.[ref]);
    b.celda(ref, e.html);
    if ('formato' in e) b.formato(ref, e.formato);
    n++;
  }
  return { hoja: b.hoja(), rect, n };
}

/* ---------- Consolidar ---------- */

/**
 * Escribe la tabla consolidada con su esquina en `en`, con el formato de número de donde sale
 * cada celda. `calcular` da lo que vale una de sus fórmulas, si no se dejan enlazadas.
 */
export function ponerConsolidado(
  s: SheetData,
  tabla: readonly (readonly CeldaConsolidada[])[],
  en: { c: number; r: number },
  formatoDe: (de: NonNullable<CeldaConsolidada['de']>) => NumFmt | undefined,
  calcular: ((formula: string) => CellValue) | null,
): { hoja: SheetData; rect: RangeRect } | { error: 'room' | 'merged' } {
  const ancho = Math.max(0, ...tabla.map((f) => f.length));
  const rect = { c1: en.c, r1: en.r, c2: en.c + ancho - 1, r2: en.r + tabla.length - 1 };
  if (rect.c2 >= MAX_COLS || rect.r2 >= MAX_ROWS) return { error: 'room' };
  if (hayCombinadas(s, rect)) return { error: 'merged' };
  const b = borrador(s);
  for (const [i, fila] of tabla.entries())
    for (const [j, celda] of fila.entries()) {
      const ref = A1(en.c + j, en.r + i);
      let texto = celda.texto;
      if (calcular && texto.startsWith('=')) {
        const v = calcular(texto);
        texto = typeof v === 'string' ? textoForzado(v) : formatCellValue(v);
      }
      b.celda(ref, withText(s.cells[ref] ?? '', texto));
      if (celda.de) b.formato(ref, formatoDe(celda.de));
    }
  return { hoja: b.hoja(), rect };
}

/* ---------- Filtro avanzado ---------- */

/**
 * Copia a `en` las filas elegidas de unos datos, con su formato y con los valores de sus fórmulas.
 * Los encabezados se escriben si no los había, y lo que siguiera debajo de una copia anterior se
 * vacía. `de` es la hoja de los datos y `s` la del destino, que pueden ser la misma.
 */
export function ponerFiltrado(
  s: SheetData,
  de: SheetData,
  datos: { c1: number; r1: number },
  filas: readonly number[],
  cols: readonly number[],
  en: { c: number; r: number },
  valor: (c: number, r: number) => CellValue,
): { hoja: SheetData; rect: RangeRect } | { error: 'room' | 'merged' } {
  const rect = { c1: en.c, r1: en.r, c2: en.c + cols.length - 1, r2: en.r + filas.length };
  if (rect.c2 >= MAX_COLS || rect.r2 >= MAX_ROWS) return { error: 'room' };
  let fin = rect.r2;
  while (cols.some((_, i) => (s.cells[A1(en.c + i, fin + 1)] ?? '') !== '')) fin++;
  if (hayCombinadas(s, { ...rect, r2: fin })) return { error: 'merged' };
  const b = borrador(s);
  const conTitulos = (s.cells[A1(en.c, en.r)] ?? '') !== '';
  for (const [j, col] of cols.entries()) {
    for (const [i, r] of [datos.r1, ...filas].entries()) {
      if (i === 0 && conTitulos) continue;
      const [desde, ref] = [A1(datos.c1 + col, r), A1(en.c + j, en.r + i)];
      const html = de.cells[desde] ?? '';
      const v = isFormula(html) ? valor(datos.c1 + col, r) : '';
      b.celda(
        ref,
        isFormula(html)
          ? withText(html, typeof v === 'string' ? textoForzado(v) : formatCellValue(v))
          : html,
      );
      b.formato(ref, de.formats?.[desde]);
      b.estilo(ref, estiloCopiado(de.styles?.[desde], s.styles?.[ref]));
    }
    for (let r = rect.r2 + 1; r <= fin; r++) b.celda(A1(en.c + j, r), '');
  }
  return { hoja: b.hoja(), rect: { ...rect, r2: fin } };
}

/* ---------- Casillas ---------- */

/** Lo que queda de `a` al quitarle `q`: hasta cuatro rectángulos. */
export function restarRango(a: RangeRect, q: RangeRect): RangeRect[] {
  if (q.c1 > a.c2 || q.c2 < a.c1 || q.r1 > a.r2 || q.r2 < a.r1) return [a];
  const r1 = Math.max(a.r1, q.r1);
  const r2 = Math.min(a.r2, q.r2);
  return [
    { ...a, r2: q.r1 - 1 },
    { ...a, r1: q.r2 + 1 },
    { r1, r2, c1: a.c1, c2: q.c1 - 1 },
    { r1, r2, c1: q.c2 + 1, c2: a.c2 },
  ].filter((x) => x.c1 <= x.c2 && x.r1 <= x.r2);
}

const comoRef = (rc: RangeRect): string =>
  rc.c1 === rc.c2 && rc.r1 === rc.r2 ? A1(rc.c1, rc.r1) : `${A1(rc.c1, rc.r1)}:${A1(rc.c2, rc.r2)}`;

/**
 * Pone casillas en el rango, o las quita si la celda activa ya la tenía; de una validación
 * mayor se quita solo lo elegido. Lo escrito se queda: VERDADERO y FALSO siguen siendo datos.
 */
export function conCasillas(s: SheetData, rc: RangeRect, tenia: boolean): SheetData {
  const quedan = (s.validations ?? []).flatMap((v): DataValidation[] => {
    const a = v.type === 'checkbox' ? parseRangeRef(v.range) : null;
    return a ? restarRango(a, rc).map((x) => ({ ...v, range: comoRef(x) })) : [v];
  });
  const validations: DataValidation[] = tenia
    ? quedan
    : [...quedan, { range: comoRef(rc), type: 'checkbox', strict: true }];
  const next: SheetData = { ...s, validations };
  if (validations.length === 0) delete next.validations; // no ensuciar el JSON persistido
  return next;
}

/** Marca o desmarca esas casillas, todas a la vez: si alguna está sin marcar, se marcan. */
export function alternarCasillas(
  s: SheetData,
  celdas: readonly { c: number; r: number }[],
): Record<string, string> {
  const marcada = (ref: string): boolean => rawText(s.cells[ref] ?? '').toUpperCase() === 'TRUE';
  const refs = celdas.map((p) => A1(p.c, p.r));
  const nuevo = refs.every(marcada) ? 'FALSE' : 'TRUE';
  const cells = { ...s.cells };
  for (const ref of refs) cells[ref] = withText(s.cells[ref] ?? '', nuevo);
  return cells;
}

/* ---------- Pegar ---------- */

/** Lo que se pega: un bloque de celdas con el sitio del que sale cada una. */
export interface Bloque {
  /** Columna de la primera, y fila de cada una de sus filas: las que esconde un filtro no se
   *  copian, así que no van seguidas. */
  c0: number;
  filas: readonly number[];
  celdas: readonly (readonly CeldaCopiada[])[];
  /** Las combinadas que caben enteras, contadas desde su esquina. */
  merges?: readonly string[];
}

/**
 * Pega el bloque en la selección, repetido si cabe en ella un número justo de veces: una
 * celda copiada rellena todo lo elegido. `todo` trae también el formato, el estilo y las
 * combinadas; sin él se quedan los de cada celda, salvo el de número que traiga lo pegado.
 */
export function pegarBloque(
  s: SheetData,
  b: Bloque,
  elegido: RangeRect,
  todo: boolean,
): { hoja: SheetData; rect: RangeRect } {
  const alto = b.celdas.length;
  const ancho = b.celdas.reduce((n, f) => Math.max(n, f.length), 0);
  const fusiones = parseFusiones(s.merges);
  const una = (f: RangeRect): boolean => A1(f.c1, f.r1) === A1(elegido.c1, elegido.r1);
  // Una combinada elegida es una sola celda.
  const suelta = fusiones.some((f) => una(f) && f.c2 >= elegido.c2 && f.r2 >= elegido.r2);
  const nc = suelta ? 1 : (elegido.c2 - elegido.c1 + 1) / ancho;
  const nr = suelta ? 1 : (elegido.r2 - elegido.r1 + 1) / alto;
  const cabe = (n: number, largo: number): boolean => Number.isInteger(n) || n * largo === 1;
  const repite = cabe(nc, ancho) && cabe(nr, alto);
  const vecesC = repite ? Math.max(1, nc) : 1;
  const vecesR = repite ? Math.max(1, nr) : 1;
  const rect = acotado({
    c1: elegido.c1,
    r1: elegido.r1,
    c2: elegido.c1 + ancho * vecesC - 1,
    r2: elegido.r1 + alto * vecesR - 1,
  });
  const x = borrador(s);
  for (let r = rect.r1; r <= rect.r2; r++) {
    const i = (r - rect.r1) % alto;
    for (let c = rect.c1; c <= rect.c2; c++) {
      const j = (c - rect.c1) % ancho;
      const celda = b.celdas[i]![j];
      if (!celda) continue; // una fila más corta que las otras: lo que haya, se queda
      const ref = A1(c, r);
      if (todo) {
        x.celda(ref, shiftCellHtml(celda.raw, c - b.c0 - j, r - b.filas[i]!));
        x.formato(ref, celda.fmt);
        x.estilo(ref, celda.style);
      } else {
        x.celda(ref, celda.raw);
        if (celda.fmt) x.formato(ref, celda.fmt);
      }
    }
  }
  const hoja = x.hoja();
  // Lo que tapa una combinada no se ve: donde cae lo pegado solo quedan las que trae.
  const unaEnSuAncla = alto * ancho * vecesC * vecesR === 1 && fusiones.some(una);
  if (!unaEnSuAncla) {
    const trae = (todo ? (b.merges ?? []) : []).flatMap((m) => {
      const f = parseRangeRef(m)!;
      const out: string[] = [];
      for (let r = 0; r < vecesR; r++)
        for (let c = 0; c < vecesC; c++) {
          const dc = rect.c1 + c * ancho;
          const dr = rect.r1 + r * alto;
          if (f.c2 + dc <= rect.c2 && f.r2 + dr <= rect.r2)
            out.push(fusionARango({ c1: f.c1 + dc, r1: f.r1 + dr, c2: f.c2 + dc, r2: f.r2 + dr }));
        }
      return out;
    });
    const merges = [
      ...(s.merges ?? []).filter((m) => {
        const f = parseRangeRef(m);
        return !f || !tocan(f, rect);
      }),
      ...trae,
    ];
    if (merges.length > 0) hoja.merges = merges;
    else delete hoja.merges;
  }
  return { hoja, rect };
}

/* ---------- Rellenar arrastrando ---------- */

/**
 * Lleva `origen` a `destino`, que está a uno de sus lados. En serie, como al arrastrar en
 * Excel: dos números siguen su diferencia (con más, su recta), una fecha avanza un día, dos
 * del mismo día del mes, los meses que las separan, y un día, un mes o un texto que acaba en
 * número, el siguiente. Lo demás —un número suelto, las fórmulas, lo mezclado— y siempre sin
 * `serie`, se copia en mosaico con sus referencias movidas. Las filas que no se ven ni se
 * escriben ni gastan puesto.
 */
export function rellenarArrastrando(
  s: SheetData,
  origen: RangeRect,
  destino: RangeRect,
  serie: boolean,
  valor: Valor,
  listas: readonly (readonly string[])[],
  filaOculta: Salta = nadie,
): SheetData {
  const b = borrador(s);
  const enFilas = destino.r1 > origen.r2 || destino.r2 < origen.r1;
  const atras = destino.r2 < origen.r1 || destino.c2 < origen.c1;
  const [o1, o2] = enFilas ? [origen.r1, origen.r2] : [origen.c1, origen.c2];
  const [d1, d2] = enFilas ? [destino.r1, destino.r2] : [destino.c1, destino.c2];
  const [k1, k2] = enFilas ? [destino.c1, destino.c2] : [destino.r1, destino.r2];
  const n = o2 - o1 + 1;
  const puestos: number[] = [];
  for (let i = d1; i <= d2; i++) if (!enFilas || !filaOculta(i)) puestos.push(i);
  if (atras) puestos.reverse();
  for (let k = k1; k <= k2; k++) {
    if (!enFilas && filaOculta(k)) continue;
    const ref = (i: number): string => (enFilas ? A1(k, i) : A1(i, k));
    const vale = (i: number): CellValue => (enFilas ? valor(k, i) : valor(i, k));
    const semillas = Array.from({ length: n }, (_, j) => (atras ? o2 - j : o1 + j));
    const sale = serie
      ? serieArrastrada(
          semillas.map((i) => (isFormula(s.cells[ref(i)] ?? '') ? null : vale(i))),
          esFormatoDeFecha(s.formats?.[ref(o1)]),
          puestos.length,
          atras,
          listas,
        )
      : null;
    puestos.forEach((i, j) => {
      const desde = semillas[j % n]!;
      const html = s.cells[ref(desde)] ?? '';
      const texto = sale?.[j];
      b.celda(
        ref(i),
        texto === undefined
          ? shiftCellHtml(html, enFilas ? 0 : i - desde, enFilas ? i - desde : 0)
          : withText(html, typeof vale(desde) === 'string' ? textoForzado(texto) : texto),
      );
      b.formato(ref(i), s.formats?.[ref(desde)]);
      b.estilo(ref(i), s.styles?.[ref(desde)]);
    });
  }
  return b.hoja();
}
