/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Un núcleo de Go de mentira que apunta lo que se le pide. El de verdad lo arranca
 * `test/e2e/photos-nucleo.mjs`. Solo lo usan las pruebas.
 */
import { afterAll, afterEach, beforeAll, beforeEach } from 'bun:test';
import { cerrarNucleo } from './nucleo.js';

type Pedido = Record<string, unknown> & { operation: string; foto: string };

export function motorDePrueba() {
  const motor: {
    pedidos: Pedido[];
    /** Cuántas veces ha arrancado. */
    arranques: number;
    /** La operación que se rechaza. */
    falla: string;
    /** Lo que contesta a cada una, o cómo lo saca de lo que se pide; a las demás, un píxel. */
    contesta: Record<string, unknown>;
    /** Hasta cuándo no contesta. */
    espera?: Promise<void> | undefined;
  } = { pedidos: [], arranques: 0, falla: '', contesta: {} };
  class Motor {
    onmessage: ((e: MessageEvent) => void) | null = null;
    constructor() {
      motor.arranques += 1;
    }
    postMessage(m: { type?: string; module?: string; id?: number; request?: Pedido }): void {
      const manda = (data: unknown) => {
        const { espera = Promise.resolve() } = motor;
        void espera.then(() => this.onmessage?.({ data } as MessageEvent));
      };
      if (m.type === 'initialize') manda({ type: 'ready', module_id: m.module });
      if (!m.request) return;
      motor.pedidos.push(m.request);
      const suya = motor.contesta[m.request.operation];
      manda({
        type: 'result',
        id: m.id,
        ok: m.request.operation !== motor.falla,
        value: (typeof suya === 'function'
          ? (suya as (p: Pedido) => unknown)(m.request)
          : suya) ?? {
          pixeles: new Uint8Array([1, 2, 3, 4]),
          ancho: 1,
          alto: 1,
        },
      });
    }
    terminate(): void {}
  }
  const global = globalThis as { Worker?: unknown; location?: unknown };
  let antes: { Worker?: unknown; location?: unknown };
  beforeAll(() => {
    antes = { Worker: global.Worker, location: global.location };
    global.Worker = Motor;
    global.location ??= { origin: 'https://photos.sytue.test' };
  });
  afterAll(() => {
    Object.assign(global, antes);
  });
  beforeEach(() => {
    Object.assign(motor, { pedidos: [], arranques: 0, falla: '', contesta: {}, espera: undefined });
  });
  afterEach(cerrarNucleo);
  return motor;
}
