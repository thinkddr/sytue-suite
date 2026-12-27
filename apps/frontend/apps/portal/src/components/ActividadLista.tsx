/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Cuerpo de `/actividad`: filtros, aviso de productos en el dispositivo y lista agrupada
 * por día. Sin Drive en la bóveda se pinta en el servidor sin hidratar (0 JS extra); si
 * `enDispositivo` incluye `'drive'` (y el filtro no lo descarta), se hidrata para cargar
 * tras el primer pintado el módulo diferido de la bóveda de Drive (`import()`) y mezclar
 * sus ficheros recientes respetando texto, periodo y producto.
 */
import type { SearchResult } from '@sytue/api-clients';
import { orgActual, type ProductKey } from '@sytue/config';
import { formatDate, formatTimeAgo, translate, type Locale } from '@sytue/i18n';
import { detalleDe } from '@sytue/shell';
import {
  appForKey,
  Button,
  copiarAlPortapapeles,
  EmptyState,
  Icon,
  IconButton,
  Input,
  ProductIcon,
  Select,
  ToastProvider,
  useToast,
} from '@sytue/ui';
import type { JSX } from 'preact';
import { useEffect, useRef, useState } from 'preact/hooks';
import { useT } from '../i18n/index.js';
import { dayLabelKey, filtrarActividad, groupByDay } from '../lib/activity.js';
import {
  despuesDePintar,
  mezclarRecientesConPrivados,
  nombresEnDispositivo,
  sinProductoEnDispositivo,
} from '../lib/reciente.js';
import { r } from '../lib/rutas.js';
import { PERIODOS, type Periodo } from '../lib/search.js';
import type { CargadorDriveBoveda } from './Reciente.js';

export interface ActividadListaProps {
  locale: Locale;
  iniciales: SearchResult[];
  enDispositivoInicial: ProductKey[];
  source?: ProductKey | undefined;
  q: string;
  periodo?: Periodo | undefined;
  /** Organización para componer los enlaces de filtros (`Astro.locals.org`). */
  org?: string | null | undefined;
  /** `session.user.id`: solo hace falta cuando la isla se hidrata para leer la bóveda. */
  sujeto?: string | undefined;
  /** `session.user.tenant`: organización activa de la sesión para la bóveda. */
  tenant?: string | null | undefined;
  /** Instante inicial del servidor, para alinear SSR e hidratación. */
  ahoraMs: number;
  /** `true` cuando Astro monta la isla en el cliente (`client:load`). */
  hidratada?: boolean | undefined;
  /** Sustituible en pruebas; por defecto carga el módulo diferido con `import()`. */
  cargarDriveBoveda?: CargadorDriveBoveda | undefined;
}

const shortName = (name: string): string => name.replace('Sytue ', '');

export function ActividadLista(props: ActividadListaProps): JSX.Element {
  if (!props.hidratada) return <Contenido {...props} />;
  return (
    <ToastProvider>
      <ContenidoHidratado {...props} />
    </ToastProvider>
  );
}

function ContenidoHidratado(props: ActividadListaProps): JSX.Element {
  const { notify } = useToast();
  const t = useT(props.locale);

  async function copiar(url: string): Promise<void> {
    const ok = await copiarAlPortapapeles(new URL(url, window.location.href).href);
    notify(
      ok
        ? { tone: 'success', title: t('recent.linkCopied') }
        : { tone: 'danger', title: translate(props.locale, 'ui.copy.failed') },
    );
  }

  return <Contenido {...props} alCopiar={(url) => void copiar(url)} />;
}

function Contenido({
  locale,
  iniciales,
  enDispositivoInicial,
  source,
  q,
  periodo,
  org,
  sujeto,
  tenant,
  ahoraMs,
  hidratada = false,
  cargarDriveBoveda,
  alCopiar,
}: ActividadListaProps & { alCopiar?: ((url: string) => void) | undefined }): JSX.Element {
  const t = useT(locale);
  const [driveBoveda, setDriveBoveda] = useState<SearchResult[] | null>(null);
  const pideDriveBoveda = Boolean(
    hidratada &&
    enDispositivoInicial.includes('drive') &&
    (!source || source === 'drive') &&
    sujeto &&
    tenant,
  );

  const cargadorRef = useRef(cargarDriveBoveda);
  useEffect(() => {
    cargadorRef.current = cargarDriveBoveda;
  }, [cargarDriveBoveda]);

  useEffect(() => {
    setDriveBoveda(null);
    if (!pideDriveBoveda || !sujeto || !tenant) return;
    const controller = new AbortController();
    const cancelar = despuesDePintar(() => {
      if (controller.signal.aborted) return;
      const cargar: CargadorDriveBoveda =
        cargadorRef.current ??
        (async (o) => (await import('../client/driveReciente.js')).leerRecientesDriveBoveda(o));
      void cargar({
        actor: sujeto,
        tenant,
        orgEnlace: orgActual(import.meta.env.BASE_URL ?? '/') ?? org ?? tenant,
        limit: 20,
        signal: controller.signal,
      })
        .then((items) => {
          if (!controller.signal.aborted && items !== null) setDriveBoveda(items);
        })
        .catch(() => {
          /* silencio: bóveda bloqueada o no disponible; Drive sigue en el aviso. */
        });
    });
    return () => {
      cancelar();
      controller.abort();
    };
  }, [pideDriveBoveda, sujeto, tenant, org]);

  const items =
    driveBoveda !== null
      ? mezclarRecientesConPrivados(
          iniciales,
          'drive',
          source && source !== 'drive' ? [] : driveBoveda,
        )
      : iniciales;
  const enDispositivo =
    driveBoveda !== null
      ? sinProductoEnDispositivo(enDispositivoInicial, 'drive')
      : enDispositivoInicial;

  const acotada = Boolean(q || periodo);
  const hoy = new Date(ahoraMs);
  const vistos = filtrarActividad(items, { q, periodo }, hoy);
  const grupos = groupByDay(vistos);
  const presentes = [...new Set(items.map((i) => i.source))];

  const conFiltros = (f: { source?: string | undefined }): string => {
    const query = new URLSearchParams({
      ...(f.source ? { source: f.source } : {}),
      ...(q ? { q } : {}),
      ...(periodo ? { periodo } : {}),
    }).toString();
    return r(`/actividad${query ? `?${query}` : ''}`, org);
  };

  const etiquetaDia = (day: string, at: Date): string => {
    const clave = dayLabelKey(day, hoy);
    if (clave === 'today') return t('activity.today');
    if (clave === 'yesterday') return t('activity.yesterday');
    return formatDate(locale, at, { day: 'numeric', month: 'long', year: 'numeric' });
  };

  return (
    <>
      {presentes.length > 1 || source ? (
        <nav aria-label={t('activity.filterBy')} class="mb-6 flex flex-wrap gap-2">
          <a
            href={conFiltros({})}
            aria-current={source ? undefined : 'page'}
            class={
              'sytue-focus-ring rounded-control inline-flex items-center border px-3 py-1.5 text-sm font-medium transition-colors pointer-coarse:min-h-[max(44px,2.75rem)] ' +
              (source
                ? 'border-border text-text-muted hover:border-text-subtle hover:text-text'
                : 'border-primary bg-primary text-[var(--sytue-on-primary)]')
            }
          >
            {t('activity.all')}
          </a>
          {presentes.map((key) => {
            const app = appForKey(key);
            const activo = source === key;
            return (
              <a
                key={key}
                href={conFiltros({ source: key })}
                aria-current={activo ? 'page' : undefined}
                class={
                  'sytue-focus-ring rounded-control inline-flex items-center gap-1.5 border px-3 py-1.5 text-sm font-medium transition-colors pointer-coarse:min-h-[max(44px,2.75rem)] ' +
                  (activo
                    ? 'border-primary bg-primary text-[var(--sytue-on-primary)]'
                    : 'border-border text-text-muted hover:border-text-subtle hover:text-text')
                }
              >
                <ProductIcon appKey={key} size={14} />
                {app ? shortName(app.name) : key}
              </a>
            );
          })}
        </nav>
      ) : null}

      {items.length > 0 ? (
        <form
          method="get"
          action={r('/actividad', org)}
          role="search"
          class="mb-6 flex max-w-2xl flex-wrap items-center gap-2"
        >
          {source ? <input type="hidden" name="source" value={source} /> : null}
          <Input
            type="search"
            name="q"
            defaultValue={q}
            maxLength={200}
            placeholder={t('activity.search')}
            aria-label={t('activity.search')}
            aria-describedby="actividad-nota"
            class="min-w-0 flex-1 basis-48"
          />
          <Select
            name="periodo"
            defaultValue={periodo ?? ''}
            aria-label={t('search.filterWhen')}
            class="w-auto max-w-full"
          >
            <option value="">{t('search.when.any')}</option>
            {(Object.keys(PERIODOS) as Periodo[]).map((p) => (
              <option key={p} value={p}>
                {t(`search.when.${p}`)}
              </option>
            ))}
          </Select>
          <Button type="submit" variant="secondary">
            {t('search.submit')}
          </Button>
          {/* El Hub no busca en lo reciente: esto mira lo que ha traído, y se dice. */}
          <p id="actividad-nota" class="text-text-muted w-full text-xs">
            {t('filter.loadedOnly')}
          </p>
        </form>
      ) : null}

      {enDispositivo.length > 0 ? (
        <p role="status" class="text-warning-text mb-4 max-w-2xl text-sm">
          {t('recent.onDevice', {
            sources: nombresEnDispositivo(enDispositivo, t('search.partialJoin')),
          })}
        </p>
      ) : null}

      {items.length === 0 ? (
        <EmptyState
          icon="clock"
          title={t('activity.emptyTitle')}
          description={t('activity.empty')}
        />
      ) : vistos.length === 0 ? (
        <EmptyState
          icon="search"
          title={t('filter.noMatch')}
          action={
            <Button
              variant="secondary"
              size="sm"
              href={r(source ? `/actividad?source=${source}` : '/actividad', org)}
            >
              {t('search.clearFilters')}
            </Button>
          }
        />
      ) : (
        <div class="flex flex-col gap-8">
          <p class="sr-only" role="status">
            {t('activity.count', { count: vistos.length })}
          </p>
          {acotada ? (
            <p class="text-text-muted text-sm">
              {t('search.showing', { count: vistos.length, total: items.length })}
            </p>
          ) : null}
          {grupos.map((grupo) => (
            <section key={grupo.day || 'sin-fecha'} aria-label={etiquetaDia(grupo.day, grupo.at)}>
              <h2 class="sytue-overline text-text-subtle border-border mb-3 border-b pb-2">
                {etiquetaDia(grupo.day, grupo.at)}
              </h2>
              <ul class="flex flex-col gap-1">
                {grupo.items.map((item) => {
                  const app = appForKey(item.source);
                  const detalle = detalleDe(locale, item);
                  return (
                    <li key={`${item.source}-${item.id}`} class="flex items-center">
                      <a
                        href={item.url}
                        class="hover:bg-chrome-hover sytue-focus-ring group flex min-w-0 flex-1 items-start gap-3 rounded-md px-3 py-2.5 transition-colors"
                      >
                        <span class="mt-0.5 shrink-0">
                          <ProductIcon appKey={item.source} size={18} />
                        </span>
                        <span class="min-w-0 flex-1">
                          <span class="text-text block truncate text-sm font-medium group-hover:underline">
                            {item.title}
                          </span>
                          {detalle ? (
                            <span class="text-text-muted mt-0.5 block truncate text-sm">
                              {detalle}
                            </span>
                          ) : null}
                        </span>
                        <span class="text-text-subtle shrink-0 text-xs whitespace-nowrap tabular-nums">
                          {item.timestamp ? formatTimeAgo(locale, new Date(item.timestamp)) : null}
                        </span>
                        <span class="sr-only">{app ? shortName(app.name) : item.source}</span>
                      </a>
                      {alCopiar ? (
                        <IconButton
                          label={t('recent.copyLinkOf', { title: item.title })}
                          onClick={() => alCopiar(item.url)}
                        >
                          <Icon name="link" />
                        </IconButton>
                      ) : (
                        <IconButton
                          hidden
                          data-copiar={item.url}
                          label={t('recent.copyLinkOf', { title: item.title })}
                        >
                          <Icon name="link" />
                        </IconButton>
                      )}
                    </li>
                  );
                })}
              </ul>
            </section>
          ))}
        </div>
      )}
    </>
  );
}
