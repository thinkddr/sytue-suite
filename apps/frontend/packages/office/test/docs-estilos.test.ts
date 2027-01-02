/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los estilos propios de Docus: los vectores que recorre también la app nativa
 * (`estilos_propios_test.go`) y lo que hace el folio con la selección.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
if (typeof document === 'undefined') GlobalRegistrator.register();

import { describe, expect, test } from 'bun:test';
import {
  absorberLetra,
  conValor,
  estiloDeBloque,
  estiloPorId,
  formatoDeBloque,
  frenteA,
  leerEstilos,
  nuevoId,
  ponerEstilo,
  reaplicarEstilos,
  sinEstilo,
  valorDeEstilo,
  type EstiloPropio,
} from '../src/editor/estilosPropios';
import vectores from './vectores/docus-estilos.json';

const enFolio = (html: string): HTMLElement => {
  const raiz = document.createElement('div');
  raiz.innerHTML = html;
  return raiz;
};

describe('los vectores que comparte con la app nativa', () => {
  test.each(vectores.leer.map((c) => [c.nombre, c] as const))('leer: %s', (_, c) => {
    expect(JSON.stringify(leerEstilos(c.capa))).toBe(c.sale);
  });

  test.each(vectores.valores.map((c) => [c.nombre, c] as const))('%s', (_, c) => {
    const es = leerEstilos(JSON.stringify(c.estilos));
    expect(valorDeEstilo(es, c.id, c.prop)).toBe(c.valor);
    expect(conValor(es, estiloPorId(es, c.id)!, c.prop, c.pone)).toBe(c.css);
  });

  test.each(vectores.casos.map((c) => [c.nombre, c] as const))('%s', (_, c) => {
    const raiz = enFolio(c.entra);
    const es = leerEstilos(JSON.stringify(c.estilos));
    let quedan: EstiloPropio[] = es;
    if (c.que === 'poner')
      Array.from(raiz.children).forEach((el) => ponerEstilo(el as HTMLElement, es, c.id ?? ''));
    else if (c.que === 'reaplicar') {
      quedan = leerEstilos(JSON.stringify('ahora' in c ? c.ahora : []));
      reaplicarEstilos(raiz, es, quedan, (el) => el.closest('[data-sytue-seccion]') !== null);
    } else if (c.que === 'borrar') {
      quedan = sinEstilo(es, c.id ?? '');
      reaplicarEstilos(raiz, es, quedan);
    } else {
      const el = raiz.firstElementChild as HTMLElement;
      const based = estiloDeBloque(es, el);
      const nuevo: EstiloPropio = {
        id: nuevoId(es, c.id ?? ''),
        name: c.id ?? '',
        type: 'p',
        based,
        next: '',
        css: frenteA(es, formatoDeBloque(el), based),
      };
      quedan = [...es, nuevo];
      absorberLetra(el);
      ponerEstilo(el, es, nuevo.id, quedan);
    }
    expect(raiz.innerHTML).toBe(enFolio(c.sale).innerHTML);
    expect(JSON.stringify(quedan)).toBe(c.quedan);
  });
});
