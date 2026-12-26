/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Qué dice la política con gente de fuera cuando no se puede guardar: el nombre que no es
 * de organización, con su nombre, se lee con `codigoDeError` del cuerpo que aplana el BFF
 * (`lib/politicaDeFuera.ts`, `{ error: <código>, details: { org } }`); y el 401 sin
 * sesión, que trae el código en el sobre de httpx (D25), no se confunde con él: dice que
 * hay que volver a entrar, en otra pestaña para no perder la lista escrita. Contra un BFF
 * falso. Ejecutar: `bun test`.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, expect, spyOn, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import { respuestaSinSesion } from '@sytue/auth/server';
import { catalogs } from '@sytue/i18n';

if (typeof document === 'undefined') GlobalRegistrator.register();

const { PoliticaDeFuera } = await import('./PoliticaDeFuera.js');
const { olvidarSesionDeLaPagina, publicarIdentidad } = await import('@sytue/shell/sesion');
const { es } = await import('../i18n/messages/es.js');

const CODIGO = 'pdf_signature_policy_org';
const original = globalThis.fetch;
let host: HTMLElement | null = null;

afterEach(() => {
  globalThis.fetch = original;
  olvidarSesionDeLaPagina();
  if (host) render(null, host);
  host?.remove();
  host = null;
});

/** Los textos comunes (los de `VolverAEntrar`) en el idioma de la prueba. */
const comun = catalogs.es;

/** Con quién está la sesión que contesta /auth/session: por defecto, la de la página. */
let sesionActual: { id: string; tenant: string } | null = { id: 'ana', tenant: 'acme' };

/**
 * El BFF: el GET da la política guardada (o `alCargar()`); el POST, `alGuardar()`; y
 * /auth/session, `sesionActual`. Devuelve los cuerpos de los POST que han llegado.
 */
function bff(
  alGuardar: () => Response,
  alCargar = () =>
    new Response(JSON.stringify({ mode: 'confianza', trusted: ['acme.eu'] }), { status: 200 }),
): string[] {
  publicarIdentidad({ id: 'ana', tenant: 'acme' });
  sesionActual = { id: 'ana', tenant: 'acme' };
  const posts: string[] = [];
  globalThis.fetch = (async (url: RequestInfo | URL, init?: RequestInit) => {
    if (String(url).endsWith('/auth/session'))
      return sesionActual
        ? Response.json({ authenticated: true, user: sesionActual })
        : Response.json({ authenticated: false }, { status: 401 });
    if ((init?.method ?? 'GET') === 'GET') return alCargar();
    posts.push(String(init?.body ?? ''));
    return alGuardar();
  }) as unknown as typeof fetch;
  return posts;
}

async function esperar(): Promise<void> {
  for (let i = 0; i < 5; i++) await act(async () => await new Promise((r) => setTimeout(r, 0)));
}

async function montar(): Promise<void> {
  host = document.createElement('div');
  document.body.appendChild(host);
  await act(async () =>
    render(
      <PoliticaDeFuera
        locale="es"
        ruta="/api/admin/external-signatures"
        nombre="firmas"
        codigoOrg={CODIGO}
        textos={{
          seccion: 'Firmas',
          ayudaModo: () => '',
          ayudaConfianza: '',
          cargaFallida: '',
        }}
      />,
      host!,
    ),
  );
  await esperar();
}

async function pulsarGuardar(): Promise<string> {
  const b = [...host!.querySelectorAll('button')].find(
    (x) => x.textContent?.trim() === es['externalSignatures.save'],
  );
  if (!b) throw new Error('sin botón de guardar');
  await act(async () => b.click());
  await esperar();
  return host!.querySelector('[role="alert"]')?.textContent ?? '';
}

async function guardar(): Promise<string> {
  await montar();
  return pulsarGuardar();
}

/** Escribe en la lista de organizaciones de confianza. */
async function escribir(texto: string): Promise<void> {
  const area = host!.querySelector('textarea')!;
  area.value = texto;
  await act(async () => {
    area.dispatchEvent(new Event('input', { bubbles: true }));
  });
}

// VISTO EN ROJO (2026-12-14): con la comparación invertida, el nombre que no es de
// organización salía como «No se pudo guardar» y sin decir cuál.
test('un nombre que no es de organización se dice con su nombre', async () => {
  bff(
    () =>
      new Response(JSON.stringify({ error: CODIGO, details: { org: 'gmail.com' } }), {
        status: 400,
      }),
  );
  expect(await guardar()).toBe(es['externalSignatures.badOrg'].replace('{org}', 'gmail.com'));
});

// VISTO EN ROJO (2026-12-14): tomando cualquier rechazo por un nombre que no es de
// organización, el 401 sin sesión decía ««» no es un nombre de organización».
test('el 401 sin sesión no se confunde con un nombre que no es de organización', async () => {
  bff(() => respuestaSinSesion());
  const aviso = await guardar();
  expect(aviso).not.toContain(es['externalSignatures.badOrg'].replace('{org}', ''));
  expect(aviso).toContain(comun['session.endedKeepWork']);
});

// VISTO EN ROJO (2026-12-14): con el código anterior, la sesión caída al guardar decía
// «No se pudo guardar» y no ofrecía ninguna forma de volver a entrar sin perder la lista.
test('con la sesión caída al guardar, se entra en otra pestaña y la lista escrita se queda', async () => {
  let sesion = false;
  bff(() =>
    sesion
      ? new Response(JSON.stringify({ trusted: ['acme.eu', 'beta.eu'] }), { status: 200 })
      : respuestaSinSesion(),
  );
  const ir = spyOn(window.location, 'assign').mockImplementation(() => undefined);
  try {
    await montar();
    await escribir('acme.eu\nbeta.eu');
    const aviso = await pulsarGuardar();
    expect(aviso).toContain(comun['session.endedKeepWork']);
    expect(aviso).not.toContain(es['externalSignatures.saveFailed']);
    const enlace = host!.querySelector('a[target="_blank"]');
    expect(enlace?.textContent?.trim()).toBe(comun['session.signInNewTab']);
    expect(enlace?.getAttribute('href')).toContain('/auth/login?returnTo=');
    // Nadie navega esta pestaña: lo escrito sigue en su sitio.
    expect(ir).not.toHaveBeenCalled();
    expect(host!.querySelector('textarea')!.value).toBe('acme.eu\nbeta.eu');

    // Con la sesión de vuelta (entró en la otra pestaña), guardar otra vez basta.
    sesion = true;
    await pulsarGuardar();
    expect(host!.querySelector('a[target="_blank"]')).toBeNull();
    expect(host!.textContent).not.toContain(comun['session.endedKeepWork']);
  } finally {
    ir.mockRestore();
  }
});

// VISTO EN ROJO (2026-12-14): con el código anterior, la sesión caída al cargar decía
// «No se pudo cargar» y no ofrecía volver a entrar.
test('con la sesión caída al cargar, se vuelve a entrar en esta misma pestaña', async () => {
  bff(
    () => new Response('{}', { status: 200 }),
    () => respuestaSinSesion(),
  );
  await montar();
  expect(host!.textContent).toContain(comun['session.ended']);
  const boton = [...host!.querySelectorAll('button')].find(
    (x) => x.textContent?.trim() === comun['session.signInAgain'],
  );
  expect(boton).toBeDefined();
});

// VISTO EN ROJO (2026-12-14): sin comparar la sesión de vuelta con la de la página, la
// lista escrita para `acme` se mandaba con la organización `beta` activa y el POST, que
// sustituye la lista ENTERA de la organización de la sesión, pisaba la de `beta`.
test('si la sesión vuelve con otra organización, la lista no se guarda y se dice por qué', async () => {
  const posts = bff(() => respuestaSinSesion());
  await montar();
  await escribir('acme.eu\nsocia.eu');
  await pulsarGuardar();
  expect(posts).toHaveLength(1);
  expect(host!.textContent).toContain(comun['session.endedKeepWork']);

  // En la otra pestaña se ha entrado y la organización activa es otra.
  sesionActual = { id: 'ana', tenant: 'beta' };
  const aviso = await pulsarGuardar();
  expect(posts).toHaveLength(1);
  expect(aviso).toContain(comun['session.otherAccount']);
  expect(host!.textContent).not.toContain(es['externalSignatures.saved']);
  expect(host!.querySelector('textarea')!.value).toBe('acme.eu\nsocia.eu');
});
