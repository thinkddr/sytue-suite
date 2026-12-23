/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La contraseña sugerida cumple SIEMPRE los requisitos que enseña este formulario: si
 * no, el botón ofrecería una que el propio formulario rechaza. El generador y sus
 * pruebas están en `@sytue/config/contrasena-segura`.
 */
import { expect, test } from 'bun:test';
import { sugerirContrasena } from '@sytue/config/contrasena-segura';
import { requisitosPassword } from './requisitosPassword.js';

test('la contraseña sugerida cumple los requisitos del formulario', () => {
  for (const min of [8, 12, 24, 30, 64]) {
    const politica = { min_length: min, require_complexity: true };
    for (let i = 0; i < 50; i++) {
      const c = sugerirContrasena(politica);
      const reqs = requisitosPassword(politica, c, 'la-actual');
      expect(reqs.every((r) => r.cumplido)).toBe(true);
    }
  }
});
