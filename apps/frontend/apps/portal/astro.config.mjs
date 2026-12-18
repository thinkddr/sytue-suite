// @ts-check
import { defineConfig } from 'astro/config';
import preact from '@astrojs/preact';
import node from '@astrojs/node';
import tailwindcss from '@tailwindcss/vite';
import { sytueHealthEndpoint } from '@sytue/config/astro-health';
import { sytuePrecarga } from '@sytue/config/astro-precarga';
import { sytueNoEncontrada } from '@sytue/config/astro-404';
import { sytueArranque } from '@sytue/config/astro-arranque';
import { sytueCsp, sytueSecurity, sytueServerIslands } from '@sytue/config/astro-security';
import { GUION_ANTES_DE_PINTAR } from './src/lib/guion-pasos';

/**
 * Sytue One — portal/lanzador (one.sytue.eu).
 *
 * SSR (output server) porque el BFF de @sytue/auth emite la cookie de sesion
 * httpOnly de la suite (.sytue.eu) y la shell se hidrata desde /auth/session.
 * Islands Preact + Tailwind v4 (tokens de @sytue/ui). Puerto dev 4321 (SPEC §6).
 */
export default defineConfig({
  site: 'https://one.sytue.eu',
  output: 'server',
  // Toda la app vive bajo el prefijo de su producto: la dirección canónica es
  // la de la ORGANIZACIÓN, https://<slug>.sytue.eu/one. Su subdominio propio
  // sirve el MISMO prefijo y redirige desde la raíz — las dos son válidas.
  //
  // Se hornea al construir (Astro no lo lee en caliente), y decide la URL de
  // los assets del HTML: por eso una imagen sirve UN prefijo y no la raíz.
  base: '/one',
  // Sin esto, Astro descarta el Host real y `Astro.url` acaba en
  // localhost: checkOrigin rechaza entonces todo POST con 403 (ver
  // @sytue/config/astro-security).
  // `csp`: script-src SIN 'unsafe-inline' (sytueCsp, astro-security.ts): Astro firma
  // sus scripts, los de arranque y el registro del Service Worker llegan de
  // /arranque.js (sytueArranque), y el guion de antes de pintar de los «Primeros
  // pasos», que como fichero llegaría tarde, va firmado por su texto.
  security: { ...sytueSecurity, csp: sytueCsp({ enLinea: [GUION_ANTES_DE_PINTAR] }) },
  serverIslands: sytueServerIslands,
  adapter: node({ mode: 'standalone' }),
  integrations: [
    sytuePrecarga(),
    sytueHealthEndpoint(),
    sytueNoEncontrada(),
    sytueArranque({ serviceWorker: true }),
    preact({ compat: true }),
  ],
  server: { port: 4321, host: true },
  vite: {
    plugins: [tailwindcss()],
    ssr: {
      // Los paquetes del workspace se transpilan (TS/JSX) en SSR.
      noExternal: [
        '@sytue/ui',
        '@sytue/shell',
        '@sytue/auth',
        '@sytue/api-clients',
        '@sytue/config',
        '@sytue/i18n',
      ],
    },
  },
});
