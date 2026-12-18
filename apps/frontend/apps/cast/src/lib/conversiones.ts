/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * «Convertir a otro formato», sin red ni pantalla: qué se pinta en cada fila del menú
 * «Descargar», cuándo hay que seguir preguntando, cómo se llama lo que se baja y qué
 * se le dice a quien convierte según lo que contestó el servicio. El servicio es la
 * fuente de verdad de los formatos (`GET /videos/{id}/conversions`); aquí no se
 * repite su lista.
 */
import type { T } from '../i18n/index.js';
import { libresDe } from './desde-drive.js';
import { FalloDelServicio } from './fallo.js';
import type { Conversion, Conversiones, FormatoDeSalida } from './tipos.js';

/** Lo que va a la derecha de un formato. */
export type EstadoDeFila =
  | { tipo: 'sinSonido' }
  | { tipo: 'convertir' }
  | { tipo: 'convirtiendo' }
  | { tipo: 'listo'; bytes: number; url: string | null }
  | { tipo: 'fallo'; motivo: string };

export interface Fila {
  formato: FormatoDeSalida;
  item: Conversion | null;
  estado: EstadoDeFila;
}

/** Un formato de solo audio no se ofrece si el original no tiene sonido. */
export const sinSonido = (c: Conversiones, f: FormatoDeSalida): boolean =>
  f.audio_only && !c.has_audio;

/** Una fila por formato ofrecido, en el orden del servicio. */
export function filasDe(c: Conversiones): Fila[] {
  return c.formats.map((formato) => {
    const item = c.items.find((i) => i.format === formato.format) ?? null;
    return { formato, item, estado: estadoDe(c, formato, item) };
  });
}

function estadoDe(c: Conversiones, f: FormatoDeSalida, item: Conversion | null): EstadoDeFila {
  // Lo que ya está hecho se puede bajar aunque el vídeo resulte no tener sonido.
  if (item?.status === 'ready')
    return { tipo: 'listo', bytes: item.bytes, url: item.download_url ?? null };
  if (sinSonido(c, f)) return { tipo: 'sinSonido' };
  if (!item) return { tipo: 'convertir' };
  if (item.status === 'failed') return { tipo: 'fallo', motivo: item.failure };
  return { tipo: 'convirtiendo' };
}

/** Hay alguna en cola o en marcha: mientras, se vuelve a preguntar. */
export const enCurso = (c: Conversiones | null): boolean =>
  c !== null && c.items.some((i) => i.status === 'pending' || i.status === 'running');

/** La conversión nueva (o cambiada) en su sitio; la lista no se reordena. */
export function conItem(c: Conversiones, item: Conversion): Conversiones {
  const hay = c.items.some((i) => i.format === item.format);
  return {
    ...c,
    items: hay ? c.items.map((i) => (i.format === item.format ? item : i)) : [...c.items, item],
  };
}

export const sinItem = (c: Conversiones, formato: string): Conversiones => ({
  ...c,
  items: c.items.filter((i) => i.format !== formato),
});

/**
 * Las que han cambiado de estado entre dos lecturas, para contarlo en voz alta: lo
 * que el sondeo cambia en pantalla sin que nadie lo haya tocado no lo ve quien no ve.
 */
export function cambios(
  antes: readonly Conversion[],
  despues: readonly Conversion[],
): Conversion[] {
  return despues.filter((d) => {
    const a = antes.find((x) => x.format === d.format);
    if (!a) return true;
    // De «en cola» a «en marcha» no cambia nada de lo que se ve: las dos son «Convirtiendo…».
    const enMarcha = (s: string): boolean => s === 'pending' || s === 'running';
    return a.status !== d.status && !(enMarcha(a.status) && enMarcha(d.status));
  });
}

/** El texto de un estado, el mismo en la fila, en Gestionar y en voz alta. */
export function textoDeEstado(t: T, item: Conversion): string {
  if (item.status === 'ready') return t('convert.ready');
  if (item.status === 'failed') return t('convert.failed');
  return t('convert.converting');
}

/** La nota bajo el nombre del formato: solo audio, el GIF recortado o sin recodificar. */
export function notaDe(t: T, f: FormatoDeSalida): string | null {
  if (f.audio_only) return t('convert.audioOnly');
  if (f.max_seconds > 0) return t('convert.gifNote', { seconds: f.max_seconds });
  if (f.remux) return t('convert.remuxNote');
  return null;
}

/**
 * «Original (MOV)», o «Original» si el servicio no sabe en qué formato llegó. No hay
 * una clave para lo segundo: es la misma sin el hueco, y en los 26 catálogos el
 * formato va al final entre paréntesis, así que basta con quitarlos.
 */
export function etiquetaDelOriginal(t: T, original: { name: string } | null): string {
  if (original?.name) return t('convert.original', { format: original.name });
  return t('convert.original', { format: '' })
    .replace(/\s*\(\s*\)\s*$/, '')
    .trim();
}

/**
 * El nombre con que se guarda: el título del vídeo y la extensión del fichero. El
 * servicio lo sanea (y fuerza la extensión de lo que sirve); aquí solo se evita
 * mandar un nombre vacío.
 */
export function nombreDeDescarga(titulo: string, extension: string): string {
  return `${titulo.trim() || 'video'}${extension}`;
}

/** La URL de un fichero de `/media/…` que se baja con nombre (`?download=`). */
export function conNombre(url: string, nombre: string): string {
  return `${url}${url.includes('?') ? '&' : '?'}download=${encodeURIComponent(nombre)}`;
}

/** Por qué no se ha podido pedir una conversión, en el vocabulario de la pantalla. */
export type MotivoDeConversion = 'cuota' | 'sinSonido' | 'boveda' | 'error';

export function motivoDeConversion(e: unknown): MotivoDeConversion {
  if (!(e instanceof FalloDelServicio)) return 'error';
  if (e.status === 507) return 'cuota';
  if (e.status === 422 && e.code === 'no_audio') return 'sinSonido';
  // El almacenamiento privado (la bóveda): el servicio no tiene con qué convertir.
  if (e.status === 409 && e.code === 'private_storage_frozen') return 'boveda';
  return 'error';
}

/** El aviso de un fallo al convertir: título y, con la cuota, lo que queda libre. */
export function avisoDeFallo(
  t: T,
  e: unknown,
  formatoBytes: (n: number) => string,
): { title: string; description?: string } {
  switch (motivoDeConversion(e)) {
    case 'cuota': {
      const libres = libresDe(e);
      return {
        title: t('quality.overQuota'),
        ...(libres !== null
          ? { description: t('quality.available', { available: formatoBytes(libres) }) }
          : {}),
      };
    }
    case 'sinSonido':
      return { title: t('convert.noAudio') };
    default:
      return { title: t('convert.failed') };
  }
}

/**
 * Si la lista de conversiones no se ofrece en absoluto: sin permiso, en un vídeo que
 * aún no está listo o en la bóveda. Lo demás (sin red, el servicio caído) es un fallo
 * que se puede reintentar.
 */
export function noSeOfrece(e: unknown): boolean {
  return (
    e instanceof FalloDelServicio && (e.status === 403 || e.status === 404 || e.status === 409)
  );
}
