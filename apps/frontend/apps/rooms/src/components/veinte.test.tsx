/* SPDX-License-Identifier: Apache-2.0 */
/*
 * LAS VEINTE DE ROOMS, PULSADAS. Lo puro está en `lib/veinte.test.ts` y, compartido con
 * Fyne, en `lib/compartido.test.ts`; aquí se montan las piezas y se usan como lo haría una
 * persona: citar, recordar, seleccionar, plegar, `#canal`, respuestas guardadas, la tecla de
 * enviar, el visor, guardar cifrado en Drive, la grabadora y el teclado de la llamada.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { ToastProvider } from '@sytue/ui';
import { afterAll, afterEach, beforeEach, expect, test } from 'bun:test';
import { render, type JSX } from 'preact';
import { act } from 'preact/test-utils';
import { roomsT } from '../i18n/index.js';
import type { ChatMessage } from '../lib/chat.js';
import { duenaDeLocal, leerLocal, ponerLocal } from '../lib/local.js';

const registrado = typeof document === 'undefined';
if (registrado) GlobalRegistrator.register();
afterAll(async () => {
  if (registrado) await GlobalRegistrator.unregister();
});

const { CanalesCitados, patronDeCanales } = await import('../lib/canalesCitados.js');
const { MessageView } = await import('./MessageView.js');
const { Composer } = await import('./Composer.js');
const { Attachments, GuardarCifradoEnDrive } = await import('./Attachments.js');
const { GrabadoraDeVoz } = await import('./GrabadoraDeVoz.js');
const { useRecordatorios, DialogoRecordatorio } = await import('./Recordatorios.js');
const { useTeclasDeLlamada } = await import('../client/useTeclasDeLlamada.js');

const t = roomsT('es');

let host: HTMLElement | null = null;
beforeEach(() => {
  localStorage.clear();
  duenaDeLocal(`prueba-${Math.random()}`);
});
const geometria = new Map<string, PropertyDescriptor | undefined>();
afterEach(() => {
  if (host) {
    render(null, host);
    host.remove();
  }
  host = null;
  document.body.innerHTML = '';
  for (const [campo, d] of geometria) {
    if (d) Object.defineProperty(HTMLElement.prototype, campo, d);
    else Reflect.deleteProperty(HTMLElement.prototype, campo);
  }
  geometria.clear();
});

/** Sin alto, la lista virtual de happy-dom no pinta ni una fila. */
function fingirGeometria(): void {
  for (const [campo, px] of [
    ['clientHeight', 600],
    ['clientWidth', 800],
    ['offsetHeight', 600],
    ['offsetWidth', 800],
  ] as const) {
    geometria.set(campo, Object.getOwnPropertyDescriptor(HTMLElement.prototype, campo));
    Object.defineProperty(HTMLElement.prototype, campo, { configurable: true, get: () => px });
  }
}

async function pintar(vista: JSX.Element): Promise<HTMLElement> {
  if (!host) {
    host = document.createElement('div');
    document.body.appendChild(host);
  }
  await act(async () => {
    render(<ToastProvider>{vista}</ToastProvider>, host!);
  });
  return host;
}

async function pulsar(el: Element | null | undefined): Promise<void> {
  if (!el) throw new Error('control ausente');
  await act(async () => {
    (el as HTMLElement).click();
  });
}

const boton = (nombre: string): HTMLElement | undefined =>
  Array.from(document.querySelectorAll<HTMLElement>('button, [role^="menuitem"]')).find(
    (b) =>
      b.getAttribute('aria-label') === nombre ||
      b.getAttribute('title') === nombre ||
      b.textContent?.trim() === nombre,
  );

function msg(id: string, extra: Partial<ChatMessage> = {}): ChatMessage {
  return {
    id,
    channelId: 'c1',
    author: { id: 'ana', name: 'Ana' },
    body: `texto de ${id}`,
    createdAt: '2026-11-05T10:00:00Z',
    mine: false,
    ...extra,
  };
}

const tecla = (tipo: string, init: KeyboardEventInit & { target?: Element }): KeyboardEvent => {
  const e = new KeyboardEvent(tipo, { bubbles: true, cancelable: true, ...init });
  (init.target ?? document.body).dispatchEvent(e);
  return e;
};

// --- El mensaje ---

test('el menú de un mensaje cita, recuerda y empieza a seleccionar', async () => {
  fingirGeometria();
  const hecho: string[] = [];
  const vista = (recordados: string[], seleccion: Set<string> | null): JSX.Element => (
    <MessageView
      messages={[msg('m1'), msg('m2')]}
      loading={false}
      onQuote={(m) => hecho.push(`cita ${m.id}`)}
      onRemind={(m, ya) => hecho.push(`recuerda ${m.id} ${ya}`)}
      recordados={new Set(recordados)}
      onSelect={(m) => hecho.push(`marca ${m.id}`)}
      seleccion={seleccion}
      locale="es"
      t={t}
    />
  );
  await pintar(vista([], null));
  for (const rotulo of ['message.quote', 'remind.action', 'select.action'] as const) {
    await pulsar(boton(t('message.moreActions')));
    await pulsar(boton(t(rotulo)));
  }
  await pintar(vista(['m1'], null));
  await pulsar(boton(t('message.moreActions')));
  await pulsar(boton(t('remind.cancel')));
  expect(hecho).toEqual(['cita m1', 'recuerda m1 false', 'marca m1', 'recuerda m1 true']);

  // Seleccionando, cada fila lleva su casilla, dice de quién es y no hay menú que estorbe.
  await pintar(vista([], new Set(['m1'])));
  const casillas = Array.from(host!.querySelectorAll<HTMLInputElement>('input[type="checkbox"]'));
  expect(casillas.map((c) => c.checked)).toEqual([true, false]);
  expect(casillas[1]!.getAttribute('aria-label')).toBe(t('select.toggle', { name: 'Ana' }));
  await pulsar(casillas[1]);
  expect(hecho.at(-1)).toBe('marca m2');
});

test('un mensaje largo se pliega y se despliega; borrándose, ofrece deshacer', async () => {
  fingirGeometria();
  const largo = Array.from({ length: 30 }, (_, i) => `línea ${i + 1}`).join('\n');
  const deshechos: string[] = [];
  const vista = (borrandose: string[]): JSX.Element => (
    <MessageView
      messages={[msg('m1', { body: largo, mine: true })]}
      loading={false}
      onDelete={() => undefined}
      onUndoDelete={(id) => deshechos.push(id)}
      borrandose={new Set(borrandose)}
      locale="es"
      t={t}
    />
  );
  await pintar(vista([]));
  expect(host!.textContent).not.toContain('línea 30');
  const mas = boton(t('message.showMore'));
  expect(mas?.getAttribute('aria-expanded')).toBe('false');
  await pulsar(mas);
  expect(host!.textContent).toContain('línea 30');
  await pulsar(boton(t('message.showLess')));
  expect(host!.textContent).not.toContain('línea 30');

  await pintar(vista(['m1']));
  expect(host!.textContent).toContain(t('message.deleting'));
  expect(host!.textContent).not.toContain('línea 1');
  await pulsar(boton(t('message.undo')));
  expect(deshechos).toEqual(['m1']);
});

test('#canal lleva al canal si es de quien lee; si no, es texto', async () => {
  fingirGeometria();
  const idos: string[] = [];
  const nombres = ['ventas'];
  await pintar(
    <CanalesCitados.Provider
      value={{ nombres, patron: patronDeCanales(nombres), ir: (n) => idos.push(n) }}
    >
      <MessageView
        messages={[msg('m1', { body: 'mira #ventas y #direccion' })]}
        loading={false}
        locale="es"
        t={t}
      />
    </CanalesCitados.Provider>,
  );
  expect(boton('#direccion')).toBeUndefined();
  expect(host!.textContent).toContain('#direccion');
  await pulsar(boton('#ventas'));
  expect(idos).toEqual(['ventas']);
});

// --- El compositor ---

const caja = (): HTMLTextAreaElement => host!.querySelector('textarea')!;
async function escribir(texto: string): Promise<void> {
  await act(async () => {
    caja().focus();
    caja().value = texto;
    caja().setSelectionRange(texto.length, texto.length);
    caja().dispatchEvent(new Event('input', { bubbles: true }));
  });
}
const compositor = (extra: Record<string, unknown> = {}): JSX.Element => (
  <Composer
    channelName="general"
    channelId="c1"
    advanced
    cifrado
    onSend={() => undefined}
    locale="es"
    t={t}
    {...extra}
  />
);

test('la cita entra en la caja sin pisar lo escrito', async () => {
  await pintar(compositor({ insertar: null }));
  await escribir('ya llevaba esto');
  await pintar(compositor({ insertar: { texto: '> **Ana:** hola\n\n', n: 1 } }));
  expect(caja().value).toBe('ya llevaba esto\n\n> **Ana:** hola\n\n');
  // La misma petición no se repite al repintar.
  await pintar(compositor({ insertar: { texto: '> **Ana:** hola\n\n', n: 1 } }));
  expect(caja().value).toBe('ya llevaba esto\n\n> **Ana:** hola\n\n');
});

test('«#» ofrece los canales de quien escribe', async () => {
  const nombres = ['ventas', 'general'];
  await pintar(
    <CanalesCitados.Provider value={{ nombres, patron: null, ir: () => undefined }}>
      {compositor()}
    </CanalesCitados.Provider>,
  );
  await escribir('ver #ven');
  expect(host!.querySelector('[role="listbox"]')?.textContent).toContain('ventas');
  expect(host!.querySelector('[role="listbox"]')?.textContent).not.toContain('general');
  await act(async () => void tecla('keydown', { key: 'Enter', target: caja() }));
  expect(caja().value).toBe('ver #ventas ');
});

test('la respuesta guardada sale en «/» y se escribe entera, sin enviarse', async () => {
  ponerLocal('respuestas', [{ nombre: 'gracias', texto: 'Gracias por avisar.' }]);
  const enviados: string[] = [];
  await pintar(compositor({ onSend: (b: string) => enviados.push(b) }));
  await escribir('/gra');
  await act(async () => void tecla('keydown', { key: 'Enter', target: caja() }));
  expect(caja().value).toBe('Gracias por avisar.');
  expect(enviados).toEqual([]);
});

test('con Ctrl+Intro pedido, Intro no envía', async () => {
  const enviados: string[] = [];
  ponerLocal('enviar-con-ctrl-intro', true);
  await pintar(compositor({ onSend: (b: string) => enviados.push(b) }));
  await escribir('hola');
  await act(async () => void tecla('keydown', { key: 'Enter', target: caja() }));
  expect(enviados).toEqual([]);
  await act(async () => void tecla('keydown', { key: 'Enter', ctrlKey: true, target: caja() }));
  expect(enviados).toEqual(['hola']);
});

// --- Adjuntos ---

const imagen = (id: string, extra: object = {}): never =>
  ({ fileId: id, name: `${id}.png`, contentType: 'image/png', sizeBytes: 10, ...extra }) as never;

test('el visor amplía con botones y teclado, y al pasar de imagen vuelve a verse entera', async () => {
  await pintar(
    <Attachments attachments={[imagen('a'), imagen('b')]} channelId="c1" t={t} locale="es" />,
  );
  await pulsar(host!.querySelector('button img')?.closest('button'));
  const visor = document.querySelector('[role="dialog"]')!;
  const escala = (): string => visor.querySelector<HTMLElement>('img')!.style.transform;
  expect(escala()).toContain('scale(1)');
  await pulsar(boton(t('viewer.zoomIn')));
  await act(async () => void tecla('keydown', { key: '+' }));
  expect(escala()).not.toContain('scale(1)');
  await act(async () => void tecla('keydown', { key: '0' }));
  expect(escala()).toContain('scale(1)');
  await pulsar(boton(t('viewer.zoomIn')));
  await act(async () => void tecla('keydown', { key: 'ArrowRight' }));
  expect(visor.querySelector('img')!.alt).toBe('b.png');
  expect(escala()).toContain('scale(1)');
});

test('un adjunto cifrado se descifra aquí y va a Drive; sin saber de quién, no se ofrece', async () => {
  const guardados: unknown[][] = [];
  const guardar = async (
    datos: Blob,
    nombre: string,
    tipo: string,
  ): Promise<{ nombre: string }> => {
    guardados.push([await datos.text(), nombre, tipo]);
    return { nombre: 'acta (2).pdf' };
  };
  const url = URL.createObjectURL(new Blob(['en claro, solo aquí']));
  const acta = {
    fileId: 'x',
    name: 'acta.pdf',
    contentType: 'application/pdf',
    sizeBytes: 10,
    matrixFile: {},
    objectUrl: url,
  } as never;
  const nombre = t('attachment.saveToDrive', { name: 'acta.pdf' });
  await pintar(<Attachments attachments={[acta]} channelId="c1" t={t} locale="es" />);
  expect(boton(nombre)).toBeUndefined();

  await pintar(
    <GuardarCifradoEnDrive.Provider value={guardar}>
      <Attachments attachments={[acta]} channelId="c1" t={t} locale="es" />
    </GuardarCifradoEnDrive.Provider>,
  );
  const antes = globalThis.fetch;
  globalThis.fetch = (async (u: string) =>
    u === url
      ? new Response('en claro, solo aquí')
      : Promise.reject(new Error('petición'))) as never;
  try {
    await pulsar(boton(nombre));
    await act(async () => {
      await new Promise((r) => setTimeout(r, 20));
    });
  } finally {
    globalThis.fetch = antes;
  }
  expect(guardados).toEqual([['en claro, solo aquí', 'acta.pdf', 'application/pdf']]);
  // Se dice el nombre con que quedó, que es el que se va a buscar.
  expect(document.body.textContent).toContain(
    t('attachment.savedToDrive', { name: 'acta (2).pdf' }),
  );
});

// --- Voz ---

function cintaFalsa(): { empezar: () => Promise<never>; hechos: string[] } {
  const hechos: string[] = [];
  const g = {
    flujo: {},
    terminar: async () => {
      hechos.push('termina');
      return new File(['x'], 'voz.wav', { type: 'audio/wav' });
    },
    descartar: () => void hechos.push('descarta'),
  };
  return { empezar: async () => g as never, hechos };
}

test('la voz se graba, se puede escuchar y solo se añade si se pide', async () => {
  const { empezar, hechos } = cintaFalsa();
  const listos: string[] = [];
  let cerrada = 0;
  const vista = (
    <GrabadoraDeVoz
      onLista={(f) => listos.push(f.name)}
      onCerrar={() => cerrada++}
      sinRed={false}
      t={t}
      empezar={empezar}
    />
  );
  await pintar(vista);
  expect(host!.querySelector('[role="status"]')?.textContent).toBe(t('voice.recording'));
  await pulsar(boton(t('voice.stop')));
  expect(hechos).toEqual(['termina']);
  expect(host!.querySelector('audio')).not.toBeNull();
  expect(listos).toEqual([]);
  await pulsar(boton(t('voice.attach')));
  expect(listos).toEqual(['voz.wav']);
  expect(cerrada).toBe(1);
});

test('quitar la grabadora a medias suelta el micrófono', async () => {
  const { empezar, hechos } = cintaFalsa();
  await pintar(
    <GrabadoraDeVoz
      onLista={() => hechos.push('añade')}
      onCerrar={() => undefined}
      sinRed={false}
      t={t}
      empezar={empezar}
    />,
  );
  await pintar(<span />);
  expect(hechos).toEqual(['descarta']);
});

test('sin permiso para el micrófono, lo dice', async () => {
  await pintar(
    <GrabadoraDeVoz
      onLista={() => undefined}
      onCerrar={() => undefined}
      sinRed={false}
      t={t}
      empezar={() => Promise.reject(new DOMException('no', 'NotAllowedError'))}
    />,
  );
  await act(async () => {
    await new Promise((r) => setTimeout(r, 0));
  });
  expect(host!.querySelector('[role="alert"]')?.textContent).toContain(t('voice.denied'));
});

// --- Recordatorios ---

test('un recordatorio vencido avisa una vez, y no guarda qué decía el mensaje', async () => {
  const avisados: string[] = [];
  function Prueba({ listo }: { listo: boolean }): JSX.Element {
    const r = useRecordatorios((x) => avisados.push(x.mensaje), listo);
    return (
      <button
        type="button"
        onClick={() => r.poner({ canal: 'c1', mensaje: 'm9', cuando: Date.now() + 60_000 })}
      >
        {r.lista.map((x) => x.mensaje).join(',')}
      </button>
    );
  }
  ponerLocal('recordatorios', [{ canal: 'c1', mensaje: 'm1', cuando: Date.now() - 1000 }]);
  await pintar(<Prueba listo={false} />);
  expect(avisados).toEqual([]);
  await pintar(<Prueba listo />);
  expect(avisados).toEqual(['m1']);
  await pulsar(host!.querySelector('button'));
  expect(host!.textContent).toBe('m9');
  expect(avisados).toEqual(['m1']);
  const guardado = leerLocal<object[]>('recordatorios', []);
  expect(guardado.map((r) => Object.keys(r).sort())).toEqual([['canal', 'cuando', 'mensaje']]);
});

test('el diálogo ofrece las cuatro horas y no acepta una fecha pasada', async () => {
  const elegidas: number[] = [];
  await pintar(
    <DialogoRecordatorio
      onClose={() => undefined}
      onElegir={(c) => elegidas.push(c)}
      locale="es"
      t={t}
    />,
  );
  await pulsar(boton(t('remind.in1h')));
  expect(Math.round((elegidas[0]! - Date.now()) / 60_000)).toBe(60);
  const fecha = document.querySelector<HTMLInputElement>('input[type="datetime-local"]')!;
  await act(async () => {
    fecha.value = '2020-01-01T10:00';
    fecha.dispatchEvent(new Event('input', { bubbles: true }));
  });
  expect((boton(t('action.save')) as HTMLButtonElement).disabled).toBe(true);
});

// --- El teclado de la llamada ---

test('M, V, H y Espacio: nunca escribiendo, y el micrófono se cierra pase lo que pase', async () => {
  const hecho: string[] = [];
  let pedido = false;
  function Llamada({ dentro }: { dentro: boolean }): JSX.Element {
    useTeclasDeLlamada(dentro, {
      micro: () => hecho.push('micro'),
      camara: () => hecho.push('camara'),
      mano: () => hecho.push('mano'),
      hablar: (si) => hecho.push(si ? 'abre' : 'cierra'),
      puedeHablar: () => pedido,
    });
    return <textarea />;
  }
  await pintar(<Llamada dentro />);
  for (const key of ['m', 'V', 'h', 'x']) tecla('keydown', { key });
  expect(hecho).toEqual(['micro', 'camara', 'mano']);

  // En el chat de la llamada son letras y un espacio.
  pedido = true;
  hecho.length = 0;
  for (const key of ['m', ' '])
    tecla('keydown', { key, code: key === ' ' ? 'Space' : 'KeyM', target: caja() });
  tecla('keydown', { key: 'm', ctrlKey: true });
  expect(hecho).toEqual([]);

  // Sin pedirlo, Espacio no abre nada.
  pedido = false;
  const espacio = { key: ' ', code: 'Space' };
  expect(tecla('keydown', espacio).defaultPrevented).toBe(false);
  expect(hecho).toEqual([]);

  pedido = true;
  tecla('keydown', espacio);
  tecla('keydown', { ...espacio, repeat: true });
  tecla('keydown', { key: 'm' });
  tecla('keyup', espacio);
  expect(hecho).toEqual(['abre', 'cierra']);

  // La ventana pierde el foco con la tecla puesta: el `keyup` no llega nunca.
  tecla('keydown', espacio);
  window.dispatchEvent(new Event('blur'));
  tecla('keydown', espacio);
  await pintar(<Llamada dentro={false} />);
  expect(hecho).toEqual(['abre', 'cierra', 'abre', 'cierra', 'abre', 'cierra']);
  tecla('keydown', { key: 'm' });
  expect(hecho).toHaveLength(6);
});
