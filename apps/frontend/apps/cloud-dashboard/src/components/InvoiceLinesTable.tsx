/**
 * InvoiceLinesTable — desglose de líneas de una factura con el primitivo Table
 * de @sytue/ui + fila de totales (summaryRow). Etiqueta legible de cada métrica
 * vía la tabla local pricing.ts (solo para el nombre; los importes son los de la
 * factura real). Render estático, sin hidratar. docs/design.md §9.
 *
 * La cuota del plan es una fila más: el total la incluye, y sin ella las líneas no
 * sumaban lo que ponía debajo.
 */
import { Table } from '@sytue/ui';
import type { TableColumn } from '@sytue/ui';
import type { Locale } from '@sytue/i18n';
import type { InvoiceLine } from '../lib/cloud.js';
import { metricLabel, useT } from '../i18n/index.js';
import { metricUnit } from '../lib/pricing.js';
import { formatEur, formatPrecio, formatNumber } from '../lib/format.js';

/** La fila de la cuota del plan: no es una métrica, y ninguna puede llamarse así. */
const CUOTA = ' cuota';

export default function InvoiceLinesTable({
  lines,
  planFee = 0,
  total,
  locale,
}: {
  lines: InvoiceLine[];
  /** Cuota del plan, si la factura la lleva (`cuotaDeFactura`). */
  planFee?: number;
  total: number;
  /** Idioma ya negociado en el servidor (llega por props desde la página). */
  locale: Locale;
}) {
  const t = useT(locale);
  const columns: TableColumn<InvoiceLine>[] = [
    {
      key: 'concept',
      header: t('invoice.col.concept'),
      cell: (l) => (l.metric === CUOTA ? t('invoice.planFee') : metricLabel(t, l.metric)),
    },
    {
      key: 'usage',
      header: t('invoice.col.usage'),
      align: 'end',
      cell: (l) =>
        l.metric === CUOTA
          ? ''
          : `${formatNumber(locale, l.quantity)} ${metricUnit(t, l.metric)}`.trim(),
    },
    {
      key: 'price',
      header: t('invoice.col.unitPrice'),
      align: 'end',
      cell: (l) => (l.metric === CUOTA ? '' : formatPrecio(locale, l.unitPriceEur)),
    },
    {
      key: 'subtotal',
      header: t('invoice.col.subtotal'),
      align: 'end',
      cell: (l) => formatEur(locale, l.subtotalEur),
    },
  ];

  return (
    <Table
      columns={columns}
      rows={
        planFee > 0
          ? [...lines, { metric: CUOTA, quantity: 0, unitPriceEur: 0, subtotalEur: planFee }]
          : lines
      }
      rowKey={(l) => l.metric}
      caption={t('invoice.caption.lines')}
      summaryRow={{ concept: t('common.total'), subtotal: formatEur(locale, total) }}
    />
  );
}
