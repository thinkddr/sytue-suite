/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * PEDIDO (2026-12-05, «Aplica 20 mejoras visuales y de funcionalidades en notepads,
 * calendar, drive y en mail»): «Marcar todo como leído» con el correo en la bóveda.
 * MailApp llamaba a `markMailboxRead` de `mailApi`, que pide al servicio
 * `readAllIn`: con el buzón en la bóveda esa orden sale en claro a un servicio que no
 * tiene esos mensajes, y el botón no hacía nada útil. Ahora va por
 * `usePrivateMailApi`, cuyo `markMailboxRead` recorre la carpeta en el núcleo página a
 * página y marca cada no leído por su lado, porque el núcleo rechaza los lotes.
 *
 * Vigila: que se marquen todos los no leídos (también los de páginas que la lista no
 * tiene cargadas), uno por llamada, sin tocar la red, y que MailApp no vuelva a
 * importarlo de `mailApi`. Ejecutar: `bun test`.
 */
import { readFileSync } from 'node:fs';
import { describe, expect, test } from 'bun:test';

process.env.BASE_URL ??= '/mail/';

let peticiones = 0;
globalThis.fetch = (async () => {
  peticiones++;
  return new Response('{}', { status: 200, headers: { 'content-type': 'application/json' } });
}) as unknown as typeof fetch;

const { createPrivateMailApi } = await import('../client/privateMailApi.js');
type Cliente = Parameters<typeof createPrivateMailApi>[0];

const sobre = (id: string, leido: boolean) => ({
  id,
  thread_id: `h-${id}`,
  mailbox_id: 'in',
  subject: id,
  from: `${id}@ejemplo.eu`,
  to: [],
  cc: [],
  preview: '',
  received_at: '2026-12-01T10:00:00Z',
  keywords: leido ? ['\\Seen'] : [],
});

/** El núcleo privado con Recibidos en dos páginas y su regla: un cambio, un id. */
function nucleo() {
  const paginas: Record<string, { messages: unknown[]; cursor: string }> = {
    '': { messages: [sobre('m1', false), sobre('m2', true)], cursor: 'c2' },
    c2: { messages: [sobre('m3', false), sobre('m4', false)], cursor: '' },
  };
  const marcados: string[] = [];
  let lotes = 0;
  const cliente = {
    call: (accion: string, params: Record<string, unknown>) => {
      if (accion === 'messages') return Promise.resolve(paginas[String(params.cursor)]);
      if (accion === 'messages.flag') {
        const ids = params.ids as string[];
        if (ids.length !== 1) {
          lotes++;
          return Promise.reject(new Error('private_mail_operation_unavailable'));
        }
        expect(params.flag).toBe('\\Seen');
        expect(params.add).toBe(true);
        marcados.push(ids[0]!);
        return Promise.resolve({});
      }
      return Promise.reject(new Error(`acción inesperada: ${accion}`));
    },
  } as unknown as Cliente;
  return { cliente, marcados, lotes: () => lotes };
}

describe('«Marcar todo como leído» con el correo en la bóveda', () => {
  test('marca cada no leído de la carpeta entera, de uno en uno y sin salir a la red', async () => {
    const n = nucleo();
    peticiones = 0;
    const { updated } = await createPrivateMailApi(n.cliente).markMailboxRead('in');
    expect(n.marcados).toEqual(['m1', 'm3', 'm4']);
    expect(updated).toBe(3);
    expect(n.lotes()).toBe(0);
    expect(peticiones).toBe(0);
  });

  test('MailApp lo pide a usePrivateMailApi y no lo importa de mailApi', () => {
    const fuente = readFileSync(new URL('./MailApp.tsx', import.meta.url), 'utf8');
    const deMailApi = /import \{([^}]*)\} from '\.\.\/client\/mailApi\.js'/.exec(fuente)?.[1] ?? '';
    expect(deMailApi).not.toMatch(/\bmarkMailboxRead\b/);
    const delHook = /\{([^}]*)\} = usePrivateMailApi\(\)/.exec(fuente)?.[1] ?? '';
    expect(delHook).toMatch(/\bmarkMailboxRead\b/);
  });
});
