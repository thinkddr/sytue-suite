/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El índice como árbol: qué cuelga de qué, qué se ve y qué pasa al mover, sangrar o quitar un
 * marcador. Viaja plano, con el nivel de cada uno. Lo mismo, en `indicearbol.go`; las dos
 * pasan los casos de `apps/fyne/apps/certipdf/testdata/visor.json`.
 */
import type { Marcador } from './api';

/** Los que admite el motor (`maxNivelDeMarcador`). */
export const NIVELES = 32;

type Rama = Pick<Marcador, 'nivel' | 'abierto'>;

/** El primero, tras el `i`, que ya no cuelga de él. */
export function finDeRama(ms: readonly Rama[], i: number): number {
  let j = i + 1;
  while (j < ms.length && ms[j]!.nivel > ms[i]!.nivel) j++;
  return j;
}

/** Los que se ven, sin lo que cuelga de los plegados. */
export function losQueSeVen(ms: readonly Rama[], abierto: (i: number) => boolean): number[] {
  const seVen: number[] = [];
  for (let i = 0; i < ms.length; i = abierto(i) ? i + 1 : finDeRama(ms, i)) seVen.push(i);
  return seVen;
}

/** El de lo que se está viendo: el primero de esa página o, si no hay, el último de antes. */
export function marcadorDeLaPagina(
  ms: readonly Pick<Marcador, 'pagina'>[],
  pagina: number,
): number {
  let mejor = -1;
  let suya = -1;
  for (const [i, m] of ms.entries()) {
    if (m.pagina < 0 || m.pagina > pagina || m.pagina < suya) continue;
    if (m.pagina === suya && suya === pagina) continue;
    [mejor, suya] = [i, m.pagina];
  }
  return mejor;
}

/** Los de encima, desplegados: lo que se acaba de tocar tiene que verse. */
function aLaVista<T extends Rama>(ms: T[], i: number): T[] {
  let nivel = ms[i]!.nivel;
  for (let j = i - 1; j >= 0; j--) {
    if (ms[j]!.nivel >= nivel) continue;
    nivel = ms[j]!.nivel;
    ms[j] = { ...ms[j]!, abierto: true };
  }
  return ms;
}

/** Por delante del de antes de su nivel, o por detrás del siguiente, cada uno con lo suyo. */
export function moverMarcador<T extends Rama>(
  ms: readonly T[],
  i: number,
  hacia: -1 | 1,
): { marcadores: T[]; i: number } | null {
  const fin = finDeRama(ms, i);
  const cambiar = (a: number, b: number, c: number) => [
    ...ms.slice(0, a),
    ...ms.slice(b, c),
    ...ms.slice(a, b),
    ...ms.slice(c),
  ];
  if (hacia > 0) {
    if (ms[fin]?.nivel !== ms[i]!.nivel) return null;
    const c = finDeRama(ms, fin);
    return { marcadores: cambiar(i, fin, c), i: i + c - fin };
  }
  let a = i - 1;
  while (a >= 0 && ms[a]!.nivel > ms[i]!.nivel) a--;
  if (ms[a]?.nivel !== ms[i]!.nivel) return null;
  return { marcadores: cambiar(a, i, fin), i: a };
}

/** Un nivel más, colgado del de antes, o uno menos: con lo que cuelga de él. */
export function sangrarMarcador<T extends Rama>(
  ms: readonly T[],
  i: number,
  cuanto: -1 | 1,
): T[] | null {
  const { nivel } = ms[i]!;
  const fin = finDeRama(ms, i);
  if (cuanto < 0 ? nivel === 0 : i === 0 || ms[i - 1]!.nivel < nivel) return null;
  if (ms.slice(i, fin).some((m) => m.nivel + cuanto >= NIVELES)) return null;
  const quedan = ms.map((m, j) => (j >= i && j < fin ? { ...m, nivel: m.nivel + cuanto } : m));
  // Al salir, los que le seguían en su nivel pasan a colgar de él.
  if (finDeRama(quedan, i) > fin) quedan[i] = { ...quedan[i]!, abierto: true };
  return aLaVista(quedan, i);
}

/** Dónde se suelta un marcador en la fila de otro. */
export type ParteDeFila = 'antes' | 'dentro' | 'detras';

/**
 * Con lo que cuelga de él, delante de ese otro, detrás o, el último, dentro. Detrás de uno desplegado
 * es el primero de los suyos, y detrás del último de una rama se queda en ella o sale, según el
 * `nivel` que se pida. Null si ese es suyo o no cabe tan hondo.
 */
export function soltarMarcador<T extends Rama>(
  ms: readonly T[],
  i: number,
  en: number,
  parte: ParteDeFila,
  nivel: number,
): { marcadores: T[]; i: number } | null {
  const fin = finDeRama(ms, i);
  if (en >= i && en < fin) return null;
  const quedan = [...ms.slice(0, i), ...ms.slice(fin)];
  const j = en < i ? en : en - (fin - i);
  const suyo = quedan[j]!;
  const tras = finDeRama(quedan, j);
  let [va, cae] = [j, suyo.nivel];
  if (parte === 'dentro') [va, cae] = [tras, suyo.nivel + 1];
  else if (parte === 'detras')
    [va, cae] =
      suyo.abierto && tras > j + 1
        ? [j + 1, quedan[j + 1]!.nivel]
        : [tras, Math.min(Math.max(nivel, quedan[tras]?.nivel ?? 0), suyo.nivel)];
  const cuanto = cae - ms[i]!.nivel;
  const rama = ms.slice(i, fin).map((m) => ({ ...m, nivel: m.nivel + cuanto }));
  if (rama.some((m) => m.nivel >= NIVELES)) return null;
  quedan.splice(va, 0, ...rama);
  return { marcadores: aLaVista(quedan, va), i: va };
}

/** Plegado se va con lo que cuelga de él, que no se ve; desplegado, los suyos suben uno. */
export function quitarMarcador<T extends Rama>(ms: readonly T[], i: number): T[] {
  const fin = finDeRama(ms, i);
  const suyos = ms[i]!.abierto ? ms.slice(i + 1, fin) : [];
  return [...ms.slice(0, i), ...suyos.map((m) => ({ ...m, nivel: m.nivel - 1 })), ...ms.slice(fin)];
}

/** En su sitio por la página: detrás del último que va a ella o a una de antes. */
export function anadirMarcador<T extends Marcador>(
  ms: readonly T[],
  nuevo: T,
): { marcadores: T[]; i: number } {
  let antes = -1;
  for (const [i, m] of ms.entries())
    if (m.pagina <= nuevo.pagina && m.pagina >= (ms[antes]?.pagina ?? 0)) antes = i;
  const i = antes + 1;
  // Los que cuelgan del de antes siguen colgando de él.
  const nivel = antes < 0 ? 0 : Math.max(ms[antes]!.nivel, ms[i]?.nivel ?? 0);
  const quedan = [...ms.slice(0, i), { ...nuevo, nivel }, ...ms.slice(i)];
  return { marcadores: aLaVista(quedan, i), i };
}
