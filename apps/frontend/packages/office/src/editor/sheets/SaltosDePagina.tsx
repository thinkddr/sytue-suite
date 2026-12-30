/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La vista de saltos de página: sobre la hoja, dónde corta cada página (paginas.ts) y su número.
 * Los saltos puestos a mano van con línea llena y se arrastran; los que salen solos, a trazos. Con
 * el teclado se ponen y se quitan con sus órdenes de la cinta, así que las asas no reciben el foco.
 */
import { usePointerDrag } from '@sytue/ui';
import type { JSX } from 'preact';
import { useState } from 'preact/hooks';
import { useT } from '../context';
import type { SheetPrint } from '../types';
import type { PaginasHoja, TramoPagina } from './paginas';

const ACCENT = 'var(--sytue-primary-600)';

interface Props {
  paginas: PaginasHoja;
  print: SheetPrint | undefined;
  /** Dónde empieza una columna y una fila (desde 1), en px de maqueta. */
  xDe: (n: number) => number;
  yDe: (n: number) => number;
  /** El trozo que se ve, a lo alto: una hoja larga tiene miles de páginas. */
  vista: { top: number; h: number };
  fijo: boolean;
  /** La fila y la columna (desde 0) bajo un punto de la pantalla. */
  bajoPunto: (x: number, y: number) => { c: number; r: number } | null;
  onMover: (filas: boolean, de: number, a: number) => void;
}

interface Arrastre {
  filas: boolean;
  de: number;
  x0: number;
  y0: number;
}
/** Con menos, es un clic en el asa y no un arrastre. */
const MINIMO = 4;

export function SaltosDePagina(props: Props): JSX.Element {
  const { paginas, print, xDe, yDe, vista, fijo } = props;
  const t = useT();
  const [previa, setPrevia] = useState<(Arrastre & { a: number }) | null>(null);
  /** La fila o la columna (desde 1) donde se suelta; null si no se ha movido. */
  const destino = (d: Arrastre, x: number, y: number): number | null => {
    const p = Math.hypot(x - d.x0, y - d.y0) < MINIMO ? null : props.bajoPunto(x, y);
    return p && (d.filas ? p.r : p.c) + 1;
  };
  const gesto = usePointerDrag<Arrastre>({
    onMove: ({ data, clientX, clientY }) => {
      const a = destino(data, clientX, clientY);
      setPrevia(a === null ? null : { ...data, a });
    },
    onEnd: (data, e) => {
      const a = destino(data, e.clientX, e.clientY);
      if (a !== null && a !== data.de) props.onMover(data.filas, data.de, a);
      setPrevia(null);
    },
    onCancel: () => setPrevia(null),
  });

  const margen = Math.max(vista.h, 2000);
  const cerca = (y1: number, y2: number): boolean =>
    y2 >= vista.top - margen && y1 <= vista.top + vista.h + margen;

  const capas = paginas.areas.map((area, i) => {
    const [x1, y1] = [xDe(area.cols[0]![0]), yDe(area.filas[0]![0])];
    const [x2, y2] = [xDe(area.cols.at(-1)![1] + 1), yDe(area.filas.at(-1)![1] + 1)];
    // Donde empieza cada página menos la primera; el salto puede ser de una fila oculta de antes.
    const cortes = (filas: boolean, tramos: readonly TramoPagina[]): JSX.Element[] =>
      tramos.slice(1).flatMap(([n], j) => {
        const previo = tramos[j]![1];
        const mano = print?.[filas ? 'rowBreaks' : 'colBreaks']?.findLast(
          (s) => s > previo && s <= n,
        );
        const mueve = previa !== null && previa.filas === filas && previa.de === mano;
        const en = (filas ? yDe : xDe)(mueve ? previa.a : n);
        if (filas && !mueve && !cerca(en, en)) return [];
        return [
          <div
            key={`${filas ? 'f' : 'c'}${n}`}
            data-salto={mano === undefined ? 'auto' : 'mano'}
            class="absolute"
            style={{
              ...(filas
                ? { left: `${x1}px`, top: `${en - 1}px`, width: `${x2 - x1}px` }
                : { left: `${en - 1}px`, top: `${y1}px`, height: `${y2 - y1}px` }),
              [filas ? 'borderTop' : 'borderLeft']:
                `2px ${mano === undefined ? 'dashed' : 'solid'} ${ACCENT}`,
            }}
          >
            {mano !== undefined && !fijo && (
              <div
                aria-hidden="true"
                title={t('sheet.break.drag')}
                class={`pointer-events-auto absolute touch-none ${
                  filas
                    ? '-top-1 left-0 h-1.5 w-full cursor-row-resize pointer-coarse:-top-2 pointer-coarse:h-4'
                    : 'top-0 -left-1 h-full w-1.5 cursor-col-resize pointer-coarse:-left-2 pointer-coarse:w-4'
                }`}
                onMouseDown={(e) => e.stopPropagation()}
                onPointerDown={(e) => {
                  e.stopPropagation();
                  gesto.iniciarArrastre(e, { filas, de: mano, x0: e.clientX, y0: e.clientY });
                }}
                onPointerMove={gesto.onPointerMove}
                onPointerUp={gesto.onPointerUp}
                onPointerCancel={gesto.onPointerCancel}
                onLostPointerCapture={gesto.onLostPointerCapture}
              />
            )}
          </div>,
        ];
      });
    // Hacia abajo y luego hacia la derecha, como se imprimen.
    const previas = paginas.areas
      .slice(0, i)
      .reduce((n, a) => n + a.filas.length * a.cols.length, 0);
    const rotulos = area.cols.flatMap(([c1, c2], j) =>
      area.filas.flatMap(([f1, f2], k) => {
        const numero = previas + j * area.filas.length + k + 1;
        const [arriba, abajo] = [yDe(f1), yDe(f2 + 1)];
        if (!cerca(arriba, abajo)) return [];
        return [
          <div
            key={`p${numero}`}
            class="text-text-muted absolute flex items-center justify-center text-2xl font-semibold opacity-50"
            style={{
              left: `${xDe(c1)}px`,
              top: `${arriba}px`,
              width: `${xDe(c2 + 1) - xDe(c1)}px`,
              height: `${abajo - arriba}px`,
            }}
          >
            {t('pdf.page.n', { n: String(numero) })}
          </div>,
        ];
      }),
    );
    return (
      <div key={i}>
        {rotulos}
        <div
          class="absolute"
          style={{
            left: `${x1}px`,
            top: `${y1}px`,
            width: `${x2 - x1}px`,
            height: `${y2 - y1}px`,
            border: `2px solid ${ACCENT}`,
          }}
        />
        {cortes(true, area.filas)}
        {cortes(false, area.cols)}
      </div>
    );
  });
  return (
    <div
      aria-hidden="true"
      data-saltos
      class="pointer-events-none absolute top-0 left-0 z-[5] select-none"
    >
      {capas}
    </div>
  );
}
