/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que se le hace a una capa que cambia la foto de forma: qué nudos hay elegidos, si se mueve la
 * foto o de dónde sale, y las órdenes al núcleo, que es quien hace las cuentas. Las de un mismo gesto
 * salen todas de cómo estaba la capa al empezar, así que de las que se juntan basta con la última.
 */
import type { RefObject } from 'preact';
import { useRef, useState } from 'preact/hooks';
import { useUltimo } from '@sytue/ui';
import { conEco } from '../editor/deformar.js';
import { deformarEnNucleo, type OrdenDeForma } from '../editor/nucleo.js';
import { canonica, type Paso } from '../editor/receta.js';
import { cajaEnMesa } from '../lib/puntero.js';

type Cambiar = (como: (p: Paso) => Paso | null, clave?: string) => void;

/** Lo que ocupa un dedo o la punta del ratón al acertar, en píxeles de la pantalla. */
const ACIERTO = 10;

/** Lo que se arrastra de una vez, y se deshace de una vez. */
export interface GestoDeForma {
  clave: string;
  /** La capa al empezar, que se mira al hacer la primera orden. */
  de?: Paso;
  /** La última que se ha pedido, si aún no se ha hecho. */
  pide?: OrdenDeForma | undefined;
}
let gestos = 0;

const igual = (a: Paso, b: Paso): boolean =>
  canonica({ version: 1, pasos: [a] }) === canonica({ version: 1, pasos: [b] });

export function useForma({
  n,
  capa,
  conCapa,
  caja,
  alFallar,
}: {
  n: number | null;
  capa: Paso | null;
  conCapa: Cambiar;
  /** Lo que mide lo que la foto en la pantalla. */
  caja: RefObject<HTMLElement | null>;
  alFallar: () => void;
}) {
  const [elegidos, setElegidos] = useState<{ de: number | null; cuales: readonly number[] }>({
    de: null,
    cuales: [],
  });
  const [fuente, setFuente] = useState(false);
  const [ver, setVer] = useState(true);
  const [iman, setIman] = useState(true);
  /** Cómo queda lo que se arrastra, mientras el núcleo lo hace. */
  const [eco, setEco] = useState<{ de: number | null; paso: Paso } | null>(null);
  const viva = useUltimo({ capa, conCapa });
  const cola = useRef(Promise.resolve());
  const cuantos = capa?.tipo === 'malla' ? capa.params!.columnas! * capa.params!.filas! : 0;
  const cuales = elegidos.de === n ? elegidos.cuales.filter((i) => i < cuantos) : [];
  const setCuales = (nuevos: readonly number[]) => setElegidos({ de: n, cuales: nuevos });

  const cerca = (): readonly [number, number] => {
    const { ancho = 0, alto = 0 } = caja.current ? cajaEnMesa(caja.current) : {};
    return [ACIERTO / Math.max(ancho, ACIERTO), ACIERTO / Math.max(alto, ACIERTO)];
  };
  /** Pide una orden; las del mismo gesto se deshacen de una vez. */
  const pedir = (g: GestoDeForma, orden: OrdenDeForma) => {
    const yaVa = g.pide !== undefined;
    const pide = { cerca: cerca(), ...orden };
    g.pide = pide;
    const paso = g.de ?? viva.current.capa;
    const como = paso && conEco(paso, pide);
    setEco(como ? { de: n, paso: como } : null);
    if (yaVa) return;
    cola.current = cola.current.then(async () => {
      const { pide: ultima } = g;
      g.pide = undefined;
      const { capa: antes, conCapa: cambiar } = viva.current;
      if (!antes) return;
      const de = (g.de ??= antes);
      if (antes.tipo !== de.tipo) return;
      try {
        const sale = await deformarEnNucleo(de, ultima!);
        const con = (p: Paso): Paso => {
          if (p.tipo !== de.tipo) return p;
          const { puntos: _, ...q } = p;
          return { ...q, params: sale.params!, ...(sale.puntos ? { puntos: sale.puntos } : {}) };
        };
        // Lo que no se podía hacer no deja nada que deshacer.
        if (igual(con(antes), antes)) return;
        cambiar(con, g.clave);
        // Lo que se pida antes de que se vuelva a pintar sale de aquí.
        if (viva.current.capa === antes) viva.current = { capa: con(antes), conCapa: cambiar };
      } catch {
        alFallar();
      } finally {
        if (!g.pide) setEco(null);
      }
    });
  };
  const gesto = (): GestoDeForma => ({ clave: `forma${(gestos += 1)}` });
  return {
    /** Los nudos elegidos de una malla. */
    cuales,
    setCuales,
    /** Se mueve la rejilla, y la foto se queda como se ve. */
    fuente,
    setFuente,
    ver,
    setVer,
    iman,
    setIman,
    /** La capa como se dibuja encima de la foto. */
    seVe: eco && eco.de === n && eco.paso.tipo === capa?.tipo ? eco.paso : capa,
    gesto,
    pedir,
    /** Una orden suelta: un botón o una tecla. */
    ordenar: (orden: OrdenDeForma, clave?: string) => {
      pedir({ clave: clave ?? gesto().clave }, orden);
    },
  };
}
export type FormaViva = ReturnType<typeof useForma>;
