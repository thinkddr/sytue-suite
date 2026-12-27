/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los textos de la página: elegirlos, moverlos, cambiarles el ancho y la letra, y escribir en
 * ellos. Lo que mide el navegador —por dónde se parte un renglón— no se ve aquí.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, beforeEach, describe, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import { vistaConGuias } from '../../test/guias-de-prueba';
import { docsT } from '../i18n';
import type { Pagina } from './api';
import type { Elegidos } from './dePagina';
import {
  tramosDe,
  type Borrador,
  type CambioDeTexto,
  type Escrito,
  type TextoDePagina,
} from './textosDePagina';
import { TextosEnPagina, textoCercano } from './TextosEnPagina';
import type { ModoDeLectura } from './visor';
import { VistaContext } from './vista';

if (typeof document === 'undefined') GlobalRegistrator.register();

const t = docsT('es');
const hoja = { numero: 2, ancho: 400, alto: 600, rotacion: 0, caja: [0, 0, 400, 600] } as Pagina;
const bloque = (id: string, mas: Partial<TextoDePagina> = {}): TextoDePagina => ({
  id,
  pagina: 1,
  texto: `texto ${id}`,
  rect: [50, 480, 150, 500],
  ancho: 100,
  alto: 20,
  tamano: 10,
  color: '#000000',
  interlineado: 12,
  alinear: 'izquierda',
  ...mas,
});
const suyos: TextoDePagina[] = [
  bloque('a'),
  // Debajo del primero y más grande: solo se coge por donde no está el otro.
  bloque('b', { rect: [40, 400, 240, 510], ancho: 200, alto: 110, negrita: true }),
  bloque('c', { rect: [300, 300, 320, 400], giro: 90, tamano: 12, color: '#336699' }),
  bloque('d', { rect: [50, 100, 150, 120], solo_mover: 'escritura' }),
];
let hay = suyos;
let enOtras: ReadonlyMap<number, readonly TextoDePagina[]> = new Map();
let zoomActual = 1;
let host: HTMLDivElement;
let elegidos: Elegidos | null = null;
let borrador: Borrador | null = null;
let escrito: Escrito = { texto: '', tramos: [] };
let hecho: string[] = [];
let cambios: { cambio: CambioDeTexto; parte?: readonly [number, number] | undefined }[] = [];
let acomodados: (readonly { id: string; mover: [number, number] }[])[] = [];
let sale: Promise<boolean> = Promise.resolve(true);
let viejos = false;
let pagina = hoja;
let modo: ModoDeLectura = 'normal';
/** Las guías verticales que hay en la página: lo que se arrastra cae en ellas. */
let guias: number[] = [];
/** «Elegir varios» puesto. */
let varios = false;

const pintar = (): void => {
  void act(() => {
    render(
      <VistaContext.Provider value={vistaConGuias(() => guias, { modo, varios })}>
        <div data-pagina="2">
          <div data-dibujo>
            <svg>
              <text aria-hidden="true" transform="matrix(1 0 0 1 50 110)" x="0 5" y="0">
                ab
              </text>
            </svg>
          </div>
          <TextosEnPagina
            pagina={pagina}
            zoom={zoomActual}
            svg="<svg/>"
            textos={{
              de: (n) => (n === 1 ? hay : enOtras.get(n)),
              todos: () => [...hay, ...[...enOtras.values()].flat()],
              viejos,
              elegidos,
              elegir: (e) => void (elegidos = e),
              borrador,
              cambiar: (cambio, parte) => {
                cambios.push({ cambio, ...(parte ? { parte: [...parte] } : {}) });
                return sale;
              },
              acomodar: (movs) => {
                acomodados = [...acomodados, movs];
                return sale;
              },
              partir: (en) => {
                hecho.push(`partir ${en}`);
                return Promise.resolve(true);
              },
              escribir: (b, punto) =>
                void hecho.push(`escribir ${b.id} ${punto ? 'ahí' : 'al final'}`),
              nuevo: () => undefined,
              escrito: () => escrito,
              anotar: (e) => void (escrito = e),
              hayCambios: () => true,
              cerrar: (luego) => {
                hecho.push(`cerrar ${luego === undefined ? '' : JSON.stringify(luego)}`.trim());
                return Promise.resolve(true);
              },
              cancelar: () => void hecho.push('cancelar'),
              soltar: () => undefined,
            }}
            trabajando={false}
            t={t}
          />
        </div>
      </VistaContext.Provider>,
      host,
    );
  });
};
const el = <T extends Element = HTMLElement>(q: string): T => host.querySelector<T>(q)!;
const conFoco = (id: string) => el<SVGRectElement>(`[data-bloque="${id}"]`);
const conPuntero = (id: string) => el<SVGRectElement>(`[data-texto="${id}"]`);
const campo = () => el('[role="textbox"]');
const con = (...ids: string[]): void => {
  elegidos = ids.length > 0 ? { pagina: 1, ids } : null;
  pintar();
};
const abrir = (b: TextoDePagina, mas: Partial<Borrador> = {}): void => {
  escrito = { texto: b.texto, tramos: tramosDe(b) };
  borrador = { clave: 1, bloque: b, version: 0, ...mas };
  elegidos = { pagina: 1, ids: [b.id] };
  pintar();
};
const tecla = (e: Element, key: string, mas: KeyboardEventInit = {}): KeyboardEvent => {
  const ev = new KeyboardEvent('keydown', { key, bubbles: true, cancelable: true, ...mas });
  act(() => void e.dispatchEvent(ev));
  return ev;
};
const puntero = (
  e: Element,
  tipo: string,
  x: number,
  y: number,
  mas: PointerEventInit = {},
): void => {
  act(() => {
    e.dispatchEvent(
      new PointerEvent(`pointer${tipo}`, {
        bubbles: true,
        cancelable: true,
        pointerId: 1,
        isPrimary: true,
        pointerType: 'mouse',
        clientX: x,
        clientY: y,
        ...mas,
      }),
    );
  });
};
const arrastrar = async (e: Element, dx: number, dy: number, mas: PointerEventInit = {}) => {
  puntero(e, 'down', 50, 90, mas);
  puntero(e, 'move', 50 + dx, 90 + dy, mas);
  puntero(e, 'up', 50 + dx, 90 + dy, mas);
  await act(async () => {
    await sale;
  });
};
const boton = (texto: string): HTMLButtonElement => {
  const b = [...host.querySelectorAll('button')].find(
    (x) => (x.getAttribute('aria-label') ?? x.textContent) === texto,
  );
  if (!b) throw new Error(`no hay «${texto}»`);
  return b;
};
const entrada = (clave: Parameters<typeof t>[0]) =>
  el<HTMLInputElement>(`[role="toolbar"] [aria-label="${t(clave)}"]`);
const poner = (e: HTMLInputElement | HTMLSelectElement, valor: string): void => {
  act(() => {
    e.value = valor;
    e.dispatchEvent(new Event('change', { bubbles: true }));
  });
};
const seleccionar = (desde: [Node, number], hasta: [Node, number]): void => {
  act(() => {
    document.getSelection()!.setBaseAndExtent(...desde, ...hasta);
    document.dispatchEvent(new Event('selectionchange'));
  });
};

const opciones = () => [...document.querySelectorAll<HTMLElement>('[role="menuitemradio"]')];
const comoDice = (x: Element) => x.querySelector('span:not([aria-hidden])')!.textContent;
/** Abre el menú de las listas, y lo que hay en él. */
const deLista = (): [string, string | null][] => {
  act(() => boton(t('pdf.block.list')).click());
  return opciones().map((x) => [comoDice(x), x.getAttribute('aria-checked')]);
};
const enLista = (rotulo: string): void => {
  if (opciones().length === 0) deLista();
  act(() => {
    opciones()
      .find((x) => comoDice(x) === rotulo)!
      .click();
  });
};
/** Hace las órdenes del navegador de verdad sobre lo seleccionado, y las apunta. */
const conOrdenes = (hacer: (mandado: [string, string | undefined][]) => void): void => {
  const [antes, mandado] = [document.execCommand, [] as [string, string | undefined][]];
  document.execCommand = (orden, _, valor) => {
    mandado.push([orden, valor]);
    const r = document.getSelection()!.getRangeAt(0);
    let nodo = r.startContainer;
    if (nodo.nodeType !== Node.TEXT_NODE) nodo = nodo.appendChild(document.createTextNode(''));
    const [desde, hasta] = [r.startOffset, r.endContainer === nodo ? r.endOffset : r.startOffset];
    nodo.nodeValue = nodo.nodeValue!.slice(0, desde) + (valor ?? '') + nodo.nodeValue!.slice(hasta);
    const cursor = desde + (valor ?? '').length;
    document.getSelection()!.setBaseAndExtent(nodo, cursor, nodo, cursor);
    campo().dispatchEvent(new Event('input', { bubbles: true }));
    return true;
  };
  try {
    hacer(mandado);
  } finally {
    document.execCommand = antes;
  }
};
const cursor = (): [number, number] => {
  const r = document.getSelection()!.getRangeAt(0);
  return [r.startOffset, r.endOffset];
};

beforeEach(() => {
  host = document.createElement('div');
  document.body.appendChild(host);
  [elegidos, borrador, hecho, cambios, acomodados] = [null, null, [], [], []];
  [sale, viejos, pagina, zoomActual] = [Promise.resolve(true), false, hoja, 1];
  [guias, varios, hay, enOtras] = [[], false, suyos, new Map()];
});
afterEach(() => {
  act(() => render(null, host));
  host.remove();
});

describe('elegir', () => {
  test('el tabulador los recorre en su orden, y el puntero coge antes el más pequeño', () => {
    pintar();
    const orden = (q: string, k: string) =>
      [...host.querySelectorAll(q)].map((x) => x.getAttribute(k));
    expect(orden('[data-bloque]', 'data-bloque')).toEqual(['a', 'b', 'c', 'd']);
    expect(conFoco('a').getAttribute('tabindex')).toBe('0');
    expect(conFoco('a').getAttribute('aria-label')).toBe('Texto: texto a');
    // El último pintado es el de arriba.
    expect(orden('[data-texto]', 'data-texto')).toEqual(['b', 'a', 'c', 'd']);
    // Y girado se coge por donde se ve.
    expect(conPuntero('c').getAttribute('transform')).toMatch(/^matrix\(\S* 1 -1 \S* 320 200\)$/);
  });

  test('los enlazados llevan su número, y se ve por dónde sigue el texto', () => {
    hay = [
      bloque('e', { cadena: 'b', lugar: 3, rect: [200, 280, 300, 300] }),
      bloque('a', { cadena: 'b', lugar: 2, rect: [200, 480, 300, 500] }),
      bloque('b', { cadena: 'b', lugar: 1 }),
      bloque('c', { rect: [50, 300, 150, 320] }),
      bloque('d', { cadena: 'd', lugar: 1, rect: [50, 200, 150, 220] }),
    ];
    pintar();
    expect([...host.querySelectorAll('[data-lugar]')].map((x) => x.textContent)).toEqual([
      '3',
      '2',
      '1',
      '1',
    ]);
    const nombre = (id: string) => conFoco(id).getAttribute('aria-label');
    expect([nombre('a'), nombre('b'), nombre('c')]).toEqual([
      'Texto: texto a (2 de 3 de la cadena)',
      'Texto: texto b (1 de 3 de la cadena)',
      'Texto: texto c',
    ]);
    // De donde acaba el primero a donde empieza el segundo.
    const lineas = [...host.querySelectorAll('[data-cadenas] line')].map((x) =>
      ['x1', 'y1', 'x2', 'y2'].map((k) => Number(x.getAttribute(k))),
    );
    expect(lineas).toEqual([
      [300, 120, 200, 300],
      [150, 120, 200, 100],
    ]);
    // El número, fuera de la esquina, y sin quitarle el clic a nadie.
    const chapa = host.querySelector('[data-cadenas] circle')!;
    expect(['cx', 'cy'].map((k) => Number(chapa.getAttribute(k)))).toEqual([194.4, 294.4]);
    expect(host.querySelector('[data-cadenas]')!.getAttribute('pointer-events')).toBe('none');
  });

  test('con «Elegir varios», cada toque suma o quita, y no se escribe', () => {
    varios = true;
    con('a');
    const tocar = (id: string) => {
      const antes = elegidos;
      puntero(conPuntero(id), 'down', 50, 90, { pointerType: 'touch' });
      expect(elegidos).toBe(antes); // aún puede ser un desplazamiento
      puntero(conPuntero(id), 'up', 50, 90, { pointerType: 'touch' });
      act(() => void conPuntero(id).dispatchEvent(new MouseEvent('click', { bubbles: true })));
      pintar();
    };
    tocar('c');
    expect(elegidos?.ids).toEqual(['a', 'c']);
    tocar('a');
    expect(elegidos?.ids).toEqual(['c']);
    tecla(conFoco('c'), 'Enter');
    expect(elegidos).toBeNull();
    act(() => void conPuntero('b').dispatchEvent(new MouseEvent('dblclick', { bubbles: true })));
    expect([hecho, cambios]).toEqual([[], []]);
  });

  test('uno, y con Mayús se suman y se quitan más', () => {
    pintar();
    tecla(conFoco('a'), 'Enter');
    expect(elegidos).toEqual({ pagina: 1, ids: ['a'] });
    pintar();
    expect([conFoco('a'), conFoco('b')].map((x) => x.getAttribute('aria-pressed'))).toEqual([
      'true',
      'false',
    ]);
    expect(document.activeElement).toBe(conFoco('a'));
    puntero(conPuntero('b'), 'down', 0, 0, { shiftKey: true });
    expect(elegidos).toEqual({ pagina: 1, ids: ['a', 'b'] });
    pintar();
    expect(host.querySelectorAll('[data-texto-elegido]')).toHaveLength(2);
    tecla(conFoco('a'), 'Enter', { shiftKey: true });
    expect(elegidos).toEqual({ pagina: 1, ids: ['b'] });
    pintar();
    tecla(conFoco('b'), 'Escape');
    expect(elegidos).toBeNull();
  });

  test('un lector de pantalla los pulsa', () => {
    pintar();
    act(() => void conFoco('a').dispatchEvent(new MouseEvent('click', { bubbles: true })));
    expect(elegidos?.ids).toEqual(['a']);
  });

  test('mientras se vuelve a leer la página no se toca nada', () => {
    viejos = true;
    pintar();
    puntero(conPuntero('a'), 'down', 0, 0);
    tecla(conFoco('a'), 'Enter');
    act(() => void conFoco('a').dispatchEvent(new MouseEvent('click', { bubbles: true })));
    expect(elegidos).toBeNull();
    con('a');
    tecla(conFoco('a'), 'Delete');
    expect(cambios).toHaveLength(0);
    expect(boton(t('format.bold')).disabled).toBe(true);
  });
});

describe('mover', () => {
  test('arrastrando, a la primera con el ratón', async () => {
    pintar();
    puntero(conPuntero('a'), 'down', 50, 90);
    pintar();
    puntero(conPuntero('a'), 'move', 60, 95);
    puntero(conPuntero('a'), 'up', 60, 95);
    expect(cambios).toEqual([{ cambio: { mover: [10, -5] } }]);
    await act(async () => void (await sale));
    // No se sale de la hoja: hasta el borde.
    await arrastrar(conPuntero('a'), -500, 0);
    expect(cambios[1]).toEqual({ cambio: { mover: [-50, 0] } });
    // El clic con el que acaba no abre nada: para eso está el doble.
    act(() => void conPuntero('a').dispatchEvent(new MouseEvent('click', { bubbles: true })));
    expect(hecho).toEqual([]);
  });

  test('cae en las guías: entero por su caja, y por el ancho donde se tira', async () => {
    con('a'); // de 50 a 150
    guias = [172];
    await arrastrar(conPuntero('a'), 20, 0);
    await arrastrar(el('[data-tirador="1"]'), 20, 0);
    guias = [52, 172];
    await arrastrar(el('[data-tirador="1"]'), 20, 0);
    expect(cambios.map((x) => x.cambio)).toEqual([
      { mover: [22, 0] },
      { ancho: 122 },
      { ancho: 122 },
    ]);
  });

  test('contra el borde no hay nada que guardar', async () => {
    suyos.push(bloque('e', { rect: [0, 580, 100, 600] }));
    con('e');
    await arrastrar(conPuntero('e'), -20, -20);
    suyos.pop();
    expect(cambios).toEqual([]);
  });

  test('lo movido con las flechas se guarda antes de elegir otro', () => {
    con('a');
    tecla(conFoco('a'), 'ArrowRight');
    puntero(conPuntero('c'), 'down', 0, 0);
    expect([cambios, elegidos?.ids]).toEqual([[{ cambio: { mover: [1, 0] } }], ['a']]);
  });

  test('con el dedo, solo el que ya estaba elegido; y otro toque en él es escribir', async () => {
    const dedo = { pointerType: 'touch' };
    pintar();
    puntero(conPuntero('a'), 'down', 50, 90, dedo);
    pintar();
    puntero(conPuntero('a'), 'move', 60, 95, dedo);
    puntero(conPuntero('a'), 'up', 60, 95, dedo);
    const click = () =>
      act(() => void conPuntero('a').dispatchEvent(new MouseEvent('click', { bubbles: true })));
    click();
    expect([elegidos?.ids, cambios.length, hecho.length]).toEqual([['a'], 0, 0]);
    pintar();
    await arrastrar(conPuntero('a'), 10, 5, dedo);
    expect(cambios).toHaveLength(1);
    puntero(conPuntero('a'), 'down', 0, 0, dedo);
    puntero(conPuntero('a'), 'up', 0, 0, dedo);
    click();
    expect(hecho).toEqual(['escribir a al final']);
  });

  test('en una hoja girada, hacia donde se ve', async () => {
    pagina = { ...hoja, ancho: 600, alto: 400, rotacion: 90 } as Pagina;
    con('a');
    await arrastrar(conPuntero('a'), 10, 0);
    expect(cambios).toEqual([{ cambio: { mover: [0, 10] } }]);
  });

  test('con las flechas, varias en un solo guardado; Supr los quita', () => {
    con('a', 'b');
    tecla(conFoco('a'), 'ArrowRight', { shiftKey: true });
    tecla(conFoco('a'), 'ArrowUp');
    act(() => render(null, host)); // al irse se guarda lo que falta
    expect(cambios).toEqual([{ cambio: { mover: [10, 1] } }]);
    cambios = [];
    con('a');
    tecla(conFoco('b'), 'Delete'); // no es el elegido
    expect(cambios).toHaveLength(0);
    tecla(conFoco('a'), 'Delete');
    expect(cambios).toEqual([{ cambio: { quitar: true } }]);
  });
});

describe('el ancho', () => {
  const tirador = (i: number) => el(`[data-tirador="${i}"]`);

  test('de la derecha cambia él solo; de la izquierda, el texto se corre con él', async () => {
    con('a');
    expect(host.querySelectorAll('[data-tirador]')).toHaveLength(2);
    await arrastrar(tirador(1), 30, 9);
    await arrastrar(tirador(0), 30, 9);
    await arrastrar(tirador(1), -300, 0);
    await arrastrar(tirador(0), 300, 0);
    expect(cambios.map((x) => x.cambio)).toEqual([
      { ancho: 130 },
      { mover: [30, 0], ancho: 70 },
      { ancho: 10 }, // una letra
      { mover: [90, 0], ancho: 10 },
    ]);
    expect(tirador(1).style.cursor).toBe('ew-resize');
  });

  test('girado, a lo largo de su renglón', async () => {
    con('c');
    expect(tirador(1).style.cursor).toBe('ns-resize');
    await arrastrar(tirador(1), 9, 30);
    await arrastrar(tirador(0), 9, 30);
    const [solo, conMover] = cambios.map((x) => x.cambio);
    expect(solo!.ancho).toBeCloseTo(130);
    expect(solo!.mover).toBeUndefined();
    expect(conMover!.ancho).toBeCloseTo(70);
    expect(conMover!.mover!.map(Math.round)).toEqual([0, -30]);
  });

  test('con Ctrl y las flechas; con varios elegidos, no', () => {
    con('c');
    tecla(conFoco('c'), 'ArrowRight', { ctrlKey: true, shiftKey: true });
    expect(tecla(conFoco('c'), 'ArrowUp', { ctrlKey: true }).defaultPrevented).toBe(false);
    act(() => render(null, host));
    expect(cambios).toEqual([{ cambio: { ancho: 110 } }]);
    con('a', 'b');
    expect(host.querySelectorAll('[data-tirador]')).toHaveLength(0);
  });
});

describe('la barra', () => {
  test('dice cómo es lo elegido, y manda cada cambio', () => {
    con('b');
    expect(entrada('font.size').value).toBe('10');
    expect(boton(t('format.bold')).getAttribute('aria-pressed')).toBe('true');
    expect(boton(t('align.left')).getAttribute('aria-pressed')).toBe('true');
    poner(entrada('font.size'), '14.5');
    poner(entrada('font.size'), '0');
    poner(entrada('brand.ink'), '#ff0000');
    poner(entrada('font.family'), 'remate');
    for (const c of ['format.bold', 'format.italic', 'align.center', 'align.justify'] as const)
      act(() => boton(t(c)).click());
    act(() => boton(t('pdf.edit.imageRemove')).click());
    expect(cambios.map((x) => x.cambio)).toEqual([
      { tamano: 14.5 },
      { color: '#ff0000' },
      { fuente: 'remate' },
      { negrita: false },
      { cursiva: true },
      { alinear: 'centro' },
      { alinear: 'justificado' },
      { quitar: true },
    ]);
    act(() => boton(t('pdf.comment.edit')).click());
    expect(hecho).toEqual(['escribir b al final']);
    // Pulsar un botón no se lleva el foco de lo que se escribe.
    const pulsado = new MouseEvent('mousedown', { bubbles: true, cancelable: true });
    boton(t('format.bold')).dispatchEvent(pulsado);
    expect(pulsado.defaultPrevented).toBe(true);
  });

  test('subrayar, tachar y hacer una lista', () => {
    hay = [
      bloque('a', { subrayado: true, lista: '1.' }),
      bloque('b'),
      bloque('c', { lista: '1.' }),
    ];
    con('a');
    const puesto = (clave: Parameters<typeof t>[0]) => boton(t(clave)).getAttribute('aria-pressed');
    expect([puesto('format.underline'), puesto('format.strike')]).toEqual(['true', 'false']);
    act(() => boton(t('format.underline')).click());
    act(() => boton(t('format.strike')).click());
    // Solo de una parte, y eso es escribiendo.
    expect(() => boton(t('format.superscript'))).toThrow();
    expect(deLista()).toEqual([
      ['Sin lista', 'false'],
      ['Punto', 'false'],
      ['Círculo', 'false'],
      ['Cuadrado', 'false'],
      ['Raya', 'false'],
      ['1. 2. 3.', 'true'],
      ['1) 2) 3)', 'false'],
      ['(1) (2) (3)', 'false'],
      ['a) b) c)', 'false'],
      ['A. B. C.', 'false'],
      ['i. ii. iii.', 'false'],
      ['I. II. III.', 'false'],
    ]);
    enLista('Punto');
    con('a', 'c');
    deLista();
    enLista('Sin lista');
    expect(cambios.map((x) => x.cambio)).toEqual([
      { subrayado: false },
      { tachado: true },
      { lista: '•' },
      { lista: 'no' },
    ]);
    // Uno que no es ninguna, y varios que no van igual.
    con('b');
    expect(deLista().filter(([, x]) => x === 'true')).toEqual([['Sin lista', 'true']]);
    enLista('Punto');
    expect(opciones()).toEqual([]);
    hay = [bloque('a', { tachado: true, lista: '•' })];
    con('a');
    act(() => boton(t('format.strike')).click());
    expect(cambios.at(-1)!.cambio).toEqual({ tachado: false });
    hay = [bloque('a', { lista: '1.' }), bloque('b')];
    con('a', 'b');
    expect(deLista().filter(([, x]) => x === 'true')).toEqual([]);
  });

  test('el botón de las listas dice la que es, no se lleva el foco y espera su turno', () => {
    hay = [bloque('a'), bloque('b', { lista: '•' }), bloque('c', { lista: 'a)' })];
    const lista = () => boton(t('pdf.block.list'));
    const dibujo = (id: string) => {
      con(id);
      return [lista().querySelector('svg')!.innerHTML, lista().classList.contains('bg-bg-subtle')];
    };
    const [nada, punto, letra] = [dibujo('a'), dibujo('b'), dibujo('c')];
    expect([nada![1], punto![1], letra![1]]).toEqual([false, true, true]);
    expect(punto![0]).toBe(nada![0]);
    expect(letra![0]).not.toBe(nada![0]);
    const baja = new MouseEvent('mousedown', { bubbles: true, cancelable: true });
    act(() => void lista().dispatchEvent(baja));
    expect([baja.defaultPrevented, lista().disabled]).toEqual([true, false]);
    viejos = true;
    pintar();
    expect(lista().disabled).toBe(true);
  });

  test('de varios, solo lo que comparten', () => {
    con('b', 'c');
    expect(entrada('font.size').value).toBe('');
    const color = el('[role="toolbar"] [type="color"]').getAttribute('aria-label');
    expect(color).toBe(`${t('brand.ink')}: ${t('pdf.objects.mixed')}`);
    expect(boton(t('format.bold')).getAttribute('aria-pressed')).toBe('false');
    expect(() => boton(t('pdf.comment.edit'))).toThrow();
  });

  describe('el espaciado', () => {
    const panel = () => document.querySelector<HTMLElement>('[role="dialog"]')!;
    const abrirPanel = () => {
      act(() => boton(t('pdf.block.spacing')).click());
      return Object.fromEntries(
        [...panel().querySelectorAll('input')].map((x) => [x.getAttribute('aria-label'), x.value]),
      );
    };
    const casilla = (clave: Parameters<typeof t>[0]) =>
      panel().querySelector<HTMLInputElement>(`input[aria-label="${t(clave)}"]`)!;

    test('dice el que tiene y manda lo que cambia', () => {
      con('a');
      expect(abrirPanel()).toEqual({
        [t('paragraph.lineHeight')]: '1.2',
        [t('pdf.block.spacing.paragraphs')]: '0',
        [t('pdf.block.spacing.letters')]: '0',
        [t('pdf.block.spacing.words')]: '0',
        [t('pdf.block.spacing.width')]: '100',
      });
      poner(casilla('paragraph.lineHeight'), '1.5');
      poner(casilla('paragraph.lineHeight'), '0.4');
      poner(casilla('pdf.block.spacing.paragraphs'), '6');
      poner(casilla('pdf.block.spacing.paragraphs'), '-1');
      poner(casilla('pdf.block.spacing.letters'), '-0.5');
      poner(casilla('pdf.block.spacing.words'), '2');
      poner(casilla('pdf.block.spacing.width'), '80');
      poner(casilla('pdf.block.spacing.width'), '9');
      poner(casilla('pdf.block.spacing.width'), '100'); // el que tiene
      expect(cambios.map((x) => x.cambio)).toEqual([
        { renglones: 1.5 },
        { entre_parrafos: 6 },
        { entre_letras: -0.5 },
        { entre_palabras: 2 },
        { ancho_letra: 80 },
      ]);
    });

    test('de varios, lo que comparten', () => {
      con('a', 'c'); // a 10 y a 12 con los renglones cada 12
      const dice = abrirPanel();
      expect(dice[t('paragraph.lineHeight')]).toBe('');
      expect(dice[t('pdf.block.spacing.width')]).toBe('100');
    });

    test('al volver a leer la página se sigue en su casilla, que mientras no se toca', () => {
      con('a');
      abrirPanel();
      const suya = casilla('pdf.block.spacing.letters');
      suya.focus();
      viejos = true;
      pintar();
      expect([suya.readOnly, suya.getAttribute('aria-disabled')]).toEqual([true, 'true']);
      viejos = false;
      const antes = hay;
      hay = [bloque('z', { entre_letras: 2 })];
      con('z');
      hay = antes;
      expect(document.activeElement).toBe(suya);
      expect([suya.readOnly, suya.value]).toEqual([false, '2']);
    });

    test('escribiendo, el de las letras es de las seleccionadas y los demás, de todas', () => {
      const tramos = [
        { tamano: 10, entre_letras: 1, hasta: 4 },
        { tamano: 10, hasta: 7 },
      ];
      abrir(bloque('a', { texto: 'uno dos', tramos }));
      const dos = campo().children[1]!.firstChild!;
      seleccionar([dos, 0], [dos, 3]);
      const dice = abrirPanel();
      expect(dice[t('pdf.block.spacing.letters')]).toBe('0');
      expect(dice[t('paragraph.lineHeight')]).toBe('1.2');
      poner(casilla('pdf.block.spacing.letters'), '3');
      poner(casilla('pdf.block.spacing.words'), '4');
      poner(casilla('paragraph.lineHeight'), '2');
      expect(cambios).toEqual([
        { cambio: { entre_letras: 3 }, parte: [4, 7] },
        { cambio: { entre_palabras: 4 } },
        { cambio: { renglones: 2 } },
      ]);
    });
  });

  test('en el que no se puede escribir, lo que sí se puede y por qué', () => {
    con('d');
    const barra = el('[role="toolbar"]');
    expect(barra.textContent).toContain(t('pdf.block.script'));
    expect([entrada('font.size'), entrada('brand.ink')].every(Boolean)).toBe(true);
    expect(entrada('font.family')).toBeNull();
    for (const c of ['format.bold', 'align.left', 'pdf.block.spacing', 'pdf.comment.edit'] as const)
      expect(() => boton(t(c))).toThrow();
    boton(t('pdf.edit.imageRemove'));
    expect(host.querySelectorAll('[data-tirador]')).toHaveLength(0);
  });

  test('va encima si cabe con lo que mide, y si no debajo', () => {
    const lado = () => el('[role="toolbar"]').parentElement!.style.transform;
    con('a');
    expect(lado()).toContain('-100%');
    const antes = Object.getOwnPropertyDescriptor(HTMLElement.prototype, 'offsetHeight')!;
    Object.defineProperty(HTMLElement.prototype, 'offsetHeight', {
      configurable: true,
      get: () => 150,
    });
    con('a');
    Object.defineProperty(HTMLElement.prototype, 'offsetHeight', antes);
    expect(lado()).not.toContain('-100%');
  });

  describe('«Más»', () => {
    const puntos = (): Record<string, HTMLButtonElement> => {
      const mas = boton(t('ribbon.more'));
      if (mas.getAttribute('aria-expanded') !== 'true') act(() => mas.click());
      const suyos = [...document.querySelectorAll<HTMLButtonElement>('[role=menuitem]')];
      return Object.fromEntries(suyos.map((x) => [x.textContent!, x]));
    };
    const activos = () =>
      Object.entries(puntos())
        .filter(([, x]) => !x.disabled)
        .map(([nombre]) => nombre);
    const TRAZADOS = t('pdf.block.outline');

    test('ofrece lo que se puede hacer con los elegidos', () => {
      hay = [
        bloque('a', { alto: 11.5 }),
        bloque('b', { alto: 23.5, cadena: 'c', lugar: 2 }),
        bloque('c', { cadena: 'c', lugar: 1 }),
        bloque('d', { solo_mover: 'letras' }),
      ];
      con('a');
      expect(activos()).toEqual([TRAZADOS]);
      con('b');
      expect(activos()).toEqual([t('pdf.block.split'), t('pdf.block.unlink'), TRAZADOS]);
      con('b', 'c'); // dos no se parten a la vez
      const [unir, enlazar] = [t('pdf.block.join'), t('pdf.block.link')];
      expect(activos()).toEqual([unir, enlazar, t('pdf.block.unlink'), TRAZADOS]);
      con('a', 'd'); // uno que no se puede reescribir no sigue en otro
      expect(activos()).toEqual([unir, TRAZADOS]);
    });

    test('y lo manda', () => {
      con('a', 'b');
      for (const c of ['join', 'link', 'outline'] as const) {
        const punto = puntos()[t(`pdf.block.${c}`)]!;
        act(() => punto.click());
        expect(document.querySelector('[role=menuitem]')).toBeNull(); // se cierra
      }
      expect(cambios.map((x) => x.cambio)).toEqual([
        { hacer: 'unir' },
        { hacer: 'enlazar' },
        { hacer: 'trazar' },
      ]);
    });

    test('mientras se vuelve a leer, no se abre', () => {
      viejos = true;
      con('a');
      expect(boton(t('ribbon.more')).disabled).toBe(true);
    });

    test('escribiendo, parte por el cursor', () => {
      abrir(suyos[0]!);
      const nodo = document.createTreeWalker(campo(), NodeFilter.SHOW_TEXT).nextNode()!;
      const aqui = t('pdf.block.splitHere');
      for (const en of [0, 7]) {
        seleccionar([nodo, en], [nodo, en]);
        expect(activos()).toEqual([]); // no deja nada a un lado
      }
      seleccionar([nodo, 5], [nodo, 6]);
      expect(Object.keys(puntos())).toEqual([aqui]);
      act(() => document.querySelector<HTMLElement>('[role=menuitem]')!.click());
      expect(hecho.filter((x) => x.startsWith('partir'))).toEqual(['partir 5']);
    });
  });

  test('Escape en el cuerpo suelta lo elegido', () => {
    con('a');
    tecla(entrada('font.size'), 'Escape');
    expect(elegidos).toBeNull();
  });
});

describe('abrirlo', () => {
  test('con doble clic donde se pulsa, con Intro o empezando a escribir', () => {
    con('a');
    act(() => void conPuntero('a').dispatchEvent(new MouseEvent('dblclick', { bubbles: true })));
    expect(tecla(conFoco('a'), 'Enter').defaultPrevented).toBe(true);
    // La letra no se consume: entra ya en el campo.
    expect(tecla(conFoco('a'), 'ñ').defaultPrevented).toBe(false);
    tecla(conFoco('a'), 'c', { ctrlKey: true });
    tecla(conFoco('b'), 'x'); // no es el elegido
    expect(hecho).toEqual(['escribir a ahí', 'escribir a al final', 'escribir a al final']);
    // AltGr llega como Ctrl y Alt, y escribe una letra.
    const conAltGr = { key: '€', ctrlKey: true, altKey: true, bubbles: true };
    const euro = new KeyboardEvent('keydown', conAltGr);
    euro.getModifierState = (cual) => cual === 'AltGraph';
    act(() => void conFoco('a').dispatchEvent(euro));
    expect(hecho).toHaveLength(4);
    // Con Mayús se quita de los elegidos.
    tecla(conFoco('a'), 'Enter', { shiftKey: true });
    expect([elegidos, hecho.length]).toEqual([null, 4]);
  });

  test('mientras se escribe, pulsar en otro guarda y lo elige', () => {
    abrir(suyos[0]!);
    puntero(conPuntero('b'), 'down', 0, 0);
    expect(hecho).toEqual(['cerrar {"pagina":1,"ids":["b"]}']);
    expect(host.querySelectorAll('[data-tirador],[data-texto-elegido]')).toHaveLength(0);
  });
});

describe('escribir', () => {
  const pintado = () => el('[data-dibujo] text').style.visibility;
  const conTramos = bloque('a', {
    texto: 'uno dos',
    tramos: [
      { tamano: 10, hasta: 4 },
      { tamano: 20, negrita: true, color: '#ff0000', subida: 4, hasta: 7 },
    ],
  });

  test('el campo dice qué es, coge el foco y tapa lo pintado hasta que se cierra', () => {
    abrir(conTramos);
    expect(campo().getAttribute('aria-label')).toBe('Texto: uno dos');
    expect(document.activeElement).toBe(campo());
    expect(pintado()).toBe('hidden');
    const [uno, dos] = [...campo().children] as HTMLElement[];
    expect([uno!.textContent, dos!.textContent]).toEqual(['uno ', 'dos']);
    expect([uno!.style.fontWeight, dos!.style.fontWeight]).toEqual(['400', '700']);
    expect(dos!.style.fontSize).toContain('* 20)');
    expect([uno!, dos!].map((x) => x.style.bottom)).toEqual(['', 'calc(var(--punto) * 4)']);
    borrador = null;
    pintar();
    expect(pintado()).toBe('');
    abrir({ ...bloque(''), texto: '' });
    expect(campo().getAttribute('aria-label')).toBe(t('pdf.block.new'));
    expect(pintado()).toBe('');
  });

  test('se lee lo escrito con la letra de cada parte, lo ponga como lo ponga el navegador', () => {
    abrir(conTramos);
    const [uno, dos] = [...campo().children] as HTMLElement[];
    uno!.firstChild!.nodeValue = 'uno y ';
    dos!.appendChild(document.createElement('br'));
    dos!.append('más');
    const div = document.createElement('div');
    div.append('otro\u00a0párrafo');
    campo().append(div, '\n');
    act(() => void campo().dispatchEvent(new Event('input', { bubbles: true })));
    expect(escrito.texto).toBe('uno y dos\nmás\notro párrafo');
    expect(escrito.tramos).toMatchObject([
      { tamano: 10, hasta: 6 },
      { tamano: 20, negrita: true, subida: 4, hasta: 13 },
      { tamano: 10, hasta: 26 },
    ]);
    const nota = [
      { tamano: 10, hasta: 3 },
      { tamano: 10, subida: 4, hasta: 4 },
    ];
    abrir(bloque('a', { texto: 'uno9', tramos: nota }), { clave: 2 });
    act(() => void campo().dispatchEvent(new Event('input', { bubbles: true })));
    expect(escrito.tramos).toEqual(nota);
  });

  test('la letra se cambia a lo seleccionado, aunque el foco vaya a la barra', () => {
    abrir(conTramos);
    const [uno, dos] = [...campo().children].map((x) => x.firstChild!);
    seleccionar([uno!, 1], [dos!, 2]);
    expect(entrada('font.size').value).toBe(''); // hay dos cuerpos
    entrada('font.size').focus();
    seleccionar([document.body, 0], [document.body, 0]);
    seleccionar([uno!, 0], [uno!, 0]); // al volver a pintarse lo escrito
    poner(entrada('font.size'), '15');
    act(() => boton(t('format.bold')).click());
    expect(cambios).toEqual([
      { cambio: { tamano: 15 }, parte: [1, 6] },
      { cambio: { negrita: true }, parte: [1, 6] },
    ]);
    campo().focus();
    seleccionar([dos!, 0], [dos!, 3]);
    seleccionar([dos!, 0], [host.parentElement!, 0]); // sale del campo
    expect(boton(t('format.bold')).getAttribute('aria-pressed')).toBe('true');
    tecla(campo(), 'b', { ctrlKey: true });
    expect(cambios[2]).toEqual({ cambio: { negrita: false }, parte: [4, 7] });
    // Sin nada seleccionado, a todo.
    seleccionar([uno!, 1], [uno!, 1]);
    tecla(campo(), 'i', { ctrlKey: true });
    expect(cambios[3]).toEqual({ cambio: { cursiva: true } });
  });

  test('las posiciones se cuentan en caracteres, no en unidades de JavaScript', () => {
    abrir(bloque('a', { texto: '😀😀 ab' }));
    const nodo = campo().firstChild!.firstChild!;
    seleccionar([nodo, 4], [nodo, 6]);
    tecla(campo(), 'b', { ctrlKey: true });
    expect(cambios[0]!.parte).toEqual([2, 4]);
    borrador = { ...borrador!, version: 1 };
    pintar();
    expect(document.getSelection()!.toString()).toBe(' a');
  });

  test('tras cambiar la letra se vuelve a pintar con lo mismo seleccionado', () => {
    abrir(conTramos);
    const uno = campo().firstChild!.firstChild!;
    seleccionar([uno, 0], [uno, 3]);
    escrito = {
      texto: 'uno dos',
      tramos: [
        { tamano: 10, cursiva: true, hasta: 3 },
        { tamano: 10, hasta: 7 },
      ],
    };
    borrador = { ...borrador!, version: 1 };
    pintar();
    expect((campo().firstChild as HTMLElement).style.fontStyle).toBe('italic');
    expect(document.getSelection()!.toString()).toBe('uno');
    expect(document.getSelection()!.anchorNode!.isConnected).toBe(true);
    // Desde la barra con el teclado, el foco se queda en ella.
    entrada('font.size').focus();
    borrador = { ...borrador, version: 2 };
    pintar();
    expect(document.activeElement).toBe(entrada('font.size'));
  });

  test('una casilla cambia al dejarla: el foco llega a la siguiente, y si no, vuelve', async () => {
    abrir(conTramos);
    const pasar = () => act(() => new Promise((r) => void setTimeout(r)));
    const otraVersion = (version: number) => {
      entrada('font.size').focus();
      entrada('font.size').blur();
      borrador = { ...borrador!, version };
      pintar();
      expect(document.activeElement).toBe(document.body);
    };
    otraVersion(1);
    boton(t('format.bold')).focus();
    await pasar();
    expect(document.activeElement).toBe(boton(t('format.bold')));
    otraVersion(2);
    await pasar();
    expect(document.activeElement).toBe(campo());
  });

  test('al abrirlo coge el foco aunque estuviera en la barra', () => {
    con('a');
    entrada('font.size').focus();
    abrir(conTramos);
    expect(document.activeElement).toBe(campo());
  });

  test('el espaciado se ve mientras se escribe', () => {
    abrir(
      bloque('a', {
        texto: 'uno\ndos\n',
        entre_letras: 1,
        ancho_letra: 80,
        entre_palabras: 3,
        entre_parrafos: 6,
      }),
    );
    expect(campo().style.wordSpacing).toBe('calc(3px + var(--hueco, 0em))');
    const partes = [...campo().children] as HTMLElement[];
    expect(partes.map((x) => x.textContent)).toEqual(['uno', '\n', 'dos', '\n', '\n']);
    // Un punto en 10, menos la quinta parte de medio cuerpo.
    expect(partes[0]!.style.letterSpacing).toBe('calc(0.0000em + var(--junto, 0em))');
    expect(campo().style.getPropertyValue('--renglon')).toBe('12px');
    expect(partes[1]!.style.lineHeight).toBe('calc(var(--renglon) + var(--punto) * 6)');
    expect(partes[1]!.style.fontSize).toBe('inherit');
    expect(partes[1]!.style.verticalAlign).toBe('calc(var(--punto) * -3)');
    expect(partes[2]!.style.verticalAlign).toBe('');
    act(() => void campo().dispatchEvent(new Event('input', { bubbles: true })));
    expect(escrito.texto).toBe('uno\ndos\n');
    expect(escrito.tramos).toHaveLength(1);
    expect(escrito.tramos[0]).toMatchObject({ entre_letras: 1, ancho_letra: 80, hasta: 8 });
    // Dos letras que solo se distinguen en eso no son la misma.
    const tramos = [
      { tamano: 10, entre_letras: 1, hasta: 1 },
      { tamano: 10, entre_letras: 2, hasta: 2 },
      { tamano: 10, entre_letras: 2, ancho_letra: 80, hasta: 3 },
    ];
    abrir(bloque('a', { texto: 'uno', tramos }), { clave: 2 });
    act(() => void campo().dispatchEvent(new Event('input', { bubbles: true })));
    expect(escrito.tramos.map((x) => x.hasta)).toEqual([1, 2, 3]);
  });

  test('lo que hay entre los párrafos no cuenta al cuadrar los renglones', () => {
    // Tres renglones y dos párrafos: el navegador hace uno de más mientras no se aprieta.
    const alto = Object.getOwnPropertyDescriptor(HTMLElement.prototype, 'offsetHeight')!;
    Object.defineProperty(HTMLElement.prototype, 'offsetHeight', {
      configurable: true,
      get(this: HTMLElement) {
        return (this.style.getPropertyValue('--hueco') ? 3 : 4) * 12 + 6;
      },
    });
    try {
      abrir(bloque('a', { texto: 'uno dos\ntres', alto: 11.5 + 2 * 12 + 6, entre_parrafos: 6 }));
      expect(campo().style.getPropertyValue('--hueco')).toMatch(/^-/);
    } finally {
      Object.defineProperty(HTMLElement.prototype, 'offsetHeight', alto);
    }
  });

  test('un salto al final se ve, y no se cuenta dos veces', () => {
    abrir(bloque('a', { texto: 'uno\n' }));
    expect(campo().textContent).toBe('uno\n\n');
    act(() => void campo().dispatchEvent(new Event('input', { bubbles: true })));
    expect(escrito.texto).toBe('uno\n');
  });

  test('girado como está, y tapando lo pintado si no se puede esconder', () => {
    abrir(bloque('a', { texto: 'ab' }));
    expect(campo().style.backgroundColor).toBe('');
    abrir(suyos[2]!, { clave: 2 });
    expect(campo().parentElement!.style.transform).toMatch(/^matrix\(\S*,1,-1,\S*,0,0\)$/);
    expect(campo().style.backgroundColor).toBe('#ffffff');
  });

  test('de noche, con el color con que se ve', () => {
    modo = 'noche';
    abrir(suyos[0]!);
    const deDia = '#000000';
    expect(campo().style.color).not.toBe(deDia);
    expect((campo().firstChild as HTMLElement).style.color).toBe(campo().style.color);
    modo = 'normal';
    abrir(suyos[0]!, { clave: 2 });
    expect(campo().style.color).toBe(deDia);
  });

  test('donde no hay «solo texto», se escribe igual', () => {
    let valor = 'inherit';
    Object.defineProperty(HTMLElement.prototype, 'contentEditable', {
      configurable: true,
      get: () => valor,
      set: (v: string) => {
        if (v !== 'plaintext-only') valor = v;
      },
    });
    abrir(suyos[0]!);
    Reflect.deleteProperty(HTMLElement.prototype, 'contentEditable');
    expect(valor).toBe('true');
  });

  test('Ctrl+Intro guarda y Escape lo deja, sin que lo vea el visor', () => {
    abrir(suyos[0]!);
    let vistas = 0;
    const mirar = () => void vistas++;
    document.addEventListener('keydown', mirar);
    tecla(campo(), 'Enter', { ctrlKey: true });
    tecla(campo(), 'Escape');
    document.removeEventListener('keydown', mirar);
    expect([hecho, vistas]).toEqual([['cerrar', 'cancelar'], 0]);
    hecho = [];
    tecla(entrada('font.size'), 'Escape');
    expect(hecho).toEqual(['cancelar']);
    // Componiendo una letra, esas teclas son del teclado.
    tecla(campo(), 'Escape', { isComposing: true });
    expect(hecho).toHaveLength(1);
  });

  test('se pega solo el texto, y una lista sigue con Intro', () => {
    let clave = 2;
    /** Pulsa Intro de ahí a ahí, y dice cómo queda y dónde está el cursor; o nada si no lo hace. */
    const intro = (
      texto: string,
      desde = texto.length,
      hasta = desde,
      inputType = 'insertParagraph',
    ) => {
      abrir(bloque('a', { texto }), { clave: clave++ });
      const nodo = campo().firstChild!.firstChild!;
      seleccionar([nodo, desde], [nodo, hasta]);
      const e = new InputEvent('beforeinput', { inputType, cancelable: true });
      act(() => void campo().dispatchEvent(e));
      return e.defaultPrevented ? [escrito.texto, cursor()] : null;
    };
    conOrdenes((mandado) => {
      abrir(suyos[0]!);
      const datos = new DataTransfer();
      datos.setData('text/plain', 'dos\r\nrenglones');
      datos.setData('text/html', '<b>dos</b>');
      const pegar = new ClipboardEvent('paste', { clipboardData: datos, cancelable: true });
      act(() => void campo().dispatchEvent(pegar));
      expect([pegar.defaultPrevented, mandado]).toEqual([true, [['insertText', 'dos\nrenglones']]]);
      expect(intro('9.\tnueve')).toEqual(['9.\tnueve\n10.\t', [13, 13]]);
      // Los de detrás siguen la cuenta, y lo seleccionado se va.
      expect(intro('a)\tuno y pico\nb)\tdos', 6, 13)).toEqual(['a)\tuno\nb)\t\nc)\tdos', [10, 10]]);
      // En un punto vacío, se acaba la lista.
      const antes = mandado.length;
      expect(intro('•\tuno\n•\t')?.[0]).toBe('•\tuno');
      expect(mandado.slice(antes)).toEqual([['delete', undefined]]);
      expect(intro('un párrafo')).toBeNull();
      expect(intro('•\tuno', 5, 5, 'insertLineBreak')).toEqual(['•\tuno\n•\t', [8, 8]]);
      expect(intro('•\tuno', 5, 5, 'insertText')).toBeNull();
    });
  });

  test('una lista, del párrafo en el que se está o de los elegidos, sin guardar aún', () => {
    conOrdenes(() => {
      abrir(bloque('a', { texto: 'uno\ndos\ntres' }));
      const nodo = () => campo().firstChild!.firstChild!;
      const sangria = () => [campo().style.paddingLeft, campo().style.textIndent].map(parseFloat);
      seleccionar([nodo(), 5], [nodo(), 5]);
      expect(deLista()[0]).toEqual(['Sin lista', 'true']);
      enLista('Punto');
      expect([escrito.texto, cursor()]).toEqual(['uno\n•\tdos\ntres', [7, 7]]);
      expect(document.activeElement).toBe(campo());
      expect(sangria()).toEqual([0, 0]); // no lo son todos
      expect(deLista()[1]).toEqual(['Punto', 'true']);
      enLista('Punto'); // ya lo es
      expect([escrito.texto, cursor()]).toEqual(['uno\n•\tdos\ntres', [7, 7]]);
      seleccionar([nodo(), 1], [nodo(), 12]);
      enLista('a) b) c)');
      expect([escrito.texto, cursor()]).toEqual(['a)\tuno\nb)\tdos\nc)\ttres', [4, 19]]);
      expect(sangria()).toEqual([20, -20]);
      expect(campo().style.tabSize).toBe('20px');
      expect(deLista()[8]).toEqual(['a) b) c)', 'true']);
      enLista('Sin lista');
      expect([escrito.texto, cursor()]).toEqual(['uno\ndos\ntres', [1, 10]]);
      expect(sangria()).toEqual([0, 0]);
      // En uno nuevo, antes de escribir nada; uno centrado no cuelga de ningún sitio.
      abrir({ ...bloque(''), texto: '', alinear: 'centro' }, { clave: 2 });
      deLista();
      enLista('1. 2. 3.');
      expect([escrito.texto, ...sangria()]).toEqual(['1.\t', 0, 0]);
      expect(cambios).toEqual([]);
    });
  });

  test('las rayas se ven, y los índices son de lo seleccionado', () => {
    const tramos = [
      { tamano: 10, subrayado: true, tachado: true, hasta: 4 },
      { tamano: 6, subida: 3.3, hasta: 7 },
    ];
    abrir(bloque('a', { texto: 'uno dos', tramos }));
    const [uno, dos] = [...campo().children] as HTMLElement[];
    const rayas = [uno, dos].map((x) => x!.style.textDecorationLine);
    expect(rayas).toEqual(['underline line-through', 'none']);
    const indices = () =>
      (['format.superscript', 'format.subscript'] as const).map((k) => boton(t(k)));
    expect(indices().map((x) => x.disabled)).toEqual([true, true]);
    seleccionar([uno!.firstChild!, 0], [uno!.firstChild!, 2]);
    expect(indices().map((x) => x.disabled)).toEqual([false, false]);
    for (const x of indices()) act(() => x.click());
    seleccionar([dos!.firstChild!, 0], [dos!.firstChild!, 2]);
    expect(indices().map((x) => x.getAttribute('aria-pressed'))).toEqual(['true', 'false']);
    for (const x of indices()) act(() => x.click());
    tecla(campo(), 'u', { ctrlKey: true });
    act(() => void campo().dispatchEvent(new Event('input', { bubbles: true })));
    expect(escrito.tramos).toEqual(tramos);
    expect(cambios).toEqual([
      { cambio: { posicion: 'superindice' }, parte: [0, 2] },
      { cambio: { posicion: 'subindice' }, parte: [0, 2] },
      { cambio: { posicion: 'normal' }, parte: [4, 6] },
      { cambio: { posicion: 'subindice' }, parte: [4, 6] },
      { cambio: { subrayado: true }, parte: [4, 6] },
    ]);
  });
});

describe('enlazar entre páginas, alinear, orden de botones y poco zoom', () => {
  test('«Más» va antes que «Quitar», y «Alinear» mueve los bloques elegidos', () => {
    hay = [
      bloque('a', { rect: [50, 480, 150, 500], ancho: 100, alto: 20 }),
      bloque('b', { rect: [120, 400, 220, 420], ancho: 100, alto: 20 }),
      bloque('c', { rect: [240, 320, 340, 340], ancho: 100, alto: 20 }),
    ];
    con('a', 'b', 'c');
    const rotulos = [...host.querySelectorAll('[role="toolbar"] button')].map((b) =>
      b.textContent?.trim(),
    );
    const idxAlinear = rotulos.indexOf(t('slides.arrange.align'));
    const idxMas = rotulos.indexOf(t('ribbon.more'));
    const idxQuitar = rotulos.indexOf(t('pdf.edit.imageRemove'));
    expect(idxAlinear).toBeGreaterThan(-1);
    expect(idxMas).toBeGreaterThan(idxAlinear);
    expect(idxQuitar).toBeGreaterThan(idxMas);

    // Abrir «Alinear» y elegir «Alinear a la izquierda»: b y c se alinean al borde x=50 de a.
    act(() => boton(t('slides.arrange.align')).click());
    const izquierda = [...document.querySelectorAll<HTMLButtonElement>('[role="menuitem"]')].find(
      (x) => x.textContent?.trim() === t('align.left'),
    )!;
    expect(izquierda.disabled).toBe(false);
    act(() => izquierda.click());
    expect(acomodados).toEqual([
      [
        { id: 'a', mover: [0, 0] },
        { id: 'b', mover: [-70, 0] },
        { id: 'c', mover: [-190, 0] },
      ],
    ]);
  });

  test('se eligen textos de páginas distintas y «Enlazar» se habilita (sin «Unir»)', () => {
    const enOtra = bloque('p0', { pagina: 0, rect: [50, 480, 150, 500] });
    enOtras = new Map([[0, [enOtra]]]);
    elegidos = { pagina: 0, ids: ['p0'] };
    pintar();
    // Mayús+clic en «a» (página 1) suma ambos en `enPaginas`.
    puntero(conPuntero('a'), 'down', 50, 90, { shiftKey: true });
    expect(elegidos).toEqual({
      pagina: 1,
      ids: ['a'],
      enPaginas: [
        { pagina: 0, id: 'p0' },
        { pagina: 1, id: 'a' },
      ],
    });
    pintar();
    // En la barra: «Más» ofrece «Enlazar» y apaga «Unir».
    act(() => boton(t('ribbon.more')).click());
    const item = (clave: Parameters<typeof t>[0]) =>
      [...document.querySelectorAll<HTMLButtonElement>('[role="menuitem"]')].find(
        (x) => x.textContent?.trim() === t(clave),
      )!;
    expect(item('pdf.block.link').disabled).toBe(false);
    expect(item('pdf.block.join').disabled).toBe(true);
    act(() => item('pdf.block.link').click());
    expect(cambios.at(-1)).toEqual({ cambio: { hacer: 'enlazar' } });
  });

  test('con poco zoom, un renglón fino tiene holgura para elegirlo al tocar debajo', () => {
    const fino = bloque('f', { rect: [50, 490, 150, 500], ancho: 100, alto: 10, tamano: 8 });
    hay = [fino];
    zoomActual = 0.4;
    pintar();
    const holgura = host.querySelector<SVGRectElement>('[data-texto-holgura="f"]')!;
    expect(holgura).not.toBeNull();
    // 10pt a zoom 0.4 son 4px → se amplía hasta 24px de pantalla (= 60pt de alto total).
    expect(Number(holgura.getAttribute('height'))).toBeCloseTo(60, 4);
    // Pulsar en la holgura elige el renglón fino.
    puntero(holgura, 'down', 80, 118);
    expect(elegidos).toEqual({ pagina: 1, ids: ['f'] });

    // `textoCercano` también lo encuentra 4px por debajo (10pt a zoom 0.4 -> y=120 en SVG; el bloque acaba en y=110).
    expect(textoCercano([fino], hoja, [80, 120], 0.4)?.id).toBe('f');
    // Lejos del margen ya no lo coge (permite abrir un texto nuevo).
    expect(textoCercano([fino], hoja, [80, 160], 0.4)).toBeNull();
  });
});
