/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que `/api/pdf-aplicar` le manda al servicio cuando la operación lleva un fichero suelto:
 * el que se adjunta o el de una marca de agua, en su parte y contando para el tope.
 */
import { afterAll, afterEach, beforeEach, expect, spyOn, test } from 'bun:test';
import { DriveClient, HttpError } from '@sytue/api-clients';
import type { APIContext } from 'astro';

// El puente lee la configuración al cargarse; después no queda para las demás pruebas.
const config = {
  SYTUE_OIDC_ISSUER: 'https://id.sytue.test',
  SYTUE_OIDC_CLIENT_ID: 'prueba',
  SYTUE_OIDC_REDIRECT_URI: 'https://docs.sytue.test/auth/callback',
  SYTUE_OIDC_CLIENT_SECRET: 'prueba',
  SYTUE_SESSION_SECRET: 'k'.repeat(40),
};
const antes = Object.keys(config).map((k) => [k, process.env[k]] as const);
Object.assign(process.env, config);
const { bff } = await import('../lib/auth');
const { POST } = await import('../pages/api/pdf-aplicar');
const leer = (await import('../pages/api/pdf')).POST;
const datos = (await import('../pages/api/pdf-datos')).POST;
const { tipoDe } = await import('./listaDeAcciones');
for (const [k, v] of antes) {
  if (v === undefined) delete process.env[k];
  else process.env[k] = v;
}

const real = globalThis.fetch;
let mandado: FormData | undefined;
const espias = [
  spyOn(bff, 'getSession'),
  spyOn(DriveClient.prototype, 'download'),
  spyOn(DriveClient.prototype, 'stat'),
  spyOn(DriveClient.prototype, 'upload'),
  spyOn(DriveClient.prototype, 'listPage'),
] as const;

beforeEach(() => {
  mandado = undefined;
  espias[0].mockResolvedValue({ tokens: { accessToken: 'x' } } as never);
  espias[1].mockResolvedValue(new Blob(['%PDF-1.7']));
  espias[2].mockRejectedValue(new HttpError(404, 'Not Found', '/a.pdf')); // el nombre está libre
  espias[3].mockClear().mockResolvedValue({} as never);
  espias[4].mockResolvedValue({ items: [] });
  globalThis.fetch = ((_: unknown, o?: RequestInit) => {
    mandado = o?.body as FormData;
    return Promise.resolve(new Response('%PDF-nuevo'));
  }) as typeof fetch;
});
afterEach(() => {
  globalThis.fetch = real;
});
afterAll(() => espias.forEach((e) => e.mockRestore()));

async function aplicar(cuerpo: Record<string, unknown>, ruta = POST): Promise<Response> {
  const request = new Request('https://docs.sytue.test/pdf/api/pdf-aplicar', {
    method: 'POST',
    body: JSON.stringify({ path: '/a.pdf', ...cuerpo }),
  });
  return (await ruta({ request, url: new URL(request.url) } as unknown as APIContext)) as Response;
}

test('la imagen de una marca de agua va en su parte, y sin ella no hay parte', async () => {
  const campos = { op: 'marca-agua', nombre: 'logo.png' };
  expect((await aplicar({ op: 'paginas', campos, fichero: btoa('PNG!') })).status).toBe(201);
  expect(await (mandado!.get('fichero') as File).text()).toBe('PNG!');
  expect(mandado!.get('nombre')).toBe('logo.png');
  expect(mandado!.has('adjunto')).toBe(false);

  expect((await aplicar({ op: 'paginas', campos })).status).toBe(201);
  expect(mandado!.has('fichero')).toBe(false);
  // Solo la llevan las páginas.
  await aplicar({ op: 'comprimir', fichero: btoa('PNG!'), datos: { quitar: ['capas'] } });
  expect(mandado!.has('fichero')).toBe(false);
  expect(mandado!.get('cambio')).toBe('{"quitar":["capas"]}');
});

test('ese fichero cuenta para el tope de 100 MB, y ahí no se llega al servicio', async () => {
  const grande = new Blob(['%PDF-1.7']);
  Object.defineProperty(grande, 'size', { value: 100 * 1024 * 1024 - 3 });
  espias[1].mockResolvedValue(grande);
  const res = await aplicar({ op: 'paginas', campos: { op: 'fondo' }, fichero: btoa('PNG!') });
  expect(res.status).toBe(413);
  expect(await res.json()).toEqual({ error: 'too_large' });
  // Y lo que se pega para combinarlo.
  const campos = { op: 'combinar' };
  const pegado = await aplicar({ op: 'paginas', campos, rutas: [{ pdf: btoa('%PDF') }] });
  expect(pegado.status).toBe(413);
  expect(mandado).toBeUndefined();
});

test('el que se adjunta sigue en la suya, y sin él no se llega al servicio', async () => {
  const campos = { nombre: 'notas.txt' };
  expect((await aplicar({ op: 'adjuntar', campos, adjunto: btoa('hola') })).status).toBe(200);
  expect(await (mandado!.get('adjunto') as File).text()).toBe('hola');
  mandado = undefined;
  for (const [mal, error] of [
    [{ op: 'adjuntar', campos }, 'missing_data'],
    [{ op: 'adjuntar', campos, adjunto: '%' }, 'bad_attachment'],
    [{ op: 'paginas', campos, fichero: '%' }, 'bad_attachment'],
  ] as const) {
    const res = await aplicar(mal);
    expect(res.status).toBe(400);
    expect(await res.json()).toEqual({ error });
  }
  expect(mandado).toBeUndefined();
});

test('un vídeo va en `adjunto` con su recuadro, su portada en `imagen`, y no hay copia', async () => {
  const datos = [10, 20, 110, 80];
  const campos = { pagina: 1, nombre: 'clase.mp4' };
  const puesto = await aplicar({
    op: 'poner-multimedia',
    campos,
    datos,
    adjunto: btoa('hola'),
  });
  expect(puesto.status).toBe(200);
  expect(await (mandado!.get('adjunto') as File).text()).toBe('hola');
  expect([mandado!.get('op'), mandado!.get('rect')]).toEqual([
    'poner-multimedia',
    '[10,20,110,80]',
  ]);
  expect((await aplicar({ op: 'poner-multimedia', campos, datos })).status).toBe(400);
  const cambio = { op: 'cambiar-multimedia', campos: { multimedia: '0.1' } };
  const imagen = `data:image/png;base64,${btoa('PNG!')}`;
  expect((await aplicar({ ...cambio, imagen })).status).toBe(200);
  expect(await (mandado!.get('imagen') as File).text()).toBe('PNG!');
  expect(mandado!.has('rect')).toBe(false);
  expect((await aplicar({ ...cambio, datos })).status).toBe(200);
  expect(mandado!.has('imagen')).toBe(false);
  expect((await aplicar({ ...cambio, op: 'quitar-multimedia' })).status).toBe(200);
  expect(mandado!.get('multimedia')).toBe('0.1');
});

test('pasar a grises es siempre una copia, y dice dónde queda color', async () => {
  globalThis.fetch = (() =>
    Promise.resolve(
      new Response('%PDF-nuevo', { headers: { 'X-Sytue-Con-Color': '1-2' } }),
    )) as unknown as typeof fetch;
  const res = await aplicar({ op: 'grises', destino: 'guardar' });
  expect(res.status).toBe(201);
  expect(await res.json()).toMatchObject({ copia: true, conColor: '1-2' });
});

test('mejorar escaneos es siempre una copia, y dice qué páginas ha cambiado', async () => {
  const con = (cabeceras: Record<string, string>) =>
    ((_: unknown, o?: RequestInit) => {
      mandado = o?.body as FormData;
      return Promise.resolve(new Response('%PDF-nuevo', { headers: cabeceras }));
    }) as typeof fetch;
  globalThis.fetch = con({ 'X-Sytue-Enderezadas': '1-3,7', 'X-Sytue-Limpias': '' });
  const cuerpo = { op: 'escaneos', destino: 'guardar', campos: { enderezar: '1', papel: '2' } };
  const res = await aplicar(cuerpo);
  expect(res.status).toBe(201);
  expect(await res.json()).toMatchObject({
    copia: true,
    escaneos: { enderezadas: '1-3,7', limpias: '' },
  });
  expect([mandado!.get('op'), mandado!.get('papel')]).toEqual(['escaneos', '2']);
  // Lo demás no trae nada de escaneos.
  globalThis.fetch = con({});
  expect(await (await aplicar({ op: 'comprimir' })).json()).not.toHaveProperty('escaneos');
});

test('comprobar para imprenta manda lo que se pide y nada más, y la copia es siempre copia', async () => {
  globalThis.fetch = ((_: unknown, o?: RequestInit) => {
    mandado = o?.body as FormData;
    return Promise.resolve(new Response('{}'));
  }) as typeof fetch;
  const campos = { condicion: 'ifra26', ppp: 150, paginas: '1', tinta: null };
  expect((await aplicar({ op: 'comprobar-imprenta', campos }, leer)).status).toBe(200);
  const leido = Object.fromEntries([...mandado!].filter(([k]) => k !== 'file'));
  expect(leido).toEqual({ op: 'comprobar-imprenta', condicion: 'ifra26', ppp: '150' });
  expect((await aplicar({ op: 'comprobar-imprenta' }, leer)).status).toBe(200);
  const tintas = { pagina: 2, escala: 1.5, sobreimpresion: '0', ppp: 150 };
  expect((await aplicar({ op: 'tintas', campos: tintas }, leer)).status).toBe(200);
  expect(Object.fromEntries([...mandado!].filter(([k]) => k !== 'file'))).toEqual({
    op: 'tintas',
    pagina: '2',
    escala: '1.5',
    sobreimpresion: '0',
  });
  const copia = await aplicar({ op: 'imprenta', destino: 'guardar', campos: { marcas: '1' } });
  expect(await copia.json()).toMatchObject({ copia: true });
  expect([mandado!.get('op'), mandado!.get('marcas')]).toEqual(['imprenta', '1']);
});

test('repasar el texto reconocido se lee del OCR, y corregirlo se guarda encima', async () => {
  let ruta = '';
  globalThis.fetch = ((u: unknown, o?: RequestInit) => {
    ruta = String(u);
    mandado = o?.body as FormData;
    return Promise.resolve(Response.json({ paginas: [], siguiente: -1 }));
  }) as typeof fetch;
  await aplicar({ op: 'repasar', paginas: '4-9' }, leer);
  expect(ruta).toEndWith('/pdf/ocr');
  expect([mandado!.get('op'), mandado!.get('paginas')]).toEqual(['repasar', '4-9']);
  await aplicar({ op: 'repasar', paginas: '' }, leer);
  expect(mandado!.has('paginas')).toBe(false);

  const datos = [{ pagina: 0, n: 3, era: 'Zaragqza', texto: 'Zaragoza' }];
  const res = await aplicar({ op: 'corregir-texto', datos });
  expect(res.status).toBe(200);
  expect(await res.json()).toMatchObject({ copia: false });
  expect(ruta).toEndWith('/pdf/ocr');
  expect(mandado!.get('op')).toBe('corregir');
  expect(JSON.parse(mandado!.get('cambios') as string)).toEqual(datos);
});

test('dibujar dice qué comentarios salen y si los trazos van finos', async () => {
  const como = () => [mandado!.get('anotaciones'), mandado!.get('lineas')];
  await aplicar({ op: 'render', paginas: '1-4', anotaciones: 'sin-comentarios' }, leer);
  expect(como()).toEqual(['sin-comentarios', null]);
  await aplicar({ op: 'render', paginas: '1-4', lineas: 'finas' }, leer);
  expect(como()).toEqual([null, 'finas']);
  expect(mandado!.has('pintada')).toBe(false);
  await aplicar({ op: 'render', paginas: '1-4', pintada: '1' }, leer);
  expect(mandado!.get('pintada')).toBe('1');
});

/** Los ficheros que se mandaron al servicio: nombre=contenido. */
const mandados = async () =>
  Promise.all((mandado!.getAll('file') as File[]).map(async (f) => `${f.name}=${await f.text()}`));

test('reunir baja los PDF, los de una carpeta y los del equipo; el que falta se cuenta', async () => {
  espias[1].mockImplementation((p) =>
    p === '/b.pdf' ? Promise.reject(new HttpError(404, 'x', p)) : Promise.resolve(new Blob([p])),
  );
  const hoja = (name: string, isDirectory = false) => ({ name, path: `/F/${name}`, isDirectory });
  espias[4].mockImplementation((_, o) =>
    Promise.resolve(
      o?.cursor
        ? { items: [hoja('2.PDF'), hoja('notas.txt'), hoja('sub.pdf', true)] }
        : { items: [hoja('1.pdf')], nextCursor: 'x' },
    ),
  );
  globalThis.fetch = ((_: unknown, o?: RequestInit) => {
    mandado = o?.body as FormData;
    const informe = JSON.stringify({ documentos: 4, omitidos: [{ nombre: 'z', motivo: 'm' }] });
    return Promise.resolve(new Response('a;b', { headers: { 'x-sytue-informe': informe } }));
  }) as typeof fetch;
  const ficheros = [{ nombre: 'del equipo.pdf', datos: btoa('%PDF') }];
  const pedido = { op: 'reunir', formato: 'csv', clave: 'c', rutas: ['/a.pdf', '/b.pdf', '/F/'] };
  const res = await aplicar({ ...pedido, ficheros, otro: 'x' }, datos);
  expect(await mandados()).toEqual([
    'a.pdf=/a.pdf',
    '1.pdf=/F/1.pdf',
    '2.PDF=/F/2.PDF',
    'del equipo.pdf=%PDF',
  ]);
  const campos = ['op', 'formato', 'clave', 'otro', 'columna'].map((c) => mandado!.get(c));
  expect(campos).toEqual(['reunir', 'csv', 'c', null, null]);
  const llega = await res.formData();
  expect(await (llega.get('datos') as File).text()).toBe('a;b');
  expect(JSON.parse(llega.get('informe') as string)).toMatchObject({
    documentos: 4,
    omitidos: [
      { nombre: 'z', motivo: 'm' },
      { nombre: 'b.pdf', motivo: 'download_failed' },
    ],
  });
  expect(espias[3]).not.toHaveBeenCalled(); // no deja nada en Drive

  // Sin ninguno que leer, o con demasiados, no se llega al servicio.
  mandado = undefined;
  expect((await aplicar({ op: 'reunir', rutas: ['/b.pdf'] }, datos)).status).toBe(404);
  const rutas = Array.from({ length: 501 }, (_, i) => `/${i}.pdf`);
  const muchos = await aplicar({ op: 'reunir', rutas }, datos);
  expect(muchos.status).toBe(413);
  expect(await muchos.json()).toEqual({
    error: 'pdf_too_many_documents',
    details: { max: '500' },
  });
  expect(mandado).toBeUndefined();
});

test('repartir manda el formulario y la hoja, y el error del motor llega con sus datos', async () => {
  await aplicar({ op: 'repartir', hoja: btoa('a,b'), columna: 'a', unir: '1' }, datos);
  expect(await mandados()).toEqual(['a.pdf=%PDF-1.7']);
  expect(await (mandado!.get('datos') as File).text()).toBe('a,b');
  expect([mandado!.get('columna'), mandado!.get('unir')]).toEqual(['a', '1']);

  const error = { code: 'pdf_sheet_too_many_rows', message: 'x', params: { max: '500' } };
  globalThis.fetch = (() =>
    Promise.resolve(
      new Response(JSON.stringify({ error }), { status: 422 }),
    )) as unknown as typeof fetch;
  const res = await aplicar({ op: 'mirar-hoja', hoja: btoa('a') }, datos);
  expect(res.status).toBe(422);
  expect(await res.json()).toMatchObject({ code: error.code, details: error.params });

  expect((await aplicar({ op: 'repartir', hoja: '%' }, datos)).status).toBe(400);
  espias[1].mockRejectedValue(new HttpError(404, 'Not Found', '/a.pdf'));
  expect((await aplicar({ op: 'repartir', hoja: btoa('a') }, datos)).status).toBe(404);
});

test('cómo se abre va en el mismo fichero; el índice y su página, en una copia', async () => {
  const datos = { pagina: 2, zoom: 'ancho' };
  expect((await aplicar({ op: 'apertura', datos })).status).toBe(200);
  expect([mandado!.get('op'), mandado!.get('apertura')]).toEqual([
    'apertura',
    JSON.stringify(datos),
  ]);
  const transicion = { estilo: 'Wipe', segundos: 1 };
  const varias = { op: 'transiciones', campos: { paginas: '1-2' }, datos: transicion };
  expect((await aplicar(varias)).status).toBe(200);
  expect(['op', 'paginas', 'transicion'].map((k) => mandado!.get(k))).toEqual([
    'transiciones',
    '1-2',
    JSON.stringify(transicion),
  ]);
  const campos = { op: 'indice', tras: '0', titulo: 'Índice' };
  expect((await aplicar({ op: 'paginas', campos })).status).toBe(201);
  expect([mandado!.get('op'), mandado!.get('titulo')]).toEqual(['indice', 'Índice']);
});

test('contar las palabras lleva las páginas y lo seleccionado, si los hay', async () => {
  const mandados = async (cuerpo: Record<string, unknown>) => {
    expect((await aplicar({ op: 'contar', ...cuerpo }, leer)).status).toBe(200);
    return ['op', 'paginas', 'texto'].map((c) => mandado!.get(c));
  };
  expect(await mandados({ paginas: '2-3', texto: 'una pala-\nbra' })).toEqual([
    'contar',
    '2-3',
    'una pala-\nbra',
  ]);
  expect(await mandados({ paginas: '', texto: '' })).toEqual(['contar', null, null]);
});

test('el texto marcado lleva su formato, su idioma y sus palabras', async () => {
  const r = await aplicar(
    {
      op: 'texto-marcado',
      formato: 'csv',
      idioma: 'es',
      rotulos: '{}',
      lista: 'comentarios',
      paginas: '2-3:pares',
    },
    leer,
  );
  expect(r.status).toBe(200);
  const campos = ['op', 'formato', 'idioma', 'rotulos', 'lista', 'paginas'];
  expect(campos.map((c) => mandado!.get(c))).toEqual([
    'texto-marcado',
    'csv',
    'es',
    '{}',
    'comentarios',
    '2-3:pares',
  ]);
});

test('exportar lleva sus opciones y sus páginas, y el fichero vuelve sin tocar', async () => {
  // Un ZIP no es UTF-8: leído como texto, no volvería a abrirse.
  const zip = Uint8Array.from([0x50, 0x4b, 3, 4, 0xff, 0xfe]);
  const exportar = { formato: 'xlsx', hojas: 'una', solo_tablas: true };
  globalThis.fetch = ((_: unknown, o?: RequestInit) => {
    mandado = o?.body as FormData;
    return Promise.resolve(new Response(zip));
  }) as typeof fetch;
  const r = await aplicar({ op: 'exportar', paginas: '1-3', exportar }, leer);
  expect(new Uint8Array(await r.arrayBuffer())).toEqual(zip);
  expect(r.headers.get('content-type')).toBe('application/octet-stream');
  expect(['op', 'paginas', 'exportar'].map((c) => mandado!.get(c))).toEqual([
    'exportar',
    '1-3',
    JSON.stringify(exportar),
  ]);

  const error = { code: 'pdf_export_empty', message: 'x' };
  globalThis.fetch = (() =>
    Promise.resolve(Response.json({ error }, { status: 422 }))) as unknown as typeof fetch;
  const vacio = await aplicar({ op: 'exportar', exportar }, leer);
  expect([vacio.status, await vacio.json()]).toMatchObject([422, { code: error.code }]);
});

test('los títulos propuestos, lo que ocupa y las fuentes son lecturas', async () => {
  for (const op of [
    'proponer-indice',
    'acciones',
    'censura-pendiente',
    'articulos',
    'destinos',
    'espacio',
    'fuentes',
    'optimizable',
    'comprobar-archivo',
  ]) {
    mandado = undefined;
    expect((await aplicar({ op }, leer)).status).toBe(200);
    expect(mandado!.get('op')).toBe(op);
  }
});

test('en qué ficheros quedaría se pregunta con sus opciones', async () => {
  mandado = undefined;
  const division = { por: 'tamano', maximo: 1_048_576 };
  expect((await aplicar({ op: 'proponer-division', division }, leer)).status).toBe(200);
  expect(['op', 'division'].map((c) => mandado!.get(c))).toEqual([
    'proponer-division',
    JSON.stringify(division),
  ]);
});

/** El servicio, contestando a cada operación. */
function servicio(contesta: (form: FormData, vez: number) => Response): FormData[] {
  const pedidos: FormData[] = [];
  globalThis.fetch = ((_: unknown, o?: RequestInit) => {
    pedidos.push(o?.body as FormData);
    return Promise.resolve(contesta(o?.body as FormData, pedidos.length));
  }) as typeof fetch;
  return pedidos;
}

test('varios pasos bajan el fichero una vez y dejan una copia', async () => {
  espias[1].mockClear();
  const pedidos = servicio(
    (_, vez) =>
      new Response(`%PDF-${vez}`, { headers: vez === 2 ? { 'X-Sytue-Siguiente': '13' } : {} }),
  );
  const res = await aplicar({
    path: '/Casos/a.pdf',
    pasos: [
      { op: 'comprimir', campos: { nivel: 'fuerte' } },
      { op: 'paginas', campos: { op: 'bates', texto: 'EXP' } },
    ],
    numeros: { 1: '11' },
    sufijo: 'Expediente',
  });
  expect(res.status).toBe(201);
  expect(await res.json()).toEqual({
    path: '/Casos/a (Expediente).pdf',
    copia: true,
    numeros: { 1: '13' },
  });
  expect(espias[1]).toHaveBeenCalledTimes(1);
  expect(espias[3]).toHaveBeenCalledTimes(1);
  expect(await (espias[3].mock.calls[0]![1] as Blob).text()).toBe('%PDF-2');
  expect(pedidos.map((f) => [f.get('op'), f.get('nivel'), f.get('desde')])).toEqual([
    ['comprimir', 'fuerte', null],
    ['bates', null, '11'],
  ]);
  expect(await (pedidos[1]!.get('file') as File).text()).toBe('%PDF-1');
  await aplicar({ pasos: [{ op: 'sanear' }], firmados: true });
  expect(pedidos.map((f) => f.get('invalidar_firmas'))).toEqual([null, null, '1']);
});

test('reconocer texto pregunta antes qué páginas no tienen', async () => {
  const pedidos = servicio((form) =>
    form.get('op') === 'estado'
      ? new Response(JSON.stringify({ paginas_sin_texto: [0, 2] }))
      : new Response('%PDF-1'),
  );
  await aplicar({ pasos: [{ op: 'reconocer-texto', campos: { idiomas: 'spa' } }] });
  expect(pedidos.map((f) => [f.get('op'), f.get('paginas'), f.get('idiomas')])).toEqual([
    ['estado', null, null],
    ['reconocer', '1,3', 'spa'],
  ]);
});

test('quitar el JavaScript de muchos lleva en cada uno qué se quita', async () => {
  const pedidos = servicio(() => new Response('%PDF-1'));
  await aplicar({ pasos: [tipoDe({ op: 'quitar-acciones' })!.paso] });
  expect(pedidos.map((f) => [f.get('op'), f.get('cambio')])).toEqual([
    ['quitar-acciones', '{"tipos":["JavaScript"]}'],
  ]);
});

test('exportar deja una copia con la extensión y el tipo de su formato, suelto o en unos pasos', async () => {
  const pedidos = servicio(
    (form) =>
      new Response('PK', {
        headers: { 'content-type': form.get('op') === 'exportar' ? 'ms/word' : 'application/pdf' },
      }),
  );
  const uno = { op: 'exportar', datos: { formato: 'docx' } };
  const copia = { path: '/Casos/Acta.pdf', sufijo: 'Expediente' };
  const res = await aplicar({ ...copia, pasos: [{ op: 'sanear' }, uno] });
  expect(await res.json()).toMatchObject({ path: '/Casos/Acta (Expediente).docx', copia: true });
  expect(await (await aplicar({ ...copia, ...uno })).json()).toMatchObject({
    path: '/Casos/Acta (Expediente).docx',
    copia: true,
  });
  expect(espias[3].mock.calls.map((c) => [c[0], c[2]])).toEqual([
    ['/Casos/Acta (Expediente).docx', 'ms/word'],
    ['/Casos/Acta (Expediente).docx', 'ms/word'],
  ]);
  expect(JSON.parse(pedidos[1]!.get('exportar') as string)).toEqual({
    formato: 'docx',
    nombres: { documento: 'Acta' },
  });
});

test('uno del equipo no se baja: su copia va a la carpeta que se diga', async () => {
  espias[1].mockClear();
  const pedidos = servicio(() => new Response('%PDF-nuevo'));
  const pasos = [{ op: 'sanear' }];
  const res = await aplicar({ path: '/Casos/mio.pdf', original: btoa('%PDF-mio'), pasos });
  expect(await res.json()).toMatchObject({ path: '/Casos/mio (copia).pdf' });
  expect(await (pedidos[0]!.get('file') as File).text()).toBe('%PDF-mio');
  expect(espias[1]).not.toHaveBeenCalled();
});

test('buscar en uno del equipo lleva sus bytes; en uno de Drive se baja', async () => {
  espias[1].mockClear();
  const busqueda = { textos: ['Ana'] };
  await aplicar({ op: 'buscar-zonas', path: 'mio.pdf', busqueda, original: btoa('%mio') }, leer);
  expect(await (mandado!.get('file') as File).text()).toBe('%mio');
  expect([mandado!.get('op'), mandado!.get('busqueda')]).toEqual([
    'buscar-zonas',
    JSON.stringify(busqueda),
  ]);
  expect(espias[1]).not.toHaveBeenCalled();
  await aplicar({ op: 'buscar-zonas', busqueda }, leer);
  expect(await (mandado!.get('file') as File).text()).toBe('%PDF-1.7');
});

test('un paso que falla se dice con su sitio, y no se guarda nada', async () => {
  servicio((_, vez) =>
    vez === 1
      ? new Response('%PDF-1')
      : new Response(
          JSON.stringify({ error: { code: 'pdf_page_missing', params: { total: '3' } } }),
          { status: 400 },
        ),
  );
  const res = await aplicar({ pasos: [{ op: 'sanear' }, { op: 'grises' }] });
  expect(res.status).toBe(400);
  expect(await res.json()).toMatchObject({
    error: 'pdf_failed',
    code: 'pdf_page_missing',
    details: { total: '3', paso: '1' },
  });
  expect(espias[3]).not.toHaveBeenCalled();
});

test('si ningún paso tenía nada que hacer no hay copia, y unos pasos sin sentido no empiezan', async () => {
  const pedidos = servicio(
    () => new Response(JSON.stringify({ error: { code: 'pdf_layers_none' } }), { status: 422 }),
  );
  const quitar = { op: 'paginas', campos: { op: 'quitar-capas', capas: 'todas' } };
  const res = await aplicar({ pasos: [quitar] });
  expect([res.status, await res.json()]).toEqual([
    200,
    { path: '/a.pdf', copia: false, numeros: {} },
  ]);
  expect(espias[3]).not.toHaveBeenCalled();
  for (const [pasos, error] of [
    [[], 'bad_op'],
    [[quitar, { op: 'nada' }], 'bad_op'],
    [Array.from({ length: 31 }, () => quitar), 'too_many_steps'],
  ] as const)
    expect(await (await aplicar({ pasos })).json()).toEqual({ error });
  expect(pedidos).toHaveLength(1);
});

test('una carpeta son sus PDF, en el orden en que se leen', async () => {
  const x = (name: string) => ({ name, path: `/C/${name}`, isDirectory: false }) as never;
  espias[4].mockResolvedValue({ items: [x('10.pdf'), x('2.PDF'), x('n.txt'), x('1.pdf')] });
  const res = await aplicar({ op: 'pdfs', rutas: ['/z.pdf', '/C/', '/C/2.PDF'] }, datos);
  expect(await res.json()).toEqual({
    rutas: ['/z.pdf', '/C/1.pdf', '/C/2.PDF', '/C/10.pdf'],
    omitidos: [],
  });
  espias[4].mockRejectedValue(new Error('no'));
  expect(await (await aplicar({ op: 'pdfs', rutas: ['/No/'] }, datos)).json()).toEqual({
    rutas: [],
    omitidos: [{ nombre: '/No/', motivo: 'download_failed' }],
  });
});

test('comparar lleva cómo, con los dos ficheros, y no acepta otra cosa', async () => {
  const pide = { op: 'comparar', path2: '/b.pdf', clave: 'abre' };
  expect((await aplicar({ ...pide, modo: 'lado' }, leer)).status).toBe(200);
  expect(mandado!.getAll('file')).toHaveLength(2);
  expect([mandado!.get('modo'), mandado!.get('clave')]).toEqual(['lado', 'abre']);
  await aplicar({ ...pide, modo: 'visual', parejas: '1-1 0-2', tolerancia: 48 }, leer);
  expect([mandado!.get('parejas'), mandado!.get('tolerancia')]).toEqual(['1-1 0-2', '48']);
  await aplicar({ ...pide, modo: 'lado', salida: 'comentarios', rotulos: '{"texto":"x"}' }, leer);
  expect([mandado!.get('salida'), mandado!.get('rotulos')]).toEqual([
    'comentarios',
    '{"texto":"x"}',
  ]);
  // La de cada uno, en el orden de los ficheros; con una, vale para los dos.
  const suyas = async (claves: object) => {
    await aplicar({ ...pide, modo: 'lado', ...claves }, leer);
    return mandado!.getAll('clave');
  };
  expect(await suyas({})).toEqual(['abre']);
  expect(await suyas({ clave2: 'otra' })).toEqual(['abre', 'otra']);
  expect(await suyas({ clave: '', clave2: 'otra' })).toEqual(['', 'otra']);
  expect(await suyas({ clave: '', clave2: '' })).toEqual([]);
  // Con lo que se firmó basta uno, que también se dibuja así.
  const firmado = { path: '/a.pdf', path2: '', firma: 2 };
  expect((await aplicar({ ...pide, ...firmado, modo: 'lado' }, leer)).status).toBe(200);
  expect([mandado!.getAll('file').length, mandado!.get('firma')]).toEqual([1, '2']);
  await aplicar({ op: 'render', paginas: '1', firma: 2 }, leer);
  expect(mandado!.get('firma')).toBe('2');
  mandado = undefined;
  expect((await aplicar({ ...pide, firma: 2, modo: 'lado' }, leer)).status).toBe(400);
  expect((await aplicar({ ...pide, path2: '', modo: 'lado' }, leer)).status).toBe(400);
  const mal = await aplicar({ ...pide, modo: 'de lado' }, leer);
  expect(mal.status).toBe(400);
  expect(await mal.json()).toEqual({ error: 'bad_mode' });
  expect(mandado).toBeUndefined();
});

test('se combina con lo pegado, y cada fichero llega con su marcador', async () => {
  const cuerpo = { op: 'paginas', campos: { op: 'combinar' } };
  const res = await aplicar({
    ...cuerpo,
    // El propio documento no se repite: su marcador se va con él.
    rutas: ['/a.pdf', { pdf: btoa('%PDF-pegado') }, ' ', '/b.pdf'],
    marcadores: ['Uno', 'Repetido', 'Pegado', 'Nada', ''],
  });
  expect(res.status).toBe(201);
  const ficheros = mandado!.getAll('file') as File[];
  expect(ficheros.map((f) => f.name)).toEqual(['a.pdf', 'portapapeles.pdf', 'b.pdf']);
  expect(await ficheros[1]!.text()).toBe('%PDF-pegado');
  expect(mandado!.get('marcadores')).toBe('["Uno","Pegado",""]');

  expect((await aplicar({ ...cuerpo, rutas: ['/b.pdf'] })).status).toBe(201);
  expect(mandado!.has('marcadores')).toBe(false);
  // Y en una cartera, con su carpeta.
  const carpetas = ['Repetida', 'Fotos', ''];
  await aplicar({ op: 'cartera', rutas: ['/a.pdf', '/b.png', '/c.pdf'], carpetas });
  expect(mandado!.get('carpetas')).toBe('["","Fotos",""]');
  const malo = await aplicar({ ...cuerpo, rutas: [{ pdf: '%%' }] });
  expect([malo.status, await malo.json()]).toEqual([400, { error: 'bad_attachment' }]);
});

test('escala-pagina reenvía el JSON `escala` y la página al motor de edición', async () => {
  let ruta = '';
  globalThis.fetch = ((u: unknown, o?: RequestInit) => {
    ruta = String(u);
    mandado = o?.body as FormData;
    return Promise.resolve(new Response('%PDF-nuevo'));
  }) as typeof fetch;

  const una = await aplicar({
    op: 'escala-pagina',
    datos: { escala: 100, unidad: 'm' },
    campos: { pagina: '2' },
  });
  expect(una.status).toBe(200);
  expect(ruta).toContain('/pdf/edit');
  expect(mandado!.get('op')).toBe('escala-pagina');
  expect(mandado!.get('escala')).toBe('{"escala":100,"unidad":"m"}');
  expect(mandado!.get('pagina')).toBe('2');

  const todas = await aplicar({
    op: 'escala-pagina',
    datos: { escala: 50 },
    campos: {},
  });
  expect(todas.status).toBe(200);
  expect(mandado!.get('escala')).toBe('{"escala":50}');
  expect(mandado!.has('pagina')).toBe(false);
});

test('imprimir con destino imprimir devuelve el PDF directo sin subir copia a Drive', async () => {
  let ruta = '';
  globalThis.fetch = ((u: unknown, o?: RequestInit) => {
    ruta = String(u);
    mandado = o?.body as FormData;
    return Promise.resolve(
      new Response('%PDF-impresion', { headers: { 'content-type': 'application/pdf' } }),
    );
  }) as typeof fetch;

  const res = await aplicar({
    op: 'paginas',
    destino: 'imprimir',
    campos: {
      op: 'imprimir',
      marcadores: '0,2',
      marcas: '1',
      sangrado: '3',
      sobreimpresion: '1',
    },
  });
  expect(res.status).toBe(200);
  expect(res.headers.get('content-type')).toBe('application/pdf');
  expect(await res.text()).toBe('%PDF-impresion');
  expect(ruta).toContain('/pdf/pages');
  expect(mandado!.get('op')).toBe('imprimir');
  expect(mandado!.get('marcadores')).toBe('0,2');
  expect(mandado!.get('marcas')).toBe('1');
  expect(mandado!.get('sangrado')).toBe('3');
  expect(mandado!.get('sobreimpresion')).toBe('1');
  expect(mandado!.has('paginas')).toBe(false);
  expect(espias[3]).not.toHaveBeenCalled();
});

test('exportar-formulario manda op=exportar-datos a /pdf/form y sube la copia con su extensión y MIME', async () => {
  let ruta = '';
  globalThis.fetch = ((u: unknown, o?: RequestInit) => {
    ruta = String(u);
    mandado = o?.body as FormData;
    return Promise.resolve(
      new Response('campo,valor\nNombre,Ana\n', {
        headers: { 'content-type': 'text/csv; charset=utf-8' },
      }),
    );
  }) as typeof fetch;

  const res = await aplicar({
    op: 'exportar-formulario',
    sufijo: 'datos',
    campos: { formato: 'csv', idioma: 'es' },
  });
  expect(res.status).toBe(201);
  expect(ruta).toContain('/pdf/form');
  expect(mandado!.get('op')).toBe('exportar-datos');
  expect(mandado!.get('formato')).toBe('csv');
  expect(mandado!.get('idioma')).toBe('es');
  const cuerpo = (await res.json()) as { path: string; copia: boolean };
  expect(cuerpo).toMatchObject({ path: '/a (datos).csv', copia: true });
  expect(espias[3]).toHaveBeenCalledWith(
    '/a (datos).csv',
    expect.any(Blob),
    'text/csv; charset=utf-8',
  );
});

test('proteger-certificado manda op=proteger-certificado a /pdf/protect y siempre guarda copia', async () => {
  let ruta = '';
  globalThis.fetch = ((u: unknown, o?: RequestInit) => {
    ruta = String(u);
    mandado = o?.body as FormData;
    return Promise.resolve(new Response('%PDF-cifrado'));
  }) as typeof fetch;

  const pem = '-----BEGIN CERTIFICATE-----\nAA==\n-----END CERTIFICATE-----';
  const res = await aplicar({
    op: 'proteger-certificado',
    destino: 'guardar',
    campos: { certificados: pem, permisos: 'imprimir,copiar' },
  });
  expect(res.status).toBe(201);
  expect(ruta).toContain('/pdf/protect');
  expect(mandado!.get('op')).toBe('proteger-certificado');
  expect(mandado!.get('certificados')).toBe(pem);
  expect(mandado!.get('permisos')).toBe('imprimir,copiar');
  expect((await res.json()) as { copia: boolean }).toMatchObject({ copia: true });
});

test('/api/pdf con op=texto-paginas reenvía al servicio /pdf/tools y devuelve las páginas', async () => {
  let ruta = '';
  globalThis.fetch = ((u: unknown, o?: RequestInit) => {
    ruta = String(u);
    mandado = o?.body as FormData;
    return Promise.resolve(Response.json({ paginas: ['Primera página', 'Segunda página'] }));
  }) as typeof fetch;

  const res = await aplicar({ op: 'texto-paginas', clave: 'sec' }, leer);
  expect(res.status).toBe(200);
  expect(ruta).toContain('/pdf/tools');
  expect(mandado!.get('op')).toBe('texto-paginas');
  expect(mandado!.get('clave')).toBe('sec');
  expect(await res.json()).toEqual({ paginas: ['Primera página', 'Segunda página'] });
});

test('/api/pdf-escanear con plantilla llama a /pdf/tools op=plantilla y sube o devuelve el PDF', async () => {
  const escanear = (await import('../pages/api/pdf-escanear')).POST;
  const llamadas: Array<{ ruta: string; body: FormData | undefined }> = [];
  globalThis.fetch = ((u: unknown, o?: RequestInit) => {
    const url = String(u);
    if (url.includes('/pdf/tools')) {
      llamadas.push({ ruta: url, body: o?.body as FormData | undefined });
      return Promise.resolve(
        new Response('%PDF-plantilla', { headers: { 'content-type': 'application/pdf' } }),
      );
    }
    return Promise.resolve(Response.json({ id: 'pdf-dir', name: 'PDF' }, { status: 201 }));
  }) as typeof fetch;

  const subido = await aplicar(
    {
      plantilla: 'factura',
      tamano: 'carta',
      horizontal: true,
      paginas: 2,
      titulo: 'Factura Abril',
      etiquetas: { titulo: 'INVOICE' },
      nombre: 'Factura Abril.pdf',
    },
    escanear,
  );
  expect(subido.status).toBe(201);
  expect(llamadas).toHaveLength(1);
  expect(llamadas[0]!.ruta).toContain('/pdf/tools');
  const form = llamadas[0]!.body!;
  expect(form.get('op')).toBe('plantilla');
  expect(form.get('plantilla')).toBe('factura');
  expect(form.get('tamano')).toBe('carta');
  expect(form.get('horizontal')).toBe('true');
  expect(form.get('paginas')).toBe('2');
  expect(form.get('titulo')).toBe('Factura Abril');
  expect(form.get('etiquetas')).toBe('{"titulo":"INVOICE"}');
  expect(await subido.json()).toMatchObject({ path: '/PDF/Factura_Abril.pdf' });

  espias[3].mockClear();
  const suelto = await aplicar(
    { plantilla: 'puntos', tamano: 'a5', paginas: 1, suelto: true },
    escanear,
  );
  expect(suelto.status).toBe(200);
  expect(suelto.headers.get('content-type')).toBe('application/pdf');
  expect(await suelto.text()).toBe('%PDF-plantilla');
  expect(espias[3]).not.toHaveBeenCalled();
});
