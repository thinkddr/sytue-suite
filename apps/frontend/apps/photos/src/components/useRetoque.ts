/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que comparten las herramientas de retocar: con qué opciones trabajan, de dónde copian y el
 * paso que sale de un trazo. Cómo llega el trazo es cosa de `useHerramientas`.
 */
import { useState } from 'preact/hooks';
import {
  DE_PARTIDA,
  deDondeSale,
  desdeDonde,
  paramsDeCopiar,
  type Copiando,
  type OpcionesDeRetoque,
} from '../editor/catalogo-retoque.js';
import { origenesPara, redondeado, type Punto } from '../editor/pincelada.js';
import type { Plano } from '../editor/plano.js';
import type { Paso, Trazo } from '../editor/receta.js';
import type { Transformacion } from '../editor/transformacion.js';

export function useRetoque({ foto, radio }: { foto: () => Plano | null; radio: number }) {
  const [op, setOp] = useState<OpcionesDeRetoque>(DE_PARTIDA);
  /** De dónde se copia, en fracciones de la foto de partida. */
  const [origen, setOrigen] = useState<Punto | null>(null);
  const [copiando, setCopiando] = useState<Copiando | null>(null);
  const olvidar = () => {
    setOrigen(null);
    setCopiando(null);
  };

  /** De dónde copiar para tapar un trazo, elegido por lo que se parece lo de alrededor. */
  const origenDe = (nuevo: Trazo): Punto => {
    const base = foto();
    // Sin sitio alrededor (un trazo de lado a lado), de lo que haya al lado.
    return (base && origenesPara(base, nuevo)[0]) ?? [redondeado(radio * 2.5), 0];
  };

  return {
    op,
    con: (nuevas: Partial<OpcionesDeRetoque>) => {
      setOp((x) => ({ ...x, ...nuevas }));
      // Copiar girado o a otro tamaño empieza otra vez alrededor de donde se vaya a pintar.
      if ('giro' in nuevas || 'escala' in nuevas) setCopiando(null);
    },
    origen,
    copiando,
    olvidar,
    ponerOrigen: (p: Punto) => {
      setOrigen(p);
      setCopiando(null);
    },
    /** Lo que copia un trazo que empieza ahí. Alineado, sigue como el anterior. */
    empezar: ([x, y]: Punto): Copiando => {
      if (copiando && op.alineado) return copiando;
      const nuevo = desdeDonde(origen!, [x, y]);
      setCopiando(nuevo);
      return nuevo;
    },
    /** De dónde sale lo que se pinta en `p`. */
    sitioDe: (p: Punto, de: Copiando, { ow, oh }: Transformacion): Punto =>
      deDondeSale(op, p, de, [ow, oh]),
    /** Un trazo de clonar o de corregir; sin decir de dónde, de lo que más se parezca. */
    copia: (tipo: 'clonar' | 'corregir', nuevo: Trazo, de: Copiando | null): Paso => {
      const [dx, dy] = de?.desfase ?? origenDe(nuevo);
      return {
        tipo,
        params: { dx, dy, ...paramsDeCopiar(op, tipo, de?.pivote ?? null) },
        mascara: { tipo: 'pincel', trazos: [nuevo] },
      };
    },
  };
}
export type RetoqueVivo = ReturnType<typeof useRetoque>;
