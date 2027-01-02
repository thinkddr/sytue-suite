/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La combinación de correspondencia EN el folio: el origen de datos que lleva dentro, la vista
 * previa, el resultado, y los sobres y las hojas de etiquetas que se ponen en él. Lo puro está en
 * mailmerge.ts y papeleria.ts; la cinta, en ribbon/tabs/Correspondencia.tsx.
 *
 * El origen va en una capa vacía, `<div data-sytue-mailmerge='{"fields":…,"records":…}'>`. Antes iba
 * en un `<script>` con ese atributo, que el saneador quita al abrir y al guardar: se perdía al
 * recargar. Una app sin actualizar abre la capa en solo lectura, así que tampoco la pierde.
 */
import { substituteMergeFields, type MergeSource } from '../mailmerge';
import {
  celdasDePieza,
  combinarPieza,
  gastadasDe,
  paginaDePieza,
  piezaDelFolio,
  registroDeCelda,
  tablaDePieza,
  type Pieza,
} from '../papeleria';
import { leerPagina, paginaHtml } from '../pagedecor';
import { dispatchInput, getEditorRoot, placeCaretIn } from './exec';
import { conDeshacer } from './historia';
import { ajenasDe } from './seccionesProtegidas';

const ORIGEN = '[data-sytue-mailmerge]';
const CAMPO = 'span[data-mergefield]';

/** Salto de página reutilizado de Insertar (mismo markup que viaja al export). */
const PAGE_BREAK_HTML =
  '<div data-page-break="" contenteditable="false" ' +
  'style="page-break-after:always;break-after:page;border-top:2px dashed #cbd5e1;margin:1.5em 0"></div>';

/** El origen que lleva el folio; null si no hay o no se entiende. Lo que no sea texto, vacío. */
export function leerOrigen(root: HTMLElement | null): MergeSource | null {
  const crudo = root?.querySelector(ORIGEN)?.getAttribute('data-sytue-mailmerge');
  if (!crudo) return null;
  try {
    const d = JSON.parse(crudo) as { fields?: unknown; records?: unknown } | null;
    if (!Array.isArray(d?.fields) || !Array.isArray(d.records)) return null;
    const fields = d.fields.filter((f): f is string => typeof f === 'string');
    const records = d.records.map((r: unknown) =>
      Object.fromEntries(
        fields.map((f) => {
          const v = (r as Record<string, unknown> | null)?.[f];
          return [f, typeof v === 'string' ? v : ''];
        }),
      ),
    );
    return { fields, records };
  } catch {
    return null;
  }
}

/** Escribe el origen en su capa, o la quita. */
export function escribirOrigen(root: HTMLElement, origen: MergeSource | null): void {
  conDeshacer(root, () => {
    root.querySelectorAll(ORIGEN).forEach((el) => el.remove());
    if (origen) {
      const capa = document.createElement('div');
      capa.setAttribute('data-sytue-mailmerge', JSON.stringify(origen));
      capa.setAttribute('contenteditable', 'false');
      capa.setAttribute('aria-hidden', 'true');
      root.prepend(capa);
    }
    dispatchInput();
  });
}

/**
 * Vista previa: pinta en cada marcador el valor de su registro (textContent = sin XSS). En una hoja
 * de etiquetas, cada una enseña el siguiente al de la anterior. No emite `input`: los valores son
 * efímeros y no deben persistir.
 */
export function verRegistro(root: HTMLElement, { records }: MergeSource, i: number): void {
  const p = piezaDelFolio(root);
  const celdas = p ? celdasDePieza(p) : [];
  const gastadas = p ? gastadasDe(p.pieza, celdas) : 0;
  root.querySelectorAll<HTMLElement>(CAMPO).forEach((span) => {
    const celda = celdas.findIndex((td) => td.contains(span));
    const r = records[p && celda >= 0 ? i + registroDeCelda(p.pieza, celda, gastadas) : i];
    span.textContent = r?.[span.getAttribute('data-mergefield') ?? ''] ?? '';
  });
}

/** Restaura los marcadores «Campo» y devuelve el folio a modo edición. */
export function salirDeVista(root: HTMLElement | null): void {
  if (!root) return;
  root.querySelectorAll<HTMLElement>(CAMPO).forEach((span) => {
    span.textContent = `«${span.getAttribute('data-mergefield') ?? ''}»`;
  });
  root.contentEditable = 'true';
}

/**
 * El documento combinado, sin el origen. Con una hoja de etiquetas o un sobre, su misma tabla con uno
 * por registro; con lo demás, una copia del cuerpo por registro, separadas por un salto de página.
 * ponytail: se repite el cuerpo ENTERO por registro (cabecera/pie/notas incluidos), como Word;
 * secciones por registro llegarían con la paginación real.
 */
export function combinar(root: HTMLElement, { records }: MergeSource): string {
  const copia = root.cloneNode(true) as HTMLElement;
  copia.querySelectorAll(ORIGEN).forEach((el) => el.remove());
  const p = piezaDelFolio(copia);
  if (p) {
    combinarPieza(p, records);
    return copia.innerHTML;
  }
  const cuerpo = copia.innerHTML;
  return records.map((r) => substituteMergeFields(cuerpo, r)).join(PAGE_BREAK_HTML);
}

/** Pone en el folio el documento combinado, en un paso de deshacer. */
export function reemplazarPorCombinado(root: HTMLElement, origen: MergeSource): void {
  conDeshacer(root, () => {
    root.innerHTML = combinar(root, origen);
    dispatchInput();
  });
}

/* ---------- Poner un sobre o una hoja de etiquetas ---------- */

/** Lo que se queda al poner una pieza: los estilos propios y el origen de datos. */
const SE_QUEDA = `${ORIGEN},[data-sytue-styles]`;

/** ¿Hay en el folio algo que se perdería al sustituirlo? */
export const tieneContenido = (root: HTMLElement): boolean =>
  Boolean(root.textContent?.trim()) ||
  root.querySelector('img,table,hr,[data-embed],[data-sytue-watermark]') !== null;

/**
 * Hace del documento un sobre o una hoja de etiquetas, con el contenido de sus celdas (el HTML de
 * cada una) y en su papel. Un documento es una sola pieza porque el tamaño de la página es del
 * documento. false si no se puede: lleva una sección que solo cambian otros.
 */
export function ponerPieza(pieza: Pieza, celdas: readonly string[]): boolean {
  const root = getEditorRoot();
  if (!root || ajenasDe(root).length > 0) return false;
  conDeshacer(root, () => {
    const { lang } = leerPagina(root.querySelector('[data-sytue-page]'));
    const capas = Array.from(root.children).filter((el) => el.matches(SE_QUEDA));
    const hoja = document.createElement('template');
    hoja.innerHTML = paginaHtml(paginaDePieza(pieza, lang)) + tablaDePieza(pieza, celdas);
    root.replaceChildren(...capas, hoja.content);
    placeCaretIn(root.querySelector('td p, td'));
    dispatchInput();
  });
  return true;
}
