/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que hacen los mandos de una forma: dibujarla arrastrando, llevar sus asas y las de su degradado, y lo
 * que arrastra cada parámetro al cambiarlo. La misma cuenta que `apps/nucleo/photos/trazado/mandos.go`, y
 * los dos pasan los casos de su `testdata/mandos.json`.
 */
import type { Accion, CualesParadas, Medida } from './catalogo.js';
import {
  deOficioDeForma,
  FORMAS,
  type Forma,
  type FormaNueva,
  type Pareja,
} from './catalogo-formas.js';
import { cajaDeImagen, conAsa, dondeAsa, ASAS, type Asa, type Caja } from './marcoDeImagen.js';
import { preciso, type Punto } from './pincelada.js';
import type { Paso } from './receta.js';
import { esDeEstilo, esDeFigura, esRecta, limiteDeTrazado, type AsaDeFigura } from './trazado.js';
import { NUMEROS_POR_PARADA } from './compuestas.js';

type Params = Record<string, number>;

const vale = (q: Readonly<Params>, p: string): number => q[p] ?? deOficioDeForma(p);
const entre = (v: number, [min, max]: readonly [number, number]): number =>
  Math.min(max, Math.max(min, v));

/** Lo que se enseña de un parámetro, sea él o una medida suya. */
export function medir(q: Readonly<Params>, p: string, medida?: Medida): number {
  const v = vale(q, p);
  switch (medida) {
    case 'total':
      return (v - vale(q, 'inicio') + 720) % 360 || 360;
    case 'enteras':
      return Math.floor(v);
    case 'resto':
      return preciso((v - Math.floor(v)) * 360);
    case 'alto':
      return v * vale(q, 'estirar');
    default:
      return v;
  }
}

/** Los parámetros que cambian al poner ese valor donde lo enseña `medir`. */
export function medido(
  q: Readonly<Params>,
  p: string,
  medida: Medida | undefined,
  v: number,
): Params {
  const ahora = vale(q, p);
  switch (medida) {
    case 'total': {
      const fin = vale(q, 'inicio') + v;
      return { [p]: preciso(fin > 360 ? fin - 360 : fin) };
    }
    case 'enteras':
      return { [p]: preciso(v + ahora - Math.floor(ahora)) };
    case 'resto':
      return { [p]: preciso(Math.floor(ahora) + v / 360) };
    case 'ancho':
      return { [p]: v, estirar: preciso((ahora * vale(q, 'estirar')) / v) };
    case 'alto':
      return { estirar: preciso(v / ahora) };
    default:
      return { [p]: v };
  }
}

const LISA = 1;
const LINEAL = 2;
/** El grosor de una línea que no tenía ninguno. */
const GROSOR_DE_OFICIO = 0.005;
const CUATRO = ['esquina1', 'esquina2', 'esquina3', 'esquina4'];

/**
 * Una forma con esos parámetros puestos, y lo que arrastran: las esquinas que se separan empiezan
 * iguales, lo que deja de crecer con ella se queda como estaba, y un degradado nuevo trae sus colores y
 * su sitio.
 */
export function conLoSuyo(p: Paso, nuevos: Readonly<Params>): Paso {
  const q: Params = { ...p.params };
  if (nuevos.sueltas === 1 && !q.sueltas) {
    for (const n of ['2', '3', '4']) {
      q[`esquina${n}`] = q.esquina1 ?? 0;
      q[`clase${n}`] = q.clase1 ?? 0;
    }
  }
  if (nuevos.fijas !== undefined && nuevos.fijas !== (q.fijas ?? 0)) {
    fijar(q, p.figura, nuevos.fijas === 1);
  }
  const sale: Paso = { ...p, params: q };
  const colores = (cual: CualesParadas, l: string, de: number, a: number) => {
    const suyos = conTinta(q, l, de, a, p[cual]);
    if (suyos?.length) sale[cual] = suyos;
  };
  if (nuevos.tinta !== undefined) colores('paradas', '', q.tinta ?? 0, nuevos.tinta);
  if (nuevos.lineatinta !== undefined) {
    colores('paradaslinea', 'l', q.lineatinta ?? 0, nuevos.lineatinta);
    if (nuevos.lineatinta && !q.grosor) q.grosor = GROSOR_DE_OFICIO;
  }
  Object.assign(q, nuevos);
  return sale;
}

/** Pasa los tamaños que crecían con la forma a partes del marco, o al revés. */
function fijar(q: Params, figura: string | undefined, fijas: boolean) {
  const w = q.ancho!;
  const h = w * vale(q, 'estirar');
  const [k, suyos] =
    figura === 'rectangulo'
      ? [Math.min(w, h) / 2, CUATRO]
      : figura === 'bocadillo'
        ? [Math.min(w, h * (1 - (q.cola ?? 0))) / 2, CUATRO]
        : [h, [figura === 'gota' ? 'bola' : 'cola']];
  for (const p of suyos) {
    if (q[p] !== undefined)
      q[p] = preciso(Math.min(1, fijas ? q[p] * k : q[p] / Math.max(1e-9, k)));
  }
}

/** Dónde empieza y dónde acaba un degradado, sin su `l`. */
const SITIOS = ['x0', 'y0', 'x1', 'y1'] as const;
/** El de uno que se estrena: de lado a lado, o del centro a un lado. */
const sitioDeOficio = (clase: number): readonly number[] =>
  clase === LINEAL ? [0, 0.5, 1, 0.5] : [0.5, 0.5, 1, 0.5];

/** Deja listos los parámetros de una tinta que pasa de una clase a otra, y devuelve sus colores. */
function conTinta(
  q: Params,
  l: string,
  de: number,
  a: number,
  paradas: Paso['paradas'],
): Paso['paradas'] {
  if (a === LISA && de > LISA && paradas?.length) {
    [q[`${l}r`], q[`${l}g`], q[`${l}b`]] = paradas.slice(1, 4) as [number, number, number];
  }
  if (a <= LISA) return paradas;
  const ahora = SITIOS.map((p) => q[l + p]);
  const suyo = sitioDeOficio(de);
  if (ahora.every((v) => v === undefined) || ahora.every((v, i) => v === suyo[i])) {
    for (const [i, p] of SITIOS.entries()) q[l + p] = sitioDeOficio(a)[i]!;
  }
  if (paradas?.length) return paradas;
  const [r = 0, g = 0, b = 0] = [q[`${l}r`], q[`${l}g`], q[`${l}b`]];
  // Acaba en blanco o en negro, en lo que más se aparte del suyo.
  const fin = 0.299 * r + 0.587 * g + 0.114 * b > 0.5 ? 0 : 1;
  return [0, r, g, b, 1, 1, fin, fin, fin, 1];
}

const alReves = (paradas: readonly number[] = []): number[] =>
  Array.from({ length: paradas.length / NUMEROS_POR_PARADA }, (_, i) => {
    const [en, ...color] = paradas.slice(i * NUMEROS_POR_PARADA, (i + 1) * NUMEROS_POR_PARADA);
    return [preciso(1 - en!), ...color];
  })
    .toReversed()
    .flat();

const loQuePone = (
  q: Readonly<Params>,
  [de, por, mas]: readonly [string, number, number],
): number => por * vale(q, de) + mas;

/** La forma con el botón pulsado. */
export function conAccion(p: Paso, { pone, figura = p.figura as never, invierte }: Accion): Paso {
  const q = p.params ?? {};
  const params: Params = { ...q };
  for (const [n, v] of Object.entries(pone)) {
    params[n] = preciso(entre(loQuePone(q, v), limiteDeTrazado(figura, n)));
  }
  return {
    ...p,
    params,
    ...(figura ? { figura } : {}),
    ...(invierte ? { [invierte]: alReves(p[invierte]) } : {}),
  };
}

/** ¿Pulsarlo no cambiaría nada? */
export const accionPuesta = ({ params: q = {} }: Paso, { pone }: Accion): boolean =>
  Object.entries(pone).every(([n, v]) => vale(q, n) === preciso(loQuePone(q, v)));

/** Los que cambian con uno que pasa a valer `v`, de los que la forma lleva. */
export function emparejados(
  q: Readonly<Params>,
  parejas: readonly Pareja[],
  p: string,
  v: number,
): Params {
  const sale: Params = { [p]: v };
  for (const juntos of parejas) {
    const suyo = juntos.find((x) => x[0] === p);
    if (!suyo) continue;
    const base = (v - suyo[2]) / suyo[1];
    for (const [otro, por, mas] of juntos) {
      if (otro !== p && q[otro] !== undefined) sale[otro] = preciso(por * base + mas);
    }
  }
  return sale;
}

// ── Con qué empieza una nueva ───────────────────────────────────────────────

/** Lo que una nueva toma de otra: sus tintas y su línea, y no su figura ni su sitio. */
export type Estilo = Pick<Paso, 'params' | 'paradas' | 'paradaslinea' | 'puntos'>;

const soloCon = (q: Readonly<Params> = {}, vale: (p: string) => boolean): Params =>
  Object.fromEntries(Object.entries(q).filter(([p]) => vale(p)));

export const estiloDe = ({ params, paradas, paradaslinea, puntos }: Paso): Estilo => ({
  params: soloCon(params, esDeEstilo),
  ...(paradas ? { paradas } : {}),
  ...(paradaslinea ? { paradaslinea } : {}),
  ...(puntos ? { puntos } : {}),
});

/** Lo de su figura: cuántas puntas tiene, dónde acaba. */
export const suyosDe = ({ figura, params }: Paso): Params =>
  soloCon(params, (p) => esDeFigura(figura, p));

/** Cuál de las que se eligen es; `null`, unas curvas cualesquiera. */
export function cualEs(p: Paso): Forma | null {
  const { figura, params: q = {} } = p;
  if (!figura) return esRecta(p) ? 'linea' : null;
  if (figura === 'compuesta') return null;
  if (figura === 'rectangulo') return q.esquina1 || q.sueltas ? 'redondeado' : 'rectangulo';
  return figura as Forma;
}

/** Una forma con ese estilo, todavía sin sitio. Alguna tinta lleva, que si no no se vería. */
export function formaNueva(
  cual: Forma,
  estilo: Estilo,
  suyos?: Readonly<Params>,
): Paso & { params: Params } {
  const { params, rotulo: _, curvas, ...f }: FormaNueva = FORMAS[cual];
  const q: Params = { ...estilo.params };
  if (cual === 'linea' ? !q.lineatinta : !q.tinta && !q.lineatinta) {
    if (cual === 'linea') {
      const { r = 0, g = 0, b = 0, grosor = 0 } = q;
      Object.assign(q, { lineatinta: LISA, lr: r, lg: g, lb: b });
      q.grosor = grosor || GROSOR_DE_OFICIO;
    } else q.tinta = LISA;
  }
  return {
    tipo: 'trazado',
    ...f,
    ...(curvas ? { curvas } : {}),
    ...estilo,
    params: { opacidad: 1, ...params, ...suyos, ...q },
  };
}

/** La misma capa con otra figura: en su sitio, con sus tintas y con lo demás que lleve. */
export function conFigura(p: Paso, cual: Forma): Paso {
  const { figura, curvas: _, texto: _t, params, ...resto } = p;
  const {
    params: { opacidad: _o, ...puestos },
    ...nueva
  } = formaNueva(cual, estiloDe(p));
  const demas = soloCon(params, (x) => !esDeFigura(figura, x));
  // Una línea no tiene alto, y un código es cuadrado.
  const alto = cual === 'qr' || esRecta(p) ? { estirar: 1 } : {};
  return { ...resto, ...nueva, params: { ...demas, ...puestos, ...alto } };
}

// ── Dibujar una nueva ───────────────────────────────────────────────────────
//
// Todo en píxeles del marco. Se tira de una esquina: `va` es de la fija a la otra, en los ejes de la forma,
// que puede estar girada.

const enRadianes = (g: number): number => (g * Math.PI) / 180;
/** Unos grados, entre -180 y 180. */
const entreMedias = (g: number): number => g - 360 * Math.ceil((g - 180) / 360);

/** Eso, para un puntero que ha ido de un punto a otro. */
export function haciaDe([x0, y0]: Punto, [x, y]: Punto, grados: number): Punto {
  const [sen, cos] = [Math.sin(enRadianes(grados)), Math.cos(enRadianes(grados))];
  const [dx, dy] = [x - x0, y - y0];
  return [dx * cos + dy * sen, dy * cos - dx * sen];
}

/**
 * Los grados que hay que girarla para que esa esquina quede en la recta del puntero; `recto`, de quince en
 * quince.
 */
export function giroDe([x0, y0]: Punto, [x, y]: Punto, va: Punto, recto = false): number {
  const g = ((Math.atan2(y - y0, x - x0) - Math.atan2(va[1], va[0])) * 180) / Math.PI;
  return preciso(entreMedias(recto ? 15 * Math.floor(g / 15 + 0.5) : g));
}

/** Lo que mide, por lo menos, una que se dibuja sin moverse a los lados: medio píxel. */
const LADO_MINIMO = 0.5;
interface AlDibujar {
  /** Tan alta como ancha; una línea, de 45 en 45 grados. */
  igual?: boolean;
  /** Crece a los dos lados del primer punto. */
  centro?: boolean;
}

/** Los parámetros de una que se dibuja así. */
export function arrastrada(
  [w, h]: Punto,
  desde: Punto,
  va: Punto,
  grados: number,
  { igual = false, centro = false }: AlDibujar = {},
): Params {
  let [ancho, alto] = va.map((v) => Math.max(LADO_MINIMO, Math.abs(v))) as [number, number];
  if (igual) ancho = alto = Math.max(ancho, alto);
  let [mx, my] = [va[0] < 0 ? -ancho / 2 : ancho / 2, va[1] < 0 ? -alto / 2 : alto / 2];
  if (centro) [ancho, alto, mx, my] = [2 * ancho, 2 * alto, 0, 0];
  const [sen, cos] = [Math.sin(enRadianes(grados)), Math.cos(enRadianes(grados))];
  return {
    x: preciso((desde[0] + mx * cos - my * sen) / w),
    y: preciso((desde[1] + mx * sen + my * cos) / h),
    angulo: grados,
    ancho: preciso(ancho / Math.max(w, h)),
    estirar: preciso(alto / ancho),
  };
}

/** Los de una línea recta entre dos puntos. */
export function tendida(
  [w, h]: Punto,
  desde: Punto,
  hasta: Punto,
  { igual = false, centro = false }: AlDibujar = {},
): Params {
  let [dx, dy] = [hasta[0] - desde[0], hasta[1] - desde[1]];
  let g = (Math.atan2(dy, dx) * 180) / Math.PI;
  if (igual) {
    g = 45 * Math.floor(g / 45 + 0.5);
    const [sen, cos] = [Math.sin(enRadianes(g)), Math.cos(enRadianes(g))];
    const largo = dx * cos + dy * sen;
    [dx, dy] = [cos * largo, sen * largo];
  }
  const largo = Math.max(LADO_MINIMO, Math.hypot(dx, dy));
  const [x, y] = centro ? desde : [desde[0] + dx / 2, desde[1] + dy / 2];
  return {
    x: preciso(x / w),
    y: preciso(y / h),
    angulo: preciso(entreMedias(g)),
    ancho: preciso((centro ? 2 * largo : largo) / Math.max(w, h)),
  };
}

// ── Las asas ────────────────────────────────────────────────────────────────

const UNO: Punto = [1, 1];
/** Hasta dónde se aplasta una con sus asas: hasta donde aún se puede coger. */
const DE_CAJA: Record<string, readonly [number, number]> = {
  x: limiteDeTrazado('', 'x'),
  y: limiteDeTrazado('', 'y'),
  ancho: [0.0005, 100],
  estirar: [0.0005, 2000],
};
export const cajaDeForma = (q: Params, hoja: Punto): Caja => cajaDeImagen(q, hoja, UNO);

/** Dónde tiene una de sus nueve anclas, y lo que mide, en píxeles del marco. */
export interface Medidas {
  x: number;
  y: number;
  w: number;
  h: number;
}
export function medidasDe(q: Params, hoja: Punto, ancla: Asa): Medidas {
  const c = cajaDeForma(q, hoja);
  const [x, y] = dondeAsa(c, ancla);
  return { x, y, w: c.w, h: c.h };
}
/** Los parámetros con esas medidas, y esa ancla en su sitio. */
export function conMedidas(q: Params, hoja: Punto, ancla: Asa, { x, y, w, h }: Medidas): Params {
  const ancho = preciso(entre(w / Math.max(...hoja), DE_CAJA.ancho!));
  const sale = { ...q, ancho, estirar: preciso(entre(h / w, DE_CAJA.estirar!)) };
  const c = cajaDeForma({ ...sale, x: 0, y: 0 }, hoja);
  const [dx, dy] = dondeAsa(c, ancla);
  return {
    ...sale,
    x: preciso(entre((x - dx) / hoja[0], DE_CAJA.x!)),
    y: preciso(entre((y - dy) / hoja[1], DE_CAJA.y!)),
  };
}

/** Los parámetros con un asa de la caja llevada a ese punto. La línea crece con ella si así lo dice. */
export function estirada(q: Params, hoja: Punto, asa: Asa, hasta: Punto, libre: boolean): Params {
  const sale = conAsa(q, hoja, UNO, asa, hasta, libre, DE_CAJA);
  if (q.conescala === 1 && q.grosor) {
    const area = (x: Params) => x.ancho! ** 2 * vale(x, 'estirar');
    sale.grosor = preciso(Math.min(4, q.grosor * Math.sqrt(area(sale) / area(q))));
  }
  return sale;
}

/**
 * Los de una línea recta con uno de sus cabos, el primero o el segundo, llevado a ese punto. El otro no se
 * mueve; `recta`, de 45 en 45 grados.
 */
export function conCabo(q: Params, hoja: Punto, cual: 0 | 1, a: Punto, recta = false): Params {
  // Con los dos cabos en su sitio, darle la vuelta ya no dice nada.
  const {
    espejoh: _,
    inclinar: _i,
    ...sale
  } = {
    ...q,
    ...tendida(hoja, cabosDe(q, hoja)[1 - cual]!, a, { igual: recta }),
  };
  return cual === 1 ? sale : { ...sale, angulo: preciso(entreMedias(sale.angulo! + 180)) };
}
export function cabosDe(q: Params, hoja: Punto): [Punto, Punto] {
  const c = cajaDeForma(q, hoja);
  return [enElSitio(c, q, [0, c.h / 2]), enElSitio(c, q, [c.w, c.h / 2])];
}

const lados = (q: Params): Punto => [1 - 2 * (q.espejoh ?? 0), 1 - 2 * (q.espejov ?? 0)];

/** Un punto de la caja de una forma, desde su esquina y en píxeles suyos, en el marco. */
export function enElSitio({ cx, cy, w, h, sen, cos, tan }: Caja, q: Params, [x, y]: Punto): Punto {
  const [sx, sy] = lados(q);
  const v = sy * (y - h / 2);
  const u = sx * (x - w / 2) + tan * v;
  return [cx + u * cos - v * sen, cy + u * sen + v * cos];
}

/** Y el camino de vuelta. */
export function enLaFigura({ cx, cy, w, h, sen, cos, tan }: Caja, q: Params, [x, y]: Punto): Punto {
  const [sx, sy] = lados(q);
  const [dx, dy] = [x - cx, y - cy];
  const v = dy * cos - dx * sen;
  return [sx * (dx * cos + dy * sen - tan * v) + w / 2, sy * v + h / 2];
}

/** Dónde empieza un degradado, dónde acaba, y dónde se coge lo que se ensancha uno elíptico. */
export function asasDeTinta(q: Params, l: '' | 'l', [w, h]: Punto): [Punto, Punto, Punto] {
  const en = (n: string): Punto => [vale(q, `${l}x${n}`) * w, vale(q, `${l}y${n}`) * h];
  const [a, b] = [en('0'), en('1')];
  const k = vale(q, `${l}grueso`);
  return [a, b, [a[0] - (b[1] - a[1]) * k, a[1] + (b[0] - a[0]) * k]];
}

/** Los parámetros con una de esas tres llevada a ese punto de su caja. */
export function conAsaDeTinta(
  q: Params,
  l: '' | 'l',
  [w, h]: Punto,
  asa: number,
  hasta: Punto,
): Params {
  if (asa < 2) {
    const [x, y] = [`${l}x${asa}`, `${l}y${asa}`];
    return {
      ...q,
      [x]: preciso(entre(hasta[0] / w, limiteDeTrazado('', x))),
      [y]: preciso(entre(hasta[1] / h, limiteDeTrazado('', y))),
    };
  }
  const [a, b] = asasDeTinta(q, l, [w, h]);
  const [dx, dy] = [-(b[1] - a[1]), b[0] - a[0]];
  const largo = dx * dx + dy * dy;
  if (largo === 0) return { ...q };
  const k = Math.abs((hasta[0] - a[0]) * dx + (hasta[1] - a[1]) * dy) / largo;
  return { ...q, [`${l}grueso`]: preciso(Math.min(100, Math.max(0.01, k))) };
}

/** Lo que se separa un asa de otra que cae encima, y lo cerca que están para eso, en píxeles de la pantalla. */
const [SE_APARTA, CERCA_DE_OTRA] = [18, 9];

/**
 * Dónde se enseña cada una de las asas de su figura, en píxeles del marco: en su sitio o, si ahí ya hay otra,
 * un poco más allá, que si no la de debajo no se podría coger. De una de estirar se aparta hacia dentro, y de
 * otra de la figura, por donde sube lo que vale. `uno` es lo que ocupa un píxel de la pantalla.
 */
export function apartadas(
  q: Params,
  hoja: Punto,
  uno: number,
  asas: readonly Pick<AsaDeFigura, 'en' | 'hasta' | 'gira'>[],
): Punto[] {
  const c = cajaDeForma(q, hoja);
  const centro: Punto = [c.cx, c.cy];
  const deEstirar = ASAS.map((a) => dondeAsa(c, a));
  const suyas: Punto[] = [];
  const tapa = (hay: readonly Punto[], en: Punto) =>
    hay.some((p) => Math.hypot(p[0] - en[0], p[1] - en[1]) < CERCA_DE_OTRA * uno);
  const hacia = (en: Punto, a: Punto): Punto => {
    const [dx, dy] = [a[0] - en[0], a[1] - en[1]];
    const k = Math.min(1, (SE_APARTA * uno) / Math.max(1e-9, Math.hypot(dx, dy)));
    return [en[0] + dx * k, en[1] + dy * k];
  };
  for (const { en: suyo, hasta, gira } of asas) {
    let en = enElSitio(c, q, suyo);
    if (gira || tapa(deEstirar, en)) {
      for (let i = 0; i < 2 && tapa([...deEstirar, ...suyas], en); i += 1) en = hacia(en, centro);
    } else if (tapa(suyas, en)) en = hacia(en, enElSitio(c, q, hasta));
    suyas.push(en);
  }
  return suyas;
}
