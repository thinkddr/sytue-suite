/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las herramientas de retocar en la mesa y lo que dejan en la receta. La foto mide 400 × 300, y en
 * la mesa también.
 */
import { expect, spyOn, test } from 'bun:test';
import { act } from 'preact/test-utils';
import type { Paso, Receta } from '../editor/receta.js';
import { motorDePrueba } from '../editor/motorDePrueba.js';
import * as descarga from '../lib/descargar.js';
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
  // Sin nada que guardar no se pide.
  return puesta ? (puesta.cuerpo as { recipe: Receta }).recipe.pasos : [];
};
/** Los trazos de cada paso guardado, por su tipo. */
const trazos = (pasos: readonly Paso[]) =>
  pasos.map((p) => [p.tipo, p.mascara?.trazos?.length ?? p.mascara?.partes?.length ?? 0]);
/** Los mandos de la herramienta: los del paso elegido, que van debajo, se llaman igual. */
const deLaHerramienta = (rotulo: string) =>
  document.querySelector<HTMLElement>(`aside [role="group"][aria-label="${rotulo}"]`)!;
const opcion = (herramienta: string, rotulo: string) =>
  [...deLaHerramienta(herramienta).querySelectorAll('button')].find(
    (b) => b.textContent === rotulo,
  );
const TRAZO = [
  [40, 30],
  [80, 30],
] as const;

// Cada una, VISTA EN ROJO (2026-12-28) quitando lo que comprueba.

test('el dedo sigue en el mismo paso hasta que cambia su fuerza', async () => {
  await editor();
  // Grande, para el pincel.
  await tecla('b');
  await deslizar('herramienta-radio', 0.4);
  await tecla('d');
  expect(enPantalla()).toContain(t('editor.smudgeHint'));
  await arrastrar(...TRAZO, mesa());
  await arrastrar([40, 60], [80, 60], mesa());
  await deslizar('herramienta-fuerza', 0.5);
  await arrastrar([40, 90], [80, 90], mesa());
  const pasos = await pasosGuardados();
  expect(trazos(pasos)).toEqual([
    ['dedo', 2],
    ['dedo', 1],
  ]);
  expect(pasos.map((p) => p.params)).toEqual([{ fuerza: 0.8 }, { fuerza: 0.5 }]);
  // Se lleva consigo lo que tapa: no puede ser tan grande como los demás.
  expect(pasos[0]!.mascara!.trazos![0]!.radio).toBe(0.1);
});

test('una mancha se toca, o se arrastra hasta de dónde copiar', async () => {
  await editor();
  await tecla('j');
  await elegirEn(t('editor.mode'), 'mancha');
  await tocar([200, 150], mesa());
  await arrastrar([200, 150], [240, 180], mesa());
  const [tocada, llevada] = await pasosGuardados();
  expect(tocada!.mascara!.trazos![0]!.puntos).toEqual([0.5, 0.5]);
  expect(tocada!.params).not.toMatchObject({ dx: 0.1, dy: 0.1 });
  expect(llevada!.params).toEqual({ dx: 0.1, dy: 0.1 });
  expect(llevada!.mascara!.trazos![0]!.puntos).toEqual([0.5, 0.5]);
});

test('un parche se rodea y se lleva a otro sitio', async () => {
  await editor();
  await tecla('j');
  await elegirEn(t('editor.mode'), 'parche');
  const rodear = async () => {
    puntero('pointerdown', 40, 30, mesa());
    for (const [x, y] of [
      [120, 30],
      [120, 90],
      [40, 90],
    ] as const) {
      puntero('pointermove', x, y, mesa());
    }
    puntero('pointerup', 40, 90, mesa());
    await calma();
  };
  await rodear();
  const zona = [0.1, 0.1, 0.3, 0.1, 0.3, 0.3, 0.1, 0.3];
  const [antes] = await pasosGuardados();
  expect(antes).toMatchObject({ tipo: 'corregir', mascara: { trazos: [{ radio: 0 }] } });
  expect(antes!.mascara!.trazos![0]!.puntos).toEqual(zona);
  // Lo de otro sitio, aquí: cambia de dónde copia.
  await arrastrar([80, 60], [120, 60], mesa());
  const [tapado] = await pasosGuardados();
  expect(tapado!.params!.dx).toBeCloseTo(antes!.params!.dx! + 0.1, 5);
  expect(tapado!.mascara).toEqual(antes!.mascara);
  // Pulsar fuera sin rodear nada lo suelta.
  await tocar([390, 290], mesa());
  await pulsar(t('editor.patchCopy'));
  await rodear();
  await arrastrar([80, 60], [280, 120], mesa());
  const pasos = await pasosGuardados();
  expect(pasos).toHaveLength(2);
  expect(pasos[1]!.params).toMatchObject({ dx: -0.5, dy: -0.2 });
  expect(pasos[1]!.mascara!.trazos![0]!.puntos).toEqual([0.6, 0.3, 0.8, 0.3, 0.8, 0.5, 0.6, 0.5]);
});

test('rellenar tapa lo pintado, y se le puede pedir otra vez', async () => {
  await editor();
  await tecla('j');
  await elegirEn(t('editor.mode'), 'rellenar');
  await arrastrar(...TRAZO, mesa());
  await arrastrar([40, 60], [80, 60], mesa());
  expect(trazos(await pasosGuardados())).toEqual([
    ['rellenar', 1],
    ['rellenar', 1],
  ]);
  await pulsar(t('editor.healAgain'));
  await pulsar(t('editor.healAgain'));
  expect((await pasosGuardados())[1]!.params).toEqual({ semilla: 2 });
});

test('lo clonado llega girado y a su tamaño, y alineado sigue al pincel', async () => {
  await editor();
  await pulsar(t('editor.clone'));
  await tocar([200, 150], mesa());
  await arrastrar(...TRAZO, mesa());
  await arrastrar([40, 60], [80, 60], mesa());
  await deslizar('herramienta-giro', 30);
  await deslizar('herramienta-escala', 2);
  await arrastrar(...TRAZO, mesa());
  await pulsar(t('editor.sourceAligned'));
  await arrastrar([80, 60], [120, 60], mesa());
  const pasos = await pasosGuardados();
  expect(trazos(pasos)).toEqual([
    ['clonar', 2],
    ['clonar', 1],
    ['clonar', 1],
  ]);
  expect(pasos.map((p) => p.params)).toEqual([
    { dx: 0.4, dy: 0.4 },
    { dx: 0.4, dy: 0.4, giro: 30, escala: 2, x: 0.1, y: 0.1 },
    // Sin alinear, cada trazo empieza otra vez en el sitio que se marcó.
    { dx: 0.3, dy: 0.3, giro: 30, escala: 2, x: 0.2, y: 0.2 },
  ]);
});

test('con Alt, el corrector también copia de donde se le diga', async () => {
  await editor();
  await tecla('j');
  await arrastrar([200, 150], [200, 150], mesa(), undefined, [{ altKey: true }]);
  expect(await pasosGuardados()).toEqual([]);
  await arrastrar(...TRAZO, mesa());
  await pulsar(opcion(t('editor.heal'), t('editor.textureOnly')));
  await arrastrar([40, 60], [80, 60], mesa());
  expect((await pasosGuardados()).map((p) => p.params)).toEqual([
    { dx: 0.4, dy: 0.4 },
    { dx: 0.4, dy: 0.4, solotextura: 1 },
  ]);
});

test('licuar: congelar, toda la malla y cuánta queda', async () => {
  await editor();
  await tecla('w');
  await pulsar(t('editor.liquify'));
  await arrastrar(...TRAZO, mesa());
  await elegirEn(t('editor.mode'), '9', deLaHerramienta(t('editor.liquify')));
  await arrastrar([200, 150], [240, 150], mesa());
  await pulsar(t('editor.freezeInvert'));
  const modos = (pasos: Paso[]) => pasos.map((p) => p.params!.modo);
  expect(modos(await pasosGuardados())).toEqual([0, 9, 14]);
  await deslizar('herramienta-malla', 0.5);
  await deslizar('herramienta-malla', 1.5);
  const pasos = await pasosGuardados();
  expect(modos(pasos)).toEqual([0, 9, 14, 12]);
  expect(pasos[3]!.params!.malla).toBe(1.5);
  // La malla se ve: se la da el núcleo con todos los pasos que la hacen.
  motor.contesta = {
    'photos.malla': { ancho: 2, alto: 2, puntos: new Uint8Array(32), hielo: new Uint8Array(4) },
  };
  await pulsar(t('editor.meshShow'));
  await calma(30);
  expect(document.querySelector('[data-malla="puesta"]')).not.toBeNull();
  const pedida = motor.pedidos.findLast((p) => p.operation === 'photos.malla')!;
  const suya = JSON.parse(new TextDecoder().decode(pedida.receta as Uint8Array)) as Receta;
  expect(modos(suya.pasos)).toEqual([0, 9, 14, 12]);
});

test('una malla se guarda en un fichero y se pone en otra foto', async () => {
  await editor([
    { tipo: 'exposicion', params: { valor: 0.2 } },
    { tipo: 'licuar', params: { modo: 13, fuerza: 1 } },
  ]);
  const baja = spyOn(descarga, 'descargarBlob').mockImplementation(() => undefined);
  await pulsar(t('editor.liquify'));
  await pulsar(t('editor.meshSave'));
  const [fichero] = baja.mock.calls[0]!;
  baja.mockRestore();
  const poner = async (texto: string) => {
    const campo = document.querySelector<HTMLInputElement>('input[type="file"][accept=".json"]')!;
    Object.defineProperty(campo, 'files', { configurable: true, value: [new Blob([texto])] });
    void act(() => void campo.dispatchEvent(new Event('change', { bubbles: true })));
    await calma(30);
  };
  await poner(await fichero.text());
  expect((await pasosGuardados()).map((p) => p.params!.modo ?? p.tipo)).toEqual([
    'exposicion',
    13,
    13,
  ]);
  await poner('{"version":1,"pasos":[{"tipo":"exposicion","params":{"valor":1}}]}');
  expect(enPantalla()).toContain(t('editor.meshBad'));
  expect(await pasosGuardados()).toHaveLength(3);
});

test('en su propia capa, el retoque se junta y no toca la foto', async () => {
  await editor();
  await tecla('d');
  await pulsar(t('editor.ownLayer'));
  await arrastrar(...TRAZO, mesa());
  await arrastrar([40, 60], [80, 60], mesa());
  await deslizar('herramienta-fuerza', 0.5);
  await arrastrar([40, 90], [80, 90], mesa());
  const pasos = await pasosGuardados();
  expect(pasos.map((p) => p.tipo)).toEqual(['retoque']);
  expect(trazos(pasos[0]!.pasos!)).toEqual([
    ['dedo', 2],
    ['dedo', 1],
  ]);
});

test('lo seleccionado recorta el retoque que se sale', async () => {
  await editor();
  await tecla('m');
  await arrastrar([40, 30], [200, 150], mesa());
  await tecla('d');
  await arrastrar([160, 90], [280, 90], mesa());
  const [paso] = await pasosGuardados();
  const { tipo, partes } = paso!.mascara!;
  expect(tipo).toBe('compuesta');
  expect(partes!.map((k) => [k.tipo, k.op, k.trazos![0]!.radio > 0])).toEqual([
    ['pincel', undefined, true],
    ['pincel', 'cortar', false],
  ]);
  // El siguiente va con él: la selección es la misma.
  await arrastrar([160, 100], [280, 100], mesa());
  const pasos = await pasosGuardados();
  expect(pasos).toHaveLength(1);
  expect(pasos[0]!.mascara!.partes![0]!.trazos).toHaveLength(2);
});

test('lo seleccionado se copia a una capa, se corta o se rellena su hueco', async () => {
  await editor();
  await tecla('j', { ctrlKey: true });
  expect(await pasosGuardados()).toEqual([]);
  await tecla('m');
  await arrastrar([40, 30], [200, 150], mesa());
  await tecla('j', { ctrlKey: true });
  await tecla('m');
  await tecla('J', { ctrlKey: true, shiftKey: true });
  const pasos = await pasosGuardados();
  expect(pasos.map((p) => [p.tipo, p.params!.hueco, p.params!.x, p.params!.ancho])).toEqual([
    ['copia', 0, 0.5, 1],
    ['copia', 2, 0.5, 1],
  ]);
  expect(pasos[0]!.mascara!.trazos![0]!.puntos).toEqual([0.1, 0.1, 0.5, 0.1, 0.5, 0.5, 0.1, 0.5]);
  await pulsar(t('editor.tabSelection'));
  await pulsar(t('editor.contentFill'));
  const ultimo = (await pasosGuardados()).at(-1)!;
  expect(ultimo).toEqual({ tipo: 'rellenar', mascara: pasos[0]!.mascara! });
});

test('lo seleccionado, al portapapeles', async () => {
  const escritas: unknown[] = [];
  let deja = false;
  const antes = { portapapeles: navigator.clipboard, elemento: globalThis.ClipboardItem };
  Object.defineProperty(navigator, 'clipboard', {
    configurable: true,
    value: {
      write: async ([que]: { hoja: Record<string, Promise<Blob>> }[]) => {
        const hoja = await que!.hoja['image/png'];
        if (!deja) throw new Error('sin permiso');
        escritas.push(hoja);
      },
    },
  });
  Object.assign(globalThis, {
    ClipboardItem: class {
      constructor(readonly hoja: object) {}
    },
  });
  const { toBlob } = HTMLCanvasElement.prototype;
  HTMLCanvasElement.prototype.toBlob = (al) => al(new Blob(['png']));
  try {
    await editor();
    // Sin nada seleccionado, copiar es del navegador.
    expect((await tecla('c', { ctrlKey: true })).defaultPrevented).toBe(false);
    await tecla('m');
    await arrastrar([40, 30], [200, 150], mesa());
    await tecla('c', { ctrlKey: true });
    await calma(30);
    expect(enPantalla()).toContain(t('editor.selNotCopied'));
    deja = true;
    await tecla('c', { ctrlKey: true });
    await calma(30);
    expect(enPantalla()).toContain(t('editor.selCopied'));
    expect(escritas).toHaveLength(1);
  } finally {
    HTMLCanvasElement.prototype.toBlob = toBlob;
    Object.defineProperty(navigator, 'clipboard', {
      configurable: true,
      value: antes.portapapeles,
    });
    Object.assign(globalThis, { ClipboardItem: antes.elemento });
  }
});

test('sin nada seleccionado, Ctrl+J repite la capa', async () => {
  await editor([{ tipo: 'exposicion', params: { valor: 0.3, opacidad: 0.9 } }]);
  await pulsar(t('editor.tabLayers'));
  await pulsar(t('editor.exposure'));
  await tecla('j', { ctrlKey: true });
  expect((await pasosGuardados()).map((p) => p.params!.valor)).toEqual([0.3, 0.3]);
});

test('aclarar solo las sombras, con su color', async () => {
  await editor();
  await tecla('n');
  await elegirEn(t('editor.toneRange'), '1');
  await arrastrar(...TRAZO, mesa());
  await pulsar(t('editor.brushNew'));
  await pulsar(t('editor.brushBurn'));
  await elegirEn(t('editor.toneRange'), '3');
  await pulsar(t('editor.keepColor'));
  await arrastrar([40, 60], [80, 60], mesa());
  const pasos = await pasosGuardados();
  expect(pasos.map((p) => [p.tipo, p.params!.rango, p.params!.conserva ?? 0])).toEqual([
    ['tonos', 0, 1],
    ['tonos', 2, 0],
  ]);
  expect(pasos[0]!.params!.valor).toBeGreaterThan(0);
  expect(pasos[1]!.params!.valor).toBeLessThan(0);
});

test('si el núcleo no llega, se dice y se ve lo que sabe esta página', async () => {
  motor.falla = 'photos.retocar';
  await editor();
  await tecla('d');
  await arrastrar(...TRAZO, mesa());
  await calma(30);
  expect(enPantalla()).toContain(t('editor.engineFailed'));
  expect(await pasosGuardados()).toHaveLength(1);
});
