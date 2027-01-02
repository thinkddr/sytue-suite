/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * De un correo a su persona. Lo que se concede dentro de un documento —los rangos editables de
 * una hoja, las secciones protegidas de un texto— va por `sub`, y lo traduce el servidor (GET
 * /api/people?resolve=): el navegador no elige identificadores.
 */
export interface PersonaResuelta {
  sub: string;
  email: string;
  name?: string;
}

/** La persona de la organización con ese correo; null si no hay nadie, o si no se pudo preguntar. */
export async function personaPorCorreo(correo: string): Promise<PersonaResuelta | null> {
  const email = correo.trim();
  if (!email) return null;
  try {
    const res = await fetch(`/api/people?resolve=${encodeURIComponent(email)}`);
    const p = res.ok ? ((await res.json()) as Partial<PersonaResuelta>) : null;
    return p?.sub ? { email, ...p, sub: p.sub } : null;
  } catch {
    return null;
  }
}
