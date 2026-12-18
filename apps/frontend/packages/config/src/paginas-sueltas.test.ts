/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * LAS PÁGINAS SUELTAS LLEVAN LOS TOKENS DE HOY.
 *
 * La página sin conexión del portal y los dos cascarones de Capacitor no cargan ningún
 * bundle: llevan los tokens de color y de apariencia INCRUSTADOS, para pintarse sin red.
 * Quien los incrusta es `scripts/sync-ui-standalone.ts` (lo llama `sync-branding.sh`), a
 * partir de `branding/tokens/`.
 *
 * Quien toca un token y no ejecuta el guion deja esas tres páginas con la paleta de ayer.
 * Lo vigila `lint:marca`, pero ese gate necesita ImageMagick 7 y fuera del CI se salta
 * con un aviso: con el token `--sytue-skeleton` (2026-11-29) pasó todos los guardianes
 * locales y la v4.0.14 salió con `quality` en rojo, que es donde se vio. La parte de los
 * tokens no necesita ImageMagick, así que se comprueba aquí, donde corre siempre.
 *
 * Se mira que el texto de cada hoja esté ENTERO dentro de la página: es lo que el guion
 * escribe, y no obliga a repetir aquí su plantilla. Arreglo:
 * `bun scripts/sync-ui-standalone.ts` desde la raíz del repositorio.
 */
import { expect, test } from 'bun:test';
import { readFileSync } from 'node:fs';
import { join } from 'node:path';

const RAIZ = join(import.meta.dir, '../../../../..');
const leer = (ruta: string): string => readFileSync(join(RAIZ, ruta), 'utf8');

/** Las mismas tres que escribe `scripts/sync-ui-standalone.ts`. */
const PAGINAS = [
  'apps/frontend/apps/portal/public/offline.html',
  'apps/mobile/rooms/www/index.html',
  'apps/mobile/suite/www/index.html',
];
const HOJAS = ['branding/tokens/colors.css', 'branding/tokens/appearance.css'];

test('el guion sigue escribiendo estas páginas a partir de estas hojas', () => {
  // Si el guion cambia de destinos o de fuentes, esta prueba tiene que cambiar con él.
  const guion = leer('scripts/sync-ui-standalone.ts');
  for (const ruta of [...PAGINAS, ...HOJAS]) expect(guion).toContain(ruta);
});

for (const pagina of PAGINAS) {
  test(`${pagina} lleva incrustados los tokens de branding/ tal como están hoy`, () => {
    const html = leer(pagina);
    const atrasadas = HOJAS.filter((hoja) => !html.includes(leer(hoja)));
    // Regenerar: `bun scripts/sync-ui-standalone.ts` desde la raíz.
    expect(atrasadas).toEqual([]);
  });
}
