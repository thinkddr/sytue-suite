/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * «Reciente en toda la suite» (actividad del Hub, vía BFF: el token no sale al cliente).
 * De cada elemento se puede copiar el enlace, fijarlo arriba o quitarlo de la lista; lo
 * fijado y lo quitado es de este navegador y al elemento no le pasa nada.
 */
import type { SearchResult } from '@sytue/api-clients';
import { orgActual } from '@sytue/config';
import { formatTimeAgo, translate, type Locale } from '@sytue/i18n';
import { detalleDe } from '@sytue/shell';
import {
  appForKey,
  Button,
  Card,
  copiarAlPortapapeles,
  Dropdown,
  DURACION_DESHACER,
  EmptyState,
  Icon,
  IconButton,
  marcarAppLista,
  MenuItem,
  ProductIcon,
  SectionHeader,
  Skeleton,
  useToast,
  type ThemeForma,
} from '@sytue/ui';
import { useEffect, useRef, useState } from 'preact/hooks';
import type { OpcionesDriveReciente } from '../client/driveReciente.js';
import { useT } from '../i18n/index.js';
import {
  alternarFijado,
  componerRecientes,
  devolverReciente,
  guardarRecientes,
  leerRecientes,
  quitarReciente,
  type Dueno,
  type Fijado,
  type RecientesMios,
} from '../lib/personal.js';
import {
  despuesDePintar,
  mezclarRecientesConPrivados,
  nombresEnDispositivo,
  recientesVisibles,
  sinProductoEnDispositivo,
} from '../lib/reciente.js';
import { r } from '../lib/rutas.js';

/** Los que caben sin contar los fijados. Se piden más al BFF para poder quitar alguno. */
const CABEN = 6;

export type CargadorDriveBoveda = (
  opciones: OpcionesDriveReciente,
) => Promise<SearchResult[] | null>;

export function Reciente({
  locale,
  forma,
  dueno,
  hrefDrive,
  cargarDriveBoveda,
}: {
  locale: Locale;
  forma: ThemeForma;
  dueno: Dueno;
  hrefDrive: string;
  /** Sustituible en pruebas; por defecto carga el módulo diferido con `import()`. */
  cargarDriveBoveda?: CargadorDriveBoveda | undefined;
}) {
  const t = useT(locale);
  const { notify } = useToast();
  // Respuesta del Hub y lectura diferida de la bóveda de Drive, aparte para mezclar sin
  // pisar lo demás ni retrasar el primer pintado ni `sytue:app-ready`.
  const [servidor, setServidor] = useState<{
    items: SearchResult[];
    enDispositivo: string[];
  } | null>(null);
  const [driveBoveda, setDriveBoveda] = useState<SearchResult[] | null>(null);
  const [fallo, setFallo] = useState(false);
  const [retry, setRetry] = useState(0);
  const [mios, setMios] = useState<RecientesMios>({ fijados: [], quitados: [] });
  useEffect(() => setMios(leerRecientes(dueno)), [dueno]);

  useEffect(() => {
    const controller = new AbortController();
    setServidor(null);
    setDriveBoveda(null);
    setFallo(false);
    fetch('/api/recent?limit=20', { credentials: 'include', signal: controller.signal })
      .then((res) => {
        if (!res.ok) throw new Error(`recent ${res.status}`);
        return res.json() as Promise<{ items: SearchResult[]; enDispositivo?: string[] }>;
      })
      .then((data) => {
        setServidor({ items: data.items ?? [], enDispositivo: data.enDispositivo ?? [] });
      })
      .catch(() => {
        if (!controller.signal.aborted) setFallo(true);
      });
    return () => controller.abort();
  }, [retry]);

  // `sytue:app-ready`: las teselas llegan pintadas del servidor; lo que el portal pide al
  // abrir es la actividad reciente. Con ella (o su fallo) en pantalla, la app está lista: es
  // lo que se presupuesta en vez del LCP y lo que espera la bóveda.
  useEffect(() => {
    if (servidor !== null || fallo) marcarAppLista();
  }, [servidor, fallo]);

  // Si el Hub dice que «Mi unidad» vive en la bóveda (`enDispositivo` incluye `'drive'`),
  // después de pintar cargamos con `import()` el módulo ligero de solo lectura para leer sus
  // recientes sin tocar el presupuesto de JS inicial ni reanudar el diario. Si la bóveda
  // está bloqueada, no existe o falla, callamos y `'drive'` se queda en el aviso.
  const pideDriveBoveda = servidor !== null && !fallo && servidor.enDispositivo.includes('drive');
  const cargadorRef = useRef(cargarDriveBoveda);
  useEffect(() => {
    cargadorRef.current = cargarDriveBoveda;
  }, [cargarDriveBoveda]);

  useEffect(() => {
    setDriveBoveda(null);
    if (!pideDriveBoveda || !dueno.sujeto || !dueno.org) return;
    const controller = new AbortController();
    const cancelar = despuesDePintar(() => {
      if (controller.signal.aborted) return;
      const cargar: CargadorDriveBoveda =
        cargadorRef.current ??
        (async (o) => (await import('../client/driveReciente.js')).leerRecientesDriveBoveda(o));
      void cargar({
        actor: dueno.sujeto,
        tenant: dueno.org,
        orgEnlace: orgActual(import.meta.env.BASE_URL ?? '/') ?? dueno.org,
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
  }, [pideDriveBoveda, dueno.sujeto, dueno.org, retry]);

  const recent =
    servidor === null
      ? null
      : driveBoveda !== null
        ? mezclarRecientesConPrivados(servidor.items, 'drive', driveBoveda)
        : servidor.items;
  const enDispositivo =
    servidor === null
      ? []
      : driveBoveda !== null
        ? sinProductoEnDispositivo(servidor.enDispositivo, 'drive')
        : servidor.enDispositivo;

  function poner(v: RecientesMios): void {
    setMios(v);
    guardarRecientes(dueno, v);
  }

  function quitar(x: SearchResult | Fijado, fijado: boolean): void {
    poner(quitarReciente(mios, x));
    notify({
      tone: 'info',
      title: t('recent.removed', { title: x.title }),
      duration: DURACION_DESHACER,
      action: {
        label: t('recent.undo'),
        onClick: () =>
          setMios((v) => {
            const con = devolverReciente(v, x, fijado);
            guardarRecientes(dueno, con);
            return con;
          }),
      },
    });
  }

  async function copiar(url: string): Promise<void> {
    const ok = await copiarAlPortapapeles(new URL(url, window.location.href).href);
    notify(
      ok
        ? { tone: 'success', title: t('recent.linkCopied') }
        : { tone: 'danger', title: translate(locale, 'ui.copy.failed') },
    );
  }

  const v = componerRecientes(recent ?? [], mios);
  const filas = [
    ...v.fijados.map((x) => ({ x, fijado: true })),
    // En «Marco», solo las tres últimas: el resto está en «Ver todo».
    ...recientesVisibles(v.resto.slice(0, CABEN), forma).map((x) => ({ x, fijado: false })),
  ];

  return (
    // overflow-hidden: la cabecera sólida y las filas llegan al borde sin pisar las esquinas.
    <Card class="overflow-hidden">
      <SectionHeader
        title={t('launcher.recentAll')}
        actions={
          <a
            href={r('/actividad')}
            // `py-1 -my-1`: 26 px de diana (WCAG 2.5.8 pide 24) sin mover un píxel la
            // cabecera. No le vale la excepción de enlace en línea porque va suelto, no
            // dentro de un párrafo. Con el dedo, 44, también sin mover la cabecera.
            class="text-primary-text sytue-focus-ring -my-1 inline-flex items-center gap-1 rounded-sm py-1 text-sm font-semibold hover:underline pointer-coarse:-my-2.5 pointer-coarse:min-h-[max(44px,2.75rem)]"
          >
            {t('recent.viewAll')}
            <span aria-hidden="true">→</span>
          </a>
        }
      />
      {/* A sangre, como «Hoy»: sin `CardBody`. */}
      <div>
        {/* Lo que vive en el repositorio privado falta: se dice encima, entero, como el
            aviso de agenda incompleta de «Hoy». */}
        {recent !== null && !fallo && enDispositivo.length > 0 ? (
          <p role="status" class="border-border text-warning-text border-b px-4 py-2 text-xs">
            {t('recent.onDevice', {
              sources: nombresEnDispositivo(enDispositivo, t('search.partialJoin')),
            })}
          </p>
        ) : null}
        {recent === null && !fallo ? (
          /* Carga: filas Skeleton con la geometría real de la lista (sin salto de layout). */
          <div class="divide-border divide-y" aria-busy="true">
            <p class="sr-only" role="status">
              {t('recent.loading')}
            </p>
            {[0, 1, 2, 3].map((i) => (
              <div key={i} class="flex items-center gap-3 px-4 py-3">
                <Skeleton circle width="10px" height="10px" />
                <div class="flex min-w-0 flex-1 flex-col gap-2">
                  <Skeleton width={i % 2 ? '45%' : '60%'} height="0.875rem" />
                  <Skeleton width={i % 2 ? '70%' : '35%'} height="0.75rem" />
                </div>
                <Skeleton width="3rem" height="0.75rem" />
              </div>
            ))}
          </div>
        ) : (
          <>
            {/* Los fijados salen aunque el Hub no conteste: están en este navegador. */}
            {filas.length > 0 ? (
              <ul class="divide-border divide-y">
                {filas.map(({ x, fijado }) => (
                  <Fila
                    key={`${x.source}-${x.id}`}
                    item={x}
                    fijado={fijado}
                    locale={locale}
                    alCopiar={() => void copiar(x.url)}
                    alFijar={() => poner(alternarFijado(mios, x))}
                    alQuitar={() => quitar(x, fijado)}
                  />
                ))}
              </ul>
            ) : null}
            {fallo ? (
              <EmptyState
                title={t('launcher.activityError')}
                description={t('recent.hubDown')}
                tone="error"
                action={
                  <Button variant="secondary" size="sm" onClick={() => setRetry((n) => n + 1)}>
                    {t('recent.retry')}
                  </Button>
                }
              />
            ) : filas.length === 0 && v.quitados === 0 ? (
              <EmptyState
                title={t('launcher.noActivity')}
                description={t('recent.emptyBody')}
                spot="emptySearch"
                action={
                  // Enlace de verdad (`href`), no un botón que navega: se abre en otra
                  // pestaña con Cmd/Ctrl, se copia con el botón derecho y el lector de
                  // pantalla lo anuncia como lo que es. Y respeta la aplicación elegida por
                  // la organización: mandar a Sytue Drive a quien usa otra sería mandarlo a
                  // una carpeta vacía.
                  <Button variant="secondary" size="sm" href={hrefDrive}>
                    {t('recent.emptyCta')}
                  </Button>
                }
              />
            ) : null}
            {/* Lo quitado se puede recuperar siempre, no solo mientras dura el aviso. */}
            {v.quitados > 0 ? (
              <p class="border-border border-t px-4 py-2 pointer-coarse:py-0">
                <button
                  type="button"
                  onClick={() => poner({ ...mios, quitados: [] })}
                  class="text-primary-text sytue-focus-ring rounded-sm text-sm font-medium hover:underline pointer-coarse:min-h-[max(44px,2.75rem)]"
                >
                  {t('recent.restore', { count: v.quitados })}
                </button>
              </p>
            ) : null}
          </>
        )}
      </div>
    </Card>
  );
}

function Fila({
  item,
  fijado,
  locale,
  alCopiar,
  alFijar,
  alQuitar,
}: {
  item: SearchResult | Fijado;
  fijado: boolean;
  locale: Locale;
  alCopiar: () => void;
  alFijar: () => void;
  alQuitar: () => void;
}) {
  const t = useT(locale);
  const app = appForKey(item.source);
  const cuando = 'timestamp' in item && item.timestamp ? formatTimeAgo(locale, item.timestamp) : '';
  const detalle = detalleDe(locale, item);
  const rotulo = t('inbox.actionsOf', { title: item.title });
  return (
    <li class="flex items-start">
      <a
        href={item.url}
        class="hover:bg-bg-subtle focus-visible:bg-bg-subtle active:bg-surface-sunken marco:py-2 flex min-w-0 flex-1 items-start gap-3 py-3 pr-2 pl-4 transition-colors"
      >
        {/* La tesela del producto y no un punto de su color: el punto no decía nada —cuatro
            verdes seguidos— y la tesela es la misma del conmutador, así que se reconoce de
            un vistazo. */}
        {app ? (
          <ProductIcon appKey={app.key} size={20} class="mt-0.5 shrink-0" />
        ) : (
          <span
            class="bg-primary mt-1.5 inline-block h-2.5 w-2.5 shrink-0 rounded-full"
            aria-hidden="true"
          />
        )}
        <span class="flex min-w-0 flex-1 flex-col">
          <span class="text-text truncate font-medium" title={item.title}>
            {item.title}
          </span>
          {detalle ? (
            <span class="text-text-muted truncate text-sm" title={detalle}>
              {detalle}
            </span>
          ) : null}
        </span>
        <span class="flex shrink-0 flex-col items-end gap-0.5 text-xs">
          <span class="text-text-muted font-medium capitalize">
            {app ? app.name.replace('Sytue ', '') : item.source}
          </span>
          {fijado ? (
            <span class="text-text-subtle">{t('recent.pinned')}</span>
          ) : cuando ? (
            <span class="text-text-subtle tabular-nums">{cuando}</span>
          ) : null}
        </span>
      </a>
      <Dropdown
        cierraAlElegir
        align="end"
        label={rotulo}
        trigger={(p) => (
          <span class="marco:mt-1.5 mt-2.5 mr-2 pointer-coarse:mr-0">
            <IconButton {...p} size="sm" label={rotulo}>
              <Icon name="ellipsis" />
            </IconButton>
          </span>
        )}
      >
        {(
          [
            ['recent.copyLink', alCopiar],
            [fijado ? 'recent.unpin' : 'recent.pin', alFijar],
            ['recent.remove', alQuitar],
          ] as const
        ).map(([clave, hacer]) => (
          <MenuItem key={clave} onClick={hacer}>
            {t(clave)}
          </MenuItem>
        ))}
      </Dropdown>
    </li>
  );
}
