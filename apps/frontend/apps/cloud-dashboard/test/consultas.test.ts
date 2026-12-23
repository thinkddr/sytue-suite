/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las consultas de cada persona: con tope, sin secretos, y fuera al cerrar sesión.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { beforeEach, expect, test } from 'bun:test';
import {
  MAX_GUARDADAS,
  MAX_HISTORIAL,
  anotar,
  guardarConsulta,
  leerGuardadas,
  leerHistorial,
  llevaSecreto,
  olvidarConsultas,
  quitarGuardada,
  vaciar,
} from '../src/lib/consultas.js';

if (typeof document === 'undefined') GlobalRegistrator.register();
beforeEach(() => localStorage.clear());

const ANA = { sujeto: 'ana', proyecto: 'p1' };

test('el historial sube la repetida y tiene tope', () => {
  for (let i = 0; i < MAX_HISTORIAL + 5; i++) anotar(ANA, `select ${i}`);
  expect(leerHistorial(ANA)).toHaveLength(MAX_HISTORIAL);
  anotar(ANA, ' select 10 ');
  expect(leerHistorial(ANA)[0]).toBe('select 10');
  expect(leerHistorial(ANA)).toHaveLength(MAX_HISTORIAL);
});

test('una consulta con contraseña o cadena de conexión no toca el almacenamiento', () => {
  for (const sql of [
    "alter role x with PASSWORD 'abc'",
    "select dblink('postgres://yo:clave@host/db', 'select 1')",
    "create user mapping for x server y options (user 'a', password 'b')",
  ]) {
    expect(llevaSecreto(sql)).toBe(true);
    anotar(ANA, sql);
    expect(guardarConsulta(ANA, { nombre: 'x', sql })).toBeNull();
  }
  expect(localStorage.length).toBe(0);
  expect(llevaSecreto('select password_hash_version from users')).toBe(false);
});

test('las guardadas: el mismo nombre sustituye, y con el cajón lleno lo dice', () => {
  guardarConsulta(ANA, { nombre: 'altas', sql: 'select 1' });
  expect(guardarConsulta(ANA, { nombre: ' altas ', sql: 'select 2' })).toEqual([
    { nombre: 'altas', sql: 'select 2' },
  ]);
  expect(quitarGuardada(ANA, 'altas')).toEqual([]);
  for (let i = 0; i < MAX_GUARDADAS; i++)
    guardarConsulta(ANA, { nombre: `n${i}`, sql: 'select 1' });
  expect(guardarConsulta(ANA, { nombre: 'una más', sql: 'select 1' })).toBeNull();
  expect(leerGuardadas(ANA)).toHaveLength(MAX_GUARDADAS);
});

test('cada persona y cada proyecto, lo suyo; y se borra al salir', () => {
  const [otroProyecto, bruno] = [
    { sujeto: 'ana', proyecto: 'p2' },
    { sujeto: 'bruno', proyecto: 'p1' },
  ];
  for (const d of [ANA, otroProyecto, bruno]) anotar(d, `select '${d.sujeto}'`);
  localStorage.setItem('ajena', '1');

  vaciar(ANA);
  expect(leerHistorial(ANA)).toEqual([]);
  expect(leerHistorial(otroProyecto)).toHaveLength(1);

  // Entra Ana: lo de Bruno, que cerró el navegador sin salir, desaparece.
  olvidarConsultas('ana');
  expect(leerHistorial(bruno)).toEqual([]);
  expect(leerHistorial(otroProyecto)).toHaveLength(1);

  olvidarConsultas(null);
  expect(Object.keys(localStorage)).toEqual(['ajena']);
});

test('lo que escribió otra versión no rompe la lista', () => {
  localStorage.setItem('sytue-cloud:sql:ana:p1:guardadas', '[1,{"nombre":"a"},null]');
  localStorage.setItem('sytue-cloud:sql:ana:p1:historial', '{no es json');
  expect(leerGuardadas(ANA)).toEqual([]);
  expect(leerHistorial(ANA)).toEqual([]);
});
