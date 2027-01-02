/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las hojas de etiquetas y los sobres (editor/papeleria.ts) dicen lo mismo que el núcleo de Go:
 * test/vectores/docus-papeleria.json, que escribe apps/nucleo/office/papeleria.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
if (!GlobalRegistrator.isRegistered) GlobalRegistrator.register();

import { describe, expect, test } from 'bun:test';
import {
  altosDe,
  anchosDe,
  combinarPieza,
  estiloDeImpresion,
  leerPieza,
  lineasHtml,
  margenesDe,
  MEDIDAS,
  piezaDelFolio,
  porHoja,
  sobreDe,
  SOBRES,
  tablaDePieza,
  textoDeCelda,
  valorDePieza,
} from '../src/editor/papeleria';
import vectores from './vectores/docus-papeleria.json';

describe('papelería: las mismas cuentas que el núcleo', () => {
  test('las medidas y los sobres que se ofrecen', () => {
    expect(MEDIDAS.map(valorDePieza)).toEqual(vectores.medidas);
    expect(SOBRES.map((s) => `${s.nombre}|${valorDePieza(sobreDe(s.ancho, s.alto))}`)).toEqual(
      vectores.sobres,
    );
  });

  for (const c of vectores.piezas)
    test(`«${c.valor}»`, () => {
      const p = leerPieza(c.valor);
      expect(p !== null).toBe(c.pieza !== undefined);
      if (!p) return;
      expect(valorDePieza(p)).toBe(c.canonico!);
      expect(anchosDe(p)).toEqual(c.anchos!);
      expect(altosDe(p)).toEqual(c.altos!);
      expect(margenesDe(p)).toEqual(c.margenes as [number, number, number, number]);
      expect(porHoja(p)).toBe(c.porHoja!);
      if (c.tabla) expect(tablaDePieza(p, ['uno', '', 'tres'])).toBe(c.tabla);
      expect(estiloDeImpresion(p)).toBe(c.impresion!);
    });

  test('el texto escrito a mano', () => {
    for (const c of vectores.textos) expect(lineasHtml(c.texto, vectores.campos)).toBe(c.html);
  });

  test('lo que dice una celda', () => {
    for (const c of vectores.celdas) {
      const td = document.createElement('td');
      td.innerHTML = c.html;
      expect(textoDeCelda(td)).toBe(c.texto);
    }
  });

  test('una etiqueta, o un sobre, por registro', () => {
    for (const c of vectores.combinar) {
      const folio = document.createElement('div');
      folio.innerHTML = tablaDePieza(leerPieza(c.valor)!, c.celdas);
      const pieza = piezaDelFolio(folio)!;
      combinarPieza(pieza, c.registros as unknown as Record<string, string>[]);
      const suyo = document.createElement('div');
      suyo.innerHTML = c.html;
      expect(folio.innerHTML).toBe(suyo.innerHTML);
      expect(piezaDelFolio(folio)).not.toBeNull();
    }
  });
});
