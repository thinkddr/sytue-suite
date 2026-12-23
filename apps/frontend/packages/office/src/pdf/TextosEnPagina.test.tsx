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
import { siguiente } from './EditorDeTexto';
import {
  tramosDe,
  type Borrador,
  type CambioDeTexto,
  type Escrito,
  type TextoDePagina,
} from './textosDePagina';
import { TextosEnPagina } from './TextosEnPagina';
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
let host: HTMLDivElement;
let elegidos: Elegidos | null = null;
let borrador: Borrador | null = null;
let escrito: Escrito = { texto: '', tramos: [] };
let hecho: string[] = [];
let cambios: { cambio: CambioDeTexto; parte?: readonly [number, number] | undefined }[] = [];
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
            zoom={1}
            svg="<svg/>"
            textos={{
              de: (n) => (n === 1 ? suyos : undefined),
              viejos,
              elegidos,
              elegir: (e) => void (elegidos = e),
              borrador,
              cambiar: (cambio, parte) => {
                cambios.push({ cambio, ...(parte ? { parte: [...parte] } : {}) });
                return sale;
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

beforeEach(() => {
  host = document.createElement('div');
  document.body.appendChild(host);
  [elegidos, borrador, hecho, cambios] = [null, null, [], []];
  [sale, viejos, pagina] = [Promise.resolve(true), false, hoja];
  [guias, varios] = [[], false];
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

  test('de varios, solo lo que comparten', () => {
    con('b', 'c');
    expect(entrada('font.size').value).toBe('');
    const color = el('[role="toolbar"] [type="color"]').getAttribute('aria-label');
    expect(color).toBe(`${t('brand.ink')}: ${t('pdf.objects.mixed')}`);
    expect(boton(t('format.bold')).getAttribute('aria-pressed')).toBe('false');
    expect(() => boton(t('pdf.comment.edit'))).toThrow();
  });

  test('en el que no se puede escribir, lo que sí se puede y por qué', () => {
    con('d');
    const barra = el('[role="toolbar"]');
    expect(barra.textContent).toContain(t('pdf.block.script'));
    expect([entrada('font.size'), entrada('brand.ink')].every(Boolean)).toBe(true);
    expect(entrada('font.family')).toBeNull();
    for (const c of ['format.bold', 'align.left', 'pdf.comment.edit'] as const)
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
    // Desde la barra con el teclado, el foco se queda en ella.
    entrada('font.size').focus();
    borrador = { ...borrador, version: 2 };
    pintar();
    expect(document.activeElement).toBe(entrada('font.size'));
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
    const mandado: [string, string | undefined][] = [];
    const antes = document.execCommand;
    document.execCommand = (orden, _, valor) => {
      mandado.push([orden, valor]);
      return true;
    };
    const lista = (texto: string): InputEvent => {
      abrir(bloque('a', { texto }), { clave: mandado.length + 1 });
      const nodo = campo().firstChild!.firstChild!;
      seleccionar([nodo, texto.length], [nodo, texto.length]);
      const e = new InputEvent('beforeinput', { inputType: 'insertParagraph', cancelable: true });
      act(() => void campo().dispatchEvent(e));
      return e;
    };
    try {
      abrir(suyos[0]!);
      const datos = new DataTransfer();
      datos.setData('text/plain', 'dos\r\nrenglones');
      datos.setData('text/html', '<b>dos</b>');
      const pegar = new ClipboardEvent('paste', { clipboardData: datos, cancelable: true });
      act(() => void campo().dispatchEvent(pegar));
      expect([pegar.defaultPrevented, mandado]).toEqual([true, [['insertText', 'dos\nrenglones']]]);
      expect(lista('9.\tnueve').defaultPrevented).toBe(true);
      expect(mandado.at(-1)).toEqual(['insertText', '\n10.\t']);
      lista('•\tuno\n•\tdos');
      expect(mandado.at(-1)).toEqual(['insertText', '\n•\t']);
      // En un punto vacío, se acaba la lista.
      lista('•\tuno\n•\t');
      expect(mandado.at(-1)?.[0]).toBe('delete');
      expect(document.getSelection()!.toString()).toBe('•\t');
      expect(lista('un párrafo').defaultPrevented).toBe(false);
      expect(mandado).toHaveLength(4);
    } finally {
      document.execCommand = antes;
    }
    expect(['1.2.', 'a)', '(3)'].map(siguiente)).toEqual(['1.3.', 'a)', '(4)']);
  });
});
