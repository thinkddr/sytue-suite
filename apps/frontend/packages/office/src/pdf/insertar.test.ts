/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import { expect, test } from 'bun:test';
import { camposDeInsertar, camposDeReemplazar } from './insertar';

test('se manda solo lo de la opción elegida', () => {
  expect(camposDeInsertar('blank', ' 3 ', '2', '1-4', '5')).toEqual({ tras: '3', blancas: '2' });
  expect(camposDeInsertar('copy', '0', '2', '1-4', '5')).toEqual({ tras: '0', paginas: '1-4' });
  // Los ficheros van aparte, en `rutas`; de ellos, las páginas que se digan o todas.
  expect(camposDeInsertar('files', '7', '2', '1-4', ' 5 ')).toEqual({ tras: '7', de: '5' });
  expect(camposDeInsertar('files', '7', '2', '1-4', ' ')).toEqual({ tras: '7' });
});

test('reemplazar manda las que se quitan, de dónde salen las nuevas y si se conserva lo puesto', () => {
  expect(camposDeReemplazar('2-3', '', false)).toEqual({ paginas: '2-3' });
  expect(camposDeReemplazar('2-3', '1,4', true)).toEqual({
    paginas: '2-3',
    de: '1,4',
    conservar: '1',
  });
});
