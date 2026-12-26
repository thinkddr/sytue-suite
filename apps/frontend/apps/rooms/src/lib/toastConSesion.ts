/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los avisos de Rooms con la sesión de la página en cuenta.
 *
 * Con la sesión caída, `client/chatApi.ts` no manda nada y lanza un error de sesión, y
 * cada pantalla que lo recoge decía lo suyo: «No se pudo enviar el mensaje», «No se
 * pudo cargar el hilo»… Parecía que el servicio fallaba, y lo que pasa lo dice ya el
 * aviso de la página (`AvisoDeSesion` en `ChatApp`), con su botón para volver a entrar.
 * Mientras la página no tenga su sesión, los avisos de error se callan; los demás (lo
 * que sí ha salido bien antes de la caída) siguen saliendo.
 */
import { useMemo } from 'preact/hooks';
import { useToast } from '@sytue/ui';
import { estadoDeLaSesion } from '@sytue/shell/sesion';

/** `useToast` que calla los avisos de error mientras la sesión de la página no está bien. */
export function useToastConSesion(): ReturnType<typeof useToast> {
  const toast = useToast();
  return useMemo(
    () => ({
      ...toast,
      notify: (aviso) =>
        aviso.tone === 'danger' && estadoDeLaSesion() !== 'bien' ? '' : toast.notify(aviso),
    }),
    [toast],
  );
}
