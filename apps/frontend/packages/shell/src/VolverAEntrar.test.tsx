/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * «Vuelve a entrar» (`VolverAEntrar.tsx`): en esta pestaña navega al login de la app y
 * vuelve a esta página; con `enOtraPestana` es un enlace a una pestaña nueva y ESTA no
 * se mueve, que es lo que guarda lo escrito. Ejecutar: `bun test`.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterAll, afterEach, beforeAll, expect, mock, spyOn, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import { useState } from 'preact/hooks';
import { I18nProvider } from '@sytue/i18n/preact';
import { respuestaSinSesion } from '@sytue/auth/server';
import { catalogs } from '@sytue/i18n';

let registradoAqui = false;
beforeAll(() => {
  if (typeof document === 'undefined') {
    GlobalRegistrator.register();
    registradoAqui = true;
  }
});
afterAll(async () => {
  if (registradoAqui) await GlobalRegistrator.unregister();
});

const { AvisoDeSesion, useSesionCaida, VolverAEntrar } = await import('./VolverAEntrar.js');
const { caidaEn, olvidarSesionDeLaPagina, publicarIdentidad } =
  await import('./sesionDeLaPagina.js');
const en = catalogs.en;

let host: HTMLElement | null = null;
afterEach(() => {
  if (host) render(null, host);
  host?.remove();
  host = null;
  delete (window as { __sytueBase?: string }).__sytueBase;
  delete (window as { Capacitor?: unknown }).Capacitor;
  olvidarSesionDeLaPagina();
  globalThis.fetch = fetchOriginal;
});
const fetchOriginal = globalThis.fetch;

async function montar(props: Parameters<typeof VolverAEntrar>[0]): Promise<HTMLElement> {
  host = document.createElement('div');
  document.body.appendChild(host);
  await act(async () =>
    render(
      <I18nProvider locale="en">
        <VolverAEntrar {...props} />
      </I18nProvider>,
      host!,
    ),
  );
  return host;
}

const ruta = (): string => window.location.pathname + window.location.search;

// VISTO EN ROJO (2026-12-14): con `reautenticar` por defecto en falso, el login salía
// sin `reauth=1` y volvía con la identificación vieja.
test('en esta pestaña navega al login y vuelve aquí, con reauth salvo en la sesión caída', async () => {
  const ir = spyOn(window.location, 'assign').mockImplementation(() => undefined);
  try {
    const h = await montar({ motivo: 'Hace falta entrar otra vez.' });
    expect(h.textContent).toContain('Hace falta entrar otra vez.');
    const boton = h.querySelector('button');
    expect(boton?.textContent?.trim()).toBe(en['session.signInAgain']);
    await act(async () => boton!.click());
    const destino = new URL(String(ir.mock.calls[0]![0]), 'http://prueba.invalid');
    expect(destino.pathname).toBe('/auth/login');
    expect(destino.searchParams.get('reauth')).toBe('1');
    expect(destino.searchParams.get('returnTo')).toBe(ruta());

    render(null, h);
    const h2 = await montar({ motivo: en['session.ended'], reautenticar: false });
    await act(async () => h2.querySelector('button')!.click());
    const sinReauth = new URL(String(ir.mock.calls[1]![0]), 'http://prueba.invalid');
    expect(sinReauth.searchParams.get('reauth')).toBeNull();
  } finally {
    ir.mockRestore();
  }
});

// VISTO EN ROJO (2026-12-14): con `enOtraPestana` pintando el mismo botón que navega en
// esta pestaña, no había enlace y el clic llamaba a `location.assign`: lo escrito se iba.
test('en otra pestaña es un enlace al login de la app y esta página no se mueve', async () => {
  (window as { __sytueBase?: string }).__sytueBase = '/admin';
  const ir = spyOn(window.location, 'assign').mockImplementation(() => undefined);
  try {
    const h = await montar({
      motivo: en['session.endedKeepWork'],
      reautenticar: false,
      enOtraPestana: true,
    });
    const enlace = h.querySelector('a');
    expect(enlace?.textContent?.trim()).toBe(en['session.signInNewTab']);
    expect(enlace?.getAttribute('target')).toBe('_blank');
    expect(enlace?.getAttribute('rel')).toBe('noopener');
    const destino = new URL(enlace!.getAttribute('href')!, 'http://prueba.invalid');
    // Con el prefijo que publica el servidor: bajo el host de organización, la ruta a
    // pelo es la raíz del host, un 404.
    expect(destino.pathname).toBe('/admin/auth/login');
    expect(destino.searchParams.get('returnTo')).toBe(ruta());
    expect(destino.searchParams.get('reauth')).toBeNull();
    // Se evita la navegación de verdad en happy-dom; lo que importa es que nadie
    // mueva ESTA pestaña.
    enlace!.addEventListener('click', (e) => e.preventDefault());
    await act(async () => enlace!.click());
    expect(ir).not.toHaveBeenCalled();
    expect(h.querySelector('button')).toBeNull();
  } finally {
    ir.mockRestore();
  }
});

// VISTO EN ROJO (2026-12-14): sin mirar `locale`, la consola (que da el idioma por props
// y no monta proveedor) sacaba el botón en el idioma del navegador de pruebas, en inglés.
test('con `locale` habla el idioma que le da la isla, sin proveedor', async () => {
  host = document.createElement('div');
  document.body.appendChild(host);
  await act(async () =>
    render(<VolverAEntrar motivo="x" reautenticar={false} locale="es" />, host!),
  );
  expect(host.querySelector('button')?.textContent?.trim()).toBe(
    catalogs.es['session.signInAgain'],
  );
});

/** Un formulario cualquiera con lo escrito y `useSesionCaida`. */
function Formulario({ enOtraPestana }: { enOtraPestana?: boolean } = {}) {
  const sesion = useSesionCaida({
    locale: 'en',
    ...(enOtraPestana === false ? { enOtraPestana } : {}),
  });
  const [error, setError] = useState('');
  async function guardar(): Promise<void> {
    setError('');
    try {
      const res = await sesion.mandar('/api/guardar', { method: 'POST', body: 'lo escrito' });
      if (!res) return;
      setError(res.ok ? '' : 'No se pudo guardar');
    } catch {
      setError('Reintenta');
    }
  }
  return (
    <div>
      <textarea />
      <button type="button" onClick={() => void guardar()}>
        Guardar
      </button>
      {sesion.aviso}
      {error ? <p role="alert">{error}</p> : null}
    </div>
  );
}

/**
 * El BFF de mentira: `/auth/session` contesta con `sesion()` y lo demás con `guardar()`.
 * Apunta qué se ha mandado a `/api/guardar`, que es lo que no puede pasar con otra cuenta.
 */
function bff(opciones: {
  guardar: () => Response | Promise<Response>;
  sesion?: () => { id: string; tenant?: string } | null;
}) {
  const mandados: string[] = [];
  globalThis.fetch = mock(async (input: RequestInfo | URL, init?: RequestInit) => {
    const url = String(input);
    if (url.endsWith('/auth/session')) {
      const u = opciones.sesion?.() ?? null;
      return u
        ? Response.json({ authenticated: true, user: u })
        : Response.json({ authenticated: false }, { status: 401 });
    }
    mandados.push(String(init?.body ?? ''));
    return opciones.guardar();
  }) as unknown as typeof fetch;
  return mandados;
}

async function montarFormulario(
  props: { enOtraPestana?: boolean } = {},
): Promise<() => Promise<void>> {
  host = document.createElement('div');
  document.body.appendChild(host);
  await act(async () => render(<Formulario {...props} />, host!));
  return async () => {
    await act(async () => host!.querySelector('button')!.click());
    for (let i = 0; i < 4; i++) await act(async () => await new Promise((r) => setTimeout(r, 0)));
  };
}

// VISTO EN ROJO (2026-12-14): con `comprobar` sin mirar la respuesta (siempre falso), la
// sesión caída salía como «No se pudo guardar» y sin enlace a la pestaña nueva.
test('useSesionCaida: la sesión caída da el aviso de pestaña nueva y se va al volver', async () => {
  publicarIdentidad({ id: 'ana', tenant: 'acme' });
  let respuesta = (): Response => respuestaSinSesion();
  bff({ guardar: () => respuesta(), sesion: () => ({ id: 'ana', tenant: 'acme' }) });
  const guardar = await montarFormulario();
  await guardar();
  expect(host!.textContent).toContain(en['session.endedKeepWork']);
  expect(host!.textContent).not.toContain('No se pudo guardar');
  expect(host!.querySelector('a[target="_blank"]')?.textContent?.trim()).toBe(
    en['session.signInNewTab'],
  );

  // Otro fallo no es la sesión caída: el aviso se va y queda el error de siempre.
  respuesta = () => new Response('{}', { status: 500 });
  await guardar();
  expect(host!.textContent).not.toContain(en['session.endedKeepWork']);
  expect(host!.textContent).toContain('No se pudo guardar');
});

// VISTO EN ROJO (2026-12-14): sin preguntar a /auth/session antes de mandar, lo escrito
// para `acme` se mandaba con la sesión de `otra` (las rutas del BFF no llevan la
// organización) y salía como guardado.
test('después de una caída, con otra cuenta u organización no se manda lo escrito', async () => {
  publicarIdentidad({ id: 'ana', tenant: 'acme' });
  let sesion: { id: string; tenant?: string } | null = null;
  let caida = true;
  const mandados = bff({
    guardar: () => (caida ? respuestaSinSesion() : new Response('{}', { status: 200 })),
    sesion: () => sesion,
  });
  const guardar = await montarFormulario();
  await guardar();
  expect(mandados).toHaveLength(1);
  expect(host!.textContent).toContain(en['session.endedKeepWork']);

  // Sigue sin sesión: ni se manda, ni cambia el aviso.
  await guardar();
  expect(mandados).toHaveLength(1);
  expect(host!.textContent).toContain(en['session.endedKeepWork']);

  // Vuelve, pero con la organización `otra` activa: no se manda y se dice por qué.
  caida = false;
  sesion = { id: 'ana', tenant: 'otra' };
  await guardar();
  expect(mandados).toHaveLength(1);
  expect(host!.textContent).toContain(en['session.otherAccount']);
  expect(host!.querySelector('button')?.textContent).toBe('Guardar');
  expect(host!.textContent).toContain(en['session.reload']);

  // Otra cuenta en la misma organización: lo mismo.
  sesion = { id: 'bea', tenant: 'acme' };
  await guardar();
  expect(mandados).toHaveLength(1);
  expect(host!.textContent).toContain(en['session.otherAccount']);

  // Con la de antes, se manda y el aviso se va.
  sesion = { id: 'ana', tenant: 'acme' };
  await guardar();
  expect(mandados).toHaveLength(2);
  expect(host!.textContent).not.toContain(en['session.otherAccount']);
  expect(host!.textContent).not.toContain(en['session.endedKeepWork']);
});

// VISTO EN ROJO (2026-12-14): sin preguntar nada antes de mandar cuando la página no ha
// visto caer la sesión, aquí salían dos peticiones a /auth/session de más.
test('sin caída no se pregunta a /auth/session: se manda y ya', async () => {
  publicarIdentidad({ id: 'ana', tenant: 'acme' });
  bff({ guardar: () => new Response('{}', { status: 200 }) });
  const guardar = await montarFormulario();
  await guardar();
  await guardar();
  const urls = (globalThis.fetch as unknown as { mock: { calls: unknown[][] } }).mock.calls.map(
    (c) => String(c[0]),
  );
  expect(urls).toEqual(['/api/guardar', '/api/guardar']);
});

// VISTO EN ROJO (2026-12-14): sin quitar el aviso cuando `fetch` lanza, salían a la vez
// «Your session has ended…» y «Reintenta», y lo primero ya no era verdad.
test('un fallo de red después del aviso lo quita: queda solo el de la red', async () => {
  publicarIdentidad({ id: 'ana', tenant: 'acme' });
  bff({ guardar: () => respuestaSinSesion() });
  const guardar = await montarFormulario();
  await guardar();
  expect(host!.textContent).toContain(en['session.endedKeepWork']);
  // Sin red, ni /auth/session ni el BFF contestan.
  globalThis.fetch = mock(async () => {
    throw new TypeError('Failed to fetch');
  }) as unknown as typeof fetch;
  await guardar();
  expect(host!.textContent).toContain('Reintenta');
  expect(host!.textContent).not.toContain(en['session.endedKeepWork']);
});

// VISTO EN ROJO (2026-12-14): en la app móvil el aviso prometía «lo que has escrito sigue
// aquí» con un enlace `target="_blank"`, que el WebView de Capacitor abre en la misma vista
// (Android) o en Safari sin la cookie (iOS): lo escrito se perdía o se entraba en bucle.
test('en la app móvil no hay pestaña nueva: entrar aquí, y avisa de copiar lo escrito', async () => {
  (window as { Capacitor?: unknown }).Capacitor = {};
  publicarIdentidad({ id: 'ana', tenant: 'acme' });
  bff({ guardar: () => respuestaSinSesion() });
  const guardar = await montarFormulario();
  await guardar();
  expect(host!.textContent).toContain(en['session.endedNative']);
  expect(host!.textContent).not.toContain(en['session.endedKeepWork']);
  expect(host!.querySelector('a[target="_blank"]')).toBeNull();
  const botones = [...host!.querySelectorAll('button')].map((b) => b.textContent?.trim());
  expect(botones).toContain(en['session.signInAgain']);
});

// VISTO EN ROJO (2026-12-14): sin `AvisoDeSesion` callándose cuando un formulario ya
// enseña el suyo, la página decía lo mismo dos veces.
test('AvisoDeSesion: sale con la caída de la página, se calla ante el de un formulario y se va al volver', async () => {
  publicarIdentidad({ id: 'ana', tenant: 'acme' });
  const pagina = document.createElement('div');
  document.body.appendChild(pagina);
  try {
    await act(async () =>
      render(
        <I18nProvider locale="en">
          <AvisoDeSesion />
        </I18nProvider>,
        pagina,
      ),
    );
    expect(pagina.textContent).toBe('');
    await act(async () => void (await caidaEn(respuestaSinSesion())));
    expect(pagina.textContent).toContain(en['session.endedKeepWork']);

    // Un formulario enseña su propio aviso: el de la página se calla.
    let sesion: { id: string } | null = null;
    bff({ guardar: () => respuestaSinSesion(), sesion: () => sesion });
    const guardar = await montarFormulario();
    await guardar();
    expect(host!.textContent).toContain(en['session.endedKeepWork']);
    expect(pagina.textContent).toBe('');

    // Vuelve la misma sesión: se van los dos.
    sesion = { id: 'ana', tenant: 'acme' } as { id: string };
    bff({ guardar: () => new Response('{}', { status: 200 }), sesion: () => sesion });
    await guardar();
    expect(host!.textContent).not.toContain(en['session.endedKeepWork']);
    expect(pagina.textContent).toBe('');
  } finally {
    render(null, pagina);
    pagina.remove();
  }
});
