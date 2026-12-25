/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La papelera de una unidad de equipo y lo que falla al subir. Ejecutar: `bun test`.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, expect, test } from 'bun:test';
import { render } from 'preact';

if (typeof document === 'undefined') GlobalRegistrator.register();
const { I18nProvider } = await import('@sytue/i18n/preact');
const { ToastProvider } = await import('@sytue/ui');
const { TeamDrivesView } = await import('./TeamDrives');

const deVerdad = globalThis.fetch;
let host: HTMLElement | null = null;
afterEach(() => {
  if (host) render(null, host);
  host?.remove();
  host = null;
  globalThis.fetch = deVerdad;
});

async function hasta(listo: () => unknown, que: string) {
  for (let i = 0; i < 100; i++) {
    if (listo()) return;
    await new Promise((r) => setTimeout(r, 20));
  }
  throw new Error(`no llegó: ${que}\n${document.body.textContent?.slice(0, 600)}`);
}
const boton = (nombre: string) =>
  [...document.querySelectorAll('button')].find(
    (b) => (b.getAttribute('aria-label') ?? b.textContent?.trim()) === nombre,
  );
const pantalla = () => document.body.textContent ?? '';

/** Una unidad en memoria tras el BFF, con el papel que se diga. */
async function montar(role: 'editor' | 'viewer', nombres = ['acta.txt']) {
  const dentro = new Map(nombres.map((n, i) => [`f${i + 1}`, n])),
    tirado = new Map<string, string>();
  const nodo = ([id, name]: [string, string]) => ({ id, name, isDirectory: false, size: 3 });
  globalThis.fetch = (async (entrada: RequestInfo | URL, init?: RequestInit) => {
    const url = new URL(
      typeof entrada === 'string' ? entrada : entrada instanceof URL ? entrada : entrada.url,
      'https://drive.example',
    );
    const dar = (x: unknown, status = 200) => new Response(JSON.stringify(x), { status });
    const q = url.searchParams;
    if (url.pathname.endsWith('/team-drives'))
      return dar({ items: [{ id: 'u1', name: 'Obra', role }] });
    if (!url.pathname.endsWith('/team-drive-content')) return dar({}, 404);
    if (init?.method === 'DELETE') {
      const id = q.get('file')!;
      tirado.set(id, dentro.get(id)!);
      dentro.delete(id);
      return dar({ ok: true });
    }
    if (init?.method === 'PUT') {
      const name = q.get('name')!;
      if (name.startsWith('gordo')) return dar({}, 507);
      dentro.set(name, name);
      return dar({ resource: nodo([name, name]) }, 201);
    }
    if (init?.method === 'POST') {
      const id = q.get('restaurar')!;
      dentro.set(id, tirado.get(id)!);
      tirado.delete(id);
      return dar({ resource: nodo([id, dentro.get(id)!]) });
    }
    if (q.has('papelera')) return dar({ items: [...tirado].map(nodo) });
    return dar({ role, canWrite: role === 'editor', items: [...dentro].map(nodo) });
  }) as typeof fetch;
  host = document.body.appendChild(document.createElement('div'));
  render(
    <I18nProvider locale="es">
      <ToastProvider>
        <TeamDrivesView />
      </ToastProvider>
    </I18nProvider>,
    host,
  );
  await hasta(() => boton('Obra'), 'la unidad');
  boton('Obra')!.click();
  await hasta(() => pantalla().includes(nombres[0]!), 'el fichero');
  return { dentro, tirado };
}

async function tirar() {
  boton('Eliminar acta.txt')!.click();
  await hasta(() => boton('Enviar a la papelera'), 'la pregunta');
  boton('Enviar a la papelera')!.click();
  await hasta(() => !boton('acta.txt') && boton('Deshacer'), 'el aviso');
}

test('lo tirado en una unidad se deshace, y se puede sacar de su papelera', async () => {
  const { dentro, tirado } = await montar('editor');
  await tirar();
  boton('Deshacer')!.click();
  await hasta(() => boton('acta.txt'), 'el deshacer');
  expect([dentro.size, tirado.size]).toEqual([1, 0]);

  await tirar();
  boton('Papelera')!.click();
  await hasta(() => boton('Restaurar'), 'la papelera');
  expect(document.querySelector('[data-drive-papelera-unidad]')?.textContent).toContain('acta.txt');
  boton('Restaurar')!.click();
  await hasta(() => boton('acta.txt'), 'el restaurado');
  expect(tirado.size).toBe(0);
  await hasta(() => pantalla().includes('La papelera está vacía'), 'la papelera vacía');
});

test('quien solo lee no ve la papelera', async () => {
  await montar('viewer');
  expect(boton('Papelera')).toBeUndefined();
  expect(boton('Eliminar acta.txt')).toBeUndefined();
});

test('si algo no cabe en la unidad se dice cuál', async () => {
  const { dentro } = await montar('editor');
  const input = document.querySelector<HTMLInputElement>('input[type=file]')!;
  Object.defineProperty(input, 'files', {
    value: ['uno.txt', 'gordo.bin', 'dos.txt'].map((n) => new File(['x'], n)),
  });
  input.dispatchEvent(new Event('change', { bubbles: true }));
  await hasta(() => pantalla().includes('Cuota superada: 2 de 3 subidos.'), 'el aviso');
  expect(pantalla()).toContain('gordo.bin');
  expect([...dentro.values()].sort()).toEqual(['acta.txt', 'dos.txt', 'uno.txt']);
});

test('los números y las tildes se ordenan como en «Mi unidad»', async () => {
  // VISTO EN ROJO (2026-12-24): salía el orden del servicio, `lower(name)`.
  const llegan = ['informe 10.txt', 'informe 2.txt', 'zorro.txt', 'Ángulo.md'];
  await montar('viewer', llegan);
  await hasta(() => pantalla().includes('Ángulo.md'), 'los ficheros');
  const donde = llegan.map((n) => pantalla().indexOf(n));
  expect([...llegan].sort((a, b) => donde[llegan.indexOf(a)]! - donde[llegan.indexOf(b)]!)).toEqual(
    ['Ángulo.md', 'informe 2.txt', 'informe 10.txt', 'zorro.txt'],
  );
});
