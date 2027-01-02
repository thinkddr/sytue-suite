/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * PEDIDO (2026-12-28, «tienes que mejorar la vista de agenda de día en calendar … sobre
 * todo en fyne apps móviles y web apps móviles»): el día del teléfono era la rejilla de
 * escritorio encogida, con su cabecera, su «15 min» y un arrastre que el dedo no puede
 * hacer. Bajo la hoja de MesCompacto (`telefono`), el dedo pasa de día, abre y crea; lo
 * que ocupa el día entero sube a la franja; el ratón sigue arrastrando. La hoja de encima
 * se prueba en MesCompacto.test.tsx y Fyne en `vistadiacompacta_test.go`.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterAll, afterEach, describe, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import { AJUSTES_POR_DEFECTO } from '../lib/preferencias.js';
import { CalendarGrid, type GridEvent } from './CalendarGrid.js';

const registrado = typeof document === 'undefined';
if (registrado) GlobalRegistrator.register();
afterEach(() => {
  render(null, document.body);
});
afterAll(async () => {
  if (registrado) await GlobalRegistrator.unregister();
});

const HORA = 48;
const ev = (summary: string, start: string, end: string): GridEvent => ({
  href: `/c/${summary}`,
  uid: summary,
  summary,
  start,
  end,
  ical: '',
});
const EVENTOS = [
  ev('Dentista', '20261118T110000', '20261118T120000'),
  ev('Taller', '20261118T140000', '20261118T160000'),
  // Con hora, pero el 18 lo ocupa entero.
  ev('Viaje', '20261117T090000', '20261119T090000'),
];

interface Llamadas {
  mover: number[];
  abrir: string[];
  crear: [number, number][];
}

/** El día en el teléfono (o en escritorio, sin `movil`), con las llamadas apuntadas. */
async function montar({
  movil = true,
  cargando = false,
  dia = 18,
  zonaExtra = '',
  ll = { mover: [], abrir: [], crear: [] } as Llamadas,
} = {}): Promise<Llamadas> {
  await act(() => {
    render(
      <CalendarGrid
        locale="es"
        mode="day"
        cursor={new Date(2026, 10, dia)}
        events={cargando ? [] : EVENTOS}
        onSelectEvent={(e) => ll.abrir.push(e.summary)}
        onCreateAt={() => {}}
        onCreateRange={(a, b) =>
          ll.crear.push([a.getHours() * 60 + a.getMinutes(), b.getHours() * 60 + b.getMinutes()])
        }
        onMoveResize={() => Promise.resolve()}
        vista={{ ...AJUSTES_POR_DEFECTO, zonaExtra }}
        telefono={movil ? { onMoverDia: (d) => ll.mover.push(d), cargando } : undefined}
      />,
      document.body,
    );
  });
  return ll;
}

const bloque = (titulo: string) =>
  document.querySelector<HTMLElement>(`[role="button"][title="${titulo}"]`);
const rejilla = () => document.querySelector<HTMLElement>('.touch-pan-y')!;
const columna = () => rejilla().firstElementChild as HTMLElement;
const arriba = () => document.querySelector<HTMLElement>('.sytue-reserva-flotante')!.scrollTop;

function puntero(el: Element, tipo: string, x: number, y: number, pointerType = 'touch') {
  act(() => {
    el.dispatchEvent(
      new PointerEvent(tipo, {
        bubbles: true,
        cancelable: true,
        clientX: x,
        clientY: y,
        pointerType,
        pointerId: 7,
        isPrimary: true,
        button: 0,
      }),
    );
  });
}
function clic(el: Element, y: number) {
  act(() => {
    el.dispatchEvent(
      new MouseEvent('click', { bubbles: true, cancelable: true, clientX: 200, clientY: y }),
    );
  });
}
/** Un toque de dedo como los manda el navegador: abajo, arriba y su `click`. */
function tocar(el: Element, y = 0) {
  puntero(el, 'pointerdown', 200, y);
  puntero(el, 'pointerup', 200, y);
  clic(el, y);
}

describe('el día del teléfono', () => {
  test('deslizar pasa de día, y el clic que llega al soltar ni abre ni crea', async () => {
    const ll = await montar();
    puntero(bloque('Dentista')!, 'pointerdown', 300, 100);
    puntero(bloque('Dentista')!, 'pointerup', 120, 104);
    clic(bloque('Dentista')!, 104);
    expect(ll).toEqual({ mover: [1], abrir: [], crear: [] });
    puntero(columna(), 'pointerdown', 120, 100);
    puntero(columna(), 'pointerup', 300, 100);
    clic(columna(), 100);
    expect(ll).toEqual({ mover: [1, -1], abrir: [], crear: [] });
  });

  test('desplazar en vertical no pasa de día: el navegador se queda el gesto', async () => {
    const ll = await montar();
    puntero(columna(), 'pointerdown', 300, 100);
    puntero(columna(), 'pointercancel', 120, 100);
    puntero(columna(), 'pointerup', 120, 100);
    expect(ll.mover).toEqual([]);
  });

  test('un toque en un evento lo abre, y no crea debajo', async () => {
    const ll = await montar();
    tocar(bloque('Dentista')!, 11 * HORA + 10);
    expect(ll).toEqual({ mover: [], abrir: ['Dentista'], crear: [] });
  });

  test('un toque en un hueco crea en la media hora tocada', async () => {
    const ll = await montar();
    // 9:40 → la media hora de las 9:30, con la hora de los ajustes.
    tocar(columna(), 9 * HORA + 32);
    expect(ll).toEqual({ mover: [], abrir: [], crear: [[570, 630]] });
  });

  test('con el ratón se sigue creando al arrastrar, y no desliza', async () => {
    const ll = await montar();
    puntero(columna(), 'pointerdown', 200, 9 * HORA, 'mouse');
    puntero(columna(), 'pointermove', 80, 11 * HORA, 'mouse');
    puntero(columna(), 'pointerup', 80, 11 * HORA, 'mouse');
    clic(columna(), 11 * HORA);
    expect(ll).toEqual({ mover: [], abrir: [], crear: [[540, 660]] });
  });

  test('lo que ocupa el día entero va a la franja; en escritorio sigue siendo su columna', async () => {
    await montar();
    expect(bloque('Viaje')).toBeNull();
    expect(document.querySelector('button[title="Viaje"]')).not.toBeNull();
    expect(bloque('Dentista')!.style.width).toBe('calc(100% - 3px)');
    await montar({ movil: false });
    expect(bloque('Viaje')).not.toBeNull();
    expect(document.querySelector('button[title="Viaje"]')).toBeNull();
  });

  test('sin la cabecera de escritorio, que ya la da la hoja', async () => {
    const cabecera = () => document.querySelector('.\\@container')!.closest('.border-b')!;
    await montar();
    expect(cabecera().className).toContain('hidden');
    await montar({ movil: false });
    expect(cabecera().className).not.toContain('hidden');
  });

  test('la segunda zona dice de dónde es en la franja, aunque no haya nada en ella', async () => {
    await montar({ dia: 20 });
    expect(document.querySelector('[data-zona-extra]')).toBeNull();
    await montar({ dia: 20, zonaExtra: 'Asia/Tokyo' });
    const ciudades = document.querySelectorAll('[data-zona-extra]');
    expect([...ciudades].map((c) => c.textContent)).toEqual(['Tokyo']);
    expect(ciudades[0]!.closest('.hidden')).toBeNull();
  });

  test('con alto de sobra el título va en dos líneas', async () => {
    const titulo = (t: string) => bloque(t)!.querySelector('.font-semibold')!.className;
    await montar();
    expect(titulo('Taller')).toContain('line-clamp-2');
    expect(titulo('Dentista')).toContain('truncate');
  });

  test('se abre por el primer evento, y esperando los datos por la jornada', async () => {
    const aire = 12;
    await montar({ cargando: true });
    expect(arriba()).toBeCloseTo(7 * HORA - aire);
    // Llegan los eventos: el primero es a las 11.
    await montar();
    expect(arriba()).toBeCloseTo(10 * HORA - aire);
  });
});
