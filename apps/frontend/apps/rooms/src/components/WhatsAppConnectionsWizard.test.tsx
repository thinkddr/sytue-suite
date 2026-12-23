/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El asistente de WhatsApp Business con la sesión caída (`WhatsAppConnectionsWizard.tsx`):
 * ni al cargar, ni al preparar la autorización, ni al cerrar el consentimiento de Meta, ni
 * al conectar dice «No se pudo…»: dice que hay que volver a entrar, en una pestaña nueva,
 * y lo hecho se queda para repetir (el consentimiento de Meta, sin volver a pedirlo).
 * Contra un BFF falso y una ventana de Meta falsa. Ejecutar: `bun test`.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterAll, afterEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import { respuestaSinSesion } from '@sytue/auth/server';
import { catalogs } from '@sytue/i18n';
import { I18nProvider } from '@sytue/i18n/preact';
import { suiteApex } from '@sytue/config';

const registrado = typeof document === 'undefined';
if (registrado) GlobalRegistrator.register();
const fetchOriginal = globalThis.fetch;
afterAll(async () => {
  if (registrado) await GlobalRegistrator.unregister();
});

const { WhatsAppConnectionsWizard } = await import('./WhatsAppConnectionsWizard.js');
const { olvidarSesionDeLaPagina, publicarIdentidad } = await import('@sytue/shell/sesion');

const t = ((k: string) => k) as never;
const comun = catalogs.en;

const abrirOriginal = window.open;
let host: HTMLElement | null = null;
afterEach(() => {
  globalThis.fetch = fetchOriginal;
  window.open = abrirOriginal;
  if (host) render(null, host);
  host?.remove();
  host = null;
  olvidarSesionDeLaPagina();
});

/** Con quién está la sesión que contesta /auth/session; `null` = sin sesión. */
let sesionActual: { id: string; tenant: string } | null = null;
/** Las acciones (`action` del cuerpo) de los POST que han llegado al BFF. */
let acciones: string[] = [];

/** El BFF: el GET dice si hay WhatsApp (o `alCargar()`); el POST, `alPedir(accion)`. */
function bff(
  alCargar: () => Response,
  alPedir: (accion: string) => Response = () => respuestaSinSesion(),
) {
  publicarIdentidad({ id: 'ana', tenant: 'acme' });
  sesionActual = { id: 'ana', tenant: 'acme' };
  acciones = [];
  globalThis.fetch = (async (url: RequestInfo | URL, init?: RequestInit) => {
    if (String(url).endsWith('/auth/session'))
      return sesionActual
        ? Response.json({ authenticated: true, user: sesionActual })
        : Response.json({ authenticated: false }, { status: 401 });
    if ((init?.method ?? 'GET') === 'GET') return alCargar();
    const accion = (JSON.parse(String(init?.body ?? '{}')) as { action?: string }).action ?? '';
    acciones.push(accion);
    return alPedir(accion);
  }) as unknown as typeof fetch;
}

async function esperar(): Promise<void> {
  for (let i = 0; i < 6; i++) await act(async () => await new Promise((r) => setTimeout(r, 0)));
}

let conectado = false;

/** Monta el asistente con un equipo y devuelve dónde pinta su pie. */
async function montar(): Promise<HTMLElement> {
  conectado = false;
  host = document.createElement('div');
  document.body.appendChild(host);
  const pie = document.createElement('div');
  host.appendChild(pie);
  const cuerpo = document.createElement('div');
  host.appendChild(cuerpo);
  await act(async () =>
    render(
      <I18nProvider locale="en">
        <WhatsAppConnectionsWizard
          teams={[{ id: 'equipo-1', name: 'Ventas' }]}
          footerTarget={pie}
          onClose={() => undefined}
          onConnected={() => {
            conectado = true;
          }}
          t={t}
        />
      </I18nProvider>,
      cuerpo,
    ),
  );
  await esperar();
  return pie;
}

const boton = (donde: ParentNode, texto: string) =>
  [...donde.querySelectorAll<HTMLButtonElement>('button')].find(
    (b) => b.textContent?.trim() === texto,
  );

/** Elige el equipo y pasa a preparar la autorización. */
async function elegirEquipo(pie: HTMLElement): Promise<void> {
  const equipo = host!.querySelector<HTMLSelectElement>('#wa-signup-team')!;
  await act(async () => {
    equipo.value = 'equipo-1';
    equipo.dispatchEvent(new Event('change', { bubbles: true }));
  });
  const seguir = [...pie.querySelectorAll('button')].filter((b) => !b.disabled).at(-1);
  expect(seguir).toBeDefined();
  await act(async () => seguir!.click());
  await esperar();
}

/** El aviso de la sesión caída con su enlace a una pestaña nueva. */
function avisoDeOtraPestana(): void {
  expect(host!.textContent).toContain(comun['session.endedKeepWork']);
  const enlace = host!.querySelector<HTMLAnchorElement>('a[target="_blank"]');
  expect(enlace?.textContent?.trim()).toBe(comun['session.signInNewTab']);
}

const preparado = {
  instance_id: 'w1',
  state: 's1',
  app_id: '1',
  config_id: '2',
  graph_version: 'v20.0',
};
const numeros = {
  instance_id: 'w1',
  numbers: [
    { id: 'n1', display_phone: '+34 600', verified_name: 'Ventas', registration_required: false },
  ],
};

/**
 * La ventana de Meta, falsa: `window.open` la devuelve, y la prueba contesta por ella
 * con los mensajes que mandaría la de Integrations. Devuelve cuántas veces se ha abierto.
 */
function ventanaDeMeta(): { abiertas: () => number } {
  let abiertas = 0;
  const ventana = { closed: false, close: () => undefined, postMessage: () => undefined };
  const origen = `https://integrations.${suiteApex}`;
  const decir = (data: unknown): void => {
    const ev = new Event('message');
    Object.assign(ev, { origin: origen, source: ventana, data });
    window.dispatchEvent(ev);
  };
  window.open = (() => {
    abiertas++;
    // Lista, y en cuanto la página le pasa el arranque, el código de Meta.
    queueMicrotask(() => {
      decir({ type: 'sytue:whatsapp:ready' });
      decir({ type: 'sytue:whatsapp:code', state: 's1', code: 'codigo-de-meta' });
    });
    return ventana;
  }) as unknown as typeof window.open;
  return { abiertas: () => abiertas };
}

// VISTO EN ROJO (2026-12-14): con el código anterior, la sesión caída al cargar decía
// «appConnection.failed» con un «Reintentar» que no podía salir bien. Y con el botón de
// esta misma pestaña («session.ended»), el enlace a una nueva no estaba.
test('con la sesión caída al cargar, ofrece entrar en otra pestaña y reintentar', async () => {
  bff(() => respuestaSinSesion());
  await montar();
  avisoDeOtraPestana();
  expect(host!.textContent).not.toContain('appConnection.failed');
  expect(boton(host!, 'action.retry')).toBeDefined();
});

// VISTO EN ROJO (2026-12-14): con el código anterior, la sesión caída al preparar la
// autorización con Meta decía «appConnection.failed». Y con el botón de esta misma
// pestaña, el enlace a una nueva no estaba.
test('con la sesión caída al preparar la autorización, ofrece entrar en otra pestaña', async () => {
  bff(() => Response.json({ available: true }));
  await elegirEquipo(await montar());
  avisoDeOtraPestana();
  expect(host!.textContent).not.toContain('appConnection.failed');
});

// Un fallo que no es de sesión se sigue diciendo como tal.
// VISTO EN ROJO (2026-12-14): con `post` tomando cualquier respuesta fallida por la
// sesión caída, no salía el aviso de error y sí el de volver a entrar.
test('un 500 al preparar sigue diciendo que no se pudo', async () => {
  bff(
    () => Response.json({ available: true }),
    () => Response.json({ error: { code: 'internal' } }, { status: 500 }),
  );
  await elegirEquipo(await montar());
  expect(host!.querySelector('[role="alert"]')?.textContent).toBe('appConnection.failed');
  expect(host!.querySelector('a[target="_blank"]')).toBeNull();
});

// VISTO EN ROJO (2026-12-14): con el código anterior, el aviso al cerrar el consentimiento
// era el de esta misma pestaña («session.ended»), y el botón para seguir con Meta se iba:
// había que prepararlo y pasar por Meta otra vez.
test('con la sesión caída al cerrar el consentimiento de Meta, se reenvía el mismo al volver', async () => {
  let caida = true;
  bff(
    () => Response.json({ available: true }),
    (accion) =>
      accion === 'start'
        ? Response.json(preparado)
        : accion === 'finish' && caida
          ? respuestaSinSesion()
          : Response.json(numeros),
  );
  const meta = ventanaDeMeta();
  const pie = await montar();
  await elegirEquipo(pie);
  await act(async () => boton(pie, 'appConnection.continue')!.click());
  await esperar();
  avisoDeOtraPestana();
  expect(host!.textContent).not.toContain('appConnection.failed');

  // En la otra pestaña se ha vuelto a entrar con la misma cuenta: seguir cierra el mismo
  // consentimiento, sin abrir Meta otra vez.
  caida = false;
  await act(async () => boton(pie, 'appConnection.continue')!.click());
  await esperar();
  expect(acciones).toEqual(['start', 'finish', 'finish']);
  expect(meta.abiertas()).toBe(1);
  expect(host!.querySelector('#wa-signup-number')).not.toBeNull();
});

// VISTO EN ROJO (2026-12-14): con el código anterior, el aviso al conectar era el de esta
// misma pestaña («session.ended»), que al entrar tiraba el número y el PIN.
test('con la sesión caída al conectar, el número se queda y se conecta al volver', async () => {
  let caida = true;
  bff(
    () => Response.json({ available: true }),
    (accion) =>
      accion === 'start'
        ? Response.json(preparado)
        : accion === 'finish'
          ? Response.json(numeros)
          : caida
            ? respuestaSinSesion()
            : Response.json({ account: { id: 'cuenta-1' } }),
  );
  ventanaDeMeta();
  const pie = await montar();
  await elegirEquipo(pie);
  await act(async () => boton(pie, 'appConnection.continue')!.click());
  await esperar();
  // Un solo número: viene elegido. Al repaso, y a conectar.
  await act(async () => boton(pie, comun['ui.wizard.next'])!.click());
  await esperar();
  await act(async () => boton(pie, 'integrations.bridgeConnect')!.click());
  await esperar();
  avisoDeOtraPestana();
  expect(conectado).toBe(false);

  caida = false;
  await act(async () => boton(pie, 'integrations.bridgeConnect')!.click());
  await esperar();
  expect(acciones).toEqual(['start', 'finish', 'connect', 'connect']);
  expect(conectado).toBe(true);
});
