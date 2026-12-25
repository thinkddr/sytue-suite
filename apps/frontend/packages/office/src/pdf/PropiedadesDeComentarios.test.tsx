/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, beforeEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import { vistaConGuias } from '../../test/guias-de-prueba';
import { docsT, type DocsKey } from '../i18n';
import type { CambioDeComentario } from './comentarios';
import type { ComentarioDePagina } from './ComentariosEnPagina';
import { PropiedadesDeComentarios } from './PropiedadesDeComentarios';
import { conTrazo, trazoDe, type Trazo, type Trazos } from './trazoDeHerramienta';
import { VistaContext } from './vista';

if (typeof document === 'undefined') GlobalRegistrator.register();

const t = docsT('es');
let host: HTMLDivElement;
let cambios: ({ indice: number } & CambioDeComentario)[][] = [];
let trazos: Trazos = {};
/** Si se guarda lo que se pide, y si ya se está guardando algo. */
let [guarda, trabajando] = [true, false];

/** Con `grosor: 0`, sin él. */
const uno = ({ grosor = 2, ...mas }: Partial<ComentarioDePagina>): ComentarioDePagina => ({
  cual: 0,
  pagina: 0,
  tipo: 'Square',
  rect: [20, 200, 80, 250],
  color: [1, 0, 0],
  ...(grosor > 0 && { grosor }),
  ...mas,
});
const linea = (mas: Partial<ComentarioDePagina> = {}) => uno({ tipo: 'Line', ...mas });
const letrero = (mas: Partial<ComentarioDePagina> = {}) =>
  uno({ tipo: 'FreeText', tamano: 11, grosor: 0, ...mas });

/** Abre las propiedades de esos. */
const abrir = (...vistos: ComentarioDePagina[]): void => {
  void act(() => render(null, host));
  void act(() =>
    render(
      <VistaContext.Provider
        value={vistaConGuias(() => [], {
          trazoDe: (h: string) => trazoDe(trazos, h),
          ponerTrazo: (h: string, cambio: Partial<Trazo>) => {
            trazos = conTrazo(trazos, h, cambio);
          },
        })}
      >
        <PropiedadesDeComentarios
          t={t}
          vistos={vistos}
          trabajando={trabajando}
          onCambiar={(x) => {
            cambios.push(x);
            return Promise.resolve(guarda);
          }}
        />
      </VistaContext.Provider>,
      host,
    ),
  );
  act(() => host.querySelector('button')!.click());
};
const dentro = (): HTMLElement => document.querySelector('[data-opciones-en-pagina]')!;
type Mando = HTMLInputElement | HTMLSelectElement | HTMLButtonElement;
const mando = (clave: DocsKey): Mando =>
  [...dentro().querySelectorAll<Mando>('input, select, button')].find((x) => {
    const nombre = x.getAttribute('aria-label') ?? x.closest('label')?.textContent ?? x.textContent;
    // El de un color dice además si no hay uno.
    return nombre === t(clave) || nombre?.startsWith(`${t(clave)}: `);
  })!;
const poner = (clave: DocsKey, valor: string): void => {
  const m = mando(clave);
  m.value = valor;
  act(() => void m.dispatchEvent(new Event('input', { bubbles: true })));
  act(() => void m.dispatchEvent(new Event('change', { bubbles: true })));
};
/** Lo último que se ha pedido. */
const pedido = () => cambios.at(-1)!;
const opciones = (clave: DocsKey) =>
  [...(mando(clave) as HTMLSelectElement).options].map((o) => o.textContent);

beforeEach(() => {
  host = document.body.appendChild(document.createElement('div'));
  [cambios, trazos] = [[], {}];
  [guarda, trabajando] = [true, false];
});
afterEach(() => {
  void act(() => render(null, host));
  host.remove();
});

test('cada comentario ofrece lo que admite, y nada más', () => {
  const claves: DocsKey[] = [
    'palette.colorLabel',
    'group.fill',
    'pdf.opacity',
    'pdf.thickness',
    'border.style',
    'pdf.ending.start',
    'pdf.ending.end',
    'font.size',
    'group.alignment',
    'pdf.comment.locked',
    'pdf.comment.asDefault',
  ];
  const ofrece = (...vistos: ComentarioDePagina[]) => {
    abrir(...vistos);
    return claves.map((c) => (mando(c) ? 'x' : '-')).join('');
  };
  expect(ofrece(uno({}))).toBe('xxxxx----xx');
  expect(ofrece(linea())).toBe('xxxxxxx--xx');
  expect(ofrece(letrero())).toBe('xxxxx--xxxx');
  expect(ofrece(uno({ tipo: 'Ink' }))).toBe('x-xxx----xx');
  expect(ofrece(uno({ tipo: 'Highlight', grosor: 0 }))).toBe('x-x------xx');
  // Un sello trae sus colores, y no se dibuja con ninguna herramienta.
  expect(ofrece(uno({ tipo: 'Stamp', grosor: 0 }))).toBe('--x------x-');
  // De varios, lo que admiten todos.
  expect(ofrece(uno({}), linea({ cual: 1 }))).toBe('xxxxx----x-');
});

test('se manda solo lo que se cambia, a la manera de cada uno', () => {
  abrir(uno({ cual: 4 }), linea({ cual: 6 }));
  poner('palette.colorLabel', '#00ff00');
  expect(pedido()).toEqual([
    { indice: 4, color: [0, 1, 0] },
    { indice: 6, color: [0, 1, 0] },
  ]);
  poner('group.fill', '#0000ff');
  expect(pedido()[1]).toEqual({ indice: 6, relleno: [0, 0, 1] });
  poner('pdf.opacity', '35');
  expect(pedido()[0]).toEqual({ indice: 4, opacidad: 0.35 });
  // El borde de una forma puede faltar; la línea de una línea, no.
  poner('pdf.thickness', '5');
  expect(pedido()).toEqual([
    { indice: 4, borde: 5 },
    { indice: 6, grosor: 5 },
  ]);
  poner('border.style', 'guiones');
  expect(pedido()).toEqual([
    { indice: 4, guiones: [8, 4], nube: 0 },
    { indice: 6, guiones: [8, 4] },
  ]);
});

test('el estilo dice cuál es, y la nube es solo de las formas', () => {
  const estilo = () => (mando('border.style') as HTMLSelectElement).value;
  const ve = (a: ComentarioDePagina) => {
    abrir(a);
    return estilo();
  };
  expect(ve(uno({}))).toBe('seguida');
  expect(ve(uno({ guiones: [8, 4] }))).toBe('guiones');
  expect(ve(uno({ guiones: [2, 4] }))).toBe('puntos');
  expect(ve(uno({ guiones: [3], grosor: 0 }))).toBe('guiones');
  expect(ve(uno({ guiones: [1], grosor: 0 }))).toBe('puntos');
  expect(ve(uno({ nube: 2 }))).toBe('nube');
  expect(opciones('border.style')).toContain(t('pdf.tool.cloud'));
  poner('border.style', 'seguida');
  expect(pedido()).toEqual([{ indice: 0, guiones: [], nube: 0 }]);
  poner('border.style', 'nube');
  expect(pedido()).toEqual([{ indice: 0, guiones: [], nube: 1 }]);
  for (const con of [[linea()], [uno({}), linea({ cual: 1 })]]) {
    abrir(...con);
    expect(opciones('border.style')).not.toContain(t('pdf.tool.cloud'));
  }
  abrir(uno({ nube: 1 }), uno({ cual: 1 }));
  expect(estilo()).toBe('');
});

test('las puntas de una línea se cambian por separado', () => {
  abrir(linea({ puntas: ['Circle', 'None'] }), linea({ cual: 2 }));
  expect(mando('pdf.ending.start').value).toBe('');
  expect(mando('pdf.ending.end').value).toBe('None');
  poner('pdf.ending.end', 'ClosedArrow');
  expect(pedido()).toEqual([
    { indice: 0, puntas: ['Circle', 'ClosedArrow'] },
    { indice: 2, puntas: ['None', 'ClosedArrow'] },
  ]);
  const nombres = opciones('pdf.ending.end');
  expect(new Set(nombres).size).toBe(10);
  expect(nombres.some((x) => x!.includes('pdf.'))).toBe(false);
});

test('la letra y la alineación de un texto, y su borde, que puede no llevar', () => {
  abrir(letrero({ alineacion: 1 }));
  expect(
    ['font.size', 'group.alignment', 'pdf.thickness'].map((c) => mando(c as DocsKey).value),
  ).toEqual(['11', '1', '0']);
  poner('font.size', '14.5');
  expect(pedido()).toEqual([{ indice: 0, tamano: 14.5 }]);
  poner('group.alignment', '2');
  expect(pedido()).toEqual([{ indice: 0, alineacion: 2 }]);
  poner('pdf.thickness', '1');
  expect(pedido()).toEqual([{ indice: 0, borde: 1 }]);
  abrir(letrero({ grosor: 1 }));
  poner('pdf.thickness', '0');
  expect(pedido()).toEqual([{ indice: 0, borde: 0 }]);
});

test('una forma no se queda sin borde y sin relleno, que no se vería', () => {
  const quitar = () => mando('pdf.fill.none') as HTMLButtonElement;
  abrir(uno({ relleno: [0, 1, 0], grosor: 0 }));
  expect(quitar().disabled).toBe(true);
  // Basta con que uno se quede sin nada; un texto sigue teniendo sus letras.
  abrir(uno({ relleno: [0, 1, 0], grosor: 0 }), uno({ cual: 1, relleno: [0, 1, 0] }));
  expect(quitar().disabled).toBe(true);
  abrir(letrero({ relleno: [0, 1, 0] }));
  expect(quitar().disabled).toBe(false);
  abrir(uno({ relleno: [0, 1, 0] }));
  expect([quitar().disabled, quitar().getAttribute('aria-pressed')]).toEqual([false, 'false']);
  act(() => quitar().click());
  expect(pedido()).toEqual([{ indice: 0, relleno: [] }]);
  poner('pdf.thickness', '0');
  expect(pedido()).toEqual([{ indice: 0, borde: 0 }]);
  // Sin relleno no hay nada que quitar, y el borde no baja de lo que se ve.
  abrir(uno({}));
  const van = cambios.length;
  expect(quitar().getAttribute('aria-pressed')).toBe('true');
  act(() => quitar().click());
  expect(cambios).toHaveLength(van);
  poner('pdf.thickness', '0');
  expect(cambios).toHaveLength(van);
  expect(mando('pdf.thickness').value).toBe('2');
  // Con uno al que le pasa eso, no se les pide a los demás.
  abrir(uno({}), uno({ cual: 1, relleno: [0, 1, 0] }));
  poner('pdf.thickness', '0');
  expect(cambios).toHaveLength(van);
  // Lo que se lee del color dice si no hay ninguno o si no es el mismo.
  const color = () => mando('group.fill').getAttribute('aria-label');
  expect(color()).toBe(`${t('group.fill')}: ${t('pdf.objects.mixed')}`);
  abrir(uno({}));
  expect(color()).toBe(`${t('group.fill')}: ${t('pdf.fill.none')}`);
});

test('bloqueado no se toca nada más que el candado; de solo lectura, ni eso', () => {
  const candado = () => mando('pdf.comment.locked') as HTMLInputElement;
  const sueltos = () =>
    [...dentro().querySelectorAll<Mando>('input, select, button')]
      .filter((x) => !x.disabled && x.getAttribute('aria-disabled') !== 'true')
      .map((x) => x.type);
  abrir(uno({ bloqueado: true }), uno({ cual: 1, bloqueado: true }));
  expect(candado().checked).toBe(true);
  expect(sueltos()).toEqual(['checkbox']);
  act(() => candado().click());
  expect(pedido()).toEqual([
    { indice: 0, bloqueado: false },
    { indice: 1, bloqueado: false },
  ]);
  abrir(uno({}), uno({ cual: 1, bloqueado: true }));
  expect(candado().checked).toBe(false);
  expect(sueltos()).toEqual(['checkbox']);
  act(() => candado().click());
  expect(pedido()[0]).toEqual({ indice: 0, bloqueado: true });
  abrir(uno({ bloqueado: true, solo_lectura: true }));
  expect(candado().disabled).toBe(true);
});

test('lo que no se llega a guardar vuelve a como estaba', async () => {
  const cambiaEstilo = async () => {
    poner('border.style', 'puntos');
    (mando('pdf.comment.locked') as HTMLInputElement).click();
    await act(() => Promise.resolve());
    return [mando('border.style').value, (mando('pdf.comment.locked') as HTMLInputElement).checked];
  };
  guarda = false;
  abrir(uno({}));
  expect(await cambiaEstilo()).toEqual(['seguida', false]);
  expect(cambios).toHaveLength(2);
  // Mientras se guarda otra cosa, ni se pide.
  trabajando = true;
  abrir(uno({}));
  expect(await cambiaEstilo()).toEqual(['seguida', false]);
  expect(cambios).toHaveLength(2);
  expect(mando('pdf.opacity').getAttribute('aria-disabled')).toBe('true');
});

test('«Usar para los próximos» se lo da a la herramienta con la que se dibuja otro igual', () => {
  const usar = (a: ComentarioDePagina) => {
    trazos = {};
    abrir(a);
    act(() => mando('pdf.comment.asDefault').click());
    const [[h, suyo]] = Object.entries(trazos) as [[string, Partial<Trazo>]];
    return [h, suyo] as const;
  };
  const rojo = { color: '#ff0000', opacidad: 100 };
  expect(usar(uno({ relleno: [0, 0, 1], opacidad: 0.5, guiones: [2, 4] }))).toEqual([
    'rectangulo',
    { color: '#ff0000', opacidad: 50, relleno: '#0000ff', grosor: 2, estilo: 'puntos' },
  ]);
  const figura = { ...rojo, relleno: '', grosor: 2, estilo: 'seguida' } as const;
  expect(usar(uno({ tipo: 'Polygon', nube: 2 }))).toEqual(['nube', figura]);
  expect(usar(uno({ tipo: 'Polygon' }))).toEqual(['poligono', figura]);
  expect(usar(uno({ nube: 1 }))).toEqual(['rectangulo', { ...figura, estilo: 'nube' }]);
  expect(usar(uno({ grosor: 0, relleno: [1, 0, 0] }))).toEqual([
    'rectangulo',
    { ...rojo, relleno: '#ff0000', estilo: 'seguida', borde: 0 },
  ]);
  expect(usar(linea())).toEqual(['linea', { ...rojo, grosor: 2, estilo: 'seguida' }]);
  expect(usar(linea({ puntas: ['None', 'Circle'], grosor: 40 }))).toEqual([
    'flecha',
    { ...rojo, grosor: 12, estilo: 'seguida', puntas: ['None', 'Circle'] },
  ]);
  expect(usar(letrero({ alineacion: 2, grosor: 1.5 }))).toEqual([
    'texto',
    { ...rojo, relleno: '', estilo: 'seguida', borde: 1.5, tamano: 11, alineacion: 2 },
  ]);
  expect(usar(uno({ tipo: 'Highlight', grosor: 0, opacidad: 0.4 }))).toEqual([
    'resaltar',
    { ...rojo, opacidad: 40 },
  ]);
  // Ya lo son: se dice, y se ve.
  const dice = (a: ComentarioDePagina) => {
    abrir(a);
    const b = mando('pdf.comment.asDefault');
    return [b.getAttribute('aria-pressed'), b.querySelector('svg') !== null];
  };
  usar(linea({ puntas: ['None', 'Circle'] }));
  expect(dice(linea({ puntas: ['None', 'Circle'] }))).toEqual(['true', true]);
  expect(dice(linea({ puntas: ['Circle', 'None'] }))).toEqual(['false', false]);
});
