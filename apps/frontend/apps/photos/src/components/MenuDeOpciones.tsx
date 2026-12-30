/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El «…» de la cabecera de cada vista de Fotos: todo lo que no es mirar fotos vive ahí. Un
 * menú y no una fila de botones, que se llevaba el sitio de la primera fila de fotos.
 */
import type { ComponentChildren, JSX } from 'preact';
import { cx, Dropdown, Icon, IconButton, MenuItem } from '@sytue/ui';

export function MenuDeOpciones({
  rotulo,
  children,
}: {
  rotulo: string;
  children: ComponentChildren;
}): JSX.Element {
  return (
    // `cierraAlElegir`: una acción lo recoge; marcar una opción (`Marcable`) lo deja abierto,
    // para probar varias mirando las fotos.
    <Dropdown
      label={rotulo}
      align="end"
      cierraAlElegir
      trigger={(props) => (
        <IconButton {...props} label={rotulo} size="lg">
          <Icon name="ellipsis" />
        </IconButton>
      )}
    >
      {children}
    </Dropdown>
  );
}

/** Unas opciones del menú, con su rótulo encima. */
export function GrupoDeMenu({
  rotulo,
  children,
}: {
  rotulo: string;
  children: ComponentChildren;
}): JSX.Element {
  return (
    <div role="group" aria-label={rotulo}>
      <p class="text-text-muted px-3 py-1 text-xs font-medium" aria-hidden="true">
        {rotulo}
      </p>
      {children}
    </div>
  );
}

/** Una opción de un menú que está puesta o no. */
export function Marcable({
  puesta,
  unica = false,
  disabled = false,
  onClick,
  children,
}: {
  puesta: boolean;
  /** Es una de varias, y elegirla recoge el menú. */
  unica?: boolean;
  disabled?: boolean;
  onClick: () => void;
  children: ComponentChildren;
}): JSX.Element {
  return (
    <MenuItem
      role={unica ? 'menuitemradio' : 'menuitemcheckbox'}
      aria-checked={puesta}
      disabled={disabled}
      onClick={onClick}
    >
      <span class="min-w-0 flex-1 truncate">{children}</span>
      <Icon name="check" size={14} class={cx('text-primary shrink-0', !puesta && 'invisible')} />
    </MenuItem>
  );
}
