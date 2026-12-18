/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * ManageConversions — las conversiones de un vídeo en Gestionar (solo quien edita):
 * a qué formatos se ha convertido, cómo va cada una, cuánto ocupa y borrarla para
 * liberar su espacio. Borrar pregunta antes, como «Quitar calidades»: volver a tenerla
 * es convertir otra vez. Mientras se convierte no se puede borrar (el servicio
 * contesta 409); se espera a que termine.
 *
 * Convertir se hace desde Ver, en el menú «Descargar».
 */
import type { JSX } from 'preact';
import { useId } from 'preact/hooks';
import {
  Button,
  Card,
  Icon,
  IconButton,
  Skeleton,
  Spinner,
  formatBytes,
  useConfirm,
} from '@sytue/ui';
import type { Locale } from '@sytue/i18n';
import type { T } from '../i18n/index.js';
import { textoDeEstado } from '../lib/conversiones.js';
import type { Conversion } from '../lib/tipos.js';
import { useConversiones } from './useConversiones.js';

export function ManageConversions({
  t,
  locale,
  videoId,
}: {
  t: T;
  locale: Locale;
  videoId: string;
}): JSX.Element | null {
  const id = useId();
  const { confirmar, dialogo } = useConfirm();
  const conv = useConversiones(t, locale, videoId, true);
  const { datos } = conv;

  // Sin permiso, en la bóveda o con el vídeo aún sin terminar no hay nada que gestionar.
  if (conv.fallo === 'oculto') return null;

  const nombreDe = (i: Conversion): string =>
    datos?.formats.find((f) => f.format === i.format)?.name ?? i.format.toUpperCase();

  const quitar = async (i: Conversion): Promise<void> => {
    const nombre = nombreDe(i);
    const ok = await confirmar({
      mensaje: i.status === 'ready' ? `${nombre} · ${formatBytes(locale, i.bytes)}` : nombre,
      confirmLabel: t('convert.delete'),
      tone: 'danger',
    });
    if (ok) await conv.borrar(i.format);
  };

  return (
    <Card class="flex flex-col gap-3 p-5">
      <section aria-labelledby={`${id}-titulo`} class="flex flex-col gap-3">
        <h2 id={`${id}-titulo`} class="text-text text-base font-semibold">
          {t('manage.conversions')}
        </h2>
        {conv.fallo === 'error' ? (
          <div class="flex flex-wrap items-center gap-3">
            <p class="text-text-muted text-sm" role="status">
              {t('errors.description')}
            </p>
            <Button variant="secondary" size="sm" onClick={conv.cargar}>
              {t('errors.retry')}
            </Button>
          </div>
        ) : !datos ? (
          <div
            class="flex flex-col gap-2"
            role="status"
            aria-busy="true"
            aria-label={t('player.loading')}
          >
            <Skeleton height="1.5rem" />
            <Skeleton height="1.5rem" width="80%" />
          </div>
        ) : datos.items.length === 0 ? (
          <p class="text-text-muted text-sm">{t('manage.conversionsEmpty')}</p>
        ) : (
          <ul class="divide-border flex flex-col divide-y">
            {datos.items.map((i) => (
              <li key={i.format} class="flex items-center gap-3 py-2">
                <div class="min-w-0 flex-1">
                  <p class="text-text text-sm font-semibold">{nombreDe(i)}</p>
                  <p
                    class={
                      i.status === 'failed'
                        ? 'text-danger-text flex items-center gap-1 text-xs'
                        : 'text-text-muted flex items-center gap-1.5 text-xs'
                    }
                  >
                    {i.status === 'pending' || i.status === 'running' ? (
                      <span aria-hidden="true" class="inline-flex">
                        <Spinner size={12} />
                      </span>
                    ) : i.status === 'failed' ? (
                      <Icon name="warning" size={12} />
                    ) : null}
                    {textoDeEstado(t, i)}
                    {i.status === 'ready' ? ` · ${formatBytes(locale, i.bytes)}` : ''}
                  </p>
                  {i.status === 'failed' && i.failure ? (
                    <p class="text-text-subtle mt-0.5 text-xs break-words">{i.failure}</p>
                  ) : null}
                </div>
                <IconButton
                  tone="danger"
                  label={`${t('convert.delete')} · ${nombreDe(i)}`}
                  disabled={i.status === 'running' || conv.ocupados.has(i.format)}
                  onClick={() => void quitar(i)}
                >
                  <Icon name="trash" size={16} />
                </IconButton>
              </li>
            ))}
          </ul>
        )}
        <p class="sr-only" role="status" aria-live="polite">
          {conv.anuncio}
        </p>
      </section>
      {dialogo}
    </Card>
  );
}
