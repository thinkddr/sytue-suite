/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Panel «Buscar» (BLUEPRINT.md §6.4): búsqueda de texto sobre el lienzo con
 * resaltado amarillo nativo (CSS Custom Highlight API — no muta el HTML del
 * folio, que ES el modelo persistido), navegación siguiente/anterior con
 * contador «n de m». Exporta además las utilidades de rangos/resaltado que
 * reutiliza CommentsPanel (fichero del mismo lote del carril izquierdo).
 *
 * Con una hoja no se busca en el DOM (que sería la celda enfocada): la hoja da un
 * `SearchTarget` (sheets/search.ts) que busca en sus celdas y escribe por el modelo.
 */
import type { JSX } from 'preact';
import { useCallback, useEffect, useRef, useState } from 'preact/hooks';
import { Input, IconButton, useUltimo } from '@sytue/ui';
import { getEditorRoot, matchIndices, replaceRange } from '../canvas/exec';
import type { MatchOptions } from '../canvas/exec';
import { conDeshacer } from '../canvas/historia';
import {
  casarExpresion,
  compilarExpresion,
  presupuesto,
  sustitutoDe,
  type Casado,
  type ErrorDeExpresion,
  type Expresion,
} from '../expresiones';
import { EditorIcon } from '../icons';
import { HIT_ACTIVE_BG, HIT_BG, HIT_INK, getSearchTarget } from '../sheets/search';
import { setEditorHighlight } from '../resaltado';
import type { DocsKey } from '../../i18n';
import type { EditorContext } from '../types';

export { setEditorHighlight };

/* ---------- Utilidades compartidas de rangos y resaltado ---------- */

/** Tope de coincidencias pintadas. */
// ponytail: 500 sobra para folios reales; subir (o paginar) si aparecen documentos-libro.
const MAX_MATCHES = 500;

/**
 * Rangos de todas las apariciones de `query` en los nodos de texto de `root`, en
 * orden de documento. El cotejo (mayúsculas, palabra completa) lo decide
 * `matchIndices` (canvas/exec, puro y con self-test); aquí solo se materializan
 * los rangos DOM. Sin `opts`: insensible a mayúsculas y sin palabra completa
 * (comportamiento previo; lo que espera CommentsPanel al re-anclar).
 */
// ponytail: indexOf por nodo de texto (§6.4): no ve coincidencias partidas
// entre nodos (p. ej. mitad en negrita); un matcher entre nodos llegará con la RGA.
export function findTextRanges(
  root: HTMLElement,
  query: string,
  limit = MAX_MATCHES,
  opts?: MatchOptions,
): Range[] {
  const out: Range[] = [];
  if (query === '') return out;
  const walker = document.createTreeWalker(root, NodeFilter.SHOW_TEXT);
  for (
    let node = walker.nextNode();
    node !== null && out.length < limit;
    node = walker.nextNode()
  ) {
    for (const [start, end] of matchIndices(node.nodeValue ?? '', query, opts)) {
      if (out.length >= limit) break;
      const range = document.createRange();
      range.setStart(node, start);
      range.setEnd(node, end);
      out.push(range);
    }
  }
  return out;
}

const LETRA = /[\p{L}\p{N}_]/u;
const PARRAFO = 'p,h1,h2,h3,h4,h5,h6,li,blockquote,td,th,div,section,nav,figcaption';

export interface HalladoPorExpresion {
  range: Range;
  casado: Casado;
}

/**
 * Las apariciones de una expresión regular, párrafo a párrafo: `^` y `$` son su principio y su
 * final, un salto de línea dentro de él es `\n`, y da igual que haya letras en negrita por
 * medio. El presupuesto de pasos es de la búsqueda entera (expresiones.ts).
 */
export function rangosDeExpresion(
  root: HTMLElement,
  ex: Expresion,
  limit = MAX_MATCHES,
  wholeWord = false,
): HalladoPorExpresion[] {
  const out: HalladoPorExpresion[] = [];
  const gasto = presupuesto();
  let bloque: Element | null = null;
  let trozos: { n: Node; en: number; largo: number }[] = [];
  let texto = '';
  const cerrar = (): void => {
    // El `<br>` que cierra un párrafo lo pone el navegador y no se ve: no cuenta.
    const t = texto.endsWith('\n') ? texto.slice(0, -1) : texto;
    for (const casado of t ? casarExpresion(ex, t, limit - out.length, gasto) : []) {
      const { desde, hasta } = casado;
      if (wholeWord && (LETRA.test(t[desde - 1] ?? '') || LETRA.test(t[hasta] ?? ''))) continue;
      const a = trozos.find((x) => desde >= x.en && desde < x.en + x.largo)!;
      const b = trozos.find((x) => hasta > x.en && hasta <= x.en + x.largo)!;
      const range = document.createRange();
      if (a.n instanceof Text) range.setStart(a.n, desde - a.en);
      else range.setStartBefore(a.n);
      if (b.n instanceof Text) range.setEnd(b.n, hasta - b.en);
      else range.setEndAfter(b.n);
      out.push({ range, casado });
    }
    trozos = [];
    texto = '';
  };
  const pasea = document.createTreeWalker(root, NodeFilter.SHOW_TEXT | NodeFilter.SHOW_ELEMENT);
  for (let n = pasea.nextNode(); n && out.length < limit; n = pasea.nextNode()) {
    const trozo = n instanceof Text ? n.data : n.nodeName === 'BR' ? '\n' : '';
    if (!trozo || n.parentElement?.closest('script,style')) continue;
    const suyo = n.parentElement!.closest(PARRAFO);
    if (suyo !== bloque) cerrar();
    bloque = suyo;
    trozos.push({ n, en: texto.length, largo: trozo.length });
    texto += trozo;
  }
  if (out.length < limit) cerrar();
  return out;
}

/** Cambia un rango por un texto tocando el DOM: hereda el formato de su primera letra. */
function sustituir(range: Range, texto: string): void {
  const n = range.startContainer;
  const bloque = (n instanceof Element ? n : n.parentElement)?.closest(PARRAFO);
  if (n instanceof Text && range.endContainer === n)
    n.replaceData(range.startOffset, range.endOffset - range.startOffset, texto);
  else if (n instanceof Text) {
    const en = range.startOffset;
    range.deleteContents();
    n.insertData(en, texto);
  } else {
    range.deleteContents();
    range.insertNode(document.createTextNode(texto));
  }
  // Un párrafo que se queda sin nada sigue siendo un renglón donde escribir.
  if (bloque && !bloque.textContent && !bloque.querySelector('br,img,svg'))
    bloque.append(document.createElement('br'));
}

const MOTIVO: Record<ErrorDeExpresion, DocsKey> = {
  sintaxis: 'find.regex.invalid',
  noAdmitido: 'find.regex.unsupported',
  larga: 'find.regex.long',
};

/* ---------- Panel ---------- */

const HL_ALL = 'sytue-search';
const HL_ACTIVE = 'sytue-search-active';

/** Alternador de opción de búsqueda (mayúsculas / palabra completa): glifo + aria-pressed. */
const OPT_BTN =
  'inline-flex h-7 min-w-7 shrink-0 items-center justify-center rounded-sm px-1 text-xs font-semibold text-text-muted ' +
  'pointer-coarse:h-[max(44px,2.75rem)] pointer-coarse:min-w-[max(44px,2.75rem)] ' +
  'hover:bg-bg-subtle hover:text-text aria-pressed:bg-selected aria-pressed:text-text ' +
  'sytue-focus-ring';

const REPLACE_BTN =
  'inline-flex h-7 items-center rounded-sm border border-border px-2 text-xs text-text ' +
  'hover:bg-bg-subtle disabled:pointer-events-none disabled:opacity-40 ' +
  'sytue-focus-ring';

/** Pinta todas las coincidencias y la activa; sin API nativa, selecciona la activa (§6.4). */
function paint(list: Range[], activeIndex: number): void {
  const activeRange = list[activeIndex];
  const supported = setEditorHighlight(HL_ALL, list);
  setEditorHighlight(HL_ACTIVE, activeRange ? [activeRange] : []);
  if (!supported && activeRange) {
    const selection = window.getSelection();
    selection?.removeAllRanges();
    selection?.addRange(activeRange);
  }
}

function scrollTo(range: Range | undefined): void {
  range?.startContainer.parentElement?.scrollIntoView({
    block: 'center',
    behavior: matchMedia('(prefers-reduced-motion: reduce)').matches ? 'auto' : 'smooth',
  });
}

export function SearchPanel({ ctx }: { ctx: EditorContext }): JSX.Element {
  const t = ctx.t;
  const [query, setQuery] = useState('');
  const [replaceText, setReplaceText] = useState('');
  const [count, setCount] = useState(0);
  const [active, setActive] = useState(0);
  const [caseSensitive, setCaseSensitive] = useState(false);
  const [wholeWord, setWholeWord] = useState(false);
  // Solo en el documento: la búsqueda de una hoja la hacen sus celdas, no este folio.
  const [regex, setRegex] = useState(false);
  /** Solo en la hoja: todas las del libro y no solo la activa. */
  const [libro, setLibro] = useState(false);
  /** La hoja de la coincidencia activa, cuando se busca en todo el libro. */
  const [donde, setDonde] = useState('');
  const [error, setError] = useState<ErrorDeExpresion | null>(null);
  /** Lo que casó cada rango de una expresión, para sus `$1`. */
  const casadosRef = useRef<Casado[]>([]);
  /** Rangos vivos de la búsqueda actual (objetos DOM: fuera del estado Preact). */
  const rangesRef = useRef<Range[]>([]);
  /** Opciones de cotejo por referencia: las re-búsquedas silenciosas (guardado,
   *  época) las leen siempre frescas, sin depender de la clausura del efecto. */
  const optsRef = useUltimo({ caseSensitive, wholeWord, regex, libro });

  /** Busca en el folio con las opciones vigentes; con una expresión que no vale, lo dice. */
  const buscarEnFolio = useCallback(
    (rawQuery: string): Range[] => {
      const root = getEditorRoot();
      const { regex: esExpresion, libro: _hojas, ...opts } = optsRef.current;
      casadosRef.current = [];
      if (!esExpresion || !root || rawQuery === '') {
        setError(null);
        const q = rawQuery.trim();
        return root !== null && q !== '' ? findTextRanges(root, q, MAX_MATCHES, opts) : [];
      }
      const ex = compilarExpresion(rawQuery, opts.caseSensitive);
      setError('error' in ex ? ex.error : null);
      if ('error' in ex) return [];
      const hallados = rangosDeExpresion(root, ex, MAX_MATCHES, opts.wholeWord);
      casadosRef.current = hallados.map((h) => h.casado);
      return hallados.map((h) => h.range);
    },
    [optsRef],
  );

  /** El texto que entra en la coincidencia `i`. */
  const nuevoTexto = (i: number): string => {
    const c = casadosRef.current[i];
    return c ? sustitutoDe(c, replaceText) : replaceText;
  };

  /** Recalcula las coincidencias con las opciones vigentes; con `jump` salta a la primera. */
  const runSearch = useCallback(
    (rawQuery: string, jump: boolean): void => {
      const q = rawQuery.trim();
      const target = getSearchTarget();
      if (target) {
        const n = target.find(q, optsRef.current);
        setCount(n);
        setActive(0);
        setDonde(target.where(0));
        if (jump && n > 0) target.goTo(0);
        return;
      }
      const list = buscarEnFolio(rawQuery);
      rangesRef.current = list;
      setCount(list.length);
      setActive(0);
      paint(list, 0);
      if (jump) scrollTo(list[0]);
    },
    [optsRef, buscarEnFolio],
  );

  /** Navega a la coincidencia `index` (con vuelta circular). */
  const goTo = (index: number): void => {
    const target = getSearchTarget();
    if (target) {
      const n = target.count();
      if (n === 0) return;
      const next = ((index % n) + n) % n;
      setActive(next);
      setDonde(target.where(next));
      target.goTo(next);
      return;
    }
    const list = rangesRef.current;
    if (list.length === 0) return;
    const next = ((index % list.length) + list.length) % list.length;
    setActive(next);
    paint(list, next);
    scrollTo(list[next]);
  };

  /** Re-busca y activa la primera coincidencia en/ tras `caret` (evita re-emparejar
   *  el texto recién insertado si el reemplazo contiene el término buscado). */
  const researchFromCaret = (caret: Range | null): void => {
    const list = buscarEnFolio(query);
    rangesRef.current = list;
    setCount(list.length);
    let idx = 0;
    if (caret && list.length > 0) {
      const found = list.findIndex(
        (r) => r.compareBoundaryPoints(Range.START_TO_START, caret) >= 0,
      );
      idx = found === -1 ? 0 : found; // sin coincidencia posterior → vuelta al principio
    }
    setActive(idx);
    paint(list, idx);
    scrollTo(list[idx]);
  };

  /** Reemplaza la coincidencia activa y avanza a la siguiente (tras el caret). */
  const replaceOne = (): void => {
    const target = getSearchTarget();
    if (target) {
      const next = target.replace(active, replaceText);
      const n = target.count();
      setCount(n);
      setActive(n === 0 ? 0 : next);
      setDonde(target.where(next));
      if (n > 0) target.goTo(next);
      return;
    }
    const range = rangesRef.current[active];
    if (!range) return;
    replaceRange(range, nuevoTexto(active));
    const sel = window.getSelection();
    researchFromCaret(sel && sel.rangeCount > 0 ? sel.getRangeAt(0).cloneRange() : null);
  };

  /** Reemplaza TODAS las coincidencias en un pase inverso (offsets previos válidos). */
  const replaceAll = (): void => {
    const root = getEditorRoot();
    const q = query.trim();
    const target = getSearchTarget();
    if (target) {
      if (q === '') return;
      target.find(q, optsRef.current);
      target.replaceAll(replaceText);
      runSearch(q, false);
      return;
    }
    if (root === null || q === '') return;
    // ponytail: hasta MAX_MATCHES por clic (mismo tope que el pintado); si un doc
    // supera 500 apariciones, un segundo clic barre las restantes.
    const list = buscarEnFolio(query);
    if (list.length === 0) return;
    const alReves = (cambia: (r: Range, texto: string) => void): void => {
      for (let i = list.length - 1; i >= 0; i -= 1) cambia(list[i]!, nuevoTexto(i));
    };
    // Con el control de cambios cada uno pasa por el teclado, que es quien los marca; sin él,
    // todos a la vez, y Ctrl+Z los deshace de una.
    if (ctx.ui.track) alReves((r, texto) => void replaceRange(r, texto));
    else {
      conDeshacer(root, () => alReves(sustituir));
      root.dispatchEvent(new Event('input', { bubbles: true }));
    }
    runSearch(query, false);
  };

  // Debounce de 300 ms sobre lo tecleado y sobre el cambio de opciones (§6.4).
  useEffect(() => {
    const timer = window.setTimeout(() => runSearch(query, query.trim() !== ''), 300);
    return () => window.clearTimeout(timer);
  }, [query, caseSensitive, wholeWord, regex, libro, runSearch]);

  // Re-búsqueda silenciosa cuando el contenido cambia por debajo: los rangos
  // caducan con el DOM (guardado confirmado, adopción remota o restauración).
  const prevSaveRef = useRef(ctx.save);
  useEffect(() => {
    const before = prevSaveRef.current;
    prevSaveRef.current = ctx.save;
    if (ctx.save === 'saved' && before !== 'saved' && query.trim() !== '') runSearch(query, false);
  }, [ctx.save, query, runSearch]);
  useEffect(() => {
    if (query.trim() !== '') runSearch(query, false);
  }, [ctx.contentEpoch, query, runSearch]);

  // Al cerrar el panel no queda pintura en el lienzo (ni en las celdas de la hoja).
  useEffect(
    () => () => {
      setEditorHighlight(HL_ALL, []);
      setEditorHighlight(HL_ACTIVE, []);
      getSearchTarget()?.find('', optsRef.current);
    },
    [optsRef],
  );

  // La hoja en solo lectura no deja reemplazar: los dos botones se apagan, como en nativo.
  const noReplace = count === 0 || getSearchTarget()?.editable() === false;

  const counterText =
    query.trim() === '' || error !== null
      ? ''
      : count === 0
        ? t('find.noMatches')
        : [t('find.position', { index: active + 1, total: count }), donde]
            .filter(Boolean)
            .join(' · ');

  return (
    <div class="flex flex-col gap-2 p-3">
      {/* Amarillo #FEF08A y melocotón #FED7AA de HIGHLIGHT_PALETTE y negro #0A0A0A de
          CONTENT_PALETTE (§5): colores de CONTENIDO sobre el papel blanco, no tokens de UI. */}
      <style>{`
        ::highlight(${HL_ALL}) { background-color: ${HIT_BG}; color: ${HIT_INK}; }
        ::highlight(${HL_ACTIVE}) { background-color: ${HIT_ACTIVE_BG}; color: ${HIT_INK}; }
      `}</style>

      <Input
        type="search"
        // Id estable: con el panel YA abierto, Ctrl/Cmd+F vuelve a este campo
        // (EditorApp), como el menú Archivo enfoca #editor-title-input.
        id="editor-find-input"
        // El panel solo existe mientras está abierto, y se abre para buscar: el
        // foco entra en el campo, se llegue por el carril o por Ctrl/Cmd+F. Sin
        // esto, el atajo abría el panel y lo tecleado seguía yendo al documento.
        // oxlint-disable-next-line jsx-a11y/no-autofocus
        autofocus
        placeholder={t('find.placeholder')}
        aria-label={t('find.label')}
        invalid={error !== null}
        aria-describedby={error === null ? undefined : 'editor-find-error'}
        leadingIcon={<EditorIcon name="search" size="md" />}
        value={query}
        onInput={(event) => setQuery(event.currentTarget.value)}
        onKeyDown={(event) => {
          if (event.key === 'Enter') {
            event.preventDefault();
            goTo(event.shiftKey ? active - 1 : active + 1);
          }
        }}
      />

      {error !== null && (
        <p id="editor-find-error" role="alert" class="text-danger-text m-0 text-xs">
          {t(MOTIVO[error])}
        </p>
      )}

      <div class="flex items-center gap-1">
        <p class="text-text-muted min-w-0 flex-1 truncate text-xs" aria-live="polite">
          {counterText}
        </p>
        <button
          type="button"
          class={OPT_BTN}
          aria-label={t('find.matchCase')}
          title={t('find.matchCase')}
          aria-pressed={caseSensitive}
          onClick={() => setCaseSensitive((v) => !v)}
        >
          Aa
        </button>
        <button
          type="button"
          class={OPT_BTN}
          aria-label={t('find.wholeWord')}
          title={t('find.wholeWord')}
          aria-pressed={wholeWord}
          onClick={() => setWholeWord((v) => !v)}
        >
          «ab»
        </button>
        {ctx.kind === 'document' && (
          <button
            type="button"
            class={OPT_BTN}
            aria-label={t('find.regex')}
            title={t('find.regex')}
            aria-pressed={regex}
            onClick={() => setRegex((v) => !v)}
          >
            .*
          </button>
        )}
        {ctx.kind === 'spreadsheet' && (
          <button
            type="button"
            class={OPT_BTN}
            aria-label={t('find.wholeBook')}
            title={t('find.wholeBook')}
            aria-pressed={libro}
            onClick={() => setLibro((v) => !v)}
          >
            <EditorIcon name="book" size="sm" />
          </button>
        )}
        <span aria-hidden="true" class="bg-border mx-0.5 h-5 w-px" />
        <IconButton
          size="md"
          label={t('find.previous')}
          showTitle={false}
          title={t('find.previous.title')}
          disabled={count === 0}
          onClick={() => goTo(active - 1)}
        >
          <EditorIcon name="chevronUp" size="md" />
        </IconButton>
        <IconButton
          size="md"
          label={t('find.next')}
          showTitle={false}
          title={t('find.next.title')}
          disabled={count === 0}
          onClick={() => goTo(active + 1)}
        >
          <EditorIcon name="chevronDown" size="md" />
        </IconButton>
      </div>

      <Input
        type="text"
        placeholder={t('find.replace.placeholder')}
        aria-label={t('find.replace.label')}
        value={replaceText}
        onInput={(event) => setReplaceText(event.currentTarget.value)}
        onKeyDown={(event) => {
          if (event.key === 'Enter') {
            event.preventDefault();
            replaceOne();
          }
        }}
      />

      {regex && <p class="text-text-muted m-0 text-xs">{t('find.regex.help')}</p>}

      <div class="flex items-center justify-end gap-1">
        <button type="button" class={REPLACE_BTN} disabled={noReplace} onClick={replaceOne}>
          {t('find.replace.one')}
        </button>
        <button type="button" class={REPLACE_BTN} disabled={noReplace} onClick={replaceAll}>
          {t('find.replace.all')}
        </button>
      </div>
    </div>
  );
}
