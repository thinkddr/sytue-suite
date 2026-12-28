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
const { privateDriveWriteFixture, room } =
  await import('../../../../packages/offline/src/matrix/private-drive-fixture.js');
const navegador = await import('../client/private-browser.js');
const { leerZip } = await import('../lib/zip-lector-fixture.js');
const { PrivateFileBrowser } = await import('./PrivateFileBrowser');
const { TrashView } = await import('./FileBrowser');
const { PqVaultError, fusionEnCurso } = await import('@sytue/offline/vault');
const { catalogs } = await import('@sytue/i18n');
const { HttpError } = await import('@sytue/api-clients');
// Cada prueba abre su repositorio cifrado y sube sus ficheros: más que los 5 s de serie.
setDefaultTimeout(60_000);

const tick = (ms = 60): Promise<void> => new Promise((r) => setTimeout(r, ms));

// Lo que estas pruebas tocan del entorno compartido (los ficheros de prueba corren en el
// mismo proceso): se deja como estaba al terminar.
const PROPIAS = [
  'ondragstart',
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
  for (const prop of ['ondragstart', 'ondragenter', 'ondragleave', 'ondragover', 'ondrop'])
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
  /** El repositorio de verdad, para reanudar su diario de verdad cuando haga falta. */
  repository: PrivateDriveBrowser['session']['repository'];
};
type Montaje = {
  host: HTMLElement;
  pre: PrivateDriveBrowser;
  /** Los ganchos del dispositivo de prueba (`storageWriteFixture`): fallar una publicación. */
  hooks: Awaited<ReturnType<typeof privateDriveWriteFixture>>['hooks'];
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
  reanudar?: (sesion: SesionDePrueba) => void | Promise<void>;
} = {}): Promise<Montaje> {
  const f = await privateDriveWriteFixture(),
    // Una bóveda es una sola sala: eliminar definitivamente se niega si hay más.
    repository = f.open(undefined, [room]);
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
      await reanudar?.(session);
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
    hooks: f.hooks,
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
 * VISTO EN ROJO (2026-12-24): dentro de un `sandbox` Chrome no arranca su visor de PDF y
 * salía una cara triste con CUALQUIER PDF. Sin él, lo que protege es que el tipo lo pone
 * la app: un fichero que dice ser otra cosa no llega nunca como página.
 */
test('un PDF se ve, siempre como PDF, y uno dañado lo dice', async () => {
  const crear = spyOn(URL, 'createObjectURL');
  const { host } = await montar({
    ficheros: { '/a.pdf': '%PDF-1.4 x', '/b.pdf': '<script>alert(1)</script>' },
  });
  await hasta(() => filas(host).length === 2, 'los ficheros');
  const fila = (n: string) => host.querySelector<HTMLElement>(`[aria-label="Abrir ${n}"]`)!;
  fila('a.pdf').click();
  await hasta(() => document.querySelector('iframe'), 'el visor');
  expect(document.querySelector('iframe')!.hasAttribute('sandbox')).toBe(false);
  expect((crear.mock.calls.at(-1)![0] as Blob).type).toBe('application/pdf');
  const creadas = crear.mock.calls.length;
  boton(document, 'Siguiente')!.click();
  await hasta(
    () => document.body.textContent?.includes('No se pudo cargar la vista previa.'),
    'el aviso del dañado',
  );
  expect(document.querySelector('iframe')).toBeNull();
  expect(crear.mock.calls.length).toBe(creadas);
  crear.mockRestore();
});

test('una imagen dañada lo dice', async () => {
  const { host } = await montar({ ficheros: { '/roto.png': 'esto no es una imagen' } });
  await hasta(() => filas(host).length === 1, 'el fichero');
  host.querySelector<HTMLElement>('[aria-label="Abrir roto.png"]')!.click();
  await hasta(() => document.querySelector('[role=dialog] img[alt="roto.png"]'), 'la imagen');
  // happy-dom no tiene `onerror` en las imágenes, y Preact escucha entonces «Error».
  const img = document.querySelector('[role=dialog] img[alt="roto.png"]')!;
  img.dispatchEvent(new Event('onerror' in img ? 'error' : 'Error'));
  await hasta(
    () => document.body.textContent?.includes('No se pudo cargar la vista previa.'),
    'el aviso del dañado',
  );
});

/**
 * Con el dedo, lo que rodea a la casilla también marca (44 px): se abría el fichero.
 * Los 44 los da `pointer-coarse:p-2.5` en el envoltorio, y pulsarlo a él vale igual.
 */
test('tocar junto a la casilla marca el fichero, no lo abre', async () => {
  const { host } = await montar({ carpetas: ['/Fotos'] });
  await hasta(() => filas(host).length === 1, 'la fila');
  const zona = casilla('Fotos')!.closest<HTMLElement>('[role="presentation"]')!;
  expect(zona.className).toContain('pointer-coarse:p-2.5');
  zona.click();
  await hasta(() => casilla('Fotos')?.checked, 'la marca');
  expect(filas(host)).toEqual(['Fotos']);
});

const filaDe = (host: HTMLElement, nombre: string): HTMLElement =>
  [...host.querySelectorAll<HTMLElement>('[data-drive-fila]')].find((el) =>
    new RegExp(`^Abrir (la carpeta )?${nombre}$`).test(el.getAttribute('aria-label') ?? ''),
  )!;
const pulsar = (el: HTMLElement, key: string, shiftKey = false) =>
  el.dispatchEvent(new KeyboardEvent('keydown', { key, shiftKey, bubbles: true }));

/**
 * VISTO EN ROJO (2026-12-24): en «Mi unidad» no se podía arrastrar nada a una carpeta (se
 * seleccionaba el texto), y la app de escritorio sí. Viaja lo marcado entero, y se deshace.
 */
test('arrastrar a una carpeta mueve lo marcado, y se deshace', async () => {
  const { host, pre } = await montar({
    carpetas: ['/Fotos'],
    ficheros: { '/a.txt': '1', '/b.txt': '2', '/c.txt': '3' },
  });
  await hasta(() => filas(host).length === 4, 'las filas');
  casilla('a.txt')!.click();
  await tick();
  casilla('b.txt')!.click();
  await hasta(() => host.textContent?.includes('2 seleccionados'), 'los dos marcados');
  const datos = new Map<string, string>();
  const llevado = {
    setData: (tipo: string, valor: string) => datos.set(tipo, valor),
    getData: (tipo: string) => datos.get(tipo) ?? '',
    get types() {
      return [...datos.keys()];
    },
  };
  const arrastre = (tipo: string) =>
    Object.assign(new Event(tipo, { bubbles: true, cancelable: true }), { dataTransfer: llevado });
  expect(filaDe(host, 'a.txt').getAttribute('draggable')).toBe('true');
  filaDe(host, 'a.txt').dispatchEvent(arrastre('dragstart'));
  filaDe(host, 'Fotos').dispatchEvent(arrastre('dragover'));
  filaDe(host, 'Fotos').dispatchEvent(arrastre('drop'));
  await hasta(() => filas(host).join() === 'Fotos,c.txt', 'los dos fuera de la raíz');
  const dentro = await pre.api.list('/Fotos');
  expect(dentro.items.map((x) => x.name).sort((x, y) => x.localeCompare(y))).toEqual([
    'a.txt',
    'b.txt',
  ]);
  await hasta(() => boton(document, 'Deshacer'), 'el aviso');
  boton(document, 'Deshacer')!.click();
  await hasta(() => filas(host).join() === 'Fotos,a.txt,b.txt,c.txt', 'todo en su sitio');
});

/**
 * VISTO EN ROJO (2026-12-24): al montar la bóveda se perdió «Nuevo → Documento, Hoja de
 * cálculo y Presentación», que la app de escritorio sí tiene, y «Documentos» seguía
 * diciendo que se creaban ahí.
 */
test('«Nuevo» crea un documento de la suite, lo abre y dice dónde queda', async () => {
  const { host } = await montar();
  const deVerdad = globalThis.fetch;
  const abrir = spyOn(window, 'open').mockImplementation(() => null);
  const pedidos: string[] = [];
  globalThis.fetch = (async (u: RequestInfo | URL, init?: RequestInit) => {
    pedidos.push(`${u as string} ${init?.body as string}`);
    return new Response(
      JSON.stringify({ id: 'd1', kind: 'spreadsheet', href: '/calcus/edit?id=d1' }),
    );
  }) as typeof fetch;
  try {
    await hasta(() => !(boton(host, 'Nuevo') as HTMLButtonElement | undefined)?.disabled, 'el «+»');
    boton(host, 'Nuevo')!.click();
    await hasta(() => boton(document, 'Hoja de cálculo'), 'las opciones');
    expect(boton(document, 'Documento')).toBeTruthy();
    expect(boton(document, 'Presentación')).toBeTruthy();
    boton(document, 'Hoja de cálculo')!.click();
    await hasta(() => abrir.mock.calls.length > 0, 'el editor');
    expect(pedidos.at(-1)).toBe('/api/new-doc {"kind":"spreadsheet"}');
    expect(abrir.mock.calls[0]![0]).toBe('/calcus/edit?id=d1');
    await hasta(() => document.body.textContent?.includes('Documentos'), 'dónde quedó');
  } finally {
    globalThis.fetch = deVerdad;
    abrir.mockRestore();
  }
});

/**
 * VISTO EN ROJO (2026-12-24): con las flechas se llega a un fichero, pero Mayús no
 * ampliaba la selección, y F2 y Supr no hacían nada sin marcarlo antes con el ratón.
 */
test('con el teclado: Mayús y flecha marcan, F2 y Supr valen para el que tiene el foco', async () => {
  const { host } = await montar({ ficheros: { '/a.txt': '1', '/b.txt': '2', '/c.txt': '3' } });
  await hasta(() => filas(host).length === 3, 'las filas');
  const marcados = () => ['a.txt', 'b.txt', 'c.txt'].filter((n) => casilla(n)?.checked).join();
  filaDe(host, 'a.txt').focus();
  pulsar(filaDe(host, 'a.txt'), 'ArrowDown', true);
  await hasta(() => marcados() === 'a.txt,b.txt', 'los dos primeros');
  await hasta(() => document.activeElement === filaDe(host, 'b.txt'), 'el foco en el segundo');
  pulsar(filaDe(host, 'b.txt'), 'ArrowDown', true);
  await hasta(() => marcados() === 'a.txt,b.txt,c.txt', 'los tres');
  await hasta(() => document.activeElement === filaDe(host, 'c.txt'), 'el foco en el tercero');
  pulsar(filaDe(host, 'c.txt'), 'ArrowUp', true);
  await hasta(() => marcados() === 'a.txt,b.txt', 'al volver, el tercero suelto');
  boton(host, 'Quitar la selección')!.click();
  await hasta(() => marcados() === '', 'nada marcado');

  filaDe(host, 'b.txt').focus();
  pulsar(filaDe(host, 'b.txt'), 'F2');
  await hasta(
    () => document.querySelector<HTMLInputElement>('[role=dialog] input')?.value === 'b.txt',
    'renombrar el del foco',
  );
  boton(document, 'Cancelar')!.click();
  await hasta(() => !document.querySelector('[role=dialog]'), 'el diálogo cerrado');
  filaDe(host, 'b.txt').focus();
  pulsar(filaDe(host, 'b.txt'), 'Delete');
  await hasta(() => filas(host).join() === 'a.txt,c.txt', 'el del foco en la papelera');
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
/**
 * Lo que el repositorio de prueba contesta mientras dura una fusión: `merging`. Rechaza
 * la operación entera, antes de tocar el diario: en una subida es el camino de cuando
 * choca antes de guardar su intención (al crear su carpeta, o al mirar el destino), y la
 * subida espera en la franja con su fichero. El camino normal, en que la intención ya
 * está en el diario y lo que choca es publicarla, se prueba con `hooks.recordAck`.
 */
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
 * (Desde 2026-12-24 lo que falla por otra cosa también espera, dicho como tal: antes había
 * que volver a elegirlo.)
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
      texto: expect.stringMatching(/1 de 3 subidos.*dos\.txt, tres\.txt/u),
    },
  ]);
  // Siguen esperando, con su «Reintentar», y ya no dicen que sea la fusión.
  await hasta(() => nombres() === 'dos.txt, tres.txt', 'lo que falta');
  expect(host.querySelector('[data-drive-en-espera]')?.textContent).toContain(
    'Esto no se ha podido subir.',
  );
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
 * escondía otra subida del diario que solo se llamara igual. Ya no empareja nada: una
 * subida está en un solo sitio (la que chocó y quedó en el diario sale de la espera), así
 * que lo que espera con su fichero y lo del diario se nombran los dos. Aquí la que espera
 * chocó antes de llegar al diario (`vallaDeFusion`).
 *
 * VISTO EN ROJO (2026-12-14), sobre el explorador anterior y emparejando sin el tamaño:
 * «Expected: "acta.txt, acta.txt" Received: "acta.txt"».
 * VISTO EN ROJO (2026-12-14), sobre la franja de ahora, quitando a mano de lo del diario
 * lo que se llama como algo que espera: el mismo «Received: "acta.txt"».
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
 * Un lote a medias por la fusión, por el camino de verdad: la fusión cierra la publicación
 * (no el diario), así que la subida que chocó ya guardó su intención y su fichero cifrado
 * en el diario; la nombra el diario. Las que no llegaron a empezar esperan con su fichero,
 * delante. El «Reintentar» de la franja sube las que esperan y reanuda el diario: cada una
 * sale una vez, en su versión 1.
 *
 * VISTO EN ROJO (2026-12-14), dejando a mano que la que chocó espere también
 * (`faltan.slice(0)`): «no llegó: lo que espera, y luego lo del diario», con
 * «dos.txt, tres.txt, dos.txt» en la franja.
 */
test('un lote a medias por la fusión: la que chocó la nombra el diario, las demás esperan, y todo sube una vez', async () => {
  const { host, pre, hooks } = await montar({
    ficheros: { '/a.txt': '1' },
    reanudar: async (sesion) => {
      const { failed } = await sesion.repository.resumeUploads();
      sesion.pendientes = failed.map(({ name, size, error }) => ({
        nombre: name ?? '',
        ...(size === undefined ? {} : { tamano: size }),
        fusion: fusionEnCurso(error),
      }));
      sesion.uploadFailed = failed.some(({ error }) => !fusionEnCurso(error));
    },
  });
  await hasta(() => filas(host).length === 1, 'la fila');
  const repo = pre.session.repository;
  const subir = repo.upload.bind(repo);
  let fusion = false;
  let subidas = 0;
  (repo as { upload: unknown }).upload = (...a: Parameters<typeof subir>) => {
    // El primero sube; la fusión empieza con el segundo, que ya guarda su intención.
    if (++subidas === 2) fusion = true;
    return subir(...a);
  };
  // La fusión cierra la bóveda: cada publicación de registros contesta su 503.
  hooks.recordAck = () =>
    fusion ? Promise.reject(new PqVaultError('merging')) : Promise.resolve();
  const franja = () => host.querySelector<HTMLElement>('[data-drive-en-espera]');
  const nombres = () => host.querySelector('[data-drive-en-espera-nombres]')?.textContent;
  elegir(host, { 'uno.txt': 'uno', 'dos.txt': 'dos!', 'tres.txt': 'tres!!' });
  await hasta(
    () => franja() && !boton(franja()!, 'Reintentar')!.hasAttribute('disabled'),
    'lo que espera a la fusión',
  );
  // La reanudación que se lanza al chocar ya ha dicho lo del diario.
  await hasta(() => nombres() === 'tres.txt, dos.txt', 'lo que espera, y luego lo del diario');
  await hasta(() => filas(host).length === 2, 'uno.txt, que sí subió');
  expect(filas(host).sort()).toEqual(['a.txt', 'uno.txt']);
  expect(document.querySelector('[data-toast="danger"]')).toBeNull();

  // Acaba la fusión: «Reintentar» sube lo que espera y reanuda el diario.
  fusion = false;
  boton(franja()!, 'Reintentar')!.click();
  await hasta(() => !franja(), 'sin espera');
  await hasta(() => filas(host).length === 4, 'todo subido');
  expect(filas(host).sort()).toEqual(['a.txt', 'dos.txt', 'tres.txt', 'uno.txt']);
  for (const nombre of ['dos.txt', 'tres.txt'])
    expect((await repo.file((await pre.resolve(`/${nombre}`)).id!)).version).toBe(1);
});

/**
 * La subida que choca con la fusión queda en el diario de la bóveda, con su fichero ya
 * cifrado, y además esperaba en la franja. «Reintentar» del rojo reanuda el diario y la
 * publicaba; luego el «Reintentar» de la franja la volvía a subir con su fichero, como una
 * versión de más (y lo mismo si el diario lo reanudaba otra pestaña o Photos). Ahora la
 * que quedó en el diario sale de la espera y se nombra desde él: cada subida, en un solo
 * sitio. Aquí la reanudación es la de verdad, sobre el diario del dispositivo de prueba, y
 * siempre deja además un fallo ajeno (`informe.pdf`) para que el rojo esté.
 *
 * VISTO EN ROJO (2026-12-14), sobre el explorador anterior: tras el «Reintentar» del rojo
 * la franja seguía con «acta.txt», y su «Reintentar» la subía otra vez: «Expected: 1,
 * Received: 2» en la versión del fichero.
 */
test('«Reintentar» del rojo no deja que la franja vuelva a subir lo que el diario ya publicó', async () => {
  const fallo = { nombre: 'informe.pdf', tamano: 3, fusion: false };
  const { host, pre, hooks } = await montar({
    ficheros: { '/a.txt': '1' },
    pendientes: [fallo],
    fallida: true,
    reanudar: async (sesion) => {
      const { failed } = await sesion.repository.resumeUploads();
      sesion.pendientes = [
        ...failed.map(({ name, size, error }) => ({
          nombre: name ?? '',
          ...(size === undefined ? {} : { tamano: size }),
          fusion: fusionEnCurso(error),
        })),
        fallo,
      ];
      sesion.uploadFailed = true;
    },
  });
  await hasta(() => filas(host).length === 1, 'la fila');
  const franja = () => host.querySelector<HTMLElement>('[data-drive-en-espera]');
  const rojo = () => host.querySelector<HTMLElement>('[data-drive-subida-fallida]');
  const libre = (zona: HTMLElement | null) =>
    !!zona && !boton(zona, 'Reintentar')!.hasAttribute('disabled');
  // La fusión cierra la bóveda: cada publicación de registros contesta su 503.
  let fusion = true;
  hooks.recordAck = () =>
    fusion ? Promise.reject(new PqVaultError('merging')) : Promise.resolve();
  elegir(host, { 'acta.txt': 'acta de la junta' });
  await hasta(() => libre(franja()), 'la subida que chocó, esperando');
  expect(host.querySelector('[data-drive-en-espera-nombres]')?.textContent).toBe('acta.txt');

  // Acaba la fusión, y se pulsa el «Reintentar» del rojo: reanuda el diario y publica el acta.
  fusion = false;
  await hasta(() => libre(rojo()), 'el rojo');
  boton(rojo()!, 'Reintentar')!.click();
  await hasta(() => filas(host).includes('acta.txt'), 'el acta publicada');
  await hasta(() => libre(rojo()), 'la reanudación acabada');
  // Lo que la franja siga ofreciendo se reintenta también, como haría la persona, hasta
  // que no quede nada que esperar.
  if (franja()) {
    boton(franja()!, 'Reintentar')!.click();
    await hasta(() => !franja(), 'el reintento de la franja');
  }
  const acta = await pre.resolve('/acta.txt');
  expect((await pre.session.repository.file(acta.id!)).version).toBe(1);
  expect(franja()).toBeNull();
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

// --- Veinte funciones de Drive (2026-12-22) ------------------------------------------------

const dialogo = (): HTMLElement =>
  [...document.querySelectorAll<HTMLElement>('[role="dialog"]')].at(-1)!;
const abierto = async (titulo: string | RegExp): Promise<HTMLElement> => {
  await hasta(
    () =>
      document.querySelector('[role="dialog"]') &&
      (typeof titulo === 'string'
        ? dialogo().textContent?.includes(titulo)
        : titulo.test(dialogo().textContent ?? '')),
    `el diálogo ${titulo}`,
  );
  return dialogo();
};
const sinDialogo = async (): Promise<void> => {
  await hasta(() => !document.querySelector('[role="dialog"]'), 'que se cierre');
  await tick(); // y que suelte su sitio en el «atrás» del teléfono
};
const avisado = (texto: string) =>
  hasta(
    () =>
      [...document.querySelectorAll('[data-toast]')].some((x) => x.textContent?.includes(texto)),
    `el aviso «${texto}»`,
  );
/** El menú «⋯» de una fila, y una de sus acciones. Si se cierra antes (la lista llegó otra
 *  vez con el menú abierto), se vuelve a abrir. */
async function accion(host: HTMLElement, nombre: string, rotulo: string): Promise<void> {
  await hasta(() => {
    const b = boton(document, rotulo);
    if (b) b.click();
    else if (!document.querySelector('[role="menu"]'))
      boton(host, `Acciones para ${nombre}`)?.click();
    return !!b;
  }, `«${rotulo}» en el menú`);
}
function subirPorElBoton(host: HTMLElement, ...ficheros: File[]): void {
  const entrada = host.querySelector<HTMLInputElement>(
    'input[type="file"]:not([data-drive-subir-carpeta])',
  )!;
  Object.defineProperty(entrada, 'files', { configurable: true, value: ficheros });
  entrada.dispatchEvent(new Event('change', { bubbles: true }));
}
const escribir = (campo: HTMLInputElement | HTMLTextAreaElement, valor: string): void => {
  campo.value = valor;
  campo.dispatchEvent(new Event('input', { bubbles: true }));
};
const contenidoDe = async (pre: PrivateDriveBrowser, ruta: string) =>
  (await pre.blob(await pre.resolve(ruta))).text();
const nombresEn = async (pre: PrivateDriveBrowser, ruta: string) =>
  (await pre.hijos(ruta)).map((x) => x.name).filter((n) => n !== DE_SERIE);

test('subir con un nombre que ya está pregunta, y cada respuesta hace lo que dice', async () => {
  const { host, pre } = await montar({ ficheros: { '/a.txt': 'viejo a', '/b.txt': 'viejo b' } });
  await hasta(() => filas(host).length === 2, 'las filas');
  // «No subirlo»: cerrar el diálogo es lo mismo.
  subirPorElBoton(host, new File(['x'], 'a.txt'));
  boton(await abierto('Ya existe «a.txt»'), 'No subirlo')!.click();
  await sinDialogo();
  expect(await contenidoDe(pre, '/a.txt')).toBe('viejo a');
  // «Guardar los dos», y lo mismo con el otro que choca; el que no choca sube sin preguntar.
  subirPorElBoton(
    host,
    new File(['nuevo a'], 'a.txt'),
    new File(['c'], 'c.txt'),
    new File(['nuevo b'], 'b.txt'),
  );
  const d = await abierto('Hacer lo mismo con el otro');
  d.querySelector<HTMLInputElement>('input[type="checkbox"]')!.click();
  await tick();
  boton(dialogo(), 'Guardar los dos')!.click();
  await hasta(() => filas(host).length === 5, 'los tres nuevos');
  expect(await contenidoDe(pre, '/a.txt')).toBe('viejo a');
  expect(await contenidoDe(pre, '/a (2).txt')).toBe('nuevo a');
  expect(await contenidoDe(pre, '/b (2).txt')).toBe('nuevo b');
  // «Versión nueva»: el anterior queda en el historial.
  subirPorElBoton(host, new File(['otro a'], 'a.txt'));
  boton(await abierto('Ya existe «a.txt»'), 'Subir como versión nueva')!.click();
  await avisado('Se subió 1 archivo.');
  expect(await contenidoDe(pre, '/a.txt')).toBe('otro a');
  const a = await pre.resolve('/a.txt');
  expect((await pre.versions(a.id!)).versions).toHaveLength(2);
});

test('cancelar una subida para ahí, dice hasta dónde llegó y no es un fallo', async () => {
  const { host, pre } = await montar({ ficheros: { '/x.txt': 'x' } });
  await hasta(() => filas(host).length === 1, 'la fila');
  const deVerdad = pre.subir.bind(pre);
  let soltar = () => {};
  const espia = spyOn(navegador.PrivateDriveBrowser.prototype, 'subir').mockImplementation(
    async (ruta, file, signal) => {
      if (file.name === 'dos.txt') await new Promise<void>((r) => (soltar = r));
      return deVerdad(ruta, file, signal);
    },
  );
  try {
    subirPorElBoton(host, new File(['1'], 'uno.txt'), new File(['2'], 'dos.txt'));
    await hasta(() => host.textContent?.includes('Subiendo 2/2: dos.txt'), 'el segundo');
    boton(host, 'Cancelar')!.click();
    soltar();
    await avisado('Subida cancelada. Se subió 1 archivo.');
  } finally {
    espia.mockRestore();
  }
  expect(document.querySelector('[data-toast="danger"]')).toBeNull();
  expect((await nombresEn(pre, '/')).sort()).toEqual(['uno.txt', 'x.txt']);
});

test('mover y renombrar se deshacen desde su aviso', async () => {
  const { host, pre } = await montar({ carpetas: ['/B'], ficheros: { '/a.txt': '1' } });
  await hasta(() => filas(host).length === 2, 'las filas');
  await accion(host, 'a.txt', 'Renombrar');
  const campo = (await abierto('Renombrar archivo')).querySelector('input')!;
  escribir(campo, 'z.txt');
  await tick();
  boton(dialogo(), 'Renombrar')!.click();
  await avisado('Renombrado a «z.txt».');
  boton(document, 'Deshacer')!.click();
  await avisado('Se deshizo el cambio.');
  await hasta(() => filas(host).includes('a.txt'), 'el nombre de antes');
  await accion(host, 'a.txt', 'Mover a…');
  await hasta(() => boton(dialogo(), 'B'), 'el destino');
  boton(dialogo(), 'B')!.click();
  await hasta(() => !(boton(dialogo(), 'Mover aquí') as HTMLButtonElement).disabled, 'dentro de B');
  boton(dialogo(), 'Mover aquí')!.click();
  await avisado('Se movió «a.txt».');
  expect(await nombresEn(pre, '/B')).toEqual(['a.txt']);
  // El aviso puede salir antes que la lista nueva: con la vieja, «a.txt» ya está en la raíz.
  await hasta(() => filas(host).join() === 'B', 'la raíz sin él');
  [...document.querySelectorAll<HTMLElement>('[data-toast]')]
    .filter((x) => x.textContent?.includes('Se movió «a.txt».'))
    .map((x) => boton(x, 'Deshacer'))
    .at(-1)!
    .click();
  await hasta(() => filas(host).includes('a.txt'), 'de vuelta en la raíz');
  expect(await nombresEn(pre, '/B')).toEqual([]);
});

test('«Mover a» crea la carpeta que falta y entra en ella', async () => {
  const { host, pre } = await montar({ ficheros: { '/a.txt': '1' } });
  await hasta(() => filas(host).length === 1, 'la fila');
  await accion(host, 'a.txt', 'Mover a…');
  await hasta(
    () => !(boton(dialogo(), 'Nueva carpeta') as HTMLButtonElement)?.disabled,
    'el botón',
  );
  boton(dialogo(), 'Nueva carpeta')!.click();
  await hasta(() => dialogo().querySelector('input'), 'el campo');
  escribir(dialogo().querySelector('input')!, 'Facturas');
  await tick();
  boton(dialogo(), 'Crear')!.click();
  await hasta(() => dialogo().textContent?.includes('Destino: /Facturas'), 'dentro de la nueva');
  await hasta(() => !(boton(dialogo(), 'Mover aquí') as HTMLButtonElement).disabled, 'se puede');
  boton(dialogo(), 'Mover aquí')!.click();
  await avisado('Se movió «a.txt».');
  expect(await nombresEn(pre, '/Facturas')).toEqual(['a.txt']);
});

test('Detalles, Hacer una copia y Fijar en el menú, desde el menú de cada elemento', async () => {
  const { useFijadas } = await import('../lib/fijadas.js');
  const Menu = () => (
    <p data-fijadas>
      {useFijadas()
        .map((f) => f.nombre)
        .join()}
    </p>
  );
  const menu = document.body.appendChild(document.createElement('div'));
  render(<Menu />, menu);
  const { host, pre } = await montar({ carpetas: ['/Obra'], ficheros: { '/Obra/a.txt': 'hola' } });
  await hasta(() => filas(host).length === 1, 'la fila');
  await accion(host, 'Obra', 'Detalles');
  await hasta(() => dialogo()?.querySelector('dl'), 'los detalles');
  expect(dialogo().textContent).toContain('1 archivo · 0 carpetas');
  // Lo que la bóveda no sabe no sale: ni propietario ni enlaces.
  expect(dialogo().textContent).not.toContain('Propietario');
  boton(dialogo(), 'Cerrar')!.click();
  await sinDialogo();
  await accion(host, 'Obra', 'Hacer una copia');
  await avisado('Se creó una copia de «Obra».');
  expect(await contenidoDe(pre, '/Copia de Obra/a.txt')).toBe('hola');
  await hasta(() => filas(host).length === 2, 'la copia');
  await accion(host, 'Obra', 'Fijar en el menú');
  await hasta(() => menu.textContent === 'Obra', 'la fijada, con su nombre');
  // En el navegador queda su id, nunca el nombre, que va cifrado.
  const guardado = Object.entries(localStorage).find(([k]) => k.endsWith('.fijadas'))!;
  expect(guardado[1]).toBe(JSON.stringify([(await pre.resolve('/Obra')).id]));
  expect(JSON.stringify(localStorage)).not.toContain('Obra');
  await actual!.cerrar();
  actual = null;
  await hasta(() => menu.textContent === '', 'sin nombres al cerrar la bóveda');
  render(null, menu);
});

test('la búsqueda se afina por tamaño y a la carpeta abierta', async () => {
  const { host } = await montar({
    carpetas: ['/A'],
    ficheros: { '/acta.txt': '1', '/A/acta.txt': '2' },
    url: '/drive',
  });
  await hasta(() => filas(host).length === 2, 'las filas');
  host.querySelector<HTMLElement>('[data-drive-fila][aria-label*="A"]')!.click();
  boton(host, 'Abrir la carpeta A')?.click();
  await hasta(() => filas(host).join() === 'acta.txt', 'dentro de A');
  expect(host.querySelector('[data-drive-filtros]')).toBeNull();
  escribir(host.querySelector<HTMLInputElement>('#drive-private-search')!, 'acta');
  await hasta(() => filas(host).length === 2, 'las dos actas');
  boton(host, 'Solo en esta carpeta')!.click();
  await hasta(() => filas(host).length === 1, 'solo la de A');
  const tamano = host.querySelector<HTMLSelectElement>('select[aria-label="Tamaño"]')!;
  tamano.value = 'grande';
  tamano.dispatchEvent(new Event('change', { bubbles: true }));
  await hasta(() => host.textContent?.includes('Nada coincide con estos filtros'), 'el vacío');
  boton(host, 'Quitar los filtros')!.click();
  await hasta(() => filas(host).length === 2, 'otra vez las dos');
});

// VISTO EN ROJO (2026-12-28): «PDF» en una carpeta con los suyos en la segunda página decía
// «Nada de este tipo en esta carpeta». Y si la página falla, no se pide en bucle.
test('el filtro por tipo mira las páginas que faltan', async () => {
  const { host } = await montar({
    carpetas: ['/A'],
    ficheros: { '/A/nota.txt': 'hola', '/A/plano.pdf': '%PDF-1.4' },
    url: '/drive',
  });
  await hasta(() => filas(host).length === 1, 'la raíz');
  const tipo = navegador.PrivateDriveBrowser.prototype; // la vista abre el suyo
  const listar = tipo.list;
  let sinRed = true;
  let pedidas = 0;
  tipo.list = async function (this: PrivateDriveBrowser, ruta, cursor, signal) {
    if (ruta !== '/A') return listar.call(this, ruta, cursor, signal);
    const { items } = await listar.call(this, ruta, undefined, signal);
    const pdf = items.filter((x) => x.name.endsWith('.pdf'));
    if (!cursor) return { items: items.filter((x) => !pdf.includes(x)), nextCursor: '2' };
    pedidas += 1;
    if (sinRed) throw new Error('sin red');
    return { items: pdf };
  };
  try {
    host.querySelector<HTMLElement>('[data-drive-fila][aria-label*="A"]')!.click();
    boton(host, 'Abrir la carpeta A')?.click();
    await hasta(() => filas(host).join() === 'nota.txt', 'la primera página');
    expect(pedidas).toBe(0);
    boton(host, 'PDF')!.click();
    await hasta(() => boton(host, 'Cargar más'), 'el fallo, con su reintento');
    expect(host.textContent).not.toContain('Nada de este tipo');
    await new Promise((r) => setTimeout(r, 60));
    expect(pedidas).toBe(1);
    sinRed = false;
    boton(host, 'Cargar más')!.click();
    await hasta(() => filas(host).join() === 'plano.pdf', 'el PDF de la segunda página');
  } finally {
    tipo.list = listar;
  }
});

test('«Qué ocupa más» y los duplicados: uno siempre se queda y se pregunta antes', async () => {
  const { host, pre } = await montar({
    carpetas: ['/A'],
    ficheros: { '/foto.png': 'xxxxxxxx', '/A/foto otra vez.png': 'xxxxxxxx', '/nota.txt': 'hola' },
  });
  await hasta(() => filas(host).length === 3, 'las filas');
  boton(host, 'Más acciones')!.click();
  await hasta(() => boton(document, 'Qué ocupa más'), 'el menú');
  boton(document, 'Qué ocupa más')!.click();
  await abierto('Los archivos más grandes');
  expect(dialogo().textContent).toContain('Imágenes · 2 archivos');
  boton(dialogo(), 'Buscar duplicados')!.click();
  await hasta(() => dialogo().querySelector('[data-drive-duplicados]'), 'el grupo');
  const casillas = [...dialogo().querySelectorAll<HTMLInputElement>('input[type="checkbox"]')];
  // Está marcado el que sobra, y el que queda no se puede marcar.
  expect(casillas.map((c) => [c.checked, c.disabled])).toEqual([
    [false, true],
    [true, false],
  ]);
  boton(dialogo(), 'Enviar 1 a la papelera')!.click();
  await abierto('Se enviará 1 elemento a la papelera');
  expect(await nombresEn(pre, '/A')).toHaveLength(1);
  boton(dialogo(), 'Enviar a la papelera')!.click();
  await avisado('Se envió 1 elemento a la papelera.');
  const quedan = [...(await nombresEn(pre, '/A')), ...(await nombresEn(pre, '/'))];
  expect(quedan.filter((n) => n.startsWith('foto'))).toHaveLength(1);
});

test('con varios marcados: carpeta nueva, renombrar con vista previa y favoritos', async () => {
  const { host, pre } = await montar({
    ficheros: { '/a.txt': '1', '/b.txt': '2', '/c.txt': '3', '/foto 02.txt': '4' },
  });
  await hasta(() => filas(host).length === 4, 'las filas');
  const marcar = async (...nombres: string[]) => {
    for (const n of nombres) casilla(n)!.click();
    await hasta(() => host.textContent?.includes(`${nombres.length} seleccionado`), 'marcados');
  };
  const enElMenu = async (rotulo: string) => {
    boton(host.querySelector('[role="region"], [role="toolbar"]') ?? host, 'Más acciones');
    [...host.querySelectorAll<HTMLElement>('button')]
      .filter((b) => (b.getAttribute('aria-label') ?? b.textContent)?.trim() === 'Más acciones')
      .at(-1)!
      .click();
    await hasta(() => boton(document, rotulo), rotulo);
    boton(document, rotulo)!.click();
  };
  const deAntes = host.querySelector('[data-drive-fila]')!;
  await marcar('a.txt', 'b.txt');
  await enElMenu('Añadir a favoritos');
  await avisado('Se añadieron 2 elementos a favoritos.');
  expect((await pre.favorites()).map((x) => x.name).sort()).toEqual(['a.txt', 'b.txt']);

  // Otras filas, no las de antes: al llegar la lista nueva se quita lo marcado en la vieja.
  await hasta(() => !deAntes.isConnected && filas(host).length === 4, 'las filas otra vez');
  await marcar('a.txt', 'b.txt');
  await enElMenu('Renombrar');
  await abierto('Renombrar 2 elementos');
  boton(dialogo(), 'Numerar')!.click();
  await hasta(() => dialogo().querySelector('#drive-lote-texto'), 'el campo');
  escribir(dialogo().querySelector<HTMLInputElement>('#drive-lote-texto')!, 'foto');
  // «foto 02.txt» ya está: se ve en la vista previa y no deja aplicarlo.
  await hasta(() => dialogo().querySelector('[data-drive-nuevo-nombre="repetido"]'), 'el choque');
  expect((boton(dialogo(), 'Renombrar') as HTMLButtonElement).disabled).toBe(true);
  escribir(dialogo().querySelector<HTMLInputElement>('#drive-lote-texto')!, 'plano');
  await hasta(() => !(boton(dialogo(), 'Renombrar') as HTMLButtonElement).disabled, 'libre');
  boton(dialogo(), 'Renombrar')!.click();
  await avisado('Se renombraron 2 elementos.');
  await hasta(() => filas(host).includes('plano 02.txt'), 'los nombres nuevos');

  await marcar('plano 01.txt', 'plano 02.txt');
  await enElMenu('Nueva carpeta con la selección');
  escribir((await abierto('Nueva carpeta con la selección')).querySelector('input')!, 'Planos');
  await tick();
  boton(dialogo(), 'Crear')!.click();
  await avisado('Se movieron 2 elementos a «Planos».');
  expect((await nombresEn(pre, '/Planos')).sort()).toEqual(['plano 01.txt', 'plano 02.txt']);
});

test('pegar una captura la sube con la hora, y un texto abre el editor con él', async () => {
  const { host, pre } = await montar({ ficheros: { '/a.txt': '1' } });
  await hasta(() => filas(host).length === 1, 'la fila');
  const pegar = (files: File[], texto = '') => {
    const e = new Event('paste', { bubbles: true, cancelable: true });
    Object.defineProperty(e, 'clipboardData', { value: { files, getData: () => texto } });
    document.body.dispatchEvent(e);
  };
  pegar([new File(['png'], 'image.png', { type: 'image/png' })]);
  await hasta(() => filas(host).length === 2, 'la captura');
  expect((await nombresEn(pre, '/')).some((n) => /^Captura \d{4}-.*\.png$/.test(n))).toBe(true);
  pegar([], 'lista de la compra');
  const d = await abierto('Nuevo archivo de texto');
  expect(d.querySelector('textarea')!.value).toBe('lista de la compra');
  // Con un diálogo delante, pegar es del campo en que se escribe.
  pegar([new File(['png'], 'image.png', { type: 'image/png' })]);
  await tick();
  expect(filas(host)).toHaveLength(2);
  escribir(d.querySelector('input')!, 'a.txt');
  await tick();
  boton(dialogo(), 'Guardar')!.click();
  await hasta(() => dialogo().textContent?.includes('Ya hay otro con ese nombre'), 'el aviso');
  escribir(dialogo().querySelector('input')!, 'compra');
  await tick();
  boton(dialogo(), 'Guardar')!.click();
  await avisado('Se guardó «compra.txt».');
  expect(await contenidoDe(pre, '/compra.txt')).toBe('lista de la compra');
  expect(await contenidoDe(pre, '/a.txt')).toBe('1');
});

test('editar un texto que cambió mientras tanto no lo pisa y deja guardar una copia', async () => {
  const { host, pre } = await montar({ ficheros: { '/nota.txt': 'uno' } });
  await hasta(() => filas(host).length === 1, 'la fila');
  host.querySelector<HTMLElement>('[data-drive-fila][aria-label="Abrir nota.txt"]')!.click();
  await hasta(() => dialogo()?.querySelector('pre'), 'la vista previa');
  boton(dialogo(), 'Editar')!.click();
  await hasta(() => dialogo()?.querySelector('textarea'), 'el editor');
  await pre.subir('/nota.txt', new File(['lo de otra persona'], 'nota.txt'));
  escribir(dialogo().querySelector('textarea')!, 'lo mío');
  await tick();
  boton(dialogo(), 'Guardar')!.click();
  await hasta(() => dialogo().textContent?.includes('Este archivo cambió'), 'el choque');
  expect(dialogo().querySelector('textarea')!.value).toBe('lo mío');
  expect(await contenidoDe(pre, '/nota.txt')).toBe('lo de otra persona');
  boton(dialogo(), 'Guardar como copia')!.click();
  await avisado('Se guardó «nota (2).txt».');
  expect(await contenidoDe(pre, '/nota (2).txt')).toBe('lo mío');
});

test('Markdown y CSV se ven con formato y nada del fichero llega como HTML', async () => {
  const malo =
    '# Hola\n\n**fuerte** ![x](https://fuera.example/p.png)\n\n<img src=x onerror=alert(1)>';
  const { host } = await montar({
    ficheros: { '/a.md': malo, '/b.csv': 'nombre;total\n<b>Ana</b>;3\n' },
  });
  await hasta(() => filas(host).length === 2, 'las filas');
  host.querySelector<HTMLElement>('[aria-label="Abrir a.md"]')!.click();
  await hasta(() => dialogo()?.querySelector('[data-drive-markdown]'), 'el Markdown');
  const md = dialogo().querySelector('[data-drive-markdown]')!;
  expect(md.querySelector('h2')!.textContent).toBe('Hola');
  expect(md.querySelector('strong')!.textContent).toBe('fuerte');
  expect(md.querySelector('img, script, a')).toBeNull();
  expect(md.textContent).toContain('<img src=x onerror=alert(1)>');
  boton(dialogo(), 'Texto')!.click();
  await hasta(() => dialogo().querySelector('pre')?.textContent === malo, 'el original');
  // Ni un pintado con el texto del fichero anterior dentro del visor del nuevo.
  const pintadas: (string | null | undefined)[] = [];
  const mirar = new MutationObserver(() => {
    const tabla = dialogo()?.querySelector('[data-drive-tabla]');
    if (tabla) pintadas.push(tabla.querySelector('th')?.textContent);
  });
  mirar.observe(document.body, { childList: true, subtree: true, characterData: true });
  boton(dialogo(), 'Siguiente')!.click();
  await hasta(() => dialogo().querySelector('[data-drive-tabla]'), 'la tabla');
  mirar.disconnect();
  expect(pintadas).not.toContain('# Hola');
  expect([...dialogo().querySelectorAll('th')].map((x) => x.textContent)).toEqual([
    'nombre',
    'total',
  ]);
  expect(dialogo().querySelector('td')!.textContent).toBe('<b>Ana</b>');
  expect(dialogo().querySelector('td b')).toBeNull();
});

test('un ZIP se ve por dentro y se extrae a una carpeta nueva junto a él', async () => {
  const { zipAlmacenado } = await import('@sytue/ui/browser/zip');
  const zip = await zipAlmacenado([
    { ruta: 'obra/' },
    { ruta: 'obra/a.txt', datos: new Blob(['uno']) },
    { ruta: 'b.txt', datos: new Blob(['dos']) },
  ]);
  const { host, pre } = await montar({
    carpetas: ['/planos'],
    antes: async (p) => {
      await p.subir('/planos.zip', new File([zip], 'planos.zip'));
    },
  });
  await hasta(() => filas(host).length === 2, 'las filas');
  host.querySelector<HTMLElement>('[aria-label="Abrir planos.zip"]')!.click();
  await hasta(() => dialogo()?.querySelector('[data-drive-zip]'), 'lo de dentro');
  expect(dialogo().textContent).toContain('2 archivos dentro');
  boton(dialogo(), 'Extraer todo')!.click();
  await avisado('Se subieron 2 archivos.');
  // «planos» ya era otra carpeta: lo extraído no se mezcla con lo suyo.
  expect(await contenidoDe(pre, '/planos (2)/obra/a.txt')).toBe('uno');
  expect(await contenidoDe(pre, '/planos (2)/b.txt')).toBe('dos');
  expect(await nombresEn(pre, '/planos')).toEqual([]);
});

test('vídeo y audio con su reproductor, imagen con zoom y pase, y el blob se suelta', async () => {
  const revocadas = spyOn(URL, 'revokeObjectURL');
  const { host } = await montar({
    antes: async (p) => {
      for (const [n, type] of [
        ['a.mp4', 'video/mp4'],
        ['b.mp3', 'audio/mpeg'],
        ['c.png', 'image/png'],
        ['d.png', 'image/png'],
      ] as const)
        await p.subir('/' + n, new File(['x'], n, { type }));
    },
  });
  try {
    await hasta(() => filas(host).length === 4, 'las filas');
    host.querySelector<HTMLElement>('[aria-label="Abrir a.mp4"]')!.click();
    await hasta(() => dialogo()?.querySelector('video[controls]'), 'el vídeo');
    const url = dialogo().querySelector('video')!.getAttribute('src')!;
    boton(dialogo(), 'Siguiente')!.click();
    await hasta(() => dialogo().querySelector('audio[controls]'), 'el audio');
    expect(revocadas.mock.calls.flat()).toContain(url);
    boton(dialogo(), 'Siguiente')!.click();
    await hasta(() => dialogo().querySelector('img'), 'la imagen');
    boton(dialogo(), 'Acercar')!.click();
    await hasta(() => dialogo().textContent?.includes('150 %'), 'ampliada');
    boton(dialogo(), 'Pase de diapositivas')!.click();
    await hasta(() => boton(dialogo(), 'Parar el pase'), 'el pase en marcha');
    await hasta(() => dialogo().querySelector('img')?.alt === 'd.png', 'la siguiente');
  } finally {
    revocadas.mockRestore();
  }
});

test('la papelera se busca y restaura varios', async () => {
  const { host, pre } = await montar({
    section: 'trash',
    ficheros: { '/acta 1.txt': '1', '/acta 2.txt': '2', '/foto.png': '3' },
    antes: async (p) => {
      for (const n of ['/acta 1.txt', '/acta 2.txt', '/foto.png']) await p.api.remove(n);
    },
  });
  await hasta(() => casilla('foto.png'), 'lo borrado');
  escribir(host.querySelector<HTMLInputElement>('input[type="search"]')!, 'ACTA');
  await hasta(() => !casilla('foto.png'), 'solo las actas');
  host.querySelector<HTMLInputElement>('label input[type="checkbox"]')!.click();
  await hasta(() => host.textContent?.includes('2 seleccionados'), 'las dos');
  boton(host.querySelector('[aria-label="Acciones para la selección"]')!, 'Restaurar')!.click();
  await avisado('Se restauraron 2 elementos.');
  expect((await nombresEn(pre, '/')).sort()).toEqual(['acta 1.txt', 'acta 2.txt']);
});

/**
 * Con la bóveda, la papelera no tenía salida: ni «Eliminar definitivamente» ni «Vaciar».
 * Son los del Drive sin cifrar, con su confirmación, y dicen que ahí nada caduca solo.
 */
test('de la papelera cifrada se elimina uno definitivamente, y se vacía entera', async () => {
  const nombres = ['uno.txt', 'dos.txt', 'tres.txt'];
  const { host, pre } = await montar({
    section: 'trash',
    ficheros: Object.fromEntries([...nombres, 'vivo.txt'].map((n) => ['/' + n, n])),
    antes: async (p) => {
      for (const n of nombres) await p.api.remove('/' + n);
    },
  });
  const enPapelera = async () => (await pre.trash()).map((x) => x.name).sort();
  const dialogo = () => document.querySelector<HTMLElement>('[role="dialog"]');
  await hasta(() => casilla('uno.txt'), 'lo borrado');
  expect(host.textContent).toContain('No se borra solo: se queda aquí hasta que lo elimines');
  expect(host.textContent).toContain('para liberar espacio hay que eliminarlo definitivamente');
  expect(host.textContent).not.toContain('cuánto le queda');

  const fila = casilla('uno.txt')!.closest<HTMLElement>('li')!;
  boton(fila, 'Eliminar definitivamente')!.click();
  await hasta(() => dialogo()?.textContent?.includes('«uno.txt»'), 'la confirmación');
  // Sin confirmar no pasa nada.
  boton(dialogo()!, 'Cancelar')!.click();
  await hasta(() => !dialogo(), 'cancelado');
  expect(await enPapelera()).toEqual(['dos.txt', 'tres.txt', 'uno.txt']);
  await hasta(() => boton(fila, 'Eliminar definitivamente'), 'la fila');
  boton(fila, 'Eliminar definitivamente')!.click();
  await hasta(() => dialogo(), 'la confirmación');
  boton(dialogo()!, 'Eliminar definitivamente')!.click();
  await avisado('Se eliminó «uno.txt» definitivamente.');
  await hasta(() => casilla('dos.txt') && !casilla('uno.txt'), 'la lista sin él');

  const repo = pre.session.repository;
  const real = repo.purge.bind(repo);
  const pedidos: unknown[] = [];
  (repo as { purge: unknown }).purge = (...a: Parameters<typeof real>) => {
    pedidos.push(a[0].length);
    return real(...a);
  };
  boton(host, 'Vaciar papelera')!.click();
  await hasta(() => dialogo()?.textContent?.includes('los 2 elementos'), 'cuántos se pierden');
  boton(dialogo()!, 'Vaciar papelera')!.click();
  await avisado('Se vació la papelera.');
  // Una sola operación, no una por elemento.
  expect(pedidos).toEqual([2]);
  await hasta(() => host.textContent?.includes('La papelera está vacía'), 'vacía');
  expect(await enPapelera()).toEqual([]);
  expect(await nombresEn(pre, '/')).toContain('vivo.txt');
});

test('si eliminar se niega por retención legal o por una fusión, se dice cuál y sigue ahí', async () => {
  const { host, pre } = await montar({
    section: 'trash',
    ficheros: { '/uno.txt': '1' },
    antes: async (p) => void (await p.api.remove('/uno.txt')),
  });
  await hasta(() => casilla('uno.txt'), 'lo borrado');
  const repo = pre.session.repository as unknown as { purge: () => Promise<never> };
  const dialogo = () => document.querySelector<HTMLElement>('[role="dialog"]');
  const intentar = async (accion: string, error: Error) => {
    repo.purge = () => Promise.reject(error);
    await hasta(
      () => !dialogo() && boton(host, accion)?.hasAttribute('disabled') === false,
      'el botón',
    );
    boton(host, accion)!.click();
    await hasta(() => dialogo(), 'la confirmación');
    return avisosDe(
      () => boton(dialogo()!, accion)!.click(),
      () => true,
      'el aviso',
    );
  };
  const retencion = new PqVaultError('held', 'This file is under legal hold.');
  expect(await intentar('Eliminar definitivamente', retencion)).toEqual([
    {
      tono: 'danger',
      texto: expect.stringMatching(/No se puede eliminar «uno\.txt».*under legal hold/u),
    },
  ]);
  expect(await intentar('Vaciar papelera', retencion)).toEqual([
    {
      tono: 'danger',
      texto: expect.stringMatching(/No se pudo eliminar 1 elemento.*under legal hold/u),
    },
  ]);
  for (const accion of ['Eliminar definitivamente', 'Vaciar papelera'])
    expect(await intentar(accion, new PqVaultError('merging'))).toEqual([
      { tono: 'info', texto: expect.stringContaining(FUSION) },
    ]);
  expect((await pre.trash()).map((x) => x.name)).toEqual(['uno.txt']);
});

test('si el servidor conserva parte de la copia anterior al eliminar o vaciar, se avisa en ámbar', async () => {
  const { host, pre } = await montar({
    section: 'trash',
    ficheros: { '/uno.txt': '1', '/dos.txt': '2' },
    antes: async (p) => {
      await p.api.remove('/uno.txt');
      await p.api.remove('/dos.txt');
    },
  });
  await hasta(() => casilla('uno.txt') && casilla('dos.txt'), 'los borrados');
  const repo = pre.session.repository;
  const real = repo.purge.bind(repo);
  (repo as { purge: unknown }).purge = async (...a: Parameters<typeof real>) => ({
    ...(await real(...a)),
    sourceRetained: 2,
  });
  const dialogo = () => document.querySelector<HTMLElement>('[role="dialog"]');
  const fila = casilla('uno.txt')!.closest<HTMLElement>('li')!;
  boton(fila, 'Eliminar definitivamente')!.click();
  await hasta(() => dialogo()?.textContent?.includes('«uno.txt»'), 'confirmar uno');
  const avisoUno = await avisosDe(
    () => boton(dialogo()!, 'Eliminar definitivamente')!.click(),
    () => true,
    'el aviso de copia retenida',
  );
  expect(avisoUno).toEqual([
    {
      tono: 'warning',
      texto: expect.stringMatching(
        /Se eliminó «uno\.txt» definitivamente\..*El servidor todavía conserva parte de la copia anterior/u,
      ),
    },
  ]);

  await hasta(() => !dialogo() && casilla('dos.txt') && !casilla('uno.txt'), 'queda dos');
  boton(host, 'Vaciar papelera')!.click();
  await hasta(() => dialogo(), 'confirmar vaciar');
  const avisoVaciar = await avisosDe(
    () => boton(dialogo()!, 'Vaciar papelera')!.click(),
    () => true,
    'el aviso de vaciar con copia retenida',
  );
  expect(avisoVaciar).toEqual([
    {
      tono: 'warning',
      texto: expect.stringMatching(
        /Se vació la papelera\..*El servidor todavía conserva parte de la copia anterior/u,
      ),
    },
  ]);
});

test('dos versiones de un texto se comparan línea a línea', async () => {
  const { host } = await montar({
    ficheros: { '/n.txt': 'a\nb\nc' },
    antes: async (p) => {
      await p.subir('/n.txt', new File(['a\nB\nc'], 'n.txt'));
    },
  });
  await hasta(() => filas(host).length === 1, 'la fila');
  await accion(host, 'n.txt', 'Historial de versiones');
  await hasta(() => boton(dialogo(), 'Comparar la versión 1 con la actual'), 'el botón');
  // Con la bóveda también es verdad: solo se van al eliminar el archivo desde la papelera.
  expect(dialogo().textContent).toContain('solo desaparecen si eliminas el archivo');
  boton(dialogo(), 'Comparar la versión 1 con la actual')!.click();
  await hasta(() => dialogo().querySelector('[data-drive-linea]'), 'la comparación');
  const lineas = [...dialogo().querySelectorAll('[data-drive-linea]')];
  expect(lineas.map((x) => x.getAttribute('data-drive-linea'))).toEqual([
    'igual',
    'quitada',
    'anadida',
    'igual',
  ]);
  boton(dialogo(), 'Volver a las versiones')!.click();
  await hasta(() => boton(dialogo(), 'Comparar la versión 1 con la actual'), 'la lista');
});

test('«Subir carpeta» conserva las subcarpetas', async () => {
  const { host, pre } = await montar({ carpetas: ['/Obra'] });
  await hasta(() => filas(host).length === 1, 'la fila');
  const entrada = host.querySelector<HTMLInputElement>('[data-drive-subir-carpeta]');
  // Donde el navegador no tiene selector de carpetas, no se ofrece.
  if (!entrada) return;
  const f = new File(['x'], 'a.txt');
  Object.defineProperty(f, 'webkitRelativePath', { value: 'Obra/planos/a.txt' });
  Object.defineProperty(entrada, 'files', { configurable: true, value: [f] });
  entrada.dispatchEvent(new Event('change', { bubbles: true }));
  await avisado('Se subió 1 archivo.');
  expect(await contenidoDe(pre, '/Obra/planos/a.txt')).toBe('x');
});

/** Suelta esas entradas sobre el explorador, como el sistema. */
function soltar(host: HTMLElement, entradas: unknown[]) {
  const ev = new Event('drop', { bubbles: true, cancelable: true });
  Object.defineProperty(ev, 'dataTransfer', {
    value: {
      types: ['Files'],
      items: entradas.map((e) => ({ webkitGetAsEntry: () => e })),
      files: [],
    },
  });
  host.querySelector('.min-h-\\[60dvh\\]')!.dispatchEvent(ev);
}
const suelto = (file: File) => ({
  isFile: true,
  isDirectory: false,
  name: file.name,
  file: (ok: (f: File) => void) => ok(file),
});
const enEspera = (host: HTMLElement) =>
  host.querySelector('[data-drive-en-espera-nombres]')?.textContent ?? '';

/**
 * VISTO EN ROJO (2026-12-24): el primer fallo paraba el lote, «tres.txt» no se subía y nada
 * quedaba esperando.
 */
test('un fichero que falla no deja sin subir los demás, y se puede reintentar', async () => {
  const { host, pre } = await montar({ ficheros: { '/a.txt': '1' } });
  await hasta(() => filas(host).length === 1, 'la fila');
  const repo = pre.session.repository,
    subir = repo.upload.bind(repo);
  let roto = true;
  (repo as { upload: unknown }).upload = (...a: Parameters<typeof subir>) =>
    roto && a[1] === 'dos.txt'
      ? Promise.reject(new DOMException('ya no está', 'NotReadableError'))
      : subir(...a);
  const avisos = await avisosDe(
    () =>
      soltar(
        host,
        ['uno.txt', 'dos.txt', 'tres.txt'].map((n) => suelto(new File([n], n))),
      ),
    () => enEspera(host) !== '',
    'lo que falta',
  );
  expect(filas(host)).toEqual(['a.txt', 'tres.txt', 'uno.txt']);
  expect(avisos).toEqual([
    { tono: 'danger', texto: '2 de 3 subidos; 1 no se pudieron subir.dos.txt' },
  ]);
  roto = false;
  boton(host.querySelector('[data-drive-en-espera]')!, 'Reintentar')!.click();
  await hasta(() => filas(host).includes('dos.txt'), 'el reintento');
  expect(host.querySelector('[data-drive-en-espera]')).toBeNull();
});

test('sin red se para a los dos fallos, lo dice, y reintentar no deja versiones de más', async () => {
  const { host, pre, hooks } = await montar({ ficheros: { '/a.txt': '1' } });
  await hasta(() => filas(host).length === 1, 'la fila');
  let pedidos = 0;
  // El primero se publica, pero la respuesta se pierde.
  hooks.recordAck = () => {
    pedidos++;
    return Promise.reject(new TypeError('Failed to fetch'));
  };
  const nombres = Array.from({ length: 40 }, (_, i) => `f${String(i).padStart(2, '0')}.txt`);
  soltar(
    host,
    nombres.map((n) => suelto(new File([n], n))),
  );
  await hasta(() => enEspera(host) !== '', 'lo que espera');
  expect(pedidos).toBeLessThan(8);
  expect(enEspera(host)).toBe('f00.txt, f01.txt, f02.txt, f03.txt, f04.txt, y 35 más');
  expect(host.querySelector('[data-drive-en-espera]')?.textContent).toContain('falló la conexión');
  delete hooks.recordAck;
  boton(host.querySelector('[data-drive-en-espera]')!, 'Reintentar')!.click();
  await hasta(
    () => !host.querySelector('[data-drive-en-espera]') && filas(host).length > 5,
    'todo',
  );
  const hay = (await pre.hijos('/')).filter((x) => x.name.startsWith('f'));
  expect(hay.map((x) => x.name).sort()).toEqual(nombres);
  for (const x of hay.slice(0, 3))
    expect((await pre.session.repository.file(x.id!)).version).toBe(1);
});

test('lo que no cabe espera y lo pequeño se sube', async () => {
  const { host, pre } = await montar({ ficheros: { '/a.txt': '1' } });
  await hasta(() => filas(host).length === 1, 'la fila');
  const repo = pre.session.repository,
    subir = repo.upload.bind(repo);
  let intentos = 0;
  (repo as { upload: unknown }).upload = (...a: Parameters<typeof subir>) => {
    intentos++;
    return (a[3] as Blob).size > 100
      ? Promise.reject(new HttpError(507, '', '', '{"error":{"code":"quota_exceeded"}}'))
      : subir(...a);
  };
  const avisos = await avisosDe(
    () =>
      soltar(host, [
        suelto(new File(['x'.repeat(200)], 'grande.bin')),
        suelto(new File(['x'.repeat(300)], 'mayor.bin')),
        suelto(new File(['x'], 'pequeño.txt')),
      ]),
    () => enEspera(host) !== '',
    'lo que espera',
  );
  expect(filas(host)).toEqual(['a.txt', 'pequeño.txt']);
  expect(enEspera(host)).toBe('grande.bin, mayor.bin');
  expect(host.querySelector('[data-drive-en-espera]')?.textContent).toContain('no queda sitio');
  expect(avisos[0]?.texto).toStartWith('Cuota superada: 1 de 3 subidos.');
  // El que ocupa más que uno que no cupo ni se intenta.
  expect(intentos).toBe(2);
});

test('lo que se suelta con otra subida en curso espera su turno', async () => {
  const { host, pre } = await montar({ ficheros: { '/a.txt': '1' } });
  await hasta(() => filas(host).length === 1, 'la fila');
  const repo = pre.session.repository,
    subir = repo.upload.bind(repo);
  let seguir!: () => void;
  const puerta = new Promise<void>((ok) => (seguir = ok));
  (repo as { upload: unknown }).upload = async (...a: Parameters<typeof subir>) => {
    await puerta;
    return subir(...a);
  };
  soltar(host, [suelto(new File(['1'], 'uno.txt'))]);
  await hasta(() => host.textContent?.includes('Subiendo 1/1: uno.txt'), 'la primera subida');
  soltar(host, [suelto(new File(['2'], 'dos.txt'))]);
  await hasta(() => document.body.textContent?.includes('Se subirá en cuanto termine'), 'el aviso');
  seguir();
  await hasta(() => filas(host).length === 3, 'las dos');
  expect(filas(host)).toEqual(['a.txt', 'dos.txt', 'uno.txt']);
});

test('soltar una carpeta guarda las vacías, dice lo que no se lee y ajusta los nombres', async () => {
  const { host, pre } = await montar({ ficheros: { '/a.txt': '1' } });
  await hasta(() => filas(host).length === 1, 'la fila');
  const carpeta = (name: string, dentro: unknown[]) => ({
    isFile: false,
    isDirectory: true,
    name,
    createReader: () => ({ readEntries: (ok: (e: unknown[]) => void) => ok(dentro.splice(0)) }),
  });
  const largo = 'ñ'.repeat(140) + '.pdf',
    roto = {
      isFile: true,
      isDirectory: false,
      name: 'roto.lnk',
      file: (_: unknown, mal: (e: unknown) => void) => mal(new DOMException('', 'NotFoundError')),
    };
  const avisos = await avisosDe(
    () =>
      soltar(host, [
        carpeta('Obra', [
          carpeta('Vacía', []),
          roto,
          suelto(new File(['1'], 'café.txt'.normalize('NFD'))),
          suelto(new File(['2'], 'café.txt')),
          suelto(new File(['3'], 'a\\b.txt')),
          suelto(new File(['4'], largo)),
        ]),
      ]),
    () => filas(host).includes('Obra'),
    'la carpeta',
  );
  await hasta(() => !host.textContent?.includes('Subiendo'), 'el final');
  const dentro = await pre.hijos('/Obra');
  expect(new Set(dentro.map((x) => x.name + (x.isDirectory ? '/' : '')))).toEqual(
    new Set(['Vacía/', 'a_b.txt', 'café.txt', 'café (2).txt', 'ñ'.repeat(125) + '.pdf']),
  );
  expect(avisos.at(-1)?.texto).toContain('Obra/roto.lnk');
});

test('subir un nombre con la tilde en dos piezas es otra versión del que se ve igual', async () => {
  const { host, pre } = await montar({ ficheros: { '/a.txt': '1' } });
  await pre.api.upload('/café.txt', new File(['uno'], 'x'));
  await hasta(() => filas(host).length >= 1, 'la fila');
  soltar(host, [suelto(new File(['dos'], 'café.txt'.normalize('NFD')))]);
  await hasta(() => boton(document, /versión nueva/i), 'la pregunta');
  boton(document, /versión nueva/i)!.click();
  await hasta(() => document.body.textContent?.includes('Se subió 1 archivo.'), 'la subida');
  const hay = (await pre.hijos('/')).filter((x) => x.name.startsWith('caf'));
  expect(hay.map((x) => x.name)).toEqual(['café.txt']);
  expect((await pre.session.repository.file(hay[0]!.id!)).version).toBe(2);
});

test('un fichero y una carpeta con el mismo nombre se abren, y se borra el que se pide', async () => {
  const { host, pre } = await montar({
    carpetas: ['/acta'],
    ficheros: { '/acta/dentro.txt': '1' },
  });
  await pre.api.upload('/acta', new File(['soy fichero'], 'acta'));
  expect((await pre.list('/acta')).items.map((x) => x.name)).toEqual(['dentro.txt']);
  expect((await pre.resolve('/acta', undefined, 'file')).size).toBe(11);
  await hasta(() => filas(host).length >= 1, 'la lista');
  await pre.tirar(await pre.resolve('/acta', undefined, 'file'));
  expect((await pre.list('/acta')).items).toHaveLength(1);
});

/** VISTO EN ROJO (2026-12-24): «Ya hay un elemento llamado…», y no había forma de sacarlo. */
test('restaurar algo cuyo nombre tiene ya otro le pone uno libre, y lo dice', async () => {
  const { host, pre } = await montar({
    carpetas: ['/Viaje'],
    ficheros: { '/Viaje/x.txt': 'el de antes' },
    antes: async (pre) => {
      await pre.tirar(await pre.resolve('/Viaje/x.txt'));
      await pre.api.upload('/Viaje/x.txt', new File(['el nuevo'], 'x.txt'));
      return '/drive';
    },
  });
  await hasta(() => filas(host).length === 1, 'la lista');
  const avisos = await avisosDe(
    () =>
      render(
        <I18nProvider locale="es">
          <ToastProvider>
            <navegador.PrivateDriveProvider
              session={pre.session}
              baseURL="https://drive.example/drive"
            >
              <TrashView />
            </navegador.PrivateDriveProvider>
          </ToastProvider>
        </I18nProvider>,
        host,
      ),
    () => {
      boton(host, /^Restaurar/)?.click();
      return true;
    },
    'el aviso',
  );
  expect(avisos.map((a) => a.texto)).toEqual(['Se restauró como «x (2).txt» en «Viaje».']);
  expect((await pre.hijos('/Viaje')).map((x) => x.name).sort()).toEqual(['x (2).txt', 'x.txt']);
});

/**
 * Dos cosas que la bóveda tiene que decir sin que nadie se las pregunte: que algo quedó en
 * otro sitio (otro equipo eliminó la carpeta mientras se subía) y que hay algo que no se
 * puede leer. Esto último, una vez por bóveda abierta y no en cada pantalla.
 */
test('avisa de lo que quedó en «Mi unidad» y, una sola vez, de lo que no se puede leer', async () => {
  const { host, pre, seccion } = await montar({
    ficheros: { '/a.txt': 'x' },
    antes: async (pre) => {
      pre.session.repository.setAside = () =>
        Promise.resolve(['', 'acta.txt', 'b.txt', 'c.txt', 'd.txt']);
    },
  });
  const ilegible = 'Algo de tu Drive no se puede leer y no aparece aquí. Lo demás está bien.';
  await hasta(() => avisos().length === 1 && filas(host).length === 1, 'el aviso y la lista');
  expect(avisos()[0]!.textContent).toContain(ilegible);
  expect(avisos()[0]!.textContent).toContain('acta.txt, b.txt, c.txt…');
  const movido = await avisosDe(
    () => pre.session.events.dispatchEvent(new Event('displaced')),
    () => true,
    'el aviso de lo movido',
  );
  expect(movido).toEqual([
    {
      tono: 'warning',
      texto: 'Otro dispositivo eliminó esa carpeta. Lo que acabas de añadir está en «Mi unidad».',
    },
  ]);
  for (const a of avisos()) boton(a, 'Descartar notificación')?.click();
  await hasta(() => avisos().length === 0, 'sin avisos');
  seccion('recent');
  await tick(400);
  expect(avisos()).toHaveLength(0);
});

/**
 * ADR 0098: «Resumir con IA» también con un fichero de la bóveda. El servidor no puede
 * abrirlo, así que va su texto, descifrado aquí, y solo cuando la persona lo pide después
 * de leer que sale del cifrado. Ni su nombre ni su ruta viajan.
 */
test('resumir un texto de la bóveda avisa antes y manda solo su texto', async () => {
  const pedidas: { url: string; cuerpo: string }[] = [];
  const original = globalThis.fetch;
  globalThis.fetch = (async (input: RequestInfo | URL, init?: RequestInit) => {
    const url = String(input);
    if (!url.endsWith('/api/ai')) return original(input, init);
    pedidas.push({ url, cuerpo: String(init?.body) });
    return Response.json({ text: 'La cena es el **martes**.' });
  }) as typeof fetch;
  try {
    const { host } = await montar({
      ficheros: { '/plan secreto.txt': 'Cenamos el martes.', '/foto.png': 'x' },
    });
    await hasta(() => filas(host).length === 2, 'las filas');
    const menu = (nombre: string) =>
      [...host.querySelectorAll<HTMLElement>('[data-index], [data-drive-item]')]
        .find((f) => f.textContent?.includes(nombre))!
        .querySelector<HTMLElement>('[aria-haspopup="menu"]')!;
    menu('foto.png').click();
    await hasta(() => boton(document, 'Descargar'), 'el menú de la foto');
    expect(boton(document, 'Resumir con IA')).toBeUndefined();
    menu('foto.png').click();
    menu('plan secreto.txt').click();
    await hasta(() => boton(document, 'Resumir con IA'), 'la acción');
    boton(document, 'Resumir con IA')!.click();
    await hasta(() => document.querySelector('[role=dialog] [data-ia-cifrada]'), 'el aviso');
    await tick();
    expect(pedidas).toEqual([]);
    boton(document.querySelector('[role=dialog]')!, 'Resumir con IA')!.click();
    await hasta(() => document.body.textContent?.includes('La cena es el'), 'el resumen');
    expect(pedidas.map((p) => JSON.parse(p.cuerpo))).toEqual([
      { texto: 'Cenamos el martes.', accion: 'resumir' },
    ]);
  } finally {
    globalThis.fetch = original;
  }
});
