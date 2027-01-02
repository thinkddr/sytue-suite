/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La página como saldrá de la imprenta, encima de su dibujo, y su parte del panel «Imprenta»: qué
 * tintas se ven, dónde hay demasiada y cuánta hay en un punto. Nada se guarda. Fyne:
 * `tintaspuestas.go`.
 */
import { Checkbox, Spinner, useConsulta, useUltimo } from '@sytue/ui';
import { useEffect, useLayoutEffect, useMemo, useRef, useState } from 'preact/hooks';
import type { DocsT } from '../i18n';
import type { Pagina } from './api';
import { CAMPO, Casilla, Etiquetado } from './camposDeDialogo';
import { mensajeDeError } from './errores';
import { Franja } from './Franja';
import { DE_PROCESO } from './imprenta';
import {
  cargaDeTinta,
  componerTintas,
  tintasEn,
  type PaginaEnTintas,
  type Plancha,
} from './tintas';
import {
  hojaDe,
  SIN_TINTAS,
  useTintas,
  type EstadoDeTintas,
  type PuntoDePagina,
  type TintasALaVista,
} from './vistaEnTintas';

const nombreDe = (tinta: string, t: DocsT): string =>
  DE_PROCESO[tinta] ? t(DE_PROCESO[tinta][0]) : tinta;

const indices = (p: PaginaEnTintas, quitadas: ReadonlySet<string>): Set<number> =>
  new Set(p.planchas.flatMap((x, k) => (quitadas.has(x.nombre) ? [k] : [])));

/** Del sitio en la hoja como se ve, girada con la vista, al suyo en la página. */
function sinGiro(x: number, y: number, giro: number): [number, number] {
  if (giro === 90) return [y, 1 - x];
  if (giro === 180) return [1 - x, 1 - y];
  if (giro === 270) return [1 - y, x];
  return [x, y];
}

const acotar = (n: number): number => Math.min(0.9999, Math.max(0, n));

/** Lo que hay en un punto: de cada tinta, por su nombre, y lo que suman las que se ven. */
function medir(e: EstadoDeTintas, punto: PuntoDePagina | null) {
  const p = punto && hojaDe(e, punto.pagina)?.tintas;
  const cuanto = p && tintasEn(p, punto.x * p.ancho, punto.y * p.alto);
  if (!cuanto) return null;
  const quitadas = indices(p, e.quitadas);
  return {
    porTinta: new Map(p.planchas.map((x, k) => [x.nombre, cuanto[k]!])),
    suma: cuanto.reduce((s, n, k) => (quitadas.has(k) ? s : s + n), 0),
  };
}

const porciento = (locale: string, cifras = 0) => {
  const f = new Intl.NumberFormat(locale, { style: 'percent', maximumFractionDigits: cifras });
  return (n: number) => f.format(n / 100);
};

/** Lo que se mide en el punto que se deja puesto, dicho seguido: las que ponen algo y su suma. */
function useLectura(tintas: TintasALaVista, locale: string, t: DocsT): string {
  const e = useTintas(tintas, (x) => x);
  const medido = medir(e, e.fijo);
  if (!medido) return '';
  const n = porciento(locale);
  const partes = [...medido.porTinta].flatMap(([tinta, x]) =>
    x > 0 ? [`${nombreDe(tinta, t)} ${n(x)}`] : [],
  );
  return [...partes, `${t('sheet.total')} ${n(medido.suma)}`].join(', ');
}

/** El panel no cabe al lado de la página: el `max-lg:` de `Paneles`. */
const useSinPanelAlLado = () => useConsulta('(width < 64rem)');

/**
 * Que se está viendo así, y cómo se deja. Donde el panel tapa la página, también lo que se mide:
 * si no, habría que ir y volver para leerlo.
 */
export function FranjaDeTintas({
  tintas,
  locale,
  t,
}: {
  tintas: TintasALaVista;
  locale: string;
  t: DocsT;
}) {
  const puesta = useTintas(tintas, (e) => e.puesta);
  const papel = useTintas(tintas, (e) => e.papel);
  const lectura = useLectura(tintas, locale, t);
  const estrecho = useSinPanelAlLado();
  if (!puesta) return null;
  return (
    <Franja
      texto={(estrecho && lectura) || t('pdf.press.view.on', { name: papel })}
      acciones={[
        {
          rotulo: t('pdf.press.view.stop'),
          icono: 'close',
          onClick: () => tintas.poner(SIN_TINTAS),
        },
      ]}
    />
  );
}

interface EnLaHoja {
  tintas: TintasALaVista;
  pagina: Pagina;
  zoom: number;
  /** El de la vista, que gira la hoja entera. */
  giro: number;
  locale: string;
  t: DocsT;
}

/** Va dentro de la hoja, sobre el dibujo y debajo de todo lo que se pulsa. */
export function TintasDeLaHoja(p: EnLaHoja) {
  const pedir = useTintas(p.tintas, (e) => e.pedir);
  return pedir && <Separada {...p} pedir={pedir} />;
}

function Separada({
  tintas,
  pagina: { numero, ancho, alto },
  zoom,
  giro,
  locale,
  t,
  pedir,
}: EnLaHoja & { pedir: NonNullable<EstadoDeTintas['pedir']> }) {
  const lienzo = useRef<HTMLCanvasElement>(null);
  const [seVe, setSeVe] = useState(false);
  const [hecha, setHecha] = useState<PaginaEnTintas | null>(null);
  const hayHecha = useUltimo(hecha !== null);
  const quitadas = useTintas(tintas, (e) => e.quitadas);
  const marcar = useTintas(tintas, (e) => e.marcar);
  const tope = useTintas(tintas, (e) => e.tope);

  useEffect(() => {
    const mira = new IntersectionObserver((vistas) => setSeVe(vistas.at(-1)!.isIntersecting));
    mira.observe(lienzo.current!);
    return () => mira.disconnect();
  }, []);

  // Las que no se ven se sueltan: a este tamaño, cada una son decenas de megas.
  // Tope de escala para que ampliar hasta 6400 % no pida bitmaps descomunales.
  const escala = Math.min(8, zoom * (window.devicePixelRatio || 1));
  useEffect(() => {
    if (!seVe) return;
    return () => {
      setHecha(null);
      tintas.ponerHoja(lienzo, null);
    };
  }, [seVe, tintas]);
  useEffect(() => {
    if (!seVe) return;
    let vale = true;
    tintas.ponerHoja(lienzo, { pagina: numero });
    // Con una puesta, se estira ella mientras el zoom no se está quieto.
    const espera = setTimeout(
      () =>
        void pedir(numero, escala).then(
          (p) => {
            if (!vale) return;
            setHecha(p);
            tintas.ponerHoja(lienzo, { pagina: numero, tintas: p });
          },
          (fallo: unknown) => {
            if (!vale) return;
            setHecha(null);
            tintas.ponerHoja(lienzo, { pagina: numero, fallo });
          },
        ),
      hayHecha.current ? 200 : 0,
    );
    return () => {
      vale = false;
      clearTimeout(espera);
    };
  }, [seVe, pedir, escala, numero, tintas, hayHecha]);

  useLayoutEffect(() => {
    const c = lienzo.current!;
    c.width = hecha?.ancho ?? 0;
    c.height = hecha?.alto ?? 0;
    if (!hecha) return;
    const puntos = componerTintas(hecha, {
      quitadas: indices(hecha, quitadas),
      tope: marcar ? (tope ?? hecha.tope) : undefined,
    });
    c.getContext('2d')?.putImageData(new ImageData(puntos, hecha.ancho), 0, 0);
  }, [hecha, quitadas, marcar, tope]);

  // En la hoja y no en el lienzo, que deja pasar el puntero: el texto se sigue seleccionando.
  useEffect(() => {
    const hoja = lienzo.current!.parentElement!;
    const donde = (ev: MouseEvent): PuntoDePagina => {
      const c = hoja.getBoundingClientRect();
      const [x, y] = sinGiro(
        (ev.clientX - c.left) / c.width,
        (ev.clientY - c.top) / c.height,
        giro,
      );
      return { pagina: numero, x: acotar(x), y: acotar(y) };
    };
    const mover = (ev: PointerEvent) => {
      if (ev.pointerType !== 'touch') tintas.poner({ bajo: donde(ev) });
    };
    const salir = () => tintas.poner({ bajo: null });
    // Un clic del teclado no dice dónde.
    const pulsar = (ev: MouseEvent) => {
      if (ev.detail > 0) tintas.poner({ fijo: donde(ev) });
    };
    hoja.addEventListener('pointermove', mover);
    hoja.addEventListener('pointerleave', salir);
    hoja.addEventListener('click', pulsar);
    return () => {
      hoja.removeEventListener('pointermove', mover);
      hoja.removeEventListener('pointerleave', salir);
      hoja.removeEventListener('click', pulsar);
    };
  }, [tintas, numero, giro]);

  return (
    <>
      <canvas
        ref={lienzo}
        data-tintas={hecha ? 'puestas' : ''}
        class="pointer-events-none absolute inset-0 h-full w-full"
        aria-hidden="true"
      />
      {hecha && (
        <Mira
          tintas={tintas}
          pagina={numero}
          paso={[1 / (ancho * zoom), 1 / (alto * zoom)]}
          giro={giro}
          locale={locale}
          t={t}
        />
      )}
    </>
  );
}

const FLECHAS: Readonly<Record<string, readonly [number, number]>> = {
  ArrowLeft: [-1, 0],
  ArrowRight: [1, 0],
  ArrowUp: [0, -1],
  ArrowDown: [0, 1],
};

/** El punto que se deja puesto. Sin él solo está para el tabulador, que lo pone en el centro. */
function Mira({
  tintas,
  pagina,
  paso,
  giro,
  locale,
  t,
}: {
  tintas: TintasALaVista;
  pagina: number;
  /** Lo que es un píxel de la pantalla a lo ancho y a lo alto. */
  paso: [number, number];
  giro: number;
  locale: string;
  t: DocsT;
}) {
  const fijo = useTintas(tintas, (e) => (e.fijo?.pagina === pagina ? e.fijo : null));
  const [conFoco, setConFoco] = useState(false);
  // Si no, ya lo dice la franja.
  const alLado = !useSinPanelAlLado();
  const { x, y } = fijo ?? { x: 0.5, y: 0.5 };
  return (
    <>
      <button
        type="button"
        data-mira={fijo ? 'puesta' : ''}
        aria-label={t('pdf.press.view.mark')}
        class="sytue-focus-ring pointer-events-none absolute z-10 h-6 w-6 -translate-x-1/2 -translate-y-1/2 rounded-full border-2 border-white opacity-0 shadow-[0_0_0_1px_#000,inset_0_0_0_1px_#000] focus-visible:opacity-100 data-[mira=puesta]:opacity-100"
        style={{ left: `${x * 100}%`, top: `${y * 100}%` }}
        onFocus={() => {
          setConFoco(true);
          if (!fijo) tintas.poner({ fijo: { pagina, x, y } });
        }}
        onBlur={() => setConFoco(false)}
        onKeyDown={(ev) => {
          const hacia = FLECHAS[ev.key];
          if (!hacia || ev.altKey || ev.ctrlKey || ev.metaKey) return;
          // Las flechas pasan de página.
          ev.preventDefault();
          ev.stopPropagation();
          const [dx, dy] = giradas(hacia, giro);
          const n = ev.shiftKey ? 20 : 2;
          tintas.poner({
            fijo: { pagina, x: acotar(x + dx * n * paso[0]), y: acotar(y + dy * n * paso[1]) },
            bajo: null,
          });
        }}
      />
      {conFoco && alLado && <Dicho tintas={tintas} locale={locale} t={t} />}
    </>
  );
}

/** Hacia dónde se mueve en la página lo que en la pantalla va hacia ahí. */
function giradas([x, y]: readonly [number, number], giro: number): [number, number] {
  if (giro === 90) return [y, -x];
  if (giro === 180) return [-x, -y];
  if (giro === 270) return [-y, x];
  return [x, y];
}

/** Lo medido, para quien mueve la mira sin ver el panel. */
function Dicho({ tintas, locale, t }: { tintas: TintasALaVista; locale: string; t: DocsT }) {
  const lectura = useLectura(tintas, locale, t);
  return (
    lectura && (
      <span role="status" class="sr-only">
        {lectura}
      </span>
    )
  );
}

/** Lo del panel, con la vista puesta. */
export function MandosDeTintas({
  tintas,
  pagina,
  onReintentar,
  sobreimpresion,
  onSobreimpresion,
  onTope,
  locale,
  t,
}: {
  tintas: TintasALaVista;
  /** La que se mira. */
  pagina: number;
  onReintentar: () => void;
  sobreimpresion: boolean;
  onSobreimpresion: (v: boolean) => void;
  /** Es el mismo límite con que se comprueba el documento. */
  onTope: (n: number | undefined) => void;
  locale: string;
  t: DocsT;
}) {
  const hojas = useTintas(tintas, (e) => e.hojas);
  const quitadas = useTintas(tintas, (e) => e.quitadas);
  const marcar = useTintas(tintas, (e) => e.marcar);
  const suTope = useTintas(tintas, (e) => e.tope);
  const hoja = useTintas(tintas, (e) => hojaDe(e, pagina));
  const p = hoja?.tintas;
  // De todas las que se ven: al ir con el puntero de una a otra, la lista no salta.
  const planchas = useMemo(() => {
    const todas = new Map<string, Plancha>();
    for (const h of hojas.values())
      for (const x of h.tintas?.planchas ?? []) todas.set(x.nombre, x);
    return [...todas.values()];
  }, [hojas]);
  const tope = suTope ?? p?.tope;
  const carga = useMemo(
    () => (marcar && p && tope ? cargaDeTinta(p, indices(p, quitadas), tope) : null),
    [marcar, p, quitadas, tope],
  );
  const n = porciento(locale);
  return (
    <div class="flex flex-col gap-2">
      <div role="status" class="text-text-muted flex items-center gap-2 text-xs empty:hidden">
        {!p && hoja?.fallo === undefined && (
          <>
            <Spinner size={14} />
            {t('pdf.working')}
          </>
        )}
      </div>
      {hoja?.fallo !== undefined && (
        <div role="alert" class="text-danger-text flex flex-col items-start gap-1 text-xs">
          {mensajeDeError(hoja.fallo, t, 'pdf.page.failed')}
          <button
            type="button"
            class="sytue-focus-ring text-accent-text min-h-[24px] rounded underline"
            onClick={onReintentar}
          >
            {t('pdf.retry')}
          </button>
        </div>
      )}
      {planchas.length > 0 && (
        <Listado tintas={tintas} planchas={planchas} quitadas={quitadas} locale={locale} t={t} />
      )}
      <Casilla
        valor={sobreimpresion}
        onValor={onSobreimpresion}
        rotulo={t('pdf.press.view.overprint')}
      />
      <Casilla
        valor={marcar}
        onValor={(v) => tintas.poner({ marcar: v })}
        rotulo={t('pdf.press.view.limit')}
      />
      {marcar && (
        <>
          <Etiquetado rotulo={t('pdf.press.limit.ink')}>
            <input
              type="number"
              min={1}
              max={400}
              value={tope ?? ''}
              onChange={(e) => {
                const campo = e.currentTarget;
                if (!campo.reportValidity()) return;
                onTope(campo.value === '' ? undefined : campo.valueAsNumber);
              }}
              class={CAMPO}
            />
          </Etiquetado>
          {carga && (
            <p role="status" class="text-text text-xs">
              {t('pdf.press.view.max', { n: n(carga.maxima) })}
              {carga.pasa > 0 && (
                <span class="text-warning-text block font-medium">
                  {t('pdf.press.view.over', { n: parte(carga.pasa, locale) })}
                </span>
              )}
            </p>
          )}
        </>
      )}
    </div>
  );
}

/** Lo poco también cuenta: una línea que se pasa no es el 0 %. */
function parte(n: number, locale: string): string {
  const minimo = 0.01;
  const texto = porciento(locale, 2)(Math.max(n, minimo));
  return n < minimo ? `< ${texto}` : texto;
}

/** Cada tinta con su casilla y lo que hay de ella en el punto. */
function Listado({
  tintas,
  planchas,
  quitadas,
  locale,
  t,
}: {
  tintas: TintasALaVista;
  planchas: Plancha[];
  quitadas: ReadonlySet<string>;
  locale: string;
  t: DocsT;
}) {
  const estado = useTintas(tintas, (e) => e);
  const medido = medir(estado, estado.bajo ?? estado.fijo);
  const n = porciento(locale);
  return (
    <>
      <ul class="text-text flex flex-col text-xs">
        {planchas.map((x) => {
          const cuanto = medido?.porTinta.get(x.nombre);
          return (
            <li key={x.nombre} class="flex items-center gap-2">
              <label class="flex min-h-7 min-w-0 flex-1 items-center gap-2 pointer-coarse:min-h-[max(44px,2.75rem)]">
                <Checkbox
                  checked={!quitadas.has(x.nombre)}
                  onChange={(e) => {
                    const otras = new Set(quitadas);
                    if (e.currentTarget.checked) otras.delete(x.nombre);
                    else otras.add(x.nombre);
                    tintas.poner({ quitadas: otras });
                  }}
                />
                <span
                  class="border-border h-3 w-3 shrink-0 rounded-sm border"
                  style={{ background: `rgb(${x.pasos.slice(-3).join(' ')})` }}
                  aria-hidden="true"
                />
                <span class="min-w-0 flex-1 break-words">{nombreDe(x.nombre, t)}</span>
              </label>
              {cuanto !== undefined && (
                <span class="tabular-nums" data-medida={x.nombre}>
                  {n(cuanto)}
                </span>
              )}
            </li>
          );
        })}
      </ul>
      <p class="text-text-muted text-xs" data-medida="suma">
        {medido ? (
          <span class="text-text flex justify-between font-medium tabular-nums">
            <span>{t('sheet.total')}</span>
            {n(medido.suma)}
          </span>
        ) : (
          t('pdf.press.view.point')
        )}
      </p>
    </>
  );
}
