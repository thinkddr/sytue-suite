/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los mismos casos que recorre Fyne (`TestRevisarHTML`, `TestCodigoVerificacion`,
 * `TestPartirOriginal`, `TestTipoDeVista`, `TestEnElDispositivo`): el mismo correo tiene que avisar, copiar y
 * preguntar lo mismo en las dos. Ejecutar: `bun test`.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
if (!GlobalRegistrator.isRegistered) GlobalRegistrator.register();

import { describe, expect, test } from 'bun:test';
import {
  alternarFijada,
  alternarGuardada,
  anotarBusqueda,
  contestado,
  dominiosDeFuera,
  firmaPara,
  leerDelDispositivo,
  normalizarBusquedas,
  normalizarDensidad,
  normalizarFijadas,
  normalizarFirmas,
  normalizarSeguimientos,
  vencidos,
  type Busquedas,
} from '../client/enElDispositivo.js';
import { codigoVerificacion } from './codigoVerificacion.js';
import { partirOriginal } from './original.js';
import { revisarHtml } from './revisarHtml.js';
import { tipoDeVista } from './vistaPrevia.js';

const casos = async <T>(fichero: string): Promise<T> =>
  (await Bun.file(
    new URL(`../../../../../fyne/apps/mail/testdata/${fichero}`, import.meta.url),
  ).json()) as T;

test('enlaces engañosos y píxeles de seguimiento', async () => {
  const lista =
    await casos<{ nombre: string; html: string; enganosos: unknown; rastreadores: number }[]>(
      'revisar-html.json',
    );
  expect(lista.length).toBeGreaterThan(8);
  for (const c of lista)
    expect({ nombre: c.nombre, ...revisarHtml(c.html) }).toEqual({
      nombre: c.nombre,
      enganosos: c.enganosos as never,
      rastreadores: c.rastreadores,
    });
});

test('el código de verificación', async () => {
  const lista =
    await casos<{ nombre: string; asunto: string; texto: string; codigo: string }[]>(
      'codigos.json',
    );
  expect(lista.length).toBeGreaterThan(12);
  for (const c of lista)
    expect([c.nombre, codigoVerificacion(c.asunto, c.texto)]).toEqual([c.nombre, c.codigo]);
});

test('partir el original', async () => {
  const lista = await casos<
    {
      nombre: string;
      datos: string;
      tope: number;
      cabeceras: string;
      cuerpo: string;
      cortado: boolean;
    }[]
  >('original.json');
  for (const { nombre, datos, tope, ...quiero } of lista)
    expect({ nombre, ...partirOriginal(new TextEncoder().encode(datos), tope) }).toEqual({
      nombre,
      ...quiero,
    });
});

test('qué adjuntos se ven y cómo', async () => {
  const lista = await casos<{ nombre: string; tipo: string; vista: string }[]>('vista-previa.json');
  for (const c of lista)
    expect([c.nombre, c.tipo, tipoDeVista(c.nombre, c.tipo) ?? '']).toEqual([
      c.nombre,
      c.tipo,
      c.vista,
    ]);
});

interface Casos {
  fijadas: { nombre: string; fijadas: string[]; hilo: string; queda: string[] | null }[];
  busquedas: {
    nombre: string;
    antes: Busquedas;
    anotar?: string;
    guardar?: string;
    despues: Busquedas;
  }[];
  firmas: { nombre: string; guardado: unknown; de: string; firma: string }[];
  seguimientos: { nombre: string; ahora: string; guardado: unknown; vencidos: string[] }[];
  contestados: {
    nombre: string;
    desde: string;
    mensajes: { de: string; fecha: string }[];
    contestado: boolean;
  }[];
  fuera: {
    nombre: string;
    para: string[];
    propias: string[];
    conocidos: string[];
    fuera: string[];
  }[];
}

describe('lo guardado en el dispositivo', () => {
  test('casos compartidos con Fyne', async () => {
    const c = await casos<Casos>('en-el-dispositivo.json');
    for (const x of c.fijadas)
      expect([x.nombre, alternarFijada(x.fijadas, x.hilo)]).toEqual([x.nombre, x.queda]);
    for (const x of c.busquedas)
      expect([
        x.nombre,
        x.guardar === undefined
          ? anotarBusqueda(x.antes, x.anotar ?? '')
          : alternarGuardada(x.antes, x.guardar),
      ]).toEqual([x.nombre, x.despues]);
    for (const x of c.firmas)
      expect([x.nombre, firmaPara(normalizarFirmas(x.guardado), x.de, 'La de siempre')]).toEqual([
        x.nombre,
        x.firma,
      ]);
    for (const x of c.seguimientos)
      expect([
        x.nombre,
        vencidos(normalizarSeguimientos(x.guardado), Date.parse(x.ahora)).map((s) => s.hilo),
      ]).toEqual([x.nombre, x.vencidos]);
    for (const x of c.contestados)
      expect([
        x.nombre,
        contestado({ hilo: 'h', desde: x.desde, dias: 3 }, x.mensajes, ['yo@acme.eu']),
      ]).toEqual([x.nombre, x.contestado]);
    for (const x of c.fuera)
      expect([x.nombre, dominiosDeFuera(x.para, x.propias, x.conocidos)]).toEqual([
        x.nombre,
        x.fuera,
      ]);
  });

  test('lo roto se lee como nada', () => {
    const roto = { getItem: () => '{no es json', setItem: () => undefined };
    expect(leerDelDispositivo(roto, 'x', normalizarFijadas)).toEqual([]);
    expect(leerDelDispositivo(undefined, 'x', normalizarBusquedas)).toEqual({
      recientes: [],
      guardadas: [],
    });
    expect(normalizarDensidad('apretada')).toBe('comoda');
    expect(normalizarBusquedas({ recientes: 'x', guardadas: [1, 'a', 'a'] })).toEqual({
      recientes: [],
      guardadas: ['a'],
    });
  });
});
