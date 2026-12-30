/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los MEDIOS de un documento: los audios de la narración de una presentación. El contenido solo
 * los cita, por la huella de sus bytes; ellos se guardan aparte, en el servicio y con los
 * permisos del documento (`services/docs/internal/http/medios.go`). Por eso, siempre que el
 * contenido llega a OTRO documento —un fichero importado, unas diapositivas reutilizadas— hay
 * que llevar también lo que cita, y lo que no se pueda llevar deja de citarse: una narración que
 * no suena y no se puede quitar es peor que ninguna.
 */

/** Lo que ocupa como mucho un audio: lo que el servicio (`domain.MaxMedio`). */
export const MAX_MEDIO = 25 * 1024 * 1024;

/** Un medio tal como lo devuelve la conversión de un fichero (`ImportResult.media`). */
export interface MedioImportado {
  id: string;
  type: string;
  /** En base64. */
  data: string;
}

/** ¿Es el nombre de un medio? Es la huella de su contenido (SHA-256 en hexadecimal). */
export const esIdDeMedio = (id: unknown): id is string =>
  typeof id === 'string' && /^[0-9a-f]{64}$/.test(id);

/** Los bytes de un medio importado. */
export const bytesDeMedio = (m: MedioImportado): Uint8Array<ArrayBuffer> =>
  Uint8Array.from(atob(m.data), (c) => c.charCodeAt(0));

/** De dónde baja el navegador un medio. */
export const urlDeMedio = (docId: string, id: string): string =>
  `/api/media?id=${encodeURIComponent(docId)}&media=${id}`;

/** El «no» del servicio al guardar un audio: con su estado, que distingue «no cabe». */
export class MedioRechazado extends Error {
  constructor(readonly status: number) {
    super(`media ${status}`);
  }
}

/** Guarda un audio en el documento. Devuelve su nombre y el tipo que ha visto el servicio. */
export async function subirMedio(
  docId: string,
  audio: Blob,
): Promise<{ id: string; type: string }> {
  const res = await fetch(`/api/media?id=${encodeURIComponent(docId)}`, {
    method: 'POST',
    credentials: 'include',
    headers: { 'content-type': 'application/octet-stream' },
    body: audio,
  });
  if (!res.ok) throw new MedioRechazado(res.status);
  const { media } = (await res.json()) as { media?: { id?: unknown; type?: unknown } };
  if (!esIdDeMedio(media?.id) || typeof media.type !== 'string') throw new MedioRechazado(502);
  return { id: media.id, type: media.type };
}

/** Baja un audio del documento. */
export async function bajarMedio(docId: string, id: string): Promise<Blob> {
  const res = await fetch(urlDeMedio(docId, id), { credentials: 'include' });
  if (!res.ok) throw new MedioRechazado(res.status);
  return res.blob();
}

/** Lleva los medios `ids` a donde diga `subir`, sacándolos de `traer`. Devuelve los que NO se
 *  han podido llevar. Uno detrás de otro: son pocos y así no se tienen todos en memoria. */
export async function llevarMedios(
  ids: readonly string[],
  traer: (id: string) => Promise<Blob>,
  subir: (audio: Blob, id: string) => Promise<unknown>,
): Promise<string[]> {
  const fallidos: string[] = [];
  for (const id of new Set(ids)) {
    try {
      await subir(await traer(id), id);
    } catch {
      fallidos.push(id);
    }
  }
  return fallidos;
}

/** Guarda en el documento los medios de un fichero convertido. Devuelve los que no. */
export const guardarImportados = (
  medios: readonly MedioImportado[],
  subir: (audio: Blob) => Promise<unknown>,
): Promise<string[]> =>
  llevarMedios(
    medios.map((m) => m.id),
    (id) => Promise.resolve(new Blob([bytesDeMedio(medios.find((m) => m.id === id)!)])),
    subir,
  );

/** El contenido de una presentación sin citar los medios `ids`. Con otra cosa que un JSON con
 *  diapositivas, o sin nada que quitar, tal cual. */
export function sinMedios(contenido: string, ids: readonly string[]): string {
  if (ids.length === 0) return contenido;
  try {
    const m = JSON.parse(contenido) as { slides?: { narration?: { media?: string } }[] };
    for (const s of m.slides ?? [])
      if (s.narration?.media && ids.includes(s.narration.media)) delete s.narration;
    return JSON.stringify(m);
  } catch {
    return contenido;
  }
}
