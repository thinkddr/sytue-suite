/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las zonas por censurar con el visor montado: las que lleva el documento, su aspecto, guardarlas
 * en él y censurar.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, beforeEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { docsT } from '../i18n';
import type { Contenido, MarcaDeCensura } from './api';
import { zonaEn } from './Censura';
import { PdfApp } from './PdfApp';

if (typeof document === 'undefined') GlobalRegistrator.register();

const t = docsT('es');
const tick = (ms = 20): Promise<void> => new Promise((r) => setTimeout(r, ms));
async function hasta(cumple: () => unknown, que: string): Promise<void> {
  for (let i = 0; i < 300; i++) {
    if (cumple()) return;
    await tick(5);
  }
  throw new Error(`no llega: ${que}`);
}

const contenido = (marcas: MarcaDeCensura[]) =>
  ({
    paginas: [1, 2].map((numero) => ({
      numero,
      ancho: 600,
      alto: 800,
      rotacion: 0,
      caja: [0, 0, 600, 800],
    })),
    total: 2,
    anotaciones: marcas.map((m) => ({ pagina: m.pagina, tipo: 'Redact', rect: m.rect, texto: '' })),
    permisos: { Modificar: true, Copiar: true, Anotar: true, RellenarCampos: true },
    huella: {},
  }) as unknown as Contenido;

const ANA: MarcaDeCensura = {
  indice: 0,
  pagina: 0,
  rect: [100, 700, 200, 720],
  encima: { relleno: '#ffffff', texto: '(b)(6)', color: '#000000' },
  autor: 'Ana',
};
const OTRA: MarcaDeCensura = { indice: 1, pagina: 1, rect: [10, 10, 60, 30], autor: 'Eva' };

/** Lo que lleva el documento. */
let fichero: MarcaDeCensura[] = [];
let sinLeer = false;
let pedidos: Record<string, unknown>[] = [];
let montado: HTMLElement;
const fetchOriginal = globalThis.fetch;
const json = (cuerpo: unknown): Response =>
  new Response(JSON.stringify(cuerpo), { headers: { 'content-type': 'application/json' } });

beforeEach(() => {
  localStorage.clear();
  [fichero, sinLeer, pedidos] = [[], false, []];
  globalThis.fetch = (async (url: string, init?: RequestInit) => {
    const cuerpo = JSON.parse(String(init?.body ?? '{}')) as Record<string, unknown>;
    if (init?.body) pedidos.push(cuerpo);
    if (String(url).includes('pdf-firmas')) return json({ received: [], sent: [] });
    switch (cuerpo.op) {
      case 'contenido':
        return json(contenido(fichero));
      case 'censura-pendiente':
        return sinLeer ? new Response('{}', { status: 500 }) : json({ marcas: fichero });
      case 'guardar-censura':
        // Como quedan en el fichero: con su recuadro escrito.
        fichero = (cuerpo.datos as MarcaDeCensura[]).map((m, indice) => ({
          ...m,
          indice,
          encima: { relleno: '#000000', ...m.encima },
          autor: 'Ana',
        }));
        return json({ path: '/a.pdf' });
      case 'redactar':
        return json({ path: '/a (censurado).pdf', copia: true });
      case 'buscar-zonas':
        return json({
          coincidencias: [{ pagina: 0, zonas: [[10, 600, 60, 612]], texto: 'Ruiz' }],
        });
      case 'render':
        return json({ paginas: { 1: '<svg data-n="1"></svg>', 2: '<svg data-n="2"></svg>' } });
    }
    return json({ paginas: [] });
  }) as typeof fetch;
});

afterEach(() => {
  render(null, montado);
  document.body.innerHTML = '';
  globalThis.fetch = fetchOriginal;
});

async function abrir(): Promise<void> {
  montado = document.createElement('div');
  document.body.appendChild(montado);
  render(<PdfApp path="/a.pdf" locale="es" autor="Ana" persona="ana" />, montado);
  await hasta(() => montado.querySelector('[data-pagina="1"] svg[data-n]'), 'la página');
}
const texto = (): string => document.body.textContent ?? '';
const boton = (rotulo: string): HTMLButtonElement | undefined =>
  [...document.querySelectorAll<HTMLButtonElement>('button')].findLast(
    (x) => (x.getAttribute('aria-label') ?? x.textContent?.trim()) === rotulo,
  );
const pulsar = async (rotulo: string): Promise<void> => {
  const b = boton(rotulo);
  if (!b) throw new Error(`no hay botón «${rotulo}»`);
  b.click();
  await tick();
};
const escribir = async (rotulo: string, valor: string): Promise<void> => {
  const campo = [...document.querySelectorAll('[role=dialog] label')]
    .find((l) => l.textContent?.startsWith(rotulo))!
    .querySelector<HTMLInputElement>('input, select, textarea')!;
  if (campo.type === 'checkbox') campo.click();
  else {
    campo.value = valor;
    const suceso = campo.tagName === 'SELECT' ? 'change' : 'input';
    campo.dispatchEvent(new Event(suceso, { bubbles: true }));
  }
  await tick();
};
const zonas = (): HTMLButtonElement[] =>
  [...document.querySelectorAll('[data-zona-de-censura]')] as [];
/** Lo que dice cada una, con su recuadro. */
const seVen = () =>
  zonas().map((z) =>
    [
      z.querySelector('rect')!.getAttribute('fill'),
      ...[...z.querySelectorAll('text')].map((l) => l.textContent),
    ].join(' '),
  );
const elegirCensurar = async (): Promise<void> => {
  await pulsar(t('pdf.menu.sign'));
  await pulsar(t('pdf.tool.redact'));
  await hasta(() => sinLeer || zonas().length >= fichero.length, 'las del documento');
};
/** De un punto a otro de la primera página, en puntos desde arriba. */
const arrastrar = async (de: [number, number], a = de, pointerType = 'mouse'): Promise<void> => {
  const capa = document.querySelector('[data-pagina="1"] svg.cursor-crosshair')!;
  const zoom = parseFloat(capa.parentElement!.style.width) / 600;
  for (const [tipo, [x, y]] of [
    ['pointerdown', de],
    ['pointermove', a],
    ['pointerup', a],
  ] as const) {
    capa.dispatchEvent(
      new PointerEvent(tipo, {
        bubbles: true,
        clientX: x * zoom,
        clientY: y * zoom,
        pointerId: 9,
        isPrimary: true,
        button: 0,
        pointerType,
      }),
    );
    await tick(40);
  }
  // Lo que manda el navegador al soltar, donde haya quedado: con el dedo, encima de un diálogo que
  // se hubiera abierto ya.
  const fondo = document.querySelector('[role=dialog]')?.previousElementSibling;
  (fondo ?? capa).dispatchEvent(new MouseEvent('click', { bubbles: true }));
  await tick();
};
const mandado = (op: string) => pedidos.findLast((p) => p.op === op);

test('las del documento se cargan al ir a censurar, con su aspecto, y no antes', async () => {
  fichero = [ANA, OTRA];
  await abrir();
  expect(mandado('censura-pendiente')).toBeUndefined();
  expect(boton(t('pdf.redact.aspect'))).toBeUndefined();

  await elegirCensurar();
  expect(seVen()).toEqual(['#ffffff (b)(6)', '#000000']);
  expect(texto()).toContain(t('pdf.redact.pending', { count: 2 }));
  // Es lo que ya lleva: no hay nada que guardar.
  expect(boton(t('pdf.redact.save'))).toBeUndefined();
  expect(zonas()[0]!.getAttribute('aria-label')).toBe(
    `${t('pdf.redact.zone', { n: '1' })}: (b)(6)`,
  );
});

test('sin ninguna, el documento no se vuelve a leer y se dice qué hacer', async () => {
  await abrir();
  await elegirCensurar();
  expect(mandado('censura-pendiente')).toBeUndefined();
  expect(texto()).toContain(t('pdf.redact.hint'));
  expect(boton(t('pdf.redact.apply'))).toBeUndefined();
});

test('una zona se cambia y otra se quita; lo demás se devuelve como se leyó', async () => {
  fichero = [ANA, OTRA, { ...OTRA, indice: 2, rect: [10, 40, 60, 60] }];
  await abrir();
  await elegirCensurar();
  zonas()[1]!.click();
  await tick();
  // El de una es solo suyo: no pregunta para cuáles.
  expect(texto()).not.toContain(t('pdf.redact.for'));
  await escribir(t('pdf.redact.text'), 'Art. 4(2)');
  await pulsar(t('pdf.apply'));
  expect(seVen()[1]).toBe('#000000 Art. 4(2)');
  expect(texto()).toContain(t('pdf.redact.saveHint'));

  zonas()[2]!.click();
  await tick();
  await pulsar(t('pdf.redact.unmark'));
  expect(zonas()).toHaveLength(2);

  await pulsar(t('pdf.redact.save'));
  await hasta(() => mandado('guardar-censura'), 'guardar');
  // El autor no se manda: lo pone el servicio.
  const { autor: _, ...ana } = ANA;
  expect(mandado('guardar-censura')!.datos).toEqual([
    ana,
    { indice: 1, pagina: 1, rect: OTRA.rect, encima: { texto: 'Art. 4(2)' } },
  ]);
  // Se releen, y ya no hay nada que guardar.
  await hasta(() => !boton(t('pdf.redact.save')), 'que ya no haya nada que guardar');
  expect(texto()).toContain(t('pdf.saved.redactMarks'));
  expect(seVen()).toEqual(['#ffffff (b)(6)', '#000000 Art. 4(2)']);
});

test('aceptar el diálogo sin cambiar nada no cambia la zona', async () => {
  fichero = [ANA];
  await abrir();
  await elegirCensurar();
  zonas()[0]!.click();
  await tick();
  await pulsar(t('pdf.apply'));
  expect(boton(t('pdf.redact.save'))).toBeUndefined();
});

test('quitarlas todas también se guarda, y mientras tanto se dice que el documento las conserva', async () => {
  fichero = [ANA];
  await abrir();
  await elegirCensurar();
  await pulsar(t('pdf.redact.clear'));
  expect(zonas()).toHaveLength(0);
  expect(texto()).toContain(t('pdf.redact.removed'));
  await pulsar(t('pdf.redact.save'));
  await hasta(() => mandado('guardar-censura'), 'guardar');
  expect(mandado('guardar-censura')!.datos).toEqual([]);
  await hasta(() => texto().includes(t('pdf.redact.hint')), 'que no quede ninguna');
});

test('sin haber podido leer las del documento no se guarda: se borrarían las de otro', async () => {
  fichero = [ANA];
  sinLeer = true;
  await abrir();
  await elegirCensurar();
  await arrastrar([10, 10], [90, 50]);
  expect(zonas()).toHaveLength(1);
  await pulsar(t('pdf.redact.save'));
  await hasta(() => pedidos.filter((x) => x.op === 'censura-pendiente').length > 1, 'releer');
  await hasta(() => texto().includes(t('pdf.error.apply')), 'el aviso');
  expect(mandado('guardar-censura')).toBeUndefined();

  sinLeer = false;
  await pulsar(t('pdf.redact.save'));
  await hasta(() => mandado('guardar-censura'), 'guardar');
  expect(mandado('guardar-censura')!.datos).toHaveLength(2);
});

test('el aspecto elegido es el de las nuevas y el de lo que se busca, y se recuerda', async () => {
  await abrir();
  await elegirCensurar();
  await arrastrar([10, 10], [90, 50]);
  await pulsar(t('pdf.redact.aspect'));
  await escribir(t('pdf.redact.box'), 'no');
  await pulsar('(b)(4)');
  await pulsar('(b)(7)(C)');
  expect(boton('(b)(4)')!.getAttribute('aria-pressed')).toBe('true');
  // El hueco deja ver algo de lo de debajo, y la muestra no lleva el contorno de lo pendiente.
  const muestra = [...document.querySelectorAll('[role=dialog] svg rect')];
  expect(muestra.map((r) => r.getAttribute('fill-opacity'))).toEqual(['0.85']);
  expect(zonas()[0]!.querySelectorAll('rect[stroke="#ff0000"]')).toHaveLength(1);
  await escribir(t('font.family'), 'remate');
  await pulsar(t('pdf.apply'));
  // La que había sigue como estaba.
  expect(seVen()).toEqual(['#000000']);
  await arrastrar([10, 100], [90, 150]);
  expect(seVen()[1]).toBe('#ffffff (b)(4), (b)(7)(C)');

  const buscador = document.querySelector<HTMLInputElement>('input[type="search"]');
  if (!buscador) {
    document.body.dispatchEvent(
      new KeyboardEvent('keydown', { key: 'f', ctrlKey: true, bubbles: true }),
    );
    await tick(60);
  }
  const campo = document.querySelector<HTMLInputElement>('input[type="search"]')!;
  campo.value = 'Ruiz';
  campo.dispatchEvent(new Event('input', { bubbles: true }));
  const plegado = [...document.querySelectorAll('details')].find((d) =>
    d.textContent?.includes(t('pdf.redactSearch.title')),
  )!;
  plegado.open = true;
  await tick();
  [...plegado.querySelectorAll('button')]
    .find((b) => b.textContent?.trim() === t('pdf.redactSearch.find'))!
    .click();
  await hasta(() => boton(t('pdf.redactSearch.mark', { n: 1 })), 'lo encontrado');
  await pulsar(t('pdf.redactSearch.mark', { n: 1 }));
  expect(seVen()[2]).toBe('#ffffff (b)(4), (b)(7)(C)');

  render(null, montado);
  await abrir();
  await elegirCensurar();
  await arrastrar([10, 10], [90, 50]);
  expect(seVen()).toEqual(['#ffffff (b)(4), (b)(7)(C)']);
});

test('para todas las marcadas, y con códigos propios', async () => {
  fichero = [ANA, OTRA];
  await abrir();
  await elegirCensurar();
  await pulsar(t('pdf.redact.aspect'));
  await escribir(t('pdf.redact.codes'), 'propios');
  await escribir(t('pdf.redact.codes.new'), 'Art. 14 LTAIBG');
  await pulsar(t('action.add'));
  await pulsar('Art. 14 LTAIBG'); // se había puesto solo
  await escribir(t('pdf.redact.codes.new'), 'Art. 15 LTAIBG');
  // Con Intro se añade el código, y no se acepta el diálogo.
  const intro = new KeyboardEvent('keydown', { key: 'Enter', bubbles: true, cancelable: true });
  [...document.querySelectorAll('[role=dialog] input')]
    .find((x) => (x as HTMLInputElement).value === 'Art. 15 LTAIBG')!
    .dispatchEvent(intro);
  await tick();
  expect(intro.defaultPrevented).toBe(true);
  await escribir(t('pdf.redact.for'), 'todas');
  await pulsar(t('pdf.apply'));
  expect(seVen()).toEqual(['#000000 Art. 15 LTAIBG', '#000000 Art. 15 LTAIBG']);
  // El código queda para otra vez, y se puede olvidar.
  await pulsar(t('pdf.redact.aspect'));
  await escribir(t('pdf.redact.text'), '');
  await pulsar(t('pdf.cancel'));
  await pulsar(t('pdf.redact.aspect'));
  expect(boton('Art. 15 LTAIBG')!.getAttribute('aria-pressed')).toBe('true');
  await pulsar(t('pdf.stamp.forget', { name: 'Art. 15 LTAIBG' }));
  expect(boton('Art. 15 LTAIBG')).toBeUndefined();
  expect(boton('Art. 14 LTAIBG')).toBeDefined();
});

test('al quitar una zona desde su diálogo, el foco no se pierde con ella', async () => {
  fichero = [ANA];
  await abrir();
  await elegirCensurar();
  zonas()[0]!.focus();
  zonas()[0]!.click();
  await tick();
  await pulsar(t('pdf.redact.unmark'));
  await hasta(() => document.activeElement === boton(t('pdf.redact.aspect')), 'el foco');
});

test('con la herramienta, tocar una zona la abre y arrastrar marca otra', async () => {
  fichero = [ANA]; // de 80 a 100 puntos desde arriba
  await abrir();
  await elegirCensurar();
  const abierto = () => texto().includes(t('pdf.redact.unmark'));
  // Encima de una se puede empezar a marcar otra: solo con la mano la recibe el ratón.
  expect(zonas()[0]!.className).not.toContain('pointer-events-auto');
  await arrastrar([300, 90]);
  expect(abierto()).toBe(false);
  // Con el ratón, encima; con el dedo vale al lado.
  await arrastrar([150, 105]);
  expect(abierto()).toBe(false);
  await arrastrar([150, 105], undefined, 'touch');
  expect(abierto()).toBe(true);
  await pulsar(t('pdf.cancel'));
  await arrastrar([110, 85], [190, 140]);
  expect([abierto(), zonas().length]).toEqual([false, 2]);
});

test('entre dos zonas, el dedo abre la más cercana, y en la que se pisan, la de encima', () => {
  const pagina = contenido([]).paginas[0]!;
  const en = (y0: number, y1: number): MarcaDeCensura => ({ pagina: 0, rect: [100, y0, 200, y1] });
  const varias = [en(700, 720), en(660, 680), en(655, 670), { ...en(700, 720), pagina: 1 }];
  expect(zonaEn(varias, pagina, [150, 104], 22)).toBe(0); // a 4 de la primera y a 16 de la segunda
  expect(zonaEn(varias, pagina, [150, 116], 22)).toBe(1);
  expect(zonaEn(varias, pagina, [150, 135], 0)).toBe(2);
  expect(zonaEn(varias, pagina, [150, 200], 22)).toBe(-1);
});

test('se censura con lo que va encima, y luego no queda nada marcado', async () => {
  fichero = [ANA];
  await abrir();
  await elegirCensurar();
  await arrastrar([10, 10], [90, 50]);
  await pulsar(t('pdf.redact.apply'));
  await pulsar(t('pdf.redact.apply'));
  await hasta(() => mandado('redactar'), 'censurar');
  const [una, otra] = mandado('redactar')!.datos as Record<string, unknown>[];
  expect(una).toEqual({ pagina: 0, x1: 100, y1: 700, x2: 200, y2: 720, encima: ANA.encima });
  expect(otra).not.toHaveProperty('encima');
  await hasta(() => zonas().length === 0, 'que se suelten');
  // Las del original siguen en él, y se verían al volver a la herramienta.
  expect(boton(t('pdf.redact.aspect'))).toBeUndefined();
  await elegirCensurar();
  expect(seVen()).toEqual(['#ffffff (b)(6)']);
});
