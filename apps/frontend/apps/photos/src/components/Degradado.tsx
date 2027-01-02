/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los colores de un degradado. Cada uno se arrastra o se mueve con las flechas; donde no hay,
 * un toque añade otro, y Supr lo quita.
 */
import type { JSX } from 'preact';
import { useRef, useState } from 'preact/hooks';
import type { Locale } from '@sytue/i18n';
import { cx, usePointerDrag } from '@sytue/ui';
import type { Parada } from '../editor/catalogo.js';
import { MAX_PARADAS } from '../editor/compuestas.js';
import { redondeado } from '../editor/pincelada.js';
import type { T } from '../i18n/index.js';
import { CampoDeColor, Deslizador, escribir } from './Campos.js';

const css = ([, r, g, b, o]: Parada): string =>
  `rgb(${[r, g, b].map((v) => Math.round(v * 255)).join(' ')} / ${o})`;

/** El color que ya hay en un sitio: añadir ahí otro no cambia nada hasta que se le da color. */
function colorEn(paradas: readonly Parada[], en: number): Parada {
  const i = Math.max(
    1,
    paradas.findIndex((p) => p[0] >= en),
  );
  const [a, b] = [paradas[i - 1]!, paradas[i] ?? paradas.at(-1)!];
  const k = b[0] > a[0] ? Math.min(1, Math.max(0, (en - a[0]) / (b[0] - a[0]))) : 0;
  const entre = (c: 1 | 2 | 3 | 4) => redondeado(a[c] + (b[c] - a[c]) * k);
  return [redondeado(en), entre(1), entre(2), entre(3), entre(4)];
}

export function Degradado({
  t,
  locale,
  id,
  paradas,
  sinOpacidad = false,
  alCambiar,
}: {
  t: T;
  locale: Locale;
  id: string;
  paradas: readonly Parada[];
  /** Un mapa de degradado tiñe la foto: sus colores no son transparentes. */
  sinOpacidad?: boolean;
  /** `clave` junta los cambios de un mismo color al deshacer. */
  alCambiar: (paradas: Parada[], clave?: string) => void;
}): JSX.Element {
  const caja = useRef<HTMLDivElement>(null);
  const [cual, setCual] = useState(0);
  const i = Math.min(cual, paradas.length - 1);
  const elegida = paradas[i]!;
  const mover = (n: number, a: number) => {
    const [antes, despues] = [paradas[n - 1]?.[0] ?? 0, paradas[n + 1]?.[0] ?? 1];
    const [, ...resto] = paradas[n]!;
    alCambiar(
      paradas.with(n, [redondeado(Math.min(despues, Math.max(antes, a))), ...resto]),
      `parada${n}`,
    );
  };
  const quitar = (n: number) => {
    if (paradas.length <= 2) return;
    alCambiar(paradas.toSpliced(n, 1));
    setCual(Math.max(0, n - 1));
  };
  const en = (e: PointerEvent): number => {
    const r = caja.current!.getBoundingClientRect();
    return (e.clientX - r.left) / r.width;
  };
  const arrastre = usePointerDrag<number>({ onMove: ({ data: n }, e) => mover(n, en(e)) });
  const anyadir = (e: PointerEvent) => {
    if (paradas.length >= MAX_PARADAS) return;
    const nueva = colorEn(paradas, Math.min(1, Math.max(0, en(e))));
    const n = paradas.filter((p) => p[0] <= nueva[0]).length;
    alCambiar(paradas.toSpliced(n, 0, nueva));
    setCual(n);
    arrastre.iniciarArrastre(e, n);
  };
  return (
    <div class="flex flex-col gap-2">
      {/* oxlint-disable-next-line jsx-a11y/no-static-element-interactions -- los colores son botones; aquí solo se recoge el toque que añade otro */}
      <div
        ref={caja}
        class="relative mx-2 h-9 cursor-crosshair touch-none"
        onPointerDown={anyadir}
        onPointerMove={arrastre.onPointerMove}
        onPointerUp={arrastre.onPointerUp}
        onPointerCancel={arrastre.onPointerCancel}
        onLostPointerCapture={arrastre.onLostPointerCapture}
      >
        <div
          aria-hidden="true"
          class="border-border absolute inset-x-0 top-0 h-5 rounded-sm border"
          style={{
            background: `linear-gradient(to right, ${paradas
              .map((p) => `${css(p)} ${p[0] * 100}%`)
              .join(
                ', ',
              )}), conic-gradient(#bbb 25%, #fff 0 50%, #bbb 0 75%, #fff 0) 0 0 / 10px 10px`,
          }}
        />
        {paradas.map((p, n) => (
          <button
            key={n}
            type="button"
            aria-pressed={n === i}
            aria-label={`${t('editor.gradientStop', { index: n + 1 })}: ${escribir(locale, p[0], 'porciento')}`}
            class="sytue-focus-ring absolute bottom-0 grid size-5 -translate-x-1/2 cursor-grab touch-none place-items-center rounded-full pointer-coarse:size-[max(44px,2.75rem)] pointer-coarse:translate-y-3"
            style={{ left: `${p[0] * 100}%` }}
            onPointerDown={(e) => {
              e.stopPropagation();
              setCual(n);
              arrastre.iniciarArrastre(e, n);
            }}
            onFocus={() => setCual(n)}
            onKeyDown={(e) => {
              const d = e.shiftKey ? 0.05 : 0.01;
              if (e.key === 'ArrowLeft') mover(n, p[0] - d);
              else if (e.key === 'ArrowRight') mover(n, p[0] + d);
              else if (e.key === 'Delete' || e.key === 'Backspace') quitar(n);
              else return;
              e.preventDefault();
              e.stopPropagation();
            }}
          >
            <span
              class={cx(
                'size-4 rounded-full border-2 shadow-sm',
                n === i ? 'border-primary' : 'border-surface',
              )}
              style={{ background: css([p[0], p[1], p[2], p[3], 1]) }}
            />
          </button>
        ))}
      </div>
      <p class="text-text-muted text-xs">{t('editor.gradientHint')}</p>
      <CampoDeColor
        rotulo={t('editor.color')}
        valor={[elegida[1], elegida[2], elegida[3]]}
        alCambiar={([r, g, b]) =>
          alCambiar(paradas.with(i, [elegida[0], r, g, b, elegida[4]]), `color${i}`)
        }
      />
      {sinOpacidad ? null : (
        <Deslizador
          id={`${id}-opacidad`}
          rotulo={t('editor.opacity')}
          valor={elegida[4]}
          limites={[0, 1]}
          neutro={1}
          escrito={escribir(locale, elegida[4], 'porciento')}
          alCambiar={(o) =>
            alCambiar(
              paradas.with(i, [elegida[0], elegida[1], elegida[2], elegida[3], redondeado(o)]),
              `opacidad${i}`,
            )
          }
        />
      )}
    </div>
  );
}
