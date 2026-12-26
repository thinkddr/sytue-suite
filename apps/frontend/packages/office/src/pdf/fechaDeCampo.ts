/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El día que hay escrito en un campo de fecha y cómo se escribe otro, con el patrón del
 * impreso («dd/mm/yyyy», «d-mmm-yy h:MM tt»). Es para el calendario: quien decide si una
 * fecha vale es el motor, y esto lee y escribe como él (`pdfformfecha.go`, con los mismos
 * casos de prueba en `fechas.json`).
 */
import type { Campo } from './api';

/** Un campo de la fecha, o un texto que se escribe tal cual (`campo` vacío). */
interface Pieza {
  /** El día de la semana es `D` y el mes con nombre, `N`; lo demás, la letra del patrón. */
  campo: string;
  largo: number;
  texto: string;
}

const MESES =
  'January February March April May June July August September October November December'.split(
    ' ',
  );
const DIAS = 'Sunday Monday Tuesday Wednesday Thursday Friday Saturday'.split(' ');
const TOPE = 64;

function piezasDe(patron: string): Pieza[] {
  if (patron.length > TOPE) return [];
  const out: Pieza[] = [];
  for (const [todo, escapada] of patron.matchAll(/\\(.)|(?:d+|m+|yy+|H+|h+|M+|s+|t+)|./gsu)) {
    const letra = todo[0]!;
    const n = todo.length;
    const ultima = out.at(-1);
    if (escapada === undefined && (n > 1 || /[dmHhMst]/.test(letra)))
      out.push(
        letra === 'y'
          ? { campo: 'y', largo: n > 2 ? 4 : 2, texto: '' }
          : n > 2 && (letra === 'd' || letra === 'm')
            ? { campo: letra === 'd' ? 'D' : 'N', largo: Math.min(n, 4), texto: '' }
            : { campo: letra, largo: Math.min(n, 2), texto: '' },
      );
    else if (ultima?.campo === '') ultima.texto += escapada ?? todo;
    else out.push({ campo: '', largo: 0, texto: escapada ?? todo });
  }
  return out;
}

/** Si lo que se escribe en él se puede elegir en un calendario. */
export const eligeDia = (c: Campo): boolean =>
  c.tipo === 'texto' &&
  !c.varias_lineas &&
  !c.solo_lectura &&
  !c.calculado &&
  c.formato?.clase === 'fecha' &&
  piezasDe(c.formato.patron ?? '').some((p) => 'dmNy'.includes(p.campo || '-'));

const fechaUTC = (ano: number, mes: number, dia: number, h = 0, m = 0, s = 0): Date => {
  const d = new Date(Date.UTC(2000, 0, 1, h, m, s));
  d.setUTCFullYear(ano, mes - 1, dia); // `Date.UTC` toma el año 26 por 1926
  return d;
};

function escribir(piezas: readonly Pieza[], f: Date): string {
  const dos = (n: number, largo: number) => String(n).padStart(largo, '0');
  const nombre = (n: string, largo: number) => (largo === 3 ? n.slice(0, 3) : n);
  return piezas
    .map(({ campo, largo, texto }) => {
      switch (campo) {
        case 'd':
          return dos(f.getUTCDate(), largo);
        case 'D':
          return nombre(DIAS[f.getUTCDay()]!, largo);
        case 'm':
          return dos(f.getUTCMonth() + 1, largo);
        case 'N':
          return nombre(MESES[f.getUTCMonth()]!, largo);
        case 'y':
          return dos(largo === 2 ? f.getUTCFullYear() % 100 : f.getUTCFullYear(), largo);
        case 'H':
          return dos(f.getUTCHours(), largo);
        case 'h':
          return dos(f.getUTCHours() % 12 || 12, largo);
        case 'M':
          return dos(f.getUTCMinutes(), largo);
        case 's':
          return dos(f.getUTCSeconds(), largo);
        case 't':
          return (f.getUTCHours() < 12 ? 'am' : 'pm').slice(0, largo);
      }
      return texto;
    })
    .join('');
}

/** Los números y las palabras de un texto; lo demás separa. */
const trozos = (texto: string) => ({
  numeros: texto.match(/[0-9]+/g) ?? [],
  palabras: (texto.match(/\p{L}+/gu) ?? []).map((p) => p.toLowerCase()),
});

/** Su sitio entre unos nombres, entero o por sus tres primeras letras en adelante. */
const cual = (p: string, nombres: readonly string[]) =>
  p.length < 3 ? -1 : nombres.findIndex((n) => n.toLowerCase().startsWith(p));

/** Cuántos números puede traer: todos, sin los segundos, o sin la hora si va detrás. */
function cuentaBien(n: number, orden: readonly string[]): boolean {
  const total = orden.length;
  const hora = orden.findIndex((c) => 'HhMs'.includes(c));
  return (
    n === total ||
    (total > 1 && orden.at(-1) === 's' && n === total - 1) ||
    (hora > 0 && n === hora)
  );
}

function leer(piezas: readonly Pieza[], texto: string): Date | null {
  if (piezas.length === 0 || texto.length > TOPE) return null;
  const { numeros, palabras } = trozos(texto);
  const propias = trozos(piezas.map((p) => (p.campo ? ' ' : p.texto)).join('')).palabras;
  const conMarca = piezas.some((p) => 'HhMst'.includes(p.campo || '-'));
  const f: Record<string, number> = { y: 2000, m: 1, d: 1, H: 0, M: 0, s: 0 };
  let marca = '';
  let meses = 0;
  for (const p of palabras.filter((x) => !propias.includes(x))) {
    const mes = piezas.some((x) => x.campo === 'N') ? cual(p, MESES) : -1;
    if (mes >= 0) {
      f.m = mes + 1;
      meses++;
    } else if (conMarca && /^[ap]m?$/.test(p)) marca = p[0]!;
    else if (cual(p, DIAS) < 0) return null;
  }
  // Escrito con letras, el mes no gasta un número.
  const orden = piezas.flatMap(({ campo: c }) =>
    c === 'N' ? (meses ? [] : ['m']) : 'dmyHhMs'.includes(c || '-') ? [c === 'h' ? 'H' : c] : [],
  );
  if (meses > 1 || !cuentaBien(numeros.length, orden)) return null;
  for (const [i, n] of numeros.entries()) {
    const c = orden[i]!;
    if (c === 'y' ? n.length === 3 || n.length > 4 : n.length > 2) return null;
    f[c] = Number(n) + (c === 'y' && n.length < 3 ? (Number(n) < 50 ? 2000 : 1900) : 0);
  }
  if (marca && (f.H! < 1 || f.H! > 12)) return null;
  if (marca) f.H = (f.H! % 12) + (marca === 'p' ? 12 : 0);
  if (f.H! > 23 || f.M! > 59 || f.s! > 59) return null;
  const d = fechaUTC(f.y!, f.m!, f.d!, f.H, f.M, f.s);
  return d.getUTCDate() === f.d && d.getUTCMonth() + 1 === f.m ? d : null;
}

/** Con su patrón y, si no sale, como la guardan otros programas («2026-12-31T14:30»). */
export function fechaEscrita(patron: string, escrito: string): Date | null {
  const iso = /^\s*(\d{4}-\d{2}-\d{2})(?:[T ](\d{2}:\d{2}(?::\d{2})?))?/.exec(escrito);
  return (
    leer(piezasDe(patron), escrito) ??
    (iso && leer(piezasDe('yyyy-mm-dd HH:MM:ss'), `${iso[1]} ${iso[2] ?? ''}`))
  );
}

/** Ese día (`AAAA-MM-DD`) con el patrón; la hora sigue siendo la que hubiera. */
export function conDia(patron: string, escrito: string, dia: string): string {
  const [ano, mes, d] = dia.split('-').map(Number);
  const antes = fechaEscrita(patron, escrito);
  return escribir(
    piezasDe(patron),
    fechaUTC(ano!, mes!, d!, antes?.getUTCHours(), antes?.getUTCMinutes(), antes?.getUTCSeconds()),
  );
}
