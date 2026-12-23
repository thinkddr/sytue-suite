/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * En qué se va el espacio del documento, junto a «Comprimir»: si pesa por los adjuntos o por
 * las fuentes, comprimir las imágenes no lo arregla. Fyne: `espacio.go`.
 */
import { useEffect, useState } from 'preact/hooks';
import { formatBytes } from '@sytue/ui';
import { documentLocale, type Locale } from '@sytue/i18n';
import type { DocsKey, DocsT } from '../i18n';
import type { EspacioDelDocumento as Espacio } from './api';
import { useFuentePdf } from './fuente';

const PARTES: readonly [Exclude<keyof Espacio, 'total'>, DocsKey][] = [
  ['imagenes', 'pdf.space.images'],
  ['fuentes', 'pdf.space.fonts'],
  ['contenido', 'pdf.space.content'],
  ['adjuntos', 'pdf.panel.attachments'],
  ['otros', 'pdf.space.other'],
];

/** Lo que se ha quitado al comprimir. El motor devuelve el documento de antes si no baja. */
export function textoDelAhorro(
  t: DocsT,
  locale: Locale,
  { ahorro = 0, bytes = 0 }: { ahorro?: number; bytes?: number },
): string {
  if (ahorro <= 0) return t('pdf.saved.notSmaller');
  const pct = new Intl.NumberFormat(locale, { style: 'percent' }).format(ahorro / 100);
  return t('pdf.saved.smaller', { size: formatBytes(locale, bytes), pct });
}

export function EspacioDelDocumento({ t, path, clave }: { t: DocsT; path: string; clave: string }) {
  const fuente = useFuentePdf(path);
  const [espacio, setEspacio] = useState<Espacio | null>(null);
  useEffect(() => {
    let sigue = true;
    // Si no se puede saber, no se dice: comprimir va igual.
    fuente.espacio(clave || undefined).then(
      (e) => sigue && setEspacio(e),
      () => undefined,
    );
    return () => {
      sigue = false;
    };
  }, [fuente, clave]);
  if (!espacio || espacio.total === 0) return null;
  const locale = documentLocale();
  const parte = new Intl.NumberFormat(locale, { style: 'percent', maximumFractionDigits: 1 });
  return (
    <table class="text-text w-full text-xs tabular-nums">
      <caption class="text-text-muted pb-1 text-start">
        {t('pdf.space.title')} · {formatBytes(locale, espacio.total)}
      </caption>
      <tbody>
        {PARTES.map(([cual, rotulo]) => (
          <tr key={cual} class="border-border border-t">
            <th scope="row" class="py-1 text-start font-normal">
              {t(rotulo)}
            </th>
            <td class="py-1 text-end">{formatBytes(locale, espacio[cual])}</td>
            <td class="text-text-muted w-16 py-1 text-end">
              {parte.format(espacio[cual] / espacio.total)}
            </td>
          </tr>
        ))}
      </tbody>
    </table>
  );
}
