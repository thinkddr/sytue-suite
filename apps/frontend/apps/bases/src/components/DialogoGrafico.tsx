/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El gráfico de lo que se está viendo: una barra por opción de un campo de selección, con
 * cuántos registros tiene o cuánto suman. Es una lista de verdad (nombre, barra, cifra),
 * así que la lee entera un lector de pantalla y no hace falta una tabla aparte. Un solo
 * tono: lo que se compara es la longitud, y el nombre va al lado.
 */
import type { JSX } from 'preact';
import { useEffect, useState } from 'preact/hooks';
import { Analisis } from './Analisis.js';
import { Button, EmptyState, FieldGroup, Modal, Select, Skeleton } from '@sytue/ui';
import type { BasesField, BasesReading, BasesRecord } from '@sytue/api-clients/bases';
import type { T } from '../i18n/index.js';
import { cliente, mensajeDeError } from '../lib/api.js';
import {
  barrasDe,
  camposRepartibles,
  camposSumables,
  todosLosRegistros,
  TOPE_GRAFICO,
} from '../lib/grafico.js';
import { cifra } from '../lib/resumen.js';
import { SIN_VALOR } from '../lib/vistas.js';

export function DialogoGrafico(p: {
  t: T;
  tabla: string;
  analisis?: boolean;
  locale?: string;
  campos: BasesField[];
  /** Lo que se está viendo: la vista, la búsqueda y el orden del momento. */
  lectura: BasesReading;
  /** El campo por el que ya se agrupa la vista: es el primero que se enseña. */
  reparto?: string | undefined;
  onCerrar: () => void;
}): JSX.Element {
  const { t, tabla } = p;
  const repartibles = camposRepartibles(p.campos);
  const sumables = camposSumables(p.campos);
  const [reparto, setReparto] = useState(
    repartibles.find((c) => c.id === p.reparto) ?? repartibles[0],
  );
  const [suma, setSuma] = useState<BasesField | null>(null);
  const [datos, setDatos] = useState<{ registros: BasesRecord[]; parcial: boolean } | null>(null);
  const [cargando, cargar] = useState(true);
  const [version, actualizar] = useState(0);
  const [error, setError] = useState('');
  // La lectura llega como objeto nuevo en cada pintada; el diálogo cuenta la de al abrirse.
  const [lectura] = useState(p.lectura);

  useEffect(() => {
    let vivo = true;
    cargar(true);
    setError('');
    todosLosRegistros(cliente(), tabla, lectura, TOPE_GRAFICO, () => !vivo)
      .then((d) => {
        if (vivo) setDatos(d);
      })
      .catch((e: unknown) => {
        if (vivo) setError(mensajeDeError(e, t));
      })
      .finally(() => {
        if (vivo) cargar(false);
      });
    return () => {
      vivo = false;
    };
  }, [tabla, lectura, t, version]);

  const barras = !p.analisis && reparto && datos ? barrasDe(reparto, suma, datos.registros) : [];
  // Con sumas negativas la barra mide su tamaño y la cifra lleva el signo.
  const mayor = Math.max(...barras.map((b) => Math.abs(b.n)), 0);

  return (
    <Modal
      open
      onClose={p.onCerrar}
      title={t(p.analisis ? 'chart.analysis' : 'chart.title')}
      size="lg"
    >
      <div class="flex flex-col gap-4">
        {p.analisis ? null : (
          <div class="grid gap-3 sm:grid-cols-2">
            <FieldGroup label={t('view.groupBy')} htmlFor="grafico-reparto">
              <Select
                id="grafico-reparto"
                value={reparto?.id ?? ''}
                onChange={(e) =>
                  setReparto(repartibles.find((c) => c.id === e.currentTarget.value))
                }
              >
                {repartibles.map((c) => (
                  <option key={c.id} value={c.id}>
                    {c.name}
                  </option>
                ))}
              </Select>
            </FieldGroup>
            <FieldGroup label={t('chart.measure')} htmlFor="grafico-medida">
              <Select
                id="grafico-medida"
                value={suma?.id ?? ''}
                onChange={(e) =>
                  setSuma(sumables.find((c) => c.id === e.currentTarget.value) ?? null)
                }
              >
                <option value="">{t('chart.count')}</option>
                {sumables.map((c) => (
                  <option key={c.id} value={c.id}>
                    {t('chart.sumOf', { name: c.name })}
                  </option>
                ))}
              </Select>
            </FieldGroup>
          </div>
        )}
        {error || datos ? (
          <div class="flex items-center justify-between gap-2">
            <p role="status" class="text-text-muted text-xs">
              {datos
                ? t(datos.parcial ? 'chart.partial' : 'summary.count', {
                    n: datos.registros.length,
                  })
                : ''}
            </p>
            <Button
              size="sm"
              variant="ghost"
              loading={cargando}
              onClick={() => {
                actualizar((v) => v + 1);
              }}
            >
              {t(error ? 'report.retry' : 'data.refresh')}
            </Button>
          </div>
        ) : null}
        {error ? (
          <p role="alert" class="text-danger-text text-sm">
            {error}
          </p>
        ) : null}
        {!datos ? (
          error ? null : (
            <Skeleton height="10rem" />
          )
        ) : datos.registros.length === 0 ? (
          <EmptyState compact title={t('grid.empty')} />
        ) : p.analisis ? (
          <Analisis
            t={t}
            campos={p.campos}
            registros={datos.registros}
            parcial={datos.parcial}
            locale={p.locale ?? 'en'}
          />
        ) : (
          <>
            <ul class="flex flex-col gap-2" aria-label={reparto?.name}>
              {barras.map((b) => {
                const nombre = b.valor === SIN_VALOR ? t('board.noValue') : b.valor;
                return (
                  <li
                    key={b.valor}
                    class="grid grid-cols-[minmax(0,9rem)_minmax(0,1fr)_auto] items-center gap-3 text-sm max-sm:grid-cols-[minmax(0,6rem)_minmax(0,1fr)_auto]"
                  >
                    <span class="text-text truncate" title={nombre}>
                      {nombre}
                    </span>
                    <span class="flex h-5 items-center" aria-hidden="true">
                      <span
                        class="bg-primary h-3 rounded-e-sm"
                        style={{ width: `${mayor > 0 ? (Math.abs(b.n) / mayor) * 100 : 0}%` }}
                      />
                    </span>
                    <span class="text-text text-end tabular-nums">
                      {suma ? cifra(suma, b.n) : b.n}
                    </span>
                  </li>
                );
              })}
            </ul>
            <p class="text-text-muted text-xs" role="status">
              {reparto?.kind === 'multiselect' ? ` ${t('chart.multi')}` : ''}
            </p>
          </>
        )}
      </div>
    </Modal>
  );
}
