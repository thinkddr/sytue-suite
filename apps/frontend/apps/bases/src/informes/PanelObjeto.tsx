/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El panel «Visualización» del editor: de qué tipo es el objeto, qué campo va en cada sitio,
 * su formato y sus filtros. Sin objeto elegido, los tipos crean uno nuevo y los filtros son
 * los de la página.
 */
import type { JSX } from 'preact';
import { useEffect, useState } from 'preact/hooks';
import {
  FieldGroup,
  Glifo,
  Icon,
  IconButton,
  Input,
  Select,
  Switch,
  Textarea,
  Tooltip,
  cx,
  useTablist,
} from '@sytue/ui';
import {
  BASES_VISUALS,
  type BasesDimension,
  type BasesField,
  type BasesMeasure,
  type BasesReportFilter,
  type BasesReportPage,
  type BasesTable,
  type BasesVisual,
  type BasesVisualType,
} from '@sytue/api-clients/bases';
import type { T } from '../i18n/index.js';
import { BotonAnadir, FilaDeFiltro } from '../components/FilaDeFiltro.js';
import {
  borradorDeFiltro,
  filtroDe,
  filtroDeBorrador,
  operadoresDe,
  type FiltroBorrador,
} from '../lib/vistas.js';
import { colorDe } from './Grafico.js';
import { TIPO_CAMPO } from './Lienzo.js';
import { COLORES, ROTULO_CALCULO, nombreDeMedida } from './forma.js';
import { tituloDe } from './ObjetoVisual.js';
import {
  MAX_FILTROS_INFORME,
  calculosDeMedida,
  cambiar,
  camposDe,
  esFecha,
  pozosDe,
  type Pozo,
} from './modelo.js';
import { ordenDe } from './preguntas.js';

/** El dibujo de cada tipo, en la rejilla de 24 de los iconos de la casa. */
const DIBUJO: Record<BasesVisualType, string> = {
  column: 'M4 20h16M7 20v-7M12 20V5M17 20v-11',
  bar: 'M4 4v16M4 7h7M4 12h15M4 17h11',
  line: 'M4 4v16h16M7 15l4-5 3 3 5-7',
  area: 'M4 4v16h16M4 16l5-6 4 3 6-7v14',
  pie: 'M12 3a9 9 0 1 0 9 9h-9zM15 3.5A9 9 0 0 1 20.5 9H15z',
  donut: 'M12 3a9 9 0 1 0 0 18a9 9 0 0 0 0-18zM12 8a4 4 0 1 0 0 8a4 4 0 0 0 0-8zM12 3v5',
  scatter: 'M4 4v16h16M8.5 15v.01M11 9v.01M14.5 13v.01M17.5 7v.01',
  card: 'M3 6h18v12H3zM8 10v4M12 10h3v4h-3z',
  table: 'M3 5h18v14H3zM3 10h18M3 14.5h18M9 5v14',
  matrix: 'M3 5h18v14H3zM3 10h18M9 5v14M15 10v9M9 14.5h12',
  slicer: 'M4 5h16l-6 8v6l-4-2v-4z',
  text: 'M5 6h14M12 6v13M9 19h6',
};

/** Cómo se llama cada sitio según el tipo: en unas barras tumbadas, el eje es el vertical. */
function rotuloDePozo(tipo: BasesVisualType, pozo: Pozo): Parameters<T>[0] {
  if (pozo === 'columns') return 'report.well.columns';
  if (pozo === 'values') return 'report.well.values';
  if (pozo === 'series') return tipo === 'matrix' ? 'report.well.columns' : 'report.well.legend';
  if (tipo === 'slicer') return 'report.well.field';
  if (tipo === 'matrix') return 'report.well.rows';
  if (tipo === 'scatter') return 'report.well.details';
  return tipo === 'pie' || tipo === 'donut' ? 'report.well.legend' : 'report.well.axis';
}

type Pestana = 'crear' | 'formato' | 'filtros';

export interface PanelObjetoProps {
  t: T;
  pagina: BasesReportPage;
  tablas: readonly BasesTable[];
  elegido: BasesVisual | null;
  /** Con un objeto elegido cambia su tipo; sin él, crea uno. */
  onTipo: (tipo: BasesVisualType) => void;
  /** `junta`: seguir escribiendo en el mismo sitio es un solo paso de deshacer. */
  onCambiar: (v: BasesVisual, junta?: string) => void;
  onSoltarEn: (pozo: Pozo, campo: string) => void;
  onFiltrosDePagina: (f: BasesReportPage['filters']) => void;
}

export function PanelObjeto(p: PanelObjetoProps): JSX.Element {
  const { t, elegido } = p;
  const [pestana, setPestana] = useState<Pestana>('crear');
  const tabs = useTablist<Pestana>(['crear', 'formato', 'filtros'], pestana, setPestana);
  const rotulos = {
    crear: t('report.tab.build'),
    formato: t('report.tab.format'),
    filtros: t('report.tab.filters'),
  };
  return (
    <section class="flex min-h-0 flex-1 flex-col" aria-label={t('report.visualization')}>
      {/* oxlint-disable-next-line jsx-a11y/interactive-supports-focus -- la parada de Tab es la pestaña activa, no la tira */}
      <div
        role="tablist"
        aria-label={t('report.visualization')}
        class="border-border flex shrink-0 gap-1 border-b px-2 pt-1"
        onKeyDown={tabs.onKeyDown}
      >
        {(['crear', 'formato', 'filtros'] as const).map((id) => (
          <button
            key={id}
            type="button"
            {...tabs.tab(id)}
            class={cx(
              '-mb-px border-b-2 px-2 py-2 text-sm',
              pestana === id
                ? 'border-primary text-text font-medium'
                : 'text-text-muted hover:text-text border-transparent',
            )}
          >
            {rotulos[id]}
          </button>
        ))}
      </div>
      <div {...tabs.panel} class="flex min-h-0 flex-1 flex-col gap-4 overflow-y-auto p-3">
        {pestana === 'crear' ? (
          <Crear {...p} />
        ) : pestana === 'formato' ? (
          elegido ? (
            <Formato {...p} v={elegido} />
          ) : (
            <p class="text-text-muted text-sm">{t('report.startHint')}</p>
          )
        ) : (
          <Filtros {...p} />
        )}
      </div>
    </section>
  );
}

function Crear(p: PanelObjetoProps): JSX.Element {
  const { t, elegido } = p;
  return (
    <>
      <div
        role="group"
        aria-label={t(elegido ? 'report.changeType' : 'report.addVisual')}
        class="grid grid-cols-6 gap-1"
      >
        {BASES_VISUALS.map((tipo) => (
          <Tooltip key={tipo} label={t(`report.type.${tipo}`)}>
            <button
              type="button"
              aria-label={t(`report.type.${tipo}`)}
              aria-pressed={elegido?.type === tipo}
              class={cx(
                'grid aspect-square w-full place-items-center rounded-md border',
                elegido?.type === tipo
                  ? 'bg-selected border-primary text-text'
                  : 'text-text-muted hover:bg-bg-subtle hover:text-text border-transparent',
              )}
              onClick={() => p.onTipo(tipo)}
            >
              <Glifo d={DIBUJO[tipo]} size={20} />
            </button>
          </Tooltip>
        ))}
      </div>
      {elegido ? (
        elegido.type === 'text' ? (
          <CampoDeTexto {...p} v={elegido} />
        ) : (
          pozosDe(elegido.type).map((pozo) => (
            <SitioDeCampos key={pozo} {...p} v={elegido} pozo={pozo} />
          ))
        )
      ) : (
        <p class="text-text-muted text-sm">{t('report.startHint')}</p>
      )}
    </>
  );
}

function CampoDeTexto(p: PanelObjetoProps & { v: BasesVisual }): JSX.Element {
  const { t, v } = p;
  return (
    <FieldGroup label={t('field.kind.text')} htmlFor="inf-texto">
      <Textarea
        id="inf-texto"
        rows={5}
        maxLength={4000}
        value={v.options.text ?? ''}
        onInput={(e) =>
          p.onCambiar(
            cambiar(v, { options: opciones(v, { text: e.currentTarget.value }) }),
            `texto:${v.id}`,
          )
        }
      />
    </FieldGroup>
  );
}

/** Cambia opciones de formato; lo que se queda en su valor de siempre no se guarda. */
function opciones(
  v: BasesVisual,
  cambio: { [K in keyof BasesVisual['options']]?: BasesVisual['options'][K] | undefined },
): BasesVisual['options'] {
  return Object.fromEntries(
    Object.entries({ ...v.options, ...cambio }).filter(
      ([, x]) => x !== undefined && x !== false && x !== '' && x !== 0,
    ),
  );
}

function SitioDeCampos(p: PanelObjetoProps & { v: BasesVisual; pozo: Pozo }): JSX.Element {
  const { t, v, pozo } = p;
  const campos = camposDe(p.tablas, v.table);
  const nombre = (id: string | undefined): string =>
    campos.find((c) => c.id === id)?.name ?? t('report.missingField');
  const vals = v.values ?? [];
  const cols = v.columns ?? [];
  const dim = pozo === 'category' ? v.category : pozo === 'series' ? v.series : undefined;
  const ponerDim = (d: BasesDimension | undefined): void =>
    p.onCambiar(cambiar(v, pozo === 'category' ? { category: d } : { series: d }));
  const vacio =
    pozo === 'values' ? vals.length === 0 : pozo === 'columns' ? cols.length === 0 : !dim;
  const rotulo = t(rotuloDePozo(v.type, pozo));
  const [encima, setEncima] = useState(false);
  return (
    <div
      class="flex flex-col gap-1"
      onDragOver={(e) => {
        if (!e.dataTransfer?.types.includes(TIPO_CAMPO)) return;
        e.preventDefault();
        setEncima(true);
      }}
      onDragLeave={() => setEncima(false)}
      onDrop={(e) => {
        const id = e.dataTransfer?.getData(TIPO_CAMPO);
        setEncima(false);
        if (!id) return;
        e.preventDefault();
        p.onSoltarEn(pozo, id);
      }}
    >
      <h3 class="text-text text-xs font-semibold">
        {v.type === 'scatter' && pozo === 'values' ? 'X, Y' : rotulo}
      </h3>
      <ul
        aria-label={rotulo}
        class={cx(
          'flex min-h-9 flex-col gap-1 rounded-md border border-dashed p-1',
          encima ? 'border-primary bg-selected' : 'border-border',
        )}
      >
        {vacio ? <li class="text-text-muted px-1 py-1 text-xs">{t('report.well.empty')}</li> : null}
        {dim ? (
          <Ficha
            t={t}
            nombre={nombre(dim.field)}
            onQuitar={() => ponerDim(undefined)}
            extra={
              campos.some((c) => c.id === dim.field && esFecha(c)) ? (
                <Select
                  aria-label={`${t('report.group')}: ${nombre(dim.field)}`}
                  value={dim.bucket ?? ''}
                  onChange={(e) => {
                    const b = e.currentTarget.value as NonNullable<BasesDimension['bucket']> | '';
                    ponerDim(b ? { field: dim.field, bucket: b } : { field: dim.field });
                  }}
                >
                  <option value="">{t('report.bucket.day')}</option>
                  <option value="month">{t('report.bucket.month')}</option>
                  <option value="quarter">{t('report.bucket.quarter')}</option>
                  <option value="year">{t('report.bucket.year')}</option>
                </Select>
              ) : null
            }
          />
        ) : null}
        {pozo === 'values'
          ? vals.map((m, i) => {
              const poner = (xs: BasesMeasure[]): void => p.onCambiar(cambiar(v, { values: xs }));
              return (
                <Ficha
                  key={i}
                  t={t}
                  nombre={m.field ? nombre(m.field) : t('chart.count')}
                  onQuitar={() => poner(vals.filter((_, j) => j !== i))}
                  onSubir={i > 0 ? () => poner(intercambiar(vals, i, i - 1)) : undefined}
                  onBajar={
                    i < vals.length - 1 ? () => poner(intercambiar(vals, i, i + 1)) : undefined
                  }
                  extra={
                    m.field ? (
                      <Select
                        aria-label={t('summary.calcOf', { name: nombre(m.field) })}
                        value={m.agg}
                        onChange={(e) => {
                          const agg = e.currentTarget.value as BasesMeasure['agg'];
                          poner(vals.map((x, j) => (j === i ? { ...x, agg } : x)));
                        }}
                      >
                        {calculosDeMedida(campos.find((c) => c.id === m.field)).map((a) => (
                          <option key={a} value={a}>
                            {t(
                              a === 'count' &&
                                campos.find((c) => c.id === m.field)?.kind === 'checkbox'
                                ? 'view.checked'
                                : ROTULO_CALCULO[a],
                            )}
                          </option>
                        ))}
                      </Select>
                    ) : null
                  }
                />
              );
            })
          : null}
        {pozo === 'columns'
          ? cols.map((id, i) => {
              const poner = (xs: string[]): void => p.onCambiar(cambiar(v, { columns: xs }));
              return (
                <Ficha
                  key={id}
                  t={t}
                  nombre={nombre(id)}
                  onQuitar={() => poner(cols.filter((x) => x !== id))}
                  onSubir={i > 0 ? () => poner(intercambiar(cols, i, i - 1)) : undefined}
                  onBajar={
                    i < cols.length - 1 ? () => poner(intercambiar(cols, i, i + 1)) : undefined
                  }
                />
              );
            })
          : null}
      </ul>
    </div>
  );
}

function intercambiar<X>(xs: readonly X[], i: number, j: number): X[] {
  const out = [...xs];
  [out[i], out[j]] = [out[j]!, out[i]!];
  return out;
}

function Ficha(p: {
  t: T;
  nombre: string;
  extra?: JSX.Element | null;
  onQuitar: () => void;
  onSubir?: (() => void) | undefined;
  onBajar?: (() => void) | undefined;
}): JSX.Element {
  const { t, nombre } = p;
  return (
    <li class="bg-surface border-border flex flex-col gap-1 rounded-sm border px-2 py-1">
      <span class="flex min-w-0 items-center gap-1">
        <span class="text-text min-w-0 flex-1 truncate text-sm" title={nombre}>
          {nombre}
        </span>
        {p.onSubir ? (
          <IconButton size="sm" label={t('view.moveUp', { name: nombre })} onClick={p.onSubir}>
            <Icon name="chevronUp" size={14} />
          </IconButton>
        ) : null}
        {p.onBajar ? (
          <IconButton size="sm" label={t('view.moveDown', { name: nombre })} onClick={p.onBajar}>
            <Icon name="chevronDown" size={14} />
          </IconButton>
        ) : null}
        <IconButton
          size="sm"
          label={t('report.removeField', { name: nombre })}
          onClick={p.onQuitar}
        >
          <Icon name="close" size={14} />
        </IconButton>
      </span>
      {p.extra}
    </li>
  );
}

// --- Formato ---

const CARTESIANOS: readonly BasesVisualType[] = ['column', 'bar', 'line', 'area'];
const CON_LEYENDA: readonly BasesVisualType[] = [...CARTESIANOS, 'pie', 'donut', 'scatter'];

function Formato(p: PanelObjetoProps & { v: BasesVisual }): JSX.Element {
  const { t, v } = p;
  const campos = camposDe(p.tablas, v.table);
  const o = v.options;
  const opcion = (c: Parameters<typeof opciones>[1]): void =>
    p.onCambiar(cambiar(v, { options: opciones(v, c) }));
  const varias = v.series !== undefined || (v.values ?? []).length > 1;
  const orden = ordenDe(v, campos);
  const { title: _, ...sinTitulo } = v;
  const primera = v.values?.[0];
  const por = {
    category:
      campos.find((c) => c.id === (v.category?.field ?? v.columns?.[0]))?.name ??
      t('report.well.axis'),
    value: primera ? nombreDeMedida(primera, campos, t) : t('chart.count'),
  };
  const ordenable = v.type !== 'text' && v.type !== 'card' && v.type !== 'scatter';
  return (
    <>
      <FieldGroup label={t('report.titleField')} htmlFor="inf-titulo">
        <Input
          id="inf-titulo"
          maxLength={120}
          placeholder={tituloDe(sinTitulo, campos, t)}
          value={v.title ?? ''}
          onInput={(e) =>
            p.onCambiar(cambiar(v, { title: e.currentTarget.value || undefined }), `titulo:${v.id}`)
          }
        />
      </FieldGroup>
      {v.type === 'text' ? (
        <>
          <FieldGroup label={t('report.textSize')} htmlFor="inf-tamano">
            <Select
              id="inf-tamano"
              value={o.size ?? ''}
              onChange={(e) =>
                opcion({ size: (e.currentTarget.value || undefined) as typeof o.size })
              }
            >
              <option value="">{t('report.textSize.normal')}</option>
              <option value="large">{t('report.textSize.large')}</option>
              <option value="title">{t('report.titleField')}</option>
            </Select>
          </FieldGroup>
          <FieldGroup label={t('report.align')} htmlFor="inf-alinear">
            <Select
              id="inf-alinear"
              value={o.align ?? ''}
              onChange={(e) =>
                opcion({ align: (e.currentTarget.value || undefined) as typeof o.align })
              }
            >
              <option value="">{t('report.align.start')}</option>
              <option value="center">{t('report.align.center')}</option>
              <option value="end">{t('report.align.end')}</option>
            </Select>
          </FieldGroup>
        </>
      ) : null}
      {(v.type === 'column' || v.type === 'bar' || v.type === 'area') && varias ? (
        <FieldGroup label={t('report.stack')} htmlFor="inf-apilar">
          <Select
            id="inf-apilar"
            value={o.stack ?? (v.type === 'area' ? 'stacked' : '')}
            onChange={(e) =>
              opcion({ stack: (e.currentTarget.value || undefined) as typeof o.stack })
            }
          >
            {v.type === 'area' ? null : <option value="">{t('report.stack.none')}</option>}
            <option value="stacked">{t('report.stack.stacked')}</option>
            <option value="percent">{`${t('report.stack.stacked')} (100 %)`}</option>
          </Select>
        </FieldGroup>
      ) : null}
      {ordenable ? (
        <FieldGroup label={t('grid.sortBy')} htmlFor="inf-orden">
          <Select
            id="inf-orden"
            value={v.type === 'table' && !v.sort ? '' : `${orden.by}:${orden.dir}`}
            onChange={(e) => {
              const [by, dir] = e.currentTarget.value.split(':');
              p.onCambiar(
                cambiar(v, {
                  sort: by && dir ? ({ by, dir } as BasesVisual['sort'] & object) : undefined,
                }),
              );
            }}
          >
            {v.type === 'table' ? <option value="">{t('view.none')}</option> : null}
            {(v.type === 'table' || v.type === 'slicer'
              ? (['category'] as const)
              : (['category', 'value'] as const)
            ).flatMap((by) =>
              (['asc', 'desc'] as const).map((dir) => (
                <option key={`${by}:${dir}`} value={`${by}:${dir}`}>
                  {`${por[by]}: ${t(dir === 'asc' ? 'view.asc' : 'view.desc')}`}
                </option>
              )),
            )}
          </Select>
        </FieldGroup>
      ) : null}
      {ordenable && v.type !== 'slicer' ? (
        <FieldGroup label={t('report.limit')} htmlFor="inf-tope">
          <Input
            id="inf-tope"
            type="number"
            inputMode="numeric"
            min={1}
            max={500}
            value={v.limit ?? ''}
            onInput={(e) => {
              const n = Math.trunc(Number(e.currentTarget.value));
              p.onCambiar(
                cambiar(v, { limit: n >= 1 ? Math.min(n, 500) : undefined }),
                `tope:${v.id}`,
              );
            }}
          />
        </FieldGroup>
      ) : null}
      {CON_LEYENDA.includes(v.type) && v.type !== 'scatter' ? (
        <Switch
          label={t('report.labels')}
          checked={o.labels ?? false}
          onChange={(e) => opcion({ labels: e.currentTarget.checked })}
        />
      ) : null}
      {CON_LEYENDA.includes(v.type) && (varias || v.type === 'pie' || v.type === 'donut') ? (
        <Switch
          label={t('report.well.legend')}
          checked={!o.no_legend}
          onChange={(e) => opcion({ no_legend: !e.currentTarget.checked })}
        />
      ) : null}
      {/* Con varias series el color dice cuál es cuál y lo reparte el informe. */}
      {(CARTESIANOS.includes(v.type) || v.type === 'scatter') &&
      v.series === undefined &&
      (v.type === 'scatter' || !varias) ? (
        <fieldset class="informe">
          <legend class="text-text mb-1 text-sm font-medium">{t('report.color')}</legend>
          <div class="flex flex-wrap gap-1.5">
            {Array.from({ length: COLORES }, (_, i) => i + 1).map((n) => (
              <button
                key={n}
                type="button"
                aria-label={`${t('report.color')} ${n}`}
                aria-pressed={(o.color ?? 1) === n}
                class={cx(
                  'size-7 rounded-full border-2',
                  (o.color ?? 1) === n ? 'border-text' : 'border-transparent',
                )}
                style={{
                  background: colorDe(n),
                  boxShadow: 'inset 0 0 0 2px var(--color-surface)',
                }}
                onClick={() => opcion({ color: n === 1 ? undefined : n })}
              />
            ))}
          </div>
        </fieldset>
      ) : null}
    </>
  );
}

// --- Filtros ---

function Filtros(p: PanelObjetoProps): JSX.Element {
  const { t, elegido: v, pagina, tablas } = p;
  const deLaPagina = pagina.filters ?? [];
  const [tabla, setTabla] = useState(tablas[0]?.id ?? '');
  return (
    <>
      {v && v.type !== 'text' && v.table ? (
        <ListaDeFiltros
          key={`${v.id}:${v.table}`}
          t={t}
          titulo={`${t('report.tab.filters')}: ${tituloDe(v, camposDe(tablas, v.table), t) || t(`report.type.${v.type}`)}`}
          campos={camposDe(tablas, v.table)}
          filtros={v.filters ?? []}
          onCambiar={(f) => p.onCambiar(cambiar(v, { filters: f }), `filtros:${v.id}`)}
        />
      ) : null}
      <div class="flex flex-col gap-2">
        {tablas.length > 1 ? (
          <FieldGroup label={t('report.type.table')} htmlFor="inf-tabla">
            <Select id="inf-tabla" value={tabla} onChange={(e) => setTabla(e.currentTarget.value)}>
              {tablas.map((x) => (
                <option key={x.id} value={x.id}>
                  {x.name}
                </option>
              ))}
            </Select>
          </FieldGroup>
        ) : null}
        <ListaDeFiltros
          key={`${pagina.id}:${tabla}`}
          t={t}
          titulo={`${t('report.tab.filters')}: ${pagina.name}`}
          campos={camposDe(tablas, tabla)}
          filtros={deLaPagina.filter((f) => f.table === tabla)}
          onCambiar={(f) =>
            p.onFiltrosDePagina([
              ...deLaPagina.filter((x) => x.table !== tabla),
              ...f.map((x) => ({ ...x, table: tabla })),
            ])
          }
        />
      </div>
    </>
  );
}

/**
 * Los filtros de un objeto o de una página. Lo que se está escribiendo vive aquí hasta que
 * vale: «mayor que» sin número todavía no es un filtro, y guardarlo vaciaría el gráfico.
 */
function ListaDeFiltros(p: {
  t: T;
  titulo: string;
  campos: readonly BasesField[];
  filtros: readonly BasesReportFilter[];
  onCambiar: (f: BasesReportFilter[]) => void;
}): JSX.Element {
  const { t } = p;
  const filtrables = p.campos.filter((c) => operadoresDe(c).length > 0);
  const [borrador, setBorrador] = useState<FiltroBorrador[]>(() => p.filtros.map(borradorDeFiltro));
  const validos = (xs: readonly FiltroBorrador[]): BasesReportFilter[] =>
    xs.flatMap((x) => {
      const c = p.campos.find((y) => y.id === x.campo);
      return (c && filtroDeBorrador(x, c)) || [];
    });
  // Deshacer cambia los filtros por fuera: si ya no son los escritos, se vuelven a leer.
  const guardados = JSON.stringify(p.filtros.map(({ field, op, value }) => ({ field, op, value })));
  const escritos = JSON.stringify(
    validos(borrador).map(({ field, op, value }) => ({ field, op, value })),
  );
  useEffect(() => {
    if (guardados !== escritos) setBorrador(p.filtros.map(borradorDeFiltro));
    // oxlint-disable-next-line react/exhaustive-deps -- solo cuando cambian por fuera; lo escrito a medias no cuenta
  }, [guardados]);
  const poner = (xs: FiltroBorrador[]): void => {
    setBorrador(xs);
    const v = validos(xs);
    if (JSON.stringify(v.map(({ field, op, value }) => ({ field, op, value }))) !== guardados)
      p.onCambiar(v);
  };
  return (
    <fieldset class="flex flex-col gap-2">
      <legend class="text-text mb-1 text-sm font-semibold">{p.titulo}</legend>
      {borrador.length > 1 ? <p class="text-text-muted text-xs">{t('view.filterAll')}</p> : null}
      {borrador.map((f, i) => (
        <FilaDeFiltro
          key={i}
          t={t}
          n={i + 1}
          campos={filtrables}
          filtro={f}
          onCambiar={(x) => poner(borrador.map((y, j) => (j === i ? x : y)))}
          onQuitar={() => poner(borrador.filter((_, j) => j !== i))}
        />
      ))}
      {borrador.length < MAX_FILTROS_INFORME && filtrables.length > 0 ? (
        <BotonAnadir
          texto={t('view.addFilter')}
          onClick={() => poner([...borrador, filtroDe(filtrables[0]!)])}
        />
      ) : null}
    </fieldset>
  );
}
