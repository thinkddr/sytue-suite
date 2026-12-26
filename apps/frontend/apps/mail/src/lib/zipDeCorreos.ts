/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * «Descargar los seleccionados»: un ZIP con el original de cada mensaje, armado en el
 * dispositivo porque con la bóveda ningún servicio ve esos correos.
 */
import { RutasZip, zipAlmacenado, type EntradaZip } from '@sytue/ui/browser/zip';

/** Más mensajes que estos de una vez no se preparan: tendrían que estar todos en memoria. */
export const TOPE_DESCARGA = 200;

/** `mail-2026-12-24.zip`, con el día de quien lo baja. */
export function nombreDelZipDeCorreos(ahora: Date): string {
  const dos = (n: number): string => String(n).padStart(2, '0');
  return `mail-${ahora.getFullYear()}-${dos(ahora.getMonth() + 1)}-${dos(ahora.getDate())}.zip`;
}

/**
 * De uno en uno, que cada lectura descifra un mensaje entero. `avance` dice por cuál va y
 * devuelve false para dejarlo: entonces no hay ZIP. Si uno no se puede leer, tampoco: a un ZIP
 * al que le falta un correo no se le nota.
 */
export async function zipDeCorreos(
  mensajes: readonly { id: string; subject: string }[],
  sinAsunto: string,
  leer: (mensaje: { id: string; subject: string }) => Promise<Blob>,
  avance: (hechos: number) => boolean,
): Promise<Blob | null> {
  const rutas = new RutasZip();
  const entradas: EntradaZip[] = [];
  for (const m of mensajes) {
    if (!avance(entradas.length + 1)) return null;
    entradas.push({
      ruta: rutas.unica('', `${m.subject.trim() || sinAsunto}.eml`),
      datos: await leer(m),
    });
  }
  const zip = await zipAlmacenado(entradas);
  return avance(entradas.length) ? zip : null;
}
