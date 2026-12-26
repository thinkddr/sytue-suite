/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Hilos de UN nivel (CAST-ENCARGO §10): cada comentario raíz con sus respuestas
 * debajo, en orden de llegada. Una respuesta a una respuesta cuelga del raíz del
 * hilo —el servicio la acepta, la interfaz no anida más—, y una respuesta cuyo
 * padre no ha llegado todavía (otra página) se enseña como raíz antes que perderla.
 */
import { plegar } from '@sytue/i18n';
import { trozosDe } from './marcas.js';
import type { Comentario } from './tipos.js';

export interface Hilo {
  raiz: Comentario;
  respuestas: Comentario[];
}

export function enHilos(comentarios: readonly Comentario[]): Hilo[] {
  const porId = new Map(comentarios.map((c) => [c.id, c]));
  const raizDe = (c: Comentario): string => {
    let actual = c;
    const vistos = new Set<string>();
    while (actual.reply_to && porId.has(actual.reply_to) && !vistos.has(actual.id)) {
      vistos.add(actual.id);
      actual = porId.get(actual.reply_to)!;
    }
    return actual.id;
  };
  const hilos = new Map<string, Hilo>();
  for (const c of comentarios) {
    const r = raizDe(c);
    if (r === c.id) hilos.set(c.id, { raiz: c, respuestas: hilos.get(c.id)?.respuestas ?? [] });
    else {
      const h = hilos.get(r);
      if (h) h.respuestas.push(c);
      else hilos.set(r, { raiz: porId.get(r)!, respuestas: [c] });
    }
  }
  // Un hueco borrado sin respuestas no dice nada: fuera.
  return [...hilos.values()].filter((h) => !h.raiz.deleted || h.respuestas.length > 0);
}

export const ORDENES_DE_COMENTARIOS = ['antiguos', 'recientes', 'minuto'] as const;
export type OrdenDeComentarios = (typeof ORDENES_DE_COMENTARIOS)[number];

/** El primer minuto del que habla un comentario; null si no nombra ninguno. */
export function minutoDe(cuerpo: string): number | null {
  return trozosDe(cuerpo).find((x) => x.segundos !== undefined)?.segundos ?? null;
}

/**
 * Los hilos que casan con lo buscado (en su texto, sus respuestas o quien los escribe),
 * en ese orden. «Por minuto» es el del vídeo: los que no nombran ninguno, al final. Un
 * hilo no se parte: una respuesta sin su pregunta no se entiende.
 */
export function ordenarHilos(
  hilos: readonly Hilo[],
  orden: OrdenDeComentarios,
  busqueda = '',
): Hilo[] {
  const q = plegar(busqueda.trim());
  const casa = (c: Comentario): boolean =>
    plegar(`${c.body}\n${c.deleted ? '' : c.author.name}`).includes(q);
  const cuando = (h: Hilo): number => Date.parse(h.raiz.created_at) || 0;
  const minuto = (h: Hilo): number => minutoDe(h.raiz.body) ?? Number.MAX_SAFE_INTEGER;
  return hilos
    .filter((h) => !q || casa(h.raiz) || h.respuestas.some(casa))
    .sort((a, b) =>
      orden === 'recientes'
        ? cuando(b) - cuando(a)
        : orden === 'minuto'
          ? minuto(a) - minuto(b) || cuando(a) - cuando(b)
          : cuando(a) - cuando(b),
    );
}
