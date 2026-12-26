/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Montar un panel en happy-dom con el BFF simulado, y tocarlo como lo tocaría una persona.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { render, type ComponentChildren } from 'preact';
import { I18nProvider } from '@sytue/i18n/preact';

// Idempotente: otro fichero de test puede haber registrado ya happy-dom.
if (typeof document === 'undefined') GlobalRegistrator.register();
// Lo que Vite sustituye al construir la app; sin ello ningún enlace interno se compone.
process.env.BASE_URL ??= '/';

export interface Llamada {
  ruta: string;
  cuerpo: Record<string, unknown> | FormData | null;
}

const fetchReal = globalThis.fetch;

// Y no `Response.json`: happy-dom sustituye `Response` y no lo trae.
const json = (cuerpo: unknown, status = 200) =>
  new Response(JSON.stringify(cuerpo), {
    status,
    headers: { 'content-type': 'application/json' },
  });

/** BFF falso: apunta cada llamada y contesta lo que diga `responde` (un cuerpo o una Response). */
export function bffFalso(responde: (l: Llamada) => unknown): Llamada[] {
  const llamadas: Llamada[] = [];
  globalThis.fetch = (async (input: RequestInfo | URL, init?: RequestInit) => {
    const cuerpo = init?.body;
    const l: Llamada = {
      ruta: String(input),
      cuerpo: cuerpo instanceof FormData ? cuerpo : cuerpo ? JSON.parse(String(cuerpo)) : null,
    };
    llamadas.push(l);
    const r = await responde(l);
    return r instanceof Response ? r : json(r);
  }) as typeof fetch;
  return llamadas;
}

/** Un «no» del control-plane, como lo devuelve el BFF. */
export const no = (status: number, error = 'forbidden') => json({ error }, status);

let host: HTMLElement | undefined;

export function montar(nodo: ComponentChildren): HTMLElement {
  host = document.createElement('div');
  document.body.appendChild(host);
  render(<I18nProvider locale="en">{nodo}</I18nProvider>, host);
  return host;
}

/**
 * Para `afterEach`: quita el panel y devuelve el `fetch` de verdad. Preact limpia los efectos
 * un momento después de desmontar; sin esperarlo, el sondeo de una prueba consulta en la
 * siguiente.
 */
export async function desmontar(): Promise<void> {
  if (host) render(null, host);
  host?.remove();
  host = undefined;
  await new Promise((r) => setTimeout(r, 50));
  globalThis.fetch = fetchReal;
}

/** Todo lo que se lee en la página: los modales y los avisos cuelgan fuera del panel. */
export const texto = (): string => document.body.textContent ?? '';

export async function hasta(check: () => boolean, ms = 3000): Promise<void> {
  const limite = Date.now() + ms;
  while (!check()) {
    if (Date.now() > limite) throw new Error(`no llegó a pasar. Se lee: ${texto().slice(-900)}`);
    await new Promise((r) => setTimeout(r, 15));
  }
}

/** Un botón por lo que se lee o por su nombre accesible. */
export function boton(nombre: string): HTMLButtonElement {
  const b = [...document.body.querySelectorAll('button')].find(
    (x) => x.getAttribute('aria-label') === nombre || x.textContent?.trim() === nombre,
  );
  if (!b) throw new Error(`no hay botón «${nombre}»`);
  return b;
}

export function campo<E extends HTMLElement = HTMLInputElement>(selector: string): E {
  const e = document.body.querySelector<E>(selector);
  if (!e) throw new Error(`no hay «${selector}»`);
  return e;
}

/** Escribe en un campo o elige en un desplegable, y espera a que se repinte. */
export async function poner(selector: string, valor: string): Promise<void> {
  const e = campo<HTMLInputElement>(selector);
  e.value = valor;
  e.dispatchEvent(new Event(e.tagName === 'SELECT' ? 'change' : 'input', { bubbles: true }));
  await new Promise((r) => setTimeout(r, 0));
}

/** Envía el formulario en el que está un campo. */
export function enviar(selector: string): void {
  const f = campo(selector).closest('form');
  if (!f) throw new Error(`«${selector}» no está en un formulario`);
  f.dispatchEvent(new Event('submit', { bubbles: true, cancelable: true }));
}
