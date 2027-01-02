/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El panel de acciones: que enseñe lo que haría cada una sin que nada se pueda abrir, que quite
 * justo lo elegido y que vuelva a leer cuando la lista ya no vale.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, beforeEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import { docsT } from '../i18n';
import {
  ErrorPDF,
  type AccionDelDocumento,
  type AccionesDelDocumento,
  type Contenido,
} from './api';
import type { FuentePdf } from './fuente';
import { PanelDeAcciones } from './PanelDeAcciones';

if (typeof document === 'undefined') GlobalRegistrator.register();

const t = docsT('es');
const doc = () =>
  ({
    total: 9,
    paginas: Array.from({ length: 9 }, (_, i) => ({ numero: i + 1 })),
  }) as unknown as Contenido;
const accion = (id: string, con: Partial<AccionDelDocumento> = {}): AccionDelDocumento => ({
  id,
  tipo: 'JavaScript',
  donde: 'documento',
  evento: 'pulsar',
  pagina: -1,
  ...con,
});
const alAbrir = accion('uno', {
  nombre: 'inicio',
  evento: 'abrir',
  sola: true,
  codigo: 'app.launchURL("http://a.example");\n<b>\\u202e</b>',
  recortado: true,
  hace: ['fuera', 'cambia', 'algo-nuevo'],
});
const enlace = accion('dos', {
  tipo: 'URI',
  donde: 'enlace',
  pagina: 2,
  rect: [10, 20, 110, 90],
  adonde: 'javascript:alert(1)//http://b.example/' + 'x'.repeat(60),
  hace: ['fuera'],
});
const total = accion('tres', {
  donde: 'campo',
  nombre: 'total',
  evento: 'calcular',
  pagina: 0,
  rect: [0, 0, 9, 9],
  codigo: 'AFSimple_Calculate("SUM", "a");',
  entendida: true,
});
const raras = [
  accion('cuatro', { tipo: 'Launch', adonde: 'cmd.exe', hace: ['programa'] }),
  accion('cinco', { tipo: 'Inventada', donde: 'marcador', nombre: 'Uno', evento: 'nunca-visto' }),
  accion('seis', { tipo: '', donde: 'xfa', nombre: 'f.g', evento: 'validar' }),
  accion('siete', { tipo: 'SubmitForm', donde: 'comentario', pagina: 8 }),
];
const lista = (
  acciones: AccionDelDocumento[],
  con: Partial<AccionesDelDocumento> = {},
): AccionesDelDocumento => ({ acciones, total: acciones.length, saltos: 0, ...con });

let contesta: () => Promise<AccionesDelDocumento>;
let leidas: (string | undefined)[];
let vistos: (string | null)[];
let mandado: Record<string, unknown>[];
let falla: ErrorPDF | null;
let host: HTMLDivElement;

const fuente = {
  acciones: (clave?: string) => {
    leidas.push(clave);
    return contesta();
  },
} as unknown as FuentePdf;

const esperar = () => act(async () => void (await new Promise((r) => setTimeout(r, 10))));
const pintar = async (contenido = doc(), trabajando = false) => {
  await act(() => {
    render(
      <PanelDeAcciones
        fuente={fuente}
        clave="secreta"
        contenido={contenido}
        onVer={(s) => vistos.push(s && `${s.pagina} ${s.rect?.join() ?? ''}`)}
        onAplicar={async (cuerpo, _mensaje, alFallar) => {
          mandado.push(cuerpo);
          if (falla) alFallar?.(falla);
          return !falla;
        }}
        trabajando={trabajando}
        t={t}
      />,
      host,
    );
  });
  await esperar();
};
const estado = () => host.querySelector('[role="status"]')!.textContent;
const boton = (rotulo: string) =>
  [...document.querySelectorAll('button')].find((b) => b.textContent === rotulo)!;
const pulsar = async (b: HTMLElement) => {
  await act(() => b.click());
  await esperar();
};
const casilla = (nombre: string) =>
  [...host.querySelectorAll<HTMLInputElement>('input[type="checkbox"]')].find(
    (c) => c.getAttribute('aria-label') === nombre,
  )!;
const grupos = () =>
  [...host.querySelectorAll('details')].filter((d) => !d.parentElement!.closest('details'));
const fila = (nombre: string) => casilla(nombre).closest('li')!;
const elegidas = (n: number) => t('pdf.actions.doc.remove', { n });
const TODO_JS = t('pdf.actions.doc.removeJs');
const DEL_ENLACE = 'Abrir una web o un correo · Enlace · Página 3 · Al pulsarlo';
const DEL_TOTAL = 'JavaScript · Campo · total · Página 1 · Al calcular';

beforeEach(() => {
  contesta = () => Promise.resolve(lista([total, enlace, alAbrir, ...raras]));
  [leidas, vistos, mandado, falla] = [[], [], [], null];
  host = document.createElement('div');
  document.body.append(host);
});
afterEach(async () => {
  await act(() => render(null, host));
  host.remove();
});

test('dice cuántas hay y las agrupa, y primero las que se hacen solas', async () => {
  await pintar();
  expect(leidas).toEqual(['secreta']);
  expect(estado()).toBe('Acciones: 7. Se hacen solas: 1.');
  expect(grupos().map((g) => g.querySelector('summary')!.textContent)).toEqual([
    `${t('pdf.actions.doc.group.auto')}1`,
    `${t('pdf.actions.doc.group.scripts')}1`,
    `${t('pdf.actions.doc.group.web')}1`,
    `${t('pdf.actions.doc.group.forms')}1`,
    `${t('pdf.actions.doc.group.files')}1`,
    `${t('pdf.actions.doc.group.other')}2`,
  ]);
  const filas = [...host.querySelectorAll('li input')].map((c) => c.getAttribute('aria-label'));
  expect(filas).toEqual([
    'JavaScript · Documento · inicio · Al abrir el documento',
    DEL_TOTAL,
    DEL_ENLACE,
    'Enviar el formulario · Comentario · Página 9 · Al pulsarlo',
    'Abrir un programa o un fichero · Documento · Al pulsarlo',
    'Inventada · Marcador · Uno · En otro momento',
    'Otra cosa · XFA · f.g · Al comprobar lo escrito',
  ]);
});

test('el código y la dirección se ven tal cual, y no hay nada que abrir', async () => {
  await pintar();
  const codigo = host.querySelector('pre')!;
  expect(codigo.textContent).toBe(alAbrir.codigo!);
  expect([codigo.getAttribute('dir'), codigo.children.length]).toEqual(['ltr', 0]);
  const suya = codigo.closest('li')!;
  expect(suya.textContent).toContain(t('pdf.actions.doc.cut'));
  // Lo que no se conoce no se enseña con su código.
  expect(suya.textContent).toContain(
    t('pdf.actions.doc.does.web') + t('pdf.actions.doc.does.change') + t('scripts.code'),
  );
  const direccion = fila(DEL_ENLACE).querySelector('p[dir="ltr"]')!;
  expect(direccion.textContent).toBe(enlace.adonde!);
  expect(host.querySelectorAll('a, iframe, b, script, [href], [src]')).toHaveLength(0);
  expect(fila(DEL_TOTAL).textContent).toContain(t('pdf.actions.doc.understood'));
  expect(fila(DEL_TOTAL).textContent).not.toContain(t('pdf.actions.doc.cut'));
  expect(suya.textContent).not.toContain(t('pdf.actions.doc.understood'));
});

test('el código se copia, y si no se deja, se dice', async () => {
  await pintar();
  const antes = navigator.clipboard;
  const poner = (writeText: (x: string) => Promise<void>) =>
    Object.defineProperty(navigator, 'clipboard', { value: { writeText }, configurable: true });
  try {
    let copiado = '';
    poner(async (x) => void (copiado = x));
    const copiar = host.querySelector('pre')!.closest('details')!.querySelector('button')!;
    const dice = () => copiar.parentElement!.querySelector('[role="status"]')!.textContent;
    await pulsar(copiar);
    expect([copiado, dice()]).toEqual([alAbrir.codigo!, t('share.copied')]);
    poner(() => Promise.reject(new Error('no')));
    await pulsar(copiar);
    expect(dice()).toBe(t('sheet.msg.clipboardDenied'));
  } finally {
    Object.defineProperty(navigator, 'clipboard', { value: antes, configurable: true });
  }
});

test('lleva a la página la que tiene sitio en ella, y al irse deja de señalarla', async () => {
  await pintar();
  const ver = (nombre: string) =>
    [...fila(nombre).querySelectorAll('button')].find(
      (b) => b.textContent === t('pdf.view.reflow.onPage'),
    );
  expect(ver('JavaScript · Documento · inicio · Al abrir el documento')).toBeUndefined();
  expect(ver('Enviar el formulario · Comentario · Página 9 · Al pulsarlo')).toBeUndefined();
  vistos.length = 0;
  await pulsar(ver(DEL_ENLACE)!);
  expect(ver(DEL_ENLACE)!.getAttribute('aria-pressed')).toBe('true');
  expect(ver(DEL_TOTAL)!.getAttribute('aria-pressed')).toBe('false');
  expect(ver(DEL_ENLACE)!.getAttribute('aria-label')).toBe(
    `${t('pdf.view.reflow.onPage')}: ${DEL_ENLACE}`,
  );
  await act(() => render(null, host));
  expect(vistos).toEqual(['2 10,20,110,90', null]);
});

test('quita las elegidas, una a una o un grupo entero', async () => {
  await pintar();
  expect(boton(elegidas(0)).disabled).toBe(true);
  await pulsar(casilla(DEL_ENLACE));
  const otras = casilla(`${t('pdf.actions.doc.pick')}: ${t('pdf.actions.doc.group.other')}`);
  await pulsar(otras);
  expect(otras.checked).toBe(true);
  await pulsar(casilla('Inventada · Marcador · Uno · En otro momento'));
  expect(otras.checked).toBe(false);
  await pulsar(boton(elegidas(2)));
  expect(mandado).toEqual([{ op: 'quitar-acciones', datos: { ids: ['dos', 'seis'] } }]);
  // El documento es otro: la lista se lee de nuevo y no hay nada elegido.
  contesta = () => Promise.resolve(lista([enlace]));
  await pintar(doc());
  expect(leidas).toHaveLength(2);
  expect(casilla(DEL_ENLACE).checked).toBe(false);
  expect(boton(elegidas(0)).disabled).toBe(true);
  expect(boton(TODO_JS)).toBeUndefined();
});

test('antes de quitar lo que usa el formulario se avisa', async () => {
  await pintar();
  const confirm = window.confirm;
  const preguntas: string[] = [];
  let si = false;
  window.confirm = (m) => (preguntas.push(m!), si);
  try {
    await pulsar(boton(TODO_JS));
    expect([preguntas, mandado]).toEqual([[t('pdf.actions.doc.understood.confirm')], []]);
    si = true;
    await pulsar(boton(TODO_JS));
    expect(mandado).toEqual([{ op: 'quitar-acciones', datos: { tipos: ['JavaScript'] } }]);
    // Las demás no preguntan.
    await pulsar(casilla(DEL_ENLACE));
    await pulsar(boton(elegidas(1)));
    expect([preguntas.length, mandado.length]).toEqual([2, 2]);
  } finally {
    window.confirm = confirm;
  }
});

test('si el documento ha cambiado, la lista se vuelve a leer; con otro fallo, no', async () => {
  await pintar();
  await pulsar(casilla(DEL_ENLACE));
  falla = new ErrorPDF('x', 'pdf_failed', 500);
  await pulsar(boton(elegidas(1)));
  expect([leidas.length, casilla(DEL_ENLACE).checked]).toEqual([1, true]);
  falla = new ErrorPDF('x', 'pdf_actions_changed', 409);
  await pulsar(boton(elegidas(1)));
  expect([leidas.length, casilla(DEL_ENLACE).checked]).toEqual([2, false]);
});

test('sin ninguna se dice, y cuántos saltos hay', async () => {
  contesta = () => Promise.resolve(lista([]));
  await pintar();
  expect(estado()).toBe(t('pdf.actions.doc.empty'));
  expect(host.querySelectorAll('button, details')).toHaveLength(0);
  contesta = () => Promise.resolve(lista([], { saltos: 4 }));
  await pintar(doc());
  expect(estado()).toBe(t('pdf.actions.doc.empty') + t('pdf.actions.doc.jumps', { n: 4 }));
});

test('un grupo de muchas va plegado y se enseña por partes', async () => {
  const muchas = (n: number) =>
    Array.from({ length: n }, (_, i) => accion(`m${i}`, { nombre: `g${i}` }));
  contesta = () => Promise.resolve(lista(muchas(20)));
  await pintar();
  expect(host.querySelectorAll('li')).toHaveLength(20);
  await act(() => render(null, host));
  contesta = () => Promise.resolve(lista(muchas(230), { total: 6000 }));
  await pintar();
  expect(host.textContent).toContain(t('pdf.actions.doc.limit', { n: 230, total: 6000 }));
  const [grupo] = grupos();
  expect([grupo!.open, host.querySelectorAll('li').length]).toEqual([false, 0]);
  await act(() => {
    grupo!.open = true;
    grupo!.dispatchEvent(new Event('toggle'));
  });
  expect(host.querySelectorAll('li')).toHaveLength(100);
  await pulsar(boton(t('pdf.actions.doc.more', { n: 100 })));
  await pulsar(boton(t('pdf.actions.doc.more', { n: 30 })));
  expect(host.querySelectorAll('li')).toHaveLength(230);
  expect(boton(t('pdf.actions.doc.more', { n: 0 }))).toBeUndefined();
  // Elegir el grupo elige también las que no se veían.
  await pulsar(casilla(`${t('pdf.actions.doc.pick')}: ${t('pdf.actions.doc.group.scripts')}`));
  expect(boton(elegidas(230)).disabled).toBe(false);
});

test('si no se puede leer se dice, y se reintenta', async () => {
  contesta = () => Promise.reject(new ErrorPDF('x', 'pdf_unreadable', 422));
  await pintar();
  expect(host.querySelector('[role="alert"]')!.textContent).toContain(t('pdf.error.unreadable'));
  contesta = () => Promise.resolve(lista([enlace]));
  await pulsar(boton(t('pdf.retry')));
  expect(host.querySelector('[role="alert"]')).toBeNull();
  expect(casilla(DEL_ENLACE)).toBeDefined();
});

test('mientras se guarda no se quita nada más y el botón conserva el foco', async () => {
  await pintar(doc(), true);
  await pulsar(casilla(DEL_ENLACE));
  const quitarElegidas = boton(elegidas(1));
  const quitarJs = boton(TODO_JS);
  quitarJs.focus();
  expect([
    quitarElegidas.getAttribute('aria-disabled'),
    quitarJs.getAttribute('aria-disabled'),
    document.activeElement === quitarJs,
  ]).toEqual(['true', 'true', true]);
  await pulsar(quitarJs);
  expect(mandado).toEqual([]);
});

test('mientras se vuelve a leer no se quita nada, y lo que llega tarde no cuenta', async () => {
  await pintar();
  await pulsar(casilla(DEL_ENLACE));
  let tarde: (e: Error) => void = () => {};
  contesta = () => new Promise((_, no) => (tarde = no));
  await pintar(doc());
  expect([
    boton(elegidas(1)).getAttribute('aria-disabled'),
    boton(TODO_JS).getAttribute('aria-disabled'),
  ]).toEqual(['true', 'true']);
  await pulsar(boton(TODO_JS));
  expect(mandado).toEqual([]);
  contesta = () => Promise.resolve(lista([enlace]));
  await pintar(doc());
  await act(() => tarde(new ErrorPDF('x', 'pdf_unreadable', 422)));
  await esperar();
  expect(host.querySelector('[role="alert"]')).toBeNull();
  expect(casilla(DEL_ENLACE)).toBeDefined();
});
