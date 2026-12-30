// @ts-check
import { defineConfig } from 'astro/config';
import preact from '@astrojs/preact';
import sitemap, { ChangeFreqEnum } from '@astrojs/sitemap';
import tailwindcss from '@tailwindcss/vite';
import { sytueHealthEndpoint } from '@sytue/config/astro-health';
import { sytuePrecarga } from '@sytue/config/astro-precarga';

/**
 * Sytue One — sitio publico. Estatico (output static / SSG): la landing no
 * requiere sesion ni BFF; se sirve como HTML estatico con islas Preact puntuales
 * (client:visible/idle) para interactividad ligera. Tailwind v4 + tokens de
 * marca. Diseno moderno Sytue. Soberania 100% UE. docs/CONVENTIONS.md §0.8, §4.
 *
 * SEO (superficies publicas): SSG por defecto (TTFB minimo, CWV verdes),
 * canonical + hreflang (ingles BASE sin prefijo; el resto bajo su prefijo),
 * sitemap.xml via @astrojs/sitemap y robots.txt (public/robots.txt). Datos
 * estructurados JSON-LD y metadatos OpenGraph/Twitter viven en el layout.
 *
 * Rendimiento: islands con JS minimo, code-splitting, assets con hash e
 * inmutables (cache 1 ano), CSS inline por debajo del umbral, e imagenes
 * AVIF/WebP via el servicio de imagen de Astro (astro:assets, Sharp).
 */

/**
 * Los 26 idiomas de producto (docs/CONVENTIONS.md §13.1). El INGLES es la
 * base y va sin prefijo: `/` es una pagina real, no una redireccion, que es lo
 * que quieren tanto el rastreador como el `x-default`. El resto cuelgan de su
 * prefijo (`/es`, `/fr`, `/pl`…). Misma lista y etiquetas que `LOCALES` e
 * `intlTag` de @sytue/i18n: esto es un .mjs y no importa TypeScript.
 */
const LOCALES = [
  'en',
  'bg',
  'cs',
  'da',
  'de',
  'el',
  'es',
  'et',
  'fi',
  'fr',
  'ga',
  'hr',
  'hu',
  'is',
  'it',
  'lt',
  'lv',
  'mt',
  'nb',
  'nl',
  'pl',
  'pt',
  'ro',
  'sk',
  'sl',
  'sv',
];
const DEFAULT_LOCALE = 'en';

/**
 * Códigos hreflang por idioma (ISO 639-1). Sin región (`es`, `de`, `fr`, `en`…)
 * porque cada versión atiende a todos los hablantes de ese idioma en Europa y
 * fuera de ella (`es-ES`, `es-MX`, `de-AT`, `fr-BE`, `en-IE`…): restringirlo a
 * `es-ES` o `de-DE` enviaba a Austria, Bélgica o Latinoamérica al `x-default`.
 * Tiene que coincidir exactamente con `hreflangCode` en `src/lib/seo.ts`.
 */
const HREFLANG = Object.fromEntries(LOCALES.map((code) => [code, code]));

/** Rutas que solo redirigen (no se incluyen en el sitemap canónico). */
const SITEMAP_EXCLUIDOS = new Set([
  '/404',
  '/en',
  '/descargas',
  '/privacidad',
  '/terminos',
  '/office-europeo',
  '/es/office-europeo',
  '/ofimatica',
  '/ofimatica-europea',
]);

const PRODUCTOS_OFIMATICA = new Set(['docs', 'sheets', 'slides', 'pdf']);

export default defineConfig({
  site: 'https://sytue.eu',
  output: 'static',
  trailingSlash: 'never',
  // Astro 7.5.2 corrige navigator.connection == null en navegadores móviles;
  // precarga enlaces al pasar el cursor sin dependencias extra.
  prefetch: { defaultStrategy: 'hover' },

  // i18n: en por defecto (sin prefijo de ruta), el resto bajo /<locale>. Alimenta
  // hreflang (astro:i18n / @astrojs/sitemap) y las URLs canonicas alternas.
  i18n: {
    defaultLocale: DEFAULT_LOCALE,
    locales: LOCALES,
    routing: { prefixDefaultLocale: false, redirectToDefaultLocale: false },
  },

  /*
   * URLs espanolas de la etapa anterior (el sitio nacio con el espanol de base)
   * y alias directos para el pilar de ofimatica europea. En build estatico Astro
   * genera una pagina de redireccion por cada una, asi que cualquier enlace
   * entrante llega a su destino canonico sin 404. Los slugs nuevos van en INGLES
   * en todos los idiomas (`/es/office`, `/es/downloads`), con hreflang reciproco.
   */
  redirects: {
    '/en': '/',
    '/descargas': '/downloads',
    '/privacidad': '/privacy',
    '/terminos': '/terms',
    '/office-europeo': '/es/office',
    '/es/office-europeo': '/es/office',
    '/ofimatica': '/es/office',
    '/ofimatica-europea': '/es/office',
    // Enumeradas y no `/producto/[key]` -> `/product/[key]`: la ficha vive ahora
    // en `[...locale]/product/[key]`, y un redirect dinamico exige que el destino
    // sea una ruta con los MISMOS parametros. Espejo de PRODUCT_KEYS
    // (src/lib/product-content.ts): un producto nuevo no necesita entrada aqui,
    // porque nunca tuvo URL en espanol.
    ...Object.fromEntries(
      ['mail', 'drive', 'docs', 'calendar', 'contacts', 'rooms', 'cloud', 'id'].map((key) => [
        `/producto/${key}`,
        `/product/${key}`,
      ]),
    ),
  },

  integrations: [
    sytuePrecarga(),
    sytueHealthEndpoint(),
    preact({ compat: true }),
    // sitemap.xml + sitemap-index.xml automaticos. Excluye superficies que no
    // deben indexarse (404 y redirecciones). hreflang generado desde HREFLANG.
    sitemap({
      i18n: {
        defaultLocale: DEFAULT_LOCALE,
        locales: HREFLANG,
      },
      filter: (page) => {
        const pathname = new URL(page).pathname.replace(/\/$/, '') || '/';
        if (SITEMAP_EXCLUIDOS.has(pathname)) return false;
        if (pathname.startsWith('/producto/')) return false;
        if (pathname.endsWith('/product/pages')) return false;
        if (pathname.endsWith('/product/bases')) return false;
        return true;
      },
      serialize: (item) => {
        const pathname = new URL(item.url).pathname.replace(/\/$/, '') || '/';
        const sinIdioma = pathname.replace(/^\/[a-z]{2}(?=\/|$)/, '') || '/';
        let priority = 0.7;
        let changefreq = ChangeFreqEnum.WEEKLY;
        if (sinIdioma === '/') {
          priority = 1.0;
        } else if (sinIdioma === '/office') {
          priority = 0.95;
        } else if (
          sinIdioma === '/pricing' ||
          sinIdioma === '/downloads' ||
          (sinIdioma.startsWith('/product/') &&
            PRODUCTOS_OFIMATICA.has(sinIdioma.slice('/product/'.length)))
        ) {
          priority = 0.9;
        } else if (sinIdioma.startsWith('/product/') || sinIdioma === '/open-source') {
          priority = 0.8;
        } else if (
          sinIdioma === '/privacy' ||
          sinIdioma === '/terms' ||
          sinIdioma === '/legal' ||
          sinIdioma === '/accessibility'
        ) {
          priority = 0.3;
          changefreq = ChangeFreqEnum.MONTHLY;
        }
        return { ...item, priority, changefreq };
      },
    }),
  ],

  // Optimizacion de imagenes: AVIF/WebP con Sharp (astro:assets). Las <Image>
  // del sitio se sirven en formatos modernos con dimensiones explicitas (evita
  // CLS) y lazy-loading por defecto.
  image: {
    // Solo se optimizan imagenes de dominios propios (soberania: sin terceros).
    domains: ['sytue.eu'],
    service: { entrypoint: 'astro/assets/services/sharp' },
  },

  server: { port: 4324, host: true },

  build: {
    // Un unico CSS por pagina, con inline del critico por debajo del umbral para
    // acelerar el LCP sin bloquear el render.
    inlineStylesheets: 'auto',
    assets: '_astro',
  },

  vite: {
    plugins: [tailwindcss()],
    ssr: { noExternal: ['@sytue/ui'] },
    build: {
      // Presupuesto de bundle: avisa si un chunk JS supera 100 kB (sin
      // comprimir). El sitio publico debe cargar JS minimo (islands).
      chunkSizeWarningLimit: 100,
      cssCodeSplit: true,
      // Nombres con hash de contenido -> cache inmutable de 1 ano en el runtime.
      rollupOptions: {
        output: {
          entryFileNames: '_astro/[name].[hash].js',
          chunkFileNames: '_astro/[name].[hash].js',
          assetFileNames: '_astro/[name].[hash][extname]',
        },
      },
    },
  },
});
