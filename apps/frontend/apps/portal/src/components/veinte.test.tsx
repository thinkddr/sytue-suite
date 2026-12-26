/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * LAS VEINTE DEL PORTAL, PULSADAS. Lo puro está en `lib/portada.test.ts`, con los mismos
 * casos que Fyne; aquí se montan las piezas y se usan como lo haría una persona: unirse a
 * una reunión, ordenar y ocultar apps, fijar y quitar en Reciente, buscar, agrupar y marcar
 * varios avisos, y repetir una búsqueda.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import type { Notification } from '@sytue/api-clients';
import { ToastProvider } from '@sytue/ui';
import { afterAll, afterEach, beforeEach, expect, test } from 'bun:test';
import { render, type JSX } from 'preact';
import { act } from 'preact/test-utils';
import { useState } from 'preact/hooks';

const registrado = typeof document === 'undefined';
if (registrado) GlobalRegistrator.register({ url: 'https://one.sytue.test/' });
process.env.BASE_URL ??= '/one/';

const { BusquedasRecientes } = await import('./BusquedasRecientes.js');
const { CopiarEnlaces } = await import('./CopiarEnlaces.js');
const { Hoy } = await import('./Hoy.js');
const { NotificationsInbox } = await import('./NotificationsInbox.js');
const { PersonalizarApps } = await import('./PersonalizarApps.js');
const { Reciente } = await import('./Reciente.js');
const { appsDelLanzador, altasDe } = await import('../lib/lanzador.js');
const { leerBusquedas, leerRecientes } = await import('../lib/personal.js');

const dueno = { sujeto: 'ana', org: 'acme' };
const fetchOriginal = globalThis.fetch;
let host: HTMLElement;
beforeEach(() => {
  localStorage.clear();
  host = document.createElement('div');
  document.body.append(host);
});
afterEach(async () => {
  await act(async () => render(null, host));
  document.body.innerHTML = '';
  globalThis.fetch = fetchOriginal;
});
afterAll(async () => {
  if (registrado) await GlobalRegistrator.unregister();
});

async function pintar(v: JSX.Element): Promise<void> {
  await act(async () => render(<ToastProvider>{v}</ToastProvider>, host));
  await act(async () => void (await new Promise((r) => setTimeout(r, 5))));
}
async function pulsar(el: Element | null | undefined): Promise<void> {
  if (!el) throw new Error('control ausente');
  await act(async () => {
    (el as HTMLElement).click();
    await new Promise((r) => setTimeout(r, 5));
  });
}
const boton = (nombre: string): HTMLButtonElement | undefined =>
  [...document.querySelectorAll<HTMLButtonElement>('button,[role="menuitem"]')].find(
    (b) => b.getAttribute('aria-label') === nombre || b.textContent?.trim() === nombre,
  );
const responde = (rutas: Record<string, unknown>): void => {
  globalThis.fetch = (async (u: RequestInfo | URL) => {
    const ruta = new URL(String(u), 'https://one.sytue.test').pathname;
    return Response.json(rutas[ruta] ?? {});
  }) as typeof fetch;
};

// ---- Hoy ----

test('Hoy: «Unirse» va fuera, dice a dónde y no sale con un enlace raro; el correo es texto', async () => {
  const dentroDe = (min: number): string => new Date(Date.now() + min * 60_000).toISOString();
  responde({
    '/api/hoy': {
      eventos: [
        {
          id: 'a',
          summary: 'Plan',
          start: dentroDe(12.5),
          end: dentroDe(60),
          allDay: false,
          reunion: 'https://meet.ejemplo.test/x',
        },
        {
          id: 'b',
          summary: 'Trampa',
          start: dentroDe(70),
          end: dentroDe(90),
          allDay: false,
          reunion: 'javascript:alert(1)',
        },
      ],
      total: 2,
      parcial: false,
      correo: {
        unread: 7,
        ultimos: [{ hilo: 'h1', remitente: '<img src=x onerror=alert(1)>', asunto: 'Hola' }],
      },
    },
  });
  await pintar(
    <Hoy
      locale="es"
      org="acme"
      sustitutas={{}}
      hrefCalendario="https://c.test"
      hrefCorreo="https://m.test"
    />,
  );
  const unirse = [...host.querySelectorAll('a')].filter((a) => a.textContent?.trim() === 'Unirse');
  expect(unirse.map((a) => a.getAttribute('href'))).toEqual(['https://meet.ejemplo.test/x']);
  expect(unirse[0]!.rel).toContain('noopener');
  expect(unirse[0]!.getAttribute('aria-label')).toBe('Unirse a «Plan» en meet.ejemplo.test');
  // Un <a> dentro de otro no es HTML válido: el botón va al lado de la fila.
  expect(unirse[0]!.parentElement?.closest('a')).toBeNull();
  expect(host.textContent).toContain('en 13 min');
  expect(host.querySelector('img[src="x"]')).toBeNull();
  expect(host.textContent).toContain('<img src=x onerror=alert(1)>');
  expect(host.querySelector('a[href*="thread=h1"]')).not.toBeNull();
});

// ---- El lanzador ----

test('las altas respetan las apps apagadas, sin desplegar y sustituidas', () => {
  const quien = {
    locale: 'es' as const,
    desplegadas: ['mail', 'notes', 'rooms', 'calendar'],
    sustitutas: { notes: { href: 'https://otra.test', name: 'Otra' } },
    puedeAdmin: false,
    cuentaPersonal: false,
    org: 'acme',
  } as unknown as Parameters<typeof appsDelLanzador>[0];
  const claves = altasDe(appsDelLanzador(quien), quien).map((x) => x.clave);
  expect(claves).toContain('quick.newChannel');
  expect(claves).not.toContain('quick.newNote'); // la sirve otra aplicación
  expect(claves).not.toContain('quick.newContact'); // no está desplegada
});

test('Personalizar: se ordena y se oculta con botones, y lo oculto se vuelve a mostrar', async () => {
  const apps = appsDelLanzador({
    locale: 'es',
    desplegadas: [],
    sustitutas: {},
    puedeAdmin: false,
    cuentaPersonal: false,
    org: 'acme',
  } as unknown as Parameters<typeof appsDelLanzador>[0]).slice(0, 3);
  let ultimo = { orden: [] as string[], ocultas: [] as string[] };
  function Marco(): JSX.Element {
    const [orden, setOrden] = useState(ultimo);
    ultimo = orden;
    return (
      <PersonalizarApps
        locale="es"
        apps={apps}
        orden={orden}
        onChange={setOrden}
        onClose={() => undefined}
      />
    );
  }
  await pintar(<Marco />);
  const [a, b, c] = apps.map((x) => x.name);
  await pulsar(boton(`Bajar ${a}`));
  expect(ultimo.orden).toEqual([apps[1]!.key, apps[0]!.key, apps[2]!.key]);
  // En el extremo no hace nada, y el foco no se pierde.
  await pulsar(boton(`Subir ${b}`));
  expect(ultimo.orden[0]).toBe(apps[1]!.key);
  await pulsar(boton(`Ocultar ${c}`));
  expect(ultimo.ocultas).toEqual([apps[2]!.key]);
  await pulsar(boton(`Mostrar ${c}`));
  expect(ultimo.ocultas).toEqual([]);
});

// ---- Reciente ----

test('Reciente: fijar guarda solo lo justo, y quitar se deshace', async () => {
  responde({
    '/api/recent': {
      items: [
        { source: 'drive', id: '1', title: 'Informe', url: 'https://d.test/1', snippet: 'secreto' },
        { source: 'notes', id: '2', title: 'Ideas', url: 'https://n.test/2' },
      ],
    },
  });
  await pintar(<Reciente locale="es" forma="carril" dueno={dueno} hrefDrive="https://d.test" />);
  await pulsar(boton('Acciones de «Informe»'));
  await pulsar(boton('Fijar'));
  expect(JSON.stringify(leerRecientes(dueno).fijados)).not.toContain('secreto');
  expect(leerRecientes(dueno).fijados.map((f) => f.title)).toEqual(['Informe']);
  await pulsar(boton('Acciones de «Ideas»'));
  await pulsar(boton('Quitar de la lista'));
  expect(host.querySelector('a[href="https://n.test/2"]')).toBeNull();
  await pulsar(boton('Deshacer'));
  expect(host.querySelector('a[href="https://n.test/2"]')).not.toBeNull();
});

// ---- Búsqueda ----

test('búsquedas recientes: se apuntan, se repiten, se borran, y no son de otra persona', async () => {
  await pintar(<BusquedasRecientes locale="es" sujeto="ana" org="acme" hecha="iva 2026" />);
  expect(host.textContent).toBe('');
  await act(async () => render(null, host));
  await pintar(<BusquedasRecientes locale="es" sujeto="eva" org="acme" />);
  expect(host.textContent).toBe('');
  await act(async () => render(null, host));
  await pintar(<BusquedasRecientes locale="es" sujeto="ana" org="acme" />);
  expect(host.querySelector('a')?.getAttribute('href')).toContain('q=iva+2026');
  await pulsar(boton('Borrar «iva 2026»'));
  expect(leerBusquedas(dueno)).toEqual([]);
  expect(host.textContent).toBe('');
});

test('copiar enlace: el botón que pinta el servidor aparece con JS y copia la dirección entera', async () => {
  const copiado: string[] = [];
  Object.defineProperty(navigator, 'clipboard', {
    configurable: true,
    value: { writeText: async (x: string) => void copiado.push(x) },
  });
  document.body.insertAdjacentHTML(
    'beforeend',
    '<button hidden id="b" data-copiar="/docs/1">x</button>',
  );
  await pintar(<CopiarEnlaces locale="es" />);
  const b = document.querySelector<HTMLButtonElement>('#b')!;
  expect(b.hidden).toBe(false);
  await pulsar(b);
  expect(copiado).toEqual([new URL('/docs/1', window.location.href).href]);
  expect(document.body.textContent).toContain('Enlace copiado');
});

// ---- Avisos ----

const aviso = (id: string, extra: Partial<Notification> = {}): Notification =>
  ({
    id,
    source: 'docs',
    type: 'docs.comment',
    title: `Aviso ${id}`,
    read: false,
    created_at: new Date().toISOString(),
    ...extra,
  }) as Notification;

/** El Hub, con los avisos que se le den; `falla` son los ids que no consigue marcar. */
function hubDeAvisos(items: Notification[], falla: string[] = []): string[] {
  const marcados: string[] = [];
  globalThis.fetch = (async (u: RequestInfo | URL, init?: RequestInit) => {
    const url = new URL(String(u instanceof Request ? u.url : u), 'https://hub.test');
    const metodo = init?.method ?? (u instanceof Request ? u.method : 'GET');
    if (url.pathname.includes('/stream')) return new Response(null, { status: 503 });
    if (metodo !== 'GET') {
      const id = items.find(
        (n) => url.pathname.includes(`/${n.id}/`) || url.pathname.endsWith(n.id),
      );
      if (id && falla.includes(id.id)) return new Response(null, { status: 500 });
      if (id) marcados.push(id.id);
      return Response.json({});
    }
    if (url.pathname.endsWith('/token'))
      return Response.json({ accessToken: 'x', access_token: 'x' });
    return Response.json({
      notifications: items,
      items,
      unread: items.length,
      unread_count: items.length,
    });
  }) as typeof fetch;
  return marcados;
}

const TRES = [
  aviso('a', { url: 'https://docs.test/1', title: 'Eva ha comentado' }),
  aviso('b', { url: 'https://docs.test/1', title: 'Luis ha comentado' }),
  aviso('c', { source: 'drive', type: 'drive.shared', title: 'Carpeta compartida' }),
];

async function bandeja(): Promise<void> {
  await pintar(<NotificationsInbox locale="es" hubBaseUrl="https://hub.test" />);
  for (let i = 0; i < 40 && !host.textContent?.includes('Eva ha comentado'); i++)
    await act(async () => void (await new Promise((r) => setTimeout(r, 5))));
  expect(host.textContent).toContain('Eva ha comentado');
}

test('avisos: los de lo mismo se pliegan detrás del primero y se despliegan', async () => {
  hubDeAvisos(TRES);
  await bandeja();
  expect(host.textContent).not.toContain('Luis ha comentado');
  const mas = [...host.querySelectorAll('button')].find((b) =>
    b.textContent?.startsWith('1 más como esta'),
  );
  expect(mas?.getAttribute('aria-expanded')).toBe('false');
  await pulsar(mas);
  expect(host.textContent).toContain('Luis ha comentado');
});

test('avisos: buscar mira lo cargado y lo dice', async () => {
  hubDeAvisos(TRES);
  await bandeja();
  const campo = host.querySelector<HTMLInputElement>('input[type="search"]')!;
  await act(async () => {
    campo.value = 'CARPETA';
    campo.dispatchEvent(new Event('input', { bubbles: true }));
  });
  expect(host.textContent).toContain('Carpeta compartida');
  expect(host.textContent).not.toContain('Eva ha comentado');
  expect(host.textContent).toContain('Se busca solo en lo que ya está cargado.');
});

test('avisos: al marcar varios, lo que falla se queda elegido y se dice', async () => {
  const marcados = hubDeAvisos(TRES, ['b']);
  await bandeja();
  await pulsar(boton('Seleccionar'));
  // Eligiendo se ven todos, también los plegados.
  expect(host.textContent).toContain('Luis ha comentado');
  await pulsar(host.querySelector('input[type="checkbox"]')); // Seleccionar todo
  expect(host.textContent).toContain('3 seleccionadas');
  await pulsar(boton('Marcar como leídas'));
  await act(async () => void (await new Promise((r) => setTimeout(r, 20))));
  expect(marcados.sort()).toEqual(['a', 'c']);
  expect(host.textContent).toContain('1 notificación no se ha podido cambiar y sigue seleccionada');
  expect(host.textContent).toContain('1 seleccionada');
});
