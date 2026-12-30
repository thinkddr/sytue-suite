/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La cinta suelta la cámara, el micrófono y la pantalla SIEMPRE: al terminar, al
 * descartar, si no arranca y si se para sola. Ejecutar: `bun test`.
 */
import { afterEach, beforeEach, expect, test } from 'bun:test';
import { grabarFlujo } from './cinta.js';

const antes = Object.getOwnPropertyDescriptor(globalThis, 'MediaRecorder');
let sueltas = 0;
let arranca = true;
let ultima: Falsa;

class Falsa extends EventTarget {
  state = 'inactive';
  mimeType = 'video/webm';
  start(): void {
    if (!arranca) throw new Error('no arranca');
    this.state = 'recording';
  }
  pause(): void {
    this.state = 'paused';
  }
  resume(): void {
    this.state = 'recording';
  }
  trozo(texto: string): void {
    if (this.state === 'paused') return;
    this.dispatchEvent(Object.assign(new Event('dataavailable'), { data: new Blob([texto]) }));
  }
  stop(): void {
    this.state = 'inactive';
    this.trozo('fin');
    this.dispatchEvent(new Event('stop'));
  }
}

const flujo = {
  getTracks: () => [{ stop: () => sueltas++ }, { stop: () => sueltas++ }],
} as unknown as MediaStream;

beforeEach(() => {
  sueltas = 0;
  arranca = true;
  // Una función que devuelve la grabadora: así la prueba se queda con la última creada.
  const crear = function (): Falsa {
    return (ultima = new Falsa());
  };
  Object.defineProperty(globalThis, 'MediaRecorder', { value: crear, configurable: true });
});
afterEach(() => {
  if (antes) Object.defineProperty(globalThis, 'MediaRecorder', antes);
  else Reflect.deleteProperty(globalThis, 'MediaRecorder');
});

test('terminar entrega lo grabado y suelta los dispositivos', async () => {
  const c = grabarFlujo(flujo);
  ultima.trozo('uno ');
  expect(sueltas).toBe(0);
  const b = await c.terminar();
  expect(await b.text()).toBe('uno fin');
  expect(b.type).toStartWith('video/webm');
  expect(sueltas).toBe(2);
});

test('en pausa no graba, y se puede terminar sin seguir', async () => {
  const c = grabarFlujo(flujo);
  c.seguir(); // grabando ya: nada
  ultima.trozo('uno ');
  c.pausar();
  ultima.trozo('esto no ');
  c.seguir();
  ultima.trozo('dos ');
  c.pausar();
  c.pausar();
  expect(sueltas).toBe(0);
  expect(await (await c.terminar()).text()).toBe('uno dos fin');
  c.seguir(); // terminada: nada
  expect(sueltas).toBe(2);
});

test('descartar y no arrancar también los sueltan', () => {
  grabarFlujo(flujo).descartar();
  expect(sueltas).toBe(2);
  arranca = false;
  expect(() => grabarFlujo(flujo)).toThrow('no arranca');
  expect(sueltas).toBe(4);
});

test('si se para sola suelta, avisa y aún entrega lo grabado', async () => {
  let sola = 0;
  const crecido: number[] = [];
  const c = grabarFlujo(flujo, { alPararSola: () => sola++, alCrecer: (n) => crecido.push(n) });
  ultima.trozo('12345');
  ultima.stop();
  expect([sola, sueltas]).toEqual([1, 2]);
  expect(crecido).toEqual([5, 8]);
  expect(await (await c.terminar()).text()).toBe('12345fin');
  expect(sola).toBe(1);
});
