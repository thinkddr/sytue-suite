/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Máscaras de formato de número: «#,##0.00», «dd/mm/yyyy», «[Red]-0.0;[Blue]0.0»… Es lo que
 * aplican TEXT y el formato personalizado de una celda; las dos cosas pasan por aquí para
 * que `=TEXT(A1,"…")` diga lo mismo que A1 con ese formato.
 *
 * La máscara se escribe siempre en la sintaxis de los ficheros de Excel —punto decimal, coma
 * de miles, letras de fecha en inglés— y la salida se localiza con la `Region`.
 *
 * Lo que entiende: hasta cuatro secciones (positivo;negativo;cero;texto) o condiciones
 * `[>=100]`, colores `[Red]` y `[Color10]`, `0 # ?`, miles y escala por miles (comas
 * finales), porcentaje, notación científica `0.00E+00` y de ingeniería `##0.0E+0`, fracciones
 * `# ?/?` y `# ?/8`, literales entre los dígitos `000-00-0000`, texto `@`, `General` con
 * literales, moneda e idioma `[$€-C0A]`, fechas y horas con AM/PM, décimas de segundo
 * `ss.00` y tiempo transcurrido `[h]:mm`. `_x` es un espacio y `*x` no rellena: el ancho de
 * la celda no se sabe aquí.
 */
import { dowSun, MAX_SERIAL, SECS_PER_DAY, ymdFromSerial } from './fechas.js';
import { formatNumber } from './values.js';

/** Con qué separadores y en qué idioma sale lo que se formatea. */
export interface Region {
  decimal: string;
  miles: string;
  /** Etiqueta BCP 47 de los nombres de meses y días. */
  idioma: string;
}

/** La de las fórmulas: TEXT la usa si nadie dice otra. */
export const REGION_CANONICA: Region = { decimal: '.', miles: ',', idioma: 'en' };

/** Resultado de aplicar una máscara: el texto y el color de la sección, si lo lleva. */
export interface Enmascarado {
  text: string;
  /** #RRGGBB. */
  color?: string;
}

/* ---------- Colores ---------- */

const COLORES: Readonly<Record<string, string>> = {
  black: '#000000',
  negro: '#000000',
  blue: '#2563EB',
  azul: '#2563EB',
  cyan: '#0891B2',
  cian: '#0891B2',
  green: '#16A34A',
  verde: '#16A34A',
  magenta: '#DB2777',
  red: '#DC2626',
  rojo: '#DC2626',
  white: '#FFFFFF',
  blanco: '#FFFFFF',
  yellow: '#CA8A04',
  amarillo: '#CA8A04',
};
/** Los ocho primeros colores por número, que son los de arriba, y los de la paleta de Excel. */
const INDEXADOS = (
  '000000 FFFFFF DC2626 16A34A 2563EB CA8A04 DB2777 0891B2 ' +
  '800000 008000 000080 808000 800080 008080 C0C0C0 808080 9999FF 993366 FFFFCC CCFFFF ' +
  '660066 FF8080 0066CC CCCCFF 000080 FF00FF FFFF00 00FFFF 800080 800000 008080 0000FF ' +
  '00CCFF CCFFFF CCFFCC FFFF99 99CCFF FF99CC CC99FF FFCC99 3366FF 33CCCC 99CC00 FFCC00 ' +
  'FF9900 FF6600 666699 969696 003366 339966 003300 333300 993300 993366 333399 333333'
).split(' ');

function colorDe(nombre: string): string | undefined {
  const propio = COLORES[nombre];
  if (propio) return propio;
  const m = /^color\s*(\d{1,2})$/.exec(nombre);
  const x = m ? INDEXADOS[Number(m[1]) - 1] : undefined;
  return x === undefined ? undefined : `#${x}`;
}

/** El idioma de `[$-C0A]`, por los diez bits bajos del identificador de Windows. */
export const IDIOMAS: Readonly<Record<number, string>> = {
  0x02: 'bg',
  0x03: 'ca',
  0x05: 'cs',
  0x06: 'da',
  0x07: 'de',
  0x08: 'el',
  0x09: 'en',
  0x0a: 'es',
  0x0b: 'fi',
  0x0c: 'fr',
  0x0e: 'hu',
  0x10: 'it',
  0x13: 'nl',
  0x14: 'nb',
  0x15: 'pl',
  0x16: 'pt',
  0x18: 'ro',
  0x1a: 'hr',
  0x1b: 'sk',
  0x1d: 'sv',
  0x22: 'uk',
  0x24: 'sl',
  0x25: 'et',
  0x26: 'lv',
  0x27: 'lt',
  0x2d: 'eu',
  0x3a: 'mt',
  0x3c: 'ga',
  0x56: 'gl',
};

/* ---------- Troceado ---------- */

type Digito = '0' | '#' | '?';
type Ficha =
  | { t: 'lit'; s: string }
  | { t: 'dig'; c: Digito }
  | { t: 'punto' | 'coma' | 'pct' | 'barra' | 'texto' | 'general' }
  /** «E+00»: el signo que se escribe siempre y las cifras del exponente. */
  | { t: 'exp'; mas: boolean; n: number }
  /** Una letra de fecha repetida `n` veces; `ap` guarda cómo se escribió. */
  | { t: 'fecha'; u: string; n: number; s: string }
  /** `[h]`, `[mm]`: el total, que no da la vuelta. */
  | { t: 'total'; u: string; n: number }
  /** «.00» detrás de los segundos. */
  | { t: 'decimas'; n: number };

interface Seccion {
  fichas: Ficha[];
  color?: string;
  condicion?: (n: number) => boolean;
  idioma?: string;
  clase: 'numero' | 'fecha' | 'general' | 'texto' | 'vacia';
}

/** Divide la máscara por los «;» que no van entre comillas, tras «\» ni entre corchetes. */
export function splitSections(mask: string): string[] {
  const out: string[] = [];
  let cur = '';
  for (let i = 0; i < mask.length; i++) {
    const ch = mask[i]!;
    if (ch === ';') {
      out.push(cur);
      cur = '';
      continue;
    }
    cur += ch;
    const cierre = ch === '"' ? '"' : ch === '[' ? ']' : '';
    if (cierre !== '') {
      while (i + 1 < mask.length && mask[i + 1] !== cierre) cur += mask[++i];
      if (i + 1 < mask.length) cur += mask[++i];
    } else if (ch === '\\' && i + 1 < mask.length) cur += mask[++i];
  }
  out.push(cur);
  return out;
}

const CONDICION_RE = /^\s*(<=|>=|<>|<|>|=)\s*(-?\d+(?:\.\d+)?(?:e[-+]?\d+)?)\s*$/i;

function condicionDe(inner: string): ((n: number) => boolean) | undefined {
  const m = CONDICION_RE.exec(inner);
  if (!m) return undefined;
  const ref = Number(m[2]);
  switch (m[1]) {
    case '<':
      return (n) => n < ref;
    case '>':
      return (n) => n > ref;
    case '<=':
      return (n) => n <= ref;
    case '>=':
      return (n) => n >= ref;
    case '<>':
      return (n) => n !== ref;
    default:
      return (n) => n === ref;
  }
}

/** Lo que va entre corchetes: un color, una condición, la moneda y el idioma, o el tiempo
 *  transcurrido. Lo que no es nada de eso se ignora, como en Excel. */
function corchete(sec: Seccion, inner: string): void {
  const clave = inner.trim().toLowerCase();
  const color = colorDe(clave);
  if (color !== undefined) {
    sec.color ??= color;
    return;
  }
  const cond = condicionDe(inner);
  if (cond) {
    sec.condicion ??= cond;
    return;
  }
  if (inner.startsWith('$')) {
    const guion = inner.lastIndexOf('-');
    const simbolo = guion < 0 ? inner.slice(1) : inner.slice(1, guion);
    if (simbolo !== '') sec.fichas.push({ t: 'lit', s: simbolo });
    const idioma =
      guion < 0 ? undefined : IDIOMAS[Number.parseInt(inner.slice(guion + 1), 16) & 0x3ff];
    if (idioma) sec.idioma = idioma;
    return;
  }
  if (/^(h+|m+|s+)$/.test(clave)) sec.fichas.push({ t: 'total', u: clave[0]!, n: clave.length });
}

/** Trocea una sección. */
function trocear(texto: string): Seccion {
  const sec: Seccion = { fichas: [], clase: 'numero' };
  const f = sec.fichas;
  const low = texto.toLowerCase();
  for (let i = 0; i < texto.length;) {
    const ch = texto[i]!;
    if (ch === '"' || ch === '[') {
      const j = texto.indexOf(ch === '"' ? '"' : ']', i + 1);
      const fin = j < 0 ? texto.length : j;
      const dentro = texto.slice(i + 1, fin);
      if (ch === '[') corchete(sec, dentro);
      else f.push({ t: 'lit', s: dentro });
      i = fin + 1;
      continue;
    }
    const resto = low.slice(i);
    const letras = /^(?:am\/pm|a\/p|general|y+|m+|d+|h+|s+)/.exec(resto)?.[0];
    const exp = /^e([-+])([0#?]+)/.exec(resto);
    if (ch === '\\' || ch === '_') {
      if (i + 1 < texto.length) f.push({ t: 'lit', s: ch === '_' ? ' ' : texto[i + 1]! });
      i += 2;
    } else if (ch === '*') i += 2;
    else if (exp) {
      f.push({ t: 'exp', mas: exp[1] === '+', n: exp[2]!.length });
      i += exp[0].length;
    } else if (letras === 'general') {
      f.push({ t: 'general' });
      i += 7;
    } else if (letras !== undefined) {
      const s = texto.slice(i, i + letras.length);
      f.push({ t: 'fecha', u: letras.includes('/') ? 'ap' : letras[0]!, n: letras.length, s });
      i += letras.length;
    } else {
      if (ch === '0' || ch === '#' || ch === '?') f.push({ t: 'dig', c: ch });
      else if (ch === '.') f.push({ t: 'punto' });
      else if (ch === ',') f.push({ t: 'coma' });
      else if (ch === '%') f.push({ t: 'pct' });
      else if (ch === '/') f.push({ t: 'barra' });
      else if (ch === '@') f.push({ t: 'texto' });
      else f.push({ t: 'lit', s: ch });
      i += 1;
    }
  }
  sec.clase = claseDe(sec);
  if (sec.clase === 'fecha') sec.fichas = conDecimas(f);
  else sec.fichas = f.map((x) => (x.t === 'fecha' ? { t: 'lit', s: x.s } : x));
  return sec;
}

function claseDe(sec: Seccion): Seccion['clase'] {
  const hay = (t: Ficha['t']): boolean => sec.fichas.some((x) => x.t === t);
  if (sec.fichas.every((x) => x.t === 'lit' && x.s.trim() === '')) return 'vacia';
  if (hay('total')) return 'fecha';
  const cifras = hay('dig');
  // Una «m» suelta entre cifras es un literal («0 m»); con cualquier otra letra, una fecha.
  if (sec.fichas.some((x) => x.t === 'fecha' && (x.u !== 'm' || !cifras) && x.u !== 'ap')) {
    return 'fecha';
  }
  if (hay('general')) return 'general';
  return hay('texto') && !cifras ? 'texto' : 'numero';
}

/** Junta el «.00» que sigue a los segundos en una ficha: es parte de la hora. */
function conDecimas(f: Ficha[]): Ficha[] {
  const out: Ficha[] = [];
  for (let i = 0; i < f.length; i++) {
    const x = f[i]!;
    const antes = out[out.length - 1];
    const segundos = antes && (antes.t === 'fecha' || antes.t === 'total') && antes.u === 's';
    if (x.t === 'punto' && segundos) {
      let n = 0;
      while (f[i + 1 + n]?.t === 'dig') n++;
      if (n > 0) {
        out.push({ t: 'decimas', n: Math.min(n, 3) });
        i += n;
        continue;
      }
    }
    out.push(x);
  }
  return out;
}

const CACHE = new Map<string, Seccion[]>();

function seccionesDe(mask: string): Seccion[] {
  let s = CACHE.get(mask);
  if (!s) {
    s = splitSections(mask).map(trocear);
    if (CACHE.size > 500) CACHE.clear();
    CACHE.set(mask, s);
  }
  return s;
}

/* ---------- Números ---------- */

/**
 * La parte entera (sin ceros delante; '' si es 0) y `dec` decimales de un número ≥ 0,
 * redondeando la mitad hacia arriba sobre sus 15 cifras significativas, que es lo que Excel
 * guarda y enseña: 1,005 con dos decimales es 1,01 aunque el binario se quede debajo.
 */
export function cifras(n: number, dec: number): { ent: string; frac: string } {
  const [mantisa, e] = n.toExponential(14).split('e') as [string, string];
  let d = mantisa.replace('.', '');
  let punto = Number(e) + 1; // cuántas cifras van antes de la coma
  if (punto < 1) {
    d = '0'.repeat(Math.min(1 - punto, dec + 2)) + d;
    punto = 1;
  }
  const corte = punto + dec;
  if (corte >= d.length) d = d.padEnd(corte, '0');
  else {
    const sube = d[corte]! >= '5';
    d = d.slice(0, corte);
    if (sube) {
      let i = corte - 1;
      while (i >= 0 && d[i] === '9') i--;
      d = (i < 0 ? '1' : d.slice(0, i) + String(Number(d[i]) + 1)) + '0'.repeat(corte - 1 - i);
      if (i < 0) punto += 1;
    }
  }
  return { ent: d.slice(0, punto).replace(/^0+/, ''), frac: d.slice(punto) };
}

/**
 * Reparte las cifras enteras entre sus marcadores, de derecha a izquierda; el primero se
 * lleva las que sobran. Un marcador sin cifra es un 0, un espacio («?») o nada («#»).
 */
function repartirEntero(ent: string, marcas: readonly Digito[], miles: string): string[] {
  const out: string[] = Array.from({ length: marcas.length }, () => '');
  let puestas = 0;
  const separa = (): string => (miles !== '' && puestas > 0 && puestas % 3 === 0 ? miles : '');
  for (let k = marcas.length - 1; k >= 0; k--) {
    const quedan = ent.length - puestas;
    if (quedan <= 0) {
      if (marcas[k] === '#') continue;
      const sep = separa();
      out[k] = marcas[k] === '0' ? `0${sep}` : `${' '.repeat(sep.length)} `;
      puestas += 1;
      continue;
    }
    for (let j = k === 0 ? quedan : 1; j > 0; j--) {
      const sep = separa();
      out[k] = ent[ent.length - 1 - puestas]! + sep + out[k]!;
      puestas += 1;
    }
  }
  return out;
}

/** Los decimales, uno por marcador: el cero final que cae en un «#» no se escribe y el que
 *  cae en un «?» es un espacio. */
function repartirDecimales(frac: string, marcas: readonly Digito[]): string[] {
  const out = marcas.map((_m, i) => frac[i] ?? '0');
  for (let k = marcas.length - 1; k >= 0 && out[k] === '0' && marcas[k] !== '0'; k--) {
    out[k] = marcas[k] === '?' ? ' ' : '';
  }
  return out;
}

const esDig = (x: Ficha | undefined): x is { t: 'dig'; c: Digito } => x?.t === 'dig';

/** Los marcadores de la parte entera y de la decimal, y qué dicen las comas. */
function planNumero(f: readonly Ficha[]) {
  const punto = f.findIndex((x) => x.t === 'punto');
  const ent = f.slice(0, punto < 0 ? f.length : punto);
  const primera = f.findIndex(esDig);
  const ultima = f.findLastIndex(esDig);
  const finEntero = ent.findLastIndex(esDig);
  let miles = false;
  let escala = 0;
  f.forEach((x, i) => {
    // Entre las cifras enteras separa los miles; pegada al final —del entero o de los
    // decimales— divide por mil.
    if (x.t !== 'coma' || primera < 0 || i < primera) return;
    if (i < finEntero) miles = true;
    else if (i > ultima || i < ent.length) escala += 1;
  });
  return {
    ent: ent.filter(esDig).map((x) => x.c),
    dec:
      punto < 0
        ? []
        : f
            .slice(punto)
            .filter(esDig)
            .map((x) => x.c),
    miles,
    escala,
  };
}

function formatNumero(f: readonly Ficha[], n: number, r: Region): string {
  if (f.some((x, i) => x.t === 'barra' && esDig(f[i - 1]))) {
    const x = formatFraccion(f, n, r);
    if (x !== undefined) return x;
  }
  const plan = planNumero(f);
  const pct = f.filter((x) => x.t === 'pct').length;
  let v = (n * 100 ** pct) / 1000 ** plan.escala;
  if (!Number.isFinite(v)) return formatNumber(v); // «0%%%%%» con un 1E+300
  const exp = f.find((x) => x.t === 'exp');
  let e = 0;
  if (exp && v > 0) {
    // «##0.0E+0» es de ingeniería: el exponente va de tres en tres, los enteros que haya.
    const paso = Math.max(plan.ent.length, 1);
    const orden = (x: number): number =>
      Math.floor(Number(x.toExponential(14).split('e')[1]) / paso) * paso;
    e = orden(v);
    const m = cifras(escalado(v, -e), plan.dec.length);
    if (m.ent.length > paso) e += paso;
    v = escalado(v, -e);
  }
  const { ent, frac } = cifras(v, plan.dec.length);
  const enteros = repartirEntero(ent, plan.ent, plan.miles ? r.miles : '');
  const decimales = repartirDecimales(frac, plan.dec);
  let i = 0;
  let j = 0;
  let conPunto = false;
  let out = '';
  for (const x of f) {
    switch (x.t) {
      case 'lit':
        out += x.s;
        break;
      case 'dig':
        out += conPunto ? decimales[j++]! : enteros[i++]!;
        break;
      case 'punto':
        if (!conPunto && plan.ent.length === 0) out += ent; // «.00» sin sitio para el entero
        out += conPunto ? '.' : r.decimal;
        conPunto = true;
        break;
      case 'pct':
        out += '%';
        break;
      case 'barra':
        out += '/';
        break;
      case 'exp':
        out += `E${e < 0 ? '-' : x.mas ? '+' : ''}${String(Math.abs(e)).padStart(x.n, '0')}`;
        break;
      default:
        break; // comas, ya contadas
    }
  }
  return out;
}

/** n·10^e sin el ruido de multiplicar por una potencia inexacta. */
function escalado(n: number, e: number): number {
  const [m, x] = n.toExponential(14).split('e') as [string, string];
  return Number(`${m}e${Number(x) + e}`);
}

/** La fracción más cercana a `x` con denominador de 1 a `tope`. */
function fraccion(x: number, tope: number): [number, number] {
  let mejor: [number, number] = [Math.round(x), 1];
  let error = Math.abs(x - mejor[0]);
  for (let q = 2; q <= tope && error > 1e-12; q++) {
    const p = Math.round(x * q);
    const e = Math.abs(x - p / q);
    if (e < error - 1e-12) {
      mejor = [p, q];
      error = e;
    }
  }
  return mejor;
}

/** «# ?/?», «# ??/??», «?/?» o «# ?/8». undefined si lo de detrás de la barra no es nada. */
function formatFraccion(f: readonly Ficha[], n: number, r: Region): string | undefined {
  const barra = f.findIndex((x, i) => x.t === 'barra' && esDig(f[i - 1]));
  let ini = barra;
  while (esDig(f[ini - 1])) ini--;
  let fin = barra + 1;
  let fijo = '';
  while (esDig(f[fin]) || (f[fin]?.t === 'lit' && /^\d$/.test((f[fin] as { s: string }).s))) {
    const x = f[fin] as { t: string; s?: string };
    fijo += x.s ?? '0';
    fin++;
  }
  if (fin === barra + 1) return undefined;
  const marcas = fin - barra - 1;
  const den = Number(fijo);
  const antes = f.slice(0, ini);
  const conEntero = antes.some(esDig);
  let ent = conEntero ? Math.floor(n) : 0;
  const parte = n - ent;
  let [p, q] =
    den > 0 ? [Math.round(parte * den), den] : fraccion(parte, 10 ** Math.min(marcas, 4) - 1);
  if (conEntero && p === q) {
    ent += 1;
    p = 0;
  }
  const cero = conEntero && p === 0;
  if (conEntero && p === 0 && den === 0) q = 1;
  const nMarcas = barra - ini;
  const izq = conEntero
    ? formatNumero(antes, ent, r)
    : antes.map((x) => (x.t === 'lit' ? x.s : '')).join('');
  const medio = cero
    ? ' '.repeat(nMarcas + 1 + marcas)
    : `${relleno(String(p), f.slice(ini, barra), true)}/${relleno(String(q), f.slice(barra + 1, fin), false)}`;
  const dcha = f.slice(fin);
  return (
    izq + medio + (dcha.length > 0 ? dcha.map((x) => (x.t === 'lit' ? x.s : '')).join('') : '')
  );
}

/** Un numerador o un denominador en el hueco de sus marcadores. */
function relleno(s: string, marcas: readonly Ficha[], izquierda: boolean): string {
  const falta = marcas.length - s.length;
  if (falta <= 0) return s;
  const c = marcas.some((x) => esDig(x) && x.c === '0')
    ? '0'
    : marcas.some((x) => esDig(x) && x.c === '?')
      ? ' '
      : '';
  return izquierda ? c.repeat(falta) + s : s + (c === ' ' ? c.repeat(falta) : '');
}

/* ---------- Fechas ---------- */

const NOMBRES = new Map<string, Intl.DateTimeFormat>();

/** El nombre de un mes o de un día en un idioma. `conDia`: el mes entero va con su día, que
 *  en varios idiomas lo declina («5 stycznia», pero «styczeń»). */
export function nombre(
  idioma: string,
  que: 'month' | 'weekday',
  estilo: 'long' | 'short',
  ms: number,
  conDia: boolean,
): string {
  const k = `${idioma}|${que}|${estilo}|${conDia}`;
  let f = NOMBRES.get(k);
  if (!f) {
    f = new Intl.DateTimeFormat(idioma, {
      [que]: estilo,
      ...(conDia ? { day: 'numeric' } : {}),
      timeZone: 'UTC',
    });
    NOMBRES.set(k, f);
  }
  const p = f.formatToParts(new Date(ms)).find((x) => x.type === que)?.value ?? '';
  // En búlgaro el mes corto es un número.
  if (/\d/.test(p)) return nombre(idioma, que, 'long', ms, false).slice(0, 3);
  return p.replace(/\.$/, '').replace(/^(?:de |d’)/, ''); // el catalán trae la preposición
}

/** ¿Es la «m» de la posición `i` un minuto? Lo es detrás de una hora o delante de unos
 *  segundos. */
function esMinuto(f: readonly Ficha[], i: number): boolean {
  const unidad = (x: Ficha): string | undefined =>
    (x.t === 'fecha' && x.u !== 'ap') || x.t === 'total' ? x.u : undefined;
  const antes = f
    .slice(0, i)
    .map(unidad)
    .findLast((u) => u !== undefined);
  const despues = f
    .slice(i + 1)
    .map(unidad)
    .find((u) => u !== undefined);
  return antes === 'h' || despues === 's';
}

function formatFecha(sec: Seccion, serial: number, r: Region): string {
  const f = sec.fichas;
  const conTotal = f.some((x) => x.t === 'total');
  if (!conTotal && (serial < 0 || serial >= MAX_SERIAL + 1)) return numeroGeneral(serial, r);
  const decimas = Math.max(0, ...f.map((x) => (x.t === 'decimas' ? x.n : 0)));
  // En la unidad más pequeña que se ve por debajo del segundo, redondeada: el ruido binario
  // de 10:30 no puede dar 10:29:59.
  const u = 10 ** decimas;
  let dia = Math.floor(Math.abs(serial));
  let t = Math.round((Math.abs(serial) - dia) * SECS_PER_DAY * u);
  if (t >= SECS_PER_DAY * u) {
    t = 0;
    dia += 1;
  }
  const seg = Math.floor(t / u);
  const { y, m, d } = ymdFromSerial(dia);
  const h = Math.floor(seg / 3600);
  const min = Math.floor(seg / 60) % 60;
  const doce = f.some((x) => x.t === 'fecha' && x.u === 'ap');
  const conDia = f.some((x) => x.t === 'fecha' && x.u === 'd' && x.n <= 2);
  const idioma = sec.idioma ?? r.idioma;
  const dos = (v: number, n: number): string => String(v).padStart(n >= 2 ? 2 : 1, '0');
  const ms = Date.UTC(2023, m - 1, 1);
  const una = (x: Ficha, i: number): string => {
    switch (x.t) {
      case 'lit':
        return x.s;
      case 'dig':
        return x.c;
      case 'punto':
        return '.';
      case 'coma':
        return ',';
      case 'barra':
        return '/';
      case 'pct':
        return '%';
      case 'decimas':
        return (
          r.decimal +
          String(t % u)
            .padStart(decimas, '0')
            .slice(0, x.n)
        );
      case 'total': {
        const total = dia * SECS_PER_DAY + seg;
        const v = x.u === 'h' ? total / 3600 : x.u === 'm' ? total / 60 : total;
        return String(Math.floor(v)).padStart(x.n, '0');
      }
      case 'fecha':
        break;
      default:
        return '';
    }
    switch (x.u) {
      case 'y':
        return x.n <= 2 ? dos(y % 100, 2) : String(y).padStart(4, '0');
      case 'm':
        if (x.n <= 2 && esMinuto(f, i)) return dos(min, x.n);
        if (x.n <= 2) return dos(m, x.n);
        if (x.n === 5) return nombre(idioma, 'month', 'long', ms, false).slice(0, 1).toUpperCase();
        return nombre(idioma, 'month', x.n === 3 ? 'short' : 'long', ms, conDia && x.n !== 3);
      case 'd': {
        if (x.n <= 2) return dos(d, x.n);
        // 1 de enero de 2023 fue domingo.
        const domingo = Date.UTC(2023, 0, 1 + dowSun(dia));
        return nombre(idioma, 'weekday', x.n === 3 ? 'short' : 'long', domingo, false);
      }
      case 'h':
        return dos(doce ? h % 12 || 12 : h, x.n);
      case 's':
        return dos(seg % 60, x.n);
      default: {
        const marca = x.n === 3 ? (h < 12 ? 'a' : 'p') : h < 12 ? 'am' : 'pm';
        return x.s[0] === x.s[0]!.toUpperCase() ? marca.toUpperCase() : marca;
      }
    }
  };
  return (serial < 0 ? '-' : '') + f.map(una).join('');
}

/* ---------- Entrada ---------- */

/** Un número en formato General, con el decimal de la región. */
export function numeroGeneral(n: number, r: Region): string {
  return r.decimal === '.' ? formatNumber(n) : formatNumber(n).replace('.', r.decimal);
}

/** ¿Se queda en cero al redondearlo a lo que enseña la sección? */
function quedaEnCero(sec: Seccion, m: number, r: Region): boolean {
  if (m >= 1 && !sec.fichas.some((x) => x.t === 'coma')) return false;
  const sin = sec.fichas.filter((x) => x.t !== 'lit');
  return sec.clase === 'numero' && sin.some(esDig) && !/[1-9]/.test(formatNumero(sin, m, r));
}

/** Aplica una máscara a un número. */
export function conMascara(mask: string, n: number, r: Region = REGION_CANONICA): Enmascarado {
  if (!Number.isFinite(n)) return { text: formatNumber(n) };
  const todas = seccionesDe(mask);
  // La de texto no es para números: la cuarta, o la última si lleva la «@».
  const ultima = todas[todas.length - 1]!;
  const secs = todas.slice(0, ultima.clase === 'texto' || todas.length > 3 ? -1 : undefined);
  if (secs.length === 0) return { text: numeroGeneral(n, r) };
  let sec: Seccion | undefined;
  // ¿Hay que escribir el signo, o ya lo dice la sección?
  let signo = n < 0;
  if (secs.some((s) => s.condicion)) {
    sec = secs.find((s) => s.condicion?.(n)) ?? secs.find((s) => !s.condicion);
    if (!sec) return { text: numeroGeneral(n, r) };
  } else if (n < 0 && secs.length > 1) {
    sec = secs[1]!;
    signo = false;
  } else sec = (n === 0 ? secs[2] : undefined) ?? secs[0]!;
  const m = Math.abs(n);
  let text: string;
  if (sec.clase === 'vacia') {
    text = sec.fichas.map((x) => (x.t === 'lit' ? x.s : '')).join('');
    signo = false;
  } else if (sec.clase === 'fecha') {
    text = formatFecha(sec, n, r);
    signo = false;
  } else if (sec.clase === 'general') {
    text = sec.fichas
      .map((x) => (x.t === 'general' ? numeroGeneral(m, r) : x.t === 'lit' ? x.s : ''))
      .join('');
  } else text = formatNumero(sec.fichas, m, r);
  // «[<0]-0» ya escribe el suyo, y un cero redondeado no lo lleva: -0,4 sin decimales es 0.
  if (signo && !text.trimStart().startsWith('-') && !quedaEnCero(sec, m, r)) text = `-${text}`;
  return sec.color === undefined ? { text } : { text, color: sec.color };
}

/** Aplica una máscara a un texto: la sección de la «@», o el texto tal cual si no la hay. */
export function textoConMascara(mask: string, s: string): Enmascarado {
  const todas = seccionesDe(mask);
  const sec = todas.length > 3 ? todas[3]! : todas[todas.length - 1]!;
  if (todas.length <= 3 && sec.clase !== 'texto') return { text: s };
  const text = sec.fichas.map((x) => (x.t === 'texto' ? s : x.t === 'lit' ? x.s : '')).join('');
  return sec.color === undefined ? { text } : { text, color: sec.color };
}

/** Si una máscara enseña el número como una fecha o una hora, o como un porcentaje. */
export function claseDeMascara(mask: string): 'fecha' | 'porcentaje' | '' {
  const sec = seccionesDe(mask)[0];
  if (sec?.clase === 'fecha') return 'fecha';
  return sec?.fichas.some((x) => x.t === 'pct') ? 'porcentaje' : '';
}
