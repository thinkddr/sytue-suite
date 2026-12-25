/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Al cambiar el zoom se sigue viendo lo mismo: el punto del documento que estaba en un
 * sitio de la ventana (bajo el cursor, con la rueda) se queda en él.
 */

type Medida = Pick<HTMLElement, 'offsetTop' | 'offsetLeft' | 'offsetWidth' | 'offsetHeight'>;
type Ventana = Pick<HTMLElement, 'scrollLeft' | 'scrollTop' | 'clientHeight'>;

/** Dónde cae un punto respecto a una hoja: la fracción de ella y, si cae fuera, los píxeles
 *  que faltan o sobran, que no crecen con el zoom. */
interface EnHoja {
  fraccion: number;
  fuera: number;
}

export interface Ancla {
  /** El número de orden de la hoja, desde cero. */
  hoja: number;
  /** El punto de la ventana. */
  x: number;
  y: number;
  enX: EnHoja;
  enY: EnHoja;
  /** Esa hoja es la que se mira: lo que hay en medio de la ventana sigue siendo suyo. */
  seMira?: boolean;
}

const situar = (d: number, largo: number): EnHoja => {
  const dentro = Math.min(Math.max(d, 0), largo);
  return { fraccion: largo > 0 ? dentro / largo : 0, fuera: d - dentro };
};

/** Apunta qué punto del documento hay en (x, y) de la ventana. */
export function anclar(
  v: Omit<Ventana, 'clientHeight'>,
  hojas: readonly Medida[],
  x: number,
  y: number,
): Ancla | null {
  const [px, py] = [v.scrollLeft + x, v.scrollTop + y];
  let hoja = -1;
  let cerca = Infinity;
  hojas.forEach((h, i) => {
    const lejos =
      Math.abs(situar(py - h.offsetTop, h.offsetHeight).fuera) * 1e6 +
      Math.abs(situar(px - h.offsetLeft, h.offsetWidth).fuera);
    if (lejos < cerca) [cerca, hoja] = [lejos, i];
  });
  const h = hojas[hoja];
  if (!h) return null;
  return {
    hoja,
    x,
    y,
    enX: situar(px - h.offsetLeft, h.offsetWidth),
    enY: situar(py - h.offsetTop, h.offsetHeight),
  };
}

/** El desplazamiento que lo deja centrado a lo ancho. */
export const enMedio = (v: Pick<HTMLElement, 'scrollWidth' | 'clientWidth'>): number =>
  (v.scrollWidth - v.clientWidth) / 2;

/** Lo que mide la página a la que se ajusta el zoom; de dos en dos, lo de la mayor de las dos. */
export function queAjusta(
  paginas: readonly { ancho: number; alto: number }[],
  numero: number,
  dos: boolean,
): { ancho: number; alto: number } {
  const i = Math.min(Math.max(numero, 1), paginas.length) - 1;
  const { ancho, alto } = paginas[i]!;
  const otra = dos ? paginas[i ^ 1] : undefined;
  return { ancho: Math.max(ancho, otra?.ancho ?? 0), alto: Math.max(alto, otra?.alto ?? 0) };
}

/** De dónde a dónde va esa caja a lo ancho de la página, vista con ese giro. */
export function aLoAncho(
  c: { x: number; y: number; ancho: number; alto: number },
  p: { ancho: number; alto: number },
  giro: number,
): [number, number] {
  const deLado = giro % 180 !== 0;
  const [en, mide, largo] = deLado ? [c.y, c.alto, p.alto] : [c.x, c.ancho, p.ancho];
  const [desde, hasta] = [en, en + mide];
  return giro === 90 || giro === 180 ? [largo - hasta, largo - desde] : [desde, hasta];
}

/** Desplaza la ventana para que ese punto vuelva a su sitio, con las hojas ya cambiadas. */
export function volverAlAncla(v: Ventana, hojas: readonly Medida[], a: Ancla): void {
  const h = hojas[a.hoja];
  if (!h) return;
  let cima = h.offsetTop + a.enY.fraccion * h.offsetHeight + a.enY.fuera - a.y;
  if (a.seMira) {
    const suya = h.offsetTop - v.clientHeight / 2; // con esa cima, empieza en medio
    cima = Math.min(Math.max(cima, Math.ceil(suya)), Math.floor(suya + h.offsetHeight));
  }
  v.scrollTop = cima;
  v.scrollLeft = h.offsetLeft + a.enX.fraccion * h.offsetWidth + a.enX.fuera - a.x;
}
