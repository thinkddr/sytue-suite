/**
 * Utilidades de formato de Sytue DevX, POR LOCALE.
 *
 * Antes este módulo estaba clavado en `es-ES`: un desarrollador alemán veía su
 * factura con separadores españoles. Ahora todo delega en los helpers de
 * `@sytue/i18n`, que son los que conocen la etiqueta BCP-47 de cada idioma
 * (docs/CONVENTIONS.md §13.1). El locale entra siempre como primer argumento:
 * lo resuelve el middleware una vez por petición y baja por props a las islas.
 */
import {
  formatCurrency,
  formatDate as formatDateI18n,
  formatNumber as formatNumberI18n,
  formatTimeAgo,
  type Locale,
} from '@sytue/i18n';
import type { BadgeTone } from '@sytue/ui';
import type { T } from '../i18n/index.js';
import type { Caras, DeployStatus } from './types.js';

/** Fecha corta con hora: «28 Jul, 14:03» / «28 jul, 14:03» / «28.07., 14:03». */
export function formatDate(locale: Locale, iso: string): string {
  return formatDateI18n(locale, iso, {
    day: '2-digit',
    month: 'short',
    hour: '2-digit',
    minute: '2-digit',
  });
}

/** Fecha SIN hora — períodos de facturación: «5 Jan 2026» / «5 ene 2026». */
export function formatDay(locale: Locale, iso: string): string {
  return formatDateI18n(locale, iso, { day: 'numeric', month: 'short', year: 'numeric' });
}

/**
 * Una imagen del proyecto, para elegirla en una lista: commit, rama y momento. Con la hora,
 * porque dos del mismo commit el mismo día se leían igual; sin el commit si no lo tiene.
 */
export function nombreDeImagen(
  locale: Locale,
  img: { commit: string; gitRef: string; createdAt: string },
): string {
  return [img.commit, img.gitRef, formatDate(locale, img.createdAt)].filter(Boolean).join(' · ');
}

/** Número localizado con hasta 1 decimal — cantidades de uso. */
export function formatNumber(locale: Locale, n: number): string {
  return formatNumberI18n(locale, n, { maximumFractionDigits: 1 });
}

/** Importe en euros: «€1.36» en inglés europeo, «1,36 €» en es/fr/it, «1,36 €» en de. */
export function formatEur(locale: Locale, n: number): string {
  return formatCurrency(locale, n);
}

/**
 * Precio por unidad: hasta cuatro decimales. Con los dos de un importe, el minuto de
 * compilación (0,005 €) salía a «0,01 €», el doble de lo que se cobra.
 */
export function formatPrecio(locale: Locale, n: number): string {
  return formatCurrency(locale, n, 'EUR', { maximumFractionDigits: 4 });
}

/** Antigüedad legible («5 min ago», «hace 5 min», «vor 5 Min.»). */
export function relativeTime(locale: Locale, iso: string, now = Date.now()): string {
  return formatTimeAgo(locale, iso, now);
}

/** Duración del build en texto compacto («1 min 20 s»), en el idioma de la página. */
export function formatDuration(t: T, sec: number): string {
  if (sec < 60) return t('duration.seconds', { count: sec });
  const minutes = Math.floor(sec / 60);
  const seconds = sec % 60;
  return seconds
    ? t('duration.minutesSeconds', { minutes, seconds })
    : t('duration.minutes', { count: minutes });
}

/** Quién hizo algo, para leerlo: su nombre, o qué era si no fue una persona. */
export function nombreDe(t: T, caras: Caras, sub: string): string {
  if (/^deploy-?hook(:|$)/.test(sub)) return t('source.hook.url');
  if (sub.startsWith('apitoken:')) return t('person.apiToken');
  return caras[sub]?.name ?? sub;
}

/** Etiqueta traducida del estado de un despliegue. */
export function deployStatusLabel(t: T, status: DeployStatus): string {
  switch (status) {
    case 'building':
      return t('deploy.status.building');
    case 'ready':
      return t('deploy.status.ready');
    case 'error':
      return t('deploy.status.error');
    case 'queued':
      return t('deploy.status.queued');
    case 'canceled':
      return t('deploy.status.canceled');
    case 'retired':
      return t('deploy.status.retired');
  }
}

export const deployStatusTone: Record<DeployStatus, BadgeTone> = {
  building: 'info',
  ready: 'success',
  error: 'danger',
  queued: 'neutral',
  canceled: 'warning',
  retired: 'neutral',
};

/**
 * Convierte un valor de celda de la base de datos (tipo desconocido) en texto
 * seguro para mostrar. Los objetos/arrays se serializan como JSON en lugar de
 * `[object Object]`; el resto usa su representacion primitiva.
 */
export function cellToString(value: unknown): string {
  if (value === null || value === undefined) return '';
  if (typeof value === 'object') {
    try {
      return JSON.stringify(value);
    } catch {
      // Referencia circular: marcador técnico, no texto de interfaz.
      return '[object]';
    }
  }
  // Primitivos (string, number, boolean, bigint, symbol): stringify seguro.
  // eslint-disable-next-line @typescript-eslint/no-base-to-string
  return String(value);
}
