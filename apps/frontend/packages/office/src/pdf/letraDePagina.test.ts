/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Dónde y con qué letra se escribe un texto para que caiga encima de lo pintado, y qué letras
 * del dibujo se esconden.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { describe, expect, test } from 'bun:test';
import type { Pagina } from './api';
import {
  baseDelRenglon,
  enLaHoja,
  esconder,
  familiaDe,
  fondoPara,
  hastaElBorde,
  medidasDe,
  renglonesDe,
  SIN_MEDIR,
  sitioDe,
  vaSuelto,
} from './letraDePagina';
import type { TextoDePagina } from './textosDePagina';

if (typeof document === 'undefined') GlobalRegistrator.register();

const hoja = { numero: 1, ancho: 400, alto: 600, rotacion: 0, caja: [0, 0, 400, 600] } as Pagina;
/** A 50 de la izquierda y 100 de arriba, con el cuerpo a 10 y los renglones cada 12. */
const bloque = (texto: string, renglones = 1, mas: Partial<TextoDePagina> = {}): TextoDePagina => {
  const alto = 11.5 + 12 * (renglones - 1);
  return {
    id: 'a',
    pagina: 0,
    texto,
    rect: [50, 500 - alto, 250, 500],
    ancho: 200,
    alto,
    tamano: 10,
    interlineado: 12,
    alinear: 'izquierda',
    ...mas,
  };
};
const dibujo = (dentro: string): Element => {
  const d = document.createElement('div');
  d.innerHTML = `<svg viewBox="0 0 400 600">${dentro}</svg>`;
  return d.firstElementChild!;
};
/** Un renglón de los que se seleccionan: cada palabra, dónde empieza y lo que ocupa. */
const renglon = (y: number, ...palabras: [number, number, string][]): string =>
  `<text transform="matrix(1 0 0 1 50 ${y})" font-size="10">${palabras
    .map(([x, w, p]) => `<tspan x="${x}" textLength="${w}">${p}</tspan>`)
    .join('')}</text>`;
const capa = (...r: string[]) => dibujo(`<g class="sypdf-1-t">${r.join('')}</g>`);
/** Todas las letras miden medio cuerpo. */
const medir = (texto: string) => [...texto].length / 2;
const cerca = (a: readonly number[], b: readonly number[]) =>
  a.forEach((v, i) => expect(v).toBeCloseTo(b[i]!, 3));

describe('el sitio de un bloque', () => {
  test('derecho, su esquina de arriba a la izquierda', () => {
    const s = sitioDe(hoja, bloque('a'));
    cerca([s.x, s.y, s.cos, s.sen], [50, 100, 1, 0]);
    expect(hastaElBorde(hoja, s, 10)).toBeCloseTo(345);
  });

  test('girado, la esquina donde empieza a leerse', () => {
    // De abajo arriba: ocupa 11,5 de ancho y 200 de alto.
    const b = bloque('a', 1, { giro: 270, rect: [50, 300, 61.5, 500] });
    const s = sitioDe(hoja, b);
    cerca([s.x, s.y], [50, 300]);
    cerca(enLaHoja(s, 200, 0), [50, 100]);
    cerca(enLaHoja(s, 0, 11.5), [61.5, 300]);
    expect(hastaElBorde(hoja, s, 10)).toBeCloseTo(295);
    const otro = sitioDe(hoja, bloque('a', 1, { giro: 90, rect: [50, 300, 61.5, 500] }));
    cerca([otro.x, otro.y], [61.5, 100]);
  });

  test('en una hoja girada, donde se ve', () => {
    const girada = { ...hoja, ancho: 600, alto: 400, rotacion: 90 } as Pagina;
    const b = bloque('a', 1, { rect: [100, 50, 111.5, 250] });
    cerca([sitioDe(girada, b).x, sitioDe(girada, b).y], [50, 100]);
  });

  test('donde no queda sitio, no hay tope: el motor tampoco lo pone', () => {
    const b = bloque('a', 1, { rect: [370, 488.5, 390, 500], ancho: 20 });
    expect(hastaElBorde(hoja, sitioDe(hoja, b), 10)).toBe(Infinity);
  });
});

test('los renglones que tiene, y si se parten solos', () => {
  expect([1, 2, 5].map((n) => renglonesDe(bloque('a', n)))).toEqual([1, 2, 5]);
  expect(vaSuelto(bloque('una línea'))).toBe(true);
  expect(vaSuelto(bloque('dos\nlíneas', 2))).toBe(true);
  expect(vaSuelto(bloque('un párrafo partido', 2))).toBe(false);
  expect(vaSuelto(bloque('una línea', 1, { alinear: 'justificado' }))).toBe(false);
  // Lo que hay de más entre sus párrafos no son renglones.
  const separados = bloque('uno\ndos\ntres', 6, { entre_parrafos: 18 });
  expect(renglonesDe(separados)).toBe(3);
  // Uno nuevo: si se ha dicho la anchura, no.
  expect(vaSuelto(bloque('', 1, { id: '', ancho: 0 }))).toBe(true);
  expect(vaSuelto(bloque('', 1, { id: '' }))).toBe(false);
  expect(vaSuelto(bloque('', 1, { id: '', ancho: 0, alinear: 'centro' }))).toBe(false);
});

test('la letra: la suya por si está, y si no la de su clase', () => {
  expect(familiaDe({ tamano: 1, fuente: 'Garamond-Bold', remate: true })).toMatch(
    /^"Garamond", "Times New Roman"/,
  );
  expect(familiaDe({ tamano: 1 })).toMatch(/^Arial/);
  expect(familiaDe({ tamano: 1, ancho_fijo: true })).toMatch(/monospace$/);
  expect(familiaDe({ tamano: 1, fuente: 'x";}*{' })).toMatch(/^"x", Arial/);
  // Sin poder medirla, la línea base es la de Arial: (12 + (0,905 - 0,212) · 10) / 2.
  expect(baseDelRenglon({ tamano: 10 }, 12)).toBeCloseTo(9.465);
});

describe('cómo hay que escribir para que caiga encima', () => {
  test('la separación sale de lo que ocupa cada palabra', () => {
    // Doce letras (con el espacio) que ocupan 72 y con la nuestra ocuparían 60.
    const m = medidasDe(
      capa(renglon(109, [0, 42, 'Buenos '], [42, 30, 'aires'])),
      hoja,
      bloque('Buenos aires'),
      medir,
    );
    expect(m.separacion({ tamano: 10 })).toBeCloseTo(0.1);
    expect([m.primero, m.resto]).toEqual([0, 0]);
    // De una letra que no hay en el bloque no se sabe nada.
    expect(m.separacion({ tamano: 10, negrita: true })).toBe(0);
  });

  test('lo que el bloque dice que las separa no es que midan distinto', () => {
    // Siete letras a medio cuerpo, a la mitad de anchas, con 1 punto detrás de cada una, y 4 de
    // más en el espacio; la que se pinta mide además un punto más por palabra.
    const b = bloque('Buenos aires', 1, { entre_letras: 1, entre_palabras: 4, ancho_letra: 50 });
    const m = medidasDe(
      capa(renglon(109, [0, 17.5 + 7 + 4, 'Buenos '], [28.5, 12.5 + 5, 'aires'])),
      hoja,
      b,
      medir,
    );
    // Lo que se ve menos de cada letra, medio cuerpo por la mitad, se quita de detrás.
    expect(m.separacion(b)).toBeCloseTo(0.1 - 0.25);
    expect(m.separacion({ ...b, entre_letras: 3 })).toBeCloseTo(0.3 - 0.25);
    expect(m.separacion({ ...b, ancho_letra: 200 })).toBeCloseTo(0.1 + 0.5);
    // Sin haberla medido, como si midieran medio cuerpo.
    const otra = { tamano: 20, negrita: true, entre_letras: 1, ancho_letra: 80 };
    expect(m.separacion(otra)).toBeCloseTo(0.05 - 0.1);
    expect(SIN_MEDIR.separacion({ tamano: 10 })).toBe(0);
  });

  test('cada letra, la suya; y nunca un disparate', () => {
    const b = bloque('uno dos', 1, {
      tramos: [
        { tamano: 10, hasta: 4 },
        { tamano: 10, negrita: true, hasta: 7 },
      ],
    });
    const m = medidasDe(capa(renglon(109, [0, 18, 'uno '], [18, 60, 'dos'])), hoja, b, medir);
    expect(m.separacion({ tamano: 10 })).toBeCloseTo(-0.05);
    expect(m.separacion({ tamano: 10, negrita: true })).toBe(0.12);
  });

  test('en un renglón justificado los espacios no cuentan, salvo en el último', () => {
    const b = bloque('aa bb cc dd', 2, { alinear: 'justificado' });
    const m = medidasDe(
      capa(
        renglon(109, [0, 100, 'aa '], [100, 11, 'bb']),
        renglon(121, [0, 15, 'cc '], [15, 11, 'dd']),
      ),
      hoja,
      b,
      medir,
    );
    // Sin el «aa » estirado: 11 + 15 + 11 contra 10 + 15 + 10, entre siete letras.
    expect(m.separacion({ tamano: 10 })).toBeCloseTo(0.2 / 7);
  });

  test('las listas y las sangrías, con la distancia que tienen', () => {
    const lista = medidasDe(
      capa(
        renglon(109, [0, 4, '• '], [18, 20, 'uno ']),
        renglon(121, [18, 20, 'más']),
        renglon(133, [0, 4, '• '], [18, 20, 'dos']),
      ),
      hoja,
      bloque('•\tuno más\n•\tdos', 3),
      medir,
    );
    expect([lista.primero, lista.resto]).toEqual([0, 18]);
    // Aunque ningún punto se parta.
    const corta = capa(renglon(109, [0, 4, '• '], [18, 20, 'uno']));
    expect(medidasDe(corta, hoja, bloque('•\tuno'), medir).resto).toBe(18);
    const parrafo = capa(renglon(109, [12, 20, 'uno ']), renglon(121, [0, 20, 'más']));
    const sangrado = medidasDe(parrafo, hoja, bloque('uno más', 2), medir);
    expect([sangrado.primero, sangrado.resto]).toEqual([12, 0]);
    // Centrado, lo que falta por la izquierda no es sangría.
    const centrado = bloque('uno más', 2, { alinear: 'centro' });
    expect(medidasDe(parrafo, hoja, centrado, medir).primero).toBe(0);
  });

  test('una llamada de nota es de su renglón, aunque vaya más arriba', () => {
    const b = bloque('uno9 dos', 1, {
      tramos: [
        { tamano: 10, hasta: 3 },
        { tamano: 6, negrita: true, hasta: 4 },
        { tamano: 10, hasta: 8 },
      ],
    });
    const m = medidasDe(
      capa(renglon(109, [0, 18, 'uno'], [23, 18, 'dos']), renglon(104.5, [18, 3.6, '9'])),
      hoja,
      b,
      medir,
    );
    expect(m.separacion({ tamano: 10 })).toBeCloseTo(0.1);
    expect(m.separacion({ tamano: 6, negrita: true })).toBeCloseTo(0.1);
  });

  test('el guion de una palabra partida se pinta y no se dice', () => {
    const m = medidasDe(
      capa(renglon(109, [0, 36, 'compa-']), renglon(121, [0, 24, 'ñero'])),
      hoja,
      bloque('compañero', 2),
      medir,
    );
    expect(m.separacion({ tamano: 10 })).toBeCloseTo(0.1);
  });

  test('girado, lo de su rumbo', () => {
    // De abajo arriba, a 9 de su borde izquierdo.
    const d = dibujo(
      `<g class="sypdf-1-t"><text transform="matrix(0 -1 1 0 59 290)"><tspan x="0" textLength="18">uno</tspan></text></g>`,
    );
    const b = bloque('uno', 1, { giro: 270, rect: [50, 300, 61.5, 500] });
    expect(medidasDe(d, hoja, b, medir).separacion({ tamano: 10 })).toBeCloseTo(0.1);
  });

  test('si lo pintado no es lo que dice el bloque, no se mide', () => {
    const d = capa(renglon(109, [0, 60, 'uno'], [60, 90, 'intruso']));
    expect(medidasDe(d, hoja, bloque('uno'), medir).separacion({ tamano: 10 })).toBe(0);
    // Ni con lo de otro renglón, otra columna u otro rumbo.
    const otros = capa(
      renglon(109, [0, 18, 'uno'], [260, 90, 'lejos']),
      renglon(300, [0, 90, 'abajo']),
      `<text transform="matrix(0 1 -1 0 60 105)"><tspan x="0" textLength="90">girado</tspan></text>`,
    );
    expect(medidasDe(otros, hoja, bloque('uno'), medir).separacion({ tamano: 10 })).toBeCloseTo(
      0.1,
    );
  });
});

describe('lo pintado se esconde', () => {
  const letras = (x: string, y: number, l: string, matriz = '1 0 0 1 50 0') =>
    `<text aria-hidden="true" transform="matrix(${matriz})" x="${x}" y="${y}">${l}</text>`;
  const oculto = (e: Element | null) => (e as SVGElement).style.visibility === 'hidden';

  test('solo lo suyo, y vuelve a verse', () => {
    const d = dibujo(
      letras('0 5', 109, 'ab') +
        letras('0 5', 300, 'cd') +
        letras('0 5', 109, 'ef', '0 1 -1 0 170 105'),
    );
    const { bien, volver } = esconder(d, hoja, bloque('ab'));
    const t = [...d.querySelectorAll('text')];
    expect([bien, ...t.map(oculto)]).toEqual([true, true, false, false]);
    volver();
    expect(t.map(oculto)).toEqual([false, false, false]);
  });

  test('de una cadena que sigue en otra columna, solo sus letras', () => {
    const d = dibujo(letras('0 5 250 255', 109, 'abcd'));
    const { volver } = esconder(d, hoja, bloque('ab'));
    const t = d.querySelector('text')!;
    expect([oculto(t), ...[...t.children].map(oculto)]).toEqual([false, true, true, false, false]);
    expect(t.textContent).toBe('abcd');
    volver();
    expect([t.children.length, t.textContent]).toEqual([0, 'abcd']);
  });

  test('también las que son dibujos', () => {
    const d = dibujo(
      '<g aria-hidden="true"><use transform="matrix(1 0 0 -1 60 109)"/><use transform="matrix(1 0 0 -1 60 400)"/><use transform="matrix(0 1 1 0 60 109)"/></g>',
    );
    expect(esconder(d, hoja, bloque('a')).bien).toBe(true);
    expect([...d.querySelectorAll('use')].map(oculto)).toEqual([true, false, false]);
  });

  test('y las rayas de su texto, sin tocar lo que no son', () => {
    const d = dibujo(
      letras('0 5', 109, 'ab') +
        [
          'M50 110.3H70', // la que lo subraya
          'M50 105.9H60V106.5H50Z', // una hecha de un rectángulo
          'M50 300H70', // en otro sitio
          'M50 110.3H290', // una que va de lado a lado de la hoja
          'M60 100.5V111', // de una tabla
          'M50 110.3C55 110 60 110 70 110.3',
        ]
          .map((x) => `<path d="${x}"/>`)
          .join(''),
    );
    const rayas = () => [...d.querySelectorAll('path')].map(oculto);
    esconder(d, hoja, bloque('ab'));
    expect(rayas()).not.toContain(true);
    const tramos = [
      { tamano: 10, hasta: 1 },
      { tamano: 10, tachado: true, hasta: 2 },
    ];
    const { volver } = esconder(d, hoja, bloque('ab', 1, { tramos }));
    expect(rayas()).toEqual([true, true, false, false, false, false]);
    volver();
    expect(rayas()).not.toContain(true);
    esconder(d, hoja, bloque('ab', 1, { subrayado: true }));
    expect(rayas()[0]).toBe(true);
  });

  test('si no están —la página viene como imagen—, se dice', () => {
    expect(esconder(dibujo('<image/>'), hoja, bloque('abc')).bien).toBe(false);
  });
});

test('lo que tapa lo que no se puede esconder es blanco, salvo que se escriba en claro', () => {
  expect([undefined, '#000000', '#1a3b8c', '#ffffff', '#ffee99'].map(fondoPara)).toEqual([
    '#ffffff',
    '#ffffff',
    '#ffffff',
    '#404040',
    '#404040',
  ]);
});
