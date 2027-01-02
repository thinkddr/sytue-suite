/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La foto retocada, con su geometría. Un cambio de tamaño lo hace bien el núcleo: mientras contesta
 * se ve el del navegador, que mide lo mismo.
 */
import { useEffect, useMemo, useState } from 'preact/hooks';
import { conGeometria, type Fuente } from '../editor/geometria.js';
import { encuadrada, geometriaDeGo } from '../editor/motor.js';
import { deUnaEnUna } from '../editor/nucleo.js';
import { soloGeometria, type Receta } from '../editor/receta.js';

export function useEncuadrada(
  foto: Fuente | null,
  receta: Receta,
  /** Lo más que ocupa en la pantalla: agrandada diez veces no hace falta entera. */
  lado: number,
  /** Se está tocando algo que la rehace en cada fotograma: con la del navegador basta. */
  deprisa: boolean,
  alFallar: { readonly current: () => void },
): { fuente: Fuente | null; tarda: boolean } {
  const clave = JSON.stringify(soloGeometria(receta).pasos);
  const aqui = useMemo(
    () => foto && conGeometria(foto, receta, lado),
    // eslint-disable-next-line react-hooks/exhaustive-deps -- la clave resume lo que mira
    [foto, clave, lado],
  );
  const pide = !!aqui && !deprisa && geometriaDeGo(receta);
  const [suya, setSuya] = useState<{ de: Fuente; fuente: Fuente } | null>(null);
  const [enCola] = useState(deUnaEnUna);
  useEffect(() => {
    if (!foto || !aqui || !pide) return;
    let vivo = true;
    enCola(async () => {
      if (!vivo) return;
      const fuente = await encuadrada(foto, receta, lado).catch(() => null);
      if (!vivo) return;
      setSuya({ de: aqui, fuente: fuente ?? aqui });
      if (!fuente) alFallar.current();
    });
    return () => {
      vivo = false;
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps -- `aqui` cambia con todo lo que mira
  }, [aqui, pide, enCola]);
  const lista = suya && suya.de === aqui ? suya.fuente : null;
  return { fuente: lista ?? aqui, tarda: pide && !lista };
}
