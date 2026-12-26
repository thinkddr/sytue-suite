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
const { ScheduledModal, porRevisar } = await import('./ScheduledModal.js');
const { PrivateMailApiContext } = await import('../client/privateMailApi.js');
const {
  MailHttpError,
  RETAINED_ALREADY,
  RETAINED_PENDING,
  RETAINED_REMOVED,
  RETAINED_REMOVED_DRAFT,
} = await import('../client/mailApi.js');
const { fullDate } = await import('./utils.js');
const { es } = await import('../i18n/messages/es.js');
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

async function abrir(
  api: Partial<PrivateMailApi>,
  props: { onCambio?: () => void; onIrABorradores?: () => void } = {},
): Promise<HTMLElement> {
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
          <ScheduledModal locale="es" open onClose={() => undefined} {...props} />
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
    situation: 'enviar',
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
// núcleo no lo lista. Lo que llega es lo que estaba en la cola sin terminar, con los
// estados que la captura trae de verdad: programado, diferido o en la cola sin retener.
//
// VISTO EN ROJO (2026-12-07): sin la sección, «Expected to contain: "Del servidor, sin
// enviar"»; ofreciendo «Enviar» a todos, «expect(received).toBeUndefined() Received:
// HTMLButtonElement» en el que no se puede enviar; y enseñando lo preparado,
// «expect(received).toBeNull() Received: HTMLLIElement». Sin «Quitar» en lo retenido,
// «expect(received).toBeDefined() Received: undefined»; y con el texto de antes, que
// decía de todo que no había salido, «Expected to contain: "Estaban en la cola del
// servidor…"».
//
// VISTO EN ROJO (2026-12-13), con el texto de antes para todo lo que no se puede
// enviar: «Expected to contain: "No les llegó, aunque esté en lo enviado…"» con
// «Puede que haya salido. Compruébalo en lo enviado…» en el diferido.
test('«Del servidor, sin enviar»: solo lo que se puede enviar tiene «Enviar», y lo demás dice qué le pasó', async () => {
  await abrir({
    listRetainedOutbound: async () => [
      retenido('a'),
      retenido('b', { eligible: false, state: 'deferred', situation: 'no_llego' }),
      retenido('c', { eligible: false, state: 'queued', situation: 'no_llego' }),
      retenido('e', { eligible: false, state: 'paused', situation: 'dudoso' }),
      retenido('d', { prepared: true }),
    ],
  });
  expect(document.body.textContent).toContain('Del servidor, sin enviar');
  expect(document.body.textContent).toContain(
    'Estaban en la cola del servidor cuando tu correo pasó a la bóveda, y no salen solos.',
  );
  expect(enviar('a')).toBeDefined();
  expect(filaRetenida('a')?.textContent).toContain('Para: ana@ejemplo.eu');
  for (const id of ['b', 'c']) {
    expect(enviar(id)).toBeUndefined();
    expect(filaRetenida(id)?.textContent).toContain(
      'No les llegó, aunque esté en lo enviado, y no se volverá a intentar. Si aún hace falta, escríbelo de nuevo.',
    );
  }
  expect(filaRetenida('e')?.textContent).toContain(
    'No se sabe si les llegó: que esté en lo enviado no quiere decir que saliera.',
  );
  expect(document.body.textContent).not.toContain('Puede que haya salido');
  for (const id of ['a', 'b', 'c', 'e']) expect(quitarRetenido(id)).toBeDefined();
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
      retenido('b', { eligible: false, state: 'deferred', situation: 'no_llego' }),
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

// «Quitar» no esconde lo que ya se pidió enviar (un «Enviar» que no llegó a confirmar, u
// otro dispositivo): el núcleo se niega, se dice dónde está, y las listas se vuelven a
// pedir para que se vea arriba, donde se cancela.
//
// VISTO EN ROJO (2026-12-13), tratándolo como un fallo más: «Expected to contain: "Ya
// se pidió enviarlo y no se puede quitar…"» con «No se pudo quitar de la lista…», y sin
// volver a pedir las listas, «Expected: 2, Received: 1» en las lecturas de «Programados».
test('quitar lo que ya se pidió enviar no lo esconde: se dice y se vuelve a leer', async () => {
  let programadas = 0;
  let lista = [retenido('a')];
  await abrir({
    listScheduled: async () => {
      programadas++;
      return { scheduled: [programado], nextCursor: '' };
    },
    listRetainedOutbound: async () => lista,
    discardRetained: async () => {
      lista = lista.map((r) => ({ ...r, prepared: true }));
      throw new MailHttpError(409, RETAINED_ALREADY);
    },
  });
  expect(programadas).toBe(1);
  await act(async () => quitarRetenido('a')?.click());
  await asentar();
  expect(document.body.textContent).toContain(
    'Ya se pidió enviarlo y no se puede quitar. Si sigue en la lista de arriba, cancélalo allí.',
  );
  expect(document.body.textContent).not.toContain('No se pudo quitar de la lista');
  expect(programadas).toBe(2);
  expect(filaRetenida('a')).toBeNull();
});

// Si «Enviar» preparó y no pudo confirmar, ya está pedido y saldrá: no se dice «no se
// pudo enviar», y las listas se vuelven a pedir para que aparezca arriba, donde se
// cancela. Con cualquier otro fallo también se vuelven a pedir.
//
// VISTO EN ROJO (2026-12-13), sin distinguirlo: «Expected to contain: "Ya está pedido,
// aunque no se pudo confirmar…"» con «No se pudo enviar. Vuelve a intentarlo más
// tarde.»; y sin volver a pedir las listas tras un fallo, «Expected: 3, Received: 2».
// El texto ya no promete «saldrá a su hora»: otro dispositivo pudo quitarlo a la vez, y
// entonces vuelve a Borradores (lo cubre el test de abajo).
test('lo que se preparó y no se confirmó se dice pedido, y las listas se vuelven a leer', async () => {
  let programadas = 0;
  let lista = [retenido('a'), retenido('b')];
  await abrir({
    listScheduled: async () => {
      programadas++;
      return { scheduled: [programado], nextCursor: '' };
    },
    listRetainedOutbound: async () => lista,
    sendRetained: async (id: string) => {
      if (id === 'a') {
        lista = lista.map((r) => (r.id === 'a' ? { ...r, prepared: true } : r));
        throw new MailHttpError(202, RETAINED_PENDING);
      }
      throw new Error('crypto_rejected');
    },
  });
  await act(async () => enviar('a')?.click());
  await asentar();
  await act(async () => confirmar()?.click());
  await asentar();
  expect(document.body.textContent).toContain(
    'Está pedido, pero aún no se pudo confirmar. Este dispositivo lo seguirá intentando mientras tengas el correo abierto.',
  );
  expect(document.body.textContent).not.toContain('No se pudo enviar');
  expect(filaRetenida('a')).toBeNull();
  expect(programadas).toBe(2);
  await act(async () => enviar('b')?.click());
  await asentar();
  await act(async () => confirmar()?.click());
  await asentar();
  expect(document.body.textContent).toContain('No se pudo enviar. Vuelve a intentarlo más tarde.');
  expect(programadas).toBe(3);
  expect(filaRetenida('b')).not.toBeNull();
});

// Lo que otro dispositivo quitó o canceló no «ya se pidió»: no saldrá. Se dice así, y
// si se llegó a preparar aquí, que está en Borradores; la fila se va y las listas se
// vuelven a pedir.
//
// VISTO EN ROJO (2026-12-13), sin distinguirlo: «Expected to contain: "Se quitó o se
// canceló desde otro dispositivo, y no saldrá. Si aún hace falta…"» con «No se pudo
// enviar. Vuelve a intentarlo más tarde.».
test('lo que otro dispositivo quitó se dice quitado, y si se preparó, que está en Borradores', async () => {
  let programadas = 0;
  let lista = [retenido('a'), retenido('b')];
  await abrir({
    listScheduled: async () => {
      programadas++;
      return { scheduled: [programado], nextCursor: '' };
    },
    listRetainedOutbound: async () => lista,
    sendRetained: async (id: string) => {
      lista = lista.filter((r) => r.id !== id);
      throw new MailHttpError(409, id === 'a' ? RETAINED_REMOVED : RETAINED_REMOVED_DRAFT);
    },
  });
  await act(async () => enviar('a')?.click());
  await asentar();
  await act(async () => confirmar()?.click());
  await asentar();
  expect(document.body.textContent).toContain(
    'Se quitó o se canceló desde otro dispositivo, y no saldrá. Si aún hace falta, escríbelo de nuevo.',
  );
  expect(document.body.textContent).not.toContain('No se pudo enviar');
  expect(document.body.textContent).not.toContain('Ya se pidió enviarlo');
  expect(filaRetenida('a')).toBeNull();
  expect(programadas).toBe(2);
  await act(async () => enviar('b')?.click());
  await asentar();
  await act(async () => confirmar()?.click());
  await asentar();
  expect(document.body.textContent).toContain(
    'Se quitó o se canceló desde otro dispositivo, y no saldrá. Lo tienes en Borradores por si aún hace falta.',
  );
  expect(filaRetenida('b')).toBeNull();
  expect(programadas).toBe(3);
});

// Lo de otro catálogo que salió antes de poder cancelarlo deja rastro: antes se iba de
// la lista sin decir nada, y lo que se había enseñado como «cancelando» desaparecía.
//
// VISTO EN ROJO (2026-12-13), sin el motivo: «Expected to contain: "Salió antes de que
// se pudiera cancelar…"» con «No sale desde aquí.».
test('lo que salió antes de poder cancelarlo lo dice', async () => {
  await abrir({ listSkippedSends: async () => [saltado('s', 'salio', true)] });
  expect(fila('s')?.textContent).toContain(
    'Salió antes de que se pudiera cancelar. No hace falta escribirlo de nuevo.',
  );
  expect(quitar('s')).toBeDefined();
});

// El aviso al cargar Mail cuenta lo que pide algo a la persona: también lo retenido
// que no les llegó o del que no se sabe (hay que escribirlo de nuevo o quitarlo), no
// solo lo que se puede enviar. Lo ya pedido, lo que el servidor de envío no confirmó y
// lo que no se puede quitar no cuentan.
//
// VISTO EN ROJO (2026-12-13), contando solo lo que se puede enviar, como antes:
// «Expected: 3, Received: 1».
test('el aviso al cargar cuenta lo que no les llegó', () => {
  const saltados = [saltado('x', 'traspaso', true), saltado('y', '', false)];
  expect(
    porRevisar(
      [],
      [
        retenido('a'),
        retenido('b', { eligible: false, state: 'deferred', situation: 'no_llego' }),
        retenido('c', { eligible: false, state: 'paused', situation: 'dudoso' }),
        retenido('d', { prepared: true }),
        retenido('e', { eligible: false, situation: 'no_llego', unconfirmed: true }),
      ],
    ),
  ).toBe(3);
  expect(
    porRevisar([], [retenido('b', { eligible: false, state: 'deferred', situation: 'no_llego' })]),
  ).toBe(1);
  expect(porRevisar(saltados, [])).toBe(1);
});

// Con la bóveda, cancelar o cambiar de hora un programado escribe en ella, y una fusión
// de la organización no lo deja hasta que acaba. No ha salido ni ha cambiado: sigue en
// la lista y se dice como la puerta, sin rojo. Antes salía «Ya no se puede cancelar; el
// correo ha salido», falso, y quien quería pararlo lo daba por perdido.
//
// VISTO EN ROJO (2026-12-14): sobre el modal anterior, el aviso `danger` «Ya no se
// puede cancelar; el correo ha salido» donde se esperaba el de la fusión; y quitando
// solo la rama de la fusión al cambiar de hora, `danger` «Ya no se puede reprogramar;
// el correo ha salido».
test('cancelar o cambiar de hora durante una fusión no dice que ha salido', async () => {
  const { PqVaultError } = await import('@sytue/offline/vault');
  const { catalogs } = await import('@sytue/i18n');
  const { es } = await import('../i18n/messages/es.js');
  const FUSION = catalogs.es['vault.releaseMerging'] as string;
  let listas = 0;
  await abrir({
    listScheduled: async () => {
      listas++;
      return { scheduled: [programado], nextCursor: '' };
    },
    cancelScheduled: async () => Promise.reject(new PqVaultError('merging')),
    rescheduleScheduled: async () => Promise.reject(new PqVaultError('merging')),
  });
  const avisos = () =>
    [...document.querySelectorAll<HTMLElement>('[data-toast]')].map((a) => ({
      tono: a.dataset.toast,
      texto: a.textContent ?? '',
    }));
  const botonDe = (texto: string) =>
    [...document.querySelectorAll('button')].find((b) => b.textContent?.trim() === texto);
  await act(async () => botonDe(es['common.cancel'])?.click());
  await asentar();
  expect(avisos()).toEqual([{ tono: 'info', texto: expect.stringContaining(FUSION) }]);
  expect(document.body.textContent).toContain('Sale mañana');
  expect(listas).toBe(1);

  await act(async () => botonDe(es['scheduled.editTime'])?.click());
  const campo = document.querySelector<HTMLInputElement>('#sched-at-p1')!;
  await act(async () => {
    campo.value = '2099-01-01T09:00';
    campo.dispatchEvent(new Event('input', { bubbles: true }));
  });
  await act(async () => botonDe(es['scheduled.saveTime'])?.click());
  await asentar();
  expect(avisos().filter((a) => a.tono === 'danger')).toEqual([]);
  // La edición sigue abierta con la hora nueva, para guardarla cuando acabe.
  expect(document.querySelector<HTMLInputElement>('#sched-at-p1')?.value).toBe('2099-01-01T09:00');
  expect(listas).toBe(1);
});

async function pulsar(texto: string): Promise<void> {
  const b = [...document.querySelectorAll<HTMLButtonElement>('button')]
    .filter((x) => (x.getAttribute('aria-label') ?? x.textContent?.trim()) === texto)
    .at(-1);
  if (!b) throw new Error(`no hay botón «${texto}»: ${document.body.textContent}`);
  await act(async () => b.click());
  await asentar();
}

test('«Enviar ahora» se confirma en la fila, y adelanta el mismo envío', async () => {
  const cambios: [string, number][] = [];
  let avisos = 0;
  await abrir(
    {
      rescheduleScheduled: async (id: string, when: string) => {
        cambios.push([id, Date.parse(when) - Date.now()]);
        return { id, releaseAt: when };
      },
    },
    { onCambio: () => avisos++ },
  );
  await pulsar(es['scheduled.sendNow']);
  expect(cambios).toEqual([]);
  // El foco cae en lo que no envía nada, y al decir que no, vuelve.
  expect(document.activeElement?.textContent).toBe(es['common.no']);
  await pulsar(es['common.no']);
  expect(document.activeElement?.textContent).toBe(es['scheduled.sendNow']);
  await pulsar(es['scheduled.sendNow']);
  await pulsar(es['scheduled.sendNow']);
  expect(cambios).toHaveLength(1);
  expect(cambios[0]![0]).toBe('p1');
  // Un momento por delante: el servicio no admite una hora que ya pasó.
  expect(cambios[0]![1]).toBeGreaterThan(0);
  expect(cambios[0]![1]).toBeLessThan(10_000);
  expect(document.body.textContent).not.toContain('Sale mañana');
  expect(avisos).toBe(1);
});

test('si adelantarlo falla, se dice y la lista se vuelve a leer', async () => {
  let lecturas = 0;
  await abrir({
    listScheduled: async () => {
      lecturas++;
      return { scheduled: [programado], nextCursor: '' };
    },
    rescheduleScheduled: () => Promise.reject(new Error('ya salió')),
  });
  await pulsar(es['scheduled.sendNow']);
  await pulsar(es['scheduled.sendNow']);
  expect(document.body.textContent).toContain(es['scheduled.rescheduleGone']);
  expect(lecturas).toBe(2);
});

test('al cancelar se dice dónde queda, y se puede ir allí', async () => {
  let fui = 0;
  await abrir({}, { onIrABorradores: () => fui++ });
  await pulsar(es['common.cancel']);
  expect(document.body.textContent).toContain(es['scheduled.canceled']);
  await pulsar(es['shortcuts.goDrafts']);
  expect(fui).toBe(1);
});
