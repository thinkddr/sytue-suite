/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * NADIE ESCRIBE A MANO LA URL DE VOLVER A ENTRAR.
 *
 * `reauth=1` es lo que hace que el BFF pida a Sytue ID `max_age=0`: identificarse
 * otra vez aunque la sesión SSO siga viva. Estaba escrita a mano en la consola, en
 * el aviso de «soltar la fuente» y en tres sitios de la puerta de la bóveda, cada
 * una con su forma de poner el prefijo —la de la consola, con el de su build, que
 * en la consola de plataforma era un 404— y cada una pegando `&reauth=1` al final
 * de lo que hubiera. Ahora la escribe solo `rutaDeLogin` (y `login`, que la usa), y
 * esto lo sostiene: la siguiente pantalla que necesite volver a entrar se escribirá
 * copiando la última.
 *
 * Solo se mira el CÓDIGO: los comentarios que explican qué hace `reauth=1` se
 * quitan antes, y las pruebas, que comprueban la URL resultante, no cuentan.
 * `@sytue/auth` es el dueño de la URL (y su BFF la lee), así que tampoco.
 *
 * La comparación es por IGUALDAD con la lista de excepciones, como en
 * `rutas-auth-reexportan.test.ts`: falla también si una excepción desaparece y
 * nadie borra su entrada.
 *
 * Lo que se busca son todas las grafías que se han visto o que saldrían de copiar
 * lo que hay (A_MANO_RE): `reauth=1` o `unlock=1` en una cadena, la clave con o sin
 * comillas y el valor `'1'` (`{ unlock: '1', returnTo }` era como la puerta de la
 * bóveda escribía `unlock`), `.set('reauth', …)`, y `max_age`, que solo pide el BFF
 * de este paquete. «Entrar para desbloquear» (`unlock=1`) es la misma URL con otra
 * opción, y también la escribe solo `rutaDeLogin`. En `.ts`, `.tsx`, `.astro` y
 * `.js`/`.jsx`/`.mjs`.
 *
 * VISTO EN ROJO (2026-12-13): con los tres sitios sin migrar, listaba
 * apps/console/src/lib/reautenticar.ts, packages/shell/src/matrix/PqVaultGate.tsx y
 * packages/shell/src/matrix/source-release.ts; con la expresión ampliada, listaba
 * además apps/photos/src/components/FotosCifradas.tsx (ya migrada) y
 * packages/offline/src/matrix/custody-browser.ts (en A_MANO, con su porqué).
 *
 * Ejecutar: `bun test`.
 */
import { expect, test } from 'bun:test';
import { readdirSync, readFileSync } from 'node:fs';
import { join, relative } from 'node:path';

const FRONTEND = join(import.meta.dir, '../../../..');
const DUENO = join(FRONTEND, 'packages/auth/src');

/**
 * Los sitios que aún escriben la URL a mano, cada uno con su porqué. Ninguno.
 *
 * El último fue `custody-browser.ts` (`signInURL`, «entrar para desbloquear» de la
 * custodia de Matrix de Rooms): @sytue/offline es una dependencia de @sytue/auth y no
 * podía importar `rutaDeLogin`, y añadía `legacy`, que `rutaDeLogin` no conocía. Ahora
 * la custodia solo dice su `base`, la URL la arma su puerta (MatrixDeviceGate, en
 * @sytue/shell) con `buildSignInUrl`, la misma de la bóveda, y `legacy` es la opción
 * `legado` de `rutaDeLogin`.
 *
 * VISTO EN ROJO (2026-12-14): vaciando la lista con la custodia aún sin migrar, la
 * guardia listaba packages/offline/src/matrix/custody-browser.ts.
 */
const A_MANO: string[] = [];

/** Ficheros de código de `apps/*\/src` y `packages/*\/src`, sin pruebas. */
function codigo(): string[] {
  const salida: string[] = [];
  const recorrer = (dir: string): void => {
    for (const e of readdirSync(dir, { withFileTypes: true })) {
      const ruta = join(dir, e.name);
      if (e.isDirectory()) {
        if (e.name === 'node_modules' || e.name === 'dist') continue;
        recorrer(ruta);
      } else if (/\.(ts|tsx|astro|js|jsx|mjs)$/.test(e.name) && !/\.test\.[jt]sx?$/.test(e.name)) {
        salida.push(ruta);
      }
    }
  };
  for (const raiz of ['apps', 'packages']) {
    for (const p of readdirSync(join(FRONTEND, raiz), { withFileTypes: true })) {
      if (!p.isDirectory()) continue;
      const src = join(FRONTEND, raiz, p.name, 'src');
      try {
        recorrer(src);
      } catch {
        // Sin `src` (un paquete de solo configuración): nada que mirar.
      }
    }
  }
  return salida;
}

/** El texto sin comentarios de bloque ni de línea (sin tocar `https://`). */
function sinComentarios(texto: string): string {
  return texto.replace(/\/\*[\s\S]*?\*\//g, '').replace(/(^|[^:'"`])\/\/.*$/gm, '$1');
}

/**
 * Las grafías de la URL de entrar escrita a mano, sobre el código sin comentarios:
 * `reauth=1`/`unlock=1` en una cadena; la clave `reauth`/`unlock` con comillas o sin
 * ellas y el valor `'1'` (un objeto o un par); `.set(`/`.append(` de esas claves con
 * cualquier valor; y `max_age`, que a Sytue ID solo lo pide el BFF de este paquete.
 * `login(ruta, { reauth: true })` no casa: es la forma buena.
 */
const A_MANO_RE =
  /\b(?:reauth|unlock)=1\b|\b(?:reauth|unlock)['"`]?\s*[,:]\s*['"`]1['"`]|\.(?:set|append)\(\s*['"`](?:reauth|unlock)['"`]|\bmax_age\b/;

// La guardia solo sirve si ve las copias que se escribirían de verdad. La revisión
// encontró que la expresión de antes no veía `{ reauth: '1', returnTo }` (la clave
// sin comillas, que es como la puerta de la bóveda escribía `unlock`), ni
// `max_age`, ni ficheros `.js`.
//
// VISTO EN ROJO (2026-12-13): con la expresión de antes
// (/reauth=1|['"]reauth['"]\s*[,:]\s*['"]1['"]/), no veía cuatro de las siete:
// `new URLSearchParams({ reauth: '1', returnTo })`, la de `unlock`, el `append` y el
// `max_age=0`.
test('la guardia ve cada grafía de la URL escrita a mano', () => {
  const copias = [
    '`/auth/login?reauth=1&returnTo=${encodeURIComponent(r)}`',
    "new URLSearchParams({ reauth: '1', returnTo })",
    "new URLSearchParams({ unlock: '1', returnTo })",
    "params.set('reauth', '1')",
    'params.append("unlock", String(1))',
    'const q = { \'reauth\': "1" }',
    "'/oauth2/authorize?max_age=0&prompt=login'",
  ];
  expect(copias.filter((c) => !A_MANO_RE.test(c))).toEqual([]);
  const buenas = [
    'login(window.location.pathname, { reauth: true })',
    'rutaDeLogin(returnTo, { desbloquear: true, clavePuente, reauth })',
    "'crypto.unlock': 'Desbloquear cuaderno'",
    '<Glyph name="unlock" size={13} />',
    "if (r.code === 'app_password_reauth') setReauth(true)",
  ];
  expect(buenas.filter((c) => A_MANO_RE.test(c))).toEqual([]);
});

test('solo @sytue/auth escribe la URL de volver a entrar', () => {
  const ficheros = codigo();
  // Si la búsqueda se rompe, el test pasaría en vacío: exigir que encuentre código.
  expect(ficheros.length).toBeGreaterThan(500);

  const copias = ficheros
    .filter((f) => !f.startsWith(DUENO))
    .filter((f) => A_MANO_RE.test(sinComentarios(readFileSync(f, 'utf8'))))
    .map((f) => relative(FRONTEND, f));

  expect(copias.sort()).toEqual([...A_MANO].sort());
});
