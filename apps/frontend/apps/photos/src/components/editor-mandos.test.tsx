/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los mandos del editor montados de verdad: el marco del recorte, la cortina, el
 * histograma, el ajuste automático y los filtros propios; y que no se pierda una edición al
 * salir. happy-dom no pinta: el lienzo de mentira devuelve los píxeles que diga la prueba.
 */
import { beforeEach, expect, test } from 'bun:test';
import type { JSX } from 'preact';
import { useLayoutEffect, useMemo, useRef, useState } from 'preact/hooks';
import { act } from 'preact/test-utils';
import { ToastProvider } from '@sytue/ui';
import { conGrados, valorDe } from '../editor/ajustes.js';
import type { Receta } from '../editor/receta.js';
import { MAX_FILTROS } from '../lib/personal.js';
import { RUTA } from '../lib/ruta.js';
import { Cortina, MandosDeComparar, useComparacion } from './Comparacion.js';
import { Editor } from './Editor.js';
import {
  arrastrar,
  calma,
  enPantalla,
  foto,
  hayMando,
  lienzoDePrueba,
  mando,
  mesa,
  pantallaDePrueba,
  pulsar,
  responder,
  t,
  tecla,
} from './enPruebas.js';
import { VISORES_DE_ENTRADA } from './Histograma.js';
import { SobreElLienzo, useNivel, useRecorte } from './MarcoDelRecorte.js';
import {
  BotonDeRecorte,
  MandosDeHistorial,
  OpcionesDeRecorte,
  PanelDeAjustes,
  useAtajosDeEdicion,
} from './PanelDeAjustes.js';
import { useHistorial } from './useHistorial.js';
import { useMarco } from './useMarco.js';
import { EditorCifrado } from './VisorCifrado.js';

const { servicio, montar } = pantallaDePrueba();

const lienzo = lienzoDePrueba();
/** La de la bóveda, sin nada dentro. */
const SIN_GALERIA = {
  galeria: null,
  indice: null,
  url: () => undefined,
  pedir: () => undefined,
  subir: () => Promise.reject(new Error('sin galería')),
};
beforeEach(() => {
  cargando = false;
});

let receta: Receta;
let cargando = false;
/** El panel y lo que va sobre el lienzo, con un lienzo de 400 × 200. */
function Banco(): JSX.Element {
  const h = useHistorial();
  const [visores, setVisores] = useState(VISORES_DE_ENTRADA);
  useLayoutEffect(() => {
    receta = h.receta;
  });
  const caja = useRef<HTMLDivElement>(null);
  const giros = h.receta.pasos.filter((p) => p.tipo === 'giro').length;
  const fuente = useMemo(() => {
    const foto = document.createElement('canvas');
    [foto.width, foto.height] = giros % 2 === 0 ? [400, 200] : [200, 400];
    const real = [400, 200] as const;
    return cargando ? null : Object.assign(foto, { origen: real, real });
  }, [giros]);
  const marco = useMarco({ t, h, fuente, alAvisar: () => undefined });
  const recorte = useRecorte(caja, fuente, marco);
  const nivel = useNivel(caja, h.receta, marco.mide, (g) => h.cambiar((r) => conGrados(r, g)));
  useAtajosDeEdicion(h, recorte, { guardar: () => undefined, girar: marco.girar });
  const c = useComparacion(h.receta, recorte.recortando);
  return (
    <>
      <div
        ref={(el) => {
          caja.current = el;
          if (el) el.getBoundingClientRect = () => new DOMRect(0, 0, 400, 200);
        }}
        data-lienzo=""
        {...(nivel.trazando ? nivel.gestos : recorte.gestos)}
      >
        <Cortina t={t} c={c} fuente={fuente} />
        <SobreElLienzo {...{ t, recorte, nivel }} cuadricula={false} />
      </div>
      <MandosDeHistorial t={t} h={h} abierto={false} alAbrir={() => undefined} />
      <MandosDeComparar t={t} c={c} />
      <BotonDeRecorte t={t} recorte={recorte} />
      <OpcionesDeRecorte t={t} locale="es" recorte={recorte} />
      <PanelDeAjustes
        t={t}
        locale="es"
        persona="u1"
        h={h}
        marco={marco}
        nivel={nivel}
        fuente={fuente}
        vista={c.vista(h.receta)}
        visores={{ estado: visores, alCambiar: setVisores, capa: null, cobertura: null }}
        alSeleccionar={() => undefined}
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
  lienzo.grises = Array.from({ length: 200 }, (_, i) => 20 + (i % 70));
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
  lienzo.grises = [100, 100, 100];
  await pulsar(t('editor.auto'));
  expect(receta.pasos).toEqual([]);
  expect(enPantalla()).toContain(t('editor.autoNothing'));
});

test('el histograma dice cuánto se ha quedado sin detalle', async () => {
  lienzo.grises = [0, 0, 128, 255];
  await banco();
  const grafica = () => document.querySelectorAll('svg path[d^="M0 64V"]');
  expect(grafica()).toHaveLength(0);
  await pulsar(t('editor.histogram'));
  await calma(40);
  expect(grafica()).toHaveLength(1);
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
    if (ruta.endsWith('/recipe')) return { recipe: { version: 1, pasos: [] }, fingerprint: 'h' };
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
  lienzo.abre = false;
  await editor();
  const panel = () => document.querySelector('aside')!;
  expect(panel().hasAttribute('inert')).toBe(true);
  await tecla('r');
  expect(enPantalla()).toContain(t('editor.steps', { count: 0 }));
  lienzo.abre = true;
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
  expect(activa()?.textContent).toBe(t('editor.tabLayers'));
  await tecla('ArrowRight', {}, activa()!);
  expect(activa()?.textContent).toBe(t('editor.tabSelection'));
  await tecla('ArrowRight', {}, activa()!);
  expect(activa()?.textContent).toContain(t('editor.tabAi'));
  expect(document.activeElement).toBe(activa());
  expect(document.querySelector('[role="tabpanel"]')?.getAttribute('aria-labelledby')).toBe(
    activa()!.id,
  );
});

/** Lo que se guardaría ahora: los pasos de la receta. */
const guardados = async (): Promise<Receta['pasos']> => {
  await pulsar(t('editor.save'));
  const puesto = servicio.pedidos.findLast((p) => p.metodo === 'PUT')!;
  return (puesto.cuerpo as { recipe: Receta }).recipe.pasos;
};

test('el pincel estrena una capa, el segundo trazo sigue en ella y se deshacen de uno en uno', async () => {
  await editor();
  await pulsar(t('editor.toolBrush'));
  expect(enPantalla()).toContain(t('editor.brushHint'));
  await arrastrar([40, 30], [200, 150], mesa());
  await arrastrar([40, 200], [200, 200], mesa());
  let [capa, ...mas] = await guardados();
  expect(mas).toEqual([]);
  expect(capa!.tipo).toBe('exposicion');
  expect(capa!.mascara!.trazos!.map((x) => x.puntos)).toEqual([
    [0.1, 0.1, 0.5, 0.5],
    [0.1, 0.6667, 0.5, 0.6667],
  ]);
  await tecla('z', { ctrlKey: true });
  [capa, ...mas] = await guardados();
  expect(capa!.mascara!.trazos).toHaveLength(1);
  // «Empezar otra capa»: el trazo siguiente ya no va a la de antes.
  await pulsar(t('editor.brushNew'));
  await arrastrar([40, 200], [200, 200], mesa());
  expect(await guardados()).toHaveLength(2);
});

test('clonar: el primer toque dice de dónde, y el trazo copia de ahí', async () => {
  await editor();
  await pulsar(t('editor.clone'));
  await arrastrar([200, 150], [200, 150], mesa());
  expect(enPantalla()).toContain(t('editor.steps', { count: 0 }));
  await arrastrar([40, 30], [80, 30], mesa());
  const [paso] = await guardados();
  expect(paso).toMatchObject({ tipo: 'clonar', params: { dx: 0.4, dy: 0.4 } });
});

test('una capa se añade, se edita con el teclado, se oculta y se elimina', async () => {
  await editor();
  await tecla('ArrowRight', {}, document.querySelector('[role="tab"]')!);
  await pulsar(t('editor.addLayer'));
  await pulsar(t('editor.curves'));
  const nombre = { name: t('editor.curves') };
  const antes = (await guardados())[0]!.puntos!;
  const punto = document.querySelector<HTMLElement>(
    `[aria-label^="${t('editor.curvePoint', { index: 2 })}"]`,
  )!;
  await tecla('ArrowUp', {}, punto);
  await tecla('ArrowUp', {}, punto);
  let [curva] = await guardados();
  expect(curva!.puntos![3]).toBeCloseTo(antes[3]! + 0.02);
  // Mover un punto es un solo cambio, por muchas flechas que haga falta.
  await pulsar(t('editor.undo'));
  expect((await guardados())[0]!.puntos).toEqual(antes);
  await pulsar(t('editor.layerHide', nombre));
  [curva] = await guardados();
  expect(curva!.oculto).toBe(true);
  await pulsar(t('editor.layerOptions', nombre));
  await pulsar(t('editor.layerDelete'));
  expect(enPantalla()).toContain(t('editor.noLayers'));
});

test('el texto se escribe nada más ponerlo, y sus teclas no son atajos', async () => {
  await editor();
  await tecla('t');
  await arrastrar([200, 60], [200, 60], mesa());
  const campo = document.querySelector<HTMLTextAreaElement>('aside textarea')!;
  expect(document.activeElement).toBe(campo);
  campo.value = 'Cumbre';
  await act(() => void campo.dispatchEvent(new Event('input', { bubbles: true })));
  await tecla('r', {}, campo);
  const [paso, ...mas] = await guardados();
  expect(mas).toEqual([]);
  expect(paso).toMatchObject({ tipo: 'texto', texto: 'Cumbre', params: { x: 0.5, y: 0.2 } });
});

test('Escape suelta la herramienta y no toca la edición', async () => {
  await editor();
  await pulsar(t('editor.redEye'));
  await arrastrar([100, 100], [100, 100], mesa());
  const puesta = () => mando(t('editor.toolMove')).getAttribute('aria-pressed');
  expect(puesta()).toBe('false');
  await tecla('Escape');
  expect(puesta()).toBe('true');
  expect((await guardados()).map((p) => p.tipo)).toEqual(['ojosrojos']);
});

test('la foto cifrada que no se abre lo dice, apaga el panel y se reintenta', async () => {
  lienzo.abre = false;
  let cerrado = 0;
  await montar(
    <ToastProvider>
      <EditorCifrado
        locale="es"
        persona="u1"
        nombre="f1.jpg"
        original={new Blob(['x'])}
        viva={SIN_GALERIA}
        alGuardar={async () => undefined}
        alCancelar={() => cerrado++}
      />
    </ToastProvider>,
  );
  expect(enPantalla()).toContain(t('editor.loadFailed'));
  expect(document.querySelector('[inert]')).not.toBeNull();
  lienzo.abre = true;
  await pulsar('Reintentar');
  expect(enPantalla()).not.toContain(t('editor.loadFailed'));
  // Con un cambio, cerrar pregunta; al decir que sí, cierra.
  await pulsar(t('editor.rotate'));
  await tecla('Escape', {}, mando(t('editor.rotate')));
  expect(cerrado).toBe(0);
  await pulsar(t('editor.leave'));
  expect(cerrado).toBe(1);
});
