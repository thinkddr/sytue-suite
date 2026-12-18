/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * EL 401 SIN SESIÓN SE DICE DE UNA FORMA: `respuestaSinSesion()`.
 *
 * Hasta el 2026-12-14 los paquetes compartidos lo decían de cuatro: unas cuarenta rutas
 * de este paquete y de `@sytue/office` escribían `{ error: 'unauthenticated' }` a mano,
 * con el código como texto en la raíz; las de la bóveda, el sobre sin `message`; la de
 * firmas de CertiPDF, `{ code: 'unauthenticated' }`; y los proxys de Sytue ID, el sobre
 * de httpx. Quien leía el código en el navegador leía UNA forma: el asistente de la
 * ofimática solo el texto y CertiPDF tomaba el sobre entero por código, así que la misma
 * sesión caída salía unas veces como «vuelve a entrar» y otras como un fallo genérico.
 * «Mi cuenta» lo pagó primero: sin código, un 401 era «la contraseña no es correcta»
 * (D25, ADR 0084).
 *
 * Se mira el CÓDIGO FUENTE, como `plomeria-compartida.test.ts`: el literal se escribe al
 * copiar una ruta vieja, y la ruta copiada pasa sus propias pruebas. Cuenta cualquier
 * `'unauthenticated'` entre comillas fuera de un comentario, también al leerlo: para
 * leerlo están `SIN_SESION`, `esSesionCaida` y `sesionCaida` (de `@sytue/auth`).
 *
 * Las dos comparaciones son por IGUALDAD, no por «está en la lista»: también fallan
 * cuando una excepción se arregla y nadie la quita, o cuando una app baja su deuda y nadie
 * baja la cifra. Una lista que nadie poda deja de proteger nada.
 *
 * Ejecutar: `bun test`.
 */
import { expect, test } from 'bun:test';
import { leerFuentes } from '@sytue/config/guardianes';

const RAIZ = new URL('../../../../', import.meta.url);

/** El literal entre comillas simples o dobles (las invertidas son de los comentarios). */
const LITERAL = /['"]unauthenticated['"]/;

/**
 * Los paquetes que todavía lo escriben, con el motivo. Ruta relativa a `apps/frontend/`.
 */
const EXCEPCIONES: Record<string, string> = {
  'packages/auth/src/volver-a-entrar.ts': 'define `SIN_SESION`: es el único sitio que lo escribe',
  'packages/ai/src/astro.ts':
    '`@sytue/ai` no depende de `@sytue/auth`, y quien lee su error son el Mail, Notes, Calendar y Contactos de la web, fuera de esta línea del roadmap',
  'packages/api-clients/src/core/importData.ts':
    '`@sytue/auth` depende de `@sytue/api-clients` y no al revés; quien lee su error es «Trae tus datos» de cada app',
};

/**
 * Las apps que todavía lo escriben en sus propias rutas, y cuántas líneas. Se midió el
 * 2026-12-14 y ese mismo día quedó vacía: todas pasaron a `respuestaSinSesion`. Una ruta
 * nueva que lo escriba a mano aparece aquí y este test la para. Si alguna vez hay que
 * añadir una, mirar antes qué lee su cliente: muchos leían `error` como texto y tuvieron
 * que pasar a `codigoDeError` (`@sytue/api-clients`) en el mismo cambio.
 */
const DEUDA_DE_LAS_APPS: Record<string, number> = {};

function seRevisa(rel: string): boolean {
  return (
    /\.(ts|tsx|astro)$/.test(rel) && !rel.includes('.test.') && !rel.includes('/i18n/messages/')
  );
}

/** Cuántas líneas de código (no de comentario) llevan el literal. */
function lineasConElLiteral(fuente: string): number {
  let n = 0;
  for (const linea of fuente.split('\n')) {
    const t = linea.trimStart();
    if (t.startsWith('*') || t.startsWith('//') || t.startsWith('/*')) continue;
    if (LITERAL.test(linea)) n++;
  }
  return n;
}

// VISTO EN ROJO (2026-12-14): devolviendo `/api/collab` de la ofimática a
// `json({ error: 'unauthenticated' }, 401)`, sale `packages/office/src/pages/api/collab.ts`.
test('ningún paquete compartido escribe a mano el 401 sin sesión', async () => {
  // Lo mínimo que tiene que salir, muy por debajo de lo medido el 2026-12-14 (761 ficheros).
  const fuentes = await leerFuentes({
    glob: 'packages/*/src/**/*',
    cwd: RAIZ,
    minimo: 500,
    filtro: seRevisa,
  });
  const conElLiteral = fuentes
    .filter(([, texto]) => lineasConElLiteral(texto) > 0)
    .map(([rel]) => rel);
  expect(conElLiteral.sort()).toEqual(Object.keys(EXCEPCIONES).sort());
});

// VISTO EN ROJO (2026-12-14): con una línea más con el literal en Rooms, «rooms: 92».
// VISTO EN ROJO (2026-12-14): con Calendar ya en cero, devolviendo `/api/freebusy` a
// `json({ error: 'unauthenticated' }, 401)`, sale «calendar: 1».
test('las apps no escriben más 401 sin sesión a mano de los que ya había', async () => {
  // Lo mínimo que tiene que salir, muy por debajo de lo medido el 2026-12-14 (2014 ficheros).
  const fuentes = await leerFuentes({
    glob: 'apps/*/src/**/*',
    cwd: RAIZ,
    minimo: 1500,
    filtro: seRevisa,
  });
  const porApp: Record<string, number> = {};
  for (const [rel, texto] of fuentes) {
    const n = lineasConElLiteral(texto);
    if (n === 0) continue;
    const app = rel.split('/')[1]!;
    porApp[app] = (porApp[app] ?? 0) + n;
  }
  expect(porApp).toEqual(DEUDA_DE_LAS_APPS);
});
