/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La imagen que se elige para un campo de imagen, hasta que se guarda.
 */
import { MAX_PHOTO_BYTES, reducirImagen } from '@sytue/ui';
import type { HuecoDeImagen } from './api';

export interface ImagenElegida {
  /** El fichero, como `data:`. */
  url: string;
  ancho: number;
  alto: number;
}

/** Las que además se saben enseñar antes de guardar. */
export const IMAGENES_DE_CAMPO = 'image/png,image/jpeg,image/webp,image/gif,image/bmp';

/**
 * El fichero elegido, tal cual si cabe en lo que admite el motor (`MaxOperationFileBytes`) y,
 * si no, más pequeño: la foto de un móvil no cabe.
 */
export async function imagenElegida(f: Blob): Promise<ImagenElegida> {
  if (f.size > MAX_PHOTO_BYTES) {
    const r = await reducirImagen(f, { maxLado: 2048, maxBytes: MAX_PHOTO_BYTES });
    if (!r) throw new Error('no cabe');
    return { url: r.dataUrl, ancho: r.ancho, alto: r.alto };
  }
  const mapa = await createImageBitmap(f);
  const { width: ancho, height: alto } = mapa;
  mapa.close();
  return { url: await comoDataURL(f), ancho, alto };
}

/** El fichero como dataURL, para los binarios que viajan en un cuerpo JSON. */
export function comoDataURL(f: Blob): Promise<string> {
  return new Promise((resolver, rechazar) => {
    const lector = new FileReader();
    lector.onload = () =>
      typeof lector.result === 'string'
        ? resolver(lector.result)
        : rechazar(new Error('no se pudo leer el fichero'));
    lector.onerror = () => rechazar(lector.error ?? new Error('no se pudo leer el fichero'));
    lector.readAsDataURL(f);
  });
}

/** Dónde queda en su hueco, desde la esquina de abajo a la izquierda (`Caja` en el motor). */
export function cajaDeImagen(h: HuecoDeImagen, imagen: Pick<ImagenElegida, 'ancho' | 'alto'>) {
  const w = h.en[2] - h.en[0];
  const a = h.en[3] - h.en[1];
  let { ancho, alto } = imagen;
  const cambia =
    h.cuando === 'A' ||
    (h.cuando === 'B' && (ancho > w || alto > a)) ||
    (h.cuando === 'S' && ancho < w && alto < a);
  if (cambia) {
    const escala = Math.min(w / ancho, a / alto);
    ancho = h.deforma ? w : ancho * escala;
    alto = h.deforma ? a : alto * escala;
  }
  return { x: (w - ancho) * h.x, y: (a - alto) * h.y, ancho, alto };
}
