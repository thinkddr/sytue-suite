/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Elegir un comentario en la página y cambiarlo: con el teclado, que es lo que se puede
 * probar sin un navegador, y con sus botones.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, beforeEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import { vistaConGuias } from '../../test/guias-de-prueba';
import { docsT } from '../i18n';
import type { Pagina } from './api';
import type { CambioDeComentario } from './comentarios';
import { ComentariosEnPagina, type ComentarioDePagina } from './ComentariosEnPagina';
import { VistaContext } from './vista';

if (typeof document === 'undefined') GlobalRegistrator.register();

const t = docsT('es');
const pagina = { numero: 1, ancho: 200, alto: 300, rotacion: 0, caja: [0, 0, 200, 300] } as Pagina;
const comentarios: ComentarioDePagina[] = [
  {
    cual: 3,
    pagina: 0,
    tipo: 'Square',
    rect: [20, 200, 80, 250],
    texto: 'caja',
    grosor: 2,
    color: [1, 0, 0],
  },
  { cual: 4, pagina: 0, tipo: 'Highlight', rect: [20, 100, 80, 110] },
  { cual: 5, pagina: 0, tipo: 'Text', rect: [100, 100, 120, 120], bloqueado: true },
];
let host: HTMLDivElement;
let elegidos: readonly number[] = [];
let cambios: ({ indice: number } & CambioDeComentario)[][] = [];
let borrados: (readonly number[])[] = [];
/** «Elegir varios» puesto. */
let varios = false;
let trabajando = false;
let resultadoCambio = true;

const pintar = (): void => {
  void act(() => {
    render(
      <VistaContext.Provider value={vistaConGuias(() => [], { varios })}>
        <ComentariosEnPagina
          pagina={pagina}
          zoom={1}
          comentarios={[...comentarios]}
          elegidos={elegidos}
          onElegir={(c, conOtros) => {
            elegidos = c === null ? [] : conOtros ? [...elegidos, c] : [c];
          }}
          onCambiar={(x) => {
            cambios.push(x);
            return Promise.resolve(resultadoCambio);
          }}
          onBorrar={(c) => borrados.push(c)}
          trabajando={trabajando}
          t={t}
        />
      </VistaContext.Provider>,
      host,
    );
  });
};
const el = (q: string): Element => host.querySelector(q)!;
const tecla = (q: string, key: string, mas: KeyboardEventInit = {}): KeyboardEvent => {
  const e = new KeyboardEvent('keydown', { key, bubbles: true, cancelable: true, ...mas });
  act(() => void el(q).dispatchEvent(e));
  return e;
};

const boton = (nombre: string): HTMLButtonElement =>
  [...document.querySelectorAll('button')].find(
    (b) => (b.getAttribute('aria-label') ?? b.textContent) === nombre,
  )!;
const orden = (nombre: string): HTMLElement =>
  [...document.querySelectorAll<HTMLElement>('[role=menuitem]')].find(
    (b) => b.textContent === nombre,
  )!;
const puntero = (q: string, tipo: string, x: number, y: number, mas: PointerEventInit = {}): void =>
  void act(
    () =>
      void el(q).dispatchEvent(
        new PointerEvent(`pointer${tipo}`, {
          bubbles: true,
          cancelable: true,
          pointerId: 1,
          isPrimary: true,
          pointerType: 'mouse',
          button: 0,
          clientX: x,
          clientY: y,
          ...mas,
        }),
      ),
  );
/** Donde se pulsa ese comentario. */
const mango = (cual: number): string => `[data-comentario="${cual}"] rect:nth-of-type(2)`;

beforeEach(() => {
  host = document.createElement('div');
  document.body.appendChild(host);
  [elegidos, cambios, borrados, varios, trabajando, resultadoCambio] = [
    [],
    [],
    [],
    false,
    false,
    true,
  ];
});
afterEach(() => {
  act(() => render(null, host));
  host.remove();
});

test('un resaltado no se pone delante de su texto, y lo demás se elige con el teclado', () => {
  pintar();
  expect(
    [...host.querySelectorAll('[data-comentario]')].map((x) => x.getAttribute('data-comentario')),
  ).toEqual(['3', '5']);
  // El navegador solo conoce el atributo en minúsculas, y en un SVG se escribe tal cual.
  expect(el('[data-comentario="3"]').getAttributeNames()).toContain('tabindex');
  // De una figura se pulsa el borde: dentro hay texto y enlaces.
  expect(el('[data-comentario="3"] rect:last-of-type').getAttribute('pointer-events')).toBe(
    'stroke',
  );
  expect(host.querySelector('[data-opciones-en-pagina]')).toBeNull();
  tecla('[data-comentario="3"]', 'Enter');
  expect(elegidos).toEqual([3]);
  pintar();
  expect(el('[data-comentario="3"]').getAttribute('aria-pressed')).toBe('true');
  expect(host.querySelectorAll('[data-tirador]')).toHaveLength(4);
});

test('las flechas lo mueven y Ctrl lo estira, y se guarda una vez al parar', async () => {
  elegidos = [3];
  pintar();
  expect(tecla('[data-comentario="3"]', 'ArrowRight').defaultPrevented).toBe(true);
  tecla('[data-comentario="3"]', 'ArrowDown', { shiftKey: true });
  expect(cambios).toEqual([]);
  await act(() => new Promise((r) => setTimeout(r, 750)));
  expect(cambios).toEqual([[{ indice: 3, rect: [21, 190, 81, 240] }]]);
  tecla('[data-comentario="3"]', 'ArrowRight', { ctrlKey: true, shiftKey: true });
  await act(() => new Promise((r) => setTimeout(r, 750)));
  expect(cambios[1]).toEqual([{ indice: 3, rect: [20, 200, 90, 250] }]);

  // Un icono no se estira: con Ctrl también se mueve.
  comentarios.push({ cual: 6, pagina: 0, tipo: 'Text', rect: [100, 40, 120, 60] });
  elegidos = [6];
  pintar();
  tecla('[data-comentario="6"]', 'ArrowRight', { ctrlKey: true, shiftKey: true });
  await act(() => new Promise((r) => setTimeout(r, 750)));
  comentarios.pop();
  expect(cambios[2]).toEqual([{ indice: 6, rect: [110, 40, 130, 60] }]);
});

test('una pulsación suelta también se guarda, y solo cuando se para', async () => {
  elegidos = [3];
  pintar();
  let fuera = 0;
  const contar = (): void => void fuera++;
  document.addEventListener('keydown', contar);
  const parar = (ms: number): Promise<void> => act(() => new Promise((r) => setTimeout(r, ms)));
  tecla('[data-comentario="3"]', 'ArrowRight');
  await parar(450);
  tecla('[data-comentario="3"]', 'ArrowLeft');
  await parar(450);
  tecla('[data-comentario="3"]', 'ArrowLeft');
  await parar(450);
  expect(cambios).toEqual([]);
  await parar(350);
  expect(cambios).toEqual([[{ indice: 3, rect: [19, 200, 79, 250] }]]);
  document.removeEventListener('keydown', contar);
  // Al documento no le llegan: las flechas pasarían de página.
  expect(fuera).toBe(0);
});

test('se corrige su texto, su color y su grosor, y se elimina', async () => {
  elegidos = [3];
  pintar();
  act(() => boton(t('pdf.color.blue')).click());
  expect(cambios[0]?.[0]?.color?.map((v) => Math.round(v * 255))).toEqual([59, 130, 246]);
  const grosor = el('select') as HTMLSelectElement;
  expect(grosor.value).toBe('2');
  grosor.value = '6';
  act(() => void grosor.dispatchEvent(new Event('change', { bubbles: true })));
  expect(cambios[1]).toEqual([{ indice: 3, grosor: 6 }]);
  act(() => boton(t('pdf.comment.edit')).click());
  const texto = el('textarea') as HTMLTextAreaElement;
  expect(texto.value).toBe('caja');
  texto.value = 'otra\ncosa';
  act(() => void texto.dispatchEvent(new Event('input', { bubbles: true })));
  await act(async () => {
    el('form').dispatchEvent(new Event('submit', { bubbles: true, cancelable: true }));
    await Promise.resolve();
  });
  expect(cambios[2]).toEqual([{ indice: 3, texto: 'otra\ncosa' }]);
  expect(host.querySelector('textarea')).toBeNull();
  tecla('[data-comentario="3"]', 'Delete');
  expect(borrados).toEqual([[3]]);
  tecla('[data-comentario="3"]', 'Escape');
  expect(elegidos).toEqual([]);
});

test('uno bloqueado se elige pero no se mueve ni se elimina', () => {
  elegidos = [5];
  pintar();
  expect(host.querySelectorAll('[data-tirador]')).toHaveLength(0);
  tecla('[data-comentario="5"]', 'Delete');
  expect(tecla('[data-comentario="5"]', 'ArrowLeft').defaultPrevented).toBe(false);
  expect([borrados, cambios]).toEqual([[], []]);
});

test('uno que va con su texto se cambia si se elige en la lista', () => {
  elegidos = [4];
  pintar();
  expect(host.querySelector('[data-comentario="4"]')).not.toBeNull();
  expect(host.querySelectorAll('[data-tirador]')).toHaveLength(0);
  expect(tecla('[data-comentario="4"]', 'ArrowLeft').defaultPrevented).toBe(false);
  tecla('[data-comentario="4"]', 'Delete');
  expect(borrados).toEqual([[4]]);
});

/** Dos cuadros y un sello, además de los de siempre. */
const conMas = (): void => {
  comentarios.push(
    { cual: 6, pagina: 0, tipo: 'Square', rect: [100, 40, 120, 60], grosor: 4, color: [1, 0, 0] },
    { cual: 7, pagina: 0, tipo: 'Stamp', rect: [150, 10, 190, 30] },
  );
};
const sinMas = (): void => void comentarios.splice(3);

test('con Mayús se eligen varios, que se mueven y se borran a la vez', async () => {
  conMas();
  elegidos = [3];
  pintar();
  puntero(mango(6), 'down', 0, 0, { shiftKey: true });
  expect(elegidos).toEqual([3, 6]);
  tecla('[data-comentario="7"]', 'Enter', { shiftKey: true });
  expect(elegidos).toEqual([3, 6, 7]);
  pintar();
  expect(host.querySelectorAll('[aria-pressed="true"][data-comentario]')).toHaveLength(3);
  expect(host.querySelectorAll('[data-tirador]')).toHaveLength(0); // cada uno por su lado no se estira
  // Se arrastra cualquiera y van todos, hasta que uno llega al borde.
  puntero(mango(6), 'down', 110, 250);
  puntero(mango(6), 'move', 170, 245);
  expect(el('[data-comentario="3"] rect').getAttribute('x')).toBe('30');
  puntero(mango(6), 'up', 170, 245);
  expect(cambios).toEqual([
    [
      { indice: 3, rect: [30, 205, 90, 255] },
      { indice: 6, rect: [110, 45, 130, 65] },
      { indice: 7, rect: [160, 15, 200, 35] },
    ],
  ]);
  await act(() => Promise.resolve());
  tecla('[data-comentario="3"]', 'ArrowLeft');
  await act(() => new Promise((r) => setTimeout(r, 750)));
  expect(cambios[1]!.map((x) => x.rect![0])).toEqual([19, 99, 149]);
  tecla('[data-comentario="3"]', 'Delete');
  expect(borrados).toEqual([[3, 6, 7]]);
  // Pulsar en uno sin moverlo deja solo ese.
  puntero(mango(6), 'down', 110, 250);
  puntero(mango(6), 'up', 110, 250);
  expect(elegidos).toEqual([6]);
  sinMas();
});

test('varios se alinean, se reparten y se centran en la página', () => {
  conMas();
  elegidos = [6, 3];
  pintar();
  const hacer = (que: string): number[][] => {
    act(() => boton('Alinear').click());
    act(() => orden(que).click());
    return cambios.at(-1)!.map((x) => [x.indice, ...x.rect!]);
  };
  expect(hacer('Alinear a la izquierda')).toEqual([
    [6, 20, 40, 40, 60],
    [3, 20, 200, 80, 250],
  ]);
  act(() => boton('Alinear').click());
  expect(orden('Distribuir verticalmente').hasAttribute('disabled')).toBe(true);
  expect(orden('Mismo ancho')).toBeUndefined();
  act(() => boton('Alinear').click());
  elegidos = [6, 3, 7];
  pintar();
  expect(hacer('Distribuir horizontalmente').map((x) => x.slice(0, 2))).toEqual([
    [6, 105],
    [3, 20],
    [7, 150],
  ]);
  elegidos = [7];
  pintar();
  expect(hacer('Centrar en la página a lo alto')).toEqual([[7, 150, 140, 190, 160]]);
  trabajando = true;
  pintar();
  expect(boton('Alinear').disabled).toBe(true);
  sinMas();
});

test('de varios se enseña lo que tienen igual, y cambia en todos', () => {
  conMas();
  elegidos = [3, 6];
  pintar();
  expect(boton(t('pdf.color.red')).getAttribute('aria-pressed')).toBe('false'); // es otro rojo
  expect((el('select') as HTMLSelectElement).value).toBe('');
  expect(boton(t('pdf.comment.edit'))).toBeUndefined();
  act(() => boton(t('pdf.color.blue')).click());
  expect(cambios[0]!.map((x) => [x.indice, x.color?.length])).toEqual([
    [3, 3],
    [6, 3],
  ]);
  // Un sello no tiene color ni grosor.
  elegidos = [3, 7];
  pintar();
  expect(boton(t('pdf.color.blue'))).toBeUndefined();
  expect(host.querySelector('select')).toBeNull();
  // El borde de un texto se pone en sus propiedades, y el de una forma que va sin él.
  for (const suyo of [
    { tipo: 'FreeText', grosor: 1 },
    { tipo: 'Square', grosor: 0 },
  ]) {
    comentarios.push({ ...comentarios[0]!, cual: 9, ...suyo });
    elegidos = [9];
    pintar();
    expect(host.querySelector('select')).toBeNull();
    comentarios.pop();
  }
  sinMas();
});

test('si uno no se puede mover, los demás tampoco', () => {
  elegidos = [3, 4];
  pintar();
  expect(boton('Alinear')).toBeUndefined();
  expect(tecla('[data-comentario="3"]', 'ArrowLeft').defaultPrevented).toBe(false);
  tecla('[data-comentario="3"]', 'Delete');
  expect(borrados).toEqual([[3, 4]]);
});

test('con «Elegir varios», cada toque suma o quita al soltar, y los elegidos se mueven juntos', async () => {
  conMas();
  varios = true;
  elegidos = [3];
  const tocar = (cual: number) => {
    const antes = elegidos;
    puntero(mango(cual), 'down', 50, 90, { pointerType: 'touch' });
    expect(elegidos).toBe(antes); // aún puede ser un desplazamiento
    puntero(mango(cual), 'up', 50, 90, { pointerType: 'touch' });
    act(() => void el(mango(cual)).dispatchEvent(new MouseEvent('click', { bubbles: true })));
  };
  pintar();
  tocar(6);
  expect(elegidos).toEqual([3, 6]);
  pintar();
  // Con los dos elegidos, tocar uno no deja solo ese: lo pide sumando, y quien lo recibe lo quita.
  tocar(3);
  expect(elegidos).toEqual([3, 6, 3]);
  elegidos = [3, 6];
  pintar();
  puntero(mango(6), 'down', 110, 250, { pointerType: 'touch' });
  puntero(mango(6), 'move', 120, 250, { pointerType: 'touch' });
  puntero(mango(6), 'up', 120, 250, { pointerType: 'touch' });
  expect(cambios[0]!.map((x) => x.indice)).toEqual([3, 6]);
  await act(() => Promise.resolve());
  elegidos = [3];
  pintar();
  // Con el teclado, igual; y no abre el texto.
  tecla('[data-comentario="3"]', 'Enter');
  expect(elegidos).toEqual([3, 3]);
  expect(host.querySelector('textarea')).toBeNull();
  sinMas();
});

/** El 6 y el 7 van con el 3. */
const agrupados = (): void => {
  conMas();
  for (const a of comentarios.slice(3)) Object.assign(a, { respuesta_a: 3, grupo: true });
};

test('con el ratón, uno de un grupo se coge a la primera y van todos; con el dedo, se eligen', async () => {
  agrupados();
  elegidos = [];
  pintar();
  puntero(mango(6), 'down', 110, 250);
  expect(elegidos).toEqual([6]); // quien lo recibe los elige a todos
  elegidos = [3, 6, 7];
  pintar();
  puntero(mango(6), 'move', 120, 250);
  puntero(mango(6), 'up', 120, 250);
  expect(cambios.map((c) => c.map((x) => [x.indice, x.rect![0]]))).toEqual([
    [
      [3, 30],
      [6, 110],
      [7, 160],
    ],
  ]);
  await act(() => Promise.resolve());
  for (const mas of [{ pointerType: 'touch' }, { shiftKey: true }]) {
    elegidos = [];
    pintar();
    puntero(mango(6), 'down', 110, 250, mas);
    expect(elegidos).toEqual([6]);
    elegidos = [3, 6, 7];
    pintar();
    puntero(mango(6), 'move', 120, 250, mas);
    puntero(mango(6), 'up', 120, 250, mas);
    expect(cambios).toHaveLength(1);
  }
  // Coger uno ya elegido no suelta a otro que vaya con ellos.
  elegidos = [3, 6, 7, 4];
  pintar();
  puntero(mango(6), 'down', 110, 250);
  expect(elegidos).toEqual([3, 6, 7, 4]);
  puntero(mango(6), 'up', 110, 250);
  // Uno que no se deja mover no deja a los demás.
  comentarios[0]!.bloqueado = true;
  elegidos = [];
  pintar();
  puntero(mango(6), 'down', 110, 250);
  elegidos = [3, 6, 7];
  pintar();
  puntero(mango(6), 'move', 120, 250);
  puntero(mango(6), 'up', 120, 250);
  expect(cambios).toHaveLength(1);
  delete comentarios[0]!.bloqueado;
  sinMas();
});

test('elegidos varios, se agrupan; elegido un grupo entero, se desagrupa', () => {
  conMas();
  elegidos = [6];
  pintar();
  expect([boton('Agrupar'), boton('Desagrupar')]).toEqual([undefined, undefined] as never);
  elegidos = [6, 3];
  pintar();
  expect(boton('Desagrupar')).toBeUndefined();
  act(() => boton('Agrupar').click());
  expect(cambios).toEqual([[{ indice: 6, grupo: 3 }]]); // el 3 es el que dice algo
  sinMas();
  agrupados();
  elegidos = [3, 6, 7];
  pintar();
  expect(boton('Agrupar')).toBeUndefined();
  act(() => boton('Desagrupar').click());
  expect(cambios[1]).toEqual([
    { indice: 6, grupo: -1 },
    { indice: 7, grupo: -1 },
  ]);
  // Con otro más, con otro en lugar de uno o con parte del grupo, lo que queda es agruparlos.
  for (const otros of [
    [3, 6, 7, 4],
    [3, 6, 4],
  ]) {
    elegidos = otros;
    pintar();
    expect(boton('Agrupar').disabled).toBe(false);
  }
  elegidos = [3, 6];
  pintar();
  expect(boton('Desagrupar')).toBeUndefined();
  // Uno bloqueado no entra ni sale.
  elegidos = [3, 5];
  pintar();
  expect(boton('Agrupar').disabled).toBe(true);
  sinMas();
});

test('el reemplazo de un texto no se agrupa: ya son dos', () => {
  comentarios.push(
    { cual: 6, pagina: 0, tipo: 'Caret', rect: [100, 40, 120, 60], texto: 'mar' },
    { cual: 7, pagina: 0, tipo: 'StrikeOut', rect: [90, 40, 100, 60], respuesta_a: 6, grupo: true },
  );
  elegidos = [6];
  pintar();
  expect(boton(t('pdf.comment.edit'))).toBeDefined(); // y se cambia como uno solo
  elegidos = [3, 6];
  pintar();
  expect(boton('Agrupar')).toBeUndefined();
  // Si lo tachado es de otro grupo, el «Caret» es uno más.
  comentarios[4]!.respuesta_a = 4;
  pintar();
  expect(boton('Agrupar')).toBeDefined();
  comentarios.pop();
  pintar();
  expect(boton('Agrupar')).toBeDefined();
  sinMas();
});

test('al elegir un grupo, el teclado se queda en el que se pulsó', () => {
  agrupados();
  elegidos = [];
  pintar();
  (el('[data-comentario="6"]') as unknown as HTMLElement).focus();
  elegidos = [3, 6, 7];
  pintar();
  expect(document.activeElement).toBe(el('[data-comentario="6"]') as unknown as HTMLElement);
  // Elegido otro desde la lista, va a él.
  elegidos = [3];
  pintar();
  elegidos = [7];
  pintar();
  expect(document.activeElement).toBe(el('[data-comentario="7"]') as unknown as HTMLElement);
  sinMas();
});

test('si falla el guardado, el selector de grosor vuelve al valor guardado', async () => {
  resultadoCambio = false;
  elegidos = [3];
  pintar();
  const grosor = el('select') as HTMLSelectElement;
  expect(grosor.value).toBe('2');
  grosor.value = '6';
  await act(async () => {
    grosor.dispatchEvent(new Event('change', { bubbles: true }));
    await Promise.resolve();
  });
  expect(cambios).toEqual([[{ indice: 3, grosor: 6 }]]);
  expect(grosor.value).toBe('2');
});
