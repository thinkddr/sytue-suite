/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Poner, llevar y quitar guías con el puntero, y mover el cero de las reglas. Mientras se arrastra no se
 * toca la receta: al soltar queda en un solo cambio, y una guía que se saca de la foto se quita.
 */
import { useRef, useState } from 'preact/hooks';
import { usePointerDrag } from '@sytue/ui';
import { MAX_GUIAS, type Ayudas } from '../editor/ayudas.js';
import { aLaMarca } from '../editor/cuadriculas.js';
import { preciso, type Punto } from '../editor/pincelada.js';
import type { AyudasVivas } from './useAyudas.js';

/** Cero, las verticales: se mueven a lo ancho. */
export type Eje = 0 | 1;
export const LISTA = ['verticales', 'horizontales'] as const satisfies readonly (keyof Ayudas)[];

interface Llevada {
  que: Eje | 'origen';
  /** La que se lleva; `null` si se está poniendo. */
  i: number | null;
}
interface Viva extends Llevada {
  en: Punto;
}
const fuera = (v: number) => v < 0 || v > 1;

export function useGuias(a: AyudasVivas, enMarco: (e: PointerEvent) => Punto) {
  const [viva, setViva] = useState<Viva | null>(null);
  const ultima = useRef<Viva | null>(null);
  const llevar = (v: Viva | null) => {
    ultima.current = v;
    setViva(v);
  };
  const { origenx = 0, origeny = 0, fijas = 0 } = a.q;
  /** Pone, mueve o quita una; `null` en `en` es que se quita. */
  const poner = (eje: Eje, i: number | null, en: number | null, clave?: string) =>
    a.con((x) => {
      const suyas = x[LISTA[eje]] ?? [];
      if (i === null && (en === null || suyas.length >= MAX_GUIAS)) return x;
      const nuevas =
        i === null
          ? [...suyas, preciso(en!)]
          : en === null
            ? suyas.toSpliced(i, 1)
            : suyas.with(i, preciso(en));
      return { ...x, [LISTA[eje]]: nuevas };
    }, clave);
  const alOrigen = ([x, y]: Punto) =>
    a.conParams({ origenx: preciso(x) || undefined, origeny: preciso(y) || undefined });

  const arrastre = usePointerDrag<Llevada>({
    onMove: ({ data }, e) => {
      const p = enMarco(e);
      if (data.que === 'origen') {
        llevar({ ...data, en: a.punto(e, p, { sinCero: true }) });
        return;
      }
      const ejes = [data.que === 0, data.que === 1] as const;
      const [w, h] = a.hoja;
      const escala = a.escala();
      const enMarcas = (v: number, eje: Eje, lado: number, cero: number) =>
        aLaMarca(v * lado, cero * lado, a.unidadEn(eje), a.compasEn(eje, escala)) / lado;
      const en: Punto = e.shiftKey
        ? [enMarcas(p[0], 0, w, origenx), enMarcas(p[1], 1, h, origeny)]
        : a.punto(e, p, { ejes, sinGuias: true });
      llevar({ ...data, en });
    },
    onEnd: ({ que, i }) => {
      const en = ultima.current?.en;
      llevar(null);
      if (!en) return;
      if (que === 'origen') alOrigen(en);
      else poner(que, i, fuera(en[que]) ? null : en[que]);
    },
    onCancel: () => llevar(null),
  });
  const coger = (e: PointerEvent, data: Llevada) => {
    e.preventDefault();
    e.stopPropagation();
    arrastre.iniciarArrastre(e, data);
  };

  const deEje = (eje: Eje) => {
    const suyas = a.ayudas[LISTA[eje]] ?? [];
    const v = viva?.que === eje ? viva : null;
    const donde = suyas.map((en, i) => ({ eje, i, en: v?.i === i ? v.en[eje] : en }));
    return v && v.i === null ? [...donde, { eje, i: null, en: v.en[eje] }] : donde;
  };
  return {
    /** Las que se ven, con la que se está llevando en su sitio de ahora. */
    todas: [...deEje(0), ...deEje(1)].filter((g) => !fuera(g.en)),
    /** Qué se está llevando. */
    llevando: viva,
    /** Dónde queda el cero de las reglas. */
    origen: viva?.que === 'origen' ? viva.en : ([origenx, origeny] as Punto),
    fijas: fijas > 0,
    poner,
    alOrigen,
    /** Lo de arrastrar, para lo que se coja con el puntero. */
    gestos: {
      onPointerMove: arrastre.onPointerMove,
      onPointerUp: arrastre.onPointerUp,
      onPointerCancel: arrastre.onPointerCancel,
      onLostPointerCapture: arrastre.onLostPointerCapture,
    },
    nueva: (e: PointerEvent, eje: Eje) => coger(e, { que: eje, i: null }),
    moverOrigen: (e: PointerEvent) => coger(e, { que: 'origen', i: null }),
    /** Con Alt se quita, y con Ctrl o Cmd se deja otra donde se suelte. */
    alCoger: (e: PointerEvent, eje: Eje, i: number) => {
      if (!e.altKey) coger(e, { que: eje, i: e.ctrlKey || e.metaKey ? null : i });
      else {
        e.stopPropagation();
        poner(eje, i, null);
      }
    },
  };
}
export type GuiasVivas = ReturnType<typeof useGuias>;
