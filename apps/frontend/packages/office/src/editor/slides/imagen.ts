/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las imágenes de una diapositiva: insertar, reemplazar y poner de fondo pasan todas por
 * aquí, con el mismo tope. Siempre de un fichero que elige la persona, nunca de una
 * dirección.
 */
import { reducirImagen } from '@sytue/ui';

/** Techo del dataURL de una imagen de diapositiva: holgura amplia bajo el
 * 1 MiB del op-body del colab Go (client.go, maxMessageBytes), que transporta
 * TODA la presentación serializada en cada autosave. */
const SLIDE_IMAGE_MAX_CHARS = 700 * 1024;
/** Lado mayor máximo tras la reescala inicial. */
const SLIDE_IMAGE_MAX_SIDE = 1600;

/**
 * Reescala y re-encoda una imagen en cliente hasta que el dataURL baje de
 * ~700 KiB: máx. 1600 px de lado y JPEG q 0,82 (PNG solo si hay transparencia);
 * si no cabe, reduce tamaño y calidad por pasos. `null` = ni al mínimo cabe
 * (el llamante avisa con un toast honesto y NO inserta).
 * Delega en la primitiva compartida `reducirImagen` de @sytue/ui.
 */
export async function encodeSlideImage(file: File): Promise<string | null> {
  const reducida = await reducirImagen(file, {
    maxLado: SLIDE_IMAGE_MAX_SIDE,
    maxBytes: SLIDE_IMAGE_MAX_CHARS,
  });
  return reducida ? reducida.dataUrl : null;
}
