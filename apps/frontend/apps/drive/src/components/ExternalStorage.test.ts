/**
 * Por qué no se ha guardado una conexión de almacenamiento externo
 * (`falloAlGuardar`, `ExternalStorage.tsx`). Ejecutar: `bun test`.
 *
 * Sin sesión, la ruta contesta el 401 de toda la suite (`respuestaSinSesion`, D25), con
 * el código en el sobre y un `message` en inglés para los registros: la pantalla dice
 * que se vuelva a entrar, no ese `message` ni el código.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { expect, test } from 'bun:test';
import { respuestaSinSesion } from '@sytue/auth/server';

if (typeof document === 'undefined') GlobalRegistrator.register();

const { falloAlGuardar } = await import('./ExternalStorage');

// VISTO EN ROJO (2026-12-14): leyendo el motivo sin mirar antes la sesión, como hasta
// hoy, sale `{ motivo: 'Sign in again.' }`.
test('sin sesión, volver a entrar; no el mensaje del 401', async () => {
  const res = respuestaSinSesion();
  expect(falloAlGuardar(res.status, await res.json())).toEqual({ sesion: true });
});

// VISTO EN ROJO (2026-12-14): tomando por sesión caída cualquier fallo (`status >= 400`),
// un cubo que no existe mandaba a volver a entrar en vez de decir el motivo.
test('con otro fallo, el motivo del servicio, en las dos formas', () => {
  expect(falloAlGuardar(400, { error: 'bucket_not_found' })).toEqual({
    motivo: 'bucket_not_found',
  });
  expect(falloAlGuardar(502, { error: { message: 'timeout' } })).toEqual({ motivo: 'timeout' });
  expect(falloAlGuardar(500, {})).toEqual({ motivo: '' });
});
