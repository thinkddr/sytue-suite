/* SPDX-License-Identifier: Apache-2.0 */
/**
 * «Ir a una fecha» en el historial de un canal. El servicio solo sabe servir «lo anterior a
 * este instante», así que se busca el último mensaje de antes del día y desde él, el primero
 * de ese día (o el que le siga). Todo se descifra aquí.
 *
 * Gemelo en Fyne: irafecha.go, con los mismos casos (testdata/compartido.json).
 */

export interface MensajeConFecha {
  id: string;
  createdAt: string;
}

/** El primero desde `inicio`; si no hay ninguno, el último de antes; `null` sin mensajes. */
export function elegirDelDia<M extends MensajeConFecha>(
  mensajes: readonly M[],
  inicio: number,
): M | null {
  return mensajes.find((m) => Date.parse(m.createdAt) >= inicio) ?? mensajes.at(-1) ?? null;
}

/** Páginas que se retroceden como mucho buscando el principio del canal. */
const PAGINAS = 20;

/**
 * El mensaje al que ir. `antesDe` da la página anterior a un instante, del más viejo al más
 * nuevo, y `alrededor`, los de cerca de un mensaje.
 */
export async function buscarFecha<M extends MensajeConFecha>(
  inicio: number,
  fin: number,
  antesDe: (cuando: string) => Promise<M[]>,
  alrededor: (id: string) => Promise<M[]>,
): Promise<M | null> {
  const previos = await antesDe(new Date(inicio).toISOString());
  if (previos.length > 0) {
    const ancla = previos.at(-1)!;
    const cerca = await alrededor(ancla.id);
    return elegirDelDia(cerca.length > 0 ? cerca : previos, inicio);
  }
  // No hay nada antes de ese día: es el del principio del canal, o uno anterior.
  let primero: M | null = null;
  let hasta = new Date(fin).toISOString();
  for (let i = 0; i < PAGINAS; i++) {
    const pagina = await antesDe(hasta);
    if (pagina.length === 0 || pagina[0]!.id === primero?.id) break;
    primero = pagina[0]!;
    hasta = primero.createdAt;
  }
  return primero;
}

/** El día de un `<input type="date">` en hora local: su principio y el del siguiente. */
export function limitesDelDia(valor: string): { inicio: number; fin: number } | null {
  const m = /^(\d{4})-(\d{2})-(\d{2})$/.exec(valor);
  if (!m) return null;
  const [a, mes, d] = [Number(m[1]), Number(m[2]) - 1, Number(m[3])];
  return { inicio: new Date(a, mes, d).getTime(), fin: new Date(a, mes, d + 1).getTime() };
}
