/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La navegación de Fotos en el teléfono: una tira que se desliza. Avisa de lo que no
 * cabe con el difuminado de la casa y, al cargar, se corre hasta la pestaña de la
 * sección en que se está. Antes, en Papelera, la pestaña activa quedaba entera fuera y
 * «Compartido conmigo» se cortaba a tijera en el canto. happy-dom no maqueta: las
 * medidas se ponen a mano, seis pestañas de 90 px en una tira de 358.
 *
 * Visto en ROJO a mano el 2026-12-22: sin `revelarEnTira` en el efecto de Nav, la tira
 * se queda en 0; sin `mascaraScrollX`, la clase no lleva máscara.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterAll, afterEach, beforeAll, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
// Alias: `useT` no es un hook de verdad (no guarda estado), y aquí se llama fuera de un componente.
import { useT as traductor } from '../i18n/index.js';
import { Nav } from './Nav.js';

let registrado = false;
beforeAll(() => {
  if (typeof document !== 'undefined') return;
  GlobalRegistrator.register();
  registrado = true;
});
afterAll(async () => {
  if (registrado) await GlobalRegistrator.unregister();
});

const CABE = 358;
const PESTANA = 90;
const HUECO = 4;

let host: HTMLElement;
let restaurar: () => void = () => {};
afterEach(() => {
  render(null, host);
  host.remove();
  restaurar();
});

/** Maqueta a mano: la `nav` mide CABE y sus enlaces van en fila, corridos lo desplazado. */
function maquetar(): void {
  const proto = HTMLElement.prototype;
  const rect = Object.getOwnPropertyDescriptor(proto, 'getBoundingClientRect');
  const ancho = Object.getOwnPropertyDescriptor(proto, 'scrollWidth');
  const visible = Object.getOwnPropertyDescriptor(proto, 'clientWidth');
  const enlaces = (nav: Element) => [...nav.querySelectorAll('a')];
  const total = (nav: Element) => enlaces(nav).length * (PESTANA + HUECO) - HUECO;
  Object.defineProperty(proto, 'scrollWidth', {
    configurable: true,
    get(this: HTMLElement) {
      return this.tagName === 'NAV' ? total(this) : 0;
    },
  });
  Object.defineProperty(proto, 'clientWidth', {
    configurable: true,
    get(this: HTMLElement) {
      return this.tagName === 'NAV' ? CABE : 0;
    },
  });
  proto.getBoundingClientRect = function (this: HTMLElement) {
    const caja = (x: number, w: number) => new DOMRect(x, 0, w, 32);
    if (this.tagName === 'NAV') return caja(0, CABE);
    const nav = this.closest('nav');
    if (this.tagName === 'A' && nav) {
      const i = enlaces(nav).indexOf(this as HTMLAnchorElement);
      return caja(i * (PESTANA + HUECO) - nav.scrollLeft, PESTANA);
    }
    return caja(0, 0);
  };
  restaurar = () => {
    if (rect) Object.defineProperty(proto, 'getBoundingClientRect', rect);
    if (ancho) Object.defineProperty(proto, 'scrollWidth', ancho);
    else delete (proto as unknown as Record<string, unknown>).scrollWidth;
    if (visible) Object.defineProperty(proto, 'clientWidth', visible);
    else delete (proto as unknown as Record<string, unknown>).clientWidth;
    restaurar = () => {};
  };
}

function montar(activa: 'photos' | 'trash'): HTMLElement {
  maquetar();
  host = document.createElement('div');
  document.body.appendChild(host);
  act(() => render(<Nav t={traductor('es')} locale="es" activa={activa} />, host));
  return host.querySelector('nav')!;
}

test('en Papelera, la tira se corre hasta su pestaña y no se queda en «Fotos»', () => {
  const nav = montar('trash');
  const activa = nav.querySelector<HTMLElement>('[aria-current="page"]')!;
  expect(activa.textContent).toBe('Papelera');
  const { left, right } = activa.getBoundingClientRect();
  expect(nav.scrollLeft).toBeGreaterThan(0);
  expect(left).toBeGreaterThanOrEqual(0);
  expect(right).toBeLessThanOrEqual(CABE);
});

test('lo que no cabe se difumina; la pestaña que ya se ve no mueve la tira', () => {
  const nav = montar('photos');
  expect(nav.scrollLeft).toBe(0);
  expect(nav.className).toContain('mask-image');
  // Sigue declarada como desplazamiento deliberado para el barrido de móvil.
  expect(nav.hasAttribute('data-scroll-x')).toBe(true);
});
