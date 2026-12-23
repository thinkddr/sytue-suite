/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * LA SESIÓN DE ESTA PÁGINA: con quién se cargó, si se ha caído y si la que ha vuelto es
 * la misma.
 *
 * «Entra en una pestaña nueva» (`VolverAEntrar` con `enOtraPestana`) deja esta página
 * como estaba para no perder lo escrito. Pero la página se pintó para UNA cuenta y UNA
 * organización, y las rutas de los BFF no llevan ninguna de las dos: la escritura va a la
 * de la cookie, sea cual sea. Si en la pestaña nueva se entra con otra cuenta, o la
 * sesión vuelve con otra organización activa (cambiarla en otra app la cambia en TODAS
 * las sesiones de esa persona: `handleSetActiveOrg` de Sytue ID), guardar aquí escribiría
 * lo de A en B: la lista de confianza de B sustituida por la de A, gente invitada a B con
 * el rol pensado para A. Volviendo en la misma pestaña no pasaba, porque la página se
 * recargaba con los datos de la sesión nueva.
 *
 * Por eso, DESPUÉS de una caída y antes de mandar nada, se pregunta a /auth/session y se
 * compara con quién se cargó la página (`antesDeMandar`). Solo después de una caída: sin
 * ella, la página y la cookie son las de siempre y no se gasta ninguna petición.
 *
 * Quién se cargó la página lo publica la shell (`SytueShell`), que monta cada app con el
 * usuario que le da el servidor. Si no lo ha publicado nadie, no hay con qué comparar y
 * se manda como antes. El estado vive en `window` y no en el módulo: cada isla es su
 * propio punto de entrada, y la caída que ve una tiene que frenar también a las demás.
 */
import { fetchSession } from '@sytue/auth/client';
import { sesionCaida, SIN_SESION } from '@sytue/auth';

/** Quién es la sesión: el `sub` y la organización activa. */
export interface IdentidadDeSesion {
  id: string;
  tenant: string;
}

/**
 * - `bien`: nada que decir, se manda.
 * - `caida`: no hay sesión; hay que volver a entrar.
 * - `otra`: ha vuelto, pero con otra cuenta u otra organización que la de la página.
 */
export type EstadoDeSesion = 'bien' | 'caida' | 'otra';

/**
 * El código de error con el que un cliente dice que no ha mandado nada porque la sesión
 * ha vuelto con otra cuenta u organización. La caída lleva el de siempre, `SIN_SESION`.
 */
export const OTRA_SESION = 'session_changed';

/** El código de error de un estado que no es `bien`, para el error que lance un cliente. */
export function codigoDeSesion(estado: Exclude<EstadoDeSesion, 'bien'>): string {
  return estado === 'otra' ? OTRA_SESION : SIN_SESION;
}

interface Pagina {
  identidad: IdentidadDeSesion | null;
  estado: EstadoDeSesion;
  /** La comprobación en curso, para que diez peticiones a la vez pregunten una vez. */
  comprobando: Promise<EstadoDeSesion> | null;
  /** Cuántos avisos de sesión de un formulario hay en pantalla (`useSesionCaida`). */
  avisosLocales: number;
}

const EVENTO = 'sytue:sesion';

function nueva(): Pagina {
  return { identidad: null, estado: 'bien', comprobando: null, avisosLocales: 0 };
}

/**
 * Sin `window` (una prueba sin DOM, un worker) el estado es del módulo: el cliente de
 * Rooms se carga también ahí, y `window` a secas lanzaba `ReferenceError` en cada
 * petición.
 */
let sinVentana: Pagina | null = null;

function pagina(): Pagina {
  if (typeof window === 'undefined') return (sinVentana ??= nueva());
  const w = window as unknown as { __sytueSesion?: Pagina };
  w.__sytueSesion ??= nueva();
  return w.__sytueSesion;
}

function avisar(): void {
  if (typeof window !== 'undefined') window.dispatchEvent(new Event(EVENTO));
}

function cambiar(estado: EstadoDeSesion): void {
  const p = pagina();
  if (p.estado === estado) return;
  p.estado = estado;
  avisar();
}

/** La shell lo llama al montarse, con el usuario de la sesión con la que se pintó. */
export function publicarIdentidad(user: { id: string; tenant?: string | undefined }): void {
  pagina().identidad = { id: user.id, tenant: user.tenant ?? '' };
}

/** Cómo está la sesión de la página, sin preguntar a nadie. */
export function estadoDeLaSesion(): EstadoDeSesion {
  return pagina().estado;
}

/** Una respuesta acaba de decir que no hay sesión (D25). */
export function marcarCaida(): void {
  cambiar('caida');
}

/** Si `res` es la sesión caída; si lo es, lo apunta para toda la página. */
export async function caidaEn(res: Response): Promise<boolean> {
  if (!(await sesionCaida(res))) return false;
  marcarCaida();
  return true;
}

/**
 * Antes de mandar algo: si la página no ha visto ninguna caída, `bien` sin pedir nada.
 * Si la ha visto, pregunta a /auth/session: sin sesión sigue `caida`; con la misma
 * cuenta y organización que la página, `bien`; con otras, `otra`. Un fallo de red al
 * preguntar se lanza, como lo habría lanzado el `fetch` que se iba a hacer.
 */
export async function antesDeMandar(): Promise<EstadoDeSesion> {
  const p = pagina();
  if (p.estado === 'bien') return 'bien';
  p.comprobando ??= comprobar().finally(() => {
    p.comprobando = null;
  });
  return p.comprobando;
}

async function comprobar(): Promise<EstadoDeSesion> {
  const p = pagina();
  const user = await fetchSession();
  const estado: EstadoDeSesion = !user
    ? 'caida'
    : !p.identidad || (user.id === p.identidad.id && (user.tenant ?? '') === p.identidad.tenant)
      ? 'bien'
      : 'otra';
  cambiar(estado);
  return estado;
}

/**
 * `fetch` con la sesión de la página: `antesDeMandar`, la petición y `caidaEn`. Devuelve
 * la respuesta, o `caida`/`otra` cuando no se ha mandado nada o la respuesta es la sesión
 * caída: quien llama no dice «No se pudo…», que lo dice el aviso de la sesión. Lo usan
 * `useSesionCaida` (formulario a formulario) y los clientes que hablan por toda la página
 * (`client/chatApi.ts` de Rooms). Un fallo de red se lanza, como el de `fetch`.
 */
export async function mandarConLaPagina(
  input: RequestInfo | URL,
  init?: RequestInit,
): Promise<Response | Exclude<EstadoDeSesion, 'bien'>> {
  const antes = await antesDeMandar();
  if (antes !== 'bien') return antes;
  const res = await fetch(input, init);
  if (await caidaEn(res)) return 'caida';
  return res;
}

/** Avisa cada vez que cambia el estado o los avisos locales; devuelve cómo dejar de oír. */
export function escucharSesion(cb: () => void): () => void {
  if (typeof window === 'undefined') return () => {};
  window.addEventListener(EVENTO, cb);
  return () => window.removeEventListener(EVENTO, cb);
}

/** Un formulario enseña su propio aviso de sesión: el de la página se calla mientras. */
export function registrarAvisoLocal(): () => void {
  const p = pagina();
  p.avisosLocales++;
  avisar();
  return () => {
    p.avisosLocales = Math.max(0, p.avisosLocales - 1);
    avisar();
  };
}

/** Si hay algún aviso de sesión de un formulario en pantalla. */
export function hayAvisoLocal(): boolean {
  return pagina().avisosLocales > 0;
}

/** Para las pruebas: la página como recién cargada. */
export function olvidarSesionDeLaPagina(): void {
  sinVentana = null;
  if (typeof window !== 'undefined')
    delete (window as unknown as { __sytueSesion?: Pagina }).__sytueSesion;
}
