/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * MobileEditorChrome — orquesta la experiencia móvil de Sytue Office (<768 px):
 *   - En modo lectura móvil (Docus), oculta la barra de formato y muestra un botón
 *     flotante limpio (`Editar`) en la esquina inferior derecha (OnlyOffice Mobile).
 *   - En modo edición (y sin un panel lateral abierto a pantalla completa), ancla
 *     `MobileFormatDock` abajo y monta `MobileInspectorSheet` al abrir Formato /
 *     Insertar / Más.
 */
import type { JSX } from 'preact';
import { EditorIcon } from '../icons';
import type { EditorContext } from '../types';
import { MobileFormatDock } from './MobileFormatDock';
import { MobileInspectorSheet } from './MobileInspectorSheet';

export function MobileEditorChrome({
  ctx,
  panelOpen,
}: {
  ctx: EditorContext;
  panelOpen?: boolean;
}): JSX.Element {
  const readOnlyMobile = ctx.kind === 'document' && Boolean(ctx.ui.mobileReadMode);

  return (
    <>
      {!panelOpen && !readOnlyMobile && <MobileFormatDock ctx={ctx} />}

      {!panelOpen && readOnlyMobile && !ctx.soloLectura && (
        <button
          type="button"
          aria-label={ctx.t('mobile.editMode')}
          title={ctx.t('mobile.editMode')}
          onClick={() => ctx.setUi({ mobileReadMode: false })}
          class="sytue-no-print bg-primary text-on-primary sytue-focus-ring fixed right-4 bottom-[calc(1rem+var(--sytue-safe-bottom,0px))] z-[var(--z-sticky)] inline-flex h-14 w-14 items-center justify-center rounded-full shadow-[var(--shadow-lg)] transition-transform duration-150 active:scale-95 motion-reduce:transition-none md:hidden"
        >
          <EditorIcon name="pencil" />
        </button>
      )}

      <MobileInspectorSheet ctx={ctx} />
    </>
  );
}
