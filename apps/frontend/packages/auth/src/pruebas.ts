/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * LO QUE LAS PRUEBAS DE LAS APPS NECESITAN PARA FIJAR CÓMO MONTAN SU BFF.
 *
 * Solo para pruebas (`@sytue/auth/pruebas`); ninguna ruta lo importa.
 *
 * Nació con la bandera `Secure` de las cookies (D25, 2026-12-14). El portal, Drive, la
 * ofimática de `@sytue/office`, la consola y Cloud montaban su BFF con su propio
 * `toBffContext` y su propia variable de entorno, y pasarlos a la pieza común (`cookiesSeguras`) no podía cambiar la bandera en
 * ningún despliegue: con ella cambia el NOMBRE de la cookie de sesión (`__Host-` solo va
 * con `Secure`), y toda sesión abierta se perdería. Cada app lo prueba importando SU
 * módulo con el entorno de cada despliegue, sin copiar este montaje.
 */
import type { EnvLike } from './config.js';
import type { Bff } from './server/bff.js';

/**
 * Los entornos con que se sirve una app de la web, en lo que toca a la bandera. Medidos en
 * `deploy/` el 2026-12-14. Solo llevan lo que la decide: el modo del build (`MODE`) y las
 * dos variables de cookie. `NODE_ENV` no la decide en ninguna app y no se toca.
 */
export const DESPLIEGUES = {
  /**
   * El chart (`deploy/helm/charts/sytue-frontend`, `deployment.yaml`) y `deploy/sytue-com`:
   * la build de producción (`MODE=production`) y ninguna variable de cookie.
   */
  produccion: { MODE: 'production' },
  /**
   * `deploy/compose` (`x-frontend-env`): `astro dev` con `SYTUE_SECURE_COOKIES=false` para
   * todas las apps. La consola y Cloud no leen esa variable.
   */
  compose: { MODE: 'development', SYTUE_SECURE_COOKIES: 'false' },
  /**
   * Una build de producción servida por http con las dos variables a `false`. No hay hoy un
   * despliegue así, pero es el que separa las tres formas de decidirlo: en los otros pueden
   * coincidir, y entonces cambiar una app de una a otra no se vería.
   */
  porHttp: { MODE: 'production', SYTUE_SECURE_COOKIES: 'false', SYTUE_COOKIES_SECURE: 'false' },
} as const satisfies Record<string, EnvLike>;

/** Lo que decide la bandera: se vacía antes de montar cada despliegue. */
const DE_LA_BANDERA = ['DEV', 'MODE', 'SYTUE_SECURE_COOKIES', 'SYTUE_COOKIES_SECURE'];

/** Lo mínimo para que el BFF se monte; no se llama a nadie con ello. */
export const OIDC_DE_PRUEBA: EnvLike = {
  SYTUE_OIDC_ISSUER: 'https://id.prueba.invalid',
  SYTUE_OIDC_CLIENT_ID: 'sytue-prueba',
  SYTUE_OIDC_CLIENT_SECRET: 'secreto-de-prueba',
  SYTUE_OIDC_REDIRECT_URI: 'https://app.prueba.invalid/auth/callback',
  SYTUE_OIDC_POST_LOGOUT_URI: 'https://www.prueba.invalid/',
  SYTUE_SESSION_SECRET: 'x'.repeat(32),
};

/**
 * `bun run dev` con el `.env.example` de la app: Astro en modo desarrollo y esas variables
 * (una `CLAVE=valor` por línea; las que empiezan por `#` son comentarios).
 */
export function entornoDeEjemplo(texto: string): EnvLike {
  const env: EnvLike = { MODE: 'development' };
  for (const linea of texto.split('\n')) {
    const t = linea.trim();
    const igual = t.indexOf('=');
    if (!t || t.startsWith('#') || igual <= 0) continue;
    env[t.slice(0, igual).trim()] = t.slice(igual + 1).trim();
  }
  return env;
}

/**
 * Si el BFF pone `Secure` a sus cookies. Se mira lo que se ve: con `Secure`, la cookie de
 * sesión se llama `__Host-…`. Para leerla se cierra la sesión solo en esta app
 * (`?scope=local`), que borra esa cookie y no pregunta nada a Sytue ID.
 */
export async function cookieSeguraDe(bff: Bff): Promise<boolean> {
  const nombres: string[] = [];
  const url = new URL('https://app.prueba.invalid/auth/logout?scope=local');
  await bff.logout({
    request: new Request(url),
    url,
    cookies: {
      get: () => undefined,
      set: (nombre) => void nombres.push(nombre),
      delete: (nombre) => void nombres.push(nombre),
    },
  });
  return nombres.some((nombre) => nombre.startsWith('__Host-'));
}

let importaciones = 0;

/**
 * Importa el módulo de una app que monta su BFF con `entorno` como el del contenedor y
 * dice si ese BFF pone `Secure`. Cada llamada es una importación NUEVA del módulo (una
 * ruta con `?despliegue=n`; con una URL `file:` Bun devolvería la de la caché), porque
 * los módulos leen el entorno al cargarse. El entorno del proceso se deja como estaba.
 */
export async function cookieSeguraDelModulo<M>(
  modulo: URL,
  bffDe: (m: M) => Bff,
  entorno: EnvLike,
): Promise<boolean> {
  const proceso = (globalThis as { process?: { env: EnvLike } }).process;
  if (!proceso) throw new Error('cookieSeguraDelModulo: sin process.env no hay entorno que poner');
  const vivo = proceso.env;
  const claves = new Set([
    ...DE_LA_BANDERA,
    ...Object.keys(entorno),
    ...Object.keys(OIDC_DE_PRUEBA),
  ]);
  const antes = new Map([...claves].map((k) => [k, vivo[k]] as const));
  try {
    for (const k of DE_LA_BANDERA) delete vivo[k];
    Object.assign(vivo, entorno, OIDC_DE_PRUEBA);
    const ruta = decodeURIComponent(modulo.pathname);
    const m = (await import(`${ruta}?despliegue=${++importaciones}`)) as M;
    return await cookieSeguraDe(bffDe(m));
  } finally {
    for (const [k, v] of antes) {
      if (v === undefined) delete vivo[k];
      else vivo[k] = v;
    }
  }
}

/**
 * `cookieSeguraDelModulo` en cada despliegue de `DESPLIEGUES` y en `local`: `astro dev`
 * con el `.env.example` de la app (`ejemplo`, su texto) o, si no tiene, sin variables.
 */
export async function cookieSeguraPorDespliegue<M>(
  modulo: URL,
  bffDe: (m: M) => Bff,
  ejemplo?: string,
): Promise<Record<keyof typeof DESPLIEGUES | 'local', boolean>> {
  const local = entornoDeEjemplo(ejemplo ?? '');
  return {
    produccion: await cookieSeguraDelModulo(modulo, bffDe, DESPLIEGUES.produccion),
    compose: await cookieSeguraDelModulo(modulo, bffDe, DESPLIEGUES.compose),
    porHttp: await cookieSeguraDelModulo(modulo, bffDe, DESPLIEGUES.porHttp),
    local: await cookieSeguraDelModulo(modulo, bffDe, local),
  };
}
