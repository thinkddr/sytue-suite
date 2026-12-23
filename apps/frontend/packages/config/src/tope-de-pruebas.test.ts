/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * LA PASADA COMPLETA DE PRUEBAS DA MARGEN A LAS QUE RECORREN EL ÁRBOL.
 *
 * Medio centenar de guardianes leen todos los fuentes de `apps/` y `packages/` para
 * comprobar que algo NO está escrito en ningún sitio (un `/auth/login` sin prefijo, un
 * `?meet=`, un buscador que no pliega…). Lo que tardan no depende de lo que comprueban
 * sino del disco: en frío y con treinta paquetes probándose a la vez, cuatro de ellos
 * pasaron de los 5 s que Bun da por defecto —5,0; 5,2; 7,4 y 7,9 s— y la pasada entera
 * salió en rojo sin que ninguna comprobación fallase. En el CI de una release, que lanza
 * cinco flujos a la vez sobre el mismo anfitrión, es justo el caso: `quality` de la
 * v4.0.14 cayó así (2026-11-30) y la puerta de las imágenes se quedó esperándolo.
 *
 * Un rojo que no dice nada del código enseña a relanzar sin mirar. Así que la pasada
 * completa (`bun run test` en apps/frontend, la del CI) pasa `--timeout` a cada paquete.
 * No se toca cada prueba —son demasiadas, y la siguiente que se escriba volvería a
 * olvidarlo— ni el tope de quien prueba UN paquete a mano, que sigue en 5 s. Las pruebas
 * que ya fijan el suyo (las de cifrado, las de cálculo largo) lo conservan.
 */
import { expect, test } from 'bun:test';
import { readdirSync, readFileSync } from 'node:fs';
import { join } from 'node:path';

const FRONTEND = join(import.meta.dir, '../../..');

const guion = (dir: string): string | undefined => {
  const paquete = JSON.parse(readFileSync(join(dir, 'package.json'), 'utf8')) as {
    scripts?: Record<string, string>;
  };
  return paquete.scripts?.test;
};

test('la pasada completa da 30 s a cada prueba, no los 5 s por defecto', () => {
  const todas = guion(FRONTEND) ?? '';
  // Sigue siendo la pasada de TODOS los paquetes y apps…
  expect(todas).toContain('correr-workspaces.mjs test ');
  expect(readFileSync(join(FRONTEND, 'scripts/correr-workspaces.mjs'), 'utf8')).toContain(
    "[...conScript('packages'), ...conScript('apps')]",
  );
  // …y les pasa el tope. Menos de 30 s no cubre un disco en frío con el anfitrión cargado.
  const tope = /--timeout[= ](\d+)/.exec(todas);
  expect(tope).not.toBeNull();
  expect(Number(tope?.[1])).toBeGreaterThanOrEqual(30_000);
});

test('cada paquete se prueba con `bun test`, que es quien entiende ese tope', () => {
  // El argumento se añade al final del guion de cada paquete. Si alguno encadenase otra
  // orden (`bun test && otra-cosa`) o usase otro corredor, el tope iría a parar a quien
  // no lo entiende: mejor que lo diga esta prueba que un rojo raro en el CI.
  const raros: string[] = [];
  for (const grupo of ['packages', 'apps']) {
    for (const nombre of readdirSync(join(FRONTEND, grupo))) {
      let orden: string | undefined;
      try {
        orden = guion(join(FRONTEND, grupo, nombre));
      } catch {
        continue; // un directorio sin package.json no es un paquete
      }
      if (orden === undefined) continue;
      if (!/^bun test( [\w./=-]+)*$/.test(orden)) raros.push(`${grupo}/${nombre}: ${orden}`);
    }
  }
  expect(raros).toEqual([]);
});
