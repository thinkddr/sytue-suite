/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * REVOCAR O BORRAR VARIAS COSAS SEGUIDAS, de una en una.
 *
 * Sytue ID no lo tiene en lote y pone un tope de intentos por minuto (el mismo del
 * login). Mandarlas a la vez gastaría el tope de golpe y la mitad volvería con 429, así
 * que van en fila y se paran en cuanto algo no es normal. Lo que no se hace aquí es dar
 * por hecho nada: una respuesta que se pierde puede haber borrado o no, y eso solo lo
 * sabe el servicio. Quien llama relee la lista y compara (`Limpieza.tsx`).
 */
import { sesionCaida } from '@sytue/auth';

/** Lo que se espera si el servicio pide esperar y no dice cuánto. */
const ESPERA_POR_DEFECTO_MS = 60_000;

export interface Tanda {
  /**
   * Por qué se ha parado: `todo`, se han pedido todas; `limite`, el servicio ha dicho
   * basta (429); `sesion`, hay que volver a entrar; `duda`, sin red o un fallo del
   * servicio, y no se sabe si la última llegó a hacerse.
   */
  fin: 'todo' | 'limite' | 'sesion' | 'duda';
  /** Con `limite`, cuánto ha pedido esperar. */
  esperaMs: number;
}

/** `Retry-After`: segundos o una fecha HTTP. */
export function esperaDe(valor: string | null, ahora = Date.now()): number {
  if (valor === null || valor.trim() === '') return ESPERA_POR_DEFECTO_MS;
  const segundos = Number(valor);
  const ms = Number.isFinite(segundos) ? segundos * 1000 : Date.parse(valor) - ahora;
  return Number.isFinite(ms) && ms > 0 ? ms : ESPERA_POR_DEFECTO_MS;
}

export async function enSerie(
  ids: readonly string[],
  borrar: (id: string) => Promise<Response>,
  alAvanzar?: (hechas: number) => void,
): Promise<Tanda> {
  for (const [i, id] of ids.entries()) {
    let res: Response;
    try {
      res = await borrar(id);
    } catch {
      return { fin: 'duda', esperaMs: 0 };
    }
    if (res.status === 429)
      return { fin: 'limite', esperaMs: esperaDe(res.headers.get('retry-after')) };
    if (await sesionCaida(res)) return { fin: 'sesion', esperaMs: 0 };
    if (res.status >= 500) return { fin: 'duda', esperaMs: 0 };
    // Un 404 es que ya no estaba, y cualquier otra negativa es una respuesta clara: se
    // sigue con la siguiente, y la relectura dirá cuáles quedan.
    alAvanzar?.(i + 1);
  }
  return { fin: 'todo', esperaMs: 0 };
}
