/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Pruebas unitarias de medición en planos: herencia `/VP` con solape ISO 32000-1 §12.9,
 * calibración en todas las unidades, lectura en vivo de las nueve herramientas + calibración
 * y formato decimal dependiente del idioma.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, beforeEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import { docsT } from '../i18n';
import type { Pagina } from './api';
import { CalibrarEscala } from './CalibrarEscala';
import {
  calibrarEscala,
  escalaDelPlano,
  escalaEfectivaDePagina,
  escalaEnPunto,
  formatearEscala,
  medidaViva,
  MM_POR_PUNTO,
  separadorDecimal,
  textoDeEscalaDePagina,
  type UnidadCalibracion,
} from './medidas';

if (typeof document === 'undefined') GlobalRegistrator.register();

const paginaBase = (extra: Partial<Pagina> = {}): Pagina => ({
  numero: 1,
  ancho: 595,
  alto: 842,
  rotacion: 0,
  caja: [0, 0, 595, 842],
  ...extra,
});

test('separadorDecimal y formatearEscala siguen el idioma activo', () => {
  expect(separadorDecimal('es')).toBe(',');
  expect(separadorDecimal('de')).toBe(',');
  expect(separadorDecimal('fr')).toBe(',');
  expect(separadorDecimal('en')).toBe('.');
  expect(separadorDecimal('ga')).toBe('.');
  expect(formatearEscala(100, 'es')).toBe('100');
  expect(formatearEscala(50.25, 'es')).toBe('50,25');
  expect(formatearEscala(50.25, 'en')).toBe('50.25');
  expect(formatearEscala(100.00000000000001, 'es')).toBe('100');
});

test('/VP con viewports solapados sigue el orden ISO 32000-1 (gana el último del array)', () => {
  const pag = paginaBase({
    escala: 100,
    escalas: [
      { bbox: [0, 0, 500, 500], escala: 100, nombre: 'Plano general' },
      { bbox: [100, 100, 300, 300], escala: 20, nombre: 'Detalle' },
      { bbox: [150, 150, 220, 220], escala: 5, nombre: 'Zoom detalle' },
    ],
  });
  // Fuera de los detalles pero dentro del general → 1:100.
  expect(escalaEnPunto(pag, [50, 50])).toBe(100);
  // Dentro del segundo viewport pero fuera del tercero → 1:20.
  expect(escalaEnPunto(pag, [120, 120])).toBe(20);
  // Dentro de los tres solapados → gana el último (1:5).
  expect(escalaEnPunto(pag, [180, 180])).toBe(5);
  // Fuera de cualquier viewport → escala principal de página.
  expect(escalaEnPunto(pag, [550, 700])).toBe(100);

  // Sin `pagina.escala`, la principal es la del viewport de mayor superficie.
  const sinPrincipal = paginaBase({
    escalas: [
      { bbox: [100, 100, 200, 200], escala: 25 },
      { bbox: [0, 0, 500, 500], escala: 200 },
    ],
  });
  expect(escalaDelPlano(sinPrincipal)).toBe(200);
});

test('escalaEfectivaDePagina respeta escala por página, global y herencia /VP', () => {
  const p1 = paginaBase({ numero: 1, escala: 50 });
  const p2 = paginaBase({
    numero: 2,
    escalas: [
      { bbox: [0, 0, 595, 842], escala: 100 },
      { bbox: [50, 50, 150, 150], escala: 10 },
    ],
  });
  const p3 = paginaBase({ numero: 3 });

  // Sin sobrescrituras, hereda /VP (y 1 si la página no declara nada).
  expect(escalaEfectivaDePagina(p1, {}, null)).toBe(50);
  expect(escalaEfectivaDePagina(p2, {}, null, [100, 100])).toBe(10);
  expect(escalaEfectivaDePagina(p2, {}, null, [300, 300])).toBe(100);
  expect(escalaEfectivaDePagina(p3, {}, null)).toBe(1);

  // Cambiar solo la página 1 no pisa la página 2.
  const soloP1 = { 1: '200' };
  expect(escalaEfectivaDePagina(p1, soloP1, null)).toBe(200);
  expect(escalaEfectivaDePagina(p2, soloP1, null, [100, 100])).toBe(10);
  expect(textoDeEscalaDePagina(p1, soloP1, null, 'es')).toBe('200');
  expect(textoDeEscalaDePagina(p2, soloP1, null, 'es')).toBe('100');

  // Escala global se aplica a las demás, salvo que una página tenga la suya propia.
  expect(escalaEfectivaDePagina(p2, {}, '75', [100, 100])).toBe(75);
  expect(escalaEfectivaDePagina(p1, soloP1, '75')).toBe(200);
});

test('calibrarEscala calcula 1:N con exactitud en las seis unidades', () => {
  // 72 pt en el papel = 1 in = 25,4 mm.
  const casos: readonly [UnidadCalibracion, number, number][] = [
    ['mm', 254, 10],
    ['cm', 254, 100],
    ['m', 2.54, 100],
    ['in', 50, 50],
    ['ft', 1, 12],
    ['pt', 720, 10],
  ];
  for (const [unidad, real, esperada] of casos) {
    expect(calibrarEscala(72, real, unidad)).toBeCloseTo(esperada, 6);
  }
  expect(calibrarEscala(0, 10, 'm')).toBe(0);
  expect(calibrarEscala(72, 0, 'm')).toBe(0);
  expect(calibrarEscala(72, -5, 'm')).toBe(0);
});

test('medidaViva calcula y formatea en vivo las 9 herramientas de medida y calibrar', () => {
  // 10 mm en el papel en puntos PDF:
  const diezMmPt = 10 / MM_POR_PUNTO;
  // Distancia 1:1 → 10,0 mm (es) / 10.0 mm (en); a 1:200 → 2,00 m / 2.00 m.
  expect(
    medidaViva(
      'medida',
      [
        [0, 0],
        [diezMmPt, 0],
      ],
      1,
      'es',
    ),
  ).toBe('10,0 mm');
  expect(
    medidaViva(
      'medida',
      [
        [0, 0],
        [diezMmPt, 0],
      ],
      1,
      'en',
    ),
  ).toBe('10.0 mm');
  expect(
    medidaViva(
      'medida',
      [
        [0, 0],
        [diezMmPt, 0],
      ],
      200,
      'es',
    ),
  ).toBe('2,00 m');
  expect(
    medidaViva(
      'medida',
      [
        [0, 0],
        [diezMmPt, 0],
      ],
      200,
      'en',
    ),
  ).toBe('2.00 m');

  // Calibrar siempre enseña distancia en papel (escala 1), aunque la página lleve otra escala.
  expect(
    medidaViva(
      'calibrar',
      [
        [0, 0],
        [diezMmPt, 0],
      ],
      100,
      'es',
    ),
  ).toBe('10,0 mm');

  // Perímetro, diámetro, radio y área de círculo.
  expect(
    medidaViva(
      'perimetro',
      [
        [0, 0],
        [diezMmPt, 0],
        [diezMmPt, diezMmPt],
      ],
      1,
      'es',
    ),
  ).toBe('20,0 mm');
  expect(
    medidaViva(
      'diametro',
      [
        [0, 0],
        [diezMmPt, 0],
      ],
      1,
      'es',
    ),
  ).toBe('Ø 10,0 mm');
  expect(
    medidaViva(
      'radio',
      [
        [0, 0],
        [diezMmPt, 0],
      ],
      1,
      'en',
    ),
  ).toBe('R 10.0 mm');
  expect(
    medidaViva(
      'circulo',
      [
        [0, 0],
        [diezMmPt, 0],
      ],
      1,
      'es',
    ),
  ).toBe('3,1 cm²');

  // Ángulo de 90° exacto.
  expect(
    medidaViva(
      'angulo',
      [
        [0, 10],
        [0, 0],
        [10, 0],
      ],
      1,
      'es',
    ),
  ).toBe('90,0°');
  expect(
    medidaViva(
      'angulo',
      [
        [0, 10],
        [0, 0],
      ],
      1,
      'es',
    ),
  ).toBe('');

  // Radio por 3 puntos del arco (circunferencia de radio 10 mm).
  expect(
    medidaViva(
      'arco',
      [
        [0, diezMmPt],
        [diezMmPt, 0],
        [0, -diezMmPt],
      ],
      1,
      'es',
    ),
  ).toBe('R 10,0 mm');

  // Área y volumen (cuadrado 10 mm × 10 mm a 1:100 = 1 m × 1 m = 1 m², con altura 2,5 m = 2,500 m³).
  const cuadrado: [number, number][] = [
    [0, 0],
    [diezMmPt, 0],
    [diezMmPt, diezMmPt],
    [0, diezMmPt],
  ];
  expect(medidaViva('area', cuadrado, 100, 'es')).toBe('1,00 m²');
  expect(medidaViva('volumen', cuadrado, 100, 'es', 2.5)).toBe('2,500 m³');
  // Sin altura aún escrita, enseña el área de la base en vivo.
  expect(medidaViva('volumen', cuadrado, 100, 'en', 0)).toBe('1.00 m²');
});

describeCalibrar();

function describeCalibrar() {
  let host: HTMLDivElement;

  beforeEach(() => {
    host = document.createElement('div');
    document.body.append(host);
  });

  afterEach(() => {
    render(null, host);
    host.remove();
  });

  test('CalibrarEscala calcula la escala en vivo y pasa unidad, alcance y guardado en PDF', async () => {
    const t = docsT('es');
    const llamadas: [number, UnidadCalibracion, boolean, boolean][] = [];
    let cerrado = 0;

    void act(() => {
      render(
        <CalibrarEscala
          t={t}
          locale="es"
          distPt={72}
          totalPaginas={3}
          trabajando={false}
          onAplicar={(escala, unidad, todas, guardar) => {
            llamadas.push([escala, unidad, todas, guardar]);
            return true;
          }}
          onCerrar={() => {
            cerrado++;
          }}
        />,
        host,
      );
    });

    const dialogo = document.querySelector('[role="dialog"]')!;
    const input = dialogo.querySelector<HTMLInputElement>('input[inputmode="decimal"]')!;
    const botones = [...dialogo.querySelectorAll<HTMLButtonElement>('button')];
    const aplicarBtn = botones.find((b) => b.textContent?.trim() === t('pdf.measure.applyScale'))!;
    expect(aplicarBtn.disabled).toBe(true);

    // 2,54 m sobre 72 pt (25,4 mm) → 1 : 100.
    void act(() => {
      input.value = '2,54';
      input.dispatchEvent(new Event('input', { bubbles: true }));
    });
    expect(dialogo.textContent).toContain('1 : 100');
    expect(aplicarBtn.disabled).toBe(false);

    // Cambiar alcance a todas las páginas y enviar.
    const selects = [...dialogo.querySelectorAll<HTMLSelectElement>('select')];
    const alcance = selects[1]!;
    void act(() => {
      alcance.value = 'todas';
      alcance.dispatchEvent(new Event('change', { bubbles: true }));
    });

    await act(async () => {
      input.form!.requestSubmit();
      await Promise.resolve();
    });

    expect(llamadas).toEqual([[100, 'm', true, true]]);
    expect(cerrado).toBe(1);
  });
}
