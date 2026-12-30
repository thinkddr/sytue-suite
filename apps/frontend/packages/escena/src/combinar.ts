/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * «Combinar formas»: unir, combinar, fragmentar, intersecar y restar, como en PowerPoint. Entran y
 * salen trazados en px («M x y L x y C … Z»). Su espejo en Go es `apps/nucleo/office/escena/combinar.go`,
 * con los mismos vectores.
 *
 * Cada borde se parte donde toca a otro. De cada trozo se mira qué formas tiene a cada lado: si la
 * operación da lo mismo en los dos, no es borde del resultado; si no, lo es, y se recorre dejando lo de
 * dentro a la izquierda. Así dos lados que coinciden no son un caso aparte. Una curva se trabaja en
 * cuerdas que recuerdan de qué parte de ella son, y al final vuelve a ser una curva.
 */

import { INSET } from './formas.js';
import type { FormaLibre } from './trazadoForma.js';

export const COMBINACIONES = ['union', 'combine', 'fragment', 'intersect', 'subtract'] as const;
export type Combinacion = (typeof COMBINACIONES)[number];

type Punto = readonly [number, number];
type Curva = readonly [Punto, Punto, Punto, Punto];
/** Un trozo recto del borde de una forma; si es una cuerda de una curva, entre qué partes de ella. */
interface Trozo {
  a: Punto;
  b: Punto;
  curva: Curva | null;
  s: number;
  t: number;
}

const CUERDAS = 24;
/** Lo que separa dos puntos distintos, y lo que se aparta uno de un borde para ver qué hay al lado. */
const REJILLA = 1e-5;
const AL_LADO = 1e-4;
/** El ancho medio, en px, de lo que no se ve: lo que dejan dos lados que casi coinciden. */
const ESTRECHO = 0.02;

const enRejilla = (v: number): number => Math.round(v / REJILLA) * REJILLA;
const punto = (x: number, y: number): Punto => [enRejilla(x), enRejilla(y)];
const clave = (p: Punto): string => `${Math.round(p[0] / REJILLA)},${Math.round(p[1] / REJILLA)}`;
const cruz = (o: Punto, a: Punto, b: Punto): number =>
  (a[0] - o[0]) * (b[1] - o[1]) - (a[1] - o[1]) * (b[0] - o[0]);

const enCurva = (c: Curva, t: number): Punto => {
  const u = 1 - t;
  const de = (k: 0 | 1): number =>
    u * u * u * c[0][k] + 3 * u * u * t * c[1][k] + 3 * u * t * t * c[2][k] + t * t * t * c[3][k];
  return [de(0), de(1)];
};
const derivada = (c: Curva, t: number): Punto => {
  const u = 1 - t;
  const de = (k: 0 | 1): number =>
    3 * u * u * (c[1][k] - c[0][k]) +
    6 * u * t * (c[2][k] - c[1][k]) +
    3 * t * t * (c[3][k] - c[2][k]);
  return [de(0), de(1)];
};

/** El borde de una forma en trozos rectos, con cada tramo cerrado. */
function trozosDe(d: string): Trozo[] {
  const out: Trozo[] = [];
  const t = d.split(' ');
  let i = 0;
  let [ini, cur]: [Punto, Punto] = [
    [0, 0],
    [0, 0],
  ];
  const leer = (): Punto => [Number(t[i++]), Number(t[i++])];
  const recta = (b: Punto): void => {
    const [p, q] = [punto(...cur), punto(...b)];
    if (clave(p) !== clave(q)) out.push({ a: p, b: q, curva: null, s: 0, t: 1 });
    cur = b;
  };
  while (i < t.length) {
    const orden = t[i++];
    if (orden === 'M') {
      recta(ini);
      ini = cur = leer();
    } else if (orden === 'L') recta(leer());
    else if (orden === 'C') {
      const c: Curva = [cur, leer(), leer(), leer()];
      let de = punto(...cur);
      for (let k = 1; k <= CUERDAS; k++) {
        const a = punto(...enCurva(c, k / CUERDAS));
        if (clave(de) !== clave(a))
          out.push({ a: de, b: a, curva: c, s: (k - 1) / CUERDAS, t: k / CUERDAS });
        de = a;
      }
      cur = c[3];
    } else recta(ini);
  }
  recta(ini);
  return out;
}

/** Dónde cae `p` en el trozo, de 0 a 1, si está en él; -1 si no. */
function sobre(p: Punto, { a, b }: Trozo): number {
  const [dx, dy] = [b[0] - a[0], b[1] - a[1]];
  const largo2 = dx * dx + dy * dy;
  const s = ((p[0] - a[0]) * dx + (p[1] - a[1]) * dy) / largo2;
  if (s <= 0 || s >= 1) return -1;
  const c = cruz(a, b, p);
  return c * c <= REJILLA * REJILLA * largo2 ? s : -1;
}

/** Los trozos partidos donde se tocan unos a otros. */
function partir(todos: readonly Trozo[]): Trozo[] {
  const cortes: { s: number; p: Punto }[][] = todos.map(() => []);
  for (let i = 0; i < todos.length; i++) {
    const e = todos[i]!;
    for (let j = i + 1; j < todos.length; j++) {
      const f = todos[j]!;
      if (
        Math.max(e.a[0], e.b[0]) + REJILLA < Math.min(f.a[0], f.b[0]) ||
        Math.max(f.a[0], f.b[0]) + REJILLA < Math.min(e.a[0], e.b[0]) ||
        Math.max(e.a[1], e.b[1]) + REJILLA < Math.min(f.a[1], f.b[1]) ||
        Math.max(f.a[1], f.b[1]) + REJILLA < Math.min(e.a[1], e.b[1])
      )
        continue;
      let tocan = false;
      for (const [x, y, k] of [
        [e, f, i],
        [f, e, j],
      ] as const)
        for (const p of [y.a, y.b]) {
          const s = sobre(p, x);
          if (s >= 0) cortes[k]!.push({ s, p });
          tocan ||= s >= 0 || clave(p) === clave(x.a) || clave(p) === clave(x.b);
        }
      if (tocan) continue;
      const [c1, c2] = [cruz(f.a, f.b, e.a), cruz(f.a, f.b, e.b)];
      const [c3, c4] = [cruz(e.a, e.b, f.a), cruz(e.a, e.b, f.b)];
      if (c1 > 0 === c2 > 0 || c3 > 0 === c4 > 0) continue;
      const s = c1 / (c1 - c2);
      const p = punto(e.a[0] + s * (e.b[0] - e.a[0]), e.a[1] + s * (e.b[1] - e.a[1]));
      cortes[i]!.push({ s, p });
      cortes[j]!.push({ s: c3 / (c3 - c4), p });
    }
  }
  return todos.flatMap((e, i) => {
    const out: Trozo[] = [];
    let [de, s0] = [e.a, 0];
    const poner = (b: Punto, s1: number): void => {
      if (clave(de) === clave(b)) return;
      const en = (s: number): number => e.s + s * (e.t - e.s);
      out.push({ a: de, b, curva: e.curva, s: en(s0), t: en(s1) });
      [de, s0] = [b, s1];
    };
    for (const c of cortes[i]!.sort((x, y) => x.s - y.s)) poner(c.p, c.s);
    poner(e.b, 1);
    return out;
  });
}

const dentro = (p: Punto, borde: readonly Trozo[]): boolean => {
  let si = false;
  for (const { a, b } of borde)
    if (
      a[1] > p[1] !== b[1] > p[1] &&
      p[0] < a[0] + ((p[1] - a[1]) / (b[1] - a[1])) * (b[0] - a[0])
    )
      si = !si;
  return si;
};

const alReves = (e: Trozo): Trozo => ({ a: e.b, b: e.a, curva: e.curva, s: e.t, t: e.s });

/** Encadena los trozos en contornos. Donde se juntan varios, gira cuanto puede a la izquierda: cada
 *  contorno se cierra sobre lo suyo. */
function contornos(trozos: readonly Trozo[]): Trozo[][] {
  const salen = new Map<string, Trozo[]>();
  for (const e of trozos) salen.set(clave(e.a), [...(salen.get(clave(e.a)) ?? []), e]);
  const usados = new Set<Trozo>();
  const out: Trozo[][] = [];
  for (const primero of trozos) {
    if (usados.has(primero)) continue;
    const vuelta: Trozo[] = [];
    let e: Trozo | undefined = primero;
    while (e && !usados.has(e)) {
      usados.add(e);
      vuelta.push(e);
      const ant: Trozo = e;
      const rumbo = Math.atan2(ant.b[1] - ant.a[1], ant.b[0] - ant.a[0]);
      // En pantalla la y crece hacia abajo: lo de dentro queda a la izquierda del que lo recorre con
      // el ángulo creciendo, y «cuanto puede» es el mayor giro.
      const giro = (x: Trozo): number => {
        const g = Math.atan2(x.b[1] - x.a[1], x.b[0] - x.a[0]) - rumbo;
        return g <= -Math.PI ? g + 2 * Math.PI : g > Math.PI ? g - 2 * Math.PI : g;
      };
      e = (salen.get(clave(ant.b)) ?? [])
        .filter((x) => !usados.has(x))
        .reduce<Trozo | undefined>((m, x) => (m && giro(m) >= giro(x) ? m : x), undefined);
    }
    if (vuelta.length > 2 && seVe(vuelta)) out.push(vuelta);
  }
  return out;
}

const area = (c: readonly Trozo[]): number =>
  c.reduce((n, { a, b }) => n + (a[0] * b[1] - b[0] * a[1]) / 2, 0);

const seVe = (c: readonly Trozo[]): boolean =>
  Math.abs(area(c)) >
  ESTRECHO * c.reduce((n, { a, b }) => n + Math.hypot(b[0] - a[0], b[1] - a[1]), 0);

const num = (v: number): string => String(Math.round(v * 1000) / 1000 || 0);

/** Un contorno como trazado: las cuerdas seguidas de una curva vuelven a ser una, y los trozos en
 *  línea recta, un lado. */
function trazadoDe(vuelta: readonly Trozo[]): string {
  const sigue = (a: Trozo, b: Trozo): boolean => {
    if (a.curva || b.curva)
      return a.curva === b.curva && Math.abs(a.t - b.s) < 1e-6 && a.t > a.s === b.t > b.s;
    const c = cruz(a.a, a.b, b.b);
    const l = Math.hypot(b.b[0] - a.a[0], b.b[1] - a.a[1]);
    return (
      Math.abs(c) <= 2 * REJILLA * l &&
      (a.b[0] - a.a[0]) * (b.b[0] - b.a[0]) + (a.b[1] - a.a[1]) * (b.b[1] - b.a[1]) > 0
    );
  };
  const n = vuelta.length;
  const corte = vuelta.findIndex((e, i) => !sigue(vuelta[(i + n - 1) % n]!, e));
  const orden = corte > 0 ? [...vuelta.slice(corte), ...vuelta.slice(0, corte)] : vuelta;
  const lados: Trozo[] = [];
  for (const e of orden) {
    const u = lados.at(-1);
    if (u && sigue(u, e)) lados[lados.length - 1] = { ...u, b: e.b, t: e.t };
    else lados.push(e);
  }
  const p = (x: Punto): string => `${num(x[0])} ${num(x[1])}`;
  const out = [`M ${p(lados[0]!.a)}`];
  lados.forEach((e, i) => {
    if (e.curva) {
      const [d0, d1] = [derivada(e.curva, e.s), derivada(e.curva, e.t)];
      const k = (e.t - e.s) / 3;
      out.push(
        `C ${p([e.a[0] + k * d0[0], e.a[1] + k * d0[1]])} ${p([e.b[0] - k * d1[0], e.b[1] - k * d1[1]])} ${p(e.b)}`,
      );
    } else if (i < lados.length - 1) out.push(`L ${p(e.b)}`);
  });
  return `${out.join(' ')} Z`;
}

/** Combina las formas, que son sus trazados en px. La primera es de la que se resta. Da uno solo,
 *  o varios al fragmentar; ninguno si no queda nada. */
export function combinar(op: Combinacion, formas: readonly string[]): string[] {
  const bordes = formas.map(trozosDe);
  const unicos = new Map<string, Trozo>();
  for (const e of partir(bordes.flat())) {
    const [a, b] = [clave(e.a), clave(e.b)];
    const k = a < b ? `${a} ${b}` : `${b} ${a}`;
    if (!unicos.has(k)) unicos.set(k, e);
  }
  // Qué formas hay a cada lado de cada trozo, un bit por forma.
  const lados = [...unicos.values()].map((e) => {
    const [dx, dy] = [e.b[0] - e.a[0], e.b[1] - e.a[1]];
    const l = AL_LADO / Math.hypot(dx, dy);
    const [mx, my] = [(e.a[0] + e.b[0]) / 2, (e.a[1] + e.b[1]) / 2];
    const que = (x: number, y: number): string =>
      bordes.map((borde) => (dentro([x, y], borde) ? '1' : '0')).join('');
    return { e, izq: que(mx - dy * l, my + dx * l), der: que(mx + dy * l, my - dx * l) };
  });
  const deEl = (queda: (dentroDe: string) => boolean): Trozo[][] =>
    contornos(
      lados.flatMap(({ e, izq, der }) =>
        queda(izq) === queda(der) ? [] : [queda(izq) ? e : alReves(e)],
      ),
    );
  if (op === 'fragment') {
    const clases = [...new Set(lados.flatMap((x) => [x.izq, x.der]))]
      .filter((c) => c.includes('1'))
      .sort();
    return clases.flatMap((c) => piezas(deEl((x) => x === c)));
  }
  const queda = {
    union: (x: string) => x.includes('1'),
    combine: (x: string) => x.split('1').length % 2 === 0,
    intersect: (x: string) => !x.includes('0'),
    subtract: (x: string) => x.startsWith('1') && !x.includes('1', 1),
  }[op];
  const cs = deEl(queda);
  return cs.length ? [cs.map(trazadoDe).join(' ')] : [];
}

/** Cada contorno de fuera con los huecos que lleva dentro. */
function piezas(cs: readonly Trozo[][]): string[] {
  const fuera = cs.filter((c) => area(c) > 0);
  const huecos = cs.filter((c) => area(c) <= 0);
  return fuera.map((c) =>
    [
      c,
      ...huecos.filter((h) =>
        dentro([(h[0]!.a[0] + h[0]!.b[0]) / 2, (h[0]!.a[1] + h[0]!.b[1]) / 2], c),
      ),
    ]
      .map(trazadoDe)
      .join(' '),
  );
}

/** De un trazado en px a una forma libre (trazadoForma.ts) y la caja que la deja donde está, si su borde
 *  la mete `e` px hacia dentro. */
export function formaDeTrazado(
  d: string,
  e = 0,
): { forma: FormaLibre; x: number; y: number; w: number; h: number } {
  const ps = trozosDe(d).map((t) => t.a);
  const [x0, y0] = [Math.min(...ps.map((p) => p[0])), Math.min(...ps.map((p) => p[1]))];
  const [w, h] = [Math.max(...ps.map((p) => p[0])) - x0, Math.max(...ps.map((p) => p[1])) - y0];
  const parte = (v: number): string => String(Math.round(v * 1e5) / 1e5 || 0);
  const forma = conPuntos(
    d,
    (x, y) => `${parte((x - x0) / w)} ${parte((y - y0) / h)}`,
  ) as FormaLibre;
  const m = INSET + e;
  return { forma, x: x0 - m, y: y0 - m, w: w + 2 * m, h: h + 2 * m };
}

/** El trazado con cada punto pasado por `f`. */
export function conPuntos(d: string, f: (x: number, y: number) => string): string {
  const t = d.split(' ');
  const out: string[] = [];
  for (let i = 0; i < t.length;)
    if (/[A-Z]/.test(t[i]!)) out.push(t[i++]!);
    else out.push(f(Number(t[i++]), Number(t[i++])));
  return out.join(' ');
}
