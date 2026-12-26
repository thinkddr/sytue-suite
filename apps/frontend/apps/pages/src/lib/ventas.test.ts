/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import { expect, test } from 'bun:test';
import type { EstadoPedido, Order } from '../tienda/tipos';
import { lineasDeDireccion, resumirVentas } from './ventas';

const desde = new Date('2026-09-01T00:00:00Z');
const pedido = (id: string, status: EstadoPedido, total_cents: number, extra = {}): Order => ({
  id,
  number: id,
  test: false,
  status,
  total_cents,
  currency: 'EUR',
  buyer_email: '',
  buyer_name: '',
  created_at: '2026-09-10T10:00:00Z',
  lines: [
    {
      position: 1,
      sku: 'TAZA',
      name: 'Taza',
      quantity: 1,
      unit_price_cents: total_cents,
      vat_rate: 21,
      total_cents,
    },
  ],
  ...extra,
});

test('solo cuenta lo cobrado de verdad, y dentro del periodo', () => {
  const r = resumirVentas(
    [
      pedido('a', 'paid', 1001),
      pedido('b', 'fulfilled', 1000),
      pedido('c', 'partially_refunded', 1000),
      pedido('prueba', 'paid', 99999, { test: true }),
      pedido('pendiente', 'pending_payment', 99999),
      pedido('cancelado', 'canceled', 99999),
      pedido('caducado', 'expired', 99999),
      pedido('devuelto', 'refunded', 99999),
      pedido('disputa', 'disputed', 99999),
      pedido('viejo', 'paid', 99999, { created_at: '2026-08-31T23:59:59Z' }),
      // Pedido antes del periodo y cobrado dentro: el ingreso es del día en que se cobra.
      pedido('d', 'paid', 1, {
        created_at: '2026-08-31T23:59:59Z',
        paid_at: '2026-09-01T00:00:00Z',
        lines: null,
      }),
    ],
    desde,
  );
  expect(r).toMatchObject({ ingresos: 3002, pedidos: 4, medio: 751 });
  expect(r.masVendidos).toEqual([{ sku: 'TAZA', nombre: 'Taza', unidades: 3, importe: 3001 }]);
});

test('sin ventas no se divide entre cero', () => {
  expect(resumirVentas([], desde)).toEqual({ ingresos: 0, pedidos: 0, medio: 0, masVendidos: [] });
});

test('la dirección sale en orden de sobre y no pierde lo que no conoce', () => {
  const pais = (c: string) => (c === 'ES' ? 'España' : c);
  expect(
    lineasDeDireccion(
      {
        country: 'ES',
        city: 'Soria',
        portal: 'Esc. B, 2.º',
        postal_code: '42001',
        street: 'Calle Real 1',
        lat: 41.7,
      },
      pais,
    ),
  ).toEqual(['Calle Real 1', '42001 Soria', 'Esc. B, 2.º', 'España']);
  expect(lineasDeDireccion('Calle Real 1\n\n42001 Soria', pais)).toEqual([
    'Calle Real 1',
    '42001 Soria',
  ]);
  expect(lineasDeDireccion(null, pais)).toEqual([]);
});
