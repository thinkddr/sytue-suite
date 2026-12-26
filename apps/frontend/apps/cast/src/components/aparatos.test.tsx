/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Cámara, micrófono y pantalla, al emitir y al grabar: nada se abre sin pulsar y todo se
 * SUELTA —al apagar, al terminar, al descartar, al cerrar el diálogo, al salir de la
 * página y si algo falla—. Una pista sin soltar es una luz de cámara encendida que no se
 * ve en ninguna otra prueba.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, beforeEach, expect, test } from 'bun:test';
import { render, type VNode } from 'preact';
import { act } from 'preact/test-utils';

if (typeof document === 'undefined') GlobalRegistrator.register();

class PistaFalsa extends EventTarget {
  readyState: 'live' | 'ended' = 'live';
  constructor(
    readonly kind: string,
    readonly de: string,
  ) {
    super();
    pistas.push(this);
  }
  stop(): void {
    this.readyState = 'ended';
  }
  getSettings(): MediaTrackSettings {
    return { width: 1280, height: 720 };
  }
}
class FlujoFalso {
  constructor(readonly pistas: PistaFalsa[] = []) {}
  getTracks = (): PistaFalsa[] => this.pistas;
  getVideoTracks = (): PistaFalsa[] => this.pistas.filter((p) => p.kind === 'video');
  getAudioTracks = (): PistaFalsa[] => this.pistas.filter((p) => p.kind === 'audio');
}
class CintaFalsa extends EventTarget {
  static falla = false;
  static ultima: CintaFalsa | null = null;
  static isTypeSupported = (f: string): boolean => f.startsWith('video/webm');
  state = 'inactive';
  mimeType = 'video/webm;codecs=vp8,opus';
  constructor(readonly flujo: FlujoFalso) {
    super();
    CintaFalsa.ultima = this;
  }
  start(): void {
    if (CintaFalsa.falla) throw new Error('no arranca');
    this.state = 'recording';
  }
  stop(): void {
    this.state = 'inactive';
    const e = new Event('dataavailable');
    Object.assign(e, { data: new Blob([grabado], { type: this.mimeType }) });
    this.dispatchEvent(e);
    this.dispatchEvent(new Event('stop'));
  }
}

let pistas: PistaFalsa[] = [];
let pedidos: string[] = [];
let negar = false;
let grabado: Uint8Array<ArrayBuffer>;
/** Los `AudioContext` vivos: cada uno es un medidor escuchando. */
let oidos = 0;

const { Grabadora } = await import('./Grabadora.js');
const { EmitirAqui } = await import('./EmitirAqui.js');
const { I18nProvider } = await import('@sytue/i18n/preact');
const { useT: traductor } = await import('../i18n/index.js');
const t = traductor('es');

const webm = (await Bun.file(
  new URL('../../../../../fyne/apps/cast/testdata/webm.json', import.meta.url),
).json()) as { entrada: string };

let host: HTMLElement;
beforeEach(() => {
  pistas = [];
  pedidos = [];
  negar = false;
  oidos = 0;
  CintaFalsa.falla = false;
  CintaFalsa.ultima = null;
  grabado = new Uint8Array(Buffer.from(webm.entrada, 'hex'));
  const abrir =
    (que: string) =>
    async (o: MediaStreamConstraints): Promise<FlujoFalso> => {
      pedidos.push(que === 'pantalla' ? que : JSON.stringify(o));
      if (negar) throw new DOMException('no', 'NotAllowedError');
      if (que === 'pantalla') {
        return new FlujoFalso([
          new PistaFalsa('video', 'pantalla'),
          new PistaFalsa('audio', 'sonido'),
        ]);
      }
      return new FlujoFalso([
        o.video ? new PistaFalsa('video', 'camara') : new PistaFalsa('audio', 'micro'),
      ]);
    };
  Object.defineProperty(navigator, 'mediaDevices', {
    configurable: true,
    value: {
      getUserMedia: abrir('usuario'),
      getDisplayMedia: abrir('pantalla'),
      enumerateDevices: async () => [
        { kind: 'videoinput', deviceId: 'c1', label: 'Cámara de casa' },
        { kind: 'audioinput', deviceId: 'm1', label: 'Micro de casa' },
        { kind: 'audioinput', deviceId: 'm2', label: '' },
      ],
      addEventListener: () => undefined,
      removeEventListener: () => undefined,
    },
  });
  Object.assign(globalThis, {
    MediaStream: FlujoFalso,
    MediaRecorder: CintaFalsa,
    Worker: class {
      onmessage = null;
      terminate(): void {}
    },
    AudioContext: class {
      constructor() {
        oidos++;
      }
      createAnalyser = () => ({
        frequencyBinCount: 4,
        getByteTimeDomainData: (d: Uint8Array) => d.fill(192),
      });
      createMediaStreamSource = () => ({ connect: () => undefined });
      createMediaStreamDestination = () => ({
        stream: new FlujoFalso([new PistaFalsa('audio', 'mezcla')]),
      });
      close = async () => {
        oidos--;
      };
    },
  });
  HTMLCanvasElement.prototype.captureStream = () =>
    new FlujoFalso([new PistaFalsa('video', 'lienzo')]) as unknown as MediaStream;
  HTMLCanvasElement.prototype.getContext = (() => ({
    fillRect: () => undefined,
    drawImage: () => undefined,
  })) as never;
  Object.defineProperty(HTMLMediaElement.prototype, 'srcObject', {
    configurable: true,
    writable: true,
    value: null,
  });
  HTMLMediaElement.prototype.play = async () => undefined;
});
afterEach(async () => {
  await act(() => render(null, host));
  host.remove();
});

const vivas = (): string[] => pistas.filter((p) => p.readyState === 'live').map((p) => p.de);
async function montar(nodo: VNode): Promise<void> {
  host = document.createElement('div');
  document.body.appendChild(host);
  await act(() => render(<I18nProvider locale="es">{nodo}</I18nProvider>, host));
}
async function esperar(): Promise<void> {
  for (let i = 0; i < 5; i++)
    await act(async () => void (await new Promise((r) => setTimeout(r, 0))));
}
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

const usados: File[] = [];
let cerrados = 0;
const grabadora = (): VNode => (
  <Grabadora
    t={t}
    locale="es"
    usar={(f) => usados.push(f)}
    cerrar={() => {
      cerrados++;
      render(null, host);
    }}
  />
);

test('abrir la grabadora no enciende nada; graba lo elegido y suelta todo al terminar', async () => {
  await montar(grabadora());
  await esperar();
  expect(pedidos).toEqual([]);
  expect(boton('Empezar a grabar').disabled).toBe(true);

  await pulsar('Cámara');
  await pulsar('Micrófono');
  await pulsar('Compartir pantalla');
  expect(vivas().sort()).toEqual(['camara', 'micro', 'pantalla', 'sonido']);
  expect(oidos).toBe(1); // el medidor, con la antesala abierta

  await pulsar('Empezar a grabar');
  expect(document.querySelector('[data-grabando]')!.textContent).toContain('Grabando');
  // Una imagen y un sonido: la cámara va sobre la pantalla y los dos sonidos, sumados.
  expect(CintaFalsa.ultima!.flujo.pistas.map((p) => p.de)).toEqual(['lienzo', 'mezcla']);
  expect(oidos).toBe(1); // el de la mezcla; el medidor ya no

  await pulsar('Parar de grabar');
  expect(vivas()).toEqual([]);
  expect(oidos).toBe(0);
  expect(usados).toEqual([]); // nada sale de aquí sin decirlo

  await pulsar('Usar esta grabación');
  expect(usados).toHaveLength(1);
  expect(usados[0]!.name).toMatch(/^Grabación .+\.webm$/);
  usados.length = 0;
});

test('recortar deja solo el trozo, y dice dónde empieza de verdad', async () => {
  await montar(grabadora());
  await pulsar('Cámara');
  await pulsar('Empezar a grabar');
  await pulsar('Parar de grabar');
  const [desde, hasta] = [...document.querySelectorAll<HTMLInputElement>('input[type="range"]')];
  const mover = (campo: HTMLInputElement, v: number): Promise<void> =>
    act(() => {
      campo.value = String(v);
      campo.dispatchEvent(new Event('input', { bubbles: true }));
    });
  await mover(desde!, 2500);
  // Se pidió el 2,5 y el fotograma completo de detrás está en el 2.
  expect(desde!.getAttribute('aria-valuetext')).toBe('0:02');
  await mover(hasta!, 2600);
  expect(Number(hasta!.value)).toBe(3500); // nunca menos de un segundo
  await pulsar('Usar esta grabación');
  const { leerWebm } = await import('../lib/webm.js');
  expect(leerWebm(new Uint8Array(await usados[0]!.arrayBuffer()))!.duracionMs).toBe(1000);
  usados.length = 0;
});

test('salir de la página grabando o sin haberla usado se pregunta; en la antesala, no', async () => {
  const pregunta = (): boolean => {
    const e = new Event('beforeunload', { cancelable: true });
    window.dispatchEvent(e);
    return e.defaultPrevented;
  };
  await montar(grabadora());
  await pulsar('Cámara');
  expect(pregunta()).toBe(false);
  await pulsar('Empezar a grabar');
  expect(pregunta()).toBe(true);
  await pulsar('Parar de grabar');
  expect(pregunta()).toBe(true);
  await pulsar('Volver a grabar');
  await pulsar('Descartar');
  expect(pregunta()).toBe(false);
});

test('cerrar la antesala suelta; cerrar grabando pregunta, y descartar suelta y no entrega', async () => {
  await montar(grabadora());
  await pulsar('Cámara');
  await pulsar('Micrófono');
  await pulsar('Cancelar');
  expect(cerrados).toBe(1);
  expect(vivas()).toEqual([]);
  expect(oidos).toBe(0);

  await montar(grabadora());
  await pulsar('Compartir pantalla');
  await pulsar('Empezar a grabar');
  await pulsar('Cerrar');
  expect(cerrados).toBe(1); // aún pregunta, y sigue grabando
  expect(CintaFalsa.ultima!.state).toBe('recording');
  await pulsar('Descartar');
  expect(cerrados).toBe(2);
  expect(CintaFalsa.ultima!.state).toBe('inactive');
  expect(vivas()).toEqual([]);
  expect(usados).toEqual([]);
});

test('si la grabación no arranca, se dice y no se queda nada encendido', async () => {
  CintaFalsa.falla = true;
  await montar(grabadora());
  await pulsar('Cámara');
  await pulsar('Micrófono');
  await pulsar('Empezar a grabar');
  expect(document.querySelector('[role="alert"]')!.textContent).toContain('No se ha podido grabar');
  expect(vivas()).toEqual([]);
  expect(oidos).toBe(0);
});

test('dejar de compartir la pantalla termina la grabación', async () => {
  await montar(grabadora());
  await pulsar('Compartir pantalla');
  await pulsar('Micrófono');
  await pulsar('Empezar a grabar');
  await act(() => {
    pistas.find((p) => p.de === 'pantalla')!.dispatchEvent(new Event('ended'));
  });
  await esperar();
  expect(document.querySelector('[data-grabando]')).toBeNull();
  expect(boton('Usar esta grabación')).toBeDefined();
  expect(vivas()).toEqual([]);
});

const emitir = (): VNode => (
  <EmitirAqui t={t} listo empezar={async () => null} terminar={async () => undefined} />
);

test('emitir: elegir aparato no lo enciende; encendido, lo cambia; y al salir se suelta', async () => {
  await montar(emitir());
  await pulsar('Micrófono');
  const micro = [...host.querySelectorAll('select')].at(-1)!;
  // Con nombre el que lo trae, y con número el que no.
  expect([...micro.options].map((o) => o.textContent)).toEqual([
    'El del sistema',
    'Micro de casa',
    'Micrófono 2',
  ]);
  expect(host.querySelector('[role="meter"]')).not.toBeNull();
  await act(() => {
    micro.value = 'm2';
    micro.dispatchEvent(new Event('change', { bubbles: true }));
  });
  await esperar();
  expect(pedidos.at(-1)).toContain('"deviceId":{"exact":"m2"}');
  expect(vivas()).toEqual(['micro']);
  const camara = host.querySelector('select')!;
  await act(() => {
    camara.value = 'c1';
    camara.dispatchEvent(new Event('change', { bubbles: true }));
  });
  await esperar();
  expect(vivas()).toEqual(['micro']); // apagada: elegir no la enciende
  await pulsar('Cámara');
  await pulsar('Compartir pantalla');
  expect(vivas().sort()).toEqual(['camara', 'micro', 'pantalla', 'sonido']);

  await act(() => render(null, host));
  expect(vivas()).toEqual([]);
  expect(oidos).toBe(0);
});

test('si el permiso llega después de salir de la página, también se suelta; y si se niega, se dice', async () => {
  await montar(emitir());
  await act(() => {
    boton('Cámara').click();
    render(null, host);
  });
  await esperar();
  expect(pistas).toHaveLength(1);
  expect(vivas()).toEqual([]);

  negar = true;
  await montar(emitir());
  await pulsar('Cámara');
  expect(host.querySelector('[role="alert"]')).not.toBeNull();
});
