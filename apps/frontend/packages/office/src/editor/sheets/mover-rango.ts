/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * CORTAR y pegar es MOVER, como en Excel: lo cortado se lleva sus fórmulas tal cual —una
 * que decía `=A1*2` lo sigue diciendo— y todo lo que lo citaba, en cualquier hoja, lo sigue
 * a donde vaya. Copiar es lo otro (`shiftRefs`): ahí las fórmulas se vuelven a escribir en
 * otro sitio. Puro. La app nativa hace lo mismo (`apps/fyne/calcus/mover_rango.go`), con los
 * mismos vectores (`test/vectores/calcus-funciones.json`).
 */
import type {
  CondRule,
  DataValidation,
  SheetData,
  SheetModel,
  SheetTable,
  Sparkline,
} from '../types';
import { A1, parseRangeRef, sheetPrefix, type RangeRect } from './format';
import { conRangos } from './errores';
import { extractRefs } from './formula-edit';
import { tocan } from './fusiones';
import { withNames } from './nombres';
import { reescribirCelda } from './refshift';
import { MAX_COLS, MAX_ROWS } from './rejilla';

/** Qué rango de qué hoja va a cuál, y cuánto se corre. */
export interface Corte {
  hoja: string;
  rect: RangeRect;
  aHoja: string;
  dc: number;
  dr: number;
}

const igual = (a: string, b: string): boolean => a.toLowerCase() === b.toLowerCase();
const dentro = (q: RangeRect, de: RangeRect): boolean =>
  q.c1 >= de.c1 && q.c2 <= de.c2 && q.r1 >= de.r1 && q.r2 <= de.r2;

/** «$A$1:B2» corrida, con sus «$»: el dato se ha movido, no la fórmula. */
function correr(a1: string, k: Corte): string {
  return a1.replace(
    /(\$?)([A-Za-z]*)(\$?)(\d*)/g,
    (todo, d1: string, col: string, d2: string, fila: string) => {
      if (!col && !fila) return todo;
      const p = parseRangeRef(`${col || 'A'}${fila || '1'}`);
      if (!p) return todo;
      const m = /^([A-Z]+)(\d+)$/.exec(A1(p.c1 + (col ? k.dc : 0), p.r1 + (fila ? k.dr : 0)))!;
      return `${d1}${col ? m[1]! : ''}${d2}${fila ? m[2]! : ''}`;
    },
  );
}

/**
 * La fórmula de una celda de la hoja `base` tras el corte; `viva` es la hoja en la que queda
 * (otra, si la celda es de las cortadas). Lo que cita lo cortado lo sigue; lo demás sigue
 * citando lo mismo, con el nombre de su hoja delante si la fórmula ha cambiado de hoja.
 */
export function seguirCorte(texto: string, k: Corte, base: string, viva: string): string {
  let out = texto;
  for (const r of extractRefs(texto).toReversed()) {
    const de = r.sheet ?? base;
    const va = igual(de, k.hoja) && dentro(r.rect, k.rect);
    const a1 = r.text.slice(r.text.lastIndexOf('!') + 1);
    const hoja = va ? k.aHoja : de;
    if (!va && (r.sheet !== undefined || igual(base, viva))) continue;
    const prefijo =
      va && r.sheet !== undefined && igual(de, hoja)
        ? r.text.slice(0, -a1.length)
        : r.sheet === undefined && igual(hoja, viva)
          ? ''
          : sheetPrefix(hoja);
    out = out.slice(0, r.start) + prefijo + (va ? correr(a1, k) : a1) + out.slice(r.end);
  }
  return out;
}

type Regla = CondRule | DataValidation;

/**
 * El libro con el rango `rc` de la hoja `de` llevado a la esquina `a`: sus celdas con su
 * formato, sus combinadas, sus reglas y validaciones, sus tablas y minigráficos, las que se
 * vigilan y lo que leían los gráficos de cualquier hoja. Los objetos se van si caben enteros en lo
 * cortado. null si no cabe en la hoja.
 */
export function moverRango(
  m: SheetModel,
  de: number,
  rc: RangeRect,
  a: { hoja: number; c: number; r: number },
): SheetModel | null {
  const hojas = [...m.sheets];
  const aHoja = hojas[a.hoja]?.name;
  const nombre = hojas[de]?.name;
  if (nombre === undefined || aHoja === undefined) return null;
  const k: Corte = { hoja: nombre, rect: rc, aHoja, dc: a.c - rc.c1, dr: a.r - rc.r1 };
  const destino = { c1: a.c, r1: a.r, c2: rc.c2 + k.dc, r2: rc.r2 + k.dr };
  if (destino.c2 >= MAX_COLS || destino.r2 >= MAX_ROWS) return null;
  const misma = de === a.hoja;
  if (misma && k.dc === 0 && k.dr === 0) return m;
  const en = (ref: string, donde: RangeRect): boolean => {
    const q = parseRangeRef(ref);
    return q !== null && dentro(q, donde);
  };
  const corrido = (ref: string): string => (en(ref, rc) ? correr(ref, k) : ref);

  // 1. Cada fórmula del libro sigue a lo que cita.
  hojas.forEach((h, i) => {
    const viva = (ref: string): string => (i === de && en(ref, rc) ? aHoja : h.name);
    const next = { ...h };
    let cells: Record<string, string> | null = null;
    for (const ref in h.cells) {
      const html = h.cells[ref]!;
      const nuevo = reescribirCelda(html, (f) => seguirCorte(f, k, h.name, viva(ref)));
      if (nuevo !== html) (cells ??= { ...h.cells })[ref] = nuevo;
    }
    if (cells) next.cells = cells;
    const seguir = <T extends Regla>(x: T): T =>
      x.formula ? { ...x, formula: seguirCorte(x.formula, k, h.name, viva(x.range)) } : x;
    if (h.condFormats) next.condFormats = h.condFormats.map(seguir);
    if (h.validations) next.validations = h.validations.map(seguir);
    if (h.pivots)
      next.pivots = h.pivots.map((p) => {
        const q = { ...p };
        if ((p.sourceSheet ?? h.name) === nombre && en(p.source, rc)) {
          q.source = correr(p.source, k);
          if (aHoja === h.name) delete q.sourceSheet;
          else q.sourceSheet = aHoja;
        }
        if (i === de && misma && en(p.range ?? p.anchor, rc)) {
          q.anchor = correr(p.anchor, k);
          if (p.range !== undefined) q.range = correr(p.range, k);
        }
        return q;
      });
    if (h.charts)
      next.charts = h.charts.map((g) => {
        if ((g.sheet ?? h.name) !== nombre) return g;
        // Las cantidades de sus barras de error son de la hoja de los datos: si el corte los lleva
        // a hojas distintas, los datos van, y ellas no pueden quedarse ni irse solas.
        const va = en(g.range, rc);
        const q = conRangos(g, (ref) => {
          if (ref === g.range) return va ? correr(ref, k) : ref;
          if (en(ref, rc) && (va || misma)) return correr(ref, k);
          return va && !misma ? null : ref;
        })!;
        if (!va) return q;
        if (aHoja === h.name) delete q.sheet;
        else q.sheet = aHoja;
        return q;
      });
    hojas[i] = next;
  });

  // 2. Lo cortado se va a su sitio nuevo, encima de lo que hubiera.
  const s = hojas[de]!;
  const d = hojas[a.hoja]!;
  const poner = (h: SheetData, campo: keyof SheetData, v: object): void => {
    if (campo === 'cells' || Object.keys(v).length > 0) Object.assign(h, { [campo]: v });
    else delete h[campo];
  };
  for (const campo of ['cells', 'formats', 'styles'] as const) {
    const quedan: Record<string, unknown> = {};
    const van: Record<string, unknown> = {};
    const hay: Record<string, unknown> = s[campo] ?? {};
    for (const ref in hay) {
      if (en(ref, rc)) van[correr(ref, k)] = hay[ref];
      else quedan[ref] = hay[ref];
    }
    poner(s, campo, quedan);
    const alli: Record<string, unknown> = { ...d[campo] };
    for (const ref in alli) if (en(ref, destino)) delete alli[ref];
    poner(d, campo, Object.assign(alli, van));
  }
  const llevar = <T>(campo: keyof SheetData, rango: (x: T) => string, con: (x: T) => T): void => {
    const hay = (s[campo] ?? []) as T[];
    if (!hay.some((x) => en(rango(x), rc))) return;
    // En la misma hoja cada una conserva su puesto: el orden es la prioridad.
    if (misma) return poner(s, campo, hay.map(con));
    const va = (x: T): boolean => en(rango(x), rc);
    poner(d, campo, [...((d[campo] ?? []) as T[]), ...hay.filter(va).map(con)]);
    poner(
      s,
      campo,
      hay.filter((x) => !va(x)),
    );
  };
  const conRango = <T extends { range: string }>(x: T): T => ({ ...x, range: corrido(x.range) });
  const deRango = (x: { range: string }): string => x.range;
  llevar<CondRule>('condFormats', deRango, conRango);
  llevar<DataValidation>('validations', deRango, conRango);
  llevar<SheetTable>('tables', deRango, conRango);
  // Lo que tapa una combinada no se ve: donde cae lo cortado no queda ninguna de antes.
  const libres = (d.merges ?? []).filter((x) => {
    const f = parseRangeRef(x);
    return (misma && en(x, rc)) || !f || !tocan(f, destino);
  });
  if (d.merges) poner(d, 'merges', libres);
  llevar<string>('merges', (x) => x, corrido);
  // Una celda sigue a la vista en la ventana de inspección vaya donde vaya. La que ya se vigilaba
  // donde cae se queda: es la misma, y una sola.
  llevar<string>('watches', (x) => x, corrido);
  if (d.watches) d.watches = [...new Set(d.watches)];
  if (misma) {
    if (s.print?.area)
      s.print = { ...s.print, area: s.print.area.split(',').map(corrido).join(',') };
    if (s.sparklines)
      s.sparklines = s.sparklines.map((x) => ({ ...conRango(x), cell: corrido(x.cell) }));
  } else {
    llevar<Sparkline>(
      'sparklines',
      (x) => (en(x.range, rc) ? x.cell : ''),
      (x) => ({ ...conRango(x), cell: corrido(x.cell) }),
    );
  }

  const primera = m.sheets[0]!.name;
  const nombres = m.names?.map((n) => {
    const base = n.sheet ?? primera;
    const ref = seguirCorte(`=${n.ref}`, k, base, base).slice(1);
    return ref === n.ref ? n : { ...n, ref };
  });
  return withNames({ ...m, sheets: hojas }, nombres);
}
