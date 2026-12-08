/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * EL AVISO DE RECUPERACIÓN HABLA DEL ACCESO, NO DE LOS DATOS.
 *
 * El punto `recuperacion` de la revisión se da por bueno con cualquier passkey,
 * tenga o no PRF, porque las dos dejan volver a entrar (lo fija un vector de
 * `revisionCuenta.vectores.json`). Pero solo una con PRF abre los datos cifrados, y
 * el correo de recuperación devuelve el acceso sin la clave de desbloqueo (ADR
 * 0084). Si el texto prometiera los datos, quien añadiera una passkey sin PRF, o
 * solo el correo, creería tenerlos a salvo y no los tendría.
 *
 * Las raíces que no pueden salir, por idioma, viven junto a los vectores de la Shell
 * (`recuperacionSinDatos`), que es de donde las lee también el portal.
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

describe('el aviso de recuperación no promete los datos', () => {
  test('las raíces están para los 26 idiomas', () => {
    expect(Object.keys(recuperacionSinDatos.raices).sort()).toEqual([...LOCALES].sort());
  });

  // VISTO EN ROJO (2026-12-07): añadiendo «and your encrypted data» al texto inglés y
  // «y tus datos» al español, salen los dos idiomas con la raíz que los delata.
  test.each([...LOCALES])('%s: checkup.recuperacion habla de volver a entrar', (loc) => {
    const texto = useT(loc)('checkup.recuperacion').toLowerCase();
    const prometidas = (recuperacionSinDatos.raices[loc] ?? []).filter((r) => texto.includes(r));
    expect(prometidas).toEqual([]);
  });
});

/*
 * EL AVISO DICE LO QUE SE SABE, NO LO QUE SOLO A VECES ES CIERTO.
 *
 * El punto sale cuando no hay passkey ni correo de recuperación fuera de Sytue, y eso
 * no siempre deja a nadie fuera: en una cuenta de organización quien administra
 * puede poner otra contraseña, y un `/me` sin `recoverable_without_signin` (un Sytue
 * ID anterior, o su consulta falló) cae al correo de recuperación aunque el de acceso
 * esté fuera de Sytue. Así que el texto parte de lo que sí se sabe y no afirma que no
 * se podrá volver a entrar ni que el enlace llegue a un buzón de Sytue. Se mira en los
 * dos idiomas de los que salen las traducciones.
 */
describe('el aviso de recuperación no afirma lo que no sabe', () => {
  // VISTO EN ROJO (2026-12-07): con el texto anterior, «no podrás volver a entrar» y
  // «llega a tu buzón» en español, y sus dos equivalentes en inglés.
  test.each([
    ['es', ['no podrás volver a entrar', 'llega a tu buzón']],
    ['en', ['won’t be able to get back in', 'goes to your sytue mailbox']],
  ] as const)('%s: checkup.recuperacion parte de lo que falta', (loc, afirmaciones) => {
    const texto = useT(loc)('checkup.recuperacion').toLowerCase();
    expect(afirmaciones.filter((a) => texto.includes(a))).toEqual([]);
  });
});
