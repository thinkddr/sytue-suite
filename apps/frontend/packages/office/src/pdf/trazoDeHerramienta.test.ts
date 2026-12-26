/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { beforeEach, expect, test } from 'bun:test';
import { guardar, leer } from '../editor/recuerdos';
import type { AnotacionNueva } from './api';
import {
  alCoger,
  conSuTrazo,
  conTrazo,
  guardarSeguir,
  guardarTrazos,
  leerSeguir,
  leerTrazos,
  trazoDe,
  type Trazo,
} from './trazoDeHerramienta';

if (typeof document === 'undefined') GlobalRegistrator.register();
beforeEach(() => localStorage.clear());

const ambar: Trazo = {
  color: '#f9b923',
  grosor: 2,
  opacidad: 100,
  relleno: '',
  estilo: 'seguida',
};

test('cada herramienta lleva lo suyo, y las marcas de rellenar van juntas', () => {
  expect(trazoDe({}, 'lapiz')).toEqual(ambar);
  expect(trazoDe({}, 'resaltar')).toEqual({ ...ambar, opacidad: 40 });
  expect(trazoDe({}, 'aspa')).toEqual({ ...ambar, color: '#111827' });
  let v = conTrazo({}, 'tachar', { color: '#ef4444' });
  v = conTrazo(v, 'tachar', { grosor: 5 });
  v = conTrazo(v, 'visto', { color: '#3b82f6' });
  expect(trazoDe(v, 'tachar')).toEqual({ ...ambar, color: '#ef4444', grosor: 5 });
  expect(trazoDe(v, 'subrayar')).toEqual(ambar);
  expect(trazoDe(v, 'aro').color).toBe('#3b82f6');
});

test('lo que se elige con la mano es para la que se coja después, una vez', () => {
  let v = conTrazo({ linea: { grosor: 7 } }, 'mano', { color: '#22c55e' });
  expect(trazoDe(v, 'mano').color).toBe('#22c55e');
  expect(alCoger(v, 'mano')).toBe(v);
  // Con la de ampliar no se dibuja: es como seguir con la mano.
  expect([alCoger(v, 'ampliar'), trazoDe(v, 'ampliar')]).toEqual([v, trazoDe(v, 'mano')]);
  v = alCoger(v, 'linea');
  expect(v).toEqual({ linea: { grosor: 7, color: '#22c55e' } });
  expect(alCoger(v, 'flecha')).toBe(v);
});

test('la opacidad es de todas, y el relleno, solo de las formas cerradas', () => {
  const a = (mas: Partial<AnotacionNueva>): AnotacionNueva => ({
    pagina: 0,
    tipo: 'linea',
    color: [0, 0, 0],
    opacidad: 1,
    grosor: 1,
    ...mas,
  });
  const con = { ...ambar, opacidad: 30, relleno: '#ff0000' };
  expect(conSuTrazo(a({}), con)).toEqual(a({ opacidad: 0.3 }));
  expect(conSuTrazo(a({ tipo: 'nube' }), con).color_interior).toEqual([1, 0, 0]);
  expect(conSuTrazo(a({ tipo: 'nube' }), ambar)).toEqual(a({ tipo: 'nube' }));
  expect(conSuTrazo(a({ tipo: 'elipse', color_interior: [0, 1, 0] }), con).color_interior).toEqual([
    0, 1, 0,
  ]);
});

test('la línea va con el estilo elegido, a la medida de su grosor', () => {
  const con = (tipo: string, mas: Partial<Trazo>) => {
    const a = { pagina: 0, tipo, color: [0, 0, 0], opacidad: 1, grosor: 3 } as AnotacionNueva;
    const { guiones, nube } = conSuTrazo(a, { ...ambar, ...mas });
    return [guiones, nube];
  };
  expect(con('linea', { estilo: 'guiones' })).toEqual([[12, 6], undefined]);
  expect(con('tinta', { estilo: 'puntos' })).toEqual([[3, 6], undefined]);
  expect(con('linea', { estilo: 'seguida' })).toEqual([undefined, undefined]);
  expect(con('elipse', { estilo: 'nube' })).toEqual([undefined, 1]);
  // Lo que no lleva línea, o no se riza, va como iba.
  expect(con('resaltado', { estilo: 'guiones' })).toEqual([undefined, undefined]);
  expect(con('linea', { estilo: 'nube' })).toEqual([undefined, undefined]);
});

test('lo tomado de un comentario va en los próximos, y el borde vuelve al darle grosor', () => {
  const texto = { pagina: 0, tipo: 'texto', color: [0, 0, 0], opacidad: 1, grosor: 2 };
  const suyo = { borde: 0, tamano: 14, alineacion: 2 };
  expect(conSuTrazo(texto as AnotacionNueva, { ...ambar, ...suyo })).toEqual({
    ...texto,
    ...suyo,
  } as AnotacionNueva);
  const v = conTrazo({}, 'elipse', { borde: 0, relleno: '#ff0000' });
  expect(trazoDe(conTrazo(v, 'elipse', { opacidad: 50 }), 'elipse').borde).toBe(0);
  expect(trazoDe(conTrazo(v, 'elipse', { grosor: 4 }), 'elipse').borde).toBeUndefined();
  expect(trazoDe(conTrazo(v, 'elipse', { relleno: '' }), 'elipse').borde).toBeUndefined();
  // Uno que sí tiene borde lo conserva.
  const w = conTrazo({}, 'texto', { borde: 2 });
  expect(trazoDe(conTrazo(w, 'texto', { relleno: '' }), 'texto').borde).toBe(2);
});

test('se recuerda, menos lo de la mano; y de lo guardado solo vale lo que tiene sentido', () => {
  expect(leerTrazos()).toEqual({});
  guardarTrazos({
    mano: { grosor: 9 },
    nube: { color: '#00ff00', grosor: 12, opacidad: 1, relleno: '#ABCDEF' },
    elipse: { relleno: '' },
  });
  expect(leerTrazos()).toEqual({
    nube: { color: '#00ff00', grosor: 12, opacidad: 1, relleno: '#ABCDEF' },
    elipse: { relleno: '' },
  });
  guardar('pdfTrazos', {
    nube: { color: 'red', grosor: 13, opacidad: 0, relleno: 3 },
    linea: { color: '#12345', grosor: 0, opacidad: 101, relleno: 'no' },
    lapiz: { grosor: 2.5, opacidad: '50' },
    texto: null,
    nota: { grosor: 1, opacidad: 100 },
  });
  expect(leerTrazos()).toEqual({
    nube: {},
    linea: {},
    lapiz: {},
    texto: {},
    nota: { grosor: 1, opacidad: 100 },
  });
  const tomado = {
    flecha: { puntas: ['None', 'Circle'], estilo: 'puntos' },
    texto: { borde: 1.5, tamano: 9.5, alineacion: 1 },
  };
  guardar('pdfTrazos', tomado);
  expect(leerTrazos()).toEqual(tomado as never);
  guardar('pdfTrazos', {
    flecha: { puntas: ['None', 'Otra'], estilo: 'rara' },
    linea: { puntas: ['None'] },
    texto: { borde: 101, tamano: 0, alineacion: 3 },
    nota: { borde: -1, tamano: 2001, alineacion: 0.5 },
  });
  expect(leerTrazos()).toEqual({ flecha: {}, linea: {}, texto: {}, nota: {} });
  for (const v of [3, 'x', null]) {
    guardar('pdfTrazos', v);
    expect(leerTrazos()).toEqual({});
  }
});

test('la herramienta sigue puesta mientras no se diga otra cosa', () => {
  expect(leerSeguir()).toBe(true);
  guardarSeguir(false);
  expect(leerSeguir()).toBe(false);
  guardarSeguir(true);
  expect([leerSeguir(), leer('pdfSeguir')]).toEqual([true, null]);
});
