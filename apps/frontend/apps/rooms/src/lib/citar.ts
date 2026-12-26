/* SPDX-License-Identifier: Apache-2.0 */
/**
 * «Responder citando»: lo que se escribe en la caja al citar un mensaje del canal.
 *
 * Es Markdown del que ya entiende cualquier versión de la app (`>` y **negrita**): quien
 * no se ha actualizado ve la misma cita. No es un formato nuevo ni una referencia al
 * original.
 *
 * Gemelo en Fyne: `CuerpoCitado` (apps/fyne/apps/rooms/citar.go), con los mismos casos
 * (testdata/compartido.json).
 */

/** Lo que se cita de un mensaje largo: el resto está encima, en el propio canal. */
const LINEAS = 5;
const LETRAS = 400;

/** `> **Autor:** …` y una línea en blanco, lista para escribir debajo. */
export function cuerpoCitado(cuerpo: string, autor: string): string {
  const lineas = cuerpo
    .replace(/^\/me\s+/, '')
    .split(/\r?\n/)
    // La cita de una cita no aporta, y una valla de código dentro de una cita rompe el resto.
    .filter((l) => !/^\s*(>|```)/.test(l));
  let texto = lineas.join('\n').trim();
  const cortado = texto.split('\n');
  let recorte = cortado.length > LINEAS;
  if (recorte) texto = cortado.slice(0, LINEAS).join('\n').trimEnd();
  const letras = Array.from(texto);
  if (letras.length > LETRAS) {
    texto = letras.slice(0, LETRAS).join('').trimEnd();
    recorte = true;
  }
  // Sin la arroba: citar a quien menciona a otra persona —o a @channel— no vuelve a avisar.
  texto = texto.replace(/(^|[^\p{L}\p{N}_@])@(?=\p{L})/gu, '$1');
  if (recorte) texto += '…';
  const quien = autor.replace(/[*\r\n]+/g, ' ').trim();
  return `> **${quien}:** ${texto}`.trimEnd().replaceAll('\n', '\n> ') + '\n\n';
}
