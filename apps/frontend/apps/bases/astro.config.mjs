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
import { GUION_SANDBOX } from './src/lib/scripts/sandbox';

/**
 * Sytue Bases — Astro 7 + Preact 10 (islands), SSR para el BFF.
 * Tailwind v4 vía plugin de Vite; tokens de marca por @sytue/ui.
 * Puerto dev 4337 (docs/CONVENTIONS.md §6; ADR 0068).
 */
export default defineConfig({
  output: 'server',
  base: '/bases',
  // Scripts sin 'unsafe-inline' (`sytueCsp`): los de arranque llegan de /arranque.js y
  // el del sandbox de scripts va firmado, porque su iframe `srcdoc` hereda la política.
  security: { ...sytueSecurity, csp: sytueCsp({ enLinea: [GUION_SANDBOX] }) },
  serverIslands: sytueServerIslands,
  adapter: node({ mode: 'standalone' }),
  integrations: [
    sytuePrecarga(),
    sytueHealthEndpoint(),
    sytueNoEncontrada(),
    sytueArranque(),
    preact({ compat: true }),
  ],
  server: { port: 4337, host: true },
  vite: {
    plugins: [tailwindcss()],
    ssr: { noExternal: ['@sytue/ui', '@sytue/shell', '@sytue/auth'] },
  },
});
