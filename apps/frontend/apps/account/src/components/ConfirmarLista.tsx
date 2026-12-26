/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Confirmar algo que afecta a VARIAS cosas, con la lista delante: «se revocarán 12» no
 * dice si entre las doce está la del móvil. Es el `ConfirmDialog` de la suite; `useConfirm`
 * solo admite una frase.
 */
import type { JSX } from 'preact';
import { ConfirmDialog } from '@sytue/ui';

export interface FilaDeLista {
  id: string;
  nombre: string;
  /** Lo que ayuda a reconocerla: la fecha, la IP. */
  detalle?: string;
}

export function ConfirmarLista({
  abierta,
  titulo,
  mensaje,
  filas,
  nota,
  onConfirmar,
  onCerrar,
}: {
  abierta: boolean;
  /** El título y también el botón: dicen lo mismo, que es lo que va a pasar. */
  titulo: string;
  mensaje: string;
  filas: readonly FilaDeLista[];
  nota?: string | undefined;
  onConfirmar: () => void;
  onCerrar: () => void;
}): JSX.Element {
  return (
    <ConfirmDialog
      open={abierta}
      onClose={onCerrar}
      onConfirm={onConfirmar}
      title={titulo}
      confirmLabel={titulo}
      tone="danger"
    >
      <p class="text-text text-sm leading-relaxed">{mensaje}</p>
      <ul class="border-border divide-border-subtle max-h-60 divide-y overflow-y-auto rounded-md border">
        {filas.map((f) => (
          <li key={f.id} class="px-3 py-2">
            <p class="text-sm font-medium break-words">{f.nombre}</p>
            {f.detalle ? <p class="text-text-muted text-xs break-words">{f.detalle}</p> : null}
          </li>
        ))}
      </ul>
      {nota ? <p class="text-text-muted text-sm">{nota}</p> : null}
    </ConfirmDialog>
  );
}
