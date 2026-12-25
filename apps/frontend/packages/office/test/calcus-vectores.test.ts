/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los VECTORES COMPARTIDOS de Calcus con la app nativa (`vectores/calcus.ts`): lo que
 * la web calcula hoy tiene que ser lo que está guardado en `vectores/calcus.json`, que
 * es lo mismo que exige `apps/fyne/calcus/vectores_test.go` al motor de Go. Si esto se
 * pone rojo tras un cambio DELIBERADO, se regenera el JSON y el lado de Go se ajusta.
 *
 * Los números, a 1e-9 relativo, como allí: la última cifra de BESSELK depende de la
 * biblioteca matemática del sistema, y en un Mac no es la de Linux.
 */
import { expect, test } from 'bun:test';
import { calcularVectores } from './vectores/calcus';

/** Los calculados, con el número guardado donde solo cambia el redondeo. */
function conRedondeo(calculado: unknown, guardado: unknown): unknown {
  if (typeof calculado === 'number' && typeof guardado === 'number')
    return Math.abs(calculado - guardado) <= 1e-9 * Math.max(1e-3, Math.abs(guardado))
      ? guardado
      : calculado;
  if (typeof calculado !== 'object' || typeof guardado !== 'object' || !calculado || !guardado)
    return calculado;
  const otro = guardado as Record<string, unknown>;
  if (Array.isArray(calculado)) return calculado.map((v, i) => conRedondeo(v, otro[i]));
  return Object.fromEntries(
    Object.entries(calculado).map(([k, v]) => [k, conRedondeo(v, otro[k])]),
  );
}

test('los vectores compartidos con la app nativa siguen dando lo mismo en la web', async () => {
  const guardados: unknown = await Bun.file(
    new URL('./vectores/calcus.json', import.meta.url),
  ).json();
  const calculados: unknown = JSON.parse(JSON.stringify(calcularVectores()));
  expect(conRedondeo(calculados, guardados)).toEqual(guardados);
});
