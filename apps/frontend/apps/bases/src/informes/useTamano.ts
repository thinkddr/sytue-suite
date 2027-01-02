/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que mide un elemento, en píxeles. Un gráfico se dibuja a su tamaño real y no se
 * escala: escalado, el texto de los ejes encogería con el objeto.
 */
import type { RefObject } from 'preact';
import { useLayoutEffect, useRef, useState } from 'preact/hooks';

export function useTamano<E extends HTMLElement>(): {
  ref: RefObject<E | null>;
  w: number;
  h: number;
} {
  const ref = useRef<E | null>(null);
  const [caja, setCaja] = useState({ w: 0, h: 0 });
  useLayoutEffect(() => {
    const el = ref.current;
    if (!el) return;
    const medir = (): void =>
      setCaja((c) =>
        c.w === el.clientWidth && c.h === el.clientHeight
          ? c
          : { w: el.clientWidth, h: el.clientHeight },
      );
    medir();
    if (typeof ResizeObserver !== 'function') return;
    const o = new ResizeObserver(medir);
    o.observe(el);
    return () => o.disconnect();
  }, []);
  return { ref, ...caja };
}
