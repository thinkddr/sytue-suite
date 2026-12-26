/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * «Ampliar un recuadro»: se dibuja uno sobre la ventana y la vista se amplía hasta que la llene.
 * Mide en la ventana y no en la hoja, así que da igual que la vista esté girada o partida.
 * Fyne: `ampliarrecuadro.go`.
 */
import { usePointerDrag } from '@sytue/ui';
import type { ComponentChildren, RefObject } from 'preact';
import { useState } from 'preact/hooks';
import { anclar, volverAlAncla } from './anclaZoom';
import { hojasDe, type Ventana, type Ventanas } from './ventanas';
import { PASO_DE_ZOOM, recuadroEntre, zoomDeRecuadro, type Recuadro } from './visor';

const mide = (cont: HTMLElement) => ({ ancho: cont.clientWidth, alto: cont.clientHeight });

/** Dónde cae en lo que se ve de la ventana, sin su barra de desplazamiento. */
const enVentana = (cont: HTMLElement, e: PointerEvent): [number, number] => {
  const caja = cont.getBoundingClientRect();
  return [e.clientX - caja.left - cont.clientLeft, e.clientY - caja.top - cont.clientTop];
};

export function useAmpliarRecuadro(p: {
  puesta: boolean;
  ventana: Ventana;
  ventanas: Ventanas;
  scrollRef: RefObject<HTMLDivElement | null>;
  /** Un toque sin arrastrar: un paso, en ese punto. */
  onZoom: (delta: number, punto: PointerEvent) => void;
}): {
  alPulsar: (e: PointerEvent) => void;
  gesto: ReturnType<typeof usePointerDrag<[number, number]>>;
  dibujo: ComponentChildren;
} {
  const { zoom, id } = p.ventana;
  const [recuadro, setRecuadro] = useState<Recuadro | null>(null);
  const hasta = (de: [number, number], e: PointerEvent) => {
    const cont = p.scrollRef.current!;
    return recuadroEntre(mide(cont), de, enVentana(cont, e));
  };
  const gesto = usePointerDrag<[number, number]>({
    onMove: (m, e) => setRecuadro(hasta(m.data, e)),
    onCancel: () => setRecuadro(null),
    onEnd: (de, e) => {
      setRecuadro(null);
      const cont = p.scrollRef.current!;
      const r = hasta(de, e);
      const nuevo = zoomDeRecuadro(zoom, mide(cont), r);
      if (nuevo === 0) return p.onZoom(e.shiftKey ? -PASO_DE_ZOOM : PASO_DE_ZOOM, e);
      const hojas = hojasDe(cont);
      const suya = anclar(cont, hojas, r[0] + r[2] / 2, r[1] + r[3] / 2);
      const ancla = suya && { ...suya, x: cont.clientWidth / 2, y: cont.clientHeight / 2 };
      // Con el zoom ya al máximo no hay hojas que esperar.
      if (ancla && nuevo === zoom) volverAlAncla(cont, hojas, ancla);
      p.ventanas.cambiar({ ajuste: 'libre', zoom: nuevo, ancla }, id);
    },
  });
  const cont = p.scrollRef.current;
  return {
    alPulsar: (e) => {
      const cont = p.scrollRef.current!;
      const [x, y] = enVentana(cont, e);
      if (p.puesta && x < cont.clientWidth && y < cont.clientHeight)
        gesto.iniciarArrastre(e, [x, y]);
    },
    gesto,
    dibujo: recuadro && cont && (
      <div
        data-recuadro
        class="border-primary bg-primary/10 pointer-events-none absolute z-10 border"
        style={{
          left: `${cont.offsetLeft + cont.clientLeft + recuadro[0]}px`,
          top: `${cont.offsetTop + cont.clientTop + recuadro[1]}px`,
          width: `${recuadro[2]}px`,
          height: `${recuadro[3]}px`,
        }}
      />
    ),
  };
}
