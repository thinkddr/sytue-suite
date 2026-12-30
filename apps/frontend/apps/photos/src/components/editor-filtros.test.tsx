/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los mandos de los filtros que pinta el núcleo de Go: los puntos, las luces y las tramas, los
 * pesos, las fórmulas y las tablas de color. Lo que queda se mira en lo que se guardaría.
 * VISTO EN ROJO (2026-12-28), cada una quitando lo que comprueba.
 */
import { expect, test } from 'bun:test';
import { act } from 'preact/test-utils';
import type { Paso, Receta } from '../editor/receta.js';
import { motorDePrueba } from '../editor/motorDePrueba.js';
import { Editor } from './Editor.js';
import {
  arrastrar,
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
  t,
  tecla,
} from './enPruebas.js';

const { servicio, montar } = pantallaDePrueba();
lienzoDePrueba();
const motor = motorDePrueba();

/** El editor con esas capas y la última elegida. */
const editor = async (...pasos: Paso[]) => {
  servicio.contesta = (_, ruta) => {
    if (ruta.endsWith('/recipe')) return { recipe: { version: 1, pasos }, fingerprint: 'h' };
    if (ruta.endsWith('/assets/f1')) return foto('f1');
    return {};
  };
  await montar(<Editor locale="es" id="f1" persona="u1" />);
  await calma(30);
  await tecla('ArrowRight', {}, document.querySelector('[role="tab"]')!);
  await pulsar(document.querySelector<HTMLElement>('[data-capa] button[aria-pressed]'));
};
const guardada = async (): Promise<Paso[]> => {
  await pulsar(t('editor.save'));
  const { recipe } = servicio.pedidos.findLast((p) => p.metodo === 'PUT')!.cuerpo as {
    recipe: Receta;
  };
  return recipe.pasos;
};
/** El asa que está en ese sitio de la foto, en fracciones. */
const asaEn = (x: number, y: number) =>
  [...document.querySelectorAll<HTMLElement>('.cursor-move')].find(
    (a) =>
      Math.abs(parseFloat(a.style.left) - 100 * x) < 0.01 &&
      Math.abs(parseFloat(a.style.top) - 100 * y) < 0.01,
  )!;
const ondas = () => document.querySelector<HTMLElement>('aside .cursor-crosshair')!;

const LUZ_1 = [0, 0.2, 0.1, 0.5, 0.5, 0.5, 35, 0.6, 1, 1, 1, 1];
const LUZ_2 = [1, 0.8, 0.3, 0.8, 0.6, 0.2, 35, 0.6, 0.4, 0.6, 1, 1];
const luces: Paso = {
  tipo: 'iluminacion',
  params: { difusa: 1, ambiente: 0.3 },
  puntos: [...LUZ_1, ...LUZ_2],
};

test('cada luz es una ficha: se abre, se cambia, se añade y se quita', async () => {
  await editor(luces);
  // La primera viene abierta, y solo una lo está.
  await deslizar('ficha0-11', 2);
  await pulsar(t('editor.lightN', { n: 2 }));
  expect(document.getElementById('ficha0-11')).toBeNull();
  await elegirEn(t('editor.mode'), '2');
  await pulsar(t('editor.lightAdd'));
  await deslizar('ficha2-1', 0.9);
  await pulsar(t('editor.removeNamed', { name: t('editor.lightN', { n: 1 }) }));
  expect((await guardada())[0]!.puntos).toEqual([...LUZ_2.with(0, 2), ...LUZ_1.with(1, 0.9)]);
});

test('la última luz no se quita, y sin tramas la capa no lleva puntos', async () => {
  await editor({ ...luces, puntos: LUZ_1 });
  const quitar = (n: string) => t('editor.removeNamed', { name: n });
  expect(hayMando(quitar(t('editor.lightN', { n: 1 })))).toBe(false);
  await editor({ tipo: 'frecuencias', params: { cantidad: 1 }, puntos: [100, 0, 8] });
  await pulsar(quitar(t('editor.patternN', { n: 1 })));
  expect(await guardada()).toEqual([{ tipo: 'frecuencias', params: { cantidad: 1 } }]);
});

test('arrastrar el asa de una luz en la foto mueve esa, y la abre', async () => {
  await editor(luces);
  mesa();
  // El final de la segunda, en 320, 180 de 400 × 300.
  await arrastrar([320, 180], [200, 240], asaEn(0.8, 0.6));
  expect(document.getElementById('ficha1-3')).not.toBeNull();
  expect((await guardada())[0]!.puntos).toEqual([...LUZ_1, ...LUZ_2.with(3, 0.5).with(4, 0.8)]);
});

test('el centro y los bordes de la profundidad de campo se llevan en la foto', async () => {
  const params = {
    modo: 0,
    radio: 0.02,
    x: 0.5,
    y: 0.5,
    ancho: 0.2,
    alto: 0.1,
    angulo: 0,
    difuminado: 0.3,
  };
  await editor({ tipo: 'profundidad', params });
  mesa();
  await arrastrar([200, 150], [100, 150], asaEn(0.5, 0.5));
  await arrastrar([180, 150], [220, 150], asaEn(0.45, 0.5));
  expect((await guardada())[0]!.params).toEqual({ ...params, x: 0.25, ancho: 0.3 });
});

test('los pesos pasan de tres a cinco y vuelven, con el del centro en el centro', async () => {
  const puntos = [0, -1, 0, -1, 5, -1, 0, -1, 0];
  await editor({ tipo: 'matriz', params: { tamanyo: 0.001, constante: 0 }, puntos });
  const celda = (row: number, column: number) =>
    document.querySelector<HTMLInputElement>(
      `input[aria-label="${t('editor.kernelCell', { row, column })}"]`,
    );
  await pulsar('5 × 5');
  expect(celda(3, 3)!.value).toBe('5');
  expect(celda(1, 1)!.value).toBe('0');
  await pulsar('3 × 3');
  await escribir(celda(1, 3), '2.5');
  await escribir(celda(3, 1), '-1000');
  // A medio escribir no cambia nada.
  await escribir(celda(2, 2), '-');
  expect((await guardada())[0]!.puntos).toEqual([0, -1, 2.5, -1, 5, -1, -100, -1, 0]);
});

test('una fórmula se guarda como se escribe, y se dice dónde está mal', async () => {
  await editor({ tipo: 'ecuaciones', params: { p1: 0 }, texto: 'x = x' });
  expect(document.querySelector('[data-capa]')!.textContent).toContain(t('editor.equations'));
  motor.contesta = { 'photos.formula': { linea: 1, columna: 8 } };
  await escribir(document.querySelector<HTMLInputElement>('aside textarea'), 'x = x +');
  await calma(300);
  const mal = t('editor.formulaBad', { line: 1, column: 8 });
  expect(enPantalla()).toContain(mal);
  motor.contesta = { 'photos.formula': { linea: 0, columna: 0 } };
  await escribir(document.querySelector<HTMLInputElement>('aside textarea'), 'x = x + 0.1');
  await calma(300);
  expect(enPantalla()).not.toContain(mal);
  expect((await guardada())[0]!.texto).toBe('x = x + 0.1');
});

test('la curva de inclinar está de más si es recta', async () => {
  const params = { horizontal: 0.2, vertical: 0, fuera: 0 };
  await editor({ tipo: 'cizalla', params, puntos: [0, 0, 0.5, 0.8, 1, 1] });
  // La primera curva es la suya; las otras dos, las de los rangos de fusión.
  await tecla(
    'Delete',
    {},
    document.querySelector(`button[aria-label^="${t('editor.curvePoint', { index: 2 })}"]`)!,
  );
  expect(await guardada()).toEqual([{ tipo: 'cizalla', params }]);
});

test('tocar un punto brillante de las ondas quita esa trama, y tocarla luego la elige', async () => {
  // Un espectro de 64 de lado y 128 ondas, con una en 24, -4.
  const pixeles = new Uint8Array(4 * 64 * 64).fill(10);
  pixeles.fill(250, 4 * (30 * 64 + 44), 4 * (30 * 64 + 44) + 3);
  motor.contesta = { 'photos.espectro': { pixeles, lado: 64, ondas: 128 } };
  await editor({ tipo: 'invertir' }, { tipo: 'frecuencias', params: { cantidad: 1 } });
  await calma();
  // De lo que hay debajo de ella, sin ella.
  const pide = motor.pedidos.findLast((p) => p.operation === 'photos.espectro')!;
  expect((JSON.parse(new TextDecoder().decode(pide.receta as Uint8Array)) as Receta).pasos).toEqual(
    [{ tipo: 'invertir' }],
  );
  ondas().getBoundingClientRect = () => new DOMRect(0, 0, 64, 64);
  await arrastrar([42, 29], [42, 29], ondas());
  await pulsar(t('editor.patternN', { n: 1 })); // la cierra
  expect(document.getElementById('ficha0-2')).toBeNull();
  // La otra cara de la misma, al otro lado del centro.
  await arrastrar([20.5, 34], [20.5, 34], ondas());
  expect(document.getElementById('ficha0-2')).not.toBeNull();
  expect((await guardada())[1]!.puntos).toEqual([24, -4, 8]);
});

test('una tabla de cualquiera de los formatos se añade como capa, y si no se lee se dice', async () => {
  await editor({ tipo: 'invertir' });
  const abrir = async (nombre: string) => {
    const campo = document.querySelector<HTMLInputElement>('aside input[type="file"]')!;
    expect(campo.accept).toBe('.cube,.3dl,.csp,.look');
    Object.defineProperty(campo, 'files', {
      configurable: true,
      value: [new File(['x'], nombre)],
    });
    void act(() => void campo.dispatchEvent(new Event('change', { bubbles: true })));
    await calma(30);
  };
  motor.contesta = { 'photos.leerlut': '' };
  await abrir('mal.3dl');
  expect(enPantalla()).toContain(t('editor.lutBad'));
  motor.contesta = { 'photos.leerlut': 'A'.repeat(19652) };
  await abrir('bien.3dl');
  expect(motor.pedidos.findLast((p) => p.operation === 'photos.leerlut')!.nombre).toBe('bien.3dl');
  expect(enPantalla()).not.toContain(t('editor.lutBad'));
  expect((await guardada()).map((p) => p.tipo)).toEqual(['invertir', 'lut']);
});

test('exportar la tabla la descarga, y dice qué capas no caben hasta que algo cambia', async () => {
  const bajadas: string[] = [];
  const pulsarEnlace = HTMLAnchorElement.prototype.click;
  HTMLAnchorElement.prototype.click = function (this: HTMLAnchorElement) {
    if (this.download) bajadas.push(this.download);
    else pulsarEnlace.call(this);
  };
  try {
    await editor({ tipo: 'invertir' }, { tipo: 'mediana', params: { radio: 0.004 } });
    motor.contesta = {
      'photos.lut': {
        fichero: new Uint8Array([1]),
        fuera: [
          { tipo: 'mediana', nombre: '' },
          { tipo: 'texto', nombre: 'Hola' },
        ],
      },
    };
    await pulsar(t('editor.lutExport'));
    await pulsar(mando('.look'));
    await calma(30);
    expect(bajadas).toEqual(['f1.look']);
    const aviso = t('editor.lutSkipped', { names: `${t('editor.median')} y Hola` });
    expect(enPantalla()).toContain(aviso);
    await deslizar('capa-opacidad', 0.5);
    expect(enPantalla()).not.toContain(aviso);
  } finally {
    HTMLAnchorElement.prototype.click = pulsarEnlace;
  }
});
