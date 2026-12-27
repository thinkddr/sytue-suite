/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Buscar en varios PDF: lo mismo que el buscador en cada uno, sin que el que no se puede leer
 * pare a los demás ni se calle, y sin que lo buscado salga de la memoria.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterAll, afterEach, beforeEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import { docsT } from '../i18n';
import { ErrorPDF } from './api';
import { BuscarEnVarios } from './BuscarEnVarios';
import { SIN_BUSQUEDA, type Busqueda, type TandaBuscada } from './busqueda';
import type { ZonasEncontradas } from './censurarBusqueda';
import type { Turno } from './documentosDeTanda';
import { FuenteContext, type FuentePdf } from './fuente';
import { MAX_DOCUMENTOS } from './hojas';
import { limpiarIndicesEnMemoria } from './indiceDeTexto';
import { MAX_RESULTADOS } from './ResaltarHallazgos';
import type { VistaPdf } from './vista';

if (typeof document === 'undefined') GlobalRegistrator.register();

// happy-dom no mide: una lista alta, para que se pinten todas las filas de estas pruebas.
const medidas = (['offsetHeight', 'clientHeight', 'offsetWidth', 'clientWidth'] as const).map(
  (k) => [k, Object.getOwnPropertyDescriptor(HTMLElement.prototype, k)] as const,
);
for (const [k] of medidas)
  Object.defineProperty(HTMLElement.prototype, k, {
    configurable: true,
    get(this: HTMLElement) {
      return this.hasAttribute('data-index') ? 40 : 4000;
    },
  });
afterAll(() => {
  for (const [k, d] of medidas)
    if (d) Object.defineProperty(HTMLElement.prototype, k, d);
    else delete (HTMLElement.prototype as unknown as Record<string, unknown>)[k];
});

const t = docsT('es');
const abrirDeSerie = window.open;
const fetchDeSerie = globalThis.fetch;
let host: HTMLDivElement;
let pedidos: { ruta: string; busqueda: Record<string, unknown>; fichero?: File; clave?: string }[];
let hay: Awaited<ReturnType<FuentePdf['pdfsDe']>>;
let contesta: (ruta: string) => Partial<ZonasEncontradas> | Promise<Partial<ZonasEncontradas>>;
let aLaVez: { ahora: number; tope: number };
let vista: { busqueda: Busqueda; enVarios: { current: TandaBuscada | null } };
let cerrado: number;

const zona = (texto: string, mas = {}) => ({ pagina: 0, zonas: [], texto, ...mas });

beforeEach(() => {
  localStorage.clear();
  sessionStorage.clear();
  limpiarIndicesEnMemoria();
  pedidos = [];
  hay = { rutas: ['/Casos/a.pdf', '/Casos/b.pdf', '/Casos/c.pdf'], omitidos: [] };
  contesta = () => ({ coincidencias: [zona('Ana')] });
  aLaVez = { ahora: 0, tope: 0 };
  vista = { busqueda: { ...SIN_BUSQUEDA, texto: 'ana' }, enVarios: { current: null } };
  cerrado = 0;
  host = document.createElement('div');
  document.body.appendChild(host);
});
afterEach(() => {
  act(() => render(null, host));
  document.body.innerHTML = '';
  window.open = abrirDeSerie;
  globalThis.fetch = fetchDeSerie;
});

function montar(local = false): void {
  const una = async (p: (typeof pedidos)[number]) => {
    pedidos.push(p);
    aLaVez.tope = Math.max(aLaVez.tope, ++aLaVez.ahora);
    try {
      await new Promise((r) => setTimeout(r, 1));
      return { coincidencias: [], sin_texto: null, hay_mas: false, ...(await contesta(p.ruta)) };
    } finally {
      aLaVez.ahora--;
    }
  };
  const fuente = {
    local,
    pdfsDe: () => Promise.resolve(hay),
    buscarZonas: (busqueda: Record<string, unknown>, clave?: string) =>
      una({ ruta: 'el abierto', busqueda, ...(clave ? { clave } : {}) }),
    buscarEnOtro: (turno: Turno, busqueda: Record<string, unknown>) => una({ ...turno, busqueda }),
  } as unknown as FuentePdf;
  act(() =>
    render(
      <FuenteContext.Provider value={fuente}>
        <BuscarEnVarios
          t={t}
          path="/Casos/a.pdf"
          clave="la suya"
          vista={vista as unknown as VistaPdf}
          onCerrar={() => void cerrado++}
        />
      </FuenteContext.Provider>,
      host,
    ),
  );
}
const pasa = (ms = 30) => act(async () => void (await new Promise((r) => setTimeout(r, ms))));
const boton = (rotulo: string) =>
  [...document.querySelectorAll('button')].find((b) => b.textContent?.trim() === rotulo);
async function pulsar(rotulo: string, ms?: number): Promise<void> {
  const b = boton(rotulo);
  if (!b) throw new Error(`no hay «${rotulo}»`);
  act(() => b.click());
  await pasa(ms);
}
/** Busca, hasta que acaba o hasta que se cumple `ya`. */
async function buscar(ya = () => !boton(t('pdf.autoscroll.stop'))): Promise<void> {
  await pulsar(t('pdf.redactSearch.find'));
  for (let i = 0; i < 400 && !ya(); i++) await pasa(5);
}
const casilla = (clave: Parameters<typeof t>[0]) =>
  [...document.querySelectorAll('label')]
    .find((x) => x.textContent === t(clave))!
    .querySelector('input')!;
/** Lo que se lee en cada fila, y la almohadilla en las que encabezan. */
const filas = () =>
  [...document.querySelectorAll('[data-index]')].map(
    (f) =>
      (f.getAttribute('role') === 'presentation' ? '# ' : '') +
      [...f.querySelectorAll('p, span.block')].map((x) => x.textContent).join('|'),
  );
const encabezan = () => filas().filter((f) => f.startsWith('# '));
const dicho = () =>
  [...document.querySelectorAll('[role=status] p')].map((x) => x.textContent).join(' ');
const hecho = (n: number, docs: number, total: number) => t('pdf.many.done', { n, docs, total });
const pagina = (n: number) => t('pdf.page.n', { n });
async function delEquipo(...ficheros: File[]): Promise<void> {
  const f = document.querySelector<HTMLInputElement>('input[type=file]')!;
  Object.defineProperty(f, 'files', { configurable: true, value: ficheros });
  act(() => void f.dispatchEvent(new Event('change', { bubbles: true })));
  await pasa(1);
}

test('en cada uno se busca lo mismo que en el buscador, y sale por documentos y en su orden', async () => {
  contesta = async (ruta) => {
    // El primero contesta el último: el orden es el de la lista.
    if (ruta === 'el abierto') await new Promise((r) => setTimeout(r, 15));
    if (ruta === '/Casos/b.pdf') return {};
    return {
      coincidencias: [
        zona('Ana', { pagina: 2, antes: 'para ', despues: ' Gil' }),
        zona('Ana', { pagina: -1, marcador: 0 }),
        zona('Ana', { comentario: 0 }),
      ],
    };
  };
  montar();
  expect(document.querySelector<HTMLInputElement>('input[type=search]')!.value).toBe('ana');
  expect(document.querySelector('textarea')!.value).toBe('/Casos/');
  act(() => casilla('pdf.redactSearch.word').click());
  act(() => casilla('pdf.search.comments').click());
  const mio = new File(['%PDF'], 'mio.pdf');
  await delEquipo(mio);
  await buscar();
  const busqueda = {
    textos: ['ana'],
    palabra_entera: true,
    distinguir_mayusculas: false,
    comentarios: true,
    marcadores: false,
    contexto: true,
  };
  // La contraseña con la que está abierto, solo a él: a los demás no se les prueba.
  expect(pedidos).toEqual([
    { ruta: 'el abierto', clave: 'la suya', busqueda },
    { ruta: '/Casos/b.pdf', busqueda },
    { ruta: '/Casos/c.pdf', busqueda },
    { ruta: '/Casos/mio.pdf', fichero: mio, busqueda },
  ]);
  const suyas = [
    `${pagina(3)}|para Ana Gil`,
    `${t('pdf.panel.outline')}|Ana`,
    `${pagina(1)} · ${t('pdf.panel.comments')}|Ana`,
  ];
  expect(filas()).toEqual([
    '# a.pdf · 3',
    ...suyas,
    '# c.pdf · 3',
    ...suyas,
    `# mio.pdf · 3|${t('pdf.attachments.openHint')}`,
    ...suyas,
  ]);
  expect(dicho()).toBe(hecho(9, 3, 4));
  expect(aLaVez.tope).toBe(2);
});

test('en el dispositivo, de uno en uno, y los del equipo no se abren desde aquí', async () => {
  montar(true);
  await delEquipo(new File(['%PDF'], 'mio.pdf'));
  await buscar();
  expect(aLaVez.tope).toBe(1);
  expect(filas().slice(-2)).toEqual([`# mio.pdf · 1|${t('pdf.many.device')}`, `${pagina(1)}|Ana`]);
  expect(document.querySelectorAll('[data-index] button')).toHaveLength(3);
});

test('el que no se puede leer se dice con su motivo, al final, y no para a los demás', async () => {
  hay = {
    rutas: ['/Casos/b.pdf', '/Otros/b.pdf', '/Casos/escaneo.pdf', '/Casos/nada.pdf'],
    omitidos: [{ nombre: 'no.pdf', motivo: 'pdf_password_required' }],
  };
  contesta = (ruta) => {
    if (ruta === '/Casos/b.pdf') throw new ErrorPDF('x', 'pdf_password_required', 409);
    if (ruta === '/Casos/nada.pdf') return {};
    if (ruta === '/Casos/escaneo.pdf') return { sin_texto: [0, 4] };
    return { coincidencias: [zona('Ana')], sin_texto: [7] };
  };
  montar();
  await buscar();
  expect(encabezan()).toEqual([
    `# /Otros/b.pdf · 1|${t('pdf.redactSearch.scanned', { n: 1 })}`,
    `# /Casos/b.pdf|${t('pdf.password.title')}`,
    `# /Casos/escaneo.pdf|${t('pdf.redactSearch.scanned', { n: 2 })}`,
    `# no.pdf|${t('pdf.password.title')}`,
  ]);
  expect(dicho()).toBe(`${hecho(1, 1, 4)} ${t('pdf.many.unread', { n: 4 })}`);
});

test('de los que tienen muchos se enseñan los primeros, y se dice cuántos hay', async () => {
  hay.rutas = ['/Casos/z.pdf'];
  const n = MAX_RESULTADOS + 5;
  contesta = () => ({ coincidencias: Array(n).fill(zona('Ana')), hay_mas: true });
  montar();
  await buscar();
  const seVen = t('pdf.comments.showing', { n: String(MAX_RESULTADOS), total: String(n) });
  expect(encabezan()).toEqual([`# z.pdf · ${n}|${t('pdf.search.more')}|${seVen}`]);
  expect(dicho()).toBe(hecho(n, 1, 1));
  // Solo se pintan las que caben.
  expect(filas().length).toBeLessThan(MAX_RESULTADOS);
});

test('parar deja lo encontrado y dice cuántos quedan; cerrar a medias también es parar', async () => {
  hay.rutas = Array.from({ length: 9 }, (_, i) => `/Casos/${i}.pdf`);
  const soltar: (() => void)[] = [];
  contesta = async () => {
    await new Promise<void>((r) => soltar.push(r));
    return { coincidencias: [zona('Ana')] };
  };
  const suelta = async () => {
    for (const s of soltar.splice(0)) s();
    await pasa(10);
  };
  montar();
  await buscar(() => soltar.length === 2);
  await suelta();
  expect(document.body.textContent).toContain(t('find.position', { index: 2, total: 9 }));
  expect(filas()).toHaveLength(4);
  await pulsar(t('pdf.autoscroll.stop'), 10);
  await suelta();
  expect(pedidos).toHaveLength(4);
  expect(dicho()).toBe(`${hecho(4, 4, 4)} ${t('pdf.actions.stopped', { n: 5 })}`);
  await pulsar(t('mobile.back'));
  await buscar(() => soltar.length === 2);
  act(
    () =>
      void document
        .querySelector('[role=dialog]')!
        .dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true })),
  );
  await suelta();
  expect(cerrado).toBe(0);
  expect(dicho()).toBe(`${hecho(2, 2, 2)} ${t('pdf.actions.stopped', { n: 7 })}`);
  await pulsar(t('pdf.close'));
  expect(cerrado).toBe(1);
});

test('sin nada que leer, o con demasiados, no se empieza; con una letra no se busca', async () => {
  hay.rutas = Array.from({ length: MAX_DOCUMENTOS + 1 }, (_, i) => `/Casos/${i}.pdf`);
  montar();
  await buscar();
  expect(document.body.textContent).toContain(t('pdf.actions.limit', { max: MAX_DOCUMENTOS }));
  hay.rutas = [];
  await buscar();
  expect(document.body.textContent).toContain(t('pdf.actions.none'));
  expect(pedidos).toEqual([]);
  const campo = document.querySelector<HTMLInputElement>('input[type=search]')!;
  campo.value = ' a ';
  act(() => void campo.dispatchEvent(new Event('input', { bubbles: true })));
  expect(boton(t('pdf.redactSearch.find'))!.disabled).toBe(true);
});

test('al volver a abrirlo sigue ahí lo encontrado, si no se ha escrito otra cosa', async () => {
  montar();
  await buscar();
  const otraVez = async (texto: string) => {
    act(() => render(null, host));
    vista.busqueda = { ...SIN_BUSQUEDA, texto };
    montar();
    await pasa();
    return filas().length;
  };
  const escrito = () => document.querySelector<HTMLInputElement>('input[type=search]')!.value;
  expect(await otraVez('ana')).toBe(6);
  expect(await otraVez('')).toBe(6);
  await pulsar(t('mobile.back'));
  expect(escrito()).toBe('ana');
  expect(await otraVez('gil')).toBe(0);
  expect(escrito()).toBe('gil');
});

/** Una pestaña que apunta lo que le llega. */
const pestana = () => ({
  closed: false,
  location: {
    search: '',
    set href(a: string) {
      this.search = a.slice(a.indexOf('?'));
    },
  },
  recibe: [] as unknown[],
  enfocada: 0,
  postMessage(m: unknown) {
    this.recibe.push(m);
  },
  focus() {
    this.enfocada++;
  },
  close() {
    this.closed = true;
  },
});

test('un hallazgo se abre en otra pestaña con lo buscado, que no sale en su dirección', async () => {
  const abiertas: ReturnType<typeof pestana>[] = [];
  window.open = ((url: string) => {
    expect(url).toBe('');
    abiertas.push(pestana());
    return abiertas.at(-1);
  }) as unknown as typeof window.open;
  const subidas: string[] = [];
  globalThis.fetch = (async (url: string) => {
    subidas.push(url);
    return subidas.length === 1
      ? new Response('no', { status: 500 })
      : new Response(JSON.stringify({ path: '/PDF/mío (2).pdf' }));
  }) as unknown as typeof fetch;
  contesta = () => ({ coincidencias: [zona('Ana'), zona('Ana', { pagina: 6 })] });
  montar();
  await delEquipo(new File(['%PDF'], 'mío.pdf'));
  await buscar();
  const pulsarFila = async (n: number) => {
    act(() => document.querySelectorAll<HTMLButtonElement>('[data-index] button')[n]!.click());
    await pasa(5);
  };
  // Dos por documento: este es el segundo de b.pdf.
  await pulsarFila(3);
  const [b] = abiertas as [ReturnType<typeof pestana>];
  expect(b.location.search).toBe('?path=%2FCasos%2Fb.pdf');
  expect(b.recibe).toEqual([]);
  const avisa = (quien: unknown, origin = location.origin) => {
    const e = new MessageEvent('message', { data: { sytuePdf: 'abierto' }, origin });
    Object.defineProperty(e, 'source', { value: quien });
    window.dispatchEvent(e);
  };
  avisa(b, 'https://ajena.example');
  avisa({});
  expect(b.recibe).toEqual([]);
  avisa(b);
  const lleva = (cual: number) => ({
    sytuePdf: 'buscar',
    busqueda: { ...vista.busqueda, cual },
  });
  expect(b.recibe).toEqual([lleva(1)]);
  // Otro del mismo, a la misma pestaña; si ya no lo tiene o se ha cerrado, a una nueva.
  await pulsarFila(2);
  expect([abiertas.length, b.enfocada]).toEqual([1, 1]);
  expect(b.recibe).toEqual([lleva(1), lleva(0)]);
  b.location.search = '?path=%2Fotro.pdf';
  await pulsarFila(2);
  expect(abiertas).toHaveLength(2);
  abiertas[1]!.closed = true;
  await pulsarFila(2);
  expect(abiertas).toHaveLength(3);
  // Uno del equipo se deja antes en Drive, una sola vez; si no se puede, se dice.
  await pulsarFila(6);
  expect(abiertas[3]!.closed).toBe(true);
  expect(document.querySelector('[role=alert]')!.textContent).toBe(t('pdf.open.failed'));
  await pulsarFila(6);
  const suya = abiertas[4]!;
  expect(new URLSearchParams(suya.location.search).get('path')).toBe('/PDF/mío (2).pdf');
  expect(document.querySelector('[role=alert]')).toBeNull();
  suya.closed = true;
  await pulsarFila(7);
  expect([abiertas.length, subidas.length]).toEqual([6, 2]);
  expect(abiertas[5]!.location.search).toBe(suya.location.search);
  // Lo buscado no se ha guardado en ninguna parte.
  expect([localStorage.length, sessionStorage.length]).toEqual([0, 0]);
});

test('el índice de texto completo indexa una vez, responde desde caché, salta a la página, actualiza y vacía', async () => {
  const abiertas: ReturnType<typeof pestana>[] = [];
  window.open = ((url: string) => {
    expect(url).toBe('');
    abiertas.push(pestana());
    return abiertas.at(-1);
  }) as unknown as typeof window.open;

  hay = { rutas: ['/Casos/a.pdf', '/Casos/b.pdf'], omitidos: [] };
  const paginasPorRuta: Record<string, string[]> = {
    '/Casos/a.pdf': ['Portada del contrato', 'Cláusula de resolución con Ana'],
    '/Casos/b.pdf': ['Factura pendiente de cobro'],
  };
  const llamadasTexto: string[] = [];
  const fuente = {
    local: false,
    pdfsDe: () => Promise.resolve(hay),
    buscarZonas: (busqueda: Record<string, unknown>) => {
      pedidos.push({ ruta: 'el abierto', busqueda });
      return Promise.resolve({ coincidencias: [zona('Ana')], sin_texto: null, hay_mas: false });
    },
    buscarEnOtro: (turno: Turno, busqueda: Record<string, unknown>) => {
      pedidos.push({ ...turno, busqueda });
      return Promise.resolve({ coincidencias: [], sin_texto: null, hay_mas: false });
    },
    textoPorPagina: async (turno: Turno) => {
      llamadasTexto.push(turno.ruta);
      return { paginas: paginasPorRuta[turno.ruta] ?? [] };
    },
  } as unknown as FuentePdf;

  act(() =>
    render(
      <FuenteContext.Provider value={fuente}>
        <BuscarEnVarios
          t={t}
          path="/Casos/a.pdf"
          clave="la suya"
          vista={vista as unknown as VistaPdf}
          onCerrar={() => void cerrado++}
        />
      </FuenteContext.Provider>,
      host,
    ),
  );
  await pasa(10);

  // Casilla activada por defecto e índice vacío al empezar.
  expect(casilla('pdf.index.use').checked).toBe(true);
  expect(document.querySelector('[data-indice-estado]')?.textContent).toBe(t('pdf.index.empty'));

  // 1. Primera búsqueda: indexa los 2 PDF con textoPorPagina (sin llamar a buscarZonas/buscarEnOtro).
  await buscar();
  expect(llamadasTexto.sort()).toEqual(['/Casos/a.pdf', '/Casos/b.pdf']);
  expect(pedidos).toEqual([]);
  expect(document.body.textContent).toContain(t('pdf.index.fromCache'));
  expect(filas()).toEqual(['# a.pdf · 1', `${pagina(2)}|…de resolución con Ana`]);

  // Pulsar un hallazgo del índice manda `pagina: 1` (0-based) en postMessage para saltar directo.
  act(() => document.querySelectorAll<HTMLButtonElement>('[data-index] button')[0]!.click());
  await pasa(5);
  const [tab] = abiertas as [ReturnType<typeof pestana>];
  const ev = new MessageEvent('message', {
    data: { sytuePdf: 'abierto' },
    origin: location.origin,
  });
  Object.defineProperty(ev, 'source', { value: tab });
  window.dispatchEvent(ev);
  expect(tab.recibe).toEqual([
    { sytuePdf: 'buscar', busqueda: { ...vista.busqueda, cual: 0, pagina: 1 } },
  ]);

  // 2. Volver al formulario: el estado muestra 2 PDF indexados; una segunda búsqueda NO vuelve a leerlos.
  await pulsar(t('mobile.back'));
  expect(document.querySelector('[data-indice-estado]')?.textContent).toBe(
    t('pdf.index.status', { n: 2 }),
  );
  const entrada = document.querySelector<HTMLInputElement>('input[type=search]')!;
  act(() => {
    entrada.value = 'factura';
    entrada.dispatchEvent(new Event('input', { bubbles: true }));
  });
  await pasa(5);
  llamadasTexto.length = 0;
  await buscar();
  expect(llamadasTexto).toEqual([]);
  expect(filas()).toEqual(['# b.pdf · 1', `${pagina(1)}|Factura pendiente de cobro`]);

  // 3. Actualizar índice reindexa todos los ficheros; vaciar índice deja estado vacío.
  await pulsar(t('mobile.back'));
  await pulsar(t('pdf.index.rebuild'));
  expect(llamadasTexto.sort()).toEqual(['/Casos/a.pdf', '/Casos/b.pdf']);
  expect(document.querySelector('[data-indice-estado]')?.textContent).toBe(
    t('pdf.index.status', { n: 2 }),
  );

  await pulsar(t('pdf.index.clear'));
  expect(document.querySelector('[data-indice-estado]')?.textContent).toBe(t('pdf.index.empty'));

  // 4. Desactivar el índice vuelve a la búsqueda directa (buscarZonas / buscarEnOtro).
  act(() => casilla('pdf.index.use').click());
  await pasa(5);
  expect(document.querySelector('[data-indice-estado]')).toBeNull();
  await buscar();
  expect(pedidos).toHaveLength(2);
  // Sin localStorage / sessionStorage.
  expect([localStorage.length, sessionStorage.length]).toEqual([0, 0]);
});
