/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import { useEffect, useState } from 'preact/hooks';
import { useUltimo } from '@sytue/ui';
import type { Fuente } from '../editor/geometria.js';
import { piezaDe, type Pieza } from '../editor/marcoDeImagen.js';
import { coberturaDe } from '../editor/motor.js';
import { recetaVacia, type Mascara, type Paso } from '../editor/receta.js';

/** Con este lado se busca dónde empieza y dónde acaba: un píxel es media milésima de la foto. */
const LADO = 1024;

/** Lo que ocupa en la foto lo que lleva una copia; mientras se mira, `null`. */
export function usePieza(foto: Fuente | null, capa: Paso | null): Pieza | null {
  const mascara = capa?.tipo === 'copia' ? capa.mascara : undefined;
  const [suya, setSuya] = useState<{ de: Mascara; pieza: Pieza | null } | null>(null);
  const ultima = useUltimo(foto);
  const hay = foto !== null;
  useEffect(() => {
    const f = ultima.current;
    if (!mascara || !f) return;
    let vivo = true;
    const [w, h] = f.origen;
    // Sin capas ni recorte: es donde estaba en la foto de partida.
    coberturaDe(f, recetaVacia(), mascara, LADO).then(
      (coge) => vivo && setSuya({ de: mascara, pieza: piezaDe(coge, w, h) }),
      () => vivo && setSuya({ de: mascara, pieza: null }),
    );
    return () => {
      vivo = false;
    };
  }, [mascara, hay, ultima]);
  if (!mascara || suya?.de !== mascara) return null;
  // La que no coge nada, o no se sabe, se maneja por la foto entera.
  const [w, h] = foto?.origen ?? [1, 1];
  return suya.pieza ?? { cx: w / 2, cy: h / 2, w, h };
}
