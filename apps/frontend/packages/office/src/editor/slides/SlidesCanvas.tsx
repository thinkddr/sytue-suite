/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * SlidesCanvas — lienzo de presentación (kind `presentation`, BLUEPRINT.md §7.2).
 * Carril de miniaturas (añadir/duplicar/eliminar), escenario 16:9 de 960×540
 * escalado al hueco disponible × zoom, cajas de texto contenteditable
 * seleccionables, editables y arrastrables (asa de mover superior + asa de
 * redimensionar SE, con Pointer Events). Persiste serializando SlidesModel por
 * el mismo camino que el folio: `ctx.onContentInput(JSON.stringify(model))`.
 *
 * Decisiones fuera del blueprint (tareas B11 y Slides-Elementos):
 * - La tarea añade «duplicar diapositiva» al carril del §7.2 (icono slideAdd).
 * - La pestaña InicioSlides necesita «nueva diapositiva» y «disposición (3
 *   plantillas)»: este fichero expone un mini-registro de comandos
 *   (dispatchSlidesCommand) análogo al de SheetCanvas; la fase Slides-Elementos
 *   añade 'imagen' (dataURL ya reescalado por Insertar.tsx) y 'forma'.
 * - El acento de edición del lienzo es el latón de suite (--sytue-primary, como
 *   Docs/Datos); el color de producto (ocre) se reserva al tile del launcher.
 * - Tailwind resetea h1/h2: la tipografía del CONTENIDO de las cajas se emite
 *   aquí (<style> .sytue-slidebox), porque editor.css (§8) es de A1.
 * - Accesibilidad: con la caja seleccionada, flechas mueven (1 %) y
 *   Mayús+flechas redimensionan; Supr elimina; Enter/F2 editan (solo texto).
 *   Imagen/forma son focalizables (tabIndex) para operar por teclado.
 * - renderBox(t, ) es EL render compartido del contenido de una caja: escenario,
 *   miniaturas y el modo presentación pintan exactamente lo mismo
 *   (sin contenteditable ni tiradores fuera del escenario).
 * - Techo del modelo serializado: el op-body del colab Go corta en 1 MiB
 *   (services/docs/internal/collab/client.go, maxMessageBytes) y por encima el
 *   autosave SE PIERDE; insertar imagen valida el tamaño total antes de aplicar.
 * - Modo presentación (fase Slides-Presentación): overlay fijo a viewport (ese
 *   ES el fallback) sobre el que se intenta la Fullscreen API; UNA diapositiva
 *   escalada al viewport (16:9 conservado) con el MISMO renderBox(t, ) estático.
 *   La transición de entrada por diapositiva (ninguna/fundido/deslizar) se
 *   elige en la mini-barra del escenario, no en el ribbon: ahí el select puede
 *   mostrar el valor REAL de la diapositiva activa (el ribbon no ve el modelo).
 * - El carril de miniaturas reordena con el asa compartida de dedo, ratón y
 *   teclado; cada movimiento terminado es un commit (apply).
 */
import { createContext, render } from 'preact';
import type { CSSProperties, JSX } from 'preact';
import type { DocsKey, DocsT } from '../../i18n/index';
import { EditorI18nCtx, useT } from '../context';
import {
  useCallback,
  useContext,
  useEffect,
  useLayoutEffect,
  useMemo,
  useRef,
  useState,
} from 'preact/hooks';
import {
  useToast,
  Icon,
  useListReorder,
  FOCUSABLE,
  ShortcutsModal,
  useUltimo,
  useMobileBack,
  calcularArrastre,
  calcularRedimension,
  calcularLimitesArrastre,
  mascaraScrollX,
  useScrollRestante,
} from '@sytue/ui';
import type { GrupoDeAtajos } from '@sytue/ui';
import { saneaHtmlDeDocumento } from '@sytue/ui';
import { bloquesDe } from '@sytue/ai';
import { diapositivasDe, htmlDeCajas } from './iaslides.js';
import {
  PASO_GIRO,
  anguloDelPuntero,
  conGiro,
  crecerGirada,
  estiloGiro,
  giroDe,
  girarCajas,
  redimensionarGirada,
} from './girar.js';
import { rotuloDeEnlace } from '../enlace-seguro';
import {
  AVANCE_MAX,
  DUR_MAX,
  TRANSICION_MAX,
  con,
  copiarFormato,
  duracionDe,
  enlaceWeb,
  estiloContenido,
  estiloTexto,
  fondoImagen,
  grosorDe,
  opacidadDe,
  rayasDe,
  igualarTamano,
  pegarFormato,
  recortarCaja,
  retardoDe,
  seVoltea,
  transicionMsDe,
  voltearCajas,
  type FormatoCopiado,
} from './estilo';
import { efectoDe, frenar, transicionDe, TRANSICIONES } from './transiciones';
import { correrEfecto, menosMovimiento } from '../../pdf/efectosDePagina';
import type { ImageCrop } from '../images';
import { escapeHtml } from '../alphaindex.js';
import { confirmarEnEditor, preguntarEnEditor } from '@sytue/ui';
import { orgActual } from '@sytue/config';
import { COMBINACIONES, cajaDeForma, soloLineas } from '@sytue/escena';
import type { Combinacion, Guia } from '@sytue/escena';
import type {
  CommentItem,
  ConnectorEnd,
  ConnectorKind,
  EditorContext,
  MotionPoint,
  Slide,
  SlideAnimCategory,
  SlideAnimType,
  SlideAnimTrigger,
  SlideBox,
  SlideChart,
  SlideConnector,
  SlideCustomTheme,
  SlideLayout,
  SlideLinkTarget,
  SlideMaster,
  SlideShape,
  SlidesModel,
  SlidesProtection,
  SlideShow,
  SlideSize,
  SlideSmartArt,
  SlideThemeId,
  SlideTrack,
  SlideTransition,
  SmartArtItem,
  SmartArtLayout,
} from '../types';
import { alternarBrocha } from '../brocha';
import {
  atenderEcuaciones,
  ecuacionElegida,
  elegirEcuacion,
  pintarEcuaciones,
} from '../canvas/ecuaciones';
import { setDeshacerPropio, setEditorRoot } from '../canvas/exec';
import type { MatchOptions } from '../canvas/exec';
import { moverHistoria } from '../canvas/historia';
import { ATRIBUTO_ECUACION, ECUACION } from '../ecuaciones';
import { setEditorHighlight } from '../resaltado';
import { setSearchTarget } from '../sheets/search';
import { igual } from '../state/fusion';
import {
  buscarEnDiapos,
  mismoHallazgo,
  ordenDeLugares,
  rangoEn,
  reemplazarEnDiapos,
  siguienteHallazgo,
  type Hallazgo,
} from './buscar';
import {
  anotarPaso,
  diapositivaDelCambio,
  historialVacio,
  moverPaso,
  puedeMover,
  type HistorialDiapos,
} from './deshacer';
import { conEstiloDeTexto, estiloDelTexto } from './formato';
import { encodeSlideImage } from './imagen';
import { ObjetoPanel, type CambioDeAspecto } from './ObjetoPanel';
import { cursorPosKey, peerName, slidePeerBoxes } from '../state/cursors';
import { formaDe } from '../formas';
import { CambiarForma } from '../GaleriaFormas';
import { TiradoresForma } from '../TiradoresForma';
import { EditorIcon } from '../icons';
import type { EditorIconName } from '../icons';
import { smartArtLayout } from './smartart';
import { SubtitulosPanel } from './SubtitulosPanel';
import { CampoAlt } from './CampoAlt';
import {
  FormaSvg,
  ImagenCaja,
  Reflejo,
  SHAPE_FILL,
  SHAPE_FILL_PALETTE,
  SHAPE_STROKE,
  sinHalos,
} from './caja';
import { sanearModelo, sanitizeSlideSize } from './cargar';
import { modeloDePase, type ModeloDePase } from './pases';
import { reutilizar } from './reutilizar';
import { comentariosParaLlevar } from './anclaDiapo';
import { ReutilizarDialog, type Origen } from './ReutilizarDialog';
import { PasesDialog } from './PasesDialog';
import { corregirAviso, revisarDiapos, type Aviso, type Vista } from './accesibilidad';
import { pixelesDe } from './pixeles';
import { altDe, conAlt, conAlternativa } from './textoAlt';
import { esLinea, HTML_FORMA_VACIA, seEscribe, textoLlano, tintaDeForma } from './textoForma';
import { CastDialog } from './CastDialog';
import { avisador, posicionDe, urlDeEmision } from './cast';
import { ReproductorDeMedio } from './Medio';
import { RecortarMedio } from './RecortarMedio';
import { sanitizeTracks, trackLangs } from './subtitulos';
import { TemaPanel } from './TemaPanel';
import { ProteccionPanel } from './ProteccionPanel';
import {
  alternarId,
  cambioProtegido,
  cajaBloqueada,
  conBloqueadoOriginal,
  diapoBloqueada,
  sanitizeSlidesProtection,
} from './proteger';
import { AMBITO_DIAPOS, esPropietario, presentarClave, presentarNueva } from '../state/proteccion';
import { DisenosBarra } from './DisenosBarra';
import { leerRecorte, pegarRecorte, recortar, serializarRecorte } from './portapapeles';
import type { RecorteDiapos } from './portapapeles';
import {
  MAX_CUSTOM_THEMES,
  addCustomTheme,
  inkOver,
  patchCustomTheme,
  removeCustomTheme,
  sanitizeCustomThemes,
} from './temas';
import {
  MAX_LAYOUTS,
  addLayout,
  applyLayoutBoxes,
  boxesFromLayout,
  defaultNewLayoutId,
  duplicateLayout,
  layoutEditBoxes,
  layoutsOf,
  mergeIntoLayout,
  patchLayout,
  removeLayout,
  layoutOfSlide,
} from './disenos';
import { diapositivaDeBloque } from './bloque';
import {
  borrarDiapo,
  conSeccion,
  moverSeccion,
  ponerSeccion,
  quitarSeccion,
  quitarSecciones,
  reorderSlides,
  seccionesDe,
} from './secciones';
import { CabeceraSeccion } from './CabeceraSeccion';
import { EsquemaPanel } from './EsquemaPanel';
import {
  ANIM_CATEGORY,
  ANIM_INSTANT,
  animStepCount,
  boxAnims,
  boxFiringAtStep,
  boxPresentAtStep,
  hiddenMask,
  morphDelta,
  morphPairs,
  motionEnd,
  motionPathD,
  motionPoints,
  motionRenderOrigin,
  motionRestOffset,
  nextShown,
  normalizeAnimOrders,
  planByBox,
  presentAdvance,
  reorderAnimOrder,
  slidePlan,
  withAnims,
} from './anim';
import {
  GROSOR_LAPIZ,
  alternarPausa,
  aplicarEnsayo,
  claveDeEnsayo,
  caminoDeTrazo,
  fmtElapsed,
  hayEnsayo,
  leerAvance,
  pasarEnsayo,
  pasoAutomatico,
  pasoDeRueda,
  tiemposPorDiapo,
  transcurrido,
  type Cronometro,
  type Ensayo,
  type TrazoLapiz,
} from './presentar';
import { conNarracion, loAbrePowerPoint, narracionDe, sinNarracion } from './narracion';
import { NarracionBarra, type Toma } from './NarracionBarra';
import { useNarracion } from './useNarracion';
import { MedioRechazado, subirMedio } from '../../lib/medios';
import {
  alignBoxes,
  boundingBox,
  distributeBoxes,
  expandGroups,
  groupBoxes,
  reorderZ,
  ungroupBoxes,
  moverConGuias,
  redimensionarConGuias,
} from './organize';
import type { AlignEdge, AlignRef, ContextoGuias, ZOrderOp } from './organize';
import { combinarCajas, seCombina } from './combinar';
import {
  arrowHead,
  connectorRoute,
  pruneConnectors,
  reanclarConectores,
  remapConnectorIds,
} from './connector';
import type { ConnEnd, CRect } from './connector';
import {
  CONTENT_PALETTE,
  HIGHLIGHT_PALETTE,
  RibbonButton,
  RibbonColorSwatch,
  RibbonSelect,
} from '../ribbon/primitives';
// Reutiliza la interpretación de datos y la escala de eje de los gráficos de la
// hoja (clean-room, ya validadas): un gráfico de diapositiva NO reimplementa
// esa lógica, solo dibuja marcas que LLENAN su caja (a diferencia de la tarjeta
// fija de 320 px de sheets/Chart.tsx, inservible dentro de una caja redimensionable).
import { MarcasSvg } from '../sheets/MarcasSvg';
import { AspectoDelGrafico } from './AspectoDelGrafico';
import {
  CHART_MUTED,
  claseDeGrafico,
  CLASES_DE_GRAFICO,
  escenaDeGrafico,
  ROTULO_DE_CLASE,
  tipoDeClase,
  tituloDeGrafico,
} from './grafico';
import type { ClaseGrafico } from './grafico';
import { editorT } from '../../i18n';
import { atenderAtajoDeTexto } from '../canvas/atajos';
import '../canvas/superficies.css';
import {
  CONNECTOR_KINDS_UI,
  SLIDE_LAYOUTS,
  SMARTART_LAYOUTS,
  esManejadorDeDiapos,
  esManejadorMovilDeDiapos,
  publicarDisenos,
  publicarMetaDiapos,
  publicarSeleccion,
  publicarTamano,
  publicarDiapositivas,
  publicarRevisor,
  registrarAccionesMovilDeDiapos,
  registrarComandosDeDiapos,
  safeMediaSrc,
  type SlideLayoutId,
  type SlidesCommand,
  type SlidesMobileAction,
} from './mando';
/* El mando de las diapositivas vive en `./mando`: lo importan la cinta y los paneles de
 * cualquier documento sin bajar este lienzo. Se reexporta tal cual. */
export {
  CONNECTOR_KINDS_UI,
  SLIDE_LAYOUTS,
  SMARTART_LAYOUTS,
  dispatchSlidesCommand,
  getSlidesLayouts,
  getSlidesSelection,
  getSlidesSize,
  mediaKindFor,
  safeMediaSrc,
  subscribeSlidesLayouts,
} from './mando';
export type { SlideLayoutId, SlidesCommand, SlidesSelectionSnapshot } from './mando';

/* ---------- Organizar objetos: op → helper puro (fuente única) ----------
 * El `value` del comando 'organizar' es una de estas claves. Mapear aquí (y no
 * en el ribbon) evita que la UI conozca la lógica pura de organize.ts. */
const Z_OPS: Record<string, ZOrderOp> = {
  front: 'front',
  forward: 'forward',
  backward: 'backward',
  back: 'back',
};
const ALIGN_OPS: Record<string, AlignEdge> = {
  'align-left': 'left',
  'align-hcenter': 'hcenter',
  'align-right': 'right',
  'align-top': 'top',
  'align-vmiddle': 'vmiddle',
  'align-bottom': 'bottom',
};

/** Girar: grados que se suman al giro de cada caja (null = enderezarla). */
const GIRO_OPS: Record<string, number | null> = {
  'rot-right': 90,
  'rot-left': -90,
  'rot-reset': null,
};

/** Combinar formas: «merge-union», «merge-subtract»… */
const MERGE_OPS: Record<string, Combinacion> = Object.fromEntries(
  COMBINACIONES.map((op) => [`merge-${op}`, op]),
);

const CONNECTOR_KIND_SET = new Set<ConnectorKind>(['straight', 'elbow', 'curved']);
const connectorTypeOptions = (t: DocsT): { value: string; label: string }[] =>
  CONNECTOR_KINDS_UI.map((c) => ({ value: c.kind, label: t(c.labelKey) }));

const SMARTART_IDS = new Set<SmartArtLayout>(['list', 'process', 'cycle', 'hierarchy']);
/** Opciones del select de disposición del diagrama (mini-barra). */
const smartArtLayoutOptions = (t: DocsT): { value: string; label: string }[] =>
  SMARTART_LAYOUTS.map((l) => ({ value: l.id, label: t(l.labelKey) }));
/** Elementos de arranque de un diagrama nuevo, por disposición (la jerarquía
 *  nace con una raíz y dos hijos para que se vea el árbol de inmediato). Texto de
 *  ejemplo en el idioma de la sesión: se inserta para reemplazarlo, pero llegaba
 *  en español a todo el mundo. */
const defaultSmartArtItems = (layout: SmartArtLayout, t: DocsT): SmartArtItem[] => {
  const n = (key: DocsKey, count: number): SmartArtItem[] =>
    Array.from({ length: count }, (_, i) => ({ text: t(key, { n: i + 1 }) }));
  switch (layout) {
    case 'process':
      return n('slides.smartart.sample.step', 3);
    case 'cycle':
      return n('slides.smartart.sample.phase', 4);
    case 'hierarchy':
      return [
        { text: t('slides.smartart.sample.root') },
        { text: t('slides.smartart.sample.team', { n: 1 }), level: 1 },
        { text: t('slides.smartart.sample.team', { n: 2 }), level: 1 },
      ];
    default:
      return n('slides.smartart.sample.item', 3);
  }
};

/* ---------- Animaciones de caja (fase Slides-Animación avanzada) ----------
 * Rótulos por efecto/categoría/disparador para la UI. La categoría de un efecto
 * se deriva de ANIM_CATEGORY (slides/anim.ts): fuente única, sin desincronía. */

const ANIM_EFFECT_LABEL: Record<SlideAnimType, DocsKey> = {
  appear: 'slides.effect.appear',
  fade: 'slides.effect.fade',
  fly: 'slides.effect.fly',
  zoom: 'slides.effect.zoom',
  pulse: 'slides.effect.pulse',
  spin: 'slides.effect.spin',
  'grow-shrink': 'slides.effect.growShrink',
  disappear: 'slides.effect.disappear',
  'fade-out': 'slides.effect.fadeOut',
  'fly-out': 'slides.effect.flyOut',
  'zoom-out': 'slides.effect.zoomOut',
  'motion-right': 'slides.effect.motionRight',
  'motion-left': 'slides.effect.motionLeft',
  'motion-up': 'slides.effect.motionUp',
  'motion-down': 'slides.effect.motionDown',
  'motion-up-right': 'slides.effect.motionUpRight',
  'motion-up-left': 'slides.effect.motionUpLeft',
  'motion-down-right': 'slides.effect.motionDownRight',
  'motion-down-left': 'slides.effect.motionDownLeft',
  'motion-loop': 'slides.effect.motionLoop',
  'motion-arc': 'slides.effect.motionArc',
  'motion-custom': 'slides.effect.motionCustom',
};

/** Rótulo de cada categoría; el select de categorías se DERIVA de este mapa (era
 *  una segunda lista con los mismos cuatro nombres escritos otra vez). */
const ANIM_CATEGORY_LABEL: Record<SlideAnimCategory, DocsKey> = {
  entrance: 'slides.category.entrance',
  emphasis: 'slides.category.emphasis',
  exit: 'slides.category.exit',
  motion: 'slides.category.motion',
};

const categoryOptions = (t: DocsT): { value: SlideAnimCategory; label: string }[] =>
  (Object.keys(ANIM_CATEGORY_LABEL) as SlideAnimCategory[]).map((value) => ({
    value,
    label: t(ANIM_CATEGORY_LABEL[value]),
  }));

const TRIGGER_OPTIONS: { value: SlideAnimTrigger; labelKey: DocsKey }[] = [
  { value: 'click', labelKey: 'slides.anim.onClickTrigger' },
  { value: 'with', labelKey: 'slides.anim.withPrev' },
  { value: 'after', labelKey: 'slides.anim.afterPrev' },
];

/** Todos los efectos (orden de declaración: entrada, énfasis, salida). */
const ANIM_TYPES = Object.keys(ANIM_CATEGORY) as SlideAnimType[];
/** Opciones del select de efecto de una categoría (derivadas de ANIM_CATEGORY). */
const effectOptionsOf = (cat: SlideAnimCategory, t: DocsT): { value: string; label: string }[] =>
  ANIM_TYPES.filter((k) => ANIM_CATEGORY[k] === cat).map((k) => ({
    value: k,
    label: t(ANIM_EFFECT_LABEL[k]),
  }));

/** Los gráficos que se eligen: un tipo o su variante. */
const chartTypeOptions = (t: DocsT): { value: string; label: string }[] =>
  CLASES_DE_GRAFICO.map((k) => ({ value: k, label: t(ROTULO_DE_CLASE[k]) }));

/** Datos de arranque de un gráfico nuevo: 1.ª fila cabecera, 1.ª columna rótulos. */
const DEFAULT_CHART_GRID: string[][] = [
  ['', 'Serie 1'],
  ['Ene', '10'],
  ['Feb', '15'],
  ['Mar', '7'],
  ['Abr', '12'],
];

/* ---------- Constantes y utilidades ---------- */

/** Escenario base: ancho INTERNO fijo (las cajas van en % → solo la proporción
 *  cambia el alto). STAGE_H es el alto por defecto (16:9); el efectivo lo da
 *  stageHeight(model.size). */
const STAGE_W = 960;
const STAGE_H = 540;
/** Ancho de la miniatura del carril (§7.2: caja 128×72 en 16:9). */
const THUMB_W = 128;
/** Ancho del carril cuando enseña el esquema en vez de las miniaturas. */
const ESQUEMA_W = 320;
/** Aire alrededor del escenario al auto-encajar. */
const FIT_GAP = 64;

/* ---------- Tamaño del lienzo (fase Slides-Tamaño) ----------
 * El lienzo era 16:9 fijo (960×540). Ahora el modelo puede fijar su PROPORCIÓN
 * (16:9, 4:3 o personalizada); como las cajas van en % del lienzo, solo importa
 * la proporción: el ancho interno se mantiene en STAGE_W y la ALTURA se deriva
 * (stageHeight). El escenario se escala SIEMPRE de forma uniforme, así que nada
 * se deforma; al cambiar de proporción las cajas conservan su % (una a ancho
 * completo lo sigue estando, una centrada sigue centrada) y el contenido REFLUYE
 * al nuevo alto (4:3 = más alto) en vez de estirarse. Helpers puros y exportados
 * para el self-test (bun test). */

/** Proporción (ancho/alto) de los presets con proporción fija. */
const PRESET_ASPECT: Record<'16:9' | '4:3', number> = { '16:9': 16 / 9, '4:3': 4 / 3 };
/** Topes de proporción de un tamaño personalizado (evita lienzos degenerados: un
 *  panorámico extremo o una tira vertical siguen siendo usables y escalables). */
const MIN_ASPECT = 0.2;
const MAX_ASPECT = 5;

export { sanitizeSlideSize };

/** Proporción efectiva (ancho/alto) del lienzo, topada a un rango sano. Ausente
 *  = 16:9. Pura y exportada para bun test. */
export function slideAspect(size: SlideSize | undefined): number {
  if (size?.preset === '4:3') return PRESET_ASPECT['4:3'];
  if (size?.preset === 'custom' && size.w && size.h)
    return clamp(size.w / size.h, MIN_ASPECT, MAX_ASPECT);
  return PRESET_ASPECT['16:9'];
}

/** Alto efectivo del escenario en px del sistema interno (ancho fijo STAGE_W):
 *  STAGE_W / proporción. 16:9 → 540, 4:3 → 720. Pura y exportada para bun test. */
export function stageHeight(size: SlideSize | undefined): number {
  return STAGE_W / slideAspect(size);
}

/** Acento de edición del lienzo: latón de suite (como Docs/Datos). El color de
 *  producto (ocre) se reserva al tile del launcher, no al cromo de edición. */
const ACCENT = 'var(--editor-select, var(--sytue-primary-500))';
/** Distancia en px de pantalla a la que una caja arrastrada se pega a una guía. */
const TOLERANCIA_GUIA_PX = 6;

/** Techo del modelo serializado ANTES de aceptar una imagen: el op-body del
 * colab Go corta en 1 MiB (client.go, maxMessageBytes) y el mensaje que lo
 * envuelve añade poco más; por encima, el autosave se pierde entero. */
const MODEL_MAX_CHARS = 900_000;

/** Tinta del contenido sobre papel blanco (negro de marca de CONTENT_PALETTE, §5). */
const INK = CONTENT_PALETTE[0];
/** Ctrl/⌘+D sobre la tira de diapositivas: duplicar la enfocada. Pura, para probarla. */
export function esDuplicarDiapo(e: {
  key: string;
  ctrlKey: boolean;
  metaKey: boolean;
  shiftKey: boolean;
  altKey: boolean;
}): boolean {
  return (e.ctrlKey || e.metaKey) && !e.shiftKey && !e.altKey && e.key.toLowerCase() === 'd';
}

/** El punto del puntero láser y su halo: el rojo de CONTENT_PALETTE, que es el de la luz
 *  de un láser; el halo, el mismo con opacidad. La app nativa usa el mismo (`presentar.go`). */
const LASER = CONTENT_PALETTE[5];
const LASER_HALO = `${LASER}99`;

/* ---------- Temas de presentación (fase Slides-Temas) ----------
 * Set corto de presets SÓLIDOS (fondo + tinta + fuente), anti-slop: sin
 * degradados; hex reutilizados de CONTENT/HIGHLIGHT_PALETTE (§5), sin hex
 * nuevos. Ausente = Papel (fondo blanco, tinta negra, fuente de la app). */

/** Fondo por defecto (sin tema): el papel blanco del editor (token, cae a white). */
const DEFAULT_BG = 'var(--editor-page-bg, white)';
/** El blanco de DEFAULT_BG como color, para medir contra él (inkOver). */
const PAPEL = '#FFFFFF';

export interface SlideVisuals {
  /** Color de fondo resuelto (CSS). */
  bg: string;
  /** Color de tinta/texto resuelto (CSS). */
  ink: string;
  /** Familia tipográfica del tema; undefined = la de la app (--font-sans). */
  font?: string;
  /** Imagen de fondo (dataURL ya comprobado): cubre la diapositiva sobre el color. */
  img?: string;
}

export const SLIDE_THEMES: {
  id: SlideThemeId;
  labelKey: DocsKey;
  bg: string;
  ink: string;
  font?: string;
}[] = [
  {
    id: 'carbon',
    labelKey: 'slides.theme.charcoal',
    bg: CONTENT_PALETTE[0],
    ink: CONTENT_PALETTE[3],
  },
  {
    id: 'pizarra',
    labelKey: 'slides.theme.slate',
    bg: CONTENT_PALETTE[1],
    ink: CONTENT_PALETTE[3],
  },
  {
    id: 'arena',
    labelKey: 'slides.theme.sand',
    bg: HIGHLIGHT_PALETTE[1],
    ink: CONTENT_PALETTE[0],
    font: 'Georgia',
  },
  { id: 'menta', labelKey: 'slides.theme.mint', bg: HIGHLIGHT_PALETTE[2], ink: CONTENT_PALETTE[0] },
  { id: 'cielo', labelKey: 'slides.theme.sky', bg: HIGHLIGHT_PALETTE[3], ink: CONTENT_PALETTE[0] },
];

/** Fondo/tinta/fuente efectivos de una diapositiva: el fondo propio manda sobre
 *  el del tema; tinta y fuente vienen del tema (o de la app). Sobre un fondo propio en
 *  el que la tinta del tema no se lee, la tinta se invierte (inkOver); con imagen de
 *  fondo no, porque tapa el color. Pura y exportada para el self-test (bun test). */
export function slideVisuals(model: SlidesModel, slide: Slide): SlideVisuals {
  const theme: { bg: string; ink: string; font?: string } | undefined =
    SLIDE_THEMES.find((t) => t.id === model.theme) ??
    sanitizeCustomThemes(model.themes).find((t) => t.id === model.theme);
  const propio = slide.bg && slide.bg !== 'transparent' ? slide.bg : undefined;
  const bg = propio ?? theme?.bg ?? DEFAULT_BG;
  const img = fondoImagen(slide);
  // Papel: el folio es blanco en los dos temas de la app (DEFAULT_BG).
  const ink =
    propio && !img ? inkOver(propio, theme?.bg ?? PAPEL, theme?.ink ?? INK) : (theme?.ink ?? INK);
  // font e img solo si las hay (no emitir `undefined` explícito).
  return { bg, ink, ...(theme?.font ? { font: theme.font } : {}), ...(img ? { img } : {}) };
}

/** Style con el fondo/tinta del tema y la fuente (override local de --font-sans que
 *  .sytue-slidebox lee, sin tocar el token global): la del tema o, si no la fija, la de
 *  los documentos (`--font-document`), que no es la de la interfaz. */
function visualsStyle(v: SlideVisuals): CSSProperties {
  return {
    background: v.img ? `${v.bg} url("${v.img}") center / cover no-repeat` : v.bg,
    color: v.ink,
    ['--font-sans' as string]: v.font ?? 'var(--font-document)',
  };
}

/** Valor de la opción «Personalizar tema…» del select de tema: no es un tema, abre el panel. */
const CUSTOM_THEME_VALUE = '__custom__';

/** Opciones del select de tema (1.ª = Papel/predeterminado, value ''). */
const THEME_OPTIONS: { value: string; labelKey: DocsKey }[] = [
  { value: '', labelKey: 'slides.theme.paper' },
  ...SLIDE_THEMES.map((tema) => ({ value: tema.id, labelKey: tema.labelKey })),
];

/** Paleta del fondo POR diapositiva: 'transparent' = usar el del tema, más los
 *  sólidos de los temas (sin hex nuevos). */
const SLIDE_BG_PALETTE: readonly string[] = [
  'transparent',
  CONTENT_PALETTE[3], // blanco
  CONTENT_PALETTE[0], // carbón
  CONTENT_PALETTE[1], // pizarra
  HIGHLIGHT_PALETTE[1], // arena
  HIGHLIGHT_PALETTE[2], // menta
  HIGHLIGHT_PALETTE[3], // cielo
];

// El anillo canónico vive en `@sytue/ui/styles.css` (.sytue-focus-ring): una sola
// definición para toda la suite, en vez de la copia que cada fichero perdía a su manera.
const FOCUS_RING = 'sytue-focus-ring';

/* Tipografía del CONTENIDO de las cajas (los tamaños van en px del escenario
 * 960×540 y escalan con él). Sin hex: tokens y color-mix sobre tokens. */
const BOX_CSS = `
.sytue-slidebox { font-family: var(--font-sans, Inter, sans-serif); line-height: 1.25; word-wrap: break-word; caret-color: ${ACCENT}; }
.sytue-slidebox ::selection { background: color-mix(in srgb, ${ACCENT} 25%, transparent); }
.sytue-slidebox h1 { font-size: 44px; font-weight: 700; margin: 0; }
.sytue-slidebox h2 { font-size: 30px; font-weight: 600; margin: 0; }
.sytue-slidebox h3 { font-size: 24px; font-weight: 600; margin: 0; }
.sytue-slidebox p { font-size: 20px; margin: 0 0 0.3em; }
/* \`revert\` devuelve la viñeta y el número que quita el reset global, como en el folio. */
.sytue-slidebox ul, .sytue-slidebox ol { font-size: 20px; margin: 0 0 0.3em; padding-left: 1.2em; list-style: revert; }
/* Una tabla del editor no trae estilo: sin esto no se le ven las celdas. La importada de un
 * fichero dice el suyo (con su border-collapse), y ahí solo se pinta el borde que trae. */
.sytue-slidebox table { border-collapse: collapse; width: 100%; table-layout: fixed; margin: 0 0 0.3em; }
.sytue-slidebox :is(td, th) { font-size: 20px; padding: 4px 8px; vertical-align: top; }
.sytue-slidebox table:not([style*='border-collapse']) :is(td, th) { border: 1px solid color-mix(in srgb, currentColor 35%, transparent); }

/* Tiradores de mover/redimensionar. Sin touch-action:none el navegador se queda
 * el gesto del dedo como scroll del lienzo y el pointermove no llega nunca: con
 * ratón se arrastraba y con el dedo no. En pantalla táctil el ::after agranda
 * SOLO la zona de toque (10 px no los acierta nadie). */
.sytue-slide-handle { touch-action: none; }
@media (pointer: coarse) {
  .sytue-slide-handle::after { content: ''; position: absolute; inset: -16px; }
}

/* Transiciones del modo presentación (por diapositiva) y animaciones de ENTRADA
 * de las cajas al revelarlas. Solo si el usuario no pide movimiento reducido;
 * con reduced-motion el cambio es instantáneo (la caja aparece ya visible: sin
 * regla de animación, no queda atrapada en el fotograma inicial). */
@media (prefers-reduced-motion: no-preference) {
  .sytue-present-fade { animation: sytue-present-fade 300ms ease-out both; }
  .sytue-present-slide-fwd { animation: sytue-present-slide-fwd 300ms ease-out both; }
  .sytue-present-slide-back { animation: sytue-present-slide-back 300ms ease-out both; }
  /* Entrada. */
  .sytue-anim-fade { animation: sytue-anim-fade 320ms ease-out both; }
  .sytue-anim-fly { animation: sytue-anim-fly 380ms cubic-bezier(0.22, 1, 0.36, 1) both; }
  .sytue-anim-zoom { animation: sytue-anim-zoom 300ms ease-out both; }
  /* Énfasis (vuelven al reposo: fill both es seguro). */
  .sytue-anim-pulse { animation: sytue-anim-pulse 620ms ease-in-out both; }
  .sytue-anim-spin { animation: sytue-anim-spin 700ms ease-in-out both; }
  .sytue-anim-grow-shrink { animation: sytue-anim-grow-shrink 560ms ease-in-out both; }
  /* Salida (terminan ocultas: fill both mantiene el fotograma final). */
  .sytue-anim-fade-out { animation: sytue-anim-fade-out 300ms ease-in both; }
  .sytue-anim-fly-out { animation: sytue-anim-fly-out 380ms cubic-bezier(0.4, 0, 1, 0.6) both; }
  .sytue-anim-zoom-out { animation: sytue-anim-zoom-out 300ms ease-in both; }
  /* Morph: FLIP desde la caja emparejada de la diapositiva anterior (variables
   * --mdx/--mdy/--msx/--msy en línea; transform-origin en la esquina superior izq.). */
  .sytue-morph { animation: sytue-morph 520ms cubic-bezier(0.4, 0, 0.2, 1) both; }
  /* Trayectoria de movimiento: la caja recorre su offset-path (autoría en línea,
   * en px) de 0 % a 100 %. offset-rotate:0 evita el giro automático; con reduced
   * motion no hay regla y la caja salta directa a offset-distance:100 % (el final). */
  .sytue-motion { animation: sytue-motion 640ms cubic-bezier(0.4, 0, 0.2, 1) both; }
}
/* Aparecer y desaparecer con retardo: no es movimiento, así que no depende de la
 * preferencia. Solo cambia la visibilidad cuando se cumple el retardo. */
.sytue-anim-appear { animation: sytue-anim-appear 1ms step-end both; }
.sytue-anim-disappear { animation: sytue-anim-disappear 1ms step-end both; }
@keyframes sytue-anim-appear { from { visibility: hidden; } }
@keyframes sytue-anim-disappear { to { visibility: hidden; } }
@keyframes sytue-present-fade { from { opacity: 0; } }
@keyframes sytue-present-slide-fwd { from { opacity: 0; transform: translateX(4%); } }
@keyframes sytue-present-slide-back { from { opacity: 0; transform: translateX(-4%); } }
@keyframes sytue-anim-fade { from { opacity: 0; } }
@keyframes sytue-anim-fly { from { opacity: 0; transform: translateY(26px); } }
@keyframes sytue-anim-zoom { from { opacity: 0; transform: scale(0.82); } }
@keyframes sytue-anim-pulse { 0%, 100% { transform: scale(1); } 50% { transform: scale(1.06); } }
@keyframes sytue-anim-spin { from { transform: rotate(0); } to { transform: rotate(360deg); } }
@keyframes sytue-anim-grow-shrink { 0%, 100% { transform: scale(1); } 50% { transform: scale(1.22); } }
@keyframes sytue-anim-fade-out { to { opacity: 0; } }
@keyframes sytue-anim-fly-out { to { opacity: 0; transform: translateY(26px); } }
@keyframes sytue-anim-zoom-out { to { opacity: 0; transform: scale(0.82); } }
@keyframes sytue-morph { from { transform: translate(var(--mdx, 0), var(--mdy, 0)) scale(var(--msx, 1), var(--msy, 1)); } }
/* La caja declara offset-distance:100 % en línea (su reposo = final de la
 * trayectoria); el keyframe solo la arranca en 0 %. */
@keyframes sytue-motion { from { offset-distance: 0%; } }
`;

function clamp(n: number, min: number, max: number): number {
  return Math.min(max, Math.max(min, n));
}

function newBox(x: number, y: number, w: number, h: number, html: string): SlideBox {
  return { id: crypto.randomUUID(), x, y, w, h, html };
}

const titleHtml = (t: DocsT): string => `<h1>${t('slides.placeholder.title')}</h1>`;
const bodyHtml = (t: DocsT): string => `<p>${t('slides.placeholder.body')}</p>`;

function layoutBoxes(layout: SlideLayoutId, t: DocsT): SlideBox[] {
  switch (layout) {
    case 'titulo':
      return [newBox(10, 35, 80, 20, titleHtml(t))]; // igual que el modelo vacío (§7.2)
    case 'titulo-cuerpo':
      return [newBox(8, 8, 84, 16, titleHtml(t)), newBox(8, 30, 84, 60, bodyHtml(t))];
    case 'dos-columnas':
      return [
        newBox(8, 8, 84, 16, titleHtml(t)),
        newBox(8, 30, 40, 60, bodyHtml(t)),
        newBox(52, 30, 40, 60, bodyHtml(t)),
      ];
  }
}

/** Los tres diseños de serie del editor, con su nombre en el idioma de la sesión. */
function builtinLayouts(t: DocsT): SlideLayout[] {
  return SLIDE_LAYOUTS.map((l) => ({ id: l.id, name: t(l.labelKey), boxes: layoutBoxes(l.id, t) }));
}

/** Diapositiva nueva con un diseño. Con `layouts` (los del modelo) la diapositiva guarda el
 *  id del diseño; sin ellos, es la del modelo vacío y no lleva ninguno. */
function newSlide(layout: string, t: DocsT, layouts?: readonly SlideLayout[]): Slide {
  const def = (layouts ?? builtinLayouts(t)).find((l) => l.id === layout);
  const boxes = def ? boxesFromLayout(def, () => crypto.randomUUID()) : [];
  return { id: crypto.randomUUID(), boxes, ...(layouts && def ? { layout: def.id } : {}) };
}

function emptySlidesModel(t: DocsT): SlidesModel {
  return { slides: [newSlide('titulo', t)] };
}

/** Reflujo de plantilla: el TEXTO entra por orden en las cajas de la plantilla;
 * imágenes y formas se conservan tal cual (cambiar la disposición no puede
 * destruirlas). Pura y exportada para el self-test (bun test). */
export function mergeLayoutBoxes(layout: SlideLayoutId, boxes: SlideBox[], t: DocsT): SlideBox[] {
  // Todo lo que no es texto (imagen, forma, gráfico, smartart) sobrevive intacto.
  const def = builtinLayouts(t).find((l) => l.id === layout);
  return def ? mergeIntoLayout(def, boxes, () => crypto.randomUUID()) : boxes;
}

/** Encuadre inicial de una imagen en % del escenario: 40 % de ancho (70 % de
 * alto máx.), centrado y con el aspecto conservado (el % vertical corrige la
 * proporción del lienzo, `sh` = stageHeight). Pura y exportada para el self-test. */
export function imageBoxRect(
  nw: number,
  nh: number,
  sh: number = STAGE_H,
): Pick<SlideBox, 'x' | 'y' | 'w' | 'h'> {
  let w = 40;
  let h = (w * (nh / Math.max(1, nw)) * STAGE_W) / sh;
  if (h > 70) {
    w = (w * 70) / h;
    h = 70;
  }
  w = Math.max(4, w);
  h = Math.max(4, h);
  return { x: (100 - w) / 2, y: (100 - h) / 2, w, h };
}

/* ---------- Medios incrustados (audio/vídeo) ----------
 * Detección de tipo por MIME/extensión y saneado del origen (frontera de
 * confianza: la URL la teclea el usuario). Puro + test (slides-media.test.ts). */

/** Descriptor de medio ya validado (lo que persiste el comando 'media'). */
export interface MediaSpec {
  mediaType: 'video' | 'audio';
  src: string;
  poster?: string;
  controls: boolean;
  autoplay: boolean;
  loop: boolean;
  /** Subtítulos WebVTT ya saneados (slides/subtitulos.ts); ausente = sin ellos. */
  tracks?: SlideTrack[];
}

/** Valida/normaliza el descriptor del comando 'media' (JSON ya parseado): tipo
 *  válido y origen seguro son obligatorios; el póster (imagen) y las banderas son
 *  opcionales. `null` = no insertar. Pura y exportada para bun test. */
export function sanitizeMediaSpec(raw: unknown): MediaSpec | null {
  if (!raw || typeof raw !== 'object') return null;
  const o = raw as Record<string, unknown>;
  const mediaType =
    o['mediaType'] === 'audio' ? 'audio' : o['mediaType'] === 'video' ? 'video' : null;
  if (!mediaType) return null;
  const src = typeof o['src'] === 'string' ? safeMediaSrc(o['src']) : null;
  if (!src) return null;
  const poster =
    typeof o['poster'] === 'string' ? safeMediaSrc(o['poster'], /^data:image\//i) : null;
  const spec: MediaSpec = {
    mediaType,
    src,
    controls: o['controls'] !== false, // ausente = con controles
    autoplay: o['autoplay'] === true,
    loop: o['loop'] === true,
  };
  const tracks = sanitizeTracks(o['tracks']);
  return { ...spec, ...(poster ? { poster } : {}), ...(tracks.length > 0 ? { tracks } : {}) };
}

/** Destino de una tecla del modo presentación: índice destino (con topes),
 * 'exit' o null si la tecla no navega. Pura y exportada para bun test.
 *
 * Es la tabla de PowerPoint y Keynote: ↓ e Intro avanzan como → y ↑ y Retroceso
 * retroceden como ←, porque un mando de presentaciones manda unas u otras según la
 * marca. Fyne repite esta misma tabla en `TeclaPresentando`.
 *
 * `hidden` (de `hiddenMask`) marca las diapositivas ocultas: las cuatro direcciones
 * las saltan, también Inicio y Fin, que van a la primera y la última que se enseñan.
 * Sin él, o sin ocultas, es la tabla de siempre. */
export function presentKeyTarget(
  key: string,
  idx: number,
  last: number,
  hidden: readonly boolean[] = [],
): number | 'exit' | null {
  switch (key) {
    case 'ArrowRight':
    case 'ArrowDown':
    case ' ':
    case 'Enter':
    case 'PageDown':
      return Math.min(last, nextShown(hidden, idx, 1) ?? (hidden.length > 0 ? idx : idx + 1));
    case 'ArrowLeft':
    case 'ArrowUp':
    case 'Backspace':
    case 'PageUp':
      return Math.max(0, nextShown(hidden, idx, -1) ?? (hidden.length > 0 ? idx : idx - 1));
    case 'Home':
      return nextShown(hidden, -1, 1) ?? 0;
    case 'End':
      return Math.min(last, nextShown(hidden, hidden.length, -1) ?? last);
    case 'Escape':
      return 'exit';
    default:
      return null;
  }
}

/** Cifras que se recuerdan para «número + Intro»: con cuatro caben 9999 diapositivas,
 *  y una cifra de más (un dedo que repite) no deja el número para siempre inservible. */
const PRESENT_DIGITS_MAX = 4;

/** «Número + Intro»: la diapositiva (0-based) que nombran las cifras tecleadas (1-based,
 *  como las cuenta quien presenta), con tope en la última. Sin cifras o con un 0, null:
 *  no hay diapositiva cero y adivinar una sería peor que no moverse. Pura. */
export function slideFromDigits(digits: string, last: number): number | null {
  if (!/^[0-9]+$/.test(digits)) return null;
  const n = Number.parseInt(digits, 10);
  if (n < 1) return null;
  return Math.min(last, n - 1);
}

/** Lo que pide una tecla en el modo presentación. `advance` es granular (revela las
 *  animaciones una a una); `go` salta a una diapositiva entera. */
export type PresentCommand =
  | { kind: 'advance'; dir: 1 | -1 }
  | { kind: 'go'; to: number }
  | { kind: 'exit' }
  | { kind: 'notes' }
  | { kind: 'presenter' }
  | { kind: 'blank'; color: 'black' | 'white' }
  | { kind: 'help' }
  | { kind: 'laser' }
  | { kind: 'grid' }
  | { kind: 'pen' }
  | { kind: 'erase' }
  | { kind: 'resume' };

/** Teclas que solo modifican a otra: «?» llega con Mayúsculas, y pulsar Mayúsculas no
 *  puede devolver la pantalla negra ni borrar el número a medio teclear. */
const PRESENT_MODIFIERS = new Set(['Shift', 'Control', 'Alt', 'AltGraph', 'Meta', 'CapsLock']);

/** El teclado del modo presentación entero, puro para probarlo sin DOM: qué pide la
 *  tecla y cómo queda el número a medio teclear (`digits`). Con la pantalla en negro o
 *  en blanco (`blanked`), CUALQUIER tecla vuelve y no hace nada más, como en PowerPoint:
 *  quien la apagó no quiere que la tecla con la que la enciende además pase de página.
 *  Fyne lo reparte entre `Tecla` y `Runa` con la misma tabla. */
export function presentCommand(
  key: string,
  s: { idx: number; last: number; digits: string; blanked: boolean; hidden?: readonly boolean[] },
): { cmd: PresentCommand | null; digits: string } {
  if (PRESENT_MODIFIERS.has(key)) return { cmd: null, digits: s.digits };
  if (s.blanked) return { cmd: { kind: 'resume' }, digits: '' };
  if (/^[0-9]$/.test(key)) {
    return { cmd: null, digits: (s.digits + key).slice(-PRESENT_DIGITS_MAX) };
  }
  if (key === 'Enter' && s.digits !== '') {
    const to = slideFromDigits(s.digits, s.last);
    return { cmd: to === null ? null : { kind: 'go', to }, digits: '' };
  }
  switch (key) {
    case 'ArrowRight':
    case 'ArrowDown':
    case ' ':
    case 'Enter':
      return { cmd: { kind: 'advance', dir: 1 }, digits: '' };
    case 'ArrowLeft':
    case 'ArrowUp':
    case 'Backspace':
      return { cmd: { kind: 'advance', dir: -1 }, digits: '' };
    case 'n':
    case 'N':
      return { cmd: { kind: 'notes' }, digits: '' };
    case 'p':
    case 'P':
      return { cmd: { kind: 'presenter' }, digits: '' };
    case 'b':
    case 'B':
    case '.':
      return { cmd: { kind: 'blank', color: 'black' }, digits: '' };
    case 'w':
    case 'W':
    case ',':
      return { cmd: { kind: 'blank', color: 'white' }, digits: '' };
    case '?':
    case 'h':
    case 'H':
      return { cmd: { kind: 'help' }, digits: '' };
    case 'l':
    case 'L':
      return { cmd: { kind: 'laser' }, digits: '' };
    case 'g':
    case 'G':
      return { cmd: { kind: 'grid' }, digits: '' };
    case 'd':
    case 'D':
      return { cmd: { kind: 'pen' }, digits: '' };
    case 'e':
    case 'E':
      return { cmd: { kind: 'erase' }, digits: '' };
  }
  const target = presentKeyTarget(key, s.idx, s.last, s.hidden);
  if (target === null) return { cmd: null, digits: '' };
  return { cmd: target === 'exit' ? { kind: 'exit' } : { kind: 'go', to: target }, digits: '' };
}

/** Índice destino (0-based, con topes) de un enlace de acción de caja al hacer
 *  clic en presentación; `null` si el destino no es válido. `idx`/`last` son la
 *  diapositiva actual y la última (0-based). Los destinos relativos saltan las
 *  ocultas (`hidden`) como las teclas; el que nombra un número va a ella aunque esté
 *  oculta, como «número + Intro». Pura y exportada para bun test. */
export function actionTarget(
  action: SlideLinkTarget,
  idx: number,
  last: number,
  hidden: readonly boolean[] = [],
): number | null {
  if (action === 'first') return presentKeyTarget('Home', idx, last, hidden) as number;
  if (action === 'last') return presentKeyTarget('End', idx, last, hidden) as number;
  if (action === 'next') return presentKeyTarget('ArrowRight', idx, last, hidden) as number;
  if (action === 'prev') return presentKeyTarget('ArrowLeft', idx, last, hidden) as number;
  // Número 1-based de diapositiva: fuera de rango = sin destino.
  return typeof action === 'number' && action >= 1 && action <= last + 1 ? action - 1 : null;
}

/** Etiqueta legible del destino de un enlace de acción (tooltip/aria). */
function actionLabel(t: DocsT, action: SlideLinkTarget): string {
  switch (action) {
    case 'first':
      return t('slides.link.goFirst');
    case 'last':
      return t('slides.link.goLast');
    case 'next':
      return t('slides.link.goNext');
    case 'prev':
      return t('slides.link.goPrev');
    default:
      return t('slides.link.goTo', { n: action });
  }
}

/** Atajo de «Ocultar diapositiva», el de PowerPoint en Windows. */
export const HIDE_SLIDE_KEYS = 'Ctrl+Shift+H';

/** ¿Es el atajo de «Ocultar diapositiva»? Ctrl o Cmd, con Mayúsculas y sin Alt. */
export function isHideSlideKey(e: {
  key: string;
  ctrlKey: boolean;
  metaKey: boolean;
  shiftKey: boolean;
  altKey: boolean;
}): boolean {
  return (e.ctrlKey || e.metaKey) && e.shiftKey && !e.altKey && e.key.toLowerCase() === 'h';
}

/** Alterna «oculta al presentar» en la diapositiva `i` sin mutar. El campo solo se
 *  escribe cuando es `true` (JSON mínimo, como `hideMaster`); fuera de rango devuelve
 *  el array original. Pura y exportada para bun test. */
export function toggleSlideHidden(slides: Slide[], i: number): Slide[] {
  if (i < 0 || i >= slides.length) return slides;
  return slides.map((s, j) => {
    if (j !== i) return s;
    const ns = { ...s };
    if (ns.hidden) delete ns.hidden;
    else ns.hidden = true;
    return ns;
  });
}

/* ---------- Patrón de diapositiva (slide master) ----------
 * Un `master` opcional en el modelo aporta cajas que se pintan DETRÁS de las de
 * cada diapositiva (logo, pie, número de página). Sin master = comportamiento
 * clásico. Las cajas de texto del patrón admiten los campos {n} (número de
 * diapositiva, 1-based) y {total} (total), sustituidos por diapositiva al pintar;
 * en el modo «Editar patrón» se muestran literales (es lo que se edita). Helpers
 * puros y exportados para el self-test (bun test). */

const FIELD_N = /\{n\}/g;
const FIELD_TOTAL = /\{total\}/g;

/** Sustituye los campos {n}/{total} del HTML de una caja del patrón por el número
 *  (1-based) y el total de diapositivas. Pura y exportada para bun test. */
export function substituteMasterFields(html: string, n: number, total: number): string {
  return html.replace(FIELD_TOTAL, String(total)).replace(FIELD_N, String(n));
}

/** Cajas del patrón resueltas para la diapositiva `index` (0-based), con {n}/{total} ya
 *  sustituidos: las del patrón (salvo que su diseño lo oculte) y, encima, las formas de su
 *  diseño. Vacío si la diapositiva lo oculta (hideMaster), que oculta las dos cosas, como
 *  PowerPoint. Pura y exportada para bun test. */
export function masterBoxesFor(
  model: SlidesModel & Partial<Pick<ModeloDePase, 'numeros' | 'total'>>,
  index: number,
): SlideBox[] {
  const slide = model.slides[index];
  if (!slide || slide.hideMaster) return [];
  const layout = layoutOfSlide(model, index);
  const boxes = [
    ...(layout?.hideMaster ? [] : (model.master?.boxes ?? [])),
    ...(layout?.decor ?? []),
  ];
  // En una presentación personalizada, los de la entera.
  const n = model.numeros?.[index] ?? index + 1;
  const total = model.total ?? model.slides.length;
  return boxes.map((b) =>
    seEscribe(b) ? { ...b, html: substituteMasterFields(b.html, n, total) } : b,
  );
}

/** Las líneas de las formas del diseño de la diapositiva `index` (extremos sueltos), que se
 *  pintan con las cajas del patrón, debajo de las de la diapositiva. Pura. */
export function layoutConnectorsFor(model: SlidesModel, index: number): SlideConnector[] {
  const slide = model.slides[index];
  if (!slide || slide.hideMaster) return [];
  return layoutOfSlide(model, index)?.connectors ?? [];
}

/** Cajas EFECTIVAS de una diapositiva = patrón (detrás) + propias (delante). Es lo
 *  que pintan miniaturas, presentación y vista del moderador. Fuera de rango =
 *  vacío. Pura y exportada para bun test. */
export function resolveSlideBoxes(model: SlidesModel, index: number): SlideBox[] {
  const slide = model.slides[index];
  if (!slide) return [];
  return [...masterBoxesFor(model, index), ...slide.boxes];
}

/* ---------- Animaciones de caja (fase Slides-Animación avanzada) ----------
 * La lógica pura (secuencia por disparador, pasos, presencia/disparo, orden y
 * emparejado morph) vive en slides/anim.ts y se testea con bun. Aquí solo se
 * consume para el render y los comandos de edición. */

/** Rótulo legible de una caja (panel de animaciones y `aria-label` del marco).
 *  Exportado para test/slides-alt.test.ts. */
export function boxLabel(t: DocsT, b: SlideBox): string {
  // Con texto alternativo, una caja se nombra por lo que muestra y no por su tipo (marco del
  // escenario y panel de animaciones), recortada como el texto de abajo. Si lleva texto, manda él.
  const alt = seEscribe(b) && textoLlano(b.html) !== '' ? '' : altDe(b);
  if (alt !== '') {
    // Por caracteres y no por unidades UTF-16 (un emoji no se parte), como `rotuloAlt` de Fyne.
    const cs = Array.from(alt);
    return cs.length > 30 ? `${cs.slice(0, 29).join('')}…` : alt;
  }
  if (b.kind === 'image') return t('slides.box.image');
  if (b.kind === 'media')
    return t(b.mediaType === 'audio' ? 'slides.box.audio' : 'slides.box.video');
  if (b.kind === 'chart') return t('slides.box.chart');
  if (b.kind === 'smartart') return t('slides.box.smartart');
  const text = textoLlano(b.html);
  if (b.kind === 'shape' && text === '') {
    const forma = formaDe(b.shape);
    return forma ? t(forma.labelKey) : t('slides.box.shape');
  }
  return text === '' ? t('slides.textBox') : text.length > 30 ? `${text.slice(0, 29)}…` : text;
}

/* ---------- Gráfico de diapositiva ----------
 * La escena (marcas ya colocadas) es de `./grafico`; aquí solo se pinta, LLENANDO la caja:
 * viewBox = px intrínsecos de la caja, sin distorsión. */
export { parseChartCell, slideChartData } from './grafico';

function SlideChartView({
  chart,
  alt,
  vw,
  vh,
  style,
}: {
  chart: SlideChart;
  /** Su texto alternativo; vacío, qué clase de gráfico es y su título. */
  alt: string;
  vw: number;
  vh: number;
  style: CSSProperties;
}): JSX.Element {
  const t = useT();
  const { marcas, vacio, letra } = escenaDeGrafico(chart, vw, vh);
  if (vacio) {
    return (
      <div
        class="pointer-events-none grid h-full w-full place-items-center px-2 text-center"
        style={{ color: CHART_MUTED, ...style }}
      >
        <span style={{ fontSize: `${letra + 1}px` }}>{t('slides.chart.noData')}</span>
      </div>
    );
  }
  const kind = t(ROTULO_DE_CLASE[claseDeGrafico(chart)]);
  const titulo = tituloDeGrafico(chart);
  return (
    <svg
      class="pointer-events-none h-full w-full select-none"
      viewBox={`0 0 ${Math.round(vw * 100) / 100} ${Math.round(vh * 100) / 100}`}
      role="img"
      aria-label={alt || `${t('slides.chart.aria', { kind })}${titulo === '' ? '' : `: ${titulo}`}`}
      style={style}
    >
      <MarcasSvg marks={marcas} />
    </svg>
  );
}

/** Redondeo a centésima de px: caminos compactos. */
const cpx = (n: number): number => Math.round(n * 100) / 100;

/* ---------- SmartArt de diapositiva (fase Slides-SmartArt) ----------
 * Dibuja el diagrama LLENANDO la caja (viewBox = px del escenario, sin
 * distorsión). El auto-layout es puro (smartArtLayout); el color sale del TEMA
 * activo vía `currentColor` (= la tinta que hereda la caja), con opacidades
 * sobrias: nodos con relleno tenue y borde, texto a plena tinta. Sin degradados. */

/** Rótulo accesible del diagrama según su disposición (las mismas claves que el
 *  SmartArt del folio: un diagrama se llama igual en toda la suite). */
const SMARTART_ARIA: Record<SmartArtLayout, DocsKey> = {
  list: 'smartart.kind.list',
  process: 'smartart.kind.process',
  cycle: 'smartart.kind.cycle',
  hierarchy: 'smartart.kind.hierarchy',
};

function SmartArtView({
  smart,
  alt,
  vw,
  vh,
  style,
}: {
  smart: SlideSmartArt;
  alt: string;
  vw: number;
  vh: number;
  style: CSSProperties;
}): JSX.Element {
  const t = useT();
  // Saneado tolerante: un modelo viejo/corrupto sin items válidos no revienta.
  const items = Array.isArray(smart.items) ? smart.items : [];
  const layout = SMARTART_IDS.has(smart.layout) ? smart.layout : 'list';
  const geo = smartArtLayout(layout, items, vw, vh);
  const bullet = layout === 'list';

  if (geo.nodes.length === 0) {
    return (
      <div
        class="pointer-events-none grid h-full w-full place-items-center px-2 text-center"
        style={{ color: 'currentColor', ...style, opacity: 0.6 }}
      >
        <span style={{ fontSize: `${Math.max(8, Math.min(13, vh * 0.06))}px` }}>
          {t('smartart.empty')}
        </span>
      </div>
    );
  }

  const headSize = clamp(Math.min(vw, vh) * 0.03, 4, 12);

  return (
    <svg
      class="pointer-events-none h-full w-full select-none"
      viewBox={`0 0 ${cpx(vw)} ${cpx(vh)}`}
      role="img"
      aria-label={alt || t('smartart.aria', { kind: t(SMARTART_ARIA[layout]) })}
      style={style}
    >
      {/* Conectores primero (por debajo de los nodos). */}
      {geo.connectors.map((c, i) => {
        if (c.kind === 'elbow') {
          // Codo ortogonal padre→hijo (organigrama): baja, cruza, baja. Sin punta.
          const my = cpx((c.y1 + c.y2) / 2);
          return (
            <path
              key={`c${i}`}
              d={`M${cpx(c.x1)} ${cpx(c.y1)}V${my}H${cpx(c.x2)}V${cpx(c.y2)}`}
              fill="none"
              stroke="currentColor"
              stroke-opacity={0.42}
              stroke-width={1.5}
              stroke-linejoin="round"
            />
          );
        }
        // Flecha recta con punta (proceso/ciclo).
        const ang = Math.atan2(c.y2 - c.y1, c.x2 - c.x1);
        const h1x = cpx(c.x2 - headSize * Math.cos(ang - Math.PI / 7));
        const h1y = cpx(c.y2 - headSize * Math.sin(ang - Math.PI / 7));
        const h2x = cpx(c.x2 - headSize * Math.cos(ang + Math.PI / 7));
        const h2y = cpx(c.y2 - headSize * Math.sin(ang + Math.PI / 7));
        return (
          <g key={`c${i}`} stroke="currentColor" stroke-opacity={0.5} stroke-width={2} fill="none">
            <line
              x1={cpx(c.x1)}
              y1={cpx(c.y1)}
              x2={cpx(c.x2)}
              y2={cpx(c.y2)}
              stroke-linecap="round"
            />
            <path
              d={`M${h1x} ${h1y}L${cpx(c.x2)} ${cpx(c.y2)}L${h2x} ${h2y}`}
              stroke-linecap="round"
              stroke-linejoin="round"
            />
          </g>
        );
      })}

      {/* Nodos: forma sobria (relleno tenue + borde) + texto centrado/legible. */}
      {geo.nodes.map((nd) => {
        const fs = clamp(Math.min(nd.h * 0.32, nd.w * 0.15), 7, 20);
        const text = items[nd.i]?.text ?? '';
        return (
          <g key={`n${nd.i}`}>
            {nd.shape === 'ellipse' ? (
              <ellipse
                cx={cpx(nd.x + nd.w / 2)}
                cy={cpx(nd.y + nd.h / 2)}
                rx={cpx(nd.w / 2)}
                ry={cpx(nd.h / 2)}
                fill="currentColor"
                fill-opacity={0.08}
                stroke="currentColor"
                stroke-opacity={0.4}
                stroke-width={1.5}
              />
            ) : (
              <rect
                x={cpx(nd.x)}
                y={cpx(nd.y)}
                width={cpx(nd.w)}
                height={cpx(nd.h)}
                rx={cpx(clamp(Math.min(nd.w, nd.h) * 0.16, 2, 10))}
                fill="currentColor"
                fill-opacity={0.08}
                stroke="currentColor"
                stroke-opacity={0.4}
                stroke-width={1.5}
              />
            )}
            {/* foreignObject: centrado + ajuste de línea nativos (sin recortes por px). */}
            <foreignObject x={cpx(nd.x)} y={cpx(nd.y)} width={cpx(nd.w)} height={cpx(nd.h)}>
              <div
                style={{
                  boxSizing: 'border-box',
                  width: '100%',
                  height: '100%',
                  display: 'flex',
                  alignItems: 'center',
                  justifyContent: bullet ? 'flex-start' : 'center',
                  textAlign: bullet ? 'left' : 'center',
                  gap: '0.4em',
                  padding: `${clamp(nd.h * 0.08, 1, 6)}px ${clamp(nd.w * 0.06, 3, 14)}px`,
                  fontFamily: 'var(--font-sans, Inter, sans-serif)',
                  fontSize: `${fs}px`,
                  fontWeight: 500,
                  lineHeight: 1.2,
                  color: 'currentColor',
                  overflow: 'hidden',
                  wordBreak: 'break-word',
                }}
              >
                {bullet && (
                  <span aria-hidden="true" style={{ opacity: 0.55, flex: '0 0 auto' }}>
                    •
                  </span>
                )}
                <span style={{ minWidth: 0 }}>{text}</span>
              </div>
            </foreignObject>
          </g>
        );
      })}
    </svg>
  );
}

/* ---------- renderBox: EL render compartido del contenido de una caja ----------
 * Escenario, miniaturas y modo presentación pintan una caja SOLO por
 * aquí. `edit` añade el contenteditable y sus manejadores (únicamente cajas de
 * texto del escenario); sin `edit`, el render es estático e idéntico. */

const TEXT_BOX_CLASS = 'sytue-slidebox h-full w-full overflow-hidden px-1 outline-none';

interface TextEdit {
  boxId: string;
  onMouseDown: (e: MouseEvent) => void;
  onDblClick: (e: MouseEvent) => void;
}

/** Marcador sobrio de un medio en el escenario y las miniaturas (NO reproduce):
 *  el póster del vídeo si lo hay y, encima, el glifo del tipo; sin póster, el icono
 *  sobre un tinte tenue de la tinta. pointer-events-none: la caja se arrastra por su
 *  marco (igual que imagen/gráfico). */
function MediaPlaceholder({
  box,
  sh,
  style,
}: {
  box: SlideBox;
  sh: number;
  style: CSSProperties;
}): JSX.Element {
  const t = useT();
  const isAudio = box.mediaType === 'audio';
  const subs = trackLangs(box.tracks);
  const vw = (box.w / 100) * STAGE_W;
  const vh = (box.h / 100) * sh;
  const icon = Math.round(clamp(Math.min(vw, vh) * 0.3, 12, 72));
  const hasPoster = !isAudio && typeof box.poster === 'string' && box.poster !== '';
  return (
    <div
      class="pointer-events-none relative flex h-full w-full items-center justify-center overflow-hidden"
      style={
        hasPoster
          ? style
          : { background: 'color-mix(in srgb, currentColor 8%, transparent)', ...style }
      }
    >
      {hasPoster && (
        <img
          src={box.poster}
          alt=""
          draggable={false}
          class="absolute inset-0 h-full w-full object-contain select-none"
        />
      )}
      <span
        aria-hidden="true"
        class="relative grid place-items-center rounded-full"
        style={{
          padding: `${Math.round(icon * 0.24)}px`,
          background: hasPoster ? 'rgba(0,0,0,0.45)' : 'transparent',
          color: hasPoster ? 'white' : 'currentColor',
          opacity: hasPoster ? 1 : 0.72,
        }}
      >
        <EditorIcon name={isAudio ? 'audio' : 'video'} size={icon} />
      </span>
      {/* Con subtítulos: distintivo con sus idiomas. En el escenario, las miniaturas y la
          vista del moderador el medio no se reproduce; los subtítulos salen al presentar. */}
      {subs !== '' && (
        <span
          role="img"
          aria-label={`${t('slides.subs')}: ${subs}`}
          title={`${t('slides.subs')}: ${subs}`}
          class="absolute right-1 bottom-1 grid place-items-center rounded-sm bg-black/55 p-0.5 text-white"
        >
          <EditorIcon name="caption" size="sm" />
        </span>
      )}
    </div>
  );
}

/** `sh` = alto efectivo del escenario (stageHeight): fija el aspecto del viewBox
 *  de gráfico/diagrama/forma para que no se deformen al cambiar de proporción.
 *  `present`: en el modo presentación los medios se pintan como reproductor real
 *  (<video>/<audio> con controles); en el escenario/miniaturas, como marcador.
 *  Exportado para las pruebas (test/slides-alt.test.ts). */
/** La tinta de la diapositiva que se pinta, para el texto de sus formas (`tintaDeForma`). */
const TintaDiapo = createContext<string>(INK);

/** El HTML de una caja: el bloque que se lee o, con `edit`, el que se escribe. */
function bloqueDeTexto(
  t: DocsT,
  html: string,
  style: CSSProperties,
  edit?: TextEdit,
  extra = '',
): JSX.Element {
  const clase = TEXT_BOX_CLASS + extra;
  // El MathML vive en la sombra de cada ecuación, fuera del HTML que se guarda.
  const alMontar = html.includes(ATRIBUTO_ECUACION)
    ? (el: HTMLElement | null): void => {
        if (el) pintarEcuaciones(el);
      }
    : undefined;
  if (!edit) {
    return (
      <div
        {...(alMontar ? { ref: alMontar } : {})}
        class={clase}
        style={style}
        dangerouslySetInnerHTML={{ __html: saneaHtmlDeDocumento(html) }}
      />
    );
  }
  return (
    <div
      {...(alMontar ? { ref: alMontar } : {})}
      data-slidebox={edit.boxId}
      contentEditable
      role="textbox"
      tabIndex={0}
      aria-multiline="true"
      aria-label={t('slides.textBox')}
      lang="es"
      class={clase}
      style={style}
      dangerouslySetInnerHTML={{ __html: saneaHtmlDeDocumento(html) }}
      onMouseDown={edit.onMouseDown}
      onDblClick={edit.onDblClick}
    />
  );
}

/** El texto de una forma, encima de ella y a media altura. No se voltea con la forma. */
function TextoDeForma({ t, b, edit }: { t: DocsT; b: SlideBox; edit?: TextEdit }): JSX.Element {
  const tinta = useContext(TintaDiapo);
  const o = opacidadDe(b);
  const vacia = textoLlano(b.html) === '';
  return bloqueDeTexto(
    t,
    vacia ? HTML_FORMA_VACIA : b.html,
    {
      ...estiloTexto({ valign: 'middle' }),
      color: tintaDeForma(b.fill, tinta),
      ...(o < 1 ? { opacity: o } : {}),
    },
    edit,
    // Sin escribir, el cuerpo de la forma sigue siendo de su marco: se arrastra por él.
    ` absolute inset-0${edit ? '' : ' pointer-events-none'}`,
  );
}

export function renderBox(
  t: DocsT,
  b: SlideBox,
  sh: number,
  edit?: TextEdit,
  present = false,
): JSX.Element {
  if (b.reflect !== undefined && seVoltea(b)) {
    const { reflect, ...original } = b;
    return (
      <>
        {renderBox(t, original, sh, edit, present)}
        <Reflejo v={reflect}>{renderBox(t, sinHalos(b), sh, undefined, present)}</Reflejo>
      </>
    );
  }
  // Opacidad, sombra y volteo: del contenido, no del marco (slides/estilo.ts).
  const estilo: CSSProperties = estiloContenido(b);
  const w = (b.w / 100) * STAGE_W;
  const h = (b.h / 100) * sh;
  if (b.kind === 'image') return <ImagenCaja box={b} w={w} h={h} style={estilo} />;
  if (b.kind === 'media') {
    if (!present) return <MediaPlaceholder box={b} sh={sh} style={estilo} />;
    return <ReproductorDeMedio box={b} style={estilo} />;
  }
  if (b.kind === 'chart') {
    if (!b.chart) return <div class="h-full w-full" />;
    return <SlideChartView chart={b.chart} alt={altDe(b)} vw={w} vh={h} style={estilo} />;
  }
  if (b.kind === 'smartart') {
    if (!b.smartart) return <div class="h-full w-full" />;
    return <SmartArtView smart={b.smartart} alt={altDe(b)} vw={w} vh={h} style={estilo} />;
  }
  if (b.kind === 'shape') {
    const forma = <FormaSvg b={b} w={w} h={h} style={estilo} />;
    if (!edit && textoLlano(b.html) === '') return forma;
    return (
      <>
        {forma}
        <TextoDeForma t={t} b={b} {...(edit ? { edit } : {})} />
      </>
    );
  }
  return bloqueDeTexto(t, b.html, { ...estilo, ...estiloTexto(b) }, edit);
}

/** Posición/tamaño de la caja dentro del lienzo 16:9 (mismo estilo en todos los
 *  consumidores), con su giro alrededor del centro si lo lleva (slides/girar.ts). */
function boxPos(b: SlideBox): {
  left: string;
  top: string;
  width: string;
  height: string;
  rotate?: string;
} {
  return {
    left: `${b.x}%`,
    top: `${b.y}%`,
    width: `${b.w}%`,
    height: `${b.h}%`,
    ...estiloGiro(b),
  };
}

/** Style del morph (FLIP) de una caja emparejada: variables --m* (desfase en px
 *  del escenario + escala) que lee el keyframe `sytue-morph`, con el origen en la
 *  esquina superior izquierda para alinear la escala con left/top. */
function morphVars(from: SlideBox, to: SlideBox, sh: number): CSSProperties {
  const d = morphDelta(from, to);
  return {
    transformOrigin: '0 0',
    ['--mdx' as string]: `${(d.dxPct / 100) * STAGE_W}px`,
    ['--mdy' as string]: `${(d.dyPct / 100) * sh}px`,
    ['--msx' as string]: `${d.sx}`,
    ['--msy' as string]: `${d.sy}`,
  };
}

/* ---------- Conectores (fase Slides-Conectores) ----------
 * Capa SVG que se pinta SOBRE las cajas (escenario, miniaturas y presentación).
 * La geometría se calcula al pintar desde la posición ACTUAL de las cajas
 * ancladas (connectorRoute), así el conector se recalcula solo al moverlas. El
 * svg tiene pointer-events:none (deja pasar el clic a las cajas de debajo); solo
 * en modo edición los trazos «hit» invisibles y los tiradores de punto libre
 * capturan el puntero. Rects por id en un mapa: O(conectores + cajas), sin O(n²). */
const PUNTA_CONECTOR = 9;

function ConnectorLayer({
  connectors,
  boxes,
  sh,
  selId = null,
  onSelect,
  onHandleDown,
  onHandleMove,
  onHandleUp,
}: {
  connectors: SlideConnector[];
  boxes: SlideBox[];
  sh: number;
  selId?: string | null;
  onSelect?: (e: PointerEvent, id: string) => void;
  onHandleDown?: (e: PointerEvent, id: string, which: 'from' | 'to') => void;
  onHandleMove?: (e: PointerEvent) => void;
  onHandleUp?: () => void;
}): JSX.Element | null {
  if (connectors.length === 0) return null;
  const interactive = onSelect !== undefined;
  const rectById = new Map<string, CRect>();
  for (const b of boxes)
    rectById.set(b.id, {
      x: (b.x / 100) * STAGE_W,
      y: (b.y / 100) * sh,
      w: (b.w / 100) * STAGE_W,
      h: (b.h / 100) * sh,
    });
  const endGeom = (end: ConnectorEnd): ConnEnd | null => {
    if (end.boxId !== undefined) {
      const rect = rectById.get(end.boxId);
      return rect ? { rect, anchor: end.anchor ?? 'auto' } : null;
    }
    return { point: { x: ((end.x ?? 0) / 100) * STAGE_W, y: ((end.y ?? 0) / 100) * sh } };
  };
  return (
    <svg
      class="absolute inset-0 overflow-visible"
      width={STAGE_W}
      height={sh}
      viewBox={`0 0 ${STAGE_W} ${sh}`}
      fill="none"
      style={{ pointerEvents: 'none' }}
      aria-hidden="true"
    >
      {connectors.map((c) => {
        const from = endGeom(c.from);
        const to = endGeom(c.to);
        if (!from || !to) return null; // ancla perdida (caja borrada): no se pinta
        const route = connectorRoute(from, to, c.kind);
        const stroke = c.stroke ?? 'currentColor';
        const grosor = grosorDe(c.strokeWidth, 2);
        const punta = PUNTA_CONECTOR * Math.max(1, grosor / 2);
        const sel = interactive && selId === c.id;
        return (
          <g key={c.id}>
            {sel && (
              <path
                d={route.d}
                stroke={ACCENT}
                stroke-opacity={0.3}
                stroke-width={grosor + 5}
                stroke-linecap="round"
                stroke-linejoin="round"
              />
            )}
            <path
              d={route.d}
              stroke={stroke}
              stroke-width={grosor}
              stroke-dasharray={rayasDe(c.dash, grosor)}
              stroke-linecap={c.dash ? 'butt' : 'round'}
              stroke-linejoin="round"
            />
            {c.startArrow && (
              <path
                d={arrowHead(route.start.x, route.start.y, route.start.angle, punta)}
                stroke={stroke}
                stroke-width={grosor}
                stroke-linecap="round"
                stroke-linejoin="round"
              />
            )}
            {c.endArrow && (
              <path
                d={arrowHead(route.end.x, route.end.y, route.end.angle, punta)}
                stroke={stroke}
                stroke-width={grosor}
                stroke-linecap="round"
                stroke-linejoin="round"
              />
            )}
            {interactive && (
              // Trazo ancho invisible: agranda el área de clic para seleccionar.
              <path
                d={route.d}
                stroke="transparent"
                stroke-width={Math.max(14, grosor)}
                style={{ pointerEvents: 'stroke', cursor: 'pointer' }}
                onPointerDown={(e) => onSelect?.(e, c.id)}
              />
            )}
            {sel &&
              onHandleDown &&
              (
                [
                  ['from', c.from, route.start],
                  ['to', c.to, route.end],
                ] as const
              ).map(([which, end, pt]) =>
                end.boxId === undefined ? (
                  <circle
                    key={which}
                    cx={pt.x}
                    cy={pt.y}
                    r={6}
                    fill="white"
                    stroke={ACCENT}
                    stroke-width={2}
                    style={{ pointerEvents: 'all', cursor: 'move' }}
                    onPointerDown={(e) => onHandleDown(e, c.id, which)}
                    onPointerMove={onHandleMove}
                    onPointerUp={onHandleUp}
                    onPointerCancel={onHandleUp}
                  />
                ) : null,
              )}
          </g>
        );
      })}
    </svg>
  );
}

/* ---------- Vista del moderador (2.ª ventana) ----------
 * window.open gobernada por la ventana principal (mismo estado React → siempre
 * sincronizadas, sin BroadcastChannel): diapositiva ACTUAL + SIGUIENTE,
 * cronómetro + reloj y notas. El cromo usa estilos en línea (robusto aunque el
 * copiado de hojas falle); el CONTENIDO de las cajas reutiliza renderBox(t, ) y las
 * hojas copiadas (BOX_CSS, Tailwind, tokens --sytue-* y --editor-*). */

/** Prepara el documento de la 2.ª ventana: título, tema, reset y COPIA de todas
 *  las hojas de estilo del documento origen para que renderBox(t, ) se pinte igual. */
function setupPresenterWindow(w: Window, t: DocsT): void {
  const d = w.document;
  d.title = t('slides.presenter.title');
  const theme = document.documentElement.getAttribute('data-theme');
  if (theme) d.documentElement.setAttribute('data-theme', theme);
  // El idioma de la ventana es el de la sesión, no un «es» fijo: de él dependen
  // el corrector, la lectura del lector de pantalla y el formato del reloj.
  d.documentElement.setAttribute('lang', document.documentElement.lang || 'en');
  const reset = d.createElement('style');
  reset.textContent = 'html,body{margin:0;padding:0;height:100%}*{box-sizing:border-box}';
  d.head.appendChild(reset);
  document.querySelectorAll('style, link[rel="stylesheet"]').forEach((node) => {
    d.head.appendChild(node.cloneNode(true));
  });
  d.body.className = 'sytue-editor'; // resuelve --editor-* dentro de la ventana
}

/** Miniatura grande (16:9) de una diapositiva para el moderador: mismo render
 *  estático que el escenario, escalado a `w` px, con el fondo/tinta del tema. */
function PresenterSlide({
  model,
  slide,
  step,
  w,
  index,
  lisa = false,
}: {
  model: SlidesModel;
  slide: Slide;
  step: number;
  w: number;
  /** Sin el marco de miniatura: es la que sale, a tamaño real, durante una transición. */
  lisa?: boolean;
  /** Índice 0-based de la diapositiva (resuelve los campos {n}/{total} del patrón). */
  index: number;
}): JSX.Element {
  const t = useT();
  const vis = slideVisuals(model, slide);
  const sh = stageHeight(model.size);
  const h = (w * sh) / STAGE_W;
  // Estado ESTÁTICO en el paso `step` (presencia por entrada/salida; sin animar).
  const byBox = planByBox(slidePlan(slide));
  return (
    <div
      style={{
        ...visualsStyle(vis),
        position: 'relative',
        width: `${w}px`,
        height: `${h}px`,
        overflow: 'hidden',
        ...(lisa ? {} : { borderRadius: '4px', boxShadow: 'var(--editor-page-shadow)' }),
      }}
    >
      <div
        style={{
          position: 'absolute',
          left: 0,
          top: 0,
          width: `${STAGE_W}px`,
          height: `${sh}px`,
          transformOrigin: 'top left',
          transform: `scale(${w / STAGE_W})`,
          color: vis.ink,
        }}
      >
        <TintaDiapo.Provider value={vis.ink}>
          {/* Patrón (slide master) detrás, siempre visible, con las formas del diseño. */}
          {masterBoxesFor(model, index).map((b) => (
            <div key={`m-${b.id}`} class="absolute" style={boxPos(b)}>
              {renderBox(t, b, sh)}
            </div>
          ))}
          <ConnectorLayer connectors={layoutConnectorsFor(model, index)} boxes={[]} sh={sh} />
          {slide.boxes
            .filter((b) => boxPresentAtStep(byBox.get(b.id) ?? [], step))
            .map((b) => (
              <div key={b.id} class="absolute" style={boxPos(b)}>
                {renderBox(t, b, sh)}
              </div>
            ))}
          <ConnectorLayer connectors={slide.connectors ?? []} boxes={slide.boxes} sh={sh} />
        </TintaDiapo.Provider>
      </div>
    </div>
  );
}

/** Tamaños de letra de las notas en la vista del moderador (sus A− y A+, como en
 *  PowerPoint o Keynote): la escala de tokens de `text-sm` a `text-2xl`. `md` es el de
 *  siempre, el que había antes de poder cambiarlo. */
export const NOTES_SIZES = ['sm', 'base', 'md', 'lg', 'xl', '2xl'] as const;
export type NotesSize = (typeof NOTES_SIZES)[number];
const NOTES_SIZE_DEFAULT: NotesSize = 'md';
/* Por persona y no por presentación: es cuestión de la vista de quien presenta (y de su
   pantalla), no del documento. La app nativa guarda el mismo valor con la misma clave. */
const NOTES_SIZE_KEY = 'sytue.slides.notesSize';

const isNotesSize = (v: unknown): v is NotesSize =>
  typeof v === 'string' && (NOTES_SIZES as readonly string[]).includes(v);

/** El tamaño guardado, o `md` si no hay, si es basura o si no hay almacenamiento. */
export function readNotesSize(): NotesSize {
  try {
    const v = localStorage.getItem(NOTES_SIZE_KEY);
    return isNotesSize(v) ? v : NOTES_SIZE_DEFAULT;
  } catch {
    return NOTES_SIZE_DEFAULT; // ventana privada o almacenamiento bloqueado
  }
}

/** Lo recuerda para la próxima vez; el de siempre no se guarda (se borra). */
export function saveNotesSize(s: NotesSize): void {
  try {
    if (s === NOTES_SIZE_DEFAULT) localStorage.removeItem(NOTES_SIZE_KEY);
    else localStorage.setItem(NOTES_SIZE_KEY, s);
  } catch {
    // sin almacenamiento el tamaño dura lo que la presentación
  }
}

/** Un escalón más grande (`d > 0`) o más pequeño, con topes en los extremos. */
export function stepNotesSize(s: NotesSize, d: number): NotesSize {
  const i = NOTES_SIZES.indexOf(s) + Math.sign(d);
  return NOTES_SIZES[Math.min(Math.max(i, 0), NOTES_SIZES.length - 1)]!;
}

/** Contenido de la ventana del moderador (sin hooks: props puros → la principal
 *  la repinta con render() en cada cambio). */
export function PresenterView(props: {
  model: SlidesModel;
  cur: number;
  step: number;
  elapsedMs: number;
  /** El cronómetro está en pausa, y quien lo pausa o lo reanuda. */
  paused: boolean;
  onPause: () => void;
  clock: string;
  winW: number;
  /** Tamaño de letra de las notas y su cambio (A−: −1, A+: +1). */
  notesSize: NotesSize;
  onNotesSize: (d: number) => void;
  onPrev: () => void;
  onNext: () => void;
  onReset: () => void;
  onEnd: () => void;
  /** La cuadrícula de diapositivas, si está abierta: sale aquí y no en la pantalla. */
  grid?: JSX.Element | null;
}): JSX.Element {
  const t = useT();
  const last = props.model.slides.length - 1;
  const slide = props.model.slides[props.cur] ?? { id: '', boxes: [] };
  // La que vendrá al avanzar: una oculta no sale en la pantalla, así que tampoco aquí.
  const nextIdx = nextShown(hiddenMask(props.model.slides), props.cur, 1);
  const next = nextIdx !== null && nextIdx <= last ? props.model.slides[nextIdx] : null;
  const previewW = Math.max(220, Math.min(560, Math.floor((props.winW - 72) / 2)));
  const sh = stageHeight(props.model.size);

  const ink = CONTENT_PALETTE[3]; // blanco
  const muted = CONTENT_PALETTE[2]; // gris
  const hair = 'color-mix(in srgb, white 16%, transparent)';
  /* Los tamaños salen de la escala del sistema (`--text-*`) y no de px sueltos: esta
     ventana clona las hojas de estilo de la principal, así que los tokens resuelven igual.
     Antes eran ocho medidas escritas a mano, dos de ellas fuera de la escala. */
  const caption: CSSProperties = {
    fontSize: 'var(--text-2xs)',
    color: muted,
  };
  const btn: CSSProperties = {
    appearance: 'none',
    border: `1px solid ${hair}`,
    background: 'transparent',
    color: ink,
    borderRadius: 'var(--radius-control)',
    padding: '8px 14px',
    fontSize: 'var(--text-base)',
    cursor: 'pointer',
  };
  const btnGhost: CSSProperties = {
    ...btn,
    padding: '4px 10px',
    fontSize: 'var(--text-xs)',
    color: muted,
  };
  const colStyle: CSSProperties = {
    display: 'flex',
    flexDirection: 'column',
    gap: '8px',
    alignItems: 'flex-start',
  };

  return (
    <div
      style={{
        position: 'fixed',
        inset: 0,
        display: 'flex',
        flexDirection: 'column',
        background: CONTENT_PALETTE[0],
        color: ink,
        fontFamily: 'var(--font-sans, Inter, system-ui, sans-serif)',
      }}
    >
      <header
        style={{
          display: 'flex',
          alignItems: 'center',
          justifyContent: 'space-between',
          gap: '16px',
          padding: '12px 20px',
          borderBottom: `1px solid ${hair}`,
        }}
      >
        <div style={{ display: 'flex', alignItems: 'baseline', gap: '14px' }}>
          <span
            style={{
              fontSize: 'var(--text-2xl)',
              fontWeight: 700,
              fontVariantNumeric: 'tabular-nums',
              letterSpacing: '0.02em',
            }}
          >
            {fmtElapsed(props.elapsedMs)}
          </span>
          <button
            type="button"
            style={btnGhost}
            aria-pressed={props.paused}
            onClick={props.onPause}
          >
            {t(props.paused ? 'slides.presenter.resume' : 'slides.presenter.pause')}
          </button>
          <button type="button" style={btnGhost} onClick={props.onReset}>
            {t('slides.presenter.reset')}
          </button>
          <span style={{ fontSize: 'var(--text-base)', color: muted }}>{props.clock}</span>
        </div>
        <span style={{ fontSize: 'var(--text-base)', color: muted }}>
          {t('slides.aria.slideOf', { n: props.cur + 1, total: last + 1 })}
        </span>
      </header>

      <main
        style={{
          display: 'flex',
          gap: '24px',
          flex: '1 1 auto',
          minHeight: 0,
          padding: '18px 20px',
          alignItems: 'flex-start',
          justifyContent: 'center',
        }}
      >
        <section style={colStyle}>
          <span style={caption}>{t('slides.presenter.current')}</span>
          <PresenterSlide
            model={props.model}
            slide={slide}
            step={props.step}
            w={previewW}
            index={props.cur}
          />
        </section>
        <section style={colStyle}>
          <span style={caption}>{t('nav.nextItem')}</span>
          {next ? (
            <PresenterSlide
              model={props.model}
              slide={next}
              step={0}
              w={previewW}
              index={nextIdx ?? props.cur}
            />
          ) : (
            <div
              style={{
                display: 'grid',
                placeItems: 'center',
                width: `${previewW}px`,
                height: `${(previewW * sh) / STAGE_W}px`,
                borderRadius: '4px',
                border: `1px dashed ${hair}`,
                color: muted,
                fontSize: 'var(--text-base)',
              }}
            >
              {t('slides.presenter.endOfDeck')}
            </div>
          )}
        </section>
      </main>

      <section
        style={{
          flex: '0 0 26%',
          minHeight: '92px',
          display: 'flex',
          flexDirection: 'column',
          padding: '12px 20px',
          borderTop: `1px solid ${hair}`,
        }}
      >
        {/* El rótulo y los A−/A+ en una fila fija; solo el texto se desplaza debajo, así
            que con unas notas largas los botones siguen a mano. */}
        <div
          style={{
            display: 'flex',
            alignItems: 'center',
            justifyContent: 'space-between',
            gap: '8px',
          }}
        >
          <span style={caption}>{t('slides.notes')}</span>
          <div style={{ display: 'flex', gap: '6px' }}>
            {(
              [
                [-1, 'A−', 'slides.presenter.notesSmaller'],
                [1, 'A+', 'slides.presenter.notesLarger'],
              ] as const
            ).map(([d, glyph, key]) => {
              const tope = stepNotesSize(props.notesSize, d) === props.notesSize;
              return (
                <button
                  key={key}
                  type="button"
                  style={{
                    ...btnGhost,
                    opacity: tope ? 0.4 : 1,
                    cursor: tope ? 'default' : 'pointer',
                  }}
                  aria-label={t(key)}
                  title={t(key)}
                  disabled={tope}
                  onClick={() => props.onNotesSize(d)}
                >
                  {glyph}
                </button>
              );
            })}
          </div>
        </div>
        {/* `key`: al cambiar de diapositiva sus notas se leen desde arriba, no desde donde
            se dejaron las de la anterior. */}
        <div
          key={props.cur}
          data-presenter-notes
          style={{ flex: '1 1 auto', minHeight: '0px', overflow: 'auto', marginTop: '6px' }}
        >
          {slide.notes && slide.notes.trim() !== '' ? (
            <p
              data-notes-size={props.notesSize}
              style={{
                whiteSpace: 'pre-wrap',
                lineHeight: 1.5,
                fontSize: `var(--text-${props.notesSize})`,
                margin: 0,
              }}
            >
              {slide.notes}
            </p>
          ) : (
            <p style={{ color: muted, margin: 0, fontSize: 'var(--text-base)' }}>
              {t('slides.presenter.noNotes')}
            </p>
          )}
        </div>
      </section>

      <footer
        style={{
          display: 'flex',
          alignItems: 'center',
          justifyContent: 'space-between',
          gap: '12px',
          padding: '10px 20px',
          borderTop: `1px solid ${hair}`,
        }}
      >
        <div style={{ display: 'flex', gap: '8px' }}>
          <button type="button" style={btn} onClick={props.onPrev}>
            ← {t('nav.previous')}
          </button>
          <button type="button" style={btn} onClick={props.onNext}>
            {t('nav.nextItem')} →
          </button>
        </div>
        <span style={{ fontSize: 'var(--text-xs)', color: muted }}>{t('slides.present.hint')}</span>
        <button type="button" style={btnGhost} onClick={props.onEnd}>
          {t('slides.presenter.end')}
        </button>
      </footer>
      {props.grid}
    </div>
  );
}

/* ---------- Modo presentación (fase Slides-Presentación) ----------
 * Overlay fijo a viewport completo (ese ES el fallback) sobre el que se
 * intenta la Fullscreen API; UNA diapositiva escalada al viewport conservando
 * el 16:9 y pintada con el MISMO renderBox(t, ) estático que las miniaturas.
 * Foco atrapado: Tab CICLA por los controles del visor (y por el reproductor de
 * un medio) sin salirse al documento de detrás; en fullscreen, el Esc nativo del
 * navegador sale vía fullscreenchange. Los controles a la vista (anterior /
 * siguiente / notas / salir) no son un adorno: en una pantalla táctil no hay Esc
 * ni flechas, y sin ellos de aquí no se salía. */

/** Todas las diapositivas que se enseñan (las ocultas no), para saltar a una mientras se
 *  presenta. Las flechas van de miniatura en miniatura, Intro la abre y Escape la cierra.
 *  `raiz` es donde vive: el visor, o la ventana del moderador. */
function CuadriculaPresentando({
  model,
  cur,
  raiz,
  onPick,
  onClose,
}: {
  model: SlidesModel;
  cur: number;
  raiz: HTMLElement;
  onPick: (i: number) => void;
  onClose: () => void;
}): JSX.Element {
  const t = useT();
  const ref = useRef<HTMLDivElement>(null);
  const ocultas = hiddenMask(model.slides);
  const vistas = model.slides.flatMap((s, i) => (ocultas[i] ? [] : [{ s, i }]));
  // Caben de dos (en un teléfono) a cinco por fila.
  const hueco = 16;
  const ancho = raiz.clientWidth || 960;
  const cols = clamp(Math.floor(ancho / 240), 2, 5);
  const w = Math.floor((Math.min(ancho, 1400) - 2 * hueco - (cols - 1) * hueco) / cols);
  useEffect(() => {
    const el = ref.current;
    const activa = el?.querySelector<HTMLElement>('[aria-current="true"]');
    (activa ?? el?.querySelector<HTMLElement>('button'))?.focus();
    // Al cerrarse, el teclado vuelve al visor: si no, las flechas dejarían de pasar.
    return () => raiz.querySelector<HTMLElement>('[role="dialog"][tabindex="-1"]')?.focus();
  }, [raiz]);
  const mover = (e: KeyboardEvent): void => {
    const d = { ArrowRight: 1, ArrowLeft: -1, ArrowDown: cols, ArrowUp: -cols }[e.key];
    const botones = Array.from(ref.current?.querySelectorAll<HTMLElement>('button') ?? []);
    const de = botones.indexOf(e.target as HTMLElement);
    const a = d !== undefined ? de + d : e.key === 'Home' ? 0 : e.key === 'End' ? -1 : null;
    if (a === null || de < 0) return;
    e.preventDefault();
    e.stopPropagation();
    (e.key === 'End' ? botones[botones.length - 1] : botones[a])?.focus();
  };
  return (
    // El clic en el hueco cierra; el teclado lo hace con Escape (en el visor).
    // eslint-disable-next-line jsx-a11y/click-events-have-key-events, jsx-a11y/no-noninteractive-element-interactions
    <div
      ref={ref}
      role="group"
      aria-label={t('slides.present.grid')}
      class="fixed inset-0 overflow-auto"
      style={{
        background: INK,
        padding: `max(${hueco}px, var(--sytue-safe-top, 0px)) ${hueco}px max(4.5rem, var(--sytue-safe-bottom, 0px))`,
      }}
      onKeyDown={mover}
      onClick={(e) => {
        e.stopPropagation();
        onClose();
      }}
    >
      <div
        class="mx-auto grid justify-center"
        style={{ gridTemplateColumns: `repeat(${cols}, ${w}px)`, gap: `${hueco}px` }}
      >
        {vistas.map(({ s, i }) => (
          <button
            key={i} // una presentación personalizada puede repetir diapositiva
            type="button"
            aria-label={t('slides.link.goTo', { n: i + 1 })}
            aria-current={i === cur}
            class={`flex flex-col items-center gap-1 rounded-sm p-0 ${FOCUS_RING}`}
            style={{
              color: 'white',
              outline: i === cur ? `3px solid ${ACCENT}` : undefined,
              outlineOffset: '2px',
            }}
            onClick={(e) => {
              e.stopPropagation();
              onPick(i);
            }}
          >
            {/* Con todas sus animaciones hechas: es la diapositiva entera. */}
            <PresenterSlide
              model={model}
              slide={s}
              step={Number.MAX_SAFE_INTEGER}
              w={w}
              index={i}
            />
            <span class="text-xs tabular-nums">{i + 1}</span>
          </button>
        ))}
      </div>
    </div>
  );
}

/** Botón del cromo del visor: 44 px de zona de toque (la medida mínima de un
 *  dedo) y hairline claro sobre el fondo oscuro del overlay. Frena la
 *  propagación porque un clic en el visor avanza de diapositiva: pulsar
 *  «anterior» y saltar dos no es lo que nadie espera. */
function PresentButton({
  icon,
  label,
  pressed,
  disabled,
  onPress,
}: {
  icon: EditorIconName;
  label: string;
  pressed?: boolean;
  disabled?: boolean;
  onPress: () => void;
}): JSX.Element {
  return (
    <button
      type="button"
      class={`rounded-control inline-flex h-11 w-11 items-center justify-center disabled:opacity-30 ${FOCUS_RING}`}
      style={{
        border: '1px solid color-mix(in srgb, white 22%, transparent)',
        background: pressed
          ? 'color-mix(in srgb, white 24%, transparent)'
          : 'color-mix(in srgb, black 45%, transparent)',
        color: 'white',
      }}
      aria-label={label}
      title={label}
      aria-pressed={pressed}
      disabled={disabled}
      onClick={(e) => {
        e.stopPropagation();
        onPress();
      }}
    >
      <EditorIcon name={icon} size="md" />
    </button>
  );
}

/** Lo que hace el editor con lo que se graba al presentar. */
interface Narrar {
  /** ¿Está la diapositiva protegida para quien graba? */
  bloqueada: (slideId: string) => boolean;
  guardar: (slideId: string, t: Toma) => void;
  borrar: (slideId: string) => void;
}

function Presentation(props: {
  model: SlidesModel;
  start: number;
  /** Abrir la vista del moderador (2.ª ventana) al entrar. */
  presenter?: boolean;
  onExit: () => void;
  /** Avisa de la diapositiva en la que va (0-based) al entrar y en cada cambio. */
  onSlide?: (index: number) => void;
  /** Es un ensayo: se cronometra cada diapositiva y, al salir, se entregan los ms de cada
   *  una (por id). Mientras se ensaya nada avanza solo. */
  onRehearsed?: (ms: Readonly<Record<string, number>>) => void;
  /** El documento, de donde sale la voz de cada diapositiva. */
  docId: string;
  /** Se está grabando la narración: lo que se hace con cada toma. Mientras, nada avanza solo. */
  narrar?: Narrar;
}): JSX.Element {
  const t = useT();
  const { notify } = useToast();
  const rootRef = useRef<HTMLDivElement>(null);
  const [idx, setIdx] = useState(props.start);
  /** Paso de animación DENTRO de la diapositiva (0 = solo el contenido estático). */
  const [step, setStep] = useState(0);
  const [size, setSize] = useState(() => ({ w: window.innerWidth, h: window.innerHeight }));
  /** Notas del ponente sobre el propio overlay (fallback de una sola pantalla):
   *  se alternan con la tecla N y arrancan ocultas. Con la VISTA DEL MODERADOR
   *  abierta (2.ª ventana) las notas van allí; esta capa sigue disponible. */
  const [showNotes, setShowNotes] = useState(false);
  /** Vista del moderador: 2.ª ventana (window.open) con la diapositiva actual y
   *  la SIGUIENTE, notas y cronómetro, gobernada por ESTA ventana (mismo estado,
   *  sin BroadcastChannel). Se abre/cierra con P o al entrar por «Moderador». */
  const [presenterOn, setPresenterOn] = useState(props.presenter ?? false);
  // Tamaño de las notas del moderador: vive aquí y no en su ventana, que es otra raíz
  // de Preact repintada a cada tic y no conserva estado propio.
  const [notesSize, setNotesSize] = useState<NotesSize>(readNotesSize);
  const changeNotesSize = useCallback((d: number) => {
    setNotesSize((s) => {
      const n = stepNotesSize(s, d);
      saveNotesSize(n);
      return n;
    });
  }, []);
  /** Pantalla negra (B o «.») o blanca (W o «,»): tapa la diapositiva para que el
   *  público mire a quien habla; cualquier tecla o un clic la devuelven. */
  const [blank, setBlank] = useState<'black' | 'white' | null>(null);
  /** La lista de teclas («?» o H), en el diálogo de atajos de la suite. */
  const [help, setHelp] = useState(false);
  /** El visor ya montado, donde se abre la lista: a pantalla completa, un diálogo en
   *  `body` no se vería. Estado y no el ref, porque se lee al pintar. */
  const [rootEl, setRootEl] = useState<HTMLDivElement | null>(null);
  /** Cifras de «número + Intro» a medio teclear. No se pintan: un ref basta. */
  const digitsRef = useRef('');
  const presenterWinRef = useRef<Window | null>(null);
  /** Cronómetro del moderador: origen (ms) y «ahora» que refresca cada segundo. El
   *  reloj se lee una vez al montar (inicializador perezoso), no en cada render. */
  const [montadoEn] = useState(Date.now);
  const [crono, setCrono] = useState<Cronometro>(() => ({ inicio: montadoEn, pausa: null }));
  const [now, setNow] = useState(montadoEn);
  /** Puntero láser (L): un punto rojo que sigue al ratón, sin el cursor. `laserEn` es
   *  dónde está, en px del visor; null mientras no se ha movido. */
  const [laser, setLaser] = useState(false);
  const [laserEn, setLaserEn] = useState<{ x: number; y: number } | null>(null);
  /** Todas las diapositivas a la vista (G), para saltar a una. */
  const [grid, setGrid] = useState(false);
  /** Lápiz (D): se dibuja sobre la diapositiva y el clic deja de avanzar. */
  const [pen, setPen] = useState(false);
  /** Lo dibujado en cada diapositiva, por su id. Es de la sesión: no se guarda. */
  const [ink, setInk] = useState<Readonly<Record<string, readonly TrazoLapiz[]>>>({});
  const drawingRef = useRef(false);
  /** Cuándo se abrió un enlace web: abrir otra pestaña saca al navegador de la pantalla
   *  completa, y eso no puede dar por terminada la presentación. */
  const linkAtRef = useRef(-Infinity);
  /** La rueda: lo girado desde el último paso y cuándo se pasó (presentar.ts). */
  const ruedaRef = useRef({ resto: 0, ultimo: -Infinity });
  /** Avance automático en bucle, en segundos (0, a mano): lo de este dispositivo. */
  const [avance] = useState(leerAvance);
  /** Sentido del último salto: «deslizar»/entrada de caja entran por ese lado y
   *  las animaciones solo se REPRODUCEN al avanzar (dir 1), no al retroceder. */
  const [dir, setDir] = useState<1 | -1>(1);
  /** Diapositiva de la que venimos (para el morph: interpola desde sus cajas). */
  const [prevIdx, setPrevIdx] = useState(props.start);
  /** El último cambio de diapositiva —la que sale (ninguna al abrir), en qué paso estaba y el
   *  sentido— y el último que ya acabó su transición: mientras no coinciden, la que sale se
   *  sigue dibujando. */
  const [cambio, setCambio] = useState<{ sale: number | null; paso: number; dir: 1 | -1 }>({
    sale: null,
    paso: 0,
    dir: 1,
  });
  const [acabado, setAcabado] = useState<typeof cambio | null>(null);
  const [quieto] = useState(menosMovimiento);
  const entraRef = useRef<HTMLDivElement>(null);
  const saleRef = useRef<HTMLDivElement>(null);
  const onSlideRef = useUltimo(props.onSlide);

  const last = props.model.slides.length - 1;
  const cur = clamp(idx, 0, last); // el modelo puede menguar en caliente (colab)
  useEffect(() => {
    onSlideRef.current?.(cur);
  }, [cur, onSlideRef]);
  const slide: Slide = props.model.slides[cur] ?? { id: '', boxes: [] };
  const steps = animStepCount(slide);
  const curStep = clamp(step, 0, steps);
  /* Ensayo: al cambiar de diapositiva se anota lo que se ha estado en la anterior. El
   * tictac de abajo solo repinta el contador. */
  const rehearsing = props.onRehearsed !== undefined;
  const clave = rehearsing ? claveDeEnsayo(props.model.slides, cur) : '';
  const [ensayo, setEnsayo] = useState<Ensayo>(() => ({ id: clave, desde: montadoEn, ms: {} }));
  useEffect(() => {
    if (rehearsing) setEnsayo((e) => (e.id === clave ? e : pasarEnsayo(e, clave, Date.now())));
  }, [rehearsing, clave]);
  const [tic, setTic] = useState(montadoEn);
  useEffect(() => {
    if (!rehearsing) return;
    const iv = window.setInterval(() => setTic(Date.now()), 500);
    return () => window.clearInterval(iv);
  }, [rehearsing]);
  /** Salir, por donde sea: un ensayo entrega antes sus tiempos. */
  const salir = (): void => {
    props.onRehearsed?.(pasarEnsayo(ensayo, ensayo.id, Date.now()).ms);
    props.onExit();
  };
  const onExitRef = useUltimo(salir);
  // El gesto de volver cierra lo último que se abrió: la cuadrícula o la presentación.
  useMobileBack(true, () => (grid ? setGrid(false) : salir()));
  /** Alto efectivo del escenario (proporción del modelo); `size` es el viewport. */
  const sh = stageHeight(props.model.size);
  const scale = Math.max(0.05, Math.min(size.w / STAGE_W, size.h / sh));

  /* Transiciones que enseñan la diapositiva que sale. Las demás son animaciones de CSS. */
  const { transition, transitionMs } = slide;
  const medida = useUltimo({ ancho: STAGE_W * scale, alto: sh * scale });
  useLayoutEffect(() => {
    const efecto = quieto
      ? undefined
      : efectoDe(
          {
            ...(transition ? { transition } : {}),
            ...(transitionMs === undefined ? {} : { transitionMs }),
          },
          cambio.dir,
        );
    const fin = (): void => setAcabado(cambio);
    if (!efecto || !entraRef.current) return fin();
    const capas = { entra: entraRef.current, sale: saleRef.current };
    return correrEfecto(efecto, capas, () => medida.current, fin, frenar);
  }, [cambio, transition, transitionMs, quieto, medida]);
  const sale =
    cambio !== acabado && !quieto && efectoDe(slide, cambio.dir) && cambio.sale !== null
      ? props.model.slides[cambio.sale]
      : undefined;

  /** Fija diapositiva+paso con topes (el paso se recorta a los de su destino). */
  const go = (nextSlide: number, nextStep: number, dir: 1 | -1): void => {
    const t = clamp(nextSlide, 0, last);
    if (t !== cur) {
      setPrevIdx(cur); // de dónde venimos (morph)
      setCambio({ sale: cur, paso: curStep, dir });
    }
    drawingRef.current = false; // un trazo a medias no sigue en la diapositiva siguiente
    setDir(dir);
    setIdx(t);
    setStep(clamp(nextStep, 0, animStepCount(props.model.slides[t] ?? { id: '', boxes: [] })));
  };

  /** Avanza/retrocede un paso (revelando/ocultando animaciones y saltando de
   *  diapositiva cuando se agotan), respetando el orden de aparición. */
  const advance = (dir: 1 | -1): void => {
    const n = presentAdvance(props.model.slides, cur, curStep, dir);
    go(n.slide, n.step, dir);
  };
  /** ¿Lleva a algún sitio avanzar/retroceder? Con ocultas al final (o al principio) el
   *  tope no es la última diapositiva, sino la última que se enseña. */
  const canMove = (dir: 1 | -1): boolean => {
    const n = presentAdvance(props.model.slides, cur, curStep, dir);
    return n.slide !== cur || n.step !== curStep;
  };

  const togglePen = (): void => {
    setPen((v) => !v);
    setLaser(false); // un puntero cada vez
  };
  /** Borra lo dibujado en la diapositiva que se ve. */
  const eraseInk = (): void => {
    setInk((m) => {
      const { [slide.id]: _borrado, ...resto } = m;
      return resto;
    });
  };
  /** El puntero en px del escenario, para el trazo. */
  const penPoint = (e: PointerEvent): { x: number; y: number } => {
    const r = (e.currentTarget as Element).getBoundingClientRect();
    return { x: (e.clientX - r.left) / scale, y: (e.clientY - r.top) / scale };
  };

  const onKeyDown = (e: KeyboardEvent): void => {
    // Con el foco dentro de un reproductor, las teclas son SUYAS (espacio = pausa,
    // flechas = avanzar el medio); si no, usar el vídeo con teclado pasaba de
    // diapositiva a la vez. Escape sigue saliendo desde cualquier sitio.
    const tag = (e.target as HTMLElement | null)?.tagName;
    if ((tag === 'VIDEO' || tag === 'AUDIO') && e.key !== 'Escape') return;
    // Intro y Espacio sobre un botón del visor (o del moderador) lo pulsan a él: desde
    // que Intro avanza, si no, pulsar «Salir» con el teclado pasaba de diapositiva.
    // Un enlace del contenido, igual: Intro lo abre y no avanza.
    // Con un número a medias y la cuadrícula abierta, Intro es del número: el foco está en una
    // miniatura, no en un botón que se haya elegido.
    const alNumero = grid && digitsRef.current !== '' && e.key === 'Enter';
    if (tag === 'BUTTON' && blank === null && !alNumero && (e.key === 'Enter' || e.key === ' '))
      return;
    if (tag === 'A' && blank === null && e.key === 'Enter') return;
    // Con la lista de teclas abierta, el teclado es del diálogo (Escape, Tab y su
    // botón). Desde la ventana del moderador no se llega a él: allí cualquier tecla
    // lo cierra, o quien presenta con dos pantallas no podría quitarlo de la otra.
    if (help) {
      const target = e.target as Node | null;
      if (target?.ownerDocument && target.ownerDocument !== document) {
        e.preventDefault();
        setHelp(false);
      }
      return;
    }
    // Trap de Tab: mientras se presenta, tabular no debe llevar a la página de detrás.
    // El visor es `aria-modal`, así que prometerlo y no cumplirlo deja a quien navega con
    // teclado paseando por controles que no puede ver. Mismo selector que el `Modal` del
    // design system, para que «enfocable» signifique lo mismo en los dos sitios.
    if (e.key === 'Tab' && blank === null) {
      const raiz = rootRef.current;
      const nodos = raiz ? Array.from(raiz.querySelectorAll<HTMLElement>(FOCUSABLE)) : [];
      // Sin nada enfocable dentro, Tab no lleva a ninguna parte: se queda en el visor.
      if (nodos.length === 0) {
        e.preventDefault();
        return;
      }
      const primero = nodos[0]!;
      const ultimo = nodos[nodos.length - 1]!;
      if (e.shiftKey && document.activeElement === primero) {
        e.preventDefault();
        ultimo.focus();
      } else if (!e.shiftKey && document.activeElement === ultimo) {
        e.preventDefault();
        primero.focus();
      }
      return;
    }
    // Con Ctrl, Alt o Cmd la tecla es de otro (copiar, cambiar de pestaña…): ni pasa de
    // diapositiva ni enciende la pantalla.
    if (e.ctrlKey || e.metaKey || e.altKey) return;
    const { cmd, digits } = presentCommand(e.key, {
      idx: cur,
      last,
      digits: digitsRef.current,
      blanked: blank !== null,
      hidden: hiddenMask(props.model.slides),
    });
    // Con la cuadrícula abierta las flechas van de miniatura en miniatura (las lleva ella) y
    // no pasan de diapositiva; Escape la cierra y no termina la presentación. Un número con
    // Intro, y las demás teclas, siguen valiendo.
    if (grid && blank === null) {
      if (cmd?.kind === 'exit') {
        e.preventDefault();
        setGrid(false);
        return;
      }
      if (cmd?.kind === 'advance' || (cmd?.kind === 'go' && digits === digitsRef.current)) return;
    }
    digitsRef.current = digits;
    if (cmd === null) {
      // Una cifra se apunta para «número + Intro»; que no la reciba nadie más.
      if (/^[0-9]$/.test(e.key)) e.preventDefault();
      return;
    }
    e.preventDefault();
    switch (cmd.kind) {
      case 'advance': // granular: revela las animaciones una a una
        advance(cmd.dir);
        break;
      case 'go': // un salto aterriza al inicio de la diapositiva
        go(cmd.to, 0, cmd.to >= cur ? 1 : -1);
        setGrid(false);
        break;
      case 'exit':
        // Con el lápiz en la mano, Escape lo suelta; la siguiente termina.
        if (pen) setPen(false);
        else salir();
        break;
      case 'notes': // alterna las notas del ponente sin navegar
        setShowNotes((v) => !v);
        break;
      case 'presenter': // abre/cierra la vista del moderador (2.ª ventana)
        setPresenterOn((v) => !v);
        break;
      case 'blank':
        setBlank(cmd.color);
        break;
      case 'help':
        setHelp(true);
        break;
      case 'laser':
        setLaser((v) => !v);
        setPen(false);
        break;
      case 'grid':
        setGrid((v) => !v);
        break;
      case 'pen':
        togglePen();
        break;
      case 'erase':
        eraseInk();
        break;
      case 'resume':
        setBlank(null);
        break;
    }
  };

  /* Avance automático (presentar.ts): cada tantos segundos y en bucle, o con el tiempo
   * ensayado de cada diapositiva. Se para ensayando, con la pantalla apagada, con el lápiz
   * o con la lista de teclas o la cuadrícula abiertas, y vuelve a contar desde cero tras
   * cada cambio de posición. No abre nunca un enlace: eso es de quien pulsa. */
  const parado = rehearsing || props.narrar !== undefined || blank !== null || help || grid || pen;
  const goRef = useUltimo(go);
  const { slides } = props.model;
  const [grabando, setGrabando] = useState(false);
  /** Le tocaba pasar sola, pero la voz no había acabado: pasa cuando acabe. */
  const esperaRef = useRef<{ slide: number; step: number } | null>(null);
  const voz = useNarracion({
    docId: props.docId,
    slides,
    cur,
    apagada: rehearsing || grabando,
    aMano: props.narrar !== undefined,
    parada: blank !== null || help || grid,
    alAcabar: () => {
      const n = esperaRef.current;
      esperaRef.current = null;
      if (n) goRef.current(n.slide, n.step, 1);
    },
  });
  const vozRef = useUltimo(voz);
  // Con sus dependencias: si se rearmara en cada pintado, el reloj del moderador —que
  // repinta cada segundo— o el láser no lo dejarían llegar nunca.
  useEffect(() => {
    esperaRef.current = null;
    const n = parado ? null : pasoAutomatico(slides, cur, curStep, avance);
    if (n === null) return;
    /** Lo que falta (ms) para el momento de la voz en que toca; null si no va con ella. */
    const falta = (): number | null => {
      const va = n.en === undefined ? null : vozRef.current.posicion();
      return va === null ? null : n.en! - va;
    };
    let id = 0;
    const esperar = (ms: number): void => {
      id = window.setTimeout(() => {
        // La voz se ha parado o ha tardado en empezar: la animación la espera.
        const queda = falta() ?? 0;
        if (queda > 40) esperar(queda);
        else if (n.slide !== cur && vozRef.current.quedaVoz()) esperaRef.current = n;
        else goRef.current(n.slide, n.step, 1);
      }, ms);
    };
    esperar(Math.max(0, falta() ?? n.ms));
    return () => window.clearTimeout(id);
  }, [parado, slides, cur, curStep, avance, goRef, vozRef]);

  /** La rueda pasa de diapositiva como en PowerPoint: abajo, la siguiente. Una muesca
   *  basta y el panel táctil acumula; tras un paso, 350 ms de calma para no saltar diez. */
  const onWheel = (e: WheelEvent): void => {
    if (help || grid) return; // la rueda es de su lista
    e.preventDefault();
    // La hora del propio evento (monótona, en ms): la calma se mide entre giros.
    const ahora = e.timeStamp;
    const r = ruedaRef.current;
    if (ahora - r.ultimo < 350) return;
    const abajo = e.deltaMode === 1 ? e.deltaY * 40 : e.deltaY;
    const { dir, resto } = pasoDeRueda(r.resto, abajo, 50);
    r.resto = resto;
    if (dir === 0) return;
    r.ultimo = ahora;
    if (blank !== null) setBlank(null);
    else advance(dir);
  };

  useEffect(() => {
    const el = rootRef.current;
    if (!el) return;
    // A dónde vuelve el foco al salir. Sin esto, cerrar con Esc lo dejaba en <body> y
    // quien navega con teclado tenía que recorrer la aplicación entera desde el
    // principio para volver a donde estaba. Mismo patrón que `Modal.tsx`.
    const previo = document.activeElement as HTMLElement | null;
    setRootEl(el);
    el.focus();
    // Fullscreen API sobre el propio overlay; si el navegador la rechaza, el
    // overlay fijo ya cubre el viewport y todo funciona igual.
    void el.requestFullscreen?.().catch(() => undefined);
    // Salir del fullscreen (Esc nativo, F11…) cierra también la presentación.
    const onFsChange = (): void => {
      if (!document.fullscreenElement && performance.now() - linkAtRef.current > 2000)
        onExitRef.current();
    };
    // Se mide el contenido del overlay: excluye el padding de las zonas seguras
    // y sigue el viewport visible, también al entrar/salir de pantalla completa.
    const ro = new ResizeObserver(([entrada]) => {
      if (entrada) setSize({ w: entrada.contentRect.width, h: entrada.contentRect.height });
    });
    ro.observe(el);
    document.addEventListener('fullscreenchange', onFsChange);
    return () => {
      ro.disconnect();
      document.removeEventListener('fullscreenchange', onFsChange);
      if (document.fullscreenElement) void document.exitFullscreen().catch(() => undefined);
      // `isConnected` porque el elemento de origen puede haberse desmontado mientras se
      // presentaba: enfocar un nodo huérfano no hace nada y el foco caería igualmente
      // en <body>, que es justo lo que se quiere evitar.
      if (previo?.isConnected) previo.focus();
    };
  }, [onExitRef]);

  /* La ventana del moderador escucha el teclado y navega con la MISMA lógica que
   * la principal; un ref mantiene la última clausura (idx/step frescos) sin
   * reenganchar el listener en cada render. */
  const keyRef = useUltimo(onKeyDown);
  const advanceRef = useUltimo(advance);

  /* Reloj del cronómetro: solo tictea con el moderador abierto. */
  useEffect(() => {
    if (!presenterOn) return;
    const iv = window.setInterval(() => setNow(Date.now()), 1000);
    return () => window.clearInterval(iv);
  }, [presenterOn]);

  /* Ciclo de vida de la 2.ª ventana: abrir (con gesto: clic/tecla → no la bloquea
   * el navegador), copiar estilos, escuchar teclado y cierre. La ventana la
   * pinta el efecto de contenido de abajo con render() de Preact. */
  useEffect(() => {
    if (!presenterOn) return;
    const w = window.open('', 'sytue-presenter', 'width=1040,height=720');
    if (!w) {
      notify({
        tone: 'warning',
        title: t('slides.msg.presenterFailed'),
        description: t('slides.msg.popupBlocked'),
      });
      setPresenterOn(false);
      return;
    }
    presenterWinRef.current = w;
    setupPresenterWindow(w, t);
    const onKey = (e: KeyboardEvent): void => keyRef.current(e);
    w.document.addEventListener('keydown', onKey);
    const onUnload = (): void => setPresenterOn(false); // cerrar la ventana termina el moderador
    w.addEventListener('beforeunload', onUnload);
    const poll = window.setInterval(() => {
      if (w.closed) setPresenterOn(false);
    }, 500);
    return () => {
      window.clearInterval(poll);
      w.document.removeEventListener('keydown', onKey);
      w.removeEventListener('beforeunload', onUnload);
      try {
        render(null, w.document.body); // desmonta el árbol Preact de la ventana
      } catch {
        /* la ventana pudo cerrarse ya */
      }
      presenterWinRef.current = null;
      if (!w.closed) w.close();
    };
  }, [notify, presenterOn, t, keyRef]);

  /** La cuadrícula: con el moderador abierto sale en SU ventana y el público no la ve. */
  const cuadricula = useMemo(
    () => ({
      model: props.model,
      cur,
      onPick: (i: number): void => {
        setGrid(false);
        goRef.current(i, 0, i >= cur ? 1 : -1);
      },
      onClose: (): void => setGrid(false),
    }),
    [props.model, cur, goRef],
  );

  /* Contenido de la 2.ª ventana: se repinta al cambiar diapositiva/paso o al
   * tictear el reloj (mismo estado que la principal → siempre sincronizadas). */
  useEffect(() => {
    const w = presenterWinRef.current;
    if (!presenterOn || !w || w.closed) return;
    render(
      // La 2.ª ventana es OTRA raíz de Preact: sin este proveedor `useT()` caía al
      // catálogo por defecto y el moderador se abría en un idioma distinto al del
      // resto de la sesión. El reloj sigue al idioma del documento por lo mismo.
      <EditorI18nCtx.Provider value={t}>
        <PresenterView
          model={props.model}
          cur={cur}
          step={curStep}
          elapsedMs={transcurrido(crono, now)}
          paused={crono.pausa !== null}
          onPause={() => {
            setCrono((c) => alternarPausa(c, Date.now()));
            setNow(Date.now());
          }}
          clock={new Date(now).toLocaleTimeString(document.documentElement.lang || [], {
            hour: '2-digit',
            minute: '2-digit',
          })}
          winW={w.innerWidth}
          notesSize={notesSize}
          onNotesSize={changeNotesSize}
          onPrev={() => advanceRef.current(-1)}
          onNext={() => advanceRef.current(1)}
          onReset={() => {
            const ahora = Date.now();
            setCrono((c) => ({ inicio: ahora, pausa: c.pausa === null ? null : ahora }));
            setNow(ahora);
          }}
          onEnd={() => onExitRef.current()}
          grid={grid ? <CuadriculaPresentando {...cuadricula} raiz={w.document.body} /> : null}
        />
      </EditorI18nCtx.Provider>,
      w.document.body,
    );
  }, [
    presenterOn,
    cur,
    curStep,
    now,
    props.model,
    t,
    advanceRef,
    onExitRef,
    notesSize,
    changeNotesSize,
    crono,
    grid,
    cuadricula,
  ]);

  const anim =
    slide.transition === 'fade'
      ? 'sytue-present-fade'
      : slide.transition === 'slide'
        ? dir < 0
          ? 'sytue-present-slide-back'
          : 'sytue-present-slide-fwd'
        : '';

  /* Duración propia de la transición: vale para el fundido, el deslizamiento y el morph. */
  const transicion = transicionMsDe(slide);
  const durTransicion: CSSProperties =
    transicion === undefined ? {} : { animationDuration: `${transicion}ms` };
  const trazos = ink[slide.id] ?? [];

  const vis = slideVisuals(props.model, slide);
  const hasNotes = slide.notes !== undefined && slide.notes.trim() !== '';

  /* Plan de la diapositiva: presencia y disparo por caja (una pasada, O(n)). */
  const byBox = planByBox(slidePlan(slide));
  /* Morph: al AVANZAR (dir 1) a una diapositiva 'morph', empareja con la anterior
   * para interpolar (FLIP) las cajas presentes de arranque (paso 0). Las nuevas
   * entran con fundido; las que desaparecen no se dibujan. ponytail: sin
   * fantasmas de salida; upgrade: solaparlas y desvanecerlas si se pide. */
  const fromSlide = props.model.slides[prevIdx];
  const morph =
    slide.transition === 'morph' && dir > 0 && fromSlide && fromSlide !== slide
      ? morphPairs(fromSlide, slide)
      : null;
  const morphFrom = new Map<string, SlideBox>();
  if (morph) for (const [f, t] of morph.pairs) morphFrom.set(t.id, f);
  const morphEnter = morph ? new Set(morph.enter.map((b) => b.id)) : null;

  return (
    // Visor de presentación: captura teclado (flechas/Escape en onKeyDown) y clic para
    // navegar; role dialog no es interactivo, de ahí el aviso (el teclado ya está soportado).
    // eslint-disable-next-line jsx-a11y/no-noninteractive-element-interactions
    <div
      ref={rootRef}
      role="dialog"
      aria-modal="true"
      aria-label={t('slides.present')}
      tabIndex={-1}
      class="sytue-safe-fullscreen fixed inset-0 flex items-center justify-center overflow-hidden outline-none"
      style={{
        background: INK,
        zIndex: 'var(--z-modal)',
        ...(laser ? { cursor: 'none' } : pen ? { cursor: 'crosshair' } : {}),
      }}
      onKeyDown={onKeyDown}
      onWheel={onWheel}
      onPointerMove={(e) => {
        if (!laser) return;
        const caja = rootRef.current?.getBoundingClientRect();
        if (caja) setLaserEn({ x: e.clientX - caja.left, y: e.clientY - caja.top });
      }}
      onMouseDown={(e) => {
        if (!help) e.preventDefault(); // el clic no roba el foco (teclado vivo)
      }}
      onClick={() => {
        // Con la lista abierta el clic es del diálogo (que vive dentro, por la pantalla
        // completa); con la pantalla apagada, el clic la devuelve sin pasar de página.
        if (help || grid) return;
        if (blank !== null) setBlank(null);
        else if (!pen) advance(1);
      }}
    >
      {/* key = remonta el envoltorio al cambiar de diapositiva → re-dispara la
       * animación CSS; la escala vive en el hijo para no pisar el transform. */}
      <div class={sale ? 'relative overflow-hidden' : 'relative'}>
        {sale && (
          <div ref={saleRef} aria-hidden="true" class="absolute inset-0">
            <PresenterSlide
              model={props.model}
              slide={sale}
              step={cambio.paso}
              w={STAGE_W * scale}
              index={cambio.sale ?? 0}
              lisa
            />
          </div>
        )}
        <div
          key={slide.id}
          ref={entraRef}
          class={`relative ${anim}`}
          style={{
            width: `${STAGE_W * scale}px`,
            height: `${sh * scale}px`,
            ...(anim === '' ? {} : durTransicion),
          }}
        >
          <div
            class="relative origin-top-left"
            style={{
              ...visualsStyle(vis),
              width: `${STAGE_W}px`,
              height: `${sh}px`,
              transform: `scale(${scale})`,
            }}
          >
            <TintaDiapo.Provider value={vis.ink}>
              {/* Patrón (slide master) detrás, siempre visible y sin acción/animación. */}
              {masterBoxesFor(props.model, cur).map((b) => (
                <div key={`m-${b.id}`} class="pointer-events-none absolute" style={boxPos(b)}>
                  {renderBox(t, b, sh)}
                </div>
              ))}
              <ConnectorLayer
                connectors={layoutConnectorsFor(props.model, cur)}
                boxes={[]}
                sh={sh}
              />
              {slide.boxes.map((b) => {
                const mine = byBox.get(b.id) ?? [];
                const present = boxPresentAtStep(mine, curStep);
                // Anim que la caja dispara ESTE paso al avanzar (null al retroceder).
                const firing = boxFiringAtStep(mine, curStep, dir);
                // Una salida ANIMADA se dibuja el paso en que se dispara (termina
                // oculta, fill both); una salida instantánea (disappear) ya no se dibuja.
                const exitAnim =
                  firing !== null &&
                  firing.category === 'exit' &&
                  (!ANIM_INSTANT.has(firing.anim.type) || retardoDe(firing.anim) > 0);
                if (!present && !exitAnim) return null;
                // Trayectoria disparada este paso: la caja recorre un offset-path (no un
                // keyframe sytue-anim-*). El resto de efectos son «reveal» clásico.
                const firingMotion = firing !== null && firing.category === 'motion';
                // reveal = reproducir un keyframe (entrada/énfasis/salida animada). El
                // key cambia al dispararse → remonta y re-lanza la animación CSS.
                // Aparecer y desaparecer son instantáneos, salvo que lleven su propio retardo.
                const reveal =
                  firing !== null &&
                  !firingMotion &&
                  (!ANIM_INSTANT.has(firing.anim.type) || retardoDe(firing.anim) > 0);
                const durAnim = firing === null ? undefined : duracionDe(firing.anim);
                // Morph solo al ENTRAR (paso 0); las cajas con entrada aún no están presentes.
                const morphSrc = curStep === 0 ? morphFrom.get(b.id) : undefined;
                const morphIn = curStep === 0 && morphEnter?.has(b.id) === true;
                // Enlace de acción: clic navega y NO avanza el fondo. ponytail: solo
                // ratón; el mazo sigue recorrible con flechas (a11y del teclado).
                const href = enlaceWeb(b.link);
                const hasAction = href === undefined && b.action !== undefined;
                const cls =
                  'absolute' +
                  (firingMotion
                    ? ' sytue-motion'
                    : reveal
                      ? ` sytue-anim-${firing.anim.type}`
                      : morphSrc
                        ? ' sytue-morph'
                        : morphIn
                          ? ' sytue-present-fade'
                          : '');
                // Trayectorias: desfase acumulado (reposo) y, si dispara, la geometría del
                // offset-path (origen = centro de la caja + desfase de las trayectorias
                // previas; recorre hasta +su final). Fuera del disparo, una traslación
                // estática mantiene la caja donde la dejó el último movimiento.
                const rest = motionRestOffset(mine, curStep);
                const mulX = STAGE_W / 100;
                const mulY = sh / 100;
                let motionStyle: CSSProperties = {};
                if (firingMotion) {
                  const end = motionEnd(firing.anim.type, firing.anim.points);
                  // Origen RELATIVO a la caja (su left/top ya la posiciona): sin (x,y),
                  // que la teletransportaría su propia posición. Ver motionRenderOrigin.
                  const { ox, oy } = motionRenderOrigin(b.w, b.h, rest, end, mulX, mulY);
                  const d = motionPathD(
                    motionPoints(firing.anim.type, firing.anim.points),
                    mulX,
                    mulY,
                    ox,
                    oy,
                  );
                  motionStyle = {
                    offsetPath: `path('${d}')`,
                    offsetRotate: '0deg',
                    offsetDistance: '100%',
                    ...(firing.delayMs > 0 ? { animationDelay: `${firing.delayMs}ms` } : {}),
                  };
                } else if (firing === null && (rest.dx !== 0 || rest.dy !== 0)) {
                  motionStyle = {
                    transform: `translate(${rest.dx * mulX}px, ${rest.dy * mulY}px)`,
                  };
                }
                /* El giro va en una envoltura de dentro y no en la caja: el morph escala
                 * desde la esquina (transform-origin 0 0) y la caja girada sobre esa
                 * esquina saltaría de sitio durante la transición. */
                const { rotate: _giro, ...pos } = boxPos(b);
                const style: CSSProperties = {
                  ...pos,
                  ...(reveal && firing.delayMs > 0
                    ? { animationDelay: `${firing.delayMs}ms` }
                    : {}),
                  ...((reveal && !ANIM_INSTANT.has(firing.anim.type)) || firingMotion
                    ? durAnim === undefined
                      ? {}
                      : { animationDuration: `${durAnim}ms` }
                    : {}),
                  ...motionStyle,
                  ...(morphSrc ? morphVars(morphSrc, b, sh) : {}),
                  ...(morphSrc || morphIn ? (firing === null ? durTransicion : {}) : {}),
                  ...(hasAction ? { cursor: 'pointer' } : {}),
                };
                return (
                  // Enlace de acción solo-ratón (ver nota arriba); el mazo se recorre con las
                  // flechas del teclado, así que no añadimos un onKeyDown por caja.
                  // El `role` es condicional (solo las cajas con acción son enlaces) y
                  // oxlint lee la rama sin role como elemento estático con handler.
                  // oxlint-disable-next-line jsx-a11y/click-events-have-key-events, jsx-a11y/no-static-element-interactions
                  <div
                    key={reveal || firingMotion ? `${b.id}:${curStep}:${firing.index}` : b.id}
                    class={cls}
                    style={style}
                    role={hasAction ? 'link' : undefined}
                    aria-label={hasAction ? actionLabel(t, b.action!) : undefined}
                    title={hasAction ? actionLabel(t, b.action!) : undefined}
                    onClick={
                      hasAction
                        ? (e): void => {
                            e.stopPropagation();
                            const t = actionTarget(
                              b.action!,
                              cur,
                              last,
                              hiddenMask(props.model.slides),
                            );
                            if (t !== null) go(t, 0, t >= cur ? 1 : -1);
                          }
                        : undefined
                    }
                  >
                    {b.rot ? (
                      <div class="h-full w-full" style={estiloGiro(b)}>
                        {renderBox(t, b, sh, undefined, true)}
                      </div>
                    ) : (
                      renderBox(t, b, sh, undefined, true)
                    )}
                    {href !== undefined && (
                      // Enlace web, encima de la caja entera: se abre en otra pestaña, solo
                      // cuando alguien lo pulsa, y sin darle a esa página nada de la nuestra.
                      <a
                        href={href}
                        target="_blank"
                        rel="noopener noreferrer"
                        class={`absolute inset-0 ${FOCUS_RING}`}
                        style={estiloGiro(b)}
                        aria-label={t('sheet.link.open', { url: rotuloDeEnlace(href) })}
                        title={href}
                        onClick={(e) => {
                          e.stopPropagation();
                          linkAtRef.current = performance.now();
                        }}
                      />
                    )}
                  </div>
                );
              })}
            </TintaDiapo.Provider>
            {/* Conectores de la diapositiva (estáticos: sin interacción). */}
            <ConnectorLayer connectors={slide.connectors ?? []} boxes={slide.boxes} sh={sh} />
            {/* El lápiz: encima de todo lo de la diapositiva. Sin él puesto, lo dibujado se
              ve y el clic pasa a lo de debajo. */}
            {(pen || trazos.length > 0) && (
              <svg
                class="absolute inset-0"
                width={STAGE_W}
                height={sh}
                viewBox={`0 0 ${STAGE_W} ${sh}`}
                aria-hidden="true"
                style={{ pointerEvents: pen ? 'all' : 'none', touchAction: 'none' }}
                onPointerDown={(e) => {
                  if (e.button !== 0) return;
                  e.currentTarget.setPointerCapture(e.pointerId);
                  drawingRef.current = true;
                  const p = penPoint(e);
                  setInk((m) => ({ ...m, [slide.id]: [...(m[slide.id] ?? []), [p]] }));
                }}
                onPointerMove={(e) => {
                  if (!drawingRef.current) return;
                  const p = penPoint(e);
                  setInk((m) => {
                    const suyos = m[slide.id] ?? [];
                    const ultimo = suyos[suyos.length - 1] ?? [];
                    return { ...m, [slide.id]: [...suyos.slice(0, -1), [...ultimo, p]] };
                  });
                }}
                onPointerUp={() => (drawingRef.current = false)}
                onPointerCancel={() => (drawingRef.current = false)}
              >
                {trazos.map((pts, i) => (
                  <path
                    key={i}
                    d={caminoDeTrazo(pts)}
                    fill="none"
                    stroke={LASER}
                    stroke-width={GROSOR_LAPIZ}
                    stroke-linecap="round"
                    stroke-linejoin="round"
                  />
                ))}
              </svg>
            )}
          </div>
        </div>
      </div>
      {/* Notas del ponente (tecla N o el botón): fondo papel para leerlas sobre el
       * overlay oscuro; stopPropagation para que interactuar no pase de diapositiva. */}
      {showNotes && hasNotes && (
        // onClick solo frena la propagación (leer las notas no debe pasar de diapositiva);
        // no es un control interactivo.
        // eslint-disable-next-line jsx-a11y/click-events-have-key-events, jsx-a11y/no-static-element-interactions
        <div
          /* pb-16: los controles del visor viven en esa esquina y taparían la
             última línea de las notas. */
          class="fixed inset-x-0 bottom-0 max-h-[32%] overflow-auto pt-4 pr-[max(2rem,var(--sytue-safe-right,0px))] pb-[calc(4rem+var(--sytue-safe-bottom,0px))] pl-[max(2rem,var(--sytue-safe-left,0px))]"
          style={{ background: 'var(--editor-page-bg, white)', color: INK }}
          onClick={(e) => e.stopPropagation()}
        >
          <p class="mx-auto max-w-4xl text-base leading-relaxed whitespace-pre-wrap">
            {slide.notes}
          </p>
        </div>
      )}
      <p
        aria-hidden="true"
        class="fixed bottom-[max(1rem,var(--sytue-safe-bottom,0px))] left-[max(0.75rem,var(--sytue-safe-left,0px))] hidden text-xs sm:block"
        style={{ color: 'color-mix(in srgb, white 45%, transparent)' }}
      >
        {presenterOn ? t('slides.present.presenterOpen') : t('slides.present.keys')}
      </p>
      {/* Controles a la vista: en una pantalla táctil no hay Esc ni flechas, así
       * que sin esto no se podía ni retroceder ni SALIR de la presentación. Se
       * atenúan para no competir con la diapositiva y vuelven enteros al
       * apuntarlos o al llegarles el foco (que es también lo que atrapa Tab). */}
      <div class="fixed right-[max(0.75rem,var(--sytue-safe-right,0px))] bottom-[max(0.75rem,var(--sytue-safe-bottom,0px))] flex items-center gap-1.5 opacity-35 transition-opacity focus-within:opacity-100 hover:opacity-100">
        {/* La voz se tiene que poder parar: suena sola. Y si el navegador no la ha dejado
            sonar sin un gesto, este es el gesto. */}
        {!props.narrar && !rehearsing && narracionDe(slide) && (
          <PresentButton
            icon={voz.estado === 'sonando' ? 'pause' : 'volume'}
            label={t(
              voz.estado === 'sonando' ? 'slides.narration.quiet' : 'slides.narration.listen',
            )}
            onPress={voz.alternar}
          />
        )}
        <PresentButton
          icon="slidesGrid"
          label={t('slides.present.grid')}
          pressed={grid}
          onPress={() => setGrid((v) => !v)}
        />
        <PresentButton
          icon="draw"
          label={t('slides.present.pen')}
          pressed={pen}
          onPress={togglePen}
        />
        {trazos.length > 0 && (
          <PresentButton icon="eraser" label={t('slides.present.penErase')} onPress={eraseInk} />
        )}
        {hasNotes && (
          <PresentButton
            icon="comment"
            label={t('slides.notes')}
            pressed={showNotes}
            onPress={() => setShowNotes((v) => !v)}
          />
        )}
        <PresentButton
          icon="chevronLeft"
          label={t('nav.previous')}
          disabled={!canMove(-1)}
          onPress={() => advance(-1)}
        />
        <PresentButton
          icon="chevronRight"
          label={t('nav.nextItem')}
          disabled={!canMove(1)}
          onPress={() => advance(1)}
        />
        <PresentButton icon="close" label={t('slides.present.exit')} onPress={salir} />
      </div>
      {rehearsing && (
        <p
          class="fixed top-[max(0.75rem,var(--sytue-safe-top,0px))] left-[max(0.75rem,var(--sytue-safe-left,0px))] m-0 rounded-sm px-2 py-1 text-sm tabular-nums"
          style={{ background: 'color-mix(in srgb, black 60%, transparent)', color: 'white' }}
        >
          {t('slides.rehearse.now', {
            slide: fmtElapsed(pasarEnsayo(ensayo, ensayo.id, tic).ms[ensayo.id] ?? 0),
            total: fmtElapsed(tic - montadoEn),
          })}
        </p>
      )}
      {props.narrar && (
        <NarracionBarra
          slide={slide}
          paso={curStep}
          bloqueada={props.narrar.bloqueada(slide.id)}
          voz={voz}
          alGrabar={setGrabando}
          onToma={props.narrar.guardar}
          onBorrar={props.narrar.borrar}
          onDesdeElPrincipio={() => go(cur, 0, 1)}
        />
      )}
      {!props.narrar && voz.estado === 'fallo' && (
        <p
          role="status"
          class="fixed top-[max(0.75rem,var(--sytue-safe-top,0px))] left-1/2 m-0 -translate-x-1/2 rounded-sm px-2 py-1 text-sm"
          style={{ background: 'color-mix(in srgb, black 60%, transparent)', color: 'white' }}
        >
          {t('slides.narration.playFailed')}
        </p>
      )}
      {grid && !presenterOn && rootEl && <CuadriculaPresentando {...cuadricula} raiz={rootEl} />}
      {/* Pantalla negra o blanca: ENCIMA de todo lo del visor (notas y mandos
       * incluidos), que lo que se quiere es que no se vea nada. Sin animar: se apaga
       * para que el público deje de mirar, y un fundido llamaría la atención. */}
      {blank !== null && (
        <div
          aria-hidden="true"
          class="fixed inset-0"
          style={{ background: blank === 'black' ? 'black' : 'white' }}
        />
      )}
      <ShortcutsModal
        open={help}
        onClose={() => setHelp(false)}
        container={rootEl}
        title={t('slides.present.help.title')}
        groups={presentShortcuts(t)}
      />
      {laser && laserEn && blank === null && (
        // El punto del láser: rojo con su halo, sin recibir el puntero (el clic sigue
        // pasando de diapositiva). Va en el color de la luz de un láser, no de la marca.
        <span
          aria-hidden="true"
          class="pointer-events-none absolute rounded-full"
          style={{
            left: `${laserEn.x - 7}px`,
            top: `${laserEn.y - 7}px`,
            width: '14px',
            height: '14px',
            background: LASER,
            boxShadow: `0 0 10px 4px ${LASER_HALO}`,
          }}
        />
      )}
      <p class="sr-only" aria-live="polite">
        {blank === 'black'
          ? t('slides.present.blackScreen')
          : blank === 'white'
            ? t('slides.present.whiteScreen')
            : `${t('slides.aria.slideOf', { n: cur + 1, total: last + 1 })}${
                steps > 0 ? `, ${t('slides.present.step', { n: curStep, total: steps })}` : ''
              }`}
      </p>
    </div>
  );
}

/** La lista de «?»: las teclas del visor, con sus nombres en el idioma de quien
 *  presenta («Intro», «AvPág»). El orden es el de lo que más se usa. Fyne la monta
 *  igual en `GruposDeTeclasPresentando`. */
export function presentShortcuts(t: DocsT): GrupoDeAtajos[] {
  const k = (key: DocsKey): string => t(key);
  return [
    {
      titulo: t('slides.present.help.navigate'),
      atajos: [
        {
          teclas: ['→', '↓', k('slides.present.key.space'), k('slides.present.key.enter')],
          descripcion: t('slides.present.help.next'),
        },
        {
          teclas: ['←', '↑', k('slides.present.key.backspace')],
          descripcion: t('slides.present.help.prev'),
        },
        {
          teclas: [k('slides.present.key.pageDown'), k('slides.present.key.pageUp')],
          descripcion: t('slides.present.help.jump'),
        },
        {
          teclas: [k('slides.present.key.home'), k('slides.present.key.end')],
          descripcion: t('slides.present.help.ends'),
        },
        {
          teclas: [k('slides.present.key.number'), k('slides.present.key.enter')],
          descripcion: t('slides.present.help.goTo'),
        },
      ],
    },
    {
      titulo: t('slides.present.help.screen'),
      atajos: [
        { teclas: ['B', '.'], descripcion: t('slides.present.help.black') },
        { teclas: ['W', ','], descripcion: t('slides.present.help.white') },
        { teclas: ['N'], descripcion: t('slides.present.help.notes') },
        { teclas: ['P'], descripcion: t('slides.present.help.presenter') },
        { teclas: ['L'], descripcion: t('slides.present.help.laser') },
        { teclas: ['G'], descripcion: t('slides.present.grid') },
        { teclas: ['D'], descripcion: t('slides.present.pen') },
        { teclas: ['E'], descripcion: t('slides.present.penErase') },
        { teclas: ['?', 'H'], descripcion: t('slides.present.help.keys') },
        { teclas: [k('slides.present.key.esc')], descripcion: t('slides.present.exit') },
      ],
    },
  ];
}

/** Un tiempo en segundos (se guarda en ms). Vacío es lo de serie. */
function CampoSegundos(props: {
  label: string;
  aria?: string;
  valor: number | undefined;
  max: number;
  disabled?: boolean;
  onChange: (ms: number | undefined) => void;
}): JSX.Element {
  return (
    <label class="text-text-muted flex shrink-0 items-center gap-1 text-xs">
      {props.label}
      <input
        type="number"
        min="0"
        max={props.max / 1000}
        step="0.1"
        inputMode="decimal"
        class={`border-border bg-surface text-text h-6 min-h-[24px] w-14 rounded-sm border px-1 text-xs disabled:opacity-40 ${FOCUS_RING}`}
        aria-label={props.aria ?? props.label}
        disabled={props.disabled}
        value={props.valor === undefined ? '' : Math.round(props.valor / 10) / 100}
        onChange={(e) => {
          const n = Number(e.currentTarget.value);
          const ms = Math.min(props.max, Math.round(n * 1000));
          props.onChange(Number.isFinite(n) && ms > 0 ? ms : undefined);
        }}
      />
    </label>
  );
}

/** Poner (de un fichero) o quitar la imagen de fondo de la diapositiva. */
function ImagenDeFondo(props: {
  puesta: boolean;
  onElegir: () => void;
  onQuitar: () => void;
}): JSX.Element {
  const t = useT();
  return (
    <>
      <RibbonButton
        icon="replaceImage"
        label={t('slides.bgImage')}
        active={props.puesta}
        onAction={props.onElegir}
      />
      {props.puesta && (
        <RibbonButton icon="close" label={t('slides.bgImage.remove')} onAction={props.onQuitar} />
      )}
    </>
  );
}

/* ---------- Componente ---------- */

/** ¿Se ha escrito en la caja algo que el modelo no tiene? Se compara pasando lo guardado
 *  por el navegador, que reescribe comillas y entidades: entrar y salir de una caja no es
 *  un cambio. */
function textoPendiente(b: SlideBox, el: HTMLElement): boolean {
  if (b.html === el.innerHTML) return false;
  // Una forma empieza con un párrafo que no es de nadie (HTML_FORMA_VACIA).
  if (b.kind === 'shape' && textoLlano(b.html) === '' && textoLlano(el.innerHTML) === '')
    return false;
  const tpl = document.createElement('template');
  tpl.innerHTML = b.html;
  return tpl.innerHTML !== el.innerHTML;
}

/** Ctrl/⌘+Z deshace (false); Ctrl/⌘+Y y Ctrl/⌘+Mayús+Z rehacen (true). Otra cosa, null. */
export function teclaDeshacer(
  e: Pick<KeyboardEvent, 'key' | 'ctrlKey' | 'metaKey' | 'altKey' | 'shiftKey'>,
): boolean | null {
  if (!(e.ctrlKey || e.metaKey) || e.altKey) return null;
  const k = e.key.toLowerCase();
  if (k === 'z') return e.shiftKey;
  return k === 'y' && !e.shiftKey ? true : null;
}

/** La cabecera mira si se puede deshacer cuando cambia la selección: se le avisa igual. */
const avisarDeshacer = (): void => void document.dispatchEvent(new Event('selectionchange'));

/** Igualar el tamaño de lo seleccionado al de la caja principal. */
const TAMANO_OPS: Readonly<Record<string, 'w' | 'h' | 'wh'>> = {
  'size-w': 'w',
  'size-h': 'h',
  'size-wh': 'wh',
};

/** ¿Tiene sentido ese aspecto en esa clase de caja? */
function aspectoVale(b: SlideBox, k: keyof CambioDeAspecto): boolean {
  if (k === 'strokeWidth' || k === 'dash') return b.kind === 'shape';
  if (k === 'valign' || k === 'pad') return !b.kind || b.kind === 'text';
  if (k === 'trimStart' || k === 'trimEnd') return b.kind === 'media';
  return true;
}

/** Un solo aviso de «bloqueado» cada 1,5 s (un arrastre intenta guardar en cada paso). */
let ultimoAvisoProtegido = 0;
function avisoProtegidoPermitido(): boolean {
  const ahora = Date.now();
  if (ahora - ultimoAvisoProtegido <= 1500) return false;
  ultimoAvisoProtegido = ahora;
  return true;
}

export function SlidesCanvas({ ctx }: { ctx: EditorContext }): JSX.Element {
  const t = useT();
  const { notify } = useToast();
  const areaRef = useRef<HTMLDivElement>(null);
  const stageRef = useRef<HTMLDivElement>(null);
  const [model, setModel] = useState<SlidesModel>(() => emptySlidesModel(t));
  const [active, setActive] = useState(0);
  const [selBox, setSelBox] = useState<string | null>(null);
  /** Cajas AÑADIDAS a la selección con Mayús+clic (multiselección para
   *  organizar/alinear/agrupar); NO incluye a `selBox` (el primario/ancla). La
   *  selección efectiva es `selBox` + estas, expandida por grupos. */
  const [extraSel, setExtraSel] = useState<string[]>([]);
  /** Conector seleccionado (id) de la diapositiva activa; null = ninguno. Es
   *  independiente de la selección de cajas (una u otra, nunca las dos). */
  const [selConn, setSelConn] = useState<string | null>(null);
  const [editBox, setEditBox] = useState<string | null>(null);
  const [area, setArea] = useState({ w: 800, h: 480 });
  /** Índice inicial del modo presentación; null = no se está presentando. */
  const [presenting, setPresenting] = useState<number | null>(null);
  /** El diálogo de las presentaciones personalizadas, y la que se está presentando. */
  const [pasesOpen, setPasesOpen] = useState(false);
  const [paseId, setPaseId] = useState<string | null>(null);
  /** El diálogo «Reutilizar diapositivas». */
  const [reutilizando, setReutilizando] = useState(false);
  /** Lo que se presenta: la presentación entera o la personalizada. */
  const modeloPresentado = useMemo(() => {
    const pase = paseId === null ? undefined : model.shows?.find((p) => p.id === paseId);
    return pase ? modeloDePase(model, pase) : model;
  }, [model, paseId]);
  /** ¿Arrancar la presentación con la vista del moderador abierta? */
  const [presentMod, setPresentMod] = useState(false);
  /** ¿Es un ensayo? Se cronometra y al salir se ofrece guardar los tiempos. */
  const [ensayando, setEnsayando] = useState(false);
  /** Se presenta para grabar la narración. */
  const [narrando, setNarrando] = useState(false);
  /** Ya se ha avisado de que lo que graba este navegador no suena en PowerPoint. */
  const avisadoRef = useRef(false);
  /** «Copiar formato» armado: lo copiado y la caja de la que sale. */
  const [pincel, setPincel] = useState<{ formato: FormatoCopiado; de: string } | null>(null);
  const pincelRef = useUltimo(pincel);
  /** «Presentar con Cast»: el diálogo y, mientras se presenta, quién avisa de la diapositiva. */
  const [castOpen, setCastOpen] = useState(false);
  const [castAvisar, setCastAvisar] = useState<((i: number) => void) | null>(null);
  /** Panel inferior bajo el escenario: notas del ponente, orden de animaciones o
   *  datos del gráfico seleccionado (null = ninguno). Notas visible por defecto. */
  const [bottom, setBottom] = useState<
    'notes' | 'anim' | 'chart' | 'smartart' | 'subs' | 'theme' | 'protect' | 'object' | null
  >('notes');
  /** «Editar patrón»: el lienzo edita el patrón (slide master) en vez de la
   *  diapositiva activa; al cerrar, sus elementos aparecen en todas. */
  const [editingMaster, setEditingMaster] = useState(false);
  const esquema = ctx.ui.esquema === true && !editingMaster;
  /** Dentro de «Editar patrón»: el diseño que se edita (null = el patrón mismo). */
  const [editingLayout, setEditingLayout] = useState<string | null>(null);
  /** Categoría elegida en el panel de animaciones para añadir un efecto nuevo. */
  const [animCat, setAnimCat] = useState<SlideAnimCategory>('entrance');
  /* Protección (proteger.ts): la contraseña presentada en esta sesión (solo memoria, nunca se
   * guarda), el modelo tal cual lo trajo el servidor y el último aviso de «bloqueado». */
  const claveRef = useRef('');
  const originalRef = useRef<SlidesModel | null>(null);
  /* Hay una contraseña presentada (para pintar): su valor vive en claveRef. */
  const [conClave, setConClave] = useState(false);

  /* Alto efectivo del escenario según la proporción del modelo (16:9 por defecto);
   * el ancho interno es siempre STAGE_W y el escenario se escala uniformemente. */
  const sh = stageHeight(model.size);
  /* Escala del escenario: auto-encaje al hueco × zoom (§7.2).
   *
   * El ANCHO manda siempre; el alto, solo si tiene hueco. Antes se tomaba el
   * mínimo de los dos y, si salía ≤ 0, se caía a 0,5 fijo: un escenario de 480px
   * que no mira el ancho. Eso pasa antes de la primera medida (el área mide 0×0) y
   * cuando en un móvil la cinta y los paneles dejan el área sin alto; en un teléfono
   * cuyo hueco mide ~130px la diapositiva se salía +372px (medido por el barrido
   * móvil en iPhone 12). Sin medida no se inventa un tamaño: se pinta al mínimo y
   * el ResizeObserver la encaja en cuanto mide. Con los dos ejes medidos, igual que
   * antes. */
  const fitW = (area.w - FIT_GAP) / STAGE_W;
  const fitH = (area.h - FIT_GAP) / sh;
  const fit = fitW > 0 ? (fitH > 0 ? Math.min(fitW, fitH) : fitW) : 0;
  const scale = Math.max(0.08, fit * (ctx.ui.zoom / 100));

  /* Espejo síncrono para manejadores registrados una sola vez y para el arrastre. */
  const stateRef = useUltimo({
    ctx,
    model,
    active,
    selBox,
    extraSel,
    editBox,
    scale,
    sh,
    editingMaster,
    editingLayout,
  });

  const slide: Slide = model.slides[active] ?? model.slides[0] ?? { id: '', boxes: [] };
  /** Cajas que edita el lienzo: las del patrón (modo «Editar patrón») o las de la
   *  diapositiva activa. Un único origen para selección, gestos y render. */
  const editBoxes = useMemo<SlideBox[]>(() => {
    if (!editingMaster) return slide.boxes;
    if (editingLayout)
      return layoutEditBoxes(model.master?.layouts?.find((l) => l.id === editingLayout));
    return model.master?.boxes ?? [];
  }, [editingMaster, editingLayout, model.master, slide.boxes]);
  /** Los diseños vigentes: los del patrón o, si no los toca, los tres de serie. */
  const layoutDefs = useMemo(
    () => layoutsOf(model.master?.layouts, () => builtinLayouts(t)),
    [model.master?.layouts, t],
  );

  /* ----- multiselección (fase Slides-Organizar) -----
   * `selBox` = primario/ancla; `extraSel` = añadidas con Mayús+clic. La
   * multiselección solo se conserva mientras se construye con Mayús: al cambiar
   * el primario (clic normal/insertar/borrar), de diapositiva o de modo, se
   * descarta (dos efectos), así los demás sitios que hacen setSelBox no tocan
   * `extraSel`. La selección EFECTIVA expande los grupos (mover juntas). */
  useEffect(() => {
    setExtraSel((prev) => (prev.length ? [] : prev)); // cambia el primario ⇒ sin multiselección
  }, [selBox]);
  /** Resto de la selección tras pegar varias cajas sueltas: llega a la vez que el primario
   *  nuevo y este efecto va DESPUÉS del de arriba, así que las deja todas seleccionadas. */
  const [extraTrasPegar, setExtraTrasPegar] = useState<string[] | null>(null);
  useEffect(() => {
    if (!extraTrasPegar) return;
    setExtraSel(extraTrasPegar);
    setExtraTrasPegar(null);
  }, [extraTrasPegar]);
  useEffect(() => {
    setExtraSel((prev) => (prev.length ? [] : prev)); // cambia diapositiva/modo ⇒ sin multiselección
  }, [active, editingMaster]);
  useEffect(() => {
    setSelConn(null); // el conector pertenece a una diapositiva/modo concretos
  }, [active, editingMaster]);

  /* Cursor remoto: publica la diapositiva activa + las cajas seleccionadas a los
   * peers. En «Editar patrón» los ids no son cajas de la diapositiva → se envía
   * sin cajas. El transporte agrupa por tiempo y degrada sin WS; sendCursor es estable. */
  const sendCursor = ctx.sendCursor;
  useEffect(() => {
    const boxes = editingMaster ? [] : selBox ? [selBox, ...extraSel] : [];
    sendCursor({ kind: 'slide', slide: active, boxes });
  }, [active, selBox, extraSel, editingMaster, sendCursor]);

  /** Ids explícitos seleccionados (primario + extra), en el orden del array. */
  const explicitSel = (): string[] => {
    const cur = stateRef.current;
    return cur.selBox ? [cur.selBox, ...cur.extraSel] : [];
  };
  /** Selección EFECTIVA: la explícita con los grupos expandidos (lo que se
   *  mueve/alinea/organiza junto). */
  const effSelIds = (): string[] => expandGroups(editTargetBoxes(), explicitSel());
  const isSelected = (id: string): boolean =>
    stateRef.current.selBox === id || stateRef.current.extraSel.includes(id);

  /** Selección limpia de una sola caja (o ninguna): también borra la
   *  multiselección y la selección de conector (una cosa u otra). */
  const selectOnly = (id: string | null): void => {
    if (id !== stateRef.current.editBox) setEditBox(null); // se escribía en otra, con el foco en la cinta
    setSelBox(id);
    setExtraSel([]);
    setSelConn(null);
    stateRef.current = { ...stateRef.current, selBox: id, extraSel: [] };
    if (id !== null) pintarFormato(id);
  };
  /** «Copiar formato» en un objeto entero (dentro de un texto, la brocha es la de Docus).
   *  Desarmado, se lleva el de la caja principal; armado, lo pinta en la selección si es
   *  otra —el camino del teclado— o lo suelta. */
  const alternarPincel = (): void => {
    const cur = stateRef.current;
    if (cur.ctx.soloLectura) return;
    if (cur.editBox !== null) return alternarBrocha();
    if (pincelRef.current) {
      if (cur.selBox === null || !pintarFormato(cur.selBox)) setPincel(null);
      return;
    }
    const b = cur.selBox === null ? undefined : findEditBox(cur.selBox);
    if (!b) return;
    const texto = b.html ? estiloDelTexto(b.html) : undefined;
    setPincel({ formato: { ...copiarFormato(b), ...(texto ? { texto } : {}) }, de: b.id });
  };

  /** Pinta la caja `id` con el formato copiado y suelta la brocha; false si no hay nada que
   *  pintar o es la propia caja de la que salió. */
  const pintarFormato = (id: string): boolean => {
    const p = pincelRef.current;
    if (!p || p.de === id) return false;
    pincelRef.current = null;
    setPincel(null);
    applyBoxes((boxes) =>
      boxes.map((b) => {
        if (b.id !== id) return b;
        const pintada = pegarFormato(b, p.formato);
        return p.formato.texto && b.html
          ? { ...pintada, html: conEstiloDeTexto(b.html, p.formato.texto) }
          : pintada;
      }),
    );
    return true;
  };

  /** Alterna una caja en la multiselección (Mayús+clic). El primario no se quita
   *  con Mayús (mantiene un ancla estable); si no había primario, pasa a serlo. */
  const toggleSel = (id: string): void => {
    setSelConn(null);
    const cur = stateRef.current;
    if (cur.selBox === null) {
      selectOnly(id);
      return;
    }
    if (id === cur.selBox) return; // el ancla no se deselecciona con Mayús
    const rest = cur.extraSel.includes(id)
      ? cur.extraSel.filter((x) => x !== id)
      : [...cur.extraSel, id];
    setExtraSel(rest);
    stateRef.current = { ...cur, extraSel: rest };
  };

  /* ----- persistencia (contrato §7: mismo camino que el folio) ----- */

  /* ----- deshacer y rehacer (deshacer.ts) -----
   * Un paso por gesto: un arrastre se anota al soltar, y teclear unas notas o mover con las
   * flechas, mientras no se pare. El texto de una caja en edición lo deshace el navegador,
   * y al salir de ella cuenta como un paso. */
  const fondoRef = useRef<HTMLInputElement>(null);
  const historialRef = useRef<HistorialDiapos>(historialVacio());
  /** Cómo estaba todo al empezar el arrastre en curso (aún sin guardar). */
  const inicioGestoRef = useRef<SlidesModel | null>(null);

  /** Guarda lo que hay y lo anota como un paso desde `antes`. */
  const consolidar = (antes: SlidesModel, grupo?: string, anota = true): void => {
    const cur = stateRef.current;
    const de = inicioGestoRef.current ?? antes;
    inicioGestoRef.current = null;
    if (de === cur.model) return;
    if (anota)
      historialRef.current = anotarPaso(historialRef.current, {
        antes: de,
        despues: cur.model,
        hora: Date.now(),
        ...(grupo === undefined ? {} : { grupo }),
      });
    if (claveRef.current !== '') presentarClave(claveRef.current);
    // Quien no está autorizado guarda lo bloqueado tal cual lo trajo el servidor.
    const autorizado = esPropietario() || claveRef.current !== '';
    const aGuardar = autorizado ? cur.model : conBloqueadoOriginal(cur.model, originalRef.current);
    cur.ctx.onContentInput(JSON.stringify(aGuardar));
    avisarDeshacer();
  };

  /** Un paso atrás o adelante. Lo bloqueado se respeta: si no deja, el paso no se gasta. */
  const moverHistorial = (adelante: boolean): void => {
    const cur = stateRef.current;
    if (cur.ctx.soloLectura || inicioGestoRef.current) return;
    stageRef.current?.focus(); // si se escribía en una caja, sale de ella (sin nada que guardar)
    const antes = cur.model;
    const r = moverPaso(historialRef.current, antes, adelante);
    if (!r) return;
    const { slides, theme, themes, master, size, protect, shows } = r.modelo;
    apply({ slides, theme, themes, master, size, protect, shows }, true, false);
    if (stateRef.current.model === antes && r.modelo !== antes) return;
    historialRef.current = r.historial;
    const activa = diapositivaDelCambio(antes, stateRef.current.model, cur.active);
    setActive(activa);
    setEditBox(null);
    setSelConn(null);
    const quedan = new Set(
      (cur.editingMaster ? editTargetBoxes() : (r.modelo.slides[activa]?.boxes ?? [])).map(
        (b) => b.id,
      ),
    );
    if (cur.selBox && !quedan.has(cur.selBox)) selectOnly(null);
    avisarDeshacer();
  };

  const apply = (
    patch: {
      slides?: Slide[];
      theme?: string | undefined;
      themes?: SlideCustomTheme[] | undefined;
      master?: SlideMaster | undefined;
      size?: SlideSize | undefined;
      protect?: SlidesProtection | undefined;
      shows?: SlideShow[] | undefined;
    },
    persist = true,
    anota: boolean | string = true,
  ): void => {
    const previo = stateRef.current.model;
    // Fusiona sobre el modelo actual: conserva los campos de nivel superior
    // (p. ej. `theme`, `master`) aunque el llamante solo cambie `slides`. Para
    // BORRAR el tema, el llamante pasa `theme: undefined` y aquí se elimina.
    const next = { ...stateRef.current.model, ...patch };
    if (next.theme === undefined) delete next.theme;
    if (next.protect === undefined) delete next.protect;
    if (!next.shows?.length) delete next.shows;
    // Tamaño ausente = 16:9 (JSON limpio; «sin size = comportamiento clásico»).
    if (next.size === undefined) delete next.size;
    // Sin temas propios = sin campo (JSON limpio).
    if (!next.themes || next.themes.length === 0) delete next.themes;
    // Patrón vacío = sin patrón (JSON limpio; «sin master = comportamiento actual»), salvo que
    // lleve su lista de diseños: sin ella los diseños volverían a los tres de serie.
    if (!next.master || (next.master.boxes.length === 0 && next.master.layouts === undefined))
      delete next.master;
    const model = next as SlidesModel;
    // Protección: lo bloqueado no cambia sin permiso (propietario o contraseña). Lo cumple el
    // servidor; esto solo avisa antes de enviar algo que va a rechazar.
    const autorizado = esPropietario() || claveRef.current !== '';
    if (!autorizado && cambioProtegido(stateRef.current.model, model)) {
      if (avisoProtegidoPermitido()) {
        notify({
          tone: 'warning',
          title: t('slides.msg.protected'),
          description: t('sheet.msg.protectionDenied'),
        });
      }
      return;
    }
    stateRef.current.model = model; // coherencia dentro del mismo tick (arrastre)
    setModel(model);
    if (persist) consolidar(previo, typeof anota === 'string' ? anota : undefined, anota !== false);
    else inicioGestoRef.current ??= previo;
  };

  /** Cambia la protección (los campos con undefined se quitan). */
  const setProtect = (patch: {
    [K in keyof SlidesProtection]?: SlidesProtection[K] | undefined;
  }): void => {
    // sanitizeSlidesProtection quita lo undefined y las listas vacías.
    apply({ protect: sanitizeSlidesProtection({ ...stateRef.current.model.protect, ...patch }) });
  };

  /** Cajas del OBJETIVO de edición: el patrón si se está editando, si no la
   *  diapositiva activa. */
  const editTargetBoxes = (): SlideBox[] => {
    const cur = stateRef.current;
    if (!cur.editingMaster) return cur.model.slides[cur.active]?.boxes ?? [];
    const m = cur.model.master;
    return cur.editingLayout
      ? layoutEditBoxes(m?.layouts?.find((l) => l.id === cur.editingLayout))
      : (m?.boxes ?? []);
  };

  /** Localiza una caja dentro del objetivo de edición actual. */
  const findEditBox = (boxId: string): SlideBox | undefined =>
    editTargetBoxes().find((b) => b.id === boxId);

  /** Transforma las cajas del objetivo de edición (patrón o diapositiva activa).
   *  Arrastre, texto, insertar y borrar pasan por aquí: el mismo lienzo sirve a
   *  ambos modos sin duplicarse. */
  const applyBoxes = (
    fn: (boxes: SlideBox[]) => SlideBox[],
    persist = true,
    grupo?: string,
  ): void => {
    const cur = stateRef.current;
    if (cur.editingMaster) {
      const m = cur.model.master;
      if (cur.editingLayout) {
        const layouts = (m?.layouts ?? []).map((l) =>
          l.id === cur.editingLayout ? applyLayoutBoxes(l, fn(layoutEditBoxes(l))) : l,
        );
        apply({ master: { boxes: m?.boxes ?? [], layouts } }, persist, grupo);
      } else {
        apply({ master: { ...m, boxes: fn(m?.boxes ?? []) } }, persist, grupo);
      }
    } else {
      apply(
        {
          slides: cur.model.slides.map((s, i) =>
            i === cur.active ? { ...s, boxes: fn(s.boxes) } : s,
          ),
        },
        persist,
        grupo,
      );
    }
  };

  const patchBox = (
    boxId: string,
    patch: Partial<SlideBox>,
    persist: boolean,
    grupo?: string,
  ): void => {
    applyBoxes(
      (boxes) => boxes.map((b) => (b.id === boxId ? { ...b, ...patch } : b)),
      persist,
      grupo,
    );
  };

  /** Pone o quita la punta de un extremo de una línea; con la del final es una flecha. */
  const alternarPunta = (boxId: string, inicio: boolean): void =>
    applyBoxes(
      (boxes) =>
        boxes.map((b) => {
          if (b.id !== boxId) return b;
          if (!inicio) return { ...b, shape: b.shape === 'arrow' ? 'line' : 'arrow' };
          const { startArrow, ...resto } = b;
          return startArrow === true ? resto : { ...resto, startArrow: true };
        }),
      true,
    );

  /** Cambia los subtítulos de un medio (lista vacía = sin ellos). Un `.vtt` puede reventar
   *  el op-body: como al insertar un medio, se comprueba el modelo entero y, si no cabe,
   *  toast honesto y no se toca nada. */
  const setMediaTracks = (boxId: string, tracks: SlideTrack[]): void => {
    const boxes = editTargetBoxes().map((b) => {
      if (b.id !== boxId) return b;
      const { tracks: _antes, ...resto } = b;
      return tracks.length > 0 ? { ...resto, tracks } : resto;
    });
    if (JSON.stringify(modelWithBoxes(boxes)).length > MODEL_MAX_CHARS) {
      notify({
        tone: 'warning',
        title: t('slides.msg.mediaTooBig'),
        description: t('slides.msg.mediaTooBig.detail'),
      });
      return;
    }
    applyBoxes(() => boxes);
  };

  /* ----- conectores (fase Slides-Conectores) -----
   * Viven en `slide.connectors` (no en boxes); solo en diapositivas (no en el
   * patrón). Un array vacío se limpia (JSON: «sin conectores = sin campo»). */

  /** Transforma los conectores de la diapositiva activa. `persist` false durante
   *  el arrastre de un tirador; el commit llega al soltar (como las cajas). */
  const applyConnectors = (
    fn: (cs: SlideConnector[]) => SlideConnector[],
    persist = true,
  ): void => {
    const cur = stateRef.current;
    apply(
      {
        slides: cur.model.slides.map((s, i) => {
          if (i !== cur.active) return s;
          const next = fn(s.connectors ?? []);
          if (next.length === 0) {
            const { connectors: _drop, ...rest } = s;
            return rest;
          }
          return { ...s, connectors: next };
        }),
      },
      persist,
    );
  };

  /** Inserta un conector del tipo pedido: si hay ≥2 cajas seleccionadas, une las
   *  dos primeras por id (se recalcula al moverlas); si no, un conector de dos
   *  puntos libres en el centro del lienzo (tiradores arrastrables). */
  const addConnector = (kindRaw: string): void => {
    const cur = stateRef.current;
    if (cur.editingMaster) return; // conectores solo en diapositivas
    const kind: ConnectorKind = CONNECTOR_KIND_SET.has(kindRaw as ConnectorKind)
      ? (kindRaw as ConnectorKind)
      : 'straight';
    const boxes = editTargetBoxes();
    const chosen = explicitSel()
      .map((id) => boxes.find((b) => b.id === id))
      .filter((b): b is SlideBox => b !== undefined)
      .slice(0, 2);
    const id = crypto.randomUUID();
    const conn: SlideConnector =
      chosen.length === 2
        ? { id, kind, from: { boxId: chosen[0]!.id }, to: { boxId: chosen[1]!.id }, endArrow: true }
        : { id, kind, from: { x: 28, y: 42 }, to: { x: 64, y: 62 }, endArrow: true };
    applyConnectors((cs) => [...cs, conn]);
    selectOnly(null);
    setSelConn(id);
  };

  /** Cambia el estilo de un conector (tipo/puntas/color); poda los defectos para
   *  un JSON limpio. */
  const patchConnector = (
    id: string,
    patch: { [K in keyof SlideConnector]?: SlideConnector[K] | undefined },
  ): void => {
    applyConnectors((cs) =>
      cs.map((c) => {
        if (c.id !== id) return c;
        const next = { ...c, ...patch } as SlideConnector;
        if (next.startArrow !== true) delete next.startArrow;
        if (next.endArrow !== true) delete next.endArrow;
        if (next.stroke === undefined) delete next.stroke;
        if (next.strokeWidth === undefined) delete next.strokeWidth;
        if (next.dash === undefined) delete next.dash;
        return next;
      }),
    );
  };

  const deleteConnector = (id: string): void => {
    applyConnectors((cs) => cs.filter((c) => c.id !== id));
    setSelConn(null);
  };

  const onConnSelect = (e: PointerEvent, id: string): void => {
    e.preventDefault();
    e.stopPropagation();
    selectOnly(null); // deselecciona cajas (y limpia selConn); luego marca este
    setSelConn(id);
    stageRef.current?.focus(); // que Supr/Esc lleguen al onKeyDown del escenario
  };

  /** Arrastre de un tirador de EXTREMO LIBRE (los anclados siguen a su forma):
   *  reposiciona el punto en % del lienzo; el extremo queda como punto libre. */
  const connDragRef = useRef<{ id: string; which: 'from' | 'to' } | null>(null);
  const onConnHandleDown = (e: PointerEvent, id: string, which: 'from' | 'to'): void => {
    e.preventDefault();
    e.stopPropagation();
    (e.currentTarget as HTMLElement).setPointerCapture(e.pointerId);
    connDragRef.current = { id, which };
  };
  const onConnHandleMove = (e: PointerEvent): void => {
    const d = connDragRef.current;
    const rect = stageRef.current?.getBoundingClientRect();
    if (!d || !rect) return;
    const x = Math.round(clamp(((e.clientX - rect.left) / rect.width) * 100, 0, 100) * 10) / 10;
    const y = Math.round(clamp(((e.clientY - rect.top) / rect.height) * 100, 0, 100) * 10) / 10;
    const pt: ConnectorEnd = { x, y };
    applyConnectors(
      (cs) =>
        cs.map((c) =>
          c.id === d.id ? (d.which === 'from' ? { ...c, from: pt } : { ...c, to: pt }) : c,
        ),
      false,
    );
  };
  const onConnHandleUp = (): void => {
    if (!connDragRef.current) return;
    connDragRef.current = null;
    consolidar(stateRef.current.model);
  };

  /* ----- operaciones de diapositiva ----- */

  /** Una diapositiva recién creada para ir detrás de la `i`: con ese diseño o el que le toca. */
  const nuevaTras = (i: number, layout?: string): Slide => {
    const { slides, master } = stateRef.current.model;
    const defs = layoutsOf(master?.layouts, () => builtinLayouts(t));
    return newSlide(layout ?? defaultNewLayoutId(defs, slides[i]?.layout), t, defs);
  };

  const irADiapoN = (i: number): void => {
    setActive(i);
    setSelBox(null);
    setEditBox(null);
  };

  const addSlide = (layout?: string): void => {
    const cur = stateRef.current;
    apply({ slides: cur.model.slides.toSpliced(cur.active + 1, 0, nuevaTras(cur.active, layout)) });
    irADiapoN(cur.active + 1);
  };

  /**
   * Reparte la respuesta del asistente en diapositivas, detrás de la actual.
   *
   * En Diapos «insertar» no es escribir un párrafo. El panel genérico volcaba la
   * respuesta entera en una caja de texto: una lámina con seiscientas palabras y
   * ningún título, ilegible. Aquí el corte lo marcan los títulos del modelo y el
   * tamaño, y cada lámina sale con su título arriba y sus puntos debajo.
   *
   * El HTML de las cajas lo escribe ESTA función con el texto escapado: el
   * modelo aporta palabras, nunca marcado.
   */
  const iaFill = (texto: string): void => {
    const diapos = diapositivasDe(bloquesDe(texto));
    if (diapos.length === 0) return;
    const cur = stateRef.current;
    const nuevas: Slide[] = diapos.map((d) => {
      const base = newSlide(
        d.titulo.length > 0 ? 'titulo-cuerpo' : 'titulo',
        t,
        layoutsOf(cur.model.master?.layouts, () => builtinLayouts(t)),
      );
      const cajas = base.boxes.filter((b) => !b.kind || b.kind === 'text');
      const html = htmlDeCajas(d, cajas.length, escapeHtml);
      const boxes = base.boxes.map((b) => {
        const i = cajas.findIndex((c) => c.id === b.id);
        return i >= 0 && i < html.length ? { ...b, html: html[i]! } : b;
      });
      return { ...base, boxes };
    });
    const slides = [...cur.model.slides];
    slides.splice(cur.active + 1, 0, ...nuevas);
    apply({ slides });
    // Se deja el foco en la PRIMERA de las nuevas y no en la última: quien acaba
    // de generar cinco láminas quiere revisarlas desde el principio.
    setActive(cur.active + 1);
    setSelBox(null);
    setEditBox(null);
  };

  /** Inserta la diapositiva de un bloque reutilizable (slides/bloque.ts) detrás de la actual. */
  const insertarBloque = (raw: string): void => {
    const nueva = diapositivaDeBloque(raw);
    if (!nueva) return;
    const cur = stateRef.current;
    const slides = [...cur.model.slides];
    slides.splice(cur.active + 1, 0, nueva);
    apply({ slides });
    setActive(cur.active + 1);
    setSelBox(null);
    setEditBox(null);
  };

  /** Duplica la diapositiva `en` (la activa si no se dice) justo detrás. */
  const duplicateSlide = (en?: number): void => {
    const cur = stateRef.current;
    const origen = en ?? cur.active;
    const src = cur.model.slides[origen];
    if (!src) return;
    // Las cajas reciben ids nuevos; los conectores se remapean a esos ids (si no,
    // apuntarían a las cajas de la diapositiva original).
    const idMap = new Map<string, string>();
    const boxes = src.boxes.map((b) => {
      const nid = crypto.randomUUID();
      idMap.set(b.id, nid);
      return { ...b, id: nid };
    });
    const copy: Slide = {
      ...conSeccion(src, undefined), // conserva la transición (y campos futuros de Slide)
      id: crypto.randomUUID(),
      boxes,
    };
    if (src.connectors && src.connectors.length > 0)
      copy.connectors = remapConnectorIds(src.connectors, idMap);
    const slides = [...cur.model.slides];
    slides.splice(origen + 1, 0, copy);
    // Duplicar una diapositiva con imágenes también puede reventar el op-body.
    if (JSON.stringify({ slides }).length > MODEL_MAX_CHARS) {
      notify({
        tone: 'warning',
        title: t('slides.msg.dupeFailed'),
        description: t('slides.msg.dupeFailed.detail'),
      });
      return;
    }
    apply({ slides });
    setActive(origen + 1);
    setSelBox(null);
    setEditBox(null);
  };

  /** Inserta diapositivas de otra presentación detrás de la activa; `null` si no caben. */
  const insertarReutilizadas = (
    o: Origen,
    indices: number[],
    quiere: { tema: boolean; secciones: boolean },
  ): Map<string, string> | null => {
    const cur = stateRef.current;
    const { n, ids, ...patch } = reutilizar(cur.model, o.model, indices, {
      tras: cur.active,
      conservar: quiere.tema,
      secciones: quiere.secciones ? t('slides.section.default') : undefined,
      titulo: o.titulo,
      nuevoId: () => crypto.randomUUID(),
      aspecto: slideVisuals,
      serie: () => builtinLayouts(t),
    });
    if (JSON.stringify({ ...cur.model, ...patch }).length > MODEL_MAX_CHARS) {
      notify({
        tone: 'warning',
        title: t('slides.reuse.failed'),
        description: t('slides.msg.dupeFailed.detail'),
      });
      return null;
    }
    if (n === 0) return ids;
    apply(patch);
    setActive(cur.active + 1);
    setSelBox(null);
    setEditBox(null);
    return ids;
  };
  /** Los hilos de las que se han traído, a sus diapositivas de aquí. */
  const traerComentarios = (de: readonly CommentItem[], ids: ReadonlyMap<string, string>): void => {
    const rotulo = (id: string): string =>
      t('slides.number', { n: stateRef.current.model.slides.findIndex((s) => s.id === id) + 1 });
    ctx
      .importComments(comentariosParaLlevar(de, ids, rotulo))
      .catch(() => notify({ tone: 'warning', title: t('slides.reuse.commentsFailed') }));
  };

  const deleteSlide = async (): Promise<void> => {
    const cur = stateRef.current;
    if (cur.model.slides.length <= 1) return; // siempre queda al menos una (§7.2)
    if (
      !(await confirmarEnEditor({
        mensaje: editorT()('dialog.slide.delete', { n: cur.active + 1 }),
        confirmLabel: editorT()('slides.delete'),
        tone: 'danger',
      }))
    )
      return;
    const slides = borrarDiapo(cur.model.slides, cur.active);
    apply({ slides });
    setActive(clamp(cur.active, 0, slides.length - 1));
    setSelBox(null);
    setEditBox(null);
  };

  /** Reordena desde el carril (drag and drop): un commit por movimiento. */
  const moveSlideTo = (from: number, to: number): void => {
    const cur = stateRef.current;
    const act = cur.model.slides[cur.active];
    const slides = reorderSlides(cur.model.slides, from, to);
    if (slides === cur.model.slides) return;
    apply({ slides });
    setActive(
      Math.max(
        0,
        slides.findIndex((s) => s.id === act?.id),
      ),
    );
  };

  /** Empieza una sección en la diapositiva `en` (la activa si no se dice), o cambia el nombre
   *  de la que ya empieza ahí. */
  const nombrarSeccion = async (en?: number): Promise<void> => {
    const s = stateRef.current.model.slides[en ?? stateRef.current.active];
    if (!s) return;
    const nombre = await preguntarEnEditor({
      mensaje: t('slides.section.name'),
      valor: s.section ?? t('slides.section.untitled'),
    });
    if (nombre === null) return;
    // Mientras se escribía, otra persona pudo mover o borrar diapositivas.
    const { slides } = stateRef.current.model;
    const j = slides.findIndex((x) => x.id === s.id);
    apply({ slides: ponerSeccion(slides, j, nombre, t('slides.section.default')) });
  };

  /** Cambia la transición de entrada de la diapositiva activa (mini-barra). */
  const setTransition = (t: SlideTransition): void => {
    const cur = stateRef.current;
    apply({
      slides: cur.model.slides.map((s, i) => (i === cur.active ? { ...s, transition: t } : s)),
    });
  };

  /** Aplica el tema (fondo/tinta/fuente) a TODA la presentación; '' = Papel
   *  (se elimina el campo). */
  const setTheme = (id: string): void => {
    if (id === CUSTOM_THEME_VALUE) {
      customizeTheme();
      return;
    }
    const valid =
      SLIDE_THEMES.some((x) => x.id === id) ||
      sanitizeCustomThemes(stateRef.current.model.themes).some((x) => x.id === id);
    apply({ theme: valid ? id : undefined });
    if (!valid || SLIDE_THEMES.some((x) => x.id === id))
      setBottom((b) => (b === 'theme' ? null : b));
  };

  /** Fija el tamaño/proporción del lienzo de TODA la presentación (comando del
   *  ribbon: JSON de SlideSize). Vacío/'16:9'/inválido = 16:9 (elimina el campo).
   *  Las cajas van en %, así que solo cambia la proporción: el contenido refluye
   *  al nuevo alto sin deformarse. */
  const setSlideSize = (payloadJson?: string): void => {
    let size: SlideSize | undefined;
    try {
      size = payloadJson ? sanitizeSlideSize(JSON.parse(payloadJson)) : undefined;
    } catch {
      size = undefined;
    }
    apply({ size });
  };

  /** Fija/quita el color de fondo propio de la diapositiva activa. 'transparent'
   *  = usar el del tema (se elimina el campo). */
  const setSlideBg = (color: string): void => {
    const cur = stateRef.current;
    apply({
      slides: cur.model.slides.map((s, i) => {
        if (i !== cur.active) return s;
        const ns = { ...s };
        if (color === 'transparent') delete ns.bg;
        else ns.bg = color;
        return ns;
      }),
    });
  };

  /** Pone o quita la imagen de fondo de la diapositiva activa. */
  const setSlideBgImage = (src: string | undefined): void => {
    const cur = stateRef.current;
    const slides = cur.model.slides.map((s, i) => (i === cur.active ? con(s, 'bgImage', src) : s));
    if (src !== undefined && !cabe({ ...cur.model, slides })) return;
    apply({ slides });
  };

  /** ¿Cabe este modelo en un guardado? Si no, lo dice. */
  const cabe = (m: SlidesModel): boolean => {
    if (JSON.stringify(m).length <= MODEL_MAX_CHARS) return true;
    notify({
      tone: 'warning',
      title: t('slides.msg.imageTooBig'),
      description: t('slides.msg.imageTooBig.detail'),
    });
    return false;
  };

  /** Un fichero elegido por la persona, reducido como al insertarlo; lo que no se puede leer
   *  o no cabe, se dice y no se toca nada. */
  const leerImagen = (file: File, usar: (src: string) => void): void => {
    encodeSlideImage(file).then(
      (src) => {
        if (src) usar(src);
        else
          notify({
            tone: 'warning',
            title: t('slides.msg.imageTooBig'),
            description: t('insert.msg.imageTooBig.detail'),
          });
      },
      () => notify({ tone: 'danger', title: t('insert.msg.imageReadFailed') }),
    );
  };

  /** Cambia la imagen de una caja sin tocar su sitio, su tamaño, su enlace ni sus
   *  animaciones. El recorte era de la otra imagen, y el texto alternativo también. */
  const reemplazarImagen = (boxId: string, src: string): void => {
    const boxes = editTargetBoxes().map((b) =>
      b.id === boxId
        ? con(con(con({ ...b, src }, 'crop', undefined), 'alt', undefined), 'decorative', undefined)
        : b,
    );
    if (cabe(modelWithBoxes(boxes))) applyBoxes(() => boxes);
  };

  /** Recorta la imagen de una caja: solo cambia lo que se enseña, el original se queda. */
  const recortarImagen = (boxId: string, crop: ImageCrop): void => {
    const b = findEditBox(boxId);
    if (!b?.src) return;
    const img = new Image();
    img.onload = () => {
      const nat = { w: img.naturalWidth, h: img.naturalHeight };
      const alto = stateRef.current.sh;
      applyBoxes((boxes) =>
        boxes.map((x) => (x.id === boxId ? recortarCaja(x, nat, crop, STAGE_W, alto) : x)),
      );
    };
    img.src = b.src;
  };

  /** Cambia el aspecto de lo seleccionado: a cada caja, solo lo que es de su clase. */
  const cambiarAspecto = (c: CambioDeAspecto): void => {
    const cur = stateRef.current;
    if (selConn !== null) {
      patchConnector(selConn, {
        ...('strokeWidth' in c ? { strokeWidth: c.strokeWidth } : {}),
        ...('dash' in c ? { dash: c.dash } : {}),
      });
      return;
    }
    const ids = new Set(effSelIds());
    const claves = Object.keys(c) as (keyof CambioDeAspecto)[];
    applyBoxes(
      (boxes) =>
        boxes.map((b) =>
          ids.has(b.id) ? claves.reduce((o, k) => (aspectoVale(b, k) ? con(o, k, c[k]) : o), b) : b,
        ),
      true,
      `aspecto:${claves.join()}:${cur.selBox}`,
    );
  };

  /** Actualiza las notas del ponente de la diapositiva activa (persiste; el
   *  autosave ya viene con debounce). Vacío = se borra el campo (JSON limpio). */
  const setNotes = (text: string): void => {
    const cur = stateRef.current;
    apply(
      {
        slides: cur.model.slides.map((s, i) => {
          if (i !== cur.active) return s;
          const ns = { ...s };
          if (text === '') delete ns.notes;
          else ns.notes = text;
          return ns;
        }),
      },
      true,
      `notas:${cur.active}`,
    );
  };

  /* ----- patrón de diapositiva (slide master) ----- */

  const enterMaster = (): void => {
    setEditingMaster(true);
    setEditingLayout(null);
    setSelBox(null);
    setEditBox(null);
    setBottom(null); // notas/animaciones no aplican al patrón
  };
  const exitMaster = (): void => {
    setEditingMaster(false);
    setEditingLayout(null);
    setSelBox(null);
    setEditBox(null);
  };

  /** Añade al patrón una caja de texto con el campo {n} (número de diapositiva),
   *  anclada abajo a la derecha: el clásico número de página del patrón. */
  const addPageNumberBox = (): void => {
    pushBox(newBox(84, 89, 12, 8, '<p style="text-align:right">{n}</p>'));
  };

  /** Muestra/oculta los elementos del patrón en la diapositiva activa (portada…). */
  const toggleHideMaster = (): void => {
    const cur = stateRef.current;
    apply({
      slides: cur.model.slides.map((s, i) => {
        if (i !== cur.active) return s;
        const ns = { ...s };
        if (ns.hideMaster) delete ns.hideMaster;
        else ns.hideMaster = true;
        return ns;
      }),
    });
  };

  /** Oculta o vuelve a enseñar al presentar la diapositiva `i` (por defecto la activa). */
  const toggleHidden = (i = stateRef.current.active): void => {
    const cur = stateRef.current;
    // Editando el patrón el botón del pie está inerte: el atajo sobre una miniatura
    // tampoco cuenta (Fyne lo corta igual en `AlternarOculta`).
    if (cur.ctx.soloLectura || editingMaster) return;
    apply({ slides: toggleSlideHidden(cur.model.slides, i) });
  };

  /* ----- animaciones de una caja (fase Slides-Animación avanzada) ----- */

  /** Reescribe las cajas de la diapositiva activa (helper de las ops de anim). */
  const mapActiveBoxes = (fn: (boxes: SlideBox[]) => SlideBox[]): void => {
    const cur = stateRef.current;
    apply({
      slides: cur.model.slides.map((s, i) => (i === cur.active ? { ...s, boxes: fn(s.boxes) } : s)),
    });
  };

  /** Añade un efecto a la secuencia de una caja (al final, disparador 'click').
   *  La categoría se deriva del tipo; normaliza el orden global. */
  const addBoxAnim = (boxId: string, type: SlideAnimType): void => {
    mapActiveBoxes((boxes) => {
      const maxOrder = boxes.flatMap(boxAnims).reduce((m, a) => Math.max(m, a.order), 0);
      return normalizeAnimOrders(
        boxes.map((b) =>
          b.id === boxId
            ? withAnims(b, [...boxAnims(b), { type, order: maxOrder + 1, trigger: 'click' }])
            : b,
        ),
      );
    });
  };

  /** Cambia el efecto de la anim `index` de una caja (misma categoría o distinta). */
  const setAnimEffect = (boxId: string, index: number, type: SlideAnimType): void => {
    mapActiveBoxes((boxes) =>
      boxes.map((b) =>
        b.id === boxId
          ? withAnims(
              b,
              boxAnims(b).map((a, i) => (i === index ? { ...a, type } : a)),
            )
          : b,
      ),
    );
  };

  /** Cambia el disparador de la anim `index` de una caja. */
  const setAnimTrigger = (boxId: string, index: number, trigger: SlideAnimTrigger): void => {
    mapActiveBoxes((boxes) =>
      boxes.map((b) =>
        b.id === boxId
          ? withAnims(
              b,
              boxAnims(b).map((a, i) => (i === index ? { ...a, trigger } : a)),
            )
          : b,
      ),
    );
  };

  /** Pone la duración o el retardo (ms) de la anim `index` de una caja; sin valor, lo de serie. */
  const setAnimTime = (
    boxId: string,
    index: number,
    k: 'dur' | 'delay',
    ms: number | undefined,
  ): void => {
    mapActiveBoxes((boxes) =>
      boxes.map((b) =>
        b.id === boxId
          ? withAnims(
              b,
              boxAnims(b).map((a, i) => (i === index ? con(a, k, ms) : a)),
            )
          : b,
      ),
    );
  };

  /** Cambia un tiempo de la diapositiva activa: lo que dura su transición (ms) o lo que está
   *  en pantalla con el avance automático (s). */
  const setSlideTime = (k: 'transitionMs' | 'advance', v: number | undefined): void => {
    const cur = stateRef.current;
    apply({ slides: cur.model.slides.map((s, i) => (i === cur.active ? con(s, k, v) : s)) });
  };

  /** Quita la anim `index` de una caja; renormaliza el orden global. */
  const removeAnimAt = (boxId: string, index: number): void => {
    mapActiveBoxes((boxes) =>
      normalizeAnimOrders(
        boxes.map((b) =>
          b.id === boxId
            ? withAnims(
                b,
                boxAnims(b).filter((_, i) => i !== index),
              )
            : b,
        ),
      ),
    );
  };

  /** Sube/baja en la secuencia global la anim con ese `order` (panel de animaciones). */
  const moveAnim = (order: number, dir: -1 | 1): void => {
    mapActiveBoxes((boxes) => reorderAnimOrder(boxes, order, dir));
  };

  /* ----- edición de la trayectoria: arrastrar el marcador de FIN ----- */

  /** Arrastre en curso del marcador de fin de una trayectoria: `base` = sus vértices
   *  al empezar; el puntero mueve el ÚLTIMO. Al soltar la trayectoria se convierte
   *  en personalizada (el resto de vértices se conservan → una recta/curva/circuito
   *  se puede reorientar sin perder su forma).
   *  ponytail: solo el marcador de fin; editar vértices intermedios queda fuera. */
  const motionDragRef = useRef<{
    boxId: string;
    index: number;
    base: MotionPoint[];
    x0: number;
    y0: number;
  } | null>(null);

  /** Fija la trayectoria de la anim `index` como PERSONALIZADA con estos vértices.
   *  `persist=false` durante el arrastre (un único commit al soltar). */
  const setMotionPoints = (
    boxId: string,
    index: number,
    points: MotionPoint[],
    persist: boolean,
  ): void => {
    applyBoxes(
      (boxes) =>
        boxes.map((b) =>
          b.id === boxId
            ? withAnims(
                b,
                boxAnims(b).map((a, i) =>
                  i === index ? { ...a, type: 'motion-custom', points } : a,
                ),
              )
            : b,
        ),
      persist,
    );
  };

  const onMotionEndDown = (e: PointerEvent, boxId: string, index: number): void => {
    e.preventDefault();
    e.stopPropagation();
    const b = findEditBox(boxId);
    const a = b && boxAnims(b)[index];
    if (!a) return;
    motionDragRef.current = {
      boxId,
      index,
      base: motionPoints(a.type, a.points),
      x0: e.clientX,
      y0: e.clientY,
    };
    (e.currentTarget as Element).setPointerCapture?.(e.pointerId);
  };

  const onMotionEndMove = (e: PointerEvent): void => {
    const drag = motionDragRef.current;
    if (!drag) return;
    const s = stateRef.current.scale;
    const dx = ((e.clientX - drag.x0) / (STAGE_W * s)) * 100;
    const dy = ((e.clientY - drag.y0) / (stateRef.current.sh * s)) * 100;
    const n = drag.base.length - 1;
    const last = drag.base[n]!;
    const pts = drag.base.map((p, i) =>
      i === n
        ? { dx: clamp(last.dx + dx, -100, 100), dy: clamp(last.dy + dy, -100, 100) }
        : { ...p },
    );
    setMotionPoints(drag.boxId, drag.index, pts, false);
  };

  const onMotionEndUp = (): void => {
    if (!motionDragRef.current) return;
    motionDragRef.current = null;
    consolidar(stateRef.current.model);
  };

  /** Fija/quita el enlace de acción (clic en presentación → navegar) de una caja.
   *  '' = ninguno (se elimina el campo). */
  const setBoxAction = (boxId: string, action: SlideLinkTarget | ''): void => {
    const cur = stateRef.current;
    apply({
      slides: cur.model.slides.map((s, i) =>
        i === cur.active
          ? {
              ...s,
              boxes: s.boxes.map((b) => {
                if (b.id !== boxId) return b;
                if (action === '') {
                  const { action: _drop, ...rest } = b;
                  return rest;
                }
                return { ...b, action };
              }),
            }
          : s,
      ),
    });
  };

  /* ----- gráfico de la caja seleccionada (fase Slides-Gráfico) ----- */

  /** Fusiona un parche en el `chart` de una caja (tipo o rejilla). */
  const patchChart = (
    boxId: string,
    patch: { [K in keyof SlideChart]?: SlideChart[K] | undefined },
  ): void => {
    const box = findEditBox(boxId);
    if (!box?.chart) return;
    // Lo que se quita no deja la clave: un gráfico sin extras se guarda como siempre.
    const chart = (Object.keys(patch) as (keyof SlideChart)[]).reduce<SlideChart>(
      (c, k) => con(c, k, patch[k]),
      box.chart,
    );
    patchBox(boxId, { chart }, true, `grafico:${Object.keys(patch).join()}:${boxId}`);
  };

  /** Escribe una celda de la rejilla del gráfico (rellenando huecos). */
  const setChartCell = (
    chart: SlideChart,
    boxId: string,
    r: number,
    c: number,
    value: string,
  ): void => {
    const grid = chart.grid.map((row) => [...row]);
    while (grid.length <= r) grid.push([]);
    const row = grid[r]!;
    while (row.length <= c) row.push('');
    row[c] = value;
    patchChart(boxId, { grid });
  };

  const addChartRow = (chart: SlideChart, boxId: string): void => {
    const cols = Math.max(
      2,
      chart.grid.reduce((m, r) => Math.max(m, r.length), 0),
    );
    patchChart(boxId, { grid: [...chart.grid.map((r) => [...r]), Array<string>(cols).fill('')] });
  };
  const addChartCol = (chart: SlideChart, boxId: string): void => {
    patchChart(boxId, { grid: chart.grid.map((r) => [...r, '']) });
  };
  const delChartRow = (chart: SlideChart, boxId: string): void => {
    if (chart.grid.length > 2)
      patchChart(boxId, { grid: chart.grid.slice(0, -1).map((r) => [...r]) });
  };
  const delChartCol = (chart: SlideChart, boxId: string): void => {
    const cols = chart.grid.reduce((m, r) => Math.max(m, r.length), 0);
    if (cols > 2) patchChart(boxId, { grid: chart.grid.map((r) => r.slice(0, cols - 1)) });
  };

  /* ----- diagrama SmartArt de la caja seleccionada (fase Slides-SmartArt) ----- */

  /** Fusiona un parche en el `smartart` de una caja (disposición o elementos). */
  const patchSmart = (boxId: string, patch: Partial<SlideSmartArt>): void => {
    const box = findEditBox(boxId);
    if (!box?.smartart) return;
    patchBox(boxId, { smartart: { ...box.smartart, ...patch } }, true, `diagrama:${boxId}`);
  };

  const setSmartText = (smart: SlideSmartArt, boxId: string, i: number, text: string): void => {
    patchSmart(boxId, { items: smart.items.map((it, k) => (k === i ? { ...it, text } : it)) });
  };

  const addSmartItem = (smart: SlideSmartArt, boxId: string): void => {
    // El elemento nuevo hereda la sangría del último (enumerar hermanos es lo común).
    const level = smart.items[smart.items.length - 1]?.level ?? 0;
    const item: SmartArtItem = level > 0 ? { text: '', level } : { text: '' };
    patchSmart(boxId, { items: [...smart.items, item] });
  };

  const removeSmartItem = (smart: SlideSmartArt, boxId: string, i: number): void => {
    if (smart.items.length <= 1) return; // siempre queda al menos un elemento
    patchSmart(boxId, { items: smart.items.filter((_, k) => k !== i) });
  };

  const moveSmartItem = (smart: SlideSmartArt, boxId: string, i: number, dir: -1 | 1): void => {
    const j = i + dir;
    if (j < 0 || j >= smart.items.length) return;
    const items = [...smart.items];
    const tmp = items[i]!;
    items[i] = items[j]!;
    items[j] = tmp;
    patchSmart(boxId, { items });
  };

  /** Sangra/desangra (delta ±1) un elemento en la jerarquía, respetando la regla
   *  de esquema (no salta más de un nivel bajo el anterior; el 1.º es raíz). */
  const indentSmartItem = (smart: SlideSmartArt, boxId: string, i: number, delta: -1 | 1): void => {
    if (i === 0) return; // el primer elemento es la raíz: sin sangría
    const items = smart.items.map((it) => ({ ...it }));
    const prevLevel = items[i - 1]!.level ?? 0;
    const curLevel = items[i]!.level ?? 0;
    const next = clamp(curLevel + delta, 0, prevLevel + 1);
    if (next === curLevel) return;
    if (next === 0) delete items[i]!.level;
    else items[i]!.level = next;
    patchSmart(boxId, { items });
  };

  const addSmartArtBox = (layout: SmartArtLayout): void => {
    pushBox({
      id: crypto.randomUUID(),
      kind: 'smartart',
      x: 14,
      y: 12,
      w: 72,
      h: 72,
      html: '',
      smartart: { layout, items: defaultSmartArtItems(layout, t) },
    });
    setBottom('smartart');
  };

  /* ----- modo presentación ----- */

  /** `modo`: nada = desde la activa; `inicio` = desde la primera que se enseña; `ensayo` =
   *  desde la primera y cronometrando; `narrar` = desde la activa y grabando la voz;
   *  `moderador` y `cast`, con sus vistas; `pases`, el diálogo de las presentaciones
   *  personalizadas. Con `pase`, esa presentación personalizada en vez de la entera, desde la
   *  primera suya que se enseña. */
  const startPresentation = (modo = '', pase?: SlideShow): void => {
    setPasesOpen(false);
    setPaseId(pase?.id ?? null);
    if (modo === 'cast') {
      setCastOpen(true);
      return;
    }
    if (modo === 'pases') {
      setPasesOpen(true);
      return;
    }
    const cur = stateRef.current;
    const desdeInicio = modo === 'inicio' || modo === 'ensayo' || pase !== undefined;
    const slides = pase ? modeloDePase(cur.model, pase).slides : cur.model.slides;
    setSelBox(null);
    setEditBox(null);
    setPresentMod(modo === 'moderador');
    setEnsayando(modo === 'ensayo');
    setNarrando(modo === 'narrar' && !cur.ctx.soloLectura);
    setPresenting(desdeInicio ? Math.max(0, hiddenMask(slides).indexOf(false)) : cur.active);
  };

  /** Al acabar un ensayo: se guardan sus tiempos si se quiere, en un paso de deshacer. */
  const guardarEnsayo = async (ms: Readonly<Record<string, number>>): Promise<void> => {
    const total = Object.values(ms).reduce((a, b) => a + b, 0);
    if (
      stateRef.current.ctx.soloLectura ||
      total < 1000 ||
      !(await confirmarEnEditor({
        mensaje: editorT()('slides.rehearse.save', { total: fmtElapsed(total) }),
        confirmLabel: editorT()('action.save'),
      }))
    )
      return;
    // Lo bloqueado para quien presenta se queda con sus tiempos; lo demás se guarda igual.
    const m = stateRef.current.model;
    const autorizado = esPropietario() || claveRef.current !== '';
    const suyas = Object.entries(tiemposPorDiapo(ms)).filter(
      ([id]) => autorizado || !diapoBloqueada(m, id),
    );
    apply({ slides: aplicarEnsayo(m.slides, Object.fromEntries(suyas)) });
  };

  /** Guarda una toma: el audio en el documento y, en su diapositiva, cuál es y lo que dura.
   *  Si no se puede, la toma no se pierde: el aviso deja intentarlo otra vez. */
  const guardarToma = async (slideId: string, toma: Toma): Promise<void> => {
    try {
      const m = await subirMedio(stateRef.current.ctx.doc.id, toma.audio);
      const cur = stateRef.current;
      if (!cur.model.slides.some((s) => s.id === slideId)) return; // se ha borrado mientras
      apply({
        slides: conNarracion(cur.model.slides, slideId, {
          media: m.id,
          type: m.type,
          ms: toma.ms,
          steps: toma.pasos,
        }),
      });
      if (!loAbrePowerPoint(toma.audio.type) && !avisadoRef.current) {
        avisadoRef.current = true;
        notify({
          tone: 'info',
          title: t('slides.narration.webm'),
          description: t('slides.narration.webm.detail'),
          duration: 12_000,
        });
      }
    } catch (e) {
      const llena = e instanceof MedioRechazado && e.status === 413;
      const n = stateRef.current.model.slides.findIndex((s) => s.id === slideId) + 1;
      notify({
        tone: 'danger',
        title: t('slides.narration.failed', { n }),
        ...(llena
          ? { description: t('slides.narration.full') }
          : {
              action: {
                label: t('list.retry'),
                onClick: () => void guardarToma(slideId, toma),
              },
            }),
      });
    }
  };
  const narrar: Narrar = {
    bloqueada: (id) =>
      !esPropietario() && claveRef.current === '' && diapoBloqueada(stateRef.current.model, id),
    guardar: (id, toma) => void guardarToma(id, toma),
    borrar: (id) => apply({ slides: sinNarracion(stateRef.current.model.slides, id) }),
  };

  /** El directo de Cast ya está programado: se abre su página para emitir y se presenta
   *  con la vista del moderador (las notas son del ponente y se quedan aquí). */
  const startCast = (videoId: string): void => {
    setCastOpen(false);
    const avisar = avisador(videoId, () =>
      notify({ tone: 'warning', title: t('slides.cast.lost') }),
    );
    // Al público se le cuenta lo que ve: de una personalizada, sus diapositivas.
    const pase = stateRef.current.model.shows?.find((p) => p.id === paseId);
    setCastAvisar(() => (i: number) => {
      const m = stateRef.current.model;
      const p = posicionDe((pase ? modeloDePase(m, pase) : m).slides, i, ctx.doc.id);
      if (p) avisar(p);
    });
    // Sin `noopener` en la llamada: con él `window.open` devuelve siempre null y no se
    // sabría si el navegador la bloqueó.
    const ventana = window.open(
      urlDeEmision(videoId, orgActual(import.meta.env.BASE_URL)),
      '_blank',
    );
    if (ventana) ventana.opener = null;
    else notify({ tone: 'warning', title: t('slides.cast.popup') });
    startPresentation('moderador', pase);
  };

  const exitPresentation = (): void => {
    setCastAvisar(null);
    setPresenting(null);
    setPaseId(null);
    // El overlay se lleva el foco al desmontarse: se devuelve al escenario.
    requestAnimationFrame(() => stageRef.current?.focus());
  };

  /** Aplica un diseño a la diapositiva actual conservando el texto por orden; imágenes y
   * formas sobreviven tal cual (mergeIntoLayout). La diapositiva guarda el id del diseño. */
  const applyLayout = (layoutId: string): void => {
    const cur = stateRef.current;
    if (cur.editingMaster) return; // la disposición aplica a diapositivas, no al patrón
    const src = cur.model.slides[cur.active];
    const def = layoutsOf(cur.model.master?.layouts, () => builtinLayouts(t)).find(
      (l) => l.id === layoutId,
    );
    if (!src || !def) return;
    // Renormaliza: el reflujo puede tirar cajas de texto animadas y dejar huecos.
    const boxes = normalizeAnimOrders(mergeIntoLayout(def, src.boxes, () => crypto.randomUUID()));
    apply({
      slides: cur.model.slides.map((s, i) =>
        i === cur.active ? { ...s, boxes, layout: def.id } : s,
      ),
    });
    setSelBox(null);
    setEditBox(null);
  };

  /* ----- diseños dentro del patrón y temas propios ----- */

  /** Fija la lista de diseños del patrón (y, con `slides`, las diapositivas que cambian). */
  const commitLayouts = (layouts: SlideLayout[], slides?: Slide[]): void => {
    const cur = stateRef.current;
    apply({
      master: { boxes: cur.model.master?.boxes ?? [], layouts },
      ...(slides ? { slides } : {}),
    });
  };

  const selectLayout = (id: string | null): void => {
    const cur = stateRef.current;
    // El primer diseño que se toca materializa la lista: de ahí en adelante es del modelo.
    if (id !== null && cur.model.master?.layouts === undefined) commitLayouts(layoutDefs);
    setEditingLayout(id);
    setSelBox(null);
    setEditBox(null);
  };

  const notifyTooManyLayouts = (): void => {
    notify({ tone: 'warning', title: t('slides.layout.tooMany', { max: MAX_LAYOUTS }) });
  };

  const newLayout = (): void => {
    const r = addLayout(layoutDefs, t('slides.layout.newName', { n: layoutDefs.length + 1 }), [
      newBox(8, 8, 84, 16, titleHtml(t)),
      newBox(8, 30, 84, 60, bodyHtml(t)),
    ]);
    if (!r) return notifyTooManyLayouts();
    commitLayouts(r.layouts);
    setEditingLayout(r.id);
    setSelBox(null);
    setEditBox(null);
  };

  const copyLayout = (): void => {
    const src = layoutDefs.find((l) => l.id === editingLayout);
    if (!src) return;
    const r = duplicateLayout(
      layoutDefs,
      src.id,
      t('slides.layout.copyName', { name: src.name }),
      () => crypto.randomUUID(),
    );
    if (!r) return notifyTooManyLayouts();
    commitLayouts(r.layouts);
    setEditingLayout(r.id);
    setSelBox(null);
    setEditBox(null);
  };

  const renameLayout = (name: string): void => {
    if (editingLayout) commitLayouts(patchLayout(layoutDefs, editingLayout, { name }));
  };

  const deleteLayout = async (): Promise<void> => {
    const cur = stateRef.current;
    const def = layoutDefs.find((l) => l.id === editingLayout);
    if (!def) return;
    if (
      !(await confirmarEnEditor({
        mensaje: editorT()('slides.layout.deleteConfirm', { name: def.name || def.id }),
        confirmLabel: editorT()('slides.layout.delete'),
        tone: 'danger',
      }))
    )
      return;
    // Las diapositivas que lo llevaban se quedan sin diseño (su contenido no se toca).
    const slides = cur.model.slides.map((s) => {
      if (s.layout !== def.id) return s;
      const { layout: _quitado, ...rest } = s;
      return rest;
    });
    commitLayouts(removeLayout(layoutDefs, def.id), slides);
    setEditingLayout(null);
    setSelBox(null);
    setEditBox(null);
  };

  /** Un diseño admite marcadores de texto, formas e imágenes (`decor`); gráficos, diagramas, medios y conectores son de las diapositivas. */
  const bloqueadoPorDiseno = (cmd: SlidesCommand): boolean => {
    const solo: SlidesCommand[] = ['grafico', 'smartart', 'media', 'conector'];
    if (!stateRef.current.editingLayout || !solo.includes(cmd)) return false;
    notify({ tone: 'warning', title: t('slides.layout.onlyText') });
    return true;
  };

  /** Los temas propios vigentes y el que usa la presentación, si es propio. */
  const customThemes = sanitizeCustomThemes(model.themes);
  const curCustomTheme = customThemes.find((x) => x.id === model.theme) ?? null;

  /** «Personalizar tema…»: parte del tema actual (el de serie o Papel) como tema propio nuevo
   *  y abre su panel; si el tema actual ya es propio, solo abre el panel. */
  const customizeTheme = (): void => {
    const cur = stateRef.current;
    const customs = sanitizeCustomThemes(cur.model.themes);
    if (customs.some((x) => x.id === cur.model.theme)) {
      setBottom('theme');
      return;
    }
    const base = SLIDE_THEMES.find((x) => x.id === cur.model.theme);
    const r = addCustomTheme(
      customs,
      {
        bg: base?.bg ?? '#FFFFFF',
        ink: base?.ink ?? INK,
        ...(base?.font ? { font: base.font } : {}),
      },
      t('slides.theme.newName', { n: customs.length + 1 }),
    );
    if (!r) {
      notify({ tone: 'warning', title: t('slides.theme.tooMany', { max: MAX_CUSTOM_THEMES }) });
      return;
    }
    apply({ themes: r.themes, theme: r.id });
    setBottom('theme');
  };

  const patchTheme = (id: string, patch: Partial<Omit<SlideCustomTheme, 'id'>>): void => {
    apply(
      { themes: patchCustomTheme(sanitizeCustomThemes(stateRef.current.model.themes), id, patch) },
      true,
      `tema:${id}`,
    );
  };

  const deleteTheme = (id: string): void => {
    apply({
      themes: removeCustomTheme(sanitizeCustomThemes(stateRef.current.model.themes), id),
      theme: undefined,
    });
    setBottom(null);
  };

  /** Añade una caja a la diapositiva activa y la deja seleccionada. */
  const pushBox = (b: SlideBox): void => {
    applyBoxes((boxes) => [...boxes, b]);
    setSelBox(b.id);
    setEditBox(null);
  };

  const addTextBox = (): void => {
    pushBox(newBox(30, 40, 40, 14, `<p>${t('slides.textBox.sample')}</p>`));
  };

  /** Una ecuación sola en su caja: es lo que hace PowerPoint sin un cursor donde ponerla. */
  const anadirEcuacion = (html: string): void => {
    pushBox(newBox(30, 40, 40, 20, `<p style="text-align:center">${html}</p>`));
  };

  /** Modelo resultante de fijar `boxes` en el objetivo de edición (patrón o
   *  diapositiva activa): se usa para el tope de tamaño antes de incrustar medios. */
  const modelWithBoxes = (boxes: SlideBox[]): SlidesModel => {
    const cur = stateRef.current;
    const m = cur.model.master;
    if (cur.editingMaster && cur.editingLayout)
      return {
        ...cur.model,
        master: {
          boxes: m?.boxes ?? [],
          layouts: (m?.layouts ?? []).map((l) =>
            l.id === cur.editingLayout ? applyLayoutBoxes(l, boxes) : l,
          ),
        },
      };
    return cur.editingMaster
      ? { ...cur.model, master: { ...m, boxes } }
      : {
          ...cur.model,
          slides: cur.model.slides.map((s, i) => (i === cur.active ? { ...s, boxes } : s)),
        };
  };

  /** Inserta la imagen (dataURL YA reescalado por Insertar.tsx) si el modelo
   * completo sigue cabiendo en el op-body; si no, toast honesto y no se toca. */
  const addImageBox = (src: string): void => {
    const img = new Image();
    img.onload = () => {
      const b: SlideBox = {
        id: crypto.randomUUID(),
        kind: 'image',
        ...imageBoxRect(img.naturalWidth, img.naturalHeight, stateRef.current.sh),
        html: '',
        src,
      };
      // Simula el modelo resultante (patrón o diapositiva activa) para el tope de tamaño.
      const boxes = [...editTargetBoxes(), b];
      if (JSON.stringify(modelWithBoxes(boxes)).length > MODEL_MAX_CHARS) {
        notify({
          tone: 'warning',
          title: t('slides.msg.imageTooBig'),
          description: t('slides.msg.imageTooBig.detail'),
        });
        return;
      }
      applyBoxes(() => boxes);
      setSelBox(b.id);
      setEditBox(null);
    };
    img.src = src;
  };

  /** Inserta un audio/vídeo (comando 'media': JSON ya saneado por Insertar.tsx y
   * revalidado aquí). Un fichero incrustado (dataURL) puede reventar el op-body:
   * se comprueba el modelo completo y, si no cabe, toast honesto y no se toca. */
  const addMediaBox = (payloadJson: string): void => {
    let spec: MediaSpec | null = null;
    try {
      spec = sanitizeMediaSpec(JSON.parse(payloadJson));
    } catch {
      spec = null;
    }
    if (!spec) {
      notify({
        tone: 'danger',
        title: t('slides.msg.mediaFailed'),
        description: t('slides.msg.mediaFailed.detail'),
      });
      return;
    }
    const isAudio = spec.mediaType === 'audio';
    // Audio: barra ancha abajo; vídeo: caja grande centrada (aspecto libre, el
    // usuario la ajusta). Solo se persisten las banderas que se apartan del defecto.
    const rect = isAudio ? { x: 18, y: 76, w: 64, h: 12 } : { x: 15, y: 12, w: 70, h: 68 };
    const b: SlideBox = {
      id: crypto.randomUUID(),
      kind: 'media',
      ...rect,
      html: '',
      src: spec.src,
      mediaType: spec.mediaType,
      ...(spec.poster ? { poster: spec.poster } : {}),
      ...(spec.autoplay ? { autoplay: true } : {}),
      ...(spec.loop ? { loop: true } : {}),
      ...(spec.controls ? {} : { controls: false }),
      ...(spec.tracks ? { tracks: spec.tracks } : {}),
    };
    const boxes = [...editTargetBoxes(), b];
    if (JSON.stringify(modelWithBoxes(boxes)).length > MODEL_MAX_CHARS) {
      notify({
        tone: 'warning',
        title: t('slides.msg.mediaTooBig'),
        description: t('slides.msg.mediaTooBig.detail'),
      });
      return;
    }
    applyBoxes(() => boxes);
    setSelBox(b.id);
    setEditBox(null);
  };

  const addShapeBox = (shape: SlideShape): void => {
    const linear = shape === 'line' || shape === 'arrow';
    const [aw, ah] = [STAGE_W / 100, sh / 100];
    const caja = cajaDeForma(shape, 30 * aw, (linear ? 6 : 36) * ah);
    const [w, h] = [caja.w / aw, caja.h / ah];
    pushBox({
      id: crypto.randomUUID(),
      kind: 'shape',
      shape,
      x: 50 - w / 2,
      y: 50 - h / 2,
      w,
      h,
      html: '',
      fill: soloLineas(shape) ? 'transparent' : SHAPE_FILL,
      stroke: SHAPE_STROKE,
    });
  };

  /** Inserta un gráfico (caja kind 'chart') con datos de arranque editables y
   *  abre el panel de datos. Su render reutiliza la lógica de sheets/Chart.tsx. */
  const addChartBox = (): void => {
    pushBox({
      id: crypto.randomUUID(),
      kind: 'chart',
      x: 20,
      y: 18,
      w: 60,
      h: 64,
      html: '',
      chart: { type: 'bar', grid: DEFAULT_CHART_GRID.map((r) => [...r]) },
    });
    setBottom('chart');
  };

  /** Borra el conjunto `ids` (una caja, una multiselección o un grupo entero).
   *  Renormaliza el orden de animación: quitar cajas no deja huecos. */
  const removeBoxes = (ids: readonly string[]): void => {
    if (ids.length === 0) return;
    const kill = new Set(ids);
    const cur = stateRef.current;
    if (cur.editingMaster) {
      applyBoxes((boxes) => normalizeAnimOrders(boxes.filter((b) => !kill.has(b.id))));
    } else {
      // Borra las cajas y, con ellas, sus conectores (podados en el mismo commit).
      apply({
        slides: cur.model.slides.map((s, i) => {
          if (i !== cur.active) return s;
          const boxes = normalizeAnimOrders(s.boxes.filter((b) => !kill.has(b.id)));
          const connectors = s.connectors ? pruneConnectors(s.connectors, kill) : [];
          const ns: Slide = { ...s, boxes };
          if (connectors.length > 0) ns.connectors = connectors;
          else delete ns.connectors;
          return ns;
        }),
      });
    }
    selectOnly(null);
    setEditBox(null);
  };

  /* ----- copiar, cortar, pegar y duplicar cajas (slides/portapapeles.ts) -----
   * Van por los eventos `copy`/`cut`/`paste` del documento y no por el teclado: así
   * escriben y leen el portapapeles del sistema sin pedir permiso, sirven también al
   * menú del navegador y llegan entre dos presentaciones abiertas. */

  /** Conectores del objetivo de edición (el patrón no tiene). */
  const editTargetConnectors = (): SlideConnector[] => {
    const cur = stateRef.current;
    return cur.editingMaster ? [] : (cur.model.slides[cur.active]?.connectors ?? []);
  };

  /** La selección efectiva como recorte; null si no hay nada seleccionado. */
  const recorteDeSeleccion = (): RecorteDiapos | null => {
    const ids = effSelIds();
    if (ids.length === 0) return null;
    const r = recortar(editTargetBoxes(), editTargetConnectors(), ids);
    return r.boxes.length > 0 ? r : null;
  };

  /** Pega el recorte en el objetivo de edición y deja lo pegado seleccionado. Respeta el
   *  tope del op-body (imágenes `data:` grandes) y la protección (la rechaza `apply`). */
  const pegarCajas = (r: RecorteDiapos): void => {
    const cur = stateRef.current;
    if (cur.ctx.soloLectura) return;
    const conConectores = !cur.editingMaster;
    const previos = editTargetConnectors();
    const p = pegarRecorte(editTargetBoxes(), previos, r, {
      nuevoId: () => crypto.randomUUID(),
      conConectores,
    });
    // modelWithBoxes ya lleva los conectores que había: solo se suman los pegados.
    const conectoresNuevos = JSON.stringify(p.connectors.slice(previos.length)).length;
    if (JSON.stringify(modelWithBoxes(p.boxes)).length + conectoresNuevos > MODEL_MAX_CHARS) {
      notify({
        tone: 'warning',
        title: t('slides.msg.pasteFailed'),
        description: t('slides.msg.dupeFailed.detail'),
      });
      return;
    }
    ponerCajas(p.boxes, p.connectors, p.ids);
  };

  /** Deja esas cajas y conectores en el objetivo de edición, y elegidas las de `ids`. */
  const ponerCajas = (
    boxes: SlideBox[],
    connectors: SlideConnector[],
    ids: readonly string[],
  ): void => {
    const cur = stateRef.current;
    const antes = cur.model;
    if (cur.editingMaster) {
      applyBoxes(() => boxes);
    } else {
      apply({
        slides: cur.model.slides.map((s, i) => {
          if (i !== cur.active) return s;
          const ns: Slide = { ...s, boxes };
          if (connectors.length > 0) ns.connectors = connectors;
          else delete ns.connectors;
          return ns;
        }),
      });
    }
    if (stateRef.current.model === antes) return; // rechazado (diapositiva protegida)
    const [primera, ...resto] = ids;
    if (!primera) return;
    if (resto.length > 0) setExtraTrasPegar(resto);
    setSelBox(primera);
    setSelConn(null);
    setEditBox(null);
    stateRef.current = { ...stateRef.current, selBox: primera, extraSel: resto };
    stageRef.current?.focus();
  };

  /** Ctrl+D: duplica la selección en la misma diapositiva (desplazada). */
  const duplicarCajas = (): void => {
    const r = recorteDeSeleccion();
    if (r) pegarCajas(r);
  };

  /** Texto plano de un recorte (pegar cajas dentro de una caja en edición pega su texto).
   *  DOMParser no ejecuta nada: solo se lee `textContent`. */
  const textoDeRecorte = (r: RecorteDiapos): string =>
    r.boxes
      .map((b) =>
        (new DOMParser().parseFromString(b.html, 'text/html').body.textContent ?? '').trim(),
      )
      .filter((x) => x !== '')
      .join('\n');

  /** ¿El foco está en el escenario o en el marco de una caja (no en un texto en edición)? */
  const focoEnEscenario = (el: HTMLElement | null): boolean =>
    !!el &&
    (el === stageRef.current ||
      (el.dataset['boxframe'] !== undefined && !!stageRef.current?.contains(el)));
  /** ¿El foco está en una caja de texto en edición del escenario? */
  const focoEnTexto = (el: HTMLElement | null): boolean =>
    !!el && el.dataset['slidebox'] !== undefined && !!stageRef.current?.contains(el);

  const onCopiarCajas = (e: ClipboardEvent, cortar: boolean): void => {
    const el = document.activeElement as HTMLElement | null;
    if (!focoEnEscenario(el) || !e.clipboardData) return; // texto en edición: lo nativo
    const r = recorteDeSeleccion();
    if (!r) return;
    e.preventDefault();
    e.clipboardData.setData('text/plain', serializarRecorte(r));
    // En solo lectura cortar es copiar: lo que se lee se puede llevar, no quitar.
    if (cortar && !stateRef.current.ctx.soloLectura) removeBoxes(r.boxes.map((b) => b.id));
  };

  const onPegarCajas = (e: ClipboardEvent): void => {
    const el = document.activeElement as HTMLElement | null;
    const r = leerRecorte(e.clipboardData?.getData('text/plain') ?? '');
    if (!r) return; // otro contenido: lo de siempre
    if (focoEnTexto(el)) {
      // Dentro de un texto se pega texto, nunca cajas (ni su JSON).
      e.preventDefault();
      document.execCommand('insertText', false, textoDeRecorte(r));
      return;
    }
    if (!focoEnEscenario(el)) return;
    e.preventDefault();
    pegarCajas(r);
  };

  const portapapelesRef = useUltimo({ onCopiarCajas, onPegarCajas });
  useEffect(() => {
    const copiar = (e: ClipboardEvent): void => portapapelesRef.current.onCopiarCajas(e, false);
    const cortar = (e: ClipboardEvent): void => portapapelesRef.current.onCopiarCajas(e, true);
    const pegar = (e: ClipboardEvent): void => portapapelesRef.current.onPegarCajas(e);
    document.addEventListener('copy', copiar);
    document.addEventListener('cut', cortar);
    document.addEventListener('paste', pegar);
    return () => {
      document.removeEventListener('copy', copiar);
      document.removeEventListener('cut', cortar);
      document.removeEventListener('paste', pegar);
    };
  }, [portapapelesRef]);

  /* ----- organizar objetos (fase Slides-Organizar) ----- */

  /** Desplaza el conjunto `ids` como bloque (grupo/multiselección) por dx/dy en %,
   *  topando su envolvente al lienzo para que no se salga ni se descuadre. */
  const nudgeSet = (ids: readonly string[], dx: number, dy: number): void => {
    if (ids.length === 0) return;
    const set = new Set(ids);
    const targets = editTargetBoxes().filter((b) => set.has(b.id));
    const bx = boundingBox(targets);
    const limites = calcularLimitesArrastre(bx);
    const {
      dx: cdx,
      dy: cdy,
      nuevasPosiciones,
    } = calcularArrastre(targets, dx, dy, limites.min, limites.max);
    if (cdx === 0 && cdy === 0) return;
    const at = new Map(nuevasPosiciones.map((b) => [b.id, b]));
    applyBoxes(
      (boxes) =>
        boxes.map((b) => (at.has(b.id) ? { ...b, x: at.get(b.id)!.x, y: at.get(b.id)!.y } : b)),
      true,
      `mover:${ids.join()}`,
    );
  };

  /** Une, resta… las formas elegidas. Manda la primera que se eligió, como en PowerPoint. */
  const combinarFormas = (op: Combinacion, ids: readonly string[]): void => {
    const cur = stateRef.current;
    const antes = editTargetBoxes();
    const orden = cur.selBox === null ? ids : [cur.selBox, ...ids];
    const r = combinarCajas(antes, orden, op, stageHeight(cur.model.size), () =>
      crypto.randomUUID(),
    );
    if (!r) return;
    const quedan = new Set(r.boxes.map((b) => b.id));
    const quitadas = new Set(antes.map((b) => b.id).filter((id) => !quedan.has(id)));
    ponerCajas(r.boxes, reanclarConectores(editTargetConnectors(), quitadas, r.ids[0]!), r.ids);
  };

  /** Ejecuta un comando de organización sobre la selección EFECTIVA (grupos
   *  expandidos). La lógica pura vive en slides/organize.ts. */
  const organize = (op: string): void => {
    const ids = effSelIds();
    if (ids.length === 0) return;
    if (op === 'group') {
      // Agrupa la selección (mín. 2); el groupId nuevo lo genera el cliente.
      applyBoxes((boxes) => groupBoxes(boxes, ids, crypto.randomUUID()));
    } else if (op === 'ungroup') {
      applyBoxes((boxes) => ungroupBoxes(boxes, ids));
    } else if (Z_OPS[op]) {
      applyBoxes((boxes) => reorderZ(boxes, ids, Z_OPS[op]!));
    } else if (ALIGN_OPS[op]) {
      // Con ≥2 cajas, respecto al conjunto; con 1, respecto al lienzo.
      const ref: AlignRef = ids.length >= 2 ? 'selection' : 'canvas';
      applyBoxes((boxes) => alignBoxes(boxes, ids, ALIGN_OPS[op]!, ref));
    } else if (op === 'dist-h') {
      applyBoxes((boxes) => distributeBoxes(boxes, ids, 'h'));
    } else if (op === 'dist-v') {
      applyBoxes((boxes) => distributeBoxes(boxes, ids, 'v'));
    } else if (GIRO_OPS[op] !== undefined) {
      applyBoxes((boxes) => girarCajas(boxes, ids, GIRO_OPS[op]!));
    } else if (op === 'flip-h' || op === 'flip-v') {
      applyBoxes((boxes) => voltearCajas(boxes, ids, op === 'flip-h' ? 'h' : 'v'));
    } else if (MERGE_OPS[op]) {
      combinarFormas(MERGE_OPS[op], ids);
    } else if (TAMANO_OPS[op] && stateRef.current.selBox !== null) {
      const ref = stateRef.current.selBox;
      applyBoxes((boxes) => igualarTamano(boxes, ids, ref, TAMANO_OPS[op]!));
    }
  };

  /* Publica el resumen de la selección para los comandos «Organizar» del ribbon. */
  useEffect(() => {
    const idSet = new Set(expandGroups(editBoxes, selBox ? [selBox, ...extraSel] : []));
    publicarSeleccion({
      count: idSet.size,
      hasGroup: editBoxes.some((b) => idSet.has(b.id) && b.groupId !== undefined),
      canFlip: editBoxes.some((b) => idSet.has(b.id) && seVoltea(b)),
      canMerge: editBoxes.filter((b) => idSet.has(b.id) && seCombina(b)).length > 1,
      box: selBox,
    });
  }, [selBox, extraSel, model, editingMaster, active, editBoxes]);
  useEffect(
    () => () => {
      publicarSeleccion({ count: 0, hasGroup: false, canFlip: false, canMerge: false, box: null });
      publicarTamano(undefined);
    },
    [],
  );

  /* Publica el tamaño del lienzo para el control «Tamaño de diapositiva» del ribbon. */
  useEffect(() => {
    publicarTamano(model.size);
  }, [model.size]);

  /* Y las diapositivas, para «Descargar las notas del orador» del menú Archivo. */
  useEffect(() => {
    publicarDiapositivas(model.slides);
    return () => publicarDiapositivas([]);
  }, [model.slides]);

  const ponerAlt = (id: string, alt: string, persist: boolean): void =>
    applyBoxes((boxes) => boxes.map((b) => (b.id === id ? conAlt(b, alt) : b)), persist);

  /** Va a una diapositiva por su id, con esa caja elegida; false si ya no está. */
  const irADiapo = (id: string, caja: string | null = null): boolean => {
    const i = stateRef.current.model.slides.findIndex((s) => s.id === id);
    if (i < 0) return false;
    if (stateRef.current.editingMaster) exitMaster();
    setActive(i);
    setEditBox(null);
    selectOnly(caja);
    return true;
  };

  /* Y el comprobador de accesibilidad, para su panel. */
  const irAAviso = (a: Aviso): void => {
    if (a.patron) {
      if (a.diapo !== '' && !layoutDefs.some((l) => l.id === a.diapo)) return;
      enterMaster();
      setEditingLayout(a.diapo || null);
      selectOnly(a.caja ?? null);
    } else if (!irADiapo(a.diapo, a.caja)) return;
    if (a.tipo === 'sinSubtitulos') setBottom('subs');
    if (a.tipo === 'sinAlternativa') {
      // El campo sale con la caja elegida: en la mini-barra o, en un teléfono, en el panel del
      // objeto.
      const enPanel = window.matchMedia('(max-width: 767px)').matches;
      if (enPanel) setBottom('object');
      window.setTimeout(() => {
        const campos = document.querySelectorAll<HTMLInputElement>('[data-campo-alt]');
        campos[enPanel ? campos.length - 1 : 0]?.focus();
      }, 0);
    }
  };
  const vista = (): Vista => ({
    aspecto: slideVisuals,
    alto: stageHeight(stateRef.current.model.size),
    pixeles: pixelesDe,
  });
  const corregirAccesibilidad = (a: Aviso): void => {
    const cambio = corregirAviso(stateRef.current.model, a, vista());
    if (cambio && !ctx.soloLectura) apply(cambio);
  };
  /** Dónde está lo de un aviso, y su caja. */
  const sitioDeAviso = (a: Aviso): [string, SlideBox | undefined] => {
    const { master, slides } = stateRef.current.model;
    const l = a.patron && a.diapo ? master?.layouts?.find((x) => x.id === a.diapo) : undefined;
    const n = slides.findIndex((s) => s.id === a.diapo);
    const cajas = l ? layoutEditBoxes(l) : a.patron ? master?.boxes : slides[n]?.boxes;
    const patron = l ? t('slides.layout.newName', { n: l.name }) : t('slides.master.aria');
    return [
      a.patron ? patron : t('slides.number', { n: n + 1 }),
      cajas?.find((b) => b.id === a.caja),
    ];
  };
  useEffect(() => {
    publicarRevisor({
      revisar: () =>
        revisarDiapos(stateRef.current.model, vista()).map((a) => {
          const [donde, b] = sitioDeAviso(a);
          const que = a.texto || (b ? boxLabel(t, b) : '');
          return { ...a, nombre: que === '' ? donde : `${donde}: ${que}` };
        }),
      ir: irAAviso,
      corregir: corregirAccesibilidad,
    });
    return () => publicarRevisor(null);
  });

  /* Y los diseños vigentes, para el selector «Disposición» del ribbon. */
  useEffect(() => {
    publicarDisenos(layoutDefs.map((l) => ({ id: l.id, name: l.name })));
    return () => publicarDisenos([]);
  }, [layoutDefs]);

  /* Metadatos ligeros de la diapositiva activa para la hoja de formato móvil. */
  const activeSlideMeta = model.slides[active];
  useEffect(() => {
    publicarMetaDiapos({
      theme: model.theme ?? '',
      background: activeSlideMeta?.bg ?? 'transparent',
      transition: activeSlideMeta?.transition ?? 'none',
      hidden: activeSlideMeta?.hidden === true,
      notesOpen: bottom === 'notes',
      slideCount: model.slides.length,
      activeIndex: active,
      painter: pincel !== null,
      objectOpen: bottom === 'object',
      rehearsed: hayEnsayo(model.slides),
      skipsHidden: hiddenMask(model.slides).includes(true),
      backgroundImage: activeSlideMeta?.bgImage !== undefined,
    });
  }, [
    model.theme,
    active,
    activeSlideMeta?.bg,
    activeSlideMeta?.transition,
    activeSlideMeta?.hidden,
    activeSlideMeta?.bgImage,
    bottom,
    pincel,
    model.slides,
  ]);

  /* ----- registro de comandos de la pestaña InicioSlides ----- */

  // El ribbon conserva un único handler global. La ref evita reinstalarlo en
  // cada render y garantiza que cada comando use las acciones vigentes.
  const commandActionsRef = useUltimo({
    addChartBox,
    addConnector,
    addImageBox,
    addMediaBox,
    addShapeBox,
    addSlide,
    addTextBox,
    anadirEcuacion,
    deleteSlide,
    duplicateSlide,
    iaFill,
    insertarBloque,
    irADiapo,
    addSmartArtBox,
    applyLayout,
    bloqueadoPorDiseno,
    enterMaster,
    nombrarSeccion,
    organize,
    setBottom,
    setSlideBg,
    setSlideSize,
    setTheme,
    setTransition,
    startPresentation,
    toggleHidden,
    alternarPincel,
    setSlideBgImage,
  });

  useEffect(() => {
    const run = (cmd: SlidesCommand, value?: string): void => {
      const {
        addChartBox,
        addConnector,
        addImageBox,
        addMediaBox,
        addShapeBox,
        addSlide,
        iaFill,
        insertarBloque,
        addSmartArtBox,
        applyLayout,
        bloqueadoPorDiseno,
        enterMaster,
        nombrarSeccion,
        organize,
        setBottom,
        setSlideSize,
        startPresentation,
        alternarPincel,
      } = commandActionsRef.current;
      if (bloqueadoPorDiseno(cmd)) return;
      if (cmd === 'nueva') addSlide();
      else if (cmd === 'iafill' && value) iaFill(value);
      else if (cmd === 'bloque' && value) insertarBloque(value);
      else if (cmd === 'patron') enterMaster();
      else if (cmd === 'reutilizar') setReutilizando(true);
      else if (cmd === 'seccion') void nombrarSeccion();
      else if (cmd === 'tamano') setSlideSize(value);
      else if (cmd === 'presentar') startPresentation(value);
      else if (cmd === 'formatPainter') alternarPincel();
      else if (cmd === 'objeto') setBottom((b) => (b === 'object' ? null : 'object'));
      else if (cmd === 'grafico') addChartBox();
      else if (cmd === 'imagen' && value) addImageBox(value);
      else if (cmd === 'media' && value) addMediaBox(value);
      else if (cmd === 'forma' && formaDe(value)) addShapeBox(value as SlideShape);
      else if (cmd === 'smartart' && value && SMARTART_IDS.has(value as SmartArtLayout))
        addSmartArtBox(value as SmartArtLayout);
      else if (cmd === 'organizar' && value) organize(value);
      else if (cmd === 'conector') addConnector(value ?? 'straight');
      else if (cmd === 'disposicion' && value) applyLayout(value);
    };
    const runMobile = (action: SlidesMobileAction, value?: string): void => {
      const a = commandActionsRef.current;
      if (action === 'duplicar') a.duplicateSlide();
      else if (action === 'ocultar') a.toggleHidden();
      else if (action === 'eliminar') void a.deleteSlide();
      else if (action === 'ir' && value !== undefined) a.irADiapo(value);
      else if (action === 'cajaTexto') a.addTextBox();
      else if (action === 'ecuacion' && value) a.anadirEcuacion(value);
      else if (action === 'notas') a.setBottom((b) => (b === 'notes' ? null : 'notes'));
      else if (action === 'tema' && value !== undefined) a.setTheme(value);
      else if (action === 'fondo' && value !== undefined) a.setSlideBg(value);
      else if (action === 'imagenFondo') {
        if (value === 'elegir') fondoRef.current?.click();
        else a.setSlideBgImage(undefined);
      } else if (action === 'transicion' && value) a.setTransition(transicionDe(value));
    };
    registrarComandosDeDiapos(run);
    registrarAccionesMovilDeDiapos(runMobile);
    return () => {
      if (esManejadorDeDiapos(run)) registrarComandosDeDiapos(null);
      if (esManejadorMovilDeDiapos(runMobile)) registrarAccionesMovilDeDiapos(null);
    };
  }, [commandActionsRef]);

  /* ----- buscar y reemplazar (buscar.ts) -----
   * El panel pide y el lienzo enseña: va a la diapositiva, elige la caja —o abre las notas—
   * y resalta las letras. Lo reemplazado es un paso de deshacer, sean una o quinientas. */
  const buscarRef = useRef<{ q: string; opts: MatchOptions; hallazgos: Hallazgo[] }>({
    q: '',
    opts: {},
    hallazgos: [],
  });
  /** El hallazgo a la vista; null sin búsqueda. */
  const [hallado, setHallado] = useState<{ de: Hallazgo[]; i: number } | null>(null);
  const buscarAhora = (): Hallazgo[] =>
    buscarEnDiapos(stateRef.current.model.slides, buscarRef.current.q, buscarRef.current.opts);
  const irAHallazgo = (i: number): void => {
    const h = buscarRef.current.hallazgos[i];
    if (!h) return;
    if (stateRef.current.editingMaster) exitMaster();
    setActive(h.slide);
    setEditBox(null);
    setSelBox(h.box ?? null);
    setSelConn(null);
    if (h.box === undefined) setBottom('notes');
    setHallado({ de: buscarRef.current.hallazgos, i });
  };
  /** Los que se pueden cambiar: lo bloqueado se queda como está para quien no puede. */
  const cambiables = (hallazgos: readonly Hallazgo[]): Hallazgo[] => {
    const m = stateRef.current.model;
    if (!m.protect || esPropietario() || claveRef.current !== '') return [...hallazgos];
    return hallazgos.filter(
      (h) =>
        !diapoBloqueada(m, m.slides[h.slide]?.id ?? '') &&
        !(h.box !== undefined && cajaBloqueada(m, h.box)),
    );
  };
  const avisarBloqueados = (): void =>
    void notify({ tone: 'warning', title: t('slides.find.locked') });
  const buscarAccionesRef = useUltimo({
    find: (q: string, opts: MatchOptions): number => {
      buscarRef.current = { q, opts, hallazgos: [] };
      const hallazgos = buscarAhora();
      buscarRef.current.hallazgos = hallazgos;
      setHallado(hallazgos.length > 0 ? { de: hallazgos, i: 0 } : null);
      return hallazgos.length;
    },
    goTo: irAHallazgo,
    where: (i: number): string => {
      const h = buscarRef.current.hallazgos[i];
      if (!h) return '';
      const n = t('slides.number', { n: h.slide + 1 });
      return h.box === undefined ? `${n} · ${t('slides.notes')}` : n;
    },
    replace: (i: number, por: string): number => {
      const st = buscarRef.current;
      const frescos = buscarAhora();
      const h = frescos[i];
      const vieja = !mismoHallazgo(h, st.hallazgos[i]);
      st.hallazgos = frescos;
      // No se escribe con una búsqueda vieja: primero se enseña la nueva.
      if (stateRef.current.ctx.soloLectura || vieja || !h) return 0;
      if (cambiables([h]).length === 0) {
        avisarBloqueados();
        return (i + 1) % frescos.length;
      }
      const { slides } = stateRef.current.model;
      const orden = ordenDeLugares(slides);
      apply({ slides: reemplazarEnDiapos(slides, [h], por) });
      st.hallazgos = buscarAhora();
      return siguienteHallazgo(st.hallazgos, h, por.length, orden);
    },
    replaceAll: (por: string): void => {
      const st = buscarRef.current;
      const todos = buscarAhora();
      const suyos = cambiables(todos);
      if (stateRef.current.ctx.soloLectura) return;
      if (suyos.length > 0)
        apply({ slides: reemplazarEnDiapos(stateRef.current.model.slides, suyos, por) });
      if (suyos.length < todos.length) avisarBloqueados();
      st.hallazgos = buscarAhora();
    },
  });
  useEffect(() => {
    setSearchTarget({
      find: (q, opts) => buscarAccionesRef.current.find(q, opts),
      count: () => buscarRef.current.hallazgos.length,
      goTo: (i) => buscarAccionesRef.current.goTo(i),
      where: (i) => buscarAccionesRef.current.where(i),
      replace: (i, por) => buscarAccionesRef.current.replace(i, por),
      replaceAll: (por) => buscarAccionesRef.current.replaceAll(por),
      editable: () => !stateRef.current.ctx.soloLectura,
    });
    return () => setSearchTarget(null);
  }, [buscarAccionesRef, stateRef]);
  /* El resaltado va por la API del navegador y no en el HTML, que es el modelo. */
  useEffect(() => {
    const rango = (h: Hallazgo): Range[] => {
      const el =
        h.slide === active && h.box !== undefined && h.item === undefined
          ? stageRef.current?.querySelector<HTMLElement>(`[data-slidebox="${h.box}"]`)
          : null;
      const r = el && rangoEn(el, h.desde, h.hasta);
      return r ? [r] : [];
    };
    const actual = hallado?.de[hallado.i];
    setEditorHighlight('sytue-search', hallado?.de.flatMap(rango) ?? []);
    setEditorHighlight('sytue-search-active', actual ? rango(actual) : []);
  }, [hallado, active, model]);
  useEffect(
    () => () => {
      setEditorHighlight('sytue-search', []);
      setEditorHighlight('sytue-search-active', []);
    },
    [],
  );

  /* ----- medición del hueco del escenario ----- */

  useEffect(() => {
    const el = areaRef.current;
    if (!el) return;
    const measure = (): void => setArea({ w: el.clientWidth, h: el.clientHeight });
    measure();
    const ro = new ResizeObserver(measure);
    ro.observe(el);
    return () => ro.disconnect();
  }, []);

  /* ----- carga por época (contrato §7): parse inválido → modelo vacío + toast ----- */

  const loadRef = useUltimo({ content: ctx.content, notify });

  useEffect(() => {
    const latest = loadRef.current;
    let next = emptySlidesModel(t);
    if (latest.content) {
      try {
        const parsed = JSON.parse(latest.content) as SlidesModel | null;
        originalRef.current = parsed && Array.isArray(parsed.slides) ? parsed : null;
        const saneado = sanearModelo(parsed);
        if (saneado) {
          next = saneado;
        } else {
          latest.notify({
            tone: 'warning',
            title: t('slides.msg.readFailed'),
            description: t('slides.msg.readFailed.detail'),
          });
        }
      } catch {
        latest.notify({
          tone: 'warning',
          title: t('slides.msg.readFailed'),
          description: t('slides.msg.readFailed.detail'),
        });
      }
    }
    inicioGestoRef.current = null; // el gesto a medias era sobre lo de antes
    // Con un cambio de otra persona se sigue en la diapositiva en que se estaba.
    const { model: antes, active: estaba } = stateRef.current;
    const sigue = next.slides.findIndex((s) => s.id === antes.slides[estaba]?.id);
    setModel(next);
    setActive(Math.max(0, sigue));
    setSelBox(null);
    setSelConn(null);
    setEditBox(null);
    setEditingMaster(false);
    setEditingLayout(null);
    // `t` entra por el modelo vacío, que ahora nombra la primera diapositiva en
    // el idioma de la sesión.
  }, [ctx.contentEpoch, t, loadRef, stateRef]);

  /* ----- estadísticas (§7.2) y limpieza del root de exec ----- */

  const reportStats = ctx.reportStats;
  useEffect(() => {
    reportStats({ pages: model.slides.length, page: active + 1 });
  }, [model.slides.length, active, reportStats]);

  const dejarEcuacionesRef = useRef<(() => void) | null>(null);
  useEffect(
    () => () => {
      setEditorRoot(null);
      dejarEcuacionesRef.current?.();
    },
    [],
  );

  const slideOrderPanel = useRef<HTMLDivElement>(null);
  // La mini-barra de insertar se desliza en una ventana estrecha: lo que no cabe lo dice
  // el difuminado de la casa (lib/scrollX), y no un botón cortado a tijera en el canto.
  const miniBarra = useScrollRestante<HTMLDivElement>();
  const secciones = seccionesDe(model.slides);
  // Plegar es de cada uno y de esta sesión: no se guarda en el documento.
  const [plegadas, setPlegadas] = useState<ReadonlySet<string>>(new Set());
  const plegarSeccion = (id: string): void =>
    setPlegadas((p) => {
      const q = new Set(p);
      if (!q.delete(id)) q.add(id);
      return q;
    });
  const moverLaSeccion = (i: number, paso: -1 | 1): void => {
    const cur = stateRef.current;
    const act = cur.model.slides[cur.active]?.id;
    const slides = moverSeccion(cur.model.slides, i, paso);
    if (slides === cur.model.slides) return;
    apply({ slides });
    setActive(
      Math.max(
        0,
        slides.findIndex((s) => s.id === act),
      ),
    );
  };
  // Ir a una diapositiva de una sección plegada (con el teclado, al moverla, al presentar) la
  // despliega; plegar la de la activa, no.
  const idActiva = model.slides[active]?.id;
  const seccionActivaRef = useUltimo(
    model.slides[secciones.findLast((x) => x.desde <= active)?.desde ?? -1]?.id,
  );
  useEffect(() => {
    const id = seccionActivaRef.current;
    if (id) setPlegadas((p) => (p.has(id) ? new Set([...p].filter((x) => x !== id)) : p));
  }, [idActiva, seccionActivaRef]);

  const slideOrder = useListReorder({
    ids: model.slides.map((s) => s.id),
    container: () => slideOrderPanel.current,
    axis: 'auto',
    onReorder: moveSlideTo,
  });

  /* ----- arrastre de asas (Pointer Events con setPointerCapture, §7.2) ----- */

  const dragRef = useRef<{
    boxId: string; // caja bajo el puntero
    mode: 'mover' | 'redimensionar' | 'girar';
    x0: number;
    y0: number;
    /** Cajas que se mueven o giran (grupo/multiselección); al redimensionar, solo `boxId`. */
    origs: { id: string; x: number; y: number; w: number; h: number; rot?: number }[];
    /** Girar: centro en pantalla de la caja del asa y ángulo del puntero al empezar. */
    centro?: { x: number; y: number };
    ang0?: number;
    /** Topes del desplazamiento (mover): la envolvente del conjunto no sale del lienzo. */
    min: { x: number; y: number };
    max: { x: number; y: number };
  } | null>(null);
  /** Guías inteligentes visibles durante el arrastre: solo de vista, nunca en el modelo. */
  const [guias, setGuias] = useState<Guia[]>([]);

  /** Contexto de las guías: las cajas que no se arrastran, ~6 px de pantalla de
   *  tolerancia en cada eje y Alt para soltar sin ajuste (como Slides/Keynote). */
  const contextoGuias = (e: PointerEvent, quietas: readonly { id: string }[]): ContextoGuias => {
    const s = stateRef.current.scale;
    const ids = new Set(quietas.map((q) => q.id));
    return {
      otros: editTargetBoxes().filter((b) => !ids.has(b.id)),
      tolerancia: {
        x: (TOLERANCIA_GUIA_PX / (STAGE_W * s)) * 100,
        y: (TOLERANCIA_GUIA_PX / (stateRef.current.sh * s)) * 100,
      },
      sinAjuste: e.altKey,
    };
  };

  const snapRect = (
    b: SlideBox,
  ): { id: string; x: number; y: number; w: number; h: number; rot?: number } => ({
    id: b.id,
    x: b.x,
    y: b.y,
    w: b.w,
    h: b.h,
    rot: giroDe(b),
  });

  /** Selección efectiva que arrastra la caja bajo el puntero: la multiselección o el
   *  grupo si la caja pertenece; si no, ella sola. */
  const cajasDelArrastre = (box: SlideBox): SlideBox[] => {
    const boxesNow = editTargetBoxes();
    const base = isSelected(box.id) ? explicitSel() : [box.id];
    const moving = new Set(expandGroups(boxesNow, base));
    moving.add(box.id); // la caja bajo el puntero siempre se mueve
    return boxesNow.filter((b) => moving.has(b.id));
  };

  const onHandleDown = (
    e: PointerEvent,
    box: SlideBox,
    mode: 'mover' | 'redimensionar' | 'girar',
  ): void => {
    e.preventDefault();
    e.stopPropagation();
    const handle = e.currentTarget as HTMLElement;
    handle.setPointerCapture(e.pointerId);
    if (mode === 'girar') {
      /* El centro de la envolvente en pantalla ES el de la caja (gira sobre él), así
       * vale con la caja ya girada y con el lienzo escalado. Cada caja de la selección
       * gira lo mismo, cada una sobre su centro (como PowerPoint). */
      const r = handle.parentElement!.getBoundingClientRect();
      const centro = { x: r.left + r.width / 2, y: r.top + r.height / 2 };
      dragRef.current = {
        boxId: box.id,
        mode,
        x0: e.clientX,
        y0: e.clientY,
        origs: cajasDelArrastre(box).map(snapRect),
        min: { x: 0, y: 0 },
        max: { x: 0, y: 0 },
        centro,
        ang0: anguloDelPuntero(centro, { x: e.clientX, y: e.clientY }),
      };
      return;
    }
    if (mode === 'redimensionar') {
      // Redimensionar afecta solo a la caja bajo el puntero (sin escalado de grupo).
      dragRef.current = {
        boxId: box.id,
        mode,
        x0: e.clientX,
        y0: e.clientY,
        origs: [snapRect(box)],
        min: { x: 0, y: 0 },
        max: { x: 0, y: 0 },
      };
      return;
    }
    // Mover: conjunto efectivo (multiselección/grupo si la caja pertenece), topado por su envolvente.
    const origs = cajasDelArrastre(box).map(snapRect);
    const bx = boundingBox(origs);
    const limites = calcularLimitesArrastre(bx);
    dragRef.current = {
      boxId: box.id,
      mode,
      x0: e.clientX,
      y0: e.clientY,
      origs,
      min: limites.min,
      max: limites.max,
    };
  };

  const onHandleMove = (e: PointerEvent): void => {
    const drag = dragRef.current;
    if (!drag) return;
    const s = stateRef.current.scale;
    const dxRaw = ((e.clientX - drag.x0) / (STAGE_W * s)) * 100;
    const dyRaw = ((e.clientY - drag.y0) / (stateRef.current.sh * s)) * 100;
    if (drag.mode === 'girar') {
      const ancla = drag.origs.find((o) => o.id === drag.boxId) ?? drag.origs[0]!;
      const delta =
        anguloDelPuntero(drag.centro!, { x: e.clientX, y: e.clientY }) - (drag.ang0 ?? 0);
      // Con Mayús, la caja del asa queda en múltiplos de 15° y las demás giran lo mismo.
      const g0 = ancla.rot ?? 0;
      const g = e.shiftKey ? Math.round((g0 + delta) / PASO_GIRO) * PASO_GIRO : g0 + delta;
      const at = new Map(drag.origs.map((o) => [o.id, o]));
      applyBoxes(
        (boxes) =>
          boxes.map((b) => {
            const o = at.get(b.id);
            return o ? conGiro(b, (o.rot ?? 0) + g - g0) : b;
          }),
        false,
      );
    } else if (drag.mode === 'mover') {
      // Un solo delta topado ⇒ el conjunto conserva sus posiciones relativas.
      const { nuevasPosiciones, guias: g } = moverConGuias(
        drag.origs,
        dxRaw,
        dyRaw,
        drag.min,
        drag.max,
        contextoGuias(e, drag.origs),
      );
      setGuias(g);
      const at = new Map(nuevasPosiciones.map((o) => [o.id, { x: o.x, y: o.y }]));
      applyBoxes((boxes) => boxes.map((b) => ({ ...b, ...at.get(b.id) })), false);
    } else {
      const o = drag.origs[0]!;
      /* Girada, el arrastre se lleva a los ejes de la caja y la esquina opuesta se queda
       * quieta (girar.ts); sin giro, el redimensionado de siempre con su tope al borde. */
      const dim = o.rot
        ? redimensionarGirada(
            o,
            (e.clientX - drag.x0) / s,
            (e.clientY - drag.y0) / s,
            STAGE_W,
            stateRef.current.sh,
          )
        : redimensionarConGuiasVista(e, o, dxRaw, dyRaw);
      applyBoxes(
        (boxes) =>
          boxes.map((b) =>
            b.id === drag.boxId ? { ...b, x: dim.x, y: dim.y, w: dim.w, h: dim.h } : b,
          ),
        false,
      );
    }
  };

  /** Redimensionado sin giro con guías; pinta las guías y devuelve la caja. */
  const redimensionarConGuiasVista = (
    e: PointerEvent,
    o: { id: string; x: number; y: number; w: number; h: number },
    dxRaw: number,
    dyRaw: number,
  ): { x: number; y: number; w: number; h: number } => {
    const r = redimensionarConGuias(o, dxRaw, dyRaw, contextoGuias(e, [o]));
    setGuias(r.guias);
    return r.rect;
  };

  const onHandleUp = (): void => {
    if (!dragRef.current) return;
    dragRef.current = null;
    setGuias([]);
    // Un único commit al soltar (el autosave ya viene con debounce), y un único paso.
    consolidar(stateRef.current.model);
  };

  /* ----- edición de texto en cajas ----- */

  const boxEl = (boxId: string): HTMLElement | null =>
    stageRef.current?.querySelector<HTMLElement>(`[data-slidebox="${boxId}"]`) ?? null;

  const startEditBox = (boxId: string): void => {
    setSelBox(boxId);
    setEditBox(boxId);
    const el = boxEl(boxId);
    if (el) escribirAlFinal(el); // una forma aún no tiene dónde: lo hace el efecto de abajo
  };

  const escribirAlFinal = (el: HTMLElement): void => {
    el.focus();
    const range = document.createRange();
    range.selectNodeContents(el);
    range.collapse(false); // caret al final
    const s = window.getSelection();
    s?.removeAllRanges();
    s?.addRange(range);
  };

  /* El texto de una forma solo se puede escribir mientras se escribe: el resto del tiempo su
   * cuerpo la arrastra. Aparece al empezar, y entonces se le da el foco. */
  useLayoutEffect(() => {
    if (editBox === null) return;
    const el = stageRef.current?.querySelector<HTMLElement>(`[data-slidebox="${editBox}"]`);
    if (el && document.activeElement !== el) escribirAlFinal(el);
    // eslint-disable-next-line react-hooks/exhaustive-deps -- solo al empezar a escribir en otra caja
  }, [editBox]);

  /* ponytail: el texto se consolida al salir de la caja (blur/Escape), no por
   * tecla: reescribir __html por tecla mataría el caret. El autosave llega con
   * el commit y las miniaturas se refrescan entonces. */
  const commitBoxHtml = (boxId: string, el: HTMLElement): void => {
    const b = findEditBox(boxId);
    if (!b || !textoPendiente(b, el)) return;
    // De una forma en la que no se ha escrito nada no se guarda el párrafo con que se empieza.
    const html = b.kind === 'shape' && textoLlano(el.innerHTML) === '' ? '' : el.innerHTML;
    if (html !== b.html) patchBox(boxId, { html }, true);
  };

  /* El deshacer de la cabecera y de los atajos: el de la presentación, salvo mientras se
   * escribe en una caja algo que aún no se ha guardado (ese es del navegador). */
  const escribiendo = (): boolean => {
    const el = document.activeElement as HTMLElement | null;
    const id = el?.dataset['slidebox'];
    const b = id === undefined || !stageRef.current?.contains(el) ? undefined : findEditBox(id);
    return !!el && !!b && textoPendiente(b, el);
  };
  const deshacerRef = useUltimo({ moverHistorial, escribiendo, presenting });
  useEffect(() => {
    setDeshacerPropio({
      suyo: () => !deshacerRef.current.escribiendo(),
      puede: (adelante) => puedeMover(historialRef.current, adelante),
      mover: (adelante) => deshacerRef.current.moverHistorial(adelante),
    });
    /* En la ventana y no en el escenario: tras usar la cinta, el carril o un panel el foco
     * se queda allí, y Ctrl+Z tiene que seguir valiendo. Un campo de texto tiene el suyo. */
    const alPulsar = (e: KeyboardEvent): void => {
      const adelante = teclaDeshacer(e);
      const en = e.target as HTMLElement | null;
      if (adelante === null || e.defaultPrevented || deshacerRef.current.presenting !== null)
        return;
      const campo = en?.closest?.('input, textarea, select, [contenteditable="true"]');
      const caja = campo as HTMLElement | null | undefined;
      if (caja && !caja.dataset['slidebox']) return;
      if (en?.closest?.('[role="dialog"]')) return;
      if (deshacerRef.current.escribiendo()) {
        // Las herramientas de tabla tocan el DOM a mano: el navegador no las sabe deshacer.
        if (caja && moverHistoria(caja, adelante)) e.preventDefault();
        return;
      }
      if (!puedeMover(historialRef.current, adelante)) return;
      e.preventDefault();
      deshacerRef.current.moverHistorial(adelante);
    };
    window.addEventListener('keydown', alPulsar);
    return () => {
      window.removeEventListener('keydown', alPulsar);
      setDeshacerPropio(null);
    };
  }, [deshacerRef]);

  const onStageFocusIn = (e: FocusEvent): void => {
    const el = e.target as HTMLElement;
    const id = el.dataset['slidebox'];
    if (!id) return;
    setEditorRoot(el); // Inicio/exec formatean texto dentro de la caja (§7)
    dejarEcuacionesRef.current?.();
    dejarEcuacionesRef.current = atenderEcuaciones(el);
    setSelBox(id);
    setEditBox(id);
  };

  const onStageFocusOut = (e: FocusEvent): void => {
    const el = e.target as HTMLElement;
    const id = el.dataset['slidebox'];
    if (!id) return;
    commitBoxHtml(id, el);
    // La cinta y el cuadro de la ecuación se llevan el foco un momento, y vuelve a esta caja y a su
    // cursor: el texto de una forma solo existe para escribir mientras se escribe en ella.
    if (
      stateRef.current.ctx.ui.ecuacion ||
      (e.relatedTarget instanceof Element && e.relatedTarget.closest('[data-ribbon]'))
    )
      return;
    setEditBox((prev) => (prev === id ? null : prev));
  };

  const onStageKeyDown = (e: KeyboardEvent): void => {
    const target = e.target as HTMLElement;
    const boxId = target.dataset['slidebox'];
    if (boxId) {
      // Edición de texto dentro de la caja.
      if (e.key === 'Escape') {
        e.preventDefault();
        commitBoxHtml(boxId, target);
        setEditBox(null);
        stageRef.current?.focus();
      } else if (e.key === 'Enter' && !e.shiftKey && ecuacionElegida()) {
        e.preventDefault(); // Intro con una ecuación elegida la abre: sin esto, la borraría
        ctx.setUi({ ecuacion: true });
      } else {
        // Texto de la caja: sus atajos son los de `exec` (registro de comandos).
        atenderAtajoDeTexto(e, ctx);
      }
      return;
    }
    if (isHideSlideKey(e) && !editingMaster) {
      e.preventDefault(); // en Firefox abre el historial
      toggleHidden();
      return;
    }
    // Conector seleccionado: Supr lo borra, Esc lo deselecciona (prioridad sobre
    // las cajas, que no pueden estar seleccionadas a la vez que un conector).
    if (selConn) {
      if (e.key === 'Delete' || e.key === 'Backspace') {
        e.preventDefault();
        deleteConnector(selConn);
        return;
      }
      if (e.key === 'Escape') {
        e.preventDefault();
        setSelConn(null);
        return;
      }
    }
    // Teclado sobre el escenario o sobre el marco focalizable de una imagen/forma.
    if (!selBox || (target !== stageRef.current && target.dataset['boxframe'] === undefined))
      return;
    const b = editBoxes.find((x) => x.id === selBox);
    if ((e.ctrlKey || e.metaKey) && !e.altKey && !e.shiftKey && e.key.toLowerCase() === 'd') {
      e.preventDefault(); // sin él, el navegador guarda un marcador
      duplicarCajas();
    } else if (e.key === 'Delete' || e.key === 'Backspace') {
      e.preventDefault();
      removeBoxes(effSelIds()); // Supr borra la selección efectiva (caja/grupo/multiselección)
    } else if ((e.key === 'Enter' || e.key === 'F2') && b && seEscribe(b)) {
      e.preventDefault();
      startEditBox(selBox); // texto y formas: una imagen o una línea no tienen modo edición
    } else if (e.key === 'Escape') {
      e.preventDefault();
      if (pincel) setPincel(null);
      else selectOnly(null);
    } else if (b && e.key.startsWith('Arrow')) {
      e.preventDefault();
      const dx = e.key === 'ArrowLeft' ? -1 : e.key === 'ArrowRight' ? 1 : 0;
      const dy = e.key === 'ArrowUp' ? -1 : e.key === 'ArrowDown' ? 1 : 0;
      if (e.shiftKey) {
        // Redimensiona solo el primario (sin escalado de grupo, como el arrastre).
        const dim = b.rot
          ? crecerGirada(b, dx, dy, STAGE_W, sh)
          : { ...calcularRedimension(b, dx, dy, 4, 100), x: b.x, y: b.y };
        patchBox(selBox, { x: dim.x, y: dim.y, w: dim.w, h: dim.h }, true, `medida:${selBox}`);
      } else {
        nudgeSet(effSelIds(), dx, dy); // mueve la selección efectiva como bloque
      }
    }
  };

  /* ----- render ----- */

  const selBoxObj = selBox ? (editBoxes.find((b) => b.id === selBox) ?? null) : null;
  /** Conector seleccionado (mini-barra: tipo/puntas/color/eliminar). */
  const selConnObj = selConn
    ? ((slide.connectors ?? []).find((c) => c.id === selConn) ?? null)
    : null;
  const selChart = selBoxObj && selBoxObj.kind === 'chart' && selBoxObj.chart ? selBoxObj : null;
  const selSmart =
    selBoxObj && selBoxObj.kind === 'smartart' && selBoxObj.smartart ? selBoxObj : null;
  /** Plan de animación de la diapositiva activa: la secuencia global (panel) y el
   *  primer paso de cada caja (distintivo del escenario). Vacío al editar el patrón. */
  const activePlan = editingMaster ? [] : slidePlan(slide);
  const animByBox = planByBox(activePlan);
  /** Caja por id de la diapositiva activa (rótulos del panel de animaciones). */
  const boxById = new Map(slide.boxes.map((b) => [b.id, b] as const));
  /** Ids de la selección EFECTIVA (multiselección + grupos): pintan el marco de
   *  todas las cajas seleccionadas; los tiradores solo van en el primario. */
  const selectedIds = new Set(expandGroups(editBoxes, selBox ? [selBox, ...extraSel] : []));
  /** Clic y doble clic de una caja de TEXTO. Estables y fuera del mapa: el objeto que
   *  recibe `renderBox` se arma en el render, y unas closures que tocan refs pasadas a
   *  una función en mitad del render son justo lo que prohíbe `react(refs)`. Las
   *  acciones van por una ref con su última versión, como `commandActionsRef`. */
  const abrirEcuacion = (el: HTMLElement): void => {
    elegirEcuacion(el);
    ctx.setUi({ ecuacion: true });
  };
  const accionesTextoRef = useUltimo({ toggleSel, selectOnly, startEditBox, abrirEcuacion });
  const alPulsarTexto = useCallback(
    (e: MouseEvent, id: string, editando: boolean): void => {
      if (editando) {
        // En edición, caret y selección nativos; una ecuación se elige entera.
        const eq = (e.target as Element).closest<HTMLElement>(ECUACION);
        if (!eq) return;
        e.preventDefault();
        elegirEcuacion(eq);
        return;
      }
      e.preventDefault(); // clic = seleccionar; editar llega con doble clic
      const { toggleSel, selectOnly } = accionesTextoRef.current;
      if (e.shiftKey)
        toggleSel(id); // Mayús+clic: multiselección
      else selectOnly(id);
      stageRef.current?.focus();
    },
    [accionesTextoRef],
  );
  const alDobleClicTexto = useCallback(
    (id: string, en?: EventTarget | null): void => {
      accionesTextoRef.current.startEditBox(id);
      const eq = en instanceof Element ? en.closest<HTMLElement>(ECUACION) : null;
      if (eq) accionesTextoRef.current.abrirEcuacion(eq); // sobre una ecuación, la cambia
    },
    [accionesTextoRef],
  );
  /** Trayectorias de movimiento a dibujar en el editor: las de las cajas
   *  SELECCIONADAS (evita saturar el lienzo). Cada una lleva su caja + índice de
   *  anim para poder editar el marcador de fin. No aplica al patrón. */
  const motionOverlays = editingMaster
    ? []
    : editBoxes.flatMap((b) =>
        selectedIds.has(b.id)
          ? boxAnims(b).flatMap((a, index) =>
              ANIM_CATEGORY[a.type] === 'motion' ? [{ box: b, index, anim: a }] : [],
            )
          : [],
      );
  /** Fondo/tinta/fuente efectivos de la diapositiva activa (tema + fondo propio). */
  const stageVis = slideVisuals(model, slide);
  /** Opciones del enlace de acción de la caja: relativos + una por diapositiva. */
  const actionOptions = [
    { value: '', label: t('slides.link.none') },
    { value: 'next', label: t('nav.nextItem') },
    { value: 'prev', label: t('nav.previous') },
    { value: 'first', label: t('slides.link.first') },
    { value: 'last', label: t('slides.link.last') },
    ...model.slides.map((_, i) => ({
      value: String(i + 1),
      label: t('slides.number', { n: i + 1 }),
    })),
  ];

  return (
    <div class="flex h-full min-h-0 flex-1 max-md:flex-col-reverse">
      <style>{BOX_CSS}</style>
      {/* El selector de la imagen de fondo: lo abren la barra de la diapositiva, el panel de
          ajustes y la hoja del teléfono. */}
      <input
        ref={fondoRef}
        type="file"
        accept="image/*"
        class="hidden"
        aria-hidden="true"
        tabIndex={-1}
        onChange={(e) => {
          const f = e.currentTarget.files?.[0];
          e.currentTarget.value = '';
          if (f) leerImagen(f, setSlideBgImage);
        }}
      />

      {/* Carril de miniaturas (§7.2): 16:9 escaladas 128/960, activa con anillo de acento.
          En escritorio va a la izquierda; en móvil (<768px) baja a tira horizontal inferior
          bajo el escenario centrado (estilo OnlyOffice Presentations Mobile), con pastilla
          de número y botón `+` siempre al alcance del pulgar. */}
      <div
        class={`border-border bg-surface flex w-[var(--carril-diapos-w)] shrink-0 flex-col border-r max-md:w-auto max-md:border-t max-md:border-r-0 ${esquema ? 'max-md:h-2/5' : 'max-md:flex-row'}`}
        style={{ '--carril-diapos-w': `${esquema ? ESQUEMA_W : THUMB_W + 32}px` }}
      >
        <div
          ref={slideOrderPanel}
          data-scroll-x
          class={`flex min-h-0 min-w-0 flex-1 flex-col items-center gap-2 overflow-y-auto p-2 ${esquema ? '' : 'max-md:flex-row max-md:overflow-x-auto max-md:overflow-y-hidden max-md:px-2.5 max-md:py-2'}`}
        >
          {esquema && (
            <EsquemaPanel
              slides={model.slides}
              activa={active}
              soloLectura={ctx.soloLectura}
              nuevaTras={nuevaTras}
              onCambio={(slides, activa, grupo) => {
                apply({ slides }, true, grupo ?? true);
                irADiapoN(activa);
              }}
              onIr={irADiapoN}
              onMover={moveSlideTo}
            />
          )}
          {(esquema ? [] : model.slides).map((s, i) => {
            const vis = slideVisuals(model, s);
            const oculta = s.hidden === true;
            const seccion = secciones.find((x) => i >= x.desde && i < x.desde + x.n);
            const plegada = seccion && plegadas.has(model.slides[seccion.desde]!.id);
            const cabecera = seccion?.desde === i && (
              <CabeceraSeccion
                key={`sec-${s.id}`}
                nombre={seccion.nombre || t('slides.section.default')}
                n={seccion.n}
                plegada={plegada === true}
                onPlegar={() => plegarSeccion(s.id)}
                {...(ctx.soloLectura || editingMaster
                  ? {}
                  : {
                      acciones: {
                        renombrar: () => void nombrarSeccion(i),
                        subir: i > 0 ? () => moverLaSeccion(i, -1) : undefined,
                        bajar:
                          i + seccion.n < model.slides.length
                            ? () => moverLaSeccion(i, 1)
                            : undefined,
                        quitar:
                          i > 0 || secciones.length === 1
                            ? () => apply({ slides: quitarSeccion(model.slides, i) })
                            : undefined,
                        quitarTodas: () => apply({ slides: quitarSecciones(model.slides) }),
                      },
                    })}
              />
            );
            if (plegada) return cabecera;
            const miniatura = (
              <div key={s.id} {...slideOrder.itemProps(s.id)} class="group relative shrink-0">
                {/* El asa de reordenar solo con más de una diapositiva: con una no hay nada
                    que mover. Y con el dedo, lo que mide 44 es su DIANA: el fondo va en una
                    pastilla de 24 en la esquina. Con el fondo en el botón entero era un
                    bloque blanco de 44 × 44 sobre una miniatura de 128 × 72, que tapaba
                    el título de cada diapositiva de la tira del teléfono. */}
                {model.slides.length > 1 && (
                  <button
                    type="button"
                    {...slideOrder.handleProps(s.id)}
                    aria-label={t('slides.aria.dragHint', { n: i + 1 })}
                    aria-keyshortcuts="ArrowUp ArrowDown ArrowLeft ArrowRight Home End"
                    class="sytue-focus-ring bg-surface text-text-muted hover:text-text absolute top-1 left-1 z-10 grid min-h-8 w-6 cursor-grab touch-none place-items-center rounded-sm opacity-0 transition-opacity select-none [-webkit-user-select:none] group-focus-within:opacity-100 group-hover:opacity-100 active:cursor-grabbing motion-reduce:transition-none pointer-coarse:min-h-[max(44px,2.75rem)] pointer-coarse:min-w-[max(44px,2.75rem)] pointer-coarse:place-items-start pointer-coarse:bg-transparent pointer-coarse:opacity-100"
                  >
                    <span class="pointer-coarse:bg-surface grid place-items-center rounded-sm pointer-coarse:h-6 pointer-coarse:w-6">
                      <Icon name="grip" size={14} />
                    </span>
                  </button>
                )}
                {/* La miniatura representa el contenido, no el nombre del
                    control: el botón superpuesto se identifica por su número. */}
                {/* Oculta: la miniatura se atenúa (sigue siendo editable) y su número sale
                    tachado, como en PowerPoint y Google Slides. */}
                <div
                  aria-hidden="true"
                  class={`pointer-events-none relative block shrink-0 overflow-hidden rounded-sm select-none [-webkit-user-select:none] ${oculta ? 'opacity-40' : ''}`}
                  style={{
                    ...visualsStyle(vis),
                    // Ancho y alto en las MISMAS unidades que la escala de dentro:
                    // ver el comentario del carril.
                    width: `${THUMB_W}px`,
                    // Alto por proporción del lienzo (16:9 → 72px como el h-18 clásico).
                    height: `${(THUMB_W * sh) / STAGE_W}px`,
                    boxShadow:
                      i === active ? `0 0 0 2px ${ACCENT}` : '0 0 0 1px var(--sytue-border)',
                  }}
                >
                  <div
                    class="pointer-events-none absolute top-0 left-0 origin-top-left"
                    style={{
                      width: `${STAGE_W}px`,
                      height: `${sh}px`,
                      transform: `scale(${THUMB_W / STAGE_W})`,
                      color: vis.ink,
                    }}
                  >
                    <TintaDiapo.Provider value={vis.ink}>
                      {masterBoxesFor(model, i).map((b) => (
                        <div key={`m-${b.id}`} class="absolute" style={boxPos(b)}>
                          {renderBox(t, b, sh)}
                        </div>
                      ))}
                      <ConnectorLayer
                        connectors={layoutConnectorsFor(model, i)}
                        boxes={[]}
                        sh={sh}
                      />
                      {s.boxes.map((b) => (
                        <div key={b.id} class="absolute" style={boxPos(b)}>
                          {renderBox(t, b, sh)}
                        </div>
                      ))}
                    </TintaDiapo.Provider>
                    <ConnectorLayer connectors={s.connectors ?? []} boxes={s.boxes} sh={sh} />
                  </div>
                </div>
                {narracionDe(s) && (
                  // Lleva voz. El nombre de la miniatura lo dice también. En la esquina de
                  // abajo que queda libre: la otra es del número.
                  <span
                    aria-hidden="true"
                    class="bg-surface text-text-muted pointer-events-none absolute bottom-1 left-1 grid h-5 w-5 place-items-center rounded-sm"
                  >
                    <EditorIcon name="volume" size="sm" />
                  </span>
                )}
                <button
                  type="button"
                  class={`absolute inset-0 block h-full w-full overflow-hidden rounded-sm bg-transparent ${FOCUS_RING}`}
                  aria-label={[
                    t(oculta ? 'slides.aria.slideOfHidden' : 'slides.aria.slideOf', {
                      n: i + 1,
                      total: model.slides.length,
                    }),
                    narracionDe(s) ? t('slides.narration.has') : '',
                  ]
                    .filter(Boolean)
                    .join('. ')}
                  aria-current={i === active ? 'true' : undefined}
                  title={t('slides.aria.dragHint', { n: i + 1 })}
                  /* Reordenar sin ratón: el arrastre del carril no existe para quien
                   * navega con teclado, y el orden de las diapositivas no es un
                   * adorno. Mismo atajo que PowerPoint y Google Slides. */
                  onKeyDown={(e) => {
                    if (isHideSlideKey(e)) {
                      e.preventDefault();
                      toggleHidden(i);
                      return;
                    }
                    // Ctrl+D duplica la diapositiva enfocada, como en PowerPoint y Google
                    // Slides: sin él había que ir al ratón o a la cinta para lo más usado.
                    if (esDuplicarDiapo(e)) {
                      e.preventDefault();
                      if (!stateRef.current.ctx.soloLectura) duplicateSlide(i);
                      return;
                    }
                    if (!(e.ctrlKey || e.metaKey) || !e.shiftKey) return;
                    const to = e.key === 'ArrowUp' ? i - 1 : e.key === 'ArrowDown' ? i + 1 : -1;
                    if (to < 0 || to >= model.slides.length) return;
                    e.preventDefault();
                    moveSlideTo(i, to);
                  }}
                  onClick={() => {
                    setActive(i);
                    setSelBox(null);
                    setEditBox(null);
                  }}
                >
                  <span
                    class={`bg-bg-subtle text-text-muted text-2xs absolute right-1 bottom-0.5 rounded-sm px-1 leading-4 ${oculta ? 'line-through' : ''}`}
                    data-oculta={oculta ? '' : undefined}
                  >
                    {i + 1}
                  </span>
                </button>
              </div>
            );
            return cabecera ? [cabecera, miniatura] : miniatura;
          })}
        </div>
        <div class="border-border flex shrink-0 items-center justify-center gap-1 border-t p-1 max-md:border-t-0 max-md:border-l max-md:px-1.5">
          <RibbonButton icon="plus" label={t('slides.new')} onAction={() => addSlide()} />
          <span class="hidden md:contents">
            <RibbonButton
              icon="slideAdd"
              label={t('slides.duplicate')}
              onAction={() => duplicateSlide()}
            />
            <RibbonButton
              icon="eyeOff"
              label={t('slides.hideSlide')}
              keys={HIDE_SLIDE_KEYS}
              active={model.slides[active]?.hidden === true}
              disabled={editingMaster || ctx.soloLectura}
              onAction={() => toggleHidden()}
            />
            <RibbonButton
              icon="trash"
              label={t('slides.delete')}
              disabled={model.slides.length <= 1}
              onAction={() => void deleteSlide()}
            />
          </span>
        </div>
      </div>

      {/* Zona del escenario. */}
      <div class="flex min-h-0 min-w-0 flex-1 flex-col">
        {/* Mini-barra sobre el escenario (§7.2): en móvil (<768px) se retira porque sus
            herramientas viven en las hojas inferiores de Formato/Insertar, dejando el
            escenario de la diapositiva limpio y centrado sobre el lienzo. */}
        <div
          ref={miniBarra.ref}
          data-scroll-x
          class={`border-border bg-surface flex h-9 shrink-0 items-center justify-center-safe gap-1 overflow-x-auto border-b px-1 *:shrink-0 max-md:hidden pointer-coarse:h-auto pointer-coarse:min-h-[max(44px,2.75rem)] ${mascaraScrollX(miniBarra.antes, miniBarra.queda) || ''}`}
        >
          <RibbonButton icon="textBox" label={t('slides.textBox')} onAction={addTextBox} />
          {!editingLayout && (
            <RibbonButton icon="chart" label={t('data.chart.insert')} onAction={addChartBox} />
          )}
          {editingMaster && !editingLayout && (
            <RibbonButton
              icon="pageNumber"
              label={t('slides.insertNumber')}
              onAction={addPageNumberBox}
            />
          )}
          <div aria-hidden="true" class="bg-border mx-1 h-5 w-px" />
          <RibbonButton
            icon="objectStyle"
            label={t('slides.object.format')}
            active={bottom === 'object'}
            onAction={() => setBottom((b) => (b === 'object' ? null : 'object'))}
          />
          {!editingMaster && (
            <>
              <RibbonButton
                icon="comment"
                label={t('slides.notes')}
                active={bottom === 'notes'}
                onAction={() => setBottom((b) => (b === 'notes' ? null : 'notes'))}
              />
              <RibbonButton
                icon="arrow"
                label={t('slides.animations.hint')}
                active={bottom === 'anim'}
                onAction={() => setBottom((b) => (b === 'anim' ? null : 'anim'))}
              />
              <RibbonButton
                icon="lock"
                label={t('slides.protect')}
                active={bottom === 'protect'}
                onAction={() => setBottom((b) => (b === 'protect' ? null : 'protect'))}
              />
              <div aria-hidden="true" class="bg-border mx-1 h-5 w-px" />
            </>
          )}
          {/* 172 y no 128: con 128, «Papel (predeterminado)» —lo que enseña casi siempre— se
              cortaba en «Papel (predeterm» (medido el 2026-10-16). */}
          <RibbonSelect
            label={t('slides.theme')}
            width={172}
            value={model.theme ?? ''}
            options={[
              ...THEME_OPTIONS.map((o) => ({ value: o.value, label: t(o.labelKey) })),
              ...customThemes.map((x) => ({ value: x.id, label: x.name || x.id })),
              { value: CUSTOM_THEME_VALUE, label: t('slides.theme.custom') },
            ]}
            onSelect={setTheme}
          />
          {!editingMaster && (
            <>
              <RibbonColorSwatch
                icon="image"
                label={t('slides.background')}
                color={slide.bg ?? 'transparent'}
                palette={SLIDE_BG_PALETTE}
                onPick={setSlideBg}
              />
              <ImagenDeFondo
                puesta={slide.bgImage !== undefined}
                onElegir={() => fondoRef.current?.click()}
                onQuitar={() => setSlideBgImage(undefined)}
              />
              <RibbonSelect
                label={t('slides.transition')}
                width={118}
                value={slide.transition ?? 'none'}
                options={TRANSICIONES.map((o) => ({ value: o.id, label: t(o.key) }))}
                onSelect={(v) => setTransition(transicionDe(v))}
              />
              {model.master && (
                <RibbonButton
                  icon="slideMaster"
                  label={t('slides.hideMaster')}
                  active={slide.hideMaster === true}
                  onAction={toggleHideMaster}
                />
              )}
            </>
          )}
          {/* Con una forma seleccionada: sus muestras de relleno/borde (§5). */}
          {selBoxObj?.kind === 'shape' && (
            <>
              <div aria-hidden="true" class="bg-border mx-1 h-5 w-px" />
              {selBoxObj.shape !== 'line' && selBoxObj.shape !== 'arrow' && (
                <>
                  <CambiarForma
                    forma={selBoxObj.shape}
                    onCambiar={(shape) => patchBox(selBoxObj.id, { shape }, true)}
                  />
                  <RibbonColorSwatch
                    icon="rect"
                    label={t('shape.fill')}
                    color={selBoxObj.fill ?? SHAPE_FILL}
                    palette={SHAPE_FILL_PALETTE}
                    onPick={(c) => patchBox(selBoxObj.id, { fill: c }, true)}
                    degradados
                  />
                </>
              )}
              <RibbonColorSwatch
                icon="line"
                label={t('shape.outline')}
                color={selBoxObj.stroke ?? SHAPE_STROKE}
                onPick={(c) => patchBox(selBoxObj.id, { stroke: c }, true)}
              />
              {esLinea(selBoxObj) && (
                <>
                  <RibbonButton
                    icon="connStraight"
                    label={t('connector.arrowStart')}
                    active={selBoxObj.startArrow === true}
                    onAction={() => alternarPunta(selBoxObj.id, true)}
                  />
                  <RibbonButton
                    icon="arrow"
                    label={t('connector.arrowEnd')}
                    active={selBoxObj.shape === 'arrow'}
                    onAction={() => alternarPunta(selBoxObj.id, false)}
                  />
                </>
              )}
            </>
          )}
          {/* Con una imagen, un gráfico, un diagrama o una forma sin texto que enlaza: su texto
              alternativo (también en el patrón: un logotipo del patrón sale en todas las
              diapositivas y hay que describirlo). */}
          {selBoxObj && conAlternativa(selBoxObj) && (
            <>
              <div aria-hidden="true" class="bg-border mx-1 h-5 w-px" />
              <CampoAlt box={selBoxObj} onAlt={ponerAlt} />
            </>
          )}
          {/* Con un vídeo o un audio seleccionado: sus subtítulos. */}
          {selBoxObj?.kind === 'media' && !editingMaster && (
            <>
              <div aria-hidden="true" class="bg-border mx-1 h-5 w-px" />
              <RibbonButton
                icon="caption"
                label={t('slides.subs')}
                active={bottom === 'subs'}
                onAction={() => setBottom((b) => (b === 'subs' ? null : 'subs'))}
              />
            </>
          )}
          {/* Con un gráfico seleccionado: tipo + abrir el editor de datos. */}
          {selChart && (
            <>
              <div aria-hidden="true" class="bg-border mx-1 h-5 w-px" />
              <RibbonSelect
                label={t('chart.type')}
                width={148}
                value={claseDeGrafico(selChart.chart!)}
                options={chartTypeOptions(t)}
                onSelect={(v) => {
                  if (CLASES_DE_GRAFICO.includes(v as ClaseGrafico))
                    patchChart(selChart.id, {
                      variant: undefined,
                      ...tipoDeClase(v as ClaseGrafico),
                    });
                }}
              />
              <RibbonButton
                icon="table"
                label={t('chart.editData')}
                active={bottom === 'chart'}
                onAction={() => setBottom((b) => (b === 'chart' ? null : 'chart'))}
              />
            </>
          )}
          {/* Con un diagrama SmartArt seleccionado: disposición + editor de elementos. */}
          {selSmart && (
            <>
              <div aria-hidden="true" class="bg-border mx-1 h-5 w-px" />
              <RibbonSelect
                label={t('smartart.layout')}
                width={104}
                value={selSmart.smartart!.layout}
                options={smartArtLayoutOptions(t)}
                onSelect={(v) => {
                  if (SMARTART_IDS.has(v as SmartArtLayout))
                    patchSmart(selSmart.id, { layout: v as SmartArtLayout });
                }}
              />
              <RibbonButton
                icon="outline"
                label={t('smartart.editItems')}
                active={bottom === 'smartart'}
                onAction={() => setBottom((b) => (b === 'smartart' ? null : 'smartart'))}
              />
            </>
          )}
          {/* Con una caja seleccionada (solo diapositiva): su enlace de acción. La
           *  secuencia de animación (efecto/categoría/orden/disparador) se edita en
           *  el panel «Animaciones». */}
          {selBoxObj && !editingMaster && (
            <>
              <div aria-hidden="true" class="bg-border mx-1 h-5 w-px" />
              {/* El botón de animaciones vive tres iconos a la izquierda y es el
                  MISMO conmutador: repetirlo aquí solo daba dos botones idénticos
                  en la misma barra. */}
              <RibbonSelect
                label={t('slides.onClick')}
                width={148}
                value={
                  selBoxObj.action === undefined
                    ? ''
                    : typeof selBoxObj.action === 'number'
                      ? String(selBoxObj.action)
                      : selBoxObj.action
                }
                options={actionOptions}
                onSelect={(v) => {
                  if (v === '') setBoxAction(selBoxObj.id, '');
                  else if (v === 'first' || v === 'last' || v === 'next' || v === 'prev')
                    setBoxAction(selBoxObj.id, v);
                  else {
                    const n = Number(v);
                    if (Number.isInteger(n) && n >= 1) setBoxAction(selBoxObj.id, n);
                  }
                }}
              />
            </>
          )}
          {/* Con un conector seleccionado: tipo de trazado, puntas de flecha,
           *  color y eliminar. */}
          {selConnObj && !editingMaster && (
            <>
              <div aria-hidden="true" class="bg-border mx-1 h-5 w-px" />
              <RibbonSelect
                label={t('connector.type')}
                width={104}
                value={selConnObj.kind}
                options={connectorTypeOptions(t)}
                onSelect={(v) => {
                  if (CONNECTOR_KIND_SET.has(v as ConnectorKind))
                    patchConnector(selConnObj.id, { kind: v as ConnectorKind });
                }}
              />
              <RibbonButton
                icon="connStraight"
                label={t('connector.arrowStart')}
                active={selConnObj.startArrow === true}
                onAction={() =>
                  patchConnector(selConnObj.id, { startArrow: selConnObj.startArrow !== true })
                }
              />
              <RibbonButton
                icon="arrow"
                label={t('connector.arrowEnd')}
                active={selConnObj.endArrow === true}
                onAction={() =>
                  patchConnector(selConnObj.id, { endArrow: selConnObj.endArrow !== true })
                }
              />
              <RibbonColorSwatch
                icon="line"
                label={t('connector.color')}
                color={selConnObj.stroke ?? INK}
                onPick={(c) => patchConnector(selConnObj.id, { stroke: c })}
              />
              <RibbonButton
                icon="trash"
                label={t('connector.delete')}
                onAction={() => deleteConnector(selConnObj.id)}
              />
            </>
          )}
        </div>
        {editingMaster && (
          <div class="border-border bg-selected flex shrink-0 flex-wrap items-center justify-between gap-x-3 gap-y-1 border-b px-3 py-1">
            <span class="text-text text-xs">
              {/* Los campos van por variable: el interpolador no vuelve a leer lo que
                  sustituye, así que «{n}» llega literal al rótulo traducido. */}
              {editingLayout
                ? t('slides.layout.banner')
                : t('slides.master.banner', { fieldN: '{n}', fieldTotal: '{total}' })}
            </span>
            <DisenosBarra
              layouts={layoutDefs}
              editing={editingLayout}
              canAdd={layoutDefs.length < MAX_LAYOUTS}
              onSelect={selectLayout}
              onAdd={newLayout}
              onDuplicate={copyLayout}
              onDelete={() => void deleteLayout()}
              onRename={renameLayout}
            />
            <button
              type="button"
              class={`border-border bg-surface text-text hover:bg-bg-subtle inline-flex h-6 shrink-0 items-center gap-1 rounded-sm border px-2 text-xs ${FOCUS_RING}`}
              onClick={exitMaster}
            >
              <EditorIcon name="check" size="sm" /> {t('slides.master.close')}
            </button>
          </div>
        )}
        <div
          ref={areaRef}
          class="flex min-h-0 flex-1 overflow-auto p-6"
          style={{ background: 'var(--editor-canvas-bg)' }}
        >
          <div
            // `data-sin-tactil`: los tiradores del escenario miden lo que la caja (editor.css).
            data-sin-tactil
            class="m-auto shrink-0"
            style={{ width: `${STAGE_W * scale}px`, height: `${sh * scale}px` }}
          >
            {/* Escenario de edición: focusable (tabIndex 0) para navegar y mover cajas con el
                teclado (onKeyDown); role group no es interactivo, de ahí los dos avisos. */}
            {/* eslint-disable-next-line jsx-a11y/no-noninteractive-element-interactions */}
            <div
              ref={stageRef}
              role="group"
              aria-label={
                editingMaster
                  ? t('slides.master.aria')
                  : t('slides.aria.slideOf', { n: active + 1, total: model.slides.length })
              }
              // eslint-disable-next-line jsx-a11y/no-noninteractive-tabindex
              tabIndex={0}
              class="sytue-focus-ring relative origin-top-left outline-none"
              style={{
                ...visualsStyle(stageVis),
                width: `${STAGE_W}px`,
                height: `${sh}px`,
                transform: `scale(${scale})`,
                boxShadow: 'var(--editor-page-shadow, none)',
                ...(pincel ? { cursor: 'copy' } : {}),
              }}
              onKeyDown={onStageKeyDown}
              onFocusIn={onStageFocusIn}
              onFocusOut={onStageFocusOut}
              onMouseDown={(e) => {
                if (e.target === e.currentTarget) selectOnly(null); // clic en el fondo deselecciona
              }}
            >
              <TintaDiapo.Provider value={stageVis.ink}>
                {/* Patrón (slide master) DETRÁS y no editable; en «Editar patrón» sus
                 * cajas pasan a ser la capa editable de abajo (editBoxes). */}
                {!editingMaster &&
                  masterBoxesFor(model, active).map((b) => (
                    <div key={`m-${b.id}`} class="pointer-events-none absolute" style={boxPos(b)}>
                      {renderBox(t, b, sh)}
                    </div>
                  ))}
                {!editingMaster && (
                  <ConnectorLayer
                    connectors={layoutConnectorsFor(model, active)}
                    boxes={[]}
                    sh={sh}
                  />
                )}
                {/* Editando un diseño: el patrón (si el diseño no lo oculta) y sus líneas, de contexto; las formas del diseño (`decor`) están en `editBoxes` y se editan. */}
                {editingMaster &&
                  editingLayout &&
                  !model.master?.layouts?.find((l) => l.id === editingLayout)?.hideMaster &&
                  (model.master?.boxes ?? []).map((b) => (
                    <div
                      key={`m-${b.id}`}
                      class="pointer-events-none absolute opacity-40"
                      style={boxPos(b)}
                    >
                      {renderBox(t, b, sh)}
                    </div>
                  ))}
                {editingMaster && editingLayout && (
                  <ConnectorLayer
                    connectors={
                      model.master?.layouts?.find((l) => l.id === editingLayout)?.connectors ?? []
                    }
                    boxes={editBoxes}
                    sh={sh}
                  />
                )}
                {editBoxes.map((b) => {
                  const isPrimary = selBox === b.id; // ancla: lleva los tiradores
                  const inSel = selectedIds.has(b.id); // en la selección efectiva: lleva el marco
                  const editingThis = editBox === b.id;
                  const isText = !b.kind || b.kind === 'text';
                  // Primer paso (clic) en que la caja se anima, para el distintivo.
                  const firstAnim = animByBox.get(b.id)?.[0];
                  return (
                    <div
                      key={b.id}
                      class={'absolute' + (isText ? '' : ` ${FOCUS_RING}`)}
                      style={{
                        ...boxPos(b),
                        outline: inSel ? `1px solid ${ACCENT}` : '1px solid transparent',
                        // Sin esto el navegador se queda el gesto del dedo como
                        // scroll del lienzo y la caja no se movía en una tableta.
                        ...(isText ? {} : { touchAction: 'none' }),
                      }}
                      /* Imagen/forma: el marco es focalizable (teclado) y su cuerpo
                       * arrastra para mover (los hijos llevan pointer-events:none). */
                      tabIndex={isText || editingThis ? undefined : 0}
                      role={isText || editingThis ? undefined : 'img'}
                      /* El mismo nombre que usa el panel de animaciones: una imagen
                       * no puede llamarse de dos maneras según quién la nombre. */
                      aria-label={isText || editingThis ? undefined : boxLabel(t, b)}
                      data-boxframe={isText || editingThis ? undefined : ''}
                      /* Enfocar una caja ya seleccionada NO altera la selección (si
                       * no, arrastrar un miembro de una multiselección la colapsaría). */
                      onFocus={
                        isText || editingThis
                          ? undefined
                          : () => {
                              if (!isSelected(b.id)) selectOnly(b.id);
                            }
                      }
                      onPointerDown={
                        isText || editingThis // escribiendo en una forma: caret y selección nativos
                          ? undefined
                          : (e) => {
                              e.preventDefault();
                              if (e.shiftKey) {
                                toggleSel(b.id); // Mayús+clic: alterna en la multiselección (sin arrastrar)
                                return;
                              }
                              if (!isSelected(b.id)) selectOnly(b.id); // clic normal fuera de la selección: limpia
                              setEditBox(null);
                              (e.currentTarget as HTMLElement).focus();
                              onHandleDown(e, b, 'mover');
                            }
                      }
                      onDblClick={
                        !isText && !editingThis && seEscribe(b)
                          ? () => alDobleClicTexto(b.id)
                          : undefined
                      }
                      onPointerMove={isText ? undefined : onHandleMove}
                      onPointerUp={isText ? undefined : onHandleUp}
                      onPointerCancel={isText ? undefined : onHandleUp}
                    >
                      {renderBox(
                        t,
                        b,
                        sh,
                        isText || editingThis
                          ? {
                              boxId: b.id,
                              onMouseDown: (e) => alPulsarTexto(e, b.id, editingThis),
                              onDblClick: (e) => alDobleClicTexto(b.id, e.target),
                            }
                          : undefined,
                      )}
                      {/* Distintivo del paso (clic) en que arranca la caja (como
                       * PowerPoint): visible al abrir el panel o con la caja seleccionada. */}
                      {firstAnim && (bottom === 'anim' || inSel) && (
                        <span
                          aria-hidden="true"
                          class="text-2xs absolute -top-2 -left-2 grid h-4 min-w-4 place-items-center rounded-full px-1 leading-none font-semibold text-white"
                          style={{ background: 'var(--sytue-primary-600)' }}
                          title={t('slides.anim.atStep', { n: firstAnim.step })}
                        >
                          {firstAnim.step}
                        </span>
                      )}
                      {isPrimary && !editingThis && (
                        <>
                          <div
                            class="sytue-slide-handle absolute -top-3 left-1/2 h-2 w-8 -translate-x-1/2 cursor-move rounded-full"
                            style={{ background: ACCENT }}
                            title={t('slides.box.move')}
                            onPointerDown={(e) => onHandleDown(e, b, 'mover')}
                            onPointerMove={onHandleMove}
                            onPointerUp={onHandleUp}
                            onPointerCancel={onHandleUp}
                          />
                          <div
                            class="sytue-slide-handle absolute -right-[5px] -bottom-[5px] h-2.5 w-2.5 cursor-nwse-resize rounded-[2px]"
                            style={{
                              background: 'var(--editor-page-bg)',
                              border: `1.5px solid ${ACCENT}`,
                            }}
                            title={t('slides.box.resize')}
                            onPointerDown={(e) => onHandleDown(e, b, 'redimensionar')}
                            onPointerMove={onHandleMove}
                            onPointerUp={onHandleUp}
                            onPointerCancel={onHandleUp}
                          />
                          {/* Asa de giro: encima del de mover, unida al marco por un trazo
                           * como en PowerPoint. Mayús = de 15 en 15°. Por teclado, el menú
                           * «Organizar» gira 90° y endereza. */}
                          <div
                            aria-hidden="true"
                            class="pointer-events-none absolute -top-6 left-1/2 h-3 w-px -translate-x-1/2"
                            style={{ background: ACCENT }}
                          />
                          <div
                            class="sytue-slide-handle absolute -top-8 left-1/2 h-2.5 w-2.5 -translate-x-1/2 cursor-grab rounded-full"
                            style={{
                              background: 'var(--editor-page-bg)',
                              border: `1.5px solid ${ACCENT}`,
                            }}
                            title={t('slides.box.rotate')}
                            data-asa-giro=""
                            onPointerDown={(e) => onHandleDown(e, b, 'girar')}
                            onPointerMove={onHandleMove}
                            onPointerUp={onHandleUp}
                            onPointerCancel={onHandleUp}
                          />
                          {b.kind === 'shape' && (
                            <TiradoresForma
                              b={b}
                              w={(b.w / 100) * STAGE_W}
                              h={(b.h / 100) * sh}
                              escala={scale}
                              onCambiar={(shape, fin, tecla) =>
                                patchBox(
                                  b.id,
                                  { shape },
                                  fin,
                                  tecla ? `tirador:${b.id}` : undefined,
                                )
                              }
                            />
                          )}
                        </>
                      )}
                    </div>
                  );
                })}
              </TintaDiapo.Provider>
              {/* Conectores (solo en diapositivas): capa interactiva sobre las cajas.
               * Se recalculan al pintar según la posición actual de las formas. */}
              {!editingMaster && (
                <ConnectorLayer
                  connectors={slide.connectors ?? []}
                  boxes={slide.boxes}
                  sh={sh}
                  selId={selConn}
                  onSelect={onConnSelect}
                  onHandleDown={onConnHandleDown}
                  onHandleMove={onConnHandleMove}
                  onHandleUp={onConnHandleUp}
                />
              )}
              {/* Trayectorias de movimiento de las cajas seleccionadas: polilínea con
               * marcador de inicio (círculo hueco) y de fin (relleno, arrastrable para
               * reorientarla). Comparte el mismo viewBox px del lienzo. */}
              {motionOverlays.length > 0 && (
                <svg
                  class="pointer-events-none absolute inset-0 overflow-visible"
                  width={STAGE_W}
                  height={sh}
                  viewBox={`0 0 ${STAGE_W} ${sh}`}
                  fill="none"
                  aria-hidden="true"
                >
                  {motionOverlays.map(({ box: b, index, anim: a }) => {
                    const pts = motionPoints(a.type, a.points);
                    const mulX = STAGE_W / 100;
                    const mulY = sh / 100;
                    const cx = (b.x + b.w / 2) * mulX;
                    const cy = (b.y + b.h / 2) * mulY;
                    const last = pts[pts.length - 1]!;
                    const ex = cx + last.dx * mulX;
                    const ey = cy + last.dy * mulY;
                    const isOpen = last.dx !== 0 || last.dy !== 0; // el circuito cierra en el inicio
                    return (
                      <g key={`${b.id}:${index}`}>
                        <path
                          d={motionPathD(pts, mulX, mulY, cx, cy)}
                          stroke={ACCENT}
                          stroke-width={2}
                          stroke-dasharray="5 4"
                        />
                        <circle
                          cx={cx}
                          cy={cy}
                          r={5}
                          fill="white"
                          stroke={ACCENT}
                          stroke-width={2}
                        />
                        {isOpen && (
                          <circle
                            cx={ex}
                            cy={ey}
                            r={7}
                            fill={ACCENT}
                            class="pointer-events-auto cursor-move"
                            onPointerDown={(e) => onMotionEndDown(e, b.id, index)}
                            onPointerMove={onMotionEndMove}
                            onPointerUp={onMotionEndUp}
                            onPointerCancel={onMotionEndUp}
                          />
                        )}
                      </g>
                    );
                  })}
                </svg>
              )}
              {/* Guías inteligentes del arrastre: 1 px de pantalla a cualquier zoom. */}
              {guias.map((g) => (
                <div
                  key={`guia-${g.eje}-${g.pos}`}
                  aria-hidden="true"
                  data-guia={g.eje}
                  class="pointer-events-none absolute"
                  style={
                    g.eje === 'x'
                      ? {
                          left: `${g.pos}%`,
                          top: `${g.desde}%`,
                          height: `${g.hasta - g.desde}%`,
                          width: `${1 / scale}px`,
                          background: ACCENT,
                        }
                      : {
                          top: `${g.pos}%`,
                          left: `${g.desde}%`,
                          width: `${g.hasta - g.desde}%`,
                          height: `${1 / scale}px`,
                          background: ACCENT,
                        }
                  }
                />
              ))}
              {/* Cursores remotos: marco de color alrededor de las cajas que cada
                  peer tiene seleccionadas en esta diapositiva + etiqueta con su
                  nombre (contra-escalada para ser legible a cualquier zoom del
                  escenario; se desvanece al parar). No editar patrón. */}
              {!editingMaster &&
                ctx.peerCursors.map((pc) =>
                  pc.pos.kind !== 'slide' || pc.pos.slide !== active
                    ? null
                    : slidePeerBoxes(editBoxes, pc.pos.boxes).map((sb) => (
                        <div
                          key={`peer-${pc.id}-${sb.id}`}
                          aria-hidden="true"
                          class="pointer-events-none absolute"
                          style={{
                            left: `${sb.x}%`,
                            top: `${sb.y}%`,
                            width: `${sb.w}%`,
                            height: `${sb.h}%`,
                            outline: `2px solid ${pc.color}`,
                            outlineOffset: '1px',
                          }}
                        >
                          <span
                            key={cursorPosKey(pc.pos)}
                            class="sytue-peer-label text-2xs absolute left-0 max-w-[160px] truncate rounded-sm px-1 py-px leading-tight font-medium text-white"
                            style={{
                              background: pc.color,
                              bottom: '100%',
                              transformOrigin: 'left bottom',
                              transform: `scale(${1 / scale})`,
                            }}
                          >
                            {peerName(pc.name, t('header.peerUnnamed'))}
                          </span>
                        </div>
                      )),
                )}
            </div>
          </div>
        </div>

        {/* Panel inferior conmutable: notas del ponente · orden de animaciones ·
         * datos del gráfico seleccionado (se guardan por el mismo camino que el modelo). */}
        {/* Las notas ENCOGEN cuando la columna no da para todo (`min-h-0`, y el campo
            también): eran `shrink-0` con un campo de alto fijo, y en un móvil apaisado
            —844×390— la barra, el margen del lienzo y las notas pedían 28 px más de los
            que había. Lo que sobraba se salía del editor. Con sitio de sobra miden lo de siempre: no crecen. */}
        {bottom === 'notes' && (
          <div class="border-border bg-surface flex min-h-0 flex-col border-t">
            <div class="flex shrink-0 items-center justify-between px-3 pt-1">
              <span class="text-text text-xs font-semibold">{t('slides.notes')}</span>
              <span class="sytue-meta-dense">{t('slides.number', { n: active + 1 })}</span>
            </div>
            <textarea
              class={`bg-surface text-text placeholder:text-text-subtle h-20 min-h-0 w-full resize-none px-3 pt-1 pb-2 text-sm ${FOCUS_RING}`}
              aria-label={t('slides.notes.of', { n: active + 1 })}
              placeholder={t('slides.notes.hint')}
              value={slide.notes ?? ''}
              onInput={(e) => setNotes(e.currentTarget.value)}
            />
          </div>
        )}

        {bottom === 'anim' && (
          <div class="border-border bg-surface flex max-h-52 shrink-0 flex-col border-t">
            <div class="flex items-center justify-between px-3 pt-1.5">
              <span class="text-text text-xs font-semibold">{t('slides.animations')}</span>
              <span class="sytue-meta-dense">{t('slides.anim.legend')}</span>
            </div>
            <div class="flex shrink-0 flex-wrap items-center gap-x-4 gap-y-1 px-3 pt-1">
              <CampoSegundos
                label={t('slides.transition.duration')}
                valor={transicionMsDe(slide)}
                max={TRANSICION_MAX}
                disabled={!slide.transition || slide.transition === 'none'}
                onChange={(ms) => setSlideTime('transitionMs', ms)}
              />
              <CampoSegundos
                label={t('slides.advance')}
                valor={slide.advance === undefined ? undefined : slide.advance * 1000}
                max={AVANCE_MAX * 1000}
                onChange={(ms) => setSlideTime('advance', ms === undefined ? undefined : ms / 1000)}
              />
            </div>

            {/* Añadir un efecto a la caja seleccionada: categoría → efecto. */}
            {selBox && boxById.has(selBox) ? (
              <div class="flex shrink-0 flex-wrap items-center gap-1.5 px-3 py-1">
                <span class="text-text-muted text-2xs">
                  {t('slides.anim.addTo', { label: boxLabel(t, boxById.get(selBox)!) })}
                </span>
                <select
                  class={`border-border bg-surface text-text h-6 rounded-sm border px-1 text-xs ${FOCUS_RING}`}
                  aria-label={t('slides.effect.categoryAdd')}
                  value={animCat}
                  onChange={(e) => setAnimCat(e.currentTarget.value as SlideAnimCategory)}
                >
                  {categoryOptions(t).map((o) => (
                    <option key={o.value} value={o.value}>
                      {o.label}
                    </option>
                  ))}
                </select>
                <select
                  class={`border-border bg-surface text-text h-6 rounded-sm border px-1 text-xs ${FOCUS_RING}`}
                  aria-label={t('slides.effect.toAdd')}
                  value=""
                  onChange={(e) => {
                    const v = e.currentTarget.value;
                    if (ANIM_TYPES.includes(v as SlideAnimType))
                      addBoxAnim(selBox, v as SlideAnimType);
                    e.currentTarget.value = ''; // vuelve al rótulo tras añadir
                  }}
                >
                  <option value="">{t('slides.effect.add')}</option>
                  {effectOptionsOf(animCat, t).map((o) => (
                    <option key={o.value} value={o.value}>
                      {o.label}
                    </option>
                  ))}
                </select>
              </div>
            ) : (
              <p class="sytue-meta-dense px-3 py-1">{t('slides.anim.pickBox')}</p>
            )}

            {/* Secuencia global de la diapositiva (orden de reproducción). */}
            {activePlan.length === 0 ? (
              <p class="sytue-meta px-3 py-2">{t('slides.anim.empty')}</p>
            ) : (
              <ul class="min-h-0 flex-1 overflow-auto px-2 py-1">
                {activePlan.map((p, i) => {
                  const box = boxById.get(p.boxId);
                  const label = box ? boxLabel(t, box) : 'Caja';
                  return (
                    <li
                      key={`${p.boxId}:${p.index}`}
                      class="hover:bg-bg-subtle flex items-center gap-1.5 rounded-sm px-1 py-0.5"
                    >
                      <span
                        aria-hidden="true"
                        class="text-2xs grid h-5 w-5 shrink-0 place-items-center rounded-full font-semibold text-white"
                        style={{ background: 'var(--sytue-primary-600)' }}
                        title={t('slides.step', { n: p.step })}
                      >
                        {p.step}
                      </span>
                      <button
                        type="button"
                        class={`text-text min-w-0 flex-1 truncate text-left text-xs ${FOCUS_RING} rounded-sm`}
                        title={t('slides.box.select')}
                        aria-current={selBox === p.boxId ? 'true' : undefined}
                        onClick={() => {
                          setSelBox(p.boxId);
                          setEditBox(null);
                        }}
                      >
                        <span class={selBox === p.boxId ? 'font-medium' : ''}>{label}</span>
                      </button>
                      <span
                        class="border-border text-text-muted text-2xs shrink-0 rounded-sm border px-1 leading-4"
                        title={t('slides.effect.category')}
                      >
                        {t(ANIM_CATEGORY_LABEL[p.category])}
                      </span>
                      {/* Efecto (dentro de su categoría). */}
                      <select
                        class={`border-border bg-surface text-text h-6 w-28 shrink-0 rounded-sm border px-1 text-xs ${FOCUS_RING}`}
                        aria-label={t('slides.anim.effectOf', { label })}
                        value={p.anim.type}
                        onChange={(e) =>
                          setAnimEffect(p.boxId, p.index, e.currentTarget.value as SlideAnimType)
                        }
                      >
                        {effectOptionsOf(p.category, t).map((o) => (
                          <option key={o.value} value={o.value}>
                            {o.label}
                          </option>
                        ))}
                      </select>
                      {/* Disparador (la 1.ª siempre abre paso; se deja editable igual). */}
                      <select
                        class={`border-border bg-surface text-text h-6 w-32 shrink-0 rounded-sm border px-1 text-xs ${FOCUS_RING}`}
                        aria-label={t('slides.anim.triggerOf', { label })}
                        value={p.anim.trigger ?? 'click'}
                        disabled={i === 0}
                        title={i === 0 ? t('slides.anim.firstIsClick') : undefined}
                        onChange={(e) =>
                          setAnimTrigger(
                            p.boxId,
                            p.index,
                            e.currentTarget.value as SlideAnimTrigger,
                          )
                        }
                      >
                        {TRIGGER_OPTIONS.map((o) => (
                          <option key={o.value} value={o.value}>
                            {t(o.labelKey)}
                          </option>
                        ))}
                      </select>
                      <CampoSegundos
                        label={t('slides.anim.duration')}
                        aria={t('slides.anim.durationOf', { label })}
                        valor={duracionDe(p.anim)}
                        max={DUR_MAX}
                        disabled={p.anim.type === 'appear' || p.anim.type === 'disappear'}
                        onChange={(ms) => setAnimTime(p.boxId, p.index, 'dur', ms)}
                      />
                      <CampoSegundos
                        label={t('slides.anim.delay')}
                        aria={t('slides.anim.delayOf', { label })}
                        valor={retardoDe(p.anim) || undefined}
                        max={DUR_MAX}
                        onChange={(ms) => setAnimTime(p.boxId, p.index, 'delay', ms)}
                      />
                      <button
                        type="button"
                        class={`text-text-muted hover:bg-selected inline-flex h-6 w-6 shrink-0 items-center justify-center rounded-sm disabled:opacity-30 ${FOCUS_RING}`}
                        aria-label={t('slides.anim.moveUp', { label })}
                        title={t('common.moveUp')}
                        disabled={i === 0}
                        onClick={() => moveAnim(p.anim.order, -1)}
                      >
                        <EditorIcon name="chevronUp" size="md" />
                      </button>
                      <button
                        type="button"
                        class={`text-text-muted hover:bg-selected inline-flex h-6 w-6 shrink-0 items-center justify-center rounded-sm disabled:opacity-30 ${FOCUS_RING}`}
                        aria-label={t('slides.anim.moveDown', { label })}
                        title={t('common.moveDown')}
                        disabled={i === activePlan.length - 1}
                        onClick={() => moveAnim(p.anim.order, 1)}
                      >
                        <EditorIcon name="chevronDown" size="md" />
                      </button>
                      <button
                        type="button"
                        class={`text-text-muted hover:bg-selected inline-flex h-6 w-6 shrink-0 items-center justify-center rounded-sm ${FOCUS_RING}`}
                        aria-label={t('slides.anim.remove', { label })}
                        title={t('slides.effect.remove')}
                        onClick={() => removeAnimAt(p.boxId, p.index)}
                      >
                        <EditorIcon name="close" size="md" />
                      </button>
                    </li>
                  );
                })}
              </ul>
            )}
          </div>
        )}

        {bottom === 'chart' &&
          (selChart ? (
            <div class="border-border bg-surface flex max-h-60 shrink-0 flex-col border-t">
              <div class="flex items-center justify-between px-3 pt-1.5">
                <span class="text-text text-xs font-semibold">{t('slides.chartData')}</span>
                <span class="sytue-meta-dense">{t('slides.chart.hint')}</span>
              </div>
              {/* Con el dedo el aspecto son dos filas de 44 px y no dejaba ver la tabla: corren juntos. */}
              <div class="flex min-h-0 flex-1 flex-col pointer-coarse:overflow-y-auto">
                <AspectoDelGrafico
                  chart={selChart.chart!}
                  onChange={(patch) => patchChart(selChart.id, patch)}
                />
                <div class="min-h-0 flex-1 overflow-auto px-3 pt-1 pb-2 pointer-coarse:flex-none">
                  <table class="border-collapse">
                    <tbody>
                      {(() => {
                        const grid = selChart.chart!.grid;
                        const cols = Math.max(
                          2,
                          grid.reduce((m, r) => Math.max(m, r.length), 0),
                        );
                        return grid.map((row, r) => (
                          <tr key={r}>
                            {Array.from({ length: cols }, (_, c) => (
                              <td key={c} class="p-0.5">
                                <input
                                  class={`border-border bg-surface text-text h-6 min-h-[24px] w-20 rounded-sm border px-1 text-xs ${FOCUS_RING} ${r === 0 || c === 0 ? 'font-medium' : ''}`}
                                  value={row[c] ?? ''}
                                  aria-label={t('table.cellAt', { row: r + 1, col: c + 1 })}
                                  onInput={(e) =>
                                    setChartCell(
                                      selChart.chart!,
                                      selChart.id,
                                      r,
                                      c,
                                      e.currentTarget.value,
                                    )
                                  }
                                />
                              </td>
                            ))}
                          </tr>
                        ));
                      })()}
                    </tbody>
                  </table>
                </div>
              </div>
              {/* Los cuatro botones se llaman «Fila»/«Columna» en pantalla: sin
                  aria-label, un lector de pantalla anunciaba dos «Fila» iguales y
                  una de ellas borraba. Botones y celdas con suelo de 24 px: `h-6` son
                  21 cuando 1 rem eran 14 px, y así medían en producción (2026-09-21). */}
              <div class="border-border flex shrink-0 items-center gap-1 border-t px-3 py-1">
                <button
                  type="button"
                  class={`text-text-muted hover:bg-bg-subtle inline-flex h-6 min-h-[24px] items-center gap-1 rounded-sm px-2 text-xs ${FOCUS_RING}`}
                  aria-label={t('slides.chart.addRow')}
                  title={t('slides.chart.addRow')}
                  onClick={() => addChartRow(selChart.chart!, selChart.id)}
                >
                  <EditorIcon name="plus" size="sm" /> {t('common.row')}
                </button>
                <button
                  type="button"
                  class={`text-text-muted hover:bg-bg-subtle inline-flex h-6 min-h-[24px] items-center gap-1 rounded-sm px-2 text-xs ${FOCUS_RING}`}
                  aria-label={t('slides.chart.addCol')}
                  title={t('slides.chart.addCol')}
                  onClick={() => addChartCol(selChart.chart!, selChart.id)}
                >
                  <EditorIcon name="plus" size="sm" /> {t('common.column')}
                </button>
                <div aria-hidden="true" class="bg-border mx-1 h-4 w-px" />
                <button
                  type="button"
                  class={`text-text-muted hover:bg-bg-subtle inline-flex h-6 min-h-[24px] items-center gap-1 rounded-sm px-2 text-xs disabled:opacity-30 ${FOCUS_RING}`}
                  aria-label={t('slides.chart.removeRow')}
                  title={t('slides.chart.removeRow')}
                  disabled={selChart.chart!.grid.length <= 2}
                  onClick={() => delChartRow(selChart.chart!, selChart.id)}
                >
                  <EditorIcon name="minus" size="sm" /> {t('common.row')}
                </button>
                <button
                  type="button"
                  class={`text-text-muted hover:bg-bg-subtle inline-flex h-6 min-h-[24px] items-center gap-1 rounded-sm px-2 text-xs disabled:opacity-30 ${FOCUS_RING}`}
                  aria-label={t('slides.chart.removeCol')}
                  title={t('slides.chart.removeCol')}
                  disabled={selChart.chart!.grid.reduce((m, r) => Math.max(m, r.length), 0) <= 2}
                  onClick={() => delChartCol(selChart.chart!, selChart.id)}
                >
                  <EditorIcon name="minus" size="sm" /> {t('common.column')}
                </button>
              </div>
            </div>
          ) : (
            <div class="border-border bg-surface shrink-0 border-t px-3 py-3">
              <p class="sytue-meta">{t('slides.chart.pick')}</p>
            </div>
          ))}

        {bottom === 'object' && (
          <ObjetoPanel
            box={selConnObj ? null : selBoxObj}
            conn={selConnObj}
            conEnlace={!editingMaster}
            onChange={cambiarAspecto}
            onFlip={(eje) => organize(`flip-${eje}`)}
            onCrop={(crop) => {
              if (selBoxObj) recortarImagen(selBoxObj.id, crop);
            }}
            onReplace={(f) => {
              if (selBoxObj) leerImagen(f, (src) => reemplazarImagen(selBoxObj.id, src));
            }}
          >
            {/* En un teléfono no hay mini-barra: su texto alternativo, aquí. */}
            {selBoxObj && conAlternativa(selBoxObj) && (
              <span class="md:hidden">
                <CampoAlt box={selBoxObj} onAlt={ponerAlt} />
              </span>
            )}
            {selBoxObj?.kind === 'media' && !selConnObj && (
              <RecortarMedio
                key={selBoxObj.id}
                box={selBoxObj}
                locale={ctx.locale}
                onChange={cambiarAspecto}
              />
            )}
          </ObjetoPanel>
        )}

        {bottom === 'subs' &&
          (selBoxObj?.kind === 'media' ? (
            <SubtitulosPanel
              box={selBoxObj}
              onChange={(tracks) => setMediaTracks(selBoxObj.id, tracks)}
            />
          ) : (
            <div class="border-border bg-surface shrink-0 border-t px-3 py-3">
              <p class="sytue-meta">{t('slides.subs.pick')}</p>
            </div>
          ))}

        {bottom === 'theme' && curCustomTheme && (
          <TemaPanel
            theme={curCustomTheme}
            onPatch={(patch) => patchTheme(curCustomTheme.id, patch)}
            onDelete={() => deleteTheme(curCustomTheme.id)}
          />
        )}

        {bottom === 'protect' && (
          <ProteccionPanel
            protect={model.protect}
            slideLocked={diapoBloqueada(model, slide.id)}
            boxLocked={selBox !== null && cajaBloqueada(model, selBox)}
            hayCaja={selBox !== null && !editingMaster}
            puede={!model.protect || esPropietario() || conClave}
            onProtect={(clave) => {
              if (clave !== '') presentarNueva(AMBITO_DIAPOS, clave);
              apply({ protect: {} });
              if (clave !== '') claveRef.current = clave;
              setConClave(claveRef.current !== '');
            }}
            onToggleSlide={() =>
              setProtect({ slides: alternarId(model.protect?.slides, slide.id) })
            }
            onToggleBox={() => {
              if (selBox !== null) setProtect({ boxes: alternarId(model.protect?.boxes, selBox) });
            }}
            onToggleMaster={() =>
              setProtect({ master: model.protect?.master === true ? undefined : true })
            }
            onPassword={(clave) => {
              presentarNueva(AMBITO_DIAPOS, clave);
              setProtect({}); // el guardado lleva la contraseña vigente y la nueva
              claveRef.current = clave;
              setConClave(true);
            }}
            onUnlock={(clave) => {
              claveRef.current = clave;
              presentarClave(clave);
              setConClave(true);
            }}
            onOff={() => {
              apply({ protect: undefined });
              claveRef.current = '';
              setConClave(false);
            }}
          />
        )}

        {bottom === 'smartart' &&
          (selSmart ? (
            <div class="border-border bg-surface flex max-h-52 shrink-0 flex-col border-t">
              <div class="flex items-center justify-between px-3 pt-1.5">
                <span class="text-text text-xs font-semibold">{t('slides.smartart.items')}</span>
                <span class="sytue-meta-dense">
                  {t(
                    selSmart.smartart!.layout === 'hierarchy'
                      ? 'smartart.hint.hierarchy'
                      : 'smartart.hint.items',
                  )}
                </span>
              </div>
              <ul class="min-h-0 flex-1 overflow-y-auto px-2 py-1">
                {selSmart.smartart!.items.map((it, i) => {
                  const smart = selSmart.smartart!;
                  const isHier = smart.layout === 'hierarchy';
                  const level = it.level ?? 0;
                  const maxLevel = (smart.items[i - 1]?.level ?? 0) + 1;
                  return (
                    <li key={i} class="flex items-center gap-1 py-0.5">
                      {isHier && (
                        <>
                          <button
                            type="button"
                            class={`text-text-muted hover:bg-selected inline-flex h-6 w-6 items-center justify-center rounded-sm disabled:opacity-30 ${FOCUS_RING}`}
                            aria-label={t('item.outdent', { n: i + 1 })}
                            title={t('indent.decreaseLabel')}
                            disabled={i === 0 || level === 0}
                            onClick={() => indentSmartItem(smart, selSmart.id, i, -1)}
                          >
                            <EditorIcon name="chevronLeft" size="md" />
                          </button>
                          <button
                            type="button"
                            class={`text-text-muted hover:bg-selected inline-flex h-6 w-6 items-center justify-center rounded-sm disabled:opacity-30 ${FOCUS_RING}`}
                            aria-label={t('item.indent', { n: i + 1 })}
                            title={t('indent.increaseLabel')}
                            disabled={i === 0 || level >= maxLevel}
                            onClick={() => indentSmartItem(smart, selSmart.id, i, 1)}
                          >
                            <EditorIcon name="chevronRight" size="md" />
                          </button>
                        </>
                      )}
                      <input
                        class={`border-border bg-surface text-text placeholder:text-text-subtle h-7 min-w-0 flex-1 rounded-sm border px-1.5 text-xs ${FOCUS_RING}`}
                        style={isHier ? { marginLeft: `${level * 14}px` } : undefined}
                        value={it.text}
                        aria-label={t('item.text', { n: i + 1 })}
                        placeholder={t('slides.smartart.itemText')}
                        onInput={(e) => setSmartText(smart, selSmart.id, i, e.currentTarget.value)}
                      />
                      <button
                        type="button"
                        class={`text-text-muted hover:bg-selected inline-flex h-6 w-6 items-center justify-center rounded-sm disabled:opacity-30 ${FOCUS_RING}`}
                        aria-label={t('item.moveUp', { n: i + 1 })}
                        title={t('common.moveUp')}
                        disabled={i === 0}
                        onClick={() => moveSmartItem(smart, selSmart.id, i, -1)}
                      >
                        <EditorIcon name="chevronUp" size="md" />
                      </button>
                      <button
                        type="button"
                        class={`text-text-muted hover:bg-selected inline-flex h-6 w-6 items-center justify-center rounded-sm disabled:opacity-30 ${FOCUS_RING}`}
                        aria-label={t('item.moveDown', { n: i + 1 })}
                        title={t('common.moveDown')}
                        disabled={i === smart.items.length - 1}
                        onClick={() => moveSmartItem(smart, selSmart.id, i, 1)}
                      >
                        <EditorIcon name="chevronDown" size="md" />
                      </button>
                      <button
                        type="button"
                        class={`text-text-muted hover:bg-selected inline-flex h-6 w-6 items-center justify-center rounded-sm disabled:opacity-30 ${FOCUS_RING}`}
                        aria-label={t('item.remove', { n: i + 1 })}
                        title={t('slides.smartart.removeItem')}
                        disabled={smart.items.length <= 1}
                        onClick={() => removeSmartItem(smart, selSmart.id, i)}
                      >
                        <EditorIcon name="close" size="md" />
                      </button>
                    </li>
                  );
                })}
              </ul>
              <div class="border-border flex shrink-0 items-center gap-1 border-t px-3 py-1">
                <button
                  type="button"
                  class={`text-text-muted hover:bg-bg-subtle inline-flex h-6 min-h-[24px] items-center gap-1 rounded-sm px-2 text-xs ${FOCUS_RING}`}
                  aria-label={t('slides.smartart.addItem')}
                  title={t('slides.smartart.addItem')}
                  onClick={() => addSmartItem(selSmart.smartart!, selSmart.id)}
                >
                  <EditorIcon name="plus" size="sm" /> {t('slides.smartart.item')}
                </button>
              </div>
            </div>
          ) : (
            <div class="border-border bg-surface shrink-0 border-t px-3 py-3">
              <p class="sytue-meta">{t('slides.smartart.pick')}</p>
            </div>
          ))}
      </div>

      {presenting !== null && (
        <Presentation
          model={modeloPresentado}
          start={presenting}
          presenter={presentMod}
          docId={ctx.doc.id}
          onExit={exitPresentation}
          {...(narrando ? { narrar } : {})}
          {...(castAvisar ? { onSlide: castAvisar } : {})}
          {...(ensayando ? { onRehearsed: (ms) => void guardarEnsayo(ms) } : {})}
        />
      )}
      {pasesOpen && (
        <PasesDialog
          model={model}
          soloLectura={ctx.soloLectura}
          mini={(i) => (
            <PresenterSlide
              model={model}
              slide={model.slides[i]!}
              step={Number.MAX_SAFE_INTEGER}
              w={64}
              index={i}
            />
          )}
          onGuardar={(shows) => {
            if (!igual(shows, model.shows ?? [])) apply({ shows });
          }}
          onPresentar={(pase, modo) => startPresentation(modo, pase)}
          onClose={() => setPasesOpen(false)}
        />
      )}
      {reutilizando && (
        <ReutilizarDialog
          docId={ctx.doc.id}
          locale={ctx.locale}
          mini={(m, i) => (
            <PresenterSlide
              model={m}
              slide={m.slides[i]!}
              step={Number.MAX_SAFE_INTEGER}
              w={176}
              index={i}
            />
          )}
          onInsertar={insertarReutilizadas}
          onComentarios={traerComentarios}
          onSinVoz={() =>
            notify({
              tone: 'warning',
              title: t('slides.narration.importFailed'),
              description: t('slides.narration.importFailed.detail'),
            })
          }
          onClose={() => setReutilizando(false)}
        />
      )}
      {castOpen && (
        <CastDialog
          open
          titulo={ctx.title}
          docId={ctx.doc.id}
          onClose={() => setCastOpen(false)}
          onStarted={startCast}
        />
      )}
    </div>
  );
}
