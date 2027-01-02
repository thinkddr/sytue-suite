/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que se está dibujando pulsando esquinas: el trazo hecho, el que sigue al puntero y
 * cómo se termina. Con el dedo no hay tecla Intro, y el doble toque no lo adivina nadie: por
 * eso los botones.
 */
import { enCampoDeTexto, useUltimo } from '@sytue/ui';
import type { Ref } from 'preact';
import { useEffect, useState } from 'preact/hooks';
import type { DocsKey, docsT } from '../i18n';
import type { Pagina } from './api';
import type { Herramienta } from './Barra';
import { alturaDe, arcoPor, bastan, mide, seCierra, type Punto } from './porPuntos';
import { medidaViva } from './medidas';

/** Cómo se dibuja, donde no es pulsar esquinas hasta cansarse. */
const AYUDA: Partial<Record<Herramienta, DocsKey>> = {
  angulo: 'pdf.points.help.angle',
  arco: 'pdf.points.help.arc',
  volumen: 'pdf.points.help.volume',
};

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
  altura,
  onAltura,
  campoAltura,
  escala = 1,
  escalaEn,
  locale = 'es',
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
  /** La de un volumen, como se escribe. */
  altura: string;
  onAltura: (a: string) => void;
  campoAltura: Ref<HTMLInputElement>;
  /** Escala 1:N de la página (si no se proporciona `escalaEn`). */
  escala?: number;
  /** Escala 1:N en el punto de inicio del trazado (en coordenadas SVG de la página). */
  escalaEn?: ((inicioSvg: Punto) => number) | undefined;
  /** Idioma para formatear decimales en vivo. */
  locale?: string;
  t: ReturnType<typeof docsT>;
}) {
  const dondeRef = useUltimo(donde);
  const terminarRef = useUltimo(onTerminar);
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
      if (e.key === 'Enter') terminarRef.current();
      else if (e.key === 'Backspace' && !enCampoDeTexto(e.target)) onPuntos(puntos.slice(0, -1));
      // Escape deja el dibujo, no la herramienta.
      else if (e.key === 'Escape') onPuntos([]);
      else return;
      e.preventDefault();
      e.stopPropagation();
    };
    document.addEventListener('keydown', alPulsar, true);
    return () => document.removeEventListener('keydown', alPulsar, true);
  }, [hay, puntos, onPuntos, terminarRef]);

  if (!hay) return null;
  const todos = [...puntos, ...(sigue ? [sigue] : [])];
  const camino = todos.map((p) => p.join(',')).join(' ');
  const arco = herramienta === 'arco' ? arcoPor(todos) : null;
  const escalaActiva = escalaEn && puntos[0] ? escalaEn(puntos[0]) : escala;
  const lectura = mide(herramienta)
    ? medidaViva(herramienta, todos, escalaActiva, locale, alturaDe(altura))
    : '';
  const ancla = sigue ?? puntos.at(-1)!;
  // Las de tres puntos acaban solas.
  const soloTres = herramienta === 'angulo' || herramienta === 'arco';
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
        {arco ? (
          <path d={arco} {...trazo} />
        ) : seCierra(herramienta) ? (
          <polygon points={camino} {...trazo} />
        ) : (
          <polyline points={camino} {...trazo} />
        )}
        {puntos.map(([x, y], i) => (
          <circle key={i} cx={x} cy={y} r={3 / zoom} fill={color} />
        ))}
      </svg>
      {lectura && <EtiquetaDeMedida lectura={lectura} x={ancla[0] * zoom} y={ancla[1] * zoom} />}
      <div class="border-border bg-surface fixed inset-x-0 bottom-4 z-30 mx-auto flex w-fit max-w-[calc(100%-2rem)] flex-wrap items-center gap-2 rounded-lg border p-2 text-xs shadow-lg">
        <span role="status" class="text-text-muted">
          {t(AYUDA[herramienta] ?? 'pdf.points.help')}
        </span>
        {herramienta === 'volumen' && (
          <label class="text-text-muted flex items-center gap-1.5">
            {t('pdf.measure.height')}
            <input
              ref={campoAltura}
              type="text"
              inputMode="decimal"
              value={altura}
              onInput={(e) => onAltura(e.currentTarget.value)}
              class="border-border bg-surface text-text sytue-focus-ring h-7 w-16 rounded border px-1.5 tabular-nums pointer-coarse:h-[max(44px,2.75rem)]"
            />
          </label>
        )}
        {!soloTres && (
          <button
            type="button"
            disabled={
              !bastan(herramienta, puntos) || (herramienta === 'volumen' && !alturaDe(altura))
            }
            onClick={onTerminar}
            class="bg-primary sytue-focus-ring rounded px-2 py-1 font-medium text-[var(--sytue-on-primary)] hover:bg-[var(--sytue-primary-hover)] disabled:opacity-40 pointer-coarse:min-h-[max(44px,2.75rem)] pointer-coarse:min-w-[max(44px,2.75rem)]"
          >
            {t('pdf.points.finish')}
          </button>
        )}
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

/** Insignia flotante con la medida en vivo junto al punto activo al medir o calibrar. */
export function EtiquetaDeMedida({ lectura, x, y }: { lectura: string; x: number; y: number }) {
  return (
    <div
      data-medida-viva
      aria-live="polite"
      class="bg-surface border-border text-text pointer-events-none absolute z-20 -translate-y-full rounded border px-1.5 py-0.5 text-xs font-medium whitespace-nowrap tabular-nums shadow-sm"
      style={{
        left: `${x + 10}px`,
        top: `${Math.max(24, y - 8)}px`,
      }}
    >
      {lectura}
    </div>
  );
}
