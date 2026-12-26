/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que solo se ve montado: las teclas de la página y cuándo callan, los subtítulos
 * propios como texto, el fotograma de un vídeo que no se deja leer, el lote que falla a
 * medias, las listas del dispositivo y el incrustado de siempre. Los cálculos van en
 * `lib/veinte.test.ts`.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterAll, afterEach, beforeEach, expect, test } from 'bun:test';
import { render, type VNode } from 'preact';
import { act } from 'preact/test-utils';

if (typeof document === 'undefined') GlobalRegistrator.register();

const { Player } = await import('./Player.js');
const { Comments } = await import('./Comments.js');
const { Notas } = await import('./Notas.js');
const { EditorDeCapitulos } = await import('./EditorDeCapitulos.js');
const { BarraDeSeleccion } = await import('./BarraDeSeleccion.js');
const { Siguiente } = await import('./Siguiente.js');
const { EmbedApp } = await import('../islands/EmbedApp.js');
const { videosPorId } = await import('../client/porId.js');
const { leerGustos } = await import('../lib/gustos.js');
const { ToastProvider } = await import('@sytue/ui');
const { I18nProvider } = await import('@sytue/i18n/preact');
const { useT: traductor } = await import('../i18n/index.js');
const t = traductor('es');
import type { Video } from '../lib/tipos.js';

let host: HTMLElement;
const fetchReal = globalThis.fetch;
beforeEach(() => {
  localStorage.clear();
  sessionStorage.clear();
  HTMLMediaElement.prototype.canPlayType = () => 'maybe';
});
afterEach(async () => {
  await act(() => render(null, host));
  host.remove();
  globalThis.fetch = fetchReal;
});
afterAll(() => {
  globalThis.fetch = fetchReal;
});

async function montar(nodo: VNode): Promise<HTMLElement> {
  host = document.createElement('div');
  document.body.appendChild(host);
  await act(() =>
    render(
      <I18nProvider locale="es">
        <ToastProvider>{nodo}</ToastProvider>
      </I18nProvider>,
      host,
    ),
  );
  return host;
}
const esperar = (): Promise<void> =>
  act(async () => {
    for (let i = 0; i < 8; i++) await new Promise((r) => setTimeout(r, 0));
  });
const tecla = (el: EventTarget, key: string): Promise<void> =>
  act(() => {
    el.dispatchEvent(new KeyboardEvent('keydown', { key, bubbles: true, cancelable: true }));
  });
const boton = (nombre: string): HTMLButtonElement => {
  const b = [...document.querySelectorAll('button')].filter(
    (x) => x.getAttribute('aria-label') === nombre || x.textContent.trim() === nombre,
  );
  if (!b.length) throw new Error(`no hay botón «${nombre}»`);
  return b.at(-1)!;
};
const pulsar = async (nombre: string): Promise<void> => {
  await act(() => boton(nombre).click());
  await esperar();
};
const escribir = (campo: HTMLInputElement | HTMLTextAreaElement, v: string): Promise<void> =>
  act(() => {
    campo.value = v;
    campo.dispatchEvent(new Event('input', { bubbles: true }));
  });

/** Un `<video>` con sitio y duración, que happy-dom no da. */
function conVideo(h: HTMLElement, duracion = 100): HTMLVideoElement {
  const v = h.querySelector('video')!;
  let ahora = 0;
  Object.defineProperty(v, 'duration', { configurable: true, value: duracion });
  Object.defineProperty(v, 'currentTime', {
    configurable: true,
    get: () => ahora,
    set: (s: number) => {
      ahora = s;
      v.dispatchEvent(new Event('timeupdate'));
    },
  });
  return v;
}
const capitulos = [
  { segundos: 0, titulo: 'Inicio' },
  { segundos: 30, titulo: 'Demostración' },
];

test('las teclas valen con el foco en la página, y no escribiendo', async () => {
  let cine = 0;
  const h = await montar(
    <div>
      <Player
        t={t}
        hls="/v.m3u8"
        titulo="V"
        capitulos={capitulos}
        teclasDePagina
        cine={{ activo: false, alternar: () => void cine++ }}
      />
      <textarea />
      <input type="search" />
    </div>,
  );
  const v = conVideo(h);
  await act(() => void v.dispatchEvent(new Event('loadedmetadata')));
  for (const campo of [h.querySelector('textarea')!, h.querySelector('input[type="search"]')!]) {
    for (const k of ['t', '5', '.', 'l', 'm']) await tecla(campo, k);
  }
  expect([cine, v.currentTime, v.muted]).toEqual([0, 0, false]);

  await tecla(document.body, 't');
  await tecla(document.body, '5');
  expect([cine, v.currentTime]).toEqual([1, 50]);
  // Fotograma a fotograma, y solo en pausa.
  await tecla(document.body, '.');
  expect(v.currentTime).toBeGreaterThan(50);
  expect(v.currentTime).toBeLessThan(50.1);
  await tecla(document.body, ',');
  expect(v.currentTime).toBeCloseTo(50, 3);
  Object.defineProperty(v, 'paused', { configurable: true, value: false });
  await tecla(document.body, '.');
  expect(v.currentTime).toBeCloseTo(50, 3);
});

test('los capítulos van en la barra y se salta de uno a otro', async () => {
  const h = await montar(<Player t={t} hls="/v.m3u8" titulo="V" capitulos={capitulos} />);
  const v = conVideo(h);
  await act(() => void v.dispatchEvent(new Event('loadedmetadata')));
  await pulsar('Capítulo siguiente');
  expect(v.currentTime).toBe(30);
  await act(() => void v.dispatchEvent(new Event('timeupdate')));
  expect(h.querySelector('[aria-label="Posición"]')!.getAttribute('aria-valuetext')).toContain(
    'Demostración',
  );
  await pulsar('Capítulo anterior');
  expect(v.currentTime).toBe(0);
});

test('los subtítulos propios se pintan como texto, y uno mal formado se dice', async () => {
  const h = await montar(<Player t={t} hls="/v.m3u8" titulo="V" />);
  const v = conVideo(h);
  await act(() => void v.dispatchEvent(new Event('loadedmetadata')));
  const abrir = async (texto: string): Promise<void> => {
    const campo = h.querySelector<HTMLInputElement>('input[type="file"]')!;
    Object.defineProperty(campo, 'files', {
      configurable: true,
      value: [new File([texto], 'mios.srt')],
    });
    await act(() => void campo.dispatchEvent(new Event('change', { bubbles: true })));
    await esperar();
  };
  await abrir('esto no son subtítulos');
  expect(h.textContent).toContain('no tiene subtítulos .srt o .vtt');
  expect(h.querySelector('[data-subtitulos]')).toBeNull();

  await abrir(
    '1\n00:00:01,000 --> 00:00:04,000\nHola & 2 < 3 &lt;img src=x onerror=alert(1)&gt;\n',
  );
  await act(() => {
    v.currentTime = 2;
  });
  const caja = h.querySelector('[data-subtitulos]')!;
  expect(caja.textContent).toContain('Hola & 2 < 3');
  expect(caja.querySelector('img')).toBeNull();
  await act(() => {
    v.currentTime = 9;
  });
  expect(h.querySelector('[data-subtitulos]')?.textContent ?? '').toBe('');
});

test('un vídeo que no se deja leer lo dice en vez de callar', async () => {
  const h = await montar(<Player t={t} hls="/v.m3u8" titulo="V" />);
  const v = conVideo(h);
  Object.defineProperty(v, 'videoWidth', { configurable: true, value: 640 });
  Object.defineProperty(v, 'videoHeight', { configurable: true, value: 360 });
  Object.defineProperty(v, 'readyState', { configurable: true, value: 4 });
  HTMLCanvasElement.prototype.getContext = (() => ({ drawImage: () => undefined })) as never;
  HTMLCanvasElement.prototype.toBlob = () => {
    throw new DOMException('tainted', 'SecurityError');
  };
  await pulsar('Más opciones');
  await pulsar('Guardar este fotograma');
  expect(h.textContent).toContain('El navegador no deja sacar imágenes de este vídeo.');
});

test('velocidad y volumen se recuerdan por persona en el dispositivo', async () => {
  const reanudar = (persona: string) => ({ persona, video: 'v1' });
  let h = await montar(<Player t={t} hls="/v.m3u8" titulo="V" reanudar={reanudar('ana')} />);
  let v = conVideo(h);
  await act(() => {
    v.volume = 0.4;
    v.dispatchEvent(new Event('volumechange'));
  });
  await tecla(h.querySelector('[role="region"]') ?? v, '>');
  expect(leerGustos('ana')).toMatchObject({ volumen: 0.4, velocidad: 1.25 });
  await act(() => render(null, host));
  host.remove();
  h = await montar(<Player t={t} hls="/v.m3u8" titulo="V" reanudar={reanudar('ana')} />);
  v = h.querySelector('video')!;
  await act(() => void v.dispatchEvent(new Event('loadedmetadata')));
  expect([v.volume, v.playbackRate]).toEqual([0.4, 1.25]);
  expect(leerGustos('luis')).toMatchObject({ volumen: 1, velocidad: 1 });
});

test('el lote dice cuáles faltan y las deja elegidas; borrar y publicar preguntan', async () => {
  const video = (id: string): Video =>
    ({
      id,
      title: `Vídeo ${id}`,
      visibility: 'org',
      status: 'ready',
      can: { edit: true, delete: true },
    }) as unknown as Video;
  const pedidos: string[] = [];
  globalThis.fetch = (async (url: RequestInfo | URL, init?: RequestInit) => {
    const id = String(url).split('/').at(-1)!;
    pedidos.push(`${init?.method} ${id}`);
    if (id === 'b') return Response.json({ error: 'x' }, { status: 500 });
    return init?.method === 'DELETE'
      ? new Response(null, { status: 204 })
      : Response.json(video(id));
  }) as typeof fetch;
  let elegidos: ReadonlySet<string> = new Set(['a', 'b', 'c']);
  let terminado = 0;
  const h = await montar(
    <BarraDeSeleccion
      t={t}
      locale="es"
      videos={['a', 'b', 'c', 'd'].map(video)}
      elegidos={elegidos}
      elegir={(x) => {
        elegidos = x;
      }}
      terminar={() => void terminado++}
      alCambiar={() => undefined}
    />,
  );
  expect(h.textContent).toContain('Seleccionados: 3');
  await pulsar('Borrar');
  expect(pedidos).toEqual([]);
  expect(document.body.textContent).toContain('Borrar vídeos: 3');
  expect(document.body.textContent).toContain('No se pueden recuperar.');
  await pulsar('Borrar');
  expect(pedidos).toEqual(['DELETE a', 'DELETE b', 'DELETE c']);
  expect([...elegidos]).toEqual(['b']);
  expect(terminado).toBe(0);
  expect(document.body.textContent).toContain('Vídeos que han fallado: 1');
  expect(document.body.textContent).toContain('Vídeo b');

  // Hacerlos públicos los enseña a otros: tampoco sale nada sin decir que sí.
  pedidos.length = 0;
  await pulsar('Quién puede verlo');
  await act(() =>
    document.querySelector<HTMLInputElement>('input[type="radio"][value="public"]')!.click(),
  );
  await pulsar('Guardar');
  expect(pedidos).toEqual([]);
  expect(document.body.textContent).toContain('Seleccionados: 3. Público:');
  await pulsar('Cancelar');
  expect(pedidos).toEqual([]);
});

test('lo borrado o ya sin permiso se olvida; lo que no llegó por la red, no', async () => {
  globalThis.fetch = (async (url: RequestInfo | URL) => {
    const id = String(url).split('/').at(-1)!;
    if (id === 'red') throw new TypeError('sin red');
    if (id === 'nada') return Response.json({}, { status: 404 });
    if (id === 'cerrado') return Response.json({}, { status: 403 });
    return Response.json({ id });
  }) as typeof fetch;
  const r = await videosPorId(['si', 'nada', 'cerrado', 'red']);
  expect(r.videos.map((v) => v.id)).toEqual(['si']);
  expect(r.perdidos).toEqual(['nada', 'cerrado']);
});

test('«Añadir el minuto» entra donde está el cursor; y se busca y ordena', async () => {
  globalThis.fetch = (async () =>
    Response.json({
      comments: ['En el 3:15 está', 'Muy bien', 'Mira el 0:40'].map((body, i) => ({
        id: `c${i}`,
        body,
        author: { sub: 'x', name: `P${i}` },
        created_at: `2026-11-2${i}T10:00:00Z`,
        can: { delete: false },
      })),
    })) as unknown as typeof fetch;
  const h = await montar(
    <Comments
      t={t}
      locale="es"
      videoId="v"
      activos
      conSesion
      entrar={() => undefined}
      miSub="yo"
      moderacion={{ bloqueados: new Set(), denunciar: () => undefined } as never}
      segundo={() => 83.4}
    />,
  );
  await esperar();
  const campo = h.querySelector('textarea')!;
  await escribir(campo, 'Aquí justo');
  campo.setSelectionRange(4, 4);
  await pulsar('Añadir el minuto actual');
  expect(campo.value).toBe('Aquí 1:23 justo');

  const cuerpos = (): string[] =>
    [...h.querySelectorAll('li')].map((l) => /En el|Muy|Mira/.exec(l.textContent)![0]);
  expect(cuerpos()).toEqual(['En el', 'Muy', 'Mira']);
  const orden = h.querySelector('select')!;
  await act(() => {
    orden.value = 'minuto';
    orden.dispatchEvent(new Event('change', { bubbles: true }));
  });
  expect(cuerpos()).toEqual(['Mira', 'En el', 'Muy']);
  await escribir(h.querySelector('input[type="search"]')!, 'ESTÁ');
  expect(cuerpos()).toEqual(['En el']);
  await escribir(h.querySelector('input[type="search"]')!, 'zzz');
  expect(h.textContent).toContain('Ningún comentario coincide con «zzz».');
});

test('las notas guardan el minuto de la primera letra y se quedan en el dispositivo', async () => {
  let ahora = 12;
  const pedidos: string[] = [];
  globalThis.fetch = (async (u: RequestInfo | URL) => {
    pedidos.push(String(u));
    return Response.json({});
  }) as typeof fetch;
  const h = await montar(
    <Notas
      t={t}
      locale="es"
      persona="ana"
      video="v"
      titulo="V"
      segundo={() => ahora}
      saltar={() => undefined}
    />,
  );
  await escribir(h.querySelector('textarea')!, 'O');
  ahora = 55;
  await escribir(h.querySelector('textarea')!, 'Ojo con esto');
  await act(
    () => void h.querySelector('form')!.dispatchEvent(new Event('submit', { cancelable: true })),
  );
  expect(h.querySelector('ol')!.textContent).toContain('0:12');
  expect(h.querySelector('textarea')!.value).toBe('');
  expect(localStorage.getItem('sytue.cast.notas:ana')).toContain('Ojo con esto');
  expect(pedidos).toEqual([]);

  // Sin sitio en el dispositivo, lo escrito sigue en el campo.
  const real = globalThis.localStorage;
  const lleno = {
    getItem: (k: string) => real.getItem(k),
    setItem: () => {
      throw new DOMException('lleno', 'QuotaExceededError');
    },
  };
  Object.defineProperty(globalThis, 'localStorage', { configurable: true, value: lleno });
  try {
    await escribir(h.querySelector('textarea')!, 'Otra');
    await act(
      () => void h.querySelector('form')!.dispatchEvent(new Event('submit', { cancelable: true })),
    );
    expect(h.querySelector('textarea')!.value).toBe('Otra');
  } finally {
    Object.defineProperty(globalThis, 'localStorage', { configurable: true, value: real });
  }
});

test('el editor de capítulos solo toca sus líneas y no pasa del tope', async () => {
  const original = 'Hola.\n\n0:00 Inicio\n- 1:30 – Demo a mano\n\nMás cosas: 3:15';
  let texto = original;
  const pintar = (max: number): Promise<HTMLElement> =>
    montar(
      <EditorDeCapitulos
        t={t}
        descripcion={texto}
        max={max}
        cambiar={(d) => {
          texto = d;
        }}
        segundo={() => 60}
        saltar={() => undefined}
      />,
    );
  const nuevo = (): HTMLInputElement => [...host.querySelectorAll('input')].at(-1)!;
  await pintar(5000);
  await escribir(nuevo(), 'En medio');
  await pulsar('Añadir en este momento');
  expect(texto).toBe(original.replace('- 1:30', '1:00 En medio\n- 1:30'));
  await act(() => render(null, host));
  host.remove();

  await pintar(5000);
  await pulsar('Quitar el capítulo En medio');
  expect(texto).toBe(original);
  await act(() => render(null, host));
  host.remove();

  await pintar(texto.length + 3);
  await escribir(nuevo(), 'No cabe');
  await pulsar('Añadir en este momento');
  expect(texto).toBe(original);
  expect(nuevo().value).toBe('No cabe');
  expect(host.querySelector('[role="alert"]')!.textContent).toContain('No cabe');
});

test('la cuenta atrás del siguiente se puede parar', async () => {
  let fue = 0;
  let paro = 0;
  const h = await montar(
    <Siguiente
      t={t}
      locale="es"
      titulo="Otro"
      seguir={() => void fue++}
      cancelar={() => void paro++}
    />,
  );
  expect(h.textContent).toContain('A continuación: Otro');
  expect(document.activeElement?.textContent).toContain('Reproducir ya');
  await pulsar('Cancelar');
  expect([fue, paro]).toEqual([0, 1]);
});

test('el incrustado de antes sigue igual; con opciones, arranca en su minuto y sin sonido', async () => {
  globalThis.fetch = (async () =>
    Response.json({ hls_url: '/media/v/t/hls/master.m3u8' })) as unknown as typeof fetch;
  const video = { id: 'v', title: 'V', status: 'ready', kind: 'vod' } as unknown as Video;
  const ver = async (consulta: string): Promise<HTMLVideoElement> => {
    (window as unknown as { happyDOM: { setURL: (u: string) => void } }).happyDOM.setURL(
      `https://cast.sytue.test/cast/embed/v${consulta}`,
    );
    const h = await montar(<EmbedApp locale="es" video={video} />);
    await esperar();
    await esperar();
    return h.querySelector('video')!;
  };
  let v = await ver('');
  expect([v.autoplay, v.muted, v.loop]).toEqual([false, false, false]);
  await act(() => render(null, host));
  host.remove();
  v = await ver('?t=83&autoplay=1&loop=1');
  expect([v.autoplay, v.muted, v.loop]).toEqual([true, true, true]);
  await act(() => render(null, host));
  host.remove();
  v = await ver('?t=-5&autoplay=<script>&loop=2');
  expect([v.autoplay, v.muted, v.loop]).toEqual([false, false, false]);
});
