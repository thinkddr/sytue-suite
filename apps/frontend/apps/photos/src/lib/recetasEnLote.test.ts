/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import { expect, test } from 'bun:test';
import { conValor, girada, pegarAjustes } from '../editor/ajustes.js';
import { canonica, recetaVacia, type Receta } from '../editor/receta.js';
import { RecetasEnLote } from './recetasEnLote.js';

/** Un servicio de mentira: `falla` decide qué pasa con cada guardado. */
function servicio(falla: (id: string) => 'antes' | 'despues' | null) {
  const recetas = new Map<string, Receta>();
  const huella = (id: string) => canonica(recetas.get(id) ?? recetaVacia());
  return {
    recetas,
    puerto: {
      obtener: (id: string) =>
        Promise.resolve({ recipe: recetas.get(id) ?? recetaVacia(), fingerprint: huella(id) }),
      guardar: (id: string, r: Receta) => {
        const como = falla(id);
        if (como === 'antes') return Promise.reject(new Error('red'));
        recetas.set(id, r);
        // La receta llegó y la respuesta se perdió: quien llama no lo distingue.
        if (como === 'despues') return Promise.reject(new Error('red'));
        return Promise.resolve({ fingerprint: huella(id) });
      },
    },
  };
}

test('si falla a la mitad dice cuáles, y repetir gira cada foto una sola vez', async () => {
  let rota = true;
  const s = servicio((id) =>
    rota && id === 'b' ? 'antes' : rota && id === 'c' ? 'despues' : null,
  );
  const lote = new RecetasEnLote(s.puerto);
  const uno = await lote.aplicar('girar', ['a', 'b', 'c'], girada);
  expect(uno.cambiadas.map((x) => x.id)).toEqual(['a']);
  expect(uno.fallidas.toSorted()).toEqual(['b', 'c']);
  rota = false;
  const dos = await lote.aplicar('girar', uno.fallidas, girada);
  expect(dos.fallidas).toEqual([]);
  expect(dos.cambiadas.map((x) => x.id).toSorted()).toEqual(['b', 'c']);
  for (const id of ['a', 'b', 'c']) expect(s.recetas.get(id)?.pasos).toHaveLength(1);
  // Lo hecho está hecho: pedirlo otra vez a propósito sí gira.
  await lote.aplicar('girar', ['c'], girada);
  expect(s.recetas.get('c')?.pasos).toHaveLength(2);
});

test('pegar se deshace, salvo en lo que se ha vuelto a editar', async () => {
  const s = servicio(() => null);
  const antes = girada(recetaVacia());
  s.recetas.set('a', antes).set('b', antes);
  const lote = new RecetasEnLote(s.puerto);
  const copiada = conValor(recetaVacia(), 'exposicion', 1);
  const { cambiadas } = await lote.aplicar('pegar', ['a', 'b'], (r) => pegarAjustes(r, copiada));
  expect(s.recetas.get('a')?.pasos.map((p) => p.tipo)).toEqual(['giro', 'exposicion']);
  const otra = girada(s.recetas.get('b')!);
  s.recetas.set('b', otra);
  const r = await lote.deshacer(cambiadas);
  expect(r.fallidas).toBe(1);
  expect(s.recetas.get('a')).toEqual(antes);
  expect(s.recetas.get('b')).toEqual(otra);
});
