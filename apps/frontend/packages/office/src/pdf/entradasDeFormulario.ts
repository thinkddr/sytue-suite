/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que se ha escrito en otros formularios, para no teclearlo otra vez. Apagado hasta que se
 * pide, de la persona y de este navegador (`editor/recuerdos`): ni viaja ni entra en el PDF.
 * Fyne: `entradasdeformulario.go`.
 */
import { guardar, leer } from '../editor/recuerdos';
import type { Campo } from './api';
import { reparoDeValor } from './campos';

const CLAVE = 'pdfEntradas';
const TOPE = 200;
const LETRAS = 100;
/** Los campos en los que se puso cada una: el nombre y el rótulo de los últimos. */
const TOPE_DE_CAMPOS = 6;
const SUGERENCIAS = 5;

export interface Entrada {
  texto: string;
  campos: string[];
}

export interface Entradas {
  /** También documentos, cuentas y teléfonos, que de fábrica no se apuntan. */
  numeros: boolean;
  /** La última que se usó, delante. */
  lista: Entrada[];
}

const limpio = (s: string) => s.trim().replace(/\s+/g, ' ');
const comparable = (s: string) => limpio(s).toLowerCase();

const sonTextos = (v: unknown): v is string[] =>
  Array.isArray(v) && v.every((x) => typeof x === 'string');

/** Lo recordado; `null` si no se ha pedido. */
export function leerEntradas(): Entradas | null {
  const v = leer(CLAVE) as Partial<Entradas> | null;
  if (!Array.isArray(v?.lista)) return null;
  return {
    numeros: v.numeros === true,
    lista: v.lista.filter((e) => typeof e?.texto === 'string' && sonTextos(e.campos)),
  };
}

/** `null` lo apaga y lo borra. */
export const guardarEntradas = (e: Entradas | null): void => guardar(CLAVE, e);

/** Un documento, una cuenta, un teléfono: no tiene más letras que cifras. */
const esNumero = (s: string) =>
  (s.match(/\p{Nd}/gu)?.length ?? 0) >= (s.match(/\p{L}/gu)?.length ?? 0);

/** Con números o sin ellos; al quitarlos, se van los que había. */
export const conNumeros = (e: Entradas, numeros: boolean): Entradas => ({
  numeros,
  lista: numeros ? e.lista : e.lista.filter((x) => !esNumero(x.texto)),
});

export const sinEntrada = (e: Entradas, texto: string): Entradas => ({
  ...e,
  lista: e.lista.filter((x) => x.texto !== texto),
});

/** Los que se escriben a mano, en un renglón y a la vista. */
export const seRecuerda = (c: Campo): boolean =>
  c.tipo === 'texto' &&
  !(c.contrasena || c.solo_lectura || c.calculado || c.peine || c.varias_lineas || c.codigo);

/** Por lo que se reconoce el mismo campo en otro impreso: su rótulo y su nombre, sin de quién
 *  cuelga ni qué número hace. */
const nombresDe = (c: Campo): string[] =>
  [c.etiqueta ?? '', (c.nombre.split('.').pop() ?? '').replace(/\[\d+\]$/, '')]
    .map(comparable)
    .filter((n) => n !== '');

/** Apunta lo que se acaba de guardar en esos campos. */
export function conLoEscrito(
  e: Entradas,
  campos: readonly Campo[],
  datos: Readonly<Record<string, string>>,
): Entradas {
  let lista = e.lista;
  for (const c of campos) {
    const texto = limpio(datos[c.nombre] ?? '');
    const letras = Array.from(texto).length;
    if (!seRecuerda(c) || letras < 2 || letras > LETRAS || (!e.numeros && esNumero(texto)))
      continue;
    const esta = (x: Entrada) => comparable(x.texto) === comparable(texto);
    const antes = lista.find(esta)?.campos ?? [];
    lista = [
      { texto, campos: [...new Set([...nombresDe(c), ...antes])].slice(0, TOPE_DE_CAMPOS) },
      ...lista.filter((x) => !esta(x)),
    ];
  }
  return { ...e, lista: lista.slice(0, TOPE) };
}

/** Las que empiezan como lo escrito y caben en el campo: antes, las de otro que se llama igual. */
export function sugerencias(e: Entradas, c: Campo, escrito: string): string[] {
  // El espacio del final cuenta: tras «ana » ya no se busca a Anabel.
  const empieza = escrito.trimStart().replace(/\s+/g, ' ').toLowerCase();
  if (empieza === '') return [];
  const suyos = nombresDe(c);
  const deUnoIgual = (x: Entrada) => x.campos.some((n) => suyos.includes(n));
  const valen = e.lista.filter(({ texto }) => {
    const v = comparable(texto);
    return (
      v !== empieza &&
      v.startsWith(empieza) &&
      !(c.max_longitud && texto.length > c.max_longitud) &&
      reparoDeValor(c.formato, texto) === null
    );
  });
  return [...valen.filter(deUnoIgual), ...valen.filter((x) => !deUnoIgual(x))]
    .slice(0, SUGERENCIAS)
    .map((x) => x.texto);
}
