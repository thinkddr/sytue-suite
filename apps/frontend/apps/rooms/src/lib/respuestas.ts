/* SPDX-License-Identifier: Apache-2.0 */
/**
 * Respuestas guardadas: textos que se escriben a menudo, con un nombre corto. Se meten en
 * la caja con «/nombre» o desde el menú «+», y ahí se pueden retocar antes de enviar. Son
 * de este navegador: el servicio no las ve.
 *
 * Gemelo en Fyne: respuestas.go, con los mismos casos (testdata/compartido.json).
 */
import { plegar } from '@sytue/i18n';
import { findCommand, type RemoteCommand } from './commands.js';
import { leerLocal } from './local.js';

export interface Respuesta {
  nombre: string;
  texto: string;
}

export const CLAVE_RESPUESTAS = 'respuestas';
export const SIN_RESPUESTAS: readonly Respuesta[] = Object.freeze([]);
export const TOPE_RESPUESTAS = 50;
const LETRAS_NOMBRE = 30;

/** «Buenos días» → «buenos-dias»: lo que se teclea detrás de la barra. */
export function nombreDeRespuesta(s: string): string {
  return plegar(s)
    .replace(/[^a-z0-9]+/g, '-')
    .replace(/^[^a-z]+/, '')
    .slice(0, LETRAS_NOMBRE)
    .replace(/-+$/, '');
}

/** ¿Lo usa ya un comando? Entonces «/nombre» no llegaría nunca a la respuesta. */
export function nombreOcupado(nombre: string, remotos: readonly RemoteCommand[] = []): boolean {
  return findCommand(nombre) !== undefined || remotos.some((c) => c.name === nombre);
}

/** La lista con esa respuesta, por nombre. Con el mismo nombre, se cambia el texto. */
export function conRespuesta(lista: readonly Respuesta[], r: Respuesta): Respuesta[] {
  return [...sinRespuesta(lista, r.nombre), r]
    .sort((a, b) => (a.nombre < b.nombre ? -1 : 1))
    .slice(0, TOPE_RESPUESTAS);
}

export function sinRespuesta(lista: readonly Respuesta[], nombre: string): Respuesta[] {
  return lista.filter((r) => r.nombre !== nombre);
}

/**
 * La caja con esa respuesta: detrás de lo escrito, o en su sitio si lo escrito es la propia
 * «/orden». Una respuesta no se lleva por delante un borrador.
 */
export function textoConRespuesta(antes: string, texto: string): string {
  const escrito = antes.trimEnd();
  return escrito === '' || escrito.startsWith('/') ? texto : `${escrito}\n${texto}`;
}

/** Las que empiezan por lo tecleado detrás de la barra. */
export function respuestasPara(lista: readonly Respuesta[], q: string): Respuesta[] {
  const aguja = q.toLowerCase();
  return lista.filter((r) => r.nombre.startsWith(aguja));
}

/** Lo guardado, descartando lo que no tenga su forma. */
export function leerRespuestas(): Respuesta[] {
  const v = leerLocal<unknown>(CLAVE_RESPUESTAS, SIN_RESPUESTAS);
  if (!Array.isArray(v)) return [];
  return (v as Partial<Respuesta>[]).filter(
    (r): r is Respuesta => typeof r?.nombre === 'string' && typeof r.texto === 'string',
  );
}
