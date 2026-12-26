/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El motivo de cada persona a la que no se aplicó un lote. Ejecutar: `bun test`.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { expect, test } from 'bun:test';

if (typeof document === 'undefined') GlobalRegistrator.register();

const { motivoDeLote } = await import('./HistorialLotes.js');
const { useTGestion } = await import('../i18n/gestion/index.js');

// Suspender en lote sigue esperando a Rooms (D1): a quien Rooms no confirmó no se
// le cambió nada y se puede repetir. Decir «error inesperado» mandaba a buscar una
// avería que no había.
//
// VISTO EN ROJO (2026-12-13): sin la entrada del código en MOTIVO, el motivo era
// «error inesperado; vuelve a intentarlo».
test('un lote que Rooms no confirmó dice por qué y no «error inesperado»', () => {
  const tg = useTGestion('es');
  const motivo = motivoDeLote('matrix_revocation_unconfirmed', tg);
  expect(motivo).not.toBe(tg('gestion.lote.codigo.error'));
  expect(motivo).toContain('Rooms');
});

// VISTO EN ROJO (2026-12-22): sin la entrada en MOTIVO, «error inesperado; vuelve a
// intentarlo», y esa cuenta solo la puede desbloquear la plataforma.
test('reactivar en lote a quien bloqueó la plataforma dice por qué no', () => {
  const tg = useTGestion('es');
  expect(motivoDeLote('platform_blocked', tg)).toBe(tg('gestion.lote.codigo.platform_blocked'));
});
