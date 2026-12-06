/**
 * PEDIDO (2026-12-05, «Aplica 20 mejoras visuales y de funcionalidades en notepads,
 * calendar, drive y en mail»): lo que ya pasó se pinta en tenue. Aquí se guarda CUÁNDO
 * termina un evento, que es lo que decide el tenue: el DTEND exclusivo del día completo
 * (un congreso del 8 al 10 sigue vivo el 10 por la tarde), el evento sin fin y el aviso
 * para repintar justo cuando algo termina, no cada minuto.
 *
 * Ejecutar: `bun test`.
 */
import { describe, expect, test } from 'bun:test';
import { finDelEvento, msHastaElProximoFin, yaTermino } from './apagados.js';

const ev = (start: string, end?: string) => ({ start, ical: '', ...(end ? { end } : {}) });

describe('yaTermino', () => {
  test('un evento con hora termina en su DTEND', () => {
    const reunion = ev('20261205T090000', '20261205T100000');
    expect(yaTermino(reunion, new Date(2026, 11, 5, 9, 59))).toBe(false);
    expect(yaTermino(reunion, new Date(2026, 11, 5, 10, 0))).toBe(true);
  });

  test('el DTEND de un día completo es exclusivo: el último día sigue vivo', () => {
    const congreso = ev('20261208', '20261211'); // del 8 al 10
    expect(yaTermino(congreso, new Date(2026, 11, 10, 18, 0))).toBe(false);
    expect(yaTermino(congreso, new Date(2026, 11, 11, 0, 0))).toBe(true);
  });

  test('un día completo sin fin dura su día', () => {
    expect(finDelEvento(ev('20261205'))).toEqual(new Date(2026, 11, 6));
  });

  test('uno con hora y sin fin acaba al empezar', () => {
    expect(finDelEvento(ev('20261205T090000'))).toEqual(new Date(2026, 11, 5, 9, 0));
  });

  test('con el fin antes del inicio cuenta el inicio, no un fin imposible', () => {
    expect(finDelEvento(ev('20261205', '20261204'))).toEqual(new Date(2026, 11, 6));
  });

  test('un inicio ilegible no apaga nada', () => {
    expect(yaTermino(ev('mañana'), new Date(2099, 0, 1))).toBe(false);
  });
});

describe('msHastaElProximoFin', () => {
  test('es lo que falta para el fin más cercano que aún no llegó', () => {
    const ahora = new Date(2026, 11, 5, 9, 30);
    const ms = msHastaElProximoFin(
      [
        ev('20261205T080000', '20261205T090000'), // ya terminó
        ev('20261205T090000', '20261205T120000'),
        ev('20261205T090000', '20261205T100000'),
      ],
      ahora,
    );
    expect(ms).toBe(30 * 60_000);
  });

  test('sin nada por terminar, null: no hay que volver a mirar', () => {
    expect(msHastaElProximoFin([ev('20261201T080000', '20261201T090000')], new Date())).toBeNull();
  });
});
