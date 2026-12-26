/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Añadir a varias personas a un grupo, desde el directorio o pegando sus correos.
 */
import { enTandas } from '@sytue/ui';
import type { AccessPolicy, AdminGroupMember } from './types.js';
import { ErrorHttp, pedirJson, statusDe } from './useCarga.js';

export interface ResultadoDeAlta {
  /** Los miembros del grupo después, releídos; `null` si no se pudo releer. */
  miembros: AdminGroupMember[] | null;
  /** Cuántas de las pedidas están en el grupo ahora. */
  dentro: number | null;
  fallos: { nombre: string; status: number }[];
}

export async function anadirAlGrupo(
  grupo: string,
  personas: readonly { id: string; nombre: string }[],
): Promise<ResultadoDeAlta> {
  const base = `/api/admin/groups/${encodeURIComponent(grupo)}`;
  const { fallidos, errores } = await enTandas(personas, async (p) => {
    const res = await fetch(`${base}/members`, {
      method: 'POST',
      headers: { 'content-type': 'application/json' },
      body: JSON.stringify({ user_id: p.id }),
    });
    // 409: ya estaba, que es lo que se pedía.
    if (!res.ok && res.status !== 409) throw new ErrorHttp(res.status);
  });
  const miembros = await pedirJson<{ members?: AdminGroupMember[] }>(base).then(
    (d) => d.members ?? [],
    () => null,
  );
  const ids = new Set(miembros?.map((m) => m.userId));
  return {
    miembros,
    dentro: miembros ? personas.filter((p) => ids.has(p.id)).length : null,
    fallos: fallidos.map((p, i) => ({ nombre: p.nombre, status: statusDe(errores[i]) })),
  };
}

export interface UsoDeGrupo {
  regla: AccessPolicy;
  /**
   * Qué pasaría con la regla si el grupo se borra, que no la cambia: guarda el
   * identificador de un grupo que ya no existe. `sin_nadie`: solo iba dirigida a él y
   * deja de afectar a nadie; `menos_gente`: sigue para los demás; `sin_eximir`: quienes
   * se libraban por estar en él pasan a sufrirla.
   */
  alBorrar: 'sin_nadie' | 'menos_gente' | 'sin_eximir';
}

/** Las reglas de acceso que nombran un grupo, para incluirlo o para eximirlo. */
export function usosDeGrupo(reglas: readonly AccessPolicy[], grupo: string): UsoDeGrupo[] {
  return reglas.flatMap((regla): UsoDeGrupo[] => {
    // Eximir manda sobre incluir, como en Sytue ID.
    if (regla.excludeGroups.includes(grupo)) return [{ regla, alBorrar: 'sin_eximir' }];
    if (!regla.includeGroups.includes(grupo)) return [];
    const alguienMas = regla.includeGroups.length > 1 || regla.includeUsers.length > 0;
    return [{ regla, alBorrar: alguienMas ? 'menos_gente' : 'sin_nadie' }];
  });
}
