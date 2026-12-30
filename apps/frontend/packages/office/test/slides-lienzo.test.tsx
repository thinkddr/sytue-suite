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
import {
  EMPTY_FORMAT,
  type CommentItem,
  type EditorContext,
  type SlidesModel,
} from '../src/editor/types';
import type { ComentarioImportado } from '../src/lib/comentarios-importados';
import { exec, getFormatState } from '../src/editor/canvas/exec';
import { AccesibilidadPanel } from '../src/editor/panels/AccesibilidadPanel';
import { CommentsPanel } from '../src/editor/panels/CommentsPanel';
import { EcuacionDialog } from '../src/editor/dialogs/EcuacionDialog';
import { ECUACION, ecuacionHtml } from '../src/editor/ecuaciones';
import { FormaSvg } from '../src/editor/slides/caja';
import { SlidesCanvas } from '../src/editor/slides/SlidesCanvas';
import { anclaDeLaActiva, dispatchSlidesCommand, getSlidesMeta } from '../src/editor/slides/mando';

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
              {ctx.ui.panel === 'accesibilidad' && <AccesibilidadPanel ctx={ctx} />}
              {ctx.ui.panel === 'comentarios' && <CommentsPanel ctx={ctx} />}
              {ctx.ui.ecuacion && (
                <EcuacionDialog ctx={ctx} onClose={() => ctx.setUi({ ecuacion: false })} />
              )}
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

test('los tiradores amarillos retocan la forma, y cada arrastre es un paso', () => {
  const m = base();
  m.slides[0]!.boxes[1]!.shape = 'rightArrow';
  montar(m);
  elige('Flecha a la derecha');
  const tiradores = (): HTMLElement[] => [...host!.querySelectorAll<HTMLElement>('[data-tirador]')];
  expect(tiradores()).toHaveLength(2);
  const forma = (): string => modelo().slides[0]!.boxes[1]!.shape!;
  const [caja] = [modelo().slides[0]!.boxes[1]!];
  tecla('ArrowUp', tiradores()[0]);
  tecla('ArrowRight', tiradores()[1]);
  const [grueso, punta] = forma().split(':')[1]!.split(',').map(Number);
  expect(grueso).toBeGreaterThan(50000);
  expect(punta).toBeLessThan(50000);
  expect(modelo().slides[0]!.boxes[1]).toMatchObject({ x: caja!.x, y: caja!.y, w: caja!.w });
  const el = tiradores()[0]!;
  el.setPointerCapture = () => undefined;
  const antes = forma();
  for (const [tipo, clientY] of [
    ['pointerdown', 0],
    ['pointermove', 1],
    ['pointermove', 2],
    ['pointerup', 2],
  ] as const)
    act(() => {
      el.dispatchEvent(
        new PointerEvent(tipo, { bubbles: true, cancelable: true, button: 0, clientY }),
      );
    });
  expect(forma()).not.toBe(antes);
  orden('undo');
  expect(forma()).toBe(antes);
});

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

test('una línea lleva punta al inicio, al final o en los dos, y sin ella no se escribe', () => {
  const m = base();
  m.slides[0]!.boxes[1]!.shape = 'line';
  const el = montar(m);
  elige(t('slides.shape.line'));
  const boton = (k: 'arrowStart' | 'arrowEnd'): HTMLElement =>
    el.querySelector<HTMLElement>(`button[aria-label="${t(`connector.${k}`)}"]`)!;
  const puntas = (): number => el.querySelectorAll('svg path[d^="M"][fill="none"]').length;
  const antes = puntas();
  pulsa(boton('arrowStart'));
  expect(modelo().slides[0]!.boxes[1]).toMatchObject({ shape: 'line', startArrow: true });
  expect(boton('arrowStart').getAttribute('aria-pressed')).toBe('true');
  pulsa(boton('arrowEnd'));
  expect(modelo().slides[0]!.boxes[1]).toMatchObject({ shape: 'arrow', startArrow: true });
  expect(puntas()).toBeGreaterThan(antes);
  pulsa(boton('arrowStart'));
  pulsa(boton('arrowEnd'));
  expect(modelo().slides[0]!.boxes[1]!.shape).toBe('line');
  expect('startArrow' in modelo().slides[0]!.boxes[1]!).toBe(false);
});

test('las puntas son las que dibuja el núcleo', () => {
  host = document.body.appendChild(document.createElement('div'));
  const trazos = (b: { shape: 'line' | 'arrow'; startArrow?: true }): (string | null)[] => {
    act(() => render(<FormaSvg b={b} w={200} h={100} style={{}} />, host!));
    return Array.from(host!.querySelectorAll('path')).map((p) => p.getAttribute('d'));
  };
  const [inicio, fin] = ['M14 43 L2 50 L14 57', 'M186 43 L198 50 L186 57'];
  expect(trazos({ shape: 'line' })).toEqual([]);
  expect(trazos({ shape: 'line', startArrow: true })).toEqual([inicio]);
  expect(trazos({ shape: 'arrow', startArrow: true })).toEqual([fin, inicio]);
});

test('se escribe en una forma: centrado, encima de ella, y sin escribir nada no cambia nada', () => {
  const el = montar(base());
  const deAntes = guardado;
  const marco = (): HTMLElement =>
    el.querySelector<HTMLElement>('[role="group"][tabindex="0"] [data-boxframe]')!;
  const caja = (): HTMLElement | null => el.querySelector<HTMLElement>('[data-slidebox="f"]');
  const doble = (): void =>
    void act(() => {
      marco().dispatchEvent(new MouseEvent('dblclick', { bubbles: true, cancelable: true }));
    });
  expect(caja()).toBeNull();
  doble();
  expect(caja()!.style.textAlign || caja()!.innerHTML).toContain('center');
  expect(document.activeElement).toBe(caja());
  // La forma se sigue viendo debajo, y mientras se escribe su marco no es una imagen.
  expect(caja()!.parentElement!.querySelector('svg')).not.toBeNull();
  expect(caja()!.closest('[data-boxframe]')).toBeNull();
  tecla('Escape', caja());
  expect(caja()).toBeNull();
  expect(guardado).toBe(deAntes);

  doble();
  act(() => {
    caja()!.innerHTML = '<p style="text-align:center">Paso 1</p>';
    caja()!.blur();
  });
  expect(modelo().slides[0]!.boxes[1]!.html).toContain('Paso 1');
  // Lo escrito se ve en el escenario, y la forma pasa a llamarse por su texto.
  expect(marco().getAttribute('aria-label')).toBe('Paso 1');
  expect(marco().textContent).toContain('Paso 1');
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

test('transiciones que enseñan la que sale: la dibujan debajo y la sueltan al acabar', async () => {
  const caja = (id: string, texto: string) => ({ id, x: 0, y: 0, w: 50, h: 50, html: texto });
  montar({
    slides: [
      { id: 'a', boxes: [caja('x', 'Primera')] },
      {
        id: 'b',
        transition: 'wipe',
        transitionMs: 100,
        boxes: [
          caja('y', 'Segunda'),
          { ...caja('z', 'Paso'), anims: [{ type: 'fade', order: 1 }] },
        ],
      },
    ],
  });
  manda('presentar', 'inicio');
  const sale = (): HTMLElement | null =>
    visor()!.querySelector<HTMLElement>('.relative.overflow-hidden > [aria-hidden="true"]');
  expect(sale()).toBeNull();
  tecla('ArrowRight');
  expect(sale()?.textContent).toContain('Primera');
  const entra = sale()!.nextElementSibling as HTMLElement;
  expect(entra.textContent).toContain('Segunda');
  expect(entra.style.clipPath).toStartWith('path(');
  await act(() => new Promise((r) => setTimeout(r, 250)));
  expect(sale()).toBeNull();
  expect(visor()!.textContent).not.toContain('Primera');
  expect(entra.style.clipPath).toBe('');
  // Revelar un paso, o volver atrás dentro de la misma diapositiva, no la repite.
  tecla('ArrowRight');
  tecla('ArrowLeft');
  expect(sale()).toBeNull();
  // Al volver a una sin transición, tampoco.
  tecla('ArrowLeft');
  expect(visor()!.textContent).toContain('Primera');
  expect(sale()).toBeNull();
});

test('secciones: se añaden desde la cinta, se pliegan, se mueven y se quitan en el carril', async () => {
  const h = montar(base());
  const cabeceras = (): string[] =>
    [...h.querySelectorAll<HTMLElement>('[data-seccion] [aria-expanded]:not([aria-haspopup])')].map(
      (b) => `${b.title}|${b.textContent}`,
    );
  const miniaturas = (): number => h.querySelectorAll('[data-reorder-id]').length;
  const pulsa = (el: Element | null | undefined): void =>
    void act(() => (el as HTMLElement).click());
  const enMenu = (seccion: string, rotulo: string): void => {
    pulsa(h.querySelector(`[data-seccion] [aria-label="Más acciones para «${seccion}»"]`));
    const items = [...document.querySelectorAll<HTMLElement>('[role="menuitem"]')];
    pulsa(items.find((x) => x.textContent === rotulo));
  };
  expect(cabeceras()).toEqual([]);

  pulsa(h.querySelector('[aria-label="Diapositiva 3 de 3"]'));
  await act(async () => dispatchSlidesCommand('seccion'));
  const campo = document.querySelector<HTMLInputElement>('dialog input, [role="dialog"] input')!;
  expect(campo.value).toBe('Sección sin título');
  await act(async () => {
    campo.value = 'Ayuda';
    campo.dispatchEvent(new Event('input', { bubbles: true }));
  });
  await act(async () =>
    [...campo.closest('dialog, [role="dialog"]')!.querySelectorAll('button')].at(-1)!.click(),
  );
  expect(modelo().slides.map((s) => s.section)).toEqual([
    'Sección predeterminada',
    undefined,
    'Ayuda',
  ]);
  expect(cabeceras()).toEqual(['Sección predeterminada|Sección predeterminada2', 'Ayuda|Ayuda1']);

  // Plegar esconde las suyas; al ir a una de ellas se despliega.
  pulsa(h.querySelector('[title="Sección predeterminada"]'));
  expect(miniaturas()).toBe(1);
  pulsa(h.querySelector('[title="Sección predeterminada"]'));
  expect(miniaturas()).toBe(3);

  enMenu('Ayuda', 'Subir');
  expect(modelo().slides.map((s) => s.id)).toEqual(['c', 'a', 'b']);
  expect(h.querySelector('[aria-current="true"]')!.getAttribute('aria-label')).toBe(
    'Diapositiva 1 de 3',
  );
  enMenu('Sección predeterminada', 'Quitar sección');
  expect(modelo().slides.map((s) => s.section)).toEqual(['Ayuda', undefined, undefined]);
  enMenu('Ayuda', 'Quitar todas las secciones');
  expect(cabeceras()).toEqual([]);
  expect(guardado).not.toContain('section');

  // En solo lectura se ven y se pliegan, sin menú.
  const m = base();
  m.slides[0]!.section = 'Una';
  act(() => render(null, h));
  const lee = montar(m, { soloLectura: true });
  expect(lee.querySelectorAll('[data-seccion] button')).toHaveLength(1);
});

/** Hace algo y espera a lo que pide por la red. */
const haz = async (f: () => unknown): Promise<void> => {
  await act(async () => void f());
  await act(async () => new Promise((r) => setTimeout(r, 5)));
};

test('reutilizar: de otra presentación se eligen diapositivas y entran detrás de la activa', async () => {
  const m = base();
  const traidos: ComentarioImportado[][] = [];
  montar(m, {
    importComments: async (c) => {
      traidos.push([...c]);
    },
  });
  const pedidos: string[] = [];
  const fetchAntes = globalThis.fetch;
  const voz = { media: 'bb'.repeat(32), type: 'audio/mp4', ms: 900 };
  const otra: SlidesModel = {
    theme: 'arena',
    slides: [
      {
        id: 'q',
        narration: { media: 'aa'.repeat(32), type: 'audio/mp4' },
        boxes: [{ id: '1', x: 0, y: 0, w: 9, h: 9, html: '<h1>Uno</h1>' }],
      },
      {
        id: 'r',
        section: 'Cifras',
        narration: voz,
        notes: 'n',
        boxes: [{ id: '1', x: 0, y: 0, w: 9, h: 9, html: '<h1>Dos</h1>' }],
      },
    ],
  };
  let sirve = true;
  globalThis.fetch = (async (u: string, init?: RequestInit) => {
    pedidos.push(`${init?.method === 'POST' ? 'POST ' : ''}${u}`);
    if (u.startsWith('/api/comments'))
      return Response.json({
        comments: [
          {
            id: 'u',
            anchor: { slide: 'r', text: 'Diapositiva 2' },
            body: 'Más grande',
            resolved: false,
            author_name: 'Ana',
            created_at: '2026-12-29T10:00:00Z',
          },
        ],
      });
    if (u.startsWith('/api/media') && !sirve) return new Response('', { status: 404 });
    if (u.startsWith('/api/media'))
      return init?.method === 'POST'
        ? Response.json({ media: { id: voz.media, type: voz.type } })
        : new Response('la voz');
    return Response.json(
      u.startsWith('/api/documents')
        ? {
            documents: [
              { id: 'd', title: 'La abierta' },
              { id: 'e', title: 'Ventas' },
            ],
          }
        : { state: { registers: { 'doc:slides': { value: JSON.stringify(otra) } } } },
    );
  }) as unknown as typeof fetch;
  try {
    const boton = (x: string): HTMLButtonElement =>
      [...document.querySelectorAll('button')].find((b) => b.textContent?.trim() === x)!;
    const casilla = (x: string): HTMLInputElement =>
      [...document.querySelectorAll('label')]
        .find((l) => l.textContent?.trim() === x)!
        .querySelector('input') ?? document.querySelector<HTMLInputElement>(`[aria-label="${x}"]`)!;
    manda('reutilizar');
    expect(boton(t('action.insert')).disabled).toBe(true);
    await haz(() => boton(t('list.heading.presentation')).click());
    // La que está abierta no se ofrece.
    expect(document.body.textContent).not.toContain('La abierta');
    expect(boton('Ventas')).toBeDefined();
    // Escape cierra solo el selector, que es lo de encima.
    tecla('Escape', document.activeElement);
    expect(boton('Ventas')).toBeUndefined();
    await haz(() => boton(t('list.heading.presentation')).click());
    await haz(() => boton('Ventas').click());
    expect(pedidos.slice(-3)).toEqual([
      '/api/documents?kind=presentation&limit=100',
      '/api/state?id=e',
      '/api/comments?id=e',
    ]);
    expect(document.body.textContent).not.toContain(t('slides.reuse.locks'));
    act(() => casilla(`${t('slides.number', { n: 2 })}: Dos`).click());
    act(() => casilla(t('slides.reuse.keepTheme')).click());
    // Las secciones y los comentarios, solo si se piden.
    act(() => casilla(t('slides.reuse.sections')).click());
    act(() => casilla(t('slides.reuse.comments')).click());
    pedidos.length = 0;
    await haz(() => boton(t('action.insert')).click());
    // La voz se trae con ella: solo la de la elegida, y antes de insertar.
    expect(pedidos).toEqual([`/api/media?id=e&media=${voz.media}`, 'POST /api/media?id=d']);
    expect(modelo().slides[1]!.narration).toEqual(voz);
    expect(modelo().slides.map((x) => x.id)).toEqual(['a', modelo().slides[1]!.id, 'b', 'c']);
    const pre = t('slides.section.default');
    expect(modelo().slides.map((x) => x.section)).toEqual([pre, 'Cifras', pre, undefined]);
    expect(traidos).toEqual([
      [
        {
          id: '1',
          text: 'Ana, 2026-12-29: Más grande',
          quote: t('slides.number', { n: 2 }),
          anchored: false,
          slide: modelo().slides[1]!.id,
        },
      ],
    ]);
    orden('undo');
    // Si no se puede traer, entra sin ella y se dice.
    sirve = false;
    // Sus bloqueos se quedan en ella, y también se dice.
    Object.assign(otra, { protect: { slides: ['r'] } });
    manda('reutilizar');
    await haz(() => boton(t('list.heading.presentation')).click());
    await haz(() => boton('Ventas').click());
    expect(document.body.textContent).toContain(t('slides.reuse.locks'));
    act(() => casilla(`${t('slides.number', { n: 2 })}: Dos`).click());
    act(() => casilla(t('slides.reuse.keepTheme')).click());
    await haz(() => boton(t('action.insert')).click());
    expect(document.body.textContent).toContain(t('slides.narration.importFailed'));
    expect(modelo().protect).toBeUndefined();
  } finally {
    globalThis.fetch = fetchAntes;
  }
  const s = modelo().slides;
  expect(s.map((x) => x.id)).toEqual(['a', s[1]!.id, 'b', 'c']); // deshacer volvió a la 1.ª
  expect(s[1]).toMatchObject({ notes: 'n', bg: '#FED7AA' });
  expect(s[1]!.narration).toBeUndefined();
  expect(s[1]!.id).not.toBe('r');
  expect(s[1]!.boxes[0]!.html).toBe('<h1><span style="font-family:Georgia">Dos</span></h1>');
  orden('undo');
  expect(modelo().slides).toHaveLength(3);
});

test('reutilizar: lo que no se puede leer se dice y no cambia nada', async () => {
  montar(base());
  const fetchAntes = globalThis.fetch;
  globalThis.fetch = (async () =>
    Response.json({ kind: 'document', content: '' })) as unknown as typeof fetch;
  const antes = guardado;
  try {
    manda('reutilizar');
    const campo = document.querySelector<HTMLInputElement>('input[type="file"][accept*=".odp"]')!;
    Object.defineProperty(campo, 'files', { value: [new File(['x'], 'a.pptx')] });
    await haz(() => campo.dispatchEvent(new Event('change', { bubbles: true })));
    expect(document.body.textContent).toContain(t('import.error.title'));
  } finally {
    globalThis.fetch = fetchAntes;
  }
  expect(guardado).toBe(antes);
});

test('el comentario de una diapositiva dice dónde está hoy y lleva a ella', () => {
  const comentario = (id: string, slide: string): CommentItem => ({
    id,
    document_id: 'd',
    author_sub: 's',
    author_name: 'Ana',
    anchor: { slide, text: 'Diapositiva 9' },
    body: 'Revisar',
    resolved: false,
    created_at: '2026-12-29T10:00:00Z',
    updated_at: '2026-12-29T10:00:00Z',
  });
  const fetchAntes = globalThis.fetch;
  globalThis.fetch = (async () => new Response('', { status: 401 })) as unknown as typeof fetch;
  const ui = { ...({} as EditorContext['ui']), panel: 'comentarios' as const, zoom: 100 };
  montar(base(), { ui, comments: [comentario('u', 'c'), comentario('v', 'borrada')] });
  const [vivo, ido] = [...document.querySelectorAll('article')];
  const ir = [...vivo!.querySelectorAll('button')].find(
    (b) => b.textContent === t('slides.number', { n: 3 }),
  )!;
  expect(anclaDeLaActiva(t)).toEqual({ slide: 'a', text: t('slides.number', { n: 1 }) });
  pulsa(ir);
  expect(getSlidesMeta().activeIndex).toBe(2);
  expect(anclaDeLaActiva(t)?.slide).toBe('c');
  // De una que ya no está queda lo que se citó.
  expect(ido!.textContent).toContain('«Diapositiva 9»');
  globalThis.fetch = fetchAntes;
});

test('presentación personalizada: se crea, se ordena, se presenta y vuelve a la entera', () => {
  montar(base());
  const dialogo = (): HTMLElement => document.querySelector<HTMLElement>('[role="dialog"]')!;
  const boton = (texto: string): HTMLButtonElement =>
    [...dialogo().querySelectorAll<HTMLButtonElement>('button')].find(
      (b) => (b.getAttribute('aria-label') ?? b.textContent) === texto,
    )!;
  const n = (i: number): string => t('slides.number', { n: i });
  manda('presentar', 'pases');
  expect(dialogo().textContent).toContain(t('slides.shows.empty'));
  expect(boton(t('slides.present')).disabled).toBe(true);
  pulsa(boton(`${t('action.add')}: ${n(1)}`));
  pulsa(boton(`${t('action.add')}: ${n(3)}`));
  pulsa(boton(`${t('common.moveUp')}: ${n(3)}`));
  // Ya es la primera: «Subir» se apaga y el foco pasa a su «Bajar».
  expect(document.activeElement?.getAttribute('aria-label')).toBe(
    `${t('common.moveDown')}: ${n(3)}`,
  );
  pulsa(boton(t('slides.present')));
  expect(modelo().shows).toEqual([
    { id: expect.any(String), name: t('slides.shows.defaultName', { n: 1 }), slides: ['c', 'a'] },
  ]);
  // Empieza por la tercera, sigue la primera y ahí acaba.
  expect(visor()!.textContent).toContain('Ayuda');
  tecla('ArrowRight');
  expect(visor()!.textContent).toContain('Hola');
  tecla('ArrowRight');
  expect(visor()!.textContent).toContain('Hola');
  tecla('Escape');
  expect(visor()).toBeNull();
  // La entera sigue siendo la entera.
  manda('presentar', 'inicio');
  expect(visor()!.textContent).toContain('Hola');
  tecla('Escape');
  orden('undo');
  expect(modelo().shows).toBeUndefined();
});

test('accesibilidad: lo de encima de una foto se mira al leerla, y lo del patrón lleva al patrón', async () => {
  const { getContext } = HTMLCanvasElement.prototype;
  Object.defineProperties(Image.prototype, {
    decode: { configurable: true, value: async () => undefined },
    naturalWidth: { configurable: true, value: 2 },
    naturalHeight: { configurable: true, value: 1 },
  });
  HTMLCanvasElement.prototype.getContext = (() => ({
    drawImage: () => undefined,
    getImageData: () => ({ data: [0, 0, 0, 255, 0, 0, 0, 255] }),
  })) as never;
  const ui = { ...({} as EditorContext['ui']), panel: 'accesibilidad' as const, zoom: 100 };
  try {
    await haz(() =>
      montar(
        {
          slides: [
            {
              id: 'a',
              bgImage: 'data:image/png;base64,AAAA',
              boxes: [{ id: 't', x: 5, y: 5, w: 90, h: 15, html: '<h1>Negro sobre negro</h1>' }],
            },
          ],
          master: {
            boxes: [
              { id: 'p', x: 5, y: 90, w: 40, h: 8, html: '<p style="font-size:9px">Pie</p>' },
            ],
          },
        },
        { ui },
      ),
    );
    await act(async () => void (await new Promise((r) => setTimeout(r, 20))));
    const n = t('slides.number', { n: 1 });
    expect(document.body.textContent).toContain(`${n}: Negro sobre negro`);
    pulsa(
      [...document.querySelectorAll('button')].find(
        (b) => b.textContent === `${t('slides.master.aria')}: Pie`,
      ),
    );
    expect(document.body.textContent).toContain(t('slides.master.close'));
    pulsa(
      document.querySelector(
        `[aria-label="${t('accessibility.fix')} (${t('slides.master.aria')}: Pie)"]`,
      ),
    );
    expect(modelo().master!.boxes[0]!.html).toBe('<p style="font-size:12px">Pie</p>');
  } finally {
    HTMLCanvasElement.prototype.getContext = getContext;
    for (const k of ['decode', 'naturalWidth', 'naturalHeight'])
      Reflect.deleteProperty(Image.prototype, k);
  }
});

test('una personalizada se ensaya: los tiempos quedan en la presentación', async () => {
  const real = Date.now;
  let ahora = real();
  Date.now = () => ahora;
  const espera = (): Promise<void> => new Promise((r) => setTimeout(r, 20));
  const boton = (texto: string): HTMLButtonElement =>
    [...document.querySelectorAll('button')].find((b) => b.textContent === texto)!;
  try {
    montar({ ...base(), shows: [{ id: 'p', name: 'Corta', slides: ['c', 'a', 'c'] }] });
    manda('presentar', 'pases');
    pulsa(boton(t('slides.rehearse')));
    expect(document.querySelectorAll('[role="dialog"]')).toHaveLength(1); // solo el visor
    for (const [ms, tecla_] of [
      [4000, 'ArrowRight'],
      [2000, 'ArrowRight'],
      [7000, 'Escape'],
    ] as const) {
      ahora += ms;
      tecla(tecla_);
    }
    await act(espera);
    expect(document.body.textContent).toContain(
      editorT()('slides.rehearse.save', { total: '0:13' }),
    );
    await act(async () => {
      boton(editorT()('action.save')).click();
      await espera();
    });
  } finally {
    Date.now = real;
  }
  // La tercera sale dos veces: cuenta la más larga.
  expect(modelo().slides.map((s) => s.advance)).toEqual([2, undefined, 7]);
});

test('una personalizada con Cast: al público se le cuentan sus diapositivas', async () => {
  const vistas: unknown[] = [];
  const antes = { fetch: globalThis.fetch, open: window.open };
  window.open = ((url: string) => (url ? {} : null)) as unknown as typeof window.open; // sin moderador
  globalThis.fetch = ((_: string, init: RequestInit) => {
    const cuerpo = JSON.parse(String(init.body)) as { index: number; total: number };
    if (init.method === 'PUT') vistas.push([cuerpo.index, cuerpo.total]);
    return Promise.resolve(Response.json({ videoId: 'v9' }));
  }) as unknown as typeof fetch;
  const espera = (): Promise<void> => new Promise((r) => setTimeout(r, 20));
  const boton = (texto: string): HTMLButtonElement =>
    [...document.querySelectorAll('button')].find((b) => b.textContent === texto)!;
  try {
    montar({ ...base(), shows: [{ id: 'p', name: 'Corta', slides: ['c', 'a', 'c'] }] });
    manda('presentar', 'pases');
    pulsa(boton(t('slides.cast.present')));
    await act(async () => {
      boton(t('slides.cast.start')).click();
      await espera();
    });
    expect(visor()!.textContent).toContain('Ayuda');
    await act(async () => {
      tecla('ArrowRight');
      await espera();
    });
    expect(vistas).toEqual([
      [0, 3],
      [1, 3],
    ]);
  } finally {
    globalThis.fetch = antes.fetch;
    window.open = antes.open;
  }
});

test('accesibilidad: el panel dice qué hay, lleva a cada sitio y corrige lo que se puede', async () => {
  const ui = { ...({} as EditorContext['ui']), panel: 'accesibilidad' as const, zoom: 100 };
  montar(
    {
      slides: [
        {
          id: 'a',
          boxes: [{ id: 't', x: 5, y: 5, w: 90, h: 15, html: '<h1>Ventas</h1>' }],
        },
        {
          id: 'b',
          boxes: [
            { id: 'u', x: 5, y: 5, w: 90, h: 15, html: '<h1>Ventas</h1>' },
            {
              id: 'i',
              x: 5,
              y: 30,
              w: 20,
              h: 20,
              kind: 'image',
              html: '',
              src: 'data:image/png;base64,AA==',
            },
            {
              id: 'j',
              x: 30,
              y: 30,
              w: 20,
              h: 20,
              kind: 'image',
              html: '',
              src: 'data:image/png;base64,AA==',
            },
          ],
        },
      ],
    },
    { ui },
  );
  await haz(() => undefined);
  const panel = (): HTMLElement => host!.querySelector<HTMLElement>('section')!.parentElement!;
  const boton = (n: string | RegExp): HTMLButtonElement =>
    [...panel().querySelectorAll('button')].find((b) => {
      const nombre = b.getAttribute('aria-label') ?? b.textContent!.trim();
      return typeof n === 'string' ? nombre === n : n.test(nombre);
    })!;
  expect([...panel().querySelectorAll('h3')].map((h) => h.textContent)).toEqual([
    'Títulos repetidos',
    'Objetos sin texto alternativo',
  ]);
  expect(panel().querySelector('[role="status"]')!.textContent).toBe('Por revisar: 3');

  // Ir: a su diapositiva, con la caja elegida y el foco donde se describe.
  await haz(() => boton('Diapositiva 2: Imagen').click());
  const campo = document.activeElement as HTMLInputElement;
  expect(campo.hasAttribute('data-campo-alt')).toBe(true);

  // Corregir: el título se distingue, y el foco pasa al arreglo siguiente.
  boton('Corregir (Diapositiva 2: Ventas)').focus();
  await haz(() => boton('Corregir (Diapositiva 2: Ventas)').click());
  expect(modelo().slides[1]!.boxes[0]!.html).toBe('<h1>Ventas (2)</h1>');
  expect(document.activeElement!.getAttribute('aria-label')).toBe(
    'Es un adorno: no se lee (Diapositiva 2: Imagen)',
  );
  await haz(() => boton(/adorno/).click());
  await haz(() => boton(/adorno/).click());
  expect(
    modelo()
      .slides[1]!.boxes.slice(1)
      .map((b) => b.decorative),
  ).toEqual([true, true]);
  expect(host!.querySelector('[role="status"][tabindex="-1"]')!.textContent).toBe(
    'No se han encontrado problemas de accesibilidad.',
  );
  expect(document.activeElement!.getAttribute('role')).toBe('status');

  // Un paso de deshacer por arreglo; y en solo lectura se ve, pero no se corrige.
  orden('undo');
  expect(modelo().slides[1]!.boxes[2]!.decorative).toBeUndefined();
  pintar(guardado, 2, { soloLectura: true });
  await haz(() => undefined);
  expect(panel().querySelector('[data-arreglo]')).toBeNull();
  expect(boton('Diapositiva 2: Imagen')).toBeDefined();
});

/* ---------- Ecuaciones ---------- */

/** El lienzo con el cuadro de la ecuación puesto donde lo pide `setUi`, como en EditorApp. */
function montarConEcuaciones(m: SlidesModel): HTMLElement {
  const contenido = JSON.stringify(m);
  const ui = { panel: null, ruler: false, zoom: 100, formFill: false, track: false };
  const setUi = (u: { ecuacion?: boolean }): void => {
    if (u.ecuacion !== undefined)
      pintar(contenido, 1, { ui: { ...ui, ecuacion: u.ecuacion }, setUi } as never);
  };
  const el = montar(m, { ui, setUi } as never);
  abrirEcuacion = () => setUi({ ecuacion: true });
  return el;
}
let abrirEcuacion: () => void;
const cuadro = (): HTMLTextAreaElement | null => document.querySelector('form textarea');
const escribeLatex = (latex: string): void => {
  const campo = cuadro()!;
  act(() => {
    campo.value = latex;
    campo.dispatchEvent(new Event('input', { bubbles: true }));
  });
  pulsa(
    [...document.querySelectorAll('button')].find((b) =>
      [t('action.insert'), t('action.save')].includes(b.textContent!.trim()),
    ),
  );
};
const dobleClic = (en: Element | null): void =>
  void act(() => {
    en!.dispatchEvent(new MouseEvent('dblclick', { bubbles: true, cancelable: true }));
  });

test('sin escribir en ninguna caja, la ecuación va en una nueva y se ve en todas partes', () => {
  const el = montarConEcuaciones(base());
  abrirEcuacion();
  escribeLatex('x^2');
  expect(cuadro()).toBeNull();
  expect(modelo().slides[0]!.boxes).toHaveLength(3);
  expect(modelo().slides[0]!.boxes[2]!.html).toBe(
    `<p style="text-align:center">${ecuacionHtml('x^2', true)}</p>`,
  );
  // En el escenario y en la miniatura, con su MathML en la sombra: no entra en lo que se guarda.
  const pintadas = [...el.querySelectorAll<HTMLElement>(ECUACION)];
  expect(pintadas.length).toBeGreaterThan(1);
  for (const p of pintadas) expect(p.shadowRoot!.querySelector('msup')).not.toBeNull();
  orden('undo');
  expect(modelo().slides[0]!.boxes).toHaveLength(2);
});

test('escribiendo en una caja, la ecuación va en el cursor, y con doble clic se cambia', () => {
  const el = montarConEcuaciones(base());
  const caja = (): HTMLElement => el.querySelector<HTMLElement>('[data-slidebox="x"]')!;
  dobleClic(caja());
  const texto = caja().querySelector('p')!.firstChild!;
  act(() => {
    document.getSelection()!.setBaseAndExtent(texto, 2, texto, 2);
    document.dispatchEvent(new Event('selectionchange'));
  });
  abrirEcuacion();
  escribeLatex('y');
  act(() => caja().blur());
  expect(modelo().slides[0]!.boxes).toHaveLength(2);
  expect(modelo().slides[0]!.boxes[0]!.html).toBe(`<p>Ho${ecuacionHtml('y', false)}la</p>`);
  dobleClic(caja().querySelector(ECUACION));
  expect(cuadro()!.value).toBe('y');
  escribeLatex('z^2');
  act(() => caja().blur());
  expect(modelo().slides[0]!.boxes[0]!.html).toBe(`<p>Ho${ecuacionHtml('z^2', false)}la</p>`);
});

test('también dentro de una forma, que solo se escribe mientras se escribe', () => {
  const el = montarConEcuaciones(base());
  dobleClic(el.querySelector('[role="group"][tabindex="0"] [data-boxframe]'));
  const caja = (): HTMLElement | null => el.querySelector<HTMLElement>('[data-slidebox="f"]');
  act(() => {
    caja()!.innerHTML = '<p>Área: </p>';
    const p = caja()!.firstChild!.firstChild!;
    document.getSelection()!.setBaseAndExtent(p, 6, p, 6);
    document.dispatchEvent(new Event('selectionchange'));
  });
  abrirEcuacion();
  escribeLatex('b h');
  act(() => caja()!.blur());
  expect(modelo().slides[0]!.boxes).toHaveLength(2);
  expect(modelo().slides[0]!.boxes[1]!.html).toBe(`<p>Área: ${ecuacionHtml('b h', false)}</p>`);
});

test('ir a la cinta no deja de escribir en una forma; pulsar el fondo, sí', () => {
  const el = montarConEcuaciones(base());
  dobleClic(el.querySelector('[role="group"][tabindex="0"] [data-boxframe]'));
  const caja = (): HTMLElement | null => el.querySelector<HTMLElement>('[data-slidebox="f"]');
  const cinta = document.body.appendChild(document.createElement('div'));
  cinta.dataset['ribbon'] = '';
  const boton = cinta.appendChild(document.createElement('button'));
  act(() => {
    caja()!.innerHTML = '<p>Paso 1</p>';
    caja()!.dispatchEvent(new FocusEvent('focusout', { bubbles: true, relatedTarget: boton }));
  });
  expect(modelo().slides[0]!.boxes[1]!.html).toBe('<p>Paso 1</p>'); // guardado, y se sigue
  expect(caja()).not.toBeNull();
  act(() => {
    el.querySelector('[role="group"][tabindex="0"]')!.dispatchEvent(
      new MouseEvent('mousedown', { bubbles: true, cancelable: true }),
    );
  });
  expect(caja()).toBeNull();
  cinta.remove();
});
