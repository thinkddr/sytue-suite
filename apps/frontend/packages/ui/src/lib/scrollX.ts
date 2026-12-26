/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La fila de barra que en móvil NO se pliega: SE DESPLAZA EN HORIZONTAL, como
 * en Outlook o en Docs. Con `flex-wrap` a secas, las barras con muchos controles
 * se repartían en dos, tres o cinco filas —la de una nota de Sytue Notes llegó a
 * ocupar la mitad del teléfono— y el área de trabajo quedaba en un par de
 * líneas. En móvil la fila es UNA y lo que no cabe se alcanza deslizando;
 * desde `md` (768px) cada barra vuelve a su comportamiento de siempre.
 *
 * `FILA_UNICA_EN_MOVIL` es la parte estructural y `MASCARA_SCROLL_X` + `useScrollRestante`
 * el aviso de que queda contenido: en iOS no hay barra de desplazamiento que lo
 * insinúe y «no se ven las opciones» es el defecto que se reporta. Quien monta la
 * barra añade TAMBIÉN el atributo `data-scroll-x`: es lo que el barrido E2E
 * (test/e2e/detector-desbordamiento.mjs) lee para no contar como defecto un
 * desbordamiento deliberado — una barra que desborda a propósito y otra que
 * desborda por error se ven igual desde fuera.
 *
 * El desplazamiento NO recorta los desplegables: `Dropdown` y `Popover` pintan
 * su panel en un portal con posición fija, fuera del árbol que recorta. Era la
 * condición que ponía la cinta de Docs para poder desplazarse (docs/design.md §4)
 * y por eso la cinta de grupos sigue plegándose en vez de deslizarse.
 */
import { useEffect, useRef, useState } from 'preact/hooks';
import type { RefObject } from 'preact';

/**
 * Una fila en móvil: nada se envuelve y lo que no cabe se desplaza de lado.
 * Componerla SOBRE las clases de la barra —el `flex flex-wrap` que ya tenga—,
 * que en `md` y hacia arriba manda lo que la barra ya hiciera.
 */
export const FILA_UNICA_EN_MOVIL =
  'max-md:flex-nowrap max-md:overflow-x-auto max-md:[&>*]:shrink-0';

/**
 * Difuminado de los últimos 24 px. Aplicar SOLO cuando `queda` es cierto. Mide
 * `--sytue-fundido-fin`, que `useScrollRestante` alarga cuando la tira acaba en el canto
 * de una pieza (ver `anchoFundidoFin`); sin ella, 24 px.
 */
export const MASCARA_SCROLL_X =
  '[mask-image:linear-gradient(to_right,#000_calc(100%-var(--sytue-fundido-fin,24px)),transparent)]';

/**
 * El mismo difuminado por el lado de ENTRADA y por los dos. Una fila que se desliza
 * esconde contenido también por la izquierda en cuanto se la corre, y sin aviso por ese
 * lado lo primero —las pestañas del principio— parecía haberse ido. En Fyne es lo que
 * `ui.TiraDeslizable` hace desde siempre: un fundido por cada lado que tenga algo detrás.
 */
export const MASCARA_SCROLL_X_INICIO =
  '[mask-image:linear-gradient(to_right,transparent,#000_24px)]';
export const MASCARA_SCROLL_X_AMBOS =
  '[mask-image:linear-gradient(to_right,transparent,#000_24px,#000_calc(100%-var(--sytue-fundido-fin,24px)),transparent)]';

/**
 * Ancho del difuminado de la derecha de una tira de `fin` px cuyas piezas ocupan, en lo
 * que se ve, los tramos `piezas` ([inicio, fin], en orden). Lo normal son 24 px. Pero si
 * la tira acaba en el canto de una pieza —o en el hueco de después—, esa pieza se lee
 * entera bajo el difuminado y la fila parece acabar ahí: a 390, la cinta de CertiPDF
 * acababa a 1,5 px del canto de «Organizar» y nada decía que seguían «Firmar» y «Vista».
 * Entonces el difuminado se alarga hasta la mitad de esa pieza (sin pasar de 48 px), que
 * se lee cortada: «Organi…». En Fyne es `ui.anchoFundidoFin`.
 */
export function anchoFundidoFin(
  piezas: readonly (readonly [number, number])[],
  fin: number,
): number {
  for (let i = piezas.length - 1; i >= 0; i--) {
    const [a, b] = piezas[i]!;
    if (a >= fin) continue;
    if (b - fin >= 24) return 24; // ya asoma cortada
    return Math.min(Math.max(24, fin - (a + b) / 2), 48);
  }
  return 24;
}

/**
 * La máscara que toca según por dónde quede contenido escondido; ninguna si cabe todo. Con
 * ella van 32 px de margen de desplazamiento por ese lado: lo que se alcanza con el
 * tabulador para fuera de la flecha (24 px, `FlechasTira`) y no debajo, donde ni se ve
 * entero ni se puede pulsar.
 */
export function mascaraScrollX(antes: boolean, queda: boolean): string | false {
  if (antes && queda) return `${MASCARA_SCROLL_X_AMBOS} scroll-px-8`;
  if (antes) return `${MASCARA_SCROLL_X_INICIO} scroll-pl-8`;
  return queda && `${MASCARA_SCROLL_X} scroll-pr-8`;
}

/**
 * Corre SOLO la tira —nunca la página— para que `el` quede dentro, centrado, si no se veía
 * entero. Es para lo que llega YA elegido al montar: la pestaña de la sección en que se
 * está, en una tira que en el teléfono esconde la mitad. `scrollIntoView` desplazaría
 * además la página hasta la tira. En Fyne es `ui.TiraDeslizable.Elegido`.
 */
export function revelarEnTira(tira: HTMLElement, el: HTMLElement): void {
  if (tira.scrollWidth <= tira.clientWidth) return;
  const caja = tira.getBoundingClientRect();
  const p = el.getBoundingClientRect();
  if (p.left < caja.left || p.right > caja.right) {
    tira.scrollLeft += p.left - caja.left - (caja.width - p.width) / 2;
  }
}

/**
 * Observa la fila marcada con `ref` y dice si queda contenido a la derecha (`queda`) y si
 * se ha corrido y lo hay también a la izquierda (`antes`).
 *
 * `depende` es para las barras que se montan CONDICIONALMENTE —la de lote solo
 * existe con selección, y su efecto a secas correría con el ref vacío y no se
 * volvería a enlazar nunca—: cambia de falso a verdadero cuando la barra acaba
 * de aparecer, y el efecto entonces sí encuentra el nodo. Quien monta siempre
 * su fila no lo pasa.
 */
export function useScrollRestante<T extends HTMLElement>(
  depende?: unknown,
): {
  ref: RefObject<T | null>;
  queda: boolean;
  antes: boolean;
} {
  const ref = useRef<T>(null);
  const [queda, setQueda] = useState(false);
  const [antes, setAntes] = useState(false);
  useEffect(() => {
    const el = ref.current;
    if (!el) return;
    const medir = (): void => {
      const sigue = Math.ceil(el.scrollLeft + el.clientWidth) < el.scrollWidth;
      setQueda(sigue);
      // Medio píxel de holgura: con zoom, el desplazamiento en reposo no siempre es 0 exacto.
      setAntes(el.scrollLeft > 0.5);
      // El difuminado de la derecha se alarga si la tira acaba en el canto de una pieza
      // (`anchoFundidoFin`). Va en el estilo y no en el estado: cambia con cada píxel de
      // desplazamiento y repintar la tira por eso sobra.
      let ancho = 24;
      if (sigue) {
        const caja = el.getBoundingClientRect();
        const piezas = [...el.children].map((h) => {
          const r = h.getBoundingClientRect();
          return [r.left - caja.left, r.right - caja.left] as const;
        });
        ancho = anchoFundidoFin(piezas, el.clientWidth);
      }
      if (ancho === 24) el.style.removeProperty('--sytue-fundido-fin');
      else el.style.setProperty('--sytue-fundido-fin', `${ancho}px`);
    };
    medir();
    el.addEventListener('scroll', medir, { passive: true });
    // Cambia con el ancho de la ventana y con el propio contenido (el número de
    // acciones depende de permisos, de la selección…); el observer cubre los dos
    // casos sin un listener de resize aparte.
    const ro = new ResizeObserver(medir);
    ro.observe(el);
    return () => {
      el.removeEventListener('scroll', medir);
      ro.disconnect();
    };
  }, [depende]);
  return { ref, queda, antes };
}

/**
 * Lo que corre la tira cada flecha de `FlechasTira`: su ancho menos los dos difuminados
 * (24 px cada uno), para que lo que estaba cortado bajo uno quede entero, y nunca menos
 * de medio ancho. En Fyne es `ui.pasoTira`.
 */
export function pasoTira(ancho: number): number {
  return Math.max(ancho - 48, ancho / 2);
}

/**
 * Corre la tira casi un ancho hacia `sentido` (1, hacia el final; -1, hacia el principio):
 * suave, salvo con `prefers-reduced-motion`, que salta.
 */
export function desplazarTira(tira: HTMLElement, sentido: 1 | -1): void {
  const quieto = window.matchMedia?.('(prefers-reduced-motion: reduce)').matches ?? false;
  tira.scrollBy({
    left: sentido * pasoTira(tira.clientWidth),
    behavior: quieto ? 'auto' : 'smooth',
  });
}
