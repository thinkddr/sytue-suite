/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * De lo que está puesto para pintar a lo que queda en la receta: con qué punta, qué lleva el trazo
 * y en qué capa cae. La misma cuenta que `apps/nucleo/photos/pintando`, con los casos de su
 * `testdata/pintando.json`.
 */
import {
  deLaPunta,
  MAX_PUNTAS,
  puntaCanonica,
  type Canal,
  type Manda,
  type Punta,
} from './pintura.js';
import { redondeado, type Punto } from './pincelada.js';
import {
  esCapa,
  esDeRetoque,
  type Mascara,
  type Mezcla,
  type Paso,
  type Receta,
  type Trazo,
} from './receta.js';
import { comoMascara, conOtra, conSeleccion, esToda, type Seleccionado } from './seleccion.js';
import { anyadida, conSuelta, sitioDe, sueltasDe } from './sueltas.js';

/** Lo que está puesto para pintar, además del pincel que se ha cogido. */
export interface Mandos {
  radio: number;
  dureza: number;
  opacidad: number;
  flujo: number;
  /** El tamaño sigue a la presión del lápiz, diga lo que diga el pincel. */
  presion: boolean;
  mojado: boolean;
  /** Píxel a píxel, sin suavizar el borde. */
  pixel: boolean;
  /** Lo que se gira la punta, en grados. */
  giro: number;
  /** Los ejes en los que se repite; 0 es ninguno. */
  simetria: number;
  espejo: boolean;
  centro: Punto;
  angulo: number;
}

/** Lo de los que pintan. */
export interface DeColor {
  color: readonly [number, number, number];
  mezcla?: Mezcla | undefined;
  /** Solo donde ya hay pintura. */
  protege?: boolean;
  /** Qué lleva la brocha al empezar cada trazo; sin ella, es un pincel. */
  brocha?: Brocha;
  arrastra?: number;
  ryb?: boolean;
  debajo?: boolean;
}

/** Lo de los que miran la foto, y solo cogen lo que se parece a lo que tienen debajo. */
export interface DeParecido {
  tolerancia: number;
  /** A lo que tienen debajo en cada sitio, y no solo donde empezaron. */
  continuo: boolean;
  /** Solo lo que está junto. */
  unido: boolean;
}

export const BROCHAS = { cargada: 1, limpia: 2, sigue: 3 } as const;
export type Brocha = (typeof BROCHAS)[keyof typeof BROCHAS];

/** Un trazo sin por dónde pasa. */
export type SinCamino = Omit<Trazo, 'puntos' | 'linea' | 'alcance' | 'canales' | 'punta'>;

/** Con esos números, menos los que valen lo que se da por puesto. */
const menosLos = (
  si: Readonly<Record<string, number>>,
  params: Record<string, number>,
): Record<string, number> =>
  Object.fromEntries(
    Object.entries(params)
      .map(([p, v]) => [p, redondeado(v)] as const)
      .filter(([p, v]) => v !== (si[p] ?? 0)),
  );

/** Unos grados, de -180 a 180. */
export const enVuelta = (g: number): number => g - 360 * Math.round(g / 360);

/**
 * El pincel que se ha cogido, con lo que se le haya cambiado; `null` si se queda en el redondo de
 * siempre.
 */
export function puntaCon(punta: Punta, m: Mandos): Punta | null {
  const { params, varia = [], mojado, ...resto } = punta;
  const q: Record<string, number> = { ...params, flujo: m.flujo };
  if (m.pixel) q.pixel = 1;
  if (m.pixel && !punta.dibujos?.length) q.cuadrada = 1;
  if (m.giro) q.angulo = enVuelta((q.angulo ?? 0) + m.giro);
  if (!m.mojado) q.mojado = 0;
  else if (!mojado?.length) q.mojado = 1;
  const varian = m.presion
    ? [...varia.filter((v) => v.que !== 'tamanyo'), { que: 'tamanyo', con: 'presion', cuanto: 1 }]
    : varia;
  const suyos = menosLos({ flujo: 1, acumula: 1, redondez: 1, texescala: 1 }, q);
  const con = {
    ...resto,
    ...(Object.keys(suyos).length > 0 ? { params: suyos } : {}),
    ...(varian.length > 0 ? { varia: varian } : {}),
    ...(m.mojado && mojado?.length ? { mojado } : {}),
  } as Punta;
  return puntaCanonica(con) === '{}' ? null : con;
}

/** Lo que marcan de la mano los que no son un canal. */
const SIN_CANAL: readonly Manda[] = ['azar', 'direccion', 'ciclo', 'distancia'];

/** Lo que hay que apuntar de la mano para pintar con ella. */
export function canalesDe(punta: Punta | null): Canal[] {
  const todas = punta ? [punta, ...(punta.otras ?? [])] : [];
  const canales = todas
    .flatMap((p) => p.varia ?? [])
    .filter((v) => v.cuanto > 0 && !SIN_CANAL.includes(v.con))
    .map((v) => (v.con === 'lentitud' ? 'velocidad' : (v.con as Canal)));
  return [...new Set(canales)].sort();
}

/** El trazo que sale de los mandos, a falta de por dónde pasa. */
export function trazoCon(m: Mandos, mas: Partial<DeColor & DeParecido> = {}): SinCamino {
  const { color, brocha = 0, tolerancia } = mas;
  const params: Record<string, number> = { opacidad: m.opacidad };
  if (m.simetria > 0) {
    params.simetria = m.simetria;
    params.espejo = Number(m.espejo);
    params.sangulo = m.angulo;
    [params.sx, params.sy] = m.centro;
  }
  if (color) {
    [params.r, params.g, params.b] = color;
    params.protege = Number(mas.protege ?? false);
  }
  if (brocha > 0) {
    params.brocha = brocha;
    params.arrastra = mas.arrastra ?? 0;
    params.ryb = Number(mas.ryb ?? false);
    params.debajo = Number(mas.debajo ?? false);
  }
  if (tolerancia !== undefined) {
    params.continuo = Number(mas.continuo ?? false);
    params.suelto = Number(!(mas.unido ?? true));
  }
  const suyos = menosLos({ opacidad: 1, sx: 0.5, sy: 0.5 }, params);
  // Que mire la foto es llevarla, aunque sea cero.
  if (tolerancia !== undefined) suyos.tolerancia = redondeado(tolerancia);
  return {
    radio: redondeado(m.radio),
    dureza: redondeado(m.dureza),
    ...(Object.keys(suyos).length > 0 ? { params: suyos } : {}),
    ...(mas.mezcla ? { mezcla: mas.mezcla } : {}),
  };
}

/** Lo que tienen trazos y las puntas con las que se dieron: una capa de pintura o un pincel. */
type ConTrazos = Pick<Mascara, 'trazos' | 'puntas'>;

/** Con un trazo más; `null` si no le cabe otra punta. */
function conUno<V extends ConTrazos>(de: V, t: Trazo, punta: Punta | null): V | null {
  const { trazos = [], puntas = [] } = de;
  if (!punta) return { ...de, trazos: [...trazos, t] };
  const clave = puntaCanonica(punta);
  const i = puntas.findIndex((p) => puntaCanonica(p) === clave);
  if (i < 0 && puntas.length >= MAX_PUNTAS) return null;
  return {
    ...de,
    trazos: [...trazos, { ...t, punta: i < 0 ? puntas.length + 1 : i + 1 }],
    puntas: i < 0 ? [...puntas, punta] : puntas,
  };
}

/** Lo mismo en el pincel de una máscara, que si está recortada es la primera de sus partes. */
function enSuPincel(k: Mascara, t: Trazo, punta: Punta | null): Mascara | null {
  if (k.tipo !== 'compuesta') return conUno(k, t, punta);
  const una = conUno(k.partes![0]!, t, punta);
  return una && { ...k, partes: k.partes!.with(0, una) };
}

/**
 * La capa con un trazo más: pintado, si es de pintura, o en el pincel que dice dónde se nota.
 * `null` si no le cabe la punta.
 */
export function conTrazoMas(p: Paso, t: Trazo, punta: Punta | null): Paso | null {
  return p.tipo === 'pintura' ? conUno(p, t, punta) : enSuMascara(p, t, punta);
}

/** Lo mismo, siempre en el pincel que dice dónde se nota: el de una capa de pintura también. */
export function enSuMascara(p: Paso, t: Trazo, punta: Punta | null): Paso | null {
  const mascara = enSuPincel(p.mascara ?? { tipo: 'pincel' }, t, punta);
  return mascara && { ...p, mascara };
}

/** Una máscara sin lo que se ha pintado en ella: si son iguales, se puede seguir en la misma. */
const sinPintar = (k: Mascara): string => {
  const { trazos: _, puntas: _p, partes, ...resto } = k;
  const una = partes?.[0];
  const quedan = una ? [sinPintar(una), ...partes.slice(1)] : [];
  return JSON.stringify([Object.entries(resto).sort(([a], [b]) => (a < b ? -1 : 1)), quedan]);
};

/** ¿Se puede seguir pintando en `p` lo que se empezaría en `nueva`? La opacidad es de lo pintado. */
export function mismaCapa(p: Paso, nueva: Paso): boolean {
  if (p.tipo !== nueva.tipo || p.bloqueo || p.mezcla !== nueva.mezcla) return false;
  if (p.tipo === 'pintura') {
    // Sin nada seleccionado se sigue en la que sea; con algo, en la que se recortó igual.
    return !nueva.mascara || JSON.stringify(p.mascara) === JSON.stringify(nueva.mascara);
  }
  const suyos = ({ params, puntos, edicion }: Paso) => {
    const { opacidad: _, ...q } = params ?? {};
    const orden = Object.entries(q).sort(([a], [b]) => (a < b ? -1 : 1));
    return JSON.stringify([orden, puntos ?? [], edicion ?? null]);
  };
  const [k, otra] = [p.mascara, nueva.mascara];
  return suyos(p) === suyos(nueva) && !!k && !!otra && sinPintar(k) === sinPintar(otra);
}

/**
 * La capa sin lo que tapa ese trazo: lo borra, si es de pintura; de las demás quita dónde se
 * notan. Con algo seleccionado, solo ahí. `null` si no le cabe.
 */
export function sinLoDe(
  p: Paso,
  t: Trazo,
  punta: Punta | null,
  seleccion: Seleccionado,
): Paso | null {
  const corte = seleccion && !esToda(seleccion) ? comoMascara(seleccion) : undefined;
  // Lo que mira la foto lo sabe hacer una máscara, y no un trazo de los que pintan.
  if (p.tipo === 'pintura' && !corte && t.params?.tolerancia === undefined) {
    return conUno(p, { ...t, borrar: true }, punta);
  }
  const mascara = menosEse(p.mascara, t, punta, corte);
  return mascara && { ...p, mascara };
}

function menosEse(
  k: Mascara | undefined,
  t: Trazo,
  punta: Punta | null,
  corte: Mascara | undefined,
): Mascara | null {
  if (k?.tipo === 'pincel' && !corte) {
    return conUno(k, k.invertida ? t : { ...t, borrar: true }, punta);
  }
  const pincel: Mascara = { tipo: 'pincel', trazos: [] };
  const vacia: Mascara = corte
    ? { tipo: 'compuesta', partes: [pincel, { ...corte, op: 'cortar' }] }
    : pincel;
  if (!k) return enSuPincel({ ...vacia, invertida: true }, t, punta);
  if (k.invertida && sinPintar(k) === sinPintar({ ...vacia, invertida: true })) {
    return enSuPincel(k, t, punta);
  }
  const ultima = k.partes?.at(-1);
  if (ultima && !k.invertida && sinPintar(ultima) === sinPintar({ ...vacia, op: 'restar' })) {
    const con = enSuPincel(ultima, t, punta);
    return con && { ...k, partes: k.partes!.with(-1, con) };
  }
  const nueva = enSuPincel(vacia, t, punta);
  return nueva && conOtra(k, nueva, 'restar');
}

/** La capa que borra la foto: lo que haya debajo, donde se pinte. */
export const BORRADOR: Paso = {
  tipo: 'relleno',
  params: { opacidad: 1, r: 0, g: 0, b: 0 },
  mezcla: 'borrar',
};

export const esBorrador = (p: Paso): boolean => p.tipo === 'relleno' && p.mezcla === 'borrar';

/** La que cambia de color lo que hay, con su luz y con lo vivo que era. */
export const deOtroColor = ([r, g, b]: readonly [number, number, number]): Paso => ({
  tipo: 'relleno',
  params: { opacidad: 1, r, g, b },
  mezcla: 'tono',
});

/** La que deja ver cómo estaba la foto. */
export const comoEstaba = (edicion: readonly Paso[]): Paso => ({
  tipo: 'antes',
  params: { opacidad: 1 },
  ...(edicion.length > 0 ? { edicion: [...edicion] } : {}),
});

// ── Las herramientas ────────────────────────────────────────────────────────

export const DE_PINTAR = ['pintar', 'borrar', 'bote', 'pincel'] as const;
export type DePintar = (typeof DE_PINTAR)[number];

/** Los modos de pintar y de borrar, por su sitio en la lista. */
export const PINTAR = { pincel: 0, pixeles: 1, mezclar: 2, color: 3 } as const;
export const BORRAR = { goma: 0, fondo: 1, toque: 2, antes: 3 } as const;
/** Lo que hace Alt pintando píxeles, y de qué pinta el pincel de deshacer. */
export const ALTERNA = { borrar: 0, fondo: 1, antes: 2 } as const;
export const ANTES = { original: 0, abierta: 1, fijada: 2 } as const;
/** Qué mira un bote: la capa, lo que se ve hasta ella o todo. */
export const MIRA = { capa: 0, hasta: 1, todo: 2 } as const;

/** Cómo se usa una herramienta. Son todo números, como los parámetros de una capa. */
export type Opciones = Readonly<Record<string, number>>;

/** Las que no dice el pincel, como están al empezar. */
export const DE_ENTRADA: Opciones = {
  modo: 0,
  opacidad: 1,
  flujo: 1,
  /** El sitio en la lista de los de fusión. */
  mezcla: 0,
  presion: 0,
  mojado: 0,
  giro: 0,
  protege: 0,
  estabiliza: 0,
  /** Cuánto, de 0 a 1: la cuerda o la ventana. */
  cuanto: 0.3,
  simetria: 0,
  espejo: 0,
  sangulo: 0,
  sx: 0.5,
  sy: 0.5,
  /** Los ejes no se pueden mover. */
  fija: 0,
  carga: 1,
  limpia: 1,
  arrastra: 0.6,
  ryb: 0,
  debajo: 0,
  tolerancia: 0.12,
  continuo: 0,
  unido: 1,
  mira: MIRA.todo,
  alterna: ALTERNA.borrar,
  antes: ANTES.original,
};

/** El modo del estabilizador y lo que mide: la cuerda, en partes de la foto, o cuántos sitios. */
export const estabilizadorDe = (op: Opciones): readonly [modo: number, largo: number] => [
  op.estabiliza!,
  op.estabiliza === 1 ? op.cuanto! * 0.1 : 1 + Math.round(op.cuanto! * 40),
];

/** Lo que está puesto y no es un número de los de la herramienta. */
export interface Puesto {
  punta: Punta;
  radio: number;
  dureza: number;
  color: readonly [number, number, number];
  /** El de fondo. */
  otro: readonly [number, number, number];
  mezcla?: Mezcla | undefined;
  /** Los pasos a los que vuelve el pincel de deshacer. */
  edicion: readonly Paso[];
}

/** Lo que hace un gesto: qué lleva el trazo, con qué punta y en qué capa cae. */
export interface Obra {
  trazo: SinCamino;
  punta: Punta | null;
  /** La que estrena, si no puede seguir en la elegida. */
  capa: Paso;
  /** Se lo quita a la elegida, si la hay. */
  quita: boolean;
}

export const mandosCon = (
  h: DePintar,
  op: Opciones,
  { radio, dureza }: Pick<Puesto, 'radio' | 'dureza'>,
): Mandos => ({
  radio,
  dureza,
  opacidad: op.opacidad!,
  flujo: op.flujo!,
  presion: op.presion !== 0,
  mojado: op.mojado !== 0,
  pixel: h === 'pintar' && op.modo === PINTAR.pixeles,
  giro: op.giro!,
  simetria: op.simetria!,
  espejo: op.espejo !== 0,
  centro: [op.sx!, op.sy!],
  angulo: op.sangulo!,
});

/** Las opciones que pone un pincel al cogerlo: las suyas, y ninguna de las que se le habían cambiado al otro. */
export const alCogerlo = (p: Punta): Partial<Opciones> => ({
  flujo: deLaPunta(p, 'flujo'),
  mojado: p.mojado?.length ? 1 : deLaPunta(p, 'mojado'),
  presion: 0,
  giro: 0,
});

/** El pincel que se ha cogido como está ahora, con lo que se le haya cambiado al usarlo. */
export const comoEsta = (punta: Punta, op: Opciones): Punta =>
  puntaCon(punta, mandosCon('borrar', op, { radio: 0, dureza: 0 })) ?? {};

/** ¿Va por zonas del mismo color, y no por donde pasa la mano? */
export const esDeUnToque = (h: DePintar, op: Opciones): boolean =>
  h === 'bote' || (h === 'borrar' && op.modo === BORRAR.toque);

/** Una capa que se nota donde se pinte. */
const donde = (p: Paso): Paso => ({ ...p, mascara: { tipo: 'pincel', trazos: [] } });

/** `alterna`: con Alt, que pintando píxeles hace otra cosa. */
export function obraDe(
  h: Exclude<DePintar, 'pincel'>,
  op: Opciones,
  q: Puesto,
  alterna = false,
): Obra {
  const toque = esDeUnToque(h, op);
  const mandos = mandosCon(h, op, q);
  const m = toque ? { ...mandos, radio: 0, dureza: 0, simetria: 0 } : mandos;
  const punta = toque ? null : puntaCon(q.punta, m);
  const parecido = {
    tolerancia: op.tolerancia!,
    continuo: op.continuo !== 0,
    unido: op.unido !== 0,
  };
  const borrador: Obra = { trazo: trazoCon(m), punta, capa: donde(BORRADOR), quita: true };
  const deAntes: Obra = {
    trazo: trazoCon(m),
    punta,
    capa: donde(comoEstaba(q.edicion)),
    quita: false,
  };
  if (h === 'borrar') {
    if (op.modo === BORRAR.antes) return deAntes;
    return op.modo === BORRAR.fondo ? { ...borrador, trazo: trazoCon(m, parecido) } : borrador;
  }
  if (h === 'pintar' && op.modo === PINTAR.color) {
    const capa = donde(deOtroColor(q.color));
    return { trazo: trazoCon(m, parecido), punta, capa, quita: false };
  }
  const otra = alterna && m.pixel;
  if (otra && op.alterna === ALTERNA.borrar) return borrador;
  if (otra && op.alterna === ALTERNA.antes) return deAntes;
  const mezcla: Partial<DeColor> =
    h === 'pintar' && op.modo === PINTAR.mezclar
      ? {
          brocha: op.carga ? BROCHAS.cargada : op.limpia ? BROCHAS.limpia : BROCHAS.sigue,
          arrastra: op.arrastra!,
          ryb: op.ryb !== 0,
          debajo: op.debajo !== 0,
        }
      : {};
  return {
    trazo: trazoCon(m, {
      color: otra ? q.otro : q.color,
      mezcla: q.mezcla,
      protege: op.protege !== 0,
      ...mezcla,
    }),
    punta,
    capa: { tipo: 'pintura', params: { opacidad: 1 } },
    quita: false,
  };
}

/** Lo del pincel de ajuste: dónde se nota `capa`, o con `borrar`, dónde deja de notarse. */
export function obraDeAjuste(capa: Paso, op: Opciones, q: Puesto, borrar: boolean): Obra {
  const m = mandosCon('pincel', op, q);
  return {
    trazo: { ...trazoCon(m), ...(borrar ? { borrar } : {}) },
    punta: puntaCon(q.punta, m),
    capa: donde(capa),
    quita: false,
  };
}

/** Por qué no se ha podido: la capa está bloqueada, o no le cabe otra punta. */
export type Fallo = 'bloqueada' | 'llena';

/**
 * La receta con ese trazo, en la capa elegida o en una nueva encima de ella, y cuál es. Con algo
 * seleccionado, solo ahí.
 */
export function pintado(
  r: Receta,
  n: number | null,
  { capa, punta, quita }: Obra,
  t: Trazo,
  seleccion: Seleccionado,
): readonly [Receta, number] | Fallo {
  const suya = n === null ? null : (sueltasDe(r)[n]?.paso ?? null);
  const nueva = conSeleccion(capa, seleccion);
  if (suya && mismaCapa(suya, nueva)) {
    const con = conTrazoMas(suya, t, punta);
    if (con) return [conSuelta(r, n!, () => con), n!];
  } else if (quita && suya && esCapa(suya) && !esDeRetoque(suya) && !esBorrador(suya)) {
    if (suya.bloqueo) return 'bloqueada';
    const con = sinLoDe(suya, t, punta, seleccion);
    return con ? [conSuelta(r, n!, () => con), n!] : 'llena';
  }
  const paso = conTrazoMas(nueva, t, punta)!;
  const con = anyadida(r, paso, n);
  return [con, sitioDe(con, paso)!];
}
