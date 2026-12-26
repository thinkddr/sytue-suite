/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * EL BFF DE UNA APP DE LA SUITE, montado igual en todas.
 *
 * `createBff` es la pieza general; esto es la receta concreta que repetían siete
 * `src/lib/bff.ts` idénticos salvo el comentario de cabecera: config OIDC del
 * entorno, secreto de sesión del entorno, el prefijo de Astro como `basePath` y
 * cookies seguras salvo en dev. Los dos guards de sesión venían detrás, en otros
 * seis `src/lib/session.ts` que también eran el mismo fichero.
 *
 * Se devuelven JUNTOS —bff y guards— porque los guards necesitan ESE bff, y
 * pasarlo a mano en cada llamada es lo que empuja a volver a copiar el fichero.
 */
import type { APIContext } from 'astro';
import { returnToCanonico } from '@sytue/config';
import { createBff, type Bff, type BffContext } from './bff.js';
import { resolveOidcConfig, resolveSessionSecret, serverEnv, type EnvLike } from '../config.js';
import type { SytueUser } from '../types.js';

/** Lo que una página o un endpoint necesita de la sesión, y nada más. */
export interface ServerSession {
  user: SytueUser;
  /** SOLO para autorizar llamadas desde el SERVIDOR; jamás se envía al navegador. */
  accessToken: string;
}

/** La sesión de un endpoint API a partir de un BFF: null si no la hay (responde 401). */
export function sesionApi(bff: Bff): (ctx: APIContext) => Promise<ServerSession | null> {
  return async (ctx) => {
    const session = await bff.getSession(toBffContext(ctx));
    return session ? { user: session.user, accessToken: session.tokens.accessToken } : null;
  };
}

/**
 * Lo que el BFF lee del contexto de Astro. Vale tanto el de un endpoint (`APIContext`)
 * como el `Astro` de una página: los dos traen la petición, las cookies y la URL. Antes
 * cada app que guardaba sesión desde una página se escribía su `toBffContext` solo para
 * admitir el segundo.
 */
export type ContextoDeAstro = Pick<APIContext, 'request' | 'cookies' | 'url'>;

/** Adapta el contexto de Astro al que espera el BFF, con la URL de Astro (`ctx.url`). */
export function toBffContext(ctx: ContextoDeAstro): BffContext {
  return { request: ctx.request, cookies: ctx.cookies, url: ctx.url };
}

/**
 * `toBffContext` con la URL TAL COMO LLEGÓ (`new URL(ctx.request.url)`) en vez de la de
 * Astro. No es lo mismo: `ctx.url` lleva la ruta decodificada y con las barras dobles
 * juntadas, y de ahí sale el `returnTo` de vuelta tras el login (`requireSession`), así
 * que con un `%2F` en la ruta se volvería a otra página. Drive, el portal, Docs y las
 * rutas de datos de Cloud la construían así; con esta variante lo siguen haciendo sin
 * copiar la función (D25). Las dos llevan la misma petición y las mismas cookies.
 */
export function toBffContextConLaUrlRecibida(ctx: ContextoDeAstro): BffContext {
  return { request: ctx.request, cookies: ctx.cookies, url: new URL(ctx.request.url) };
}

/**
 * De dónde saca cada app la bandera `Secure` de sus cookies.
 *
 * Son tres, medidas el 2026-12-14, y no se juntan en una: `crearBffDeApp` mira el modo
 * del build (`modo`), el portal, Drive y Docs `SYTUE_SECURE_COOKIES` y la consola y Cloud
 * `SYTUE_COOKIES_SECURE`. En producción (el chart no pone ninguna de las dos) salen
 * todas `Secure`, pero el compose de desarrollo pone `SYTUE_SECURE_COOKIES=false` para
 * todas y la consola y Cloud, que no la leen, siguen `Secure` allí. Unificarlas
 * cambiaría la bandera en algún despliegue, y con ella el NOMBRE de la cookie (`__Host-`
 * solo va con `Secure`): toda sesión abierta se perdería. Cada app dice la suya, y la
 * prueba de cada una (`cookieSeguraPorDespliegue`, `@sytue/auth/pruebas`) fija qué sale
 * en cada despliegue.
 */
export type OrigenCookieSegura = 'modo' | 'SYTUE_SECURE_COOKIES' | 'SYTUE_COOKIES_SECURE';

/** Si las cookies del BFF llevan `Secure`, leído del entorno de la app como lo leía ella. */
export function cookiesSeguras(env: EnvLike, origen: OrigenCookieSegura): boolean {
  // `DEV === 'true'` con la cadena, como estaba: en el build de Vite `DEV` es un booleano
  // y quien decide de verdad es `MODE`. Cambiarlo a `!!env.DEV` cambiaría la bandera de
  // un `astro dev --mode` con otro nombre.
  if (origen === 'modo') return !(env.DEV === 'true' || env.MODE === 'development');
  return env[origen] !== 'false';
}

export interface BffDeApp {
  bff: Bff;
  /** Lee la sesión; si falta, lanza una Response de redirección al login. */
  requirePageSession: (ctx: APIContext) => Promise<ServerSession>;
  /** Variante para endpoints API: devuelve null (el endpoint responde 401). */
  getApiSession: (ctx: APIContext) => Promise<ServerSession | null>;
}

/**
 * Monta el BFF de una app y sus dos guards. Uso: `crearBffDeApp(import.meta.env)`.
 *
 * `basePath` sale de `buildEnv.BASE_URL` y NO de `serverEnv(...)` a propósito:
 * `serverEnv` deja que `process.env` gane sobre el entorno de build, que es justo
 * lo que hace falta para los secretos —congelados en el bundle SSR— pero sería un
 * desastre para el prefijo de Astro, que solo conoce el build. Un `BASE_URL`
 * suelto en el contenedor mandaría los logins de la app a otro sitio.
 */
export function crearBffDeApp(buildEnv: EnvLike): BffDeApp {
  const env = serverEnv(buildEnv);

  const bff = createBff({
    config: resolveOidcConfig(env),
    sessionSecret: resolveSessionSecret(env),
    // El prefijo bajo el que Astro sirve esta app. Sin él, el guard redirige
    // al login de la RAÍZ del host, que en producción es el 404 de Traefik.
    // Se omite la clave en vez de pasar `undefined`: con `exactOptionalPropertyTypes`
    // no son lo mismo, y el valor por defecto de `createBff` ya es el correcto.
    ...(buildEnv.BASE_URL === undefined ? {} : { basePath: buildEnv.BASE_URL }),
    secureCookies: cookiesSeguras(env, 'modo'),
  });

  return {
    bff,
    async requirePageSession(ctx) {
      const session = await bff.getSession(toBffContext(ctx));
      if (!session) {
        // La petición puede llegar REESCRITA por dentro (entrada org-ful con la
        // marca `?__org=`, ADR 0056): el returnTo sale en la forma canónica, no
        // en la interna, o tras el login la barra se quedaría con la marca.
        const returnTo = returnToCanonico(ctx.url, bff.basePath);
        throw ctx.redirect(
          `${bff.basePath}/auth/login?returnTo=${encodeURIComponent(returnTo)}`,
          302,
        );
      }
      return { user: session.user, accessToken: session.tokens.accessToken };
    },
    getApiSession: sesionApi(bff),
  };
}
