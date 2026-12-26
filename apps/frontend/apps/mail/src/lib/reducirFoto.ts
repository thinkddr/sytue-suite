/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Reducir una foto antes de adjuntarla, en el dispositivo. Al volver a codificarla se van
 * los datos que lleva dentro (dónde se hizo, con qué cámara), y la orientación, que era uno
 * de ellos, queda aplicada.
 *
 * `medidasReducidas` es gemela de `MedidasReducidas` en `apps/fyne/apps/mail/reducir_foto.go`;
 * los casos, en `apps/fyne/apps/mail/testdata/medidas-foto.json`.
 */
const LADO_MAYOR = 2048;
const CALIDAD = 0.82;
/** Por debajo no merece la pena preguntar. */
const FOTO_GRANDE = 1_000_000;

export function medidasReducidas(ancho: number, alto: number): { ancho: number; alto: number } {
  const mayor = Math.max(ancho, alto);
  if (mayor <= LADO_MAYOR) return { ancho, alto };
  const lado = (n: number): number => Math.max(1, Math.round((n * LADO_MAYOR) / mayor));
  return { ancho: lado(ancho), alto: lado(alto) };
}

export const sePuedeReducir = (f: File): boolean =>
  f.size > FOTO_GRANDE && (f.type === 'image/jpeg' || (!f.type && /\.jpe?g$/i.test(f.name)));

/** La foto reducida, con su mismo nombre. Si algo falla, la original: adjuntarla importa más. */
export async function reducirFoto(foto: File): Promise<File> {
  try {
    const mapa = await createImageBitmap(foto, { imageOrientation: 'from-image' });
    const { ancho, alto } = medidasReducidas(mapa.width, mapa.height);
    const lienzo = document.createElement('canvas');
    lienzo.width = ancho;
    lienzo.height = alto;
    lienzo.getContext('2d')!.drawImage(mapa, 0, 0, ancho, alto);
    mapa.close();
    const blob = await new Promise<Blob | null>((listo) =>
      lienzo.toBlob(listo, 'image/jpeg', CALIDAD),
    );
    return blob ? new File([blob], foto.name, { type: 'image/jpeg' }) : foto;
  } catch {
    return foto;
  }
}
