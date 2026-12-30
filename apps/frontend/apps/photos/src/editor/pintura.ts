/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Pintar: lo mismo que `apps/nucleo/photos/model/pintura.go`, donde se cuenta qué es cada cosa.
 * Aquí se comprueba, se cuenta lo que ocupa y se nombra; pintarlo, lo pinta el núcleo de Go.
 */
import {
  cadena,
  COLOR,
  curva,
  fijo6,
  numero,
  numerosDe,
  objeto,
  paramsDe,
  primero,
  validaParams,
  varios,
  type Limites,
} from './compuestas.js';
import type { Mezcla, Paso, Trazo } from './receta.js';

/** Lo que hacía la mano en cada punto de un trazo, de 0 a 1. */
export const CANALES_DE_TRAZO = [
  'presion',
  'velocidad',
  'inclinacion',
  'angulo',
  'rotacion',
  'rueda',
] as const;
export type Canal = (typeof CANALES_DE_TRAZO)[number];

/** Lo que puede cambiar a lo largo de un trazo… */
export const CAMBIA_DE_PUNTA = [
  'tamanyo',
  'acumula',
  'dureza',
  'flujo',
  'redondez',
  'angulo',
  'x',
  'y',
  'tono',
  'saturacion',
  'luz',
  'dibujo',
] as const;
/** … y con qué: los canales, y lo que se sabe sin ellos. */
export const MANDAN_EN_PUNTA = [
  'azar',
  'presion',
  'velocidad',
  'lentitud',
  'inclinacion',
  'angulo',
  'rotacion',
  'rueda',
  'direccion',
  'ciclo',
  'distancia',
] as const;
export type Cambia = (typeof CAMBIA_DE_PUNTA)[number];
export type Manda = (typeof MANDAN_EN_PUNTA)[number];

export const MAX_PUNTAS = 24;
export const MAX_DIBUJOS = 12;
export const MAX_OTRAS = 4;
export const MAX_LADO_PUNTA = 128;
export const MAX_BYTES_PUNTA = (MAX_LADO_PUNTA * MAX_LADO_PUNTA) / 2;
const MAX_SERIE = 32;

/** Los bytes que ocupan lo que un punto de pincel, y lo que cuestan un trazo y una punta. */
const BYTES_POR_PUNTO = 10;
const PUNTOS_POR_TRAZO = 6;
const PUNTOS_POR_PUNTA = 8;

/** Con qué se pinta. Lo que falta de `params` vale lo que diga `deLaPunta`. */
export interface Punta {
  params?: Record<string, number>;
  /** Las formas que posa; sin ninguna, un círculo o un cuadrado. */
  dibujos?: readonly Dibujo[];
  varia?: readonly Variacion[];
  /** La curva del borde mojado: de lo que tapa el trazo a lo que se ve. */
  mojado?: readonly number[];
  /** El papel. */
  textura?: Dibujo;
  /** Cómo cae una de las de dentro sobre la que la lleva. */
  mezcla?: Mezcla;
  otras?: readonly Punta[];
}

/** O es de serie, o lleva sus píxeles en base64, a cuatro bits por canal. */
export interface Dibujo {
  serie?: string;
  ancho?: number;
  alto?: number;
  pix?: string;
  color?: boolean;
}

export interface Variacion {
  que: Cambia;
  con: Manda;
  cuanto: number;
  curva?: readonly number[];
}

/** Lo que un trazo puede llevar además de sus puntos, y solo sabe pintar el núcleo. */
export interface MasDeUnTrazo {
  /** Los puntos apretados, en vez de `puntos`: dos bytes por número. */
  linea?: string;
  /** A cuántas fotos de la suya llegan; sin él, a una. */
  alcance?: number;
  /** Un byte por punto. */
  canales?: Partial<Record<Canal, string>>;
  /** Con cuál de las que hay al lado, desde la 1. */
  punta?: number;
  params?: Record<string, number>;
  mezcla?: Mezcla;
}

export const RANGOS_DE_PUNTA: Limites = {
  cuadrada: [0, 1],
  separa: [0, 10],
  acumula: [0, 1],
  flujo: [0, 1],
  redondez: [0.01, 1],
  angulo: [-180, 180],
  pixel: [0, 1],
  mojado: [0, 1],
  texmodo: [0, 2],
  texescala: [0.05, 10],
  texinvertida: [0, 1],
  interpola: [0, 1],
};
export const RANGOS_DE_PUNTA_DENTRO: Limites = {
  ...RANGOS_DE_PUNTA,
  escala: [0.05, 10],
  dureza: [0, 1],
  mismopaso: [0, 1],
  detras: [0, 1],
};
export const SI_FALTA_EN_PUNTA: Readonly<Record<string, number>> = {
  acumula: 1,
  flujo: 1,
  redondez: 1,
  texescala: 1,
  escala: 1,
};
export const deLaPunta = (p: Punta, nombre: string): number =>
  p.params?.[nombre] ?? SI_FALTA_EN_PUNTA[nombre] ?? 0;

export const MAX_SIMETRIA = 16;
/** Los de una pincelada que decide dónde se nota algo… */
export const DE_TRAZO: Limites = {
  opacidad: [0, 1],
  simetria: [0, MAX_SIMETRIA],
  espejo: [0, 1],
  sx: [-1, 2],
  sy: [-1, 2],
  sangulo: [-180, 180],
  tolerancia: [0, 1],
  continuo: [0, 1],
  suelto: [0, 1],
};
/** … y los de una que pinta. */
export const DE_PINTURA: Limites = {
  ...DE_TRAZO,
  ...COLOR,
  protege: [0, 1],
  brocha: [0, 3],
  arrastra: [0, 1],
  ryb: [0, 1],
  debajo: [0, 1],
};

// ── Los bytes ───────────────────────────────────────────────────────────────

/** Lo que dicen unos bytes en base64; `null` si están escritos de otra manera. */
export function enBytes(s: string): Uint8Array<ArrayBuffer> | null {
  try {
    const b = atob(s);
    // Los mismos escritos de dos maneras serían dos huellas.
    return btoa(b) === s ? Uint8Array.from(b, (c) => c.charCodeAt(0)) : null;
  } catch {
    return null;
  }
}

export function enBase64(b: Uint8Array): string {
  let s = '';
  for (let i = 0; i < b.length; i += 4096) s += String.fromCharCode(...b.subarray(i, i + 4096));
  return btoa(s);
}

/** Cuántos bytes hay en un texto en base64 bien escrito. */
const largoDe = (s = ''): number =>
  (s.length / 4) * 3 - (s.endsWith('==') ? 2 : s.endsWith('=') ? 1 : 0);

/** Hasta dónde llega un lienzo, en veces lo que mide la foto. */
export const MAX_ALCANCE = 40;

/**
 * Los puntos de un camino en la mitad de lo que ocupan escritos, repartidos entre `alcance` fotos
 * antes de la de partida y otras tantas después: una, salvo en un lienzo mucho mayor que ella.
 */
export function apretada(puntos: readonly number[]): Pick<Trazo, 'linea' | 'alcance'> {
  let lejos = 1;
  for (const v of puntos) lejos = Math.max(lejos, Math.ceil(-v), Math.ceil(v - 1));
  lejos = Math.min(lejos, MAX_ALCANCE);
  const b = new Uint8Array(2 * puntos.length);
  for (const [i, v] of puntos.entries()) {
    const n = Math.round(Math.min(1, Math.max(0, (v + lejos) / (1 + 2 * lejos))) * 65535);
    b[2 * i] = n >> 8;
    b[2 * i + 1] = n & 255;
  }
  return { linea: enBase64(b), ...(lejos > 1 ? { alcance: lejos } : {}) };
}

/** Los puntos por los que pasa un trazo, por parejas, se hayan guardado como se hayan guardado. */
export function camino(t: Trazo): readonly number[] {
  if (t.linea === undefined) return t.puntos ?? [];
  const b = enBytes(t.linea) ?? new Uint8Array();
  const { alcance: lejos = 1 } = t;
  return Array.from(
    { length: b.length >> 1 },
    (_, i) => -lejos + ((1 + 2 * lejos) * (b[2 * i]! * 256 + b[2 * i + 1]!)) / 65535,
  );
}

/** ¿Es una pincelada de las de siempre, que sabe dar esta página? */
export const llano = (t: Trazo): boolean =>
  t.linea === undefined && !t.alcance && !t.canales && !t.punta && !t.params && !t.mezcla;

/** ¿La da el pincel redondo? Es [llano], o eso con la presión de un lápiz: lo que admite el retoque. */
export const redondo = ({ canales, ...t }: Trazo): boolean =>
  llano(t) && Object.keys(canales ?? {}).every((c) => c === 'presion');

// ── Comprobar ───────────────────────────────────────────────────────────────

function validaDibujo(que: string, d: Dibujo): string | null {
  if (d.serie) {
    return /^[a-z]+$/.test(d.serie) &&
      d.serie.length <= MAX_SERIE &&
      !d.ancho &&
      !d.alto &&
      d.pix === undefined &&
      !d.color
      ? null
      : `${que}: uno de serie es solo su nombre`;
  }
  const { ancho = 0, alto = 0 } = d;
  if (![ancho, alto].every((n) => Number.isInteger(n) && n >= 1 && n <= MAX_LADO_PUNTA)) {
    return `${que}: de 1 a ${MAX_LADO_PUNTA} píxeles de lado`;
  }
  const n = d.color ? 2 * ancho * alto : (ancho * alto + 1) >> 1;
  return n > MAX_BYTES_PUNTA || enBytes(d.pix ?? '')?.length !== n
    ? `${que}: esos bytes no son los de un dibujo de ${ancho}×${alto}`
    : null;
}

const validaVariacion = (v: Variacion): string | null =>
  !CAMBIA_DE_PUNTA.includes(v.que) || !MANDAN_EN_PUNTA.includes(v.con)
    ? `una punta no cambia «${v.que}» con «${v.con}»`
    : (numero(`punta.${v.que}`, v.cuanto, [0, 1]) ?? curva('la curva de una punta', v.curva));

export function validaPunta(p: Punta, mezclas: readonly string[], dentro = false): string | null {
  const varia = p.varia ?? [];
  return (
    validaParams('punta', p.params ?? {}, {}, dentro ? RANGOS_DE_PUNTA_DENTRO : RANGOS_DE_PUNTA) ??
    ((p.dibujos?.length ?? 0) > MAX_DIBUJOS || (p.otras?.length ?? 0) > MAX_OTRAS
      ? `una punta lleva hasta ${MAX_DIBUJOS} dibujos y ${MAX_OTRAS} puntas dentro`
      : null) ??
    primero(p.dibujos ?? [], (d) => validaDibujo('el dibujo de una punta', d)) ??
    (p.textura?.color ? 'el papel no tiene color' : null) ??
    (p.textura ? validaDibujo('el papel de una punta', p.textura) : null) ??
    primero(varia, validaVariacion) ??
    (new Set(varia.map((v) => v.que)).size < varia.length
      ? 'una punta cambia lo mismo de dos maneras'
      : null) ??
    curva('el borde mojado', p.mojado) ??
    (p.mezcla && (!dentro || !mezclas.includes(p.mezcla))
      ? `una punta no se funde con «${p.mezcla}»`
      : null) ??
    (dentro && p.otras ? 'una punta de las de dentro no lleva otras' : null) ??
    primero(p.otras ?? [], (o) => validaPunta(o, mezclas, true))
  );
}

export const validaPuntas = (
  puntas: readonly Punta[] | undefined,
  mezclas: readonly string[],
): string | null =>
  (puntas?.length ?? 0) > MAX_PUNTAS
    ? `${puntas!.length} puntas; el máximo es ${MAX_PUNTAS}`
    : primero(puntas ?? [], (p) => validaPunta(p, mezclas));

export function validaTrazo(
  t: Trazo,
  params: Limites,
  puntas: number,
  mezclas: readonly string[],
): string | null {
  const zona = t.radio === 0;
  const mal =
    (zona ? null : numero('trazo.radio', t.radio, [0.0005, 0.5])) ??
    numero('trazo.dureza', t.dureza, [0, 1]) ??
    validaCamino(t, zona ? 6 : 2);
  if (mal || llano(t)) return mal;
  if (zona && (t.linea !== undefined || t.canales || t.punta)) {
    return 'una zona no se pinta con una punta';
  }
  const { punta = 0 } = t;
  if (!Number.isInteger(punta) || punta < 0 || punta > puntas) {
    return `un trazo con la punta ${punta}, y hay ${puntas}`;
  }
  if (t.mezcla && !mezclas.includes(t.mezcla)) return `modo de fusión «${t.mezcla}»`;
  const n = camino(t).length / 2;
  return (
    validaParams('trazo', t.params ?? {}, {}, params) ??
    primero(Object.entries(t.canales ?? {}), ([nombre, c]) =>
      (CANALES_DE_TRAZO as readonly string[]).includes(nombre) && enBytes(c)?.length === n
        ? null
        : `un trazo con otros tantos de «${nombre}» que puntos`,
    )
  );
}

function validaCamino({ puntos, linea, alcance }: Trazo, minimo: number): string | null {
  if (
    alcance &&
    (linea === undefined || !Number.isInteger(alcance) || alcance < 2 || alcance > MAX_ALCANCE)
  ) {
    return `un trazo no llega a ${alcance} fotos de la suya`;
  }
  if (linea !== undefined) {
    const n = enBytes(linea)?.length ?? 0;
    return puntos || n === 0 || n % 4 !== 0
      ? 'un trazo apretado son cuatro bytes por punto, y nada más'
      : null;
  }
  if (!puntos || puntos.length < minimo || puntos.length % 2 !== 0) {
    return 'un trazo son parejas de números, y una zona, al menos tres';
  }
  return primero(puntos, (v) => numero('trazo.puntos', v, [-MAX_ALCANCE, MAX_ALCANCE + 1]));
}

/** Los trazos y las puntas de un paso: solo los lleva la capa de pintura. */
export function validaPintura(p: Paso, mezclas: readonly string[]): string | null {
  if (p.tipo !== 'pintura') {
    return p.trazos || p.puntas ? `${p.tipo} no es una capa de pintura` : null;
  }
  return (
    validaPuntas(p.puntas, mezclas) ??
    primero(p.trazos ?? [], (t) => validaTrazo(t, DE_PINTURA, p.puntas?.length ?? 0, mezclas))
  );
}

// ── Lo que ocupa ────────────────────────────────────────────────────────────

const costeDeDibujo = (d: Dibujo): number => 1 + Math.ceil(largoDe(d.pix) / BYTES_POR_PUNTO);

export const costeDePunta = (p: Punta): number =>
  PUNTOS_POR_PUNTA +
  4 * (p.varia?.length ?? 0) +
  Math.ceil((p.mojado?.length ?? 0) / 2) +
  (p.varia ?? []).reduce((n, v) => n + Math.ceil((v.curva?.length ?? 0) / 2), 0) +
  (p.dibujos ?? []).reduce((n, d) => n + costeDeDibujo(d), 0) +
  (p.textura ? costeDeDibujo(p.textura) : 0) +
  (p.otras ?? []).reduce((n, o) => n + costeDePunta(o), 0);

export function costeDeTrazo(t: Trazo): number {
  const n = Math.floor((t.puntos?.length ?? 0) / 2);
  if (llano(t)) return n;
  const bytes = Object.values(t.canales ?? {}).reduce((m, c) => m + largoDe(c), largoDe(t.linea));
  return (
    n +
    PUNTOS_POR_TRAZO +
    2 * Object.keys(t.params ?? {}).length +
    Math.ceil(bytes / BYTES_POR_PUNTO)
  );
}

export const costeDe = (
  trazos: readonly Trazo[] | undefined,
  puntas: readonly Punta[] | undefined,
): number =>
  (trazos ?? []).reduce((n, t) => n + costeDeTrazo(t), 0) +
  (puntas ?? []).reduce((n, p) => n + costeDePunta(p), 0);

// ── Escribir, byte a byte como Go ───────────────────────────────────────────

const dibujoCanonico = (d: Dibujo): string =>
  d.serie
    ? objeto({ serie: cadena(d.serie) })
    : objeto({
        ancho: String(d.ancho),
        alto: String(d.alto),
        pix: cadena(d.pix ?? ''),
        color: d.color && 'true',
      });

export const puntaCanonica = (p: Punta): string =>
  objeto({
    params: paramsDe(p.params),
    dibujos: varios(p.dibujos, dibujoCanonico),
    varia: varios(p.varia, (v) =>
      objeto({
        que: cadena(v.que),
        con: cadena(v.con),
        cuanto: `"${fijo6(v.cuanto)}"`,
        curva: numerosDe(v.curva),
      }),
    ),
    mojado: numerosDe(p.mojado),
    textura: p.textura && dibujoCanonico(p.textura),
    mezcla: p.mezcla && cadena(p.mezcla),
    otras: varios(p.otras, puntaCanonica),
  });

export const trazoCanonico = (t: Trazo): string =>
  objeto({
    borrar: t.borrar && 'true',
    dureza: `"${fijo6(t.dureza)}"`,
    radio: `"${fijo6(t.radio)}"`,
    puntos: t.linea === undefined && (numerosDe(t.puntos) || '[]'),
    linea: t.linea !== undefined && cadena(t.linea),
    alcance: !!t.alcance && String(t.alcance),
    canales:
      Object.keys(t.canales ?? {}).length > 0 &&
      objeto(Object.fromEntries(Object.entries(t.canales!).map(([n, c]) => [n, cadena(c)]))),
    punta: !!t.punta && String(t.punta),
    params: paramsDe(t.params),
    mezcla: t.mezcla && cadena(t.mezcla),
  });
