/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Relleno rápido, consolidar y evaluar fórmula: los vectores que comparten con la app nativa
 * (apps/nucleo/formula/analisis: rapido_test.go y consolidar_test.go) y lo que hacen sobre la
 * hoja montada.
 */
import { afterEach, beforeAll, describe, expect, test } from 'bun:test';
import { act } from 'preact/test-utils';
import { valorLiteral } from '@sytue/formula/ligero';
import { montarHoja, type Lienzo } from './lienzo-hoja';
import {
  consolidar,
  rangoDeHoja,
  saneaConsolidar,
  type RangoDeHoja,
} from '../src/editor/sheets/consolidar';
import { A1 } from '../src/editor/sheets/format';
import { dispatchSheetCommand } from '../src/editor/sheets/mando';
import { cargarRegion } from '../src/editor/sheets/numfmt-mask';
import { columnasDeOrigen, rellenoRapido, zonaDeDatos } from '../src/editor/sheets/rapido';
import type { SheetModel } from '../src/editor/types';
import vConsolidar from '../../../../nucleo/formula/analisis/testdata/consolidar.json';
import vRapido from '../../../../nucleo/formula/analisis/testdata/rapido.json';

describe('como la app nativa', () => {
  test.each(vRapido.casos)('relleno rápido: $nombre', ({ filas, sale }) => {
    const datos = filas.map((f) => ({ origen: f.slice(0, -1), ejemplo: f[f.length - 1]! }));
    expect(rellenoRapido(datos)).toEqual(sale);
  });

  test('la zona de datos y sus columnas', () => {
    for (const z of vRapido.zonas) {
      const { c1, r1, c2, r2 } = zonaDeDatos((c, r) => z.hoja[r]?.[c] === 'X', z.en[0]!, z.en[1]!);
      expect([c1, r1, c2, r2]).toEqual(z.es);
    }
    const ancha = { c1: 0, r1: 0, c2: 20, r2: 3 };
    expect(columnasDeOrigen(ancha, 20)).toEqual(Array.from({ length: 12 }, (_, i) => i + 8));
    expect(columnasDeOrigen({ ...ancha, c2: 2 }, 1)).toEqual([0, 2]);
  });

  const hojas = Object.keys(vConsolidar.hojas);
  test('los rangos de un libro', () => {
    for (const { texto, es } of vConsolidar.rangos) {
      const r = rangoDeHoja(texto, 'Resumen', hojas);
      expect(r && [r.hoja, r.c1, r.r1, r.c2, r.r2]).toEqual(es);
    }
  });

  test.each(vConsolidar.casos)('consolidar: $nombre', ({ orden, sale }) => {
    const o = saneaConsolidar(orden)!;
    const tabla = consolidar(
      o,
      o.ranges.map((x) => rangoDeHoja(x, 'Resumen', hojas) as RangoDeHoja),
      'Resumen',
      (hoja, c, r) =>
        valorLiteral(
          (vConsolidar.hojas as Record<string, Record<string, string>>)[hoja]![A1(c, r)] ?? '',
        ),
    );
    expect(tabla!.map((f) => f.map((x) => x.texto))).toEqual(sale);
  });
});

describe('sobre la hoja', () => {
  let l: Lienzo | null = null;
  beforeAll(() => cargarRegion());
  afterEach(() => {
    l?.cerrar();
    l = null;
  });
  const hoja = () => l!.guardado()!.sheets[0]!;
  const cuadro = () => document.querySelector<HTMLElement>('[role="dialog"]');
  const boton = (texto: string): HTMLButtonElement | undefined =>
    [...cuadro()!.querySelectorAll('button')].find((b) => b.textContent?.trim() === texto);
  const pulsarBoton = (texto: string): void => {
    void act(() => boton(texto)!.click());
  };

  test('Ctrl+E rellena la columna con el patrón, salta lo ya escrito y respeta el texto', () => {
    l = montarHoja({
      A1: 'Persona',
      A2: 'Ana García',
      A3: 'Luis Pérez',
      A4: 'Marta Ruiz',
      B1: 'Usuario',
      B2: 'agarcia',
      B4: '<b></b>',
    });
    l.pulsar('B3');
    expect(l.tecla('e', { ctrlKey: true }).defaultPrevented).toBe(true);
    expect([hoja().cells['B1'], hoja().cells['B2'], hoja().cells['B3']]).toEqual([
      'Usuario',
      'agarcia',
      'lperez',
    ]);
    expect(l.texto('B4')).toBe('mruiz');
    expect(document.body.textContent).toContain('Celdas rellenadas: 2');
  });

  test('de unos ejemplos con ceros delante sale texto; de números, números', () => {
    l = montarHoja({ A1: 'x-007', A2: 'x-012', B1: "'007" });
    l.pulsar('B2');
    void act(() => dispatchSheetCommand('flashfill'));
    expect(hoja().cells['B2']).toBe("'012");
    l.cerrar();
    l = montarHoja({ A1: '3,5 km', A2: '14,25 km', B1: '3.5' });
    l.pulsar('B2');
    void act(() => dispatchSheetCommand('flashfill'));
    expect(hoja().cells['B2']).toBe('14.25');
  });

  test('sin patrón lo dice y no toca nada', () => {
    l = montarHoja({ A1: 'Ana', A2: 'Eva', B1: 'zz' });
    l.pulsar('B2');
    void act(() => dispatchSheetCommand('flashfill'));
    expect(l.guardado()).toBeNull();
    expect(document.body.textContent).toContain('No se ve un patrón.');
  });

  /** El botón del cuadro abierto que dice eso, dentro del bloque de ese título. */
  const pulsaEn = (titulo: string, rotulo: string): void => {
    const bloque = [...cuadro()!.querySelectorAll('section')].find(
      (x) => x.querySelector('h3')?.textContent === titulo,
    )!;
    const b = [...bloque.querySelectorAll('button')].find((x) => x.textContent === rotulo)!;
    void act(() => b.click());
  };
  const VENTAS = {
    A1: 'Zona',
    B1: 'Enero',
    C1: 'Febrero',
    A2: 'Norte',
    B2: '10',
    C2: '30',
    A3: 'Sur',
    B3: '20',
    C3: '40',
  };

  test('análisis rápido: con una celda sola va sobre todos los datos', () => {
    l = montarHoja(VENTAS);
    l.pulsar('B2');
    void act(() => dispatchSheetCommand('quickanalysis'));
    expect(cuadro()!.textContent).toContain('A1:C3');
    pulsaEn('Totales debajo', 'Suma');
    expect(cuadro()).toBeNull();
    expect(hoja().cells).toMatchObject({ A4: 'Suma', B4: '=SUM(B2:B3)', C4: '=SUM(C2:C3)' });
  });

  test('análisis rápido: el % del total lleva su formato y no pisa lo que haya', () => {
    l = montarHoja(VENTAS);
    l.pulsar('A1');
    const pct = JSON.stringify({ total: 'PCT', side: 'right' });
    void act(() => dispatchSheetCommand('quickanalysis', pct));
    expect(hoja().cells['D2']).toBe('=SUM(B2:C2)/SUM($B$2:$C$3)');
    expect(hoja().formats?.['D2']).toEqual({ id: 'percent', decimals: 2 });
    l.cerrar();
    l = montarHoja({ ...VENTAS, E9: 'x', D3: 'nota' });
    l.pulsar('A1');
    l.pulsar('C3', { shiftKey: true });
    void act(() => dispatchSheetCommand('quickanalysis', pct));
    expect(l.guardado()).toBeNull();
    expect(document.body.textContent).toContain('Ya hay datos donde irían los resultados.');
  });

  test('análisis rápido: reglas, gráfico, minigráficos y tabla dinámica', () => {
    l = montarHoja(VENTAS);
    l.pulsar('A1');
    const abrir = (): void => void act(() => dispatchSheetCommand('quickanalysis'));
    abrir();
    expect(cuadro()!.textContent).not.toContain('Quitar las reglas');
    pulsaEn('Formato condicional', 'Barra de datos');
    expect(hoja().condFormats).toMatchObject([{ kind: 'dataBar', range: 'A1:C3' }]);
    abrir();
    pulsaEn('Formato condicional', 'Quitar las reglas de estas celdas');
    expect(hoja().condFormats ?? []).toEqual([]);
    abrir();
    pulsaEn('Gráfico', 'Líneas');
    expect(hoja().charts).toMatchObject([{ type: 'line', range: 'A1:C3' }]);
    abrir();
    pulsaEn('Minigráfico', 'Columnas');
    expect(hoja().sparklines).toEqual([
      { cell: 'D2', range: 'B2:C2', type: 'column' },
      { cell: 'D3', range: 'B3:C3', type: 'column' },
    ]);
    abrir();
    pulsaEn('Tabla', 'Tabla dinámica');
    expect(hoja().pivots).toMatchObject([{ source: 'A1:C3', anchor: 'E1' }]);
    expect(hoja().cells).toMatchObject({ E2: 'Norte', F2: '10' });
  });

  test('análisis rápido: sin números solo ofrece lo que vale para textos', () => {
    l = montarHoja({ A1: 'Ana', A2: 'Eva' });
    l.pulsar('A1');
    void act(() => dispatchSheetCommand('quickanalysis'));
    expect([...cuadro()!.querySelectorAll('h3')].map((x) => x.textContent)).toEqual([
      'Formato condicional',
      'Tabla',
    ]);
  });

  const libro = (): SheetModel => ({
    active: 0,
    sheets: [
      { name: 'Total', cells: {} },
      {
        name: 'Enero',
        cells: { A1: 'Tienda', B1: 'Ventas', A2: 'Madrid', B2: '10.5', A3: 'Bilbao', B3: '20' },
        formats: { B2: { id: 'currency' } },
      },
      { name: 'Mes 2', cells: { A1: 'Tienda', B1: 'ventas', A2: 'madrid', B2: '4' } },
      { name: 'Oculta', hidden: true, cells: { A1: 'no' } },
    ],
  });

  test('consolidar propone las demás hojas y escribe los valores con su formato', () => {
    l = montarHoja({});
    l.recibir(libro());
    l.pulsar('B2');
    void act(() => dispatchSheetCommand('consolidate'));
    expect([...cuadro()!.querySelectorAll('input')].slice(0, 2).map((x) => x.value)).toEqual([
      'Enero!A1:B3',
      "'Mes 2'!A1:B2",
    ]);
    expect(cuadro()!.textContent).toContain('a partir de la celda B2');
    void act(() => {
      cuadro()!
        .querySelector('form')!
        .dispatchEvent(new Event('submit', { bubbles: true, cancelable: true }));
    });
    expect(cuadro()).toBeNull();
    expect(hoja().cells).toEqual({
      C2: 'Ventas',
      B3: 'Madrid',
      C3: '14.5',
      B4: 'Bilbao',
      C4: '20',
    });
    expect(hoja().formats).toEqual({ C3: { id: 'currency' } });
  });

  test('enlazado deja las fórmulas; encima de su origen no se escribe', () => {
    l = montarHoja({});
    l.recibir(libro());
    l.pulsar('A1');
    const orden = { fn: 'SUM', ranges: ['Enero!B:B', "'Mes 2'!B:B"], top: true, link: true };
    void act(() => dispatchSheetCommand('consolidate', JSON.stringify(orden)));
    expect(hoja().cells).toEqual({
      A1: 'Ventas',
      A2: "=SUM(Enero!B2,'Mes 2'!B2)",
      A3: '=SUM(Enero!B3)',
    });
    const antes = JSON.stringify(l.guardado());
    void act(() => dispatchSheetCommand('consolidate', '{"fn":"SUM","ranges":["A1:A3"]}'));
    expect(JSON.stringify(l.guardado())).toBe(antes);
    expect(document.body.textContent).toContain('El resultado taparía uno de los rangos.');
  });

  test('evaluar va paso a paso, entra en otra celda y vuelve', () => {
    l = montarHoja({ A1: '1.5', A2: '=A1*2', A3: '=SUM(A2,1)/2' });
    l.pulsar('A3');
    void act(() => dispatchSheetCommand('evalformula'));
    const marcos = () => [...cuadro()!.querySelectorAll('output')].map((x) => x.textContent);
    const marca = () => [...cuadro()!.querySelectorAll('mark')].at(-1)?.textContent;
    expect([marcos(), marca()]).toEqual([['=SUMA(A2;1)/2'], 'A2']);
    pulsarBoton('Entrar en la celda');
    expect([marcos(), marca()]).toEqual([['=SUMA(A2;1)/2', '=A1*2'], 'A1']);
    pulsarBoton('Calcular');
    expect([marcos()[1], marca()]).toEqual(['=1,5*2', '1,5*2']);
    pulsarBoton('Calcular');
    expect(marcos()[1]).toBe('3');
    pulsarBoton('Volver a la fórmula');
    expect([marcos(), marca()]).toEqual([['=SUMA(3;1)/2'], 'SUMA(3;1)']);
    pulsarBoton('Calcular');
    pulsarBoton('Calcular');
    expect(marcos()).toEqual(['2']);
    pulsarBoton('Empezar otra vez');
    expect(marcos()).toEqual(['=SUMA(A2;1)/2']);
    expect(l.guardado()).toBeNull();
  });

  test('una fórmula oculta por la protección no se evalúa', () => {
    l = montarHoja({ A1: '=1+1' }, { protect: {}, styles: { A1: { hidden: true } } } as Partial<
      SheetModel['sheets'][0]
    >);
    l.pulsar('A1');
    void act(() => dispatchSheetCommand('evalformula'));
    expect(cuadro()).toBeNull();
  });
});
