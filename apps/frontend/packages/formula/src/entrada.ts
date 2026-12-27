/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que se teclea en una celda, y lo que se enseña al editarla.
 *
 * Una celda guarda siempre lo mismo, la abra quien la abra: el número con punto decimal, la
 * fecha como su número de serie y la fórmula con los nombres en inglés y la coma entre
 * argumentos. Quien teclea lo hace en su idioma —«1.234,50 €», «15/3/2024»,
 * «=SUMA(A1:A3;1,5)»—, y aquí se pasa de lo uno a lo otro: `interpretarEntrada` a la ida y
 * `textoParaEditar` a la vuelta. También lo usa quien lee un .csv o pega una tabla.
 *
 * Un texto que se leería como otra cosa («007», «1,5», «=») se guarda con un apóstrofo delante,
 * como en cualquier hoja de cálculo (`textoForzado` en values.ts).
 *
 * El gemelo de Go es apps/nucleo/formula/entrada.go: contestan lo mismo a
 * testdata/entradas.json.
 */
import { checkedDate, expandYear, MAX_SERIAL, SECS_PER_DAY } from './fechas.js';
import { claseDeMascara, conMascara, nombre, type Region } from './mascara.js';
import { PALABRA_RE, parseFormula, type AstNode } from './parser.js';
import { textoForzado, valorLiteral } from './values.js';

/** Una región con lo que hace falta para leer lo que se teclea. */
export interface RegionHoja extends Region {
  /** La máscara de una fecha corta. */
  fecha: string;
  /** La máscara de un importe en euros sin decimales. */
  euros: string;
  /** Entre el número y el «%». */
  porcentaje: string;
  /** Entre los argumentos de una función, y entre las columnas de una matriz constante. */
  separador: ',' | ';';
  columnas: ',' | '\\';
  /** Nombre en inglés de cada función → el de aquí. Falta lo que se llama igual. */
  funciones: Readonly<Record<string, string>>;
}

const NB = '\u00a0';
/** Por idioma: decimal, miles, fecha corta. Es lo que da Intl, menos el maltés, que en ICU
 *  escribe el mes delante, y el espacio fino del francés, que es el duro de los demás. */
const REGIONES: Readonly<Record<string, readonly [string, string, string]>> = {
  bg: [',', NB, 'd.mm.yyyy'],
  cs: [',', NB, 'd. m. yyyy'],
  da: [',', '.', 'd.m.yyyy'],
  de: [',', '.', 'd.m.yyyy'],
  el: [',', '.', 'd/m/yyyy'],
  en: ['.', ',', 'dd/mm/yyyy'],
  es: [',', '.', 'd/m/yyyy'],
  et: [',', NB, 'd.m.yyyy'],
  fi: [',', NB, 'd.m.yyyy'],
  fr: [',', NB, 'dd/mm/yyyy'],
  ga: ['.', ',', 'dd/mm/yyyy'],
  hr: [',', '.', 'dd. mm. yyyy.'],
  hu: [',', NB, 'yyyy. mm. dd.'],
  is: [',', '.', 'd.m.yyyy'],
  it: [',', '.', 'dd/mm/yyyy'],
  lt: [',', NB, 'yyyy-mm-dd'],
  lv: [',', NB, 'd.mm.yyyy.'],
  mt: ['.', ',', 'dd/mm/yyyy'],
  nb: [',', NB, 'd.m.yyyy'],
  nl: [',', '.', 'd-m-yyyy'],
  pl: [',', NB, 'd.mm.yyyy'],
  pt: [',', NB, 'dd/mm/yyyy'],
  ro: [',', '.', 'dd.mm.yyyy'],
  sk: [',', NB, 'd. m. yyyy'],
  sl: [',', '.', 'd. m. yyyy'],
  sv: [',', NB, 'yyyy-mm-dd'],
};
/** Los que pegan el «%» a la cifra; los demás dejan un espacio. */
const PCT_PEGADO = new Set('bg el en et ga hu is it lv mt nl pl pt'.split(' '));
const EUROS: Readonly<Record<string, string>> = {
  en: '€#,##0',
  ga: '€#,##0',
  mt: '€#,##0',
  nl: `€${NB}#,##0;€${NB}-#,##0`,
};

/** La región de un idioma de la interfaz («es», «pt-PT»); el inglés, si no se conoce. */
export function regionDe(
  idioma: string,
  funciones: Readonly<Record<string, string>> = {},
): RegionHoja {
  const base = idioma.toLowerCase().split(/[-_]/)[0]!;
  const id = base in REGIONES ? base : 'en';
  const [decimal, miles, fecha] = REGIONES[id]!;
  const coma = decimal === ',';
  return {
    decimal,
    miles,
    idioma: id,
    fecha,
    euros: EUROS[id] ?? `#,##0${NB}€`,
    porcentaje: PCT_PEGADO.has(id) ? '' : NB,
    separador: coma ? ';' : ',',
    columnas: coma ? '\\' : ',',
    funciones,
  };
}

/** El formato que pide lo tecleado, como el de una celda (`NumFmt` del editor). */
export interface FormatoDeEntrada {
  id: 'thousands' | 'currency' | 'percent' | 'date' | 'custom';
  decimals?: number;
  mask?: string;
}

/** Lo que se guarda en la celda y, si lo tecleado lo decía, con qué formato. */
export interface Entrada {
  raw: string;
  formato?: FormatoDeEntrada;
}

/* ---------- Números ---------- */

const ESPACIOS = /[\u00a0\u202f\u2009]/g;
const CIFRAS = /^[-+]?(?:\d+(?:\.\d*)?|\.\d+)(?:[eE][-+]?\d+)?$/;

/** Las cifras de un número de la región con el punto decimal y sin miles, o undefined. */
function cifrasLimpias(s: string, r: RegionHoja): { s: string; miles: boolean } | undefined {
  const m = /^([-+]?)([\d., ]*\d[.,]?)((?:[eE][-+]?\d+)?)$/.exec(s);
  if (!m) return undefined;
  const [, signo, cuerpo, exp] = m as unknown as [string, string, string, string];
  const espacio = r.miles === NB ? ' ' : r.miles;
  const otro = r.decimal === ',' ? '.' : ',';
  const limpio = (n: string, miles: boolean): { s: string; miles: boolean } => ({
    s: signo + n + exp,
    miles,
  });
  // Los miles, de tres en tres; el decimal, uno y detrás.
  for (const [mil, dec] of [
    [espacio, r.decimal],
    [r.decimal, otro], // «1,234.5» en español: solo se puede leer de una forma
  ] as const) {
    const [ent = '', ...resto] = cuerpo.split(dec);
    if (resto.length > 1 || (mil === r.decimal && resto.length === 0)) continue;
    const grupos = ent.split(mil);
    if (
      grupos.length > 1 &&
      /^[1-9]\d{0,2}$/.test(grupos[0]!) && // «0.125» no lleva miles en ninguna parte
      grupos.slice(1).every((g) => /^\d{3}$/.test(g)) &&
      /^\d*$/.test(resto[0] ?? '')
    ) {
      return limpio(grupos.join('') + (resto[0] ? `.${resto[0]}` : ''), true);
    }
  }
  const plano = cuerpo.replace(r.decimal, '.');
  return CIFRAS.test(plano) ? limpio(plano, false) : undefined;
}

/** Un número que perdería cifras al guardarlo como tal, o que no lo es: un código postal
 *  («08001»), una cuenta o una tarjeta (más de 15 cifras) o un teléfono («+34600111222»). */
function esCodigo(s: string): boolean {
  if (/^0\d+$/.test(s) || /^\+\d{7,}$/.test(s)) return true;
  return /^\d{16,}$/.test(s) && BigInt(s) !== BigInt(Number(s));
}

/** Las cifras de n entre cien, sin pasar por el binario: 7 es 0.07. */
function entreCien(n: string): string {
  const x = /^(.*?)(?:[eE]([-+]?\d+))?$/.exec(n)!;
  return String(Number(`${x[1]}e${Number(x[2] ?? 0) - 2}`));
}

const decimalesDe = (s: string): number => /\.(\d*)/.exec(s)?.[1]!.length ?? 0;
/** Los que se enseñan: ninguno o, como en Excel, dos; más, si se han escrito más. */
const enseñados = (s: string): number => (decimalesDe(s) === 0 ? 0 : Math.max(2, decimalesDe(s)));

const MONEDAS = new Set(['€', '$', '£']);

function numero(texto: string, r: RegionHoja): Entrada | undefined {
  let s = texto;
  if (s.includes('\n') || s.includes('\r')) return undefined;
  let negativo = false;
  if (/^\(.*\)$/.test(s)) {
    negativo = true;
    s = s.slice(1, -1).trim();
  }
  const pct = s.endsWith('%');
  if (pct) s = s.slice(0, -1).trim();
  let moneda = '';
  const signo = s.startsWith('+') || s.startsWith('-') ? s[0]! : '';
  const trasSigno = signo ? s.slice(1) : s;
  const trasEspacio = trasSigno.trimStart();
  if (trasEspacio.length > 0 && MONEDAS.has(trasEspacio[0]!)) {
    moneda = trasEspacio[0]!;
    s = signo + trasEspacio.slice(1).trimStart();
  } else if (trasSigno.length > 0 && MONEDAS.has(trasSigno[trasSigno.length - 1]!)) {
    moneda = trasSigno[trasSigno.length - 1]!;
    s = signo + trasSigno.slice(0, -1).trimEnd();
  }
  if ((negativo && /^[-+]/.test(s)) || (pct && moneda !== '')) return undefined;
  const c = cifrasLimpias(s, r);
  if (!c || !Number.isFinite(Number(c.s))) return undefined;
  const plano = !negativo && !pct && moneda === '' && !c.miles;
  if (plano && esCodigo(c.s)) return undefined;
  const d = enseñados(c.s);
  const mas = c.s.replace(/^\+/, '');
  const n = negativo ? `-${mas}` : mas;
  if (pct) {
    return { raw: entreCien(n), formato: { id: 'percent', decimals: d } };
  }
  if (/[eE]/.test(n)) {
    return { raw: n, formato: { id: 'custom', mask: '0.00E+00' } };
  }
  const raw = n.replace(/\.$/, '').replace(/^(-?)\./, '$10.');
  if (moneda === '€') return { raw, formato: { id: 'currency', decimals: d } };
  if (moneda !== '') {
    const cero = d > 0 ? `.${'0'.repeat(d)}` : '';
    return { raw, formato: { id: 'custom', mask: `"${moneda}"#,##0${cero}` } };
  }
  if (c.miles) return { raw, formato: { id: 'thousands', decimals: d } };
  return { raw };
}

/** «3 1/2» o «0 1/4». */
function fraccion(s: string): Entrada | undefined {
  const m = /^([-+]?)(\d+) (\d+)\/(\d+)$/.exec(s);
  if (!m || Number(m[4]) === 0) return undefined;
  const n = Number(m[2]) + Number(m[3]) / Number(m[4]);
  const mask = m[4]!.length > 1 ? '# ??/??' : '# ?/?';
  return { raw: String(m[1] === '-' ? -n : n), formato: { id: 'custom', mask } };
}

/* ---------- Fechas y horas ---------- */

const MESES = new Map<string, ReadonlyMap<string, number>>();
/** El mes (1 a 12) que dice un nombre en el idioma de la región o en inglés; 0 si ninguno. */
function mesDe(palabra: string, r: RegionHoja): number {
  let m = MESES.get(r.idioma);
  if (!m) {
    const nuevo = new Map<string, number>();
    for (const idioma of ['en', r.idioma]) {
      for (let i = 0; i < 12; i++) {
        const ms = Date.UTC(2023, i, 1);
        const largo = nombre(idioma, 'month', 'long', ms, false).toLowerCase();
        nuevo.set(nombre(idioma, 'month', 'short', ms, false).toLowerCase(), i + 1);
        nuevo.set(nombre(idioma, 'month', 'long', ms, true).toLowerCase(), i + 1);
        nuevo.set(largo, i + 1);
        nuevo.set(largo.slice(0, 3), i + 1);
      }
    }
    MESES.set(r.idioma, (m = nuevo));
  }
  return m.get(palabra.toLowerCase().replace(/\.$/, '')) ?? 0;
}

interface Dia {
  serial: number;
  formato: FormatoDeEntrada;
}

function dia(s: string, r: RegionHoja, año: number): Dia | undefined {
  const con = (y: number, m: number, d: number, formato: FormatoDeEntrada): Dia | undefined => {
    const serial = checkedDate(y, m, d);
    return serial === undefined || serial < 1 ? undefined : { serial, formato };
  };
  const FECHA: FormatoDeEntrada = { id: 'date' };
  let m = /^(\d{4})([-/.])\s?(\d{1,2})\2\s?(\d{1,2})\.?$/.exec(s);
  if (m) return con(+m[1]!, +m[3]!, +m[4]!, FECHA);
  m = /^(\d{1,2})([-/.])\s?(\d{1,2})\2\s?(\d{4}|\d{2})\.?$/.exec(s);
  if (m) {
    const corto = m[4]!.length === 2;
    // «10.4.12» solo es una fecha donde se escriben con punto; en el resto, una versión.
    if (corto && m[2] === '.' && !r.fecha.includes('.')) return undefined;
    if (corto && r.fecha.startsWith('y')) return con(expandYear(+m[1]!), +m[3]!, +m[4]!, FECHA);
    return con(corto ? expandYear(+m[4]!) : +m[4]!, +m[3]!, +m[1]!, FECHA);
  }
  // «15/3»: de este año. Con guion o con punto no: «3-1» es un resultado, y «1.5», un número.
  m = /^(\d{1,2})\/(\d{1,2})$/.exec(s);
  if (m) return con(año, +m[2]!, +m[1]!, { id: 'custom', mask: 'd-mmm' });
  // Con el nombre del mes: «15 mar 2024», «15 de marzo de 2024», «15-mar», «mar-24». «Marzo
  // 2024» no: es el rótulo de una columna, y como fecha perdería la mayúscula.
  m = /^(\d{1,2})\.?([-/ ])(?:de )?(\p{L}+\.?)(?:[-/ ](?:del? )?(\d{4}|\d{2}))?$/u.exec(s);
  if (m) {
    const mes = mesDe(m[3]!, r);
    if (mes === 0) return undefined;
    if (m[4] === undefined) return con(año, mes, +m[1]!, { id: 'custom', mask: 'd-mmm' });
    const y = m[4].length === 2 ? expandYear(+m[4]) : +m[4];
    const mask = / de /.test(s) ? 'd "de" mmmm "de" yyyy' : 'd-mmm-yy';
    return con(y, mes, +m[1]!, { id: 'custom', mask });
  }
  m = /^(\p{L}{3,4})-(\d{4}|\d{2})$/u.exec(s);
  if (m) {
    const mes = mesDe(m[1]!, r);
    const y = m[2]!.length === 2 ? expandYear(+m[2]!) : +m[2]!;
    return mes === 0 ? undefined : con(y, mes, 1, { id: 'custom', mask: 'mmm-yy' });
  }
  return undefined;
}

const HORA = /^(\d{1,4}):([0-5]?\d)(?::([0-5]?\d)(?:[.,](\d{1,3}))?)?(?: ?([ap])\.?m\.?)?$/i;

function hora(s: string): { parte: number; mask: string } | undefined {
  const m = HORA.exec(s);
  if (!m) return undefined;
  let h = Number(m[1]);
  if (m[5] !== undefined) {
    if (h < 1 || h > 12) return undefined;
    h = (h % 12) + (m[5].toLowerCase() === 'p' ? 12 : 0);
  }
  const seg = Number(m[3] ?? 0) + Number(`0.${m[4] ?? 0}`);
  const mask =
    (h >= 24 ? '[h]:mm' : 'h:mm') +
    (m[3] === undefined ? '' : ':ss') +
    (m[4] === undefined ? '' : `.${'0'.repeat(m[4].length)}`) +
    (m[5] === undefined ? '' : ' AM/PM');
  return { parte: (h * 3600 + Number(m[2]) * 60 + seg) / SECS_PER_DAY, mask };
}

function momento(s: string, r: RegionHoja, año: number): Entrada | undefined {
  const h = hora(s);
  if (h) return { raw: String(h.parte), formato: { id: 'custom', mask: h.mask } };
  const d = dia(s, r, año);
  if (d) return { raw: String(d.serial), formato: d.formato };
  const m = /^(.+?)(?:T|,? )(\d{1,2}:.*)$/.exec(s);
  const dd = m && dia(m[1]!, r, año);
  const hh = m && hora(m[2]!);
  if (!dd || !hh || hh.parte >= 1) return undefined;
  const mask = `${dd.formato.mask ?? r.fecha} ${hh.mask}`;
  return { raw: String(dd.serial + hh.parte), formato: { id: 'custom', mask } };
}

/* ---------- Fórmulas ---------- */

const NUMERO = /(?:\d+(?:\.\d*)?|\.\d+)(?:[eE][-+]?\d+)?/y;
/** Con la coma de decimal: «1,5», y «,5» detrás de un operador o de un «;». */
const NUMERO_COMA = /\d+(?:[.,]\d*)?(?:[eE][-+]?\d+)?|\.\d+(?:[eE][-+]?\d+)?/y;

/** Recorre una fórmula dejando pasar las cadenas, las hojas entre comillas y los corchetes, y
 *  cambia sus palabras, sus números y sus separadores. */
function traducir(
  f: string,
  comaDecimal: boolean,
  cambia: {
    palabra: (p: string, llama: boolean) => string;
    numero: (n: string) => string;
    separador: (c: string, enMatriz: boolean) => string;
  },
): string {
  let out = '';
  let llaves = 0;
  for (let i = 0; i < f.length;) {
    const c = f[i]!;
    if (c === '"' || c === "'") {
      let j = i + 1;
      while (j < f.length && f[j] !== c) j++;
      out += f.slice(i, j + 1); // una comilla doblada cierra y vuelve a abrir
      i = j + 1;
      continue;
    }
    if (c === '[') {
      let j = i;
      let abiertos = 0;
      do {
        if (f[j] === "'") j++;
        else if (f[j] === '[') abiertos++;
        else if (f[j] === ']') abiertos--;
        j++;
      } while (j < f.length && abiertos > 0);
      out += f.slice(i, j);
      i = j;
      continue;
    }
    PALABRA_RE.lastIndex = i;
    const p = PALABRA_RE.exec(f)?.[0];
    if (p !== undefined) {
      i += p.length;
      out += cambia.palabra(p, /^\s*\(/.test(f.slice(i)));
      continue;
    }
    const re = comaDecimal ? NUMERO_COMA : NUMERO;
    re.lastIndex = i;
    let n = re.exec(f)?.[0];
    if (n?.endsWith(',')) n = n.slice(0, -1); // «=SI(A1>5,"sí"…»: separa
    if (n !== undefined) {
      i += n.length;
      out += cambia.numero(n);
      continue;
    }
    if (c === '{') llaves++;
    else if (c === '}') llaves--;
    out += c === ',' || c === ';' || c === '\\' ? cambia.separador(c, llaves > 0) : c;
    i++;
  }
  return out;
}

const INVERSAS = new WeakMap<object, Map<string, string>>();
/** El nombre en inglés de cada función de la región. */
function inversa(r: RegionHoja): Map<string, string> {
  let m = INVERSAS.get(r.funciones);
  if (!m) {
    m = new Map(Object.entries(r.funciones).map(([en, aqui]) => [aqui, en]));
    INVERSAS.set(r.funciones, m);
  }
  return m;
}

/** El nombre en inglés de una función, en mayúsculas: SUMA es SUM. */
export const nombreIngles = (n: string, r: RegionHoja): string => {
  const up = n.toUpperCase();
  return inversa(r).get(up) ?? up;
};

/** El nombre de aquí de una función: SUM es SUMA. */
export const nombreLocal = (n: string, r: RegionHoja): string => r.funciones[n.toUpperCase()] ?? n;

/**
 * ¿Está escrita a la inglesa, con la coma entre los argumentos? Lo está si alguna coma no puede
 * ser la de un decimal, o si llama a una función por su nombre inglés; un «;» entre
 * argumentos dice que no.
 */
function aLaInglesa(f: string, r: RegionHoja): boolean {
  let coma = false;
  let punto = false;
  let inglesa = false;
  let puntoYComa = false;
  const locales = inversa(r);
  traducir(f, true, {
    palabra: (p, llama) => {
      const up = p.toUpperCase();
      if (llama && r.funciones[up] !== undefined && !locales.has(up)) inglesa = true;
      return p;
    },
    numero: (n) => {
      if (n.includes('.')) punto = true;
      return n;
    },
    separador: (c, enMatriz) => {
      if (c === ',') coma = true;
      else if (c === ';' && !enMatriz) puntoYComa = true;
      return c;
    },
  });
  return !puntoYComa && (coma || punto || inglesa);
}

/** La fórmula tecleada como se guarda. `f` va con su «=». */
export function formulaCanonica(f: string, r: RegionHoja): string {
  const inglesa = r.decimal !== ',' || aLaInglesa(f, r);
  const locales = inversa(r);
  return traducir(f, !inglesa, {
    palabra: (p, llama) => {
      const en = locales.get(p.toUpperCase());
      return en !== undefined && (llama || en === 'TRUE' || en === 'FALSE') ? en : p;
    },
    numero: (n) => n.replace(',', '.'),
    separador: (c, enMatriz) => {
      if (c === '\\') return enMatriz ? ',' : c;
      return enMatriz ? c : ',';
    },
  });
}

/** La fórmula guardada como la teclearía quien la mira. */
export function formulaLocal(f: string, r: RegionHoja): string {
  return traducir(f, false, {
    palabra: (p, llama) => {
      const up = p.toUpperCase();
      return (llama || up === 'TRUE' || up === 'FALSE' ? r.funciones[up] : undefined) ?? p;
    },
    numero: (n) => n.replace('.', r.decimal),
    separador: (c, enMatriz) => {
      if (enMatriz) return c === ',' ? r.columnas : c;
      return c === '\\' ? c : r.separador;
    },
  });
}

/* ---------- La celda ---------- */

/** Los nodos de una fórmula. */
function nodos(n: AstNode): AstNode[] {
  const de = (...hijos: AstNode[]): AstNode[] => [n, ...hijos.flatMap(nodos)];
  if ('operand' in n) return de(n.operand);
  if ('left' in n) return de(n.left, n.right);
  if (n.kind === 'apply') return de(n.fn, ...n.args);
  return n.kind === 'call' ? de(...n.args) : de();
}

/** ¿Es una fórmula lo tecleado con un signo delante? Si nombra una celda o llama a una función:
 *  «-hola» es un texto, y «-B2 y más», también. */
function esFormula(f: string): boolean {
  try {
    const todos = nodos(parseFormula(f.slice(1)));
    return (
      todos.some((n) => ['ref', 'range', 'structured', 'call', 'apply'].includes(n.kind)) &&
      !todos.some((n) => n.kind === 'refop' && n.op === ' ')
    );
  } catch {
    return false;
  }
}

/** Lo que se guarda al teclear `texto` en una celda sin formato. `año` es el de las fechas sin
 *  él. */
export function interpretarEntrada(texto: string, r: RegionHoja, año: number): Entrada {
  if (texto.startsWith("'")) return { raw: textoForzado(texto.slice(1)) };
  const s = texto.replace(ESPACIOS, ' ').trim();
  if (s === '') return { raw: '' };
  if (s.startsWith('=') && s.length > 1) return { raw: formulaCanonica(texto.trim(), r) };
  const up = s.toUpperCase();
  const bool = inversa(r).get(up) ?? up;
  if (bool === 'TRUE' || bool === 'FALSE') return { raw: bool };
  const n = numero(s, r) ?? fraccion(s) ?? momento(s, r, año);
  if (n) return n;
  if (/^[-+]/.test(s)) {
    const f = formulaCanonica(`=${s.replace(/^\+/, '')}`, r);
    if (esFormula(f)) return { raw: f };
  }
  return { raw: textoForzado(texto) };
}

/**
 * Lo que se enseña al editar una celda y en la barra de fórmulas: lo contrario de
 * `interpretarEntrada`. `raw` es el texto guardado, y `formato`, el de la celda.
 */
export function textoParaEditar(
  raw: string,
  formato: { id: string; mask?: string | undefined } | undefined,
  r: RegionHoja,
): string {
  if (raw.startsWith('=')) return formulaLocal(raw, r);
  const v = valorLiteral(raw);
  if (typeof v === 'boolean') {
    const en = v ? 'TRUE' : 'FALSE';
    return r.funciones[en] ?? en;
  }
  if (typeof v !== 'number') return raw;
  if (formato && esPorcentaje(formato)) return `${local(aPorcentaje(v), r)}%`;
  const mask = formato?.id === 'custom' ? (formato.mask ?? '') : '';
  const clase = formato?.id === 'date' ? 'fecha' : claseDeMascara(mask);
  if (clase === 'fecha' && v >= 0 && v < MAX_SERIAL + 1) return fechaParaEditar(v, mask, r);
  return local(raw.trim(), r);
}

/** Una celda: lo que guarda y con qué formato lo enseña. */
export interface CeldaTecleada {
  raw: string;
  formato?: { id: string; mask?: string | undefined } | undefined;
}

/**
 * Lo que queda en una celda al teclear en ella: `interpretarEntrada`, sabiendo lo que había. Si
 * no se ha cambiado nada, lo mismo que estaba, hasta la última cifra; una celda de texto
 * («@») lo guarda todo como texto; en una de porcentaje, «7» es un 7 %, y el formato de lo
 * tecleado solo se pone donde no había ninguno.
 */
export function entradaDeCelda(
  texto: string,
  celda: CeldaTecleada,
  r: RegionHoja,
  año: number,
): Entrada {
  const f = celda.formato;
  if (celda.raw !== '' && texto === textoParaEditar(celda.raw, f, r)) return { raw: celda.raw };
  if (f?.id === 'custom' && f.mask?.trim() === '@') {
    return { raw: textoForzado(texto.startsWith("'") ? texto.slice(1) : texto) };
  }
  const e = interpretarEntrada(texto, r, año);
  if (f === undefined || f.id === 'general') return e;
  if (e.formato === undefined && esPorcentaje(f)) {
    const n = valorLiteral(e.raw);
    if (typeof n === 'number' && Math.abs(n) >= 1) return { raw: entreCien(e.raw) };
  }
  return { raw: e.raw };
}

const esPorcentaje = (f: { id: string; mask?: string | undefined }): boolean =>
  f.id === 'percent' || (f.id === 'custom' && claseDeMascara(f.mask ?? '') === 'porcentaje');

const local = (s: string, r: RegionHoja): string => s.replace('.', r.decimal);
/** n·100 sin el ruido del binario: 0,07 es 7 y no 7,000000000000001. */
const aPorcentaje = (n: number): string => String(Number((n * 100).toPrecision(15)));

function fechaParaEditar(v: number, mask: string, r: RegionHoja): string {
  const seg = Math.round((v % 1) * SECS_PER_DAY * 1000) / 1000;
  const reloj = seg % 1 === 0 ? ':mm:ss' : ':mm:ss.000';
  if (/\[[hms]/i.test(mask)) return conMascara(`[h]${reloj}`, v, r).text; // una duración
  if (v < 1) return conMascara(`h${reloj}`, v, r).text;
  return conMascara(seg === 0 ? r.fecha : `${r.fecha} h${reloj}`, v, r).text;
}
