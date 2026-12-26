/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Cuánta luz hay en lo que se ve, de lo más oscuro a lo más claro. La gráfica es para la
 * vista; lo que oye quien no la ve es la frase de debajo, que dice lo que importa de ella.
 */
import type { JSX } from 'preact';
import { useEffect, useState } from 'preact/hooks';
import { BARRAS, histograma, type Histograma as Cuenta } from '../editor/histograma.js';
import { muestraDe } from '../editor/motor.js';
import type { Receta } from '../editor/receta.js';
import type { T } from '../i18n/index.js';

export function Histograma({
  t,
  fuente,
  receta,
}: {
  t: T;
  fuente: HTMLCanvasElement | null;
  /** La que enseña el lienzo. */
  receta: Receta;
}): JSX.Element {
  const [cuenta, setCuenta] = useState<Cuenta | null>(null);
  useEffect(() => {
    if (!fuente) return;
    // Un cálculo por fotograma como mucho: arrastrando llegan varios cambios en cada uno.
    const turno = requestAnimationFrame(() => {
      const pixeles = muestraDe(fuente, receta);
      if (pixeles) setCuenta(histograma(pixeles));
    });
    return () => cancelAnimationFrame(turno);
  }, [fuente, receta]);
  // Las puntas no cuentan para la escala: un cielo quemado dejaría lo demás en una raya.
  const tope = Math.max(1, ...(cuenta?.barras.slice(1, -1) ?? []));
  return (
    <div class="flex flex-col gap-1">
      <svg
        aria-hidden="true"
        viewBox={`0 0 ${BARRAS} 64`}
        preserveAspectRatio="none"
        class="bg-bg-subtle text-text-muted h-16 w-full rounded-sm"
      >
        {(cuenta?.barras ?? []).map((n, i) => {
          const alto = Math.min(1, n / tope) * 64;
          return <rect key={i} x={i} y={64 - alto} width={1} height={alto} fill="currentColor" />;
        })}
      </svg>
      <p role="status" class="text-text-muted min-h-4 text-xs tabular-nums">
        {cuenta ? t('editor.histogramClipped', { low: cuenta.sombras, high: cuenta.luces }) : ''}
      </p>
    </div>
  );
}
