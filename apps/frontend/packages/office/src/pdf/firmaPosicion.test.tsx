/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * DÓNDE VA LA FIRMA VISIBLE.
 *
 * Lo que se fija: que quien no toca nada firma donde siempre (abajo a la
 * izquierda, [56 56 296 130] en un A4); que cada posición cae dentro del papel
 * en un A4, un A5, una apaisada, un tique y una MediaBox que no empieza en 0,0;
 * que en varias páginas se coloca en la primera de ellas; y que lo que se ENVÍA al
 * motor —las tres vías que dejan marca— lleva el recuadro elegido.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, beforeEach, describe, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import { docsT } from '../i18n';
import { aPDF, rectEnSVG, type Campo, type Pagina } from './api';
import {
  ALTO_FIRMA,
  ANCHO_FIRMA,
  ANCHO_MINIMO_FIRMA,
  POSICIONES_FIRMA,
  aFracciones,
  deFracciones,
  encajar,
  escalarRecuadro,
  moverRecuadro,
  recuadroArrastrado,
  rectElegido,
  rectFirma,
  type Rect,
} from './firmaPosicion';
import { Firmar } from './Paneles';

if (typeof document === 'undefined') GlobalRegistrator.register();

const A4: Rect = [0, 0, 595, 842];
const A5: Rect = [0, 0, 420, 595];
const A4_APAISADA: Rect = [0, 0, 842, 595];
const TIQUE: Rect = [0, 0, 160, 400];
const DESPLAZADA: Rect = [100, 200, 712, 992];

function dentro(r: Rect, caja: Rect): boolean {
  return r[0] >= caja[0] && r[1] >= caja[1] && r[2] <= caja[2] && r[3] <= caja[3];
}

describe('en una página girada', () => {
  test('las posiciones son las de la hoja como se ve', () => {
    // Un A4 vertical que se ve apaisado: la esquina de abajo a la izquierda de la
    // pantalla es la de abajo a la derecha del papel, y el recuadro va tumbado.
    expect(rectFirma('abajoIzquierda', A4, 90)).toEqual([465, 56, 539, 296]);
    expect(rectFirma('arribaDerecha', A4, 90)).toEqual([56, 546, 130, 786]);
    expect(rectFirma('abajoIzquierda', A4, 180)).toEqual([299, 712, 539, 786]);
    expect(rectFirma('abajoIzquierda', A4, 270)).toEqual([56, 546, 130, 786]);
    expect(rectFirma('abajoDerecha', A4, 270)).toEqual([56, 56, 130, 296]);
  });

  test('arrastrar, agrandar y las fracciones siguen a la pantalla', () => {
    for (const rotacion of [0, 90, 180, 270]) {
      for (const caja of [A4, A4_APAISADA, TIQUE, DESPLAZADA]) {
        const w = caja[2] - caja[0];
        const h = caja[3] - caja[1];
        const tumbada = rotacion === 90 || rotacion === 270;
        const pagina: Pagina = {
          numero: 1,
          ancho: tumbada ? h : w,
          alto: tumbada ? w : h,
          rotacion,
          caja,
        };
        const a = aPDF(pagina, pagina.ancho / 4, pagina.alto / 4);
        const b = aPDF(pagina, (pagina.ancho * 3) / 4, pagina.alto / 4 + 1);
        const r = recuadroArrastrado(caja, a, b, rotacion);
        const v = rectEnSVG(pagina, r);
        expect(Math.abs(v.x - pagina.ancho / 4)).toBeLessThan(1);
        expect(Math.abs(v.ancho / v.alto - ANCHO_FIRMA / ALTO_FIRMA)).toBeLessThan(0.05);
        const vuelta = deFracciones(caja, aFracciones(caja, r, rotacion), rotacion);
        vuelta.forEach((x, i) => expect(Math.abs(x - r[i]!)).toBeLessThanOrEqual(1));
        const g = rectEnSVG(pagina, escalarRecuadro(caja, r, 1.1, rotacion));
        expect(Math.abs(g.ancho / g.alto - ANCHO_FIRMA / ALTO_FIRMA)).toBeLessThan(0.05);
      }
    }
  });
});

describe('rectFirma', () => {
  test('por defecto, abajo a la izquierda y el recuadro de siempre', () => {
    expect(POSICIONES_FIRMA[0]).toBe('abajoIzquierda');
    expect(rectFirma('abajoIzquierda', A4)).toEqual([56, 56, 296, 130]);
    // Sin saber aún cómo es la página, lo mismo que antes.
    expect(rectFirma('abajoIzquierda')).toEqual([56, 56, 296, 130]);
    // En un A5 o una apaisada cabe con el margen entero: no se mueve.
    expect(rectFirma('abajoIzquierda', A5)).toEqual([56, 56, 296, 130]);
    expect(rectFirma('abajoIzquierda', A4_APAISADA)).toEqual([56, 56, 296, 130]);
  });

  test('cada posición cae donde dice, con el margen de siempre', () => {
    expect(rectFirma('abajoCentro', A4)).toEqual([177.5, 56, 417.5, 130]);
    expect(rectFirma('abajoDerecha', A4)).toEqual([299, 56, 539, 130]);
    expect(rectFirma('arribaDerecha', A4)).toEqual([299, 712, 539, 786]);
    expect(rectFirma('abajoDerecha', A4_APAISADA)).toEqual([546, 56, 786, 130]);
    expect(rectFirma('arribaDerecha', A5)).toEqual([124, 465, 364, 539]);
  });

  test('ninguna posición se sale del papel, sea cual sea la hoja', () => {
    for (const caja of [A4, A5, A4_APAISADA, TIQUE, DESPLAZADA]) {
      for (const p of POSICIONES_FIRMA) {
        const r = rectFirma(p, caja);
        expect(dentro(r, caja)).toBe(true);
        expect(r[2] - r[0]).toBeGreaterThan(0);
      }
    }
  });

  test('en una hoja estrecha se escala sin deformar la rúbrica', () => {
    const r = rectFirma('abajoDerecha', TIQUE);
    const proporcion = (r[2] - r[0]) / (r[3] - r[1]);
    expect(proporcion).toBeCloseTo(ANCHO_FIRMA / ALTO_FIRMA, 1);
    expect(r[2] - r[0]).toBeLessThan(ANCHO_FIRMA);
  });

  test('una MediaBox que no empieza en 0,0 se respeta', () => {
    expect(rectFirma('abajoIzquierda', DESPLAZADA)).toEqual([156, 256, 396, 330]);
    expect(rectFirma('arribaDerecha', DESPLAZADA)).toEqual([416, 862, 656, 936]);
  });
});

describe('recuadro dibujado', () => {
  const proporcion = (r: Rect) => (r[2] - r[0]) / (r[3] - r[1]);

  test('arrastrar deja un recuadro con la proporción de la rúbrica, desde donde se empezó', () => {
    const r = recuadroArrastrado(A4, [100, 400], [340, 420]);
    expect(r).toEqual([100, 400, 340, 474]);
    expect(proporcion(r)).toBeCloseTo(ANCHO_FIRMA / ALTO_FIRMA, 1);
    // Hacia atrás y hacia abajo también: el punto de partida es la otra esquina.
    expect(recuadroArrastrado(A4, [340, 474], [100, 470])).toEqual([100, 400, 340, 474]);
  });

  test('un clic suelto deja un recuadro usable, no uno de cero', () => {
    const r = recuadroArrastrado(A4, [200, 200], [200, 200]);
    expect(r[2] - r[0]).toBe(ANCHO_MINIMO_FIRMA);
  });

  test('nunca se sale del papel, ni arrastrando fuera ni en una MediaBox desplazada', () => {
    expect(dentro(recuadroArrastrado(A4, [500, 800], [900, 900]), A4)).toBe(true);
    expect(dentro(recuadroArrastrado(TIQUE, [0, 0], [1000, 0]), TIQUE)).toBe(true);
    expect(dentro(recuadroArrastrado(DESPLAZADA, [110, 210], [0, 0]), DESPLAZADA)).toBe(true);
    expect(dentro(moverRecuadro(A4, [56, 56, 296, 130], -500, 9000), A4)).toBe(true);
    expect(dentro(escalarRecuadro(A4, [300, 700, 540, 774], 10), A4)).toBe(true);
    expect(encajar(A4, [-10, -10, 230, 64])).toEqual([0, 0, 240, 74]);
  });

  test('encoger no baja del mínimo y conserva el centro', () => {
    const r = escalarRecuadro(A4, [100, 100, 340, 174], 0.01);
    expect(r[2] - r[0]).toBe(ANCHO_MINIMO_FIRMA);
    expect((r[0] + r[2]) / 2).toBeCloseTo(220, 0);
  });

  test('en fracciones sigue en el mismo sitio de la hoja aunque cambie la página', () => {
    const r: Rect = [297.5, 421, 417.5, 458];
    const f = aFracciones(A4, r);
    expect(deFracciones(A4, f)).toEqual(r);
    // En un A5 cae en la misma zona relativa y dentro del papel.
    const enA5 = deFracciones(A5, f);
    expect(enA5[0]).toBeCloseTo(210, 0);
    expect(dentro(enA5, A5)).toBe(true);
    expect(proporcion(enA5)).toBeCloseTo(ANCHO_FIRMA / ALTO_FIRMA, 1);
  });

  test('sin dibujar todavía, sale donde siempre', () => {
    expect(rectElegido('dibujada', A4, null)).toEqual([56, 56, 296, 130]);
    expect(rectElegido('abajoDerecha', A4, null)).toEqual(rectFirma('abajoDerecha', A4));
  });
});

/* -------------------------------------------------------------------------- */
/*  Lo que se envía                                                           */
/* -------------------------------------------------------------------------- */

const t = docsT('es');
let host: HTMLElement;
let enviados: Record<string, unknown>[];

const pagina = (numero: number, caja: Rect): Pagina => ({
  numero,
  ancho: caja[2] - caja[0],
  alto: caja[3] - caja[1],
  rotacion: 0,
  caja,
});

beforeEach(() => {
  host = document.createElement('div');
  document.body.appendChild(host);
  enviados = [];
});
afterEach(() => {
  act(() => render(null, host));
  host.remove();
});

function montar(paginas: Pagina[], campo?: Campo, svgs: Record<number, string> = {}): void {
  act(() => {
    render(
      <Firmar
        t={t}
        path="/contrato.pdf"
        paginas={paginas}
        svgs={svgs}
        onAplicar={(cuerpo) => {
          enviados.push(cuerpo);
          return Promise.resolve(true);
        }}
        onCerrar={() => undefined}
        trabajando={false}
        campo={campo}
      />,
      host,
    );
  });
}

/** Un trazo en el lienzo: basta para que «Aplicar» tenga algo que firmar. */
function dibujar(): void {
  const lienzo = host.querySelector('canvas')!;
  lienzo.setPointerCapture = () => undefined;
  // happy-dom no maqueta: el lienzo mide lo que mide su resolución interna.
  lienzo.getBoundingClientRect = () => ({ left: 0, top: 0, width: 480, height: 148 }) as DOMRect;
  act(() => {
    lienzo.dispatchEvent(new PointerEvent('pointerdown', { clientX: 10, clientY: 10 }));
  });
  act(() => {
    lienzo.dispatchEvent(new PointerEvent('pointermove', { clientX: 40, clientY: 30 }));
  });
}

function elegir(posicion: string): void {
  const radio = host.querySelector<HTMLInputElement>(
    `input[name="posicion-firma"][value="${posicion}"]`,
  )!;
  act(() => {
    radio.click();
  });
}

function enviar(): Record<string, unknown> {
  act(() => {
    host.querySelector('form')!.dispatchEvent(new Event('submit', { cancelable: true }));
  });
  expect(enviados).toHaveLength(1);
  return enviados[0]!;
}

test('quien no toca nada firma donde siempre', () => {
  montar([pagina(1, A4)]);
  dibujar();
  const cuerpo = enviar() as { op: string; datos: { rect: Rect; trazos: [number, number][][] } };
  expect(cuerpo.op).toBe('firmar');
  expect(cuerpo.datos.rect).toEqual([56, 56, 296, 130]);
  // Los trazos caen dentro de ESE recuadro.
  for (const [x, y] of cuerpo.datos.trazos.flat()) {
    expect(x).toBeGreaterThanOrEqual(56);
    expect(x).toBeLessThanOrEqual(296);
    expect(y).toBeGreaterThanOrEqual(56);
    expect(y).toBeLessThanOrEqual(130);
  }
});

test('la posición elegida viaja en el cuerpo, con el tamaño de la página', () => {
  montar([pagina(1, A4_APAISADA)]);
  dibujar();
  elegir('arribaDerecha');
  const cuerpo = enviar() as { datos: { rect: Rect } };
  expect(cuerpo.datos.rect).toEqual(rectFirma('arribaDerecha', A4_APAISADA));
  expect(cuerpo.datos.rect).toEqual([546, 465, 786, 539]);
});

/** Marca «en varias páginas» y las escribe. */
function enVarias(escritas: string, cuales = ''): void {
  act(() => casillaDeVarias()!.click());
  escribirPaginas(escritas);
  const lista = [...host.querySelectorAll('select')].at(-1)!;
  act(() => {
    lista.value = cuales;
    lista.dispatchEvent(new Event('change', { bubbles: true }));
  });
}
const casillaDeVarias = () =>
  [...host.querySelectorAll('label')]
    .find((l) => l.textContent?.includes(t('pdf.dialog.firmar.somePages')))
    ?.querySelector<HTMLInputElement>('input');
const campoDePaginas = () => host.querySelector<HTMLInputElement>('input[placeholder="1,3,5-8"]');
function escribirPaginas(texto: string): void {
  act(() => {
    campoDePaginas()!.value = texto;
    campoDePaginas()!.dispatchEvent(new Event('input', { bubbles: true }));
  });
}
function conCertificado(): void {
  const pestana = [...host.querySelectorAll<HTMLButtonElement>('[role="tab"]')].find((b) =>
    b.textContent?.includes(t('pdf.dialog.firmar.modo.certificado')),
  )!;
  act(() => pestana.click());
}
const DISTINTAS: Pagina[] = [
  pagina(1, A4),
  { ...pagina(2, A4), ancho: 842, alto: 595, rotacion: 90 },
  pagina(3, A4),
  pagina(4, A5),
];

test('en varias páginas, se coloca en la primera y viajan las elegidas', () => {
  montar(DISTINTAS, undefined, { 2: '<svg data-hoja="2"></svg>' });
  dibujar();
  expect(host.querySelector('input[type="number"]')).not.toBeNull();
  enVarias('4,2-3', 'pares');
  expect(host.textContent).not.toContain(t('pdf.dialog.firmar.somePagesCert'));
  // El número de una sola página sobra, y se enseña la hoja en la que se coloca.
  expect(host.querySelector('input[type="number"]')).toBeNull();
  expect(host.querySelector('[data-hoja="2"]')).not.toBeNull();
  const { datos } = enviar() as { datos: Record<string, unknown> };
  expect(datos).toMatchObject({ pagina: 1, todas_las_paginas: true, paginas: '4,2-3:pares' });
  expect(datos.rect).toEqual(rectFirma('abajoIzquierda', A4, 90));
});

test('con certificado también viajan, y se dice que es una sola firma', () => {
  montar(DISTINTAS);
  conCertificado();
  expect(host.textContent).not.toContain(t('pdf.dialog.firmar.somePagesCert'));
  enVarias('4,3');
  expect(host.textContent).toContain(t('pdf.dialog.firmar.somePagesCert'));
  const { datos } = enviar() as { datos: Record<string, unknown> };
  expect(datos).toMatchObject({ Pagina: 2, TodasLasPaginas: true, Paginas: '4,3' });
  expect(datos.Rect).toEqual(rectFirma('abajoIzquierda', A4));
});

test('unas páginas que no hay no se envían, y sin firma visible no se preguntan', () => {
  montar(DISTINTAS);
  dibujar();
  enVarias('9');
  expect(host.querySelector('form')!.checkValidity()).toBe(false);
  escribirPaginas('');
  expect(host.querySelector('form')!.checkValidity()).toBe(true);
  act(() => host.querySelector<HTMLInputElement>('input[data-firma-visible]')!.click());
  expect(campoDePaginas()).toBeNull();
  expect(casillaDeVarias()).toBeUndefined();
  const { datos } = enviar() as { datos: Record<string, unknown> };
  expect(datos.todas_las_paginas).toBeUndefined();
});

test('dentro de un campo del documento no se eligen páginas', () => {
  montar(DISTINTAS, {
    nombre: 'firma',
    tipo: 'Sig',
    pagina: 0,
    rect: [10, 10, 90, 40],
    firma: {},
  } as unknown as Campo);
  expect(casillaDeVarias()).toBeUndefined();
});

test('con certificado, el mismo recuadro va en `Rect`', () => {
  montar([pagina(1, A4)]);
  conCertificado();
  elegir('abajoDerecha');
  // Sin certificado cargado «Aplicar» está desactivado; el formulario se envía
  // igualmente para mirar el cuerpo, que es lo que importa aquí.
  const cuerpo = enviar() as { op: string; datos: { Rect: Rect } };
  expect(cuerpo.op).toBe('firmar-certificado');
  expect(cuerpo.datos.Rect).toEqual([299, 56, 539, 130]);
});

test('la miniatura pone el recuadro donde va a caer', () => {
  montar([pagina(1, A4)]);
  elegir('arribaDerecha');
  const recuadro = host.querySelector<HTMLElement>('[data-recuadro-firma]')!;
  // Arriba a la derecha en coordenadas de pantalla: poco «top», mucho «left».
  expect(parseFloat(recuadro.style.left)).toBeGreaterThan(50);
  expect(parseFloat(recuadro.style.top)).toBeLessThan(10);
  expect(host.querySelector('[data-miniatura-firma]')!.getAttribute('aria-hidden')).toBe('true');
});

test('las dos copias de la página no comparten identificadores', () => {
  montar([pagina(1, A4)], undefined, { 1: '<svg><clipPath id="sypdf-h-p1-rec1"/></svg>' });
  elegir('dibujada');
  const ids = [...host.querySelectorAll('clipPath')].map((e) => e.id);
  expect(ids.toSorted()).toEqual(['sypdf-firma-dibujada-h-p1-rec1', 'sypdf-firma-h-p1-rec1']);
});

test('sin firma visible no se ofrece dónde ponerla y el recuadro va a cero', () => {
  montar([pagina(1, A4)]);
  dibujar();
  const visible = host.querySelector<HTMLInputElement>('input[data-firma-visible]')!;
  act(() => {
    visible.click();
  });
  expect(host.querySelector('input[name="posicion-firma"]')).toBeNull();
  const cuerpo = enviar() as { datos: { rect: Rect } };
  expect(cuerpo.datos.rect).toEqual([0, 0, 0, 0]);
});

test('cada opción mide al menos 44 px en el móvil, con cualquier base de letra', () => {
  montar([pagina(1, A4)]);
  const opciones = [...host.querySelectorAll('[data-posiciones-firma] > label')];
  // Las cuatro esquinas y «Dibujar en la página».
  expect(opciones).toHaveLength(5);
  for (const o of opciones) {
    // `min-h-11` son 2.75rem, 38,5 px con la letra a 14: el suelo tiene que ir en px.
    expect(o.className).toContain('max-sm:min-h-[max(44px,2.75rem)]');
    expect(o.className).not.toContain('min-h-11');
  }
});

test('con la aplicación oficial no se ofrece dónde poner la firma', () => {
  montar([pagina(1, A4)]);
  const pestana = [...host.querySelectorAll<HTMLButtonElement>('[role="tab"]')].find((b) =>
    b.textContent?.includes(t('pdf.dialog.firmar.modo.oficial')),
  )!;
  act(() => {
    pestana.click();
  });
  expect(host.querySelector('input[name="posicion-firma"]')).toBeNull();
  expect(casillaDeVarias()).toBeUndefined();
});

/** El área donde se dibuja, con el tamaño de la página en píxeles (1 px = 1 pt). */
function areaDeDibujo(p: Pagina): HTMLElement {
  const area = host.querySelector<HTMLElement>('[data-dibujar-firma]')!;
  area.setPointerCapture = () => undefined;
  area.getBoundingClientRect = () =>
    ({ left: 0, top: 0, width: p.ancho, height: p.alto }) as DOMRect;
  return area;
}

test('dibujar el recuadro sobre la página lo manda al motor y no borra la rúbrica', () => {
  const p = pagina(1, A4);
  montar([p]);
  dibujar();
  elegir('dibujada');
  const area = areaDeDibujo(p);
  expect(area.getAttribute('aria-describedby')).toBe('ayuda-dibujar-firma');
  // De (100, 300) a (340, 320) en pantalla: en el PDF, con el eje vertical al revés.
  act(() => {
    area.dispatchEvent(new PointerEvent('pointerdown', { clientX: 100, clientY: 300 }));
  });
  act(() => {
    area.dispatchEvent(new PointerEvent('pointermove', { clientX: 340, clientY: 320 }));
  });
  act(() => {
    area.dispatchEvent(new PointerEvent('pointerup', { clientX: 340, clientY: 320 }));
  });
  const esperado = recuadroArrastrado(A4, [100, 542], [340, 522]);
  // Se ve donde se ha dibujado.
  const recuadro = host.querySelector<HTMLElement>('[data-recuadro-dibujado]')!;
  expect(parseFloat(recuadro.style.left)).toBeCloseTo((100 / 595) * 100, 1);
  const cuerpo = enviar() as { datos: { rect: Rect; trazos: [number, number][][] } };
  expect(cuerpo.datos.rect).toEqual(esperado);
  // El trazo del lienzo sigue ahí y cae dentro del recuadro dibujado.
  expect(cuerpo.datos.trazos.flat().length).toBeGreaterThan(0);
  for (const [x, y] of cuerpo.datos.trazos.flat()) {
    expect(x).toBeGreaterThanOrEqual(esperado[0]);
    expect(x).toBeLessThanOrEqual(esperado[2]);
    expect(y).toBeGreaterThanOrEqual(esperado[1]);
    expect(y).toBeLessThanOrEqual(esperado[3]);
  }
});

test('con el teclado, las flechas mueven el recuadro y + lo agranda', () => {
  const p = pagina(1, A4);
  montar([p]);
  dibujar();
  elegir('dibujada');
  const area = areaDeDibujo(p);
  const tecla = (key: string, shiftKey = false) =>
    act(() => {
      area.dispatchEvent(new KeyboardEvent('keydown', { key, shiftKey, bubbles: true }));
    });
  tecla('ArrowRight', true); // un 10 % de 842 a la derecha
  tecla('ArrowUp'); // y un 1 % hacia ARRIBA en pantalla, que en el PDF es sumar
  tecla('+');
  const cuerpo = enviar() as { datos: { rect: Rect } };
  const movido = moverRecuadro(A4, moverRecuadro(A4, [56, 56, 296, 130], 84.2, 0), 0, 8.42);
  // Medio punto de holgura: cada paso se guarda redondeado.
  escalarRecuadro(A4, movido, 1.1).forEach((v, i) =>
    expect(Math.abs(cuerpo.datos.rect[i]! - v)).toBeLessThanOrEqual(0.5),
  );
});

test('el recuadro dibujado se queda al cambiar de pestaña y el certificado lo usa', () => {
  const p = pagina(1, A4);
  montar([p]);
  elegir('dibujada');
  const area = areaDeDibujo(p);
  act(() => {
    area.dispatchEvent(new PointerEvent('pointerdown', { clientX: 300, clientY: 100 }));
  });
  act(() => {
    area.dispatchEvent(new PointerEvent('pointerup', { clientX: 300, clientY: 100 }));
  });
  conCertificado();
  const cuerpo = enviar() as { datos: { Rect: Rect } };
  expect(cuerpo.datos.Rect).toEqual(recuadroArrastrado(A4, [300, 742], [300, 742]));
});

/** Un campo de firma vacío como lo describe el motor. */
const CLIENTE: Campo = {
  nombre: 'Cliente',
  tipo: 'firma',
  pagina: 0,
  rect: [20, 250, 220, 310],
  obligatorio: false,
  solo_lectura: false,
  firma: { firmado: false, motivos: ['Conforme', 'Con reservas'], motivo_fijo: true, certifica: 2 },
};

test('en un campo de firma, la firma va dentro y con lo que pide', () => {
  montar([pagina(1, A4)], CLIENTE);
  // Solo con certificado, y sin elegir sitio: el sitio es el del campo.
  const pestanas = [...host.querySelectorAll('[role="tab"]')];
  expect(pestanas.map((p) => p.textContent)).toEqual([t('pdf.dialog.firmar.modo.certificado')]);
  expect(host.querySelector('input[name="posicion-firma"]')).toBeNull();
  expect(host.querySelector('input[data-firma-visible]')).toBeNull();
  expect(host.querySelector('[data-firma-en-campo="Cliente"]')!.textContent).toContain(
    t('pdf.dialog.firmar.campoCertifica'),
  );
  // Motivo fijo: se elige entre los del formulario, y empieza por el primero.
  const motivo = host.querySelector<HTMLSelectElement>('select')!;
  expect([...motivo.options].map((o) => o.value)).toEqual(['Conforme', 'Con reservas']);
  const cuerpo = enviar() as {
    op: string;
    datos: { Campo: string; Motivo: string; Bloquear: boolean; Rect: Rect };
  };
  expect(cuerpo.op).toBe('firmar-certificado');
  expect(cuerpo.datos.Campo).toBe('Cliente');
  expect(cuerpo.datos.Motivo).toBe('Conforme');
  // El campo pide certificar: la casilla lo dice y no se puede quitar.
  expect(cuerpo.datos.Bloquear).toBe(true);
  expect(cuerpo.datos.Rect).toEqual([20, 250, 220, 310]);
});

test('sin campo no viaja ninguno', () => {
  montar([pagina(1, A4)]);
  conCertificado();
  const cuerpo = enviar() as { datos: Record<string, unknown> };
  expect('Campo' in cuerpo.datos).toBe(false);
});
