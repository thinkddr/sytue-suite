/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El fotograma que se está viendo, como PNG y a su tamaño. El vídeo llega por el proxy de
 * la app (mismo origen), así que el lienzo se puede leer; si algún día llegara de otro
 * sitio sin CORS, el navegador lo bloquea y aquí se distingue, para decirlo tal cual.
 */
import { duracion } from '../lib/formato.js';
import { nombreDeDescarga } from '../lib/conversiones.js';
import { descargar } from './descargar.js';

/** El navegador no deja leer la imagen: el vídeo viene de otro origen. */
export class FotogramaBloqueado extends Error {}

export function fotogramaDe(v: HTMLVideoElement): Promise<Blob> {
  return new Promise((listo, fallo) => {
    const lienzo = document.createElement('canvas');
    lienzo.width = v.videoWidth;
    lienzo.height = v.videoHeight;
    const ctx = lienzo.getContext('2d');
    if (!ctx || !v.videoWidth || v.readyState < 2) {
      fallo(new Error('sin imagen'));
      return;
    }
    try {
      ctx.drawImage(v, 0, 0);
      lienzo.toBlob((b) => (b ? listo(b) : fallo(new Error('sin imagen'))), 'image/png');
    } catch (e) {
      const bloqueado = e instanceof Error && e.name === 'SecurityError';
      fallo(bloqueado ? new FotogramaBloqueado() : new Error('sin imagen', { cause: e }));
    }
  });
}

export async function guardarFotograma(v: HTMLVideoElement, titulo: string): Promise<void> {
  // El minuto, antes de esperar: el vídeo puede seguir sonando.
  const minuto = duracion(v.currentTime * 1000).replaceAll(':', '.');
  descargar(await fotogramaDe(v), nombreDeDescarga(`${titulo} ${minuto}`, '.png'));
}

/** ¿Se puede copiar una imagen en este navegador? */
export const puedeCopiarImagen = (): boolean =>
  typeof ClipboardItem === 'function' && typeof navigator.clipboard?.write === 'function';

export async function copiarFotograma(v: HTMLVideoElement): Promise<void> {
  const imagen = fotogramaDe(v);
  // La promesa DENTRO del `ClipboardItem`: Safari exige escribir en el mismo gesto.
  imagen.catch(() => undefined);
  try {
    await navigator.clipboard.write([new ClipboardItem({ 'image/png': imagen })]);
  } catch (e) {
    await imagen; // si lo que falló fue la imagen, ese es el motivo
    throw e;
  }
}
