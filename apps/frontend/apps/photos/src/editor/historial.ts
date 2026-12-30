/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que se va haciendo al editar una foto, con sus vueltas atrás: deshacer, rehacer, ir a
 * cualquier momento y volver a lo que se había deshecho antes de cambiar de idea. También las
 * capturas, que son ediciones enteras a las que volver.
 *
 * Es un árbol: deshacer no tira nada, y un cambio nuevo hecho desde atrás abre otro futuro al
 * lado del que había. En las apps nativas es `apps/nucleo/photos/historia`, con los mismos casos
 * (`testdata/casos.json`): se escribe en él a cada movimiento de un mando, y pasar por el módulo
 * lo haría esperar.
 */
import { esAjuste } from './ajustes.js';
import {
  MAX_CAPTURAS,
  MAX_MOMENTOS,
  MAX_PASOS_DE_HISTORIA,
  recetaDeMomento,
  type Captura,
  type Historia,
  type MomentoGuardado,
} from './archivo.js';
import {
  canonica,
  conLasDeDentro,
  esCapa,
  esDeGeometria,
  pasoCanonico,
  recetaVacia,
  type Mascara,
  type Paso,
  type Receta,
} from './receta.js';

/** La receta después de un cambio. */
export interface Momento {
  /** Lo distingue mientras se edita: desde 1, y cada uno mayor que los de antes. */
  id: number;
  /** El que se cambió; 0, ninguno: es el principio. */
  antes: number;
  /** El que se rehace desde él; 0, ninguno. */
  sigue: number;
  receta: Receta;
  /** Lo que había seleccionado, que es del editor y no se guarda con la foto. */
  seleccion?: Mascara | undefined;
  /** La del mando que lo hizo: los cambios seguidos de uno son el mismo momento. */
  clave?: string | undefined;
  /** Cuándo, en milisegundos; 0, no se sabe. */
  cuando: number;
  /** Cómo se llama la captura que se restauró, si fue eso. */
  captura?: string | undefined;
}

/** La receta que se edita y por dónde ha pasado. */
export interface Historial {
  receta: Receta;
  seleccion?: Mascara | undefined;
  capturas: readonly Captura[];
  /** Por su `id`. */
  momentos: readonly Momento[];
  ahora: number;
}

/** Lo que ocupa como mucho el historial que se guarda con la foto. */
export const MAX_BYTES_DE_HISTORIA = 256 * 1024;

const reloj = (): number => Date.now();

/**
 * Empieza con una receta guardada. Si traía su historial, sigue donde estaba; si no, cada uno de
 * sus pasos es un momento, para poder quitarlos de uno en uno.
 */
export function historialDe({ capturas = [], historia, ...receta }: Receta): Historial {
  // La foto se pudo cambiar desde la galería, que no lo apunta.
  if (historia?.momentos.length) {
    return editar({ ...desplegada(historia), capturas }, receta, undefined, 0);
  }
  const n = receta.pasos.length;
  const momentos = Array.from({ length: n + 1 }, (_, i): Momento => ({
    id: i + 1,
    antes: i,
    sigue: i === n ? 0 : i + 2,
    receta: i === n ? receta : { ...receta, pasos: receta.pasos.slice(0, i) },
    cuando: 0,
  }));
  return { receta, capturas, momentos, ahora: n + 1 };
}

const mismaMascara = (a: Mascara | undefined, b: Mascara | undefined): boolean =>
  a === b || (!!a && !!b && JSON.stringify(a) === JSON.stringify(b));
const mismaReceta = (a: Receta, b: Receta): boolean => a === b || canonica(a) === canonica(b);

export const momentoDe = (h: Historial, id: number): Momento | undefined =>
  h.momentos.find((m) => m.id === id);

const deMas = (a: readonly Paso[], b: readonly Paso[]) => a.filter((p) => !b.includes(p));

/** Se mueve con un deslizador. Dos recortes, aunque en la receta queden en uno, son dos cambios. */
const deDeslizador = (p: Paso): boolean =>
  esAjuste(p) || p.tipo === 'enderezar' || p.tipo === 'perspectiva';

/** La del deslizador que se ha movido, si es lo único que cambia; ponerlo y quitarlo del todo
 * también es moverlo. */
function claveDe(antes: Receta, ahora: Receta): string | undefined {
  const [nuevos, quitados] = [deMas(ahora.pasos, antes.pasos), deMas(antes.pasos, ahora.pasos)];
  const [nuevo, quitado] = [nuevos[0], quitados[0]];
  const p = nuevo ?? quitado;
  if (nuevos.length > 1 || quitados.length > 1 || !p || !deDeslizador(p)) return undefined;
  if (quitado && quitado.tipo !== p.tipo) return undefined;
  return `${p.tipo}:${(nuevo ? ahora : antes).pasos.indexOf(p)}`;
}

function con(
  h: Historial,
  receta: Receta,
  seleccion: Mascara | undefined,
  deQuien: string | undefined,
  cuando: number,
): Historial {
  if (mismaMascara(seleccion, h.seleccion) && mismaReceta(receta, h.receta)) return h;
  const clave = deQuien ?? claveDe(h.receta, receta);
  const m = momentoDe(h, h.ahora)!;
  const nuevo = { ...h, receta, seleccion };
  if (clave !== undefined && m.clave === clave && !m.sigue) {
    const previo = momentoDe(h, m.antes)!;
    // Volver justo a lo de antes es no haberlo hecho.
    if (mismaMascara(seleccion, previo.seleccion) && mismaReceta(receta, previo.receta)) {
      const quedan = h.momentos.filter((x) => x !== m);
      const sigue = quedan.findLast((x) => x.antes === previo.id)?.id ?? 0;
      return {
        ...nuevo,
        momentos: quedan.map((x) => (x === previo ? { ...x, sigue } : x)),
        ahora: previo.id,
      };
    }
    return {
      ...nuevo,
      momentos: h.momentos.map((x) => (x === m ? { ...m, receta, seleccion, cuando } : x)),
    };
  }
  const id = h.momentos.at(-1)!.id + 1;
  let sale: Historial = {
    ...nuevo,
    momentos: [
      ...h.momentos.map((x) => (x === m ? { ...m, sigue: id } : x)),
      { id, antes: m.id, sigue: 0, receta, seleccion, clave, cuando },
    ],
    ahora: id,
  };
  while (sale.momentos.length > MAX_MOMENTOS) sale = podado(sale);
  return sale;
}

/**
 * Un cambio nuevo. Los seguidos con la misma `clave` (arrastrar un mando de una capa) son uno
 * solo; sin ella lo son los que mueven el mismo deslizador.
 */
export const editar = (h: Historial, receta: Receta, clave?: string, cuando = reloj()): Historial =>
  con(h, receta, h.seleccion, clave, cuando);

/** Lo que había antes de lo que se está haciendo con esa clave: el principio de lo que se arrastra. */
export function alEmpezar(h: Historial, clave?: string): Receta {
  const m = momentoDe(h, h.ahora)!;
  return clave !== undefined && m.clave === clave && !m.sigue
    ? momentoDe(h, m.antes)!.receta
    : h.receta;
}

/**
 * Pone lo que el núcleo termina después de un cambio, que no es otro cambio. Si `de` ya no es la receta de
 * ahora, llega tarde.
 */
export const corregir = (h: Historial, de: Receta, receta: Receta): Historial =>
  h.receta === de
    ? { ...h, receta, momentos: h.momentos.map((m) => (m.id === h.ahora ? { ...m, receta } : m)) }
    : h;

/** Selecciona otra cosa. Se deshace como cualquier cambio. */
export const seleccionar = (
  h: Historial,
  seleccion: Mascara | undefined,
  clave?: string,
  cuando = reloj(),
): Historial => con(h, h.receta, seleccion, clave, cuando);

/** Cambia de una vez la receta y lo seleccionado, que va a donde va la foto. */
export const enmarcar = (h: Historial, receta: Receta, seleccion: Mascara | undefined): Historial =>
  con(h, receta, seleccion, undefined, reloj());

/** Deja la foto sin nada: un cambio como los demás, que se deshace de una vez. */
export const restablecer = (h: Historial): Historial => editar(h, recetaVacia());

/** Olvida el principio, y los futuros que no son el de ahora. */
function podado(h: Historial): Historial {
  const raiz = h.momentos[0]!;
  if (h.ahora === raiz.id) return { ...h, momentos: [{ ...raiz, sigue: 0 }] };
  let nueva = momentoDe(h, h.ahora)!;
  while (nueva.antes !== raiz.id) nueva = momentoDe(h, nueva.antes)!;
  // Cada uno va detrás del suyo, así que con una pasada basta.
  const quedan = new Set([nueva.id]);
  const momentos: Momento[] = [];
  for (const m of h.momentos) {
    if (!quedan.has(m.id) && !quedan.has(m.antes)) continue;
    quedan.add(m.id);
    momentos.push(m === nueva ? { ...m, antes: 0 } : m);
  }
  return { ...h, momentos };
}

const en = (h: Historial, id: number): Historial => {
  const { receta, seleccion } = momentoDe(h, id)!;
  return { ...h, ahora: id, receta, seleccion };
};

export const sePuedeDeshacer = (h: Historial): boolean => momentoDe(h, h.ahora)!.antes !== 0;
export const sePuedeRehacer = (h: Historial): boolean => momentoDe(h, h.ahora)!.sigue !== 0;

/** Va a cualquier momento. Si es de otro futuro, pasa a ser el que se ve. */
export function irA(h: Historial, id: number): Historial {
  let m = momentoDe(h, id);
  if (!m || id === h.ahora) return h;
  const sigue = new Map<number, number>();
  for (; m.antes; m = momentoDe(h, m.antes)!) sigue.set(m.antes, m.id);
  const momentos = h.momentos.map((x) => ({ ...x, sigue: sigue.get(x.id) ?? x.sigue }));
  return en({ ...h, momentos }, id);
}

export const deshacer = (h: Historial): Historial => irA(h, momentoDe(h, h.ahora)!.antes);
export const rehacer = (h: Historial): Historial => irA(h, momentoDe(h, h.ahora)!.sigue);

/** Los momentos que se ven, del principio al último que se puede rehacer. */
export function lineaDe(h: Historial): Momento[] {
  const linea: Momento[] = [];
  for (let m = momentoDe(h, h.ahora); m; m = momentoDe(h, m.antes)) linea.unshift(m);
  for (let m = momentoDe(h, linea.at(-1)!.sigue); m; m = momentoDe(h, m.sigue)) linea.push(m);
  return linea;
}

/** Cuántos futuros salen de cada momento que tiene más de uno. */
export function futurosDe(h: Historial): Map<number, number> {
  const cuantos = new Map<number, number>();
  for (const { antes } of h.momentos) if (antes) cuantos.set(antes, (cuantos.get(antes) ?? 0) + 1);
  return new Map([...cuantos].filter(([, n]) => n > 1));
}

/**
 * Cambia el futuro que se ve desde un momento por el siguiente de los que hay. Si se estaba más
 * allá, se va al final del nuevo.
 */
export function otroFuturo(h: Historial, id: number): Historial {
  const hijos = h.momentos.filter((m) => m.antes === id).map((m) => m.id);
  if (!id || hijos.length < 2) return h;
  const sigue = hijos[(hijos.indexOf(momentoDe(h, id)!.sigue) + 1) % hijos.length]!;
  const momentos = h.momentos.map((m) => (m.id === id ? { ...m, sigue } : m));
  const nuevo = { ...h, momentos };
  for (let m = momentoDe(nuevo, h.ahora); m; m = momentoDe(nuevo, m.antes)) {
    if (m.antes === id) return en(nuevo, lineaDe(en(nuevo, id)).at(-1)!.id);
  }
  return nuevo;
}

// Las capturas no son momentos: volver atrás no las quita.

/** Lo que ocupan entre todas: con el historial y la receta tienen que caber en lo que admite el
 * servicio de una vez. */
const MAX_BYTES_DE_CAPTURAS = 512 * 1024;
const bytesDe = (x: unknown): number => new TextEncoder().encode(JSON.stringify(x)).length;

export const cabeCaptura = ({ capturas, receta }: Historial): boolean =>
  capturas.length < MAX_CAPTURAS &&
  bytesDe(capturas) + bytesDe(receta.pasos) <= MAX_BYTES_DE_CAPTURAS;

/** Guarda la edición como está. Dos hechas a la vez se llevan un milisegundo. */
export function conCaptura(h: Historial, nombre: string, cuando = reloj()): Historial {
  if (!cabeCaptura(h)) return h;
  let suyo = cuando;
  while (h.capturas.some((c) => c.cuando === suyo)) suyo += 1;
  const captura = { ...(nombre && { nombre }), cuando: suyo, pasos: h.receta.pasos };
  return { ...h, capturas: [...h.capturas, captura] };
}

export const sinCaptura = (h: Historial, cuando: number): Historial => ({
  ...h,
  capturas: h.capturas.filter((c) => c.cuando !== cuando),
});

/** Deja la foto como en la captura. Es un cambio más, que se llama como ella: `rotulo`. */
export function restaurada(h: Historial, c: Captura, rotulo: string, cuando = reloj()): Historial {
  const sale = editar(h, { ...h.receta, pasos: c.pasos }, undefined, cuando);
  if (sale.ahora === h.ahora) return h;
  return {
    ...sale,
    momentos: sale.momentos.map((m) => (m.id === sale.ahora ? { ...m, captura: rotulo } : m)),
  };
}

// ---- Lo que se guarda con la foto ----

/** Con las capturas, que van siempre: lo que decide si hay algo sin guardar. */
export const conCapturas = ({ receta, capturas }: Historial): Receta =>
  capturas.length > 0 ? { ...receta, capturas } : receta;

/**
 * La receta con sus capturas y, con sitio para él, su historial: hasta `bytes`, y lo más viejo es
 * lo que se queda fuera. Lo que solo cambió de selección no se guarda.
 */
export function paraGuardar(h: Historial, bytes: number): Receta {
  const historia = bytes > 0 ? plegada(h, bytes) : null;
  return historia ? { ...conCapturas(h), historia } : conCapturas(h);
}

function desplegada(g: Historia): Historial {
  const momentos = g.momentos.map(({ antes = 0, sigue = 0, cuando = 0, captura }, i): Momento => ({
    id: i + 1,
    antes: i && antes + 1,
    sigue: sigue && sigue + 1,
    receta: recetaDeMomento(g, i),
    cuando,
    captura,
  }));
  const ahora = momentos[g.ahora ?? 0]!;
  return { receta: ahora.receta, capturas: [], momentos, ahora: ahora.id };
}

function plegada(entero: Historial, bytes: number): Historia | null {
  for (let h = sinSelecciones(entero); ;) {
    const g = enTablas(h);
    if ((g.pasos?.length ?? 0) <= MAX_PASOS_DE_HISTORIA && bytesDe(g) <= bytes) {
      return g;
    }
    if (h.momentos.length === 1) return null;
    for (let n = Math.ceil(h.momentos.length / 4); n > 0 && h.momentos.length > 1; n -= 1) {
      h = podado(h);
    }
  }
}

/** Junta con el de antes cada momento en el que solo cambió la selección. */
function sinSelecciones(h: Historial): Historial {
  const es = new Map([[0, 0]]);
  const quedan = new Map<number, Momento>();
  for (const { seleccion: _, ...m } of h.momentos) {
    const antes = es.get(m.antes)!;
    const previo = quedan.get(antes);
    const mismo = previo && mismaReceta(previo.receta, m.receta);
    es.set(m.id, mismo ? antes : m.id);
    if (!mismo) quedan.set(m.id, { ...m, antes });
  }
  const momentos = [...quedan.values()].map((m) => {
    let { sigue } = m;
    while (sigue && es.get(sigue) === m.id) sigue = momentoDe(h, sigue)!.sigue;
    return { ...m, sigue };
  });
  return { ...h, momentos, ahora: es.get(h.ahora)! };
}

/** Lo escribe con cada paso una vez. */
function enTablas({ momentos, ahora }: Historial): Historia {
  const [pasos, restos]: [Paso[], Receta[]] = [[], []];
  const vistos = new Map<Paso, number>();
  const tabla =
    <X>(donde: X[], por = new Map<string, number>()) =>
    (x: X): number => {
      const crudo = JSON.stringify(x);
      if (!por.has(crudo)) por.set(crudo, donde.push(x) - 1);
      return por.get(crudo)!;
    };
  const [dePaso, deResto] = [tabla(pasos), tabla(restos)];
  const sitio = new Map(momentos.map((m, i) => [m.id, i]));
  const escritos = momentos.map(({ receta, ...m }): MomentoGuardado => {
    const suyos = receta.pasos.map((p) => {
      if (!vistos.has(p)) vistos.set(p, dePaso(p));
      return vistos.get(p)!;
    });
    const { estados, selecciones, ayudas } = receta;
    const resto = deResto({
      version: 1,
      pasos: [],
      ...(estados && { estados }),
      ...(selecciones && { selecciones }),
      ...(ayudas && { ayudas }),
    });
    const [antes, sigue] = [sitio.get(m.antes) ?? 0, sitio.get(m.sigue) ?? 0];
    return {
      ...(antes && { antes }),
      ...(sigue && { sigue }),
      ...(suyos.length > 0 && { pasos: suyos }),
      ...(resto && { resto }),
      ...(m.cuando && { cuando: m.cuando }),
      ...(m.captura && { captura: m.captura }),
    };
  });
  const enEl = sitio.get(ahora)!;
  return {
    ...(pasos.length > 0 && { pasos }),
    ...((restos.length > 1 || !mismaReceta(restos[0]!, recetaVacia())) && { restos }),
    momentos: escritos,
    ...(enEl && { ahora: enEl }),
  };
}

// ---- Qué pasó ----

/** La parte de un paso que se mueve, se gira o se estira. */
export const EN_SU_SITIO = 'sitio';
const DE_SITIO = [
  'x',
  'y',
  'ancho',
  'alto',
  'angulo',
  'tamanyo',
  'estirar',
  'inclinar',
  'dx',
  'dy',
  'escala',
  'escalay',
];

/** Lo que pasó, para decirlo: a qué paso y, si fue en una sola cosa suya, en cuál. */
export interface Cambio {
  que:
    | 'principio'
    | 'poner'
    | 'quitar'
    | 'cambiar'
    | 'ordenar'
    | 'varios'
    | 'restablecer'
    | 'captura'
    | 'seleccion'
    | 'ayudas'
    | 'estados'
    | 'selecciones';
  paso?: Paso;
  parte?: string;
}

/** Qué pasó en un momento, comparado con el de antes. Sin él, es el principio. */
export function queCambio(antes: Momento | undefined, m: Momento): Cambio {
  if (m.captura) return { que: 'captura' };
  if (!antes) return { que: 'principio' };
  const [a, b] = [antes.receta, m.receta];
  if (b.pasos.length === 0 && a.pasos.length > 1) return { que: 'restablecer' };
  const enPasos = enLosPasos(a.pasos, b.pasos);
  if (enPasos) return enPasos;
  const otro = (de: 'estados' | 'selecciones') =>
    JSON.stringify(a[de] ?? []) !== JSON.stringify(b[de] ?? []);
  if (otro('estados')) return { que: 'estados' };
  if (otro('selecciones')) return { que: 'selecciones' };
  return { que: mismaMascara(antes.seleccion, m.seleccion) ? 'ayudas' : 'seleccion' };
}

const mismoPaso = (a: Paso, b: Paso): boolean =>
  a === b || (a.tipo === b.tipo && pasoCanonico(a) === pasoCanonico(b));

/** Cada uno con lo que hace él, sin los que lleva dentro. */
const sueltos = (pasos: readonly Paso[]): (readonly [Paso, string])[] =>
  conLasDeDentro(pasos).map((p) => [p, pasoCanonico({ ...p, pasos: [] })]);

/** Quita de `de` una vez cada uno de `otros`. */
function sinLos(
  de: readonly (readonly [Paso, string])[],
  otros: readonly (readonly [Paso, string])[],
): Paso[] {
  const cuantos = new Map<string, number>();
  for (const [, k] of otros) cuantos.set(k, (cuantos.get(k) ?? 0) + 1);
  return de
    .filter(([, k]) => {
      const n = cuantos.get(k) ?? 0;
      cuantos.set(k, n - 1);
      return n <= 0;
    })
    .map(([p]) => p);
}

function enLosPasos(a: readonly Paso[], b: readonly Paso[]): Cambio | null {
  let [desde, hastaA, hastaB] = [0, a.length, b.length];
  while (desde < hastaA && desde < hastaB && mismoPaso(a[desde]!, b[desde]!)) desde += 1;
  while (hastaA > desde && hastaB > desde && mismoPaso(a[hastaA - 1]!, b[hastaB - 1]!)) {
    hastaA -= 1;
    hastaB -= 1;
  }
  if (desde === hastaA && desde === hastaB) return null;
  const [habia, hay] = [sueltos(a.slice(desde, hastaA)), sueltos(b.slice(desde, hastaB))];
  const [nuevos, quitados] = [sinLos(hay, habia), sinLos(habia, hay)];
  // Recortar o girar mueve además todo lo que va encima.
  const marco = nuevos.findLast(esDeGeometria) ?? quitados.findLast(esDeGeometria);
  if (marco) return { que: 'cambiar', paso: marco };
  const [n, q] = [nuevos[0], quitados[0]];
  if (!n && !q) return { que: 'ordenar' };
  if (n && !q && unoSolo(nuevos)) return deUno('poner', n);
  if (q && !n && unoSolo(quitados)) return deUno('quitar', q);
  if (n && q && nuevos.length === 1 && quitados.length === 1 && n.tipo === q.tipo) {
    const parte = parteDe(q, n);
    return { que: 'cambiar', paso: n, ...(parte && { parte }) };
  }
  return { que: 'varios' };
}

/** Uno, con todo lo que lleve dentro. */
const unoSolo = (x: readonly Paso[]): boolean =>
  x.length === 1 || conLasDeDentro([x[0]!]).length === x.length;

/** Un deslizador no se pone ni se quita, se mueve; y un retoque se hace. */
const deUno = (que: 'poner' | 'quitar', paso: Paso): Cambio => ({
  que: esAjuste(paso) || (que === 'poner' && !esCapa(paso)) ? 'cambiar' : que,
  paso,
});

/** En qué se diferencian: un parámetro, un campo o su sitio. Si es en más de una cosa, nada. */
function parteDe(a: Paso, b: Paso): string | undefined {
  const distintas = (x: object, y: object): string[] => {
    const [u, v] = [x, y] as [Record<string, unknown>, Record<string, unknown>];
    return [...new Set([...Object.keys(u), ...Object.keys(v)])].filter(
      (k) => JSON.stringify(u[k]) !== JSON.stringify(v[k]),
    );
  };
  const todas = distintas(a, b)
    .filter((k) => k !== 'params' && k !== 'pasos')
    .concat(distintas(a.params ?? {}, b.params ?? {}));
  const [una] = todas;
  if (todas.length === 1 && una !== 'x' && una !== 'y') return una;
  return todas.every((k) => DE_SITIO.includes(k)) ? EN_SU_SITIO : undefined;
}
