/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * «Crear una regla para este remitente»: el modal se abre con el asistente en su
 * primer paso y el remitente ya escrito. La carga de la lista ponía el paso a null
 * DESPUÉS del efecto que lo abría, así que se veía la lista y el remitente se perdía
 * al pulsar «Crear regla». Y con la bóveda: cambiar una regla y pasarla por lo que ya hay.
 * Ejecutar: `bun test`.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import type { Mailbox } from '../client/mailApi.js';

if (typeof document === 'undefined') GlobalRegistrator.register();

/** Las reglas que devuelve el servidor simulado (cada prueba pone las suyas). */
let reglas: unknown[] = [];

globalThis.fetch = (async () =>
  new Response(JSON.stringify({ filters: reglas }), {
    status: 200,
    headers: { 'content-type': 'application/json' },
  })) as unknown as typeof fetch;

const { FiltersModal } = await import('./FiltersModal.js');
const { reglaDeBloqueo } = await import('../lib/bloqueoRemitente.js');
const { useT } = await import('../i18n/index.js');
const { CorreoEnBovedaContext, PrivateMailApiContext } =
  await import('../client/privateMailApi.js');
const { ToastProvider } = await import('@sytue/ui');
const { I18nProvider } = await import('@sytue/i18n/preact');
type PrivateMailApi = NonNullable<Parameters<typeof PrivateMailApiContext.Provider>[0]['value']>;
type Guardada = Parameters<PrivateMailApi['saveFilter']>[0];

async function montar(
  initial?: { matchFrom: string },
  mailboxes: Mailbox[] = [],
): Promise<HTMLElement> {
  const host = document.createElement('div');
  document.body.appendChild(host);
  await act(async () => {
    render(
      <FiltersModal locale="es" open mailboxes={mailboxes} onClose={() => {}} initial={initial} />,
      host,
    );
  });
  await act(async () => {
    await new Promise((r) => setTimeout(r, 0));
  });
  return host;
}

/** El campo con el remitente (Preact pone `value` como propiedad, no atributo). */
function remitente(): HTMLInputElement | undefined {
  return [...document.querySelectorAll('input')].find((i) => i.value === 'ana@example.org');
}

test('con remitente, se abre el asistente relleno', async () => {
  await montar({ matchFrom: 'ana@example.org' });
  expect(remitente()).toBeDefined();
  document.body.innerHTML = '';
});

test('sin remitente, se abre la lista', async () => {
  await montar();
  expect(remitente()).toBeUndefined();
  expect(document.body.textContent).toContain('Crear regla');
  document.body.innerHTML = '';
});

test('la regla de «Bloquear a …» se lee en «Reglas»: su nombre y «→ Spam»', async () => {
  const t = useT('es');
  const regla = reglaDeBloqueo(
    'ana@example.org',
    'junk',
    t('reader.block', { sender: 'ana@example.org' }),
  );
  reglas = [{ id: 'r1', priority: 0, markRead: false, markFlagged: false, ...regla }];
  const spam: Mailbox = { id: 'junk', name: 'Junk', role: 'junk', totalEmails: 0, unreadEmails: 0 };
  await montar(undefined, [spam]);
  const texto = document.body.textContent ?? '';
  expect(texto).toContain('Bloquear a ana@example.org');
  expect(texto).toContain('Spam');
  reglas = [];
  document.body.innerHTML = '';
});

const REGLA = {
  id: 'r1',
  name: 'Facturas',
  enabled: false,
  priority: 3,
  matchFrom: 'facturas@acme.eu',
  matchSubject: '',
  moveTo: 'ar',
  markRead: true,
  markFlagged: false,
  revision: 'rev-7',
};
const ARCHIVO: Mailbox = {
  id: 'ar',
  name: 'Archive',
  role: 'archive',
  totalEmails: 0,
  unreadEmails: 0,
};

/** La lista de reglas con la bóveda abierta, que es donde se aplican a lo que ya hay. */
async function montarConBoveda(api: Partial<PrivateMailApi>, onAplicada = (): void => {}) {
  const host = document.createElement('div');
  document.body.appendChild(host);
  await act(async () => {
    render(
      <I18nProvider locale="es">
        <ToastProvider>
          <CorreoEnBovedaContext.Provider value={true}>
            <PrivateMailApiContext.Provider value={api as PrivateMailApi}>
              <FiltersModal
                locale="es"
                open
                mailboxes={[ARCHIVO]}
                onClose={() => {}}
                onAplicada={onAplicada}
              />
            </PrivateMailApiContext.Provider>
          </CorreoEnBovedaContext.Provider>
        </ToastProvider>
      </I18nProvider>,
      host,
    );
  });
  for (let i = 0; i < 3; i++) await act(async () => {});
  return () => {
    render(null, host);
    document.body.innerHTML = '';
  };
}

/** Pulsa el último botón con ese texto: el del diálogo de encima. */
async function pulsar(texto: string): Promise<void> {
  const boton = [...document.querySelectorAll<HTMLButtonElement>('button')]
    .filter((b) => (b.getAttribute('aria-label') ?? b.textContent?.trim()) === texto)
    .at(-1);
  if (!boton) throw new Error(`no hay botón «${texto}»: ${document.body.textContent}`);
  await act(async () => boton.click());
  for (let i = 0; i < 3; i++) await act(async () => {});
}

test('editar una regla la cambia en su sitio: mismo id, orden, estado y revisión', async () => {
  const guardadas: Guardada[] = [];
  const cerrar = await montarConBoveda({
    listFilters: async () => ({ filters: [REGLA] }) as never,
    saveFilter: async (input: Guardada) => {
      guardadas.push(input);
      return {} as never;
    },
  });
  await pulsar('Editar la regla Facturas');
  const de = [...document.querySelectorAll('input')].find((i) => i.value === 'facturas@acme.eu');
  expect(de).toBeDefined();
  await act(async () => {
    de!.value = 'cobros@acme.eu';
    de!.dispatchEvent(new Event('input', { bubbles: true }));
  });
  await pulsar('Continuar');
  await pulsar('Continuar');
  await pulsar('Guardar cambios');
  expect(guardadas).toHaveLength(1);
  expect(guardadas[0]).toMatchObject({
    id: 'r1',
    name: 'Facturas',
    enabled: false,
    priority: 3,
    matchFrom: 'cobros@acme.eu',
    moveTo: 'ar',
    markRead: true,
    revision: 'rev-7',
  });
  cerrar();
});

test('«Aplicar a lo que ya tengo» pregunta antes, y dice lo que cambió y lo que respetó', async () => {
  const aplicadas: string[] = [];
  let releida = 0;
  const cerrar = await montarConBoveda(
    {
      listFilters: async () => ({ filters: [REGLA] }) as never,
      applyFilter: async (id: string) => {
        aplicadas.push(id);
        return { matched: 5, changed: 4, skipped: 1 };
      },
    },
    () => releida++,
  );
  await pulsar('Aplicar la regla Facturas a lo que ya tengo');
  expect(aplicadas).toEqual([]);
  expect(document.body.textContent).toContain('¿Aplicar la regla a lo que ya tienes?');
  await pulsar('Aplicar a lo que ya tengo');
  expect(aplicadas).toEqual(['r1']);
  expect(document.body.textContent).toContain('4 correos cambiados');
  expect(document.body.textContent).toContain('1 se queda como estaba');
  expect(releida).toBe(1);
  cerrar();
});

test('borrar una regla se pregunta en su fila', async () => {
  const borradas: string[] = [];
  const cerrar = await montarConBoveda({
    listFilters: async () => ({ filters: [REGLA] }) as never,
    deleteFilter: async (id: string) => {
      borradas.push(id);
      return { ok: true };
    },
  });
  const aspa = document.getElementById('regla-borrar-r1')?.getAttribute('aria-label') ?? '';
  await pulsar(aspa);
  expect(borradas).toEqual([]);
  expect(document.activeElement?.id).toBe('regla-no-r1');
  await pulsar('No');
  expect(borradas).toEqual([]);
  expect(document.activeElement?.id).toBe('regla-borrar-r1');
  await pulsar(aspa);
  await pulsar('Sí');
  expect(borradas).toEqual(['r1']);
  cerrar();
});

test('la regla nueva ofrece aplicarse a lo de antes, y sigue preguntando', async () => {
  const aplicadas: string[] = [];
  const cerrar = await montarConBoveda({
    listFilters: async () => ({ filters: [] }) as never,
    saveFilter: async () => ({ filter: { ...REGLA, id: 'nueva' } }) as never,
    applyFilter: async (id: string) => {
      aplicadas.push(id);
      return { matched: 1, changed: 1, skipped: 0 };
    },
  });
  await pulsar('Crear regla');
  const de = document.getElementById('flt-from') as HTMLInputElement;
  await act(async () => {
    de.value = 'facturas@acme.eu';
    de.dispatchEvent(new Event('input', { bubbles: true }));
  });
  await pulsar('Continuar');
  const leido = [...document.querySelectorAll<HTMLInputElement>('input[type="checkbox"]')][0]!;
  await act(async () => leido.click());
  await pulsar('Continuar');
  await pulsar('Crear regla');
  await pulsar('Aplicar a lo que ya tengo');
  expect(aplicadas).toEqual([]);
  expect(document.body.textContent).toContain('¿Aplicar la regla a lo que ya tienes?');
  await pulsar('Aplicar a lo que ya tengo');
  expect(aplicadas).toEqual(['nueva']);
  cerrar();
});
