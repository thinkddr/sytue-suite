/* SPDX-License-Identifier: Apache-2.0 */
/**
 * `#canal` en el texto de un mensaje: dónde está y cuál es.
 *
 * El mensaje lleva solo lo que se escribió («#ventas»), sin identificador ni marca nueva.
 * Es quien LEE quien lo vuelve enlace, y solo si ese canal está entre los suyos: a los
 * demás se les queda en texto y no aprenden nada que no estuviera ya escrito.
 *
 * Gemelo en Fyne: `PartirCanales` (canalescitados.go), con los mismos casos
 * (testdata/compartido.json).
 */
import { createContext } from 'preact';

/** Los canales de quien lee, para que un mensaje los enlace. Lo pone ChatApp: sin él (los
 *  tests, una vista suelta) «#ventas» es texto. */
export const CanalesCitados = createContext<{
  /** Los que se ofrecen al escribir `#`. */
  nombres: readonly string[];
  patron: RegExp | null;
  ir: (nombre: string) => void;
} | null>(null);

/** Un trozo del texto; con `canal`, el nombre del canal al que lleva. */
export interface TrozoDeCanal {
  texto: string;
  canal?: string;
}

const escapar = (s: string): string => s.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');

/** Expresión de los `#nombre` de esos canales, los más largos primero; null sin ninguno. */
export function patronDeCanales(nombres: readonly string[]): RegExp | null {
  const unicos = [...new Set(nombres.filter((n) => n.trim() !== ''))].sort(
    (a, b) => b.length - a.length,
  );
  if (unicos.length === 0) return null;
  return new RegExp(
    `(?<![\\p{L}\\p{N}_#/&])#(?:${unicos.map(escapar).join('|')})(?![\\p{L}\\p{N}_-])`,
    'giu',
  );
}

/** Parte el texto en lo corriente y los canales conocidos. */
export function partirCanales(texto: string, patron: RegExp | null): TrozoDeCanal[] {
  if (!patron || !texto.includes('#')) return texto ? [{ texto }] : [];
  const out: TrozoDeCanal[] = [];
  let ultimo = 0;
  for (const m of texto.matchAll(patron)) {
    if (m.index > ultimo) out.push({ texto: texto.slice(ultimo, m.index) });
    out.push({ texto: m[0], canal: m[0].slice(1) });
    ultimo = m.index + m[0].length;
  }
  if (ultimo < texto.length) out.push({ texto: texto.slice(ultimo) });
  return out;
}
