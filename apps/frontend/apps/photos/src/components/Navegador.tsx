/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El navegador de la mesa: la foto entera en pequeño, con el trozo que se ve marcado, y las vistas
 * guardadas, que van con ella. Y la segunda vista, que la enseña a la vez de otra manera. Las dos copian
 * lo que ya está pintado en la mesa.
 */
import type { HTMLAttributes, JSX, RefObject } from 'preact';
import { useEffect, useLayoutEffect, useRef, useState } from 'preact/hooks';
import type { Locale } from '@sytue/i18n';
import { cx, Icon, IconButton, usePointerDrag, usePrompt } from '@sytue/ui';
import { MAX_VISTAS, type VistaGuardada } from '../editor/ayudas.js';
import { nombreLimpio } from '../editor/compuestas.js';
import { preciso, type Punto } from '../editor/pincelada.js';
import type { T } from '../i18n/index.js';
import { enLaFoto } from '../lib/puntero.js';
import {
  ampliada,
  DE_ENTRADA,
  deMesa,
  girada,
  loQueSeVe,
  mirandoA,
  topes,
  type Hueco,
  type Mirada,
} from '../lib/mirada.js';
import { CampoDeNumero } from './Campos.js';
import { enTantos, MenuDeZoom, TARJETA } from './MenuDeZoom.js';
import type { AyudasVivas } from './useAyudas.js';
import { useMirada, type MiradaViva } from './useMirada.js';

/** El lienzo de la mesa, y avisa cada vez que se vuelve a pintar. */
export interface LoPintado {
  lienzo: RefObject<HTMLCanvasElement | null>;
  alPintar: (hace: () => void) => () => void;
}

/** Lo que hay en la mesa, visto desde otro sitio. */
function Copia({
  de,
  vista,
  hueco,
  fondo,
  class: clase,
}: {
  de: LoPintado;
  vista: Mirada;
  hueco: Hueco | null;
  fondo?: Record<string, string> | undefined;
  class?: string;
}): JSX.Element {
  const suyo = useRef<HTMLCanvasElement>(null);
  const { lienzo, alPintar } = de;
  useLayoutEffect(() => {
    const pintar = () => {
      const [c, foto] = [suyo.current, lienzo.current];
      const g = c?.getContext('2d');
      if (!c || !g || !foto?.width) return;
      const { width, height } = c.getBoundingClientRect();
      const k = window.devicePixelRatio || 1;
      [c.width, c.height] = [Math.round(width * k), Math.round(height * k)];
      const h = hueco ?? { ancho: width, alto: height };
      const [w, a] = [h.ancho * vista.z, h.alto * vista.z];
      g.setTransform(k, 0, 0, k, c.width / 2, c.height / 2);
      g.translate(vista.x * h.ancho, vista.y * h.alto);
      g.rotate((vista.giro * Math.PI) / 180);
      g.imageSmoothingQuality = 'high';
      g.drawImage(foto, -w / 2, -a / 2, w, a);
    };
    pintar();
    return alPintar(pintar);
  }, [lienzo, alPintar, vista, hueco]);
  return <canvas ref={suyo} aria-hidden="true" class={cx('block', clase)} style={fondo} />;
}

const FLECHAS: Record<string, Punto> = {
  ArrowLeft: [-1, 0],
  ArrowRight: [1, 0],
  ArrowUp: [0, -1],
  ArrowDown: [0, 1],
};

export function Navegador({
  t,
  locale,
  v,
  a,
  de,
  forma,
  fondo,
  recta,
  alCerrar,
}: {
  t: T;
  locale: Locale;
  v: MiradaViva;
  a: AyudasVivas;
  de: LoPintado;
  /** Lo ancha que es la foto por cada uno de alto. */
  forma: number;
  fondo?: Record<string, string> | undefined;
  recta: boolean;
  alCerrar: () => void;
}): JSX.Element {
  const foto = useRef<HTMLDivElement>(null);
  const centro = deMesa(v.vista, v.hueco, [0, 0]);
  const ve = loQueSeVe(v.vista, v.hueco);
  const mirar = (p: Punto) => v.cambiar((x, h) => mirandoA(h, p, x.z, x.giro));
  const arrastre = usePointerDrag<Punto>({
    onMove: ({ data: [dx, dy] }, e) => {
      const [x, y] = enLaFoto(foto.current!, e);
      mirar([x + dx, y + dy]);
    },
  });
  const [min, max] = topes(v.hueco);
  /** De 0 a 1, para que cada paso del deslizador amplíe lo mismo. */
  const enSuSitio = Math.log(v.vista.z / min) / Math.log(max / min);
  return (
    <section
      data-tarjeta
      aria-label={t('editor.navigator')}
      class={cx(
        TARJETA,
        'right-3 bottom-14 max-h-[calc(100%-4.5rem)] w-56 overflow-y-auto pointer-coarse:bottom-18 pointer-coarse:max-h-[calc(100%-5.5rem)]',
      )}
    >
      <Cabecera t={t} rotulo={t('editor.navigator')} alCerrar={alCerrar} />
      <div class="flex flex-col gap-2 p-2">
        {/* oxlint-disable-next-line jsx-a11y/no-noninteractive-element-interactions -- se mira a otro lado con el puntero o con las flechas, y su nombre lo dice */}
        <div
          ref={foto}
          role="group"
          // oxlint-disable-next-line jsx-a11y/no-noninteractive-tabindex -- sin foco no habría forma de moverlo con el teclado
          tabIndex={0}
          aria-label={t('editor.navigatorHint')}
          class="sytue-focus-ring relative mx-auto max-w-full cursor-grab touch-none overflow-hidden active:cursor-grabbing"
          style={{ aspectRatio: String(forma), height: `min(8rem, ${13 / forma}rem)` }}
          onPointerDown={(e) => {
            const p = enLaFoto(e.currentTarget, e);
            // Fuera de lo que se ve, se va allí.
            const dentro = contiene(ve, p);
            if (!dentro) mirar(p);
            arrastre.iniciarArrastre(e, dentro ? [centro[0] - p[0], centro[1] - p[1]] : [0, 0]);
          }}
          onPointerMove={arrastre.onPointerMove}
          onPointerUp={arrastre.onPointerUp}
          onPointerCancel={arrastre.onPointerCancel}
          onLostPointerCapture={arrastre.onLostPointerCapture}
          onKeyDown={(e) => {
            const d = FLECHAS[e.key];
            if (!d) return;
            e.preventDefault();
            e.stopPropagation();
            const paso = 0.2 / v.vista.z;
            mirar([centro[0] + d[0] * paso, centro[1] + d[1] * paso]);
          }}
        >
          <Copia de={de} vista={DE_ENTRADA} hueco={null} fondo={fondo} class="h-full w-full" />
          <svg
            aria-hidden="true"
            viewBox="0 0 1 1"
            preserveAspectRatio="none"
            class="pointer-events-none absolute inset-0 h-full w-full"
          >
            {/* Lo de fuera, velado. */}
            <path
              d={`M-9-9H10V10H-9ZM${ve.map((p) => p.join(' ')).join('L')}Z`}
              fill="#000"
              fill-opacity={0.45}
              fill-rule="evenodd"
            />
            <polygon
              points={ve.map((p) => p.join(',')).join(' ')}
              fill="none"
              stroke="#fff"
              stroke-width="1.5"
              vector-effect="non-scaling-stroke"
            />
          </svg>
        </div>
        <input
          type="range"
          min={0}
          max={1}
          step="any"
          value={enSuSitio}
          aria-label={t('editor.zoom')}
          aria-valuetext={enTantos(locale, v.porCiento)}
          onInput={(e) => {
            const k = e.currentTarget.valueAsNumber;
            v.cambiar((x, h) => {
              const [m, n] = topes(h);
              return ampliada(x, h, m * (n / m) ** k);
            });
          }}
          class="sytue-focus-ring accent-primary w-full pointer-coarse:min-h-[max(44px,2.75rem)]"
        />
        <div class="grid grid-cols-2 gap-2">
          <CampoDeNumero
            rotulo={t('editor.zoomPercent')}
            valor={Math.round(v.porCiento * 10) / 10}
            min={0.1}
            alCambiar={v.aCiento}
          />
          <CampoDeNumero
            rotulo={t('editor.viewRotation')}
            valor={Math.round(v.vista.giro * 10) / 10}
            min={-180}
            max={180}
            apagado={recta}
            alCambiar={(g) => v.cambiar((x, h) => girada(x, h, g))}
          />
        </div>
        {a.deFrente ? null : <Guardadas t={t} v={v} a={a} centro={centro} />}
      </div>
    </section>
  );
}

/** ¿Está el punto dentro del rectángulo girado? */
const contiene = (esquinas: readonly Punto[], [x, y]: Punto): boolean =>
  esquinas.every(([x0, y0], i) => {
    const [x1, y1] = esquinas[(i + 1) % 4]!;
    return (x1 - x0) * (y - y0) - (y1 - y0) * (x - x0) >= 0;
  });

export function Cabecera({
  t,
  rotulo,
  alCerrar,
  children,
  ...resto
}: {
  t: T;
  rotulo: string;
  alCerrar: () => void;
} & HTMLAttributes<HTMLDivElement>): JSX.Element {
  return (
    <div
      {...resto}
      class="border-border-subtle flex shrink-0 items-center justify-between border-b py-0.5 pr-1 pl-2.5"
    >
      <h2 class="text-xs font-semibold">{rotulo}</h2>
      {children}
      <IconButton size="sm" label={t('viewer.close')} onClick={alCerrar}>
        <Icon name="close" size={14} />
      </IconButton>
    </div>
  );
}

/** Los sitios de la foto a los que se quiere volver. */
function Guardadas({
  t,
  v,
  a,
  centro,
}: {
  t: T;
  v: MiradaViva;
  a: AyudasVivas;
  centro: Punto;
}): JSX.Element {
  const { preguntar, dialogo } = usePrompt();
  const [cual, setCual] = useState(-1);
  const { vistas = [] } = a.ayudas;
  const cambiar = (como: (x: readonly VistaGuardada[]) => readonly VistaGuardada[]) =>
    a.con((x) => ({ ...x, vistas: como(x.vistas ?? []) }));
  const pedir = async (nombre: string): Promise<string> =>
    nombreLimpio(
      (await preguntar({
        titulo: t('editor.savedViews'),
        mensaje: t('editor.viewName'),
        valor: nombre,
        permitirVacio: false,
      })) ?? '',
    );
  const ir = (i: number) => {
    const { x, y, z, giro } = vistas[i]!.params;
    setCual(i);
    v.cambiar((_, h) => mirandoA(h, [x, y], z, giro));
  };
  const seguir = (d: number) => () => {
    const n = vistas.length;
    ir(vistas[cual] ? (cual + d + n) % n : d > 0 ? 0 : n - 1);
  };
  return (
    <div role="group" aria-label={t('editor.savedViews')} class="flex flex-col gap-1">
      <div class="flex items-center">
        <h3 class="text-text-muted min-w-0 flex-1 truncate text-xs font-medium">
          {t('editor.savedViews')}
        </h3>
        {vistas.length > 1 ? (
          <>
            <IconButton size="sm" label={t('editor.previousView')} onClick={seguir(-1)}>
              <Icon name="chevronLeft" size={14} />
            </IconButton>
            <IconButton size="sm" label={t('editor.nextView')} onClick={seguir(1)}>
              <Icon name="chevronRight" size={14} />
            </IconButton>
          </>
        ) : null}
        <IconButton
          size="sm"
          label={t('editor.saveView')}
          disabled={vistas.length >= MAX_VISTAS}
          onClick={() => {
            const { z, giro } = v.vista;
            const [x, y] = centro.map((p) => preciso(Math.min(1, Math.max(0, p)))) as [
              number,
              number,
            ];
            void pedir(t('editor.viewN', { n: vistas.length + 1 })).then((nombre) => {
              if (!nombre) return;
              setCual(vistas.length);
              cambiar((s) => [
                ...s,
                { nombre, params: { x, y, z: preciso(z), giro: preciso(giro) } },
              ]);
            });
          }}
        >
          <Icon name="plus" size={14} />
        </IconButton>
      </div>
      {vistas.length > 0 ? (
        <ul class="flex flex-col">
          {vistas.map(({ nombre }, i) => (
            <li key={`${i}-${nombre}`} class="flex items-center">
              <button
                type="button"
                aria-current={i === cual ? 'true' : undefined}
                onClick={() => ir(i)}
                class={cx(
                  'sytue-focus-ring hover:bg-bg-subtle min-w-0 flex-1 truncate rounded-sm px-1.5 py-1 text-left text-xs pointer-coarse:min-h-[max(44px,2.75rem)]',
                  i === cual && 'text-primary-text font-medium',
                )}
              >
                {nombre}
              </button>
              <IconButton
                size="sm"
                label={t('editor.renameNamed', { name: nombre })}
                onClick={() =>
                  void pedir(nombre).then((nuevo) => {
                    if (nuevo) cambiar((s) => s.with(i, { ...s[i]!, nombre: nuevo }));
                  })
                }
              >
                <Icon name="pen" size={14} />
              </IconButton>
              <IconButton
                size="sm"
                label={t('editor.removeNamed', { name: nombre })}
                onClick={() => {
                  setCual(-1);
                  cambiar((s) => s.toSpliced(i, 1));
                }}
              >
                <Icon name="close" size={14} />
              </IconButton>
            </li>
          ))}
        </ul>
      ) : null}
      {dialogo}
    </div>
  );
}

/** La misma foto en otra ventana dentro de la mesa, con su propio zoom: para retocar de cerca y ver el conjunto. */
export function SegundaVista({
  t,
  locale,
  de,
  talla,
  lado,
  ppp,
  fondo,
  alMirar,
  alCerrar,
}: {
  t: T;
  locale: Locale;
  de: LoPintado;
  talla: readonly [number, number];
  lado: number;
  ppp: number;
  fondo?: Record<string, string> | undefined;
  /** Lo que ocupa en ella cada píxel de la foto: puede necesitar más detalle que la mesa. */
  alMirar: (alPixel: number) => void;
  alCerrar: () => void;
}): JSX.Element {
  const v = useMirada({ lado, forma: talla[0] / talla[1] });
  const alPixel = v.hueco.ancho > 1 ? v.alPixel : 0;
  useEffect(() => alMirar(alPixel), [alMirar, alPixel]);
  useEffect(() => () => alMirar(0), [alMirar]);
  const [corrido, setCorrido] = useState<Punto>([0, 0]);
  const arrastre = usePointerDrag<Punto>({
    onMove: ({ data: [x, y], dxRaw, dyRaw }) => setCorrido([x + dxRaw, y + dyRaw]),
  });
  return (
    <section
      data-tarjeta
      aria-label={t('editor.secondView')}
      class={cx(
        TARJETA,
        'top-8 left-8 h-60 max-h-[90%] min-h-32 w-72 max-w-[90%] min-w-48 resize overflow-hidden',
      )}
      style={{ transform: `translate(${corrido[0]}px, ${corrido[1]}px)` }}
    >
      <Cabecera
        t={t}
        rotulo={t('editor.secondView')}
        alCerrar={alCerrar}
        onPointerDown={(e) => {
          if ((e.target as Element).closest('button')) return;
          arrastre.iniciarArrastre(e, corrido);
        }}
        onPointerMove={arrastre.onPointerMove}
        onPointerUp={arrastre.onPointerUp}
        onPointerCancel={arrastre.onPointerCancel}
        onLostPointerCapture={arrastre.onLostPointerCapture}
      >
        <span class="ml-auto flex items-center">
          <MenuDeZoom {...{ t, locale, v, ppp }} alAcercar={[]} recta={false} />
        </span>
      </Cabecera>
      <div
        ref={v.escenario}
        class="bg-bg-subtle relative min-h-0 flex-1 cursor-grab touch-none overflow-hidden active:cursor-grabbing"
        {...v.gestos}
      >
        <div class="[container-type:size] absolute inset-0 grid place-items-center">
          <div ref={v.refHueco} style={encajadaEn(talla, 100)} />
        </div>
        <Copia
          de={de}
          vista={v.vista}
          hueco={v.hueco}
          fondo={fondo}
          class="absolute inset-0 h-full w-full"
        />
      </div>
    </section>
  );
}

/** Lo que mide la foto encajada en su sitio, por CSS y sin esperar a medir nada. */
export const encajadaEn = ([w, h]: readonly [number, number], parte: number) => ({
  width: `min(${parte}cqw, ${(parte * w) / h}cqh, ${w}px)`,
  aspectRatio: `${w} / ${h}`,
});
