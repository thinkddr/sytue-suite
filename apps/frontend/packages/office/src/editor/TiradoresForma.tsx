/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los tiradores amarillos de una forma: cambian una de sus proporciones (la esquina de un
 * rectángulo redondeado, el grueso y la punta de una flecha…). Van en una caja que mide lo que la
 * forma y gira con ella.
 */
import type { JSX } from 'preact';
import { useRef } from 'preact/hooks';
import { moverTirador, tiradoresDe } from '@sytue/escena';
import type { Tirador } from '@sytue/escena';
import { useT } from './context';
import { grosorDe, grosorDeSerie, margenDeTrazo } from './slides/estilo';
import { giroDe } from './slides/girar';
import type { SlideBox, SlideShape } from './types';

/** Lo que anda un tirador con cada flecha, en px de la forma. */
const PASO = 2;

export interface TiradoresFormaProps {
  b: Pick<SlideBox, 'shape' | 'strokeWidth' | 'rot' | 'flipH' | 'flipV'>;
  /** La caja en px, sin la escala de la vista. */
  w: number;
  h: number;
  /** Píxeles de pantalla por cada uno de la caja. */
  escala: number;
  /** `fin` es que se ha soltado: lo que se guarda y se deshace de una vez. `tecla`, que ha sido con
   *  una flecha, que se repite. */
  onCambiar: (forma: SlideShape, fin: boolean, tecla?: boolean) => void;
}

export function TiradoresForma(p: TiradoresFormaProps): JSX.Element {
  const t = useT();
  const gesto = useRef<{
    x: number;
    y: number;
    de: Tirador;
    forma: SlideShape;
    movido?: boolean;
  } | null>(null);
  const forma = p.b.shape ?? 'rect';
  const [flipH, flipV] = [p.b.flipH === true, p.b.flipV === true];
  // Lo que el borde mete hacia dentro el dibujo (`FormaSvg`).
  const margen = margenDeTrazo(grosorDe(p.b.strokeWidth, grosorDeSerie(forma)));
  const [iw, ih] = [Math.max(1, p.w - 2 * margen), Math.max(1, p.h - 2 * margen)];
  const llevar = (de: Tirador, d: number, desde: SlideShape, fin: boolean, tecla = false): void =>
    p.onCambiar(moverTirador(desde, de.n, iw, ih, de[de.eje] + d) as SlideShape, fin, tecla);

  /** Lo que ha andado el puntero por el eje del tirador, con la forma girada, volteada y a escala. */
  const andado = (e: PointerEvent, g: NonNullable<typeof gesto.current>): number => {
    const a = (-giroDe(p.b) * Math.PI) / 180;
    const [dx, dy] = [(e.clientX - g.x) / p.escala, (e.clientY - g.y) / p.escala];
    return g.de.eje === 'x'
      ? (dx * Math.cos(a) - dy * Math.sin(a)) * (flipH ? -1 : 1)
      : (dx * Math.sin(a) + dy * Math.cos(a)) * (flipV ? -1 : 1);
  };
  const soltar = (e: PointerEvent): void => {
    const g = gesto.current;
    if (!g) return;
    e.stopPropagation();
    gesto.current = null;
    if (g.movido) llevar(g.de, e.type === 'pointercancel' ? 0 : andado(e, g), g.forma, true);
  };

  return (
    <>
      {tiradoresDe(forma, iw, ih).map((de) => {
        const [x, y] = [de.x + margen, de.y + margen];
        return (
          <div
            key={de.n}
            role="slider"
            tabIndex={0}
            aria-label={t('slides.shape.adjust', { n: de.n + 1 })}
            aria-orientation={de.eje === 'x' ? 'horizontal' : 'vertical'}
            aria-valuemin={0}
            aria-valuemax={100}
            aria-valuenow={Math.round((100 * de[de.eje]) / (de.eje === 'x' ? iw : ih))}
            title={t('slides.shape.adjust', { n: de.n + 1 })}
            data-tirador={de.n}
            class="sytue-slide-handle sytue-focus-ring pointer-events-auto absolute h-2.5 w-2.5 -translate-x-1/2 -translate-y-1/2 cursor-pointer rounded-full"
            style={{
              left: `${flipH ? p.w - x : x}px`,
              top: `${flipV ? p.h - y : y}px`,
              background: 'var(--sytue-card-solid-amber)',
              border: '1px solid var(--sytue-on-card-solid-amber)',
            }}
            onPointerDown={(e) => {
              if (e.button !== 0) return;
              e.preventDefault();
              e.stopPropagation();
              (e.currentTarget as HTMLElement).setPointerCapture(e.pointerId);
              gesto.current = { x: e.clientX, y: e.clientY, de, forma };
            }}
            onPointerMove={(e) => {
              const g = gesto.current;
              if (!g) return;
              e.stopPropagation();
              g.movido = true;
              llevar(g.de, andado(e, g), g.forma, false);
            }}
            onPointerUp={soltar}
            onPointerCancel={soltar}
            onDblClick={(e) => e.stopPropagation()}
            onKeyDown={(e) => {
              const d = { ArrowLeft: -1, ArrowUp: -1, ArrowRight: 1, ArrowDown: 1 }[e.key];
              if (d === undefined || e.ctrlKey || e.metaKey || e.altKey) return;
              e.preventDefault();
              e.stopPropagation(); // mueve el tirador, no la forma
              const alReves = de.eje === 'x' ? flipH : flipV;
              llevar(de, d * PASO * (e.shiftKey ? 5 : 1) * (alReves ? -1 : 1), forma, true, true);
            }}
          />
        );
      })}
    </>
  );
}
