/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import { SectionHeader, cx, type SectionHeaderProps } from '@sytue/ui';
import type { JSX } from 'preact';

/** Sangría lateral de las páginas de Cast: la de la caja centrada del contenido. */
export const SANGRIA_PAGINA = 'px-4 sm:px-6';

/** La cabecera de una página de Cast: la de la suite, a sangre, con el título y los
 *  botones en la misma columna que las secciones de debajo. Sola, `SectionHeader` se
 *  queda en `px-4` y desde `sm` iba 8 px por fuera del contenido. */
export function CabeceraDePagina(props: SectionHeaderProps): JSX.Element {
  return <SectionHeader {...props} class={cx(SANGRIA_PAGINA, props.class)} />;
}
