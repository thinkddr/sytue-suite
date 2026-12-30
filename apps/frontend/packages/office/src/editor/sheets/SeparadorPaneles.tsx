/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La barra que separa dos paneles de una hoja dividida (`division.ts`): se arrastra, se mueve
 * con las flechas y se quita con Supr, con dos clics o llevándola al borde.
 */
import { cx, usePointerDrag } from '@sytue/ui';
import type { JSX } from 'preact';
import { useRef } from 'preact/hooks';
import type { DocsT } from '../../i18n';
import { PANEL_MIN } from './division';

const PASO = 24;

export function SeparadorPaneles(p: {
  /** De pie, entre dos paneles que van lado a lado. */
  deLado: boolean;
  /** Por dónde va, en px de maqueta. */
  corte: number;
  zoom: number;
  fijo: boolean;
  /** Mientras se arrastra; null, se ha dejado. */
  onMover: (corte: number | null) => void;
  /** Dónde queda; 0 lo quita. */
  onPoner: (corte: number) => void;
  t: DocsT;
}): JSX.Element {
  const { deLado, corte, zoom, fijo } = p;
  const vaRef = useRef<number | null>(null);
  const gesto = usePointerDrag<{ corte: number; tope: number }>({
    onMove: (m) => {
      const en = m.data.corte + (deLado ? m.dxRaw : m.dyRaw) / zoom;
      vaRef.current = Math.min(Math.max(en, 0), m.data.tope);
      p.onMover(vaRef.current);
    },
    onEnd: ({ tope }) => {
      const en = vaRef.current;
      p.onMover(null);
      if (en !== null) p.onPoner(en < PANEL_MIN || en > tope - PANEL_MIN ? 0 : en);
    },
    onCancel: () => p.onMover(null),
  });
  const clase = cx(
    'bg-border-strong relative z-10 touch-none select-none',
    deLado ? 'col-start-2 row-span-full' : 'col-span-full row-start-2',
  );
  if (fijo) return <div aria-hidden="true" class={clase} />;
  /** Lo que queda hasta el otro borde, en px de maqueta: hasta donde llega. */
  const quedaTras = (barra: HTMLElement): number => {
    const b = barra.getBoundingClientRect();
    const caja = barra.parentElement!.getBoundingClientRect();
    return (deLado ? caja.right - b.right : caja.bottom - b.bottom) / zoom;
  };
  return (
    <div
      role="separator"
      // oxlint-disable-next-line jsx-a11y/no-noninteractive-tabindex -- WAI-ARIA Window Splitter: con aria-valuenow se enfoca y se mueve con las flechas
      tabIndex={0}
      data-separador={deLado ? 'x' : 'y'}
      aria-label={p.t('pdf.view.split.bar')}
      aria-orientation={deLado ? 'vertical' : 'horizontal'}
      aria-valuemin={PANEL_MIN}
      aria-valuenow={Math.round(corte)}
      aria-keyshortcuts="Delete"
      class={cx(
        clase,
        'hover:bg-primary focus-visible:bg-primary focus-visible:outline-none',
        "before:absolute before:content-['']",
        deLado
          ? 'cursor-col-resize before:-inset-x-0.5 before:inset-y-0 pointer-coarse:before:-inset-x-5'
          : 'cursor-row-resize before:inset-x-0 before:-inset-y-0.5 pointer-coarse:before:-inset-y-5',
      )}
      onPointerDown={(e) => {
        const barra = e.currentTarget;
        barra.focus();
        vaRef.current = null;
        gesto.iniciarArrastre(e, { corte, tope: corte + quedaTras(barra) });
      }}
      onPointerMove={gesto.onPointerMove}
      onPointerUp={gesto.onPointerUp}
      onPointerCancel={gesto.onPointerCancel}
      onLostPointerCapture={gesto.onLostPointerCapture}
      onDblClick={() => p.onPoner(0)}
      onKeyDown={(e) => {
        const sitio = Math.max(quedaTras(e.currentTarget) - PANEL_MIN, 0);
        const n = {
          [deLado ? 'ArrowLeft' : 'ArrowUp']: Math.max(corte - PASO, PANEL_MIN),
          [deLado ? 'ArrowRight' : 'ArrowDown']: corte + Math.min(PASO, sitio),
          Delete: 0,
          Backspace: 0,
        }[e.key];
        if (n === undefined) return;
        e.preventDefault();
        e.stopPropagation();
        p.onPoner(n);
      }}
    />
  );
}
