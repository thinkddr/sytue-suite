/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Al cerrar el visor se vuelve a la foto que se estaba mirando, no a la que se pulsó: se
 * abre la 10, se pasa hasta la 80 y sin esto la galería seguía en la 10, con el foco
 * perdido. Las teselas llevan su id en `data-foto-tesela`.
 */
import { enfocarALaVista } from '@sytue/ui';
import { useEffect, useRef } from 'preact/hooks';

/** Enfoca la tesela de esa foto y la trae a la vista lo justo; dice si estaba. */
export function enfocarFoto(id: string): boolean {
  const tesela = [...document.querySelectorAll<HTMLElement>('[data-foto-tesela]')].find(
    (el) => el.dataset.fotoTesela === id,
  );
  if (tesela) enfocarALaVista(tesela);
  return tesela !== undefined;
}

/** `abierta`: el id de la foto que enseña el visor, o `null` cuando está cerrado. */
export function useVolverALaFoto(abierta: string | null): void {
  const ultima = useRef<string | null>(null);
  useEffect(() => {
    if (abierta !== null) {
      ultima.current = abierta;
      return;
    }
    const id = ultima.current;
    ultima.current = null;
    // Tras el commit: el `<dialog>` ya se ha cerrado y ha devuelto el foco a quien lo abrió.
    if (id !== null) enfocarFoto(id);
  }, [abierta]);
}
