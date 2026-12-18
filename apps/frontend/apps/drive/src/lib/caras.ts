/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La cara de un share: con quién se comparte, en algo que una persona reconozca.
 *
 * Un share con una persona guarda su `sub`, que es opaco; sin esto la lista diría
 * «compartido con 8f3a-…», que no le sirve a nadie para decidir si eso sigue teniendo
 * sentido. Lo usan las dos listas que enseñan shares: la de un recurso
 * (`/api/shares`) y la de «Lo que sigue en el servidor» (`/api/server-items`).
 */
import type { ShareLink } from '@sytue/api-clients';
import type { Persona } from './directorio';

export type ShareConCara = ShareLink & { email?: string; name?: string };

/** Los `sub` de las personas de una lista de shares, para resolverlos de una vez. */
export function subsDePersonas(shares: readonly ShareLink[]): string[] {
  return shares.filter((s) => s.kind === 'user').map((s) => s.subject);
}

export function conCara(s: ShareLink, personas: ReadonlyMap<string, Persona>): ShareConCara {
  // Un grupo no necesita resolverse: `subject` YA ES su nombre legible (ver
  // pages/api/groups.ts) — a diferencia de una persona, cuyo `subject` es un `sub`.
  if (s.kind === 'group') return { ...s, name: s.subject };
  const p = personas.get(s.subject);
  return p
    ? { ...s, ...(p.email ? { email: p.email } : {}), ...(p.name ? { name: p.name } : {}) }
    : s;
}
