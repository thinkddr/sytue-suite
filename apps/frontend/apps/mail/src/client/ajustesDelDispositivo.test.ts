/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * «Deshacer el envío» y «Lectura» guardados en el dispositivo, con el correo en la
 * bóveda (`ajustesDelDispositivo.ts`). La app entera se prueba en
 * `components/ajustes-boveda.test.tsx`; aquí, lo que allí no se ve: de quién es lo
 * guardado y qué se hace con lo que no es una opción. Ejecutar: `bun test`.
 */
import { expect, test } from 'bun:test';
import {
  AJUSTES_DE_LA_CUENTA,
  ajustesDeEnvioYLectura,
  ajustesDelDispositivo,
} from './ajustesDelDispositivo.js';

/** Un `localStorage` en memoria. */
function almacen(): Pick<Storage, 'getItem' | 'setItem'> & { datos: Map<string, string> } {
  const datos = new Map<string, string>();
  return {
    datos,
    getItem: (k) => datos.get(k) ?? null,
    setItem: (k, v) => void datos.set(k, v),
  };
}

// VISTO EN ROJO (2026-12-06), con la clave sin persona ni organización (solo el nombre
// base): Bea, en la misma organización, se encontró los 30 s de Ana (`expected 10,
// received 30`).
test('en un navegador con dos cuentas, lo que elige una no se lo encuentra la otra', async () => {
  const a = almacen();
  await ajustesDelDispositivo(a, 'ana', 'acme').saveUndoSend(30);
  await ajustesDelDispositivo(a, 'ana', 'acme').saveReadingPrefs({
    autoAdvance: 'list',
    swipeRight: 'read',
    swipeLeft: 'none',
  });
  expect(await ajustesDelDispositivo(a, 'ana', 'acme').getUndoSend()).toBe(30);
  expect(await ajustesDelDispositivo(a, 'bea', 'acme').getUndoSend()).toBe(10);
  // La misma persona en otra organización tampoco.
  expect(await ajustesDelDispositivo(a, 'ana', 'otra').getUndoSend()).toBe(10);
  expect((await ajustesDelDispositivo(a, 'bea', 'acme').getReadingPrefs()).autoAdvance).toBe(
    'older',
  );
});

// VISTO EN ROJO (2026-12-06), leyendo sin normalizar (`Number(guardado)` y el JSON tal
// cual): la ventana guardada como «mucho» salió `NaN` en vez de 10.
test('lo guardado que no es una opción se queda en lo de por defecto', async () => {
  const a = almacen();
  const mio = ajustesDelDispositivo(a, 'ana', undefined);
  a.datos.set('sytue.mail.undoSend::ana', 'mucho');
  a.datos.set('sytue.mail.lectura::ana', '{"autoAdvance":"sideways"}');
  expect(await mio.getUndoSend()).toBe(10);
  expect(await mio.getReadingPrefs()).toEqual({
    autoAdvance: 'older',
    swipeRight: 'archive',
    swipeLeft: 'trash',
  });
  a.datos.set('sytue.mail.lectura::ana', '{roto');
  expect((await mio.getReadingPrefs()).autoAdvance).toBe('older');
});

// VISTO EN ROJO (2026-12-06), con `guardar` devolviendo `{ ok: true }` sin almacén:
// «Expected promise that rejects / Received promise that resolved». La app habría dicho
// «guardada» de una ventana que se olvida al recargar.
test('sin almacén, o si el navegador lo rechaza, guardar falla para que la app vuelva atrás', async () => {
  await expect(ajustesDelDispositivo(undefined, 'ana', 'acme').saveUndoSend(5)).rejects.toThrow();
  const lleno = {
    getItem: () => null,
    setItem: () => {
      throw new Error('QuotaExceededError');
    },
  };
  await expect(ajustesDelDispositivo(lleno, 'ana', 'acme').saveUndoSend(5)).rejects.toThrow();
  // Y leer sin almacén da las de por defecto, sin lanzar.
  expect(await ajustesDelDispositivo(undefined, 'ana', 'acme').getUndoSend()).toBe(10);
});

// VISTO EN ROJO (2026-12-06), con la condición invertida (`!enBoveda`): sin la bóveda
// devolvió las del dispositivo y no `AJUSTES_DE_LA_CUENTA`.
test('sin la bóveda son las de la cuenta, en el servicio', () => {
  expect(ajustesDeEnvioYLectura(false, 'ana', 'acme')).toBe(AJUSTES_DE_LA_CUENTA);
  expect(ajustesDeEnvioYLectura(true, 'ana', 'acme').enEsteDispositivo).toBe(true);
});
