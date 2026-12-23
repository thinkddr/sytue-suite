/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import { expect, test } from 'bun:test';
import { rectEnSVG, type AnotacionLeida, type Pagina } from './api';
import { estirar, mover, rectEnPDF, seEligeEnLaPagina, tiradoresDe } from './comentarios';

const hoja = (rotacion: number): Pagina =>
  ({
    numero: 1,
    ancho: rotacion % 180 ? 300 : 200,
    alto: rotacion % 180 ? 200 : 300,
    rotacion,
    caja: [10, 20, 210, 320],
  }) as Pagina;
const de = (tipo: string, mas: Partial<AnotacionLeida> = {}): AnotacionLeida => ({
  pagina: 0,
  tipo,
  rect: [0, 0, 10, 10],
  ...mas,
});

test('una caja va y vuelve entre la página y el PDF, también girada', () => {
  for (const giro of [0, 90, 180, 270]) {
    const rect: [number, number, number, number] = [30, 40, 90, 120];
    expect(rectEnPDF(hoja(giro), rectEnSVG(hoja(giro), rect))).toEqual(rect);
  }
});

test('no sale de la página, y uno que ya se salía puede volver', () => {
  const c = { x: 10, y: 10, ancho: 50, alto: 40 };
  expect(mover(hoja(0), c, 5, -3)).toEqual({ ...c, x: 15, y: 7 });
  expect(mover(hoja(0), c, 900, -900)).toEqual({ ...c, x: 150, y: 0 });
  const fuera = { ...c, x: -20 };
  expect(mover(hoja(0), fuera, -5, 0).x).toBe(-20);
  expect(mover(hoja(0), fuera, 30, 0).x).toBe(10);
});

test('cada esquina deja quieta la de enfrente', () => {
  const c = { x: 10, y: 10, ancho: 50, alto: 40 };
  expect(estirar(c, 0, -5, -5)).toEqual({ x: 5, y: 5, ancho: 55, alto: 45 });
  expect(estirar(c, 1, 5, -5)).toEqual({ x: 10, y: 5, ancho: 55, alto: 45 });
  expect(estirar(c, 2, 5, 5)).toEqual({ x: 10, y: 10, ancho: 55, alto: 45 });
  expect(estirar(c, 3, -5, 5)).toEqual({ x: 5, y: 10, ancho: 55, alto: 45 });
  // No se da la vuelta ni desaparece.
  expect(estirar(c, 0, 500, 500)).toEqual({ x: 52, y: 42, ancho: 8, alto: 8 });
  expect(estirar(c, 2, 50, 0, true)).toEqual({ x: 10, y: 10, ancho: 100, alto: 80 });
  // Encoge igual que crece, y del lado que más cambia.
  expect(estirar(c, 2, -25, 0, true)).toEqual({ x: 10, y: 10, ancho: 25, alto: 20 });
  expect(estirar(c, 2, -5, -20, true)).toEqual({ x: 10, y: 10, ancho: 25, alto: 20 });
  expect(estirar(c, 2, 5, 40, true)).toEqual({ x: 10, y: 10, ancho: 100, alto: 80 });
  expect(estirar(c, 0, 500, 500, true)).toEqual({ x: 50, y: 42, ancho: 10, alto: 8 });
  // De un lado, solo de ese lado, con proporción o sin ella.
  expect(estirar(c, 4, 9, -5, true)).toEqual({ x: 10, y: 5, ancho: 50, alto: 45 });
  expect(estirar(c, 5, 5, 9, true)).toEqual({ x: 10, y: 10, ancho: 55, alto: 40 });
  expect(estirar(c, 6, 9, 5)).toEqual({ x: 10, y: 10, ancho: 50, alto: 45 });
  expect(estirar(c, 7, -5, 9)).toEqual({ x: 5, y: 10, ancho: 55, alto: 40 });
  // Una que ya era más pequeña que el mínimo no crece al encogerla.
  expect(estirar({ x: 0, y: 0, ancho: 4, alto: 50 }, 2, -9, 0).ancho).toBe(4);
  expect(estirar({ x: 0, y: 0, ancho: 50, alto: 4 }, 2, 0, -9).alto).toBe(4);
});

test('qué se elige y con qué se estira', () => {
  expect(seEligeEnLaPagina(de('Square'))).toBe(true);
  expect(seEligeEnLaPagina(de('Highlight'))).toBe(false);
  expect(seEligeEnLaPagina(de('Text', { respuesta_a: 0 }))).toBe(false);
  expect(tiradoresDe(de('FreeText'))).toBe('esquinas');
  expect(tiradoresDe(de('Text'))).toBe('nada');
  expect(tiradoresDe(de('FreeText', { bloqueado: true }))).toBe('nada');
  const puntos: [number, number][] = [
    [0, 0],
    [9, 9],
  ];
  expect(tiradoresDe(de('Line', { puntos }))).toBe('puntos');
  expect(tiradoresDe(de('PolyLine', { puntos: Array(60).fill([1, 1]) }))).toBe('nada');
});
