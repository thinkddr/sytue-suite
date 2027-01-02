/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Un sitio de una lista de cosas por revisar: al pulsarlo se va a él. Lo comparten los paneles
 * «Accesibilidad» de Docus, de Diapos y de CertiPDF.
 */
import type { ComponentChildren, JSX } from 'preact';
import { IconButton } from '@sytue/ui';
import { EditorIcon } from '../editor/icons';

export function Hallazgo({
  onIr,
  detalle,
  arreglo,
  children,
}: {
  onIr: () => void;
  /** A la derecha: cuántos, o cómo se llama. */
  detalle?: string | undefined;
  /** Se arregla con un clic: cómo se llama ese botón y lo que hace. */
  arreglo?: { rotulo: string; onArreglar: () => void } | undefined;
  children: ComponentChildren;
}): JSX.Element {
  return (
    <li class={arreglo ? 'flex items-center' : undefined}>
      <button
        type="button"
        class="text-text hover:bg-bg-subtle sytue-focus-ring-inner flex min-h-8 w-full items-center gap-2 rounded-sm px-2 py-1 text-left text-sm pointer-coarse:min-h-[max(44px,2.75rem)]"
        onClick={onIr}
      >
        <span class="truncate">{children}</span>
        {detalle && (
          <span class="text-text-subtle ml-auto max-w-[50%] shrink-0 truncate text-xs">
            {detalle}
          </span>
        )}
      </button>
      {arreglo && (
        <IconButton size="sm" label={arreglo.rotulo} data-arreglo onClick={arreglo.onArreglar}>
          <EditorIcon name="check" size="sm" />
        </IconButton>
      )}
    </li>
  );
}
