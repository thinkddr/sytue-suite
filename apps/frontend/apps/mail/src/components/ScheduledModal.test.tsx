/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * «Programados» con el correo en la bóveda: debajo de la lista, «No saldrán», con
 * lo que estaba en la cola y no sale (lo que Matrix o una bóveda vaciada dejó
 * programado y se canceló al pasar, lo que se está cancelando…), cada uno con su
 * porqué. Solo se ofrece quitar lo que el núcleo deja quitar, y si quitarlo falla,
 * se queda y se dice. Leer esa lista es aparte: si falla, el diálogo sigue.
 *
 * Y «Del servidor, sin enviar»: lo que se quedó en la cola del servidor al traspasar.
 * Solo lo que se puede enviar tiene «Enviar», con una confirmación que dice cuándo
 * saldrá; todo se puede quitar de la lista sin enviarlo, y lo ya pedido no se enseña.
 * Ejecutar: `bun test`.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import type { RetainedSend, ScheduledItem, SkippedSend } from '../client/mailApi.js';

if (typeof document === 'undefined') GlobalRegistrator.register();

const { ToastProvider } = await import('@sytue/ui');
const { ScheduledModal } = await import('./ScheduledModal.js');
const { PrivateMailApiContext } = await import('../client/privateMailApi.js');
const { MailHttpError, RETAINED_ALREADY } = await import('../client/mailApi.js');
const { fullDate } = await import('./utils.js');
type PrivateMailApi = NonNullable<Parameters<typeof PrivateMailApiContext.Provider>[0]['value']>;

const hosts: HTMLElement[] = [];
afterEach(() => {
  for (const h of hosts.splice(0)) {
    render(null, h);
    h.remove();
  }
  document.body.innerHTML = '';
});

const programado: ScheduledItem = {
  id: 'p1',
  from: 'yo@ejemplo.eu',
  recipients: ['ana@ejemplo.eu'],
  subject: 'Sale mañana',
  releaseAt: '2026-12-08T09:00:00Z',
  createdAt: '2026-12-07T09:00:00Z',
};

function saltado(id: string, motivo: SkippedSend['motivo'], descartable: boolean): SkippedSend {
  return { ...programado, id, subject: `Asunto ${id}`, motivo, descartable };
}

async function asentar(): Promise<void> {
  for (let i = 0; i < 6; i++)
    await act(async () => {
      await new Promise((r) => setTimeout(r, 0));
    });
}

async function abrir(api: Partial<PrivateMailApi>): Promise<HTMLElement> {
  const h = document.createElement('div');
  document.body.appendChild(h);
  hosts.push(h);
  const completa = {
    listScheduled: async () => ({ scheduled: [programado], nextCursor: '' }),
    cancelScheduled: async () => ({ canceled: true }),
    rescheduleScheduled: async (id: string, when: string) => ({ id, releaseAt: when }),
    listSkippedSends: async () => [],
    discardSkippedSend: async () => undefined,
    listRetainedOutbound: async () => [],
    sendRetained: async () => ({ releaseAt: '' }),
    discardRetained: async () => undefined,
    ...api,
  } as unknown as PrivateMailApi;
  await act(async () =>
    render(
      <ToastProvider>
        <PrivateMailApiContext.Provider value={completa}>
          <ScheduledModal locale="es" open onClose={() => undefined} />
        </PrivateMailApiContext.Provider>
      </ToastProvider>,
      h,
    ),
  );
  await asentar();
  return h;
}

function fila(id: string): HTMLElement | null {
  const asunto = [...document.querySelectorAll('[data-saltado]')].find((li) =>
    li.textContent?.includes(`Asunto ${id}`),
  );
  return (asunto as HTMLElement | undefined) ?? null;
}

function quitar(id: string): HTMLButtonElement | undefined {
  return [...(fila(id)?.querySelectorAll('button') ?? [])].find(
    (b) => b.textContent === 'Quitar de la lista',
  );
}

// VISTO EN ROJO (2026-12-07): con la sección sin pintar, «Expected to contain: "No
// saldrán"»; ofreciendo «Quitar» a todos, «expect(received).toBeUndefined() Received:
// HTMLButtonElement» en el que no se puede quitar; y con un solo texto para todos los
// motivos, «Expected to contain: "Puede que haya salido. Compruébalo en lo enviado…"».
// Con el texto de «cancelando» que prometía que no saldría antes de saberlo, «Expected
// to contain: "Se está cancelando: desde aquí no sale…"».
test('cada envío que no saldrá dice su porqué, y solo se ofrece quitar lo que se puede', async () => {
  await abrir({
    listSkippedSends: async () => [
      saltado('a', 'traspaso', true),
      saltado('b', 'dudoso', true),
      saltado('c', 'cancelando', true),
      saltado('d', '', false),
    ],
  });
  expect(document.body.textContent).toContain('No saldrán');
  expect(fila('a')?.textContent).toContain(
    'No salió: se canceló al pasar tu correo a la bóveda o al vaciarla. Si aún hace falta, escríbelo de nuevo.',
  );
  expect(fila('b')?.textContent).toContain(
    'Puede que haya salido. Compruébalo en lo enviado antes de escribirlo de nuevo.',
  );
  expect(fila('c')?.textContent).toContain(
    'Se está cancelando: desde aquí no sale, y queda cancelado en cuanto responda el servidor de envío.',
  );
  expect(fila('d')?.textContent).toContain('No sale desde aquí.');
  expect(fila('a')?.textContent).toContain('Para: ana@ejemplo.eu');
  for (const id of ['a', 'b', 'c']) expect(quitar(id)).toBeDefined();
  expect(quitar('d')).toBeUndefined();
  // Lo programado sigue arriba, como siempre.
  expect(document.body.textContent).toContain('Sale mañana');
});

// VISTO EN ROJO (2026-12-07): quitándolo de la lista antes de que conteste el núcleo
// y sin volver a leerla, «expect(received).not.toBeNull() Received: null» al fallar; y
// sin el aviso, «Expected to contain: "No se pudo quitar de la lista. Vuelve a
// intentarlo más tarde."».
test('si quitarlo falla, se queda y se dice; si no, se va', async () => {
  let lista = [saltado('a', 'cancelando', true), saltado('b', 'traspaso', true)];
  await abrir({
    listSkippedSends: async () => lista,
    discardSkippedSend: async (id: string) => {
      if (id === 'a') throw new Error('el servidor de envío no contesta');
      lista = lista.filter((s) => s.id !== id);
    },
  });
  await act(async () => quitar('a')?.click());
  await asentar();
  expect(fila('a')).not.toBeNull();
  expect(document.body.textContent).toContain(
    'No se pudo quitar de la lista. Vuelve a intentarlo más tarde.',
  );
  await act(async () => quitar('b')?.click());
  await asentar();
  expect(fila('b')).toBeNull();
  expect(fila('a')).not.toBeNull();
});

// VISTO EN ROJO (2026-12-07), dando por fallido el diálogo si falla «No saldrán»:
// «Expected to contain: "Sale mañana"», y salía «No se pudieron cargar los envíos
// programados.».
test('sin nada que no saldrá, o sin poder leerlo, «Programados» abre igual', async () => {
  await abrir({ listSkippedSends: async () => [] });
  expect(document.body.textContent).toContain('Sale mañana');
  expect(document.body.textContent).not.toContain('No saldrán');
  render(null, hosts[0]!);
  document.body.innerHTML = '';

  await abrir({
    listSkippedSends: async () => {
      throw new Error('el núcleo no contesta');
    },
  });
  expect(document.body.textContent).toContain('Sale mañana');
  expect(document.body.textContent).not.toContain('No saldrán');
  expect(document.body.textContent).not.toContain('No se pudieron cargar');
});

function retenido(id: string, cambios: Partial<RetainedSend> = {}): RetainedSend {
  return {
    id,
    from: 'yo@ejemplo.eu',
    recipients: ['ana@ejemplo.eu'],
    subject: `Retenido ${id}`,
    state: 'queued',
    releaseAt: '2099-01-01T09:00:00Z',
    eligible: true,
    prepared: false,
    unconfirmed: false,
    ...cambios,
  };
}

function filaRetenida(id: string): HTMLElement | null {
  const li = [...document.querySelectorAll('[data-retenido]')].find((l) =>
    l.textContent?.includes(`Retenido ${id}`),
  );
  return (li as HTMLElement | undefined) ?? null;
}

function enviar(id: string): HTMLButtonElement | undefined {
  return [...(filaRetenida(id)?.querySelectorAll('button') ?? [])].find(
    (b) => b.textContent === 'Enviar',
  );
}

function quitarRetenido(id: string): HTMLButtonElement | undefined {
  return [...(filaRetenida(id)?.querySelectorAll('button') ?? [])].find(
    (b) => b.textContent === 'Quitar de la lista',
  );
}

/** El botón que confirma en el diálogo de confirmación (el último «Enviar» del documento). */
function confirmar(): HTMLButtonElement | undefined {
  return [...document.querySelectorAll('[role="dialog"] button')]
    .filter((b) => b.textContent === 'Enviar')
    .find((b) => !b.closest('[data-retenido]')) as HTMLButtonElement | undefined;
}

// Lo que el servidor ya había terminado (enviado, rebotado o cancelado) no llega: el
// núcleo no lo lista. Lo que llega es lo que estaba en la cola sin terminar.
//
// VISTO EN ROJO (2026-12-07): sin la sección, «Expected to contain: "Del servidor, sin
// enviar"»; ofreciendo «Enviar» a todos, «expect(received).toBeUndefined() Received:
// HTMLButtonElement» en el que se estaba enviando; y enseñando lo preparado,
// «expect(received).toBeNull() Received: HTMLLIElement». Sin «Quitar» en lo retenido,
// «expect(received).toBeDefined() Received: undefined»; y con el texto de antes, que
// decía de todo que no había salido, «Expected to contain: "Estaban en la cola del
// servidor…"».
test('«Del servidor, sin enviar»: solo lo que se puede enviar tiene «Enviar», y todo se puede quitar', async () => {
  await abrir({
    listRetainedOutbound: async () => [
      retenido('a'),
      retenido('b', { eligible: false, state: 'sending' }),
      retenido('d', { prepared: true }),
    ],
  });
  expect(document.body.textContent).toContain('Del servidor, sin enviar');
  expect(document.body.textContent).toContain(
    'Estaban en la cola del servidor cuando tu correo pasó a la bóveda, y no salen solos.',
  );
  expect(enviar('a')).toBeDefined();
  expect(filaRetenida('a')?.textContent).toContain('Para: ana@ejemplo.eu');
  expect(enviar('b')).toBeUndefined();
  expect(filaRetenida('b')?.textContent).toContain(
    'Puede que haya salido. Compruébalo en lo enviado antes de escribirlo de nuevo.',
  );
  for (const id of ['a', 'b']) expect(quitarRetenido(id)).toBeDefined();
  expect(filaRetenida('d')).toBeNull();
});

// Lo que no se quiere enviar se quita sin enviarlo. Antes no había forma: el aviso al
// cargar solo dejaba de salir enviando un correo que no se quería.
//
// VISTO EN ROJO (2026-12-07): quitándolo antes de que conteste el núcleo,
// «expect(received).not.toBeNull() Received: null» al fallar; y sin el aviso,
// «Expected to contain: "No se pudo quitar de la lista. Vuelve a intentarlo más tarde."».
test('quitar uno retenido lo quita sin enviarlo; si falla, se queda y se dice', async () => {
  const quitados: string[] = [];
  const enviados: string[] = [];
  await abrir({
    listRetainedOutbound: async () => [
      retenido('a'),
      retenido('b', { eligible: false, state: 'deferred' }),
    ],
    sendRetained: async (id: string) => {
      enviados.push(id);
      return { releaseAt: '' };
    },
    discardRetained: async (id: string) => {
      quitados.push(id);
      if (id === 'b') throw new Error('el núcleo no contesta');
    },
  });
  await act(async () => quitarRetenido('a')?.click());
  await asentar();
  expect(quitados).toEqual(['a']);
  expect(enviados).toEqual([]);
  expect(filaRetenida('a')).toBeNull();
  await act(async () => quitarRetenido('b')?.click());
  await asentar();
  expect(filaRetenida('b')).not.toBeNull();
  expect(document.body.textContent).toContain(
    'No se pudo quitar de la lista. Vuelve a intentarlo más tarde.',
  );
});

// VISTO EN ROJO (2026-12-07): enviando sin confirmar, «expect(received).toEqual(expected)»
// con lo enviado antes de confirmar; con un solo texto de confirmación, «Expected to contain: "Saldrá
// ahora."» en el que ya pasó su hora; y dando por fallido el que otro dispositivo ya
// pidió, «Expected to contain: "Ya está programado o ya salió."». Con ese texto, que
// también decía «ya salió» de lo que se canceló, «Expected to contain: "Ya se pidió
// enviarlo…"»; y sin volver a pedir la lista, «Expected: 3, Received: 2» en las lecturas.
test('«Enviar» pide confirmación con su hora, y lo ya pedido se dice y se quita', async () => {
  const enviados: string[] = [];
  let lecturas = 0;
  let lista = [retenido('a', { releaseAt: '2020-01-01T09:00:00Z' }), retenido('b'), retenido('c')];
  await abrir({
    listRetainedOutbound: async () => {
      lecturas++;
      return lista;
    },
    sendRetained: async (id: string) => {
      enviados.push(id);
      if (id === 'b') {
        // El núcleo ya lo sabe por el servidor de envío: deja de devolverlo como por pedir.
        lista = lista.map((r) => (r.id === 'b' ? { ...r, prepared: true } : r));
        throw new MailHttpError(409, RETAINED_ALREADY);
      }
      if (id === 'c') throw new Error('crypto_rejected');
      lista = lista.filter((r) => r.id !== id);
      return { releaseAt: '2020-01-01T09:00:00Z' };
    },
  });

  await act(async () => enviar('a')?.click());
  await asentar();
  expect(enviados).toEqual([]);
  expect(document.body.textContent).toContain('Saldrá ahora.');
  await act(async () => confirmar()?.click());
  await asentar();
  expect(enviados).toEqual(['a']);
  expect(document.body.textContent).toContain('Listo: saldrá a su hora.');
  expect(filaRetenida('a')).toBeNull();

  await act(async () => enviar('b')?.click());
  await asentar();
  expect(document.body.textContent).toContain(
    `Saldrá el ${fullDate('es', '2099-01-01T09:00:00Z')}.`,
  );
  const antes = lecturas;
  await act(async () => confirmar()?.click());
  await asentar();
  expect(document.body.textContent).toContain(
    'Ya se pidió enviarlo, desde aquí o desde otro dispositivo, y no se puede pedir otra vez.',
  );
  expect(lecturas).toBe(antes + 1);
  expect(filaRetenida('b')).toBeNull();

  await act(async () => enviar('c')?.click());
  await asentar();
  await act(async () => confirmar()?.click());
  await asentar();
  expect(document.body.textContent).toContain('No se pudo enviar. Vuelve a intentarlo más tarde.');
  expect(filaRetenida('c')).not.toBeNull();
});

// VISTO EN ROJO (2026-12-07), dando por fallido el diálogo si falla lo retenido:
// «Expected to contain: "Sale mañana"», y salía «No se pudieron cargar los envíos
// programados.».
test('sin poder leer lo retenido, «Programados» abre igual', async () => {
  await abrir({
    listRetainedOutbound: async () => {
      throw new Error('el núcleo no contesta');
    },
  });
  expect(document.body.textContent).toContain('Sale mañana');
  expect(document.body.textContent).not.toContain('Del servidor, sin enviar');
  expect(document.body.textContent).not.toContain('No se pudieron cargar');
});
