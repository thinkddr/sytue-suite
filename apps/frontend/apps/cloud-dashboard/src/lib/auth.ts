/*
 * Wiring del BFF de @sytue/auth para Sytue DevX (SOLO servidor). Client OIDC
 * confidencial `sytue-cloud`. Emite la cookie de sesion httpOnly de la suite
 * (.sytue.eu). Importar unicamente desde endpoints/paginas SSR: nunca desde
 * islas de cliente (aqui vive el access token). docs/CONVENTIONS.md §4, §8.
 */
import {
  cookiesSeguras,
  createBff,
  resolveOidcConfig,
  resolveSessionSecret,
  serverEnv,
} from '@sytue/auth/server';

const env = serverEnv(import.meta.env);

export const bff = createBff({
  config: resolveOidcConfig(env),
  sessionSecret: resolveSessionSecret(env),
  // El prefijo bajo el que Astro sirve esta app. Sin él, el guard redirige
  // al login de la RAÍZ del host, que en producción es el 404 de Traefik.
  basePath: import.meta.env.BASE_URL,
  // La misma variable que el BFF de `server/bff.ts`: los dos leen la misma cookie
  // (lo fija `test/cookie-segura.test.ts`).
  secureCookies: cookiesSeguras(env, 'SYTUE_COOKIES_SECURE'),
});

/**
 * La de `@sytue/auth/server`, con la URL tal como llegó, como la copia que había aquí
 * (D25). Solo la usan las rutas de datos, que no leen la URL: la diferencia con la de
 * `server/bff.ts` está en el `returnTo` de un login, que aquí no se construye.
 */
export { toBffContextConLaUrlRecibida as toBffContext } from '@sytue/auth/server';

/** URL base del control-plane del PaaS (Sytue DevX API, cloud.sytue.eu / dev :8090). */
export function cloudBaseUrl(): string {
  return env.SYTUE_CLOUD_API_URL ?? env.PUBLIC_SYTUE_CLOUD_API_URL ?? 'https://cloud.sytue.eu';
}
