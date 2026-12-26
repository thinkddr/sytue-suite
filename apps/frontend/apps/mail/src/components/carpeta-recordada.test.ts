/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Dónde se abre Mail, contra los vectores COMPARTIDOS con Fyne
 * (apps/fyne/apps/mail/testdata/carpeta-recordada.json, que recorre
 * `TestLaCarpetaRecordadaEsLaDeLaWeb`). Aquí solo se recorren; los casos y su porqué
 * viven en el JSON. Ejecutar: `bun test`.
 *
 * VISTO EN ROJO (2026-12-21): con `aperturaRecordada` abriendo siempre Recibidos, como
 * antes, fallan todos los casos que abren otra carpeta.
 */
import { expect, test } from 'bun:test';
import { readFileSync } from 'node:fs';
import type { ExternalMailAccountSummary } from '@sytue/api-clients';
import { arbolDeBuzones } from './buzones.js';
import {
  aperturaRecordada,
  leerCarpetaRecordada,
  recordarCarpeta,
  type AperturaCorreo,
} from './carpetaRecordada.js';

interface Caso {
  nombre: string;
  guardado: string | null;
  sytue: { id: string; name: string; role?: string }[];
  externas: ExternalMailAccountSummary[] | null;
  esperado: AperturaCorreo | null;
}

const { casos } = JSON.parse(
  readFileSync(
    new URL('../../../../../fyne/apps/mail/testdata/carpeta-recordada.json', import.meta.url),
    'utf8',
  ),
) as { casos: Caso[] };

/** Un almacén en memoria con la clave de la persona `u` de la organización `org`. */
function almacenCon(guardado: string | null): Storage {
  const datos = new Map<string, string>();
  if (guardado !== null) datos.set('sytue.mail.carpeta:org:u', guardado);
  return {
    getItem: (k: string) => datos.get(k) ?? null,
    setItem: (k: string, v: string) => void datos.set(k, v),
  } as Storage;
}

test('hay vectores que recorrer', () => {
  expect(casos.length).toBeGreaterThanOrEqual(15);
});

for (const c of casos) {
  test(c.nombre, () => {
    const sytue = c.sytue.map((s) => ({ ...s, unreadEmails: 0 }));
    const arbol = c.externas ? arbolDeBuzones('es', sytue, c.externas) : null;
    const r = leerCarpetaRecordada(almacenCon(c.guardado), 'u', 'org');
    expect(aperturaRecordada(r, sytue, arbol)).toEqual(c.esperado);
  });
}

test('lo que se elige se lee igual, y es de esa persona y organización', () => {
  const almacen = almacenCon(null);
  recordarCarpeta(almacen, 'u', 'org', { tipo: 'carpeta', cuenta: 'gmail', carpeta: 'SENT' });
  expect(leerCarpetaRecordada(almacen, 'u', 'org')).toEqual({
    tipo: 'carpeta',
    cuenta: 'gmail',
    carpeta: 'SENT',
  });
  expect(leerCarpetaRecordada(almacen, 'otra', 'org')).toBeNull();
  expect(leerCarpetaRecordada(almacen, 'u', undefined)).toBeNull();
});

test('sin almacén no se rompe nada: no hay nada guardado', () => {
  const niega = {
    getItem: () => {
      throw new Error('SecurityError');
    },
    setItem: () => {
      throw new Error('SecurityError');
    },
  } as unknown as Storage;
  recordarCarpeta(niega, 'u', 'org', { tipo: 'buzon', id: 's-sent', rol: 'sent' });
  expect(leerCarpetaRecordada(niega, 'u', 'org')).toBeNull();
  expect(leerCarpetaRecordada(undefined, 'u', 'org')).toBeNull();
});
