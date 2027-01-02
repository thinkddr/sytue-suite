/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las hojas de etiquetas y los sobres de Docus: las medidas de la pieza, la tabla que la dibuja en
 * el folio y lo que hace con ella la combinación de correspondencia. Es el gemelo de
 * `apps/nucleo/office/papeleria` (allí está contado el formato); los ata
 * test/vectores/docus-papeleria.json. Lo que toca el folio está en canvas/papeleria.ts.
 */
import { escapeHtml, mergeFieldHtml } from './mailmerge';
import type { PageSetup } from './types';

export const ATRIBUTO_PIEZA = 'data-sytue-pieza';

/** Lo que se separa el remite de los bordes del sobre, en milímetros. */
export const MARGEN_SOBRE = 10;
/** Lo que tiene que sobrar al final de cada página: Word y Writer ponen un párrafo detrás. */
const HOLGURA = 0.5;
const TOLERA = 0.05;
const PAPEL_MIN = 50;
const PAPEL_MAX = 600;
const ETIQUETA_MIN = 10;
const COLUMNAS_MAX = 20;
const FILAS_MAX = 60;
const RESTO_SOBRE = 20;

/** Una hoja de etiquetas. Todo en milímetros. */
export interface Etiquetas {
  tipo: 'etiquetas';
  papelAncho: number;
  papelAlto: number;
  ancho: number;
  alto: number;
  columnas: number;
  filas: number;
  huecoX: number;
  huecoY: number;
  izquierda: number;
  arriba: number;
}

/** Un sobre: `x` e `y` son dónde empieza el destinatario. */
export interface Sobre {
  tipo: 'sobre';
  papelAncho: number;
  papelAlto: number;
  x: number;
  y: number;
}

export type Pieza = Etiquetas | Sobre;

const redondo = (v: number): number => Math.round(v * 100) / 100;

/** Lo que ocupan n piezas de esa medida separadas por ese hueco. */
const sigue = (medida: number, hueco: number, n: number): number => medida * n + hueco * (n - 1);

const suma = (v: readonly number[]): number => v.reduce((a, b) => a + b, 0);

/** La hoja con los márgenes que la centran en su papel. */
export const centrada = (p: Etiquetas): Etiquetas => ({
  ...p,
  izquierda: redondo(Math.max(0, (p.papelAncho - sigue(p.ancho, p.huecoX, p.columnas)) / 2)),
  arriba: redondo(Math.max(0, (p.papelAlto - sigue(p.alto, p.huecoY, p.filas)) / 2)),
});

const enA4 = (
  ancho: number,
  alto: number,
  columnas: number,
  filas: number,
  huecoX: number,
): Etiquetas =>
  centrada({
    tipo: 'etiquetas',
    papelAncho: 210,
    papelAlto: 297,
    ancho,
    alto,
    columnas,
    filas,
    huecoX,
    huecoY: 0,
    izquierda: 0,
    arriba: 0,
  });

/** Las hojas de etiquetas que se ofrecen, en A4 y centradas en el papel. */
export const MEDIDAS: readonly Etiquetas[] = [
  enA4(210, 148.5, 1, 2, 0),
  enA4(105, 148.5, 2, 2, 0),
  enA4(105, 74, 2, 4, 0),
  enA4(99.1, 67.7, 2, 4, 2.5),
  enA4(105, 57, 2, 5, 0),
  enA4(85, 55, 2, 5, 10),
  enA4(105, 48, 2, 6, 0),
  enA4(105, 42.4, 2, 7, 0),
  enA4(99.1, 38.1, 2, 7, 2.5),
  enA4(105, 37, 2, 8, 0),
  enA4(70, 42.4, 3, 7, 0),
  enA4(63.5, 38.1, 3, 7, 2.5),
  enA4(70, 37, 3, 8, 0),
  enA4(63.5, 33.9, 3, 8, 2.5),
  enA4(70, 25.4, 3, 11, 0),
  enA4(52.5, 29.7, 4, 10, 0),
  enA4(48.5, 25.4, 4, 11, 0),
  enA4(52.5, 21.2, 4, 14, 0),
  enA4(38.1, 21.2, 5, 13, 2.5),
];

/** Los sobres que se ofrecen: el nombre de la norma, si lo tienen, y su medida. */
export const SOBRES: readonly { nombre: string; ancho: number; alto: number }[] = [
  { nombre: 'DL', ancho: 220, alto: 110 },
  { nombre: 'C6', ancho: 162, alto: 114 },
  { nombre: 'C6/C5', ancho: 229, alto: 114 },
  { nombre: 'C5', ancho: 229, alto: 162 },
  { nombre: 'C4', ancho: 324, alto: 229 },
  { nombre: 'B6', ancho: 176, alto: 125 },
  { nombre: 'B5', ancho: 250, alto: 176 },
  { nombre: '', ancho: 241.3, alto: 104.8 },
];

/** Un sobre de esa medida con el destinatario en la mitad de abajo a la derecha. */
export const sobreDe = (ancho: number, alto: number): Sobre => ({
  tipo: 'sobre',
  papelAncho: ancho,
  papelAlto: alto,
  x: redondo(ancho / 2),
  y: redondo(alto / 2),
});

/** El valor del atributo. */
export function valorDePieza(p: Pieza): string {
  const v =
    p.tipo === 'sobre'
      ? [p.papelAncho, p.papelAlto, p.x, p.y]
      : [
          p.papelAncho,
          p.papelAlto,
          p.ancho,
          p.alto,
          p.columnas,
          p.filas,
          p.huecoX,
          p.huecoY,
          p.izquierda,
          p.arriba,
        ];
  return [p.tipo, ...v.map(redondo)].join(' ');
}

const NUMERO = /^\d{1,4}(?:\.\d{1,2})?$/;

/** Lee el atributo; null si no se entiende o la pieza no cabe en su papel. */
export function leerPieza(valor: string | null | undefined): Pieza | null {
  const [tipo, ...campos] = (valor ?? '').trim().split(/\s+/);
  if (!campos.every((c) => NUMERO.test(c))) return null;
  const n = campos.map(Number);
  let p: Pieza;
  if (tipo === 'sobre' && n.length === 4) {
    p = { tipo, papelAncho: n[0]!, papelAlto: n[1]!, x: n[2]!, y: n[3]! };
  } else if (tipo === 'etiquetas' && n.length === 10) {
    p = {
      tipo,
      papelAncho: n[0]!,
      papelAlto: n[1]!,
      ancho: n[2]!,
      alto: n[3]!,
      columnas: n[4]!,
      filas: n[5]!,
      huecoX: n[6]!,
      huecoY: n[7]!,
      izquierda: n[8]!,
      arriba: n[9]!,
    };
  } else return null;
  return cabe(p) ? p : null;
}

const entre = (v: number, min: number, max: number): boolean => v >= min && v <= max;

/** ¿Cabe la pieza en su papel? */
export function cabe(p: Pieza): boolean {
  if (!entre(p.papelAncho, PAPEL_MIN, PAPEL_MAX) || !entre(p.papelAlto, PAPEL_MIN, PAPEL_MAX))
    return false;
  if (p.tipo === 'sobre') {
    const dentro = (v: number, papel: number): boolean =>
      entre(v, MARGEN_SOBRE + ETIQUETA_MIN, papel - MARGEN_SOBRE - RESTO_SOBRE);
    return dentro(p.x, p.papelAncho) && dentro(p.y, p.papelAlto);
  }
  const cuenta = (v: number, max: number): boolean => Number.isInteger(v) && entre(v, 1, max);
  return (
    p.ancho >= ETIQUETA_MIN &&
    p.alto >= ETIQUETA_MIN &&
    cuenta(p.columnas, COLUMNAS_MAX) &&
    cuenta(p.filas, FILAS_MAX) &&
    [p.huecoX, p.huecoY, p.izquierda, p.arriba].every((v) => v >= 0) &&
    p.izquierda + sigue(p.ancho, p.huecoX, p.columnas) <= p.papelAncho + TOLERA &&
    p.arriba + sigue(p.alto, p.huecoY, p.filas) <= p.papelAlto + TOLERA
  );
}

/** Cuántas etiquetas caben en una hoja; en un sobre, una. */
export const porHoja = (p: Pieza): number => (p.tipo === 'sobre' ? 1 : p.columnas * p.filas);

/** Las filas de la tabla que ocupan una página. */
export const filasPorHoja = (p: Pieza): number => (p.tipo === 'sobre' ? 2 : p.filas);

/** n medidas seguidas, cada una con el hueco que la separa de la siguiente. */
const pasos = (medida: number, hueco: number, n: number): number[] =>
  Array.from({ length: n }, (_, i) => redondo(i < n - 1 ? medida + hueco : medida));

/** Los anchos de las columnas de la tabla, en milímetros. */
export const anchosDe = (p: Pieza): number[] =>
  p.tipo === 'sobre'
    ? [redondo(p.x - MARGEN_SOBRE), redondo(p.papelAncho - p.x - MARGEN_SOBRE)]
    : pasos(p.ancho, p.huecoX, p.columnas);

/** Los altos de las filas de UNA página, en milímetros. */
export function altosDe(p: Pieza): number[] {
  if (p.tipo === 'sobre')
    return [redondo(p.y - MARGEN_SOBRE), redondo(p.papelAlto - p.y - MARGEN_SOBRE)];
  const out = pasos(p.alto, p.huecoY, p.filas);
  const sobra = p.papelAlto - p.arriba - sigue(p.alto, p.huecoY, p.filas);
  out[p.filas - 1] = redondo(p.alto - Math.max(0, HOLGURA - sobra));
  return out;
}

/** Los márgenes de la página, en milímetros: arriba, derecha, abajo e izquierda. */
export function margenesDe(p: Pieza): [number, number, number, number] {
  const [arriba, izquierda] =
    p.tipo === 'sobre' ? [MARGEN_SOBRE, MARGEN_SOBRE] : [p.arriba, p.izquierda];
  return [
    redondo(arriba),
    redondo(Math.max(0, p.papelAncho - izquierda - suma(anchosDe(p)))),
    redondo(Math.max(0, p.papelAlto - arriba - suma(altosDe(p)) - HOLGURA)),
    redondo(izquierda),
  ];
}

const px = (mm: number): number => redondo((mm * 96) / 25.4);

/** La página del documento con esta pieza: su papel y sus márgenes, y el idioma que tuviera. */
export function paginaDePieza(p: Pieza, lang: PageSetup['lang']): PageSetup {
  const margins = margenesDe(p).map(px) as [number, number, number, number];
  return {
    margin: 0,
    landscape: p.papelAncho > p.papelAlto,
    size: undefined,
    color: undefined,
    width: px(p.papelAncho),
    height: px(p.papelAlto),
    margins,
    lang,
  };
}

/** La letra de la pieza, en puntos: en una etiqueta baja, más pequeña, para que quepa una dirección. */
const letraDe = (p: Pieza): number => (p.tipo === 'sobre' ? 12 : p.alto < 24 ? 10 : 11);

/** El `style` de una celda: su ancho, con el relleno dentro, y dónde va su texto. */
function estiloCelda(p: Pieza, fila: number, col: number): string {
  const ancho = `box-sizing:border-box;width:${px(anchosDe(p)[col]!)}px`;
  const letra = `;font-size:${letraDe(p)}pt`;
  if (p.tipo === 'sobre') return `${ancho};padding:0;vertical-align:top${letra}`;
  const x = Math.min(5, redondo(p.ancho / 12));
  const y = Math.min(3, redondo(p.alto / 14));
  const derecha = col < p.columnas - 1 ? redondo(x + p.huecoX) : x;
  const abajo = fila % p.filas < p.filas - 1 ? redondo(y + p.huecoY) : y;
  const relleno = [y, derecha, abajo, x].map((v) => `${px(v)}px`).join(' ');
  return `${ancho};padding:${relleno};vertical-align:middle${letra}`;
}

/**
 * El HTML de la pieza con el contenido de sus celdas (el HTML de cada una), por orden de lectura.
 * Lleva las páginas que hagan falta, y al menos una; lo que falte va vacío. En un sobre, las celdas
 * son el remite y el destinatario, y otra vez con el siguiente.
 */
export function tablaDePieza(p: Pieza, celdas: readonly string[]): string {
  const cols = anchosDe(p).length;
  const altos = altosDe(p);
  // El remite va arriba a la izquierda y el destinatario, abajo a la derecha.
  const suyas =
    p.tipo === 'sobre' ? celdas.flatMap((c, i) => (i % 2 === 0 ? [c, '', ''] : [c])) : celdas;
  const hojas = Math.max(1, Math.ceil(suyas.length / (altos.length * cols)));
  let filas = '';
  for (let f = 0; f < altos.length * hojas; f++) {
    filas += `<tr style="height:${px(altos[f % altos.length]!)}px">`;
    for (let c = 0; c < cols; c++)
      filas += `<td style="${estiloCelda(p, f, c)}">${suyas[f * cols + c] || '<br>'}</td>`;
    filas += '</tr>';
  }
  return (
    `<table ${ATRIBUTO_PIEZA}="${valorDePieza(p)}" style="width:${px(suma(anchosDe(p)))}px">` +
    `<tbody>${filas}</tbody></table>`
  );
}

/**
 * El HTML de un texto escrito a mano: un párrafo por línea, y cada «Campo» de los del origen de
 * datos, su ficha. Sin texto, nada.
 */
export function lineasHtml(texto: string, campos: readonly string[]): string {
  const limpio = texto.replace(/\r\n?/g, '\n').replace(/[ \t\n]+$/, '');
  if (!limpio.trim()) return '';
  return limpio
    .split('\n')
    .map((l) => {
      const dentro = l
        .split(/(«[^«»\n]+»)/)
        .map((trozo) => {
          const campo = /^«([^«»\n]+)»$/.exec(trozo)?.[1];
          return campo !== undefined && campos.includes(campo)
            ? mergeFieldHtml(campo)
            : escapeHtml(trozo);
        })
        .join('');
      return `<p style="margin-top:0;margin-bottom:0;line-height:1.2">${l.trim() ? dentro : '<br>'}</p>`;
    })
    .join('');
}

/** La hoja de estilos con la que un navegador imprime la pieza a su tamaño (combinado en HTML). */
export function estiloDeImpresion(p: Pieza): string {
  const mm = (v: number): string => `${redondo(v)}mm`;
  return (
    `@page{size:${mm(p.papelAncho)} ${mm(p.papelAlto)};margin:${margenesDe(p).map(mm).join(' ')}}` +
    'body{margin:0}table{border-collapse:collapse;table-layout:fixed}tr{break-inside:avoid}'
  );
}

/* ---------- La pieza en el folio ---------- */

const celdasDe = (tr: Element): HTMLElement[] =>
  Array.from(tr.children).filter((c): c is HTMLElement => /^T[DH]$/.test(c.tagName));

const filasDe = (tabla: Element): Element[] =>
  Array.from(tabla.querySelectorAll(':scope > :is(thead,tbody,tfoot) > tr'));

/**
 * La pieza que dibuja una tabla. null si no es ninguna, o si le han cambiado las filas, las columnas
 * o ha combinado celdas: entonces es una tabla como otra cualquiera.
 */
export function piezaDeTabla(tabla: Element | null): Pieza | null {
  const p = tabla ? leerPieza(tabla.getAttribute(ATRIBUTO_PIEZA)) : null;
  if (!p || !tabla) return null;
  const filas = filasDe(tabla).map(celdasDe);
  const cols = anchosDe(p).length;
  const combinada = (td: Element): boolean =>
    [td.getAttribute('colspan'), td.getAttribute('rowspan')].some((v) => v && v !== '1');
  return filas.length > 0 &&
    filas.length % filasPorHoja(p) === 0 &&
    filas.every((f) => f.length === cols && !f.some(combinada))
    ? p
    : null;
}

export interface PiezaEnFolio {
  tabla: HTMLElement;
  pieza: Pieza;
}

/** La primera pieza del folio, que es la que combina y la que cambia el diálogo. */
export function piezaDelFolio(root: ParentNode | null): PiezaEnFolio | null {
  const tablas = root?.querySelectorAll<HTMLElement>(`:scope > table[${ATRIBUTO_PIEZA}]`) ?? [];
  for (const tabla of tablas) {
    const pieza = piezaDeTabla(tabla);
    if (pieza) return { tabla, pieza };
  }
  return null;
}

/** Las celdas con texto propio: cada etiqueta o, en un sobre, el remite y el destinatario. */
export function celdasDePieza({ tabla, pieza }: PiezaEnFolio): HTMLElement[] {
  const todas = filasDe(tabla).flatMap(celdasDe);
  return pieza.tipo === 'sobre' ? todas.filter((_, i) => i % 4 === 0 || i % 4 === 3) : todas;
}

const BLOQUE = 'p,div,li,h1,h2,h3,h4,h5,h6';

/** Lo que dice una celda, con una línea por párrafo: lo que `lineasHtml` vuelve a escribir. */
export function textoDeCelda(td: Element): string {
  const copia = td.cloneNode(true) as Element;
  // El último <br> de un párrafo es el que le da su alto cuando está vacío.
  for (const br of copia.querySelectorAll('br'))
    if (br.nextSibling || !br.parentElement?.matches(BLOQUE)) br.replaceWith('\n');
  for (const bloque of copia.querySelectorAll(BLOQUE)) bloque.append('\n');
  return (copia.textContent ?? '').replace(/\u00a0/g, ' ').replace(/[ \t\n]+$/, '');
}

const CAMPO = 'span[data-mergefield]';

/** ¿No lleva nada la celda, ni un campo que ahora no diga nada? */
export const enBlanco = (td: Element): boolean =>
  !td.textContent?.trim() && td.querySelector(`img,${CAMPO}`) === null;

/** Las etiquetas en blanco con las que empieza la hoja: las que ya no están en el papel. El primer
 *  registro va en la que les sigue. Con toda la hoja en blanco, ninguna. */
export const gastadasDe = (p: Pieza, celdas: readonly Element[]): number =>
  p.tipo === 'sobre'
    ? 0
    : Math.max(
        0,
        celdas.slice(0, porHoja(p)).findIndex((td) => !enBlanco(td)),
      );

/** El registro que le toca a la celda i de las de `celdasDePieza`, contando desde 0. */
export const registroDeCelda = (p: Pieza, i: number, gastadas: number): number =>
  p.tipo === 'sobre' ? Math.floor(i / 2) : Math.max(0, i - gastadas);

/** Cambia cada campo de la celda por el valor del registro; una línea que se queda sin nada, fuera. */
function rellenar(td: Element, registro: Readonly<Record<string, string>>): void {
  const lineas = new Set<Element>();
  for (const campo of td.querySelectorAll(CAMPO)) {
    const linea = campo.parentElement?.closest('p,div,li');
    if (linea && td !== linea && td.contains(linea)) lineas.add(linea);
    campo.replaceWith(registro[campo.getAttribute('data-mergefield') ?? ''] ?? '');
  }
  for (const l of lineas) if (!l.textContent?.trim() && !l.querySelector('img')) l.remove();
  if (!td.firstChild) td.innerHTML = '<br>';
}

/**
 * Deja en la tabla de la pieza una etiqueta, o un sobre, por registro. La primera página es la
 * plantilla, y las etiquetas que sobran en la última hoja van vacías, como las gastadas de la primera.
 */
export function combinarPieza(
  { tabla, pieza }: PiezaEnFolio,
  registros: readonly Readonly<Record<string, string>>[],
): void {
  const filas = filasDe(tabla);
  const cuerpo = filas[0]?.parentElement;
  if (registros.length === 0 || !cuerpo) return;
  const plantilla = filas.slice(0, filasPorHoja(pieza));
  const cols = anchosDe(pieza).length;
  const n = porHoja(pieza);
  const celdas = celdasDePieza({ tabla, pieza });
  const gastadas = gastadasDe(pieza, celdas);
  const nuevas: Element[] = [];
  for (let h = 0; h * n < gastadas + registros.length; h++) {
    plantilla.forEach((tr, f) => {
      const nueva = tr.cloneNode(true) as Element;
      celdasDe(nueva).forEach((td, c) => {
        const i = f * cols + c;
        // En las demás hojas no falta ninguna.
        if (i < gastadas) td.innerHTML = celdas[gastadas]!.innerHTML;
        const r = registros[pieza.tipo === 'sobre' ? h : h * n + i - gastadas];
        if (r) rellenar(td, r);
        else td.innerHTML = '<br>';
      });
      nuevas.push(nueva);
    });
  }
  filas.forEach((tr) => tr.remove());
  cuerpo.append(...nuevas);
}
