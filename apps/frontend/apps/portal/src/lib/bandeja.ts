/**
 * Las dos decisiones de la bandeja de notificaciones que no son de pintar, aparte para
 * probarlas sin montar la isla.
 */
import type { Notification } from '@sytue/api-clients';
import { plegar, terminos } from '@sytue/i18n';
import { TIPOS_CRITICOS } from '@sytue/shell';
import { silenciable } from './reglasAvisos.js';

/**
 * Si un aviso admite «Silenciar avisos como este»: su origen se puede callar (Sytue ID
 * no) y su tipo no es de los que piden actuar (`TIPOS_CRITICOS`), que el Hub entrega
 * siempre. Ofrecerlo ahí sería un botón que no hace nada. La regla que se guarda es la
 * de «Qué quieres recibir» por tipo: origen y `kind` = el tipo del aviso.
 */
export function silenciableDesdeElAviso(n: Pick<Notification, 'source' | 'type'>): boolean {
  return Boolean(n.type) && silenciable(n.source) && !TIPOS_CRITICOS.has(n.type ?? '');
}

/**
 * Si un clic en un aviso es de los que el navegador abre APARTE (Ctrl/⌘, Mayús, la
 * rueda): entonces no se navega en esta pestaña, solo se marca leído y se deja al
 * navegador hacer lo suyo. Antes se cancelaba siempre y el aviso se abría encima de
 * la bandeja, perdiendo el sitio.
 */
export function clicAparte(
  e: Pick<MouseEvent, 'ctrlKey' | 'metaKey' | 'shiftKey' | 'button'>,
): boolean {
  return e.ctrlKey || e.metaKey || e.shiftKey || e.button === 1;
}

/**
 * Si un texto tiene todas las palabras de lo escrito, sin mirar acentos ni mayúsculas.
 * Lo usan el buscador de los avisos y el de la actividad, y los dos miran solo lo cargado.
 */
export function casaConTodo(consulta: string, ...campos: (string | null | undefined)[]): boolean {
  const donde = plegar(campos.filter(Boolean).join('\n'));
  return terminos(consulta).every((p) => donde.includes(plegar(p)));
}

/** Varios avisos de lo mismo, el más nuevo primero. */
export interface GrupoDeRepetidos<T> {
  id: string;
  avisos: T[];
}

/**
 * Junta los avisos que se repiten: el mismo tipo, del mismo producto y organización, sobre
 * el mismo elemento (su enlace). Sin enlace no se sabe si hablan de lo mismo, así que solo
 * se juntan los de título idéntico. Conserva el orden: cada grupo sale donde su aviso más
 * nuevo.
 */
export function agruparRepetidos<
  T extends Pick<Notification, 'id' | 'source' | 'type' | 'title' | 'url' | 'organization'>,
>(avisos: readonly T[]): GrupoDeRepetidos<T>[] {
  const grupos = new Map<string, GrupoDeRepetidos<T>>();
  for (const n of avisos) {
    const clave = JSON.stringify([
      n.source,
      n.type ?? '',
      n.organization ?? '',
      n.url ? '' : n.title,
      n.url ?? '',
    ]);
    const grupo = grupos.get(clave);
    if (grupo) grupo.avisos.push(n);
    else grupos.set(clave, { id: n.id, avisos: [n] });
  }
  return [...grupos.values()];
}

/** Los avisos sin leer de cada producto: el número de la esquina de su tesela. */
export function sinLeerPorProducto(
  avisos: readonly Pick<Notification, 'source' | 'read'>[],
): Record<string, number> {
  const cuenta: Record<string, number> = {};
  for (const n of avisos) if (!n.read) cuenta[n.source] = (cuenta[n.source] ?? 0) + 1;
  return cuenta;
}
