/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Una lista de correos pegada de una vez en «Personas invitadas»: la que se copia de un
 * «Para:», de una hoja o de un chat. Los separadores son la coma, el punto y coma, el
 * tabulador y el salto de línea, y vale la forma «Ana Gil <ana@x.eu>».
 *
 * Fyne hace lo mismo en `apps/fyne/calendario/invitados.go`, con los casos de
 * testdata/comunes.json.
 */

/** Validacion mínima de email (no RFC completa; el backend valida de verdad). */
export function isEmail(v: string): boolean {
  return /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(v);
}

/**
 * Los correos de `texto`, en orden y sin repetir (sin mirar mayúsculas), y lo que no se
 * ha entendido, que se queda en el campo para corregirlo en vez de perderse.
 */
export function correosDe(texto: string): { correos: string[]; resto: string } {
  const correos: string[] = [];
  const resto: string[] = [];
  // El nombre entre comillas se quita antes de partir: «"Gil, Ana" <ana@x.eu>» lleva
  // dentro la coma que separa.
  for (const trozo of texto.replace(/"[^"]*"/g, ' ').split(/[,;\t\r\n]+/)) {
    const limpio = trozo.trim();
    if (!limpio) continue;
    const correo = (/<([^<>]*)>/.exec(limpio)?.[1] ?? limpio).trim();
    if (!isEmail(correo)) resto.push(limpio);
    else if (!correos.some((c) => c.toLowerCase() === correo.toLowerCase())) correos.push(correo);
  }
  return { correos, resto: resto.join(', ') };
}
