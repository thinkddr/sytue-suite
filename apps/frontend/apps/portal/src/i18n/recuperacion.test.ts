/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * EL PASO DE RECUPERACIÓN HABLA DEL ACCESO, NO DE LOS DATOS.
 *
 * El paso se da por cumplido con cualquier passkey, tenga o no PRF, porque las dos
 * dejan volver a entrar. Solo una con PRF abre los datos cifrados, y el correo de
 * recuperación devuelve el acceso sin la clave de desbloqueo (ADR 0084): si el texto
 * prometiera los datos, quien cumpliera el paso creería tenerlos a salvo.
 *
 * Las raíces que no pueden salir, por idioma, son las de la Shell
 * (`recuperacionSinDatos` en `revisionCuenta.vectores.json`), las mismas que mira Mi
 * cuenta en su aviso.
 */
import { readFileSync } from 'node:fs';
import { describe, expect, test } from 'bun:test';
import { LOCALES } from '@sytue/i18n';
import { useT } from './index.js';

const { recuperacionSinDatos } = JSON.parse(
  readFileSync(
    new URL('../../../../packages/shell/src/revisionCuenta.vectores.json', import.meta.url),
    'utf8',
  ),
) as { recuperacionSinDatos: { raices: Record<string, string[]> } };

describe('el paso de recuperación no promete los datos', () => {
  // VISTO EN ROJO (2026-12-07): añadiendo «and your files» al texto inglés y «y tus
  // archivos» al español, salen los dos idiomas con la raíz que los delata.
  test.each([...LOCALES])('%s: firstSteps.recovery.* habla de volver a entrar', (loc) => {
    const t = useT(loc);
    const texto = `${t('firstSteps.recovery.title')} ${t('firstSteps.recovery.body')}`;
    const minusculas = texto.toLowerCase();
    const prometidas = (recuperacionSinDatos.raices[loc] ?? []).filter((r) =>
      minusculas.includes(r),
    );
    expect(prometidas).toEqual([]);
  });
});
