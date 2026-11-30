/**
 * Tests de Tabs — la tira que no cabe: avisa por el lado que esconde pestañas y no mueve
 * la página al montar. happy-dom no maqueta, así que las medidas de la tira se le ponen a
 * mano; el efecto se mira en un navegador (ocho pestañas en 640 px: antes acababan en el
 * hueco entre dos, sin aviso). Ejecutar: `bun test`.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import {
  MASCARA_SCROLL_X,
  MASCARA_SCROLL_X_AMBOS,
  MASCARA_SCROLL_X_INICIO,
} from '../lib/scrollX.js';
import { Tabs } from './Tabs.js';

// Idempotente: otro fichero de test puede haber registrado ya happy-dom.
if (typeof document === 'undefined') GlobalRegistrator.register();

const ITEMS = ['Organizaciones', 'Administradores', 'Planes', 'Registro', 'Ajustes'].map(
  (label) => ({
    id: label,
    label,
    content: <p>{label}</p>,
  }),
);

/** Monta las pestañas con una tira de `cabe` px que mide `mide`. */
function montar(cabe: number, mide: number): { host: HTMLElement; tira: HTMLElement } {
  const host = document.createElement('div');
  document.body.appendChild(host);
  act(() => {
    render(<Tabs items={ITEMS} label="Plataforma" />, host);
  });
  const tira = host.querySelector<HTMLElement>('[role="tablist"]')!;
  Object.defineProperty(tira, 'clientWidth', { configurable: true, get: () => cabe });
  Object.defineProperty(tira, 'scrollWidth', { configurable: true, get: () => mide });
  return { host, tira };
}

function correr(tira: HTMLElement, x: number): void {
  act(() => {
    tira.scrollLeft = x;
    tira.dispatchEvent(new Event('scroll'));
  });
}

test('la tira que cabe no lleva máscara', () => {
  const { host, tira } = montar(640, 640);
  correr(tira, 0);
  expect(tira.className).not.toContain('mask-image');
  // Y sigue marcada como desplazamiento deliberado para el barrido de móvil.
  expect(tira.hasAttribute('data-scroll-x')).toBe(true);
  render(null, host);
  host.remove();
});

test('la tira que no cabe se difumina por el lado que esconde pestañas', () => {
  const { host, tira } = montar(640, 984);
  // En reposo, lo escondido está a la derecha.
  correr(tira, 0);
  expect(tira.className).toContain(MASCARA_SCROLL_X);
  // A medio camino, por los dos lados.
  correr(tira, 120);
  expect(tira.className).toContain(MASCARA_SCROLL_X_AMBOS);
  // Al final, solo a la izquierda: lo primero no «se ha ido», está detrás.
  correr(tira, 344);
  expect(tira.className).toContain(MASCARA_SCROLL_X_INICIO);
  expect(tira.className).not.toContain(MASCARA_SCROLL_X_AMBOS);
  // La pestaña elegida no se queda bajo el difuminado: 32 px de margen de desplazamiento.
  expect(tira.className.split(/\s+/)).toContain('scroll-px-8');
  render(null, host);
  host.remove();
});

test('montar no desplaza la página; cambiar de pestaña sí la trae a la vista', () => {
  const llamadas: string[] = [];
  const original = HTMLElement.prototype.scrollIntoView;
  HTMLElement.prototype.scrollIntoView = function (this: HTMLElement) {
    llamadas.push(this.textContent ?? '');
  };
  try {
    const { host } = montar(640, 984);
    // Era un estado y no un ref: el efecto corría dos veces al cargar y la segunda ya
    // desplazaba, que es justo lo que el propio componente dice no hacer.
    expect(llamadas).toEqual([]);
    act(() => {
      host.querySelectorAll<HTMLElement>('[role="tab"]')[3]!.click();
    });
    expect(llamadas).toEqual(['Registro']);
    render(null, host);
    host.remove();
  } finally {
    HTMLElement.prototype.scrollIntoView = original;
  }
});
