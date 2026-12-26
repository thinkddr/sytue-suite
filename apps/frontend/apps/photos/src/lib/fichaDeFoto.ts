/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que la ficha del visor dice de una foto y no viene ya escrito: el tipo, los
 * megapíxeles y los ajustes de la toma, que se leen del principio del original.
 */
import { useEffect, useState } from 'preact/hooks';
import { intlTag, type Locale } from '@sytue/i18n';
import { urlDelOriginal, type Foto } from '../client/photosApi.js';
import { BYTES_DE_CABECERA, leerToma, type Toma } from './exif.js';

/** «JPEG» de `image/jpeg`, «SVG» de `image/svg+xml`; vacío si no se sabe. */
export const tipoDeFoto = (contentType: string): string =>
  (contentType.split(/[;+]/)[0]?.split('/')[1] ?? '').replace(/^x-/, '').trim().toUpperCase();

/** «12» o «8,3»: un decimal por debajo de 10, y nada por debajo de 0,1. */
export function megapixeles(ancho: number, alto: number, locale: Locale): string {
  const mp = (ancho * alto) / 1e6;
  if (mp < 0.1) return '';
  const redondo = mp < 10 ? Math.floor(mp * 10 + 0.5) / 10 : Math.round(mp);
  return new Intl.NumberFormat(intlTag(locale), { maximumFractionDigits: 1 }).format(redondo);
}

/** Lo leído dura lo que la página, también el «no trae»: la ficha se abre foto tras foto. */
const LEIDAS = new Map<string, Toma | null>();

/** El principio del cuerpo, aunque el servidor no entienda `Range` y mande el fichero entero. */
async function principio(r: Response, bytes: number): Promise<Uint8Array> {
  const lector = r.body?.getReader();
  if (!lector) return new Uint8Array(await r.arrayBuffer()).subarray(0, bytes);
  const todo = new Uint8Array(bytes);
  let n = 0;
  while (n < bytes) {
    const { done, value } = await lector.read();
    if (done) break;
    const trozo = value.subarray(0, bytes - n);
    todo.set(trozo, n);
    n += trozo.length;
  }
  void lector.cancel().catch(() => undefined);
  return todo.subarray(0, n);
}

/**
 * Los ajustes con los que se hizo la foto, o `null` mientras llegan, si no los trae o si no
 * se pudieron leer: la fila no sale y no se dice nada. Solo JPEG.
 *
 * `original`: el de una cifrada, ya descifrado; `undefined` mientras no ha llegado. A la
 * cifrada no se le pide nada al servidor.
 */
export function useToma(
  foto: Pick<Foto, 'id' | 'contentType' | 'driveFileId'>,
  activa: boolean,
  privada: boolean,
  original: Blob | undefined,
): Toma | null {
  const [leida, setLeida] = useState<{ id: string; toma: Toma | null } | null>(null);
  const { id, contentType, driveFileId } = foto;
  useEffect(() => {
    if (!activa || contentType !== 'image/jpeg' || LEIDAS.has(id)) return;
    if (privada ? !original : !driveFileId) return;
    const corte = new AbortController();
    const leer = async () => {
      let cabecera: Uint8Array;
      if (privada) {
        cabecera = new Uint8Array(await original!.slice(0, BYTES_DE_CABECERA).arrayBuffer());
      } else {
        const r = await fetch(urlDelOriginal(driveFileId), {
          credentials: 'include',
          headers: { range: `bytes=0-${BYTES_DE_CABECERA - 1}` },
          signal: corte.signal,
        });
        if (!r.ok) return;
        cabecera = await principio(r, BYTES_DE_CABECERA);
      }
      const toma = leerToma(cabecera);
      LEIDAS.set(id, toma);
      if (!corte.signal.aborted) setLeida({ id, toma });
    };
    // Sin conexión o cortada: se vuelve a probar la próxima vez que se abra la ficha.
    void leer().catch(() => undefined);
    return () => corte.abort();
  }, [activa, id, contentType, driveFileId, privada, original]);
  return LEIDAS.get(id) ?? (leida?.id === id ? leida.toma : null);
}
