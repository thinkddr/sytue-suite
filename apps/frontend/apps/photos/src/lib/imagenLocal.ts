/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que el navegador hace con una imagen que ya tiene: reducirla o pasarla a PNG para el
 * portapapeles. Es lo único que se puede hacer con una foto cifrada, que el servidor no ve.
 */

/** Los lados de «Descargar reducida»: los de las variantes `previa` y `grande` del servicio. */
export const REDUCIDAS = [
  { lado: 2048, variante: 'previa' },
  { lado: 3200, variante: 'grande' },
] as const;

async function pintar(imagen: Blob, lado: number): Promise<HTMLCanvasElement> {
  const bm = await createImageBitmap(imagen, { imageOrientation: 'from-image' });
  try {
    // Nunca se amplía: una foto más pequeña sale como está.
    const k = Math.min(1, lado / Math.max(bm.width, bm.height));
    const c = document.createElement('canvas');
    c.width = Math.max(1, Math.round(bm.width * k));
    c.height = Math.max(1, Math.round(bm.height * k));
    const ctx = c.getContext('2d')!;
    ctx.imageSmoothingQuality = 'high';
    ctx.drawImage(bm, 0, 0, c.width, c.height);
    return c;
  } finally {
    bm.close();
  }
}

/** Los píxeles de una imagen, reducida a `lado` como mucho. */
export async function planoDeImagen(imagen: Blob, lado: number): Promise<ImageData> {
  const c = await pintar(imagen, lado);
  return c.getContext('2d')!.getImageData(0, 0, c.width, c.height);
}

async function comoBlob(c: HTMLCanvasElement, tipo: string, calidad?: number): Promise<Blob> {
  const b = await new Promise<Blob | null>((ok) => c.toBlob(ok, tipo, calidad));
  if (!b) throw new Error('imagen_no_convertida');
  return b;
}

/** La foto en JPEG con el lado mayor a `lado` como mucho. */
export const reducir = async (imagen: Blob, lado: number): Promise<Blob> =>
  comoBlob(await pintar(imagen, lado), 'image/jpeg', 0.9);

/**
 * Lo que se le manda a Sytue AI de una foto de la bóveda (ADR 0098): el mismo tamaño que
 * la miniatura que mira de las demás, en JPEG y en base64. El original no sale de aquí.
 */
export async function imagenParaIA(imagen: Blob): Promise<string> {
  const bytes = new Uint8Array(await (await reducir(imagen, 512)).arrayBuffer());
  let binario = '';
  for (let i = 0; i < bytes.length; i += 8192)
    binario += String.fromCharCode(...bytes.subarray(i, i + 8192));
  return btoa(binario);
}

/** «IMG_1.heic» → «IMG_1 (2048).jpg»: el tamaño en el nombre, para no confundirla. */
export function nombreReducido(nombre: string, lado: number, tipo = 'image/jpeg'): string {
  const base = nombre.replace(/\.[^.]{1,5}$/, '');
  return `${base} (${lado}).${tipo === 'image/png' ? 'png' : 'jpg'}`;
}

/** Este navegador sabe poner una imagen en el portapapeles. */
export const sabeCopiarImagen = (): boolean =>
  typeof ClipboardItem !== 'undefined' && typeof navigator.clipboard?.write === 'function';

/**
 * Pone la imagen en el portapapeles, en PNG, que es el único formato que todos aceptan.
 * El `ClipboardItem` se crea YA, con la promesa dentro: Safari solo deja escribir durante
 * el gesto, y esperar antes a la foto lo perdería.
 */
export function copiarImagen(pedir: () => Promise<Blob>): Promise<void> {
  const png = pedir().then(async (b) =>
    b.type === 'image/png' ? b : comoBlob(await pintar(b, Infinity), 'image/png'),
  );
  return navigator.clipboard.write([new ClipboardItem({ 'image/png': png })]);
}
