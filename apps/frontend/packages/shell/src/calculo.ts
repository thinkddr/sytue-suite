/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La calculadora de la búsqueda: «1250*1,21» en ⌘K da 1512,5. Es el gemelo de
 * `apps/nucleo/buscar/calculo.go`, y los dos leen los mismos casos de
 * `testdata/calculos.json`.
 *
 * Es un analizador escrito a mano y no evalúa código: solo entiende números, + - * / ^,
 * paréntesis y el tanto por ciento. Y prefiere callar: lo que se escribe ahí es casi
 * siempre una búsqueda, así que una resta o una división sueltas («24-7», «2026-12-22»,
 * «22/12», un teléfono) no se calculan si no lo pide un signo igual («24-7=»).
 */
import { formatNumber, intlTag, type Locale } from '@sytue/i18n';

/** Caracteres: más es un texto pegado, no una cuenta. */
const MAX_CALCULO = 200;
/** Paréntesis y potencias unos dentro de otros. */
const MAX_ANIDADO = 32;
/** A partir de aquí un número de JavaScript ya no da las unidades exactas. */
const TOPE_RESULTADO = 1e15;

type Operador = '+' | '-' | '*' | '/' | '^' | '(' | ')' | '%';
type Pieza = number | Operador;
/** `porCen` es «21%» tal cual: tras + o - se aplica a lo de su izquierda. */
interface Valor {
  n: number;
  porCen?: boolean;
}

const OPERADORES: Record<string, Operador> = {
  '+': '+',
  '-': '-',
  '−': '-',
  '*': '*',
  '×': '*',
  '·': '*',
  '/': '/',
  '÷': '/',
  '^': '^',
  '(': '(',
  ')': ')',
  '%': '%',
};

/**
 * Resuelve la cuenta que haya escrita, con `decimal` como separador del idioma. `null` si
 * no es una cuenta, está a medias, divide entre cero o no cabe en lo que un número de
 * JavaScript dice con exactitud.
 */
export function calcular(escrito: string, decimal: string): number | null {
  let texto = escrito.trim();
  if (Array.from(texto).length > MAX_CALCULO) return null;
  let pedida = false;
  if (texto.endsWith('=')) [texto, pedida] = [texto.slice(0, -1), true];
  else if (texto.startsWith('=')) [texto, pedida] = [texto.slice(1), true];
  const piezas = trocear(texto, decimal);
  if (!piezas || piezas.length === 0) return null;
  const v = resolver(piezas, pedida);
  return v === null ? null : redondear(v);
}

/** El resultado sin separadores de millar y con el decimal del idioma: lo que se copia. */
export function textoDelCalculo(v: number, decimal: string): string {
  const s = String(v);
  // Por debajo de una millonésima `String` pasa a exponente («1e-7»).
  return (s.includes('e') ? v.toFixed(10).replace(/0+$/, '') : s).replace('.', decimal);
}

/** Lo que enseña la paleta y lo que se copia; `null` si no hay ninguna cuenta. */
export function calculoDe(locale: Locale, texto: string): { valor: string; copia: string } | null {
  // La mayoría de lo que se teclea no lleva ni una cifra: ni se mira el idioma.
  if (!/\d/.test(texto)) return null;
  const decimal =
    new Intl.NumberFormat(intlTag(locale)).formatToParts(1.5).find((p) => p.type === 'decimal')
      ?.value ?? '.';
  const v = calcular(texto, decimal);
  if (v === null) return null;
  return {
    valor: formatNumber(locale, v, { maximumFractionDigits: 10 }),
    copia: textoDelCalculo(v, decimal),
  };
}

/**
 * Doce cifras significativas y diez decimales como mucho: se come el 0,30000000000000004
 * sin inventar precisión.
 */
function redondear(v: number): number | null {
  const abs = Math.abs(v);
  if (Number.isNaN(v) || abs >= TOPE_RESULTADO) return null;
  let escala = 1e10;
  for (let p = 100; p <= abs && escala > 1; p *= 10) escala /= 10;
  const r = Math.floor(abs * escala + 0.5) / escala;
  // Un cero que no lo es (1/10^20) sería mentira.
  if (r === 0) return abs === 0 ? 0 : null;
  return v < 0 ? -r : r;
}

function trocear(texto: string, decimal: string): Pieza[] | null {
  const piezas: Pieza[] = [];
  // Los espacios duros son los que Intl pone entre millares y llegan al pegar un importe.
  // Un espacio normal no cuenta: «600 123 456» es un teléfono.
  const trozo = /[\d.,](?:[\d.,]|[\u00a0\u202f\u2009](?=\d))*| +|./gsu;
  for (const [s] of texto.matchAll(trozo)) {
    if (s.startsWith(' ')) continue;
    if (/^[\d.,]/.test(s)) {
      const n = leerNumero(s, decimal);
      if (n === null) return null;
      piezas.push(n);
      continue;
    }
    const op = OPERADORES[s];
    if (!op) return null;
    piezas.push(op);
  }
  return piezas;
}

/**
 * Manda el separador del idioma y se admite el otro cuando no hay duda, porque el teclado
 * numérico escribe el que trae la tecla: en español «1.234» son mil doscientos treinta y
 * cuatro y «12.5», doce y medio.
 */
function leerNumero(escrito: string, decimal: string): number | null {
  const s = escrito.replace(/[^\d]/g, (c) =>
    c === decimal ? '.' : c === '.' || c === ',' ? ',' : '_',
  );
  if (/^(\d+(\.\d+)?|\.\d+)$/.test(s)) return Number(s);
  if (/^[1-9]\d{0,2}((,\d{3})+|(_\d{3})+)(\.\d+)?$/.test(s)) return Number(s.replace(/[,_]/g, ''));
  if (/^\d+,\d+$/.test(s)) return Number(s.replace(',', '.'));
  return null;
}

/** El descenso recursivo. Cada función devuelve `null` en cuanto algo no es una cuenta. */
function resolver(piezas: readonly Pieza[], pedida: boolean): number | null {
  let i = 0;
  let anidado = 0;
  let dentro = 0;
  let ops = 0;
  // Se pone en cuanto aparece algo que en una búsqueda normal no sale: una suma, un
  // producto, una potencia. Un paréntesis dentro de una cuenta mayor también cuenta.
  let clara = false;
  const niveles = [false, false];

  const mira = (cuales: string): Operador | null => {
    const p = piezas[i];
    return typeof p === 'string' && cuales.includes(p) ? p : null;
  };
  const operador = (cuales: string): Operador | null => {
    const op = mira(cuales);
    if (op) {
      i++;
      ops++;
      clara ||= op !== '-' && op !== '/';
      niveles[Math.min(dentro, 1)] = true;
    }
    return op;
  };
  const cabe = (n: number): Valor | null => (Number.isFinite(n) ? { n } : null);

  function suma(): Valor | null {
    let a = producto();
    while (a) {
      const op = operador('+-');
      if (!op) break;
      const b = producto();
      if (!b) return null;
      const n = b.porCen ? b.n * a.n : b.n;
      a = cabe(op === '-' ? a.n - n : a.n + n);
    }
    return a;
  }

  function producto(): Valor | null {
    let a = signo();
    while (a) {
      const op = operador('*/');
      if (!op) break;
      const b = signo();
      if (!b || (op === '/' && b.n === 0)) return null;
      a = cabe(op === '/' ? a.n / b.n : a.n * b.n);
    }
    return a;
  }

  /** UN signo delante de un valor («5*-3»); dos seguidos no son una cuenta. */
  function signo(): Valor | null {
    if (++anidado > MAX_ANIDADO) return null;
    const op = mira('+-');
    if (op) {
      i++;
      if (mira('+-')) return null;
    }
    const v = potencia();
    anidado--;
    return v && op === '-' ? { ...v, n: -v.n } : v;
  }

  /** Liga más que el signo de su izquierda (-2^2 es -4) y se asocia por la derecha. */
  function potencia(): Valor | null {
    const base = valor();
    if (!base || !operador('^')) return base;
    const exponente = signo();
    return exponente && cabe(base.n ** exponente.n);
  }

  function valor(): Valor | null {
    const p = piezas[i++];
    let v: Valor;
    if (typeof p === 'number') v = { n: p };
    else if (p === '(') {
      dentro++;
      const d = suma();
      dentro--;
      if (!d || !mira(')')) return null;
      i++;
      v = { n: d.n };
    } else return null;
    if (mira('%')) {
      i++;
      v = { n: v.n / 100, porCen: true };
    }
    return v;
  }

  const v = suma();
  if (!v || i !== piezas.length || ops === 0) return null;
  return pedida || clara || (niveles[0] && niveles[1]) ? v.n : null;
}
