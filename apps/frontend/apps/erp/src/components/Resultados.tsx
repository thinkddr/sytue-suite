/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Resultados y balance por grupos del plan contable, sacados del sumas y saldos: lo ganado
 * en un período (los grupos 7 y 6) y lo que se tiene y se debe al acabarlo. Es para
 * hacerse una idea, y se dice: unas cuentas anuales reclasifican, amortizan y regularizan
 * antes de sumar. El reparto está en `lib/cuentas.ts`; Fyne: `resultados.go`.
 */
import type { JSX } from 'preact';
import { useEffect, useState } from 'preact/hooks';
import { Badge, Card, cx, Icon, InlineHelp } from '@sytue/ui';
import type { T } from '../i18n/index.js';
import { api, consulta, mensajeDeError } from '../lib/api.js';
import {
  resultadosDe,
  situacionDe,
  type GrupoCuentas,
  type Resultados as DatosResultados,
  type Situacion,
} from '../lib/cuentas.js';
import { formatearDinero, formatearFecha } from './formato.js';
import { CabeceraPeriodo, Cargando, Fallo, textoVacio } from './Libro.js';
import { corteAlReves, rangoDeCorte, SIN_CORTE, type Corte } from './periodo.js';
import type { RespuestaBalance } from './tipos.js';

/** Cómo se llama cada grupo del plan. Los que no están son «Otras cuentas». */
const ROTULO_GRUPO: Record<string, Parameters<T>[0]> = {
  '1': 'results.group1',
  '2': 'results.group2',
  '3': 'results.group3',
  '4': 'results.group4',
  '5': 'results.group5',
  '6': 'results.expenses',
  '7': 'results.income',
};

/** Un grupo con sus cuentas plegadas debajo: `<details>` trae el teclado y el estado. */
function Grupo({ g, locale, t }: { g: GrupoCuentas; locale: string; t: T }): JSX.Element {
  return (
    <details class="group border-border border-b" data-grupo={g.grupo}>
      <summary class="sytue-focus-ring flex cursor-pointer items-baseline gap-2 py-2 text-sm pointer-coarse:min-h-[max(44px,2.75rem)]">
        {/* Una <summary> en flex pierde el triángulo del navegador. */}
        <Icon
          name="chevronRight"
          size={14}
          class="text-text-muted shrink-0 self-center transition-transform group-open:rotate-90 motion-reduce:transition-none"
        />
        <span class="text-text min-w-0 flex-1">
          {/^\d/.test(g.grupo) ? <span class="text-text-subtle font-mono">{g.grupo} </span> : null}
          {t(ROTULO_GRUPO[g.grupo] ?? 'results.other')}
        </span>
        <span class="text-text shrink-0 tabular-nums">{formatearDinero(g.importe, locale)}</span>
      </summary>
      <ul class="text-text-muted pb-2 pl-4 text-xs">
        {g.cuentas.map((c) => (
          <li key={c.cuenta} class="flex justify-between gap-3 py-0.5">
            <span class="font-mono">{c.cuenta}</span>
            <span class="tabular-nums">{formatearDinero(c.importe, locale)}</span>
          </li>
        ))}
      </ul>
    </details>
  );
}

function Total({
  rotulo,
  importe,
  locale,
  fuerte,
}: {
  rotulo: string;
  importe: number;
  locale: string;
  fuerte?: boolean;
}): JSX.Element {
  return (
    <p class={cx('text-text flex justify-between gap-3 py-2 text-sm', fuerte && 'font-semibold')}>
      <span>{rotulo}</span>
      <span class={cx('tabular-nums', importe < 0 && 'text-danger-text')}>
        {formatearDinero(importe, locale)}
      </span>
    </p>
  );
}

export function Resultados({ locale, t }: { locale: string; t: T }): JSX.Element {
  const [corte, setCorte] = useState<Corte>({ ...SIN_CORTE, periodo: 'anio' });
  const [datos, setDatos] = useState<{ r: DatosResultados; s: Situacion; hay: boolean } | null>(
    null,
  );
  const [error, setError] = useState('');

  useEffect(() => {
    if (corteAlReves(corte)) return;
    let vivo = true;
    setDatos(null);
    setError('');
    const { desde, hasta } = rangoDeCorte(corte);
    Promise.all([
      api<RespuestaBalance>(`balance${consulta({ desde, hasta })}`),
      // La situación es DESDE EL PRINCIPIO: lo que se tiene no empieza en enero.
      api<RespuestaBalance>(`balance${consulta({ hasta })}`),
    ])
      .then(([periodo, acumulado]) => {
        if (!vivo) return;
        setDatos({
          r: resultadosDe(periodo.cuentas ?? []),
          s: situacionDe(acumulado.cuentas ?? []),
          hay: (acumulado.cuentas ?? []).length > 0,
        });
      })
      .catch((err: unknown) => {
        if (vivo) setError(mensajeDeError(err, t));
      });
    return () => {
      vivo = false;
    };
  }, [t, corte]);

  const { hasta } = rangoDeCorte(corte);
  return (
    <div class="mx-auto max-w-5xl px-6 py-6">
      <CabeceraPeriodo titulo={t('nav.results')} corte={corte} onCorte={setCorte} t={t} />
      <div class="mb-5">
        <InlineHelp>{t('results.notice')}</InlineHelp>
      </div>
      {error ? (
        <Fallo texto={error} />
      ) : !datos ? (
        <Cargando />
      ) : !datos.hay ? (
        <p class="text-text-muted py-16 text-center text-sm">{textoVacio(corte, t)}</p>
      ) : (
        <div class="space-y-4">
          {datos.r.regularizado ? (
            <InlineHelp tone="warning">{t('results.closedNotice')}</InlineHelp>
          ) : null}
          <Card class="p-4" data-resultados={datos.r.resultado}>
            <h2 class="text-text mb-2 text-sm font-semibold">{t('results.ofPeriod')}</h2>
            {[datos.r.ingresos, datos.r.gastos].map((g) =>
              g ? <Grupo key={g.grupo} g={g} locale={locale} t={t} /> : null,
            )}
            <Total
              rotulo={t('results.result')}
              importe={datos.r.resultado}
              locale={locale}
              fuerte
            />
          </Card>
          <Card class="p-4" data-situacion={datos.s.total_activo}>
            <h2 class="text-text mb-2 flex flex-wrap items-center gap-2 text-sm font-semibold">
              {hasta
                ? t('results.situationAt', { date: formatearFecha(hasta, locale) })
                : t('results.situation')}
              {datos.s.total_activo === datos.s.total_pasivo ? null : (
                <Badge tone="danger">{t('balance.doesNotSquare')}</Badge>
              )}
            </h2>
            <div class="grid gap-x-8 gap-y-4 md:grid-cols-2">
              <section aria-label={t('results.assets')}>
                <h3 class="sytue-overline text-text-muted">{t('results.assets')}</h3>
                {datos.s.activo.map((g) => (
                  <Grupo key={g.grupo} g={g} locale={locale} t={t} />
                ))}
                <Total
                  rotulo={t('balance.total')}
                  importe={datos.s.total_activo}
                  locale={locale}
                  fuerte
                />
              </section>
              <section aria-label={t('results.liabilities')}>
                <h3 class="sytue-overline text-text-muted">{t('results.liabilities')}</h3>
                {datos.s.pasivo.map((g) => (
                  <Grupo key={g.grupo} g={g} locale={locale} t={t} />
                ))}
                {/* Lo ganado y aún sin repartir es de los socios: sin él no cuadraría. */}
                <div class="border-border border-b">
                  <Total
                    rotulo={t('results.accumulated')}
                    importe={datos.s.resultado}
                    locale={locale}
                  />
                </div>
                <Total
                  rotulo={t('balance.total')}
                  importe={datos.s.total_pasivo}
                  locale={locale}
                  fuerte
                />
              </section>
            </div>
          </Card>
        </div>
      )}
    </div>
  );
}
