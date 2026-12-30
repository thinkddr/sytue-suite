/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El buscador de la galería con las búsquedas recientes debajo. Salen al enfocarlo vacío:
 * escribiendo ya se está buscando, y la lista solo taparía los resultados.
 *
 * El foco no sale del campo: las flechas mueven `aria-activedescendant`, que es lo que
 * espera de un `combobox` quien usa lector de pantalla.
 */
import type { JSX } from 'preact';
import { useId, useState } from 'preact/hooks';
import { Button, cx, Icon, Input } from '@sytue/ui';
import { CAMPO_TACTIL } from '../lib/tactil.js';
import type { T } from '../i18n/index.js';

export function Buscador({
  t,
  id,
  texto,
  recientes,
  alBuscar,
  alConfirmar,
  alBorrarRecientes,
}: {
  t: T;
  id: string;
  texto: string;
  recientes: readonly string[];
  alBuscar: (texto: string) => void;
  /** Intro con algo escrito: esa sí se apunta entre las recientes. */
  alConfirmar: () => void;
  alBorrarRecientes: () => void;
}): JSX.Element {
  const lista = useId();
  const [enfocado, setEnfocado] = useState(false);
  const [cerrada, setCerrada] = useState(false);
  const [activa, setActiva] = useState(-1);
  const abierta = enfocado && !cerrada && texto === '' && recientes.length > 0;
  const elegir = (busqueda: string) => {
    setActiva(-1);
    alBuscar(busqueda);
  };
  const alTeclear = (e: KeyboardEvent) => {
    if (e.key === 'Enter') {
      const elegida = abierta ? recientes[activa] : undefined;
      if (elegida !== undefined) elegir(elegida);
      else if (texto.trim()) alConfirmar();
      return;
    }
    if (!abierta) {
      // Cerrada con Escape, la flecha la vuelve a abrir, como en cualquier desplegable.
      if (e.key === 'ArrowDown' && texto === '') setCerrada(false);
      return;
    }
    if (e.key === 'Escape') {
      e.preventDefault();
      setCerrada(true);
      setActiva(-1);
    } else if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
      e.preventDefault();
      const n = recientes.length;
      const paso = e.key === 'ArrowDown' ? 1 : -1;
      setActiva((i) => (i < 0 ? (paso > 0 ? 0 : n - 1) : (i + paso + n) % n));
    }
  };
  return (
    <div
      // En el teléfono, el ancho de la fila menos el canalón y el menú: son los dos solos.
      class="relative w-[calc(100vw-5.25rem)] min-w-0 md:w-64"
      onFocusIn={() => {
        setEnfocado(true);
        setCerrada(false);
      }}
      onFocusOut={(e) => {
        if (e.relatedTarget instanceof Node && e.currentTarget.contains(e.relatedTarget)) return;
        setEnfocado(false);
        setActiva(-1);
      }}
    >
      <Input
        id={id}
        type="search"
        role="combobox"
        aria-autocomplete="list"
        aria-expanded={abierta}
        aria-controls={abierta ? lista : undefined}
        aria-activedescendant={abierta && activa >= 0 ? `${lista}-${activa}` : undefined}
        value={texto}
        onInput={(e) => alBuscar((e.target as HTMLInputElement).value)}
        onKeyDown={alTeclear}
        placeholder={t('gallery.search')}
        aria-label={t('gallery.search')}
        leadingIcon={<Icon name="search" size={16} />}
        class={CAMPO_TACTIL}
      />
      {abierta ? (
        <div class="border-border bg-surface-raised absolute top-full left-0 z-30 mt-1 w-56 min-w-full rounded-md border py-1 shadow-[var(--shadow-lg)]">
          <p id={`${lista}-rotulo`} class="text-text-muted px-3 py-1 text-xs font-medium">
            {t('gallery.recentSearches')}
          </p>
          <ul id={lista} role="listbox" aria-labelledby={`${lista}-rotulo`}>
            {recientes.map((b, i) => (
              // oxlint-disable-next-line jsx-a11y/click-events-have-key-events, jsx-a11y/interactive-supports-focus -- el teclado va por el campo (aria-activedescendant): Intro busca la activa
              <li
                key={b}
                id={`${lista}-${i}`}
                role="option"
                aria-selected={i === activa}
                class={cx(
                  'hover:bg-bg-subtle flex cursor-pointer items-center gap-2 px-3 py-1.5 text-sm pointer-coarse:min-h-[max(44px,2.75rem)]',
                  i === activa && 'bg-selected',
                )}
                // Sin esto el campo pierde el foco y la lista se va antes del clic.
                onMouseDown={(e) => e.preventDefault()}
                onClick={() => elegir(b)}
              >
                <Icon name="clock" size={14} class="text-text-muted shrink-0" />
                <span class="min-w-0 truncate">{b}</span>
              </li>
            ))}
          </ul>
          <Button
            variant="ghost"
            size="sm"
            class="mx-1 mt-1"
            onMouseDown={(e) => e.preventDefault()}
            onClick={alBorrarRecientes}
          >
            {t('gallery.clearRecent')}
          </Button>
        </div>
      ) : null}
    </div>
  );
}
