/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
/**
 * El Drive de la bóveda (`PrivateFileBrowser.tsx`, ADR 0086) montado de verdad: un
 * repositorio privado de prueba (`private-drive-fixture`), con sus ficheros subidos y
 * cifrados como en la app, y el explorador encima. Ejecutar: `bun test`.
 *
 * La lista es virtual: en happy-dom nada mide, así que se finge la geometría (cada fila
 * 53 px y la ventana 800) para que pinte filas.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterAll, afterEach, beforeAll, expect, setDefaultTimeout, spyOn, test } from 'bun:test';
import { render } from 'preact';
import type { SuiteMatrix } from '@sytue/offline/matrix';
import type { PrivateDriveBrowser } from '../client/private-browser.js';

if (typeof document === 'undefined') GlobalRegistrator.register();
// Los módulos de la app, DESPUÉS de registrar happy-dom (un `import` normal se evalúa
// antes): alguno crea un `EventTarget` al cargarse (`lib/lote.ts`) y tiene que ser del
// mismo mundo que los `Event` que le mandarán las demás pruebas del proceso.
const { I18nProvider } = await import('@sytue/i18n/preact');
const { ToastProvider } = await import('@sytue/ui');
const { privateDriveWriteFixture } =
  await import('../../../../packages/offline/src/matrix/private-drive-fixture.js');
const navegador = await import('../client/private-browser.js');
const { leerZip } = await import('../lib/zip-lector-fixture.js');
const { PrivateFileBrowser } = await import('./PrivateFileBrowser');
// Cada prueba abre su repositorio cifrado y sube sus ficheros: más que los 5 s de serie.
setDefaultTimeout(60_000);

const tick = (ms = 60): Promise<void> => new Promise((r) => setTimeout(r, ms));

// Lo que estas pruebas tocan del entorno compartido (los ficheros de prueba corren en el
// mismo proceso): se deja como estaba al terminar.
const PROPIAS = [
  'ondragenter',
  'ondragleave',
  'ondragover',
  'ondrop',
  'offsetHeight',
  'clientHeight',
  'offsetWidth',
  'clientWidth',
] as const;
const antes = {
  base: process.env.BASE_URL,
  url: '',
  props: new Map<string, PropertyDescriptor | undefined>(),
};
const happyDOM = (): { setURL: (url: string) => void } | undefined =>
  (globalThis as unknown as { happyDOM?: { setURL: (url: string) => void } }).happyDOM;

beforeAll(() => {
  // `import.meta.env` es `process.env` en Bun: la base de la app, como la pone Astro.
  process.env.BASE_URL = '/drive/';
  // Una URL de verdad (happy-dom arranca en `about:blank`, donde `replaceState` con una
  // ruta no hace nada): la vista lee y escribe en ella la carpeta abierta.
  antes.url = window.location.href;
  happyDOM()?.setURL('https://drive.example/drive');
  for (const prop of PROPIAS)
    antes.props.set(prop, Object.getOwnPropertyDescriptor(HTMLElement.prototype, prop));
  // happy-dom no tiene `ondragenter` y compañía en los elementos, y sin ellos Preact
  // escucha «DragEnter» (con mayúsculas) en vez de «dragenter»: como en un navegador.
  for (const prop of ['ondragenter', 'ondragleave', 'ondragover', 'ondrop'])
    if (!(prop in HTMLElement.prototype))
      Object.defineProperty(HTMLElement.prototype, prop, {
        configurable: true,
        writable: true,
        value: null,
      });
  // La geometría que happy-dom no tiene: filas de 53 px en una ventana de 800 x 1200.
  const alto = function (this: HTMLElement) {
    return this.hasAttribute('data-index') ? 53 : 800;
  };
  Object.defineProperty(HTMLElement.prototype, 'offsetHeight', { configurable: true, get: alto });
  Object.defineProperty(HTMLElement.prototype, 'clientHeight', { configurable: true, get: alto });
  for (const prop of ['offsetWidth', 'clientWidth'])
    Object.defineProperty(HTMLElement.prototype, prop, { configurable: true, get: () => 1200 });
});
afterAll(() => {
  if (antes.base === undefined) delete process.env.BASE_URL;
  else process.env.BASE_URL = antes.base;
  happyDOM()?.setURL(antes.url);
  for (const [prop, desc] of antes.props) {
    if (desc) Object.defineProperty(HTMLElement.prototype, prop, desc);
    else delete (HTMLElement.prototype as unknown as Record<string, unknown>)[prop];
  }
});

type Montaje = {
  host: HTMLElement;
  pre: PrivateDriveBrowser;
  cerrar: () => Promise<void>;
};
let actual: Montaje | null = null;
afterEach(async () => {
  await actual?.cerrar();
  actual = null;
  localStorage.clear();
  window.history.replaceState(null, '', '/drive');
  document.body.replaceChildren();
});

/** Un repositorio privado de prueba con `ficheros` (ruta → contenido) y `carpetas`. */
async function montar({
  section = 'my',
  carpetas = [] as string[],
  ficheros = {} as Record<string, string>,
  url = '/drive',
  antes,
}: {
  section?: string;
  carpetas?: string[];
  ficheros?: Record<string, string>;
  url?: string;
  /** Antes de montar, con el repositorio ya lleno; si devuelve una URL, se abre en ella. */
  antes?: (pre: PrivateDriveBrowser) => Promise<string | void>;
} = {}): Promise<Montaje> {
  const f = await privateDriveWriteFixture(),
    repository = f.open();
  await repository.initialize(f.state);
  const lifetime = new AbortController();
  const session = {
    client: { isClosed: false } as unknown as SuiteMatrix,
    storage: f.repository(),
    repository,
    signal: lifetime.signal,
    events: new EventTarget(),
    uploadFailed: false,
    resume: async () => {},
  };
  const pre = new navegador.PrivateDriveBrowser(session as never, 'https://drive.example/drive');
  for (const c of carpetas) await pre.api.createFolder(c);
  for (const [ruta, contenido] of Object.entries(ficheros))
    await pre.api.upload(ruta, new File([contenido], ruta.split('/').pop()!));
  window.history.replaceState(null, '', (antes && (await antes(pre))) || url);
  const host = document.body.appendChild(document.createElement('div'));
  render(
    <I18nProvider locale="es">
      <ToastProvider>
        <navegador.PrivateDriveProvider
          session={session as never}
          baseURL="https://drive.example/drive"
        >
          <PrivateFileBrowser section={section} />
        </navegador.PrivateDriveProvider>
      </ToastProvider>
    </I18nProvider>,
    host,
  );
  actual = {
    host,
    pre,
    cerrar: async () => {
      render(null, host);
      host.remove();
      lifetime.abort();
      await repository.close();
      await f.close();
    },
  };
  return actual;
}

/** Espera hasta que `cond` se cumpla (o falla con lo que haya en pantalla). */
async function hasta(cond: () => unknown, que: string): Promise<void> {
  for (let i = 0; i < 300; i++) {
    if (cond()) return;
    await tick();
  }
  throw new Error(`no llegó: ${que}\n${document.body.textContent?.slice(0, 800)}`);
}

/** El fichero que el repositorio de prueba trae de serie, en la raíz. */
const DE_SERIE = 'Private file';
/** Los nombres de las filas de la lista, en su orden (sin el de serie). */
const filas = (host: HTMLElement): string[] =>
  [...host.querySelectorAll('[data-drive-fila]')]
    .map((el) => el.getAttribute('aria-label')?.replace(/^Abrir (la carpeta )?/, '') ?? '')
    .filter((n) => n !== DE_SERIE);

const boton = (raiz: ParentNode, texto: string | RegExp): HTMLElement | undefined =>
  [...raiz.querySelectorAll<HTMLElement>('button, [role="radio"], [role="menuitem"]')].find((b) => {
    const nombre = b.getAttribute('aria-label') ?? b.textContent ?? '';
    return typeof texto === 'string' ? nombre.trim() === texto : texto.test(nombre);
  });

const casilla = (nombre: string): HTMLInputElement | undefined =>
  document.querySelector<HTMLInputElement>(`[aria-label="Seleccionar ${nombre}"]`) ?? undefined;

/**
 * PEDIDO (2026-12-05, «Aplica 20 mejoras…»): en la bóveda las cabeceras de la lista
 * ordenan, como en el Drive de servidor (antes eran rótulos mudos y la carpeta salía
 * siempre por nombre). El orden se hace aquí, en el cliente: el servicio no ve los
 * ficheros cifrados. Las carpetas siguen delante, y el orden elegido se recuerda.
 */
test('las cabeceras ordenan la carpeta de la bóveda y el orden se recuerda', async () => {
  const { host } = await montar({
    carpetas: ['/Fotos'],
    ficheros: {
      '/a.txt': 'x',
      '/b.txt': 'xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx',
      '/c.txt': 'xxxx',
    },
  });
  await hasta(() => filas(host).length === 4, 'las cuatro filas');
  expect(filas(host)).toEqual(['Fotos', 'a.txt', 'b.txt', 'c.txt']);
  const tamano = boton(host, /^Tamaño/);
  expect(tamano?.closest('[role="columnheader"]')).toBeTruthy();
  tamano!.click();
  await hasta(() => filas(host)[1] !== 'a.txt', 'el nuevo orden');
  const sentido = tamano!.closest('[role="columnheader"]')!.getAttribute('aria-sort');
  const porTamano =
    sentido === 'ascending' ? ['a.txt', 'c.txt', 'b.txt'] : ['b.txt', 'c.txt', 'a.txt'];
  expect(filas(host)).toEqual(['Fotos', ...porTamano]);
  expect(localStorage.getItem('sytue.drive.orden')).toStartWith('size:');
});

/**
 * PEDIDO (2026-12-05, «Aplica 20 mejoras…»): la bóveda cambia entre lista y cuadrícula
 * con el selector de la suite (y con «v»), y lo recuerda como el Drive de servidor. Su
 * cuadrícula no descifra ficheros para pintar miniaturas: cada tesela lleva su icono.
 */
test('lista o cuadrícula, con el selector y con «v», sin descifrar miniaturas', async () => {
  let descifrados = 0;
  const { host } = await montar({
    ficheros: { '/foto.png': 'png', '/nota.txt': 'hola' },
    antes: async (pre) => {
      const proto = Object.getPrototypeOf(pre) as Record<string, unknown>;
      for (const m of ['blob', 'blobURL']) {
        const orig = proto[m] as (...a: unknown[]) => unknown;
        proto[m] = function (this: unknown, ...a: unknown[]) {
          descifrados++;
          return orig.apply(this, a);
        };
      }
    },
  });
  await hasta(() => filas(host).length === 2, 'las filas');
  boton(host, 'Vista de cuadrícula')!.click();
  // Tres teselas: las dos de la prueba y la de serie.
  await hasta(() => host.querySelectorAll('[data-drive-item]').length === 3, 'las teselas');
  expect(host.querySelector('[data-drive-fila]')).toBeNull();
  expect(host.querySelector('img')).toBeNull();
  expect(descifrados).toBe(0);
  expect(JSON.stringify(localStorage)).toContain('grid');
  document.body.dispatchEvent(new KeyboardEvent('keydown', { key: 'v', bubbles: true }));
  await hasta(() => filas(host).length === 2, 'de vuelta la lista');
});

/**
 * PEDIDO (2026-12-05, «Aplica 20 mejoras…»): la bóveda selecciona (casillas, Mayús +
 * clic, ⌘A) y manda varios a la papelera de una vez, con confirmación y «Deshacer»
 * que los devuelve todos. Antes había que ir de uno en uno por su menú.
 */
test('varios a la papelera de una vez, confirmado y con «Deshacer»', async () => {
  const { host } = await montar({ ficheros: { '/a.txt': '1', '/b.txt': '2', '/c.txt': '3' } });
  await hasta(() => filas(host).length === 3, 'las filas');
  casilla('a.txt')!.click();
  await tick();
  casilla('c.txt')!.dispatchEvent(new MouseEvent('click', { bubbles: true, shiftKey: true }));
  await hasta(() => host.textContent?.includes('3 seleccionados'), 'el rango con Mayús');
  casilla('b.txt')!.click();
  await hasta(() => host.textContent?.includes('2 seleccionados'), 'la barra con dos');
  boton(host, /Papelera/)!.click();
  await hasta(() => boton(document, 'Enviar a la papelera'), 'la confirmación');
  boton(document, 'Enviar a la papelera')!.click();
  await hasta(() => filas(host).join() === 'b.txt', 'solo queda b.txt');
  await hasta(() => boton(document, 'Deshacer'), 'el aviso con «Deshacer»');
  boton(document, 'Deshacer')!.click();
  await hasta(() => filas(host).length === 3, 'vuelven los dos');
  // ⌘A marca todo lo que se ve.
  document.body.dispatchEvent(
    new KeyboardEvent('keydown', { key: 'a', ctrlKey: true, bubbles: true }),
  );
  await hasta(() => host.textContent?.includes('4 seleccionados'), '⌘A (con el de serie)');
});

/**
 * PEDIDO (2026-12-05, «Aplica 20 mejoras…»): «Mover» con varios marcados los lleva a
 * la carpeta de una vez (de uno en uno por dentro: cada movimiento reescribe el mismo
 * árbol cifrado).
 */
test('varios a otra carpeta de una vez', async () => {
  const { host, pre } = await montar({
    carpetas: ['/Fotos'],
    ficheros: { '/a.png': '1', '/b.png': '2', '/c.txt': '3' },
  });
  await hasta(() => filas(host).length === 4, 'las filas');
  casilla('a.png')!.click();
  casilla('b.png')!.click();
  await hasta(() => host.textContent?.includes('2 seleccionados'), 'dos marcados');
  boton(host, /^Mover$/)!.click();
  await hasta(() => document.body.textContent?.includes('Mover 2 elementos'), 'el diálogo');
  const dialogo = document.querySelector<HTMLElement>('[role="dialog"]')!;
  // Con los dos en la raíz, «Mover aquí» empieza apagado: ya están ahí.
  expect(dialogo.textContent).toContain('La selección ya está en esta carpeta.');
  await hasta(() => boton(dialogo, 'Fotos'), 'la carpeta destino');
  boton(dialogo, 'Fotos')!.click();
  await hasta(() => boton(dialogo, 'Mover aquí')?.hasAttribute('disabled') === false, 'destino');
  boton(dialogo, 'Mover aquí')!.click();
  await hasta(() => filas(host).join() === 'Fotos,c.txt', 'se fueron');
  const dentro = await pre.list('/Fotos');
  expect(dentro.items.map((i) => i.name).sort()).toEqual(['a.png', 'b.png']);
});

/**
 * «Descargar» con varios marcados, también en la bóveda: un ZIP armado en la página con
 * lo descifrado (el del servicio no ve los ficheros), con el nombre de siempre.
 * VISTO EN ROJO (2026-12-06): sin el botón en la barra de la selección, no llegaba «el
 * botón Descargar».
 */
test('«Descargar» con varios marcados baja un ZIP con lo descifrado', async () => {
  const { host } = await montar({ ficheros: { '/a.txt': 'uno', '/b.txt': 'dos' } });
  await hasta(() => filas(host).length === 2, 'las filas');
  const blobs = new Map<string, Blob>(),
    bajados: { nombre: string; zip: Blob | undefined }[] = [];
  const crear = spyOn(URL, 'createObjectURL').mockImplementation((b) => {
    const url = `blob:https://drive.example/${blobs.size}`;
    blobs.set(url, b as Blob);
    return url;
  });
  const pulsar = spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(function (
    this: HTMLAnchorElement,
  ) {
    bajados.push({ nombre: this.download, zip: blobs.get(this.getAttribute('href') ?? '') });
  });
  try {
    casilla('a.txt')!.click();
    casilla('b.txt')!.click();
    await hasta(() => host.textContent?.includes('2 seleccionados'), 'dos marcados');
    await hasta(() => boton(host, /^Descargar$/), 'el botón Descargar');
    boton(host, /^Descargar$/)!.click();
    await hasta(() => bajados.length === 1, 'la descarga');
    expect(bajados[0]!.nombre).toBe('sytue-drive.zip');
    const leido = leerZip(new Uint8Array(await bajados[0]!.zip!.arrayBuffer()));
    expect(leido.map((e) => [e.nombre, new TextDecoder().decode(e.datos)])).toEqual([
      ['a.txt', 'uno'],
      ['b.txt', 'dos'],
    ]);
  } finally {
    pulsar.mockRestore();
    crear.mockRestore();
  }
});

/**
 * PEDIDO (2026-12-05, «Aplica 20 mejoras…»): «Mostrar en su carpeta» deja el elemento
 * marcado y a la vista en su carpeta (antes abría la carpeta y había que buscarlo otra
 * vez). Desde Recientes o Destacados viaja en la URL por su id (`mark`), nunca por su
 * ruta: la bóveda no saca rutas del navegador.
 */
test('«Mostrar en su carpeta» lo deja marcado en su carpeta', async () => {
  // Como la deja «Mostrar en su carpeta» desde Recientes: `folder` y `mark`, los dos ids.
  const { host } = await montar({
    carpetas: ['/Docs'],
    ficheros: { '/Docs/uno.txt': '1', '/Docs/dos.txt': '2', '/Docs/tres.txt': '3' },
    antes: async (pre) => {
      const carpeta = (await pre.resolve('/Docs')).id!,
        fichero = (await pre.resolve('/Docs/dos.txt')).id!;
      return `/drive?section=my&folder=${carpeta}&mark=${fichero}`;
    },
  });
  await hasta(() => filas(host).length === 3, 'la carpeta');
  await hasta(() => casilla('dos.txt')?.checked, 'dos.txt marcado');
  expect(casilla('uno.txt')?.checked).toBe(false);
  expect(host.textContent).toContain('1 seleccionado');
  // La marca no se queda en la URL: recargar no vuelve a marcar.
  expect(new URL(window.location.href).searchParams.has('mark')).toBe(false);
});

/**
 * PEDIDO (2026-12-05, «Aplica 20 mejoras…»): desde Recientes, «Mostrar en su carpeta»
 * pasa a «Mi unidad» con la carpeta y el id de lo que hay que marcar en la URL, nunca
 * su ruta.
 */
test('desde Recientes, «Mostrar en su carpeta» lleva la marca por id', async () => {
  let id = '';
  const { host } = await montar({
    section: 'recent',
    carpetas: ['/Docs'],
    ficheros: { '/Docs/informe.txt': 'x' },
    antes: async (pre) => {
      id = (await pre.resolve('/Docs/informe.txt')).id!;
    },
  });
  await hasta(() => filas(host).length === 1, 'la fila de Recientes');
  const fila = host.querySelector<HTMLElement>('[data-drive-fila]')!;
  fila.dispatchEvent(new MouseEvent('contextmenu', { bubbles: true, clientX: 10, clientY: 10 }));
  await hasta(() => boton(document, 'Mostrar en su carpeta'), 'el menú de la fila');
  boton(document, 'Mostrar en su carpeta')!.click();
  await hasta(
    () => new URL(window.location.href).searchParams.get('section') === 'my',
    'Mi unidad',
  );
  const params = new URL(window.location.href).searchParams;
  expect(params.get('mark')).toBe(id);
  expect(params.get('folder')).toBeTruthy();
  expect(window.location.href).not.toContain('Docs');
});

/**
 * PEDIDO (2026-12-05, «Aplica 20 mejoras…»): desde un resultado de búsqueda, «Mostrar
 * en su carpeta» abre la carpeta, sale de la búsqueda y deja el fichero marcado, aunque
 * hubiera un filtro de tipo que lo escondiera.
 */
test('desde la búsqueda, «Mostrar en su carpeta» lo marca en su carpeta', async () => {
  const { host } = await montar({
    carpetas: ['/Docs'],
    ficheros: { '/Docs/uno.txt': '1', '/Docs/dos.txt': '2' },
  });
  await hasta(() => filas(host).length === 1, 'la raíz');
  const buscador = host.querySelector<HTMLInputElement>('#drive-private-search')!;
  buscador.value = 'dos';
  buscador.dispatchEvent(new Event('input', { bubbles: true }));
  await hasta(() => filas(host).join() === 'dos.txt', 'el resultado');
  const fila = host.querySelector<HTMLElement>('[data-drive-fila]')!;
  fila.dispatchEvent(new MouseEvent('contextmenu', { bubbles: true, clientX: 10, clientY: 10 }));
  await hasta(() => boton(document, 'Mostrar en su carpeta'), 'el menú de la fila');
  boton(document, 'Mostrar en su carpeta')!.click();
  await hasta(() => filas(host).join() === 'dos.txt,uno.txt', 'la carpeta Docs');
  await hasta(() => casilla('dos.txt')?.checked, 'dos.txt marcado');
  expect(casilla('uno.txt')?.checked).toBe(false);
  expect(buscador.value).toBe('');
});

/** Un `dragenter`/`dragleave` con ficheros del sistema, como los manda el navegador. */
function arrastre(tipo: 'dragenter' | 'dragleave' | 'drop', en: Element): void {
  const ev = new Event(tipo, { bubbles: true, cancelable: true });
  Object.defineProperty(ev, 'dataTransfer', { value: { types: ['Files'], items: [], files: [] } });
  en.dispatchEvent(ev);
}

/**
 * PEDIDO (2026-12-05, «Aplica 20 mejoras…»): al arrastrar ficheros del sistema sobre
 * «Mi unidad» aparece el velo «Suelta aquí para subir», el del Drive de servidor; antes
 * soltar funcionaba sin que nada lo dijera. Pasar por encima de las filas (que mandan
 * su propio `dragleave`) no lo hace parpadear, y en Recientes, donde no se sube, no sale.
 */
test('el velo de «Suelta aquí para subir», sin parpadeo', async () => {
  const { host } = await montar({ ficheros: { '/a.txt': '1', '/b.txt': '2' } });
  await hasta(() => filas(host).length === 2, 'las filas');
  const [primera, segunda] = [...host.querySelectorAll('[data-drive-fila]')];
  arrastre('dragenter', primera!);
  await hasta(() => host.querySelector('[data-drive-velo]'), 'el velo');
  expect(host.querySelector('[data-drive-velo]')!.textContent).toContain('Suelta aquí para subir');
  // Entra en la segunda fila antes de salir de la primera: sigue el velo.
  arrastre('dragenter', segunda!);
  arrastre('dragleave', primera!);
  await tick();
  expect(host.querySelector('[data-drive-velo]')).toBeTruthy();
  arrastre('dragleave', segunda!);
  await hasta(() => !host.querySelector('[data-drive-velo]'), 'sin velo al salir');
});

test('en Recientes no hay velo: ahí no se sube', async () => {
  const { host } = await montar({ section: 'recent', ficheros: { '/a.txt': '1' } });
  await hasta(() => filas(host).length === 1, 'la fila');
  arrastre('dragenter', host.querySelector('[data-drive-fila]')!);
  await tick(150);
  expect(host.querySelector('[data-drive-velo]')).toBeNull();
});

/**
 * PEDIDO (2026-12-05, «Aplica 20 mejoras…»): la subida dice por dónde va, «Subiendo
 * 2/3: acta.pdf», con su barra (antes solo se apagaba el «+»), y la franja se va al
 * terminar.
 */
test('la subida dice por qué fichero va', async () => {
  const { host } = await montar({ ficheros: { '/a.txt': '1' } });
  await hasta(() => filas(host).length === 1, 'la fila');
  const vistos = new Set<string>();
  const observador = new MutationObserver(() => {
    const franja = host.querySelector('[role="status"][aria-live="polite"]');
    if (franja?.textContent?.includes('Subiendo')) vistos.add(franja.textContent.trim());
  });
  observador.observe(host, { subtree: true, childList: true, characterData: true });
  const entrada = host.querySelector<HTMLInputElement>('input[type="file"]')!;
  const nuevos = ['uno.txt', 'dos.txt', 'tres.txt'].map((n) => new File([n], n));
  Object.defineProperty(entrada, 'files', { configurable: true, value: nuevos });
  entrada.dispatchEvent(new Event('change', { bubbles: true }));
  await hasta(() => filas(host).length === 4, 'los tres subidos');
  observador.disconnect();
  expect([...vistos]).toEqual([
    'Subiendo 1/3: uno.txt',
    'Subiendo 2/3: dos.txt',
    'Subiendo 3/3: tres.txt',
  ]);
  expect(host.textContent).not.toContain('Subiendo');
});

/**
 * PEDIDO (2026-12-05, «Aplica 20 mejoras…»): Recientes de la bóveda va por días
 * («Hoy», «Antes»…) como el del Drive de servidor, en la lista (rótulos que la lista
 * virtual salta al contar) y en la cuadrícula. Era una lista plana.
 */
test('Recientes por días, en la lista y en la cuadrícula', async () => {
  const { host } = await montar({ section: 'recent', ficheros: { '/nuevo.txt': '1' } });
  await hasta(() => filas(host).length === 1, 'la fila');
  const rotulos = () => [...host.querySelectorAll('h2')].map((h) => h.textContent);
  // El de serie es de octubre: cae en «Antes».
  expect(rotulos()).toEqual(['Hoy', 'Antes']);
  boton(host, 'Vista de cuadrícula')!.click();
  await hasta(
    () => host.querySelector('section[aria-label="Hoy"] [data-drive-item]'),
    'la rejilla',
  );
  expect(host.querySelector('section[aria-label="Hoy"]')!.textContent).toContain('nuevo.txt');
  expect(host.querySelector('section[aria-label="Antes"]')!.textContent).toContain(DE_SERIE);
});

/**
 * PEDIDO (2026-12-05, «Aplica 20 mejoras…»): la vista previa de la bóveda dice dónde va
 * («2 de 3», entre los ficheros) y, para lo que no tiene visor, enseña la ficha del
 * fichero (icono, nombre, tamaño, fecha y «No hay vista previa…») en vez de «No se pudo
 * cargar la vista previa», como si fallara. Y para eso no descifra nada.
 */
test('la vista previa cuenta y, sin visor, enseña la ficha sin descifrar', async () => {
  let descifrados = 0;
  const { host } = await montar({
    ficheros: { '/a.txt': 'hola', '/datos.bin': 'binario' },
    antes: async (pre) => {
      const proto = Object.getPrototypeOf(pre) as Record<string, unknown>;
      for (const m of ['blob', 'blobURL']) {
        const orig = proto[m] as (...a: unknown[]) => unknown;
        proto[m] = function (this: unknown, ...a: unknown[]) {
          descifrados++;
          return orig.apply(this, a);
        };
      }
    },
  });
  await hasta(() => filas(host).length === 2, 'las filas');
  host.querySelector<HTMLElement>('[aria-label="Abrir datos.bin"]')!.click();
  await hasta(() => document.querySelector('[data-drive-ficha]'), 'la ficha');
  const ficha = document.querySelector('[data-drive-ficha]')!;
  expect(ficha.textContent).toContain('datos.bin');
  expect(ficha.textContent).toContain('No hay vista previa para este tipo de archivo.');
  expect(document.body.textContent).not.toContain('No se pudo cargar la vista previa.');
  expect(document.querySelector('[data-drive-posicion]')!.textContent).toBe('2 de 3');
  expect(descifrados).toBe(0);
  // ← al de antes, que sí tiene visor.
  document.body.dispatchEvent(new KeyboardEvent('keydown', { key: 'ArrowLeft', bubbles: true }));
  await hasta(() => document.querySelector('[role="dialog"] pre')?.textContent === 'hola', 'a.txt');
  expect(document.querySelector('[data-drive-posicion]')!.textContent).toBe('1 de 3');
});
