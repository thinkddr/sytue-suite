/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La franja de una tabla que se llena de un origen externo: de cuál, cuándo se actualizó y,
 * si la última vez falló o quedó algo fuera, qué ha pasado. Sus filas no se escriben a mano.
 */
import type { JSX } from 'preact';
import { Button, Icon } from '@sytue/ui';
import { formatDateTime, type Locale } from '@sytue/i18n';
import type { BasesFeed } from '@sytue/api-clients/bases';
import type { T } from '../i18n/index.js';
import { FALLO_DE_DATOS } from '../lib/origenes.js';

export function BarraDatos(p: {
  t: T;
  locale: Locale;
  feed: BasesFeed;
  /** Actualizar ahora: propietario y editor. */
  onActualizar?: (() => void) | undefined;
  actualizando: boolean;
}): JSX.Element {
  const { t, feed } = p;
  const enMarcha = p.actualizando || feed.running;
  return (
    <div class="border-border bg-bg-subtle flex min-w-0 flex-wrap items-center gap-x-3 gap-y-1 rounded-md border px-3 py-2 text-sm">
      <Icon name="database" size={16} class="text-text-muted shrink-0" />
      <div class="min-w-0 flex-1">
        <p class="text-text break-words">
          {t('data.source')}: {feed.source_name}
          {feed.last_ok_at ? (
            <span class="text-text-muted">
              {' · '}
              {t('bases.updated', { date: formatDateTime(p.locale, feed.last_ok_at) })}
            </span>
          ) : null}
        </p>
        {feed.last_error ? (
          <p role="alert" class="text-danger-text">
            {t(FALLO_DE_DATOS[feed.last_error])}
          </p>
        ) : null}
        {feed.truncated ? <p class="text-text-muted">{t('data.truncated')}</p> : null}
        {feed.rejected > 0 ? (
          <p class="text-text-muted">{t('data.rejected', { n: feed.rejected })}</p>
        ) : null}
      </div>
      {p.onActualizar ? (
        <Button
          size="sm"
          variant="secondary"
          loading={enMarcha}
          disabled={enMarcha}
          onClick={p.onActualizar}
        >
          {t('data.refresh')}
        </Button>
      ) : null}
    </div>
  );
}
