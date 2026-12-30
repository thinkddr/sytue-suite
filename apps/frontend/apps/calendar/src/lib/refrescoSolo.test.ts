/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import { afterEach, beforeEach, describe, expect, it, jest } from 'bun:test';
import {
  conservarIguales,
  DATOS_AL_VOLVER_MS,
  LATIDO_DATOS_MS,
  REINTENTO_MS,
  refrescarSolo,
  siCambia,
} from './refrescoSolo.js';

class PaginaDoble extends EventTarget {
  hidden = false;
  poner(hidden: boolean): void {
    this.hidden = hidden;
    this.dispatchEvent(new Event('visibilitychange'));
  }
}

/** Deja correr las promesas pendientes (los relojes son de mentira; las promesas, no). */
const asentar = async () => {
  for (let i = 0; i < 6; i++) await Promise.resolve();
};

function montar() {
  const pagina = new PaginaDoble();
  const e = { ocupada: false, leidoEn: Date.now(), lecturas: 0, vale: true, falla: false };
  let soltar: (() => void) | null = null;
  let retener = false;
  const solo = refrescarSolo(
    {
      leer: async () => {
        e.lecturas++;
        if (retener) await new Promise<void>((ok) => (soltar = ok));
        if (e.falla) throw new Error('503');
        if (e.vale) e.leidoEn = Date.now();
        return e.vale;
      },
      ocupada: () => e.ocupada,
      leidoEn: () => e.leidoEn,
    },
    pagina as unknown as Document,
  );
  return {
    e,
    pagina,
    solo,
    retener: () => (retener = true),
    soltar: () => {
      retener = false;
      soltar?.();
    },
  };
}

// VISTO EN ROJO quitando, uno a uno, `pagina.hidden`, `fuente.ocupada()`, `enVuelo`, el
// `if (!vale) aplazar()`, el latido y lo que limpia `parar`.
describe('el calendario se pone al día solo', () => {
  beforeEach(() => {
    jest.useFakeTimers({ now: Date.parse('2026-11-06T18:36:00Z') });
  });
  afterEach(() => {
    jest.useRealTimers();
  });

  it('una señal relee en el acto', async () => {
    const { e, solo } = montar();
    solo.pedir();
    await asentar();
    expect(e.lecturas).toBe(1);
    solo.parar();
  });

  it('con algo a medias espera, y varias señales son una sola lectura', async () => {
    const { e, solo } = montar();
    e.ocupada = true;
    solo.pedir();
    solo.pedir();
    jest.advanceTimersByTime(REINTENTO_MS);
    expect(e.lecturas).toBe(0);
    e.ocupada = false;
    jest.advanceTimersByTime(REINTENTO_MS);
    await asentar();
    expect(e.lecturas).toBe(1);
    jest.advanceTimersByTime(10 * REINTENTO_MS);
    expect(e.lecturas).toBe(1);
    solo.parar();
  });

  it('una señal con otra lectura en vuelo no la dobla, pero tampoco se pierde', async () => {
    const m = montar();
    m.retener();
    m.solo.pedir();
    m.solo.pedir();
    expect(m.e.lecturas).toBe(1);
    m.soltar();
    await asentar();
    jest.advanceTimersByTime(REINTENTO_MS);
    await asentar();
    expect(m.e.lecturas).toBe(2);
    m.solo.parar();
  });

  it('lo leído que ya no vale se vuelve a leer; un fallo, no', async () => {
    const { e, solo } = montar();
    e.vale = false;
    solo.pedir();
    await asentar();
    e.vale = true;
    jest.advanceTimersByTime(REINTENTO_MS);
    await asentar();
    expect(e.lecturas).toBe(2);
    e.falla = true;
    solo.pedir();
    await asentar();
    jest.advanceTimersByTime(10 * REINTENTO_MS);
    await asentar();
    expect(e.lecturas).toBe(3);
    solo.parar();
  });

  it('oculta no pide nada: lo hace una vez al volver', async () => {
    const { e, pagina, solo } = montar();
    pagina.poner(true);
    solo.pedir();
    solo.pedir();
    jest.advanceTimersByTime(3 * LATIDO_DATOS_MS);
    await asentar();
    expect(e.lecturas).toBe(0);
    pagina.poner(false);
    await asentar();
    expect(e.lecturas).toBe(1);
    pagina.poner(true);
    pagina.poner(false); // ida y vuelta, con los datos de ahora mismo
    await asentar();
    expect(e.lecturas).toBe(1);
    pagina.poner(true);
    jest.advanceTimersByTime(DATOS_AL_VOLVER_MS);
    pagina.poner(false);
    await asentar();
    expect(e.lecturas).toBe(2);
    solo.parar();
  });

  it('sin que nadie avise, relee cada cinco minutos, y parado no hace nada', async () => {
    const { e, pagina, solo } = montar();
    jest.advanceTimersByTime(LATIDO_DATOS_MS - 1000);
    await asentar();
    expect(e.lecturas).toBe(0);
    jest.advanceTimersByTime(1000);
    await asentar();
    expect(e.lecturas).toBe(1);
    solo.parar();
    solo.pedir();
    jest.advanceTimersByTime(2 * LATIDO_DATOS_MS);
    pagina.poner(false);
    await asentar();
    expect(e.lecturas).toBe(1);
  });
});

describe('solo se cambia lo que ha cambiado', () => {
  it('lo igual conserva su identidad', () => {
    const antes = { a: [{ uid: '1' }], b: [{ uid: '2' }] };
    expect(conservarIguales(antes, structuredClone(antes))).toBe(antes);
    const otro = conservarIguales(antes, { a: [{ uid: '1' }], b: [{ uid: '3' }] });
    expect(otro).not.toBe(antes);
    expect(otro['a']).toBe(antes.a);
    expect(otro['b']).toEqual([{ uid: '3' }]);
    expect(conservarIguales(antes, { a: [{ uid: '1' }] })).toEqual({ a: [{ uid: '1' }] });
    expect(siCambia(antes, structuredClone(antes))).toBe(antes);
  });
});
