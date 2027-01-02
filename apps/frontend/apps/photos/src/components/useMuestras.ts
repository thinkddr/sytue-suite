/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los puntos de la foto de los que se mira el color: van con ella, y se cogen donde están.
 */
import { useRef, useState } from 'preact/hooks';
import { usePointerDrag } from '@sytue/ui';
import { MAX_MUESTRAS, type Muestra } from '../editor/ayudas.js';
import { preciso, type Punto } from '../editor/pincelada.js';
import type { AyudasVivas } from './useAyudas.js';

const dentro = (p: Punto): Punto =>
  p.map((v) => preciso(Math.min(1, Math.max(0, v)))) as [number, number];

export function useMuestras(a: AyudasVivas, enMarco: (e: PointerEvent) => Punto) {
  const [viva, setViva] = useState<{ i: number; en: Punto } | null>(null);
  const ultima = useRef<typeof viva>(null);
  const llevar = (v: typeof viva) => {
    ultima.current = v;
    setViva(v);
  };
  const suyas = a.deFrente ? [] : (a.ayudas.muestras ?? []);
  const cambiar = (como: (x: readonly Muestra[]) => readonly Muestra[], clave?: string) =>
    a.con((x) => ({ ...x, muestras: como(x.muestras ?? []) }), clave);
  const conDatos = (i: number, params: Partial<Muestra['params']>, clave?: string) =>
    cambiar((x) => x.with(i, { params: { ...x[i]!.params, ...params } }), clave);
  const mover = (i: number, p: Punto, clave?: string) => {
    const [x, y] = dentro(p);
    conDatos(i, { x, y }, clave);
  };
  const arrastre = usePointerDrag<number>({
    onMove: ({ data }, e) => llevar({ i: data, en: dentro(a.punto(e, enMarco(e))) }),
    onEnd: (i) => {
      const en = ultima.current?.en;
      llevar(null);
      if (en) mover(i, en);
    },
    onCancel: () => llevar(null),
  });
  return {
    /** Con la que se está llevando en su sitio de ahora. */
    todas: suyas.map(({ params: { x, y, modelo } }, i) => ({
      en: viva?.i === i ? viva.en : ([x, y] as Punto),
      modelo,
    })),
    /** Caben más, y la foto entera está delante. */
    caben: !a.deFrente && suyas.length < MAX_MUESTRAS,
    poner: (p: Punto, modelo: number) => {
      const [x, y] = dentro(p);
      cambiar((s) => [...s, { params: { x, y, modelo } }]);
    },
    mover,
    decir: (i: number, modelo: number) => conDatos(i, { modelo }),
    quitar: (i: number) => cambiar((x) => x.toSpliced(i, 1)),
    alCoger: (e: PointerEvent, i: number) => {
      e.preventDefault();
      e.stopPropagation();
      (e.currentTarget as HTMLElement).focus();
      arrastre.iniciarArrastre(e, i);
    },
    gestos: {
      onPointerMove: arrastre.onPointerMove,
      onPointerUp: arrastre.onPointerUp,
      onPointerCancel: arrastre.onPointerCancel,
      onLostPointerCapture: arrastre.onLostPointerCapture,
    },
  };
}
export type MuestrasVivas = ReturnType<typeof useMuestras>;
