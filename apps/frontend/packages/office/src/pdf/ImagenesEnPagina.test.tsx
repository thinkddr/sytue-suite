/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las imágenes de la página: elegirlas, moverlas, estirarlas y lo que se manda al motor.
 */
import { expect, test } from 'bun:test';
import { act } from 'preact/test-utils';
import { capaDePrueba } from '../../test/capa-de-objetos';
import type { Pagina } from './api';
import { ImagenesEnPagina } from './ImagenesEnPagina';

const c = capaDePrueba(
  ImagenesEnPagina,
  { numero: 2, ancho: 200, alto: 300, rotacion: 0, caja: [0, 0, 200, 300] } as Pagina,
  [
    { id: 'a', pagina: 1, rect: [20, 180, 120, 280], ancho: 10, alto: 10 },
    { id: 'b', pagina: 1, rect: [100, 100, 160, 160], ancho: 4, alto: 4, repetida: true },
    { id: 'c', pagina: 1, rect: [20, 20, 80, 80], ancho: 4, alto: 4, fija: true },
    { id: 'd', pagina: 1, rect: [100, 20, 160, 80], ancho: 4, alto: 4, torcida: true },
  ],
);
const { el, hay, con, tecla, puntero, arrastrar, boton, tiradores } = c;
const imagen = (id: string) => el<SVGRectElement>(`[data-imagen="${id}"]`);

test('se ven todas; se elige una, y con Mayús se suman y se quitan más', () => {
  c.pintar();
  expect(c.host.querySelectorAll('[data-imagen]')).toHaveLength(4);
  expect(imagen('a').getAttribute('aria-label')).toBe('Imagen 1');
  expect(hay('[role="toolbar"]')).toBe(false);
  tecla(imagen('a'), 'Enter');
  expect(c.elegidos).toEqual({ pagina: 1, ids: ['a'] });
  c.pintar();
  expect(imagen('a').getAttribute('aria-pressed')).toBe('true');
  expect(imagen('b').getAttribute('aria-pressed')).toBe('false');
  puntero(imagen('b'), 'down', 0, 0, { shiftKey: true });
  expect(c.elegidos).toEqual({ pagina: 1, ids: ['a', 'b'] });
  c.pintar();
  // La caja las abarca a las dos.
  expect(c.caja()).toEqual([20, 20, 140, 180]);
  tecla(imagen('a'), 'Enter', { shiftKey: true });
  expect(c.elegidos).toEqual({ pagina: 1, ids: ['b'] });
  c.pintar();
  tecla(imagen('b'), ' ', { shiftKey: true });
  expect(c.elegidos).toBeNull();
  // Las de otra página no son de esta.
  c.elegidos = { pagina: 0, ids: ['a'] };
  c.pintar();
  expect(hay('[role="toolbar"]')).toBe(false);
});

test('el ratón la coge a la primera y se queda donde se suelta', async () => {
  c.pintar();
  let guardar!: (ok: boolean) => void;
  c.sale = new Promise<boolean>((ok) => {
    guardar = ok;
  });
  puntero(imagen('a'), 'down', 50, 90);
  c.pintar();
  puntero(imagen('a'), 'move', 60, 95);
  puntero(imagen('a'), 'up', 60, 95);
  expect(c.cambios).toEqual([{ ids: ['a'], cambio: { rect: [30, 175, 130, 275] } }]);
  const x = () => el('[data-lo-elegido]').getAttribute('x');
  expect(x()).toBe('30');
  await act(async () => {
    guardar(true);
    await c.sale;
  });
  expect(x()).toBe('20');
  arrastrar(imagen('a'), 1, 1); // un clic que tiembla
  expect(c.cambios).toHaveLength(1);
});

test('el dedo primero la elige', () => {
  c.pintar();
  puntero(imagen('a'), 'down', 50, 90, { pointerType: 'touch' });
  c.pintar();
  puntero(imagen('a'), 'move', 60, 95, { pointerType: 'touch' });
  puntero(imagen('a'), 'up', 60, 95, { pointerType: 'touch' });
  expect([c.elegidos?.ids, c.cambios.length]).toEqual([['a'], 0]);
  c.pintar();
  arrastrar(imagen('a'), 10, 5, { pointerType: 'touch' });
  expect(c.cambios).toHaveLength(1);
});

test('con Mayús se elige, no se arrastra', () => {
  con('a', 'b');
  arrastrar(imagen('b'), 10, 5, { shiftKey: true });
  expect([c.elegidos?.ids, c.cambios.length]).toEqual([['a'], 0]);
});

test('de una esquina se estira con su proporción, y de un lado, solo de ese lado', async () => {
  con('a');
  expect(tiradores()).toBe(8);
  const cursores = [...c.host.querySelectorAll<SVGElement>('[data-tirador]')];
  expect(cursores.slice(3).map((x) => x.style.cursor.slice(0, 4))).toEqual([
    'nesw',
    'ns-r',
    'ew-r',
    'ns-r',
    'ew-r',
  ]);
  const tirar = async (i: number, dx: number, dy: number) => {
    c.cambios = [];
    arrastrar(el(`[data-tirador="${i}"]`), dx, dy);
    await act(async () => {
      await c.sale;
    });
    return c.cambios[0]?.cambio.rect;
  };
  expect(await tirar(2, 50, 0)).toEqual([20, 130, 170, 280]);
  expect(await tirar(0, 50, 50)).toEqual([70, 180, 120, 230]);
  expect(await tirar(5, 50, 9)).toEqual([20, 180, 170, 280]);
  expect(await tirar(4, 9, -10)).toEqual([20, 180, 120, 290]);
  expect(await tirar(6, 0, 10)).toEqual([20, 170, 120, 280]);
  expect(await tirar(7, -10, 0)).toEqual([10, 180, 120, 280]);
  // Tampoco donde no caben.
  c.zoom = 0.3;
  con('a');
  expect(tiradores()).toBe(4);
  c.zoom = 1;
  // Una torcida solo de las esquinas: de un lado se deformaría.
  con('d');
  expect(tiradores()).toBe(4);
});

test('con las flechas se mueve, con Ctrl se estira y con Supr se quita', () => {
  con('a');
  tecla(imagen('a'), 'ArrowRight', { shiftKey: true });
  tecla(imagen('a'), 'ArrowUp');
  c.quitar(); // al irse se guarda lo que falta
  expect(c.cambios).toEqual([{ ids: ['a'], cambio: { rect: [30, 181, 130, 281] } }]);
  c.cambios = [];
  con('a');
  tecla(imagen('a'), 'ArrowLeft', { ctrlKey: true, shiftKey: true });
  c.quitar();
  expect(c.cambios[0]!.cambio).toEqual({ rect: [20, 190, 110, 280] });
  c.cambios = [];
  con('a', 'b');
  tecla(imagen('d'), 'Delete'); // no es de las c.elegidos
  expect(c.cambios).toHaveLength(0);
  tecla(imagen('a'), 'Delete');
  expect(c.cambios).toEqual([{ ids: ['a', 'b'], cambio: { quitar: true } }]);
  tecla(imagen('a'), 'Escape');
  expect(c.elegidos).toBeNull();
});

test('lo movido con las flechas se guarda con la que se movió, y no con la siguiente', async () => {
  con('a');
  tecla(imagen('a'), 'ArrowRight', { shiftKey: true });
  puntero(imagen('b'), 'down', 0, 0);
  puntero(imagen('b'), 'up', 0, 0);
  expect(c.cambios).toEqual([{ ids: ['a'], cambio: { rect: [30, 180, 130, 280] } }]);
  expect(c.elegidos?.ids).toEqual(['a']);
  await act(async () => {
    await c.sale;
  });
  // Con el teclado, igual.
  tecla(imagen('a'), 'ArrowRight', { shiftKey: true });
  tecla(imagen('b'), 'Enter');
  expect([c.cambios.length, c.elegidos?.ids]).toEqual([2, ['a']]);
  await act(async () => {
    await c.sale;
  });
  // Y si se suelta con Escape, también se guarda lo suyo.
  tecla(imagen('a'), 'ArrowRight', { shiftKey: true });
  con();
  c.quitar();
  expect(c.cambios[2]!.cambio).toEqual({ rect: [30, 180, 130, 280] });
});

test('los botones de la barra mandan lo suyo', () => {
  con('b');
  for (const b of [
    'Girar 90° a la izquierda',
    'Girar 90° a la derecha',
    'Voltear horizontalmente',
    'Voltear verticalmente',
    'Traer al frente',
    'Enviar al fondo',
    'Quitar',
  ])
    act(() => boton(b).click());
  expect(c.cambios.map((c) => c.cambio)).toEqual([
    { giro: -90 },
    { giro: 90 },
    { voltear: 'h' },
    { voltear: 'v' },
    { orden: 'frente' },
    { orden: 'fondo' },
    { quitar: true },
  ]);
});

test('el fichero elegido sustituye a la que hay', () => {
  con('b');
  const entrada = el<HTMLInputElement>('[data-sustituir-imagen]');
  Object.defineProperty(entrada, 'files', { value: [new File(['x'], 'logo.png')] });
  act(() => {
    entrada.dispatchEvent(new Event('change', { bubbles: true }));
  });
  expect(c.cambios).toEqual([{ ids: ['b'], cambio: {}, fichero: 'logo.png' }]);
});

test('una repetida se puede cambiar en todas las páginas', () => {
  con('a');
  expect(hay('[role="toolbar"] [type="checkbox"]')).toBe(false);
  con('b');
  const casilla = () => el<HTMLInputElement>('[role="toolbar"] [type="checkbox"]');
  expect(casilla().checked).toBe(false);
  act(() => casilla().click());
  expect(c.enTodas).toBe(true);
  c.pintar();
  expect(casilla().checked).toBe(true);
  act(() => casilla().click());
  expect(c.enTodas).toBe(false);
});

test('una recortada con letras no se mueve: solo se sustituye o se quita', () => {
  con('c');
  expect(tiradores()).toBe(0);
  expect(el('[role="toolbar"]').textContent).toContain('Solo se puede sustituir o quitar');
  expect(() => boton('Girar 90° a la derecha')).toThrow();
  arrastrar(imagen('c'), 10, 10);
  tecla(imagen('c'), 'ArrowRight');
  c.quitar();
  expect(c.cambios).toHaveLength(0);
  // Tampoco si va con otra que sí se mueve.
  con('a', 'c');
  expect(tiradores()).toBe(0);
  arrastrar(imagen('a'), 10, 10);
  expect(c.cambios).toHaveLength(0);
  expect(boton('Quitar').disabled).toBe(false);
});

test('mientras se guarda o se vuelve a leer no se toca nada', () => {
  for (const [trabaja, lee] of [
    [true, false],
    [false, true],
  ] as const) {
    [c.trabajando, c.viejos] = [trabaja, lee];
    con('a');
    expect(tiradores()).toBe(0);
    arrastrar(imagen('a'), 10, 10);
    tecla(imagen('a'), 'Delete');
    puntero(imagen('b'), 'down', 0, 0);
    tecla(imagen('b'), 'Enter');
    expect(boton('Quitar').disabled).toBe(true);
    expect(c.elegidos?.ids).toEqual(['a']);
  }
  expect(c.cambios).toHaveLength(0);
});

test('la elegida tiene el foco, y las teclas que usa no llegan a la hoja', () => {
  const llegan: string[] = [];
  c.host.addEventListener('keydown', (e) => llegan.push(e.key));
  con('b');
  expect(document.activeElement === imagen('b')).toBe(true);
  for (const k of ['ArrowDown', 'PageDown']) tecla(imagen('b'), k);
  expect(llegan).toEqual(['PageDown']);
});

test('con «Elegir varios», cada toque suma o quita, y arrastrar no elige', () => {
  c.varios = true;
  con('a');
  c.tocar(imagen('b'));
  expect(c.elegidos?.ids).toEqual(['a', 'b']);
  // Desplazar el documento con el dedo encima de otra no la suma.
  arrastrar(imagen('d'), 0, 40, { pointerType: 'touch' });
  expect([c.elegidos?.ids, c.cambios.length]).toEqual([['a', 'b'], 0]);
  c.tocar(imagen('a'));
  expect(c.elegidos?.ids).toEqual(['b']);
  // El elegido se sigue moviendo.
  arrastrar(imagen('b'), 10, 5, { pointerType: 'touch' });
  expect([c.elegidos?.ids, c.cambios.length]).toEqual([['b'], 1]);
  c.pintar();
  tecla(imagen('d'), 'Enter');
  expect(c.elegidos?.ids).toEqual(['b', 'd']);
});
