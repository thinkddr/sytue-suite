/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * PEDIDO (2026-12-05, «Aplica 20 mejoras visuales y de funcionalidades en notepads,
 * calendar, drive y en mail»): «Expandir todo / Plegar todo» en el lector. En un hilo
 * largo solo se abre el último mensaje; leerlo entero era abrir los plegados uno a
 * uno, y volver a plegarlos, otros tantos clics. Ahora, arriba a la derecha del hilo,
 * un botón los despliega todos y, con todos abiertos, los pliega.
 *
 * Vigila: el botón solo con más de un mensaje; «Expandir todo» abre todas las
 * tarjetas (y pide sus cuerpos) y pasa a «Plegar todo»; «Plegar todo» las cierra;
 * plegar una a mano devuelve el rótulo a «Expandir todo»; y la orden de un hilo no
 * se aplica a las tarjetas del siguiente. Fyne: `TestExpandirTodoYPlegarTodo`.
 * Ejecutar: `bun test`.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import type { EmailSummary } from '@sytue/api-clients';

if (typeof document === 'undefined') GlobalRegistrator.register();
process.env.BASE_URL ??= '/mail/';

const { ThemeProvider } = await import('@sytue/ui');
const { MessageReader } = await import('./MessageReader.js');
const { groupByThread } = await import('./utils.js');
const { es } = await import('../i18n/messages/es.js');

const cuerposPedidos = new Set<string>();
globalThis.fetch = (async (input: RequestInfo | URL) => {
  const url = String(input);
  const id = new URL(url, 'https://mail.sytue.eu').searchParams.get('emailId') ?? '';
  if (url.includes('/api/body')) cuerposPedidos.add(id);
  const cuerpo = url.includes('/api/body') ? { text: `Cuerpo de ${id}`, html: '' } : {};
  return new Response(JSON.stringify(cuerpo), {
    status: 200,
    headers: { 'content-type': 'application/json' },
  });
}) as unknown as typeof fetch;

function correo(id: string, hilo: string, hora: string): EmailSummary {
  return {
    id,
    threadId: hilo,
    subject: 'Presupuesto',
    from: [{ name: 'Cobros', email: 'cobros@banco.eu' }],
    to: [{ email: 'yo@ejemplo.eu' }],
    cc: [],
    preview: `Extracto de ${id}`,
    receivedAt: `2026-11-05T${hora}:00Z`,
    keywords: { $seen: true },
    hasAttachment: false,
  };
}

const esperar = (): Promise<void> => new Promise((r) => setTimeout(r, 0));
const nada = (): void => {};

afterEach(() => {
  render(null, document.body);
  document.body.innerHTML = '';
  cuerposPedidos.clear();
});

async function mostrar(hilo: EmailSummary[]): Promise<void> {
  await act(async () => {
    render(
      <ThemeProvider>
        <MessageReader
          readOnly={false}
          locale="es"
          conversation={groupByThread(hilo)[0] ?? null}
          onReply={nada}
          onCompose={nada}
          onToggleFlag={nada}
          onMarkUnread={nada}
          onArchive={null}
          onTrash={null}
          onSpam={null}
          onNotSpam={null}
          onPurge={null}
          onMove={nada}
          moveTargets={[]}
          labels={[]}
          onToggleLabel={nada}
        />
      </ThemeProvider>,
      document.body,
    );
  });
  for (let i = 0; i < 4; i++) await act(esperar);
}

/** El `aria-expanded` de cada tarjeta del hilo, de la más antigua a la más reciente. */
const tarjetas = (): HTMLButtonElement[] =>
  [...document.querySelectorAll<HTMLButtonElement>('button[aria-expanded]')].filter((b) =>
    b.textContent?.includes('Cobros'),
  );
const abiertas = (): boolean[] => tarjetas().map((b) => b.getAttribute('aria-expanded') === 'true');

function boton(texto: string): HTMLButtonElement | undefined {
  return [...document.querySelectorAll<HTMLButtonElement>('button')].find(
    (b) => b.textContent?.trim() === texto,
  );
}

async function pulsar(b: HTMLElement | undefined): Promise<void> {
  expect(b).toBeDefined();
  await act(async () => b!.click());
  for (let i = 0; i < 4; i++) await act(esperar);
}

const hiloDeTres = (hilo = 'h1'): EmailSummary[] => [
  correo(`${hilo}-c`, hilo, '12:00'),
  correo(`${hilo}-b`, hilo, '11:00'),
  correo(`${hilo}-a`, hilo, '10:00'),
];

test('«Expandir todo» abre el hilo entero y «Plegar todo» lo cierra', async () => {
  await mostrar(hiloDeTres());
  expect(abiertas()).toEqual([false, false, true]);
  expect(boton(es['reader.collapseAll'])).toBeUndefined();

  await pulsar(boton(es['reader.expandAll']));
  expect(abiertas()).toEqual([true, true, true]);
  expect(cuerposPedidos.has('h1-a') && cuerposPedidos.has('h1-b')).toBe(true);
  expect(boton(es['reader.expandAll'])).toBeUndefined();

  await pulsar(boton(es['reader.collapseAll']));
  expect(abiertas()).toEqual([false, false, false]);
  expect(boton(es['reader.expandAll'])).toBeDefined();
});

test('plegar una a mano devuelve «Expandir todo», que vuelve a abrirla', async () => {
  await mostrar(hiloDeTres());
  await pulsar(boton(es['reader.expandAll']));
  await pulsar(tarjetas()[0]);
  expect(abiertas()).toEqual([false, true, true]);
  await pulsar(boton(es['reader.expandAll']));
  expect(abiertas()).toEqual([true, true, true]);
});

test('con un solo mensaje no hay botón, y la orden de un hilo no pasa al siguiente', async () => {
  await mostrar([correo('solo', 'h0', '09:00')]);
  expect(boton(es['reader.expandAll'])).toBeUndefined();

  await mostrar(hiloDeTres('h1'));
  await pulsar(boton(es['reader.expandAll']));
  await mostrar(hiloDeTres('h2'));
  expect(abiertas()).toEqual([false, false, true]);
  expect(boton(es['reader.expandAll'])).toBeDefined();
});
