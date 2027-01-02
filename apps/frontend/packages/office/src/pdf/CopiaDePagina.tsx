/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El dibujo de una página en otro sitio además de su hoja: miniatura, presentación, papel…
 */
import { cx } from '@sytue/ui';
import { useMemo } from 'preact/hooks';
import { conFuentesDeReserva } from './fuentesSvg';

/** Dónde está la copia. Dos sitios que puedan coincidir en el documento no se llaman igual. */
export type SitioDeCopia =
  | 'mini'
  | 'orden'
  | 'pase'
  | 'firma'
  | 'firma-dibujada'
  | 'papel'
  | 'comparado-a'
  | 'comparado-b'
  | 'lupa'
  | `ventana${number}`;

/** Donde se viene a leerla. En las demás ya se dice qué página es: su texto entero no es el
 *  nombre de un botón. */
const SE_LEEN: readonly SitioDeCopia[] = ['pase', 'comparado-a', 'comparado-b'];

/**
 * El SVG con identificadores propios de ese sitio. Un `url(#…)` va al primero que se llame así
 * en el documento, y si ese está en algo oculto no pinta nada: sin esto, los degradados y los
 * recortes de la hoja se iban con el panel de miniaturas del móvil.
 */
export const conIdsDe = (sitio: SitioDeCopia, svg: string): string =>
  svg.replaceAll(/(\bid="|#)sypdf-/g, `$1sypdf-${sitio}-`);

/** Llena la caja en la que esté, que lleva `relative`. */
export function CopiaDePagina(p: { sitio: SitioDeCopia; svg: string; class?: string }) {
  const html = useMemo(() => conFuentesDeReserva(conIdsDe(p.sitio, p.svg)), [p.sitio, p.svg]);
  return (
    <span
      aria-hidden={SE_LEEN.includes(p.sitio) ? undefined : 'true'}
      class={cx('absolute inset-0 block [&>svg]:h-full [&>svg]:w-full', p.class)}
      // eslint-disable-next-line react/no-danger
      dangerouslySetInnerHTML={{ __html: html }}
    />
  );
}
