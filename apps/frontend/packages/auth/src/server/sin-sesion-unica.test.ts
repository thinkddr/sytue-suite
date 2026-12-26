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

/*
 * Y EL 401 VA CON SU CUERPO. Un `new Response(null, { status: 401 })` es la otra forma
 * de no decirlo: el navegador recibe el estado y nada que leer, así que `sesionCaida`
 * no lo reconoce y cada pantalla adivina. Quedaban cinco el 2026-12-14 —el proxy común
 * de los servicios y `/auth/avatar` en este paquete, el avatar de «Mi cuenta» y el flujo
 * de Bases— y pasaron a `respuestaSinSesion()`.
 *
 * Cuenta cualquier `new Response(…)` cuyo cuerpo sea `null`, `undefined` o una cadena
 * vacía y cuyas opciones lleven `status: 401`, en una línea o en varias.
 */
const VACIO = new Set(['null', 'undefined', "''", '""', '``']);

/** Las que se quedan en blanco a propósito, con el motivo. Ruta relativa a `apps/frontend/`. */
const EN_BLANCO_A_PROPOSITO: Record<string, string> = {
  'apps/notes/src/pages/api/doc-preview.ts':
    'lo pinta un `<iframe sandbox>` dentro de la nota, que no lee códigos: el sobre saldría como texto JSON en mitad de la tarjeta',
};

/** El código sin las líneas de comentario, con los saltos en su sitio. */
function sinComentarios(fuente: string): string {
  return fuente
    .split('\n')
    .map((linea) => {
      const t = linea.trimStart();
      return t.startsWith('*') || t.startsWith('//') || t.startsWith('/*') ? '' : linea;
    })
    .join('\n');
}

/** ¿Construye en algún sitio una `Response` sin cuerpo con estado 401? */
function hay401SinCuerpo(fuente: string): boolean {
  const codigo = sinComentarios(fuente);
  const inicio = /new\s+Response\s*\(/g;
  for (let m = inicio.exec(codigo); m; m = inicio.exec(codigo)) {
    // Los argumentos hasta el paréntesis que cierra, y el primero hasta la coma de su nivel.
    let nivel = 0;
    let coma = -1;
    let i = m.index + m[0].length;
    for (; i < codigo.length; i++) {
      const c = codigo[i]!;
      if ('([{'.includes(c)) nivel++;
      else if (')]}'.includes(c)) {
        if (nivel === 0) break;
        nivel--;
      } else if (c === ',' && nivel === 0 && coma < 0) coma = i;
    }
    if (coma < 0) continue;
    const cuerpo = codigo.slice(m.index + m[0].length, coma).trim();
    const opciones = codigo.slice(coma + 1, i);
    if (VACIO.has(cuerpo) && /\bstatus\s*:\s*401\b/.test(opciones)) return true;
  }
  return false;
}

// VISTO EN ROJO (2026-12-14): antes de arreglarlos salían `apps/account/src/pages/api/avatar.ts`
// y `apps/bases/src/pages/api/bases/[id]/events.ts`; devolviendo el proxy común a
// `new Response(null, { status: 401 })` en tres líneas, sale `packages/auth/src/server/proxy.ts`.
test('ningún 401 sale sin cuerpo, salvo los que se pintan en blanco a propósito', async () => {
  const fuentes = [
    ...(await leerFuentes({
      glob: 'packages/*/src/**/*',
      cwd: RAIZ,
      minimo: 500,
      filtro: seRevisa,
    })),
    ...(await leerFuentes({ glob: 'apps/*/src/**/*', cwd: RAIZ, minimo: 1500, filtro: seRevisa })),
  ];
  const sinCuerpo = fuentes.filter(([, texto]) => hay401SinCuerpo(texto)).map(([rel]) => rel);
  expect(sinCuerpo.sort()).toEqual(Object.keys(EN_BLANCO_A_PROPOSITO).sort());
});

// VISTO EN ROJO (2026-12-14): quitando `''` de los cuerpos vacíos, la forma con comillas
// simples sale «Expected: true Received: false» y la guarda deja de ver `doc-preview.ts`.
// VISTO EN ROJO (2026-12-14), los que no cuentan, invirtiendo a mano una parte cada vez
// («Expected: false Received: true»): aceptando cualquier estado sale el 204; sin el `\b`
// final, el 4010; sin mirar el cuerpo, el que lleva JSON; y sin quitar los comentarios, el
// comentado.
test('la guarda del 401 sin cuerpo ve las formas en que se escribe', () => {
  for (const escrito of [
    'return new Response(null, { status: 401 });',
    "return new Response('', { status: 401 });",
    'return new Response(undefined, { headers: { a: "b" }, status: 401 });',
    'return new Response(null, {\n  status: 401,\n  headers: { x: "y" },\n});',
  ])
    expect(hay401SinCuerpo(escrito)).toBe(true);
  for (const escrito of [
    'return respuestaSinSesion();',
    'return new Response(null, { status: 204 });',
    "return new Response(JSON.stringify({ error: 'unauthorized' }), { status: 401 });",
    '// return new Response(null, { status: 401 });',
    'return new Response(null, { status: 4010 });',
  ])
    expect(hay401SinCuerpo(escrito)).toBe(false);
});
