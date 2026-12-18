/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los certificados de quienes podrán abrir un PDF protegido «con certificado»: el motor
 * los lee en PEM (campo `certificados`), y la gente los tiene como los exportó. Un
 * `.cer` de Windows suele venir en DER; un `.pem` o un `.crt`, ya en PEM, a veces con
 * varios certificados y, alguna vez, con la clave privada al lado.
 */
import { bytesABase64 } from './base64';

const INICIO = '-----BEGIN CERTIFICATE-----';
const FIN = '-----END CERTIFICATE-----';

/**
 * Un fichero de certificado → sus bloques `CERTIFICATE` en PEM, o `null` si no lleva
 * ninguno. Se queda SOLO con los certificados: si el `.pem` trae también la clave
 * privada, esa no sale del navegador (el destinatario no la necesita y el servidor no
 * debe verla).
 */
export function certificadosEnPEM(bytes: Uint8Array): string | null {
  const texto = new TextDecoder().decode(bytes);
  if (texto.includes(INICIO)) {
    const bloques = texto.match(
      /-----BEGIN CERTIFICATE-----[A-Za-z0-9+/=\s]+?-----END CERTIFICATE-----/g,
    );
    return bloques
      ? bloques.map((b) => envolver(b.replace(/-----[A-Z ]+-----|\s/g, ''))).join('')
      : null;
  }
  // DER: una SEQUENCE de ASN.1 con longitud larga (0x30 0x82 en todo certificado
  // real). Lo que no empieza así no es un certificado, y se dice aquí en vez de
  // dejar que el motor conteste «no sirve» sin decir cuál.
  if (bytes.length < 128 || bytes[0] !== 0x30 || bytes[1] !== 0x82) return null;
  return envolver(bytesABase64(bytes));
}

/**
 * El base64 de un certificado en su bloque, a 64 columnas como lo escribe Go: el mismo
 * certificado elegido en PEM y en DER da el mismo texto, y la pantalla no lo repite.
 */
function envolver(b64: string): string {
  return `${INICIO}\n${(b64.match(/.{1,64}/g) ?? []).join('\n')}\n${FIN}\n`;
}
