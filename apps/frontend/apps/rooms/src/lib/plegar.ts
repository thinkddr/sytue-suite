/* SPDX-License-Identifier: Apache-2.0 */
/**
 * Plegar un mensaje largo: hasta dónde se enseña antes de «Ver más».
 *
 * Se recorta el TEXTO y no el alto de la caja: así la web y Fyne pliegan por el mismo
 * sitio y nada queda medio cortado. Gemelo en Fyne: `CuerpoPlegado` (plegar.go), con los
 * mismos casos (testdata/compartido.json).
 */

/** A partir de aquí se pliega… */
const LINEAS_LARGO = 16;
const LETRAS_LARGO = 1400;
/** …y hasta aquí se enseña. La diferencia es para no plegar por esconder dos líneas. */
const LINEAS_VISIBLES = 10;
const LETRAS_VISIBLES = 900;

/** El principio del mensaje, o null si se enseña entero. */
export function cuerpoPlegado(cuerpo: string): string | null {
  const lineas = cuerpo.split('\n');
  const letras = Array.from(cuerpo);
  if (lineas.length <= LINEAS_LARGO && letras.length <= LETRAS_LARGO) return null;
  let corto = lineas.slice(0, LINEAS_VISIBLES).join('\n');
  const visibles = Array.from(corto);
  if (visibles.length > LETRAS_VISIBLES) {
    corto = visibles.slice(0, LETRAS_VISIBLES).join('');
    const espacio = Math.max(corto.lastIndexOf(' '), corto.lastIndexOf('\n'));
    if (espacio > 0) corto = corto.slice(0, espacio);
  }
  corto = corto.trimEnd();
  // Un bloque de código a medias se cierra: si no, sus marcas saldrían como texto.
  const abierto = corto.split('```').length % 2 === 0;
  return abierto ? `${corto}\n…\n\`\`\`` : `${corto}…`;
}
