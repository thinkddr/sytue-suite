/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La bóveda ya abierta: el proveedor de datos de la bóveda y, dentro, el explorador.
 *
 * En «Compartido» (que vive fuera de la bóveda, ContenidoDrive.tsx) se quita el
 * explorador, pero el proveedor se queda montado. Al desmontarse, el proveedor
 * cierra sus datos (`PrivateDriveBrowser.close()`), que abortan su señal: las
 * subidas que siguieran en cola, la papelera en lote y el ZIP en curso fallaban al
 * pulsar «Compartido» a mitad. Quitar el explorador es lo de siempre: también se
 * vuelve a montar en cada clic del menú (`key` de Shell), y lo que tenía en marcha
 * sigue con la señal del proveedor.
 */
import type { ComponentChildren } from 'preact';
import { PrivateDriveProvider } from '../client/private-browser.js';
import type { PrivateDriveSession } from '../client/private-drive.js';

export function BovedaAbierta({
  session,
  baseURL,
  oculta,
  children,
}: {
  session: PrivateDriveSession;
  baseURL: string;
  /** Se está viendo «Compartido»: fuera el explorador, no el proveedor. */
  oculta: boolean;
  /** El explorador de la bóveda. */
  children: ComponentChildren;
}) {
  return (
    <PrivateDriveProvider session={session} baseURL={baseURL}>
      {oculta ? null : children}
    </PrivateDriveProvider>
  );
}
