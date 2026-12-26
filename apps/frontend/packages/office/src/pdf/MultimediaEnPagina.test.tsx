/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El vídeo y el sonido de las páginas: que nada salga del documento hasta que se pide, que
 * lo que no es un vídeo ni un sonido no llegue a un reproductor, y que no quede nada
 * abierto al cerrar.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, beforeEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import { docsT } from '../i18n';
import type { Multimedia, Pagina } from './api';
import { ListaDeMultimedia, MultimediaEnPagina } from './MultimediaEnPagina';

if (typeof document === 'undefined') GlobalRegistrator.register();

const t = docsT('es');
const pagina = { numero: 1, ancho: 200, alto: 400, rotacion: 0, caja: [0, 0, 200, 400] } as Pagina;
const medio = (mas: Partial<Multimedia>): Multimedia => ({
  id: '0.0',
  pagina: 0,
  rect: [20, 300, 120, 380],
  clase: 'video',
  tipo: 'video/mp4',
  nombre: 'demo.mp4',
  tamano_bytes: 2048,
  ...mas,
});

let host: HTMLDivElement;
let pedidos: string[];
/** Las direcciones vivas, con el tipo de lo que sirven. */
let vivas: Map<string, string>;
let responder: { bien: () => void; mal: () => void };
const { createObjectURL, revokeObjectURL } = URL;

const sacar = (id: string): Promise<Blob> => {
  pedidos.push(id);
  return new Promise((bien, mal) => {
    responder = { bien: () => bien(new Blob(['x'])), mal: () => mal(new Error('no')) };
  });
};
const pintar = (medios: Multimedia[]): void =>
  void act(() => {
    render(<MultimediaEnPagina pagina={pagina} medios={medios} sacar={sacar} t={t} />, host);
  });
const uno = <E extends HTMLElement>(q: string): E => host.querySelector<E>(q)!;
const pulsar = (q: string): void => void act(() => uno(q).click());
const llega = (como: 'bien' | 'mal'): Promise<void> =>
  act(async () => {
    responder[como]();
    await new Promise((sigue) => setTimeout(sigue));
  });
const conTexto = (texto: string): HTMLElement =>
  [...host.querySelectorAll('button')].find((b) => b.textContent === texto)!;

beforeEach(() => {
  host = document.createElement('div');
  document.body.appendChild(host);
  [pedidos, vivas] = [[], new Map()];
  URL.createObjectURL = (b: Blob) => {
    const url = `blob:${vivas.size}`;
    vivas.set(url, b.type);
    return url;
  };
  URL.revokeObjectURL = (url) => void vivas.delete(url);
});
afterEach(() => {
  act(() => render(null, host));
  host.remove();
  Object.assign(URL, { createObjectURL, revokeObjectURL });
});

test('hay un botón en su sitio, y hasta que se pulsa no se pide nada', async () => {
  pintar([medio({ texto: 'Cómo se monta' }), medio({ id: '0.3', clase: 'audio' })]);
  const boton = uno('[data-multimedia="0.0"]');
  expect(boton.getAttribute('aria-label')).toBe('Reproducir Cómo se monta');
  expect([boton.style.width, boton.style.height]).toEqual(['50%', '20%']);
  expect(boton.style.left).toBe('calc(10% + 50% / 2)');
  expect(host.querySelector('video,audio')).toBeNull();
  expect(pedidos).toEqual([]);

  pulsar('[data-multimedia="0.0"]');
  expect(pedidos).toEqual(['0.0']);
  expect(uno('[role="status"]').textContent).toBe('Trabajando…');
  await llega('bien');
  const video = uno<HTMLVideoElement>('video');
  expect(video.getAttribute('src')).toBe('blob:0');
  expect(video.controls).toBe(true);
  expect(vivas.get('blob:0')).toBe('video/mp4');
  expect(uno('[data-multimedia="0.3"]')).not.toBeNull();
});

test('Escape lo cierra, suelta el fichero y devuelve el foco', async () => {
  pintar([medio({ clase: 'audio', tipo: 'audio/mpeg' })]);
  pulsar('button');
  await llega('bien');
  const audio = uno('audio');
  expect(vivas.size).toBe(1);
  let fuera = 0;
  const alPulsar = (): void => void fuera++;
  document.addEventListener('keydown', alPulsar);
  const tecla = (key: string): void =>
    void act(() => void audio.dispatchEvent(new KeyboardEvent('keydown', { key, bubbles: true })));
  tecla(' '); // es de sus controles: no pasa de página
  expect(uno('audio')).not.toBeNull();
  tecla('Escape');
  document.removeEventListener('keydown', alPulsar);
  expect(fuera).toBe(0);
  expect(host.querySelector('audio')).toBeNull();
  expect(vivas.size).toBe(0);
  expect(document.activeElement).toBe(uno('[data-multimedia]'));
});

test('cerrarlo antes de que llegue no deja nada, ni al irse la página', async () => {
  pintar([medio({})]);
  pulsar('button');
  pulsar(`[aria-label="${t('pdf.close')}"]`);
  await llega('bien');
  expect(vivas.size).toBe(0);
  pulsar('button');
  await llega('bien');
  expect(vivas.size).toBe(1);
  pintar([]);
  expect(vivas.size).toBe(0);
});

test('lo que no es un vídeo ni un sonido solo se guarda', async () => {
  const { clase: _, ...desconocido } = medio({});
  for (const m of [medio({ clase: '3d' }), medio({ clase: 'flash' }), desconocido]) {
    pedidos = [];
    pintar([{ ...m, nombre: 'pieza.u3d' }]);
    expect(uno('button').getAttribute('aria-label')).toBe('Qué es pieza.u3d');
    pulsar('button');
    expect(uno('[role="status"]').textContent).toBe(t('pdf.media.onlySave'));
    expect(pedidos).toEqual([]);
    act(() => conTexto('Guardar como…').click());
    expect(pedidos).toEqual(['0.0']);
    await llega('bien');
    expect(host.querySelector('video,audio')).toBeNull();
    pintar([]);
  }
});

test('de lo que no va dentro del documento se dice, y ni se guarda ni se busca', () => {
  pintar([medio({ fuera: true, nombre: 'viaje.avi' })]);
  pulsar('button');
  expect(uno('[role="status"]').textContent).toBe(
    'viaje.avi no va dentro del documento, y aquí no se abre nada de fuera.',
  );
  expect(conTexto('Guardar como…')).toBeUndefined();
  expect(pedidos).toEqual([]);
  expect(document.activeElement).toBe(uno('[data-reproductor]')); // para que Escape lo cierre
});

test('si no se saca o el navegador no sabe, se dice', async () => {
  pintar([medio({})]);
  pulsar('button');
  await llega('mal');
  expect(uno('[role="status"]').textContent).toBe('No se pudo extraer demo.mp4.');
  act(() => conTexto('Guardar como…').click());
  expect(pedidos).toEqual(['0.0', '0.0']); // se vuelve a intentar
  pulsar(`[aria-label="${t('pdf.close')}"]`);
  pulsar('button');
  await llega('bien');
  act(() => void uno('video').dispatchEvent(new Event('error')));
  expect(host.querySelector('video')).toBeNull();
  expect(uno('[role="status"]').textContent).toBe(t('pdf.media.notPlayable'));
  act(() => conTexto('Guardar como…').click());
  expect(pedidos).toHaveLength(3); // con los bytes que ya se tienen
});

test('el panel los lista, lleva a su página y los guarda', async () => {
  const idas: number[] = [];
  act(() =>
    render(
      <ListaDeMultimedia
        medios={[medio({ pagina: 4, texto: 'Montaje' }), medio({ id: '1.0', fuera: true })]}
        sacar={sacar}
        onIrA={(n) => idas.push(n)}
        t={t}
      />,
      host,
    ),
  );
  const [dentro, fuera] = [...host.querySelectorAll('li')].map((li) => li.textContent);
  for (const trozo of ['demo.mp4', 'Montaje', 'video/mp4', 'Guardar como…'])
    expect(dentro).toContain(trozo);
  expect(fuera).toContain('no va dentro del documento');
  expect(fuera).not.toContain('Guardar como…');
  act(() => conTexto('Ir a la página 5').click());
  expect(idas).toEqual([5]);
  act(() => conTexto('Guardar como…').click());
  await llega('mal');
  expect(host.textContent).toContain('No se pudo extraer demo.mp4.');
  const quitados: string[] = [];
  act(() =>
    render(
      <ListaDeMultimedia
        medios={[medio({ id: '1.0' }), medio({ id: '1.1', fijo: true })]}
        sacar={sacar}
        onIrA={() => 0}
        onQuitar={(m) => quitados.push(m.id)}
        t={t}
      />,
      host,
    ),
  );
  // El que pone un enlace no se quita por su cuenta; el otro, después de preguntar.
  const quitar = () =>
    [...document.querySelectorAll('button')].filter((b) => b.textContent === 'Quitar');
  expect(quitar()).toHaveLength(1);
  act(() => quitar()[0]!.click());
  expect(quitados).toEqual([]);
  expect(document.body.textContent).toContain('¿Quitar demo.mp4 del documento?');
  await act(async () => {
    quitar().at(-1)!.click();
    await Promise.resolve();
  });
  expect(quitados).toEqual(['1.0']);
  act(() => render(null, host));
  act(() => render(<ListaDeMultimedia medios={[]} sacar={sacar} onIrA={() => 0} t={t} />, host));
  expect(host.textContent).toBe('');
});
