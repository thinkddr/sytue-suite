/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los destinos con nombre, como se enseñan. Fyne: `destinos.go`.
 */
import { contiene } from '@sytue/i18n';
import type { DocsT } from '../i18n';
import type { DestinoConNombre } from './api';

/** Los que se ven de una vez: un libro trae miles, y para eso está buscar. */
export const SE_ENSENAN = 200;

export type OrdenDeDestinos = 'nombre' | 'pagina';

/** Los que se llaman así, en ese orden. Los que no llevan a ninguna página, al final. */
export function destinosEnOrden(
  todos: readonly DestinoConNombre[],
  busca: string,
  orden: OrdenDeDestinos,
  locale: string,
): DestinoConNombre[] {
  // «sección 2» antes que «sección 10».
  const { compare } = new Intl.Collator(locale, { numeric: true });
  const lugar = (d: DestinoConNombre) => (d.pagina < 0 ? Infinity : d.pagina);
  return todos
    .filter((d) => contiene(d.nombre, busca.trim()))
    .sort((a, b) => {
      const pagina = lugar(a) === lugar(b) ? 0 : lugar(a) - lugar(b);
      return (
        (orden === 'pagina' && (pagina || (a.altura ?? 0) - (b.altura ?? 0))) ||
        compare(a.nombre, b.nombre)
      );
    });
}

/**
 * Lo que pide la dirección tras el `#`: `page=3` o `nameddest=capitulo`, que es como se enlaza a
 * un sitio de un PDF (RFC 8118); `null` si nada de eso.
 */
export function sitioDeLaDireccion(hash: string): { pagina: number } | { nombre: string } | null {
  // En un fragmento, el «+» es un «+».
  const q = new URLSearchParams(hash.replace(/^#/, '').replaceAll('+', '%2B'));
  const nombre = q.get('nameddest');
  if (nombre) return { nombre };
  const pagina = Number(q.get('page'));
  return Number.isInteger(pagina) && pagina > 0 ? { pagina } : null;
}

/** Cómo se ve al llegar y quién lo usa. */
export function detalleDeDestino(d: DestinoConNombre, t: DocsT): string {
  const zoom =
    d.zoom === 'pagina'
      ? t('pdf.zoom.page')
      : d.zoom === 'ancho'
        ? t('pdf.zoom.width')
        : d.zoom && `${d.zoom} %`;
  return [
    d.pagina < 0 ? t('pdf.dest.noTarget') : zoom,
    (d.enlaces || d.marcadores) &&
      t('pdf.dest.used', { e: String(d.enlaces ?? 0), m: String(d.marcadores ?? 0) }),
    d.apertura && t('pdf.dest.opens'),
  ]
    .filter(Boolean)
    .join(' · ');
}
