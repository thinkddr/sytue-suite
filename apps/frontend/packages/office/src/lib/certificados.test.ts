/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import { expect, test } from 'bun:test';
import { readFileSync } from 'node:fs';
import { certificadosEnPEM } from './certificados';

// Un certificado real de los de prueba del motor, en PEM y en DER.
const PEM = readFileSync(
  new URL('../../../../../nucleo/pdf/testdata/pdf/anclas/empresa-pruebas.crt', import.meta.url),
  'utf8',
);

test('un PEM sale tal cual, solo con sus certificados (la clave privada no viaja)', () => {
  const conClave = `-----BEGIN PRIVATE KEY-----\nMIIBVQ==\n-----END PRIVATE KEY-----\n${PEM}`;
  const pem = certificadosEnPEM(new TextEncoder().encode(conClave));
  expect(pem).not.toBeNull();
  expect(pem).not.toContain('PRIVATE KEY');
  expect(pem?.match(/BEGIN CERTIFICATE/g)?.length).toBe(PEM.match(/BEGIN CERTIFICATE/g)?.length);
});

test('un .cer en DER se envuelve en PEM con el mismo contenido', () => {
  const b64 = PEM.split(/-----[A-Z ]+-----/)[1]?.replace(/\s/g, '') ?? '';
  const der = Uint8Array.from(atob(b64), (c) => c.charCodeAt(0));
  const pem = certificadosEnPEM(der);
  expect(pem?.startsWith('-----BEGIN CERTIFICATE-----\n')).toBe(true);
  expect(pem?.replace(/-----[A-Z ]+-----|\s/g, '')).toBe(b64);
  expect(pem?.split('\n').every((l) => l.length <= 64)).toBe(true);
});

test('el mismo certificado en PEM (a cualquier ancho) y en DER da el mismo texto', () => {
  const b64 = PEM.split(/-----[A-Z ]+-----/)[1]?.replace(/\s/g, '') ?? '';
  const ancho76 = `-----BEGIN CERTIFICATE-----\r\n${b64.match(/.{1,76}/g)?.join('\r\n')}\r\n-----END CERTIFICATE-----\r\n`;
  const der = Uint8Array.from(atob(b64), (c) => c.charCodeAt(0));
  expect(certificadosEnPEM(new TextEncoder().encode(ancho76))).toBe(certificadosEnPEM(der));
});

test('lo que no es un certificado da null', () => {
  expect(certificadosEnPEM(new TextEncoder().encode('hola'))).toBeNull();
  expect(certificadosEnPEM(new Uint8Array(200))).toBeNull();
  expect(certificadosEnPEM(new TextEncoder().encode('-----BEGIN CERTIFICATE-----\n'))).toBeNull();
});
