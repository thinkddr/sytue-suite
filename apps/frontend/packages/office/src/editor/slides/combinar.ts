/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * «Combinar formas» en una diapositiva: unir, combinar, fragmentar, intersecar y restar. La geometría es
 * de `@sytue/escena`; aquí, qué cajas entran y cómo queda la que sale. Espejo:
 * `apps/fyne/diapos/combinar.go`. Pruebas: test/slides-combinar.test.ts.
 */
import {
  combinar,
  conPuntos,
  contornoDe,
  esFormaLibre,
  formaDeTrazado,
  soloLineas,
  type Combinacion,
} from '@sytue/escena';
import type { SlideBox } from '../types';
import { normalizeAnimOrders } from './anim';
import { grosorDe, grosorDeSerie, margenDeTrazo } from './estilo';
import { giroDe } from './girar';

const ANCHO = 960;

/** Las que tienen algo que rellenar: una línea o unas llaves no se combinan. */
export const seCombina = (b: SlideBox): boolean =>
  b.kind === 'shape' && b.shape !== 'line' && b.shape !== 'arrow' && !soloLineas(b.shape ?? 'rect');

const margenDe = (b: SlideBox): number =>
  margenDeTrazo(grosorDe(b.strokeWidth, grosorDeSerie(b.shape)));

/** El borde de una forma en px del escenario, volteado y girado como se ve. */
function bordeDe(b: SlideBox, sh: number): string {
  const [w, h] = [(b.w / 100) * ANCHO, (b.h / 100) * sh];
  const [cx, cy] = [(b.x / 100) * ANCHO + w / 2, (b.y / 100) * sh + h / 2];
  const g = (giroDe(b) * Math.PI) / 180;
  const [sen, cos] = [Math.sin(g), Math.cos(g)];
  const a2 = (n: number): number => Math.round(n * 100) / 100 || 0;
  return conPuntos(contornoDe(b.shape ?? 'rect', w, h, margenDe(b)), (px, py) => {
    const x = (px - w / 2) * (b.flipH === true ? -1 : 1);
    const y = (py - h / 2) * (b.flipV === true ? -1 : 1);
    return `${a2(cx + x * cos - y * sen)} ${a2(cy + x * sen + y * cos)}`;
  });
}

const r3 = (n: number): number => Math.round(n * 1000) / 1000;

/** Lo que queda: todas las cajas y los id de las que salen; el primero es el de la forma que manda. */
export interface Combinadas {
  boxes: SlideBox[];
  ids: string[];
}

/**
 * Combina las formas de `ids`. La primera es la que se eligió antes: de ella se resta, y lo que sale se
 * queda con su aspecto, su texto y su sitio en los conectores. Al fragmentar, los demás trozos son formas
 * nuevas sin texto. Quedan donde estaba la más alta. Null sin dos formas o si no queda nada. Pura: los id
 * nuevos los da `nuevoId`.
 */
export function combinarCajas(
  boxes: SlideBox[],
  ids: readonly string[],
  op: Combinacion,
  sh: number,
  nuevoId: () => string,
): Combinadas | null {
  const formas = [...new Set(ids)].flatMap(
    (id) => boxes.find((b) => b.id === id && seCombina(b)) ?? [],
  );
  const primera = formas[0];
  if (!primera || formas.length < 2) return null;
  const bordes = formas.map((b) => bordeDe(b, sh));
  const salen = combinar(op, bordes).map((d) => formaDeTrazado(d, margenDe(primera)));
  if (salen.length === 0 || !salen.every((s) => esFormaLibre(s.forma))) return null;
  const fuera = new Set(formas.map((b) => b.id));
  const { rot: _r, flipH: _h, flipV: _v, groupId, ...queda } = primera;
  const { anims: _s, anim: _a, action: _c, link: _l, alt: _t, ...suelta } = queda;
  // Un grupo de una sola caja no es un grupo.
  const sigue = groupId && boxes.some((b) => b.groupId === groupId && !fuera.has(b.id));
  const nuevas = salen.map((s, i): SlideBox => ({
    ...(i === 0 ? queda : { ...suelta, id: nuevoId(), html: '' }),
    ...(sigue ? { groupId } : {}),
    shape: s.forma,
    x: r3((s.x / ANCHO) * 100),
    y: r3((s.y / sh) * 100),
    w: r3((s.w / ANCHO) * 100),
    h: r3((s.h / sh) * 100),
  }));
  const tope = boxes.findLastIndex((b) => fuera.has(b.id));
  return {
    boxes: normalizeAnimOrders(
      boxes.flatMap((b, i) => (i === tope ? nuevas : fuera.has(b.id) ? [] : [b])),
    ),
    ids: nuevas.map((b) => b.id),
  };
}
