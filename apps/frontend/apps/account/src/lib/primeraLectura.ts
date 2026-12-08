/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * LA PRIMERA LECTURA DE CADA RECURSO, UNA SOLA VEZ POR PÁGINA.
 *
 * Cada tarjeta de Mi cuenta carga lo suyo al montarse, y varias necesitan lo
 * mismo: `/api/me` lo pedían Perfil, Seguridad y Recuperación, y la revisión de
 * seguridad necesita además sesiones, dispositivos, passkeys y contraseñas de
 * aplicación. Subir toda la carga a `AccountApp` obligaba a pasar cada lista por
 * props y a que cada tarjeta dejara de saber recargarse sola. Aquí se comparte
 * solo la PRIMERA: la promesa de la respuesta se guarda y cada tarjeta lee su
 * propio `clone()`, así que el cuerpo se puede leer tantas veces como tarjetas.
 *
 * Releer tras una acción (cerrar una sesión, revocar una contraseña) o al pulsar
 * «Reintentar» sigue siendo un `fetch` normal: eso sí tiene que ir a la red.
 */
const lecturas = new Map<string, Promise<Response>>();

export function primeraLectura(url: string): Promise<Response> {
  let p = lecturas.get(url);
  if (!p) {
    p = fetch(url);
    lecturas.set(url, p);
  }
  return p.then((r) => r.clone());
}

/**
 * El cuerpo JSON de la primera lectura, o `null` si no llegó: la revisión y los
 * avisos lo omiten en vez de inventarse uno. Con `campo`, ese campo del cuerpo (una
 * lista que falta es una lista vacía: el servicio ha contestado que no hay).
 */
export async function leerPrimera<V>(url: string, campo?: string): Promise<V | null> {
  try {
    const res = await primeraLectura(url);
    if (!res.ok) return null;
    const cuerpo = (await res.json()) as Record<string, unknown>;
    return (campo ? (cuerpo[campo] ?? []) : cuerpo) as V;
  } catch {
    return null;
  }
}

/** Olvida lo leído. Para las pruebas: cada una monta su página desde cero. */
export function olvidarLecturas(): void {
  lecturas.clear();
}
