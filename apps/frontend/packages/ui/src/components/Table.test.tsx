/**
 * Table — una tabla que no cabe a lo ancho se puede recorrer con el teclado, y una que
 * cabe no añade una parada al tabulador. Ejecutar: `bun test`.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import { Table } from './Table.js';

if (typeof document === 'undefined') GlobalRegistrator.register();

// happy-dom no maqueta: los anchos los pone cada prueba, y el aviso de que han cambiado
// lo da este observador de mentira.
const prototipo = HTMLElement.prototype;
const originales = ['scrollWidth', 'clientWidth'].map(
  (k) => [k, Object.getOwnPropertyDescriptor(prototipo, k)] as const,
);
const observador = globalThis.ResizeObserver;
let ancho = 390;
let avisar: () => void = () => {};

function simular(tabla: number): void {
  Object.defineProperty(prototipo, 'scrollWidth', { configurable: true, get: () => tabla });
  Object.defineProperty(prototipo, 'clientWidth', { configurable: true, get: () => ancho });
  globalThis.ResizeObserver = class {
    constructor(private readonly cb: () => void) {}
    observe() {
      avisar = this.cb;
    }
    unobserve() {}
    disconnect() {}
  } as unknown as typeof ResizeObserver;
}

const host = document.createElement('div');
document.body.appendChild(host);
afterEach(() => {
  render(null, host);
  ancho = 390;
  globalThis.ResizeObserver = observador;
  for (const [k, d] of originales) {
    if (d) Object.defineProperty(prototipo, k, d);
    else Reflect.deleteProperty(prototipo, k);
  }
});

function montar(caption?: string): HTMLElement {
  act(() =>
    render(
      <Table
        columns={[{ key: 'a', header: 'Fecha', cell: (r: string) => r }]}
        rows={['3 de mayo']}
        rowKey={(r) => r}
        {...(caption ? { caption } : {})}
      />,
      host,
    ),
  );
  return host.firstElementChild as HTMLElement;
}

test('si desborda, el marco recibe el foco y dice qué tabla es; si cabe, no estorba', () => {
  simular(820);
  const marco = montar('Registro de actividad');
  expect(marco.tabIndex).toBe(0);
  expect(marco.getAttribute('role')).toBe('region');
  expect(marco.getAttribute('aria-label')).toBe('Registro de actividad');
  // Al girar el teléfono cabe entera.
  ancho = 844;
  act(() => avisar());
  expect(marco.hasAttribute('tabindex')).toBe(false);
  expect(marco.hasAttribute('role')).toBe(false);
  expect(marco.hasAttribute('aria-label')).toBe(false);
});

test('sin título no se anuncia una región sin nombre, pero se llega igual', () => {
  simular(820);
  const marco = montar();
  expect(marco.tabIndex).toBe(0);
  expect(marco.hasAttribute('role')).toBe(false);
});
