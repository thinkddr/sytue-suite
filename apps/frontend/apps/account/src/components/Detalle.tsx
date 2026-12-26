/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El detalle plegado de una fila (una sesión, un dispositivo): pares «dato · valor». Es un
 * `<details>` del navegador, que ya trae el teclado y dice si está abierto.
 */
import type { JSX } from 'preact';

export function Detalle({
  rotulo,
  nombre,
  datos,
}: {
  rotulo: string;
  /** De qué fila es: con el rótulo a secas, un lector de pantalla oye «Detalles» diez veces. */
  nombre: string;
  /** Un dato vacío no sale. */
  datos: readonly (readonly [string, string])[];
}): JSX.Element | null {
  const conValor = datos.filter(([, valor]) => valor);
  if (conValor.length === 0) return null;
  return (
    <details class="mt-1">
      <summary class="text-text-muted hover:text-text sytue-focus-ring inline-flex min-h-[24px] cursor-pointer items-center rounded-sm text-xs underline pointer-coarse:min-h-[max(44px,2.75rem)]">
        {rotulo}
        <span class="sr-only">: {nombre}</span>
      </summary>
      <dl class="mt-1 grid grid-cols-1 gap-x-3 gap-y-1 text-xs sm:grid-cols-[auto_minmax(0,1fr)]">
        {conValor.map(([clave, valor]) => (
          // `contents`: el par va junto en el árbol y la rejilla los ve por separado.
          <div key={clave} class="contents">
            <dt class="text-text-muted">{clave}</dt>
            <dd class="text-text [overflow-wrap:anywhere]">{valor}</dd>
          </div>
        ))}
      </dl>
    </details>
  );
}
