/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Por qué no se ha podido, en el idioma de la interfaz (D25).
 *
 * Sytue ID explica cada negativa con `{ error: { code, message, params }, request_id }`
 * (httpx.Fail) y el BFF de «Mi cuenta» la reenvía tal cual. El `message` va SIEMPRE
 * en inglés (`Content-Language: en`, platform/pkg/httpx/respond.go): es el respaldo de
 * quien no traduce. «Mi cuenta» está en 26 idiomas, así que enseñarlo era poner una
 * frase en inglés en mitad de una pantalla en español. Lo que se traduce es el `code`.
 *
 * Los códigos de httpx son genéricos (`conflict`, `unauthorized`, `bad_request`) y
 * cada petición los usa para una cosa: el `conflict` de activar los dos pasos es
 * «ya está activa», y el de pedir códigos nuevos, «no está activa». Por eso el texto
 * de cada código lo da quien hace la petición, que sabe qué significa ahí; aquí solo
 * van los que significan lo mismo en todas. Un código sin texto dice el genérico: un
 * motivo que no sabemos decir en su idioma no se dice en otro.
 *
 * El sobre lo lee `cuerpoDeError`, el mismo de los BFF, que entiende el sobre y la raíz.
 */
import { cuerpoDeError } from '@sytue/api-clients';
import type { AccountMessageKey, T } from '../i18n/index.js';

/** Qué texto del catálogo dice cada `code` en UNA petición. */
export type TextosDelServicio = Readonly<Partial<Record<string, AccountMessageKey>>>;

/** Los códigos que dicen lo mismo en cualquier petición de «Mi cuenta». */
const COMUNES: TextosDelServicio = { too_many_requests: 'security.too_many' };

/**
 * El texto de `code` en `textos`, sin mirar el prototipo: el código lo escribe el
 * servicio, y uno llamado `toString` no puede acabar llamando a `t` con una función.
 */
const propio = (textos: TextosDelServicio, code: string): AccountMessageKey | undefined =>
  Object.hasOwn(textos, code) ? textos[code] : undefined;

/**
 * El motivo de la negativa en el idioma de `t`: el texto que `textos` da a su
 * código, o el común, o `security.failed`. `null` es que no hubo respuesta (sin red).
 */
export async function motivoDelServicio(
  res: Response | null,
  t: T,
  textos: TextosDelServicio = {},
): Promise<string> {
  let code: string | undefined;
  try {
    code = res ? cuerpoDeError(await res.text()).code : undefined;
  } catch {
    code = undefined;
  }
  const clave = code ? (propio(textos, code) ?? propio(COMUNES, code)) : undefined;
  return t(clave ?? 'security.failed');
}
