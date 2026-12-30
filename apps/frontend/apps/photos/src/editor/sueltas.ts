/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El árbol de capas: los pasos que no son ni un deslizador ni geometría, y los de dentro de
 * los grupos. Se nombran por su ORDEN entre ellos, cada grupo delante de lo suyo: mover un
 * deslizador cambia los sitios de la receta, y ese no.
 *
 * Las nativas hacen lo mismo con `apps/nucleo/photos/arbol`, y los dos pasan los casos de su
 * `testdata/arbol.json`.
 */
import { contiene } from '@sytue/i18n';
import { esAjuste } from './ajustes.js';
import type { Consulta } from './compuestas.js';
import {
  admite,
  conLasDeDentro,
  esCapa,
  esContenido,
  esDeGeometria,
  MAX_NIVELES,
  type Paso,
  type Receta,
  type TipoPaso,
} from './receta.js';
import { esContenedor } from './retoques.js';
import { esCompuesta } from './trazado.js';

export interface Suelta {
  paso: Paso;
  /** Sus sitios, desde la lista de la receta hacia dentro. */
  ruta: readonly number[];
}

export const sueltasDe = (r: Receta): Suelta[] =>
  r.pasos.flatMap((paso, i) =>
    // La lente va en los ajustes, con la perspectiva.
    esDeGeometria(paso) || esAjuste(paso) || paso.tipo === 'lente' ? [] : ramaDe(paso, [i]),
  );

/** Las de una proyección no cuentan: son las de otra foto. */
const ramaDe = (paso: Paso, ruta: readonly number[]): Suelta[] => [
  { paso, ruta },
  ...(esContenedor(paso) ? (paso.pasos ?? []) : []).flatMap((p, i) => ramaDe(p, [...ruta, i])),
];

/** Dónde ha quedado una capa después de moverla. */
export const sitioDe = (r: Receta, paso: Paso): number | null => {
  const n = sueltasDe(r).findIndex((s) => s.paso === paso);
  return n < 0 ? null : n;
};

/** Cambia la lista en la que está una ruta: la de la receta o la de un grupo. */
function conLista(
  pasos: readonly Paso[],
  ruta: readonly number[],
  como: (lista: readonly Paso[], i: number) => Paso[],
): Paso[] {
  const [i, ...resto] = ruta;
  if (resto.length === 0) return como(pasos, i!);
  const grupo = pasos[i!]!;
  return pasos.with(i!, { ...grupo, pasos: conLista(grupo.pasos ?? [], resto, como) });
}

const enSuSitio = (
  r: Receta,
  { ruta }: Suelta,
  como: (lista: readonly Paso[], i: number) => Paso[],
): Receta => ({ ...r, pasos: conLista(r.pasos, ruta, como) });

/** Cambia la capa `n`, o la quita con `null`. Las enlazadas con ella cambian igual. */
export function conSuelta(r: Receta, n: number, como: (p: Paso) => Paso | null): Receta {
  const s = sueltasDe(r)[n];
  if (!s) return r;
  const nueva = como(s.paso);
  if (nueva === s.paso) return r;
  const hecha = enSuSitio(r, s, (lista, i) => lista.toSpliced(i, 1, ...(nueva ? [nueva] : [])));
  return nueva?.enlace && nueva.enlace === s.paso.enlace
    ? { ...hecha, pasos: conEnlazadas(hecha.pasos, s.paso, nueva) }
    : hecha;
}

/** Lo mismo a varias: de la última a la primera, para que quitar una no mueva a las demás. */
export const conSueltas = (
  r: Receta,
  cuales: Iterable<number>,
  como: (p: Paso) => Paso | null,
): Receta => [...cuales].sort((a, b) => b - a).reduce((x, n) => conSuelta(x, n, como), r);

export const conParams = (p: Paso, params: Record<string, number>): Paso => ({
  ...p,
  params: { ...p.params, ...params },
});

// ── Poner, copiar y mover ───────────────────────────────────────────────────

/**
 * Pone una capa justo encima de la `sobre`, o dentro si es un grupo sin estrenar; sin ella,
 * encima de todas. El retoque va al final de la capa de retoque elegida, o de la foto; y lo que no cabe
 * donde está la elegida, encima de lo que la lleva.
 */
export function anyadida(r: Receta, paso: Paso, sobre: number | null = null): Receta {
  const s = sueltasDe(r);
  const elegida = sobre === null ? undefined : s[sobre];
  const madreDe = (una: Suelta) => s.findLast((x) => dentroDe(una, x));
  // Lo de dentro de una capa de retoque: es ella la elegida.
  let junto = elegida && !esCapa(elegida.paso) ? madreDe(elegida) : elegida;
  for (let en = junto && madreDe(junto); en && esCapa(paso) && !cabeEn(en.paso, paso);) {
    junto = en;
    en = madreDe(en);
  }
  if (junto && cabeEn(junto.paso, paso) && (!junto.paso.pasos?.length || !esCapa(paso))) {
    return enSuSitio(r, junto, (lista, i) => lista.with(i, conDentro(junto.paso, paso)));
  }
  if (!junto || !esCapa(paso)) return { ...r, pasos: [...r.pasos, paso] };
  return enSuSitio(r, junto, (lista, i) => lista.toSpliced(i + 1, 0, paso));
}

/** ¿Puede colgar una capa de otra? */
export const cabeEn = (p: Paso, d: Paso): boolean => esContenedor(p) && admite(p, d);

const conDentro = (grupo: Paso, paso: Paso): Paso => ({
  ...grupo,
  pasos: [...(grupo.pasos ?? []), paso],
});

/** Deja otra igual justo encima; devuelve también la copia. */
export function duplicada(r: Receta, n: number): [Receta, Paso | null] {
  const s = sueltasDe(r)[n];
  if (!s) return [r, null];
  const copia = { ...s.paso };
  return [enSuSitio(r, s, (lista, i) => lista.toSpliced(i + 1, 0, copia)), copia];
}

const mismaLista = (a: Suelta, b: Suelta): boolean =>
  a.ruta.length === b.ruta.length && a.ruta.slice(0, -1).every((x, i) => x === b.ruta[i]);

/**
 * La capa con la que se cruzaría al subirla (1) o bajarla (−1), o `null`: la de al lado en su
 * lista. El retoque va siempre por debajo de las capas, y no se cruza con ellas.
 */
export function vecinaDe(r: Receta, n: number, hacia: 1 | -1): number | null {
  const s = sueltasDe(r);
  const una = s[n];
  if (!una) return null;
  for (let m = n + hacia; s[m]; m += hacia) {
    if (mismaLista(s[m]!, una) && esCapa(s[m]!.paso) === esCapa(una.paso)) return m;
  }
  return null;
}

export function movida(r: Receta, n: number, hacia: 1 | -1): Receta {
  const m = vecinaDe(r, n, hacia);
  if (m === null) return r;
  const s = sueltasDe(r);
  const [a, b] = [s[n]!, s[m]!];
  return enSuSitio(r, a, (lista, i) => lista.with(i, b.paso).with(b.ruta.at(-1)!, a.paso));
}

const dentroDe = (a: Suelta, grupo: Suelta): boolean =>
  a.ruta.length > grupo.ruta.length && grupo.ruta.every((x, i) => x === a.ruta[i]);

/** La capa de retoque elegida, o la que lleva dentro el paso elegido. */
export function capaDeRetoque(r: Receta, n: number | null): Paso | null {
  const s = sueltasDe(r);
  const una = n === null ? undefined : s[n];
  if (!una) return null;
  if (una.paso.tipo === 'retoque') return una.paso;
  return s.find((x) => x.paso.tipo === 'retoque' && dentroDe(una, x))?.paso ?? null;
}

/**
 * Los pasos de licuar que hacen una sola malla, que son los seguidos: con los del elegido, si es de
 * esos, o los últimos que haya.
 */
export function tandaDeLicuar(r: Receta, n: number | null): number[] {
  const s = sueltasDe(r);
  const esDeLicuar = (i: number) => s[i]?.paso.tipo === 'licuar';
  const suya = n !== null && esDeLicuar(n) ? n : s.findLastIndex((x) => x.paso.tipo === 'licuar');
  if (suya < 0) return [];
  const tanda = [suya];
  for (const hacia of [-1, 1]) {
    for (let i = suya + hacia; esDeLicuar(i) && mismaLista(s[i]!, s[suya]!); i += hacia) {
      tanda.push(i);
    }
  }
  return tanda.sort((a, b) => a - b);
}

/** Con otro paso justo detrás de la `n`, en su misma lista. */
export function conDetras(r: Receta, n: number, paso: Paso): Receta {
  const s = sueltasDe(r)[n];
  return s ? enSuSitio(r, s, (lista, i) => lista.toSpliced(i + 1, 0, paso)) : r;
}

/** Lo hondo que es un grupo, contando los que lleva dentro. */
const fondoDe = (p: Paso): number =>
  esContenedor(p) ? 1 + Math.max(0, ...(p.pasos ?? []).map(fondoDe)) : 0;

export type Donde = 'encima' | 'debajo' | 'dentro';

/** Lleva una capa junto a otra o dentro de un grupo. Donde no cabe, no la mueve. */
export function llevada(r: Receta, n: number, junto: number, donde: Donde): Receta {
  const s = sueltasDe(r);
  const [una, otra] = [s[n], s[junto]];
  if (!una || !otra || n === junto || dentroDe(otra, una)) return r;
  const nivel = otra.ruta.length - (donde === 'dentro' ? 0 : 1);
  const en = donde === 'dentro' ? otra : s.findLast((x) => dentroDe(otra, x));
  // En la receta hay de todo, pero el retoque no se cruza con las capas.
  if (en ? !cabeEn(en.paso, una.paso) : esCapa(una.paso) !== esCapa(otra.paso)) return r;
  if (nivel + fondoDe(una.paso) > MAX_NIVELES) return r;
  // La marca guarda el sitio: quitar la capa mueve los de detrás.
  const marca: Paso = { tipo: 'grupo' };
  const con = enSuSitio(r, una, (lista, i) => lista.with(i, marca));
  const destino = sueltasDe(con)[junto - (junto > n ? conLasDeDentro([una.paso]).length - 1 : 0)]!;
  const puesta = enSuSitio(con, destino, (lista, i) => {
    return donde === 'dentro'
      ? lista.with(i, conDentro(lista[i]!, una.paso))
      : lista.toSpliced(donde === 'encima' ? i + 1 : i, 0, una.paso);
  });
  const hueco = sueltasDe(puesta).find((x) => x.paso === marca)!;
  return enSuSitio(puesta, hueco, (lista, i) => lista.toSpliced(i, 1));
}

/**
 * Saca una capa de su grupo y la deja encima de él. Un paso de retoque, que ahí no puede estar, va
 * con los de la foto.
 */
export function sacada(r: Receta, n: number): Receta {
  const s = sueltasDe(r);
  const una = s[n];
  const grupo = una && s.findLastIndex((x, i) => i < n && dentroDe(una, x));
  if (una && una.ruta.length > 1 && !esCapa(una.paso)) {
    const sin = enSuSitio(r, una, (lista, i) => lista.toSpliced(i, 1));
    return { ...sin, pasos: [...sin.pasos, una.paso] };
  }
  return grupo === undefined || grupo < 0 ? r : llevada(r, n, grupo, 'encima');
}

/** Junta en un grupo las capas elegidas, donde estaba la de más arriba. */
export function agrupadas(r: Receta, cuales: Iterable<number>): [Receta, Paso | null] {
  const s = sueltasDe(r);
  const elegidas = [...new Set(cuales)]
    .sort((a, b) => a - b)
    .flatMap((n) => (s[n] && esCapa(s[n].paso) ? [s[n]] : []));
  // Con su grupo elegido, la de dentro ya va con él.
  const sueltas = elegidas.filter((x) => !elegidas.some((y) => dentroDe(x, y)));
  const arriba = sueltas.at(-1);
  if (!arriba) return [r, null];
  const grupo: Paso = { tipo: 'grupo', pasos: sueltas.map((x) => x.paso) };
  if (arriba.ruta.length - 1 + fondoDe(grupo) > MAX_NIVELES) return [r, null];
  const en = s.findLast((x) => dentroDe(arriba, x));
  if (en && !cabeEn(en.paso, grupo)) return [r, null];
  const junto = enSuSitio(r, arriba, (lista, i) => lista.with(i, grupo));
  const quitar = sueltas.slice(0, -1).map((x) => s.indexOf(x));
  return [
    quitar
      .toReversed()
      .reduce((x, n) => enSuSitio(x, sueltasDe(x)[n]!, (lista, i) => lista.toSpliced(i, 1)), junto),
    grupo,
  ];
}

/** ¿Se puede deshacer, y dejar sueltas las de dentro? */
export const esDesagrupable = (p: Paso): boolean => p.tipo === 'grupo' || esCompuesta(p);

/**
 * Deja las capas de un grupo, o las de una forma compuesta, donde estaba él. Su opacidad y su máscara se van
 * con él. Lo que hacía cada forma con las de debajo no dice nada fuera.
 */
export function desagrupada(r: Receta, n: number): Receta {
  const s = sueltasDe(r)[n];
  if (!s || !esDesagrupable(s.paso)) return r;
  return enSuSitio(r, s, (lista, i) => lista.toSpliced(i, 1, ...(s.paso.pasos ?? [])));
}

/** Dónde han quedado, de las que aún están. */
const puestosDe = (r: Receta, pasos: readonly Paso[]): number[] =>
  sueltasDe(r).flatMap(({ paso }, n) => (pasos.includes(paso) ? [n] : []));

/**
 * Cambia cada una de esas capas por la suya de `por`, o la quita con `null`, y dice en qué puesto han quedado.
 * Las enlazadas con ellas no cambian: lo que se le hace a una curva es solo suyo.
 */
export function repuestas(
  r: Receta,
  cuales: readonly number[],
  por: readonly (Paso | null)[],
): [Receta, number[]] {
  const s = sueltasDe(r);
  const hecha = cuales
    .map((n, i) => ({ n, suelta: s[n], paso: por[i] ?? null }))
    // De la de más arriba a la de más abajo, vengan como vengan, para que quitar una no mueva a las demás.
    .toSorted((x, y) => y.n - x.n)
    .reduce(
      (x, { suelta, paso }) =>
        suelta
          ? enSuSitio(x, suelta, (lista, i) => lista.toSpliced(i, 1, ...(paso ? [paso] : [])))
          : x,
      r,
    );
  return [
    hecha,
    puestosDe(
      hecha,
      por.filter((p) => p !== null),
    ),
  ];
}

/**
 * Pone unas capas donde estaba la de más arriba de otras, que se van, y dice dónde han quedado. Si no caben ahí,
 * no cambia nada y no dice ninguna.
 */
export function sustituidas(
  r: Receta,
  cuales: readonly number[],
  por: readonly Paso[],
): [Receta, number[]] {
  const s = sueltasDe(r);
  const todas = cuales.toSorted((a, b) => a - b).flatMap((n) => s[n] ?? []);
  const elegidas = todas.filter((x) => !todas.some((y) => dentroDe(x, y)));
  const arriba = elegidas.at(-1);
  if (!arriba) return [r, []];
  const en = s.findLast((x) => dentroDe(arriba, x));
  const nivel = arriba.ruta.length - 1;
  if (por.some((p) => nivel + fondoDe(p) > MAX_NIVELES || (en && !cabeEn(en.paso, p)))) {
    return [r, []];
  }
  const puestas = enSuSitio(r, arriba, (lista, i) => lista.toSpliced(i, 1, ...por));
  const hecha = elegidas
    .slice(0, -1)
    .toReversed()
    .reduce((x, una) => enSuSitio(x, una, (lista, i) => lista.toSpliced(i, 1)), puestas);
  return [hecha, puestosDe(hecha, por)];
}

/** La capa con UNA parte de su máscara compuesta como si fuera la suya: la que se retoca. */
export function conParte(p: Paso, i: number, como: (p: Paso) => Paso | null): Paso | null {
  const { mascara } = p;
  const parte = mascara?.partes?.[i];
  if (!mascara?.partes || !parte) return como(p);
  const nueva = como({ ...p, mascara: parte });
  return (
    nueva && {
      ...nueva,
      mascara: { ...mascara, partes: mascara.partes.with(i, { ...parte, ...nueva.mascara }) },
    }
  );
}

// ── Capas enlazadas ─────────────────────────────────────────────────────────

/** Lo que comparten las enlazadas, y cada una puede guardarse para sí (`propios`). */
export const COMPARTIDO = ['opacidad', 'sitio', 'mezcla', 'mascara', 'efectos'] as const;
export type Compartido = (typeof COMPARTIDO)[number];

const DE_SITIO = [
  'x',
  'y',
  'ancho',
  'alto',
  'angulo',
  'tamanyo',
  'estirar',
  'inclinar',
  'espejoh',
  'espejov',
];
const CAMPOS = {
  mezcla: 'mezcla',
  fusion: 'mezcla',
  recorta: 'mezcla',
  mascara: 'mascara',
  efectos: 'efectos',
  oculto: '',
} as const satisfies Partial<Record<keyof Paso, Compartido | ''>>;
/** Los que solo dicen algo en una capa del mismo tipo. */
const DE_SU_TIPO = ['puntos', 'paradas', 'texto', 'tabla', 'foto', 'edicion'] as const;

/** Lleva a las del mismo enlace lo que ha cambiado entre `antes` y `ahora`. */
function conEnlazadas(pasos: readonly Paso[], antes: Paso, ahora: Paso): Paso[] {
  return pasos.map((p) => {
    const con =
      p.pasos && esContenedor(p) ? { ...p, pasos: conEnlazadas(p.pasos, antes, ahora) } : p;
    return p !== ahora && p.enlace === ahora.enlace ? copiado(con, antes, ahora) : con;
  });
}

function copiado(p: Paso, antes: Paso, ahora: Paso): Paso {
  const suyo = (que: string) => que !== '' && !!p.propios?.includes(que);
  const params = { ...p.params };
  for (const [nombre, v] of Object.entries(ahora.params ?? {})) {
    if (antes.params?.[nombre] === v) continue;
    const general = nombre === 'opacidad' || nombre === 'interior';
    if (suyo(general ? 'opacidad' : DE_SITIO.includes(nombre) ? 'sitio' : '')) continue;
    if (general || p.tipo === ahora.tipo) params[nombre] = v;
  }
  const nueva: Paso = { ...p, params };
  const llevar = (campo: keyof Paso) => {
    if (antes[campo] === ahora[campo]) return;
    if (ahora[campo] === undefined) delete nueva[campo];
    else Object.assign(nueva, { [campo]: ahora[campo] });
  };
  for (const [campo, que] of Object.entries(CAMPOS)) {
    if (!suyo(que)) llevar(campo as keyof typeof CAMPOS);
  }
  if (p.tipo === ahora.tipo) DE_SU_TIPO.forEach(llevar);
  return nueva;
}

/** Enlaza varias capas: lo que se le haga a una se le hace a todas. */
export function enlazadas(r: Receta, cuales: Iterable<number>): Receta {
  const usados = new Set(sueltasDe(r).map((s) => s.paso.enlace));
  let i = 1;
  while (usados.has(`e${i}`)) i += 1;
  return conSueltas(r, cuales, (p) => ({ ...p, enlace: `e${i}` }));
}

/** La suelta; si solo queda otra con su enlace, tampoco está enlazada con nadie. */
export function desenlazada(r: Receta, n: number): Receta {
  const s = sueltasDe(r);
  const enlace = s[n]?.paso.enlace;
  if (!enlace) return r;
  const suyas = s.flatMap((x, i) => (x.paso.enlace === enlace ? [i] : []));
  return conSueltas(r, suyas.length <= 2 ? suyas : [n], ({ enlace: _, propios: __, ...p }) => p);
}

// ── Buscar, aislar y estados ────────────────────────────────────────────────

/** ¿Es de las que se buscan? `nombre` es el que se enseña de una capa. */
export const cumple = (p: Paso, c: Consulta, nombre: (p: Paso) => string): boolean =>
  (c.etiqueta === undefined || (p.etiqueta ?? 0) === c.etiqueta) &&
  (!c.tipo || p.tipo === c.tipo) &&
  (c.bloqueo === undefined || !!p.bloqueo === c.bloqueo) &&
  (!c.nombre || contiene(nombre(p), c.nombre));

const conVista = ({ oculto: _, ...p }: Paso, seVe: boolean): Paso =>
  seVe ? p : { ...p, oculto: true };

/** La misma cuenta en todas las capas; las de dentro, antes que su grupo. */
const enTodas = (r: Receta, como: (p: Paso, s: Suelta) => Paso): Receta =>
  sueltasDe(r).reduceRight(
    (x, s) => enSuSitio(x, s, (lista, i) => lista.with(i, como(lista[i]!, s))),
    r,
  );

/** Los nombres de lo que enseña una separación: la mitad de la luz o la del detalle. */
const VER = { luz: 1, detalle: 2 } as const;

/**
 * Solo esa capa, con los grupos en los que está: lo que enseña «Aislar». Las que ponen algo,
 * sin la foto; un ajuste sin foto no tendría nada que ajustar, ni una copia qué copiar. De una
 * separación, la mitad en la que esté.
 */
export function aislada(r: Receta, n: number): Receta {
  const todas = sueltasDe(r);
  const una = todas[n];
  if (!una) return r;
  /** La separación, con la mitad por la que se llega hasta la aislada. */
  const separa = (s: Suelta) => s.paso.tipo === 'separacion' && dentroDe(una, s);
  const mitad = (s: Suelta) => s.paso.pasos![una.ruta[s.ruta.length]!]!;
  const sola = enTodas(r, (p, s) => {
    if (s.paso === una.paso || dentroDe(una, s)) {
      // Recortada a otra que ya no se ve, tampoco se vería ella.
      const { recorta: _, ...suelta } = p;
      if (!separa(s)) return conVista(suelta, true);
      return conVista(
        conParams(suelta, { ver: mitad(s).params?.alta ? VER.detalle : VER.luz }),
        true,
      );
    }
    return dentroDe(s, una) ? p : conVista(p, false);
  });
  const sinFoto: Paso = { tipo: 'relleno', params: { r: 0, g: 0, b: 0 }, mezcla: 'borrar' };
  const copia = conLasDeDentro([una.paso]).some((p) => p.tipo === 'copia');
  return esContenido(una.paso) && !copia && !todas.some(separa)
    ? { ...sola, pasos: sola.pasos.toSpliced(una.ruta[0]!, 0, sinFoto) }
    : sola;
}

const hastaEn = (
  pasos: readonly Paso[],
  [i, ...resto]: readonly number[],
  conElla: boolean,
  hondo = 0,
): Paso[] =>
  pasos.flatMap((p, k) => {
    if (k === i && resto.length > 0) {
      return [{ ...p, pasos: hastaEn(p.pasos ?? [], resto, conElla, hondo + 1) }];
    }
    return k < i! || (conElla && k === i) || (hondo === 0 && !esCapa(p)) ? [p] : [];
  });

/**
 * Lo que hay por debajo de una capa: lo que le llega para que lo cambie. `conElla`, y lo que deja.
 * El retoque va siempre antes que las capas, esté donde esté.
 */
export function hasta(r: Receta, n: number, conElla = false): Receta {
  const s = sueltasDe(r)[n];
  return s ? { ...r, pasos: hastaEn(r.pasos, s.ruta, conElla) } : r;
}

/** Guarda qué capas se ven, o la consulta que las elige. El que se llame igual se cambia. */
export function conEstado(r: Receta, nombre: string, consulta?: Consulta): Receta {
  const limpia = sinEstado(r, nombre);
  const estados = [...(limpia.estados ?? []), { nombre, ...(consulta ? { consulta } : {}) }];
  return consulta
    ? { ...limpia, estados }
    : {
        ...enTodas(limpia, (p) => ({ ...p, vistas: { ...p.vistas, [nombre]: !p.oculto } })),
        estados,
      };
}

export function sinEstado(r: Receta, nombre: string): Receta {
  if (!r.estados?.some((e) => e.nombre === nombre)) return r;
  const { estados, ...resto } = r;
  const quedan = estados.filter((e) => e.nombre !== nombre);
  return {
    ...enTodas(resto, ({ vistas, ...p }) => {
      const { [nombre]: _, ...otras } = vistas ?? {};
      return Object.keys(otras).length > 0 ? { ...p, vistas: otras } : p;
    }),
    ...(quedan.length > 0 ? { estados: quedan } : {}),
  };
}

/** Deja las capas como en un estado guardado; las que no conocía se quedan como están. */
export function aplicado(r: Receta, estado: string, nombre: (p: Paso) => string): Receta {
  const e = r.estados?.find((x) => x.nombre === estado);
  if (!e) return r;
  const { consulta } = e;
  return enTodas(r, (p) => {
    if (!consulta) {
      const seVe = p.vistas?.[estado];
      return seVe === undefined ? p : conVista(p, seVe);
    }
    if (cumple(p, consulta, nombre)) return conVista(p, true);
    // Esconder el grupo escondería también las suyas que sí la cumplen.
    const lleva = conLasDeDentro(p.pasos ?? []).some((x) => cumple(x, consulta, nombre));
    return consulta.resto && !lleva ? conVista(p, false) : p;
  });
}

/** Los tipos que hay en la receta, para filtrar por ellos. */
export const tiposDe = (r: Receta): TipoPaso[] => [
  ...new Set(sueltasDe(r).map((s) => s.paso.tipo)),
];
