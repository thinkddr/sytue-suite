/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Dónde cae un cuadro de texto que se suelta en un punto de la página (CuadroOverlay.tsx): delante de qué
 * párrafo, a qué lado y cuánto se separa y baja. Las cuentas no saben de DOM y son las de la app nativa
 * (`apps/fyne/editor/docus/sitio_cuadro.go`); las dos pasan los vectores de docus-cuadro-texto.json.
 */
import { BAJADA_MAX, CABE, SEPARA_MAX } from './cuadros';
import { selector } from './paginacion';
import type { Pagina } from './paginar';

/** A menos px de eso de un margen o del principio de un párrafo, el cuadro que se suelta se pega. */
const IMAN = 8;
/** Lo que el texto deja a los lados de uno, y lo que mide un renglón: lo que crece el que lo rodea. */
const AIRE = 16;
const RENGLON = 24;
/** El margen de encima con el que un título se separa de lo de antes; más, es que empieza página. */
const AIRE_MAX = 60;
const CON_TEXTO = /^(?:P|H[1-6]|BLOCKQUOTE|UL|OL)$/;

/** Hacia dónde lo lleva una flecha. */
export type Flecha = 'sube' | 'baja' | 'lado';

/** Lo que cuelga del folio, en px suyos, con el cuadro quitado. */
export interface Vecino {
  /** Su puesto entre los elementos del folio, contando el cuadro. */
  i: number;
  arriba: number;
  abajo: number;
  /** El margen que lo separa de lo de antes, si es más que el de aquello: el cuadro va por encima. */
  aire: number;
  /** El cuadro que baja va al lado de sus renglones; una tabla, una imagen o una raya no se rodean. */
  conTexto: boolean;
  /** Dónde empieza el texto de su sección y lo que mide. */
  x: number;
  ancho: number;
}

/** Una página: dónde empieza la hoja y de dónde a dónde va su texto. */
export interface HojaDeTexto {
  y: number;
  arriba: number;
  abajo: number;
}

export interface Suelta {
  vecinos: readonly Vecino[];
  paginas: readonly HojaDeTexto[];
  ancho: number;
  alto: number;
  /** A qué altura estaba. */
  desde: number;
  x: number;
  y: number;
  flecha?: Flecha | undefined;
}

/** El valor de `textBoxMove`; '' si no hay al lado de qué ponerlo. */
export function elegirSitio(s: Suelta): string {
  const { k, y } = enSuPagina(s);
  const a = elegirVecino(s, k, y);
  if (!a) return '';
  const { x, ancho, i } = a.vecino;
  const separa = Math.min(Math.max(s.x - x, 0), Math.max(ancho - s.ancho, 0));
  const izquierda = separa + s.ancho / 2 <= ancho / 2;
  const px = (n: number, tope: number): number => {
    const v = Math.min(Math.max(Math.round(n), 0), tope);
    return !s.flecha && v <= IMAN ? 0 : v;
  };
  return [
    i,
    izquierda ? 'left' : 'right',
    px(izquierda ? separa : ancho - s.ancho - separa, SEPARA_MAX),
    px(a.baja, BAJADA_MAX),
  ].join();
}

const paginaDe = (paginas: readonly HojaDeTexto[], y: number): number =>
  Math.max(
    0,
    paginas.findLastIndex((p) => p.y <= y),
  );

/** En qué página queda y a qué altura: entero en su texto. La flecha que llega al borde pasa a la otra. */
function enSuPagina({ paginas, alto, desde, y, flecha }: Suelta): { k: number; y: number } {
  const k = paginaDe(paginas, flecha ? desde : y);
  const fondo = (n: number): number => Math.max(paginas[n]!.arriba, paginas[n]!.abajo - alto);
  if (flecha === 'baja' && desde >= fondo(k) - 1 && k + 1 < paginas.length)
    return { k: k + 1, y: paginas[k + 1]!.arriba };
  if (flecha === 'sube' && desde <= paginas[k]!.arriba + 1 && k > 0)
    return { k: k - 1, y: fondo(k - 1) };
  return { k, y: Math.min(Math.max(y, paginas[k]!.arriba), fondo(k)) };
}

/** Al lado de qué va y cuánto baja. */
function elegirVecino(
  { vecinos, paginas, ancho, alto, flecha }: Suelta,
  k: number,
  y: number,
): { vecino: Vecino; baja: number } | undefined {
  const { arriba, abajo } = paginas[k]!;
  const n = Math.max(
    0,
    vecinos.findLastIndex((v) => v.arriba <= y + (flecha ? 1 : IMAN)),
  );
  const v = vecinos[n];
  if (!v) return undefined;
  const aqui = (q: Vecino): boolean => paginaDe(paginas, q.arriba) === k;
  const crece = (q: Vecino): number => (alto * (ancho + AIRE)) / q.ancho + RENGLON;
  // El que rodea uno no se parte entre dos páginas: si con él no cabe en la suya, se va a la siguiente.
  const cabe = (q: Vecino): boolean =>
    !q.conTexto || q.arriba <= arriba + 1 || q.abajo + crece(q) <= abajo;
  const conBajada = (q: Vecino): { vecino: Vecino; baja: number } => ({
    vecino: q,
    baja: y - q.arriba + q.aire,
  });

  const antes = vecinos[n - 1];
  const otro = vecinos[n + 1];
  const sigue = otro && aqui(otro) ? otro : undefined;
  if (!v.conTexto) {
    const pasa = flecha ? flecha === 'baja' : !aqui(v) || y > (v.arriba + (sigue?.arriba ?? 0)) / 2;
    return { vecino: sigue && pasa ? sigue : v, baja: 0 };
  }
  if (!aqui(v)) {
    // Viene de la página de antes: con el cuadro se vendrá entero, si cabe en una.
    const suya = paginas[paginaDe(paginas, v.arriba)]!;
    const entero = suya.abajo - v.arriba + v.abajo - arriba + crece(v);
    return sigue && entero > abajo - arriba
      ? { vecino: sigue, baja: 0 }
      : { vecino: v, baja: y - arriba };
  }
  if (y < v.abajo) {
    return !cabe(v) && antes?.conTexto && aqui(antes) ? conBajada(antes) : conBajada(v);
  }
  // Entre dos, el de debajo; al final de la página, el de encima.
  return !flecha && sigue && cabe(sigue) ? { vecino: sigue, baja: 0 } : conBajada(v);
}

/**
 * El sitio del cuadro `el` si su esquina se suelta en ese punto de la ventana. Se mira con él quitado, que
 * es como va a quedar lo que tenga encima. `texto` dice dónde empieza el de la sección de un bloque, en px
 * del folio, y lo que mide; sin `paginas`, el folio va de corrido.
 */
export function sitioDeCuadro(
  root: HTMLElement,
  el: HTMLElement,
  punto: { x: number; y: number },
  escala: number,
  texto: (ancla: Element) => { x: number; ancho: number },
  paginas: readonly Pagina[] | undefined,
  flecha?: Flecha,
): string {
  const folio = root.getBoundingClientRect();
  const alFolio = (y: number): number => (y - folio.top) / escala;
  const suelta = {
    ancho: el.offsetWidth,
    alto: el.offsetHeight,
    desde: alFolio(el.getBoundingClientRect().top),
    x: (punto.x - folio.left) / escala,
    y: alFolio(punto.y),
    flecha,
    paginas: paginas?.length
      ? paginas
          .filter((p) => !p.blanca)
          .map((p) => ({
            y: p.y,
            arriba: p.y + p.arriba,
            abajo: p.notas.length > 0 ? p.yNotas : p.y + p.alto - p.abajo,
          }))
      : [{ y: 0, arriba: 0, abajo: Infinity }],
  };
  const quitado = document.createElement('style');
  quitado.textContent = `${selector(root, el)}{display:none!important}`;
  document.head.append(quitado);
  try {
    const vecinos = Array.from(root.children).flatMap((x, i): Vecino[] => {
      if (x === el || !CABE.test(x.tagName)) return [];
      const r = x.getBoundingClientRect();
      const de = aireDe(x);
      return [
        {
          i,
          arriba: alFolio(r.top),
          abajo: alFolio(r.bottom),
          aire: de < AIRE_MAX ? de : 0,
          conTexto: CON_TEXTO.test(x.tagName),
          ...texto(x),
        },
      ];
    });
    return elegirSitio({ ...suelta, vecinos });
  } finally {
    quitado.remove();
  }
}

function aireDe(el: Element): number {
  const antes = el.previousElementSibling;
  const suyo = parseFloat(getComputedStyle(el).marginTop) || 0;
  const deAntes = antes ? parseFloat(getComputedStyle(antes).marginBottom) || 0 : 0;
  return Math.max(suyo - deAntes, 0);
}
