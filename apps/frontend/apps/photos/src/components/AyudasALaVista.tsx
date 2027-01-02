/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las ayudas, dibujadas encima de la foto: la cuadrícula, los márgenes, las columnas y las guías por
 * debajo de las asas, y por encima de ellas a qué se está pegando lo que se mueve y lo que se mide.
 * Todo va en píxeles de la foto de verdad.
 */
import type { JSX } from 'preact';
import { useMemo } from 'preact/hooks';
import type { Locale } from '@sytue/i18n';
import { cx } from '@sytue/ui';
import { TINTAS, VELOS } from '../editor/catalogo-ayudas.js';
import {
  casillasDe,
  lineasDeFamilia,
  margenesDe,
  type Rect,
  type Tramo,
} from '../editor/cuadriculas.js';
import type { Senyal } from '../editor/iman.js';
import type { Punto } from '../editor/pincelada.js';
import type { T } from '../i18n/index.js';
import { Linea } from './Linea.js';
import { decirArea, decirLargo } from './medida.js';
import type { AyudasVivas } from './useAyudas.js';
import type { Eje, GuiasVivas } from './useGuias.js';
import type { MedirVivo } from './useMedir.js';

/** Un color como se escribe en CSS. */
export const enCSS = (tinta: number): string => `#${tinta.toString(16).padStart(6, '0')}`;

const trazo = (tramos: readonly Tramo[]): string =>
  tramos.map(([a, b]) => `M${a.join(' ')}L${b.join(' ')}`).join('');
const cajas = (rects: readonly Rect[]): string =>
  rects.map(([x0, y0, x1, y1]) => `M${x0} ${y0}H${x1}V${y1}H${x0}Z`).join('');

function Hoja({
  hoja: [w, h],
  children,
}: {
  hoja: Punto;
  children: JSX.Element | readonly (JSX.Element | null)[];
}): JSX.Element {
  return (
    <svg
      aria-hidden="true"
      viewBox={`0 0 ${w} ${h}`}
      preserveAspectRatio="none"
      class="pointer-events-none absolute inset-0 h-full w-full overflow-visible"
    >
      {children}
    </svg>
  );
}

const FINA = {
  fill: 'none',
  'stroke-width': 1,
  'vector-effect': 'non-scaling-stroke',
} as const;

export function AyudasALaVista({
  t,
  locale,
  a,
  g,
  escala,
  sueltas,
  alAbrir,
}: {
  t: T;
  locale: Locale;
  a: AyudasVivas;
  g: GuiasVivas;
  /** Los píxeles de la pantalla que ocupa uno de la foto. */
  escala: number;
  /** Las guías se pueden coger. */
  sueltas: boolean;
  /** Abre sus mandos. */
  alAbrir: () => void;
}): JSX.Element {
  const { q, hoja, ver } = a;
  const [w, h] = hoja;
  const tinta = (cual: keyof typeof TINTAS) => enCSS(q[cual] ?? TINTAS[cual]);
  const familias = ver.cuadricula ? a.familias(escala) : [];
  const clave = JSON.stringify([familias, hoja]);
  const rejilla = useMemo(() => {
    const suyas = familias.map((f) => lineasDeFamilia(f, hoja));
    return {
      gruesas: trazo(suyas.flatMap((x) => x.gruesas)),
      finas: trazo(suyas.flatMap((x) => x.finas)),
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps -- las líneas, por lo que valen
  }, [clave]);
  const columnas = ver.columnas ? casillasDe(q, hoja) : [];
  const margenes = ver.margenes ? margenesDe(q, hoja) : undefined;
  const guias = ver.guias ? g.todas : g.todas.filter((x) => esLaQueSeLleva(g, x));
  return (
    <>
      <Hoja hoja={hoja}>
        {ver.cuadricula ? (
          <>
            <path
              d={rejilla.finas}
              stroke={tinta('tintapartes')}
              opacity={q.velopartes ?? VELOS.velopartes}
              {...FINA}
            />
            <path
              d={rejilla.gruesas}
              stroke={tinta('tintalineas')}
              opacity={q.velolineas ?? VELOS.velolineas}
              {...FINA}
            />
          </>
        ) : null}
        {columnas.length > 0 ? (
          <path
            d={cajas(columnas)}
            stroke={tinta('tintacolumnas')}
            {...FINA}
            fill={q.relleno ? tinta('tintacolumnas') : 'none'}
            fill-opacity={0.2}
          />
        ) : null}
        {margenes ? <path d={cajas([margenes])} stroke={tinta('tintamargenes')} {...FINA} /> : null}
        {guias.length > 0 ? (
          <path
            d={guias
              .map(({ eje, en }) => (eje === 0 ? `M${en * w} 0V${h}` : `M0 ${en * h}H${w}`))
              .join('')}
            stroke={tinta('tintaguias')}
            {...FINA}
          />
        ) : null}
      </Hoja>
      {guias.map((x, n) =>
        x.i === null || !sueltas || g.fijas ? null : (
          <Guia key={n} {...{ t, locale, a, g, alAbrir }} {...x} i={x.i} />
        ),
      )}
      {guias
        .filter((x) => esLaQueSeLleva(g, x))
        .map(({ eje, en }) => (
          <Rotulo key="llevada" en={eje === 0 ? [en, 0.5] : [0.5, en]}>
            {decirLargo(locale, a, (en - g.origen[eje]) * hoja[eje], eje)}
          </Rotulo>
        ))}
    </>
  );
}

const esLaQueSeLleva = (g: GuiasVivas, x: { eje: Eje; i: number | null }): boolean =>
  g.llevando?.que === x.eje && g.llevando.i === x.i;

const FLECHAS: Record<string, readonly [Eje, number]> = {
  ArrowLeft: [0, -1],
  ArrowRight: [0, 1],
  ArrowUp: [1, -1],
  ArrowDown: [1, 1],
};

/** Por donde se coge una guía. */
function Guia({
  t,
  locale,
  a,
  g,
  eje,
  i,
  en,
  alAbrir,
}: {
  t: T;
  locale: Locale;
  a: AyudasVivas;
  g: GuiasVivas;
  eje: Eje;
  i: number;
  en: number;
  alAbrir: () => void;
}): JSX.Element {
  const mide = decirLargo(locale, a, (en - g.origen[eje]) * a.hoja[eje], eje);
  return (
    <button
      type="button"
      aria-label={`${t(eje === 0 ? 'editor.guideVertical' : 'editor.guideHorizontal')}: ${mide}`}
      class={cx(
        'sytue-focus-ring absolute touch-none',
        eje === 0
          ? 'inset-y-0 w-2 -translate-x-1/2 cursor-col-resize pointer-coarse:w-6'
          : 'inset-x-0 h-2 -translate-y-1/2 cursor-row-resize pointer-coarse:h-6',
      )}
      style={{ [eje === 0 ? 'left' : 'top']: `${en * 100}%` }}
      onPointerDown={(e) => g.alCoger(e, eje, i)}
      {...g.gestos}
      onDblClick={alAbrir}
      onKeyDown={(e) => {
        const flecha = FLECHAS[e.key];
        if (flecha?.[0] === eje) {
          const px = flecha[1] * (e.shiftKey ? 10 : 1);
          g.poner(eje, i, Math.min(1, Math.max(0, en + px / a.hoja[eje])), 'guia');
        } else if (e.key === 'Delete' || e.key === 'Backspace') g.poner(eje, i, null);
        else return;
        e.preventDefault();
        e.stopPropagation();
      }}
    />
  );
}

/** Un número al lado de lo que mide, en partes de la foto. */
function Rotulo({ en: [x, y], children }: { en: Punto; children: string }): JSX.Element {
  return (
    <span
      aria-hidden="true"
      class="bg-surface text-text border-border-subtle pointer-events-none absolute z-10 -translate-x-1/2 -translate-y-1/2 rounded-sm border px-1 text-xs whitespace-nowrap tabular-nums"
      style={{
        left: `${x * 100}%`,
        top: `${y * 100}%`,
        // Derecho, aunque la foto esté girada.
        rotate: 'calc(-1 * var(--giro, 0deg))',
      }}
    >
      {children}
    </span>
  );
}

/** Lo que se queda quieto a lo ancho, de verde; a lo alto, de rojo; y los puntos, de amarillo. */
const COLOR_DE: Record<Senyal['clase'], string> = {
  x: '#22c55e',
  y: '#ef4444',
  punto: '#facc15',
  flecha: '#f97316',
};
const mitad = ([a, b]: Tramo): Punto => [(a[0] + b[0]) / 2, (a[1] + b[1]) / 2];
/** En qué eje va un tramo; uno en diagonal, en ninguno. */
const ejeDe = ([a, b]: Tramo): Eje | undefined =>
  a[1] === b[1] ? 0 : a[0] === b[0] ? 1 : undefined;

/** A qué se está pegando lo que se mueve, y lo que se mide. */
export function MedidasALaVista({
  locale,
  a,
  medir,
  escala,
}: {
  locale: Locale;
  a: AyudasVivas;
  medir: MedirVivo;
  escala: number;
}): JSX.Element | null {
  const { senyales, candidatas } = a.pegado;
  const { linea, medidas, separa } = medir;
  if (senyales.length + candidatas.length + medidas.length + separa.length === 0 && !linea) {
    return null;
  }
  const contorno = (borde: readonly Punto[], abierto: boolean) =>
    `M${borde.map((p) => p.join(' ')).join('L')}${abierto ? '' : 'Z'}`;
  return (
    <>
      <Hoja hoja={a.hoja}>
        {candidatas.length > 0 ? (
          <path
            d={candidatas.map((o) => contorno(o.borde, o.abierto)).join('')}
            stroke="#a855f7"
            opacity={0.7}
            {...FINA}
          />
        ) : null}
        <>
          {senyales.map((s, i) =>
            s.clase === 'punto' ? (
              <ellipse
                key={i}
                cx={s.tramo[0][0]}
                cy={s.tramo[0][1]}
                rx={4 / escala}
                ry={4 / escala}
                fill={COLOR_DE.punto}
                stroke="black"
                stroke-width={1}
                vector-effect="non-scaling-stroke"
              />
            ) : (
              <path key={i} d={trazo([s.tramo])} stroke={COLOR_DE[s.clase]} {...FINA} />
            ),
          )}
        </>
        {separa.length > 0 ? (
          <path d={trazo(separa)} stroke={COLOR_DE.y} {...FINA} stroke-width={1.5} />
        ) : null}
        <>
          {medidas.map((o, i) => (
            <Linea key={i} puntos={o.abierto ? o.borde : [...o.borde, o.borde[0]!]} />
          ))}
        </>
        {linea ? <Linea puntos={linea.tramo} /> : null}
      </Hoja>
      {[
        ...senyales
          .filter((s) => s.mide > 0)
          .map(({ tramo, mide }) => ({ en: mitad(tramo), mide, eje: ejeDe(tramo) })),
        ...separa.map((tramo) => ({
          en: mitad(tramo),
          mide: Math.hypot(tramo[1][0] - tramo[0][0], tramo[1][1] - tramo[0][1]),
          eje: ejeDe(tramo),
        })),
        ...(linea ? [{ en: mitad(linea.tramo), mide: linea.largo, eje: ejeDe(linea.tramo) }] : []),
      ].map(({ en, mide, eje }, i) => (
        <Rotulo key={i} en={a.enPartes(en)}>
          {decirLargo(locale, a, mide, eje)}
        </Rotulo>
      ))}
      {medidas.length === 1 && !medidas[0]!.abierto ? (
        <Rotulo en={a.enPartes(medidas[0]!.claves.at(-1)!)}>
          {decirArea(locale, a, medir.area)}
        </Rotulo>
      ) : null}
    </>
  );
}
