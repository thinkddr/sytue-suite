/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que este navegador recuerda de Notepads, por persona: lo último abierto (los
 * «Recientes» de «Ir a»), dónde están sus plantillas, qué cuadernos mira como tablero, lo
 * último que ha buscado, sus favoritos, los plegados, el orden de cada cuaderno, el tamaño
 * del texto y el bloqueo por inactividad. Son de quien mira y de este aparato; Fyne guarda
 * lo mismo, con la misma forma, en su almacén por persona (recuerdos.go).
 *
 * Solo lugares, títulos y ajustes, y NUNCA de una nota cifrada: su título es parte de lo que
 * la clave protege, y esto se guarda en claro. De un cuaderno cifrado se recuerda el cuaderno.
 */
import { plegar } from '@sytue/i18n';

/** Lo último abierto: una nota, o un cuaderno (sin `nota`). */
export interface Reciente {
  cuaderno: string;
  nota?: string;
  titulo: string;
}

/** Cuántos se guardan, y cuántos se enseñan sin escribir nada. */
export const TOPE_RECIENTES = 20;
export const RECIENTES_EN_IR_A = 8;

function leer<X>(clave: string, vacio: X, vale: (v: unknown) => v is X): X {
  try {
    const v: unknown = JSON.parse(localStorage.getItem(clave) ?? 'null');
    return vale(v) ? v : vacio;
  } catch {
    return vacio;
  }
}

function guardar(clave: string, valor: unknown): void {
  try {
    localStorage.setItem(clave, JSON.stringify(valor));
  } catch {
    // Sin almacenamiento vale para esta sesión.
  }
}

const esLista = (v: unknown): v is Reciente[] =>
  Array.isArray(v) &&
  v.every(
    (x: Partial<Reciente> | null) =>
      !!x &&
      typeof x.cuaderno === 'string' &&
      typeof x.titulo === 'string' &&
      (x.nota === undefined || typeof x.nota === 'string'),
  );
const esMapa = (v: unknown): v is Record<string, string> =>
  !!v &&
  typeof v === 'object' &&
  !Array.isArray(v) &&
  Object.values(v).every((x) => typeof x === 'string');

const esListaDeTextos = (v: unknown): v is string[] =>
  Array.isArray(v) && v.every((x) => typeof x === 'string');

type Que =
  | 'recientes'
  | 'plantillas'
  | 'tableros'
  | 'busquedas'
  | 'favoritos'
  | 'texto'
  | 'autobloqueo'
  | 'plegados'
  | 'ordenes';
const clave = (userId: string, que: Que) => `sytue.notes.${userId}.${que}`;

const mismo = (a: Reciente, b: Reciente) => a.cuaderno === b.cuaderno && a.nota === b.nota;

export const leerRecientes = (userId: string) => leer(clave(userId, 'recientes'), [], esLista);

/** `lista` con `r` el primero, sin repetirlo y sin pasar del tope. */
export function conReciente(lista: readonly Reciente[], r: Reciente): Reciente[] {
  return [r, ...lista.filter((x) => !mismo(x, r))].slice(0, TOPE_RECIENTES);
}

export function anotarReciente(userId: string, r: Reciente): Reciente[] {
  const lista = conReciente(leerRecientes(userId), r);
  guardar(clave(userId, 'recientes'), lista);
  return lista;
}

export const leerPlantillas = (userId: string) => leer(clave(userId, 'plantillas'), [], esLista);

/**
 * Las plantillas propias que se conocen, puestas al día con las del cuaderno que se acaba de
 * leer: las suyas son las que tenga marcadas AHORA, y las de los demás se quedan.
 */
export function plantillasAlDia(
  sabidas: readonly Reciente[],
  cuaderno: string,
  suyas: readonly Reciente[],
): Reciente[] {
  return [...sabidas.filter((p) => p.cuaderno !== cuaderno), ...suyas];
}

export const guardarPlantillas = (userId: string, lista: readonly Reciente[]): void =>
  guardar(clave(userId, 'plantillas'), lista);

/** Qué etiqueta reparte en columnas cada cuaderno que se mira como tablero. */
export const leerTableros = (userId: string) =>
  leer<Record<string, string>>(clave(userId, 'tableros'), {}, esMapa);

export function anotarTablero(
  userId: string,
  cuaderno: string,
  etiqueta: string | null,
): Record<string, string> {
  const { [cuaderno]: _previa, ...resto } = leerTableros(userId);
  const mapa = etiqueta ? { ...resto, [cuaderno]: etiqueta } : resto;
  guardar(clave(userId, 'tableros'), mapa);
  return mapa;
}

// --- Búsquedas recientes ----------------------------------------------------

export const TOPE_BUSQUEDAS = 8;

export const leerBusquedas = (userId: string) =>
  leer<string[]>(clave(userId, 'busquedas'), [], esListaDeTextos).slice(0, TOPE_BUSQUEDAS);

/** `lista` con `q` la primera; repetida es la misma sin mirar tildes ni mayúsculas. */
export function conBusqueda(lista: readonly string[], q: string): string[] {
  const nueva = q.trim();
  return [nueva, ...lista.filter((x) => plegar(x) !== plegar(nueva))].slice(0, TOPE_BUSQUEDAS);
}

export const guardarBusquedas = (userId: string, lista: readonly string[]): void =>
  guardar(clave(userId, 'busquedas'), lista);

// --- Cuadernos: favoritos, plegados y su orden ------------------------------
// Solo ids: el título se busca al pintar, y uno que no está en la lista no se pinta pero
// tampoco se borra (puede estar archivado, o no haber llegado).

export const leerFavoritos = (userId: string) =>
  leer<string[]>(clave(userId, 'favoritos'), [], esListaDeTextos);

export function alternarFavorito(userId: string, cuaderno: string): string[] {
  const antes = leerFavoritos(userId);
  const lista = antes.includes(cuaderno)
    ? antes.filter((x) => x !== cuaderno)
    : [...antes, cuaderno];
  guardar(clave(userId, 'favoritos'), lista);
  return lista;
}

export const leerPlegados = (userId: string): ReadonlySet<string> =>
  new Set(leer<string[]>(clave(userId, 'plegados'), [], esListaDeTextos));

export const guardarPlegados = (userId: string, plegados: ReadonlySet<string>): void =>
  guardar(clave(userId, 'plegados'), [...plegados]);

/** Todos los días del diario comparten un orden. */
export const ORDEN_DEL_DIARIO = 'daily';

export const leerOrdenes = (userId: string) =>
  leer<Record<string, string>>(clave(userId, 'ordenes'), {}, esMapa);

export function anotarOrden(
  userId: string,
  cuaderno: string,
  orden: string,
): Record<string, string> {
  const mapa = { ...leerOrdenes(userId), [cuaderno]: orden };
  guardar(clave(userId, 'ordenes'), mapa);
  return mapa;
}

// --- Ajustes de este aparato ------------------------------------------------

/** Los tamaños del texto de las notas y lo que multiplica cada uno. */
export const TAMANOS_DE_TEXTO = { s: 0.9, m: 1, l: 1.15, xl: 1.3 } as const;
export type TamanoDeTexto = keyof typeof TAMANOS_DE_TEXTO;

export const leerTamano = (userId: string) =>
  leer<TamanoDeTexto>(
    clave(userId, 'texto'),
    'm',
    (v): v is TamanoDeTexto => typeof v === 'string' && Object.hasOwn(TAMANOS_DE_TEXTO, v),
  );

export const guardarTamano = (userId: string, v: TamanoDeTexto): void =>
  guardar(clave(userId, 'texto'), v);

/** Los minutos sin tocar nada tras los que se bloquea un cuaderno cifrado; 0, nunca. */
export const MINUTOS_DE_BLOQUEO = [0, 5, 15, 60] as const;
export type MinutosDeBloqueo = (typeof MINUTOS_DE_BLOQUEO)[number];

export const leerAutobloqueo = (userId: string) =>
  leer<MinutosDeBloqueo>(clave(userId, 'autobloqueo'), 0, (v): v is MinutosDeBloqueo =>
    (MINUTOS_DE_BLOQUEO as readonly unknown[]).includes(v),
  );

export const guardarAutobloqueo = (userId: string, v: MinutosDeBloqueo): void =>
  guardar(clave(userId, 'autobloqueo'), v);

/** Tras el DELETE confirmado, sin tocar las preferencias de otros cuadernos o cuentas. */
export function olvidarRama(userId: string, ids: ReadonlySet<string>) {
  const conservar = (id: string) => !ids.has(id);
  const rec = (r: Reciente) => conservar(r.cuaderno);
  const mapa = (m: Record<string, string>) =>
    Object.fromEntries(Object.entries(m).filter(([id]) => conservar(id)));
  const datos = {
    favoritos: leerFavoritos(userId).filter(conservar),
    recientes: leerRecientes(userId).filter(rec),
    plantillas: leerPlantillas(userId).filter(rec),
    tableros: mapa(leerTableros(userId)),
    ordenes: mapa(leerOrdenes(userId)),
    plegados: [...leerPlegados(userId)].filter(conservar),
  };
  for (const k of Object.keys(datos) as (keyof typeof datos)[]) guardar(clave(userId, k), datos[k]);
  return datos;
}
