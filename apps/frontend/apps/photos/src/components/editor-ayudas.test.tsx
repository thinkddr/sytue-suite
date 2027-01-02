/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las reglas, las guías, la cuadrícula, el imán y medir, con el puntero y con el teclado. Las cuentas
 * tienen sus casos en `apps/nucleo/photos/ayudas`; aquí, que cada gesto las use y deje lo que tiene que
 * dejar. La foto mide 400 × 300, y en la mesa ocupa lo mismo.
 *
 * VISTAS EN ROJO (2026-12-29) quitando, de uno en uno, lo que cada gesto hace.
 */
import { expect, test } from 'bun:test';
import { ToastProvider } from '@sytue/ui';
import { capaNueva } from '../editor/catalogo.js';
import { camino } from '../editor/pintura.js';
import { motorDePrueba } from '../editor/motorDePrueba.js';
import type { Ayudas } from '../editor/ayudas.js';
import type { Paso, Receta } from '../editor/receta.js';
import { leerAyudas } from '../lib/ayudas.js';
import { Editor } from './Editor.js';
import {
  arrastrar,
  cajaDeForma,
  calma,
  deslizar,
  elegirEn,
  enPantalla,
  escribir,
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

const { servicio, montar } = pantallaDePrueba();
lienzoDePrueba();
const motor = motorDePrueba();

const CLAVE = 'sytue.fotos.ayudas.u1';
const prefs = () => leerAyudas(localStorage.getItem(CLAVE));
/** Lo que esta persona ya tenía puesto. */
const conPrefs = (p: { ver?: object; unidad?: string; iman?: object }) =>
  localStorage.setItem(CLAVE, JSON.stringify(p));

const editor = async (pasos: readonly Paso[] = [], ayudas?: Ayudas) => {
  servicio.contesta = (_, ruta) => {
    if (ruta.endsWith('/recipe')) {
      return {
        recipe: { version: 1, pasos, ...(ayudas ? { ayudas } : {}) },
        fingerprint: 'h',
      };
    }
    if (ruta.endsWith('/assets/f1')) return foto('f1');
    return {};
  };
  await montar(
    <ToastProvider>
      <Editor locale="es" id="f1" persona="u1" />
    </ToastProvider>,
  );
  await calma(30);
  return mesa();
};
const guardada = async (): Promise<Receta> => {
  await pulsar(t('editor.save'));
  return (servicio.pedidos.findLast((p) => p.metodo === 'PUT')!.cuerpo as { recipe: Receta })
    .recipe;
};
const forma = (x: number, y: number, ancho: number, alto: number, mas: Partial<Paso> = {}): Paso =>
  ({ ...capaNueva('forma', { params: { x, y, ancho, alto } }), ...mas }) as Paso;
/** Las dos reglas: la de arriba y la de al lado. */
const regla = (cual: 0 | 1) =>
  document.querySelectorAll<HTMLElement>('.cursor-row-resize.w-full, .cursor-col-resize.h-full')[
    cual
  ]!;
const guias = () =>
  [...document.querySelectorAll('button')]
    .map((x) => x.getAttribute('aria-label') ?? '')
    .filter((x) => /^Guía (vertical|horizontal):/.test(x));
const menu = async (que: Parameters<typeof t>[0]) => {
  await pulsar(t('editor.aids'));
  await pulsar(
    [...document.querySelectorAll<HTMLElement>('[role^="menuitem"]')].find(
      (x) => x.textContent === t(que),
    ),
  );
};
const campo = (rotulo: string, dentro: ParentNode = document) => {
  const l = [...dentro.querySelectorAll('label')].findLast((x) => x.textContent === rotulo);
  return document.getElementById(l?.htmlFor ?? '') as HTMLInputElement | null;
};
/** Dibuja una forma hasta ese sitio, y dice dónde queda su esquina, en píxeles de la foto. */
const dibujada = async (
  hasta: readonly [number, number],
  donde: HTMLElement,
  desde: readonly [number, number] = [200, 150],
) => {
  await tecla('u');
  await arrastrar(desde, hasta, donde);
  const { x, y, ancho, alto } = cajaDeForma((await guardada()).pasos.at(-1)!.params);
  return [(x + ancho) * 400, (y + alto) * 300].map((v) => Math.round(v * 100) / 100);
};
/** Elige una capa de la lista, contando desde la de más arriba. */
const elegirCapa = async (n: number) => {
  const capa = document.querySelectorAll('[data-capa] button[aria-pressed]')[n] as HTMLElement;
  if (capa.getAttribute('aria-pressed') === 'false') await pulsar(capa);
  mesa();
};
/** El marco que rodea a la capa elegida, que la mueve. */
const delMarco = () => document.querySelector<HTMLElement>('.border-dashed, .outline-dashed')!;

test('de una regla sale una guía, que se lleva, se copia y se quita', async () => {
  const foto = await editor();
  expect(guias()).toEqual([]);
  await menu('editor.rulers');
  expect(prefs().ver.reglas).toBe(true);
  await arrastrar([200, 5], [200, 90], regla(0));
  await arrastrar([5, 100], [100, 100], regla(1));
  expect(guias()).toEqual(['Guía vertical: 100 px', 'Guía horizontal: 90 px']);
  // Fuera de la foto no se pone, y la que se saca se quita.
  await arrastrar([5, 100], [-30, 100], regla(1));
  expect(guias()).toHaveLength(2);
  await pulsar(t('editor.undo'));
  expect(guias()).toEqual(['Guía horizontal: 90 px']);
  await pulsar(t('editor.redo'));
  const vertical = () => mando(/^Guía vertical/);
  await arrastrar([100, 50], [160, 50], vertical());
  expect(guias()[0]).toBe('Guía vertical: 160 px');
  await arrastrar([160, 50], [260, 50], vertical(), undefined, [{ ctrlKey: true }]);
  expect(guias().slice(0, 2)).toEqual(['Guía vertical: 160 px', 'Guía vertical: 260 px']);
  // Al lado de otra no se pega a ella, y con el otro botón no se coge.
  let cuantas = 0;
  await arrastrar([260, 50], [163, 148], vertical(), () => {
    cuantas = document.querySelectorAll('path[stroke="#22c55e"], path[stroke="#ef4444"]').length;
  });
  expect(cuantas).toBe(0); // que el puntero esté a media altura no cuenta para una vertical
  await arrastrar([163, 50], [200, 50], vertical(), undefined, [
    { pointerType: 'mouse', button: 2 },
  ]);
  expect(guias()[1]).toBe('Guía vertical: 163 px');
  await arrastrar([163, 50], [500, 50], vertical());
  expect(guias()).toEqual(['Guía vertical: 160 px', 'Guía horizontal: 90 px']);
  await arrastrar([160, 50], [160, 50], vertical(), undefined, [{ altKey: true }]);
  expect(guias()).toEqual(['Guía horizontal: 90 px']);
  // Cada gesto se deshace de una vez.
  await pulsar(t('editor.undo'));
  expect(guias()).toHaveLength(2);
  // Con Mayús cae en una marca de la regla, que aquí van de diez en diez.
  await arrastrar([160, 50], [133, 50], vertical(), undefined, [{}, { shiftKey: true }]);
  expect(guias()[0]).toBe('Guía vertical: 130 px');
  await tecla('ArrowRight', { shiftKey: true }, vertical());
  await tecla('ArrowLeft', {}, vertical());
  expect(guias()[0]).toBe('Guía vertical: 139 px');
  expect((await guardada()).ayudas).toEqual({ verticales: [0.3475], horizontales: [0.3] });
  await tecla('Delete', {}, vertical());
  expect(guias()).toEqual(['Guía horizontal: 90 px']);
  expect(foto).toBeDefined();
});

test('no caben más de cien guías, y las que quedan fuera de la foto no se ven', async () => {
  await editor([], { verticales: [...Array.from({ length: 99 }, () => 0.5), 1.2] });
  await menu('editor.rulers');
  expect(guias()).toHaveLength(99);
  await arrastrar([5, 100], [100, 100], regla(1));
  expect(guias()).toHaveLength(99);
  expect((mando(t('editor.save')) as HTMLButtonElement).disabled).toBe(true);
  await arrastrar([200, 5], [200, 90], regla(0));
  expect(guias().at(-1)).toBe('Guía horizontal: 90 px');
});

test('el cero de las reglas se lleva desde la esquina, y lo demás se cuenta desde él', async () => {
  // La cuadrícula automática sale del cero: con ella a la vista, a la suya no se pega.
  conPrefs({ ver: { cuadricula: true } });
  await editor([], { verticales: [0.5] });
  await menu('editor.rulers');
  const esquina = mando(t('editor.rulerOrigin'));
  await arrastrar([10, 10], [104, 63], esquina);
  expect(guias()).toEqual(['Guía vertical: 96 px']);
  expect((await guardada()).ayudas!.params).toEqual({ origenx: 0.26, origeny: 0.21 });
  await arrastrar([200, 50], [137, 50], mando(/^Guía vertical/), undefined, [
    {},
    { shiftKey: true },
  ]);
  expect(guias()).toEqual(['Guía vertical: 30 px']);
  esquina.dispatchEvent(new MouseEvent('dblclick', { bubbles: true }));
  await calma();
  expect(guias()).toEqual(['Guía vertical: 134 px']);
  expect((await guardada()).ayudas).toEqual({ verticales: [0.335] });
});

test('las guías se bloquean, se esconden y se quitan todas desde su panel', async () => {
  await editor([], { verticales: [0.25, 0.5], horizontales: [0.5] });
  await menu('editor.aidsOptions');
  const grupo = () =>
    document.querySelector(`[role="group"][aria-label="${t('editor.guideVertical')}"]`)!;
  await escribir(campo('Guía vertical 2', grupo()), '300');
  await pulsar(grupo().querySelector<HTMLElement>(`[aria-label="${t('editor.guideAdd')}"]`));
  expect(guias()).toEqual([
    'Guía vertical: 100 px',
    'Guía vertical: 300 px',
    'Guía vertical: 200 px',
    'Guía horizontal: 150 px',
  ]);
  await pulsar(t('editor.guidesLock'));
  expect(guias()).toEqual([]);
  await pulsar(t('editor.guidesLock'));
  await tecla(';', { ctrlKey: true });
  expect(guias()).toEqual([]);
  expect(prefs().ver.guias).toBe(false);
  await tecla(';', { ctrlKey: true });
  await pulsar(t('editor.guidesClear'));
  expect(guias()).toEqual([]);
  // Con la herramienta puesta no se cogen: taparían lo que se pinta debajo.
  await pulsar(t('editor.undo'));
  expect(guias()).toHaveLength(4);
  await tecla('b');
  expect(guias()).toEqual([]);
  expect(hayMando(t('viewer.close'))).toBe(false);
});

test('columnas, márgenes y cuadrícula se escriben en la unidad de las reglas', async () => {
  await editor();
  await menu('editor.aidsOptions');
  await escribir(campo(t('editor.marginLeft')), '40');
  campo(t('editor.marginLeft'))!.dispatchEvent(new Event('blur'));
  await elegirEn(t('editor.unit'), '%');
  expect(prefs().unidad).toBe('%');
  expect(campo(t('editor.marginLeft'))!.value).toBe('10');
  await escribir(campo(t('editor.marginTop')), '20');
  await deslizar('ayudas-columnas', 3);
  await pulsar(t('editor.columnsFill'));
  await pulsar(t('editor.gridIsometric'));
  await deslizar('ayudas-angulo1', 20);
  const { params } = (await guardada()).ayudas!;
  expect(params).toEqual({
    izquierda: 0.1,
    // Una distancia va en partes del lado largo, aunque se escriba en las del suyo.
    arriba: 0.15,
    columnas: 3,
    relleno: 1,
    rejilla: 4,
    cada1: 0.05,
    angulo1: 20,
    angulo2: 150,
    angulo3: -90,
  });
  const dibujo = () => document.querySelectorAll('svg[viewBox="0 0 400 300"] path').length;
  const antes = dibujo();
  await tecla("'", { ctrlKey: true });
  expect(dibujo()).toBe(antes + 2);
  await elegirEn(t('editor.mode'), '0');
  expect((await guardada()).ayudas!.params!.rejilla).toBeUndefined();
});

test('una forma se dibuja pegada a las guías, y con Alt por donde vaya la mano', async () => {
  const foto = await editor([], { verticales: [0.25, 0.75], horizontales: [0.2, 0.8] });
  await tecla('u');
  let pegada = 0;
  await arrastrar([97, 64], [304, 236], foto, () => {
    pegada = document.querySelectorAll('path[stroke="#22c55e"], path[stroke="#ef4444"]').length;
  });
  expect(pegada).toBe(2);
  expect(document.querySelectorAll('path[stroke="#22c55e"]')).toHaveLength(0);
  const caja = async (i: number) => cajaDeForma((await guardada()).pasos[i]!.params);
  expect(await caja(0)).toEqual({ x: 0.25, y: 0.2, ancho: 0.5, alto: 0.6 });
  // Al pulsar Alt a medio camino, deja de enseñarse a qué se pegaba.
  puntero('pointerdown', 97, 63, foto, { altKey: true });
  puntero('pointermove', 304, 236, foto);
  expect(document.querySelectorAll('path[stroke="#22c55e"]')).toHaveLength(1);
  puntero('pointermove', 304, 237, foto, { altKey: true });
  expect(document.querySelectorAll('path[stroke="#22c55e"]')).toHaveLength(0);
  puntero('pointerup', 304, 237, foto, { altKey: true });
  await calma();
  expect(await caja(1)).toMatchObject({ x: 0.2425, y: 0.21, ancho: 0.5175 });
  // A sí misma no se pega, que va creciendo.
  puntero('pointerdown', 130, 100, foto);
  puntero('pointermove', 230, 180, foto);
  await calma();
  puntero('pointermove', 233, 183, foto);
  puntero('pointerup', 233, 183, foto);
  await calma();
  expect(await caja(2)).toMatchObject({ ancho: 0.2575, alto: 0.276667 });
  await tecla(';');
  expect(prefs().iman.si).toBe(false);
  await arrastrar([97, 63], [304, 237], foto);
  expect(await caja(3)).toMatchObject({ x: 0.2425, y: 0.21 });
});

test('lo que no se ve no atrae', async () => {
  // Cada una pone algo a 225 píxeles de arriba, y la forma acaba a 222.
  const puestas: Record<string, Ayudas> = {
    guias: { horizontales: [0.75] },
    columnas: { params: { filas: 4 } },
    margenes: { params: { abajo: 0.1875 } },
    cuadricula: { params: { rejilla: 1, cada1: 0.1875, partes1: 1 } },
  };
  for (const [que, ayudas] of Object.entries(puestas)) {
    for (const ver of [true, false]) {
      conPrefs({ ver: { [que]: ver } });
      const foto = await editor([], ayudas);
      expect([que, ver, await dibujada([250, 222], foto)]).toEqual([
        que,
        ver,
        [250, ver ? 225 : 222],
      ]);
    }
  }
});

test('el imán se nota a los mismos píxeles de la pantalla, y puede dejarlo todo en enteros', async () => {
  const alDoble = async (iman: object, pasos?: readonly Paso[]) => {
    conPrefs({ iman });
    const foto = await editor(pasos, { verticales: [0.75] });
    foto.getBoundingClientRect = () => new DOMRect(0, 0, 800, 600);
    return foto;
  };
  // A cinco de la foto, que son diez de la pantalla, aún no llega; a tres, sí.
  expect(await dibujada([590, 401], await alDoble({}), [400, 300])).toEqual([295, 200.5]);
  expect(await dibujada([594, 401], await alDoble({}), [400, 300])).toEqual([300, 200.5]);
  const enteros = await alDoble({ pixeles: true });
  expect(await dibujada([501, 401], enteros, [400, 300])).toEqual([251, 201]);
  // Una que está entre dos píxeles cae en uno, o anda de uno en uno.
  for (const [mas, x] of [
    [false, 0.125],
    [true, 0.126],
  ] as const) {
    await alDoble({ pixeles: true, enteros: mas }, [forma(0.101, 0.1, 0.2, 0.2)]);
    await tecla('ArrowRight', {}, document.querySelector('[role="tab"]')!);
    await elegirCapa(0);
    mesa().getBoundingClientRect = () => new DOMRect(0, 0, 800, 600);
    await arrastrar([160, 120], [180, 120], delMarco());
    expect((await guardada()).pasos[0]!.params!.x).toBeCloseTo(x, 6);
  }
});

test('de frente no están las guías de la foto', async () => {
  conPrefs({ ver: { reglas: true, cuadricula: true } });
  await editor([capaNueva('proyeccion')], { verticales: [0.5] });
  await tecla('ArrowRight', {}, document.querySelector('[role="tab"]')!);
  await elegirCapa(0);
  const lineas = () => document.querySelectorAll('svg[viewBox="0 0 400 300"] path').length;
  expect([guias().length, lineas() > 0, !!regla(0)]).toEqual([1, true, true]);
  await pulsar(t('editor.editFlat'));
  expect([guias().length, lineas() > 0, !!regla(0)]).toEqual([0, false, false]);
  await tecla(';', { ctrlKey: true });
  await pulsar(t('editor.aids'));
  expect(hayMando(t('editor.aidsOptions'))).toBe(false);
  expect(hayMando(t('editor.snapOptions'))).toBe(true);
  expect(prefs().ver.guias).toBe(true);
});

test('a las últimas que se han tocado, y enseñando a cuáles', async () => {
  conPrefs({ iman: { candidatas: 'recientes', cuantas: 1, ensenyar: true, pagina: false } });
  // La de más arriba se mueve; las otras dos empiezan en 240 y en 260.
  await editor([
    forma(0.65, 0.5, 0.25, 0.1),
    forma(0.6, 0.7, 0.25, 0.1),
    forma(0.1, 0.1, 0.2, 0.2),
  ]);
  await tecla('ArrowRight', {}, document.querySelector('[role="tab"]')!);
  const vistas = () => document.querySelectorAll('path[stroke="#a855f7"]').length;
  const mover = async (hasta: number) => {
    await elegirCapa(0);
    let antes = 0;
    await arrastrar([80, 60], [80 + hasta - 120, 62], delMarco(), () => {
      antes = vistas();
    });
    expect([antes, vistas()]).toEqual([1, 0]);
    const { x } = (await guardada()).pasos[2]!.params!;
    await pulsar(t('editor.undo'));
    return Math.round((x! + 0.2) * 4000) / 10;
  };
  await elegirCapa(1);
  expect(await mover(237)).toBe(240);
  expect(await mover(257)).toBe(257);
  await elegirCapa(2);
  expect(await mover(257)).toBe(260);
  expect(await mover(237)).toBe(237);
});

test('al estirar una capa se pega a lo que mide otra', async () => {
  conPrefs({ iman: { huecos: true, cajas: false, pagina: false } });
  await editor([forma(0.5, 0.5, 0.25, 0.2), forma(0.1, 0.1, 0.2, 0.2)]);
  await tecla('ArrowRight', {}, document.querySelector('[role="tab"]')!);
  await elegirCapa(0);
  await arrastrar([120, 90], [137, 90], document.querySelector('span.cursor-move')!);
  expect((await guardada()).pasos[1]!.params!.ancho).toBeCloseTo(0.25, 6);
});

test('una capa se pega a otra, y no a la que se deja fuera', async () => {
  await editor([forma(0.55, 0.5, 0.25, 0.2), forma(0.1, 0.1, 0.2, 0.2)]);
  await tecla('ArrowRight', {}, document.querySelector('[role="tab"]')!);
  await elegirCapa(0);
  // La de arriba acaba en 120, y va a parar cerca de los 220 en los que empieza la otra.
  await arrastrar([80, 60], [177, 62], delMarco());
  expect((await guardada()).pasos[1]!.params).toMatchObject({ x: 0.35 });
  await pulsar(t('editor.undo'));
  const deLaOtra = [...document.querySelectorAll<HTMLElement>('[data-capa]')][1]!;
  await pulsar(deLaOtra.querySelector<HTMLElement>('[aria-haspopup="menu"]'));
  await pulsar(
    [...document.querySelectorAll<HTMLElement>('[role="menuitemcheckbox"]')].find(
      (x) => x.textContent === t('editor.layerNoSnap'),
    ),
  );
  await arrastrar([80, 60], [177, 62], delMarco());
  const { pasos } = await guardada();
  expect(pasos[0]!.siniman).toBe(true);
  expect(pasos[1]!.params!.x).toBeCloseTo(0.3425, 6);
});

test('cada asa se pega, y el marco del recorte también', async () => {
  const malla = capaNueva('malla');
  await editor([malla, forma(0.1, 0.1, 0.4, 0.4)], { verticales: [0.25], horizontales: [0.75] });
  await tecla('ArrowRight', {}, document.querySelector('[role="tab"]')!);
  await elegirCapa(0);
  const asa = () => document.querySelector<HTMLElement>('span.cursor-move')!;
  await arrastrar([200, 150], [97, 222], asa());
  expect((await guardada()).pasos[1]!.params).toMatchObject({ ancho: 0.15, alto: 0.65 });
  // A su propio borde no se pega.
  await arrastrar([100, 225], [133, 200], asa());
  await arrastrar([133, 200], [136, 200], asa());
  expect((await guardada()).pasos[1]!.params!.ancho).toBeCloseTo(0.24, 6);
  // Una esquina de la malla: lo que anda es hasta la guía, y no hasta el puntero.
  await elegirCapa(1);
  motor.contesta['photos.deformar'] = JSON.stringify(malla);
  const nudo = mando(t('editor.pointN', { n: 1 }));
  await arrastrar([5, 5], [108, 45], nudo);
  const orden = motor.pedidos.findLast((p) => p.operation === 'photos.deformar')!;
  expect(JSON.parse(new TextDecoder().decode(orden.orden as Uint8Array))).toMatchObject({
    dx: 0.25,
    dy: 0.133333,
  });
  await tecla('Escape');
  await elegirCapa(0);

  await pulsar(t('editor.crop'));
  const marco = () => {
    const { left, top, width, height } = document.querySelector<HTMLElement>(
      `[role="group"][aria-label="${t('editor.cropFrame')}"]`,
    )!.style;
    return [left, top, width, height].map((v) => Math.round(parseFloat(v) * 10) / 10);
  };
  const esquina = (que: string) => document.querySelector(`[data-asa="${que}"]`)!;
  await arrastrar([400, 300], [350, 222], esquina('se'));
  expect(marco()).toEqual([0, 0, 87.5, 75]);
  // Un lado solo cuenta en su eje: que esté a la altura de algo no lo mueve.
  await arrastrar([0, 100], [97, 100], esquina('o'));
  expect(marco()).toEqual([25, 0, 62.5, 75]);
  let cuantas = 0;
  const contar = () => {
    cuantas = document.querySelectorAll('path[stroke="#22c55e"], path[stroke="#ef4444"]').length;
  };
  await arrastrar([350, 100], [380, 148], esquina('e'), contar);
  expect(marco()).toEqual([25, 0, 70, 75]);
  expect(cuantas).toBe(0);
  await arrastrar([200, 0], [200, 78], esquina('n'));
  expect(marco()).toEqual([25, 26, 70, 49]);
  // Llevado entero, por cualquiera de sus lados.
  const cuerpo = document.querySelector<HTMLElement>(
    `[role="group"][aria-label="${t('editor.cropFrame')}"]`,
  )!;
  await arrastrar([200, 100], [105, 100], cuerpo);
  expect(marco()).toEqual([0, 26, 70, 49]);
  await arrastrar([200, 100], [317, 100], cuerpo);
  expect(marco()).toEqual([30, 26, 70, 49]);
  // Mientras se recorta, las guías no se cogen ni se dice lo que se separa una capa de otra.
  expect(guias()).toEqual([]);
  puntero('pointermove', 380, 20, mesa(), { altKey: true });
  await calma();
  expect(document.querySelectorAll('path[stroke-width="1.5"]')).toHaveLength(0);
  // Uno nuevo también, desde donde se empieza y hasta donde se acaba.
  await arrastrar([97, 20], [240, 58], mesa());
  expect(marco()).toEqual([25, 6.7, 35, 12.7]);
  // Con la forma fijada, por su diagonal.
  await tecla('Escape');
  await pulsar(t('editor.crop'));
  await pulsar('4:3');
  expect(marco()).toEqual([0, 0, 100, 100]);
  // A la guía le falta un poco, y manda la que se pega: el otro lado va con ella.
  await arrastrar([400, 300], [297, 240], esquina('se'));
  expect(marco()).toEqual([0, 0, 75, 75]);
  await arrastrar([300, 225], [103, 90], esquina('se'));
  expect(marco()).toEqual([0, 0, 25, 25]);
});

test('lo que se pinta solo se pega si se pide', async () => {
  for (const [iman, x] of [
    [{}, 0.2425],
    [{ trazos: true }, 0.25],
    [{ trazos: true, si: false }, 0.2425],
  ] as const) {
    conPrefs({ iman });
    const foto = await editor([], { verticales: [0.25] });
    await tecla('b');
    await arrastrar([97, 50], [97, 90], foto);
    const por = camino((await guardada()).pasos[0]!.trazos![0]!);
    expect(por[0]).toBeCloseTo(x, 4);
    expect(por.at(-2)).toBeCloseTo(x, 4);
  }
});

test('un marco de selección se pega, y con Alt a medio camino, no', async () => {
  const foto = await editor([], { verticales: [0.1, 0.75], horizontales: [0.1, 0.75] });
  const marcado = async (alPulsar: PointerEventInit, alMover: PointerEventInit) => {
    await tecla('m');
    await arrastrar([43, 33], [303, 222], foto, undefined, [alPulsar, alMover]);
    await tecla('j', { ctrlKey: true });
    const m = (await guardada()).pasos.at(-1)!.mascara!;
    return (m.partes?.[0] ?? m).trazos![0]!.puntos!.slice(0, 6);
  };
  const pegado = [0.1, 0.1, 0.75, 0.1, 0.75, 0.75];
  expect(await marcado({}, {})).toEqual(pegado);
  // Alt desde el principio es quitar de lo que hay; a medio camino, hacerlo desde el centro.
  await tecla('a', { ctrlKey: true });
  expect(await marcado({ altKey: true }, { altKey: true })).toEqual(pegado);
  await tecla('d', { ctrlKey: true });
  expect(await marcado({}, { altKey: true })).toEqual([
    -0.5575, -0.54, 0.7575, -0.54, 0.7575, 0.74,
  ]);
});

test('lo copiado de la foto se pega por lo que se ve de ello, y no por la foto entera', async () => {
  const copiado = capaNueva('copia', {
    params: { x: 0.5, y: 0.5, ancho: 1, estirar: 1, angulo: 0, inclinar: 0, hueco: 0 },
    mascara: {
      tipo: 'pincel',
      trazos: [{ radio: 0, dureza: 1, puntos: [0, 0, 0.6, 0, 0.6, 1, 0, 1] }],
    },
  });
  await editor([copiado], { verticales: [0.75] });
  await tecla('ArrowRight', {}, document.querySelector('[role="tab"]')!);
  await elegirCapa(0);
  await calma(40);
  // El lienzo de las pruebas dice que se ven los dos primeros tercios de la foto.
  await arrastrar([100, 90], [131, 90], delMarco());
  expect((await guardada()).pasos[0]!.params!.x).toBeCloseTo(0.5 + 100 / 3 / 400, 6);
  // Y el asa de un lado, sin salirse de su recta.
  await pulsar(t('editor.undo'));
  await arrastrar([266, 150], [297, 160], document.querySelectorAll('span.cursor-move')[3]!);
  const { x, y, ancho } = (await guardada()).pasos[0]!.params!;
  expect(x! - ancho! / 2 + (ancho! * 2) / 3).toBeCloseTo(0.75, 4);
  expect([y, ancho! > 1]).toEqual([0.5, true]);
  // La de girar no se pega: 3 píxeles más allá está la guía.
  await pulsar(t('editor.undo'));
  await arrastrar([133, 0], [297, 100], document.querySelectorAll('span.cursor-move')[9]!);
  expect((await guardada()).pasos[0]!.params!.angulo).toBeCloseTo(
    (Math.atan2(100 - 150, 297 - 400 / 3) * 180) / Math.PI + 90,
    1,
  );
});

test('lo seleccionado no se pega a sí mismo', async () => {
  // Lo que contesta el núcleo que coge: hasta los 240 píxeles.
  const pixeles = Uint8Array.from({ length: 40 * 30 }, (_, i) => (i % 40 < 24 ? 255 : 0));
  motor.contesta['photos.cobertura'] = { pixeles, ancho: 40, alto: 30 };
  const foto = await editor();
  await menu('editor.snapOptions');
  await pulsar(t('editor.snapSelection'));
  await pulsar(t('viewer.close'));
  await tecla('m');
  await arrastrar([40, 30], [240, 150], foto);
  await pulsar(t('editor.selMove'));
  await pulsar(t('editor.selHandles'));
  const asa = () => document.querySelectorAll<HTMLElement>('span.cursor-move')[3]!;
  const ancho = () => (document.getElementById('seleccion-sitio-ancho') as HTMLInputElement).value;
  await arrastrar([400, 150], [380, 150], asa());
  expect(ancho()).toBe('0.95');
  await calma(40);
  await arrastrar([380, 150], [243, 150], asa());
  expect(ancho()).toBe('0.6075');
  // Por su centro va entera: lo que llega al borde es su lado.
  await calma(40);
  const centro = document.querySelectorAll<HTMLElement>('span.cursor-move')[8]!;
  const x = () => (document.getElementById('seleccion-sitio-x') as HTMLInputElement).value;
  const antes = Number(x()) * 400;
  await arrastrar([antes, 150], [antes + 400 - 243 - 3, 150], centro);
  expect(Number(x()) * 400 - antes).toBeCloseTo(400 - 243, 1);
});

test('a qué se pega es de cada persona, y se guarda con un nombre', async () => {
  await editor();
  await menu('editor.snapOptions');
  await pulsar(t('editor.snapSetInterface'));
  expect(prefs().iman).toMatchObject({ pixeles: true, enteros: true, margenes: false });
  await deslizar('iman-alcance', 12);
  await elegirEn(t('editor.snapFrom'), 'recientes');
  await deslizar('iman-cuantas', 3);
  await pulsar(t('editor.snapSave'));
  await responder(' Mío ', t('editor.save'));
  expect(prefs().propios).toEqual([{ nombre: 'Mío', iman: prefs().iman }]);
  expect(prefs().iman).toMatchObject({ alcance: 12, candidatas: 'recientes', cuantas: 3 });
  await pulsar(t('editor.snapSetObjects'));
  expect(prefs().iman.huecos).toBe(true);
  await pulsar('Mío');
  expect(prefs().iman).toEqual(prefs().propios[0]!.iman);
  await pulsar(t('editor.snapRemove', { name: 'Mío' }));
  expect(prefs().propios).toEqual([]);
  // Nada de esto es de la foto.
  expect((mando(t('editor.save')) as HTMLButtonElement).disabled).toBe(true);
  await pulsar(t('viewer.close'));
  expect(enPantalla()).toContain(t('editor.filters'));
});

test('medir de un punto a otro, y decir cuánto es de verdad', async () => {
  const foto = await editor();
  await tecla('f');
  await arrastrar([40, 100], [340, 140], foto, undefined, [{}, { shiftKey: true }]);
  expect(enPantalla()).toContain(`${t('editor.distance')}300 px`);
  // Lo que ha ido lejos ya no es un toque, aunque vuelva.
  puntero('pointerdown', 100, 100, foto);
  puntero('pointermove', 200, 100, foto);
  puntero('pointermove', 104, 103, foto);
  puntero('pointerup', 104, 103, foto);
  await calma();
  puntero('pointermove', 300, 300, foto);
  await calma();
  expect(enPantalla()).toContain(`${t('editor.distance')}5 px`);
  // A dos toques, aunque el pulso tiemble, y la línea va detrás del puntero hasta el segundo.
  await arrastrar([100, 100], [103, 101], foto);
  puntero('pointermove', 130, 140, foto);
  await calma();
  expect(enPantalla()).toContain(`${t('editor.distance')}50 px`);
  await tocar([200, 100], foto);
  puntero('pointermove', 300, 200, foto);
  await calma();
  expect(enPantalla()).toContain(`${t('editor.distance')}100 px`);
  await escribir(campo(t('editor.measureReal')), '2.5');
  await pulsar(t('editor.measureApply'));
  expect(prefs().unidad).toBe('real');
  expect(enPantalla()).toContain(`${t('editor.distance')}2,5 m`);
  expect((await guardada()).ayudas!.params).toEqual({ metros: 10, medida: 2 });
  await pulsar(t('editor.measureClear'));
  expect(prefs().unidad).toBe('px');
  expect((await guardada()).ayudas).toBeUndefined();
  await tecla('Escape');
  expect(enPantalla()).not.toContain(`${t('editor.distance')}100 px`);
});

test('lo que ocupa una capa, y con Alt lo que se separa de otra', async () => {
  const foto = await editor([
    forma(0.5, 0.5, 0.25, 0.2),
    forma(0.1, 0.1, 0.2, 0.2),
    forma(0.5, 0.5, 0.5, 0.5, { oculto: true }),
  ]);
  await tecla('f');
  await arrastrar([10, 10], [20, 10], foto);
  expect(enPantalla()).toContain(t('editor.angle'));
  await pulsar(
    [...document.querySelectorAll<HTMLElement>('[role="radio"]')].find(
      (x) => x.textContent === t('editor.measureArea'),
    ),
  );
  await tocar([220, 170], foto);
  expect(enPantalla()).toContain(`${t('editor.measureArea')}6000 px²`);
  expect(enPantalla()).toContain(`${t('editor.measurePerimeter')}320 px`);
  const conMayus = () => arrastrar([60, 50], [60, 50], foto, undefined, [{ shiftKey: true }]);
  await conMayus();
  expect(enPantalla()).toContain(`${t('editor.measureArea')}10.800 px²`);
  await conMayus();
  expect(enPantalla()).toContain(`${t('editor.measureArea')}6000 px²`);
  await tocar([390, 10], foto);
  expect(enPantalla()).not.toContain(t('editor.measurePerimeter'));
  // Al cambiar de herramienta se olvida.
  await tocar([220, 170], foto);
  expect(enPantalla()).toContain(t('editor.measurePerimeter'));
  await tecla('f');
  expect(enPantalla()).not.toContain(t('editor.measurePerimeter'));
  // Escape quita primero lo medido y, sin nada medido, suelta la herramienta.
  const midiendo = () =>
    document.querySelector(`[aria-label="${t('editor.toolMeasure')}"][role="radiogroup"]`) !== null;
  await tecla('Escape');
  expect(midiendo()).toBe(false);
  await tecla('f');
  // La línea de antes no vuelve.
  await pulsar(
    [...document.querySelectorAll<HTMLElement>('[role="radio"]')].find(
      (x) => x.textContent === t('editor.distance'),
    ),
  );
  expect(enPantalla()).not.toContain(t('editor.angle'));
  await arrastrar([10, 10], [20, 10], foto);
  await tecla('Escape');
  expect(midiendo()).toBe(true);
  await tecla('Escape');
  expect(midiendo()).toBe(false);
  await pulsar(document.querySelectorAll<HTMLElement>('[data-capa] button[aria-pressed]')[1]);
  puntero('pointermove', 220, 170, foto, { altKey: true });
  await calma();
  expect(enPantalla()).toContain('80 px');
  expect(enPantalla()).toContain('60 px');
  puntero('pointermove', 390, 10, foto, { altKey: true });
  await calma();
  expect(enPantalla()).toContain('280 px');
  // Encima de ella misma no hay otra: es también hasta los bordes.
  puntero('pointermove', 60, 50, foto, { altKey: true });
  window.dispatchEvent(new KeyboardEvent('keyup', { key: 'a' }));
  await calma();
  expect(enPantalla()).toContain('280 px');
  window.dispatchEvent(new KeyboardEvent('keyup', { key: 'Alt' }));
  await calma();
  expect(enPantalla()).not.toContain('280 px');
  // Eso es de mover: con otra herramienta, Alt es suyo.
  await tecla('b');
  puntero('pointermove', 390, 10, foto, { altKey: true });
  await calma();
  expect(enPantalla()).not.toContain('280 px');
});
