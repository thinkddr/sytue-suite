/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Poner un vídeo o un sonido en la página, moverlo, darle una portada y quitarlo: lo que se
 * manda al motor.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, beforeEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { useLayoutEffect } from 'preact/hooks';
import { act } from 'preact/test-utils';
import { vistaConGuias } from '../../test/guias-de-prueba';
import { docsT } from '../i18n';
import type { Contenido, Multimedia, Pagina } from './api';
import {
  FranjaDeMultimedia,
  MultimediaAEditar,
  useEdicionDeMultimedia,
  type EdicionDeMultimedia,
} from './MultimediaAEditar';
import { VistaContext } from './vista';

if (typeof document === 'undefined') GlobalRegistrator.register();

const t = docsT('es');
const pagina = { numero: 2, ancho: 200, alto: 300, rotacion: 0, caja: [0, 0, 200, 300] } as Pagina;
const medio = (id: string, mas: Partial<Multimedia> = {}): Multimedia => ({
  id,
  pagina: 1,
  rect: [20, 200, 120, 260],
  clase: 'video',
  nombre: `${id}.mp4`,
  ...mas,
});

let host: HTMLDivElement;
let medios: Multimedia[] = [];
let mandado: Record<string, unknown>[] = [];
let error = '';
let sale = true;
let edicion: EdicionDeMultimedia;
let contenido: Contenido;

function Prueba() {
  const suya = useEdicionDeMultimedia({
    contenido,
    paginaActual: 1,
    aplicar: (cuerpo) => {
      mandado.push(cuerpo);
      return Promise.resolve(sale);
    },
    onError: (m) => {
      error = m;
    },
    t,
  });
  useLayoutEffect(() => {
    edicion = suya;
  });
  return (
    <VistaContext.Provider value={vistaConGuias(() => [])}>
      <FranjaDeMultimedia edicion={suya} trabajando={false} t={t} />
      <MultimediaAEditar
        pagina={pagina}
        zoom={1}
        medios={contenido.multimedia ?? []}
        edicion={suya}
        trabajando={false}
        t={t}
      />
    </VistaContext.Provider>
  );
}

const pintar = (): void => {
  contenido = { paginas: [{ ...pagina, numero: 1 }, pagina], multimedia: medios } as Contenido;
  act(() => render(<Prueba />, host));
};
const uno = (id: string): Element => host.querySelector(`[data-medio-puesto="${id}"]`)!;
const tecla = (e: Element, key: string, mas: KeyboardEventInit = {}): void => {
  act(() => {
    e.dispatchEvent(new KeyboardEvent('keydown', { key, bubbles: true, cancelable: true, ...mas }));
  });
};
const boton = (texto: string): HTMLButtonElement =>
  [...host.querySelectorAll('button')].find((b) => b.textContent === texto)!;
/** Leer el fichero y guardar lo movido con las flechas van a su ritmo. */
const queHaya = (n: number): Promise<void> =>
  act(async () => {
    for (let i = 0; i < 400 && mandado.length < n; i++)
      await new Promise((ok) => setTimeout(ok, 5));
    expect(mandado).toHaveLength(n);
  }) as unknown as Promise<void>;

beforeEach(() => {
  host = document.createElement('div');
  document.body.appendChild(host);
  [medios, mandado, error, sale] = [[medio('1.0'), medio('1.1', { fijo: true })], [], '', true];
  pintar();
});
afterEach(() => {
  act(() => render(null, host));
  host.remove();
});

test('el fichero elegido se pone donde se dibujó y queda elegido', async () => {
  const [entrada] = host.querySelectorAll('input');
  expect(entrada?.accept).toBe('video/*,audio/*');
  let pedido = 0;
  entrada!.click = () => pedido++;
  edicion.poner(1, [10, 20, 110, 80]);
  expect(pedido).toBe(1);
  edicion.onFichero(new File(['hola'], 'clase.mp4'));
  await queHaya(1);
  expect(mandado).toEqual([
    {
      op: 'poner-multimedia',
      datos: [10, 20, 110, 80],
      campos: { pagina: 2, nombre: 'clase.mp4' },
      adjunto: btoa('hola'),
    },
  ]);
  medios = [medio('1.0'), medio('1.1', { fijo: true }), medio('1.2')];
  pintar();
  expect(uno('1.2').getAttribute('aria-pressed')).toBe('true');
  // Sin dibujar: en el centro de la página que se mira.
  act(() => boton('Insertar audio o vídeo…').click());
  edicion.onFichero(new File(['hola'], 'clase.mp3'));
  await queHaya(2);
  expect(mandado[1]).toMatchObject({ datos: [50, 100, 150, 200], campos: { pagina: 1 } });
});

test('uno que pasa del tope ni se lee', () => {
  edicion.poner(1, [10, 20, 110, 80]);
  const f = new File(['x'], 'largo.mp4');
  Object.defineProperty(f, 'size', { value: (25 << 20) + 1 });
  edicion.onFichero(f);
  expect(mandado).toEqual([]);
  expect(error).toContain('largo.mp4');
});

test('si no se puso, no queda elegido otro', async () => {
  sale = false;
  edicion.poner(1, [10, 20, 110, 80]);
  edicion.onFichero(new File(['hola'], 'clase.mp4'));
  await queHaya(1);
  pintar();
  expect(uno('1.0').getAttribute('aria-pressed')).toBe('false');
});

test('con el teclado: se elige, se mueve, se estira y se quita; el de un enlace no', async () => {
  expect(uno('1.1')).toBeNull();
  expect(uno('1.0').getAttribute('aria-label')).toBe('1.0.mp4');
  tecla(uno('1.0'), 'Enter');
  expect(uno('1.0').getAttribute('aria-pressed')).toBe('true');
  tecla(uno('1.0'), 'ArrowRight');
  await queHaya(1);
  const [movido] = mandado;
  expect(movido).toMatchObject({ op: 'cambiar-multimedia', campos: { multimedia: '1.0' } });
  const [x0, y0, x1, y1] = movido!.datos as number[];
  expect([x0! > 20, x1! - x0!, y0, y1]).toEqual([true, 100, 200, 260]);
  tecla(uno('1.0'), 'ArrowRight', { ctrlKey: true });
  await queHaya(2);
  const estirado = mandado[1]!.datos as number[];
  expect([estirado[0], estirado[2]! > 120]).toEqual([20, true]);
  tecla(uno('1.0'), 'Delete');
  await queHaya(3);
  expect(mandado[2]).toEqual({ op: 'quitar-multimedia', campos: { multimedia: '1.0' } });
  expect(uno('1.0').getAttribute('aria-pressed')).toBe('false');
});

test('la portada es una imagen que se elige', async () => {
  tecla(uno('1.0'), ' ');
  let pedido = 0;
  host.querySelectorAll('input')[1]!.click = () => pedido++;
  act(() => boton('Imagen de portada…').click());
  expect(pedido).toBe(1);
  edicion.onPortada(new File(['foto'], 'foto.png', { type: 'image/png' }));
  await queHaya(1);
  expect(mandado).toEqual([
    {
      op: 'cambiar-multimedia',
      campos: { multimedia: '1.0' },
      imagen: `data:image/png;base64,${btoa('foto')}`,
    },
  ]);
});
