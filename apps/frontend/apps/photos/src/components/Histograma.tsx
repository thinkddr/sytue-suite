/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Cuánta luz y qué colores hay en lo que se ve: el histograma de cada canal, con sus medidas, y los
 * visores, que son una imagen y los dibuja el núcleo. Las gráficas son para la vista; lo que oye
 * quien no las ve son las frases de debajo, que dicen lo que importa de ellas.
 */
import type { JSX } from 'preact';
import { useEffect, useRef, useState } from 'preact/hooks';
import { formatNumber, type Locale } from '@sytue/i18n';
import { useUltimo } from '@sytue/ui';
import { CANALES, VISORES } from '../editor/catalogo-visores.js';
import {
  BARRAS,
  contar,
  enBarras,
  hastaElTono,
  histograma,
  LUZ,
  medir,
  type Cuenta,
} from '../editor/histograma.js';
import type { Fuente } from '../editor/geometria.js';
import { muestraPintada } from '../editor/motor.js';
import {
  deUnaEnUna,
  pintarEnNucleo,
  visorEnNucleo,
  type Cobertura,
  type Visor,
} from '../editor/nucleo.js';
import type { Plano } from '../editor/plano.js';
import type { Receta } from '../editor/receta.js';
import type { PhotosMessageKey, T } from '../i18n/index.js';
import { Deslizador, Lista, Opcion } from './Campos.js';

/** Los colores son los del propio dato, y no de la suite: el rojo es la cantidad de rojo. */
const TINTAS = ['fill-[red]/50', 'fill-[green]/50', 'fill-[blue]/50', 'fill-current'] as const;

/** Lo que se mira, que sigue igual al volver de otra pestaña. */
export interface EstadoDeVisores {
  abierto: boolean;
  cual: keyof typeof VISORES;
  canal: keyof typeof CANALES;
  /** Solo la capa elegida, y solo lo seleccionado. */
  capa: boolean;
  seleccion: boolean;
  /** Con todos los píxeles, y no con una muestra. */
  detalle: boolean;
  ganancia: number;
  medidas: boolean;
  tono: number;
}
export const VISORES_DE_ENTRADA: EstadoDeVisores = {
  abierto: false,
  cual: 'histograma',
  canal: 'luz',
  capa: false,
  seleccion: false,
  detalle: false,
  ganancia: 1,
  medidas: false,
  tono: 128,
};

/** El lado de la foto que mira un visor: un punto por columna. */
const LADO_DE_VISOR = 512;
const MAX_GANANCIA = 8;

export function Histograma({
  t,
  locale,
  fuente,
  receta,
  capa,
  cobertura,
  estado: e,
  alCambiar,
}: {
  t: T;
  locale: Locale;
  fuente: Fuente | null;
  /** La que enseña el lienzo. */
  receta: Receta;
  /** La de la capa elegida sola, si hay una. */
  capa: Receta | null;
  /** Lo seleccionado, si hay algo. */
  cobertura: Cobertura | null;
  estado: EstadoDeVisores;
  alCambiar: (e: EstadoDeVisores) => void;
}): JSX.Element {
  const [cuenta, setCuenta] = useState<Cuenta | null>(null);
  const [imagen, setImagen] = useState<{ de: Visor; plano: Plano } | null>(null);
  const [falla, setFalla] = useState(false);
  const [enCola] = useState(deUnaEnUna);
  const montado = useUltimo(true);
  useEffect(
    () => () => {
      montado.current = false;
    },
    [montado],
  );
  const { cual, canal, detalle, ganancia, tono } = e;
  const r = e.capa && capa ? capa : receta;
  const coge = e.seleccion ? cobertura : null;
  useEffect(() => {
    if (!fuente) return;
    // Un cálculo por fotograma como mucho: arrastrando llegan varios cambios en cada uno.
    const turno = requestAnimationFrame(() =>
      enCola(async () => {
        try {
          const foto = await (detalle ? pintarEnNucleo : muestraPintada)(fuente, r);
          if (montado.current) setCuenta(contar(foto, coge));
          if (cual !== 'histograma') {
            // Las frecuencias más finas se pierden al reducirla.
            const lado = detalle || cual === 'densidad' ? Infinity : LADO_DE_VISOR;
            const plano = await visorEnNucleo(fuente, r, lado, cual, ganancia, coge);
            if (montado.current) setImagen({ de: cual, plano });
          }
          if (montado.current) setFalla(false);
        } catch {
          if (montado.current) setFalla(true);
        }
      }),
    );
    return () => cancelAnimationFrame(turno);
  }, [fuente, r, coge, cual, detalle, ganancia, enCola, montado]);

  const con = (cambio: Partial<EstadoDeVisores>) => alCambiar({ ...e, ...cambio });
  const { sombras, luces } = cuenta ? histograma(cuenta) : { sombras: 0, luces: 0 };
  const [, canales] = CANALES[canal];
  /** De los tres a la vez, lo que se mide es la luz. */
  const medido = canales.length > 1 ? LUZ : canales[0];
  return (
    <div class="flex flex-col gap-2">
      <Lista
        rotulo={t('editor.scope')}
        ancha
        valor={cual}
        opciones={Object.entries(VISORES).map(([valor, x]) => ({ valor, rotulo: t(x) }))}
        alCambiar={(x) => con({ cual: x as typeof cual })}
      />
      {cual === 'histograma' ? (
        <>
          <Lista
            rotulo={t('editor.channel')}
            valor={canal}
            opciones={Object.entries(CANALES).map(([valor, [x]]) => ({ valor, rotulo: t(x) }))}
            alCambiar={(x) => con({ canal: x as typeof canal })}
          />
          <Barras
            canales={canales.map((n) => ({
              barras: cuenta ? enBarras(cuenta.canales[n]) : [],
              class: TINTAS[n],
            }))}
            tono={e.medidas ? tono : null}
          />
        </>
      ) : (
        <Imagen plano={imagen?.de === cual ? imagen.plano : null} cuadrada={cual === 'vector'} />
      )}
      <p role="status" class="text-text-muted min-h-4 text-xs tabular-nums">
        {falla
          ? t('editor.engineFailed')
          : cuenta
            ? t('editor.histogramClipped', { low: sombras, high: luces })
            : ''}
      </p>
      {cual === 'histograma' ? null : (
        <Deslizador
          id="editor-ganancia"
          rotulo={t('editor.scopeGain')}
          valor={ganancia}
          limites={[0, MAX_GANANCIA]}
          paso={0.1}
          neutro={1}
          escrito={`× ${formatNumber(locale, ganancia, { maximumFractionDigits: 1 })}`}
          alCambiar={(x) => con({ ganancia: x })}
        />
      )}
      <div class="flex flex-wrap gap-1">
        {capa ? (
          <Opcion puesta={e.capa} alPulsar={() => con({ capa: !e.capa })}>
            {t('editor.scopeLayer')}
          </Opcion>
        ) : null}
        {cobertura ? (
          <Opcion puesta={e.seleccion} alPulsar={() => con({ seleccion: !e.seleccion })}>
            {t('editor.scopeSelection')}
          </Opcion>
        ) : null}
        <Opcion puesta={detalle} alPulsar={() => con({ detalle: !detalle })}>
          {t('editor.scopeDetail')}
        </Opcion>
        {cual === 'histograma' ? (
          <Opcion puesta={e.medidas} alPulsar={() => con({ medidas: !e.medidas })}>
            {t('editor.stats')}
          </Opcion>
        ) : null}
      </div>
      {cual === 'histograma' && e.medidas && cuenta ? (
        <DelCanal
          {...{ t, locale, cuenta, tono }}
          canal={medido}
          alCambiar={(x) => con({ tono: x })}
        />
      ) : null}
    </div>
  );
}

/** Lo que mide un canal, y lo que hay en un tono suyo. */
function DelCanal({
  t,
  locale,
  cuenta,
  canal,
  tono,
  alCambiar,
}: {
  t: T;
  locale: Locale;
  cuenta: Cuenta;
  canal: number;
  tono: number;
  alCambiar: (tono: number) => void;
}): JSX.Element {
  const m = medir(cuenta, canal);
  const n = (v: number, decimales = 0) =>
    formatNumber(locale, v, { maximumFractionDigits: decimales });
  const filas: readonly (readonly [PhotosMessageKey, string])[] = [
    ['editor.statMean', n(m.media, 1)],
    ['editor.statDeviation', n(m.desviacion, 1)],
    ['editor.statMedian', n(m.mediana)],
    ['editor.statRange', `${n(m.minimo)}–${n(m.maximo)}`],
    ['editor.statPixels', n(cuenta.pixeles)],
  ];
  return (
    <div class="flex flex-col gap-2">
      <Cifras t={t} filas={filas} />
      <Deslizador
        id="editor-tono"
        rotulo={t('editor.statTone')}
        valor={tono}
        limites={[0, 255]}
        paso={1}
        escrito={n(tono)}
        alCambiar={alCambiar}
      />
      <Cifras
        t={t}
        filas={[
          ['editor.statThatTone', n(cuenta.canales[canal]![tono]!)],
          ['editor.statUpToTone', `${n(hastaElTono(cuenta, canal, tono), 1)} %`],
        ]}
      />
    </div>
  );
}

const Cifras = ({
  t,
  filas,
}: {
  t: T;
  filas: readonly (readonly [PhotosMessageKey, string])[];
}): JSX.Element => (
  <dl class="grid grid-cols-[1fr_auto] gap-x-3 gap-y-0.5 text-xs">
    {filas.map(([clave, valor]) => (
      <div key={clave} class="contents">
        <dt class="text-text-muted">{t(clave)}</dt>
        <dd class="text-right tabular-nums">{valor}</dd>
      </div>
    ))}
  </dl>
);

function Barras({
  canales,
  tono,
}: {
  canales: readonly { barras: readonly number[]; class: string }[];
  /** El que se señala. */
  tono: number | null;
}): JSX.Element {
  // Las puntas no cuentan para la escala: un cielo quemado dejaría lo demás en una raya.
  const tope = Math.max(1, ...canales.flatMap((c) => c.barras.slice(1, -1)));
  return (
    <svg
      aria-hidden="true"
      viewBox={`0 0 ${BARRAS} 64`}
      preserveAspectRatio="none"
      class="bg-bg-subtle text-text-muted h-20 w-full rounded-sm"
    >
      {canales.map((c) => (
        <path
          key={c.class}
          class={c.class}
          d={`M0 64${c.barras
            .map((n, i) => `V${64 - Math.min(1, n / tope) * 64}H${i + 1}`)
            .join('')}V64Z`}
        />
      ))}
      {tono === null ? null : (
        <path
          class="stroke-primary"
          vector-effect="non-scaling-stroke"
          d={`M${((tono + 0.5) * BARRAS) / 256} 0V64`}
        />
      )}
    </svg>
  );
}

function Imagen({ plano, cuadrada }: { plano: Plano | null; cuadrada: boolean }): JSX.Element {
  const lienzo = useRef<HTMLCanvasElement>(null);
  useEffect(() => {
    const c = lienzo.current;
    if (!c || !plano) return;
    [c.width, c.height] = [plano.width, plano.height];
    const img = new ImageData(plano.width, plano.height);
    img.data.set(plano.data);
    c.getContext('2d')?.putImageData(img, 0, 0);
  }, [plano]);
  return (
    // Del color del fondo de los visores: también mientras viene.
    <div class="grid place-items-center overflow-hidden rounded-sm bg-[#121214]">
      <canvas
        ref={lienzo}
        aria-hidden="true"
        class={cuadrada ? 'aspect-square w-3/5' : 'aspect-[2/1] w-full'}
      />
    </div>
  );
}
