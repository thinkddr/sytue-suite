/**
 * El original de una foto pasa por el BFF con la sesión, por tramos y en streaming. Se lee
 * la fuente, como en `zip.test.ts`, porque importar la ruta arrastra Astro.
 */
import { expect, test } from 'bun:test';

const fuente = await Bun.file(new URL('./original.ts', import.meta.url).pathname).text();

test('sin sesión no se pide nada a Drive, y sin fichero tampoco', () => {
  const pide = fuente.indexOf('await fetch(');
  expect(fuente.indexOf('if (!sesion) return respuestaSinSesion();')).toBeLessThan(pide);
  expect(fuente.indexOf("if (!id) return json({ error: 'missing_file_id' }, 400);")).toBeLessThan(
    pide,
  );
  expect(fuente.indexOf('if (!sesion)')).toBeGreaterThan(-1);
  expect(fuente.indexOf('if (!id)')).toBeGreaterThan(-1);
});

test('pide el fichero con el token de la sesión, con su tramo, y reenvía sin leerlo', () => {
  expect(fuente).toContain('/api/v1/files/${encodeURIComponent(id)}/content');
  expect(fuente).toContain('authorization: `Bearer ${sesion.tokens.accessToken}`');
  expect(fuente).toContain("ctx.request.headers.get('range')");
  expect(fuente).toContain('new Response(res.body, { status: res.status, headers })');
  expect(fuente).not.toMatch(/res\.(arrayBuffer|blob|text)\(/);
});

test('la descarga es un adjunto que el navegador no puede reinterpretar', () => {
  expect(fuente).toContain("'x-content-type-options': 'nosniff'");
  expect(fuente).toContain('return `attachment${resto}`;');
});
