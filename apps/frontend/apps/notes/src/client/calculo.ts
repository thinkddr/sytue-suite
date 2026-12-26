/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * CALCULAR AL ESCRIBIR «=»: «12*3=» se completa con su resultado. Aquí solo está la
 * cuenta, sin DOM; quién lo pone detrás del cursor es el editor (`RichText.tsx`).
 *
 * Es el mismo cálculo que `apps/fyne/apps/notes/calculo.go`, y los dos leen los casos de
 * `testdata/calculo.json`. Ante la duda no se calcula: una fecha con un número detrás es
 * peor que un «=» a solas.
 */
import { numeroDe } from './tabla-datos.js';

/** Un número con sus miles («1.234,50», «1 234») o sin ellos. Lo que valga lo dice `numeroDe`. */
const NUMERO = /\d{1,3}(?:[ \u00a0\u202f'’]\d{3})+(?!\d)(?:[.,]\d+)?|\d+(?:[.,]\d+)*/y;
/** Una fecha suelta: con el año a un lado, sus guiones y sus barras no son una operación. */
const FECHA = /(?:^|[\s(])(?:\d{4}([-/])\d{1,2}\1\d{1,2}|\d{1,2}([-/])\d{1,2}\2\d{4})(?=[\s)]|$)/;

/** Lo que acaba así pide lo que viene detrás: es una operación a medias, no el principio de otra. */
const A_MEDIAS = /[+*/^×÷(−-]$/;

/** Las significativas: las que esconden el 0,30000000000000004. Un entero largo lleva todas. */
const CIFRAS = 12;
const TOPE = 1e15;
const MINIMO = 1e-6;

type Ficha = { v: number } | { op: string; pegada: boolean };

/** El primer separador de decimales que lleva escrito un número, o ''. */
function separadorDe(texto: string): '.' | ',' {
  return texto.lastIndexOf('.') > texto.lastIndexOf(',') ? '.' : ',';
}

function fichasDe(s: string, decimal: string): { fichas: Ficha[]; sep: string | null } | null {
  const fichas: Ficha[] = [];
  let sep: string | null = null;
  for (let i = 0; i < s.length;) {
    if (/\s/.test(s[i]!)) {
      i++;
      continue;
    }
    NUMERO.lastIndex = i;
    const m = NUMERO.exec(s);
    if (m) {
      const n = numeroDe(m[0], decimal);
      if (!n) return null;
      if (n.decimales > 0) sep ??= separadorDe(m[0]);
      fichas.push({ v: n.n });
      i += m[0].length;
      continue;
    }
    const op = { '×': '*', '÷': '/', '−': '-' }[s[i]!] ?? s[i]!;
    if (!'+-*/^%()'.includes(op)) return null;
    fichas.push({ op, pegada: i + 1 < s.length && !/\s/.test(s[i + 1]!) });
    i++;
  }
  return { fichas, sep };
}

/** El valor de una operación entera, o null si no lo es (o no lleva ningún operador). */
function evaluar(fichas: readonly Ficha[]): number | null {
  let i = 0;
  let operadores = 0;
  const es = (...ops: string[]) => {
    const f = fichas[i];
    return f && 'op' in f && ops.includes(f.op) ? f.op : null;
  };
  // `pct`: es un tanto por ciento a solas, y sumarlo es sumar esa parte de lo de delante.
  interface Valor {
    v: number;
    pct: boolean;
  }
  const primario = (): Valor | null => {
    const f = fichas[i];
    let v: number;
    if (f && 'v' in f) {
      i++;
      v = f.v;
    } else if (es('(')) {
      i++;
      const dentro = suma();
      if (!dentro || !es(')')) return null;
      i++;
      v = dentro.v;
    } else return null;
    if (!es('%')) return { v, pct: false };
    i++;
    return { v: v / 100, pct: true };
  };
  const potencia = (): Valor | null => {
    const base = primario();
    if (!base || !es('^')) return base;
    i++;
    operadores++;
    const exp = conSigno();
    return exp && { v: base.v ** exp.v, pct: false };
  };
  const conSigno = (): Valor | null => {
    const f = fichas[i];
    if (f && 'op' in f && (f.op === '-' || f.op === '+')) {
      // El signo va pegado a su número: «- 3 + 2» empieza por la raya de una lista.
      if (!f.pegada) return null;
      i++;
      const x = potencia();
      return x && { v: f.op === '-' ? -x.v : x.v, pct: x.pct };
    }
    return potencia();
  };
  const producto = (): Valor | null => {
    let a = conSigno();
    for (let op = es('*', '/'); a && op; op = es('*', '/')) {
      i++;
      operadores++;
      const b = conSigno();
      if (!b || (op === '/' && b.v === 0)) return null;
      a = { v: op === '*' ? a.v * b.v : a.v / b.v, pct: false };
    }
    return a;
  };
  const suma = (): Valor | null => {
    let a = producto();
    for (let op = es('+', '-'); a && op; op = es('+', '-')) {
      i++;
      operadores++;
      const b = producto();
      if (!b) return null;
      const parte = b.pct ? a.v * b.v : b.v;
      a = { v: op === '+' ? a.v + parte : a.v - parte, pct: false };
    }
    return a;
  };
  const r = suma();
  return r && i === fichas.length && operadores > 0 && Number.isFinite(r.v) ? r.v : null;
}

/** Cuántas cifras tiene la parte entera. Por encima del tope da igual: no se escribe. */
function enteras(v: number): number {
  return Math.min(String(Math.trunc(Math.abs(v))).length, 17);
}

/**
 * Lo que se pone detrás del «=» recién tecleado, o null si delante no hay una operación.
 * `antes` es el texto del bloque hasta el «=»; `decimal`, el separador del idioma. La
 * operación empieza el bloque o va detrás de un espacio, y es la más larga que se entienda.
 */
export function calcular(antes: string, decimal: string): string | null {
  const texto = antes.trimEnd();
  for (let i = 0; i < texto.length; i++) {
    if (/\s/.test(texto[i]!) || (i > 0 && !/\s/.test(texto[i - 1]!))) continue;
    const trozo = texto.slice(i);
    const leido = fichasDe(trozo, decimal);
    const v = leido && evaluar(leido.fichas);
    if (!leido || v === null) continue;
    if (FECHA.test(trozo)) return null;
    // «x * 3 + 4»: 7 no es lo que vale. Un guion a solas delante es la raya de una lista.
    const delante = texto.slice(0, i).trim();
    if (delante.length > 1 && A_MEDIAS.test(delante)) return null;
    const n = Number(v.toPrecision(Math.max(CIFRAS, enteras(v))));
    if (Math.abs(n) >= TOPE || (n !== 0 && Math.abs(n) < MINIMO)) return null;
    // `|| 0`: un cero negativo se escribiría «-0» en Go y «0» aquí.
    return `${antes.length > texto.length ? ' ' : ''}${String(n || 0).replace('.', leido.sep ?? decimal)}`;
  }
  return null;
}
