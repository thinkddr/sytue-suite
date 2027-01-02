/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que se busca, y cómo llega a la pestaña donde se abre un hallazgo de otro documento
 * (`BuscarEnVarios`): por mensajes entre las dos pestañas. Lo buscado puede ser un nombre o
 * un DNI, así que no va en la dirección ni se guarda en ninguna parte.
 */
import { r } from '../lib/rutas';
import type { ZonaEncontrada } from './censurarBusqueda';

export interface Busqueda {
  texto: string;
  entera: boolean;
  exacta: boolean;
  comentarios: boolean;
  marcadores: boolean;
  /** El hallazgo al que se va, si se ha elegido ya; si no, el primero desde donde se está. */
  cual?: number | undefined;
  /** Página 0-based a la que saltar directamente (cuando viene del índice de texto completo). */
  pagina?: number | undefined;
}

export const SIN_BUSQUEDA: Busqueda = {
  texto: '',
  entera: false,
  exacta: false,
  comentarios: false,
  marcadores: false,
};

/** Con menos letras se encontraría casi todo. */
export const seBusca = (b: Busqueda): boolean => b.texto.trim().length >= 2;

/** Como la pide el motor. El orden de lo que contesta es siempre el mismo. */
export const peticionDe = (b: Busqueda): Record<string, unknown> => ({
  textos: [b.texto.trim()],
  palabra_entera: b.entera,
  distinguir_mayusculas: b.exacta,
  comentarios: b.comentarios,
  marcadores: b.marcadores,
  contexto: true,
});

/** Lo encontrado en un documento de una tanda. */
export interface DocumentoBuscado {
  nombre: string;
  /** Con qué se abre: su ruta, o el del equipo. */
  documento?: string | File;
  /** Los primeros; `total` los cuenta todos. */
  hallazgos: Omit<ZonaEncontrada, 'zonas'>[];
  total: number;
  hayMas?: boolean;
  /** Páginas que se ven y no se pueden leer. */
  sinTexto?: number;
  /** Por qué no se ha podido leer nada de él. */
  mal?: string;
}

export interface TandaBuscada {
  busqueda: Busqueda;
  /** Las rutas, como se escribieron. */
  escritas: string;
  documentos: DocumentoBuscado[];
  total: number;
  van: number;
  /** Al acabar: los que no han llegado a empezar. */
  quedan?: number;
  /** Los resultados salieron del índice de texto completo. */
  desdeIndice?: boolean;
}

interface Pestana {
  ventana: Window;
  ruta: string;
  busqueda: Busqueda;
}

/** Las que se han abierto desde esta, por su documento: el siguiente hallazgo va a la misma. */
const pestanas = new Map<string | File, Pestana>();

interface Mensaje {
  sytuePdf: 'buscar' | 'abierto';
  busqueda?: Busqueda;
}

const mandar = (p: Pestana) =>
  p.ventana.postMessage(
    { sytuePdf: 'buscar', busqueda: p.busqueda } satisfies Mensaje,
    location.origin,
  );

function alContestar(e: MessageEvent<Mensaje | undefined>): void {
  if (e.origin !== location.origin || e.data?.sytuePdf !== 'abierto') return;
  for (const p of pestanas.values()) if (p.ventana === e.source) mandar(p);
}

/** Si sigue abierta y con ese documento: en ella se puede haber abierto otro. */
function sigue({ ventana, ruta }: Pestana): boolean {
  try {
    return !ventana.closed && new URLSearchParams(ventana.location.search).get('path') === ruta;
  } catch {
    return false; // se ha ido a otro sitio
  }
}

/**
 * Abre el documento en otra pestaña con la búsqueda puesta. `rutaDe` dice su ruta: a uno del
 * equipo hay que dársela primero.
 */
export async function abrirEnPestana(
  documento: string | File,
  busqueda: Busqueda,
  rutaDe: () => Promise<string>,
): Promise<void> {
  const ya = pestanas.get(documento);
  if (ya && sigue(ya)) {
    ya.busqueda = busqueda;
    mandar(ya);
    ya.ventana.focus();
    return;
  }
  window.addEventListener('message', alContestar);
  // Antes de esperar a nada: pasado el clic, el navegador ya no la deja abrir.
  const ventana = window.open('', '_blank');
  if (!ventana) throw new Error('pestaña bloqueada');
  try {
    const ruta = ya?.ruta ?? (await rutaDe());
    pestanas.set(documento, { ventana, ruta, busqueda });
    ventana.location.href = r(`/pdf?path=${encodeURIComponent(ruta)}`);
  } catch (e) {
    ventana.close();
    throw e;
  }
}

/** En la pestaña abierta: avisa de que ya está el documento y atiende lo que se le pida. */
export function atenderBusquedas(poner: (b: Busqueda) => void): (() => void) | undefined {
  const quien = window.opener as Window | null;
  if (!quien) return undefined;
  const oir = (e: MessageEvent<Mensaje | undefined>) => {
    const m = e.data;
    if (
      e.origin === location.origin &&
      e.source === quien &&
      m?.sytuePdf === 'buscar' &&
      m.busqueda
    )
      poner(m.busqueda);
  };
  window.addEventListener('message', oir);
  quien.postMessage({ sytuePdf: 'abierto' } satisfies Mensaje, location.origin);
  return () => window.removeEventListener('message', oir);
}
