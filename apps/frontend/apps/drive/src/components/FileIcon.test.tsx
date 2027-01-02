/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El icono y la detección de tipo de un `.xlsm` en Sytue Drive: comparte el acento verde y
 * el tinte de hoja de cálculo con `.xlsx`, `.xls` y `.ods`, y entra en `openableInDocs` /
 * `previewKind` como hoja ofimática. Ejecutar: `bun test`.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { openableInDocs } from '../lib/wopi.js';

if (typeof document === 'undefined') GlobalRegistrator.register();

const { FileIcon, previewKind } = await import('./FileBrowser.js');

let host: HTMLElement | null = null;
afterEach(() => {
  if (host) render(null, host);
  host?.remove();
  host = null;
});

function pintar(name: string): HTMLElement {
  host = document.createElement('div');
  document.body.appendChild(host);
  render(<FileIcon resource={{ path: `/${name}`, name, isDirectory: false }} />, host);
  return host;
}

test('un .xlsm usa el mismo acento y tinte de hoja de cálculo que .xlsx, .xls y .ods', () => {
  for (const ext of ['xls', 'xlsx', 'xlsm', 'ods']) {
    const el = pintar(`presupuesto.${ext}`);
    const tile = el.querySelector<HTMLElement>('.sytue-drive-tile')!;
    const etiqueta = tile.querySelector<HTMLElement>('span')!;
    expect(tile.style.getPropertyValue('--drive-tile-accent')).toBe('var(--sytue-success)');
    expect(etiqueta.className).toContain('text-success-text');
    expect(etiqueta.textContent).toBe(ext);
    render(null, host!);
    host!.remove();
    host = null;
  }
});

test('un .xlsm se reconoce como documento ofimático abrible en Calcus', () => {
  expect(openableInDocs('modelo.xlsm')).toBe(true);
  expect(openableInDocs('MODELO.XLSM')).toBe(true);
  expect(previewKind({ path: '/modelo.xlsm', name: 'modelo.xlsm', isDirectory: false })).toBe(
    'office',
  );
});
