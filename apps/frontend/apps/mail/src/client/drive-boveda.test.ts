/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El Drive de la bóveda desde Mail: se abre una sola vez y solo, guarda adjuntos en
 * «Attachments» sin pisar nada, se lista por rutas como el del servidor y baja un
 * fichero descifrado para adjuntarlo.
 *
 * PEDIDO (2026-12-05, «Guardar en drive y adjuntar desde drive deben conseguirse
 * hacer funcionar … Y también en Mail, automáticamente»): con el correo en la bóveda,
 * «Guardar en Drive» y «Adjuntar de Drive» iban contra el Drive del servidor y
 * fallaban siempre, así que no se ofrecían. Ejecutar: `bun test`.
 */
import { expect, test } from 'bun:test';
import { PqVaultError } from '@sytue/offline/vault';
import {
  bajarDeDrive,
  CARPETA_ADJUNTOS,
  guardarAdjuntoEnDrive,
  listadoDeDrive,
} from './driveCifrado.js';
import { motivoDeDrive } from '@sytue/offline/vault/drive';
import { claveDelMotivo, DriveDeLaBoveda } from './driveDeLaBoveda.js';
import { abierto, driveFalso } from './drive-boveda-fixture.js';

test('guarda en «Attachments», creándola si falta, y sin pisar: «factura (2).pdf»', async () => {
  const falso = driveFalso();
  const drive = abierto(falso);
  const pdf = new Blob(['%PDF-1'], { type: 'application/pdf' });
  expect(await guardarAdjuntoEnDrive(drive, pdf, 'factura.pdf', 'application/pdf')).toBe(
    'factura.pdf',
  );
  expect(await guardarAdjuntoEnDrive(drive, pdf, 'factura.pdf', 'application/pdf')).toBe(
    'factura (2).pdf',
  );
  expect(falso.en('raiz')).toEqual([CARPETA_ADJUNTOS]);
  const carpeta = [...falso.nodos.values()].find((x) => x.name === CARPETA_ADJUNTOS)!.id;
  expect(falso.en(carpeta)).toEqual(['factura.pdf', 'factura (2).pdf']);
  // La carpeta se crea una vez, no una por adjunto.
  expect(falso.pedidas.filter((p) => p.startsWith('createFolder'))).toEqual([
    'createFolder:Attachments',
  ]);
  const guardado = [...falso.nodos.values()].find((x) => x.name === 'factura.pdf')!;
  expect(new TextDecoder().decode(guardado.data)).toBe('%PDF-1');
  expect(guardado.type).toBe('application/pdf');
});

test('si ya hay «Attachments», guarda ahí', async () => {
  const falso = driveFalso();
  const carpeta = falso.carpeta('raiz', CARPETA_ADJUNTOS);
  falso.fichero(carpeta, 'nota.txt', 'hola');
  const nombre = await guardarAdjuntoEnDrive(abierto(falso), new Blob(['x']), 'nota.txt', '');
  expect(nombre).toBe('nota (2).txt');
  expect(falso.en('raiz')).toEqual([CARPETA_ADJUNTOS]);
});

test('se lista por rutas, como el Drive del servidor, y por páginas', async () => {
  const falso = driveFalso(2);
  const contratos = falso.carpeta('raiz', 'Contratos y más');
  const anyo = falso.carpeta(contratos, '2026');
  falso.fichero('raiz', 'léeme.txt', 'hola');
  for (const n of ['a.pdf', 'b.pdf', 'c.pdf']) falso.fichero(anyo, n, n, 'application/pdf');

  const listar = listadoDeDrive(abierto(falso));
  const raiz = await listar('/');
  expect(raiz.items.map((i) => [i.name, i.isDirectory, i.path])).toEqual([
    ['Contratos y más', true, '/Contratos%20y%20m%C3%A1s'],
    ['léeme.txt', false, '/l%C3%A9eme.txt'],
  ]);
  expect(raiz.items[1]).toMatchObject({ size: 4, contentType: 'text/plain' });
  expect(raiz.nextCursor).toBeUndefined();

  const dentro = await listar('/Contratos%20y%20m%C3%A1s');
  expect(dentro.items.map((i) => i.name)).toEqual(['2026']);

  const primera = await listar('/Contratos%20y%20m%C3%A1s/2026');
  expect(primera.items.map((i) => i.name)).toEqual(['a.pdf', 'b.pdf']);
  const segunda = await listar('/Contratos%20y%20m%C3%A1s/2026', primera.nextCursor);
  expect(segunda.items.map((i) => i.name)).toEqual(['c.pdf']);
  expect(segunda.nextCursor).toBeUndefined();

  // Una ruta que no se ha visto (las migas de pan de otra sesión) se busca desde la raíz.
  const otra = listadoDeDrive(abierto(falso));
  expect((await otra('/Contratos%20y%20m%C3%A1s/2026')).items.map((i) => i.name)).toEqual([
    'a.pdf',
    'b.pdf',
  ]);
  await expect(otra('/No%20existe')).rejects.toThrow('not_found');
});

test('baja el fichero descifrado como un File, y no baja lo que pase del tope', async () => {
  const falso = driveFalso();
  const id = falso.fichero('raiz', 'presupuesto.pdf', '%PDF-presupuesto', 'application/pdf');
  const fichero = await bajarDeDrive(abierto(falso), id, 1024);
  expect(fichero.name).toBe('presupuesto.pdf');
  expect(fichero.type).toBe('application/pdf');
  expect(await fichero.text()).toBe('%PDF-presupuesto');

  const antes = falso.pedidas.filter((p) => p.startsWith('download')).length;
  await expect(bajarDeDrive(abierto(falso), id, 4)).rejects.toThrow();
  expect(falso.pedidas.filter((p) => p.startsWith('download')).length).toBe(antes);
});

test('los motivos: volver a entrar, Drive aún sin pasar a la bóveda, o un fallo', () => {
  expect(motivoDeDrive(new PqVaultError('signin'))).toBe('entrar');
  expect(motivoDeDrive(new PqVaultError('missing'))).toBe('pendiente');
  expect(motivoDeDrive(new Error('red'))).toBe('fallo');
  expect(claveDelMotivo('entrar')).toBe('drive.vaultSignIn');
  expect(claveDelMotivo('pendiente')).toBe('drive.vaultPending');
  expect(claveDelMotivo('fallo')).toBeNull();
});

function contador(opciones: { enBoveda?: boolean; falla?: number } = {}) {
  const c = { aperturas: 0, cierres: 0, falla: opciones.falla ?? 0 };
  const drive = new DriveDeLaBoveda('ana', 'org', {
    enBoveda: async () => opciones.enBoveda ?? true,
    abrir: async () => {
      c.aperturas++;
      await new Promise((r) => setTimeout(r, 5));
      if (c.falla-- > 0) throw new PqVaultError('signin');
      return {
        ...abierto(driveFalso()),
        cerrar: async () => {
          c.cierres++;
        },
      };
    },
  });
  return { c, drive };
}

test('se abre UNA vez aunque lo pidan a la vez el lector, el redactor y el arranque', async () => {
  const { c, drive } = contador();
  drive.calentar();
  const [a, b] = await Promise.all([drive.usar(), drive.usar()]);
  expect(a).toBe(b);
  expect(c.aperturas).toBe(1);
  await drive.cerrar();
  expect(c.cierres).toBe(1);
  await expect(drive.usar()).rejects.toThrow('closed');
});

test('si no pudo abrir, la siguiente vez lo vuelve a intentar', async () => {
  const { c, drive } = contador({ falla: 1 });
  await expect(drive.usar()).rejects.toBeInstanceOf(PqVaultError);
  expect(await drive.usar()).toBeDefined();
  expect(c.aperturas).toBe(2);
});

test('con el Drive en el servidor, el arranque no abre nada', async () => {
  const { c, drive } = contador({ enBoveda: false });
  drive.calentar();
  await new Promise((r) => setTimeout(r, 20));
  expect(c.aperturas).toBe(0);
  expect(await drive.enBoveda()).toBe(false);
});

test('si se cierra mientras abre, lo que llegue se cierra', async () => {
  const { c, drive } = contador();
  const usando = drive.usar();
  await drive.cerrar();
  await expect(usando).rejects.toThrow('closed');
  expect(c.cierres).toBe(1);
});
