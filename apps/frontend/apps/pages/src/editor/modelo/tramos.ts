/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El texto con formato de un bloque: una lista de tramos con sus marcas y su enlace. Se edita en un
 * `<textarea>` con el texto seguido, y aquí se reparte el formato letra a letra: ni HTML pegado ni
 * `contenteditable`, así que no hay nada que sanear.
 */

import type { Enlace, Tramo } from '@sytue/pages-render';

export type Marca = 'bold' | 'italic' | 'underline';
type Formato = Omit<Tramo, 'text'>;

export const textoDeTramos = (tramos: readonly Tramo[] | undefined): string =>
  (tramos ?? []).map((t) => t.text).join('');

/** El formato de cada posición del texto (unidades UTF-16, como las del cursor). */
const formatos = (tramos: readonly Tramo[]): Formato[] =>
  tramos.flatMap(({ text, ...formato }) => Array.from({ length: text.length }, () => formato));

const igual = (a: Formato | undefined, b: Formato | undefined): boolean =>
  a === b ||
  (a?.bold === b?.bold &&
    a?.italic === b?.italic &&
    a?.underline === b?.underline &&
    JSON.stringify(a?.link) === JSON.stringify(b?.link));

/** Vuelve a juntar en tramos las letras seguidas con el mismo formato. */
export function componer(texto: string, porLetra: readonly Formato[]): Tramo[] {
  const tramos: Tramo[] = [];
  let desde = 0;
  for (let i = 1; i <= texto.length; i++) {
    if (i < texto.length && igual(porLetra[i], porLetra[desde])) continue;
    tramos.push({ text: texto.slice(desde, i), ...porLetra[desde] });
    desde = i;
  }
  return tramos.length > 0 ? tramos : [{ text: '' }];
}

const esAlto = (s: string, i: number): boolean => /[\ud800-\udbff]/.test(s.charAt(i));

/**
 * El texto nuevo con el formato que tenía el anterior: lo que no se ha tocado, por delante y por
 * detrás, lo conserva, y lo escrito en medio sigue el de la letra de antes. Nunca corta un emoji en
 * dos: media pareja no es texto válido y el servicio rechazaría el borrador entero.
 */
export function reescribir(tramos: readonly Tramo[], nuevo: string): Tramo[] {
  const viejo = textoDeTramos(tramos);
  if (viejo === nuevo) return [...tramos];
  const de = formatos(tramos);
  const tope = Math.min(viejo.length, nuevo.length);
  let ini = 0;
  while (ini < tope && viejo[ini] === nuevo[ini]) ini++;
  if (ini > 0 && esAlto(nuevo, ini - 1)) ini--;
  let fin = 0;
  while (fin < tope - ini && viejo[viejo.length - 1 - fin] === nuevo[nuevo.length - 1 - fin]) fin++;
  if (fin > 0 && esAlto(nuevo, nuevo.length - fin - 1)) fin--;
  const antes = de[ini - 1];
  const despues = de[viejo.length - fin];
  const { link: _enlace, ...sinEnlace } = antes ?? despues ?? {};
  // Escribir justo detrás de un enlace no lo alarga; escribir dentro, sí.
  const dentro = antes?.link && igual(antes, despues) ? antes : sinEnlace;
  return componer(nuevo, [
    ...de.slice(0, ini),
    ...Array.from({ length: nuevo.length - ini - fin }, () => dentro),
    ...de.slice(viejo.length - fin),
  ]);
}

/** ¿Lleva la marca todo el rango? Un rango vacío, no. */
export function tieneMarca(
  tramos: readonly Tramo[],
  desde: number,
  hasta: number,
  marca: Marca,
): boolean {
  const rango = formatos(tramos).slice(desde, hasta);
  return rango.length > 0 && rango.every((f) => f[marca] === true);
}

const enRango = (
  tramos: readonly Tramo[],
  desde: number,
  hasta: number,
  cambiar: (f: Formato) => Formato,
): Tramo[] =>
  componer(
    textoDeTramos(tramos),
    formatos(tramos).map((f, i) => (i >= desde && i < hasta ? cambiar(f) : f)),
  );

/** Pone la marca en el rango, o la quita si ya la llevaba entero. */
export function alternarMarca(
  tramos: readonly Tramo[],
  desde: number,
  hasta: number,
  marca: Marca,
): Tramo[] {
  const quitar = tieneMarca(tramos, desde, hasta, marca);
  return enRango(tramos, desde, hasta, ({ [marca]: _marca, ...resto }) =>
    quitar ? resto : { ...resto, [marca]: true },
  );
}

/** Pone un enlace en el rango; sin enlace, lo quita. */
export function ponerEnlace(
  tramos: readonly Tramo[],
  desde: number,
  hasta: number,
  link: Enlace | undefined,
): Tramo[] {
  return enRango(tramos, desde, hasta, ({ link: _enlace, ...resto }) =>
    link ? { ...resto, link } : resto,
  );
}

/** El enlace en el que está el cursor (o el principio de la selección), con su extensión. */
export function enlaceEn(
  tramos: readonly Tramo[],
  posicion: number,
): { link: Enlace; desde: number; hasta: number } | undefined {
  let desde = 0;
  for (const t of tramos) {
    const hasta = desde + t.text.length;
    if (t.link && posicion >= desde && posicion < Math.max(hasta, desde + 1)) {
      return { link: t.link, desde, hasta };
    }
    desde = hasta;
  }
  return undefined;
}

/** Sustituye varios rangos a la vez; cada texto nuevo hereda el formato de la primera letra que quita. */
export function sustituirRangos(
  tramos: readonly Tramo[],
  rangos: readonly (readonly [number, number])[],
  reemplazo: string,
): Tramo[] {
  const texto = textoDeTramos(tramos);
  const de = formatos(tramos);
  let salida = '';
  const nuevos: Formato[] = [];
  let desde = 0;
  for (const [a, b] of [...rangos, [texto.length, texto.length] as const]) {
    salida += texto.slice(desde, a);
    nuevos.push(...de.slice(desde, a));
    if (a < b) {
      salida += reemplazo;
      nuevos.push(...Array.from({ length: reemplazo.length }, () => de[a] ?? {}));
    }
    desde = b;
  }
  return componer(salida, nuevos);
}
