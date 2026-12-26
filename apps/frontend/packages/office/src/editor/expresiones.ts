/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Expresiones regulares de «Buscar y reemplazar» en Docus.
 *
 * No se usa el `RegExp` del navegador para buscar: retrocede, y `(a+)+$` sobre un párrafo
 * largo cuelga la pestaña sin forma de pararlo desde el mismo hilo. Aquí la expresión se
 * compila a un autómata (Pike) que avanza por todas las ramas a la vez: el coste es el largo
 * del texto por el de la expresión, nunca exponencial, y encima lleva tope de pasos. Es como
 * trabaja el `regexp` de Go, así que web y Fyne casan lo mismo (`docus-funciones.json`,
 * `apps/fyne/editor/docus/expresiones.go`).
 *
 * Se admite lo común a las dos: letras, `.`, `[…]`, `( )`, `(?: )`, `|`, `^`, `$`, `* + ? {n,m}`
 * con su versión perezosa, `\d \w \s` y sus contrarias, `\t`, `\p{L|Lu|Ll|N|P|S}` y `\` ante un
 * signo. Lo demás (miradas, referencias atrás, `\b`) se rechaza diciéndolo, en vez de casar
 * otra cosa. `\w` y `\s` son Unicode: «año» es una palabra.
 */

/** Por qué no se puede usar una expresión. */
export type ErrorDeExpresion = 'sintaxis' | 'noAdmitido' | 'larga';

type Clase = (c: string) => boolean;

type Orden =
  | { op: 'uno'; vale: Clase }
  | { op: 'salto'; a: number }
  | { op: 'rama'; a: number; b: number } // prefiere `a`
  | { op: 'guarda'; n: number }
  | { op: 'inicio' }
  | { op: 'fin' }
  | { op: 'casa' };

type Nodo =
  | { t: 'uno'; vale: Clase }
  | { t: 'inicio' | 'fin' }
  | { t: 'seq' | 'alt'; hijos: Nodo[] }
  | { t: 'grupo'; n: number; hijo: Nodo }
  | { t: 'rep'; hijo: Nodo; min: number; max: number; perezosa: boolean };

export interface Expresion {
  ordenes: Orden[];
  grupos: number;
}

export interface Casado {
  desde: number;
  hasta: number;
  /** Los grupos: `[0]` es todo; un grupo que no participó, cadena vacía. */
  grupos: string[];
}

export const LARGO_MAXIMO = 200;
export const REPETICION_MAXIMA = 100;
/** Órdenes de una expresión compilada: `(a{100}){100}` no llega a existir. Es el tope de Go. */
const ORDENES_MAXIMAS = 1000;
/** Pasos por búsqueda: medio segundo largo en un teléfono. */
const PASOS_MAXIMOS = 20_000_000;

/** Si el trozo puede casar sin gastar ningún carácter. */
function anulable(n: Nodo): boolean {
  switch (n.t) {
    case 'uno':
      return false;
    case 'inicio':
    case 'fin':
      return true;
    case 'seq':
      return n.hijos.every(anulable);
    case 'alt':
      return n.hijos.some(anulable);
    case 'grupo':
      return anulable(n.hijo);
    case 'rep':
      return n.min === 0 || anulable(n.hijo);
  }
}

class Fallo extends Error {
  constructor(readonly motivo: ErrorDeExpresion) {
    super(motivo);
  }
}

const esDigito: Clase = (c) => c >= '0' && c <= '9';
const esPalabra: Clase = (c) => /^[\p{L}\p{N}_]$/u.test(c);
const esEspacio: Clase = (c) => /^[\t\n\f\r \u00a0\u2000-\u200a\u202f\u3000]$/.test(c);
const no =
  (f: Clase): Clase =>
  (c) =>
    !f(c);
const PROPIEDADES: Record<string, Clase> = {
  L: (c) => /^\p{L}$/u.test(c),
  Lu: (c) => /^\p{Lu}$/u.test(c),
  Ll: (c) => /^\p{Ll}$/u.test(c),
  N: (c) => /^\p{N}$/u.test(c),
  P: (c) => /^\p{P}$/u.test(c),
  S: (c) => /^\p{S}$/u.test(c),
};
const ESCAPES: Record<string, Clase> = {
  d: esDigito,
  D: no(esDigito),
  w: esPalabra,
  W: no(esPalabra),
  s: esEspacio,
  S: no(esEspacio),
};
const SIGNO = /^[!-/:-@[-`{-~]$/;

/** Compila la expresión, o dice por qué no se puede. */
export function compilarExpresion(
  patron: string,
  distinguir = false,
): Expresion | { error: ErrorDeExpresion } {
  const cs = Array.from(patron);
  if (cs.length === 0) return { error: 'sintaxis' };
  if (cs.length > LARGO_MAXIMO) return { error: 'larga' };
  let i = 0;
  let grupos = 0;

  /** Los caracteres de `a` a `b`. Sin distinguir, con el plegado simple de Unicode, que es el de Go. */
  const entre = (a: string, b: string): Clase => {
    const [x, y] = [a.codePointAt(0)!, b.codePointAt(0)!];
    if (distinguir) return (c) => c.codePointAt(0)! >= x && c.codePointAt(0)! <= y;
    const re = new RegExp(`^[\\u{${x.toString(16)}}-\\u{${y.toString(16)}}]$`, 'iu');
    return (c) => re.test(c);
  };
  const igual = (l: string): Clase => entre(l, l);

  const propiedad = (): Clase => {
    const m = /^\{(\w+)\}/.exec(cs.slice(i, i + 4).join(''));
    const f = m && PROPIEDADES[m[1]!];
    if (!f) throw new Fallo('noAdmitido');
    i += m[0].length;
    return f;
  };

  /** Lo que sigue a una barra: una clase o un carácter literal. */
  const escape = (): Clase | string => {
    const c = cs[i++];
    if (c === undefined) throw new Fallo('sintaxis');
    if (ESCAPES[c]) return ESCAPES[c];
    if (c === 't') return '\t';
    if (c === 'p') return propiedad();
    if (c === 'P') return no(propiedad());
    if (SIGNO.test(c)) return c;
    throw new Fallo('noAdmitido');
  };

  const clase = (): Clase => {
    const negada = cs[i] === '^';
    if (negada) i++;
    const partes: Clase[] = [];
    const uno = (): Clase | string => {
      const c = cs[i++];
      if (c === undefined) throw new Fallo('sintaxis');
      return c === '\\' ? escape() : c;
    };
    while (cs[i] !== ']') {
      const a = uno();
      if (typeof a === 'string' && cs[i] === '-' && cs[i + 1] !== ']' && i + 1 < cs.length) {
        i++;
        const b = uno();
        if (typeof b !== 'string' || a.codePointAt(0)! > b.codePointAt(0)!)
          throw new Fallo('sintaxis');
        partes.push(entre(a, b));
      } else partes.push(typeof a === 'string' ? igual(a) : a);
    }
    i++;
    if (partes.length === 0) throw new Fallo('sintaxis');
    const alguna: Clase = (c) => partes.some((f) => f(c));
    return negada ? no(alguna) : alguna;
  };

  const alternativa = (): Nodo => {
    const ramas = [secuencia()];
    while (cs[i] === '|') {
      i++;
      ramas.push(secuencia());
    }
    return ramas.length === 1 ? ramas[0]! : { t: 'alt', hijos: ramas };
  };

  const secuencia = (): Nodo => {
    const hijos: Nodo[] = [];
    while (i < cs.length && cs[i] !== '|' && cs[i] !== ')') {
      const n = atomo();
      hijos.push(repeticion(n));
    }
    return { t: 'seq', hijos };
  };

  const atomo = (): Nodo => {
    const c = cs[i++]!;
    switch (c) {
      case '.':
        return { t: 'uno', vale: (x) => x !== '\n' };
      case '^':
        return { t: 'inicio' };
      case '$':
        return { t: 'fin' };
      case '*':
      case '+':
      case '?':
        throw new Fallo('sintaxis');
      case '[':
        return { t: 'uno', vale: clase() };
      case '\\': {
        const e = escape();
        return { t: 'uno', vale: typeof e === 'string' ? igual(e) : e };
      }
      case '(': {
        let n = 0;
        if (cs[i] === '?') {
          if (cs[i + 1] !== ':') throw new Fallo('noAdmitido');
          i += 2;
        } else n = ++grupos;
        const hijo = alternativa();
        if (cs[i] !== ')') throw new Fallo('sintaxis');
        i++;
        return n ? { t: 'grupo', n, hijo } : hijo;
      }
      default:
        return { t: 'uno', vale: igual(c) };
    }
  };

  /** Cuántas veces: `null` si lo que sigue no es una repetición. */
  const veces = (): [number, number] | null => {
    const c = cs[i];
    if (c === '*' || c === '+' || c === '?') {
      i++;
      return c === '*' ? [0, Infinity] : c === '+' ? [1, Infinity] : [0, 1];
    }
    // Una llave que no es `{n}`, `{n,}` ni `{n,m}` es una llave.
    const m = c === '{' && /^\{(\d+)(?:(,)(\d*))?\}/.exec(cs.slice(i, i + 24).join(''));
    if (!m) return null;
    i += m[0].length;
    const min = Number(m[1]);
    const max = m[2] === undefined ? min : m[3] ? Number(m[3]) : Infinity;
    if (max < min) throw new Fallo('sintaxis');
    if (min > REPETICION_MAXIMA || (max !== Infinity && max > REPETICION_MAXIMA))
      throw new Fallo('larga');
    return [min, max];
  };

  const repeticion = (hijo: Nodo): Nodo => {
    const v = veces();
    if (!v) return hijo;
    if (hijo.t === 'inicio' || hijo.t === 'fin') throw new Fallo('sintaxis');
    const perezosa = cs[i] === '?';
    if (perezosa) i++;
    if (veces()) throw new Fallo('sintaxis'); // `a**`, `a++`
    return { t: 'rep', hijo, min: v[0], max: v[1], perezosa };
  };

  const ordenes: Orden[] = [];
  const emitir = (o: Orden): number => {
    if (ordenes.length >= ORDENES_MAXIMAS) throw new Fallo('larga');
    return ordenes.push(o) - 1;
  };
  const generar = (n: Nodo): void => {
    switch (n.t) {
      case 'uno':
        emitir({ op: 'uno', vale: n.vale });
        break;
      case 'inicio':
      case 'fin':
        emitir({ op: n.t });
        break;
      case 'seq':
        n.hijos.forEach(generar);
        break;
      case 'grupo':
        emitir({ op: 'guarda', n: n.n * 2 });
        generar(n.hijo);
        emitir({ op: 'guarda', n: n.n * 2 + 1 });
        break;
      case 'alt': {
        const salidas: number[] = [];
        n.hijos.forEach((h, k) => {
          const ultima = k === n.hijos.length - 1;
          const r = ultima ? -1 : emitir({ op: 'rama', a: ordenes.length + 1, b: 0 });
          generar(h);
          if (ultima) return;
          salidas.push(emitir({ op: 'salto', a: 0 }));
          (ordenes[r] as { b: number }).b = ordenes.length;
        });
        for (const s of salidas) (ordenes[s] as { a: number }).a = ordenes.length;
        break;
      }
      case 'rep': {
        const rama = (): number => emitir({ op: 'rama', a: 0, b: 0 });
        // Codiciosa: dentro antes que fuera; perezosa, al revés.
        const fijar = (r: number, dentro: number, fuera: number): void => {
          const o = ordenes[r] as { a: number; b: number };
          [o.a, o.b] = n.perezosa ? [fuera, dentro] : [dentro, fuera];
        };
        if (n.max === Infinity) {
          // `x*` es un bucle, salvo si `x` puede casar en vacío, que es `(x+)?`. Los grupos de
          // `(a*)*` dependen de cuál de las dos se escriba, y así las escribe Go.
          const bucle = n.min === 0 && !anulable(n.hijo);
          const fuera = n.min === 0 ? rama() : -1;
          for (let k = 1; k < n.min; k++) generar(n.hijo);
          const vuelta = ordenes.length;
          generar(n.hijo);
          if (bucle) {
            emitir({ op: 'salto', a: fuera });
            fijar(fuera, fuera + 1, ordenes.length);
            break;
          }
          const r = rama();
          fijar(r, vuelta, r + 1);
          if (fuera >= 0) fijar(fuera, fuera + 1, r + 1);
        } else {
          for (let k = 0; k < n.min; k++) generar(n.hijo);
          const rs: number[] = [];
          for (let k = n.min; k < n.max; k++) {
            rs.push(rama());
            generar(n.hijo);
          }
          for (const r of rs) fijar(r, r + 1, ordenes.length);
        }
      }
    }
  };

  try {
    const arbol = alternativa();
    if (i < cs.length) throw new Fallo('sintaxis'); // un `)` de más
    generar(arbol);
    emitir({ op: 'casa' });
    return { ordenes, grupos };
  } catch (e) {
    if (e instanceof Fallo) return { error: e.motivo };
    throw e;
  }
}

/** El presupuesto de una búsqueda entera, que recorre muchos párrafos. */
export interface Presupuesto {
  pasos: number;
}
export const presupuesto = (): Presupuesto => ({ pasos: PASOS_MAXIMOS });

/**
 * Lo que casa en `texto`, de izquierda a derecha y sin solaparse; lo vacío no cuenta. Para
 * al llegar a `tope` o al agotar el presupuesto.
 */
export function casarExpresion(
  ex: Expresion,
  texto: string,
  tope: number,
  gasto: Presupuesto = presupuesto(),
): Casado[] {
  const out: Casado[] = [];
  let desde = 0;
  while (desde <= texto.length && out.length < tope && gasto.pasos > 0) {
    const g = primera(ex, texto, desde, gasto);
    if (!g) break;
    const [a, b] = [g[0]!, g[1]!];
    if (b > a) {
      const grupos: string[] = [];
      for (let k = 0; k <= ex.grupos; k++) {
        const [x, y] = [g[k * 2], g[k * 2 + 1]];
        grupos.push(x === undefined || y === undefined ? '' : texto.slice(x, y));
      }
      out.push({ desde: a, hasta: b, grupos });
      desde = b;
    } else desde = b + (texto.codePointAt(b)! > 0xffff ? 2 : 1);
  }
  return out;
}

interface Hilo {
  pc: number;
  g: (number | undefined)[];
}

/** La primera coincidencia desde `desde`, con la prioridad de la izquierda (como Perl y Go). */
function primera(
  ex: Expresion,
  texto: string,
  desde: number,
  gasto: Presupuesto,
): (number | undefined)[] | null {
  let hilos: Hilo[] = [];
  let mejor: (number | undefined)[] | null = null;
  const visto = new Int32Array(ex.ordenes.length).fill(-1);
  const anadir = (lista: Hilo[], pc: number, en: number, g: (number | undefined)[]): void => {
    if (visto[pc] === en) return;
    visto[pc] = en;
    gasto.pasos--;
    const o = ex.ordenes[pc]!;
    switch (o.op) {
      case 'salto':
        return anadir(lista, o.a, en, g);
      case 'rama':
        anadir(lista, o.a, en, g);
        return anadir(lista, o.b, en, g);
      case 'guarda': {
        const h = g.slice();
        h[o.n] = en;
        return anadir(lista, pc + 1, en, h);
      }
      case 'inicio':
        return en === 0 ? anadir(lista, pc + 1, en, g) : undefined;
      case 'fin':
        return en === texto.length ? anadir(lista, pc + 1, en, g) : undefined;
      default:
        lista.push({ pc, g });
    }
  };
  for (let en = desde; ;) {
    if (!mejor) anadir(hilos, 0, en, [en]);
    if (hilos.length === 0) {
      if (mejor || en >= texto.length) return mejor;
    }
    if (gasto.pasos <= 0) return mejor;
    const c = en < texto.length ? String.fromCodePoint(texto.codePointAt(en)!) : '';
    const sig = en + (c.length || 1);
    const nuevos: Hilo[] = [];
    for (const h of hilos) {
      const o = ex.ordenes[h.pc]!;
      gasto.pasos--;
      if (o.op === 'casa') {
        mejor = h.g.slice();
        mejor[1] = en;
        break; // los de detrás tienen menos prioridad
      }
      if (o.op === 'uno' && c !== '' && o.vale(c)) anadir(nuevos, h.pc + 1, sig, h.g);
    }
    if (c === '') return mejor;
    hilos = nuevos;
    en = sig;
  }
}

/** El texto que sustituye a una coincidencia: `$1`…`$9` son sus grupos, `$0` y `$&` todo, `$$` un `$`. */
export function sustitutoDe(c: Casado, plantilla: string): string {
  return plantilla.replace(/\$([$&0-9])/g, (_, k: string) =>
    k === '$' ? '$' : k === '&' ? c.grupos[0]! : (c.grupos[Number(k)] ?? ''),
  );
}
