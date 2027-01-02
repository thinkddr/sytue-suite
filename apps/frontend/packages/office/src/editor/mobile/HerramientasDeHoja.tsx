/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo de Calcus en la hoja del teléfono: los bordes y el giro en «Alineación», los estilos y
 * las herramientas de celda en «Celda», y lo que se ve de la hoja en «Más opciones». Son los
 * comandos de la cinta con el tamaño del dedo. Baja con el editor de hojas (`tipos/hoja`).
 */
import type { JSX } from 'preact';
import { EditorIcon, type EditorIconName } from '../icons';
import { COMANDOS, bloqueo } from '../comandos';
import { BordesDeCelda, EstilosDeCelda, GiroYSangria } from '../ribbon/tabs/InicioSheets';
import { dispatchSheetCommand, readSheetState, type SheetCommand } from '../sheets/mando';
import type { EditorContext } from '../types';
import { SectionLabel, TILE_BTN, ToggleRow } from './piezas';

export interface HojaMovilProps {
  parte: 'alineacion' | 'celda' | 'vista';
  ctx: EditorContext;
  close: () => void;
}

/** Las herramientas de «Celda»: cada una abre su cuadro o actúa sobre la selección. */
const DE_CELDA: readonly { cmd: SheetCommand; icon: EditorIconName }[] = [
  { cmd: 'pastespecial', icon: 'pasteSpecial' },
  { cmd: 'formatPainter', icon: 'formatPainter' },
  { cmd: 'quickanalysis', icon: 'quickAnalysis' },
  { cmd: 'sortmulti', icon: 'sortMulti' },
  { cmd: 'series', icon: 'series' },
  { cmd: 'flashfill', icon: 'flashFill' },
  { cmd: 'consolidate', icon: 'consolidate' },
  { cmd: 'advfilter', icon: 'advFilter' },
  { cmd: 'forecast', icon: 'forecast' },
  { cmd: 'checkbox', icon: 'checkbox' },
  { cmd: 'colstats', icon: 'colStats' },
  { cmd: 'gotospecial', icon: 'pointer' },
];

export function HerramientasDeHoja({ parte, ctx, close }: HojaMovilProps): JSX.Element {
  const { t, soloLectura } = ctx;
  const st = readSheetState();
  /** Las que solo miran siguen vivas en un documento de solo lectura. */
  const apagado = (cmd: SheetCommand): boolean => bloqueo(cmd, { soloLectura }) !== null;
  const ficha = (cmd: SheetCommand, icon: EditorIconName, apagada = false): JSX.Element => (
    <button
      key={cmd}
      type="button"
      class={TILE_BTN}
      disabled={apagada || apagado(cmd)}
      onMouseDown={(e) => e.preventDefault()}
      onClick={() => {
        close();
        dispatchSheetCommand(cmd);
      }}
    >
      <EditorIcon name={icon} />
      <span class="line-clamp-2 break-words">{t(COMANDOS[cmd].labelKey)}</span>
    </button>
  );
  const interruptor = (cmd: SheetCommand, puesto: boolean): JSX.Element => (
    <ToggleRow
      label={t(COMANDOS[cmd].labelKey)}
      checked={puesto}
      disabled={apagado(cmd)}
      onToggle={() => dispatchSheetCommand(cmd)}
    />
  );

  if (parte === 'alineacion') {
    return (
      <fieldset class="m-0 min-w-0 border-0 p-0" disabled={soloLectura}>
        <BordesDeCelda />
        <GiroYSangria style={st?.style ?? {}} />
      </fieldset>
    );
  }
  if (parte === 'celda') {
    return (
      <>
        <fieldset class="m-0 min-w-0 border-0 p-0" disabled={soloLectura}>
          <SectionLabel>{t('sheet.cellStyles')}</SectionLabel>
          <EstilosDeCelda alElegir={close} />
        </fieldset>
        <div>
          <SectionLabel>{t('mobile.tools')}</SectionLabel>
          <div class="grid grid-cols-2 gap-2">{DE_CELDA.map((h) => ficha(h.cmd, h.icon))}</div>
        </div>
      </>
    );
  }
  return (
    <>
      <div class="space-y-1">
        <SectionLabel>{t('group.show')}</SectionLabel>
        {interruptor('showformulas', st?.showFormulas ?? false)}
        {interruptor('crosshair', st?.crosshair ?? false)}
        {interruptor('watch', st?.watching ?? false)}
        {interruptor('split', st?.split ?? false)}
        {interruptor('gridlines', st?.gridlines ?? true)}
        {interruptor('headings', st?.headings ?? true)}
        {interruptor('breakview', st?.breakView ?? false)}
        {interruptor('rowbreak', st?.breaks.row ?? false)}
        {interruptor('colbreak', st?.breaks.col ?? false)}
        <div class="grid grid-cols-2 gap-2">
          {ficha('hidesheet', 'eye', !st?.canHideSheet)}
          {ficha('showsheet', 'eye', !st?.hiddenSheets.length)}
          {ficha('pagesetup', 'pageSetup')}
          {ficha('headerfooter', 'header')}
          {ficha('clearbreaks', 'clearBreaks', !st?.breaks.any)}
          {ficha('print', 'print', ctx.connection === 'offline')}
          {ficha('printselection', 'printSelection', ctx.connection === 'offline')}
        </div>
      </div>
      <div>
        <SectionLabel>{t('sheet.audit')}</SectionLabel>
        <div class="grid grid-cols-2 gap-2">
          {ficha('traceprec', 'tracePrecedents')}
          {ficha('tracedep', 'traceDependents')}
          {ficha('traceclear', 'traceClear', !st?.tracing)}
          {ficha('evalformula', 'evaluate')}
        </div>
      </div>
    </>
  );
}
