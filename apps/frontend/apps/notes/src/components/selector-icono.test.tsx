/**
 * El selector de icono de una nota (`IconPickerModal`). Con cuatro columnas en el
 * diálogo `sm` cada casilla dejaba 56 px al rótulo, y «Destacada» y «Encabezado»
 * salían cortados en «…»; y la raya de «Sin icono», de una línea de `text-xs`, era más
 * baja que un glifo de 22, así que su rótulo quedaba más alto que los de al lado.
 * Ejecutar: `bun test`. La pareja nativa es `TestElSelectorDeIconoNoRecortaSusRotulos`
 * de `apps/fyne/apps/notes`.
 */
import '../client/html-estatico.js';
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, expect, test } from 'bun:test';
import { render } from 'preact';
import type { Note } from '@sytue/api-clients';
import { IconPickerModal } from './IconPickerModal.js';

if (typeof document === 'undefined') GlobalRegistrator.register();

const hosts: HTMLElement[] = [];
afterEach(() => {
  for (const h of hosts.splice(0)) {
    render(null, h);
    h.remove();
  }
  document.body.innerHTML = '';
});

const t = ((clave: string) => clave) as never;

test('tres columnas, casillas de poco relleno lateral y la raya en la caja de un glifo', () => {
  const host = document.createElement('div');
  document.body.appendChild(host);
  hosts.push(host);
  render(
    <IconPickerModal
      nota={{ id: 'n1', data: { icon: 'pin' } } as unknown as Note}
      onClose={() => {}}
      onPick={() => {}}
      t={t}
    />,
    host,
  );
  const casillas = [...document.querySelectorAll<HTMLButtonElement>('button')].filter((b) =>
    b.textContent?.includes('icon.'),
  );
  expect(casillas.length).toBeGreaterThan(10);
  const rejilla = casillas[0]!.parentElement!;
  // Tres columnas en todos los anchos: con cuatro, 56 px de rótulo.
  expect(rejilla.classList.contains('grid-cols-3')).toBe(true);
  expect([...rejilla.classList].some((c) => c.endsWith(':grid-cols-4'))).toBe(false);
  for (const b of casillas) {
    expect(b.classList.contains('px-1.5')).toBe(true);
    expect(b.classList.contains('p-3')).toBe(false);
  }
  // «Sin icono»: la raya ocupa lo que un glifo de 22, y su rótulo baja a la línea de
  // los demás.
  const raya = casillas.find((b) => b.textContent?.includes('icon.none'))!.firstElementChild!;
  expect(raya.textContent).toBe('—');
  expect(raya.classList.contains('h-[22px]')).toBe(true);
});
