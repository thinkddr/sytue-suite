/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Una tela encima del folio: lo que se ve en él sin ser del documento ni mover un renglón, las marcas de
 * lo que no se ve (MarcasOcultas.tsx) y los números de línea (NumerosDeLinea.tsx). Solo se pinta el trozo
 * que está a la vista.
 */
import type { JSX, RefObject } from 'preact';
import { useEffect, useRef } from 'preact/hooks';
import { xDeHoja, type Vista } from './paginacion';

/** Lo que se pinta de más por arriba y por abajo, y lo que se deja correr antes de repetirlo. */
const DE_MAS = 400;
/** Lo que tarda el folio en repartirse al dejar de escribir (usePaginas.ts), y un poco. */
const CALMA = 350;

/** La tela lista para pintar, en px de pantalla, que es en lo que mide el navegador. */
export interface Lienzo {
  g: CanvasRenderingContext2D;
  /** La franja a la vista. */
  arriba: number;
  alto: number;
  /** Lo que mide en ella un px del folio. */
  z: number;
}

export interface TelaProps {
  folioRef: RefObject<HTMLDivElement | null>;
  lienzoRef: RefObject<HTMLDivElement | null>;
  /** Lo que mueve el texto sin tocar el documento: el reparto en páginas y el zoom. */
  vista: Vista | null;
  zoom: number;
}

export function TelaEncima(
  props: TelaProps & {
    class: string;
    pintar: (l: Lienzo, folio: HTMLElement) => void;
    /** Lo que ha cambiado en el folio, antes de volver a pintar. */
    alCambiar?: (cambios: readonly MutationRecord[]) => void;
  },
): JSX.Element {
  const { folioRef, lienzoRef, vista, zoom } = props;
  const telaRef = useRef<HTMLCanvasElement>(null);
  const yaRef = useRef<() => void>(() => undefined);
  const suyo = useRef(props);
  suyo.current = props;

  useEffect(() => {
    const folio = folioRef.current;
    const lienzo = lienzoRef.current;
    if (!folio || !lienzo) return;
    let cuadro = 0;
    let calma = 0;
    let pintadoEn = 0;
    const pintar = (): void => {
      cuadro = 0;
      pintadoEn = lienzo.scrollTop;
      const l = telaRef.current && prepararTela(telaRef.current, folio, lienzo, suyo.current.vista);
      if (l) suyo.current.pintar(l, folio);
    };
    const ya = (): void => {
      if (cuadro === 0) cuadro = requestAnimationFrame(pintar);
    };
    yaRef.current = ya;
    const alCorrer = (): void => {
      if (Math.abs(lienzo.scrollTop - pintadoEn) > DE_MAS / 2) ya();
    };
    const vigia = new MutationObserver((cambios) => {
      suyo.current.alCambiar?.(cambios);
      ya();
      window.clearTimeout(calma);
      calma = window.setTimeout(ya, CALMA);
    });
    vigia.observe(folio, { childList: true, subtree: true, characterData: true, attributes: true });
    const talla = new ResizeObserver(ya);
    talla.observe(lienzo);
    talla.observe(folio);
    lienzo.addEventListener('scroll', alCorrer, { passive: true });
    void document.fonts?.ready.then(ya);
    return () => {
      vigia.disconnect();
      talla.disconnect();
      lienzo.removeEventListener('scroll', alCorrer);
      cancelAnimationFrame(cuadro);
      window.clearTimeout(calma);
    };
  }, [folioRef, lienzoRef]);
  useEffect(() => yaRef.current(), [vista, zoom]);

  return <canvas ref={telaRef} class={props.class} aria-hidden="true" />;
}

/** La tela deshace el zoom de su caja, y llega a los bordes de la hoja más ancha. */
function prepararTela(
  tela: HTMLCanvasElement,
  folio: HTMLElement,
  lienzo: HTMLElement,
  vista: Vista | null,
): Lienzo | undefined {
  const caja = tela.offsetParent?.getBoundingClientRect();
  const g = tela.getContext('2d');
  if (!caja || !g || folio.offsetWidth === 0) return undefined;
  const z = folio.getBoundingClientRect().width / folio.offsetWidth;
  const v = lienzo.getBoundingClientRect();
  const arriba = Math.max(caja.top, v.top - DE_MAS);
  const alto = Math.max(0, Math.min(caja.bottom, v.bottom + DE_MAS) - arriba);
  const nitidez = window.devicePixelRatio || 1;
  const hojas = vista?.hojas ?? [];
  const izquierda = caja.left + Math.min(0, ...hojas.map((_, i) => xDeHoja(hojas, i))) * z;
  const ancho = Math.max(caja.width, ...hojas.map((h) => h.ancho * z));
  tela.width = Math.round(ancho * nitidez);
  tela.height = Math.round(alto * nitidez);
  tela.style.cssText = `top:${(arriba - caja.top) / z}px;left:${(izquierda - caja.left) / z}px;width:${ancho / z}px;height:${alto / z}px`;
  g.setTransform(nitidez, 0, 0, nitidez, -izquierda * nitidez, -arriba * nitidez);
  g.fillStyle = getComputedStyle(tela).color;
  return { g, arriba, alto, z };
}
