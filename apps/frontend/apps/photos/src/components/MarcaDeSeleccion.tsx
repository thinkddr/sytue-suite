/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import type { JSX } from 'preact';
import { cx, Icon } from '@sytue/ui';

/**
 * Un círculo en la esquina de la tesela, como en cualquier galería: se ve de un vistazo
 * cuáles van y cuáles no, sin depender del tinte de la imagen. Sin marcar va al 50 %: con
 * el 30 % que había, sobre una foto clara el disco se quedaba a 2,1:1 de ella y el círculo
 * vacío no se veía.
 */
export function MarcaDeSeleccion({ puesta }: { puesta: boolean }): JSX.Element {
  return (
    <span
      aria-hidden="true"
      class={cx(
        'pointer-events-none absolute top-1.5 left-1.5 grid h-6 w-6 place-items-center rounded-full border-2 border-white shadow-[var(--shadow-sm)] transition-colors duration-150',
        puesta
          ? 'bg-primary text-[var(--sytue-on-primary)]'
          : 'group-hover:border-primary bg-black/50',
      )}
    >
      {puesta ? <Icon name="check" size={16} /> : null}
    </span>
  );
}
