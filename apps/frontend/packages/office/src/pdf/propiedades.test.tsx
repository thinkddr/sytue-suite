/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * CAMBIAR LAS PROPIEDADES DE UN DOCUMENTO CERTIFICADO SE PREGUNTA, Y LO QUE NO SE PUDO
 * CAMBIAR SE DICE.
 *
 * El motor avisaba de que el documento lleva sus propiedades también en un XMP que se
 * quedaba como estaba, el servicio lo pasaba y la pantalla se lo callaba.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, beforeEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { docsT } from '../i18n';
import { PdfApp } from './PdfApp';

if (typeof document === 'undefined') GlobalRegistrator.register();

const t = docsT('es');
const doc = {
  paginas: [{ numero: 1, ancho: 595, alto: 842, rotacion: 0, caja: [0, 0, 595, 842] }],
  total: 1,
  permisos: { Imprimir: true, Modificar: true, Copiar: true, Anotar: true, Ensamblar: true },
  huella: { Titulo: 'Viejo' },
};

let aplicadas: Record<string, unknown>[] = [];
let montado: HTMLElement | null = null;
const fetchOriginal = globalThis.fetch;

const json = (cuerpo: unknown, status = 200): Response =>
  new Response(JSON.stringify(cuerpo), {
    status,
    headers: { 'content-type': 'application/json' },
  });

beforeEach(() => {
  aplicadas = [];
  globalThis.fetch = (async (url: string, init?: RequestInit) => {
    if (String(url).includes('pdf-firmas')) return json({ received: [], sent: [] });
    const c = JSON.parse(String(init?.body ?? '{}')) as Record<string, unknown>;
    if (c.op === 'contenido') return json(doc);
    if (c.op === 'render') return json({ paginas: { 1: '<svg data-n="1"></svg>' }, total: 1 });
    if (c.op !== 'metadatos') return json({});
    aplicadas.push(c);
    return c.campos
      ? json({ path: '/contrato.pdf', copia: false, metadatosXmp: true })
      : json({ error: 'pdf_invalidates_signatures', message: 'x' }, 409);
  }) as typeof fetch;
});

afterEach(() => {
  globalThis.fetch = fetchOriginal;
  if (montado) render(null, montado);
  montado = null;
  document.body.innerHTML = '';
});

/** Lo que devuelva `busca` en cuanto lo haya. */
async function espera<T>(que: string, busca: () => T | null | undefined): Promise<T> {
  for (let i = 0; i < 200; i++) {
    const hay = busca();
    if (hay) return hay;
    await new Promise((r) => setTimeout(r, 5));
  }
  throw new Error(`no aparece ${que}`);
}

const boton = (texto: string): HTMLButtonElement | undefined =>
  [...document.querySelectorAll('button')].find((b) => b.textContent?.trim() === texto);

test('se pregunta por la certificación y se dice que otro lector puede enseñar lo de antes', async () => {
  montado = document.createElement('div');
  document.body.appendChild(montado);
  render(<PdfApp path="/contrato.pdf" locale="es" autor="Ana" />, montado);
  await espera('la página', () => document.querySelector('[data-pagina="1"] svg[data-n]'));
  const pestana = [...document.querySelectorAll<HTMLElement>('[role="tab"]')].find(
    (p) => p.textContent?.trim() === t('pdf.menu.sign'),
  );
  pestana!.click();
  (await espera('Proteger', () => boton(t('pdf.menu.protect')))).click();
  const titulo = await espera('el título', () =>
    document.querySelector<HTMLInputElement>('input[name="titulo"]'),
  );
  expect(titulo.value).toBe('Viejo');
  titulo.value = 'Nuevo';
  titulo.form!.dispatchEvent(new Event('submit', { bubbles: true, cancelable: true }));

  (await espera('la pregunta', () => boton(t('pdf.signatures.invalidate.apply')))).click();
  await espera('el aviso', () =>
    document.body.textContent?.includes(t('pdf.saved.propertiesOld')) ? true : null,
  );
  expect(aplicadas.map((c) => c.campos)).toEqual([undefined, { invalidar_firmas: '1' }]);
  expect((aplicadas[1]!.datos as Record<string, string>).titulo).toBe('Nuevo');
});
