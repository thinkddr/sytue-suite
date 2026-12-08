/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * CBC con relleno PKCS#7 para los cifrados de bloque que WebCrypto no trae —3DES
 * (`des.ts`) y RC2 (`rc2.ts`)—, que solo se usan para LEER `.p12` antiguos.
 */

/**
 * Descifra en CBC con `descifrarBloque` y quita el relleno PKCS#7. Devuelve `null` si el
 * relleno no cuadra: con la contraseña equivocada sale basura, y eso es lo que lo delata
 * (como `descifrarCBCConRelleno` en Go).
 */
export function descifrarCBC(
  descifrarBloque: (bloque: Uint8Array) => Uint8Array,
  tam: number,
  iv: Uint8Array,
  datos: Uint8Array,
): Uint8Array<ArrayBuffer> | null {
  if (iv.length !== tam || datos.length === 0 || datos.length % tam !== 0) return null;
  const out = new Uint8Array(datos.length);
  let anterior = iv;
  for (let p = 0; p < datos.length; p += tam) {
    const c = datos.subarray(p, p + tam);
    const x = descifrarBloque(c);
    for (let i = 0; i < tam; i++) out[p + i] = x[i]! ^ anterior[i]!;
    anterior = c;
  }
  const n = out[out.length - 1]!;
  let bien = n >= 1 && n <= tam;
  for (let i = out.length - n; bien && i < out.length; i++) bien = out[i] === n;
  const claro = bien ? out.slice(0, out.length - n) : null;
  out.fill(0);
  return claro;
}
