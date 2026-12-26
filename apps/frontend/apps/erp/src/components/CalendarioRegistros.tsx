/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Una lista con fechas vista por meses (`lib/calendario.ts`): rejilla de lunes a domingo en
 * el escritorio y, en el teléfono, solo los días que tienen algo. Un registro sale en todos
 * los días que ocupa. Se leen todos de una vez —el servicio no filtra por rango— y, si no
 * han cabido, se dice: un día vacío no puede ser que no se ha leído. Fyne:
 * `calendario_vista.go`.
 */
import type { JSX } from 'preact';
import { useEffect, useMemo, useState } from 'preact/hooks';
import { Button, cx, EmptyState, Icon, IconButton, InlineHelp, Modal, Skeleton } from '@sytue/ui';
import type { T } from '../i18n/index.js';
import { mensajeDeError } from '../lib/api.js';
import { diaDe, diasDelMes, repartirEnDias, sumarMeses } from '../lib/calendario.js';
import { traerTodas, type Todas } from '../lib/paginas.js';
import { nombreDe } from './formato.js';
import { hoyISO } from './Seguimiento.js';
import type { Acotado } from './TableroEtapas.js';
import type { Modelo, Registro } from './tipos.js';

/** Los que caben en una casilla antes de «y 3 más». */
const POR_DIA = 3;

export function CalendarioRegistros({
  modelo,
  acotado,
  revision,
  locale,
  t,
  onAbrir,
}: {
  modelo: Modelo;
  acotado: Acotado;
  revision: number;
  locale: string;
  t: T;
  onAbrir: (r: Registro) => void;
}): JSX.Element {
  const hoy = hoyISO();
  const [mes, setMes] = useState(hoy.slice(0, 7));
  const [datos, setDatos] = useState<Todas | null>(null);
  const [error, setError] = useState('');
  /** El día cuya lista entera se está viendo. */
  const [abierto, setAbierto] = useState('');
  const clave = JSON.stringify(acotado);

  useEffect(() => {
    let vivo = true;
    const abort = new AbortController();
    setError('');
    traerTodas(modelo.clave, { ...acotado, orden: 'fecha_inicio' }, abort.signal)
      .then((d) => vivo && setDatos(d))
      .catch((e: unknown) => {
        if (vivo) setError(mensajeDeError(e, t));
      });
    return () => {
      vivo = false;
      abort.abort();
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps -- `clave` es `acotado` por valor
  }, [modelo, clave, revision, t]);

  const dias = useMemo(() => diasDelMes(mes), [mes]);
  const { porDia, sinFecha } = useMemo(
    () => repartirEnDias(datos?.registros ?? [], dias),
    [datos, dias],
  );
  const enUTC = (dia: string, opciones: Intl.DateTimeFormatOptions): string =>
    new Intl.DateTimeFormat(locale, { ...opciones, timeZone: 'UTC' }).format(
      new Date(`${dia}T00:00:00Z`),
    );
  /** El nombre y, si es una hora de ese mismo día, a cuál. */
  const rotulo = (r: Registro, dia: string): string => {
    const inicio = r.data['fecha_inicio'];
    if (typeof inicio !== 'string' || !inicio.includes('T') || diaDe(inicio) !== dia)
      return nombreDe(r);
    return `${new Intl.DateTimeFormat(locale, { timeStyle: 'short' }).format(new Date(inicio))} ${nombreDe(r)}`;
  };
  const ficha = (r: Registro, dia: string): JSX.Element => (
    <button
      type="button"
      class="sytue-focus-ring bg-selected text-text block w-full truncate rounded px-1.5 py-0.5 text-left text-xs pointer-coarse:min-h-[max(44px,2.75rem)]"
      title={rotulo(r, dia)}
      onClick={() => {
        setAbierto('');
        onAbrir(r);
      }}
    >
      {rotulo(r, dia)}
    </button>
  );
  const conAlgo = dias.filter((d) => d.startsWith(mes) && (porDia.get(d)?.length ?? 0) > 0);

  return (
    <section class="space-y-3" aria-label={t('calendar.title')} aria-busy={!datos && !error}>
      <div class="flex flex-wrap items-center gap-2">
        <IconButton
          label={t('calendar.previous')}
          showTitle
          onClick={() => setMes(sumarMeses(mes, -1))}
        >
          <Icon name="chevronLeft" size={16} />
        </IconButton>
        <h2 class="text-text min-w-40 text-center text-sm font-semibold" aria-live="polite">
          {enUTC(`${mes}-01`, { month: 'long', year: 'numeric' })}
        </h2>
        <IconButton label={t('calendar.next')} showTitle onClick={() => setMes(sumarMeses(mes, 1))}>
          <Icon name="chevronRight" size={16} />
        </IconButton>
        <Button size="sm" variant="ghost" onClick={() => setMes(hoy.slice(0, 7))}>
          {t('tasks.today')}
        </Button>
      </div>
      {error ? <InlineHelp tone="danger">{error}</InlineHelp> : null}
      {datos && !datos.completo ? (
        <InlineHelp tone="warning">{t('data.partial', { n: datos.registros.length })}</InlineHelp>
      ) : null}
      {sinFecha > 0 ? (
        <p class="text-text-muted text-xs">{t('calendar.undated', { count: sinFecha })}</p>
      ) : null}
      {!datos ? (
        error ? null : (
          <Skeleton width="100%" height="24rem" />
        )
      ) : (
        <>
          <div class="border-border rounded-card grid grid-cols-7 overflow-hidden border max-md:hidden">
            {dias.slice(0, 7).map((d) => (
              <div
                key={d}
                class="sytue-overline text-text-muted border-border bg-surface border-b px-2 py-1.5"
              >
                {enUTC(d, { weekday: 'short' })}
              </div>
            ))}
            {dias.map((d) => {
              const suyos = porDia.get(d) ?? [];
              return (
                <div
                  key={d}
                  data-dia={d}
                  class={cx(
                    'border-border-subtle min-h-24 min-w-0 space-y-1 border-t border-r p-1',
                    d.startsWith(mes) ? 'bg-surface' : 'bg-bg-subtle/50',
                  )}
                >
                  <span
                    class={cx(
                      'inline-block px-1 text-xs tabular-nums',
                      d === hoy
                        ? 'text-primary-text font-bold underline'
                        : d.startsWith(mes)
                          ? 'text-text'
                          : 'text-text-subtle',
                    )}
                    {...(d === hoy ? { 'aria-current': 'date' } : {})}
                  >
                    {Number(d.slice(8))}
                  </span>
                  {suyos.slice(0, POR_DIA).map((r) => (
                    <div key={r.id}>{ficha(r, d)}</div>
                  ))}
                  {suyos.length > POR_DIA ? (
                    <button
                      type="button"
                      class="sytue-focus-ring text-text-muted hover:text-text min-h-[24px] px-1 text-xs underline pointer-coarse:min-h-[max(44px,2.75rem)]"
                      onClick={() => setAbierto(d)}
                    >
                      {t('calendar.more', { n: suyos.length - POR_DIA })}
                    </button>
                  ) : null}
                </div>
              );
            })}
          </div>
          <div class="md:hidden">
            {conAlgo.length === 0 ? (
              <EmptyState compact title={t('calendar.empty')} />
            ) : (
              <ul class="space-y-3">
                {conAlgo.map((d) => (
                  <li key={d}>
                    <h3 class="text-text-muted mb-1 text-xs font-semibold">
                      {enUTC(d, { weekday: 'long', day: 'numeric', month: 'long' })}
                    </h3>
                    <div class="space-y-1">
                      {porDia.get(d)!.map((r) => (
                        <div key={r.id}>{ficha(r, d)}</div>
                      ))}
                    </div>
                  </li>
                ))}
              </ul>
            )}
          </div>
        </>
      )}
      {abierto ? (
        <Modal
          open
          size="sm"
          onClose={() => setAbierto('')}
          title={enUTC(abierto, { weekday: 'long', day: 'numeric', month: 'long' })}
        >
          <div class="space-y-1">
            {(porDia.get(abierto) ?? []).map((r) => (
              <div key={r.id}>{ficha(r, abierto)}</div>
            ))}
          </div>
        </Modal>
      ) : null}
    </section>
  );
}
