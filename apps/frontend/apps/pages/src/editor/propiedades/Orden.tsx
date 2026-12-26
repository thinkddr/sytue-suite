/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Subir, bajar y quitar un elemento de una lista (menú, campos). Al mover, el foco se queda en el
 * mismo botón del elemento movido —con el teclado se sube varios puestos sin buscarlo cada vez— y al
 * quitar pasa al vecino, en vez de volver al principio de la página.
 */

import type { JSX } from 'preact';
import { Icon, IconButton } from '@sytue/ui';
import type { Traductor } from '../contexto';

/** La lista con el elemento `i` movido `delta` puestos. */
export function mover<T>(lista: readonly T[], i: number, delta: -1 | 1): T[] {
  const nueva = [...lista];
  const [x] = nueva.splice(i, 1);
  if (x !== undefined) nueva.splice(i + delta, 0, x);
  return nueva;
}

interface OrdenProps {
  t: Traductor;
  nombre: string;
  indice: number;
  total: number;
  onMover: (delta: -1 | 1) => void;
  onQuitar?: () => void;
}

const ENFOCABLE = 'input, button:not(:disabled)';

export function Orden({ t, nombre, indice, total, onMover, onQuitar }: OrdenProps): JSX.Element {
  const alMover = (boton: HTMLButtonElement, delta: -1 | 1) => {
    onMover(delta);
    setTimeout(() => {
      const otro = boton.parentElement?.querySelector<HTMLElement>('button:not(:disabled)');
      (boton.disabled ? otro : boton)?.focus();
    });
  };
  const alQuitar = (boton: HTMLButtonElement) => {
    const li = boton.closest('li');
    const vecino =
      li?.nextElementSibling ?? li?.previousElementSibling ?? li?.parentElement?.parentElement;
    onQuitar?.();
    setTimeout(() => vecino?.querySelector<HTMLElement>(ENFOCABLE)?.focus());
  };
  return (
    <span class="flex shrink-0 items-center">
      <IconButton
        size="sm"
        label={t('editor.pages.move_up', { titulo: nombre })}
        disabled={indice === 0}
        onClick={(e) => alMover(e.currentTarget, -1)}
      >
        <Icon name="chevronUp" size={14} />
      </IconButton>
      <IconButton
        size="sm"
        label={t('editor.pages.move_down', { titulo: nombre })}
        disabled={indice === total - 1}
        onClick={(e) => alMover(e.currentTarget, 1)}
      >
        <Icon name="chevronDown" size={14} />
      </IconButton>
      {onQuitar ? (
        <IconButton
          size="sm"
          tone="danger"
          label={t('editor.remove', { nombre })}
          onClick={(e) => alQuitar(e.currentTarget)}
        >
          <Icon name="trash" size={14} />
        </IconButton>
      ) : null}
    </span>
  );
}
