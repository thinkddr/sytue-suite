/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las rayas del subrayado y del tachado. Los mismos casos los mira `apps/nucleo/office/efectos`; para
 * regenerarlos: SYTUE_ACTUALIZAR=1 bun test, y `bun run format`.
 */
import { expect, test } from 'bun:test';
import { conOrdenDeRaya, cssDeRaya, leerRaya, RAYAS, RAYA_SIMPLE } from '../src/editor/rayas';

const ESTILOS = [
  '',
  'text-decoration-style: wavy',
  'text-decoration-style: solid; text-decoration-color: rgb(220, 38, 38)',
  'TEXT-DECORATION-STYLE:Double;text-decoration-color:#DC2626;',
  'text-decoration-thickness: 0.15em; text-decoration-color: #abc',
  'text-decoration-thickness: 3px',
  'text-decoration-thickness: 1px',
  'text-decoration-thickness: 12px; text-decoration-style: dotted',
  'text-decoration-thickness: from-font',
  'text-decoration: underline dashed #2563eb 1px',
  'text-decoration: underline 2px',
  'text-decoration: line-through double',
  'color: #DC2626; border-bottom: 3px double red',
  'text-decoration-color: red',
  'text-decoration-color: currentcolor',
  'text-decoration-skip-ink: none',
  'basura',
];
const ORDENES = [...RAYAS, 'color:#2563eb', 'color:', 'color:red', 'none', '', 'Double', 'color'];
const DE = { clase: 'dotted', color: '0A0A0A' } as const;

test('las rayas, iguales en la web y en la nativa', async () => {
  const casos = {
    estilos: ESTILOS.map((css) => ({ css, da: leerRaya(css) })),
    ordenes: ORDENES.map((orden) => {
      const da = conOrdenDeRaya(DE, orden);
      return { orden, da, css: da && cssDeRaya(da) };
    }),
  };
  const fichero = `${import.meta.dir}/vectores/rayas.json`;
  if (process.env.SYTUE_ACTUALIZAR) await Bun.write(fichero, JSON.stringify(casos, null, 2));
  expect(casos).toEqual(await Bun.file(fichero).json());
});

test('lo que se escribe se lee', () => {
  for (const clase of RAYAS)
    for (const color of ['', 'DC2626'])
      expect(leerRaya(cssDeRaya({ clase, color }))).toEqual({ clase, color });
  expect(cssDeRaya(RAYA_SIMPLE)).toBe('');
});
