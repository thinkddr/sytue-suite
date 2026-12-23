/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Dos diálogos de la caja: cerrarla con su arqueo y las ventas aparcadas.
 *
 * El arqueo compara lo contado con lo que debería haber (el fondo con el que se abrió más lo
 * cobrado en efectivo) y pregunta antes de cerrar. Lo contado queda en el historial de la
 * sesión, y lo escribe el servicio en la MISMA operación que la cierra: no hay caja cerrada
 * sin su arqueo ni arqueo de una caja que sigue abierta. Fyne: `tpv_caja.go`.
 */
import type { JSX } from 'preact';
import { useEffect, useId, useState } from 'preact/hooks';
import {
  Button,
  cx,
  EmptyState,
  FieldGroup,
  InlineHelp,
  Input,
  Modal,
  Skeleton,
  useConfirm,
} from '@sytue/ui';
import type { Locale } from '@sytue/i18n';
import type { T } from '../i18n/index.js';
import { api, ErrorApi, mensajeDeError } from '../lib/api.js';
import type { VentaAparcada } from '../lib/aparcadas.js';
import { descuadreDe } from '../lib/cuentas.js';
import { aCentimos, formatearDinero, formatearFecha } from './formato.js';
import type { Registro } from './tipos.js';

/** Los importes de una sesión; lo que falta vale cero. */
const centimos = (r: Registro, clave: string): number => Number(r.data[clave] ?? 0);

export function CerrarCaja({
  sesion,
  locale,
  t,
  onCerrar,
  onCerrada,
}: {
  sesion: Registro;
  locale: Locale;
  t: T;
  onCerrar: () => void;
  /** La caja ya está cerrada (la cerró esto, u otra persona mientras tanto). */
  onCerrada: (mensaje: string) => void;
}): JSX.Element {
  const id = useId();
  const { confirmar, dialogo } = useConfirm();
  // Lo que lleva la caja AHORA: la lista de cajas se leyó al entrar en el TPV.
  const [caja, setCaja] = useState<Registro | null>(null);
  const [fondo, setFondo] = useState('');
  const [contado, setContado] = useState('');
  const [tocado, setTocado] = useState(false);
  const [cerrando, setCerrando] = useState(false);
  const [fallo, setFallo] = useState('');
  const [intento, setIntento] = useState(0);
  const dinero = (n: number): string => formatearDinero(n, locale);

  useEffect(() => {
    let vivo = true;
    api<Registro>(`sesion_tpv/${sesion.id}`)
      .then((r) => {
        if (vivo) setCaja(r);
      })
      .catch((e: unknown) => {
        if (vivo) setFallo(mensajeDeError(e, t));
      });
    return () => {
      vivo = false;
    };
  }, [sesion.id, intento, t]);

  const cFondo = fondo.trim() === '' ? 0 : aCentimos(fondo);
  const cContado = aCentimos(contado);
  const malFondo = cFondo === null || cFondo < 0;
  const malContado = cContado === null || cContado < 0;
  const efectivo = caja ? centimos(caja, 'efectivo') : 0;
  const descuadre = malFondo || malContado ? null : descuadreDe(cContado, cFondo, efectivo);
  /** «Cuadra», «Sobran 1,00 €» o «Faltan 1,00 €»: el signo solo no lo entiende todo el mundo. */
  const rotulo = (d: number): string =>
    d === 0
      ? t('balance.squares')
      : t(d > 0 ? 'pos.cashOver' : 'pos.cashShort', { amount: dinero(Math.abs(d)) });

  async function cerrar(): Promise<void> {
    setTocado(true);
    if (!caja || cerrando || descuadre === null || cContado === null || cFondo === null) return;
    if (
      !(await confirmar({
        titulo: t('pos.closeRegister'),
        mensaje: t('pos.closeConfirm', { result: rotulo(descuadre) }),
        confirmLabel: t('pos.closeRegister'),
        tone: 'danger',
      }))
    )
      return;
    setCerrando(true);
    setFallo('');
    try {
      await api('tpv/cerrar', {
        method: 'POST',
        body: JSON.stringify({
          sesion: caja.id,
          efectivo,
          contado: cContado,
          nota: t('pos.closeNote', {
            counted: dinero(cContado),
            float: dinero(cFondo),
            cash: dinero(efectivo),
            result: rotulo(descuadre),
          }),
        }),
      });
      onCerrada(t('pos.registerClosed', { result: rotulo(descuadre) }));
    } catch (e) {
      if (e instanceof ErrorApi && e.codigo === 'caja_cerrada') {
        onCerrada(mensajeDeError(e, t));
        return;
      }
      setFallo(mensajeDeError(e, t));
      // Entró otra venta: se vuelve a leer lo cobrado y se conserva lo escrito.
      if (e instanceof ErrorApi && e.codigo === 'caja_cambiada') setIntento((n) => n + 1);
      setCerrando(false);
    }
  }

  return (
    <Modal
      open
      onClose={onCerrar}
      size="sm"
      title={t('pos.closeRegister')}
      footer={
        <>
          <Button variant="ghost" onClick={onCerrar}>
            {t('ui.cancel')}
          </Button>
          <Button
            variant="primary"
            loading={cerrando}
            disabled={!caja}
            onClick={() => void cerrar()}
          >
            {t('pos.closeRegister')}
          </Button>
        </>
      }
    >
      <form
        class="flex flex-col gap-3"
        onSubmit={(e) => {
          e.preventDefault();
          void cerrar();
        }}
      >
        <p class="text-text-muted text-sm">
          {String(sesion.data.caja ?? '')} · {sesion.ref}
        </p>
        <FieldGroup
          label={t('pos.openingFloat')}
          htmlFor={`${id}-fondo`}
          {...(tocado && malFondo ? { error: t('pos.amountInvalid') } : {})}
        >
          <Input
            id={`${id}-fondo`}
            inputMode="decimal"
            value={fondo}
            invalid={tocado && malFondo}
            placeholder="0"
            onInput={(e) => setFondo(e.currentTarget.value)}
          />
        </FieldGroup>
        <FieldGroup
          label={t('pos.countedCash')}
          htmlFor={`${id}-contado`}
          required
          {...(tocado && malContado ? { error: t('pos.amountInvalid') } : {})}
        >
          <Input
            id={`${id}-contado`}
            inputMode="decimal"
            value={contado}
            invalid={tocado && malContado}
            onInput={(e) => setContado(e.currentTarget.value)}
          />
        </FieldGroup>
        {caja ? (
          <dl class="border-border space-y-1 border-t pt-3 text-sm" aria-live="polite">
            {(
              [
                ['pos.cashSales', efectivo],
                ['pos.expectedCash', efectivo + (cFondo ?? 0)],
              ] as const
            ).map(([clave, valor]) => (
              <div key={clave} class="flex justify-between gap-3">
                <dt class="text-text-muted">{t(clave)}</dt>
                <dd class="text-text tabular-nums">{dinero(valor)}</dd>
              </div>
            ))}
            <div class="flex justify-between gap-3 font-semibold" data-descuadre={descuadre ?? ''}>
              <dt class="text-text">{t('pos.cashDifference')}</dt>
              <dd class={cx('tabular-nums', descuadre ? 'text-danger-text' : 'text-text')}>
                {descuadre === null ? '—' : rotulo(descuadre)}
              </dd>
            </div>
          </dl>
        ) : fallo ? null : (
          <Skeleton width="100%" height="4rem" />
        )}
        {fallo ? <InlineHelp tone="danger">{fallo}</InlineHelp> : null}
      </form>
      {dialogo}
    </Modal>
  );
}

/** Las ventas aparcadas de esta caja: recuperar una o descartarla. */
export function VentasAparcadas({
  ventas,
  ocupada,
  bloqueada,
  error,
  locale,
  t,
  onCerrar,
  onRecuperar,
  onDescartar,
}: {
  ventas: readonly VentaAparcada[];
  /** El id de la que se está recuperando. */
  ocupada: string;
  /** Hay una venta a medias en la cesta: primero se termina o se aparca. */
  bloqueada: boolean;
  error: string;
  locale: Locale;
  t: T;
  onCerrar: () => void;
  onRecuperar: (v: VentaAparcada) => void;
  onDescartar: (v: VentaAparcada) => void;
}): JSX.Element {
  const { confirmar, dialogo } = useConfirm();
  const total = (v: VentaAparcada): number =>
    v.lineas.reduce((n, l) => n + l.precio * l.cantidad, 0);
  return (
    <Modal open onClose={onCerrar} title={t('park.title')}>
      <div class="space-y-3">
        <p class="text-text-muted text-sm">{t('park.hint')}</p>
        {bloqueada && ventas.length > 0 ? (
          <InlineHelp tone="warning">{t('park.currentFirst')}</InlineHelp>
        ) : null}
        {error ? <InlineHelp tone="danger">{error}</InlineHelp> : null}
        {ventas.length === 0 ? (
          <EmptyState compact title={t('park.empty')} />
        ) : (
          <ul class="divide-border divide-y">
            {ventas.map((v) => (
              <li
                key={v.id}
                class="flex flex-wrap items-center justify-between gap-2 py-2"
                data-aparcada={v.id}
              >
                <div class="min-w-0 flex-1 basis-48">
                  <p class="text-text text-sm font-medium break-words">
                    {v.nombreCliente || v.lineas.map((l) => l.nombre).join(', ')}
                  </p>
                  <p class="text-text-muted text-xs">
                    {formatearFecha(v.cuando, locale, true)} ·{' '}
                    {t('park.items', { count: v.lineas.reduce((n, l) => n + l.cantidad, 0) })} ·{' '}
                    <span class="tabular-nums">{formatearDinero(total(v), locale)}</span>
                  </p>
                </div>
                <div class="flex gap-2">
                  <Button
                    size="sm"
                    variant="secondary"
                    disabled={bloqueada || ocupada !== ''}
                    loading={ocupada === v.id}
                    onClick={() => onRecuperar(v)}
                  >
                    {t('action.open')}
                  </Button>
                  <Button
                    size="sm"
                    variant="ghost"
                    disabled={ocupada !== ''}
                    onClick={() => {
                      void confirmar({
                        titulo: t('form.discard'),
                        mensaje: t('park.discardConfirm'),
                        confirmLabel: t('form.discard'),
                        tone: 'danger',
                      }).then((si) => si && onDescartar(v));
                    }}
                  >
                    {t('form.discard')}
                  </Button>
                </div>
              </li>
            ))}
          </ul>
        )}
      </div>
      {dialogo}
    </Modal>
  );
}
