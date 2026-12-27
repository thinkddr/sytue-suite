/* SPDX-License-Identifier: Apache-2.0 */
/**
 * Las rutas BFF de la bóveda de Drive en el portal son estrictamente de SOLO LECTURA:
 * reutilizan las puertas compartidas de `@sytue/auth/server` con `product: 'drive'`,
 * desactivan prerender y exponen únicamente `GET` (ningún verbo de escritura ni `borrar`).
 */
import { expect, test } from 'bun:test';
import { readFileSync } from 'node:fs';
import { join } from 'node:path';

const RUTAS = [
  {
    archivo: 'drive-cifrado/api/pq-vault/[...ruta].ts',
    helper: 'rutaBovedaPq',
  },
  {
    archivo: 'drive-cifrado/api/matrix/storage/blobs/[...ruta].ts',
    helper: 'rutaBlobsMatrixPrivados',
  },
  {
    archivo: 'drive-cifrado/api/matrix/storage/migration/[...ruta].ts',
    helper: 'rutaMigracionMatrixPrivada',
  },
] as const;

test('las rutas de /api/drive-cifrado del portal reutilizan @sytue/auth/server y solo exponen GET', () => {
  for (const { archivo, helper } of RUTAS) {
    const src = readFileSync(join(import.meta.dir, archivo), 'utf8');
    expect(src, `${archivo}: importa ${helper} de @sytue/auth/server`).toMatch(
      new RegExp(`import\\s*\\{[^}]*\\b${helper}\\b[^}]*\\}\\s*from\\s*'@sytue/auth/server'`),
    );
    expect(src, `${archivo}: prerender = false`).toMatch(/export\s+const\s+prerender\s*=\s*false/);
    expect(src, `${archivo}: exporta GET atado a product: 'drive'`).toMatch(
      new RegExp(`export\\s+const\\s+GET\\s*=\\s*${helper}\\(\\{[^}]*product:\\s*'drive'`),
    );
    expect(src, `${archivo}: no activa borrar`).not.toMatch(/\bborrar\s*:\s*true\b/);
    for (const verbo of ['POST', 'PUT', 'PATCH', 'DELETE', 'ALL']) {
      expect(src, `${archivo}: no debe exponer ${verbo}`).not.toMatch(
        new RegExp(`export\\s+(?:const|let|var|function|async\\s+function)\\s+${verbo}\\b`),
      );
    }
  }
});
