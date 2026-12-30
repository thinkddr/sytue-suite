/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Pintar, borrar y rellenar en la mesa, y lo que dejan en la receta. La foto mide 400 × 300, y en la
 * mesa también. Qué capa sale de cada herramienta lo prueba `pintando.test.ts`.
 */
import { expect, test } from 'bun:test';
import { motorDePrueba } from '../editor/motorDePrueba.js';
import { camino } from '../editor/pintura.js';
import type { Paso, Receta, Trazo } from '../editor/receta.js';
import { Editor } from './Editor.js';
import {
  arrastrar,
  calma,
  deslizar,
  elegirEn,
  enPantalla,
  foto,
  lienzoDePrueba,
  mesa,
  pantallaDePrueba,
  pulsar,
  puntero,
  t,
  tecla,
  tocar,
} from './enPruebas.js';
import { valorDeCifra } from './usePintura.js';

const { servicio, montar } = pantallaDePrueba();
lienzoDePrueba();
const motor = motorDePrueba();

const editor = async (pasos: Paso[] = []) => {
  servicio.contesta = (_, ruta) => {
    if (ruta.endsWith('/recipe')) return { recipe: { version: 1, pasos }, fingerprint: 'h' };
    if (ruta.endsWith('/assets/f1')) return foto('f1');
    return {};
  };
  await montar(<Editor locale="es" id="f1" persona="u1" />);
  await calma(30);
};
const pasosGuardados = async (): Promise<Paso[]> => {
  await pulsar(t('editor.save'));
  const puesta = servicio.pedidos.findLast((p) => p.metodo === 'PUT');
  return puesta ? (puesta.cuerpo as { recipe: Receta }).recipe.pasos : [];
};
/** Por dónde pasa un trazo, en píxeles de la mesa. */
const por = (x: Trazo | undefined) =>
  camino(x!).map((v, i) => Math.round(v * (i % 2 === 0 ? 400 : 300)));
const deAjuste: Paso = { tipo: 'exposicion', params: { valor: 0.5, opacidad: 1 } };
const pintura: Paso = {
  tipo: 'pintura',
  trazos: [{ radio: 0.01, dureza: 1, params: { r: 1 }, puntos: [0.1, 0.1] }],
};
const capa = (n: number) =>
  document.querySelectorAll<HTMLElement>('[data-capa] button[aria-pressed]')[n];
const deLaHerramienta = (herramienta: string, rotulo: string) =>
  [
    ...document.querySelectorAll<HTMLElement>(
      `aside [role="group"][aria-label="${herramienta}"] button`,
    ),
  ].find((b) => (b.getAttribute('aria-label') ?? b.textContent) === rotulo);

/** Elige lo que se llama así, en la lista que lo tenga: hay más de un «Modo». */
const elegir = (que: string) => {
  const o = [...document.querySelectorAll('aside option')].find((x) => x.textContent === que);
  const lista = o!.closest('select')!;
  const rotulo = document.querySelector(`label[for="${lista.id}"]`)!.textContent;
  return elegirEn(rotulo, (o as HTMLOptionElement).value, lista.parentElement!);
};

/** De gris, con un cuadro rojo de (10, 10) a (30, 20). */
const conCuadro = () => {
  const [ancho, alto] = [40, 30];
  const pixeles = new Uint8Array(4 * ancho * alto);
  for (let y = 0; y < alto; y += 1) {
    for (let x = 0; x < ancho; x += 1) {
      const dentro = x >= 10 && x < 30 && y >= 10 && y < 20;
      pixeles.set(dentro ? [204, 51, 51, 255] : [100, 100, 100, 255], 4 * (y * ancho + x));
    }
  }
  return { pixeles, ancho, alto };
};

// Cada una, VISTA EN ROJO (2026-12-29) quitando lo que comprueba.

test('se pinta en una capa, a la vez que se mueve, y se sigue en ella', async () => {
  await editor();
  await tecla('b');
  expect(enPantalla()).toContain(t('editor.paintHint'));
  puntero('pointerdown', 40, 30, mesa());
  puntero('pointermove', 80, 30, mesa());
  await calma(50);
  expect(document.querySelector('[data-capa]')?.textContent).toContain(t('editor.paintLayer'));
  const pedida = motor.pedidos.findLast((p) => p.operation === 'photos.pintar')!;
  const vista = JSON.parse(new TextDecoder().decode(pedida.receta as Uint8Array)) as Receta;
  expect(por(vista.pasos[0]!.trazos![0])).toEqual([40, 30, 80, 30]);
  puntero('pointerup', 80, 30, mesa());
  await calma();
  await arrastrar([40, 60], [80, 90], mesa());
  let pasos = await pasosGuardados();
  expect(pasos.map((p) => p.tipo)).toEqual(['pintura']);
  expect(pasos[0]!.trazos!.map(por)).toEqual([
    [40, 30, 80, 30],
    [40, 60, 80, 90],
  ]);
  expect(pasos[0]!.trazos![0]).toMatchObject({
    radio: 0.03,
    dureza: 0.4,
    params: { r: 0.85, g: 0.2, b: 0.2 },
  });
  // Un trazo entero es un solo paso atrás.
  await tecla('z', { ctrlKey: true });
  pasos = await pasosGuardados();
  expect(pasos[0]!.trazos!.map(por)).toEqual([[40, 30, 80, 30]]);
});

test('Escape o un segundo dedo deshacen el trazo que se está dando', async () => {
  await editor([deAjuste]);
  await tecla('b');
  puntero('pointerdown', 40, 30, mesa());
  puntero('pointermove', 80, 30, mesa());
  expect(document.querySelectorAll('[data-capa]')).toHaveLength(2);
  await tecla('Escape');
  puntero('pointermove', 90, 30, mesa());
  puntero('pointerup', 90, 30, mesa());
  await calma();
  expect(document.querySelectorAll('[data-capa]')).toHaveLength(1);
});

test('con Mayús, una recta desde el último trazo, y moviéndose, de lado o de arriba abajo', async () => {
  await editor();
  await tecla('b');
  await arrastrar([40, 30], [80, 30], mesa());
  await arrastrar([200, 150], [200, 150], mesa(), undefined, [
    { shiftKey: true },
    { shiftKey: true },
  ]);
  await arrastrar([100, 200], [180, 210], mesa(), undefined, [{}, { shiftKey: true }]);
  await arrastrar([100, 200], [104, 290], mesa(), undefined, [{}, { shiftKey: true }]);
  const [{ trazos }] = (await pasosGuardados()) as [Paso];
  expect(trazos!.map(por)).toEqual([
    [40, 30, 80, 30],
    [80, 30, 200, 150],
    [100, 200, 180, 200],
    [100, 200, 100, 290],
  ]);
});

test('borrar es de la capa elegida o, sin ninguna, de la foto', async () => {
  await editor([pintura, deAjuste]);
  await pulsar(t('editor.tabLayers'));
  await tecla('e');
  await arrastrar([40, 30], [80, 30], mesa());
  await tecla('v');
  await tecla('Escape');
  // La lista va de arriba abajo: la última es la de más abajo.
  await pulsar(capa(2));
  await tecla('e');
  await arrastrar([40, 60], [80, 60], mesa());
  const pasos = await pasosGuardados();
  expect(pasos.map((p) => [p.tipo, p.mezcla])).toEqual([
    ['pintura', undefined],
    ['exposicion', undefined],
    ['relleno', 'borrar'],
  ]);
  expect(pasos[0]!.trazos!.map((x) => x.borrar ?? false)).toEqual([false, true]);
  expect(pasos[2]!.mascara!.trazos!.map(por)).toEqual([[40, 30, 80, 30]]);
});

test('en una capa bloqueada no se borra, y se dice', async () => {
  await editor([{ ...deAjuste, bloqueo: true }]);
  await pulsar(t('editor.tabLayers'));
  await pulsar(capa(0));
  await tecla('e');
  await arrastrar([40, 30], [80, 30], mesa());
  expect(enPantalla()).toContain(t('editor.layerIsLocked'));
  expect(await pasosGuardados()).toEqual([]);
});

test('el pincel de deshacer vuelve a la original, a la que se abrió o a la guardada', async () => {
  await editor([deAjuste]);
  await tecla('e');
  await elegir(t('editor.eraseUndo'));
  const trazo = (y: number) => arrastrar([40, y], [80, y], mesa());
  await trazo(30);
  await elegirEn(t('editor.undoTo'), '1');
  await trazo(60);
  // Al elegir la guardada sin haber guardado ninguna, es la de ese momento.
  await elegirEn(t('editor.undoTo'), '2');
  await trazo(70);
  await trazo(80);
  let pasos = await pasosGuardados();
  expect(pasos).toHaveLength(4);
  expect(pasos[3]!.edicion).toEqual(pasos.slice(0, 3));
  expect(pasos[3]!.mascara!.trazos).toHaveLength(2);
  // Y guardar es lo que hay ahora.
  for (let i = 0; i < 3; i += 1) await tecla('z', { ctrlKey: true });
  await pulsar(t('editor.undoSaveNow'));
  await trazo(90);
  pasos = await pasosGuardados();
  const deAntes = pasos.filter((p) => p.tipo === 'antes');
  expect(deAntes[0]!.edicion).toBeUndefined();
  expect(deAntes.at(-1)!.edicion!.map((p) => p.tipo)).toEqual(['exposicion', 'antes']);
  // La foto de partida se le lleva al núcleo como una más, y sin pedirla a la galería.
  expect(motor.pedidos.filter((p) => p.operation === 'photos.poner').map((p) => p.foto)).toContain(
    'otra:',
  );
});

test('el bote rellena lo que se parece, y arrastrando coge más', async () => {
  motor.contesta = { 'photos.pintar': conCuadro() };
  await editor([pintura]);
  await tecla('g');
  expect(enPantalla()).toContain(t('editor.bucketHint'));
  expect(document.getElementById('herramienta-radio')).toBeNull();
  await tocar([200, 150], mesa());
  await calma(30);
  let pasos = await pasosGuardados();
  expect(pasos).toHaveLength(2);
  const [zona] = pasos[1]!.trazos!;
  expect(zona).toMatchObject({ radio: 0, params: { r: 0.85, g: 0.2, b: 0.2 } });
  const xs = zona!.puntos!.filter((_, i) => i % 2 === 0);
  expect([Math.min(...xs), Math.max(...xs)].map((v) => Math.round(v * 40))).toEqual([10, 30]);
  // Con todo lo que se puede, la foto entera; y sigue siendo el mismo relleno.
  await arrastrar([200, 150], [399, 150], mesa(), undefined);
  await calma(30);
  pasos = await pasosGuardados();
  expect(pasos[1]!.trazos).toHaveLength(2);
  expect(Math.min(...pasos[1]!.trazos![1]!.puntos!)).toBeLessThan(0.05);
});

test('Alt coge el color que se ve, y la X lo cambia por el de fondo', async () => {
  motor.contesta = { 'photos.pintar': conCuadro() };
  await editor([pintura]);
  await tecla('b');
  await arrastrar([200, 150], [201, 150], mesa(), undefined, [{ altKey: true }, { altKey: true }]);
  await calma(30);
  const colores = () =>
    [...document.querySelectorAll<HTMLInputElement>('aside input[type="color"]')].map(
      (x) => x.value,
    );
  expect(colores()).toEqual(['#cc3333', '#ffffff']);
  await tecla('x');
  expect(colores()).toEqual(['#ffffff', '#cc3333']);
  expect(await pasosGuardados()).toEqual([]);
});

test('pintando píxeles, Alt borra', async () => {
  await editor([pintura]);
  await pulsar(t('editor.tabLayers'));
  await pulsar(capa(0));
  await tecla('b');
  await elegir(t('editor.paintPixels'));
  await arrastrar([40, 30], [80, 30], mesa(), undefined, [{ altKey: true }, { altKey: true }]);
  const [{ trazos, puntas }] = (await pasosGuardados()) as [Paso];
  expect(trazos!.map((x) => x.borrar ?? false)).toEqual([false, true]);
  expect(puntas).toEqual([{ params: { pixel: 1, cuadrada: 1 } }]);
});

test('las cifras son la opacidad y con Mayús el flujo, y las flechas giran la punta', async () => {
  await editor();
  await tecla('b');
  const en = (id: string) => document.getElementById(`herramienta-${id}`) as HTMLInputElement;
  await tecla('4', { code: 'Digit4' });
  expect(Number(en('opacidad').value)).toBeCloseTo(0.4);
  // Con Mayús se escribe otra cosa: cuenta la tecla.
  await tecla('%', { code: 'Digit5', shiftKey: true });
  expect(Number(en('flujo').value)).toBeCloseTo(0.5);
  await tecla('ArrowLeft');
  await tecla('ArrowRight', { shiftKey: true });
  expect(Number(en('giro').value)).toBe(-14);
  // En un deslizador, las flechas son suyas.
  await tecla('ArrowLeft', {}, en('opacidad'));
  expect(Number(en('giro').value)).toBe(-14);

  const antes = { v: 0, cuando: 0, que: '' };
  const van = (...golpes: [string, number, number][]) =>
    golpes.map(([que, c, ahora]) => valorDeCifra(antes, que, c, ahora));
  expect(van(['a', 4, 1000], ['a', 5, 1400], ['a', 7, 1600])).toEqual([0.4, 0.45, 0.7]);
  expect(van(['a', 0, 5000], ['b', 5, 5100], ['b', 0, 9000], ['b', 5, 9100])).toEqual([
    1, 0.5, 1, 0.05,
  ]);
});

test('moviendo, las cifras son la opacidad de la capa elegida', async () => {
  await editor([deAjuste]);
  await pulsar(t('editor.tabLayers'));
  await pulsar(capa(0));
  await tecla('3', { code: 'Digit3' });
  expect((await pasosGuardados())[0]!.params!.opacidad).toBeCloseTo(0.3);
});

test('coger un pincel pone su tamaño, su dureza y lo que lleve, y se guarda con el trazo', async () => {
  await editor();
  await tecla('b');
  await elegirEn(t('editor.brushGroup'), 'basicos');
  await pulsar(t('editor.tipAirbrush'));
  await arrastrar([40, 30], [80, 30], mesa());
  const [{ trazos, puntas }] = (await pasosGuardados()) as [Paso];
  expect(trazos![0]).toMatchObject({ radio: 0.05, dureza: 0, punta: 1 });
  // Un ratón no aprieta: sin canal, que es apretar del todo.
  expect(trazos![0]!.canales).toBeUndefined();
  expect(puntas![0]!.params).toEqual({ flujo: 0.12, separa: 0.06 });
});

test('un lápiz apunta lo que aprieta', async () => {
  await editor();
  await tecla('b');
  await pulsar(t('editor.pressureSize'));
  const lapiz = (pressure: number): PointerEventInit => ({ pointerType: 'pen', pressure });
  await arrastrar([40, 30], [80, 30], mesa(), undefined, [lapiz(0.2), lapiz(1)]);
  const [{ trazos }] = (await pasosGuardados()) as [Paso];
  expect([...atob(trazos![0]!.canales!.presion!)].map((c) => c.charCodeAt(0))).toEqual([51, 255]);
});

test('la simetría se guarda con el trazo, y sus ejes se arrastran si no están fijos', async () => {
  await editor();
  await tecla('b');
  await deslizar('herramienta-simetria', 3);
  const asas = () => [...document.querySelectorAll<HTMLElement>('span.cursor-move')];
  expect(asas()).toHaveLength(2);
  mesa();
  await arrastrar([200, 150], [100, 75], asas()[0]!);
  await arrastrar([100, 135], [160, 75], asas()[1]!);
  await arrastrar([40, 30], [80, 30], mesa());
  const [{ trazos }] = (await pasosGuardados()) as [Paso];
  expect(trazos![0]!.params).toMatchObject({ simetria: 3, sx: 0.25, sy: 0.25, sangulo: -90 });
  await pulsar(t('editor.symmetryLock'));
  expect(asas()).toHaveLength(0);
});

test('con la cuerda, el pincel va detrás de la mano y se ve lo que tira de él', async () => {
  await editor();
  await tecla('b');
  await elegir(t('editor.stabRope'));
  await deslizar('herramienta-cuanto', 1);
  let lineas = 0;
  await arrastrar([40, 30], [140, 30], mesa(), () => {
    lineas = document.querySelectorAll('svg polyline').length;
  });
  expect(lineas).toBe(2);
  expect(document.querySelectorAll('svg polyline')).toHaveLength(0);
  const [{ trazos }] = (await pasosGuardados()) as [Paso];
  expect(por(trazos![0])).toEqual([40, 30, 100, 30]);
});

test('Ctrl y Alt cambian el pincel sin pintar', async () => {
  await editor();
  await tecla('b');
  const teclas = { altKey: true, ctrlKey: true };
  await arrastrar([100, 100], [150, 60], mesa(), undefined, [teclas, teclas]);
  const en = (id: string) =>
    Number((document.getElementById(`herramienta-${id}`) as HTMLInputElement).value);
  expect(en('radio') ** 2).toBeCloseTo(0.03 * Math.exp(1 / 3), 3);
  expect(en('dureza')).toBeCloseTo(0.6);
  expect(await pasosGuardados()).toEqual([]);
});

test('el pincel de ajuste sigue siendo un trazo de los de siempre si no se le toca nada', async () => {
  await editor();
  await tecla('n');
  await arrastrar([40, 30], [80, 30], mesa());
  await tecla('5', { code: 'Digit5' });
  await arrastrar([40, 60], [80, 60], mesa());
  await pulsar(deLaHerramienta(t('editor.toolBrush'), t('editor.erase')));
  await arrastrar([40, 90], [80, 90], mesa());
  const [{ mascara }] = (await pasosGuardados()) as [Paso];
  expect(mascara!.trazos).toEqual([
    { radio: 0.03, dureza: 0.4, puntos: [0.1, 0.1, 0.2, 0.1] },
    { radio: 0.03, dureza: 0.4, params: { opacidad: 0.5 }, linea: expect.any(String) },
    {
      radio: 0.03,
      dureza: 0.4,
      borrar: true,
      params: { opacidad: 0.5 },
      linea: expect.any(String),
    },
  ]);
});

test('en la máscara de una capa bloqueada no se pinta, y se dice', async () => {
  const mascara: Paso['mascara'] = {
    tipo: 'pincel',
    trazos: [{ radio: 0.01, dureza: 1, puntos: [0.1, 0.1] }],
  };
  await editor([{ ...deAjuste, bloqueo: true, mascara }]);
  await pulsar(t('editor.tabLayers'));
  await pulsar(capa(0));
  await tecla('n');
  await arrastrar([40, 30], [80, 30], mesa());
  expect(enPantalla()).toContain(t('editor.layerIsLocked'));
  expect(await pasosGuardados()).toEqual([]);
});

test('lo que no cabe en la receta no se deja, y se dice', async () => {
  // Una a la que se vuelve, dentro de otra, y así hasta donde se puede.
  let dentro: Paso[] = [deAjuste];
  for (let i = 0; i < 3; i += 1) {
    dentro = [{ tipo: 'antes', edicion: dentro, params: { opacidad: 0.5 } }];
  }
  await editor(dentro);
  await tecla('e');
  await elegir(t('editor.eraseUndo'));
  await elegirEn(t('editor.undoTo'), '1');
  await arrastrar([40, 30], [80, 30], mesa());
  expect(enPantalla()).toContain(t('editor.tooManyPoints'));
  expect(await pasosGuardados()).toEqual([]);
});
