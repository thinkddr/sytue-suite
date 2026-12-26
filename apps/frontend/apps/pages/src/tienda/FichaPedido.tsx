/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La ficha de un pedido y su albarán para imprimir. Lleva datos personales: se pintan los que ya trajo
 * la lista, y no van a la dirección, a los registros ni al almacenamiento del navegador.
 */
import { createPortal, type ComponentChildren, type JSX } from 'preact';
import { useEffect, useState } from 'preact/hooks';
import { Badge, Button, InlineHelp, Modal, Table, useUltimo } from '@sytue/ui';
import {
  formatCurrency,
  formatDate,
  formatDateTime,
  formatPercent,
  intlTag,
  type Locale,
} from '@sytue/i18n';
import type { DatosLegales } from '../lib/ficha.js';
import { lineasDeDireccion, nombreDeLinea } from '../lib/ventas.js';
import type { Order, OrderLine, Traductor } from './tipos.js';

interface Props {
  pedido: Order;
  locale: Locale;
  t: Traductor;
  /** Estado ya rotulado, como en la lista. */
  estado: ComponentChildren;
  /** Datos legales de la tienda, para el remitente del albarán. */
  remitente?: DatosLegales;
  onCerrar: () => void;
}

function nombrePais(locale: Locale, codigo: string): string {
  try {
    return new Intl.DisplayNames([intlTag(locale)], { type: 'region' }).of(codigo) ?? codigo;
  } catch {
    // Lo escribió quien compró: si no es un código, vale tal cual.
    return codigo;
  }
}

export function FichaPedido({
  pedido,
  locale,
  t,
  estado,
  remitente,
  onCerrar,
}: Props): JSX.Element {
  const [imprimiendo, setImprimiendo] = useState(false);
  const importe = (cents: number) => formatCurrency(locale, cents / 100, pedido.currency || 'EUR');
  const pais = (codigo: string) => nombrePais(locale, codigo);
  const entrega = lineasDeDireccion(pedido.shipping_address, pais);
  const factura = pedido.invoice ?? {};
  const textoDe = (v: unknown) => (typeof v === 'string' ? v : '');
  const nombresMetodo = pedido.shipping_method?.name ?? {};
  const metodo = nombresMetodo[locale] || nombresMetodo.es || Object.values(nombresMetodo)[0] || '';
  const lineas = pedido.lines ?? [];
  const cuotas = Object.entries(pedido.vat_breakdown ?? {});

  const bloque = (titulo: string, renglones: (string | undefined)[]) => {
    const con = renglones.filter(Boolean);
    return con.length ? (
      <section class="min-w-0">
        <h3 class="sytue-overline text-text-muted">{titulo}</h3>
        {con.map((r, i) => (
          <p key={i} class="text-text text-sm break-words">
            {r}
          </p>
        ))}
      </section>
    ) : null;
  };
  const total = (rotulo: string, cents: number | undefined, fuerte = false) =>
    cents === undefined ? null : (
      <div class={`flex justify-between gap-4 ${fuerte ? 'text-text font-semibold' : ''}`}>
        <dt>{rotulo}</dt>
        <dd class="tabular-nums">{importe(cents)}</dd>
      </div>
    );

  return (
    <Modal
      open
      size="lg"
      title={t('orders.detail_title', { numero: pedido.number })}
      onClose={onCerrar}
      footer={
        <>
          <Button variant="ghost" onClick={onCerrar}>
            {t('forms.close')}
          </Button>
          <Button variant="primary" onClick={() => setImprimiendo(true)}>
            {t('orders.print_note')}
          </Button>
        </>
      }
    >
      <div class="space-y-5">
        <div class="flex flex-wrap items-center gap-2">
          {estado}
          {pedido.test ? <Badge tone="warning">{t('orders.test_badge')}</Badge> : null}
          <span class="text-text-muted text-sm">{formatDateTime(locale, pedido.created_at)}</span>
        </div>
        {pedido.oversold ? <InlineHelp tone="warning">{t('orders.oversold')}</InlineHelp> : null}
        <div class="grid grid-cols-1 gap-5 sm:grid-cols-3">
          {bloque(t('orders.col_buyer'), [
            pedido.buyer_name,
            pedido.buyer_email,
            pedido.buyer_phone,
          ])}
          {bloque(t('orders.shipping'), [metodo, ...entrega])}
          {bloque(t('orders.invoice'), [
            textoDe(factura.name),
            textoDe(factura.tax_id),
            ...lineasDeDireccion(factura.address, pais),
          ])}
        </div>
        <Table<OrderLine>
          caption={t('orders.lines')}
          rows={lineas}
          rowKey={(l) => String(l.position)}
          columns={[
            {
              key: 'nombre',
              header: t('store.col_name'),
              cell: (l) => (
                <>
                  <div class="font-medium">{nombreDeLinea(l)}</div>
                  <div class="text-text-muted text-xs">{l.sku}</div>
                </>
              ),
            },
            { key: 'cantidad', header: t('orders.qty'), align: 'end', cell: (l) => l.quantity },
            {
              key: 'precio',
              header: t('store.col_price'),
              align: 'end',
              cell: (l) => importe(l.unit_price_cents),
            },
            {
              key: 'total',
              header: t('orders.col_total'),
              align: 'end',
              cell: (l) => importe(l.total_cents),
            },
          ]}
        />
        <dl class="text-text-muted ml-auto max-w-xs space-y-1 text-sm">
          {total(t('orders.subtotal'), pedido.subtotal_cents)}
          {total(t('orders.shipping'), pedido.shipping_cents)}
          {total(t('orders.col_total'), pedido.total_cents, true)}
          {cuotas.map(([tasa, cents]) => (
            <div key={tasa} class="flex justify-between gap-4 text-xs">
              <dt>
                {t('store.col_vat')} {formatPercent(locale, Number(tasa) / 100)}
              </dt>
              <dd class="tabular-nums">{importe(cents)}</dd>
            </div>
          ))}
        </dl>
      </div>
      {imprimiendo ? (
        <Albaran
          t={t}
          titulo={t('orders.note_title', { numero: pedido.number })}
          fecha={formatDate(locale, pedido.created_at)}
          prueba={pedido.test}
          metodo={metodo}
          lineas={lineas}
          de={[
            remitente?.holder_name,
            remitente?.tax_id,
            ...lineasDeDireccion({ ...remitente?.address, country: remitente?.country }, pais),
            remitente?.phone,
            remitente?.email,
          ]}
          // La dirección de entrega puede traer su propio nombre: es a quien hay que llevarlo.
          para={[
            entrega.includes(pedido.buyer_name) ? undefined : pedido.buyer_name,
            ...entrega,
            pedido.buyer_phone,
          ]}
          onFin={() => setImprimiendo(false)}
        />
      ) : null}
    </Modal>
  );
}

/**
 * La hoja que se imprime. Solo existe mientras se imprime, y mientras tanto el resto de la página
 * queda fuera del papel. Va sin importes: acompaña al paquete, y puede ser un regalo.
 */
function Albaran({
  t,
  titulo,
  fecha,
  prueba,
  metodo,
  lineas,
  de,
  para,
  onFin,
}: {
  t: Traductor;
  titulo: string;
  fecha: string;
  prueba: boolean;
  metodo: string;
  lineas: OrderLine[];
  de: (string | undefined)[];
  para: (string | undefined)[];
  onFin: () => void;
}): JSX.Element {
  const fin = useUltimo(onFin);
  useEffect(() => {
    const otros = [...document.body.children].filter((el) => !el.matches('[data-albaran]'));
    const tapados = otros.filter((el) => !el.classList.contains('sytue-no-print'));
    tapados.forEach((el) => el.classList.add('sytue-no-print'));
    // En un teléfono `print()` vuelve antes de haber impreso: la hoja se quita con `afterprint`.
    const terminar = () => fin.current();
    window.addEventListener('afterprint', terminar);
    window.print();
    return () => {
      window.removeEventListener('afterprint', terminar);
      tapados.forEach((el) => el.classList.remove('sytue-no-print'));
    };
  }, [fin]);

  const direccion = (rotulo: string, renglones: (string | undefined)[]) => (
    <div class="min-w-0 flex-1">
      <h2 class="text-sm font-semibold">{rotulo}</h2>
      {renglones.filter(Boolean).map((r, i) => (
        <p key={i} class="text-sm break-words">
          {r}
        </p>
      ))}
    </div>
  );

  return createPortal(
    <div class="sytue-solo-print hidden" data-albaran="" aria-hidden="true">
      <h1 class="text-xl font-semibold">{titulo}</h1>
      <p class="mt-1 mb-6 text-sm">
        {fecha}
        {metodo ? ` · ${metodo}` : ''}
        {prueba ? ` · ${t('orders.test_badge')}` : ''}
      </p>
      <div class="mb-6 flex gap-8">
        {direccion(t('orders.from'), de)}
        {direccion(t('orders.to'), para)}
      </div>
      <table class="w-full border-collapse text-sm">
        <thead>
          <tr class="border-border-strong border-b text-left">
            <th scope="col" class="py-2">
              {t('store.col_name')}
            </th>
            <th scope="col" class="py-2">
              {t('store.sku')}
            </th>
            <th scope="col" class="py-2 text-right">
              {t('orders.qty')}
            </th>
          </tr>
        </thead>
        <tbody>
          {lineas.map((l) => (
            <tr key={l.position} class="border-border border-b">
              <td class="py-2 pr-4">{nombreDeLinea(l)}</td>
              <td class="py-2 pr-4">{l.sku}</td>
              <td class="py-2 text-right tabular-nums">{l.quantity}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>,
    document.body,
  );
}
