/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import { expect, test } from 'bun:test';
import { esTexto, MAX_RESUMEN, textoParaResumir } from './nodes.js';

test('el texto se reconoce con y sin parámetros', () => {
  expect(esTexto('text/markdown')).toBe(true);
  expect(esTexto('text/plain; charset=utf-8')).toBe(true);
  expect(esTexto('APPLICATION/JSON')).toBe(true);
});

// Lo que hay que rechazar: sin extractor, un .docx llega como bytes comprimidos
// y el «resumen» saldría de basura binaria.
test('lo binario no pasa', () => {
  expect(esTexto('application/pdf')).toBe(false);
  expect(esTexto('application/vnd.openxmlformats-officedocument.wordprocessingml.document')).toBe(
    false,
  );
  expect(esTexto('')).toBe(false);
});

// Partido a media letra mide algo más que el tope al volver a codificarlo; el servidor
// lo corta otra vez en vez de negarse (ADR 0098).
test('el texto para resumir se queda en el principio del fichero', () => {
  const bytes = (s: string) => new TextEncoder().encode(s);
  expect(textoParaResumir(bytes('  hola \n'))).toBe('hola');
  const largo = textoParaResumir(bytes('a' + 'ñ'.repeat(MAX_RESUMEN)));
  expect(largo.length).toBeLessThan(MAX_RESUMEN);
  expect(bytes(largo).byteLength).toBeGreaterThan(MAX_RESUMEN);
  expect(bytes(textoParaResumir(bytes(largo))).byteLength).toBeLessThanOrEqual(MAX_RESUMEN + 2);
});
