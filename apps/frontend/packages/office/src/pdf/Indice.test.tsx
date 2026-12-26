/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El índice en el panel: que se pliegue, señale dónde se está y lleve a cada sitio, y que al
 * editarlo llegue al motor lo cambiado y, tal cual, lo que no se toca.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, beforeEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import { docsT } from '../i18n';
import type { Contenido, Marcador, MarcadoresPropuestos } from './api';
import type { EnArticulos } from './Articulos';
import { Indice } from './Indice';

if (typeof document === 'undefined') GlobalRegistrator.register();
document.documentElement.lang = 'es';

const t = docsT('es');
let host: HTMLDivElement;
let idas: unknown[][];
let mandado: { op: string; datos: Marcador[] }[];
let sale: boolean;
let vistos: (string | null)[];
const fetchDeVerdad = globalThis.fetch;
const revelar = Element.prototype.scrollIntoView;

beforeEach(() => {
  host = document.body.appendChild(document.createElement('div'));
  [idas, mandado, sale, vistos] = [[], [], true, []];
  Element.prototype.scrollIntoView = function (this: Element) {
    vistos.push(this.textContent);
  };
});
afterEach(() => {
  render(null, host);
  host.remove();
  globalThis.fetch = fetchDeVerdad;
  Element.prototype.scrollIntoView = revelar;
});

const pintar = (marcadores: Marcador[], paginaActual = 1) =>
  act(() => {
    render(
      <Indice
        marcadores={marcadores}
        paginaActual={paginaActual}
        total={9}
        onIrA={(...a) => void idas.push(a)}
        onAplicar={async (cuerpo) => {
          mandado.push(structuredClone(cuerpo) as never);
          return sale;
        }}
        trabajando={false}
        path="/a.pdf"
        clave=""
        destinos={{
          documento: { total: 9 } as unknown as Contenido,
          total: 0,
          sitio: () => ({ pagina: 6, altura: 12 }),
        }}
        articulos={{} as EnArticulos}
        t={t}
      />,
      host,
    );
  });

const libro: Marcador[] = [
  { era: 1, titulo: 'Uno', pagina: 0, nivel: 0, altura: 50, negrita: true, color: '#cc3333' },
  { era: 2, titulo: 'Uno.a', pagina: 2, nivel: 1, cursiva: true },
  { era: 3, titulo: 'Uno.b', pagina: 3, nivel: 1 },
  { era: 4, titulo: 'Dos', pagina: 4, nivel: 0, abierto: true, nombrado: 'QQ==' },
  { era: 5, titulo: 'Web', pagina: -1, nivel: 1, web: 'https://example.org/a' },
  { era: 6, titulo: 'Correo', pagina: -1, nivel: 1, web: 'mailto:ana@example.org' },
  { era: 7, titulo: 'Fuera', pagina: -1, nivel: 1, hace: 'GoToR' },
  { era: 8, titulo: 'Nada', pagina: -1, nivel: 0 },
];

const entradas = () => [
  ...host.querySelectorAll<HTMLElement>('li > div > :is(a, button, span):last-child'),
];
const nombres = () => entradas().map((x) => x.querySelector('span')!.textContent!.trim());
const entrada = (titulo: string) => entradas()[nombres().indexOf(titulo)]!;
const boton = (rotulo: string, donde: ParentNode = host) =>
  [...donde.querySelectorAll('button')].find(
    (b) => (b.getAttribute('aria-label') ?? b.textContent) === rotulo,
  )!;
const pulsar = (b: HTMLElement) => act(() => b.click());
const plegar = (titulo: string) => boton(t('pdf.outline.children', { titulo }));

test('se abre como pide el documento, se pliega, y así sigue si se vuelve a leer', async () => {
  await pintar(libro);
  expect(nombres()).toEqual(['Uno', 'Dos', 'Web', 'Correo', 'Fuera', 'Nada']);
  expect(plegar('Uno').getAttribute('aria-expanded')).toBe('false');
  await pulsar(plegar('Uno'));
  expect(plegar('Uno').getAttribute('aria-expanded')).toBe('true');
  await pulsar(plegar('Dos'));
  expect(nombres()).toEqual(['Uno', 'Uno.a', 'Uno.b', 'Dos', 'Nada']);
  // Cuelgan de verdad, y no solo a la vista.
  expect(entrada('Uno.a').closest('ul')!.parentElement).toBe(entrada('Uno').closest('li'));

  await pintar(libro.map((m) => ({ ...m, color: undefined })));
  expect(nombres()).toEqual(['Uno', 'Uno.a', 'Uno.b', 'Dos', 'Nada']);
  await pulsar(boton(t('pdf.outline.expandAll')));
  expect(nombres()).toHaveLength(8);
  await pulsar(boton(t('pdf.outline.collapseAll')));
  expect(nombres()).toEqual(['Uno', 'Dos', 'Nada']);
  // Con otros marcadores, como los pida el documento.
  await pintar(libro.slice(1));
  expect(nombres()).toEqual(['Uno.a', 'Uno.b', 'Dos', 'Web', 'Correo', 'Fuera', 'Nada']);

  await pintar(libro.filter((m) => m.nivel === 0));
  expect(boton(t('pdf.outline.expandAll'))).toBeUndefined();
  expect(host.querySelector('[aria-expanded="false"][title]')).toBeNull();
});

test('se señala el de la página que se ve, o el capítulo plegado que lo lleva dentro', async () => {
  const actual = () => host.querySelector('[aria-current="location"]')?.querySelector('span');
  await pintar(libro, 1);
  expect(actual()?.textContent?.trim()).toBe('Uno');
  vistos = [];
  await pintar(libro, 4);
  expect(actual()?.textContent?.trim()).toBe('Uno');
  // Sigue siendo el mismo: la lista no se mueve.
  expect(vistos).toEqual([]);
  await pulsar(plegar('Uno'));
  expect(actual()?.textContent?.trim()).toBe('Uno.b');
  expect(vistos).toHaveLength(1);
  await pintar(libro, 9);
  expect(actual()?.textContent?.trim()).toBe('Dos');
  await pintar(libro.slice(1), 1);
  expect(actual()).toBeUndefined();
});

test('cada uno lleva a lo suyo y se ve como lo dejó su autor', async () => {
  await pintar(libro);
  await pulsar(entrada('Uno'));
  expect(idas).toEqual([[1, false, 50]]);
  const titulo = entrada('Uno').querySelector('span')!;
  expect(titulo.className).toContain('font-semibold');
  expect(titulo.className).not.toContain('italic');
  expect(titulo.querySelector('[role="img"]')!.getAttribute('aria-label')).toBe('Rojo');
  expect(entrada('Dos').querySelector('[role="img"]')).toBeNull();
  await pulsar(plegar('Uno'));
  expect(entrada('Uno.a').querySelector('span')!.className).toContain('italic');

  const web = entrada('Web') as HTMLAnchorElement;
  expect([web.getAttribute('href'), web.target, web.rel, web.title]).toEqual([
    'https://example.org/a',
    '_blank',
    'noopener noreferrer nofollow',
    t('pdf.link.external', { url: 'https://example.org/a' }),
  ]);
  expect(entrada('Correo').title).toBe(t('pdf.link.external', { url: 'ana@example.org' }));
  // Lo que haría se dice, y no se puede pulsar.
  expect(entrada('Fuera').tagName).toBe('SPAN');
  expect(entrada('Fuera').textContent).toContain(t('pdf.actions.doc.type.document'));
  expect([entrada('Nada').tagName, entrada('Nada').title]).toEqual([
    'SPAN',
    t('pdf.outline.noTarget'),
  ]);
});

/* --- Al editarlo ---------------------------------------------------------------- */

const filas = () => [...host.querySelectorAll<HTMLElement>('li[data-clave]')];
const tituloDe = (f: Element) =>
  f.querySelector<HTMLInputElement>(`input[aria-label="${t('pdf.outline.titlePlaceholder')}"]`)!;
const paginaDe = (f: Element) => f.querySelector<HTMLInputElement>('input[type="number"]')!;
const webDe = (f: Element) => f.querySelector<HTMLInputElement>('input[type="url"]')!;
const fila = (titulo: string) => filas().find((f) => tituloDe(f).value === titulo)!;
const enFilas = () => filas().map((f) => tituloDe(f).value);
const escribir = (campo: HTMLInputElement, valor: string) =>
  act(() => {
    campo.value = valor;
    campo.dispatchEvent(new Event('input', { bubbles: true }));
  });
const editar = async (ms = libro, pagina = 1) => {
  await pintar(ms, pagina);
  await pulsar(boton(t('pdf.outline.edit')));
};
const mas = (titulo: string) => pulsar(boton(t('mobile.more'), fila(titulo)));
const guardar = async () => {
  await act(async () => boton(t('pdf.outline.save')).click());
  return mandado.at(-1)!.datos;
};
/** «.Uno.a»: un punto por nivel. */
const comoQueda = (ms: Marcador[]) => ms.map((m) => '.'.repeat(m.nivel) + m.titulo);

test('sin tocar nada, al motor le llega tal cual: webs, acciones, colores y cuál era', async () => {
  await editar();
  expect(enFilas()).toEqual(['Uno', 'Dos', 'Web', 'Correo', 'Fuera', 'Nada']);
  // El que no va a una página no dice ninguna, y sí adónde va.
  expect([paginaDe(fila('Dos')).value, paginaDe(fila('Dos')).title]).toEqual(['5', '']);
  expect([paginaDe(fila('Web')).value, paginaDe(fila('Web')).title]).toEqual([
    '',
    'https://example.org/a',
  ]);
  expect(paginaDe(fila('Fuera')).title).toBe(t('pdf.actions.doc.type.document'));
  const datos = await guardar();
  const limpio = (ms: Marcador[]) => JSON.parse(JSON.stringify(ms)) as Marcador[];
  expect(limpio(datos)).toEqual(limpio(libro).map((m) => ({ ...m, abierto: m.abierto ?? false })));
  // Guardado, se vuelve a leer.
  expect(filas()).toEqual([]);
});

test('si no se guarda, lo escrito no se pierde; cancelar lo deja como estaba', async () => {
  await editar();
  await escribir(tituloDe(fila('Uno')), 'Primero');
  sale = false;
  expect((await guardar())[0]!.titulo).toBe('Primero');
  expect(enFilas()[0]).toBe('Primero');
  await pulsar(boton(t('pdf.outline.cancel')));
  // Al editarlo se pueden poner destinos, aunque no haya, y ahí se quedan.
  const secciones = () => [...host.querySelectorAll('summary')].map((x) => x.textContent!.trim());
  expect(secciones().some((x) => x.startsWith(t('pdf.dest.title')))).toBe(true);
  await pulsar(boton(t('pdf.outline.edit')));
  expect(enFilas()[0]).toBe('Uno');
  render(null, host);
  await pintar(libro);
  expect(secciones().some((x) => x.startsWith(t('pdf.dest.title')))).toBe(false);
});

test('el estilo, el color y adónde lleva se cambian en lo suyo', async () => {
  await editar();
  await mas('Uno');
  const uno = fila('Uno');
  await pulsar(boton(t('format.bold'), uno));
  await pulsar(boton(t('format.italic'), uno));
  const colores = [...uno.querySelectorAll<HTMLElement>('[role="radio"]')];
  expect(
    colores.find((c) => c.ariaChecked === 'true' || c.getAttribute('aria-checked') === 'true')!
      .title,
  ).toBe('Rojo');
  await pulsar(colores.find((c) => c.title === 'Azul')!);
  // Abrir los de otro cierra los de este.
  await mas('Dos');
  expect(webDe(fila('Uno'))).toBeNull();
  await escribir(webDe(fila('Dos')), ' www.example.org ');
  expect(paginaDe(fila('Dos')).value).toBe('');
  // Y pulsarlo otra vez, también.
  await mas('Dos');
  expect(webDe(fila('Dos'))).toBeNull();
  await mas('Fuera');
  await pulsar(boton(t('pdf.dest.move'), fila('Fuera')));
  expect(paginaDe(fila('Fuera')).value).toBe('7');
  await escribir(paginaDe(fila('Web')), '40');
  expect(paginaDe(fila('Web')).value).toBe('9');
  await escribir(paginaDe(fila('Correo')), '');
  const datos = Object.fromEntries((await guardar()).map((m) => [m.titulo, m]));
  expect(datos.Uno).toMatchObject({ negrita: false, cursiva: true, color: '#2a72c7', altura: 50 });
  expect(datos.Dos).toMatchObject({ web: 'www.example.org', pagina: -1, era: 4 });
  expect(datos.Dos!.nombrado).toBeUndefined();
  expect(datos.Fuera).toMatchObject({ pagina: 6, altura: 12, era: 7 });
  expect(datos.Web).toMatchObject({ pagina: 8, era: 5 });
  expect([datos.Fuera!.hace, datos.Web!.web, datos.Correo!.web]).toEqual([
    undefined,
    undefined,
    'mailto:ana@example.org',
  ]);
});

test('al borrar la dirección vuelve la página que tenía, y sin color no lleva ninguno', async () => {
  await editar();
  await mas('Uno');
  await escribir(webDe(fila('Uno')), 'x');
  expect(paginaDe(fila('Uno')).value).toBe('');
  await escribir(webDe(fila('Uno')), '');
  expect(paginaDe(fila('Uno')).value).toBe('1');
  await pulsar(fila('Uno').querySelector<HTMLElement>(`[title="${t('pdf.outline.noColor')}"]`)!);
  const [uno] = await guardar();
  expect(uno).toMatchObject({ pagina: 0, altura: 50 });
  expect(uno!.color).toBeUndefined();
});

test('otra página quita la altura, la acción y la dirección; la misma, nada', async () => {
  await editar();
  await escribir(paginaDe(fila('Uno')), '1');
  expect((await guardar())[0]).toMatchObject({ pagina: 0, altura: 50 });
  await editar();
  await escribir(paginaDe(fila('Uno')), '3');
  await escribir(paginaDe(fila('Fuera')), '4');
  await mas('Web');
  await pulsar(boton(t('pdf.dest.move'), fila('Web')));
  expect(webDe(fila('Web')).value).toBe('');
  const datos = Object.fromEntries((await guardar()).map((m) => [m.titulo, m]));
  expect([datos.Uno!.pagina, datos.Uno!.altura]).toEqual([2, undefined]);
  expect([datos.Fuera!.pagina, datos.Fuera!.hace]).toEqual([3, undefined]);
  expect([datos.Web!.pagina, datos.Web!.altura, datos.Web!.web]).toEqual([6, 12, undefined]);
});

test('se mueve y se sangra con lo que cuelga de él, y el foco no se pierde', async () => {
  await editar();
  await mas('Dos');
  const mando = (rotulo: string) => boton(rotulo, fila('Dos'));
  expect(mando(t('pdf.outline.outdent')).disabled).toBe(true);
  mando(t('common.moveUp')).focus();
  await pulsar(mando(t('common.moveUp')));
  expect(enFilas()).toEqual(['Dos', 'Web', 'Correo', 'Fuera', 'Uno', 'Nada']);
  expect(mando(t('pdf.outline.indent')).disabled).toBe(true);
  // Arriba del todo «Subir» se apaga: el foco pasa al título, y no se queda sin sitio.
  expect(mando(t('common.moveUp')).disabled).toBe(true);
  expect(document.activeElement).toBe(tituloDe(fila('Dos')));
  await pulsar(mando(t('common.moveDown')));
  expect(document.activeElement).toBe(mando(t('common.moveDown')));
  await pulsar(mando(t('pdf.outline.indent')));
  // El último de los suyos no baja más.
  expect(mando(t('common.moveDown')).disabled).toBe(true);
  // Cuelga del de antes, que se despliega para que se vea.
  expect(enFilas()).toEqual(['Uno', 'Uno.a', 'Uno.b', 'Dos', 'Web', 'Correo', 'Fuera', 'Nada']);

  const alt = (titulo: string, key: string, mas = {}) => {
    const e = new KeyboardEvent('keydown', {
      key,
      altKey: true,
      bubbles: true,
      cancelable: true,
      ...mas,
    });
    return act(() => void tituloDe(fila(titulo)).dispatchEvent(e)).then(() => e.defaultPrevented);
  };
  expect(await alt('Uno.b', 'ArrowUp')).toBe(true);
  expect(document.activeElement).toBe(tituloDe(fila('Uno.b')));
  expect(await alt('Uno.b', 'ArrowDown', { altKey: false })).toBe(false);
  expect(await alt('Uno.b', 'ArrowLeft')).toBe(false);
  expect(comoQueda(await guardar())).toEqual([
    'Uno',
    '.Uno.b',
    '.Uno.a',
    '.Dos',
    '..Web',
    '..Correo',
    '..Fuera',
    'Nada',
  ]);
});

test('quitar uno plegado se lleva lo que no se ve; desplegado, no', async () => {
  await editar();
  const quitar = (titulo: string) => pulsar(boton(t('pdf.outline.remove'), fila(titulo)));
  await quitar('Uno');
  expect(document.activeElement).toBe(boton(t('pdf.outline.remove'), fila('Dos')));
  await quitar('Dos');
  await quitar('Nada');
  expect(document.activeElement).toBe(boton(t('pdf.outline.remove'), fila('Fuera')));
  // Los que se quedan sin título no van, y los suyos suben.
  expect(comoQueda(await guardar())).toEqual(['Web', 'Correo', 'Fuera']);
  await editar();
  await escribir(tituloDe(fila('Uno')), ' ');
  expect(comoQueda(await guardar())).toEqual([
    'Uno.a',
    'Uno.b',
    'Dos',
    '.Web',
    '.Correo',
    '.Fuera',
    'Nada',
  ]);
});

test('un título en blanco que ya venía así se dice y no se toca', async () => {
  const ms = [{ era: 1, titulo: ' ', pagina: 0, nivel: 0 }, ...libro.slice(1)];
  await pintar(ms);
  expect(nombres()[0]).toBe('Sin título');
  await pulsar(plegar('Sin título'));
  await pulsar(boton(t('pdf.outline.edit')));
  expect(plegar('Sin título')).toBeDefined();
  expect(await guardar()).toHaveLength(8);
});

test('el nuevo va en su sitio por la página, y se escribe su título', async () => {
  await editar(libro, 4);
  await pulsar(boton(t('pdf.outline.addHere', { n: '4' })));
  // Detrás de «Uno.b», que estaba plegado.
  expect(enFilas().slice(0, 4)).toEqual(['Uno', 'Uno.a', 'Uno.b', '']);
  expect(document.activeElement).toBe(tituloDe(filas()[3]!));
  await escribir(tituloDe(filas()[3]!), 'Nuevo');
  await pulsar(boton(t('pdf.outline.addHere', { n: '4' })));
  const datos = await guardar();
  // El segundo no tiene título: no va.
  expect(comoQueda(datos).slice(0, 5)).toEqual(['Uno', '.Uno.a', '.Uno.b', '.Nuevo', 'Dos']);
  expect(datos).toHaveLength(9);
  expect(datos[3]).toEqual({ titulo: 'Nuevo', pagina: 3, nivel: 1 });
});

test('se pliega como se quiere que se abra; el propuesto se repasa entero', async () => {
  await editar();
  await pulsar(boton(t('pdf.outline.collapseAll')));
  expect(enFilas()).toEqual(['Uno', 'Dos', 'Nada']);
  await pulsar(plegar('Uno'));
  await pulsar(plegar('Dos'));
  await pulsar(plegar('Dos'));
  expect(enFilas()).toEqual(['Uno', 'Uno.a', 'Uno.b', 'Dos', 'Nada']);
  const datos = await guardar();
  expect(datos.filter((m) => m.abierto).map((m) => m.titulo)).toEqual(['Uno']);

  const propuesto: MarcadoresPropuestos = {
    marcadores: [
      { titulo: 'A', pagina: 0, nivel: 0 },
      { titulo: 'B', pagina: 1, nivel: 1 },
    ],
    de_etiquetas: true,
    leidas: 9,
    recortado: false,
  };
  globalThis.fetch = (async () => Response.json(propuesto)) as unknown as typeof fetch;
  await pintar([]);
  await act(async () => boton(t('pdf.outline.fromTitles')).click());
  await act(async () => void (await new Promise((r) => setTimeout(r, 10))));
  expect(enFilas()).toEqual(['A', 'B']);
});

/* --- Arrastrarlo --- */

/** Cada fila mide 40, y la caja va de 100 a 300; `alto` es dónde de la fila, de 0 a 1. */
const conCajas = () => {
  const caja = (top: number, height: number) =>
    ({ left: 100, right: 300, width: 200, top, height, bottom: top + height }) as DOMRect;
  for (const [i, f] of filas().entries()) {
    f.getBoundingClientRect = () => caja(i * 40, 40);
    f.firstElementChild!.getBoundingClientRect = () => caja(i * 40, 40);
    f.parentElement!.getBoundingClientRect = () => caja(0, filas().length * 40);
  }
};
const asa = (titulo: string) => boton(t('pdf.outline.drag'), fila(titulo));
const conElPuntero = (de: HTMLElement, tipo: string, x: number, y: number) =>
  act(
    () =>
      void de.dispatchEvent(
        new PointerEvent(tipo, {
          pointerId: 1,
          pointerType: 'mouse',
          isPrimary: true,
          button: 0,
          clientX: x,
          clientY: y,
          bubbles: true,
          cancelable: true,
        }),
      ),
  );
const alto = (titulo: string, donde: number) => (enFilas().indexOf(titulo) + donde) * 40;
/** Lo coge y lo lleva a esa parte de esa fila, sin soltarlo. */
const llevar = async (titulo: string, a: string, donde: number, deLado = 0) => {
  conCajas();
  const a_ = asa(titulo);
  await conElPuntero(a_, 'pointerdown', 110, alto(titulo, 0.5));
  await conElPuntero(a_, 'pointermove', 110 + deLado, alto(a, donde));
  return a_;
};
const soltar = (a: HTMLElement, x: number, y: number) => conElPuntero(a, 'pointerup', x, y);
/** Dónde dice que caería: la fila, la parte y la sangría de la raya. */
const senal = () => {
  const raya = host.querySelector<HTMLElement>('[data-cae]');
  if (raya)
    return [
      tituloDe(raya.closest('li')!).value,
      raya.dataset.cae,
      raya.style.getPropertyValue('inset-inline-start'),
    ];
  const marco = filas().find((f) => f.firstElementChild!.className.includes('shadow-['));
  return marco ? [tituloDe(marco).value, 'dentro'] : null;
};

test('se arrastra con lo que cuelga de él, y se ve dónde va a caer', async () => {
  await editar();
  // Delante.
  let a = await llevar('Dos', 'Uno', 0.1);
  expect(senal()).toEqual(['Uno', 'antes', '0rem']);
  expect(fila('Dos').className).toContain('opacity-50');
  // Todavía no se ha movido.
  expect(enFilas()[0]).toBe('Uno');
  await soltar(a, 110, alto('Uno', 0.1));
  expect(senal()).toBeNull();
  expect(fila('Dos').className).not.toContain('opacity-50');
  expect(enFilas()).toEqual(['Dos', 'Web', 'Correo', 'Fuera', 'Uno', 'Nada']);
  expect(document.activeElement).toBe(asa('Dos'));

  // Dentro de uno plegado, que se despliega.
  a = await llevar('Nada', 'Uno', 0.5);
  expect(senal()).toEqual(['Uno', 'dentro']);
  await soltar(a, 110, alto('Uno', 0.5));
  expect(enFilas().slice(4)).toEqual(['Uno', 'Uno.a', 'Uno.b', 'Nada']);

  // Detrás del último de una rama: en ella o, yendo a la izquierda, fuera.
  a = await llevar('Web', 'Nada', 0.9);
  expect(senal()).toEqual(['Nada', 'detras', '0.75rem']);
  await conElPuntero(a, 'pointermove', 100, alto('Nada', 0.9));
  expect(senal()).toEqual(['Nada', 'detras', '0rem']);
  await soltar(a, 100, alto('Nada', 0.9));

  const datos = await guardar();
  expect(comoQueda(datos)).toEqual([
    'Dos',
    '.Correo',
    '.Fuera',
    'Uno',
    '.Uno.a',
    '.Uno.b',
    '.Nada',
    'Web',
  ]);
  // Lo que no se toca se conserva: cada uno dice cuál era.
  expect(datos.map((m) => m.era)).toEqual([4, 6, 7, 1, 2, 3, 8, 5]);
  expect(datos.find((m) => m.titulo === 'Dos')!.nombrado).toBe('QQ==');
});

test('no se mete dentro de sí mismo, y Escape, un clic o salirse no mueven nada', async () => {
  await editar();
  const estaban = enFilas();
  const nada = async (a: HTMLElement, x: number, y: number) => {
    expect(senal()).toBeNull();
    await soltar(a, x, y);
    expect(enFilas()).toEqual(estaban);
  };
  await nada(await llevar('Dos', 'Correo', 0.5), 110, alto('Correo', 0.5));
  await nada(await llevar('Dos', 'Uno', 0.1, 400), 510, alto('Uno', 0.1));
  // Apenas se mueve, aunque pase a la fila de al lado: es un clic.
  conCajas();
  await conElPuntero(asa('Dos'), 'pointerdown', 110, alto('Dos', 0) + 1);
  await conElPuntero(asa('Dos'), 'pointermove', 112, alto('Dos', 0) - 1);
  await nada(asa('Dos'), 112, alto('Dos', 0) - 1);

  const a = await llevar('Dos', 'Uno', 0.1);
  expect(senal()).not.toBeNull();
  await act(() => void document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' })));
  await nada(a, 110, alto('Uno', 0.1));
});

test('con las flechas, en el asa, se hace lo mismo que con los botones', async () => {
  await editar();
  const flecha = async (key: string) => {
    const e = new KeyboardEvent('keydown', { key, bubbles: true, cancelable: true });
    asa('Nada').focus();
    await act(() => void asa('Nada').dispatchEvent(e));
    expect(document.activeElement).toBe(asa('Nada'));
    return e.defaultPrevented;
  };
  expect(await flecha('ArrowUp')).toBe(true);
  expect(enFilas()).toEqual(['Uno', 'Nada', 'Dos', 'Web', 'Correo', 'Fuera']);
  expect(await flecha('ArrowRight')).toBe(true);
  expect(enFilas().slice(0, 4)).toEqual(['Uno', 'Uno.a', 'Uno.b', 'Nada']);
  expect(await flecha('ArrowLeft')).toBe(true);
  expect(await flecha('ArrowDown')).toBe(true);
  expect(await flecha('Home')).toBe(false);
  expect(comoQueda(await guardar()).slice(3)).toEqual(['Dos', '.Web', '.Correo', '.Fuera', 'Nada']);
});
