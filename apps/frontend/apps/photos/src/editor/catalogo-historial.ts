/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Cómo se llama cada cosa del historial. La app nativa lee estas tablas de `catalogo.json`.
 */
import type { PhotosMessageKey as Clave, T } from '../i18n/index.js';
import { mandosDe } from './catalogo.js';
import { EN_SU_SITIO, queCambio, type Cambio, type Momento } from './historial.js';
import type { Paso } from './receta.js';

/** Lo que pasó. Cambiar una capa se dice con su nombre y la parte que cambió. */
export const CAMBIOS = {
  principio: 'editor.historyStart',
  ordenar: 'editor.historyOrder',
  varios: 'editor.historyMany',
  restablecer: 'editor.reset',
  seleccion: 'editor.tabSelection',
  ayudas: 'editor.aids',
  estados: 'editor.states',
  selecciones: 'editor.selSaved',
} as const satisfies Partial<Record<Cambio['que'], Clave>>;

/** Lo que puede cambiar en una capa además de sus mandos. */
export const PARTES: Readonly<Record<string, Clave>> = {
  [EN_SU_SITIO]: 'editor.position',
  opacidad: 'editor.opacity',
  interior: 'editor.fillOpacity',
  oculto: 'editor.visibility',
  mascara: 'editor.mask',
  efectos: 'editor.layerEffects',
  mezcla: 'editor.blend',
  fusion: 'editor.blendOptions',
  nombre: 'editor.layerName',
  etiqueta: 'editor.layerTag',
  recorta: 'editor.layerClip',
  bloqueo: 'editor.layerLock',
  siniman: 'editor.layerNoSnap',
  puntos: 'editor.dots',
  trazos: 'editor.strokeOptions',
  paradas: 'editor.gradient',
  texto: 'editor.text',
  tabla: 'editor.lut',
  foto: 'editor.photo',
};

function rotuloDeParte(paso: Paso, parte: string): Clave | undefined {
  if (parte === 'valor') return undefined; // la cantidad de un ajuste ya la dice su nombre
  const suyo = mandosDe(paso.tipo).find(
    (m) => 'p' in m && (typeof m.p === 'string' ? m.p === parte : m.p.includes(parte)),
  );
  return suyo && 'rotulo' in suyo ? suyo.rotulo : PARTES[parte];
}

/** Lo que pasó en un momento, dicho en unas palabras. */
export function decirMomento(
  t: T,
  nombre: (p: Paso) => string,
  antes: Momento | undefined,
  m: Momento,
): string {
  const { que, paso, parte } = queCambio(antes, m);
  if (que === 'captura') return t('editor.historySnapshot', { name: m.captura! });
  if (!paso) return t(CAMBIOS[que as keyof typeof CAMBIOS]);
  const name = nombre(paso);
  if (que === 'poner') return t('editor.historyAdd', { name });
  if (que === 'quitar') return t('editor.removeNamed', { name });
  const rotulo = parte && rotuloDeParte(paso, parte);
  return rotulo ? `${name} · ${t(rotulo)}` : name;
}
