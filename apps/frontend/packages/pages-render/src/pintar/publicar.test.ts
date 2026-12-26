/* SPDX-License-Identifier: Apache-2.0 */

import { describe, expect, test } from 'bun:test';
import type { DatosRender, ProductoRender } from '../contexto';
import type { Enlace, Nodo, Sitio } from '../ir/tipos';
import { publicar } from '../exportar/index';
import { pintarPagina } from './index';

const datos: DatosRender = {
  site: {
    id: 'site',
    slug: 'demo',
    sites_host: 'sites.example.test',
    canonical_host: 'demo.example.test',
    hosts: ['demo.example.test'],
    analytics: false,
  },
  images: {},
  files: {},
  fonts: {},
  forms: {},
  origins: { cast: 'https://cast.example.test', pages: 'https://pages.example.test' },
  now: '2026-09-29T00:00:00Z',
  legal: {
    holder_name: 'Sytue',
    tax_id: 'X',
    country: 'ES',
    address: { street: 'Calle Uno', postal_code: '28001', city: 'Madrid', region: '' },
    email: 'legal@example.test',
    phone: '',
    registry: '',
    privacy_contact: '',
  },
  store: null,
};

const sitio: Sitio = {
  version: 1,
  languages: { default: 'es', others: ['en'] },
  header: null,
  footer: null,
  components: [],
  seo: { site_name: { es: 'Sytue', en: 'Sytue' } },
  theme: {
    colors: {
      background: '#ffffff',
      text: '#111111',
      primary: '#000000',
      on_primary: '#ffffff',
      muted: '#eeeeee',
      border: '#dddddd',
    },
    fonts: { heading: 'inter', body: 'inter' },
    text_styles: {} as Sitio['theme']['text_styles'],
    radius: { sm: 4, md: 8, lg: 12 },
    container: 960,
  },
  pages: [
    {
      id: 'page000001',
      slug: { es: '', en: '' },
      title: { es: 'Inicio', en: 'Home' },
      description: { es: 'Descripción', en: 'Description' },
      show_header: false,
      show_footer: false,
      sections: [
        {
          id: 'section001',
          type: 'section',
          kind: 'hero',
          full_bleed: false,
          layout: {
            direction: 'column',
            gap: 0,
            padding: [0, 0, 0, 0],
            align: 'start',
            justify: 'start',
            wrap: false,
          },
          children: [
            {
              id: 'heading001',
              type: 'text',
              tag: 'h1',
              content: { es: [{ text: 'Hola' }], en: [{ text: 'Hello' }] },
            },
          ],
        },
      ],
    },
  ],
};

describe('publicar', () => {
  test('es determinista y emite cabeceras, legales y sitemap', () => {
    const hash = (bytes: Uint8Array) => new Bun.CryptoHasher('sha256').update(bytes).digest('hex');
    const a = publicar(sitio, datos, { base: '', vista: false, hash });
    const b = publicar(sitio, datos, { base: '', vista: false, hash });
    expect(a).toEqual(b);
    expect(a.archivos.map((f) => f.ruta)).toContain('es/legal/privacy/index.html');
    expect(a.archivos.map((f) => f.ruta)).toContain('sitemap.xml');
    expect(String(a.archivos.find((f) => f.ruta === 'es/index.html')?.contenido)).toContain(
      '<html lang="es">',
    );
  });

  test('toda página HTML preview empieza con la franja, incluidas legales y 404', () => {
    const hash = (bytes: Uint8Array) => new Bun.CryptoHasher('sha256').update(bytes).digest('hex');
    for (const base of ['', '/_vista/0123456789abcdef0123456789abcdef'] as const) {
      const vista = base !== '';
      const salida = publicar(sitio, datos, { base, vista, hash });
      const htmls = salida.archivos.filter((f) => f.ruta.endsWith('.html'));
      expect(htmls.some((f) => f.ruta.endsWith('404.html'))).toBe(true);
      expect(htmls.some((f) => f.ruta.includes('/legal/'))).toBe(true);
      for (const archivo of htmls) {
        const html = String(archivo.contenido);
        if (vista) {
          expect(html).toMatch(/<body><div class="sp-vista" role="status">/);
          expect(html.match(/class="sp-vista"/g)).toHaveLength(1);
          expect(html).toContain(
            archivo.ruta.startsWith('es/') ? '>Vista previa</div>' : '>Preview</div>',
          );
        } else expect(html).not.toContain('class="sp-vista"');
      }
    }
  });
});

// La preview de un sitio nuevo no depende de recursos públicos de una versión live.
test('preview conserva CSS, fuentes, imágenes y PDF dentro del token', () => {
  const ir = structuredClone(sitio);
  ir.pages[0]!.sections[0]!.children.push(
    {
      id: 'image00001',
      type: 'image',
      src: { asset: 'foto' },
      alt: { es: 'Foto' },
      fit: 'contain',
    },
    {
      id: 'button0001',
      type: 'button',
      label: { es: 'Documento' },
      variant: 'primary',
      action: { file: 'documento' },
    },
  );
  const conRecursos: DatosRender = {
    ...datos,
    images: { 'a:foto': { file: 'foto.png', ext: 'png', width: 100, height: 100, variants: [] } },
    files: {
      'a:documento': { file: '0123456789abcdef0123456789abcdef', name: 'Guía', bytes: 100 },
    },
    fonts: {
      inter: {
        name: 'Inter',
        fallback: 'sans-serif',
        scripts: ['latin'],
        faces: [
          { file: 'inter.woff2', style: 'normal', weight: '400', unicode_range: 'U+0000-00FF' },
        ],
      },
    },
  };
  const hash = (bytes: Uint8Array) => new Bun.CryptoHasher('sha256').update(bytes).digest('hex');
  for (const base of ['', '/_vista/0123456789abcdef0123456789abcdef'] as const) {
    const salida = publicar(ir, conRecursos, { base, vista: base !== '', hash });
    const css = salida.archivos.find((f) => f.ruta.endsWith('.css'))!;
    const html = String(salida.archivos.find((f) => f.ruta === 'es/index.html')!.contenido);
    expect(html).toContain(`href="${base}/${css.ruta}"`);
    expect(html).toContain(`src="${base}/_astro/foto.png"`);
    expect(html).toContain(`href="${base}/_astro/0123456789abcdef0123456789abcdef.pdf"`);
    expect(new TextDecoder().decode(css.contenido as Uint8Array)).toContain(
      `url(${base}/_astro/inter.woff2)`,
    );
    expect(html).toContain(`href="${base}/es/legal/privacy/"`);
    if (base !== '') expect(html).not.toContain('href="/_astro/');
    expect(salida.recursos).toEqual([
      '0123456789abcdef0123456789abcdef.pdf',
      'foto.png',
      'inter.woff2',
    ]);
  }
});

test('publica rellenos SVG accesibles sin pedir ficheros inexistentes ni usar data URLs', () => {
  const ir = structuredClone(sitio);
  ir.pages[0]!.sections[0]!.children.push(
    {
      id: 'portrait01',
      type: 'image',
      src: { placeholder: 'portrait' },
      alt: { es: 'Retrato' },
      fit: 'cover',
    },
    {
      id: 'missing001',
      type: 'image',
      src: { asset: 'ausente' },
      alt: { es: 'Sin foto' },
      decorative: true,
      fit: 'contain',
    },
  );
  const hash = (bytes: Uint8Array) => new Bun.CryptoHasher('sha256').update(bytes).digest('hex');
  for (const base of ['', '/_vista/0123456789abcdef0123456789abcdef'] as const) {
    const salida = publicar(ir, datos, { base, vista: base !== '', hash });
    const html = String(salida.archivos.find((f) => f.ruta === 'es/index.html')!.contenido);
    expect(html).toContain('viewBox="0 0 960 1200"');
    expect(html).toContain('role="img" aria-label="Retrato"');
    expect(html).toContain('aria-hidden="true"');
    expect(html).not.toContain('placeholder-');
    expect(html).not.toContain('data:image/');
    expect(salida.recursos).toEqual([]);
  }
});

test('los enlaces a un PDF ausente no inventan una URL pública', () => {
  const ir = structuredClone(sitio);
  ir.pages[0]!.sections[0]!.children.push({
    id: 'button0001',
    type: 'button',
    label: { es: 'Documento' },
    variant: 'primary',
    action: { file: 'ausente' },
  });
  const hash = (bytes: Uint8Array) => new Bun.CryptoHasher('sha256').update(bytes).digest('hex');
  const salida = publicar(ir, datos, { base: '', vista: false, hash });
  const html = String(salida.archivos.find((f) => f.ruta === 'es/index.html')!.contenido);
  expect(html).not.toContain('/_astro/ausente.pdf');
  expect(salida.recursos).toEqual([]);
});

const hashDe = (bytes: Uint8Array) => new Bun.CryptoHasher('sha256').update(bytes).digest('hex');
const fichero = (salida: ReturnType<typeof publicar>, ruta: string) =>
  String(salida.archivos.find((f) => f.ruta === ruta)!.contenido);

test('una página «no indexar» lo dice en su cabecera y sale del mapa del sitio', () => {
  const ir = structuredClone(sitio);
  ir.pages.push({
    ...structuredClone(ir.pages[0]!),
    id: 'page000002',
    slug: { es: 'borrador', en: 'draft' },
    noindex: true,
  });
  const salida = publicar(ir, datos, { base: '', vista: false, hash: hashDe });
  const robots = '<meta name="robots" content="noindex">';
  expect(fichero(salida, 'es/borrador/index.html')).toContain(robots);
  expect(fichero(salida, 'en/draft/index.html')).toContain(robots);
  expect(fichero(salida, 'es/index.html')).not.toContain(robots);
  const mapa = fichero(salida, 'sitemap.xml');
  expect(mapa).not.toContain('/borrador/');
  expect(mapa).not.toContain('/draft/');
  // La dirección es la canónica de la página, sin el nombre del fichero.
  expect(mapa).toContain('<loc>https://demo.example.test/es/</loc>');
  expect(mapa).not.toContain('index.html');
});

const producto = (id: string, extra: Partial<ProductoRender> = {}): ProductoRender => ({
  id,
  slug: { es: id },
  name: { es: `Taza ${id}`, en: `Mug ${id}` },
  description: { es: '' },
  category: 'tazas',
  images: [],
  vat_rate: 21,
  kind: 'general',
  max_per_order: 10,
  withdrawal_exempt: '',
  options: [],
  gpsr: null,
  food: null,
  variants: [
    {
      sku: id,
      options: {},
      price_cents: 1250,
      compare_at_cents: null,
      lowest_30d_cents: 1250,
      available: true,
    },
  ],
  ...extra,
});

const conRejilla = (source: Extract<Nodo, { type: 'product_grid' }>['source'], limit = 12) => {
  const ir = structuredClone(sitio);
  ir.pages[0]!.sections[0]!.children.push({
    id: 'grid000001',
    type: 'product_grid',
    source,
    limit,
    columns: 3,
    show_price: true,
    show_add_to_cart: true,
  });
  return ir;
};

const conCatalogo = (products: ProductoRender[]): DatosRender => ({
  ...datos,
  images: { 'a:foto-1': { file: 'foto.jpg', ext: 'jpg', width: 800, height: 600, variants: [] } },
  store: {
    mode: 'test',
    checkout: false,
    currency: 'EUR',
    countries: ['ES'],
    payment_options: [],
    shipping: [],
    terms: { delivery_time: {}, returns_address: '' },
    withdrawal_days: 14,
    products,
  },
});

/** Los espacios de `Intl` no son el espacio normal. */
const conEspacios = (html: string) => html.replace(/[\u00a0\u202f]/g, ' ');

test('la rejilla publica los productos del catálogo, con su foto y su precio', () => {
  const salida = publicar(
    conRejilla({ all: true }),
    conCatalogo([
      producto('a', {
        name: { es: 'Taza <b>"azul"</b>', en: 'Blue mug' },
        description: { es: 'Hecha a mano & cocida' },
        images: ['borrada', 'foto-1'],
      }),
      producto('b', {
        variants: [
          {
            sku: 'b1',
            options: {},
            price_cents: 900,
            compare_at_cents: 1500,
            lowest_30d_cents: 1100,
            available: true,
          },
          {
            sku: 'b2',
            options: {},
            price_cents: 500,
            compare_at_cents: null,
            lowest_30d_cents: 500,
            available: false,
          },
        ],
      }),
      producto('c', { variants: [{ ...producto('c').variants[0]!, available: false }] }),
    ]),
    { base: '', vista: false, hash: hashDe },
  );
  const html = conEspacios(fichero(salida, 'es/index.html'));
  expect(html).toContain('aria-label="Productos"');
  // Lo que escribe quien edita el catálogo entra como texto, nunca como marcado.
  expect(html).toContain('Taza &lt;b&gt;&quot;azul&quot;&lt;/b&gt;');
  expect(html).toContain('Hecha a mano &amp; cocida');
  expect(html).toContain('<img src="/_astro/foto.jpg" alt="" width="800" height="600"');
  expect(html).toContain('<p class="sp-precio t-body">12,50 €</p>');
  // La más barata está agotada: manda la que se puede comprar, con su rebaja bien anunciada.
  expect(html).toContain('Desde 9,00 € <del>15,00 €</del>');
  expect(html).toContain('Precio más bajo de los 30 días anteriores: 11,00 €');
  expect(html.match(/>Agotado</g)).toHaveLength(1);
  // Las fichas y el carrito no se generan todavía: nada de enlaces a ninguna parte.
  expect(html).not.toContain('/p/');
  expect(html).not.toContain('/cart/');
  expect(salida.recursos).toContain('foto.jpg');
  expect(conEspacios(fichero(salida, 'en/index.html'))).toContain('From €9.00');
  // Sin compra en la web no hay condiciones de venta que enseñar.
  expect(salida.archivos.map((a) => a.ruta)).not.toContain('es/legal/terms/index.html');
});

test('la rejilla respeta el origen, el orden elegido y el tope', () => {
  const catalogo = conCatalogo([
    producto('a'),
    producto('b', { category: 'platos' }),
    producto('c'),
  ]);
  const nombres = (ir: Sitio) =>
    [
      ...fichero(
        publicar(ir, catalogo, { base: '', vista: false, hash: hashDe }),
        'es/index.html',
      ).matchAll(/<h3 class="t-h4">([^<]+)</g),
    ].map((m) => m[1]);
  expect(nombres(conRejilla({ all: true }, 2))).toEqual(['Taza a', 'Taza b']);
  expect(nombres(conRejilla({ category: 'platos' }))).toEqual(['Taza b']);
  expect(nombres(conRejilla({ products: ['c', 'no-existe', 'a'] }))).toEqual(['Taza c', 'Taza a']);
});

test('sin productos, la web no publica una sección vacía y el lienzo lo explica', () => {
  const ir = conRejilla({ all: true });
  const html = fichero(
    publicar(ir, datos, { base: '', vista: false, hash: hashDe }),
    'es/index.html',
  );
  expect(html).not.toContain('sp-product_grid');
  const lienzo = pintarPagina(ir, datos, 'page000001', 'es', {
    modo: 'lienzo',
    urlRecurso: (n) => n,
    puntoDeCorte: 'desktop',
  });
  expect(lienzo.html).toContain('data-node="grid000001"');
  expect(lienzo.html).toContain('Aquí saldrán los productos visibles de tu catálogo.');
});

test('la imagen al compartir y el icono salen con su dirección, y la de la página manda', () => {
  const ir = structuredClone(sitio);
  ir.seo.og_image = { asset: 'general' };
  ir.seo.favicon = { asset: 'icono' };
  ir.pages.push({
    ...structuredClone(ir.pages[0]!),
    id: 'page000002',
    slug: { es: 'menu', en: 'menu' },
    og_image: { library: 'mesa' },
  });
  const im = (file: string, ext: 'jpg' | 'png') => ({
    file,
    ext,
    width: 10,
    height: 10,
    variants: [],
  });
  const conImagenes: DatosRender = {
    ...datos,
    images: {
      'a:general': im('general.jpg', 'jpg'),
      'a:icono': im('icono.png', 'png'),
      'l:mesa': im('mesa.jpg', 'jpg'),
    },
  };
  const salida = publicar(ir, conImagenes, { base: '', vista: false, hash: hashDe });
  const og = (f: string) =>
    `<meta property="og:image" content="https://demo.example.test/_astro/${f}">`;
  const portada = fichero(salida, 'es/index.html');
  expect(portada).toContain(og('general.jpg'));
  expect(portada).toContain('<link rel="icon" type="image/png" href="/_astro/icono.png">');
  expect(fichero(salida, 'es/menu/index.html')).toContain(og('mesa.jpg'));
  expect(salida.recursos).toEqual(['general.jpg', 'icono.png', 'mesa.jpg']);
  // Un relleno no se puede compartir: mejor sin imagen que con una dirección rota.
  ir.seo.og_image = { placeholder: 'photo' };
  delete ir.seo.favicon;
  const sin = fichero(
    publicar(ir, conImagenes, { base: '', vista: false, hash: hashDe }),
    'es/index.html',
  );
  expect(sin).not.toContain('og:image');
  expect(sin).not.toContain('rel="icon"');
});

test('un enlace peligroso no llega a la web y la pestaña nueva va protegida', () => {
  const ir = structuredClone(sitio);
  const boton = (id: string, action: Enlace): Nodo => ({
    id,
    type: 'button',
    label: { es: id },
    variant: 'primary',
    action,
  });
  ir.pages[0]!.sections[0]!.children.push(
    boton('button0001', { url: 'javascript:alert(1)' }),
    boton('button0002', { url: 'data:text/html,hola' }),
    boton('button0003', { url: 'vbscript:x' }),
    boton('button0004', { url: 'https://example.test/a?b=1&c=2', new_tab: true }),
    boton('button0005', { url: 'https://example.test/' }),
  );
  const html = fichero(
    publicar(ir, datos, { base: '', vista: false, hash: hashDe }),
    'es/index.html',
  );
  expect(html).not.toContain('javascript:');
  expect(html).not.toContain('data:text');
  expect(html).not.toContain('vbscript:');
  expect(html).toContain(
    'href="https://example.test/a?b=1&amp;c=2" target="_blank" rel="noopener noreferrer"',
  );
  expect(html).toContain('href="https://example.test/">');
});

test('la barra legal se lee en el idioma de la página, no con las claves del servicio', () => {
  const salida = publicar(sitio, datos, { base: '', vista: false, hash: hashDe });
  expect(fichero(salida, 'es/index.html')).toContain('>Aviso legal</a>');
  expect(fichero(salida, 'en/index.html')).toContain('>Legal notice</a>');
});

test('una tabla recibe los estilos de tabla: la clase del CSS es la del HTML', () => {
  const ir = structuredClone(sitio);
  ir.pages[0]!.sections[0]!.children.push({
    id: 'table00001',
    type: 'table',
    caption: { es: 'Tarifas' },
    header: [{ es: 'Servicio' }],
    rows: [[{ es: 'Corte' }]],
  });
  const salida = publicar(ir, datos, { base: '', vista: false, hash: hashDe });
  expect(fichero(salida, 'es/index.html')).toContain('class="sp-table ');
  const css = salida.archivos.find((f) => f.ruta.endsWith('.css'))!;
  expect(new TextDecoder().decode(css.contenido as Uint8Array)).toContain('.sp-table table{');
});
