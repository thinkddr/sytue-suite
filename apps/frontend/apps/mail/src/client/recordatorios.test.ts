/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo fijado y los avisos de respuesta, leídos del buzón. Ejecutar: `bun test`.
 */
import { expect, test } from 'bun:test';
import type { EmailChange } from './mailApi.js';
import { fijadasQueFaltan, sinRespuesta } from './recordatorios.js';

const mensaje = (hilo: string, de: string, fecha: string, mailboxId = 'in'): EmailChange =>
  ({
    id: `${hilo}-${fecha}`,
    threadId: hilo,
    mailboxId,
    subject: `Asunto ${hilo}`,
    from: [{ email: de }],
    receivedAt: fecha,
  }) as unknown as EmailChange;

const buzon: Record<string, EmailChange[]> = {
  vieja: [mensaje('vieja', 'ana@x.eu', '2026-01-01T10:00:00Z')],
  archivada: [mensaje('archivada', 'ana@x.eu', '2026-01-01T10:00:00Z', 'ar')],
  callada: [mensaje('callada', 'yo@acme.eu', '2026-12-01T10:00:00Z', 'se')],
  contestada: [
    mensaje('contestada', 'ana@x.eu', '2026-12-02T10:00:00Z'),
    mensaje('contestada', 'yo@acme.eu', '2026-12-01T10:00:00Z', 'se'),
  ],
  borrada: [],
};
const leer = async (hilo: string): Promise<{ emails: EmailChange[] }> => {
  if (hilo === 'falla') throw new Error('sin conexión');
  return { emails: buzon[hilo] ?? [] };
};

test('lee las fijadas que no venían en la lista y suelta las que salieron de Recibidos', async () => {
  const lista = [mensaje('presente', 'ana@x.eu', '2026-12-20T10:00:00Z')];
  const r = await fijadasQueFaltan(['presente', 'vieja', 'archivada', 'falla'], lista, 'in', leer);
  expect(r.mensajes.map((m) => m.threadId)).toEqual(['vieja']);
  // La que no se pudo leer NO se suelta: sin conexión se perderían todas.
  expect(r.sobran).toEqual(['archivada']);
});

test('avisa de lo que nadie contestó y olvida lo contestado y lo borrado', async () => {
  const desde = '2026-12-01T10:00:00Z';
  const siguiendo = ['callada', 'contestada', 'borrada', 'falla'].map((hilo) => ({
    hilo,
    desde,
    dias: 3,
  }));
  const r = await sinRespuesta(siguiendo, ['yo@acme.eu'], Date.parse('2026-12-10T10:00:00Z'), leer);
  expect(r.avisos.map((a) => a.asunto)).toEqual(['Asunto callada']);
  expect(r.sobran).toEqual(['contestada', 'borrada']);
  // Antes del plazo no se lee nada.
  const pronto = await sinRespuesta(siguiendo, [], Date.parse('2026-12-03T10:00:00Z'), () =>
    Promise.reject(new Error('no tocaba')),
  );
  expect(pronto).toEqual({ avisos: [], sobran: [] });
});
