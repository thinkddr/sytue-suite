/* SPDX-License-Identifier: Apache-2.0 */
/**
 * Lo que Rooms recuerda en ESTE navegador para quien ha entrado: preferencias, recordatorios,
 * respuestas guardadas. No sale de aquí. La cuenta va en la clave para que dos personas en
 * el mismo equipo no se vean lo suyo (`sesion.PorPersona` en Fyne).
 */
import { useSyncExternalStore } from 'preact/compat';

const PREFIJO = 'sytue-rooms:';
let duena = '';
const oyentes = new Set<() => void>();
/** Lo leído ya en objeto: `useLocal` necesita la MISMA referencia mientras no cambie. */
const leido = new Map<string, unknown>();

/** Dice de quién es lo que se lee y escribe. Se llama al montar la app. */
export function duenaDeLocal(sub: string): void {
  if (sub === duena) return;
  duena = sub;
  leido.clear();
  avisar();
}

const claveDe = (nombre: string): string => `${PREFIJO}${nombre}:${duena}`;

/** Lo guardado, o `defecto` si no hay, no se puede leer o está roto. */
export function leerLocal<V>(nombre: string, defecto: V): V {
  const clave = claveDe(nombre);
  if (leido.has(clave)) return leido.get(clave) as V;
  let v = defecto;
  try {
    const crudo = localStorage.getItem(clave);
    if (crudo !== null) v = JSON.parse(crudo) as V;
  } catch {
    // Sin almacén o con basura: el defecto.
  }
  leido.set(clave, v);
  return v;
}

export function ponerLocal(nombre: string, valor: unknown): void {
  const clave = claveDe(nombre);
  leido.set(clave, valor);
  try {
    localStorage.setItem(clave, JSON.stringify(valor));
  } catch {
    // Modo privado o cuota: vale lo que dure la pestaña.
  }
  avisar();
}

function avisar(): void {
  for (const f of oyentes) f();
}

/** Otra pestaña también cambia lo guardado: aquí se olvida lo leído y se repinta. */
function deOtraPestana(e: StorageEvent): void {
  if (e.key !== null && !e.key.startsWith(PREFIJO)) return;
  leido.clear();
  avisar();
}

function suscribir(f: () => void): () => void {
  if (oyentes.size === 0) window.addEventListener('storage', deOtraPestana);
  oyentes.add(f);
  return () => {
    oyentes.delete(f);
    if (oyentes.size === 0) window.removeEventListener('storage', deOtraPestana);
  };
}

/** Lo guardado, repintando cuando cambia. `defecto` tiene que ser estable. */
export function useLocal<V>(nombre: string, defecto: V): [V, (v: V) => void] {
  const v = useSyncExternalStore(suscribir, () => leerLocal(nombre, defecto));
  return [v, (n) => ponerLocal(nombre, n)];
}
