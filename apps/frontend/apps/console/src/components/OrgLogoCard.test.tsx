/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El logotipo de la organización con la sesión caída: elegir una imagen o quitar el logo
 * contra un BFF que contesta el 401 de la suite (`respuestaSinSesion`, D25) manda a entrar
 * otra vez, en vez de culpar a la imagen y pedir un reintento que no puede salir bien. Y
 * el 403 de quien no administra sigue diciendo su frase. Ejecutar: `bun test`.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, expect, spyOn, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import { respuestaSinSesion } from '@sytue/auth/server';

if (typeof document === 'undefined') GlobalRegistrator.register();

const { default: OrgLogoCard } = await import('./OrgLogoCard.js');
const { es } = await import('../i18n/messages/es.js');

const original = globalThis.fetch;
let host: HTMLElement | null = null;

afterEach(() => {
  globalThis.fetch = original;
  if (host) render(null, host);
  host?.remove();
  host = null;
});

/** El BFF del logotipo: a todo, `respuesta()`. */
function bff(respuesta: () => Response): void {
  globalThis.fetch = (async () => respuesta()) as unknown as typeof fetch;
}

async function esperar(): Promise<void> {
  for (let i = 0; i < 5; i++) await act(async () => await new Promise((r) => setTimeout(r, 0)));
}

async function montar(logoHash: string): Promise<void> {
  host = document.createElement('div');
  document.body.appendChild(host);
  await act(async () => render(<OrgLogoCard locale="es" slug="acme" logoHash={logoHash} />, host!));
}

function boton(texto: string): HTMLButtonElement {
  const b = [...host!.querySelectorAll('button')].find((x) => x.textContent?.trim() === texto);
  if (!b) throw new Error(`sin botón «${texto}»`);
  return b as HTMLButtonElement;
}

/** Elige un PNG en el selector de ficheros, como lo haría la persona. */
async function elegirImagen(): Promise<void> {
  const input = host!.querySelector('input[type="file"]') as HTMLInputElement;
  const png = new File([new Uint8Array([137, 80, 78, 71])], 'logo.png', { type: 'image/png' });
  Object.defineProperty(input, 'files', { value: [png], configurable: true });
  await act(async () => {
    input.dispatchEvent(new Event('change', { bubbles: true }));
  });
  await esperar();
}

/** A dónde manda: la ruta del login, si manda. */
function destino(llamadas: unknown[][]): string | null {
  if (llamadas.length === 0) return null;
  return new URL(String(llamadas[0]![0]), 'https://admin.sytue.eu').pathname;
}

// VISTO EN ROJO (2026-12-14): sin mirar la sesión, el 401 salía como
// «No se pudo procesar la imagen. Inténtalo de nuevo.» y no mandaba a ningún sitio.
test('sin sesión, elegir una imagen manda a entrar; no culpa a la imagen', async () => {
  bff(() => respuestaSinSesion());
  const ir = spyOn(window.location, 'assign').mockImplementation(() => undefined);
  try {
    await montar('');
    await elegirImagen();
    expect(destino(ir.mock.calls)).toBe('/auth/login');
    expect(host!.textContent).not.toContain(es['logo.error.generic']);
  } finally {
    ir.mockRestore();
  }
});

// VISTO EN ROJO (2026-12-14): sin mirar la sesión, salía
// «No se pudo quitar el logotipo. Inténtalo de nuevo.» y no mandaba a ningún sitio.
test('sin sesión, quitar el logotipo manda a entrar; no pide reintentar', async () => {
  bff(() => respuestaSinSesion());
  const ir = spyOn(window.location, 'assign').mockImplementation(() => undefined);
  try {
    await montar('h1');
    await act(async () => boton(es['logo.reset']).click());
    await esperar();
    expect(destino(ir.mock.calls)).toBe('/auth/login');
    expect(host!.textContent).not.toContain(es['logo.error.delete']);
  } finally {
    ir.mockRestore();
  }
});

// VISTO EN ROJO (2026-12-14): mandando a entrar con cualquier rechazo (`status >= 400`),
// a quien no administra se le llevaba al login en vez de decirle que no tiene permiso.
test('sin permiso, el 403 dice su frase y no manda a entrar', async () => {
  const frase = 'No tienes permiso para cambiar el logotipo.';
  bff(() => new Response(JSON.stringify({ message: frase }), { status: 403 }));
  const ir = spyOn(window.location, 'assign').mockImplementation(() => undefined);
  try {
    await montar('');
    await elegirImagen();
    expect(ir).not.toHaveBeenCalled();
    expect(host!.textContent).toContain(frase);
  } finally {
    ir.mockRestore();
  }
});
