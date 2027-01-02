// El service worker abre la ventana que diga el aviso push. Este test lo carga tal
// cual (es un script suelto en `public/`, sin módulos) con un `self` de mentira y
// mira a dónde iría al pulsar una notificación.
import { expect, test } from 'bun:test';
import { readFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import vm from 'node:vm';

const codigo = readFileSync(fileURLToPath(new URL('../../public/sw.js', import.meta.url)), 'utf8');

async function alPulsar(url: unknown): Promise<string> {
  const abiertas: string[] = [];
  const manejadores: Record<string, (e: unknown) => void> = {};
  const self = {
    location: { origin: 'https://rooms.example', pathname: '/rooms/sw.js' },
    addEventListener: (tipo: string, fn: (e: unknown) => void) => {
      manejadores[tipo] = fn;
    },
    clients: {
      matchAll: async () => [],
      openWindow: async (u: string) => {
        abiertas.push(u);
      },
    },
  };
  vm.runInNewContext(codigo, { self, URL });
  let espera: Promise<unknown> = Promise.resolve();
  manejadores['notificationclick']!({
    notification: { close: () => {}, data: { url } },
    waitUntil: (p: Promise<unknown>) => {
      espera = p;
    },
  });
  await espera;
  expect(abiertas.length).toBe(1);
  return abiertas[0]!;
}

test('una ruta de la app se abre tal cual', async () => {
  expect(await alPulsar('/?channel=c1&message=m1')).toBe(
    'https://rooms.example/?channel=c1&message=m1',
  );
});

test('lo que no cae en este origen no se sigue: se abre la app', async () => {
  for (const hostil of [
    'https://atacante.example/entrar',
    '//atacante.example/entrar',
    'javascript:alert(1)',
    'data:text/html,<script>alert(1)</script>',
  ]) {
    expect(await alPulsar(hostil)).toBe('https://rooms.example/');
  }
});

test('el service worker no intercepta los traspasos de Matrix SSO', () => {
  const manejadores: Record<string, (e: unknown) => void> = {};
  const self = {
    location: { origin: 'https://rooms.example', pathname: '/rooms/sw.js' },
    addEventListener: (tipo: string, fn: (e: unknown) => void) => {
      manejadores[tipo] = fn;
    },
  };
  vm.runInNewContext(codigo, {
    self,
    URL,
    Response: class {},
    fetch: () => Promise.resolve({}),
    caches: { match: () => Promise.resolve(undefined) },
  });

  const probar = (ruta: string): boolean => {
    let interceptado = false;
    manejadores['fetch']!({
      request: { method: 'GET', mode: 'navigate', url: `https://rooms.example${ruta}` },
      respondWith: () => {
        interceptado = true;
      },
    });
    return interceptado;
  };

  expect(probar('/rooms/matrix/native/start?state=abc')).toBe(false);
  expect(probar('/rooms/matrix/native/callback?state=abc&loginToken=xyz')).toBe(false);
  expect(probar('/rooms/')).toBe(true);
});

test('un directo externo respeta No molestar incluso con la app cerrada', async () => {
  const handlers: Record<string, (e: unknown) => void> = {};
  const shown: string[] = [];
  const self = {
    location: { origin: 'https://rooms.example', pathname: '/rooms/sw.js' },
    addEventListener: (type: string, fn: (e: unknown) => void) => {
      handlers[type] = fn;
    },
    clients: { matchAll: async () => [] },
    registration: {
      showNotification: async (title: string) => {
        shown.push(title);
      },
    },
  };
  class Night extends Date {
    override getHours() {
      return 23;
    }
    override getMinutes() {
      return 25;
    }
  }
  vm.runInNewContext(codigo, { self, URL, Date: Night });
  for (const start of [1320, 0]) {
    let ready: Promise<unknown> = Promise.resolve();
    handlers.push!({
      waitUntil: (p: Promise<unknown>) => {
        ready = p;
      },
      data: { json: () => ({ title: 'Rooms', dndStart: start, dndEnd: 480 }) },
    });
    await ready;
  }
  expect(shown).toEqual(['Rooms']);
});

interface PushClient {
  url: string;
  focus: () => Promise<void>;
  navigate: (url: string) => Promise<void>;
  postMessage: (data: unknown) => void;
}

function externalWorker(clients: PushClient[]) {
  const handlers: Record<string, (event: unknown) => void> = {};
  const shown: { title: string; tag: string; data: { url: string } }[] = [];
  const opened: string[] = [];
  const self = {
    location: { origin: 'https://rooms.example', pathname: '/rooms/sw.js' },
    addEventListener: (name: string, handler: (event: unknown) => void) => {
      handlers[name] = handler;
    },
    clients: { matchAll: async () => clients, openWindow: async (url: string) => opened.push(url) },
    registration: {
      showNotification: async (title: string, options: { tag: string; data: { url: string } }) =>
        shown.push({ title, ...options }),
    },
  };
  vm.runInNewContext(codigo, { self, URL });
  async function fire(kind: string, url: string) {
    let ready: Promise<unknown> = Promise.resolve();
    handlers[kind]!({
      notification: { data: { url }, close: () => {} },
      data: { json: () => ({ title: 'Rooms', url }) },
      waitUntil: (p: Promise<unknown>) => {
        ready = p;
      },
    });
    await ready;
  }
  return { fire, opened, shown };
}

test('el aviso externo llega aunque una guía o la ventana de Rooms estén abiertas', async () => {
  const actions: unknown[] = [];
  const client = (path: string): PushClient => ({
    url: 'https://rooms.example/rooms/' + path,
    focus: async () => {
      actions.push(path);
    },
    postMessage: (message) => actions.push(message),
    navigate: async () => {
      actions.push('reload');
    },
  });
  const x = externalWorker([client('zoom.html'), client('acme/channels/c1')]);
  for (const service of ['slack', 'microsoft-teams', 'google-chat', 'zoom']) {
    actions.length = 0;
    const path = '/?connect-external=1&service=' + service;
    await x.fire('push', path);
    const alert = x.shown.at(-1)!;
    expect(alert.tag).toBe('rooms-external-' + service);
    expect(alert.data.url).toBe('/rooms' + path);
    await x.fire('notificationclick', alert.data.url);
    expect(actions).toEqual(['acme/channels/c1', { type: 'rooms:open-external', service }]);
  }
  expect(x.opened).toEqual([]);
  expect(x.shown).toHaveLength(4);
  await x.fire('push', '/?channel=internal');
  expect(x.shown).toHaveLength(4);
});

test('la guía no se navega y el aviso solo transmite el nombre canónico del servicio', async () => {
  const guide: PushClient = {
    url: 'https://rooms.example/rooms/zoom.html',
    focus: async () => {
      throw new Error('guide');
    },
    postMessage: () => {
      throw new Error('guide');
    },
    navigate: async () => {
      throw new Error('guide');
    },
  };
  const x = externalWorker([guide]);
  await x.fire(
    'notificationclick',
    '/?connect-external=1&service=zoom&instance=foo&oauth_error=bar&recipient=other#fake',
  );
  expect(x.opened).toEqual(['https://rooms.example/rooms/?connect-external=1&service=zoom']);
  expect(await alPulsar('/?connect-external=1&service=google-chat')).toBe(
    'https://rooms.example/rooms/?connect-external=1&service=google-chat',
  );
});

test('un aviso externo solo enfoca la organización de origen y no sustituye al de otra', async () => {
  const actions: unknown[] = [];
  const tab = (path: string): PushClient => ({
    url: 'https://rooms.example/rooms/' + path,
    focus: async () => {
      actions.push(path);
    },
    postMessage: (message) => actions.push(message),
    navigate: async () => {
      actions.push('reload');
    },
  });
  const a = tab('acme-2/channels/c1');
  const b = tab('acme/channels/c2');
  const w = externalWorker([a, b]);
  const path = '/rooms/acme/?connect-external=1&service=slack';
  await w.fire('push', path + '&instance=private#extra');
  await w.fire('push', path.replace('acme', 'acme-2'));
  expect(w.shown.map((n) => n.tag)).toEqual([
    'rooms-external-slack-acme',
    'rooms-external-slack-acme-2',
  ]);
  expect(w.shown[0]!.data.url).toBe(path);
  await w.fire('notificationclick', path);
  expect(actions).toEqual([
    'acme/channels/c2',
    { type: 'rooms:open-external', service: 'slack', org: 'acme' },
  ]);
  actions.length = 0;
  const other = externalWorker([a, tab('')]);
  await other.fire('notificationclick', path);
  expect(other.opened).toEqual(['https://rooms.example' + path]);
  expect(actions).toEqual([]);
});
