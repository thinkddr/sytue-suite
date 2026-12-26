/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las listas del texto que se está escribiendo: una viñeta o un número delante de cada párrafo,
 * con un tabulador detrás. Lo que ya está en la página lo cambia el motor
 * (`apps/nucleo/pdf/pdftextolistas.go`), y los dos pasan los casos de `testdata/listas.json`.
 *
 * Las posiciones se cuentan en caracteres Unicode, como las del motor.
 */
import { cuantos, letrasEn } from './textosDePagina';

/** Le quita al texto lo que lo hace una lista. */
export const SIN_LISTA = 'no';

/** Las que se ofrecen: una viñeta, o cómo es el primero de sus números. */
export const VINETAS = ['•', '◦', '▪', '–'] as const;
export const NUMERACIONES = ['1.', '1)', '(1)', 'a)', 'A.', 'i.', 'I.'] as const;

/** Delante de un párrafo, donde estaban esos caracteres, va eso. */
export interface PuntoCambiado {
  en: number;
  quita: number;
  pone: string;
}

const ANCHO_CERO = /^[\u200b\ufeff]+|[\u200b\ufeff]+$/g;
const sinAncho = (s: string) => s.replace(ANCHO_CERO, '');

function partesDelPunto(s: string): [delante: string, numero: string, detras: string] | null {
  const m = /^(\(?)(.+)([.)])$/su.exec(s);
  return !m || (m[1] && m[3] !== ')') ? null : [m[1]!, m[2]!, m[3]!];
}

function enLetras(k: number): string {
  let s = '';
  for (; k > 0; k = Math.floor((k - 1) / 26)) s = String.fromCharCode(97 + ((k - 1) % 26)) + s;
  return s;
}

const ROMANOS: [number, string][] = [
  [1000, 'm'],
  [900, 'cm'],
  [500, 'd'],
  [400, 'cd'],
  [100, 'c'],
  [90, 'xc'],
  [50, 'l'],
  [40, 'xl'],
  [10, 'x'],
  [9, 'ix'],
  [5, 'v'],
  [4, 'iv'],
  [1, 'i'],
];
function enRomanos(k: number): string {
  let s = '';
  for (const [n, letras] of ROMANOS) for (; k >= n; k -= n) s += letras;
  return s;
}

/** El número k de una lista como esa, o su viñeta. */
export function puntoDeLista(lista: string, k: number): string {
  const [delante, primero, detras] = partesDelPunto(lista) ?? ['', '', ''];
  const con = (numero: string) => delante + numero + detras;
  if (primero === '1') return con(String(k));
  if (primero === 'a') return con(enLetras(k));
  if (primero === 'A') return con(enLetras(k).toUpperCase());
  if (primero === 'i') return con(enRomanos(k));
  if (primero === 'I') return con(enRomanos(k).toUpperCase());
  return lista;
}

/** Cuál de los de una lista como esa es, o cero. */
function cualDeLista(que: string, lista: string): number {
  for (let k = 1; k < 1000; k++) if (puntoDeLista(lista, k) === que) return k;
  return 0;
}

/** Es lo que se pone delante del elemento de una lista (`esPunto` del motor). */
function esPunto(entero: string): boolean {
  const s = sinAncho(entero);
  if (cuantos(s) < 2)
    return (
      s !== '' &&
      !/[\uf020-\uf040]/.test(s) &&
      (!/[\p{L}\p{Nd}.,;:'"()[\]$€%=+/_|]/u.test(s) || s === 'o')
    );
  const suelto = s.replace(/^\(/, '').replace(/\)$/, '');
  const nucleo = suelto.replace(/\.$/, '');
  if ((nucleo === s && !s.includes('.')) || nucleo === '') return false;
  return nucleo.split('.').every((parte) => /^(?:\d{1,3}|[^\d]|[ivxlc]+)$/iu.test(parte));
}

/** Delante de un párrafo, un punto que se puede cambiar por otro (`esPuntoSuelto` del motor). */
function esPuntoSuelto(s: string): boolean {
  if (!esPunto(s)) return false;
  const numero = partesDelPunto(s)?.[1];
  if (numero) return !numero.includes('.');
  return (
    cuantos(s) === 1 &&
    !/[©®™°§¶†‡@&#<>¿¡…]/.test(s) &&
    !/(?![»›])[\p{Ps}\p{Pe}\p{Pi}\p{Pf}]/u.test(s)
  );
}

/** Lo que hace de un párrafo el elemento de una lista, y cuánto ocupa con lo que lo separa. */
export function puntoDelante(parrafo: string): { que: string; largo: number } {
  const [, que, blancos] = /^([^\t ]+)(\t| +)/.exec(parrafo) ?? [];
  if (!que || !blancos || !esPuntoSuelto(sinAncho(que)) || (blancos !== '\t' && /\p{L}/u.test(que)))
    return { que: '', largo: 0 };
  return { que, largo: cuantos(que) + blancos.length };
}

/**
 * Los puntos que hay que poner, cambiar o quitar para que ese texto sea una lista así, o deje de
 * serlo. Con desde y hasta, solo en los párrafos de esa parte, que siguen la cuenta del anterior. Uno
 * en blanco no lleva punto, salvo que solo se pida ese.
 */
export function conLista(texto: string, lista: string, desde = 0, hasta = 0): PuntoCambiado[] {
  const todos = hasta <= desde;
  if (todos) [desde, hasta] = [0, cuantos(texto)];
  const cambios: PuntoCambiado[] = [];
  let [k, ini] = [0, 0];
  for (const parrafo of texto.split('\n')) {
    const fin = ini + cuantos(parrafo);
    const { que, largo } = puntoDelante(parrafo);
    if (!(ini < hasta && fin >= desde)) k = que ? cualDeLista(que, lista) : 0;
    else if (lista === SIN_LISTA) {
      if (largo) cambios.push({ en: ini, quita: largo, pone: '' });
    } else if (parrafo.trim() || (!todos && ini <= desde && hasta <= fin + 1)) {
      const pone = `${puntoDeLista(lista, ++k)}\t`;
      if (letrasEn(parrafo).slice(0, largo).join('') !== pone)
        cambios.push({ en: ini, quita: largo, pone });
    }
    ini = fin + 1;
  }
  return cambios;
}

/** El texto con esos puntos. */
export function conPuntos(texto: string, cambios: readonly PuntoCambiado[]): string {
  const letras = letrasEn(texto);
  for (const c of cambios.toReversed()) letras.splice(c.en, c.quita, ...letrasEn(c.pone));
  return letras.join('');
}

/** Cómo es la lista que hacen sus párrafos, o los de esa parte, si todos son elementos suyos. */
export function listaDe(texto: string, desde = 0, hasta = 0): string {
  const todos = hasta <= desde;
  let [lista, ini] = ['', 0];
  for (const parrafo of texto.split('\n')) {
    const suyo = todos || (ini < hasta && ini + cuantos(parrafo) >= desde);
    ini += cuantos(parrafo) + 1;
    if (!suyo || !parrafo.trim()) continue;
    const { que } = puntoDelante(parrafo);
    if (!que) return '';
    lista ||= comoEsElPunto(que);
  }
  return lista;
}

/** El primero de una lista con ese. Una viñeta que no ofrecemos es la redonda. */
export function comoEsElPunto(entero: string): string {
  const que = sinAncho(entero);
  const [delante, numero, detras] = partesDelPunto(que) ?? ['', '', ''];
  if (!numero) return (VINETAS as readonly string[]).includes(que) ? que : '•';
  const minusculas = numero.toLowerCase();
  const primero = /^\d/.test(numero) ? '1' : minusculas === 'i' || numero.length > 1 ? 'i' : 'a';
  return delante + (numero === minusculas ? primero : primero.toUpperCase()) + detras;
}

/** El punto de un párrafo, también el «2.1» de un apartado, si lleva detrás su tabulador. */
function puntoConTabulador(parrafo: string): string {
  const que = parrafo.includes('\t') ? parrafo.slice(0, parrafo.indexOf('\t')) : '';
  return esPunto(que) ? que : '';
}

/**
 * Cómo se cuenta la lista de ese punto y cuál es él. Una «i)» detrás de una «h)» es la novena
 * letra, y no el primer número romano.
 */
function enSuCuenta(entero: string, anterior: string): [punto: (k: number) => string, k: number] {
  const [que, antes] = [sinAncho(entero), sinAncho(anterior)];
  const [delante, numero, detras] = partesDelPunto(que) ?? ['', '', ''];
  const apartado = /^(.*\.)(\d+)$/.exec(numero);
  if (apartado) return [(k) => delante + apartado[1] + k + detras, Number(apartado[2])];
  let lista = numero && !numero.includes('.') ? comoEsElPunto(que) : que;
  const letras = lista.replace('i', 'a').replace('I', 'A');
  const cual = lista === letras ? 0 : cualDeLista(que, letras);
  if (cual > 1 && cualDeLista(antes, letras) === cual - 1) lista = letras;
  return [(k) => puntoDeLista(lista, k), cualDeLista(que, lista)];
}

/**
 * Abre un párrafo en ese sitio de una lista, con el punto que toca, y los de detrás siguen la
 * cuenta; en un elemento vacío, la acaba. Nada si ahí no hay ninguna.
 */
export function seguirLaLista(
  texto: string,
  en: number,
): { cambios: PuntoCambiado[]; cursor: number } | null {
  const parrafos = texto.split('\n');
  let [n, ini] = [0, 0];
  while (ini + cuantos(parrafos[n]!) < en && n + 1 < parrafos.length)
    ini += cuantos(parrafos[n++]!) + 1;
  const parrafo = parrafos[n]!;
  const que = puntoConTabulador(parrafo);
  const largo = cuantos(que) + 1;
  if (!que || en < ini + largo) return null;
  if (!letrasEn(parrafo).slice(largo).join('').trim())
    return { cambios: [{ en: ini, quita: cuantos(parrafo), pone: '' }], cursor: ini };
  const [punto, suyo] = enSuCuenta(que, puntoConTabulador(parrafos[n - 1] ?? ''));
  const pone = `\n${punto(suyo + 1)}\t`;
  const cambios: PuntoCambiado[] = [{ en, quita: 0, pone }];
  let sitio = ini + cuantos(parrafo) + 1;
  for (let k = suyo + 1; ++n < parrafos.length; k++) {
    const otro = puntoConTabulador(parrafos[n]!);
    if (!otro || otro !== punto(k) || punto(k + 1) === otro) break;
    cambios.push({ en: sitio, quita: cuantos(otro), pone: punto(k + 1) });
    sitio += cuantos(parrafos[n]!) + 1;
  }
  return { cambios, cursor: en + cuantos(pone) };
}
