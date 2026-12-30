/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Cambiar un pincel: lo que hace cada mando de su editor. Lo mismo que
 * `apps/nucleo/photos/puntas/editar.go`, con los mismos casos (`testdata/editar.json`). `cual` es en
 * qué punta: 0 la principal, y desde el 1, las que lleva dentro.
 */
import { redondeado } from './pincelada.js';
import {
  MAX_DIBUJOS,
  MAX_OTRAS,
  SI_FALTA_EN_PUNTA,
  deLaPunta,
  type Cambia,
  type Dibujo,
  type Punta,
  type Variacion,
} from './pintura.js';
import type { Mezcla } from './receta.js';

/** Cada cuánto se posa la primera forma que se le da: sin huecos no se vería cuál es. */
const SEPARADAS = 0.2;

/** Esa del pincel. */
export const laPunta = (p: Punta, cual: number): Punta => p.otras?.[cual - 1] ?? p;

/** El pincel con esa punta cambiada. */
const conLa = (p: Punta, cual: number, hacer: (q: Punta) => Punta): Punta =>
  p.otras?.[cual - 1]
    ? { ...p, otras: p.otras.with(cual - 1, hacer(p.otras[cual - 1]!)) }
    : hacer(p);

/** Sin las listas que se han quedado vacías. */
function limpia({ dibujos, varia, mojado, otras, ...q }: Punta): Punta {
  return {
    ...q,
    ...(dibujos?.length ? { dibujos } : {}),
    ...(varia?.length ? { varia } : {}),
    ...(mojado?.length ? { mojado } : {}),
    ...(otras?.length ? { otras } : {}),
  };
}

function ponerle({ params: antes, ...q }: Punta, nuevos: Readonly<Record<string, number>>): Punta {
  const params = Object.fromEntries(
    Object.entries({ ...antes, ...nuevos })
      .map(([n, v]) => [n, redondeado(v)] as const)
      // Una de dentro que no la diga coge la dureza del pincel: la suya se queda aunque sea cero.
      .filter(([n, v]) => n === 'dureza' || v !== (SI_FALTA_EN_PUNTA[n] ?? 0)),
  );
  return Object.keys(params).length > 0 ? { params, ...q } : q;
}

/** Le pone esos números. Sin borde mojado, tampoco hay curva que lo diga. */
export const conParams = (
  p: Punta,
  cual: number,
  nuevos: Readonly<Record<string, number>>,
): Punta =>
  conLa(p, cual, ({ mojado = [], ...q }) =>
    ponerle(limpia({ ...q, mojado: nuevos.mojado === 0 ? [] : mojado }), nuevos),
  );

/** Cambia de qué depende algo de la punta; sin nada, no varía. */
export const conVariacion = (
  p: Punta,
  cual: number,
  que: Cambia,
  v: Omit<Variacion, 'que'> | null,
): Punta =>
  conLa(p, cual, (q) => {
    const varia = q.varia ?? [];
    const i = varia.findIndex((x) => x.que === que);
    if (!v) return limpia({ ...q, varia: varia.filter((x) => x.que !== que) });
    const nueva = { que, ...v };
    return { ...q, varia: i < 0 ? [...varia, nueva] : varia.with(i, nueva) };
  });

/** Le pone esa curva al borde mojado. */
export const conMojado = (p: Punta, cual: number, mojado: readonly number[]): Punta =>
  conLa(p, cual, (q) => ponerle({ ...q, mojado }, { mojado: 0 }));

/** Cómo cae una de las de dentro sobre la principal. */
export const conMezcla = (p: Punta, cual: number, mezcla: Mezcla | undefined): Punta =>
  cual < 1
    ? p
    : conLa(p, cual, ({ mezcla: _, ...q }) => (mezcla === undefined ? q : { ...q, mezcla }));

/** Le mete otra punta dentro, si cabe. */
export const conOtraPunta = (p: Punta): Punta =>
  (p.otras?.length ?? 0) >= MAX_OTRAS
    ? p
    : { ...p, otras: [...(p.otras ?? []), { params: { escala: 0.5 } }] };

/** Le quita una de las de dentro. */
export const sinOtraPunta = (p: Punta, cual: number): Punta =>
  cual < 1 ? p : limpia({ ...p, otras: (p.otras ?? []).filter((_, i) => i !== cual - 1) });

/** Le da otra forma, de las que hay hechas. */
export const conSerie = (p: Punta, cual: number, serie: string): Punta =>
  conLa(p, cual, (q) => {
    const antes: readonly Dibujo[] = q.dibujos ?? [];
    if (antes.length >= MAX_DIBUJOS) return q;
    const con = { ...q, dibujos: [...antes, { serie }] };
    return antes.length === 0 && deLaPunta(q, 'separa') === 0
      ? ponerle(con, { separa: SEPARADAS })
      : con;
  });

/** Le quita una de sus formas. */
export const sinDibujo = (p: Punta, cual: number, i: number): Punta =>
  conLa(p, cual, (q) => limpia({ ...q, dibujos: (q.dibujos ?? []).filter((_, n) => n !== i) }));

/** Lo pone a pintar en uno de los papeles que hay hechos; sin él, en ninguno. */
export const sobrePapel = (p: Punta, cual: number, serie: string): Punta =>
  conLa(p, cual, ({ textura: _, ...q }) => {
    if (!serie) return ponerle(q, { texmodo: 0, texescala: 1, texinvertida: 0 });
    const con = { ...q, textura: { serie } };
    return deLaPunta(q, 'texmodo') === 0 ? ponerle(con, { texmodo: 2 }) : con;
  });
