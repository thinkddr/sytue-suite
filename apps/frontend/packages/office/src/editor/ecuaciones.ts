/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las ecuaciones de los documentos (sin DOM). Una ecuación ES su texto en LaTeX corriente, que es lo
 * que guarda el documento; de él sale el árbol (`leer`) y, del árbol, el MathML que pinta el navegador
 * y cómo se lee en una línea.
 *
 * Gemelo de apps/nucleo/office/ecuacion, que además lo lleva a los ficheros y lo maqueta en la app
 * nativa: la misma tabla (`ecuaciones.json`, la publica scripts/sync-office-catalog.sh) y los mismos
 * vectores (test/vectores/docus-ecuaciones.json).
 */
import datos from './ecuaciones.json';
import { escapeHtml } from './mailmerge';

type Tipo =
  | 'fila' // hijos, uno tras otro
  | 'id' // una letra o un símbolo; con recta, un nombre sin inclinar
  | 'num'
  | 'op' // un operador, una relación, un paréntesis suelto
  | 'texto' // \text{…}
  | 'espacio' // ancho, en em
  | 'funcion' // sin, lim…
  | 'nario' // ∑, ∫…
  | 'fraccion' // [numerador, denominador]; sinRaya, un coeficiente binomial
  | 'raiz' // [radicando, índice]
  | 'indices' // [base, abajo, arriba]
  | 'grupo' // [contenido] entre texto y cierre, que crecen con él
  | 'matriz' // sus celdas por filas de cols; texto, su entorno
  | 'acento' // [base] con el acento texto
  | 'raya'; // [base] con texto «overline», «underline», «overbrace» o «underbrace»

interface Nodo {
  tipo: Tipo;
  texto: string;
  cierre?: string;
  hijos: (Nodo | null)[];
  cols?: number;
  ancho?: number;
  recta?: boolean;
  sinRaya?: boolean;
}

type Lista = readonly (readonly [string, string])[];

/** Las paletas de símbolos, con su orden de lucirse: [orden, carácter]. */
export const PALETAS = {
  griego: datos.griego as unknown as Lista,
  operadores: datos.operadores as unknown as Lista,
  relaciones: datos.relaciones as unknown as Lista,
  flechas: datos.flechas as unknown as Lista,
  simbolos: datos.simbolos as unknown as Lista,
} as const;
export type Paleta = keyof typeof PALETAS;

/** Las plantillas de los botones: [nombre, LaTeX con HUECO donde se rellena]. */
export const PLANTILLAS = datos.plantillas as unknown as Lista;
export const HUECO = '□';

const ACENTOS = datos.acentos as unknown as Lista;
const ALIAS: Readonly<Record<string, string>> = datos.alias;
const DELIMITADORES: Readonly<Record<string, string>> = datos.delimitadores;
const ENTORNOS: Readonly<Record<string, string>> = datos.entornos;

const ORDENES = new Map<string, { texto: string; tipo: Tipo }>();
const DE_QUE_ES = new Map<string, Tipo>();
for (const [lista, tipo] of [
  [PALETAS.griego, 'id'],
  [PALETAS.operadores, 'op'],
  [PALETAS.relaciones, 'op'],
  [PALETAS.flechas, 'op'],
  [PALETAS.simbolos, 'id'],
  [datos.narios as unknown as Lista, 'nario'],
] as const) {
  for (const [orden, texto] of lista) {
    ORDENES.set(orden, { texto, tipo });
    DE_QUE_ES.set(texto, tipo);
  }
}
for (const [a, de] of Object.entries(ALIAS)) ORDENES.set(a, ORDENES.get(de)!);

const esFuncion = (s: string): boolean => datos.funciones.includes(s) || datos.limites.includes(s);

/** Topes de lo que se lee: el LaTeX viene de un documento compartido. */
export const MAX_LATEX = 4000;
const MAX_HONDO = 40;

const ESPACIOS: Readonly<Record<string, number>> = {
  ',': 0.167,
  ':': 0.222,
  ';': 0.278,
  '!': -0.167,
  ' ': 0.333,
  quad: 1,
  qquad: 2,
};

const fila = (...hijos: (Nodo | null)[]): Nodo => ({ tipo: 'fila', texto: '', hijos });

/** La fila de unos nodos, o el nodo si es uno: las filas de dentro se deshacen. */
function recoger(ns: readonly (Nodo | null)[]): Nodo {
  const out = ns.flatMap((n) => (n === null ? [] : n.tipo === 'fila' ? n.hijos : [n]));
  return out.length === 1 && out[0] ? out[0] : fila(...out);
}

/** El nodo de un carácter escrito tal cual, o null si es un blanco. */
function suelto(c: string): Nodo | null {
  const s = c === '−' ? '-' : c === '*' ? '∗' : c === '·' ? '⋅' : c;
  const tipo = DE_QUE_ES.get(s);
  if (tipo) return { tipo, texto: s, hijos: [] };
  if (/^\s$/u.test(s)) return null;
  if (/^\p{Nd}$/u.test(s)) return { tipo: 'num', texto: s, hijos: [] };
  return { tipo: /^\p{L}$/u.test(s) || s === HUECO ? 'id' : 'op', texto: s, hijos: [] };
}

/* Las variantes que Unicode da a las letras: dónde empiezan las mayúsculas, las minúsculas y las
 * cifras, y las que se quedaron en su sitio de antes. */
const VARIANTES: Readonly<Record<string, readonly [string, string, string, string]>> = {
  mathbf: ['𝐀', '𝐚', '𝟎', ''],
  mathbb: ['𝔸', '𝕒', '𝟘', 'Cℂ Hℍ Nℕ Pℙ Qℚ Rℝ Zℤ'],
  mathcal: ['𝒜', '𝒶', '', 'Bℬ Eℰ Fℱ Hℋ Iℐ Lℒ Mℳ Rℛ eℯ gℊ oℴ'],
  mathfrak: ['𝔄', '𝔞', '', 'Cℭ Hℌ Iℑ Rℜ Zℨ'],
};

function enVariante(orden: string, c: string): string {
  const [mayus, minus, cifras, aparte] = VARIANTES[orden]!;
  const suya = aparte.split(' ').find((p) => p && p[0] === c);
  if (suya) return suya.slice(1);
  const desde = (base: string, primera: string): string =>
    String.fromCodePoint(base.codePointAt(0)! + c.charCodeAt(0) - primera.charCodeAt(0));
  if (c >= 'A' && c <= 'Z') return desde(mayus, 'A');
  if (c >= 'a' && c <= 'z') return desde(minus, 'a');
  if (c >= '0' && c <= '9' && cifras) return desde(cifras, '0');
  return c;
}

function enLetra(orden: string, n: Nodo | null): Nodo | null {
  if (!n) return null;
  const c: Nodo = { ...n, hijos: n.hijos.map((h) => enLetra(orden, h)) };
  if (n.tipo === 'id' || n.tipo === 'num') {
    c.texto = Array.from(n.texto)
      .map((x) => enVariante(orden, x))
      .join('');
    if (n.tipo === 'id' || c.texto !== n.texto) {
      c.tipo = 'id';
      c.recta = true;
    }
  }
  return c;
}

const CIERRAN = new Set(['', '}', '&', '\\\\', '\\right', '\\end']);
const esOrden = (c: string | undefined): boolean => c !== undefined && /^[a-zA-Z]$/.test(c);

class Lector {
  private i = 0;
  raro = '';

  constructor(private readonly r: readonly string[]) {}

  private anotar(s: string): void {
    this.raro ||= s;
  }

  /** La siguiente pieza sin cogerla: una orden («\frac»), un carácter o, al final, ''. */
  private mira(): string {
    while (this.i < this.r.length && /^\s$/u.test(this.r[this.i]!)) this.i++;
    if (this.i >= this.r.length) return '';
    if (this.r[this.i] !== '\\' || this.i + 1 >= this.r.length) return this.r[this.i]!;
    let fin = this.i + 1;
    while (esOrden(this.r[fin])) fin++;
    if (fin === this.i + 1) fin++; // «\{», «\,»
    return this.r.slice(this.i, fin).join('');
  }

  private pieza(): string {
    const p = this.mira();
    this.i += Array.from(p).length;
    return p;
  }

  private coge(p: string): boolean {
    if (this.mira() !== p) return false;
    this.pieza();
    return true;
  }

  todo(): Nodo {
    const out: (Nodo | null)[] = [];
    for (;;) {
      out.push(...this.fila(0).hijos);
      if (this.i >= this.r.length) return recoger(out);
      this.anotar(this.pieza()); // un cierre que no abre nada: se salta
    }
  }

  private fila(hondo: number): Nodo {
    const out = fila();
    while (!CIERRAN.has(this.mira())) {
      const n = this.conIndices(this.atomo(hondo), hondo);
      if (n) out.hijos.push(...(n.tipo === 'fila' ? n.hijos : [n]));
    }
    return out;
  }

  /** Le pone a un nodo los «_», «^» y «'» que lleve detrás. */
  private conIndices(base: Nodo | null, hondo: number): Nodo | null {
    let sub: Nodo | null = null;
    let sup: Nodo | null = null;
    for (;;) {
      const p = this.mira();
      if (p === '_') {
        this.pieza();
        sub = recoger([sub, this.argumento(hondo)]);
      } else if (p === '^') {
        this.pieza();
        sup = recoger([sup, this.argumento(hondo)]);
      } else if (p === "'") {
        this.pieza();
        sup = recoger([sup, { tipo: 'id', texto: '′', hijos: [] }]);
      } else {
        if (!sub && !sup) return base;
        return { tipo: 'indices', texto: '', hijos: [base ?? fila(), sub, sup] };
      }
    }
  }

  /** Lo que va entre llaves o, sin ellas, la siguiente pieza. */
  private argumento(hondo: number): Nodo {
    const p = this.mira();
    if (CIERRAN.has(p) || p === '^' || p === '_') return fila();
    if (p !== '{' && !p.startsWith('\\')) return suelto(Array.from(this.pieza())[0]!) ?? fila();
    return this.atomo(hondo + 1) ?? fila();
  }

  private atomo(hondo: number): Nodo | null {
    const p = this.pieza();
    if (hondo > MAX_HONDO) {
      this.anotar(p);
      return null;
    }
    if (p === '{') {
      const n = this.fila(hondo + 1);
      if (!this.coge('}')) this.anotar('{');
      return recoger(n.hijos);
    }
    if (p === '^' || p === '_' || p === "'") {
      this.i--; // sin nada delante: un índice de nada
      return null;
    }
    if (p === '\\') {
      this.anotar(p);
      return null;
    }
    if (p.startsWith('\\')) return this.orden(p.slice(1), hondo);
    const n = suelto(Array.from(p)[0]!);
    if (n?.tipo === 'num') this.numero(n);
    return n;
  }

  /** Sigue leyendo cifras, con su punto si tiene otra detrás. */
  private numero(n: Nodo): void {
    const cifra = (c: string | undefined): boolean => c !== undefined && /^\p{Nd}$/u.test(c);
    while (cifra(this.r[this.i]) || (this.r[this.i] === '.' && cifra(this.r[this.i + 1]))) {
      n.texto += this.r[this.i++]!;
    }
  }

  private orden(o: string, hondo: number): Nodo | null {
    const con = (tipo: Tipo, texto: string, ...hijos: (Nodo | null)[]): Nodo => ({
      tipo,
      texto,
      hijos,
    });
    const s = ORDENES.get(o);
    if (s) return con(s.tipo, s.texto);
    if (Object.hasOwn(DELIMITADORES, o)) return con('op', DELIMITADORES[o]!);
    if (Object.hasOwn(ESPACIOS, o)) return { ...con('espacio', ''), ancho: ESPACIOS[o]! };
    if (esFuncion(o)) return con('funcion', o);
    const acento = ACENTOS.find(([a]) => a === o);
    if (acento) return con('acento', acento[1], this.argumento(hondo));
    if (Object.hasOwn(VARIANTES, o)) return enLetra(o, this.argumento(hondo));
    switch (o) {
      case 'frac':
      case 'dfrac':
      case 'tfrac':
      case 'binom':
        return {
          ...con('fraccion', '', this.argumento(hondo), this.argumento(hondo)),
          sinRaya: o === 'binom',
        };
      case 'sqrt':
        return this.raiz(hondo);
      case 'left':
        return this.grupo(hondo);
      case 'begin':
        return this.matriz(hondo);
      case 'overline':
      case 'underline':
      case 'overbrace':
      case 'underbrace':
        return con('raya', o, this.argumento(hondo));
      case 'text':
      case 'textrm':
      case 'mbox':
        return con('texto', this.literal());
      case 'operatorname':
        return con('funcion', this.literal().trim().split(/\s+/u).join(' '));
      case 'mathrm':
      case 'mathsf':
      case 'mathtt':
        return { ...con('id', this.literal().replace(/\s+/gu, '')), recta: true };
      case 'limits':
      case 'nolimits':
      case 'displaystyle':
      case 'textstyle':
      case 'right':
      case 'middle':
        return null; // no cambian lo que se lee
      case '%':
      case '$':
      case '#':
      case '&':
      case '_':
        return con('op', o);
      default:
        this.anotar(`\\${o}`);
        return con('texto', `\\${o}`);
    }
  }

  /** \sqrt[índice]{radicando} */
  private raiz(hondo: number): Nodo {
    let indice: Nodo | null = null;
    if (this.coge('[')) {
      const hs: (Nodo | null)[] = [];
      for (let m = this.mira(); m !== ']' && !CIERRAN.has(m); m = this.mira()) {
        hs.push(this.conIndices(this.atomo(hondo + 1), hondo + 1));
      }
      if (!this.coge(']')) this.anotar('[');
      indice = recoger(hs);
    }
    return { tipo: 'raiz', texto: '', hijos: [this.argumento(hondo), indice] };
  }

  /** Lo que va detrás de \left o \right: un punto es que no hay. */
  private delimitador(): string {
    const p = this.pieza();
    if (p.startsWith('\\') && Object.hasOwn(DELIMITADORES, p.slice(1))) {
      return DELIMITADORES[p.slice(1)]!;
    }
    if (p === '.') return '';
    if (p && '()[]|/⟨⟩⌊⌋⌈⌉‖'.includes(p)) return p;
    this.anotar(`\\left${p}`);
    return '';
  }

  private grupo(hondo: number): Nodo {
    const texto = this.delimitador();
    const hijos = [recoger(this.fila(hondo + 1).hijos)];
    let cierre = '';
    if (this.coge('\\right')) cierre = this.delimitador();
    else this.anotar('\\left');
    return { tipo: 'grupo', texto, cierre, hijos };
  }

  private matriz(hondo: number): Nodo {
    let entorno = this.literal();
    if (!Object.hasOwn(ENTORNOS, entorno)) {
      this.anotar(`\\begin{${entorno}}`);
      entorno = 'matrix';
    }
    const filas: Nodo[][] = [[]];
    for (;;) {
      filas.at(-1)!.push(recoger(this.fila(hondo + 1).hijos));
      if (this.coge('&')) continue;
      if (!this.coge('\\\\')) break;
      filas.push([]);
    }
    if (this.coge('\\end')) this.literal();
    else this.anotar(`\\begin{${entorno}}`);
    const u = filas.at(-1)!;
    if (filas.length > 1 && u.length === 1 && vacio(u[0])) filas.pop(); // «\\» al final
    const cols = Math.max(...filas.map((f) => f.length));
    const hijos = filas.flatMap((f) => Array.from({ length: cols }, (_, j) => f[j] ?? fila()));
    return { tipo: 'matriz', texto: entorno, cols, hijos };
  }

  /** Lo que hay entre llaves tal cual, con las suyas emparejadas. */
  private literal(): string {
    if (!this.coge('{')) return '';
    let out = '';
    for (let abiertas = 1; this.i < this.r.length; this.i++) {
      const c = this.r[this.i]!;
      const sigue = this.r[this.i + 1];
      if (c === '\\' && sigue !== undefined && '{}%$#&_\\'.includes(sigue)) {
        this.i++;
        out += sigue;
        continue;
      }
      if (c === '{') abiertas++;
      if (c === '}' && --abiertas === 0) {
        this.i++;
        return out;
      }
      out += c;
    }
    this.anotar('{');
    return out;
  }
}

const vacio = (n: Nodo | null | undefined): boolean =>
  !n || (n.tipo === 'fila' && n.hijos.length === 0);

/** Lee una ecuación. No falla: lo que no entiende se queda como texto y vuelve en `raro`. */
function leer(latex: string): { nodo: Nodo; raro: string } {
  const r = Array.from(latex);
  if (r.length > MAX_LATEX) {
    return {
      nodo: { tipo: 'texto', texto: r.slice(0, MAX_LATEX).join(''), hijos: [] },
      raro: '…',
    };
  }
  const l = new Lector(r);
  return { nodo: l.todo(), raro: l.raro };
}

/** Lo primero que no se entiende de una ecuación («\noexiste», una llave sin cerrar), o ''. */
export const loRaro = (latex: string): string => leer(latex).raro;

/* ---------- cómo se lee en una línea ---------- */

const nucleo = (n: Nodo): Nodo => (n.tipo === 'indices' && n.hijos[0] ? nucleo(n.hijos[0]) : n);
const opera = (n: Nodo): boolean => ['funcion', 'nario'].includes(nucleo(n).tipo);
const DE_NOMBRE = /^[\p{L}\p{Nd}]$/u;

const soloPrimas = (n: Nodo): boolean =>
  n.tipo === 'fila'
    ? n.hijos.length > 0 && n.hijos.every((h) => h !== null && soloPrimas(h))
    : n.tipo === 'id' && n.texto === '′';

function separa(n: Nodo, detras: Nodo, escrito: string, sigue: string): boolean {
  if (!escrito || !sigue || sigue.startsWith(' ')) return false;
  if (opera(n)) return n.tipo !== 'funcion' || (detras.tipo !== 'op' && detras.tipo !== 'grupo');
  return (
    (n.tipo === 'indices' || opera(detras)) &&
    DE_NOMBRE.test(Array.from(escrito).at(-1)!) &&
    DE_NOMBRE.test(Array.from(sigue)[0]!)
  );
}

function enGrupo(n: Nodo | null | undefined): string {
  const s = linealDe(n);
  const cs = Array.from(s);
  return cs.length <= 1 || cs.every((c) => DE_NOMBRE.test(c)) ? s : `(${s})`;
}

const RAYAS: Readonly<Record<string, string>> = {
  overline: '\u0305',
  underline: '\u0332',
  overbrace: '⏞',
  underbrace: '⏟',
};

function linealDe(n: Nodo | null | undefined): string {
  if (!n) return '';
  const [a, b, c] = n.hijos;
  switch (n.tipo) {
    case 'fila':
      return n.hijos.reduce((out, h, i) => {
        const s = linealDe(h);
        return out + (i > 0 && separa(n.hijos[i - 1]!, h!, out, s) ? ' ' : '') + s;
      }, '');
    case 'espacio':
      return (n.ancho ?? 0) >= 0.3 ? ' ' : '';
    case 'fraccion':
      return n.sinRaya ? `(${enGrupo(a)}¦${enGrupo(b)})` : `${enGrupo(a)}/${enGrupo(b)}`;
    case 'raiz':
      return vacio(b) ? `√${enGrupo(a)}` : `√(${linealDe(b)}&${linealDe(a)})`;
    case 'indices':
      if (c && !b && soloPrimas(c)) return linealDe(a) + linealDe(c);
      return linealDe(a) + (b ? `_${enGrupo(b)}` : '') + (c ? `^${enGrupo(c)}` : '');
    case 'grupo':
      return n.texto + linealDe(a) + (n.cierre ?? '');
    case 'matriz': {
      const [abre = '', cierra = ''] = Array.from(ENTORNOS[n.texto]!);
      const celdas = n.hijos
        .map((h, i) => (i === 0 ? '' : i % n.cols! === 0 ? '@' : '&') + linealDe(h))
        .join('');
      return `${abre}■(${celdas})${cierra}`;
    }
    case 'acento':
      return linealDe(a) + n.texto;
    case 'raya':
      return linealDe(a) + RAYAS[n.texto]!;
    default:
      return n.texto;
  }
}

/** La ecuación en una línea, en el formato lineal de las de Word: «(a+b)/2», «x^2». */
export const lineal = (latex: string): string => linealDe(leer(latex).nodo);

/* ---------- MathML ---------- */

const hoja = (tag: string, texto: string, atributos = ''): string =>
  `<${tag}${atributos}>${escaparXml(texto)}</${tag}>`;

const escaparXml = (s: string): string =>
  s.replace(/[&<>"]/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;' })[c] ?? '&quot;');

const envuelto = (
  tag: string,
  aparte: boolean,
  hs: readonly (Nodo | null | undefined)[],
  atr = '',
) => `<${tag}${atr}>${hs.map((h) => uno(h, aparte)).join('')}</${tag}>`;

/** Un nodo como UN elemento: una fila va en su mrow. */
const uno = (n: Nodo | null | undefined, aparte: boolean): string =>
  !n || n.tipo === 'fila' ? `<mrow>${mathmlDe(n, aparte)}</mrow>` : mathmlDe(n, aparte);

const cercar = (d: string, forma: 'prefix' | 'postfix'): string =>
  d && hoja('mo', d, ` fence="true" stretchy="true" form="${forma}"`);

/** Si los índices de un nodo van encima y debajo cuando la ecuación va aparte. */
function conLimites(n: Nodo): boolean {
  if (n.tipo === 'nario') return !'∫∬∭∮'.includes(n.texto);
  if (n.tipo === 'funcion') return datos.limites.includes(n.texto);
  return n.tipo === 'raya' && n.texto.endsWith('brace');
}

const SUELTO_DE: Readonly<Record<string, string>> = {
  '\u0302': '^',
  '\u0303': '~',
  '\u0304': '¯',
  '\u20d7': '→',
  '\u0307': '˙',
  '\u0308': '¨',
  '\u030c': 'ˇ',
  '\u0306': '˘',
};

function operador(s: string): string {
  if (s === '-') return hoja('mo', '−');
  if (s === '|' || s === '‖') return hoja('mo', s, ' stretchy="false" lspace="0" rspace="0"');
  return hoja('mo', s, '()[]{}⟨⟩⌊⌋⌈⌉'.includes(s) ? ' stretchy="false"' : '');
}

function mathmlDe(n: Nodo | null | undefined, aparte: boolean): string {
  if (!n) return '';
  const [a, b, c] = n.hijos;
  switch (n.tipo) {
    case 'fila':
      return n.hijos
        .map((h, i) =>
          // La aplicación de una función no se ve, pero da el aire y se lee «de».
          h && nucleo(h).tipo === 'funcion' && i < n.hijos.length - 1
            ? mathmlDe(h, aparte) + hoja('mo', '\u2061')
            : mathmlDe(h, aparte),
        )
        .join('');
    case 'id':
      return hoja(
        'mi',
        n.texto,
        n.recta && Array.from(n.texto).length === 1 ? ' mathvariant="normal"' : '',
      );
    case 'num':
      return hoja('mn', n.texto);
    case 'op':
      return operador(n.texto);
    case 'nario':
      return hoja('mo', n.texto);
    case 'texto':
      return hoja('mtext', n.texto.replaceAll(' ', '\u00a0'));
    case 'espacio':
      return `<mspace width="${n.ancho}em"/>`;
    case 'funcion':
      return hoja('mi', n.texto);
    case 'fraccion':
      if (!n.sinRaya) return envuelto('mfrac', false, [a, b]);
      return `<mrow>${cercar('(', 'prefix')}${envuelto('mfrac', false, [a, b], ' linethickness="0"')}${cercar(')', 'postfix')}</mrow>`;
    case 'raiz':
      return b ? envuelto('mroot', aparte, [a, b]) : envuelto('msqrt', aparte, [a]);
    case 'indices': {
      const encima = !!a && conLimites(a) && (aparte || a.tipo === 'raya');
      if (!c) return envuelto(encima ? 'munder' : 'msub', false, [a, b]);
      if (!b) return envuelto(encima ? 'mover' : 'msup', false, [a, c]);
      return envuelto(encima ? 'munderover' : 'msubsup', false, [a, b, c]);
    }
    case 'grupo':
      return `<mrow>${cercar(n.texto, 'prefix')}${mathmlDe(a, aparte)}${cercar(n.cierre ?? '', 'postfix')}</mrow>`;
    case 'matriz':
      return matriz(n, aparte);
    case 'acento':
      return `<mover accent="true">${uno(a, aparte)}${hoja('mo', SUELTO_DE[n.texto]!, ' stretchy="false"')}</mover>`;
    case 'raya': {
      const signo = { overline: '‾', underline: '_' }[n.texto] ?? RAYAS[n.texto]!;
      const tag = n.texto.startsWith('under') ? 'munder' : 'mover';
      return `<${tag}>${uno(a, aparte)}${hoja('mo', signo, ' stretchy="true"')}</${tag}>`;
    }
  }
}

function matriz(n: Nodo, aparte: boolean): string {
  const [abre = '', cierra = ''] = Array.from(ENTORNOS[n.texto]!);
  const atr =
    n.texto === 'cases'
      ? ' columnalign="left"'
      : n.texto === 'aligned'
        ? ' displaystyle="true" columnspacing="0em" columnalign="right left"'
        : '';
  let filas = '';
  n.hijos.forEach((h, i) => {
    if (i % n.cols! === 0) filas += '<mtr>';
    filas += `<mtd>${mathmlDe(h, aparte && n.texto === 'aligned')}</mtd>`;
    if (i % n.cols! === n.cols! - 1) filas += '</mtr>';
  });
  return `<mrow>${cercar(abre, 'prefix')}<mtable${atr}>${filas}</mtable>${cercar(cierra, 'postfix')}</mrow>`;
}

/** La ecuación en MathML, con su LaTeX de anotación. Aparte es la que va en su propio renglón. */
export function mathml(latex: string, aparte: boolean): string {
  const { nodo } = leer(latex);
  return (
    `<math xmlns="http://www.w3.org/1998/Math/MathML" display="${aparte ? 'block' : 'inline'}" ` +
    `alttext="${escaparXml(linealDe(nodo))}"><semantics><mrow>${mathmlDe(nodo, aparte)}</mrow>` +
    `<annotation encoding="application/x-tex">${escaparXml(latex)}</annotation></semantics></math>`
  );
}

/* ---------- escribirla ---------- */

/** Lo escrito y lo elegido en ello. */
export interface Escritura {
  texto: string;
  ini: number;
  fin: number;
}

/**
 * Pone una pieza —una plantilla o un símbolo— donde está el cursor. Lo elegido pasa a su primer hueco,
 * y una plantilla que empieza por uno («□^{□}») se apoya en lo que haya delante. Deja elegido el
 * siguiente hueco o, si no queda ninguno, el cursor detrás.
 */
export function insertarPieza({ texto, ini, fin }: Escritura, pieza: string): Escritura {
  const antes = texto.slice(0, ini);
  const elegido = texto.slice(ini, fin);
  let desde = 0;
  if (elegido && elegido !== HUECO && pieza.includes(HUECO)) {
    desde = pieza.indexOf(HUECO) + elegido.length;
    pieza = pieza.replace(HUECO, () => elegido);
  } else if (!elegido && pieza.startsWith(HUECO) && /[^\s{}&([=+\-<>,]$/u.test(antes)) {
    pieza = pieza.slice(HUECO.length);
  }
  const hueco = pieza.indexOf(HUECO, desde);
  const a = ini + (hueco < 0 ? pieza.length : hueco);
  return {
    texto: antes + pieza + texto.slice(fin),
    ini: a,
    fin: hueco < 0 ? a : a + HUECO.length,
  };
}

/* ---------- en el documento ---------- */

/** El atributo con el LaTeX de una ecuación, y el que dice que va en su propio renglón. */
export const ATRIBUTO_ECUACION = 'data-sytue-eq';
export const ATRIBUTO_APARTE = 'data-display';
export const ECUACION = `span[${ATRIBUTO_ECUACION}]`;

/** Un LaTeX en condiciones de guardarse: sin blancos por fuera y dentro del tope. */
export const limpiar = (latex: string): string =>
  Array.from(latex.trim().replace(/\s+/gu, ' ')).slice(0, MAX_LATEX).join('');

/** La ecuación como la guarda el documento: su LaTeX y, dentro, cómo se lee. */
export function ecuacionHtml(latex: string, aparte: boolean): string {
  return (
    `<span ${ATRIBUTO_ECUACION}="${escapeHtml(latex)}"${aparte ? ` ${ATRIBUTO_APARTE}="block"` : ''} ` +
    `contenteditable="false">${escapeHtml(lineal(latex))}</span>`
  );
}
