/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El código de un correo de verificación («Tu código es 123 456»), para copiarlo de un
 * toque en vez de seleccionarlo a mano en el teléfono.
 *
 * Se busca la palabra «código» —en los 26 idiomas empieza por unas pocas raíces— y el
 * primer número de cuatro a ocho cifras que la sigue. Ante la duda, nada: un botón que
 * copia un importe o un teléfono es peor que no tenerlo.
 *
 * Gemelo de `CodigoVerificacion` en `apps/fyne/apps/mail/codigo.go`; los casos de los dos,
 * en `apps/fyne/apps/mail/testdata/codigos.json`.
 */
import { plegar } from '@sytue/i18n';

/** Las raíces de «código» en los 26 idiomas, ya plegadas (sin acentos ni mayúsculas). */
const CLAVE = /(?:^|[^\p{L}])(?:cod|kod|kood|κωδικ|код|pin(?!\p{L})|otp(?!\p{L}))/u;
/** «Código postal», «código de descuento»: también son códigos, y no son estos. */
const OTRO_CODIGO = /postal|\bzip\b|promo|descuento|discount|rabat|cupon|coupon|\biban\b|\bswift\b/;

/** Hasta dónde se mira: un correo de verificación es corto y lo dice al principio. */
const TOPE = 6000;
/** Cuántas líneas con texto detrás de la palabra puede estar el número. */
const LINEAS_DESPUES = 3;

const esCifra = (c: string): boolean => c >= '0' && c <= '9';
const esLetra = (c: string): boolean => /\p{L}/u.test(c);

function codigoEn(linea: string): string {
  for (const m of linea.matchAll(/\d{3}[ -]\d{3}|\d+/g)) {
    const previo = linea.slice(0, m.index);
    const [antes, masAntes] = [previo.at(-1) ?? '', previo.at(-2) ?? ''];
    const fin = m.index + m[0].length;
    const [despues, masDespues] = [linea.charAt(fin), linea.charAt(fin + 1)];
    // Pegado a letras, a otra cifra o a un signo de número, es parte de otra cosa: un
    // importe, una fecha, un teléfono, una referencia. «G-123456» sí es un código.
    if (esCifra(antes) || esLetra(antes) || (antes && '.,/+#€$£_'.includes(antes))) continue;
    if (antes === ' ' && esCifra(masAntes)) continue;
    if (antes === '-' && !/(?:^|[^\p{L}\d])\p{Lu}-$/u.test(previo)) continue;
    if (esCifra(despues) || esLetra(despues) || (despues && '/%€$£_-'.includes(despues))) continue;
    if (despues && '.,: '.includes(despues) && esCifra(masDespues)) continue;
    if (despues === ' ' && masDespues && '€$£%'.includes(masDespues)) continue;
    const cifras = m[0].replace(/\D/g, '');
    if (cifras.length < 4 || cifras.length > 8) continue;
    if (cifras.length === 4 && /^(?:19|20)/.test(cifras)) continue; // un año
    return cifras;
  }
  return '';
}

/** El código de verificación del mensaje, solo sus cifras, o '' si no lo parece. */
export function codigoVerificacion(asunto: string, texto: string): string {
  const lineas = `${asunto}\n${texto.slice(0, TOPE)}`
    .split('\n')
    .map((l) => l.replace(/\s+/gu, ' ').trim())
    .filter(Boolean);
  for (let i = 0; i < lineas.length; i++) {
    const plegada = plegar(lineas[i]!);
    if (!CLAVE.test(plegada) || OTRO_CODIGO.test(plegada)) continue;
    for (const linea of lineas.slice(i, i + 1 + LINEAS_DESPUES)) {
      const codigo = codigoEn(linea);
      if (codigo) return codigo;
    }
  }
  return '';
}
