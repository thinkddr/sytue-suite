/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los objetos de la página: cuál se elige con un clic, con un marco y con el teclado, y lo que
 * deja hacer la barra según lo que sean.
 */
import { expect, test } from 'bun:test';
import { act } from 'preact/test-utils';
import { capaDePrueba } from '../../test/capa-de-objetos';
import type { Pagina } from './api';
import type { ObjetoDePagina } from './objetosDePagina';
import { ObjetosEnPagina } from './ObjetosEnPagina';

const objeto = (id: string, rect: number[], mas: Partial<ObjetoDePagina>): ObjetoDePagina =>
  ({ id, pagina: 1, rect, tipo: 'forma', ...mas }) as ObjetoDePagina;
// De abajo arriba. En la pantalla, la `y` es 300 menos la del PDF.
const c = capaDePrueba(
  ObjetosEnPagina,
  { numero: 2, ancho: 200, alto: 300, rotacion: 0, caja: [0, 0, 200, 300] } as Pagina,
  [
    objeto('fondo', [0, 0, 200, 300], { relleno: '#ffffff' }),
    objeto('cuadro', [20, 160, 120, 280], { trazo: '#000000', grosor: 1 }), // x 20–120, y 20–140
    objeto('celda', [30, 200, 60, 230], { relleno: '#ff0000' }), // x 30–60, y 70–100
    objeto('raya', [20, 119.8, 180, 120.2], { trazo: '#0000ff', grosor: 0.4 }), // y 180
    objeto('degradado', [20, 20, 60, 60], { tipo: 'degradado' }), // x 20–60, y 240–280
    objeto('fija', [80, 20, 120, 60], { relleno: '#00ff00', fija: true }), // x 80–120, y 240–280
    { id: 'foto', pagina: 1, rect: [140, 20, 180, 60], ancho: 4, alto: 4 }, // x 140–180, y 240–280
    { id: 'foto2', pagina: 1, rect: [140, 220, 180, 260], ancho: 4, alto: 4 }, // y 40–80
  ],
);
const { el, hay, con, tecla, boton, campo, tiradores } = c;
const hoja = () => el('[data-objetos-en-pagina]');
const DEDO = { pointerType: 'touch' };
const pulsar = (x: number, y: number, mas: PointerEventInit = {}): string[] => {
  c.puntero(hoja(), 'down', x, y, mas);
  c.puntero(hoja(), 'up', x, y, mas);
  c.pintar();
  return [...(c.elegidos?.ids ?? [])];
};
const llevar = (
  [x, y]: [number, number],
  [xx, yy]: [number, number],
  mas: PointerEventInit = {},
  en: () => Element = hoja,
): void => {
  c.puntero(en(), 'down', x, y, mas);
  c.pintar();
  c.puntero(hoja(), 'move', xx, yy, mas);
  c.puntero(hoja(), 'up', xx, yy, mas);
};
const nodos = () =>
  [...c.host.querySelectorAll('[data-objeto]')].map((e) => e.getAttribute('aria-label'));
const nodo = (nombre: string) => el(`[data-objeto][aria-label="${nombre}"]`);

test('un clic elige el más pequeño de los que hay debajo, y una raya desde al lado', () => {
  c.pintar();
  expect(pulsar(45, 85)).toEqual(['celda']);
  expect(pulsar(100, 50)).toEqual(['cuadro']);
  expect(pulsar(100, 183)).toEqual(['raya']);
  expect(pulsar(100, 186)).toEqual(['fondo']);
  // Con el dedo, desde más lejos.
  expect(pulsar(100, 190, DEDO)).toEqual(['raya']);
  expect(c.cambios).toHaveLength(0);
});

test('un clic en lo vacío suelta lo elegido; con Mayús se suma o se quita', () => {
  c.suyos = c.suyos.slice(1); // sin fondo
  c.pintar();
  expect(pulsar(45, 85)).toEqual(['celda']);
  expect(pulsar(45, 260, { shiftKey: true })).toEqual(['celda', 'degradado']);
  expect(pulsar(150, 85, { shiftKey: true })).toEqual(['celda', 'degradado']);
  expect(pulsar(45, 85, { shiftKey: true })).toEqual(['degradado']);
  expect(pulsar(150, 85)).toEqual([]);
});

test('arrastrar en lo vacío elige lo que queda entero dentro, y con Mayús lo suma', () => {
  c.pintar();
  llevar([130, 230], [10, 290]); // sobre el fondo, que no se mueve
  expect([c.elegidos?.ids, c.cambios.length]).toEqual([['degradado', 'fija'], 0]);
  c.pintar();
  // También hacia arriba, y empezando encima de un objeto.
  llevar([65, 105], [25, 65], { shiftKey: true });
  expect(c.elegidos?.ids).toEqual(['degradado', 'fija', 'celda']);
  c.pintar();
  llevar([130, 230], [10, 290], { shiftKey: true }); // los que ya lo estaban
  expect(c.elegidos?.ids).toEqual(['degradado', 'fija', 'celda']);
  c.pintar();
  llevar([130, 230], [10, 270]); // ninguno entero
  expect(c.elegidos).toBeNull();
  // El marco se ve mientras se arrastra.
  c.puntero(hoja(), 'down', 130, 230);
  c.puntero(hoja(), 'move', 100, 250);
  expect(['x', 'y', 'width', 'height'].map((k) => el('[data-marco]').getAttribute(k))).toEqual([
    '100',
    '230',
    '30',
    '20',
  ]);
  c.puntero(hoja(), 'cancel', 100, 250);
  expect([hay('[data-marco]'), c.elegidos]).toEqual([false, null]);
});

test('arrastrar desde un objeto lo mueve, y desde uno de los elegidos, todos', async () => {
  c.pintar();
  llevar([45, 85], [55, 80]);
  expect(c.cambios).toEqual([{ ids: ['celda'], cambio: { rect: [40, 205, 70, 235] } }]);
  await act(async () => void (await c.sale));
  con('celda', 'degradado');
  llevar([45, 260], [50, 260]);
  expect(c.cambios[1]).toEqual({
    ids: ['celda', 'degradado'],
    cambio: { rect: [25, 20, 65, 230] },
  });
  await act(async () => void (await c.sale));
  // De lo elegido aunque haya algo más pequeño encima; si no se arrastra, se elige eso.
  con('cuadro');
  llevar([45, 85], [55, 85]);
  expect(c.cambios[2]!.ids).toEqual(['cuadro']);
  await act(async () => void (await c.sale));
  con('cuadro');
  expect(pulsar(45, 85)).toEqual(['celda']);
  expect(c.cambios).toHaveLength(3);
});

test('lo que se arrastra cae en las guías: entero, por un borde, y de un tirador, por él', async () => {
  con('celda'); // x 30–60
  c.guias = [72];
  llevar([45, 85], [55, 85]); // el borde derecho, a dos de la guía
  expect(c.cambios[0]!.cambio).toEqual({ rect: [42, 200, 72, 230] });
  await act(async () => void (await c.sale));
  con('cuadro'); // x 20–120
  // El de la derecha solo mira el suyo: el otro lado se queda a dos de la guía.
  c.guias = [22, 132];
  llevar([120, 85], [130, 85], {}, () => el('[data-tirador="5"]'));
  expect(c.cambios[1]!.cambio).toEqual({ rect: [20, 160, 132, 280] });
});

test('desde lo elegido con Mayús se empieza un marco', () => {
  con('celda');
  llevar([45, 85], [55, 95], { shiftKey: true });
  expect([c.elegidos?.ids, c.cambios.length]).toEqual([['celda'], 0]);
});

test('lo movido con las flechas se guarda antes de elegir otro', () => {
  con('celda');
  tecla(nodo('Forma 3'), 'ArrowRight', { shiftKey: true });
  expect(pulsar(45, 260)).toEqual(['celda']);
  expect(c.cambios).toEqual([{ ids: ['celda'], cambio: { rect: [40, 200, 70, 230] } }]);
});

test('el fondo se elige y se estira, pero desde él se empieza un marco', () => {
  con('fondo');
  llevar([150, 85], [160, 95]);
  expect(c.cambios).toHaveLength(0);
  con('fondo');
  expect(hay('[data-se-arrastra]')).toBe(false);
  tecla(nodo('Forma 1'), 'ArrowRight'); // no hay adónde
  c.quitar();
  expect(c.cambios).toHaveLength(0);
  con('fondo');
  tecla(nodo('Forma 1'), 'ArrowLeft', { ctrlKey: true, shiftKey: true });
  c.quitar();
  expect(c.cambios[0]!.cambio.rect![2]).toBeCloseTo(190);
});

test('con el dedo, tocar elige y solo se arrastra lo ya elegido', () => {
  c.pintar();
  llevar([45, 85], [55, 80], DEDO); // aún puede ser desplazar el documento
  c.puntero(hoja(), 'cancel', 55, 80, DEDO);
  expect(c.cambios).toHaveLength(0);
  con();
  c.puntero(hoja(), 'down', 45, 85, DEDO);
  c.puntero(hoja(), 'cancel', 45, 80, DEDO);
  c.puntero(hoja(), 'up', 45, 80, DEDO);
  expect(c.elegidos).toBeNull();
  expect(pulsar(45, 85, DEDO)).toEqual(['celda']);
  const tocado = () => {
    const e = new Event('touchmove', { bubbles: true, cancelable: true });
    hoja().dispatchEvent(e);
    return e.defaultPrevented;
  };
  expect(tocado()).toBe(false);
  c.puntero(el('[data-se-arrastra]'), 'down', 45, 85, DEDO);
  expect(tocado()).toBe(true); // o el navegador desplazaría el documento
  c.puntero(hoja(), 'move', 55, 80, DEDO);
  c.puntero(hoja(), 'up', 55, 80, DEDO);
  expect(tocado()).toBe(false);
  expect(c.cambios).toEqual([{ ids: ['celda'], cambio: { rect: [40, 205, 70, 235] } }]);
});

test('con el ratón se ve cuál se elegiría, y nada más', () => {
  c.pintar();
  const seElegiria = () => el('[data-se-elegiria]')?.getAttribute('width') ?? null;
  expect(hoja().querySelectorAll('rect')).toHaveLength(0);
  c.puntero(hoja(), 'move', 45, 85);
  expect(seElegiria()).toBe('30');
  c.puntero(hoja(), 'move', 45, 85, DEDO);
  c.puntero(hoja(), 'move', 100, 50);
  expect(seElegiria()).toBe('100');
  c.puntero(hoja(), 'move', 45, 85, DEDO);
  expect(seElegiria()).toBe('100');
  con('cuadro');
  expect([seElegiria(), hoja().style.cursor]).toEqual([null, 'move']);
  act(() => void hoja().dispatchEvent(new PointerEvent('pointerleave')));
  con('celda');
  expect(seElegiria()).toBeNull();
});

test('el teclado los recorre sin un nodo por cada uno', () => {
  c.pintar();
  expect(nodos()).toEqual(['Forma 1', 'Imagen 2']);
  const enfocar = (nombre: string) => act(() => nodo(nombre).focus());
  enfocar('Forma 1');
  expect(nodos()).toEqual(['Forma 1', 'Forma 2']);
  enfocar('Forma 2');
  expect(nodos()).toEqual(['Forma 1', 'Forma 2', 'Forma 3']);
  enfocar('Forma 3');
  tecla(nodo('Forma 3'), 'Enter');
  c.pintar();
  expect(c.elegidos?.ids).toEqual(['celda']);
  expect(nodo('Forma 3').getAttribute('aria-pressed')).toBe('true');
  expect(document.activeElement === nodo('Forma 3')).toBe(true);
  // La barra va detrás del que tiene el foco, y antes del siguiente.
  const orden = [...c.host.querySelectorAll('[data-objeto],[role="toolbar"]')];
  expect(orden.map((e) => e.getAttribute('aria-label'))).toEqual([
    'Forma 2',
    'Forma 3',
    'Editar objetos',
    'Forma 4',
  ]);
  enfocar('Forma 4');
  tecla(nodo('Forma 4'), 'Enter', { shiftKey: true });
  expect(c.elegidos?.ids).toEqual(['celda', 'raya']);
  c.pintar();
  enfocar('Forma 4');
  enfocar('Degradado 1');
  expect(nodos()).toEqual(['Forma 4', 'Degradado 1', 'Forma 5']);
  tecla(nodo('Degradado 1'), 'Escape');
  expect(c.elegidos).toBeNull();
});

test('Supr quita, y el foco pasa al que viene detrás', () => {
  con('celda');
  tecla(nodo('Forma 3'), 'Delete');
  expect(c.cambios).toEqual([{ ids: ['celda'], cambio: { quitar: true } }]);
  c.suyos = c.suyos.filter((o) => o.id !== 'celda');
  con();
  expect(document.activeElement === nodo('Forma 3')).toBe(true); // la raya
});

test('una raya se alarga por las puntas, y no tiene de dónde ensancharla', async () => {
  con('raya');
  expect(tiradores()).toBe(2);
  c.arrastrar(el('[data-tirador="5"]'), -20, 7);
  expect(c.cambios[0]!.cambio.rect!.map((v) => Math.round(v * 10) / 10)).toEqual([
    20, 119.8, 160, 120.2,
  ]);
  await act(async () => void (await c.sale));
  // Con el teclado, igual: no se ensancha.
  tecla(nodo('Forma 4'), 'ArrowRight', { ctrlKey: true, shiftKey: true });
  c.quitar();
  const [, abajo, derecha, arriba] = c.cambios[1]!.cambio.rect!;
  expect(derecha).toBe(190);
  expect(arriba - abajo).toBeCloseTo(0.4);
});

test('la barra de una forma: sus colores y su grosor', () => {
  con('cuadro');
  expect(campo('Color de relleno').getAttribute('aria-label')).toBe(
    'Color de relleno: Sin relleno',
  );
  expect(campo('Color de línea').value).toBe('#000000');
  // Sin relleno, quitarle la línea la dejaría sin nada que ver.
  expect(() => boton('Sin relleno')).toThrow();
  expect(() => boton('Sin línea')).toThrow();
  expect(() => boton('Sustituir…')).toThrow();
  c.poner(campo('Color de relleno'), '#aabbcc');
  c.poner(campo('Color de línea'), '#112233');
  c.poner(campo('Grosor de línea'), '2.5');
  c.poner(campo('Grosor de línea'), '0');
  expect(c.cambios.map((x) => x.cambio)).toEqual([
    { relleno: '#aabbcc' },
    { trazo: '#112233' },
    { grosor: 2.5 },
  ]);
  // Lo que no tiene línea no tiene grosor.
  con('celda');
  expect(campo('Grosor de línea') === null).toBe(true);
});

test('con relleno y línea se puede quitar uno de los dos', () => {
  c.suyos = [
    objeto('dos', [30, 200, 60, 230], { relleno: '#ff0000', trazo: '#000000', grosor: 1 }),
  ];
  con('dos');
  act(() => boton('Sin relleno').click());
  act(() => boton('Sin línea').click());
  expect(c.cambios.map((x) => x.cambio)).toEqual([{ relleno: 'no' }, { trazo: 'no' }]);
});

test('alinear lleva cada uno a su sitio, en el orden en que se eligieron', () => {
  con('foto2', 'celda');
  const orden = (nombre: string) =>
    [...document.querySelectorAll<HTMLElement>('[role=menuitem]')].find(
      (b) => b.textContent === nombre,
    );
  act(() => boton('Alinear').click());
  expect(orden('Distribuir horizontalmente')!.hasAttribute('disabled')).toBe(true);
  expect(orden('Mismo ancho')).toBeUndefined(); // deformaría una imagen
  act(() => orden('Alinear arriba')!.click());
  const cajas: [number, number, number, number][] = [
    [140, 220, 180, 260],
    [30, 230, 60, 260],
  ];
  expect(c.cambios).toEqual([{ ids: ['foto2', 'celda'], cambio: { cajas } }]);
  con('fija');
  expect(() => boton('Alinear')).toThrow();
});

test('varias de distinto color no enseñan ninguno', () => {
  con('celda', 'fondo');
  expect(campo('Color de relleno').getAttribute('aria-label')).toBe(
    'Color de relleno: Varios colores',
  );
  expect(el('[data-sin-color]').getAttribute('data-sin-color')).toBe('varios');
});

test('un degradado no tiene color, y una imagen sola se sustituye', () => {
  con('degradado');
  expect(campo('Color de relleno') === null).toBe(true);
  expect(el('[role="toolbar"]').textContent).toContain('Degradado');
  con('foto');
  expect(campo('Color de relleno') === null).toBe(true);
  expect(boton('Sustituir…').disabled).toBe(false);
  expect(el('[role="toolbar"]').textContent).not.toContain('Degradado');
  con('foto', 'celda');
  expect(() => boton('Sustituir…')).toThrow();
  con('foto', 'foto2');
  expect(() => boton('Sustituir…')).toThrow();
});

test('una fija se quita y se colorea, pero no se mueve ni se ordena', () => {
  c.pintar();
  llevar([100, 260], [110, 260]);
  con('fija');
  tecla(nodo('Forma 5'), 'ArrowRight');
  c.quitar();
  expect(c.cambios).toHaveLength(0);
  con('fija');
  expect(tiradores()).toBe(0);
  expect(el('[role="toolbar"]').textContent).toContain('Solo se puede quitar o cambiar de color');
  expect(() => boton('Traer al frente')).toThrow();
  c.poner(campo('Color de relleno'), '#aabbcc');
  act(() => boton('Quitar').click());
  expect(c.cambios.map((x) => x.cambio)).toEqual([{ relleno: '#aabbcc' }, { quitar: true }]);
});

test('si entre lo elegido hay una fija, arrastrar no mueve nada', () => {
  con('celda', 'fija');
  llevar([45, 85], [55, 85]);
  expect(c.cambios).toHaveLength(0);
  con('celda', 'fija');
  expect(pulsar(45, 85)).toEqual(['celda']);
});

test('una forma se puede cambiar en todas las páginas si hay más', () => {
  const casilla = () => hay('[role="toolbar"] [type="checkbox"]');
  con('celda');
  expect(casilla()).toBe(true);
  con('foto'); // de una imagen se sabe si está en otras
  expect(casilla()).toBe(false);
  c.hayOtras = false;
  con('celda');
  expect(casilla()).toBe(false);
});

test('mientras se guarda o se vuelve a leer no se toca nada', () => {
  for (const [trabaja, lee] of [
    [true, false],
    [false, true],
  ] as const) {
    [c.trabajando, c.viejos] = [trabaja, lee];
    con('celda');
    expect(tiradores()).toBe(0);
    llevar([45, 85], [60, 85]);
    pulsar(100, 50);
    pulsar(100, 50, DEDO);
    act(() => nodo('Forma 2').click());
    tecla(nodo('Forma 2'), 'Enter');
    tecla(nodo('Forma 3'), 'Delete');
    c.puntero(hoja(), 'move', 100, 50);
    expect(hay('[data-se-elegiria]')).toBe(false);
    expect(c.elegidos?.ids).toEqual(['celda']);
  }
  expect(c.cambios).toHaveLength(0);
});

test('el ratón no se lleva el foco al documento, y el clic no llega a la hoja', () => {
  c.pintar();
  const llegan: string[] = [];
  c.host.addEventListener('pointerdown', () => llegan.push('pulsado'));
  expect(c.puntero(hoja(), 'down', 100, 260)).toBe(false); // la fija
  expect(c.puntero(hoja(), 'down', 45, 85, { button: 2 })).toBe(true);
  expect(llegan).toHaveLength(0);
});

test('con «Elegir varios», cada toque suma o quita y lo vacío no suelta', () => {
  c.suyos = c.suyos.slice(1); // sin fondo
  c.varios = true;
  con('celda');
  expect(pulsar(45, 260, DEDO)).toEqual(['celda', 'degradado']);
  expect(pulsar(150, 85, DEDO)).toEqual(['celda', 'degradado']);
  expect(pulsar(45, 85, DEDO)).toEqual(['degradado']);
  // Y con un lector de pantalla, que pulsa en su nodo.
  act(() => nodo('Forma 3').click());
  expect(c.elegidos?.ids).toEqual(['degradado', 'raya']);
  c.pintar();
  // Con ratón, un marco también suma.
  llevar([10, 60], [70, 110]);
  expect(c.elegidos?.ids).toEqual(['degradado', 'raya', 'celda']);
});

test('recortar mueve lo que se ve, sin pasar de lo que hay que ver', async () => {
  const suya = objeto('medio', [20, 160, 80, 280], {
    relleno: '#ff0000',
    entera: [20, 160, 120, 280],
  });
  c.suyos = [suya]; // se ve de x 20 a 80, y daría hasta 120; y 20–140
  con('medio');
  const nada = c.cambios.length;
  act(() => boton('Recortar').click());
  expect([c.recortando, c.cambios.length]).toEqual([true, nada]);
  c.pintar();
  expect(boton('Recortar').getAttribute('aria-pressed')).toBe('true');
  // Está dicho que recortar no borra, y no se ofrece nada más que salir o quitarlo.
  expect(el('[role="toolbar"]').textContent).toBe(
    'RecortarQuitar recorteLo recortado sigue dentro del fichero. Para que desaparezca, usa «Censurar».',
  );
  expect(el('[data-lo-recortado]').getAttribute('d')).toBe(
    'M20 20h100v120h-100zM20 20h60v120h-60z',
  );
  expect(tiradores()).toBe(8);
  // El lado de la derecha, más allá de lo que hay; y una esquina, sin guardar la proporción.
  const mandado = async (haz: () => void) => {
    haz();
    await act(async () => void (await c.sale));
    return c.cambios.at(-1)!.cambio;
  };
  expect(await mandado(() => c.arrastrar(el('[data-tirador="5"]'), 90, 0))).toEqual({
    recorte: [20, 160, 120, 280],
  });
  expect(await mandado(() => c.arrastrar(el('[data-tirador="2"]'), -30, -20))).toEqual({
    recorte: [20, 180, 50, 280],
  });
  expect(await mandado(() => c.arrastrar(el('[data-tirador="0"]'), -30, 40))).toEqual({
    recorte: [20, 160, 80, 240],
  });
  // Las esquinas, más allá de lo que hay por arriba y por abajo.
  expect(await mandado(() => c.arrastrar(el('[data-tirador="0"]'), 30, -40))).toEqual({
    recorte: [50, 160, 80, 280],
  });
  expect(await mandado(() => c.arrastrar(el('[data-tirador="2"]'), -30, 40))).toEqual({
    recorte: [20, 160, 50, 280],
  });
  // Desde dentro se lleva entero, y no se sale.
  expect(await mandado(() => llevar([45, 85], [65, 95]))).toEqual({ recorte: [40, 160, 100, 280] });
  expect(await mandado(() => llevar([45, 85], [145, 5]))).toEqual({ recorte: [60, 160, 120, 280] });
  const van = c.cambios.length;
  llevar([45, 85], [10, 85]); // ya está contra ese borde
  await act(async () => void (await c.sale));
  expect(c.cambios).toHaveLength(van);
  // Lo movido con las flechas se guarda como recorte aunque se deje enseguida.
  tecla(nodo('Forma 1'), 'ArrowRight', { shiftKey: true });
  tecla(nodo('Forma 1'), 'Escape');
  expect([c.cambios.at(-1)!.cambio, c.recortando, c.elegidos?.ids]).toEqual([
    { recorte: [30, 160, 90, 280] },
    false,
    ['medio'],
  ]);
  await act(async () => void (await c.sale));
  c.pintar();
  expect(hay('[data-lo-recortado]')).toBe(false);
  // Con el botón se deja igual, y el elegido sigue.
  for (const si of [true, false]) {
    act(() => boton('Recortar').click());
    c.pintar();
    expect([c.recortando, hay('[data-lo-recortado]')]).toEqual([si, si]);
  }
  tecla(nodo('Forma 1'), 'Escape');
  expect(c.elegidos).toBeNull();
});

test('se recorta uno solo que se pueda mover, y se destapa lo que esté recortado', () => {
  c.suyos = [
    ...c.suyos,
    objeto('medio', [150, 220, 180, 250], { relleno: '#ff0000', entera: [140, 220, 180, 250] }),
  ];
  con('celda');
  expect(() => boton('Quitar recorte')).toThrow();
  boton('Recortar');
  con('celda', 'medio');
  expect(() => boton('Recortar')).toThrow();
  act(() => boton('Quitar recorte').click());
  expect(c.cambios.map((x) => x.cambio)).toEqual([{ sin_recorte: true }]);
  con('fija');
  expect(() => boton('Recortar')).toThrow();
  expect(campo('Opacidad') === null).toBe(true);
  // Junto a una que no se puede tocar, tampoco se destapa.
  con('fija', 'medio');
  expect(() => boton('Quitar recorte')).toThrow();
  con('fija');
  // Aunque se pidiera antes, con una que no se puede no se recorta.
  c.recortando = true;
  c.pintar();
  expect(hay('[data-lo-recortado]')).toBe(false);
  // Una torcida se recorta también por los lados.
  c.suyos = [objeto('torcida', [20, 160, 120, 280], { relleno: '#ff0000', torcida: true })];
  con('torcida');
  expect(tiradores()).toBe(8);
  c.recortando = false;
  c.pintar();
  expect(tiradores()).toBe(4);
});

test('la opacidad es de lo que sea, y se enseña si es la misma', () => {
  c.suyos = c.suyos.map((o) => (o.id === 'foto' ? { ...o, opacidad: 0.355 } : o));
  con('foto');
  expect(campo('Opacidad').value).toBe('36');
  con('foto', 'celda');
  expect(campo('Opacidad').value).toBe('');
  con('celda', 'degradado');
  expect(campo('Opacidad').value).toBe('100');
  for (const v of ['40', '0', '101']) c.poner(campo('Opacidad'), v);
  expect(c.cambios.map((x) => x.cambio)).toEqual([{ opacidad: 0.4 }]);
});

test('una forma editable con trazado deja editar vértices y puntos de control de Bézier y salir con Escape', async () => {
  const trazado = [
    { op: 'm' as const, puntos: [[20, 200] as [number, number]] },
    { op: 'l' as const, puntos: [[100, 200] as [number, number]] },
    {
      op: 'c' as const,
      puntos: [
        [120, 180] as [number, number],
        [120, 140] as [number, number],
        [100, 120] as [number, number],
      ],
    },
    { op: 'h' as const },
  ];
  c.suyos = [
    objeto('curva', [20, 120, 120, 200], { relleno: '#ff0000', trazado }),
    objeto('sinTrazado', [130, 120, 170, 160], { relleno: '#00ff00' }),
  ];

  // Sin trazado no aparece «Editar puntos».
  con('sinTrazado');
  expect(() => boton('Editar puntos')).toThrow();

  // Con una sola forma con trazado sí aparece.
  con('curva');
  expect(boton('Editar puntos').getAttribute('aria-pressed')).toBe('false');
  act(() => boton('Editar puntos').click());
  c.pintar();
  expect(boton('Editar puntos').getAttribute('aria-pressed')).toBe('true');
  expect(el('[role="toolbar"]').textContent).toContain(
    'Arrastra los vértices o los tiradores de curva para cambiar el trazado. Pulsa Esc para terminar.',
  );
  // Se ocultan los tiradores de la caja y se ven el trazado, sus tangentes, controles y vértices.
  expect(tiradores()).toBe(0);
  expect(hay('[data-trazado-vista]')).toBe(true);
  expect(c.host.querySelectorAll('[data-tangente-trazado]')).toHaveLength(2);
  expect(c.host.querySelectorAll('[data-punto-control]')).toHaveLength(2);
  expect(c.host.querySelectorAll('[data-punto-vertice]')).toHaveLength(3);

  // Arrastrar el primer vértice (m: [20, 200] -> SVG [20, 100]) +10 en X y +20 en Y (PDF: [30, 180]).
  const v0 = el('[data-punto-trazado="0:0"]');
  c.puntero(v0, 'down', 20, 100);
  c.puntero(v0, 'move', 30, 120);
  c.puntero(v0, 'up', 30, 120);
  await act(async () => void (await c.sale));
  expect(c.cambios.at(-1)).toEqual({
    ids: ['curva'],
    cambio: {
      trazado: [{ op: 'm', puntos: [[30, 180]] }, trazado[1]!, trazado[2]!, trazado[3]!],
    },
  });

  // Arrastrar un punto de control de Bézier (c[0]: [120, 180] -> SVG [120, 120]) -15 en X, -10 en Y (PDF: [105, 190]).
  const c1 = el('[data-punto-trazado="2:0"]');
  c.puntero(c1, 'down', 120, 120);
  c.puntero(c1, 'move', 105, 110);
  c.puntero(c1, 'up', 105, 110);
  await act(async () => void (await c.sale));
  expect(c.cambios.at(-1)).toEqual({
    ids: ['curva'],
    cambio: {
      trazado: [
        trazado[0]!,
        trazado[1]!,
        {
          op: 'c',
          puntos: [
            [105, 190],
            [120, 140],
            [100, 120],
          ],
        },
        trazado[3]!,
      ],
    },
  });

  // Escape sale del modo de edición de puntos sin soltar la forma elegida.
  tecla(nodo('Forma 1'), 'Escape');
  c.pintar();
  expect(hay('[data-trazado-editable]')).toBe(false);
  expect(c.elegidos?.ids).toEqual(['curva']);
  expect(tiradores()).toBe(8);
});

test('un objeto recortado con texto solo admite estrechar el recorte y cambiar la opacidad', async () => {
  const conTexto = objeto('letras', [40, 120, 140, 220], {
    relleno: '#336699',
    fija: true,
    recortada_con_texto: true,
    entera: [20, 100, 160, 240],
    opacidad: 0.8,
  });
  c.suyos = [conTexto];
  con('letras');

  // Muestra la nota, Recortar y Opacidad, pero NO Quitar recorte, girar, orden, eliminar ni Editar puntos.
  expect(el('[role="toolbar"]').textContent).toContain(
    'Recortado con letras: puedes estrechar su recorte o cambiar su opacidad, pero no moverlo ni quitar el recorte.',
  );
  expect(() => boton('Recortar')).not.toThrow();
  expect(campo('Opacidad').value).toBe('80');
  expect(() => boton('Quitar recorte')).toThrow();
  expect(() => boton('Eliminar')).toThrow();
  expect(() => boton('Traer al frente')).toThrow();
  expect(() => boton('Editar puntos')).toThrow();
  expect(tiradores()).toBe(0);

  // Supr NO lo elimina.
  const van = c.cambios.length;
  tecla(nodo('Forma 1'), 'Delete');
  expect(c.cambios).toHaveLength(van);

  // Cambiar opacidad guarda { opacidad }.
  c.poner(campo('Opacidad'), '50');
  expect(c.cambios.at(-1)).toEqual({ ids: ['letras'], cambio: { opacidad: 0.5 } });
  await act(async () => void (await c.sale));

  // Entrar en Recortar: muestra la nota de texto, NO «Quitar recorte», y solo deja estrechar.
  act(() => boton('Recortar').click());
  c.pintar();
  expect(el('[role="toolbar"]').textContent).toContain(
    'Recortado con letras: puedes estrechar su recorte o cambiar su opacidad, pero no moverlo ni quitar el recorte.',
  );
  expect(() => boton('Quitar recorte')).toThrow();
  expect(tiradores()).toBe(8);

  // Arrastrar el lado derecho hacia fuera se queda clavado en el borde actual (sin cambio).
  const antes = c.cambios.length;
  c.arrastrar(el('[data-tirador="5"]'), 30, 0);
  await act(async () => void (await c.sale));
  expect(c.cambios).toHaveLength(antes);

  // Arrastrar el lado derecho hacia dentro estrecha el recorte y envía { recorte }.
  c.arrastrar(el('[data-tirador="5"]'), -20, 0);
  await act(async () => void (await c.sale));
  expect(c.cambios.at(-1)).toEqual({
    ids: ['letras'],
    cambio: { recorte: [40, 120, 120, 220] },
  });
});
