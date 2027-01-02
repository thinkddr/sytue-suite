/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { expect, test } from 'bun:test';
import { FORMAS_BASE, FORMAS_CATALOGO } from '@sytue/escena';
import { render } from 'preact';
import type { JSX } from 'preact';
import { docsT } from '../i18n';
import { EditorI18nCtx } from './context';
import { sanitizeShapeConfig, shapeSvg } from './docblocks';
import { GaleriaFormas } from './GaleriaFormas';
import { nuevaForma, sanitizeFigure } from './sheets/figuras';
import { FormaSvg } from './slides/caja';

if (typeof document === 'undefined') GlobalRegistrator.register();

const htmlDe = (que: JSX.Element): string => {
  const host = document.createElement('div');
  render(que, host);
  return host.innerHTML;
};

const TODAS = [...FORMAS_BASE, ...FORMAS_CATALOGO].map((f) => f.id);

const galeria = (extra: object = {}): string =>
  htmlDe(
    <EditorI18nCtx.Provider value={docsT('es')}>
      <GaleriaFormas onElegir={() => {}} {...extra} />
    </EditorI18nCtx.Provider>,
  );

test('la galería trae todas las formas, por grupos y con su nombre', () => {
  const html = galeria();
  expect(html.match(/<button/g)).toHaveLength(TODAS.length);
  expect(html.match(/role="group"/g)).toHaveLength(8);
  expect(new Set(html.match(/title="[^"]+"/g)).size).toBe(TODAS.length);
  expect(html).toContain('aria-label="Corazón"');
  // Al cambiar una puesta no se ofrecen las líneas, que perderían su texto y su relleno.
  const cambiar = galeria({ activa: 'heart', sinLineas: true });
  expect(cambiar.match(/<button/g)).toHaveLength(TODAS.length - 2);
  expect(cambiar.match(/aria-pressed="true"/g)).toHaveLength(1);
});

test('cada una se dibuja en Diapos, en la hoja y en un documento', () => {
  for (const shape of TODAS) {
    const svg = htmlDe(<FormaSvg b={{ shape }} w={160} h={90} style={{}} />);
    expect(svg).toMatch(/<(rect|ellipse|line|polygon|path) /);
    expect(sanitizeFigure(nuevaForma(shape, 10, 10))).toMatchObject({ shape });
    expect(shapeSvg(sanitizeShapeConfig({ shape }))).toMatch(/<(rect|ellipse|line|polygon|path) /);
  }
  expect(sanitizeFigure({ ...nuevaForma('heart', 0, 0), shape: 'nada' })).toBeNull();
  expect(sanitizeShapeConfig({ shape: '"><script>' }).shape).toBe('rect');
});

test('los corchetes nacen sin relleno y el corazón, cuadrado', () => {
  expect(nuevaForma('bracketPair', 0, 0).fill).toBe('transparent');
  expect(nuevaForma('heart', 0, 0)).toMatchObject({ w: 96, h: 96 });
  expect(nuevaForma('rect', 0, 0)).toEqual(
    expect.objectContaining({ w: 160, h: 96, shape: 'rect' }),
  );
});
