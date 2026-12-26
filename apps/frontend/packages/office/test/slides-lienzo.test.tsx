/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El lienzo de Diapos MONTADO: que las funciones de slides-funciones.test.ts están puestas
 * donde se usan. Deshacer con órdenes de la cinta y con cambios de otra persona, el formato
 * de un objeto, lo bloqueado, y el visor (cuadrícula, lápiz, enlace y ensayo).
 *   cd apps/frontend && bun test packages/office/test/slides-lienzo.test.tsx
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
if (typeof document === 'undefined') GlobalRegistrator.register();

import { afterEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import { DialogosDelEditor, ToastProvider } from '@sytue/ui';
import { docsT, editorT } from '../src/i18n';
import { EditorCtx, EditorI18nCtx } from '../src/editor/context';
import { EMPTY_FORMAT, type EditorContext, type SlidesModel } from '../src/editor/types';
import { exec, getFormatState } from '../src/editor/canvas/exec';
import { SlidesCanvas } from '../src/editor/slides/SlidesCanvas';
import { dispatchSlidesCommand, getSlidesMeta } from '../src/editor/slides/mando';

const t = docsT('es');
let host: HTMLElement | null = null;
let guardado = '';
let pintar: (contenido: string, epoca: number, extra?: Partial<EditorContext>) => void;

afterEach(() => {
  act(() => {
    if (host) render(null, host);
  });
  host?.remove();
  host = null;
  localStorage.clear();
});

const base = (): SlidesModel => ({
  slides: [
    {
      id: 'a',
      boxes: [
        { id: 'x', x: 10, y: 10, w: 40, h: 30, html: '<p>Hola</p>' },
        { id: 'f', x: 60, y: 10, w: 20, h: 20, kind: 'shape', shape: 'rect', html: '' },
      ],
      notes: 'notas secretas',
    },
    { id: 'b', boxes: [], hidden: true },
    {
      id: 'c',
      boxes: [
        { id: 'y', x: 0, y: 0, w: 50, h: 50, html: '<p>Ayuda</p>', link: 'https://sytue.eu/a' },
        { id: 'z', x: 50, y: 0, w: 50, h: 50, html: '<p>No</p>', link: 'javascript:alert(1)' },
      ],
    },
  ],
});

function montar(m: SlidesModel, extra: Partial<EditorContext> = {}): HTMLElement {
  host = document.createElement('div');
  document.body.appendChild(host);
  const nada = async (): Promise<void> => undefined;
  pintar = (content, contentEpoch, mas = {}) => {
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
      content,
      contentEpoch,
      onContentInput: (s: string) => {
        guardado = s;
      },
      fmt: EMPTY_FORMAT,
      exec,
      ui: {
        panel: null,
        settingsOpen: false,
        ruler: false,
        zoom: 100,
        formFill: false,
        track: false,
        mobileView: false,
        mobileReadMode: false,
        mobileSheet: null,
      },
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
      ...mas,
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
  };
  guardado = JSON.stringify(m);
  pintar(guardado, 1);
  return host;
}

const modelo = (): SlidesModel => JSON.parse(guardado) as SlidesModel;
const manda = (...a: Parameters<typeof dispatchSlidesCommand>): void =>
  void act(() => dispatchSlidesCommand(...a));
const orden = (c: 'undo' | 'redo'): void => void act(() => exec(c));
/** Elige la forma (la única caja que no es de texto). */
const elige = (nombre: string, mas: MouseEventInit = {}): void =>
  void act(() => {
    const el = host!.querySelector(`[role="group"][tabindex="0"] [aria-label="${nombre}"]`)!;
    const marco = el.closest('.absolute')!;
    marco.dispatchEvent(
      new PointerEvent('pointerdown', { bubbles: true, cancelable: true, button: 0, ...mas }),
    );
    window.dispatchEvent(new PointerEvent('pointerup', { bubbles: true }));
  });
const visor = (): HTMLElement | null =>
  document.querySelector<HTMLElement>('[role="dialog"][tabindex="-1"]');
const tecla = (key: string, en: Element | null = visor()): void =>
  void act(() => {
    en!.dispatchEvent(new KeyboardEvent('keydown', { key, bubbles: true, cancelable: true }));
  });
const pulsa = (el: Element | null | undefined): void => void act(() => (el as HTMLElement).click());

test('deshacer y rehacer: cada orden es un paso, y volver atrás deja lo mismo que había', () => {
  montar(base());
  const deAntes = guardado;
  expect(getFormatState().canUndo).toBe(false);
  manda('nueva');
  manda('forma', 'ellipse');
  expect(modelo().slides).toHaveLength(4);
  expect(getFormatState().canUndo).toBe(true);
  orden('undo');
  expect(modelo().slides[1]!.boxes.some((b) => b.shape === 'ellipse')).toBe(false);
  orden('undo');
  expect(guardado).toBe(deAntes); // byte a byte
  expect(getFormatState().canUndo).toBe(false);
  orden('redo');
  orden('redo');
  expect(modelo().slides[1]!.boxes.some((b) => b.shape === 'ellipse')).toBe(true);
  expect(getFormatState().canRedo).toBe(false);
});

test('deshacer con otra persona: se va lo mío y se queda lo suyo', () => {
  montar(base());
  elige('Rectángulo');
  manda('organizar', 'flip-h');
  expect(modelo().slides[0]!.boxes[1]!.flipH).toBe(true);
  // Llega un cambio ajeno: otra diapositiva y otra nota.
  const suyo = modelo();
  suyo.slides[0]!.notes = 'de Marta';
  suyo.slides.push({ id: 'd', boxes: [] });
  pintar(JSON.stringify(suyo), 2);
  orden('undo');
  const m = modelo();
  expect(m.slides[0]!.boxes[1]!.flipH).toBeUndefined();
  expect(m.slides[0]!.notes).toBe('de Marta');
  expect(m.slides).toHaveLength(4);
});

test('un cambio ajeno no saca de la diapositiva en que se está', () => {
  const el = montar(base());
  manda('nueva'); // se coloca en ella, la segunda
  const suyo = modelo();
  suyo.slides.unshift({ id: 'primera', boxes: [] });
  pintar(JSON.stringify(suyo), 2);
  expect(el.querySelector('[role="group"][tabindex="0"]')!.getAttribute('aria-label')).toBe(
    'Diapositiva 3 de 5',
  );
});

test('en solo lectura no se deshace ni se cambia nada', () => {
  montar(base(), { soloLectura: true });
  const deAntes = guardado;
  elige('Rectángulo');
  manda('formatPainter');
  orden('undo');
  expect(guardado).toBe(deAntes);
  expect(getSlidesMeta().painter).toBe(false);
});

test('el formato del objeto: solo se escribe lo que se cambia, y lo de serie se quita', () => {
  const el = montar(base());
  elige('Rectángulo');
  manda('objeto');
  const panel = el.querySelector(`[role="group"][aria-label="${t('slides.object.format')}"]`)!;
  expect(panel).not.toBeNull();
  const raya = Array.from(panel.querySelectorAll('select')).find((s) =>
    Array.from(s.options).some((o) => o.value === 'dashDot'),
  )!;
  act(() => {
    raya.value = 'dashDot';
    raya.dispatchEvent(new Event('change', { bubbles: true }));
  });
  expect(modelo().slides[0]!.boxes[1]!.dash).toBe('dashDot');
  act(() => {
    raya.value = '';
    raya.dispatchEvent(new Event('change', { bubbles: true }));
  });
  expect('dash' in modelo().slides[0]!.boxes[1]!).toBe(false);
});

test('copiar formato: de una forma a otra, una sola vez', () => {
  const m = base();
  m.slides[0]!.boxes[1]!.fill = '#DC2626';
  m.slides[0]!.boxes.push({
    id: 'g',
    x: 60,
    y: 50,
    w: 20,
    h: 20,
    kind: 'shape',
    shape: 'ellipse',
    html: '',
  });
  montar(m);
  elige('Rectángulo');
  manda('formatPainter');
  expect(getSlidesMeta().painter).toBe(true);
  elige('Elipse');
  expect(modelo().slides[0]!.boxes[2]!.fill).toBe('#DC2626');
  expect(modelo().slides[0]!.boxes[2]!.shape).toBe('ellipse');
  expect(getSlidesMeta().painter).toBe(false);
});

test('lo bloqueado no se cambia ni al deshacer sin permiso', () => {
  const m: SlidesModel = { ...base(), protect: { slides: ['a'] } as never };
  montar(m, { esPropietario: false });
  const deAntes = guardado;
  elige('Rectángulo');
  manda('organizar', 'flip-h');
  expect(guardado).toBe(deAntes);
  expect(getFormatState().canUndo).toBe(false);
});

test('la cuadrícula: sin las ocultas ni las notas, y salta a la que se elige', () => {
  montar(base());
  manda('presentar', 'inicio');
  expect(visor()).not.toBeNull();
  tecla('g');
  const rejilla = visor()!.querySelector(
    `[role="group"][aria-label="${t('slides.present.grid')}"]`,
  )!;
  const minis = Array.from(rejilla.querySelectorAll('button'));
  expect(minis.map((b) => b.getAttribute('aria-label'))).toEqual([
    t('slides.link.goTo', { n: 1 }),
    t('slides.link.goTo', { n: 3 }),
  ]);
  expect(rejilla.textContent).not.toContain('secretas');
  // Las flechas son de la cuadrícula: la presentación no se mueve de la primera.
  tecla('ArrowRight', minis[0]!);
  expect(visor()!.textContent).toContain('Diapositiva 1 de 3');
  pulsa(minis[1]);
  expect(visor()!.textContent).toContain('Diapositiva 3 de 3');
  // Número + Intro sigue yendo a esa diapositiva, y no a la miniatura que tiene el foco.
  tecla('g');
  const mini = visor()!.querySelectorAll('[role="group"] button')[1]!;
  tecla('1', mini);
  tecla('Enter', mini);
  expect(visor()!.textContent).toContain('Diapositiva 1 de 3');
  // Escape cierra la cuadrícula, y solo la siguiente termina.
  tecla('g');
  tecla('Escape');
  expect(visor()).not.toBeNull();
  tecla('Escape');
  expect(visor()).toBeNull();
});

test('el enlace: solo el seguro, en otra pestaña y sin que la presentación avance', () => {
  montar(base());
  manda('presentar', 'inicio');
  for (const c of ['3', 'Enter']) tecla(c);
  const enlaces = Array.from(visor()!.querySelectorAll('a'));
  expect(enlaces.map((a) => a.getAttribute('href'))).toEqual(['https://sytue.eu/a']);
  expect(enlaces[0]!.target).toBe('_blank');
  expect(enlaces[0]!.rel).toBe('noopener noreferrer');
  expect(visor()!.innerHTML).not.toContain('javascript:');
});

test('el lápiz: dibuja sin avanzar, se borra, y Escape lo suelta antes de salir', () => {
  montar(base());
  const deAntes = guardado;
  manda('presentar', 'inicio');
  tecla('d');
  const lienzo = visor()!.querySelector<SVGSVGElement>('svg.absolute.inset-0')!;
  (lienzo as unknown as { setPointerCapture: () => void }).setPointerCapture = () => undefined;
  const p = (tipo: string, x: number): void =>
    void act(() => {
      lienzo.dispatchEvent(
        new PointerEvent(tipo, { bubbles: true, button: 0, clientX: x, clientY: x }),
      );
    });
  p('pointerdown', 10);
  p('pointermove', 20);
  p('pointerup', 20);
  expect(lienzo.querySelectorAll('path')).toHaveLength(1);
  pulsa(visor());
  expect(visor()!.textContent).toContain('Diapositiva 1 de 3');
  tecla('e');
  expect(visor()!.querySelectorAll('svg.absolute.inset-0 path')).toHaveLength(0);
  tecla('Escape');
  expect(visor()).not.toBeNull();
  tecla('Escape');
  expect(visor()).toBeNull();
  expect(guardado).toBe(deAntes); // los trazos no se guardan
});

/** Ensaya 7,3 s en la primera y 2 en la tercera, y dice que sí a guardarlo. */
async function ensayar(m: SlidesModel, extra?: Partial<EditorContext>): Promise<void> {
  const real = Date.now;
  let ahora = real();
  Date.now = () => ahora;
  try {
    montar(m, extra);
    const espera = (): Promise<void> => new Promise((r) => setTimeout(r, 20));
    // Entrar y salir no es un ensayo: ni pregunta ni guarda.
    manda('presentar', 'ensayo');
    tecla('Escape');
    await act(espera);
    expect(document.body.textContent).not.toContain(t('slides.rehearse.save', { total: '00:00' }));
    manda('presentar', 'ensayo');
    ahora += 7300;
    tecla('ArrowRight'); // la 2.ª está oculta: pasa a la 3.ª
    ahora += 2000;
    tecla('Escape');
    await act(espera);
    const si = Array.from(document.querySelectorAll('button')).find(
      (b) => b.textContent === editorT()('action.save'),
    );
    expect(si).toBeDefined();
    await act(async () => {
      si!.click();
      await espera();
    });
  } finally {
    Date.now = real;
  }
}

test('el ensayo: pregunta, guarda los tiempos y es un solo paso', async () => {
  await ensayar(base());
  expect(modelo().slides.map((s) => s.advance)).toEqual([7.3, undefined, 2]);
  expect(getSlidesMeta().rehearsed).toBe(true);
  orden('undo');
  expect(modelo().slides.map((s) => s.advance)).toEqual([undefined, undefined, undefined]);
  expect(getFormatState().canUndo).toBe(false);
});

test('el ensayo con una diapositiva bloqueada guarda los tiempos de las demás', async () => {
  await ensayar({ ...base(), protect: { slides: ['a'] } }, { esPropietario: false });
  expect(modelo().slides.map((s) => s.advance)).toEqual([undefined, undefined, 2]);
});

test('con el tiempo ensayado avanza sola, y la última se queda', async () => {
  localStorage.setItem('sytue.diapos.avance', '-1');
  const m = base();
  m.slides[0]!.advance = 0.1;
  m.slides[2]!.advance = 0.1;
  montar(m);
  manda('presentar', 'inicio');
  await act(() => new Promise<void>((r) => setTimeout(r, 180)));
  expect(visor()!.textContent).toContain('Diapositiva 3 de 3');
  await act(() => new Promise<void>((r) => setTimeout(r, 180)));
  expect(visor()!.textContent).toContain('Diapositiva 3 de 3');
});
