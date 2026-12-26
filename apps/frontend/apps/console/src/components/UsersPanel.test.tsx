/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El filtro de estado de Usuarios y los avisos de la portada que enlazan a él.
 * Lo que se prueba es el camino entero: el aviso lleva a la lista con su filtro,
 * la lista pinta ese filtro elegido, cambiarlo pide al SERVIDOR (no recorta lo
 * cargado), «Cargar más» lo conserva y la URL lo recuerda. Y la ficha de una
 * persona con Rooms caído (suspenderla o quitarla lo dice) y con la sesión caída (se
 * pide entrar en otra pestaña, y no se manda nada si se vuelve con otra organización).
 * Ejecutar: `bun test`.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterAll, afterEach, beforeAll, describe, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import { respuestaSinSesion } from '@sytue/auth/server';
import { catalogs } from '@sytue/i18n';
import type { DirectoryUser } from '../lib/types.js';
import type { OrgInsights } from '../lib/admin.js';

if (typeof document === 'undefined') GlobalRegistrator.register();

// La portada arrastra, a través de la guía de primeros pasos, el wiring del BFF,
// que exige su configuración OIDC al cargarse. Se da antes de importar.
process.env.SYTUE_OIDC_ISSUER ??= 'https://id.ejemplo';
process.env.SYTUE_OIDC_CLIENT_ID ??= 'sytue-console';
process.env.SYTUE_OIDC_CLIENT_SECRET ??= 'secreto-de-prueba';
process.env.SYTUE_OIDC_REDIRECT_URI ??= 'https://admin.ejemplo/auth/callback';
process.env.SYTUE_OIDC_POST_LOGOUT_URI ??= 'https://www.ejemplo/';
process.env.SYTUE_SESSION_SECRET ??= 'x'.repeat(32);
// En bun `import.meta.env` es `process.env`: el prefijo de la consola para `r()`.
process.env.BASE_URL ??= '/admin/';

const { default: UsersPanel } = await import('./UsersPanel.js');
const { default: DashboardPanel } = await import('./DashboardPanel.js');
const { olvidarSesionDeLaPagina, publicarIdentidad } = await import('@sytue/shell/sesion');

const persona = (id: string, extra: Partial<DirectoryUser> = {}): DirectoryUser => ({
  id,
  username: id,
  email: `${id}@acme.test`,
  fullName: id,
  enabled: true,
  emailVerified: true,
  roles: ['member'],
  groups: ['org/acme'],
  tenant: 'acme',
  mfaEnabled: false,
  createdAt: '2026-11-01T10:00:00Z',
  provisioning: { drive: 'synced', chat: 'synced', mail: 'synced' },
  department: '',
  jobTitle: '',
  location: '',
  ...extra,
});

let pedidos: string[] = [];
function servidor(paginas: Record<string, { items: DirectoryUser[]; nextCursor?: string }>) {
  pedidos = [];
  globalThis.fetch = (async (url: string) => {
    pedidos.push(String(url));
    const u = new URL(String(url), 'https://admin.ejemplo');
    if (u.pathname !== '/api/admin/users') return new Response(null, { status: 404 });
    const clave = `${u.searchParams.get('filter') ?? ''}|${u.searchParams.get('cursor') ?? ''}`;
    return new Response(JSON.stringify(paginas[clave] ?? { items: [], nextCursor: '' }), {
      status: 200,
      headers: { 'content-type': 'application/json' },
    });
  }) as unknown as typeof fetch;
}

/** Pone la URL de la página. happy-dom arranca en about:blank, y ahí
 *  `replaceState` con una ruta no cambia nada. */
function irA(ruta: string) {
  (window as unknown as { happyDOM: { setURL: (u: string) => void } }).happyDOM.setURL(
    `https://admin.ejemplo${ruta}`,
  );
}

let host: HTMLElement | null = null;
afterEach(async () => {
  if (host) await act(async () => render(null, host!));
  host = null;
  document.body.innerHTML = '';
  irA('/admin/acme/users');
  // La caída de una prueba no puede quedarse en la página de la siguiente.
  olvidarSesionDeLaPagina();
});

async function esperar(ms = 20) {
  await act(async () => {
    await new Promise((r) => setTimeout(r, ms));
  });
}

async function montar(vnode: preact.VNode) {
  host = document.createElement('div');
  document.body.appendChild(host);
  await act(async () => render(vnode, host!));
  await esperar();
}

const selectorDeEstado = () =>
  document.querySelector<HTMLSelectElement>('select[aria-label="Filtrar por estado"]');

test('la lista llega filtrada y el desplegable lo dice', async () => {
  irA('/admin/acme/users?filter=without_mfa');
  servidor({});
  await montar(
    <UsersPanel
      locale="es"
      users={[persona('sin-mfa')]}
      tenants={[]}
      nextCursor=""
      filter="without_mfa"
    />,
  );
  const sel = selectorDeEstado();
  expect(sel).not.toBeNull();
  expect(sel!.value).toBe('without_mfa');
  // La primera página ya vino filtrada del servidor: no se vuelve a pedir.
  expect(pedidos.filter((p) => p.startsWith('/api/admin/users?'))).toHaveLength(0);
});

test('cambiar el filtro pide al servidor, conserva el filtro al cargar más y lo apunta en la URL', async () => {
  irA('/admin/acme/users?__org=acme');
  servidor({
    'suspended|': { items: [persona('fuera', { enabled: false })], nextCursor: 'c2' },
    'suspended|c2': { items: [persona('fuera2', { enabled: false })], nextCursor: '' },
  });
  await montar(
    <UsersPanel
      locale="es"
      users={[persona('ana', { mfaEnabled: true }), persona('luis', { mfaEnabled: true })]}
      tenants={[]}
      nextCursor="c1"
    />,
  );
  const sel = selectorDeEstado()!;
  expect(sel.value).toBe('');

  await act(async () => {
    sel.value = 'suspended';
    sel.dispatchEvent(new Event('change', { bubbles: true }));
  });
  await esperar();

  expect(pedidos).toContain('/api/admin/users?filter=suspended');
  // La respuesta sustituye a lo cargado: con una suspendida, la lista no está vacía.
  expect(document.body.textContent).not.toContain('Nadie coincide');
  // Lo que ya estaba en la URL se conserva; el filtro se añade.
  expect(window.location.search).toContain('filter=suspended');
  expect(window.location.search).toContain('__org=acme');

  const mas = [...document.querySelectorAll('button')].find(
    (b) => b.textContent?.trim() === 'Cargar más',
  );
  expect(mas).toBeDefined();
  await act(async () => {
    mas!.click();
  });
  await esperar();
  expect(pedidos).toContain('/api/admin/users?filter=suspended&cursor=c2');

  // Volver a «todas» quita el filtro de la URL y de la consulta.
  await act(async () => {
    sel.value = '';
    sel.dispatchEvent(new Event('change', { bubbles: true }));
  });
  await esperar();
  expect(pedidos.at(-1)).toBe('/api/admin/users?');
  expect(window.location.search).not.toContain('filter=');
});

test('con el filtro puesto y nadie en ese estado, la lista vacía lo cuenta como buena noticia', async () => {
  servidor({});
  await montar(
    <UsersPanel locale="es" users={[]} tenants={[]} nextCursor="" filter="without_mfa" />,
  );
  expect(document.body.textContent).toContain('Todas las personas activas tienen segundo factor.');
});

test('los avisos de la portada llevan a Usuarios con su filtro puesto', async () => {
  const insights: OrgInsights = {
    without_mfa: 3,
    suspended: 1,
    unverified_email: 2,
    invitations_expired: 0,
    invitations_pending: 0,
  };
  await montar(
    <DashboardPanel metrics={[]} tenants={[]} events={[]} insights={insights} locale="es" />,
  );
  const enlaces = [...document.querySelectorAll('a')].map((a) => a.getAttribute('href') ?? '');
  for (const f of ['without_mfa', 'suspended', 'unverified_email']) {
    expect(enlaces.some((h) => h.endsWith(`/users?filter=${f}`))).toBe(true);
  }
});

// ---- Suspender o quitar a una persona con Rooms caído (D1) -------------------
//
// Las dos esperan a que Rooms confirme que esa persona ha perdido el acceso, y si
// Rooms no contesta Sytue ID no cambia nada y responde 503
// matrix_revocation_unconfirmed. La ficha decía «Reintenta en unos segundos», que
// manda a repetir enseguida algo que falla igual hasta que Rooms vuelva.

const { useT: traductor } = await import('../i18n/index.js');
const t = traductor('es');
const { useTHerramientas } = await import('../i18n/herramientas/index.js');
const { useTGestion } = await import('../i18n/gestion/index.js');

const sinRooms = () =>
  new Response(
    JSON.stringify({
      error: 'upstream',
      code: 'matrix_revocation_unconfirmed',
      message:
        "Rooms did not confirm that this person's access to Rooms was withdrawn, so nothing was changed. Try again when Rooms is back.",
    }),
    { status: 503, headers: { 'content-type': 'application/json' } },
  );

/** Con quién está la sesión que contesta /auth/session; `null` = sin sesión. */
let sesionActual: { id: string; tenant: string } | null = null;

/**
 * La BFF para la ficha: `accion` contesta a la ruta que se prueba; /auth/session, con
 * `sesionActual`; lo demás, 404. La página se cargó con la administradora de acme.
 */
function servidorDeFicha(ruta: string, accion: () => Response) {
  pedidos = [];
  publicarIdentidad({ id: 'admin', tenant: 'acme' });
  sesionActual = { id: 'admin', tenant: 'acme' };
  globalThis.fetch = (async (url: string, init?: RequestInit) => {
    const camino = new URL(String(url), 'https://admin.ejemplo').pathname;
    if (camino.endsWith('/auth/session'))
      return sesionActual
        ? Response.json({ authenticated: true, user: sesionActual })
        : Response.json({ authenticated: false }, { status: 401 });
    pedidos.push(`${init?.method ?? 'GET'} ${String(url)}`);
    if (camino === ruta) return accion();
    return new Response(null, { status: 404 });
  }) as unknown as typeof fetch;
}

async function abrirFicha(u: DirectoryUser) {
  await montar(<UsersPanel locale="es" users={[u]} tenants={[]} nextCursor="" />);
  const abrir = document.querySelector<HTMLButtonElement>(
    `button[aria-label="${t('users.openRecord', { name: u.fullName })}"]`,
  );
  if (!abrir) throw new Error('no se ve la fila de la persona');
  await act(async () => abrir.click());
  await esperar();
}

const boton = (texto: string) =>
  [...document.querySelectorAll<HTMLButtonElement>('button')].find(
    (b) => b.textContent?.trim() === texto,
  );

// La lista es virtual y en happy-dom no mide nada: sin alto no pinta ninguna fila y
// no hay ficha que abrir. Se le da un alto solo a estas pruebas, como en Contacts.
const geometriaOriginal = new Map<string, PropertyDescriptor | undefined>();

describe('la ficha con Rooms caído o sin sesión', () => {
  beforeAll(() => {
    for (const [campo, medida] of [
      ['clientHeight', 600],
      ['clientWidth', 800],
    ] as const) {
      geometriaOriginal.set(campo, Object.getOwnPropertyDescriptor(HTMLElement.prototype, campo));
      Object.defineProperty(HTMLElement.prototype, campo, {
        configurable: true,
        get: () => medida,
      });
    }
  });
  afterAll(() => {
    for (const [campo, d] of geometriaOriginal) {
      if (d) Object.defineProperty(HTMLElement.prototype, campo, d);
      else Reflect.deleteProperty(HTMLElement.prototype, campo);
    }
  });

  // VISTO EN ROJO (2026-12-13): con la ficha leyendo solo el status, el aviso decía
  // «Reintenta en unos segundos.». Lo que propaga el código es el BFF
  // (lib/usuarios-estado-bff.test.ts).
  test('suspender con Rooms caído dice que no cambió nada y la persona sigue con acceso', async () => {
    servidorDeFicha('/api/admin/users/ana/status', sinRooms);
    await abrirFicha(persona('ana'));
    const interruptor = document.querySelector<HTMLInputElement>('input[role="switch"]');
    if (!interruptor) throw new Error('no hay interruptor de acceso');
    await act(async () => interruptor.click());
    const suspender = boton(t('users.suspend.action'));
    if (!suspender) throw new Error('no hay botón de confirmar la suspensión');
    await act(async () => suspender.click());
    await esperar();

    expect(pedidos).toContain('POST /api/admin/users/ana/status');
    const texto = document.body.textContent ?? '';
    expect(texto).toContain(t('users.toast.statusFailed'));
    expect(texto).toContain(t('platform.members.error.roomsUnconfirmed'));
    expect(texto).not.toContain(t('common.tryAgain'));
    // La ficha vuelve a como estaba: Sytue ID no ha cambiado nada.
    expect(document.querySelector<HTMLInputElement>('input[role="switch"]')?.checked).toBe(true);
  });

  // VISTO EN ROJO (2026-12-13): con la ficha leyendo solo el status, el aviso decía
  // «Reintenta en unos segundos.».
  test('quitar de la organización con Rooms caído dice que sigue en ella', async () => {
    servidorDeFicha('/api/admin/users/ana/membership', sinRooms);
    await abrirFicha(persona('ana'));
    const quitar = document.getElementById('remove-trigger');
    if (!quitar) throw new Error('no hay botón de quitar');
    await act(async () => quitar.click());
    const confirmar = document.getElementById('remove-confirm');
    if (!confirmar) throw new Error('no hay botón de confirmar');
    await act(async () => confirmar.click());
    await esperar();

    expect(pedidos).toContain('DELETE /api/admin/users/ana/membership');
    const texto = document.body.textContent ?? '';
    expect(texto).toContain(t('users.toast.removeFailed'));
    expect(texto).toContain(t('users.toast.removeRoomsUnconfirmed'));
    expect(texto).not.toContain(t('common.tryAgain'));
  });

  // VISTO EN ROJO (2026-12-22): sin el aviso, la ficha de quien su directorio desactivó aquí
  // decía lo mismo que la de una cuenta suspendida entera.
  test('dice si la inhabilitación es solo de esta organización, y al reactivarla deja de decirlo', async () => {
    const aviso = useTHerramientas('es')('herr.suspendidaAqui');
    servidorDeFicha('/api/admin/users/ana/status', () => Response.json({ status: 'active' }));
    await abrirFicha(persona('ana', { enabled: false }));
    expect(document.body.textContent).not.toContain(aviso);
    await abrirFicha(persona('eva', { enabled: false, suspendedHere: true }));
    expect(document.body.textContent).toContain(aviso);

    servidorDeFicha('/api/admin/users/eva/status', () => Response.json({ status: 'active' }));
    const interruptor = [...document.querySelectorAll<HTMLInputElement>('input[role="switch"]')].at(
      -1,
    );
    if (!interruptor) throw new Error('no hay interruptor de acceso');
    await act(async () => interruptor.click());
    await esperar();
    expect(pedidos).toContain('POST /api/admin/users/eva/status');
    expect(document.body.textContent).not.toContain(aviso);
  });

  // VISTO EN ROJO (2026-12-22): sin mirar el código, el aviso decía «Reintenta en unos
  // segundos.», y esa cuenta solo la puede desbloquear la plataforma.
  test('reactivar a quien bloqueó la plataforma dice por qué no y sigue suspendida', async () => {
    servidorDeFicha('/api/admin/users/ana/status', () =>
      Response.json({ error: 'upstream', code: 'platform_blocked' }, { status: 409 }),
    );
    await abrirFicha(persona('ana', { enabled: false }));
    const interruptor = document.querySelector<HTMLInputElement>('input[role="switch"]');
    if (!interruptor) throw new Error('no hay interruptor de acceso');
    await act(async () => interruptor.click());
    await esperar();

    expect(pedidos).toContain('POST /api/admin/users/ana/status');
    const texto = document.body.textContent ?? '';
    expect(texto).toContain(t('users.toast.statusFailed'));
    expect(texto).toContain(useTGestion('es')('gestion.lote.codigo.platform_blocked'));
    expect(texto).not.toContain(t('common.tryAgain'));
    expect(document.querySelector<HTMLInputElement>('input[role="switch"]')?.checked).toBe(false);
  });

  test('quitar al último administrador sigue diciendo lo de siempre', async () => {
    servidorDeFicha(
      '/api/admin/users/ana/membership',
      () =>
        new Response(JSON.stringify({ error: 'upstream', code: 'conflict' }), {
          status: 409,
          headers: { 'content-type': 'application/json' },
        }),
    );
    await abrirFicha(persona('ana'));
    await act(async () => document.getElementById('remove-trigger')!.click());
    await act(async () => document.getElementById('remove-confirm')!.click());
    await esperar();
    const texto = document.body.textContent ?? '';
    expect(texto).toContain(t('users.toast.removeLastAdmin'));
    expect(texto).not.toContain(t('users.toast.removeRoomsUnconfirmed'));
  });

  /** Cambia el rol en el desplegable de la ficha. */
  async function elegirRol(rol: string) {
    const sel = document.getElementById('member-role') as HTMLSelectElement | null;
    if (!sel) throw new Error('no hay desplegable de rol');
    sel.value = rol;
    await act(async () => {
      sel.dispatchEvent(new Event('change', { bubbles: true }));
    });
    await esperar();
  }

  // VISTO EN ROJO (2026-12-14): con `changeRole` en `fetch`, salía «No se pudo cambiar
  // el rol» con «Reintenta en unos segundos.» y ningún aviso de sesión.
  test('cambiar el rol con la sesión caída pide entrar en otra pestaña y la ficha sigue igual', async () => {
    servidorDeFicha('/api/admin/users/ana/role', () => respuestaSinSesion());
    await abrirFicha(persona('ana'));
    await elegirRol('admin');

    expect(pedidos).toContain('POST /api/admin/users/ana/role');
    const texto = document.body.textContent ?? '';
    expect(texto).toContain(catalogs.es['session.endedKeepWork']);
    expect(texto).not.toContain(t('users.toast.roleFailed'));
    const enlace = document.querySelector<HTMLAnchorElement>('a[target="_blank"]');
    expect(enlace?.textContent).toContain(catalogs.es['session.signInNewTab']);
    // No se ha cambiado nada: el desplegable vuelve al rol de antes.
    expect((document.getElementById('member-role') as HTMLSelectElement).value).toBe('member');
  });

  // VISTO EN ROJO (2026-12-14): con `antesDeMandar` contestando siempre `bien`, el
  // segundo intento llegaba a la BFF y cambiaba el rol en la organización de la cookie.
  test('si se vuelve a entrar con otra organización, el cambio de rol no se manda', async () => {
    servidorDeFicha('/api/admin/users/ana/role', () => respuestaSinSesion());
    await abrirFicha(persona('ana'));
    await elegirRol('admin');
    // En la pestaña nueva se entró, pero la organización activa ya es otra.
    sesionActual = { id: 'admin', tenant: 'globex' };
    await elegirRol('admin');

    expect(pedidos.filter((p) => p === 'POST /api/admin/users/ana/role')).toHaveLength(1);
    const texto = document.body.textContent ?? '';
    expect(texto).toContain(catalogs.es['session.otherAccount']);
    expect(texto).not.toContain(t('users.toast.roleFailed'));
  });
});
