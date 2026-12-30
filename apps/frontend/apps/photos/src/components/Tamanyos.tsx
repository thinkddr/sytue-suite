/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los dos diálogos de tamaño: el de la imagen, que cambia cuántos píxeles tiene, y el del lienzo, que
 * le pone sitio alrededor o se lo quita. Fyne lleva los mismos (`tamanyos.go`).
 */
import type { ComponentChildren, JSX } from 'preact';
import { useId, useState } from 'preact/hooks';
import { formatNumber, type Locale } from '@sytue/i18n';
import { Button, cx, Modal } from '@sytue/ui';
import {
  cabeEnUnMarco,
  DE_DIBUJO,
  LANCZOS,
  MAX_LADO_DEL_MARCO,
  MAX_PIXELES_DEL_MARCO,
  REMUESTREOS,
} from '../editor/lienzo.js';
import {
  anclada,
  enPixeles,
  enUnidad,
  esDeImprimir,
  PPP_DE_OFICIO,
  UNIDADES,
  type Unidad,
} from '../editor/medidas.js';
import type { T } from '../i18n/index.js';
import { CampoDeColor, CampoDeNumero, Lista, Opcion, type Color } from './Campos.js';
import type { MarcoVivo } from './useMarco.js';

export const ROTULO_REMUESTREO = {
  vecino: 'editor.resNearest',
  bilineal: 'editor.resBilinear',
  bicubico: 'editor.resBicubic',
  lanczos: 'editor.resLanczos',
  lanczosredondo: 'editor.resLanczosRound',
  xbr: 'editor.resXbr',
  epx: 'editor.resEpx',
} as const satisfies Record<(typeof REMUESTREOS)[number], string>;

/** De arriba abajo y de izquierda a derecha. */
export const ANCLAS = [
  'editor.anchorNW',
  'editor.anchorN',
  'editor.anchorNE',
  'editor.anchorW',
  'editor.fxCenter',
  'editor.anchorE',
  'editor.anchorSW',
  'editor.anchorS',
  'editor.anchorSE',
] as const;

/** Lo que mide algo, escrito. */
export const enPor = (locale: Locale, w: number, h: number): string =>
  `${formatNumber(locale, w)} × ${formatNumber(locale, h)}`;

/** En qué se escriben las medidas. */
export function Unidades({
  t,
  valor,
  sin = [],
  alCambiar,
}: {
  t: T;
  valor: Unidad;
  /** Las que aquí no valen. */
  sin?: readonly Unidad[];
  alCambiar: (u: Unidad) => void;
}): JSX.Element {
  return (
    <Lista
      rotulo={t('editor.unit')}
      valor={valor}
      opciones={UNIDADES.filter((u) => !sin.includes(u)).map((u) => ({ valor: u, rotulo: u }))}
      alCambiar={(u) => alCambiar(u as Unidad)}
    />
  );
}

/** El ancho y el alto, en una unidad. */
export function Lados({
  t,
  mide: [w, h],
  todo,
  unidad,
  ppp,
  apagados = false,
  alCambiar,
}: {
  t: T;
  mide: readonly [number, number];
  /** Lo que es el cien por cien. */
  todo: readonly [number, number];
  unidad: Unidad;
  ppp: number;
  apagados?: boolean;
  /** El lado que se ha escrito, en píxeles sin redondear. */
  alCambiar: (lado: 'w' | 'h', px: number) => void;
}): JSX.Element {
  const campo = (lado: 'w' | 'h', px: number, suyo: number) => (
    <CampoDeNumero
      rotulo={t(lado === 'w' ? 'editor.width' : 'editor.height')}
      valor={enUnidad(px, unidad, suyo, ppp)}
      apagado={apagados}
      alCambiar={(v) => alCambiar(lado, enPixeles(v, unidad, suyo, ppp))}
    />
  );
  return (
    <div class="grid grid-cols-2 gap-2">
      {campo('w', w, todo[0])}
      {campo('h', h, todo[1])}
    </div>
  );
}

export function Dialogo({
  t,
  titulo,
  vale,
  alAplicar,
  alCerrar,
  children,
}: {
  t: T;
  titulo: string;
  vale: boolean;
  alAplicar: () => void;
  alCerrar: () => void;
  children: ComponentChildren;
}): JSX.Element {
  const id = useId();
  return (
    <Modal
      open
      onClose={alCerrar}
      title={titulo}
      size="sm"
      footer={
        <>
          <Button variant="secondary" onClick={alCerrar}>
            {t('editor.cropCancel')}
          </Button>
          <Button type="submit" form={id} disabled={!vale}>
            {t('editor.apply')}
          </Button>
        </>
      }
    >
      <form
        id={id}
        class="flex flex-col gap-3"
        onSubmit={(e) => {
          e.preventDefault();
          if (!vale) return;
          alAplicar();
          alCerrar();
        }}
      >
        {children}
      </form>
    </Modal>
  );
}

/** Lo que mide y lo que medirá, y si no cabe. */
function Cambio({
  t,
  locale,
  de,
  a,
}: {
  t: T;
  locale: Locale;
  de: readonly [number, number];
  a: readonly [number, number];
}): JSX.Element {
  return cabeEnUnMarco(...a) ? (
    <p role="status" class="text-text-muted text-xs tabular-nums">
      {t('editor.sizeChange', { from: enPor(locale, ...de), to: enPor(locale, ...a) })}
    </p>
  ) : (
    <NoCabe t={t} locale={locale} />
  );
}

/** Lo más que puede medir una foto, cuando se ha pedido de más. */
export function NoCabe({ t, locale }: { t: T; locale: Locale }): JSX.Element {
  return (
    <p role="alert" class="text-danger-text text-xs">
      {t('editor.sizeTooBig', {
        side: formatNumber(locale, MAX_LADO_DEL_MARCO),
        millions: formatNumber(locale, MAX_PIXELES_DEL_MARCO / 1e6),
      })}
    </p>
  );
}

const pixeles = (v: number): number => Math.max(1, Math.round(v));

export function DialogoDeTamanyo({
  t,
  locale,
  marco: { mide, ppp: suyos, cambiar },
  alCerrar,
}: {
  t: T;
  locale: Locale;
  marco: MarcoVivo;
  alCerrar: () => void;
}): JSX.Element {
  const [ancho, alto] = mide;
  const [a, setA] = useState(mide);
  const [unidad, setUnidad] = useState<Unidad>('px');
  const [ppp, setPPP] = useState(suyos || PPP_DE_OFICIO);
  const [fija, setFija] = useState(true);
  const [remuestrear, setRemuestrear] = useState(true);
  const [modo, setModo] = useState(LANCZOS);
  const deDibujo = remuestrear && modo >= DE_DIBUJO;

  const escrito = (lado: 'w' | 'h', px: number) => {
    if (!remuestrear) {
      // Los píxeles son los que son: medir otra cosa al imprimir es apretarlos más o menos.
      const era = lado === 'w' ? ancho : alto;
      setPPP(Math.min(9600, Math.max(1, (era * ppp) / px)));
    } else if (fija) {
      setA(
        lado === 'w'
          ? [pixeles(px), pixeles((px * alto) / ancho)]
          : [pixeles((px * ancho) / alto), pixeles(px)],
      );
    } else setA(lado === 'w' ? [pixeles(px), a[1]] : [a[0], pixeles(px)]);
  };
  // Se dice a cuántos se imprime si se ha tocado, o si la medida es de papel.
  const conPPP = ppp !== (suyos || PPP_DE_OFICIO) || esDeImprimir(unidad) ? ppp : 0;
  const cambia = a[0] !== ancho || a[1] !== alto || (conPPP !== 0 && conPPP !== suyos);
  return (
    <Dialogo
      t={t}
      titulo={t('editor.imageSize')}
      vale={cambia && cabeEnUnMarco(...a)}
      alCerrar={alCerrar}
      alAplicar={() => cambiar([{ que: 'tamanyo', ancho: a[0], alto: a[1], modo, ppp: conPPP }])}
    >
      <Lados
        t={t}
        mide={a}
        todo={mide}
        unidad={unidad}
        ppp={ppp}
        apagados={deDibujo}
        alCambiar={escrito}
      />
      {deDibujo ? (
        <div class="flex flex-wrap gap-1" role="group" aria-label={t('editor.enlarge')}>
          {[2, 3, 4].map((k) => (
            <Opcion
              key={k}
              puesta={a[0] === k * ancho}
              alPulsar={() => setA([k * ancho, k * alto])}
            >
              × {k}
            </Opcion>
          ))}
        </div>
      ) : null}
      <Unidades t={t} valor={unidad} sin={remuestrear ? [] : ['px', '%']} alCambiar={setUnidad} />
      <CampoDeNumero
        rotulo={t('editor.resolution')}
        valor={Math.round(ppp * 100) / 100}
        max={9600}
        alCambiar={(v) => {
          // En centímetros, lo que se ha pedido es la hoja: cambian los píxeles.
          if (remuestrear && !deDibujo && esDeImprimir(unidad)) {
            setA([pixeles((a[0] * v) / ppp), pixeles((a[1] * v) / ppp)]);
          }
          setPPP(v);
        }}
      />
      <div class="flex flex-wrap gap-1">
        {remuestrear && !deDibujo ? (
          <Opcion puesta={fija} alPulsar={() => setFija(!fija)}>
            {t('editor.keepRatio')}
          </Opcion>
        ) : null}
        <Opcion
          puesta={remuestrear}
          alPulsar={() => {
            setRemuestrear(!remuestrear);
            setA(mide);
            if (remuestrear && !esDeImprimir(unidad)) setUnidad('cm');
          }}
        >
          {t('editor.resample')}
        </Opcion>
      </div>
      {remuestrear ? (
        <Lista
          rotulo={t('editor.resampleMethod')}
          valor={String(modo)}
          opciones={REMUESTREOS.map((id, i) => ({
            valor: String(i),
            rotulo: t(ROTULO_REMUESTREO[id]),
          }))}
          alCambiar={(x) => {
            const n = Number(x);
            setModo(n);
            // Un dibujo a píxeles crece por veces enteras: del que hay no vale nada.
            if (n >= DE_DIBUJO) setA([2 * ancho, 2 * alto]);
            else if (deDibujo) setA(mide);
          }}
        />
      ) : (
        <p class="text-text-muted text-xs">{t('editor.resampleHint')}</p>
      )}
      <Cambio t={t} locale={locale} de={mide} a={a} />
    </Dialogo>
  );
}

/** El punto que no se mueve al cambiar lo que mide algo: columna y fila, de 0 a 2. */
export function RejillaDeAnclas({
  t,
  ancla,
  alElegir,
}: {
  t: T;
  ancla: readonly [number, number];
  alElegir: (ancla: readonly [number, number]) => void;
}): JSX.Element {
  return (
    <div class="flex items-start justify-between gap-2 text-sm">
      <span>{t('editor.anchor')}</span>
      <div
        role="group"
        aria-label={t('editor.anchor')}
        class="border-border grid grid-cols-3 gap-0.5 rounded-sm border p-0.5"
      >
        {ANCLAS.map((rotulo, i) => {
          const suya = ancla[0] === i % 3 && ancla[1] === Math.floor(i / 3);
          return (
            <button
              key={rotulo}
              type="button"
              aria-label={t(rotulo)}
              title={t(rotulo)}
              aria-pressed={suya}
              onClick={() => alElegir([i % 3, Math.floor(i / 3)])}
              class={cx(
                'sytue-focus-ring grid size-7 place-items-center rounded-sm pointer-coarse:size-[max(44px,2.75rem)]',
                suya ? 'bg-selected' : 'hover:bg-bg-subtle',
              )}
            >
              <span
                class={cx('rounded-sm', suya ? 'bg-primary size-3.5' : 'bg-border-strong size-1.5')}
              />
            </button>
          );
        })}
      </div>
    </div>
  );
}

export function DialogoDeLienzo({
  t,
  locale,
  marco: { mide, ppp: suyos, cambiar },
  alCerrar,
}: {
  t: T;
  locale: Locale;
  marco: MarcoVivo;
  alCerrar: () => void;
}): JSX.Element {
  const [a, setA] = useState(mide);
  const [unidad, setUnidad] = useState<Unidad>('px');
  const [ancla, setAncla] = useState<readonly [number, number]>([1, 1]);
  const [relleno, setRelleno] = useState<Color | null>(null);
  const crece = a[0] > mide[0] || a[1] > mide[1];
  return (
    <Dialogo
      t={t}
      titulo={t('editor.canvasSize')}
      vale={(a[0] !== mide[0] || a[1] !== mide[1]) && cabeEnUnMarco(...a)}
      alCerrar={alCerrar}
      alAplicar={() => {
        const v = anclada(mide, a, ancla);
        cambiar([
          {
            que: 'ventana',
            x: v.x,
            y: v.y,
            ancho: v.w,
            alto: v.h,
            ...(relleno ? { relleno: [...relleno] } : {}),
          },
        ]);
      }}
    >
      <Lados
        t={t}
        mide={a}
        todo={mide}
        unidad={unidad}
        ppp={suyos || PPP_DE_OFICIO}
        alCambiar={(lado, px) =>
          setA((v) => (lado === 'w' ? [pixeles(px), v[1]] : [v[0], pixeles(px)]))
        }
      />
      <Unidades t={t} valor={unidad} alCambiar={setUnidad} />
      <RejillaDeAnclas t={t} ancla={ancla} alElegir={setAncla} />
      {crece ? (
        <>
          <div class="flex flex-wrap items-center justify-between gap-2 text-sm">
            <span>{t('editor.newArea')}</span>
            <div class="flex flex-wrap gap-1" role="group" aria-label={t('editor.newArea')}>
              <Opcion puesta={!relleno} alPulsar={() => setRelleno(null)}>
                {t('editor.newAreaClear')}
              </Opcion>
              <Opcion puesta={!!relleno} alPulsar={() => setRelleno((c) => c ?? [1, 1, 1])}>
                {t('editor.newAreaColor')}
              </Opcion>
            </div>
          </div>
          {relleno ? (
            <CampoDeColor rotulo={t('editor.color')} valor={relleno} alCambiar={setRelleno} />
          ) : null}
        </>
      ) : null}
      <Cambio t={t} locale={locale} de={mide} a={a} />
    </Dialogo>
  );
}
