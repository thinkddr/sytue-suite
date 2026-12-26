/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los ajustes con los que se hizo la foto, en una línea: «1/250 s · f/1,8 · ISO 100 ·
 * 26 mm». Las unidades son las mismas en los 26 idiomas; solo cambia el decimal.
 *
 * Fyne escribe lo MISMO en `apps/fyne/apps/photos/toma.go`, con los mismos casos en
 * `testdata/toma.json`.
 */
import { intlTag, type Locale } from '@sytue/i18n';
import type { Toma } from './exif.js';

export function textoDeToma(toma: Toma | null, locale: Locale): string {
  if (!toma) return '';
  const nf = new Intl.NumberFormat(intlTag(locale), {
    maximumFractionDigits: 1,
    useGrouping: false,
  });
  // Se redondea ANTES de formatear: 4,25 mm es 4,3 en las dos apps, y cada motor de
  // formato resuelve el medio a su manera.
  const unDecimal = (n: number) => nf.format(Math.floor(n * 10 + 0.5) / 10);
  const partes: string[] = [];
  if (toma.tiempo) {
    partes.push(
      toma.tiempo < 0.3 ? `1/${Math.round(1 / toma.tiempo)} s` : `${unDecimal(toma.tiempo)} s`,
    );
  }
  if (toma.apertura) partes.push(`f/${unDecimal(toma.apertura)}`);
  if (toma.iso) partes.push(`ISO ${toma.iso}`);
  if (toma.focal) {
    partes.push(`${toma.focal >= 10 ? Math.round(toma.focal) : unDecimal(toma.focal)} mm`);
  }
  return partes.join(' · ');
}
