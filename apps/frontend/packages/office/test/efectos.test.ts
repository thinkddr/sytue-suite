/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los efectos de texto. Los mismos casos los mira `apps/nucleo/office/efectos`; para regenerarlos:
 * SYTUE_ACTUALIZAR=1 bun test, y `bun run format`.
 */
import { expect, test } from 'bun:test';
import {
  declaracionesDeEfecto,
  leerContorno,
  leerSombra,
  MUESTRAS_DE_EFECTO,
} from '../src/editor/efectos';

const ORDENES = [
  'none',
  ...MUESTRAS_DE_EFECTO.map((m) => m.id),
  'outline:#2563eb',
  'outline:',
  'shadow:#94A3B8',
  'glow:#F97316',
  'glow:',
  'outline',
  'outline:red',
  'brillo:#F97316',
  'constructor:#F97316',
  '',
];
const CONTORNOS = [
  '1px #0A0A0A',
  '1px rgb(10, 10, 10)',
  '0.75pt #abc',
  '1px',
  '1px currentcolor',
  '0px currentcolor',
  '0',
  'none',
  '-1px #0A0A0A',
  'thin red',
  '1px rgba(0, 0, 0, 0.5)',
];
const SOMBRAS = [
  '2px 2px 3px #94A3B8',
  'rgb(148, 163, 184) 2px 2px 3px',
  '0 0 6px #F97316',
  'rgb(249, 115, 22) 0px 0px 6px',
  '1.5pt -1.5pt #000',
  'none',
  '2px 2px 3px',
  '#000 2px 2px 3px #000',
  '1px 1px 1px #000, 2px 2px 2px #fff',
  '1px 1px -1px #000',
];

test('las órdenes y la lectura, iguales en la web y en la nativa', async () => {
  const casos = {
    muestras: MUESTRAS_DE_EFECTO,
    ordenes: ORDENES.map((orden) => ({ orden, da: declaracionesDeEfecto(orden) })),
    contornos: CONTORNOS.map((v) => ({ v, da: leerContorno(v) })),
    sombras: SOMBRAS.map((v) => ({ v, da: leerSombra(v) })),
  };
  const fichero = `${import.meta.dir}/vectores/efectos.json`;
  if (process.env.SYTUE_ACTUALIZAR) await Bun.write(fichero, JSON.stringify(casos, null, 2));
  expect(casos).toEqual(await Bun.file(fichero).json());
});

test('lo que escribe la galería se lee', () => {
  for (const m of MUESTRAS_DE_EFECTO) {
    expect(leerContorno(m.contorno) === null).toBe(m.contorno === '');
    expect(leerSombra(m.sombra) === null).toBe(m.sombra === '');
  }
});
