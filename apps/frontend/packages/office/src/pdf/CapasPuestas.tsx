/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que el documento ya lleva puesto —marca de agua, fondo, numeración, encabezado o pie—,
 * sea nuestro o de otro programa: se marca lo que sobra y se quita de una vez, y lo nuestro
 * se puede además cambiar, que lo de otros no dice con qué se hizo. Lo reconoce el motor
 * (`CapasPuestas` en Go). Fyne: `capaspuestas.go`.
 */
import { useEffect, useState } from 'preact/hooks';
import { Checkbox, cx } from '@sytue/ui';
import type { DocsKey, DocsT } from '../i18n';
import { mensajeDeError } from './errores';
import { useFuentePdf } from './fuente';
import type { Capa, CapaPuesta } from './visor';

export const ROTULO_DE_CAPA: Record<Capa | 'encabezado-y-pie', DocsKey> = {
  'marca-agua': 'pdf.op.watermark',
  fondo: 'pdf.op.background',
  numerar: 'pdf.op.number',
  bates: 'pdf.op.bates',
  encabezado: 'pdf.op.header',
  pie: 'pdf.op.footer',
  'encabezado-y-pie': 'pdf.dialog.capas.both',
};

export function CapasPuestas({
  t,
  path,
  clave,
  trabajando,
  cambiando,
  onCambiar,
  onQuitar,
}: {
  t: DocsT;
  path: string;
  clave: string;
  trabajando: boolean;
  /** La que se está cambiando, por su id. */
  cambiando: string | undefined;
  onCambiar: (c: CapaPuesta | null) => void;
  onQuitar: (ids: string[]) => void;
}) {
  const fuente = useFuentePdf(path);
  const [puestas, setPuestas] = useState<CapaPuesta[]>([]);
  const [marcadas, setMarcadas] = useState<readonly string[]>([]);
  const [fallo, setFallo] = useState('');

  useEffect(() => {
    let vivo = true;
    fuente
      .capasPuestas(clave || undefined)
      .then((r) => vivo && setPuestas(r.capas ?? []))
      .catch((e: unknown) => vivo && setFallo(mensajeDeError(e, t, 'pdf.error.apply')));
    return () => {
      vivo = false;
    };
  }, [fuente, clave, t]);

  if (fallo !== '') {
    return (
      <p class="text-danger-text text-2xs" role="alert">
        {fallo}
      </p>
    );
  }
  if (puestas.length === 0) return null;
  return (
    <fieldset class="border-border m-0 flex min-w-0 flex-col gap-2 rounded-md border p-2">
      <legend class="text-text-muted text-2xs px-1">{t('pdf.dialog.capas.present')}</legend>
      <ul class="m-0 flex max-h-40 list-none flex-col gap-1.5 overflow-y-auto p-0">
        {puestas.map((c) => {
          const nombre = t(ROTULO_DE_CAPA[c.clase]);
          const dice = c.texto || t('pdf.dialog.capas.noText');
          return (
            <li key={c.id} class="flex min-w-0 items-center gap-2">
              <div class="flex min-w-0 flex-1 flex-col">
                <label class="text-text flex min-w-0 items-center gap-2 text-xs">
                  <Checkbox
                    checked={marcadas.includes(c.id)}
                    onChange={() =>
                      setMarcadas((ya) =>
                        ya.includes(c.id) ? ya.filter((x) => x !== c.id) : [...ya, c.id],
                      )
                    }
                    class="accent-primary h-4 w-4 shrink-0"
                  />
                  <span class="truncate" title={dice}>
                    {nombre} · {dice}
                  </span>
                </label>
                <span class="text-text-subtle text-2xs ml-5 truncate">
                  {c.paginas === ''
                    ? t('pdf.dialog.capas.everyPage')
                    : t('pdf.dialog.capas.somePages', { pages: c.paginas })}
                </span>
              </div>
              {c.campos && (
                <button
                  type="button"
                  aria-pressed={cambiando === c.id}
                  aria-label={`${t('pdf.dialog.capas.change')}: ${nombre} · ${dice}`}
                  onClick={() => onCambiar(cambiando === c.id ? null : c)}
                  class={cx(
                    'border-border sytue-focus-ring text-2xs rounded-control shrink-0 border px-2 py-1',
                    cambiando === c.id ? 'bg-selected text-primary-text' : 'text-text',
                  )}
                >
                  {t('pdf.dialog.capas.change')}
                </button>
              )}
            </li>
          );
        })}
      </ul>
      <button
        type="button"
        disabled={trabajando || marcadas.length === 0}
        onClick={() => onQuitar([...marcadas])}
        class="border-border text-text sytue-focus-ring text-2xs rounded-control self-start border px-2 py-1 disabled:opacity-40"
      >
        {t('pdf.dialog.capas.remove')}
      </button>
    </fieldset>
  );
}
