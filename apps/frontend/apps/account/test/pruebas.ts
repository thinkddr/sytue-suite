/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El banco de las pruebas de tarjetas de Mi cuenta: el DOM simulado, un servidor que
 * contesta por `"MÉTODO /ruta"` y las cuatro cosas que hace una persona (montar, esperar,
 * pulsar, escribir). Solo lo importan los `.test.tsx`.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterAll, afterEach, beforeEach, expect } from 'bun:test';
import { render, type ComponentChild } from 'preact';
import { act } from 'preact/test-utils';
import { olvidarLecturas } from '../src/lib/primeraLectura.js';

export interface Respuesta {
  estado: number;
  cuerpo?: unknown;
  cabeceras?: Record<string, string>;
}
type Contesta = Respuesta | ((init: RequestInit | undefined) => Respuesta | 'sin red');

export interface Banco {
  /** Lo que contesta el servidor; lo que no esté, 404. */
  respuestas: Record<string, Contesta>;
  /** Lo que se ha pedido, en orden. */
  pedidas: { clave: string; cuerpo: string }[];
  /** Los ficheros descargados: nombre, tipo y contenido. */
  descargas: { nombre: string; tipo: string; blob: Blob }[];
  /** Lo copiado al portapapeles. */
  copiado: string[];
}

export function banco(): Banco {
  const b: Banco = { respuestas: {}, pedidas: [], descargas: [], copiado: [] };
  const registrado = typeof document === 'undefined';
  if (registrado) GlobalRegistrator.register({ url: 'https://id.sytue.test/account/' });
  const fetchOriginal = globalThis.fetch;
  const { createObjectURL, revokeObjectURL } = URL;
  const clicEnlace = HTMLAnchorElement.prototype.click;

  beforeEach(() => {
    b.respuestas = {};
    b.pedidas = [];
    b.descargas = [];
    b.copiado = [];
    globalThis.fetch = (async (input: RequestInfo | URL, init?: RequestInit) => {
      const clave = `${init?.method ?? 'GET'} ${String(input)}`;
      b.pedidas.push({ clave, cuerpo: String(init?.body ?? '') });
      const contesta = b.respuestas[clave] ?? { estado: 404, cuerpo: { error: 'not_found' } };
      const r = typeof contesta === 'function' ? contesta(init) : contesta;
      if (r === 'sin red') throw new TypeError('sin red');
      return new Response(r.estado === 204 ? null : JSON.stringify(r.cuerpo ?? {}), {
        status: r.estado,
        headers: { 'content-type': 'application/json', ...r.cabeceras },
      });
    }) as unknown as typeof fetch;
    let blob = new Blob();
    URL.createObjectURL = (x: Blob | MediaSource) => {
      blob = x as Blob;
      return 'blob:prueba';
    };
    URL.revokeObjectURL = () => {};
    HTMLAnchorElement.prototype.click = function (this: HTMLAnchorElement) {
      if (this.download) b.descargas.push({ nombre: this.download, tipo: blob.type, blob });
      else clicEnlace.call(this);
    };
    Object.defineProperty(navigator, 'clipboard', {
      configurable: true,
      value: { writeText: async (x: string) => void b.copiado.push(x) },
    });
  });

  afterEach(() => {
    void act(() => render(null, document.body));
    document.body.innerHTML = '';
    globalThis.fetch = fetchOriginal;
    URL.createObjectURL = createObjectURL;
    URL.revokeObjectURL = revokeObjectURL;
    HTMLAnchorElement.prototype.click = clicEnlace;
    olvidarLecturas();
  });
  afterAll(async () => {
    if (registrado) await GlobalRegistrator.unregister();
  });
  return b;
}

export async function montar(arbol: ComponentChild): Promise<void> {
  await act(async () => {
    render(arbol, document.body);
  });
}

export async function esperar(cond: () => boolean): Promise<void> {
  for (let i = 0; i < 60 && !cond(); i++) {
    await act(async () => {
      await new Promise((r) => setTimeout(r, 5));
    });
  }
  expect(cond()).toBe(true);
}

export const texto = (raiz: ParentNode = document.body): string =>
  (raiz as Element).textContent ?? '';

/** Por su nombre accesible: el `aria-label` o lo que pone. */
export const boton = (nombre: string, raiz: ParentNode = document): HTMLElement | undefined =>
  [...raiz.querySelectorAll<HTMLElement>('button, a[href]')].find(
    (b) => (b.getAttribute('aria-label') ?? b.textContent?.trim()) === nombre,
  );

export async function pulsar(nombre: string, raiz: ParentNode = document): Promise<void> {
  const b = boton(nombre, raiz);
  expect(b, nombre).toBeDefined();
  await act(async () => {
    b!.focus();
    b!.click();
  });
}

/** El diálogo de más arriba. */
export const dialogo = (): HTMLElement | undefined =>
  [...document.querySelectorAll<HTMLElement>('[role="dialog"], [role="alertdialog"]')].at(-1);

export async function escribir(id: string, valor: string): Promise<void> {
  const campo = document.getElementById(id) as HTMLInputElement;
  expect(campo, id).not.toBeNull();
  await act(async () => {
    campo.value = valor;
    campo.dispatchEvent(new Event('input', { bubbles: true }));
  });
}

export const hace = (dias: number): string =>
  new Date(Date.now() - dias * 86_400_000).toISOString();
