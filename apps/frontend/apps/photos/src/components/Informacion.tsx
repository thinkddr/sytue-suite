/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La tarjeta de información de la mesa: qué color hay bajo el puntero y en las muestras puestas en la
 * foto, por dónde va, cuánto se ha andado desde donde se pulsó, y qué es lo que se edita. Los colores son
 * los de lo que se ve, ya pintado.
 */
import type { JSX, RefObject } from 'preact';
import { useEffect, useMemo, useRef, useState } from 'preact/hooks';
import { formatNumber, type Locale } from '@sytue/i18n';
import { cx, formatBytes, Icon, IconButton, Select } from '@sytue/ui';
import type { RGB } from '../editor/color.js';
import { entrePuntos } from '../editor/medir.js';
import type { Punto } from '../editor/pincelada.js';
import { canonica, type Receta } from '../editor/receta.js';
import { enPalabras, MODELOS, nombreDeModelo, valoresDe } from '../editor/valores.js';
import type { T } from '../i18n/index.js';
import { deMesa } from '../lib/mirada.js';
import { enLaFoto } from '../lib/puntero.js';
import { decirGrados, decirLargo } from './medida.js';
import { TARJETA } from './MenuDeZoom.js';
import { Cabecera, type LoPintado } from './Navegador.js';
import type { AyudasVivas } from './useAyudas.js';
import type { MiradaViva } from './useMirada.js';
import type { MuestrasVivas } from './useMuestras.js';

type Color = RGB | null;

const fuera = ([x, y]: Punto): boolean => !(x >= 0 && y >= 0 && x < 1 && y < 1);

/** Lee de una vez los colores de esos sitios de lo pintado; donde no hay foto, ninguno. */
function leerDe(sonda: HTMLCanvasElement, foto: HTMLCanvasElement, sitios: readonly Punto[]) {
  // Uno por píxel de la sonda: cada lectura es ir y volver a la tarjeta gráfica.
  sonda.width = Math.max(1, sitios.length);
  sonda.height = 1;
  const g = sonda.getContext('2d', { willReadFrequently: true });
  if (!g || !foto.width) return sitios.map((): Color => null);
  g.imageSmoothingEnabled = false;
  sitios.forEach((p, i) => {
    if (fuera(p)) return;
    const [x, y] = [Math.floor(p[0] * foto.width), Math.floor(p[1] * foto.height)];
    g.drawImage(foto, x, y, 1, 1, i, 0, 1, 1);
  });
  const { data } = g.getImageData(0, 0, sonda.width, 1);
  return sitios.map((p, i): Color => {
    const [r, v, a, tapa] = data.subarray(4 * i, 4 * i + 4);
    return fuera(p) || !tapa ? null : [r!, v!, a!];
  });
}

export function Informacion({
  t,
  locale,
  v,
  a,
  s,
  de,
  caja,
  ppp,
  receta,
  alCerrar,
}: {
  t: T;
  locale: Locale;
  v: MiradaViva;
  a: AyudasVivas;
  s: MuestrasVivas;
  de: LoPintado;
  /** Lo que ocupa la foto en la mesa. */
  caja: RefObject<HTMLElement | null>;
  ppp: number;
  receta: Receta;
  alCerrar: () => void;
}): JSX.Element {
  const { en, desde } = usePuntero(v, caja);
  const { lienzo, alPintar } = de;
  const [colores, setColores] = useState<readonly Color[]>([]);
  const sonda = useRef<HTMLCanvasElement | null>(null);
  const sitios = [...(en ? [en] : [[-1, -1] as const]), ...s.todas.map((x) => x.en)];
  const clave = sitios.join(' ');
  useEffect(() => {
    const leer = () => {
      if (!lienzo.current) return;
      sonda.current ??= document.createElement('canvas');
      setColores(leerDe(sonda.current, lienzo.current, sitios));
    };
    leer();
    return alPintar(leer);
    // eslint-disable-next-line react-hooks/exhaustive-deps -- los sitios, por lo que valen
  }, [lienzo, alPintar, clave]);
  const pesa = useMemo(() => new TextEncoder().encode(canonica(receta)).length, [receta]);

  const [w, h] = a.hoja;
  const { origenx = 0, origeny = 0 } = a.q;
  const largo = (px: number, eje?: 0 | 1) => decirLargo(locale, a, px, eje);
  const donde = ([x, y]: Punto) =>
    `X ${largo((x - origenx) * w, 0)} · Y ${largo((y - origeny) * h, 1)}`;
  const enPx = ([x, y]: Punto): Punto => [x * w, y * h];
  const andado = en &&
    desde && {
      dx: (en[0] - desde[0]) * w,
      dy: (en[1] - desde[1]) * h,
      ...entrePuntos(enPx(desde), enPx(en)),
    };
  const { modelo } = a.prefs;
  return (
    <section
      data-tarjeta
      aria-label={t('viewer.info')}
      class={cx(
        TARJETA,
        // Arrastrando por la mesa se pasa por encima.
        'bottom-14 left-3 max-h-[calc(100%-4.5rem)] w-60 overflow-y-auto select-none pointer-coarse:bottom-18 pointer-coarse:max-h-[calc(100%-5.5rem)] pointer-coarse:w-66',
      )}
    >
      <Cabecera t={t} rotulo={t('viewer.info')} alCerrar={alCerrar}>
        <IconButton
          size="sm"
          class="ml-auto"
          label={t('editor.addSample')}
          disabled={!s.caben}
          onClick={() => s.poner(deMesa(v.vista, v.hueco, [0, 0]), modelo)}
        >
          <Icon name="plus" size={14} />
        </IconButton>
      </Cabecera>
      <div class="flex flex-col gap-2 p-2 text-xs">
        <Dicho
          {...{ t, locale, modelo }}
          nombre={t('editor.samplePointer')}
          color={colores[0] ?? null}
          alDecir={(m) => a.cambiarPrefs((p) => ({ ...p, modelo: m }))}
        >
          {en ? donde(en) : '—'}
        </Dicho>
        {andado ? (
          <p class="text-text-muted tabular-nums">
            <span class="sr-only">{t('editor.infoDragged')}: </span>
            {`↔ ${largo(Math.abs(andado.dx), 0)} · ↕ ${largo(Math.abs(andado.dy), 1)}`}
            <br />
            {`⤢ ${largo(andado.largo)} · ${decirGrados(locale, andado.grados)}`}
          </p>
        ) : null}
        {s.todas.map(({ en: suyo, modelo: m }, i) => (
          <Dicho
            key={i}
            {...{ t, locale }}
            modelo={m}
            nombre={t('editor.sampleN', { n: i + 1 })}
            color={colores[i + 1] ?? null}
            alDecir={(x) => s.decir(i, x)}
            alQuitar={() => s.quitar(i)}
          >
            {donde(suyo)}
          </Dicho>
        ))}
        <dl class="border-border-subtle text-text-muted grid grid-cols-[auto_1fr] gap-x-2 gap-y-0.5 border-t pt-2 tabular-nums">
          <dt>{t('editor.infoPhoto')}</dt>
          <dd class="text-right">
            {`${formatNumber(locale, w)} × ${formatNumber(locale, h)} px · ${t(
              'viewer.infoMegapixels',
              { count: formatNumber(locale, (w * h) / 1e6, { maximumFractionDigits: 1 }) },
            )}`}
          </dd>
          <dt>{t('editor.resolution')}</dt>
          <dd class="text-right">{formatNumber(locale, ppp, { maximumFractionDigits: 1 })}</dd>
          <dt>{t('editor.infoEdit')}</dt>
          <dd class="text-right">{formatBytes(locale, pesa)}</dd>
          <dd class="col-span-2 min-w-0">{t('editor.infoFormat')}</dd>
        </dl>
      </div>
    </section>
  );
}

/** Un color, con su nombre, cómo se dice y de dónde es. */
function Dicho({
  t,
  locale,
  nombre,
  color,
  modelo,
  alDecir,
  alQuitar,
  children,
}: {
  t: T;
  locale: Locale;
  nombre: string;
  color: Color;
  modelo: number;
  alDecir: (modelo: number) => void;
  alQuitar?: () => void;
  children: string;
}): JSX.Element {
  return (
    <div role="group" aria-label={nombre} class="flex flex-col gap-0.5">
      <div class="flex items-center gap-1.5">
        <span
          aria-hidden="true"
          class="border-border size-4 shrink-0 rounded-sm border"
          style={color ? { background: `rgb(${color.join(' ')})` } : undefined}
        />
        <span class="min-w-0 flex-1 truncate font-medium">{nombre}</span>
        <Select
          size="sm"
          class="w-24 shrink-0"
          aria-label={t('editor.sampleFormat', { name: nombre })}
          value={String(modelo)}
          onChange={(e) => alDecir(Number(e.currentTarget.value))}
        >
          {MODELOS.map((m, i) => (
            <option key={m} value={String(i)}>
              {nombreDeModelo(t, m)}
            </option>
          ))}
        </Select>
        {alQuitar ? (
          <IconButton
            size="sm"
            label={t('editor.removeNamed', { name: nombre })}
            onClick={alQuitar}
          >
            <Icon name="close" size={14} />
          </IconButton>
        ) : null}
      </div>
      <span class="tabular-nums">{color ? enPalabras(locale, valoresDe(modelo, color)) : '—'}</span>
      <span class="text-text-muted tabular-nums">{children}</span>
    </div>
  );
}

/** Dónde está el puntero, en partes de la foto, y dónde se pulsó, si se está arrastrando. */
function usePuntero(v: MiradaViva, caja: RefObject<HTMLElement | null>) {
  const [donde, setDonde] = useState<{ en: Punto | null; desde: Punto | null }>({
    en: null,
    desde: null,
  });
  const { escenario } = v;
  useEffect(() => {
    const el = escenario.current;
    const seguir = (e: PointerEvent) => {
      const foto = caja.current;
      if (!foto || !e.isPrimary) return;
      const enTarjeta = (e.target as Element).closest('[data-tarjeta]') !== null;
      const en = enLaFoto(foto, e);
      setDonde(({ desde }) => {
        if (e.type === 'pointerdown')
          return { en: enTarjeta ? null : en, desde: enTarjeta ? null : en };
        if (e.type === 'pointerup') return { en: enTarjeta ? null : en, desde: null };
        // Llevando algo por encima de una tarjeta, se sigue llevando.
        return { en: enTarjeta && !desde ? null : en, desde };
      });
    };
    const salir = () => setDonde((d) => (d.desde ? d : { en: null, desde: null }));
    const cuando = ['pointermove', 'pointerdown', 'pointerup'] as const;
    // Antes que las herramientas, que se quedan con lo suyo.
    cuando.forEach((x) => el.addEventListener(x, seguir, true));
    el.addEventListener('pointerleave', salir);
    return () => {
      cuando.forEach((x) => el.removeEventListener(x, seguir, true));
      el.removeEventListener('pointerleave', salir);
    };
  }, [escenario, caja]);
  return donde;
}

const FLECHAS: Record<string, Punto> = {
  ArrowLeft: [-1, 0],
  ArrowRight: [1, 0],
  ArrowUp: [0, -1],
  ArrowDown: [0, 1],
};

/** Las muestras, con su número, en su sitio de la foto. */
export function MuestrasALaVista({
  t,
  a,
  s,
  sueltas,
}: {
  t: T;
  a: AyudasVivas;
  s: MuestrasVivas;
  /** Se pueden coger. */
  sueltas: boolean;
}): JSX.Element {
  return (
    <>
      {s.todas.map(({ en }, i) => (
        <button
          key={i}
          type="button"
          tabIndex={sueltas ? 0 : -1}
          aria-label={t('editor.sampleN', { n: i + 1 })}
          class={cx(
            'sytue-focus-ring group absolute z-10 size-6 -translate-1/2 touch-none rounded-full pointer-coarse:size-11',
            sueltas ? 'cursor-move' : 'pointer-events-none',
          )}
          // Derecho, aunque la foto esté girada.
          style={{
            left: `${en[0] * 100}%`,
            top: `${en[1] * 100}%`,
            rotate: 'calc(-1 * var(--giro, 0deg))',
          }}
          onPointerDown={(e) => s.alCoger(e, i)}
          {...s.gestos}
          onKeyDown={(e) => {
            const d = FLECHAS[e.key];
            if (d) {
              const n = e.shiftKey ? 10 : 1;
              const [w, h] = a.hoja;
              s.mover(i, [en[0] + (n * d[0]) / w, en[1] + (n * d[1]) / h], `muestra:${i}`);
            } else if (e.key === 'Delete' || e.key === 'Backspace') s.quitar(i);
            else return;
            e.preventDefault();
            e.stopPropagation();
          }}
        >
          <span
            aria-hidden="true"
            class="absolute top-1/2 left-1/2 size-3 -translate-1/2 rounded-full border border-white shadow-[0_0_0_1px_#000]"
          />
          <span
            aria-hidden="true"
            class="absolute top-1/2 left-1/2 ml-2 -translate-y-full rounded-sm bg-black/70 px-1 text-[10px] leading-3.5 font-medium text-white tabular-nums"
          >
            {i + 1}
          </span>
        </button>
      ))}
    </>
  );
}
