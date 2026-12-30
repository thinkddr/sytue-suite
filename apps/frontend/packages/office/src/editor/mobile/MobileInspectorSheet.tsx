/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * MobileInspectorSheet — hoja inferior con pestañas para móvil (<768 px), fiel al
 * patrón de OnlyOffice Documents Mobile y a las reglas de diseño de Sytue:
 *   - Sin `backdrop-filter`: velo opaco semitransparente `--sytue-overlay` + hoja
 *     opaca `bg-surface` con filete `border-border` y tirador superior `36 × 4 px`.
 *   - Tres modos:
 *       · `format`: pestañas Texto · Párrafo/Alineación · Página/Celda/Diapositiva.
 *       · `insert`: cuadrícula táctil (≥44 px) de objetos insertables por tipo.
 *       · `more`: estado, zoom, vista móvil / modo lectura, paneles y exportación.
 *   - Conserva el foco y la selección del documento (`onMouseDown preventDefault`).
 */
import type { JSX, TargetedEvent } from 'preact';
import { useEffect, useRef, useState } from 'preact/hooks';
import { OFFICE_EXPORTS, officeExportAvailable } from '@sytue/config';
import { cx, Icon, useMobileBack, useToast } from '@sytue/ui';
import { formatNumber } from '@sytue/i18n';
import { puntosDeTalla } from '../valores';
import type { DocKind } from '@sytue/api-clients';
import type { DocsKey } from '../../i18n';
import { GaleriaFormas } from '../GaleriaFormas';
import { EditorIcon } from '../icons';
import type { EditorIconName } from '../icons';
import { getEditorRoot, insertText } from '../canvas/exec';
import { girada, paginaActual, ponerPagina } from '../canvas/ordenesDeSeccion';
import { esEstiloBase, leerEstilos } from '../estilosPropios';
import { clampZoom, MAX_ZOOM, MIN_ZOOM } from '../canvas/metrics';
import { PAGE_SIZES, rotuloDePapel, type PageSizeId } from '../pagedecor';
import { CONTENT_PALETTE, HIGHLIGHT_PALETTE } from '../ribbon/primitives';
import { useLeerImagen } from '../ribbon/BotonImagen';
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
  SLIDE_LAYOUTS,
  SMARTART_LAYOUTS,
  subscribeSlidesMeta,
  type SlidesMobileMeta,
} from '../slides/mando';
import { TRANSICIONES } from '../slides/transiciones';
import { ShareDialog } from '../dialogs/ShareDialog';
import { EfectosDeTexto } from '../ribbon/EfectosDeTexto';
import { EstilosDeTabla } from '../ribbon/EstilosDeTabla';
import { editorCargado } from '../tipos';
import type { Herramienta } from './HerramientasDeDocus';
import { SectionLabel, TILE_BTN, ToggleRow } from './piezas';
import {
  EXPORT_FORMATS,
  type EditorCommand,
  type EditorContext,
  type ExportFormat,
  type PanelId,
} from '../types';

const FONTS = ['Inter', 'Arial', 'Georgia', 'Times New Roman', 'Courier New', 'JetBrains Mono'];
const SHEET_SIZES = [8, 9, 10, 11, 12, 14, 16, 18, 20, 24, 28, 36];
const LINE_HEIGHTS = [1, 1.15, 1.5, 2];

const SLIDE_BG_SWATCHES = [
  'transparent',
  CONTENT_PALETTE[1],
  CONTENT_PALETTE[0],
  CONTENT_PALETTE[3],
  HIGHLIGHT_PALETTE[1],
  HIGHLIGHT_PALETTE[2],
  HIGHLIGHT_PALETTE[3],
];

/** Las herramientas de una tabla dentro de una diapositiva. */
const TABLA_DIAPOS: readonly { cmd: EditorCommand; icon: EditorIconName; key: DocsKey }[] = [
  { cmd: 'tableRowAbove', icon: 'rowAbove', key: 'table.rowAbove' },
  { cmd: 'tableRowBelow', icon: 'rowBelow', key: 'table.rowBelow' },
  { cmd: 'tableColLeft', icon: 'colLeft', key: 'table.colLeft' },
  { cmd: 'tableColRight', icon: 'colRight', key: 'table.colRight' },
  { cmd: 'tableDelRow', icon: 'rowDelete', key: 'table.deleteRows' },
  { cmd: 'tableDelCol', icon: 'colDelete', key: 'table.deleteCols' },
  { cmd: 'tableMergeCells', icon: 'merge', key: 'sheet.merge' },
  { cmd: 'tableSplitCell', icon: 'splitCells', key: 'table.splitCell' },
  { cmd: 'tableDelete', icon: 'trash', key: 'table.delete' },
];

const SLIDE_THEMES: readonly { id: string; key: DocsKey }[] = [
  { id: '', key: 'slides.theme.paper' },
  { id: 'carbon', key: 'slides.theme.charcoal' },
  { id: 'pizarra', key: 'slides.theme.slate' },
  { id: 'arena', key: 'slides.theme.sand' },
  { id: 'menta', key: 'slides.theme.mint' },
  { id: 'cielo', key: 'slides.theme.sky' },
];

const NUMFMT_PRESETS: readonly { id: string; key: DocsKey }[] = [
  { id: 'general', key: 'numfmt.general' },
  { id: 'number', key: 'numfmt.number' },
  { id: 'currency', key: 'numfmt.currency' },
  { id: 'percent', key: 'sheet.mask.percent' },
  { id: 'date', key: 'numfmt.date' },
];

const POSITION_KEY: Record<DocKind, DocsKey> = {
  document: 'status.page',
  spreadsheet: 'status.sheet',
  presentation: 'status.slide',
};

const EXPORT_EXT: Record<DocKind, { odf: string; ooxml: string }> = {
  document: { odf: '.odt', ooxml: '.docx' },
  spreadsheet: { odf: '.ods', ooxml: '.xlsx' },
  presentation: { odf: '.odp', ooxml: '.pptx' },
};

const MAX_IMAGE_CHARS = 1024 * 1024;

const TITULO_DE_HERRAMIENTA: Record<Exclude<Herramienta, 'aspecto'>, DocsKey> = {
  enlace: 'insert.link',
  cuadro: 'slides.textBox',
  marcadores: 'bookmark.title',
  capital: 'dropCap.title',
  portada: 'cover.title',
  simbolos: 'insert.symbol',
  textoATabla: 'table.fromText',
  numero: 'pagenum.format',
  lista: 'list.style',
  borde: 'paragraph.borders',
  papel: 'layout.custom',
  salto: 'layout.sectionBreak',
  lineas: 'lineNumbers.title',
  guiones: 'hyphenation.title',
  ordenar: 'table.sortBy',
  tablaATexto: 'table.toText',
  autocorreccion: 'autocorrect.title',
  seccion: 'section.protect',
  citas: 'bib.style',
};

type FormatTab = 'text' | 'paragraph' | 'context';

const SEG_BTN =
  'inline-flex flex-1 items-center justify-center gap-1.5 rounded-md ' +
  'min-h-[max(44px,2.75rem)] px-2 text-xs font-medium transition-colors duration-150 ' +
  'motion-reduce:transition-none sytue-focus-ring ' +
  'disabled:pointer-events-none disabled:opacity-40';

const CHIP_BTN =
  'inline-flex items-center justify-center gap-1.5 rounded-md border ' +
  'min-h-[max(44px,2.75rem)] px-3 text-xs font-medium transition-colors duration-150 ' +
  'motion-reduce:transition-none sytue-focus-ring ' +
  'disabled:pointer-events-none disabled:opacity-40';

export function MobileInspectorSheet({ ctx }: { ctx: EditorContext }): JSX.Element | null {
  const sheet = ctx.ui.mobileSheet ?? null;
  const open = sheet !== null;
  const t = ctx.t;
  const toast = useToast();
  const ro = ctx.soloLectura;

  const [formatTab, setFormatTab] = useState<FormatTab>('text');
  /** La herramienta de Docus que ocupa la hoja, con su vuelta atrás; null, la hoja normal. */
  const [tool, setTool] = useState<Exclude<Herramienta, 'aspecto'> | null>(null);
  // Sus formularios bajan con el editor de documentos, que ya está si hay folio.
  const Herramientas = editorCargado(ctx.kind)?.Herramientas;
  const Hoja = editorCargado(ctx.kind)?.Hoja;
  const [exporting, setExporting] = useState<ExportFormat | null>(null);
  const [sheetState, setSheetState] = useState<SheetRibbonState | null>(() =>
    ctx.kind === 'spreadsheet' ? readSheetState() : null,
  );
  const [slidesMeta, setSlidesMeta] = useState<SlidesMobileMeta>(() => getSlidesMeta());
  const fileRef = useRef<HTMLInputElement>(null);
  const leerImagen = useLeerImagen();

  const close = (): void => {
    setTool(null);
    ctx.setUi({ mobileSheet: null });
  };

  useMobileBack(open, close);

  useEffect(() => {
    if (!open) return;
    const onKey = (e: KeyboardEvent): void => {
      if (e.key === 'Escape') close();
    };
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [open]);

  useEffect(() => {
    if (ctx.kind !== 'spreadsheet') return;
    const sync = (): void => setSheetState(readSheetState());
    sync();
    return subscribeSheetState(sync);
  }, [ctx.kind, open]);

  useEffect(() => {
    if (ctx.kind !== 'presentation') return;
    const sync = (): void => setSlidesMeta(getSlidesMeta());
    sync();
    return subscribeSlidesMeta(sync);
  }, [ctx.kind, open]);

  if (!open) return null;

  const sheetStyle = sheetState?.style ?? {};
  const isSheet = ctx.kind === 'spreadsheet';
  const isSlides = ctx.kind === 'presentation';
  const isDoc = ctx.kind === 'document';

  const contextTabLabel = isSheet
    ? t('mobile.cell')
    : isSlides
      ? t('group.slide')
      : t('ribbon.tab.layout');

  const secondTabLabel = isSheet ? t('group.alignment') : t('group.paragraph');

  /* ----- Tamaño de fuente (stepper − / +) ----- */
  const currentDocPt = puntosDeTalla(ctx.fmt.size) ?? 12;
  const currentSheetSize = sheetStyle.size ?? 11;
  const currentSheetSizeIdx = Math.max(0, SHEET_SIZES.indexOf(currentSheetSize));

  const stepSize = (delta: -1 | 1): void => {
    if (isSheet) {
      const next =
        SHEET_SIZES[Math.min(SHEET_SIZES.length - 1, Math.max(0, currentSheetSizeIdx + delta))];
      if (next !== undefined) dispatchSheetCommand('style', JSON.stringify({ size: next }));
      return;
    }
    ctx.exec(delta > 0 ? 'fontGrow' : 'fontShrink');
  };

  const pagina = paginaActual(ctx);
  const applyPageSetup = (patch: Partial<typeof pagina>): void => ponerPagina(ctx, patch);

  /** Las formas, en Diapos y en Calcus. */
  const formas = (
    <div>
      <SectionLabel>{t('slides.box.shape')}</SectionLabel>
      <GaleriaFormas
        tactil
        disabled={ro}
        onElegir={(id) => {
          if (isSlides) dispatchSlidesCommand('forma', id);
          else dispatchSheetCommand('shapeadd', id);
          close();
        }}
      />
    </div>
  );

  const onImageSelected = (e: TargetedEvent<HTMLInputElement>): void => {
    const input = e.currentTarget;
    const file = input.files?.[0];
    input.value = '';
    if (!file) return;
    if (!isDoc) {
      leerImagen(file, (src) => {
        if (isSlides) dispatchSlidesCommand('imagen', src);
        else dispatchSheetCommand('imageadd', src);
        close();
      });
      return;
    }
    const reader = new FileReader();
    reader.onload = () => {
      const url = typeof reader.result === 'string' ? reader.result : '';
      if (!url || url.length > MAX_IMAGE_CHARS) {
        toast.notify({ tone: 'warning', title: t('insert.msg.imageMax') });
        return;
      }
      ctx.exec('insertImage', url);
      close();
    };
    reader.onerror = () => toast.notify({ tone: 'danger', title: t('insert.msg.imageReadFailed') });
    reader.readAsDataURL(file);
  };

  const insertPageBreak = (): void => {
    const root = getEditorRoot();
    if (!root) return;
    const brk = document.createElement('div');
    brk.setAttribute('data-page-break', '');
    brk.setAttribute('contenteditable', 'false');
    brk.style.cssText =
      'page-break-after:always;break-after:page;border-top:2px dashed var(--page-rule);margin:1.5em 0';
    const nextP = document.createElement('p');
    nextP.innerHTML = '<br>';
    root.appendChild(brk);
    root.appendChild(nextP);
    root.dispatchEvent(new Event('input', { bubbles: true }));
  };

  const openPanel = (panel: PanelId): void => {
    close();
    ctx.setUi({ panel: ctx.ui.panel === panel ? null : panel, settingsOpen: false });
  };

  const downloadExport = async (format: ExportFormat): Promise<void> => {
    setExporting(format);
    try {
      await ctx.exportAs(format);
    } finally {
      setExporting(null);
    }
  };

  /** El mosaico que abre una herramienta de Docus en esta misma hoja. */
  const mosaico = (
    icon: EditorIconName,
    label: DocsKey,
    cual: NonNullable<typeof tool>,
  ): JSX.Element => (
    <button
      key={cual}
      type="button"
      disabled={ro}
      onMouseDown={(e) => e.preventDefault()}
      onClick={() => setTool(cual)}
      class={TILE_BTN}
    >
      <EditorIcon name={icon} />
      <span class="line-clamp-2 break-words">{t(label)}</span>
    </button>
  );

  /** El mosaico que hace algo en el lienzo de Diapos: se cierra la hoja, que lo taparía. */
  const mosaicoDiapos = (icon: EditorIconName, label: DocsKey, run: () => void): JSX.Element => (
    <button
      key={label}
      type="button"
      disabled={ro}
      onMouseDown={(e) => e.preventDefault()}
      onClick={() => {
        close();
        run();
      }}
      class={TILE_BTN}
    >
      <EditorIcon name={icon} />
      <span class="line-clamp-2 break-words">{t(label)}</span>
    </button>
  );

  const ext = EXPORT_EXT[ctx.kind];
  const EXPORT_LABEL: Record<ExportFormat, string> = {
    pdf: 'PDF',
    html: 'HTML',
    markdown: 'Markdown',
    odf: `ODF (${ext.odf})`,
    ooxml: `OOXML (${ext.ooxml})`,
  };

  const sheetTitle = tool
    ? t(TITULO_DE_HERRAMIENTA[tool])
    : sheet === 'format'
      ? t('mobile.format')
      : sheet === 'insert'
        ? t('ribbon.tab.insert')
        : t('mobile.more');

  return (
    <div
      class="sytue-no-print fixed inset-x-0 top-[var(--sytue-vvy,0px)] z-[var(--z-modal)] flex h-[var(--sytue-vvh,100dvh)] items-end md:hidden"
      role="presentation"
    >
      {/* Velo semitransparente sin backdrop-filter (regla §1.0.1 de docs/design.md) */}
      <div
        class="sytue-fade-in absolute inset-0 bg-[var(--sytue-overlay)]"
        aria-hidden="true"
        onClick={close}
      />

      <div
        role="dialog"
        aria-modal="true"
        aria-label={sheetTitle}
        class="sytue-mobile-sheet-enter border-border bg-surface relative flex max-h-[66dvh] w-full flex-col rounded-t-2xl border-t pb-[max(0.75rem,calc(env(safe-area-inset-bottom)+0.5rem))] shadow-[var(--shadow-xl)]"
      >
        {/* Asa superior de arrastre */}
        <div class="flex shrink-0 justify-center pt-2 pb-1" aria-hidden="true">
          <div class="bg-border-strong h-1 w-9 rounded-full" />
        </div>

        {/* Cabecera de la hoja: pestañas en Formato, o título en Insertar / Más */}
        <div class="border-border flex shrink-0 items-center justify-between gap-2 border-b px-3 pb-2">
          {tool && (
            <button
              type="button"
              aria-label={t('mobile.back')}
              title={t('mobile.back')}
              onMouseDown={(e) => e.preventDefault()}
              onClick={() => setTool(null)}
              class="text-text-muted hover:bg-bg-subtle hover:text-text sytue-focus-ring inline-flex min-h-[max(44px,2.75rem)] min-w-[max(44px,2.75rem)] shrink-0 items-center justify-center rounded-md"
            >
              <EditorIcon name="chevronLeft" />
            </button>
          )}
          {sheet === 'format' && !tool ? (
            <div
              role="tablist"
              aria-label={t('mobile.format')}
              class="bg-bg-subtle flex min-w-0 flex-1 items-center gap-1 rounded-lg p-1"
            >
              {(
                [
                  { id: 'text', label: t('mobile.text') },
                  { id: 'paragraph', label: secondTabLabel },
                  { id: 'context', label: contextTabLabel },
                ] as const
              ).map((tab) => {
                const active = formatTab === tab.id;
                return (
                  <button
                    key={tab.id}
                    type="button"
                    role="tab"
                    aria-selected={active}
                    onMouseDown={(e) => e.preventDefault()}
                    onClick={() => setFormatTab(tab.id)}
                    class={cx(
                      'sytue-focus-ring min-h-[max(44px,2.75rem)] flex-1 truncate rounded-md px-2 text-xs font-medium transition-colors motion-reduce:transition-none',
                      active
                        ? 'bg-surface text-text shadow-[var(--shadow-xs)]'
                        : 'text-text-muted hover:text-text',
                    )}
                  >
                    {tab.label}
                  </button>
                );
              })}
            </div>
          ) : (
            <h2 class="text-text m-0 min-w-0 flex-1 truncate pl-1 text-base font-semibold">
              {sheetTitle}
            </h2>
          )}

          <button
            type="button"
            aria-label={t('rail.close')}
            title={t('rail.close')}
            onMouseDown={(e) => e.preventDefault()}
            onClick={close}
            class="text-text-muted hover:bg-bg-subtle hover:text-text sytue-focus-ring inline-flex min-h-[max(44px,2.75rem)] min-w-[max(44px,2.75rem)] shrink-0 items-center justify-center rounded-md"
          >
            <EditorIcon name="close" />
          </button>
        </div>

        {/* Cuerpo desplazable de la hoja */}
        <div class="min-h-0 flex-1 space-y-4 overflow-y-auto px-4 pt-3 pb-2">
          {tool && Herramientas && (
            <Herramientas cual={tool} ctx={ctx} close={close} aplicarPagina={applyPageSetup} />
          )}

          {/* ==================== FORMATO ==================== */}
          {!tool && sheet === 'format' && formatTab === 'text' && (
            <>
              {/* Familia y tamaño (stepper − N pt +) */}
              <div class="grid grid-cols-[1fr_auto] gap-2">
                <div>
                  <SectionLabel>{t('font.family')}</SectionLabel>
                  <select
                    aria-label={t('font.family')}
                    disabled={ro}
                    value={(isSheet ? sheetStyle.font : ctx.fmt.font) || 'Inter'}
                    onChange={(e) => {
                      const val = e.currentTarget.value;
                      if (isSheet) dispatchSheetCommand('style', JSON.stringify({ font: val }));
                      else ctx.exec('font', val);
                    }}
                    class="border-border bg-bg-subtle text-text sytue-focus-ring min-h-[max(44px,2.75rem)] w-full rounded-lg border px-2.5 text-sm font-medium"
                  >
                    {FONTS.map((f) => (
                      <option key={f} value={f}>
                        {f}
                      </option>
                    ))}
                  </select>
                </div>

                <div>
                  <SectionLabel>{t('font.size')}</SectionLabel>
                  <div class="border-border bg-bg-subtle flex items-center rounded-lg border">
                    <button
                      type="button"
                      aria-label={t('format.fontShrink')}
                      disabled={ro}
                      onMouseDown={(e) => e.preventDefault()}
                      onClick={() => stepSize(-1)}
                      class="text-text-muted hover:text-text sytue-focus-ring inline-flex min-h-[max(44px,2.75rem)] min-w-[max(44px,2.75rem)] items-center justify-center rounded-l-lg"
                    >
                      <EditorIcon name="minus" size="sm" />
                    </button>
                    <span class="text-text min-w-[3.25rem] text-center text-sm font-semibold tabular-nums">
                      {formatNumber(ctx.locale, isSheet ? currentSheetSize : currentDocPt)} pt
                    </span>
                    <button
                      type="button"
                      aria-label={t('format.fontGrow')}
                      disabled={ro}
                      onMouseDown={(e) => e.preventDefault()}
                      onClick={() => stepSize(1)}
                      class="text-text-muted hover:text-text sytue-focus-ring inline-flex min-h-[max(44px,2.75rem)] min-w-[max(44px,2.75rem)] items-center justify-center rounded-r-lg"
                    >
                      <EditorIcon name="plus" size="sm" />
                    </button>
                  </div>
                </div>
              </div>

              {/* Estilos de carácter: B · I · U · S (+ x² / x₂ en Docus) */}
              <div class="bg-bg-subtle flex items-center gap-1 rounded-lg p-1">
                <button
                  type="button"
                  aria-label={t('format.bold')}
                  aria-pressed={ctx.fmt.bold}
                  disabled={ro}
                  onMouseDown={(e) => e.preventDefault()}
                  onClick={() => (isSheet ? dispatchSheetCommand('bold') : ctx.exec('bold'))}
                  class={cx(
                    SEG_BTN,
                    ctx.fmt.bold
                      ? 'bg-selected text-text font-semibold'
                      : 'text-text-muted hover:text-text',
                  )}
                >
                  <EditorIcon name="bold" />
                </button>
                <button
                  type="button"
                  aria-label={t('format.italic')}
                  aria-pressed={ctx.fmt.italic}
                  disabled={ro}
                  onMouseDown={(e) => e.preventDefault()}
                  onClick={() => (isSheet ? dispatchSheetCommand('italic') : ctx.exec('italic'))}
                  class={cx(
                    SEG_BTN,
                    ctx.fmt.italic
                      ? 'bg-selected text-text font-semibold'
                      : 'text-text-muted hover:text-text',
                  )}
                >
                  <EditorIcon name="italic" />
                </button>
                <button
                  type="button"
                  aria-label={t('format.underline')}
                  aria-pressed={isSheet ? sheetStyle.u === true : ctx.fmt.underline}
                  disabled={ro}
                  onMouseDown={(e) => e.preventDefault()}
                  onClick={() =>
                    isSheet
                      ? dispatchSheetCommand('style', JSON.stringify({ u: !sheetStyle.u }))
                      : ctx.exec('underline')
                  }
                  class={cx(
                    SEG_BTN,
                    (isSheet ? sheetStyle.u === true : ctx.fmt.underline)
                      ? 'bg-selected text-text font-semibold'
                      : 'text-text-muted hover:text-text',
                  )}
                >
                  <EditorIcon name="underline" />
                </button>
                <button
                  type="button"
                  aria-label={t('format.strike')}
                  aria-pressed={isSheet ? sheetStyle.s === true : ctx.fmt.strike}
                  disabled={ro}
                  onMouseDown={(e) => e.preventDefault()}
                  onClick={() =>
                    isSheet
                      ? dispatchSheetCommand('style', JSON.stringify({ s: !sheetStyle.s }))
                      : ctx.exec('strike')
                  }
                  class={cx(
                    SEG_BTN,
                    (isSheet ? sheetStyle.s === true : ctx.fmt.strike)
                      ? 'bg-selected text-text font-semibold'
                      : 'text-text-muted hover:text-text',
                  )}
                >
                  <EditorIcon name="strike" />
                </button>
                <button
                  type="button"
                  aria-label={t('format.superscript')}
                  aria-pressed={isSheet ? sheetStyle.sup === true : undefined}
                  disabled={ro}
                  onMouseDown={(e) => e.preventDefault()}
                  onClick={() =>
                    isSheet
                      ? dispatchSheetCommand(
                          'style',
                          JSON.stringify({ sup: !sheetStyle.sup, sub: null }),
                        )
                      : ctx.exec('superscript')
                  }
                  class={cx(
                    SEG_BTN,
                    isSheet && sheetStyle.sup === true
                      ? 'bg-selected text-text font-semibold'
                      : 'text-text-muted hover:text-text',
                  )}
                >
                  <EditorIcon name="superscript" />
                </button>
                <button
                  type="button"
                  aria-label={t('format.subscript')}
                  aria-pressed={isSheet ? sheetStyle.sub === true : undefined}
                  disabled={ro}
                  onMouseDown={(e) => e.preventDefault()}
                  onClick={() =>
                    isSheet
                      ? dispatchSheetCommand(
                          'style',
                          JSON.stringify({ sub: !sheetStyle.sub, sup: null }),
                        )
                      : ctx.exec('subscript')
                  }
                  class={cx(
                    SEG_BTN,
                    isSheet && sheetStyle.sub === true
                      ? 'bg-selected text-text font-semibold'
                      : 'text-text-muted hover:text-text',
                  )}
                >
                  <EditorIcon name="subscript" />
                </button>
              </div>

              {/* Color de texto */}
              <div>
                <SectionLabel>{t('format.textColor')}</SectionLabel>
                <div class="flex flex-wrap gap-2">
                  {CONTENT_PALETTE.map((hex) => (
                    <button
                      key={hex}
                      type="button"
                      aria-label={t('palette.color', { hex })}
                      disabled={ro}
                      onMouseDown={(e) => e.preventDefault()}
                      onClick={() =>
                        isSheet
                          ? dispatchSheetCommand('style', JSON.stringify({ color: hex }))
                          : ctx.exec('color', hex)
                      }
                      class="border-border sytue-focus-ring inline-flex min-h-[max(44px,2.75rem)] min-w-[max(44px,2.75rem)] items-center justify-center rounded-full border p-1"
                    >
                      <span
                        aria-hidden="true"
                        class="border-border block h-6 w-6 rounded-full border"
                        style={{ backgroundColor: hex }}
                      />
                    </button>
                  ))}
                </div>
              </div>

              {/* Color de resaltado / relleno */}
              <div>
                <SectionLabel>
                  {isSheet ? t('format.fillColor') : t('format.highlight')}
                </SectionLabel>
                <div class="flex flex-wrap gap-2">
                  {HIGHLIGHT_PALETTE.map((hex) => (
                    <button
                      key={hex}
                      type="button"
                      aria-label={
                        hex === 'transparent' ? t('palette.none') : t('palette.color', { hex })
                      }
                      disabled={ro}
                      onMouseDown={(e) => e.preventDefault()}
                      onClick={() =>
                        isSheet
                          ? dispatchSheetCommand(
                              'style',
                              JSON.stringify({ fill: hex === 'transparent' ? null : hex }),
                            )
                          : ctx.exec('highlight', hex)
                      }
                      class="border-border sytue-focus-ring inline-flex min-h-[max(44px,2.75rem)] min-w-[max(44px,2.75rem)] items-center justify-center rounded-full border p-1"
                    >
                      {hex === 'transparent' ? (
                        <EditorIcon name="close" size="sm" />
                      ) : (
                        <span
                          aria-hidden="true"
                          class="border-border block h-6 w-6 rounded-full border"
                          style={{ backgroundColor: hex }}
                        />
                      )}
                    </button>
                  ))}
                </div>
              </div>

              <button
                type="button"
                disabled={ro}
                onMouseDown={(e) => e.preventDefault()}
                onClick={() =>
                  isSheet ? dispatchSheetCommand('clearstyle') : ctx.exec('clearFormat')
                }
                class={cx(TILE_BTN, 'w-full justify-center')}
              >
                <EditorIcon name="clearFormat" />
                <span>{t('format.clear')}</span>
              </button>

              {!isSheet && !ro && (
                <div>
                  <SectionLabel>{t('format.textEffects')}</SectionLabel>
                  <EfectosDeTexto ctx={ctx} />
                </div>
              )}

              {Herramientas && !ro && (
                <Herramientas
                  cual="aspecto"
                  ctx={ctx}
                  close={close}
                  aplicarPagina={applyPageSetup}
                />
              )}
            </>
          )}

          {/* ==================== FORMATO › PÁRRAFO (Docus / Diapos) ==================== */}
          {!tool && sheet === 'format' && formatTab === 'paragraph' && !isSheet && (
            <>
              <div>
                <SectionLabel>{t('group.styles')}</SectionLabel>
                <div class="flex flex-wrap gap-1.5">
                  {(
                    [
                      { value: 'p', key: 'style.normal' },
                      { value: 'h1', key: 'style.h1' },
                      { value: 'h2', key: 'style.h2' },
                      { value: 'h3', key: 'style.h3' },
                      ...(isDoc
                        ? ([
                            { value: 'h4', key: 'style.h4' },
                            { value: 'h5', key: 'style.h5' },
                            { value: 'h6', key: 'style.h6' },
                            { value: 'title', key: 'slides.layout.title' },
                            { value: 'subtitle', key: 'style.subtitle' },
                            { value: 'blockquote', key: 'style.quote' },
                          ] as const)
                        : []),
                    ] as const
                  )
                    .map((st) => ({ value: st.value as string, nombre: t(st.key) }))
                    .concat(
                      leerEstilos(ctx.fmt.styles)
                        .filter((s) => !esEstiloBase(s.id))
                        .map((s) => ({ value: s.id, nombre: s.name })),
                    )
                    .map((st) => {
                      const active =
                        (ctx.fmt.heading || 'p') === st.value || ctx.fmt.textStyle === st.value;
                      return (
                        <button
                          key={st.value}
                          type="button"
                          aria-pressed={active}
                          disabled={ro}
                          onMouseDown={(e) => e.preventDefault()}
                          onClick={() =>
                            ctx.exec(
                              /^(?:p|h[1-6]|blockquote)$/.test(st.value)
                                ? 'heading'
                                : 'paragraphStyle',
                              st.value,
                            )
                          }
                          class={cx(
                            CHIP_BTN,
                            active
                              ? 'border-primary bg-selected text-text'
                              : 'border-border bg-bg-subtle text-text-muted hover:text-text',
                          )}
                        >
                          {st.nombre}
                        </button>
                      );
                    })}
                </div>
                {isDoc && (
                  <button
                    type="button"
                    disabled={ro}
                    onClick={() => ctx.setUi({ mobileSheet: null, estilos: true })}
                    class={cx(TILE_BTN, 'mt-2 w-full justify-center')}
                  >
                    <EditorIcon name="customStyles" />
                    <span>{t('style.custom')}</span>
                  </button>
                )}
              </div>

              <div>
                <SectionLabel>{t('group.alignment')}</SectionLabel>
                <div class="bg-bg-subtle flex items-center gap-1 rounded-lg p-1">
                  {(
                    [
                      { id: 'left', cmd: 'alignLeft', icon: 'alignLeft', key: 'align.left' },
                      {
                        id: 'center',
                        cmd: 'alignCenter',
                        icon: 'alignCenter',
                        key: 'align.center',
                      },
                      { id: 'right', cmd: 'alignRight', icon: 'alignRight', key: 'align.right' },
                      {
                        id: 'justify',
                        cmd: 'alignJustify',
                        icon: 'alignJustify',
                        key: 'align.justify',
                      },
                    ] as const
                  ).map((al) => {
                    const active = ctx.fmt.align === al.id;
                    return (
                      <button
                        key={al.id}
                        type="button"
                        aria-label={t(al.key)}
                        aria-pressed={active}
                        disabled={ro}
                        onMouseDown={(e) => e.preventDefault()}
                        onClick={() => ctx.exec(al.cmd)}
                        class={cx(
                          SEG_BTN,
                          active ? 'bg-selected text-text' : 'text-text-muted hover:text-text',
                        )}
                      >
                        <EditorIcon name={al.icon} />
                      </button>
                    );
                  })}
                </div>
              </div>

              <div class="grid grid-cols-2 gap-2">
                <div>
                  <SectionLabel>{t('list.bullet')}</SectionLabel>
                  <div class="bg-bg-subtle flex items-center gap-1 rounded-lg p-1">
                    <button
                      type="button"
                      aria-label={t('list.bullet')}
                      aria-pressed={ctx.fmt.bullet}
                      disabled={ro}
                      onMouseDown={(e) => e.preventDefault()}
                      onClick={() => ctx.exec('listBullet')}
                      class={cx(
                        SEG_BTN,
                        ctx.fmt.bullet
                          ? 'bg-selected text-text'
                          : 'text-text-muted hover:text-text',
                      )}
                    >
                      <EditorIcon name="listBullet" />
                    </button>
                    <button
                      type="button"
                      aria-label={t('list.number')}
                      aria-pressed={ctx.fmt.number}
                      disabled={ro}
                      onMouseDown={(e) => e.preventDefault()}
                      onClick={() => ctx.exec('listNumber')}
                      class={cx(
                        SEG_BTN,
                        ctx.fmt.number
                          ? 'bg-selected text-text'
                          : 'text-text-muted hover:text-text',
                      )}
                    >
                      <EditorIcon name="listNumber" />
                    </button>
                    {isDoc && (
                      <button
                        type="button"
                        aria-label={t('list.check')}
                        aria-pressed={ctx.fmt.checklist}
                        disabled={ro}
                        onMouseDown={(e) => e.preventDefault()}
                        onClick={() => ctx.exec('listCheck')}
                        class={cx(
                          SEG_BTN,
                          ctx.fmt.checklist
                            ? 'bg-selected text-text'
                            : 'text-text-muted hover:text-text',
                        )}
                      >
                        <EditorIcon name="checkbox" />
                      </button>
                    )}
                  </div>
                </div>

                <div>
                  <SectionLabel>{t('layout.indent')}</SectionLabel>
                  <div class="bg-bg-subtle flex items-center gap-1 rounded-lg p-1">
                    <button
                      type="button"
                      aria-label={t('indent.decrease')}
                      disabled={ro}
                      onMouseDown={(e) => e.preventDefault()}
                      onClick={() => ctx.exec('outdent')}
                      class={cx(SEG_BTN, 'text-text-muted hover:text-text')}
                    >
                      <EditorIcon name="outdent" />
                    </button>
                    <button
                      type="button"
                      aria-label={t('indent.increase')}
                      disabled={ro}
                      onMouseDown={(e) => e.preventDefault()}
                      onClick={() => ctx.exec('indent')}
                      class={cx(SEG_BTN, 'text-text-muted hover:text-text')}
                    >
                      <EditorIcon name="indent" />
                    </button>
                  </div>
                </div>
              </div>

              <div>
                <SectionLabel>{t('paragraph.lineHeight')}</SectionLabel>
                <div class="bg-bg-subtle flex items-center gap-1 rounded-lg p-1">
                  {LINE_HEIGHTS.map((lh) => (
                    <button
                      key={lh}
                      type="button"
                      disabled={ro}
                      onMouseDown={(e) => e.preventDefault()}
                      onClick={() => ctx.exec('lineHeight', String(lh))}
                      class={cx(SEG_BTN, 'text-text hover:bg-selected tabular-nums')}
                    >
                      {formatNumber(ctx.locale, lh)}
                    </button>
                  ))}
                </div>
              </div>

              {isDoc && (
                <div class="grid grid-cols-2 gap-2">
                  {mosaico('listNumber', 'list.style', 'lista')}
                  {mosaico('pageBorder', 'paragraph.borders', 'borde')}
                </div>
              )}
            </>
          )}

          {/* ==================== FORMATO › ALINEACIÓN Y BORDES (Calcus) ==================== */}
          {!tool && sheet === 'format' && formatTab === 'paragraph' && isSheet && (
            <>
              <div>
                <SectionLabel>{t('group.alignment')}</SectionLabel>
                <div class="bg-bg-subtle flex items-center gap-1 rounded-lg p-1">
                  {(
                    [
                      { id: 'left', icon: 'alignLeft', key: 'align.left' },
                      { id: 'center', icon: 'alignCenter', key: 'align.center' },
                      { id: 'right', icon: 'alignRight', key: 'align.right' },
                    ] as const
                  ).map((al) => (
                    <button
                      key={al.id}
                      type="button"
                      aria-label={t(al.key)}
                      disabled={ro}
                      onMouseDown={(e) => e.preventDefault()}
                      onClick={() => dispatchSheetCommand('align', al.id)}
                      class={cx(SEG_BTN, 'text-text hover:bg-selected')}
                    >
                      <EditorIcon name={al.icon} />
                    </button>
                  ))}
                </div>
              </div>

              <div>
                <SectionLabel>{t('sheet.valign')}</SectionLabel>
                <div class="bg-bg-subtle flex items-center gap-1 rounded-lg p-1">
                  {(
                    [
                      { id: 'top', key: 'sheet.valign.top' },
                      { id: 'middle', key: 'sheet.valign.middle' },
                      { id: 'bottom', key: 'sheet.valign.bottom' },
                    ] as const
                  ).map((v) => {
                    const active = (sheetStyle.valign ?? 'middle') === v.id;
                    return (
                      <button
                        key={v.id}
                        type="button"
                        aria-pressed={active}
                        disabled={ro}
                        onMouseDown={(e) => e.preventDefault()}
                        onClick={() =>
                          dispatchSheetCommand('style', JSON.stringify({ valign: v.id }))
                        }
                        class={cx(
                          SEG_BTN,
                          active ? 'bg-selected text-text' : 'text-text-muted hover:text-text',
                        )}
                      >
                        {t(v.key)}
                      </button>
                    );
                  })}
                </div>
              </div>

              <ToggleRow
                label={t('sheet.wrapText')}
                checked={sheetStyle.wrap === true}
                disabled={ro}
                onToggle={() =>
                  dispatchSheetCommand(
                    'style',
                    JSON.stringify(sheetStyle.wrap ? { wrap: null } : { wrap: true, shrink: null }),
                  )
                }
              />

              {Hoja && <Hoja parte="alineacion" ctx={ctx} close={close} />}

              <div>
                <SectionLabel>{t('group.merge')}</SectionLabel>
                <div class="grid grid-cols-2 gap-2">
                  <button
                    type="button"
                    disabled={ro}
                    onMouseDown={(e) => e.preventDefault()}
                    onClick={() => dispatchSheetCommand('merge', 'center')}
                    class={TILE_BTN}
                  >
                    <EditorIcon name="merge" />
                    <span class="line-clamp-2 break-words">{t('sheet.merge.center')}</span>
                  </button>
                  <button
                    type="button"
                    disabled={ro}
                    onMouseDown={(e) => e.preventDefault()}
                    onClick={() => dispatchSheetCommand('merge', 'unmerge')}
                    class={TILE_BTN}
                  >
                    <EditorIcon name="splitCells" />
                    <span class="line-clamp-2 break-words">{t('sheet.unmerge')}</span>
                  </button>
                </div>
              </div>
            </>
          )}

          {/* ==================== FORMATO › CONTEXTUAL (3.ª pestaña) ==================== */}
          {!tool && sheet === 'format' && formatTab === 'context' && isDoc && (
            <>
              <div class="space-y-1">
                <ToggleRow
                  label={t('mobile.viewMode')}
                  checked={Boolean(ctx.ui.mobileView)}
                  onToggle={() => ctx.setUi({ mobileView: !ctx.ui.mobileView })}
                />
                <ToggleRow
                  label={t('mobile.readMode')}
                  checked={Boolean(ctx.ui.mobileReadMode)}
                  onToggle={() => {
                    const next = !ctx.ui.mobileReadMode;
                    ctx.setUi({ mobileReadMode: next, mobileSheet: null });
                  }}
                />
              </div>

              <div>
                <SectionLabel>{t('layout.margins')}</SectionLabel>
                <div class="bg-bg-subtle flex items-center gap-1 rounded-lg p-1">
                  {(
                    [
                      { value: 48, key: 'layout.margins.narrow' },
                      { value: 96, key: 'layout.margins.normal' },
                      { value: 128, key: 'layout.margins.wide' },
                    ] as const
                  ).map((m) => (
                    <button
                      key={m.value}
                      type="button"
                      aria-pressed={pagina.margin === m.value}
                      disabled={ro}
                      onMouseDown={(e) => e.preventDefault()}
                      onClick={() => applyPageSetup({ margin: m.value, margins: undefined })}
                      class={cx(
                        SEG_BTN,
                        pagina.margin === m.value
                          ? 'bg-selected text-text'
                          : 'text-text-muted hover:text-text',
                      )}
                    >
                      {t(m.key)}
                    </button>
                  ))}
                </div>
              </div>

              <div>
                <SectionLabel>{t('layout.orientation')}</SectionLabel>
                <div class="bg-bg-subtle flex items-center gap-1 rounded-lg p-1">
                  <button
                    type="button"
                    aria-pressed={!pagina.landscape}
                    disabled={ro}
                    onMouseDown={(e) => e.preventDefault()}
                    onClick={() => applyPageSetup(girada(pagina, false))}
                    class={cx(
                      SEG_BTN,
                      !pagina.landscape
                        ? 'bg-selected text-text'
                        : 'text-text-muted hover:text-text',
                    )}
                  >
                    <EditorIcon name="pagePortrait" size="sm" />
                    <span class="truncate">{t('layout.orientation.portrait')}</span>
                  </button>
                  <button
                    type="button"
                    aria-pressed={pagina.landscape}
                    disabled={ro}
                    onMouseDown={(e) => e.preventDefault()}
                    onClick={() => applyPageSetup(girada(pagina, true))}
                    class={cx(
                      SEG_BTN,
                      pagina.landscape
                        ? 'bg-selected text-text'
                        : 'text-text-muted hover:text-text',
                    )}
                  >
                    <EditorIcon name="pageLandscape" size="sm" />
                    <span class="truncate">{t('layout.orientation.landscape')}</span>
                  </button>
                </div>
              </div>

              <div>
                <SectionLabel>{t('layout.size')}</SectionLabel>
                <div class="flex flex-wrap gap-1.5">
                  {(Object.keys(PAGE_SIZES) as PageSizeId[]).map((id) => {
                    const activo = !pagina.width && (pagina.size ?? 'a4') === id;
                    return (
                      <button
                        key={id}
                        type="button"
                        aria-pressed={activo}
                        disabled={ro}
                        onMouseDown={(e) => e.preventDefault()}
                        onClick={() =>
                          applyPageSetup({ size: id, width: undefined, height: undefined })
                        }
                        class={cx(
                          CHIP_BTN,
                          activo
                            ? 'border-primary bg-selected text-text'
                            : 'border-border bg-bg-subtle text-text-muted hover:text-text',
                        )}
                      >
                        {rotuloDePapel(id, t)}
                      </button>
                    );
                  })}
                </div>
              </div>
              <div class="grid grid-cols-2 gap-2">
                {mosaico('pageSize', 'layout.custom', 'papel')}
                {mosaico('sectionBreak', 'layout.sectionBreak', 'salto')}
                {mosaico('lineNumbers', 'lineNumbers.title', 'lineas')}
                {mosaico('hyphenation', 'hyphenation.title', 'guiones')}
              </div>

              {ctx.fmt.inTable && (
                <div>
                  <SectionLabel>{t('insert.table')}</SectionLabel>
                  <div class="grid grid-cols-2 gap-2">
                    <button
                      type="button"
                      disabled={ro}
                      onMouseDown={(e) => e.preventDefault()}
                      onClick={() => ctx.exec('tableRowBelow')}
                      class={TILE_BTN}
                    >
                      <EditorIcon name="rowBelow" />
                      <span class="line-clamp-2 break-words">{t('table.rowBelow')}</span>
                    </button>
                    <button
                      type="button"
                      disabled={ro}
                      onMouseDown={(e) => e.preventDefault()}
                      onClick={() => ctx.exec('tableColRight')}
                      class={TILE_BTN}
                    >
                      <EditorIcon name="colRight" />
                      <span class="line-clamp-2 break-words">{t('table.colRight')}</span>
                    </button>
                    <button
                      type="button"
                      disabled={ro}
                      onMouseDown={(e) => e.preventDefault()}
                      onClick={() => ctx.exec('tableDelRow')}
                      class={TILE_BTN}
                    >
                      <EditorIcon name="trash" />
                      <span class="line-clamp-2 break-words">{t('table.deleteRows')}</span>
                    </button>
                    <button
                      type="button"
                      disabled={ro}
                      onMouseDown={(e) => e.preventDefault()}
                      onClick={() => ctx.exec('tableDelete')}
                      class={TILE_BTN}
                    >
                      <EditorIcon name="trash" />
                      <span class="line-clamp-2 break-words">{t('table.delete')}</span>
                    </button>
                    {mosaico('sortAsc', 'table.sortBy', 'ordenar')}
                    {mosaico('tableText', 'table.toText', 'tablaATexto')}
                  </div>
                </div>
              )}
              {ctx.fmt.inTable && !ro && (
                <div>
                  <SectionLabel>{t('data.table.style')}</SectionLabel>
                  <EstilosDeTabla ctx={ctx} />
                </div>
              )}
            </>
          )}

          {!tool && sheet === 'format' && formatTab === 'context' && isSheet && (
            <>
              <div>
                <SectionLabel>{t('sheet.numberFormat')}</SectionLabel>
                <div class="flex flex-wrap gap-1.5">
                  {NUMFMT_PRESETS.map((nf) => {
                    const active = (sheetState?.numFmt.id ?? 'general') === nf.id;
                    return (
                      <button
                        key={nf.id}
                        type="button"
                        aria-pressed={active}
                        disabled={ro}
                        onMouseDown={(e) => e.preventDefault()}
                        onClick={() => dispatchSheetCommand('numfmt', nf.id)}
                        class={cx(
                          CHIP_BTN,
                          active
                            ? 'border-primary bg-selected text-text'
                            : 'border-border bg-bg-subtle text-text-muted hover:text-text',
                        )}
                      >
                        {t(nf.key)}
                      </button>
                    );
                  })}
                </div>
              </div>

              <div class="grid grid-cols-2 gap-2">
                <button
                  type="button"
                  disabled={ro}
                  onMouseDown={(e) => e.preventDefault()}
                  onClick={() => dispatchSheetCommand('decimals', '-1')}
                  class={TILE_BTN}
                >
                  <EditorIcon name="decimalLess" />
                  <span class="line-clamp-2 break-words">{t('sheet.decimals.decrease')}</span>
                </button>
                <button
                  type="button"
                  disabled={ro}
                  onMouseDown={(e) => e.preventDefault()}
                  onClick={() => dispatchSheetCommand('decimals', '+1')}
                  class={TILE_BTN}
                >
                  <EditorIcon name="decimalMore" />
                  <span class="line-clamp-2 break-words">{t('sheet.decimals.increase')}</span>
                </button>
              </div>

              <div>
                <SectionLabel>{t('group.cells')}</SectionLabel>
                <div class="grid grid-cols-2 gap-2">
                  <button
                    type="button"
                    disabled={ro}
                    onMouseDown={(e) => e.preventDefault()}
                    onClick={() => dispatchSheetCommand('sort', 'asc')}
                    class={TILE_BTN}
                  >
                    <EditorIcon name="sortAsc" />
                    <span class="line-clamp-2 break-words">{t('data.sortAsc')}</span>
                  </button>
                  <button
                    type="button"
                    disabled={ro}
                    onMouseDown={(e) => e.preventDefault()}
                    onClick={() => dispatchSheetCommand('sort', 'desc')}
                    class={TILE_BTN}
                  >
                    <EditorIcon name="sortDesc" />
                    <span class="line-clamp-2 break-words">{t('data.sortDesc')}</span>
                  </button>
                  <button
                    type="button"
                    disabled={ro}
                    onMouseDown={(e) => e.preventDefault()}
                    onClick={() => dispatchSheetCommand('autofilter')}
                    class={TILE_BTN}
                  >
                    <EditorIcon name="filter" />
                    <span class="line-clamp-2 break-words">{t('data.autofilter')}</span>
                  </button>
                  <button
                    type="button"
                    disabled={ro}
                    onMouseDown={(e) => e.preventDefault()}
                    onClick={() => dispatchSheetCommand('freeze', '0,1')}
                    class={TILE_BTN}
                  >
                    <EditorIcon name="freeze" />
                    <span class="line-clamp-2 break-words">{t('data.freezePanes')}</span>
                  </button>
                </div>
              </div>
              {Hoja && <Hoja parte="celda" ctx={ctx} close={close} />}
            </>
          )}

          {!tool && sheet === 'format' && formatTab === 'context' && isSlides && (
            <>
              <div class="grid grid-cols-2 gap-2">
                {mosaicoDiapos('objectStyle', 'slides.object.format', () =>
                  dispatchSlidesCommand('objeto'),
                )}
                {mosaicoDiapos(
                  'formatPainter',
                  slidesMeta.painter ? 'slides.painter.on' : 'format.painter',
                  () => dispatchSlidesCommand('formatPainter'),
                )}
                {mosaicoDiapos('replaceImage', 'slides.bgImage', () =>
                  dispatchSlidesMobileAction('imagenFondo', 'elegir'),
                )}
                {slidesMeta.backgroundImage &&
                  mosaicoDiapos('close', 'slides.bgImage.remove', () =>
                    dispatchSlidesMobileAction('imagenFondo'),
                  )}
              </div>

              {ctx.fmt.inTable && (
                <div>
                  <SectionLabel>{t('insert.table')}</SectionLabel>
                  <div class="grid grid-cols-2 gap-2">
                    {TABLA_DIAPOS.map((it) => (
                      <button
                        key={it.cmd}
                        type="button"
                        disabled={ro}
                        onMouseDown={(e) => e.preventDefault()}
                        onClick={() => ctx.exec(it.cmd)}
                        class={TILE_BTN}
                      >
                        <EditorIcon name={it.icon} />
                        <span class="line-clamp-2 break-words">{t(it.key)}</span>
                      </button>
                    ))}
                  </div>
                </div>
              )}
              {ctx.fmt.inTable && !ro && (
                <div>
                  <SectionLabel>{t('data.table.style')}</SectionLabel>
                  <EstilosDeTabla ctx={ctx} />
                </div>
              )}

              <div>
                <SectionLabel>{t('slides.layout')}</SectionLabel>
                <div class="grid grid-cols-3 gap-2">
                  {SLIDE_LAYOUTS.map((l) => (
                    <button
                      key={l.id}
                      type="button"
                      disabled={ro}
                      onMouseDown={(e) => e.preventDefault()}
                      onClick={() => dispatchSlidesCommand('disposicion', l.id)}
                      class={cx(
                        CHIP_BTN,
                        'border-border bg-bg-subtle text-text hover:bg-selected text-center',
                      )}
                    >
                      <span class="line-clamp-2 break-words">{t(l.labelKey)}</span>
                    </button>
                  ))}
                </div>
              </div>

              <div>
                <SectionLabel>{t('slides.background')}</SectionLabel>
                <div class="flex flex-wrap gap-2">
                  {SLIDE_BG_SWATCHES.map((hex) => (
                    <button
                      key={hex}
                      type="button"
                      aria-label={
                        hex === 'transparent' ? t('palette.none') : t('palette.color', { hex })
                      }
                      aria-pressed={slidesMeta.background === hex}
                      disabled={ro}
                      onMouseDown={(e) => e.preventDefault()}
                      onClick={() => dispatchSlidesMobileAction('fondo', hex)}
                      class={cx(
                        'sytue-focus-ring inline-flex min-h-[max(44px,2.75rem)] min-w-[max(44px,2.75rem)] items-center justify-center rounded-full border p-1',
                        slidesMeta.background === hex
                          ? 'border-primary ring-primary ring-1'
                          : 'border-border',
                      )}
                    >
                      {hex === 'transparent' ? (
                        <EditorIcon name="close" size="sm" />
                      ) : (
                        <span
                          aria-hidden="true"
                          class="border-border block h-6 w-6 rounded-full border"
                          style={{ backgroundColor: hex }}
                        />
                      )}
                    </button>
                  ))}
                </div>
              </div>

              <div>
                <SectionLabel>{t('slides.theme')}</SectionLabel>
                <div class="flex flex-wrap gap-1.5">
                  {SLIDE_THEMES.map((th) => {
                    const active = slidesMeta.theme === th.id;
                    return (
                      <button
                        key={th.id || 'paper'}
                        type="button"
                        aria-pressed={active}
                        disabled={ro}
                        onMouseDown={(e) => e.preventDefault()}
                        onClick={() => dispatchSlidesMobileAction('tema', th.id)}
                        class={cx(
                          CHIP_BTN,
                          active
                            ? 'border-primary bg-selected text-text'
                            : 'border-border bg-bg-subtle text-text-muted hover:text-text',
                        )}
                      >
                        {t(th.key)}
                      </button>
                    );
                  })}
                </div>
              </div>

              <div>
                <SectionLabel>{t('slides.transition')}</SectionLabel>
                <div class="bg-bg-subtle flex items-center gap-1 rounded-lg p-1">
                  {TRANSICIONES.map((tr) => {
                    const active = slidesMeta.transition === tr.id;
                    return (
                      <button
                        key={tr.id}
                        type="button"
                        aria-pressed={active}
                        disabled={ro}
                        onMouseDown={(e) => e.preventDefault()}
                        onClick={() => dispatchSlidesMobileAction('transicion', tr.id)}
                        class={cx(
                          SEG_BTN,
                          active ? 'bg-selected text-text' : 'text-text-muted hover:text-text',
                        )}
                      >
                        <span class="truncate">{t(tr.key)}</span>
                      </button>
                    );
                  })}
                </div>
              </div>

              <div class="space-y-1">
                <ToggleRow
                  label={t('slides.notes')}
                  checked={slidesMeta.notesOpen}
                  onToggle={() => dispatchSlidesMobileAction('notas')}
                />
                <ToggleRow
                  label={t('slides.hideSlide')}
                  checked={slidesMeta.hidden}
                  disabled={ro}
                  onToggle={() => dispatchSlidesMobileAction('ocultar')}
                />
              </div>
            </>
          )}

          {/* ==================== INSERTAR (+) ==================== */}
          {!tool && sheet === 'insert' && (
            <>
              <input
                ref={fileRef}
                type="file"
                accept="image/*"
                class="hidden"
                onChange={onImageSelected}
              />

              {isDoc && (
                <>
                  <div class="grid grid-cols-2 gap-2">
                    {(
                      [
                        {
                          icon: 'table' as EditorIconName,
                          label: t('insert.table'),
                          onClick: () => {
                            ctx.exec('insertTable', '3x3');
                            close();
                          },
                        },
                        {
                          icon: 'image' as EditorIconName,
                          label: t('insert.image'),
                          onClick: () => fileRef.current?.click(),
                        },
                        {
                          icon: 'link' as EditorIconName,
                          label: t(ctx.fmt.link ? 'link.edit' : 'insert.link'),
                          onClick: () => setTool('enlace'),
                        },
                        {
                          icon: 'textBox' as EditorIconName,
                          label: t('slides.textBox'),
                          onClick: () => {
                            if (ctx.fmt.textBox) return setTool('cuadro');
                            ctx.exec('insertTextBox');
                            close();
                          },
                        },
                        {
                          icon: 'pageBreak' as EditorIconName,
                          label: t('insert.pageBreak'),
                          onClick: () => {
                            insertPageBreak();
                            close();
                          },
                        },
                        {
                          icon: 'hr' as EditorIconName,
                          label: t('insert.horizontalRule'),
                          onClick: () => {
                            ctx.exec('insertHr');
                            close();
                          },
                        },
                        {
                          icon: 'commentAdd' as EditorIconName,
                          label: t('insert.comment'),
                          onClick: () => openPanel('comentarios'),
                        },
                        {
                          icon: 'toc' as EditorIconName,
                          label: t('ref.toc'),
                          onClick: () => {
                            ctx.exec('insertToc');
                            close();
                          },
                        },
                        {
                          icon: 'symbol' as EditorIconName,
                          label: t('insert.dateTime'),
                          onClick: () => {
                            insertText(new Date().toLocaleDateString(ctx.locale), true);
                            close();
                          },
                        },
                        {
                          icon: 'bookmark' as EditorIconName,
                          label: t('bookmark.title'),
                          onClick: () => setTool('marcadores'),
                        },
                        {
                          icon: 'symbol' as EditorIconName,
                          label: t('insert.symbol'),
                          onClick: () => setTool('simbolos'),
                        },
                        {
                          icon: 'coverPage' as EditorIconName,
                          label: t('cover.title'),
                          onClick: () => setTool('portada'),
                        },
                        {
                          icon: 'dropCap' as EditorIconName,
                          label: t('dropCap.title'),
                          onClick: () => setTool('capital'),
                        },
                        {
                          icon: 'equation' as EditorIconName,
                          label: t('insert.equation'),
                          onClick: () => ctx.setUi({ mobileSheet: null, ecuacion: true }),
                        },
                        {
                          icon: 'envelope' as EditorIconName,
                          label: t('mail.envelopesLabels'),
                          onClick: () => ctx.setUi({ mobileSheet: null, papeleria: true }),
                        },
                        {
                          icon: 'tableText' as EditorIconName,
                          label: t('table.fromText'),
                          onClick: () => setTool('textoATabla'),
                        },
                        {
                          icon: 'pageNumber' as EditorIconName,
                          label: t('pagenum.format'),
                          onClick: () => setTool('numero'),
                        },
                        ...(['figura', 'tabla'] as const).map((tipo) => ({
                          icon: 'toc' as EditorIconName,
                          label: t(tipo === 'figura' ? 'ref.figureIndex' : 'ref.tableIndex'),
                          onClick: () => {
                            ctx.exec('insertCaptionIndex', tipo);
                            close();
                          },
                        })),
                      ] as const
                    ).map((item) => (
                      <button
                        key={item.label}
                        type="button"
                        disabled={ro}
                        onMouseDown={(e) => e.preventDefault()}
                        onClick={item.onClick}
                        class={TILE_BTN}
                      >
                        <EditorIcon name={item.icon} />
                        <span class="line-clamp-2 break-words">{item.label}</span>
                      </button>
                    ))}
                  </div>
                </>
              )}

              {isSheet && (
                <div class="grid grid-cols-2 gap-2">
                  {(
                    [
                      {
                        icon: 'rowAbove' as EditorIconName,
                        label: t('table.rowAbove'),
                        run: () => dispatchSheetCommand('insrow', 'above'),
                      },
                      {
                        icon: 'rowBelow' as EditorIconName,
                        label: t('table.rowBelow'),
                        run: () => dispatchSheetCommand('insrow', 'below'),
                      },
                      {
                        icon: 'colLeft' as EditorIconName,
                        label: t('table.colLeft'),
                        run: () => dispatchSheetCommand('inscol', 'left'),
                      },
                      {
                        icon: 'colRight' as EditorIconName,
                        label: t('table.colRight'),
                        run: () => dispatchSheetCommand('inscol', 'right'),
                      },
                      {
                        icon: 'subtotal' as EditorIconName,
                        label: t('sheet.autosum'),
                        run: () => dispatchSheetCommand('autosum', 'SUM'),
                      },
                      {
                        icon: 'chart' as EditorIconName,
                        label: t('data.chart.insert'),
                        run: () =>
                          dispatchSheetCommand(
                            'chartadd',
                            JSON.stringify({
                              type: 'bar',
                              range: sheetState?.selection || 'A1:B5',
                            }),
                          ),
                      },
                      {
                        icon: 'textBox' as EditorIconName,
                        label: t('slides.textBox'),
                        run: () => dispatchSheetCommand('shapeadd', 'text'),
                      },
                      {
                        icon: 'filter' as EditorIconName,
                        label: t('data.autofilter'),
                        run: () => dispatchSheetCommand('autofilter'),
                      },
                      {
                        icon: 'commentAdd' as EditorIconName,
                        label: t('insert.comment'),
                        run: () => openPanel('comentarios'),
                      },
                    ] as const
                  ).map((item) => (
                    <button
                      key={item.label}
                      type="button"
                      disabled={ro}
                      onMouseDown={(e) => e.preventDefault()}
                      onClick={() => {
                        item.run();
                        close();
                      }}
                      class={TILE_BTN}
                    >
                      <EditorIcon name={item.icon} />
                      <span class="line-clamp-2 break-words">{item.label}</span>
                    </button>
                  ))}
                  <button
                    type="button"
                    disabled={ro}
                    onMouseDown={(e) => e.preventDefault()}
                    onClick={() => fileRef.current?.click()}
                    class={TILE_BTN}
                  >
                    <EditorIcon name="image" />
                    <span class="line-clamp-2 break-words">{t('insert.image')}</span>
                  </button>
                </div>
              )}
              {isSheet && formas}

              {isSlides && (
                <>
                  <div class="grid grid-cols-2 gap-2">
                    <button
                      type="button"
                      disabled={ro}
                      onMouseDown={(e) => e.preventDefault()}
                      onClick={() => {
                        dispatchSlidesCommand('nueva');
                        close();
                      }}
                      class={TILE_BTN}
                    >
                      <EditorIcon name="slideAdd" />
                      <span class="line-clamp-2 break-words">{t('slides.new')}</span>
                    </button>
                    <button
                      type="button"
                      disabled={ro}
                      onMouseDown={(e) => e.preventDefault()}
                      onClick={() => {
                        dispatchSlidesMobileAction('duplicar');
                        close();
                      }}
                      class={TILE_BTN}
                    >
                      <EditorIcon name="copy" />
                      <span class="line-clamp-2 break-words">{t('slides.duplicate')}</span>
                    </button>
                    <button
                      type="button"
                      disabled={ro}
                      onMouseDown={(e) => e.preventDefault()}
                      onClick={() => {
                        close();
                        dispatchSlidesCommand('reutilizar');
                      }}
                      class={TILE_BTN}
                    >
                      <EditorIcon name="slideReuse" />
                      <span class="line-clamp-2 break-words">{t('slides.reuse')}</span>
                    </button>
                    <button
                      type="button"
                      disabled={ro}
                      onMouseDown={(e) => e.preventDefault()}
                      onClick={() => {
                        close();
                        dispatchSlidesCommand('seccion');
                      }}
                      class={TILE_BTN}
                    >
                      <EditorIcon name="slideSection" />
                      <span class="line-clamp-2 break-words">{t('slides.section.add')}</span>
                    </button>
                    <button
                      type="button"
                      disabled={ro}
                      onMouseDown={(e) => e.preventDefault()}
                      onClick={() => {
                        dispatchSlidesMobileAction('cajaTexto');
                        close();
                      }}
                      class={TILE_BTN}
                    >
                      <EditorIcon name="textBox" />
                      <span class="line-clamp-2 break-words">{t('slides.textBox')}</span>
                    </button>
                    <button
                      type="button"
                      disabled={ro}
                      onMouseDown={(e) => e.preventDefault()}
                      onClick={() => fileRef.current?.click()}
                      class={TILE_BTN}
                    >
                      <EditorIcon name="image" />
                      <span class="line-clamp-2 break-words">{t('insert.image')}</span>
                    </button>
                    <button
                      type="button"
                      disabled={ro}
                      onMouseDown={(e) => e.preventDefault()}
                      onClick={() => {
                        dispatchSlidesCommand('grafico');
                        close();
                      }}
                      class={TILE_BTN}
                    >
                      <EditorIcon name="chart" />
                      <span class="line-clamp-2 break-words">{t('data.chart.insert')}</span>
                    </button>
                    <button
                      type="button"
                      disabled={ro}
                      onMouseDown={(e) => e.preventDefault()}
                      onClick={() => ctx.setUi({ mobileSheet: null, ecuacion: true })}
                      class={TILE_BTN}
                    >
                      <EditorIcon name="equation" />
                      <span class="line-clamp-2 break-words">{t('insert.equation')}</span>
                    </button>
                    <button
                      type="button"
                      disabled={ro}
                      onMouseDown={(e) => e.preventDefault()}
                      onClick={() => openPanel('comentarios')}
                      class={TILE_BTN}
                    >
                      <EditorIcon name="commentAdd" />
                      <span class="line-clamp-2 break-words">{t('insert.comment')}</span>
                    </button>
                  </div>

                  {formas}

                  <div>
                    <SectionLabel>{t('slides.box.smartart')}</SectionLabel>
                    <div class="grid grid-cols-2 gap-2">
                      {SMARTART_LAYOUTS.map((sm) => (
                        <button
                          key={sm.id}
                          type="button"
                          disabled={ro}
                          onMouseDown={(e) => e.preventDefault()}
                          onClick={() => {
                            dispatchSlidesCommand('smartart', sm.id);
                            close();
                          }}
                          class={TILE_BTN}
                        >
                          <EditorIcon name={sm.icon} />
                          <span class="line-clamp-2 break-words">{t(sm.labelKey)}</span>
                        </button>
                      ))}
                    </div>
                  </div>
                </>
              )}
            </>
          )}

          {/* ==================== MÁS OPCIONES (⋯) ==================== */}
          {!tool && sheet === 'more' && (
            <>
              {/* Estado + Zoom */}
              <div class="border-border bg-bg-subtle flex flex-wrap items-center justify-between gap-2 rounded-lg border px-3 py-2">
                <div class="text-text-muted flex flex-wrap items-center gap-x-3 gap-y-0.5 text-xs">
                  <span class="text-text font-medium">
                    {t(POSITION_KEY[ctx.kind] ?? 'status.page', {
                      page: ctx.stats.page,
                      pages: ctx.stats.pages,
                    })}
                  </span>
                  {isDoc && <span>{t('status.words', { count: ctx.stats.words })}</span>}
                </div>
                <div class="flex items-center gap-1">
                  <button
                    type="button"
                    aria-label={t('status.zoom.out')}
                    disabled={ctx.ui.zoom <= MIN_ZOOM}
                    onClick={() => ctx.setUi({ zoom: clampZoom(ctx.ui.zoom - 10) })}
                    class="border-border bg-surface text-text sytue-focus-ring inline-flex min-h-[max(44px,2.75rem)] min-w-[max(44px,2.75rem)] items-center justify-center rounded-md border disabled:opacity-40"
                  >
                    <EditorIcon name="minus" size="sm" />
                  </button>
                  <button
                    type="button"
                    aria-label={t('status.zoom.reset', { zoom: ctx.ui.zoom })}
                    onClick={() => ctx.setUi({ zoom: 100 })}
                    class="text-text sytue-focus-ring min-h-[max(44px,2.75rem)] min-w-[3.25rem] rounded-md px-1 text-center text-xs font-semibold tabular-nums"
                  >
                    {ctx.ui.zoom} %
                  </button>
                  <button
                    type="button"
                    aria-label={t('status.zoom.in')}
                    disabled={ctx.ui.zoom >= MAX_ZOOM}
                    onClick={() => ctx.setUi({ zoom: clampZoom(ctx.ui.zoom + 10) })}
                    class="border-border bg-surface text-text sytue-focus-ring inline-flex min-h-[max(44px,2.75rem)] min-w-[max(44px,2.75rem)] items-center justify-center rounded-md border disabled:opacity-40"
                  >
                    <EditorIcon name="plus" size="sm" />
                  </button>
                </div>
              </div>

              {/* Modos de lectura / vista / presentación */}
              {isDoc && (
                <div class="space-y-1">
                  <SectionLabel>{t('ribbon.tab.view')}</SectionLabel>
                  <ToggleRow
                    label={t('mobile.viewMode')}
                    checked={Boolean(ctx.ui.mobileView)}
                    onToggle={() => ctx.setUi({ mobileView: !ctx.ui.mobileView })}
                  />
                  <ToggleRow
                    label={t('mobile.readMode')}
                    checked={Boolean(ctx.ui.mobileReadMode)}
                    onToggle={() => {
                      const next = !ctx.ui.mobileReadMode;
                      ctx.setUi({ mobileReadMode: next, mobileSheet: null });
                    }}
                  />
                  <ToggleRow
                    label={t('review.track')}
                    checked={ctx.ui.track}
                    disabled={ro}
                    onToggle={() => ctx.setUi({ track: !ctx.ui.track })}
                  />
                  <ToggleRow
                    label={t('view.hiddenMarks')}
                    checked={Boolean(ctx.ui.marcas)}
                    onToggle={() => ctx.setUi({ marcas: !ctx.ui.marcas })}
                  />
                  <ToggleRow
                    label={t('view.focusMode')}
                    checked={Boolean(ctx.ui.concentracion)}
                    onToggle={() =>
                      ctx.setUi({ concentracion: !ctx.ui.concentracion, mobileSheet: null })
                    }
                  />
                  <ToggleRow
                    label={t('pdf.speak.start')}
                    checked={Boolean(ctx.ui.leyendo)}
                    disabled={ctx.stats.words === 0}
                    onToggle={() => ctx.setUi({ leyendo: !ctx.ui.leyendo, mobileSheet: null })}
                  />
                </div>
              )}

              {isSlides && (
                <div>
                  <SectionLabel>{t('group.show')}</SectionLabel>
                  <ToggleRow
                    label={t('slides.outline.view')}
                    checked={Boolean(ctx.ui.esquema)}
                    onToggle={() => ctx.setUi({ esquema: !ctx.ui.esquema, mobileSheet: null })}
                  />
                </div>
              )}

              {isSlides && (
                <div>
                  <SectionLabel>{t('group.slideshow')}</SectionLabel>
                  <div class="grid grid-cols-2 gap-2">
                    <button
                      type="button"
                      onClick={() => {
                        close();
                        dispatchSlidesCommand('presentar');
                      }}
                      class={`${TILE_BTN} col-span-2 min-w-0`}
                    >
                      <EditorIcon name="present" />
                      <span class="line-clamp-2 break-words">{t('slides.present.fromHere')}</span>
                    </button>
                    <button
                      type="button"
                      onClick={() => {
                        close();
                        dispatchSlidesCommand('presentar', 'inicio');
                      }}
                      class={`${TILE_BTN} col-span-2 min-w-0`}
                    >
                      <EditorIcon name="presentStart" />
                      <span class="line-clamp-2 break-words">{t('slides.present.fromStart')}</span>
                    </button>
                    <button
                      type="button"
                      onClick={() => {
                        close();
                        dispatchSlidesCommand('presentar', 'pases');
                      }}
                      class={`${TILE_BTN} col-span-2 min-w-0`}
                    >
                      <EditorIcon name="presentShows" />
                      <span class="line-clamp-2 break-words">{t('slides.shows')}</span>
                    </button>
                    <button
                      type="button"
                      disabled={ro}
                      onClick={() => {
                        close();
                        dispatchSlidesCommand('presentar', 'narrar');
                      }}
                      class={`${TILE_BTN} col-span-2 min-w-0`}
                    >
                      <EditorIcon name="mic" />
                      <span class="line-clamp-2 break-words">{t('slides.narration.record')}</span>
                    </button>
                    <button
                      type="button"
                      onClick={() => {
                        close();
                        dispatchSlidesCommand('presentar', 'ensayo');
                      }}
                      class={TILE_BTN}
                    >
                      <EditorIcon name="timer" />
                      <span class="line-clamp-2 break-words">{t('slides.rehearse')}</span>
                    </button>
                    <button
                      type="button"
                      disabled={ro || slidesMeta.slideCount <= 1}
                      onClick={() => {
                        close();
                        dispatchSlidesMobileAction('eliminar');
                      }}
                      class={TILE_BTN}
                    >
                      <EditorIcon name="trash" />
                      <span class="line-clamp-2 break-words">{t('slides.delete')}</span>
                    </button>
                  </div>
                </div>
              )}

              {isSheet && Hoja && <Hoja parte="vista" ctx={ctx} close={close} />}

              {/* Paneles laterales (Buscar, Esquema, Comentarios, Revisión, IA, Ajustes) */}
              <div>
                <SectionLabel>{t('mobile.panels')}</SectionLabel>
                <div class="grid grid-cols-2 gap-2">
                  <button type="button" onClick={() => openPanel('buscar')} class={TILE_BTN}>
                    <EditorIcon name="search" />
                    <span class="line-clamp-2 break-words">{t('rail.search.title')}</span>
                  </button>
                  <button type="button" onClick={() => openPanel('esquema')} class={TILE_BTN}>
                    <EditorIcon name="outline" />
                    <span class="line-clamp-2 break-words">{t('rail.outline.title')}</span>
                  </button>
                  <button type="button" onClick={() => openPanel('comentarios')} class={TILE_BTN}>
                    <EditorIcon name="commentList" />
                    <span class="line-clamp-2 break-words">{t('rail.comments.title')}</span>
                  </button>
                  <button type="button" onClick={() => openPanel('revision')} class={TILE_BTN}>
                    <EditorIcon name="trackChanges" />
                    <span class="line-clamp-2 break-words">{t('rail.review.title')}</span>
                  </button>
                  {!isSheet && (
                    <button
                      type="button"
                      onClick={() => openPanel('accesibilidad')}
                      class={TILE_BTN}
                    >
                      <EditorIcon name="accessibility" />
                      <span class="line-clamp-2 break-words">{t('accessibility.title')}</span>
                    </button>
                  )}
                  {ctx.aiEnabled && (
                    <button type="button" onClick={() => openPanel('ia')} class={TILE_BTN}>
                      <EditorIcon name="sparkles" />
                      <span class="line-clamp-2 break-words">{t('rail.ai.title')}</span>
                    </button>
                  )}
                  <button
                    type="button"
                    onClick={() => {
                      close();
                      ctx.setUi({ settingsOpen: !ctx.ui.settingsOpen, panel: null });
                    }}
                    class={TILE_BTN}
                  >
                    <EditorIcon name="settings" />
                    <span class="line-clamp-2 break-words">{t('view.settingsPanel')}</span>
                  </button>
                </div>
              </div>

              {/* Herramientas y compartir */}
              <div>
                <SectionLabel>{t('mobile.tools')}</SectionLabel>
                <div class="grid grid-cols-2 gap-2">
                  <ShareDialog
                    ctx={ctx}
                    align="start"
                    trigger={(trigger) => (
                      <button
                        {...trigger}
                        type="button"
                        disabled={ctx.connection === 'offline'}
                        class={TILE_BTN}
                      >
                        <EditorIcon name="share" />
                        <span class="line-clamp-2 break-words">{t('header.share')}</span>
                      </button>
                    )}
                  />
                  {ctx.sourceRef && (
                    <button
                      type="button"
                      disabled={ctx.connection === 'offline' || ctx.savingToDrive}
                      onClick={() => {
                        void ctx.saveToDrive();
                        close();
                      }}
                      class={TILE_BTN}
                    >
                      <Icon name="cloud" size={18} />
                      <span class="line-clamp-2 break-words">{t('file.saveToDrive')}</span>
                    </button>
                  )}
                  <button
                    type="button"
                    disabled={ctx.connection === 'offline'}
                    onClick={() => {
                      void ctx.createVersion('');
                      close();
                    }}
                    class={TILE_BTN}
                  >
                    <EditorIcon name="history" />
                    <span class="line-clamp-2 break-words">{t('file.saveVersion')}</span>
                  </button>
                  {ctx.makeCopy && (
                    <button
                      type="button"
                      disabled={ctx.connection === 'offline'}
                      onClick={() => {
                        void ctx.makeCopy?.(t('copy.title', { title: ctx.title }));
                        close();
                      }}
                      class={TILE_BTN}
                    >
                      <EditorIcon name="copy" />
                      <span class="line-clamp-2 break-words">{t('copy.action')}</span>
                    </button>
                  )}
                  {isDoc && (
                    <>
                      <button
                        type="button"
                        onClick={() => ctx.setUi({ mobileSheet: null, recuento: true })}
                        class={TILE_BTN}
                      >
                        <EditorIcon name="book" />
                        <span class="line-clamp-2 break-words">{t('wordcount.title')}</span>
                      </button>
                      <button
                        type="button"
                        disabled={ctx.connection === 'offline' || ctx.soloLectura}
                        onClick={() => ctx.setUi({ mobileSheet: null, comparar: true })}
                        class={TILE_BTN}
                      >
                        <EditorIcon name="compare" />
                        <span class="line-clamp-2 break-words">{t('compare.title')}</span>
                      </button>
                      {mosaico('autocorrect', 'autocorrect.title', 'autocorreccion')}
                      {mosaico('lock', 'section.protect', 'seccion')}
                      {mosaico('citation', 'bib.style', 'citas')}
                    </>
                  )}
                </div>
              </div>

              {/* Exportar */}
              <div>
                <SectionLabel>{t('mobile.export')}</SectionLabel>
                <div class="flex flex-wrap gap-1.5">
                  {EXPORT_FORMATS.map((format) => {
                    const cmd = OFFICE_EXPORTS.find((c) => c.id === format);
                    const disabled = cmd
                      ? !officeExportAvailable(
                          cmd,
                          ctx.connection === 'offline',
                          exporting !== null,
                        )
                      : ctx.connection === 'offline';
                    return (
                      <button
                        key={format}
                        type="button"
                        disabled={disabled}
                        onClick={() => void downloadExport(format)}
                        class={cx(
                          CHIP_BTN,
                          'border-border bg-bg-subtle text-text hover:bg-selected',
                        )}
                      >
                        <EditorIcon name="download" size="sm" />
                        <span>
                          {exporting === format
                            ? t('header.download.generating')
                            : EXPORT_LABEL[format]}
                        </span>
                      </button>
                    );
                  })}
                  {ctx.kind === 'presentation' ? (
                    <button
                      type="button"
                      disabled={ctx.connection === 'offline'}
                      onClick={() => {
                        close();
                        ctx.setUi({ imprimir: true });
                      }}
                      class={cx(CHIP_BTN, 'border-border bg-bg-subtle text-text hover:bg-selected')}
                    >
                      <EditorIcon name="print" size="sm" />
                      <span>{t('slides.print')}</span>
                    </button>
                  ) : null}
                </div>
              </div>
            </>
          )}
        </div>
      </div>
    </div>
  );
}
