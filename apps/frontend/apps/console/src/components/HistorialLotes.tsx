/**
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * HistorialLotes — las acciones en lote recientes y a quién no se aplicaron.
 *
 * Sytue ID apunta cada lote como un trabajo —qué, cuántos y cómo acabó cada
 * persona— y nadie podía verlo: en cuanto se cerraba el aviso de «se aplicó a 28
 * de 30», no quedaba forma de saber cuáles eran los dos. Se pide al desplegar: es
 * consulta de después, no algo que haga falta en cada visita al directorio.
 *
 * Uno que sigue corriendo se puede parar: Sytue ID se detiene antes de la siguiente
 * persona y no deshace nada, así que aquí se dice por dónde iba y se vuelve a leer.
 */
import { useState } from 'preact/hooks';
import { Badge, Button, ConfirmDialog, InlineHelp, Spinner } from '@sytue/ui';
import type { BadgeTone } from '@sytue/ui';
import { formatDateTime, type Locale } from '@sytue/i18n';
import type { T } from '../i18n/index.js';
import { useT } from '../i18n/index.js';
import { useTGestion, type ClaveGestion, type TGestion } from '../i18n/gestion/index.js';
import { useTHerramientas } from '../i18n/herramientas/index.js';
import { volverAEntrarSinSesion } from '../lib/reautenticar.js';
import { motivoDeStatus } from './EstadoDeCarga.js';
import { fallosDelLote, type ResultadoLote, type TrabajoLote } from '../lib/gestion.js';

/** Motivo legible de cada código estable del lote (admin_bulk.go en Sytue ID). */
const MOTIVO: Record<string, ClaveGestion> = {
  not_found: 'gestion.lote.codigo.not_found',
  self: 'gestion.lote.codigo.self',
  forbidden: 'gestion.lote.codigo.forbidden',
  deleted: 'gestion.lote.codigo.deleted',
  last_owner: 'gestion.lote.codigo.last_owner',
  last_admin: 'gestion.lote.codigo.last_admin',
  // Suspender sigue esperando a Rooms (D1): a esa persona no se le cambió nada y se
  // puede repetir cuando vuelva. Sin esta entrada caía en «error inesperado».
  matrix_revocation_unconfirmed: 'gestion.lote.codigo.matrix_revocation_unconfirmed',
  platform_blocked: 'gestion.lote.codigo.platform_blocked',
};

export function motivoDeLote(code: string | undefined, tg: TGestion): string {
  return tg(MOTIVO[code ?? ''] ?? 'gestion.lote.codigo.error');
}

const ESTADO: Record<string, { clave: ClaveGestion; tono: BadgeTone }> = {
  ejecutando: { clave: 'gestion.lotes.estado.ejecutando', tono: 'info' },
  terminado: { clave: 'gestion.lotes.estado.terminado', tono: 'success' },
  cancelado: { clave: 'gestion.lotes.estado.cancelado', tono: 'neutral' },
  interrumpido: { clave: 'gestion.lotes.estado.interrumpido', tono: 'warning' },
};

function accion(a: string, t: T, tg: TGestion): string {
  switch (a) {
    case 'suspend':
      return t('users.bulk.suspend');
    case 'reactivate':
      return t('users.bulk.reactivate');
    case 'revoke_sessions':
      return t('users.bulk.revokeSessions');
    case 'set_role':
      return tg('gestion.lotes.accion.setRole');
    default:
      return a;
  }
}

/** La lista de a quién no se aplicó un lote (la usa también el aviso del directorio). */
export function FallosLote({
  fallos,
  nombre,
  tg,
}: {
  fallos: readonly ResultadoLote[];
  /** Nombre visible de un id, si la pantalla lo tiene cargado. */
  nombre: (id: string) => string;
  tg: TGestion;
}) {
  return (
    <ul class="flex flex-col gap-1">
      {fallos.map((f) => (
        <li key={f.id} class="flex flex-wrap items-baseline gap-x-2 text-sm">
          <span class="text-text font-medium">{nombre(f.id)}</span>
          <span class="text-text-muted">{motivoDeLote(f.code, tg)}</span>
        </li>
      ))}
    </ul>
  );
}

export default function HistorialLotes({
  locale,
  nombre,
}: {
  locale: Locale;
  nombre: (id: string) => string;
}) {
  const t = useT(locale);
  const tg = useTGestion(locale);
  const th = useTHerramientas(locale);
  const [aParar, setAParar] = useState<TrabajoLote | null>(null);
  const [parando, setParando] = useState(false);
  const [aviso, setAviso] = useState<{ tono: 'info' | 'danger'; texto: string } | null>(null);
  const [estado, setEstado] = useState<'cerrado' | 'cargando' | 'error' | 'ok'>('cerrado');
  const [lotes, setLotes] = useState<TrabajoLote[]>([]);
  const [detalle, setDetalle] = useState<Record<string, TrabajoLote | 'cargando' | 'error'>>({});

  async function cargar() {
    setEstado('cargando');
    try {
      const res = await fetch('/api/admin/jobs', { headers: { accept: 'application/json' } });
      if (!res.ok) throw new Error(String(res.status));
      const d = (await res.json()) as { jobs?: TrabajoLote[] };
      setLotes(d.jobs ?? []);
      // El detalle de antes podía ser de un lote a medias.
      setDetalle({});
      setEstado('ok');
    } catch {
      setEstado('error');
    }
  }

  async function verDetalle(id: string) {
    setDetalle((p) => ({ ...p, [id]: 'cargando' }));
    try {
      const res = await fetch(`/api/admin/jobs/${encodeURIComponent(id)}`, {
        headers: { accept: 'application/json' },
      });
      if (!res.ok) throw new Error(String(res.status));
      const lote = (await res.json()) as TrabajoLote;
      setDetalle((p) => ({ ...p, [id]: lote }));
    } catch {
      setDetalle((p) => ({ ...p, [id]: 'error' }));
    }
  }

  async function parar(lote: TrabajoLote) {
    setParando(true);
    setAviso(null);
    let status = 0;
    try {
      const res = await fetch(`/api/admin/jobs/${encodeURIComponent(lote.id)}`, {
        method: 'POST',
        headers: { 'content-type': 'application/json' },
        body: JSON.stringify({ action: 'cancel' }),
      });
      if (await volverAEntrarSinSesion(res)) return;
      status = res.status;
    } catch {
      // Sin respuesta: el aviso de abajo.
    } finally {
      setParando(false);
    }
    setAParar(null);
    setAviso(
      status === 200
        ? { tono: 'info', texto: th('herr.lotes.pedido') }
        : status === 409
          ? { tono: 'info', texto: th('herr.lotes.yaAcabo') }
          : { tono: 'danger', texto: motivoDeStatus(status, th) },
    );
    // Cómo ha quedado lo dice Sytue ID, no este botón.
    await cargar();
  }

  return (
    <section
      aria-labelledby="lotes-titulo"
      // `mt-4` y no `mb-4`: con el margen abajo la tarjeta iba PEGADA a la barra
      // de filtros y dejaba 32 px antes de la tabla (su margen más el de ella).
      class="border-border bg-surface mx-4 mt-4 rounded-lg border"
    >
      {/* Título y ayuda APILADOS, con el botón a su derecha, como la tarjeta de
          bajas de al lado. En una sola fila, en un teléfono la ayuda quedaba en
          una columna de 110 px —cinco renglones— entre el título y el botón. */}
      <div class="flex items-center gap-3 px-3 py-2.5">
        <div class="min-w-0 flex-1">
          <h2 id="lotes-titulo" class="text-text text-sm font-semibold">
            {tg('gestion.lotes.titulo')}
          </h2>
          <p class="text-text-muted text-sm text-pretty">{tg('gestion.lotes.ayuda')}</p>
        </div>
        {estado === 'cerrado' || estado === 'error' ? (
          <Button size="sm" variant="secondary" onClick={() => void cargar()}>
            {estado === 'error' ? t('common.tryAgain') : tg('gestion.lotes.ver')}
          </Button>
        ) : lotes.some((l) => l.status === 'ejecutando') ? (
          <Button
            size="sm"
            variant="secondary"
            disabled={estado === 'cargando'}
            onClick={() => void cargar()}
          >
            {t('platform.versions.refresh')}
          </Button>
        ) : null}
      </div>
      {aviso ? (
        <InlineHelp tone={aviso.tono} class="mx-3 mb-3">
          {aviso.texto}
        </InlineHelp>
      ) : null}
      {estado === 'cargando' ? (
        <p class="text-text-muted flex items-center gap-2 px-3 pb-3 text-sm" role="status">
          <Spinner size={16} /> {t('common.loading')}
        </p>
      ) : estado === 'error' ? (
        <p class="text-danger-text px-3 pb-3 text-sm" role="alert">
          {tg('gestion.lotes.error')}
        </p>
      ) : estado === 'ok' ? (
        lotes.length === 0 ? (
          <p class="text-text-muted px-3 pb-3 text-sm">{tg('gestion.lotes.vacio')}</p>
        ) : (
          <ul class="border-border divide-border divide-y border-t">
            {lotes.map((l) => {
              const e = ESTADO[l.status];
              const d = detalle[l.id];
              return (
                <li key={l.id} class="flex flex-col gap-2 px-3 py-2">
                  <div class="flex flex-wrap items-center gap-x-3 gap-y-1">
                    <span class="text-text min-w-0 flex-1 text-sm font-medium">
                      {accion(l.action, t, tg)}
                      <span class="sytue-meta ml-2">{formatDateTime(locale, l.created_at)}</span>
                    </span>
                    <span class="text-text-muted text-sm tabular-nums">
                      {tg('gestion.lotes.progreso', { done: l.done, total: l.total })}
                    </span>
                    <Badge tone={e?.tono ?? 'neutral'}>{e ? tg(e.clave) : l.status}</Badge>
                    {l.status !== 'ejecutando' ? null : l.cancel_requested ? (
                      <span class="text-text-muted text-sm">{th('herr.lotes.parando')}</span>
                    ) : (
                      <Button size="sm" variant="secondary" onClick={() => setAParar(l)}>
                        {th('herr.lotes.parar')}
                      </Button>
                    )}
                    {d === undefined || d === 'error' ? (
                      <Button size="sm" variant="ghost" onClick={() => void verDetalle(l.id)}>
                        {d === 'error' ? t('common.tryAgain') : tg('gestion.lotes.detalle')}
                      </Button>
                    ) : null}
                  </div>
                  {d === 'cargando' ? (
                    <Spinner size={16} />
                  ) : d && d !== 'error' ? (
                    fallosDelLote(d.results).length === 0 ? (
                      // «Se aplicó a todas» solo si llegó a todas: uno parado a la mitad no
                      // tiene fallos, pero tampoco se aplicó a las que quedaban.
                      d.status === 'terminado' ? (
                        <p class="text-success-text text-sm">{tg('gestion.lotes.todosBien')}</p>
                      ) : (
                        <p class="text-text-muted text-sm">
                          {th('herr.lotes.hastaAqui', { done: d.done, total: d.total })}
                        </p>
                      )
                    ) : (
                      <div class="bg-bg-subtle rounded-md px-3 py-2">
                        <p class="text-text mb-1 text-sm font-medium">
                          {tg('gestion.lote.fallos')}
                        </p>
                        <FallosLote fallos={fallosDelLote(d.results)} nombre={nombre} tg={tg} />
                      </div>
                    )
                  ) : null}
                </li>
              );
            })}
          </ul>
        )
      ) : null}
      <ConfirmDialog
        open={aParar !== null}
        onClose={() => setAParar(null)}
        onConfirm={() => {
          if (aParar) void parar(aParar);
        }}
        title={th('herr.lotes.titulo')}
        confirmLabel={th('herr.lotes.parar')}
        tone="danger"
        busy={parando}
      >
        {aParar ? (
          <p class="text-text-muted text-sm leading-relaxed">
            {th('herr.lotes.cuerpo', {
              action: accion(aParar.action, t, tg),
              done: aParar.done,
              total: aParar.total,
            })}
          </p>
        ) : null}
      </ConfirmDialog>
    </section>
  );
}
