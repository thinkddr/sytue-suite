/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * `?action=create`: la orden de alta con la que otra app —el lanzador, la paleta— lleva a
 * esta. Quien la atiende solo ABRE su formulario o pregunta; el enlace lo puede haber
 * escrito cualquiera, así que nunca crea nada por sí mismo. En nativo, `api.LeerAccion`.
 */

/** Si la URL la trae. La quita al leerla: recargar no debe volver a abrir el formulario. */
export function pideCrear(): boolean {
  const u = new URL(window.location.href);
  if (u.searchParams.get('action') !== 'create') return false;
  u.searchParams.delete('action');
  window.history.replaceState(window.history.state, '', u.pathname + u.search + u.hash);
  return true;
}
