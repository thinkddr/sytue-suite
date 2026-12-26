/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las fichas de unos vídeos de los que solo se guarda el id («Seguir viendo» y «Ver
 * después»). El que ya no existe o ya no se puede ver sale aparte, para olvidarlo sin
 * decir nada; el que no ha llegado por la red solo falta esta vez.
 */
import { tipoDeFallo } from '../lib/fallo.js';
import type { Video } from '../lib/tipos.js';
import { video } from './castApi.js';

export async function videosPorId(
  ids: readonly string[],
): Promise<{ videos: Video[]; perdidos: string[] }> {
  const videos: Video[] = [];
  const perdidos: string[] = [];
  const respuestas = await Promise.allSettled(ids.map((id) => video(id, true)));
  respuestas.forEach((r, i) => {
    if (r.status === 'fulfilled') videos.push(r.value);
    else if (tipoDeFallo(r.reason) === 'sinPermiso') perdidos.push(ids[i]!);
  });
  return { videos, perdidos };
}
