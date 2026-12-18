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
 * Sytue Chat — Astro 7 + Preact 10 (islands). SSR (output: 'server') porque el
 * BFF de autenticacion (OIDC+PKCE contra Sytue ID) y los proxies REST al servicio
 * Go Sytue Chat son endpoints de servidor. El WebSocket de tiempo real se abre
 * desde el navegador contra el servicio Go usando un ticket de corta duracion
 * emitido por el BFF (el access token nunca se persiste en el cliente). Tailwind
 * v4 via plugin de Vite; tokens de marca por `@sytue/ui/styles.css`. Puerto dev
 * 4330 (docs/CONVENTIONS.md §6).
 */
export default defineConfig({
  output: 'server',
  // Toda la app vive bajo el prefijo de su producto: la dirección canónica es
  // la de la ORGANIZACIÓN, https://<slug>.sytue.eu/rooms. Su subdominio propio
  // sirve el MISMO prefijo y redirige desde la raíz — las dos son válidas.
  //
  // Se hornea al construir (Astro no lo lee en caliente), y decide la URL de
  // los assets del HTML: por eso una imagen sirve UN prefijo y no la raíz.
  base: '/rooms',
  // Sin esto, Astro descarta el Host real y `Astro.url` acaba en
  // localhost: checkOrigin rechaza entonces todo POST con 403 (ver
  // @sytue/config/astro-security).
  // Y con `sytueCsp`, scripts sin 'unsafe-inline': los de arranque (con el registro del
  // Service Worker) llegan de /arranque.js; la ventana de la llamada es una página
  // propia con su política, y el Worker de e2ee de LiveKit es un fichero de este origen.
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
  server: { port: 4330, host: true },
  vite: {
    plugins: [tailwindcss()],
    ssr: { noExternal: ['@sytue/ui', '@sytue/shell', '@sytue/auth', '@sytue/api-clients'] },
  },
});
