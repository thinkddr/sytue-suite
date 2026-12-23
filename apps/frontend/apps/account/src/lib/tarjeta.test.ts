/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import { expect, test } from 'bun:test';
import { paraNombreDeFichero } from './codigosRecuperacion.js';
import { vcardDe } from './tarjeta.js';

test('nombre, puesto y correo; el móvil solo si se da', () => {
  const datos = { nombre: 'Ana Ruiz', dePila: 'Ana', apellidos: 'Ruiz', puesto: 'Obra', correo: 'ana@example.eu' }; // prettier-ignore
  expect(vcardDe(datos)).toBe(
    'BEGIN:VCARD\r\nVERSION:3.0\r\nFN:Ana Ruiz\r\nN:Ruiz;Ana;;;\r\nTITLE:Obra\r\n' +
      'EMAIL;TYPE=INTERNET:ana@example.eu\r\nEND:VCARD\r\n',
  );
  expect(vcardDe({ ...datos, movil: '+34600000000' })).toContain(
    '\r\nTEL;TYPE=CELL:+34600000000\r\n',
  );
});

test('sin nombre de pila ni apellidos, el visible va entero; sin puesto, no hay línea', () => {
  const v = vcardDe({ nombre: 'Taller', correo: 'a@b.eu' });
  expect(v).toContain('\r\nN:;Taller;;;\r\n');
  expect(v).not.toContain('TITLE');
});

test('lo que se escribe no puede añadir campos ni líneas', () => {
  const v = vcardDe({
    nombre: 'A;B, C\\D\r\nTEL:112',
    correo: 'a@b.eu',
  });
  expect(v).toContain('FN:A\\;B\\, C\\\\D\\nTEL:112');
  expect(v.split('\r\n').some((l) => l.startsWith('TEL'))).toBe(false);
});

test('ninguna línea pasa de 75 bytes, y desplegada dice lo mismo', () => {
  const nombre = 'Ñandú 👩‍🚀 '.repeat(20).trim();
  const v = vcardDe({ nombre, correo: 'a@b.eu' });
  for (const l of v.split('\r\n')) expect(new TextEncoder().encode(l).length).toBeLessThan(76);
  expect(v.replace(/\r\n /g, '')).toContain(`FN:${nombre}\r\n`);
});

test('el nombre del fichero no lleva nada que una ruta entienda', () => {
  expect(paraNombreDeFichero('../../Ana / Ruiz')).not.toMatch(/[/\\]/);
  expect(paraNombreDeFichero('../../Ana / Ruiz')).not.toMatch(/^\./);
});
