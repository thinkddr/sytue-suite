/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que se está dibujando pulsando esquinas: el trazo hecho, el que sigue al puntero y
 * cómo se termina. Con el dedo no hay tecla Intro, y el doble toque no lo adivina nadie: por
 * eso los botones.
 */
import { useUltimo } from '@sytue/ui';
import { useEffect, useState } from 'preact/hooks';
import type { docsT } from '../i18n';
import type { Pagina } from './api';
import type { Herramienta } from './Barra';
import { bastan, seCierra, type Punto } from './porPuntos';

export function DibujoPorPuntos({
  pagina,
  herramienta,
  puntos,
  color,
  grosor,
  zoom,
  donde,
  onPuntos,
  onTerminar,
  t,
}: {
  pagina: Pagina;
  herramienta: Herramienta;
  puntos: Punto[];
  color: string;
  grosor: number;
  zoom: number;
  /** En qué punto de la página cae el puntero. */
  donde: (e: PointerEvent) => Punto;
  onPuntos: (p: Punto[]) => void;
  onTerminar: () => void;
  t: ReturnType<typeof docsT>;
}) {
  const dondeRef = useUltimo(donde);
  const [sigue, setSigue] = useState<Punto | null>(null);
  const hay = puntos.length > 0;

  useEffect(() => {
    if (!hay) return;
    const alMover = (e: PointerEvent) => setSigue(dondeRef.current(e));
    window.addEventListener('pointermove', alMover);
    return () => {
      window.removeEventListener('pointermove', alMover);
      setSigue(null);
    };
  }, [hay, dondeRef]);

  useEffect(() => {
    if (!hay) return;
    const alPulsar = (e: KeyboardEvent) => {
      if (e.key === 'Enter') onTerminar();
      else if (e.key === 'Backspace') onPuntos(puntos.slice(0, -1));
      // Escape deja el dibujo, no la herramienta.
      else if (e.key === 'Escape') onPuntos([]);
      else return;
      e.preventDefault();
      e.stopPropagation();
    };
    document.addEventListener('keydown', alPulsar, true);
    return () => document.removeEventListener('keydown', alPulsar, true);
  }, [hay, puntos, onPuntos, onTerminar]);

  if (!hay) return null;
  const camino = [...puntos, ...(sigue ? [sigue] : [])].map((p) => p.join(',')).join(' ');
  const trazo = {
    fill: 'none',
    stroke: color,
    'stroke-width': grosor,
    'stroke-linejoin': 'round',
  } as const;
  return (
    <>
      <svg
        class="pointer-events-none absolute inset-0 h-full w-full"
        viewBox={`0 0 ${pagina.ancho} ${pagina.alto}`}
        aria-hidden="true"
        data-por-puntos
      >
        {seCierra(herramienta) ? (
          <polygon points={camino} {...trazo} />
        ) : (
          <polyline points={camino} {...trazo} />
        )}
        {puntos.map(([x, y], i) => (
          <circle key={i} cx={x} cy={y} r={3 / zoom} fill={color} />
        ))}
      </svg>
      <div class="border-border bg-surface fixed inset-x-0 bottom-4 z-30 mx-auto flex w-fit max-w-[calc(100%-2rem)] flex-wrap items-center gap-2 rounded-lg border p-2 text-xs shadow-lg">
        <span role="status" class="text-text-muted">
          {t('pdf.points.help')}
        </span>
        <button
          type="button"
          disabled={!bastan(herramienta, puntos)}
          onClick={onTerminar}
          class="bg-primary sytue-focus-ring rounded px-2 py-1 font-medium text-[var(--sytue-on-primary)] hover:bg-[var(--sytue-primary-hover)] disabled:opacity-40 pointer-coarse:min-h-[max(44px,2.75rem)] pointer-coarse:min-w-[max(44px,2.75rem)]"
        >
          {t('pdf.points.finish')}
        </button>
        <button
          type="button"
          onClick={() => onPuntos([])}
          class="text-text-muted sytue-focus-ring rounded px-2 py-1 pointer-coarse:min-h-[max(44px,2.75rem)] pointer-coarse:min-w-[max(44px,2.75rem)]"
        >
          {t('pdf.cancel')}
        </button>
      </div>
    </>
  );
}
