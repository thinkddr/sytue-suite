/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que se cambia de un cuadro de texto (canvas/cuadros.ts): los mismos controles en el grupo de la
 * cinta, que sale con el cursor dentro de uno, y en la hoja del teléfono.
 */
import type { JSX } from 'preact';
import type { EditorContext } from '../../types';
import { ANCHO_MAX, ANCHO_MIN, leerCuadro, cuadroDelCursor } from '../../canvas/cuadros';
import {
  CONTENT_PALETTE,
  FIELD_CLASS,
  HIGHLIGHT_PALETTE,
  RibbonButton,
  RibbonColorSwatch,
  RibbonSelect,
} from '../primitives';

const BORDES = [...CONTENT_PALETTE, 'transparent'] as const;

export function ControlesDeCuadro({ ctx }: { ctx: EditorContext }): JSX.Element | null {
  const { t } = ctx;
  const el = cuadroDelCursor();
  if (!el) return null;
  const c = leerCuadro(el);
  return (
    <>
      <RibbonSelect
        commandId="textBoxAlign"
        width={104}
        value={c.lado}
        options={(['left', 'center', 'right'] as const).map((v) => ({
          value: v,
          label: t(`image.align.${v}`),
        }))}
        onSelect={(v) => ctx.exec('textBoxAlign', v)}
      />
      <input
        class={`${FIELD_CLASS} w-16`}
        type="number"
        min={ANCHO_MIN}
        max={ANCHO_MAX}
        value={c.ancho || Math.round(el.offsetWidth)}
        aria-label={t('image.width')}
        title={t('image.width')}
        disabled={ctx.soloLectura}
        onChange={(e) => ctx.exec('textBoxWidth', e.currentTarget.value)}
      />
      <RibbonColorSwatch
        commandId="textBoxFill"
        icon="highlight"
        color={c.fondo || 'transparent'}
        palette={HIGHLIGHT_PALETTE}
        onPick={(v) => ctx.exec('textBoxFill', v)}
      />
      <RibbonColorSwatch
        commandId="textBoxBorder"
        icon="textColor"
        color={c.borde || 'transparent'}
        palette={BORDES}
        onPick={(v) => ctx.exec('textBoxBorder', v)}
      />
      <RibbonButton
        commandId="textBoxRemove"
        icon="trash"
        onAction={() => ctx.exec('textBoxRemove')}
      />
    </>
  );
}
