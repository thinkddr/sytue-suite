/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * CUÁL DE LA LISTA PARECE ESTE NAVEGADOR.
 *
 * Sytue ID sabe cuál es la sesión y el dispositivo desde los que se mira por SUS cookies,
 * y esta app no se las reenvía (docs/security.md, riesgo aceptado de «Mi cuenta»), así que
 * las listas llegan sin marcar ninguno. Se puede suponer por el navegador, y se dice como
 * suposición: «parece este navegador». Ninguna operación se fía de esto para saber qué
 * cerrar; solo sirve para no contar la propia como ajena y para no olvidar por descuido el
 * equipo que se está usando.
 */

/** El navegador y el sistema sin sus números: se actualizan cada mes. */
const familia = (ua: string): string => ua.replace(/[\d._]+/g, '');

/** ¿Es el mismo navegador en el mismo sistema, en la versión que sea? */
export function pareceEste(ua: string | undefined, propio = navigator.userAgent): boolean {
  return Boolean(ua) && familia(ua ?? '') === familia(propio);
}

interface ConNavegador {
  current?: boolean;
  user_agent?: string;
  auth_time?: string;
}

/**
 * La sesión que parece la de esta página: la que marque el servicio o, si no marca
 * ninguna, la más reciente con este mismo navegador, versión incluida (una sesión dura
 * horas: no le da tiempo a actualizarse). Con dos equipos iguales solo una es esta, y la
 * otra sigue contando como ajena.
 */
export function laDeAqui<S extends ConNavegador>(
  sesiones: readonly S[],
  propio = navigator.userAgent,
): S | undefined {
  return (
    sesiones.find((s) => s.current) ??
    sesiones
      .filter((s) => s.user_agent === propio)
      .sort((a, b) => Date.parse(b.auth_time ?? '') - Date.parse(a.auth_time ?? ''))[0]
  );
}
