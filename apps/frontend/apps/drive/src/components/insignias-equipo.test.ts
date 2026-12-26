// En el teléfono, las insignias de una unidad de equipo van bajo su meta. Ejecutar:
// `bun test`.
//
// A la derecha, con «Archivada», el rol y «Abrir», a 360 la columna del nombre se quedaba
// en nada: «Legal» no se leía y lo que se puede hacer partía en una columna de un par de
// letras. Por debajo de `sm` las insignias bajan a la columna del texto (`sm:hidden`) y
// las de la derecha se ocultan (`max-sm:hidden`); desde `sm`, como siempre. Drive no
// monta componentes en sus pruebas (ver nuevo-flotante.test.ts), así que se vigila el
// fuente. La pareja nativa es `TestEnElTelefonoLasInsigniasVanBajoLaMeta`.
import { expect, test } from 'bun:test';
import { readFileSync } from 'node:fs';

const fuente = readFileSync(new URL('./TeamDrives.tsx', import.meta.url), 'utf8');

test('las insignias de la fila de una unidad bajan bajo la meta en el teléfono', () => {
  const fila = fuente.match(/<li\s+key=\{d\.id\}[^]*?<\/li>/)?.[0] ?? '';
  expect(fila).not.toBe('');
  const columna =
    fila.match(
      /<span class="min-w-0 flex-1">([^]*?)<\/span>\s*<span class="[^"]*max-sm:hidden/,
    )?.[1] ?? '';
  // En la columna del texto, bajo la meta y solo en el teléfono.
  expect(columna).toMatch(/team\.meta|ROLE_CAN/);
  expect(columna).toMatch(/class="[^"]*\bsm:hidden\b[^"]*"[^]*<ArchivedBadge[^]*<RoleBadge/);
  // Y a la derecha, desde `sm`.
  expect(fila).toMatch(/class="[^"]*\bmax-sm:hidden\b[^"]*"[^]*<ArchivedBadge[^]*<RoleBadge/);
});
