import type { Channel } from './chat.js';
import type { MessageKey } from '../i18n/index.js';

/**
 * «Convertir en canal privado»: un canal público pasa a privado, y solo en ese
 * sentido (docs/decisions.md, enmienda de 2026-12-06 al ADR 0077). Las reglas viven
 * aquí, sin DOM, para probarlas; su gemelo en Fyne está en
 * apps/fyne/apps/rooms/privado.go (`OfreceHacerPrivado`, `ConCanalPrivado`,
 * `ClaveErrorPrivado`).
 */

/** ¿Se ofrece la opción? En un canal público vivo y a quien lo administra (admin del
 *  canal o del equipo: lo mismo que decide si se puede borrar). Un directo, un privado
 *  o un archivado no la enseñan: no hay nada que cerrar o no está en la barra. */
export function ofreceHacerPrivado(c: Channel, administra: boolean): boolean {
  return administra && c.kind === 'public' && !c.archived;
}

/** La barra con `id` ya privado: lo que hacen la respuesta propia y el aviso en vivo
 *  del servidor, que llegan los dos y en cualquier orden. Si no está o ya era privado,
 *  devuelve la MISMA lista, para que Preact no repinte la barra por nada. */
export function conCanalPrivado(channels: Channel[], id: string): Channel[] {
  if (!channels.some((c) => c.id === id && c.kind === 'public')) return channels;
  return channels.map((c) => (c.id === id ? { ...c, kind: 'private' } : c));
}

/** El aviso de un fallo, según lo que dijo el servicio: los canales por defecto del
 *  equipo tienen su explicación; lo demás (sin permiso, sin red) es un «no se pudo». */
export function claveErrorPrivado(code: string | undefined): MessageKey {
  return code === 'default_channel' ? 'channel.makePrivateDefault' : 'channel.makePrivateFailed';
}
