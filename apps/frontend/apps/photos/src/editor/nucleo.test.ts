/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que se le pide al motor de Go y cuándo: qué recetas van a él, que la foto se le manda una
 * vez, que solo guarda las últimas y que tras un fallo se empieza de cero. El worker es de
 * mentira: el de verdad lo arranca `test/e2e/photos-nucleo.mjs`.
 * VISTO EN ROJO (2026-12-28) mandando la foto en cada petición, sin quitar ninguna y sin cerrar
 * el núcleo que falló.
 */
import { expect, test } from 'bun:test';
import { aproximada, retoqueSoloGo, soloGo } from './alcance.js';
import type { Fuente } from './geometria.js';
import { motorDePrueba } from './motorDePrueba.js';
import {
  coberturaEnNucleo,
  deUnaEnUna,
  espectroEnNucleo,
  estadoDeFoto,
  falloDeFormula,
  lutDe,
  mallaEnNucleo,
  otraVez,
  pasadaEnNucleo,
  pintarEnNucleo,
  pintarEnteraEnNucleo,
  retocarEnNucleo,
  tablaDeLUT,
  usarFotosDe,
} from './nucleo.js';
import type { Paso, Receta } from './receta.js';

const motor = motorDePrueba();

/** Una foto de 2 × 1 sacada de otra de 200 × 100. */
const foto = (): Fuente =>
  ({
    width: 2,
    height: 1,
    origen: [200, 100],
    getContext: () => ({
      getImageData: (_x: number, _y: number, width: number, height: number) => ({
        width,
        height,
        data: new Uint8ClampedArray(8).fill(9),
      }),
    }),
  }) as unknown as Fuente;
const curva: Paso = { tipo: 'curvas', puntos: [0, 0, 1, 0.5] };
const texto: Paso = { tipo: 'texto', texto: 'A', params: { x: 0, y: 0 } };
const con = (...pasos: Paso[]): Receta => ({ version: 1, pasos });
const receta: Receta = { version: 1, pasos: [{ tipo: 'exposicion', params: { valor: 0.5 } }] };
const que = () => motor.pedidos.map((p) => p.operation.replace('photos.', ''));

test('la foto se le manda una vez, con lo que mide la de partida', async () => {
  const f = foto();
  const [a] = await Promise.all([pintarEnNucleo(f, receta), pintarEnNucleo(f, receta, 720)]);
  expect(a).toEqual({ width: 1, height: 1, data: new Uint8ClampedArray([1, 2, 3, 4]) });
  expect(que()).toEqual(['poner', 'pintar', 'pintar']);
  expect(motor.pedidos[0]).toMatchObject({ ancho: 2, alto: 1, anchoorigen: 200, altoorigen: 100 });
  // Sin tope de lado, 0: Infinity no es un número que se pueda mandar.
  expect(motor.pedidos.map((p) => p.lado)).toEqual([undefined, 0, 720]);
  expect(JSON.parse(new TextDecoder().decode(motor.pedidos[1]!.receta as Uint8Array))).toEqual(
    receta,
  );
  expect(motor.arranques).toBe(1);
});

test('al retoque no le van las capas ni la geometría, y la malla llega como la da', async () => {
  const licuar: Paso = { tipo: 'licuar', params: { modo: 9, fuerza: 1 } };
  const r = con(curva, licuar, { tipo: 'giro', params: { grados: 90 } });
  const suya = () =>
    JSON.parse(new TextDecoder().decode(motor.pedidos.at(-1)!.receta as Uint8Array)) as Receta;
  await retocarEnNucleo(foto(), r);
  expect(suya().pasos).toEqual([licuar]);
  const puntos = new Uint8Array(new Float32Array([0, 0.5, 1, 0.25]).buffer);
  const hielo = new Uint8Array([0, 255]);
  // Con los bytes a mitad de otro búfer, como los manda el núcleo.
  const justo = new Uint8Array(17).subarray(1);
  justo.set(puntos);
  motor.contesta = { 'photos.malla': { ancho: 2, alto: 1, puntos: justo, hielo } };
  const malla = await mallaEnNucleo(foto(), r, 48);
  expect([...malla.puntos]).toEqual([0, 0.5, 1, 0.25]);
  expect(motor.pedidos.at(-1)).toMatchObject({ operation: 'photos.malla', lado: 48 });
  expect(suya().pasos).toEqual([licuar]);
});

test('guarda las cinco últimas fotos usadas', async () => {
  const [a, b, c, d, e, g] = Array.from({ length: 6 }, foto) as [Fuente, ...Fuente[]];
  for (const f of [a, b, c, d, e, a, g]) await pintarEnNucleo(f!, receta);
  const quitadas = () =>
    motor.pedidos.filter((p) => p.operation === 'photos.quitar').map((p) => p.foto);
  const puestas = motor.pedidos.filter((p) => p.operation === 'photos.poner').map((p) => p.foto);
  // La de «b»: «a» se volvió a usar después.
  expect(quitadas()).toEqual([puestas[1]!]);
  expect(puestas).toHaveLength(6);
});

test('una máscara va sola, sobre la foto girada y retocada, sin ajustes ni capas', async () => {
  motor.contesta = { 'photos.cobertura': { pixeles: new Uint8Array([7, 9]), ancho: 2, alto: 1 } };
  const coge = await coberturaEnNucleo(
    foto(),
    con({ tipo: 'giro', params: { grados: 90 } }, curva, { tipo: 'grupo', pasos: [curva] }),
    { tipo: 'canal', params: { canal: 0 } },
    800,
  );
  expect(coge).toEqual({ width: 2, height: 1, data: new Uint8Array([7, 9]) });
  expect(que()).toEqual(['poner', 'cobertura']);
  const { pasos } = JSON.parse(
    new TextDecoder().decode(motor.pedidos[1]!.receta as Uint8Array),
  ) as Receta;
  expect(pasos.map((p) => p.tipo)).toEqual(['giro', 'invertir']);
  expect(pasos[1]!.mascara?.tipo).toBe('canal');
});

// VISTO EN ROJO (2026-12-28), sin mandar el camino.
test('rodear algo es de la foto sin capas, con el camino que se le dé', async () => {
  motor.contesta = { 'photos.pasada': [0, 0, 1, 0, 1, 1] };
  const r = con({ tipo: 'giro', params: { grados: 90 } }, curva);
  expect(await pasadaEnNucleo(foto(), r, [0.1, 0.2], 0.05)).toEqual([0, 0, 1, 0, 1, 1]);
  const pedido = motor.pedidos[1]!;
  expect(pedido).toMatchObject({ camino: [0.1, 0.2], radio: 0.05, lado: 0 });
  const { pasos } = JSON.parse(new TextDecoder().decode(pedido.receta as Uint8Array)) as Receta;
  expect(pasos.map((p) => p.tipo)).toEqual(['giro']);
});

test('si falla, lo dice, y la siguiente vez empieza de cero', async () => {
  const f = foto();
  await pintarEnNucleo(f, receta);
  motor.falla = 'photos.pintar';
  await expect(pintarEnNucleo(f, receta)).rejects.toThrow('crypto_rejected');
  motor.falla = '';
  await pintarEnNucleo(f, receta);
  expect(que()).toEqual(['poner', 'pintar', 'pintar', 'poner', 'pintar']);
  expect(motor.arranques).toBe(2);
});

test('las ondas son las de la foto entera, con lo que lleva debajo', async () => {
  motor.contesta = {
    'photos.espectro': { pixeles: new Uint8Array([9, 9, 9, 255]), lado: 1, ondas: 160 },
  };
  expect(await espectroEnNucleo(foto(), receta)).toEqual({
    plano: { width: 1, height: 1, data: new Uint8ClampedArray([9, 9, 9, 255]) },
    ondas: 160,
  });
  expect(que()).toEqual(['poner', 'espectro']);
  expect(motor.pedidos[1]!.lado).toBe(0);
});

test('de una fórmula dice dónde está mal, o nada', async () => {
  motor.contesta = { 'photos.formula': { linea: 0, columna: 0 } };
  expect(await falloDeFormula('ecuaciones', 'x = x')).toBeNull();
  motor.contesta = { 'photos.formula': { linea: 1, columna: 7 } };
  expect(await falloDeFormula('ecuaciones', 'x = x +')).toEqual({ linea: 1, columna: 7 });
  expect(motor.pedidos.at(-1)).toMatchObject({ tipo: 'ecuaciones', texto: 'x = x +' });
  await falloDeFormula('aplicar', 'l = sl', 1);
  expect(motor.pedidos.at(-1)).toMatchObject({ texto: 'l = sl', espacio: 1 });
  // Aplicar sin fórmula no es una mal escrita.
  expect(await falloDeFormula('aplicar', '')).toBeNull();
});

test('una tabla se lee con su nombre, y si no se entiende o es enorme, no hay', async () => {
  motor.contesta = { 'photos.leerlut': 'AAAA' };
  expect(await tablaDeLUT(new File(['LUT'], 'a.cube'))).toBe('AAAA');
  expect(motor.pedidos[0]).toMatchObject({
    nombre: 'a.cube',
    datos: new TextEncoder().encode('LUT'),
  });
  motor.contesta = { 'photos.leerlut': '' };
  expect(await tablaDeLUT(new File(['no'], 'a.cube'))).toBeNull();
  expect(await tablaDeLUT(new File([], 'a.cube'))).toBeNull();
  expect(await tablaDeLUT({ size: 17 << 20 } as File)).toBeNull();
  // Las dos últimas, sin preguntar.
  expect(motor.pedidos).toHaveLength(2);
});

/** Una galería con esas fotos, de 4 × 3; la que se llama «rota» no se puede abrir. */
function galeria(...hay: string[]) {
  const suya = { pedidas: [] as [string, number][], avisos: 0, rota: true };
  usarFotosDe({
    abrir: (id, lado) => {
      suya.pedidas.push([id, lado]);
      if (id === 'rota' && suya.rota) return Promise.reject(new Error('no hay red'));
      return Promise.resolve(
        hay.includes(id) ? { width: 4, height: 3, data: new Uint8ClampedArray(48) } : null,
      );
    },
    alCambiar: () => (suya.avisos += 1),
  });
  return suya;
}
const conFoto = (id: string, ...edicion: Paso[]): Paso => ({
  tipo: 'imagen',
  foto: id,
  params: { x: 0.5, y: 0.5, ancho: 0.5 },
  ...(edicion.length > 0 ? { edicion } : {}),
});
const puestas = () =>
  motor.pedidos.filter((p) => p.operation === 'photos.poner').map((p) => p.foto);
const unRato = () => new Promise((r) => setTimeout(r, 5));

test('las fotos que lleva se piden una vez, y mientras vienen se pinta sin ellas', async () => {
  const suya = galeria('a', 'b');
  const f = foto();
  const r = con(conFoto('a', conFoto('b')), conFoto('a'), conFoto('no'));
  await pintarEnNucleo(f, r);
  expect(que().filter((x) => x === 'pintar')).toEqual(['pintar']);
  await unRato();
  expect(suya.pedidas).toEqual([
    ['a', 2048],
    ['b', 2048],
    ['no', 2048],
  ]);
  expect(puestas().slice(1).toSorted()).toEqual(['otra:a', 'otra:b']);
  // Con cada una se vuelve a pintar.
  expect(suya.avisos).toBe(3);
  expect([estadoDeFoto('a'), estadoDeFoto('no'), estadoDeFoto('otra')]).toEqual([
    [4, 3],
    'falta',
    undefined,
  ]);
  await pintarEnNucleo(f, r);
  expect(suya.pedidas).toHaveLength(3);
});

test('para enseñar cómo estaba se le lleva la foto de partida', async () => {
  const suya = galeria('');
  const antes: Paso = { tipo: 'antes', params: { opacidad: 1 } };
  await pintarEnNucleo(foto(), con({ tipo: 'grupo', pasos: [antes] }));
  await unRato();
  expect(suya.pedidas).toEqual([['', 2048]]);
  expect(puestas().slice(1)).toEqual(['otra:']);
  // La de otra foto es la suya, que ya se le lleva.
  await pintarEnNucleo(foto(), con(conFoto('a', antes)));
  await unRato();
  expect(suya.pedidas.slice(1)).toEqual([['a', 2048]]);
});

test('la que falla lo dice y no se pide sola otra vez', async () => {
  const suya = galeria('rota');
  const f = foto();
  await pintarEnNucleo(f, con(conFoto('rota')));
  await unRato();
  await pintarEnNucleo(f, con(conFoto('rota')));
  expect(estadoDeFoto('rota')).toBe('falla');
  expect(suya.pedidas).toHaveLength(1);
  suya.rota = false;
  otraVez('rota');
  expect(suya.avisos).toBe(2);
  await pintarEnNucleo(f, con(conFoto('rota')));
  await unRato();
  expect(estadoDeFoto('rota')).toEqual([4, 3]);
});

test('para guardar se esperan todas, enteras; sin una que falla no se guarda', async () => {
  const suya = galeria('a', 'rota');
  const f = foto();
  await pintarEnNucleo(f, con(conFoto('a')));
  await unRato();
  await pintarEnteraEnNucleo(f, con(conFoto('a'), conFoto('no')));
  expect(suya.pedidas.slice(1)).toEqual([
    ['a', Infinity],
    ['no', Infinity],
  ]);
  expect(que().at(-1)).toBe('pintar');
  expect(puestas().slice(1)).toEqual(['otra:a', 'otra:a']);
  await expect(pintarEnteraEnNucleo(f, con(conFoto('rota')))).rejects.toThrow('falta una');
});

test('de las que ya no lleva se guardan unas pocas', async () => {
  const todas = Array.from({ length: 18 }, (_, i) => `f${i}`);
  galeria(...todas);
  const f = foto();
  for (const id of todas) await pintarEnNucleo(f, con(conFoto(id)));
  await unRato();
  const quitadas = () =>
    motor.pedidos.filter((p) => p.operation === 'photos.quitar').map((p) => p.foto);
  expect(quitadas()).toEqual(['otra:f0', 'otra:f1']);
  // La más antigua se queda si esta la lleva.
  const pasos = ['f2', 'f0'].flatMap((id) => con(conFoto(id)).pasos);
  await pintarEnNucleo(f, con(...pasos));
  await unRato();
  expect(quitadas()).toEqual(['otra:f0', 'otra:f1', 'otra:f3', 'otra:f4']);
});

test('exportar da el fichero y lo que no cabe, y si falla empieza de cero', async () => {
  const sale = { fichero: new Uint8Array([1]), fuera: [{ tipo: 'texto', nombre: 'Hola' }] };
  motor.contesta = { 'photos.lut': sale };
  expect(await lutDe(receta, 'cube', 'Mar')).toEqual(sale as never);
  expect(motor.pedidos[0]).toMatchObject({ formato: 'cube', titulo: 'Mar' });
  motor.falla = 'photos.lut';
  await expect(lutDe(receta, 'cube', 'Mar')).rejects.toThrow('crypto_rejected');
  motor.falla = '';
  await lutDe(receta, 'cube', 'Mar');
  expect(motor.arranques).toBe(2);
});

test('de una en una: mientras hay una en marcha solo cuenta la última que se pide', async () => {
  const encolar = deUnaEnUna();
  const hechas: string[] = [];
  let soltar = () => {};
  const tarea = (n: string, espera?: Promise<void>) => async () => {
    await espera;
    hechas.push(n);
  };
  encolar(tarea('a', new Promise((r) => (soltar = r))));
  for (const n of ['b', 'c', 'd']) encolar(tarea(n));
  soltar();
  await new Promise((r) => setTimeout(r, 5));
  encolar(tarea('e'));
  await new Promise((r) => setTimeout(r, 5));
  expect(hechas).toEqual(['a', 'd', 'e']);
});

test('va a él lo que esta página no sabe pintar, y nada más', () => {
  const pasada = { radio: 0.1, dureza: 0, puntos: [0, 0, 1, 1] };
  const deLapiz = { tipo: 'pincel', trazos: [pasada, { ...pasada, canales: { presion: 'M/8=' } }] };
  const radial = { tipo: 'radial', params: { x: 0, y: 0 } } as const;
  for (const p of [
    curva,
    texto,
    { ...curva, mascara: radial },
    { tipo: 'rampa', params: { modo: 1, x0: 0 } },
    { ...curva, mascara: { tipo: 'pincel', trazos: [pasada] } },
    // A la vista, nada de lo que lleva hace falta.
    { tipo: 'grupo', pasos: [curva], oculto: true },
    { tipo: 'grupo', pasos: [curva], params: { opacidad: 0 } },
  ] as Paso[])
    expect([p, soloGo(con(p))]).toEqual([p, false]);
  for (const p of [
    { tipo: 'grupo', pasos: [curva] },
    { ...curva, recorta: true },
    { ...texto, efectos: [{ tipo: 'desenfoque', params: { radio: 0.1 } }] },
    { ...texto, params: { ...texto.params, interior: 0.5 } },
    { ...curva, fusion: { gamma: 1 } },
    { ...curva, mezcla: 'borrar' },
    { ...curva, mascara: { tipo: 'compuesta', partes: [radial] } },
    { ...curva, mascara: { tipo: 'canal', params: { canal: 1 } } },
    { ...curva, mascara: { ...radial, puntos: [0, 1, 1, 0] } },
    { ...curva, mascara: { ...radial, params: { ...radial.params, suavizado: 0.1 } } },
    { tipo: 'rampa', params: { modo: 2 } },
    { tipo: 'rampa', params: { modo: 0, escala: 2 } },
    { tipo: 'mapadegradado', paradas: [0, 0, 0, 0, 1, 1, 1, 1, 1, 1] },
    { ...curva, mascara: deLapiz },
  ] as Paso[])
    expect([p, soloGo(con(p))]).toEqual([p, true]);
  const licuar = { tipo: 'licuar', params: { modo: 0, fuerza: 1 } };
  const suyo = { ...licuar, mascara: { tipo: 'pincel', trazos: [pasada] } } as Paso;
  expect(retoqueSoloGo(con(suyo))).toBe(false);
  expect(retoqueSoloGo(con({ ...licuar, mascara: deLapiz } as Paso))).toBe(true);
});

test('mientras llega se ve lo que se puede: los grupos sueltos, y lo que no se sabe, no', () => {
  const radial = { tipo: 'radial', params: { x: 0, y: 0 } } as const;
  const r = con(
    {
      tipo: 'grupo',
      pasos: [curva, { tipo: 'grupo', pasos: [texto] }, { ...texto, oculto: true }],
    },
    { ...texto, mezcla: 'borrar' },
    { ...curva, mascara: { tipo: 'canal', params: { canal: 1 } } },
    { ...curva, mascara: radial },
  );
  expect(aproximada(r).pasos).toEqual([curva, texto, curva, { ...curva, mascara: radial }]);
  // Si no hace falta, es la misma: quien la compara no ve un cambio.
  const sola = con(curva);
  expect(aproximada(sola)).toBe(sola);
});
