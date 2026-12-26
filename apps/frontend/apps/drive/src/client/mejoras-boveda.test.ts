/* SPDX-License-Identifier: Apache-2.0 */
/**
 * Lo que las veinte funciones de diciembre de 2026 piden a la bóveda (`PrivateDriveBrowser`),
 * con un repositorio de prueba de verdad: que una copia, un texto guardado, un «Deshacer» o
 * una subida cancelada no pierdan ni pisen nada. Ejecutar: `bun test`.
 */
import { expect, setDefaultTimeout, test } from 'bun:test';
import type { SuiteMatrix } from '@sytue/offline/matrix';
import { PrivateDriveBrowser } from './private-browser.js';
import { duplicadosDe } from '../lib/espacio.js';
import { privateDriveWriteFixture } from '../../../../packages/offline/src/matrix/private-drive-fixture.js';

setDefaultTimeout(60_000);

async function abrir() {
  const f = await privateDriveWriteFixture(),
    repository = f.open();
  await repository.initialize(f.state);
  const lifetime = new AbortController();
  const data = new PrivateDriveBrowser(
    {
      client: { isClosed: false } as unknown as SuiteMatrix,
      storage: f.repository(),
      repository,
      signal: lifetime.signal,
      events: new EventTarget(),
      uploadFailed: false,
      pendientes: [],
      resume: async () => {},
    },
    'https://drive.example/drive',
  );
  const poner = (ruta: string, texto: string, tipo = 'text/plain') =>
    data.subir(ruta, new File([texto], ruta.split('/').pop()!, { type: tipo }));
  const leer = async (ruta: string) => (await data.blob(await data.resolve(ruta))).text();
  const cerrar = async () => {
    lifetime.abort();
    data.close();
    await repository.close();
    await f.close();
  };
  return { data, repository, poner, leer, cerrar, signal: lifetime.signal };
}

test('una copia lleva nombre libre, su tipo y todo lo de dentro, y no toca el original', async () => {
  const { data, poner, leer, cerrar } = await abrir();
  try {
    await data.api.createFolder('/Obra');
    await data.api.createFolder('/Obra/planos');
    await poner('/Obra/planos/a.md', '# uno', 'text/markdown');
    await poner('/Obra/b.txt', 'dos');
    const obra = await data.resolve('/Obra');
    const pasos: string[] = [];
    await data.copiar(obra, 'Copia de Obra', undefined, (n, total, x) =>
      pasos.push(`${n}/${total} ${x}`),
    );
    expect(await leer('/Copia de Obra/planos/a.md')).toBe('# uno');
    expect(await leer('/Copia de Obra/b.txt')).toBe('dos');
    expect((await data.resolve('/Copia de Obra/planos/a.md')).contentType).toBe('text/markdown');
    expect(pasos.sort()).toEqual(['1/2 b.txt', '2/2 a.md']);
    // Otra vez: el nombre está cogido, y no se mete dentro de la primera.
    expect((await data.copiar(obra, 'Copia de Obra')).path).toBe('/Copia de Obra (2)');
    expect((await data.copiar(await data.resolve('/Obra/b.txt'), 'Copia de b.txt')).path).toBe(
      '/Obra/Copia de b.txt',
    );
    expect(await leer('/Obra/b.txt')).toBe('dos');
  } finally {
    await cerrar();
  }
});

test('una copia de carpeta que se para a mitad no deja media carpeta a la vista', async () => {
  const { data, poner, cerrar } = await abrir();
  try {
    await data.api.createFolder('/Obra');
    await poner('/Obra/a.txt', '1');
    await poner('/Obra/b.txt', '2');
    const parar = new AbortController();
    const copia = data.copiar(await data.resolve('/Obra'), 'Copia de Obra', parar.signal, (n) => {
      if (n === 2) parar.abort();
    });
    await expect(copia).rejects.toBeTruthy();
    expect((await data.hijos('/')).map((x) => x.name)).not.toContain('Copia de Obra');
    expect((await data.hijos('/Obra')).map((x) => x.name).sort()).toEqual(['a.txt', 'b.txt']);
  } finally {
    await cerrar();
  }
});

test('un texto se guarda como versión nueva con su forma, y no pisa lo que cambió otro', async () => {
  const { data, poner, leer, cerrar } = await abrir();
  try {
    const item = await poner('/nota.txt', '\uFEFFuna\r\ndos\r\n');
    const abierto = await data.abrirTexto(item);
    expect(abierto.texto).toBe('una\ndos\n');
    const esperada = await data.guardarTexto(
      item,
      abierto.texto + 'tres\n',
      abierto.forma,
      abierto.esperada,
    );
    expect(esperada.version).toBe(2);
    const bytes = new Uint8Array(await (await data.blob(item)).arrayBuffer());
    expect(new TextDecoder('utf-8', { ignoreBOM: true }).decode(bytes)).toBe(
      '\uFEFFuna\r\ndos\r\ntres\r\n',
    );
    // Otra persona sube una versión nueva con el editor abierto.
    await poner('/nota.txt', 'lo de otra persona');
    let fallo: unknown;
    await data
      .guardarTexto(item, 'lo mío', abierto.forma, esperada)
      .catch((e: unknown) => (fallo = e));
    expect(data.isConflict(fallo)).toBe(true);
    expect(await leer('/nota.txt')).toBe('lo de otra persona');
    // Y con lo último abierto, sí; aunque entre medias haya cambiado de carpeta.
    const otra = await data.abrirTexto(item);
    await data.api.createFolder('/Archivo');
    await data.mover(item, '/Archivo');
    await data.guardarTexto(item, 'lo mío', otra.forma, otra.esperada);
    expect(await leer('/Archivo/nota.txt')).toBe('lo mío');
    expect((await data.hijos('/')).map((x) => x.name)).not.toContain('nota.txt');
  } finally {
    await cerrar();
  }
});

test('un fichero que no es texto no se abre para editarlo, y uno vacío sí', async () => {
  const { data, cerrar } = await abrir();
  try {
    const foto = await data.subir(
      '/x.txt',
      new File([new Uint8Array([0xff, 0xfe, 0, 1])], 'x.txt'),
    );
    await expect(data.abrirTexto(foto)).rejects.toBeTruthy();
    const { item, esperada } = await data.crearTexto('/nuevo.md', '', { bom: false, crlf: false });
    expect((await data.abrirTexto(item)).texto).toBe('');
    expect(esperada.version).toBe(1);
  } finally {
    await cerrar();
  }
});

test('deshacer devuelve el sitio y el nombre, pero no pisa un cambio posterior', async () => {
  const { data, poner, cerrar } = await abrir();
  try {
    await data.api.createFolder('/A');
    await data.api.createFolder('/B');
    const x = await poner('/A/x.txt', '1');
    const movido = await data.mover(x, '/B');
    expect((await data.byID('file', x.id!)).path).toBe('/B/x.txt');
    await data.revertir(movido);
    expect((await data.byID('file', x.id!)).path).toBe('/A/x.txt');
    const nombrado = await data.renombrar(x, 'y.txt');
    // Moverlo después no estorba para devolverle el nombre.
    await data.mover(await data.byID('file', x.id!), '/B');
    await data.revertir(nombrado);
    expect((await data.byID('file', x.id!)).path).toBe('/B/x.txt');
    // Otra persona le puso otro nombre: ese se queda.
    const otro = await data.renombrar(x, 'z.txt');
    await data.renombrar(x, 'definitivo.txt');
    let fallo: unknown;
    await data.revertir(otro).catch((e: unknown) => (fallo = e));
    expect(data.isConflict(fallo)).toBe(true);
    expect((await data.byID('file', x.id!)).name).toBe('definitivo.txt');
  } finally {
    await cerrar();
  }
});

test('una subida cancelada no queda en el diario ni a la vista, y se puede repetir', async () => {
  const { data, repository, poner, leer, cerrar } = await abrir();
  try {
    const parar = new AbortController();
    parar.abort();
    const file = new File(['a medias'], 'a.txt', { type: 'text/plain' });
    await expect(data.subir('/a.txt', file, parar.signal)).rejects.toBeTruthy();
    const enCurso = new AbortController();
    const subida = data.subir('/a.txt', file, enCurso.signal);
    setTimeout(() => enCurso.abort(), 1);
    const quedo = await subida.then(
      () => true,
      () => false,
    );
    expect((await data.hijos('/')).some((x) => x.name === 'a.txt')).toBe(quedo);
    // Nada que terminar al volver a abrir.
    expect(await repository.resumeUploads()).toEqual({ completed: [], failed: [] });
    await poner('/a.txt', 'entera');
    expect(await leer('/a.txt')).toBe('entera');
  } finally {
    await cerrar();
  }
});

test('los detalles traen la huella de un fichero y lo que lleva dentro una carpeta', async () => {
  const { data, poner, cerrar } = await abrir();
  try {
    await data.api.createFolder('/A');
    await data.api.createFolder('/A/B');
    await poner('/A/uno.txt', 'hola');
    const dos = await poner('/A/B/dos.txt', 'hola');
    const d = await data.detalles(dos);
    expect(d.checksum).toMatch(/^[0-9a-f]{64}$/);
    expect(d).toMatchObject({
      kind: 'file',
      version: 1,
      size: 4,
      path: '/A/B/dos.txt',
      access: null,
    });
    const carpeta = await data.detalles(await data.resolve('/A'));
    expect(carpeta.contenido).toEqual({ files: 2, folders: 1, bytes: 8 });
    // El mismo contenido en dos sitios es un duplicado, sin descifrar nada.
    expect(duplicadosDe(await data.ficheros()).map((g) => g.map((f) => f.path))).toEqual([
      ['/A/uno.txt', '/A/B/dos.txt'],
    ]);
  } finally {
    await cerrar();
  }
});
