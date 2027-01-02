/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las capas que cambian la foto de forma —malla, perspectiva, esfera y anclas— y la que edita una
 * parte como si se viera de frente. Lo que admite cada una es lo de `model/proyectar.go`, donde se
 * cuenta qué hacen; lo que se les hace al arrastrar está en Go (`photos/deformar`), y aquí, lo que
 * hace falta para dibujarlas encima de la foto.
 */
import { EN_EL_MARCO, limites, numero, primero, type Limites } from './compuestas.js';
import type { OrdenDeForma } from './nucleo.js';
import type { Punto } from './pincelada.js';
import type { Paso } from './receta.js';

export const MAX_LADO_DE_MALLA = 16;
export const MAX_NUDOS = 144;
/** Si es agudo; dónde se ve y sus cuatro asas, y lo mismo de donde sale. */
export const NUMEROS_POR_NUDO = 21;

const DE_ESFERA: Limites = { giro: [-180, 180], cabeceo: [-90, 90], alabeo: [-180, 180] };
const LADO = [2, MAX_LADO_DE_MALLA] as const;

export const RANGOS_DE_FORMA = limites({
  malla: { columnas: LADO, filas: LADO },
  planos: { caras: [1, 2] },
  esfera: DE_ESFERA,
  anclas: { fuera: [0, 3] },
  proyeccion: { modo: [0, 1] },
});

export const DE_FORMA_MAS: Partial<Record<string, Limites>> = {
  planos: { corta: [0, 1], cuartos: [0, 3], espejoh: [0, 1], espejov: [0, 1] },
  proyeccion: { ...DE_ESFERA, campo: [10, 150], estirar: [0.05, 20] },
};

/** De dónde sale cada ancla y dónde se ve. */
export const NUMEROS_DE_ANCLA = {
  de: [EN_EL_MARCO, EN_EL_MARCO, EN_EL_MARCO, EN_EL_MARCO],
  cuantas: [1, 32],
} as const;

export const DE_VISTA_REDONDA: readonly string[] = ['giro', 'cabeceo', 'alabeo', 'campo'];

/** Las que llevan en `puntos` algo que no es una lista suelta; `undefined`, si no es de esas. */
export function validaForma({
  tipo,
  params: q = {},
  puntos = [],
}: Paso): string | null | undefined {
  let bien: boolean;
  if (tipo === 'malla') {
    const n = q.columnas! * q.filas!;
    bien =
      n <= MAX_NUDOS &&
      puntos.length === n * NUMEROS_POR_NUDO &&
      puntos.every((v, i) => i % NUMEROS_POR_NUDO > 0 || v === 0 || v === 1);
  } else if (tipo === 'planos') bien = puntos.length === 8 * (q.caras! + 1);
  else if (tipo === 'proyeccion') {
    const redonda = q.modo === 1;
    bien = puntos.length === (redonda ? 0 : 8) && DE_VISTA_REDONDA.every((x) => x in q === redonda);
  } else return undefined;
  if (!bien) return `a ${tipo} le sobran o le faltan números`;
  return primero(puntos, (v) => numero(`${tipo}.puntos`, v, EN_EL_MARCO));
}

// ── Lo que se dibuja encima ─────────────────────────────────────────────────

/** Un nudo de una malla, donde se ve: con la punta de sus asas a la izquierda, a la derecha… */
export interface Nudo {
  en: Punto;
  agudo: boolean;
  asas: readonly [Punto, Punto, Punto, Punto];
}

export function nudosDe({ puntos = [] }: Paso): Nudo[] {
  return Array.from({ length: puntos.length / NUMEROS_POR_NUDO }, (_, n) => {
    const [agudo, x, y, ...a] = puntos.slice(n * NUMEROS_POR_NUDO, (n + 1) * NUMEROS_POR_NUDO);
    const asa = (i: number): Punto => [x! + a[2 * i]!, y! + a[2 * i + 1]!];
    return { en: [x!, y!], agudo: agudo === 1, asas: [asa(0), asa(1), asa(2), asa(3)] };
  });
}

/** Las que tiene que llevar un nudo: hacia un borde no sale ninguna curva. */
export const asasQueSalen = (n: number, columnas: number, cuantos: number): number[] =>
  [n % columnas > 0, n % columnas < columnas - 1, n >= columnas, n < cuantos - columnas].flatMap(
    (hay, i) => (hay ? [i] : []),
  );

export const enPuntos = (v: readonly number[]): Punto[] =>
  Array.from({ length: v.length / 2 }, (_, i) => [v[2 * i]!, v[2 * i + 1]!] as const);

type Cuadro = readonly [Punto, Punto, Punto, Punto];

/** Un punto de un cuadro en perspectiva, a lo ancho y a lo alto de él. */
export function enPerspectiva([a, b, c, d]: Cuadro): (u: number, v: number) => Punto {
  const [dx1, dy1, dx2, dy2] = [b[0] - c[0], b[1] - c[1], d[0] - c[0], d[1] - c[1]];
  const [sx, sy] = [a[0] - b[0] + c[0] - d[0], a[1] - b[1] + c[1] - d[1]];
  const det = dx1 * dy2 - dx2 * dy1 || Number.EPSILON;
  const [g, h] = [(sx * dy2 - dx2 * sy) / det, (dx1 * sy - sx * dy1) / det];
  return (u, v) => {
    const w = g * u + h * v + 1;
    return [0, 1].map(
      (i) => ((b[i]! * (1 + g) - a[i]!) * u + (d[i]! * (1 + h) - a[i]!) * v + a[i]!) / w,
    ) as unknown as Punto;
  };
}

/** Los cuadros de una perspectiva o de una vista, donde se ven y desde la esquina de arriba. */
export function cuadrosDe({ tipo, params, puntos = [] }: Paso): Cuadro[] {
  if (tipo === 'proyeccion') {
    return puntos.length === 0 ? [] : [enPuntos(puntos) as unknown as Cuadro];
  }
  const n = params!.caras! + 1;
  const e = enPuntos(puntos.slice(0, 4 * n));
  return Array.from({ length: n - 1 }, (_, i) => [e[i]!, e[i + 1]!, e[n + i + 1]!, e[n + i]!]);
}

/** Los tramos de una curva dibujada con rectas. */
const TRAMOS = 12;

const curvaDe = (a: Punto, b: Punto, c: Punto, d: Punto): Punto[] =>
  Array.from({ length: TRAMOS }, (_, i) => {
    const t = (i + 1) / TRAMOS;
    const s = 1 - t;
    const pesos = [s * s * s, 3 * s * s * t, 3 * s * t * t, t * t * t];
    return [0, 1].map((k) =>
      [a, b, c, d].reduce((v, p, n) => v + p[k]! * pesos[n]!, 0),
    ) as unknown as Punto;
  });

function lineasDeMalla(p: Paso): Punto[][] {
  const nudos = nudosDe(p);
  const { columnas = 2, filas = 2 } = p.params ?? {};
  const linea = (cuales: readonly Nudo[], sale: 1 | 3): Punto[] =>
    cuales.flatMap((b, i) => {
      const a = cuales[i - 1];
      return a ? curvaDe(a.en, a.asas[sale], b.asas[sale - 1]!, b.en) : [b.en];
    });
  return [
    ...Array.from({ length: filas }, (_, j) =>
      linea(nudos.slice(j * columnas, (j + 1) * columnas), 1),
    ),
    ...Array.from({ length: columnas }, (_, i) =>
      linea(
        nudos.filter((_nudo, n) => n % columnas === i),
        3,
      ),
    ),
  ];
}

function cuadricula(z: Cuadro, casillas: number): Punto[][] {
  const en = enPerspectiva(z);
  return Array.from({ length: casillas + 1 }, (_, i) => i / casillas).flatMap((k) => [
    [en(k, 0), en(k, 1)],
    [en(0, k), en(1, k)],
  ]);
}

/** La proporción de la vista de una foto de 360×180. */
const PROPORCION_DE_ESFERA = 1.5;

/** Lo que abarca una vista de la esfera; donde la foto da la vuelta, partido en dos líneas. */
function contornoDeVista(q: Record<string, number>): Punto[][] {
  const [[sg, cg], [sc, cc], [sa, ca]] = [q.giro!, q.cabeceo!, q.alabeo!].map((v) => {
    const a = (v * Math.PI) / 180;
    return [Math.sin(a), Math.cos(a)] as const;
  }) as [Punto, Punto, Punto];
  const filas = [
    [cg * ca + sg * sc * sa, cg * sa - sg * sc * ca, sg * cc],
    [-cc * sa, cc * ca, sc],
    [cg * sc * sa - sg * ca, -sg * sa - cg * sc * ca, cg * cc],
  ];
  const tan = Math.tan((q.campo! * Math.PI) / 360);
  const esquinas = [
    [-1, 1],
    [1, 1],
    [1, -1],
    [-1, -1],
    [-1, 1],
  ] as const;
  const lineas: Punto[][] = [[]];
  for (let i = 0; i <= 4 * TRAMOS; i += 1) {
    const lado = Math.min(3, Math.floor(i / TRAMOS));
    const [a, b, t] = [esquinas[lado]!, esquinas[lado + 1]!, (i - lado * TRAMOS) / TRAMOS];
    const v = [
      (a[0] + (b[0] - a[0]) * t) * tan,
      ((a[1] + (b[1] - a[1]) * t) * tan) / PROPORCION_DE_ESFERA,
      1,
    ];
    const [x, y, z] = filas.map((f) => f.reduce((s, k, n) => s + k * v[n]!, 0)) as [
      number,
      number,
      number,
    ];
    const en = [
      Math.atan2(x, z) / (2 * Math.PI) + 0.5,
      0.5 - Math.atan2(y, Math.hypot(x, z)) / Math.PI,
    ] as const;
    const ultima = lineas.at(-1)!.at(-1);
    if (ultima && Math.abs(en[0] - ultima[0]) > 0.5) lineas.push([]);
    lineas.at(-1)!.push(en);
  }
  return lineas;
}

/**
 * Las líneas que enseñan encima de la foto cómo es una capa, en partes del marco. Las mismas que
 * `deformar.Lineas`, en Go. `casillas`, las de la cuadrícula de un cuadro: con una, solo sus lados.
 */
export function lineasDe(p: Paso, casillas: number): Punto[][] {
  switch (p.tipo) {
    case 'malla':
      return lineasDeMalla(p);
    case 'planos':
      return cuadrosDe(p).flatMap((z) => cuadricula(z, casillas));
    case 'proyeccion':
      return p.params!.modo === 1
        ? contornoDeVista(p.params!)
        : cuadrosDe(p).flatMap((z) => cuadricula(z, casillas));
    case 'anclas': {
      const todas = enPuntos(p.puntos ?? []);
      return todas.flatMap((a, i) => (i % 2 === 0 ? [[a, todas[i + 1]!]] : []));
    }
    default:
      return [];
  }
}

/** Dónde se ve en una foto de 360×180 lo que mira una vista, y la capa mirando a otro sitio. */
export const mira = ({ giro = 0, cabeceo = 0 }: Record<string, number> = {}): Punto => [
  0.5 + giro / 360,
  0.5 - cabeceo / 180,
];
export function mirando(p: Paso, a: Punto): Paso {
  const [x, y] = a.map((v) => Math.min(1, Math.max(0, v))) as unknown as Punto;
  const enGrados = (v: number) => Math.round(v * 1e4) / 1e4;
  return {
    ...p,
    params: { ...p.params, giro: enGrados(360 * (x - 0.5)), cabeceo: enGrados(180 * (0.5 - y)) },
  };
}

/**
 * Cómo queda una capa al arrastrar algo de ella, mientras el núcleo hace la cuenta: solo lo que se
 * sabe sin él. `null`, si no se sabe.
 */
export function conEco(p: Paso, o: OrdenDeForma): Paso | null {
  const puntos = [...(p.puntos ?? [])];
  const { cuales = [], x = 0, y = 0, dx = 0, dy = 0 } = o;
  if (o.que === 'mover' && p.tipo === 'malla') {
    for (const n of cuales) {
      const i = n * NUMEROS_POR_NUDO + 1;
      puntos[i]! += dx;
      puntos[i + 1]! += dy;
    }
  } else if (o.que === 'asa') {
    const i = cuales[0]! * NUMEROS_POR_NUDO + 1;
    const asa = i + 2 + 2 * o.asa!;
    [puntos[asa], puntos[asa + 1]] = [x - puntos[i]!, y - puntos[i + 1]!];
  } else if (o.que === 'esquina' && !o.recto && !(o.iman && junto([x, y], o.cerca!))) {
    [puntos[2 * cuales[0]!], puntos[2 * cuales[0]! + 1]] = [x, y];
  } else return null;
  return { ...p, puntos };
}

/** ¿Pasa cerca de un borde del marco, donde el imán lo coge? */
const junto = (p: Punto, cerca: Punto): boolean =>
  p.some((v, i) => Math.min(Math.abs(v), Math.abs(v - 1)) <= cerca[i]!);

/** El borde de una malla o de un cuadro, para cogerlo por dentro. */
export function bordeDe(p: Paso): Punto[][] {
  if (p.tipo !== 'malla') return cuadrosDe(p).map((z) => [...z]);
  const { columnas = 2, filas = 2 } = p.params ?? {};
  const l = lineasDeMalla(p);
  return [
    [
      ...l[0]!,
      ...l[filas + columnas - 1]!,
      ...l[filas - 1]!.toReversed(),
      ...l[filas]!.toReversed(),
    ],
  ];
}

// ── Cómo empiezan ───────────────────────────────────────────────────────────

const CRUZ = [-1, 0, 1, 0, 0, -1, 0, 1].map((v) => (v && Math.sign(v) * 0.333333) || 0);
const ENTERO = [0, 0, 1, 0, 0, 1, 1, 1] as const;

export const INICIAL_DE_FORMA: Record<keyof typeof RANGOS_DE_FORMA, Omit<Paso, 'tipo'>> = {
  malla: {
    params: { columnas: 2, filas: 2 },
    puntos: enPuntos(ENTERO).flatMap((en) => [0, ...en, ...CRUZ, ...en, ...CRUZ]),
  },
  planos: { params: { caras: 1 }, puntos: [...ENTERO, ...ENTERO] },
  esfera: { params: { giro: 0, cabeceo: 0, alabeo: 0 } },
  // Las esquinas, quietas, y la del centro, que es la que se lleva a otro sitio.
  anclas: {
    params: { fuera: 0 },
    puntos: [...enPuntos(ENTERO), [0.5, 0.5] as const].flatMap((en) => [...en, ...en]),
  },
  proyeccion: { params: { modo: 0 }, puntos: [0, 0, 1, 0, 1, 1, 0, 1] },
};

/** Una vista de la otra clase: a una se le ponen las esquinas y a la otra, hacia dónde mira. */
export function conModo({ puntos: _, params, ...p }: Paso, modo: number): Paso {
  const demas = Object.fromEntries(
    Object.entries(params ?? {}).filter(([nombre]) => !DE_VISTA_REDONDA.includes(nombre)),
  );
  return modo === 1
    ? { ...p, params: { ...demas, modo, giro: 0, cabeceo: 0, alabeo: 0, campo: 90 } }
    : { ...p, params: { ...demas, modo }, puntos: INICIAL_DE_FORMA.proyeccion.puntos! };
}
