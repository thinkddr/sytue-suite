/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Varias operaciones seguidas sobre un documento: con qué contraseña, por qué número va cada
 * numeración, qué se cuenta y dónde se para.
 */
import { expect, test } from 'bun:test';
import { ErrorPDF } from './api';
import { convertidoDe, encadenar, type Hecho, type Paso } from './encadenar';

/** Un documento es la lista de lo que se le ha hecho. */
interface Pedido {
  paso: Paso;
  clave: string;
}
function motor(contesta: (p: Pedido, vez: number) => Partial<Hecho<string>> | string | undefined) {
  const pedidos: Pedido[] = [];
  const aplicar = (datos: string, paso: Paso, clave: string): Promise<Hecho<string>> => {
    pedidos.push({ paso, clave });
    const r = contesta({ paso, clave }, pedidos.length);
    if (typeof r === 'string') return Promise.reject(new ErrorPDF('en inglés', r, 422, { v: 'x' }));
    return Promise.resolve({ datos: `${datos}+${paso.op}`, ...r });
  };
  return { pedidos, aplicar };
}
const op = (o: string, campos = {}): Paso => ({ op: o, campos });

test('cada paso parte de lo que dejó el anterior', async () => {
  const { aplicar, pedidos } = motor(() => undefined);
  const pasos = [op('sanear'), op('comprimir', { nivel: 'fuerte' })];
  const r = await encadenar({ datos: 'a', ruta: '/a.pdf', pasos, clave: '', aplicar });
  expect(r).toEqual({ datos: 'a+sanear+comprimir', hechos: 2, numeros: {}, avisos: {} });
  expect(pedidos.map((p) => p.paso.campos)).toEqual([{}, { nivel: 'fuerte' }]);
  // Los pasos son los de la acción: no se tocan.
  expect(pasos[1]).toEqual({ op: 'comprimir', campos: { nivel: 'fuerte' } });
});

test('la contraseña solo se pone a quien la pide, y sigue puesta', async () => {
  const { aplicar, pedidos } = motor(({ clave }) =>
    clave === 'abre' ? undefined : 'pdf_password_required',
  );
  await encadenar({
    datos: 'a',
    ruta: '/a.pdf',
    pasos: [op('sanear'), op('grises')],
    clave: 'abre',
    aplicar,
  });
  expect(pedidos.map((p) => p.clave)).toEqual(['', 'abre', 'abre']);

  // Sin ninguna, o si no es esa, se dice; y no se prueba otra vez.
  for (const [clave, van] of [
    ['', 1],
    ['mala', 2],
  ] as const) {
    const m = motor(() => 'pdf_password_required');
    const e = await encadenar({
      datos: 'a',
      ruta: '/a.pdf',
      pasos: [op('sanear')],
      clave,
      aplicar: m.aplicar,
    }).catch((x: unknown) => x);
    expect((e as ErrorPDF).codigo).toBe('pdf_password_required');
    expect(m.pedidos).toHaveLength(van);
  }
  // Ni se le quita la que se le acaba de poner para probar con la suya.
  const m = motor(({ paso }) => (paso.op === 'grises' ? 'pdf_password_required' : undefined));
  const pasos = [op('proteger', { usuario: 'nueva' }), op('grises')];
  await encadenar({ datos: 'a', ruta: '/a.pdf', pasos, clave: 'abre', aplicar: m.aplicar }).catch(
    () => undefined,
  );
  expect(m.pedidos.map((p) => p.clave)).toEqual(['', 'nueva']);
});

test('proteger y quitar la protección cambian la contraseña de lo que sigue', async () => {
  const { aplicar, pedidos } = motor(() => undefined);
  const pasos = [
    op('proteger', { usuario: 'u', dueno: 'd' }),
    op('metadatos'),
    op('desproteger'),
    op('grises'),
    op('proteger', { usuario: '', dueno: 'd' }),
    op('grises'),
  ];
  pasos[1]!.datos = { titulo: 'x' };
  await encadenar({ datos: 'a', ruta: '/a.pdf', pasos, clave: '', aplicar });
  expect(pedidos.map((p) => p.clave)).toEqual(['', 'u', 'u', '', '', 'd']);
});

test('una numeración Bates sigue donde se dejó, cada paso la suya', async () => {
  const { aplicar, pedidos } = motor(({ paso }) =>
    paso.campos?.op === 'bates' ? { siguiente: String(Number(paso.campos.desde) + 3) } : undefined,
  );
  const bates = (desde: string) => op('paginas', { op: 'bates', desde });
  const pasos = [bates('1'), op('grises'), bates('500')];
  const uno = await encadenar({ datos: 'a', ruta: '/a.pdf', pasos, clave: '', aplicar });
  expect(uno.numeros).toEqual({ 0: '4', 2: '503' });
  const dos = await encadenar({
    datos: 'b',
    ruta: '/a.pdf',
    pasos,
    clave: '',
    numeros: uno.numeros,
    aplicar,
  });
  expect(dos.numeros).toEqual({ 0: '7', 2: '506' });
  expect(uno.numeros).toEqual({ 0: '4', 2: '503' });
  expect(pedidos.map((p) => p.paso.campos?.desde)).toEqual([
    '1',
    undefined,
    '500',
    '4',
    undefined,
    '503',
  ] as never);
});

test('un paso que falla para el documento y dice cuál es', async () => {
  const { aplicar, pedidos } = motor(({ paso }) =>
    paso.op === 'archivo' ? 'pdf_archive_not_possible' : undefined,
  );
  const pasos = [op('sanear'), op('archivo'), op('grises')];
  const e = await encadenar({ datos: 'a', ruta: '/a.pdf', pasos, clave: '', aplicar }).catch(
    (x: unknown) => x,
  );
  expect(e).toMatchObject({
    codigo: 'pdf_archive_not_possible',
    estado: 422,
    detalles: { v: 'x', paso: '1' },
  });
  expect(pedidos).toHaveLength(2);

  // La red no es de ningún paso.
  const red = encadenar({
    datos: 'a',
    ruta: '/a.pdf',
    pasos,
    clave: '',
    aplicar: () => Promise.reject(new TypeError('red')),
  });
  expect(await red.catch((x: unknown) => x)).toBeInstanceOf(TypeError);
});

test('lo que no tiene nada que hacer se salta sin fallar', async () => {
  const { aplicar } = motor(({ paso }) =>
    paso.op === 'escaneos'
      ? 'pdf_scans_none'
      : paso.op === 'paginas'
        ? 'pdf_layers_none'
        : paso.op === 'desproteger'
          ? 'pdf_not_protected'
          : paso.op === 'tamano'
            ? 'pdf_size_same'
            : paso.op === 'quitar-acciones'
              ? 'pdf_actions_none'
              : undefined,
  );
  const vacias = { op: 'metadatos', datos: {} };
  const pasos = [
    op('escaneos'),
    op('paginas', { op: 'quitar-capas' }),
    op('desproteger'),
    op('tamano'),
    op('quitar-acciones'),
    vacias,
  ];
  const nada = await encadenar({ datos: 'a', ruta: '/a.pdf', pasos, clave: '', aplicar });
  expect(nada).toMatchObject({ datos: 'a', hechos: 0 });
  const algo = await encadenar({
    datos: 'a',
    ruta: '/a.pdf',
    pasos: [...pasos, op('grises')],
    clave: '',
    aplicar,
  });
  expect(algo).toMatchObject({ datos: 'a+grises', hechos: 1 });
});

test('reconocer texto va por tandas, y una en blanco no deja sin hacer las siguientes', async () => {
  // Una hoja escaneada por las dos caras: las traseras, en blanco.
  const m = motor(({ paso }) =>
    String(paso.campos?.paginas).startsWith('27,') ? 'pdf_ocr_empty' : undefined,
  );
  const claves: string[] = [];
  const sinTexto = (_: string, clave: string) => {
    claves.push(clave);
    return clave === 'abre'
      ? Promise.resolve(Array.from({ length: 60 }, (_, i) => i + 2))
      : Promise.reject(new ErrorPDF('x', 'pdf_password_required'));
  };
  const pasos = [op('reconocer-texto', { idiomas: 'spa' })];
  const o = { datos: 'a', ruta: '/a.pdf', pasos, clave: 'abre', aplicar: m.aplicar, sinTexto };
  const r = await encadenar(o);
  expect([r.hechos, claves]).toEqual([1, ['', 'abre']]);
  const pedidas = m.pedidos.map((p) => String(p.paso.campos?.paginas).split(','));
  expect(pedidas.map((x) => [x[0], x.at(-1)])).toEqual([
    ['2', '26'],
    ['27', '51'],
    ['52', '61'],
  ]);
  expect(m.pedidos[2]).toMatchObject({ clave: 'abre', paso: { campos: { idiomas: 'spa' } } });

  // Con las páginas escritas no se pregunta; y si no falta ninguna, no hay nada que hacer.
  pasos[0]!.campos = { paginas: '1-3' };
  await encadenar(o);
  expect(claves).toHaveLength(2);
  expect(m.pedidos).toHaveLength(4);
  pasos[0]!.campos = {};
  expect((await encadenar({ ...o, sinTexto: () => Promise.resolve([]) })).hechos).toBe(0);
});

test('los avisos se juntan, y volver a ser PDF/A quita el de haberlo perdido', async () => {
  const { aplicar } = motor(({ paso }) => ({
    avisos:
      paso.op === 'grises' ? { conColor: '2' } : paso.op === 'sanear' ? { pdfa: 'perdido' } : {},
  }));
  const pasos = [op('sanear'), op('grises')];
  const r = await encadenar({ datos: 'a', ruta: '/a.pdf', pasos, clave: '', aplicar });
  expect(r.avisos).toEqual({ pdfa: 'perdido', conColor: '2' });
  const otra = await encadenar({
    datos: 'a',
    ruta: '/a.pdf',
    pasos: [...pasos, op('archivo')],
    clave: '',
    aplicar,
  });
  expect(otra.avisos).toEqual({ conColor: '2' });
});

test('un firmado solo se cambia si se ha dicho', async () => {
  const { aplicar, pedidos } = motor(({ paso }) =>
    paso.campos?.invalidar_firmas ? undefined : 'pdf_invalidates_signatures',
  );
  const o = { datos: 'a', ruta: '/a.pdf', pasos: [op('sanear')], clave: '', aplicar };
  expect(await encadenar(o).catch((x: ErrorPDF) => x.codigo)).toBe('pdf_invalidates_signatures');
  expect((await encadenar({ ...o, firmados: true })).datos).toBe('a+sanear');
  expect(pedidos).toHaveLength(2);
});

test('exportarlo lleva el nombre de cada documento, y dice qué ha salido', async () => {
  const { aplicar, pedidos } = motor(({ paso }) => ({
    tipo: paso.op === 'exportar' ? 'text/html' : 'application/pdf',
  }));
  const nombres = { tabla: 'Tabla' };
  const exportar: Paso = { op: 'exportar', datos: { formato: 'html', nombres } };
  const o = { datos: 'a', clave: '', aplicar };
  const r = await encadenar({ ...o, ruta: '/Casos/Acta 1.PDF', pasos: [op('sanear'), exportar] });
  expect(r.convertido).toEqual({ extension: 'html', tipo: 'text/html' });
  await encadenar({ ...o, ruta: 'suelto', pasos: [exportar] });
  expect(pedidos.map((p) => p.paso.datos)).toEqual([
    undefined,
    { formato: 'html', nombres: { tabla: 'Tabla', documento: 'Acta 1' } },
    { formato: 'html', nombres: { tabla: 'Tabla', documento: 'suelto' } },
  ]);
  expect(exportar.datos).toEqual({ formato: 'html', nombres });
  // Una imagen por página va en un ZIP, y una sola página es la imagen.
  const png = { formato: 'png' };
  expect(convertidoDe('exportar', png, 'application/zip')?.extension).toBe('zip');
  expect(convertidoDe('exportar', png, 'image/png')?.extension).toBe('png');
});

test('exportar-formulario salta PDF sin campos y deduce extensión y MIME para XFDF, FDF, JSON y CSV', async () => {
  const sinCampos = motor(() => 'pdf_no_fields');
  const saltado = await encadenar({
    datos: 'a',
    ruta: '/Casos/sin-form.pdf',
    pasos: [op('exportar-formulario', { formato: 'xfdf' })],
    clave: '',
    aplicar: sinCampos.aplicar,
  });
  expect(saltado.hechos).toBe(0);

  const csvMotor = motor(() => ({ tipo: 'text/csv; charset=utf-8' }));
  const r = await encadenar({
    datos: 'a',
    ruta: '/Casos/alta.pdf',
    pasos: [op('exportar-formulario', { formato: 'csv' })],
    clave: '',
    aplicar: csvMotor.aplicar,
  });
  expect(r.convertido).toEqual({ extension: 'csv', tipo: 'text/csv; charset=utf-8' });

  expect(convertidoDe('exportar-formulario', undefined, 'application/vnd.adobe.xfdf')).toEqual({
    extension: 'xfdf',
    tipo: 'application/vnd.adobe.xfdf',
  });
  expect(convertidoDe('exportar-formulario', undefined, 'application/vnd.fdf')).toEqual({
    extension: 'fdf',
    tipo: 'application/vnd.fdf',
  });
  expect(convertidoDe('exportar-formulario', undefined, 'application/json')).toEqual({
    extension: 'json',
    tipo: 'application/json',
  });
  expect(convertidoDe('exportar-formulario', undefined, '', { formato: 'csv' })).toEqual({
    extension: 'csv',
    tipo: 'text/csv; charset=utf-8',
  });
});

test('proteger con certificado borra la contraseña arrastrada para los pasos siguientes', async () => {
  const { aplicar, pedidos } = motor(() => undefined);
  await encadenar({
    datos: 'a',
    ruta: '/a.pdf',
    pasos: [
      op('proteger', { usuario: 'u' }),
      op('proteger-certificado', {
        certificados: '-----BEGIN CERTIFICATE-----\nAA==\n-----END CERTIFICATE-----',
      }),
      op('grises'),
    ],
    clave: '',
    aplicar,
  });
  expect(pedidos.map((p) => p.clave)).toEqual(['', 'u', '']);

  const { aplicar: aplicar2, pedidos: pedidos2 } = motor(() => undefined);
  await encadenar({
    datos: 'a',
    ruta: '/a.pdf',
    pasos: [
      op('proteger', { usuario: 'u' }),
      op('proteger', {
        certificados: '-----BEGIN CERTIFICATE-----\nAA==\n-----END CERTIFICATE-----',
      }),
      op('grises'),
    ],
    clave: '',
    aplicar: aplicar2,
  });
  expect(pedidos2.map((p) => p.clave)).toEqual(['', 'u', '']);
});
