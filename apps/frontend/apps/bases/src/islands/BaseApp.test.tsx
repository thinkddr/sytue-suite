/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La isla entera contra un servicio de pega en memoria: lo que solo se ve con las piezas
 * juntas. Deshacer escribe de verdad lo de antes y respeta lo que otro ha cambiado; un
 * lote dice cuántas no salieron; se vuelve a la última tabla y vista; un enlace abre la
 * ficha; copiar una tabla la deja abierta con sus fórmulas y sus registros.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterAll, afterEach, beforeAll, beforeEach, expect, test } from 'bun:test';
import { render } from 'preact';
import type { BasesField, BasesRecord, BasesTable, BasesView } from '@sytue/api-clients/bases';
import { useT as traductor } from '../i18n/index.js';
import type * as Isla from './BaseApp.js';

const t = traductor('es');
const B = '11111111-1111-4111-8111-111111111111';
const T1 = '22222222-2222-4222-8222-222222222222';
const T2 = '33333333-3333-4333-8333-333333333333';
const R1 = '44444444-4444-4444-8444-444444444441';

interface Servicio {
  tablas: BasesTable[];
  registros: BasesRecord[];
  vistas: BasesView[];
  /** Lo pedido, en orden: «PUT /records/r/cells/c {…}». */
  pedidas: string[];
  /** Ids que el servicio no deja borrar: los enlaza otro. */
  referidos: Set<string>;
  /** Ids en los que ahora no se puede escribir. */
  cerrados: Set<string>;
}
let s: Servicio;
let n = 0;
const nuevoId = (): string => `99999999-9999-4999-8999-${String(++n).padStart(12, '0')}`;

const campos1: BasesField[] = [
  { id: 'nom', table_id: T1, name: 'Nombre', kind: 'text', position: 0 },
  { id: 'imp', table_id: T1, name: 'Importe', kind: 'number', position: 1 },
  {
    id: 'est',
    table_id: T1,
    name: 'Estado',
    kind: 'select',
    choices: ['Nuevo', 'Hecho'],
    position: 2,
  },
  {
    id: 'dob',
    table_id: T1,
    name: 'Doble',
    kind: 'formula',
    formula: '{imp} * 2',
    result: 'number',
    position: 3,
  },
  { id: 'cli', table_id: T1, name: 'Cliente', kind: 'link', link_table_id: T2, position: 4 },
];
const campos2: BasesField[] = [
  { id: 'cn', table_id: T2, name: 'Nombre', kind: 'text', position: 0 },
];

function empezarServicio(): void {
  const reg = (id: string, tabla: string, data: BasesRecord['data'], links = {}): BasesRecord =>
    ({ id, table_id: tabla, rev: 1, data, links }) as unknown as BasesRecord;
  s = {
    tablas: [
      { id: T1, base_id: B, name: 'Pedidos', fields: structuredClone(campos1), role: 'owner' },
      { id: T2, base_id: B, name: 'Clientes', fields: structuredClone(campos2), role: 'owner' },
    ] as unknown as BasesTable[],
    registros: [
      reg(R1, T1, { nom: 'Pan', imp: 1, est: 'Nuevo' }, { cli: ['c1'] }),
      reg('r2', T1, { nom: 'Sal', imp: 2, est: 'Hecho' }),
      reg('r3', T1, { nom: 'Té', imp: 3, est: 'Nuevo' }),
      reg('c1', T2, { cn: 'Ana' }),
    ],
    vistas: [
      {
        id: 'v1',
        table_id: T1,
        name: 'Por estado',
        kind: 'grid',
        config: { group_by: 'est' },
        created_by: 'x',
      },
    ] as unknown as BasesView[],
    pedidas: [],
    referidos: new Set(),
    cerrados: new Set(),
  };
}

function atender(
  metodo: string,
  camino: string,
  q: URLSearchParams,
  cuerpo: Record<string, never>,
) {
  const x = camino.split('/').slice(1);
  const mal = (estado: number, code = 'x') => ({ estado, json: { error: { code } } });
  const bien = (json: unknown = null) => ({ estado: json === null ? 204 : 200, json });
  const registro = s.registros.find((r) => r.id === x[1]);
  const c = cuerpo as unknown as Record<string, unknown>;
  switch (`${metodo} ${x[0]}/${x[2] ?? ''}`) {
    case 'GET bases/':
      return bien({ id: B, name: 'Mi base', role: 'owner', owner_sub: 'yo' });
    case 'GET bases/tables':
      return bien(s.tablas);
    case 'POST bases/tables': {
      const nueva = { id: nuevoId(), base_id: B, name: c.name, fields: [], role: 'owner' };
      s.tablas.push(nueva as unknown as BasesTable);
      return bien(nueva);
    }
    case 'POST tables/fields': {
      const tabla = s.tablas.find((y) => y.id === x[1])!;
      const f = { ...c, id: nuevoId(), table_id: x[1], position: tabla.fields.length };
      tabla.fields.push(f as unknown as BasesField);
      return bien(f);
    }
    case 'PUT tables/field-order':
      return bien();
    case 'GET tables/records': {
      const rs = s.registros.filter((r) => r.table_id === x[1]);
      return bien({
        fields: s.tablas.find((y) => y.id === x[1])!.fields,
        records: rs,
        role: 'owner',
      });
    }
    case 'POST tables/records': {
      const r = { id: nuevoId(), table_id: x[1], rev: 1, data: c.data ?? {}, links: c.links ?? {} };
      s.registros.push(r as unknown as BasesRecord);
      return bien(r);
    }
    case 'GET tables/views':
      return bien(s.vistas.filter((v) => v.table_id === x[1]));
    case 'POST tables/views': {
      const v = { ...c, id: nuevoId(), table_id: x[1] };
      s.vistas.push(v as unknown as BasesView);
      return bien(v);
    }
    case 'GET records/':
      return registro ? bien(registro) : mal(404);
    case 'DELETE records/':
      if (s.referidos.has(x[1]!)) return mal(409, 'referenced');
      s.registros = s.registros.filter((r) => r.id !== x[1]);
      return bien();
    case 'PUT records/cells': {
      if (!registro) return mal(404);
      if (s.cerrados.has(x[1]!)) return mal(422, 'invalid');
      const [hay, viene] = c.links
        ? [registro.links[x[3]!] ?? [], c.links]
        : [registro.data[x[3]!] ?? null, c.value];
      const es = (v: unknown): boolean => JSON.stringify(v) === JSON.stringify(hay);
      if (q.get('on_conflict') === 'reject' && !es(c.expected) && !es(viene))
        return bien({ conflict: true, rejected: true, record: structuredClone(registro) });
      if (c.links) registro.links = { ...registro.links, [x[3]!]: c.links as string[] };
      else registro.data = { ...registro.data, [x[3]!]: c.value as never };
      return bien({ conflict: false, record: structuredClone(registro) });
    }
    default:
      return q.has('nunca') ? mal(500) : bien([]);
  }
}

const fetchDePega = async (entrada: RequestInfo | URL, init?: RequestInit): Promise<Response> => {
  const url = new URL(entrada instanceof Request ? entrada.url : String(entrada), location.href);
  const metodo = (init?.method ?? 'GET').toUpperCase();
  const camino = url.pathname.replace(/^.*?\/api(?=\/)/, '');
  if (metodo !== 'GET' && !camino.endsWith('/presence'))
    s.pedidas.push(`${metodo} ${camino} ${typeof init?.body === 'string' ? init.body : ''}`.trim());
  const cuerpo = typeof init?.body === 'string' ? JSON.parse(init.body) : {};
  const r = atender(metodo, camino, url.searchParams, cuerpo);
  return new Response(r.json === null ? null : JSON.stringify(structuredClone(r.json)), {
    status: r.estado,
    headers: { 'content-type': 'application/json' },
  });
};

let flujo: FlujoDePega;
class FlujoDePega {
  private oyentes = new Map<string, (e: Event) => void>();
  constructor(url: string) {
    // El marco abre los suyos (avisos): aquí se habla por el de la base.
    // eslint-disable-next-line @typescript-eslint/no-this-alias
    if (url.includes('/events?')) flujo = this;
  }
  addEventListener(tipo: string, f: (e: Event) => void): void {
    this.oyentes.set(tipo, f);
  }
  close(): void {}
  emitir(tipo: string, datos: unknown): void {
    this.oyentes.get(tipo)?.(new MessageEvent(tipo, { data: JSON.stringify(datos) }));
  }
}

let registrado = false;
const real = { fetch: globalThis.fetch, es: globalThis.EventSource };
// Se importa después de tener DOM: la isla mira `window` al cargar.
let BaseApp: typeof Isla.BaseApp;
beforeAll(async () => {
  if (typeof document === 'undefined') {
    GlobalRegistrator.register({ url: 'https://sytue.test/bases/base/x' });
    registrado = true;
  }
  globalThis.EventSource = FlujoDePega as unknown as typeof EventSource;
  ({ BaseApp } = await import('./BaseApp.js'));
});
afterAll(async () => {
  globalThis.EventSource = real.es;
  // Preact vacía sus efectos con un temporizador del DOM. Quitarlo con uno pendiente lo
  // cancela, y la cola ya no se vuelve a programar: los efectos de la prueba siguiente que
  // monte una isla en este proceso (InformesApp) no corren nunca.
  await espera(100);
  if (registrado) await GlobalRegistrator.unregister();
  globalThis.fetch = real.fetch;
});

let host: HTMLElement;
beforeEach(() => {
  empezarServicio();
  localStorage.clear();
  globalThis.fetch = fetchDePega as typeof fetch;
  host = document.createElement('div');
  document.body.appendChild(host);
});
afterEach(() => {
  render(null, host);
  host.remove();
  history.replaceState(null, '', '/bases/base/x');
});

const espera = (ms = 0): Promise<void> => new Promise((ok) => setTimeout(ok, ms));
/** Espera a que algo se cumpla: lo que hay en pantalla depende de varias peticiones. */
async function hasta(que: string, cumple: () => unknown): Promise<void> {
  // Por reloj y con margen: con la máquina cargada, 100 vueltas se quedaban cortas.
  for (const limite = Date.now() + 10_000; Date.now() < limite; await espera(5)) {
    if (cumple()) return;
  }
  throw new Error(`no llega: ${que}\n${document.body.textContent?.slice(0, 900)}`);
}
const celda = (fila: number, col: number): HTMLElement =>
  host.querySelector<HTMLElement>(`[data-fila="${fila}"][data-col="${col}"]`)!;
const conTexto = (texto: string, dentro = 'button, [role=menuitem]'): HTMLElement | undefined =>
  Array.from(document.querySelectorAll<HTMLElement>(dentro)).find(
    (b) => b.textContent?.trim() === texto || b.getAttribute('aria-label') === texto,
  );
async function pulsar(texto: string): Promise<void> {
  await hasta(`el botón «${texto}»`, () => conTexto(texto));
  conTexto(texto)!.click();
  await espera();
}
const tecla = (el: EventTarget, key: string, extra: KeyboardEventInit = {}): void => {
  el.dispatchEvent(
    new KeyboardEvent('keydown', { key, bubbles: true, cancelable: true, ...extra }),
  );
};

async function abrir(): Promise<void> {
  render(
    <BaseApp
      baseId={B}
      locale="es"
      user={{ id: 'yo', name: 'Yo', email: 'yo@sytue.test' } as never}
      hubBaseUrl="https://sytue.test"
    />,
    host,
  );
}
async function abrirPedidos(): Promise<void> {
  await abrir();
  await hasta('la rejilla', () => celda(2, 0)?.textContent === 'Té');
}

test('vaciar un rango y deshacerlo escribe lo de antes; rehacer, otra vez', async () => {
  await abrirPedidos();
  celda(0, 0).focus();
  await espera();
  tecla(celda(0, 0), 'ArrowDown', { shiftKey: true });
  await hasta('el rango', () => host.textContent!.includes(t('grid.rangeCount', { n: 2 })));
  tecla(celda(1, 0), 'Delete');
  await hasta('las dos vacías', () => s.registros[1]!.data.nom === null);
  expect(s.registros[0]!.data.nom).toBeNull();

  await hasta(
    'deshacer encendido',
    () => !(conTexto(t('history.undo')) as HTMLButtonElement).disabled,
  );
  tecla(window, 'z', { ctrlKey: true });
  await hasta('lo de antes', () => s.registros[0]!.data.nom === 'Pan');
  await hasta('la otra también', () => s.registros[1]!.data.nom === 'Sal');
  await hasta(
    'rehacer encendido',
    () => !(conTexto(t('history.redo')) as HTMLButtonElement).disabled,
  );
  tecla(window, 'y', { ctrlKey: true });
  await hasta('vacías otra vez', () => s.registros[1]!.data.nom === null);
});

test('deshacer no se lleva lo que otra persona escribió después', async () => {
  await abrirPedidos();
  celda(0, 0).focus();
  tecla(celda(0, 0), 'Delete');
  await hasta('la celda vacía', () => s.registros[0]!.data.nom === null);
  await hasta(
    'deshacer encendido',
    () => !(conTexto(t('history.undo')) as HTMLButtonElement).disabled,
  );
  // Otra persona escribe en ella, y la página se entera por el flujo de cambios.
  s.registros[0]!.data = { ...s.registros[0]!.data, nom: 'De otra' };
  flujo.emitir('change', { action: 'record.update', table_id: T1, record_id: R1 });
  await hasta('lo de la otra persona', () => celda(0, 0)?.textContent === 'De otra');
  tecla(window, 'z', { ctrlKey: true });
  await hasta('el aviso', () => host.textContent!.includes(t('history.skipped', { n: 1 })));
  expect(s.registros[0]!.data.nom).toBe('De otra');
});

test('tampoco si la página aún no se ha enterado de lo que escribió', async () => {
  await abrirPedidos();
  celda(0, 0).focus();
  tecla(celda(0, 0), 'Delete');
  await hasta(
    'deshacer encendido',
    () => !(conTexto(t('history.undo')) as HTMLButtonElement).disabled,
  );
  s.registros[0]!.data = { ...s.registros[0]!.data, nom: 'De otra' }; // sin aviso del flujo
  tecla(window, 'z', { ctrlKey: true });
  await hasta('el aviso', () => host.textContent!.includes(t('history.skipped', { n: 1 })));
  expect(s.registros[0]!.data.nom).toBe('De otra');
  await hasta('lo que hay de verdad en la celda', () => celda(0, 0)?.textContent === 'De otra');
});

test('ni si cambia entre leerla y escribirla', async () => {
  await abrirPedidos();
  celda(0, 0).focus();
  tecla(celda(0, 0), 'Delete');
  await hasta('deshacer encendido', seDeshace);
  globalThis.fetch = (async (e: RequestInfo | URL, i?: RequestInit) => {
    const res = await fetchDePega(e, i);
    if (String(e).endsWith(`/records/${R1}`))
      s.registros[0]!.data = { ...s.registros[0]!.data, nom: 'De otra' };
    return res;
  }) as typeof fetch;
  tecla(window, 'z', { ctrlKey: true });
  await hasta('el aviso', () => host.textContent!.includes(t('history.skipped', { n: 1 })));
  expect(s.registros[0]!.data.nom).toBe('De otra');
  expect(pregunta()).toBe('');
});

/** Abre el editor de una celda y escribe en él, sin confirmar. */
async function escribirEn(fila: number, col: number, texto: string): Promise<HTMLInputElement> {
  celda(fila, col).focus();
  tecla(celda(fila, col), 'Enter');
  await hasta('el editor', () => celda(fila, col).querySelector('input'));
  const editor = celda(fila, col).querySelector('input')!;
  editor.value = texto;
  editor.dispatchEvent(new Event('input', { bubbles: true }));
  await espera();
  return editor;
}
/** Otra persona escribe en el primer registro, y la página se entera. */
async function escribeOtra(data: BasesRecord['data'], seVe: () => unknown): Promise<void> {
  s.registros[0]!.data = { ...s.registros[0]!.data, ...data };
  flujo.emitir('change', { action: 'record.update', table_id: T1, record_id: R1 });
  await hasta('lo de la otra persona', seVe);
}
const pregunta = (): string =>
  Array.from(document.querySelectorAll('[role=dialog]')).at(-1)?.textContent ?? '';
const seDeshace = (): boolean =>
  !(conTexto(t('history.undo')) as HTMLButtonElement | undefined)?.disabled;

test('la misma celda no se pisa: se ven las dos versiones y la mía se escribe si la elijo', async () => {
  await abrirPedidos();
  const editor = await escribirEn(0, 0, 'Mío');
  // Mientras se escribe llegan lo de otra persona y un cambio en otra celda del registro.
  await escribeOtra({ nom: 'De otra', imp: 7 }, () => celda(0, 1).textContent === '7');
  expect(editor.isConnected && editor.value).toBe('Mío');
  tecla(editor, 'Enter');
  await hasta('la pregunta', () => pregunta().includes(t('conflict.title')));
  expect(pregunta()).toContain(`${t('conflict.theirs')}De otra${t('conflict.mine')}Mío`);
  expect(pregunta()).toContain('De otra · Nombre');
  expect(s.registros[0]!.data.nom).toBe('De otra');

  // Vuelve a cambiar antes de contestar: se vuelve a preguntar con lo de ahora.
  s.registros[0]!.data = { ...s.registros[0]!.data, nom: 'De otra más' };
  await pulsar(t('conflict.keepMine'));
  await hasta('la segunda pregunta', () => pregunta().includes('De otra más'));
  expect(s.registros[0]!.data.nom).toBe('De otra más');
  await pulsar(t('conflict.keepMine'));
  await hasta('lo mío', () => s.registros[0]!.data.nom === 'Mío');
  await hasta('sin pregunta', () => pregunta() === '');
  // Deshacer devuelve lo de la otra persona, no lo que yo veía.
  await hasta('deshacer encendido', seDeshace);
  tecla(window, 'z', { ctrlKey: true });
  await hasta('lo suyo', () => s.registros[0]!.data.nom === 'De otra más');
  expect(s.registros[0]!.data.imp).toBe(7);
});

test('quedarse con la otra no escribe nada, y deshacer trae la mía', async () => {
  await abrirPedidos();
  const editor = await escribirEn(0, 0, 'Mío');
  s.registros[0]!.data = { ...s.registros[0]!.data, nom: null }; // sin aviso del flujo
  tecla(editor, 'Enter');
  await hasta('la pregunta', () => pregunta().includes(t('conflict.title')));
  expect(pregunta()).toContain(t('conflict.theirs') + t('conflict.empty'));
  const escritas = s.pedidas.length;
  await pulsar(t('conflict.keepTheirs'));
  await hasta('sin pregunta', () => pregunta() === '');
  expect(s.pedidas.length).toBe(escritas);
  await hasta('deshacer encendido', seDeshace);
  tecla(window, 'z', { ctrlKey: true });
  await hasta('lo mío', () => s.registros[0]!.data.nom === 'Mío');
});

test('otra celda del mismo registro, o la misma dos veces seguidas, no preguntan', async () => {
  await abrirPedidos();
  const uno = await escribirEn(0, 0, 'Uno');
  await escribeOtra({ imp: 7 }, () => celda(0, 1).textContent === '7');
  // La respuesta de lo primero tarda, y llega cuando ya se está escribiendo lo segundo.
  let soltar = (): void => undefined;
  const suelta = new Promise<void>((ok) => (soltar = ok));
  globalThis.fetch = (async (e: RequestInfo | URL, i?: RequestInit) => {
    const res = await fetchDePega(e, i);
    if (i?.method === 'PUT' && String(e).includes('/cells/')) await suelta;
    return res;
  }) as typeof fetch;
  tecla(uno, 'Enter');
  await hasta('lo primero', () => s.registros[0]!.data.nom === 'Uno');
  const dos = await escribirEn(0, 0, 'Dos');
  globalThis.fetch = fetchDePega as typeof fetch;
  soltar();
  await espera(20);
  tecla(dos, 'Enter');
  await hasta('lo segundo', () => s.registros[0]!.data.nom === 'Dos');
  expect(pregunta()).toBe('');
  expect(s.registros[0]!.data.imp).toBe(7);
});

test('un rango que choca pregunta una vez, por todas las celdas', async () => {
  await abrirPedidos();
  celda(0, 0).focus();
  await espera();
  tecla(celda(0, 0), 'ArrowDown', { shiftKey: true });
  await hasta('dos celdas', () => host.textContent!.includes(t('grid.rangeCount', { n: 2 })));
  tecla(celda(1, 0), 'ArrowDown', { shiftKey: true });
  await hasta('el rango', () => host.textContent!.includes(t('grid.rangeCount', { n: 3 })));
  for (const i of [0, 1])
    s.registros[i]!.data = { ...s.registros[i]!.data, nom: `De otra ${i + 1}` };
  tecla(celda(2, 0), 'Delete');
  await hasta('la pregunta', () => pregunta().includes(t('conflict.titleMany', { n: 2 })));
  expect(pregunta()).toContain('De otra 1');
  expect(pregunta()).toContain('De otra 2');
  expect(s.registros.slice(0, 3).map((r) => r.data.nom)).toEqual(['De otra 1', 'De otra 2', null]);
  await pulsar(t('conflict.keepMine'));
  await hasta('vacías', () => s.registros.slice(0, 3).every((r) => r.data.nom === null));
});

test('la ficha que abre un registro enlazado tampoco pisa lo que llegó después', async () => {
  history.replaceState(null, '', `/bases/base/${B}?table=${T1}&record=${R1}&open=record`);
  await abrir();
  await hasta('la rejilla', () => celda(0, 0)?.textContent === 'Pan');
  const nombre = (): HTMLInputElement =>
    document.querySelector<HTMLInputElement>('[role=dialog] input[type=text]')!;
  await hasta('la ficha', nombre);
  nombre().value = 'Mío';
  nombre().dispatchEvent(new Event('input', { bubbles: true }));
  await espera();
  await escribeOtra({ nom: 'De otra' }, () => celda(0, 0).textContent === 'De otra');
  await pulsar(t('record.openLinked', { name: 'Ana' }));
  await hasta('la pregunta', () => pregunta().includes(t('conflict.title')));
  expect(s.registros[0]!.data.nom).toBe('De otra');
  await pulsar(t('conflict.keepMine'));
  await hasta('la ficha de Ana', () => pregunta().includes('Clientes · Ana'));
  expect(s.registros[0]!.data.nom).toBe('Mío');
});

test('al cambiar de tabla la historia empieza de cero', async () => {
  await abrirPedidos();
  celda(0, 0).focus();
  tecla(celda(0, 0), 'Delete');
  await hasta(
    'deshacer encendido',
    () => !(conTexto(t('history.undo')) as HTMLButtonElement).disabled,
  );
  await pulsar('Clientes');
  await hasta('Clientes', () => celda(0, 0)?.textContent === 'Ana');
  expect((conTexto(t('history.undo')) as HTMLButtonElement).disabled).toBe(true);
});

test('borrar varias pregunta, dice cuántas no salieron y las deja marcadas', async () => {
  s.referidos.add('r2');
  await abrirPedidos();
  (host.querySelector(`[aria-label="${t('grid.selectAll')}"]`) as HTMLInputElement).click();
  await hasta('la barra', () => host.textContent!.includes(t('batch.selected', { n: 3 })));
  await pulsar(t('common.delete'));
  await hasta('la pregunta', () =>
    document.body.textContent!.includes(t('batch.deleteConfirm', { n: 3 })),
  );
  expect(s.pedidas).toEqual([]);
  const si = Array.from(
    document.querySelectorAll<HTMLElement>(
      '[role=alertdialog] button, dialog button, [role=dialog] button',
    ),
  )
    .filter((b) => b.textContent?.trim() === t('common.delete'))
    .at(-1)!;
  si.click();
  await hasta('el balance', () =>
    host.textContent!.includes(t('batch.result', { done: 2, failed: 1, left: 0 })),
  );
  expect(s.registros.filter((r) => r.table_id === T1).map((r) => r.id)).toEqual(['r2']);
  expect(host.textContent).toContain(t('batch.selected', { n: 1 }));
});

test('se vuelve a la última tabla y vista, y sus grupos se pliegan', async () => {
  localStorage.setItem(
    `sytue.bases.yo.base.${B}`,
    JSON.stringify({ tabla: T1, vistas: { [T1]: 'v1' } }),
  );
  await abrir();
  await hasta('los grupos', () => host.querySelectorAll('[data-grupo]').length === 2);
  // Agrupadas, las filas se leen por grupo: Pan y Té son «Nuevo»; Sal, «Hecho».
  expect([0, 1, 2].map((f) => celda(f, 0).textContent)).toEqual(['Pan', 'Té', 'Sal']);
  host.querySelector<HTMLElement>('[data-grupo="Nuevo"] button')!.click();
  await hasta('plegado', () => celda(0, 0)?.textContent === 'Sal');
  expect(JSON.parse(localStorage.getItem(`sytue.bases.yo.tabla.${T1}`)!).plegadas).toEqual({
    v1: ['Nuevo'],
  });
});

test('el enlace copiado abre la ficha, y desde ella el registro enlazado', async () => {
  history.replaceState(null, '', `/bases/base/${B}?table=${T1}&record=${R1}&open=record`);
  await abrir();
  await hasta('la ficha', () =>
    document.querySelector('[role=dialog]')?.textContent?.includes('Importe'),
  );
  // La ficha llega antes que la rejilla: guardarla sin tocar nada no escribe nada.
  await pulsar(t('record.openLinked', { name: 'Ana' }));
  expect(s.pedidas).toEqual([]);
  await hasta('la ficha de Ana', () =>
    document.querySelector('[role=dialog]')?.textContent?.includes('Clientes · Ana'),
  );

  // Si no se puede guardar, se dice en su ficha y lo escrito sigue ahí.
  const nombre = (): HTMLInputElement =>
    document.querySelector<HTMLInputElement>('[role=dialog] input[type=text]')!;
  nombre().value = 'Ana María';
  nombre().dispatchEvent(new Event('input', { bubbles: true }));
  await espera();
  s.cerrados.add('c1');
  await pulsar(t('common.save'));
  await hasta('el fallo', () => document.querySelector('[role=dialog] [role=alert]'));
  expect(nombre().value).toBe('Ana María');
  s.cerrados.clear();
  await pulsar(t('common.save'));
  await hasta('la ficha de antes, con el nombre nuevo', () =>
    conTexto(t('record.openLinked', { name: 'Ana María' })),
  );
  expect(s.registros.find((x) => x.id === 'c1')!.data.cn).toBe('Ana María');
});

test('duplicar una tabla la deja abierta, con su fórmula, su vista y sus registros', async () => {
  await abrirPedidos();
  await pulsar(`${t('actions.more')} · Pedidos`);
  await pulsar(t('table.duplicate'));
  await hasta('el diálogo', () => document.querySelector('[role=dialog] form, dialog form'));
  const con = Array.from(
    document.querySelectorAll<HTMLInputElement>('[role=dialog] input[type=checkbox]'),
  )[0]!;
  if (!con.checked) con.click();
  await espera();
  document
    .querySelector('[role=dialog] form')!
    .dispatchEvent(new Event('submit', { bubbles: true, cancelable: true }));
  await hasta('la copia', () => s.registros.length === 7);
  const copia = s.tablas.at(-1)!;
  const por = (nombre: string): BasesField => copia.fields.find((f) => f.name === nombre)!;
  expect(por('Doble').formula).toBe(`{${por('Importe').id}} * 2`);
  expect(s.vistas.at(-1)!.config).toEqual({ group_by: por('Estado').id });
  expect(s.registros.at(-3)).toMatchObject({
    table_id: copia.id,
    data: { [por('Nombre').id]: 'Pan', [por('Importe').id]: 1 },
    links: { [por('Cliente').id]: ['c1'] },
  });
  await hasta('la copia abierta', () =>
    host.querySelector('[aria-selected=true]')?.textContent?.includes(copia.name),
  );
});
