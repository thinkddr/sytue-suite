/* SPDX-License-Identifier: Apache-2.0 */
/* El micrófono se suelta siempre: al terminar, al descartar, si la grabadora no arranca y
 * aunque lo grabado no se pueda convertir. */
import { afterEach, beforeEach, expect, test } from 'bun:test';
import { empezarAGrabar } from './grabadora.js';

const antes = {
  MediaRecorder: Object.getOwnPropertyDescriptor(globalThis, 'MediaRecorder'),
  OfflineAudioContext: Object.getOwnPropertyDescriptor(globalThis, 'OfflineAudioContext'),
  mediaDevices: Object.getOwnPropertyDescriptor(navigator, 'mediaDevices'),
};
let paradas = 0;
let arranca = true;
let convierte = true;

class Cinta extends EventTarget {
  state = 'inactive';
  start(): void {
    if (!arranca) throw new Error('no arranca');
    this.state = 'recording';
  }
  stop(): void {
    this.state = 'inactive';
    this.dispatchEvent(Object.assign(new Event('dataavailable'), { data: new Blob(['x']) }));
    this.dispatchEvent(new Event('stop'));
  }
}

class Contexto {
  async decodeAudioData(): Promise<unknown> {
    if (!convierte) throw new Error('no se entiende');
    return { length: 2, numberOfChannels: 1, getChannelData: () => new Float32Array([0, 0.5]) };
  }
}

const poner = (o: object, nombre: string, value: unknown): void => {
  Object.defineProperty(o, nombre, { value, configurable: true, writable: true });
};

beforeEach(() => {
  paradas = 0;
  arranca = convierte = true;
  const pista = { stop: () => paradas++ };
  poner(globalThis, 'MediaRecorder', Cinta);
  poner(globalThis, 'OfflineAudioContext', Contexto);
  poner(navigator, 'mediaDevices', {
    getUserMedia: async () => ({ getTracks: () => [pista] }),
  });
});

afterEach(() => {
  const devolver = (o: object, nombre: string, d?: PropertyDescriptor): void => {
    if (d) Object.defineProperty(o, nombre, d);
    else Reflect.deleteProperty(o, nombre);
  };
  devolver(globalThis, 'MediaRecorder', antes.MediaRecorder);
  devolver(globalThis, 'OfflineAudioContext', antes.OfflineAudioContext);
  devolver(navigator, 'mediaDevices', antes.mediaDevices);
});

test('terminar entrega un WAV y suelta el micrófono', async () => {
  const g = await empezarAGrabar();
  expect(paradas).toBe(0);
  const f = await g.terminar();
  expect(paradas).toBe(1);
  expect(f.type).toBe('audio/wav');
  expect(await f.slice(0, 4).text()).toBe('RIFF');
});

test('descartar, no arrancar y no poder convertir también lo sueltan', async () => {
  (await empezarAGrabar()).descartar();
  expect(paradas).toBe(1);

  arranca = false;
  await expect(empezarAGrabar()).rejects.toThrow('no arranca');
  expect(paradas).toBe(2);

  arranca = true;
  convierte = false;
  await expect((await empezarAGrabar()).terminar()).rejects.toThrow('no se entiende');
  expect(paradas).toBe(3);
});
