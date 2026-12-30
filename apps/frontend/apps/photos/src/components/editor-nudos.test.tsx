/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La pluma, los nudos y las operaciones entre formas: lo que cada gesto le pide al núcleo y lo que queda en la
 * receta con lo que contesta. Las cuentas son suyas, y se prueban allí: el de aquí hace lo justo.
 * VISTO EN ROJO (2026-12-30), cada una quitando lo que comprueba.
 */
import { expect, test } from 'bun:test';
import { act } from 'preact/test-utils';
import type { Junta, OrdenDeNudos } from '../editor/nucleo.js';
import { nudoDe, vistaDe, type Vista } from '../editor/nudos.js';
import { motorDePrueba } from '../editor/motorDePrueba.js';
import type { Punto } from '../editor/pincelada.js';
import { validaReceta, type Paso, type Receta } from '../editor/receta.js';
import { formaNueva } from '../editor/trazando.js';
import { Editor } from './Editor.js';
import {
  arrastrar,
  calma,
  enPantalla,
  foto,
  lienzoDePrueba,
  mando,
  mesa,
  pantallaDePrueba,
  pulsar,
  puntero,
  t,
  tecla,
  tocar,
  elegirEn,
} from './enPruebas.js';

const { servicio, montar } = pantallaDePrueba();
lienzoDePrueba();
const motor = motorDePrueba();

/** Sin las diezmilésimas de pasar por partes de la foto. */
const leido = <T,>(bytes: unknown): T =>
  JSON.parse(new TextDecoder().decode(bytes as Uint8Array)) as T;
const redondeada = <T,>(x: T): T =>
  JSON.parse(
    JSON.stringify(x, (_, v: unknown) =>
      typeof v === 'number' ? Math.round(v * 1000) / 1000 || 0 : v,
    ),
  ) as T;

/** Una capa con esos nudos, en píxeles de la foto de 400 × 300: siete números cada uno. */
const curva = (nudos: readonly number[], cerrada = false, params = {}): Paso => {
  const cada = Array.from({ length: nudos.length / 7 }, (_, i) => nudos.slice(i * 7, i * 7 + 7));
  const [xs, ys] = [1, 2].map((k) => cada.map((n) => n[k]!)) as [number[], number[]];
  const [x, y] = [Math.min(...xs), Math.min(...ys)];
  const [w, h] = [Math.max(1, Math.max(...xs) - x), Math.max(1, Math.max(...ys) - y)];
  return {
    tipo: 'trazado',
    params: {
      opacidad: 1,
      lineatinta: 1,
      grosor: 0.01,
      ...params,
      x: (x + w / 2) / 400,
      y: (y + h / 2) / 300,
      ancho: w / 400,
      estirar: h / w,
    },
    curvas: [
      {
        ...(cerrada ? { cerrada } : {}),
        nudos: cada.flatMap(([c, nx, ny, ax, ay, dx, dy]) => [
          c!,
          (nx! - x) / w,
          (ny! - y) / h,
          ax! / w,
          ay! / h,
          dx! / w,
          dy! / h,
        ]),
      },
    ],
  };
};
const pico = (x: number, y: number) => [0, x, y, 0, 0, 0, 0];
const enPicos = (cerrada: boolean, ...p: Punto[]) =>
  curva(
    p.flatMap(([x, y]) => pico(x, y)),
    cerrada,
  );
/** Los nudos de la primera capa, en píxeles de la foto. */
const nudosDe = (v: Vista) =>
  v.flatMap((c) =>
    c.nudos.flatMap((n) => [
      n.clase,
      ...n.p,
      n.antes[0] - n.p[0],
      n.antes[1] - n.p[1],
      n.despues[0] - n.p[0],
      n.despues[1] - n.p[1],
    ]),
  );
const redondos = (p: Paso | undefined) =>
  vistaDe(p ? [p] : [], [400, 300]).flatMap((c) =>
    c.nudos.map((n) => n.p.map((x) => Math.round(x)).join()),
  );

/** Lo justo: pone, lleva y quita nudos, sin pegarlos a nada. */
function nucleo() {
  const ordenes: OrdenDeNudos[] = [];
  const juntas: (Junta & { formas: Paso[] })[] = [];
  const responde = (pide: Record<string, unknown>) => {
    const pasos = leido<Receta>(pide.receta).pasos;
    const o = leido<OrdenDeNudos>(pide.orden);
    ordenes.push(redondeada(o));
    const { cuales = [], nudo = 0 } = o;
    const v = vistaDe(pasos, [400, 300]);
    const nudos = nudosDe(v);
    const con = (nuevos: number[], elegidos: number[], cerrada = v[0]?.cerrada) => ({
      pasos: [
        nuevos.length < 14 ? { tipo: '' } : curva(nuevos, cerrada, pasos[0]!.params),
        ...pasos.slice(1),
      ],
      cuales: elegidos,
      guias: [],
    });
    if (o.que === 'pegar') return { pasos: [], cuales: [], guias: [], en: o.en };
    if (o.que === 'otra') return con([...o.curva!.nudos], [1]);
    if (o.que === 'seguir') {
      const { en = [0, 0], va = [0, 0], llega = [-va[0], -va[1]] } = o;
      const suyo = [o.clase ?? 0, ...en, ...llega, ...va];
      const cierra = o.cose && Math.hypot(en[0] - nudos[1]!, en[1] - nudos[2]!) <= o.cose;
      if (cierra) return con(nudos, [0], true);
      return nudo === 0 && nudos.length > 7
        ? con([...suyo, ...nudos], [0])
        : con([...nudos, ...suyo], [nudos.length / 7]);
    }
    if (o.que === 'mover') {
      const [dx, dy] = o.va!;
      const suma = (x: number, i: number) =>
        cuales.includes(Math.floor(i / 7)) ? x + (i % 7 === 1 ? dx : i % 7 === 2 ? dy : 0) : x;
      return con(nudos.map(suma), [...cuales]);
    }
    if (o.que === 'quitar') {
      return con(
        nudos.filter((_, i) => !cuales.includes(Math.floor(i / 7))),
        [],
      );
    }
    return { pasos, cuales, guias: [] };
  };
  motor.contesta['photos.figura'] = '{"camino":"M0 0L1 1","asas":[]}';
  motor.contesta['photos.nudos'] = (p: Record<string, unknown>) => JSON.stringify(responde(p));
  motor.contesta['photos.juntar'] = (p: Record<string, unknown>) => {
    const formas = leido<Receta>(p.receta).pasos;
    juntas.push({ ...leido<Junta>(p.orden), formas });
    return JSON.stringify([formas[0]]);
  };
  return { ordenes, juntas, ultima: () => ordenes.at(-1)! };
}

const editor = async (herramienta: 'editor.pen' | 'editor.nodes', ...pasos: Paso[]) => {
  const n = nucleo();
  servicio.contesta = (_, ruta) => {
    if (ruta.endsWith('/recipe')) return { recipe: { version: 1, pasos }, fingerprint: 'h' };
    if (ruta.endsWith('/assets/f1')) return foto('f1');
    return {};
  };
  await montar(<Editor locale="es" id="f1" persona="u1" />);
  await calma(30);
  await pulsar(t(herramienta));
  if (pasos.length > 0) await elegirCapa(0);
  return { m: mesa(), ...n };
};
const deCapa = (i: number) =>
  document.querySelectorAll<HTMLElement>('[data-capa] button[aria-pressed]')[i];
/** La i-ésima, de arriba abajo. */
const elegirCapa = (i: number) => pulsar(deCapa(i));
const conCtrl = async (i: number) => {
  void act(
    () => void deCapa(i)!.dispatchEvent(new MouseEvent('click', { ctrlKey: true, bubbles: true })),
  );
  await calma();
};
const capas = () =>
  [...document.querySelectorAll('[data-capa] button[aria-pressed]')].map((x) =>
    x.textContent!.trim(),
  );
const guardada = async (): Promise<Paso[]> => {
  await pulsar(t('editor.save'));
  const { recipe } = servicio.pedidos.findLast((p) => p.metodo === 'PUT')!.cuerpo as {
    recipe: Receta;
  };
  expect(validaReceta(recipe)).toBeNull();
  return recipe.pasos;
};
const cuantosElegidos = () => /Nodos elegidos: (\d+) de (\d+)/u.exec(enPantalla())?.slice(1).join();
const marcada = (rotulo: string) =>
  document
    .querySelector(`[role="toolbar"] [aria-label="${rotulo}"]`)
    ?.getAttribute('aria-pressed') === 'true';
/** Uno de los del panel, que alguna capa se llama igual. */
const delPanel = (rotulo: string) =>
  pulsar(
    [...document.querySelectorAll<HTMLElement>('[role="radio"]')].find(
      (x) => x.textContent!.trim() === rotulo,
    ),
  );
const puesta = (rotulo: string) => mando(rotulo).getAttribute('aria-pressed') === 'true';

// ── La pluma ────────────────────────────────────────────────────────────────

test('cada toque pone un nodo, y cada uno se deshace', async () => {
  const { m, ordenes } = await editor('editor.pen');
  await tocar([40, 40], m);
  // Con uno solo no hay curva.
  expect(capas()).toEqual([]);
  await tocar([140, 60], m);
  await tocar([170, 130], m);
  await tocar([200, 200], m);
  await tocar([240, 220], m);
  expect(capas()).toEqual(['Curva']);
  const suyas = ordenes.map((o) => o.que).filter((que) => que !== 'pegar');
  expect(suyas).toEqual(['otra', 'seguir', 'seguir', 'seguir']);
  await tecla('z', { ctrlKey: true });
  await tecla('z', { ctrlKey: true });
  await tecla('Enter');
  // Acabada, el siguiente es de otra.
  await tocar([300, 40], m);
  await tocar([350, 90], m);
  const [una, otra] = await guardada();
  expect(redondos(una)).toEqual(['40,40', '140,60', '170,130']);
  expect(redondos(otra)).toEqual(['300,40', '350,90']);
  expect(una!.params).toMatchObject({ tinta: 0, lineatinta: 1 });
});

test('arrastrando salen sus asas, y con Alt la de llegada se queda', async () => {
  const { m, ultima } = await editor('editor.pen');
  await arrastrar([40, 100], [70, 100], m);
  await arrastrar([140, 100], [140, 130], m);
  expect(ultima().curva!.nudos).toEqual([1, 40, 100, -30, 0, 30, 0, 1, 140, 100, 0, -30, 0, 30]);
  puntero('pointerdown', 240, 100, m);
  puntero('pointermove', 260, 100, m);
  puntero('pointermove', 260, 140, m, { altKey: true });
  puntero('pointerup', 260, 140, m, { altKey: true });
  await calma();
  expect(ultima()).toMatchObject({
    que: 'seguir',
    nudo: 1,
    va: [20, 40],
    llega: [-20, 0],
    clase: 0,
  });
  // Un toque en el último le quita el asa por la que salía.
  await tocar([240, 100], m);
  expect(ultima()).toMatchObject({ que: 'asa', nudo: 2, asa: 1, en: [240, 100], suelto: true });
  // Con Mayús va por los octavos, y con la barra pulsada se lleva el nodo.
  puntero('pointerdown', 300, 200, m);
  puntero('pointermove', 340, 204, m, { shiftKey: true });
  await calma();
  expect(ultima()).toMatchObject({ que: 'seguir', en: [300, 200], va: [40, 0] });
  await tecla(' ', { code: 'Space' });
  puntero('pointermove', 350, 224, m);
  await calma();
  expect(ultima()).toMatchObject({ en: [310, 220], va: [40, 0] });
  window.dispatchEvent(new KeyboardEvent('keyup', { key: ' ', code: 'Space' }));
  puntero('pointermove', 310, 250, m);
  puntero('pointerup', 310, 250, m);
  await calma();
  expect(ultima()).toMatchObject({ en: [310, 220], va: [0, 30] });
});

test('se cierra en el primero, y se sigue por cualquiera de los cabos', async () => {
  const { m, ultima, ordenes } = await editor('editor.pen');
  for (const p of [
    [40, 40],
    [140, 40],
    [140, 140],
    [41, 42],
  ] as const)
    await tocar(p, m);
  expect(ultima()).toMatchObject({ que: 'seguir', en: [40, 40] });
  expect(ultima().cose).toBeGreaterThan(0);
  const van = ordenes.length;
  await tocar([300, 40], m);
  await tocar([300, 140], m);
  await tecla('Enter');
  expect(ordenes.slice(van).some((o) => o.que === 'otra')).toBe(true);
  // Por el principio.
  await tocar([300, 40], m);
  await tocar([380, 40], m);
  expect(ultima()).toMatchObject({ que: 'seguir', nudo: 0, en: [380, 40] });
  await tecla('Enter');
  const [cerrada, abierta] = await guardada();
  expect(cerrada!.curvas![0]!.cerrada).toBe(true);
  expect(redondos(abierta)).toEqual(['380,40', '300,40', '300,140']);
});

test('al llegar al cabo de otra se queda en una, y Retroceso quita el último', async () => {
  const { m, ordenes, ultima } = await editor('editor.pen', {
    ...enPicos(false, [40, 40], [100, 40]),
    curvas: [
      ...enPicos(false, [40, 40], [100, 40]).curvas!,
      { nudos: [0, 0, 100, 0, 0, 0, 0, 0, 1, 100, 0, 0, 0, 0] },
    ],
  });
  await tocar([100, 40], m);
  await tocar([40, 140], m);
  expect(ordenes.at(-2)).toMatchObject({ que: 'seguir', en: [40, 140] });
  expect(ultima()).toMatchObject({ que: 'coser' });
  await tecla('Enter');
  await elegirCapa(0);
  await tocar([200, 200], m);
  await tocar([300, 200], m);
  await tocar([300, 250], m);
  await tecla('Backspace');
  expect(ultima()).toMatchObject({ que: 'quitar', cuales: [2] });
  expect(capas()).toHaveLength(2);
  // De dos queda uno, que no es una curva pero se sigue desde él.
  await tecla('Backspace');
  expect(capas()).toHaveLength(1);
  await tocar([220, 250], m);
  expect(ultima().curva!.nudos.slice(0, 3)).toEqual([0, 200, 200]);
  // Y si tenía asas, con ellas.
  await tecla('Enter');
  await arrastrar([320, 40], [340, 40], m);
  await tocar([380, 80], m);
  await tecla('Backspace');
  await tocar([380, 120], m);
  expect(ultima().curva!.nudos.slice(0, 7)).toEqual([1, 320, 40, -20, 0, 20, 0]);
});

test('sus otros modos: automática, polígono y línea', async () => {
  const { m, ultima } = await editor('editor.pen');
  await delPanel(t('editor.penSmart'));
  await tocar([40, 40], m);
  await tocar([140, 60], m);
  expect(ultima().curva!.nudos.filter((_, i) => i % 7 === 0)).toEqual([2, 2]);
  await delPanel(t('editor.polygon'));
  await tocar([40, 140], m);
  puntero('pointerdown', 140, 150, m, { shiftKey: true });
  puntero('pointerup', 140, 150, m, { shiftKey: true });
  await calma();
  expect(ultima()).toMatchObject({ que: 'otra', recto: true });
  await delPanel(t('editor.line'));
  // De un tirón, y ahí se acaba.
  await arrastrar([40, 200], [240, 260], m);
  expect(ultima().curva!.nudos).toEqual([...pico(40, 200), ...pico(240, 260)]);
  await tocar([300, 200], m);
  expect(capas()).toHaveLength(3);
  expect(ultima().que).toBe('pegar');
});

test('en la misma capa, con relleno, y Escape deja el nodo sin poner', async () => {
  const { m, ultima } = await editor('editor.pen');
  // Una de las dos se queda.
  const conQue = () => [puesta(t('editor.withFill')), puesta(t('editor.withLine'))];
  await pulsar(t('editor.withLine'));
  expect(conQue()).toEqual([true, false]);
  await pulsar(t('editor.withFill'));
  expect(conQue()).toEqual([false, true]);
  await pulsar(t('editor.withLine'));
  await tocar([40, 40], m);
  await tocar([140, 60], m);
  puntero('pointerdown', 200, 200, m);
  puntero('pointermove', 240, 200, m);
  await calma();
  await tecla('Escape');
  puntero('pointerup', 240, 200, m);
  await calma();
  // La curva sigue por donde iba.
  await tocar([200, 120], m);
  expect(ultima()).toMatchObject({ que: 'seguir', nudo: 1 });
  await tecla('Enter');
  await pulsar(t('editor.penSameLayer'));
  await tocar([300, 200], m);
  await tocar([340, 200], m);
  expect(ultima()).toMatchObject({ que: 'otra', sola: false });
  expect(capas()).toHaveLength(1);
  await tecla('z', { ctrlKey: true });
  const [una] = await guardada();
  expect(redondos(una)).toEqual(['40,40', '140,60', '200,120']);
  expect(una!.params).toMatchObject({ tinta: 1, lineatinta: 0 });
});

test('si el núcleo falla se dice, y se puede volver a empezar', async () => {
  const { m } = await editor('editor.pen');
  await tocar([40, 40], m);
  motor.falla = 'photos.nudos';
  await tocar([140, 60], m);
  expect(enPantalla()).toContain(t('editor.engineFailed'));
  expect(capas()).toEqual([]);
  motor.falla = '';
  await tocar([40, 40], m);
  await tocar([140, 60], m);
  expect(capas()).toHaveLength(1);
});

test('la curva se convierte en la máscara de la de debajo, o en lo seleccionado', async () => {
  const debajo: Paso = { tipo: 'relleno', params: { opacidad: 1, r: 1, g: 0, b: 0 } };
  const { m } = await editor('editor.pen', debajo);
  for (const p of [
    [40, 40],
    [140, 40],
    [140, 140],
  ] as const)
    await tocar(p, m);
  await tecla('Enter');
  expect(capas()).toHaveLength(2);
  await pulsar(t('editor.shapeToMask'));
  const [tapada, ...nadaMas] = await guardada();
  expect(nadaMas).toEqual([]);
  expect(tapada!.mascara?.tipo).toBe('silueta');
  expect(redondos(tapada!.mascara!.pasos![0])).toEqual(['40,40', '140,40', '140,140']);
  await tecla('z', { ctrlKey: true });
  await elegirCapa(0);
  await pulsar(t('editor.shapeToSelection'));
  expect(capas()).toHaveLength(1);
  // Lo que se haga ahora es solo ahí.
  await elegirCapa(0);
  await pulsar(t('editor.tabSelection'));
  await pulsar(t('editor.selToMask'));
  await pulsar(t('editor.selNew'));
  expect((await guardada())[0]!.mascara).toEqual(tapada!.mascara);
});

// ── Los nudos ───────────────────────────────────────────────────────────────

const CUADRADO: Punto[] = [
  [100, 100],
  [200, 100],
  [200, 200],
  [100, 200],
];

test('se eligen tocando, con Mayús, rodeándolos y con sus teclas', async () => {
  const { m } = await editor('editor.nodes', enPicos(true, ...CUADRADO));
  expect(cuantosElegidos()).toBe('0,4');
  await tocar([100, 100], m);
  expect(cuantosElegidos()).toBe('1,4');
  puntero('pointerdown', 200, 100, m, { shiftKey: true });
  puntero('pointerup', 200, 100, m, { shiftKey: true });
  await calma();
  expect(cuantosElegidos()).toBe('2,4');
  // Fuera de la foto también se empieza a rodear.
  await arrastrar([150, 150], [260, 260], m);
  expect(cuantosElegidos()).toBe('1,4');
  await arrastrar([50, 50], [150, 260], m, undefined, [{ shiftKey: true }, { shiftKey: true }]);
  expect(cuantosElegidos()).toBe('3,4');
  await tocar([20, 20], m);
  expect(cuantosElegidos()).toBe('0,4');
  // De uno en uno, y Mayús con un tramo coge los dos de sus lados.
  await tecla('PageDown');
  await tecla('PageDown');
  await pulsar(t('editor.nodeSmooth'));
  expect(cuantosElegidos()).toBe('1,4');
  puntero('pointerdown', 150, 200, m, { shiftKey: true });
  puntero('pointerup', 150, 200, m, { shiftKey: true });
  await calma();
  expect(cuantosElegidos()).toBe('3,4');
  await tecla('Escape');
  expect(cuantosElegidos()).toBe('0,4');
  await pulsar(t('editor.nodesAll'));
  expect(cuantosElegidos()).toBe('4,4');
  // Pulsar uno de los elegidos lo deja solo, y con Mayús lo quita.
  await tocar([100, 100], m);
  expect(cuantosElegidos()).toBe('1,4');
  puntero('pointerdown', 100, 100, m, { shiftKey: true });
  puntero('pointerup', 100, 100, m, { shiftKey: true });
  await calma();
  expect(cuantosElegidos()).toBe('0,4');
});

test('con Alt se rodean a mano o a golpes', async () => {
  const { m } = await editor('editor.nodes', enPicos(true, ...CUADRADO));
  const alt = { altKey: true };
  puntero('pointerdown', 80, 80, m, alt);
  puntero('pointermove', 240, 80, m, alt);
  puntero('pointermove', 80, 200, m, alt);
  puntero('pointerup', 80, 200, m, {});
  await calma();
  expect(cuantosElegidos()).toBe('2,4');
  for (const [x, y] of [
    [80, 180],
    [240, 180],
    [240, 240],
    [80, 240],
  ] as const) {
    puntero('pointerdown', x, y, m, alt);
    puntero('pointerup', x, y, m, alt);
  }
  await calma();
  void act(() => void window.dispatchEvent(new KeyboardEvent('keyup', { key: 'Alt' })));
  await calma();
  expect(cuantosElegidos()).toBe('2,4');
  await tecla('Delete');
  expect(redondos((await guardada())[0])).toEqual(['100,100', '200,100']);
});

test('se arrastran todos los elegidos, de una vez al deshacer', async () => {
  const { m, ordenes, ultima } = await editor('editor.nodes', enPicos(true, ...CUADRADO));
  await arrastrar([50, 50], [150, 260], m);
  puntero('pointerdown', 100, 100, m);
  puntero('pointermove', 102, 100, m);
  expect(ordenes).toEqual([]);
  puntero('pointermove', 90, 105, m);
  await calma();
  puntero('pointermove', 80, 110, m);
  puntero('pointerup', 80, 110, m);
  await calma();
  expect(ultima()).toMatchObject({
    que: 'mover',
    cuales: [0, 3],
    nudo: 0,
    va: [-20, 10],
    fijas: false,
  });
  expect(cuantosElegidos()).toBe('2,4');
  expect(redondos((await guardada())[0])).toEqual(['80,110', '200,100', '200,200', '80,210']);
  await tecla('z', { ctrlKey: true });
  expect(redondos((await guardada())[0])).toEqual(['100,100', '200,100', '200,200', '100,200']);
  // Con el botón derecho las asas se quedan donde estaban.
  await arrastrar([200, 200], [240, 220], m, undefined, [
    { button: 2, buttons: 2 },
    { buttons: 2 },
  ]);
  expect(ultima()).toMatchObject({ que: 'mover', cuales: [2], fijas: true });
});

test('un cabo que se suelta encima de otro se cose a él', async () => {
  const { m, ordenes, ultima } = await editor(
    'editor.nodes',
    enPicos(false, [100, 100], [200, 100], [200, 200]),
  );
  await arrastrar([200, 200], [102, 101], m);
  const movido = ordenes.at(-2)!;
  expect(movido).toMatchObject({ que: 'mover', cuales: [2], va: [-98, -99] });
  expect(movido.cose).toBeGreaterThan(0);
  expect(ultima()).toMatchObject({ que: 'coser', cuales: [2] });
  // Encima de uno de en medio, no.
  await tecla('z', { ctrlKey: true });
  await arrastrar([200, 200], [202, 101], m);
  expect(ultima().que).toBe('mover');
});

test('de los movimientos que se juntan, al núcleo le llega el último', async () => {
  const { m, ordenes } = await editor('editor.nodes', enPicos(true, ...CUADRADO));
  let sigue = () => undefined as void;
  motor.espera = new Promise<void>((r) => (sigue = r));
  puntero('pointerdown', 100, 100, m);
  for (const x of [90, 80, 70, 60]) puntero('pointermove', x, 100, m);
  await calma();
  sigue();
  motor.espera = undefined;
  await calma();
  puntero('pointerup', 60, 100, m);
  await calma();
  expect(ordenes.map((o) => o.va![0])).toEqual([-40]);
});

test('quedarse encima de otro copia sus asas, con el nodo donde esté', async () => {
  const { m, ultima } = await editor('editor.nodes', enPicos(true, ...CUADRADO));
  puntero('pointerdown', 100, 100, m);
  puntero('pointermove', 197, 101, m);
  puntero('pointermove', 203, 102, m);
  await calma();
  expect(ultima().como).toBeUndefined();
  await calma(700);
  expect(ultima()).toMatchObject({ que: 'mover', nudo: 0, como: 2, va: [103, 2] });
  puntero('pointerup', 203, 102, m);
  await calma();
});

test('lo que sale con demasiados nodos no se queda', async () => {
  const { m } = await editor('editor.nodes', enPicos(true, ...CUADRADO), forma('rectangulo', 0.3));
  const muchos = enPicos(true, ...Array.from({ length: 4001 }, (_, i): Punto => [i / 20, i % 9]));
  motor.contesta['photos.nudos'] = JSON.stringify({ pasos: [muchos], cuales: [], guias: [] });
  await elegirCapa(1);
  await tocar([150, 100], m);
  expect(enPantalla()).toContain(t('editor.geoTooMuch'));
  await elegirCapa(0);
  await tocar([20, 20], m);
  motor.contesta['photos.juntar'] = '"nada"';
  await pulsar(t('editor.toCurves'));
  expect(enPantalla()).not.toContain(t('editor.geoTooMuch'));
  motor.contesta['photos.juntar'] = JSON.stringify([muchos]);
  await pulsar(t('editor.toCurves'));
  expect(enPantalla()).toContain(t('editor.geoTooMuch'));
  // No hay nada que guardar.
  expect((mando(t('editor.save')) as HTMLButtonElement).disabled).toBe(true);
});

test('Escape a mitad deja los nodos donde estaban', async () => {
  const { m } = await editor('editor.nodes', enPicos(true, ...CUADRADO));
  puntero('pointerdown', 100, 100, m);
  puntero('pointermove', 40, 40, m);
  await calma();
  await tecla('Escape');
  puntero('pointermove', 20, 20, m);
  puntero('pointerup', 20, 20, m);
  await calma();
  // Y elegidos, los que lo estaban.
  expect(cuantosElegidos()).toBe('0,4');
  await tocar([100, 100], m);
  await tecla('ArrowRight', { shiftKey: true });
  await tecla('ArrowDown');
  expect(redondos((await guardada())[0])[0]).toBe('110,101');
  // Las flechas seguidas son un solo cambio.
  await tecla('z', { ctrlKey: true });
  expect(redondos((await guardada())[0])[0]).toBe('100,100');
});

test('un tramo se toca, se tira de él, se endereza o se quita', async () => {
  const { m, ultima } = await editor('editor.nodes', enPicos(true, ...CUADRADO));
  await tocar([150, 100], m);
  expect(ultima()).toMatchObject({ que: 'anyadir', nudo: 0, en: [150, 100] });
  await arrastrar([150, 100], [150, 60], m);
  expect(ultima()).toMatchObject({ que: 'tirar', nudo: 0, va: [0, -40] });
  const con = async (teclas: PointerEventInit) => {
    puntero('pointerdown', 200, 150, m, teclas);
    puntero('pointerup', 200, 150, m, teclas);
    await calma();
  };
  await con({ altKey: true });
  expect(ultima()).toMatchObject({ que: 'recta', nudo: 1 });
  await con({ altKey: true, shiftKey: true });
  expect(ultima()).toMatchObject({ que: 'soltar', nudo: 1 });
  puntero('pointerdown', 200, 200, m, { altKey: true });
  puntero('pointerup', 200, 200, m, { altKey: true });
  await calma();
  expect(ultima()).toMatchObject({ que: 'clase', cuales: [2], clase: 0 });
});

test('las asas del elegido se llevan, solas con Alt', async () => {
  const nudos = [1, 100, 100, -20, 0, 20, 0, ...pico(200, 100), ...pico(150, 200)];
  const { m, ultima } = await editor('editor.nodes', curva(nudos, true));
  // Sin elegirlo no se le ven, y ahí no hay nada que coger más que la línea.
  await tocar([100, 100], m);
  await arrastrar([120, 100], [130, 80], m, undefined, [{}, { altKey: true }]);
  expect(ultima()).toMatchObject({ que: 'asa', nudo: 0, asa: 1, en: [130, 80], suelto: true });
});

test('sus botones, para los elegidos o para la curva entera', async () => {
  const { m, ultima } = await editor('editor.nodes', enPicos(false, ...CUADRADO));
  await pulsar(t('editor.curveReverse'));
  expect(ultima()).toMatchObject({ que: 'revertir', cuales: [0, 1, 2, 3] });
  expect((mando(t('editor.nodeBreak')) as HTMLButtonElement).disabled).toBe(true);
  await tocar([200, 100], m);
  await pulsar(t('editor.nodeBreak'));
  expect(ultima()).toMatchObject({ que: 'romper', cuales: [1] });
  await tecla('Delete', { shiftKey: true });
  expect(ultima()).toMatchObject({ que: 'quitar', ajusta: true });
  await pulsar(t('editor.nodesAll'));
  await pulsar(t('editor.align'));
  await pulsar(t('editor.anchorE'));
  expect(ultima()).toMatchObject({ que: 'alinear', eje: 0, lado: 1, marco: false });
  await delPanel(t('editor.photo'));
  await pulsar(t('editor.anchorN'));
  expect(ultima()).toMatchObject({ que: 'alinear', eje: 1, lado: -1, marco: true });
  await pulsar(t('editor.segmentStraight'));
  expect(ultima()).toMatchObject({ que: 'recta', nudo: -1 });
  await pulsar(t('editor.snapCurves'));
  await arrastrar([100, 200], [120, 220], m);
  expect(ultima().iman).toMatchObject({ nudos: true, trazo: true, obra: false });
});

test('doble clic: de mover a los nodos de una curva, y vuelta', async () => {
  const { m } = await editor('editor.nodes', enPicos(true, ...CUADRADO));
  const doble = async (x: number, y: number, teclas = {}) => {
    const e = new MouseEvent('dblclick', { clientX: x, clientY: y, bubbles: true, ...teclas });
    void act(() => void m.dispatchEvent(e));
    await calma();
  };
  // Con Alt es el lazo que se hace a golpes, y con Mayús, elegir.
  for (const con of [{ altKey: true }, { shiftKey: true }]) {
    await doble(20, 20, con);
    expect(marcada(t('editor.nodes'))).toBe(true);
  }
  await doble(20, 20);
  expect(marcada(t('editor.nodes'))).toBe(false);
  await doble(150, 150);
  expect(marcada(t('editor.nodes'))).toBe(true);
  // Sus teclas, que en la barra enseñan la suya: no caben todas.
  const vistas: (string | null)[] = [];
  const antes = Element.prototype.scrollIntoView;
  Element.prototype.scrollIntoView = function (this: Element) {
    vistas.push(this.getAttribute('aria-label'));
  };
  await tecla('p');
  Element.prototype.scrollIntoView = antes;
  expect(marcada(t('editor.pen'))).toBe(true);
  expect(vistas).toEqual([t('editor.pen')]);
  await tecla('A', { shiftKey: true });
  expect(marcada(t('editor.nodes'))).toBe(true);
});

test('con la caja se llevan todos a la vez', async () => {
  const { ultima } = await editor('editor.nodes', enPicos(true, ...CUADRADO));
  await pulsar(t('editor.nodesAll'));
  await pulsar(t('editor.nodesBox'));
  const asas = document.querySelectorAll<HTMLElement>('span.cursor-move');
  await arrastrar([200, 200], [240, 220], asas[4]!);
  const { que, cuales, de, a } = ultima();
  expect([que, cuales]).toEqual(['llevar', [0, 1, 2, 3]]);
  expect(de).toMatchObject({ x: 0.375, y: 0.5, ancho: 0.25 });
  expect(a).toMatchObject({ x: 0.425, y: 0.533, ancho: 0.35 });
});

// ── Las formas entre sí ─────────────────────────────────────────────────────

const forma = (cual: 'rectangulo' | 'elipse', x: number, mas = {}): Paso => {
  const p = formaNueva(cual, {}) as Paso;
  return { ...p, params: { ...p.params, opacidad: 1, x, y: 0.5, ancho: 0.2, estirar: 1, ...mas } };
};

test('las formas elegidas se juntan, y quedan en el sitio de la de arriba', async () => {
  const { juntas } = await editor(
    'editor.nodes',
    forma('rectangulo', 0.3),
    { tipo: 'relleno', params: { opacidad: 1, r: 1 } },
    forma('elipse', 0.4),
  );
  await conCtrl(2);
  await pulsar(t('editor.geoSubtract'));
  expect(juntas[0]).toMatchObject({ que: 'restar' });
  expect(juntas[0]!.formas.map((p) => p.figura)).toEqual(['rectangulo', 'elipse']);
  expect(capas()).toEqual(['Rectángulo', 'Relleno de color']);
  await tecla('z', { ctrlKey: true });
  expect(capas()).toHaveLength(3);
});

test('dejándolas dentro se componen, y de la que se quiera se restan', async () => {
  const { juntas } = await editor('editor.nodes', forma('rectangulo', 0.3), forma('elipse', 0.4));
  await conCtrl(1);
  await pulsar(t('editor.geoCompound'));
  await pulsar(t('editor.geoIntersect'));
  expect(juntas[0]).toMatchObject({ que: 'componer', op: 2 });
  await tecla('z', { ctrlKey: true });
  await elegirCapa(0);
  await conCtrl(1);
  await elegirEn(t('editor.geoSubtractFrom'), '1');
  await pulsar(t('editor.geoSubtract'));
  expect(juntas.at(-1)).toMatchObject({ op: 1, clave: 2 });
  await tecla('z', { ctrlKey: true });
  await elegirCapa(0);
  await conCtrl(1);
  motor.contesta['photos.juntar'] = '"nada"';
  await pulsar(t('editor.geoExclude'));
  expect(enPantalla()).toContain(t('editor.geoNothing'));
  motor.contesta['photos.juntar'] = '"nocabe"';
  await pulsar(t('editor.geoDivide'));
  expect(enPantalla()).toContain(t('editor.geoTooMuch'));
  expect(capas()).toHaveLength(2);
});

test('al cambiar una de dentro la compuesta se ciñe, sin ser otro cambio', async () => {
  const compuesta: Paso = {
    tipo: 'trazado',
    figura: 'compuesta',
    params: { opacidad: 1, tinta: 1, x: 0.4, y: 0.5, ancho: 0.2, estirar: 1 },
    pasos: [forma('rectangulo', 0.4), forma('elipse', 0.4, { op: 1 })],
  };
  const pedidas: Paso[][] = [];
  await editor('editor.pen', compuesta);
  motor.contesta['photos.cenyir'] = (p: Record<string, unknown>) => {
    const { pasos } = leido<Receta>(p.receta);
    pedidas.push(pasos);
    const ancho = pasos[0]!.pasos![1]!.params!.x! > 0.4 ? 0.35 : 0.2;
    return JSON.stringify(pasos.map((x) => ({ ...x, params: { ...x.params, ancho } })));
  };
  expect(capas()).toEqual(['Forma compuesta', 'Elipse', 'Rectángulo']);
  await elegirCapa(1);
  // De las de dentro solo cuenta su figura: ni tintas, ni mezcla.
  expect(document.querySelectorAll('aside select')).toHaveLength(1);
  await tecla('v');
  await arrastrar([160, 150], [200, 150], document.querySelector('.cursor-move')!);
  expect(pedidas.length).toBeGreaterThan(0);
  const [con] = await guardada();
  expect(con!.params!.ancho).toBe(0.35);
  expect(con!.pasos![1]!.params!.x).toBeCloseTo(0.5, 2);
  await tecla('z', { ctrlKey: true });
  const [sin] = await guardada();
  expect(sin!.params!.ancho).toBe(0.2);
  expect(sin!.pasos![1]!.params!.x).toBe(0.4);
});

test('la vista de una curva es la de sus números', () => {
  expect(nudoDe(vistaDe([enPicos(false, [10, 20], [30, 60])], [400, 300]), 1)!.p).toEqual([30, 60]);
});
