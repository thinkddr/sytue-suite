/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El aviso nativo del navegador al recargar, cerrar o dejar la página, SOLO mientras
 * `activo`: un `beforeunload` permanente hace que el navegador pregunte también cuando
 * no hay nada que perder, y se aprende a decirle que sí sin leerlo.
 */
import { useEffect } from 'preact/hooks';

export function useAvisoAlSalir(activo: boolean): void {
  useEffect(() => {
    if (!activo) return;
    const alSalir = (ev: BeforeUnloadEvent): void => {
      ev.preventDefault();
      // Los navegadores que aún no atienden `preventDefault` piden un valor de retorno;
      // el texto lo ignoran todos y enseñan el suyo.
      ev.returnValue = '';
    };
    window.addEventListener('beforeunload', alSalir);
    return () => window.removeEventListener('beforeunload', alSalir);
  }, [activo]);
}
