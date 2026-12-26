/* SPDX-License-Identifier: Apache-2.0 */
/**
 * La ampliación del visor de imágenes. Gemelo en Fyne: zoomvisor.go, con los mismos casos
 * (testdata/compartido.json).
 */
export const PASOS_ZOOM = [1, 1.5, 2, 3, 4, 6] as const;

/** El paso siguiente (`1`) o el anterior (`-1`) al de ahora, sin salirse. */
export function zoomSiguiente(zoom: number, paso: 1 | -1): number {
  if (paso === 1) return PASOS_ZOOM.find((z) => z > zoom) ?? PASOS_ZOOM.at(-1)!;
  return PASOS_ZOOM.findLast((z) => z < zoom) ?? 1;
}

/** Hasta dónde se puede arrastrar en un eje sin que se vea lo de fuera de la imagen. */
export function acotarArrastre(d: number, ampliada: number, caja: number): number {
  const tope = Math.max(0, (ampliada - caja) / 2);
  return Math.min(tope, Math.max(-tope, d)) || 0;
}
