/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo de dentro de un objeto de un informe: el gráfico, la tarjeta, la tabla, la matriz, el
 * segmentador o el texto, con sus estados. Mientras llegan datos nuevos se queda lo que
 * había, atenuado: un informe que parpadea a cada filtro no se puede leer.
 */
import type { ComponentChildren, JSX } from 'preact';
import { useMemo, useRef, useState } from 'preact/hooks';
import { Checkbox, EmptyState, Input, Spinner, cx } from '@sytue/ui';
import { contiene } from '@sytue/i18n';
import type {
  BasesField,
  BasesQueryResult,
  BasesVisual,
  BasesVisualType,
} from '@sytue/api-clients/bases';
import type { T } from '../i18n/index.js';
import { efectivo } from '../lib/formulas.js';
import { textoVisible } from '../lib/valores.js';
import {
  darForma,
  escribir,
  escribirCorto,
  nombreDeClave,
  nombreDeMedida,
  nubeDe,
  sumable,
  type Forma,
  type Reparto,
} from './forma.js';
import { Dispersion, Grafico } from './Grafico.js';
import { completo } from './modelo.js';
import { medidasDe, type Seleccion } from './preguntas.js';

/** Con más valores que estos, un segmentador lleva buscador. */
const VALORES_SIN_BUSCADOR = 10;

export interface ObjetoVisualProps {
  visual: BasesVisual;
  campos: readonly BasesField[];
  respuesta: BasesQueryResult | undefined;
  /** Se están pidiendo datos nuevos. */
  cargando: boolean;
  /** No se han podido pedir. */
  fallo: string;
  t: T;
  idioma: string;
  seleccion?: Seleccion | undefined;
  /** Ausente mientras se edita: ahí pulsar es elegir el objeto, no filtrar. */
  onElegir?: ((clave: string | null, sumar: boolean) => void) | undefined;
  /** Enseñar los datos en una tabla en vez del dibujo. */
  comoTabla?: boolean;
}

/** El título de un objeto: el suyo o uno que dice lo que hay. */
export function tituloDe(v: BasesVisual, campos: readonly BasesField[], t: T): string {
  if (v.title) return v.title;
  if (v.type === 'text') return '';
  const nombre = (id: string | undefined): string => campos.find((c) => c.id === id)?.name ?? '';
  const cat = nombre(v.category?.field);
  if (v.type === 'slicer') return cat;
  if (v.type === 'table') return (v.columns ?? []).map(nombre).filter(Boolean).join(', ');
  const medidas = medidasDe(v).map((m) => nombreDeMedida(m, campos, t));
  if (v.type === 'card') return medidas.length === 1 ? medidas[0]! : '';
  if (medidas.length === 0) return cat;
  const ser = nombre(v.series?.field);
  const que = medidas.join(', ');
  // Con un punto y no con «por»: el nombre de un campo no se declina en ningún idioma.
  return cat ? [que, cat, ser].filter(Boolean).join(' · ') : '';
}

export function ObjetoVisual(p: ObjetoVisualProps): JSX.Element {
  const { visual: v, campos, respuesta: r, t, idioma } = p;
  // De qué color es cada cosa en este objeto: se recuerda mientras esté en pantalla.
  const reparto = useRef<Reparto>(new Map());
  const deQue = `${v.type}:${v.series?.field ?? v.category?.field ?? ''}`;
  const deQueEra = useRef(deQue);
  if (deQueEra.current !== deQue) {
    deQueEra.current = deQue;
    reparto.current = new Map();
  }
  const conForma = r && !r.error && !['text', 'card', 'table', 'scatter'].includes(v.type);
  const forma = useMemo(
    () => (conForma ? darForma(v, r, campos, t, idioma, reparto.current) : null),
    [conForma, v, r, campos, t, idioma],
  );

  if (v.type === 'text') return <Texto v={v} t={t} />;
  if (!completo(v)) return <Aviso texto={t('report.incomplete')} />;
  if (p.fallo && !r) return <Aviso texto={p.fallo} error />;
  if (!r)
    return (
      <div class="grid h-full place-items-center">
        <Spinner label={t('report.loading')} />
      </div>
    );
  if (r.error)
    return <Aviso error texto={t(r.error === 'forbidden' ? 'err.forbidden' : 'report.badQuery')} />;

  const titulo = tituloDe(v, campos, t);
  const nada = v.type !== 'card' && r.rows.length === 0;
  return (
    <div
      class={cx('flex h-full min-h-0 flex-col', p.cargando && 'opacity-50 transition-opacity')}
      aria-busy={p.cargando}
    >
      <div class="min-h-0 flex-1">
        {nada ? (
          <Aviso texto={t('report.empty')} />
        ) : v.type === 'card' ? (
          <Tarjeta v={v} r={r} campos={campos} t={t} idioma={idioma} />
        ) : v.type === 'table' ? (
          <TablaDeRegistros v={v} r={r} campos={campos} t={t} idioma={idioma} />
        ) : v.type === 'slicer' && forma ? (
          <Segmentador
            forma={forma}
            seleccion={p.seleccion}
            onElegir={p.onElegir}
            t={t}
            titulo={titulo}
          />
        ) : v.type === 'matrix' && forma ? (
          <Matriz v={v} forma={forma} campos={campos} t={t} idioma={idioma} titulo={titulo} />
        ) : v.type === 'scatter' ? (
          p.comoTabla ? (
            <DatosDeNube v={v} r={r} campos={campos} t={t} idioma={idioma} titulo={titulo} />
          ) : (
            <Dispersion
              visual={v}
              campos={campos}
              t={t}
              idioma={idioma}
              titulo={titulo}
              nube={nubeDe(v, r, campos, t, idioma, reparto.current)}
              seleccion={p.seleccion}
              onElegir={p.onElegir}
            />
          )
        ) : forma ? (
          p.comoTabla ? (
            <Matriz v={v} forma={forma} campos={campos} t={t} idioma={idioma} titulo={titulo} />
          ) : (
            <Grafico
              visual={v}
              forma={forma}
              campos={campos}
              t={t}
              idioma={idioma}
              titulo={titulo}
              seleccion={p.seleccion}
              onElegir={p.onElegir}
            />
          )
        ) : null}
      </div>
      {p.fallo ? <Nota texto={p.fallo} /> : null}
      {forma && forma.fuera > 0 ? <Nota texto={t('report.dropped', { n: forma.fuera })} /> : null}
      {/* Con un tope puesto a propósito, que haya más no es noticia. */}
      {r.truncated && !v.limit ? (
        <Nota texto={t('report.truncated', { n: r.rows.length })} />
      ) : null}
    </div>
  );
}

const Nota = (p: { texto: string }): JSX.Element => (
  <p class="text-text-muted shrink-0 truncate pt-1 text-xs" title={p.texto}>
    {p.texto}
  </p>
);

function Aviso(p: { texto: string; error?: boolean }): JSX.Element {
  return (
    <div class="grid h-full place-items-center overflow-hidden">
      <EmptyState compact title={p.texto} {...(p.error ? { tone: 'error' as const } : {})} />
    </div>
  );
}

function Texto(p: { v: BasesVisual; t: T }): JSX.Element {
  const { text = '', size, align } = p.v.options;
  return (
    <p
      class={cx(
        'h-full overflow-auto whitespace-pre-wrap',
        size === 'title'
          ? 'text-2xl font-semibold'
          : size === 'large'
            ? 'text-lg font-medium'
            : 'text-sm',
        align === 'center' && 'text-center',
        align === 'end' && 'text-end',
        !text && 'text-text-muted',
      )}
    >
      {text || p.t('report.type.text')}
    </p>
  );
}

interface Datos {
  v: BasesVisual;
  r: BasesQueryResult;
  campos: readonly BasesField[];
  t: T;
  idioma: string;
}

function Tarjeta({ v, r, campos, t, idioma }: Datos): JSX.Element {
  const medidas = medidasDe(v);
  const fila = r.rows[0] ?? [];
  const valor = (i: number): number | null => {
    const x = fila[i];
    return typeof x === 'number' ? x : null;
  };
  if (medidas.length === 1) {
    const n = valor(0);
    return (
      <div class="inf-tarjeta grid h-full place-items-center">
        <p
          class="inf-cifra text-text max-w-full truncate font-semibold"
          title={escribir(medidas[0]!, campos, n, idioma)}
        >
          {n === null ? '—' : escribirCorto(medidas[0], campos, n, idioma)}
        </p>
      </div>
    );
  }
  return (
    <dl class="flex h-full flex-wrap content-center items-center justify-around gap-x-6 gap-y-2 overflow-auto">
      {medidas.map((m, i) => {
        const n = valor(i);
        return (
          <div key={i} class="flex flex-col-reverse">
            <dt class="text-text-muted text-xs">{nombreDeMedida(m, campos, t)}</dt>
            <dd class="text-text text-xl font-semibold" title={escribir(m, campos, n, idioma)}>
              {n === null ? '—' : escribirCorto(m, campos, n, idioma)}
            </dd>
          </div>
        );
      })}
    </dl>
  );
}

/** Una tabla más grande que su hueco: con el foco dentro se recorre con las flechas. */
function Deslizable(p: { titulo: string; children: ComponentChildren }): JSX.Element {
  return (
    <div
      class="h-full overflow-auto"
      role="region"
      aria-label={p.titulo}
      // oxlint-disable-next-line jsx-a11y/no-noninteractive-tabindex -- lo que se desplaza necesita el foco para recorrerse con las flechas
      tabIndex={0}
    >
      {p.children}
    </div>
  );
}

const CELDA = 'border-border-subtle border-b px-2 py-1';
const CABECERA = 'bg-surface text-text-muted sticky top-0 px-2 py-1 font-medium whitespace-nowrap';

function TablaDeRegistros({ v, r, campos, t, idioma }: Datos): JSX.Element {
  const cols = (v.columns ?? []).flatMap((id) => campos.find((c) => c.id === id) ?? []);
  const numerica = (c: BasesField): boolean => efectivo(c).kind === 'number';
  return (
    <Deslizable titulo={tituloDe(v, campos, t)}>
      <table class="w-full border-separate border-spacing-0 text-xs">
        <thead>
          <tr>
            {cols.map((c) => (
              <th
                key={c.id}
                scope="col"
                class={cx(
                  CABECERA,
                  'border-border border-b',
                  numerica(c) ? 'text-end' : 'text-start',
                )}
              >
                {c.name}
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {r.rows.map((fila, i) => (
            <tr key={i}>
              {cols.map((c, j) => (
                <td
                  key={c.id}
                  class={cx(CELDA, 'max-w-64 truncate', numerica(c) && 'text-end tabular-nums')}
                >
                  {celda(c, fila[j], t, idioma)}
                </td>
              ))}
            </tr>
          ))}
        </tbody>
      </table>
    </Deslizable>
  );
}

/** Una celda de registros: el servicio ya manda los enlaces y las listas como texto. */
function celda(
  c: BasesField,
  x: string | number | boolean | null | undefined,
  t: T,
  idioma: string,
): string {
  if (x === null || x === undefined || x === '') return '';
  if (typeof x === 'boolean') return t(x ? 'view.checked' : 'view.unchecked');
  if (typeof x === 'number') return textoVisible(c, x, idioma);
  return efectivo(c).kind === 'date' ? nombreDeClave(c, undefined, x, undefined, t, idioma) : x;
}

/** Filas por el eje y columnas por la leyenda o las medidas; también es «ver como tabla». */
function Matriz(p: {
  v: BasesVisual;
  forma: Forma;
  campos: readonly BasesField[];
  t: T;
  idioma: string;
  titulo: string;
}): JSX.Element {
  const { v, forma, campos, t, idioma } = p;
  // En un gráfico circular cada categoría es su propia serie: su tabla es de una columna.
  const circular = v.type === 'pie' || v.type === 'donut';
  const medida = forma.series[0]?.medida;
  const columnas = circular
    ? medida
      ? [
          {
            id: 'v',
            nombre: nombreDeMedida(medida, campos, t),
            medida,
            valores: forma.series.map((s, i) => s.valores[i] ?? null),
          },
        ]
      : []
    : forma.series;
  const totalizar = columnas.length > 0 && columnas.every((s) => sumable(s.medida));
  // Sumar a lo ancho solo tiene sentido si todas las columnas miden lo mismo.
  const porFila = totalizar && v.series !== undefined && columnas.length > 1;
  const suma = (xs: (number | null)[]): number => xs.reduce<number>((a, x) => a + (x ?? 0), 0);
  const num = cx(CELDA, 'text-end tabular-nums whitespace-nowrap');
  return (
    <Deslizable titulo={p.titulo}>
      <table class="w-full border-separate border-spacing-0 text-xs">
        <thead>
          <tr>
            <th scope="col" class={cx(CABECERA, 'border-border start-0 z-10 border-b text-start')}>
              {campos.find((c) => c.id === v.category?.field)?.name ?? ''}
            </th>
            {columnas.map((s) => (
              <th key={s.id} scope="col" class={cx(CABECERA, 'border-border border-b text-end')}>
                {s.nombre}
              </th>
            ))}
            {porFila ? (
              <th scope="col" class={cx(CABECERA, 'border-border border-b text-end')}>
                {t('report.total')}
              </th>
            ) : null}
          </tr>
        </thead>
        <tbody>
          {forma.categorias.map((c, i) => (
            <tr key={i}>
              <th
                scope="row"
                class={cx(
                  CELDA,
                  'bg-surface sticky start-0 max-w-56 truncate text-start font-normal',
                )}
              >
                {c.nombre}
              </th>
              {columnas.map((s) => (
                <td key={s.id} class={num}>
                  {escribir(s.medida, campos, s.valores[i], idioma)}
                </td>
              ))}
              {porFila ? (
                <td class={cx(num, 'font-medium')}>
                  {escribir(
                    columnas[0]!.medida,
                    campos,
                    suma(columnas.map((s) => s.valores[i] ?? null)),
                    idioma,
                  )}
                </td>
              ) : null}
            </tr>
          ))}
        </tbody>
        {totalizar && forma.categorias.length > 1 ? (
          <tfoot>
            <tr class="font-semibold">
              <th scope="row" class="bg-surface sticky start-0 bottom-0 px-2 py-1 text-start">
                {t('report.total')}
              </th>
              {columnas.map((s) => (
                <td key={s.id} class="bg-surface sticky bottom-0 px-2 py-1 text-end tabular-nums">
                  {escribir(s.medida, campos, suma(s.valores), idioma)}
                </td>
              ))}
              {porFila ? (
                <td class="bg-surface sticky bottom-0 px-2 py-1 text-end tabular-nums">
                  {escribir(
                    columnas[0]!.medida,
                    campos,
                    suma(columnas.flatMap((s) => s.valores)),
                    idioma,
                  )}
                </td>
              ) : null}
            </tr>
          </tfoot>
        ) : null}
      </table>
    </Deslizable>
  );
}

function DatosDeNube(p: Datos & { titulo: string }): JSX.Element {
  const { v, r, campos, t, idioma } = p;
  const dims = [v.category, v.series].filter((d) => d !== undefined);
  const medidas = v.values ?? [];
  const campo = (id: string): BasesField | undefined => campos.find((c) => c.id === id);
  return (
    <Deslizable titulo={p.titulo}>
      <table class="w-full border-separate border-spacing-0 text-xs">
        <thead>
          <tr>
            {dims.map((d) => (
              <th
                key={d.field}
                scope="col"
                class={cx(CABECERA, 'border-border border-b text-start')}
              >
                {campo(d.field)?.name ?? ''}
              </th>
            ))}
            {medidas.map((m, i) => (
              <th key={i} scope="col" class={cx(CABECERA, 'border-border border-b text-end')}>
                {nombreDeMedida(m, campos, t)}
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {r.rows.map((f, i) => (
            <tr key={i}>
              {dims.map((d, j) => (
                <td key={d.field} class={CELDA}>
                  {nombreDeClave(
                    campo(d.field),
                    d,
                    typeof f[j] === 'string' ? f[j] : null,
                    r.labels,
                    t,
                    idioma,
                  )}
                </td>
              ))}
              {medidas.map((m, j) => {
                const n = f[dims.length + j];
                return (
                  <td key={j} class={cx(CELDA, 'text-end tabular-nums')}>
                    {escribir(m, campos, typeof n === 'number' ? n : null, idioma)}
                  </td>
                );
              })}
            </tr>
          ))}
        </tbody>
      </table>
    </Deslizable>
  );
}

function Segmentador(p: {
  forma: Forma;
  seleccion: Seleccion | undefined;
  onElegir: ObjetoVisualProps['onElegir'];
  t: T;
  titulo: string;
}): JSX.Element {
  const [busca, setBusca] = useState('');
  const todas = p.forma.categorias;
  const vistas = busca.trim() ? todas.filter((c) => contiene(c.nombre, busca)) : todas;
  return (
    <div class="flex h-full min-h-0 flex-col gap-1">
      {todas.length > VALORES_SIN_BUSCADOR ? (
        <Input
          type="search"
          size="sm"
          aria-label={p.t('record.search', { name: p.titulo })}
          placeholder={p.t('record.search', { name: p.titulo })}
          value={busca}
          disabled={!p.onElegir}
          onInput={(e) => setBusca(e.currentTarget.value)}
        />
      ) : null}
      {/* Editando todas las casillas están desactivadas bajo el botón que elige el objeto:
          dejar desplazamiento aquí crea una región desplazable sin foco posible. */}
      <ul
        class={cx(
          'flex min-h-0 flex-1 flex-col gap-0.5',
          p.onElegir ? 'overflow-y-auto' : 'overflow-hidden',
        )}
        aria-label={p.titulo}
      >
        {vistas.map((c, i) => (
          <li key={`${c.clave ?? ''}${i}`}>
            <Checkbox
              label={c.nombre}
              class="min-h-[24px]"
              checked={p.seleccion?.valores.includes(c.clave ?? null) ?? false}
              disabled={!p.onElegir}
              onChange={() => p.onElegir?.(c.clave ?? null, true)}
            />
          </li>
        ))}
      </ul>
    </div>
  );
}

/** Los tipos que se pueden mirar como tabla; los demás ya son texto. */
export const TIENE_TABLA: readonly BasesVisualType[] = [
  'column',
  'bar',
  'line',
  'area',
  'pie',
  'donut',
  'scatter',
];
