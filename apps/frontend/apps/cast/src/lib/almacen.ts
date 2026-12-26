/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que Cast guarda en ESTE dispositivo y por persona: dónde se dejó cada vídeo, los
 * gustos del reproductor, la cola de «Ver después» y las notas. Son comodidades del
 * dispositivo, no datos de la cuenta: `localStorage`, con la persona en la clave (quien
 * comparte el navegador no hereda lo de otra) y sin sincronizar. Sin sesión, nada.
 */

/** Lo mínimo de `Storage` que se usa: los tests ponen uno en memoria. */
export type Almacen = Pick<Storage, 'getItem' | 'setItem'>;

/**
 * `localStorage`, si se deja. En una ventana privada o con los datos del sitio
 * bloqueados, acceder a él lanza: entonces no se recuerda nada.
 */
export function almacenPorDefecto(): Almacen | null {
  try {
    return typeof localStorage === 'undefined' ? null : localStorage;
  } catch {
    return null;
  }
}

const clave = (nombre: string, persona: string): string => `sytue.cast.${nombre}:${persona}`;

/** Lo guardado, sin validar; null sin persona, sin almacén o con basura dentro. */
export function leerDe(
  nombre: string,
  persona: string | null | undefined,
  almacen = almacenPorDefecto(),
): unknown {
  if (!persona || !almacen) return null;
  try {
    const crudo = almacen.getItem(clave(nombre, persona));
    return crudo ? (JSON.parse(crudo) as unknown) : null;
  } catch {
    return null;
  }
}

/** Lo guarda y dice si pudo (cuota llena, sin permiso, sin persona). */
export function guardarEn(
  nombre: string,
  persona: string | null | undefined,
  valor: unknown,
  almacen = almacenPorDefecto(),
): boolean {
  if (!persona || !almacen) return false;
  try {
    almacen.setItem(clave(nombre, persona), JSON.stringify(valor));
    return true;
  } catch {
    return false;
  }
}
