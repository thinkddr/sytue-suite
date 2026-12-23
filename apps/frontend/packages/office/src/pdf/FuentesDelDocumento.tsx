/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las fuentes del documento, entre sus propiedades: la que no va dentro del fichero se ve en cada
 * equipo con la que haya. Se piden al desplegarlas. Fyne: `fuentesdoc.go`.
 */
import { useState } from 'preact/hooks';
import type { DocsT } from '../i18n';
import type { FuenteDelDocumento } from './api';
import { mensajeDeError } from './errores';
import { useFuentePdf } from './fuente';

export function FuentesDelDocumento({ t, path, clave }: { t: DocsT; path: string; clave: string }) {
  const fuente = useFuentePdf(path);
  const [fuentes, setFuentes] = useState<FuenteDelDocumento[] | null>(null);
  const [aviso, setAviso] = useState('');
  const pedir = (): void => {
    if (fuentes) return;
    setAviso(t('pdf.working'));
    fuente.fuentes(clave || undefined).then(
      (r) => {
        setFuentes(r.fuentes);
        setAviso(r.fuentes.length ? '' : t('pdf.fonts.none'));
      },
      (e) => setAviso(mensajeDeError(e, t, 'pdf.error.unreadable')),
    );
  };
  const comoVa = (f: FuenteDelDocumento): string => {
    if (f.dentro) return t(f.parte ? 'pdf.fonts.subset' : 'pdf.fonts.whole');
    return t(f.parecida ? 'pdf.fonts.similar' : 'pdf.fonts.missing', { v: f.parecida ?? '' });
  };
  return (
    <details
      class="border-border mt-3 rounded-md border"
      onToggle={(e) => e.currentTarget.open && pedir()}
    >
      <summary class="text-text sytue-focus-ring cursor-pointer rounded-md px-2 py-1.5 text-xs font-medium pointer-coarse:py-0 pointer-coarse:leading-[max(44px,2.75rem)]">
        {t('pdf.space.fonts')}
      </summary>
      <p role="status" class="text-text-muted px-2 pb-2 text-xs empty:hidden">
        {aviso}
      </p>
      {!!fuentes?.length && (
        <ul class="flex flex-col px-2 pb-1">
          {fuentes.map((f) => (
            <li
              key={`${f.nombre} ${f.tipo} ${f.dentro} ${f.parte} ${f.parecida}`}
              class="border-border border-t py-1"
            >
              <span class="text-text flex justify-between gap-2 text-xs">
                <span class="min-w-0 break-words">{f.nombre || t('pdf.fonts.unnamed')}</span>
                <span class="text-text-muted shrink-0">{f.tipo}</span>
              </span>
              <span
                class={`text-2xs ${f.dentro || f.parecida ? 'text-text-subtle' : 'text-warning-text'}`}
              >
                {comoVa(f)}
              </span>
            </li>
          ))}
        </ul>
      )}
    </details>
  );
}
