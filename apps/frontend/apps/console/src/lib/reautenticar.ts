/**
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Confirmar la identidad (step-up) sin salir de lo que se estaba haciendo.
 *
 * Las acciones sensibles —quitar a alguien de una organización, restablecer una
 * contraseña— exigen haberse autenticado hace poco. Sytue ID contesta 401
 * `insufficient_user_authentication` cuando no es así. Antes, la consola decía «cierra
 * sesión y vuelve a entrar»: ahora lleva al login con `reauth` (que pide `max_age=0`
 * a Sytue ID) y vuelve a esta misma página, donde basta con repetir la acción.
 *
 * La URL la escribe `login` de @sytue/auth, la misma de toda la suite. La de aquí se
 * escribía a mano con el prefijo del build (`/admin`), y la consola de plataforma se
 * sirve en la raíz de su host: ahí volver a entrar era un 404. `login` pone el
 * prefijo que publica el servidor.
 */
import { codigoDeError } from '@sytue/api-clients/codigo-de-error';
import { sesionCaida } from '@sytue/auth';
import { login } from '@sytue/auth/client';

export async function pedirReautenticacion(res: Response): Promise<boolean> {
  if (res.status !== 401) return false;
  // `codigoDeError` y no el `code` de la raíz: el BFF lo aplana ahí (`proxyError`), pero
  // el 401 sin sesión lo lleva en el sobre, y la lectura tiene que ser la de toda la suite.
  const c: unknown = await res
    .clone()
    .json()
    .catch(() => null);
  if (codigoDeError(c) !== 'insufficient_user_authentication') return false;
  login(window.location.pathname + window.location.search, { reauth: true });
  return true;
}

/**
 * La sesión se ha caído (D25: el 401 de `respuestaSinSesion`, o el de Sytue ID a un token
 * revocado): a entrar y de vuelta a esta misma página, donde basta con repetir la acción.
 * Sin `reauth`: no falta identificarse otra vez, falta una sesión, y si la de Sytue ID
 * sigue viva se vuelve sin escribir nada.
 *
 * Para las acciones que no dejan nada a medio escribir, como elegir o quitar el logotipo:
 * lo único que se pierde es volver a elegir. Antes, la sesión caída salía como el fallo
 * genérico de la acción («No se pudo procesar la imagen. Inténtalo de nuevo.») e invitaba
 * a un reintento que no podía salir bien.
 */
export async function volverAEntrarSinSesion(res: Response): Promise<boolean> {
  if (!(await sesionCaida(res))) return false;
  login(window.location.pathname + window.location.search);
  return true;
}
