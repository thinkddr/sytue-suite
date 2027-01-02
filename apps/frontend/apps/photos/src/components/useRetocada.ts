/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La foto con su retoque, sin geometría. El de siempre lo da esta página al momento; lo que solo
 * sabe el núcleo de Go se le pide, y mientras contesta se ve lo de antes.
 */
import { useEffect, useMemo, useRef, useState } from 'preact/hooks';
import { retoqueSoloGo } from '../editor/alcance.js';
import { crudaDe, retocadaAqui, type Fuente } from '../editor/geometria.js';
import { retocada } from '../editor/motor.js';
import { deUnaEnUna } from '../editor/nucleo.js';
import { soloRetoque, type Receta } from '../editor/receta.js';

interface Hecha {
  /** La copia de partida de la foto. */
  de: ImageBitmap;
  foto: Fuente;
}

export function useRetocada(
  bitmap: ImageBitmap | null,
  lado: number | undefined,
  receta: Receta,
  /** El núcleo no llega: lo que se ve no lleva lo que solo sabe él. */
  alFallar: { readonly current: () => void },
  /** Lo que mide la foto de verdad, de la que esta puede ser una copia. */
  real?: readonly [number, number] | null,
  /** La copia de partida, si `bitmap` es la misma foto con más detalle. */
  partida = bitmap,
): { cruda: Fuente | null; foto: Fuente | null; tarda: boolean } {
  const clave = JSON.stringify(soloRetoque(receta).pasos);
  const deGo = retoqueSoloGo(receta);
  const cruda = useMemo(
    () => bitmap && crudaDe(bitmap, lado, real ?? undefined),
    [bitmap, lado, real],
  );
  const aqui = useMemo(
    () => (cruda && !deGo ? retocadaAqui(cruda, receta) : null),
    // eslint-disable-next-line react-hooks/exhaustive-deps -- la clave resume lo que mira
    [cruda, clave, deGo],
  );
  const pedido = cruda && deGo ? cruda : null;
  const [suya, setSuya] = useState<(Hecha & { clave: string; pedido: Fuente }) | null>(null);
  const antes = useRef<Hecha | null>(null);
  if (partida && aqui) antes.current = { de: partida, foto: aqui };
  else if (suya && suya.de === partida) antes.current = suya;

  const [enCola] = useState(deUnaEnUna);
  /** Cambia con la foto y al volver a lo que se pinta aquí: lo pedido antes ya no vale. */
  const epoca = useRef(0);
  useEffect(() => {
    setSuya(null);
    return () => {
      epoca.current += 1;
    };
  }, [bitmap, deGo]);
  useEffect(() => {
    if (!partida || !pedido) return;
    const esta = epoca.current;
    enCola(async () => {
      if (esta !== epoca.current) return;
      const foto = await retocada(pedido, receta).catch(() => null);
      if (esta !== epoca.current) return;
      setSuya({ de: partida, foto: foto ?? retocadaAqui(pedido, receta), clave, pedido });
      if (!foto) alFallar.current();
    });
    // eslint-disable-next-line react-hooks/exhaustive-deps -- la clave resume lo que mira
  }, [bitmap, pedido, clave, enCola]);

  const alMomento = useMemo(
    () => (pedido && antes.current?.de !== partida ? retocadaAqui(pedido, receta) : null),
    // eslint-disable-next-line react-hooks/exhaustive-deps -- solo hasta la primera que llegue
    [pedido],
  );
  return {
    cruda,
    foto: aqui ?? (antes.current?.de === partida ? antes.current.foto : alMomento),
    tarda: !!pedido && (suya?.clave !== clave || suya.pedido !== pedido),
  };
}
