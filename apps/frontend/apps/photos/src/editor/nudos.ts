/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los nudos de unas curvas, a la vista: dónde está cada uno, cuál se toca y cuáles se rodean. En píxeles del
 * marco, y contados de seguido, capa a capa y curva a curva, como en las órdenes que se le dan al núcleo. Las
 * mismas cuentas que `apps/nucleo/photos/trazado/tocar.go`, y los dos pasan los casos de su
 * `testdata/nudos.json`.
 */
import { preciso, type Punto } from './pincelada.js';
import type { Paso } from './receta.js';
import { esCompuesta, limiteDeTrazado, NUMEROS_POR_NUDO_DE_CURVA } from './trazado.js';
import { cajaDeForma, enElSitio, enLaFigura } from './trazando.js';

type Params = Record<string, number>;

/** Lo que hace la línea al pasar por un nudo. */
export const NUDO = { pico: 0, suave: 1, listo: 2 } as const;

export interface Nudo {
  p: Punto;
  /** Sus dos asas; encima de él, no las tiene. */
  antes: Punto;
  despues: Punto;
  clase: number;
}
/** Una curva, de qué capa es y qué número hace su primer nudo. */
export interface CurvaALaVista {
  capa: number;
  primero: number;
  cerrada: boolean;
  nudos: readonly Nudo[];
}
export type Vista = readonly CurvaALaVista[];

/** ¿Se le pueden tocar los nudos? Una figura es de sus mandos, hasta que se convierte en curvas. */
export const esDeCurvas = (p: Paso): boolean => p.tipo === 'trazado' && !p.figura;

export function vistaDe(pasos: readonly Paso[], hoja: Punto): Vista {
  const N = NUMEROS_POR_NUDO_DE_CURVA;
  let primero = 0;
  return pasos.flatMap((paso, capa) => {
    if (!esDeCurvas(paso)) return [];
    const q = paso.params!;
    const c = cajaDeForma(q, hoja);
    return (paso.curvas ?? []).map(({ nudos: suyos, cerrada = false }) => {
      const nudos = Array.from({ length: suyos.length / N }, (_, i): Nudo => {
        const [clase, x, y, ax, ay, dx, dy] = suyos.slice(i * N, (i + 1) * N) as [
          number,
          number,
          number,
          number,
          number,
          number,
          number,
        ];
        const en = (u: number, v: number) => enElSitio(c, q, [u * c.w, v * c.h]);
        const p = en(x, y);
        // La que no hay cae justo encima, y no a una milésima.
        const asa = (u: number, v: number) => (u || v ? en(x + u, y + v) : p);
        return { p, antes: asa(ax, ay), despues: asa(dx, dy), clase };
      });
      primero += nudos.length;
      return { capa, primero: primero - nudos.length, cerrada, nudos };
    });
  });
}

export const cuantosNudos = (v: Vista): number => {
  const ultima = v.at(-1);
  return ultima ? ultima.primero + ultima.nudos.length : 0;
};
/** La que lleva ese nudo, y cuál de los suyos es. */
export function curvaDe(v: Vista, n: number): [CurvaALaVista, number] | null {
  const c = v.find((x) => n >= x.primero && n < x.primero + x.nudos.length);
  return c ? [c, n - c.primero] : null;
}
export const nudoDe = (v: Vista, n: number): Nudo | null => {
  const suya = curvaDe(v, n);
  return suya && suya[0].nudos[suya[1]]!;
};
/** ¿Es el primero o el último de una curva abierta? */
export function esCabo(v: Vista, n: number): boolean {
  const [c, i] = curvaDe(v, n) ?? [];
  return !!c && !c.cerrada && (i === 0 || i === c.nudos.length - 1);
}

/** Cuatro puntos: dónde empieza, sus dos asas y dónde acaba. */
type Tramo = readonly [Punto, Punto, Punto, Punto];
export function tramosDe({ nudos, cerrada }: CurvaALaVista): Tramo[] {
  const n = nudos.length;
  return nudos.slice(0, cerrada ? n : -1).map((a, i) => {
    const b = nudos[(i + 1) % n]!;
    return [a.p, a.despues, b.antes, b.p];
  });
}
const enTramo = ([a, b, c, d]: Tramo, s: number): Punto => {
  const u = 1 - s;
  const [x, y, z, w] = [u * u * u, 3 * u * u * s, 3 * u * s * s, s * s * s];
  return [x * a[0] + y * b[0] + z * c[0] + w * d[0], x * a[1] + y * b[1] + z * c[1] + w * d[1]];
};
const lejos = (a: Punto, b: Punto): number => Math.hypot(a[0] - b[0], a[1] - b[1]);

const PASOS = 24;
/** El sitio del tramo más cercano a un punto. */
function cercaDe(t: Tramo, p: Punto): number {
  let [mejor, cual] = [Infinity, 0];
  const mira = (s: number) => {
    const d = lejos(enTramo(t, s), p);
    if (d < mejor) [mejor, cual] = [d, s];
  };
  for (let i = 0; i <= PASOS; i += 1) mira(i / PASOS);
  for (let k = 0.5 / PASOS; k > 1e-9; k /= 2) {
    const s = cual;
    mira(Math.max(0, s - k));
    mira(Math.min(1, s + k));
  }
  return cual;
}

/** Lo que se ve de un tramo, sin contar sus asas. */
function cajaDeTramo(t: Tramo): readonly [Punto, Punto] {
  const puntos = [t[0], t[3]];
  for (const eje of [0, 1] as const) {
    const [a, b, c] = [1, 2, 3].map((i) => t[i]![eje] - t[i - 1]![eje]) as [number, number, number];
    // a·(1−s)² + 2b·(1−s)s + c·s² = 0
    const [p, q] = [a - 2 * b + c, 2 * (b - a)];
    const d = q * q - 4 * p * a;
    const raices =
      Math.abs(p) < 1e-12 * (Math.abs(a) + Math.abs(b) + Math.abs(c))
        ? [-a / q]
        : d > 0
          ? [(-q + Math.sqrt(d)) / (2 * p), (-q - Math.sqrt(d)) / (2 * p)]
          : [];
    puntos.push(...raices.filter((s) => s > 0 && s < 1).map((s) => enTramo(t, s)));
  }
  return cajaDe(puntos);
}
const cajaDe = (puntos: readonly Punto[]): readonly [Punto, Punto] => {
  const [xs, ys] = [puntos.map((p) => p[0]), puntos.map((p) => p[1])];
  return [
    [Math.min(...xs), Math.min(...ys)],
    [Math.max(...xs), Math.max(...ys)],
  ];
};

/** Una de las dos de un nudo: la de antes (0) o la de después (1). */
export interface AsaALaVista {
  nudo: number;
  asa: 0 | 1;
  en: Punto;
}
/** Las que se enseñan con esos nudos elegidos: las suyas, y las que van hacia ellos desde los de al lado. */
export function asasDeNudos(v: Vista, elegidos: readonly number[]): AsaALaVista[] {
  const son = new Set(elegidos);
  return v.flatMap(({ nudos, cerrada, primero }) => {
    const n = nudos.length;
    const elegido = (j: number): boolean =>
      j < 0 || j >= n ? cerrada && son.has(primero + ((j + n) % n)) : son.has(primero + j);
    return nudos.flatMap((x, i) =>
      ([0, 1] as const).flatMap((asa) => {
        const en = asa ? x.despues : x.antes;
        const sale = en !== x.p && (elegido(i) || elegido(i + 2 * asa - 1));
        return sale ? [{ nudo: primero + i, asa, en }] : [];
      }),
    );
  });
}

/** Lo que hay en un punto: un nudo, un asa de las que se enseñan o el tramo que sale de un nudo. */
export interface Toque {
  que: '' | 'nudo' | 'asa' | 'tramo';
  nudo: number;
  asa: 0 | 1;
}
const NADA: Toque = { que: '', nudo: 0, asa: 0 };

/** Lo que hay a menos de `cerca`. Gana lo que está más cerca, y un nudo a su asa y a sus tramos. */
export function tocar(v: Vista, p: Punto, cerca: number, elegidos: readonly number[] = []): Toque {
  let [toque, d] = [NADA, Infinity];
  const mira = (en: Punto, x: Toque) => {
    const suya = lejos(en, p);
    if (suya <= cerca && suya < d) [toque, d] = [x, suya];
  };
  for (const { nudos, primero } of v) {
    for (const [i, x] of nudos.entries()) mira(x.p, { que: 'nudo', nudo: primero + i, asa: 0 });
  }
  for (const { nudo, asa, en } of asasDeNudos(v, elegidos)) mira(en, { que: 'asa', nudo, asa });
  if (toque.que) return toque;
  for (const c of v) {
    for (const [i, t] of tramosDe(c).entries()) {
      const [[x0, y0], [x1, y1]] = cajaDe(t);
      if (p[0] < x0 - cerca || p[0] > x1 + cerca || p[1] < y0 - cerca || p[1] > y1 + cerca)
        continue;
      mira(enTramo(t, cercaDe(t, p)), { que: 'tramo', nudo: c.primero + i, asa: 0 });
    }
  }
  return toque;
}

/** Los que rodea una línea, que se cierra sola. */
export function enElLazo(v: Vista, lazo: readonly Punto[]): number[] {
  const dentro = ([x, y]: Punto): boolean =>
    lazo.reduce((si, [ax, ay], i) => {
      const [bx, by] = lazo[(i + 1) % lazo.length]!;
      const cruza = ay > y !== by > y && x < ax + ((y - ay) / (by - ay)) * (bx - ax);
      return cruza ? !si : si;
    }, false);
  return v.flatMap(({ nudos, primero }) =>
    nudos.flatMap((n, i) => (dentro(n.p) ? [primero + i] : [])),
  );
}

/** Lo menos que mide una caja, en píxeles. */
const LADO_MINIMO = 0.5;
/**
 * La caja de esos nudos, con los parámetros de la de una forma; con `deCurvas`, la de lo que se ve de los tramos
 * que hay entre ellos. Sin dos nudos no hay.
 */
export function cajaDeNudos(
  v: Vista,
  cuales: readonly number[],
  [w, h]: Punto,
  deCurvas = false,
): Params | null {
  const son = new Set(cuales);
  const puntos = v.flatMap((c) => {
    const tramos = tramosDe(c);
    const n = c.nudos.length;
    return c.nudos.flatMap((x, i) => {
      if (!son.has(c.primero + i)) return [];
      const suyo = tramos[i];
      return deCurvas && suyo && son.has(c.primero + ((i + 1) % n))
        ? [x.p, ...cajaDeTramo(suyo)]
        : [x.p];
    });
  });
  if (son.size < 2 || puntos.length < 2) return null;
  const [[x0, y0], [x1, y1]] = cajaDe(puntos);
  const [ancho, alto] = [Math.max(LADO_MINIMO, x1 - x0), Math.max(LADO_MINIMO, y1 - y0)];
  return {
    x: preciso((x0 + x1) / 2 / w),
    y: preciso((y0 + y1) / 2 / h),
    ancho: preciso(ancho / Math.max(w, h)),
    estirar: preciso(alto / ancho),
  };
}

const escrito = ([x, y]: Punto): string => `${x} ${y}`;
/** Por dónde van, como lo escribe un `path`. */
export const caminoDe = (v: Vista): string =>
  v
    .map((c) => {
      const tramos = tramosDe(c);
      const curvas = tramos.map((t) => `C${t.slice(1).map(escrito).join(' ')}`).join('');
      return c.nudos.length > 0 ? `M${escrito(c.nudos[0]!.p)}${curvas}${c.cerrada ? 'Z' : ''}` : '';
    })
    .join('');
/** El último tramo de cada una: dice hacia dónde va. */
export const finalesDe = (v: Vista): string =>
  v
    .flatMap((c) => tramosDe(c).slice(-1))
    .map((t) => `M${escrito(t[0])}C${t.slice(1).map(escrito).join(' ')}`)
    .join('');

// ── Lo que va con una forma compuesta ───────────────────────────────────────

const DE_SITIO = ['x', 'y', 'ancho', 'estirar', 'angulo', 'inclinar', 'espejoh', 'espejov'];
const deOficio = (p: string): number => (p === 'estirar' ? 1 : 0);
const mismoSitio = (a: Paso, b: Paso): boolean =>
  DE_SITIO.every((p) => (a.params?.[p] ?? deOficio(p)) === (b.params?.[p] ?? deOficio(p)));

const enGrados = (v: number): number => (v * 180) / Math.PI;

/** Una forma a la que se le hace lo que a un plano: moverlo, girarlo, estirarlo. */
function llevada(p: Paso, hoja: Punto, donde: (p: Punto) => Punto): Paso {
  const q = p.params!;
  const c = cajaDeForma(q, hoja);
  const en = (u: number, v: number) => donde(enElSitio(c, q, [u * c.w, v * c.h]));
  const centro = en(0.5, 0.5);
  const hacia = ([x, y]: Punto): Punto => [x - centro[0], y - centro[1]];
  const signo = q.espejoh === 1 ? -1 : 1;
  const u = hacia(en(1, 0.5)).map((v) => v * signo) as unknown as Punto;
  const v = hacia(en(0.5, 1));
  const largo = Math.hypot(...u);
  const [cos, sen] = largo ? [u[0] / largo, u[1] / largo] : [0, 0];
  const [a, b] = [v[0] * cos + v[1] * sen, v[1] * cos - v[0] * sen];
  const { espejov: _, estirar: _e, angulo: _a, inclinar: _i, ...resto } = q;
  const params: Params = { ...resto, ...(b < 0 ? { espejov: 1 } : {}) };
  const pon = (n: string, x: number, callado = NaN) => {
    const [min, max] = limiteDeTrazado('', n);
    const vale = preciso(Math.min(max, Math.max(min, x)));
    if (vale !== callado) params[n] = vale;
  };
  pon('x', centro[0] / hoja[0]);
  pon('y', centro[1] / hoja[1]);
  pon('ancho', (2 * largo) / Math.max(...hoja));
  pon('estirar', Math.abs(b) / Math.max(1e-12, largo), 1);
  pon('angulo', enGrados(Math.atan2(sen, cos)), 0);
  pon('inclinar', enGrados(Math.atan(a / b)), 0);
  return {
    ...p,
    params,
    ...(esCompuesta(p) ? { pasos: (p.pasos ?? []).map((x) => llevada(x, hoja, donde)) } : {}),
  };
}

/** La capa con su caja en otro sitio, y lo que lleva dentro con ella. */
export function conSitio(p: Paso, params: Params, hoja: Punto): Paso {
  if (!esCompuesta(p)) return { ...p, params };
  const [de, a] = [cajaDeForma(p.params!, hoja), cajaDeForma(params, hoja)];
  const donde = (x: Punto): Punto => {
    const [u, v] = enLaFigura(de, p.params!, x);
    return enElSitio(a, params, [(u * a.w) / de.w, (v * a.h) / de.h]);
  };
  return { ...p, params, pasos: (p.pasos ?? []).map((x) => llevada(x, hoja, donde)) };
}

const compuestasDe = (pasos: readonly Paso[]): Paso[] =>
  pasos.flatMap((p) => [...(esCompuesta(p) ? [p] : []), ...compuestasDe(p.pasos ?? [])]);

function conSusSitios(pasos: Paso[], como: (p: Paso) => Paso): Paso[] {
  let cambia = false;
  const sale = pasos.map((x) => {
    let p = esCompuesta(x) ? como(x) : x;
    if (p === x && p.pasos) {
      const suyos = conSusSitios(p.pasos, como);
      if (suyos !== p.pasos) p = { ...p, pasos: suyos };
    }
    if (p !== x) cambia = true;
    return p;
  });
  return cambia ? sale : pasos;
}

/**
 * Lleva lo que llevan dentro las formas compuestas de `ahora` a donde haya ido su caja desde `antes`. `base` es lo
 * que había al empezar el gesto: lo que se estrecha hasta nada tiene que poder volver a ensancharse.
 */
export function conLoDeDentro(
  base: readonly Paso[],
  antes: readonly Paso[],
  ahora: Paso[],
  hoja: Punto,
): Paso[] {
  const habia = compuestasDe(antes);
  if (habia.length === 0) return ahora;
  const enBase = compuestasDe(base);
  return conSusSitios(ahora, (p) => {
    const iguales = habia.flatMap((x, i) => (x.pasos === p.pasos ? [i] : []));
    if (iguales.length === 0 || iguales.some((i) => mismoSitio(habia[i]!, p))) return p;
    const cual = iguales[0]!;
    const suya = enBase.length === habia.length ? enBase[cual]! : undefined;
    const de = suya?.pasos?.length === habia[cual]!.pasos?.length ? suya! : habia[cual]!;
    return { ...p, pasos: conSitio(de, p.params!, hoja).pasos! };
  });
}

/** Las formas compuestas de más afuera a las que les ha cambiado lo de dentro: hay que volver a ceñirles la caja. */
export function porCenyir(antes: readonly Paso[], ahora: readonly Paso[]): Paso[] {
  if (antes === ahora) return [];
  const habia = new Set(compuestasDe(antes).map((p) => p.pasos));
  const deFuera = (pasos: readonly Paso[]): Paso[] =>
    pasos.flatMap((p) => {
      if (!p.pasos || habia.has(p.pasos)) return [];
      return esCompuesta(p) ? [p] : deFuera(p.pasos);
    });
  return deFuera(ahora);
}

/** La misma, con la caja de `q`, y las de dentro con las suyas. */
function conSuCaja(p: Paso, q: Paso): Paso {
  const pasos = p.pasos!.map((x, i) => (esCompuesta(x) ? conSuCaja(x, q.pasos![i]!) : x));
  const iguales = pasos.every((x, i) => x === p.pasos![i]);
  const [a, b] = [p.params ?? {}, q.params ?? {}];
  const quieta =
    Object.keys(a).length === Object.keys(b).length &&
    Object.entries(b).every(([n, v]) => a[n] === v);
  if (iguales && quieta) return p;
  return { ...p, params: quieta ? a : b, pasos: iguales ? p.pasos! : pasos };
}

/** Pone a cada una de esas su caja; sin nada que cambiar, son las mismas. */
export function conCajas(pasos: Paso[], de: readonly Paso[], salen: readonly Paso[]): Paso[] {
  const sale = pasos.map((p) => {
    const i = de.indexOf(p);
    if (i >= 0) return conSuCaja(p, salen[i]!);
    const suyos = p.pasos && conCajas(p.pasos, de, salen);
    return suyos === p.pasos ? p : { ...p, pasos: suyos! };
  });
  return sale.every((p, i) => p === pasos[i]) ? pasos : sale;
}
