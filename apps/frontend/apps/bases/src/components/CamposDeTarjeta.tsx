/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que una tarjeta (tablero o galería) enseña bajo el nombre: los campos que ha elegido
 * la vista, en su orden, o los dos primeros con valor si no ha elegido ninguno. Un campo
 * elegido sin valor en ese registro no ocupa sitio.
 */
import type { JSX } from 'preact';
import type { BasesField, BasesRecord } from '@sytue/api-clients/bases';
import type { T } from '../i18n/index.js';
import { textoEnTarjeta } from '../lib/valores.js';

export function CamposDeTarjeta(p: {
  t: T;
  registro: BasesRecord;
  /** Los que valen sin elección, con el que da nombre a la tarjeta el primero. */
  otros: BasesField[];
  elegidos: BasesField[] | undefined;
  etiquetas: Record<string, Map<string, string>> | undefined;
}): JSX.Element {
  const conTexto = (p.elegidos ?? p.otros)
    .map((c) => ({ c, texto: textoEnTarjeta(c, p.registro, p.etiquetas) }))
    .filter((x) => x.texto);
  const vistos = p.elegidos ? conTexto : conTexto.slice(1, 3);
  return (
    <>
      {vistos.map(({ c, texto }) => (
        <span key={c.id} class="text-text-muted truncate text-xs" title={`${c.name}: ${texto}`}>
          {c.name}: {texto}
        </span>
      ))}
    </>
  );
}
