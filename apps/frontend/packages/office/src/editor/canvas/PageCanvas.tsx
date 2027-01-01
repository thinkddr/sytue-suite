/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * PageCanvas — lienzo del editor para kind `document` (BLUEPRINT.md §6.5):
 * folio A4 blanco centrado con sombra sobre el gris del lienzo, contenteditable
 * cuyo HTML ES el modelo (solo se re-aplica al DOM cuando cambia contentEpoch,
 * nunca por tecla), zoom por transform scale con origen superior-centro y
 * repartido en páginas de verdad (paginacion.ts y Paginas.tsx). La tipografía
 * de contenido del folio (.sytue-page: Inter, h1–h3, listas, tablas con bordes)
 * vive en editor.css (§8), igual que --editor-canvas-bg y --editor-ruler-margin.
 */
import type { JSX } from 'preact';
import { useEffect, useRef, useState } from 'preact/hooks';
import { saneaHtmlDeDocumento, useFitInViewport, useMobileBack } from '@sytue/ui';
import { intlTag } from '@sytue/i18n';
import type { DocsT } from '../../i18n';
import type { CursorPos, EditorContext } from '../types';
import { parseOptions } from '../formfields';
import { anclarPos, cursorPosKey, peerName } from '../state/cursors';
import { readTrackFlag, withTrackFlag } from '../trackchanges';
import { setEditorRoot, setRastreo, trackDelete, trackInsert } from './exec';
import { atenderAtajoDeTexto } from './atajos';
import {
  autoformatear,
  autoformatoActivo,
  deshacerAutoformato,
  olvidarAutoformato,
} from './autoformato';
import {
  alternarCasilla,
  alternarCasillasDeLaSeleccion,
  casillaDelClic,
  trasNuevoElemento,
} from './casillas';
import { autocorregir } from './autocorregir';
import { ECUACION } from '../ecuaciones';
import { atenderEcuaciones, ecuacionElegida, elegirEcuacion } from './ecuaciones';
import { trasNuevoParrafo, vestirLoNuevo } from './estilos';
import { repasarFormatos } from './formatoRastreado';
import { moverHistoria, olvidarHistoria } from './historia';
import { brochaArmada } from '../brocha';
import { abrirEnlace, centrarCursor, REGLA_CONCENTRACION } from './vista';
import { cursorEnPunto } from '../../cursorEnPunto';
import { leerAutocorreccion } from '../recuerdos';
import { hydrateEmbeds, stripEmbedLive } from './embedDom';
import { useSeccionesProtegidas } from './seccionesProtegidas';
import { quitarTabulaciones, tabular } from './tabulaciones';
import { teclaTab } from './teclaTab';
import { MIN_ZOOM } from './metrics';
import { leerNumeroDePagina } from '../numeroPagina';
import { leerPagina, margenesPagina, medidasPagina } from '../pagedecor';
import { Ruler } from './Ruler';
import { CuadroOverlay } from './CuadroOverlay';
import { ImageOverlay } from './ImageOverlay';
import { DibujoHost } from '../dibujo/DibujoHost';
import { CAMPO, paginaEn, ponerNumero } from './paginacion';
import { borrarJuntoACuadro } from './cuadros';
import { borrarSalto } from './ordenesDeSeccion';
import { CLASES, REGION } from './secciones';
import { HojasDelante, HojasDetras } from './Paginas';
import { MarcasOcultas } from './MarcasOcultas';
import { NumerosDeLinea } from './NumerosDeLinea';
import { usePaginas } from './usePaginas';
import './superficies.css';

/**
 * Soporte de encabezado/pie (§ tarea 1): estilo mínimo inyectado una vez.
 * El posicionado de las regiones va INLINE en su HTML (que ES el modelo y viaja
 * al export) y en qué página, de paginacion.ts; aquí solo una pista visible cuando
 * la región queda vacía. Mismo patrón de <style> inyectado que Disposición/Vista.
 */
const HF_STYLE_ID = 'sytue-editor-doc-hf';
function ensureHeaderFooterStyle(t: DocsT): void {
  if (typeof document === 'undefined') return;
  let el = document.getElementById(HF_STYLE_ID);
  if (!el) {
    el = document.createElement('style');
    el.id = HF_STYLE_ID;
    document.head.appendChild(el);
  }
  // Las pistas son TEXTO VISIBLE y van en el idioma de la interfaz; JSON.stringify
  // las entrecomilla y escapa para `content` (una comilla suelta en la traducción
  // rompería la regla entera y con ella el resto del bloque).
  el.textContent =
    '.sytue-editor .sytue-page [data-doc-header],.sytue-editor .sytue-page [data-doc-footer]{color:#475569;}' +
    // Región vacía: pista tenue para poder localizarla y hacer clic.
    CLASES.flatMap((clase) =>
      (['', 'first', 'even'] as const).map((cual) => {
        const de = cual && ` (${t(`insert.region.${cual}`)})`;
        const pista = JSON.stringify(t(`insert.${clase}`) + de);
        return `.sytue-editor .sytue-page [data-doc-${clase}="${cual}"]:empty::before{content:${pista};opacity:.4;}`;
      }),
    ).join('');
}

/** Aire vertical del folio sobre el lienzo gris (§6.5: margin 32px auto). */
const PAGE_GAP = 32;
/** Alto de reserva del caret cuando el rect colapsado no da altura (línea vacía). */
const CARET_FALLBACK_H = 18;

/* ---------- Cursores remotos (Docs): mapeo offset ↔ DOM ----------
 * El caret/selección de un peer se serializa como offsets de texto dentro del
 * folio (CursorPos kind 'doc'); aquí se convierten a/desde el DOM para pintar un
 * caret fino, el resaltado de selección y la etiqueta. Todo EFÍMERO: si un offset
 * no resuelve (contenido divergente entre peers entre adopciones), no se pinta.
 * Mismo recorrido de nodos de texto que setCaretOffsetIn de sheets. */

/** Offset de texto de (node, offset) dentro de root (cuenta el texto visible). */
const textOffsetIn = (root: HTMLElement, node: Node, offset: number): number => {
  const range = document.createRange();
  range.selectNodeContents(root);
  range.setEnd(node, offset);
  return range.toString().length;
};

/** Ancla/foco de la selección actual como offsets en root; null si cae fuera. */
const docSelectionOffsets = (root: HTMLElement): { anchor: number; focus: number } | null => {
  const sel = window.getSelection();
  if (!sel || sel.rangeCount === 0) return null;
  const { anchorNode, anchorOffset, focusNode, focusOffset } = sel;
  if (!anchorNode || !focusNode) return null;
  if (!root.contains(anchorNode) || !root.contains(focusNode)) return null;
  return {
    anchor: textOffsetIn(root, anchorNode, anchorOffset),
    focus: textOffsetIn(root, focusNode, focusOffset),
  };
};

/** Localiza (node, offset) de un offset de texto recorriendo los nodos de texto. */
const pointAtOffset = (
  root: HTMLElement,
  offset: number,
): { node: Node; offset: number } | null => {
  let remaining = Math.max(0, offset);
  const walk = (node: Node): { node: Node; offset: number } | null => {
    if (node.nodeType === Node.TEXT_NODE) {
      const len = node.textContent?.length ?? 0;
      if (remaining <= len) return { node, offset: remaining };
      remaining -= len;
      return null;
    }
    for (const child of Array.from(node.childNodes)) {
      const hit = walk(child);
      if (hit) return hit;
    }
    return null;
  };
  return walk(root);
};

/** Rect del caret (colapsado) en un offset; reserva al rect del contenedor. */
const caretRectAtOffset = (root: HTMLElement, offset: number): DOMRect | null => {
  const pt = pointAtOffset(root, offset);
  if (!pt) return null;
  const range = document.createRange();
  range.setStart(pt.node, pt.offset);
  range.collapse(true);
  const rects = range.getClientRects();
  if (rects.length > 0) return rects[0] ?? null;
  const el = pt.node.nodeType === Node.TEXT_NODE ? pt.node.parentElement : (pt.node as HTMLElement);
  return el ? el.getBoundingClientRect() : null;
};

/** Rects (por línea) de la selección [a,b] de un peer; vacío si no resuelve. */
const selectionRectsAt = (root: HTMLElement, a: number, b: number): DOMRect[] => {
  const p1 = pointAtOffset(root, Math.min(a, b));
  const p2 = pointAtOffset(root, Math.max(a, b));
  if (!p1 || !p2) return [];
  const range = document.createRange();
  range.setStart(p1.node, p1.offset);
  range.setEnd(p2.node, p2.offset);
  return Array.from(range.getClientRects());
};

/** Posición de un peer reubicada por las ediciones ajenas desde que llegó (ver el efecto). */
interface Anclado {
  /** La posición tal como llegó: si el peer manda otra, se parte de ella. */
  origen: CursorPos;
  pos: Extract<CursorPos, { kind: 'doc' }>;
  /** El texto del folio sobre el que `pos` era cierta. */
  texto: string;
}

/** Caret de un peer ya en coordenadas del folio (px de maqueta, sin escalar). */
interface PeerCaretView {
  id: string;
  name: string;
  color: string;
  /** Clave de posición: reinicia el desvanecido de la etiqueta al moverse. */
  posKey: string;
  caret: { left: number; top: number; height: number };
  sel: { left: number; top: number; width: number; height: number }[];
}

/** Si el clic cae sobre un enlace, lo sigue (salvo al arrastrar, con Mayús o con la brocha). */
function seguirEnlace(
  page: HTMLElement | null,
  event: MouseEvent,
  contenedor?: HTMLElement,
): boolean {
  if (!page || event.button !== 0 || event.shiftKey || event.altKey) return false;
  const ambito = contenedor ?? page;
  const a = (event.target as Element | null)?.closest?.('a[href]');
  if (!a || !ambito.contains(a)) return false;
  const forzado = event.ctrlKey || event.metaKey;
  if (!forzado) {
    if (brochaArmada()) return false;
    const sel = document.getSelection();
    if (sel && !sel.isCollapsed && sel.anchorNode && ambito.contains(sel.anchorNode)) return false;
  }
  event.preventDefault();
  abrirEnlace(page, a.getAttribute('href') ?? '');
  return true;
}

export function PageCanvas({ ctx }: { ctx: EditorContext }): JSX.Element {
  const t = ctx.t;
  const scrollRef = useRef<HTMLDivElement>(null);
  const pageRef = useRef<HTMLDivElement>(null);
  /** Wrapper escalado (transform: scale(zoom)): sistema de coordenadas de los
   *  cursores remotos (sus offsets → rects se pasan a este espacio, sin escalar). */
  const wrapRef = useRef<HTMLDivElement>(null);
  const throttleRef = useRef<number | null>(null);
  const measureRef = useRef<() => void>(() => undefined);
  const lastStatsRef = useRef({ pages: 0, page: 0 });
  /** Cursores remotos ya resueltos a coordenadas del folio (para el render). */
  const [peerCarets, setPeerCarets] = useState<PeerCaretView[]>([]);
  const ancladosRef = useRef<Map<string, Anclado>>(new Map());
  /* Menú del desplegable de un campo de formulario (modo rellenar): opciones a
   * mostrar y posición en viewport. null = cerrado. */
  const [selectMenu, setSelectMenu] = useState<{
    field: HTMLElement;
    options: string[];
    top: number;
    left: number;
  } | null>(null);
  const selectMenuRef = useRef<HTMLDivElement>(null);
  useMobileBack(selectMenu !== null, () => setSelectMenu(null));
  useFitInViewport(selectMenuRef, selectMenu !== null, { vertical: true });
  const formFill = ctx.ui.formFill;
  const track = ctx.ui.track;
  const [isNarrow, setIsNarrow] = useState<boolean>(() =>
    typeof window !== 'undefined' && typeof window.matchMedia === 'function'
      ? window.matchMedia('(max-width: 767px)').matches
      : false,
  );
  useEffect(() => {
    if (typeof window === 'undefined' || typeof window.matchMedia !== 'function') return;
    const mq = window.matchMedia('(max-width: 767px)');
    const onChange = (): void => setIsNarrow(mq.matches);
    onChange();
    mq.addEventListener?.('change', onChange);
    return () => mq.removeEventListener?.('change', onChange);
  }, []);
  const mobileReflow = Boolean(ctx.ui.mobileView) && isNarrow;
  const mobileReadOnly = Boolean(ctx.ui.mobileReadMode) && isNarrow;
  // El contenido solo se monta al cambiar de época. Estas refs dan al efecto los
  // valores más recientes sin convertir cada pulsación en un remontaje del DOM.
  const loadRef = useRef({
    content: ctx.content,
    track: ctx.ui.track,
    setUi: ctx.setUi,
    setPageSetup: ctx.setPageSetup,
  });
  /** La capa de la página que está pintada, tal cual. */
  const capaPaginaRef = useRef('');
  loadRef.current = {
    content: ctx.content,
    track: ctx.ui.track,
    setUi: ctx.setUi,
    setPageSetup: ctx.setPageSetup,
  };

  const zoom = ctx.ui.zoom / 100;
  const { w: pageW, h: pageH } = medidasPagina(ctx.pageSetup);
  const margenes = margenesPagina(ctx.pageSetup);
  // Las páginas de verdad; sin ellas (vista móvil de corrido), las que saldrían a ojo.
  const { vista, llevarRegion } = usePaginas(pageRef, scrollRef, ctx.pageSetup, !mobileReflow);
  /** Lo que ocupa la hoja más ancha: cada sección tiene la suya. */
  const anchoMayor = Math.max(pageW, ...(vista?.hojas.map((h) => h.ancho) ?? []));
  /* Centrado del folio a cualquier zoom: `margin:auto` colapsa a 0 cuando el
   * interior (pageW, sin escalar) es más ancho que el exterior (escalado) y el
   * folio se va a la derecha. Este margen admite valores negativos y centra la
   * caja escalada (= lo que auto daría ya a zoom ≥ 1). */
  const centerMargin = (anchoMayor * zoom - pageW) / 2;

  /* Estadísticas (§6.5). offsetHeight y las páginas van en px de maqueta (sin escalar);
   * scrollTop va en px visuales, así que se divide por el zoom. Solo se informa cuando
   * algo cambia. */
  const measure = (): void => {
    const page = pageRef.current;
    const scroller = scrollRef.current;
    // offsetHeight 0 = el folio no se está pintando (en móvil le cede la pantalla
    // al panel lateral, EditorLayout): medirlo daría «1 de 1» y borraría de la
    // barra de estado el recuento bueno, que sigue siendo válido.
    if (!page || !scroller || page.offsetHeight === 0) return;
    const pages = vista?.paginas.length ?? Math.max(1, Math.ceil(page.offsetHeight / pageH));
    // El aire ya no escala con el zoom (padding ÷ zoom), así que en pantalla mide
    // PAGE_GAP a secas; el folio sí escala.
    const y = (scroller.scrollTop - PAGE_GAP) / zoom;
    const current = vista
      ? paginaEn(vista.paginas, y) + 1
      : Math.min(pages, Math.max(1, Math.floor(y / pageH) + 1));
    const last = lastStatsRef.current;
    if (last.pages !== pages || last.page !== current) {
      lastStatsRef.current = { pages, page: current };
      ctx.reportStats({ pages, page: current });
    }
  };
  measureRef.current = measure;

  /* Throttle de 500 ms para las mediciones disparadas por tecleo (§6.5). */
  const measureSoon = (): void => {
    if (throttleRef.current !== null) return;
    throttleRef.current = window.setTimeout(() => {
      throttleRef.current = null;
      measureRef.current();
    }, 500);
  };

  /* Pistas de las regiones vacías, en el idioma de la interfaz. */
  useEffect(() => {
    ensureHeaderFooterStyle(t);
  }, [t]);

  /* Registra el root editable en exec (§3) al montar; lo retira al desmontar. */
  useEffect(() => {
    setEditorRoot(pageRef.current);
    return () => {
      setEditorRoot(null);
      if (throttleRef.current !== null) window.clearTimeout(throttleRef.current);
    };
  }, []);

  /* Campo de número de página (§ tarea 1): «Página X de Y» en vivo. Lo pone el reparto en
   * páginas; en la vista móvil de corrido, que no las tiene, la que se está viendo. Se escribe
   * por DOM directo (no emite `input`) para no disparar autosave en cada scroll; el ELEMENTO
   * [data-page-field] sí persiste en el HTML del folio. */
  useEffect(() => {
    if (!mobileReflow) return;
    const campos = pageRef.current?.querySelectorAll(CAMPO) ?? [];
    for (const el of campos) {
      const { desde } = leerNumeroDePagina(el.getAttribute('data-page-field'));
      ponerNumero(el, ctx.stats.page - 1 + desde, ctx.stats.pages);
    }
  }, [mobileReflow, ctx.stats.page, ctx.stats.pages, ctx.contentEpoch]);

  /* El HTML solo se re-aplica al DOM en cambio de época (carga, adopción remota,
   * restauración de versión): así el caret sobrevive a cada tecla (§6.5). El modo
   * «control de cambios» viaja como sentinela invisible al frente del contenido
   * (readTrackFlag): se retira antes de montar el HTML y se refleja en ui.track,
   * de modo que reabrir un doc «en revisión» lo restaura (persistencia por-doc).
   * Se lee ui.track SIN declararlo dependencia a propósito: este efecto solo debe
   * correr al cambiar la época, no al conmutar el modo (re-montar el HTML pisaría
   * la edición en vuelo). */
  useEffect(() => {
    const page = pageRef.current;
    if (!page) return;
    const latest = loadRef.current;
    const { on, html } = readTrackFlag(latest.content);
    // El contenido lo pudo escribir un coautor (o quien canjeó un enlace de
    // edición, ADR 0052, también de otra organización): se sanea antes de montarlo
    // para que un `<img onerror>`/`<svg onload>` no ejecute en esta sesión.
    page.innerHTML = saneaHtmlDeDocumento(html) || '<p><br></p>';
    olvidarHistoria(page); // sus nodos ya no están
    if (on !== latest.track) latest.setUi({ track: on });
    // La página (tamaño, márgenes y papel) la guarda el documento: la de este, o la de siempre.
    const capa = page.querySelector('[data-sytue-page]');
    capaPaginaRef.current = capa?.outerHTML ?? '';
    latest.setPageSetup(leerPagina(capa));
    // Paradas de tabulación de Word: dependen de lo que mide el texto, así que se recolocan
    // cuando llegan las fuentes.
    tabular(page);
    void document.fonts?.ready.then(() => page.isConnected && tabular(page));
    measureRef.current();
  }, [ctx.contentEpoch]);

  // Las secciones que solo pueden cambiar otros: va detrás del montaje, que es lo que retrata.
  useSeccionesProtegidas(pageRef, ctx);

  /* Bloques de embed (informes Power BI): tras montar el HTML, mintea el artefacto
   * server-side (BFF /api/embed) y enmarca el informe en un iframe sandbox. El iframe
   * vive FUERA del modelo (stripEmbedLive lo retira del autosave); solo el placeholder
   * + snapshot persisten. El AbortController cancela fetches/listeners al re-montar
   * (nueva época) o desmontar; cada época re-hidrata desde el HTML ya limpio. */
  useEffect(() => {
    const page = pageRef.current;
    if (!page) return;
    const ctrl = new AbortController();
    hydrateEmbeds(page, ctrl.signal);
    return () => ctrl.abort();
  }, [ctx.contentEpoch]);

  /* Las ecuaciones: su MathML vive en su sombra, fuera del modelo (canvas/ecuaciones.ts). */
  useEffect(() => (pageRef.current ? atenderEcuaciones(pageRef.current) : undefined), []);

  /* Zoom, orientación o márgenes alteran el recuento/posición de páginas. */
  useEffect(() => {
    measureRef.current();
  }, [ctx.ui.zoom, ctx.pageSetup, vista]);

  /* Ajuste inicial al ancho. Un folio A4 mide 816px y el editor abría siempre al
   * 100 %: en un teléfono de 320px se salían 2.226px y el documento se leía
   * arrastrando de lado. Solo se hace UNA vez y solo si no cabe — a partir de
   * ahí manda el deslizador de la barra de estado. */
  const autoFit = useRef(false);
  useEffect(() => {
    if (mobileReflow) return;
    const scroller = scrollRef.current;
    if (autoFit.current || !scroller || scroller.clientWidth === 0) return;
    autoFit.current = true;
    const disponible = scroller.clientWidth - PAGE_GAP;
    if (disponible >= pageW) return;
    ctx.setUi({ zoom: Math.max(MIN_ZOOM, Math.floor((disponible / pageW) * 100)) });
    // pageW entra por si el documento abre apaisado; `ctx` no, para no re-entrar
    // en cada cambio de estado del editor (la guarda ya lo impediría, pero esto
    // evita recorrer el efecto en cada tecla).
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [pageW, mobileReflow]);

  /* Cursor remoto — ENVÍO: publica el caret/selección local (offsets de texto en
   * el folio) a los peers en cada cambio de selección; el transporte agrupa por
   * tiempo (throttle) y degrada sin WS. Locales estables para exhaustive-deps. */
  const { sendCursor, peerCursors, contentEpoch, pageSetup, cursorDots } = ctx;
  useEffect(() => {
    const page = pageRef.current;
    if (!page) return;
    const onSel = (): void => {
      const off = docSelectionOffsets(page);
      if (!off) return;
      // Anclado a la identidad de los caracteres si la secuencia coincide con el folio;
      // si no (se acaba de teclear), solo offsets.
      const dots = cursorDots.aPuntos((page.textContent ?? '').length, off);
      sendCursor({ kind: 'doc', anchor: off.anchor, focus: off.focus, ...dots });
    };
    document.addEventListener('selectionchange', onSel);
    return () => document.removeEventListener('selectionchange', onSel);
  }, [sendCursor, cursorDots]);

  /* Cursor remoto — RENDER: resuelve los offsets de cada peer a rects en el
   * espacio del folio (resta el rect del wrapper y divide por el zoom, que la capa
   * vuelve a aplicar). useEffect (no layout) declarado DESPUÉS del montaje del
   * contenido (arriba): lee el HTML ya aplicado en el mismo commit de contentEpoch.
   * Las coordenadas son relativas al wrapper (se desplaza entero) → estables bajo scroll. */
  useEffect(() => {
    const page = pageRef.current;
    const wrap = wrapRef.current;
    if (!page || !wrap) return;
    const wr = wrap.getBoundingClientRect();
    const z = zoom || 1;
    const out: PeerCaretView[] = [];
    const texto = page.textContent ?? '';
    const anclados = new Map<string, Anclado>();
    for (const pc of peerCursors) {
      if (pc.pos.kind !== 'doc') continue;
      // Anclado al texto: el offset llegó con el texto de ENTONCES; si otra persona
      // editó antes de él desde que lo recibimos, se reubica (state/cursors.ts).
      const previo = ancladosRef.current.get(pc.id);
      // Con los puntos de la secuencia, exacto; sin ellos (o sin coincidir con el folio), la
      // heurística sobre el texto.
      const exacto =
        pc.pos.anchorDot && pc.pos.focusDot
          ? cursorDots.aOffsets(texto.length, {
              anchorDot: pc.pos.anchorDot,
              focusDot: pc.pos.focusDot,
            })
          : null;
      const pos: Extract<CursorPos, { kind: 'doc' }> = exacto
        ? { ...pc.pos, ...exacto }
        : previo && previo.origen === pc.pos
          ? anclarPos(previo.pos, previo.texto, texto)
          : pc.pos;
      anclados.set(pc.id, { origen: pc.pos, pos, texto });
      const caretR = caretRectAtOffset(page, pos.focus);
      if (!caretR) continue;
      const sel =
        pos.anchor === pos.focus
          ? []
          : selectionRectsAt(page, pos.anchor, pos.focus).map((r) => ({
              left: (r.left - wr.left) / z,
              top: (r.top - wr.top) / z,
              width: r.width / z,
              height: r.height / z,
            }));
      out.push({
        id: pc.id,
        name: peerName(pc.name, t('header.peerUnnamed')),
        color: pc.color,
        posKey: cursorPosKey(pc.pos),
        caret: {
          left: (caretR.left - wr.left) / z,
          top: (caretR.top - wr.top) / z,
          height: caretR.height / z || CARET_FALLBACK_H,
        },
        sel,
      });
    }
    ancladosRef.current = anclados;
    setPeerCarets(out);
  }, [peerCursors, contentEpoch, zoom, pageSetup, vista, cursorDots, t]);

  /* Modo «Rellenar formulario» (§ campos): el folio pasa a solo lectura
   * (contentEditable=false, abajo en el JSX) pero los campos siguen interactivos.
   * Aquí se marca el folio (data-form-fill, para editor.css) y se ajusta cada
   * campo: el de texto se hace isla editable; casilla/desplegable se hacen
   * focalizables por teclado. Se re-aplica también al recargar el contenido
   * (contentEpoch), porque los campos se re-parsean desde el HTML. */
  useEffect(() => {
    const page = pageRef.current;
    if (!page) return;
    page.toggleAttribute('data-form-fill', formFill);
    page.querySelectorAll<HTMLElement>('[data-formfield]').forEach((field) => {
      const type = field.getAttribute('data-formfield');
      const name = field.getAttribute('data-name') ?? '';
      if (type === 'text') {
        if (formFill) field.contentEditable = 'true';
        else field.removeAttribute('contenteditable'); // hereda del folio (editable como autor)
      } else if (formFill) {
        field.setAttribute('tabindex', '0');
      } else {
        field.removeAttribute('tabindex');
      }
      // Semántica accesible SOLO en modo rellenar (cuando los campos son interactivos):
      // se aplica al DOM vivo, no al HTML persistido, para sobrevivir al saneado. Sin ella
      // el lector de pantalla leía un <span> desnudo (casilla/desplegable sin rol ni estado).
      if (formFill) {
        field.setAttribute('aria-label', name);
        if (type === 'checkbox') {
          field.setAttribute('role', 'checkbox');
          field.setAttribute(
            'aria-checked',
            field.getAttribute('data-checked') === '1' ? 'true' : 'false',
          );
        } else if (type === 'select') {
          field.setAttribute('role', 'button');
          field.setAttribute('aria-haspopup', 'true');
          const val = field.getAttribute('data-value');
          if (val) field.setAttribute('aria-label', `${name}, ${val}`);
        }
      } else {
        for (const a of ['role', 'aria-checked', 'aria-haspopup', 'aria-label'])
          field.removeAttribute(a);
      }
    });
    if (!formFill) setSelectMenu(null);
  }, [formFill, ctx.contentEpoch]);

  /* Interceptación de la edición SOLO con el modo activo (sin él: cero coste, la
   * edición nativa queda intacta). `beforeinput` permite preventDefault y aplicar
   * la transformación rastreada; getTargetRanges da EXACTAMENTE lo que el navegador
   * iba a borrar (un grafema o la selección). Lo no cubierto (Intro, formato, IME,
   * pegar con formato/imágenes) se deja pasar nativo: follow-up documentado en exec.ts. */
  useEffect(() => {
    const page = pageRef.current;
    if (!page || !track) return;
    const onBeforeInput = (event: InputEvent): void => {
      const type = event.inputType;
      if (type === 'insertText' && event.data !== null) {
        event.preventDefault();
        trackInsert(event.data);
      } else if (type === 'insertFromPaste' || type === 'insertFromDrop') {
        const text = event.dataTransfer?.getData('text/plain') ?? '';
        // Sin texto plano (imagen/HTML sin texto, o navegador sin dataTransfer aquí):
        // NO se cancela, se deja el pegado nativo (sin rastrear) para no perder datos.
        if (!text) return;
        event.preventDefault();
        trackInsert(text); // MVP: solo texto plano
      } else if (type.startsWith('delete')) {
        const target = event.getTargetRanges()[0];
        // Borde/estructura (Retroceso al inicio del párrafo…): sin nada que borrar,
        // se deja el comportamiento nativo (unir párrafos sin rastrear).
        if (!target || target.collapsed) return;
        event.preventDefault();
        trackDelete(target, type.includes('Backward') || type === 'deleteByCut');
      }
    };
    page.addEventListener('beforeinput', onBeforeInput as EventListener);
    setRastreo(true);
    return () => {
      page.removeEventListener('beforeinput', onBeforeInput as EventListener);
      setRastreo(false);
    };
  }, [track]);

  /* Autoformato Markdown al escribir (canvas/autoformato.ts) y las casillas de las listas
   * de casillas. Fuera con el control de cambios (lo tecleado lo inserta trackInsert, que
   * no sabe de formato), al rellenar un formulario y en solo lectura. */
  const cambiaObjetos = !formFill && !ctx.soloLectura && !mobileReadOnly;
  const editable = !track && cambiaObjetos;
  useEffect(() => {
    const page = pageRef.current;
    if (!page || !editable) return;
    const onBeforeInput = (event: InputEvent): void => {
      // «Deshacer» del menú del sistema o de un gesto del teléfono, sin tecla.
      if (event.inputType === 'historyUndo' || event.inputType === 'historyRedo') {
        if (moverHistoria(page, event.inputType === 'historyRedo')) event.preventDefault();
        return;
      }
      if (/^deleteContent(?:Backward|Forward)$/.test(event.inputType)) {
        const atras = event.inputType === 'deleteContentBackward';
        if (borrarJuntoACuadro(page, atras) || borrarSalto(page, atras)) event.preventDefault();
        return;
      }
      if (autoformatoActivo() && autoformatear(page, event)) return;
      autocorregir(page, event, leerAutocorreccion());
    };
    const onDown = (event: MouseEvent): void => {
      olvidarAutoformato();
      const li = event.button === 0 ? casillaDelClic(page, event.target, event.clientX) : null;
      if (!li) return;
      // La casilla no es texto: el clic la marca y no mueve el cursor.
      event.preventDefault();
      alternarCasilla(li);
      page.dispatchEvent(new Event('input', { bubbles: true }));
    };
    page.addEventListener('beforeinput', onBeforeInput as EventListener);
    page.addEventListener('mousedown', onDown);
    return () => {
      olvidarAutoformato();
      page.removeEventListener('beforeinput', onBeforeInput as EventListener);
      page.removeEventListener('mousedown', onDown);
    };
  }, [editable]);

  /* Abrir un enlace del documento al pulsarlo (los de la tabla de contenidos y demás
   * anclas internas llevan a su sitio del folio; los externos se abren en otra pestaña).
   * Arrastrar para seleccionar, Mayús+clic o la brocha armada no navegan, salvo con
   * Ctrl/⌘, para poder elegir o formatear el texto del enlace; el teclado y Ctrl+K siguen
   * editándolo. */
  useEffect(() => {
    const page = pageRef.current;
    if (!page) return;
    const onClick = (event: MouseEvent): void => {
      seguirEnlace(page, event, page);
    };
    page.addEventListener('click', onClick);
    return () => page.removeEventListener('click', onClick);
  }, []);

  /* Modo concentración: se atenúa todo menos el bloque del cursor, que se queda a media
   * altura. Va en una regla con el número del bloque y no en una clase: el HTML del folio ES
   * el documento, y una clase se guardaría. */
  const [bloqueVivo, setBloqueVivo] = useState(0);
  const concentrado = ctx.ui.concentracion === true;
  useEffect(() => {
    const page = pageRef.current;
    if (!page || !concentrado) return;
    const seguir = (): void => {
      const n = document.getSelection()?.focusNode;
      if (!n || n === page || !page.contains(n)) return;
      let el: Node = n;
      while (el.parentNode && el.parentNode !== page) el = el.parentNode;
      setBloqueVivo(Array.from(page.children).indexOf(el as Element) + 1);
      if (scrollRef.current) centrarCursor(scrollRef.current);
    };
    seguir();
    document.addEventListener('selectionchange', seguir);
    return () => document.removeEventListener('selectionchange', seguir);
  }, [concentrado]);

  /* Interacción de los campos en modo rellenar: casilla conmuta y desplegable
   * abre su menú (por clic o teclado). El campo de texto se edita nativo (isla
   * contentEditable). Cada cambio emite `input` (burbujea al folio → autosave). */
  useEffect(() => {
    const page = pageRef.current;
    if (!page || !formFill) return;
    const activate = (field: HTMLElement): void => {
      const type = field.getAttribute('data-formfield');
      if (type === 'checkbox') {
        const on = field.getAttribute('data-checked') === '1';
        field.setAttribute('data-checked', on ? '0' : '1');
        field.setAttribute('aria-checked', on ? 'false' : 'true'); // espeja el nuevo estado para el SR
        field.dispatchEvent(new Event('input', { bubbles: true }));
      } else if (type === 'select') {
        const rect = field.getBoundingClientRect();
        setSelectMenu({
          field,
          options: parseOptions(field.getAttribute('data-options') ?? ''),
          top: rect.bottom + 2,
          left: rect.left,
        });
      }
    };
    const fieldOf = (target: EventTarget | null): HTMLElement | null => {
      const el = (target as HTMLElement | null)?.closest?.(
        '[data-formfield]',
      ) as HTMLElement | null;
      return el && page.contains(el) ? el : null;
    };
    const onFieldClick = (event: MouseEvent): void => {
      const field = fieldOf(event.target);
      const type = field?.getAttribute('data-formfield');
      if (field && (type === 'checkbox' || type === 'select')) {
        event.preventDefault();
        activate(field);
      }
    };
    const onFieldKey = (event: KeyboardEvent): void => {
      if (event.key !== 'Enter' && event.key !== ' ') return;
      const field = fieldOf(event.target);
      const type = field?.getAttribute('data-formfield');
      if (field && (type === 'checkbox' || type === 'select')) {
        event.preventDefault();
        activate(field);
      }
    };
    page.addEventListener('click', onFieldClick);
    page.addEventListener('keydown', onFieldKey);
    return () => {
      page.removeEventListener('click', onFieldClick);
      page.removeEventListener('keydown', onFieldKey);
    };
  }, [formFill]);

  /* Cierre del menú del desplegable: clic fuera, Escape o scroll del lienzo. */
  useEffect(() => {
    if (!selectMenu) return;
    const close = (): void => setSelectMenu(null);
    const onDown = (event: MouseEvent): void => {
      if (!(event.target as HTMLElement | null)?.closest?.('[data-formfield-menu]')) close();
    };
    const onKey = (event: KeyboardEvent): void => {
      if (event.key === 'Escape') close();
    };
    const scroller = scrollRef.current;
    document.addEventListener('mousedown', onDown);
    document.addEventListener('keydown', onKey);
    scroller?.addEventListener('scroll', close);
    return () => {
      document.removeEventListener('mousedown', onDown);
      document.removeEventListener('keydown', onKey);
      scroller?.removeEventListener('scroll', close);
    };
  }, [selectMenu]);

  /* Atajos del lienzo (§6.8): los del registro de comandos (editor/comandos.json).
   * Ctrl/Cmd+Z e Y no se capturan: van marcados `canvas` y los atiende el historial
   * nativo del contenteditable. */
  const trasEscapeRef = useRef(false);
  const onKeyDown = (event: KeyboardEvent): void => {
    // Tab es del texto, salvo tras Escape: así se sale de él con el teclado.
    const sale = trasEscapeRef.current;
    trasEscapeRef.current = event.key === 'Escape' || (sale && event.key === 'Shift');
    if (
      event.key === 'Tab' &&
      cambiaObjetos &&
      !sale &&
      !event.ctrlKey &&
      !event.metaKey &&
      !event.altKey &&
      pageRef.current &&
      teclaTab(pageRef.current, event.shiftKey, track)
    ) {
      event.preventDefault();
      return;
    }
    // Ctrl+Z justo tras un autoformato: deja la marca escrita en vez del formato.
    if (deshacerAutoformato(event)) return;
    // Ctrl+Z e Y de lo que se hizo a mano (canvas/historia.ts); si no le toca, el navegador.
    const letra = event.key.toLowerCase();
    if (
      editable &&
      pageRef.current &&
      (event.ctrlKey || event.metaKey) &&
      !event.altKey &&
      (letra === 'z' || (letra === 'y' && !event.shiftKey)) &&
      moverHistoria(pageRef.current, letra === 'y' || event.shiftKey)
    ) {
      event.preventDefault();
      return;
    }
    // El autoformato, en la tecla: el espacio tras «#», el «*» que cierra una negrita…
    if (
      editable &&
      pageRef.current &&
      event.key.length === 1 &&
      !event.ctrlKey &&
      !event.metaKey &&
      !event.altKey
    ) {
      const pulsado = {
        inputType: 'insertText',
        data: event.key,
        isComposing: event.isComposing,
        preventDefault: () => event.preventDefault(),
      };
      if (autoformatoActivo() && autoformatear(pageRef.current, pulsado)) return;
      if (autocorregir(pageRef.current, pulsado, leerAutocorreccion())) return;
    }
    // Ctrl+Alt+Intro (el de Google Docs): marca o desmarca la casilla del cursor.
    const page = pageRef.current;
    if (
      editable &&
      page &&
      event.key === 'Enter' &&
      event.altKey &&
      (event.ctrlKey || event.metaKey) &&
      alternarCasillasDeLaSeleccion(page)
    ) {
      event.preventDefault();
      page.dispatchEvent(new Event('input', { bubbles: true }));
      return;
    }
    // Intro con una ecuación elegida la abre: sin esto, la borraría.
    if (cambiaObjetos && event.key === 'Enter' && !event.shiftKey && ecuacionElegida()) {
      event.preventDefault();
      ctx.setUi({ ecuacion: true });
      return;
    }
    atenderAtajoDeTexto(event, ctx);
  };

  const pageStyle: Record<string, string> = {
    width: `${pageW}px`,
    minHeight: `${pageH}px`,
    padding: margenes.map((m) => `${m}px`).join(' '),
    margin: '0 auto',
    /* Contexto de posicionado para el numerado (::after de Disposición) y las
     * bandas de encabezado/pie, que se anclan al folio. La var expone el margen
     * VIVO para que las bandas se alineen con el área de contenido y sigan los
     * cambios de margen (su HTML referencia var(--doc-page-margin)). */
    position: 'relative',
    // ponytail: una sola variable para las bandas; con márgenes distintos, el izquierdo.
    '--doc-page-margin': `${margenes[3]}px`,
  };
  if (ctx.pageSetup.color) pageStyle.backgroundColor = ctx.pageSetup.color;
  // Divide el navegador, con el diccionario de su `lang`; en los PDF y en la nativa, silabas.go.
  if (ctx.pageSetup.guiones) pageStyle.hyphens = 'auto';
  const papel = ctx.pageSetup.color ?? 'var(--editor-page-bg)';
  /** Un clic en el encabezado o el pie de cualquier página: el de verdad va ahí, con el cursor. */
  const escribirEnRegion = (n: number, pagina: number, punto: MouseEvent): void => {
    const page = pageRef.current;
    const region = page?.querySelectorAll<HTMLElement>(REGION)[n];
    if (!page || !region) return;
    llevarRegion(n, pagina);
    page.focus({ preventScroll: true });
    // El de verdad ya está debajo de la copia que se ha pulsado, que se va al pintar.
    (punto.currentTarget as HTMLElement).style.pointerEvents = 'none';
    const c = cursorEnPunto(punto.clientX, punto.clientY);
    if (c && region.contains(c.nodo)) document.getSelection()?.collapse(c.nodo, c.en);
    else document.getSelection()?.collapse(region, 0);
  };

  return (
    <div
      ref={scrollRef}
      class={
        mobileReflow
          ? 'h-full min-h-0 w-full flex-1 overflow-x-hidden overflow-y-auto px-2.5 py-2.5'
          : 'h-full min-h-0 w-full flex-1 overflow-auto'
      }
      style={{ background: 'var(--editor-canvas-bg)' }}
      onScroll={measure}
    >
      {concentrado && bloqueVivo > 0 && <style>{REGLA_CONCENTRACION(bloqueVivo)}</style>}
      {/* Reserva el ancho VISUAL (escalado) para centrar el folio y alcanzarlo
          con scroll horizontal a cualquier zoom. En vista móvil (reflujo) el
          papel ocupa el 100 % del ancho del teléfono sin escalado ni paneo lateral. */}
      <div
        style={
          mobileReflow ? { width: '100%' } : { width: `${anchoMayor * zoom}px`, margin: '0 auto' }
        }
      >
        <div
          ref={wrapRef}
          style={
            mobileReflow
              ? { position: 'relative', width: '100%' }
              : {
                  position: 'relative', // sistema de coordenadas de la capa de cursores remotos
                  width: `${pageW}px`,
                  margin: `0 ${centerMargin}px`,
                  // El aire es del LIENZO, no del folio: dentro de esta caja lo escala el
                  // transform, así que al 50 % quedaban 16 px y al 200 %, 64. Se divide por el
                  // zoom para que en pantalla midan siempre los 32 px de §6.5.
                  padding: `${PAGE_GAP / zoom}px 0`,
                  transform: `scale(${zoom})`,
                  transformOrigin: 'top center',
                }
          }
        >
          {!mobileReflow && <Ruler ctx={ctx} />}
          <div class="relative isolate">
            {vista && <HojasDetras vista={vista} color={papel} />}
            <div
              ref={pageRef}
              class="sytue-page"
              data-mobile-reflow={mobileReflow ? '' : undefined}
              // El papel: lo que haya dentro es contenido del documento, no cromo (suelo táctil).
              data-sin-tactil
              // En solo lectura o modo lectura móvil el folio NO es editable.
              contentEditable={formFill || ctx.soloLectura || mobileReadOnly ? 'false' : 'true'}
              aria-readonly={ctx.soloLectura || mobileReadOnly ? 'true' : undefined}
              role="textbox"
              tabIndex={0}
              aria-multiline="true"
              aria-label={ctx.title || t('kind.document')}
              // El idioma del documento (su capa de página) o, sin él, el de la interfaz: el
              // corrector del navegador usa el diccionario de este `lang`.
              lang={intlTag(ctx.pageSetup.lang ?? ctx.locale)}
              spellcheck
              style={pageStyle}
              onInput={(event) => {
                // El modo control de cambios viaja como sentinela al frente del HTML
                // persistido (vive en el contenido, que ES el modelo; §control de cambios).
                // stripEmbedLive retira el iframe vivo del embed: solo el placeholder +
                // snapshot persisten (el token ni está en el DOM). Fast-path sin embeds.
                // Al teclear solo cambia el párrafo del cursor; lo demás (pegar, un comando)
                // puede tocar cualquiera. quitarTabulaciones retira sus envoltorios vivos.
                const tipo = (event as InputEvent).inputType ?? '';
                // El elemento nuevo de una lista de casillas nace sin hacer.
                if (tipo === 'insertParagraph') {
                  trasNuevoElemento(event.currentTarget);
                  trasNuevoParrafo(event.currentTarget);
                }
                const tecleo =
                  /^(insertText|insertCompositionText|insertReplacementText|delete)/.test(tipo);
                if (tipo.startsWith('history')) repasarFormatos(event.currentTarget);
                else if (!tecleo) vestirLoNuevo(event.currentTarget);
                tabular(
                  event.currentTarget,
                  tecleo ? (window.getSelection()?.anchorNode ?? null) : null,
                );
                ctx.onContentInput(
                  withTrackFlag(
                    quitarTabulaciones(stripEmbedLive(event.currentTarget.innerHTML)),
                    track,
                  ),
                );
                // La página va en su capa: si la han cambiado —o al deshacerlo—, se pinta la suya.
                const capa = event.currentTarget.querySelector('[data-sytue-page]');
                if ((capa?.outerHTML ?? '') !== capaPaginaRef.current) {
                  capaPaginaRef.current = capa?.outerHTML ?? '';
                  ctx.setPageSetup(leerPagina(capa));
                }
                measureSoon();
              }}
              onKeyDown={onKeyDown}
              onFocus={() => {
                trasEscapeRef.current = false;
              }}
              onClick={(event) => {
                const eq = (event.target as Element).closest<HTMLElement>(ECUACION);
                if (eq && cambiaObjetos) elegirEcuacion(eq);
              }}
              onDblClick={(event) => {
                const eq = (event.target as Element).closest<HTMLElement>(ECUACION);
                if (!eq || !cambiaObjetos) return;
                event.preventDefault();
                elegirEcuacion(eq);
                ctx.setUi({ ecuacion: true });
              }}
            />
            {vista && (
              <HojasDelante
                vista={vista}
                color={papel}
                alPulsarRegion={cambiaObjetos ? escribirEnRegion : undefined}
                alPulsarEnlace={(e) =>
                  seguirEnlace(pageRef.current, e, e.currentTarget as HTMLElement)
                }
              />
            )}
          </div>
          {ctx.ui.marcas && (
            <MarcasOcultas folioRef={pageRef} lienzoRef={scrollRef} vista={vista} zoom={zoom} />
          )}
          <NumerosDeLinea folioRef={pageRef} lienzoRef={scrollRef} vista={vista} zoom={zoom} />
          {/* Capa de cursores remotos: caret fino + resaltado de selección +
              etiqueta, en el espacio del folio (bajo el transform del wrapper).
              FUERA del contenteditable: no contamina el innerHTML (que ES el modelo). */}
          {peerCarets.length > 0 && (
            <div class="pointer-events-none absolute inset-0 overflow-hidden" aria-hidden="true">
              {peerCarets.map((pc) => (
                <div key={pc.id} class="contents">
                  {pc.sel.map((r, i) => (
                    <div
                      key={i}
                      class="absolute rounded-[1px]"
                      style={{
                        left: `${r.left}px`,
                        top: `${r.top}px`,
                        width: `${r.width}px`,
                        height: `${r.height}px`,
                        background: pc.color,
                        opacity: 0.18,
                      }}
                    />
                  ))}
                  <div
                    class="absolute"
                    style={{
                      left: `${pc.caret.left}px`,
                      top: `${pc.caret.top}px`,
                      width: '2px',
                      height: `${pc.caret.height}px`,
                      background: pc.color,
                    }}
                  >
                    <span
                      key={pc.posKey}
                      class="sytue-peer-label text-2xs absolute -top-[15px] left-0 max-w-[160px] truncate rounded-sm px-1 py-px leading-tight font-medium text-white"
                      style={{ background: pc.color }}
                    >
                      {pc.name}
                    </span>
                  </div>
                </div>
              ))}
            </div>
          )}
        </div>
      </div>
      {/* Overlay de imagen: marco + tiradores + mini-toolbar al seleccionar un
          `<img>`. Fuera del wrapper transformado (contenedor `fixed` a viewport),
          por el mismo motivo que el menú de campos. */}
      <ImageOverlay ctx={ctx} />
      <CuadroOverlay ctx={ctx} paginas={vista?.paginas} />
      <DibujoHost ctx={ctx} />
      {/* Menú del desplegable (modo rellenar). Vive FUERA del wrapper con transform
          scale: un ancestro transformado sería el bloque contenedor de un fixed y
          descuadraría las coordenadas de viewport de getBoundingClientRect. */}
      {selectMenu && (
        // onMouseDown solo evita perder el foco; cada opción es un <button> accesible.
        // eslint-disable-next-line jsx-a11y/no-noninteractive-element-interactions
        <div
          data-formfield-menu
          ref={selectMenuRef}
          role="group"
          aria-label={t('formfield.options')}
          class="sytue-menu-surface border-border fixed z-[var(--z-popover)] flex max-h-60 min-w-[8rem] flex-col overflow-auto rounded-lg border p-1 shadow-[var(--shadow-md)]"
          style={{ top: `${selectMenu.top}px`, left: `${selectMenu.left}px` }}
          onMouseDown={(e) => e.preventDefault()}
        >
          {selectMenu.options.length === 0 ? (
            <p class="text-text-muted m-0 px-2 py-1.5 text-xs">{t('formfield.options.empty')}</p>
          ) : (
            selectMenu.options.map((opt) => {
              const current = selectMenu.field.getAttribute('data-value') === opt;
              return (
                <button
                  key={opt}
                  type="button"
                  class={
                    'hover:bg-bg-subtle flex w-full items-center rounded-sm px-2 py-1 text-left text-xs ' +
                    'sytue-focus-ring ' +
                    (current ? 'text-text font-medium' : 'text-text-muted')
                  }
                  onClick={() => {
                    selectMenu.field.setAttribute('data-value', opt);
                    // El botón anuncia «nombre, valor» al elegir (nombre solo no basta para el SR).
                    selectMenu.field.setAttribute(
                      'aria-label',
                      `${selectMenu.field.getAttribute('data-name') ?? ''}, ${opt}`,
                    );
                    selectMenu.field.dispatchEvent(new Event('input', { bubbles: true }));
                    setSelectMenu(null);
                  }}
                >
                  {opt}
                </button>
              );
            })
          )}
        </div>
      )}
    </div>
  );
}
