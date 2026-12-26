/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los dibujos de un documento según se van viendo sus páginas. Se pide un lote cada vez y, al
 * llegar, lo que se vea entonces: pasar deprisa por cien páginas no pide las cien.
 */
import { useUltimo } from '@sytue/ui';
import { useCallback, useEffect, useRef, useState } from 'preact/hooks';
import { escalaQueFalta } from './mapa';

/** Cuántas se dibujan de una vez, como en el servicio. */
const LOTE = 4;
/** Los dibujos de más lejos se olvidan: los de un escaneo son megas. */
const CERCA = 24;

export interface PaginaQueSeVe {
  numero: number;
  /** Píxeles de la pantalla por punto. */
  zoom: number;
}

/** Lo siguiente que hay que pedir, «3,4@1»: lo que falta y, si no, lo que se ve borroso. */
function loQueFalta(
  seVen: readonly PaginaQueSeVe[],
  svgs: Readonly<Record<number, string>>,
  yaPedidas: ReadonlySet<string>,
): string {
  const faltan = seVen.filter(({ numero }) => svgs[numero] === undefined).slice(0, LOTE);
  if (faltan.length > 0) return `${faltan.map((p) => p.numero).join(',')}@1`;
  for (const { numero, zoom } of seVen) {
    const pide = `${numero}@${escalaQueFalta(svgs[numero] ?? '', zoom, 1)}`;
    if (!pide.endsWith('@0') && !yaPedidas.has(pide)) return pide;
  }
  return '';
}

/** `''` es que esa página no se ha podido dibujar. */
export function useDibujosAlVer(
  dibujar: (paginas: string, escala: number) => Promise<{ paginas: Record<string, string> }>,
  seVen: readonly PaginaQueSeVe[],
): { svgs: Record<number, string>; reintentar: (numero: number) => void } {
  const [svgs, setSvgs] = useState<Record<number, string>>({});
  const enCamino = useRef(false);
  const yaPedidas = useRef(new Set<string>());
  const pedir = useUltimo(dibujar);
  const vivo = useRef(true);
  useEffect(() => {
    vivo.current = true;
    return () => {
      vivo.current = false;
    };
  }, []);

  useEffect(() => {
    if (enCamino.current) return;
    const pide = loQueFalta(seVen, svgs, yaPedidas.current);
    if (pide === '') return;
    const [paginas, escala] = pide.split('@') as [string, string];
    const alrededor = seVen[0]!.numero;
    enCamino.current = true;
    const cuales = paginas.split(',');
    if (escala !== '1') yaPedidas.current.add(pide);
    // La que se olvidó y vuelve necesita otra vez su detalle.
    else
      for (const x of yaPedidas.current)
        if (cuales.includes(x.split('@')[0]!)) yaPedidas.current.delete(x);
    void pedir
      .current(paginas, Number(escala))
      .then(
        (r) => r.paginas,
        (): Record<string, string> => ({}),
      )
      .then((nuevas) => {
        enCamino.current = false;
        if (!vivo.current) return;
        setSvgs((hay) => {
          const cerca = Object.entries(hay).filter(
            ([n]) => Math.abs(Number(n) - alrededor) <= CERCA,
          );
          // Si el detalle no llega, se queda lo que ya se ve.
          const llegan = cuales.map((n) => [n, nuevas[n] ?? hay[Number(n)] ?? '']);
          return Object.fromEntries([...cerca, ...llegan]) as Record<number, string>;
        });
      });
  }, [seVen, svgs, pedir]);

  const reintentar = useCallback(
    (numero: number) => setSvgs(({ [numero]: _, ...resto }) => resto),
    [],
  );
  return { svgs, reintentar };
}
