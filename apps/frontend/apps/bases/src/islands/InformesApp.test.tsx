/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los informes contra un servicio de pega: mirar filtra y no guarda nada; editar guarda solo,
 * se deshace, se maneja con el teclado y no pisa lo que otra persona ha guardado antes.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterAll, afterEach, beforeAll, beforeEach, expect, test } from 'bun:test';
import { render } from 'preact';
import type { BasesQuery, BasesReport, BasesRole } from '@sytue/api-clients/bases';
import { useT as traductor } from '../i18n/index.js';
import type * as Isla from './InformesApp.js';

const t = traductor('es');
const B = '11111111-1111-4111-8111-111111111111';
const I = '22222222-2222-4222-8222-222222222222';
const V = '33333333-3333-4333-8333-333333333333';

let rol: BasesRole;
let informe: BasesReport;
let preguntas: BasesQuery[];
let guardados: { rev: number; name?: string; content?: BasesReport['content'] }[];

const tablas = [
  {
    id: V,
    base_id: B,
    name: 'Ventas',
    position: 0,
    fields: [
      { id: 'zona', table_id: V, name: 'Zona', kind: 'select', choices: ['Norte', 'Sur'] },
      { id: 'importe', table_id: V, name: 'Importe', kind: 'number' },
    ],
  },
];

function empezar(): void {
  rol = 'editor';
  preguntas = [];
  guardados = [];
  informe = {
    id: I,
    base_id: B,
    name: 'Cierre',
    rev: 4,
    created_by: 'x',
    created_at: '2026-12-01T00:00:00Z',
    updated_at: '2026-12-01T00:00:00Z',
    content: {
      pages: [
        {
          id: 'p1',
          name: 'Página 1',
          visuals: [
            {
              id: 'seg',
              type: 'slicer',
              x: 0,
              y: 0,
              w: 14,
              h: 12,
              table: V,
              category: { field: 'zona' },
              options: {},
            },
            {
              id: 'cifra',
              type: 'card',
              x: 20,
              y: 0,
              w: 14,
              h: 7,
              table: V,
              values: [{ field: 'importe', agg: 'sum' }],
              options: {},
            },
          ],
        },
      ],
    },
  } as unknown as BasesReport;
}

function contestar(q: BasesQuery): unknown {
  if (q.group) return { id: q.id, rows: [['Norte'], ['Sur']] };
  const soloNorte = (q.filters ?? []).some((f) => f.field === 'zona');
  return { id: q.id, rows: [[soloNorte ? 10 : 30]] };
}

const fetchDePega = async (entrada: RequestInfo | URL, init?: RequestInit): Promise<Response> => {
  const url = new URL(entrada instanceof Request ? entrada.url : String(entrada), location.href);
  const camino = url.pathname.replace(/^.*?\/api(?=\/)/, '');
  const metodo = (init?.method ?? 'GET').toUpperCase();
  const cuerpo = typeof init?.body === 'string' ? JSON.parse(init.body) : {};
  const json = (x: unknown, status = 200): Response =>
    new Response(JSON.stringify(x), { status, headers: { 'content-type': 'application/json' } });
  if (camino === `/bases/${B}`) return json({ id: B, name: 'Mi base', role: rol });
  if (camino === `/bases/${B}/tables`) return json(tablas);
  if (camino === `/bases/${B}/reports`) return json({ reports: [informe] });
  if (camino === `/bases/${B}/query`) {
    preguntas.push(...cuerpo.queries);
    return json({ results: cuerpo.queries.map(contestar) });
  }
  if (camino === `/bases/${B}/reports/${I}`) {
    if (metodo === 'GET') return json(informe);
    guardados.push(cuerpo);
    if (cuerpo.rev !== informe.rev) return json({ error: { code: 'rev_conflict' } }, 409);
    informe = {
      ...informe,
      rev: informe.rev + 1,
      ...(cuerpo.name ? { name: cuerpo.name } : {}),
      ...(cuerpo.content ? { content: cuerpo.content } : {}),
    };
    return json(informe);
  }
  return json([]);
};

class FlujoMudo {
  addEventListener(): void {}
  close(): void {}
}

const real = { fetch: globalThis.fetch, es: globalThis.EventSource };
let registrado = false;
let InformesApp: typeof Isla.InformesApp;
beforeAll(async () => {
  if (typeof document === 'undefined') {
    GlobalRegistrator.register({ url: 'https://sytue.test/bases/base/x/informes/y' });
    registrado = true;
  }
  globalThis.EventSource = FlujoMudo as unknown as typeof EventSource;
  ({ InformesApp } = await import('./InformesApp.js'));
});
afterAll(async () => {
  globalThis.EventSource = real.es;
  if (registrado) await GlobalRegistrator.unregister();
  globalThis.fetch = real.fetch;
});

let host: HTMLElement;
beforeEach(() => {
  empezar();
  globalThis.fetch = fetchDePega as typeof fetch;
  host = document.createElement('div');
  document.body.appendChild(host);
});
afterEach(() => {
  render(null, host);
  host.remove();
  history.replaceState(null, '', '/bases/base/x');
});

const espera = (ms = 0): Promise<void> => new Promise((ok) => setTimeout(ok, ms));
async function hasta(que: string, cumple: () => unknown): Promise<void> {
  // Menos que el tope de `bun test`, o el fallo sale sin decir qué faltaba.
  for (const limite = Date.now() + 4000; Date.now() < limite; await espera(5)) if (cumple()) return;
  throw new Error(`no llega: ${que}\n${document.body.textContent?.slice(0, 900)}`);
}
const boton = (nombre: string): HTMLButtonElement | undefined =>
  Array.from(document.querySelectorAll<HTMLButtonElement>('button, [role=radio]')).find(
    (b) => b.textContent?.trim() === nombre || b.getAttribute('aria-label') === nombre,
  );
const casilla = (nombre: string, dentro: string): HTMLInputElement | undefined =>
  Array.from(host.querySelectorAll<HTMLElement>(`${dentro} li`))
    .find((x) => x.textContent?.trim() === nombre)
    ?.querySelector('input') ?? undefined;
const tecla = (el: EventTarget, key: string, extra: KeyboardEventInit = {}): void => {
  el.dispatchEvent(
    new KeyboardEvent('keydown', { key, bubbles: true, cancelable: true, ...extra }),
  );
};
const SEG = '[data-visual="seg"]';
const CIFRA = '[data-visual="cifra"]';

async function abrir(editando = false): Promise<void> {
  if (editando) history.replaceState(null, '', '/bases/base/x/informes/y?edit=1');
  render(
    <InformesApp
      baseId={B}
      informeId={I}
      locale="es"
      user={{ id: 'yo', name: 'Yo', email: 'yo@sytue.test' } as never}
      hubBaseUrl="https://sytue.test"
    />,
    host,
  );
  await hasta('la cifra', () => host.querySelector(CIFRA)?.textContent?.includes('30'));
}

test('mirando, lo marcado en un segmentador filtra a los demás y no se guarda', async () => {
  rol = 'viewer';
  await abrir();
  expect(boton(t('report.edit'))).toBeUndefined();
  await hasta('las zonas', () => casilla('Norte', SEG));
  casilla('Norte', SEG)!.click();
  await hasta('la cifra filtrada', () => host.querySelector(CIFRA)?.textContent?.includes('10'));
  expect(preguntas.at(-1)).toMatchObject({
    id: 'cifra',
    filters: [{ field: 'zona', op: 'in', value: ['Norte'] }],
  });
  boton(t('report.clearSelection'))!.click();
  await hasta('la cifra entera', () => host.querySelector(CIFRA)?.textContent?.includes('30'));
  await espera(1200);
  expect(guardados).toEqual([]);
});

test('editando, pulsar un campo crea el objeto que le va; se guarda solo y se deshace', async () => {
  await abrir(true);
  // Lo de `?edit=1` no se queda en la dirección: al recargar se vuelve a mirar.
  expect(location.search).toBe('');
  await hasta('los campos', () => casilla('Zona', 'aside'));
  casilla('Zona', 'aside')!.click();
  await hasta('un objeto más', () => host.querySelectorAll('[data-visual]').length === 3);
  await hasta('el guardado', () => guardados.length === 1);
  expect(guardados[0]!.rev).toBe(4);
  expect(guardados[0]!.content!.pages[0]!.visuals[2]).toMatchObject({
    type: 'column',
    table: V,
    category: { field: 'zona' },
  });
  // Con él elegido, otro campo va a ESE objeto.
  casilla('Importe', 'aside')!.click();
  await hasta('la segunda versión', () => guardados.length === 2);
  expect(guardados[1]).toMatchObject({ rev: 5 });
  expect(guardados[1]!.content!.pages[0]!.visuals[2]!.values).toEqual([
    { field: 'importe', agg: 'sum' },
  ]);
  tecla(window, 'z', { ctrlKey: true });
  tecla(window, 'z', { ctrlKey: true });
  await espera();
  boton(t('history.undo'))?.click();
  await hasta('como al principio', () => host.querySelectorAll('[data-visual]').length === 2);
});

test('con el teclado: mover, estirar, duplicar y quitar', async () => {
  await abrir(true);
  const nombre = t('report.select', { name: 'Suma de Importe' });
  await hasta('el objeto', () => boton(nombre));
  boton(nombre)!.focus();
  await espera();
  tecla(boton(nombre)!, 'ArrowRight');
  await espera();
  tecla(boton(nombre)!, 'ArrowDown', { shiftKey: true });
  await hasta('el guardado', () => guardados.length > 0);
  expect(guardados.at(-1)!.content!.pages[0]!.visuals[1]).toMatchObject({
    x: 21,
    y: 0,
    w: 14,
    h: 8,
  });
  tecla(boton(nombre)!, 'd', { ctrlKey: true });
  await hasta('la copia', () => host.querySelectorAll('[data-visual]').length === 3);
  tecla(boton(nombre)!, 'Delete');
  await hasta('quitado', () => host.querySelectorAll('[data-visual]').length === 2);
});

test('si otra persona guardó antes no se pisa: se pregunta', async () => {
  await abrir(true);
  informe = { ...informe, rev: 9, name: 'Otro nombre' };
  await hasta('los campos', () => casilla('Importe', 'aside'));
  casilla('Importe', 'aside')!.click();
  await hasta('la pregunta', () => host.textContent!.includes(t('report.conflict')));
  expect(informe.rev).toBe(9);
  boton(t('conflict.keepMine'))!.click();
  await hasta('lo de aquí, encima de lo último', () => informe.rev === 10);
  expect(guardados.at(-1)!.rev).toBe(9);
  // Lo que aquí no se tocó —el nombre— sigue siendo lo de la otra persona.
  expect(informe.name).toBe('Otro nombre');
});
