// SPDX-License-Identifier: Apache-2.0
import type { JSX } from 'preact';
import { useMemo, useState } from 'preact/hooks';
import { Button, FieldGroup, Input, Select, copiarAlPortapapeles } from '@sytue/ui';
import { descargarTexto } from '@sytue/ui/browser/descargar';
import { aCsv } from '@sytue/config/csv';
import type { BasesField, BasesRecord } from '@sytue/api-clients/bases';
import type { T } from '../i18n/index.js';
import { efectivo } from '../lib/formulas.js';
import {
  opciones,
  agruparAnalisis,
  presentar,
  tramos,
  type Plan,
  type Medida,
} from '../lib/analisis.js';

export function Analisis({
  campos,
  registros,
  t,
  locale,
  parcial,
}: {
  campos: BasesField[];
  registros: BasesRecord[];
  t: T;
  locale: string;
  parcial: boolean;
}): JSX.Element {
  const opt = opciones(t);
  const numeros = campos.filter((c) => efectivo(c).kind === 'number');
  const inicial: Plan = {
    x: numeros[0] ?? campos[0]!,
    y: numeros[1] ?? numeros[0],
    grupo: campos.find((c) => c.kind === 'select'),
    tramo: 'exact',
    medida: numeros.length ? 'sum' : 'count',
    orden: 'original',
    modo: 'raw',
    filtro: 'all',
    meta: 0,
    paso: 10,
    percentil: 90,
    busca: '',
    limite: 0,
  };
  const [p, poner] = useState(inicial);
  const [desde, paginar] = useState(0);
  const [mensaje, avisar] = useState('');
  const [tabla, alternar] = useState(false);
  const cambiar = (partes: Partial<Plan>) => {
    poner({ ...p, ...partes });
    paginar(0);
    avisar('');
  };
  const medidas: Partial<Record<Medida, string>> =
    efectivo(p.x).kind === 'number' ? { ...opt.comun, ...opt.numeros, ...opt.pares } : opt.comun;
  const doble = p.medida in opt.pares;
  const grupos = useMemo(
    () => agruparAnalisis(registros, p, t),
    // oxlint-disable-next-line react/exhaustive-deps -- la presentación no cambia las agrupaciones
    [registros, p.grupo, p.tramo, p.x, p.y, p.medida, p.paso, p.percentil, p.meta, t],
  );
  const filas = useMemo(() => presentar(grupos, p), [grupos, p]);
  const salir = (grupo: string) => t('record.search', { name: grupo });
  const campo = (
    id: string,
    label: string,
    valor: string,
    items: Record<string, string>,
    fn: (s: string) => void,
  ) => (
    <FieldGroup htmlFor={id} label={label}>
      <Select id={id} value={valor} onChange={(e) => fn(e.currentTarget.value)}>
        {Object.entries(items).map(([v, s]) => (
          <option key={v} value={v}>
            {s}
          </option>
        ))}
      </Select>
    </FieldGroup>
  );
  const lista = (cs: BasesField[]) => Object.fromEntries(cs.map((c) => [c.id, c.name]));
  const numero = (k: 'meta' | 'paso' | 'percentil', label: string, min: number, max: number) => (
    <FieldGroup label={label} htmlFor={k}>
      <Input
        type="number"
        id={k}
        min={min}
        max={max}
        step={k === 'meta' ? 'any' : 1}
        value={String(p[k])}
        onChange={(e) => {
          const x = e.currentTarget.valueAsNumber;
          if (Number.isFinite(x) && e.currentTarget.validity.valid) cambiar({ [k]: x });
          else e.currentTarget.value = String(p[k]);
        }}
      />
    </FieldGroup>
  );
  const tr = tramos(p.grupo);
  const meta =
    p.medida === 'rate' ||
    p.medida === 'above' ||
    p.medida === 'below' ||
    ['gt', 'lt', 'eq'].includes(p.filtro) ||
    ['target', 'attain'].includes(p.modo);
  const medida =
    (medidas[p.medida] ?? p.medida) +
    ' · ' +
    p.x.name +
    (doble ? ' / ' + (p.y?.name ?? '') : '') +
    (p.medida === 'percentile' ? ' · P' + p.percentil : '');
  const cabecera = [
    p.grupo?.name ?? t('report.total'),
    t('chart.count'),
    medida,
    p.modo === 'raw' ? t('field.formulaResult') : opt.modo[p.modo],
  ];
  const csv = () =>
    aCsv([cabecera, ...filas.map((g) => [g.nombre, g.n, g.valor ?? '', g.resultado ?? ''])]);
  const nombre = 'analysis' + (parcial ? '-' + registros.length : '');
  const maximo = filas.reduce((s, f) => Math.max(s, Math.abs(f.resultado ?? 0)), 0);
  const nf = new Intl.NumberFormat(locale, { maximumFractionDigits: 4 });
  const fmt = (n: number | null) => (n === null ? '—' : nf.format(n));
  const inicio = desde < filas.length ? desde : 0;
  const vista = filas.slice(inicio, inicio + 25);
  return (
    <div class="grid min-w-0 gap-4">
      <div class="grid gap-3 sm:grid-cols-2">
        {campo(
          'group',
          t('view.groupBy'),
          p.grupo?.id ?? '',
          { '': t('report.total'), ...lista(campos) },
          (s) => cambiar({ grupo: campos.find((c) => c.id === s), tramo: 'exact' }),
        )}
        {tr.length > 1
          ? campo(
              'bucket',
              t('report.group'),
              p.tramo,
              Object.fromEntries(tr.map((k) => [k, opt.grupo[k]])),
              (s) => cambiar({ tramo: s as Plan['tramo'] }),
            )
          : null}
        {p.tramo === 'bins' || p.tramo === 'prefix'
          ? numero('paso', opt.grupo[p.tramo], 1, 1000000000)
          : null}
        {campo('measureX', 'X · ' + t('report.well.field'), p.x.id, lista(campos), (s) => {
          const x = campos.find((c) => c.id === s)!;
          cambiar({
            x,
            medida: efectivo(x).kind === 'number' || p.medida in opt.comun ? p.medida : 'filled',
          });
        })}
        {campo('stat', t('chart.measure'), p.medida, medidas, (s) =>
          cambiar({ medida: s as Medida }),
        )}
        {doble
          ? campo('measureY', 'Y · ' + t('report.well.field'), p.y?.id ?? '', lista(numeros), (s) =>
              cambiar({ y: numeros.find((c) => c.id === s) }),
            )
          : null}
        {p.medida === 'percentile' ? numero('percentil', 'P (0–100)', 0, 100) : null}
        {campo('sort', t('view.sort'), p.orden, opt.orden, (s) =>
          cambiar({ orden: s as Plan['orden'] }),
        )}
        {campo('transform', t('field.formulaResult'), p.modo, opt.modo, (s) =>
          cambiar({ modo: s as Plan['modo'] }),
        )}
        {campo('filter', t('view.filter'), p.filtro, opt.filtro, (s) =>
          cambiar({ filtro: s as Plan['filtro'] }),
        )}
        {meta ? numero('meta', t('chart.target'), -1e15, 1e15) : null}
        {campo(
          'limit',
          t('report.limit'),
          String(p.limite),
          { '0': t('view.all'), '5': '5', '10': '10', '25': '25', '50': '50', '100': '100' },
          (s) => cambiar({ limite: Number(s) }),
        )}
      </div>
      <Input
        type="search"
        aria-label={salir(cabecera[0]!)}
        placeholder={salir(cabecera[0]!)}
        value={p.busca}
        onInput={(e) => cambiar({ busca: e.currentTarget.value })}
      />
      <div class="flex flex-wrap gap-2">
        <Button size="sm" variant="secondary" onClick={() => alternar(!tabla)}>
          {t(tabla ? 'chart.title' : 'report.asTable')}
        </Button>
        <Button
          size="sm"
          variant="ghost"
          onClick={() => {
            cambiar(inicial);
            alternar(false);
          }}
        >
          {t('report.clearSelection')}
        </Button>
        {filas.length ? (
          <>
            <Button
              size="sm"
              variant="ghost"
              onClick={() =>
                void copiarAlPortapapeles(csv()).then((ok) =>
                  avisar(t(ok ? 'formlink.copied' : 'err.generic')),
                )
              }
            >
              {t('formlink.copy')} CSV
            </Button>
            <Button
              size="sm"
              variant="ghost"
              onClick={() => descargarTexto(nombre + '.csv', csv(), 'text/csv')}
            >
              {t('export.csv')}
            </Button>
            <Button
              size="sm"
              variant="ghost"
              onClick={() =>
                descargarTexto(
                  nombre + '.json',
                  JSON.stringify(
                    {
                      columns: cabecera,
                      partial: parcial,
                      records: registros.length,
                      rows: filas.map((g) => [g.nombre, g.n, g.valor, g.resultado]),
                    },
                    null,
                    2,
                  ),
                  'application/json',
                )
              }
            >
              {t('export.json')}
            </Button>
          </>
        ) : null}
      </div>
      <p class="text-text-muted text-xs" role="status">
        {mensaje}{' '}
        {p.grupo && ['multiselect', 'link', 'attachment'].includes(p.grupo.kind)
          ? t('chart.multi')
          : ''}{' '}
        {t('report.well.rows')} · {filas.length} / {grupos.length}
      </p>
      {!filas.length ? (
        <p>{t('grid.noMatches')}</p>
      ) : tabla ? (
        <div class="overflow-x-auto">
          <table class="w-full text-sm">
            <thead>
              <tr>
                {cabecera.map((s, i) => (
                  <th class="p-2 text-start" key={i}>
                    {s}
                  </th>
                ))}
              </tr>
            </thead>
            <tbody>
              {vista.map((g, i) => (
                <tr class="border-border border-t" key={i}>
                  {[g.nombre, g.n, fmt(g.valor), fmt(g.resultado)].map((s, j) => (
                    <td key={j} class="p-2 tabular-nums">
                      {s}
                    </td>
                  ))}
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      ) : (
        <ol class="grid gap-3 text-sm" start={inicio + 1} aria-label={medida}>
          {vista.map((g, i) => (
            <li class="grid min-w-0 gap-1" key={i}>
              <div class="flex items-start justify-between gap-2">
                <span class="min-w-0 wrap-anywhere">
                  {g.nombre} <small class="text-text-muted">· {g.n}</small>
                </span>
                <strong class="tabular-nums" title={String(g.resultado ?? '—')}>
                  {p.modo !== 'raw' ? fmt(g.valor) + ' → ' : ''}
                  {fmt(g.resultado)}
                </strong>
              </div>
              <span aria-hidden="true" class="bg-bg-subtle h-2 rounded-sm">
                <span
                  class={
                    (g.resultado ?? 0) < 0
                      ? 'bg-danger block h-full rounded-sm'
                      : 'bg-primary block h-full rounded-sm'
                  }
                  style={{
                    width: (maximo ? (100 * Math.abs(g.resultado ?? 0)) / maximo : 0) + '%',
                  }}
                />
              </span>
            </li>
          ))}
        </ol>
      )}
      {filas.length > 25 ? (
        <div class="flex items-center justify-between">
          <Button size="sm" disabled={!inicio} onClick={() => paginar(inicio - 25)}>
            {t('chart.prev')}
          </Button>
          {inicio + 1}–{inicio + vista.length} / {filas.length}
          <Button
            size="sm"
            disabled={inicio + 25 >= filas.length}
            onClick={() => paginar(inicio + 25)}
          >
            {t('chart.next')}
          </Button>
        </div>
      ) : null}
    </div>
  );
}
