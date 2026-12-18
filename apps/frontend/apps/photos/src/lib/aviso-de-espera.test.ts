/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import { expect, test } from 'bun:test';
import { catalogs } from '@sytue/i18n';
import { useT } from '../i18n/index.js';
import { avisoDeEspera } from './aviso-de-espera.js';

const FUSION = catalogs.es['vault.releaseMerging'] as string;

// Una fusión que para la subida no es un fallo, pero las fotos que no subieron se
// nombran, como antes de la fusión: sin eso no se sabe cuáles volver a subir.
//
// VISTO EN ROJO (2026-12-14), con el aviso de la fusión a secas (`avisoDeFusion`):
// «expect(received).toEqual(expected)» sin `description`.
test('el aviso de la fusión dice qué fotos esperan', () => {
  const t = useT('es');
  expect(avisoDeEspera(['b.jpg', 'c.jpg'], 'es', t)).toEqual({
    tone: 'info',
    title: FUSION,
    description: 'No se pudo subir: b.jpg, c.jpg',
  });
  expect(avisoDeEspera([], 'es', t)).toEqual({ tone: 'info', title: FUSION });
});
