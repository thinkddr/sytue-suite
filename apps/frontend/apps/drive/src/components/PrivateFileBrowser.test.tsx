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
import type { SubidaPendiente } from '@sytue/offline/vault/drive';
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
const { PqVaultError } = await import('@sytue/offline/vault');
const { catalogs } = await import('@sytue/i18n');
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

/** Lo que la app lee de la sesión de la bóveda sobre las subidas del diario. */
type SesionDePrueba = {
  uploadFailed: boolean;
  pendientes: readonly SubidaPendiente[];
};
type Montaje = {
  host: HTMLElement;
  pre: PrivateDriveBrowser;
  /** Otra sección con la bóveda abierta: el explorador se monta de nuevo, como en Shell. */
  seccion: (section: string) => void;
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
  pendientes = [],
  fallida = false,
  reanudar,
}: {
  section?: string;
  carpetas?: string[];
  ficheros?: Record<string, string>;
  url?: string;
  /** Antes de montar, con el repositorio ya lleno; si devuelve una URL, se abre en ella. */
  antes?: (pre: PrivateDriveBrowser) => Promise<string | void>;
  /** Lo que la reanudación al abrir dejó en el diario. */
  pendientes?: readonly SubidaPendiente[];
  /** Si esa reanudación dejó algo que no es la fusión (`uploadFailed`). */
  fallida?: boolean;
  /** Lo que hace «Reanudar» con la sesión; avisa del cambio como la de verdad. */
  reanudar?: (sesion: SesionDePrueba) => void;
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
    uploadFailed: fallida,
    pendientes,
    resume: async (): Promise<void> => {
      reanudar?.(session);
      session.events.dispatchEvent(new Event('change'));
    },
  };
  const pre = new navegador.PrivateDriveBrowser(session as never, 'https://drive.example/drive');
  for (const c of carpetas) await pre.api.createFolder(c);
  for (const [ruta, contenido] of Object.entries(ficheros))
    await pre.api.upload(ruta, new File([contenido], ruta.split('/').pop()!));
  window.history.replaceState(null, '', (antes && (await antes(pre))) || url);
  const host = document.body.appendChild(document.createElement('div'));
  // Shell vuelve a montar el explorador en cada clic del menú (`key={navigation}`); el
  // proveedor de la bóveda abierta se queda.
  let navegacion = 0;
  const pintar = (seccion: string) =>
    render(
      <I18nProvider locale="es">
        <ToastProvider>
          <navegador.PrivateDriveProvider
            session={session as never}
            baseURL="https://drive.example/drive"
          >
            <PrivateFileBrowser key={navegacion++} section={seccion} />
          </navegador.PrivateDriveProvider>
        </ToastProvider>
      </I18nProvider>,
      host,
    );
  pintar(section);
  actual = {
    host,
    pre,
    seccion: pintar,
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

/** El texto de la puerta para una fusión en curso (`vault.releaseMerging`). */
const FUSION = catalogs.es['vault.releaseMerging'] as string;
/** Lo que el repositorio de prueba contesta mientras dura una fusión: `merging`. */
function vallaDeFusion(pre: PrivateDriveBrowser, metodos: string[]): { abrir: () => void } {
  const repo = pre.session.repository as unknown as Record<string, (...a: unknown[]) => unknown>;
  let cerrada = true;
  for (const m of metodos) {
    const real = repo[m]!.bind(repo);
    repo[m] = (...a: unknown[]) =>
      cerrada ? Promise.reject(new PqVaultError('merging')) : real(...a);
  }
  return { abrir: () => (cerrada = false) };
}

/**
 * Con la bóveda ya abierta, una fusión cierra la organización y la bóveda no deja
 * escribir. Subir no es un fallo: lo que quedaba por subir espera, con el texto de la
 * puerta y sin rojo, y «Reintentar» lo sube cuando acaba, sin volver a elegirlo. Antes
 * salía «No se pudo subir el archivo» en rojo y lo que faltaba se perdía.
 *
 * VISTO EN ROJO (2026-12-14), sobre el explorador anterior: no llegaba «lo que espera a
 * la fusión», y en pantalla estaba «No se pudo subir el archivo.».
 */
test('subir durante una fusión no es un fallo: lo que falta espera a que acabe', async () => {
  const { host, pre } = await montar({ ficheros: { '/a.txt': '1' } });
  await hasta(() => filas(host).length === 1, 'la fila');
  const repo = pre.session.repository;
  const subir = repo.upload.bind(repo);
  const fusion = { cerrada: false };
  let subidas = 0;
  (repo as { upload: unknown }).upload = (...a: Parameters<typeof subir>) => {
    // El primero sube; la fusión empieza con el segundo.
    if (++subidas === 2) fusion.cerrada = true;
    return fusion.cerrada ? Promise.reject(new PqVaultError('merging')) : subir(...a);
  };
  const entrada = host.querySelector<HTMLInputElement>('input[type="file"]')!;
  const nuevos = ['uno.txt', 'dos.txt', 'tres.txt'].map((n) => new File([n], n));
  Object.defineProperty(entrada, 'files', { configurable: true, value: nuevos });
  entrada.dispatchEvent(new Event('change', { bubbles: true }));
  await hasta(() => host.querySelector('[data-drive-en-espera]'), 'lo que espera a la fusión');
  const espera = host.querySelector<HTMLElement>('[data-drive-en-espera]')!;
  expect(espera.textContent).toContain(FUSION);
  await hasta(() => filas(host).length === 2, 'uno.txt, que sí subió');
  expect(filas(host).sort()).toEqual(['a.txt', 'uno.txt']);
  expect(document.querySelector('[data-toast="danger"]')).toBeNull();
  expect(document.body.textContent).not.toContain('No se pudo subir el archivo.');

  // Acaba la fusión: «Reintentar» sube los dos que faltaban, y el aviso se va.
  fusion.cerrada = false;
  boton(espera, 'Reintentar')!.click();
  await hasta(() => filas(host).length === 4, 'los que esperaban');
  expect(filas(host).sort()).toEqual(['a.txt', 'dos.txt', 'tres.txt', 'uno.txt']);
  await hasta(() => !host.querySelector('[data-drive-en-espera]'), 'sin aviso');
});

/** Los avisos que hay en pantalla. */
const avisos = () => [...document.querySelectorAll<HTMLElement>('[data-toast]')];
/**
 * Hace `accion` y devuelve los avisos que salieron por ella, cuando `listo` dice que
 * terminó. Antes se descartan los que había, con su botón (quitar el nodo no basta: el
 * proveedor lo vuelve a pintar, y al abrirse un diálogo los avisos se pintan de nuevo
 * dentro de él). El de la fusión sale igual en cada paso, y uno viejo daba la prueba
 * por buena antes de que acabara la operación.
 */
async function avisosDe(
  accion: () => void,
  listo: () => unknown,
  que: string,
): Promise<{ tono: string; texto: string }[]> {
  for (const a of avisos()) boton(a, 'Descartar notificación')?.click();
  await hasta(() => avisos().length === 0, 'sin avisos de antes');
  accion();
  await hasta(() => listo() && avisos().length > 0, que);
  // Lo que pudiera llegar detrás (un rojo después del aviso bueno) también cuenta.
  await tick(300);
  return avisos().map((a) => ({
    tono: a.dataset.toast ?? '',
    texto: (a.textContent ?? '').replace('Descartar notificación', '').trim(),
  }));
}

/**
 * Mandar a la papelera y mover, de uno o de varios, durante una fusión: el aviso es el
 * de la puerta, sin rojo, y no se ha movido ni borrado nada.
 *
 * VISTO EN ROJO (2026-12-14), sobre el explorador anterior: no llegaba «el aviso de la
 * fusión», y en pantalla estaba «No se pudo enviar a la papelera.». Y devolviendo el
 * mover de varios a `{ tone: 'danger', title: t('files.batch.moveFailed') }`: los avisos
 * del mover eran `danger` «No se pudo mover la selección.» y no el de la fusión.
 */
test('papelera y mover durante una fusión se avisan como la puerta, sin rojo', async () => {
  const { host, pre } = await montar({
    carpetas: ['/Fotos'],
    ficheros: { '/a.png': '1', '/b.png': '2' },
  });
  await hasta(() => filas(host).length === 3, 'las filas');
  const valla = vallaDeFusion(pre, ['delete', 'move']);

  casilla('a.png')!.click();
  await hasta(() => host.textContent?.includes('1 seleccionado'), 'uno marcado');
  const papelera = await avisosDe(
    () => boton(host, /Papelera/)!.click(),
    () => true,
    'el aviso de la papelera',
  );
  expect(papelera).toEqual([{ tono: 'info', texto: expect.stringContaining(FUSION) }]);

  casilla('b.png')!.click();
  await hasta(() => host.textContent?.includes('2 seleccionados'), 'dos marcados');
  boton(host, /^Mover$/)!.click();
  await hasta(() => document.body.textContent?.includes('Mover 2 elementos'), 'el diálogo');
  const dialogo = document.querySelector<HTMLElement>('[role="dialog"]')!;
  await hasta(() => boton(dialogo, 'Fotos'), 'la carpeta destino');
  boton(dialogo, 'Fotos')!.click();
  await hasta(() => boton(dialogo, 'Mover aquí')?.hasAttribute('disabled') === false, 'destino');
  const mover = await avisosDe(
    () => boton(dialogo, 'Mover aquí')!.click(),
    () => !dialogo.isConnected || !document.body.textContent?.includes('Mover 2 elementos'),
    'el aviso al mover',
  );
  expect(mover).toEqual([{ tono: 'info', texto: expect.stringContaining(FUSION) }]);
  valla.abrir();
  expect((await pre.list('/')).items.map((i) => i.name).sort()).toEqual([
    'Fotos',
    'Private file',
    'a.png',
    'b.png',
  ]);
});

/**
 * Si la fusión empieza a mitad de un lote, debajo del aviso va lo que sí se hizo: en la
 * papelera, cuántos llegaron; al deshacer, cuántos siguen en la papelera. Sin eso el
 * aviso solo decía la fusión y parecía que no había pasado nada.
 *
 * VISTO EN ROJO (2026-12-14), sin el detalle en `avisoDeFallo`: el aviso de la papelera
 * era solo el de la fusión, sin «Se envió 1 elemento a la papelera.», y el de deshacer,
 * sin «siguen en la papelera».
 */
test('un lote a medias por la fusión dice lo que se hizo', async () => {
  const { host, pre } = await montar({
    ficheros: { '/a.png': '1', '/b.png': '2', '/c.png': '3' },
  });
  await hasta(() => filas(host).length === 3, 'las filas');
  const repo = pre.session.repository as unknown as Record<string, (...a: unknown[]) => unknown>;
  const borrar = repo['delete']!.bind(repo);
  let borrados = 0;
  // El primero llega a la papelera; la fusión empieza con el segundo.
  repo['delete'] = (...a: unknown[]) =>
    ++borrados === 2 ? Promise.reject(new PqVaultError('merging')) : borrar(...a);
  const confirmar = async () => {
    boton(host, /Papelera/)!.click();
    await hasta(() => document.querySelector('[role="dialog"]'), 'la confirmación');
    return boton(document.querySelector<HTMLElement>('[role="dialog"]')!, 'Enviar a la papelera')!;
  };
  casilla('a.png')!.click();
  casilla('b.png')!.click();
  await hasta(() => host.textContent?.includes('2 seleccionados'), 'dos marcados');
  const enviar = await confirmar();
  const papelera = await avisosDe(
    () => enviar.click(),
    () => true,
    'el aviso de la papelera',
  );
  expect(papelera).toEqual([
    {
      tono: 'info',
      texto: expect.stringMatching(
        new RegExp(`${FUSION}.*Se envió 1 elemento a la papelera\\.`, 'u'),
      ),
    },
  ]);

  // Ahora sí se van los dos que quedan, y al deshacer la fusión ya ha empezado.
  repo['delete'] = borrar;
  await hasta(() => filas(host).join() === 'b.png,c.png', 'b.png y c.png siguen');
  casilla('b.png')!.click();
  casilla('c.png')!.click();
  await hasta(() => host.textContent?.includes('2 seleccionados'), 'otros dos marcados');
  (await confirmar()).click();
  await hasta(
    () => avisos().some((a) => a.dataset.toast === 'success' && boton(a, 'Deshacer')),
    'el aviso con «Deshacer»',
  );
  vallaDeFusion(pre, ['restore']);
  const conDeshacer = avisos().find((a) => boton(a, 'Deshacer'))!;
  const deshacer = await avisosDe(
    () => boton(conDeshacer, 'Deshacer')!.click(),
    () => true,
    'el aviso al deshacer',
  );
  expect(deshacer).toEqual([
    {
      tono: 'info',
      texto: expect.stringMatching(
        new RegExp(
          `${FUSION}.*No se pudieron restaurar 2 elementos; siguen en la papelera\\.`,
          'u',
        ),
      ),
    },
  ]);
});

/**
 * Lo que espera a la fusión sigue ahí al ir a otra sección y volver (el explorador se
 * vuelve a montar en cada clic del menú), y dice qué espera. Si al reintentar falla otra
 * cosa, la franja deja de decir la fusión: se dice el fallo con lo que no se subió, y lo
 * que sí subió no queda esperando para subirse otra vez como versión nueva.
 *
 * VISTO EN ROJO (2026-12-14), con la espera en el estado del explorador: al volver de
 * Recientes no llegaba «lo que espera, al volver». Con el `catch` anterior, el aviso
 * rojo era «No se pudo subir el archivo.» sin decir qué faltaba. Y sin sacar de la
 * espera lo del lote ante otro fallo, la franja de la fusión seguía en pantalla.
 */
test('lo que espera a la fusión sigue al cambiar de sección, y otro fallo no se dice como ella', async () => {
  const { host, pre, seccion } = await montar({ ficheros: { '/a.txt': '1' } });
  await hasta(() => filas(host).length === 1, 'la fila');
  const repo = pre.session.repository;
  const subir = repo.upload.bind(repo);
  let modo: 'fusion' | 'otro' = 'fusion';
  (repo as { upload: unknown }).upload = (...a: Parameters<typeof subir>) => {
    if (modo === 'fusion') return Promise.reject(new PqVaultError('merging'));
    // Acabada la fusión, el primero sube y el segundo falla por otra cosa.
    return a[1] === 'uno.txt' ? subir(...a) : Promise.reject(new Error('roto'));
  };
  const entrada = host.querySelector<HTMLInputElement>('input[type="file"]')!;
  const nuevos = ['uno.txt', 'dos.txt', 'tres.txt'].map((n) => new File([n], n));
  Object.defineProperty(entrada, 'files', { configurable: true, value: nuevos });
  entrada.dispatchEvent(new Event('change', { bubbles: true }));
  await hasta(() => host.querySelector('[data-drive-en-espera]'), 'lo que espera a la fusión');
  const nombres = () => host.querySelector('[data-drive-en-espera-nombres]')?.textContent;
  expect(nombres()).toBe('uno.txt, dos.txt, tres.txt');

  // A Recientes (ahí no se sube, y no sale) y de vuelta a «Mi unidad».
  seccion('recent');
  await hasta(() => filas(host).length === 1, 'Recientes');
  expect(host.querySelector('[data-drive-en-espera]')).toBeNull();
  seccion('my');
  await hasta(() => host.querySelector('[data-drive-en-espera]'), 'lo que espera, al volver');
  expect(nombres()).toBe('uno.txt, dos.txt, tres.txt');

  const reintentar = () =>
    boton(host.querySelector<HTMLElement>('[data-drive-en-espera]')!, 'Reintentar')!;
  await hasta(() => !reintentar().hasAttribute('disabled'), 'la carpeta abierta');
  modo = 'otro';
  const fallo = await avisosDe(
    () => reintentar().click(),
    () => filas(host).includes('uno.txt'),
    'el fallo al reintentar',
  );
  expect(fallo).toEqual([
    {
      tono: 'danger',
      texto: expect.stringMatching(/No se pudo subir el archivo\..*dos\.txt, tres\.txt/u),
    },
  ]);
  expect(host.querySelector('[data-drive-en-espera]')).toBeNull();
  expect(document.body.textContent).not.toContain(FUSION);
});

/** Una carpeta soltada desde el sistema, como la da `webkitGetAsEntry`. */
function carpetaSoltada(nombre: string, ficheros: string[]): unknown {
  const fichero = (n: string) => ({
    isFile: true,
    isDirectory: false,
    name: n,
    file: (ok: (f: File) => void) => ok(new File([n], n)),
  });
  return {
    isFile: false,
    isDirectory: true,
    name: nombre,
    createReader: () => {
      let leida = false;
      return {
        readEntries: (ok: (e: unknown[]) => void) => {
          ok(leida ? [] : ficheros.map(fichero));
          leida = true;
        },
      };
    },
  };
}

/**
 * Soltar una carpeta crea antes su carpeta en la bóveda, y la fusión puede chocar ahí,
 * antes de subir ningún fichero. Todo lo de esa carpeta espera, sin rojo, y al acabar
 * «Reintentar» la crea y sube lo suyo dentro, no suelto en la raíz.
 *
 * VISTO EN ROJO (2026-12-14), contando la espera desde el fichero siguiente al que
 * chocó (`lote.slice(actual + 1)`): la franja decía «b.jpg» y no «a.jpg, b.jpg».
 */
test('si la fusión choca al crear la carpeta soltada, espera todo lo de ella', async () => {
  const { host, pre } = await montar({ ficheros: { '/a.txt': '1' } });
  await hasta(() => filas(host).length === 1, 'la fila');
  const valla = vallaDeFusion(pre, ['createFolder']);
  const ev = new Event('drop', { bubbles: true, cancelable: true });
  Object.defineProperty(ev, 'dataTransfer', {
    value: {
      types: ['Files'],
      items: [{ webkitGetAsEntry: () => carpetaSoltada('Viaje', ['a.jpg', 'b.jpg']) }],
      files: [],
    },
  });
  host.querySelector('[data-drive-fila]')!.dispatchEvent(ev);
  await hasta(() => host.querySelector('[data-drive-en-espera]'), 'lo que espera a la fusión');
  expect(host.querySelector('[data-drive-en-espera-nombres]')?.textContent).toBe(
    'Viaje/a.jpg, Viaje/b.jpg',
  );
  expect(document.querySelector('[data-toast="danger"]')).toBeNull();
  // Cada recarga de la lista la vacía hasta que llega la página, y la franja puede salir
  // a media recarga: en el runner del CI, más lento, se leía `[]`. Se espera a la lista.
  await hasta(() => filas(host).length > 0, 'la lista recargada');
  expect(filas(host)).toEqual(['a.txt']);

  valla.abrir();
  const reintentar = () =>
    boton(host.querySelector<HTMLElement>('[data-drive-en-espera]')!, 'Reintentar')!;
  await hasta(() => !reintentar().hasAttribute('disabled'), 'la carpeta abierta');
  reintentar().click();
  await hasta(() => !host.querySelector('[data-drive-en-espera]'), 'sin espera');
  await hasta(() => filas(host).includes('Viaje'), 'la carpeta creada');
  expect(filas(host).sort()).toEqual(['Viaje', 'a.txt']);
  const { items } = await pre.api.list('/Viaje');
  expect(items.map((r) => r.name).sort()).toEqual(['a.jpg', 'b.jpg']);
});

/**
 * Al abrir Drive se reanuda lo que había en el diario de la bóveda, y lo que no termina
 * se devolvía sin que nadie lo mirara: con la fusión en curso la franja no decía qué
 * esperaba, y otro fallo no salía en rojo. Ahora lo que paró la fusión espera con la
 * franja, sin rojo y con su nombre; «Reintentar» lo reanuda, y lo que falle por otra
 * cosa se dice en rojo con el suyo.
 *
 * VISTO EN ROJO (2026-12-14), sobre el explorador anterior: no había franja (el
 * `toContain` del texto de la puerta recibía `undefined`). Y, reanudando a mano con el
 * informe fallido, el rojo decía «No se pudo subir el archivo. Reintentar» sin
 * «informe.pdf».
 */
test('lo que dejó en el diario la reanudación se dice: la fusión, sin rojo; otro fallo, en rojo con su nombre', async () => {
  let reanudaciones = 0;
  const { host } = await montar({
    ficheros: { '/a.txt': '1' },
    pendientes: [{ nombre: 'acta.txt', fusion: true }],
    reanudar: (sesion) => {
      reanudaciones++;
      // Acabada la fusión, el acta sube; el informe falla por otra cosa.
      sesion.pendientes = [{ nombre: 'informe.pdf', fusion: false }];
      sesion.uploadFailed = true;
    },
  });
  await hasta(() => filas(host).length === 1, 'la fila');
  expect(host.querySelector('[data-drive-en-espera]')?.textContent).toContain(FUSION);
  expect(host.querySelector('[data-drive-en-espera-nombres]')?.textContent).toBe('acta.txt');
  expect(document.body.textContent).not.toContain('No se pudo subir el archivo.');

  const reintentar = () =>
    boton(host.querySelector<HTMLElement>('[data-drive-en-espera]')!, 'Reintentar')!;
  await hasta(() => !reintentar().hasAttribute('disabled'), 'la carpeta abierta');
  reintentar().click();
  await hasta(() => host.querySelector('[data-drive-subida-fallida]'), 'el fallo');
  expect(reanudaciones).toBe(1);
  expect(host.querySelector('[data-drive-en-espera]')).toBeNull();
  const fallo = host.querySelector<HTMLElement>('[data-drive-subida-fallida]')!;
  expect(fallo.getAttribute('role')).toBe('alert');
  expect(fallo.textContent).toContain('No se pudo subir el archivo.');
  expect(host.querySelector('[data-drive-subida-fallida-nombres]')?.textContent).toBe(
    'informe.pdf',
  );
});

/**
 * Una fusión puede durar, y la franja de lo que espera no se podía quitar. «Ocultar» la
 * quita sin tocar lo que espera: si algo más se pone a esperar, o se vuelve a «Mi
 * unidad», vuelve; y al acabar la fusión, «Reintentar» sube lo mismo que esperaba.
 *
 * VISTO EN ROJO (2026-12-14), sobre el explorador anterior, sin el botón: «undefined
 * is not an object (evaluating 'boton(franja(), "Ocultar").click')».
 */
test('«Ocultar» quita la franja de la fusión sin borrar lo que espera', async () => {
  const { host, pre, seccion } = await montar({ ficheros: { '/a.txt': '1' } });
  await hasta(() => filas(host).length === 1, 'la fila');
  const valla = vallaDeFusion(pre, ['upload']);
  const entrada = host.querySelector<HTMLInputElement>('input[type="file"]')!;
  const subir = (nombres: string[]) => {
    Object.defineProperty(entrada, 'files', {
      configurable: true,
      value: nombres.map((n) => new File([n], n)),
    });
    entrada.dispatchEvent(new Event('change', { bubbles: true }));
  };
  const franja = () => host.querySelector<HTMLElement>('[data-drive-en-espera]');
  const nombres = () => host.querySelector('[data-drive-en-espera-nombres]')?.textContent;
  subir(['uno.txt', 'dos.txt']);
  await hasta(franja, 'lo que espera a la fusión');
  await hasta(() => !boton(franja()!, 'Reintentar')!.hasAttribute('disabled'), 'la subida acabada');
  boton(franja()!, 'Ocultar')!.click();
  await hasta(() => !franja(), 'sin la franja');

  // Algo más se pone a esperar: vuelve, con todo lo de antes (ocultar no quitó nada).
  subir(['tres.txt']);
  await hasta(franja, 'la franja otra vez');
  await hasta(() => !boton(franja()!, 'Reintentar')!.hasAttribute('disabled'), 'la subida acabada');
  expect(nombres()).toBe('uno.txt, dos.txt, tres.txt');

  // Oculta otra vez, y al volver a «Mi unidad», vuelve.
  boton(franja()!, 'Ocultar')!.click();
  await hasta(() => !franja(), 'sin la franja');
  seccion('recent');
  await hasta(() => filas(host).length === 1, 'Recientes');
  seccion('my');
  await hasta(franja, 'lo que espera, al volver');
  expect(nombres()).toBe('uno.txt, dos.txt, tres.txt');

  valla.abrir();
  await hasta(
    () => !boton(franja()!, 'Reintentar')!.hasAttribute('disabled'),
    'la carpeta abierta',
  );
  boton(franja()!, 'Reintentar')!.click();
  await hasta(() => !franja(), 'sin espera');
  await hasta(() => filas(host).length === 4, 'los que esperaban');
  expect(filas(host).sort()).toEqual(['a.txt', 'dos.txt', 'tres.txt', 'uno.txt']);
});

/** Sube `ficheros` (nombre → contenido) como si se eligieran con el botón de subir. */
function elegir(host: HTMLElement, ficheros: Record<string, string>): void {
  const entrada = host.querySelector<HTMLInputElement>('input[type="file"]')!;
  Object.defineProperty(entrada, 'files', {
    configurable: true,
    value: Object.entries(ficheros).map(([n, c]) => new File([c], n)),
  });
  entrada.dispatchEvent(new Event('change', { bubbles: true }));
}

/**
 * Lo mismo con la fusión cerrando la bóveda, y no vuelve hasta que la subida chocó con
 * ella: la franja ya estaba por lo del diario, y su «Reintentar» no sirve para saberlo.
 */
async function elegirConLaFusion(
  host: HTMLElement,
  pre: PrivateDriveBrowser,
  ficheros: Record<string, string>,
): Promise<void> {
  vallaDeFusion(pre, ['upload']);
  const repo = pre.session.repository as unknown as Record<string, (...a: unknown[]) => unknown>;
  const valla = repo.upload!.bind(repo);
  let intento: unknown = null;
  repo.upload = (...a: unknown[]) => (intento = valla(...a));
  elegir(host, ficheros);
  await hasta(() => intento, 'la subida');
  await (intento as Promise<unknown>).catch(() => undefined);
}

/**
 * El diario solo guarda el nombre del fichero, sin la carpeta. La franja emparejaba por
 * el nombre lo que espera con lo del diario, para nombrar una vez la que chocó, y así
 * escondía otra subida del diario que solo se llamara igual. Ahora empareja también por
 * el tamaño.
 *
 * VISTO EN ROJO (2026-12-14), sobre el explorador anterior y emparejando sin el tamaño:
 * «Expected: "acta.txt, acta.txt" Received: "acta.txt"».
 */
test('la franja no esconde otra subida del diario que solo se llama igual', async () => {
  const { host, pre } = await montar({
    ficheros: { '/a.txt': '1' },
    pendientes: [{ nombre: 'acta.txt', tamano: 7, fusion: true }],
  });
  await hasta(() => filas(host).length === 1, 'la fila');
  const franja = () => host.querySelector<HTMLElement>('[data-drive-en-espera]');
  const nombres = () => host.querySelector('[data-drive-en-espera-nombres]')?.textContent;
  expect(nombres()).toBe('acta.txt');
  await elegirConLaFusion(host, pre, { 'acta.txt': 'x' });
  await hasta(() => !boton(franja()!, 'Reintentar')!.hasAttribute('disabled'), 'la subida acabada');
  expect(nombres()).toBe('acta.txt, acta.txt');
});

/**
 * Y cada una de las que esperan se empareja con una sola del diario: con dos entradas
 * del mismo nombre y tamaño (dos carpetas), la que chocó se nombra una vez y la otra
 * sigue nombrada.
 *
 * VISTO EN ROJO (2026-12-14), sobre el explorador anterior y emparejando sin contar
 * (sin quitar la ya emparejada): «Expected: "acta.txt, acta.txt" Received: "acta.txt"».
 */
test('cada subida que espera se empareja con una sola del diario', async () => {
  const { host, pre } = await montar({
    ficheros: { '/a.txt': '1' },
    pendientes: [
      { nombre: 'acta.txt', tamano: 1, fusion: true },
      { nombre: 'acta.txt', tamano: 1, fusion: true },
    ],
  });
  await hasta(() => filas(host).length === 1, 'la fila');
  const franja = () => host.querySelector<HTMLElement>('[data-drive-en-espera]');
  const nombres = () => host.querySelector('[data-drive-en-espera-nombres]')?.textContent;
  await elegirConLaFusion(host, pre, { 'acta.txt': 'x' });
  await hasta(() => !boton(franja()!, 'Reintentar')!.hasAttribute('disabled'), 'la subida acabada');
  expect(nombres()).toBe('acta.txt, acta.txt');
});

/**
 * El rojo de lo que el diario no pudo terminar no se podía quitar, y una entrada que no
 * termina nunca (otro dispositivo, una que no se deja leer) lo dejaba puesto para
 * siempre. «Ocultar» lo quita sin tocar el diario; vuelve si falla algo más y al volver
 * a «Mi unidad».
 *
 * VISTO EN ROJO (2026-12-14), sobre el explorador anterior, sin el botón: «undefined is
 * not an object (evaluating 'boton(rojo(), "Ocultar").click')». Y recordando lo oculto
 * con una clave fija: «no llegó: el rojo con lo nuevo».
 */
test('«Ocultar» quita el rojo del diario sin tocarlo, y vuelve si falla algo más', async () => {
  let reanudaciones = 0;
  const { host, seccion } = await montar({
    ficheros: { '/a.txt': '1' },
    pendientes: [{ nombre: 'informe.pdf', tamano: 3, fusion: false }],
    fallida: true,
    reanudar: (sesion) => {
      reanudaciones++;
      sesion.pendientes = [
        { nombre: 'informe.pdf', tamano: 3, fusion: false },
        { nombre: 'informe.pdf', tamano: 5, fusion: false },
      ];
    },
  });
  await hasta(() => filas(host).length === 1, 'la fila');
  const rojo = () => host.querySelector<HTMLElement>('[data-drive-subida-fallida]');
  expect(rojo()?.textContent).toContain('informe.pdf');
  boton(rojo()!, 'Ocultar')!.click();
  await hasta(() => !rojo(), 'sin el rojo');

  // Al volver a «Mi unidad», vuelve: el diario sigue igual.
  seccion('recent');
  await hasta(() => filas(host).length === 1, 'Recientes');
  seccion('my');
  await hasta(rojo, 'el rojo, al volver');
  boton(rojo()!, 'Ocultar')!.click();
  await hasta(() => !rojo(), 'sin el rojo');

  // Falla algo más, aunque se llame igual: vuelve.
  await actual!.pre.session.resume();
  await hasta(rojo, 'el rojo con lo nuevo');
  expect(reanudaciones).toBe(1);
  expect(host.querySelector('[data-drive-subida-fallida-nombres]')?.textContent).toBe(
    'informe.pdf, informe.pdf',
  );
});
