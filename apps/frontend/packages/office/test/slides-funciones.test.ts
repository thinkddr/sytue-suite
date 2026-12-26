/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las funciones de Diapos del 2026-12-21 contra los VECTORES COMPARTIDOS con la app nativa
 * (test/vectores/diapos-funciones.json) y, además, lo que la web no puede romper: agrupar
 * los pasos de deshacer, y que una presentación sin nada nuevo se escriba igual que antes.
 *   cd apps/frontend && bun test packages/office/test/slides-funciones.test.ts
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
if (typeof document === 'undefined') GlobalRegistrator.register();

import { describe, expect, test } from 'bun:test';
import vectores from './vectores/diapos-funciones.json';
import { calcular, secciones } from './vectores/diapos-funciones';
import type { Slide, SlideBox, SlidesModel } from '../src/editor/types';
import { migrateSlide } from '../src/editor/slides/anim';
import { sanitizeConnectors } from '../src/editor/slides/connector';
import { sanitizeLayouts } from '../src/editor/slides/disenos';
import {
  AGRUPA_MS,
  anotarPaso,
  historialVacio,
  moverPaso,
  puedeMover,
} from '../src/editor/slides/deshacer';
import { conEstiloDeTexto, estiloDelTexto } from '../src/editor/slides/formato';
import {
  ordenDeLugares,
  buscarEnDiapos,
  siguienteHallazgo,
  textoDeHtml,
  letras,
} from '../src/editor/slides/buscar';
import { estiloContenido, estiloTexto, pegarFormato } from '../src/editor/slides/estilo';
import { fijarAvance, leerAvance, TIEMPOS_ENSAYADOS } from '../src/editor/slides/presentar';

describe('vectores compartidos con la app nativa', () => {
  const casos = vectores as unknown as Record<string, { en: unknown; sale: unknown }[]>;
  test('no falta ni sobra ninguna sección', () => {
    const delJson = Object.keys(casos).filter((k) => Array.isArray(casos[k]));
    expect(delJson.sort()).toEqual([...secciones].sort());
  });
  for (const seccion of secciones) {
    test(seccion, () => {
      expect(casos[seccion]!.length).toBeGreaterThan(0);
      for (const { en, sale } of casos[seccion]!)
        expect(JSON.parse(JSON.stringify(calcular(seccion, en)))).toEqual(sale as object);
    });
  }
});

const modelo = (notes: string): SlidesModel => ({ slides: [{ id: 'a', boxes: [], notes }] });

describe('deshacer', () => {
  test('lo seguido de un mismo grupo es un paso; una pausa u otro grupo, otro', () => {
    const [v0, v1, v2, v3, v4] = ['', 'h', 'ho', 'hol', 'hola'].map(modelo) as [
      SlidesModel,
      SlidesModel,
      SlidesModel,
      SlidesModel,
      SlidesModel,
    ];
    let h = historialVacio();
    h = anotarPaso(h, { antes: v0, despues: v1, grupo: 'notas', hora: 0 });
    h = anotarPaso(h, { antes: v1, despues: v2, grupo: 'notas', hora: 100 });
    h = anotarPaso(h, { antes: v2, despues: v3, grupo: 'notas', hora: 100 + AGRUPA_MS });
    h = anotarPaso(h, { antes: v3, despues: v4, grupo: 'mover', hora: 100 + AGRUPA_MS });
    expect(h.pasado).toHaveLength(3);
    const uno = moverPaso(h, v4, false)!;
    expect(uno.modelo).toBe(v3); // sin nadie más, la versión exacta, no una copia
    const dos = moverPaso(uno.historial, uno.modelo, false)!;
    const tres = moverPaso(dos.historial, dos.modelo, false)!;
    expect(tres.modelo).toBe(v0);
    expect(puedeMover(tres.historial, false)).toBe(false);
    expect(moverPaso(tres.historial, v0, false)).toBeNull();
    // Rehacer y, tras un cambio nuevo, ya no hay nada que rehacer.
    const re = moverPaso(tres.historial, v0, true)!;
    expect(re.modelo).toBe(v2);
    const otro = anotarPaso(re.historial, { antes: v2, despues: v4, hora: 9000 });
    expect(puedeMover(otro, true)).toBe(false);
  });

  test('dos cambios seguidos sin grupo son dos pasos, aunque sean a la vez', () => {
    let h = historialVacio();
    h = anotarPaso(h, { antes: modelo('a'), despues: modelo('b'), hora: 0 });
    h = anotarPaso(h, { antes: modelo('b'), despues: modelo('c'), hora: 0 });
    expect(h.pasado).toHaveLength(2);
  });

  test('un paso que ya no cambia nada se salta', () => {
    const base: SlidesModel = { slides: [{ id: 'a', boxes: [] }] };
    const conB: SlidesModel = { slides: [...base.slides, { id: 'b', boxes: [] }] };
    let h = anotarPaso(historialVacio(), { antes: modelo(''), despues: modelo('x'), hora: 0 });
    h = anotarPaso(h, { antes: base, despues: conB, hora: 1 });
    // Otra persona ya ha quitado la diapositiva «b»: deshacer su alta no hace nada, y se
    // pasa al paso de antes, el de las notas.
    const r = moverPaso(h, modelo('x'), false)!;
    expect(r.modelo).toEqual(modelo(''));
    expect(puedeMover(r.historial, false)).toBe(false);
  });
});

describe('buscar', () => {
  const slides: Slide[] = [
    {
      id: 'a',
      boxes: [{ id: 'x', x: 0, y: 0, w: 1, h: 1, html: '<p>uno uno</p>' }],
      notes: 'uno',
    },
    { id: 'b', boxes: [{ id: 'y', x: 0, y: 0, w: 1, h: 1, html: '<p>uno</p>' }] },
  ];
  test('reemplazar uno a uno no vuelve a lo recién escrito', () => {
    const hs = buscarEnDiapos(slides, 'uno');
    expect(hs).toHaveLength(4);
    const orden = ordenDeLugares(slides);
    // «uno» por «unouno»: el siguiente es el segundo de la caja, no el de dentro.
    expect(siguienteHallazgo(hs, hs[0]!, 3, orden)).toBe(1);
    expect(siguienteHallazgo(hs, hs[1]!, 3, orden)).toBe(2); // las notas de la misma
    expect(siguienteHallazgo(hs, hs[2]!, 3, orden)).toBe(3); // la diapositiva siguiente
    expect(siguienteHallazgo(hs, hs[3]!, 3, orden)).toBe(0); // y vuelta a empezar
  });
  test('las entidades y los párrafos', () => {
    expect(letras('a&amp;b &#xe9; &#233; &nada; &#0;')).toBe('a&b é é &nada; &#0;');
    expect(textoDeHtml('<ul><li>uno</li><li>dos</li></ul><p>tres<br>cuatro</p>')).toBe(
      'uno\ndos\ntres\ncuatro\n',
    );
    expect(textoDeHtml('<p title="a>b">x</p>')).toBe('x\n');
  });
});

describe('copiar formato', () => {
  test('el estilo del texto pasa sin tocar las letras', () => {
    const de =
      '<h2 style="text-align: center;"><span style="color: rgb(220, 38, 38);"><b>Título</b></span></h2>';
    const e = estiloDelTexto(de)!;
    const sale = conEstiloDeTexto('<p>Otro <i>texto</i></p>', e);
    const tpl = document.createElement('template');
    tpl.innerHTML = sale;
    expect(tpl.content.textContent).toBe('Otro texto');
    const h2 = tpl.content.querySelector('h2')!;
    expect(h2.style.textAlign).toBe('center');
    expect(sale).toContain('220, 38, 38');
  });
  test('ni el contenido, ni el sitio, ni el enlace', () => {
    const a: SlideBox = { id: 'a', x: 1, y: 2, w: 3, h: 4, html: '<p>a</p>', link: 'https://a.eu' };
    const b: SlideBox = { id: 'b', x: 5, y: 6, w: 7, h: 8, html: '<p>b</p>', link: 'https://b.eu' };
    expect(pegarFormato(b, { clase: 'text', valores: {} })).toEqual(b);
    expect(a.id).toBe('a');
  });
});

describe('lo que no cambia', () => {
  test('una presentación sin nada nuevo se escribe igual, byte a byte', () => {
    const slide: Slide = {
      id: 'a',
      boxes: [
        {
          id: 'x',
          x: 1,
          y: 2,
          w: 3,
          h: 4,
          html: '<p>x</p>',
          anims: [{ type: 'fade', order: 1, trigger: 'after' }],
        },
        {
          id: 'i',
          x: 1,
          y: 2,
          w: 3,
          h: 4,
          kind: 'image',
          html: '',
          src: 'data:image/png;base64,AA',
        },
      ],
      connectors: [
        { id: 'c', kind: 'straight', from: { boxId: 'x' }, to: { x: 1, y: 2 }, stroke: '#DC2626' },
      ],
      transition: 'fade',
    };
    expect(JSON.stringify(migrateSlide(slide))).toBe(JSON.stringify(slide));
    expect(JSON.stringify(sanitizeConnectors(slide.connectors, new Set(['x'])))).toBe(
      JSON.stringify(slide.connectors),
    );
    const d = { id: 'l', name: 'L', boxes: [{ id: 'm', x: 1, y: 2, w: 3, h: 4, html: '' }] };
    expect(JSON.stringify(sanitizeLayouts([d]))).toBe(JSON.stringify([d]));
    expect(estiloContenido(slide.boxes[0]!)).toEqual({});
    expect(estiloTexto(slide.boxes[0]!)).toEqual({});
  });
  test('el marcador de un diseño guarda su aspecto, y solo lo válido', () => {
    const [l] = sanitizeLayouts([
      {
        id: 'l',
        name: 'L',
        boxes: [
          { id: 'm', x: 1, y: 2, w: 3, h: 4, html: '', valign: 'middle', pad: 900, link: 'x' },
        ],
      },
    ]);
    expect(l!.boxes[0]!).toEqual({
      id: 'm',
      x: 1,
      y: 2,
      w: 3,
      h: 4,
      html: '',
      valign: 'middle',
      pad: 120,
    });
  });
  test('el avance ensayado se recuerda como los segundos', () => {
    fijarAvance(TIEMPOS_ENSAYADOS);
    expect(leerAvance()).toBe(TIEMPOS_ENSAYADOS);
    fijarAvance(0);
    expect(leerAvance()).toBe(0);
    localStorage.setItem('sytue.diapos.avance', '-7');
    expect(leerAvance()).toBe(0);
    localStorage.clear();
  });
});
