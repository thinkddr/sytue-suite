/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Recortar un vídeo o un audio: lo que se guarda (vectores comunes con el núcleo y la nativa),
 * lo que hace el reproductor al presentar y los controles del panel.
 */
import { afterAll, afterEach, beforeAll, expect, test } from 'bun:test';
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { render, type JSX } from 'preact';
import { act } from 'preact/test-utils';
import vectores from './vectores/diapos-medios.json';
import { docsT } from '../src/i18n';
import type { SlideBox } from '../src/editor/types';
import { conPunta, segundosDeRecorte, tramoDe } from '../src/editor/slides/recorteMedio';

let host: HTMLElement;
beforeAll(() => {
  if (!GlobalRegistrator.isRegistered) GlobalRegistrator.register();
});
afterEach(() => {
  render(null, host);
  host.remove();
});
afterAll(async () => {
  if (GlobalRegistrator.isRegistered) await GlobalRegistrator.unregister();
});

function pintar(j: JSX.Element): void {
  host = document.body.appendChild(document.createElement('div'));
  act(() => render(j, host));
}

const caja = (b: Partial<SlideBox> = {}): SlideBox =>
  ({
    id: 'm',
    kind: 'media',
    mediaType: 'audio',
    src: 'data:audio/webm;base64,AA',
    x: 0,
    y: 0,
    w: 50,
    h: 20,
    html: '',
    ...b,
  }) as SlideBox;

/** El reproductor montado, con la duración y la marcha puestas a mano: happy-dom no reproduce. */
function medio(dura: number): HTMLAudioElement {
  const m = host.querySelector<HTMLAudioElement>('audio')!;
  let parado = true;
  let t = 0;
  Object.defineProperties(m, {
    duration: { value: dura },
    currentTime: {
      get: () => t,
      set(v: number) {
        t = v;
      },
    },
    paused: { get: () => parado },
    play: {
      value: () => {
        parado = false;
        m.dispatchEvent(new Event('play'));
        return Promise.resolve();
      },
    },
    pause: { value: () => void (parado = true) },
  });
  return m;
}

const va = (m: HTMLAudioElement, t: number): void => {
  m.currentTime = t;
  m.dispatchEvent(new Event('timeupdate'));
};

test('lo que se guarda y el tramo que suena son los de los vectores', () => {
  host = document.createElement('div');
  for (const v of vectores.segundos) expect(segundosDeRecorte(v.de)).toBe(v.a);
  for (const mal of ['3', null, undefined, Number.NaN, Infinity]) {
    expect(segundosDeRecorte(mal)).toBe(0);
  }
  for (const v of vectores.tramos) {
    expect(tramoDe({ ini: v.ini, fin: v.fin }, v.dura)).toEqual([v.de, v.a]);
  }
});

test('una punta no se come a la otra: siempre queda algo que oír', () => {
  host = document.createElement('div');
  expect(conPunta(undefined, 'ini', 3)).toEqual({ ini: 3, fin: 0 });
  expect(conPunta({ ini: 3, fin: 0 }, 'fin', 50, 20)).toEqual({ ini: 3, fin: 16.9 });
  expect(conPunta({ ini: 3, fin: 4 }, 'ini', 0, 20)).toEqual({ ini: 0, fin: 4 });
});

test('al presentar empieza y para donde dice el recorte', async () => {
  const { ReproductorDeMedio } = await import('../src/editor/slides/Medio');
  pintar(<ReproductorDeMedio box={caja({ trimStart: 3, trimEnd: 5 })} style={{}} />);
  const m = medio(20);
  m.dispatchEvent(new Event('loadedmetadata'));
  expect(m.currentTime).toBe(3);
  void m.play();
  va(m, 1); // arrastrar la barra a lo quitado
  expect(m.currentTime).toBe(3);
  va(m, 15.1);
  expect(m.paused).toBe(true);
  void m.play(); // otra vez: desde el principio del trozo
  expect(m.currentTime).toBe(3);
});

test('en bucle vuelve al principio del trozo, no al del fichero', async () => {
  const { ReproductorDeMedio } = await import('../src/editor/slides/Medio');
  pintar(<ReproductorDeMedio box={caja({ trimStart: 3, loop: true })} style={{}} />);
  const m = medio(20);
  expect(m.loop).toBe(false);
  void m.play();
  m.currentTime = 20;
  m.dispatchEvent(new Event('ended'));
  expect(m.currentTime).toBe(3);
  expect(m.paused).toBe(false);
});

test('sin recorte el reproductor queda como estaba', async () => {
  const { ReproductorDeMedio } = await import('../src/editor/slides/Medio');
  pintar(<ReproductorDeMedio box={caja({ loop: true })} style={{}} />);
  const m = medio(20);
  expect(m.loop).toBe(true);
  m.dispatchEvent(new Event('loadedmetadata'));
  void m.play();
  va(m, 19.9);
  expect(m.currentTime).toBe(19.9);
  expect(m.paused).toBe(false);
});

test('el panel corta por donde va el reproductor, y quitar el número quita el recorte', async () => {
  const { RecortarMedio } = await import('../src/editor/slides/RecortarMedio');
  const { EditorI18nCtx } = await import('../src/editor/context');
  const cambios: unknown[] = [];
  const poner = (b: SlideBox): void => {
    act(() =>
      render(
        <EditorI18nCtx.Provider value={docsT('es')}>
          <RecortarMedio box={b} locale="es" onChange={(c) => cambios.push(c)} />
        </EditorI18nCtx.Provider>,
        host,
      ),
    );
  };
  host = document.body.appendChild(document.createElement('div'));
  poner(caja({ trimEnd: 2 }));
  const [empezar, terminar] = Array.from(host.querySelectorAll('button'));
  expect([empezar!.textContent, terminar!.textContent]).toEqual(['Empezar aquí', 'Terminar aquí']);
  expect(empezar!.disabled).toBe(true); // hasta saber cuánto dura
  const m = medio(20);
  act(() => void m.dispatchEvent(new Event('loadedmetadata')));
  expect(host.textContent).toContain('De 0:00,0 a 0:18,0');
  m.currentTime = 4.5;
  act(() => empezar!.click());
  m.currentTime = 12;
  act(() => terminar!.click());
  const [ini, fin] = Array.from(host.querySelectorAll('input'));
  act(() => {
    fin!.value = '';
    fin!.dispatchEvent(new Event('change', { bubbles: true }));
    ini!.value = '99';
    ini!.dispatchEvent(new Event('change', { bubbles: true }));
  });
  expect(cambios).toEqual([
    { trimStart: 4.5, trimEnd: 2 },
    { trimStart: undefined, trimEnd: 8 },
    { trimStart: undefined, trimEnd: undefined },
    { trimStart: 17.9, trimEnd: 2 },
  ]);
  expect(ini!.value).toBe('17.9');
});

test('uno enlazado no se descarga al abrir el panel', async () => {
  const { RecortarMedio } = await import('../src/editor/slides/RecortarMedio');
  const { EditorI18nCtx } = await import('../src/editor/context');
  pintar(
    <EditorI18nCtx.Provider value={docsT('es')}>
      <RecortarMedio
        box={caja({ mediaType: 'video', src: 'https://example.eu/v.mp4' })}
        locale="es"
        onChange={() => undefined}
      />
    </EditorI18nCtx.Provider>,
  );
  expect(host.querySelector('video')!.getAttribute('preload')).toBe('none');
});
