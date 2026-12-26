/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La hoja que se imprime (o se guarda en PDF desde el diálogo del navegador): el periodo
 * de la vista, por días. Solo existe en papel (`sytue-solo-print`), y solo mientras se
 * imprime: montada siempre, un mes lleno pintaría dos veces cada evento.
 */
import type { JSX } from 'preact';
import { useEffect, useState } from 'preact/hooks';
import type { Locale } from '@sytue/i18n';
import { EmptyState } from '@sytue/ui';
import type { T } from '../i18n/index.js';
import { fullDateLabel, timeLabel } from './dates.js';
import { formatWhen } from '../lib/search.js';
import type { DiaImpreso } from '../lib/listaImpresa.js';
import type { FilaDia } from './modeloMesCompacto.js';

/**
 * Si se está imprimiendo, y cómo pedirlo. Por el botón, la hoja se pinta antes de abrir
 * el diálogo; con ⌘P la pinta `beforeprint`, que el navegador lanza antes de maquetar.
 */
export function useImpresion(): { imprimiendo: boolean; imprimir: () => void } {
  const [estado, setEstado] = useState<'no' | 'pedida' | 'puesta'>('no');
  useEffect(() => {
    const antes = (): void => setEstado((e) => (e === 'no' ? 'puesta' : e));
    const despues = (): void => setEstado('no');
    window.addEventListener('beforeprint', antes);
    window.addEventListener('afterprint', despues);
    return () => {
      window.removeEventListener('beforeprint', antes);
      window.removeEventListener('afterprint', despues);
    };
  }, []);
  useEffect(() => {
    if (estado !== 'pedida') return;
    setEstado('puesta');
    window.print();
  }, [estado]);
  return { imprimiendo: estado !== 'no', imprimir: () => setEstado('pedida') };
}

export function ListaImpresa({
  t,
  locale,
  titulo,
  dias,
}: {
  t: T;
  locale: Locale;
  titulo: string;
  dias: readonly DiaImpreso[];
}): JSX.Element {
  const hora = (f: FilaDia): string => {
    if (f.todoElDia) return t('event.allDay');
    if (f.cruza) return formatWhen(t, locale, f.inicio, f.fin, false);
    const desde = timeLabel(locale, f.inicio);
    return f.fin && f.fin > f.inicio ? `${desde} – ${timeLabel(locale, f.fin)}` : desde;
  };
  return (
    <div class="sytue-solo-print hidden" data-impresion="" aria-hidden="true">
      <h1 class="mb-4 text-xl font-semibold">{titulo}</h1>
      {dias.length === 0 ? <EmptyState compact title={t('print.empty')} /> : null}
      {dias.map(({ dia, filas }) => (
        <section key={dia.getTime()} class="mb-4">
          <h2 class="border-border-strong mb-1 border-b pb-1 text-base font-semibold first-letter:uppercase">
            {fullDateLabel(locale, dia)}
          </h2>
          <ul>
            {filas.map((f) => (
              <li key={`${f.event.href ?? ''}${f.event.start}`} class="flex gap-3 py-1 text-sm">
                <span class="w-36 shrink-0 tabular-nums">{hora(f)}</span>
                <span class="min-w-0 flex-1">
                  <span class={f.event.rechazado ? 'line-through' : 'font-medium'}>
                    {f.event.summary || t('event.untitled')}
                  </span>
                  {f.event.location ? <span class="block">{f.event.location}</span> : null}
                </span>
              </li>
            ))}
          </ul>
        </section>
      ))}
    </div>
  );
}
