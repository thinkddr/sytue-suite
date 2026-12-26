/**
 * Smoke test de VirtualList: con 1000 items en el DOM solo debe haber una
 * VENTANA de filas (viewport + overscan), nunca las 1000. Ejecutar: `bun test`.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { expect, test } from 'bun:test';
import { render } from 'preact';
import { VirtualList } from './VirtualList.js';

// Idempotente: otro fichero de test puede haber registrado ya happy-dom.
if (typeof document === 'undefined') GlobalRegistrator.register();

// happy-dom no tiene motor de layout. Las filas se miden por sus offsets;
// el viewport del core usa clientWidth/clientHeight y se proporciona en cada caso.
// Fingimos filas de 32px (las filas del virtualizador llevan data-index).
const VIEWPORT_H = 600;
const ROW_H = 32;
Object.defineProperty(HTMLElement.prototype, 'offsetHeight', {
  get(this: HTMLElement) {
    return this.hasAttribute('data-index') ? ROW_H : VIEWPORT_H;
  },
});
Object.defineProperty(HTMLElement.prototype, 'offsetWidth', {
  get: () => 800,
});

test('VirtualList con 1000 items pinta solo una ventana de filas', async () => {
  const host = document.createElement('div');
  document.body.appendChild(host);
  const items = Array.from({ length: 1000 }, (_, i) => `fila ${i}`);
  const clientGeometry = new Map<string, PropertyDescriptor | undefined>();
  for (const [field, size] of [
    ['clientHeight', VIEWPORT_H],
    ['clientWidth', 800],
  ] as const) {
    clientGeometry.set(field, Object.getOwnPropertyDescriptor(HTMLElement.prototype, field));
    Object.defineProperty(HTMLElement.prototype, field, {
      configurable: true,
      get: () => size,
    });
  }

  try {
    render(
      <VirtualList
        items={items}
        estimateSize={ROW_H}
        renderItem={(texto) => <span>{texto}</span>}
        aria-label="lista de prueba"
      />,
      host,
    );
    // Deja correr los layout effects + el rerender que dispara onChange.
    await new Promise((r) => setTimeout(r, 20));

    const list = host.querySelector('[role="list"]');
    expect(list).not.toBeNull();

    const rows = host.querySelectorAll('[role="listitem"]');
    // Ventana esperada: ~19 visibles (600/32) + overscan 6 por lado ≈ 31.
    expect(rows.length).toBeGreaterThanOrEqual(10);
    expect(rows.length).toBeLessThan(100);

    // La ventana arranca en el primer item y el spacer reserva el alto total.
    expect(rows[0]?.textContent).toBe('fila 0');
    const spacer = list?.firstElementChild as HTMLElement;
    expect(spacer.style.height).toBe(`${1000 * ROW_H}px`);
  } finally {
    render(null, host);
    host.remove();
    for (const [field, descriptor] of clientGeometry) {
      if (descriptor) Object.defineProperty(HTMLElement.prototype, field, descriptor);
      else Reflect.deleteProperty(HTMLElement.prototype, field);
    }
  }
});

test('el padre desplaza una ventana virtual bajo una cabecera que cambia de alto', async () => {
  // No se finge el virtualizador: solo la geometría que happy-dom no calcula y
  // las notificaciones de ResizeObserver. El core real decide qué filas pinta.
  const nativeRect = HTMLElement.prototype.getBoundingClientRect;
  const nativeResizeObserver = window.ResizeObserver;
  const observers: ResizeObserverPrueba[] = [];
  class ResizeObserverPrueba implements ResizeObserver {
    readonly targets = new Set<Element>();
    readonly callback: ResizeObserverCallback;
    constructor(callback: ResizeObserverCallback) {
      this.callback = callback;
      observers.push(this);
    }
    observe(target: Element): void {
      this.targets.add(target);
    }
    unobserve(target: Element): void {
      this.targets.delete(target);
    }
    disconnect(): void {
      this.targets.clear();
    }
    notificar(target: Element): void {
      if (this.targets.has(target)) this.callback([{ target } as ResizeObserverEntry], this);
    }
  }
  window.ResizeObserver = ResizeObserverPrueba;

  const parent = document.createElement('div');
  const header = document.createElement('header');
  const host = document.createElement('div');
  parent.append(header, host);
  document.body.appendChild(parent);
  const parentRef = { current: parent };
  let headerHeight = 128;
  let count = 1000;
  const parentTop = 40;
  const borderTop = 3;
  Object.defineProperties(parent, {
    clientTop: { get: () => borderTop },
    clientHeight: { get: () => VIEWPORT_H },
    scrollHeight: { get: () => headerHeight + count * ROW_H },
  });
  parent.getBoundingClientRect = () => new DOMRect(0, parentTop, 800, VIEWPORT_H);
  parent.scrollTo = (options: ScrollToOptions | number = {}, y?: number): void => {
    parent.scrollTop = typeof options === 'number' ? (y ?? 0) : (options.top ?? 0);
    parent.dispatchEvent(new Event('scroll'));
  };
  HTMLElement.prototype.getBoundingClientRect = function () {
    if (host.contains(this) && this.parentElement?.getAttribute('role') === 'list') {
      return new DOMRect(
        0,
        parentTop + borderTop + headerHeight - parent.scrollTop,
        800,
        count * ROW_H,
      );
    }
    return nativeRect.call(this);
  };

  const pintar = () =>
    render(
      <VirtualList
        items={Array.from({ length: count }, (_, i) => `fila ${i}`)}
        estimateSize={ROW_H}
        scrollElementRef={parentRef}
        renderItem={(texto) => <span>{texto}</span>}
      />,
      host,
    );
  const first = (): HTMLElement | null => host.querySelector('[role="listitem"]');
  const esperarVentana = async (): Promise<void> => {
    const expected = Math.max(0, Math.floor((parent.scrollTop - headerHeight) / ROW_H) - 6);
    const hasta = Date.now() + 2000;
    while (Number(first()?.dataset.index) !== expected && Date.now() < hasta) {
      await new Promise((resolve) => setTimeout(resolve, 10));
    }
    expect(Number(first()?.dataset.index)).toBe(expected);
    expect(first()?.style.transform).toBe(`translateY(${expected * ROW_H}px)`);
    const content = host.querySelector('[role="list"]')?.firstElementChild;
    if (!(content instanceof HTMLElement)) throw new Error('Falta el contenido de la lista');
    expect(content.style.height).toBe(`${count * ROW_H}px`);
    expect(host.querySelectorAll('[role="listitem"]').length).toBeLessThan(100);
  };

  try {
    // La lista puede montarse tras una petición, con el padre YA desplazado.
    parent.scrollTop = headerHeight + 500 * ROW_H;
    pintar();
    await esperarVentana();
    expect(parent.scrollTop).toBe(128 + 500 * ROW_H);
    const list = host.querySelector('[role="list"]') as HTMLElement;
    expect(list.classList.contains('overflow-y-auto')).toBe(false);
    expect(list.classList.contains('overscroll-contain')).toBe(false);
    expect(list.classList.contains('h-full')).toBe(false);
    expect(list.scrollTop).toBe(0);

    // Una plantilla/cabecera crece sin que la lista ni el viewport cambien de alto.
    headerHeight = 320;
    for (const observer of observers) observer.notificar(header);
    await esperarVentana();

    // Cambiar orientación/ancho puede mover el origen sin un evento scroll.
    headerHeight = 384;
    window.dispatchEvent(new Event('resize'));
    await esperarVentana();

    // Cambiar el número de columnas cambia las filas, pero no crea otra ventana.
    count = 500;
    pintar();
    parent.scrollTop = headerHeight + 200 * ROW_H;
    parent.dispatchEvent(new Event('scroll'));
    await esperarVentana();
  } finally {
    render(null, host);
    parent.remove();
    HTMLElement.prototype.getBoundingClientRect = nativeRect;
    window.ResizeObserver = nativeResizeObserver;
  }
});

test('keepMounted pinta la fila pedida aunque caiga fuera de la ventana', async () => {
  // La parada de Tab de una lista itinerante: si la fila del cursor se desmonta al
  // desplazar, Tab se salta la lista entera.
  const host = document.createElement('div');
  document.body.appendChild(host);
  const items = Array.from({ length: 1000 }, (_, i) => `fila ${i}`);
  const clientGeometry = new Map<string, PropertyDescriptor | undefined>();
  for (const [field, size] of [
    ['clientHeight', VIEWPORT_H],
    ['clientWidth', 800],
  ] as const) {
    clientGeometry.set(field, Object.getOwnPropertyDescriptor(HTMLElement.prototype, field));
    Object.defineProperty(HTMLElement.prototype, field, {
      configurable: true,
      get: () => size,
    });
  }

  try {
    render(
      <VirtualList
        items={items}
        estimateSize={ROW_H}
        keepMounted={900}
        renderItem={(texto) => <span>{texto}</span>}
        aria-label="lista de prueba"
      />,
      host,
    );
    await new Promise((r) => setTimeout(r, 20));

    const rows = [...host.querySelectorAll<HTMLElement>('[role="listitem"]')];
    expect(rows.length).toBeLessThan(100);
    expect(rows[0]?.textContent).toBe('fila 0');
    // La fila 900 está, al final y en su sitio: no en mitad de la ventana.
    const lejana = rows.at(-1);
    expect(lejana?.textContent).toBe('fila 900');
    expect(lejana?.getAttribute('aria-posinset')).toBe('901');
    expect(lejana?.style.transform).toBe(`translateY(${900 * ROW_H}px)`);

    // Un índice fuera de rango no pinta nada de más.
    render(
      <VirtualList
        items={items}
        estimateSize={ROW_H}
        keepMounted={5000}
        renderItem={(texto) => <span>{texto}</span>}
        aria-label="lista de prueba"
      />,
      host,
    );
    await new Promise((r) => setTimeout(r, 20));
    expect(host.querySelector('[aria-posinset="5001"]')).toBeNull();
  } finally {
    render(null, host);
    host.remove();
    for (const [field, descriptor] of clientGeometry) {
      if (descriptor) Object.defineProperty(HTMLElement.prototype, field, descriptor);
      else Reflect.deleteProperty(HTMLElement.prototype, field);
    }
  }
});

test('isSeparator: las cabeceras van con role="presentation" y no cuentan en posinset', async () => {
  // Las cabeceras A–Z de Contacts (CONT-05): «Ana, 1 de 3» y no «Ana, 2 de 5».
  // VISTO EN ROJO (2026-11-12): sin `isSeparator`, la cabecera era un listitem más y
  // descolocaba la cuenta de todas las filas.
  const host = document.createElement('div');
  document.body.appendChild(host);
  const items = ['A', 'Ana', 'Alba', 'B', 'Bea'];
  const separa = (i: number): boolean => items[i]?.length === 1;
  const clientGeometry = new Map<string, PropertyDescriptor | undefined>();
  for (const [field, size] of [
    ['clientHeight', VIEWPORT_H],
    ['clientWidth', 800],
  ] as const) {
    clientGeometry.set(field, Object.getOwnPropertyDescriptor(HTMLElement.prototype, field));
    Object.defineProperty(HTMLElement.prototype, field, {
      configurable: true,
      get: () => size,
    });
  }

  try {
    render(
      <VirtualList
        items={items}
        estimateSize={ROW_H}
        isSeparator={separa}
        renderItem={(texto) => <span>{texto}</span>}
        aria-label="lista de prueba"
      />,
      host,
    );
    await new Promise((r) => setTimeout(r, 20));

    const elementos = [...host.querySelectorAll<HTMLElement>('[role="listitem"]')];
    expect(elementos.map((e) => e.textContent)).toEqual(['Ana', 'Alba', 'Bea']);
    expect(elementos.map((e) => e.getAttribute('aria-posinset'))).toEqual(['1', '2', '3']);
    expect(elementos.every((e) => e.getAttribute('aria-setsize') === '3')).toBe(true);

    const cabeceras = [...host.querySelectorAll<HTMLElement>('[role="presentation"]')];
    expect(cabeceras.map((e) => e.textContent)).toEqual(['A', 'B']);
    expect(cabeceras.some((e) => e.hasAttribute('aria-posinset'))).toBe(false);
    expect(cabeceras.some((e) => e.hasAttribute('aria-setsize'))).toBe(false);

    // En un árbol, cada fila es la que se pinta dentro: la de la lista no se cuenta.
    render(
      <VirtualList
        items={items}
        estimateSize={ROW_H}
        role="tree"
        itemRole="presentation"
        renderItem={(texto) => <span role="treeitem">{texto}</span>}
      />,
      host,
    );
    await new Promise((r) => setTimeout(r, 20));
    const filas = [...host.querySelectorAll<HTMLElement>('[role="treeitem"]')];
    expect(filas).toHaveLength(items.length);
    for (const { parentElement: fila } of filas) {
      expect(fila!.getAttribute('role')).toBe('presentation');
      expect(fila!.hasAttribute('aria-posinset') || fila!.hasAttribute('aria-setsize')).toBe(false);
    }
  } finally {
    render(null, host);
    host.remove();
    for (const [field, descriptor] of clientGeometry) {
      if (descriptor) Object.defineProperty(HTMLElement.prototype, field, descriptor);
      else Reflect.deleteProperty(HTMLElement.prototype, field);
    }
  }
});
