/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La tienda montada: el producto que se envía, el envío gratis y la ficha del pedido con su albarán.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, beforeEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import type { Order, StoreSettings } from './tipos';

if (typeof document === 'undefined') GlobalRegistrator.register({ url: 'https://pages.test/' });
const { Catalogo } = await import('./Catalogo');
const { AjustesTienda } = await import('./AjustesTienda');
const { Pedidos } = await import('./Pedidos');
const { traductor } = await import('./tipos');
const t = traductor('es');

let host: HTMLElement;
let fetchOriginal: typeof fetch;
let enviados: { url: string; metodo: string; cuerpo: Record<string, unknown> }[];
let pedidos: Order[];

beforeEach(() => {
  enviados = [];
  localStorage.clear();
  sessionStorage.clear();
  fetchOriginal = globalThis.fetch;
  globalThis.fetch = (async (entrada: string, init?: RequestInit) => {
    const url = String(entrada);
    if (init?.body) {
      enviados.push({
        url,
        metodo: init.method ?? '',
        cuerpo: JSON.parse(String(init.body)) as Record<string, unknown>,
      });
    }
    if (url.endsWith('/store/orders')) return Response.json({ orders: pedidos });
    if (url.endsWith('/assets')) {
      return Response.json([
        { id: 'f1', file: 'uno', ext: 'jpg', name: 'Uno.jpg', bytes: 10 },
        { id: 'f2', file: 'dos', ext: 'png', name: 'Dos.png', bytes: 10 },
      ]);
    }
    return Response.json({});
  }) as unknown as typeof fetch;
  host = document.createElement('div');
  document.body.append(host);
});
afterEach(() => {
  render(null, host);
  host.remove();
  globalThis.fetch = fetchOriginal;
});

const esperar = async (condicion: () => unknown, que = 'la condición') => {
  const limite = Date.now() + 3000;
  while (!condicion()) {
    if (Date.now() > limite) throw new Error(`No llegó a cumplirse: ${que}`);
    await act(async () => {
      await new Promise((r) => setTimeout(r, 10));
    });
  }
};
const boton = (texto: string, raiz: ParentNode = document) => {
  const b = [...raiz.querySelectorAll('button')].find(
    (x) => (x.getAttribute('aria-label') ?? x.textContent) === texto,
  );
  if (!b) throw new Error(`No hay botón «${texto}»`);
  return b;
};
/** El control por su rótulo visible. */
const campo = <T extends HTMLElement = HTMLInputElement>(rotulo: string): T => {
  const l = [...document.querySelectorAll('label')].find((x) =>
    x.textContent?.trim().startsWith(rotulo),
  );
  const el = l?.htmlFor ? document.getElementById(l.htmlFor) : l?.querySelector('input');
  if (!el) throw new Error(`No hay control «${rotulo}»`);
  return el as unknown as T;
};
const escribir = (el: HTMLInputElement | HTMLTextAreaElement, valor: string) =>
  act(() => {
    el.value = valor;
    el.dispatchEvent(new Event('input', { bubbles: true }));
  });
const pulsar = (el: HTMLElement) => act(() => el.click());
const dialogos = () => [...document.querySelectorAll('[role="dialog"]')];

const catalogo = (productos: Parameters<typeof Catalogo>[0]['productos']) =>
  act(() =>
    render(
      <Catalogo
        siteId="s1"
        locale="es"
        t={t}
        moneda="EUR"
        productos={productos}
        onReload={async () => {}}
        avisar={() => {}}
      />,
      host,
    ),
  );

test('15: un alta va sin identificador, con la lista de fotos y con todo lo escrito', async () => {
  await catalogo([]);
  await pulsar(boton('Añadir producto'));
  await escribir(campo('Nombre'), 'Taza');
  await escribir(campo<HTMLTextAreaElement>('Descripción'), 'Hecha a mano');
  await escribir(campo('Precio (IVA'), '8,00');
  await escribir(campo('Precio anterior'), '7');
  await escribir(campo('Máximo por pedido'), '120');
  await pulsar(boton('Guardar producto'));
  // El precio anterior no es mayor y el máximo se pasa: no se envía nada.
  expect(document.body.textContent).toContain('Tiene que ser mayor que el precio');
  expect(document.body.textContent).toContain('Un número del 1 al 99');
  expect(enviados).toEqual([]);
  await escribir(campo('Precio anterior'), '12,50');
  await escribir(campo('Máximo por pedido'), '3');
  await pulsar(campo('Visible en la tienda'));
  await pulsar(boton('Añadir foto'));
  await esperar(() => dialogos().at(-1)?.textContent?.includes('Dos.png'), 'las imágenes');
  await pulsar(boton('Usar Dos.png'));
  await pulsar(boton('Guardar producto'));
  await esperar(() => enviados.length === 1, 'el envío');
  const [alta] = enviados;
  expect(alta!.metodo).toBe('POST');
  // `id: ''` no es un UUID y el servicio rechazaba el producto entero.
  expect('id' in alta!.cuerpo).toBe(false);
  expect(alta!.cuerpo).toMatchObject({
    name: { es: 'Taza' },
    description: { es: 'Hecha a mano' },
    images: ['f2'],
    active: false,
    max_per_order: 3,
    variants: [{ price_cents: 800, compare_at_cents: 1250 }],
  });
});

test('15: editar conserva el resto del producto, ordena las fotos y quita la rebaja', async () => {
  await catalogo([
    {
      id: 'p1',
      slug: { es: 'taza' },
      name: { es: 'Taza', en: 'Mug' },
      description: null,
      category: 'Menaje',
      images: ['f1', 'f2'],
      vat_rate: 21,
      kind: 'general',
      withdrawal_exempt: '',
      max_per_order: 10,
      active: true,
      variants: [
        { id: 'v1', sku: 'T-1', price_cents: 800, compare_at_cents: 900, stock: 2, options: {} },
        { id: 'v2', sku: 'T-2', price_cents: 850, stock: 1, options: { color: 'azul' } },
      ],
    },
  ]);
  await pulsar(boton('Editar Taza'));
  await esperar(() => document.querySelector('img[src*="uno.jpg"]'), 'las miniaturas');
  await pulsar(boton('Bajar Uno.jpg'));
  await escribir(campo('Precio anterior'), '');
  await pulsar(boton('Guardar producto'));
  await esperar(() => enviados.length === 1, 'el envío');
  const { cuerpo, metodo } = enviados[0]!;
  expect(metodo).toBe('PUT');
  expect(cuerpo).toMatchObject({ id: 'p1', name: { en: 'Mug' }, images: ['f2', 'f1'] });
  const variantes = cuerpo.variants as Record<string, unknown>[];
  expect(variantes).toHaveLength(2);
  expect('compare_at_cents' in variantes[0]!).toBe(false);
  expect(variantes[0]).toMatchObject({ id: 'v1', price_cents: 800, stock: 2 });
});

test('16: el envío gratis se guarda en céntimos, y vacío quita la condición', async () => {
  let ajustes = {
    site_id: 's1',
    enabled: false,
    currency: 'EUR',
    countries: ['ES'],
    shipping: [
      {
        id: 'm1',
        name: { es: 'Mensajería' },
        price_cents: 495,
        vat_rate: 21,
        countries: ['ES'],
        pickup: false,
      },
    ],
    terms: { delivery_time: {}, returns_address: '' },
    terms_version: 1,
    notify: [],
    reply_to: '',
    erp_enabled: false,
  } as StoreSettings;
  const pintar = () =>
    render(
      <AjustesTienda
        siteId="s1"
        locale="es"
        t={t}
        settings={ajustes}
        onChange={(s) => {
          ajustes = s;
          pintar();
        }}
        avisar={() => {}}
      />,
      host,
    );
  await act(pintar);
  const gratis = campo('Envío gratis desde');
  expect(gratis.value).toBe('');
  await escribir(gratis, '49,9');
  expect(ajustes.shipping[0]!.free_over_cents).toBe(4990);
  await escribir(gratis, 'mucho');
  expect(boton(t('store.save')).disabled).toBe(true);
  await escribir(gratis, '');
  expect('free_over_cents' in ajustes.shipping[0]!).toBe(false);
  expect(boton(t('store.save')).disabled).toBe(false);
});

const pedido = (n: number, extra: Partial<Order> = {}): Order => ({
  id: `o${n}`,
  number: `W-${n}`,
  test: false,
  status: 'paid',
  subtotal_cents: 1500,
  shipping_cents: 495,
  total_cents: 1995,
  vat_breakdown: { '21': 346 },
  currency: 'EUR',
  buyer_email: 'marta@correo.test',
  buyer_name: 'Marta Ruiz',
  buyer_phone: '600 000 000',
  shipping_method: { name: { es: 'Mensajería' } },
  shipping_address: { street: 'Calle Real 1', postal_code: '42001', city: 'Soria', country: 'ES' },
  invoice: null,
  created_at: new Date(Date.now() - n * 3_600_000).toISOString(),
  lines: [
    {
      position: 1,
      sku: 'T-1',
      name: 'Taza',
      options: { color: 'azul' },
      quantity: 2,
      unit_price_cents: 750,
      vat_rate: 21,
      total_cents: 1500,
    },
  ],
  ...extra,
});
const abrirPedidos = async () => {
  await act(() =>
    render(
      <Pedidos
        siteId="s1"
        locale="es"
        remitente={{ holder_name: 'Aurora SL', address: { city: 'Soria' }, country: 'ES' }}
      />,
      host,
    ),
  );
  await esperar(() => host.textContent?.includes('W-1'), 'los pedidos');
};

test('14: la ficha enseña el pedido entero y no deja datos personales por ahí', async () => {
  pedidos = [pedido(1, { oversold: true }), pedido(2)];
  await abrirPedidos();
  const url = window.location.href;
  const [ver] = [...host.querySelectorAll('button')].filter(
    (b) => b.getAttribute('aria-label') === 'Ver el pedido W-1',
  );
  ver!.focus();
  await pulsar(ver!);
  const d = dialogos()[0]!;
  for (const texto of [
    'Pedido W-1',
    'Marta Ruiz',
    'marta@correo.test',
    '600 000 000',
    'Calle Real 1',
    '42001 Soria',
    'España',
    'Taza · azul',
    'Se vendieron más unidades',
  ]) {
    expect(d.textContent).toContain(texto);
  }
  expect(d.textContent).toMatch(/19,95\s€/);
  expect(d.textContent).toMatch(/IVA 21\s?%/);
  expect(window.location.href).toBe(url);
  expect(localStorage.length + sessionStorage.length).toBe(0);
  await pulsar(boton('Cerrar', d));
  expect(dialogos()).toHaveLength(0);
  expect(document.activeElement).toBe(ver!);
});

test('14: el albarán se imprime solo, sin importes, y la página queda como estaba', async () => {
  pedidos = [pedido(1, { test: true })];
  await abrirPedidos();
  let papel = '';
  let tapado = false;
  const original = window.print;
  window.print = () => {
    papel = document.querySelector('[data-albaran]')?.textContent ?? '';
    tapado =
      host.classList.contains('sytue-no-print') &&
      !document.querySelector('[data-albaran]')!.classList.contains('sytue-no-print');
  };
  await pulsar(
    [...host.querySelectorAll('button')].find(
      (b) => b.getAttribute('aria-label') === 'Ver el pedido W-1',
    )!,
  );
  await pulsar(boton('Imprimir albarán'));
  await esperar(() => papel, 'la impresión');
  expect(tapado).toBe(true);
  for (const texto of ['Albarán W-1', 'Aurora SL', 'Marta Ruiz', 'Calle Real 1', 'T-1', 'Prueba']) {
    expect(papel).toContain(texto);
  }
  expect(papel).not.toContain('€');
  await act(() => {
    window.dispatchEvent(new Event('afterprint'));
  });
  expect(document.querySelector('[data-albaran]')).toBeNull();
  expect(document.querySelectorAll('.sytue-no-print')).toHaveLength(0);
  window.print = original;
});

test('19: el resumen no cuenta pruebas, y avisa cuando solo ve los últimos mil', async () => {
  pedidos = [pedido(1), pedido(2, { test: true }), pedido(3, { status: 'canceled' })];
  await abrirPedidos();
  const resumen = () => host.querySelector('[aria-labelledby="ventas-titulo"]')!.textContent!;
  expect(resumen()).toMatch(/Ingresos19,95\s€Pedidos1Ticket medio19,95\s€/);
  expect(resumen()).toContain('2 unidades');
  expect(resumen()).not.toContain('Solo cuentan');
  render(null, host);
  pedidos = Array.from({ length: 1000 }, (_, i) => pedido(i + 1, { status: 'expired' }));
  await abrirPedidos();
  expect(resumen()).toMatch(/Solo cuentan los últimos 1\.?000 pedidos, desde el/);
  expect(resumen()).toContain('Sin ventas en este periodo');
}, 20000);
