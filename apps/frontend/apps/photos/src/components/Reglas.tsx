/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las reglas del borde de la mesa. De ellas se sacan las guías, y de su esquina, el cero; las dos cosas
 * se pueden escribir en el panel de las ayudas.
 */
import type { JSX, RefObject } from 'preact';
import { useLayoutEffect, useState } from 'preact/hooks';
import { formatNumber, type Locale } from '@sytue/i18n';
import { cx } from '@sytue/ui';
import { marcasDe, type Rect } from '../editor/cuadriculas.js';
import type { T } from '../i18n/index.js';
import { cajaEnMesa } from '../lib/puntero.js';
import type { AyudasVivas } from './useAyudas.js';
import type { Eje, GuiasVivas } from './useGuias.js';

/** Lo que mide de ancho una regla, en píxeles de la pantalla. */
export const ANCHO_DE_REGLA = 20;

export interface Sitio {
  /** La esquina de la foto, dentro de la mesa. */
  x: number;
  y: number;
  /** Los píxeles de la pantalla que ocupa uno de la foto. */
  escala: number;
  /** Lo que mide la mesa. */
  ancho: number;
  alto: number;
}

/** Dónde está la foto en la mesa. `claves` es lo que la mueve sin que cambie de tamaño. */
export function useSitio(
  mesa: RefObject<HTMLElement | null>,
  caja: RefObject<HTMLElement | null>,
  lado: number,
  claves: readonly unknown[],
): Sitio {
  const [sitio, setSitio] = useState<Sitio>({ x: 0, y: 0, escala: 1, ancho: 0, alto: 0 });
  useLayoutEffect(() => {
    const [m, c] = [mesa.current, caja.current];
    if (!m || !c) return;
    const medir = () => {
      const [r, s] = [m.getBoundingClientRect(), cajaEnMesa(c)];
      const nuevo = {
        x: s.centro[0] - s.ancho / 2 - r.left,
        y: s.centro[1] - s.alto / 2 - r.top,
        escala: s.ancho / lado || 1,
        ancho: r.width,
        alto: r.height,
      };
      setSitio((x) =>
        Object.entries(nuevo).every(([k, v]) => x[k as keyof Sitio] === v) ? x : nuevo,
      );
    };
    medir();
    const observador = new ResizeObserver(medir);
    observador.observe(m);
    observador.observe(c);
    return () => observador.disconnect();
    // eslint-disable-next-line react-hooks/exhaustive-deps -- las claves las dice quien llama
  }, [mesa, caja, lado, ...claves]);
  return sitio;
}

export function Reglas({
  t,
  locale,
  a,
  g,
  sitio,
  elegida,
  marcas,
}: {
  t: T;
  locale: Locale;
  a: AyudasVivas;
  g: GuiasVivas;
  sitio: Sitio;
  /** Lo que ocupa la capa elegida, que se señala. */
  elegida: Rect | undefined;
  /** Por dónde va el puntero: lo mueve la mesa, sin repintar nada. */
  marcas: readonly [RefObject<SVGPathElement | null>, RefObject<SVGPathElement | null>];
}): JSX.Element {
  return (
    <>
      {([0, 1] as const).map((eje) => (
        <Regla key={eje} {...{ locale, eje, a, g, sitio, elegida }} marca={marcas[eje]} />
      ))}
      <button
        type="button"
        aria-label={t('editor.rulerOrigin')}
        title={t('editor.rulerOrigin')}
        class="sytue-focus-ring bg-surface border-border text-text-muted absolute top-0 left-0 z-20 cursor-crosshair touch-none border-r border-b"
        style={{ width: `${ANCHO_DE_REGLA}px`, height: `${ANCHO_DE_REGLA}px` }}
        onPointerDown={g.moverOrigen}
        {...g.gestos}
        onDblClick={() => g.alOrigen([0, 0])}
      >
        <svg aria-hidden="true" viewBox="0 0 20 20" class="h-full w-full">
          <path d="M4 13H16M13 4V16" stroke="currentColor" stroke-dasharray="2 1.5" />
        </svg>
      </button>
    </>
  );
}

function Regla({
  locale,
  eje,
  a,
  g,
  sitio,
  elegida,
  marca,
}: {
  locale: Locale;
  eje: Eje;
  a: AyudasVivas;
  g: GuiasVivas;
  sitio: Sitio;
  elegida: Rect | undefined;
  marca: RefObject<SVGPathElement | null>;
}): JSX.Element {
  const { escala } = sitio;
  const [desde, largo] = eje === 0 ? [sitio.x, sitio.ancho] : [sitio.y, sitio.alto];
  const compas = a.compasEn(eje, escala);
  const marcas = marcasDe(
    -desde / escala,
    (largo - desde) / escala,
    g.origen[eje] * a.hoja[eje],
    a.unidadEn(eje),
    compas,
  );
  /** Una raya de ese largo en ese sitio, desde el lado de la foto. */
  const raya = (en: number, l: number) =>
    eje === 0
      ? `M${en} ${ANCHO_DE_REGLA}V${ANCHO_DE_REGLA - l}`
      : `M${ANCHO_DE_REGLA} ${en}H${ANCHO_DE_REGLA - l}`;
  const suya = elegida && [desde + elegida[eje] * escala, desde + elegida[eje + 2]! * escala];
  return (
    // oxlint-disable-next-line jsx-a11y/no-static-element-interactions -- sacar una guía; en el panel se escribe
    <div
      class={cx(
        'bg-surface border-border text-text-muted absolute top-0 left-0 z-10 touch-none',
        eje === 0 ? 'w-full cursor-row-resize border-b' : 'h-full cursor-col-resize border-r',
      )}
      style={{ [eje === 0 ? 'height' : 'width']: `${ANCHO_DE_REGLA}px` }}
      // De la de arriba salen las horizontales.
      onPointerDown={(e) => g.nueva(e, eje === 0 ? 1 : 0)}
      {...g.gestos}
    >
      <svg aria-hidden="true" class="pointer-events-none block h-full w-full overflow-hidden">
        {suya ? (
          <rect
            {...(eje === 0
              ? { x: suya[0], y: 0, width: suya[1]! - suya[0]!, height: ANCHO_DE_REGLA }
              : { x: 0, y: suya[0], width: ANCHO_DE_REGLA, height: suya[1]! - suya[0]! })}
            class="fill-primary"
            opacity={0.2}
          />
        ) : null}
        <path
          d={marcas
            .map(({ en, conta, valor }) => {
              const medio = compas.partes % 2 === 0 && esMedio(valor, compas.cada);
              return raya(desde + en * escala, conta ? ANCHO_DE_REGLA : medio ? 8 : 4);
            })
            .join('')}
          stroke="currentColor"
          opacity={0.6}
        />
        {marcas
          .filter((m) => m.conta)
          .map(({ en, valor }) => {
            const p = desde + en * escala;
            return (
              <text
                key={valor}
                fill="currentColor"
                font-size="9"
                transform={
                  eje === 0 ? `translate(${p + 3} 9)` : `translate(9 ${p - 3}) rotate(-90)`
                }
              >
                {formatNumber(locale, valor, { maximumFractionDigits: 4, useGrouping: false })}
              </text>
            );
          })}
        <path
          ref={marca}
          d={raya(0, ANCHO_DE_REGLA)}
          stroke-width="1"
          class="stroke-primary hidden pointer-fine:[&[data-dentro]]:block"
        />
      </svg>
    </div>
  );
}

/** ¿Cae justo a mitad de camino entre dos con número? */
const esMedio = (valor: number, cada: number): boolean => {
  const k = Math.abs(valor / cada) % 1;
  return Math.abs(k - 0.5) < 1e-6;
};
