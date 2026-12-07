/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La cola de subida, sin red: qué fichero va, en qué estado está cada uno y qué se
 * rechaza antes de mandar un solo byte. La red la pone `client/subir.ts`.
 *
 * DE UNO EN UNO. Dos originales de gigas a la vez se reparten el mismo ancho de
 * subida y ninguno termina antes; en serie el primero se puede ver procesando
 * mientras sube el segundo.
 */
import type { Visibilidad } from './tipos.js';

/** Tope por vídeo (CAST-ENCARGO §1.6): 8 GiB. */
export const MAX_BYTES = 8 * 1024 ** 3;

export type EstadoSubida = 'esperando' | 'subiendo' | 'procesando' | 'fallo';
export type MotivoFallo = 'tipo' | 'grande' | 'cuota' | 'red' | 'servicio' | 'cancelada';

export interface Elemento {
  clave: string;
  nombre: string;
  bytes: number;
  titulo: string;
  visibilidad: Visibilidad;
  estado: EstadoSubida;
  /** 0–1 mientras sube. */
  progreso: number;
  videoId?: string;
  motivo?: MotivoFallo;
  /** Calidades elegidas antes de subir; sin ellas, la recomendada. */
  calidades?: number[];
}

/**
 * Los contenedores que el transcodificador sabe abrir (su lista blanca de
 * demultiplexores), por extensión, con el Content-Type con que se suben. El
 * navegador no sirve para esto: para un `.mkv` o un `.mxf` no dice nada, y un `.ts`
 * lo da por una traducción de Qt o por TypeScript, que el servicio rechaza. Lo que
 * no está aquí ni el navegador lo dice vídeo sube como `application/octet-stream`,
 * que el servicio también acepta (y averigua el contenedor con ffprobe).
 */
export const TIPOS_DE_VIDEO: Readonly<Record<string, string>> = {
  '.mp4': 'video/mp4',
  '.m4v': 'video/x-m4v',
  '.mov': 'video/quicktime',
  '.qt': 'video/quicktime',
  '.mkv': 'video/x-matroska',
  '.webm': 'video/webm',
  '.avi': 'video/x-msvideo',
  '.wmv': 'video/x-ms-wmv',
  '.asf': 'video/x-ms-asf',
  '.flv': 'video/x-flv',
  '.ts': 'video/mp2t',
  '.mts': 'video/mp2t',
  '.m2ts': 'video/mp2t',
  '.mpg': 'video/mpeg',
  '.mpeg': 'video/mpeg',
  '.m2v': 'video/mpeg',
  '.vob': 'video/mpeg',
  '.ogv': 'video/ogg',
  '.3gp': 'video/3gpp',
  '.3g2': 'video/3gpp2',
  '.mxf': 'video/mxf',
  '.dv': 'video/dv',
  '.h264': 'video/h264',
  '.264': 'video/h264',
  '.hevc': 'video/h265',
  '.265': 'video/h265',
};

/** El `accept` del selector de ficheros: cualquier vídeo y las extensiones de arriba. */
export const ACEPTA = ['video/*', ...Object.keys(TIPOS_DE_VIDEO)].join(',');

const extensionDe = (nombre: string): string => {
  const i = nombre.lastIndexOf('.');
  return i > 0 ? nombre.slice(i).toLowerCase() : '';
};

/** Lo que el navegador reconoce como vídeo, o un contenedor conocido por su extensión. */
export function esVideo(nombre: string, tipo: string): boolean {
  return tipo.startsWith('video/') || extensionDe(nombre) in TIPOS_DE_VIDEO;
}

/** El Content-Type con que sube el original: por extensión, por el navegador o genérico. */
export function tipoDeSubida(nombre: string, tipo: string): string {
  return (
    TIPOS_DE_VIDEO[extensionDe(nombre)] ??
    (tipo.startsWith('video/') ? tipo : 'application/octet-stream')
  );
}

/** El título de partida: el nombre del fichero sin extensión ni guiones bajos. */
export function tituloDe(nombre: string): string {
  const sin = nombre.replace(/\.[a-z0-9]{2,4}$/i, '').replace(/[_]+/g, ' ');
  const limpio = sin.replace(/\s+/g, ' ').trim();
  return (limpio || nombre).slice(0, 200);
}

/** Un elemento nuevo; los que no pueden subir nacen ya con su motivo. */
export function nuevo(
  clave: string,
  f: { name: string; size: number; type: string },
  visibilidad: Visibilidad,
  calidades?: number[],
): Elemento {
  const base: Elemento = {
    clave,
    nombre: f.name,
    bytes: f.size,
    titulo: tituloDe(f.name),
    visibilidad,
    estado: 'esperando',
    progreso: 0,
    ...(calidades?.length ? { calidades } : {}),
  };
  if (!esVideo(f.name, f.type)) return { ...base, estado: 'fallo', motivo: 'tipo' };
  if (f.size > MAX_BYTES) return { ...base, estado: 'fallo', motivo: 'grande' };
  return base;
}

/** El siguiente que toca, si no hay ninguno subiendo. */
export function siguiente(cola: readonly Elemento[]): Elemento | undefined {
  if (cola.some((e) => e.estado === 'subiendo')) return undefined;
  return cola.find((e) => e.estado === 'esperando');
}

export function cambiar(
  cola: readonly Elemento[],
  clave: string,
  cambio: Partial<Elemento>,
): Elemento[] {
  return cola.map((e) => (e.clave === clave ? { ...e, ...cambio } : e));
}

/** Fracción total subida, por bytes, de lo que sigue en la cola. */
export function progresoTotal(cola: readonly Elemento[]): number | undefined {
  const vivos = cola.filter((e) => e.estado !== 'fallo');
  const total = vivos.reduce((s, e) => s + e.bytes, 0);
  if (total === 0) return undefined;
  const hecho = vivos.reduce(
    (s, e) => s + (e.estado === 'procesando' ? e.bytes : e.bytes * e.progreso),
    0,
  );
  return hecho / total;
}
