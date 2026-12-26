/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Llevarse lo que se está viendo: bajarlo en CSV y, si es una factura, imprimirlo.
 *
 * El CSV llega hecho del servidor, con los mismos datos que pinta la tabla de al lado: la
 * isla no vuelve a calcular importes, así que el fichero no puede decir otra cosa.
 */
import { Button } from '@sytue/ui';
import { descargarTexto } from '@sytue/ui/browser/descargar';
import type { Locale } from '@sytue/i18n';
import { useT } from '../i18n/index.js';

export default function AccionesDocumento({
  nombre,
  csv,
  imprimir = false,
  locale,
}: {
  /** Nombre del fichero, sin extensión. */
  nombre: string;
  csv: string;
  /** Si la página tiene una versión para imprimir (ver `@media print` en app.css). */
  imprimir?: boolean;
  locale: Locale;
}) {
  const t = useT(locale);
  return (
    <div class="flex flex-wrap gap-2">
      <Button
        variant="secondary"
        size="sm"
        onClick={() => descargarTexto(`${nombre}.csv`, csv, 'text/csv')}
      >
        {t('audit.exportCsv')}
      </Button>
      {imprimir ? (
        <Button variant="ghost" size="sm" onClick={() => window.print()}>
          {t('invoice.print')}
        </Button>
      ) : null}
    </div>
  );
}
