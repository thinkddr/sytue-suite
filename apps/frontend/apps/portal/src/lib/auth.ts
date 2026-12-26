/**
 * Wiring del BFF de @sytue/auth para el portal (SOLO servidor).
 *
 * Resuelve la configuración OIDC del client confidencial `sytue-one` desde el
 * entorno (nunca literales) y crea el BFF (login/callback/logout/session/
 * refresh) que emite una cookie de sesión host-only `__Host-`, httpOnly.
 * Importar únicamente desde endpoints/páginas SSR; jamás desde islas cliente.
 */
import { sinAdminPorPlan, type SytueUser } from '@sytue/auth';
import {
  cookiesSeguras,
  createBff,
  permsFromAccessToken,
  resolveOidcConfig,
  resolveSessionSecret,
  serverEnv,
  sesionApi,
} from '@sytue/auth/server';
import { puedeAdministrar } from '@sytue/ui';

const env = serverEnv(import.meta.env);

/** BFF singleton del portal (client OIDC `sytue-one`). */
export const bff = createBff({
  config: resolveOidcConfig(env),
  sessionSecret: resolveSessionSecret(env),
  // El prefijo bajo el que Astro sirve esta app. Sin él, el guard redirige
  // al login de la RAÍZ del host, que en producción es el 404 de Traefik.
  basePath: import.meta.env.BASE_URL,
  // En dev local (http://*.sytue.localhost) las cookies no son Secure. El portal lo dice
  // con `SYTUE_SECURE_COOKIES`, y no puede cambiar de variable: cambiaría el nombre de la
  // cookie en algún despliegue (lo fija `cookie-segura.test.ts`).
  secureCookies: cookiesSeguras(env, 'SYTUE_SECURE_COOKIES'),
});

/**
 * Adapta Astro (APIContext o Astro global) al BffContext mínimo, con la URL tal como
 * llegó, como lo hacía la copia que había aquí (D25).
 */
export { toBffContextConLaUrlRecibida as toBffContext } from '@sytue/auth/server';

/**
 * A quién se le ofrece Sytue Admin, en su tesela y en ⌘K. SE DECIDE EN EL SERVIDOR y no en
 * el navegador: aquí están el rol y el access token sin tener que exponer nada al cliente.
 * No es la comprobación de seguridad —`apps/console` rechaza a quien no deba entrar—, es no
 * ofrecer una puerta que va a dar un 403. Tampoco a quien se le cierra por plan: una cuenta
 * personal gratuita es `owner` de su organización personal y por rol la vería.
 */
export function ofrecerAdmin(session: {
  user: SytueUser;
  tokens: { accessToken: string };
}): boolean {
  return (
    puedeAdministrar(session.user.roles, permsFromAccessToken(session.tokens.accessToken)) &&
    !sinAdminPorPlan(session.user)
  );
}

/** URL base del Hub para la shell (cliente). */
export function hubBaseUrl(): string {
  return env.PUBLIC_SYTUE_HUB_BASE_URL ?? env.SYTUE_HUB_BASE_URL ?? 'https://hub.sytue.eu';
}

/**
 * Sytue Hub PARA HABLAR DESDE DENTRO DEL CLÚSTER.
 *
 * `hubBaseUrl()` es la pública y tiene que seguir siéndolo: viaja al navegador
 * como prop. Pero un BFF que llama al Hub corre en un pod, y ahí el nombre
 * público NO RESUELVE: `getaddrinfo ETIMEOUT hub.sytue.eu`, medido el
 * 2026-09-10 desde el propio contenedor. Sale como 502 —«la llamada no llegó a
 * ser HTTP»—, mientras que por el Service interno la misma ruta contesta.
 *
 * Es el patrón que ya usan `SYTUE_MAIL_INTERNAL_URL` y `SYTUE_DRIVE_INTERNAL_URL`
 * desde que el panel de cumplimiento tuvo este mismo fallo el 2026-08-14. Con
 * respaldo a la pública para no romper un despliegue sin la variable nueva.
 */
export function hubInternalUrl(): string {
  return env.SYTUE_HUB_INTERNAL_URL ?? env.SYTUE_HUB_BASE_URL ?? hubBaseUrl();
}

/** Sytue Drive desde el BFF: disponibilidad del almacenamiento externo. */
export function driveInternalUrl(): string {
  return (
    env.SYTUE_DRIVE_INTERNAL_URL ??
    env.SYTUE_DRIVE_BASE_URL ??
    env.PUBLIC_SYTUE_DRIVE_BASE_URL ??
    'https://drive.sytue.eu'
  );
}

/** URL base del Sytue Integration Gateway (apps conectadas de la org). Solo servidor. */
export function gatewayBaseUrl(): string {
  return env.SYTUE_INTEGRATIONS_BASE_URL ?? 'https://integrations.sytue.eu';
}

/**
 * URL pública de Sytue ID (el issuer OIDC). Es también el origen del perfil de
 * Apple (/account/apple.mobileconfig) y de las coordenadas de los clientes
 * nativos (/.well-known/sytue-clients.json).
 */
/**
 * Sytue ID. SOLO SE USA DESDE EL SERVIDOR —el onboarding y los dispositivos, en
 * `.astro` y en el BFF—, así que va por el Service interno: desde un pod el
 * nombre público no resuelve (`ETIMEOUT`, medido el 2026-09-10) y la llamada
 * muere antes de ser HTTP.
 *
 * EL ISSUER SIGUE SIENDO EL RESPALDO Y NO SE TOCA en ningún otro sitio: es lo
 * que se compara con el `iss` del token y ahí tiene que ser el público.
 */
export function idBaseUrl(): string {
  return (env.SYTUE_ID_INTERNAL_URL ?? env.SYTUE_OIDC_ISSUER ?? 'https://id.sytue.eu').replace(
    /\/$/,
    '',
  );
}

/**
 * Lee la sesión para endpoints API (BFF): devuelve null si no hay sesión válida
 * (el endpoint responde 401 con `respuestaSinSesion`). El access token solo se usa en
 * el servidor para autorizar llamadas federadas; jamás se envía al navegador.
 *
 * Es `sesionApi` de `@sytue/auth/server` sobre el BFF del portal, el mismo getter que
 * monta `crearBffDeApp` en el resto de apps: lo propio del portal es cómo se monta el
 * BFF (sus opciones de cookie), no cómo se lee la sesión. Aquí había una copia.
 */
export const getApiSession = sesionApi(bff);
