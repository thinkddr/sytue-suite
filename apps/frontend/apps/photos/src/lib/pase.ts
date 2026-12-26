/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El orden del pase automático. Fyne lo calcula igual (`apps/fyne/apps/photos/pase.go`),
 * con los mismos casos en `testdata/galeria.json`.
 */

/**
 * En qué orden van `total` fotos empezando por la que se mira, `desde`. Seguido, hasta la
 * última y luego las de antes; aleatorio, barajadas sin repetir ninguna.
 */
export function ordenDelPase(
  total: number,
  desde: number,
  aleatorio: boolean,
  azar: () => number = Math.random,
): number[] {
  const orden = Array.from({ length: total }, (_, i) => (desde + i) % total);
  if (!aleatorio) return orden;
  // Fisher-Yates; la primera no se mueve: es la que ya se está viendo.
  for (let i = total - 1; i > 1; i--) {
    const j = 1 + Math.floor(azar() * i);
    [orden[i], orden[j]] = [orden[j]!, orden[i]!];
  }
  return orden;
}

/**
 * La foto que sigue a `actual`, o `null` si el pase se acaba. Sin bucle y seguido, acaba en
 * la última de la lista aunque se empezara por la mitad; en bucle, vuelve a empezar.
 */
export function siguienteDelPase(
  orden: readonly number[],
  actual: number,
  { aleatorio, bucle }: { aleatorio: boolean; bucle: boolean },
): number | null {
  const i = orden.indexOf(actual);
  if (i < 0) return null;
  const otra = orden[i + 1] ?? (bucle ? orden[0]! : null);
  if (otra === null || otra === actual) return null;
  return !aleatorio && !bucle && otra < actual ? null : otra;
}
