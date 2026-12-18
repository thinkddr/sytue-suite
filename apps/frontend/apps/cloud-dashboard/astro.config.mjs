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

/**
 * Sytue DevX — dashboard del PaaS. SSR (output server) porque el BFF OIDC y
 * los guards de sesión se ejecutan en el servidor (la cookie host-only nunca
 * llega como secreto al cliente). Preact 10 para las islas interactivas
 * (Deployments, DB Studio, editor SQL). Tailwind v4 via plugin de Vite.
 * Soberania 100% UE. docs/CONVENTIONS.md §4, §6, §14.
 */
export default defineConfig({
  site: 'https://cloud.sytue.eu',
  output: 'server',
  // Toda la app vive bajo el prefijo de su producto: la dirección canónica es
  // la de la ORGANIZACIÓN, https://<slug>.sytue.eu/cloud. Su subdominio propio
  // sirve el MISMO prefijo y redirige desde la raíz — las dos son válidas.
  //
  // Se hornea al construir (Astro no lo lee en caliente), y decide la URL de
  // los assets del HTML: por eso una imagen sirve UN prefijo y no la raíz.
  base: '/cloud',
  // Sin esto, Astro descarta el Host real y `Astro.url` acaba en
  // localhost: checkOrigin rechaza entonces todo POST con 403 (ver
  // @sytue/config/astro-security).
  // `csp`: script-src SIN 'unsafe-inline' (sytueCsp, astro-security.ts): Astro firma
  // sus scripts (también el aviso de instalación) y los de arranque, con el registro
  // del Service Worker, llegan de /arranque.js (sytueArranque).
  security: { ...sytueSecurity, csp: sytueCsp() },
  serverIslands: sytueServerIslands,
  adapter: node({ mode: 'standalone' }),
  integrations: [
    sytuePrecarga(),
    sytueHealthEndpoint(),
    sytueNoEncontrada(),
    sytueArranque({ serviceWorker: true }),
    preact({ compat: true }),
  ],
  server: { port: 4323, host: true },
  vite: {
    plugins: [tailwindcss()],
    ssr: { noExternal: ['@sytue/ui', '@sytue/shell', '@sytue/api-clients'] },
  },
});
