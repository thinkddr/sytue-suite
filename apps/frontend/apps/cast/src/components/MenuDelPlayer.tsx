/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los menús de la barra del reproductor (velocidad, calidad y más opciones): negros como
 * ella y dentro del reproductor, que a pantalla completa es lo único que se ve.
 */
import type { ComponentChildren, JSX } from 'preact';
import { Icon } from '@sytue/ui';

export function MenuDelPlayer({
  rotulo,
  children,
}: {
  rotulo: string;
  children: ComponentChildren;
}): JSX.Element {
  return (
    <div
      role="menu"
      aria-label={rotulo}
      // El reproductor recorta lo que se sale: el menú no pasa de su alto (16:9 de su
      // ancho, menos la barra) y desplaza. En el teléfono son 220 px y no caben ni las
      // siete velocidades.
      class="absolute right-0 bottom-full mb-2 flex max-h-[min(24rem,calc(56.25cqw-4.5rem))] w-max max-w-[min(20rem,calc(100cqw-1rem))] min-w-32 flex-col overflow-y-auto overscroll-contain rounded-md border border-white/15 bg-black/90 py-1 text-sm text-white shadow-lg"
    >
      {children}
    </div>
  );
}

/** Una opción: suelta, o de las que llevan tic (`radio` elige una; `casilla`, sí o no). */
export function Opcion({
  tipo,
  marcada = false,
  alElegir,
  children,
}: {
  tipo?: 'radio' | 'casilla';
  marcada?: boolean;
  alElegir: () => void;
  children: ComponentChildren;
}): JSX.Element {
  return (
    <button
      type="button"
      role={
        tipo === 'radio' ? 'menuitemradio' : tipo === 'casilla' ? 'menuitemcheckbox' : 'menuitem'
      }
      {...(tipo ? { 'aria-checked': marcada } : {})}
      onClick={alElegir}
      class="sytue-focus-ring flex shrink-0 items-center justify-between gap-3 px-3 py-1.5 text-left tabular-nums hover:bg-white/15 pointer-coarse:min-h-[max(44px,2.75rem)]"
    >
      <span class="min-w-0 break-words">{children}</span>
      {marcada ? <Icon name="check" size={16} class="shrink-0" /> : null}
    </button>
  );
}

export function SeparadorDelMenu({ titulo }: { titulo?: string }): JSX.Element {
  return (
    <>
      <div role="separator" class="my-1 shrink-0 border-t border-white/20" />
      {titulo ? <p class="shrink-0 px-3 py-1 text-xs text-white/70">{titulo}</p> : null}
    </>
  );
}
