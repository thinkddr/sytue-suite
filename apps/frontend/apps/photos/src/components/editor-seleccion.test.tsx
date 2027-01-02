/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Seleccionar en la mesa: las herramientas, lo que se hace con lo seleccionado y lo que se
 * guarda. La foto mide 400 × 300, y en la mesa también.
 */
import { expect, spyOn, test } from 'bun:test';
import { act } from 'preact/test-utils';
import { validaReceta, type Mascara, type Paso, type Receta } from '../editor/receta.js';
import { motorDePrueba } from '../editor/motorDePrueba.js';
import { Editor } from './Editor.js';
import {
  arrastrar,
  calma,
  deslizar,
  elegirEn,
  enPantalla,
  foto,
  hayMando,
  lienzoDePrueba,
  mando,
  mesa,
  pantallaDePrueba,
  pulsar,
  puntero,
  responder,
  t,
  tecla,
  tocar,
} from './enPruebas.js';
import * as descarga from '../lib/descargar.js';
import { bordeDe } from './SeleccionALaVista.js';

const { servicio, montar } = pantallaDePrueba();
lienzoDePrueba();
const motor = motorDePrueba();

const editor = async (receta: Partial<Receta> = {}) => {
  servicio.contesta = (_, ruta) => {
    if (ruta.endsWith('/recipe')) {
      return { recipe: { version: 1, pasos: [], ...receta }, fingerprint: 'h' };
    }
    if (ruta.endsWith('/assets/f1')) return foto('f1');
    return {};
  };
  await montar(<Editor locale="es" id="f1" persona="u1" />);
  await calma(30);
};
const guardada = async (): Promise<Receta> => {
  await pulsar(t('editor.save'));
  return (servicio.pedidos.findLast((p) => p.metodo === 'PUT')!.cuerpo as { recipe: Receta })
    .recipe;
};
/** La máscara con la que sale una capa nueva, que es lo que hay seleccionado. */
const seleccionada = async (): Promise<Mascara | undefined> => {
  await pulsar(t('editor.tabSelection'));
  await pulsar(t('editor.addLayer'));
  await pulsar(t('editor.exposure'));
  const { pasos } = await guardada();
  await tecla('z', { ctrlKey: true });
  await pulsar(t('editor.tabSelection'));
  return pasos.at(-1)!.mascara;
};
const zona = (...puntos: number[]): Paso['mascara'] => ({
  tipo: 'pincel',
  trazos: [{ radio: 0, dureza: 0, puntos }],
});
const CUADRO = [0.1, 0.1, 0.5, 0.1, 0.5, 0.5, 0.1, 0.5];
const marcar = () => arrastrar([40, 30], [200, 150], mesa());

// Cada una, VISTA EN ROJO (2026-12-28) quitando lo que comprueba.

test('un marco selecciona, y un ajuste nuevo se queda dentro', async () => {
  await editor();
  await tecla('m');
  expect(enPantalla()).toContain(t('editor.marqueeHint'));
  await marcar();
  expect(await seleccionada()).toEqual(zona(...CUADRO)!);
  // Lo seleccionado es del editor: con la foto no se guarda.
  expect((await guardada()).selecciones).toBeUndefined();
  // Un toque sin arrastrar la suelta.
  await tecla('m');
  await tocar([380, 280], mesa());
  expect(enPantalla()).toContain(t('editor.selEmpty'));
});

test('Mayús suma, Alt resta, y ya arrastrando son la forma', async () => {
  await editor();
  await tecla('m');
  await marcar();
  await arrastrar([240, 30], [280, 60], mesa(), undefined, [
    { shiftKey: true },
    { shiftKey: true },
  ]);
  await arrastrar([240, 30], [280, 60], mesa(), undefined, [{ altKey: true }, { altKey: true }]);
  const otra = [0.6, 0.1, 0.7, 0.1, 0.7, 0.2, 0.6, 0.2];
  expect((await seleccionada())!.trazos).toEqual([
    { radio: 0, dureza: 0, puntos: CUADRO },
    { radio: 0, dureza: 0, puntos: otra },
    { radio: 0, dureza: 0, puntos: otra, borrar: true },
  ]);
  await tecla('d', { ctrlKey: true });
  await tecla('m');
  // Cuadrado y desde el centro: el lado largo manda.
  await arrastrar([200, 150], [240, 160], mesa(), undefined, [
    {},
    { shiftKey: true, altKey: true },
  ]);
  expect((await seleccionada())!.trazos![0]!.puntos).toEqual([
    0.4, 0.3667, 0.6, 0.3667, 0.6, 0.6333, 0.4, 0.6333,
  ]);
});

test('una fila va de lado a lado', async () => {
  await editor();
  await tecla('m');
  await elegirEn(t('editor.shape'), 'fila');
  await arrastrar([200, 150], [210, 150], mesa());
  expect((await seleccionada())!.trazos![0]!.puntos).toEqual([
    0, 0.5, 1, 0.5, 1, 0.5033, 0, 0.5033,
  ]);
});

test('arrastrar dentro de lo seleccionado lo mueve, y se deshace de una vez', async () => {
  await editor();
  await tecla('m');
  await arrastrar([0, 0], [200, 300], mesa());
  await calma(40);
  await arrastrar([50, 100], [70, 110], mesa(), () => puntero('pointermove', 90, 130, mesa()));
  expect((await seleccionada())!.trazos![0]!.puntos).toEqual([
    0.1, 0.1, 0.6, 0.1, 0.6, 1.1, 0.1, 1.1,
  ]);
  await tecla('z', { ctrlKey: true });
  expect((await seleccionada())!.trazos![0]!.puntos).toEqual([0, 0, 0.5, 0, 0.5, 1, 0, 1]);
});

test('el lazo a golpes: Retroceso quita el último, Intro cierra y Escape lo deja', async () => {
  await editor();
  await tecla('l');
  await elegirEn(t('editor.mode'), 'poligonal');
  for (const p of [
    [40, 30],
    [200, 30],
    [300, 200],
    [200, 150],
  ] as const)
    await tocar(p, mesa());
  await tecla('Backspace');
  const intro = await tecla('Enter');
  // Si no, el mismo Intro pulsaría el botón de la herramienta, que tiene el foco.
  expect(intro.defaultPrevented).toBe(true);
  expect((await seleccionada())!.trazos![0]!.puntos).toEqual([0.1, 0.1, 0.5, 0.1, 0.75, 0.6667]);
  await tecla('d', { ctrlKey: true });
  await tecla('l');
  await tocar([40, 30], mesa());
  await tecla('Escape');
  await tecla('Enter');
  expect(enPantalla()).toContain(t('editor.lasso'));
  expect(enPantalla()).toContain(t('editor.selEmpty'));
  // El último, sobre el primero, también lo cierra.
  for (const p of [
    [40, 30],
    [200, 30],
    [200, 150],
    [42, 31],
  ] as const)
    await tocar(p, mesa());
  expect((await seleccionada())!.trazos![0]!.puntos).toEqual([0.1, 0.1, 0.5, 0.1, 0.5, 0.5]);
});

test('el lazo magnético va por donde le dice el núcleo', async () => {
  motor.contesta = { 'photos.iman': [0.3, 0.05, 0.5, 0.1] };
  await editor();
  await tecla('l');
  await elegirEn(t('editor.mode'), 'magnetico');
  await tocar([40, 30], mesa());
  await tocar([200, 30], mesa());
  expect(motor.pedidos.find((p) => p.operation === 'photos.iman')!.camino).toEqual([
    0.1, 0.1, 0.5, 0.1,
  ]);
  motor.contesta = { 'photos.iman': [0.5, 0.5] };
  await tocar([200, 150], mesa());
  await tecla('Enter');
  expect((await seleccionada())!.trazos![0]!.puntos).toEqual([
    0.1, 0.1, 0.3, 0.05, 0.5, 0.1, 0.5, 0.5,
  ]);
});

test('la varita sin «junto» coge un color, que se mira en la foto sin capas', async () => {
  await editor();
  await tecla('w');
  await pulsar(t('editor.contiguous'));
  await elegirEn(t('editor.colorModel'), '2');
  await tocar([200, 150], mesa());
  expect(await seleccionada()).toMatchObject({
    tipo: 'muestra',
    params: { modelo: 2, tolerancia: 0.12, suavidad: 0, original: 1 },
  });
});

test('el pincel suma lo que rodea el núcleo, y afinar no hace nada sin selección', async () => {
  motor.contesta = { 'photos.pasada': [0.1, 0.1, 0.4, 0.1, 0.4, 0.4] };
  await editor();
  await tecla('a');
  await arrastrar([40, 30], [100, 60], mesa());
  await calma(30);
  expect(motor.pedidos.find((p) => p.operation === 'photos.pasada')).toMatchObject({
    camino: [0.1, 0.1, 0.25, 0.2],
    radio: 0.03,
  });
  await pulsar(t('editor.snapEdges'));
  await arrastrar([200, 150], [240, 150], mesa());
  expect((await seleccionada())!.trazos!.map((x) => x.radio)).toEqual([0, 0.03]);
  await tecla('a');
  await elegirEn(t('editor.mode'), 'afinar');
  await arrastrar([40, 30], [100, 60], mesa());
  const afinada = (await seleccionada())!;
  expect(afinada.partes!.map((x) => x.op)).toEqual([undefined, 'afinar']);
  expect(afinada.params).toEqual({ original: 1 });
  await tecla('d', { ctrlKey: true });
  await tecla('a');
  await arrastrar([40, 30], [100, 60], mesa());
  expect(enPantalla()).toContain(t('editor.selEmpty'));
});

test('un objeto se pide con su caja, y si no hay nada se dice', async () => {
  motor.contesta = { 'photos.objeto': [] };
  await editor();
  await tecla('k');
  await arrastrar([200, 150], [40, 30], mesa());
  await calma(30);
  expect(motor.pedidos.find((p) => p.operation === 'photos.objeto')!.camino).toEqual([
    0.5, 0.5, 0.1, 0.1,
  ]);
  expect(enPantalla()).toContain(t('editor.wandNothing'));
  motor.contesta = { 'photos.sujeto': [0, 0, 1, 0, 1, 1] };
  await pulsar(t('editor.selSubject'));
  await calma(30);
  expect((await seleccionada())!.trazos![0]!.puntos).toEqual([0, 0, 1, 0, 1, 1]);
  motor.falla = 'photos.sujeto';
  await pulsar(t('editor.select'));
  await pulsar(t('editor.selSubject'));
  await calma(30);
  expect(enPantalla()).toContain(t('editor.selFailed'));
});

test('pintar con algo seleccionado no se sale, y con otra selección empieza otra capa', async () => {
  await editor();
  await tecla('m');
  await marcar();
  await tecla('n');
  await arrastrar([50, 40], [100, 60], mesa());
  await arrastrar([50, 80], [100, 90], mesa());
  let { pasos } = await guardada();
  expect(pasos).toHaveLength(1);
  const [pintado, corte] = pasos[0]!.mascara!.partes!;
  expect(pintado!.trazos).toHaveLength(2);
  expect(corte).toEqual({ ...zona(...CUADRO)!, op: 'cortar' });
  await tecla('d', { ctrlKey: true });
  await arrastrar([300, 200], [340, 220], mesa());
  ({ pasos } = await guardada());
  expect(pasos).toHaveLength(2);
  expect(pasos[1]!.mascara!.tipo).toBe('pincel');
});

test('retocarla no la pierde: los mandos y los modos', async () => {
  await editor();
  await tecla('m');
  await marcar();
  await deslizar('seleccion-crecer', 0.1);
  await deslizar('seleccion-crecer', 0.2);
  expect((await seleccionada())!.params).toEqual({ crecer: 0.2 });
  await tecla('z', { ctrlKey: true });
  expect((await seleccionada())!.params).toBeUndefined();
  await tecla('i', { ctrlKey: true, shiftKey: true });
  expect((await seleccionada())!.invertida).toBe(true);
  await tecla('a', { ctrlKey: true });
  expect(await seleccionada()).toBeUndefined();
  await tecla('d', { ctrlKey: true });
  await tecla('d', { ctrlKey: true, shiftKey: true });
  expect(enPantalla()).not.toContain(t('editor.selEmpty'));
});

test('a la máscara de la capa elegida, en su lugar o junto con la que tenga', async () => {
  const lineal: Mascara = { tipo: 'lineal', params: { x0: 0, y0: 0, x1: 1, y1: 1 } };
  await editor({
    pasos: [{ tipo: 'exposicion', params: { valor: 1, opacidad: 1 }, mascara: lineal }],
  });
  await pulsar(t('editor.tabLayers'));
  await pulsar(document.querySelector<HTMLElement>('[data-capa] button[aria-pressed]'));
  await tecla('m');
  await marcar();
  await pulsar(t('editor.selToMask'));
  await pulsar(t('editor.blendSubtract'));
  expect((await guardada()).pasos[0]!.mascara).toEqual({
    tipo: 'compuesta',
    partes: [lineal, { ...zona(...CUADRO)!, op: 'restar' }],
  });
  await pulsar(t('editor.selToMask'));
  await pulsar(t('editor.selNew'));
  expect((await guardada()).pasos[0]!.mascara).toEqual(zona(...CUADRO)!);
});

test('corregir tapa lo seleccionado', async () => {
  await editor();
  await tecla('m');
  await marcar();
  await pulsar(t('editor.heal'));
  // El de la barra lleva el mismo nombre: el del panel es el último.
  const { pasos } = await guardada();
  expect(pasos.map((p) => p.tipo)).toEqual(['corregir']);
  expect(pasos[0]!.mascara).toEqual(zona(...CUADRO)!);

  // Al revés ya no es una línea: se rodea por su contorno.
  await tecla('z', { ctrlKey: true });
  await tecla('i', { ctrlKey: true, shiftKey: true });
  await pulsar(t('editor.tabSelection'));
  motor.contesta = { 'photos.contorno': [0, 0, 1, 0, 1, 0.1] };
  await pulsar(t('editor.heal'));
  await calma(30);
  expect((await guardada()).pasos[0]!.mascara).toEqual(zona(0, 0, 1, 0, 1, 0.1)!);
});

// VISTO EN ROJO (2026-12-30): sin decir la luz, que hace falta aunque sea cero, no valía de máscara.
test('la forma de una capa se selecciona, y vale de máscara de otra', async () => {
  const forma = { tipo: 'relleno', params: { opacidad: 1, r: 1, g: 0, b: 0 } } satisfies Paso;
  await editor({ pasos: [forma, { ...forma, params: { ...forma.params, r: 0 } }] });
  const elegirCapa = (i: number) =>
    pulsar(document.querySelectorAll<HTMLElement>('[data-capa] button[aria-pressed]')[i]);
  await pulsar(t('editor.tabLayers'));
  await elegirCapa(0);
  for (const cual of ['editor.selLayerShape', 'editor.selLayerLight'] as const) {
    await pulsar(t('editor.tabSelection'));
    await pulsar(t('editor.select'));
    await pulsar(t(cual));
    await pulsar(t('editor.selToMask'));
    await pulsar(t('editor.selNew'));
    const receta = await guardada();
    expect(receta.pasos[1]!.mascara?.tipo).toBe('silueta');
    expect(validaReceta(receta)).toBeNull();
  }
});

test('se guardan con su nombre, se cambian y se cargan', async () => {
  await editor();
  await tecla('m');
  await marcar();
  await pulsar(t('editor.selSave'));
  await responder('  Cielo ', t('editor.save'));
  expect((await guardada()).selecciones).toEqual([{ nombre: 'Cielo', mascara: zona(...CUADRO)! }]);
  await tecla('d', { ctrlKey: true });
  await pulsar(t('editor.selLoad', { name: 'Cielo' }));
  expect(await seleccionada()).toEqual(zona(...CUADRO)!);
  await pulsar(t('editor.selMore', { name: 'Cielo' }));
  await pulsar(t('editor.selDelete'));
  expect(hayMando(t('editor.selLoad', { name: 'Cielo' }))).toBe(false);
  expect((await guardada()).selecciones).toBeUndefined();
});

test('una guardada cambia de nombre, sale en un fichero y vuelve de él', async () => {
  const CIELO = { nombre: 'Cielo', mascara: zona(...CUADRO)! };
  await editor({ selecciones: [CIELO] });
  await pulsar(t('editor.tabSelection'));
  await pulsar(t('editor.selMore', { name: 'Cielo' }));
  await pulsar(t('editor.layerRename'));
  await responder('Nubes', t('editor.save'));
  expect((await guardada()).selecciones).toEqual([{ ...CIELO, nombre: 'Nubes' }]);

  const bajar = spyOn(descarga, 'descargarBlob').mockImplementation(() => {});
  await pulsar(t('editor.selMore', { name: 'Nubes' }));
  await pulsar(t('editor.selExport'));
  const [blob, nombre] = bajar.mock.calls[0]!;
  bajar.mockRestore();
  expect(nombre).toBe('Nubes.json');

  const abrir = async (contenido: string) => {
    const campo = document.querySelector<HTMLInputElement>('input[type="file"][accept=".json"]')!;
    Object.defineProperty(campo, 'files', {
      configurable: true,
      value: [new File([contenido], 'x.json')],
    });
    void act(() => void campo.dispatchEvent(new Event('change', { bubbles: true })));
    await calma(30);
  };
  await abrir('{"version":1,"pasos":[]}');
  expect(enPantalla()).toContain(t('editor.selBad'));
  await abrir(await blob.text());
  expect(enPantalla()).not.toContain(t('editor.selBad'));
  expect(await seleccionada()).toEqual(CIELO.mascara);
});

test('con asas, la de girar va hacia dentro si fuera no cabe', async () => {
  await editor();
  await tecla('m');
  await marcar();
  await pulsar(t('editor.selMove'));
  await pulsar(t('editor.selHandles'));
  const girar = () => document.querySelector<HTMLElement>('span[style*="rotate"]')!.style.transform;
  expect(girar()).toBe('rotate(0deg) translateY(28px) rotate(0deg)');
  await deslizar('seleccion-sitio-ancho', 0.5);
  expect(girar()).toBe('rotate(0deg) translateY(-28px) rotate(0deg)');
});

test('la capa en un solo canal, y siempre en alguno', async () => {
  await editor({ pasos: [{ tipo: 'exposicion', params: { valor: 1, opacidad: 1 } }] });
  await pulsar(t('editor.tabLayers'));
  await pulsar(document.querySelector<HTMLElement>('[data-capa] button[aria-pressed]'));
  const en = (que: 'red' | 'green' | 'blue') =>
    [...document.querySelectorAll<HTMLElement>('[aria-labelledby="capa-canales"] button')].find(
      (x) => x.textContent === t(`editor.${que}`),
    );
  await pulsar(en('red'));
  await pulsar(en('green'));
  await pulsar(en('blue'));
  expect((await guardada()).pasos[0]!.params!.canales).toBe(4);
  await pulsar(en('red'));
  await pulsar(en('green'));
  expect((await guardada()).pasos[0]!.params!.canales).toBeUndefined();
  expect(mando(t('editor.save'))).toBeDefined();
});

test('las rayas van por el borde, y miden lo mismo hacia donde vaya', () => {
  const [w, h] = [6, 5];
  const alfa = new Uint8Array(4 * w * h);
  for (let y = 1; y < 4; y += 1) for (let x = 1; x < 5; x += 1) alfa[4 * (y * w + x) + 3] = 255;
  const { donde, pasos } = bordeDe(alfa, w, h);
  // Los diez del marco de 4 × 3, sin los dos de dentro y uno detrás de otro.
  expect(donde).toEqual([7, 8, 9, 10, 16, 22, 21, 20, 19, 13]);
  expect(pasos).toEqual([0, 1, 2, 3, 4, 5, 6, 7, 8, 9]);
});
