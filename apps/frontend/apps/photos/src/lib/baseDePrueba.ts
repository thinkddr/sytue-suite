/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Un IndexedDB de mentira, en memoria: lo justo para guardar un valor por clave. Las transacciones que
 * escriben van de una en una y acaban cuando se quedan sin pedidos, como en el de verdad. Solo lo usan
 * las pruebas.
 */
import { afterAll, beforeAll, beforeEach } from 'bun:test';

interface Peticion {
  result?: unknown;
  error: Error | null;
  onsuccess?: () => void;
  onerror?: () => void;
  onupgradeneeded?: () => void;
}

let enCurso = 0;
/** Hay algo a medio leer o escribir. */
export const baseOcupada = () => enCurso > 0;

export function baseDePrueba() {
  const base: {
    /** Lo guardado: `almacén/clave`. */
    guardado: Map<string, unknown>;
    /** Sin almacenamiento, no se abre. */
    falla: boolean;
  } = { guardado: new Map(), falla: false };
  let almacenes = new Set<string>();
  let turno = Promise.resolve();

  function transaccion(almacen: string) {
    const tx: { error: Error | null; oncomplete?: () => void; onabort?: () => void } = {
      error: null,
    };
    let pendientes = 0;
    let empezar = (): void => undefined;
    let acabar = (): void => undefined;
    const antes = turno;
    const suTurno = new Promise<void>((si) => (empezar = si));
    turno = new Promise<void>((si) => (acabar = si));
    void antes.then(empezar);
    const pedir = (hacer: () => unknown): Peticion => {
      const p: Peticion = { error: null };
      pendientes += 1;
      enCurso += 1;
      void suTurno.then(async () => {
        p.result = hacer();
        p.onsuccess?.();
        // Lo que se pida al recibir esto es de la misma transacción.
        await new Promise((si) => setTimeout(si, 0));
        pendientes -= 1;
        enCurso -= 1;
        if (pendientes > 0) return;
        tx.oncomplete?.();
        acabar();
      });
      return p;
    };
    if (!almacenes.has(almacen)) throw new Error(`no hay almacén ${almacen}`);
    return Object.assign(tx, {
      objectStore: (n: string) => ({
        get: (k: string) => pedir(() => structuredClone(base.guardado.get(`${n}/${k}`))),
        put: (v: unknown, k: string) =>
          pedir(() => base.guardado.set(`${n}/${k}`, structuredClone(v))),
      }),
    });
  }

  const falso = {
    open: (): Peticion => {
      const p: Peticion = { error: null };
      queueMicrotask(() => {
        if (base.falla) {
          p.error = new Error('sin almacenamiento');
          p.onerror?.();
          return;
        }
        p.result = {
          createObjectStore: (n: string) => almacenes.add(n),
          transaction: transaccion,
          close: () => undefined,
        };
        if (almacenes.size === 0) p.onupgradeneeded?.();
        p.onsuccess?.();
      });
      return p;
    },
  };
  const global = globalThis as { indexedDB?: unknown };
  let antes: unknown;
  beforeAll(() => {
    antes = global.indexedDB;
    global.indexedDB = falso;
  });
  beforeEach(() => {
    Object.assign(base, { guardado: new Map(), falla: false });
    almacenes = new Set();
  });
  afterAll(() => {
    global.indexedDB = antes;
  });
  return base;
}
