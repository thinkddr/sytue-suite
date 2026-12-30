/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El comprobador de accesibilidad de Docus: lo que deja fuera a quien lee con un lector de
 * pantalla o ve poco, y que quien escribe puede arreglar. Mira el HTML del folio y los
 * colores ESCRITOS en él (no los del tema del editor), así que da lo mismo aquí que en la app
 * nativa: `rico.RevisarAccesibilidad`, con los vectores de `docus-funciones.json`.
 */
import { contornoEscrito, leerContorno } from './efectos';
import { textoDeNodo } from './recuento';

export type TipoDeHallazgo =
  | 'sinAlternativa' // una imagen sin texto alternativo
  | 'saltoDeNivel' // un título que se salta un nivel (del 1 al 3)
  | 'tituloVacio' // un título sin texto: una parada muda en el esquema
  | 'tablaSinCabecera' // una tabla cuya primera fila no es de cabecera
  | 'enlaceSinTexto' // un enlace que no dice nada
  | 'contraste'; // un texto que no llega a 4,5:1 (3:1 si es grande)

export interface Hallazgo {
  tipo: TipoDeHallazgo;
  el: HTMLElement;
  /** El texto con que se reconoce: el del título, el del enlace, el principio de la tabla. */
  texto: string;
}

type Rgb = readonly [number, number, number];

/** El color de una declaración («#abc», «#aabbcc», «rgb(…)»), o null si no lo es o es transparente. */
export function leerColor(v: string): Rgb | null {
  const s = v.trim().toLowerCase();
  const hex = /^#([0-9a-f]{3}|[0-9a-f]{6})$/.exec(s)?.[1];
  if (hex) {
    const h = hex.length === 3 ? Array.from(hex, (c) => c + c).join('') : hex;
    return [0, 2, 4].map((i) => parseInt(h.slice(i, i + 2), 16)) as unknown as Rgb;
  }
  const m = /^rgba?\(\s*(\d+)[\s,]+(\d+)[\s,]+(\d+)(?:[\s,/]+([\d.]+))?\s*\)$/.exec(s);
  if (!m || (m[4] !== undefined && Number(m[4]) < 1)) return null;
  return [Number(m[1]), Number(m[2]), Number(m[3])];
}

/** La luminancia relativa de WCAG, de 0 a 1. */
export function luminancia(c: Rgb): number {
  const [r, g, z] = c.map((x) => {
    const v = x / 255;
    return v <= 0.04045 ? v / 12.92 : ((v + 0.055) / 1.055) ** 2.4;
  }) as [number, number, number];
  return 0.2126 * r + 0.7152 * g + 0.0722 * z;
}

/** El contraste de WCAG 2.x entre dos colores, de 1 a 21. */
export function contraste(a: Rgb, b: Rgb): number {
  const [x, y] = [luminancia(a), luminancia(b)];
  return (Math.max(x, y) + 0.05) / (Math.min(x, y) + 0.05);
}

const TINTA: Rgb = [10, 10, 10]; // la del folio (editor.css), que no sigue al tema
const PAPEL: Rgb = [255, 255, 255];
const TITULOS = 'h1,h2,h3,h4,h5,h6';
/** Lo que no es texto del autor: capas de la página, notas que genera el editor, dibujos. */
const FUERA =
  '[data-sytue-page],[data-sytue-watermark],[data-sytue-page-border],[data-sytue-styles],[data-sytue-mailmerge],script,style,svg,nav[data-toc],[data-embed]';

/** El texto como se reconoce en la lista: en una línea y sin pasarse. */
const muestra = (el: Node): string => {
  const s = textoDeNodo(el).replace(/\s+/g, ' ').trim();
  const cs = Array.from(s);
  return cs.length > 60 ? `${cs.slice(0, 60).join('')}…` : s;
};

/** Los puntos de un tamaño escrito, o null si no se sabe. */
const puntos = (v: string): number | null => {
  const m = /^([\d.]+)(pt|px)$/.exec(v.trim());
  return m ? Number(m[1]) * (m[2] === 'px' ? 0.75 : 1) : null;
};

/** «Grande» para WCAG: 18 pt, o 14 pt en negrita. Los títulos 1 y 2 del editor ya lo son. */
function esGrande(raiz: Element, el: Element): boolean {
  let talla: number | null = null;
  let negrita: boolean | null = null;
  for (let e: Element | null = el; e && e !== raiz; e = e.parentElement) {
    const st = (e as HTMLElement).style;
    talla ??= st?.fontSize ? puntos(st.fontSize) : null;
    if (negrita === null && st?.fontWeight) negrita = /^(bold|[6-9]00)$/.test(st.fontWeight.trim());
    if (/^(B|STRONG|TH)$/.test(e.tagName)) negrita ??= true;
    if (/^H[12]$/.test(e.tagName)) talla ??= 18;
    if (/^H[1-3]$/.test(e.tagName)) negrita ??= true;
  }
  return talla !== null && (talla >= 18 || (talla >= 14 && negrita === true));
}

/** Todo lo que se puede mejorar, en el orden del documento. */
export function revisarAccesibilidad(raiz: HTMLElement): Hallazgo[] {
  const out: Hallazgo[] = [];
  const fuera = (el: Element): boolean => el.closest(FUERA) !== null;
  const papel = leerColor(
    raiz.querySelector('[data-sytue-page]')?.getAttribute('data-color') ?? '',
  );
  let nivel = 0;
  let avisado: Element | null = null; // un aviso de contraste por bloque, no por palabra

  const walker = document.createTreeWalker(raiz, NodeFilter.SHOW_ELEMENT | NodeFilter.SHOW_TEXT);
  for (let n = walker.nextNode(); n; n = walker.nextNode()) {
    if (n instanceof HTMLElement) {
      if (fuera(n)) continue;
      if (n.tagName === 'IMG') {
        const alt = n.getAttribute('alt');
        if (!alt?.trim() && n.getAttribute('role') !== 'presentation')
          out.push({ tipo: 'sinAlternativa', el: n, texto: '' });
      } else if (n.matches(TITULOS)) {
        const este = Number(n.tagName[1]);
        const texto = muestra(n);
        if (!texto && !n.querySelector('img')) out.push({ tipo: 'tituloVacio', el: n, texto: '' });
        // El primer título puede ser de cualquier nivel: el del documento no es suyo.
        else {
          if (nivel > 0 && este > nivel + 1) out.push({ tipo: 'saltoDeNivel', el: n, texto });
          nivel = este;
        }
      } else if (n instanceof HTMLTableElement) {
        const primera = n.rows[0];
        // Una tabla de una fila o de una columna suelta maqueta, no tabula.
        if (
          primera &&
          n.rows.length > 1 &&
          !Array.from(primera.cells).every((c) => c.tagName === 'TH')
        )
          out.push({ tipo: 'tablaSinCabecera', el: n, texto: muestra(primera) });
      } else if (n.tagName === 'A' && n.hasAttribute('href')) {
        if (!muestra(n) && !n.querySelector('img[alt]:not([alt=""])'))
          out.push({ tipo: 'enlaceSinTexto', el: n, texto: n.getAttribute('href') ?? '' });
      }
      continue;
    }
    const el = n.parentElement;
    if (!el || !(n.nodeValue ?? '').trim() || fuera(el)) continue;
    const bloque = el.closest<HTMLElement>(`p,li,td,th,blockquote,div,${TITULOS}`) ?? raiz;
    if (bloque === avisado) continue;
    let tinta: Rgb | null = null;
    let fondo: Rgb | null = null;
    let trazo = ''; // el contorno de la letra: una hueca se lee por él
    for (let e: Element | null = el; e && e !== raiz; e = e.parentElement) {
      const st = (e as HTMLElement).style;
      if (!tinta) tinta = leerColor(st?.color ?? '') ?? leerColor(e.getAttribute('color') ?? '');
      if (!fondo) fondo = leerColor(st?.backgroundColor ?? '');
      trazo ||= contornoEscrito(e);
    }
    // Sin ningún color escrito no hay nada que haya decidido quien escribe.
    if (!tinta && !fondo && !papel) continue;
    const detras = fondo ?? papel ?? PAPEL;
    const contorno = leerColor(`#${leerContorno(trazo)?.color}`);
    const c = Math.max(
      contraste(tinta ?? TINTA, detras),
      contorno ? contraste(contorno, detras) : 0,
    );
    if (c < (esGrande(raiz, el) ? 3 : 4.5)) {
      avisado = bloque;
      out.push({ tipo: 'contraste', el: bloque === raiz ? el : bloque, texto: muestra(bloque) });
    }
  }
  return out;
}
