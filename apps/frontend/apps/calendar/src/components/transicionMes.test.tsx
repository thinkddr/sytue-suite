/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Transición visual al cambiar de periodo según la vista (pareja en Fyne: transicionmes_test.go).
 *
 * Verifica:
 * 1. La lógica pura (`indiceMes`, `indiceDia`, `indicePeriodo`, `unidadDeVista`,
 *    `direccionPeriodo`, `siguienteTransicionPeriodo`, `claseTransicionMes`).
 * 2. Todas las vistas principales (`CalendarGrid` en mes, semana, 3 días, día y agenda;
 *    `TimeGrid` en teléfono; `MesCompacto` hoja mensual/semanal + lista del día) y el
 *    mini-mes lateral (`MiniMonth`): dirección según la unidad de la vista, alternancia
 *    `-a`/`-b` en pulsaciones rápidas sin desmontar el DOM, ausencia de transición al
 *    montar, dentro del mismo periodo, al cambiar de vista o al filtrar en agenda, y
 *    limpieza al `animationend` propio (ignorando burbujeo de hijos).
 * 3. El contrato CSS en `styles/app.css`: 200ms, 24px / 12px, `--ease-standard` y
 *    `prefers-reduced-motion: reduce`.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { readFileSync } from 'node:fs';
import { afterAll, afterEach, describe, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import { useT as traductor } from '../i18n/index.js';
import { MiniMonth } from './CalendarApp.js';
import { CalendarGrid } from './CalendarGrid.js';
import { MesCompacto } from './MesCompacto.js';
import { TimeGrid } from './TimeGrid.js';
import type { PosicionAsa } from './asaMes.js';
import { startOfWeek, type ViewMode } from './dates.js';
import {
  claseTransicionMes,
  direccionMes,
  direccionPeriodo,
  indiceDia,
  indiceMes,
  indicePeriodo,
  siguienteTransicionMes,
  siguienteTransicionPeriodo,
  unidadDeVista,
} from './transicionMes.js';

const registrado = typeof document === 'undefined';
if (registrado) GlobalRegistrator.register();
afterEach(() => {
  render(null, document.body);
});
afterAll(async () => {
  if (registrado) await GlobalRegistrator.unregister();
});

const t = traductor('es');
const HOY = new Date(2026, 10, 6, 12);

function finAnimacion(el: Element): void {
  act(() => {
    el.dispatchEvent(new Event('animationend', { bubbles: true }));
  });
}

describe('lógica pura de transición de periodo', () => {
  test('indiceMes, indiceDia, indicePeriodo y direccionPeriodo comparan según unidad', () => {
    expect(indiceMes(new Date(2026, 0, 1))).toBe(2026 * 12);
    expect(indiceMes(new Date(2026, 11, 31))).toBe(2026 * 12 + 11);
    expect(direccionMes(new Date(2026, 10, 1), new Date(2026, 10, 30))).toBe(0);
    expect(direccionMes(new Date(2026, 10, 30), new Date(2026, 11, 1))).toBe(1);
    expect(direccionMes(new Date(2026, 11, 1), new Date(2027, 0, 1))).toBe(1);
    expect(direccionMes(new Date(2026, 0, 1), new Date(2025, 11, 31))).toBe(-1);

    // Días (inmune a cambio de hora DST en octubre/marzo).
    const sab = new Date(2026, 9, 24, 12);
    const dom = new Date(2026, 9, 25, 12);
    expect(indiceDia(dom) - indiceDia(sab)).toBe(1);
    expect(direccionPeriodo(sab, dom, 'dia')).toBe(1);
    expect(direccionPeriodo(dom, sab, 'dia')).toBe(-1);
    expect(direccionPeriodo(new Date(2026, 9, 24, 8), new Date(2026, 9, 24, 22), 'dia')).toBe(0);

    // Semanas: mismo lunes = 0; semana siguiente = +1; semana anterior = -1.
    const lunes = startOfWeek(new Date(2026, 10, 11, 12));
    const miercoles = new Date(lunes.getFullYear(), lunes.getMonth(), lunes.getDate() + 2, 12);
    const sigLunes = new Date(lunes.getFullYear(), lunes.getMonth(), lunes.getDate() + 7, 12);
    const antDomingo = new Date(lunes.getFullYear(), lunes.getMonth(), lunes.getDate() - 1, 12);
    expect(indicePeriodo(lunes, 'semana')).toBe(indicePeriodo(miercoles, 'semana'));
    expect(direccionPeriodo(lunes, miercoles, 'semana')).toBe(0);
    expect(direccionPeriodo(lunes, sigLunes, 'semana')).toBe(1);
    expect(direccionPeriodo(lunes, antDomingo, 'semana')).toBe(-1);

    expect(unidadDeVista('month')).toBe('mes');
    expect(unidadDeVista('week')).toBe('semana');
    expect(unidadDeVista('days')).toBe('dia');
    expect(unidadDeVista('day')).toBe('dia');
    expect(unidadDeVista('agenda')).toBe('dia');
  });

  test('siguienteTransicionPeriodo y claseTransicionMes alternan -a/-b y respetan cambios de vista', () => {
    const nov = indiceMes(new Date(2026, 10, 1));
    const dic = indiceMes(new Date(2026, 11, 1));
    const ene = indiceMes(new Date(2027, 0, 1));

    const inicial = { mes: nov, activa: true, dir: 0 as const, paso: 0 };
    expect(siguienteTransicionMes(inicial, nov, true)).toBe(inicial);

    const s1 = siguienteTransicionMes(inicial, dic, true);
    expect(s1).toEqual({ mes: dic, activa: true, dir: 1, paso: 1 });
    expect(claseTransicionMes('mes', s1.dir, s1.paso)).toBe('sytue-cal-mes-sig-b');

    const s2 = siguienteTransicionMes(s1, ene, true);
    expect(s2).toEqual({ mes: ene, activa: true, dir: 1, paso: 2 });
    expect(claseTransicionMes('mes', s2.dir, s2.paso)).toBe('sytue-cal-mes-sig-a');

    const s3 = siguienteTransicionMes(s2, dic, true);
    expect(s3).toEqual({ mes: dic, activa: true, dir: -1, paso: 3 });
    expect(claseTransicionMes('minimes', s3.dir, s3.paso)).toBe('sytue-cal-minimes-ant-b');

    // Salir de mes limpia; volver a entrar sincroniza sin animar.
    const fuera = siguienteTransicionMes(s3, dic, false);
    expect(fuera.dir).toBe(0);
    expect(fuera.activa).toBe(false);
    const vuelta = siguienteTransicionMes(fuera, ene, true);
    expect(vuelta.dir).toBe(0);
    expect(vuelta.activa).toBe(true);
    expect(claseTransicionMes('mes', vuelta.dir, vuelta.paso)).toBe('');

    // Cambiar de vista (p. ej. week → days) sincroniza el periodo sin animar.
    const sem = { vista: 'week', periodo: 100, activa: true, dir: 1 as const, paso: 2 };
    const aDias = siguienteTransicionPeriodo(sem, 'days', 105, true);
    expect(aDias).toEqual({ vista: 'days', periodo: 105, activa: true, dir: 0, paso: 2 });
  });
});

describe('CalendarGrid (mes, semana, 3 días, día y agenda)', () => {
  async function pintar(mode: ViewMode, cursor: Date): Promise<void> {
    await act(() => {
      render(
        <CalendarGrid
          locale="es"
          mode={mode}
          cursor={cursor}
          events={[]}
          onSelectEvent={() => {}}
          onCreateAt={() => {}}
          onCreateRange={() => {}}
          onMoveResize={() => Promise.resolve()}
        />,
        document.body,
      );
    });
  }

  test('mes: anima al avanzar y retroceder, alterna -a/-b y se limpia al terminar', async () => {
    await pintar('month', new Date(2026, 10, 6));
    expect(document.querySelector('[data-transicion-periodo]')).toBeNull();

    // Cambiar de día dentro del mismo mes no anima.
    await pintar('month', new Date(2026, 10, 20));
    expect(document.querySelector('[data-transicion-periodo]')).toBeNull();

    // Avanzar a diciembre.
    await pintar('month', new Date(2026, 11, 6));
    const el = document.querySelector<HTMLElement>('[data-transicion-periodo]')!;
    expect(el).not.toBeNull();
    expect(el.dataset.transicionPeriodo).toBe('siguiente');
    expect(el.className).toContain('sytue-cal-mes-sig-b');

    // Un animationend de un hijo NO limpia la transición de la rejilla.
    const hijo = el.firstElementChild!;
    finAnimacion(hijo);
    expect(el.dataset.transicionPeriodo).toBe('siguiente');

    // Pulsación rápida al mes siguiente alterna a -a sin desmontar el nodo.
    await pintar('month', new Date(2027, 0, 6));
    const mismo = document.querySelector<HTMLElement>('[data-transicion-periodo]')!;
    expect(mismo).toBe(el);
    expect(mismo.className).toContain('sytue-cal-mes-sig-a');

    // Retroceder aplica la dirección anterior.
    await pintar('month', new Date(2026, 11, 6));
    expect(el.dataset.transicionPeriodo).toBe('anterior');
    expect(el.className).toContain('sytue-cal-mes-ant-b');

    // El animationend propio la devuelve a reposo.
    finAnimacion(el);
    expect(document.querySelector('[data-transicion-periodo]')).toBeNull();
  });

  test('pasar de semana a mes no dispara transición', async () => {
    await pintar('week', new Date(2026, 10, 6));
    await pintar('month', new Date(2026, 11, 6));
    expect(document.querySelector('[data-transicion-periodo]')).toBeNull();
  });

  test('semana: anima al cambiar de semana, ignora otro día de la misma semana y no anima al pasar a 3 días', async () => {
    const lunes = startOfWeek(new Date(2026, 10, 11, 12));
    await pintar('week', lunes);
    expect(document.querySelector('[data-transicion-periodo]')).toBeNull();

    // Otro día de la misma semana no dispara transición.
    await pintar('week', new Date(lunes.getFullYear(), lunes.getMonth(), lunes.getDate() + 2, 12));
    expect(document.querySelector('[data-transicion-periodo]')).toBeNull();

    // Semana siguiente: anima la región horaria manteniendo el eje de horas fijo fuera de ella.
    await pintar('week', new Date(lunes.getFullYear(), lunes.getMonth(), lunes.getDate() + 7, 12));
    const el = document.querySelector<HTMLElement>('[data-transicion-periodo]')!;
    expect(el).not.toBeNull();
    expect(el.dataset.transicionPeriodo).toBe('siguiente');
    expect(el.className).toContain('sytue-cal-mes-sig-b');
    // El eje de horas queda fijo fuera de la región animada.
    expect(el.previousElementSibling?.className).not.toContain('sytue-cal-mes-');

    // Semana anterior: dirección anterior y alterna a -a.
    await pintar('week', lunes);
    expect(el.dataset.transicionPeriodo).toBe('anterior');
    expect(el.className).toContain('sytue-cal-mes-ant-a');

    // Pasar de semana a 3 días (aunque cambie el cursor) no anima.
    await pintar('days', new Date(lunes.getFullYear(), lunes.getMonth(), lunes.getDate() + 1, 12));
    expect(document.querySelector('[data-transicion-periodo]')).toBeNull();
  });

  test('3 días y día: animan al avanzar y retroceder días', async () => {
    await pintar('days', new Date(2026, 10, 10, 12));
    expect(document.querySelector('[data-transicion-periodo]')).toBeNull();

    await pintar('days', new Date(2026, 10, 13, 12));
    const elDias = document.querySelector<HTMLElement>('[data-transicion-periodo]')!;
    expect(elDias.dataset.transicionPeriodo).toBe('siguiente');
    expect(elDias.className).toContain('sytue-cal-mes-sig-b');

    await pintar('days', new Date(2026, 10, 10, 12));
    expect(elDias.dataset.transicionPeriodo).toBe('anterior');
    expect(elDias.className).toContain('sytue-cal-mes-ant-a');

    // Pasar a vista de 1 día sincroniza sin animar, y avanzar 1 día sí anima.
    await pintar('day', new Date(2026, 10, 10, 12));
    expect(document.querySelector('[data-transicion-periodo]')).toBeNull();

    await pintar('day', new Date(2026, 10, 11, 12));
    const elDia = document.querySelector<HTMLElement>('[data-transicion-periodo]')!;
    expect(elDia.dataset.transicionPeriodo).toBe('siguiente');
    finAnimacion(elDia);
    expect(document.querySelector('[data-transicion-periodo]')).toBeNull();
  });

  test('agenda: anima al cambiar de periodo pero no al escribir en el buscador', async () => {
    await pintar('agenda', new Date(2026, 10, 10, 12));
    expect(document.querySelector('[data-transicion-periodo]')).toBeNull();

    await pintar('agenda', new Date(2026, 10, 24, 12));
    const el = document.querySelector<HTMLElement>('[data-transicion-periodo]')!;
    expect(el).not.toBeNull();
    expect(el.dataset.transicionPeriodo).toBe('siguiente');
    expect(el.className).toContain('sytue-cal-mes-sig-b');
    // El buscador queda fijo fuera del bloque animado.
    const buscador = document.querySelector<HTMLInputElement>('input[type="search"]')!;
    expect(buscador).not.toBeNull();
    expect(el.contains(buscador)).toBe(false);

    finAnimacion(el);
    expect(document.querySelector('[data-transicion-periodo]')).toBeNull();

    // Teclear en el buscador no dispara transición horizontal.
    await act(() => {
      buscador.value = 'reunión';
      buscador.dispatchEvent(new Event('input', { bubbles: true }));
    });
    expect(document.querySelector('[data-transicion-periodo]')).toBeNull();
  });
});

describe('MesCompacto y TimeGrid del teléfono', () => {
  async function pintar(cursor: Date, posicion: PosicionAsa = 'mes'): Promise<void> {
    await act(() => {
      render(
        <MesCompacto
          t={t}
          locale="es"
          cursor={cursor}
          hoy={HOY}
          events={[]}
          posicion={posicion}
          onPosicion={() => {}}
          agenda={<p>agenda</p>}
          cargando={false}
          onElegir={() => {}}
          onMoverMes={() => {}}
          onSelectEvent={() => {}}
        />,
        document.body,
      );
    });
  }

  test('en mes anima hoja y lista al cambiar de mes, y solo lista al cambiar de día en el mismo mes', async () => {
    await pintar(new Date(2026, 10, 6), 'mes');
    const rejilla = document.querySelector<HTMLElement>('[role="group"]')!;
    const hojaEnv = rejilla.parentElement!;
    expect(document.querySelector('[data-transicion-periodo]')).toBeNull();

    // Cambiar de mes: animan tanto la hoja mensual como la lista del día.
    await pintar(new Date(2026, 11, 6), 'mes');
    expect(hojaEnv.dataset.transicionPeriodo).toBe('siguiente');
    expect(hojaEnv.className).toContain('sytue-cal-mes-sig-b');
    expect(document.querySelector('[role="group"]')).toBe(rejilla);
    const listaDia = document.querySelector<HTMLElement>('section [data-transicion-periodo]')!;
    expect(listaDia).not.toBeNull();
    expect(listaDia.dataset.transicionPeriodo).toBe('siguiente');

    finAnimacion(hojaEnv);
    finAnimacion(listaDia);
    expect(document.querySelector('[data-transicion-periodo]')).toBeNull();

    // Cambiar de día en el MISMO mes: la hoja se queda quieta y solo anima la lista del día.
    await pintar(new Date(2026, 11, 10), 'mes');
    expect(hojaEnv.dataset.transicionPeriodo).toBeUndefined();
    const listaDia2 = document.querySelector<HTMLElement>('section [data-transicion-periodo]')!;
    expect(listaDia2).not.toBeNull();
    expect(listaDia2.dataset.transicionPeriodo).toBe('siguiente');
    finAnimacion(listaDia2);

    // Plegar a semana (mismo cursor) no anima la hoja ni la lista.
    await pintar(new Date(2026, 11, 10), 'semana');
    expect(document.querySelector('[data-transicion-periodo]')).toBeNull();

    // En semana, cambiar de día en la misma semana anima solo la lista; cambiar de semana anima ambas.
    const lunes = startOfWeek(new Date(2026, 11, 10, 12));
    await pintar(lunes, 'semana');
    finAnimacion(hojaEnv);
    const l0 = document.querySelector<HTMLElement>('section [data-transicion-periodo]');
    if (l0) finAnimacion(l0);

    await pintar(
      new Date(lunes.getFullYear(), lunes.getMonth(), lunes.getDate() + 2, 12),
      'semana',
    );
    expect(hojaEnv.dataset.transicionPeriodo).toBeUndefined();
    const lMismaSem = document.querySelector<HTMLElement>('section [data-transicion-periodo]')!;
    expect(lMismaSem.dataset.transicionPeriodo).toBe('siguiente');
    finAnimacion(lMismaSem);

    await pintar(
      new Date(lunes.getFullYear(), lunes.getMonth(), lunes.getDate() + 7, 12),
      'semana',
    );
    expect(hojaEnv.dataset.transicionPeriodo).toBe('siguiente');
    expect(hojaEnv.className).toContain('sytue-cal-mes-sig-');
    const lSigSem = document.querySelector<HTMLElement>('section [data-transicion-periodo]')!;
    expect(lSigSem.dataset.transicionPeriodo).toBe('siguiente');
  });

  test('TimeGrid en modo teléfono (vista de día) anima al cambiar de día', async () => {
    async function pintarDiaMovil(dia: Date): Promise<void> {
      await act(() => {
        render(
          <TimeGrid
            locale="es"
            mode="day"
            days={[dia]}
            events={[]}
            accentColor="#2563eb"
            onSelectEvent={() => {}}
            onCreateRange={() => {}}
            onMoveResize={() => Promise.resolve()}
            telefono={{ cargando: false, onMoverDia: () => {} }}
          />,
          document.body,
        );
      });
    }

    await pintarDiaMovil(new Date(2026, 10, 10, 12));
    expect(document.querySelector('[data-transicion-periodo]')).toBeNull();

    await pintarDiaMovil(new Date(2026, 10, 11, 12));
    const el = document.querySelector<HTMLElement>('[data-transicion-periodo]')!;
    expect(el).not.toBeNull();
    expect(el.dataset.transicionPeriodo).toBe('siguiente');
    expect(el.className).toContain('sytue-cal-mes-sig-b');
    expect(el.className).toContain('touch-pan-y');

    await pintarDiaMovil(new Date(2026, 10, 10, 12));
    expect(el.dataset.transicionPeriodo).toBe('anterior');
    expect(el.className).toContain('sytue-cal-mes-ant-a');
  });
});

describe('MiniMonth (lateral)', () => {
  async function pintar(cursor: Date): Promise<void> {
    await act(() => {
      render(
        <MiniMonth locale="es" cursor={cursor} onPick={() => {}} onShift={() => {}} />,
        document.body,
      );
    });
  }

  test('usa la variante minimes (12px) al cambiar de mes y no anima en el mismo mes', async () => {
    await pintar(new Date(2026, 10, 11));
    expect(document.querySelector('[data-transicion-periodo]')).toBeNull();

    await pintar(new Date(2026, 10, 20));
    expect(document.querySelector('[data-transicion-periodo]')).toBeNull();

    await pintar(new Date(2026, 11, 11));
    const el = document.querySelector<HTMLElement>('[data-transicion-periodo]')!;
    expect(el.dataset.transicionPeriodo).toBe('siguiente');
    expect(el.className).toContain('sytue-cal-minimes-sig-b');

    await pintar(new Date(2026, 10, 11));
    expect(el.dataset.transicionPeriodo).toBe('anterior');
    expect(el.className).toContain('sytue-cal-minimes-ant-a');

    finAnimacion(el);
    expect(document.querySelector('[data-transicion-periodo]')).toBeNull();
  });
});

describe('contrato CSS en app.css', () => {
  test('declara 200ms, --ease-standard, 24px / 12px y respeta prefers-reduced-motion', () => {
    const css = readFileSync(new URL('../styles/app.css', import.meta.url), 'utf8');
    expect(css).toContain('sytue-cal-mes-entrar-a 200ms var(--ease-standard) backwards');
    expect(css).toContain('sytue-cal-mes-entrar-b 200ms var(--ease-standard) backwards');
    expect(css).toContain('--sytue-mes-dx: 24px');
    expect(css).toContain('--sytue-mes-dx: 12px');
    expect(css).toContain('--sytue-mes-signo: 1');
    expect(css).toContain('--sytue-mes-signo: -1');
    expect(css).toContain('prefers-reduced-motion: reduce');
  });
});
