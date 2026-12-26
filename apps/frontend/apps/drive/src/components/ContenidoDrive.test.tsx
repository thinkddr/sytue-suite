/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
/**
 * Lo del servidor («Compartido» y las demás) fuera de la puerta de la bóveda (ADR 0091),
 * montado de verdad: las vistas reales de lo compartido y de «Lo que sigue en el servidor» contra un BFF de
 * mentira, y en lugar de la puerta un hijo que solo cuenta cuántas veces se monta.
 * Así se prueba la decisión sin montar ni la puerta ni el explorador de la bóveda.
 * Ejecutar: `bun test`.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterAll, afterEach, beforeAll, expect, test } from 'bun:test';
import { render } from 'preact';
import { useEffect } from 'preact/hooks';
import { act } from 'preact/test-utils';
import type { Section } from './DriveSidebar';
import type { Cloud } from './PersonalClouds';

if (typeof document === 'undefined') GlobalRegistrator.register();
// Los módulos de la app, DESPUÉS de registrar happy-dom (ver PrivateFileBrowser.test).
const { I18nProvider } = await import('@sytue/i18n/preact');
const { ToastProvider } = await import('@sytue/ui');
const { ContenidoDrive } = await import('./ContenidoDrive');

const tick = (ms = 20): Promise<void> => new Promise((r) => setTimeout(r, ms));
async function hasta(cond: () => unknown, que: string): Promise<void> {
  for (let i = 0; i < 200; i++) {
    if (cond()) return;
    await tick();
  }
  throw new Error(`no llegó: ${que}\n${document.body.textContent?.slice(0, 800)}`);
}

interface Peticion {
  url: string;
  method: string;
}
type Item = {
  id: string;
  kind: 'file' | 'folder';
  name: string;
  path: string;
  shared: boolean;
  shares: {
    id: string;
    kind: 'link' | 'user' | 'group';
    permission: 'view' | 'edit';
    subject: string;
    name?: string;
  }[];
  enBoveda: boolean;
  cambiado: boolean;
};

/** El BFF de mentira: lo compartido conmigo vacío y `servidor` como lo del servidor.
 *  Revocar quita el share, como el servicio. */
let servidor: Item[] = [];
let conmigo: unknown[] = [];
let peticiones: Peticion[] = [];
const fetchReal = globalThis.fetch;
const antes = { base: process.env.BASE_URL };

beforeAll(() => {
  process.env.BASE_URL = '/drive/';
  globalThis.fetch = (async (input: string | URL | Request, init?: RequestInit) => {
    const url = String(input),
      method = init?.method ?? 'GET';
    peticiones.push({ url, method });
    const json = (body: unknown) =>
      new Response(JSON.stringify(body), {
        status: 200,
        headers: { 'content-type': 'application/json' },
      });
    if (url.startsWith('/api/shared-with-me')) return json({ items: conmigo });
    if (url.startsWith('/api/edit-requests'))
      return json({ requests: [{ sub: 'u9', name: 'Zoe' }] });
    if (url.startsWith('/api/server-items')) return json({ items: servidor });
    if (url.startsWith('/api/shares?id=') && method === 'DELETE') {
      const id = new URL(url, 'https://drive.example').searchParams.get('id');
      servidor = servidor.map((it) => ({ ...it, shares: it.shares.filter((s) => s.id !== id) }));
      return json({ ok: true });
    }
    return new Response('{}', { status: 404 });
  }) as unknown as typeof fetch;
});
afterAll(() => {
  globalThis.fetch = fetchReal;
  if (antes.base === undefined) delete process.env.BASE_URL;
  else process.env.BASE_URL = antes.base;
});

let host: HTMLElement | null = null;
afterEach(() => {
  // Desmontar dentro de act: Preact 11 difiere la limpieza de useEffect a después de
  // pintar, y sin act el desmontaje de la bóveda de una prueba caía en la siguiente,
  // después de poner los contadores a cero (en la suite entera, «ir a «Compartido» y
  // volver» veía un desmontaje que no era suyo).
  if (host) act(() => render(null, host!));
  host?.remove();
  host = null;
  servidor = [];
  conmigo = [];
  peticiones = [];
});

/** En lugar de la puerta: cuenta montajes y desmontajes. */
const boveda = { montajes: 0, desmontajes: 0 };
function Boveda() {
  useEffect(() => {
    boveda.montajes++;
    return () => {
      boveda.desmontajes++;
    };
  }, []);
  return <div data-boveda>bóveda</div>;
}

function pintar(section: Section, navegacion = 0, cloud: Cloud | null = null): void {
  host ??= document.body.appendChild(document.createElement('div'));
  render(
    <I18nProvider locale="es">
      <ToastProvider>
        <ContenidoDrive
          section={section}
          cloud={cloud}
          onDesconectada={() => {}}
          navegacion={navegacion}
        >
          <Boveda />
        </ContenidoDrive>
      </ToastProvider>
    </I18nProvider>,
    host,
  );
}

const PROYECTO: Item = {
  id: 'c1',
  kind: 'folder',
  name: 'Proyecto',
  path: '/Proyecto',
  shared: true,
  shares: [{ id: 's1', kind: 'user', permission: 'edit', subject: 'bob', name: 'Bob' }],
  enBoveda: true,
  cambiado: false,
};

test('en «Compartido» se ve lo del servidor y la bóveda ni se monta', async () => {
  // Entrar directamente a «Compartido» es el aviso del Hub: montar la puerta ahí
  // podría llevarse la página a identificarse para algo que no hace falta.
  // VISTO EN ROJO (2026-12-07): con la decisión invertida (los hijos siempre), la
  // bóveda se montaba una vez y no se pedía nada al servidor.
  boveda.montajes = boveda.desmontajes = 0;
  servidor = [PROYECTO];
  pintar('shared');
  await hasta(() => document.body.textContent?.includes('Proyecto'), 'Proyecto');
  expect(peticiones.map((p) => p.url)).toEqual(['/api/shared-with-me', '/api/server-items']);
  expect(document.querySelector('[data-boveda]')).toBeNull();
  expect(boveda.montajes).toBe(0);
});

test('fuera de «Compartido» está la bóveda y no se pide nada al servidor', async () => {
  boveda.montajes = boveda.desmontajes = 0;
  pintar('my');
  await tick();
  expect(document.querySelector('[data-boveda]')).not.toBeNull();
  expect(peticiones).toEqual([]);
});

test('«Documentos», «Unidades de equipo» y una nube enseñan lo suyo, sin abrir la bóveda', async () => {
  // VISTO EN ROJO (2026-12-24): llegaban al explorador de la bóveda, que no las conoce, y
  // las tres decían siempre «No se pudo cargar la carpeta».
  boveda.montajes = boveda.desmontajes = 0;
  const nube: Cloud = { instance_id: 'n1', provider: 'dropbox', connected: true };
  for (const [section, cloud, pide] of [
    ['documents', null, '/api/documents'],
    ['team', null, '/api/team-drives'],
    ['my', nube, '/n1/items'],
  ] as const) {
    peticiones = [];
    pintar(section, 0, cloud);
    await hasta(() => peticiones.some((p) => p.url.includes(pide)), pide);
    expect(document.querySelector('[data-boveda]')).toBeNull();
  }
  expect(boveda.montajes).toBe(0);
});

test('lo compartido no dice que está en «Mi unidad»', async () => {
  // VISTO EN ROJO (2026-12-24): la ruta del dueño ya no se manda, y sin ella salía
  // «Carpeta · Mi unidad» en algo que es de otra persona.
  conmigo = [
    {
      id: 'x1',
      name: 'Obra',
      path: '/Obra',
      isDirectory: true,
      permission: 'view',
      sharedBy: 'Ana',
    },
  ];
  pintar('shared');
  await hasta(() => document.body.textContent?.includes('Obra'), 'Obra');
  expect(document.body.textContent).toContain('Carpeta · Compartido por Ana');
  expect(document.body.textContent).not.toContain('Mi unidad');
});

test('el aviso «pide editar» enseña quién lo pide y deja concederlo', async () => {
  // VISTO EN ROJO (2026-12-24): el aviso del Hub llega con `?request=` y nadie lo leía.
  const url = window.location.href;
  (window as unknown as { happyDOM?: { setURL: (u: string) => void } }).happyDOM?.setURL(
    'https://drive.example/drive/?request=f7',
  );
  try {
    pintar('my');
    await hasta(() => document.body.textContent?.includes('Zoe'), 'quién lo pide');
    expect(peticiones.at(-1)?.url).toBe('/api/edit-requests?id=f7');
    const boton = [...document.querySelectorAll('button')].find(
      (b) => b.textContent?.trim() === 'Dar acceso de edición',
    );
    boton!.click();
    await hasta(
      () => peticiones.some((p) => p.method === 'POST' && p.url.endsWith('id=f7&grant=u9')),
      'la concesión',
    );
  } finally {
    (window as unknown as { happyDOM?: { setURL: (u: string) => void } }).happyDOM?.setURL(url);
  }
});

test('ir a «Compartido» y volver no cierra la bóveda', async () => {
  // Desmontar la puerta cierra la bóveda, y al volver se abriría otra vez desde cero.
  // VISTO EN ROJO (2026-12-07): pintando los hijos solo fuera de «Compartido», la
  // bóveda desaparecía del DOM al ir a «Compartido» en vez de quedarse oculta.
  boveda.montajes = boveda.desmontajes = 0;
  pintar('my');
  await tick();
  pintar('shared', 1);
  await hasta(() => peticiones.length >= 2, 'lo compartido');
  const envoltorio = document.querySelector('[data-boveda]')?.parentElement;
  expect(envoltorio?.className).toBe('hidden');
  pintar('my', 2);
  await tick();
  expect(document.querySelector('[data-boveda]')?.parentElement?.className).toBe('contents');
  expect(boveda).toEqual({ montajes: 1, desmontajes: 0 });
});

test('«Dejar de compartir» revoca ese share y vuelve a leer la lista', async () => {
  // VISTO EN ROJO (2026-12-07): sin volver a leer tras revocar, Bob seguía en la lista.
  servidor = [PROYECTO];
  pintar('shared');
  await hasta(() => document.body.textContent?.includes('Bob'), 'Bob');
  expect(document.body.textContent).toContain('Tus datos cifrados tienen una copia');
  const boton = [...document.querySelectorAll('button')].find(
    (b) => b.textContent?.trim() === 'Dejar de compartir',
  );
  boton!.click();
  await hasta(() => !document.body.textContent?.includes('Bob'), 'Bob fuera');
  expect(peticiones.filter((p) => p.url.startsWith('/api/s'))).toEqual([
    { url: '/api/shared-with-me', method: 'GET' },
    { url: '/api/server-items', method: 'GET' },
    { url: '/api/shares?id=s1', method: 'DELETE' },
    { url: '/api/server-items', method: 'GET' },
  ]);
});

test('sin nada en el servidor no se pinta la sección', async () => {
  // Fuera de la bóveda la lista siempre está vacía: un título sin nada debajo sería ruido.
  // VISTO EN ROJO (2026-12-07): devolviendo la sección también con la lista vacía,
  // salía «Lo que sigue en el servidor» sin nada.
  pintar('shared');
  await hasta(() => peticiones.length >= 2, 'lo compartido');
  await tick(60);
  expect(document.querySelector('[data-servidor-propio]')).toBeNull();
  expect(document.body.textContent).not.toContain('Lo que sigue en el servidor');
});
