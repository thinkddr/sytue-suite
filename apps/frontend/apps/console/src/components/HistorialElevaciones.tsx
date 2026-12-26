/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * HistorialElevaciones — quién ha pedido permisos elevados, para qué y quién lo decidió.
 *
 * La pantalla solo enseñaba lo pendiente y lo que está en marcha: en cuanto una
 * elevación caducaba, su motivo y quién la aprobó dejaban de verse en ningún sitio, que
 * es lo que pregunta una auditoría. Sytue ID devuelve como mucho las 200 últimas.
 */
import { useState } from 'preact/hooks';
import { Badge, Button, type BadgeTone } from '@sytue/ui';
import { formatDateTime, formatNumber, type Locale } from '@sytue/i18n';
import { useT } from '../i18n/index.js';
import { useTGestion } from '../i18n/gestion/index.js';
import { useTHerramientas } from '../i18n/herramientas/index.js';
import { descargarCsv } from '../lib/csv.js';
import type { PimActivation } from '../lib/types.js';

/** El LIMIT del servicio: si llegan tantas, puede haber más. */
const MAX_DEL_SERVICIO = 200;
const DE_ENTRADA = 20;

export default function HistorialElevaciones({
  activaciones,
  estado,
  locale,
}: {
  activaciones: readonly PimActivation[];
  /** El tono y el rótulo de un estado, que ya los sabe el panel. */
  estado: (a: PimActivation) => { tono: BadgeTone; texto: string };
  locale: Locale;
}) {
  const t = useT(locale);
  const tg = useTGestion(locale);
  const th = useTHerramientas(locale);
  const [todas, setTodas] = useState(false);
  const orden = [...activaciones].sort((a, b) => b.requestedAt.localeCompare(a.requestedAt));

  function exportar() {
    descargarCsv('elevaciones', [
      [
        'requested_at',
        'email',
        'name',
        'role',
        'status',
        'minutes',
        'reason',
        'decided_by',
        'activated_at',
        'expires_at',
      ],
      ...orden.map((a) => [
        a.requestedAt,
        a.userEmail,
        a.userName,
        a.roleName,
        a.effectiveStatus,
        String(a.durationMinutes),
        a.justification,
        a.approvedByEmail ?? '',
        a.activatedAt ?? '',
        a.expiresAt ?? '',
      ]),
    ]);
  }

  return (
    <section aria-labelledby="historial-elevaciones">
      <div class="mb-2 flex flex-wrap items-center gap-2">
        <h3 id="historial-elevaciones" class="text-text text-sm font-semibold">
          {th('herr.elevaciones.titulo')}
        </h3>
        {orden.length > 0 ? (
          <Button size="sm" variant="secondary" class="ml-auto" onClick={exportar}>
            {tg('gestion.directorio.exportar')}
          </Button>
        ) : null}
      </div>
      {orden.length === 0 ? (
        <p class="text-text-muted text-sm">{th('herr.elevaciones.vacio')}</p>
      ) : (
        <>
          <p class="text-text-muted mb-2 text-sm">
            {orden.length >= MAX_DEL_SERVICIO
              ? `${th('herr.elevaciones.tope', { count: MAX_DEL_SERVICIO })} `
              : null}
            {th('herr.avisoCsv')}
          </p>
          <ul class="border-border bg-surface divide-border divide-y rounded-md border">
            {(todas ? orden : orden.slice(0, DE_ENTRADA)).map((a) => {
              const e = estado(a);
              return (
                <li key={a.id} class="flex flex-wrap items-start gap-x-3 gap-y-1 px-3 py-2">
                  <span class="min-w-0 flex-1 basis-60">
                    <span class="text-text block text-sm font-medium break-words">
                      {a.roleName} · {a.userEmail}
                    </span>
                    <span class="text-text-muted block text-sm break-words">
                      {a.justification || t('pim.noJustification')}
                    </span>
                    {a.approvedByEmail ? (
                      <span class="text-text-muted block text-sm break-words">
                        {th('herr.elevaciones.decidio', { email: a.approvedByEmail })}
                      </span>
                    ) : null}
                  </span>
                  <span class="text-text-muted text-sm tabular-nums">
                    {formatDateTime(locale, a.requestedAt)} ·{' '}
                    {t('pim.minutes', { minutes: formatNumber(locale, a.durationMinutes) })}
                  </span>
                  <Badge tone={e.tono}>{e.texto}</Badge>
                </li>
              );
            })}
          </ul>
          {!todas && orden.length > DE_ENTRADA ? (
            <Button size="sm" variant="ghost" class="mt-2" onClick={() => setTodas(true)}>
              {th('herr.elevaciones.verTodas', { count: orden.length })}
            </Button>
          ) : null}
        </>
      )}
    </section>
  );
}
