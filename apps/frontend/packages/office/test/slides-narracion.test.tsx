/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La narración de Diapos: lo que se guarda de ella, grabarla mientras se presenta y oírla.
 *   cd apps/frontend/packages/office && bun test test/slides-narracion.test.tsx
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
if (typeof document === 'undefined') GlobalRegistrator.register();

import { afterEach, beforeEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import { DialogosDelEditor, ToastProvider } from '@sytue/ui';
import { docsT } from '../src/i18n';
import { EditorCtx, EditorI18nCtx } from '../src/editor/context';
import {
  EMPTY_FORMAT,
  type EditorContext,
  type Slide,
  type SlideNarration,
  type SlidesModel,
} from '../src/editor/types';
import { exec } from '../src/editor/canvas/exec';
import { sanearModelo } from '../src/editor/slides/cargar';
import { dispatchSlidesCommand } from '../src/editor/slides/mando';
import {
  anotarMomento,
  comoGrabar,
  conNarracion,
  loAbrePowerPoint,
  mediosDe,
  narracionDe,
  pasosGrabados,
  sinNarracion,
  sinVoces,
} from '../src/editor/slides/narracion';
import { SlidesCanvas } from '../src/editor/slides/SlidesCanvas';

const t = docsT('es');
const A = 'aa'.repeat(32);
const B = 'bb'.repeat(32);
const voz = (media = A, ms = 4200) => ({ media, type: 'audio/mp4', ms });
const diapos = (...s: Partial<Slide>[]): Slide[] =>
  s.map((x, i) => ({ id: 'abc'[i]!, boxes: [], ...x }));
/** Una diapositiva con `n` animaciones, cada una con su clic. */
const animada = (n: number, narration?: SlideNarration): Slide => ({
  id: 'a',
  boxes: Array.from({ length: n }, (_, i) => ({
    id: `x${i}`,
    x: 0,
    y: 0,
    w: 10,
    h: 10,
    html: `<p>caja ${i}</p>`,
    anims: [{ type: 'appear', order: i + 1 }],
  })),
  ...(narration ? { narration } : {}),
});

/* ---------- lo guardado ---------- */

test('de lo guardado solo vale una voz bien formada', () => {
  expect(narracionDe({ narration: voz() })).toEqual(voz());
  const mala = (x: unknown) => narracionDe({ narration: x as never });
  for (const x of [
    null,
    'x',
    { type: 'audio/mp4' },
    { media: '../x', type: 'audio/mp4' },
    { media: A.toUpperCase(), type: 'audio/mp4' },
    { media: A, type: 'text/html' },
    { media: A, type: 'constructor' },
  ])
    expect(mala(x)).toBeUndefined();
  expect(mala({ media: A, type: 'audio/webm', ms: '9', de: 'más' })).toEqual({
    media: A,
    type: 'audio/webm',
  });
  expect(narracionDe({ narration: voz(A, 1e12) })?.ms).toBe(3_600_000);
  // Al cargar una presentación, lo que no vale no está.
  const m = sanearModelo({
    slides: diapos({ narration: voz() }, { narration: { media: 'x', type: 'audio/mp4' } }),
  });
  expect(m!.slides.map((s) => 'narration' in s)).toEqual([true, false]);
});

test('los momentos de las animaciones valen si van hacia delante y siguen siendo los mismos', () => {
  const momentos = (steps: unknown) =>
    narracionDe({ narration: { ...voz(), steps } as never })?.steps;
  expect(momentos([0, 10.4, 10.4, 2e9])).toEqual([0, 10, 10, 3_600_000]);
  for (const x of [[], 'x', [3, 1], [-1], ['1'], [Number.NaN], [null], Array(501).fill(1)])
    expect(momentos(x)).toBeUndefined();
  const con = (steps: number[], n: number) => pasosGrabados(animada(n, { ...voz(), steps }));
  expect(con([100, 200], 2)).toEqual([100, 200]);
  expect(con([100, 200], 3)).toBeUndefined(); // se le ha añadido una después
  // Volver atrás olvida lo de después; de un salto se apuntan todos los que pasa.
  expect(anotarMomento([100, 200], 1, 300)).toEqual([100]);
  expect(anotarMomento([100], 3, 300.2)).toEqual([100, 300, 300]);
  // Los que no se llegaron a enseñar salen al final; los que ya no están, no salen.
  const guarda = (steps: number[], n: number) =>
    narracionDe(conNarracion([animada(n)], 'a', { ...voz(), steps })[0]!)?.steps;
  expect(guarda([100], 2)).toEqual([100, 4200]);
  expect(guarda([100, 200], 1)).toEqual([100]);
  expect(guarda([100], 0)).toBeUndefined();
});

test('poner la voz pone lo que se queda en pantalla; quitarla lo quita si era el suyo', () => {
  const uno = conNarracion(diapos({}, { advance: 9 }), 'a', voz());
  expect(uno[0]).toEqual({ id: 'a', boxes: [], narration: voz(), advance: 4.2 });
  expect(uno[1]!.advance).toBe(9);
  expect(sinNarracion(uno, 'a')).toEqual(diapos({}, { advance: 9 }));
  expect(sinNarracion([{ ...uno[0]!, advance: 30 }], 'a')[0]).toEqual({
    id: 'a',
    boxes: [],
    advance: 30,
  });
  const dos = conNarracion(uno, 'b', voz(B));
  expect(mediosDe([...dos, dos[0]!])).toEqual([A, B]);
  expect(sinVoces(dos, [B]).map((s) => narracionDe(s)?.media)).toEqual([A, undefined]);
});

test('se graba en AAC si el navegador sabe, y si no en Opus, y se sabe que PowerPoint no', () => {
  const con = (...x: string[]) => comoGrabar((m) => x.includes(m)).map((o) => o.mimeType);
  const [aac, opus] = ['audio/mp4;codecs=mp4a.40.2', 'audio/webm;codecs=opus'];
  expect(con(opus, aac)).toEqual([aac, opus, undefined]);
  // Un navegador que dice saber `audio/mp4` pero no con AAC grabaría Opus dentro.
  expect(con('audio/mp4', opus)).toEqual([opus, undefined]);
  expect(comoGrabar(() => true).every((o) => o.audioBitsPerSecond === 32_000)).toBe(true);
  expect(loAbrePowerPoint('audio/mp4;codecs=mp4a.40.2')).toBe(true);
  expect(loAbrePowerPoint('audio/mp4')).toBe(true);
  expect(loAbrePowerPoint('audio/mp4;codecs=opus')).toBe(false);
  expect(loAbrePowerPoint('audio/webm;codecs=opus')).toBe(false);
});

/* ---------- grabar y oír, montado ---------- */

let host: HTMLElement | null = null;
let guardado = '';
let ahora = 0;
let microfonos: { abiertos: number; pedidos: number };
let deja = true;
let subidas: { url: string; texto: string }[] = [];
let subir: () => Response;
let sonidos: { que: string; src: string }[] = [];
let suena: HTMLAudioElement | null = null;

/** Las grabaciones que salen vacías, como el AAC de Chrome recién arrancado. */
let vacias = 0;
let formatos: string[] = [];
class Grabadora extends EventTarget {
  static isTypeSupported = (m: string): boolean => m.includes('mp4a') || m.includes('webm');
  state = 'inactive';
  sorda = vacias-- > 0;
  mimeType: string;
  constructor(_f: MediaStream, o?: MediaRecorderOptions) {
    super();
    this.mimeType = o?.mimeType ?? 'audio/webm';
  }
  trozo(texto: string): void {
    const data = new Blob(this.sorda ? [] : [texto]);
    this.dispatchEvent(Object.assign(new Event('dataavailable'), { data }));
  }
  start(cada?: number): void {
    this.state = 'recording';
    if (cada === undefined) formatos.push(this.mimeType);
    else if (this.sorda) this.stop();
    else queueMicrotask(() => this.trozo('prueba'));
  }
  pause(): void {
    this.state = 'paused';
  }
  resume(): void {
    this.state = 'recording';
  }
  stop(): void {
    this.state = 'inactive';
    this.trozo('voz');
    this.dispatchEvent(new Event('stop'));
  }
}
const pista = (): MediaStream => {
  microfonos.abiertos++;
  let viva = true;
  return {
    getTracks: () => [
      {
        stop: () => {
          if (viva) microfonos.abiertos--;
          viva = false;
        },
      },
    ],
    clone: pista,
  } as unknown as MediaStream;
};

const reales = {
  now: Date.now,
  fetch: globalThis.fetch,
  Audio: globalThis.Audio,
  crear: URL.createObjectURL,
  soltar: URL.revokeObjectURL,
};
beforeEach(() => {
  ahora = 1_000_000;
  microfonos = { abiertos: 0, pedidos: 0 };
  deja = true;
  vacias = 0;
  formatos = [];
  subidas = [];
  sonidos = [];
  suena = null;
  subir = () => Response.json({ media: { id: B, type: 'audio/mp4' } }, { status: 201 });
  Date.now = () => ahora;
  Object.defineProperty(globalThis, 'MediaRecorder', { value: Grabadora, configurable: true });
  Object.defineProperty(navigator, 'mediaDevices', {
    configurable: true,
    value: {
      getUserMedia: () => {
        microfonos.pedidos++;
        return deja
          ? Promise.resolve(pista())
          : Promise.reject(Object.assign(new Error('no'), { name: 'NotAllowedError' }));
      },
    },
  });
  globalThis.fetch = (async (url: string, init?: RequestInit) => {
    if (init?.method !== 'POST') return new Response(`audio de ${url.slice(-4)}`);
    subidas.push({ url, texto: await (init.body as Blob).text() });
    return subir();
  }) as unknown as typeof fetch;
  URL.createObjectURL = () => `blob:${sonidos.length}`;
  URL.revokeObjectURL = () => undefined;
  // El reproductor: apunta lo que se le pide, que es lo que se comprueba.
  class Falso extends EventTarget {
    src = '';
    currentTime = 0;
    constructor() {
      super();
      suena = this as unknown as HTMLAudioElement;
    }
    play(): Promise<void> {
      sonidos.push({ que: 'suena', src: this.src });
      return Promise.resolve();
    }
    pause(): void {
      sonidos.push({ que: 'calla', src: this.src });
    }
  }
  globalThis.Audio = Falso as unknown as typeof Audio;
});
afterEach(() => {
  act(() => {
    if (host) render(null, host);
  });
  host?.remove();
  host = null;
  localStorage.clear();
  Date.now = reales.now;
  globalThis.fetch = reales.fetch;
  globalThis.Audio = reales.Audio;
  URL.createObjectURL = reales.crear;
  URL.revokeObjectURL = reales.soltar;
  Reflect.deleteProperty(globalThis, 'MediaRecorder');
  Reflect.deleteProperty(navigator, 'mediaDevices');
});

function montar(m: SlidesModel, extra: Partial<EditorContext> = {}): void {
  host = document.createElement('div');
  document.body.appendChild(host);
  const nada = async (): Promise<void> => undefined;
  guardado = JSON.stringify(m);
  const ctx = {
    doc: { id: 'd', kind: 'presentation', title: 'P' },
    kind: 'presentation',
    locale: 'es',
    t,
    aiEnabled: false,
    esPropietario: true,
    title: 'P',
    setTitle: () => undefined,
    save: 'saved',
    connection: 'online',
    content: guardado,
    contentEpoch: 1,
    onContentInput: (s: string) => {
      guardado = s;
    },
    fmt: EMPTY_FORMAT,
    exec,
    ui: { panel: null, zoom: 100, mobileSheet: null },
    setUi: () => undefined,
    peers: [],
    peerCursors: [],
    sendCursor: () => undefined,
    comments: [],
    reportStats: () => undefined,
    saveNow: () => undefined,
    soloLectura: false,
    exportAs: nada,
    ...extra,
  } as unknown as EditorContext;
  act(() => {
    render(
      <ToastProvider>
        <EditorI18nCtx.Provider value={t}>
          <EditorCtx.Provider value={ctx}>
            <SlidesCanvas ctx={ctx} />
            <DialogosDelEditor />
          </EditorCtx.Provider>
        </EditorI18nCtx.Provider>
      </ToastProvider>,
      host!,
    );
  });
}
const modelo = (): SlidesModel => JSON.parse(guardado) as SlidesModel;
const espera = (ms = 15): Promise<void> => act(() => new Promise<void>((r) => setTimeout(r, ms)));
const manda = (modo: string): void => void act(() => dispatchSlidesCommand('presentar', modo));
const visor = (): HTMLElement => document.querySelector<HTMLElement>('[role="dialog"][tabindex]')!;
const tecla = (key: string): void =>
  void act(() => {
    visor().dispatchEvent(new KeyboardEvent('keydown', { key, bubbles: true }));
  });
const barra = (): HTMLElement | null =>
  document.querySelector<HTMLElement>(
    `[role="group"][aria-label="${t('slides.narration.record')}"]`,
  );
const boton = (nombre: string, en: ParentNode = document): HTMLButtonElement | undefined =>
  Array.from(en.querySelectorAll('button')).find(
    (b) => (b.getAttribute('aria-label') ?? b.textContent) === nombre,
  );
const pulsa = async (nombre: string): Promise<void> => {
  await act(async () => boton(nombre)!.click());
  await espera();
};
const voces = (): (string | undefined)[] => modelo().slides.map((s) => narracionDe(s)?.media);

test('graba la voz de cada diapositiva al pasar, sin soltar el micrófono hasta parar', async () => {
  montar({ slides: diapos({}, {}, {}) });
  manda('narrar');
  // El permiso se pide al pulsar «Grabar», no al abrir.
  expect(microfonos.pedidos).toBe(0);
  await pulsa(t('slides.narration.start'));
  expect([microfonos.pedidos, microfonos.abiertos]).toEqual([1, 2]);
  expect(barra()!.textContent).toContain(t('slides.narration.recording'));
  ahora += 3000;
  await pulsa(t('slides.presenter.pause'));
  ahora += 60_000; // en pausa no cuenta
  await pulsa(t('slides.presenter.resume'));
  ahora += 1200;
  tecla('ArrowRight');
  await espera();
  expect(subidas).toEqual([{ url: '/api/media?id=d', texto: 'voz' }]);
  expect(modelo().slides[0]!.narration).toEqual({ media: B, type: 'audio/mp4', ms: 4200 });
  expect(modelo().slides[0]!.advance).toBe(4.2);
  expect(microfonos.abiertos).toBe(2);
  // Por la segunda se cruza sin decir nada: no deja una toma vacía.
  ahora += 100;
  tecla('ArrowRight');
  ahora += 2000;
  await pulsa(t('macros.stop'));
  expect(voces()).toEqual([B, undefined, B]);
  expect([microfonos.pedidos, microfonos.abiertos]).toEqual([1, 0]);
  // Cada toma es un paso de deshacer.
  tecla('Escape');
  act(() => exec('undo'));
  expect(voces()).toEqual([B, undefined, undefined]);
});

test('con la voz va cuándo se enseñó cada paso de las animaciones', async () => {
  montar({ slides: [animada(3), { id: 'b', boxes: [] }] });
  manda('narrar');
  tecla('ArrowRight'); // antes de grabar no cuenta: al empezar se vuelve al principio
  await pulsa(t('slides.narration.start'));
  ahora += 1000;
  tecla('ArrowRight');
  ahora += 500;
  tecla('ArrowRight');
  tecla('ArrowLeft'); // se arrepiente
  ahora += 500;
  tecla('ArrowRight');
  ahora += 1000;
  await pulsa(t('macros.stop'));
  expect(modelo().slides[0]!.narration).toEqual({ ...voz(B, 3000), steps: [1000, 2000, 3000] });
});

test('salir a media toma la guarda y suelta el micrófono', async () => {
  montar({ slides: diapos({}) });
  manda('narrar');
  await pulsa(t('slides.narration.start'));
  ahora += 5000;
  tecla('Escape');
  await espera();
  expect(voces()).toEqual([B]);
  expect(microfonos.abiertos).toBe(0);
});

test('repetir tira lo que se lleva, y borrar quita la que había', async () => {
  montar({ slides: diapos({ narration: voz(), advance: 4.2 }) });
  manda('narrar');
  await espera();
  // Grabando no suena sola la que hay: se oye si se pide.
  expect(sonidos.filter((s) => s.que === 'suena')).toHaveLength(0);
  await pulsa(t('slides.narration.redo'));
  ahora += 9000;
  await pulsa(t('slides.narration.redo'));
  expect(subidas).toHaveLength(0);
  expect(voces()).toEqual([A]);
  ahora += 2000;
  await pulsa(t('macros.stop'));
  expect(modelo().slides[0]!.narration).toEqual({ media: B, type: 'audio/mp4', ms: 2000 });
  await pulsa(t('slides.narration.remove'));
  expect(modelo().slides[0]).toEqual({ id: 'a', boxes: [] });
  expect(barra()!.textContent).toContain(t('slides.narration.none'));
});

test('sin permiso lo dice; en solo lectura no se graba; lo protegido se salta', async () => {
  deja = false;
  montar({ slides: diapos({}, {}), protect: { slides: ['a'] } }, { esPropietario: false });
  manda('narrar');
  expect(boton(t('slides.narration.start'))!.disabled).toBe(true);
  expect(barra()!.textContent).toContain(t('slides.narration.locked'));
  tecla('ArrowRight');
  await pulsa(t('slides.narration.start'));
  expect(barra()!.textContent).toContain(t('slides.narration.denied'));
  deja = true;
  await pulsa(t('slides.narration.start'));
  ahora += 2000;
  tecla('ArrowLeft'); // a la protegida: sigue grabando sin tocarla
  ahora += 2000;
  tecla('Escape');
  await espera();
  expect(voces()).toEqual([undefined, B]);
  act(() => render(null, host!));
  host!.remove();
  montar({ slides: diapos({}) }, { soloLectura: true });
  manda('narrar');
  expect(barra()).toBeNull();
});

test('si el formato preferido no graba nada, se prueba otra vez y luego el siguiente', async () => {
  const graba = async (sordas: number): Promise<string | undefined> => {
    vacias = sordas;
    await pulsa(t('slides.narration.start'));
    const dice = barra()!.textContent!;
    if (dice.includes(t('slides.narration.noMic'))) return undefined;
    await pulsa(t('macros.stop'));
    return formatos.at(-1);
  };
  montar({ slides: diapos({}) });
  manda('narrar');
  expect(await graba(1)).toContain('mp4a');
  expect(await graba(2)).toContain('webm');
  expect(await graba(9)).toBeUndefined();
  expect(microfonos.abiertos).toBe(0);
});

test('si no se puede guardar, la toma no se pierde: se vuelve a intentar', async () => {
  subir = () => new Response('{}', { status: 502 });
  montar({ slides: diapos({}) });
  manda('narrar');
  await pulsa(t('slides.narration.start'));
  ahora += 1000;
  await pulsa(t('macros.stop'));
  expect(voces()).toEqual([undefined]);
  expect(document.body.textContent).toContain(t('slides.narration.failed', { n: 1 }));
  subir = () => Response.json({ media: { id: B, type: 'audio/mp4' } }, { status: 201 });
  await pulsa(t('list.retry'));
  expect(voces()).toEqual([B]);
  expect(subidas.map((s) => s.texto)).toEqual(['voz', 'voz']);
});

test('al presentar suena la de cada diapositiva, se para con la pantalla en negro y se calla al irse', async () => {
  montar({ slides: diapos({ narration: voz() }, {}) });
  manda('inicio');
  await espera();
  const ruidos = (): string[] => sonidos.map((s) => s.que);
  expect(ruidos()).toEqual(['suena']);
  tecla('b');
  expect(ruidos()).toEqual(['suena', 'calla']);
  tecla('b');
  await espera();
  expect(ruidos()).toEqual(['suena', 'calla', 'suena']);
  await pulsa(t('slides.narration.quiet'));
  expect(ruidos().at(-1)).toBe('calla');
  await pulsa(t('slides.narration.listen'));
  expect(ruidos().at(-1)).toBe('suena');
  tecla('ArrowRight');
  expect(ruidos().at(-1)).toBe('calla');
  expect(boton(t('slides.narration.listen'))).toBeUndefined();
  // Ensayando no suena.
  tecla('Escape');
  sonidos = [];
  manda('ensayo');
  await espera();
  expect(ruidos()).toEqual([]);
});

test('avanzando sola espera a que acabe la voz, y sin poder oírla avanza igual', async () => {
  localStorage.setItem('sytue.diapos.avance', '-1');
  const m = { slides: diapos({ narration: voz(), advance: 0.1 }, {}) };
  montar(m);
  manda('inicio');
  await espera(180);
  expect(visor().textContent).toContain('Diapositiva 1 de 2');
  await act(async () => {
    suena!.dispatchEvent(new Event('ended'));
  });
  expect(visor().textContent).toContain('Diapositiva 2 de 2');
  tecla('Escape');
  globalThis.fetch = (async () => new Response('', { status: 404 })) as unknown as typeof fetch;
  manda('inicio');
  await espera();
  expect(visor().textContent).toContain(t('slides.narration.playFailed'));
  await espera(180);
  expect(visor().textContent).toContain('Diapositiva 2 de 2');
});

test('avanzando sola, las animaciones salen cuando salieron al grabar y esperan a la voz', async () => {
  localStorage.setItem('sytue.diapos.avance', '-1');
  const grabada = animada(2, { ...voz(A, 400), steps: [60, 200] });
  montar({
    slides: [
      { ...grabada, advance: 0.4 },
      { id: 'b', boxes: [] },
    ],
  });
  manda('inicio');
  await espera();
  const vistas = (): boolean[] => [0, 1].map((i) => visor().textContent!.includes(`caja ${i}`));
  await espera(120);
  expect(vistas()).toEqual([false, false]); // la voz no ha empezado a andar
  suena!.currentTime = 0.06;
  await espera(80);
  expect(vistas()).toEqual([true, false]);
  suena!.currentTime = 0.2;
  await espera(180);
  expect(vistas()).toEqual([true, true]);
});
