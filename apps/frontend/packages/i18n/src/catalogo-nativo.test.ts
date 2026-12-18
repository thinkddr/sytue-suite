/**
 * LA COPIA NATIVA DEL CATÁLOGO COMÚN VA AL DÍA.
 *
 * Las apps nativas embeben una copia generada de estos catálogos
 * (`apps/nucleo/i18n/locales/<idioma>.json`, de `apps/nucleo/scripts/gen-i18n.ts`). Quien
 * añade o cambia un texto lo hace aquí, en la web, y pasa las pruebas de aquí: la copia
 * se quedaba atrás sin que nada de este lado lo dijera. Con `vault.working` (v4.0.12) lo
 * dijo solo la prueba de Go del núcleo, que corre en ci-desktop, y esa release la habría
 * dejado en rojo.
 *
 * Se compara el fichero entero, no solo las claves: la prueba de Go
 * (`TestLosCatalogosTienenLasClavesDeLaWeb`) mira las claves porque no puede leer los
 * textos de un `.ts`; aquí sí se pueden leer, y un texto corregido en la web que no llega
 * a las apps nativas es el mismo descuido.
 */
import { expect, test } from 'bun:test';
import { readFileSync } from 'node:fs';
import { LOCALES } from './locale.js';
import { catalogs } from './messages/index.js';

const copia = (locale: string): URL =>
  new URL(`../../../../nucleo/i18n/locales/${locale}.json`, import.meta.url);

/** Lo mismo que escribe `apps/nucleo/scripts/gen-i18n.ts` para un idioma. */
function generado(catalogo: Record<string, unknown>): string {
  const ordenado = Object.fromEntries(
    Object.keys(catalogo)
      .sort()
      .map((clave) => [clave, catalogo[clave]]),
  );
  return `${JSON.stringify(ordenado, null, 2)}\n`;
}

test('la copia nativa de cada idioma es la que saldría de regenerarla ahora', () => {
  const atrasados: string[] = [];
  for (const locale of LOCALES) {
    const esperado = generado(catalogs[locale] as unknown as Record<string, unknown>);
    if (readFileSync(copia(locale), 'utf8') === esperado) continue;
    const nativo = JSON.parse(readFileSync(copia(locale), 'utf8')) as Record<string, unknown>;
    const web = JSON.parse(esperado) as Record<string, unknown>;
    const distintas = [...new Set([...Object.keys(web), ...Object.keys(nativo)])]
      .filter((clave) => JSON.stringify(web[clave]) !== JSON.stringify(nativo[clave]))
      .sort();
    atrasados.push(`${locale}: ${distintas.slice(0, 5).join(', ') || 'solo el formato'}`);
  }
  // Regenerar: `go generate ./i18n` en apps/nucleo (en Linux).
  expect(atrasados).toEqual([]);
});
