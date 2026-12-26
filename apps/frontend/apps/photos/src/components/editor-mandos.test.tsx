/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los mandos del editor montados de verdad: el marco del recorte, la cortina, el
 * histograma, el ajuste automático y los filtros propios; y que no se pierda una edición al
 * salir. happy-dom no pinta: el lienzo de mentira devuelve los píxeles que diga la prueba.
 */
import { afterAll, beforeAll, beforeEach, expect, test } from 'bun:test';
import type { JSX } from 'preact';
import { useLayoutEffect, useMemo, useRef } from 'preact/hooks';
import { act } from 'preact/test-utils';
import { ToastProvider } from '@sytue/ui';
import { valorDe } from '../editor/ajustes.js';
import type { Receta } from '../editor/receta.js';
import { MAX_FILTROS } from '../lib/personal.js';
import { RUTA } from '../lib/ruta.js';
import { Cortina, MandosDeComparar, useComparacion } from './Comparacion.js';
import { Editor } from './Editor.js';
import {
  calma,
  enPantalla,
  foto,
  hayMando,
  mando,
  pantallaDePrueba,
  pulsar,
  responder,
  t,
  tecla,
} from './enPruebas.js';
import { SobreElLienzo, useRecorte } from './MarcoDelRecorte.js';
import {
  MandosDeHistorial,
  PanelDeAjustes,
  useAtajosDeEdicion,
  useHistorial,
} from './PanelDeAjustes.js';
import { EditorCifrado } from './VisorCifrado.js';

const { servicio, montar } = pantallaDePrueba();

/** Los grises que hay en la foto: uno por píxel. */
let grises: number[] = [];
let contexto: unknown;
let mapaDeBits: unknown;
let abre = true;
beforeAll(() => {
  const lienzo = HTMLCanvasElement.prototype as unknown as { getContext: unknown };
  contexto = lienzo.getContext;
  lienzo.getContext = (tipo: string) =>
    tipo === '2d'
      ? new Proxy(
          {},
          {
            get: (_, que) =>
              que === 'getImageData'
                ? () => ({
                    data: Uint8ClampedArray.from(grises.flatMap((g) => [g, g, g, 255])),
                  })
                : () => undefined,
            set: () => true,
          },
        )
      : null;
  const global = globalThis as unknown as { createImageBitmap: unknown };
  mapaDeBits = global.createImageBitmap;
  global.createImageBitmap = () =>
    abre
      ? Promise.resolve({ width: 400, height: 300, close: () => undefined })
      : Promise.reject(new Error('no es una imagen'));
});
afterAll(() => {
  (globalThis as unknown as { createImageBitmap: unknown }).createImageBitmap = mapaDeBits;
  if (typeof HTMLCanvasElement !== 'undefined')
    (HTMLCanvasElement.prototype as unknown as { getContext: unknown }).getContext = contexto;
});
beforeEach(() => {
  grises = [0, 128, 255];
  abre = true;
  cargando = false;
});

let receta: Receta;
let cargando = false;
/** El panel y lo que va sobre el lienzo, con un lienzo de 400 × 200. */
function Banco(): JSX.Element {
  const h = useHistorial();
  useLayoutEffect(() => {
    receta = h.receta;
  });
  const caja = useRef<HTMLDivElement>(null);
  const giros = h.receta.pasos.filter((p) => p.tipo === 'giro').length;
  const fuente = useMemo(() => {
    const foto = document.createElement('canvas');
    [foto.width, foto.height] = giros % 2 === 0 ? [400, 200] : [200, 400];
    return cargando ? null : foto;
  }, [giros]);
  const recorte = useRecorte(caja, fuente, h.cambiar);
  useAtajosDeEdicion(h, recorte, { guardar: () => undefined });
  const c = useComparacion(h.receta, recorte.recortando);
  return (
    <>
      <div
        ref={(el) => {
          caja.current = el;
          if (el) el.getBoundingClientRect = () => new DOMRect(0, 0, 400, 200);
        }}
        data-lienzo=""
        {...recorte.gestos}
      >
        <Cortina t={t} c={c} fuente={fuente} />
        <SobreElLienzo t={t} recorte={recorte} cuadricula={false} />
      </div>
      <MandosDeHistorial t={t} h={h} />
      <MandosDeComparar t={t} c={c} />
      <PanelDeAjustes
        t={t}
        locale="es"
        persona="u1"
        h={h}
        recorte={recorte}
        fuente={fuente}
        vista={c.vista(h.receta)}
        alEnderezar={() => undefined}
      />
    </>
  );
}
const banco = () =>
  montar(
    <ToastProvider>
      <Banco />
    </ToastProvider>,
  );
const marco = () =>
  document.querySelector<HTMLElement>(`[role="group"][aria-label="${t('editor.cropFrame')}"]`);
const caja = () => {
  const s = marco()!.style;
  return [s.left, s.top, s.width, s.height].map((v) => Math.round(Number.parseFloat(v)));
};
const puntero = (tipo: string, x: number, y: number, donde: Element) =>
  act(
    () =>
      void donde.dispatchEvent(
        new PointerEvent(tipo, {
          clientX: x,
          clientY: y,
          pointerId: 1,
          isPrimary: true,
          button: 0,
          bubbles: true,
          cancelable: true,
        }),
      ),
  );
const arrastrar = async (de: [number, number], a: [number, number], donde: Element) => {
  puntero('pointerdown', ...de, donde);
  puntero('pointermove', ...a, donde);
  puntero('pointerup', ...a, donde);
  await calma();
};

test('recortar: entra con el marco entero, que no se puede aplicar, y se dibuja otro', async () => {
  await banco();
  await pulsar(t('editor.crop'));
  expect(caja()).toEqual([0, 0, 100, 100]);
  expect(document.activeElement).toBe(marco());
  expect(mando(t('editor.cropApply')).hasAttribute('disabled')).toBe(true);
  expect(document.querySelectorAll('[data-asa]')).toHaveLength(8);
  await arrastrar([40, 20], [240, 120], marco()!);
  expect(caja()).toEqual([10, 10, 50, 50]);
  // Dentro se mueve; un toque fuera, sin arrastrar, no lo pierde.
  await arrastrar([100, 60], [140, 60], marco()!);
  expect(caja()).toEqual([20, 10, 50, 50]);
  await arrastrar([399, 199], [399, 199], document.querySelector('[data-lienzo]')!);
  expect(caja()).toEqual([20, 10, 50, 50]);
  await arrastrar([280, 60], [320, 60], document.querySelector('[data-asa="e"]')!);
  expect(caja()).toEqual([20, 10, 60, 50]);
});

test('recortar con el teclado: flechas, Mayús con flechas e Intro', async () => {
  await banco();
  await pulsar(t('editor.crop'));
  for (let i = 0; i < 10; i++) await tecla('ArrowLeft', { shiftKey: true }, marco()!);
  expect(caja()).toEqual([0, 0, 90, 100]);
  await tecla('ArrowRight', {}, marco()!);
  expect(caja()).toEqual([1, 0, 90, 100]);
  await tecla('Enter', {}, marco()!);
  expect(marco()).toBeNull();
  expect(receta.pasos.map((p) => p.tipo)).toEqual(['recorte']);
  expect(receta.pasos[0]?.params?.ancho).toBeCloseTo(0.9);
});

test('con proporción solo hay esquinas, y probar varias no encoge el marco', async () => {
  await banco();
  await pulsar(t('editor.crop'));
  await pulsar('1:1');
  expect(document.querySelectorAll('[data-asa]')).toHaveLength(4);
  expect(caja()).toEqual([25, 0, 50, 100]);
  await pulsar('9:16');
  await pulsar('1:1');
  expect(caja()).toEqual([25, 0, 50, 100]);
});

test('girar a medio recortar vuelve a encajar la proporción en la foto girada', async () => {
  await banco();
  await pulsar(t('editor.crop'));
  await pulsar('1:1');
  await pulsar(t('editor.rotate'));
  expect(caja()).toEqual([0, 25, 100, 50]);
});

test('mientras la foto carga no se puede recortar, tampoco con la tecla', async () => {
  cargando = true;
  await banco();
  expect(mando(t('editor.crop')).hasAttribute('disabled')).toBe(true);
  await tecla('c');
  expect(marco()).toBeNull();
});

test('la cortina se mueve con el teclado, apaga la otra comparación y se va al recortar', async () => {
  await banco();
  expect(mando(t('editor.split')).hasAttribute('disabled')).toBe(true);
  await pulsar(t('editor.filter_byn'));
  await pulsar(t('editor.compare'));
  await pulsar(t('editor.split'));
  expect(mando(t('editor.compare')).getAttribute('aria-pressed')).toBe('false');
  const asa = () => mando(t('editor.splitHandle'));
  expect(asa().getAttribute('aria-valuenow')).toBe('50');
  await tecla('ArrowRight', {}, asa());
  expect(asa().getAttribute('aria-valuenow')).toBe('55');
  await tecla('Home', {}, asa());
  await tecla('ArrowLeft', {}, asa());
  expect(asa().getAttribute('aria-valuenow')).toBe('0');
  await pulsar(t('editor.crop'));
  expect(document.querySelector('[role="slider"]')).toBeNull();
});

test('los valores se escriben como en el idioma', async () => {
  await banco();
  const exposicion = document.querySelector<HTMLInputElement>('#ajuste-exposicion')!;
  exposicion.value = '0.4';
  await act(() => void exposicion.dispatchEvent(new Event('input', { bubbles: true })));
  expect(exposicion.getAttribute('aria-valuetext')).toBe('0,40');
  expect(enPantalla()).toContain('+0,40');
});

test('ajuste automático: dos ajustes, un solo «Deshacer», y lo dice si no hay nada', async () => {
  // Una foto oscura: casi todo entre 20 y 90.
  grises = Array.from({ length: 200 }, (_, i) => 20 + (i % 70));
  await banco();
  await pulsar(t('editor.auto'));
  expect(valorDe(receta, 'exposicion')).toBeGreaterThan(0);
  expect(valorDe(receta, 'contraste')).toBeGreaterThan(0);
  await pulsar(t('editor.undo'));
  expect(receta.pasos).toEqual([]);
  await pulsar(t('editor.redo'));
  expect(receta.pasos).toHaveLength(2);

  await pulsar(t('editor.undo'));
  // De un solo tono: no hay nada que estirar.
  grises = [100, 100, 100];
  await pulsar(t('editor.auto'));
  expect(receta.pasos).toEqual([]);
  expect(enPantalla()).toContain(t('editor.autoNothing'));
});

test('el histograma dice cuánto se ha quedado sin detalle', async () => {
  grises = [0, 0, 128, 255];
  await banco();
  expect(document.querySelector('svg rect')).toBeNull();
  await pulsar(t('editor.histogram'));
  await calma(40);
  expect(document.querySelectorAll('svg rect')).toHaveLength(64);
  expect(enPantalla()).toContain(t('editor.histogramClipped', { low: 50, high: 25 }));
});

test('un filtro propio se guarda, se pone, se quita y se deshace', async () => {
  await banco();
  expect(mando(t('editor.saveFilter')).hasAttribute('disabled')).toBe(true);
  await pulsar(t('editor.filter_calido'));
  await pulsar(t('editor.saveFilter'));
  await responder('Verano', 'Guardar');
  // Puesto, porque sus cuatro valores son los de ahora; pulsarlo los quita.
  expect(mando('Verano').getAttribute('aria-pressed')).toBe('true');
  await pulsar('Verano');
  expect(receta.pasos).toEqual([]);
  await pulsar('Verano');
  expect(valorDe(receta, 'temperatura')).toBe(0.5);
  await pulsar(t('editor.removeFilter', { name: 'Verano' }));
  expect(hayMando('Verano')).toBe(false);
  await pulsar(t('gallery.undo'));
  expect(hayMando('Verano')).toBe(true);
});

test('con doce filtros lo dice, y sustituir uno sí deja', async () => {
  const uno = { exposicion: 0.2, contraste: 0, saturacion: 0, temperatura: 0 };
  localStorage.setItem(
    'sytue.fotos.filtros.u1',
    JSON.stringify(Array.from({ length: MAX_FILTROS }, (_, i) => ({ nombre: `F${i}`, ...uno }))),
  );
  await banco();
  await pulsar(t('editor.filter_byn'));
  await pulsar(t('editor.saveFilter'));
  await responder('Otro', 'Guardar');
  expect(enPantalla()).toContain(t('editor.filterLimit', { count: MAX_FILTROS }));
  await responder('F3', 'Guardar');
  expect(mando('F3').getAttribute('aria-pressed')).toBe('true');
});

const editor = async (mas: { album?: string; volverA?: string } = {}) => {
  servicio.contesta = (_, ruta) => {
    if (ruta.endsWith('/recipe')) return { recipe: { v: 1, pasos: [] }, fingerprint: 'h' };
    if (ruta.endsWith('/assets/f1')) return foto('f1');
    return {};
  };
  await montar(<Editor locale="es" id="f1" persona="u1" {...mas} />);
  await calma(30);
};

test('el editor vuelve al álbum del que se vino, con la foto que se editaba', async () => {
  await editor({ album: 'al-1' });
  expect(mando(t('editor.backToAlbum')).getAttribute('href')).toBe(`${RUTA}album?id=al-1&foto=f1`);
});

test('si se vino de Drive, la vuelta es a Drive aunque haya álbum', async () => {
  await editor({ album: 'al-1', volverA: '/carpeta' });
  expect(hayMando(t('editor.backToDrive'))).toBe(true);
  expect(hayMando(t('editor.backToAlbum'))).toBe(false);
});

test('sin la foto el panel está apagado y la R no gira; al reintentar, vuelve', async () => {
  abre = false;
  await editor();
  const panel = () => document.querySelector('aside')!;
  expect(panel().hasAttribute('inert')).toBe(true);
  await tecla('r');
  expect(enPantalla()).toContain(t('editor.steps', { count: 0 }));
  abre = true;
  await pulsar('Reintentar');
  await calma(30);
  expect(panel().hasAttribute('inert')).toBe(false);
  await tecla('r');
  expect(enPantalla()).toContain(t('editor.steps', { count: 1 }));
});

test('con cambios sin guardar pregunta antes de salir; sin ellos, no', async () => {
  await editor();
  const salir = () => {
    const e = new MouseEvent('click', { bubbles: true, cancelable: true });
    const enlace = mando(t('editor.back'));
    // Sin cambios el enlace navega: aquí solo interesa si alguien lo para.
    enlace.parentElement!.addEventListener('click', (x) => x.preventDefault(), { once: true });
    let parado = false;
    enlace.addEventListener('click', (x) => (parado = x.defaultPrevented), { once: true });
    act(() => void enlace.dispatchEvent(e));
    return parado;
  };
  expect(salir()).toBe(false);
  await pulsar(t('editor.rotate'));
  expect(salir()).toBe(true);
  await calma();
  expect(enPantalla()).toContain(t('editor.leaveConfirm'));
  const cierre = new Event('beforeunload', { cancelable: true });
  window.dispatchEvent(cierre);
  expect(cierre.defaultPrevented).toBe(true);
  // Con la pregunta abierta las teclas del editor no hacen nada por debajo.
  const pasos = () => enPantalla().includes(t('editor.steps', { count: 1 }));
  await tecla('r', {}, mando(t('editor.leave')));
  expect(pasos()).toBe(true);
});

test('las pestañas del editor lo son: rol, flechas y panel', async () => {
  await editor();
  const activa = () => document.querySelector('[role="tab"][aria-selected="true"]');
  expect(activa()?.textContent).toBe(t('editor.tabAdjustments'));
  await tecla('ArrowRight', {}, activa()!);
  expect(activa()?.textContent).toContain(t('editor.tabAi'));
  expect(document.activeElement).toBe(activa());
  expect(document.querySelector('[role="tabpanel"]')?.getAttribute('aria-labelledby')).toBe(
    activa()!.id,
  );
});

test('la foto cifrada que no se abre lo dice, apaga el panel y se reintenta', async () => {
  abre = false;
  let cerrado = 0;
  await montar(
    <ToastProvider>
      <EditorCifrado
        locale="es"
        persona="u1"
        nombre="f1.jpg"
        original={new Blob(['x'])}
        alGuardar={async () => undefined}
        alCancelar={() => cerrado++}
      />
    </ToastProvider>,
  );
  expect(enPantalla()).toContain(t('editor.loadFailed'));
  expect(document.querySelector('[inert]')).not.toBeNull();
  abre = true;
  await pulsar('Reintentar');
  expect(enPantalla()).not.toContain(t('editor.loadFailed'));
  // Con un cambio, cerrar pregunta; al decir que sí, cierra.
  await pulsar(t('editor.rotate'));
  await tecla('Escape', {}, mando(t('editor.rotate')));
  expect(cerrado).toBe(0);
  await pulsar(t('editor.leave'));
  expect(cerrado).toBe(1);
});
