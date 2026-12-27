/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que se dibuja pulsando esquinas: el trazo, las teclas y los botones con que se termina.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, beforeEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import { docsT } from '../i18n';
import type { Pagina } from './api';
import type { Herramienta } from './Barra';
import { DibujoPorPuntos } from './DibujoPorPuntos';
import type { Punto } from './porPuntos';

if (typeof document === 'undefined') GlobalRegistrator.register();

const t = docsT('es');
const pagina = { numero: 1, ancho: 200, alto: 300, rotacion: 0, caja: [0, 0, 200, 300] } as Pagina;
let host: HTMLDivElement;
let puntos: Punto[] = [];
let hechos = 0;
let altura = '';
const campoAltura = { current: null as HTMLInputElement | null };

const pintar = (herramienta: Herramienta, p: Punto[]): void => {
  puntos = p;
  void act(() => {
    render(
      <DibujoPorPuntos
        pagina={pagina}
        herramienta={herramienta}
        puntos={p}
        color="#ff0000"
        grosor={2}
        zoom={2}
        donde={(e) => [e.clientX / 2, e.clientY / 2]}
        onPuntos={(q) => {
          puntos = q;
        }}
        onTerminar={() => hechos++}
        altura={altura}
        onAltura={(a) => {
          altura = a;
        }}
        campoAltura={campoAltura}
        t={t}
      />,
      host,
    );
  });
};
const tecla = (key: string): boolean => {
  const e = new KeyboardEvent('keydown', { key, bubbles: true, cancelable: true });
  void act(() => {
    document.dispatchEvent(e);
  });
  return e.defaultPrevented;
};
const boton = (clave: 'pdf.points.finish' | 'pdf.cancel') =>
  [...host.querySelectorAll('button')].find((b) => b.textContent === t(clave))!;

beforeEach(() => {
  host = document.createElement('div');
  document.body.append(host);
  hechos = 0;
  altura = '';
});
afterEach(() => {
  render(null, host);
  host.remove();
});

test('la línea sigue al puntero, y una figura cerrada se cierra', () => {
  pintar('polilinea', []);
  expect(host.innerHTML).toBe('');
  pintar('polilinea', [[10, 10]]);
  void act(() => {
    window.dispatchEvent(new PointerEvent('pointermove', { clientX: 60, clientY: 80 }));
  });
  expect(host.querySelector('polyline')?.getAttribute('points')).toBe('10,10 30,40');
  pintar('nube', [[10, 10]]);
  expect(host.querySelector('polygon')).not.toBeNull();
});

test('Intro termina, Retroceso quita la última esquina y Escape lo deja', () => {
  pintar('area', [
    [10, 10],
    [50, 10],
    [50, 50],
  ]);
  expect(tecla('Backspace')).toBe(true);
  expect(puntos).toHaveLength(2);
  expect(tecla('Enter')).toBe(true);
  expect(hechos).toBe(1);
  expect(tecla('a')).toBe(false);
  expect(tecla('Escape')).toBe(true);
  expect(puntos).toHaveLength(0);
});

test('sin teclado se termina con los botones, cuando hay bastante dibujado', () => {
  pintar('area', [
    [10, 10],
    [50, 10],
  ]);
  expect(boton('pdf.points.finish').disabled).toBe(true);
  pintar('polilinea', puntos);
  void act(() => boton('pdf.points.finish').click());
  expect(hechos).toBe(1);
  void act(() => boton('pdf.cancel').click());
  expect(puntos).toHaveLength(0);
});

test('un arco se enseña curvo al llegar al tercero, y no pide que se termine', () => {
  pintar('arco', [
    [10, 10],
    [60, 60],
  ]);
  expect(host.querySelector('polyline')).not.toBeNull();
  void act(() => {
    window.dispatchEvent(new PointerEvent('pointermove', { clientX: 220, clientY: 20 }));
  });
  expect(host.querySelector('path')?.getAttribute('d')).toBe('M10 10A50 50 0 0 0 110 10');
  expect(boton('pdf.points.finish')).toBeUndefined();
  expect(host.textContent).toContain(t('pdf.points.help.arc'));
  pintar('angulo', [[10, 10]]);
  expect(boton('pdf.points.finish')).toBeUndefined();
  expect(host.textContent).toContain(t('pdf.points.help.angle'));
});

test('un volumen pide su altura, y escribirla no toca la base', () => {
  const base: Punto[] = [
    [10, 10],
    [50, 10],
    [50, 50],
  ];
  pintar('volumen', base);
  expect(host.textContent).toContain(t('pdf.points.help.volume'));
  expect(boton('pdf.points.finish').disabled).toBe(true);
  const campo = host.querySelector('input')!;
  expect(campoAltura.current).toBe(campo);
  void act(() => {
    campo.value = '2,5';
    campo.dispatchEvent(new Event('input', { bubbles: true }));
  });
  expect(altura).toBe('2,5');
  pintar('volumen', base);
  expect(boton('pdf.points.finish').disabled).toBe(false);
  const enElCampo = (key: string) => {
    const e = new KeyboardEvent('keydown', { key, bubbles: true, cancelable: true });
    void act(() => {
      host.querySelector('input')!.dispatchEvent(e);
    });
    return e.defaultPrevented;
  };
  expect(enElCampo('Backspace')).toBe(false);
  expect(puntos).toHaveLength(3);
  expect(enElCampo('Enter')).toBe(true);
  expect(hechos).toBe(1);
  pintar('area', base);
  expect(host.querySelector('input')).toBeNull();
});

test('muestra la medida en vivo junto al puntero según la escala y el idioma', () => {
  const pintarCon = (herramienta: Herramienta, p: Punto[], escala: number, locale: string) => {
    void act(() => {
      render(
        <DibujoPorPuntos
          pagina={pagina}
          herramienta={herramienta}
          puntos={p}
          color="#ff0000"
          grosor={2}
          zoom={2}
          donde={(e) => [e.clientX / 2, e.clientY / 2]}
          onPuntos={() => undefined}
          onTerminar={() => undefined}
          altura={altura}
          onAltura={(a) => {
            altura = a;
          }}
          campoAltura={campoAltura}
          escala={escala}
          locale={locale}
          t={t}
        />,
        host,
      );
    });
  };
  // Polilínea no mide: no enseña insignia.
  pintarCon('polilinea', [[0, 0]], 1, 'es');
  void act(() => {
    window.dispatchEvent(new PointerEvent('pointermove', { clientX: 144, clientY: 0 }));
  });
  expect(host.querySelector('[data-medida-viva]')).toBeNull();

  // Perímetro de 72 pt (25,4 mm) a 1:1 en español (coma) e inglés (punto).
  pintarCon('perimetro', [[0, 0]], 1, 'es');
  void act(() => {
    window.dispatchEvent(new PointerEvent('pointermove', { clientX: 144, clientY: 0 }));
  });
  expect(host.querySelector('[data-medida-viva]')?.textContent).toBe('25,4 mm');

  pintarCon('perimetro', [[0, 0]], 1, 'en');
  void act(() => {
    window.dispatchEvent(new PointerEvent('pointermove', { clientX: 144, clientY: 0 }));
  });
  expect(host.querySelector('[data-medida-viva]')?.textContent).toBe('25.4 mm');

  // Ángulo recto en vivo al mover el tercer punto.
  pintarCon(
    'angulo',
    [
      [0, 50],
      [0, 0],
    ],
    1,
    'es',
  );
  void act(() => {
    window.dispatchEvent(new PointerEvent('pointermove', { clientX: 100, clientY: 0 }));
  });
  expect(host.querySelector('[data-medida-viva]')?.textContent).toBe('90,0°');
});
