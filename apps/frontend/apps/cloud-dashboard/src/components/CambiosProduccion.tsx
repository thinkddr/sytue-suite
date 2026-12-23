/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Qué código cambió entre la producción de ahora y otra anterior: la primera pregunta
 * cuando algo se rompe después de publicar.
 *
 * Sale de los despliegues cargados, no del historial de git (el panel no lo lee), y lo
 * dice: la lista completa está en el repositorio, a un enlace.
 */
import { useState } from 'preact/hooks';
import { Card, CardBody, CardHeader, CardTitle, FieldGroup, Select, EmptyState } from '@sytue/ui';
import type { Locale } from '@sytue/i18n';
import type { Deployment } from '../lib/types.js';
import type { T } from '../i18n/index.js';
import {
  cambiosEntre,
  enlaceDeComparacion,
  enlaceDeCommit,
  produccionesAnteriores,
} from '../lib/despliegues.js';
import { formatDate } from '../lib/format.js';

const ENLACE =
  'text-primary-text sytue-focus-ring-inset rounded-sm font-medium hover:underline focus-visible:outline-none';

export default function CambiosProduccion({
  items,
  repoUrl,
  t,
  locale,
}: {
  items: Deployment[];
  /** Dirección completa del repositorio; sin ella no hay enlaces, y la lista sigue. */
  repoUrl: string;
  t: T;
  locale: Locale;
}) {
  const actual = items.find((d) => d.current);
  const anteriores = produccionesAnteriores(items);
  const [elegida, setElegida] = useState('');
  const otra = anteriores.find((d) => d.id === elegida) ?? anteriores[0];
  // Con una sola producción no hay dos cosas que comparar.
  if (!actual?.commitSha || !otra) return null;

  const { sentido, commits } = cambiosEntre(items, actual, otra);
  const comparacion =
    sentido === 'entran'
      ? enlaceDeComparacion(repoUrl, otra, actual)
      : enlaceDeComparacion(repoUrl, actual, otra);

  return (
    <Card class="mb-4">
      <CardHeader class="flex-wrap">
        <CardTitle as="h2">{t('deployments.changes.title')}</CardTitle>
        <FieldGroup label={t('deployments.changes.with')} htmlFor="cambios-con" class="w-64">
          <Select
            id="cambios-con"
            value={otra.id}
            onChange={(e) => setElegida(e.currentTarget.value)}
          >
            {anteriores.map((d) => (
              <option key={d.id} value={d.id}>
                {`${d.commitSha} · ${formatDate(locale, d.createdAt)}`}
              </option>
            ))}
          </Select>
        </FieldGroup>
      </CardHeader>
      <CardBody class="flex flex-col gap-3">
        <div aria-live="polite">
          {commits.length === 0 ? (
            <EmptyState compact title={t('deployments.changes.none')} />
          ) : (
            <p class="text-text-muted text-sm">
              {t(sentido === 'entran' ? 'deployments.changes.in' : 'deployments.changes.out', {
                count: commits.length,
              })}
            </p>
          )}
        </div>
        {commits.length > 0 ? (
          <ul class="divide-border divide-y">
            {commits.map((d) => {
              const enlace = enlaceDeCommit(repoUrl, d);
              return (
                <li key={d.id} class="flex flex-wrap items-baseline gap-x-3 gap-y-1 py-2">
                  <span class="font-mono text-sm">
                    {enlace ? (
                      <a href={enlace} target="_blank" rel="noreferrer" class={ENLACE}>
                        {d.commitSha}
                      </a>
                    ) : (
                      d.commitSha
                    )}
                  </span>
                  <span class="text-text min-w-0 flex-1 break-words">
                    {d.commitMessage || t('deployments.noMessage')}
                  </span>
                  <span class="text-text-subtle text-sm">{formatDate(locale, d.createdAt)}</span>
                </li>
              );
            })}
          </ul>
        ) : null}
        <p class="text-text-subtle text-sm">
          {t('deployments.changes.note')}{' '}
          {comparacion ? (
            <a href={comparacion} target="_blank" rel="noreferrer" class={ENLACE}>
              {t('deployments.changes.repo')}
            </a>
          ) : null}
        </p>
      </CardBody>
    </Card>
  );
}
