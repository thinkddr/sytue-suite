/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las correcciones de una imagen: sus controles, y cómo las guardan y las pintan los tres editores.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, beforeEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import { docsT } from '../i18n';
import { CorreccionesImagen } from './CorreccionesImagen';
import { EditorI18nCtx } from './context';
import { computeImageStyle, imageDataAttrs, parseImageModel } from './images';
import { sanitizeFigure } from './sheets/figuras';
import { copiarFormato, estiloContenido, pegarFormato } from './slides/estilo';
import type { SlideBox } from './types';

if (typeof document === 'undefined') GlobalRegistrator.register();

let host: HTMLElement;
let tone: string | undefined;

beforeEach(() => {
  tone = undefined;
  host = document.createElement('div');
  document.body.appendChild(host);
});
afterEach(() => {
  render(null, host);
  host.remove();
});

function pintar(): void {
  act(() => {
    render(
      <EditorI18nCtx.Provider value={docsT('es')}>
        <CorreccionesImagen
          tone={tone}
          onChange={(v) => {
            tone = v;
          }}
          campo=""
          boton=""
        />
      </EditorI18nCtx.Provider>,
      host,
    );
  });
}
function poner(rotulo: string, valor: string): void {
  act(() => {
    const c = [...host.querySelectorAll('label')]
      .find((l) => l.textContent?.startsWith(rotulo))!
      .querySelector<HTMLInputElement | HTMLSelectElement>('input, select')!;
    c.value = valor;
    c.dispatchEvent(new Event('change', { bubbles: true }));
  });
  pintar();
}

test('se ponen una a una y se quitan todas de golpe', () => {
  pintar();
  const quitar = host.querySelector('button')!;
  expect(quitar.disabled).toBe(true);
  poner('Brillo', '20');
  poner('Contraste', '-130');
  expect(tone).toBe('20 -100');
  poner('Color', 'gray');
  poner('Contraste', '0');
  expect(tone).toBe('20 0 gray');
  poner('Color', '');
  expect(tone).toBe('20 0');
  poner('Brillo', '0');
  expect(tone).toBeUndefined(); // lo que no corrige nada no se guarda
  poner('Color', 'mono');
  expect(quitar.disabled).toBe(false);
  act(() => quitar.click());
  expect(tone).toBeUndefined();
});

test('Docus las guarda con la imagen y las pinta', () => {
  const atributos: Record<string, string> = { 'data-tone': '0 40 sepia', 'data-w': '200' };
  const m = parseImageModel((n) => atributos[n] ?? null);
  expect(imageDataAttrs(m)['data-tone']).toBe('0 40 sepia');
  expect(computeImageStyle(m)['filter']).toBe('sepia(1) contrast(1.6667)');
  const mala = parseImageModel((n) => (n === 'data-tone' ? 'url(x)' : null));
  expect(imageDataAttrs(mala)['data-tone']).toBeUndefined();
  expect(computeImageStyle(mala)['filter']).toBeUndefined();
});

test('Diapos y Calcus también, con su sombra', () => {
  const foto = { id: 'a', x: 0, y: 0, w: 50, h: 50, html: '', kind: 'image' } as SlideBox;
  const b: SlideBox = { ...foto, tone: '-20 0', shadow: true };
  expect(estiloContenido(b).filter).toStartWith('brightness(0.7143) contrast(1.4) drop-shadow(');
  expect(estiloContenido({ ...b, kind: 'shape' }).filter).toStartWith('drop-shadow(');
  // «Copiar formato» lo lleva de una imagen a otra, y a nada más.
  expect(pegarFormato(foto, copiarFormato(b)).tone).toBe('-20 0');
  expect(pegarFormato({ ...foto, kind: 'shape' }, copiarFormato(b)).tone).toBeUndefined();

  const src = 'data:image/png;base64,iVBORw0KGgo=';
  const fig = { id: 'f', kind: 'image', x: 0, y: 0, w: 90, h: 60, src };
  expect(sanitizeFigure({ ...fig, tone: '10 0 gray' } as never)!.tone).toBe('10 0 gray');
  expect(sanitizeFigure({ ...fig, tone: '10 0 rosa' } as never)!.tone).toBeUndefined();
});
