/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Qué páginas se piden, que tras un cambio se siga con el mismo objeto elegido, y cuál hay
 * debajo del puntero.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, beforeEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { useLayoutEffect } from 'preact/hooks';
import { act } from 'preact/test-utils';
import { docsT } from '../i18n';
import type { Contenido } from './api';
import type { FuentePdf } from './fuente';
import {
  aspectoDe,
  bajoElPuntero,
  dentroDe,
  esFondo,
  trasElCambio,
  useObjetos,
  type ObjetoDePagina,
  type Objetos,
} from './objetosDePagina';

if (typeof document === 'undefined') GlobalRegistrator.register();

const t = docsT('es');
let host: HTMLDivElement;
let im: Objetos;
let pedidas: string[] = [];
let mandado: Record<string, unknown>[] = [];
let errores: string[] = [];
let sale = true;
/** Las de cada página del documento, según el motor. */
let motor: Record<number, string[]> = {};
let espera: Promise<void> | null = null;
let falla = false;
let estado: { contenido: Contenido; pagina: number; activa: boolean; conFormas: boolean };

const documento = (mas: Partial<Contenido> = {}) => ({ total: 9, ...mas }) as Contenido;
const fuente = {
  imagenes: async (paginas: string) => {
    pedidas.push(paginas);
    const [a, b] = paginas.split('-').map(Number) as [number, number];
    const imagenes: ObjetoDePagina[] = [];
    for (let n = a; n <= b; n++)
      for (const id of motor[n] ?? [])
        imagenes.push({ id, pagina: n - 1, rect: [0, 0, 1, 1], ancho: 1, alto: 1 });
    if (espera) await espera;
    if (falla) throw new Error('no');
    return { imagenes };
  },
  objetos: async (paginas: string) => {
    pedidas.push(`objetos ${paginas}`);
    return {
      objetos: [
        { id: 'f', pagina: 0, rect: [0, 0, 1, 1], tipo: 'forma' },
        { id: 'i', pagina: 0, rect: [0, 0, 1, 1] },
      ],
    };
  },
} as unknown as FuentePdf;
const aplicar = (cuerpo: Record<string, unknown>, mensaje: string): Promise<boolean> => {
  mandado.push({ ...cuerpo, mensaje });
  return Promise.resolve(sale);
};
const onError = (m: string): void => void errores.push(m);

function Sonda() {
  const imagenes = useObjetos({
    activa: estado.activa,
    conFormas: estado.conFormas,
    fuente,
    clave: '',
    contenido: estado.contenido,
    paginaActual: estado.pagina,
    aplicar,
    onError,
    t,
  });
  useLayoutEffect(() => {
    im = imagenes;
  });
  return null;
}
const pasar = (ms = 0) =>
  act(async () => {
    await new Promise((r) => setTimeout(r, ms));
  });
/** Espera a que se cumpla, sin contar con lo que tarde la máquina. */
const hasta = async (cumple: () => unknown): Promise<void> => {
  for (let i = 0; i < 400 && !cumple(); i++) await pasar(5);
};
const pintar = async (mas: Partial<typeof estado> = {}, ms = 5): Promise<void> => {
  estado = { ...estado, ...mas };
  void act(() => render(<Sonda />, host));
  await pasar(ms);
};
const elegir = (pagina: number, ...ids: string[]): void =>
  void act(() => im.elegir({ pagina, ids }));

beforeEach(async () => {
  host = document.createElement('div');
  document.body.appendChild(host);
  [pedidas, mandado, errores, sale, espera, falla] = [[], [], [], true, null, false];
  motor = { 1: ['a', 'b', 'c'], 2: ['d'], 5: ['e'] };
  estado = { contenido: documento(), pagina: 1, activa: true, conFormas: false };
  await pintar();
});
afterEach(() => {
  act(() => render(null, host));
  host.remove();
});

test('se piden las de alrededor, una sola vez, y al parar de pasar páginas', async () => {
  expect(pedidas).toEqual(['1-3']);
  expect(im.de(0)?.map((x) => x.id)).toEqual(['a', 'b', 'c']);
  expect([im.de(1)?.length, im.de(2), im.de(4)]).toEqual([1, [], undefined]);
  await pintar({ pagina: 2 });
  await pintar({ pagina: 3 });
  await pintar({ pagina: 5 }, 200);
  expect(pedidas).toEqual(['1-3', '4-7']);
  expect(im.de(4)?.map((x) => x.id)).toEqual(['e']);
  expect(im.de(0)).toHaveLength(3); // las de antes siguen
  await pintar({ pagina: 9 }, 200);
  expect(pedidas.at(-1)).toBe('8-9');
});

test('sin la herramienta no se pide nada, y al dejarla se suelta la elegida', async () => {
  elegir(0, 'a');
  expect(im.elegidos).not.toBeNull();
  await pintar({ activa: false, contenido: documento() });
  expect([pedidas.length, im.elegidos]).toEqual([1, null]);
  // Las de un XFA dinámico no están en el PDF.
  await pintar({ activa: true, contenido: documento({ xfa: 'dinamico' }) }, 200);
  expect(pedidas).toHaveLength(1);
});

test('«en todas» sigue puesto tras guardar, hasta elegir otra', async () => {
  const enTodas = () => im.enTodas;
  const datos = () => mandado.map((x) => (x.datos as { en_todas?: boolean }).en_todas);
  elegir(0, 'b');
  void act(() => im.setEnTodas(true));
  void im.cambiar({ giro: 90 });
  await pasar();
  motor[1] = ['a2', 'b2', 'c2'];
  await pintar({ contenido: documento() });
  expect([im.elegidos?.ids, enTodas()]).toEqual([['b2'], true]);
  void im.cambiar({ giro: 90 });
  await pasar();
  await pintar({ contenido: documento() });
  expect(datos()).toEqual([true, true]);
  // Sumar otra es seguir con las mismas.
  elegir(0, 'b2', 'c2');
  expect(enTodas()).toBe(true);
  elegir(0, 'a2');
  expect(enTodas()).toBe(false);
  void im.cambiar({ giro: 90 });
  await pasar();
  expect(datos()).toEqual([true, true, undefined]);
  await pintar({ contenido: documento() });
  // Tampoco si la otra, en otra página, se llama igual; ni al soltarla.
  void act(() => im.setEnTodas(true));
  elegir(1, 'a2');
  expect(enTodas()).toBe(false);
  void act(() => im.setEnTodas(true));
  void act(() => im.elegir(null));
  expect(enTodas()).toBe(false);
});

test('se sigue recortando la misma tras guardar, hasta elegir otra', async () => {
  const recortando = () => im.recortando;
  elegir(0, 'b');
  void act(() => im.setRecortando(true));
  void im.cambiar({ recorte: [0, 0, 5, 5] });
  await pasar();
  motor[1] = ['a2', 'b2', 'c2'];
  await pintar({ contenido: documento() });
  expect([im.elegidos?.ids, recortando()]).toEqual([['b2'], true]);
  expect(mandado.at(-1)!.datos).toMatchObject({ ids: ['b'], recorte: [0, 0, 5, 5] });
  // De varias no: cada una tiene lo suyo.
  elegir(0, 'b2', 'c2');
  expect(recortando()).toBe(false);
  void act(() => im.setRecortando(true));
  expect(recortando()).toBe(false);
  // Ni al volver a quedarse con una: se pide para esa.
  elegir(0, 'b2');
  expect(recortando()).toBe(false);
});

test('tras cambiarla se sigue con la misma, aunque ya no se llame igual', async () => {
  elegir(0, 'b');
  let acabo: boolean | null = null;
  void im.cambiar({ orden: 'frente' }).then((ok) => {
    acabo = ok;
  });
  await pasar();
  expect(mandado).toEqual([
    {
      op: 'editar-imagen',
      datos: { pagina: 0, ids: ['b'], orden: 'frente' },
      mensaje: 'Imagen cambiada',
    },
  ]);
  // Hasta leer la página nueva se ven las de antes, y no se da por acabado.
  let leer!: () => void;
  espera = new Promise((r) => {
    leer = r;
  });
  motor[1] = ['a2', 'c2', 'b2'];
  await pintar({ contenido: documento() });
  expect([acabo, im.viejos, im.de(0)?.[0]?.id]).toEqual([null, true, 'a']);
  expect(await im.cambiar({ giro: 90 })).toBe(false); // ya no son las de este documento
  leer();
  await pasar();
  expect([acabo, im.viejos]).toEqual([true, false]);
  expect(im.elegidos).toEqual({ pagina: 0, ids: ['b2'] });
});

test('al cambiar el documento no quedan las de antes, tampoco lejos', async () => {
  await pintar({ pagina: 5 }, 200);
  await pintar({ contenido: documento() });
  expect([im.de(0), im.de(4)?.length]).toEqual([undefined, 1]);
});

test('dejar la herramienta a mitad de un cambio no lo deja esperando', async () => {
  elegir(0, 'b');
  const cambio = im.cambiar({ giro: 90 });
  await pasar();
  await pintar({ activa: false });
  expect(await cambio).toBe(true);
});

test('si el documento cambia por otra cosa, o no cuadra, se suelta', async () => {
  elegir(0, 'b');
  await pintar({ contenido: documento() });
  expect(im.elegidos).toBeNull();
  elegir(0, 'b');
  void im.cambiar({ giro: 90 });
  await pasar();
  motor[1] = ['a', 'b'];
  await pintar({ contenido: documento() });
  expect(im.elegidos).toBeNull();
});

test('si no se guarda sigue elegida, y si no se puede leer se dice', async () => {
  elegir(0, 'b');
  sale = false;
  expect(await im.cambiar({ giro: 90 })).toBe(false);
  expect(im.elegidos?.ids).toEqual(['b']);
  falla = true;
  await pintar({ contenido: documento() });
  expect(errores).toEqual([t('pdf.edit.failed')]);
  expect(im.de(0)).toEqual([]);
  await pasar(200);
  expect(pedidas).toHaveLength(2); // no se insiste
});

test('la que se pone llega al motor y queda elegida', async () => {
  const f = new File(['PNG!'], 'x.png', { type: 'image/png' });
  let acabo = false;
  void im.poner(0, [1, 2, 3, 4], f).then(() => {
    acabo = true;
  });
  await hasta(() => mandado.length);
  expect(mandado).toEqual([
    {
      op: 'poner-imagen',
      datos: [1, 2, 3, 4],
      campos: { paginas: '1' },
      imagen: `data:image/png;base64,${btoa('PNG!')}`,
      mensaje: 'Imagen añadida',
    },
  ]);
  motor[1] = ['a', 'b', 'c', 'nueva'];
  await pintar({ contenido: documento() });
  expect([acabo, im.elegidos?.ids]).toEqual([true, ['nueva']]);
});

test('un fichero que no se puede leer se dice, y no se manda nada', async () => {
  // `readAsDataURL` lanza con lo que no es un fichero.
  expect(await im.poner(0, [1, 2, 3, 4], { type: 'image/png' } as File)).toBe(false);
  expect([errores, mandado]).toEqual([[t('watermark.image.readError')], []]);
  // Tampoco si la elegida no está en la página.
  elegir(0, 'z');
  expect(await im.cambiar({ giro: 90 })).toBe(false);
  expect(mandado).toEqual([]);
});

test('sustituir y quitar dicen lo que han hecho', async () => {
  elegir(0, 'b', 'c');
  void im.cambiar({}, new File(['x'], 'x.png', { type: 'image/png' }));
  await hasta(() => mandado.length);
  motor[1] = ['a', 'n'];
  await pintar({ contenido: documento() });
  expect(im.elegidos?.ids).toEqual(['n']);
  void im.cambiar({ quitar: true });
  await pasar();
  motor[1] = ['a'];
  await pintar({ contenido: documento() });
  expect(im.elegidos).toBeNull();
  expect(mandado.map((m) => m.mensaje)).toEqual(['Imagen sustituida', 'Imagen quitada']);
});

test('con las formas se piden todos, y lo guardado se dice según lo que era', async () => {
  void act(() => render(null, host));
  await pintar({ conFormas: true });
  expect(pedidas).toEqual(['1-3', 'objetos 1-3']);
  expect(im.de(0)?.map((x) => x.id)).toEqual(['f', 'i']);
  const guardar = async (ids: string[], cambio: Parameters<Objetos['cambiar']>[0]) => {
    elegir(0, ...ids);
    void im.cambiar(cambio);
    await pasar();
    await pintar({ contenido: documento() });
  };
  await guardar(['f'], { relleno: '#ff0000', grosor: 2 });
  await guardar(['f', 'i'], { quitar: true });
  await guardar(['i'], { giro: 90 });
  expect(mandado.map((m) => [m.datos, m.mensaje])).toEqual([
    [{ pagina: 0, ids: ['f'], relleno: '#ff0000', grosor: 2 }, 'Objeto cambiado'],
    [{ pagina: 0, ids: ['f', 'i'], quitar: true }, 'Objeto quitado'],
    [{ pagina: 0, ids: ['i'], giro: 90 }, 'Imagen cambiada'],
  ]);
});

test('hay otras páginas donde puede estar lo mismo', async () => {
  expect(im.hayOtras).toBe(true);
  await pintar({ contenido: documento({ total: 1 }) });
  expect(im.hayOtras).toBe(false);
});

const caja = (x: number, y: number, ancho: number, alto: number) => ({ x, y, ancho, alto });

test('debajo del puntero, el más pequeño; y de una raya, desde al lado', () => {
  const cajas = [
    caja(0, 0, 100, 100),
    caja(10, 10, 20, 20),
    caja(10, 10, 20, 20), // encima de la anterior, igual
    caja(0, 50, 100, 0.5),
    caja(60, 0, 0.5, 100),
    caja(80, 80, 3, 3),
  ];
  const en = (x: number, y: number) => bajoElPuntero(cajas, x, y, 4);
  expect([en(15, 15), en(40, 20), en(120, 20)]).toEqual([2, 0, -1]);
  expect([en(30, 53), en(30, 47), en(30, 55)]).toEqual([3, 3, 0]);
  expect(en(103, 50)).toBe(-1); // por la punta ya es larga
  expect([en(62, 20), en(62, 53)]).toEqual([4, 4]);
  expect([en(61.5, 50), en(60, 53)]).toEqual([3, 4]); // de dos rayas, la más cercana
  expect([en(79, 79), en(77, 79)]).toEqual([5, 0]);
  // Aunque lo grande esté encima.
  expect(bajoElPuntero([caja(10, 10, 20, 20), caja(0, 0, 90, 90)], 15, 15, 4)).toBe(0);
  // Lo grande no se coge desde fuera.
  expect(bajoElPuntero([caja(10, 10, 20, 20)], 9, 15, 4)).toBe(-1);
  expect(bajoElPuntero([], 9, 15, 4)).toBe(-1);
});

test('dentro de un marco, lo que cabe entero; y el fondo ocupa toda la página', () => {
  const cajas = [caja(10, 10, 20, 20), caja(25, 25, 10, 10), caja(0, 12, 5, 5)];
  expect(dentroDe(cajas, caja(10, 10, 20, 20))).toEqual([0]);
  expect(dentroDe(cajas, caja(0, 0, 40, 40))).toEqual([0, 1, 2]);
  expect(dentroDe(cajas, caja(0, 11, 40, 40))).toEqual([1, 2]);
  expect(dentroDe(cajas, caja(0, 0, 25, 40))).toEqual([2]);
  expect(dentroDe(cajas, caja(0, 0, 40, 25))).toEqual([2]);
  const hoja = { ancho: 200, alto: 300 };
  const son = [
    caja(0, 0, 200, 300),
    caja(-5, -5, 220, 320),
    caja(3, 3, 195, 294),
    caja(0, 0, 200, 280),
    caja(0, 0, 180, 300),
    caja(10, 0, 190, 300),
    caja(0, 10, 200, 290),
  ].map((c) => esFondo(hoja, c));
  expect(son).toEqual([true, true, true, false, false, false, false]);
});

test('cómo se pintan las elegidas, para sus controles', () => {
  const f = (mas: Partial<ObjetoDePagina>): ObjetoDePagina => ({
    id: 'f',
    pagina: 0,
    rect: [0, 0, 1, 1],
    tipo: 'forma',
    ...mas,
  });
  const [roja, azul] = [f({ relleno: '#ff0000' }), f({ relleno: '#0000ff' })];
  const linea = f({ trazo: '#000000', grosor: 1 });
  const dos = f({ relleno: '#ff0000', trazo: '#000000', grosor: 3 });
  expect(aspectoDe([f({ tipo: 'degradado' })])).toBeNull();
  expect(aspectoDe([])).toBeNull();
  expect(aspectoDe([roja])).toEqual({
    relleno: '#ff0000',
    trazo: 'no',
    grosor: null,
    sinRelleno: false,
    sinTrazo: false,
  });
  // El color es el de las que lo llevan, que son las que cambian.
  expect(aspectoDe([roja, linea])).toMatchObject({
    relleno: '#ff0000',
    trazo: '#000000',
    grosor: 1,
    sinRelleno: false,
  });
  expect(aspectoDe([roja, azul])?.relleno).toBeUndefined();
  expect(aspectoDe([linea])).toMatchObject({ relleno: 'no', sinRelleno: false });
  expect(aspectoDe([linea, dos])).toMatchObject({
    grosor: undefined,
    sinRelleno: true,
    sinTrazo: false,
  });
  expect(aspectoDe([dos, dos])).toMatchObject({ grosor: 3, sinRelleno: true, sinTrazo: true });
  // Un dibujo no es un color, pero quitárselo se puede.
  expect(aspectoDe([f({ relleno: 'motivo', trazo: '#000000' })])).toMatchObject({
    relleno: undefined,
    sinRelleno: true,
  });
  // Una línea sin grosor es la más fina que se puede pintar.
  expect(aspectoDe([f({ trazo: '#000000' })])?.grosor).toBe(0);
});

test('dónde queda cada una', () => {
  expect(trasElCambio([1, 3], 5, { giro: 90 }, false)).toEqual({ puestos: [1, 3], total: 5 });
  expect(trasElCambio([3, 1], 5, { orden: 'frente' }, false)).toEqual({
    puestos: [3, 4],
    total: 5,
  });
  expect(trasElCambio([1, 3], 5, { orden: 'fondo' }, false)).toEqual({
    puestos: [0, 1],
    total: 5,
  });
  expect(trasElCambio([3, 1], 5, {}, true)).toEqual({ puestos: [1], total: 4 });
  expect(trasElCambio([1, 3], 5, { orden: 'frente' }, true)).toEqual({ puestos: [3], total: 4 });
  expect(trasElCambio([1, 3], 5, { quitar: true }, false)).toEqual({ puestos: [], total: 3 });
});
