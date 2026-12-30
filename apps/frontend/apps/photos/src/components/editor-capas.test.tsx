/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las capas del editor montadas de verdad: el árbol, elegir varias, bloquear, arrastrar,
 * buscar, los estados, las máscaras de partes, los efectos y la fusión. Lo que queda se mira
 * en lo que se guardaría.
 * VISTO EN ROJO (2026-12-28): añadir una parte de pincel, o elegir esa máscara, soltaba la capa
 * y el trazo estrenaba otra. No hay worker: el núcleo de Go se prueba en `editor/nucleo.test.ts`.
 */
import { expect, test } from 'bun:test';
import { act } from 'preact/test-utils';
import type { Paso, Receta } from '../editor/receta.js';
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
  responder,
  t,
  tecla,
} from './enPruebas.js';

const { servicio, montar } = pantallaDePrueba();
lienzoDePrueba();

const luz = (nombre: string, mas: Partial<Paso> = {}): Paso => ({
  tipo: 'exposicion',
  params: { valor: 0.2 },
  nombre,
  mascara: { tipo: 'luces', params: { min: 0.5, max: 1, suavidad: 0.2 } },
  ...mas,
});
/** De abajo arriba: «fondo», «grupo» con «dentro» y «encima», y «arriba». */
const EN_ARBOL: Paso[] = [
  luz('fondo'),
  { tipo: 'grupo', nombre: 'grupo', pasos: [luz('dentro'), luz('encima')] },
  luz('arriba', { mezcla: 'multiplicar' }),
];
const editor = async (pasos: Paso[] = EN_ARBOL, mas: Partial<Receta> = {}) => {
  servicio.contesta = (_, ruta) => {
    if (ruta.endsWith('/recipe'))
      return { recipe: { version: 1, pasos, ...mas }, fingerprint: 'h' };
    if (ruta.endsWith('/assets/f1')) return foto('f1');
    return {};
  };
  await montar(<Editor locale="es" id="f1" persona="u1" />);
  await calma(30);
  await tecla('ArrowRight', {}, document.querySelector('[role="tab"]')!);
};
const guardada = async (): Promise<Receta> => {
  await pulsar(t('editor.save'));
  return (servicio.pedidos.findLast((p) => p.metodo === 'PUT')!.cuerpo as { recipe: Receta })
    .recipe;
};

const filas = () => [...document.querySelectorAll<HTMLElement>('[data-capa]')];
/** El botón de una capa: el que la elige. */
const capa = (nombre: string) =>
  filas()
    .flatMap((f) => [...f.querySelectorAll<HTMLElement>('button[aria-pressed]')])
    .find((b) => b.textContent === nombre)!;
const nombres = () =>
  filas().map((f) => f.querySelector('button[aria-pressed]')!.textContent ?? '');
const elegidas = () => nombres().filter((n) => capa(n).getAttribute('aria-pressed') === 'true');
const elegir = async (nombre: string, mas: MouseEventInit = {}) => {
  void act(
    () => void capa(nombre).dispatchEvent(new MouseEvent('click', { bubbles: true, ...mas })),
  );
  await calma();
};
/** Una entrada del menú de una capa. Las casillas marcan varias y no lo cierran. */
const delMenu = async (nombre: string, que: string) => {
  await pulsar(t('editor.layerOptions', { name: nombre }));
  await pulsar(mando(que));
  if (document.querySelector('[role="menu"]')) await tecla('Escape', {}, document.activeElement!);
};
/** El árbol con sus nombres, de abajo arriba. */
const arbol = (pasos: readonly Paso[]): unknown[] =>
  pasos.map((p) => (p.pasos ? { [p.nombre!]: arbol(p.pasos) } : p.nombre));
const guardado = async () => arbol((await guardada()).pasos);

test('la lista es un árbol: lo de encima arriba, y un grupo cerrado guarda lo suyo', async () => {
  await editor([
    ...EN_ARBOL,
    { tipo: 'ojosrojos', params: { x: 0.5, y: 0.5, radio: 0.1 }, nombre: 'retoque' },
  ]);
  // El retoque va siempre debajo de las capas, aunque esté después en la receta.
  expect(nombres()).toEqual(['arriba', 'grupo', 'encima', 'dentro', 'fondo', 'retoque']);
  await pulsar(t('editor.groupCollapse', { name: 'grupo' }));
  expect(nombres()).toEqual(['arriba', 'grupo', 'fondo', 'retoque']);
  expect(mando(t('editor.groupExpand', { name: 'grupo' })).getAttribute('aria-expanded')).toBe(
    'false',
  );
});

test('sin el motor de Go se ve lo que se puede, y se dice', async () => {
  await editor([luz('a')]);
  expect(enPantalla()).not.toContain(t('editor.engineFailed'));
  await delMenu('a', t('editor.groupLayers'));
  await calma(60);
  expect(enPantalla()).toContain(t('editor.engineFailed'));
});

test('se eligen varias, y lo que se les hace va a todas', async () => {
  await editor();
  await elegir('arriba');
  await elegir('fondo', { ctrlKey: true });
  expect(elegidas()).toEqual(['arriba', 'fondo']);
  await elegir('fondo', { ctrlKey: true });
  expect(elegidas()).toEqual(['arriba']);
  await elegir('encima', { shiftKey: true });
  expect(elegidas()).toEqual(['arriba', 'grupo', 'encima']);
  // Con el dedo no hay Ctrl: desde el menú.
  await delMenu('encima', t('gallery.select'));
  expect(elegidas()).toEqual(['arriba', 'grupo']);
  await delMenu('arriba', t('editor.red'));
  const { pasos } = await guardada();
  expect(pasos.map((p) => p.etiqueta)).toEqual([undefined, 1, 1]);
  await delMenu('arriba', t('editor.groupLayers'));
  expect(await guardado()).toEqual([
    'fondo',
    { undefined: [{ grupo: ['dentro', 'encima'] }, 'arriba'] },
  ]);
});

test('duplicar varias deja cada copia encima de la suya', async () => {
  await editor([luz('a'), luz('b')]);
  await elegir('a');
  await elegir('b', { ctrlKey: true });
  await delMenu('a', t('editor.layerDuplicate'));
  expect(nombres()).toEqual(['b', 'b', 'a', 'a']);
});

test('una capa bloqueada no se mueve, no se borra y no enseña mandos: dice por qué', async () => {
  await editor();
  await elegir('arriba');
  await delMenu('arriba', t('editor.layerLock'));
  expect(enPantalla()).toContain(t('editor.layerIsLocked'));
  expect(document.getElementById('capa-opacidad')).toBeNull();
  await pulsar(t('editor.layerOptions', { name: 'arriba' }));
  for (const que of ['editor.layerDown', 'editor.layerDelete'] as const)
    expect((mando(t(que)) as HTMLButtonElement).disabled).toBe(true);
  await tecla('Escape', {}, document.activeElement!);
  // Entre varias, se borran las demás.
  await elegir('fondo', { ctrlKey: true });
  await delMenu('fondo', t('editor.layerDelete'));
  expect(await guardado()).toEqual([{ grupo: ['dentro', 'encima'] }, 'arriba']);
});

test('arrastrar una capa la deja donde dice la marca; en un grupo, dentro', async () => {
  await editor();
  const alto = 30;
  document.elementFromPoint = (_, y) => filas()[Math.floor(y / alto)] ?? null;
  const conSitio = () =>
    filas().forEach((f, i) => {
      f.getBoundingClientRect = () => new DOMRect(0, i * alto, 200, alto);
    });
  conSitio();
  /** La marca de dónde caería: el marco de un grupo o la raya entre dos. */
  const marcas = () =>
    filas().filter((f) => f.classList.contains('ring-primary') || f.querySelector('.bg-primary'))
      .length;
  // «fondo» (la quinta) al medio de «grupo» (la segunda).
  await arrastrar([10, 4.5 * alto], [10, 1.5 * alto], capa('fondo'), () =>
    expect(marcas()).toBe(1),
  );
  expect(await guardado()).toEqual([{ grupo: ['dentro', 'encima', 'fondo'] }, 'arriba']);
  await pulsar(t('editor.undo'));
  conSitio();
  await arrastrar([10, 4.5 * alto], [10, 0.1 * alto], capa('fondo'));
  expect(await guardado()).toEqual([{ grupo: ['dentro', 'encima'] }, 'arriba', 'fondo']);
  // Un grupo no cabe dentro de sí: ni lo marca.
  conSitio();
  const antes = await guardado();
  await arrastrar([10, 2.5 * alto], [10, 3.5 * alto], capa('grupo'), () =>
    expect(marcas()).toBe(0),
  );
  expect(await guardado()).toEqual(antes);
});

test('buscar las enseña sueltas, y lo buscado se guarda como un estado', async () => {
  await editor();
  const campo = document.querySelector<HTMLInputElement>('aside input[type="search"]')!;
  void act(() => {
    campo.value = 'EN';
    campo.dispatchEvent(new Event('input', { bubbles: true }));
  });
  await calma();
  expect(nombres()).toEqual(['encima', 'dentro']);
  await pulsar(t('editor.states'));
  await pulsar(t('editor.stateSaveQuery'));
  await responder('Los de dentro', 'Guardar');
  let r = await guardada();
  expect(r.estados).toEqual([{ nombre: 'Los de dentro', consulta: { nombre: 'EN', resto: true } }]);
  await pulsar(t('editor.states'));
  await pulsar('Los de dentro');
  r = await guardada();
  expect(r.pasos.map((p) => !!p.oculto)).toEqual([true, false, true]);
  await pulsar(t('editor.states'));
  await pulsar(t('editor.stateDelete', { name: 'Los de dentro' }));
  expect((await guardada()).estados).toBeUndefined();
});

test('elegir la máscara de pincel deja pintar en esa capa, y no en otra', async () => {
  await editor([luz('a')]);
  await elegir('a');
  await elegirEn(t('editor.mask'), 'pincel');
  await arrastrar([40, 30], [200, 150], mesa());
  const { pasos } = await guardada();
  expect(pasos).toHaveLength(1);
  expect(pasos[0]!.mascara!.trazos).toHaveLength(1);
});

test('una máscara de partes: cómo se junta cada una, y el pincel pinta la elegida', async () => {
  await editor([luz('a')]);
  await elegir('a');
  await elegirEn(t('editor.mask'), 'compuesta');
  await pulsar(t('editor.maskPartAdd'));
  await pulsar(t('editor.maskBrush'));
  await arrastrar([40, 30], [200, 150], mesa());
  let [paso] = (await guardada()).pasos;
  // La que había es la primera parte.
  expect(paso!.mascara!.partes!.map((k) => k.tipo)).toEqual(['luces', 'pincel']);
  expect(paso!.mascara!.partes![1]!.trazos).toHaveLength(1);
  await pulsar(new RegExp(`^${t('editor.maskOperation')}`));
  await pulsar(new RegExp(`${t('editor.blendSubtract')}$`));
  const segunda = `2. ${t('editor.maskBrush')}`;
  await pulsar(t('editor.layerHide', { name: segunda }));
  [paso] = (await guardada()).pasos;
  expect(paso!.mascara!.partes![1]).toMatchObject({ op: 'restar', oculta: true });
  await pulsar(t('editor.maskPartDelete', { name: segunda }));
  [paso] = (await guardada()).pasos;
  expect(paso!.mascara!.partes!.map((k) => k.tipo)).toEqual(['luces']);
});

const TEXTO: Paso = {
  tipo: 'texto',
  texto: 'Cumbre',
  params: { x: 0.5, y: 0.5, talla: 0.1, r: 1, g: 1, b: 1, angulo: 0, fuente: 0 },
};

test('los efectos se añaden, se editan de uno en uno y el relieve lleva hasta tres luces', async () => {
  await editor([TEXTO]);
  await elegir('Cumbre');
  await pulsar(t('editor.layerEffects'));
  await pulsar(t('editor.effectAdd'));
  await pulsar(t('editor.fx3d'));
  await pulsar(t('editor.lightAdd'));
  await pulsar(t('editor.lightAdd'));
  expect(hayMando(t('editor.lightAdd'))).toBe(false);
  await deslizar('efecto0-elevacion2', 12);
  let [e] = (await guardada()).pasos[0]!.efectos!;
  expect(e).toMatchObject({ tipo: 'tresd', params: { elevacion2: 12 } });
  await pulsar(t('editor.lightRemove'));
  [e] = (await guardada()).pasos[0]!.efectos!;
  expect(Object.keys(e!.params!).filter((x) => x.endsWith('2'))).toEqual([]);
  await pulsar(t('editor.effectDelete', { name: t('editor.fx3d') }));
  // Sin ninguno no queda la lista vacía: sería otra receta.
  expect((await guardada()).pasos[0]).toEqual(TEXTO);
});

test('un degradado: un toque añade un color que no se nota, las flechas lo mueven y Supr lo quita', async () => {
  await editor([
    {
      tipo: 'rampa',
      params: { modo: 0, x0: 0, y0: 0, x1: 1, y1: 1, r0: 0, g0: 0, b0: 0, r1: 1, g1: 1, b2: 1 },
      nombre: 'a',
    },
  ]);
  await elegir('a');
  const color = (n: number) => mando(new RegExp(`^${t('editor.gradientStop', { index: n })}`));
  const barra = color(1).parentElement!;
  barra.getBoundingClientRect = () => new DOMRect(0, 0, 200, 36);
  await arrastrar([50, 5], [50, 5], barra);
  let [p] = (await guardada()).pasos;
  expect(p!.paradas!.slice(5, 10)).toEqual([0.25, 0.25, 0.25, 0.25, 1]);
  await tecla('ArrowRight', { shiftKey: true }, color(2));
  [p] = (await guardada()).pasos;
  expect(p!.paradas![5]).toBeCloseTo(0.3);
  // Sin pasar por encima del de al lado.
  await arrastrar([60, 30], [900, 30], color(2));
  [p] = (await guardada()).pasos;
  expect(p!.paradas![5]).toBe(1);
  await tecla('Delete', {}, color(2));
  await tecla('Delete', {}, color(1));
  [p] = (await guardada()).pasos;
  // Con dos y en los extremos vuelve a ser lo de siempre.
  expect(p!.paradas).toBeUndefined();
  expect(p!.params).toMatchObject({ r0: 0, r1: 1 });
});

test('la fusión avanzada solo se escribe si hace algo', async () => {
  await editor([luz('a')]);
  await elegir('a');
  await pulsar(t('editor.blendOptions'));
  const fusion = async () => (await guardada()).pasos[0]!.fusion;
  await deslizar('fusion-gamma', 1);
  expect(await fusion()).toEqual({ gamma: 1 });
  await deslizar('fusion-gamma', 2.2);
  expect(await fusion()).toBeUndefined();
  await elegirEn(t('editor.channel'), '2');
  const punto = document.querySelector<HTMLElement>(
    `[role="group"][aria-label="${t('editor.blendRange')}"] [aria-label^="${t('editor.curvePoint', { index: 1 })}"]`,
  )!;
  await tecla('ArrowDown', {}, punto);
  const { rangos } = (await fusion())!;
  expect(rangos).toHaveLength(1);
  expect(rangos![0]).toMatchObject({ canal: 2 });
  expect(rangos![0]!.fondo![1]).toBeCloseTo(0.99);
  await pulsar(t('editor.blendSmooth'));
  expect((await fusion())!.rangos![0]!.suave).toBe(true);
});

test('solo esa capa: se ve sola hasta que se elige otra o se pulsa Escape', async () => {
  await editor();
  await delMenu('arriba', t('editor.layerIsolate'));
  const aislada = async () => {
    await pulsar(t('editor.layerOptions', { name: 'arriba' }));
    const si = mando(t('editor.layerIsolate')).getAttribute('aria-checked');
    await tecla('Escape', {}, document.activeElement!);
    return si;
  };
  expect(await aislada()).toBe('true');
  await tecla('Escape');
  expect(await aislada()).toBe('false');
  // Y es una forma de mirar: no se guarda.
  expect((mando(t('editor.save')) as HTMLButtonElement).disabled).toBe(true);
});
