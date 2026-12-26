/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que la web y la app nativa calculan igual: los casos de
 * `apps/fyne/apps/cast/testdata/*.json`, que también recorre `veinte_test.go`.
 */
import { describe, expect, test } from 'bun:test';
import { calidadPara, validar } from './gustos.js';
import { alternar, trasAcabar } from './despues.js';
import { aTexto, guardarNotas, leerNotas, ponerNota, type Nota } from './notas.js';
import { marcarTramo, vueltaDeTramo } from './tramo.js';
import { decodificar, fraseEn, leerSubtitulos, type Frase } from './subtitulos.js';
import { ordenarVideos, type Filtro } from './mios.js';
import { enHilos, ordenarHilos, type OrdenDeComentarios } from './comentarios.js';
import { codigoDeInsercion, opcionesDeUrl, urlConOpciones } from './incrustar.js';
import {
  capituloEn,
  capituloVecino,
  capitulosDe,
  ponerCapitulo,
  quitarCapitulo,
} from './marcas.js';
import { empezados, olvidar } from './reanudar.js';
import type { Comentario, Video } from './tipos.js';

async function casos<T>(nombre: string): Promise<T> {
  const url = new URL(`../../../../../fyne/apps/cast/testdata/${nombre}.json`, import.meta.url);
  return (await Bun.file(url).json()) as T;
}

test('los capítulos entran y salen sin tocar lo demás', async () => {
  const c = await casos<{
    poner: { nombre: string; antes: string; s: number; titulo: string; despues: string }[];
    quitar: { nombre: string; antes: string; s: number; despues: string }[];
    navegar: {
      capitulos: { s: number; titulo: string }[];
      casos: { s: number; en: number; siguiente: number | null; anterior: number | null }[];
    };
  }>('capitulos');
  for (const x of c.poner) {
    const da = ponerCapitulo(x.antes, x.s, x.titulo, 'Inicio');
    expect(da, x.nombre).toBe(x.despues);
    // Ni una línea de las que había se pierde, salvo la que cambia de título.
    const perdidas = x.antes.split('\n').filter((l) => l && !da.split('\n').includes(l));
    expect(perdidas.length, x.nombre).toBeLessThanOrEqual(1);
  }
  // Y lo que sale es un índice de verdad.
  expect(capitulosDe(ponerCapitulo('', 90, 'Demo', 'Inicio')).map((x) => x.segundos)).toEqual([
    0, 90,
  ]);
  for (const x of c.quitar) expect(quitarCapitulo(x.antes, x.s), x.nombre).toBe(x.despues);
  const caps = c.navegar.capitulos.map((x) => ({ segundos: x.s, titulo: x.titulo }));
  for (const x of c.navegar.casos) {
    expect(capituloEn(caps, x.s), `${x.s}`).toBe(x.en);
    expect(capituloVecino(caps, x.s, 1), `${x.s} siguiente`).toBe(x.siguiente);
    expect(capituloVecino(caps, x.s, -1), `${x.s} anterior`).toBe(x.anterior);
  }
  expect(capituloEn([], 5)).toBe(-1);
  expect(capituloVecino([], 5, -1)).toBeNull();
});

test('los gustos del reproductor se validan campo a campo', async () => {
  const c = await casos<{
    validar: ({ crudo: string } & ReturnType<typeof validar>)[];
    calidad: { gusto: number; alturas: number[]; da: number }[];
  }>('gustos');
  for (const { crudo, ...da } of c.validar) {
    expect(validar(crudo ? JSON.parse(crudo) : null), crudo).toEqual(da);
  }
  for (const x of c.calidad) expect(calidadPara(x.gusto, x.alturas)).toBe(x.da);
});

test('la cola de «Ver después»', async () => {
  const c = await casos<{
    alternar: { cola: string[]; id: string; da: string[] }[];
    acabar: { cola: string[]; id: string; queda: string[]; siguiente: string | null }[];
  }>('despues');
  for (const x of c.alternar) expect(alternar(x.cola, x.id)).toEqual(x.da);
  for (const x of c.acabar) {
    expect(trasAcabar(x.cola, x.id)).toEqual({ cola: x.queda, siguiente: x.siguiente });
  }
});

test('las notas van por su minuto y salen a texto', async () => {
  const c = await casos<{
    poner: { nombre: string; antes: Nota[]; nota: Nota; despues: Nota[] }[];
    texto: { titulo: string; notas: Nota[]; da: string };
  }>('notas');
  for (const x of c.poner) expect(ponerNota(x.antes, x.nota), x.nombre).toEqual(x.despues);
  expect(aTexto(c.texto.titulo, c.texto.notas)).toBe(c.texto.da);
});

test('las notas son de cada persona y de cada vídeo, y si no caben se dice', () => {
  const datos = new Map<string, string>();
  const almacen = {
    getItem: (k: string) => datos.get(k) ?? null,
    setItem: (k: string, v: string) => void datos.set(k, v),
  };
  const nota = { id: '1', s: 3, texto: 'x' };
  expect(guardarNotas('ana', 'v1', [nota], almacen)).toBe(true);
  expect(guardarNotas('ana', 'v2', [{ ...nota, texto: 'y' }], almacen)).toBe(true);
  expect(leerNotas('ana', 'v1', almacen)).toEqual([nota]);
  expect(leerNotas('luis', 'v1', almacen)).toEqual([]);
  expect(leerNotas(null, 'v1', almacen)).toEqual([]);
  const lleno = {
    ...almacen,
    setItem: () => {
      throw new Error('QuotaExceededError');
    },
  };
  expect(guardarNotas('ana', 'v1', [], lleno)).toBe(false);
  expect(leerNotas('ana', 'v1', almacen)).toEqual([nota]);
});

test('el tramo A–B se marca, vuelve y se quita', async () => {
  type T = { a: number | null; b: number | null };
  const c = await casos<{
    marcar: (T & { s: number; da: T })[];
    vuelta: (T & { s: number; da: number | null })[];
  }>('tramo');
  for (const { a, b, s, da } of c.marcar) expect(marcarTramo({ a, b }, s)).toEqual(da);
  for (const { a, b, s, da } of c.vuelta) expect(vueltaDeTramo({ a, b }, s)).toBe(da);
});

describe('subtítulos propios', () => {
  test('se leen como texto', async () => {
    const c = await casos<{
      leer: { nombre: string; texto: string; frases: Frase[] | null }[];
      en: { frases: Frase[]; casos: { s: number; da: string }[] };
    }>('subtitulos');
    for (const x of c.leer) expect(leerSubtitulos(x.texto), x.nombre).toEqual(x.frases);
    for (const x of c.en.casos) expect(fraseEn(c.en.frases, x.s)).toBe(x.da);
  });
  test('un .srt viejo, en Windows-1252, también', () => {
    expect(decodificar(new Uint8Array([0x61, 0xf1, 0x6f]))).toBe('año');
    expect(decodificar(new TextEncoder().encode('año'))).toBe('año');
  });
});

test('«Mis vídeos» se ordena y se filtra', async () => {
  const c = await casos<{ videos: Video[]; casos: (Filtro & { da: string[] })[] }>('mios');
  for (const x of c.casos) {
    expect(
      ordenarVideos(c.videos, x, 'es').map((v) => v.id),
      JSON.stringify(x),
    ).toEqual(x.da);
  }
});

test('los comentarios se ordenan y se buscan, por hilos enteros', async () => {
  const c = await casos<{
    comentarios: { id: string; body: string; autor: string; en: string; a?: string }[];
    casos: { orden: OrdenDeComentarios; q: string; da: string[] }[];
  }>('comentarios');
  const hilos = enHilos(
    c.comentarios.map(
      (x) =>
        ({
          id: x.id,
          body: x.body,
          author: { sub: x.autor, name: x.autor },
          reply_to: x.a ?? null,
          deleted: false,
          created_at: x.en,
        }) as unknown as Comentario,
    ),
  );
  for (const x of c.casos) {
    expect(
      ordenarHilos(hilos, x.orden, x.q).map((h) => h.raiz.id),
      JSON.stringify(x),
    ).toEqual(x.da);
  }
});

test('las opciones de inserción van validadas, y sin ellas el código no cambia', async () => {
  type O = { inicio: number; autoplay: boolean; bucle: boolean };
  const c = await casos<{
    codigos: (O & { titulo: string; ancho: number; alto: number; w: number; da: string })[];
    leer: (O & { q: string })[];
  }>('insercion');
  for (const x of c.codigos) {
    const url = urlConOpciones('https://x.eu/cast/embed/1', x);
    expect(codigoDeInsercion(url, x.titulo, x.ancho, x.alto, x.w)).toBe(x.da);
  }
  for (const { q, ...da } of c.leer) expect(opcionesDeUrl(new URLSearchParams(q)), q).toEqual(da);
});

test('«Seguir viendo»: lo último primero, sin lo caducado ni lo acabado', () => {
  const dia = 86_400_000;
  const ahora = 1000 * dia;
  const puntos = {
    viejo: { s: 50, t: 100, en: ahora - 91 * dia },
    ayer: { s: 50, t: 100, en: ahora - dia },
    hoy: { s: 20, t: 100, en: ahora - 5 },
    visto: { s: 99, t: 100, en: ahora - 1 },
  };
  expect(empezados(puntos, ahora)).toEqual(['hoy', 'ayer']);
  expect(empezados(olvidar(puntos, 'hoy'), ahora)).toEqual(['ayer']);
});
