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
  anchoFundidoFin,
  MASCARA_SCROLL_X,
  MASCARA_SCROLL_X_AMBOS,
  MASCARA_SCROLL_X_INICIO,
  mascaraScrollX,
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

// Toda tira con flechas pasa por aquí: el botón al que se llega con el tabulador no queda
// debajo de la de ese lado (pasó en el redactor de Rooms, test/e2e/superposiciones.mjs).
test('la máscara reserva el sitio de la flecha por el lado que esconde algo', () => {
  const margen = (antes: boolean, queda: boolean): string | undefined =>
    (mascaraScrollX(antes, queda) || '').split(' ').find((c) => c.startsWith('scroll-p'));
  expect(margen(true, true)).toBe('scroll-px-8');
  expect(margen(true, false)).toBe('scroll-pl-8');
  expect(margen(false, true)).toBe('scroll-pr-8');
  expect(margen(false, false)).toBeUndefined();
});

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

test('con puntero, la tira que no cabe lleva una flecha por cada lado que esconde, que la corre', () => {
  const { host, tira } = montar(640, 1600);
  const pasos: number[] = [];
  tira.scrollBy = ((o: ScrollToOptions) => {
    pasos.push(o.left ?? 0);
    tira.scrollLeft += o.left ?? 0;
    tira.dispatchEvent(new Event('scroll'));
  }) as typeof tira.scrollBy;
  correr(tira, 0);
  const flecha = (lado: 'inicio' | 'fin') =>
    host.querySelector<HTMLButtonElement>(`[data-flecha-tira="${lado}"]`);
  expect(flecha('inicio')).toBeNull();
  // Fuera del tabulador y del árbol accesible: con el teclado la tira ya se corre a la
  // pestaña enfocada, y la flecha es solo del ratón (`pointer-fine`).
  expect(flecha('fin')?.tabIndex).toBe(-1);
  expect(flecha('fin')?.getAttribute('aria-hidden')).toBe('true');
  expect(flecha('fin')?.className).toContain('pointer-fine:');
  // No vive DENTRO de la tira: se desplazaría con ella y la máscara la borraría.
  expect(tira.contains(flecha('fin'))).toBe(false);

  act(() => flecha('fin')!.click());
  // Casi un ancho: lo que estaba cortado bajo el difuminado (24 px) queda entero.
  expect(pasos).toEqual([640 - 48]);
  expect(flecha('inicio')).not.toBeNull();
  act(() => flecha('inicio')!.click());
  expect(pasos[1]).toBe(-(640 - 48));
  correr(tira, 1600 - 640);
  expect(flecha('fin')).toBeNull();
  render(null, host);
  host.remove();
});

// LA TIRA NO ACABA EN EL CANTO DE UNA PESTAÑA. Si acaba justo en él —o en el hueco de
// después—, esa pestaña se lee entera bajo el difuminado y la fila parece acabar ahí (la
// cinta de CertiPDF a 390: 282 px de tira, «Organizar» de 206 a 283,5). El difuminado se
// alarga entonces hasta la mitad de esa pestaña (`--sytue-fundido-fin`), que se lee
// cortada; es `ui.anchoFundidoFin` en Fyne.
test('si la tira acaba en el canto de una pestaña, el difuminado llega a su mitad', () => {
  const cinta: [number, number][] = [
    [0, 55.2],
    [57.2, 118.4],
    [120.4, 204.4],
    [206.4, 283.5],
    [285.5, 345.8],
  ];
  expect(anchoFundidoFin(cinta, 282)).toBeGreaterThanOrEqual(282 - (206.4 + 283.5) / 2 - 0.01);
  expect(anchoFundidoFin(cinta, 210)).toBe(24);
  expect(anchoFundidoFin([[0, 500]], 282)).toBe(24);

  const { host, tira } = montar(282, 346);
  const pestanas = [...tira.querySelectorAll<HTMLElement>('[role="tab"]')];
  tira.getBoundingClientRect = () => ({ left: 0, right: 282, width: 282 }) as DOMRect;
  pestanas.forEach((p, i) => {
    const [a, b] = cinta[i]!;
    p.getBoundingClientRect = () => ({ left: a, right: b, width: b - a }) as DOMRect;
  });
  correr(tira, 0);
  const ancho = parseFloat(tira.style.getPropertyValue('--sytue-fundido-fin'));
  expect(ancho).toBeGreaterThanOrEqual(282 - (206.4 + 283.5) / 2 - 0.01);
  expect(tira.className).toContain('--sytue-fundido-fin');
  render(null, host);
  host.remove();
});
