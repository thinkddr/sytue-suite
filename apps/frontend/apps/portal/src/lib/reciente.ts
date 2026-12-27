/*
 * SPDX-License-Identifier: Apache-2.0
 * Copyright (c) 2026 Daniel Delgado Ramos
 */
import type { SearchResult } from '@sytue/api-clients';
import type { ProductKey } from '@sytue/config';
import { appForKey, type ThemeForma } from '@sytue/ui';

/** Cuántas entradas enseña «Reciente» en la forma «Marco»: el resto está en «Ver todo». */
export const RECIENTES_EN_MARCO = 3;

/**
 * Las entradas de «Reciente» que se PINTAN en cada forma.
 *
 * En «Marco» las que sobran no se renderizan. Antes se pintaban todas y se tapaban a
 * partir de la cuarta (`marco:hidden`), y la lista —un `divide-y`, que pone el filete a
 * todo lo que no sea el último hijo— seguía contando las tapadas: la tercera, que es
 * la última a la vista, llevaba un filete debajo sin nada que separar.
 */
export function recientesVisibles<T>(recientes: readonly T[], forma: ThemeForma): readonly T[] {
  return forma === 'marco' ? recientes.slice(0, RECIENTES_EN_MARCO) : recientes;
}

/**
 * Los productos cuya actividad vive en el repositorio privado de la persona
 * (`enDispositivo` del Hub), por su nombre y no por su clave: «Sytue Notepads y Sytue
 * Bases», con la conjunción del idioma (`search.partialJoin`). Es el `{sources}` de
 * `recent.onDevice`, que dicen la portada y la página de actividad.
 */
export function nombresEnDispositivo(claves: readonly string[], unir: string): string {
  return claves.map((k) => appForKey(k)?.name ?? k).join(unir);
}

/**
 * Quita `producto` de la lista de productos cuya actividad faltaba en el navegador, una
 * vez que su bóveda se ha leído con éxito.
 */
export function sinProductoEnDispositivo<T extends string>(
  enDispositivo: readonly T[],
  producto: string,
): T[] {
  return enDispositivo.filter((k) => k !== producto);
}

/**
 * Mezcla la actividad reciente del servidor (Hub) con la leída en este navegador desde la
 * bóveda de `producto` (p. ej. Drive, ADR 0078). Es la misma regla que `MezclarRecientes`
 * de `apps/nucleo/api/hub_privados.go`:
 *
 * - la bóveda manda sobre su producto (se descarta cualquier entrada del servidor de ese
 *   `producto`, que estaría congelada);
 * - se ordena por `timestamp` descendente, dejando al final las entradas sin fecha;
 * - se quitan repetidos por `(source, id)` conservando la primera aparición.
 */
export function mezclarRecientesConPrivados(
  servidor: readonly SearchResult[],
  producto: ProductKey,
  privados: readonly SearchResult[],
): SearchResult[] {
  const combinados = [...servidor.filter((item) => item.source !== producto), ...privados];
  combinados.sort((a, b) => {
    const ta = a.timestamp;
    const tb = b.timestamp;
    if (ta === undefined && tb === undefined) return 0;
    if (ta === undefined) return 1;
    if (tb === undefined) return -1;
    return tb - ta;
  });
  const vistos = new Set<string>();
  const salida: SearchResult[] = [];
  for (const item of combinados) {
    const clave = `${item.source}:${item.id}`;
    if (vistos.has(clave)) continue;
    vistos.add(clave);
    salida.push(item);
  }
  return salida;
}

/**
 * Programa `hacer` para después del primer pintado del navegador (`requestAnimationFrame`
 * seguido de `setTimeout(..., 0)`): así el módulo diferido de la bóveda no compite con el
 * LCP ni con la hidratación inicial. Devuelve una función para cancelarlo al desmontar.
 */
export function despuesDePintar(hacer: () => void): () => void {
  let cancelado = false;
  let rafId: number | undefined;
  let timerId: ReturnType<typeof setTimeout> | undefined;
  const lanzar = () => {
    timerId = setTimeout(() => {
      timerId = undefined;
      if (!cancelado) hacer();
    }, 0);
  };
  if (typeof requestAnimationFrame === 'function') {
    rafId = requestAnimationFrame(() => {
      rafId = undefined;
      if (!cancelado) lanzar();
    });
  } else {
    lanzar();
  }
  return () => {
    cancelado = true;
    if (rafId !== undefined && typeof cancelAnimationFrame === 'function') {
      cancelAnimationFrame(rafId);
    }
    if (timerId !== undefined) clearTimeout(timerId);
  };
}
