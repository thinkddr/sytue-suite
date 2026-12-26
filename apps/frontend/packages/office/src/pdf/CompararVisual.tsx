/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Comparación VISUAL de dos PDF, en «Visual» de la vista de comparar: cada página se compara
 * por píxeles y las regiones que cambian se pintan sobre la página, con navegación
 * entre ellas. El motor (`/api/v1/pdf/compare?modo=visual`) da los números y las
 * cajas; la imagen de una página —con lo quitado en rojo y lo añadido en verde— se pide
 * cuando se mira, no toda de golpe.
 */
import { useEffect, useRef, useState } from 'preact/hooks';
import { cx, Spinner } from '@sytue/ui';
import { documentLocale } from '@sytue/i18n';
import type { docsT } from '../i18n';
import type { ComparacionVisual, DiferenciaVisual } from './api';
import { parejasDe, type FilaComparada, type Lado } from './comparado';
import type { Comparador } from './fuente';
import {
  SENSIBILIDADES,
  SENSIBILIDAD_POR_DEFECTO,
  cajaEnPorcentaje,
  claveDeAviso,
  moverParada,
  paradasDe,
  porcentajeLegible,
  srcDeImagen,
  toleranciaDe,
  type Sensibilidad,
} from './comparacionVisual.js';

type Pagina = DiferenciaVisual | 'cargando' | 'error';

export function CompararVisual({
  t,
  con,
  filas,
  alReves,
  nombres,
}: {
  t: ReturnType<typeof docsT>;
  con: Comparador;
  /** Qué página va con cuál. */
  filas: readonly FilaComparada[];
  /** Los dos documentos, cambiados de sitio. */
  alReves: boolean;
  /** Cómo se llama cada página en cada documento. */
  nombres: Record<Lado, (n: number) => string>;
}) {
  const [sens, setSens] = useState<Sensibilidad>(SENSIBILIDAD_POR_DEFECTO);
  const [fallo, setFallo] = useState(false);
  const [res, setRes] = useState<ComparacionVisual | null>(null);
  const [parada, setParada] = useState(0);
  // La imagen de cada una que se ha mirado, por su orden. Se vacía al comparar otra vez.
  const [imagenes, setImagenes] = useState<Record<number, Pagina>>({});
  // Quién pidió la última comparación: una respuesta que llega tarde no pisa a la nueva.
  const vuelta = useRef(0);

  const lista = res?.paginas ?? [];
  const paradas = paradasDe(lista);
  const actual = paradas[parada];
  const locale = documentLocale();

  useEffect(() => {
    const mia = ++vuelta.current;
    setFallo(false);
    setRes(null);
    setImagenes({});
    setParada(0);
    void con
      .visual(parejasDe(filas), toleranciaDe(sens), alReves)
      .then((r) => {
        if (mia === vuelta.current) setRes(r);
      })
      .catch(() => {
        if (mia === vuelta.current) setFallo(true);
      });
  }, [con, filas, alReves, sens]);

  // Al llegar a una página nueva se pide su imagen.
  const cual = actual?.cual;
  useEffect(() => {
    if (cual === undefined || imagenes[cual] !== undefined) return;
    // Una página que solo está en un documento, o que no se pudo comparar, no tiene
    // imagen que pedir: el aviso de arriba ya lo dice todo.
    const { pagina, pagina_b = 0, solo_en, omitida } = lista[cual]!;
    if (solo_en !== undefined || omitida) return;
    const mia = vuelta.current;
    setImagenes((p) => ({ ...p, [cual]: 'cargando' }));
    void con
      .visualDePagina(`${pagina}-${pagina_b}`, toleranciaDe(sens), alReves)
      .then((r) => {
        if (mia === vuelta.current) setImagenes((p) => ({ ...p, [cual]: r.pagina }));
      })
      .catch(() => {
        if (mia === vuelta.current) setImagenes((p) => ({ ...p, [cual]: 'error' }));
      });
    // `imagenes` se lee solo para no repetir la petición: depender de él la repetiría.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [cual, res]);

  const ir = (paso: 1 | -1) => setParada((p) => moverParada(p, paradas.length, paso));
  const irARegion = (region: number) => {
    const i = paradas.findIndex((x) => x.cual === cual && x.region === region);
    if (i >= 0) setParada(i);
  };
  /** «3», o «3 → 4» si en el otro es otra. */
  const nombreDe = ({ pagina, pagina_b = 0 }: DiferenciaVisual): string => {
    const [a, b] = [pagina && nombres.a(pagina), pagina_b && nombres.b(pagina_b)];
    return [...new Set([a, b].filter((x) => x !== 0))].join(' → ');
  };

  const pagina = cual === undefined ? undefined : imagenes[cual];
  const regiones = typeof pagina === 'object' ? (pagina.regiones ?? []) : [];

  return (
    <div class="flex flex-col gap-3">
      <p class="text-text-muted text-xs">{t('pdf.dialog.comparar.visual.help')}</p>
      <label class="text-text-muted flex items-center gap-1.5 text-xs">
        {t('pdf.dialog.comparar.visual.sens')}
        <select
          value={sens}
          onChange={(e) => setSens(e.currentTarget.value as Sensibilidad)}
          class="border-border bg-surface text-text sytue-focus-ring rounded-md border px-2 py-1.5 text-sm"
        >
          {SENSIBILIDADES.map((s) => (
            <option key={s.id} value={s.id}>
              {t(s.clave)}
            </option>
          ))}
        </select>
      </label>

      {fallo && (
        <p class="text-danger-text text-xs" role="alert">
          {t('pdf.compare.failed')}
        </p>
      )}
      {res === null && !fallo && (
        <p role="status" class="text-text-muted flex items-center gap-2 text-xs">
          <Spinner size={14} />
          {t('pdf.working')}
        </p>
      )}

      {res !== null && (
        <div class="flex flex-col gap-3" role="status">
          {res.iguales && (
            <p class="text-success-text text-xs">{t('pdf.dialog.comparar.visual.same')}</p>
          )}
          {!res.iguales && (
            <p class="text-text text-xs font-medium">
              {t('pdf.dialog.comparar.visual.summary', {
                n: lista.length,
                total: filas.length,
              })}
            </p>
          )}
          {res.truncado && (
            <p class="text-warning-text bg-warning-bg text-2xs rounded p-2">
              {t('pdf.dialog.comparar.visual.truncado', { n: res.comparadas })}
            </p>
          )}
          {lista.map((p, i) => {
            const aviso = claveDeAviso(p);
            return aviso === null ? null : (
              <p key={i} class="text-warning-text bg-warning-bg text-2xs rounded p-2">
                {t(aviso, { n: nombreDe(p) })}
              </p>
            );
          })}
        </div>
      )}

      {actual !== undefined && (
        <div class="flex flex-col gap-2">
          <div class="flex flex-wrap items-center justify-between gap-2">
            <p class="text-text text-xs font-medium" aria-live="polite">
              {t('pdf.page.n', { n: nombreDe(lista[actual.cual]!) })}
              {typeof pagina === 'object' && pagina.solo_en === undefined && !pagina.omitida
                ? ` · ${t('pdf.dialog.comparar.visual.pct', {
                    pct: porcentajeLegible(pagina.porcentaje, locale),
                  })}`
                : ''}
              {regiones.length > 0 && actual.region >= 0
                ? ` · ${t('pdf.dialog.comparar.visual.stop', {
                    i: actual.region + 1,
                    n: regiones.length,
                  })}`
                : ''}
            </p>
            <div class="flex gap-1.5">
              <button
                type="button"
                onClick={() => ir(-1)}
                disabled={paradas.length < 2}
                class="border-border text-text sytue-focus-ring rounded-control border px-2.5 py-1 text-xs disabled:opacity-40"
              >
                {t('nav.previous')}
              </button>
              <button
                type="button"
                onClick={() => ir(1)}
                disabled={paradas.length < 2}
                class="border-border text-text sytue-focus-ring rounded-control border px-2.5 py-1 text-xs disabled:opacity-40"
              >
                {t('nav.nextItem')}
              </button>
            </div>
          </div>

          {pagina === 'cargando' && <p class="text-text-muted text-xs">{t('pdf.page.loading')}</p>}
          {pagina === 'error' && (
            <p class="text-danger-text text-xs" role="alert">
              {t('pdf.compare.failed')}
            </p>
          )}
          {typeof pagina === 'object' && (
            <VistaDePagina
              t={t}
              pagina={pagina}
              nombre={nombreDe(pagina)}
              region={actual.region}
              onRegion={irARegion}
            />
          )}
        </div>
      )}
    </div>
  );
}

function VistaDePagina({
  t,
  pagina,
  nombre,
  region,
  onRegion,
}: {
  t: ReturnType<typeof docsT>;
  pagina: DiferenciaVisual;
  nombre: string;
  region: number;
  onRegion: (i: number) => void;
}) {
  if (pagina.imagen === undefined || pagina.imagen === '') return null;
  const regiones = pagina.regiones ?? [];
  return (
    <div class="flex flex-col gap-2">
      {pagina.tamanos_distintos === true && (
        <p class="text-warning-text bg-warning-bg text-2xs rounded p-2">
          {t('pdf.dialog.comparar.visual.sizes')}
        </p>
      )}
      {pagina.escala < 0.5 && (
        <p class="text-warning-text bg-warning-bg text-2xs rounded p-2">
          {t('pdf.dialog.comparar.visual.baja')}
        </p>
      )}
      <div
        // Cada una mide lo que ha cambiado; con el dedo están «Anterior» y «Siguiente».
        data-sin-tactil
        class="border-border relative w-full overflow-hidden border bg-white"
        style={{ aspectRatio: `${pagina.ancho} / ${pagina.alto}` }}
      >
        <img
          src={srcDeImagen(pagina.imagen)}
          alt={t('pdf.dialog.comparar.visual.alt', { n: nombre })}
          class="absolute inset-0 h-full w-full"
          draggable={false}
        />
        {regiones.map((r, i) => (
          <button
            key={i}
            type="button"
            aria-label={t('pdf.dialog.comparar.visual.region', { i: i + 1 })}
            aria-current={i === region ? 'true' : undefined}
            onClick={() => onRegion(i)}
            style={cajaEnPorcentaje(r, pagina.ancho, pagina.alto)}
            class={cx(
              'sytue-focus-ring absolute rounded-sm border-2',
              i === region
                ? 'border-primary bg-primary/15 z-10'
                : 'border-primary/50 hover:bg-primary/10',
            )}
          />
        ))}
      </div>
      <ul class="text-text-muted text-2xs flex flex-wrap gap-x-4 gap-y-1">
        <li class="flex items-center gap-1.5">
          <span class="bg-danger-bg inline-block h-2.5 w-2.5 rounded-sm" aria-hidden="true" />
          {t('pdf.dialog.comparar.visual.leyenda.a')}
        </li>
        <li class="flex items-center gap-1.5">
          <span class="bg-success-bg inline-block h-2.5 w-2.5 rounded-sm" aria-hidden="true" />
          {t('pdf.dialog.comparar.visual.leyenda.b')}
        </li>
      </ul>
    </div>
  );
}
