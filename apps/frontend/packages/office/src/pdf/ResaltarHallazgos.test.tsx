/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { expect, test } from 'bun:test';
import { render } from 'preact';
import { docsT } from '../i18n';
import type { ZonaEncontrada } from './censurarBusqueda';
import { ListaDeHallazgos, loDeAntes, MAX_RESULTADOS } from './ResaltarHallazgos';
import { VistaContext, type Hallazgos, type VistaPdf } from './vista';

if (typeof document === 'undefined') GlobalRegistrator.register();

const t = docsT('es');

test('con muchos se enseña el tramo de la lista donde está el que se mira', () => {
  const lista: ZonaEncontrada[] = Array.from({ length: 2 * MAX_RESULTADOS + 5 }, (_, i) => ({
    pagina: 1,
    zonas: [],
    texto: `n${i}`,
  }));
  const vista = {
    hallazgos: { lista, cual: 2 * MAX_RESULTADOS + 4 },
    setHallazgos(h: Hallazgos) {
      vista.hallazgos = h;
    },
  };
  const idas: number[] = [];
  const montado = document.createElement('div');
  render(
    <VistaContext.Provider value={vista as unknown as VistaPdf}>
      <ListaDeHallazgos t={t} anotaciones={[]} onIrA={(n) => void idas.push(n)} />
    </VistaContext.Provider>,
    montado,
  );
  const filas = [...montado.querySelectorAll('button')];
  expect(filas.map((f) => f.querySelector('mark')!.textContent)).toEqual([
    'n600',
    'n601',
    'n602',
    'n603',
    'n604',
  ]);
  expect(filas[4]!.getAttribute('aria-current')).toBe('true');
  expect(montado.textContent).toContain(
    t('pdf.comments.showing', { n: '5', total: String(lista.length) }),
  );
  filas[1]!.click();
  expect([vista.hallazgos.cual, ...idas]).toEqual([2 * MAX_RESULTADOS + 1, 2]);
  render(null, montado);
});

test('lo de antes se acorta por una palabra', () => {
  expect(loDeAntes('Vence el ')).toBe('Vence el ');
  expect(loDeAntes('según lo dispuesto en la cláusula octava, el ')).toBe(
    '…la cláusula octava, el ',
  );
  expect(loDeAntes('x'.repeat(40))).toBe(`…${'x'.repeat(24)}`);
});
