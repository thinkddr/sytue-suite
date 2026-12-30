/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * A qué se pega lo que se mueve. La misma cuenta que `apps/nucleo/photos/ayudas/iman.go`, con sus casos.
 *
 * Una caja que se arrastra se pega por sus lados y por su centro; un asa o un punto, por donde está.
 * Cada eje va por su cuenta: a lo ancho puede pegarse a una guía, y a lo alto, a otra capa.
 */
import type { Ayudas } from './ayudas.js';
import {
  casillasDe,
  lejosDe,
  margenesDe,
  normalDe,
  type Familia,
  type Rect,
  type Tramo,
} from './cuadriculas.js';
import { entrePuntos, ladosDe, masCercano } from './medir.js';
import type { Objeto } from './objetos.js';
import type { Punto } from './pincelada.js';

type Eje = 0 | 1;
const EJES = [0, 1] as const;

/** Una línea a la que pegarse: a lo ancho (0) está en una x, y a lo alto (1), en una y. */
interface Linea {
  eje: Eje;
  en: number;
  /** Lo es del borde de algo: el centro de una caja no se pega a él. */
  borde: boolean;
  /** Lo que ocupa a lo largo: la guía que se enseña llega hasta ahí. */
  desde: number;
  hasta: number;
  /** La de otra capa que mide lo mismo que mediría la que se estira. */
  talla?: Rect;
}

export interface Dianas {
  lineas: readonly Linea[];
  familias: readonly Familia[];
  /** Las de las otras capas, para dejar entre dos lo mismo que entre otras. */
  cajas: readonly Rect[];
  claves: readonly Punto[];
  bordes: readonly Objeto[];
}

/**
 * Lo que se enseña al pegarse: una línea (`x` o `y`, según lo que se haya quedado quieto), un punto o
 * una flecha entre dos lados. `mide` es lo que se escribe a su lado; cero, nada.
 */
export interface Senyal {
  clase: 'x' | 'y' | 'punto' | 'flecha';
  tramo: Tramo;
  mide: number;
}

/** Cuánto hay que mover algo para que quede pegado, y lo que se enseña. */
export interface Pegada {
  d: Punto;
  senyales: readonly Senyal[];
}

/** Por dónde se pega algo en un eje; `medio`, si es su centro. */
interface Agarre {
  en: number;
  medio: boolean;
}

/** Lo que se mueve. `suelta` es que se lleva entera: entonces también se reparte entre las demás. */
export interface Pieza {
  caja: Rect;
  agarres: readonly [readonly Agarre[], readonly Agarre[]];
  claves: readonly Punto[];
  suelta: boolean;
}

const medioDe = (c: Rect, eje: Eje): number => (c[eje] + c[eje + 2]!) / 2;
const otroQue = (eje: Eje): Eje => (1 - eje) as Eje;

/** Una caja que se arrastra. */
export function piezaEntera(caja: Rect, claves: readonly Punto[] = []): Pieza {
  const en = (eje: Eje): Agarre[] => [
    { en: caja[eje], medio: false },
    { en: medioDe(caja, eje), medio: true },
    { en: caja[eje + 2]!, medio: false },
  ];
  return { caja, claves, suelta: true, agarres: [en(0), en(1)] };
}

/** Un punto que se lleva; un asa de un lado solo se pega en su eje. */
export function piezaDePunto(p: Punto, [x, y]: readonly [boolean, boolean] = [true, true]): Pieza {
  const en = (eje: Eje): Agarre[] => [{ en: p[eje], medio: false }];
  return {
    caja: [...p, ...p],
    claves: x && y ? [p] : [],
    suelta: false,
    agarres: [x ? en(0) : [], y ? en(1) : []],
  };
}

/** Lo que se perdona a dos cosas que caen en el mismo sitio. */
const QUIETO = 1e-6;
const SIN_MOVER: Pegada = { d: [0, 0], senyales: [] };

/** Se queda con lo más cercano, a menos de `alcance`. */
function masCerca<V>(alcance: number) {
  let cerca = alcance + QUIETO;
  let suyo: V | undefined;
  return {
    probar(lejos: number, v: () => V) {
      if (!(lejos < cerca - QUIETO)) return; // así, que tampoco vale una división de cero entre cero
      cerca = lejos;
      suyo = v();
    },
    cual: () => suyo,
  };
}

/** Busca lo más cercano a menos de `alcance`. */
export function pegar(d: Dianas, z: Pieza, alcance: number): Pegada {
  const punto = aUnPunto(d, z.claves, alcance);
  if (punto) {
    const senyal: Senyal = { clase: 'punto', tramo: [punto.en, punto.en], mide: 0 };
    return { d: punto.va, senyales: [senyal, ...enLinea(d, z, punto.va)] };
  }
  const torcida = d.familias.some((f) => normalDe(f).every((n) => n !== 0));
  const [x, y] = EJES.map((eje) => {
    const cerca = masCerca<{ va: number; flechas: readonly Senyal[] }>(alcance);
    const probar = (va: number, flechas: readonly Senyal[] = []) =>
      cerca.probar(Math.abs(va), () => ({ va, flechas }));
    for (const a of z.agarres[eje]) {
      for (const l of d.lineas) if (l.eje === eje && !(a.medio && l.borde)) probar(l.en - a.en);
      if (!torcida)
        for (const f of d.familias) {
          const n = normalDe(f);
          if (n[otroQue(eje)] === 0) probar(n[eje] * falta(f, [a.en, a.en]));
        }
    }
    if (z.suelta) for (const h of huecos(eje, z.caja, d.cajas)) probar(h.va, h.flechas);
    return cerca.cual();
  });
  if (!x && !y) {
    const va = torcida ? aLaRejilla(d, z, alcance) : undefined;
    return va ? { d: va, senyales: [] } : SIN_MOVER;
  }
  const va: Punto = [x?.va ?? 0, y?.va ?? 0];
  return { d: va, senyales: [...enLinea(d, z, va), ...(x?.flechas ?? []), ...(y?.flechas ?? [])] };
}

/**
 * Para lo que solo puede ir por una recta —una esquina que guarda la proporción, una línea con Mayús—:
 * busca dónde cruza algo la que va de `de` a `p`.
 */
export function pegarEnRecta(d: Dianas, de: Punto, p: Punto, alcance: number): Pegada {
  const { largo } = entrePuntos(de, p);
  if (largo === 0) return SIN_MOVER;
  const u: Punto = [(p[0] - de[0]) / largo, (p[1] - de[1]) / largo];
  const cerca = masCerca<number>(alcance);
  // La que va en su misma dirección queda infinitamente lejos.
  const probar = (lejos: number, por: number) =>
    cerca.probar(Math.abs(lejos / por), () => lejos / por);
  for (const l of d.lineas) probar(l.en - p[l.eje], u[l.eje]);
  for (const f of d.familias) {
    const n = normalDe(f);
    probar(falta(f, p), n[0] * u[0] + n[1] * u[1]);
  }
  const k = cerca.cual();
  if (!k) return SIN_MOVER;
  const va: Punto = [u[0] * k, u[1] * k];
  return { d: va, senyales: enLinea(d, piezaDePunto(p), va) };
}

/** Pega uno de los puntos a uno clave o, si no hay ninguno a tiro, a un contorno. */
function aUnPunto(d: Dianas, suyos: readonly Punto[], alcance: number) {
  const cerca = masCerca<{ va: Punto; en: Punto }>(alcance);
  const probar = (de: Punto, en: Punto) =>
    cerca.probar(entrePuntos(de, en).largo, () => ({ va: [en[0] - de[0], en[1] - de[1]], en }));
  for (const p of suyos) for (const c of d.claves) probar(p, c);
  if (cerca.cual()) return cerca.cual();
  for (const p of suyos)
    for (const b of d.bordes)
      for (const lado of ladosDe(b.borde, b.abierto)) probar(p, masCercano(p, lado));
  return cerca.cual();
}

/** Lo que hay de un punto a la línea más cercana de una familia. */
function falta(f: Familia, p: Punto): number {
  const cada = f.cada / f.partes;
  const lejos = lejosDe(f, p);
  return Math.round(lejos / cada) * cada - lejos;
}

/**
 * Pega una esquina, o el centro, a un cruce de una cuadrícula inclinada o, si no hay ninguno a tiro, a
 * una de sus líneas.
 */
function aLaRejilla(d: Dianas, z: Pieza, alcance: number): Punto | undefined {
  const cerca = masCerca<Punto>(alcance);
  const probar = (v: Punto) => cerca.probar(Math.hypot(...v), () => v);
  const puntos = z.agarres[0].flatMap((x) =>
    z.agarres[1].filter((y) => y.medio === x.medio).map((y): Punto => [x.en, y.en]),
  );
  for (const p of puntos)
    for (const [i, f] of d.familias.entries())
      for (const g of d.familias.slice(i + 1)) {
        const v = alCruce(p, f, g);
        if (v) probar(v);
      }
  if (cerca.cual()) return cerca.cual();
  for (const p of puntos)
    for (const f of d.familias) {
      const [nx, ny] = normalDe(f);
      const v = falta(f, p);
      probar([nx * v, ny * v]);
    }
  return cerca.cual();
}

/** Lo que hay hasta el cruce más cercano de dos familias. */
function alCruce(p: Punto, f: Familia, g: Familia): Punto | undefined {
  const [n, m] = [normalDe(f), normalDe(g)];
  const det = n[0] * m[1] - n[1] * m[0];
  if (Math.abs(det) < 1e-9) return undefined;
  const [a, b] = [falta(f, p), falta(g, p)];
  return [(a * m[1] - b * n[1]) / det, (b * n[0] - a * m[0]) / det];
}

const alLargo = (eje: Eje, en: number, desde: number, hasta: number): Tramo =>
  eje === 0
    ? [
        [en, desde],
        [en, hasta],
      ]
    : [
        [desde, en],
        [hasta, en],
      ];

/** Las líneas en las que ha quedado algo ya movido, cada una hasta lo último que toca. */
function enLinea(d: Dianas, z: Pieza, va: Punto): Senyal[] {
  const c = z.caja.map((v, i) => v + va[i % 2]!) as unknown as Rect;
  const suyas = d.lineas.filter((l) =>
    z.agarres[l.eje].some(
      (a) => !(a.medio && l.borde) && Math.abs(a.en + va[l.eje] - l.en) <= QUIETO,
    ),
  );
  const senyales: Senyal[] = [];
  for (const { eje, en, desde, hasta, talla } of suyas) {
    const otro = otroQue(eje);
    if (talla) {
      senyales.push(flecha(eje, talla[eje], talla[eje + 2]!, medioDe(talla, otro)));
      continue;
    }
    const clase = eje === 0 ? 'x' : 'y';
    let [a, b] = [Math.min(desde, c[otro]), Math.max(hasta, c[otro + 2]!)];
    let mide = Math.max(0, desde - c[otro + 2]!, c[otro] - hasta);
    const ya = senyales.findIndex((s) => s.clase === clase && s.tramo[0][eje] === en);
    const previa = senyales[ya];
    if (previa) {
      a = Math.min(a, previa.tramo[0][otro]);
      b = Math.max(b, previa.tramo[1][otro]);
      mide = Math.min(mide, previa.mide);
    }
    senyales[previa ? ya : senyales.length] = { clase, tramo: alLargo(eje, en, a, b), mide };
  }
  return senyales;
}

const flecha = (eje: Eje, desde: number, hasta: number, a: number): Senyal => ({
  clase: 'flecha',
  tramo: alLargo(otroQue(eje), a, desde, hasta),
  mide: hasta - desde,
});

/** Los sitios en los que algo queda a la misma distancia que otras dos capas entre sí, o en medio. */
function huecos(
  eje: Eje,
  c: Rect,
  cajas: readonly Rect[],
): readonly { va: number; flechas: readonly Senyal[] }[] {
  const otro = otroQue(eje);
  const enFila = cajas
    .filter((b) => b[otro] < c[otro + 2]! && c[otro] < b[otro + 2]!)
    .toSorted((a, b) => a[eje] - b[eje]);
  const medio = medioDe(c, otro);
  const mide = c[eje + 2]! - c[eje];
  return enFila.flatMap((a, i) => {
    const [a0, a1] = [a[eje], a[eje + 2]!];
    const b = enFila.slice(i + 1).find((x) => x[eje] > a1);
    if (!b) return [];
    const [b0, b1] = [b[eje], b[eje + 2]!];
    const hay = b0 - a1;
    const sobra = (hay - mide) / 2;
    const sitio = (empieza: number, x: Punto, y: Punto) => ({
      va: empieza - c[eje],
      flechas: [flecha(eje, ...x, medio), flecha(eje, ...y, medio)],
    });
    return [
      sitio(b1 + hay, [a1, b0], [b1, b1 + hay]),
      sitio(a0 - hay - mide, [a0 - hay, a0], [a1, b0]),
      ...(sobra > 0 ? [sitio(a1 + sobra, [a1, a1 + sobra], [b0 - sobra, b0])] : []),
    ];
  });
}

/** Las capas a las que se pega: todas, las de su nivel, las de su nivel y lo suyo, o las últimas. */
export type Candidatas = 'todas' | 'nivel' | 'dentro' | 'recientes';

/** Una capa de la lista. Lo de un grupo vale para lo que lleva. */
export interface Rama {
  /** Su sitio, desde la receta hacia dentro. */
  ruta: readonly number[];
  oculta: boolean;
  /** Se ha dejado fuera de esto. */
  siniman: boolean;
}

/**
 * Las capas a las que se pega lo que se mueve: nunca a sí mismo, ni a lo que lleva dentro, ni al grupo en
 * el que está, que crece con ello. `recientes` son las últimas tocadas, de la más nueva a la más vieja, y
 * la que se mueve no cuenta entre ellas.
 */
export function elegirCandidatas(
  { candidatas, cuantas, visibles }: Pick<Iman, 'candidatas' | 'cuantas' | 'visibles'>,
  ramas: readonly Rama[],
  movidas: readonly number[],
  recientes: readonly number[],
): number[] {
  const dentroDe = (r: readonly number[], de: readonly number[]) =>
    r.length >= de.length && de.every((x, i) => r[i] === x);
  const nivel = movidas.length > 0 ? ramas[movidas[0]!]!.ruta.slice(0, -1) : [];
  const ultimas = recientes.filter((n) => !movidas.includes(n)).slice(0, cuantas);
  const vale: Record<Candidatas, (r: Rama, i: number) => boolean> = {
    todas: () => true,
    nivel: (r) => r.ruta.length === nivel.length + 1 && dentroDe(r.ruta, nivel),
    dentro: (r) => dentroDe(r.ruta, nivel),
    recientes: (_, i) => ultimas.includes(i),
  };
  const fuera = ramas.filter((x) => x.siniman || (x.oculta && visibles));
  return ramas.flatMap((r, i) =>
    vale[candidatas](r, i) &&
    !movidas.some((n) => dentroDe(r.ruta, ramas[n]!.ruta) || dentroDe(ramas[n]!.ruta, r.ruta)) &&
    !fuera.some((x) => dentroDe(r.ruta, x.ruta))
      ? [i]
      : [],
  );
}

/**
 * Dónde han quedado unos sitios de una lista a la que se le ha puesto o quitado algo: lo que es igual al
 * principio y al final no se ha movido. Los que ya no están se pierden.
 */
export function siguen<V>(
  cuales: readonly number[],
  antes: readonly V[],
  ahora: readonly V[],
): number[] {
  const corta = Math.min(antes.length, ahora.length);
  let delante = 0;
  while (delante < corta && antes[delante] === ahora[delante]) delante += 1;
  let detras = 0;
  while (detras < corta - delante && antes.at(-1 - detras) === ahora.at(-1 - detras)) detras += 1;
  return cuales.flatMap((i) => {
    if (i < delante || antes.length === ahora.length) return [i];
    return i >= antes.length - detras ? [i + ahora.length - antes.length] : [];
  });
}

/** A qué se pega lo que se mueve, como lo haya dejado cada persona en su dispositivo. */
export interface Iman {
  si: boolean;
  /** A cuántos píxeles de la pantalla se nota. */
  alcance: number;
  rejilla: boolean;
  guias: boolean;
  pagina: boolean;
  mediapagina: boolean;
  margenes: boolean;
  mediomargen: boolean;
  cajas: boolean;
  medios: boolean;
  huecos: boolean;
  claves: boolean;
  contornos: boolean;
  seleccion: boolean;
  /** También lo que se pinta. */
  trazos: boolean;
  /** Todo cae en píxeles enteros; `enteros`, que se mueve de uno en uno desde donde estuviera. */
  pixeles: boolean;
  enteros: boolean;
  candidatas: Candidatas;
  /** Cuántas son «las últimas». */
  cuantas: number;
  visibles: boolean;
  ensenyar: boolean;
}

/**
 * Todo a lo que se puede pegar algo. `objetos` son las demás capas; `cogido`, lo que hay seleccionado, y
 * `familias`, la cuadrícula que se ve.
 */
export function dianasDe(
  m: Iman,
  a: Ayudas | undefined,
  hoja: Punto,
  objetos: readonly Objeto[],
  cogido: Rect | undefined,
  familias: readonly Familia[],
): Dianas {
  if (!m.si) return { lineas: [], familias: [], cajas: [], claves: [], bordes: [] };
  const q = a?.params ?? {};
  const deCaja = (c: Rect, bordes: boolean, medios: boolean): Linea[] =>
    EJES.flatMap((eje) => {
      const otro = otroQue(eje);
      const linea = (en: number, borde: boolean): Linea => ({
        eje,
        en,
        borde,
        desde: c[otro],
        hasta: c[otro + 2]!,
      });
      return [
        ...(bordes ? [linea(c[eje], true), linea(c[eje + 2]!, true)] : []),
        ...(medios ? [linea(medioDe(c, eje), false)] : []),
      ];
    });
  const deGuias = EJES.flatMap((eje) =>
    ((eje === 0 ? a?.verticales : a?.horizontales) ?? []).map((v): Linea => ({
      eje,
      en: v * hoja[eje],
      borde: false,
      desde: 0,
      hasta: hoja[otroQue(eje)],
    })),
  );
  const margenes = margenesDe(q, hoja);
  return {
    lineas: [
      ...(m.guias ? deGuias : []),
      ...(m.guias ? casillasDe(q, hoja).flatMap((c) => deCaja(c, true, false)) : []),
      ...deCaja([0, 0, ...hoja], m.pagina, m.pagina && m.mediapagina),
      ...(margenes ? deCaja(margenes, m.margenes, m.margenes && m.mediomargen) : []),
      ...(cogido && m.seleccion ? deCaja(cogido, true, true) : []),
      ...objetos.flatMap((o) => deCaja(o.caja, m.cajas, m.cajas && m.medios)),
    ],
    cajas: m.huecos ? objetos.map((o) => o.caja) : [],
    claves: m.claves ? objetos.flatMap((o) => o.claves) : [],
    bordes: m.contornos ? objetos : [],
    familias: m.rejilla ? familias : [],
  };
}

/**
 * Añade dónde tendría que quedar lo que se estira para medir lo mismo que otra capa. `fijo` es lo que no
 * se mueve, y `hacia`, hacia dónde crece en cada eje; cero, no crece.
 */
export const conTallas = (d: Dianas, fijo: Punto, hacia: readonly [number, number]): Dianas => ({
  ...d,
  lineas: [
    ...d.lineas,
    ...d.cajas.flatMap((talla) =>
      EJES.filter((eje) => hacia[eje] !== 0).map((eje) => ({
        eje,
        en: fijo[eje] + hacia[eje] * (talla[eje + 2]! - talla[eje]),
        borde: false,
        desde: 0,
        hasta: 0,
        talla,
      })),
    ),
  ],
});

/** Deja en píxeles enteros lo que se mueve `va`: donde cae o, con `enteros`, lo que anda. */
export function cuadrar(m: Iman, desde: Punto, va: Punto): Punto {
  if (!m.pixeles) return va;
  const uno = (eje: Eje): number =>
    (m.enteros ? Math.round(va[eje]) : Math.round(desde[eje] + va[eje]) - desde[eje]) + 0;
  return [uno(0), uno(1)];
}
