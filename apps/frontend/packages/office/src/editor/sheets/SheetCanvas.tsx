/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * SheetCanvas — lienzo de hoja de cálculo (kind `spreadsheet`, BLUEPRINT.md §7.1).
 * Barra de fórmulas, rejilla virtualizada (hasta A..XFD × 1..1.048.576, ver
 * ./rejilla) con cabeceras pegajosas, celdas
 * contenteditable (clic = seleccionar; doble clic, Enter o teclear = editar),
 * pestañas de hoja y persistencia serializando SheetModel por el mismo camino
 * que el folio: `ctx.onContentInput(JSON.stringify(model))`.
 *
 * Decisiones fuera del blueprint (tarea B11; documentadas aquí):
 * - La selección usa el acento de marca: en los tokens el latón de
 *   marca vive en --sytue-primary (--sytue-accent es slate); mismo criterio
 *   que StatusBar/Ribbon: `var(--sytue-primary, var(--sytue-accent))`.
 * - La pestaña «Inicio» propia (InicioSheets) opera a nivel de CELDA (negrita,
 *   cursiva, alineación, formato de número, combinar): esos comandos no caben
 *   en exec (§3), así que este fichero expone un mini-registro de comandos
 *   (dispatchSheetCommand) que el lienzo atiende mientras está montado, y un
 *   canal de LECTURA (readSheetState/subscribeSheetState) con el que el ribbon
 *   refleja el estado de la celda ancla (numfmt, freeze, reglas condicionales).
 * - Valor y formato van SEPARADOS: el texto crudo de la celda (literal o
 *   «=fórmula») es la fuente de verdad y el formato de número (formats) solo
 *   afecta al render; editar una celda muestra siempre su texto crudo.
 * - Para que «combinar» signifique algo, la selección admite rango
 *   (Mayús+clic / Mayús+flechas) además de la celda ancla del §7.1.
 * - §7.1 no menciona el zoom en la hoja: se aplica con CSS `zoom` (mantiene
 *   las cabeceras pegajosas, cosa que `transform` rompería).
 */
import { Fragment, cloneElement, toChildArray } from 'preact';
import type { CSSProperties, JSX, TargetedEvent, VNode, ComponentChildren } from 'preact';
import { celdasARellenar } from './aifill.js';
import { conIdsDeHoja, nuevoIdHoja } from './idhoja.js';
import {
  anclaDeCelda,
  autorDe,
  celdaDeAncla,
  marcasDeComentarios,
  type AnclaCelda,
  type MarcaComentario,
} from './anclaCelda.js';
import {
  accionDeTeclaEnPestana,
  conColorDePestana,
  esTeclaDeMenu,
  conActivaVisible,
  conHojaOculta,
  conHojaVisible,
  hojaGemela,
  hojasVisibles,
  nombreLibreDeHoja,
  opcionesDePestana,
  vecinaVisible,
} from './pestana.js';
import {
  ROTULO_MENU,
  conservaSeleccion,
  opcionesContextuales,
  zonaDeSeleccion,
  type OpcionCtx,
  type ZonaMenu,
} from './menuContextual.js';
import { MenuPestana } from './MenuPestana.js';
import { ResumenSeleccion } from './ResumenSeleccion.js';
import {
  alternarMedida,
  fxDesplegadaRecordada,
  medidasRecordadas,
  recordarFxDesplegada,
  recordarMedidas,
} from './resumenBarra.js';
import {
  LADO_ASA_TACTIL,
  RADIO_TIRADOR,
  ZONA_TIRADOR,
  celdaEnElementos,
  destinoRelleno,
  destinoTirador,
  puntoDeTirador,
  type Tirador,
} from './tiradores.js';
import { useEffect, useLayoutEffect, useMemo, useRef, useState } from 'preact/hooks';
import {
  Dropdown,
  MenuItem,
  MenuSeparator,
  useLongPress,
  type PuntoDeMenu,
  useToast,
  Icon,
  useListReorder,
  useUltimo,
  useMobileBack,
  saneaHtmlDeDocumento,
  mascaraScrollX,
  useScrollRestante,
} from '@sytue/ui';
import {
  BOTON_DE_BARRA,
  Button,
  confirmarEnEditor,
  preguntarEnEditor,
  useDedo,
  usePointerDrag,
} from '@sytue/ui';
import { formatList, type Locale } from '@sytue/i18n';
import {
  cargarFunciones,
  FormulaError,
  funcionesCargadas,
  nombresDeFunciones,
  numToCol,
  pasosDeFormula,
  type Engine,
} from '@sytue/formula/motor';
import { nombreIngles, nombreLocal, textoDeLiteral, textoForzado } from '@sytue/formula/ligero';
import type { CellValue } from '@sytue/formula/motor';
import type {
  CellBorder,
  CellStyle,
  ChartSpec,
  CondRule,
  DataValidation,
  EditorContext,
  ExternalTable,
  NumFmt,
  Scenario,
  FilterCondition,
  SheetAutoFilter,
  SheetData,
  SheetGroup,
  SheetSpan,
  Perdida,
  SheetModel,
  SheetProtection,
  SheetSplit,
  SheetTable,
  SheetFigure,
  Slicer,
  SlideShape,
  Sparkline,
  TableTotalFn,
} from '../types';
import {
  gridToQueryTable,
  literalDeDato,
  parseExecuteResult,
  resultToGrid,
  sanitizeExternalTable,
  sanitizeQuerySpec,
  sanitizeTransform,
} from '../dataquery';
import { applyTransform, type QueryResolver } from './querytransform';
import {
  sinPivot,
  writePivot,
  pivotDetailSheet,
  pivotLabels,
  pivotRegroup,
  pivotSource,
  legacyPivot,
} from './pivot-hoja';
import { nextPivotName, pivotItems, sanitizePivot, type PivotDate, type SheetPivot } from './pivot';
import { setEditorRoot } from '../canvas/exec';
import { conDeshacer, moverHistoria } from '../canvas/historia';
import {
  anclarPosHoja,
  cursorPosKey,
  peerName,
  resolverPosHoja,
  sheetPeerBox,
} from '../state/cursors';
import {
  AMBITO_LIBRO,
  ambitoHoja,
  esPropietario,
  presentarClave,
  presentarNueva,
  yo,
} from '../state/proteccion';
import { CONTENT_PALETTE, RibbonButton } from '../ribbon/primitives';
import { EditorIcon } from '../icons';
import {
  A1,
  NUMFMT_IDS,
  alineacionPintada,
  casillaSvg,
  canEditCell,
  canEditCellContent,
  estiloParaMi,
  canEditStructure,
  cellStyleCss,
  rayaDoble,
  classifyConstraintRhs,
  compileValidations,
  dataBarBackground,
  dedupeRowIndices,
  defaultDecimals,
  escapeHtml,
  formatCellValue,
  iconSetSvg,
  isFormula,
  isFormulaHidden,
  isPermissionGranted,
  marcaSvg,
  mergeCellStyle,
  parseCell,
  parseEsDate,
  PASO_SANGRIA,
  parseRangeRef,
  parseTsv,
  rawText,
  sheetPrefix,
  renderCellHtml,
  sanitizeCellStyle,
  sanitizeChartSpec,
  sanitizeCondRule,
  sanitizeDataValidation,
  sanitizeNumFmt,
  sanitizeProtection,
  sanitizeSparkline,
  sanitizeWorkbookProtection,
  selectionStats,
  serializeTsv,
  shiftRefs,
  singleCellRef,
  sortCellCompare,
  sparklineSvg,
  htmlLiteral,
  numeroConFormato,
  stripHtml,
  textoLiteral,
  verCelda,
  textoGirado,
  validateValue,
  validationAt,
  validationMessage,
} from './format';
import { desplazarHojas, type Desplazamiento } from './refshift';
import { objetosTras, posicionTras, type EjeHoja } from './seguir';
import {
  applyNameCommand,
  crearNombres,
  ladosPropuestos,
  moverNombres,
  namesVisibleFrom,
  nombresDesde,
  quitarHojaDeNombres,
  renombrarHoja,
  sanitizeNames,
  withNames,
} from './nombres';
import {
  anotarCambio,
  cellText,
  construirMotor,
  decorDe,
  estiloVisto,
  filteredRows,
  isTruthy,
  resolvableTablesOf,
  sincronizarMotor,
  type MotorVivo,
} from './motor-vivo';
import {
  activeView,
  sanitizeFilterCond,
  sanitizeFilterConds,
  setCond,
  setExcluded,
  toggleValue,
  viewFromFilter,
  viewWithCriterios,
  withCriterios,
  type Criterios,
  withView,
} from './filtro';
import { FiltroCondicion } from './FiltroCondicion';
import { FiltroValores } from './FiltroValores';
import { FiltroVistasBarra, useFiltroVistas } from './FiltroVistas';
import {
  MAX_COLS,
  MAX_ROWS,
  sinCola,
  VISTA_PASO_COLS,
  VISTA_PASO_FILAS,
  AIRE_AJUSTE,
  ALTO_MAX,
  ALTO_SERIE,
  ANCHO_MAX,
  ANCHO_SERIE,
  acumulado,
  cuantiza,
  altoAjustado,
  altoDeLineas,
  lineasAjustadas,
  anchoAjustado,
  conMedidas,
  extension,
  indiceEn,
  leerMedida,
  indiceVisible,
  medidaDe,
  MEDIDA_MIN,
  primeroDesde,
  saltoADatos,
  tramo,
  tramoPorPosiciones,
  type Vista,
} from './rejilla';
import {
  claveDe,
  divisionEn,
  ejeVisto,
  PANEL_MIN,
  panelesDe,
  sanearDivision,
  type Panel,
} from './division';
import { SeparadorPaneles } from './SeparadorPaneles';
import { estructuraDistinta } from './anclas';
import {
  combinarHoja,
  combinarPierdeDatos,
  fusionARango,
  fusionEn,
  fusionesEnVentana,
  moverPorFusiones,
  parseFusiones,
  separar,
} from './fusiones';
import { anotarPaso, historialVacio, moverPaso, type HistorialDePasos } from '../state/deshacer';
import { dondeCambia, mismaCelda, mismaHoja } from './recarga';
import type { CellDataBar, CellDecor, SelectionStats, SheetPermission } from './format';
import {
  HIT_ACTIVE_BG,
  HIT_BG,
  HIT_INK,
  hitCells,
  nextFrom,
  replaceAllPlan,
  sameMatch,
  setSearchTarget,
  sheetMatches,
  splice,
} from './search';
import type { OpcionesHoja, SheetMatch } from './search';
import {
  compileTable,
  autofilterBody,
  compilePivots,
  compileTables,
  expandRangeForEdit,
  resolveStructuredRef,
  sanitizeTable,
  tableCellInfo,
  tableStyleOf,
  tableTotalValue,
  uniqueHeaderNames,
  uniqueTableName,
} from './table';
import type { CompiledTable } from './table';
import {
  addGroup,
  applySubtotals,
  esquemaAutomatico,
  groupsAtLevel,
  hiddenUnits,
  maxOutlineLevel,
  posicionResumen,
  resumenAlOtroLado,
  removeGroup,
  sanitizeGroups,
  toggleGroup,
} from './outline';
import {
  extentPastHidden,
  hideSpan,
  isSpanHidden,
  sanitizeSpans,
  showSpan,
  spanUnits,
} from './ocultas';
import {
  argHintAt,
  cycleRefAt,
  expectsRef,
  extractRefs,
  funcTokenAt,
  refAtCaret,
  tableBracketAt,
} from './formula-edit';
import type { FormulaRef, StructuredResolver } from './formula-edit';
import { lookupSignature, splitSignature } from './formula-catalog';
import { escribirHtml, escribirTexto, htmlDeEdicion, textoDeEdicion } from './edicion';
import {
  admiteTrozos,
  conLetraEnTrozo,
  LETRA_DE_ESTILO,
  letraDeLaOrden,
  sinLetraEnTrozos,
  sinLetraPropia,
  type Trozo,
} from './tramos';
import {
  attrHtml,
  elementosHtml,
  leerPegado,
  parsearHtml,
  textoHtml,
  type ElementoHtml,
  type Pegado,
} from './tablaAjena';
import { cargarRegion, regionHoja } from './numfmt-mask';
import { SheetChart, type ParcheGrafico } from './Chart';
import { FiguraDeHoja, FiguraPanel } from './Figura';
import {
  PASO_FIGURA,
  conFigura,
  medidasImagen,
  nuevaForma,
  pieDeFigura,
  sanitizeFigure,
} from './figuras';
import { SheetTimeline } from './EscalaPanel';
import {
  condicionDe,
  limitesDe,
  pivotWithDates,
  tramoDeCondicion,
  type Tramo,
} from './escalaTiempo';
import { SheetSlicer } from './SlicerPanel';
import {
  excludedFromSelection,
  pivotSlicerRef,
  pivotOnSlicerRemoval,
  pivotWithHidden,
  sanitizeSlicer,
  slicerEntries,
} from './slicer';
import type { SlicerEntry } from './slicer';
import {
  SCENARIO_MAX_CELLS,
  applyScenarioValues,
  buildScenarioReport,
  sanitizeScenario,
} from './scenario';
import { colocarBloque } from './bloque';
import { abrirEnlace, enlaceDeCelda, rotuloDeEnlace } from './enlaces';
import { computeDataTable, planDataTable } from './datatable';
import { columnasDePrevision, maxEstacion, saneaPrevision } from './prevision';
import { hojaPrevision, leerPrevision, type FalloPrevision } from './prevision-hoja';
import { zonaDeDatos } from './rapido';
import type { DataTableError, DataTableSubs } from './datatable';
import type { SolverEvaluate } from './solver';
import { useT } from '../context';
import { CuadroNombres } from './CuadroNombres';
import { irA, nombresParaIrA, type LibroIrA } from './irA';
import { documentLocale } from '@sytue/i18n';
import { editorT } from '../../i18n';
import type { DocsKey, DocsT } from '../../i18n';
import { comandoDelAtajo } from '../comandos';
import { encodeSlideImage } from '../slides/imagen';
import { formaDe } from '../formas';
import { reorderZ } from '../slides/organize';
import { MARCAS_DE_CELDA, atenderAtajoDeTexto } from '../canvas/atajos';
import {
  atajoDeHoja,
  hojaVecina,
  pasoEnSeleccion,
  rellenoDeAtajo,
  seleccionEntera,
  serialDeHoy,
  type AtajoHoja,
} from './atajosHoja';
import {
  campoDeDinamica,
  cuerpoDeNumeros,
  planDeMinigraficos,
  planDeTotales,
  saneaAnalisis,
} from './analisisRapido';
import { ROTULO_TOTAL } from './CuadroAnalisis';
import { esFuncionAutosuma, formulaDeAutosuma, planDeAutosuma } from './autosuma';
import { esModoTextoCeldas, literalReescribible, transformarTextoCelda } from './textoCeldas';
import { cabeAlCrecer } from '../state/coedicion';
import { conForma } from './forma';
import { altoGirado, esEstiloCelda, saneaBorde } from './formatoHoja';
import {
  alternarCasillas,
  conCasillas,
  dejarFilas,
  formatoDe,
  hayCombinadas,
  moverColumnas,
  moverFilas,
  pegarEspecial,
  pintarFormato,
  ponerBordes,
  ponerConsolidado,
  ponerEstiloDeCelda,
  ponerFiltrado,
  rellenarRapido,
  rellenarSerie,
  pegarBloque,
  rellenarArrastrando,
  type Bloque,
  type CeldaCopiada,
  type FormatoOrigen,
} from './operaciones';
import {
  conImpresion,
  conSalto,
  moverSalto,
  sanearImpresion,
  seleccionComoArea,
} from './impresion';
import { type CajaFlotante, paginasDeHoja } from './paginas';
import { SaltosDePagina } from './SaltosDePagina';
import { moverRango } from './mover-rango';
import {
  columnasQueSeCopian,
  encabezados,
  filasQueValen,
  saneaFiltroAvanzado,
} from './filtroAvanzado';
import { conVigiladas, MAX_VIGILADAS, saneaVigiladas, sinVigilada } from './inspeccion';
import { InspeccionHoja, type CeldaVigilada } from './InspeccionHoja';
import { consolidar, rangoDeHoja, saneaConsolidar, type RangoDeHoja } from './consolidar';
import { saneaPegado, type OrdenPegado } from './pegado';
import { listasDelIdioma, saneaSerie, serieSugerida } from './serie';
import { filasOrdenadas, loQueHay, pareceCabecera, saneaOrden, type LoQueHay } from './ordenar';
import {
  celdasEspeciales,
  esClaseEspecial,
  ultimaCelda,
  vecinaEspecial,
  type ClaseEspecial,
} from './especial';
import { estadisticasDeColumna } from './estadisticas';
import { dependientes, precedentes, type Rastro } from './rastreo';
import {
  BarraEspecial,
  DialogosHoja,
  type DialogoHoja,
  type MarcoEvaluacion,
} from './DialogosHoja';
import { guardarVistaHoja, leerVistaHoja } from '../recuerdos';
import '../canvas/superficies.css';
import './superficie-hoja.css';
import {
  dispatchSheetCommand,
  lienzoDeHoja,
  type GoalSeekProbeResult,
  type SheetCommand,
  type SheetRibbonState,
  type SolverConstraintRef,
  type SolverProbeResult,
} from './mando';

/* El mando de la hoja (comandos y lectores) vive en `./mando`: lo importan la cinta y los
 * paneles de cualquier documento sin bajar este lienzo. Se reexporta tal cual. */
export {
  dispatchSheetCommand,
  highlightCommentCell,
  makeGoalSeekProbe,
  makeSolverProbe,
  readCommentCellRef,
  readSheetCellAnchor,
  readSheetGrid,
  readSheetName,
  readSheetState,
  readSheetValues,
  revealCommentCell,
  subscribeSheetState,
} from './mando';
export type {
  ExternalTableState,
  GoalSeekProbe,
  GoalSeekProbeResult,
  SheetCommand,
  SheetRibbonState,
  SolverConstraintRef,
  SolverProbe,
  SolverProbeResult,
} from './mando';

/**
 * Pide el ancho de columna o el alto de fila (px, o «auto» para ajustar a lo escrito) y lo
 * aplica a la selección. Lo usan la cinta y el menú contextual de las cabeceras.
 */
export async function pedirMedidaDeHoja(
  cmd: 'colwidth' | 'rowheight',
  actual: number | undefined,
): Promise<void> {
  const t = editorT();
  const v = await preguntarEnEditor({
    mensaje: t(cmd === 'colwidth' ? 'sheet.colWidth.prompt' : 'sheet.rowHeight.prompt'),
    valor: actual === undefined ? '' : String(actual),
  });
  if (v === null || v.trim() === '') return;
  dispatchSheetCommand(cmd, v);
}

/** Comandos que EDITAN contenido/estructura de celdas: vetados con la hoja
 *  protegida, sin excepción. (Las anotaciones/vistas de hoja —filtros, reglas,
 *  gráficos, sparklines y el ESQUEMA `outline` (agrupar/contraer): reordenan la
 *  VISTA, no editan celdas bloqueadas— quedan permitidas; ponytail: vetarlas también
 *  es un follow-up si se pide protección total al estilo Excel. `subtotal`, en
 *  cambio, ESCRIBE celdas de total, por eso SÍ figura aquí y queda vetado.) `tableadd`
 *  reescribe las celdas de cabecera (nombres únicos), así que SÍ se veta —como
 *  Excel, que deshabilita insertar tabla en hoja protegida—; y el resto de ops de
 *  tabla (estilo, totales, borrar) también: aunque no toquen celdas cambian `tables`,
 *  y el servicio no deja cambiarlo con la hoja protegida (proteccion.go). */
export const PROTECT_CONTENT_CMDS: ReadonlySet<SheetCommand> = new Set<SheetCommand>([
  'paste',
  'pastespecial',
  'series',
  'flashfill',
  'quickanalysis',
  'consolidate',
  'advfilter',
  'dedupe',
  'text2cols',
  'cleantext',
  'autosum',
  'merge',
  'pivot',
  'pivotrefresh',
  'pivotdel',
  'pivotdetail',
  'pivotgroup',
  'pivotungroup',
  'tableadd',
  'tabledel',
  'tablestyle',
  'tabletotals',
  'tabletotalfn',
  'extdata',
  'aifill',
  'goalseek',
  'solverapply',
  'fillcells',
  'bloquehoja',
  'subtotal',
  'scenapply',
  'scenreport',
  'datatable',
]);
/** Comandos de FORMATO de celda: con la hoja protegida solo si `formatCells`. */
export const PROTECT_FORMAT_CMDS: ReadonlySet<SheetCommand> = new Set<SheetCommand>([
  // Ocultar filas o columnas es «Formato de filas/columnas» en el cuadro de Excel: aquí va
  // con el permiso de formato, que es el más cercano que hay.
  'hide',
  'numfmt',
  'decimals',
  'style',
  'border',
  'cellstyle',
  'formatPainter',
  'clearstyle',
  'bold',
  'italic',
  'align',
  // Ancho y alto: el permiso «Formato de columnas/filas» de Excel va con el de celdas aquí.
  'colwidth',
  'rowheight',
]);
/** Comando → permiso granular del cuadro «Proteger hoja» de Excel: con la hoja
 *  protegida solo pasa si ese permiso está CONCEDIDO (ausente = false). Los que
 *  ESCRIBEN celdas sin permiso equivalente en Excel (pegar, quitar duplicados,
 *  pivot, subtotales…) siguen vetados EN BLOQUE por PROTECT_CONTENT_CMDS. */
export const PROTECT_PERMISSION_CMDS: ReadonlyMap<SheetCommand, SheetPermission> = new Map<
  SheetCommand,
  SheetPermission
>([
  ['insrow', 'insertRows'],
  ['delrow', 'deleteRows'],
  ['inscol', 'insertCols'],
  ['delcol', 'deleteCols'],
  ['sort', 'sort'],
  ['sortmulti', 'sort'],
  ['autofilter', 'autoFilter'],
  ['filterset', 'autoFilter'],
  ['filtercond', 'autoFilter'],
  ['filtersort', 'sort'],
  ['condadd', 'objects'],
  ['conddel', 'objects'],
  ['condmove', 'objects'],
  ['validadd', 'objects'],
  ['validdel', 'objects'],
  ['checkbox', 'objects'],
  ['chartadd', 'objects'],
  ['imageadd', 'objects'],
  ['shapeadd', 'objects'],
  ['sparkadd', 'objects'],
  ['sparkdel', 'objects'],
  ['sliceradd', 'objects'],
  ['scenadd', 'scenarios'],
  ['scenupdate', 'scenarios'],
  ['scendel', 'scenarios'],
]);

/**
 * ¿La protección de la hoja veta este comando? Contenido y estructura, siempre; el formato,
 * sin `formatCells`; y lo que tiene permiso propio, sin ese permiso. Es lo que mira el lienzo
 * antes de ejecutar un comando y lo que apaga el menú contextual: una sola regla para los dos.
 */
export function comandoVetadoPorProteccion(
  protect: SheetProtection | undefined,
  cmd: SheetCommand,
): boolean {
  if (!protect) return false;
  const perm = PROTECT_PERMISSION_CMDS.get(cmd);
  return (
    PROTECT_CONTENT_CMDS.has(cmd) ||
    (PROTECT_FORMAT_CMDS.has(cmd) && protect.formatCells !== true) ||
    (perm !== undefined && !isPermissionGranted(protect, perm))
  );
}

/* ---------- Constantes ---------- */

/* El tamaño de la hoja ya no es una constante: los límites (los de Excel), la extensión
 * que se recorre y la ventana que se pinta viven en ./rejilla. */

/** Decoración vacía compartida (reglas ausentes): evita crear un Map por render. */
const EMPTY_DECOR: Map<string, CellDecor> = new Map();
const VISTA_INICIAL: Vista = { top: 0, left: 0, w: 1600, h: 900 };
const PRIMER_PANEL: Panel = { x: 0, y: 0 };
/** Lo que mide la barra entre dos paneles, y la pista que se lleva lo que quede. */
const GROSOR_CORTE = 5;
const FR = 'minmax(0, 1fr)';

/** El mensaje de entrada de una validación, para quien lo oye. */
const textoDeAviso = (v: DataValidation): string =>
  [v.promptTitle, v.prompt].filter(Boolean).join('. ');

/** La punta (un triángulo) de la flecha que va de `de` a `a`. */
function puntaDeFlecha(de: readonly [number, number], a: readonly [number, number]): string {
  const ang = Math.atan2(a[1] - de[1], a[0] - de[0]);
  const punto = (giro: number): string =>
    `${(a[0] - 9 * Math.cos(ang + giro)).toFixed(1)} ${(a[1] - 9 * Math.sin(ang + giro)).toFixed(1)}`;
  return `M${a[0]} ${a[1]}L${punto(0.4)}L${punto(-0.4)}Z`;
}

/** Lo que dice la señal de una regla de media o de fecha. */
const MARCA_ROTULO = {
  above: 'sheet.cond.above',
  below: 'sheet.cond.below',
  date: 'sheet.cond.date',
} as const;

/** El rectángulo con contenido de una hoja; null si está vacía. */
function rectUsado(cells: Readonly<Record<string, string>>): Rect | null {
  const rc: Rect = { c1: MAX_COLS, r1: MAX_ROWS, c2: -1, r2: -1 };
  for (const ref in cells) {
    const p = parseRangeRef(ref);
    if (!p) continue;
    rc.c1 = Math.min(rc.c1, p.c1);
    rc.r1 = Math.min(rc.r1, p.r1);
    rc.c2 = Math.max(rc.c2, p.c1);
    rc.r2 = Math.max(rc.r2, p.r1);
  }
  return rc.c2 < 0 ? null : rc;
}

/** El libro como lo pide «Ir a». */
const libroIrA = (m: SheetModel, activa = m.active): LibroIrA => ({
  hojas: m.sheets.map((x) => x.name),
  activa,
  nombres: m.names,
});

/** Cuántos valores se leen como mucho del rango de una lista. */
const MAX_LISTA = 5000;

/**
 * La validación con su lista al día: si sale de un rango o de un nombre, lo que hay AHORA en
 * él, sin vacíos ni repetidos; y si sale de una fórmula (`=INDIRECT($A2)`, la lista que depende
 * de otra), lo que da para la celda `en`. Si ya no se puede leer (se borró la hoja o el nombre),
 * se queda con lo que había al crearla.
 */
function conListaViva(
  v: DataValidation,
  m: SheetModel,
  engine: Engine,
  activa = m.active,
  en?: Pos,
): DataValidation {
  if ((v.type ?? 'list') !== 'list' || !v.formula) return v;
  const d = irA(v.formula, libroIrA(m, activa));
  const hoja = 'error' in d ? undefined : m.sheets[d.hoja];
  if ('error' in d || !hoja) {
    const de = parseRangeRef(v.range);
    const aqui = m.sheets[activa];
    if (!en || !de || !aqui) return v;
    const f = shiftRefs(v.formula, en.c - de.c1, en.r - de.r1);
    const valores = engine.evaluateMatrix(aqui.name, f, en.c, en.r).flat().slice(0, MAX_LISTA);
    if (valores.some((x) => x instanceof FormulaError)) return v;
    const textos = valores.map((x) => verCelda(x, undefined).trim()).filter((x) => x !== '');
    return { ...v, values: [...new Set(textos)] };
  }
  const u = engine.usedRange(hoja.name); // una columna entera son un millón de filas vacías
  const vistos = new Set<string>();
  for (let r = d.r1; r <= Math.min(d.r2, u.maxRow) && vistos.size < MAX_LISTA; r++) {
    for (let c = d.c1; c <= Math.min(d.c2, u.maxCol); c++) {
      const ref = A1(c, r);
      const texto = verCelda(engine.getValue(hoja.name, ref), hoja.formats?.[ref]).trim();
      if (texto !== '') vistos.add(texto);
    }
  }
  return { ...v, values: [...vistos] };
}

/** Geometría fija de la rejilla, en PÍXELES. La usan los offsets sticky de
 *  congelar paneles, el asa de autorelleno y todas las capas superpuestas.
 *
 *  Y las clases de la rejilla se escriben en px por ESTO: antes eran `w-10`,
 *  `w-24` y `h-6`, que son rem. Con la base del navegador en 14 px —un ajuste de
 *  accesibilidad corriente— `w-10` mide 35 px mientras esta constante sigue
 *  diciendo 40, y las dos capas se separan 5 px por columna. Si se cambia un
 *  número de aquí, hay que cambiar su clase `w-[…px]`/`h-[…px]` a la vez. */
const HEAD_W = 40;
const CELL_W = ANCHO_SERIE;
/** Lienzo fuera de pantalla para `measureText` (autoajuste de columnas): uno para todo. */
let lienzoMedida: HTMLCanvasElement | null = null;
const CELL_H = ALTO_SERIE;

/** Grosor de un carril del canalón de esquema (un carril por nivel de outline). */
const OUTLINE_STEP = 14;
/** Aire extra del canalón (deja sitio al botón +/− del carril más profundo). */
const OUTLINE_PAD = 5;
/** Lo que ocupa el canalón con ese número de niveles. */
const canalon = (niveles: number): number =>
  niveles > 0 ? niveles * OUTLINE_STEP + OUTLINE_PAD : 0;

/** Azul de selección (canvas/superficies.css): lo que se señala está sobre papel blanco en los dos temas. */
const ACCENT = 'var(--editor-select, var(--sytue-primary-500))';
/** El velo de la fila y la columna de la celda activa: plano, y por encima del relleno. */
const VELO_CRUZ = `inset 0 0 0 999px color-mix(in srgb, ${ACCENT} 9%, transparent)`;
/** Tinta del contenido sobre papel blanco (negro de marca de CONTENT_PALETTE, §5). */
const INK = CONTENT_PALETTE[0];
/** Rojo de marca (CONTENT_PALETTE, §5) para marcar valores fuera de la validación. */
const DANGER = CONTENT_PALETTE[5];

const SEL_STYLE = { boxShadow: `inset 0 0 0 2px ${ACCENT}` };

/** Id de una fila o columna (anclas.ts), con el mismo patrón que el servicio (`reIDAncla`). */
const ID_ANCLA = /^[A-Za-z0-9_-]{1,64}$/;
/** Tope de la lista de anclas de un eje (el de `materializar` en anclas.ts). */
const MAX_ANCLAS_HOJA = 20_000;

/** Violeta de marca (CONTENT_PALETTE, §5): el triángulo de una celda comentada, como el de los
 *  comentarios de Excel. Va sobre papel blanco en los dos temas. */
const MARCA_COMENTARIO = CONTENT_PALETTE[9];
/** El triángulo de la esquina superior derecha, por encima de la barra de datos si la hay. */
const TRIANGULO_COMENTARIO = `linear-gradient(225deg, ${MARCA_COMENTARIO} 50%, transparent 50%)`;

/** El marco de la celda de un hilo con el puntero encima en el panel (el violeta de la marca). */
const RESALTE_COMENTARIO = `inset 0 0 0 2px ${MARCA_COMENTARIO}`;

/** El estilo de una celda con su marca de comentario. */
function conMarcaDeComentario(style: Record<string, string> | undefined): Record<string, string> {
  const barra = style?.backgroundImage;
  return {
    ...style,
    backgroundImage: barra ? `${TRIANGULO_COMENTARIO}, ${barra}` : TRIANGULO_COMENTARIO,
    backgroundSize: barra ? '7px 7px, auto' : '7px 7px',
    backgroundPosition: barra ? 'right top, left top' : 'right top',
    backgroundRepeat: 'no-repeat',
  };
}

/** Lo que dice la marca: el primer comentario con su autor y, si hay más hilos, cuántos. */
function textoDeMarca(m: MarcaComentario, t: DocsT): string {
  const primero = t('sheet.comment.mark', { author: autorDe(m.primero), text: m.primero.body });
  return m.hilos > 1 ? `${primero} ${t('sheet.comment.more', { n: m.hilos - 1 })}` : primero;
}

/** El `title` de una celda: el aviso de su enlace y el de su comentario, si los tiene. */
function tituloDeCelda(
  enlace: string | null,
  marca: MarcaComentario | undefined,
  t: DocsT,
): string | undefined {
  const partes = [enlace, marca ? textoDeMarca(marca, t) : null].filter((x) => x !== null);
  return partes.length > 0 ? partes.join('\n') : undefined;
}

/** Lo mínimo que tiene que llevar una celda para poder ser un enlace (ver ./enlaces). */
const PISTA_ENLACE = /hyperlink|https?:|mailto:/i;

/** Enlace que abre la celda (c,r) de una hoja: el destino de su HYPERLINK o la URL escrita
 *  en ella (solo http/https/mailto; ver ./enlaces). */
function enlaceEnHoja(s: SheetData | undefined, eng: Engine, c: number, r: number): string | null {
  const raw = s?.cells[refOf({ c, r })] ?? '';
  // Corte barato antes de parsear: el render pasa por aquí con cada celda visible.
  if (!s || !PISTA_ENLACE.test(raw)) return null;
  return enlaceDeCelda(raw, (f) => eng.evaluate(s.name, f, c, r));
}

/** Estilo de una celda FUSIONANDO el fill condicional, la barra de datos y la
 *  selección: el ancla marca con boxShadow (compatible con fondo), el rango tiñe
 *  el fill con color-mix, y la barra de datos va como `background-image` (bordes
 *  duros, sin degradado visible) por encima del color de relleno. */
function cellStyle(
  isSel: boolean,
  inRange: boolean,
  fill: string | null,
  bar?: CellDataBar,
): Record<string, string> | undefined {
  const out: Record<string, string> = {};
  if (bar) out.backgroundImage = dataBarBackground(bar);
  if (isSel) {
    Object.assign(out, SEL_STYLE);
    if (fill !== null) out.backgroundColor = fill;
  } else if (inRange) {
    out.backgroundColor =
      fill !== null
        ? `color-mix(in srgb, ${ACCENT} 12%, ${fill})`
        : `color-mix(in srgb, ${ACCENT} 12%, var(--editor-page-bg, white))`;
  } else if (fill !== null) {
    out.backgroundColor = fill;
  }
  return Object.keys(out).length > 0 ? out : undefined;
}

// El anillo canónico vive en `@sytue/ui/styles.css` (.sytue-focus-ring): una sola
// definición para toda la suite, en vez de la copia que cada fichero perdía a su manera.
const FOCUS_RING = 'sytue-focus-ring';
/** `id` del campo de la barra fx, al que apunta el botón de desplegarla. Uno por página
 *  basta: la hoja de cálculo es el único editor montado. */
const FX_CAMPO_ID = 'sytue-hoja-fx';

/** `id` DOM de una celda, para que la rejilla pueda apuntarla con aria-activedescendant.
 *  Con prefijo porque «A1» a secas es un identificador demasiado goloso para colisionar. */
const cellDomId = (ref: string): string => `sytue-cell-${ref}`;

/* ---------- UX de edición de fórmulas (autocompletado, hints, refs, F4, color) ----------
 * Nombres de función EN VIVO del registro del motor (cobertura completa; el
 * registro es estático, se construye una vez). El resto de la lógica de texto/
 * cursor es pura y vive en ./formula-edit (con tests). */
/** Lo que mueve cada flecha, en columnas y filas. */
const FLECHAS: Readonly<Record<string, readonly [number, number] | undefined>> = {
  ArrowUp: [0, -1],
  ArrowDown: [0, 1],
  ArrowLeft: [-1, 0],
  ArrowRight: [1, 0],
};
/** El cuerpo de la letra de una celda sin tamaño propio (`text-sm`). */
const PX_LETRA = 14;
const FN_NAMES: readonly string[] = nombresDeFunciones();

/** Un color por referencia distinta de una fórmula; se cicla cada seis.
 *
 *  Salen de tokens (§8) y no de la paleta de CONTENIDO: esto es feedback de la interfaz
 *  —qué trozo de la fórmula es qué marco de la rejilla—, no un color que alguien eligió
 *  para su documento. Con los de contenido, tres de los seis quedaban por debajo de AA
 *  sobre el papel (3,19-3,74:1) y cuatro sobre la barra fx en tema oscuro. */
const REF_COUNT = 6;
const refColor = (i: number): string => `var(--editor-ref-${(i % REF_COUNT) + 1})`;
/** La misma referencia, para la barra fx: vive en el cromo, que sí cambia con el tema. */
const refFxColor = (i: number): string => `var(--editor-ref-fx-${(i % REF_COUNT) + 1})`;

/** Sugerencia del autocompletado de fórmula: función, nombre definido, tabla o columna. */
interface AcItem {
  label: string;
  kind: 'fn' | 'name' | 'table' | 'column';
}
/** Estado del autocompletado bajo el cursor: qué ofrecer y qué tramo sustituir. */
interface AcState {
  items: AcItem[];
  /** Inicio del token a sustituir al aceptar. */
  start: number;
  /** Fin del token a sustituir (= cursor). */
  end: number;
}

/** HTML del texto de una fórmula con cada referencia envuelta en un <span> de su
 *  color (el mismo que el marco sobre la rejilla). El resto va escapado.
 *
 *  `color` distingue las dos superficies: la celda se edita sobre el papel y la barra fx
 *  vive en el cromo, que en tema oscuro es casi negro. */
function tintedFormulaHtml(
  text: string,
  refs: readonly FormulaRef[],
  color: (i: number) => string = refColor,
): string {
  let out = '';
  let pos = 0;
  for (const r of refs) {
    if (r.start < pos) continue; // solaparía (defensivo)
    out += escapeHtml(text.slice(pos, r.start));
    out += `<span style="color:${color(r.colorIndex)}">${escapeHtml(r.text)}</span>`;
    pos = r.end;
  }
  return out + escapeHtml(text.slice(pos));
}

/** Offset de texto del cursor dentro de un contenteditable; null si el cursor no
 *  está en él. Cuenta el texto visible (los <span> de tinte no alteran offsets). */
function caretOffsetIn(el: HTMLElement): number | null {
  const s = window.getSelection();
  if (!s || s.rangeCount === 0) return null;
  const range = s.getRangeAt(0);
  if (!el.contains(range.startContainer)) return null;
  const pre = range.cloneRange();
  pre.selectNodeContents(el);
  pre.setEnd(range.startContainer, range.startOffset);
  return pre.toString().length;
}

/** Lo elegido del texto de una celda abierta, en caracteres; null si no hay nada, si es todo o si la
 *  celda es una fórmula o un número, que no llevan letra por partes. */
function trozoElegido(el: HTMLElement): Trozo | null {
  const s = window.getSelection();
  const r = s && s.rangeCount > 0 ? s.getRangeAt(0) : null;
  if (!r || r.collapsed || !el.contains(r.commonAncestorContainer)) return null;
  const hasta = (nodo: Node, n: number): number => {
    const pre = document.createRange();
    pre.selectNodeContents(el);
    pre.setEnd(nodo, n);
    const caja = document.createElement('div');
    caja.append(pre.cloneContents());
    return Array.from(rawText(caja.innerHTML)).length;
  };
  const texto = rawText(el.innerHTML);
  const trozo = {
    desde: hasta(r.startContainer, r.startOffset),
    hasta: hasta(r.endContainer, r.endOffset),
  };
  const entero = trozo.hasta - trozo.desde >= Array.from(texto).length;
  return entero || trozo.desde === trozo.hasta || !admiteTrozos(texto) ? null : trozo;
}

/** Elige esos caracteres del texto de una celda abierta. */
function elegirTrozo(el: HTMLElement, t: Trozo): void {
  const r = document.createRange();
  r.selectNodeContents(el);
  let i = 0;
  const nodos = document.createTreeWalker(el, NodeFilter.SHOW_TEXT);
  for (let n = nodos.nextNode(); n; n = nodos.nextNode()) {
    const texto = n.textContent ?? '';
    const letras = Array.from(texto);
    const en = (k: number): number => letras.slice(0, k - i).join('').length;
    if (t.desde >= i && t.desde < i + letras.length) r.setStart(n, en(t.desde));
    if (t.hasta > i && t.hasta <= i + letras.length) r.setEnd(n, en(t.hasta));
    i += letras.length;
  }
  const s = window.getSelection();
  s?.removeAllRanges();
  s?.addRange(r);
}

/** Coloca el cursor en un offset de texto de un contenteditable (recorre los
 *  nodos de texto sumando longitudes; al final si se pasa). */
function setCaretOffsetIn(el: HTMLElement, offset: number): void {
  const s = window.getSelection();
  if (!s) return;
  const range = document.createRange();
  let remaining = offset;
  const walk = (node: Node): boolean => {
    if (node.nodeType === Node.TEXT_NODE) {
      const len = node.textContent?.length ?? 0;
      if (remaining <= len) {
        range.setStart(node, remaining);
        return true;
      }
      remaining -= len;
      return false;
    }
    for (const child of Array.from(node.childNodes)) if (walk(child)) return true;
    return false;
  };
  if (walk(el)) range.collapse(true);
  else {
    range.selectNodeContents(el);
    range.collapse(false);
  }
  s.removeAllRanges();
  s.addRange(range);
}

/* ---------- Modelo y utilidades puras ---------- */

type Pos = { c: number; r: number };
type Rect = { c1: number; c2: number; r1: number; r2: number };
/** Fórmula en edición (celda o barra fx) y posición del cursor. */
type FxEditState = { surface: 'cell' | 'bar'; text: string; caret: number };

function clamp(n: number, min: number, max: number): number {
  return Math.min(max, Math.max(min, n));
}

function colName(c: number): string {
  return numToCol(c);
}

function refOf(pos: Pos): string {
  return `${colName(pos.c)}${pos.r + 1}`;
}

function rectOf(sel: Pos, ext: Pos | null): Rect {
  const e = ext ?? sel;
  return {
    c1: Math.min(sel.c, e.c),
    c2: Math.max(sel.c, e.c),
    r1: Math.min(sel.r, e.r),
    r2: Math.max(sel.r, e.r),
  };
}

function emptyModel(): SheetModel {
  return {
    active: 0,
    sheets: conIdsDeHoja([{ name: editorT()('sheet.defaultName', { n: 1 }), cells: {} }]),
  };
}

/* ---------- Motor de fórmulas (@sytue/formula) ----------
 * El formato de celda (envoltorio HTML canónico alineación→negrita→cursiva) y
 * los helpers puros (escapeHtml/stripHtml/parseCell/renderCellHtml/rawText/
 * isFormula/shiftCellHtml) viven en ./format (compartidos con el pegado).
 */

/* El motor (construirlo entero, ponerlo al día con la diferencia de un modelo al
 * siguiente y las filas que oculta el filtro) vive en ./motor-vivo. */

/** Un motor nuevo y completo para un modelo hipotético (sondas de Buscar objetivo,
 *  ordenar, pivots…): no se conserva, así que no hace falta sincronizarlo. */
function buildEngine(model: SheetModel): Engine {
  return construirMotor(model).engine;
}

/* ---------- Autofiltro persistente (pestaña Datos) ---------- */

/* ---------- Saneado de carga ---------- */

/** Hoja persistida → saneada: conserva los campos opcionales (formats,
 *  condFormats, freeze, charts) descartando basura; los docs viejos
 *  (solo name+cells) cargan exactamente igual que antes. */
/** Las listas de anclas de una hoja (anclas.ts) tal como vienen del contenido guardado:
 *  ids válidos y únicos, con el mismo tope que al materializarlas, y bases enteras. */
function sanitizeAnclas(
  s: SheetData,
): Pick<SheetData, 'rowIds' | 'rowBase' | 'colIds' | 'colBase'> {
  const out: Pick<SheetData, 'rowIds' | 'rowBase' | 'colIds' | 'colBase'> = {};
  const lista = (raw: unknown): { id: string }[] | null => {
    if (!Array.isArray(raw) || raw.length > MAX_ANCLAS_HOJA) return null;
    const vistos = new Set<string>();
    for (const x of raw) {
      const id = (x as { id?: unknown } | null)?.id;
      if (typeof id !== 'string' || !ID_ANCLA.test(id) || vistos.has(id)) return null;
      vistos.add(id);
    }
    return (raw as { id: string }[]).map((x) => ({ id: x.id }));
  };
  const base = (raw: unknown): number | null =>
    Number.isSafeInteger(raw) && (raw as number) >= 0 ? (raw as number) : null;
  const filas = lista(s.rowIds);
  if (filas) {
    out.rowIds = filas;
    const b = base(s.rowBase);
    if (b !== null) out.rowBase = b;
  }
  const cols = lista(s.colIds);
  if (cols) {
    out.colIds = cols;
    const b = base(s.colBase);
    if (b !== null) out.colBase = b;
  }
  return out;
}

/** Anchos o altos guardados: medidas de verdad y con índice de la hoja. */
function sanitizeMedidas(raw: unknown, tope: number): Record<string, number> | null {
  if (typeof raw !== 'object' || raw === null) return null;
  const out: Record<string, number> = {};
  for (const [k, v] of Object.entries(raw)) {
    const i = Number(k);
    if (Number.isInteger(i) && i >= 0 && i < tope && typeof v === 'number' && Number.isFinite(v))
      out[String(i)] = v;
  }
  return Object.keys(out).length > 0 ? out : null;
}

export function sanitizeSheet(s: SheetData, i: number): SheetData {
  const out: SheetData = {
    ...(typeof s.id === 'string' && s.id !== '' ? { id: s.id } : {}),
    name:
      typeof s.name === 'string' && s.name !== ''
        ? s.name
        : editorT()('sheet.defaultName', { n: i + 1 }),
    cells: s.cells && typeof s.cells === 'object' ? s.cells : {},
  };
  if (typeof s.tabColor === 'string' && /^#[0-9a-f]{6}$/i.test(s.tabColor))
    out.tabColor = s.tabColor;
  if (s.hidden === true) out.hidden = true;
  if (s.hideGrid === true) out.hideGrid = true;
  if (s.hideHeadings === true) out.hideHeadings = true;
  const watches = saneaVigiladas(s.watches);
  if (watches) out.watches = watches;
  Object.assign(out, codigoDe(s));
  const print = sanearImpresion(s.print);
  if (print) out.print = print;
  // Las medidas y las combinadas no se copiaban: un libro con ellas las perdía al abrirse
  // en la web, y el siguiente guardado se las quitaba a todos.
  const colWidths = sanitizeMedidas(s.colWidths, MAX_COLS);
  if (colWidths) out.colWidths = colWidths;
  const rowHeights = sanitizeMedidas(s.rowHeights, MAX_ROWS);
  if (rowHeights) out.rowHeights = rowHeights;
  if (Array.isArray(s.merges)) {
    const merges = s.merges.filter((m): m is string => typeof m === 'string' && !!parseRangeRef(m));
    if (merges.length > 0) out.merges = merges;
  }
  if (s.formats && typeof s.formats === 'object') {
    const formats: Record<string, NumFmt> = {};
    for (const ref in s.formats) {
      const f = sanitizeNumFmt(s.formats[ref]);
      if (f) formats[ref] = f;
    }
    if (Object.keys(formats).length > 0) out.formats = formats;
  }
  if (s.styles && typeof s.styles === 'object') {
    const styles: Record<string, CellStyle> = {};
    for (const ref in s.styles) {
      const st = sanitizeCellStyle(s.styles[ref]);
      if (st) styles[ref] = st;
    }
    if (Object.keys(styles).length > 0) out.styles = styles;
  }
  if (Array.isArray(s.condFormats)) {
    const rules: CondRule[] = [];
    for (const r of s.condFormats) {
      const rule = sanitizeCondRule(r);
      if (rule) rules.push(rule);
    }
    if (rules.length > 0) out.condFormats = rules;
  }
  if (Array.isArray(s.validations)) {
    const vals: DataValidation[] = [];
    for (const v of s.validations) {
      const val = sanitizeDataValidation(v);
      if (val) vals.push(val);
    }
    if (vals.length > 0) out.validations = vals;
  }
  if (Array.isArray(s.sparklines)) {
    const sparks: Sparkline[] = [];
    for (const sp of s.sparklines) {
      const x = sanitizeSparkline(sp);
      if (x) sparks.push(x);
    }
    if (sparks.length > 0) out.sparklines = sparks;
  }
  if (s.freeze && typeof s.freeze === 'object') {
    out.freeze = {
      cols: clamp(Math.trunc(Number(s.freeze.cols) || 0), 0, MAX_COLS - 1),
      rows: clamp(Math.trunc(Number(s.freeze.rows) || 0), 0, MAX_ROWS - 1),
    };
  }
  const split = out.freeze ? undefined : sanearDivision(s.split);
  if (split) out.split = split;
  if (s.autofilter && typeof s.autofilter === 'object') {
    const af = s.autofilter;
    const c1 = clamp(Math.trunc(Number(af.c1) || 0), 0, MAX_COLS - 1);
    const c2 = clamp(Math.trunc(Number(af.c2) || 0), c1, MAX_COLS - 1);
    const row = clamp(Math.trunc(Number(af.row) || 0), 0, MAX_ROWS - 1);
    const out2: SheetAutoFilter = { row, c1, c2 };
    if (af.excl && typeof af.excl === 'object') {
      const excl: Record<string, string[]> = {};
      for (const key in af.excl) {
        const c = Number(key);
        const vals = af.excl[key];
        if (Number.isInteger(c) && c >= c1 && c <= c2 && Array.isArray(vals)) {
          const list = vals.filter((v): v is string => typeof v === 'string');
          if (list.length > 0) excl[String(c)] = list;
        }
      }
      if (Object.keys(excl).length > 0) out2.excl = excl;
    }
    const cond = sanitizeFilterConds(af.cond, c1, c2);
    if (cond) out2.cond = cond;
    out.autofilter = out2;
  }
  if (Array.isArray(s.tables)) {
    const tables: SheetTable[] = [];
    for (const t of s.tables) {
      const tb = sanitizeTable(t);
      if (tb) tables.push(tb);
    }
    if (tables.length > 0) out.tables = tables;
  }
  if (Array.isArray(s.externalTables)) {
    const ext: ExternalTable[] = [];
    for (const e of s.externalTables) {
      const et = sanitizeExternalTable(e);
      if (et) ext.push(et);
    }
    if (ext.length > 0) out.externalTables = ext;
  }
  if (Array.isArray(s.charts)) {
    const charts: ChartSpec[] = [];
    for (const ch of s.charts) {
      const spec = sanitizeChartSpec(ch);
      if (spec) charts.push(spec);
    }
    if (charts.length > 0) out.charts = charts;
  }
  if (Array.isArray(s.figures)) {
    const figures = s.figures.flatMap((f) => sanitizeFigure(f) ?? []);
    if (figures.length > 0) out.figures = figures;
  }
  if (Array.isArray(s.slicers)) {
    const slicers: Slicer[] = [];
    for (const sl of s.slicers) {
      const x = sanitizeSlicer(sl);
      if (x) slicers.push(x);
    }
    if (slicers.length > 0) out.slicers = slicers;
  }
  if (s.protect) {
    const prot = sanitizeProtection(s.protect);
    if (prot) out.protect = prot;
  }
  if (Array.isArray(s.pivots)) {
    const pivots: SheetPivot[] = [];
    for (const raw of s.pivots) {
      const pv = sanitizePivot(raw);
      if (pv && !pivots.some((x) => x.name === pv.name)) pivots.push(pv);
    }
    if (pivots.length > 0) out.pivots = pivots;
  }
  // La identidad de filas y columnas (anclas.ts): sin ella, al volver a abrir el libro
  // las anclas de los cursores y de los comentarios de celda caerían en otra fila.
  Object.assign(out, sanitizeAnclas(s));
  const rowGroups = sanitizeGroups(s.rowGroups, MAX_ROWS);
  if (rowGroups.length > 0) out.rowGroups = rowGroups;
  const colGroups = sanitizeGroups(s.colGroups, MAX_COLS);
  if (colGroups.length > 0) out.colGroups = colGroups;
  Object.assign(out, posicionResumen(s.summary, out));
  const hiddenRows = sanitizeSpans(s.hiddenRows, MAX_ROWS);
  if (hiddenRows.length > 0) out.hiddenRows = hiddenRows;
  const hiddenCols = sanitizeSpans(s.hiddenCols, MAX_COLS);
  if (hiddenCols.length > 0) out.hiddenCols = hiddenCols;
  if (Array.isArray(s.scenarios)) {
    const scenarios: Scenario[] = [];
    const names = new Set<string>();
    for (const sc of s.scenarios) {
      const x = sanitizeScenario(sc);
      if (x && !names.has(x.name)) {
        names.add(x.name);
        scenarios.push(x);
      }
    }
    if (scenarios.length > 0) out.scenarios = scenarios;
  }
  return out;
}

const PERDIDAS: readonly Perdida[] = ['macros', 'images', 'print'];

/** Lo que el fichero traía y el libro no guarda, si lo dice, y si se le devuelven sus macros. */
function perdidasDe(m: SheetModel): Pick<SheetModel, 'lost' | 'macros' | 'codeName'> {
  const lost = Array.isArray(m.lost) ? PERDIDAS.filter((x) => m.lost?.includes(x)) : [];
  return {
    ...(lost.length > 0 ? { lost } : {}),
    ...(m.macros === true ? { macros: true } : {}),
    ...codigoDe(m),
  };
}

/** Cómo se llama el libro o una hoja en las macros de su fichero. */
function codigoDe(x: { codeName?: unknown }): { codeName?: string } {
  return typeof x.codeName === 'string' && x.codeName ? { codeName: x.codeName } : {};
}

/* ---------- Portapapeles (Ctrl+C/X/V; TSV + HTML de alta fidelidad) ---------- */

/** Contenido del portapapeles ya interpretado. */
type ClipPayload =
  { kind: 'sytue'; id: string; bloque: Bloque } | { kind: 'ajeno'; pegado: Pegado; tsv: string };

/** Inner HTML del valor de una celda: una máscara con [Color] (p. ej. negativos en
 *  rojo) envuelve el texto en un <span> con color de un conjunto FIJO (sin inyección). */
function valorHtml(v: CellValue, fmt: NumFmt | undefined): string {
  if (typeof v !== 'number' || !fmt) return escapeHtml(verCelda(v));
  const m = numeroConFormato(fmt, v);
  const t = escapeHtml(m.text);
  return m.color ? `<span style="color:${m.color}">${t}</span>` : t;
}

/** Valor mostrado (texto plano) de una celda, espejo de cellHtml sin DOM. */
function clipDisplay(s: SheetData, engine: Engine, c: number, r: number): string {
  const ref = refOf({ c, r });
  const raw = s.cells[ref] ?? '';
  const fmt = s.formats?.[ref];
  const v = engine.getValue(s.name, ref);
  return isFormula(raw) || typeof v !== 'string' ? verCelda(v, fmt) : textoLiteral(raw);
}

/** Rango → { tsv, html }: TSV de valores (interop) + tabla de alta fidelidad
 *  con data-raw/data-fmt/data-style para el pegado interno. Puro (sin DOM). `salta`: las
 *  filas que esconde el filtro, que no se copian. */
function buildClipboardPayload(
  s: SheetData,
  rect: Rect,
  engine: Engine,
  id: string,
  salta: (r: number) => boolean,
): { tsv: string; html: string } {
  const displayRows: string[][] = [];
  const merges = parseFusiones(s.merges)
    .filter((f) => f.c1 >= rect.c1 && f.r1 >= rect.r1 && f.c2 <= rect.c2 && f.r2 <= rect.r2)
    .map((f) =>
      fusionARango({
        c1: f.c1 - rect.c1,
        r1: f.r1 - rect.r1,
        c2: f.c2 - rect.c1,
        r2: f.r2 - rect.r1,
      }),
    );
  let conHueco = false;
  let filas = '';
  for (let r = rect.r1; r <= rect.r2; r++) {
    if (salta(r)) {
      conHueco = true;
      continue;
    }
    const drow: string[] = [];
    filas += `<tr data-r="${r}">`;
    for (let c = rect.c1; c <= rect.c2; c++) {
      const ref = refOf({ c, r });
      const display = clipDisplay(s, engine, c, r);
      drow.push(display);
      // Fórmula OCULTA de una hoja protegida: se copia su VALOR, nunca el «=…».
      // La celda y la barra fx ya la escondían, pero el `data-raw` del
      // portapapeles la sacaba entera con un Ctrl+C.
      const stored = s.cells[ref] ?? '';
      const v = engine.getValue(s.name, ref);
      // Su valor tal como se guarda, para pegar solo los valores: lo que se ve va redondeado y
      // con los signos de cada idioma.
      const valor = typeof v === 'string' ? textoForzado(v) : formatCellValue(v);
      const raw =
        isFormulaHidden(!!s.protect, s.styles?.[ref]) && isFormula(stored)
          ? escapeHtml(valor)
          : stored;
      const fmt = s.formats?.[ref];
      const style = s.styles?.[ref];
      const attrs =
        (typeof v === 'number' ? ` data-v="${v}"` : '') +
        (valor === display ? '' : ` data-valor="${escapeHtml(valor)}"`) +
        (raw === '' ? '' : ` data-raw="${escapeHtml(raw)}"`) +
        (fmt ? ` data-fmt="${escapeHtml(JSON.stringify(fmt))}"` : '') +
        (style ? ` data-style="${escapeHtml(JSON.stringify(style))}"` : '');
      filas += `<td${attrs}>${escapeHtml(display)}</td>`;
    }
    filas += '</tr>';
    displayRows.push(drow);
  }
  // Con filas que faltan, una combinada ya no sabría cuántas ocupa.
  const juntas = conHueco || merges.length === 0 ? '' : ` data-merges="${merges.join(' ')}"`;
  const html = `<table data-sytue-sheet="1" data-id="${id}" data-c0="${rect.c1}"${juntas}><tbody>${filas}</tbody></table>`;
  return { tsv: serializeTsv(displayRows), html };
}

function safeJson(text: string | null): unknown {
  if (!text) return null;
  try {
    return JSON.parse(text);
  } catch {
    return null;
  }
}

/** El número de un atributo del portapapeles; null si no lo hay. */
function numeroDe(texto: string | null): number | null {
  const n = Number(texto);
  return texto === null || texto === '' || !Number.isFinite(n) ? null : n;
}

/** HTML del portapapeles → ClipPayload si es nuestra tabla de alta fidelidad; null si no. */
async function parseSytueHtml(html: string): Promise<ClipPayload | null> {
  if (!html.includes('data-sytue-sheet')) return null;
  const doc = await parsearHtml(html);
  const table = elementosHtml(doc, new Set(['table'])).find(
    (el) => attrHtml(el, 'data-sytue-sheet') !== null,
  );
  if (!table) return null;
  const indice = (el: ElementoHtml, attr: string): number =>
    Math.max(0, Math.trunc(Number(attrHtml(el, attr)) || 0));
  const filas: number[] = [];
  const celdas: CeldaCopiada[][] = [];
  for (const tr of elementosHtml(table, new Set(['tr']))) {
    const row = elementosHtml(tr, new Set(['td'])).map((td) => ({
      raw: attrHtml(td, 'data-raw') ?? '',
      fmt: sanitizeNumFmt(safeJson(attrHtml(td, 'data-fmt'))),
      style: sanitizeCellStyle(safeJson(attrHtml(td, 'data-style'))),
      valor: attrHtml(td, 'data-valor') ?? textoHtml(td),
      num: numeroDe(attrHtml(td, 'data-v')),
    }));
    if (row.length === 0) continue;
    filas.push(indice(tr, 'data-r'));
    celdas.push(row);
  }
  if (celdas.length === 0) return null;
  const merges = (attrHtml(table, 'data-merges') ?? '').split(' ').filter(parseRangeRef);
  return {
    kind: 'sytue',
    id: attrHtml(table, 'data-id') ?? '',
    bloque: { c0: indice(table, 'data-c0'), filas, celdas, merges },
  };
}

/** Escribe TSV + HTML en el portapapeles (con reserva a writeText). */
async function writeClipboard(tsv: string, html: string): Promise<void> {
  const nav = navigator.clipboard;
  if (nav && 'write' in nav && typeof ClipboardItem !== 'undefined') {
    await nav.write([
      new ClipboardItem({
        'text/plain': new Blob([tsv], { type: 'text/plain' }),
        'text/html': new Blob([html], { type: 'text/html' }),
      }),
    ]);
    return;
  }
  if (nav?.writeText) {
    await nav.writeText(tsv);
    return;
  }
  throw new Error('sin portapapeles');
}

/** Lo copiado: nuestra tabla, si la trae, o su texto; null si no hay nada que pegar. */
async function leerCopiado(html: string, texto: string): Promise<ClipPayload | null> {
  const propio = await parseSytueHtml(html);
  if (propio) return propio;
  return texto === ''
    ? null
    : { kind: 'ajeno', pegado: await leerPegado(parseTsv(texto), html), tsv: texto };
}

/** Lee el portapapeles: prioriza nuestra tabla (fidelidad), si no TSV de texto. */
async function readClipboard(): Promise<ClipPayload | null> {
  const nav = navigator.clipboard;
  if (nav && 'read' in nav) {
    try {
      const de = async (it: ClipboardItem, tipo: string): Promise<string> =>
        it.types.includes(tipo) ? (await it.getType(tipo)).text() : '';
      for (const it of await nav.read()) {
        const copiado = await leerCopiado(await de(it, 'text/html'), await de(it, 'text/plain'));
        if (copiado) return copiado;
      }
    } catch {
      /* algunos navegadores no permiten read(); se prueba readText */
    }
  }
  return nav?.readText ? leerCopiado('', await nav.readText()) : null;
}

/** Las filas por las que se puede ordenar de izquierda a derecha: caben en una lista. */
const MAX_FILAS_ORDEN = 100;

/** Días y meses para las series: los del idioma, y los del español y el inglés. */
const listasDeSeries = (): string[][] =>
  [...new Set([documentLocale(), 'es', 'en'])].flatMap(listasDelIdioma);

/* ---------- Componente ---------- */

/** Lo que recorre «Ir a especial»: la clase y el rango en el que se busca (el que había al
 *  empezar: la selección se va moviendo por él), y por cuál va. */
interface PeticionEspecial {
  clase: ClaseEspecial;
  hoja: string;
  rect: Rect;
  i: number;
  n: number;
}

/** Un dato escrito a mano que no cumple la validación de su celda. */
const noCumple = (dv: DataValidation | null, html: string): boolean =>
  dv !== null && html !== '' && !validateValue(dv, textoLiteral(html));

/** El reloj, para el antirebote de `notifyProtected`. Aparte porque ese manejador viaja
 *  dentro de `commandActionsRef`, que se arma en el render, y `react(purity)` da por
 *  hecho que lo que se pasa a un hook durante el render puede ejecutarse ahí; nunca
 *  se ejecuta: solo lo llaman los comandos y los manejadores de teclado. */
const ahoraMs = (): number => Date.now();

export function SheetCanvas({ ctx }: { ctx: EditorContext }): JSX.Element {
  const t = useT();
  const { notify } = useToast();
  const gridRef = useRef<HTMLDivElement>(null);
  /** Contenedor con scroll de la rejilla: da la altura visible a Re Pág/Av Pág. */
  const scrollRef = useRef<HTMLDivElement>(null);
  /** Arrastre de SELECCIÓN en curso: por celdas, por cabeceras de columna o de
   *  fila. null = ninguno (el arrastre de point-and-click de fórmulas es otro). */
  const selDragRef = useRef<'cell' | 'col' | 'row' | null>(null);
  const [model, setModel] = useState<SheetModel>(emptyModel);
  const [sel, setSel] = useState<Pos>({ c: 0, r: 0 });
  const [ext, setExtRaw] = useState<Pos | null>(null);
  /** Rectángulo de una selección múltiple cuando Intro/Tab mueve la celda activa por dentro
   *  sin colapsar el rango; cualquier nueva selección (`setExt`) lo limpia. */
  const [rangoSel, setRangoSel] = useState<Rect | null>(null);
  const setExt = (v: Pos | null): void => {
    setRangoSel(null);
    setExtRaw(v);
  };
  /** Lo que pintaba la celda al empezar a editarla; null si no se edita ninguna. No cambia hasta
   *  que se confirma: si el valor lo cambiara otra persona, el repintado se llevaría lo que se
   *  está escribiendo. */
  const [htmlEnEdicion, setHtmlEnEdicion] = useState<string | null>(null);
  const editing = htmlEnEdicion !== null;
  /** Cuál se edita. */
  const editadaRef = useRef<string | null>(null);
  const [fx, setFx] = useState('');
  /** Rango destino del autorelleno mientras se arrastra el asa (previsualización). */
  const [fillRect, setFillRect] = useState<Rect | null>(null);
  /** Qué enseña el resumen de la selección y si la barra fx está desplegada: preferencias
   *  del dispositivo, no del libro (`resumenBarra.ts`). */
  const [medidasResumen, setMedidasResumen] = useState(medidasRecordadas);
  const [fxDesplegada, setFxDesplegada] = useState(fxDesplegadaRecordada);
  const fillDragRef = useRef<{ src: Rect; rect: Rect | null } | null>(null);
  /** Con el dedo (`pointer: coarse`) arrastrar la rejilla la desplaza: el rango se marca con
   *  los tiradores de sus esquinas (`tiradores.ts`) y no hay asa de autorrelleno, que bajo el
   *  dedo se confundiría con el tirador de abajo. */
  const dedo = useDedo();
  /** Desplegable de validación de datos (lista) abierto sobre la celda activa. */
  const [validOpen, setValidOpen] = useState(false);
  /** Ver las fórmulas y resaltar la fila y la columna: de cada persona, no del libro. */
  const [vistaHoja, setVistaHoja] = useState(leerVistaHoja);
  /** El formato que lleva la brocha; null si no está cargada. */
  const [brocha, setBrocha] = useState<FormatoOrigen | null>(null);
  /** Las marcas de rastreo, con el libro al que corresponden: al cambiar, se quitan. */
  const [rastreo, setRastreo] = useState<{ rastro: Rastro; model: SheetModel } | null>(null);
  /** El cuadro abierto (pegado especial, ordenar, serie…) y con qué se abrió. */
  const [dialogo, setDialogo] = useState<DialogoHoja | null>(null);
  /** «Ir a especial»: qué se recorre y dónde. La lista se saca al pulsar, no se guarda. */
  const [especial, setEspecial] = useState<PeticionEspecial | null>(null);
  /** La ventana de inspección, abierta o no: de cada persona. */
  const [vigilando, setVigilando] = useState(false);
  /** La imagen o la forma elegida; su panel de formato sale abajo. */
  const [figuraElegida, setFiguraElegida] = useState<string | null>(null);
  /** Celda cuyo mensaje de entrada se cerró con Esc: no vuelve hasta moverse. */
  const [avisoCerrado, setAvisoCerrado] = useState('');
  useMobileBack(validOpen, () => setValidOpen(false));
  /** Columna cuyo desplegable de autofiltro está abierto (encabezado); null = ninguno. */
  const [filterCol, setFilterCol] = useState<number | null>(null);
  useMobileBack(filterCol !== null, () => setFilterCol(null));
  /** El formulario «Filtrar por condición» abierto en el desplegable de `filterCol`. */
  const [condOpen, setCondOpen] = useState(false);
  /** Portapapeles interno pendiente: rango origen y si fue CORTAR (mover). */
  /** Lo que trae el gesto de pegar, mientras dura. */
  const pegadoRef = useRef<ClipPayload | null>(null);
  /** Lo cortado, hasta que se pega o se copia otra cosa. */
  const clipRef = useRef<{
    id: string;
    tsv: string;
    rect: Rect;
    hoja: string | undefined;
    hojaIdx: number;
  } | null>(null);

  /* ----- edición de fórmulas: estado del editor activo (celda o barra fx) ----- */
  /** Fórmula en edición y posición del cursor; null si no se edita ninguna. */
  const [fxEdit, setFxEdit] = useState<FxEditState | null>(null);
  /** Índice resaltado del desplegable de autocompletado. */
  const [acIndex, setAcIndex] = useState(0);
  /** Autocompletado cerrado con Esc hasta que cambie el prefijo. */
  const [acDismissed, setAcDismissed] = useState(false);
  /** Espejo síncrono de fxEdit para los manejadores de arrastre (point-and-click). */
  const fxEditRef = useUltimo(fxEdit);
  /** Referencia recién insertada por clic: un nuevo clic la REEMPLAZA (criterio Excel). */
  const refInsertRef = useRef<{ start: number; end: number } | null>(null);
  /** Arrastre de selección de rango para point-and-click (ancla). `kind` marca un
   *  arrastre por CABECERAS: columna(s) entera(s) ('col') o fila(s) enteras ('row'). */
  const pickDragRef = useRef<{ anchor: Pos; kind?: 'col' | 'row' } | null>(null);
  /** Ancla de la última ref insertada por clic (para extender con Mayús+clic). */
  const pickAnchorRef = useRef<Pos | null>(null);
  /** El otro extremo de lo que se apunta: de ahí siguen las flechas. */
  const pickFocusRef = useRef<Pos | null>(null);
  /** Se ha empezado a editar tecleando, y las flechas salen de la celda o apuntan a otra (el
   *  modo «Introducir» de Excel). Con F2 o dos clics mueven el cursor por el texto. */
  const introducirRef = useRef(false);
  /** Lo que había elegido del texto de la última celda que se cerró, mientras siga siendo la activa. */
  const trozoRef = useRef<(Trozo & { sel: Pos; html: string }) | null>(null);
  /** IME en curso: no re-tintar la celda (evita romper la composición). */
  const composingRef = useRef(false);
  /** Cursor pendiente que colocar en la barra fx tras un cambio programático. */
  const pendingBarCaretRef = useRef<number | null>(null);
  /** El campo de la barra fx: `<input>` de una línea o, desplegada, `<textarea>`. */
  const fxInputRef = useRef<HTMLTextAreaElement>(null);
  /** Lo escrito en la barra y aún sin pasar a su celda. */
  const fxPendienteRef = useRef<{ pos: Pos; texto: string } | null>(null);
  const fxBackdropRef = useRef<HTMLDivElement>(null);

  /** Medida que se está arrastrando en una cabecera: se pinta sin tocar el modelo (ni el
   *  historial ni la coedición) hasta soltar. */
  const [previaMedida, setPreviaMedida] = useState<{ col: boolean; i: number; px: number } | null>(
    null,
  );
  const sheet = useMemo<SheetData>(() => {
    const base = model.sheets[model.active] ??
      model.sheets[0] ?? { name: t('sheet.defaultName', { n: 1 }), cells: {} };
    if (!previaMedida) return base;
    const { col, i, px } = previaMedida;
    return col
      ? { ...base, colWidths: { ...base.colWidths, [String(i)]: px } }
      : { ...base, rowHeights: { ...base.rowHeights, [String(i)]: px } };
  }, [model.active, model.sheets, t, previaMedida]);
  const rect = rangoSel ?? rectOf(sel, ext);

  /* Vistas de filtro PERSONALES (sheets/filtro.ts): la vista activa de cada hoja manda sobre
   * el autofiltro compartido solo en lo que ve esta persona; el modelo no se toca. */
  const vistas = useFiltroVistas(ctx.doc.id);
  const modeloVisto = useMemo<SheetModel>(
    () =>
      model.sheets.some((s) => s.autofilter && activeView(vistas.state, s.name))
        ? {
            ...model,
            sheets: model.sheets.map((s) =>
              s.autofilter
                ? { ...s, autofilter: withView(s.autofilter, activeView(vistas.state, s.name)) }
                : s,
            ),
          }
        : model,
    [model, vistas.state],
  );
  /* Motor de fórmulas: se pone al día cuando cambia el modelo (no en cada selección).
   * Vive entre ediciones y solo se le escribe lo que cambió (ver ./motor-vivo); es la
   * MISMA instancia mientras no cambien las hojas o las tablas, así que lo que se
   * memoriza a partir de él depende también de `model`. getValue da el valor
   * calculado CRUDO (el numfmt lo formatea al pintar); getRaw sigue siendo la fuente de
   * verdad que persiste (§7). */
  const motorRef = useRef<MotorVivo | null>(null);
  /* Las funciones de la librería llegan en su propio trozo (`cargarFunciones`, que
   * `tipos/hoja` pide al bajar el editor): hasta entonces el motor da #BUSY! en las
   * fórmulas que llaman a una —se pintan vacías, nunca con un valor equivocado— y las
   * demás se calculan ya. Al llegar se construye otro motor, y todo lo que depende de él
   * (filtros, formatos, gráficos) se recalcula con el nuevo. */
  const [conFunciones, setConFunciones] = useState(funcionesCargadas);
  useEffect(() => {
    if (conFunciones) return;
    let montado = true;
    cargarFunciones().then(
      () => montado && setConFunciones(true),
      // Sin red, las fórmulas siguen en espera; el siguiente montaje lo reintenta.
      () => undefined,
    );
    return () => {
      montado = false;
    };
  }, [conFunciones]);
  /* Los nombres de función de este idioma, también en su trozo: hasta que llegan, las
   * fórmulas se enseñan y se teclean con los ingleses. */
  const [conNombres, setConNombres] = useState(false);
  useEffect(() => {
    let montado = true;
    cargarRegion().then(
      () => montado && setConNombres(true),
      () => undefined,
    );
    return () => {
      montado = false;
    };
  }, []);
  const engine = useMemo(() => {
    const previo =
      motorRef.current?.engine.esperaFunciones && conFunciones ? null : motorRef.current;
    const { vivo } = sincronizarMotor(previo, modeloVisto);
    motorRef.current = vivo;
    return vivo.engine;
  }, [modeloVisto, conFunciones]);
  /** El autofiltro que ESTA persona ve: el compartido con su vista activa encima. */
  const vistaActiva = vistas.activeOf(sheet.name);
  const afVisto = useMemo(
    () => (sheet.autofilter ? withView(sheet.autofilter, vistaActiva) : undefined),
    [sheet.autofilter, vistaActiva],
  );

  /* Referencias estructuradas Tabla[Columna]: tablas resolubles del libro (el
   * mismo mapa que usa el resolutor del motor) para el autocompletado de nombres
   * de tabla/columna y el resaltado de la columna en la rejilla. */
  const book = useMemo(() => resolvableTablesOf(model), [model]);

  /** Resuelve una `Tabla[Columna]` a hoja+rectángulo para resaltarla, anclada en
   *  la celda seleccionada (para `@`/tabla implícita). null si es irresoluble. */
  const resolveStructuredRect: StructuredResolver = (s) => {
    const rr = resolveStructuredRef(book, s, { sheet: sheet.name, col: sel.c, row: sel.r });
    if (!rr || rr instanceof FormulaError) return null;
    return { sheet: rr.sheet, rect: { c1: rr.c1, r1: rr.r1, c2: rr.c2, r2: rr.r2 } };
  };

  /* Lo que se ve del contenedor de desplazamiento (px de maqueta, cuantizado a
   * bloques): decide la ventana que se pinta y empuja la extensión al desplazarse. */
  const [ventanas, setVentanas] = useState<Partial<Record<string, Vista>>>({});
  /* La ventana dividida (./division.ts). La rejilla de verdad —la que se edita, se arrastra y lee
   * un lector de pantalla— es una sola y está en el panel activo; los demás son su imagen, y al
   * pulsar en uno la rejilla se muda a él. */
  const division = sheet.freeze ? undefined : sheet.split;
  const [panelElegido, setPanelElegido] = useState<Panel>(PRIMER_PANEL);
  /** Por dónde va el corte que se está arrastrando. */
  const [arrastreCorte, setArrastreCorte] = useState<SheetSplit | null>(null);
  const panel: Panel = { x: division?.x ? panelElegido.x : 0, y: division?.y ? panelElegido.y : 0 };
  const paneles = panelesDe(division);
  const vistaDe = (p: Panel): Vista => ventanas[claveDe(p)] ?? VISTA_INICIAL;
  const vista = vistaDe(panel);
  /** Hasta dónde llega el panel que más lejos está: de ahí sale la extensión de la hoja. */
  const masLejos: Vista = {
    ...vista,
    w: Math.max(...paneles.map((p) => vistaDe(p).left + vistaDe(p).w)) - vista.left,
    h: Math.max(...paneles.map((p) => vistaDe(p).top + vistaDe(p).h)) - vista.top,
  };
  /* Extensión de la hoja: lo usado, la selección y lo que se ve, con holgura. Es local
   * del render: los manejadores registrados una sola vez la leen de stateRef
   * (cols/rows), y lo que acota una escritura usa los límites MAX_COLS/MAX_ROWS. */
  const usado = engine.usedRange(sheet.name);
  const extensionVista = extension(
    usado.maxCol,
    usado.maxRow,
    Math.max(sel.c, ext?.c ?? 0) + 1,
    Math.max(sel.r, ext?.r ?? 0) + 1,
    masLejos,
    CELL_W,
    CELL_H,
  );
  // Lo oculto a mano no ocupa sitio: la extensión se estira para llegar a lo de detrás.
  const nCols = extentPastHidden(extensionVista.cols, sheet.hiddenCols, MAX_COLS);
  const nRows = extentPastHidden(extensionVista.rows, sheet.hiddenRows, MAX_ROWS);

  /* Paneles congelados y filas visibles tras el autofiltro. */
  const freeze = sheet.freeze ?? { cols: 0, rows: 0 };
  /* Tablas con formato compiladas (parse de rango una vez): banda/rol de celda,
   * fila de totales y contorno. La fila de totales se PROTEGE del autofiltro
   * (nunca se oculta, aunque su columna filtrada tenga un valor excluido). */
  const tableRects = compileTables(sheet.tables ?? []);
  /** Lo que da color a la hoja: sus tablas y, con estilo, sus tablas dinámicas. */
  const tablasPintadas = [...tableRects, ...compilePivots(sheet.pivots ?? [])];

  /* Esquema (agrupar/subtotales): grupos de filas y columnas. Una fila/columna se
   * oculta si está en el detalle de un grupo COLAPSADO; se une a la ocultación del
   * autofiltro (filas). Sin grupos, todo esto queda inerte y la rejilla se pinta
   * idéntica a antes (RGUT/CGUT = 0, visCols = todas). */
  const rowGroups = sheet.rowGroups ?? [];
  const colGroups = sheet.colGroups ?? [];
  // Memorizado: el filtro lee una celda por fila y la hoja puede tener cien mil. Antes,
  // con cien filas fijas, se recalculaba en cada render (cada clic) sin que se notara.
  const ocultasEsquemaFiltro = useMemo(() => {
    const totals = new Set<number>();
    for (const ct of compileTables(sheet.tables ?? [])) if (ct.totals) totals.add(ct.rect.r2);
    const h = filteredRows(afVisto, engine, sheet, totals);
    for (const r of hiddenUnits(sheet.rowGroups ?? [])) h.add(r);
    return h;
    // `model` va en las dependencias aunque el cuerpo no lo lea: el motor es la MISMA instancia
    // entre ediciones (ver motor-vivo), así que lo único que avisa de que cambió una celda,
    // incluso de OTRA hoja, es el modelo.
    // oxlint-disable-next-line react-hooks/exhaustive-deps
  }, [engine, model, sheet, afVisto]);
  // Las ocultas a mano se unen aparte: dependen de la extensión (un tramo puede llegar al
  // final de la hoja y solo se recorre lo que se pinta), y la extensión cambia al
  // desplazarse, cosa que no debe volver a evaluar el filtro.
  const hidden = useMemo(() => {
    if (!sheet.hiddenRows) return ocultasEsquemaFiltro;
    const h = new Set(ocultasEsquemaFiltro);
    for (const r of spanUnits(sheet.hiddenRows, nRows)) h.add(r);
    return h;
  }, [ocultasEsquemaFiltro, sheet.hiddenRows, nRows]);
  const visRows = useMemo(() => {
    const out: number[] = [];
    for (let r = 0; r < nRows; r++) if (!hidden.has(r)) out.push(r);
    return out;
  }, [hidden, nRows]);
  const hiddenCols = useMemo(() => {
    const h = hiddenUnits(sheet.colGroups ?? []);
    for (const c of spanUnits(sheet.hiddenCols, nCols)) h.add(c);
    return h;
  }, [sheet, nCols]);
  const visCols: number[] = [];
  for (let c = 0; c < nCols; c++) if (!hiddenCols.has(c)) visCols.push(c);
  /** Índice visible de una fila (-1 si está oculta o fuera de la extensión). */
  const viOf = (r: number): number => indiceVisible(visRows, r);

  /* Canalón de esquema: un carril por nivel a la izquierda (filas) y arriba
   * (columnas). Desplaza el ORIGEN del contenido (OX/OY) sin cambiar el ancho/alto
   * de celda; toda la geometría de superposición se apoya en OX/OY y en colX().
   * ponytail: los objetos flotantes usan px absolutos y no siguen al canalón ni a lo que
   * esconden un filtro o un esquema plegado; a lo demás, sí (seguir.ts). */
  const rowLevels = maxOutlineLevel(rowGroups);
  const colLevels = maxOutlineLevel(colGroups);
  const RGUT = canalon(rowLevels);
  const CGUT = canalon(colLevels);
  // Sin encabezados («Encabezados» de la pestaña Vista) la rejilla empieza en el borde.
  const conCabeceras = !sheet.hideHeadings;
  const OX = RGUT + (conCabeceras ? HEAD_W : 0); // x del borde izquierdo de la columna 0
  const OY = CGUT + (conCabeceras ? CELL_H : 0); // y del borde superior de la fila 0
  /* x del borde izquierdo de la columna c (px de maqueta, saltando columnas
   * ocultas); colX[nCols] = borde derecho de la última columna. */
  const colX: number[] = new Array<number>(nCols + 1);
  /* Anchos y altos propios (de un .xlsx o un .ods): solo lo que se aparta de la medida de
   * serie. Sin ellos, `rowTop` es null y la geometría es la de siempre (índice × paso). */
  const hayAnchos = !!sheet.colWidths && Object.keys(sheet.colWidths).length > 0;
  const hayAltos = !!sheet.rowHeights && Object.keys(sheet.rowHeights).length > 0;
  const colW = (c: number): number => medidaDe(sheet.colWidths, c, CELL_W);
  {
    let n = 0;
    for (let c = 0; c <= nCols; c++) {
      colX[c] = OX + n;
      if (c < nCols && !hiddenCols.has(c)) n += colW(c);
    }
  }
  /* Celdas combinadas (sheets/fusiones.ts): válidas y sin solaparse, memorizadas por la lista. */
  const fusiones = useMemo(() => parseFusiones(sheet.merges), [sheet.merges]);
  /** Celdas de la hoja activa con hilos de comentario abiertos (anclaCelda.ts): llevan el
   *  triángulo en la esquina y el primer comentario en su `title`, como en Excel. */
  const marcas = useMemo(
    () => marcasDeComentarios(model, model.active, ctx.comments),
    [model, ctx.comments],
  );
  /** Borde superior de cada fila visible (+ el final de la última); null sin altos propios. */
  const rowTop = useMemo(
    () =>
      hayAltos
        ? acumulado(OY, visRows, (r) => medidaDe(sheet.rowHeights, r, CELL_H, ALTO_MAX))
        : null,
    [hayAltos, sheet.rowHeights, visRows, OY],
  );
  /** y del borde superior de la fila visible `vi`, y lo que mide. */
  const topDe = (vi: number): number => (rowTop ? (rowTop[vi] ?? 0) : OY + vi * CELL_H);
  const altoDe = (vi: number): number =>
    rowTop ? (rowTop[vi + 1] ?? 0) - (rowTop[vi] ?? 0) : CELL_H;

  /* La vista de saltos de página (paginas.ts). Lo que flota se mide donde se ve: una tarjeta de
   * gráfico crece con su leyenda. */
  const [flotantes, setFlotantes] = useState<CajaFlotante[]>([]);
  useLayoutEffect(() => {
    const grid = gridRef.current;
    if (!vistaHoja.saltos || !grid?.parentElement) return;
    const z = ctx.ui.zoom / 100;
    const o = grid.getBoundingClientRect();
    const px = (n: number): number => Math.round((n / z) * 10) / 10;
    const cajas = [...grid.parentElement.querySelectorAll('[data-figura], [data-grafico]')].map(
      (el) => {
        const b = el.getBoundingClientRect();
        const x = Math.max(px(b.left - o.left) - OX, 0);
        const y = Math.max(px(b.top - o.top) - OY, 0);
        return { x, y, w: px(b.width), h: px(b.height) };
      },
    );
    if (JSON.stringify(cajas) !== JSON.stringify(flotantes)) setFlotantes(cajas);
  }, [vistaHoja.saltos, model, flotantes, ctx.ui.zoom, OX, OY]);
  const paginasImpresas = useMemo(
    () =>
      vistaHoja.saltos
        ? paginasDeHoja(
            sheet,
            {
              fila: (r) => hidden.has(r) || isSpanHidden(sheet.hiddenRows, r),
              columna: (c) => hiddenCols.has(c) || isSpanHidden(sheet.hiddenCols, c),
            },
            flotantes,
          )
        : null,
    [vistaHoja.saltos, sheet, hidden, hiddenCols, flotantes],
  );

  /* Formato condicional avanzado: mapa ref→decoración (relleno/barra/icono),
   * recalculado SOLO al cambiar el modelo (engine) o la hoja activa, no en cada
   * selección. */
  const decorMap = useMemo(() => {
    const rules = sheet.condFormats;
    if (!rules || rules.length === 0) return EMPTY_DECOR;
    return decorDe(sheet, rules, engine);
    // `model` va en las dependencias aunque el cuerpo no lo lea: el motor es la MISMA instancia
    // entre ediciones (ver motor-vivo), así que lo único que avisa de que cambió una celda,
    // incluso de OTRA hoja, es el modelo.
    // oxlint-disable-next-line react-hooks/exhaustive-deps
  }, [engine, model, sheet]);

  /* Las validaciones de la hoja, con las listas que salen de un rango ya leídas. */
  const validRects = useMemo(
    () => compileValidations((sheet.validations ?? []).map((v) => conListaViva(v, model, engine))),
    // `model` avisa de que cambió una celda del origen de una lista: el motor es la MISMA
    // instancia entre ediciones (ver motor-vivo).
    [sheet, model, engine],
  );
  /** La de una celda: la que sale de una fórmula se calcula para cada una. */
  const validacionEn = (c: number, r: number): DataValidation | null => {
    const v = validationAt(validRects, c, r);
    return v?.formula && !v.values ? conListaViva(v, model, engine, model.active, { c, r }) : v;
  };
  const hayCasillas = validRects.some((k) => k.v.type === 'checkbox');
  const esCasilla = (c: number, r: number): boolean =>
    hayCasillas && validationAt(validRects, c, r)?.type === 'checkbox';

  /* Sparklines por celda anfitriona (barato: pocas; sin useMemo). */
  const sparkByCell = new Map<string, Sparkline>();
  for (const sp of sheet.sparklines ?? []) sparkByCell.set(sp.cell, sp);

  /* Espejo síncrono del estado para los manejadores registrados una sola vez
   * (registro de comandos del ribbon) y para leer el modelo recién aplicado. */
  const stateRef = useUltimo({
    ctx,
    model,
    sel,
    ext,
    rangoSel,
    editing,
    engine,
    visRows,
    visCols,
    ox: OX,
    oy: OY,
    rowTop,
    colX,
    fusiones,
    /** Lo que no se ve, y lo que las herramientas de la hoja tienen entre manos. */
    ocultas: hidden,
    colsOcultas: hiddenCols,
    usado,
    vistaHoja,
    vigilando,
    brocha,
    rastreo,
    /** Extensión de la hoja (lo que se recorre); los límites son MAX_COLS/MAX_ROWS. */
    cols: nCols,
    rows: nRows,
    panel,
    paneles,
  });

  /** Por dónde va cada columna y cada fila de paneles, en px de maqueta, y el contenedor de los
   *  que no son el activo, por su clave. */
  const corridaRef = useRef<Record<'x' | 'y', [number, number]>>({ x: [0, 0], y: [0, 0] });
  const espejosRef = useRef(new Map<string, HTMLElement>());
  const cajaDe = (p: Panel): HTMLElement | null => {
    const clave = claveDe(p);
    return clave === claveDe(stateRef.current.panel)
      ? scrollRef.current
      : (espejosRef.current.get(clave) ?? null);
  };

  /** Lee lo que se ve de cada panel y lo guarda cuantizado: solo repinta al cruzar de
   *  bloque. Lee refs, así que sirve igual desde el primer render que desde el último. */
  const medirVista = (): void => {
    const cur = stateRef.current;
    const z = cur.ctx.ui.zoom / 100;
    const vistas = cur.paneles.flatMap((p): [string, Vista][] => {
      const el = cajaDe(p);
      if (!el) return [];
      return [
        [
          claveDe(p),
          {
            top: cuantiza(el.scrollTop / z, VISTA_PASO_FILAS * CELL_H),
            left: cuantiza(el.scrollLeft / z, VISTA_PASO_COLS * CELL_W),
            // Un panel sin sus cabeceras enseña de celdas lo que ellas no le quitan.
            w: Math.ceil(el.clientWidth / z) + (p.x ? cur.ox : 0),
            h: Math.ceil(el.clientHeight / z) + (p.y ? cur.oy : 0),
          },
        ],
      ];
    });
    setVentanas((antes) =>
      vistas.every(([clave, v]) => {
        const a = antes[clave];
        return a && a.top === v.top && a.left === v.left && a.w === v.w && a.h === v.h;
      })
        ? antes
        : { ...antes, ...Object.fromEntries(vistas) },
    );
  };
  /** Un panel ha corrido: los de su columna van con él a lo ancho, y los de su fila, a lo alto. */
  const alDesplazar = (p: Panel): void => {
    const el = cajaDe(p);
    if (!el) return;
    const cur = stateRef.current;
    const z = cur.ctx.ui.zoom / 100;
    corridaRef.current.x[p.x] = el.scrollLeft / z;
    corridaRef.current.y[p.y] = el.scrollTop / z;
    for (const q of cur.paneles) {
      const otro = cajaDe(q);
      if (!otro || otro === el) continue;
      if (q.x === p.x && otro.scrollLeft !== el.scrollLeft) otro.scrollLeft = el.scrollLeft;
      if (q.y === p.y && otro.scrollTop !== el.scrollTop) otro.scrollTop = el.scrollTop;
    }
    medirVista();
  };
  useEffect(() => {
    const el = scrollRef.current;
    if (!el || typeof ResizeObserver === 'undefined') return;
    const ro = new ResizeObserver(() => medirVista());
    ro.observe(el);
    return () => ro.disconnect();
    // medirVista solo lee refs: registrarlo una vez basta.
    // oxlint-disable-next-line react-hooks/exhaustive-deps
  }, []);
  // El zoom cambia lo que cabe sin que el contenedor cambie de tamaño.
  // oxlint-disable-next-line react-hooks/exhaustive-deps
  useEffect(() => alDesplazar(panel), [ctx.ui.zoom]);

  /* Al dividir o al abrir una hoja dividida, los segundos paneles empiezan en su celda. Al mudar
   * la rejilla de panel, cada caja vuelve a donde iba el suyo, y se le pasa la pulsación que la ha
   * traído: llega sobre lo que hay de verdad debajo. */
  const marcaDivision = division
    ? `${sheet.id ?? sheet.name}|${division.col ?? ''}|${division.row ?? ''}`
    : '';
  const marcaPuestaRef = useRef('');
  const porReenviarRef = useRef<MouseEvent | null>(null);
  /** El panel donde se escribe la fórmula, mientras se señala en otro. */
  const panelDeLaFormulaRef = useRef<Panel | null>(null);
  /** La pulsación sobre la imagen de un panel, hecha sobre la rejilla que ha ocupado su sitio. */
  const reenviar = (e: MouseEvent): void => {
    const grid = gridRef.current;
    if (!grid) return;
    const en =
      typeof document.elementsFromPoint === 'function'
        ? document.elementsFromPoint(e.clientX, e.clientY).find((el) => grid.contains(el))
        : null;
    if (!fxEditRef.current) grid.focus({ preventScroll: true });
    (en ?? grid).dispatchEvent(new MouseEvent(e.type, e));
  };
  const clavePanel = claveDe(panel);
  useLayoutEffect(() => {
    const van = corridaRef.current;
    if (marcaPuestaRef.current !== marcaDivision) {
      marcaPuestaRef.current = marcaDivision;
      if (division?.x) van.x[1] = colX[Math.min(division.col ?? 0, nCols)]! - OX;
      if (division?.y) van.y[1] = topDe(primeroDesde(visRows, division.row ?? 0)) - OY;
    }
    if (!marcaDivision && clavePanel === '00' && !scrollRef.current?.dataset['panel']) return;
    const z = ctx.ui.zoom / 100;
    for (const p of paneles) {
      const el = cajaDe(p);
      if (!el) continue;
      el.scrollLeft = van.x[p.x] * z;
      el.scrollTop = van.y[p.y] * z;
    }
    if (scrollRef.current) {
      if (marcaDivision) scrollRef.current.dataset['panel'] = clavePanel;
      else delete scrollRef.current.dataset['panel'];
    }
    medirVista();
    const e = porReenviarRef.current;
    porReenviarRef.current = null;
    if (e) reenviar(e);
    // Solo al cambiar de panel o de división: el resto del tiempo manda el desplazamiento.
    // oxlint-disable-next-line react-hooks/exhaustive-deps
  }, [clavePanel, marcaDivision]);

  /** Lleva la rejilla a ese panel; con una pulsación, se la da al llegar. */
  const mudarA = (p: Panel, e?: MouseEvent): void => {
    const fe = fxEditRef.current;
    panelDeLaFormulaRef.current =
      e && fe?.text.startsWith('=') && pickReady(fe)
        ? (panelDeLaFormulaRef.current ?? panel)
        : null;
    porReenviarRef.current = e ?? null;
    setPanelElegido(p);
  };
  // Escrita la fórmula, se vuelve al panel de su celda.
  useEffect(() => {
    const p = panelDeLaFormulaRef.current;
    if (fxEdit || !p) return;
    panelDeLaFormulaRef.current = null;
    setPanelElegido(p);
  }, [fxEdit]);

  /** ¿Hay que traer la celda activa a la vista en el próximo render? Lo marca quien
   *  navega con el teclado. Se resuelve por geometría y DESPUÉS de pintar, porque la
   *  celda de destino puede no existir aún en el DOM (fuera de la ventana) ni caber en
   *  la extensión de antes; scrollIntoView sobre ella no haría nada. */
  const revelarRef = useRef<boolean | 'ancla' | Pos>(false);
  /** El cuadro de nombres, al que llevan Ctrl+G y F5. */
  const cuadroNombresRef = useRef<HTMLInputElement>(null);
  useLayoutEffect(() => {
    const el = scrollRef.current;
    if (!revelarRef.current || !el) return;
    // «Ir a» trae a la vista la esquina de ARRIBA del rango, que es por donde se lee;
    // el teclado, el extremo que se mueve.
    // Apuntando con las flechas, la celda a la que se ha llegado.
    const r0 = revelarRef.current;
    const p = typeof r0 === 'object' ? r0 : r0 === 'ancla' ? sel : (ext ?? sel);
    revelarRef.current = false;
    const z = ctx.ui.zoom / 100;
    const top = el.scrollTop / z;
    const left = el.scrollLeft / z;
    // Lo que tapan las cabeceras y lo inmovilizado no cuenta como visible.
    let fzH = 0;
    for (const r of visRows)
      if (r < freeze.rows) fzH += medidaDe(sheet.rowHeights, r, CELL_H, ALTO_MAX);
    const fzW = colX[Math.min(freeze.cols, nCols)]! - OX;
    // Los paneles de la derecha y de abajo no llevan cabeceras: lo que ellas miden, se ve.
    const anchoVisto = el.clientWidth / z + (panel.x ? OX : 0);
    const altoVisto = el.clientHeight / z + (panel.y ? OY : 0);
    const vi = viOf(p.r);
    if (vi >= 0 && p.r >= freeze.rows) {
      const y1 = topDe(vi);
      if (y1 < top + OY + fzH) el.scrollTop = (y1 - OY - fzH) * z;
      else if (y1 + altoDe(vi) > top + altoVisto) el.scrollTop = (y1 + altoDe(vi) - altoVisto) * z;
    }
    if (p.c >= freeze.cols && p.c < nCols) {
      const x1 = colX[p.c]!;
      const x2 = colX[p.c + 1]!;
      if (x1 < left + OX + fzW) el.scrollLeft = (x1 - OX - fzW) * z;
      else if (x2 > left + anchoVisto) el.scrollLeft = (x2 - anchoVisto) * z;
    }
    alDesplazar(panel); // la ventana nueva, antes de pintar: sin un fotograma en blanco
  });

  /** Valores numéricos del rango de una sparkline, en orden de lectura. */
  const sparkValues = (range: string): number[] => {
    const rr = parseRangeRef(range);
    if (!rr) return [];
    const out: number[] = [];
    for (let r = rr.r1; r <= Math.min(rr.r2, nRows - 1); r++) {
      for (let c = rr.c1; c <= Math.min(rr.c2, nCols - 1); c++) {
        const v = engine.getValue(sheet.name, A1(c, r));
        out.push(typeof v === 'number' && Number.isFinite(v) ? v : 0);
      }
    }
    return out;
  };

  /** Antepone el icono de conjunto (formato condicional) al contenido, dentro
   *  del envoltorio canónico (negrita/cursiva/alineación) para que quede en línea. */
  const withIcon = (html: string, icon: string): string => {
    if (!icon) return html;
    const p = parseCell(html);
    p.inner = icon + p.inner;
    return renderCellHtml(p);
  };

  /** Texto (en negrita) de una celda de la fila de totales de una tabla: agrega
   *  la columna con su función sobre las filas VISIBLES (semántica SUBTOTAL: las
   *  filtradas no cuentan). La 1.ª columna sin función muestra «Total» (Excel). */
  const tableTotalHtml = (ct: CompiledTable, col: number): string => {
    const fn = ct.table.totals?.[String(col)] ?? 'none';
    if (fn === 'none') return col === 0 ? `<b>${escapeHtml(t('sheet.total'))}</b>` : '';
    const absCol = ct.rect.c1 + col;
    const vals: CellValue[] = [];
    for (let r = ct.bodyR1; r <= ct.bodyR2; r++) {
      if (!hidden.has(r)) vals.push(engine.getValue(sheet.name, A1(absCol, r)));
    }
    // Formatea con el numfmt de la celda de totales o, si no, el de la última fila de datos.
    const fmt = sheet.formats?.[A1(absCol, ct.rect.r2)] ?? sheet.formats?.[A1(absCol, ct.bodyR2)];
    return `<b>${escapeHtml(verCelda(tableTotalValue(fn, vals), fmt))}</b>`;
  };

  /** HTML a pintar en una celda: fila de totales de tabla o sparkline si las hay;
   *  si no, su valor formateado, con el icono condicional antepuesto. Se usa engine.getValue (valor crudo), nunca
   *  getDisplay, para poder formatearlo. Encima, lo que la celda pide: su casilla, el
   *  texto reducido hasta caber y el giro. */
  const cellHtml = (ref: string): string => {
    const cs = sheet.styles?.[ref];
    const rc = hayCasillas || cs?.shrink ? parseRangeRef(ref) : null;
    if (rc && esCasilla(rc.c1, rc.r1)) {
      const v = engine.getValue(sheet.name, ref);
      const formula = vistaHoja.formulas && isFormula(sheet.cells[ref] ?? '');
      if ((v === '' || typeof v === 'boolean') && !formula)
        return casillaSvg(v === true, t(v === true ? 'sheet.checkbox.on' : 'sheet.checkbox.off'));
    }
    let html = contenidoDe(ref);
    if (html === '' || !cs) return html;
    if (cs.s && rayaDoble(cs)) {
      const p = parseCell(html);
      p.inner = `<s>${p.inner}</s>`;
      html = renderCellHtml(p);
    }
    if (cs.sup || cs.sub) {
      const p = parseCell(html);
      const [tag, va] = cs.sup ? ['sup', 'super'] : ['sub', 'sub'];
      p.inner = `<${tag} style="font-size:70%;vertical-align:${va}">${p.inner}</${tag}>`;
      html = renderCellHtml(p);
    }
    if (cs.shrink && !cs.wrap && rc) {
      const f = fusionEn(fusiones, rc.c1, rc.r1);
      const ancho = colX[(f?.c2 ?? rc.c1) + 1]! - colX[rc.c1]! - AIRE_AJUSTE;
      const pide = medirTexto(stripHtml(html), cs, /<b\b/i.test(html));
      if (pide > ancho && ancho > 0)
        html = `<span style="font-size:${Math.max(25, Math.floor((ancho / pide) * 100))}%">${html}</span>`;
    }
    return cs.rot ? textoGirado(html, cs.rot) : html;
  };

  /** Lo que se lee en una celda, sin su casilla, su reducción ni su giro. */
  const contenidoDe = (ref: string): string => {
    if (tableRects.length > 0) {
      const rc = parseRangeRef(ref);
      const info = rc ? tableCellInfo(tableRects, rc.c1, rc.r1) : null;
      if (info?.role === 'total') return tableTotalHtml(info.ct, info.colIndex);
    }
    const spark = sparkByCell.get(ref);
    if (spark) return sparklineSvg(sparkValues(spark.range), spark.type, spark.color);
    // El literal de una celda se pinta como HTML (`dangerouslySetInnerHTML`), y lo
    // pudo escribir un coeditor: se sanea en la rama de abajo que lo emite sin escapar.
    // Las demás ya emiten el valor escapado.
    const raw = sheet.cells[ref] ?? '';
    const fmt = sheet.formats?.[ref];
    const decor = decorMap.get(ref);
    const icon =
      (decor?.icon ? iconSetSvg(decor.icon) : '') +
      (decor?.mark ? marcaSvg(decor.mark, t(MARCA_ROTULO[decor.mark])) : '');
    if (isFormula(raw)) {
      const p = parseCell(raw); // conserva negrita/cursiva/alineación de la celda
      // «Mostrar fórmulas» no enseña las que la protección oculta: siguen dando su valor.
      if (vistaHoja.formulas && !isFormulaHidden(!!sheet.protect, sheet.styles?.[ref])) {
        p.align = '';
        p.inner = escapeHtml(textoDeEdicion(raw, fmt));
        return renderCellHtml(p);
      }
      p.inner = valorHtml(engine.getValue(sheet.name, ref), fmt);
      return withIcon(renderCellHtml(p), icon);
    }
    const v = engine.getValue(sheet.name, ref);
    // Un texto se pinta como se escribió; un número o un lógico, como se lee aquí.
    if (typeof v === 'string') return withIcon(saneaHtmlDeDocumento(htmlLiteral(raw)), icon);
    const p = parseCell(raw);
    p.inner = valorHtml(v, fmt);
    return withIcon(renderCellHtml(p), icon);
  };

  /* ----- persistencia (contrato §7: mismo camino que el folio) ----- */

  /**
   * Deshacer y rehacer. Vive aquí porque `apply` es el ÚNICO sitio por el que
   * pasan los sesenta y un comandos del lienzo: anotando en él, ninguno se queda
   * fuera y ninguno tiene que acordarse de nada. Ver state/deshacer.ts.
   */
  const historialRef = useRef<HistorialDePasos<SheetModel>>(historialVacio());

  /**
   * `anota` es false cuando el cambio viene de deshacer o rehacer —si no, deshacer se
   * anotaría a sí mismo y Ctrl+Z se quedaría rebotando entre los dos últimos estados
   * sin llegar nunca al tercero— y al cambiar de hoja, que no cambia nada del libro.
   *
   * Un cambio de ESTRUCTURA —insertar o borrar filas o columnas, `estructural`, o
   * deshacerlo o rehacerlo, que se ve en las anclas— va en su propio guardado, sin lo
   * pendiente de antes y sin otro igual detrás (`onContentInput` con `aparte`): en una
   * hoja protegida el servidor solo reconoce UN desplazamiento por guardado
   * (apps/nucleo/office/model/proteccion_ajenas.go), y dos inserciones en el mismo
   * autoguardado se rechazaban.
   */
  const apply = (pedido: SheetModel, anota = true, estructural = false): void => {
    const prev = stateRef.current.model;
    const next = anota && !estructural ? conObjetosEnSuCelda(prev, pedido) : pedido;
    const guardado = JSON.stringify(conForma(next));
    if (anota && !cabeAlCrecer(stateRef.current.ctx.content, guardado)) {
      notify({
        tone: 'warning',
        title: t('sheet.msg.noRoom'),
        description: t('sheet.msg.bookTooBig'),
      });
      return;
    }
    if (anota)
      historialRef.current = anotarPaso(historialRef.current, {
        antes: prev,
        despues: next,
        hora: ahoraMs(),
      });
    stateRef.current.model = next; // coherencia dentro del mismo tick
    setModel(next);
    stateRef.current.ctx.onContentInput(guardado, estructural || estructuraDistinta(prev, next));
  };

  /** Un paso atrás o adelante, enseñando dónde ha cambiado algo. */
  const moverEnHistorial = (adelante: boolean): void => {
    const antes = stateRef.current.model;
    const r = moverPaso(historialRef.current, antes, adelante);
    if (!r) return;
    historialRef.current = r.historial;
    const donde = dondeCambia(antes, r.modelo);
    const active = donde?.hoja ?? Math.min(r.modelo.active, r.modelo.sheets.length - 1);
    apply({ ...r.modelo, active }, false);
    if (!donde?.rect) return;
    const { c1, r1, c2, r2 } = donde.rect;
    setSel({ c: c1, r: r1 });
    setExt(c1 === c2 && r1 === r2 ? null : { c: c2, r: r2 });
    revelarRef.current = 'ancla';
  };
  const irAtras = (): void => moverEnHistorial(false);
  const irAlante = (): void => moverEnHistorial(true);

  /** Parchea la hoja activa (cells, formats, condFormats…) y persiste. */
  const applySheet = (patch: Partial<SheetData>): void => {
    const m = stateRef.current.model;
    apply({ ...m, sheets: m.sheets.map((s, i) => (i === m.active ? { ...s, ...patch } : s)) });
  };

  const applyCells = (cells: Record<string, string>): void => applySheet({ cells });

  const switchSheet = (i: number): void => {
    const model = stateRef.current.model;
    if (i === model.active) return;
    apply({ ...model, active: i }, false); // el cambio de hoja también se persiste (§7.1)
    setSel({ c: 0, r: 0 });
    setExt(null);
    ponEdicion(null);
    setFilterCol(null);
    setPanelElegido(PRIMER_PANEL);
  };

  /* ----- Medidas de columna y fila: valor exacto o autoajuste a lo usado ----- */

  /** Lo que mide `texto` en px de maqueta con la letra de la celda (`measureText`). La letra
   *  base sale de una celda pintada (la del tema y el tamaño reales); sin DOM, una aproximada. */
  const medirTexto = (texto: string, cs: CellStyle | undefined, negrita: boolean): number => {
    lienzoMedida ??= document.createElement('canvas');
    const g = lienzoMedida.getContext?.('2d');
    if (!g) return texto.length * 7;
    const base = gridRef.current?.querySelector<HTMLElement>('[data-ref]');
    const cb = base ? getComputedStyle(base) : null;
    const css = cs ? cellStyleCss(cs) : {};
    const tamBase = css['fontSize'] ?? cb?.fontSize ?? '12px';
    const tam = cs?.sup || cs?.sub ? `calc(${tamBase} * 0.7)` : tamBase;
    const familia = css['fontFamily'] ?? cb?.fontFamily ?? 'sans-serif';
    g.font = `${negrita ? '700 ' : ''}${tam} ${familia}`;
    return g.measureText(texto).width;
  };

  /** Lo que usan las celdas de esas columnas (anchos de texto) o filas (tamaños de letra en
   *  pt). Las combinadas que abarcan varias unidades no cuentan, como en Excel. */
  const usadoEn = (
    s: SheetData,
    col: boolean,
    indices: ReadonlySet<number>,
  ): Map<number, number[]> => {
    const out = new Map<number, number[]>();
    const fs = parseFusiones(s.merges);
    const eng = motorRef.current?.engine ?? engine;
    for (const ref of Object.keys(s.cells)) {
      const p = parseRangeRef(ref);
      if (!p) continue;
      const i = col ? p.c1 : p.r1;
      if (!indices.has(i)) continue;
      const f = fusionEn(fs, p.c1, p.r1);
      if (f && (col ? f.c1 !== f.c2 : f.r1 !== f.r2)) continue;
      const cs = s.styles?.[ref];
      const raw = s.cells[ref] ?? '';
      let m: number;
      if (col) {
        const texto = clipDisplay(s, eng, p.c1, p.r1);
        if (texto === '') continue;
        m = medirTexto(texto, cs, /<(b|strong)\b/i.test(raw));
      } else {
        if (raw === '' || typeof cs?.size !== 'number') continue;
        m = cs.size;
      }
      const lista = out.get(i) ?? [];
      lista.push(m);
      out.set(i, lista);
    }
    return out;
  };

  /** El alto que piden, por fila, los textos girados o ajustados en varias líneas de `refs`.
   *  Las combinadas de varias filas no cuentan, como en Excel. */
  const altosDeTexto = (s: SheetData, refs: Iterable<string>): Map<number, number> => {
    const out = new Map<number, number>();
    const eng = motorRef.current?.engine ?? engine;
    let fs: ReturnType<typeof parseFusiones> | null = null;
    for (const ref of refs) {
      const cs = s.styles?.[ref];
      const raw = s.cells[ref] ?? '';
      const p = (cs?.rot || cs?.wrap) && raw !== '' ? parseRangeRef(ref) : null;
      if (!cs || !p) continue;
      const texto = clipDisplay(s, eng, p.c1, p.r1);
      const negrita = /<b\b/i.test(raw);
      const px = typeof cs.size === 'number' ? (cs.size * 4) / 3 : PX_LETRA;
      let alto: number;
      if (cs.rot) alto = altoGirado(medirTexto(texto, cs, negrita), px + 4, cs.rot) + 6;
      else {
        const f = fusionEn((fs ??= parseFusiones(s.merges)), p.c1, p.r1);
        if (f && f.r1 !== f.r2) continue;
        let ancho = -AIRE_AJUSTE - (cs.indent ?? 0) * PASO_SANGRIA;
        for (let c = p.c1; c <= (f?.c2 ?? p.c1); c++)
          ancho += medidaDe(s.colWidths, c, CELL_W, ANCHO_MAX);
        const lineas = lineasAjustadas(texto, ancho, (x) => medirTexto(x, cs, negrita));
        alto = altoDeLineas(lineas, px);
      }
      out.set(p.r1, Math.min(ALTO_MAX, Math.max(out.get(p.r1) ?? 0, alto)));
    }
    return out;
  };

  /** Parche de `colWidths`/`rowHeights` con `indices` a `pedida` (px o autoajuste). */
  const medidasPedidas = (
    s: SheetData,
    col: boolean,
    indices: readonly number[],
    pedida: number | 'auto',
  ): SheetData => {
    const serie = col ? CELL_W : CELL_H;
    const tope = col ? ANCHO_MAX : ALTO_MAX;
    let medidas = col ? s.colWidths : s.rowHeights;
    if (pedida === 'auto') {
      const elegidas = new Set(indices);
      const usado = usadoEn(s, col, elegidas);
      const altos = col
        ? null
        : altosDeTexto(
            s,
            Object.keys(s.cells).filter((ref) => elegidas.has(parseRangeRef(ref)?.r1 ?? -1)),
          );
      for (const i of indices) {
        const lo = usado.get(i) ?? [];
        const px = col
          ? anchoAjustado(lo, serie)
          : Math.max(altoAjustado(lo, serie), altos?.get(i) ?? 0);
        medidas = conMedidas(medidas, [i], px, serie, tope);
      }
    } else medidas = conMedidas(medidas, indices, pedida, serie, tope);
    const next: SheetData = { ...s };
    const clave = col ? 'colWidths' : 'rowHeights';
    if (medidas) next[clave] = medidas;
    else delete next[clave]; // sin medidas propias, sin clave (la de serie no se guarda)
    return next;
  };

  /** Sustituye la hoja activa entera (aquí hace falta poder QUITAR claves). */
  const ponHojaActiva = (next: SheetData): void => {
    const m = stateRef.current.model;
    apply({ ...m, sheets: m.sheets.map((x, i) => (i === m.active ? next : x)) });
  };

  /** Unidades a las que va un gesto sobre la cabecera `i`: toda la selección si `i` está en
   *  ella y cubre columnas (o filas) ENTERAS —el gesto de Excel—; si no, solo esa. */
  const rectSel = (cur = stateRef.current): Rect => cur.rangoSel ?? rectOf(cur.sel, cur.ext);

  const unidadesDelGesto = (col: boolean, i: number): number[] => {
    const cur = stateRef.current;
    const r = rectSel(cur);
    const enteras = col ? r.r1 === 0 && r.r2 >= nRows - 1 : r.c1 === 0 && r.c2 >= nCols - 1;
    const [a, b] = col ? [r.c1, r.c2] : [r.r1, r.r2];
    if (!enteras || i < a || i > b) return [i];
    const out: number[] = [];
    for (let k = a; k <= b; k++) out.push(k);
    return out;
  };

  /** Redimensiona desde la cabecera (arrastre o doble clic). Con la hoja protegida, solo si
   *  se concedió el formato, como los comandos `colwidth`/`rowheight`. */
  const redimensionar = (col: boolean, i: number, pedida: number | 'auto'): void => {
    const m = stateRef.current.model;
    const s = m.sheets[m.active];
    if (!s) return;
    if (s.protect && s.protect.formatCells !== true) {
      notifyProtected(refOf(stateRef.current.sel));
      return;
    }
    const next = medidasPedidas(s, col, unidadesDelGesto(col, i), pedida);
    const antes = col ? s.colWidths : s.rowHeights;
    const despues = col ? next.colWidths : next.rowHeights;
    if (JSON.stringify(antes ?? {}) === JSON.stringify(despues ?? {})) return; // sin cambio: sin paso de deshacer
    ponHojaActiva(next);
  };

  /** Arrastre del asa de 4 px del borde de una cabecera: el delta llega ya dividido por el
   *  zoom (`escala`), así que es px de maqueta. */
  const medidaArrastradaRef = useRef<number | null>(null);
  const gestoMedida = usePointerDrag<{ col: boolean; i: number; base: number }>({
    escala: () => stateRef.current.ctx.ui.zoom / 100,
    onMove: ({ data, dxRaw, dyRaw }) => {
      const tope = data.col ? ANCHO_MAX : ALTO_MAX;
      const px = Math.round(
        Math.min(tope, Math.max(MEDIDA_MIN, data.base + (data.col ? dxRaw : dyRaw))),
      );
      medidaArrastradaRef.current = px;
      setPreviaMedida({ col: data.col, i: data.i, px });
    },
    onEnd: (data) => {
      const px = medidaArrastradaRef.current;
      medidaArrastradaRef.current = null;
      setPreviaMedida(null);
      if (px !== null && px !== data.base) redimensionar(data.col, data.i, px);
    },
    onCancel: () => {
      medidaArrastradaRef.current = null;
      setPreviaMedida(null);
    },
  });

  /* ----- tiradores de rango (con el dedo) ----- */

  /** La celda bajo un punto de pantalla: la que pinta el navegador ahí (`[data-ref]`) y, si
   *  no hay ninguna (el dedo sobre una cabecera o fuera de la rejilla), la de la geometría. */
  const celdaBajoPunto = (x: number, y: number): Pos | null =>
    (typeof document.elementsFromPoint === 'function'
      ? celdaEnElementos(document.elementsFromPoint(x, y))
      : null) ?? posFromPoint(x, y);

  /** Arrastre de un tirador: la esquina contraria se queda quieta (`destinoTirador`) y el
   *  borde del panel lo desplaza solo (`scrollContainer`), como el arrastre del ratón. */
  const gestoTirador = usePointerDrag<{
    rect: Rect;
    tirador: Tirador;
    agarre: { x: number; y: number };
  }>({
    scrollContainer: () => scrollRef.current,
    onMove: ({ data, clientX, clientY }) => {
      const p = puntoDeTirador(data.tirador, { x: clientX, y: clientY }, data.agarre);
      const hasta = celdaBajoPunto(p.x, p.y);
      if (!hasta || !canSelectAt(hasta)) return;
      const cur = stateRef.current;
      const d = destinoTirador(data.rect, data.tirador, hasta, (c, r) =>
        fusionEn(cur.fusiones, c, r),
      );
      if (cur.sel.c !== d.sel.c || cur.sel.r !== d.sel.r) setSel(d.sel);
      if (cur.ext?.c !== d.ext?.c || cur.ext?.r !== d.ext?.r) setExt(d.ext);
    },
  });

  const onTiradorDown = (e: PointerEvent, tirador: Tirador): void => {
    const el = e.currentTarget as HTMLElement;
    const caja = el.getBoundingClientRect();
    const cur = stateRef.current;
    // El centro del tirador es la esquina; el agarre es lo que el dedo queda de ella.
    const agarre = {
      x: caja.left + caja.width / 2 - e.clientX,
      y: caja.top + caja.height / 2 - e.clientY,
    };
    // Lo que se ve seleccionado, como lo pintan los tiradores: con una combinada sola, la
    // combinada entera (y no solo su ancla, que dejaría mal la esquina quieta del de arriba).
    const fu = cur.ext ? null : fusionEn(cur.fusiones, cur.sel.c, cur.sel.r);
    const rect = fu ? { c1: fu.c1, c2: fu.c2, r1: fu.r1, r2: fu.r2 } : rectSel(cur);
    gestoTirador.iniciarArrastre(e, { rect, tirador, agarre });
  };

  /** Arrastre del asa de autorrelleno con el dedo: misma previsualización y serie que con el
   *  ratón, con autodesplazamiento al llegar al borde de la rejilla. */
  const gestoRellenoTactil = usePointerDrag<{ src: Rect }>({
    scrollContainer: () => scrollRef.current,
    onMove: ({ data, clientX, clientY }) => {
      const pos = celdaBajoPunto(clientX, clientY);
      if (!pos) return;
      const next = destinoRelleno(data.src, pos);
      const drag = fillDragRef.current;
      if (drag && !sameRect(drag.rect, next)) {
        drag.rect = next;
        setFillRect(next);
      }
    },
    onEnd: () => {
      const drag = fillDragRef.current;
      onFillCancel();
      if (drag?.rect) applyFill(drag.src, drag.rect, true);
    },
    onCancel: () => {
      onFillCancel();
    },
  });

  const onAsaTactilDown = (e: PointerEvent): void => {
    const cur = stateRef.current;
    const fu = cur.ext ? null : fusionEn(cur.fusiones, cur.sel.c, cur.sel.r);
    const src = fu ? { c1: fu.c1, c2: fu.c2, r1: fu.r1, r2: fu.r2 } : rectSel(cur);
    fillDragRef.current = { src, rect: null };
    gestoRellenoTactil.iniciarArrastre(e, { src });
  };

  /* ----- gráficos flotantes (fase Visual): mover al soltar y borrar ----- */

  /** Con la hoja protegida SIN el permiso «objetos», los gráficos y las segmentaciones
   *  no se mueven, ni se editan, ni se quitan (lo que hace Excel). Antes solo se vetaba
   *  crearlos: se podía borrar un gráfico de una hoja protegida. */
  const objectsLocked = (): boolean => {
    const s = stateRef.current.model.sheets[stateRef.current.model.active];
    if (!s?.protect || s.protect.objects === true) return false;
    notifyProtected(refOf(stateRef.current.sel));
    return true;
  };

  const moveChart = (id: string, cx: number, cy: number): void => {
    if (objectsLocked()) return;
    const m = stateRef.current.model;
    const s = m.sheets[m.active];
    if (!s?.charts) return;
    applySheet({ charts: s.charts.map((ch) => (ch.id === id ? { ...ch, x: cx, y: cy } : ch)) });
  };

  const removeChart = (id: string): void => {
    if (objectsLocked()) return;
    const m = stateRef.current.model;
    const s = m.sheets[m.active];
    if (!s?.charts) return;
    const charts = s.charts.filter((ch) => ch.id !== id);
    const next: SheetData = { ...s, charts };
    if (charts.length === 0) delete next.charts; // no ensuciar el JSON persistido
    apply({ ...m, sheets: m.sheets.map((x, i) => (i === m.active ? next : x)) });
  };

  /** Edita un gráfico existente (tipo/título/rango/series desde su tarjeta). El
   *  parche se sanea; si el rango nuevo no vale, conserva el gráfico anterior. */
  const editChart = (id: string, patch: ParcheGrafico): void => {
    if (objectsLocked()) return;
    const m = stateRef.current.model;
    const s = m.sheets[m.active];
    if (!s?.charts) return;
    applySheet({
      charts: s.charts.map((ch) =>
        ch.id === id ? (sanitizeChartSpec({ ...ch, ...patch }) ?? ch) : ch,
      ),
    });
  };

  /* ----- imágenes, formas y cuadros de texto (figuras.ts) ----- */

  const cambiarFiguras = (f: (lista: SheetFigure[]) => SheetFigure[]): void => {
    if (stateRef.current.ctx.soloLectura || objectsLocked()) return;
    const m = stateRef.current.model;
    const { figures: antes = [], ...resto } = m.sheets[m.active]!;
    const figures = f(antes);
    const next: SheetData = figures.length > 0 ? { ...resto, figures } : resto;
    apply({ ...m, sheets: m.sheets.map((x, i) => (i === m.active ? next : x)) });
  };

  const ponerFigura = (f: SheetFigure | null): void => {
    if (!f) return;
    cambiarFiguras((lista) => [...lista, f]);
    setFiguraElegida(f.id);
  };

  const figurasFijas = ctx.soloLectura || (!!sheet.protect && sheet.protect.objects !== true);
  const figura = sheet.figures?.find((f) => f.id === figuraElegida);

  const esquinaDeCelda = ({ c, r }: { c: number; r: number }): { x: number; y: number } => {
    const cur = stateRef.current;
    const vi = Math.max(indiceVisible(cur.visRows, r), 0);
    return { x: cur.colX[c] ?? cur.ox, y: cur.rowTop?.[vi] ?? cur.oy + vi * CELL_H };
  };

  /** Una imagen nueva, a su tamaño, con la esquina en la celda activa. */
  const ponerImagen = (src: string): void => {
    const { x, y } = esquinaDeCelda(stateRef.current.sel);
    const img = new Image();
    img.onload = () => {
      const lados = medidasImagen(img.naturalWidth, img.naturalHeight);
      ponerFigura(sanitizeFigure({ kind: 'image', src, x, y, ...lados }));
    };
    img.src = src;
  };

  const ponerForma = (que: SlideShape | 'text'): void => {
    const { x, y } = esquinaDeCelda(stateRef.current.sel);
    ponerFigura(sanitizeFigure(nuevaForma(que, x, y)));
  };

  const leerImagen = (fichero: File, usar: (src: string) => void): void => {
    encodeSlideImage(fichero).then(
      (src) => (src ? usar(src) : notify({ tone: 'warning', title: t('sheet.msg.bookTooBig') })),
      () => notify({ tone: 'danger', title: t('insert.msg.imageReadFailed') }),
    );
  };

  const quitarFigura = (id: string): void => {
    cambiarFiguras((lista) => lista.filter((f) => f.id !== id));
    gridRef.current?.focus();
  };

  /** La copia, un poco más abajo y encima de todas. */
  const duplicarFigura = (f: SheetFigure): void =>
    ponerFigura(
      sanitizeFigure({ ...f, id: '', x: f.x + 2 * PASO_FIGURA, y: f.y + 2 * PASO_FIGURA }),
    );

  /* ----- slicers (segmentación): mover, borrar y aplicar selección ----- *
   * El filtrado en vivo lo hace el autofiltro: la selección de la tarjeta se
   * traduce a `autofilter.excl[col]` (reusa la lógica de filteredRows). */

  const moveSlicer = (id: string, cx: number, cy: number): void => {
    if (objectsLocked()) return;
    const m = stateRef.current.model;
    const s = m.sheets[m.active];
    if (!s?.slicers) return;
    applySheet({ slicers: s.slicers.map((sl) => (sl.id === id ? { ...sl, x: cx, y: cy } : sl)) });
  };

  /** Por qué no se pudo escribir una tabla dinámica. */
  const notifyPivotFailed = (error: 'source' | 'overlap' | 'room'): void => {
    notify({
      tone: 'warning',
      title: t('sheet.msg.pivotFailed'),
      description: t(
        error === 'overlap'
          ? 'sheet.msg.pivotOverlap'
          : error === 'room'
            ? 'sheet.msg.pivotNoRoom'
            : 'sheet.msg.pivotNoSource',
      ),
    });
  };

  const removeSlicer = (id: string): void => {
    if (objectsLocked()) return;
    const m = stateRef.current.model;
    const s = m.sheets[m.active];
    if (!s?.slicers) return;
    const slicers = s.slicers.filter((sl) => sl.id !== id);
    let next: SheetData = { ...s, slicers };
    if (slicers.length === 0) delete next.slicers; // no ensuciar el JSON persistido
    // La de un campo que no está en su tabla dinámica se lleva su filtro oculto (nada
    // más lo enseña), en el mismo paso de deshacer. Si la tabla no se puede reescribir
    // —hoja protegida, o ya no cabe—, la tarjeta se queda y se dice por qué.
    const sin = pivotOnSlicerRemoval(
      s.slicers.find((x) => x.id === id),
      s.pivots,
      !!s.protect,
    );
    if (sin === 'protected') {
      notify({
        tone: 'info',
        title: t('sheet.msg.protectedSheet'),
        description: t('sheet.msg.slicerPivotProtected'),
      });
      return;
    }
    if (sin) {
      const sinTarjeta = { ...m, sheets: m.sheets.map((x, i) => (i === m.active ? next : x)) };
      const res = writePivot(sinTarjeta, stateRef.current.engine, m.active, sin, pivotLabels(t));
      if ('error' in res) {
        notifyPivotFailed(res.error);
        return;
      }
      next = res.sheet;
    }
    apply({ ...m, sheets: m.sheets.map((x, i) => (i === m.active ? next : x)) });
  };

  /** Cambia lo que filtra una tarjeta en su columna del autofiltro. */
  const applySlicerFilter = (cambio: (c: Criterios) => Criterios): void => {
    const m = stateRef.current.model;
    const s = m.sheets[m.active];
    const af = s?.autofilter;
    if (!s || !af) return;
    // Con una vista activa la segmentación mueve LA VISTA (solo la ve esta persona).
    const vista = vistas.activeOf(s.name);
    if (vista) {
      vistas.update(s.name, viewWithCriterios(vista, cambio(vista)));
      return;
    }
    // Segmentar es filtrar: con la hoja protegida pide el mismo permiso que `filterset`.
    if (s.protect && s.protect.autoFilter !== true) {
      notifyProtected(refOf(stateRef.current.sel));
      return;
    }
    applySheet({ autofilter: withCriterios(af, cambio(af)) });
  };

  /** La unidad de una escala de tiempo. Es de la tarjeta: no cambia lo que filtra. */
  const setTimelineLevel = (id: string, dates: PivotDate): void => {
    if (objectsLocked()) return;
    const m = stateRef.current.model;
    const s = m.sheets[m.active];
    if (!s?.slicers) return;
    applySheet({ slicers: s.slicers.map((sl) => (sl.id === id ? { ...sl, dates } : sl)) });
  };

  /** Cambia un criterio del filtro que ve esta persona: en su vista activa (nadie más lo ve)
   *  o, sin vista, en el autofiltro compartido por el comando de siempre (con su permiso). */
  const editarFiltro = (
    cmd: 'filterset' | 'filtercond',
    req: {
      col: number;
      value?: string | string[];
      hidden?: boolean;
      cond?: FilterCondition | null;
    },
  ): void => {
    if (!vistaActiva) {
      dispatchSheetCommand(cmd, JSON.stringify(req));
      return;
    }
    const crit =
      cmd === 'filtercond'
        ? setCond(vistaActiva, req.col, req.cond ?? null)
        : toggleValue(vistaActiva, req.col, req.value ?? '', req.hidden === true);
    vistas.update(sheet.name, viewWithCriterios(vistaActiva, crit));
  };

  /** La selección de la segmentación de una tabla dinámica: cambia su filtro y la tabla se
   *  vuelve a escribir. Es reescribir celdas, así que con la hoja protegida queda vetada
   *  como `pivot`. */
  const applyPivotSlicer = (sl: Slicer, cambio: (pv: SheetPivot) => SheetPivot): void => {
    const cur = stateRef.current;
    const m = cur.model;
    const s = m.sheets[m.active];
    const pv = s?.pivots?.find((p) => p.name === sl.pivot);
    if (!s || !pv) return;
    if (s.protect) {
      notifyProtected(refOf(cur.sel));
      return;
    }
    const res = writePivot(m, cur.engine, m.active, cambio(pv), pivotLabels(t));
    if ('error' in res) return;
    apply({ ...m, sheets: m.sheets.map((x, i) => (i === m.active ? res.sheet : x)) });
  };

  /** Lo que pinta la segmentación de una tabla dinámica: el nombre del campo (su
   *  encabezado en el origen), sus elementos con lo que la tabla oculta, y si sigue
   *  viva (la tabla existe y el campo, en su origen). */
  const pivotSlicerView = (
    sl: Slicer,
  ): {
    field: string;
    entries: SlicerEntry[];
    active: boolean;
    limites: Tramo | null;
    tramo: Tramo | null;
  } => {
    const pv = sheet.pivots?.find((p) => p.name === sl.pivot);
    const origen = pv ? pivotSource(model, engine, model.active, pv, pivotLabels(t)) : null;
    const head = origen?.grid[0]?.[sl.col];
    const name = head === undefined ? '' : formatCellValue(head);
    const field = name !== '' ? name : t('common.columnN', { n: sl.col + 1 });
    const nada = { field, entries: [], active: false, limites: null, tramo: null };
    if (!pv || !origen || head === undefined) return nada;
    if (sl.dates)
      return {
        ...nada,
        active: true,
        limites: limitesDe(origen.grid.slice(1).map((r) => r[sl.col] ?? '')),
        tramo: pv.dateFilters?.find((f) => f.field === sl.col) ?? null,
      };
    const ref = pivotSlicerRef(pv, sl.col);
    const hidden = new Set(ref.hidden ?? []);
    return {
      ...nada,
      active: true,
      entries: pivotItems(origen.grid, ref, origen.labels).map((it) => ({
        value: it.key,
        label: it.label,
        hidden: hidden.has(it.key),
      })),
    };
  };

  /* ----- utilidades DOM ----- */

  const cellEl = (pos: Pos): HTMLElement | null =>
    gridRef.current?.querySelector<HTMLElement>(`[data-ref="${refOf(pos)}"]`) ?? null;

  const posOf = (el: HTMLElement): Pos => ({
    c: Number(el.dataset['c'] ?? 0),
    r: Number(el.dataset['r'] ?? 0),
  });

  /** Enlace de la celda (c,r) de la hoja activa leyendo el estado VIVO (gestores de ratón
   *  y de teclado; el render usa `enlaceEnHoja` con lo que pinta). */
  const enlaceEn = (c: number, r: number): string | null => {
    const cur = stateRef.current;
    return enlaceEnHoja(cur.model.sheets[cur.model.active], cur.engine, c, r);
  };

  /** Validación de datos que cubre una celda de la hoja (null si ninguna). */
  const validationOf = (s: SheetData, c: number, r: number): DataValidation | null => {
    const v = s.validations ? validationAt(compileValidations(s.validations), c, r) : null;
    const { model: m, engine: e } = stateRef.current;
    return v && conListaViva(v, m, e, m.sheets.indexOf(s), { c, r });
  };

  /** Evalúa la fórmula de una validación `formula` para la celda (c,r) con el
   *  valor CANDIDATO puesto en un motor DESECHABLE (como Buscar objetivo/Solver):
   *  no toca la hoja real. Las refs relativas de la fórmula se desplazan desde el
   *  inicio del rango de la validación hasta la celda (criterio Excel). El
   *  candidato entra como texto crudo (literal «42» o fórmula «=…»), así que su
   *  RESULTADO es lo que ve la validación. */
  const dvFormulaOk = (
    dv: DataValidation,
    c: number,
    r: number,
    candidate: string,
    hoja = stateRef.current.model.active,
  ): boolean => {
    if (!dv.formula) return true;
    const rect = parseRangeRef(dv.range);
    if (!rect) return true;
    const shifted = shiftRefs(
      dv.formula.startsWith('=') ? dv.formula : `=${dv.formula}`,
      c - rect.c1,
      r - rect.r1,
    );
    const cur = stateRef.current;
    const s = cur.model.sheets[hoja];
    if (!s) return true;
    const eng = buildEngine(cur.model);
    eng.setCell(s.name, refOf({ c, r }), candidate);
    return isTruthy(eng.evaluate(s.name, shifted, c, r));
  };

  /* ----- protección de hoja/celda (paridad Excel; predicados puros en format.ts) ----- */

  /** Antirebote del aviso «hoja protegida» (evita spam al teclear sobre celdas bloqueadas). */
  const protectToastAtRef = useRef(0);
  const notifyProtected = (ref: string): void => {
    const now = ahoraMs();
    if (now - protectToastAtRef.current < 1500) return; // ponytail: throttle simple; sube el umbral si molesta
    protectToastAtRef.current = now;
    notify({
      tone: 'info',
      title: t('sheet.msg.protectedSheet'),
      description: t('sheet.msg.protectedCell', { ref }),
    });
  };
  /** ¿Se puede editar AHORA el contenido de esta celda? (hoja protegida + bloqueada = no;
   *  o fórmula OCULTA aunque esté desbloqueada: editarla la revelaría o borraría). */
  const canEditAt = (pos: Pos, hoja = stateRef.current.model.active): boolean => {
    const s = stateRef.current.model.sheets[hoja];
    const ref = refOf(pos);
    return canEditCellContent(
      !!s?.protect,
      estiloParaMi(s?.protect, ref, s?.styles?.[ref], yo()),
      s?.cells[ref] ?? '',
    );
  };
  /** ¿Se puede SELECCIONAR esta celda? (protegida sin «seleccionar celdas» ⇒ solo desbloqueadas). */
  const canSelectAt = (pos: Pos, hoja = stateRef.current.model.active): boolean => {
    const s = stateRef.current.model.sheets[hoja];
    if (!s?.protect || s.protect.selectCells !== false) return true;
    const ref = refOf(pos);
    return canEditCell(true, estiloParaMi(s.protect, ref, s.styles?.[ref], yo()));
  };
  /** ¿Hay alguna celda bloqueada en el rango con la hoja protegida? (veta ediciones masivas). */
  const rangeLocked = (rc: Rect): boolean => {
    const s = stateRef.current.model.sheets[stateRef.current.model.active];
    if (!s?.protect) return false;
    for (let r = rc.r1; r <= rc.r2; r++) {
      for (let c = rc.c1; c <= rc.c2; c++) {
        const ref = refOf({ c, r });
        if (!canEditCell(true, estiloParaMi(s.protect, ref, s.styles?.[ref], yo()))) return true;
      }
    }
    return false;
  };

  /* ----- selección y edición (§7.1) ----- */

  const select = (raw: Pos, extend: boolean): void => {
    // Una celda cubierta por una combinada es su ancla.
    const fu = extend ? null : fusionEn(stateRef.current.fusiones, raw.c, raw.r);
    const pos = fu ? { c: fu.c1, r: fu.r1 } : raw;
    if (extend) {
      setExt(pos);
    } else {
      setSel(pos);
      setExt(null);
    }
  };

  /** Última celda con contenido de la hoja, o de una fila concreta si se pide;
   *  null si ahí no hay nada (así Fin en una fila vacía se queda quieto en vez de
   *  saltar a la columna A, que es lo que hace Inicio). */
  const lastUsedCell = (row?: number): Pos | null => {
    const cur = stateRef.current;
    const cells = cur.model.sheets[cur.model.active]?.cells ?? {};
    let c = -1;
    let r = -1;
    for (const ref in cells) {
      const p = parseRangeRef(ref);
      if (!p || (row !== undefined && p.r1 !== row)) continue;
      c = Math.max(c, p.c1);
      r = Math.max(r, p.r1);
    }
    return c < 0 ? null : { c, r: row ?? r };
  };

  /** Filas que caben en la ventana de la rejilla: Re Pág/Av Pág mueven una
   *  PANTALLA, no un salto fijo, así que el zoom y el alto real mandan. Al menos
   *  una: antes del primer layout el contenedor mide 0 y no movería nada. */
  const pageRows = (): number => {
    const h = (scrollRef.current?.clientHeight ?? 0) / (stateRef.current.ctx.ui.zoom / 100);
    return Math.max(1, Math.floor(h / CELL_H) - 1);
  };

  const move = (dc: number, dr: number, extend: boolean): void => {
    const cur = stateRef.current;
    const base = extend ? (cur.ext ?? cur.sel) : cur.sel;
    let pos = moverPorFusiones(cur.fusiones, base, dc, dr, MAX_COLS - 1, MAX_ROWS - 1);
    if (!canSelectAt(pos)) {
      // «Seleccionar celdas» desactivado y destino bloqueado: salta a la siguiente
      // celda seleccionable en la dirección del avance (criterio Excel); si no hay
      // ninguna antes del borde, no mueve.
      const sc = Math.sign(dc);
      const sr = Math.sign(dr);
      if (!sc && !sr) return;
      let c = pos.c;
      let r = pos.r;
      do {
        c += sc;
        r += sr;
        if (c < 0 || c >= MAX_COLS || r < 0 || r >= MAX_ROWS) return;
      } while (!canSelectAt({ c, r }));
      pos = { c, r };
    }
    select(pos, extend);
    revelarRef.current = true;
  };

  /** Ctrl+flecha: al borde del bloque de datos, a la próxima celda con datos o al borde
   *  de la hoja (criterio Excel). Mayús extiende como con las flechas. */
  const moveToData = (dc: number, dr: number, extend: boolean): void => {
    const cur = stateRef.current;
    const base = extend ? (cur.ext ?? cur.sel) : cur.sel;
    const to = bordeDeDatos(base, dc, dr);
    move(to.c - base.c, to.r - base.r, extend);
  };

  const bordeDeDatos = (base: Pos, dc: number, dr: number): Pos => {
    const cur = stateRef.current;
    const cells = cur.model.sheets[cur.model.active]?.cells ?? {};
    // Las posiciones con datos de esa fila o columna. Una pasada por las celdas de la
    // hoja: con cien mil son milisegundos, y solo se hace al pulsar.
    const llenas: number[] = [];
    for (const ref in cells) {
      if (stripHtml(cells[ref] ?? '') === '') continue;
      const p = parseRangeRef(ref);
      if (!p) continue;
      if (dr !== 0 && p.c1 === base.c) llenas.push(p.r1);
      else if (dc !== 0 && p.r1 === base.r) llenas.push(p.c1);
    }
    llenas.sort((a, b) => a - b);
    return dr !== 0
      ? { c: base.c, r: saltoADatos(llenas, base.r, dr > 0 ? 1 : -1, MAX_ROWS) }
      : { c: saltoADatos(llenas, base.c, dc > 0 ? 1 : -1, MAX_COLS), r: base.r };
  };

  /** Al entrar en edición, mostrar el texto CRUDO: el «=…» de una fórmula o el
   *  literal sin numfmt (el DOM mostraba el número formateado, solo de render;
   *  si se editara ese texto, el commit re-guardaría el formateado). */
  const showEditSource = (pos: Pos, el: HTMLElement): void => {
    const m = stateRef.current.model;
    const s = m.sheets[m.active];
    const ref = refOf(pos);
    const raw = s?.cells[ref] ?? '';
    // Invariante: nunca escribir el «=…» de una fórmula OCULTA en el DOM de la celda
    // (los llamadores ya la vetan por canEditAt; el resguardo vive en el punto de
    // revelado para que ningún llamador futuro filtre la fórmula).
    if (isFormulaHidden(!!s?.protect, s?.styles?.[ref]) && isFormula(raw)) return;
    // El literal lo pudo escribir un coeditor: se sanea como en `cellHtml`.
    // Lo pintado no siempre es lo guardado: el número formateado, un minigráfico, el total
    // de una tabla, el icono de una regla, la casilla o el texto girado. Editar encima de
    // eso lo guardaría como contenido de la celda.
    const limpio = saneaHtmlDeDocumento(htmlDeEdicion(raw, s?.formats?.[ref]));
    if (el.innerHTML !== limpio) el.innerHTML = limpio;
  };

  /** Entra a editar una celda, o sale. Se sabe en el momento, sin esperar al pintado: el
   *  `focus()` que viene detrás dispara ya `focusin` y `focusout`, y quien los atiende tiene que
   *  saber si la celda ya está abierta (si no, repondría lo que había y se perdería la primera
   *  tecla) o ya cerrada (si no, guardaría lo que se acaba de repintar con Escape). */
  const ponEdicion = (pos: Pos | null): void => {
    stateRef.current.editing = pos !== null;
    editadaRef.current = pos && refOf(pos);
    setHtmlEnEdicion(pos && cellHtml(refOf(pos)));
  };

  /** Mueve la celda activa por dentro de la selección múltiple (Intro/Mayús+Intro en vertical,
   *  Tab/Mayús+Tab en horizontal) sin colapsar el rango. False si solo hay una celda. */
  const avanzarEnSeleccion = (eje: 'vertical' | 'horizontal', dir: 1 | -1): boolean => {
    const cur = stateRef.current;
    if (!cur.ext && !cur.rangoSel) return false;
    const rc = rectSel(cur);
    if (rc.c1 === rc.c2 && rc.r1 === rc.r2) return false;
    const sig = pasoEnSeleccion(rc, cur.sel, eje, dir, (c, r) => {
      if (cur.ocultas.has(r) || cur.colsOcultas.has(c) || !canSelectAt({ c, r })) return true;
      const fu = fusionEn(cur.fusiones, c, r);
      return !!fu && (fu.c1 !== c || fu.r1 !== r);
    });
    if (!sig) return false;
    setRangoSel(rc);
    setSel(sig);
    setExtRaw(sig.c === rc.c2 && sig.r === rc.r2 ? { c: rc.c1, r: rc.r1 } : { c: rc.c2, r: rc.r2 });
    revelarRef.current = true;
    return true;
  };

  const startEdit = (pos: Pos, replaceWith?: string): void => {
    const cur = stateRef.current;
    const rc = rectSel(cur);
    const dentroDeRango =
      (cur.ext !== null || cur.rangoSel !== null) &&
      (rc.c1 < rc.c2 || rc.r1 < rc.r2) &&
      pos.c >= rc.c1 &&
      pos.c <= rc.c2 &&
      pos.r >= rc.r1 &&
      pos.r <= rc.r2;
    if (!canEditAt(pos)) {
      // Hoja protegida + celda bloqueada: solo lectura. Selecciona (para copiar) sin editar.
      setSel(pos);
      if (!dentroDeRango) setExt(null);
      notifyProtected(refOf(pos));
      return;
    }
    setSel(pos);
    if (dentroDeRango) setRangoSel(rc);
    else setExt(null);
    ponEdicion(pos);
    introducirRef.current = replaceWith !== undefined;
    const el = cellEl(pos);
    if (!el) return;
    if (replaceWith === undefined) showEditSource(pos, el);
    else {
      // Lo tecleado sustituye al texto, no a la negrita ni a la alineación de la celda.
      const m = stateRef.current.model;
      const p = parseCell(m.sheets[m.active]?.cells[refOf(pos)] ?? '');
      p.inner = escapeHtml(replaceWith);
      el.innerHTML = replaceWith.startsWith('=') ? p.inner : renderCellHtml(p);
    }
    el.focus();
    setCaretOffsetIn(el, readCellText(el).length);
    // Si el contenido es una fórmula, arranca autocompletado/hints/tintado.
    if (readCellText(el).startsWith('=')) syncCellFx(el, true);
    else endFx();
  };

  /** Commit del contenido editado (blur o confirmación, §7.1): vacío → delete. */
  const commitCell = (pos: Pos, el: HTMLElement): void => {
    // Defensa: una celda bloqueada nunca entra en edición (startEdit la veta), pero
    // si llegara aquí (foco por Tab, etc.) no se persiste su cambio.
    if (!canEditAt(pos)) {
      el.innerHTML = cellHtml(refOf(pos)); // restaura el render
      return;
    }
    const m = stateRef.current.model;
    const s = m.sheets[m.active];
    if (!s) return;
    const ref = refOf(pos);
    const { html, formato } = escribirHtml(el.innerHTML, s.cells[ref] ?? '', s.formats?.[ref]);
    const trozo = trozoElegido(el);
    trozoRef.current = trozo && { ...trozo, sel: stateRef.current.sel, html };
    if ((s.cells[ref] ?? '') === html) {
      // Sin cambios: el DOM quedó mostrando el texto crudo (showEditSource) y no
      // habrá re-render que lo repinte; restaura el render (valor/formato).
      el.innerHTML = cellHtml(ref);
      return;
    }
    // Si lo tecleado no vale, vuelve lo que había.
    if (!escribirEn(pos, html, formato)) el.innerHTML = cellHtml(ref);
  };

  /** Escribe `html` en una celda de la hoja, con su formato si lo trae: lo que comparten la
   *  celda y la barra de fórmulas. False si la validación de datos lo rechaza. */
  const escribirEn = (pos: Pos, html: string, formato: NumFmt | undefined): boolean => {
    const m = stateRef.current.model;
    const s = m.sheets[m.active];
    if (!s) return false;
    const ref = refOf(pos);
    const dv = validationOf(s, pos.c, pos.r);
    const raw = rawText(html);
    if (
      dv?.strict &&
      !validateValue(dv, valorTecleado(pos, raw), () => dvFormulaOk(dv, pos.c, pos.r, raw))
    ) {
      notify({
        tone: 'warning',
        title: dv.errorTitle || t('sheet.msg.badValue'),
        description: validationMessage(dv, ref),
      });
      return false;
    }
    const cells = { ...s.cells };
    if (html === '') delete cells[ref];
    else cells[ref] = html;
    anotarCambio(cells, s.cells, [ref]); // el motor no compara la hoja entera
    // Auto-expandir una tabla si se escribe en su columna/fila adyacente (Excel).
    const grown = html === '' ? null : grownTables(s.tables, pos.c, pos.r);
    // Con un salto dentro, la celda pasa a enseñar sus líneas (como al pulsar Alt+Intro en
    // Excel), y la fila crece lo que pidan.
    let { styles } = s;
    if (raw.includes('\n') && !styles?.[ref]?.wrap) {
      const { shrink: _, ...cs } = styles?.[ref] ?? {};
      styles = { ...styles, [ref]: { ...cs, wrap: true } };
    }
    const next: SheetData = {
      ...s,
      cells,
      ...(styles && { styles }),
      ...(formato && { formats: { ...s.formats, [ref]: formato } }),
      ...(grown && { tables: grown }),
    };
    ponHojaActiva(html !== '' && styles?.[ref]?.wrap ? conAltoDeTexto(next, [ref]) : next);
    return true;
  };

  /** Lo que la validación mira de lo tecleado: el resultado, si es una fórmula. */
  const valorTecleado = (pos: Pos, raw: string, i = stateRef.current.model.active): string => {
    if (!raw.startsWith('=')) return textoDeLiteral(raw);
    const cur = stateRef.current;
    const hoja = cur.model.sheets[i]?.name ?? '';
    return formatCellValue(cur.engine.evaluate(hoja, raw, pos.c, pos.r));
  };

  /** Tablas con el rango extendido si (c,r) cae en su borde derecho/inferior;
   *  null si ninguna crece (evita un re-render inútil). */
  const grownTables = (
    list: SheetTable[] | undefined,
    c: number,
    r: number,
  ): SheetTable[] | null => {
    if (!list || list.length === 0) return null;
    let changed = false;
    const next = list.map((t) => {
      const ct = compileTable(t);
      const grown = ct ? expandRangeForEdit(ct, c, r, MAX_COLS - 1, MAX_ROWS - 1) : null;
      if (!grown) return t;
      changed = true;
      return { ...t, range: `${A1(grown.c1, grown.r1)}:${A1(grown.c2, grown.r2)}` };
    });
    return changed ? next : null;
  };

  const finishEdit = (el: HTMLElement, dc: number, dr: number, enSeleccion = false): void => {
    commitCell(posOf(el), el);
    ponEdicion(null);
    endFx();
    gridRef.current?.focus();
    if (
      enSeleccion &&
      ((dc === 0 && dr !== 0) || (dr === 0 && dc !== 0)) &&
      avanzarEnSeleccion(dc === 0 ? 'vertical' : 'horizontal', (dc || dr) > 0 ? 1 : -1)
    ) {
      return;
    }
    move(dc, dr, false);
  };

  const cancelEdit = (el: HTMLElement): void => {
    // Restaura lo mostrado: valor calculado si es fórmula, HTML con formato si no.
    // (Escape no toca el modelo, así que no hay re-render que lo repinte por sí solo.)
    const ref = refOf(posOf(el));
    el.innerHTML = cellHtml(ref);
    setFx(textoDeEdicion(sheet.cells[ref] ?? '', sheet.formats?.[ref])); // la barra seguía lo escrito
    ponEdicion(null);
    endFx();
    gridRef.current?.focus();
  };

  /* ----- edición de fórmulas: sincronización texto/cursor y acciones ----- */

  /** Cierra el estado de edición de fórmula (autocompletado, refs, tinte). */
  const endFx = (): void => {
    setFxEdit(null);
    setAcIndex(0);
    setAcDismissed(false);
    refInsertRef.current = null;
    pickDragRef.current = null;
  };

  /** Texto crudo de un contenteditable, con NBSP normalizado a espacio (misma
   *  longitud, así los offsets del cursor siguen cuadrando). */
  const readCellText = (el: HTMLElement): string => (el.textContent ?? '').replace(/\u00A0/g, ' ');

  /** Re-tinta el contenteditable con los colores de sus referencias, conservando
   *  el cursor. No hace nada durante una composición IME. */
  const retintCell = (el: HTMLElement, text: string, caret: number): void => {
    if (composingRef.current) return;
    const html = tintedFormulaHtml(text, extractRefs(text, resolveStructuredRect));
    if (el.innerHTML !== html) {
      el.innerHTML = html;
      setCaretOffsetIn(el, caret);
    }
  };

  /** Lee texto+cursor de la celda en edición y actualiza el estado de fórmula.
   *  Si dejó de ser fórmula, limpia el estado y (si estaba tintada) la aplana. */
  const syncCellFx = (el: HTMLElement, retint: boolean): void => {
    const text = readCellText(el);
    const caret = caretOffsetIn(el) ?? text.length;
    if (text.startsWith('=')) {
      if (retint) retintCell(el, text, caret);
      setFxEdit({ surface: 'cell', text, caret });
      setFx(text); // la barra fx refleja la fórmula en curso de la celda
    } else {
      const eraFormula = fxEditRef.current?.surface === 'cell';
      setFxEdit(null);
      if (retint && eraFormula && el.querySelector('span')) {
        // Ya no es fórmula pero quedaban tramos tintados: vuelve a texto plano.
        el.innerHTML = escapeHtml(text);
        setCaretOffsetIn(el, caret);
      }
    }
  };

  /** Columnas de la tabla de un corchete `Tabla[…`: por nombre, o la que contiene
   *  la celda editada si es implícita («[@Col]»). [] si no se encuentra. */
  const columnsForBracket = (brk: { table: string }): string[] => {
    const t =
      brk.table === ''
        ? book.find(
            (x) =>
              x.sheet === sheet.name &&
              sel.c >= x.rect.c1 &&
              sel.c <= x.rect.c2 &&
              sel.r >= x.rect.r1 &&
              sel.r <= x.rect.r2,
          )
        : book.find((x) => x.table.name.toLowerCase() === brk.table.toLowerCase());
    return t?.columns ?? [];
  };

  /**
   * Autocompletado bajo el cursor: columnas si el cursor teclea dentro de
   * `Tabla[…`; si no, funciones + nombres de tabla que casan por prefijo (máx. 8
   * + tablas). Null si no hay nada que ofrecer o si la única coincidencia ya está
   * escrita entera (paridad con la UX previa de funciones).
   */
  const acAt = (text: string, caret: number): AcState | null => {
    const brk = tableBracketAt(text, caret);
    if (brk) {
      const pre = brk.prefix.toLowerCase();
      const cols = columnsForBracket(brk).filter((c) => c.toLowerCase().startsWith(pre));
      if (cols.length === 1 && cols[0]!.toLowerCase() === pre) return null;
      return cols.length > 0
        ? {
            items: cols.slice(0, 8).map((label): AcItem => ({ label, kind: 'column' })),
            start: brk.start,
            end: brk.end,
          }
        : null;
    }
    const tok = funcTokenAt(text, caret);
    if (!tok) return null;
    const up = tok.prefix.toUpperCase();
    const items: AcItem[] = [];
    // Los nombres definidos van primero (son del libro, lo más probable) y como mucho 4.
    for (const n of namesVisibleFrom(model.names, sheet.name)) {
      if (items.length < 4 && n.toUpperCase().startsWith(up))
        items.push({ label: n, kind: 'name' });
    }
    // Se ofrecen con el nombre de aquí y en su orden; quien teclea el inglés también las
    // encuentra, detrás.
    const region = regionHoja();
    const fns = FN_NAMES.filter((n) => n.startsWith(up) || nombreLocal(n, region).startsWith(up))
      .map((n) => nombreLocal(n, region))
      .sort((a, b) => +b.startsWith(up) - +a.startsWith(up) || (a < b ? -1 : 1));
    for (const label of fns.slice(0, 8 - items.length)) items.push({ label, kind: 'fn' });
    for (const t of book) {
      if (items.length >= 12) break;
      if (
        t.table.name.toUpperCase().startsWith(up) &&
        !items.some((x) => x.kind === 'table' && x.label === t.table.name)
      )
        items.push({ label: t.table.name, kind: 'table' });
    }
    // Única coincidencia (función o nombre) ya escrita entera → no ofrecer nada.
    const only = items.length === 1 ? items[0]! : null;
    if (only && only.kind !== 'table' && only.label.toUpperCase() === up) return null;
    return items.length > 0 ? { items, start: tok.start, end: tok.end } : null;
  };

  /** Aplica un texto+cursor nuevos a la superficie activa (barra o celda),
   *  re-tintando y conservando el foco/cursor. */
  const applyFxText = (surface: 'cell' | 'bar', text: string, caret: number): void => {
    if (surface === 'bar') {
      setFx(text);
      fxPendienteRef.current = { pos: sel, texto: text };
      pendingBarCaretRef.current = caret;
    } else {
      const el = cellEl(sel);
      if (el) {
        el.innerHTML = tintedFormulaHtml(text, extractRefs(text, resolveStructuredRect));
        el.focus();
        setCaretOffsetIn(el, caret);
      }
      setFx(text); // espejo en la barra fx
    }
    setFxEdit({ surface, text, caret });
  };

  /** Ref A1 de un clic/arrastre en la rejilla: «A1» o «A1:B3» (sin anclar). */
  const rangeRefStr = (a: Pos, b: Pos): string => {
    const r = rectOf(a, b);
    const tl = refOf({ c: r.c1, r: r.r1 });
    return r.c1 === r.c2 && r.r1 === r.r2 ? tl : `${tl}:${refOf({ c: r.c2, r: r.r2 })}`;
  };

  /**
   * Inserta (o reemplaza la recién insertada / la que TOCA el cursor) un texto de
   * referencia en la fórmula en edición; la celda/barra SIGUE en edición (Excel
   * point-and-click). Sin ref pendiente, si el cursor toca una ref ya escrita se
   * SUSTITUYE esa (no se añade otra): recolocar el cursor sobre la recién
   * autocompletada y clicar otra la reemplaza (paridad Excel/Sheets). Núcleo común
   * del point-and-click de celdas y del de cabeceras (columna/fila entera).
   */
  const insertRefText = (fe: FxEditState, refStr: string): void => {
    const prev = refInsertRef.current;
    const onRef = prev ? null : refAtCaret(fe.text, fe.caret);
    const start = prev ? prev.start : onRef ? onRef.start : fe.caret;
    const end = prev ? prev.end : onRef ? onRef.end : fe.caret;
    const text = fe.text.slice(0, start) + refStr + fe.text.slice(end);
    refInsertRef.current = { start, end: start + refStr.length };
    setAcDismissed(true); // «A1» también es el principio de un nombre, pero ya está elegido
    applyFxText(fe.surface, text, start + refStr.length);
  };

  /** Inserta la ref del rango ancla→foco (clic/arrastre sobre celdas). */
  const insertRefFromPick = (fe: FxEditState, anchor: Pos, focus: Pos): void => {
    insertRefText(fe, rangeRefStr(anchor, focus));
  };

  /** Apunta con las flechas la referencia de la fórmula en curso, como en Excel: la primera
   *  parte de la celda que se edita y las siguientes la mueven; con Mayús crece, y con Ctrl
   *  salta al borde de los datos. False si ahí no cabe una referencia. */
  const apuntarConFlecha = (fe: FxEditState, dc: number, dr: number, e: KeyboardEvent): boolean => {
    const apuntando = refInsertRef.current !== null && pickFocusRef.current !== null;
    if (!apuntando && !(introducirRef.current && expectsRef(fe.text, fe.caret))) return false;
    const base = apuntando ? pickFocusRef.current! : stateRef.current.sel;
    const to =
      e.ctrlKey || e.metaKey
        ? bordeDeDatos(base, dc, dr)
        : {
            c: Math.min(MAX_COLS - 1, Math.max(0, base.c + dc)),
            r: Math.min(MAX_ROWS - 1, Math.max(0, base.r + dr)),
          };
    const ancla = e.shiftKey && apuntando ? pickAnchorRef.current! : to;
    pickAnchorRef.current = ancla;
    pickFocusRef.current = to;
    revelarRef.current = to;
    insertRefFromPick(fe, ancla, to);
    return true;
  };

  /** Inserta una ref de COLUMNA (A:C) o FILA (1:3) entera (clic/arrastre sobre las
   *  cabeceras); una sola da «A:A» / «1:1». Los extremos se normalizan. */
  const insertHeaderRef = (fe: FxEditState, kind: 'col' | 'row', a: number, b: number): void => {
    const lo = Math.min(a, b);
    const hi = Math.max(a, b);
    insertRefText(fe, kind === 'col' ? `${colName(lo)}:${colName(hi)}` : `${lo + 1}:${hi + 1}`);
  };

  /** ¿La fórmula en edición está lista para recibir una ref por point-and-click?
   *  Cierto en posición de operando (espera ref), con una ref recién insertada
   *  (pendiente), o si el cursor TOCA una ref ya escrita (clicar la sustituye). */
  const pickReady = (fe: FxEditState): boolean =>
    expectsRef(fe.text, fe.caret) ||
    refInsertRef.current !== null ||
    refAtCaret(fe.text, fe.caret) !== null;

  /**
   * Acepta una sugerencia del autocompletado sustituyendo el token bajo el cursor:
   * función → «NOMBRE(»; tabla → «Tabla[» (deja el cursor listo para la columna);
   * columna → «Columna]» (cierra el corchete). Reaprovecha el «[»/«]» ya tecleado
   * si lo hay (no lo duplica). Recalcula el contexto desde el ref vivo del editor.
   */
  const acceptAc = (surface: 'cell' | 'bar', item: AcItem): void => {
    const fe = fxEditRef.current;
    if (!fe) return;
    const ac = acAt(fe.text, fe.caret);
    if (!ac) return;
    const { start, end } = ac;
    let body: string;
    let caret: number;
    if (item.kind === 'fn') {
      body = `${item.label}(`;
      caret = start + body.length;
    } else if (item.kind === 'name') {
      body = item.label;
      caret = start + body.length;
    } else if (item.kind === 'table') {
      body = fe.text[end] === '[' ? item.label : `${item.label}[`;
      caret = start + item.label.length + 1; // tras el «[»
    } else {
      body = fe.text[end] === ']' ? item.label : `${item.label}]`;
      caret = start + item.label.length + 1; // tras el «]»
    }
    refInsertRef.current = null;
    setAcDismissed(false);
    setAcIndex(0);
    applyFxText(surface, fe.text.slice(0, start) + body + fe.text.slice(end), caret);
  };

  /** F4: cicla el anclaje de la referencia bajo el cursor de la superficie activa. */
  const doF4 = (surface: 'cell' | 'bar'): void => {
    const fe = fxEditRef.current;
    if (!fe) return;
    const res = cycleRefAt(fe.text, fe.caret);
    if (!res) return;
    refInsertRef.current = null;
    applyFxText(surface, res.text, res.caret);
  };

  const clearRange = (): void => {
    const cur = stateRef.current;
    const s = cur.model.sheets[cur.model.active];
    if (!s) return;
    if (rangeLocked(rect)) {
      notifyProtected(refOf({ c: rect.c1, r: rect.r1 }));
      return;
    }
    const cells = { ...s.cells };
    let changed = false;
    for (let r = rect.r1; r <= rect.r2; r++) {
      for (let c = rect.c1; c <= rect.c2; c++) {
        const ref = refOf({ c, r });
        if (ref in cells) {
          delete cells[ref];
          changed = true;
        }
      }
    }
    if (changed) applyCells(cells);
  };

  /* ----- portapapeles: copiar/cortar/pegar (multi-celda, con ajuste de refs) ----- */

  /** Copia/corta la selección o pega desde el portapapeles del sistema. */
  const doClipboard = async (cmd: 'copy' | 'paste', value?: string): Promise<void> => {
    const cur = stateRef.current;
    const s = cur.model.sheets[cur.model.active];
    if (!s) return;
    if (cmd === 'copy') {
      const cut = value === 'cut';
      const r = rectSel(cur);
      if (cut && rangeLocked(r)) {
        notifyProtected(refOf({ c: r.c1, r: r.r1 }));
        return;
      }
      const id = crypto.randomUUID();
      // Lo que esconde un filtro no se copia: no se ve que esté ahí.
      const { tsv, html } = buildClipboardPayload(
        s,
        r,
        cur.engine,
        id,
        (f) => !cut && !!s.autofilter && cur.ocultas.has(f),
      );
      clipRef.current = cut ? { id, tsv, rect: r, hoja: s.id, hojaIdx: cur.model.active } : null;
      try {
        await writeClipboard(tsv, html);
      } catch {
        clipRef.current = null;
        notify({
          tone: 'warning',
          title: t(cut ? 'sheet.msg.cutFailed' : 'sheet.msg.copyFailed'),
          description: t('sheet.msg.clipboardDenied'),
        });
      }
      return;
    }
    if (pegadoRef.current) {
      applyPaste(pegadoRef.current, false);
      return;
    }
    let payload: ClipPayload | null = null;
    try {
      payload = await readClipboard();
    } catch {
      payload = null;
    }
    if (!payload) {
      notify({
        tone: 'warning',
        title: t('sheet.msg.pasteFailed'),
        description: t('sheet.msg.clipboardEmpty'),
      });
      return;
    }
    applyPaste(payload, value === 'values');
  };

  /** Pega en la selección lo copiado; lo cortado aquí se MUEVE. */
  const applyPaste = (payload: ClipPayload, valuesOnly: boolean): void => {
    const cur = stateRef.current;
    const m = cur.model;
    const s = m.sheets[m.active];
    if (!s) return;
    const a = sinCola(rectSel(cur), cur.usado.maxCol, cur.usado.maxRow);
    // Solo si lo que hay en el portapapeles es lo que se cortó: si otra ventana o programa lo
    // pisó entre el corte y el pegado, no se toca el origen. También funciona si el navegador
    // solo pudo leer texto plano (`readText`): se comprueba contra el TSV cortado.
    const clip = clipRef.current;
    const mismoCorte =
      !valuesOnly &&
      clip !== null &&
      ((payload.kind === 'sytue' && clip.id === payload.id) ||
        (payload.kind === 'ajeno' && clip.tsv === payload.tsv));
    if (mismoCorte) {
      const { c1, r1, c2, r2 } = clip.rect;
      const destino = { c1: a.c1, r1: a.r1, c2: a.c1 + c2 - c1, r2: a.r1 + r2 - r1 };
      if (rangeLocked(destino)) {
        notifyProtected(refOf({ c: a.c1, r: a.r1 }));
        return;
      }
      const de =
        clip.hoja !== undefined ? m.sheets.findIndex((x) => x.id === clip.hoja) : clip.hojaIdx;
      const next = moverRango(m, de, clip.rect, { hoja: m.active, c: a.c1, r: a.r1 });
      clipRef.current = null;
      if (!next) {
        avisar('sheet.msg.pasteFailed');
        return;
      }
      apply(next);
      elegir(destino);
      gridRef.current?.focus();
      return;
    }
    let bloque: Bloque;
    if (payload.kind === 'sytue') bloque = payload.bloque;
    else {
      const { celdas, merges } = payload.pegado;
      bloque = { c0: a.c1, filas: celdas.map((_, i) => a.r1 + i), celdas, merges };
    }
    if (valuesOnly) {
      // Lo de otro programa se queda con su formato de número: sin él, una fecha es un número.
      const valor = (x: CeldaCopiada): CeldaCopiada => ({
        ...x,
        raw: escapeHtml(x.valor),
        fmt: payload.kind === 'sytue' ? null : x.fmt,
      });
      bloque = { ...bloque, celdas: bloque.celdas.map((f) => f.map(valor)) };
    }
    const todo = !valuesOnly && (payload.kind === 'sytue' || payload.pegado.conFormato);
    const { hoja, rect } = pegarBloque(s, bloque, a, todo);
    ponHojaActiva(hoja);
    elegir(rect);
    gridRef.current?.focus();
  };

  /** Ctrl+V con la rejilla enfocada, y pegar dentro de una celda abierta: el navegador da lo
   *  copiado en el propio gesto, sin pedir permiso. */
  const onPaste = (e: ClipboardEvent): void => {
    const datos = e.clipboardData;
    const foco = document.activeElement;
    if (!datos || !gridRef.current?.contains(foco)) return;
    if (stateRef.current.editing) {
      // Dentro de una celda se pega texto: el HTML de otra página traería sus estilos.
      e.preventDefault();
      document.execCommand(
        'insertText',
        false,
        datos.getData('text/plain').replace(/\r\n?/g, '\n').replace(/\n$/, ''),
      );
      return;
    }
    const html = datos.getData('text/html');
    const texto = datos.getData('text/plain');
    e.preventDefault();
    // Una captura o una imagen copiada, sin texto ni celdas que pegar.
    const imagen = [...datos.files].find((f) => f.type.startsWith('image/'));
    if (imagen && texto === '') {
      leerImagen(imagen, (src) => dispatchSheetCommand('imageadd', src));
      return;
    }
    void leerCopiado(html, texto)
      .then((copiado) => {
        if (!copiado || !gridRef.current?.isConnected) return;
        // Por el mando, que es quien mira los permisos.
        pegadoRef.current = copiado;
        dispatchSheetCommand('paste');
        pegadoRef.current = null;
      })
      .catch(() => {});
  };
  const onPasteRef = useUltimo(onPaste);
  useEffect(() => {
    const pegar = (e: ClipboardEvent): void => onPasteRef.current(e);
    document.addEventListener('paste', pegar);
    return () => document.removeEventListener('paste', pegar);
  }, [onPasteRef]);

  /* ----- insertar/borrar filas y columnas (lo que rebosa del límite de la hoja se pierde) ----- */

  const applyStructural = (cmd: SheetCommand, value?: string): void => {
    const cur = stateRef.current;
    const s = cur.model.sheets[cur.model.active];
    if (!s) return;
    const rc = rectSel(cur);
    // Qué le pasa a la rejilla, para que las FÓRMULAS lo sepan. Antes no se
    // reescribían: insertar una fila movía los datos y dejaba `=SUMA(A1:A5)`
    // sumando cinco filas cuando ya eran seis. Ni error ni aviso — solo un
    // resultado que pasaba a estar mal, que es la peor forma de fallar que tiene
    // una hoja de cálculo. Ver sheets/refshift.ts para las reglas. Lo que rebosa el
    // límite de la hoja se pierde.
    // `hoja`: solo se mueven las referencias que apuntan a esta hoja, estén donde estén.
    // Se insertan tantas como hay elegidas, como en Excel; con columnas enteras elegidas, una
    // sola fila, y al revés.
    const cuantas = (a: number, b: number, todas: number): number =>
      a === 0 && b >= todas - 1 ? 1 : b - a + 1;
    const desplazamiento: Desplazamiento = {
      hoja: s.name,
      ...(cmd === 'insrow'
        ? {
            eje: 'fila',
            desde: value === 'below' ? rc.r2 + 1 : rc.r1,
            cantidad: cuantas(rc.r1, rc.r2, nRows),
            tope: MAX_ROWS,
          }
        : cmd === 'delrow'
          ? { eje: 'fila', desde: rc.r1, cantidad: -(rc.r2 - rc.r1 + 1), tope: MAX_ROWS }
          : cmd === 'inscol'
            ? {
                eje: 'columna',
                desde: value === 'right' ? rc.c2 + 1 : rc.c1,
                cantidad: cuantas(rc.c1, rc.c2, nCols),
                tope: MAX_COLS,
              }
            : { eje: 'columna', desde: rc.c1, cantidad: -(rc.c2 - rc.c1 + 1), tope: MAX_COLS }),
    };
    vistas.mover(s.name, desplazamiento); // las vistas de filtro de cada persona, igual
    // La hoja entera —sus celdas con su formato y su estilo, sus fórmulas, sus objetos
    // (tablas, minigráficos, gráficos, segmentaciones, el autofiltro, el formato
    // condicional, las validaciones, el esquema, las combinadas, los anchos y altos) y la
    // identidad de filas y columnas— y las fórmulas de las OTRAS hojas que la citan
    // (`=Ventas!B4` en «Resumen») siguen a sus celdas (`desplazarHojas`, refshift.ts); los
    // nombres definidos que apuntan a ella, igual (nombres.ts). Lo que flota encima sigue a la
    // celda que tiene debajo (seguir.ts).
    const first = cur.model.sheets[0]?.name ?? s.name;
    const sheets = desplazarHojas(cur.model.sheets, cur.model.active, desplazamiento);
    sheets[cur.model.active] = seguirObjetos(s, sheets[cur.model.active]!, desplazamiento);
    apply(
      withNames(
        { ...cur.model, sheets },
        moverNombres(cur.model.names, s.name, first, desplazamiento),
      ),
      true,
      true,
    );
    setExt(null);
  };

  /* ----- Tablas con formato (ListObject): crear/quitar/estilo/totales -----
   * ponytail: al insertar/borrar filas o columnas (applyStructural) el rango de
   * la tabla NO se reajusta, igual que el autofiltro/gráficos; sincronizarlo es
   * un follow-up. Un solo autofiltro por hoja: crear una tabla con cabeceras lo
   * fija sobre ella (da los botones de filtro/orden gratis). */
  const runTableCommand = (cmd: SheetCommand, value?: string): void => {
    const cur = stateRef.current;
    const s = cur.model.sheets[cur.model.active];
    if (!s) return;
    const tablesOf = s.tables ?? [];
    const setSheet = (next: SheetData): void =>
      apply({
        ...cur.model,
        sheets: cur.model.sheets.map((x, i) => (i === cur.model.active ? next : x)),
      });
    /** Índice de la tabla que cubre el ancla (la última definida gana); -1 si ninguna. */
    const anchorIdx = (): number => {
      let idx = -1;
      tablesOf.forEach((t, i) => {
        const rr = parseRangeRef(t.range);
        if (
          rr &&
          cur.sel.c >= rr.c1 &&
          cur.sel.c <= rr.c2 &&
          cur.sel.r >= rr.r1 &&
          cur.sel.r <= rr.r2
        )
          idx = i;
      });
      return idx;
    };

    if (cmd === 'tableadd') {
      let req: Record<string, unknown> = {};
      try {
        req = JSON.parse(value ?? '{}') as Record<string, unknown>;
      } catch {
        return;
      }
      const rect = parseRangeRef(typeof req['range'] === 'string' ? req['range'] : '');
      if (!rect) return;
      if (rect.c1 >= MAX_COLS || rect.r1 >= MAX_ROWS) return; // ancla fuera de rejilla: no crear tabla fantasma
      const c2 = Math.min(rect.c2, MAX_COLS - 1);
      const r2 = Math.min(rect.r2, MAX_ROWS - 1);
      const headers = req['headers'] !== false;
      const range = `${refOf({ c: rect.c1, r: rect.r1 })}:${refOf({ c: c2, r: r2 })}`;
      const table: SheetTable = { name: uniqueTableName(tablesOf.map((t) => t.name)), range };
      if (typeof req['style'] === 'string') table.style = tableStyleOf(req['style']).id;
      if (!headers) table.headers = false;
      const clean = sanitizeTable(table);
      if (!clean) return;
      const cells = { ...s.cells };
      if (headers) {
        // Nombres de columna únicos en la cabecera (rellena vacíos, desambigua duplicados).
        const raw: string[] = [];
        for (let c = rect.c1; c <= c2; c++)
          raw.push(textoLiteral(cells[refOf({ c, r: rect.r1 })] ?? ''));
        uniqueHeaderNames(raw).forEach((nm, i) => {
          if (nm === raw[i]) return;
          const ref = refOf({ c: rect.c1 + i, r: rect.r1 });
          const p = parseCell(cells[ref] ?? ''); // conserva negrita/cursiva/alineación
          p.inner = escapeHtml(nm);
          cells[ref] = renderCellHtml(p);
        });
      }
      const next: SheetData = { ...s, cells, tables: [...tablesOf, clean] };
      if (headers) next.autofilter = { row: rect.r1, c1: rect.c1, c2 }; // botones de filtro/orden
      setSheet(next);
      setSel({ c: rect.c1, r: rect.r1 });
      setExt({ c: c2, r: r2 });
      notify({
        tone: 'info',
        title: t('sheet.msg.tableCreated'),
        description: t('sheet.msg.tableCreated.detail', { name: clean.name, range }),
      });
      return;
    }

    const idx = anchorIdx();

    if (cmd === 'tabledel') {
      if (idx < 0) return;
      const gone = tablesOf[idx]!;
      const next: SheetData = { ...s };
      const tables = tablesOf.filter((_, i) => i !== idx);
      if (tables.length > 0) next.tables = tables;
      else delete next.tables;
      // Quita el autofiltro si cubría exactamente la cabecera de esta tabla.
      const rr = parseRangeRef(gone.range);
      if (
        rr &&
        s.autofilter &&
        s.autofilter.row === rr.r1 &&
        s.autofilter.c1 === rr.c1 &&
        s.autofilter.c2 === rr.c2
      ) {
        delete next.autofilter;
      }
      // Si era una tabla de datos externos, quita también su definición de refresco
      // (borrar la tabla desvincula el origen; «Actualizar todo» no la resucita).
      if (s.externalTables?.some((e) => e.table === gone.name)) {
        const ext = s.externalTables.filter((e) => e.table !== gone.name);
        if (ext.length > 0) next.externalTables = ext;
        else delete next.externalTables;
      }
      setSheet(next);
      return;
    }

    if (cmd === 'tablestyle') {
      if (idx < 0) return;
      const style = tableStyleOf(value).id;
      applySheet({ tables: tablesOf.map((t, i) => (i === idx ? { ...t, style } : t)) });
      return;
    }

    if (cmd === 'tabletotals') {
      if (idx < 0) return;
      const t0 = tablesOf[idx]!;
      const rr = parseRangeRef(t0.range);
      if (!rr) return;
      const turnOn = t0.totalsRow !== true;
      if (turnOn && rr.r2 + 1 >= MAX_ROWS) {
        notify({
          tone: 'warning',
          title: t('sheet.msg.noRoom'),
          description: t('sheet.msg.noRoomTotals'),
        });
        return;
      }
      // `tabla`, no `t`: en este componente `t` es el traductor, y la variable
      // local lo sombreaba dentro de todo el bloque.
      const tabla: SheetTable = { ...t0 };
      if (turnOn) {
        tabla.totalsRow = true;
        tabla.range = `${refOf({ c: rr.c1, r: rr.r1 })}:${refOf({ c: rr.c2, r: rr.r2 + 1 })}`;
        tabla.totals = { ...t0.totals, [String(rr.c2 - rr.c1)]: 'sum' }; // última columna: suma (Excel)
      } else {
        delete tabla.totalsRow;
        delete tabla.totals;
        tabla.range = `${refOf({ c: rr.c1, r: rr.r1 })}:${refOf({ c: rr.c2, r: rr.r2 - 1 })}`;
      }
      applySheet({ tables: tablesOf.map((x, i) => (i === idx ? tabla : x)) });
      return;
    }

    if (cmd === 'tabletotalfn') {
      let req: Record<string, unknown> = {};
      try {
        req = JSON.parse(value ?? '{}') as Record<string, unknown>;
      } catch {
        return;
      }
      const name = typeof req['name'] === 'string' ? req['name'] : '';
      const col = Math.trunc(Number(req['col']));
      const fn = req['fn'];
      const ti = tablesOf.findIndex((t) => t.name === name);
      const valid: readonly TableTotalFn[] = [
        'none',
        'sum',
        'average',
        'count',
        'counta',
        'min',
        'max',
      ];
      if (ti < 0 || !Number.isInteger(col) || col < 0) return;
      if (typeof fn !== 'string' || !valid.includes(fn as TableTotalFn)) return;
      const t: SheetTable = { ...tablesOf[ti]! };
      const totals = { ...t.totals };
      if (fn === 'none') delete totals[String(col)];
      else totals[String(col)] = fn as TableTotalFn;
      if (Object.keys(totals).length > 0) t.totals = totals;
      else delete t.totals;
      applySheet({ tables: tablesOf.map((x, i) => (i === ti ? t : x)) });
      return;
    }
  };

  /* ----- validación de datos: desplegable de lista sobre la celda activa ----- */

  const validRef = useRef<HTMLDivElement>(null);
  /** Desplegable de autofiltro abierto (encabezado de columna); patrón del de validación. */
  const filterRef = useRef<HTMLDivElement>(null);

  /** Escribe en la celda activa un valor elegido del desplegable de validación. */
  const pickValue = (val: string): void => {
    const cur = stateRef.current;
    const s = cur.model.sheets[cur.model.active];
    setValidOpen(false);
    if (!s) return;
    if (!canEditAt(cur.sel)) {
      notifyProtected(refOf(cur.sel));
      return;
    }
    const ref = refOf(cur.sel);
    const { html, formato } = escribirTexto(val, s.cells[ref] ?? '', s.formats?.[ref]);
    escribirEn(cur.sel, html, formato);
    gridRef.current?.focus();
  };

  // Cambiar de celda/hoja cierra el desplegable (el teclado no dispara clic fuera).
  useEffect(() => setValidOpen(false), [sel.c, sel.r, model.active]);

  // Cursor remoto: publica la selección local (hoja + rango) a los peers. El
  // transporte agrupa por tiempo (throttle) y degrada sin WS. sendCursor es estable.
  const sendCursor = ctx.sendCursor;
  const hojaActiva = model.sheets[model.active];
  const sheetsRef = useRef(model.sheets);
  sheetsRef.current = model.sheets;
  useEffect(() => {
    const rc = rangoSel ?? rectOf(sel, ext);
    sendCursor(anclarPosHoja(sheetsRef.current, model.active, rc));
    // Se reenvía si cambia la selección o la estructura de la hoja (insertar o borrar filas
    // propias mueve el sitio al que apunta la selección); lo ajeno lo siguen las anclas.
  }, [sel, ext, rangoSel, model.active, sendCursor, hojaActiva?.rowIds, hojaActiva?.colIds]);

  // Toque/clic fuera y Escape cierran el desplegable (patrón de los popover del
  // ribbon). Es `pointerdown` y no `mousedown` porque un móvil solo sintetiza
  // eventos de ratón sobre elementos «clicables»: tocando la rejilla, el
  // desplegable se quedaba abierto tapando la celda que se acababa de elegir.
  useEffect(() => {
    if (!validOpen) return;
    const onDown = (e: Event): void => {
      if (!validRef.current?.contains(e.target as Node)) setValidOpen(false);
    };
    const onKey = (e: KeyboardEvent): void => {
      if (e.key === 'Escape') setValidOpen(false);
    };
    document.addEventListener('pointerdown', onDown);
    document.addEventListener('keydown', onKey);
    return () => {
      document.removeEventListener('pointerdown', onDown);
      document.removeEventListener('keydown', onKey);
    };
  }, [validOpen]);

  // Lo que no cabe a la derecha o por abajo se corre y se encoge: en el teléfono, el de una
  // columna del borde salía cortado.
  const panelFiltroRef = useRef<HTMLDivElement>(null);
  useLayoutEffect(() => {
    const el = panelFiltroRef.current;
    const caja = scrollRef.current?.getBoundingClientRect();
    if (!el || !caja) return;
    el.style.translate = '';
    const r = el.getBoundingClientRect();
    const zoom = r.width / el.offsetWidth || 1;
    const sobra = Math.min(r.right - caja.right + 4, r.left - caja.left);
    if (sobra > 0) el.style.translate = `${-sobra / zoom}px`;
    el.style.maxHeight = `${Math.min(384, Math.max(160, (caja.bottom - r.top - 4) / zoom))}px`;
  }, [filterCol, condOpen]);

  // Toque/clic fuera y Escape cierran el desplegable de autofiltro abierto.
  useEffect(() => {
    if (filterCol === null) {
      setCondOpen(false);
      return;
    }
    const onDown = (e: Event): void => {
      if (!filterRef.current?.contains(e.target as Node)) setFilterCol(null);
    };
    const onKey = (e: KeyboardEvent): void => {
      if (e.key === 'Escape') setFilterCol(null);
    };
    document.addEventListener('pointerdown', onDown);
    document.addEventListener('keydown', onKey);
    return () => {
      document.removeEventListener('pointerdown', onDown);
      document.removeEventListener('keydown', onKey);
    };
  }, [filterCol]);

  /* ----- autorelleno: asa en la esquina de la selección (Pointer Events) ----- */

  /** Celda bajo un punto de pantalla, por geometría (la rejilla es de paso fijo;
   *  elementFromPoint devolvería el propio asa capturada). Corrige el zoom CSS
   *  y salta las filas ocultas por el filtro. */
  const posFromPoint = (x: number, y: number): Pos | null => {
    const grid = gridRef.current;
    if (!grid) return null;
    const cur = stateRef.current;
    const vis = cur.visRows;
    const visC = cur.visCols;
    if (vis.length === 0 || visC.length === 0) return null;
    const b = grid.getBoundingClientRect(); // ya escalado por el zoom CSS
    const z = cur.ctx.ui.zoom / 100;
    // Los carriles del canalón (OX/OY) desplazan el origen; las filas/columnas
    // ocultas por filtro o esquema no ocupan sitio → se mapea por índice visible.
    const px = (x - b.left) / z;
    const py = (y - b.top) / z;
    const cs = hayAnchos
      ? indiceEn(
          visC.map((c) => cur.colX[c] ?? 0),
          px,
        )
      : clamp(Math.floor((px - cur.ox) / CELL_W), 0, visC.length - 1);
    const i = cur.rowTop
      ? indiceEn(cur.rowTop, py)
      : clamp(Math.floor((py - cur.oy) / CELL_H), 0, vis.length - 1);
    return { c: visC[cs] ?? 0, r: vis[i] ?? 0 };
  };

  const sameRect = (a: Rect | null, b: Rect | null): boolean =>
    a === b || (!!a && !!b && a.c1 === b.c1 && a.c2 === b.c2 && a.r1 === b.r1 && a.r2 === b.r2);

  const onFillDown = (e: PointerEvent): void => {
    e.preventDefault(); // sin foco ni mousedown de la rejilla
    e.stopPropagation();
    const cur = stateRef.current;
    fillDragRef.current = { src: rectSel(cur), rect: null };
    (e.currentTarget as HTMLElement).setPointerCapture(e.pointerId);
  };

  const onFillMove = (e: PointerEvent): void => {
    const drag = fillDragRef.current;
    if (!drag) return;
    const pos = posFromPoint(e.clientX, e.clientY);
    if (!pos) return;
    const next = destinoRelleno(drag.src, pos);
    if (!sameRect(drag.rect, next)) {
      drag.rect = next;
      setFillRect(next);
    }
  };

  const onFillCancel = (): void => {
    fillDragRef.current = null;
    setFillRect(null);
  };

  /** Al soltar, sigue la serie; con Ctrl, copia. */
  const onFillUp = (e: { ctrlKey: boolean; metaKey: boolean }): void => {
    const drag = fillDragRef.current;
    onFillCancel();
    if (drag?.rect) applyFill(drag.src, drag.rect, !e.ctrlKey && !e.metaKey);
  };

  /** Copia el bloque origen sobre el destino en mosaico ajustando las
   *  referencias RELATIVAS de las fórmulas (shiftRefs); literales, formato de
   *  celda (HTML) y formato de número viajan tal cual. */
  const applyFill = (src: Rect, target: Rect, serie: boolean): void => {
    const m = stateRef.current.model;
    const s = m.sheets[m.active];
    if (!s) return;
    if (rangeLocked(target)) {
      notifyProtected(refOf({ c: target.c1, r: target.r1 }));
      return;
    }
    const { engine: motor, ocultas } = stateRef.current;
    ponHojaActiva(
      rellenarArrastrando(
        s,
        src,
        target,
        serie,
        (c, r) => motor.getValue(s.name, A1(c, r)),
        listasDeSeries(),
        (r) => ocultas.has(r),
      ),
    );
    // La selección pasa a cubrir origen + relleno (criterio Excel).
    setSel({ c: Math.min(src.c1, target.c1), r: Math.min(src.r1, target.r1) });
    setExt({ c: Math.max(src.c2, target.c2), r: Math.max(src.r2, target.r2) });
  };

  /** «Dividir ventana» por la celda activa, según lo que se ve ahora. */
  const dividirPorLaCelda = (): SheetSplit | undefined => {
    const cur = stateRef.current;
    const el = scrollRef.current;
    const z = cur.ctx.ui.zoom / 100;
    return divisionEn(
      cur.sel,
      ejeVisto(
        cur.visCols,
        (k) => (k < cur.visCols.length ? cur.colX[cur.visCols[k]!]! : cur.colX[cur.cols]!) - cur.ox,
        (el?.scrollLeft ?? 0) / z,
        (el?.clientWidth || VISTA_INICIAL.w) / z - cur.ox,
      ),
      ejeVisto(
        cur.visRows,
        (k) => (cur.rowTop ? (cur.rowTop[k] ?? 0) - cur.oy : k * CELL_H),
        (el?.scrollTop ?? 0) / z,
        (el?.clientHeight || VISTA_INICIAL.h) / z - cur.oy,
      ),
    );
  };

  /* ----- registro de comandos de la pestaña InicioSheets ----- */

  const avisar = (title: DocsKey, description?: string): void => {
    notify({ tone: 'warning', title: t(title), ...(description ? { description } : {}) });
  };

  /** La hoja con sitio para los textos girados y para los que ocupan varias líneas en esas
   *  celdas: solo crece, y solo donde hay texto. */
  const conAltoDeTexto = (s: SheetData, refs: Iterable<string>): SheetData => {
    let next = s;
    for (const [r, alto] of altosDeTexto(s, refs)) {
      if (alto > medidaDe(s.rowHeights, r, CELL_H, ALTO_MAX))
        next = medidasPedidas(next, false, [r], alto);
    }
    return next;
  };

  /** Lo que no se ve de una hoja cualquiera: lo oculto a mano, el esquema plegado y lo que
   *  esconde el filtro que ve esta persona. */
  const ocultasDe = (s: SheetData): Record<'filas' | 'cols', { has: (i: number) => boolean }> => {
    const { filas, cols } = plegadasDe(s);
    return {
      filas: { has: (r) => filas.has(r) || isSpanHidden(s.hiddenRows, r) },
      cols: { has: (c) => cols.has(c) || isSpanHidden(s.hiddenCols, c) },
    };
  };

  /** Lo que esconden el esquema plegado y el filtro que ve esta persona. */
  const plegadasDe = (s: SheetData): Record<'filas' | 'cols', Set<number>> => {
    const totales = new Set(
      compileTables(s.tables ?? []).flatMap((ct) => (ct.totals ? [ct.rect.r2] : [])),
    );
    const af = s.autofilter && withView(s.autofilter, vistas.activeOf(s.name));
    const filas = filteredRows(af, stateRef.current.engine, s, totales);
    for (const r of hiddenUnits(s.rowGroups ?? [])) filas.add(r);
    return { filas, cols: hiddenUnits(s.colGroups ?? []) };
  };

  /** `despues` con lo que flota sobre ella puesto en la celda que tenía debajo en `antes`: `d`
   *  es lo que se ha insertado o borrado; sin él, han cambiado las medidas o lo oculto. */
  const seguirObjetos = (antes: SheetData, despues: SheetData, d?: Desplazamiento): SheetData => {
    if (!antes.charts && !antes.slicers && !antes.figures) return despues;
    const plegadas = plegadasDe(antes);
    // La unidad de antes que ahora es la `i`; -1 si acaba de entrar.
    const vieja = (i: number): number => {
      if (!d || i < d.desde) return i;
      return i < d.desde + d.cantidad ? -1 : i - d.cantidad;
    };
    const eje = (s: SheetData, col: boolean, era: (i: number) => number): EjeHoja => {
      const ocultas = col ? s.hiddenCols : s.hiddenRows;
      const plegada = col ? plegadas.cols : plegadas.filas;
      return {
        origen:
          canalon(maxOutlineLevel((col ? antes.rowGroups : antes.colGroups) ?? [])) +
          (antes.hideHeadings ? 0 : col ? HEAD_W : CELL_H),
        mide: (i) => {
          if (isSpanHidden(ocultas, i) || plegada.has(era(i))) return 0;
          return col
            ? medidaDe(s.colWidths, i, CELL_W)
            : medidaDe(s.rowHeights, i, CELL_H, ALTO_MAX);
        },
      };
    };
    let s = despues;
    for (const col of d ? [d.eje === 'columna'] : [true, false]) {
      const [a, b] = [eje(antes, col, (i) => i), eje(despues, col, vieja)];
      s = objetosTras(s, col ? 'x' : 'y', (p) => posicionTras(p, a, b, d));
    }
    return s;
  };

  /** Un cambio de medidas, o de lo oculto, en la hoja activa se lleva sus objetos con él. */
  const conObjetosEnSuCelda = (prev: SheetModel, next: SheetModel): SheetModel => {
    const [a, b] = [prev.sheets[prev.active], next.sheets[prev.active]];
    if (!a || !b || a.id !== b.id) return next;
    const igual = (campos: readonly (keyof SheetData)[]): boolean =>
      campos.every((k) => a[k] === b[k]);
    if (igual(['colWidths', 'rowHeights', 'hiddenCols', 'hiddenRows'])) return next;
    if (!igual(['charts', 'slicers', 'figures'])) return next; // ya los coloca quien los cambia
    const s = seguirObjetos(a, b);
    return { ...next, sheets: next.sheets.map((x) => (x === b ? s : x)) };
  };

  /** Pinta con la brocha lo elegido y la suelta: vale para una vez, como en Docus. */
  const aplicarBrocha = (): void => {
    const cur = stateRef.current;
    const s = cur.model.sheets[cur.model.active];
    setBrocha(null);
    if (!s || !cur.brocha) return;
    if (comandoVetadoPorProteccion(s.protect, 'formatPainter')) {
      notifyProtected(refOf(cur.sel));
      return;
    }
    const uso = cur.engine.usedRange(s.name);
    const { hoja, rect: pintado } = pintarFormato(
      s,
      cur.brocha,
      sinCola(rectSel(cur), uso.maxCol, uso.maxRow),
      (r) => cur.ocultas.has(r),
      (c) => cur.colsOcultas.has(c),
    );
    ponHojaActiva(hoja);
    elegir(pintado);
  };

  const elegir = (rc: Rect): void => {
    setSel({ c: rc.c1, r: rc.r1 });
    setExt(rc.c1 === rc.c2 && rc.r1 === rc.r2 ? null : { c: rc.c2, r: rc.r2 });
  };

  /** Pega del portapapeles como pide la orden (el cuadro «Pegado especial»). */
  const pegarComo = async (o: OrdenPegado): Promise<void> => {
    let payload: ClipPayload | null = null;
    try {
      payload = await readClipboard();
    } catch {
      payload = null;
    }
    if (!payload) {
      avisar('sheet.msg.pasteFailed', t('sheet.msg.clipboardEmpty'));
      return;
    }
    const cur = stateRef.current;
    const s = cur.model.sheets[cur.model.active];
    if (!s) return;
    const a = rectSel(cur);
    const { celdas: copiado } = payload.kind === 'sytue' ? payload.bloque : payload.pegado;
    const ancla = { c: a.c1, r: a.r1 };
    const res = pegarEspecial(
      s,
      copiado,
      payload.kind === 'sytue' ? { c: payload.bloque.c0, r: payload.bloque.filas[0]! } : ancla,
      ancla,
      o,
      (c, r) => cur.engine.getValue(s.name, A1(c, r)),
      (r) => cur.ocultas.has(r),
    );
    if ('error' in res) {
      if (res.error === 'merged') avisar('sheet.msg.pasteFailed', t('sheet.msg.mergedCells'));
      return;
    }
    if (rangeLocked(res.rect)) {
      notifyProtected(refOf(ancla));
      return;
    }
    ponHojaActiva(res.hoja);
    elegir(res.rect);
    if (res.saltadas > 0) {
      notify({ tone: 'info', title: t('sheet.paste.skipped', { n: res.saltadas }) });
    }
    gridRef.current?.focus();
  };

  /** Las celdas de «Ir a especial», al día. */
  const especiales = (p: { clase: ClaseEspecial; rect: Rect }): Pos[] => {
    const cur = stateRef.current;
    const s = cur.model.sheets[cur.model.active];
    if (!s) return [];
    const deClase: Partial<Record<ClaseEspecial, () => string[]>> = {
      note: () => [...marcasDeComentarios(cur.model, cur.model.active, ctx.comments).keys()],
      cond: () => (s.condFormats ?? []).map((x) => x.range),
      validation: () => (s.validations ?? []).map((x) => x.range),
    };
    const validas = p.clase === 'invalid' ? compileValidations(s.validations ?? []) : [];
    return celdasEspeciales(s.cells, p.rect, p.clase, {
      activa: cur.sel,
      zonas: (deClase[p.clase]?.() ?? []).flatMap((x) => parseRangeRef(x) ?? []),
      noValida: (c, r) => {
        const raw = s.cells[A1(c, r)] ?? '';
        return (
          validationAt(validas, c, r) !== null &&
          !isFormula(raw) &&
          noCumple(validacionEn(c, r), raw)
        );
      },
      esError: (c, r) => cur.engine.getValue(s.name, A1(c, r)) instanceof FormulaError,
      saltar: (c, r) => {
        const ref = A1(c, r);
        const f = fusionEn(cur.fusiones, c, r);
        return (
          cur.ocultas.has(r) ||
          cur.colsOcultas.has(c) ||
          !canSelectAt({ c, r }) ||
          // Lo que tapa una combinada no se ve: solo cuenta su ancla.
          (!!f && (f.c1 !== c || f.r1 !== r)) ||
          (isFormulaHidden(!!s.protect, s.styles?.[ref]) && isFormula(s.cells[ref] ?? ''))
        );
      },
    });
  };

  /** A la siguiente o la anterior de «Ir a especial», contando desde donde se está ahora. */
  const irEspecial = (dir: 1 | -1): void => {
    const cur = stateRef.current;
    const nombre = cur.model.sheets[cur.model.active]?.name;
    if (!especial || especial.hoja !== nombre) return setEspecial(null);
    const celdas = especiales(especial);
    const i = vecinaEspecial(celdas, cur.sel, dir);
    if (i < 0) return setEspecial(null);
    setEspecial({ ...especial, i, n: celdas.length });
    select(celdas[i]!, false);
    revelarRef.current = true;
  };

  /** Lo que lee una fórmula de otra hoja, con las tablas del libro resueltas desde su celda. */
  const tablasDesde =
    (hoja: number, c: number, r: number): StructuredResolver =>
    (x) => {
      const nombre = stateRef.current.model.sheets[hoja]?.name ?? '';
      const rr = resolveStructuredRef(book, x, { sheet: nombre, col: c, row: r });
      return !rr || rr instanceof FormulaError
        ? null
        : { sheet: rr.sheet, rect: { c1: rr.c1, r1: rr.r1, c2: rr.c2, r2: rr.r2 } };
    };

  const rastrear = (tipo: Rastro['tipo']): void => {
    const cur = stateRef.current;
    const m = cur.model;
    const s = m.sheets[m.active];
    if (!s) return;
    const raw = rawText(s.cells[refOf(cur.sel)] ?? '');
    const oculta = (h: number, ref: string): boolean =>
      isFormulaHidden(!!m.sheets[h]?.protect, m.sheets[h]?.styles?.[ref]);
    let rastro: Rastro;
    if (tipo === 'dep') rastro = dependientes(m.sheets, cur.sel, libroIrA(m), oculta, tablasDesde);
    else {
      // De una fórmula oculta no se dice nada que no diga ya la barra: como si no la hubiera.
      const formula = raw.startsWith('=') && !oculta(m.active, refOf(cur.sel)) ? raw : '';
      const tablas = tablasDesde(m.active, cur.sel.c, cur.sel.r);
      rastro = precedentes(formula, cur.sel, libroIrA(m), tablas);
    }
    const aqui = rastro.aqui.length;
    if (aqui + rastro.fuera === 0) {
      setRastreo(null);
      avisar(tipo === 'prec' ? 'sheet.trace.noPrecedents' : 'sheet.trace.noDependents');
      return;
    }
    setRastreo({ rastro, model: m });
    // Las flechas solo las ve quien mira, y las de otras hojas no las ve nadie.
    notify({
      tone: 'info',
      title: t(tipo === 'prec' ? 'sheet.trace.precedents' : 'sheet.trace.dependents'),
      description: t('sheet.trace.count', { n: aqui, m: rastro.fuera }),
    });
  };

  /** Los pasos de la fórmula de una celda de cualquier hoja; null si no tiene, no hay nada que
   *  calcular o está oculta por la protección. */
  const marcoDeEvaluacion = (hoja: string, c: number, r: number): MarcoEvaluacion | null => {
    const { model: m, engine } = stateRef.current;
    const x = m.sheets.find((y) => y.name.toLowerCase() === hoja.toLowerCase());
    const ref = refOf({ c, r });
    const raw = rawText(x?.cells[ref] ?? '');
    if (!x || !raw.startsWith('=') || isFormulaHidden(!!x.protect, x.styles?.[ref])) return null;
    const pasos = pasosDeFormula(engine, x.name, raw, c, r);
    return pasos.length > 0 ? { hoja: x.name, ref, pasos } : null;
  };

  /**
   * «Análisis rápido» de lo elegido (con una celda sola, de todos los datos de la hoja): sin
   * orden abre el cuadro y con ella escribe los totales, pone los minigráficos o quita las
   * reglas de formato condicional que son solo de esas celdas.
   */
  const analizar = (orden: unknown): void => {
    const cur = stateRef.current;
    const m = cur.model;
    const s = m.sheets[m.active];
    if (!s) return;
    const uso = cur.engine.usedRange(s.name);
    const usado = rectUsado(s.cells);
    const elegido = sinCola(rectSel(cur), uso.maxCol, uso.maxRow);
    const una = elegido.c1 === elegido.c2 && elegido.r1 === elegido.r2;
    const rc = una ? usado : elegido;
    const fallo = (clave: DocsKey): void => avisar('sheet.quick', t(clave));
    if (!rc) return fallo('sheet.msg.noData');
    const valor = (c: number, r: number): CellValue => cur.engine.getValue(s.name, A1(c, r));
    const hoja = {
      esNumero: (c: number, r: number) => typeof valor(c, r) === 'number',
      vacia: (c: number, r: number) => (s.cells[A1(c, r)] ?? '') === '',
    };
    const dentro = (r: CondRule): boolean => {
      const x = parseRangeRef(r.range);
      return !!x && x.c1 >= rc.c1 && x.c2 <= rc.c2 && x.r1 >= rc.r1 && x.r2 <= rc.r2;
    };
    const reglas = s.condFormats ?? [];
    if (orden === undefined) {
      const cuerpo = cuerpoDeNumeros(rc, hoja);
      const campo = campoDeDinamica(rc, hoja);
      const rango = (r: Rect): string => `${A1(r.c1, r.r1)}:${A1(r.c2, r.r2)}`;
      elegir(rc);
      setDialogo({
        cmd: 'quickanalysis',
        rango: rango(rc),
        numeros: cuerpo !== null,
        cabecera: cuerpo ? cuerpo.r1 > rc.r1 : pareceCabecera(rc, valor),
        conReglas: reglas.some(dentro),
        dinamica:
          cuerpo && campo !== null
            ? JSON.stringify({
                source: rango({ ...rc, c2: cuerpo.c2, r2: cuerpo.r2 }),
                anchor: A1(rc.c2 + 2, rc.r1),
                rows: [{ field: 0 }],
                cols: [],
                values: [{ field: campo, fn: 'sum' }],
              })
            : null,
      });
      return;
    }
    const o = saneaAnalisis(orden);
    if (!o) return;
    if ('clear' in o) {
      const quedan = reglas.filter((r) => !dentro(r));
      if (quedan.length < reglas.length) applySheet({ condFormats: quedan });
      return;
    }
    const topes = { cols: MAX_COLS, filas: MAX_ROWS };
    const plan =
      'spark' in o
        ? planDeMinigraficos(rc, hoja, topes)
        : planDeTotales(rc, o.total, o.side, hoja, topes);
    if (typeof plan === 'string') {
      return fallo(
        plan === 'empty'
          ? 'sheet.msg.noData'
          : plan === 'room'
            ? 'sheet.msg.noRoom'
            : 'sheet.quick.busy',
      );
    }
    if ('spark' in o) {
      if (!Array.isArray(plan)) return;
      const nuevos = plan.flatMap((x) => sanitizeSparkline({ ...x, type: o.spark }) ?? []);
      const suyas = new Set(nuevos.map((x) => x.cell));
      const quedan = (s.sparklines ?? []).filter((x) => !suyas.has(x.cell));
      applySheet({ sparklines: [...quedan, ...nuevos] });
      return;
    }
    if (Array.isArray(plan)) return;
    const cells = { ...s.cells };
    const formats = { ...s.formats };
    const poner = (ref: string, texto: string): void => {
      const partes = parseCell(s.cells[ref] ?? '');
      partes.inner = escapeHtml(texto);
      cells[ref] = renderCellHtml(partes);
    };
    const refs = plan.formulas.map(({ c, r, formula }) => {
      const ref = A1(c, r);
      poner(ref, formula);
      // El total de unos importes se lee como importe: el formato de la celda de al lado.
      const suyo = s.formats?.[o.side === 'below' ? A1(c, r - 1) : A1(c - 1, r)];
      if (o.total === 'PCT') formats[ref] = { id: 'percent', decimals: 2 };
      else if (o.total !== 'COUNT' && suyo && !formats[ref]) formats[ref] = suyo;
      return ref;
    });
    if (plan.rotulo) {
      const ref = A1(plan.rotulo.c, plan.rotulo.r);
      poner(ref, t(ROTULO_TOTAL[o.total]));
      refs.push(ref);
    }
    anotarCambio(cells, s.cells, refs);
    applySheet({ cells, formats });
  };

  /** Consolidar en la celda activa lo que diga la orden; sin ella, abre el cuadro. */
  const consolidarEn = (orden: unknown): void => {
    const { model: m, engine, sel: en } = stateRef.current;
    const s = m.sheets[m.active];
    if (!s) return;
    if (orden === undefined) {
      const otras = m.sheets.flatMap((x, i) => {
        const u = i === m.active || x.hidden ? null : rectUsado(x.cells);
        return u ? [sheetPrefix(x.name) + `${A1(u.c1, u.r1)}:${A1(u.c2, u.r2)}`] : [];
      });
      setDialogo({
        cmd: 'consolidate',
        activa: s.name,
        hojas: m.sheets.map((x) => x.name),
        rangos: otras.length <= 12 ? otras : [],
        en: refOf(en),
      });
      return;
    }
    const mal = (clave: DocsKey): void => avisar('sheet.consolidate', t(clave));
    const o = saneaConsolidar(orden);
    if (!o) return;
    const hojas = m.sheets.map((x) => x.name);
    const rangos: RangoDeHoja[] = [];
    for (const texto of o.ranges) {
      const x = rangoDeHoja(texto, s.name, hojas);
      if (!x) return mal('sheet.consolidate.bad');
      // Una columna entera llega hasta donde hay datos.
      const u = engine.usedRange(x.hoja);
      const cabe = { ...x, c2: Math.min(x.c2, u.maxCol), r2: Math.min(x.r2, u.maxRow) };
      if (cabe.c2 >= cabe.c1 && cabe.r2 >= cabe.r1) rangos.push(cabe);
    }
    const leer = (hoja: string, c: number, r: number): CellValue => engine.getValue(hoja, A1(c, r));
    const tabla = consolidar(o, rangos, s.name, leer);
    if (!tabla) return mal('sheet.msg.noRoom');
    if (!tabla.some((f) => f.some((x) => x.texto !== ''))) return mal('sheet.consolidate.empty');
    const res = ponerConsolidado(
      s,
      tabla,
      en,
      (de) => m.sheets.find((x) => x.name === de.hoja)?.formats?.[A1(de.c, de.r)],
      o.link ? null : (f) => engine.evaluateMatrix(s.name, f, en.c, en.r)[0]?.[0] ?? '',
    );
    if ('error' in res)
      return mal(res.error === 'room' ? 'sheet.msg.noRoom' : 'sheet.msg.mergedCells');
    const { rect: d } = res;
    if (
      rangos.some(
        (x) => x.hoja === s.name && x.c1 <= d.c2 && x.c2 >= d.c1 && x.r1 <= d.r2 && x.r2 >= d.r1,
      )
    )
      return mal('sheet.consolidate.overlap');
    ponHojaActiva(res.hoja);
    elegir(d);
  };

  /** La hoja de previsión que diga la orden; sin ella, abre el cuadro con las columnas de la
   *  zona de datos que parecen las fechas y los valores. */
  const prever = (orden: unknown): void => {
    const cur = stateRef.current;
    const { model: m, engine } = cur;
    const s = m.sheets[m.active];
    if (!s) return;
    if (orden === undefined) {
      const zona = zonaElegida(s);
      const cols = columnasDePrevision(zona, (c, r) => engine.getValue(s.name, A1(c, r)));
      const [time, values] = (cols ?? []).map((c) => `${A1(c, zona.r1)}:${A1(c, zona.r2)}`);
      setDialogo({
        cmd: 'forecast',
        time: time ?? '',
        values: values ?? '',
        leer: (o) => {
          const x = leerPrevision(m, engine, o);
          return typeof x === 'string' ? x : x.serie;
        },
      });
      return;
    }
    const o = saneaPrevision(orden);
    if (!o) return;
    const hoja = hojaPrevision(m, engine, o, {
      time: t('sheet.forecast.col.time'),
      value: t('sheet.forecast.col.value'),
      forecast: t('sheet.forecast.col.forecast'),
      low: t('sheet.forecast.col.low'),
      high: t('sheet.forecast.col.high'),
      stat: t('sheet.forecast.col.stat'),
    });
    if (typeof hoja === 'string') {
      const que: Record<FalloPrevision, DocsKey> = {
        range: 'sheet.consolidate.bad',
        time: 'sheet.forecast.badTime',
        values: 'sheet.forecast.badValues',
        season: 'sheet.forecast.badSeason',
      };
      const leida = leerPrevision(m, engine, { ...o, season: 0 });
      const n = typeof leida === 'string' ? 0 : maxEstacion(leida.serie);
      avisar('sheet.forecast', t(que[hoja], { n }));
      return;
    }
    if (guardStructure()) anadirHoja(hoja, (n) => t('sheet.forecast.sheet', { n }));
  };

  /** La zona sobre la que actúa una herramienta: lo elegido, sin pasar de lo usado, o los datos
   *  que rodean a la celda. */
  const zonaElegida = (s: SheetData): Rect => {
    const cur = stateRef.current;
    if (!cur.ext)
      return zonaDeDatos((c, r) => (s.cells[A1(c, r)] ?? '') !== '', cur.sel.c, cur.sel.r);
    const [usado, sel] = [rectUsado(s.cells), rectSel(cur)];
    return { ...sel, c2: Math.min(sel.c2, usado?.c2 ?? -1), r2: Math.min(sel.r2, usado?.r2 ?? -1) };
  };

  /** Los nombres que dan los rótulos de la selección; sin orden, abre el cuadro. */
  const nombrarSeleccion = (orden: unknown): void => {
    const { model: m, engine } = stateRef.current;
    const s = m.sheets[m.active];
    if (!s) return;
    const zona = zonaElegida(s);
    const valor = (c: number, r: number): CellValue => engine.getValue(s.name, A1(c, r));
    if (orden === undefined) {
      const esTexto = (c: number, r: number): boolean | null => {
        const v = valor(c, r);
        return v === '' ? null : typeof v === 'string';
      };
      setDialogo({
        cmd: 'namesfrom',
        rango: `${A1(zona.c1, zona.r1)}:${A1(Math.max(zona.c1, zona.c2), Math.max(zona.r1, zona.r2))}`,
        lados: ladosPropuestos(zona, esTexto),
      });
      return;
    }
    const lado = (k: string): boolean => (orden as Record<string, unknown> | null)?.[k] === true;
    const res = crearNombres(
      m,
      nombresDesde(
        zona,
        { top: lado('top'), left: lado('left'), bottom: lado('bottom'), right: lado('right') },
        (c, r) => verCelda(valor(c, r), s.formats?.[A1(c, r)]),
      ),
      s.name,
    );
    if (res.hechos === 0 && res.ocupados.length === 0) {
      avisar('names.fromSel', t('names.fromSel.none'));
      return;
    }
    if (res.hechos > 0) apply(res.model);
    const nombres = `${res.ocupados.slice(0, 5).join(', ')}${res.ocupados.length > 5 ? '…' : ''}`;
    notify({
      tone: res.ocupados.length > 0 ? 'warning' : 'info',
      title: t('names.fromSel.done', { n: res.hechos }),
      ...(nombres !== '' && { description: t('names.fromSel.taken', { names: nombres }) }),
    });
  };

  /** El filtro avanzado que diga la orden; sin ella, abre el cuadro. */
  const filtrarAvanzado = (orden: unknown): void => {
    const { model: m, engine } = stateRef.current;
    const s = m.sheets[m.active];
    if (!s) return;
    const hojas = m.sheets.map((x) => x.name);
    if (orden === undefined) {
      const z = zonaElegida(s);
      const range = z.r2 > z.r1 ? `${A1(z.c1, z.r1)}:${A1(z.c2, z.r2)}` : '';
      setDialogo({ cmd: 'advfilter', activa: s.name, hojas, range });
      return;
    }
    const o = saneaFiltroAvanzado(orden);
    if (!o) return;
    const mal = (clave: DocsKey, vars?: Record<string, string>): void =>
      avisar('sheet.advFilter', t(clave, vars));
    // Una columna entera llega hasta donde hay datos.
    const leer = (texto: string): RangoDeHoja | null => {
      const x = rangoDeHoja(texto, s.name, hojas);
      if (!x) return null;
      const u = engine.usedRange(x.hoja);
      const cabe = { ...x, c2: Math.min(x.c2, u.maxCol), r2: Math.min(x.r2, u.maxRow) };
      return cabe.c2 >= cabe.c1 && cabe.r2 >= cabe.r1 ? cabe : null;
    };
    const datos = leer(o.range);
    const crit = o.criteria ? leer(o.criteria) : null;
    const en = o.copyTo ? rangoDeHoja(o.copyTo, s.name, hojas) : null;
    if (!datos || (o.criteria && !crit) || (o.copyTo && !en)) return mal('sheet.consolidate.bad');
    if (!en && datos.hoja !== s.name) return mal('sheet.advFilter.otherSheet');
    const hoja = (nombre: string): SheetData => m.sheets.find((x) => x.name === nombre)!;
    const campos = encabezados(engine, datos);
    let cols: number[] | { campo: string } = campos.map((_, i) => i);
    // Con más de una celda, o con algo escrito, el destino dice qué columnas se quieren.
    if (en) {
      const ancho = en.c2 > en.c1 ? en.c2 : MAX_COLS - 1;
      const puestos = encabezados(engine, {
        ...en,
        c2: Math.min(ancho, Math.max(en.c1, engine.usedRange(en.hoja).maxCol)),
        r2: en.r1,
      });
      cols = columnasQueSeCopian(campos, puestos);
    }
    if ('campo' in cols) return mal('sheet.advFilter.badField', { name: cols.campo });
    const formulas = crit ? hoja(crit.hoja).cells : {};
    const filas = filasQueValen(
      engine,
      datos,
      crit,
      (c, r) => {
        const x = rawText(formulas[A1(c, r)] ?? '');
        return x.startsWith('=') ? x : '';
      },
      o.unique ? cols : null,
    );
    if ('campo' in filas) return mal('sheet.advFilter.badField', { name: filas.campo });
    if (en) {
      const destino = hoja(en.hoja);
      const at = { c: en.c1, r: en.r1 };
      const res = ponerFiltrado(destino, hoja(datos.hoja), datos, filas, cols, at, (c, r) =>
        engine.getValue(datos.hoja, A1(c, r)),
      );
      if ('error' in res)
        return mal(res.error === 'room' ? 'sheet.msg.noRoom' : 'sheet.msg.mergedCells');
      const d = res.rect;
      const pisa = (x: RangoDeHoja | null): boolean =>
        x?.hoja === en.hoja && x.c1 <= d.c2 && x.c2 >= d.c1 && x.r1 <= d.r2 && x.r2 >= d.r1;
      if (pisa(datos) || pisa(crit)) return mal('sheet.consolidate.overlap');
      if (destino.protect) return notifyProtected(refOf(at));
      apply({ ...m, sheets: m.sheets.map((x) => (x === destino ? res.hoja : x)) });
      if (destino === s) elegir({ ...d, r2: d.r1 + filas.length });
    } else {
      const valen = new Set(filas);
      let ocultas = showSpan(s.hiddenRows ?? [], datos.r1, datos.r2);
      for (let r = datos.r1 + 1; r <= datos.r2; r++) {
        if (valen.has(r)) continue;
        const desde = r;
        while (r < datos.r2 && !valen.has(r + 1)) r++;
        ocultas = hideSpan(ocultas, desde, r, MAX_ROWS) ?? ocultas;
      }
      const { hiddenRows: _antes, ...resto } = s;
      ponHojaActiva(ocultas.length > 0 ? { ...resto, hiddenRows: ocultas } : resto);
    }
    notify({
      tone: 'info',
      title: t('sheet.advFilter.done', { n: filas.length, total: datos.r2 - datos.r1 }),
    });
  };

  /** Lo que enseña la ventana de inspección, de todas las hojas. */
  const vigiladas = (): CeldaVigilada[] =>
    model.sheets.flatMap((s, hoja) =>
      (s.watches ?? []).flatMap((ref): CeldaVigilada[] => {
        const p = parseRangeRef(ref);
        if (!p) return [];
        const raw = rawText(s.cells[ref] ?? '');
        const oculta = isFormulaHidden(!!s.protect, s.styles?.[ref]);
        const suya = `${sheetPrefix(s.name)}$${numToCol(p.c1)}$${p.r1 + 1}`;
        return [
          {
            hoja,
            nombreHoja: s.name,
            ref,
            nombre: model.names?.find((n) => n.ref === suya)?.name ?? '',
            valor: verCelda(engine.getValue(s.name, ref), s.formats?.[ref]),
            formula: raw.startsWith('=') && !oculta ? raw : '',
            oculta: s.hidden === true,
          },
        ];
      }),
    );

  const vigilarSeleccion = (): void => {
    const cur = stateRef.current;
    const next = conVigiladas(cur.model, cur.model.active, rectSel(cur));
    if (!next) avisar('sheet.watch', t('sheet.watch.max', { n: MAX_VIGILADAS }));
    else if (next !== cur.model) apply(next);
  };

  /**
   * Las herramientas de la hoja: true si `cmd` es una de ellas. Las que tienen cuadro
   * (`DialogosHoja`) lo abren si llegan sin valor y actúan si lo traen.
   */
  const herramienta = (cmd: SheetCommand, value?: string): boolean => {
    const cur = stateRef.current;
    const m = cur.model;
    const s = m.sheets[m.active];
    if (!s) return false;
    const valor = (c: number, r: number): CellValue => cur.engine.getValue(s.name, A1(c, r));
    const uso = cur.engine.usedRange(s.name);
    const rc = sinCola(rectSel(cur), uso.maxCol, uso.maxRow);
    let orden: unknown = null;
    if (value?.startsWith('{')) {
      try {
        orden = JSON.parse(value);
      } catch {
        return true; // orden malformada: no se hace nada
      }
    }
    switch (cmd) {
      case 'formatPainter':
        setBrocha(cur.brocha ? null : formatoDe(s, rc));
        return true;
      case 'cellstyle':
        if (esEstiloCelda(value)) {
          ponHojaActiva(ponerEstiloDeCelda(s, rc, value, (r) => cur.ocultas.has(r)));
        }
        return true;
      case 'border': {
        const o = saneaBorde(orden);
        if (!o) return false; // los de siempre: 'all', 'outer', 'bottom', 'none'
        ponHojaActiva(ponerBordes(s, rc, o));
        return true;
      }
      case 'pastespecial': {
        const o = saneaPegado(orden);
        if (o) void pegarComo(o);
        else setDialogo({ cmd });
        return true;
      }
      case 'sortmulti': {
        // Lo elegido, sin las filas y columnas vacías de más allá de los datos.
        const suelta = !cur.ext;
        const usado = rectUsado(s.cells);
        const rango =
          usado && !suelta
            ? { ...rc, c2: Math.min(rc.c2, usado.c2), r2: Math.min(rc.r2, usado.r2) }
            : usado;
        if (!rango || rango.r2 <= rango.r1 || rango.c2 < rango.c1) {
          avisar('sheet.sortMulti', t('sheet.sort.nothing'));
          return true;
        }
        if (hayCombinadas(s, rango)) {
          avisar('sheet.sortMulti', t('sheet.msg.mergedCells'));
          return true;
        }
        if (value === undefined) {
          const { c1, c2, r1, r2 } = rango;
          // De izquierda a derecha, por las primeras filas.
          const filas = c2 > c1 ? Math.min(r2 - r1 + 1, MAX_FILAS_ORDEN) : 0;
          setDialogo({
            cmd,
            columnas: {
              desde: c1,
              lista: Array.from({ length: c2 - c1 + 1 }, (_, i) => ({
                letra: numToCol(c1 + i),
                titulo: formatCellValue(valor(c1 + i, r1)),
              })),
              elegida: clamp(cur.sel.c, c1, c2),
              cabecera: pareceCabecera(rango, valor),
            },
            filas: {
              desde: r1,
              lista: Array.from({ length: filas }, (_, i) => ({
                letra: String(r1 + i + 1),
                titulo: formatCellValue(valor(c1, r1 + i)),
              })),
              elegida: clamp(cur.sel.r, r1, r1 + Math.max(0, filas - 1)),
              cabecera: pareceCabecera({ c1: r1, c2: r2, r1: c1, r2: c2 }, (r, c) => valor(c, r)),
            },
            hay: (across, k, cabecera) => {
              const estilo = estiloVisto(s, cur.engine);
              const [de, a] = across ? [c1, c2] : [r1, r2];
              const n = a - de + (cabecera ? 0 : 1);
              return loQueHay(
                Array.from({ length: n }, (_, i) => {
                  const j = a - n + 1 + i;
                  const [c, r] = across ? [j, k] : [k, j];
                  return { v: valor(c, r), style: estilo(c, r) };
                }),
              );
            },
            listas: listasDelIdioma(documentLocale()),
          });
          return true;
        }
        const o = saneaOrden(orden, rango);
        if (!o) return true;
        const estilo = estiloVisto(s, cur.engine);
        if (o.across) {
          const plegadasCol = new Set(hiddenUnits(s.colGroups ?? []));
          const cols: number[] = [];
          for (let c = rango.c1 + (o.header ? 1 : 0); c <= rango.c2; c++) {
            if (!plegadasCol.has(c) && !isSpanHidden(s.hiddenCols, c)) cols.push(c);
          }
          const nuevas = filasOrdenadas(
            cols,
            o.keys,
            (r, c) => valor(c, r),
            (r, c) => estilo(c, r),
          );
          if (nuevas.some((c, i) => c !== cols[i])) {
            ponHojaActiva(moverColumnas(s, rango, nuevas, cols));
          }
          elegir(rango);
          return true;
        }
        // Lo oculto a mano no se mueve de su sitio; lo que esconde un filtro, sí: el filtro
        // va por valor y sigue ocultándolo donde caiga (como «Ordenar» de su desplegable).
        const plegadas = new Set(hiddenUnits(s.rowGroups ?? []));
        const filas: number[] = [];
        for (let r = rango.r1 + (o.header ? 1 : 0); r <= rango.r2; r++) {
          if (!plegadas.has(r) && !isSpanHidden(s.hiddenRows, r)) filas.push(r);
        }
        const nuevas = filasOrdenadas(filas, o.keys, valor, estilo);
        if (nuevas.some((r, i) => r !== filas[i])) {
          ponHojaActiva(moverFilas(s, rango, nuevas, filas));
        }
        elegir(rango);
        return true;
      }
      case 'series': {
        const suelta = !cur.ext;
        if (value === undefined) {
          const a = valor(rc.c1, rc.r1);
          const porFila = rc.r1 === rc.r2;
          const b = suelta ? '' : porFila ? valor(rc.c1 + 1, rc.r1) : valor(rc.c1, rc.r1 + 1);
          const fecha = typeof a === 'string' ? parseEsDate(a) : null;
          if (a === '' || typeof a === 'object') {
            avisar('sheet.series', t('sheet.series.noSeed'));
            return true;
          }
          const n = (v: CellValue): number | string | null =>
            typeof v === 'number'
              ? v
              : typeof v === 'string' && v !== ''
                ? (parseEsDate(v) ?? v)
                : null;
          setDialogo({
            cmd,
            sugerida: serieSugerida(
              n(a) ?? '',
              n(b),
              fecha !== null || s.formats?.[A1(rc.c1, rc.r1)]?.id === 'date',
            ),
            suelta,
          });
          return true;
        }
        const o = saneaSerie(orden);
        if (!o) return true;
        const res = rellenarSerie(
          s,
          rc,
          o,
          valor,
          listasDeSeries(),
          (r) => cur.ocultas.has(r),
          (c) => cur.colsOcultas.has(c),
        );
        if ('error' in res) {
          avisar(
            'sheet.series',
            t(
              res.error === 'merged'
                ? 'sheet.msg.mergedCells'
                : res.error === 'seed'
                  ? 'sheet.series.noSeed'
                  : 'sheet.series.stopNeeded',
            ),
          );
          return true;
        }
        ponHojaActiva(res.hoja);
        elegir(res.rect);
        return true;
      }
      case 'flashfill': {
        const res = rellenarRapido(
          s,
          cur.sel,
          rc.r1 < rc.r2 ? rc : null,
          valor,
          (c, r) => clipDisplay(s, cur.engine, c, r),
          (r) => cur.ocultas.has(r),
        );
        if ('error' in res) {
          avisar(
            'sheet.flashFill',
            t(res.error === 'merged' ? 'sheet.msg.mergedCells' : 'sheet.flashFill.none'),
          );
          return true;
        }
        ponHojaActiva(res.hoja);
        elegir(res.rect);
        notify({
          tone: 'info',
          title: t('sheet.flashFill'),
          description: t('sheet.flashFill.done', { n: res.n }),
        });
        return true;
      }
      case 'quickanalysis':
        analizar(value === undefined ? undefined : orden);
        return true;
      case 'consolidate':
        consolidarEn(value === undefined ? undefined : orden);
        return true;
      case 'advfilter':
        filtrarAvanzado(value === undefined ? undefined : orden);
        return true;
      case 'namesfrom':
        nombrarSeleccion(value === undefined ? undefined : orden);
        return true;
      case 'watch':
        setVigilando((x) => !x);
        return true;
      case 'forecast':
        prever(value === undefined ? undefined : orden);
        return true;
      case 'evalformula': {
        const marco = marcoDeEvaluacion(s.name, cur.sel.c, cur.sel.r);
        if (!marco) avisar('sheet.evaluate', t('sheet.evaluate.none'));
        else
          setDialogo({
            cmd,
            marco,
            entrar: (celda, desde) => marcoDeEvaluacion(celda.sheet ?? desde, celda.col, celda.row),
          });
        return true;
      }
      case 'colstats': {
        // Una columna, o el trozo de ella que se haya elegido; sin lo que esconde el filtro.
        const c = cur.sel.c;
        const trozo = cur.ext !== null && rc.c1 === rc.c2;
        const r1 = trozo ? rc.r1 : 0;
        const r2 = Math.min(trozo ? rc.r2 : MAX_ROWS, uso.maxRow);
        const conTitulo = pareceCabecera({ c1: c, c2: c, r1, r2 }, valor);
        const valores: CellValue[] = [];
        for (let r = r1 + (conTitulo ? 1 : 0); r <= r2; r++) {
          if (!cur.ocultas.has(r)) valores.push(valor(c, r));
        }
        setDialogo({
          cmd,
          letra: numToCol(c),
          titulo: conTitulo ? formatCellValue(valor(c, r1)) : '',
          datos: estadisticasDeColumna(valores),
          fmt: s.formats?.[A1(c, r1 + (conTitulo ? 1 : 0))],
        });
        return true;
      }
      case 'checkbox': {
        const tenia =
          validationAt(compileValidations(s.validations ?? []), cur.sel.c, cur.sel.r)?.type ===
          'checkbox';
        ponHojaActiva(conCasillas(s, rc, tenia));
        return true;
      }
      case 'hidesheet':
        cambiarVisibilidad(value === undefined ? m.active : Number(value), true);
        return true;
      case 'showsheet': {
        const hojas = m.sheets.flatMap((x, index) => (x.hidden ? [{ index, name: x.name }] : []));
        if (value !== undefined) cambiarVisibilidad(Number(value), false);
        else if (hojas.length === 1) cambiarVisibilidad(hojas[0]!.index, false);
        else if (hojas.length > 1 && guardStructure()) setDialogo({ cmd, hojas });
        return true;
      }
      case 'traceprec':
        rastrear('prec');
        return true;
      case 'tracedep':
        rastrear('dep');
        return true;
      case 'traceclear':
        setRastreo(null);
        return true;
      case 'gotospecial': {
        if (!esClaseEspecial(value)) {
          setDialogo({ cmd });
          return true;
        }
        if (value === 'last') {
          const pos = ultimaCelda(s, {
            col: (c) => cur.colsOcultas.has(c),
            fila: (r) => cur.ocultas.has(r),
          });
          setEspecial(null);
          if (canSelectAt(pos)) {
            select(pos, false);
            revelarRef.current = true;
            gridRef.current?.focus();
          } else avisar('sheet.goToSpecial', t('sheet.special.none'));
          return true;
        }
        // Dentro de lo elegido o, con una celda suelta, en todo lo usado.
        const donde = cur.ext ? rc : rectUsado(s.cells);
        const celdas = donde ? especiales({ clase: value, rect: donde }) : [];
        if (!donde || !celdas[0]) {
          setEspecial(null);
          avisar('sheet.goToSpecial', t('sheet.special.none'));
          return true;
        }
        setEspecial({ clase: value, hoja: s.name, rect: donde, i: 0, n: celdas.length });
        select(celdas[0], false);
        revelarRef.current = true;
        gridRef.current?.focus();
        return true;
      }
      case 'showformulas':
      case 'crosshair':
      case 'breakview': {
        const v = cur.vistaHoja;
        const clave = (
          { showformulas: 'formulas', crosshair: 'cruz', breakview: 'saltos' } as const
        )[cmd];
        const nueva = { ...v, [clave]: !v[clave] };
        setVistaHoja(nueva);
        guardarVistaHoja(nueva);
        return true;
      }
      case 'pagesetup':
        if (value === undefined) {
          const seleccion = seleccionComoArea(rc, nRows, nCols);
          setDialogo({ cmd, antes: s.print ?? {}, seleccion });
        } else {
          ponHojaActiva(conImpresion(s, sanearImpresion(orden)));
        }
        return true;
      case 'headerfooter':
        if (value === undefined) setDialogo({ cmd, antes: s.print?.headerFooter });
        else {
          ponHojaActiva(conImpresion(s, sanearImpresion({ ...s.print, headerFooter: orden })));
        }
        return true;
      case 'rowbreak':
      case 'colbreak': {
        const filas = cmd === 'rowbreak';
        const n = (filas ? cur.sel.r : cur.sel.c) + 1;
        if (n > 1) ponHojaActiva(conImpresion(s, conSalto(s.print, filas, n)));
        return true;
      }
      case 'clearbreaks': {
        const { rowBreaks: _f, colBreaks: _c, ...resto } = s.print ?? {};
        ponHojaActiva(conImpresion(s, sanearImpresion(resto)));
        return true;
      }
      case 'print':
        void cur.ctx.print();
        return true;
      case 'printselection':
        void cur.ctx.print({
          selection: { sheet: cur.model.active, range: seleccionComoArea(rc, nRows, nCols) },
        });
        return true;
      case 'gridlines':
      case 'headings': {
        const clave = cmd === 'gridlines' ? 'hideGrid' : 'hideHeadings';
        const next: SheetData = { ...s };
        if (s[clave]) delete next[clave];
        else next[clave] = true;
        ponHojaActiva(next);
        return true;
      }
      default:
        return false;
    }
  };

  /** Backstop de la protección de LIBRO: veta las mutaciones de ESTRUCTURA
   *  (añadir/borrar/renombrar/duplicar/reordenar hojas) y avisa. Los botones
   *  también se deshabilitan, pero renombrar (doble clic) y reordenar (arrastrar)
   *  no tienen botón, así que el veto vive aquí. Cambiar de hoja NO pasa por aquí. */
  const guardStructure = (): boolean => {
    if (canEditStructure(model.protect)) return true;
    notify({
      tone: 'warning',
      title: t('sheet.msg.protectedBook'),
      description: t('sheet.msg.unprotectToEdit'),
    });
    return false;
  };

  /** Los registros que resume esa celda de una tabla dinámica, en una hoja nueva. false si no
   *  resume ninguno. Con la hoja o el libro protegidos no se crea nada. */
  const verDetalle = (pos: Pos): boolean => {
    const { model: m, engine } = stateRef.current;
    const s = m.sheets[m.active];
    if (ctx.soloLectura || !s?.pivots || comandoVetadoPorProteccion(s.protect, 'pivotdetail'))
      return false;
    const hoja = pivotDetailSheet(m, engine, m.active, pos.c, pos.r, pivotLabels(t));
    if (!hoja) return false;
    if (guardStructure()) anadirHoja(hoja, (n) => t('pivot.detail.sheet', { n }));
    return true;
  };

  /** Pone al final una hoja ya hecha, con el primer nombre libre, y pasa a ella. */
  const anadirHoja = (
    hoja: Omit<SheetData, 'id' | 'name'>,
    nombre: (n: number) => string,
  ): void => {
    const { model: m } = stateRef.current;
    const name = nombreLibreDeHoja(
      m.sheets.map((x) => x.name),
      nombre,
      1,
    );
    apply({
      ...m,
      active: m.sheets.length,
      sheets: [...m.sheets, { id: nuevoIdHoja(), name, ...hoja }],
    });
    setSel({ c: 0, r: 0 });
    setExt(null);
    setFilterCol(null);
  };

  // El registro global se instala una sola vez, pero cada invocación debe usar
  // las operaciones de la renderización más reciente.
  const commandActionsRef = useUltimo({
    startEdit,
    ponEdicion,
    apply,
    applyCells,
    applySheet,
    applyStructural,
    doClipboard,
    endFx,
    notify,
    notifyProtected,
    notifyPivotFailed,
    runTableCommand,
    medidasPedidas,
    ponHojaActiva,
    conAltoDeTexto,
    herramienta,
    ponerImagen,
    ponerForma,
    verDetalle,
    dividirPorLaCelda,
  });

  useEffect(() => {
    const run = (cmd: SheetCommand, value?: string): void => {
      const {
        startEdit,
        ponEdicion,
        apply,
        applyCells,
        applySheet,
        applyStructural,
        doClipboard,
        endFx,
        notify,
        notifyProtected,
        notifyPivotFailed,
        runTableCommand,
        medidasPedidas,
        ponHojaActiva,
        conAltoDeTexto,
        herramienta,
        ponerImagen,
        ponerForma,
        verDetalle,
        dividirPorLaCelda,
      } = commandActionsRef.current;
      const cur = stateRef.current;
      // Con el caret dentro de la celda, negrita/cursiva son formato en línea (§3 vía exec).
      if ((cmd === 'bold' || cmd === 'italic') && cur.editing) {
        cur.ctx.exec(cmd);
        return;
      }
      const s = cur.model.sheets[cur.model.active];
      if (!s) return;
      // La letra que pide la orden: con algo elegido dentro de la celda va solo a eso.
      const letra = letraDeLaOrden(cmd, value);
      const abierta = cur.editing ? document.activeElement : null;
      if (letra && abierta instanceof HTMLElement && abierta.dataset['ref']) {
        const trozo = trozoElegido(abierta);
        if (trozo) {
          conDeshacer(abierta, () => {
            abierta.innerHTML = conLetraEnTrozo(abierta.innerHTML, trozo, letra);
            elegirTrozo(abierta, trozo);
          });
          return;
        }
      }

      /* --- Protección de hoja: proteger/desproteger + VETO de ediciones de celda --- */
      if (cmd === 'protect') {
        let req: Record<string, unknown> = {};
        try {
          req = JSON.parse(value ?? '{}') as Record<string, unknown>;
        } catch {
          return;
        }
        const m = cur.model;
        // La contraseña NO entra en el modelo: va al servidor aparte (state/proteccion.ts),
        // que guarda solo su hash y es quien decide quién puede quitar la protección.
        const clave = typeof req['password'] === 'string' ? req['password'] : '';
        const prot = sanitizeProtection(req) ?? {};
        if (clave !== '') {
          prot.hasPassword = true;
          presentarNueva(ambitoHoja(s.name), clave);
        }
        const next: SheetData = { ...s, protect: prot };
        apply({ ...m, sheets: m.sheets.map((x, i) => (i === m.active ? next : x)) });
        ponEdicion(null); // cierra cualquier edición en curso
        endFx();
        return;
      }
      if (cmd === 'unprotect') {
        if (!s.protect) return;
        // Sin contraseña, solo el propietario la quita; con ella, quien la sepa. Lo decide
        // el servidor (esto solo ahorra el viaje): la contraseña viaja con el guardado.
        if (!s.protect.hasPassword && !esPropietario()) {
          notify({
            tone: 'warning',
            title: t('sheet.msg.protectedSheet'),
            description: t('sheet.msg.protectionDenied'),
          });
          return;
        }
        presentarClave(value ?? '');
        const m = cur.model;
        const next: SheetData = { ...s };
        delete next.protect;
        apply({ ...m, sheets: m.sheets.map((x, i) => (i === m.active ? next : x)) });
        return;
      }

      /* --- Protección de ESTRUCTURA del libro: proteger/desproteger (el VETO de
       *     añadir/borrar/renombrar/reordenar hojas vive en los mutadores). --- */
      if (cmd === 'protectbook') {
        let req: Record<string, unknown> = {};
        try {
          req = JSON.parse(value ?? '{}') as Record<string, unknown>;
        } catch {
          return;
        }
        const clave = typeof req['password'] === 'string' ? req['password'] : '';
        const prot = sanitizeWorkbookProtection(req) ?? {};
        if (clave !== '') {
          prot.hasPassword = true;
          presentarNueva(AMBITO_LIBRO, clave);
        }
        apply({ ...cur.model, protect: prot });
        return;
      }
      if (cmd === 'unprotectbook') {
        const m = cur.model;
        if (!m.protect) return;
        if (!m.protect.hasPassword && !esPropietario()) {
          notify({
            tone: 'warning',
            title: t('sheet.msg.protectedBook'),
            description: t('sheet.msg.protectionDenied'),
          });
          return;
        }
        presentarClave(value ?? '');
        const next = { ...m };
        delete next.protect;
        apply(next);
        return;
      }

      /* --- Nombres definidos: del libro, no de la hoja (la protección la mira
       *     applyNameCommand, que no reescribe fórmulas de una hoja protegida). --- */
      if (cmd === 'nameset' || cmd === 'namedel') {
        const res = applyNameCommand(cur.model, cmd, value);
        if (!res) return;
        if ('error' in res) {
          notify({
            tone: 'warning',
            title: t('names.title'),
            description: t(`names.error.${res.error}`),
          });
          return;
        }
        apply(res.model);
        return;
      }

      // Hoja protegida: veta contenido/estructura; el formato solo si `formatCells`;
      // y las acciones con permiso propio (insertar/borrar filas-columnas, ordenar,
      // autofiltro, objetos, escenarios) solo si ese permiso está concedido.
      if (comandoVetadoPorProteccion(s.protect, cmd)) {
        notifyProtected(refOf(cur.sel));
        return;
      }

      if (herramienta(cmd, value)) return;

      const range = rectSel(cur);
      const eachRef = (fn: (ref: string, c: number, r: number) => void): void => {
        for (let r = range.r1; r <= range.r2; r++) {
          for (let c = range.c1; c <= range.c2; c++) fn(refOf({ c, r }), c, r);
        }
      };

      /* --- Ancho de columna y alto de fila: para TODA la selección, como Excel. --- */
      if (cmd === 'colwidth' || cmd === 'rowheight') {
        const pedida = leerMedida(value);
        if (pedida === null) {
          notify({ tone: 'warning', title: t('sheet.resize.invalid') });
          return;
        }
        const col = cmd === 'colwidth';
        const indices: number[] = [];
        if (col) for (let c = range.c1; c <= range.c2; c++) indices.push(c);
        else for (let r = range.r1; r <= range.r2; r++) indices.push(r);
        ponHojaActiva(medidasPedidas(s, col, indices, pedida));
        return;
      }

      /* --- Formato de número y reglas condicionales: campos aparte del modelo
       *     (nunca reescriben cells: el texto crudo es la fuente de verdad). --- */
      if (cmd === 'numfmt') {
        // Máscara personalizada: value = «custom:<máscara>»; el resto son presets.
        const mask = value?.startsWith('custom:') ? value.slice(7) : null;
        const formats = { ...s.formats };
        if (mask !== null) {
          eachRef((ref) => {
            if (mask.trim() === '')
              delete formats[ref]; // máscara vacía → General
            else formats[ref] = { id: 'custom', mask };
          });
        } else {
          const id = NUMFMT_IDS.find((n) => n === value && n !== 'custom') ?? 'general';
          eachRef((ref) => {
            if (id === 'general') delete formats[ref];
            else formats[ref] = { id };
          });
        }
        applySheet({ formats });
        return;
      }
      if (cmd === 'decimals') {
        const delta = value === '-1' ? -1 : 1;
        const formats = { ...s.formats };
        eachRef((ref) => {
          const f = formats[ref];
          const base: NumFmt = !f || f.id === 'general' ? { id: 'number' } : f;
          if (base.id === 'date' || base.id === 'custom') return; // decimales sin sentido (fecha/máscara)
          formats[ref] = {
            id: base.id,
            decimals: clamp((base.decimals ?? defaultDecimals(base.id)) + delta, 0, 8),
          };
        });
        applySheet({ formats });
        return;
      }

      // Una lista de la cinta (la fuente, el tamaño) se lleva el foco y cierra la celda: lo que había
      // elegido en ella sigue siendo a lo que va.
      const refSel = refOf(cur.sel);
      const trozo = trozoRef.current;
      if (letra && trozo && trozo.sel === cur.sel && !cur.ext && trozo.html === s.cells[refSel]) {
        const html = conLetraEnTrozo(trozo.html, trozo, letra);
        trozoRef.current = { ...trozo, html };
        ponHojaActiva(conAltoDeTexto({ ...s, cells: { ...s.cells, [refSel]: html } }, [refSel]));
        return;
      }

      /* --- Formato VISUAL de celda (fuente, color, relleno, bordes, subrayado…): mapa `styles` aparte. --- */
      if (cmd === 'style' || cmd === 'clearstyle' || cmd === 'border') {
        const styles = { ...s.styles };
        let cells = s.cells;
        let crece = false;
        const enRango = (ref: string): boolean => {
          const p = parseRangeRef(ref);
          return (
            p !== null &&
            p.r1 >= range.r1 &&
            p.r1 <= range.r2 &&
            p.c1 >= range.c1 &&
            p.c1 <= range.c2
          );
        };
        const setStyle = (ref: string, patch: Partial<Record<keyof CellStyle, unknown>>): void => {
          const merged = mergeCellStyle(styles[ref], patch);
          if (merged) styles[ref] = merged;
          else delete styles[ref];
        };
        if (cmd === 'clearstyle') {
          eachRef((ref) => delete styles[ref]);
          cells = sinLetraEnTrozos(cells, enRango, LETRA_DE_ESTILO);
        } else if (cmd === 'style') {
          let patch: unknown = {};
          try {
            patch = JSON.parse(value ?? '{}');
          } catch {
            /* parche malformado → no-op */
          }
          if (!patch || typeof patch !== 'object') return;
          crece = 'rot' in patch || 'wrap' in patch || 'size' in patch;
          eachRef((ref) => setStyle(ref, patch));
          if (letra) cells = sinLetraEnTrozos(cells, enRango, letra);
        } else {
          // border: caja/contorno/inferior/quitar sobre la posición de cada celda.
          const mode = value === 'all' || value === 'outer' || value === 'bottom' ? value : 'none';
          for (let r = range.r1; r <= range.r2; r++) {
            for (let c = range.c1; c <= range.c2; c++) {
              const ref = refOf({ c, r });
              if (mode === 'all') setStyle(ref, { border: { t: true, r: true, b: true, l: true } });
              else if (mode === 'bottom') setStyle(ref, { border: { b: true } });
              else if (mode === 'none') setStyle(ref, { border: null });
              else {
                const b: CellBorder = {};
                if (r === range.r1) b.t = true;
                if (r === range.r2) b.b = true;
                if (c === range.c1) b.l = true;
                if (c === range.c2) b.r = true;
                if (b.t || b.r || b.b || b.l) setStyle(ref, { border: b }); // solo los bordes de la caja
              }
            }
          }
        }
        // Un texto girado o en varias líneas pide más alto: la fila crece en el mismo paso de
        // deshacer.
        if (crece) {
          const refs = Object.keys(s.cells).filter(enRango);
          ponHojaActiva(conAltoDeTexto({ ...s, styles, cells }, refs));
        } else applySheet(cells === s.cells ? { styles } : { styles, cells });
        return;
      }
      if (cmd === 'copy' || cmd === 'paste') {
        void doClipboard(cmd, value);
        return;
      }
      if (cmd === 'condadd' || cmd === 'conddel') {
        const rules = s.condFormats ?? [];
        if (cmd === 'condadd') {
          let parsed: unknown = null;
          try {
            parsed = JSON.parse(value ?? '');
          } catch {
            /* regla malformada → no-op */
          }
          const rule = sanitizeCondRule(parsed);
          if (rule) applySheet({ condFormats: [...rules, rule] });
        } else {
          const i = Number(value);
          if (Number.isInteger(i) && i >= 0 && i < rules.length) {
            applySheet({ condFormats: rules.filter((_, j) => j !== i) });
          }
        }
        return;
      }
      if (cmd === 'condmove') {
        const rules = s.condFormats ?? [];
        const [iRaw, dRaw] = (value ?? '').split(',');
        const i = Number(iRaw);
        const j = i + (Number(dRaw) < 0 ? -1 : 1);
        if (Number.isInteger(i) && i >= 0 && i < rules.length && j >= 0 && j < rules.length) {
          const next = [...rules];
          [next[i], next[j]] = [next[j]!, next[i]!]; // intercambia prioridad
          applySheet({ condFormats: next });
        }
        return;
      }
      if (cmd === 'validadd' || cmd === 'validdel') {
        const list = s.validations ?? [];
        if (cmd === 'validadd') {
          let parsed: unknown = null;
          try {
            parsed = JSON.parse(value ?? '');
          } catch {
            /* validación malformada → no-op */
          }
          const val = sanitizeDataValidation(parsed);
          if (val) applySheet({ validations: [...list, val] });
        } else {
          const i = Number(value);
          if (Number.isInteger(i) && i >= 0 && i < list.length) {
            applySheet({ validations: list.filter((_, j) => j !== i) });
          }
        }
        return;
      }

      /* --- Fase Datos: congelar paneles, ordenar y filtro efímero --- */
      if (cmd === 'freeze') {
        const [c = 0, r = 0] = (value ?? '').split(',').map((n) => Math.trunc(Number(n) || 0));
        const cols = clamp(c, 0, MAX_COLS - 1);
        const rows = clamp(r, 0, MAX_ROWS - 1);
        const m = cur.model;
        const { split: _, ...sinDividir } = s;
        const next: SheetData = { ...sinDividir, freeze: { cols, rows } };
        if (cols === 0 && rows === 0) delete next.freeze; // no ensuciar el JSON persistido
        apply({ ...m, sheets: m.sheets.map((x, i) => (i === m.active ? next : x)) });
        return;
      }
      if (cmd === 'split') {
        const { split: antes, freeze: _, ...resto } = s;
        let split: SheetSplit | undefined;
        if (value) {
          try {
            split = sanearDivision({ ...antes, ...(JSON.parse(value) as SheetSplit) });
          } catch {
            return;
          }
        } else if (!antes) {
          split = dividirPorLaCelda();
          if (!split) return;
          setPanelElegido({ x: 1, y: 1 });
        }
        ponHojaActiva({ ...resto, ...(split && { split }) });
        return;
      }
      if (cmd === 'sort' || cmd === 'filtersort') {
        let dir: 1 | -1 = value === 'desc' ? -1 : 1;
        let rc = rectSel(cur);
        let keyCol = cur.sel.c;
        if (cmd === 'filtersort') {
          // El «Ordenar» del desplegable: el cuerpo del autofiltro (`autofilterBody`) por
          // su columna. Se ordenan también las filas ocultas: el filtro va por valor y
          // siguen ocultas donde caigan.
          const af = s.autofilter;
          let req: { col?: unknown; dir?: unknown } = {};
          try {
            req = JSON.parse(value ?? '{}') as { col?: unknown; dir?: unknown };
          } catch {
            return;
          }
          const col = Number(req.col);
          if (!af || !Number.isInteger(col) || col < af.c1 || col > af.c2) return;
          dir = req.dir === 'desc' ? -1 : 1;
          keyCol = col;
          const body = autofilterBody(compileTables(s.tables ?? []), af, Object.keys(s.cells));
          if (body.r2 <= body.r1) return; // una fila o ninguna
          rc = { c1: af.c1, c2: af.c2, ...body };
        } else if (rc.c1 === rc.c2 && rc.r1 === rc.r2) {
          // Celda suelta: se ordena el rectángulo usado completo de la hoja.
          const usado = rectUsado(s.cells);
          if (!usado || usado.r1 === usado.r2) return; // hoja vacía o una sola fila
          rc = usado;
        }
        keyCol = clamp(keyCol, rc.c1, rc.c2);
        const keyVal = (r: number) => cur.engine.getValue(s.name, refOf({ c: keyCol, r }));
        const order: number[] = [];
        for (let r = rc.r1; r <= rc.r2; r++) order.push(r);
        order.sort((a, b) => sortCellCompare(keyVal(a), keyVal(b), dir)); // sort estable (ES2019)
        if (order.every((r, i) => r === rc.r1 + i)) return; // ya está ordenado
        const destinos = order.map((_, i) => rc.r1 + i);
        ponHojaActiva(moverFilas(s, rc, order, destinos));
        return;
      }

      /* --- Autofiltro persistente: activar/desactivar y excluir valores por columna. --- */
      if (cmd === 'autofilter') {
        if (s.autofilter) {
          const next: SheetData = { ...s };
          delete next.autofilter;
          apply({
            ...cur.model,
            sheets: cur.model.sheets.map((x, i) => (i === cur.model.active ? next : x)),
          });
          return;
        }
        // Rango del ancla (o el rectángulo usado de la hoja); su fila superior lleva los desplegables.
        let rc = rectSel(cur);
        if (rc.c1 === rc.c2 && rc.r1 === rc.r2) {
          let c1 = MAX_COLS;
          let r1 = MAX_ROWS;
          let c2 = -1;
          let r2 = -1;
          for (const ref in s.cells) {
            const rr = parseRangeRef(ref);
            if (!rr) continue;
            c1 = Math.min(c1, rr.c1);
            r1 = Math.min(r1, rr.r1);
            c2 = Math.max(c2, rr.c1);
            r2 = Math.max(r2, rr.r1);
          }
          if (c2 < 0) return; // hoja vacía: nada que filtrar
          rc = { c1, c2, r1, r2 };
        }
        applySheet({ autofilter: { row: rc.r1, c1: rc.c1, c2: rc.c2 } });
        return;
      }
      if (cmd === 'filterset' || cmd === 'filtercond') {
        const af = s.autofilter;
        if (!af) return;
        let req: { col?: unknown; value?: unknown; hidden?: unknown; cond?: unknown } = {};
        try {
          req = JSON.parse(value ?? '{}') as typeof req;
        } catch {
          return;
        }
        const col = Number(req.col);
        if (!Number.isInteger(col) || col < af.c1 || col > af.c2) return;
        const cond = req.cond === null ? null : sanitizeFilterCond(req.cond);
        if (cmd === 'filtercond' && req.cond !== null && !cond) return; // condición inválida: no se toca nada
        const crit =
          cmd === 'filtercond'
            ? setCond(af, col, cond)
            : toggleValue(
                af,
                col,
                Array.isArray(req.value)
                  ? req.value.filter((v) => typeof v === 'string')
                  : typeof req.value === 'string'
                    ? req.value
                    : '',
                !!req.hidden,
              );
        applySheet({ autofilter: withCriterios(af, crit) });
        return;
      }

      /* --- Herramientas de datos: quitar duplicados, texto en columnas, insertar/borrar fila y columna. --- */
      if (cmd === 'dedupe') {
        const rc = rectSel(cur);
        if (rc.r1 === rc.r2) return; // una sola fila: nada que deduplicar
        const keyOf = (r: number): string => {
          const parts: string[] = [];
          for (let c = rc.c1; c <= rc.c2; c++) parts.push(cellText(cur.engine, s.name, c, r));
          return parts.join('\0');
        };
        const keys: string[] = [];
        for (let r = rc.r1; r <= rc.r2; r++) keys.push(keyOf(r));
        const keep = dedupeRowIndices(keys); // índices 0-based dentro del bloque
        if (keep.length === keys.length) return; // sin duplicados
        ponHojaActiva(
          dejarFilas(
            s,
            rc,
            keep.map((i) => rc.r1 + i),
          ),
        );
        setSel({ c: rc.c1, r: rc.r1 });
        setExt({ c: rc.c2, r: rc.r1 + keep.length - 1 });
        notify({
          tone: 'info',
          title: t('sheet.msg.dupesRemoved'),
          description: t('sheet.msg.dupesRemoved.detail', { count: keys.length - keep.length }),
        });
        return;
      }
      /* --- Σ: la fórmula al pie de los números (autosuma.ts, con sus vectores). --- */
      if (cmd === 'autosum') {
        const fn = esFuncionAutosuma(value) ? value : 'SUM';
        const plan = planDeAutosuma(
          range,
          {
            esNumero: (c, r) => typeof cur.engine.getValue(s.name, refOf({ c, r })) === 'number',
            vacia: (c, r) => (s.cells[refOf({ c, r })] ?? '') === '',
          },
          { cols: MAX_COLS, filas: MAX_ROWS },
        );
        if (plan === null) {
          // Sin números al lado, como Excel: la celda se abre con la función para que el
          // rango se elija con el ratón o se teclee.
          startEdit(cur.sel, `=${nombreLocal(fn, regionHoja())}(`);
          return;
        }
        if (plan.length === 0) return;
        const cells = { ...s.cells };
        const refs = plan.map((p) => {
          const ref = refOf({ c: p.c, r: p.r });
          const partes = parseCell(s.cells[ref] ?? '');
          partes.inner = escapeHtml(formulaDeAutosuma(fn, p.rango));
          cells[ref] = renderCellHtml(partes);
          return ref;
        });
        anotarCambio(cells, s.cells, refs);
        applySheet({ cells });
        return;
      }

      /* --- Limpiar texto: espacios y mayúsculas de los LITERALES (textoCeldas.ts). --- */
      if (cmd === 'cleantext') {
        if (!esModoTextoCeldas(value)) return;
        const cells = { ...s.cells };
        const refs: string[] = [];
        // Por las celdas que existen y no por el rango: una columna entera son un millón.
        for (const ref of Object.keys(s.cells)) {
          const rr = parseRangeRef(ref);
          if (!rr || rr.c1 < range.c1 || rr.c1 > range.c2 || rr.r1 < range.r1 || rr.r1 > range.r2)
            continue;
          const raw = s.cells[ref] ?? '';
          const partes = parseCell(raw);
          // Una fórmula calcula su texto; y el marcado que no es el envoltorio de la celda
          // no se reescribe a ciegas (la app nativa tampoco: `celdaEntendida`).
          if (isFormula(raw) || !literalReescribible(partes.inner)) continue;
          const antes = stripHtml(partes.inner);
          const despues = transformarTextoCelda(antes, value);
          if (despues === antes) continue;
          partes.inner = escapeHtml(despues);
          const html = renderCellHtml(partes);
          if (html === '') delete cells[ref];
          else cells[ref] = html;
          refs.push(ref);
        }
        if (refs.length === 0) return;
        anotarCambio(cells, s.cells, refs);
        applySheet({ cells });
        return;
      }
      if (cmd === 'text2cols') {
        const delim = value && value.length > 0 ? value : '\t';
        const cells = { ...s.cells };
        const formats = { ...s.formats };
        let changed = false;
        for (let r = range.r1; r <= range.r2; r++) {
          const srcRef = refOf({ c: range.c1, r });
          const text = textoLiteral(cells[srcRef] ?? '');
          if (text === '' || isFormula(cells[srcRef] ?? '')) continue; // no trocea fórmulas
          const parts = text.split(delim);
          if (parts.length <= 1) continue;
          parts.forEach((part, i) => {
            const c = range.c1 + i;
            if (c >= MAX_COLS) return; // recorta más allá de la rejilla
            const ref = refOf({ c, r });
            const { html, formato } = escribirTexto(part.trim(), '', formats[ref]);
            if (html === '') delete cells[ref];
            else cells[ref] = html;
            if (formato) formats[ref] = formato;
          });
          changed = true;
        }
        if (changed) applySheet({ cells, formats });
        return;
      }
      if (cmd === 'insrow' || cmd === 'delrow' || cmd === 'inscol' || cmd === 'delcol') {
        applyStructural(cmd, value);
        return;
      }

      /* --- Fase Visual: insertar gráfico (la pestaña Datos manda {type, range}) --- */
      if (cmd === 'chartadd') {
        let parsed: unknown = null;
        try {
          parsed = JSON.parse(value ?? '');
        } catch {
          /* petición malformada → no-op */
        }
        if (!parsed || typeof parsed !== 'object') return;
        const n = s.charts?.length ?? 0;
        const spec = sanitizeChartSpec({
          ...(parsed as Record<string, unknown>),
          id: crypto.randomUUID(),
          // Cascada para que las tarjetas nuevas no se apilen exactas.
          x: 96 + (n % 8) * 28,
          y: 48 + (n % 8) * 28,
        });
        if (spec) applySheet({ charts: [...(s.charts ?? []), spec] });
        return;
      }

      if (cmd === 'imageadd') {
        if (value) ponerImagen(value);
        return;
      }
      if (cmd === 'shapeadd') {
        const que = value === 'text' ? value : formaDe(value)?.id;
        if (que) ponerForma(que);
        return;
      }

      /* --- Segmentación de datos (slicer): reutiliza/crea el autofiltro de la hoja
       *     y añade una tarjeta flotante para la columna elegida. La selección vive
       *     en el `excl` del autofiltro (una fuente de verdad; sin desincronía con el
       *     desplegable nativo). Un autofiltro por hoja, como las tablas. --- */
      if (cmd === 'sliceradd') {
        let req: Record<string, unknown> = {};
        try {
          req = JSON.parse(value ?? '{}') as Record<string, unknown>;
        } catch {
          return;
        }
        const rect = parseRangeRef(typeof req['range'] === 'string' ? req['range'] : '');
        const col = Math.trunc(Number(req['col']));
        const dates = req['dates']; // con unidad, una escala de tiempo
        const list = s.slicers ?? [];
        const n = list.length;
        // Cascada para que las tarjetas nuevas no se apilen exactas (como los gráficos).
        const cascada = { x: 96 + (n % 8) * 24, y: 48 + (n % 8) * 24 };
        const pvName = typeof req['pivot'] === 'string' ? req['pivot'] : '';
        if (pvName !== '') {
          // De una tabla dinámica: `col` es un campo de su origen, esté o no en la tabla
          // (como Excel); no toca el autofiltro.
          const pv = s.pivots?.find((p) => p.name === pvName);
          const origen = pv
            ? pivotSource(cur.model, cur.engine, cur.model.active, pv, pivotLabels(t))
            : null;
          const ancho = origen?.grid[0]?.length ?? 0;
          if (!pv || !Number.isInteger(col) || col < 0 || col >= ancho) return;
          if (list.some((sl) => sl.pivot === pvName && sl.col === col && !sl.dates === !dates)) {
            notify({ tone: 'info', title: t('sheet.msg.slicerExists') });
            return;
          }
          const slicer = sanitizeSlicer({
            id: crypto.randomUUID(),
            col,
            pivot: pvName,
            dates,
            ...cascada,
          });
          if (slicer) applySheet({ slicers: [...list, slicer] });
          return;
        }
        if (!rect || !Number.isInteger(col) || col < 0 || col >= MAX_COLS) return;
        if (list.some((sl) => !sl.pivot && sl.col === col && !sl.dates === !dates)) {
          notify({
            tone: 'info',
            title: t('sheet.msg.slicerExists'),
            description: t('sheet.msg.slicerExists.detail', { col: colName(col) }),
          });
          return;
        }
        // Autofiltro que cubra la columna: reutiliza el de la hoja o lo crea sobre
        // el rango; extiende sus columnas si el campo cae fuera (conserva excl y fila).
        const af = s.autofilter;
        const nextAf: SheetAutoFilter = {
          row: af?.row ?? rect.r1,
          c1: clamp(Math.min(af?.c1 ?? rect.c1, col), 0, MAX_COLS - 1),
          c2: clamp(Math.max(af?.c2 ?? rect.c2, col), 0, MAX_COLS - 1),
        };
        if (af?.excl) nextAf.excl = af.excl;
        if (af?.cond) nextAf.cond = af.cond;
        const slicer = sanitizeSlicer({ id: crypto.randomUUID(), col, dates, ...cascada });
        if (!slicer) return;
        applySheet({ autofilter: nextAf, slicers: [...list, slicer] });
        return;
      }

      /* --- Sparklines: añadir/quitar (celda anfitriona = ancla por defecto) --- */
      if (cmd === 'sparkadd') {
        let parsed: Record<string, unknown> = {};
        try {
          parsed = JSON.parse(value ?? '{}') as Record<string, unknown>;
        } catch {
          return;
        }
        const sp = sanitizeSparkline({ cell: refOf(cur.sel), ...parsed });
        if (!sp) return;
        const list = (s.sparklines ?? []).filter((x) => x.cell !== sp.cell); // una por celda
        applySheet({ sparklines: [...list, sp] });
        return;
      }
      if (cmd === 'sparkdel') {
        const list = s.sparklines ?? [];
        const next = list.filter((x) => x.cell !== value);
        if (next.length === list.length) return;
        const patch: SheetData = { ...s, sparklines: next };
        if (next.length === 0) delete patch.sparklines; // no ensuciar el JSON persistido
        apply({
          ...cur.model,
          sheets: cur.model.sheets.map((x, i) => (i === cur.model.active ? patch : x)),
        });
        return;
      }

      /* --- Tabla dinámica: crear o cambiar (`pivot`), recalcular (`pivotrefresh`) y
       *     quitar (`pivotdel`), y juntar o soltar sus rótulos elegidos. El cálculo es `computePivotTable` (pivot.ts), el mismo
       *     que la app nativa; aquí solo se escribe y se guarda la definición. --- */
      if (
        cmd === 'pivot' ||
        cmd === 'pivotrefresh' ||
        cmd === 'pivotdel' ||
        cmd === 'pivotgroup' ||
        cmd === 'pivotungroup'
      ) {
        const m = cur.model;
        const list = s.pivots ?? [];
        const labels = pivotLabels(t);
        let targets: SheetPivot[];
        if (cmd === 'pivot') {
          let raw: unknown;
          try {
            raw = JSON.parse(value ?? '{}');
          } catch {
            return;
          }
          const legacy = legacyPivot(raw);
          const named = legacy ?? (raw as Record<string, unknown>);
          const name =
            typeof named['name'] === 'string' && named['name'] !== ''
              ? named['name']
              : nextPivotName(
                  t('pivot.namePrefix'),
                  list.map((x) => x.name),
                );
          const pv = sanitizePivot({
            ...named,
            name,
            range: list.find((x) => x.name === name)?.range,
          });
          if (!pv) return;
          targets = [pv];
        } else if (cmd === 'pivotdel') {
          const pv = list.find((x) => x.name === value);
          if (!pv) return;
          const next: SheetData = {
            ...s,
            ...sinPivot(s, pv),
            pivots: list.filter((x) => x !== pv),
          };
          if (next.pivots!.length === 0) delete next.pivots;
          if (Object.keys(next.formats!).length === 0) delete next.formats;
          if (Object.keys(next.styles!).length === 0) delete next.styles;
          apply({ ...m, sheets: m.sheets.map((x, i) => (i === m.active ? next : x)) });
          return;
        } else if (cmd === 'pivotgroup' || cmd === 'pivotungroup') {
          const en = rectSel(cur);
          const nombre = (n: number): string => t('pivot.group.name', { n });
          const pv = pivotRegroup(
            m,
            cur.engine,
            m.active,
            en,
            labels,
            cmd === 'pivotgroup' ? nombre : undefined,
          );
          if (!pv) {
            notify({ tone: 'info', title: t('pivot.group.pick') });
            return;
          }
          targets = [pv];
        } else {
          targets = value ? list.filter((x) => x.name === value) : list;
          if (targets.length === 0) return;
        }
        let sheet = s;
        let last: SheetPivot | null = null;
        for (const pv of targets) {
          const res = writePivot(
            { ...m, sheets: m.sheets.map((x, i) => (i === m.active ? sheet : x)) },
            cur.engine,
            m.active,
            pv,
            labels,
          );
          if ('error' in res) {
            notifyPivotFailed(res.error);
            return;
          }
          sheet = res.sheet;
          last = res.pivot;
        }
        apply({ ...m, sheets: m.sheets.map((x, i) => (i === m.active ? sheet : x)) });
        const rr = last ? parseRangeRef(last.range ?? '') : null;
        if (rr && cmd === 'pivot') {
          setSel({ c: rr.c1, r: rr.r1 });
          setExt({ c: rr.c2, r: rr.r2 });
        }
        if (cmd === 'pivot' && last) {
          notify({
            tone: 'info',
            title: t('sheet.msg.pivotCreated'),
            description: t('sheet.msg.pivotCreated.detail', {
              count: rr ? rr.r2 - rr.r1 : 0,
              ref: last.anchor,
            }),
          });
        }
        return;
      }

      if (cmd === 'pivotdetail') {
        if (!verDetalle(cur.sel)) notify({ tone: 'info', title: t('pivot.detail.none') });
        return;
      }

      /* --- Datos externos (conector Power Query): MATERIALIZAR o REFRESCAR. Vuelca
       *     el resultado {columns, rows} (que ya obtuvo la UI vía el BFF) como una
       *     SheetTable y GUARDA la definición (conexión + consulta, SIN credenciales)
       *     en el modelo para poder refrescar. `name` presente = refrescar la tabla
       *     externa existente (reescribe en su ancla y reajusta el rango). Las celdas
       *     son la fuente de verdad; el backend revalida la consulta en cada ejecución. --- */
      if (cmd === 'extdata') {
        let req: {
          connectionId?: unknown;
          spec?: unknown;
          anchor?: unknown;
          columns?: unknown;
          rows?: unknown;
          style?: unknown;
          name?: unknown;
          transform?: unknown;
          provenance?: unknown;
        } = {};
        try {
          req = JSON.parse(value ?? '{}') as typeof req;
        } catch {
          return;
        }
        const connectionId = typeof req.connectionId === 'string' ? req.connectionId : '';
        const anchorRect = parseRangeRef(typeof req.anchor === 'string' ? req.anchor : '');
        if (connectionId === '' || !anchorRect) return;
        const anchor = { c: anchorRect.c1, r: anchorRect.r1 };
        if (anchor.c >= MAX_COLS || anchor.r >= MAX_ROWS) return;
        // Consulta y resultado válidos ANTES de tocar la hoja (early-out sin efectos).
        const spec = sanitizeQuerySpec(req.spec);
        if (!spec) return;
        const rawResult = parseExecuteResult({
          columns: req.columns,
          rows: req.rows,
          provenance: req.provenance,
        });
        if (!rawResult) return;
        // Aplica el pipeline de transformación (pasos aplicados) al resultado crudo
        // ANTES de sembrar la hoja. Si algún paso falla, applyTransform devuelve el
        // crudo (no deja la hoja a medias); el error se ve en el gestor de pasos.
        const transform = sanitizeTransform(req.transform);
        // Resolutor para append/merge: la instantánea YA MATERIALIZADA (rejilla
        // actual) de las OTRAS tablas externas de la hoja, por su nombre. ponytail:
        // usa el snapshot del grid; NO re-ejecuta el pipeline de la otra tabla (la
        // re-evaluación transitiva es un follow-up). Excluye la propia tabla que se
        // (re)materializa → una autorreferencia da error de paso claro, no cuelga.
        const selfName = typeof req.name === 'string' ? req.name : '';
        const resolveOther: QueryResolver = (ref) => {
          if (ref === selfName) return undefined;
          const otRange = (s.tables ?? []).find((tb) => tb.name === ref)?.range;
          const rect = parseRangeRef(otRange ?? '');
          if (!rect || !(s.externalTables ?? []).some((e) => e.table === ref)) return undefined;
          const g: string[][] = [];
          for (let r = rect.r1; r <= Math.min(rect.r2, MAX_ROWS - 1); r++) {
            const row: string[] = [];
            for (let c = rect.c1; c <= Math.min(rect.c2, MAX_COLS - 1); c++)
              row.push(textoLiteral(s.cells[refOf({ c, r })] ?? ''));
            g.push(row);
          }
          return gridToQueryTable(g) ?? undefined;
        };
        const result = applyTransform(rawResult, transform, resolveOther);
        const grid = resultToGrid(result);
        if (grid.length === 0 || (grid[0]?.length ?? 0) === 0) return;

        const existingTables = s.tables ?? [];
        const existingExt = s.externalTables ?? [];
        // ¿Refrescar una tabla externa ya materializada? (name = nombre de su SheetTable)
        const refreshName = typeof req.name === 'string' ? req.name : '';
        const priorIdx = refreshName ? existingExt.findIndex((e) => e.table === refreshName) : -1;
        const isRefresh = priorIdx >= 0;
        const tableName = isRefresh
          ? refreshName
          : uniqueTableName(existingTables.map((t) => t.name));

        // Dimensiones acotadas a los límites de la hoja: el backend puede
        // devolver más de lo que cabe; se recorta y se avisa.
        const fullW = grid[0]!.length;
        const fullH = grid.length;
        const width = Math.min(fullW, MAX_COLS - anchor.c);
        const height = Math.min(fullH, MAX_ROWS - anchor.r);
        if (width <= 0 || height <= 0) return;

        const cells = { ...s.cells };
        // Al refrescar, limpia el rectángulo ANTERIOR de la tabla (pudo encoger).
        if (isRefresh) {
          const prevRect = parseRangeRef(
            existingTables.find((t) => t.name === tableName)?.range ?? '',
          );
          if (prevRect) {
            for (let r = prevRect.r1; r <= Math.min(prevRect.r2, MAX_ROWS - 1); r++)
              for (let c = prevRect.c1; c <= Math.min(prevRect.c2, MAX_COLS - 1); c++)
                delete cells[refOf({ c, r })];
          }
        }
        // Vuelca la rejilla (texto escapado; el estilo de cabecera lo pone la SheetTable).
        for (let ri = 0; ri < height; ri++) {
          for (let ci = 0; ci < width; ci++) {
            const ref = refOf({ c: anchor.c + ci, r: anchor.r + ri });
            const txt = grid[ri]![ci] ?? '';
            if (txt === '') delete cells[ref];
            else cells[ref] = escapeHtml(literalDeDato(txt));
          }
        }

        const c2 = anchor.c + width - 1;
        const r2 = anchor.r + height - 1;
        const range = `${refOf(anchor)}:${refOf({ c: c2, r: r2 })}`;
        const tableDef: SheetTable = { name: tableName, range };
        // Estilo: el pedido; si es refresco sin estilo pedido, conserva el anterior.
        if (typeof req.style === 'string') tableDef.style = tableStyleOf(req.style).id;
        else if (isRefresh) {
          const prevStyle = existingTables.find((t) => t.name === tableName)?.style;
          if (prevStyle) tableDef.style = prevStyle;
        }
        const cleanTable = sanitizeTable(tableDef);
        if (!cleanTable) return;
        const tables = existingTables.some((t) => t.name === tableName)
          ? existingTables.map((t) => (t.name === tableName ? cleanTable : t))
          : [...existingTables, cleanTable];

        const cleanExt = sanitizeExternalTable({
          table: tableName,
          connectionId,
          anchor: refOf(anchor),
          spec,
          transform, // pasos aplicados (persiste para refrescar; [] se omite al sanear)
          refreshedAt: new Date().toISOString(),
          ...(rawResult.provenance ? { provenance: rawResult.provenance } : {}),
        } satisfies ExternalTable);
        if (!cleanExt) return;
        const externalTables = isRefresh
          ? existingExt.map((e, i) => (i === priorIdx ? cleanExt : e))
          : [...existingExt, cleanExt];

        applySheet({
          cells,
          tables,
          externalTables,
          autofilter: { row: anchor.r, c1: anchor.c, c2 }, // cabecera con filtros/orden
        });
        setSel(anchor);
        setExt({ c: c2, r: r2 });
        const truncated = width < fullW || height < fullH;
        notify({
          tone: truncated ? 'warning' : 'info',
          title: t(isRefresh ? 'sheet.msg.extRefreshed' : 'sheet.msg.extImported'),
          description:
            t('sheet.msg.extDetail', { name: tableName, count: height - 1, range }) +
            (truncated ? ` ${t('sheet.msg.extTruncated')}` : ''),
        });
        return;
      }

      /* --- Asistente de IA: escribe su fórmula EN LA SELECCIÓN, adaptándola.
       *
       * El asistente devuelve UNA fórmula, escrita para la primera celda del
       * destino. Pegarla tal cual en las veinte celdas de una columna deja
       * veinte veces `=SUMA(A1:B1)`, que es lo que se reportó: «debería insertar
       * la función adaptada en toda la columna, no solo generar funciones de una
       * celda».
       *
       * Se rellena con `shiftRefs`, la MISMA pieza que usa el autorrelleno de la
       * hoja, así que las referencias relativas avanzan y las que llevan `$` se
       * quedan quietas: exactamente lo que espera quien arrastra el tirador.
       *
       * CON UNA SOLA CELDA SELECCIONADA se extiende hacia abajo hasta donde
       * llegan los datos de las columnas que la fórmula MENCIONA, que es lo que
       * hace un doble clic en el tirador de relleno. No es adivinar: es la
       * convención que ya existe en cualquier hoja de cálculo, y sin ella pedir
       * «suma A y B en toda la columna C» seguiría escribiendo una sola celda. */
      if (cmd === 'aifill') {
        // DEL ESPEJO Y NO DE `sel`/`ext`: este manejador se registra UNA vez, así
        // que las variables del cierre se quedan con la selección que hubiera al
        // montar y rellenaría el rango equivocado. Es lo mismo que hace el resto
        // de comandos de este registro.
        const rect = rectSel();
        const celdas = celdasARellenar({
          formula: value ?? '',
          rect,
          filas: MAX_ROWS,
          tieneDato: (col, fila) => (s.cells[refOf({ c: col, r: fila })] ?? '') !== '',
          desplazar: shiftRefs,
        });
        if (celdas.length === 0) return;
        const raw: Record<string, string> = {};
        for (const { dc, dr, formula } of celdas) {
          // Escapada, como se guarda una fórmula tecleada. Lo que llega aquí es la
          // respuesta de un modelo, y una celda guarda HTML: sin escapar, un
          // `<style>` en esa respuesta quedaba en la hoja para todo el que la abre
          // (y una fórmula con `<` se leía como una etiqueta).
          raw[refOf({ c: rect.c1 + dc, r: rect.r1 + dr })] = escapeHtml(formula);
        }
        applyCells({ ...s.cells, ...raw });
        return;
      }

      /* --- Buscar objetivo (Análisis Y-si): aplica el valor hallado a la celda
       *     variable. El solver ya corrió en el diálogo (motor desechable); aquí
       *     solo se escribe el número como literal (texto crudo = fuente de verdad). --- */
      if (cmd === 'goalseek') {
        let req: { cell?: unknown; value?: unknown } = {};
        try {
          req = JSON.parse(value ?? '{}') as { cell?: unknown; value?: unknown };
        } catch {
          return;
        }
        const rr = parseRangeRef(typeof req.cell === 'string' ? req.cell : '');
        const num = Number(req.value);
        if (!rr || rr.c1 !== rr.c2 || rr.r1 !== rr.r2 || !Number.isFinite(num)) return;
        const ref = refOf({ c: rr.c1, r: rr.r1 });
        const cells = { ...s.cells };
        const p = parseCell(cells[ref] ?? ''); // conserva negrita/cursiva/alineación de la celda
        p.inner = escapeHtml(String(num));
        cells[ref] = renderCellHtml(p);
        applyCells(cells);
        setSel({ c: rr.c1, r: rr.r1 });
        setExt(null);
        return;
      }

      /* --- Solver (Análisis Y-si, optimización con restricciones): escribe los
       *     valores hallados en las celdas variable. El optimizador ya corrió en el
       *     diálogo (motor desechable); aquí solo se escriben los números como
       *     literales conservando el formato de cada celda (reusa applyScenarioValues). --- */
      if (cmd === 'solverapply') {
        let req: { values?: unknown } = {};
        try {
          req = JSON.parse(value ?? '{}') as typeof req;
        } catch {
          return;
        }
        const src =
          req.values && typeof req.values === 'object'
            ? (req.values as Record<string, unknown>)
            : {};
        const raw: Record<string, string> = {};
        let first: { c: number; r: number } | null = null;
        for (const ref in src) {
          const rr = parseRangeRef(ref);
          const num = Number(src[ref]);
          if (!rr || rr.c1 !== rr.c2 || rr.r1 !== rr.r2 || !Number.isFinite(num)) continue;
          raw[refOf({ c: rr.c1, r: rr.r1 })] = String(num);
          if (!first) first = { c: rr.c1, r: rr.r1 };
        }
        if (!first) return;
        applyCells(applyScenarioValues(s.cells, raw));
        setSel(first);
        setExt(null);
        return;
      }

      /* --- Relleno con IA: escribe los valores que la persona ha visto y confirmado,
       *     como texto crudo y conservando el formato de cada celda. Nunca una fórmula:
       *     parseFillResponse ya las descarta, y aquí otra vez por si llega otra cosa. --- */
      if (cmd === 'fillcells') {
        let req: { values?: unknown } = {};
        try {
          req = JSON.parse(value ?? '{}') as typeof req;
        } catch {
          return;
        }
        const src =
          req.values && typeof req.values === 'object'
            ? (req.values as Record<string, unknown>)
            : {};
        const raw: Record<string, string> = {};
        for (const ref in src) {
          const rr = parseRangeRef(ref);
          const v = src[ref];
          if (!rr || rr.c1 !== rr.c2 || rr.r1 !== rr.r2) continue;
          if (typeof v !== 'string' || v.trim() === '' || v.startsWith('=')) continue;
          raw[refOf({ c: rr.c1, r: rr.r1 })] = v;
        }
        if (Object.keys(raw).length === 0) return;
        applyCells(applyScenarioValues(s.cells, raw));
        return;
      }

      /* --- Bloque reutilizable (sheets/bloque.ts): lo coloca con su esquina en la celda
       *     activa. Del espejo y no de `sel`, como `aifill`. --- */
      if (cmd === 'bloquehoja') {
        const parche = colocarBloque(s, value ?? '', stateRef.current.sel);
        if (parche) applySheet(parche);
        return;
      }

      /* --- Escenarios (Administrador de escenarios): crear/actualizar/aplicar/
       *     borrar y el informe resumen. Los valores de las celdas de entrada se
       *     guardan como TEXTO CRUDO (fuente de verdad); aplicar conserva el
       *     formato de cada celda (applyScenarioValues) y la hoja recalcula. --- */
      if (cmd === 'scenadd') {
        let req: { name?: unknown; range?: unknown } = {};
        try {
          req = JSON.parse(value ?? '{}') as typeof req;
        } catch {
          return;
        }
        const name = typeof req.name === 'string' ? req.name.trim() : '';
        const rr = parseRangeRef(typeof req.range === 'string' ? req.range : '');
        if (name === '' || !rr) return;
        if ((rr.c2 - rr.c1 + 1) * (rr.r2 - rr.r1 + 1) > SCENARIO_MAX_CELLS) {
          notify({
            tone: 'warning',
            title: t('sheet.msg.tooManyCells'),
            description: t('sheet.msg.tooManyCells.detail', { max: SCENARIO_MAX_CELLS }),
          });
          return;
        }
        if ((s.scenarios ?? []).some((x) => x.name === name)) {
          notify({
            tone: 'warning',
            title: t('sheet.msg.nameTaken'),
            description: t('sheet.msg.nameTaken.detail', { name }),
          });
          return;
        }
        const values: Record<string, string> = {};
        for (let r = rr.r1; r <= Math.min(rr.r2, MAX_ROWS - 1); r++) {
          for (let c = rr.c1; c <= Math.min(rr.c2, MAX_COLS - 1); c++) {
            const ref = refOf({ c, r });
            values[ref] = rawText(s.cells[ref] ?? '');
          }
        }
        applySheet({ scenarios: [...(s.scenarios ?? []), { name, values }] });
        notify({
          tone: 'info',
          title: t('sheet.msg.scenarioCreated'),
          description: t('sheet.msg.scenarioCreated.detail', {
            name,
            count: Object.keys(values).length,
          }),
        });
        return;
      }
      if (cmd === 'scenupdate') {
        const name = (value ?? '').trim();
        const list = s.scenarios ?? [];
        const sc = list.find((x) => x.name === name);
        if (!sc) return;
        const values: Record<string, string> = {};
        for (const ref in sc.values) values[ref] = rawText(s.cells[ref] ?? '');
        applySheet({ scenarios: list.map((x) => (x.name === name ? { name, values } : x)) });
        notify({
          tone: 'info',
          title: t('sheet.msg.scenarioUpdated'),
          description: t('sheet.msg.scenarioUpdated.detail', { name }),
        });
        return;
      }
      if (cmd === 'scenapply') {
        const name = (value ?? '').trim();
        const sc = (s.scenarios ?? []).find((x) => x.name === name);
        if (!sc) return;
        applyCells(applyScenarioValues(s.cells, sc.values));
        notify({
          tone: 'info',
          title: t('sheet.msg.scenarioApplied'),
          description: t('sheet.msg.scenarioApplied.detail', { name }),
        });
        return;
      }
      if (cmd === 'scendel') {
        const name = (value ?? '').trim();
        const m = cur.model;
        const list = s.scenarios ?? [];
        const scenarios = list.filter((x) => x.name !== name);
        if (scenarios.length === list.length) return;
        const next: SheetData = { ...s, scenarios };
        if (scenarios.length === 0) delete next.scenarios; // no ensuciar el JSON persistido
        apply({ ...m, sheets: m.sheets.map((x, i) => (i === m.active ? next : x)) });
        return;
      }
      if (cmd === 'scenreport') {
        let req: { target?: unknown; results?: unknown } = {};
        try {
          req = JSON.parse(value ?? '{}') as typeof req;
        } catch {
          return;
        }
        const scenarios = s.scenarios ?? [];
        if (scenarios.length === 0) return;
        const tgt = parseRangeRef(typeof req.target === 'string' ? req.target : '');
        if (!tgt) return;
        const results = Array.isArray(req.results)
          ? req.results.filter((r): r is string => typeof r === 'string')
          : [];
        // Valores crudos actuales de las celdas de entrada (columna «Valores actuales»).
        const current: Record<string, string> = {};
        for (const sc of scenarios) {
          for (const ref in sc.values) current[ref] = rawText(s.cells[ref] ?? '');
        }
        // Motor DESECHABLE por columna (como la sonda de Buscar objetivo): fija los
        // overrides del escenario y lee las celdas de resultado sin tocar la hoja.
        const evaluate = (
          overrides: Record<string, string>,
          refs: readonly string[],
        ): Record<string, string> => {
          const eng = buildEngine(cur.model);
          for (const ref in overrides) eng.setCell(s.name, ref, overrides[ref] ?? '');
          const out: Record<string, string> = {};
          for (const ref of refs) out[ref] = formatCellValue(eng.getValue(s.name, ref));
          return out;
        };
        const grid = buildScenarioReport(scenarios, results, evaluate, {
          title: t('sheet.scenario.report'),
          changingLabel: t('sheet.scenario.changingCells'),
          resultLabel: t('sheet.scenario.resultCellsLabel'),
          currentLabel: t('sheet.scenario.current'),
          current,
        });
        const cells = { ...s.cells };
        grid.forEach((row, ri) => {
          row.forEach((txt, ci) => {
            const c = tgt.c1 + ci;
            const r = tgt.r1 + ri;
            if (c >= MAX_COLS || r >= MAX_ROWS) return;
            const ref = refOf({ c, r });
            if (txt === '') delete cells[ref];
            else cells[ref] = ri === 0 || ci === 0 ? `<b>${escapeHtml(txt)}</b>` : escapeHtml(txt);
          });
        });
        applyCells(cells);
        setSel({ c: tgt.c1, r: tgt.r1 });
        setExt({
          c: Math.min(MAX_COLS - 1, tgt.c1 + (grid[0]?.length ?? 1) - 1),
          r: Math.min(MAX_ROWS - 1, tgt.r1 + grid.length - 1),
        });
        notify({
          tone: 'info',
          title: t('sheet.msg.scenarioReport'),
          description: t('sheet.msg.scenarioReport.detail', {
            count: scenarios.length,
            ref: refOf({ c: tgt.c1, r: tgt.r1 }),
          }),
        });
        return;
      }

      /* --- Tabla de datos (Análisis Y-si): análisis de sensibilidad. Fija la(s)
       *     celda(s) de entrada al valor de cada cabecera (fila superior / columna
       *     izquierda) y evalúa la fórmula en un motor DESECHABLE (como Buscar
       *     objetivo), materializando la columna/fila/matriz de resultados. --- */
      if (cmd === 'datatable') {
        let req: { range?: unknown; rowInput?: unknown; colInput?: unknown } = {};
        try {
          req = JSON.parse(value ?? '{}') as typeof req;
        } catch {
          return;
        }
        const rc = parseRangeRef(typeof req.range === 'string' ? req.range : '');
        if (!rc || rc.c1 >= MAX_COLS || rc.r1 >= MAX_ROWS) return;
        const rect = {
          c1: rc.c1,
          r1: rc.r1,
          c2: Math.min(rc.c2, MAX_COLS - 1),
          r2: Math.min(rc.r2, MAX_ROWS - 1),
        };
        // Celda de entrada = UNA celda; ambas opcionales (una variable) pero al menos una.
        const single = (v: unknown): string | null => {
          const p = parseRangeRef(typeof v === 'string' ? v : '');
          return p && p.c1 === p.c2 && p.r1 === p.r2 ? refOf({ c: p.c1, r: p.r1 }) : null;
        };
        const rowCell = single(req.rowInput);
        const colCell = single(req.colInput);
        const plan = planDataTable(rect, rowCell !== null, colCell !== null);
        if ('error' in plan) {
          const msg: Record<DataTableError, DocsKey> = {
            'no-input': 'sheet.msg.dataTable.noInput',
            'too-small': 'sheet.msg.dataTable.tooSmall',
            'too-many': 'sheet.msg.dataTable.tooMany',
          };
          notify({
            tone: 'warning',
            title: t('sheet.msg.dataTable'),
            description: t(msg[plan.error]),
          });
          return;
        }
        // La celda de la fórmula debe ser una fórmula (si no, sustituir no cambia nada).
        const formulaRef = refOf(plan.formula);
        if (!isFormula(rawText(s.cells[formulaRef] ?? ''))) {
          notify({
            tone: 'warning',
            title: t('sheet.msg.missingFormula'),
            description: t('sheet.msg.missingFormula.detail', { ref: formulaRef }),
          });
          return;
        }
        // Motor DESECHABLE reutilizado (como la sonda de Buscar objetivo): fija las
        // entradas y lee la fórmula por cada resultado, sin tocar la hoja real.
        const eng = buildEngine(cur.model);
        const evaluate = (subs: DataTableSubs): CellValue => {
          if (rowCell && subs.row !== undefined) eng.setCell(s.name, rowCell, subs.row);
          if (colCell && subs.col !== undefined) eng.setCell(s.name, colCell, subs.col);
          return eng.getValue(s.name, formulaRef);
        };
        const read = (c: number, r: number): string => rawText(s.cells[refOf({ c, r })] ?? '');
        const results = computeDataTable(plan, read, evaluate);
        const cells = { ...s.cells };
        for (const { c, r, value } of results) {
          if (c >= MAX_COLS || r >= MAX_ROWS) continue;
          const ref = refOf({ c, r });
          const txt = formatCellValue(value);
          if (txt === '') delete cells[ref];
          else cells[ref] = escapeHtml(txt);
        }
        applyCells(cells);
        setSel({ c: rect.c1, r: rect.r1 });
        setExt({ c: rect.c2, r: rect.r2 });
        notify({
          tone: 'info',
          title: t('sheet.msg.dataTable'),
          description: t('sheet.msg.dataTable.detail', {
            count: results.length,
            ref: formulaRef,
          }),
        });
        return;
      }

      /* --- Tablas con formato (ListObject): crear, quitar, estilo y totales --- */
      if (
        cmd === 'tableadd' ||
        cmd === 'tabledel' ||
        cmd === 'tablestyle' ||
        cmd === 'tabletotals' ||
        cmd === 'tabletotalfn'
      ) {
        runTableCommand(cmd, value);
        return;
      }

      /* --- Esquema (agrupar/outline): grupos de filas o columnas de la selección. --- */
      if (cmd === 'outline') {
        let req: { axis?: unknown; op?: unknown; start?: unknown; end?: unknown; level?: unknown } =
          {};
        try {
          req = JSON.parse(value ?? '{}') as typeof req;
        } catch {
          return;
        }
        const axis = req.axis === 'col' ? 'col' : 'row';
        if (req.op === 'auto') {
          const formulas = Object.entries(s.cells).flatMap(([ref, html]) => {
            const p = isFormula(html) ? parseRangeRef(ref) : null;
            const suya = (x: string | undefined): boolean =>
              x === undefined || x.toUpperCase() === s.name.toUpperCase();
            const refs = p ? extractRefs(rawText(html)).filter((x) => suya(x.sheet)) : [];
            return p ? [{ c: p.c1, r: p.r1, refs: refs.map((x) => x.rect) }] : [];
          });
          const { rows, cols, summary } = esquemaAutomatico(formulas);
          if (rows.length + cols.length === 0) {
            notify({
              tone: 'info',
              title: t('sheet.autoOutline'),
              description: t('sheet.autoOutline.none'),
            });
            return;
          }
          const { rowGroups: _filas, colGroups: _cols, summary: _donde, ...resto } = s;
          ponHojaActiva({
            ...resto,
            ...(rows.length > 0 && { rowGroups: rows }),
            ...(cols.length > 0 && { colGroups: cols }),
            ...(summary && { summary }),
          });
          return;
        }
        const groups = (axis === 'col' ? s.colGroups : s.rowGroups) ?? [];
        if (req.op === 'side') {
          const { summary: _antes, ...resto } = s;
          if (groups.length > 0) ponHojaActiva({ ...resto, ...resumenAlOtroLado(s, axis) });
          return;
        }
        const max = axis === 'col' ? MAX_COLS : MAX_ROWS;
        const rc = rectSel(cur);
        const a = axis === 'col' ? rc.c1 : rc.r1;
        const b = axis === 'col' ? rc.c2 : rc.r2;
        let next: SheetGroup[];
        if (req.op === 'group') {
          if (a === b) {
            notify({
              tone: 'info',
              title: t('sheet.msg.pickRange'),
              description: t(
                axis === 'col' ? 'sheet.msg.pickRange.cols' : 'sheet.msg.pickRange.rows',
              ),
            });
            return;
          }
          next = addGroup(groups, a, b, max);
        } else if (req.op === 'ungroup') {
          next = removeGroup(groups, a, b);
        } else if (req.op === 'clear') {
          next = [];
        } else if (req.op === 'level') {
          const lvl = Math.trunc(Number(req.level));
          if (!Number.isInteger(lvl) || lvl < 1) return;
          next = groupsAtLevel(groups, lvl);
        } else if (req.op === 'toggle') {
          const start = Math.trunc(Number(req.start));
          const end = Math.trunc(Number(req.end));
          const level = Math.trunc(Number(req.level));
          if (![start, end, level].every((n) => Number.isInteger(n))) return;
          next = toggleGroup(groups, start, end, level);
        } else {
          return;
        }
        const patch: SheetData = { ...s };
        if (axis === 'col') {
          if (next.length > 0) patch.colGroups = next;
          else delete patch.colGroups;
        } else {
          if (next.length > 0) patch.rowGroups = next;
          else delete patch.rowGroups;
        }
        delete patch.summary;
        Object.assign(patch, posicionResumen(s.summary, patch));
        apply({
          ...cur.model,
          sheets: cur.model.sheets.map((x, i) => (i === cur.model.active ? patch : x)),
        });
        return;
      }

      /* --- Ocultar y mostrar filas o columnas sueltas (sheets/ocultas.ts): sobre la
       *     selección, sin grupo de esquema. La selección se queda donde estaba, así
       *     «Mostrar» justo después deshace lo que se acaba de ocultar. --- */
      if (cmd === 'hide') {
        let req: { axis?: unknown; op?: unknown } = {};
        try {
          req = JSON.parse(value ?? '{}') as typeof req;
        } catch {
          return;
        }
        if (req.op !== 'hide' && req.op !== 'show') return;
        const axis = req.axis === 'col' ? 'col' : 'row';
        const spans = (axis === 'col' ? s.hiddenCols : s.hiddenRows) ?? [];
        const rc = rectSel(cur);
        const a = axis === 'col' ? rc.c1 : rc.r1;
        const b = axis === 'col' ? rc.c2 : rc.r2;
        let next: SheetSpan[];
        if (req.op === 'hide') {
          const h = hideSpan(spans, a, b, axis === 'col' ? MAX_COLS : MAX_ROWS);
          if (!h) {
            notify({
              tone: 'info',
              title: t(axis === 'col' ? 'sheet.msg.hideAll.cols' : 'sheet.msg.hideAll.rows'),
            });
            return;
          }
          next = h;
        } else {
          next = showSpan(spans, a, b);
        }
        if (JSON.stringify(next) === JSON.stringify(spans)) return;
        const patch: SheetData = { ...s };
        const campo = axis === 'col' ? 'hiddenCols' : 'hiddenRows';
        if (next.length > 0) patch[campo] = next;
        else delete patch[campo];
        apply({
          ...cur.model,
          sheets: cur.model.sheets.map((x, i) => (i === cur.model.active ? patch : x)),
        });
        return;
      }

      /* --- Subtotales: el asistente entero lo decide `applySubtotals` (outline.ts),
       *     que es el mismo que usa la app nativa con los mismos vectores. Aquí solo
       *     se aplica: mover cada fila a donde dice `from` (con su formato), escribir
       *     las celdas de subtotal y poner el esquema. Con `remove`, «Quitar todos». --- */
      if (cmd === 'subtotal') {
        let req: {
          range?: unknown;
          groupCol?: unknown;
          fn?: unknown;
          cols?: unknown;
          remove?: unknown;
        } = {};
        try {
          req = JSON.parse(value ?? '{}') as typeof req;
        } catch {
          return;
        }
        const rc = parseRangeRef(typeof req.range === 'string' ? req.range : '');
        if (!rc || rc.c1 >= MAX_COLS || rc.r1 >= MAX_ROWS) return;
        const c1 = rc.c1;
        const c2 = Math.min(rc.c2, MAX_COLS - 1);
        const remove = req.remove === true;
        const groupRel = remove ? 0 : Math.trunc(Number(req.groupCol));
        const fn = remove ? 'sum' : req.fn;
        const validFns: readonly TableTotalFn[] = [
          'sum',
          'average',
          'count',
          'counta',
          'min',
          'max',
        ];
        if (!Number.isInteger(groupRel) || groupRel < 0 || groupRel > c2 - c1) return;
        if (typeof fn !== 'string' || !validFns.includes(fn as TableTotalFn)) return;
        // Columnas elegidas en «Añadir subtotal a», relativas al rango; ausente = automático.
        const cols = Array.isArray(req.cols)
          ? req.cols
              .map((x) => c1 + Math.trunc(Number(x)))
              .filter((c) => Number.isInteger(c) && c >= c1 && c <= c2)
          : undefined;
        let maxUsedRow = -1;
        for (const ref in s.cells) {
          const p = parseRangeRef(ref);
          if (p && p.r1 > maxUsedRow) maxUsedRow = p.r1;
        }
        const res = applySubtotals(
          {
            c1,
            r1: rc.r1,
            c2,
            r2: rc.r2,
            groupCol: c1 + groupRel,
            fn: fn as Exclude<TableTotalFn, 'none'>,
            ...(cols ? { cols } : {}),
            remove,
            // Basta con que quepa lo que se desplaza: por debajo de lo usado la hoja está
            // vacía, y un `rows` de un millón haría a applySubtotals recorrerlo entero.
            rows: Math.min(MAX_ROWS, Math.max(maxUsedRow, rc.r2) + 2 * (rc.r2 - rc.r1 + 1) + 3),
            maxUsedRow,
          },
          {
            raw: (c, r) => rawText(s.cells[refOf({ c, r })] ?? ''),
            key: (c, r) => cellText(cur.engine, s.name, c, r),
            isNumber: (c, r) => {
              const v = cur.engine.getValue(s.name, refOf({ c, r }));
              return typeof v === 'number' && Number.isFinite(v);
            },
            hasValue: (c, r) =>
              formatCellValue(cur.engine.getValue(s.name, refOf({ c, r }))) !== '',
          },
          {
            grand: t('sheet.total.grand'),
            total: t('sheet.total'),
            totalOf: (key) => t('sheet.total.of', { key }),
          },
        );
        if ('error' in res) {
          notify({
            tone: 'warning',
            title: t(res.error === 'no-data' ? 'sheet.msg.noData' : 'sheet.msg.noRoom'),
            description: t(
              res.error === 'no-data' ? 'sheet.msg.noDataRows' : 'sheet.msg.noRoomSubtotals',
            ),
          });
          return;
        }
        const cells: Record<string, string> = {};
        const formats: Record<string, NumFmt> = {};
        const styles: Record<string, CellStyle> = {};
        // Se recorre lo que HAY y no columna a columna: así no se queda fuera nada a la
        // derecha de la Z (antes se perdía) ni se visitan miles de columnas vacías.
        const destino = new Map<number, number>(); // fila de origen → fila nueva
        res.from.forEach((fromR, toR) => {
          if (fromR !== null) destino.set(fromR, toR);
        });
        const llevar = <T,>(src: Record<string, T> | undefined, dst: Record<string, T>): void => {
          for (const ref in src) {
            const p = parseRangeRef(ref);
            const toR = p ? destino.get(p.r1) : undefined;
            if (p && toR !== undefined) dst[refOf({ c: p.c1, r: toR })] = src[ref]!;
          }
        };
        llevar(s.cells, cells);
        llevar(s.formats, formats);
        llevar(s.styles, styles);
        for (const w of res.writes)
          cells[refOf({ c: w.c, r: w.r })] = `<b>${escapeHtml(w.text)}</b>`;
        const patch: SheetData = { ...s, cells };
        if (Object.keys(formats).length > 0) patch.formats = formats;
        else delete patch.formats;
        if (Object.keys(styles).length > 0) patch.styles = styles;
        else delete patch.styles;
        if (res.groups.length > 0)
          patch.rowGroups = res.groups; // el subtotal DEFINE el esquema
        else delete patch.rowGroups;
        delete patch.summary; // y va debajo de lo que suma
        Object.assign(patch, posicionResumen({ left: s.summary?.left }, patch));
        apply({
          ...cur.model,
          sheets: cur.model.sheets.map((x, i) => (i === cur.model.active ? patch : x)),
        });
        setSel({ c: c1, r: rc.r1 });
        setExt({ c: c2, r: res.lastRow });
        if (!remove) {
          notify({
            tone: 'info',
            title: t('sheet.msg.subtotalsCreated'),
            description: t('sheet.msg.subtotalsCreated.detail', {
              count: res.blocks,
              col: colName(c1 + groupRel),
            }),
          });
        }
        return;
      }

      /* --- Combinar y separar celdas (sheets/fusiones.ts). `center` (el botón, y lo que
       *     reciben sin valor los scripts y las macros), `merge` o `unmerge` tocan
       *     `merges`; `content` es la combinación de contenido de antes, más abajo. --- */
      if (cmd === 'merge' && value === 'unmerge') {
        const merges = separar(s.merges, range);
        if (!merges) return;
        const next: SheetData = { ...s, merges };
        if (merges.length === 0) delete next.merges; // no ensuciar el JSON persistido
        const m = cur.model;
        apply({ ...m, sheets: m.sheets.map((x, i) => (i === m.active ? next : x)) });
        return;
      }
      if (cmd === 'merge' && value !== 'content') {
        const centrar = value !== 'merge';
        const plan = combinarHoja(s, range, centrar);
        if (!plan) return;
        const f = plan.fusion;
        const hoja = cur.model.active;
        const nombre = s.name;
        // Se rehace sobre el estado de ESE momento: entre la pregunta y la respuesta la
        // hoja ha podido cambiar (otra persona, un script), y lo que se combina es lo de ahora.
        const hacer = (): void => {
          const now = stateRef.current;
          const sh = now.model.sheets[now.model.active];
          if (!sh || now.model.active !== hoja || sh.name !== nombre) return;
          if (sh.protect) {
            notifyProtected(refOf({ c: f.c1, r: f.r1 }));
            return;
          }
          const hecho = combinarHoja(sh, f, centrar);
          if (!hecho) return;
          // Un solo applySheet: celdas y combinada van en el MISMO paso de deshacer.
          applySheet({ cells: hecho.cells, merges: hecho.merges });
          setSel({ c: hecho.fusion.c1, r: hecho.fusion.r1 });
          setExt(null);
        };
        if (!combinarPierdeDatos(s.cells, f)) {
          hacer();
          return;
        }
        // Como Excel y Sheets: avisar ANTES de perder datos, y decir cómo no perderlos.
        void confirmarEnEditor({
          mensaje: t('dialog.sheet.mergeLoses', { ref: refOf({ c: f.c1, r: f.r1 }) }),
          confirmLabel: t('sheet.merge'),
          tone: 'danger',
        }).then((ok) => {
          if (ok) hacer();
        });
        return;
      }

      const cells = { ...s.cells };
      let changed = false;

      if (cmd === 'bold' || cmd === 'italic') {
        const anchor = parseCell(cells[refOf(cur.sel)] ?? '');
        const target = cmd === 'bold' ? !anchor.b : !anchor.i;
        eachRef((ref) => {
          const p = parseCell(
            sinLetraPropia(cells[ref] ?? '', cmd === 'bold' ? { b: target } : { i: target }),
          );
          if (p.inner === '') return;
          if (cmd === 'bold') p.b = target;
          else p.i = target;
          cells[ref] = renderCellHtml(p);
          changed = true;
        });
      } else if (cmd === 'align') {
        const align = value === 'center' || value === 'right' ? value : '';
        eachRef((ref) => {
          const p = parseCell(cells[ref] ?? '');
          if (p.inner === '') return;
          p.align = align;
          cells[ref] = renderCellHtml(p);
          changed = true;
        });
      } else {
        // merge con «content»: COMBINAR CONTENIDO, la de siempre —el texto del rango, unido
        // con espacios, en la celda de arriba a la izquierda, y las demás vacías—, sin
        // celda extendida. Se queda como alternativa para quien no quiere perder nada.
        if (range.c1 === range.c2 && range.r1 === range.r2) return;
        const topRef = refOf({ c: range.c1, r: range.r1 });
        const texts: string[] = [];
        let unica = '';
        eachRef((ref, c, r) => {
          const text = clipDisplay(s, cur.engine, c, r).trim();
          if (text === '') return;
          texts.push(text);
          unica = rawText(cells[ref] ?? '');
        });
        const top = parseCell(cells[topRef] ?? '');
        eachRef((ref) => {
          delete cells[ref];
        });
        // Una sola se queda como estaba, fórmula incluida; de varias, lo que se leía en ellas.
        top.inner = escapeHtml(texts.length === 1 ? unica : textoForzado(texts.join(' ')));
        const html = renderCellHtml(top);
        if (html !== '') cells[topRef] = html;
        changed = true;
        setSel({ c: range.c1, r: range.r1 });
        setExt(null);
      }
      if (changed) applyCells(cells);
    };
    lienzoDeHoja.sheetCommandHandler = run;
    return () => {
      if (lienzoDeHoja.sheetCommandHandler === run) lienzoDeHoja.sheetCommandHandler = null;
    };
  }, [t, commandActionsRef, stateRef]);

  /* ----- canal de lectura hoja→ribbon: reader + aviso en cada cambio ----- */

  useEffect(() => {
    lienzoDeHoja.sheetStateReader = (): SheetRibbonState => {
      const cur = stateRef.current;
      const s = cur.model.sheets[cur.model.active];
      const r = rectSel(cur);
      // Tabla que cubre el ancla (la última definida gana), para el panel del ribbon.
      let table: SheetTable | null = null;
      for (const t of s?.tables ?? []) {
        const rr = parseRangeRef(t.range);
        if (
          rr &&
          cur.sel.c >= rr.c1 &&
          cur.sel.c <= rr.c2 &&
          cur.sel.r >= rr.r1 &&
          cur.sel.r <= rr.r2
        ) {
          table = t;
        }
      }
      return {
        numFmt: s?.formats?.[refOf(cur.sel)] ?? { id: 'general' },
        style: s?.styles?.[refOf(cur.sel)] ?? {},
        freeze: s?.freeze ?? { cols: 0, rows: 0 },
        split: s?.split !== undefined,
        colWidth: medidaDe(s?.colWidths, cur.sel.c, CELL_W),
        rowHeight: medidaDe(s?.rowHeights, cur.sel.r, CELL_H, ALTO_MAX),
        condRules: s?.condFormats ?? [],
        validations: s?.validations ?? [],
        sparklines: s?.sparklines ?? [],
        selection: cur.ext
          ? `${refOf({ c: r.c1, r: r.r1 })}:${refOf({ c: r.c2, r: r.r2 })}`
          : refOf(cur.sel),
        autofilter: s?.autofilter != null,
        table,
        // Cada tabla externa con el rango actual de su SheetTable enlazada (para
        // el gestor y el refresco). O(externas × tablas): ambas son pocas.
        externalTables: (s?.externalTables ?? []).map((e) => ({
          ...e,
          range: (s?.tables ?? []).find((t) => t.name === e.table)?.range ?? '',
        })),
        protectedSheet: s?.protect != null,
        protectHasPassword: !!s?.protect?.hasPassword,
        protectRanges: (s?.protect?.ranges ?? []).map((g) => g.ref),
        protectedWorkbook: cur.model.protect != null,
        protectWorkbookHasPassword: !!cur.model.protect?.hasPassword,
        scenarios: s?.scenarios ?? [],
        pivots: s?.pivots ?? [],
        pivotAt:
          (s?.pivots ?? []).find((p) => {
            const rr = parseRangeRef(p.range ?? p.anchor);
            return (
              rr &&
              cur.sel.c >= rr.c1 &&
              cur.sel.c <= rr.c2 &&
              cur.sel.r >= rr.r1 &&
              cur.sel.r <= rr.r2
            );
          }) ?? null,
        names: cur.model.names ?? [],
        sheetNames: cur.model.sheets.map((x) => x.name),
        activeSheet: s?.name ?? '',
        painter: cur.brocha !== null,
        showFormulas: cur.vistaHoja.formulas,
        crosshair: cur.vistaHoja.cruz,
        breakView: cur.vistaHoja.saltos,
        breaks: {
          row: s?.print?.rowBreaks?.includes(cur.sel.r + 1) ?? false,
          col: s?.print?.colBreaks?.includes(cur.sel.c + 1) ?? false,
          any: !!(s?.print?.rowBreaks ?? s?.print?.colBreaks),
        },
        gridlines: !s?.hideGrid,
        headings: !s?.hideHeadings,
        hiddenSheets: cur.model.sheets.flatMap((x, index) =>
          x.hidden ? [{ index, name: x.name }] : [],
        ),
        canHideSheet: opcionesDePestana(cur.model, cur.model.active, cur.ctx.soloLectura).ocultar,
        tracing: cur.rastreo?.model === cur.model,
        watching: cur.vigilando,
        outline: {
          rows: !!s?.rowGroups?.length,
          cols: !!s?.colGroups?.length,
          above: !!s?.summary?.above,
          left: !!s?.summary?.left,
        },
      };
    };
    /** Última columna y fila que merece la pena leer de una hoja: la extensión, o lo
     *  usado de esa hoja si llega más lejos. Más allá de las dos todo está vacío, y un
     *  rango de columna entera no puede recorrer un millón de filas. */
    const tope = (sheetName: string): { c: number; r: number } => {
      const cur = stateRef.current;
      const u = cur.engine.usedRange(sheetName);
      return { c: Math.max(cur.cols, u.maxCol + 1) - 1, r: Math.max(cur.rows, u.maxRow + 1) - 1 };
    };
    lienzoDeHoja.sheetGridReader = (range: string): string[][] | null => {
      const cur = stateRef.current;
      const rr = parseRangeRef(range);
      const s = cur.model.sheets[cur.model.active];
      if (!rr || !s) return null;
      const out: string[][] = [];
      const max = tope(s.name);
      for (let r = rr.r1; r <= Math.min(rr.r2, max.r); r++) {
        const row: string[] = [];
        for (let c = rr.c1; c <= Math.min(rr.c2, max.c); c++) {
          row.push(formatCellValue(cur.engine.getValue(s.name, refOf({ c, r }))));
        }
        out.push(row);
      }
      return out;
    };
    lienzoDeHoja.sheetNameReader = (): string | null => {
      const cur = stateRef.current;
      return cur.model.sheets[cur.model.active]?.name ?? null;
    };
    lienzoDeHoja.sheetCsvReader = () => {
      const cur = stateRef.current;
      const s = cur.model.sheets[cur.model.active];
      if (!s) return null;
      // Desde A1, como Excel y Sheets: las filas y columnas vacías de delante también
      // cuentan, o el CSV no volvería a caer en su sitio al importarlo.
      let ultC = -1;
      let ultR = -1;
      for (const ref of Object.keys(s.cells)) {
        const rr = parseRangeRef(ref);
        if (!rr || (s.cells[ref] ?? '') === '') continue;
        ultC = Math.max(ultC, rr.c1);
        ultR = Math.max(ultR, rr.r1);
      }
      const filas: string[][] = [];
      for (let r = 0; r <= ultR; r++) {
        const fila: string[] = [];
        for (let c = 0; c <= ultC; c++) fila.push(clipDisplay(s, cur.engine, c, r));
        filas.push(fila);
      }
      return { hoja: s.name, filas };
    };
    lienzoDeHoja.sheetValueReader = (range: string, sheet?: string): CellValue[][] | null => {
      const cur = stateRef.current;
      const rr = parseRangeRef(range);
      const s = sheet
        ? cur.model.sheets.find((x) => x.name === sheet)
        : cur.model.sheets[cur.model.active];
      if (!rr || !s) return null;
      const out: CellValue[][] = [];
      const max = tope(s.name);
      for (let r = rr.r1; r <= Math.min(rr.r2, max.r); r++) {
        const row: CellValue[] = [];
        for (let c = rr.c1; c <= Math.min(rr.c2, max.c); c++) {
          row.push(cur.engine.getValue(s.name, refOf({ c, r })));
        }
        out.push(row);
      }
      return out;
    };
    lienzoDeHoja.sheetProbeReader = (targetRef: string, varRef: string): GoalSeekProbeResult => {
      const cur = stateRef.current;
      const s = cur.model.sheets[cur.model.active];
      if (!s) return { ok: false, reason: 'no-sheet' };
      const tRect = parseRangeRef(targetRef);
      const vRect = parseRangeRef(varRef);
      if (!tRect || tRect.c1 !== tRect.c2 || tRect.r1 !== tRect.r2)
        return { ok: false, reason: 'bad-target' };
      if (!vRect || vRect.c1 !== vRect.c2 || vRect.r1 !== vRect.r2)
        return { ok: false, reason: 'bad-var' };
      const targetCell = A1(tRect.c1, tRect.r1);
      const varCell = A1(vRect.c1, vRect.r1);
      // La celda objetivo debe ser fórmula (si no, mover la variable no la cambia);
      // la variable debe ser un valor (una fórmula no se puede tantear). Criterio Excel.
      if (!isFormula(rawText(s.cells[targetCell] ?? '')))
        return { ok: false, reason: 'target-not-formula' };
      if (isFormula(rawText(s.cells[varCell] ?? '')))
        return { ok: false, reason: 'var-is-formula' };
      // Motor DESECHABLE clonado del modelo actual: el solver fija la variable
      // cuantas veces quiera sin tocar el motor vivo ni la hoja. Refs con «.» decimal.
      const probeEngine = buildEngine(cur.model);
      const cv = probeEngine.getValue(s.name, varCell);
      const current = typeof cv === 'number' && Number.isFinite(cv) ? cv : 0;
      const f = (x: number): number | null => {
        probeEngine.setCell(s.name, varCell, String(x));
        const v = probeEngine.getValue(s.name, targetCell);
        return typeof v === 'number' && Number.isFinite(v) ? v : null;
      };
      return { ok: true, probe: { f, current } };
    };
    lienzoDeHoja.sheetSolverReader = (
      targetRef: string,
      varRefs: string[],
      cons: SolverConstraintRef[],
    ): SolverProbeResult => {
      const cur = stateRef.current;
      const s = cur.model.sheets[cur.model.active];
      if (!s) return { ok: false, reason: 'no-sheet' };
      // Objetivo = una celda con fórmula (como Buscar objetivo).
      const targetCell = singleCellRef(targetRef);
      if (!targetCell) return { ok: false, reason: 'bad-target' };
      if (!isFormula(rawText(s.cells[targetCell] ?? '')))
        return { ok: false, reason: 'target-not-formula' };
      // Variables = celdas (valor, no fórmula); al menos una.
      if (varRefs.length === 0) return { ok: false, reason: 'no-vars' };
      const varCells: string[] = [];
      for (const v of varRefs) {
        const cell = singleCellRef(v);
        if (!cell) return { ok: false, reason: 'bad-var' };
        if (isFormula(rawText(s.cells[cell] ?? ''))) return { ok: false, reason: 'var-is-formula' };
        varCells.push(cell);
      }
      // Restricciones: LHS = celda; RHS = número (es-ES) o celda, clasificado con la
      // CELDA primero (classifyConstraintRhs) —parseEsNumber('D3') daría 3, la fila—.
      // Se resuelven en cada evaluación (el RHS-celda puede depender de las variables).
      const resolved: { lhsCell: string; rhsNum: number | null; rhsCell: string | null }[] = [];
      for (const c of cons) {
        const lhsCell = singleCellRef(c.lhs);
        if (!lhsCell) return { ok: false, reason: 'bad-constraint' };
        const rhs = classifyConstraintRhs(c.rhs);
        if (!rhs) return { ok: false, reason: 'bad-constraint' };
        resolved.push({ lhsCell, rhsNum: rhs.num, rhsCell: rhs.cell });
      }
      // Motor DESECHABLE clonado (como la sonda de Buscar objetivo / tabla de datos):
      // fija las variables y lee objetivo + restricciones sin tocar la hoja real.
      const probeEngine = buildEngine(cur.model);
      const numAt = (ref: string): number | null => {
        const v = probeEngine.getValue(s.name, ref);
        return typeof v === 'number' && Number.isFinite(v) ? v : null;
      };
      const current = varCells.map((cell) => numAt(cell) ?? 0);
      const evaluate: SolverEvaluate = (x) => {
        for (let i = 0; i < varCells.length; i++)
          probeEngine.setCell(s.name, varCells[i]!, String(x[i] ?? 0));
        return {
          objective: numAt(targetCell),
          constraints: resolved.map((r) => ({
            lhs: numAt(r.lhsCell),
            rhs: r.rhsNum !== null ? r.rhsNum : numAt(r.rhsCell!),
          })),
        };
      };
      return { ok: true, probe: { evaluate, current } };
    };
    return () => {
      lienzoDeHoja.sheetStateReader = null;
      lienzoDeHoja.sheetGridReader = null;
      lienzoDeHoja.sheetValueReader = null;
      lienzoDeHoja.sheetNameReader = null;
      lienzoDeHoja.sheetCsvReader = null;
      lienzoDeHoja.sheetProbeReader = null;
      lienzoDeHoja.sheetSolverReader = null;
    };
  }, [stateRef]);

  useEffect(() => {
    for (const fn of lienzoDeHoja.sheetStateListeners) fn();
  }, [model, sel.c, sel.r, ext, brocha, vistaHoja, rastreo]);

  /* ----- carga por época (contrato §7): parse inválido → modelo vacío + toast ----- */

  /** Ya se ha enseñado el libro: lo que llegue después es lo de otra persona, o una versión
   *  restaurada, y quien mira sigue donde estaba. */
  const cargadoRef = useRef(false);
  const recargarRef = useUltimo((nuevo: SheetModel, conContenido: boolean): void => {
    const { model: antes, sel: p, ext: q, editing: abierta } = stateRef.current;
    const i = cargadoRef.current ? mismaHoja(antes, nuevo) : -1;
    cargadoRef.current = conContenido;
    setEspecial(null);
    const vieja = antes.sheets[antes.active];
    if (i < 0 || !vieja) {
      stateRef.current.model = nuevo;
      setModel(nuevo);
      setSel({ c: 0, r: 0 });
      setExt(null);
      ponEdicion(null);
      setFilterCol(null); // el autofiltro se persiste; solo se cierra su desplegable
      return;
    }
    const next = { ...nuevo, active: i };
    const hoja = next.sheets[i]!;
    const alli = mismaCelda(vieja, hoja, p);
    const movida = alli.c !== p.c || alli.r !== p.r;
    const el = abierta && movida ? cellEl(p) : null;
    stateRef.current.model = next;
    setModel(next);
    setSel(alli);
    setExt(q && mismaCelda(vieja, hoja, q));
    if (fxPendienteRef.current) fxPendienteRef.current.pos = alli;
    if (el) {
      // Han insertado o quitado filas por encima de la celda que se está escribiendo: se
      // guarda donde ha ido a parar, y se cierra.
      const ref = refOf(alli);
      const { html, formato } = escribirHtml(
        el.innerHTML,
        hoja.cells[ref] ?? '',
        hoja.formats?.[ref],
      );
      if (html !== (hoja.cells[ref] ?? '')) escribirEn(alli, html, formato);
      ponEdicion(null);
      endFx();
      gridRef.current?.focus();
    }
  });

  const loadRef = useUltimo({ content: ctx.content, notify });
  const perdidasDichasRef = useRef(false); // una vez al abrir, no con cada cambio que llega

  useEffect(() => {
    const latest = loadRef.current;
    let next = emptyModel();
    if (latest.content) {
      try {
        const parsed = JSON.parse(latest.content) as SheetModel | null;
        if (parsed && Array.isArray(parsed.sheets) && parsed.sheets.length > 0) {
          const bookProtect = sanitizeWorkbookProtection(parsed.protect);
          const names = sanitizeNames(parsed.names);
          next = conActivaVisible({
            active: clamp(Math.trunc(Number(parsed.active) || 0), 0, parsed.sheets.length - 1),
            sheets: conIdsDeHoja(parsed.sheets.map((s, i) => sanitizeSheet(s, i))),
            ...(bookProtect ? { protect: bookProtect } : {}),
            ...(names ? { names } : {}),
            ...perdidasDe(parsed),
          });
        } else {
          latest.notify({
            tone: 'warning',
            title: t('sheet.msg.readFailed'),
            description: t('sheet.msg.readFailed.detail'),
          });
        }
      } catch {
        latest.notify({
          tone: 'warning',
          title: t('sheet.msg.readFailed'),
          description: t('sheet.msg.readFailed.detail'),
        });
      }
    }
    recargarRef.current(next, latest.content !== '');
    if (next.lost && !perdidasDichasRef.current) {
      perdidasDichasRef.current = true;
      latest.notify({
        tone: 'warning',
        title: t('sheet.lost.title'),
        description: t('sheet.lost.detail', {
          what: formatList(
            regionHoja().idioma as Locale,
            next.lost.map((x) => t(`sheet.lost.${x}`)),
          ),
        }),
      });
    } else if (next.macros && !perdidasDichasRef.current) {
      perdidasDichasRef.current = true;
      latest.notify({
        tone: 'info',
        title: t('sheet.macros.title'),
        description: t('sheet.macros.detail'),
      });
    }
  }, [ctx.contentEpoch, t, loadRef, recargarRef]);

  /* ----- estadísticas (§7.1) y limpieza del root de exec ----- */

  const reportStats = ctx.reportStats;
  // De las que se ven: contar las ocultas diría que falta alguna en la barra.
  const aLaVista = hojasVisibles(model);
  const pages = aLaVista.length;
  const page = aLaVista.indexOf(model.active) + 1;
  useEffect(() => {
    reportStats({ pages, page });
  }, [pages, page, reportStats]);

  useEffect(() => () => setEditorRoot(null), []);

  /* ----- «Buscar» del carril sobre las celdas de la hoja (sheets/search.ts) ----- */

  const searchRef = useRef<{ matches: SheetMatch[]; q: string; opts: OpcionesHoja }>({
    matches: [],
    q: '',
    opts: {},
  });
  // Las celdas con coincidencias, que se pintan de amarillo como el folio.
  const [searchHits, setSearchHits] = useState<ReadonlySet<string>>(() => new Set());
  const setMatches = (ms: SheetMatch[]): void => {
    searchRef.current.matches = ms;
    const hits = hitCells(ms);
    setSearchHits((prev) =>
      prev.size === hits.size && [...hits].every((k) => prev.has(k)) ? prev : hits,
    );
  };
  // Sin dependencias a propósito: cada render deja el objetivo con SUS filas ocultas
  // y su protección, y el panel lo pide al pulsar; nunca se queda con uno viejo.
  useEffect(() => {
    const LIMITE = 500;
    /** Las de una hoja, por su índice. */
    const enHoja = (i: number, quedan: number): SheetMatch[] => {
      const cur = stateRef.current;
      const s = cur.model.sheets[i];
      if (!s || quedan <= 0) return [];
      const { q, opts } = searchRef.current;
      const ocultas = i === cur.model.active ? { filas: hidden, cols: hiddenCols } : ocultasDe(s);
      return sheetMatches(
        s.cells,
        q,
        opts,
        (ref) => textoDeEdicion(s.cells[ref] ?? '', s.formats?.[ref]),
        (c, r, ref) =>
          ocultas.filas.has(r) ||
          ocultas.cols.has(c) ||
          !canSelectAt({ c, r }, i) ||
          (isFormulaHidden(!!s.protect, s.styles?.[ref]) && isFormula(s.cells[ref] ?? '')),
        quedan,
      );
    };
    const findNow = (): SheetMatch[] => {
      const m = stateRef.current.model;
      const { q, opts } = searchRef.current;
      if (!opts.libro) return enHoja(m.active, LIMITE);
      const out: SheetMatch[] = [];
      if (q === '') return out;
      // Las ocultas no: no se podría ir a lo encontrado, y su dueño no espera que asomen.
      for (const hoja of hojasVisibles(m)) {
        for (const x of enHoja(hoja, LIMITE - out.length)) out.push({ ...x, hoja });
      }
      return out;
    };
    const badValue = (dv: DataValidation, ref: string): void => {
      notify({
        tone: 'warning',
        title: dv.errorTitle || t('sheet.msg.badValue'),
        description: validationMessage(dv, ref),
      });
    };
    const goTo = (i: number): void => {
      const m = searchRef.current.matches[i];
      if (!m) return;
      if (m.hoja !== undefined) switchSheet(m.hoja);
      select({ c: m.c, r: m.r }, false);
      revelarRef.current = true;
    };
    setSearchTarget({
      find: (q, opts) => {
        searchRef.current = { matches: [], q, opts };
        setMatches(findNow());
        return searchRef.current.matches.length;
      },
      count: () => searchRef.current.matches.length,
      goTo,
      where: (i) => {
        const hoja = searchRef.current.matches[i]?.hoja;
        return hoja === undefined ? '' : (stateRef.current.model.sheets[hoja]?.name ?? '');
      },
      editable: () => !ctx.soloLectura,
      replace: (i, by) => {
        const st = searchRef.current;
        const fresh = findNow();
        const m = fresh[i];
        const vieja = !sameMatch(m, st.matches[i]);
        st.matches = fresh;
        if (ctx.soloLectura || vieja || !m) return 0; // no se escribe con una búsqueda vieja
        if (m.hoja !== undefined) switchSheet(m.hoja);
        const cur = stateRef.current;
        const s = cur.model.sheets[cur.model.active];
        if (!s) return 0;
        const ref = refOf(m);
        select({ c: m.c, r: m.r }, false);
        let after = m.end; // si no se escribe, se pasa igual a la siguiente
        const antes = s.cells[ref] ?? '';
        const fmt = s.formats?.[ref];
        const texto = splice(textoDeEdicion(antes, fmt), m.start, m.end, by);
        const { html, formato } = escribirTexto(texto, antes, fmt);
        if (!canEditAt(m)) notifyProtected(ref);
        else if (html === antes || escribirEn(m, html, formato)) after = m.start + by.length;
        setMatches(findNow());
        return nextFrom(st.matches, m.c, m.r, after, m.hoja);
      },
      replaceAll: (by) => {
        const st = searchRef.current;
        st.matches = findNow();
        const m = stateRef.current.model;
        if (ctx.soloLectura) return;
        const sheets = [...m.sheets];
        let changed = false;
        let warned = false; // lo que no se puede escribir se avisa UNA vez
        const leido = (x: SheetMatch): string => {
          const s = m.sheets[x.hoja ?? m.active];
          return textoDeEdicion(s?.cells[refOf(x)] ?? '', s?.formats?.[refOf(x)]);
        };
        for (const p of replaceAllPlan(st.matches, leido, by)) {
          const hoja = p.hoja ?? m.active;
          const s = m.sheets[hoja]!;
          const ref = refOf(p);
          const antes = s.cells[ref] ?? '';
          const { html, formato } = escribirTexto(p.text, antes, s.formats?.[ref]);
          if (html === antes) continue; // nada que escribir
          const raw = rawText(html);
          const dv = validationOf(s, p.c, p.r);
          const locked = !canEditAt(p, hoja);
          if (
            locked ||
            (dv?.strict &&
              !validateValue(dv, valorTecleado(p, raw, hoja), () =>
                dvFormulaOk(dv, p.c, p.r, raw, hoja),
              ))
          ) {
            if (!warned && locked) notifyProtected(ref);
            else if (!warned && dv) badValue(dv, ref);
            warned = true;
            continue;
          }
          if (sheets[hoja] === s) sheets[hoja] = { ...s, cells: { ...s.cells } };
          const nueva = sheets[hoja]!;
          if (html === '') delete nueva.cells[ref];
          else nueva.cells[ref] = html;
          if (formato) nueva.formats = { ...nueva.formats, [ref]: formato };
          changed = true;
        }
        if (changed) apply({ ...m, sheets }); // UN paso de deshacer, también en varias hojas
        setMatches(findNow());
      },
    });
  });
  useEffect(() => () => setSearchTarget(null), []);

  /* ----- barra de fórmulas: refleja la celda ancla; Enter escribe y baja ----- */

  useEffect(() => {
    if (fxPendienteRef.current) return; // lo que se está escribiendo no lo pisa un cambio de otro
    const ref = refOf(sel);
    const raw = sheet.cells[ref] ?? '';
    // Con la hoja protegida, una celda `hidden` no revela su fórmula en la barra.
    if (isFormulaHidden(!!sheet.protect, sheet.styles?.[ref]) && isFormula(raw)) setFx('');
    else setFx(textoDeEdicion(raw, sheet.formats?.[ref]));
  }, [sel, sheet, conNombres]);

  /** Ajusta el fondo tintado al desplazamiento del campo: horizontal en el `<input>`,
   *  vertical en el `<textarea>` de la barra desplegada. */
  const syncBackdropScroll = (): void => {
    if (fxBackdropRef.current && fxInputRef.current) {
      fxBackdropRef.current.scrollLeft = fxInputRef.current.scrollLeft;
      fxBackdropRef.current.scrollTop = fxInputRef.current.scrollTop;
    }
  };

  /** Despliega o recoge la barra fx. */
  const alternarFxDesplegada = (): void => {
    const v = !fxDesplegada;
    setFxDesplegada(v);
    recordarFxDesplegada(v);
  };

  /* Coloca el cursor de la barra fx tras un cambio programático (aceptar
   * autocompletado, insertar ref, F4); en el tecleo normal no hay pendiente. */
  useLayoutEffect(() => {
    const c = pendingBarCaretRef.current;
    if (c !== null && fxInputRef.current) {
      fxInputRef.current.focus();
      fxInputRef.current.setSelectionRange(c, c);
      pendingBarCaretRef.current = null;
      syncBackdropScroll();
    }
  });

  const onFxInput = (e: TargetedEvent<HTMLTextAreaElement>): void => {
    const el = e.currentTarget;
    const v = el.value;
    setFx(v);
    fxPendienteRef.current = { pos: stateRef.current.sel, texto: v };
    setAcDismissed(false);
    setAcIndex(0);
    refInsertRef.current = null;
    if (v.startsWith('='))
      setFxEdit({ surface: 'bar', text: v, caret: el.selectionStart ?? v.length });
    else setFxEdit(null);
    syncBackdropScroll();
  };

  /** Foco o movimiento del cursor en la barra: arranca/actualiza la UX de fórmula.
   *  Solo si el input sigue enfocado (evita reabrirla tras confirmar y saltar). */
  const onFxCaret = (e: TargetedEvent<HTMLTextAreaElement>): void => {
    const el = e.currentTarget;
    if (document.activeElement !== el || !el.value.startsWith('=')) return;
    // Celda bloqueada (hoja protegida): la barra es de solo lectura; no arranca la
    // UX de edición de fórmula (ni point-and-click sobre una barra que no se escribe).
    if (!canEditAt(stateRef.current.sel)) return;
    refInsertRef.current = null;
    setFxEdit({ surface: 'bar', text: el.value, caret: el.selectionStart ?? el.value.length });
  };

  const [fxFocused, setFxFocused] = useState(false);

  /** Salir de la barra escribe lo que hubiera en ella, como salir de una celda. */
  const onFxBlur = (): void => {
    setFxFocused(false);
    escribirDeLaBarra();
    if (fxEditRef.current?.surface === 'bar') endFx();
  };

  /** Pasa a su celda lo escrito en la barra. False si no se ha podido, y vuelve lo que había. */
  const escribirDeLaBarra = (): boolean => {
    const p = fxPendienteRef.current;
    fxPendienteRef.current = null;
    const { model: m } = stateRef.current;
    const s = m.sheets[m.active];
    if (!p || !s) return true;
    const ref = refOf(p.pos);
    const antes = s.cells[ref] ?? '';
    const { html, formato } = escribirTexto(p.texto, antes, s.formats?.[ref]);
    if (html === antes || escribirEn(p.pos, html, formato)) return true;
    setFx(textoDeEdicion(antes, s.formats?.[ref]));
    return false;
  };

  const commitFxBar = (dir: 1 | -1 = 1): void => {
    const cur = stateRef.current;
    const s = cur.model.sheets[cur.model.active];
    if (!s) return;
    const ref = refOf(cur.sel);
    if (!canEditAt(cur.sel)) {
      notifyProtected(ref);
      return;
    }
    if (!escribirDeLaBarra()) return;
    endFx();
    setFxFocused(false);
    if (!avanzarEnSeleccion('vertical', dir)) move(0, dir, false);
    gridRef.current?.focus();
  };

  const cancelFxBar = (): void => {
    const cur = stateRef.current;
    const s = cur.model.sheets[cur.model.active];
    const ref = refOf(cur.sel);
    fxPendienteRef.current = null;
    setFx(s ? textoDeEdicion(s.cells[ref] ?? '', s.formats?.[ref]) : '');
    endFx();
    setFxFocused(false);
    fxInputRef.current?.blur();
    gridRef.current?.focus();
  };

  const onFxKeyDown = (e: KeyboardEvent): void => {
    const fe = fxEditRef.current;
    if (fe?.surface === 'bar') {
      const ac = acAt(fe.text, fe.caret);
      const acOpen = !!ac && !acDismissed;
      if (acOpen && (e.key === 'ArrowDown' || e.key === 'ArrowUp')) {
        e.preventDefault();
        const n = ac.items.length;
        setAcIndex((i) => (e.key === 'ArrowDown' ? (i + 1) % n : (i - 1 + n) % n));
        return;
      }
      if (acOpen && (e.key === 'Enter' || e.key === 'Tab')) {
        e.preventDefault();
        const it = ac.items[Math.min(acIndex, ac.items.length - 1)];
        if (it) acceptAc('bar', it);
        return;
      }
      if (acOpen && e.key === 'Escape') {
        e.preventDefault();
        setAcDismissed(true);
        return;
      }
      if (e.key === 'F4') {
        e.preventDefault();
        doF4('bar');
        return;
      }
    }
    if (e.key === 'Escape') {
      e.preventDefault();
      cancelFxBar();
      return;
    }
    if (e.key !== 'Enter' || e.isComposing) return;
    e.preventDefault();
    if (e.altKey) {
      // Alt+Intro abre otra línea.
      const el = e.currentTarget as HTMLTextAreaElement;
      const i = el.selectionStart;
      applyFxText('bar', `${el.value.slice(0, i)}\n${el.value.slice(el.selectionEnd)}`, i + 1);
    } else commitFxBar(e.shiftKey ? -1 : 1);
  };

  /* ----- eventos delegados de la rejilla (2600 celdas sin closures por celda) ----- */

  const onGridMouseDown = (e: MouseEvent): void => {
    // El botón secundario no selecciona, ni señala referencias de una fórmula, ni arrastra:
    // lo suyo es el menú contextual (`onGridContextMenu`), que decide qué seleccionar.
    if (e.button === 2) return;
    const target = e.target as HTMLElement;
    // Los botones que viven DENTRO de la rejilla (esquema, filtro, validación) no
    // son superficie de selección: sin este corte, pulsar el filtro de una columna
    // seleccionaría además la columna entera que hay debajo del desplegable.
    // Lo mismo el chip de un enlace: es un <a> que abre su destino, no una celda.
    if (target.closest('button, a[href]')) return;
    // El asa de medida de una cabecera tiene su propio gesto (arrastrar/doble clic).
    if (target.closest('[data-asa-medida]')) return;
    const el = target.closest<HTMLElement>('[data-ref]');
    const cur = stateRef.current;
    const fe = fxEditRef.current;
    // Point-and-click sobre CABECERAS: con una fórmula en edición lista para una
    // ref, clicar una cabecera de COLUMNA inserta la columna entera (A:A) y una de
    // FILA la fila entera (1:1); arrastrar por varias extiende (A:C / 1:3).
    if (!el && fe && fe.text.startsWith('=') && pickReady(fe)) {
      const colHead = target.closest<HTMLElement>('[data-colhead]');
      const rowHead = colHead ? null : target.closest<HTMLElement>('[data-rowhead]');
      if (colHead) {
        e.preventDefault(); // no robar el foco del editor ni cambiar la selección
        const c = Number(colHead.dataset['colhead']);
        pickDragRef.current = { anchor: { c, r: cur.sel.r }, kind: 'col' };
        insertHeaderRef(fe, 'col', c, c);
        return;
      }
      if (rowHead) {
        e.preventDefault();
        const r = Number(rowHead.dataset['rowhead']);
        pickDragRef.current = { anchor: { c: cur.sel.c, r }, kind: 'row' };
        insertHeaderRef(fe, 'row', r, r);
        return;
      }
    }
    if (!el) {
      // Cabeceras y esquina: clicar una cabecera selecciona la COLUMNA o la FILA
      // entera, y la esquina la hoja completa (gesto de Excel y de Numbers).
      // Arrastrar por las cabeceras extiende a varias. Sin esto, dar formato a una
      // columna obligaba a arrastrar —o a Mayús+clic— sobre sus 100 celdas.
      const colHead = target.closest<HTMLElement>('[data-colhead]');
      const rowHead = target.closest<HTMLElement>('[data-rowhead]');
      const corner = target.closest<HTMLElement>('[data-selectall]');
      if (!colHead && !rowHead && !corner) return;
      e.preventDefault();
      commitOpenEdit();
      if (corner) {
        setSel({ c: 0, r: 0 });
        setExt({ c: nCols - 1, r: nRows - 1 });
      } else if (colHead) {
        // Mayús+clic extiende desde la columna ancla; el ancla baja a la fila 1
        // para que el rango cubra las columnas ENTERAS y no medio rectángulo.
        const c = Number(colHead.dataset['colhead']);
        setSel({ c: e.shiftKey ? cur.sel.c : c, r: 0 });
        setExt({ c, r: nRows - 1 });
        selDragRef.current = 'col';
      } else if (rowHead) {
        const r = Number(rowHead.dataset['rowhead']);
        setSel({ c: 0, r: e.shiftKey ? cur.sel.r : r });
        setExt({ c: nCols - 1, r });
        selDragRef.current = 'row';
      }
      gridRef.current?.focus();
      return;
    }
    const pos = posOf(el);
    // Point-and-click: editando una fórmula que ESPERA (o acaba de insertar) una
    // referencia, un clic en la rejilla la inserta y la fórmula SIGUE en edición.
    const canPick =
      !!fe &&
      fe.text.startsWith('=') &&
      !(fe.surface === 'cell' && refOf(pos) === refOf(cur.sel)) && // no la propia celda en edición
      pickReady(fe);
    if (canPick && fe) {
      e.preventDefault(); // no robar el foco del editor ni cambiar la selección
      // Mayús+clic extiende la ref recién insertada desde su ancla (rango); si no
      // hay ninguna pendiente (el usuario tecleó), ancla aquí como un clic normal.
      const anchor =
        e.shiftKey && refInsertRef.current && pickAnchorRef.current ? pickAnchorRef.current : pos;
      pickAnchorRef.current = anchor;
      pickFocusRef.current = pos;
      pickDragRef.current = { anchor };
      insertRefFromPick(fe, anchor, pos);
      return;
    }
    if (editing && refOf(pos) === refOf(sel)) return; // caret libre en la celda en edición
    // Ctrl/⌘+clic sobre un enlace lo abre (como en Excel y Sheets); el clic solo, selecciona,
    // para poder seguir editando la celda sin salir disparado a otra pestaña.
    if ((e.ctrlKey || e.metaKey) && !e.shiftKey && !e.altKey) {
      const href = enlaceEn(pos.c, pos.r);
      if (href) {
        e.preventDefault();
        commitOpenEdit();
        if (canSelectAt(pos)) select(pos, false);
        gridRef.current?.focus(); // las flechas siguen en la rejilla al volver de la pestaña
        abrirEnlace(href);
        return;
      }
    }
    e.preventDefault(); // clic = seleccionar; el foco (y el caret) llegan con doble clic
    commitOpenEdit();
    if (!canSelectAt(pos)) {
      // Hoja protegida sin «seleccionar celdas»: la celda bloqueada no se selecciona.
      gridRef.current?.focus();
      return;
    }
    select(pos, e.shiftKey);
    selDragRef.current = 'cell'; // clic y arrastrar = marcar rango (§ gesto de toda hoja)
    gridRef.current?.focus();
    // La casilla se marca con el clic en su dibujo; con el dedo, que no apunta a 16 px, en
    // cualquier punto de la celda.
    if (!e.shiftKey && !brocha && esCasilla(pos.c, pos.r)) {
      if (dedo || target.closest('[data-casilla]')) alternarCasilla([pos]);
    }
  };

  /** Marca o desmarca esas casillas: lo que hace también Espacio. */
  const alternarCasilla = (celdas: readonly Pos[]): void => {
    const cur = stateRef.current;
    const s = cur.model.sheets[cur.model.active];
    if (!s || ctx.soloLectura) return;
    const libres = celdas.filter((p) => canEditAt(p) && !isFormula(s.cells[refOf(p)] ?? ''));
    if (libres.length === 0) {
      if (celdas[0] && !canEditAt(celdas[0])) notifyProtected(refOf(celdas[0]));
      return;
    }
    const cells = alternarCasillas(s, libres);
    anotarCambio(cells, s.cells, libres.map(refOf));
    applyCells(cells);
  };

  /** Las casillas de la selección, sin lo que no se ve. */
  const casillasElegidas = (): Pos[] => {
    const out: Pos[] = [];
    if (!hayCasillas) return out;
    const rc = sinCola(rect, usado.maxCol, usado.maxRow);
    for (let r = rc.r1; r <= rc.r2; r++) {
      if (hidden.has(r)) continue;
      for (let c = rc.c1; c <= rc.c2; c++) {
        if (!hiddenCols.has(c) && esCasilla(c, r)) out.push({ c, r });
      }
    }
    return out;
  };

  /** Cierra la edición abierta confirmando la celda (clic fuera de ella). */
  const commitOpenEdit = (): void => {
    if (!stateRef.current.editing) return;
    const prev = cellEl(stateRef.current.sel);
    if (prev) commitCell(stateRef.current.sel, prev);
    ponEdicion(null);
    endFx();
  };

  /** Arrastre de point-and-click: extiende el rango insertado hasta la celda bajo el
   *  puntero. Con arrastre por cabeceras (`kind`), extiende la columna/fila entera
   *  (la posición geométrica bajo el puntero da el eje; el otro se ignora). */
  const onGridMouseMove = (e: MouseEvent): void => {
    // Arrastre de SELECCIÓN: clic y arrastrar marca el rango, que es como se
    // selecciona en cualquier hoja de cálculo. Si se suelta el botón fuera de la
    // rejilla no llega el mouseup, así que el propio `buttons` cierra el arrastre.
    const sd = selDragRef.current;
    if (sd) {
      if (e.buttons === 0) {
        selDragRef.current = null;
        return;
      }
      const p = posFromPoint(e.clientX, e.clientY);
      if (!p) return;
      const cur = stateRef.current;
      const to =
        sd === 'col' ? { c: p.c, r: nRows - 1 } : sd === 'row' ? { c: nCols - 1, r: p.r } : p;
      if (sd === 'cell' && !canSelectAt(to)) return;
      if (cur.ext && cur.ext.c === to.c && cur.ext.r === to.r) return; // sin cambio: sin re-render
      // Volver sobre la celda ancla deshace el rango: si no, un temblor del ratón
      // dejaba «B2:B2» en la barra de referencia y el resumen de selección abierto.
      setExt(sd === 'cell' && to.c === cur.sel.c && to.r === cur.sel.r ? null : to);
      return;
    }
    const drag = pickDragRef.current;
    if (!drag) return;
    const fe = fxEditRef.current;
    if (!fe) return;
    if (drag.kind) {
      const p = posFromPoint(e.clientX, e.clientY);
      if (p)
        insertHeaderRef(
          fe,
          drag.kind,
          drag.kind === 'col' ? drag.anchor.c : drag.anchor.r,
          drag.kind === 'col' ? p.c : p.r,
        );
      return;
    }
    const el = (e.target as HTMLElement).closest<HTMLElement>('[data-ref]');
    const pos = el ? posOf(el) : posFromPoint(e.clientX, e.clientY);
    if (pos) {
      pickFocusRef.current = pos;
      insertRefFromPick(fe, drag.anchor, pos);
    }
  };

  const onGridMouseUp = (e: MouseEvent): void => {
    // Con la brocha cargada, soltar el ratón pinta lo que se acaba de marcar.
    if (brocha && selDragRef.current) aplicarBrocha();
    pickDragRef.current = null;
    selDragRef.current = null;
    // Clic dentro de la propia celda en edición: recoloca el cursor del hint.
    const el = (e.target as HTMLElement).closest<HTMLElement>('[data-ref]');
    const cur = stateRef.current;
    if (
      el &&
      cur.editing &&
      fxEditRef.current?.surface === 'cell' &&
      refOf(posOf(el)) === refOf(cur.sel)
    ) {
      const text = readCellText(el);
      if (text.startsWith('='))
        setFxEdit({ surface: 'cell', text, caret: caretOffsetIn(el) ?? text.length });
    }
  };

  const onGridDblClick = (e: MouseEvent): void => {
    const target = e.target as HTMLElement;
    if (target.closest('[data-casilla]')) return; // son dos clics en la casilla
    const el = target.closest<HTMLElement>('[data-ref]');
    // En un valor de una tabla dinámica, sus registros, como en Excel.
    if (el && !verDetalle(posOf(el))) startEdit(posOf(el));
  };

  /** Teclear en la celda en edición: re-tinta la fórmula y sigue el cursor. */
  const onGridInput = (e: Event): void => {
    const el = e.target as HTMLElement;
    if (!el.dataset['ref'] || !stateRef.current.editing) return;
    const text = readCellText(el);
    // Solo actúa en fórmulas o en la que acaba de dejar de serlo: los `<span>` de un texto son la
    // letra de sus palabras.
    if (!text.startsWith('=') && fxEditRef.current?.surface !== 'cell') return;
    setAcDismissed(false);
    setAcIndex(0);
    refInsertRef.current = null;
    syncCellFx(el, true);
  };

  /** Un salto de línea en el cursor de la celda que se edita. */
  const insertarSalto = (el: HTMLElement): void => {
    const s = window.getSelection();
    if (!s || s.rangeCount === 0) return;
    const r = s.getRangeAt(0);
    r.deleteContents();
    // Al final del texto hacen falta dos para que se vea la línea nueva: el último no cuenta
    // (`escribirHtml` lo quita).
    const resto = document.createRange();
    resto.selectNodeContents(el);
    resto.setStart(r.endContainer, r.endOffset);
    const salto = document.createTextNode(resto.toString() === '' ? '\n\n' : '\n');
    r.insertNode(salto);
    r.setStart(salto, 1);
    r.collapse(true);
    s.removeAllRanges();
    s.addRange(r);
    if (readCellText(el).startsWith('=')) syncCellFx(el, true);
  };

  /** Movimiento de cursor con flechas dentro de la celda: actualiza el hint. */
  const onGridKeyUp = (e: KeyboardEvent): void => {
    const el = e.target as HTMLElement;
    if (!el.dataset['ref'] || fxEditRef.current?.surface !== 'cell') return;
    if (e.key !== 'ArrowLeft' && e.key !== 'ArrowRight' && e.key !== 'Home' && e.key !== 'End')
      return;
    const text = readCellText(el);
    if (!text.startsWith('=')) return;
    refInsertRef.current = null;
    setFxEdit({ surface: 'cell', text, caret: caretOffsetIn(el) ?? text.length });
  };

  const onGridCompositionStart = (): void => {
    composingRef.current = true;
  };
  const onGridCompositionEnd = (e: Event): void => {
    composingRef.current = false;
    const el = e.target as HTMLElement;
    if (el.dataset?.['ref'] && readCellText(el).startsWith('=')) syncCellFx(el, true);
  };

  const onGridFocusIn = (e: FocusEvent): void => {
    setFiguraElegida(null);
    const el = e.target as HTMLElement;
    if (!el.dataset['ref']) return;
    setEditorRoot(el); // Inicio/exec formatean texto dentro de la celda (§7)
    if (!stateRef.current.editing) {
      // Foco por Tab del navegador (o startEdit): entrar en la celda es editarla.
      const pos = posOf(el);
      if (!canEditAt(pos)) {
        // Celda bloqueada (hoja protegida): foco sin entrar en edición.
        setSel(pos);
        setExt(null);
        return;
      }
      showEditSource(pos, el); // fórmula → editar el «=…» crudo, no el valor
      setSel(pos);
      setExt(null);
      ponEdicion(pos);
    }
    // Arranca la UX de fórmulas si el contenido es una fórmula.
    if (readCellText(el).startsWith('=')) syncCellFx(el, true);
    else endFx();
  };

  const onGridFocusOut = (e: FocusEvent): void => {
    const el = e.target as HTMLElement;
    if (!el.dataset['ref'] || !stateRef.current.editing) return;
    // Perder el foco confirma SIEMPRE la celda. El point-and-click de rangos no
    // pasa por aquí: onGridMouseDown hace preventDefault(), así que elegir una
    // celda mientras editas no dispara este focusout.
    const pos = posOf(el);
    commitCell(pos, el);
    // Al pasar de una celda a otra, la otra ya está abierta.
    if (editadaRef.current === refOf(pos)) ponEdicion(null);
    endFx();
  };

  const onGridKeyDown = (e: KeyboardEvent): void => {
    const target = e.target as HTMLElement;
    if (e.key === 'F6' && division && !e.ctrlKey && !e.metaKey && !e.altKey) {
      // De panel en panel, y tras el último, a la cinta (`useSaltoF6`), que lo lee en la ventana.
      const i = paneles.findIndex((p) => claveDe(p) === clavePanel) + (e.shiftKey ? -1 : 1);
      if (paneles[i]) {
        e.preventDefault();
        e.stopPropagation();
      }
      mudarA(paneles[i] ?? paneles[e.shiftKey ? paneles.length - 1 : 0]!);
      return;
    }
    if (target.dataset['ref']) {
      // Teclas dentro de la celda en edición.
      const fe = fxEditRef.current;
      if (fe?.surface === 'cell') {
        const ac = acAt(fe.text, fe.caret);
        const acOpen = !!ac && !acDismissed;
        if (acOpen && (e.key === 'ArrowDown' || e.key === 'ArrowUp')) {
          e.preventDefault();
          const n = ac.items.length;
          setAcIndex((i) => (e.key === 'ArrowDown' ? (i + 1) % n : (i - 1 + n) % n));
          return;
        }
        if (acOpen && (e.key === 'Enter' || e.key === 'Tab')) {
          e.preventDefault();
          const it = ac.items[Math.min(acIndex, ac.items.length - 1)];
          if (it) acceptAc('cell', it);
          return;
        }
        if (acOpen && e.key === 'Escape') {
          e.preventDefault();
          setAcDismissed(true);
          return;
        }
        if (e.key === 'F4') {
          e.preventDefault();
          doF4('cell');
          return;
        }
        const f = FLECHAS[e.key];
        if (f && apuntarConFlecha(fe, f[0], f[1], e)) {
          e.preventDefault();
          return;
        }
      }
      if (e.key === 'F2') {
        e.preventDefault();
        introducirRef.current = !introducirRef.current;
        refInsertRef.current = null;
        return;
      }
      if (e.key === 'Enter' && e.altKey) {
        // Alt+Intro abre otra línea dentro de la celda.
        e.preventDefault();
        insertarSalto(target);
        return;
      }
      // FLECHAS SIN FÓRMULA EN CURSO: confirman y mueven, arrastrando el foco a la
      // celda nueva. Es lo que hacen Excel y Sheets, y lo que faltaba: al escribir
      // texto normal, la flecha se quedaba moviendo el caret dentro de la celda —el
      // manejador de navegación de más abajo se corta en `target !== gridRef.current`—
      // así que la selección no avanzaba y había que pulsar Enter para salir.
      //
      // Solo cuando NO hay fórmula: con `=` a medias, las flechas sirven para señalar
      // referencias en la rejilla («=A1+» y flecha abajo apunta a la celda), que es la
      // otra mitad del comportamiento de una hoja de cálculo y se pierde si esto se
      // aplica siempre. `fxEditRef` es quien lo sabe.
      //
      // Izquierda y derecha solo salen si se ha empezado TECLEANDO (el modo
      // «Introducir» de Excel): con F2 o dos clics se está corrigiendo lo que había, y
      // mueven el cursor. Arriba y abajo salen siempre, menos en una celda con varias
      // líneas, que se recorren con ellas.
      const enFormula = fxEditRef.current?.surface === 'cell';
      const f = FLECHAS[e.key];
      const sola = !e.ctrlKey && !e.metaKey && !e.altKey && !e.shiftKey;
      if (f && sola && !enFormula) {
        const varias = !introducirRef.current && /\n|<br/i.test(target.innerHTML);
        if (f[0] === 0 ? !varias : introducirRef.current) {
          e.preventDefault();
          finishEdit(target, f[0], f[1]);
          return;
        }
      }
      if (e.key === 'Enter') {
        e.preventDefault();
        finishEdit(target, 0, e.shiftKey ? -1 : 1, true);
      } else if (e.key === 'Tab') {
        e.preventDefault();
        // Mayús+Tab retrocede: ignorar shiftKey movía a la derecha en ambos casos.
        finishEdit(target, e.shiftKey ? -1 : 1, 0, true);
      } else if (e.key === 'Escape') {
        e.preventDefault();
        cancelEdit(target);
      } else {
        // Dentro de la celda se edita texto: sus atajos son los de `exec` (registro),
        // pero solo las marcas; alinear, titular o enlazar una celda no es de su texto.
        const deshace = (e.ctrlKey || e.metaKey) && !e.altKey && e.key.toLowerCase() === 'z';
        if (deshace && moverHistoria(target, e.shiftKey)) e.preventDefault();
        else atenderAtajoDeTexto(e, ctx, MARCAS_DE_CELDA);
      }
      return;
    }
    if (target !== gridRef.current) return;
    // Navegación con la rejilla enfocada (§7.1): flechas mueven; Mayús extiende el rango.
    const extend = e.shiftKey;
    const atajo = comandoDelAtajo(e, 'spreadsheet');
    const zona = zonaDeSeleccion(rect, nCols, nRows);
    const deHoja = atajoDeHoja(e, zona);
    const arrow = FLECHAS[e.key];
    if (esTeclaDeMenu(e)) {
      e.preventDefault();
      abrirMenuTeclado();
    } else if (deHoja) {
      // Rellenar, la fecha de hoy, filas y columnas enteras y la hoja de atajos: van
      // primero porque Mayús+Espacio también es «una tecla de un carácter» y empezaría
      // a editar, y Ctrl+D y Ctrl+R son el marcador y recargar del navegador.
      e.preventDefault();
      atenderAtajoDeHoja(deHoja, zona);
    } else if (arrow) {
      e.preventDefault();
      // Ctrl (Cmd en Mac) salta al borde de los datos; sin él, una celda.
      if (e.ctrlKey || e.metaKey) moveToData(arrow[0], arrow[1], extend);
      else move(arrow[0], arrow[1], extend);
    } else if (e.key === 'Home') {
      // Inicio → columna A de la fila; Ctrl/Cmd+Inicio → A1 (criterio Excel).
      e.preventDefault();
      move(-MAX_COLS, e.ctrlKey || e.metaKey ? -MAX_ROWS : 0, extend);
    } else if (e.key === 'End') {
      // Fin → última celda con contenido de la fila; Ctrl/Cmd+Fin → la de la hoja.
      e.preventDefault();
      const cur = stateRef.current;
      const base = extend ? (cur.ext ?? cur.sel) : cur.sel;
      const to = lastUsedCell(e.ctrlKey || e.metaKey ? undefined : base.r) ?? base;
      move(to.c - base.c, to.r - base.r, extend);
    } else if (e.key === 'PageDown' || e.key === 'PageUp') {
      // Sin esto, recorrer una hoja larga con el teclado iba fila a fila.
      e.preventDefault();
      move(0, e.key === 'PageDown' ? pageRows() : -pageRows(), extend);
    } else if (
      e.key === 'Enter' &&
      e.altKey &&
      !e.ctrlKey &&
      !e.metaKey &&
      enlaceEn(sel.c, sel.r)
    ) {
      // Alt+Intro abre el enlace de la celda activa (atajo de Sheets): el teclado llega a
      // lo mismo que Ctrl/⌘+clic sin tener que ir a buscar el chip.
      e.preventDefault();
      abrirEnlace(enlaceEn(sel.c, sel.r) ?? '');
    } else if (e.key === 'Enter' && brocha) {
      // Sin ratón, la brocha se aplica con Intro.
      e.preventDefault();
      aplicarBrocha();
    } else if (e.key === 'Enter') {
      e.preventDefault();
      if (!avanzarEnSeleccion('vertical', e.shiftKey ? -1 : 1)) startEdit(sel);
    } else if (e.key === 'F2') {
      e.preventDefault();
      startEdit(sel);
    } else if (e.key === 'Tab') {
      e.preventDefault();
      // Mayús+Tab retrocede (antes ambos avanzaban a la derecha). En una selección múltiple
      // recorre las celdas por filas sin colapsar el rango.
      if (!avanzarEnSeleccion('horizontal', e.shiftKey ? -1 : 1))
        move(e.shiftKey ? -1 : 1, 0, false);
    } else if (e.key === 'Delete' || e.key === 'Backspace') {
      e.preventDefault();
      clearRange();
    } else if (e.key === 'Escape') {
      // Salida por teclado de la rejilla: Tab está interceptado para navegar entre
      // celdas, así que sin esto no había forma de abandonar el role=grid solo con
      // teclado (trampa de teclado, WCAG 2.1.2). Escape cierra primero la selección
      // extendida y, si no hay ninguna, suelta el foco.
      // Antes que nada, lo que está a medio hacer: la brocha y el mensaje de la celda.
      if (brocha) setBrocha(null);
      else if (avisoEntrada) setAvisoCerrado(refOf(sel));
      else if (ext) setExt(null);
      else gridRef.current?.blur();
    } else if ((e.ctrlKey || e.metaKey) && !e.altKey && e.key.toLowerCase() === 'a') {
      // Sin esto, Ctrl+A caía en el «seleccionar todo» del navegador y marcaba el
      // texto de la página entera —cinta incluida— en vez de las celdas.
      e.preventDefault();
      setSel({ c: 0, r: 0 });
      setExt({ c: nCols - 1, r: nRows - 1 });
    } else if ((e.ctrlKey || e.metaKey) && !e.altKey && e.key.toLowerCase() === 'z') {
      // Ctrl+Z y Ctrl+Mayús+Z, más Ctrl+Y para quien viene de Windows. Sin esto,
      // ordenar un rango o pegar encima no tenía vuelta atrás: el único remedio
      // era cerrar sin guardar y perder también todo lo bueno de después.
      e.preventDefault();
      if (e.shiftKey) irAlante();
      else irAtras();
    } else if ((e.ctrlKey || e.metaKey) && !e.altKey && e.key.toLowerCase() === 'y') {
      e.preventDefault();
      irAlante();
    } else if (atajo?.id === 'paste' && !atajo.value && 'onpaste' in document) {
      // Lo trae el navegador en el propio gesto (`onPaste`), sin pedir permiso para leer.
    } else if (atajo) {
      // Negrita, cursiva, copiar, cortar y pegar: los atajos del registro de comandos.
      e.preventDefault();
      dispatchSheetCommand(atajo.id as SheetCommand, atajo.value);
    } else if (e.key === ' ' && !e.ctrlKey && !e.metaKey && !e.altKey && esCasilla(sel.c, sel.r)) {
      e.preventDefault();
      alternarCasilla(casillasElegidas());
    } else if (e.key.length === 1 && !e.ctrlKey && !e.metaKey && !e.altKey) {
      // Teclear = editar; como en toda hoja de cálculo, lo tecleado sustituye al contenido.
      e.preventDefault();
      startEdit(sel, e.key);
    } else if ((e.key === 'Dead' || e.key === 'Process') && !e.ctrlKey && !e.metaKey) {
      // La tilde de «África» o un teclado que compone (japonés, chino): la celda se abre ya,
      // y lo que se está componiendo cae en ella. Sin esto se perdía la tilde.
      startEdit(sel, '');
    }
  };

  /** Los atajos de `atajosHoja.ts` con la rejilla enfocada. */
  const atenderAtajoDeHoja = (a: AtajoHoja, zona: ZonaMenu): void => {
    const cur = stateRef.current;
    if (a === 'ayuda') {
      // La hoja del editor entero (`atajosAyuda.ts`), que en Calcus lleva también los de
      // la rejilla: la misma que abren Vista y Ctrl+/ con el foco fuera de la hoja.
      ctx.setUi({ atajos: true });
      return;
    }
    if (a === 'irA') {
      cuadroNombresRef.current?.focus();
      return;
    }
    if (a === 'fila' || a === 'columna') {
      const { sel: ancla, ext: hasta } = seleccionEntera(rectSel(cur), a, nCols, nRows);
      setSel(ancla);
      setExt(hasta);
      return;
    }
    if (a === 'hojaSiguiente' || a === 'hojaAnterior') {
      const m = cur.model;
      switchSheet(
        hojaVecina(
          m.active,
          m.sheets.length,
          a === 'hojaSiguiente' ? 1 : -1,
          (i) => m.sheets[i]?.hidden === true,
        ),
      );
      return;
    }
    if (ctx.soloLectura) return;
    if (a === 'autosuma') {
      dispatchSheetCommand('autosum', 'SUM');
      return;
    }
    if (a === 'analisisRapido') {
      dispatchSheetCommand('quickanalysis');
      return;
    }
    if (a === 'rellenoRapido') {
      dispatchSheetCommand('flashfill');
      return;
    }
    if (a.startsWith('formato:')) {
      dispatchSheetCommand('numfmt', a.slice('formato:'.length));
      return;
    }
    if (a === 'hoy') {
      escribirHoy(cur.sel);
      return;
    }
    if (a === 'insertar' || a === 'eliminar') {
      const filas = zona === 'filas';
      if (a === 'eliminar') dispatchSheetCommand(filas ? 'delrow' : 'delcol');
      else if (filas) dispatchSheetCommand('insrow', 'above');
      else dispatchSheetCommand('inscol', 'left');
      return;
    }
    const relleno = rellenoDeAtajo(rectSel(cur), a === 'rellenarAbajo' ? 'abajo' : 'derecha');
    if (!relleno) return;
    applyFill(relleno.origen, relleno.destino, false);
    // Ctrl+D no mueve la selección: con una sola fila, `applyFill` la ampliaría a la de
    // encima, que es de donde se copió y no lo que la persona había marcado.
    setSel(cur.sel);
    setExt(cur.ext);
  };

  /** Ctrl+;: la fecha de hoy como VALOR en la celda activa, con formato de fecha si la
   *  celda no lo tenía (si no, saldría el número de serie). Conserva negrita, cursiva y
   *  alineación, y respeta la protección y la validación como teclearla. */
  const escribirHoy = (pos: Pos): void => {
    const m = stateRef.current.model;
    const s = m.sheets[m.active];
    if (!s) return;
    const ref = refOf(pos);
    if (!canEditAt(pos)) {
      notifyProtected(ref);
      return;
    }
    const partes = parseCell(s.cells[ref] ?? '');
    partes.inner = String(serialDeHoy(new Date()));
    escribirEn(pos, renderCellHtml(partes), { id: 'date' });
  };

  /* ----- pestañas de hoja (§7.1) ----- */

  /** Intro en el cuadro de nombres: salta a lo escrito o avisa sin moverse. */
  const irAlDestino = (texto: string): boolean => {
    const libro = stateRef.current.model;
    const d = irA(texto, libroIrA(libro));
    const error = 'error' in d ? d.error : libro.sheets[d.hoja]?.hidden ? 'oculta' : null;
    if ('error' in d || error !== null) {
      if (error === 'vacio') {
        gridRef.current?.focus();
        return true;
      }
      notify({
        tone: 'warning',
        title: t('sheet.goTo.error'),
        description: t(`sheet.goTo.${error!}`, { texto: texto.trim() }),
      });
      return false;
    }
    switchSheet(d.hoja);
    const unaCelda = d.c1 === d.c2 && d.r1 === d.r2;
    // Una celda cubierta por una combinada es su ancla, también en otra hoja.
    const fu = unaCelda
      ? fusionEn(parseFusiones(stateRef.current.model.sheets[d.hoja]?.merges), d.c1, d.r1)
      : null;
    setSel(fu ? { c: fu.c1, r: fu.r1 } : { c: d.c1, r: d.r1 });
    setExt(unaCelda ? null : { c: d.c2, r: d.r2 });
    revelarRef.current = 'ancla';
    gridRef.current?.focus();
    return true;
  };

  /* ----- comentarios anclados a una celda (anclaCelda.ts): la cinta y el panel ----- */
  const accionesCeldaRef = useUltimo({ switchSheet, select });
  useEffect(() => {
    lienzoDeHoja.sheetCellAnchorReader = (): AnclaCelda | null => {
      const cur = stateRef.current;
      const s = cur.model.sheets[cur.model.active];
      if (!s) return null;
      // De una combinada, su ancla: es la celda que se ve.
      const fu = fusionEn(cur.fusiones, cur.sel.c, cur.sel.r);
      return fu ? anclaDeCelda(s, fu.c1, fu.r1) : anclaDeCelda(s, cur.sel.c, cur.sel.r);
    };
    lienzoDeHoja.sheetCellRevealer = (a: AnclaCelda): boolean => {
      const cur = stateRef.current;
      const celda = celdaDeAncla(cur.model, a);
      if (!celda || cur.model.sheets[celda.hoja]?.hidden) return false;
      const { switchSheet: cambiar, select: seleccionar } = accionesCeldaRef.current;
      cambiar(celda.hoja);
      seleccionar({ c: celda.c, r: celda.r }, false);
      revelarRef.current = true;
      return true;
    };
    lienzoDeHoja.sheetCellRefReader = (a: AnclaCelda): string | null => {
      const cur = stateRef.current;
      const celda = celdaDeAncla(cur.model, a);
      if (!celda) return null;
      if (celda.hoja === cur.model.active) return celda.ref;
      return `${cur.model.sheets[celda.hoja]?.name ?? ''}!${celda.ref}`;
    };
    return () => {
      lienzoDeHoja.sheetCellAnchorReader = null;
      lienzoDeHoja.sheetCellRevealer = null;
      lienzoDeHoja.sheetCellRefReader = null;
    };
  }, [stateRef, accionesCeldaRef]);
  /** El ancla del hilo con el puntero encima en el panel de comentarios (null: ninguno). */
  const [resalteComentario, setResalteComentario] = useState<AnclaCelda | null>(null);
  useEffect(() => {
    lienzoDeHoja.sheetCellHighlighter = setResalteComentario;
    return () => {
      lienzoDeHoja.sheetCellHighlighter = null;
    };
  }, []);
  /** La celda de ese hilo, si es de la hoja activa: la que se enmarca. */
  const refResalte = useMemo(() => {
    const celda = resalteComentario ? celdaDeAncla(model, resalteComentario) : null;
    return celda && celda.hoja === model.active ? celda.ref : null;
  }, [model, resalteComentario]);

  const addSheet = (): void => {
    if (!guardStructure()) return;
    // «Hoja N» con N el número de hojas más uno; si ya hay una que se llama así, aunque
    // sea con otras mayúsculas, el siguiente número libre (Excel no deja tener las dos).
    const name = nombreLibreDeHoja(
      model.sheets.map((s) => s.name),
      (n) => t('sheet.defaultName', { n }),
      model.sheets.length + 1,
    );
    apply({
      ...model,
      active: model.sheets.length,
      sheets: [...model.sheets, { id: nuevoIdHoja(), name, cells: {} }],
    });
    setSel({ c: 0, r: 0 });
    setExt(null);
    setFilterCol(null);
  };

  const renameSheet = async (i: number): Promise<void> => {
    // En solo lectura no se renombra: F2 y el doble clic llegan aquí sin pasar por el
    // menú (que ya lo apaga), como `PedirRenombrarHoja` de Fyne.
    if (ctx.soloLectura || !guardStructure()) return;
    const current = model.sheets[i];
    if (!current) return;
    // El nombre de otra hoja salvo mayúsculas («VENTAS» con una «Ventas») no se acepta:
    // se dice bajo el campo y Guardar se apaga. El suyo propio sí (no cambia nada).
    const nombres = model.sheets.map((s) => s.name);
    const gemela = (nombre: string): string | null => {
      const j = nombre === current.name ? -1 : hojaGemela(nombres, nombre, i);
      return j < 0 ? null : editorT()('dialog.sheet.nameTaken', { name: nombres[j] ?? '' });
    };
    const name = (
      await preguntarEnEditor({
        mensaje: editorT()('dialog.sheet.rename'),
        valor: current.name,
        validar: gemela,
      })
    )?.trim();
    if (!name || name === current.name) return;
    // Sin el diálogo montado la pregunta cae en `window.prompt`, que no valida.
    const aviso = gemela(name);
    if (aviso) {
      notify({ tone: 'warning', title: aviso });
      return;
    }
    apply(renombrarHoja(model, i, name));
  };

  /* ----- UX multi-hoja (fase Visual): duplicar, borrar y reordenar ----- */

  const duplicateSheet = (): void => {
    if (!guardStructure()) return;
    const src = model.sheets[model.active];
    if (!src) return;
    // Nombre único, también salvo mayúsculas: el motor de fórmulas indexa las hojas por
    // nombre, y una «DATOS (2)» ya ocupa «Datos (2)».
    const name = nombreLibreDeHoja(
      model.sheets.map((s) => s.name),
      (n) => `${src.name} (${n})`,
      2,
    );
    // structuredClone copia en profundidad cells+formats+condFormats+freeze+charts.
    const copy: SheetData = { ...structuredClone(src), id: nuevoIdHoja(), name };
    delete copy.codeName; // el código es de la hoja de la que sale
    if (copy.charts) copy.charts = copy.charts.map((ch) => ({ ...ch, id: crypto.randomUUID() }));
    if (copy.figures) copy.figures = copy.figures.map((f) => ({ ...f, id: crypto.randomUUID() }));
    if (copy.slicers) copy.slicers = copy.slicers.map((sl) => ({ ...sl, id: crypto.randomUUID() }));
    // ponytail: los nombres de hoja del original no se duplican con ella.
    apply({
      ...model,
      active: model.active + 1,
      sheets: [
        ...model.sheets.slice(0, model.active + 1),
        copy,
        ...model.sheets.slice(model.active + 1),
      ],
    });
    setSel({ c: 0, r: 0 });
    setExt(null);
    ponEdicion(null);
    setFilterCol(null);
  };

  const deleteSheet = async (): Promise<void> => {
    if (!guardStructure()) return;
    if (!opcionesDePestana(model, model.active).eliminar) return; // siempre queda una a la vista
    const name = model.sheets[model.active]?.name ?? '';
    if (
      !(await confirmarEnEditor({
        mensaje: editorT()('dialog.sheet.delete', { name }),
        confirmLabel: editorT()('sheet.delete'),
        tone: 'danger',
      }))
    )
      return;
    const sheets = model.sheets.filter((_, i) => i !== model.active);
    const active = Math.min(model.active, sheets.length - 1);
    apply(
      withNames(
        conActivaVisible({ ...model, active, sheets }),
        quitarHojaDeNombres(model.names, name),
      ),
    );
    setSel({ c: 0, r: 0 });
    setExt(null);
    ponEdicion(null);
    setFilterCol(null);
  };

  /** Oculta una hoja o vuelve a mostrarla: es estructura del libro, como borrarla. */
  const cambiarVisibilidad = (i: number, ocultar: boolean): void => {
    if (ctx.soloLectura || !guardStructure()) return;
    const m = stateRef.current.model;
    const next = ocultar ? conHojaOculta(m, i) : conHojaVisible(m, i);
    if (next === m) return;
    apply(next);
    if (next.active === m.active) return;
    setSel({ c: 0, r: 0 });
    setExt(null);
    ponEdicion(null);
    setFilterCol(null);
  };

  // La tira de pestañas de hoja: el reordenado la usa como contenedor y la máscara dice
  // lo que no cabe (lib/scrollX). Con seis hojas en un teléfono la última pestaña se
  // cortaba a tijera en el canto, sin nada que dijera que seguían otras.
  const {
    ref: sheetOrderPanel,
    queda: hojasQueda,
    antes: hojasAntes,
  } = useScrollRestante<HTMLDivElement>(model.sheets.length);

  const moveSheetTo = (from: number, to: number): void => {
    if (from === to) return;
    if (!guardStructure()) return;
    const sheets = [...model.sheets];
    const [moved] = sheets.splice(from, 1);
    if (!moved) return;
    sheets.splice(to, 0, moved);
    const activeSheet = model.sheets[model.active];
    apply({
      ...model,
      active: Math.max(
        0,
        sheets.findIndex((s) => s === activeSheet),
      ),
      sheets,
    });
  };

  /** Color de la pestaña (`tabColor`, el de Excel); `null` lo quita. Es estructura del
   *  libro: con el libro protegido Excel también lo apaga. */
  const setTabColor = (i: number, color: string | null): void => {
    if (ctx.soloLectura || !guardStructure()) return;
    const next = conColorDePestana(model, i, color);
    if (next !== model) apply(next);
  };

  /* ----- menú contextual de la rejilla (menuContextual.ts): clic derecho, Mayús+F10 o la
   * tecla Menú, y mantener pulsado con el dedo ----- */
  const [menuCtx, setMenuCtx] = useState<{ zona: ZonaMenu; punto: PuntoDeMenu } | null>(null);

  /** Lo que hay bajo el puntero, para el menú: la zona y la celda, o null si no tiene menú. */
  const objetivoDeMenu = (
    target: EventTarget | null,
  ): { zona: ZonaMenu; pos: Pos; esquina: boolean } | null => {
    if (!(target instanceof Element)) return null;
    // Los controles de dentro de la rejilla (el ▾ del filtro, el chip de un enlace, el asa
    // de medida) tienen su gesto; el del navegador se queda para ellos.
    if (target.closest('button, a[href], [data-asa-medida]')) return null;
    const cel = target.closest<HTMLElement>('[data-ref]');
    if (cel) return { zona: 'celdas', pos: posOf(cel), esquina: false };
    const ch = target.closest<HTMLElement>('[data-colhead]');
    if (ch)
      return { zona: 'columnas', pos: { c: Number(ch.dataset['colhead']), r: 0 }, esquina: false };
    const rh = target.closest<HTMLElement>('[data-rowhead]');
    if (rh)
      return { zona: 'filas', pos: { c: 0, r: Number(rh.dataset['rowhead']) }, esquina: false };
    if (target.closest('[data-selectall]'))
      return { zona: 'celdas', pos: { c: 0, r: 0 }, esquina: true };
    return null;
  };

  /**
   * Abre el menú donde se pulsó. Como en Excel, pulsar DENTRO de la selección la conserva
   * (para copiar o borrar un rango entero desde su menú) y pulsar fuera selecciona lo
   * pulsado: la celda, la columna o la fila. La esquina, la hoja entera.
   */
  const abrirMenuEn = (
    obj: { zona: ZonaMenu; pos: Pos; esquina: boolean },
    punto: PuntoDeMenu,
  ): void => {
    commitOpenEdit();
    const cur = stateRef.current;
    const rc = rectSel(cur);
    if (obj.esquina) {
      setSel({ c: 0, r: 0 });
      setExt({ c: nCols - 1, r: nRows - 1 });
    } else if (!conservaSeleccion(obj.zona, obj.pos, rc, nCols, nRows)) {
      if (obj.zona === 'columnas') {
        setSel({ c: obj.pos.c, r: 0 });
        setExt({ c: obj.pos.c, r: nRows - 1 });
      } else if (obj.zona === 'filas') {
        setSel({ c: 0, r: obj.pos.r });
        setExt({ c: nCols - 1, r: obj.pos.r });
      } else if (canSelectAt(obj.pos)) {
        select(obj.pos, false);
      }
    }
    // El foco a la rejilla ANTES de abrir: es adonde vuelve al cerrar el menú.
    gridRef.current?.focus({ preventScroll: true });
    setMenuCtx({ zona: obj.zona, punto });
  };

  const onGridContextMenu = (e: MouseEvent): void => {
    // Editando una celda, el menú del navegador es el del texto (corregir, pegar).
    if (editing && e.target instanceof Node && e.target !== gridRef.current) {
      const enEdicion = document.getElementById(cellDomId(refOf(sel)));
      if (enEdicion?.contains(e.target)) return;
    }
    // Sobre la propia rejilla (no una celda) es el teclado: la tecla Menú o Mayús+F10
    // del navegador, con el foco en la rejilla. Va a la celda activa.
    if (e.target === gridRef.current) {
      e.preventDefault();
      abrirMenuTeclado();
      return;
    }
    const obj = objetivoDeMenu(e.target);
    if (!obj) return;
    e.preventDefault();
    abrirMenuEn(obj, { x: e.clientX, y: e.clientY });
  };

  /**
   * Mayús+F10 y la tecla Menú (WCAG 2.1.1): el menú de la selección, colgando de la celda
   * activa. Con columnas o filas enteras, el de su cabecera, como si se hubiera pulsado ahí.
   */
  const abrirMenuTeclado = (): void => {
    if (editing) return;
    const zona = zonaDeSeleccion(rect, nCols, nRows);
    const caja =
      document.getElementById(cellDomId(refOf(sel)))?.getBoundingClientRect() ??
      gridRef.current?.getBoundingClientRect();
    if (!caja) return;
    setMenuCtx({
      zona,
      punto: { x: caja.left, y: caja.top, ancho: caja.width, alto: caja.height },
    });
  };

  // Mantener pulsado con el dedo: el clic derecho del teléfono. (Android además manda su
  // `contextmenu`, que abre lo mismo en el mismo sitio.)
  const pulsacionLarga = useLongPress<{
    obj: { zona: ZonaMenu; pos: Pos; esquina: boolean };
    punto: PuntoDeMenu;
  }>((d) => abrirMenuEn(d.obj, d.punto));
  const onGridPointerDown = (e: PointerEvent): void => {
    const obj = objetivoDeMenu(e.target);
    // Las celdas son `contenteditable` aunque no se estén editando. En la abierta, el dedo
    // que se mantiene elige texto.
    const enEdicion = editing && editadaRef.current === (e.target as HTMLElement).dataset['ref'];
    if (obj && !enEdicion)
      pulsacionLarga.iniciar(e, { obj, punto: { x: e.clientX, y: e.clientY } }, true);
  };

  /** Lo que hace una opción del menú. */
  const hacerOpcionCtx = (o: OpcionCtx): void => {
    const a = o.accion;
    if ('borrar' in a) clearRange();
    else if ('medida' in a) {
      const s = stateRef.current.model.sheets[stateRef.current.model.active];
      void pedirMedidaDeHoja(
        a.medida,
        a.medida === 'colwidth'
          ? medidaDe(s?.colWidths, sel.c, CELL_W)
          : medidaDe(s?.rowHeights, sel.r, CELL_H, ALTO_MAX),
      );
    } else dispatchSheetCommand(a.cmd, a.value);
  };

  /* Menú de la pestaña activa (el ▾ de su derecha). Mayús+F10, la tecla de menú o el
   * clic derecho lo abren desde cualquier pestaña: primero se activa esa hoja —el menú
   * actúa sobre la activa, como duplicar y eliminar— y, ya pintado su ▾, se despliega. */
  const tabMenuTrigger = useRef<HTMLButtonElement>(null);
  const [tabMenuPending, setTabMenuPending] = useState(false);
  const openTabMenu = (): void => {
    const b = tabMenuTrigger.current;
    if (b && b.getAttribute('aria-expanded') !== 'true') b.click();
  };
  const requestTabMenu = (i: number): void => {
    if (i === model.active) {
      openTabMenu();
      return;
    }
    switchSheet(i);
    setTabMenuPending(true);
  };
  useEffect(() => {
    if (!tabMenuPending) return;
    setTabMenuPending(false);
    openTabMenu();
  }, [tabMenuPending, model.active]);

  /* ----- render ----- */

  const refLabel = ext
    ? `${refOf({ c: rect.c1, r: rect.r1 })}:${refOf({ c: rect.c2, r: rect.r2 })}`
    : refOf(sel);
  const nombresIrA = useMemo(
    () =>
      nombresParaIrA({
        hojas: model.sheets.map((h) => h.name),
        activa: model.active,
        nombres: model.names,
      }),
    [model.sheets, model.active, model.names],
  );

  /* Resumen de la selección (recuento · suma · promedio), como la barra de estado
   * de Excel y de Numbers: saber cuánto suma lo que acabas de marcar no debería
   * obligar a escribir una fórmula en una celda de más y luego borrarla. Solo con
   * rango marcado —una celda suelta no tiene nada que resumir— y saltando lo que
   * el filtro o el esquema ocultan, que es el criterio de Excel. */
  const hayRango = ext !== null;
  const selStats = useMemo((): SelectionStats | null => {
    if (!hayRango) return null;
    const values: CellValue[] = [];
    // Más allá de lo usado todo está vacío (no cuenta ni suma): con la hoja entera
    // marcada no se recorre la extensión, solo los datos.
    const u = engine.usedRange(sheet.name);
    const r2 = Math.min(rect.r2, u.maxRow);
    const c2 = Math.min(rect.c2, u.maxCol);
    for (let r = rect.r1; r <= r2; r++) {
      if (hidden.has(r)) continue;
      for (let c = rect.c1; c <= c2; c++) {
        if (!hiddenCols.has(c)) values.push(engine.getValue(sheet.name, A1(c, r)));
      }
    }
    return selectionStats(values);
    // `model` va en las dependencias aunque el cuerpo no lo lea: el motor es la MISMA instancia
    // entre ediciones (ver motor-vivo), así que lo único que avisa de que cambió una celda,
    // incluso de OTRA hoja, es el modelo.
    // oxlint-disable-next-line react-hooks/exhaustive-deps
  }, [hayRango, engine, model, sheet, rect.r1, rect.r2, rect.c1, rect.c2, hidden, hiddenCols]);

  // Protección: ¿la hoja está protegida? ¿se puede editar la celda ancla?
  const protectedSheet = !!sheet.protect;
  // Protección de LIBRO: estructura bloqueada (deshabilita botones y arrastre de pestañas).
  const protectedWorkbook = !!model.protect;
  const sheetOrder = useListReorder({
    // Solo se arrastran las que se ven: el puesto es entre ellas.
    ids: aLaVista.map((i) => model.sheets[i]!.id ?? model.sheets[i]!.name),
    container: () => sheetOrderPanel.current,
    axis: 'x',
    disabled: protectedWorkbook,
    onReorder: (de, a) => moveSheetTo(aLaVista[de]!, aLaVista[a]!),
  });
  const selRef = refOf(sel);
  const canEditSel = canEditCellContent(
    protectedSheet,
    estiloParaMi(sheet.protect, selRef, sheet.styles?.[selRef], yo()),
    sheet.cells[selRef] ?? '',
  );

  /** Asa de 4 px en el borde final de una cabecera: arrastrar cambia la medida, doble clic
   *  la autoajusta. Es un separador ARIA con su valor; el teclado tiene los comandos
   *  `colwidth`/`rowheight` de la cinta (Inicio › Formato). */
  const asaMedida = (col: boolean, i: number, medida: number): JSX.Element => {
    const nombre = col ? colName(i) : String(i + 1);
    return (
      <span
        data-asa-medida={col ? 'col' : 'row'}
        // Solo para el puntero: el teclado y el lector de pantalla tienen los comandos
        // «Ancho de columna…»/«Alto de fila…» de la cinta (y un separador ARIA tendría que
        // ser enfocable y moverse con flechas en cada una de las cabeceras pintadas).
        aria-hidden="true"
        title={`${t(col ? 'sheet.resize.col' : 'sheet.resize.row', { name: nombre })}. ${t('sheet.resize.hint')}`}
        class={`hover:bg-primary absolute z-10 ${
          col
            ? 'top-0 -right-0.5 h-full w-1 cursor-col-resize pointer-coarse:w-3'
            : '-bottom-0.5 left-0 h-1 w-full cursor-row-resize pointer-coarse:h-3'
        }`}
        onPointerDown={(e) => {
          if (ctx.soloLectura) return;
          gestoMedida.iniciarArrastre(e, { col, i, base: medida });
        }}
        onPointerMove={gestoMedida.onPointerMove}
        onPointerUp={gestoMedida.onPointerUp}
        onPointerCancel={gestoMedida.onPointerCancel}
        onLostPointerCapture={gestoMedida.onLostPointerCapture}
        onDblClick={(e) => {
          e.preventDefault();
          e.stopPropagation();
          if (!ctx.soloLectura) redimensionar(col, i, 'auto');
        }}
      />
    );
  };

  const headCls =
    // px y NO `h-6`/`leading-6`: las clases de Tailwind son rem y la geometría
    // de la rejilla (HEAD_W/CELL_W/CELL_H) son px absolutos. Con la base del
    // navegador en 14px en vez de 16, `h-6` mide 21px y el JS sigue calculando
    // con 24 — las dos capas se separan. Medido: 5px de desfase entre la
    // esquina (width:40px por estilo) y el encabezado de fila (`w-10` = 35px).
    'h-[24px] shrink-0 select-none border-b border-r border-border text-center text-xs leading-[24px]';

  /* ----- Esquema: canalón (gutter) con botones +/−, brackets y barra de niveles ----- */

  /** Grupo cuyo RESUMEN (end+1, o start-1 si va `antes`) es esta unidad → botón +/− en su
   *  carril. Si el grupo llega al borde de la rejilla (no existe esa unidad), el botón cae en
   *  la suya del borde, para no quedar fuera y perder el contraer/expandir. */
  const laneToggle = (
    groups: readonly SheetGroup[],
    unit: number,
    level: number,
    max: number,
    antes = false,
  ): SheetGroup | null =>
    groups.find(
      (g) =>
        g.level === level &&
        unit === (antes ? Math.max(g.start - 1, 0) : Math.min(g.end + 1, max - 1)),
    ) ?? null;
  /** ¿Alguna unidad de un grupo de este nivel cubre `unit`? → línea de bracket. */
  const laneLine = (groups: readonly SheetGroup[], unit: number, level: number): boolean =>
    groups.some((g) => g.level === level && unit >= g.start && unit <= g.end);

  /** Botón +/− que conmuta el colapso de un grupo (eje fila/columna). */
  const toggleBtn = (axis: 'row' | 'col', g: SheetGroup): JSX.Element => (
    <button
      type="button"
      class={`border-border bg-surface text-text-muted hover:bg-selected hover:text-text text-2xs flex h-3 w-3 items-center justify-center rounded-[2px] border leading-none ${FOCUS_RING}`}
      aria-label={t(g.collapsed ? 'sheet.outline.expand' : 'sheet.outline.collapse')}
      aria-expanded={!g.collapsed}
      title={t(g.collapsed ? 'sheet.outline.expand' : 'sheet.outline.collapse')}
      onMouseDown={(e) => e.preventDefault()}
      onClick={() =>
        dispatchSheetCommand(
          'outline',
          JSON.stringify({ axis, op: 'toggle', start: g.start, end: g.end, level: g.level }),
        )
      }
    >
      {g.collapsed ? '+' : '−'}
    </button>
  );

  /** Barra de niveles 1..N+1 (mostrar hasta un nivel de esquema). */
  const levelBar = (axis: 'row' | 'col', levels: number): JSX.Element | null =>
    levels === 0 ? null : (
      <div
        class="flex items-center gap-px"
        role="group"
        aria-label={
          axis === 'col' ? t('sheet.outline.levels.cols') : t('sheet.outline.levels.rows')
        }
      >
        {Array.from({ length: levels + 1 }, (_, i) => i + 1).map((lvl) => (
          <button
            key={lvl}
            type="button"
            // 11 px es el suelo tipográfico del sistema; iba a 9. El número cabe igual en
            // la casilla de 14: el esquema llega a 7 niveles (MAX_OUTLINE_LEVEL), o sea
            // que nunca pasa de una cifra.
            class={`border-border bg-surface text-text-muted hover:bg-selected hover:text-text text-2xs flex h-3.5 w-3.5 items-center justify-center rounded-[2px] border leading-none ${FOCUS_RING}`}
            aria-label={t('sheet.outline.showLevel', { n: lvl })}
            title={t('sheet.outline.showUpTo', { n: lvl })}
            onMouseDown={(e) => e.preventDefault()}
            onClick={() =>
              dispatchSheetCommand('outline', JSON.stringify({ axis, op: 'level', level: lvl }))
            }
          >
            {lvl}
          </button>
        ))}
      </div>
    );

  /** Carriles del canalón de FILAS de una fila (horizontal: carril = nivel). */
  const rowGutterCell = (r: number): JSX.Element | null =>
    RGUT === 0 ? null : (
      <div
        key="esquema"
        role="presentation"
        class="border-border bg-bg-subtle sticky left-0 z-10 flex shrink-0 border-r border-b"
        style={{ left: 0, width: `${RGUT}px`, height: '100%' }}
      >
        {Array.from({ length: rowLevels }, (_, l) => {
          const tg = laneToggle(rowGroups, r, l + 1, nRows, sheet.summary?.above);
          return (
            <div
              key={l}
              class="relative flex items-center justify-center"
              style={{ width: `${OUTLINE_STEP}px`, height: '100%' }}
            >
              {tg ? (
                toggleBtn('row', tg)
              ) : laneLine(rowGroups, r, l + 1) ? (
                <span
                  aria-hidden="true"
                  class="bg-border-strong"
                  style={{ width: '1px', height: '100%' }}
                />
              ) : null}
            </div>
          );
        })}
      </div>
    );

  const gridW = colX[nCols]!;
  const gridH = topDe(visRows.length);
  const multi = rect.c1 !== rect.c2 || rect.r1 !== rect.r2;

  const dvActiva = validacionEn(sel.c, sel.r);
  const avisoEntrada =
    dvActiva && (dvActiva.prompt || dvActiva.promptTitle) && avisoCerrado !== refOf(sel)
      ? dvActiva
      : null;
  const rastro = rastreo?.model === model ? rastreo.rastro : null;
  /* Validación de LISTA sobre la celda activa: habilita el desplegable in-situ
   * (no si la celda está bloqueada por protección: no se puede escribir en ella).
   * Solo la lista ofrece opciones; los demás criterios se comprueban al confirmar. */
  const selDv = !editing && canEditSel ? dvActiva : null;
  const selValidation =
    selDv && (selDv.type ?? 'list') === 'list' && (selDv.values?.length ?? 0) > 0 ? selDv : null;

  /* ----- Ventana: lo que se pinta de verdad -----
   * Las filas y columnas inmovilizadas van siempre: son pegajosas y van EN FLUJO, al
   * principio de su fila. Del resto solo el tramo que se ve con un margen, colocado en
   * absoluto en su sitio (colX y OY + vi·CELL_H, la misma geometría de las capas). Y
   * siempre la fila y la columna de la celda activa: la edición en curso vive en su
   * DOM y el aria-activedescendant apunta a ella, así que no pueden desaparecer porque
   * alguien se desplace lejos con una fórmula a medias.
   * Con la ventana dividida se pinta una por panel: la de verdad y sus imágenes (`espejo`), que
   * no se editan ni llevan `id`. Las letras van en los de arriba, y los números, en los de la
   * izquierda. */
  let nFzR = 0;
  while (nFzR < visRows.length && visRows[nFzR]! < freeze.rows) nFzR++;
  let nFzC = 0;
  while (nFzC < visCols.length && visCols[nFzC]! < freeze.cols) nFzC++;
  const pintarVentana = (
    vista: Vista,
    { x, y }: Panel,
    espejo: boolean,
  ): { canal: JSX.Element | null; letras: JSX.Element[]; filas: JSX.Element[] } => {
    const conLetras = y === 0;
    const conNumeros = x === 0;
    const filasV = rowTop
      ? tramoPorPosiciones(rowTop, vista.top, vista.h, nFzR, visRows.length, 'filas')
      : tramo(vista.top, vista.h, OY, CELL_H, nFzR, visRows.length, 'filas');
    const colsV = hayAnchos
      ? tramoPorPosiciones(
          acumulado(OX, visCols, colW),
          vista.left,
          vista.w,
          nFzC,
          visCols.length,
          'cols',
        )
      : tramo(vista.left, vista.w, OX, CELL_W, nFzC, visCols.length, 'cols');
    const conActiva = (fijas: number, t: { desde: number; hasta: number }, i: number): number[] => {
      const out: number[] = [];
      for (let k = 0; k < fijas; k++) out.push(k);
      for (let k = t.desde; k < t.hasta; k++) out.push(k);
      if (!espejo && i >= fijas && (i < t.desde || i >= t.hasta)) out.push(i);
      return out;
    };
    /** Índices visibles de las filas y columnas que se pintan (las fijas, primero). */
    const pintaFilas = conActiva(nFzR, filasV, viOf(sel.r));
    const pintaCols = conActiva(nFzC, colsV, indiceVisible(visCols, sel.c));
    /* Combinadas que toca lo que se pinta. Su ancla se pinta siempre (con su fila y su columna),
     * aunque quede fuera de la ventana, porque ocupa todo el rango y las cubiertas no se ven. */
    let fusVis: ReturnType<typeof fusionesEnVentana> = [];
    if (fusiones.length > 0 && pintaFilas.length > 0 && pintaCols.length > 0) {
      const rs = pintaFilas.map((vi) => visRows[vi]!);
      const cs = pintaCols.map((ci) => visCols[ci]!);
      fusVis = fusionesEnVentana(
        fusiones,
        Math.min(...cs),
        Math.min(...rs),
        Math.max(...cs),
        Math.max(...rs),
      );
      for (const f of fusVis) {
        const vi = viOf(f.r1);
        if (vi >= 0 && !pintaFilas.includes(vi)) pintaFilas.push(vi);
        const ci = indiceVisible(visCols, f.c1);
        if (ci >= 0 && !pintaCols.includes(ci)) pintaCols.push(ci);
      }
    }
    /* Sin encabezados, ni la fila de letras ni la columna de números (Vista › Encabezados). */
    const headerCells: JSX.Element[] = [];
    if (conNumeros)
      headerCells.push(
        <div
          key="esquina"
          role="columnheader"
          aria-colindex={1}
          data-selectall="1"
          // La esquina selecciona la hoja entera (Excel/Numbers); nada en su aspecto lo
          // insinúa, así que el título es lo único que lo cuenta.
          title={t('sheet.selectAll')}
          class={`${headCls} bg-bg-subtle sticky left-0 z-30 flex cursor-cell items-center justify-end gap-0.5 px-0.5`}
          style={{ left: 0, width: `${OX}px` }}
        >
          {levelBar('row', rowLevels)}
        </div>,
      );
    for (const ci of pintaCols) {
      const c = visCols[ci]!;
      const hl = c >= rect.c1 && c <= rect.c2;
      const fzCol = c < freeze.cols; // columna congelada: pegajosa también en horizontal
      // Hay columnas ocultas a mano justo antes: la marca del borde dice dónde mostrarlas.
      const trasOcultas = c > 0 && isSpanHidden(sheet.hiddenCols, c - 1);
      headerCells.push(
        <div
          key={colName(c)}
          role="columnheader"
          aria-colindex={c + 2}
          data-colhead={c}
          title={trasOcultas ? t('sheet.hidden.colsBefore') : undefined}
          class={`${headCls} w-[96px] cursor-cell ${hl ? 'sytue-grid-head-hl' : 'bg-bg-subtle text-text-muted'} ${
            fzCol ? 'sticky z-10' : 'absolute top-0'
          } ${c === freeze.cols - 1 ? 'border-r-border-strong' : ''} ${trasOcultas ? 'sytue-grid-head-tras-ocultas' : ''}`}
          style={{ left: `${colX[c]}px`, ...(hayAnchos ? { width: `${colW(c)}px` } : {}) }}
        >
          {colName(c)}
          {asaMedida(true, c, colW(c))}
        </div>,
      );
    }

    /* Solo la ventana (ver arriba). Las filas ocultas por el filtro no se renderizan
     * (los rowheader saltan numeración, como en Excel). Congelar = sticky: la FILA
     * entera con offset top acumulado y cada CELDA de columna congelada con offset
     * left; hairline 1px border-*-strong en el borde de la zona congelada. */
    /** Al escribir, la celda crece sobre las de al lado para que se lea entera, y si su texto va
     *  ajustado o está en una columna fija, solo hacia abajo. */
    const cajaDeEdicion = (c: number, vi: number, style: CSSProperties): CSSProperties => {
      const ancho = colX[c + 1]! - colX[c]!;
      const crece = c >= freeze.cols && style.lineHeight === undefined;
      const hasta = Math.min(560, vista.left + vista.w - colX[c]! - 8);
      return {
        ...(crece && { width: 'max-content', minWidth: style.width ?? `${ancho}px` }),
        ...(crece && { maxWidth: `${Math.max(ancho, hasta)}px` }),
        height: 'auto',
        minHeight: style.height ?? `${altoDe(vi)}px`,
        whiteSpace: 'pre-wrap',
        wordBreak: 'break-word',
        overflow: 'visible',
        zIndex: '3',
      };
    };
    const rows: JSX.Element[] = [];
    for (const vi of pintaFilas) {
      const r = visRows[vi]!;
      const rowHl = r >= rect.r1 && r <= rect.r2;
      const fzRow = r < freeze.rows;
      // El filo de las filas inmovilizadas: en la cabecera, el `border-strong` del tema, que
      // va sobre su `bg-subtle`; en las celdas, el del papel (`--editor-grid-edge`), que va
      // sobre blanco en los dos temas.
      const filoFila = r === freeze.rows - 1;
      const rowEdge = filoFila ? ' border-b-border-strong' : '';
      const filoFilaCelda = filoFila ? ' border-b-[var(--editor-grid-edge)]' : '';
      const trasOcultas = r > 0 && isSpanHidden(sheet.hiddenRows, r - 1);
      const cells: JSX.Element[] = [];
      const rg = conNumeros ? rowGutterCell(r) : null;
      if (rg) cells.push(rg);
      const cabecera = (
        <div
          key="cabecera"
          role="rowheader"
          aria-colindex={1}
          data-rowhead={r}
          title={trasOcultas ? t('sheet.hidden.rowsAbove') : undefined}
          class={`${headCls} sticky z-10 w-[40px] cursor-cell ${rowHl ? 'sytue-grid-head-hl' : 'bg-bg-subtle text-text-muted'}${rowEdge} ${trasOcultas ? 'sytue-grid-head-tras-ocultas' : ''}`}
          style={{ left: `${RGUT}px`, ...(hayAltos ? { height: `${altoDe(vi)}px` } : {}) }}
        >
          {r + 1}
          {asaMedida(false, r, altoDe(vi))}
        </div>
      );
      if (conCabeceras && conNumeros) cells.push(cabecera);
      for (const ci of pintaCols) {
        const c = visCols[ci]!;
        const ref = `${colName(c)}${r + 1}`;
        const isSel = sel.c === c && sel.r === r;
        const inRange = !isSel && c >= rect.c1 && c <= rect.c2 && r >= rect.r1 && r <= rect.r2;
        // En un rango el marco lo dibuja `rangeFrame`; el ancla solo lleva su aro si va sola.
        const ringSel = isSel && !multi;
        const cs = sheet.styles?.[ref];
        // Formato de tabla: cabecera de color, banda alterna y fondo de la fila de
        // totales. Es el relleno de MENOR prioridad (el condicional y el manual ganan).
        const tinfo = tablasPintadas.length > 0 ? tableCellInfo(tablasPintadas, c, r) : null;
        const tstyle = tinfo ? tableStyleOf(tinfo.ct.table.style) : null;
        let tableBg: string | null = null;
        if (tinfo && tstyle) {
          if (tinfo.role === 'header') tableBg = tstyle.headerBg;
          else if (tinfo.role === 'total') tableBg = tstyle.band;
          else if (tinfo.banded) tableBg = tstyle.band;
        }
        // El formato condicional (relleno/barra) que aplica gana; si no, el relleno manual; si no, la tabla.
        const decor = decorMap.get(ref);
        const fill = decor?.fill ?? cs?.fill ?? tableBg;
        const fzCol = c < freeze.cols;
        let style = cellStyle(ringSel, inRange, fill, decor?.bar);
        // «General»: sin alineación propia, los números a la derecha. La propia la lleva el
        // `<div>` de dentro y manda sobre esta.
        const derecha =
          alineacionPintada(sheet.cells[ref] ?? '', engine.getValue(sheet.name, ref)) === 'right';
        // fuente/color/bordes/subrayado/valign/wrap y sangría (del lado al que se alinea)
        if (cs) style = { ...style, ...cellStyleCss(cs, derecha) };
        if (derecha && !(vistaHoja.formulas && isFormula(sheet.cells[ref] ?? '')))
          style = { ...style, textAlign: 'right' };
        // «Buscar»: amarillo en las celdas que casan y melocotón en la actual (la seleccionada).
        const hallada = searchHits.has(`${c},${r}`) || searchHits.has(`${model.active}:${c},${r}`);
        if (hallada) {
          style = { ...style, backgroundColor: isSel ? HIT_ACTIVE_BG : HIT_BG, color: HIT_INK };
        }
        if (tinfo && tstyle) {
          // Cabecera: tinta del estilo (si el usuario no la fijó) + seminegrita; totales: seminegrita.
          if (tinfo.role === 'header') {
            style = {
              ...style,
              fontWeight: '600',
              ...(cs?.color ? {} : { color: tstyle.headerFg }),
            };
          } else if (tinfo.role === 'total') {
            style = { ...style, fontWeight: '600' };
          }
        }
        // El color de letra del formato condicional gana al del estilo y al de la tabla, como su
        // relleno; no al de «Buscar», que tiene que leerse sobre el amarillo.
        if (decor?.textColor && !hallada) style = { ...style, color: decor.textColor };
        // Enlace: subrayado siempre y el azul de marca salvo que la celda ya tenga su color
        // (el del usuario, el condicional o el de «Buscar», que mandan sobre el de enlace).
        const href = enlaceEnHoja(sheet, engine, c, r);
        const marca = marcas.size > 0 ? marcas.get(ref) : undefined;
        if (href) {
          const conColor = !!cs?.color || !!decor?.textColor || hallada;
          const linea = style?.['textDecorationLine'];
          style = {
            ...style,
            ...(conColor ? {} : { color: ACCENT }),
            textDecorationLine: !linea
              ? 'underline'
              : linea.includes('underline')
                ? linea
                : `${linea} underline`,
          };
        }
        // Validación no estricta: marca en rojo el valor que no cumple (avisar, no bloquear).
        // ponytail: se coteja el TEXTO crudo; las celdas con FÓRMULA no se marcan (evaluar
        // su resultado —o una validación tipo `formula`— pediría el motor en el render).
        if (validRects.length > 0) {
          const dv = validacionEn(c, r);
          const raw = sheet.cells[ref] ?? '';
          if (dv && !dv.strict && !isFormula(raw) && noCumple(dv, raw)) {
            style = { ...style, outline: `1px solid ${DANGER}`, outlineOffset: '-1px' };
          }
        }
        if (
          fillRect &&
          c >= fillRect.c1 &&
          c <= fillRect.c2 &&
          r >= fillRect.r1 &&
          r <= fillRect.r2
        ) {
          // Previsualización del autorelleno: contorno discontinuo del destino.
          style = { ...style, outline: `1px dashed ${ACCENT}`, outlineOffset: '-2px' };
        }
        style = {
          ...style,
          left: `${colX[c]}px`,
          ...(hayAnchos ? { width: `${colW(c)}px` } : {}),
          ...(hayAltos ? { height: `${altoDe(vi)}px` } : {}),
        };
        if (marca) style = conMarcaDeComentario(style);
        // La cruz de la celda activa: un velo sobre lo que haya, que deja ver los rellenos.
        if (vistaHoja.cruz && !isSel && !inRange && (c === sel.c || r === sel.r))
          style = { ...style, boxShadow: VELO_CRUZ };
        if (ref === refResalte) style = { ...style, boxShadow: RESALTE_COMENTARIO };
        const enEdicion = !espejo && isSel && htmlEnEdicion !== null;
        // Combinada: el ancla ocupa todo el rango (encima de las cubiertas) y las cubiertas no se ven.
        const fu = fusVis.length > 0 ? fusionEn(fusVis, c, r) : null;
        if (fu && fu.c1 === c && fu.r1 === r) {
          const c2 = Math.min(fu.c2, nCols - 1);
          const ultimoVi = Math.max(vi, primeroDesde(visRows, fu.r2 + 1) - 1);
          style = {
            ...style,
            width: `${colX[c2 + 1]! - colX[c]!}px`,
            height: `${topDe(ultimoVi + 1) - topDe(vi)}px`,
            zIndex: '2',
          };
        } else if (fu) {
          style = { ...style, visibility: 'hidden' };
        }
        // Editable = celda desbloqueada y sin fórmula oculta; contentEditable=false hace
        // que el propio navegador impida teclear (evita revelar/borrar la fórmula oculta).
        const cellEditable = canEditCellContent(
          protectedSheet,
          estiloParaMi(sheet.protect, ref, cs, yo()),
          sheet.cells[ref] ?? '',
        );
        cells.push(
          <div
            key={ref}
            // El `id` es lo que apunta el `aria-activedescendant` de la rejilla: sin él, un
            // lector de pantalla no tiene forma de saber en qué celda está el cursor.
            id={espejo ? undefined : cellDomId(ref)}
            data-ref={ref}
            data-c={c}
            data-r={r}
            role="gridcell"
            aria-colindex={c + 2}
            aria-rowindex={r + 2}
            aria-selected={isSel || inRange}
            // ARIA 1.2 sí admite `aria-readonly` en `gridcell` (es como se anuncia una
            // celda de hoja protegida); la tabla de oxlint aún no lo recoge.
            // oxlint-disable-next-line jsx-a11y/role-supports-aria-props
            aria-readonly={protectedSheet && !cellEditable ? true : undefined}
            title={tituloDeCelda(href ? t('sheet.link.cellHint', { url: href }) : null, marca, t)}
            // `aria-description` es global en ARIA 1.3 (el lector lee el comentario tras el
            // valor); la tabla de oxlint aún no lo recoge.
            // oxlint-disable-next-line jsx-a11y/role-supports-aria-props
            aria-description={
              [
                isSel && avisoEntrada ? textoDeAviso(avisoEntrada) : '',
                marca ? textoDeMarca(marca, t) : '',
              ]
                .filter(Boolean)
                .join('. ') || undefined
            }
            contentEditable={!espejo && cellEditable}
            spellcheck={false}
            // `--editor-grid-line` y NO `border-border`: la celda se pinta sobre
            // --editor-page-bg, que es papel blanco en los DOS temas, mientras que
            // `border-border` es un token de tema que en oscuro se aclara para
            // contrastar contra fondos oscuros. El resultado era una línea casi
            // blanca sobre blanco y la cuadrícula desaparecía en modo noche. Es el
            // mismo motivo por el que la tinta de la regla tampoco sale de los
            // tokens de tema (ver editor.css). Y por lo mismo el filo de lo
            // inmovilizado es `--editor-grid-edge` y no `border-border-strong`, que
            // es el de la cabecera (superficie-hoja.css).
            class={`h-[24px] w-[96px] shrink-0 overflow-hidden border-r border-b ${sheet.hideGrid ? 'border-transparent' : 'border-[var(--editor-grid-line)]'} bg-[var(--editor-page-bg)] px-1 text-sm leading-[24px] whitespace-nowrap tabular-nums outline-none ${
              fzCol ? 'sticky z-10' : 'absolute top-0'
            } ${c === freeze.cols - 1 ? 'border-r-[var(--editor-grid-edge)]' : ''}${filoFilaCelda}`}
            style={enEdicion ? { ...style, ...cajaDeEdicion(c, vi, style) } : style}
            dangerouslySetInnerHTML={{
              __html: enEdicion
                ? htmlEnEdicion
                : isSel && editing
                  ? escapeHtml(fx) // la imagen de un panel sigue lo que se escribe en el otro
                  : cellHtml(ref),
            }}
          />,
        );
      }
      rows.push(
        <div
          key={r}
          role="row"
          aria-rowindex={r + 2}
          class={`flex ${fzRow ? 'sticky z-20 bg-[var(--editor-page-bg)]' : 'absolute left-0'}`}
          style={{
            top: `${topDe(vi)}px`,
            width: `${gridW}px`,
            height: `${altoDe(vi)}px`,
            // Lo que se escribe tapa las filas de abajo.
            ...(editing && r === sel.r && !fzRow && { zIndex: '15' }),
          }}
        >
          {cells}
        </div>,
      );
    }

    /* Canalón de esquema de COLUMNAS: fila pegajosa sobre las cabeceras con un
     * carril por nivel (vertical) y su barra de niveles en la esquina. Inerte
     * (null) sin grupos de columna. */
    const colGutterRow =
      CGUT === 0 || !conLetras ? null : (
        <div
          role="presentation"
          class="sticky top-0 z-30 flex"
          style={{ height: `${CGUT}px`, width: `${gridW}px` }}
        >
          {conNumeros && (
            <div
              class="border-border bg-bg-subtle sticky left-0 z-40 flex items-center justify-end gap-0.5 border-r border-b px-0.5"
              style={{ left: 0, width: `${OX}px`, height: `${CGUT}px` }}
            >
              {levelBar('col', colLevels)}
            </div>
          )}
          {pintaCols.map((ci) => {
            const c = visCols[ci]!;
            const fzCol = c < freeze.cols;
            return (
              <div
                key={c}
                role="presentation"
                class={`border-border bg-bg-subtle flex shrink-0 flex-col border-r border-b ${fzCol ? 'sticky z-10' : 'absolute top-0'}`}
                style={{ width: `${colW(c)}px`, height: `${CGUT}px`, left: `${colX[c]}px` }}
              >
                {Array.from({ length: colLevels }, (_, l) => {
                  const tg = laneToggle(colGroups, c, l + 1, nCols, sheet.summary?.left);
                  return (
                    <div
                      key={l}
                      class="relative flex items-center justify-center"
                      style={{ height: `${OUTLINE_STEP}px`, width: '100%' }}
                    >
                      {tg ? (
                        toggleBtn('col', tg)
                      ) : laneLine(colGroups, c, l + 1) ? (
                        <span
                          aria-hidden="true"
                          class="bg-border-strong"
                          style={{ height: '1px', width: '100%' }}
                        />
                      ) : null}
                    </div>
                  );
                })}
              </div>
            );
          })}
        </div>
      );

    return { canal: colGutterRow, letras: headerCells, filas: rows };
  };
  const {
    canal: colGutterRow,
    letras: headerCells,
    filas: rows,
  } = pintarVentana(vista, panel, false);

  /* Asa de autorelleno: cuadrado en la esquina inferior-derecha de la selección.
   * ponytail: con z-10 queda tapada si la selección cae DENTRO de filas
   * congeladas (contexto z-20); subirla haría que flotara sobre las cabeceras
   * al hacer scroll. Caso raro; se asume. */
  /* Desplegable de validación de lista sobre la celda activa (afín al asa de
   * relleno: absoluto en el mismo origen que la rejilla). Oculto si la fila del
   * ancla está filtrada. */
  const selVi = editing ? -1 : viOf(sel.r);
  const selRaw = sheet.cells[refOf(sel)] ?? '';
  const validDropdown =
    selValidation && selVi >= 0 ? (
      <div
        ref={validRef}
        class="absolute z-10"
        style={{ left: `${colX[sel.c + 1]! - 18}px`, top: `${topDe(selVi)}px` }}
      >
        <button
          type="button"
          class={`border-border bg-bg-subtle text-text-muted hover:bg-selected hover:text-text text-2xs flex h-[24px] w-[18px] items-center justify-center border-l leading-none ${FOCUS_RING}`}
          aria-label={t('sheet.validation.pick', { ref: refOf(sel) })}
          aria-haspopup="listbox"
          aria-expanded={validOpen}
          title={t('sheet.pickFromList')}
          onMouseDown={(e) => e.preventDefault()}
          onClick={() => setValidOpen((v) => !v)}
        >
          ▾
        </button>
        {validOpen && (
          <ul
            role="listbox"
            aria-label={t('sheet.validation.allowed', { ref: refOf(sel) })}
            class="sytue-menu-surface border-border absolute top-full right-0 z-[var(--z-popover)] mt-0.5 max-h-56 w-max min-w-24 overflow-auto rounded-lg border py-1 shadow-[var(--shadow-md)]"
          >
            {(selValidation.values ?? []).map((val) => (
              <li key={val}>
                <button
                  type="button"
                  role="option"
                  aria-selected={textoLiteral(selRaw) === val}
                  class={`text-text hover:bg-bg-subtle aria-selected:bg-selected block w-full px-2 py-0.5 text-left text-sm pointer-coarse:min-h-[max(44px,2.75rem)] ${FOCUS_RING}`}
                  onMouseDown={(e) => e.preventDefault()}
                  onClick={() => pickValue(val)}
                >
                  {val}
                </button>
              </li>
            ))}
          </ul>
        )}
      </div>
    ) : null;

  /* Chip del enlace de la celda activa (Sheets lo enseña igual, debajo de la celda), o el de la
   * figura elegida, debajo de ella: el
   * `Button` con `href` de la suite, que es un <a> de verdad —clic central, «copiar
   * dirección» y lector de pantalla como en cualquier enlace— con el aspecto de botón (el
   * mismo `ui.Boton` secundario de la app nativa). Sin `noopener` la página abierta podría
   * mover la nuestra. */
  // Escribiendo en la celda no hay chip (como en la app nativa): taparía la fila de abajo
  // y el desplegable de funciones mientras el destino aún no es el definitivo.
  const conEnlace = (sheet.figures ?? []).find((f) => f.id === figuraElegida && f.link);
  const selHref =
    conEnlace?.link ?? (selVi >= 0 && !editing ? enlaceEnHoja(sheet, engine, sel.c, sel.r) : null);
  const linkChip = selHref ? (
    <Button
      href={selHref}
      target="_blank"
      rel="noopener noreferrer"
      variant="secondary"
      size="xs"
      leadingIcon={<EditorIcon name="link" size="md" />}
      data-enlace-celda
      class="absolute z-10 max-w-64"
      style={
        conEnlace
          ? { left: `${conEnlace.x}px`, top: `${pieDeFigura(conEnlace) + 4}px` }
          : { left: `${colX[sel.c]}px`, top: `${topDe(selVi + 1) + 4}px` }
      }
      aria-label={t('sheet.link.open', { url: selHref })}
      title={selHref}
      // Sin robar el foco a la rejilla: tras abrir, las flechas siguen moviendo la selección.
      onMouseDown={(e) => e.preventDefault()}
    >
      <span class="truncate">{rotuloDeEnlace(selHref)}</span>
    </Button>
  ) : null;

  /* El mensaje de entrada de la validación, debajo de la celda (y del chip del enlace, si lo
   * hay). Se cierra con Esc; el lector de pantalla lo oye en la descripción de la celda. */
  const avisoDeCelda =
    avisoEntrada && selVi >= 0 ? (
      <div
        aria-hidden="true"
        data-aviso-entrada
        class="sytue-popover-surface border-border text-text pointer-events-none absolute z-10 max-w-64 min-w-32 rounded-lg border px-2 py-1.5 text-xs leading-4 whitespace-pre-wrap shadow-[var(--shadow-md)]"
        style={{
          left: `${colX[sel.c]}px`,
          top: `${topDe(selVi + 1) + (linkChip && !conEnlace ? 32 : 4)}px`,
        }}
      >
        {avisoEntrada.promptTitle && (
          <strong class="block font-semibold">{avisoEntrada.promptTitle}</strong>
        )}
        {avisoEntrada.prompt}
      </div>
    ) : null;

  /* Rastrear precedentes y dependientes: el marco de cada celda o rango y una flecha con la
   * celda rastreada. Los precedentes van a trazos y los dependientes, con línea llena: el
   * sentido se distingue también sin ver la punta. */
  const marcasDeRastreo = (() => {
    if (!rastro) return null;
    /** Rectángulo en px de un rango, recortado a lo que se pinta; null si no se ve nada. */
    const caja = (x: Rect): { x: number; y: number; w: number; h: number } | null => {
      if (x.c1 >= nCols) return null;
      const top = primeroDesde(visRows, x.r1);
      const bot = primeroDesde(visRows, x.r2 + 1) - 1;
      const w = colX[Math.min(x.c2, nCols - 1) + 1]! - colX[x.c1]!;
      return bot < top || w <= 0
        ? null
        : { x: colX[x.c1]!, y: topDe(top), w, h: topDe(bot + 1) - topDe(top) };
    };
    const yo = caja({ c1: rastro.de.c, r1: rastro.de.r, c2: rastro.de.c, r2: rastro.de.r });
    const otras = rastro.aqui.flatMap((x) => caja(x) ?? []);
    if (!yo || otras.length === 0) return null;
    const centro = (b: { x: number; y: number; w: number; h: number }): [number, number] => [
      b.x + b.w / 2,
      // De una columna entera, el principio: el centro queda fuera de la pantalla.
      b.y + Math.min(b.h, 4 * CELL_H) / 2,
    ];
    return (
      <svg
        aria-hidden="true"
        data-rastreo={rastro.tipo}
        class="pointer-events-none absolute top-0 left-0 z-[5]"
        width={gridW}
        height={gridH}
        fill="none"
      >
        {otras.map((b, i) => {
          const [de, a] =
            rastro.tipo === 'prec' ? [centro(b), centro(yo)] : [centro(yo), centro(b)];
          return (
            <g
              key={i}
              stroke={ACCENT}
              stroke-width="1.5"
              stroke-dasharray={rastro.tipo === 'prec' ? '5 3' : undefined}
            >
              <rect x={b.x + 1} y={b.y + 1} width={b.w - 2} height={b.h - 2} />
              <path d={`M${de[0]} ${de[1]}L${a[0]} ${a[1]}`} />
              <circle cx={de[0]} cy={de[1]} r="3" fill={ACCENT} stroke="none" />
              <path d={puntaDeFlecha(de, a)} fill={ACCENT} stroke="none" />
            </g>
          );
        })}
      </svg>
    );
  })();

  /* Dónde corta cada página al imprimir. */
  const vistaDeSaltos = (vista: Vista): JSX.Element | null =>
    paginasImpresas ? (
      <SaltosDePagina
        paginas={paginasImpresas}
        print={sheet.print}
        xDe={(n) => colX[Math.min(n - 1, nCols)]!}
        yDe={(n) => topDe(primeroDesde(visRows, n - 1))}
        vista={vista}
        fijo={ctx.soloLectura}
        bajoPunto={posFromPoint}
        onMover={(filas, de, a) =>
          ponHojaActiva(conImpresion(sheet, moverSalto(sheet.print, filas, de, a)))
        }
      />
    ) : null;

  const fillHandleVi = editing || dedo ? -1 : viOf(rect.r2);
  const fillHandle =
    fillHandleVi < 0 ? null : (
      <div
        aria-hidden="true"
        class="absolute z-10 h-[7px] w-[7px] cursor-crosshair border border-[var(--editor-page-bg)]"
        style={{
          background: ACCENT,
          left: `${colX[rect.c2 + 1]! - 4}px`,
          top: `${topDe(fillHandleVi + 1) - 4}px`,
          touchAction: 'none',
        }}
        onPointerDown={onFillDown}
        onPointerMove={onFillMove}
        onPointerUp={onFillUp}
        onPointerCancel={onFillCancel}
      />
    );

  /* Los dos tiradores del rango, con el dedo: un círculo en `ACCENT` con borde de papel,
   * centrado en cada esquina, dentro de una caja de 44 px que es lo que coge el dedo. Con una
   * celda sola también están: es como se empieza un rango sin ratón. Una celda combinada los
   * lleva en las esquinas de lo que se ve. En `z-40`, ENCIMA de las cabeceras (`z-20` y
   * `z-30`): el de A1 tiene el centro en su esquina, y debajo solo asomaba una cuña. */
  const tiradores = (() => {
    if (!dedo || editing || rect.c1 >= nCols) return null;
    let { c1, c2, r1, r2 } = rect;
    const fu = !ext ? fusionEn(fusiones, sel.c, sel.r) : null;
    if (fu) ({ c1, c2, r1, r2 } = fu);
    const viIni = viOf(r1);
    const viFin = viOf(r2);
    if (viIni < 0 || viFin < 0) return null;
    const xIni = colX[c1]!;
    const xFin = colX[Math.min(c2, nCols - 1) + 1]!;
    const yIni = topDe(viIni);
    const yFin = topDe(viFin + 1);
    const esquinas: [Tirador, number, number][] = [
      ['inicio', xIni, yIni],
      ['fin', xFin, yFin],
    ];
    return (
      <>
        {esquinas.map(([tirador, x, y]) => (
          <div
            key={`tirador-${tirador}`}
            aria-hidden="true"
            data-tirador={tirador}
            class="absolute z-40 grid touch-none place-items-center select-none"
            style={{
              left: `${x - ZONA_TIRADOR}px`,
              top: `${y - ZONA_TIRADOR}px`,
              width: `${2 * ZONA_TIRADOR}px`,
              height: `${2 * ZONA_TIRADOR}px`,
            }}
            onPointerDown={(e) => onTiradorDown(e, tirador)}
            onPointerMove={gestoTirador.onPointerMove}
            onPointerUp={gestoTirador.onPointerUp}
            onPointerCancel={gestoTirador.onPointerCancel}
            onLostPointerCapture={gestoTirador.onLostPointerCapture}
          >
            <span
              class="block rounded-full border-[1.5px] border-[var(--editor-page-bg)]"
              style={{
                background: ACCENT,
                width: `${2 * RADIO_TIRADOR}px`,
                height: `${2 * RADIO_TIRADOR}px`,
              }}
            />
          </div>
        ))}
        {!ctx.soloLectura && (
          <div
            key="asa-relleno-tactil"
            aria-hidden="true"
            data-asa-relleno="tactil"
            class="absolute z-40 grid touch-none place-items-center select-none"
            style={{
              left: `${(xIni + xFin) / 2 - ZONA_TIRADOR}px`,
              top: `${yFin - ZONA_TIRADOR}px`,
              width: `${2 * ZONA_TIRADOR}px`,
              height: `${2 * ZONA_TIRADOR}px`,
            }}
            onPointerDown={onAsaTactilDown}
            onPointerMove={gestoRellenoTactil.onPointerMove}
            onPointerUp={gestoRellenoTactil.onPointerUp}
            onPointerCancel={gestoRellenoTactil.onPointerCancel}
            onLostPointerCapture={gestoRellenoTactil.onLostPointerCapture}
          >
            <span
              class="block rounded-[2px] border-[1.5px] border-[var(--editor-page-bg)]"
              style={{
                background: ACCENT,
                width: `${LADO_ASA_TACTIL}px`,
                height: `${LADO_ASA_TACTIL}px`,
              }}
            />
          </div>
        )}
      </>
    );
  })();

  /* Autofiltro persistente: flechas en la fila de encabezados; al abrir una,
   * lista de valores distintos con casillas (excluir = ocultar filas). Valores
   * ordenados es-ES, «(Vacías)» al final. Solo se calcula la columna abierta. */
  const af = afVisto;
  const afHeaderVi = af ? viOf(af.row) : -1;
  const filterEntries = (col: number): SlicerEntry[] => {
    // Hasta la última fila usada, que es hasta donde se filtra: debajo no hay «(Vacías)».
    const fin = engine.usedRange(sheet.name).maxRow;
    const fila = new Map<string, number>(); // la primera con cada valor
    for (let r = (af?.row ?? 0) + 1; r <= fin; r++) {
      const texto = cellText(engine, sheet.name, col, r);
      if (!fila.has(texto)) fila.set(texto, r);
    }
    // Se agrupan por su valor y se leen como en la hoja: una fecha, como fecha.
    return slicerEntries([...fila.keys()], af?.excl?.[String(col)] ?? []).map((e) => {
      const r = fila.get(e.value) ?? 0;
      const label = verCelda(
        engine.getValue(sheet.name, refOf({ c: col, r })),
        sheet.formats?.[refOf({ c: col, r })],
      );
      return e.value === '' || label === e.value ? e : { ...e, label };
    });
  };
  /** Los valores de una columna del autofiltro, hasta la última fila usada. */
  const valoresFiltrados = (col: number): CellValue[] => {
    const desde = (af?.row ?? 0) + 1;
    const n = Math.max(0, engine.usedRange(sheet.name).maxRow - desde + 1);
    return Array.from({ length: n }, (_, k) => engine.getValue(sheet.name, A1(col, desde + k)));
  };
  /** Los colores y los iconos que se ven en el cuerpo de la columna, para filtrar por ellos. */
  const hayEnColumna = (col: number): LoQueHay => {
    const estilo = estiloVisto(sheet, engine);
    const desde = (af?.row ?? 0) + 1;
    return loQueHay(
      Array.from({ length: Math.max(0, nRows - desde) }, (_, i) => ({
        v: '',
        style: estilo(col, desde + i),
      })),
    );
  };
  /* Si la fila de encabezados del filtro está congelada (lo habitual: cabecera fija), sus
   * flechas viven DENTRO de esa fila pegajosa: como capa suelta quedaban bajo ella (z-20 contra
   * z-10) y no se veían ni se podían pulsar. */
  const filtroEnFila = !!af && afHeaderVi >= 0 && af.row < freeze.rows;
  const flechasDeFiltro = (espejo: boolean): JSX.Element[] | null =>
    af && afHeaderVi >= 0
      ? Array.from({ length: af.c2 - af.c1 + 1 }, (_, k) => af.c1 + k).map((c) => {
          const active =
            (af.excl?.[String(c)]?.length ?? 0) > 0 || af.cond?.[String(c)] !== undefined;
          const open = !espejo && filterCol === c;
          return (
            <div
              key={`filter-${c}`}
              ref={open ? filterRef : null}
              class="absolute z-10"
              style={{
                left: `${colX[c + 1]! - 16}px`,
                top: filtroEnFila ? '0px' : `${topDe(afHeaderVi)}px`,
              }}
            >
              <button
                type="button"
                /* Con el dedo se pulsa medio rótulo: 14 px no se aciertan, y hacia abajo ya
                   es la primera fila de datos. */
                class={`relative mx-auto mt-[3px] flex h-[18px] w-[14px] items-center justify-center rounded-[3px] border bg-[var(--editor-page-bg)] pointer-coarse:before:absolute pointer-coarse:before:-top-[3px] pointer-coarse:before:-right-[2px] pointer-coarse:before:-bottom-[3px] pointer-coarse:before:-left-[30px] pointer-coarse:before:content-[''] ${FOCUS_RING} ${
                  active
                    ? 'border-[var(--editor-select)] text-[var(--editor-select)]'
                    : 'border-[var(--editor-grid-line)] text-[var(--sytue-neutral-600)] hover:border-[var(--editor-select)] hover:text-[var(--editor-select)]'
                }`}
                aria-label={t('sheet.filter.of', { col: colName(c) })}
                aria-haspopup="listbox"
                aria-expanded={open}
                title={t('sheet.filter.action', { col: colName(c) })}
                onMouseDown={(e) => e.preventDefault()}
                onClick={() => {
                  setFilterCol(open ? null : c);
                  setCondOpen(false);
                }}
              >
                <svg width="8" height="8" viewBox="0 0 8 8" aria-hidden="true">
                  <path
                    d="M1 2.5 4 5.5 7 2.5"
                    fill="none"
                    stroke="currentColor"
                    stroke-width="1.5"
                    stroke-linecap="round"
                    stroke-linejoin="round"
                  />
                </svg>
              </button>
              {open && (
                /* Arranca en el borde izquierdo de la columna, como en Excel y Calc: pegado
                 * al «▾» por la derecha, en la columna A se salía de la rejilla y se cortaba. */
                <div
                  ref={panelFiltroRef}
                  class="sytue-menu-surface border-border absolute top-full z-[var(--z-popover)] mt-0.5 max-h-56 w-max min-w-32 overflow-auto rounded-lg border py-1 shadow-[var(--shadow-md)]"
                  style={{ left: `${colX[c]! - (colX[c + 1]! - 16)}px` }}
                >
                  <FiltroVistasBarra
                    views={vistas.of(sheet.name)}
                    activeId={vistaActiva?.id ?? null}
                    onSelect={(id) => vistas.select(sheet.name, id)}
                    onSave={(name) =>
                      vistas.add(sheet.name, viewFromFilter(crypto.randomUUID(), name, af))
                    }
                    onDelete={() => vistaActiva && vistas.remove(sheet.name, vistaActiva.id)}
                    onPromote={
                      sheet.protect && sheet.protect.autoFilter !== true
                        ? null
                        : () => {
                            if (!vistaActiva || !sheet.autofilter) return;
                            applySheet({
                              autofilter: withCriterios(sheet.autofilter, vistaActiva),
                            });
                            vistas.select(sheet.name, null);
                          }
                    }
                  />
                  <div role="menu" class="px-1">
                    {(['asc', 'desc'] as const).map((dir) => (
                      <MenuItem
                        key={dir}
                        size="sm"
                        icon={
                          <EditorIcon name={dir === 'asc' ? 'sortAsc' : 'sortDesc'} size="md" />
                        }
                        onClick={() => {
                          setFilterCol(null);
                          dispatchSheetCommand('filtersort', JSON.stringify({ col: c, dir }));
                        }}
                      >
                        {t(dir === 'asc' ? 'data.sortAsc' : 'data.sortDesc')}
                      </MenuItem>
                    ))}
                    <MenuSeparator />
                    <MenuItem
                      size="sm"
                      icon={<EditorIcon name="filter" size="md" />}
                      onClick={() => setCondOpen(!condOpen)}
                    >
                      {t('filtro.byCondition')}
                    </MenuItem>
                    <MenuSeparator />
                  </div>
                  {condOpen ? (
                    <FiltroCondicion
                      current={af.cond?.[String(c)]}
                      hay={hayEnColumna(c)}
                      onApply={(cond) => {
                        editarFiltro('filtercond', { col: c, cond });
                        setCondOpen(false);
                        setFilterCol(null);
                      }}
                      onBack={() => setCondOpen(false)}
                    />
                  ) : (
                    <FiltroValores
                      entradas={filterEntries(c)}
                      rotulo={t('sheet.filter.values', { col: colName(c) })}
                      onPoner={(value, hidden) =>
                        editarFiltro('filterset', { col: c, value, hidden })
                      }
                    />
                  )}
                </div>
              )}
            </div>
          );
        })
      : null;
  const filterOverlay = flechasDeFiltro(false);
  if (filtroEnFila && filterOverlay && af) {
    const k = rows.findIndex((fila) => fila.key === af.row);
    const fila = rows[k];
    if (fila)
      rows[k] = cloneElement(
        fila,
        null,
        ...toChildArray((fila as VNode<{ children?: ComponentChildren }>).props.children),
        ...filterOverlay,
      );
  }

  /* Contorno de cada tabla + separador bajo su cabecera (una capa por tabla, sin
   * tocar los bordes de celda). Se usa la banda VISIBLE (mín/máx índice de fila
   * tras el filtro): si el cuerpo se colapsa, el marco se ciñe a lo que se ve. */
  const tableOverlays = tablasPintadas.flatMap((ct, ti) => {
    const top = primeroDesde(visRows, ct.rect.r1);
    const bot = primeroDesde(visRows, ct.rect.r2 + 1) - 1;
    if (bot < top || ct.rect.c1 >= nCols) return [];
    const c2 = Math.min(ct.rect.c2, nCols - 1);
    const tstyle = tableStyleOf(ct.table.style);
    const left = colX[ct.rect.c1]!;
    const width = colX[c2 + 1]! - left;
    const els: JSX.Element[] = [
      <div
        key={`tbl-${ti}`}
        aria-hidden="true"
        class="pointer-events-none absolute z-10"
        style={{
          left: `${left}px`,
          top: `${topDe(top)}px`,
          width: `${width}px`,
          height: `${topDe(bot + 1) - topDe(top)}px`,
          border: `1px solid ${tstyle.border}`,
          boxSizing: 'border-box',
        }}
      />,
    ];
    if (ct.headers) {
      const hv = viOf(ct.bodyR1 - 1);
      if (hv >= 0) {
        els.push(
          <div
            key={`tbl-${ti}-h`}
            aria-hidden="true"
            class="pointer-events-none absolute z-10"
            style={{
              left: `${left}px`,
              top: `${topDe(hv + 1)}px`,
              width: `${width}px`,
              borderTop: `1.5px solid ${tstyle.border}`,
            }}
          />,
        );
      }
    }
    return els;
  });

  /* Marco del rango seleccionado: un único recuadro alrededor de todo el rango (el tinte sigue
   * siendo por celda). Una sola capa por render, con la geometría de colX/visRows como las de
   * tabla, y acotada a lo que existe: seleccionar una columna entera no pide una caja de un
   * millón de filas. Sin rango (una celda) no hay marco: la celda lleva su propio aro. */
  const rangeFrame = (() => {
    if (!multi || rect.c1 >= nCols) return null;
    const top = primeroDesde(visRows, rect.r1);
    const bot = primeroDesde(visRows, rect.r2 + 1) - 1;
    if (bot < top) return null;
    const left = colX[rect.c1]!;
    const right = colX[Math.min(rect.c2, nCols - 1) + 1]!;
    return (
      <div
        key="marco-rango"
        aria-hidden="true"
        // z-[5] y no z-10: así queda BAJO las filas y columnas congeladas (sticky z-10) y no
        // se pinta por encima de ellas cuando la selección está desplazada tras una.
        class="pointer-events-none absolute z-[5]"
        style={{
          left: `${left}px`,
          // `topDe` y no `top * CELL_H`: con filas más altas el marco se quedaba corto.
          top: `${topDe(top)}px`,
          width: `${right - left}px`,
          height: `${topDe(bot + 1) - topDe(top)}px`,
          boxShadow: `inset 0 0 0 2px ${ACCENT}`,
        }}
      />
    );
  })();

  /* ----- estado derivado de la edición de fórmulas (fórmulas cortas: barato) ----- */
  const ac = fxEdit ? acAt(fxEdit.text, fxEdit.caret) : null;
  const acOpen = !!ac && !acDismissed;
  useMobileBack(acOpen, () => setAcDismissed(true));
  const acIdx = Math.min(acIndex, Math.max(0, (ac?.items.length ?? 0) - 1));
  const argHint =
    fxEdit && !acOpen ? argHintAt(fxEdit.text, fxEdit.caret, regionHoja().decimal === ',') : null;
  const argSig = argHint ? lookupSignature(nombreIngles(argHint.name, regionHoja())) : undefined;
  const fxRefs = fxEdit ? extractRefs(fxEdit.text, resolveStructuredRect) : [];
  const editVi = viOf(sel.r);

  /** Lista sobria de autocompletado: funciones (con su descripción), nombres de
   *  tabla y columnas de tabla (referencias estructuradas Tabla[Columna]). */
  const autoList = (surface: 'cell' | 'bar'): JSX.Element => (
    <ul
      role="listbox"
      aria-label={t('sheet.suggestions')}
      class="sytue-menu-surface border-border max-h-56 w-max max-w-[380px] min-w-[240px] overflow-auto rounded-lg border py-1 shadow-[var(--shadow-md)] max-md:max-w-[calc(100vw-8rem)]"
    >
      {(ac?.items ?? []).map((item, i) => {
        const sig =
          item.kind === 'fn' ? lookupSignature(nombreIngles(item.label, regionHoja())) : undefined;
        const hint =
          item.kind === 'table'
            ? t('sheet.ac.table')
            : item.kind === 'name'
              ? t('sheet.ac.name')
              : item.kind === 'column'
                ? t('sheet.ac.column')
                : sig?.summary;
        return (
          <li key={`${item.kind}:${item.label}`}>
            <button
              type="button"
              role="option"
              aria-selected={i === acIdx}
              class={`flex w-full items-baseline gap-2 px-2 py-0.5 text-left text-sm pointer-coarse:min-h-[max(44px,2.75rem)] pointer-coarse:items-center ${
                i === acIdx ? 'bg-selected text-text' : 'text-text hover:bg-bg-subtle'
              } ${FOCUS_RING}`}
              onMouseDown={(e) => {
                e.preventDefault(); // no robar el foco del editor
                setAcIndex(i);
                acceptAc(surface, item);
              }}
            >
              <span class="font-medium tabular-nums">{item.label}</span>
              {hint ? (
                <span class="text-text-muted min-w-0 flex-1 truncate text-xs">{hint}</span>
              ) : null}
            </button>
          </li>
        );
      })}
    </ul>
  );

  /** Tooltip de firma con el argumento actual resaltado (del catálogo). En el teléfono, él y
   *  la lista no pasan del ancho que queda a la derecha de la «fx»: se salían de la pantalla. */
  const hintContent =
    argHint && argSig
      ? (() => {
          const sp = splitSignature(argSig.args);
          const active = Math.min(argHint.argIndex, Math.max(0, sp.params.length - 1));
          return (
            <div class="sytue-popover-surface border-border w-max max-w-[400px] rounded-lg border px-2 py-1 text-xs shadow-[var(--shadow-md)] max-md:max-w-[calc(100vw-8rem)]">
              <div class="text-text">
                <span class="font-medium">{nombreLocal(sp.name, regionHoja())}</span>
                <span>(</span>
                {sp.params.map((p, i) => (
                  <span key={i}>
                    {i > 0 ? '; ' : ''}
                    <span class={i === active ? 'text-text font-semibold' : 'text-text-muted'}>
                      {p}
                    </span>
                  </span>
                ))}
                <span>)</span>
              </div>
              <div class="text-text-muted mt-0.5">{argSig.summary}</div>
            </div>
          );
        })()
      : null;

  /** Marcos de color sobre las celdas referenciadas por la fórmula en edición
   *  (mismo color que el tinte del texto de esa referencia). */
  const rangeOverlays = fxEdit
    ? fxRefs
        .filter((r) => r.sheet === undefined || r.sheet === sheet.name)
        .map((r, i) => {
          if (r.rect.c1 >= nCols) return null;
          const vi1 = viOf(Math.min(r.rect.r1, nRows - 1));
          const vi2 = viOf(Math.min(r.rect.r2, nRows - 1));
          if (vi1 < 0 || vi2 < 0) return null;
          const c2 = Math.min(r.rect.c2, nCols - 1);
          const color = refColor(r.colorIndex);
          return (
            <div
              key={`fxref-${r.start}-${i}`}
              aria-hidden="true"
              class="pointer-events-none absolute z-10"
              style={{
                left: `${colX[r.rect.c1]}px`,
                top: `${topDe(vi1)}px`,
                width: `${colX[c2 + 1]! - colX[r.rect.c1]!}px`,
                height: `${topDe(vi2 + 1) - topDe(vi1)}px`,
                border: `1.5px solid ${color}`,
                background: `color-mix(in srgb, ${color} 8%, transparent)`,
                boxSizing: 'border-box',
              }}
            />
          );
        })
    : null;

  /* Cursores remotos de los peers sobre la hoja activa: marco de color en su
   * celda/rango + etiqueta con el nombre (se desvanece al parar). Efímero; se
   * salta si el peer está en otra hoja o su fila está oculta (sheetPeerBox → null). */
  const peerCursorOverlay = ctx.peerCursors.map((pc) => {
    if (pc.pos.kind !== 'sheet') return null;
    const sitio = resolverPosHoja(model.sheets, pc.pos);
    if (sitio === null || sitio.sheet !== model.active) return null;
    const box = sheetPeerBox(sitio.pos, { colX, visRows, oy: OY, cellH: CELL_H, rowTop });
    if (box === null) return null;
    return (
      <div
        key={pc.id}
        aria-hidden="true"
        class="pointer-events-none absolute z-10"
        style={{
          left: `${box.left}px`,
          top: `${box.top}px`,
          width: `${box.width}px`,
          height: `${box.height}px`,
          boxShadow: `inset 0 0 0 2px ${pc.color}`,
          boxSizing: 'border-box',
        }}
      >
        <span
          key={cursorPosKey(pc.pos)}
          class="sytue-peer-label text-2xs absolute -top-[15px] left-0 max-w-[160px] truncate rounded-sm px-1 py-px leading-tight font-medium text-white"
          style={{ background: pc.color }}
        >
          {peerName(pc.name, t('header.peerUnnamed'))}
        </span>
      </div>
    );
  });

  /** Autocompletado o hint bajo la celda en edición (superficie «cell»). */
  const cellFxPopover =
    fxEdit?.surface === 'cell' && editVi >= 0 && (acOpen || hintContent) ? (
      <div
        class="absolute z-[var(--z-popover)]"
        style={{ left: `${colX[sel.c]}px`, top: `${topDe(editVi + 1)}px` }}
      >
        {acOpen ? autoList('cell') : hintContent}
      </div>
    ) : null;

  /** Lo que flota sobre la hoja. */
  const flotantesDe = (espejo: boolean): JSX.Element => (
    <>
      {(sheet.figures ?? []).map((f) => (
        <FiguraDeHoja
          key={f.id}
          fig={f}
          zoom={ctx.ui.zoom / 100}
          elegida={!espejo && figuraElegida === f.id}
          fija={figurasFijas}
          onElegir={() => setFiguraElegida(f.id)}
          onCambiar={(cambio) => cambiarFiguras((lista) => conFigura(lista, f.id, cambio))}
          onQuitar={() => quitarFigura(f.id)}
          onDuplicar={() => duplicarFigura(f)}
          onDeshacer={moverEnHistorial}
          onSalir={() => gridRef.current?.focus()}
        />
      ))}
      {(sheet.charts ?? []).map((ch) => (
        <SheetChart
          key={ch.id}
          spec={ch}
          engine={engine}
          hojas={model.sheets}
          activa={sheet}
          zoom={ctx.ui.zoom / 100}
          onMove={(cx, cy) => moveChart(ch.id, cx, cy)}
          onRemove={() => removeChart(ch.id)}
          onEdit={(patch) => editChart(ch.id, patch)}
        />
      ))}
      {/* Segmentaciones (slicers): tarjetas flotantes que filtran una columna
       * del autofiltro. Los valores y el estado de exclusión salen de la MISMA
       * fuente que el desplegable de filtro (filterEntries → excl del autofiltro),
       * así que ambos controles quedan siempre sincronizados. */}
      {(sheet.slicers ?? []).map((sl) => {
        if (sl.pivot) {
          const vista = pivotSlicerView(sl);
          if (sl.dates)
            return (
              <SheetTimeline
                key={sl.id}
                slicer={{ ...sl, dates: sl.dates }}
                field={vista.field}
                limites={vista.limites}
                tramo={vista.tramo}
                active={vista.active}
                rotulos={pivotLabels(t)}
                zoom={ctx.ui.zoom / 100}
                onMove={(cx, cy) => moveSlicer(sl.id, cx, cy)}
                onTramo={(x) => applyPivotSlicer(sl, (pv) => pivotWithDates(pv, sl.col, x))}
                onNivel={(x) => setTimelineLevel(sl.id, x)}
                onRemove={() => removeSlicer(sl.id)}
              />
            );
          return (
            <SheetSlicer
              key={sl.id}
              slicer={sl}
              field={vista.field}
              entries={vista.entries}
              active={vista.active}
              zoom={ctx.ui.zoom / 100}
              onMove={(cx, cy) => moveSlicer(sl.id, cx, cy)}
              onApply={(selected, unique) =>
                applyPivotSlicer(sl, (pv) =>
                  pivotWithHidden(pv, sl.col, excludedFromSelection(unique, selected)),
                )
              }
              onRemove={() => removeSlicer(sl.id)}
            />
          );
        }
        const afOk = !!af && sl.col >= af.c1 && sl.col <= af.c2;
        const field = af
          ? formatCellValue(engine.getValue(sheet.name, A1(sl.col, af.row))) || colName(sl.col)
          : colName(sl.col);
        if (sl.dates) {
          const limites = afOk ? limitesDe(valoresFiltrados(sl.col)) : null;
          return (
            <SheetTimeline
              key={sl.id}
              slicer={{ ...sl, dates: sl.dates }}
              field={field}
              limites={limites}
              tramo={tramoDeCondicion(af?.cond?.[String(sl.col)])}
              active={afOk}
              rotulos={pivotLabels(t)}
              zoom={ctx.ui.zoom / 100}
              onMove={(cx, cy) => moveSlicer(sl.id, cx, cy)}
              onTramo={(x) =>
                applySlicerFilter((c) =>
                  setCond(c, sl.col, x && condicionDe(x, limites?.horas === true)),
                )
              }
              onNivel={(x) => setTimelineLevel(sl.id, x)}
              onRemove={() => removeSlicer(sl.id)}
            />
          );
        }
        return (
          <SheetSlicer
            key={sl.id}
            slicer={sl}
            field={field}
            entries={afOk ? filterEntries(sl.col) : []}
            active={afOk}
            zoom={ctx.ui.zoom / 100}
            onMove={(cx, cy) => moveSlicer(sl.id, cx, cy)}
            onApply={(selected, unique) =>
              applySlicerFilter((c) =>
                setExcluded(c, sl.col, excludedFromSelection(unique, selected)),
              )
            }
            onRemove={() => removeSlicer(sl.id)}
          />
        );
      })}
    </>
  );

  /* ----- La ventana dividida: cada panel en su casilla ----- */
  const sitioDe = (p: Panel): CSSProperties => ({
    gridColumn: p.x ? '3' : '1',
    gridRow: p.y ? '3' : '1',
    background: 'var(--editor-canvas-bg)',
  });
  /** La hoja, corrida lo que miden las cabeceras que ese panel no lleva. */
  const hojaEnPanel = (p: Panel): CSSProperties => ({
    zoom: String(ctx.ui.zoom / 100),
    color: INK,
    ...(p.x && { marginLeft: `${-OX}px` }),
    ...(p.y && { marginTop: `${-OY}px` }),
  });
  const pistas = (corte: number, cabecera: number): string => {
    const z = ctx.ui.zoom / 100;
    return `min(${(corte + cabecera) * z}px, calc(100% - ${PANEL_MIN * z + GROSOR_CORTE}px)) ${GROSOR_CORTE}px ${FR}`;
  };
  /** La imagen de la hoja en un panel que no es el activo. Se desplaza por su cuenta; pulsarla
   *  trae la rejilla aquí. */
  const espejoDe = (p: Panel): JSX.Element => {
    const clave = claveDe(p);
    const suya = vistaDe(p);
    const { canal, letras, filas } = pintarVentana(suya, p, true);
    const traer = (e: MouseEvent): void => {
      e.preventDefault();
      mudarA(p, e);
    };
    return (
      <div
        key={`espejo-${clave}`}
        ref={(el) => {
          if (el) espejosRef.current.set(clave, el);
          else espejosRef.current.delete(clave);
        }}
        data-espejo={clave}
        aria-hidden="true"
        tabIndex={-1}
        class="min-h-0 min-w-0 overflow-auto outline-none"
        style={sitioDe(p)}
        onScroll={() => alDesplazar(p)}
        onMouseDown={traer}
        onContextMenu={traer}
      >
        <div
          inert
          class="sytue-letra-doc pointer-events-none relative w-max"
          style={hojaEnPanel(p)}
        >
          <div class="relative w-max" style={{ width: `${gridW}px`, height: `${gridH}px` }}>
            {canal}
            {conCabeceras && p.y === 0 && (
              <div
                class="sticky z-20 flex"
                style={{ top: `${CGUT}px`, width: `${gridW}px`, height: `${CELL_H}px` }}
              >
                {letras}
              </div>
            )}
            {filas}
            {tableOverlays}
            {rangeFrame}
            {rangeOverlays}
            {peerCursorOverlay}
            {marcasDeRastreo}
            {vistaDeSaltos(suya)}
            {flechasDeFiltro(true)}
          </div>
          {flotantesDe(true)}
        </div>
      </div>
    );
  };
  const separadorDe = (eje: 'x' | 'y'): JSX.Element | null => {
    const corte = division?.[eje];
    return corte ? (
      <SeparadorPaneles
        key={`separador-${eje}`}
        deLado={eje === 'x'}
        corte={corte}
        zoom={ctx.ui.zoom / 100}
        fijo={ctx.soloLectura}
        onMover={(en) => setArrastreCorte(en === null ? null : { [eje]: en })}
        onPoner={(en) => dispatchSheetCommand('split', JSON.stringify({ [eje]: en }))}
        t={t}
      />
    ) : null;
  };

  const fxIsFormula = fx.startsWith('=');
  return (
    <div class="flex h-full min-h-0 flex-1 flex-col">
      {/* Barra de fórmulas (§7.1): referencia + fx; Enter escribe y baja una fila.
       *  Recogida enseña una línea, y desplegada, tres, con lo largo repartido en vez de
       *  corrido de lado. Enter escribe en las dos; Alt+Enter abre otra línea.
       *  Con el dedo sus botones miden 44: la primera fila es la de la barra plegada y ellos
       *  suben al borde, que si no caían 10 px por debajo del cuadro de nombres. */}
      <div
        class={
          fxDesplegada
            ? 'border-border bg-surface flex shrink-0 items-start gap-2 border-b px-2 py-1 pointer-coarse:pt-[10px]'
            : 'border-border bg-surface flex h-8 shrink-0 items-center gap-2 border-b px-2 max-md:h-auto max-md:min-h-[max(44px,2.75rem)] pointer-coarse:h-auto pointer-coarse:min-h-[max(44px,2.75rem)]'
        }
      >
        <CuadroNombres
          rotulo={refLabel}
          nombres={nombresIrA}
          onIr={irAlDestino}
          onVolver={() => gridRef.current?.focus()}
          campoRef={cuadroNombresRef}
        />
        <span class="sytue-meta leading-6 italic" aria-hidden="true">
          fx
        </span>
        {/* Editor fx: campo transparente sobre un fondo tintado por referencia
         *  (los <span> no caben dentro de un <textarea>). El desplegable de
         *  autocompletado y el hint cuelgan bajo la barra.
         *  El texto va con la tinta de TEMA (--sytue-text), no con la de contenido
         *  (INK): esta barra vive en el cromo, así que INK la dejaba invisible en
         *  tema oscuro. INK se reserva para lo que se pinta sobre el papel.
         *  Desplegada, el fondo y el `<textarea>` reparten igual —mismo `px-1`, mismo
         *  `break-all` y el mismo hueco reservado para la barra de desplazamiento—, que
         *  si no el tinte se despegaría de las letras a partir de la segunda línea. */}
        <div
          class={`relative flex min-w-0 flex-1 ${fxDesplegada ? 'mt-0.5 items-start' : 'items-center'}`}
        >
          <div
            ref={fxBackdropRef}
            aria-hidden="true"
            class={`pointer-events-none absolute inset-0 overflow-hidden px-1 text-sm leading-5 ${
              fxDesplegada
                ? '[scrollbar-gutter:stable] break-all whitespace-pre-wrap'
                : 'whitespace-pre'
            }`}
            style={{ color: 'var(--sytue-text)' }}
          >
            {fxIsFormula ? (
              <span
                dangerouslySetInnerHTML={{
                  __html: tintedFormulaHtml(fx, extractRefs(fx, resolveStructuredRect), refFxColor),
                }}
              />
            ) : null}
          </div>
          <textarea
            id={FX_CAMPO_ID}
            ref={fxInputRef}
            rows={fxDesplegada ? 3 : 1}
            enterkeyhint="done"
            class={`text-text relative z-[1] block w-full min-w-0 resize-none rounded-sm bg-transparent px-1 text-sm leading-5 ${
              fxDesplegada
                ? 'h-15 [scrollbar-gutter:stable] overflow-y-auto break-all'
                : 'h-5 overflow-hidden whitespace-pre'
            } ${FOCUS_RING}`}
            style={
              fxIsFormula ? { color: 'transparent', caretColor: 'var(--sytue-text)' } : undefined
            }
            aria-label={t('sheet.formulaBar')}
            spellcheck={false}
            readOnly={!canEditSel}
            value={fx}
            onInput={onFxInput}
            onKeyDown={onFxKeyDown}
            onKeyUp={onFxCaret}
            onClick={onFxCaret}
            onFocus={(e) => {
              setFxFocused(true);
              onFxCaret(e);
            }}
            onBlur={onFxBlur}
            onScroll={syncBackdropScroll}
          />
          {fxEdit?.surface === 'bar' && (acOpen || hintContent) ? (
            <div class="absolute top-full left-0 z-[var(--z-popover)] mt-1">
              {acOpen ? autoList('bar') : hintContent}
            </div>
          ) : null}
        </div>
        {(fxFocused || fxEdit?.surface === 'bar') && canEditSel ? (
          <div
            class={`flex shrink-0 items-center gap-0.5 ${fxDesplegada ? 'pointer-coarse:-mt-[10px]' : ''}`}
          >
            <button
              type="button"
              class={`${BOTON_DE_BARRA} text-text-muted hover:text-danger shrink-0`}
              aria-label={t('action.cancel')}
              title={t('action.cancel')}
              onMouseDown={(e) => e.preventDefault()}
              onClick={cancelFxBar}
            >
              <EditorIcon name="close" />
            </button>
            <button
              type="button"
              class={`${BOTON_DE_BARRA} text-primary-text hover:bg-selected shrink-0`}
              aria-label={t('mobile.confirm')}
              title={t('mobile.confirm')}
              onMouseDown={(e) => e.preventDefault()}
              onClick={() => commitFxBar()}
            >
              <EditorIcon name="check" />
            </button>
          </div>
        ) : null}
        {/* El botón de la cinta (`BOTON_DE_BARRA`, 28×28), pero con `aria-expanded` y no
         *  `aria-pressed`: lo que hace es enseñar más del campo al que apunta. */}
        <button
          type="button"
          class={`${BOTON_DE_BARRA} shrink-0 ${fxDesplegada ? 'pointer-coarse:-mt-[10px]' : ''}`}
          aria-label={t(fxDesplegada ? 'sheet.formulaBar.collapse' : 'sheet.formulaBar.expand')}
          title={t(fxDesplegada ? 'sheet.formulaBar.collapse' : 'sheet.formulaBar.expand')}
          aria-expanded={fxDesplegada}
          aria-controls={FX_CAMPO_ID}
          // Sin robar el foco: si se estaba escribiendo la fórmula, se sigue escribiendo.
          onMouseDown={(e) => e.preventDefault()}
          onClick={alternarFxDesplegada}
        >
          <EditorIcon name={fxDesplegada ? 'chevronUp' : 'chevronDown'} />
        </button>
      </div>

      {/* Rejilla con scroll; zoom por CSS zoom para no romper las cabeceras pegajosas. */}
      <div
        class="grid min-h-0 flex-1"
        style={{
          gridTemplateColumns: division?.x ? pistas(arrastreCorte?.x ?? division.x, OX) : FR,
          gridTemplateRows: division?.y ? pistas(arrastreCorte?.y ?? division.y, OY) : FR,
        }}
      >
        <div
          key="rejilla"
          ref={scrollRef}
          onScroll={() => alDesplazar(panel)}
          // `data-sin-tactil`: los botones de dentro de la rejilla miden lo que la celda (editor.css).
          data-sin-tactil
          class="min-h-0 min-w-0 overflow-auto"
          style={sitioDe(panel)}
        >
          <div
            // La letra de las celdas es la de los documentos, no la de la interfaz.
            class="sytue-letra-doc relative w-max"
            style={hojaEnPanel(panel)}
          >
            <div
              ref={gridRef}
              role="grid"
              aria-label={t('sheet.tab.aria', { name: sheet.name })}
              aria-rowcount={nRows + 1}
              aria-colcount={nCols + 1}
              aria-multiselectable={true}
              /* El foco del navegador se queda en la rejilla y quien se mueve es la celda
               activa; sin esto, moverse con las flechas no anunciaba nada. Se apunta solo
               si la celda está pintada: una fila filtrada o un grupo plegado no existen en
               el DOM, y apuntar a un `id` que no está es peor que no apuntar. */
              aria-activedescendant={
                hidden.has(sel.r) || hiddenCols.has(sel.c)
                  ? undefined
                  : cellDomId(`${colName(sel.c)}${sel.r + 1}`)
              }
              tabIndex={0}
              class="sytue-focus-ring-inner relative w-max outline-none"
              style={{
                width: `${gridW}px`,
                height: `${gridH}px`,
                ...(brocha ? { cursor: 'copy' } : {}),
              }}
              onMouseDown={onGridMouseDown}
              onContextMenu={onGridContextMenu}
              onPointerDown={onGridPointerDown}
              onClickCapture={pulsacionLarga.onClickCapture}
              onContextMenuCapture={pulsacionLarga.onContextMenuCapture}
              aria-keyshortcuts="Shift+F10"
              onMouseMove={onGridMouseMove}
              onMouseUp={onGridMouseUp}
              onDblClick={onGridDblClick}
              onKeyDown={onGridKeyDown}
              onKeyUp={onGridKeyUp}
              onInput={onGridInput}
              onCompositionStart={onGridCompositionStart}
              onCompositionEnd={onGridCompositionEnd}
              onFocusIn={onGridFocusIn}
              onFocusOut={onGridFocusOut}
            >
              {colGutterRow}
              {conCabeceras && panel.y === 0 && (
                <div
                  role="row"
                  aria-rowindex={1}
                  class="sticky z-20 flex"
                  style={{ top: `${CGUT}px`, width: `${gridW}px`, height: `${CELL_H}px` }}
                >
                  {headerCells}
                </div>
              )}
              {rows}
              {tableOverlays}
              {rangeFrame}
              {rangeOverlays}
              {peerCursorOverlay}
              {fillHandle}
              {tiradores}
              {validDropdown}
              {linkChip}
              {avisoDeCelda}
              {marcasDeRastreo}
              {vistaDeSaltos(vista)}
              {cellFxPopover}
              {filtroEnFila ? null : filterOverlay}
            </div>
            {/* Gráficos flotantes: HERMANOS del role=grid (sus hijos deben ser rows)
             * y en su mismo origen de coordenadas; se desplazan con el scroll.
             * ponytail: z-10 como el asa de relleno — quedan bajo las cabeceras
             * pegajosas (z-20) pero pueden pisar celdas congeladas; se asume. */}
            {flotantesDe(false)}
          </div>
        </div>
        {paneles.filter((p) => claveDe(p) !== clavePanel).map(espejoDe)}
        {separadorDe('x')}
        {separadorDe('y')}
      </div>

      {/* Menú contextual de la rejilla: sin disparador, en el punto pulsado o en la celda
       * activa. Lo vetado sale inerte, con el motivo arriba y en el nombre de cada opción. */}
      <Dropdown
        cierraAlElegir
        label={t(ROTULO_MENU[menuCtx?.zona ?? 'celdas'])}
        abiertoEn={menuCtx ? menuCtx.punto : null}
        onCerrar={() => setMenuCtx(null)}
      >
        {() => {
          if (!menuCtx) return null;
          const grupos = opcionesContextuales(menuCtx.zona, {
            soloLectura: ctx.soloLectura,
            vetado: (cmd) => comandoVetadoPorProteccion(sheet.protect, cmd),
            rangoBloqueado: rangeLocked(rect),
            c1: rect.c1,
            r1: rect.r1,
            congelada: freeze.cols > 0 || freeze.rows > 0,
            dinamica: (sheet.pivots ?? []).some((p) => {
              const rr = parseRangeRef(p.range ?? '');
              return rr && sel.c >= rr.c1 && sel.c <= rr.c2 && sel.r >= rr.r1 && sel.r <= rr.r2;
            }),
          });
          const motivos = [...new Set(grupos.flat().flatMap((o) => (o.motivo ? [o.motivo] : [])))];
          return (
            <>
              {motivos.length > 0 && (
                // Visible para quien mira; el lector de pantalla lo oye en cada opción.
                <p
                  aria-hidden="true"
                  class="text-text-muted flex items-center gap-1.5 px-2.5 py-1.5 text-xs"
                >
                  <EditorIcon name="lock" size="sm" />
                  {motivos.map((m) => t(m)).join(' · ')}
                </p>
              )}
              {grupos.map((grupo, i) => (
                <Fragment key={i}>
                  {i > 0 && <MenuSeparator />}
                  {grupo.map((o) => {
                    const texto = t(o.clave);
                    return (
                      <MenuItem
                        key={o.clave}
                        size="sm"
                        disabled={!o.vivo}
                        aria-label={
                          o.motivo
                            ? t('sheet.ctx.unavailable', { action: texto, reason: t(o.motivo) })
                            : undefined
                        }
                        aria-keyshortcuts={o.atajo}
                        onClick={() => hacerOpcionCtx(o)}
                      >
                        {texto}
                      </MenuItem>
                    );
                  })}
                </Fragment>
              ))}
            </>
          );
        }}
      </Dropdown>

      {figura && !figurasFijas && (
        <FiguraPanel
          fig={figura}
          onCambiar={(cambio) => cambiarFiguras((lista) => conFigura(lista, figura.id, cambio))}
          onOrden={(op) => cambiarFiguras((lista) => reorderZ(lista, [figura.id], op))}
          onQuitar={() => quitarFigura(figura.id)}
          onReemplazar={(fichero) =>
            leerImagen(fichero, (src) =>
              cambiarFiguras((lista) => conFigura(lista, figura.id, { src, crop: undefined })),
            )
          }
        />
      )}
      {vigilando && (
        <InspeccionHoja
          celdas={vigiladas()}
          soloLectura={ctx.soloLectura}
          onIr={(x) => {
            const p = parseRangeRef(x.ref);
            if (!p) return;
            switchSheet(x.hoja);
            select({ c: p.c1, r: p.r1 }, false);
            revelarRef.current = true;
          }}
          onAnadir={vigilarSeleccion}
          onQuitar={(x) => apply(sinVigilada(stateRef.current.model, x.hoja, x.ref))}
          onCerrar={() => {
            setVigilando(false);
            gridRef.current?.focus();
          }}
        />
      )}
      {especial && (
        <BarraEspecial
          clase={especial.clase}
          i={especial.i}
          n={especial.n}
          onIr={irEspecial}
          onCerrar={() => {
            setEspecial(null);
            gridRef.current?.focus();
          }}
        />
      )}
      <DialogosHoja
        d={dialogo}
        onClose={() => setDialogo(null)}
        onHacer={(cmd, value) => {
          setDialogo(null);
          dispatchSheetCommand(cmd, value);
        }}
      />

      {/* Pestañas de hoja (§7.1): activa con subrayado del acento del producto;
       * doble clic renombra y el asa compartida reordena con dedo, ratón o teclado. */}
      <div class="border-border bg-bg-subtle flex h-8 shrink-0 items-center gap-1 border-t px-2 text-xs pointer-coarse:h-auto pointer-coarse:min-h-[max(44px,2.75rem)]">
        {/* La tira de pestañas se DESPLAZA: acotar el ancho de cada nombre retrasaba
            el problema, pero con seis hojas —o con una pantalla de móvil— las
            últimas pestañas seguían saliéndose de la barra sin forma de llegar a
            ellas. Los botones se quedan fuera de la tira: siempre alcanzables.
            `data-scroll-x`: desplazamiento declarado, como la banda de la cinta; sin él el
            barrido lo contaba como desbordamiento en cuanto hay dos hojas en un móvil. */}
        <div
          ref={sheetOrderPanel}
          data-scroll-x
          class={`flex h-full min-w-0 flex-1 items-center gap-1 overflow-x-auto ${mascaraScrollX(hojasAntes, hojasQueda) || ''}`}
        >
          {model.sheets.map((s, i) =>
            s.hidden ? null : (
              <span
                key={s.id ?? i}
                {...sheetOrder.itemProps(s.id ?? s.name)}
                class="flex h-full shrink-0 items-center"
              >
                {/* El asa de reordenar solo con más de una hoja: con una no hay nada que
                  mover, y era un control más —44 px en el teléfono— delante de la única
                  pestaña del libro, que es el caso de casi todos. */}
                {aLaVista.length > 1 && (
                  <button
                    type="button"
                    {...sheetOrder.handleProps(s.id ?? s.name)}
                    disabled={protectedWorkbook}
                    aria-label={t('sheet.tab.hint', { name: s.name })}
                    aria-keyshortcuts="ArrowLeft ArrowRight Home End"
                    class="sytue-focus-ring text-text-muted hover:text-text h-full w-6 shrink-0 cursor-grab touch-none rounded-sm select-none [-webkit-user-select:none] active:cursor-grabbing disabled:cursor-default disabled:opacity-40 pointer-coarse:min-h-[max(44px,2.75rem)] pointer-coarse:min-w-[max(44px,2.75rem)]"
                  >
                    <Icon name="grip" size={14} />
                  </button>
                )}
                <button
                  type="button"
                  // Se acota el ancho para que un nombre largo no se coma la tira entera;
                  // el nombre completo sigue en el `title`.
                  class={`relative h-full max-w-[12rem] shrink-0 truncate px-2 ${FOCUS_RING} ${
                    i === model.active
                      ? 'bg-surface text-text font-medium'
                      : 'text-text-muted hover:bg-surface/60 hover:text-text'
                  }`}
                  aria-pressed={i === model.active}
                  title={
                    protectedWorkbook
                      ? t('sheet.tab.locked', { name: s.name })
                      : t('sheet.tab.hint', { name: s.name })
                  }
                  // F2 renombra y Mayús+F10 abre el menú: el doble clic no lo alcanzan
                  // ni el teclado (WCAG 2.1.1) ni el dedo.
                  aria-keyshortcuts="F2 Shift+F10"
                  onClick={() => switchSheet(i)}
                  onDblClick={() => void renameSheet(i)}
                  onKeyDown={(e) => {
                    const accion = accionDeTeclaEnPestana(e);
                    if (!accion) return;
                    e.preventDefault();
                    if (accion === 'renombrar') void renameSheet(i);
                    else requestTabMenu(i);
                  }}
                  onContextMenu={(e) => {
                    e.preventDefault();
                    requestTabMenu(i);
                  }}
                >
                  {s.name}
                  {s.tabColor && (
                    // El color de la pestaña (el de Excel): una banda debajo del nombre.
                    <span
                      aria-hidden="true"
                      class="absolute inset-x-1 bottom-0 h-1 rounded-full"
                      style={{ background: s.tabColor }}
                    />
                  )}
                  {i === model.active && (
                    <span
                      aria-hidden="true"
                      class="absolute inset-x-0 top-0 h-0.5"
                      style={{ background: 'var(--editor-app-accent)' }}
                    />
                  )}
                </button>
                {i === model.active && (
                  <MenuPestana
                    name={s.name}
                    tabColor={s.tabColor}
                    options={opcionesDePestana(model, i, ctx.soloLectura)}
                    triggerRef={tabMenuTrigger}
                    onRename={() => void renameSheet(i)}
                    onDuplicate={duplicateSheet}
                    onMove={(d) => moveSheetTo(i, vecinaVisible(model, i, d))}
                    onColor={(c) => setTabColor(i, c)}
                    onHide={() => cambiarVisibilidad(i, true)}
                    onShow={() => dispatchSheetCommand('showsheet')}
                    onDelete={() => void deleteSheet()}
                  />
                )}
              </span>
            ),
          )}
        </div>
        <RibbonButton
          icon="plus"
          label={t('sheet.add')}
          disabled={protectedWorkbook}
          onAction={addSheet}
        />
        <span class="hidden md:contents">
          <RibbonButton
            icon="copy"
            label={t('sheet.duplicate')}
            disabled={protectedWorkbook}
            onAction={duplicateSheet}
          />
          <RibbonButton
            icon="trash"
            label={t('sheet.delete')}
            disabled={protectedWorkbook || aLaVista.length <= 1}
            onAction={() => void deleteSheet()}
          />
          <RibbonButton
            icon="keyboard"
            label={t('sheet.shortcuts.title')}
            keys="Ctrl+/"
            onAction={() => ctx.setUi({ atajos: true })}
          />
        </span>
        {selStats && (
          <ResumenSeleccion
            stats={selStats}
            medidas={medidasResumen}
            onAlternar={(m) => {
              const v = alternarMedida(medidasResumen, m);
              setMedidasResumen(v);
              recordarMedidas(v);
            }}
          />
        )}
      </div>
    </div>
  );
}
