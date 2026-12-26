/* SPDX-License-Identifier: Apache-2.0 */
import { afterEach, beforeEach, describe, expect, jest, test } from 'bun:test';
import { borradosPendientes } from './borradoPendiente.js';
import { buscarFecha, limitesDelDia } from './irAFecha.js';
import { aPcm16, nombreDeVoz } from './voz.js';

describe('deshacer un borrado', () => {
  beforeEach(() => {
    jest.useFakeTimers();
  });
  afterEach(() => {
    jest.useRealTimers();
  });

  function cola() {
    const borrados: string[] = [];
    let vistos: string[] = [];
    const c = borradosPendientes(
      (id) => borrados.push(id),
      (ids) => (vistos = [...ids]),
      1000,
    );
    return { c, borrados, vistos: () => vistos };
  }

  test('sale solo al acabar el plazo, y una vez', () => {
    const { c, borrados, vistos } = cola();
    c.pedir('a');
    c.pedir('a');
    expect(vistos()).toEqual(['a']);
    jest.advanceTimersByTime(999);
    expect(borrados).toEqual([]);
    jest.advanceTimersByTime(1);
    expect(borrados).toEqual(['a']);
    expect(vistos()).toEqual([]);
    jest.advanceTimersByTime(5000);
    expect(borrados).toEqual(['a']);
  });

  test('deshecho a tiempo no sale nunca; tarde, lo dice', () => {
    const { c, borrados, vistos } = cola();
    c.pedir('a');
    expect(c.deshacer('a')).toBe(true);
    expect(vistos()).toEqual([]);
    jest.advanceTimersByTime(5000);
    expect(borrados).toEqual([]);
    c.pedir('b');
    jest.advanceTimersByTime(1000);
    expect(c.deshacer('b')).toBe(false);
  });

  test('al cerrar la pestaña se mandan ya todos', () => {
    const { c, borrados, vistos } = cola();
    c.pedir('a');
    c.pedir('b');
    c.vaciar();
    expect(borrados).toEqual(['a', 'b']);
    expect(vistos()).toEqual([]);
  });
});

describe('ir a una fecha', () => {
  const m = (id: string, createdAt: string) => ({ id, createdAt });
  const todos = [
    m('a', '2026-12-01T10:00:00.000Z'),
    m('b', '2026-12-03T10:00:00.000Z'),
    m('c', '2026-12-03T11:00:00.000Z'),
    m('d', '2026-12-09T11:00:00.000Z'),
  ];
  const antesDe = async (cuando: string) => todos.filter((x) => x.createdAt < cuando).slice(-2);
  const alrededor = async (id: string) => {
    const i = todos.findIndex((x) => x.id === id);
    return todos.slice(Math.max(0, i - 1), i + 2);
  };
  const ir = (dia: string) =>
    buscarFecha(
      Date.parse(`${dia}T00:00:00Z`),
      Date.parse(`${dia}T00:00:00Z`) + 86_400_000,
      antesDe,
      alrededor,
    );

  test('el primero de ese día, o el siguiente si ese día no hubo', async () => {
    expect((await ir('2026-12-03'))?.id).toBe('b');
    expect((await ir('2026-12-05'))?.id).toBe('d');
  });
  test('el día en que empezó el canal es su primer mensaje', async () => {
    expect((await ir('2026-12-01'))?.id).toBe('a');
  });
  test('después del último, el último; antes de todo, ninguno', async () => {
    expect((await ir('2026-12-20'))?.id).toBe('d');
    expect(await ir('2026-11-01')).toBeNull();
  });
  test('los límites de un día de cambio de hora no son 24 horas a ciegas', () => {
    const l = limitesDelDia('2026-03-29')!;
    expect(new Date(l.fin).getHours()).toBe(0);
    expect(limitesDelDia('')).toBeNull();
  });
});

test('la voz: recorte a 16 bits y nombre del fichero', () => {
  expect([...aPcm16(Float32Array.from([0, 1, -1, 2]))]).toEqual([0, 32767, -32767, 32767]);
  expect(nombreDeVoz(new Date(2026, 11, 22, 9, 5))).toBe('audio-2026-12-22-0905.wav');
});
