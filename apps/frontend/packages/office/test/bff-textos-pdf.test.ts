/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * «Editar texto», «Editar objetos» y el multimedia por el BFF: qué operación y qué campos del
 * formulario le llegan al motor, que se guarda en el mismo documento, que la respuesta dice las
 * letras sustituidas y que un vídeo se sirve como una descarga.
 *
 * Ejecutar: cd apps/frontend/packages/office && bun test test/bff-textos-pdf.test.ts
 */
import { DriveClient, type DriveResource } from '@sytue/api-clients';
import { afterEach, beforeEach, expect, mock, spyOn, test } from 'bun:test';
import type { APIContext, APIRoute } from 'astro';

mock.module('../src/lib/auth', () => ({
  bff: { getSession: () => Promise.resolve({ tokens: { accessToken: 'tok' }, user: {} }) },
  toBffContext: (ctx: APIContext) => ({ request: ctx.request }),
  docsBaseUrl: () => 'http://docs.test',
  driveBaseUrl: () => 'http://drive.test',
}));

const leer = await import('../src/pages/api/pdf');
const aplicar = await import('../src/pages/api/pdf-aplicar');

let alMotor: { ruta: string; campos: Record<string, unknown> }[] = [];
let guardados: string[] = [];
let respuesta: () => Response;
const fetchReal = globalThis.fetch;

beforeEach(() => {
  [alMotor, guardados] = [[], []];
  spyOn(DriveClient.prototype, 'download').mockResolvedValue(new Blob(['%PDF-1.7']));
  spyOn(DriveClient.prototype, 'upload').mockImplementation((path) => {
    guardados.push(path);
    return Promise.resolve({} as DriveResource);
  });
  globalThis.fetch = (async (input: string | URL | Request, init?: RequestInit) => {
    const { file: _, ...campos } = Object.fromEntries(init!.body as FormData);
    alMotor.push({ ruta: new URL(String(input)).pathname, campos });
    return respuesta();
  }) as typeof fetch;
});
afterEach(() => {
  globalThis.fetch = fetchReal;
  mock.restore();
});

const pedir = async (ruta: { POST: APIRoute }, cuerpo: unknown): Promise<unknown> => {
  const request = new Request('https://docs.test/api', {
    method: 'POST',
    body: JSON.stringify(cuerpo),
  });
  const r = await ruta.POST({ request, url: new URL(request.url) } as unknown as APIContext);
  return (r as Response).json();
};

test('leer los textos de unas páginas', async () => {
  const textos = [{ id: '3', texto: 'Hola' }];
  respuesta = () => Response.json({ textos });
  expect(await pedir(leer, { path: '/a.pdf', op: 'textos', paginas: '1-3' })).toEqual({ textos });
  expect(alMotor).toEqual([{ ruta: '/api/v1/pdf/edit', campos: { op: 'textos', paginas: '1-3' } }]);
});

test('leer los objetos de unas páginas y cambiar varios de una', async () => {
  const objetos = [{ id: '3', tipo: 'forma', relleno: '#ff0000' }];
  respuesta = () => Response.json({ objetos });
  expect(await pedir(leer, { path: '/a.pdf', op: 'objetos', paginas: '1-3' })).toEqual({
    objetos,
  });
  respuesta = () => new Response('%PDF-1.7');
  const cambio = { pagina: 0, ids: ['3', '5'], relleno: 'no', trazo: '#0000ff', grosor: 2 };
  expect(
    await pedir(aplicar, { path: '/a.pdf', op: 'editar-imagen', datos: cambio }),
  ).toMatchObject({ path: '/a.pdf', copia: false });
  expect(alMotor).toEqual([
    { ruta: '/api/v1/pdf/edit', campos: { op: 'objetos', paginas: '1-3' } },
    { ruta: '/api/v1/pdf/edit', campos: { op: 'imagen', cambio: JSON.stringify(cambio) } },
  ]);
});

test('cambiar uno y poner otro: en el mismo documento, y diciendo las letras sustituidas', async () => {
  respuesta = () => new Response('%PDF-1.7', { headers: { 'x-sytue-letras-sustituidas': '2' } });
  const cambio = { pagina: 0, ids: ['3'], texto: 'Adiós' };
  expect(
    await pedir(aplicar, { path: '/a.pdf', op: 'editar-bloque', datos: cambio }),
  ).toMatchObject({ path: '/a.pdf', copia: false, letrasSustituidas: 2 });
  const nuevo = { pagina: 1, rect: [1, 2, 3, 4], texto: 'Otro' };
  await pedir(aplicar, {
    path: '/a.pdf',
    op: 'poner-texto',
    datos: nuevo,
    campos: { invalidar_firmas: '1' },
  });
  expect(alMotor).toEqual([
    { ruta: '/api/v1/pdf/edit', campos: { op: 'bloque', cambio: JSON.stringify(cambio) } },
    {
      ruta: '/api/v1/pdf/edit',
      campos: { op: 'poner-texto', cambio: JSON.stringify(nuevo), invalidar_firmas: '1' },
    },
  ]);
  expect(guardados).toEqual(['/a.pdf', '/a.pdf']);
});

test('las etiquetas de accesibilidad: leerlas, ponerlas y cambiarlas en el mismo documento', async () => {
  const informe = { etiquetado: false, elementos: [] };
  respuesta = () => Response.json(informe);
  expect(await pedir(leer, { path: '/a.pdf', op: 'accesibilidad' })).toEqual(informe);
  respuesta = () => new Response('%PDF-1.7');
  const queda = { path: '/a.pdf', copia: false };
  const campos = { idioma: 'es', rehacer: '1' };
  expect(await pedir(aplicar, { path: '/a.pdf', op: 'etiquetar', campos })).toMatchObject(queda);
  const datos = { titulo: 'Acta', elementos: [{ id: '0.1', alt: 'Un mapa' }] };
  expect(await pedir(aplicar, { path: '/a.pdf', op: 'etiquetas', datos })).toMatchObject(queda);
  expect(alMotor).toEqual([
    { ruta: '/api/v1/pdf/edit', campos: { op: 'accesibilidad' } },
    { ruta: '/api/v1/pdf/edit', campos: { op: 'etiquetar', ...campos } },
    { ruta: '/api/v1/pdf/edit', campos: { op: 'etiquetas', cambios: JSON.stringify(datos) } },
  ]);
});

test('sacar un vídeo de una página: por su id, y siempre como una descarga', async () => {
  respuesta = () =>
    new Response(new Uint8Array([0xff, 0, 0xfe]), {
      headers: {
        'content-type': 'text/html',
        'content-disposition': 'attachment; filename="demo.mp4"',
      },
    });
  const request = new Request('https://docs.test/api', {
    method: 'POST',
    body: JSON.stringify({ path: '/a.pdf', op: 'adjunto', multimedia: '0.3' }),
  });
  const r = (await leer.POST({
    request,
    url: new URL(request.url),
  } as unknown as APIContext)) as Response;
  expect(alMotor).toEqual([{ ruta: '/api/v1/pdf/attachment', campos: { multimedia: '0.3' } }]);
  expect([...new Uint8Array(await r.arrayBuffer())]).toEqual([0xff, 0, 0xfe]);
  expect(r.headers.get('content-type')).toBe('application/octet-stream');
  expect(r.headers.get('content-disposition')).toBe('attachment; filename="demo.mp4"');
  expect(r.headers.get('x-content-type-options')).toBe('nosniff');
  expect(await pedir(leer, { path: '/a.pdf', op: 'adjunto' })).toEqual({ error: 'missing_name' });
});

test('al convertir en trazados se dice cuántas letras siguen siendo texto', async () => {
  respuesta = () => new Response('%PDF-1.7', { headers: { 'x-sytue-letras-como-texto': '4' } });
  const datos = { pagina: 0, ids: ['3'], hacer: 'trazar' };
  expect(await pedir(aplicar, { path: '/a.pdf', op: 'editar-bloque', datos })).toMatchObject({
    letrasComoTexto: 4,
  });
});
