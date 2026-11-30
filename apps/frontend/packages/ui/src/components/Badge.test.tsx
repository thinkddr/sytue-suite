/**
 * Tests de Badge — el recorte: una insignia no es más ancha que su caja y su texto acaba
 * en «…». happy-dom no maqueta, así que se fija la estructura de la que depende; el efecto
 * se mide en un navegador (el banco de estrés a 375 px) y su gemelo nativo es
 * `TestLaInsigniaSeRecortaYRecuperaSuTexto` en apps/fyne/ui. Ejecutar: `bun test`.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { expect, test } from 'bun:test';
import { render } from 'preact';
import type { VNode } from 'preact';
import { Badge } from './Badge.js';

// Idempotente: otro fichero de test puede haber registrado ya happy-dom.
if (typeof document === 'undefined') GlobalRegistrator.register();

function mount(children: VNode): HTMLElement {
  const host = document.createElement('div');
  document.body.appendChild(host);
  render(children, host);
  return host.firstElementChild as HTMLElement;
}

const clases = (el: Element | null | undefined): string[] => (el?.className ?? '').split(/\s+/);

test('la insignia no pasa de su caja y su texto se recorta con «…»', () => {
  // Un estado largo en la celda de una tabla o en la fila de un teléfono se salía de su
  // caja: no parte línea (`whitespace-nowrap`) y no tenía por dónde recortar.
  const b = mount(<Badge tone="warning">Zugriff nur mit Bearbeitungsrechten</Badge>);
  expect(clases(b)).toContain('max-w-full');
  const texto = b.firstElementChild;
  expect(clases(texto)).toContain('truncate');
  expect(clases(texto)).toContain('min-w-0');
  // Con `leading-none` la caja del renglón mide lo que la letra: sin devolverle el relleno
  // de la insignia, el `overflow: hidden` del recorte se come el rabo de la «g».
  expect(clases(texto)).toContain('py-1');
  expect(clases(texto)).toContain('-my-1');
  // El texto entero sigue en el documento: el recorte es solo visual.
  expect(b.textContent).toBe('Zugriff nur mit Bearbeitungsrechten');
});

test('el contador y los hijos compuestos se dejan como están', () => {
  // El contador es un círculo de ancho mínimo, no un texto que recortar.
  const contador = mount(
    <Badge tone="danger" count>
      12
    </Badge>,
  );
  expect(contador.children.length).toBe(0);
  expect(clases(contador)).not.toContain('max-w-full');
  expect(clases(contador)).toContain('min-w-[18px]');
  // Unos hijos con su propia maqueta (un punto, un icono) no se envuelven.
  const compuesta = mount(
    <Badge>
      <i data-punto="" />
      En línea
    </Badge>,
  );
  expect(compuesta.querySelector('span')).toBeNull();
  expect(compuesta.querySelector('[data-punto]')).not.toBeNull();
});
