/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La curva de tonos: a la izquierda las sombras, a la derecha las luces. Cada punto se
 * arrastra o se mueve con las flechas; donde no hay, un toque añade otro.
 */
import type { JSX } from 'preact';
import { useRef } from 'preact/hooks';
import { usePointerDrag } from '@sytue/ui';
import { tablaDeCurva } from '../editor/capas.js';
import { redondeado } from '../editor/pincelada.js';
import { MAX_PUNTOS_CURVA } from '../editor/receta.js';
import type { T } from '../i18n/index.js';

/** Dos puntos en la misma vertical no son una curva. */
const HUECO = 0.01;

/** La recta de esquina a esquina, que no cambia nada, y si dos curvas son la misma. */
export const PLANA: readonly number[] = [0, 0, 1, 1];
export const iguales = (a: readonly number[], b: readonly number[]): boolean =>
  a.length === b.length && a.every((v, i) => v === b[i]);

function caminoSuave(puntos: readonly number[]): string {
  const tabla = tablaDeCurva(puntos);
  return Array.from(
    { length: 65 },
    (_, i) => `${i ? 'L' : 'M'}${(i / 64) * 100} ${100 - tabla[i * 16]! * 100}`,
  ).join('');
}

export function CurvaEditable({
  t,
  puntos,
  rotulo,
  recta = false,
  alCambiar,
}: {
  t: T;
  /** Qué curva es, si en el panel hay más de una. */
  rotulo?: string;
  /** Va de punto a punto en línea recta. */
  recta?: boolean;
  puntos: readonly number[];
  /** `clave` junta los cambios de un mismo punto al deshacer. */
  alCambiar: (puntos: number[], clave?: string) => void;
}): JSX.Element {
  const caja = useRef<HTMLDivElement>(null);
  const n = puntos.length / 2;
  const x = (i: number) => puntos[2 * i]!;
  const y = (i: number) => puntos[2 * i + 1]!;
  const mover = (i: number, a: number, b: number) => {
    const desde = i === 0 ? 0 : x(i - 1) + HUECO;
    const hasta = i === n - 1 ? 1 : x(i + 1) - HUECO;
    alCambiar(
      puntos
        .with(2 * i, redondeado(Math.min(hasta, Math.max(desde, a))))
        .with(2 * i + 1, redondeado(Math.min(1, Math.max(0, b)))),
      `punto${i}`,
    );
  };
  const en = (e: PointerEvent): [number, number] => {
    const r = caja.current!.getBoundingClientRect();
    return [(e.clientX - r.left) / r.width, 1 - (e.clientY - r.top) / r.height];
  };
  const arrastre = usePointerDrag<number>({ onMove: ({ data: i }, e) => mover(i, ...en(e)) });
  const anyadir = (e: PointerEvent) => {
    if (n >= MAX_PUNTOS_CURVA) return;
    const [a, b] = en(e);
    let i = 0;
    while (i < n && x(i) < a) i += 1;
    if ((i > 0 && a - x(i - 1) < HUECO) || (i < n && x(i) - a < HUECO)) return;
    alCambiar(puntos.toSpliced(2 * i, 0, redondeado(a), redondeado(Math.min(1, Math.max(0, b)))));
    arrastre.iniciarArrastre(e, i);
  };
  const camino = recta
    ? `M0 ${100 - y(0) * 100}${Array.from({ length: n }, (_, i) => `L${x(i) * 100} ${100 - y(i) * 100}`).join('')}H100`
    : caminoSuave(puntos);
  return (
    <div class="flex flex-col gap-1" role="group" aria-label={rotulo ?? t('editor.curves')}>
      {rotulo ? (
        <span aria-hidden="true" class="text-sm">
          {rotulo}
        </span>
      ) : null}
      {/* oxlint-disable-next-line jsx-a11y/no-static-element-interactions -- los puntos son botones; aquí solo se recoge el toque que añade otro */}
      <div
        ref={caja}
        class="bg-bg-subtle border-border relative mx-2 my-1 aspect-square cursor-crosshair touch-none rounded-sm border"
        onPointerDown={anyadir}
        onPointerMove={arrastre.onPointerMove}
        onPointerUp={arrastre.onPointerUp}
        onPointerCancel={arrastre.onPointerCancel}
        onLostPointerCapture={arrastre.onLostPointerCapture}
      >
        <svg
          aria-hidden="true"
          viewBox="0 0 100 100"
          preserveAspectRatio="none"
          class="absolute inset-0 h-full w-full"
        >
          <path
            d="M25 0V100M50 0V100M75 0V100M0 25H100M0 50H100M0 75H100M0 100L100 0"
            class="text-border"
            stroke="currentColor"
            vector-effect="non-scaling-stroke"
          />
          <path
            d={camino}
            fill="none"
            class="text-primary"
            stroke="currentColor"
            stroke-width="2"
            vector-effect="non-scaling-stroke"
          />
        </svg>
        {Array.from({ length: n }, (_, i) => (
          <button
            key={i}
            type="button"
            aria-label={`${t('editor.curvePoint', { index: i + 1 })}: ${Math.round(x(i) * 100)}, ${Math.round(y(i) * 100)}`}
            class="sytue-focus-ring absolute grid size-6 -translate-x-1/2 -translate-y-1/2 cursor-grab touch-none place-items-center rounded-full pointer-coarse:size-[max(44px,2.75rem)]"
            style={{ left: `${x(i) * 100}%`, top: `${(1 - y(i)) * 100}%` }}
            onPointerDown={(e) => {
              e.stopPropagation();
              arrastre.iniciarArrastre(e, i);
            }}
            onKeyDown={(e) => {
              const d = e.shiftKey ? 0.05 : 0.01;
              const paso = {
                ArrowLeft: [-d, 0],
                ArrowRight: [d, 0],
                ArrowUp: [0, d],
                ArrowDown: [0, -d],
              }[e.key];
              if (paso) mover(i, x(i) + paso[0]!, y(i) + paso[1]!);
              else if ((e.key === 'Delete' || e.key === 'Backspace') && n > 2) {
                alCambiar(puntos.toSpliced(2 * i, 2));
              } else return;
              e.preventDefault();
            }}
          >
            <span class="bg-primary ring-surface size-2.5 rounded-full ring-2" />
          </button>
        ))}
      </div>
      <p class="text-text-muted text-xs">{t('editor.curveHint')}</p>
    </div>
  );
}
