/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Cambiar de firma no puede tocar lo escrito. Ejecutar: `bun test`.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
if (!GlobalRegistrator.isRegistered) GlobalRegistrator.register();

import { expect, test } from 'bun:test';
import { bloqueDeFirma, cambiarFirma } from './firmas.js';

const cuerpo = (firma: string): string => `<p>Hola, Ana:</p>${bloqueDeFirma(firma)}`;
const CITA = '<br><blockquote>-- <br>Ana</blockquote>';

test('cambia la firma puesta y deja lo escrito y la cita', () => {
  expect(cambiarFirma(cuerpo('Yo') + CITA, 'Yo', 'Ventas\nAcme', false)).toBe(
    cuerpo('Ventas\nAcme') + CITA,
  );
  expect(cambiarFirma(cuerpo('Yo'), 'Yo', '', true)).toBe('<p>Hola, Ana:</p>');
  // Sin firma al abrir, entra al final.
  expect(cambiarFirma('<p>Hola</p>', '', 'Yo', false)).toBe(`<p>Hola</p>${bloqueDeFirma('Yo')}`);
});

test('una firma retocada a mano no se toca al cambiar de dirección; elegirla la añade', () => {
  const retocada = '<p>Hola</p><br><br>-- <br>Yo mismo';
  expect(cambiarFirma(retocada, 'Yo Misma', 'Ventas', false)).toBeNull();
  expect(cambiarFirma(retocada, 'Yo Misma', 'Ventas', true)).toBe(
    retocada + bloqueDeFirma('Ventas'),
  );
  // De un borrador reabierto no se sabe cuál llevaba.
  expect(cambiarFirma(cuerpo('Yo'), null, 'Ventas', false)).toBeNull();
});

test('el editor devuelve la firma con otras comillas y entidades, y se reconoce igual', () => {
  const firma = 'Ana & Luis "Acme" <ventas>';
  const delEditor = document.createElement('div');
  delEditor.innerHTML = cuerpo(firma);
  expect(cambiarFirma(delEditor.innerHTML, firma, '', false)).toBe('<p>Hola, Ana:</p>');
});
