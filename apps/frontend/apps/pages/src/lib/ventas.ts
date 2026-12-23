/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Cuentas y textos de los pedidos: el resumen de ventas y las direcciones. Puro, sin DOM ni red. El
 * dinero va siempre en céntimos enteros.
 */
import type { EstadoPedido, Order, OrderLine } from '../tienda/tipos.js';

/** El servicio da como mucho los últimos mil pedidos: más allá, el resumen no los ve. */
export const TOPE_PEDIDOS = 1000;

/**
 * Lo que cuenta como venta: dinero cobrado que sigue siendo de la tienda. Un reembolso parcial cuenta
 * entero porque la lista no trae cuánto se devolvió, y la pantalla lo dice.
 */
const VENDIDO: ReadonlySet<EstadoPedido> = new Set(['paid', 'fulfilled', 'partially_refunded']);

export interface Vendido {
  sku: string;
  nombre: string;
  unidades: number;
  importe: number;
}

export interface ResumenVentas {
  ingresos: number;
  pedidos: number;
  /** Ticket medio, redondeado al céntimo. */
  medio: number;
  masVendidos: Vendido[];
}

export const nombreDeLinea = (l: Pick<OrderLine, 'name' | 'sku' | 'options'>): string => {
  const opciones = Object.values(l.options ?? {}).filter(Boolean);
  return [l.name || l.sku, ...opciones].join(' · ');
};

/** Las ventas de verdad desde `desde`: sin pruebas, sin cobrar, canceladas, devueltas ni en disputa. */
export function resumirVentas(pedidos: readonly Order[], desde: Date): ResumenVentas {
  const ventas = pedidos.filter(
    (o) =>
      !o.test && VENDIDO.has(o.status) && Date.parse(o.paid_at ?? o.created_at) >= desde.getTime(),
  );
  const ingresos = ventas.reduce((n, o) => n + o.total_cents, 0);
  const porSku = new Map<string, Vendido>();
  for (const l of ventas.flatMap((o) => o.lines ?? [])) {
    const v = porSku.get(l.sku) ?? {
      sku: l.sku,
      nombre: nombreDeLinea(l),
      unidades: 0,
      importe: 0,
    };
    v.unidades += l.quantity;
    v.importe += l.total_cents;
    porSku.set(l.sku, v);
  }
  return {
    ingresos,
    pedidos: ventas.length,
    medio: ventas.length ? Math.round(ingresos / ventas.length) : 0,
    masVendidos: [...porSku.values()]
      .sort((a, b) => b.unidades - a.unidades || b.importe - a.importe)
      .slice(0, 5),
  };
}

const ORDEN_DIRECCION = [
  'name',
  'company',
  'street',
  'line1',
  'address',
  'line2',
  'postal_code',
  'city',
  'region',
  'province',
];

/**
 * Los renglones de una dirección de compra. No tiene forma fija —es lo que mandó el formulario de la
 * web—: lo conocido va en su orden, el resto de textos detrás para no perder un dato de entrega, y el
 * país al final con su nombre.
 */
export function lineasDeDireccion(
  direccion: unknown,
  nombreDePais: (codigo: string) => string,
): string[] {
  if (typeof direccion === 'string') return direccion.split('\n').filter((l) => l.trim());
  if (direccion === null || typeof direccion !== 'object') return [];
  const d = direccion as Record<string, unknown>;
  const texto = (k: string) => (typeof d[k] === 'string' ? d[k].trim() : '');
  const resto = Object.keys(d).filter((k) => k !== 'country' && !ORDEN_DIRECCION.includes(k));
  const renglones = [...ORDEN_DIRECCION, ...resto].map((k) =>
    // Código postal y localidad van juntos, como en un sobre.
    k === 'postal_code' ? `${texto(k)} ${texto('city')}`.trim() : k === 'city' ? '' : texto(k),
  );
  return [...renglones, texto('country') && nombreDePais(texto('country'))].filter(Boolean);
}
