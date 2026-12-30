/**
 * La copia del original de una foto la hace Drive, con la sesión de quien la pide. Se lee la
 * fuente, como en `original.test.ts`, porque importar la ruta arrastra Astro.
 */
import { expect, test } from 'bun:test';

const fuente = await Bun.file(new URL('./drive-copiar.ts', import.meta.url).pathname).text();

test('sin sesión no se pide nada a Drive, y sin fichero tampoco', () => {
  const pide = fuente.indexOf('await fetch(');
  for (const antes of [
    'if (!sesion) return respuestaSinSesion();',
    "if (!id) return json({ error: 'missing_file_id' }, 400);",
  ]) {
    expect(fuente.indexOf(antes)).toBeGreaterThan(-1);
    expect(fuente.indexOf(antes)).toBeLessThan(pide);
  }
});

test('la copia la hace Drive, y con el Drive en la bóveda se dice', () => {
  expect(fuente).toContain('/api/v1/files/${encodeURIComponent(id)}/copy');
  expect(fuente).toContain('authorization: `Bearer ${sesion.tokens.accessToken}`');
  expect(fuente).toContain('return json({ error: ERROR_DRIVE_CIFRADO }, 409);');
});
