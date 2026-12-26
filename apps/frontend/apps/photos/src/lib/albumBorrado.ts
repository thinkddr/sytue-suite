/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Borrar un álbum lleva a la lista, que es otra página: ahí es donde se dice «Álbum X
 * borrado». El título viaja en `sessionStorage` y no en la URL, donde se quedaría en el
 * historial y en los registros. Se lee UNA vez: recargar la lista no lo repite.
 */
const CLAVE = 'sytue.fotos.album-borrado';

export function apuntarAlbumBorrado(titulo: string): void {
  try {
    sessionStorage.setItem(CLAVE, titulo);
  } catch {
    // Sin almacenamiento no se dice; el álbum está borrado igual.
  }
}

export function albumRecienBorrado(): string | null {
  try {
    const titulo = sessionStorage.getItem(CLAVE);
    sessionStorage.removeItem(CLAVE);
    return titulo;
  } catch {
    return null;
  }
}
