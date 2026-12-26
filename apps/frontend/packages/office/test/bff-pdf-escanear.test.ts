/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Un PDF de unas fotos o de un texto copiado: qué le llega al motor, dónde se guarda y qué se
 * dice cuando algo no se puede escribir.
 *
 * Ejecutar: cd apps/frontend/packages/office && bun test test/bff-pdf-escanear.test.ts
 */
import { DriveClient, type DriveResource } from '@sytue/api-clients';
import { afterEach, beforeEach, expect, mock, spyOn, test } from 'bun:test';
import type { APIContext } from 'astro';

mock.module('../src/lib/auth', () => ({
  bff: { getSession: () => Promise.resolve({ tokens: { accessToken: 'tok' }, user: {} }) },
  toBffContext: (ctx: APIContext) => ({ request: ctx.request }),
  docsBaseUrl: () => 'http://docs.test',
  driveBaseUrl: () => 'http://drive.test',
}));

const escanear = await import('../src/pages/api/pdf-escanear');

let alMotor: { op: unknown; ficheros: string[] }[] = [];
let respuesta: () => Response;
const fetchReal = globalThis.fetch;

beforeEach(() => {
  alMotor = [];
  spyOn(DriveClient.prototype, 'createFolder').mockResolvedValue({} as DriveResource);
  spyOn(DriveClient.prototype, 'stat').mockRejectedValue(new Error('404'));
  spyOn(DriveClient.prototype, 'upload').mockResolvedValue({} as DriveResource);
  globalThis.fetch = (async (_: string | URL | Request, init?: RequestInit) => {
    const form = init!.body as FormData;
    const ficheros = form.getAll('file').map((f) => (f as File).text());
    alMotor.push({ op: form.get('op'), ficheros: await Promise.all(ficheros) });
    return respuesta();
  }) as typeof fetch;
});
afterEach(() => {
  globalThis.fetch = fetchReal;
  mock.restore();
});

const pedir = async (cuerpo: unknown): Promise<[number, unknown]> => {
  const request = new Request('https://docs.test/api', {
    method: 'POST',
    body: JSON.stringify(cuerpo),
  });
  const r = (await escanear.POST({ request } as unknown as APIContext)) as Response;
  return [r.status, await r.json()];
};

test('un texto copiado, y si algún carácter no se ha podido escribir', async () => {
  respuesta = () => new Response('%PDF-1.7');
  const pedido = { texto: 'Una línea\ny otra', nombre: 'portapapeles' };
  const [estado, dicho] = await pedir(pedido);
  expect(estado).toBe(201);
  expect(dicho).toMatchObject({ path: '/PDF/portapapeles.pdf', incompleto: false });
  expect(alMotor).toEqual([{ op: 'texto-a-pdf', ficheros: ['Una línea\ny otra'] }]);
  respuesta = () => new Response('%PDF-1.7', { headers: { 'X-Sytue-Letras-Perdidas': 'true' } });
  expect((await pedir({ ...pedido, imagenes: ['no se mira'] }))[1]).toMatchObject({
    incompleto: true,
  });
});

test('para combinarlo con otro vuelve el PDF, y no se guarda en Drive', async () => {
  const subidos = spyOn(DriveClient.prototype, 'upload');
  subidos.mockClear();
  respuesta = () => new Response('%PDF-1.7', { headers: { 'X-Sytue-Letras-Perdidas': 'true' } });
  const request = new Request('https://docs.test/api', {
    method: 'POST',
    body: JSON.stringify({ texto: 'Hola', suelto: true }),
  });
  const r = (await escanear.POST({ request } as unknown as APIContext)) as Response;
  expect([r.status, await r.text()]).toEqual([200, '%PDF-1.7']);
  expect(r.headers.get('x-sytue-letras-perdidas')).toBe('true');
  expect(subidos).not.toHaveBeenCalled();
});

test('unas fotos siguen yendo como fotos', async () => {
  respuesta = () => new Response('%PDF-1.7');
  const [, dicho] = await pedir({ imagenes: [`data:image/png;base64,${btoa('foto')}`] });
  expect(dicho).toMatchObject({ paginas: 1, incompleto: false });
  expect(alMotor).toEqual([{ op: 'imagenes-a-pdf', ficheros: ['foto'] }]);
  expect(await pedir({ nombre: 'nada' })).toEqual([400, { error: 'sin_imagenes' }]);
});

test('lo que el motor rechaza de un texto se dice por su código', async () => {
  const falla = (status: number, code: string) => () =>
    Response.json({ error: { code, message: code } }, { status });
  respuesta = falla(400, 'pdf_letter_unavailable');
  expect(await pedir({ texto: 'مرحبا' })).toEqual([400, { error: 'pdf_letter_unavailable' }]);
  respuesta = falla(413, 'payload_too_large');
  expect(await pedir({ texto: 'mucho' })).toEqual([413, { error: 'payload_too_large' }]);
  const fotos = { imagenes: [`data:image/png;base64,${btoa('foto')}`] };
  expect(await pedir(fotos)).toEqual([413, { error: 'scan_failed' }]);
  respuesta = () => new Response('no', { status: 502 });
  expect(await pedir({ texto: 'algo' })).toEqual([400, { error: 'scan_failed' }]);
});
