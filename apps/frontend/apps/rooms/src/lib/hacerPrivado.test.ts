// Checks de «Convertir en canal privado». Ejecutar: `bun test`.
import { expect, test } from 'bun:test';
import type { Channel } from './chat.js';
import { claveErrorPrivado, conCanalPrivado, ofreceHacerPrivado } from './hacerPrivado.js';

const canal = (id: string, extra: Partial<Channel> = {}): Channel => ({
  id,
  name: id,
  kind: 'public',
  ...extra,
});

// VISTO EN ROJO (2026-12-06): sin mirar `kind`, se ofrecía en el privado; sin mirar
// `archived`, en el archivado.
test('solo en un público vivo y a quien lo administra', () => {
  expect(ofreceHacerPrivado(canal('a'), true)).toBe(true);
  expect(ofreceHacerPrivado(canal('a'), false)).toBe(false);
  expect(ofreceHacerPrivado(canal('a', { kind: 'private' }), true)).toBe(false);
  expect(ofreceHacerPrivado(canal('a', { kind: 'direct' }), true)).toBe(false);
  expect(ofreceHacerPrivado(canal('a', { archived: true }), true)).toBe(false);
});

// VISTO EN ROJO (2026-12-06): sin la salida temprana, la segunda llegada (respuesta
// propia tras el aviso en vivo) devolvió una lista nueva igual a la anterior y falló
// el toBe.
test('pone el candado una vez y deja lo demás como estaba', () => {
  const barra = [canal('a'), canal('b', { unread: 3 })];
  const tras = conCanalPrivado(barra, 'b');
  expect(tras.map((c) => c.kind)).toEqual(['public', 'private']);
  expect(tras[0]).toBe(barra[0]);
  expect(tras[1]?.unread).toBe(3);
  expect(conCanalPrivado(tras, 'b')).toBe(tras);
  expect(conCanalPrivado(barra, 'no-esta')).toBe(barra);
});

// VISTO EN ROJO (2026-12-06): sin reconocer `default_channel`, el 409 de un canal por
// defecto devolvió la clave genérica («no se pudo»).
test('un canal por defecto tiene su explicación; lo demás, el genérico', () => {
  expect(claveErrorPrivado('default_channel')).toBe('channel.makePrivateDefault');
  expect(claveErrorPrivado('chat_error')).toBe('channel.makePrivateFailed');
  expect(claveErrorPrivado(undefined)).toBe('channel.makePrivateFailed');
});
