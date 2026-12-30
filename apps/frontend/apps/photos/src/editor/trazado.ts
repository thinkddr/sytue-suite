/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las formas y las curvas: lo que admite una capa `trazado`, que es lo de `model/trazado.go`, donde se
 * cuenta qué es cada cosa. Dibujarlas, y decir dónde va cada asa, lo hace el núcleo de Go
 * (`photos/trazado`); aquí, lo que vale un asa al llevarla a un sitio, que se pide en cada movimiento.
 */
import {
  curva,
  EN_EL_MARCO,
  limites,
  numero,
  numerosDe,
  objeto,
  primero,
  validaParadas,
  type Limites,
} from './compuestas.js';
import type { Punto } from './pincelada.js';
import type { Paso } from './receta.js';

/** Una línea de nudos, abierta o cerrada. */
export interface Curva {
  /** De cada nudo, `NUMEROS_POR_NUDO_DE_CURVA`: su clase, su sitio y sus dos asas, desde él. */
  nudos: readonly number[];
  cerrada?: boolean;
}

export const MAX_LADOS = 100;
export const MAX_CURVAS = 512;
/** De toda la receta. */
export const MAX_NUDOS_DE_CURVA = 4000;
export const MAX_ANCLA = 1000;
export const NUMEROS_POR_NUDO_DE_CURVA = 7;
/** En bytes: lo que cabe en el código más grande. */
export const MAX_TEXTO_QR = 2953;
const CLASES_DE_NUDO = 3;

const DE_CERO = [0, 1] as const;
const SIGNO = [-1, 1] as const;
const VUELTA = [-360, 360] as const;
const LADOS = [3, MAX_LADOS] as const;
const de = (cuantas: number) => [0, cuantas - 1] as const;
const SI = de(2);

const ESQUINAS: Limites = {
  sueltas: SI,
  esquina1: DE_CERO,
  esquina2: DE_CERO,
  esquina3: DE_CERO,
  esquina4: DE_CERO,
  clase1: de(4),
  clase2: de(4),
  clase3: de(4),
  clase4: de(4),
  fijas: SI,
};

/** Los parámetros de cada figura; sin nombre, los de unas curvas sueltas. */
export const FIGURAS = limites({
  '': { parimpar: SI },
  // La que sale de juntar las formas que lleva dentro, cada una como diga su `op`.
  compuesta: {},
  rectangulo: ESQUINAS,
  elipse: {},
  triangulo: { punta: DE_CERO },
  rombo: { medio: DE_CERO },
  trapecio: { izquierda: DE_CERO, derecha: DE_CERO },
  poligono: { lados: LADOS, curva: SIGNO, suave: SI },
  estrella: {
    lados: LADOS,
    radio: DE_CERO,
    redondeo: DE_CERO,
    redondeo2: DE_CERO,
    izquierda: SIGNO,
    derecha: SIGNO,
  },
  estrelladoble: { lados: LADOS, radio: DE_CERO, radio2: DE_CERO },
  estrellacuadrada: { lados: LADOS, corte: DE_CERO },
  flecha: {
    cuerpo: DE_CERO,
    extremo1: de(7),
    largo1: [0, 4],
    hondo1: SIGNO,
    extremo2: de(7),
    largo2: [0, 4],
    hondo2: SIGNO,
    proporcion: SI,
  },
  rosquilla: { radio: DE_CERO, inicio: VUELTA, fin: VUELTA },
  tarta: { radio: DE_CERO, inicio: VUELTA, fin: VUELTA },
  segmento: { giro: [-180, 180], arriba: DE_CERO, abajo: DE_CERO },
  luna: { izquierda: SIGNO, derecha: SIGNO },
  engranaje: {
    lados: LADOS,
    radio: DE_CERO,
    agujero: DE_CERO,
    diente: DE_CERO,
    base: DE_CERO,
    curva: SIGNO,
  },
  nube: { lados: LADOS, radio: DE_CERO },
  bocadillo: { ...ESQUINAS, cola: DE_CERO, colax: DE_CERO, colaancho: DE_CERO, colafin: [-1, 2] },
  bocadilloelipse: {
    cola: DE_CERO,
    colafin: [-1, 2],
    colaancho: [0, 180],
    colagiro: [-90, 90],
    fijas: SI,
  },
  gota: { bola: DE_CERO, curva: DE_CERO, punta: DE_CERO, doblez: SIGNO, fijas: SI },
  corazon: { lobulos: DE_CERO },
  espiral: {
    estilo: de(6),
    vueltas: [0, 50],
    arco: [5, 270],
    radio: DE_CERO,
    caida: [0, 0.95],
    porarco: SI,
    tapon: SI,
    divisiones: [3, 100],
    sesgo: SIGNO,
    picos: SI,
    izquierdas: SI,
  },
  qr: { nivel: de(4) },
  gato: {},
});
export type Figura = keyof typeof FIGURAS;

/** Lo que hace una forma con las de debajo, en una compuesta: el parámetro `op`. */
export const JUNTA = { suma: 0, resta: 1, cruza: 2, excluye: 3 } as const;

/** ¿Es una forma hecha de otras? */
export const esCompuesta = (p: Paso): boolean => p.tipo === 'trazado' && p.figura === 'compuesta';

const FUERA = [-10, 11] as const;
/** Dónde empieza y acaba un degradado, en partes de la caja, y cuánto se ensancha el elíptico. */
const degradado = (antes: string): Limites => ({
  [`${antes}x0`]: FUERA,
  [`${antes}y0`]: FUERA,
  [`${antes}x1`]: FUERA,
  [`${antes}y1`]: FUERA,
  [`${antes}grueso`]: [0.01, 100],
});
const TINTAS = de(6);
const RAYA = [0, 1000] as const;

/** Lo que lleva cualquiera: su sitio, su relleno y su línea. */
const DE_TODAS: Limites = {
  angulo: [-180, 180],
  estirar: [1e-6, 1e6],
  inclinar: [-75, 75],
  espejoh: SI,
  espejov: SI,
  op: de(4),
  tinta: TINTAS,
  r: DE_CERO,
  g: DE_CERO,
  b: DE_CERO,
  tapa: DE_CERO,
  ...degradado(''),
  lineatinta: TINTAS,
  lr: DE_CERO,
  lg: DE_CERO,
  lb: DE_CERO,
  ltapa: DE_CERO,
  ...degradado('l'),
  grosor: [0, 4],
  conescala: SI,
  remate: de(3),
  union: de(3),
  inglete: [1, 100],
  lado: de(3),
  detras: SI,
  raya1: RAYA,
  hueco1: RAYA,
  raya2: RAYA,
  hueco2: RAYA,
  raya3: RAYA,
  hueco3: RAYA,
  fase: [-1000, 1000],
  cuadra: SI,
  punta1: de(14),
  talla1: [0.1, 10],
  punta2: de(14),
  talla2: [0.1, 10],
  puntafuera: SI,
};

export const RANGOS_DE_TRAZADO = limites({
  trazado: { x: EN_EL_MARCO, y: EN_EL_MARCO, ancho: [1e-6, 100] },
});

const DE_SITIO = ['angulo', 'estirar', 'inclinar', 'espejoh', 'espejov', 'op'];
/** ¿Es de las tintas o de la línea, que se llevan de una forma a otra? */
export const esDeEstilo = (p: string): boolean =>
  Object.hasOwn(DE_TODAS, p) && !DE_SITIO.includes(p);
/** ¿Es solo de esa figura? */
export const esDeFigura = (figura: string | undefined, p: string): boolean =>
  Object.hasOwn(FIGURAS[(figura ?? '') as Figura], p);

export const deTrazado = (figura: string | undefined): Limites => ({
  ...DE_TODAS,
  ...FIGURAS[(figura ?? '') as Figura],
});

/** Entre qué dos valores va un parámetro. */
export const limiteDeTrazado = (figura: string | undefined, p: string): readonly [number, number] =>
  (RANGOS_DE_TRAZADO.trazado[p] ?? deTrazado(figura)[p])!;

/** ¿Es una línea entre dos puntos? Se coge por ellos y no por su caja. */
export function esRecta({ figura, curvas }: Paso): boolean {
  const n = NUMEROS_POR_NUDO_DE_CURVA;
  const nudos = curvas?.[0]?.nudos;
  if (figura || curvas?.length !== 1 || curvas[0]!.cerrada || nudos?.length !== 2 * n) return false;
  const quieta = (i: number, x: number) =>
    nudos[i + 1] === x && nudos[i + 2] === 0.5 && nudos.slice(i + 3, i + n).every((v) => v === 0);
  return quieta(0, 0) && quieta(n, 1);
}

function validaCurva({ nudos }: Curva): string | null {
  const N = NUMEROS_POR_NUDO_DE_CURVA;
  if (nudos.length % N !== 0 || nudos.length < 2 * N) return 'una curva lleva dos nudos o más';
  return primero(nudos.entries(), ([i, v]) =>
    i % N === 0
      ? Number.isInteger(v)
        ? numero('nudos', v, de(CLASES_DE_NUDO))
        : 'no hay nudos de esa clase'
      : numero('nudos', v, [-MAX_ANCLA, MAX_ANCLA]),
  );
}

const enBytes = new TextEncoder();
/** ¿Cabe en un código, y se puede escribir igual aquí y en Go? */
export const cabeEnUnQR = (texto: string): boolean =>
  texto !== '' && !/\p{Cs}/u.test(texto) && enBytes.encode(texto).length <= MAX_TEXTO_QR;

/** `undefined`: no es una forma, y no lleva nada de una. */
export function validaTrazado(p: Paso): string | null | undefined {
  if (p.tipo !== 'trazado') {
    return p.figura || p.curvas || p.paradaslinea ? `${p.tipo} no es una forma` : undefined;
  }
  if (!Object.hasOwn(FIGURAS, p.figura ?? '')) return `figura desconocida «${p.figura}»`;
  const n = p.curvas?.length ?? 0;
  if (!p.figura !== n > 0 || n > MAX_CURVAS) {
    return `una forma es una figura o de 1 a ${MAX_CURVAS} curvas`;
  }
  if (p.figura === 'qr' ? !cabeEnUnQR(p.texto ?? '') : p.texto) {
    return `un código QR lleva de 1 a ${MAX_TEXTO_QR} bytes de texto`;
  }
  if (p.tabla) return 'una forma no lleva tabla';
  return (
    primero(p.curvas ?? [], validaCurva) ??
    validaParadas(p.paradaslinea) ??
    curva('lo que se aprieta la línea', p.puntos)
  );
}

export const curvaCanonica = (c: Curva): string =>
  objeto({ nudos: numerosDe(c.nudos), cerrada: c.cerrada && 'true' });

export const nudosDe = (pasos: readonly Paso[]): number =>
  pasos.reduce((n, p) => (p.curvas ?? []).reduce((m, c) => m + c.nudos.length, n), 0) /
  NUMEROS_POR_NUDO_DE_CURVA;

// ── Los mandos de encima ────────────────────────────────────────────────────

/**
 * La de un parámetro: dónde está, y la recta por la que va, de lo que vale en un cabo a lo que vale en el
 * otro. Todo en píxeles de la caja. Una que gira va alrededor de `desde`, en la elipse de radios `hasta`.
 */
export interface AsaDeFigura {
  param: string;
  en: Punto;
  desde: Punto;
  hasta: Punto;
  v0: number;
  v1: number;
  gira?: boolean;
}

/** Lo que toma el parámetro al llevarla a ese punto: `Asa.Vale` en Go, con los mismos casos. */
export function valeElAsa({ desde, hasta, v0, v1, gira }: AsaDeFigura, [x, y]: Punto): number {
  const [dx, dy] = [x - desde[0], y - desde[1]];
  if (gira) {
    const grados = (Math.atan2(dx * hasta[1], -dy * hasta[0]) * 180) / Math.PI;
    return grados < 0 ? grados + 360 : grados;
  }
  const [lx, ly] = [hasta[0] - desde[0], hasta[1] - desde[1]];
  const largo = lx * lx + ly * ly;
  if (largo === 0) return v0;
  return v0 + Math.min(1, Math.max(0, (dx * lx + dy * ly) / largo)) * (v1 - v0);
}
