/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El retoque que solo está escrito en Go, y las capas que lo llevan: lo mismo que
 * `apps/nucleo/photos/model/retoques.go`, donde se cuenta qué hace cada uno.
 */
import { limites, type Limites } from './compuestas.js';
import { DE_IMAGEN, RANGOS_DE_OTRAS } from './otras.js';
import { llano, redondo } from './pintura.js';
import type { Mascara, Paso, Trazo } from './receta.js';
import { esCompuesta } from './trazado.js';

/** Los modos de `licuar`; esta página sabe pintar hasta el 4. */
export const LICUAR = {
  empujar: 0,
  inflar: 1,
  encoger: 2,
  girar: 3,
  girarAlReves: 4,
  izquierda: 5,
  derecha: 6,
  turbulencia: 7,
  deshacer: 8,
  congelar: 9,
  descongelar: 10,
  clonar: 11,
  // De toda la foto: no llevan pincel.
  malla: 12,
  congelarTodo: 13,
  invertirHielo: 14,
} as const;
const ULTIMO_LICUAR_DE_AQUI = LICUAR.girarAlReves;

export const RANGOS_DE_RETOQUE = limites({
  licuar: { modo: [0, LICUAR.invertirHielo], fuerza: [0, 1] },
  rellenar: {},
  dedo: { fuerza: [0, 1] },
  retoque: {},
  separacion: { metodo: [0, 2], radio: [0, 0.1] },
  tonos: { rango: [0, 2], valor: [-1, 1] },
  copia: RANGOS_DE_OTRAS.imagen,
});

const DE_TRASPLANTE: Limites = {
  giro: [-180, 180],
  escala: [0.1, 10],
  espejoh: [0, 1],
  espejov: [0, 1],
  x: [-1, 2],
  y: [-1, 2],
};

/** Los que pueden llevar los de retoque, además de su opacidad. */
export const DE_RETOQUE_MAS: Partial<Record<string, Limites>> = {
  clonar: DE_TRASPLANTE,
  corregir: { ...DE_TRASPLANTE, solotextura: [0, 1], transparente: [0, 1] },
  licuar: { perfil: [0, 3], malla: [0, 2], dx: [-1, 1], dy: [-1, 1] },
  rellenar: { semilla: [0, 999] },
};

const { motivo: _, ...COLOCADA } = DE_IMAGEN;
/** Y los de las capas de este fichero, además de los de cualquiera. */
export const DE_CAPA_MAS: Partial<Record<string, Limites>> = {
  separacion: { tolerancia: [0.01, 1], ver: [0, 2] },
  copia: { ...COLOCADA, hueco: [0, 2] },
  tonos: { conserva: [0, 1] },
  grupo: { alta: [0, 1] },
};

export const MAX_RADIO_DEDO = 0.1;

/** ¿Lleva otros pasos dentro? */
export const esContenedor = (p: Paso): boolean =>
  p.tipo === 'grupo' || p.tipo === 'separacion' || p.tipo === 'retoque' || esCompuesta(p);

export const RETOQUE: readonly string[] = [
  'clonar',
  'corregir',
  'ojosrojos',
  'licuar',
  'lente',
  'rellenar',
  'dedo',
];

/** ¿Lo da un pincel por donde pasa? */
export const conPincel = (p: Paso): boolean =>
  p.tipo === 'licuar'
    ? p.params!.modo! < LICUAR.malla
    : p.tipo === 'clonar' || p.tipo === 'corregir' || p.tipo === 'dedo';

/** Las pinceladas de un paso de retoque, sin contar lo que las recorta. */
export const pinceladasDe = (k: Mascara | undefined): readonly Trazo[] =>
  (k?.tipo === 'compuesta' ? k.partes?.[0]?.trazos : k?.trazos) ?? [];

/** ¿Es un retoque de los que no sabe dar esta página? */
export const retoqueDeGo = (p: Paso): boolean =>
  p.tipo === 'rellenar' ||
  p.tipo === 'dedo' ||
  !!p.mezcla ||
  p.mascara?.tipo === 'compuesta' ||
  !!p.mascara?.trazos?.some((x) => !llano(x)) ||
  (p.tipo === 'licuar' && p.params!.modo! > ULTIMO_LICUAR_DE_AQUI) ||
  Object.keys(DE_RETOQUE_MAS[p.tipo] ?? {}).some((x) => p.params?.[x] !== undefined);

/**
 * La máscara de un paso de retoque: un pincel, o un pincel recortado por lo que esté
 * seleccionado, que entonces es la primera parte de una compuesta. Rellenar admite cualquiera.
 */
export function validaPincel(
  p: Paso,
  valida: (k: Mascara, con: 'nada' | 'pincel' | 'todo') => string | null,
): string | null {
  const k = p.mascara;
  if (!k) return conPincel(p) || p.tipo === 'rellenar' ? `a ${p.tipo} le falta el pincel` : null;
  if (p.tipo === 'rellenar') return valida(k, 'todo');
  const compuesta = k.tipo === 'compuesta';
  const pincel = compuesta && !k.invertida ? k.partes?.[0] : k;
  if (
    !conPincel(p) ||
    pincel?.tipo !== 'pincel' ||
    pincel.invertida ||
    pincel.oculta ||
    pincel.op ||
    pincel.puntos ||
    pincel.sitio ||
    pincel.pasos
  ) {
    return `${p.tipo} no admite esa máscara`;
  }
  const arrastra = p.tipo === 'licuar' || p.tipo === 'dedo';
  if (arrastra && pincel.trazos?.some((x) => x.borrar || x.radio === 0 || !redondo(x))) {
    return `${p.tipo} solo lleva pinceladas`;
  }
  if (p.tipo === 'dedo' && pincel.trazos?.some((x) => x.radio > MAX_RADIO_DEDO)) {
    return 'el dedo no es tan grande';
  }
  return valida(k, compuesta ? 'todo' : arrastra ? 'nada' : 'pincel');
}
