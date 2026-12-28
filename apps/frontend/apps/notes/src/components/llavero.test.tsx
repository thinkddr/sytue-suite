/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El cuaderno cifrado que se abre solo (ADR 0100), en la pantalla entera. El llavero es de
 * mentira; el de verdad lo prueba `packages/offline/src/vault/notebook-keys.test.ts`.
 */
import { afterEach, expect, spyOn, test } from 'bun:test';
import { boton, limpiar, montar, nb, nota, texto, until } from './pantalla-de-prueba.js';
import { empaquetar, nuevosParametros } from '../client/crypto.js';
import { Llaves } from '../client/llaves.js';

const frase = 'long password for test';
const espias: { mockRestore: () => void }[] = [];
afterEach(() => {
  for (const e of espias.splice(0)) e.mockRestore();
  limpiar();
});

/** Qué sabe el llavero, y lo que la pantalla le ha dicho. */
function llavero(sabe: { equipo?: CryptoKey; cuenta?: CryptoKey; cerrado?: boolean }) {
  const dicho: string[] = [];
  const p = Llaves.prototype;
  espias.push(
    spyOn(p, 'delEquipo').mockImplementation(() =>
      Promise.resolve({ key: sabe.equipo ?? null, preguntar: !sabe.equipo && !sabe.cerrado }),
    ),
    spyOn(p, 'deLaCuenta').mockImplementation(() => {
      dicho.push('cuenta');
      return Promise.resolve(sabe.cuenta ?? null);
    }),
    spyOn(p, 'recordar').mockImplementation((c) => {
      dicho.push(`recordar ${c.id}`);
      return Promise.resolve();
    }),
    spyOn(p, 'bloquear').mockImplementation((c) => {
      dicho.push(`bloquear ${c.id}`);
      return Promise.resolve();
    }),
  );
  return dicho;
}

async function cifrado() {
  const { key, params } = await nuevosParametros(frase);
  const content_cipher = await empaquetar(key, { title: 'Private plan', content: '<p>body</p>' });
  return {
    key,
    mundo: {
      cuadernos: [nb('nb', 'Secret', { encrypted: true, crypto: params })],
      notas: [nota('n', '', { content: '', content_cipher, data: {} })],
    },
  };
}

test('con la clave en el equipo sale abierto, sin pedir nada y leyendo las notas una vez', async () => {
  const { key, mundo } = await cifrado();
  const dicho = llavero({ equipo: key });
  const llamadas = montar(mundo);
  let cerradoALaVista = false;
  await until(() => {
    cerradoALaVista ||=
      Boolean(document.querySelector('[data-note-id="n"]')) && !texto().includes('Private plan');
    return texto().includes('Private plan');
  }, 'el cuaderno abierto');
  expect(cerradoALaVista).toBe(false);
  expect(document.querySelector('input[type="password"]')).toBeNull();
  // Editable enseguida: mirar si hay algo que cifrar no vuelve a pedir la lista.
  await until(
    () => document.querySelector<HTMLInputElement>('input[name="capture"]')?.disabled === false,
    'la captura activa',
  );
  expect(llamadas.filter((l) => l.path.includes('/notebooks/nb/notes'))).toHaveLength(1);
  expect(dicho).toEqual([]);
});

test('en un equipo nuevo lo abre la cuenta', async () => {
  const { key, mundo } = await cifrado();
  const dicho = llavero({ cuenta: key });
  montar(mundo);
  await until(() => texto().includes('Private plan'), 'el cuaderno abierto');
  expect(dicho).toEqual(['cuenta']);
});

test('bloqueado aquí a propósito, no se busca y pide la contraseña', async () => {
  const { key, mundo } = await cifrado();
  const dicho = llavero({ cuenta: key, cerrado: true });
  montar(mundo);
  await until(() => Boolean(boton('Unlock notebook')), 'el botón de desbloquear');
  await new Promise((r) => setTimeout(r, 50));
  expect(texto()).not.toContain('Private plan');
  expect(dicho).toEqual([]);

  boton('Unlock notebook')!.click();
  await until(() => Boolean(document.querySelector('input[type="password"]')), 'la contraseña');
  const pass = document.querySelector<HTMLInputElement>('input[type="password"]')!;
  pass.value = frase;
  pass.dispatchEvent(new Event('input', { bubbles: true }));
  await new Promise((r) => setTimeout(r, 0));
  document
    .querySelector('#cuaderno-clave')!
    .dispatchEvent(new Event('submit', { bubbles: true, cancelable: true }));
  await until(() => texto().includes('Private plan'), 'el cuaderno abierto');
  expect(dicho).toEqual(['recordar nb']);

  const cerrar = [...document.querySelectorAll('button')].find((b) =>
    b.textContent?.trim().startsWith('Lock'),
  )!;
  cerrar.click();
  await until(() => !texto().includes('Private plan'), 'el cuaderno cerrado');
  expect(dicho).toEqual(['recordar nb', 'bloquear nb']);
});
