/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La ficha del sitio entera: volver a una publicación, retirar la web y la analítica por periodo.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, beforeEach, expect, test } from 'bun:test';
import type { SytueUser } from '@sytue/auth';
import { render } from 'preact';

if (typeof document === 'undefined') GlobalRegistrator.register({ url: 'https://pages.test/' });
const { SitioDetalleApp } = await import('./SitioDetalleApp');

let host: HTMLElement;
let fetchOriginal: typeof fetch;
let enLinea: number | null;
let pedidas: string[];
let respuestas: Record<string, () => Response>;
let analitica: (dias: string | null) => unknown;

const publicaciones = () => [
  { id: 'p3', kind: 'live', number: 3, current: true, created_at: '2026-09-20T10:00:00Z' },
  { id: 'pv', kind: 'preview', preview_key: 'x', created_at: '2026-09-15T10:00:00Z' },
  { id: 'p2', kind: 'live', number: 2, current: false, created_at: '2026-09-10T10:00:00Z' },
];

beforeEach(() => {
  enLinea = 3;
  pedidas = [];
  respuestas = {};
  analitica = () => ({ totals: { pageviews: 7, visitors: 3 } });
  window.location.hash = '';
  fetchOriginal = globalThis.fetch;
  globalThis.fetch = (async (entrada: string, init?: RequestInit) => {
    const url = new URL(String(entrada), 'https://pages.test');
    const camino = url.pathname.slice(url.pathname.indexOf('/api/'));
    if (init?.method === 'POST') pedidas.push(camino);
    const propia = respuestas[camino];
    if (propia) return propia();
    if (camino === '/api/sites/s1') {
      return Response.json({
        id: 's1',
        slug: 'aurora',
        name: 'Aurora',
        template: '',
        status: 'active',
        draft_rev: 9,
        published_number: enLinea,
        analytics_enabled: true,
      });
    }
    if (camino.endsWith('/render-data')) {
      return Response.json({ site: { canonical_host: 'aurora.test' } });
    }
    if (camino.endsWith('/rollback')) {
      enLinea = 2;
      return Response.json({ number: 2 });
    }
    if (camino.endsWith('/unpublish')) {
      enLinea = null;
      return Response.json({ published_number: null });
    }
    if (camino.endsWith('/publications')) return Response.json(publicaciones());
    if (camino.endsWith('/analytics/summary')) {
      return Response.json(analitica(url.searchParams.get('days')));
    }
    return Response.json([]);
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
    await new Promise((r) => setTimeout(r, 10));
  }
};
const abrir = async (rol: string, pestana = 'publicar') => {
  window.location.hash = pestana;
  const user = {
    sub: 'u1',
    name: 'Ana',
    email: 'ana@acme.test',
    tenant: 'acme',
    roles: [rol],
  } as unknown as SytueUser;
  render(<SitioDetalleApp siteId="s1" locale="es" user={user} hubBaseUrl="" />, host);
  await esperar(() => host.querySelector('[role="tabpanel"]'), 'la ficha');
};
const boton = (texto: string, raiz: ParentNode = document) =>
  [...raiz.querySelectorAll('button')].find(
    (b) => (b.getAttribute('aria-label') ?? b.textContent) === texto,
  );
const dialogo = () => document.querySelector('[role="dialog"], [role="alertdialog"]');

test('1: volver a una publicación dice qué se verá y dónde, y no se lanza sin confirmar', async () => {
  await abrir('admin');
  await esperar(() => boton('Volver a la publicación 2'), 'la lista');
  // La que está en línea no se ofrece, y las vistas previas no salen.
  expect(boton('Volver a la publicación 3')).toBeUndefined();
  expect(host.textContent).toContain('En línea');
  boton('Volver a la publicación 2')!.click();
  await esperar(dialogo, 'la confirmación');
  expect(dialogo()!.textContent).toContain('En aurora.test se verá la web tal como se publicó el');
  expect(dialogo()!.textContent).toContain('El borrador del editor no cambia');
  expect(pedidas).toEqual([]);
  boton('Volver a esta', dialogo()!)!.click();
  await esperar(
    () => host.textContent?.includes('La publicación 2 está en línea.'),
    'el resultado',
  );
  expect(pedidas).toEqual(['/api/sites/s1/publications/2/rollback']);
  await esperar(() => boton('Volver a la publicación 3'), 'que la 3 pase a poder elegirse');
});

test('1 y 2: quien no administra ve las publicaciones y no puede cambiarlas ni retirar la web', async () => {
  await abrir('member');
  await esperar(() => host.textContent?.includes('Publicación 2'), 'la lista');
  expect(boton('Volver a la publicación 2')).toBeUndefined();
  boton('Ajustes')!.click();
  await esperar(() => host.textContent?.includes('Guardar ajustes'), 'los ajustes');
  expect(boton('Retirar la web')).toBeUndefined();
});

test('1: si falla se dice, y sin dirección conocida no se confirma a ciegas', async () => {
  respuestas['/api/sites/s1/publications/2/rollback'] = () =>
    Response.json({ error: { code: 'host_map_unavailable' } }, { status: 503 });
  await abrir('admin');
  await esperar(() => boton('Volver a la publicación 2'), 'la lista');
  boton('Volver a la publicación 2')!.click();
  await esperar(dialogo, 'la confirmación');
  boton('Volver a esta', dialogo()!)!.click();
  await esperar(() => host.querySelector('[role="alert"]'), 'el fallo');
  expect(host.querySelector('[role="alert"]')!.textContent).toContain('No se pudo volver');
  render(null, host);
  respuestas['/api/sites/s1/render-data'] = () => new Response(null, { status: 503 });
  await abrir('admin');
  await esperar(() => boton('Volver a la publicación 2'), 'la lista');
  expect(boton('Volver a la publicación 2')!.disabled).toBe(true);
});

test('2: retirar la web se confirma con la dirección y deja el borrador', async () => {
  await abrir('admin', 'ajustes');
  await esperar(() => boton('Retirar la web'), 'la zona de peligro');
  boton('Retirar la web')!.click();
  await esperar(dialogo, 'la confirmación');
  expect(dialogo()!.textContent).toContain('aurora.test dejará de mostrar la web');
  expect(dialogo()!.textContent).toContain('se conservan');
  expect(pedidas).toEqual([]);
  boton('Retirar la web', dialogo()!)!.click();
  await esperar(() => host.textContent?.includes('La web ya no se ve'), 'el resultado');
  expect(pedidas).toEqual(['/api/sites/s1/unpublish']);
  expect(boton('Retirar la web')).toBeUndefined();
});

test('2: si no se ha podido avisar a quien la sirve, se dice que puede seguir viéndose', async () => {
  respuestas['/api/sites/s1/unpublish'] = () =>
    Response.json({ error: { code: 'host_map_unavailable' } }, { status: 503 });
  await abrir('admin', 'ajustes');
  await esperar(() => boton('Retirar la web'), 'la zona de peligro');
  boton('Retirar la web')!.click();
  await esperar(dialogo, 'la confirmación');
  boton('Retirar la web', dialogo()!)!.click();
  await esperar(() => dialogo()?.textContent?.includes('todavía se vea'), 'el aviso');
});

test('20: el periodo se elige, y la gráfica y los desgloses van con él', async () => {
  const dias: (string | null)[] = [];
  analitica = (d) => {
    dias.push(d);
    return {
      totals: { pageviews: Number(d) * 10, visitors: 3 },
      from: d === '7' ? '2026-09-24' : '2026-09-01',
      to: '2026-09-30',
      points: [{ at: '2026-09-30T00:00:00Z', pageviews: 5, visitors: 3 }],
      pages: [{ value: '/<img src=x onerror=alert(1)>', pageviews: 5, visitors: 3 }],
      sources: [
        { value: 'buscador.test', pageviews: 4, visitors: 2 },
        { value: '(otras)', pageviews: 1, visitors: 1 },
      ],
    };
  };
  await abrir('admin', 'analitica');
  await esperar(() => host.querySelector('table'), 'la gráfica');
  expect(host.querySelectorAll('table tbody tr')).toHaveLength(30);
  // Lo escribe quien visita la web: ni se interpreta ni se enlaza.
  expect(host.querySelector('ol img, ol a')).toBeNull();
  expect(host.textContent).toContain('buscador.test');
  expect(host.textContent).toContain('Otras');
  const siete = [
    ...host.querySelectorAll<HTMLElement>('[role="radio"], [role="radiogroup"] *'),
  ].find((x) => x.textContent === '7 días')!;
  siete.click();
  await esperar(() => host.querySelectorAll('table tbody tr').length === 7, 'la semana');
  expect(dias).toEqual(['30', '7']);
});

test('20: con un servicio sin actualizar quedan los totales, y no se ofrece elegir periodo', async () => {
  await abrir('admin', 'analitica');
  await esperar(() => host.textContent?.includes('totales de los últimos 30 días'), 'el aviso');
  expect(host.querySelectorAll('[aria-label="Periodo"]').length).toBe(0);
  expect(host.querySelectorAll('table').length).toBe(0);
  expect(host.textContent).toContain('Visitas');
});
