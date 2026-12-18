/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que se dice cuando una fusión de la organización para una subida al Drive cifrado.
 *
 * No es un fallo de esas fotos: se dice como la puerta de la bóveda (`avisoDeFusion`,
 * sin tono de error). Pero las que no se subieron tienen que nombrarse: antes de la
 * fusión salían en «No se pudo subir: b.jpg, c.jpg», y sin los nombres quien soltó
 * 200 fotos y ve «50 guardadas» no sabe cuáles faltan. Volver a soltarlas todas las
 * duplica (la que ya está sale como «IMG_0001 (2).jpg», `nombreLibre`), y borrar los
 * originales creyendo que ya están es perderlas.
 */
import type { Locale } from '@sytue/i18n';
import { avisoDeFusion } from '@sytue/shell/vault';
import type { ToastInput } from '@sytue/ui';
import type { T } from '../i18n/index.js';

/** El aviso de la fusión con, debajo, las fotos que esperan (`enEspera` de `subirFotos`). */
export function avisoDeEspera(
  enEspera: readonly string[] | undefined,
  locale: Locale,
  t: T,
): ToastInput {
  const aviso = avisoDeFusion(locale);
  if (!enEspera?.length) return aviso;
  return { ...aviso, description: t('gallery.uploadFailed', { name: enEspera.join(', ') }) };
}
