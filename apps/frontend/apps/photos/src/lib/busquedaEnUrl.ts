/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que la galería lee y escribe en la barra de direcciones: `?q=`, la búsqueda, para que
 * recargar o volver del editor no la pierda; y `?desde=&foto=`, de «Ver en la galería», que
 * se quitan en cuanto se leen. Los demás parámetros son de otros y se respetan.
 */

/** La misma cadena de consulta con la búsqueda puesta, o sin ella si va vacía. */
export function conBusqueda(consulta: string, texto: string): string {
  const p = new URLSearchParams(consulta);
  if (texto.trim()) p.set('q', texto.trim());
  else p.delete('q');
  return comoConsulta(p);
}

/** Adónde pide ir «Ver en la galería», y la consulta sin ello; `null` si no lo pide. */
export function saltoPedido(
  consulta: string,
): { desde: string; foto: string; resto: string } | null {
  const p = new URLSearchParams(consulta);
  const desde = p.get('desde') ?? '';
  const foto = p.get('foto') ?? '';
  // Viene de fuera: solo un día escrito como lo entiende el servicio.
  if (!/^\d{4}-\d{2}-\d{2}$/.test(desde) || Number.isNaN(Date.parse(desde))) return null;
  p.delete('desde');
  p.delete('foto');
  return { desde, foto, resto: comoConsulta(p) };
}

const comoConsulta = (p: URLSearchParams): string => (p.size > 0 ? `?${p.toString()}` : '');

/** Cambia la consulta sin añadir una entrada al historial: «Atrás» sale de la galería. */
export function ponerConsulta(consulta: string): void {
  if (consulta === window.location.search) return;
  window.history.replaceState(
    window.history.state,
    '',
    `${window.location.pathname}${consulta}${window.location.hash}`,
  );
}
