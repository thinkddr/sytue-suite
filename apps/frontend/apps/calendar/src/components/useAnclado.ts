/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Dónde va un panel flotante pegado a un evento o a un hueco de la rejilla: debajo y a
 * su izquierda; si no cabe, encima; y siempre dentro de la pantalla. Lo usan la vista
 * rápida y la creación rápida.
 */
import type { RefObject } from 'preact';
import { useLayoutEffect, useState } from 'preact/hooks';
import { limitesViewport, observarViewport } from '@sytue/ui';

const MARGIN = 8; // margen mínimo al borde del viewport
const GAP = 6; // separación evento↔panel
const WIDTH = 320; // ancho de los dos paneles (w-80), mientras no hay cuál medir

/** La posición del panel para el ancla, o null hasta medirlo (o sin ella). */
export function useAnclado(
  panelRef: RefObject<HTMLElement | null>,
  anchor: DOMRect | null,
): { top: number; left: number } | null {
  const [pos, setPos] = useState<{ top: number; left: number } | null>(null);
  // Mide el panel ya montado.
  useLayoutEffect(() => {
    if (!anchor) {
      setPos(null);
      return;
    }
    const colocar = (): void => {
      const panel = panelRef.current;
      const v = limitesViewport(MARGIN);
      if (panel) {
        panel.style.maxWidth = `${v.width}px`;
        panel.style.maxHeight = `${v.height}px`;
      }
      const h = panel?.offsetHeight ?? 0;
      const w = panel?.offsetWidth ?? WIDTH;
      const left = Math.max(v.left, Math.min(anchor.left, v.right - w));

      let top = Math.max(v.top, anchor.bottom + GAP);
      if (top + h > v.bottom) {
        const above = anchor.top - GAP - h;
        top = above >= v.top ? above : Math.max(v.top, v.bottom - h);
      }
      setPos({ top, left });
    };
    colocar();
    // Las notas vinculadas llegan después de abrir: su carga puede aumentar la
    // ficha y obliga a volver a encajarla, igual que un cambio de orientación.
    const observer = new ResizeObserver(colocar);
    if (panelRef.current) observer.observe(panelRef.current);
    const dejarDeObservar = observarViewport(colocar);
    return () => {
      observer.disconnect();
      dejarDeObservar();
    };
  }, [anchor, panelRef]);
  return pos;
}
