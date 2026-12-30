/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo seleccionado es una máscara que todavía no es de ninguna capa: aquí se junta con otra, se
 * invierte, se mueve y se le da a una. Sin selección es `undefined`. Las nativas hacen lo mismo
 * con `apps/nucleo/photos/seleccion`, y los dos pasan los casos de su `testdata/seleccion.json`.
 */
import { EN_EL_MARCO, MAX_PARTES } from './compuestas.js';
import { redondeado, type Punto } from './pincelada.js';
import { camino, costeDeTrazo, redondo } from './pintura.js';
import {
  MAX_PUNTOS_PINCEL,
  recetaVacia,
  trazosDe,
  validaReceta,
  type Mascara,
  type Operacion,
  type Paso,
  type Receta,
} from './receta.js';
import { honduraDe, MAX_HONDO_MASCARA } from './selecciones.js';

export type Seleccionado = Mascara | undefined;

export const MODOS_DE_SELECCION = ['nueva', 'sumar', 'restar', 'cortar'] as const;
export type ModoDeSeleccion = (typeof MODOS_DE_SELECCION)[number];

/** La foto entera. */
export const TODA: Mascara = { tipo: 'compuesta' };

/** ¿Está tal como se hizo, sin nada que se aplique después a todo lo que coge? */
const intacta = ({ tipo: _, trazos: _t, partes: _p, ...resto }: Mascara): boolean =>
  Object.keys(resto).length === 0;

export const esToda = (k: Mascara): boolean =>
  k.tipo === 'compuesta' && !k.partes?.length && intacta(k);

/** ¿Son zonas y pinceladas, sin más? */
const esLisa = (k: Mascara): boolean =>
  k.tipo === 'pincel' && intacta(k) && !!k.trazos?.every(redondo);

const conOp = ({ op: _, oculta: _o, ...k }: Mascara, op?: Operacion): Mascara =>
  op ? { ...k, op } : k;

/** Una más al final de una compuesta, o las dos en una nueva. */
export function conOtra(k: Mascara, nueva: Mascara, op?: Operacion): Mascara {
  const partes = k.partes ?? [];
  if (k.tipo !== 'compuesta' || !intacta(k) || partes.length >= MAX_PARTES) {
    return { tipo: 'compuesta', partes: [conOp(k), conOp(nueva, op)] };
  }
  return { ...k, partes: [...partes, conOp(nueva, op)] };
}

/** La selección con otra: en su lugar, sumada, restada o lo que cogen las dos. */
export function junta(k: Seleccionado, nueva: Mascara, modo: ModoDeSeleccion): Seleccionado {
  if (modo === 'nueva') return conOp(nueva);
  if (!k) return modo === 'sumar' ? conOp(nueva) : undefined;
  if (esToda(k)) {
    if (modo === 'sumar') return k;
    return modo === 'cortar' ? conOp(nueva) : conOtra(k, nueva, 'restar');
  }
  // Las zonas y las pinceladas caben en la misma: así no gasta partes.
  const trazos = nueva.trazos ?? [];
  if (modo !== 'cortar' && esLisa(k) && esLisa(conOp(nueva)) && trazos.every((x) => !x.borrar)) {
    const suyos = modo === 'restar' ? trazos.map((x) => ({ ...x, borrar: true })) : trazos;
    return { ...k, trazos: [...(k.trazos ?? []), ...suyos] };
  }
  return conOtra(k, nueva, modo === 'sumar' ? undefined : modo);
}

/**
 * Una pasada del pincel que afina o difumina lo que ya hay donde cae. Las seguidas son la misma
 * parte.
 */
export function retocada(k: Seleccionado, nueva: Mascara, op: Operacion): Seleccionado {
  if (!k || esToda(k)) return k;
  const ultima = k.partes?.at(-1);
  if (k.tipo === 'compuesta' && intacta(k) && ultima?.op === op && ultima.tipo === 'pincel') {
    const trazos = [...(ultima.trazos ?? []), ...(nueva.trazos ?? [])];
    return { ...k, partes: [...k.partes!.slice(0, -1), { ...ultima, trazos }] };
  }
  return conOtra(k, nueva, op);
}

/** Lo que no estaba; nada, si estaba todo. */
export function invertida(k: Seleccionado): Seleccionado {
  if (!k) return TODA;
  if (esToda(k)) return undefined;
  const { invertida: ya, ...resto } = k;
  return ya ? resto : { ...k, invertida: true };
}

/** Con esos mandos. Lo invertido se cierra antes: si no, crecer sería encoger. */
export function conMandos(k: Mascara, params: Record<string, number>): Mascara {
  const de: Mascara = k.invertida ? { tipo: 'compuesta', partes: [k] } : k;
  return { ...de, params: { ...de.params, ...params } };
}

/** El sitio en el que está si no se ha movido, en una foto de `w` por `h`. */
export const sinMover = (w: number, h: number): Record<string, number> => ({
  x: 0.5,
  y: 0.5,
  ancho: redondeado(w / Math.max(w, h)),
});

/** Movida `d`, en fracciones de la foto, que mide `foto`. */
export function movida(k: Mascara, [dx, dy]: Punto, [w, h]: Punto): Mascara {
  if (esLisa(k)) {
    const trazos = (k.trazos ?? []).map((x) => ({
      ...x,
      puntos: camino(x).map((v, i) => redondeado(v + (i % 2 === 0 ? dx : dy))),
    }));
    if (trazos.every((x) => x.puntos.every((v) => v >= EN_EL_MARCO[0] && v <= EN_EL_MARCO[1])))
      return { ...k, trazos };
  }
  const sitio = k.sitio ?? sinMover(w, h);
  const en = (v: number) => redondeado(Math.min(EN_EL_MARCO[1], Math.max(EN_EL_MARCO[0], v)));
  return { ...k, sitio: { ...sitio, x: en(sitio.x! + dx), y: en(sitio.y! + dy) } };
}

const DE_COLOR: readonly string[] = ['luces', 'color', 'muestra', 'canal', 'banda'];

/** ¿Depende de cómo se ve la foto? */
const miraLaFoto = (k: Mascara): boolean =>
  DE_COLOR.includes(k.tipo) ||
  !!k.params?.refinado ||
  k.op === 'afinar' ||
  !!k.partes?.some(miraLaFoto);

/**
 * La máscara que sale de una selección. Mira la foto sin capas: aclarar lo oscuro no puede hacer
 * que deje de estar cogido.
 */
export const comoMascara = (k: Mascara): Mascara =>
  miraLaFoto(k) ? { ...k, params: { ...k.params, original: 1 } } : k;

/** La capa solo donde está seleccionado, además de donde ya estuviera. */
export function conSeleccion(p: Paso, k: Seleccionado): Paso {
  if (!k || esToda(k)) return p;
  const suya = comoMascara(k);
  const mascara = p.mascara ? junta(p.mascara, suya, 'cortar') : suya;
  return mascara ? { ...p, mascara } : p;
}

/** ¿Cabe en la máscara de una capa que ya tuviera otra? Si no, hay que dejarla en su contorno. */
export const cabeSeleccion = (k: Seleccionado): boolean =>
  !k ||
  (honduraDe(k) < MAX_HONDO_MASCARA &&
    trazosDe(k).reduce((n, x) => n + costeDeTrazo(x), 0) <= MAX_PUNTOS_PINCEL / 2);

/** La receta con esa selección guardada, en el sitio de la que se llamara igual. */
export function conGuardada(r: Receta, nombre: string, mascara: Mascara): Receta {
  const antes = r.selecciones ?? [];
  const i = antes.findIndex((x) => x.nombre === nombre);
  const nueva = { nombre, mascara };
  return { ...r, selecciones: i < 0 ? [...antes, nueva] : antes.with(i, nueva) };
}

/** Con otro nombre; con el de otra, ocupa su sitio. */
export function renombrada(r: Receta, de: string, a: string): Receta {
  const suya = r.selecciones?.find((x) => x.nombre === de);
  if (!suya || de === a) return r;
  const sin = r.selecciones!.filter((x) => x === suya || x.nombre !== a);
  return { ...r, selecciones: sin.map((x) => (x === suya ? { ...x, nombre: a } : x)) };
}

export function sinGuardada({ selecciones = [], ...r }: Receta, nombre: string): Receta {
  const quedan = selecciones.filter((x) => x.nombre !== nombre);
  return quedan.length > 0 ? { ...r, selecciones: quedan } : r;
}

/** Una selección en un fichero, que es una receta con ella sola: así valen las mismas reglas. */
export const enFichero = (nombre: string, mascara: Mascara): string =>
  JSON.stringify(conGuardada(recetaVacia(), nombre, mascara), null, 1);

/** La de un fichero, o `null` si no la hay o no se entiende. */
export function deFichero(texto: string): Mascara | null {
  try {
    const r = JSON.parse(texto) as Receta;
    return validaReceta(r) === null ? (r.selecciones?.[0]?.mascara ?? null) : null;
  } catch {
    return null;
  }
}
