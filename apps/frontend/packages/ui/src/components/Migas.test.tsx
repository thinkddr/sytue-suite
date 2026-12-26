/**
 * Migas — la ruta pliega los niveles intermedios en «…» cuando no cabe, y solo
 * entonces: una ruta que cabe no cambia. happy-dom no maqueta, así que el ancho del
 * `<nav>` (el hueco) y el de la copia invisible (lo que la ruta pediría) se fingen.
 * Ejecutar: `bun test`.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterAll, afterEach, beforeAll, expect, test } from 'bun:test';
import { render } from 'preact';
import type { VNode } from 'preact';
import { act } from 'preact/test-utils';
import { I18nProvider } from '@sytue/i18n/preact';
import { Migas, pliegueDeMigas, SUELO_EN_EM, topeDelActual, type Miga } from './Migas.js';

if (typeof document === 'undefined') GlobalRegistrator.register();

/** Los efectos de Preact corren «tras el pintado»; en happy-dom, con un setTimeout. */
const tick = (): Promise<void> => new Promise((r) => setTimeout(r, 50));

let hueco = 1000;
let natural = 300;
const observadores: (() => void)[] = [];
const rectOriginal = HTMLElement.prototype.getBoundingClientRect;
const rectPropio = Object.hasOwn(HTMLElement.prototype, 'getBoundingClientRect');
const roOriginal = globalThis.ResizeObserver;

beforeAll(() => {
  HTMLElement.prototype.getBoundingClientRect = function (this: HTMLElement): DOMRect {
    const r = rectOriginal.call(this);
    if (this.tagName === 'NAV') return { ...r.toJSON(), width: hueco } as DOMRect;
    if (this.classList.contains('w-max')) return { ...r.toJSON(), width: natural } as DOMRect;
    return r;
  };
  globalThis.ResizeObserver = class {
    constructor(private cb: () => void) {}
    observe(): void {
      observadores.push(this.cb);
    }
    unobserve(): void {}
    disconnect(): void {
      const i = observadores.indexOf(this.cb);
      if (i >= 0) observadores.splice(i, 1);
    }
  } as unknown as typeof ResizeObserver;
});

afterAll(() => {
  // Sin dejar un método propio donde no lo había: otro fichero de test puede fingir el
  // de Element y tiene que seguir viéndose.
  if (rectPropio) HTMLElement.prototype.getBoundingClientRect = rectOriginal;
  else delete (HTMLElement.prototype as { getBoundingClientRect?: unknown }).getBoundingClientRect;
  globalThis.ResizeObserver = roOriginal;
});

const hosts: HTMLElement[] = [];
afterEach(() => {
  for (const host of hosts.splice(0)) {
    render(null, host);
    host.remove();
  }
  observadores.length = 0;
});

async function montar(children: VNode): Promise<HTMLElement> {
  const host = document.body.appendChild(document.createElement('div'));
  hosts.push(host);
  await act(async () => {
    render(<I18nProvider locale="es">{children}</I18nProvider>, host);
    await tick();
  });
  return host;
}

const NOMBRES = [
  'Mi unidad',
  'Proyectos',
  'Clientes',
  'Acme',
  'Contratos',
  '2026',
  'Firmados',
  'Anexos',
];

function ruta(n: number, visitados: string[] = []): Miga[] {
  return NOMBRES.slice(0, n).map((nombre) => ({
    clave: nombre,
    nombre,
    onIr: () => visitados.push(nombre),
  }));
}

/** Lo que se lee de la ruta visible: los botones del `<nav>`, fuera de la copia. */
const leido = (h: HTMLElement): string[] =>
  [...h.querySelectorAll<HTMLButtonElement>('nav button')]
    .filter((b) => !b.closest('[aria-hidden="true"]'))
    .map((b) => b.textContent ?? '');

test('el pliegue deja raíz, padre y actual, y esconde lo de en medio', () => {
  expect(pliegueDeMigas(8, true)).toEqual({ visibles: [0, 6, 7], ocultos: [1, 2, 3, 4, 5] });
  expect(pliegueDeMigas(8, false).ocultos).toEqual([]);
  // Con tres niveles no hay nada entre la raíz y el padre: no se pliega nunca.
  expect(pliegueDeMigas(3, true)).toEqual({ visibles: [0, 1, 2], ocultos: [] });
});

test('a 360 px, ocho niveles se leen «Mi unidad › … › padre › actual»', async () => {
  hueco = 360;
  natural = 820;
  const h = await montar(<Migas label="Ruta" migas={ruta(8)} />);
  expect(leido(h)).toEqual(['Mi unidad', '…', 'Firmados', 'Anexos']);
  const actual = h.querySelector('nav button[aria-current="page"]');
  expect(actual?.textContent).toBe('Anexos');
  const puntos = [...h.querySelectorAll('button')].find((b) => b.textContent === '…')!;
  expect(puntos.getAttribute('aria-label')).toBe('Mostrar las carpetas ocultas');
  expect(puntos.getAttribute('aria-haspopup')).toBe('menu');
});

test('el «…» abre los niveles ocultos y cada uno lleva a su carpeta', async () => {
  hueco = 360;
  natural = 820;
  const visitados: string[] = [];
  const h = await montar(<Migas label="Ruta" migas={ruta(8, visitados)} />);
  const puntos = [...h.querySelectorAll('button')].find((b) => b.textContent === '…')!;
  await act(async () => {
    puntos.click();
    await tick();
  });
  const menu = document.querySelector<HTMLElement>('[role="menu"]')!;
  expect(menu.getAttribute('aria-label')).toBe('Mostrar las carpetas ocultas');
  const items = [...menu.querySelectorAll<HTMLButtonElement>('[role="menuitem"]')];
  expect(items.map((b) => b.textContent)).toEqual([
    'Proyectos',
    'Clientes',
    'Acme',
    'Contratos',
    '2026',
  ]);
  await act(async () => {
    items[2]!.click();
    await tick();
  });
  expect(visitados).toEqual(['Acme']);
  expect(document.querySelector('[role="menu"]')).toBeNull();
});

test('una ruta que cabe no se pliega, y se despliega al ensancharse el hueco', async () => {
  hueco = 1000;
  natural = 820;
  const h = await montar(<Migas label="Ruta" migas={ruta(8)} />);
  expect(leido(h)).toEqual(NOMBRES);

  hueco = 360;
  await act(async () => {
    observadores.forEach((cb) => cb());
    await tick();
  });
  expect(leido(h)).toEqual(['Mi unidad', '…', 'Firmados', 'Anexos']);

  hueco = 900;
  await act(async () => {
    observadores.forEach((cb) => cb());
    await tick();
  });
  expect(leido(h)).toEqual(NOMBRES);
});

test('una ruta de tres niveles no se pliega aunque no quepa', async () => {
  hueco = 50;
  natural = 820;
  const h = await montar(<Migas label="Ruta" migas={ruta(3)} />);
  expect(leido(h)).toEqual(['Mi unidad', 'Proyectos', 'Clientes']);
});

test('una ruta de dos niveles no lleva copia de medida ni cambia su marcado', async () => {
  // Con dos niveles el padre es la raíz, que no cede: no hay reparto que medir.
  // VISTO EN ROJO (2026-12-05) midiendo desde dos niveles: salía la copia.
  hueco = 50;
  natural = 820;
  const h = await montar(<Migas label="Ruta" migas={ruta(2)} />);
  expect(leido(h)).toEqual(['Mi unidad', 'Proyectos']);
  expect(h.querySelector('[aria-hidden="true"] .w-max')).toBeNull();
  expect(h.querySelector('nav')!.classList.contains('relative')).toBe(false);
  const actual = h.querySelector('nav button[aria-current="page"]')!.parentElement!;
  expect(actual.classList.contains('min-w-0')).toBe(true);
  // Con el dedo, 44 de alto devolviendo en margen lo que gana: la línea mide lo mismo.
  const segmento = h.querySelector('nav button')!;
  expect(segmento.classList.contains('pointer-coarse:py-[11px]')).toBe(true);
  expect(segmento.classList.contains('pointer-coarse:-my-[7px]')).toBe(true);
});

// VISTO EN ROJO (2026-12-05) quitando el `Math.min(padre, suelo)`: con un padre más corto
// que su suelo salía 70 y no 80.
test('el tope del actual: primero cede el padre hasta su suelo, luego el actual', () => {
  // El padre da hasta 110 (150 sobre un suelo de 40): con 30 de déficit, no se acota.
  expect(topeDelActual(30, 150, 60, 40)).toBeNull();
  expect(topeDelActual(110, 150, 60, 40)).toBeNull();
  // Con 150, el padre se queda en 40 y el actual pone los 40 que faltan.
  expect(topeDelActual(150, 150, 200, 40)).toBe(160);
  // Un padre más corto que el suelo no da nada: todo lo pone el actual.
  expect(topeDelActual(20, 30, 100, 40)).toBe(80);
  // Y el actual no baja de cero.
  expect(topeDelActual(500, 150, 100, 40)).toBe(0);
});

/**
 * Anchos fingidos de la copia invisible con la letra de la suite: un rótulo es su `px-2`
 * (7 + 7) y 7 px por letra; un nivel, su rótulo más el galón (14) y el hueco (2) si no es
 * la raíz; el «…», 40.
 */
const rotuloDe = (nombre: string): number => 14 + 7 * nombre.length;
const PUNTOS = 40;
const estiloFingido = {
  fontSize: '12px',
  paddingLeft: '7px',
  paddingRight: '7px',
  columnGap: '2px',
} as CSSStyleDeclaration;

async function conAnchosFingidos(
  prueba: (rect: typeof HTMLElement.prototype.getBoundingClientRect) => Promise<void>,
): Promise<void> {
  const rectPrevio = HTMLElement.prototype.getBoundingClientRect;
  const estiloPrevio = globalThis.getComputedStyle;
  const rect = function (this: HTMLElement): DOMRect {
    const r = rectPrevio.call(this);
    const nivel = this.closest<HTMLElement>('[data-nivel]');
    if (nivel === this) {
      const i = Number(this.dataset.nivel);
      const w = rotuloDe(this.textContent ?? '') + (i > 0 ? 16 : 0);
      return { ...r.toJSON(), width: w } as DOMRect;
    }
    if (nivel && this === nivel.lastElementChild) {
      return { ...r.toJSON(), width: rotuloDe(this.textContent ?? '') } as DOMRect;
    }
    if (this.classList.contains('inline-flex') && this.closest('[aria-hidden="true"]')) {
      return { ...r.toJSON(), width: PUNTOS } as DOMRect;
    }
    return r;
  };
  HTMLElement.prototype.getBoundingClientRect = rect;
  globalThis.getComputedStyle = (() => estiloFingido) as typeof getComputedStyle;
  try {
    await prueba(rect);
  } finally {
    HTMLElement.prototype.getBoundingClientRect = rectPrevio;
    globalThis.getComputedStyle = estiloPrevio;
  }
}

/** Lo que pide la ruta entera con esos anchos: sus niveles y los huecos de 2 entre ellos. */
const naturalDe = (nombres: string[]): number =>
  nombres.reduce((s, n, i) => s + rotuloDe(n) + (i > 0 ? 16 : 0), 0) + 2 * (nombres.length - 1);

// VISTO EN ROJO (2026-12-05) con el reparto de antes: el actual llevaba `min-w-0` y
// cedía con el padre en proporción, sin tope.
test('plegada, el actual no cede mientras el padre pueda: es `shrink-0` y sin tope', async () => {
  await conAnchosFingidos(async () => {
    // Visible: «Mi unidad» 77, «…» 40, «Firmados» 86, «Anexos» 72 y tres huecos: 281.
    // En 260 faltan 21, y el padre puede dar 32 (70 sobre su suelo de 14 + 2 em = 38).
    hueco = 260;
    natural = naturalDe(NOMBRES);
    const h = await montar(<Migas label="Ruta" migas={ruta(8)} />);
    expect(leido(h)).toEqual(['Mi unidad', '…', 'Firmados', 'Anexos']);
    const actual = h.querySelector<HTMLElement>('nav button[aria-current="page"]')!;
    expect(actual.parentElement!.classList.contains('shrink-0')).toBe(true);
    expect(actual.style.maxWidth).toBe('');
    const padre = [...h.querySelectorAll('nav button')].find((b) => b.textContent === 'Firmados')!;
    expect(padre.parentElement!.classList.contains('min-w-0')).toBe(true);
  });
});

// VISTO EN ROJO (2026-12-05) con el reparto de antes: sin tope, el padre seguía cediendo
// por debajo de su suelo.
test('si ni con el padre en su suelo cabe, el actual se acota a lo que queda', async () => {
  await conAnchosFingidos(async () => {
    // En 220 faltan 61: el padre da 32 y el actual (56) los otros 29, así que mide 27.
    hueco = 220;
    natural = naturalDe(NOMBRES);
    expect(SUELO_EN_EM).toBe(2);
    const h = await montar(<Migas label="Ruta" migas={ruta(8)} />);
    const actual = h.querySelector<HTMLElement>('nav button[aria-current="page"]')!;
    expect(actual.style.maxWidth).toBe('27px');

    // Al ensancharse el hueco, el tope se va.
    hueco = 2000;
    await act(async () => {
      observadores.forEach((cb) => cb());
      await tick();
    });
    expect(actual.style.maxWidth).toBe('');
  });
});

test('la copia de medida no se anuncia ni se puede pulsar', async () => {
  hueco = 1000;
  natural = 300;
  const h = await montar(<Migas label="Ruta" migas={ruta(5)} />);
  const copia = h.querySelector<HTMLElement>('nav > [aria-hidden="true"]')!;
  expect(copia.querySelector('button')).toBeNull();
  expect(copia.classList.contains('invisible')).toBe(true);
  expect(copia.classList.contains('overflow-hidden')).toBe(true);
});

test('plegada, el `<nav>` conserva la base de la ruta entera y desplegada no lleva estilo', async () => {
  // Sin esa base, en una cabecera `flex-wrap` la ruta plegada subía a compartir línea,
  // su hueco menguaba y ya no se desplegaba aunque entera cupiese en su propia línea.
  hueco = 360;
  natural = 820;
  const h = await montar(<Migas label="Ruta" migas={ruta(8)} />);
  expect(h.querySelector<HTMLElement>('nav')!.style.flexBasis).toBe('820px');

  hueco = 1000;
  await act(async () => {
    observadores.forEach((cb) => cb());
    await tick();
  });
  expect(leido(h)).toEqual(NOMBRES);
  expect(h.querySelector('nav')!.getAttribute('style')).toBeNull();
});
