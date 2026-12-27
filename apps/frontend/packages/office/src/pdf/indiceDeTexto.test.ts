/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Índice invertido de texto completo sobre varios PDF: plegado sin diacríticos,
 * varios términos (AND), frases entre comillas, actualización incremental, purga
 * con renumeración de posteos y round-trip JSON v1 compatible con Go.
 */
import { beforeEach, expect, test } from 'bun:test';
import {
  alcanceDeIndice,
  borrarIndice,
  guardarIndice,
  IndiceDeTexto,
  leerIndice,
  limpiarIndicesEnMemoria,
  MAX_RUNAS_EXTRACTO_INDICE,
  tokenizarPlegado,
  trozosDeCoincidencia,
  VERSION_INDICE_DE_TEXTO,
} from './indiceDeTexto';

beforeEach(() => {
  limpiarIndicesEnMemoria();
});

test('plegado sin diacríticos, varios términos (AND) y prioridad a la misma página', () => {
  const idx = new IndiceDeTexto();
  expect(tokenizarPlegado('Factura: Acción nº 42 — Straße / Łódź')).toEqual([
    'factura',
    'accion',
    'nº',
    '42',
    'strasse',
    'lodz',
  ]);

  // En /a.pdf los dos términos están en páginas distintas; en /b.pdf, en la misma página.
  expect(
    idx.indexarPaginas('/Casos/a.pdf', 'a.pdf', 'h1', [
      'Resolución administrativa del expediente',
      'Importe de la factura pendiente',
    ]),
  ).toBe(true);
  expect(
    idx.indexarPaginas('/Casos/b.pdf', 'b.pdf', 'h2', ['Factura con resolución inmediata y sello']),
  ).toBe(true);
  expect(idx.indexarPaginas('/Casos/c.pdf', 'c.pdf', 'h3', ['Solo resolución sin cobro'])).toBe(
    true,
  );

  const res = idx.buscar('resolucion FACTURA');
  expect(res.map((r) => r.ruta)).toEqual(['/Casos/b.pdf', '/Casos/a.pdf']);
  expect(res[0]!.coincidencias).toHaveLength(1);
  expect(res[0]!.coincidencias[0]!.pagina).toBe(0);
  expect(res[1]!.coincidencias.map((c) => c.pagina)).toEqual([0, 1]);
});

test('frases entre comillas, distinguir mayúsculas y palabra completa', () => {
  const idx = new IndiceDeTexto();
  idx.indexarPaginas('/d1.pdf', 'd1.pdf', '1', ['Cláusula de rescisión anticipada del contrato.']);
  idx.indexarPaginas('/d2.pdf', 'd2.pdf', '2', [
    'Rescisión en otra frase; cláusula aparte. Autocontratación.',
  ]);

  expect(idx.buscar('"clausula de rescision"').map((r) => r.ruta)).toEqual(['/d1.pdf']);

  // Distinguir mayúsculas
  expect(idx.buscar('Cláusula', { distinguirMayusculas: true }).map((r) => r.ruta)).toEqual([
    '/d1.pdf',
  ]);
  expect(idx.buscar('cláusula', { distinguirMayusculas: true }).map((r) => r.ruta)).toEqual([
    '/d2.pdf',
  ]);

  // Palabra completa frente a subcadena
  expect(idx.buscar('contrato').map((r) => r.ruta)).toEqual(['/d1.pdf']);
  expect(idx.buscar('contrat', { palabraCompleta: false }).map((r) => r.ruta)).toEqual([
    '/d1.pdf',
    '/d2.pdf',
  ]);
  expect(idx.buscar('contrat', { palabraCompleta: true })).toEqual([]);
  expect(idx.buscar('contrato', { palabraCompleta: true }).map((r) => r.ruta)).toEqual(['/d1.pdf']);
});

test('actualización incremental por (ruta, huella) y purga con renumeración de posteos', () => {
  const idx = new IndiceDeTexto();
  expect(idx.indexarPaginas('/a.pdf', 'a.pdf', 'v1', ['primero alfa'])).toBe(true);
  expect(idx.indexarPaginas('/b.pdf', 'b.pdf', 'v1', ['segundo beta'])).toBe(true);
  expect(idx.indexarPaginas('/c.pdf', 'c.pdf', 'v1', ['tercero gamma'])).toBe(true);

  // Misma huella: se omite sin reindexar.
  expect(idx.estaVigente('/a.pdf', 'v1')).toBe(true);
  expect(idx.indexarPaginas('/a.pdf', 'a.pdf', 'v1', ['cambiado'])).toBe(false);
  expect(idx.buscar('alfa')).toHaveLength(1);
  expect(idx.buscar('cambiado')).toHaveLength(0);

  // Nueva huella: sustituye los posteos anteriores del mismo documento.
  expect(idx.indexarPaginas('/a.pdf', 'a.pdf', 'v2', ['primero delta'])).toBe(true);
  expect(idx.buscar('alfa')).toHaveLength(0);
  expect(idx.buscar('delta').map((r) => r.ruta)).toEqual(['/a.pdf']);

  // Quitar un documento del medio renumera los posteos del último (/c.pdf -> índice 0).
  expect(idx.quitar('/a.pdf')).toBe(true);
  expect(idx.quitar('/no-existe.pdf')).toBe(false);
  expect(idx.totalDocumentos).toBe(2);
  expect(idx.buscar('gamma').map((r) => r.ruta)).toEqual(['/c.pdf']);
  expect(idx.buscar('beta').map((r) => r.ruta)).toEqual(['/b.pdf']);

  // Purgar ausentes conserva solo los presentes.
  expect(idx.purgarAusentes(new Set(['/c.pdf']))).toBe(1);
  expect(idx.totalDocumentos).toBe(1);
  expect(idx.buscar('beta')).toHaveLength(0);
  expect(idx.buscar('gamma').map((r) => r.ruta)).toEqual(['/c.pdf']);
});

test('serialización JSON v1 compatible con Go y validación al cargar', () => {
  const idx = new IndiceDeTexto();
  idx.indexarPaginas('/doc.pdf', 'doc.pdf', 'h-1', ['Página uno con sello', 'Página dos']);

  const json = idx.guardarJSON();
  const crudo = JSON.parse(json) as { version: number; documentos: unknown[]; terminos: unknown };
  expect(crudo.version).toBe(VERSION_INDICE_DE_TEXTO);
  expect(crudo.documentos).toHaveLength(1);

  const restaurado = IndiceDeTexto.cargar(json);
  expect(restaurado.totalDocumentos).toBe(1);
  expect(restaurado.buscar('sello').map((r) => r.ruta)).toEqual(['/doc.pdf']);

  expect(() => IndiceDeTexto.cargar(JSON.stringify({ version: 99 }))).toThrow();
  expect(() =>
    IndiceDeTexto.cargar(
      JSON.stringify({
        version: VERSION_INDICE_DE_TEXTO,
        documentos: [{ ruta: '/a.pdf', nombre: 'a.pdf', huella: '1', paginas: 1, textos: ['a'] }],
        terminos: { a: [{ d: 5, p: 0, f: 1 }] },
      }),
    ),
  ).toThrow();
});

test('trozosDeCoincidencia recorta páginas largas alrededor del hallazgo', () => {
  const largo = `${'palabra '.repeat(30)}OBJETIVO ${'relleno '.repeat(30)}`;
  const trozos = trozosDeCoincidencia(largo, 'objetivo');
  expect(trozos.texto).toBe('OBJETIVO');
  expect(trozos.antes.startsWith('…')).toBe(true);
  expect(trozos.despues.endsWith('…')).toBe(true);
  expect((trozos.antes + trozos.texto + trozos.despues).length).toBeLessThanOrEqual(
    MAX_RUNAS_EXTRACTO_INDICE + 4,
  );
});

test('alcanceDeIndice normaliza el orden de rutas y leer/guardar/borrar en memoria', async () => {
  expect(alcanceDeIndice('/B/\n/A/\n', false)).toBe(alcanceDeIndice('/A/\n/B/', false));
  expect(alcanceDeIndice('/A/', true)).not.toBe(alcanceDeIndice('/A/', false));

  const clave = alcanceDeIndice('/Casos/', true);
  const idx = new IndiceDeTexto();
  idx.indexarPaginas('/Casos/a.pdf', 'a.pdf', 'h', ['hola mundo']);
  await guardarIndice(clave, idx, false);

  const leido = await leerIndice(clave, false);
  expect(leido.totalDocumentos).toBe(1);
  expect(leido.buscar('mundo')).toHaveLength(1);

  await borrarIndice(clave, false);
  const trasBorrar = await leerIndice(clave, false);
  expect(trasBorrar.totalDocumentos).toBe(0);
});
