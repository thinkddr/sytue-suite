/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * «Sin respuesta», encima de Recibidos: lo que se envió, se pidió vigilar y nadie ha
 * contestado en su plazo. Va aparte de la lista porque lo suyo está en Enviados: mezclado
 * con ella, archivar la fila movería lo enviado.
 */
import type { JSX } from 'preact';
import { Button, Icon } from '@sytue/ui';
import { formatTimeAgo, type Locale } from '@sytue/i18n';
import type { AvisoDeRespuesta } from '../client/recordatorios.js';
import type { T } from '../i18n/index.js';
import { Glyph } from './glyphs.js';

export function AvisosDeRespuesta({
  t,
  locale,
  avisos,
  onAbrir,
  onQuitar,
}: {
  t: T;
  locale: Locale;
  avisos: readonly AvisoDeRespuesta[];
  onAbrir: (hilo: string) => void;
  onQuitar: (hilo: string) => void;
}): JSX.Element | null {
  if (avisos.length === 0) return null;
  return (
    <section
      aria-label={t('followUp.groupTitle')}
      class="border-border-subtle bg-bg-subtle/60 border-b px-4 py-2"
    >
      <h2 class="text-text-subtle flex items-center gap-1.5 text-[11px] font-semibold tracking-[0.06em] uppercase">
        <Glyph name="clock" size={14} />
        {t('followUp.groupTitle')}
      </h2>
      <ul>
        {avisos.map((a) => {
          const asunto = a.asunto || t('common.noSubject');
          return (
            <li key={a.hilo} class="flex items-center gap-1">
              <button
                type="button"
                onClick={() => onAbrir(a.hilo)}
                class="sytue-focus-ring rounded-control flex min-w-0 flex-1 items-baseline gap-2 py-1.5 text-left text-sm pointer-coarse:min-h-[max(44px,2.75rem)] pointer-coarse:items-center"
              >
                <span class="text-text min-w-0 flex-1 truncate font-medium hover:underline">
                  {asunto}
                </span>
                <span class="sytue-meta shrink-0">{formatTimeAgo(locale, new Date(a.desde))}</span>
              </button>
              <Button
                size="sm"
                variant="ghost"
                iconOnly
                aria-label={t('followUp.removeNamed', { subject: asunto })}
                title={t('followUp.remove')}
                leadingIcon={<Icon name="close" size={14} />}
                onClick={() => onQuitar(a.hilo)}
              />
            </li>
          );
        })}
      </ul>
    </section>
  );
}
