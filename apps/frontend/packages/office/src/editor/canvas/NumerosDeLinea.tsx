/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Pinta los números de línea (lineas.ts) en el margen izquierdo de cada página o, en unas columnas, al lado
 * de la suya.
 */
import type { JSX } from 'preact';
import { useRef } from 'preact/hooks';
import { leerPagina } from '../pagedecor';
import { numerarLineas, renglonesDe, type Renglon } from './lineas';
import { paginaEn, xDeHoja, type Vista } from './paginacion';
import { MARCA, seccionesDe } from './secciones';
import { TelaEncima, type Lienzo, type TelaProps } from './TelaEncima';

/** El cuerpo del número y lo que lo separa del texto: un cuarto de pulgada, y entre dos columnas la mitad. */
const CUERPO = 12;
const SEPARA = 24;
const SEPARA_EN_COLUMNAS = 12;

/** Lo medido de un bloque: vale mientras no cambien él ni su caja. */
type Medidos = WeakMap<Element, { ancho: number; alto: number; renglones: Renglon[] }>;

export function NumerosDeLinea(props: TelaProps): JSX.Element {
  const { vista } = props;
  const medidos = useRef<Medidos>(new WeakMap());
  return (
    <TelaEncima
      {...props}
      class="sytue-numeros-de-linea"
      pintar={(l, folio) => vista && pintarNumeros(l, folio, vista, medidos.current)}
      alCambiar={(cambios) => {
        const folio = props.folioRef.current;
        for (const { target } of cambios) {
          let n: Node | null = target;
          while (n && n.parentNode !== folio) n = n.parentNode;
          if (n) medidos.current.delete(n as Element);
        }
      }}
    />
  );
}

function pintarNumeros(l: Lienzo, folio: HTMLElement, vista: Vista, medidos: Medidos): void {
  if (!folio.querySelector(':scope>[data-lineas]')) return;
  const { g, arriba, alto, z } = l;
  const { paginas, hojas } = vista;
  const lineas = seccionesDe(folio, leerPagina(folio.querySelector('[data-sytue-page]'))).map(
    (s) => s.pagina.lineas,
  );
  const { left: x0, top: y0 } = folio.getBoundingClientRect();
  const sitios: { seccion: number; pagina: number; x: number; y: number }[] = [];
  let seccion = 0;
  for (const el of folio.children) {
    if (el.matches(MARCA)) seccion++;
    if (!lineas[seccion] || !(el instanceof HTMLElement)) continue;
    const caja = el.getBoundingClientRect();
    if (caja.height === 0) continue;
    const y = (caja.top - y0) / z;
    const de = paginaEn(paginas, y);
    const { offsetWidth: ancho, offsetHeight: alto } = el;
    let m = medidos.get(el);
    if (m?.ancho !== ancho || m.alto !== alto) {
      m = { ancho, alto, renglones: renglonesDe(el, z) };
      // Los de un párrafo que sigue en otra página se mueven sin que cambie su caja.
      if (paginaEn(paginas, y + alto) === de) medidos.set(el, m);
    }
    for (const r of m.renglones) {
      const pagina = paginaEn(paginas, y + r.base);
      const { hoja } = paginas[pagina]!;
      const x = r.columna
        ? (caja.left - x0) / z + r.columna - SEPARA_EN_COLUMNAS
        : xDeHoja(hojas, hoja) + hojas[hoja]!.izquierda - SEPARA;
      sitios.push({ seccion, pagina, x, y: y + r.base });
    }
  }
  g.font = `${CUERPO * z}px Figtree, sans-serif`;
  g.textAlign = 'right';
  numerarLineas(lineas, sitios).forEach((n, i) => {
    const y = y0 + sitios[i]!.y * z;
    if (n > 0 && y >= arriba && y <= arriba + alto) g.fillText(String(n), x0 + sitios[i]!.x * z, y);
  });
}
