/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * De cerca, la foto se ve con sus píxeles: al ampliar, la copia con la que se edita da paso a una más
 * grande, y si hace falta, a la foto entera. Al volver a verla entera, vuelve la copia, que se repinta
 * antes.
 */
import { useEffect, useMemo, useRef, useState } from 'preact/hooks';
import { useUltimo } from '@sytue/ui';

/** El lado de la mayor de las copias que guarda el servicio. */
export const LADO_GRANDE = 3200;
/** Lo que se puede estirar la que hay sin que se note. */
const ESTIRA = 1.15;
/** Lo más que se edita entero, en píxeles y en su lado. */
const MAX_ENTERA = 40_000_000;
const LADO_ENTERA = 8192;
/** Mientras se amplía no se pide nada. */
const REPOSO = 400;

/** El lado que tiene que tener la copia para enseñar `pide` píxeles de su lado largo. */
export function ladoPara(
  pide: number,
  copia: number,
  [w, h]: readonly [number, number],
  conLaEntera: boolean,
): number {
  const real = Math.max(w, h);
  const cabe = conLaEntera && w * h <= MAX_ENTERA && real <= LADO_ENTERA;
  const tope = cabe ? real : Math.min(real, LADO_GRANDE);
  const basta = (lado: number) => pide <= lado * ESTIRA || lado >= tope;
  return basta(copia) ? copia : basta(LADO_GRANDE) ? Math.min(real, LADO_GRANDE) : tope;
}

/** En un teléfono ni se nota ni cabe. */
const conRaton = (): boolean => window.matchMedia?.('(pointer: fine)').matches ?? false;
const conMemoria = (): boolean =>
  ((navigator as { deviceMemory?: number }).deviceMemory ?? LO_QUE_BASTA) >= LO_QUE_BASTA;
const LO_QUE_BASTA = 8;

interface Copia {
  /** La copia de partida de la que es más detalle. */
  de: ImageBitmap;
  bitmap: ImageBitmap;
  lado: number;
}

export function useDetalle(
  bitmap: ImageBitmap | null,
  /** Hasta dónde se reduce la de partida, si ella ya es la entera. */
  lado: number | undefined,
  real: readonly [number, number] | null,
  /** Trae una de ese lado; sin ella, la de partida es la que hay. */
  traer: ((lado: number) => Promise<ImageBitmap>) | undefined,
) {
  const [suya, setSuya] = useState<Copia | null>(null);
  const espera = useRef<ReturnType<typeof setTimeout>>(undefined);
  const buscando = useRef<{ de: ImageBitmap; lado: number } | null>(null);
  const deBase = bitmap && Math.min(lado ?? Infinity, Math.max(bitmap.width, bitmap.height));
  const vale = suya && suya.de === bitmap ? suya : null;
  const ultimo = useUltimo({ bitmap, real, traer, deBase, lado: vale?.lado ?? deBase ?? 0 });

  const pedir = async (pide: number) => {
    const { bitmap: de, real: mide, traer: trae, deBase: base, lado: hay } = ultimo.current;
    if (!de || !mide || !base || !conRaton()) return;
    if (pide <= base) {
      buscando.current = null;
      setSuya(null);
      return;
    }
    const quiere = ladoPara(pide, base, mide, conMemoria());
    if (quiere <= hay || (buscando.current?.de === de && buscando.current.lado >= quiere)) return;
    if (!trae) {
      if (Math.max(de.width, de.height) > base) setSuya({ de, bitmap: de, lado: quiere });
      return;
    }
    const esta = { de, lado: quiere };
    buscando.current = esta;
    // Si no llega se sigue con la que hay.
    const llega = await trae(quiere).catch(() => null);
    if (buscando.current !== esta || !llega) {
      llega?.close();
      return;
    }
    setSuya({ de, bitmap: llega, lado: quiere });
  };

  const propia = suya && suya.bitmap !== suya.de ? suya.bitmap : null;
  useEffect(() => () => propia?.close(), [propia]);
  useEffect(
    () => () => {
      clearTimeout(espera.current);
      buscando.current = null;
    },
    [],
  );
  const mirar = useMemo(
    () => (alPixel: number) => {
      clearTimeout(espera.current);
      espera.current = setTimeout(() => {
        const { real: mide } = ultimo.current;
        if (mide) void pedir(alPixel * (window.devicePixelRatio || 1) * Math.max(...mide));
      }, REPOSO);
    },
    // eslint-disable-next-line react-hooks/exhaustive-deps -- todo lo que mira está en `ultimo`
    [],
  );
  return {
    bitmap: vale?.bitmap ?? bitmap,
    lado: vale ? vale.lado : lado,
    /** Cuánto ocupa ahora en la pantalla cada píxel de la foto. */
    mirar,
  };
}
