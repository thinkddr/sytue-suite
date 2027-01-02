/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Mirar la foto en el editor: ampliar, recorrer, girar, la lupa, el navegador con sus vistas guardadas,
 * la segunda vista, los píxeles, la copia con más detalle, la información y los visores. Las cuentas tienen sus casos en
 * `lib/mirada.test.ts`; aquí, que cada gesto las use. La mesa mide 800 × 600, y la foto, de 400 × 300,
 * empieza en el centro a su tamaño: de 200 a 600 a lo ancho y de 150 a 450 a lo alto.
 *
 * VISTAS EN ROJO (2026-12-30) quitando, de uno en uno, lo que cada gesto hace.
 */
import { afterAll, beforeAll, beforeEach, expect, test } from 'bun:test';
import { ToastProvider } from '@sytue/ui';
import { motorDePrueba } from '../editor/motorDePrueba.js';
import type { Ayudas } from '../editor/ayudas.js';
import type { Paso, Receta } from '../editor/receta.js';
import { leerAyudas } from '../lib/ayudas.js';
import { ladoPara } from './useDetalle.js';
import { Editor } from './Editor.js';
import {
  arrastrar,
  cajaDeForma,
  calma,
  escribir,
  foto,
  lienzoDePrueba,
  mando,
  pantallaDePrueba,
  pulsar,
  puntero,
  responder,
  t,
  tecla,
} from './enPruebas.js';
import { act } from 'preact/test-utils';

const { servicio, montar } = pantallaDePrueba();
const lienzo = lienzoDePrueba();
const motor = motorDePrueba();

/** happy-dom no coloca nada: aquí se coloca solo la mesa. */
const suelto: { ratonFino: boolean } = { ratonFino: false };
const puestos: (() => void)[] = [];
const enlaMesa = (el: Element): DOMRect | null => {
  const caja = el.closest<HTMLElement>('.shadow-sm.absolute');
  const hueco = document.querySelector(
    'main [class*="container-type:size"] > div, [class*="container-type:size"] > div',
  );
  if (caja && caja.parentElement === hueco && (el === caja || el.tagName === 'CANVAS')) {
    const [w, h, x, y] = [caja.style.width, caja.style.height, caja.style.left, caja.style.top].map(
      (v) => Number.parseFloat(v) / 100,
    ) as [number, number, number, number];
    const g = (Number(caja.dataset.giro ?? 0) * Math.PI) / 180;
    const [c, s] = [Math.abs(Math.cos(g)), Math.abs(Math.sin(g))];
    const [aw, ah] = [w * 400 * c + h * 300 * s, w * 400 * s + h * 300 * c];
    const [cx, cy] = [200 + (x + w / 2) * 400, 150 + (y + h / 2) * 300];
    return new DOMRect(cx - aw / 2, cy - ah / 2, aw, ah);
  }
  // El de la segunda vista mide lo mismo.
  if (el === hueco || el.matches('section [class*="container-type:size"] > div'))
    return new DOMRect(200, 150, 400, 300);
  if (
    el.getAttribute('role') === 'group' &&
    el.getAttribute('aria-label') === t('editor.navigatorHint')
  )
    return new DOMRect(0, 0, 200, 150);
  return new DOMRect(0, 0, 800, 600);
};
beforeAll(() => {
  const pro = Element.prototype;
  const { getBoundingClientRect } = pro;
  const suyo = HTMLElement.prototype;
  const ancho = Object.getOwnPropertyDescriptor(suyo, 'offsetWidth');
  const ventana = window;
  const { getComputedStyle, matchMedia } = ventana;
  pro.getBoundingClientRect = function (this: Element) {
    return enlaMesa(this) ?? new DOMRect(0, 0, 0, 0);
  };
  Object.defineProperty(suyo, 'offsetWidth', {
    configurable: true,
    get(this: HTMLElement) {
      return this.getBoundingClientRect().width;
    },
  });
  const conEstilo = ((el: Element, p?: string) => {
    const caja = el.closest<HTMLElement>('[data-giro]');
    if (!caja) return getComputedStyle.call(window, el, p);
    const [w, h] = [caja.style.width, caja.style.height].map((v) => Number.parseFloat(v) / 100);
    return { width: `${w! * 400}px`, height: `${h! * 300}px` } as CSSStyleDeclaration;
  }) as typeof window.getComputedStyle;
  globalThis.getComputedStyle = conEstilo;
  window.matchMedia = ((q: string) =>
    q === '(pointer: fine)'
      ? { matches: suelto.ratonFino }
      : matchMedia.call(window, q)) as typeof window.matchMedia;
  puestos.push(() => {
    pro.getBoundingClientRect = getBoundingClientRect;
    if (ancho) Object.defineProperty(suyo, 'offsetWidth', ancho);
    ventana.matchMedia = matchMedia;
    if (typeof document !== 'undefined') globalThis.getComputedStyle = getComputedStyle;
  });
});
afterAll(() => puestos.forEach((f) => f()));
beforeEach(() => {
  suelto.ratonFino = false;
});

const CLAVE = 'sytue.fotos.ayudas.u1';
const prefs = () => leerAyudas(localStorage.getItem(CLAVE));

const editor = async (
  pasos: readonly Paso[] = [],
  ayudas?: Ayudas,
  suya: Partial<ReturnType<typeof foto>> = {},
) => {
  servicio.contesta = (_, ruta) => {
    if (ruta.endsWith('/recipe')) {
      return {
        recipe: { version: 1, pasos, ...(ayudas ? { ayudas } : {}) },
        fingerprint: 'h',
      };
    }
    if (ruta.endsWith('/assets/f1')) return foto('f1', suya);
    return {};
  };
  await montar(
    <ToastProvider>
      <Editor locale="es" id="f1" persona="u1" />
    </ToastProvider>,
  );
  await calma(30);
};
const guardada = async (): Promise<Receta> => {
  await pulsar(t('editor.save'));
  return (servicio.pedidos.findLast((p) => p.metodo === 'PUT')!.cuerpo as { recipe: Receta })
    .recipe;
};
const caja = () => document.querySelector('canvas')!.parentElement!;
const escenario = () => caja().closest<HTMLElement>('.bg-bg-subtle')!;
/** Lo que se ve de la foto: su aumento, su centro en la mesa y su giro. */
const mirada = () => {
  const { width, left, top } = caja().style;
  const [w, x, y] = [width, left, top].map((v) => Number.parseFloat(v) / 100) as [
    number,
    number,
    number,
  ];
  const cerca = (n: number) => Math.round(n * 100) / 100 + 0;
  return [
    cerca(w),
    cerca((x + w / 2) * 400 + 200),
    cerca((y + w / 2) * 300 + 150),
    Number(caja().dataset.giro ?? 0),
  ];
};
const DE_ENTRADA = [1, 400, 300, 0];
const rueda = async (dy: number, x: number, y: number, mas: WheelEventInit = {}) => {
  const e = new WheelEvent('wheel', {
    deltaY: dy,
    clientX: x,
    clientY: y,
    bubbles: true,
    cancelable: true,
    ...mas,
  });
  // happy-dom no las pasa por el constructor.
  for (const [k, v] of Object.entries({ clientX: x, clientY: y, ...mas }))
    if ((e as unknown as Record<string, unknown>)[k] !== v)
      Object.defineProperty(e, k, { value: v });
  void act(() => void escenario().dispatchEvent(e));
  await calma();
};
const elPorCiento = () => mando(new RegExp(`^${t('editor.zoom')}: `)).textContent!.trim();
const elegir = async (rotulo: string) => {
  await pulsar(new RegExp(`^${t('editor.zoom')}: `));
  const suya = [...document.querySelectorAll<HTMLElement>('[role^="menuitem"]')].find(
    (x) => x.textContent?.trim() === rotulo,
  );
  if (!suya) throw new Error(`no está «${rotulo}» en el menú`);
  await pulsar(suya);
  expect(document.querySelectorAll('[role="menu"]')).toHaveLength(0);
};

test('la rueda amplía donde se señala, con Alt gira, y se vuelve a ver entera', async () => {
  await editor();
  expect(mirada()).toEqual(DE_ENTRADA);
  expect(elPorCiento()).toBe('100 %');
  await rueda(-400 * Math.log(4), 500, 300);
  // Lo que había a cien píxeles del centro sigue ahí.
  expect(mirada()).toEqual([4, 100, 300, 0]);
  expect(elPorCiento()).toBe('400 %');
  await rueda(600, 400, 300, { altKey: true });
  expect(mirada()[3]).toBe(30);
  await tecla('0', { ctrlKey: true, code: 'Digit0' });
  // Girada, también cabe entera.
  const [z, ...resto] = mirada();
  expect(resto).toEqual([400, 300, 30]);
  expect(z).toBe(1);
  await elegir(t('editor.straightenView'));
  expect(mirada()).toEqual(DE_ENTRADA);
});

test('con el teclado y con el menú', async () => {
  await editor();
  await tecla('+');
  await tecla('=');
  expect(mirada()[0]).toBe(2.25);
  await tecla('-');
  expect(mirada()[0]).toBe(1.5);
  await tecla('.');
  await tecla('.');
  await tecla(',');
  expect(mirada()[3]).toBe(15);
  await tecla('0', { ctrlKey: true, altKey: true, code: 'Digit0' });
  expect(mirada()[0]).toBe(1);
  await elegir('800 %');
  expect(elPorCiento()).toBe('800 %');
  await elegir(t('viewer.zoomOut'));
  expect(mirada()).toEqual([1, 400, 300, 15]);
  // La foto se imprime a 300 píxeles por pulgada, y la pantalla tiene 96.
  await elegir(t('editor.printSize'));
  expect(mirada()[0]).toBe(0.32);
  await pulsar(t('compare.zoomIn'));
  expect(mirada()[0]).toBe(0.48);
  await pulsar(t('compare.zoomOut'));
  expect(mirada()[0]).toBe(0.32);
});

test('se recorre arrastrando, con el botón del medio y con la barra espaciadora', async () => {
  await editor();
  await elegir('400 %');
  await arrastrar([400, 300], [450, 280], caja());
  expect(mirada()).toEqual([4, 450, 280, 0]);
  // Con otra herramienta arrastrar es suyo; con el botón del medio, no.
  await tecla('m');
  // happy-dom da por visto el foco que deja el ratón en un botón.
  (document.activeElement as HTMLElement | null)?.blur();
  await arrastrar([400, 300], [390, 320], caja(), undefined, [{ button: 1 }]);
  expect(mirada()).toEqual([4, 440, 300, 0]);
  await tecla(' ', { code: 'Space' });
  await arrastrar([400, 300], [360, 300], caja());
  expect(mirada()).toEqual([4, 400, 300, 0]);
  void act(
    () =>
      void document.body.dispatchEvent(
        new KeyboardEvent('keyup', { code: 'Space', bubbles: true }),
      ),
  );
  // Sin la barra, marca.
  await arrastrar([360, 260], [440, 340], caja());
  expect(mirada()).toEqual([4, 400, 300, 0]);
  expect(mando(t('editor.save'))).toHaveProperty('disabled', true);
});

test('con dos dedos se amplía y se lleva, y el que queda no hace nada', async () => {
  for (const tecla_ of ['v', 'b', 'z']) {
    // oxlint-disable-next-line no-await-in-loop -- son tres editores, uno detrás de otro.
    await conDosDedos(tecla_);
  }
});
const conDosDedos = async (herramienta: string) => {
  await editor();
  await elegir('400 %'); // se sale de la mesa, y un dedo la recorre
  await tecla(herramienta);
  const dedo = (tipo: string, pointerId: number, x: number, y: number) =>
    puntero(tipo, x, y, caja(), { pointerType: 'touch', pointerId, isPrimary: pointerId === 1 });
  dedo('pointerdown', 1, 350, 300);
  dedo('pointermove', 1, 360, 300);
  dedo('pointermove', 1, 350, 300);
  expect(mirada()).toEqual([4, 400, 300, 0]);
  dedo('pointerdown', 2, 450, 300);
  dedo('pointermove', 1, 300, 300);
  dedo('pointermove', 2, 500, 300);
  expect(mirada()).toEqual([8, 400, 300, 0]);
  dedo('pointermove', 1, 320, 310);
  dedo('pointermove', 2, 520, 310);
  expect(mirada()).toEqual([8, 420, 310, 0]);
  dedo('pointerup', 2, 520, 310);
  dedo('pointermove', 1, 400, 300);
  expect(mirada()).toEqual([8, 420, 310, 0]);
  // Con tres, y al levantar uno, los otros no pegan un salto.
  dedo('pointerdown', 2, 450, 300);
  dedo('pointerdown', 4, 700, 500);
  dedo('pointermove', 1, 410, 300);
  dedo('pointerup', 4, 700, 500);
  dedo('pointermove', 1, 400, 300);
  expect(mirada()).toEqual([8, 420, 310, 0]);
  dedo('pointerdown', 4, 700, 500);
  dedo('pointerup', 1, 400, 300);
  dedo('pointermove', 2, 455, 300);
  expect(mirada()).toEqual([8, 420, 310, 0]);
  dedo('pointerup', 4, 700, 500);
  dedo('pointerup', 2, 455, 300);
  await calma();
  expect(mando(t('editor.save'))).toHaveProperty('disabled', true);
};

test('la lupa: un toque acerca, con Alt aleja, de lado va poco a poco y con Mayús se marca', async () => {
  await editor();
  await tecla('z');
  puntero('pointerdown', 500, 300, caja());
  puntero('pointerup', 500, 300, caja());
  await calma();
  expect(mirada()).toEqual([2, 400, 300, 0]);
  await rueda(-400 * Math.log(2), 400, 300);
  puntero('pointerdown', 450, 300, caja());
  puntero('pointerup', 450, 300, caja(), { altKey: true });
  await calma();
  expect(mirada()[0]).toBe(2);
  await arrastrar([400, 300], [400 + 150 * Math.log(2), 300], caja());
  expect(mirada()).toEqual([4, 400, 300, 0]);
  await tecla('0', { ctrlKey: true, code: 'Digit0' });
  // De 100 × 75 en la mesa: ocho veces.
  await arrastrar([300, 200], [400, 275], caja(), undefined, [
    { shiftKey: true },
    { shiftKey: true },
  ]);
  expect(mirada()).toEqual([8, 800, 800, 0]);
  expect(document.querySelector('.border-primary.pointer-events-none')).toBeNull();
});

test('girada, lo que se dibuja cae donde se señala, y al recortar se endereza', async () => {
  await editor();
  for (let i = 0; i < 6; i++) await tecla('.');
  expect(mirada()).toEqual([1, 400, 300, 90]);
  await tecla('u');
  // A la derecha del todo está lo de arriba, y abajo, lo de la derecha.
  await arrastrar([475, 200], [325, 400], caja());
  await tecla('v');
  await pulsar(mando(new RegExp(`^${t('editor.crop')}`)));
  expect(mirada()[3]).toBe(0);
  // Girada no se podría llevar de lado: cabe.
  await rueda(-400 * Math.log(2.5), 500, 300);
  expect(mirada()).toEqual([2.5, 250, 300, 0]);
  await tecla('Escape');
  expect(mirada()[3]).toBe(90);
  const suya = Object.values(cajaDeForma((await guardada()).pasos[0]!.params));
  expect(suya.map((v) => Math.round(v * 1000) / 1000)).toEqual([0.25, 0.25, 0.5, 0.5]);
});

test('acercarse a la capa elegida', async () => {
  await editor();
  await tecla('u');
  await arrastrar([300, 225], [400, 300], caja());
  await elegir(t('editor.zoomToLayer'));
  // De 100 × 75 en la mesa: ocho veces, y algo de aire.
  expect(mirada()).toEqual([7.2, 760, 570, 0]);
});

test('el navegador dice dónde se está y lleva a otro lado, y sus vistas van con la foto', async () => {
  await editor();
  await elegir(t('editor.navigator'));
  expect(prefs().navegador).toBe(true);
  const mapa = document.querySelector<HTMLElement>(`[aria-label="${t('editor.navigatorHint')}"]`)!;
  await elegir('800 %');
  // Fuera de lo que se ve, va allí.
  puntero('pointerdown', 50, 75, mapa);
  puntero('pointerup', 50, 75, mapa);
  await calma();
  expect(mirada()).toEqual([8, 1200, 300, 0]);
  await arrastrar([53, 78], [63, 78], mapa);
  expect(mirada()).toEqual([8, 1040, 300, 0]);
  await tecla('ArrowDown', {}, mapa);
  expect(mirada()).toEqual([8, 1040, 240, 0]);
  await escribir(
    [...document.querySelectorAll('label')]
      .find((l) => l.textContent?.trim() === t('editor.viewRotation'))!
      .parentElement!.querySelector('input'),
    '45',
  );
  expect(mirada()[3]).toBe(45);
  const [z, x, y, giro] = mirada();
  await pulsar(t('editor.saveView'));
  await responder('  Cumbre ', t('editor.save'));
  await tecla('0', { ctrlKey: true, code: 'Digit0' });
  await pulsar(t('editor.saveView'));
  await responder('Entera', t('editor.save'));
  await pulsar('Cumbre');
  const ahora = mirada();
  expect([ahora[0], ahora[3]]).toEqual([z, giro]);
  expect(Math.abs(ahora[1]! - x!) + Math.abs(ahora[2]! - y!)).toBeLessThan(2);
  await pulsar(t('editor.nextView'));
  expect(mirada().slice(1, 3)).toEqual([400, 300]);
  await pulsar(t('editor.nextView'));
  expect(mirada()[0]).toBe(z);
  await pulsar(t('editor.previousView'));
  expect(mirada().slice(1, 3)).toEqual([400, 300]);
  await pulsar(t('editor.renameNamed', { name: 'Entera' }));
  await responder('Todo', t('editor.save'));
  await pulsar(t('editor.removeNamed', { name: 'Cumbre' }));
  const { vistas } = (await guardada()).ayudas!;
  expect(vistas!.map((v) => v.nombre)).toEqual(['Todo']);
  expect(vistas![0]!.params).toMatchObject({ x: 0.5, y: 0.5, giro: 45 });
  await pulsar(mando(t('viewer.close')));
  expect(prefs().navegador).toBe(false);
});

test('la segunda vista tiene su propio zoom', async () => {
  await editor();
  await elegir(t('editor.secondView'));
  const suya = document.querySelector<HTMLElement>(
    `section[aria-label="${t('editor.secondView')}"]`,
  )!;
  const acercar = [...suya.querySelectorAll('button')].find(
    (b) => b.getAttribute('aria-label') === t('compare.zoomIn'),
  )!;
  await pulsar(acercar);
  expect(mirada()).toEqual(DE_ENTRADA);
  expect(suya.textContent).not.toContain('100 %');
  await pulsar(suya.querySelector<HTMLElement>(`[aria-label="${t('viewer.close')}"]`));
  expect(document.querySelectorAll(`section[aria-label="${t('editor.secondView')}"]`)).toHaveLength(
    0,
  );
});

test('de muy cerca se ven los píxeles, si se quiere', async () => {
  await editor();
  const rayas = () => document.querySelectorAll('[data-pixeles]').length;
  expect(rayas()).toBe(0);
  await elegir('800 %');
  expect(rayas()).toBe(1);
  await pulsar(t('editor.aids'));
  await pulsar(
    [...document.querySelectorAll<HTMLElement>('[role="menuitemcheckbox"]')].find(
      (x) => x.textContent?.trim() === t('editor.pixelGrid'),
    ),
  );
  expect([rayas(), prefs().ver.pixeles]).toEqual([0, false]);
});

test('de cerca llega la copia con más detalle, y solo con ratón', async () => {
  const grandes = () => servicio.pedidos.filter((p) => p.ruta.includes('/variants/grande')).length;
  await editor([], undefined, { width: 4000, height: 3000 });
  await elegir('100 %');
  await calma(500);
  expect(grandes()).toBe(0);
  suelto.ratonFino = true;
  await tecla('0', { ctrlKey: true, code: 'Digit0' });
  await elegir('100 %');
  await calma(500);
  expect(grandes()).toBe(1);
  // No se vuelve a pedir por moverse, ni por acercarse un poco más.
  await arrastrar([400, 300], [450, 280], caja());
  await rueda(-40, 400, 300);
  await calma(500);
  expect(grandes()).toBe(1);
});

test('la segunda vista también trae la que le falta', async () => {
  const grandes = () => servicio.pedidos.filter((p) => p.ruta.includes('/variants/grande')).length;
  await editor([], undefined, { width: 4000, height: 3000 });
  suelto.ratonFino = true;
  await elegir(t('editor.secondView'));
  await calma(500);
  expect(grandes()).toBe(0);
  const acercar = [
    ...document.querySelectorAll<HTMLElement>(
      `section[aria-label="${t('editor.secondView')}"] button`,
    ),
  ].find((b) => b.getAttribute('aria-label') === t('compare.zoomIn'))!;
  for (let i = 0; i < 6; i++) await pulsar(acercar);
  await calma(500);
  expect(grandes()).toBe(1);
  expect(mirada()).toEqual(DE_ENTRADA);
});

test('qué copia hace falta', () => {
  const foto = [6000, 4000] as const;
  expect(ladoPara(2300, 2048, foto, true)).toBe(2048);
  expect(ladoPara(2400, 2048, foto, true)).toBe(3200);
  expect(ladoPara(4000, 2048, foto, true)).toBe(6000);
  // Sin memoria, o sin poder con ella, lo más es la grande.
  expect(ladoPara(4000, 2048, foto, false)).toBe(3200);
  expect(ladoPara(9000, 2048, [9000, 3000], true)).toBe(3200);
  expect(ladoPara(9000, 2048, [8000, 6000], true)).toBe(3200);
  // Una foto pequeña ya está entera.
  expect(ladoPara(9000, 1200, [1200, 800], true)).toBe(1200);
  expect(ladoPara(9000, 2048, [2500, 800], true)).toBe(2500);
});

const tarjeta = () =>
  document.querySelector<HTMLElement>(`section[aria-label="${t('viewer.info')}"]`);
/** Lo que dice de un color: cómo es y dónde está. */
const dicho = (nombre: string) => {
  const suyo = tarjeta()!.querySelector<HTMLElement>(`[role="group"][aria-label="${nombre}"]`)!;
  return [...suyo.children].slice(1).map((x) => x.textContent);
};
const enLaLista = async (rotulo: string, valor: string) => {
  const s = [...document.querySelectorAll('select')].find(
    (x) =>
      (x.getAttribute('aria-label') ??
        document.querySelector(`label[for="${x.id}"]`)?.textContent) === rotulo,
  );
  if (!s) throw new Error(`no hay lista «${rotulo}»`);
  void act(() => {
    s.value = valor;
    s.dispatchEvent(new Event('change', { bubbles: true }));
  });
  await calma(40);
};
const PUNTERO = t('editor.samplePointer');
const muestra = (n: number) => t('editor.sampleN', { n });

test('la información dice el color de debajo del puntero, dónde está y cuánto se ha andado', async () => {
  lienzo.grises = [51];
  const leidos: unknown[] = [];
  lienzo.alDibujar = (...de) => {
    if (de.length === 9) leidos.push(de.slice(1));
  };
  await editor([], { params: { origenx: 0.25 } });
  await elegir(t('viewer.info'));
  expect(prefs().informacion).toBe(true);
  expect(dicho(PUNTERO)).toEqual(['—', '—']);
  const foto = document.querySelector('canvas')!;
  [foto.width, foto.height] = [40, 30];
  puntero('pointermove', 500, 225, foto);
  await calma();
  // Un píxel de lo que se ve, el de ahí; y las cifras cuentan desde el cero de las reglas.
  expect(leidos.at(-1)).toEqual([30, 7, 1, 1, 0, 0, 1, 1]);
  expect(dicho(PUNTERO)).toEqual(['R 51 · G 51 · B 51', 'X 200 px · Y 75 px']);
  await enLaLista(t('editor.sampleFormat', { name: PUNTERO }), '1');
  expect(dicho(PUNTERO)[0]).toBe('R 20 % · G 20 % · B 20 %');
  expect(prefs().modelo).toBe(1);
  // Fuera de la foto no hay color, pero sí un sitio.
  puntero('pointermove', 700, 225, foto);
  await calma();
  expect(dicho(PUNTERO)).toEqual(['—', 'X 400 px · Y 75 px']);
  const andado = () => tarjeta()!.querySelector('p')?.textContent;
  expect(andado()).toBeUndefined();
  puntero('pointerdown', 300, 200, foto);
  puntero('pointermove', 330, 160, foto);
  await calma();
  expect(andado()).toBe(`${t('editor.infoDragged')}: ↔ 30 px · ↕ 40 px⤢ 50 px · 53,1°`);
  puntero('pointerup', 330, 160, foto);
  await calma();
  expect(andado()).toBeUndefined();
  // Encima de una tarjeta no se está en la foto.
  puntero('pointermove', 330, 160, tarjeta()!);
  await calma();
  expect(dicho(PUNTERO)).toEqual(['—', '—']);
  const datos = [...tarjeta()!.querySelectorAll('dd')].map((x) => x.textContent);
  expect(datos).toEqual([
    '400 × 300 px · 0,1 MP',
    '300',
    expect.stringMatching(/^\d+ B$/),
    t('editor.infoFormat'),
  ]);
});

test('las muestras de color van con la foto: se ponen, se llevan, se dicen y se quitan', async () => {
  lienzo.grises = [10, 20, 30];
  await editor();
  const poner = () => mando(t('editor.addSample'));
  const marcas = () =>
    [...caja().querySelectorAll<HTMLElement>(':scope > button')].map((x) => [
      Math.round(Number.parseFloat(x.style.left) * 1e4) / 1e4,
      Math.round(Number.parseFloat(x.style.top) * 1e4) / 1e4,
    ]);
  await elegir(t('viewer.info'));
  // Donde se está mirando, y dichas como se dice el puntero.
  await enLaLista(t('editor.sampleFormat', { name: PUNTERO }), '2');
  await rueda(-400 * Math.log(4), 500, 300);
  await pulsar(poner());
  expect(marcas()).toEqual([[68.75, 50]]);
  await pulsar(poner());
  const foto = document.querySelector('canvas')!;
  [foto.width, foto.height] = [40, 30];
  puntero('pointermove', 400, 300, foto);
  await calma();
  expect([dicho(muestra(1))[0], dicho(muestra(2))[0]]).toEqual(['#141414', '#1E1E1E']);
  const marca = (n: number) => caja().querySelector<HTMLElement>(`[aria-label="${muestra(n)}"]`)!;
  await arrastrar([400, 300], [600, 360], marca(2), () => {
    expect(marcas()).toEqual([
      [68.75, 50],
      [81.25, 55],
    ]);
  });
  await tecla('ArrowRight', {}, marca(1));
  await tecla('ArrowDown', { shiftKey: true }, marca(1));
  await enLaLista(t('editor.sampleFormat', { name: muestra(2) }), '4');
  expect((await guardada()).ayudas!.muestras).toEqual([
    { params: { x: 0.69, y: 0.533333, modelo: 2 } },
    { params: { x: 0.8125, y: 0.55, modelo: 4 } },
  ]);
  // No pasan del borde, y las dos pulsaciones se deshacen de una vez.
  for (let i = 0; i < 17; i += 1) await tecla('ArrowUp', { shiftKey: true }, marca(1));
  expect(marcas()[0]![1]).toBe(0);
  await pulsar(t('editor.undo'));
  expect(marcas()[0]).toEqual([69, 53.3333]);
  // Con otra herramienta se ven, pero no estorban.
  await tecla('u');
  expect(marca(1).tabIndex).toBe(-1);
  await tecla('v');
  await tecla('Delete', {}, marca(1));
  expect(marcas()).toEqual([[81.25, 55]]);
  await pulsar(
    tarjeta()!.querySelector<HTMLElement>(
      `[aria-label="${t('editor.removeNamed', { name: muestra(1) })}"]`,
    ),
  );
  expect(marcas()).toEqual([]);
  expect((await guardada()).ayudas).toBeUndefined();
  for (let i = 0; i < 16; i += 1) await pulsar(poner());
  expect(poner().hasAttribute('disabled')).toBe(true);
  // Cerrada la tarjeta, la foto se queda limpia.
  await pulsar(tarjeta()!.querySelector<HTMLElement>(`[aria-label="${t('viewer.close')}"]`));
  expect(marcas()).toEqual([]);
});

test('los visores los dibuja el núcleo, de todo, de una capa o de lo seleccionado', async () => {
  lienzo.grises = [0, 0, 128, 255];
  await editor([
    { tipo: 'exposicion', params: { valor: 0.5 } },
    { tipo: 'temperatura', params: { valor: 0.5, opacidad: 0.5 } },
  ]);
  const visores = () => motor.pedidos.filter((p) => p.operation === 'photos.visor');
  const pasos = () =>
    (JSON.parse(new TextDecoder().decode(visores().at(-1)!.receta as Uint8Array)) as Receta).pasos;
  await pulsar(t('editor.histogram'));
  await calma(40);
  expect(visores()).toHaveLength(0);
  const curvas = () => document.querySelectorAll('svg path[d^="M0 64V"]').length;
  expect(curvas()).toBe(1);
  await enLaLista(t('editor.channel'), 'todos');
  expect(curvas()).toBe(3);
  await pulsar(t('editor.stats'));
  const cifras = () => [...document.querySelectorAll('aside dd')].map((x) => x.textContent);
  expect(cifras()).toEqual(['109', '112,1', '0', '0–255', '4', '0', '50 %']);
  await enLaLista(t('editor.scope'), 'desfile');
  expect(visores().at(-1)).toMatchObject({ cual: 'desfile', ganancia: 1, lado: 512 });
  expect(pasos()).toHaveLength(2);
  expect(cifras()).toEqual([]);
  await escribir(document.querySelector('#editor-ganancia'), '2.5');
  await calma(40);
  expect(visores().at(-1)).toMatchObject({ cual: 'desfile', ganancia: 2.5 });
  // Las frecuencias se miran sin reducir la foto, y todo, si se pide.
  await enLaLista(t('editor.scope'), 'densidad');
  expect(visores().at(-1)!.lado).toBe(0);
  await enLaLista(t('editor.scope'), 'vector');
  expect(visores().at(-1)!.lado).toBe(512);
  await pulsar(t('editor.scopeDetail'));
  await calma(40);
  expect(visores().at(-1)!.lado).toBe(0);
  expect(visores().at(-1)!.coge).toBeUndefined();
  await tecla('a', { ctrlKey: true });
  await calma(60);
  await pulsar(t('editor.tabAdjustments'));
  await pulsar(t('editor.scopeSelection'));
  await calma(60);
  const { coge, anchocoge } = visores().at(-1)! as unknown as {
    coge: Uint8Array;
    anchocoge: number;
  };
  expect(coge.length % anchocoge).toBe(0);
  // Sigue como estaba al volver de otra pestaña.
  await tecla('u');
  await arrastrar([300, 225], [400, 300], caja());
  await pulsar(t('editor.tabAdjustments'));
  await calma(40);
  expect(visores().at(-1)).toMatchObject({ cual: 'vector', ganancia: 2.5 });
  const seVen = () =>
    pasos()
      .filter((p) => !p.oculto)
      .map((p) => p.tipo);
  expect(seVen()).toEqual(['exposicion', 'temperatura', 'trazado']);
  await pulsar(t('editor.scopeLayer'));
  await calma(40);
  // La foto se borra debajo: solo cuenta lo que pone la capa.
  expect(seVen()).toEqual(['exposicion', 'relleno', 'trazado']);
});
