/**
 * La estrella de un favorito va RELLENA, no solo de otro color (`Glyph filled`, como la
 * estrella de un correo destacado en Mail). Con el mismo dibujo en los dos estados, en
 * «Recientes» la marcada y las apagadas solo se distinguían por el tono del filete.
 * Ejecutar: `bun test`. La pareja nativa es `TestLaEstrellaMarcadaVaRellena` de
 * `apps/fyne/apps/drive`.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, expect, test } from 'bun:test';
import { readFileSync } from 'node:fs';
import { render } from 'preact';

if (typeof document === 'undefined') GlobalRegistrator.register();

const { Glyph } = await import('./glyphs.js');

let host: HTMLElement | null = null;
afterEach(() => {
  if (host) render(null, host);
  host?.remove();
  host = null;
});

function svgDe(filled: boolean): SVGElement {
  host = document.createElement('div');
  document.body.appendChild(host);
  render(<Glyph name="star" size={16} filled={filled} />, host);
  return host.querySelector('svg')!;
}

test('la estrella con `filled` se rellena del color del texto; sin él, solo el trazo', () => {
  expect(svgDe(true).getAttribute('fill')).toBe('currentColor');
  render(null, host!);
  host!.remove();
  expect(svgDe(false).getAttribute('fill')).toBe('none');
});

test('las estrellas que dicen «es favorito» van rellenas', () => {
  const fuente = readFileSync(new URL('./FileBrowser.tsx', import.meta.url), 'utf8');
  // El botón de «Recientes» y «Favoritos» se rellena cuando está marcado, y la marca
  // junto al nombre de una fila, que solo sale con el favorito, siempre.
  expect(/<Glyph\s+name="star"\s+size=\{16\}\s+filled=\{starred\}/.test(fuente)).toBe(true);
  expect(/<Glyph\s+name="star"\s+size=\{13\}\s+filled\s/.test(fuente)).toBe(true);
});
