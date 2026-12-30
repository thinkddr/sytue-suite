/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La caja de una forma compuesta va alrededor de lo que se ve de ella. Cuando cambia algo de lo que lleva
 * dentro la mide el núcleo, y se le pone sin que sea otro cambio que deshacer. En las apps nativas se mide en el
 * momento (`trazado.Cenyidas`).
 */
import { useEffect, useRef, useState } from 'preact/hooks';
import { useUltimo } from '@sytue/ui';
import { conCajas, porCenyir } from '../editor/nudos.js';
import { cenyirEnNucleo, deUnaEnUna } from '../editor/nucleo.js';
import type { Punto } from '../editor/pincelada.js';
import type { HistorialVivo } from './useHistorial.js';

export function useCenyidas(
  { receta, hoja, corregir }: HistorialVivo,
  mide: Punto,
  alFallar: () => void,
): void {
  hoja.current = mide;
  const [enCola] = useState(deUnaEnUna);
  /** La última con todas las cajas en su sitio, y la de ahora. */
  const hecha = useRef(receta);
  const viva = useUltimo({ receta, alFallar });
  useEffect(() => {
    if (porCenyir(hecha.current.pasos, receta.pasos).length === 0) {
      hecha.current = receta;
      return;
    }
    enCola(async () => {
      // Si ya hay otra, le toca a ella, con lo que esta dejase por hacer.
      const esLaDeAhora = () => viva.current.receta === receta;
      if (!esLaDeAhora()) return;
      try {
        const suyas = porCenyir(hecha.current.pasos, receta.pasos);
        const salen = await cenyirEnNucleo(suyas, hoja.current);
        if (!esLaDeAhora()) return;
        const pasos = conCajas(receta.pasos, suyas, salen);
        hecha.current = receta;
        if (pasos !== receta.pasos) corregir(receta, { ...receta, pasos });
      } catch {
        viva.current.alFallar();
      }
    });
  }, [receta, corregir, hoja, enCola, viva]);
}
