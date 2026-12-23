/**
 * El código con que falla la API de salas llega a `MeetError` en todas sus formas.
 *
 * `meetClient` tenía su propia copia de la lectura y no miraba el `code` de la raíz:
 * con `{ error: 'Forbidden', code: 'room_locked' }` las rutas de llamada y
 * reunión, que reenvían `err.code` tal cual, contestaban `Forbidden` y la pantalla no
 * sabía qué pasaba. Ahora lee con `codigoDeError`, la pieza de toda la web (D25,
 * ADR 0084). Ejecutar: `bun test`.
 */
import { afterEach, expect, test } from 'bun:test';
import { MeetError, meetClient } from './meet.js';

const fetchOriginal = globalThis.fetch;
afterEach(() => {
  globalThis.fetch = fetchOriginal;
});

async function falloCon(status: number, cuerpo: string): Promise<MeetError> {
  globalThis.fetch = (async () =>
    new Response(cuerpo, {
      status,
      headers: { 'content-type': 'application/json' },
    })) as unknown as typeof fetch;
  try {
    await meetClient({ accessToken: 't' }).encryption('sala', 'disp', 'union');
  } catch (err) {
    if (err instanceof MeetError) return err;
    throw err;
  }
  throw new Error('la llamada no falló');
}

// VISTO EN ROJO (2026-12-14) con la copia anterior: «Expected: "room_locked"
// Received: "Forbidden"».
test('el sobre de httpx, el texto en la raíz y el code de la raíz dan su código', async () => {
  const casos: [string, string][] = [
    [
      '{"error":{"code":"storage_root_enrollment_required","message":"m"}}',
      'storage_root_enrollment_required',
    ],
    ['{"error":"forbidden"}', 'forbidden'],
    ['{"error":"Forbidden","code":"room_locked"}', 'room_locked'],
  ];
  for (const [cuerpo, codigo] of casos) {
    const err = await falloCon(403, cuerpo);
    expect(err.status).toBe(403);
    expect(err.code).toBe(codigo);
  }
});

// VISTO EN ROJO (2026-12-14), poniendo a mano el estado como código: con él de partida,
// «Expected: "" Received: "502"» con el cuerpo vacío; y solo como respaldo de
// `codigoDeError`, lo mismo con `{}`.
test('sin cuerpo legible el código queda vacío y manda el estado', async () => {
  for (const cuerpo of ['', 'no es json', '{}']) {
    const err = await falloCon(502, cuerpo);
    expect(err.status).toBe(502);
    expect(err.code).toBe('');
  }
});
