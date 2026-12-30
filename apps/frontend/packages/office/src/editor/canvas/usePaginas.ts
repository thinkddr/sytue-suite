/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Cuándo se reparte el folio en páginas (paginacion.ts). Lo que cambia el alto de un bloque reparte
 * antes de que se pinte, para que nada salte; teclear dentro de un renglón, no: basta con mirarlo al
 * parar, por si una llamada de nota ha cambiado de renglón.
 */
import type { RefObject } from 'preact';
import { useCallback, useEffect, useLayoutEffect, useRef, useState } from 'preact/hooks';
import type { PageSetup } from '../types';
import { leerPagina } from '../pagedecor';
import { MARCO } from './cuadros';
import { rangoVivo } from './exec';
import { CAMPO, paginaEn, repartirFolio, type Vista } from './paginacion';
import type { Pagina } from './paginar';
import { REGION, regionEn, seccionesDe, type Clase } from './secciones';

/** Lo que se espera al dejar de escribir. */
const CALMA = 300;

/** El encabezado o el pie que lleva esa página, si lleva. */
export function regionDePagina(folio: Element, p: Pagina, clase: Clase): HTMLElement | undefined {
  if (p.blanca) return undefined;
  const s = seccionesDe(folio, leerPagina(folio.querySelector('[data-sytue-page]')))[p.hoja];
  return s && regionEn(s, clase, p.primera, p.numero % 2 === 0);
}

/** La página del cursor y cómo llevar a ella su encabezado: lo pone el folio repartido en páginas. */
let mando: {
  pagina: () => number;
  llevar: (pagina: number, clase: Clase) => HTMLElement | undefined;
} | null = null;

/** La página en la que está el cursor; 0 si el folio va de corrido. */
export const paginaDelCursor = (): number => mando?.pagina() ?? 0;

/** Trae a esa página su encabezado o su pie, para escribir en él ahí, y lo devuelve. */
export const regionEnPagina = (pagina: number, clase: Clase): HTMLElement | undefined =>
  mando?.llevar(pagina, clase);

export function usePaginas(
  folioRef: RefObject<HTMLDivElement | null>,
  lienzoRef: RefObject<HTMLDivElement | null>,
  pagina: PageSetup,
  activo: boolean,
): { vista: Vista | null; llevarRegion: (region: number, pagina: number) => void } {
  const [vista, setVista] = useState<Vista | null>(null);
  const paginaRef = useRef(pagina);
  paginaRef.current = pagina;
  const enPagina = useRef<number[]>([]);
  const repartirRef = useRef<() => void>(() => undefined);

  useEffect(() => {
    const folio = folioRef.current;
    if (!folio || !activo) return;
    const estilo = document.createElement('style');
    document.head.append(estilo);
    let altos = new WeakMap<Element, number>();
    let clave = '';
    let ultima: Vista | null = null;
    let cuadro = 0;
    let calma = 0;

    const repartir = (): void => {
      cancelAnimationFrame(cuadro);
      window.clearTimeout(calma);
      cuadro = calma = 0;
      // Sin sitio (otra pestaña del móvil lo tapa) no hay nada que medir: vale lo de antes.
      if (folio.offsetHeight === 0) return;
      const arriba = lienzoRef.current?.scrollTop ?? 0;
      const nueva = repartirFolio(folio, paginaRef.current, estilo, enPagina.current);
      if (lienzoRef.current && lienzoRef.current.scrollTop !== arriba)
        lienzoRef.current.scrollTop = arriba;
      vigia.takeRecords(); // los números de página que acaba de escribir
      altos = new WeakMap();
      for (const el of folio.children) altos.set(el, (el as HTMLElement).offsetHeight);
      ultima = nueva;
      const k = JSON.stringify(nueva);
      if (k === clave) return;
      clave = k;
      setVista(nueva);
    };
    repartirRef.current = repartir;
    const ya = (): void => {
      if (cuadro === 0) cuadro = requestAnimationFrame(repartir);
    };

    const vigia = new MutationObserver((cambios) => {
      for (const { target, attributeName } of cambios) {
        if (attributeName?.startsWith('data-')) return ya();
        const el = target instanceof Element ? target : target.parentElement;
        if (!el || el.closest(CAMPO)) continue;
        // Un cuadro que se mueve no cambia de alto, pero su sitio lo pone el reparto.
        if (attributeName === 'style' && el.matches(MARCO)) return ya();
        let bloque: Element | null = el;
        while (bloque && bloque.parentElement !== folio) bloque = bloque.parentElement;
        if (!bloque || altos.get(bloque) !== (bloque as HTMLElement).offsetHeight) return ya();
      }
      window.clearTimeout(calma);
      calma = window.setTimeout(repartir, CALMA);
    });
    vigia.observe(folio, {
      childList: true,
      subtree: true,
      characterData: true,
      attributes: true,
      attributeFilter: [
        'style',
        'class',
        'src',
        'width',
        'height',
        'colspan',
        'rowspan',
        'start',
        'data-width',
        'data-height',
        'data-margins',
        'data-desde',
        'data-first-page-different',
      ],
    });
    folio.addEventListener('load', ya, true); // una imagen que llega
    void document.fonts?.ready.then(ya);
    repartir();
    const mio: typeof mando = {
      pagina: () => {
        const r = rangoVivo();
        const el =
          r?.startContainer instanceof Element ? r.startContainer : r?.startContainer.parentElement;
        if (!r || !el || !ultima) return 0;
        // Un cursor en un párrafo vacío no tiene caja: la del párrafo.
        const caja = r.getClientRects()[0] ?? el.getBoundingClientRect();
        const folioEn = folio.getBoundingClientRect();
        const escala = folioEn.width / folio.offsetWidth || 1;
        return paginaEn(ultima.paginas, (caja.top + caja.height / 2 - folioEn.top) / escala);
      },
      llevar: (pagina, clase) => {
        repartir(); // el que se acaba de crear
        const p = ultima?.paginas[pagina];
        const el = p && regionDePagina(folio, p, clase);
        if (!el) return undefined;
        enPagina.current[Array.from(folio.querySelectorAll(REGION)).indexOf(el)] = pagina;
        repartir();
        return el;
      },
    };
    mando = mio;
    return () => {
      if (mando === mio) mando = null;
      vigia.disconnect();
      folio.removeEventListener('load', ya, true);
      cancelAnimationFrame(cuadro);
      window.clearTimeout(calma);
      estilo.remove();
      repartirRef.current = () => undefined;
      setVista(null);
    };
  }, [activo, folioRef, lienzoRef]);

  // Otro papel u otros márgenes: se reparte ya, sin enseñarlo antes con los de siempre.
  useLayoutEffect(() => repartirRef.current(), [pagina]);

  /** Lleva el encabezado o el pie de verdad a esa página, para escribir en él ahí. */
  const llevarRegion = useCallback((region: number, a: number): void => {
    enPagina.current[region] = a;
    repartirRef.current();
  }, []);

  return { vista, llevarRegion };
}
