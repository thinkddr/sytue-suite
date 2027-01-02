/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Pinta como SVG las marcas de una escena (`escena.ts`). Va suelto de `Chart.tsx` porque
 * también lo usan las diapositivas, que no tienen por qué bajar el editor de gráficos de la
 * hoja ni su motor de fórmulas.
 */
import type { JSX } from 'preact';
import type { ChartMark } from './escena';

/** Las marcas de una escena como elementos de SVG: las pintan los gráficos de la hoja y los
 *  de las diapositivas (`slides/grafico.ts`). */
export function MarcasSvg({ marks }: { marks: readonly ChartMark[] }): JSX.Element {
  return (
    <>
      {marks.map((m, i) => {
        switch (m.k) {
          case 'rect':
            return (
              <rect
                key={i}
                x={m.x}
                y={m.y}
                width={m.w}
                height={m.h}
                fill={m.fill}
                shape-rendering="crispEdges"
              >
                {m.title ? <title>{m.title}</title> : null}
              </rect>
            );
          case 'path':
            return (
              <path
                key={i}
                d={m.d}
                fill={m.fill}
                fill-opacity={m.op}
                stroke={m.stroke ?? 'none'}
                stroke-width={m.sw}
                stroke-linecap={m.round ? 'round' : undefined}
                stroke-linejoin="round"
              >
                {m.title ? <title>{m.title}</title> : null}
              </path>
            );
          case 'circle':
            return (
              <circle
                key={i}
                cx={m.cx}
                cy={m.cy}
                r={m.r}
                fill={m.fill}
                fill-opacity={m.op}
                stroke={m.stroke}
                stroke-width={m.sw}
              >
                {m.title ? <title>{m.title}</title> : null}
              </circle>
            );
          case 'line':
            return (
              <line
                key={i}
                x1={m.x1}
                y1={m.y1}
                x2={m.x2}
                y2={m.y2}
                stroke={m.stroke}
                stroke-width={1}
                shape-rendering="crispEdges"
              />
            );
          default:
            return (
              <text key={i} x={m.x} y={m.y} text-anchor={m.anchor} font-size={m.size} fill={m.fill}>
                {m.text}
              </text>
            );
        }
      })}
    </>
  );
}
