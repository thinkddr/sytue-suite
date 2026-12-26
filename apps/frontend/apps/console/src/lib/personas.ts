/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * De una lista de correos a las personas del directorio, para lo que se pega o se
 * importa. Recorre las páginas del directorio en vez de buscar correo a correo: la
 * inmensa mayoría de organizaciones cabe en una, y buscar cien correos son cien
 * peticiones.
 */
import type { DirectoryUser } from './types.js';
import { pedirJson } from './useCarga.js';

/**
 * Las personas de esos correos, por correo en minúsculas. Quien no salga es que no está:
 * se recorre hasta el final antes de decirlo.
 */
export async function personasPorCorreo(
  correos: readonly string[],
): Promise<Map<string, DirectoryUser>> {
  const faltan = new Set(correos.map((c) => c.toLowerCase()));
  const encontradas = new Map<string, DirectoryUser>();
  let cursor = '';
  while (faltan.size > 0) {
    const params = new URLSearchParams({ limit: '200' });
    if (cursor) params.set('cursor', cursor);
    const { items = [], nextCursor = '' } = await pedirJson<{
      items?: DirectoryUser[];
      nextCursor?: string;
    }>(`/api/admin/users?${params.toString()}`);
    for (const u of items) {
      const correo = u.email.toLowerCase();
      if (faltan.delete(correo)) encontradas.set(correo, u);
    }
    if (!nextCursor || nextCursor === cursor) break;
    cursor = nextCursor;
  }
  return encontradas;
}
