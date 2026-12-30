/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * MobileFormatDock — barra inferior compacta de formato rápido en móvil (<768 px),
 * inspirada en OnlyOffice Documents Mobile y fiel al sistema de diseño de Sytue:
 *   - Izquierda fija: disparador de hoja de formato (`A`) e insertar (`+`), siempre
 *     alcanzables sin desplazar.
 *   - Derecha desplazable horizontalmente: atajos de alta frecuencia adaptados al
 *     tipo de documento (Docus, Calcus o Diapos), con dianas táctiles ≥44 px y
 *     `onMouseDown preventDefault` para conservar la selección del lienzo.
 */
import type { JSX } from 'preact';
import { useEffect, useState } from 'preact/hooks';
import { cx, mascaraScrollX, Toolbar, useScrollRestante } from '@sytue/ui';
import { EditorIcon } from '../icons';
import type { EditorIconName } from '../icons';
import type { EditorContext } from '../types';
import {
  dispatchSheetCommand,
  readSheetState,
  subscribeSheetState,
  type SheetRibbonState,
} from '../sheets/mando';
import {
  dispatchSlidesCommand,
  dispatchSlidesMobileAction,
  getSlidesMeta,
  subscribeSlidesMeta,
  type SlidesMobileMeta,
} from '../slides/mando';

const DOCK_BTN =
  'inline-flex shrink-0 items-center justify-center rounded-md ' +
  'min-h-[max(44px,2.75rem)] min-w-[max(44px,2.75rem)] ' +
  'transition-colors duration-150 motion-reduce:transition-none ' +
  'disabled:pointer-events-none disabled:opacity-40 sytue-focus-ring';
/** Una tinta y un fondo por estado: con dos clases del mismo tipo manda el orden de la hoja, no el de aquí. */
const DOCK_REPOSO = 'hover:bg-bg-subtle hover:text-text ';

function DockButton(props: {
  icon: EditorIconName;
  label: string;
  active?: boolean;
  disabled?: boolean;
  accent?: boolean;
  onAction: () => void;
}): JSX.Element {
  return (
    <button
      type="button"
      class={cx(
        DOCK_BTN,
        props.active
          ? props.accent
            ? 'bg-primary text-on-primary'
            : 'bg-selected text-text'
          : DOCK_REPOSO + (props.accent ? 'text-text' : 'text-text-muted'),
      )}
      aria-label={props.label}
      title={props.label}
      aria-pressed={props.active ? 'true' : 'false'}
      disabled={props.disabled}
      onMouseDown={(e) => e.preventDefault()}
      onClick={props.onAction}
    >
      <EditorIcon name={props.icon} />
    </button>
  );
}

export function MobileFormatDock({ ctx }: { ctx: EditorContext }): JSX.Element | null {
  const t = ctx.t;
  // Lo que no cabe en la tira lo dice el difuminado de la casa (lib/scrollX): sin barra
  // de desplazamiento en iOS, el botón del canto se cortaba a tijera y nada decía que
  // seguían otros.
  const tira = useScrollRestante<HTMLDivElement>(ctx.kind);
  const ro = ctx.soloLectura;
  const [sheetState, setSheetState] = useState<SheetRibbonState | null>(() =>
    ctx.kind === 'spreadsheet' ? readSheetState() : null,
  );
  const [slidesMeta, setSlidesMeta] = useState<SlidesMobileMeta>(() => getSlidesMeta());

  useEffect(() => {
    if (ctx.kind !== 'spreadsheet') return;
    const sync = (): void => setSheetState(readSheetState());
    sync();
    return subscribeSheetState(sync);
  }, [ctx.kind]);

  useEffect(() => {
    if (ctx.kind !== 'presentation') return;
    const sync = (): void => setSlidesMeta(getSlidesMeta());
    sync();
    return subscribeSlidesMeta(sync);
  }, [ctx.kind]);

  const toggleSheet = (next: 'format' | 'insert'): void => {
    ctx.setUi({ mobileSheet: ctx.ui.mobileSheet === next ? null : next });
  };

  const sheetStyle = sheetState?.style ?? {};

  return (
    <Toolbar
      aria-label={t('mobile.formatBar')}
      class="sytue-no-print border-border bg-surface flex shrink-0 items-center border-t px-1.5 py-1 md:hidden"
    >
      {/* Disparadores fijos de Formato (A) e Insertar (+), siempre accesibles */}
      <div class="flex shrink-0 items-center gap-0.5 pr-1">
        <DockButton
          icon="textColor"
          label={t('mobile.format')}
          active={ctx.ui.mobileSheet === 'format'}
          disabled={ro}
          accent
          onAction={() => toggleSheet('format')}
        />
        <DockButton
          icon="plus"
          label={t('ribbon.tab.insert')}
          active={ctx.ui.mobileSheet === 'insert'}
          disabled={ro}
          accent
          onAction={() => toggleSheet('insert')}
        />
      </div>

      <div aria-hidden="true" class="bg-border mx-1 h-6 w-px shrink-0" />

      {/* Tira desplazable de formato rápido contextual. `tabIndex={0}` + `data-toolbar-skip`
          cumplen WCAG 2.1.1 (`scrollable-region-focusable`) sin entrar en el roving del Toolbar. */}
      <div
        ref={tira.ref}
        data-scroll-x
        data-toolbar-skip
        role="group"
        aria-label={t('mobile.formatBar')}
        // oxlint-disable-next-line jsx-a11y/no-noninteractive-tabindex
        tabIndex={0}
        class={cx(
          'sytue-focus-ring flex min-w-0 flex-1 [scrollbar-width:none] items-center gap-0.5 overflow-x-auto',
          mascaraScrollX(tira.antes, tira.queda),
        )}
      >
        {ctx.kind === 'spreadsheet' ? (
          <>
            <DockButton
              icon="bold"
              label={t('format.bold')}
              active={ctx.fmt.bold}
              disabled={ro}
              onAction={() => dispatchSheetCommand('bold')}
            />
            <DockButton
              icon="italic"
              label={t('format.italic')}
              active={ctx.fmt.italic}
              disabled={ro}
              onAction={() => dispatchSheetCommand('italic')}
            />
            <DockButton
              icon="underline"
              label={t('format.underline')}
              active={sheetStyle.u === true}
              disabled={ro}
              onAction={() => dispatchSheetCommand('style', JSON.stringify({ u: !sheetStyle.u }))}
            />
            <div aria-hidden="true" class="bg-border mx-0.5 h-5 w-px shrink-0" />
            <DockButton
              icon="alignLeft"
              label={t('align.left')}
              disabled={ro}
              onAction={() => dispatchSheetCommand('align', 'left')}
            />
            <DockButton
              icon="alignCenter"
              label={t('align.center')}
              disabled={ro}
              onAction={() => dispatchSheetCommand('align', 'center')}
            />
            <DockButton
              icon="alignRight"
              label={t('align.right')}
              disabled={ro}
              onAction={() => dispatchSheetCommand('align', 'right')}
            />
            <div aria-hidden="true" class="bg-border mx-0.5 h-5 w-px shrink-0" />
            <DockButton
              icon="merge"
              label={t('sheet.merge.center')}
              disabled={ro}
              onAction={() => dispatchSheetCommand('merge', 'center')}
            />
            <DockButton
              icon="table"
              label={t('sheet.borders.all')}
              disabled={ro}
              onAction={() => dispatchSheetCommand('border', 'all')}
            />
            <DockButton
              icon="numFormat"
              label={t('sheet.numberFormat')}
              disabled={ro}
              onAction={() => ctx.setUi({ mobileSheet: 'format' })}
            />
            <DockButton
              icon="rowBelow"
              label={t('table.rowBelow')}
              disabled={ro}
              onAction={() => dispatchSheetCommand('insrow', 'below')}
            />
          </>
        ) : ctx.kind === 'presentation' ? (
          <>
            <DockButton
              icon="bold"
              label={t('format.bold')}
              active={ctx.fmt.bold}
              disabled={ro}
              onAction={() => ctx.exec('bold')}
            />
            <DockButton
              icon="italic"
              label={t('format.italic')}
              active={ctx.fmt.italic}
              disabled={ro}
              onAction={() => ctx.exec('italic')}
            />
            <DockButton
              icon="underline"
              label={t('format.underline')}
              active={ctx.fmt.underline}
              disabled={ro}
              onAction={() => ctx.exec('underline')}
            />
            <div aria-hidden="true" class="bg-border mx-0.5 h-5 w-px shrink-0" />
            <DockButton
              icon="alignLeft"
              label={t('align.left')}
              active={ctx.fmt.align === 'left'}
              disabled={ro}
              onAction={() => ctx.exec('alignLeft')}
            />
            <DockButton
              icon="alignCenter"
              label={t('align.center')}
              active={ctx.fmt.align === 'center'}
              disabled={ro}
              onAction={() => ctx.exec('alignCenter')}
            />
            <DockButton
              icon="alignRight"
              label={t('align.right')}
              active={ctx.fmt.align === 'right'}
              disabled={ro}
              onAction={() => ctx.exec('alignRight')}
            />
            <div aria-hidden="true" class="bg-border mx-0.5 h-5 w-px shrink-0" />
            <DockButton
              icon="textBox"
              label={t('slides.textBox')}
              disabled={ro}
              onAction={() => dispatchSlidesMobileAction('cajaTexto')}
            />
            <DockButton
              icon="objectStyle"
              label={t('slides.object.format')}
              active={slidesMeta.objectOpen}
              disabled={ro}
              onAction={() => dispatchSlidesCommand('objeto')}
            />
            <DockButton
              icon="slideAdd"
              label={t('slides.new')}
              disabled={ro}
              onAction={() => dispatchSlidesCommand('nueva')}
            />
            <DockButton
              icon="comment"
              label={t('slides.notes')}
              active={slidesMeta.notesOpen}
              onAction={() => dispatchSlidesMobileAction('notas')}
            />
          </>
        ) : (
          <>
            <DockButton
              icon="bold"
              label={t('format.bold')}
              active={ctx.fmt.bold}
              disabled={ro}
              onAction={() => ctx.exec('bold')}
            />
            <DockButton
              icon="italic"
              label={t('format.italic')}
              active={ctx.fmt.italic}
              disabled={ro}
              onAction={() => ctx.exec('italic')}
            />
            <DockButton
              icon="underline"
              label={t('format.underline')}
              active={ctx.fmt.underline}
              disabled={ro}
              onAction={() => ctx.exec('underline')}
            />
            <DockButton
              icon="strike"
              label={t('format.strike')}
              active={ctx.fmt.strike}
              disabled={ro}
              onAction={() => ctx.exec('strike')}
            />
            <div aria-hidden="true" class="bg-border mx-0.5 h-5 w-px shrink-0" />
            <DockButton
              icon="alignLeft"
              label={t('align.left')}
              active={ctx.fmt.align === 'left'}
              disabled={ro}
              onAction={() => ctx.exec('alignLeft')}
            />
            <DockButton
              icon="alignCenter"
              label={t('align.center')}
              active={ctx.fmt.align === 'center'}
              disabled={ro}
              onAction={() => ctx.exec('alignCenter')}
            />
            <DockButton
              icon="alignRight"
              label={t('align.right')}
              active={ctx.fmt.align === 'right'}
              disabled={ro}
              onAction={() => ctx.exec('alignRight')}
            />
            <DockButton
              icon="alignJustify"
              label={t('align.justify')}
              active={ctx.fmt.align === 'justify'}
              disabled={ro}
              onAction={() => ctx.exec('alignJustify')}
            />
            <div aria-hidden="true" class="bg-border mx-0.5 h-5 w-px shrink-0" />
            <DockButton
              icon="listBullet"
              label={t('list.bullet')}
              active={ctx.fmt.bullet}
              disabled={ro}
              onAction={() => ctx.exec('listBullet')}
            />
            <DockButton
              icon="listNumber"
              label={t('list.number')}
              active={ctx.fmt.number}
              disabled={ro}
              onAction={() => ctx.exec('listNumber')}
            />
            <DockButton
              icon="checkbox"
              label={t('list.check')}
              active={ctx.fmt.checklist}
              disabled={ro}
              onAction={() => ctx.exec('listCheck')}
            />
            <DockButton
              icon="outdent"
              label={t('indent.decrease')}
              disabled={ro}
              onAction={() => ctx.exec('outdent')}
            />
            <DockButton
              icon="indent"
              label={t('indent.increase')}
              disabled={ro}
              onAction={() => ctx.exec('indent')}
            />
            <DockButton
              icon="clearFormat"
              label={t('format.clear')}
              disabled={ro}
              onAction={() => ctx.exec('clearFormat')}
            />
          </>
        )}
      </div>
    </Toolbar>
  );
}
