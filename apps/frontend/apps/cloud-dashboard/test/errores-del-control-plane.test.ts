/**
 * El código con que falla el control-plane, en todas las formas en que contesta.
 *
 * `cloud.ts` tenía dos copias de esta lectura (`httpErrorInfo` para el SDK y
 * `codeFromBody` para los streams de logs y la terminal) y ninguna miraba el `code`
 * de la raíz: un `{ error: 'Not Found', code: 'project_not_found' }` llegaba a la UI
 * como `Not Found`. Ahora las dos leen con `codigoDeError`, la pieza de toda la web
 * (D25, ADR 0084), y se quedan su respaldo propio. Ejecutar: `bun test`.
 */
import { expect, test } from 'bun:test';
import { HttpError } from '@sytue/api-clients';
import { codigoDelCuerpo, httpErrorInfo } from '../src/lib/errores-del-control-plane.js';

const fallo = (status: number, statusText: string, body?: string) =>
  new HttpError(status, statusText, 'https://cloud.sytue.test/api/v1/x', body);

// VISTO EN ROJO (2026-12-14) con la copia de `cloud.ts`: «Expected: "project_not_found"
// Received: "Not Found"».
test('el sobre de httpx, el texto en la raíz y el code de la raíz dan su código', () => {
  const casos: [string, string][] = [
    ['{"error":{"code":"quota_exceeded","message":"m"}}', 'quota_exceeded'],
    ['{"error":"conflict"}', 'conflict'],
    ['{"error":"Not Found","code":"project_not_found"}', 'project_not_found'],
  ];
  for (const [cuerpo, codigo] of casos) {
    expect(codigoDelCuerpo(cuerpo, 'respaldo')).toBe(codigo);
    expect(httpErrorInfo(fallo(409, 'Conflict', cuerpo))).toEqual({ status: 409, code: codigo });
  }
});

// VISTO EN ROJO (2026-12-14), invirtiendo a mano cada parte: con `?? fallback` en vez de
// `|| fallback`, «Expected: "Bad Gateway" Received: ""»; con `statusText ?? 'backend_error'`,
// el 500 sin texto salía con código vacío; y aceptando cualquier `Error`, el fallo de red
// dejaba de ser `null`.
test('sin código legible se queda el respaldo, y lo que no es HttpError no es error real', () => {
  for (const cuerpo of ['', 'no es json', '{"error":""}', '{"error":{"code":""}}', 'null']) {
    expect(codigoDelCuerpo(cuerpo, 'Bad Gateway')).toBe('Bad Gateway');
    expect(httpErrorInfo(fallo(502, 'Bad Gateway', cuerpo))).toEqual({
      status: 502,
      code: 'Bad Gateway',
    });
  }
  expect(httpErrorInfo(fallo(500, '', undefined))).toEqual({ status: 500, code: 'backend_error' });
  expect(httpErrorInfo(new Error('fetch failed'))).toBeNull();
});
