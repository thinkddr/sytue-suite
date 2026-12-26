/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * ActividadPersona — lo último que ha hecho una persona, en su ficha.
 *
 * Son los eventos de identidad y administración (entrar, cambiar la contraseña, tocar
 * un ajuste) que apunta Sytue ID, los veinte últimos, y lo dice: lo que hace dentro de
 * cada app está en Auditoría, y una lista corta sin explicar se lee como «no hizo más».
 */
import { Badge, Button } from '@sytue/ui';
import { formatDateTime, type Locale } from '@sytue/i18n';
import { useT } from '../i18n/index.js';
import { useTGestion } from '../i18n/gestion/index.js';
import { useTHerramientas } from '../i18n/herramientas/index.js';
import type { AuditEvent } from '../lib/types.js';
import { r } from '../lib/rutas.js';
import { pedirJson, useCarga } from '../lib/useCarga.js';
import { EstadoDeCarga } from './EstadoDeCarga.js';

const CUANTOS = 20;

export default function ActividadPersona({ userId, locale }: { userId: string; locale: Locale }) {
  const t = useT(locale);
  const tg = useTGestion(locale);
  const th = useTHerramientas(locale);
  const [carga, ver] = useCarga(() =>
    pedirJson<{ items?: AuditEvent[] }>(
      `/api/admin/audit?actor=${encodeURIComponent(userId)}&limit=${CUANTOS}`,
    ),
  );
  const sucesos = carga.estado === 'ok' ? (carga.datos.items ?? []) : [];

  return (
    <section aria-labelledby={`actividad-${userId}`} class="flex flex-col gap-2">
      <div class="flex items-center justify-between gap-2">
        <h3 id={`actividad-${userId}`} class="text-text text-sm font-semibold">
          {th('herr.actividad.titulo')}
        </h3>
        {carga.estado === 'cerrado' ? (
          <Button size="sm" variant="secondary" onClick={() => void ver()}>
            {tg('gestion.acceso.ver')}
          </Button>
        ) : null}
      </div>
      <EstadoDeCarga carga={carga} locale={locale} onReintentar={() => void ver()} />
      {carga.estado === 'ok' ? (
        <>
          <p class="text-text-muted text-sm">
            {th('herr.actividad.ultimos', { count: CUANTOS })}{' '}
            <a href={r('/audit')} class="text-primary-text hover:underline">
              {t('nav.audit')}
            </a>
          </p>
          {sucesos.length === 0 ? (
            <p class="text-text-muted text-sm">{th('herr.actividad.vacia')}</p>
          ) : (
            <ul class="border-border divide-border max-h-72 divide-y overflow-y-auto rounded-md border">
              {sucesos.map((s) => (
                <li key={s.id} class="flex flex-wrap items-center gap-x-3 gap-y-1 px-3 py-2">
                  <span class="min-w-0 flex-1">
                    <span class="text-text block font-mono text-sm break-all">{s.type}</span>
                    {s.target ? (
                      <span class="sytue-meta block truncate" title={s.target}>
                        {s.target}
                      </span>
                    ) : null}
                  </span>
                  {s.ok ? null : <Badge tone="danger">{th('herr.actividad.fallido')}</Badge>}
                  <span class="text-text-muted text-sm tabular-nums">
                    {formatDateTime(locale, s.at)}
                  </span>
                </li>
              ))}
            </ul>
          )}
        </>
      ) : null}
    </section>
  );
}
