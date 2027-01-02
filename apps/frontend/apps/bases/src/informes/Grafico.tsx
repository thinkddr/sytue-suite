/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los gráficos de un informe, en SVG y a tamaño real. Se leen de tres maneras: mirando,
 * pasando el puntero (retícula y cuadro con los valores) y con el teclado (las flechas
 * recorren las categorías y el valor se anuncia). Pulsar una categoría filtra lo demás.
 *
 * El color dice QUÉ es cada cosa y nunca va solo: hay leyenda en cuanto hay dos, y el texto
 * lleva siempre el color del texto. Los colores están en `styles/app.css`.
 */
import type { ComponentChildren, JSX } from 'preact';
import { useState } from 'preact/hooks';
import { clamp, cx, niceTicks, project } from '@sytue/ui';
import type { BasesField, BasesVisual } from '@sytue/api-clients/bases';
import type { T } from '../i18n/index.js';
import {
  escribir,
  escribirCorto,
  nombreDeMedida,
  sumable,
  unidadDe,
  type Forma,
  type Nube,
} from './forma.js';
import type { Seleccion } from './preguntas.js';
import {
  AIRE,
  GROSOR_BARRA,
  anchoDeTexto,
  barra,
  enVertical,
  extremos,
  linea,
  porcion,
  porcionesDe,
  recortar,
  relleno,
  saltoDeRotulos,
  tramosDe,
} from './trazos.js';
import { useTamano } from './useTamano.js';

interface Comun {
  visual: BasesVisual;
  campos: readonly BasesField[];
  t: T;
  idioma: string;
  titulo: string;
  /** Lo que hay pulsado en ESTE gráfico: lo demás se atenúa. */
  seleccion?: Seleccion | undefined;
  onElegir?: ((clave: string | null, sumar: boolean) => void) | undefined;
}

export const colorDe = (n: number): string => `var(--inf-${n})`;

const RENGLON = 'fill-[var(--color-text-muted)] text-[11px]';
const REJILLA = 'stroke-[var(--color-border-subtle)]';

/** Lo que se está mirando: la categoría y dónde poner el cuadro de valores. */
interface Mirada {
  i: number;
  x: number;
  y: number;
}

export function Grafico(p: Comun & { forma: Forma }): JSX.Element {
  switch (p.visual.type) {
    case 'pie':
    case 'donut':
      return <Circular {...p} />;
    case 'bar':
      return <Barras {...p} />;
    default:
      return <Vertical {...p} />;
  }
}

// --- Piezas comunes ---

export function Leyenda(p: {
  entradas: { nombre: string; color: number; valor?: string }[];
  vertical?: boolean;
}): JSX.Element {
  return (
    <ul
      class={cx(
        'text-text-muted flex shrink-0 gap-x-3 gap-y-1 overflow-auto text-xs',
        p.vertical ? 'max-h-full flex-col' : 'max-h-10 flex-wrap',
      )}
    >
      {p.entradas.map((e, i) => (
        <li key={i} class="flex min-w-0 items-center gap-1.5">
          <span
            aria-hidden="true"
            class="size-2.5 shrink-0 rounded-[3px]"
            style={{ background: colorDe(e.color) }}
          />
          <span class="max-w-40 truncate" title={e.nombre}>
            {e.nombre}
          </span>
          {e.valor ? <span class="text-text ms-auto ps-1 tabular-nums">{e.valor}</span> : null}
        </li>
      ))}
    </ul>
  );
}

function Cuadro(p: {
  x: number;
  y: number;
  ancho: number;
  alto: number;
  titulo: string;
  filas: { nombre: string; valor: string; color?: number }[];
}): JSX.Element {
  // A la derecha del puntero si cabe; si no, a su izquierda.
  const derecha = p.x < p.ancho / 2;
  return (
    <div
      aria-hidden="true"
      class="bg-surface-raised border-border text-text pointer-events-none absolute z-10 max-w-56 rounded-md border px-2.5 py-1.5 text-xs shadow-md"
      style={{
        top: `${clamp(p.y, 0, Math.max(0, p.alto - 28 - p.filas.length * 18))}px`,
        ...(derecha ? { left: `${p.x + 12}px` } : { right: `${p.ancho - p.x + 12}px` }),
      }}
    >
      <p class="text-text-muted truncate">{p.titulo}</p>
      {p.filas.map((f, i) => (
        <p key={i} class="flex items-center gap-1.5">
          {f.color === undefined ? null : (
            <span
              class="h-2.5 w-1 shrink-0 rounded-full"
              style={{ background: colorDe(f.color) }}
            />
          )}
          <strong class="font-semibold tabular-nums">{f.valor}</strong>
          <span class="text-text-muted truncate">{f.nombre}</span>
        </p>
      ))}
    </div>
  );
}

/**
 * El marco de un gráfico que se recorre: mide, recoge el teclado y anuncia lo que se mira.
 * El dibujo va escondido para el lector de pantalla: lee los valores, no los trazos.
 */
function Recorrible(p: {
  titulo: string;
  t: T;
  n: number;
  mirada: Mirada | null;
  onMirar: (i: number | null) => void;
  onElegir: ((i: number, sumar: boolean) => void) | undefined;
  /** Lo que se anuncia de la categoría que se mira. */
  dicho: string;
  cuadro: ComponentChildren;
  caja: ReturnType<typeof useTamano<HTMLDivElement>>;
  desliza?: 'x' | 'y' | undefined;
  children: ComponentChildren;
}): JSX.Element {
  return (
    <div class="relative min-h-0 min-w-0 flex-1">
      {/* oxlint-disable-next-line jsx-a11y/no-noninteractive-element-interactions -- las flechas recorren los valores del gráfico */}
      <div
        ref={p.caja.ref}
        class={cx(
          'focus-visible:outline-primary absolute inset-0 rounded-sm focus-visible:outline-2',
          p.desliza === 'x' && 'overflow-x-auto overflow-y-hidden',
          p.desliza === 'y' && 'overflow-x-hidden overflow-y-auto',
          !p.desliza && 'overflow-hidden',
        )}
        role="group"
        // oxlint-disable-next-line jsx-a11y/no-noninteractive-tabindex -- sin foco no hay flechas
        tabIndex={0}
        aria-label={`${p.titulo}. ${p.t('report.chartKeys')}`}
        onPointerLeave={() => p.onMirar(null)}
        onBlur={() => p.onMirar(null)}
        onKeyDown={(e) => {
          if (p.n === 0) return;
          const i = p.mirada?.i ?? -1;
          if (e.key === 'ArrowRight' || e.key === 'ArrowDown') p.onMirar(Math.min(p.n - 1, i + 1));
          else if (e.key === 'ArrowLeft' || e.key === 'ArrowUp') p.onMirar(Math.max(0, i - 1));
          else if (e.key === 'Home') p.onMirar(0);
          else if (e.key === 'End') p.onMirar(p.n - 1);
          else if (e.key === 'Escape' && p.mirada) p.onMirar(null);
          else if ((e.key === 'Enter' || e.key === ' ') && i >= 0 && p.onElegir)
            p.onElegir(i, e.ctrlKey || e.metaKey);
          else return;
          e.preventDefault();
          e.stopPropagation();
        }}
      >
        {p.caja.w > 0 && p.caja.h > 0 ? p.children : null}
      </div>
      {p.cuadro}
      <p class="sr-only" aria-live="polite">
        {p.dicho}
      </p>
    </div>
  );
}

const elegida = (s: Seleccion | undefined, clave: string | null | undefined): boolean =>
  !s || (clave !== undefined && s.valores.includes(clave));

/** Lo que comparten las barras tumbadas y lo demás: leyenda, cuadro y lo que se anuncia. */
function usarLectura(p: Comun & { forma: Forma }) {
  const { forma, campos, idioma, visual } = p;
  const porciento = visual.options.stack === 'percent';
  // Un eje es de una sola cosa: si se mezclan dinero y recuentos, va sin moneda.
  const medidas = forma.series.map((s) => s.medida);
  const delEje = medidas.every((m) => unidadDe(m, campos) === unidadDe(medidas[0], campos))
    ? medidas[0]
    : undefined;
  const suma = (i: number): number =>
    forma.series.reduce((a, s) => a + Math.abs(s.valores[i] ?? 0), 0);
  const valorDe = (s: number, i: number): string => {
    const serie = forma.series[s]!;
    const v = serie.valores[i];
    const escrito = escribir(serie.medida, campos, v, idioma);
    if (!porciento || v === null || v === undefined) return escrito;
    const de = suma(i);
    return `${porcentaje(de === 0 ? 0 : Math.abs(v) / de, idioma)} · ${escrito}`;
  };
  const filas = (i: number) =>
    forma.series.flatMap((s, k) =>
      s.valores[i] === null ? [] : [{ nombre: s.nombre, valor: valorDe(k, i), color: s.color }],
    );
  return {
    filas,
    dicho: (i: number): string =>
      `${forma.categorias[i]?.nombre ?? ''}: ${filas(i)
        .map((f) => `${f.nombre} ${f.valor}`)
        .join(', ')}`,
    leyenda:
      forma.series.length > 1 && !visual.options.no_legend
        ? forma.series.map((s) => ({ nombre: s.nombre, color: s.color }))
        : [],
    enEje: (n: number): string =>
      porciento ? porcentaje(n / 100, idioma) : escribirCorto(delEje, campos, n, idioma),
  };
}

const porcentaje = (n: number, idioma: string): string =>
  new Intl.NumberFormat(idioma, { style: 'percent', maximumFractionDigits: 1 }).format(n);

// --- Columnas, líneas y áreas ---

function Vertical(p: Comun & { forma: Forma }): JSX.Element {
  const { forma, visual, campos, idioma, t } = p;
  const caja = useTamano<HTMLDivElement>();
  const [mirada, setMirada] = useState<Mirada | null>(null);
  const lectura = usarLectura(p);
  const n = forma.categorias.length;
  const columnas = visual.type === 'column';
  const area = visual.type === 'area';
  // Las áreas se apilan salvo que haya una: encimadas, la de delante tapa a las demás.
  const modo = visual.type === 'line' ? '' : (visual.options.stack ?? (area ? 'stacked' : ''));
  const tramos = tramosDe(forma.series, n, modo);
  let [min, max] = extremos(tramos);
  if (visual.type === 'line') {
    const vs = forma.series.flatMap((s) => s.valores).filter((v): v is number => v !== null);
    min = Math.min(0, ...vs);
    max = Math.max(0, ...vs);
  }
  const escala = modo === 'percent' ? niceTicks(Math.min(0, min), 100) : niceTicks(min, max);

  const izq = Math.max(...escala.ticks.map((v) => anchoDeTexto(lectura.enEje(v)))) + 8;
  const pie = 20;
  const arriba = visual.options.labels ? 18 : 8;
  // Con muchas columnas se desliza en vez de afinarlas hasta que no se ven.
  const w = columnas ? Math.max(caja.w, izq + 8 + n * 10) : caja.w;
  const h = caja.h;
  const [x0, x1, y0, y1] = [izq, w - 8, arriba, h - pie];
  const banda = n > 0 ? (x1 - x0) / n : 0;
  const centro = (i: number): number => x0 + banda * (i + 0.5);
  const y = (v: number): number => enVertical(v, escala, y0, y1);
  const juntas = modo === '' ? Math.max(1, forma.series.length) : 1;
  const grosor = clamp((banda * 0.72 - AIRE * (juntas - 1)) / juntas, 1, GROSOR_BARRA);
  const grupo = grosor * juntas + AIRE * (juntas - 1);
  const rotulos = forma.categorias.map((c) => c.nombre);
  const salto = saltoDeRotulos(rotulos, banda);

  const mirar = (i: number | null): void =>
    setMirada(i === null ? null : { i, x: centro(i) - (caja.ref.current?.scrollLeft ?? 0), y: y0 });
  const indice = (e: PointerEvent | MouseEvent): number => {
    const r = (e.currentTarget as SVGSVGElement).getBoundingClientRect();
    return clamp(Math.floor((e.clientX - r.left - x0) / banda), 0, n - 1);
  };
  const elegir = p.onElegir
    ? (i: number, sumar: boolean): void => {
        const clave = forma.categorias[i]?.clave;
        if (clave !== undefined) p.onElegir!(clave, sumar);
      }
    : undefined;

  /** La línea de cada serie y, en un área, aquello sobre lo que se apoya. */
  const lineas = columnas
    ? []
    : forma.series.map((s, k) => {
        const propios = tramos.filter((x) => x.s === k);
        const en = (i: number, extremo: 'de' | 'a'): { x: number; y: number } | null => {
          const tr = propios.find((x) => x.i === i);
          if (tr) return { x: centro(i), y: y(tr[extremo]) };
          return s.valores[i] === null || !area ? null : { x: centro(i), y: y(0) };
        };
        const indices = forma.categorias.map((_, i) => i);
        return {
          color: s.color,
          alto: indices.map((i) => en(i, 'a')),
          bajo: indices.map((i) => en(i, 'de')),
        };
      });
  const pocos = n * forma.series.length <= 40;

  return (
    <div class="flex h-full min-h-0 flex-col gap-1.5">
      {lectura.leyenda.length > 0 ? <Leyenda entradas={lectura.leyenda} /> : null}
      <Recorrible
        titulo={p.titulo}
        t={t}
        n={n}
        mirada={mirada}
        onMirar={mirar}
        onElegir={elegir}
        dicho={mirada ? lectura.dicho(mirada.i) : ''}
        caja={caja}
        desliza={w > caja.w ? 'x' : undefined}
        cuadro={
          mirada && forma.categorias[mirada.i] ? (
            <Cuadro
              {...mirada}
              ancho={caja.w}
              alto={caja.h}
              titulo={forma.categorias[mirada.i]!.nombre}
              filas={lectura.filas(mirada.i)}
            />
          ) : null
        }
      >
        <svg
          width={w}
          height={h}
          aria-hidden="true"
          class={cx('block', elegir && 'cursor-pointer')}
          onPointerMove={(e) => (n > 0 ? mirar(indice(e)) : undefined)}
          onClick={(e) => (n > 0 ? elegir?.(indice(e), e.ctrlKey || e.metaKey) : undefined)}
        >
          {escala.ticks.map((v) => (
            <g key={v}>
              <line x1={x0} x2={x1} y1={y(v)} y2={y(v)} class={REJILLA} />
              <text x={x0 - 6} y={y(v) + 4} text-anchor="end" class={RENGLON}>
                {lectura.enEje(v)}
              </text>
            </g>
          ))}
          {rotulos.map((r, i) =>
            i % salto === 0 ? (
              <text key={i} x={centro(i)} y={h - 5} text-anchor="middle" class={RENGLON}>
                {recortar(r, Math.max(banda * salto - 6, 24))}
              </text>
            ) : null,
          )}
          {columnas && mirada ? (
            <rect
              x={centro(mirada.i) - banda / 2}
              y={y0}
              width={banda}
              height={Math.max(0, y1 - y0)}
              class="fill-[var(--color-bg-subtle)] opacity-60"
            />
          ) : null}
          {columnas
            ? tramos.map((tr, k) => {
                const x = centro(tr.i) - grupo / 2 + (modo === '' ? tr.s * (grosor + AIRE) : 0);
                const [a, b] = [y(Math.max(tr.de, tr.a)), y(Math.min(tr.de, tr.a))];
                // Entre dos tramos apilados, dos píxeles de aire; nunca por debajo de uno.
                const aire = modo !== '' && tr.de !== 0 ? AIRE : 0;
                const sube = tr.a >= tr.de;
                const alto = Math.max(b - a - aire, b - a > 0 ? 1 : 0);
                return (
                  <path
                    key={k}
                    d={barra(
                      x,
                      sube ? a : a + aire,
                      grosor,
                      alto,
                      tr.punta ? (sube ? 'arriba' : 'abajo') : null,
                    )}
                    style={{ fill: colorDe(forma.series[tr.s]!.color) }}
                    opacity={elegida(p.seleccion, forma.categorias[tr.i]!.clave) ? 1 : 0.3}
                  />
                );
              })
            : lineas.map((l, k) => (
                <g key={k} opacity={p.seleccion ? 0.45 : 1}>
                  {area ? (
                    <path
                      d={relleno(l.alto, l.bajo)}
                      style={{ fill: colorDe(l.color) }}
                      opacity={forma.series.length > 1 ? 0.22 : 0.12}
                    />
                  ) : null}
                  <path
                    d={linea(l.alto)}
                    fill="none"
                    stroke-width="2"
                    stroke-linejoin="round"
                    stroke-linecap="round"
                    style={{ stroke: colorDe(l.color) }}
                  />
                </g>
              ))}
          {!columnas && mirada ? (
            <line
              x1={centro(mirada.i)}
              x2={centro(mirada.i)}
              y1={y0}
              y2={y1}
              class="stroke-[var(--color-border-strong)]"
            />
          ) : null}
          {lineas.map((l, k) =>
            l.alto.map((pt, i) => {
              if (!pt) return null;
              const vecinos = l.alto[i - 1] || l.alto[i + 1];
              const pulsada = p.seleccion && elegida(p.seleccion, forma.categorias[i]!.clave);
              // Un punto suelto no hace línea: sin su marca no se vería.
              if (vecinos && mirada?.i !== i && !pulsada) return null;
              return (
                <circle
                  key={`${k}-${i}`}
                  cx={pt.x}
                  cy={pt.y}
                  r="4"
                  stroke-width="2"
                  class="stroke-[var(--color-surface)]"
                  style={{ fill: colorDe(l.color) }}
                />
              );
            }),
          )}
          {visual.options.labels
            ? tramos.map((tr, k) => {
                const ultimo = tr.i === n - 1;
                if (modo !== '' ? !tr.punta : !pocos && !ultimo) return null;
                // Apiladas, el número es el del montón entero, encima de la punta.
                const s = forma.series[tr.s]!;
                const v =
                  modo === 'percent' ? null : modo === 'stacked' ? tr.a : (s.valores[tr.i] ?? null);
                if (v === null) return null;
                const x = columnas
                  ? centro(tr.i) -
                    grupo / 2 +
                    (modo === '' ? tr.s * (grosor + AIRE) + grosor / 2 : grosor / 2)
                  : centro(tr.i);
                const escrito = escribirCorto(s.medida, campos, v, idioma);
                if (anchoDeTexto(escrito) > banda / juntas + 14 && !ultimo) return null;
                return (
                  <text
                    key={k}
                    x={x}
                    y={v >= 0 ? y(v) - 6 : y(v) + 13}
                    text-anchor="middle"
                    class="fill-[var(--color-text)] text-[11px] tabular-nums"
                  >
                    {escrito}
                  </text>
                );
              })
            : null}
        </svg>
      </Recorrible>
    </div>
  );
}

// --- Barras tumbadas ---

function Barras(p: Comun & { forma: Forma }): JSX.Element {
  const { forma, visual, campos, idioma, t } = p;
  const caja = useTamano<HTMLDivElement>();
  const [mirada, setMirada] = useState<Mirada | null>(null);
  const lectura = usarLectura(p);
  const n = forma.categorias.length;
  const modo = visual.options.stack ?? '';
  const tramos = tramosDe(forma.series, n, modo);
  const [min, max] = extremos(tramos);
  const escala = modo === 'percent' ? niceTicks(Math.min(0, min), 100) : niceTicks(min, max);
  const juntas = modo === '' ? Math.max(1, forma.series.length) : 1;

  const w = caja.w;
  const izq = Math.min(
    w * 0.38,
    Math.max(0, ...forma.categorias.map((c) => anchoDeTexto(c.nombre))) + 10,
  );
  const pie = 20;
  // Si no caben, se desliza: una barra que no se puede leer no sirve.
  const h = Math.max(caja.h, pie + 4 + n * Math.max(16, juntas * 9 + 6));
  const [x0, x1, y0, y1] = [izq, w - (visual.options.labels ? 52 : 14), 4, h - pie];
  const banda = n > 0 ? (y1 - y0) / n : 0;
  const centro = (i: number): number => y0 + banda * (i + 0.5);
  const x = (v: number): number => project(v, escala.min, escala.max, x0, x1);
  const grosor = clamp((banda * 0.72 - AIRE * (juntas - 1)) / juntas, 1, GROSOR_BARRA);
  const grupo = grosor * juntas + AIRE * (juntas - 1);
  const cadaMarca = Math.max(
    1,
    Math.ceil(
      (Math.max(...escala.ticks.map((v) => anchoDeTexto(lectura.enEje(v)))) + 8) /
        Math.max(1, (x1 - x0) / Math.max(1, escala.ticks.length - 1)),
    ),
  );

  const mirar = (i: number | null, px?: number): void =>
    setMirada(
      i === null
        ? null
        : { i, x: px ?? x0 + 20, y: centro(i) - (caja.ref.current?.scrollTop ?? 0) },
    );
  const indice = (e: PointerEvent | MouseEvent): number => {
    const r = (e.currentTarget as SVGSVGElement).getBoundingClientRect();
    return clamp(Math.floor((e.clientY - r.top - y0) / banda), 0, n - 1);
  };
  const elegir = p.onElegir
    ? (i: number, sumar: boolean): void => {
        const clave = forma.categorias[i]?.clave;
        if (clave !== undefined) p.onElegir!(clave, sumar);
      }
    : undefined;

  return (
    <div class="flex h-full min-h-0 flex-col gap-1.5">
      {lectura.leyenda.length > 0 ? <Leyenda entradas={lectura.leyenda} /> : null}
      <Recorrible
        titulo={p.titulo}
        t={t}
        n={n}
        mirada={mirada}
        onMirar={mirar}
        onElegir={elegir}
        dicho={mirada ? lectura.dicho(mirada.i) : ''}
        caja={caja}
        desliza={h > caja.h ? 'y' : undefined}
        cuadro={
          mirada && forma.categorias[mirada.i] ? (
            <Cuadro
              {...mirada}
              ancho={caja.w}
              alto={caja.h}
              titulo={forma.categorias[mirada.i]!.nombre}
              filas={lectura.filas(mirada.i)}
            />
          ) : null
        }
      >
        <svg
          width={w}
          height={h}
          aria-hidden="true"
          class={cx('block', elegir && 'cursor-pointer')}
          onPointerMove={(e) =>
            n > 0
              ? mirar(indice(e), e.clientX - e.currentTarget.getBoundingClientRect().left)
              : undefined
          }
          onClick={(e) => (n > 0 ? elegir?.(indice(e), e.ctrlKey || e.metaKey) : undefined)}
        >
          {escala.ticks.map((v, k) => (
            <g key={v}>
              <line x1={x(v)} x2={x(v)} y1={y0} y2={y1} class={REJILLA} />
              {k % cadaMarca === 0 ? (
                <text x={x(v)} y={h - 5} text-anchor="middle" class={RENGLON}>
                  {lectura.enEje(v)}
                </text>
              ) : null}
            </g>
          ))}
          {mirada ? (
            <rect
              x={x0}
              y={centro(mirada.i) - banda / 2}
              width={Math.max(0, x1 - x0)}
              height={banda}
              class="fill-[var(--color-bg-subtle)] opacity-60"
            />
          ) : null}
          {forma.categorias.map((c, i) => (
            <text key={i} x={x0 - 6} y={centro(i) + 4} text-anchor="end" class={RENGLON}>
              {recortar(c.nombre, izq - 8)}
            </text>
          ))}
          {tramos.map((tr, k) => {
            const y = centro(tr.i) - grupo / 2 + (modo === '' ? tr.s * (grosor + AIRE) : 0);
            const [a, b] = [x(Math.min(tr.de, tr.a)), x(Math.max(tr.de, tr.a))];
            const aire = modo !== '' && tr.de !== 0 ? AIRE : 0;
            const crece = tr.a >= tr.de;
            return (
              <path
                key={k}
                d={barra(
                  crece ? a + aire : a,
                  y,
                  Math.max(b - a - aire, b - a > 0 ? 1 : 0),
                  grosor,
                  tr.punta ? (crece ? 'derecha' : 'izquierda') : null,
                )}
                style={{ fill: colorDe(forma.series[tr.s]!.color) }}
                opacity={elegida(p.seleccion, forma.categorias[tr.i]!.clave) ? 1 : 0.3}
              />
            );
          })}
          {visual.options.labels && modo !== 'percent'
            ? tramos
                .filter((tr) => tr.punta && tr.a >= 0)
                .map((tr, k) => (
                  <text
                    key={k}
                    x={x(tr.a) + 5}
                    y={
                      centro(tr.i) -
                      grupo / 2 +
                      (modo === '' ? tr.s * (grosor + AIRE) : 0) +
                      grosor / 2 +
                      4
                    }
                    class="fill-[var(--color-text)] text-[11px] tabular-nums"
                  >
                    {escribirCorto(forma.series[tr.s]!.medida, campos, tr.a, idioma)}
                  </text>
                ))
            : null}
        </svg>
      </Recorrible>
    </div>
  );
}

// --- Circular y anillo ---

function Circular(p: Comun & { forma: Forma }): JSX.Element {
  const { forma, visual, campos, idioma, t } = p;
  const caja = useTamano<HTMLDivElement>();
  const [mirada, setMirada] = useState<Mirada | null>(null);
  const valores = forma.series.map((s, i) => s.valores[i] ?? 0);
  const suma = valores.reduce((a, v) => a + v, 0);
  const arcos = porcionesDe(valores);
  const medida = forma.series[0]?.medida;
  const r = Math.max(0, Math.min(caja.w, caja.h) / 2 - 6);
  const dentro = visual.type === 'donut' ? r * 0.62 : 0;
  const [cx0, cy0] = [caja.w / 2, caja.h / 2];
  const parte = (i: number): string => porcentaje(suma > 0 ? valores[i]! / suma : 0, idioma);
  const mirar = (i: number | null): void => {
    if (i === null || !arcos[i]) return setMirada(null);
    const medio = (arcos[i].de + arcos[i].a) / 2;
    setMirada({
      i,
      x: cx0 + Math.sin(medio) * r * 0.8,
      y: cy0 - Math.cos(medio) * r * 0.8,
    });
  };
  const elegir = p.onElegir
    ? (i: number, sumar: boolean): void => {
        const clave = forma.categorias[i]?.clave;
        if (clave !== undefined) p.onElegir!(clave, sumar);
      }
    : undefined;
  const dicho = (i: number): string =>
    `${forma.categorias[i]?.nombre ?? ''}: ${escribir(medida!, campos, valores[i], idioma)}, ${parte(i)}`;
  return (
    <div class="inf-circular flex h-full min-h-0 gap-3">
      <Recorrible
        titulo={p.titulo}
        t={t}
        n={forma.categorias.length}
        mirada={mirada}
        onMirar={mirar}
        onElegir={elegir}
        dicho={mirada && medida ? dicho(mirada.i) : ''}
        caja={caja}
        cuadro={
          mirada && medida && forma.categorias[mirada.i] ? (
            <Cuadro
              {...mirada}
              ancho={caja.w}
              alto={caja.h}
              titulo={forma.categorias[mirada.i]!.nombre}
              filas={[
                {
                  nombre: parte(mirada.i),
                  valor: escribir(medida, campos, valores[mirada.i], idioma),
                  color: forma.series[mirada.i]!.color,
                },
              ]}
            />
          ) : null
        }
      >
        <svg
          width={caja.w}
          height={caja.h}
          aria-hidden="true"
          class={cx('block', elegir && 'cursor-pointer')}
        >
          {arcos.map((a, i) => (
            <path
              key={i}
              d={porcion(cx0, cy0, r, dentro, a.de, a.a)}
              stroke-width={arcos.length > 1 ? AIRE : 0}
              class="stroke-[var(--color-surface)]"
              style={{ fill: colorDe(forma.series[i]!.color) }}
              opacity={
                !elegida(p.seleccion, forma.categorias[i]!.clave)
                  ? 0.3
                  : mirada && mirada.i !== i
                    ? 0.6
                    : 1
              }
              onPointerMove={() => mirar(i)}
              onClick={(e) => elegir?.(i, e.ctrlKey || e.metaKey)}
            />
          ))}
          {dentro > 34 && medida && sumable(medida) ? (
            <text
              x={cx0}
              y={cy0 + 6}
              text-anchor="middle"
              class="fill-[var(--color-text)] text-lg font-semibold"
            >
              {escribirCorto(medida, campos, suma, idioma)}
            </text>
          ) : null}
        </svg>
      </Recorrible>
      {visual.options.no_legend ? null : (
        <Leyenda
          vertical
          entradas={forma.series.map((s, i) => ({
            nombre: s.nombre,
            color: s.color,
            valor:
              visual.options.labels && medida
                ? escribirCorto(medida, campos, valores[i]!, idioma)
                : parte(i),
          }))}
        />
      )}
    </div>
  );
}

// --- Nube de puntos ---

export function Dispersion(p: Comun & { nube: Nube }): JSX.Element {
  const { nube, visual, campos, idioma, t } = p;
  const caja = useTamano<HTMLDivElement>();
  const [mirada, setMirada] = useState<Mirada | null>(null);
  const [mx, my] = visual.values ?? [];
  const xs = nube.puntos.map((q) => q.x);
  const ys = nube.puntos.map((q) => q.y);
  const ex = niceTicks(Math.min(...xs), Math.max(...xs));
  const ey = niceTicks(Math.min(...ys), Math.max(...ys));
  const enX = (v: number): string => escribirCorto(mx, campos, v, idioma);
  const enY = (v: number): string => escribirCorto(my, campos, v, idioma);
  const { w, h } = caja;
  const izq = Math.max(...ey.ticks.map((v) => anchoDeTexto(enY(v)))) + 8;
  const [x0, x1, y0, y1] = [izq, w - 12, 22, h - 36];
  const x = (v: number): number => project(v, ex.min, ex.max, x0, x1);
  const y = (v: number): number => enVertical(v, ey, y0, y1);
  const nombres = [mx, my].map((m) => (m ? nombreDeMedida(m, campos, t) : ''));
  const mirar = (i: number | null): void => {
    const q = i === null ? undefined : nube.puntos[i];
    setMirada(i === null || !q ? null : { i, x: x(q.x), y: y(q.y) });
  };
  /** El punto más cercano al puntero, si está a mano. */
  const cercano = (e: PointerEvent | MouseEvent): number | null => {
    const r = (e.currentTarget as SVGSVGElement).getBoundingClientRect();
    let mejor: number | null = null;
    let d = 18;
    nube.puntos.forEach((q, i) => {
      const lejos = Math.hypot(x(q.x) - (e.clientX - r.left), y(q.y) - (e.clientY - r.top));
      if (lejos < d) [mejor, d] = [i, lejos];
    });
    return mejor;
  };
  const elegir = p.onElegir
    ? (i: number, sumar: boolean): void => p.onElegir!(nube.puntos[i]!.clave, sumar)
    : undefined;
  const q = mirada ? nube.puntos[mirada.i] : undefined;
  const filas =
    q && mx && my
      ? [
          { nombre: nombres[0]!, valor: escribir(mx, campos, q.x, idioma) },
          { nombre: nombres[1]!, valor: escribir(my, campos, q.y, idioma) },
        ]
      : [];
  return (
    <div class="flex h-full min-h-0 flex-col gap-1.5">
      {nube.leyenda.length > 1 && !visual.options.no_legend ? (
        <Leyenda entradas={nube.leyenda} />
      ) : null}
      <Recorrible
        titulo={p.titulo}
        t={t}
        n={nube.puntos.length}
        mirada={mirada}
        onMirar={mirar}
        onElegir={elegir}
        dicho={q ? `${q.nombre}: ${filas.map((f) => `${f.nombre} ${f.valor}`).join(', ')}` : ''}
        caja={caja}
        cuadro={
          mirada && q ? (
            <Cuadro
              {...mirada}
              ancho={w}
              alto={h}
              titulo={q.grupo ? `${q.nombre} · ${q.grupo}` : q.nombre}
              filas={filas}
            />
          ) : null
        }
      >
        <svg
          width={w}
          height={h}
          aria-hidden="true"
          class={cx('block', elegir && 'cursor-pointer')}
          onPointerMove={(e) => mirar(cercano(e))}
          onClick={(e) => {
            const i = cercano(e);
            if (i !== null) elegir?.(i, e.ctrlKey || e.metaKey);
          }}
        >
          <text x={2} y={11} class={RENGLON}>
            {recortar(nombres[1]!, w - 8)}
          </text>
          <text x={x1} y={h - 4} text-anchor="end" class={RENGLON}>
            {recortar(nombres[0]!, w - 8)}
          </text>
          {ey.ticks.map((v) => (
            <g key={`y${v}`}>
              <line x1={x0} x2={x1} y1={y(v)} y2={y(v)} class={REJILLA} />
              <text x={x0 - 6} y={y(v) + 4} text-anchor="end" class={RENGLON}>
                {enY(v)}
              </text>
            </g>
          ))}
          {ex.ticks.map((v, k) =>
            (x1 - x0) / ex.ticks.length > 44 || k % 2 === 0 ? (
              <text key={`x${v}`} x={x(v)} y={h - 20} text-anchor="middle" class={RENGLON}>
                {enX(v)}
              </text>
            ) : null,
          )}
          {nube.puntos.map((q, i) => (
            <circle
              key={i}
              cx={x(q.x)}
              cy={y(q.y)}
              r={mirada?.i === i ? 7 : 5}
              stroke-width="2"
              class="stroke-[var(--color-surface)]"
              style={{ fill: colorDe(q.color) }}
              opacity={elegida(p.seleccion, q.clave) ? 1 : 0.3}
            />
          ))}
        </svg>
      </Recorrible>
    </div>
  );
}
