/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Cómo se retoca: las maneras de corregir, y las opciones con las que trabajan las herramientas.
 * Las nativas leen lo mismo de `catalogo.json`, y lo que se calcula va también en
 * `apps/nucleo/photos/retoque`: los dos pasan los casos de su `testdata/retoque.json`.
 */
import type { PhotosMessageKey as Clave } from '../i18n/index.js';
import { mandosDe, type Mando } from './catalogo.js';
import type { Cobertura } from './nucleo.js';
import { enLaZona, redondeado, trazoMovido, type Punto } from './pincelada.js';
import { camino } from './pintura.js';
import { esZona, type Paso, type TipoPaso, type Trazo } from './receta.js';
import { pinceladasDe } from './retoques.js';
import { aMarco, largoEnElMarco, type Transformacion } from './transformacion.js';

const enUno = (v: number): number => redondeado(Math.min(1, Math.max(-1, v)));

/** Las maneras de corregir, y cómo se usa cada una. */
export const CORRECTORES = {
  pincel: { rotulo: 'editor.healBrush', pista: 'editor.healHint' },
  mancha: { rotulo: 'editor.blemish', pista: 'editor.blemishHint' },
  parche: { rotulo: 'editor.patch', pista: 'editor.patchHint' },
  rellenar: { rotulo: 'editor.contentFill', pista: 'editor.contentFillHint' },
} as const satisfies Record<string, { rotulo: Clave; pista: Clave }>;
export type Corrector = keyof typeof CORRECTORES;

/** Lo que se lleva un parche: lo de otro sitio a lo rodeado, o lo rodeado a otro sitio. */
export const PARCHES = {
  tapar: 'editor.patchCover',
  copiar: 'editor.patchCopy',
} as const satisfies Record<string, Clave>;
export type Parche = keyof typeof PARCHES;

export const DE_PARTIDA = {
  corrector: 'pincel' as Corrector,
  parche: 'tapar' as Parche,
  /** De dónde copia el corrector lo dice quien edita, como al clonar. */
  aMano: false,
  /** El sitio del que se copia va con el pincel de un trazo a otro. */
  alineado: true,
  /** En una capa de retoque, y no en la foto. */
  aparte: false,
  giro: 0,
  escala: 1,
  espejoh: 0,
  espejov: 0,
  solotextura: 0,
  transparente: 0,
  /** De los de aclarar y oscurecer: en qué tonos, y si el color se queda como estaba. */
  tonos: 0,
  conserva: 1,
  /** De licuar: cómo pierde fuerza el pincel hacia su borde. */
  perfil: 0,
};
export type OpcionesDeRetoque = typeof DE_PARTIDA;

const DE_LO_COPIADO = ['giro', 'escala', 'espejoh', 'espejov'] as const;
const DE_CORREGIR = ['solotextura', 'transparente'] as const;

/** Los mandos de lo que se copia; al corregir hay más. */
export const mandosDeCopiar = (tipo: 'clonar' | 'corregir'): Mando[] => {
  const cuales: readonly string[] =
    tipo === 'clonar' ? DE_LO_COPIADO : [...DE_LO_COPIADO, ...DE_CORREGIR];
  return mandosDe(tipo).filter((x) => 'p' in x && typeof x.p === 'string' && cuales.includes(x.p));
};

/**
 * Los parámetros que añaden esas opciones: solo las que cambian algo, que con las demás sabe esta
 * página. `pivote` es el punto que se pinta con lo de debajo del origen, y alrededor del que gira.
 */
export function paramsDeCopiar(
  op: OpcionesDeRetoque,
  tipo: TipoPaso,
  pivote: Punto | null,
): Record<string, number> {
  const colocado: [string, number][] = DE_LO_COPIADO.filter((p) => op[p] !== DE_PARTIDA[p]).map(
    (p) => [p, op[p]],
  );
  const deMas: [string, number][] =
    tipo === 'corregir' ? DE_CORREGIR.filter((p) => op[p] !== 0).map((p) => [p, op[p]]) : [];
  const donde = colocado.length > 0 && pivote ? { x: pivote[0], y: pivote[1] } : {};
  return { ...Object.fromEntries(colocado), ...donde, ...Object.fromEntries(deMas) };
}

/** De dónde se copia lo que se está pintando. */
export interface Copiando {
  desfase: Punto;
  /** El punto que se pintó con lo que hay justo en el origen. */
  pivote: Punto;
}

/** Lo que copia un trazo que empieza en `p`, si el origen es ese. */
export const desdeDonde = (origen: Punto, [x, y]: Punto): Copiando => ({
  desfase: [enUno(origen[0] - x), enUno(origen[1] - y)],
  pivote: [redondeado(x), redondeado(y)],
});

/** De dónde sale lo que se pinta en `p`: girado y a su tamaño, alrededor del pivote. */
export function deDondeSale(
  op: Pick<OpcionesDeRetoque, (typeof DE_LO_COPIADO)[number]>,
  [x, y]: Punto,
  { desfase, pivote }: Copiando,
  [w, h]: Punto,
): Punto {
  const a = (op.giro * Math.PI) / 180;
  const [dx, dy] = [(x - pivote[0]) * w, (y - pivote[1]) * h];
  const u = ((dx * Math.cos(a) + dy * Math.sin(a)) / op.escala) * (op.espejoh ? -1 : 1);
  const v = ((dy * Math.cos(a) - dx * Math.sin(a)) / op.escala) * (op.espejov ? -1 : 1);
  return [pivote[0] + desfase[0] + u / w, pivote[1] + desfase[1] + v / h];
}

/**
 * ¿Cae el trazo entero dentro de lo que está cogido? Entonces recortarlo no le cambiaría nada, y
 * sin recortar lo pinta esta página.
 */
export function dentroDe(coge: Cobertura, tx: Transformacion, t: Trazo): boolean {
  const { width: w, height: h, data } = coge;
  const cogido = ([u, v]: Punto): boolean =>
    u >= 0 && v >= 0 && u < 1 && v < 1 && data[Math.floor(v * h) * w + Math.floor(u * w)] === 255;
  const [rx, ry] = largoEnElMarco(tx).map((v) => t.radio * v) as [number, number];
  const alrededor = Array.from({ length: 12 }, (_, i): Punto => {
    const a = (i / 12) * 2 * Math.PI;
    return [Math.cos(a) * rx, Math.sin(a) * ry];
  });
  const pasa = camino(t);
  const puntos = Array.from({ length: pasa.length / 2 }, (_, i) =>
    aMarco(tx, pasa[2 * i]!, pasa[2 * i + 1]!),
  );
  // De una zona no basta con mirar su línea: esa se recorta siempre.
  if (esZona(t)) return false;
  return puntos.every(([x, y], i) => {
    const [x1, y1] = puntos[i + 1] ?? [x, y];
    const n = Math.max(1, Math.ceil(Math.hypot((x1 - x) / rx, (y1 - y) / ry) * 2));
    return Array.from({ length: n }, (__, k) => k / n).every((s) =>
      alrededor.every(([dx, dy]) => cogido([x + (x1 - x) * s + dx, y + (y1 - y) * s + dy])),
    );
  });
}

/** La zona de un parche, que es lo que se rodeó; `null` si se pintó con el pincel. */
export function parcheDe(p: Paso | null): Trazo | null {
  const primera = p?.tipo === 'corregir' ? pinceladasDe(p.mascara)[0] : undefined;
  return primera && esZona(primera) ? primera : null;
}

/** ¿Se ha pulsado en un parche, o en el sitio del que copia? */
export function enElParche(p: Paso, [x, y]: Punto): boolean {
  const zona = parcheDe(p);
  const { dx = 0, dy = 0 } = p.params ?? {};
  return !!zona && (enLaZona(zona, [x, y]) || enLaZona(zona, [x - dx, y - dy]));
}

/** Un parche arrastrado `d`: tapando, cambia de dónde copia; copiando, dónde cae la copia. */
export function parcheLlevado(p: Paso, d: Punto, como: Parche): Paso {
  const { dx = 0, dy = 0, x, y } = p.params ?? {};
  if (como === 'tapar') {
    return { ...p, params: { ...p.params, dx: enUno(dx + d[0]), dy: enUno(dy + d[1]) } };
  }
  const { mascara: k } = p;
  const mover = (trazos: readonly Trazo[] = []) => trazos.map((t) => trazoMovido(t, d));
  return {
    ...p,
    params: {
      ...p.params,
      dx: enUno(dx - d[0]),
      dy: enUno(dy - d[1]),
      ...(x === undefined || y === undefined
        ? {}
        : { x: redondeado(x + d[0]), y: redondeado(y + d[1]) }),
    },
    mascara: k!.partes
      ? {
          ...k!,
          partes: k!.partes.with(0, { ...k!.partes[0]!, trazos: mover(k!.partes[0]!.trazos) }),
        }
      : { ...k!, trazos: mover(k!.trazos) },
  };
}

/** ¿Es el mismo retoque, y se puede seguir en él? La opacidad es de lo ya pintado. */
export function mismoRetoque(a: Paso, b: Paso): boolean {
  const { opacidad: _, ...suyos } = a.params ?? {};
  const otros = b.params ?? {};
  const nombres = Object.keys(suyos);
  // Todas las partes menos la primera, que es el pincel: lo que recorta la selección.
  const corte = ({ mascara }: Paso) => JSON.stringify(mascara?.partes?.slice(1) ?? []);
  return (
    a.tipo === b.tipo &&
    !a.bloqueo &&
    !a.mezcla &&
    nombres.length === Object.keys(otros).length &&
    nombres.every((p) => suyos[p] === otros[p]) &&
    corte(a) === corte(b)
  );
}
