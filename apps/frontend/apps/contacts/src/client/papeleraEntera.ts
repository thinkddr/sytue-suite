/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * «Vaciar la papelera» y «Restaurar todo»: la papelera entera, no la página que se ve.
 * El servicio la entrega cortada en 200, así que se vuelve a pedir hasta que no quede
 * nada. Una vuelta en la que no sale NINGUNO para: lo que falla volvería a salir siempre.
 */
import type { TrashItem } from './contactsApi.js';

export async function conToda(
  listar: () => Promise<{ items: TrashItem[] }>,
  hacer: (id: string) => Promise<unknown>,
): Promise<{ hechos: number; fallidos: number }> {
  let hechos = 0;
  for (;;) {
    const { items } = await listar();
    if (items.length === 0) return { hechos, fallidos: 0 };
    let salieron = 0;
    // De uno en uno: son escrituras sobre la misma libreta y no hay prisa.
    for (const it of items) {
      try {
        await hacer(it.id);
        salieron++;
      } catch {
        // Se cuenta abajo: los demás no pagan por este.
      }
    }
    hechos += salieron;
    if (salieron === 0) return { hechos, fallidos: items.length };
  }
}
