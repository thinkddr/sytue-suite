/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * De lo que hay en una celda a lo que se edita, y vuelta. La celda guarda el número con punto y
 * la fórmula en inglés; quien edita los ve y los teclea en su idioma (`@sytue/formula`,
 * entrada.ts). Aquí va lo que tiene que ver con el HTML de la celda y con su formato.
 */
import { entradaDeCelda, textoParaEditar } from '@sytue/formula/ligero';
import type { NumFmt } from '../types';
import { escapeHtml, parseCell, rawText, renderCellHtml, stripHtml } from './format';
import { conTexto, htmlDeTramos, leerTramos } from './tramos';
import { regionHoja } from './numfmt-mask';

/** El texto de una celda como se edita, en la celda y en la barra de fórmulas. */
export const textoDeEdicion = (html: string, fmt: NumFmt | undefined): string =>
  textoParaEditar(rawText(html), fmt, regionHoja());

/** El HTML con el que se entra a editar una celda: su texto, con su negrita y su alineación. Un
 *  texto con formato propio dentro se edita tal cual. */
export function htmlDeEdicion(html: string, fmt: NumFmt | undefined): string {
  const p = parseCell(html);
  if (conMarcado(p.inner)) return html;
  p.inner = escapeHtml(textoDeEdicion(html, fmt));
  return rawText(html).startsWith('=') ? p.inner : renderCellHtml(p);
}

const conMarcado = (html: string): boolean => /<(?!br\b)/i.test(html);

/** Lo que queda en una celda. `formato` solo viene si hay que ponérselo. */
export interface CeldaEscrita {
  html: string;
  formato?: NumFmt;
}

function escribir(
  texto: string,
  sobre: string,
  antes: string,
  fmt: NumFmt | undefined,
  año = new Date().getFullYear(),
): CeldaEscrita {
  const e = entradaDeCelda(texto, { raw: rawText(antes), formato: fmt }, regionHoja(), año);
  const html = conTexto(sobre, e.raw);
  return e.formato && html !== '' ? { html, formato: e.formato } : { html };
}

/** Lo que queda al escribir `texto` en una celda que tiene `antes`, con la letra y la
 *  alineación de esta. */
export const escribirTexto = (
  texto: string,
  antes: string,
  fmt: NumFmt | undefined,
  año?: number,
): CeldaEscrita => escribir(texto, antes, antes, fmt, año);

/** Lo que queda al confirmar la edición de una celda, con el HTML que había en ella. */
export function escribirHtml(
  html: string,
  antes: string,
  fmt: NumFmt | undefined,
  año?: number,
): CeldaEscrita {
  const p = parseCell(html);
  // Los navegadores escriben un salto como `<br>` o abriendo un bloque, y dejan uno de más al
  // final para que se vea el cursor.
  p.inner = p.inner
    .replace(/(?<!^)<(?:div|p)\b[^>]*>/gi, '\n')
    .replace(/<\/?(?:div|p)\b[^>]*>/gi, '')
    .replace(/\u00a0/g, ' ');
  const texto = stripHtml(p.inner).replace(/\n$/, '');
  if (texto.trim() === '') return { html: '' };
  // Una fórmula lleva dentro los colores de sus referencias: vale su texto.
  if (texto.trimStart().startsWith('=')) return escribirTexto(texto, antes, fmt, año);
  if (/<(?!br\b)[a-z]/i.test(p.inner)) {
    // Un trozo en negrita. Lo que no es de `tramos.ts` se guarda como está.
    const { tramos, entendida } = leerTramos(renderCellHtml(p));
    return { html: entendida ? conTexto(htmlDeTramos(p.align, tramos), texto) : html };
  }
  return escribir(texto, renderCellHtml({ ...p, inner: escapeHtml(texto) }), antes, fmt, año);
}
