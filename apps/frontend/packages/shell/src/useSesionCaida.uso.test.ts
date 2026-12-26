/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * QUIEN USA `useSesionCaida` MANDA CON ÉL Y PINTA SU AVISO.
 *
 * `mandar(...)` devuelve `null` con la sesión caída (o vuelta con otra cuenta) para que
 * la pantalla se salga sin decir «No se pudo…». Si la pantalla manda con él y se olvida
 * de poner `{sesion.aviso}` en el JSX, la respuesta se traga en silencio: el botón deja
 * de girar y no pasa nada, que es peor que el «No se pudo…» que se quería quitar. Y al
 * revés, un aviso sin `mandar` no sale nunca. Las dos cosas se escriben en sitios
 * distintos del componente, así que se mira el código fuente, como la plomería.
 *
 * Se lee con `leerFuentes`, que cae si el patrón no casa: un guardián que no lee
 * nada no puede salir en verde (CONVENTIONS §13.4).
 */
import { expect, test } from 'bun:test';
import { leerFuentes } from '@sytue/config/guardianes';

// 658 `.tsx` medidos el 2026-12-14 bajo `apps/*/src`; el mínimo va muy por debajo.
const RAIZ = new URL('../../../', import.meta.url);

// VISTO EN ROJO (2026-12-14): quitando `{sesion.aviso}` de RegisterOidcAppWizard.tsx,
// la guarda nombraba ese fichero. Con las expresiones de ahora, también: cambiando
// `sesion.mandar(` por `fetch(` en RoomsPanel.tsx, y quitando allí su línea del aviso.
test('cada pantalla que llama a useSesionCaida manda con él y pinta el aviso', async () => {
  const fuentes = await leerFuentes({ glob: 'apps/*/src/**/*.tsx', cwd: RAIZ, minimo: 300 });
  const mal: string[] = [];
  let usos = 0;
  for (const [rel, texto] of fuentes) {
    for (const m of texto.matchAll(/const\s+(\w+)\s*=\s*useSesionCaida\(/g)) {
      usos++;
      const nombre = m[1]!;
      // `mandar` llamado (`sesion.mandar(`, o partido por prettier en `sesion\n.mandar(`)
      // o pasado a la función que manda (`send(sesion.mandar, …)`).
      if (!new RegExp(`\\b${nombre}\\s*\\.mandar\\b`).test(texto))
        mal.push(`${rel}: falta ${nombre}.mandar(...)`);
      // En el JSX, solo (`{sesion.aviso}`) o envuelto (`{sesion.aviso ? <div>… : null}`).
      if (!new RegExp(`\\{\\s*${nombre}\\.aviso\\b`).test(texto))
        mal.push(`${rel}: falta {${nombre}.aviso} en el JSX`);
    }
  }
  // Que mire algo: el 2026-12-14 son cuarenta y tantos usos en la consola y en Rooms.
  expect(usos).toBeGreaterThanOrEqual(30);
  expect(mal).toEqual([]);
});
