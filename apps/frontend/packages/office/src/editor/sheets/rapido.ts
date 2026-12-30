/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * RELLENO RÁPIDO: escribes uno o dos ejemplos junto a unos datos y el resto de la columna se
 * rellena con el mismo patrón («Ana García» → «A. García»). Sin modelo ni red: se busca la
 * receta más barata —trozos de las columnas de al lado y texto fijo— que da TODOS los
 * ejemplos, y se aplica a las demás filas. Puro. La app nativa hace lo mismo
 * (`apps/nucleo/formula/analisis/rapido.go`), con los mismos vectores
 * (`analisis/testdata/rapido.json`).
 */
import { plegar } from '@sytue/i18n';
import type { RangeRect } from './format';

/** Una fila de la tabla: lo que hay al lado y lo ya escrito ('' = por rellenar). */
export interface FilaRapida {
  origen: readonly string[];
  ejemplo: string;
}

/** La zona de datos en la que está una celda: crece mientras haya algo pegado a ella. */
export function zonaDeDatos(
  hay: (c: number, r: number) => boolean,
  c: number,
  r: number,
): RangeRect {
  const z = { c1: c, r1: r, c2: c, r2: r };
  const enFila = (f: number): boolean => {
    if (f < 0) return false;
    for (let i = Math.max(0, z.c1 - 1); i <= z.c2 + 1; i++) if (hay(i, f)) return true;
    return false;
  };
  const enColumna = (k: number): boolean => {
    if (k < 0) return false;
    for (let i = Math.max(0, z.r1 - 1); i <= z.r2 + 1; i++) if (hay(k, i)) return true;
    return false;
  };
  for (let antes = ''; antes !== `${z.c1},${z.r1},${z.c2},${z.r2}`;) {
    antes = `${z.c1},${z.r1},${z.c2},${z.r2}`;
    while (enColumna(z.c1 - 1)) z.c1--;
    while (enColumna(z.c2 + 1)) z.c2++;
    while (enFila(z.r1 - 1)) z.r1--;
    while (enFila(z.r2 + 1)) z.r2++;
  }
  return z;
}

/** Las columnas de la zona de las que se saca el patrón: las más cercanas a `col`. */
export const columnasDeOrigen = (z: RangeRect, col: number): number[] =>
  Array.from({ length: z.c2 - z.c1 + 1 }, (_, i) => z.c1 + i)
    .filter((c) => c !== col)
    .sort((a, b) => Math.abs(a - col) - Math.abs(b - col))
    .slice(0, MAX_COLUMNAS)
    .sort((a, b) => a - b);

/** Hasta dónde se busca: más ejemplos o textos más largos no aclaran el patrón. */
const MAX_EJEMPLOS = 8;
const MAX_COLUMNAS = 12;
const MAX_LARGO = 200;
const MAX_CORTE = 8;
const MAX_DESDE = 16;

/** Un trozo de una columna: el `n`-ésimo (negativo, desde el final) al partirla de un modo;
 *  con `largo`, solo esas letras desde la `desde` (negativo, desde el final); y quizá con otra
 *  caja. */
interface Trozo {
  col: number;
  modo: number;
  n: number;
  desde: number;
  largo: number;
  caja: number;
}
type Pieza = Trozo | string;

const PALABRA = /[\p{L}\p{M}\p{N}]+/gu;
const LETRAS = /[\p{L}\p{M}]+/gu;
const CIFRAS = /[0-9]+/g;
const ALFANUMERICO = /[\p{L}\p{N}]/u;
const SEPARADORES = [',', ';', ':', '@', '-', '/', '.', '_', '|', '('];
/** Lo que cuesta cada modo de partir: el texto entero, por espacios, por palabras, por cifras,
 *  por letras y por cada separador. */
const COSTE_MODO = [100, 105, 110, 130, 140, ...SEPARADORES.map(() => 120)];
/** Tal cual, Con mayúscula inicial, MAYÚSCULAS, minúsculas y minusculas sin tildes (las de un
 *  correo). */
const COSTE_CAJA = [0, 20, 25, 25, 35];

function partir(texto: string, modo: number): string[] {
  const t = texto.trim();
  if (t === '') return [];
  if (modo === 0) return [t];
  if (modo === 1) return t.split(/\s+/);
  if (modo === 2) return t.match(PALABRA) ?? [];
  if (modo === 3) return t.match(CIFRAS) ?? [];
  if (modo === 4) return t.match(LETRAS) ?? [];
  const sep = SEPARADORES[modo - 5]!;
  if (!t.includes(sep)) return [];
  return (sep === '(' ? t.split(/[()]/) : t.split(sep)).map((x) => x.trim());
}

const enCaja = (t: string, caja: number): string => {
  if (caja === 2) return t.toUpperCase();
  if (caja === 3) return t.toLowerCase();
  if (caja === 4) return plegar(t);
  if (caja === 0) return t;
  const [primera = '', ...resto] = Array.from(t.toLowerCase());
  return primera.toUpperCase() + resto.join('');
};

/** Lo que da el trozo de esas `partes` (lo que sale de `partir`); '' si no lo tienen. */
function valorDe(p: Trozo, partes: readonly string[]): string {
  let t = partes[p.n < 0 ? partes.length + p.n : p.n] ?? '';
  if (p.largo > 0) {
    const letras = Array.from(t);
    const i = p.desde < 0 ? letras.length + p.desde : p.desde;
    if (i < 0 || i + p.largo > letras.length) return '';
    t = letras.slice(i, i + p.largo).join('');
  }
  return enCaja(t, p.caja);
}

/** Una inicial cuesta menos que el principio, este menos que el final, y todos menos que el
 *  medio de una palabra. */
const costeDeCorte = (p: Trozo): number => {
  if (p.largo === 0) return 0;
  if (p.desde === 0) return p.largo === 1 ? 60 : 90 + 5 * p.largo;
  return p.desde < 0 ? 100 + 5 * p.largo : 130 + 5 * p.largo + 2 * p.desde;
};

const costeDe = (p: Trozo): number =>
  COSTE_MODO[p.modo]! +
  COSTE_CAJA[p.caja]! +
  3 * p.col +
  (p.n < 0 ? 5 - 10 * p.n : 10 * p.n) +
  costeDeCorte(p);

const costeFijo = (t: string): number => {
  const n = Array.from(t).length;
  return ALFANUMERICO.test(t) ? 200 + 100 * n : 40 + 10 * n;
};

interface Candidato {
  pieza: Trozo;
  valores: string[];
  coste: number;
}

/** Los trozos que salen en todos los ejemplos; de los que dan lo mismo, el más barato. */
function candidatos(ejemplos: readonly FilaRapida[]): Candidato[] {
  const vistos = new Map<string, Candidato>();
  const probar = (pieza: Trozo, partes: readonly string[][]): void => {
    const valores: string[] = [];
    for (const [i, e] of ejemplos.entries()) {
      const v = valorDe(pieza, partes[i]!);
      if (v === '' || !e.ejemplo.includes(v)) return;
      valores.push(v);
    }
    const clave = valores.join('\u0001');
    const coste = costeDe(pieza);
    const antes = vistos.get(clave);
    if (!antes || coste < antes.coste) vistos.set(clave, { pieza, valores, coste });
  };
  const columnas = Math.min(ejemplos[0]!.origen.length, MAX_COLUMNAS);
  for (let col = 0; col < columnas; col++) {
    for (let modo = 0; modo < COSTE_MODO.length; modo++) {
      const partes = ejemplos.map((e) => partir(e.origen[col] ?? '', modo));
      const cuantos = partes[0]!.length;
      for (let i = 0; i < cuantos * 2 && i < 40; i++) {
        const n = i < cuantos ? i : cuantos - i - 1;
        for (let caja = 0; caja < COSTE_CAJA.length; caja++) {
          probar({ col, modo, n, desde: 0, largo: 0, caja }, partes);
          if (modo > 3) continue;
          for (let largo = 1; largo <= MAX_CORTE; largo++) {
            probar({ col, modo, n, desde: -largo, largo, caja }, partes);
            // El medio de una palabra, solo tal cual: son muchos.
            const hasta = caja === 0 ? MAX_DESDE : 1;
            for (let desde = 0; desde < hasta; desde++)
              probar({ col, modo, n, desde, largo, caja }, partes);
          }
        }
      }
    }
  }
  return [...vistos.values()];
}

/** La receta más barata que escribe todos los ejemplos; null si no hay ninguna de fiar. */
function buscar(ejemplos: readonly FilaRapida[]): Pieza[] | null {
  if (ejemplos.some((e) => e.ejemplo.length > MAX_LARGO)) return null;
  const trozos = candidatos(ejemplos);
  if (trozos.length === 0) return null;
  interface Estado {
    pos: number[];
    coste: number;
    de: Estado | null;
    pieza: Pieza;
    hecho: boolean;
  }
  const inicio: Estado = {
    pos: ejemplos.map(() => 0),
    coste: 0,
    de: null,
    pieza: '',
    hecho: false,
  };
  const estados = new Map<string, Estado>([[inicio.pos.join(), inicio]]);
  const llegar = (de: Estado, avance: readonly number[], pieza: Pieza, coste: number): void => {
    const pos = de.pos.map((p, i) => p + avance[i]!);
    const clave = pos.join();
    const antes = estados.get(clave);
    if (antes && antes.coste <= de.coste + coste) return;
    estados.set(clave, { pos, coste: de.coste + coste, de, pieza, hecho: false });
  };
  for (;;) {
    let e: Estado | null = null;
    for (const x of estados.values()) if (!x.hecho && (!e || x.coste < e.coste)) e = x;
    if (!e) return null;
    const actual = e;
    actual.hecho = true;
    if (ejemplos.every((x, i) => actual.pos[i] === x.ejemplo.length)) {
      const receta: Pieza[] = [];
      for (let x: Estado = actual; x.de; x = x.de) receta.unshift(x.pieza);
      return deFiar(receta, ejemplos.length) ? receta : null;
    }
    for (const c of trozos)
      if (ejemplos.every((x, i) => x.ejemplo.startsWith(c.valores[i]!, actual.pos[i])))
        llegar(
          actual,
          c.valores.map((v) => v.length),
          c.pieza,
          c.coste,
        );
    const [primero] = ejemplos;
    let fijo = '';
    for (const letra of primero!.ejemplo.slice(actual.pos[0])) {
      fijo += letra;
      if (!ejemplos.every((x, i) => x.ejemplo.startsWith(fijo, actual.pos[i]))) break;
      llegar(
        actual,
        ejemplos.map(() => fijo.length),
        fijo,
        costeFijo(fijo),
      );
    }
  }
}

/** Con un solo ejemplo, unas letras fijas pegadas a otras sacadas de una palabra no dicen
 *  nada: «Casa» al lado de «Carlos» no es «la C de Carlos y asa». */
function deFiar(receta: readonly Pieza[], ejemplos: number): boolean {
  if (receta.every((p) => typeof p === 'string')) return false;
  if (ejemplos > 1) return true;
  const letras = (p: Pieza | undefined, final: boolean): boolean => {
    if (typeof p !== 'string') return false;
    const l = Array.from(p);
    return ALFANUMERICO.test(final ? l[l.length - 1]! : l[0]!);
  };
  return receta.every(
    (p, i) =>
      typeof p === 'string' ||
      p.largo === 0 ||
      (!letras(receta[i - 1], true) && !letras(receta[i + 1], false)),
  );
}

/**
 * Lo que va en cada fila por rellenar ('' donde ya hay algo o donde el patrón no da para
 * esa fila); null si los ejemplos no dejan ver un patrón o no queda nada que rellenar. La
 * primera fila puede ser la cabecera de la tabla: si con ella no hay patrón, no cuenta.
 */
export function rellenoRapido(filas: readonly FilaRapida[]): string[] | null {
  const ejemplos = filas.filter((f) => f.ejemplo !== '').slice(0, MAX_EJEMPLOS);
  if (ejemplos.length === 0) return null;
  let receta = buscar(ejemplos);
  if (!receta && ejemplos.length > 1 && filas[0]!.ejemplo !== '')
    receta = buscar(ejemplos.slice(1));
  if (!receta) return null;
  const piezas = receta;
  const out = filas.map((f) => {
    if (f.ejemplo !== '') return '';
    const partes = piezas.map((p) =>
      typeof p === 'string' ? p : valorDe(p, partir(f.origen[p.col] ?? '', p.modo)),
    );
    return partes.includes('') ? '' : partes.join('');
  });
  return out.some((x) => x !== '') ? out : null;
}
