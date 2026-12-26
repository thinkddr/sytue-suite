/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La cartera en la portada y en la ficha de un contacto: lo que se debe y a quién, y lo
 * que falta en el almacén. Tres piezas sobre tres lecturas del servicio
 * (`internal/http/cartera.go`), que calcula los totales sobre TODO y no sobre una página:
 *
 *  - «Antigüedad de saldos»: lo pendiente de cobro (o de pago) en cinco tramos de días
 *    vencido. La cifra de «Pendiente de cobro» dice cuánto; esto dice cuánto está
 *    atascado, que es lo que se reclama primero.
 *  - «Bajo stock mínimo»: los productos cuyas existencias, sumadas en todos los almacenes,
 *    no llegan a su mínimo. El campo `stock_minimo` existía y nada lo miraba.
 *  - «Estado de cuenta» de un contacto: facturado, pagado, pendiente y vencido a los dos
 *    lados, y sus facturas, las abiertas primero.
 *
 * Fyne pinta lo mismo (`apps/fyne/apps/erp/cartera.go`). Sin permiso, módulo apagado o
 * servicio caído, la pieza no se pinta: la portada y la ficha siguen sirviendo.
 */
import type { JSX } from 'preact';
import { useEffect, useState } from 'preact/hooks';
import {
  Badge,
  Button,
  Card,
  cx,
  EmptyState,
  InlineHelp,
  Modal,
  SegmentedControl,
  Skeleton,
} from '@sytue/ui';
import type { Locale } from '@sytue/i18n';
import type { useT } from '../i18n/index.js';
import { api, consulta, mensajeDeError } from '../lib/api.js';
import { diasEntre, diaDePago, prevision, tramoDe, type Abierta } from '../lib/cuentas.js';
import { traerAbiertas, type Todas } from '../lib/paginas.js';
import { formatearDinero, formatearFecha, nombreDe } from './formato.js';
import { hoyISO } from './Seguimiento.js';
import type {
  Antiguedad,
  EstadoCuenta,
  Modelo,
  ProductoBajoMinimo,
  Registro,
  ResumenCuenta,
  TramoAntiguedad,
} from './tipos.js';
import { estadosAbiertos } from './vencimiento.js';

type Traducir = ReturnType<typeof useT>;

/** Cómo se llama cada tramo. Una tabla: el orden de los tramos lo pone el servicio. */
const ROTULO_TRAMO: Record<TramoAntiguedad, Parameters<Traducir>[0]> = {
  al_dia: 'aging.current',
  '1_30': 'aging.days1to30',
  '31_60': 'aging.days31to60',
  '61_90': 'aging.days61to90',
  mas_90: 'aging.over90',
};

/** El tono de la barra de un tramo: lo que aún no vence no alarma; lo más viejo, sí. */
const TONO_TRAMO: Record<TramoAntiguedad, string> = {
  al_dia: 'bg-success',
  '1_30': 'bg-warning',
  '31_60': 'bg-warning',
  '61_90': 'bg-danger',
  mas_90: 'bg-danger',
};

/** El ancho, en tanto por ciento, de la barra de un tramo dentro de la tarjeta. */
export function anchoDeTramo(centimos: number, total: number): number {
  if (total <= 0 || centimos <= 0) return 0;
  return Math.max(2, Math.round((centimos / total) * 100));
}

type Carga<T> = { fase: 'cargando' } | { fase: 'lista'; datos: T } | { fase: 'nada' };

/** Pide una lectura de la cartera; un fallo la deja en «nada» (la pieza no se pinta). */
function useLectura<T>(ruta: string | null): Carga<T> {
  const [carga, setCarga] = useState<Carga<T>>({ fase: 'cargando' });
  useEffect(() => {
    if (!ruta) {
      setCarga({ fase: 'nada' });
      return;
    }
    let vivo = true;
    setCarga({ fase: 'cargando' });
    api<T>(ruta)
      .then((datos) => vivo && setCarga({ fase: 'lista', datos }))
      .catch(() => vivo && setCarga({ fase: 'nada' }));
    return () => {
      vivo = false;
    };
  }, [ruta]);
  return carga;
}

/** La antigüedad de lo pendiente de cobro o de pago, en la portada. */
export function AntiguedadCartera({
  locale,
  t,
  conPagos,
  modelos,
  onAbrir,
  class: cls,
}: {
  locale: Locale;
  t: Traducir;
  /** Las facturas de proveedor están encendidas: se ofrece mirar los pagos. */
  conPagos: boolean;
  /** El catálogo: con él, cada tramo se abre y enseña sus facturas. */
  modelos?: readonly Modelo[];
  onAbrir?: (modelo: string, id: string) => void;
  class?: string;
}): JSX.Element | null {
  const [tipo, setTipo] = useState<'cobros' | 'pagos'>('cobros');
  const [abierto, setAbierto] = useState<TramoAntiguedad | null>(null);
  const facturas = modelos?.find((m) => m.clave === MODELO_DE[tipo]);
  const carga = useLectura<Antiguedad>(`cobros/antiguedad${consulta({ tipo, hoy: hoyISO() })}`);
  if (carga.fase === 'nada') return null;
  const titulo = t('aging.title');
  return (
    <Card
      class={cx('p-4', cls)}
      data-cartera="antiguedad"
      aria-busy={carga.fase === 'cargando'}
      aria-labelledby="heading-antiguedad"
    >
      <div class="mb-3 flex flex-wrap items-center justify-between gap-2">
        <h3 id="heading-antiguedad" class="text-text-muted text-xs font-medium">
          {titulo}
        </h3>
        {conPagos ? (
          <SegmentedControl
            size="sm"
            etiquetadoPor="heading-antiguedad"
            valor={tipo}
            onChange={setTipo}
            opciones={[
              { valor: 'cobros', rotulo: t('aging.receivables') },
              { valor: 'pagos', rotulo: t('aging.payables') },
            ]}
          />
        ) : null}
      </div>
      {carga.fase === 'cargando' ? (
        <div aria-hidden="true">
          <Skeleton width="100%" height="7.5rem" />
        </div>
      ) : carga.datos.total === 0 ? (
        <EmptyState compact title={t('aging.none')} />
      ) : (
        <>
          <p class="text-text mb-3 text-sm tabular-nums">
            {t('aging.overdue', { amount: formatearDinero(carga.datos.vencido, locale) })}
          </p>
          <ul class="space-y-2">
            {carga.datos.tramos.map((tr) => (
              <li
                key={tr.tramo}
                data-tramo={tr.tramo}
                class="grid grid-cols-[8rem_1fr_auto] items-center gap-2 text-xs"
              >
                {facturas && onAbrir && tr.centimos !== 0 ? (
                  <button
                    type="button"
                    class="sytue-focus-ring text-primary-text min-h-[24px] truncate rounded-sm text-left hover:underline pointer-coarse:min-h-[max(44px,2.75rem)]"
                    aria-label={t('aging.show', { name: t(ROTULO_TRAMO[tr.tramo]) })}
                    title={t('aging.show', { name: t(ROTULO_TRAMO[tr.tramo]) })}
                    onClick={() => setAbierto(tr.tramo)}
                  >
                    {t(ROTULO_TRAMO[tr.tramo])}
                  </button>
                ) : (
                  <span class="text-text-muted truncate">{t(ROTULO_TRAMO[tr.tramo])}</span>
                )}
                <span class="bg-bg-subtle h-2 overflow-hidden rounded-full" aria-hidden="true">
                  <span
                    class={cx('block h-full rounded-full', TONO_TRAMO[tr.tramo])}
                    style={{ width: `${anchoDeTramo(tr.centimos, carga.datos.total)}%` }}
                  />
                </span>
                <span class="text-text text-right tabular-nums">
                  {formatearDinero(tr.centimos, locale)}
                </span>
              </li>
            ))}
          </ul>
        </>
      )}
      {abierto && facturas && onAbrir ? (
        <FacturasDeTramo
          modelo={facturas}
          tramo={abierto}
          locale={locale}
          t={t}
          onCerrar={() => setAbierto(null)}
          onAbrir={onAbrir}
        />
      ) : null}
    </Card>
  );
}

const MODELO_DE = { cobros: 'factura_venta', pagos: 'factura_compra' } as const;

/** Lo que cuenta de una factura para saber cuándo se cobra y cuánto. */
function abiertaDe(r: Registro): Abierta {
  const cadena = (v: unknown): string => (typeof v === 'string' ? v : '');
  return {
    total: Number(r.data['total'] ?? 0),
    vencimiento: cadena(r.data['vencimiento']),
    fecha: cadena(r.data['fecha']),
  };
}

/** Las facturas de un tramo, las más antiguas primero; pulsar una la abre. */
function FacturasDeTramo({
  modelo,
  tramo,
  locale,
  t,
  onCerrar,
  onAbrir,
}: {
  modelo: Modelo;
  tramo: TramoAntiguedad;
  locale: Locale;
  t: Traducir;
  onCerrar: () => void;
  onAbrir: (modelo: string, id: string) => void;
}): JSX.Element {
  const [datos, setDatos] = useState<Todas | null>(null);
  const [error, setError] = useState('');
  useEffect(() => {
    const abort = new AbortController();
    traerAbiertas(modelo.clave, estadosAbiertos(modelo), abort.signal)
      .then(setDatos)
      .catch((e: unknown) => {
        if (!abort.signal.aborted) setError(mensajeDeError(e, t));
      });
    return () => abort.abort();
  }, [modelo, t]);
  const hoy = hoyISO();
  const dia = (r: Registro): string => diaDePago(abiertaDe(r), hoy);
  const suyas = (datos?.registros ?? [])
    .filter((r) => tramoDe(abiertaDe(r), hoy) === tramo)
    .sort((a, b) => (dia(a) < dia(b) ? -1 : dia(a) > dia(b) ? 1 : 0));
  const contraparte = modelo.clave === 'factura_venta' ? 'cliente' : 'proveedor';
  return (
    <Modal
      open
      onClose={onCerrar}
      title={`${modelo.etiqueta} · ${t(ROTULO_TRAMO[tramo])}`}
      footer={<Button onClick={onCerrar}>{t('action.close')}</Button>}
    >
      {error ? (
        <InlineHelp tone="danger">{error}</InlineHelp>
      ) : !datos ? (
        <Skeleton width="100%" height="8rem" />
      ) : (
        <div class="space-y-3">
          {datos.completo ? null : (
            <InlineHelp tone="warning">
              {t('data.partial', { n: datos.registros.length })}
            </InlineHelp>
          )}
          {suyas.length === 0 ? (
            <EmptyState compact title={t('aging.none')} />
          ) : (
            <ul class="divide-border divide-y text-sm" data-facturas={suyas.length}>
              {suyas.map((r) => {
                const dias = diasEntre(dia(r), hoy);
                return (
                  <li key={r.id}>
                    <button
                      type="button"
                      class="sytue-focus-ring hover:bg-bg-subtle flex w-full flex-wrap items-baseline gap-x-3 gap-y-1 px-1 py-1.5 text-left pointer-coarse:min-h-[max(44px,2.75rem)]"
                      onClick={() => onAbrir(modelo.clave, r.id)}
                    >
                      <span class="text-text font-mono text-xs">{r.ref || nombreDe(r)}</span>
                      <span class="text-text mr-auto min-w-0 break-words">
                        {datos.etiquetas[String(r.data[contraparte] ?? '')] ?? ''}
                      </span>
                      <span class="text-text-muted text-xs">
                        {dias > 0 ? t('due.overdue', { n: dias }) : formatearFecha(dia(r), locale)}
                      </span>
                      <span class="text-text tabular-nums">
                        {formatearDinero(abiertaDe(r).total, locale)}
                      </span>
                    </button>
                  </li>
                );
              })}
            </ul>
          )}
          {suyas.length > 0 && datos.completo ? (
            <p class="text-text flex justify-between text-sm font-semibold">
              <span>{t('balance.total')}</span>
              <span class="tabular-nums">
                {formatearDinero(
                  suyas.reduce((n, r) => n + abiertaDe(r).total, 0),
                  locale,
                )}
              </span>
            </p>
          ) : null}
        </div>
      )}
    </Modal>
  );
}

/**
 * Cuándo entra y sale lo pendiente, por semanas (`prevision` de lib/cuentas.ts). Reparte
 * las facturas abiertas por su vencimiento y no adivina nada más: ni nóminas, ni impuestos,
 * ni quién paga tarde, y se dice. Si no se han podido leer todas, también: un total parcial
 * presentado como total es peor que ninguno.
 */
export function PrevisionCobros({
  locale,
  t,
  ventas,
  compras,
  class: cls,
}: {
  locale: Locale;
  t: Traducir;
  ventas: Modelo;
  /** Sin las facturas de proveedor solo se prevé lo que entra. */
  compras?: Modelo | undefined;
  class?: string;
}): JSX.Element | null {
  const [datos, setDatos] = useState<{ cobros: Todas; pagos: Todas } | null>(null);
  const [fallo, setFallo] = useState(false);
  useEffect(() => {
    const abort = new AbortController();
    const de = (m: Modelo | undefined): Promise<Todas> =>
      m
        ? traerAbiertas(m.clave, estadosAbiertos(m), abort.signal)
        : Promise.resolve({ registros: [], etiquetas: {}, completo: true });
    Promise.all([de(ventas), de(compras)])
      .then(([cobros, pagos]) => setDatos({ cobros, pagos }))
      .catch(() => {
        if (!abort.signal.aborted) setFallo(true);
      });
    return () => abort.abort();
  }, [ventas, compras]);
  if (fallo) return null;
  const hoy = hoyISO();
  const filas = datos
    ? prevision(datos.cobros.registros.map(abiertaDe), datos.pagos.registros.map(abiertaDe), hoy)
    : [];
  const vacia = datos && datos.cobros.registros.length + datos.pagos.registros.length === 0;
  const leidas = datos ? datos.cobros.registros.length + datos.pagos.registros.length : 0;
  return (
    <Card
      class={cx('p-4', cls)}
      data-cartera="prevision"
      aria-busy={!datos}
      aria-labelledby="heading-prevision"
    >
      <h3 id="heading-prevision" class="text-text-muted text-xs font-medium">
        {t('forecast.title')}
      </h3>
      <p class="text-text-subtle mt-1 mb-3 text-xs">{t('forecast.notice')}</p>
      {!datos ? (
        <div aria-hidden="true">
          <Skeleton width="100%" height="12rem" />
        </div>
      ) : vacia ? (
        <EmptyState compact title={t('aging.none')} />
      ) : (
        <>
          {datos.cobros.completo && datos.pagos.completo ? null : (
            <div class="mb-3">
              <InlineHelp tone="warning">{t('data.partial', { n: leidas })}</InlineHelp>
            </div>
          )}
          <div class="max-w-full overflow-x-auto" data-scroll-x>
            <table class="w-full text-xs">
              <thead>
                <tr class="border-border text-text-muted border-b">
                  <th scope="col" class="py-1.5 pr-3 text-left font-medium">
                    {t('tasks.due')}
                  </th>
                  {(
                    [
                      'aging.receivables',
                      'aging.payables',
                      'balance.balance',
                      'forecast.running',
                    ] as const
                  ).map((c) => (
                    <th key={c} scope="col" class="py-1.5 pl-3 text-right font-medium">
                      {t(c)}
                    </th>
                  ))}
                </tr>
              </thead>
              <tbody>
                {filas.map((f) => (
                  <tr
                    key={f.tramo + f.desde}
                    class="border-border-subtle border-b"
                    data-prevision={f.tramo}
                  >
                    <th
                      scope="row"
                      class="text-text py-1.5 pr-3 text-left font-normal whitespace-nowrap"
                    >
                      {f.tramo === 'vencido'
                        ? t('account.overdue')
                        : f.tramo === 'despues'
                          ? t('forecast.later')
                          : t('forecast.weekOf', { date: formatearFecha(f.desde, locale) })}
                    </th>
                    {[f.cobros, f.pagos, f.neto, f.acumulado].map((n, i) => (
                      <td
                        key={i}
                        class={cx(
                          'py-1.5 pl-3 text-right whitespace-nowrap tabular-nums',
                          n < 0 ? 'text-danger-text' : 'text-text',
                          i === 3 && 'font-semibold',
                        )}
                      >
                        {n === 0 && i < 3 ? '—' : formatearDinero(n, locale)}
                      </td>
                    ))}
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </>
      )}
    </Card>
  );
}

/** Los productos por debajo de su stock mínimo, en la portada. Sin ninguno, no se pinta. */
export function BajoMinimo({
  t,
  onVerProductos,
  class: cls,
}: {
  t: Traducir;
  /** Abre la lista de productos. */
  onVerProductos?: () => void;
  class?: string;
}): JSX.Element | null {
  const carga = useLectura<{ productos: ProductoBajoMinimo[] | null }>('inventario/bajo-minimo');
  if (carga.fase === 'nada') return null;
  const productos = carga.fase === 'lista' ? (carga.datos.productos ?? []) : [];
  if (carga.fase === 'lista' && productos.length === 0) return null;
  return (
    <Card
      class={cx('p-4', cls)}
      data-cartera="bajo-minimo"
      aria-busy={carga.fase === 'cargando'}
      aria-labelledby="heading-bajo-minimo"
    >
      <div class="mb-3 flex items-baseline justify-between gap-2">
        <h3 id="heading-bajo-minimo" class="text-text-muted text-xs font-medium">
          {t('stock.title')}
        </h3>
        {carga.fase === 'lista' ? <Badge tone="danger">{productos.length}</Badge> : null}
      </div>
      {carga.fase === 'cargando' ? (
        <div aria-hidden="true">
          <Skeleton width="100%" height="7.5rem" />
        </div>
      ) : (
        <ul class="divide-border divide-y text-sm">
          {productos.slice(0, 6).map((p) => (
            <li key={p.id} class="flex items-baseline justify-between gap-3 py-1.5">
              <span class="text-text min-w-0 truncate">{p.nombre}</span>
              <span class="text-text-muted shrink-0 text-xs tabular-nums">
                {t('stock.levels', {
                  stock: `${p.stock}${p.unidad ? ` ${p.unidad}` : ''}`,
                  min: p.minimo,
                })}
              </span>
            </li>
          ))}
        </ul>
      )}
      {onVerProductos && productos.length > 6 ? (
        <button
          type="button"
          class="sytue-focus-ring text-primary-text mt-2 text-xs font-medium hover:underline"
          onClick={onVerProductos}
        >
          {t('stock.more', { count: productos.length - 6 })}
        </button>
      ) : null}
    </Card>
  );
}

/** Una línea de cifras de un lado del estado de cuenta. */
function CifrasCuenta({
  titulo,
  r,
  locale,
  t,
}: {
  titulo: string;
  r: ResumenCuenta;
  locale: Locale;
  t: Traducir;
}): JSX.Element {
  const cifras: [Parameters<Traducir>[0], number, boolean][] = [
    ['account.invoiced', r.facturado, false],
    ['account.paid', r.pagado, false],
    ['account.pending', r.pendiente, false],
    ['account.overdue', r.vencido, r.vencido > 0],
  ];
  return (
    <div>
      <h4 class="text-text-muted mb-1 text-xs font-medium">{titulo}</h4>
      <dl class="grid grid-cols-2 gap-x-4 gap-y-1 text-sm sm:grid-cols-4">
        {cifras.map(([clave, valor, alerta]) => (
          <div key={clave}>
            <dt class="text-text-subtle text-xs">{t(clave)}</dt>
            <dd class={cx('tabular-nums', alerta ? 'text-danger-text font-semibold' : 'text-text')}>
              {formatearDinero(valor, locale)}
            </dd>
          </div>
        ))}
      </dl>
    </div>
  );
}

/** Si un lado del estado de cuenta tiene algo que contar. */
const conMovimiento = (r: ResumenCuenta): boolean => r.facturado !== 0;

/**
 * El estado de cuenta de un contacto, en su ficha: lo de los dos lados y sus facturas.
 * Pulsar una factura la abre (`onAbrir`).
 */
export function EstadoCuentaContacto({
  contactoId,
  locale,
  t,
  etiquetaEstado,
  onAbrir,
}: {
  contactoId: string;
  locale: Locale;
  t: Traducir;
  /** El nombre de un estado de un modelo de factura, en el idioma de quien mira. */
  etiquetaEstado: (modelo: string, estado: string) => string;
  onAbrir?: (modelo: string, id: string) => void;
}): JSX.Element | null {
  const carga = useLectura<EstadoCuenta>(
    `contacto/${contactoId}/estado-cuenta${consulta({ hoy: hoyISO() })}`,
  );
  if (carga.fase === 'nada') return null;
  return (
    <section
      class="border-border mt-6 border-t pt-4"
      aria-labelledby="heading-estado-cuenta"
      aria-busy={carga.fase === 'cargando'}
      data-cartera="estado-cuenta"
    >
      <h3 id="heading-estado-cuenta" class="text-text mb-3 text-sm font-semibold">
        {t('account.title')}
      </h3>
      {carga.fase === 'cargando' ? (
        <Skeleton width="100%" height="4rem" />
      ) : carga.datos.documentos.length === 0 ? (
        <EmptyState compact title={t('account.empty')} />
      ) : (
        <div class="space-y-4">
          {conMovimiento(carga.datos.ventas) ? (
            <CifrasCuenta
              titulo={t('account.sales')}
              r={carga.datos.ventas}
              locale={locale}
              t={t}
            />
          ) : null}
          {conMovimiento(carga.datos.compras) ? (
            <CifrasCuenta
              titulo={t('account.purchases')}
              r={carga.datos.compras}
              locale={locale}
              t={t}
            />
          ) : null}
          <ul class="divide-border divide-y text-sm">
            {carga.datos.documentos.map((d) => (
              <li key={d.id}>
                <button
                  type="button"
                  class="sytue-focus-ring hover:bg-bg-subtle flex w-full flex-wrap items-baseline gap-x-3 gap-y-1 px-1 py-1.5 text-left"
                  onClick={() => onAbrir?.(d.modelo, d.id)}
                  disabled={!onAbrir}
                >
                  <span class="text-text font-mono text-xs">{d.ref || '—'}</span>
                  <span class="text-text-muted text-xs">{formatearFecha(d.fecha, locale)}</span>
                  <span class="mr-auto">
                    <Badge tone={d.dias_vencida > 0 ? 'danger' : 'neutral'}>
                      {d.dias_vencida > 0
                        ? t('due.overdue', { n: d.dias_vencida })
                        : etiquetaEstado(d.modelo, d.estado)}
                    </Badge>
                  </span>
                  <span class="text-text tabular-nums">{formatearDinero(d.total, locale)}</span>
                </button>
              </li>
            ))}
          </ul>
          {carga.datos.recortado ? (
            <p class="text-text-subtle text-xs">{t('account.truncated')}</p>
          ) : null}
        </div>
      )}
    </section>
  );
}
