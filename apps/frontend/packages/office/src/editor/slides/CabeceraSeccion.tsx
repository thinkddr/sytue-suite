/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La cabecera de una sección en el carril de diapositivas: su nombre, cuántas tiene, plegarla
 * y su menú. Sin `acciones` (solo lectura) no hay menú.
 */
import type { JSX } from 'preact';
import { Dropdown, Icon, MenuItem } from '@sytue/ui';
import { useT } from '../context';
import { EditorIcon } from '../icons';

const ANILLO = 'sytue-focus-ring';

export interface AccionesSeccion {
  renombrar: () => void;
  subir: (() => void) | undefined;
  bajar: (() => void) | undefined;
  quitar: (() => void) | undefined;
  quitarTodas: () => void;
}

export function CabeceraSeccion(p: {
  nombre: string;
  n: number;
  plegada: boolean;
  onPlegar: () => void;
  acciones?: AccionesSeccion;
}): JSX.Element {
  const t = useT();
  const a = p.acciones;
  return (
    <div
      data-seccion
      class="text-text-muted flex w-32 shrink-0 items-stretch max-md:w-24 max-md:self-stretch"
    >
      <button
        type="button"
        aria-expanded={!p.plegada}
        title={p.nombre}
        onClick={p.onPlegar}
        class={`hover:bg-bg-subtle hover:text-text flex min-h-7 min-w-0 flex-1 items-center gap-1 rounded-sm px-1 text-xs font-medium transition-colors motion-reduce:transition-none pointer-coarse:min-h-[max(44px,2.75rem)] ${ANILLO}`}
      >
        <span class="shrink-0 [&_svg]:size-3">
          <EditorIcon name={p.plegada ? 'chevronRight' : 'chevronDown'} />
        </span>
        <span class="min-w-0 flex-1 truncate text-start">{p.nombre}</span>
        <span class="text-2xs shrink-0 tabular-nums">{p.n}</span>
      </button>
      {a && (
        <Dropdown
          cierraAlElegir
          align="start"
          label={t('tile.more.label', { title: p.nombre })}
          trigger={({ onClick, ...aria }) => (
            <button
              {...aria}
              type="button"
              onClick={onClick}
              aria-label={t('tile.more.label', { title: p.nombre })}
              title={t('tile.more')}
              class={`hover:bg-bg-subtle hover:text-text grid h-full min-h-7 w-6 shrink-0 place-items-center rounded-sm transition-colors motion-reduce:transition-none ${ANILLO}`}
            >
              <Icon name="ellipsis" size={14} />
            </button>
          )}
        >
          <MenuItem size="sm" onClick={a.renombrar}>
            {t('tile.rename')}
          </MenuItem>
          <MenuItem size="sm" disabled={!a.subir} onClick={() => a.subir?.()}>
            {t('common.moveUp')}
          </MenuItem>
          <MenuItem size="sm" disabled={!a.bajar} onClick={() => a.bajar?.()}>
            {t('common.moveDown')}
          </MenuItem>
          <MenuItem size="sm" disabled={!a.quitar} onClick={() => a.quitar?.()}>
            {t('slides.section.remove')}
          </MenuItem>
          <MenuItem size="sm" onClick={a.quitarTodas}>
            {t('slides.section.removeAll')}
          </MenuItem>
        </Dropdown>
      )}
    </div>
  );
}
