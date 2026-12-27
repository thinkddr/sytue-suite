/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * BUSCAR UNA FUNCIÓN POR SU NOMBRE. Con el visor y la paleta de la suite montados de verdad, en
 * dos islas como en la página: lo que se puede pulsar en la cinta está en la lista, elegirlo
 * hace lo mismo, y lo de dentro de un diálogo o de un panel queda delante.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, beforeEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { SytueShell } from '@sytue/shell';
import { docsT, type DocsKey } from '../i18n';
import type { Contenido } from './api';
import { HERRAMIENTAS, MAS_MEDIDAS, type NoDisponible } from './Barra';
import { APARTADOS, funcionesDePdf, llevarA, PANELES, type LoQueManda } from './Funciones';
import { PdfApp } from './PdfApp';

if (typeof document === 'undefined') GlobalRegistrator.register();

const t = docsT('es');
const ana = {
  id: 'u1',
  email: 'ana@x.test',
  emailVerified: true,
  name: 'Ana',
  preferredUsername: 'ana',
  picture: undefined,
  orgs: [],
} as unknown as Parameters<typeof SytueShell>[0]['user'];
const tick = (ms = 0): Promise<void> => new Promise((r) => setTimeout(r, ms));
async function hasta(cumple: () => unknown, que: string): Promise<void> {
  for (let i = 0; i < 800; i++) {
    if (cumple()) return;
    await tick(5);
  }
  throw new Error(`no llega: ${que}`);
}

const TODO = {
  Imprimir: true,
  Modificar: true,
  Copiar: true,
  Anotar: true,
  RellenarCampos: true,
  Accesibilidad: true,
  Ensamblar: true,
  ImprimirEnAlta: true,
  SoloConClaveDeDueno: false,
};
const contenido = (cambios: Partial<Contenido> = {}): Contenido =>
  ({
    paginas: Array.from({ length: 4 }, (_, i) => ({
      numero: i + 1,
      ancho: 600,
      alto: 800,
      rotacion: 0,
      caja: [0, 0, 600, 800],
    })),
    total: 4,
    anotaciones: [{ pagina: 0, tipo: 'nota', rect: [10, 10, 30, 30], texto: 'Hola' }],
    campos: [
      {
        nombre: 'nif',
        tipo: 'texto',
        pagina: 0,
        rect: [10, 10, 90, 30],
        obligatorio: false,
        solo_lectura: false,
      },
    ],
    indice: [{ titulo: 'Uno', pagina: 0, hijos: [] }],
    firmas: [{ nombre: 'Ana', cubre_todo: true }],
    destinos: 1,
    articulos: 1,
    permisos: TODO,
    huella: {},
    ...cambios,
  }) as unknown as Contenido;

let doc: Contenido;
let islas: HTMLElement[];
let descargas: string[];
const fetchOriginal = globalThis.fetch;
const pulsarOriginal = HTMLAnchorElement.prototype.click;
const json = (cuerpo: unknown): Response =>
  new Response(JSON.stringify(cuerpo), { headers: { 'content-type': 'application/json' } });

beforeEach(() => {
  localStorage.clear();
  doc = contenido();
  descargas = [];
  HTMLAnchorElement.prototype.click = function () {
    descargas.push(this.getAttribute('href') ?? '');
  };
  globalThis.fetch = (async (url: string, init?: RequestInit) => {
    const cuerpo = JSON.parse(String(init?.body ?? '{}')) as Record<string, unknown>;
    if (String(url).includes('pdf-firmas')) return json({ received: [], sent: [] });
    if (String(url).includes('pdf-versiones'))
      return json({ versions: [{ version: 1, isCurrent: true }] });
    switch (cuerpo.op) {
      case 'contenido':
        return json(doc);
      case 'verificar':
        return json({ firmas: [{ nombre: 'Ana', veredicto: 'valida' }], anclas: true });
      case 'estado-ocr':
        return json({ disponible: true, idiomas: ['spa'], paginas_sin_texto: [1] });
      case 'destinos':
        return json({ destinos: [{ nombre: 'a', pagina: 0 }], total: 1 });
      case 'articulos':
        return json({ articulos: [{ titulo: 'a', cajas: [{ pagina: 0, rect: [0, 0, 9, 9] }] }] });
      case 'fuentes':
        return json({ fuentes: [{ nombre: 'Lato', tipo: 'TrueType', incrustada: true }] });
      case 'render':
        return json({ paginas: { 1: '<svg data-n="1"></svg>' }, total: doc.total });
      default:
        return json({ paginas: [], imagenes: [], objetos: [], textos: [], coincidencias: [] });
    }
  }) as typeof fetch;
});
const cerrar = () => {
  for (const isla of islas) render(null, isla);
  document.body.innerHTML = '';
};
afterEach(() => {
  globalThis.fetch = fetchOriginal;
  HTMLAnchorElement.prototype.click = pulsarOriginal;
  cerrar();
});

async function abrir(noDisponible?: NoDisponible): Promise<HTMLElement> {
  islas = [0, 1].map(() => document.body.appendChild(document.createElement('div')));
  const [suite, visor] = islas as [HTMLElement, HTMLElement];
  render(
    <SytueShell currentApp="docs" user={ana} hubBaseUrl="/hub" accessToken="x" locale="es">
      {null}
    </SytueShell>,
    suite,
  );
  render(
    <PdfApp path="/a.pdf" locale="es" autor="Ana" persona="ana" noDisponible={noDisponible} />,
    visor,
  );
  await hasta(() => visor.querySelector('[data-pagina="1"] svg[data-n]'), 'la página 1');
  return visor;
}

const PALETA = '[role="dialog"] [role="combobox"][aria-autocomplete]';
const texto = (e: Element | null | undefined): string => e?.textContent?.trim() ?? '';
const rotulo = (opcion: HTMLElement): string => texto(opcion.querySelector('span.flex-1'));
async function buscar(que: string): Promise<HTMLElement[]> {
  document.querySelector<HTMLElement>(`[aria-label="${t('pdf.functions.search')}"]`)!.click();
  await hasta(() => document.querySelector(PALETA), 'la paleta');
  const campo = document.querySelector<HTMLInputElement>(PALETA)!;
  campo.value = que;
  campo.dispatchEvent(new Event('input', { bubbles: true }));
  await tick(5);
  return [...document.querySelectorAll<HTMLElement>('[role="option"]')];
}
/** Lo que sale al buscar eso, cuando ya vale: al abrir o cerrar algo, la paleta tarda un momento. */
async function buscarHasta(
  que: string,
  vale: (salen: HTMLElement[]) => unknown,
): Promise<HTMLElement[]> {
  for (let vez = 0; vez < 100; vez++) {
    const salen = await buscar(que);
    if (vale(salen)) return salen;
    await tick(20);
  }
  throw new Error(`al buscar «${que}» no sale lo que tenía que salir`);
}
/** Busca la función de un grupo, la elige y espera a que se haga. */
async function usar(clave: DocsKey, grupo = ''): Promise<void> {
  const es = (o: HTMLElement) => rotulo(o) === t(clave);
  (await buscarHasta(`${t(clave)} ${grupo}`, (salen) => salen.some(es))).find(es)!.click();
  await hasta(() => !document.querySelector(PALETA), 'que se cierre la paleta');
  await tick(20);
}
const dialogo = (): HTMLElement | null =>
  [...document.querySelectorAll<HTMLElement>('[role="dialog"]')].at(-1) ?? null;

const cinta = (visor: HTMLElement) =>
  visor.querySelector<HTMLElement>('.sytue-sheet-corners .sytue-sheet-corners')!;

test('todo lo que se puede pulsar en la cinta se encuentra por su nombre', async () => {
  const visor = await abrir();
  const pestanas = cinta(visor).querySelectorAll<HTMLElement>('[role="tab"]');
  // Los colores y los grosores se ven y se tocan; pedirlos por su nombre no ahorra nada.
  // Los menús del zoom y de las medidas tampoco: lo que dan a elegir se encuentra aparte.
  const trazo = `[aria-label="${t('pdf.ribbon.group.stroke')}"], [aria-label="${t('pdf.loupe.zoom')}"], [aria-label^="${t('pdf.ribbon.group.zoom')}: "], [aria-label="${t('pdf.measure.more')}"]`;
  const nombres = new Set<string>();
  for (const p of pestanas) {
    p.click();
    await tick(5);
    for (const e of cinta(visor).querySelectorAll<HTMLElement>(
      '[role="tabpanel"] :is(button, a, option)',
    ))
      if (!e.matches(':disabled') && !e.closest(trazo))
        nombres.add(e.getAttribute('aria-label') ?? texto(e));
  }
  expect([pestanas.length, nombres.size > 70]).toEqual([6, true]);
  for (const id of MAS_MEDIDAS) nombres.add(t(HERRAMIENTAS.find((h) => h.id === id)!.clave));
  const faltan: string[] = [];
  for (const nombre of nombres)
    if (!(await buscar(nombre)).some((o) => rotulo(o) === nombre)) faltan.push(nombre);
  expect(faltan).toEqual([]);
});

test('elegir una función hace lo mismo que su botón, con la paleta ya cerrada', async () => {
  const visor = await abrir();
  await usar('pdf.tool.highlight');
  await hasta(
    () =>
      visor.querySelector('[data-herramienta]')?.getAttribute('data-herramienta') === 'resaltar',
    'herramienta resaltar',
  );
  await usar('pdf.zoom.marquee');
  await hasta(
    () => visor.querySelector('[data-herramienta]')?.getAttribute('data-herramienta') === 'ampliar',
    'herramienta ampliar',
  );
  await usar('pdf.view.paper.night');
  await hasta(
    () => localStorage.getItem('sytue.docs.ana.pdfModo') === '"noche"',
    'modo noche guardado',
  );
  await usar('pdf.view.thinLines');
  await hasta(() => {
    const raw = localStorage.getItem('sytue.docs.ana.pdfReglas');
    return raw !== null && (JSON.parse(raw) as { finas?: boolean }).finas === true;
  }, 'líneas finas guardadas');
  await usar('pdf.menu.protect');
  await hasta(
    () => texto(dialogo()?.querySelector('h2')) === t('pdf.dialog.proteger.title'),
    'diálogo proteger',
  );
});

test('el tamaño real y el ajuste al contenido son los del menú del zoom', async () => {
  const visor = await abrir();
  [...visor.querySelectorAll<HTMLElement>('[role="tab"]')]
    .find((x) => texto(x) === t('ribbon.tab.view'))!
    .click();
  const boton = `button[aria-label^="${t('pdf.ribbon.group.zoom')}: "]`;
  await hasta(() => document.querySelector<HTMLElement>(boton), 'el botón del zoom');
  for (const [clave, rotulo] of [
    ['pdf.initial.actual', `100 % · ${t('pdf.initial.actual')}`],
    ['pdf.zoom.visible', t('pdf.zoom.visible')],
  ] as const) {
    await usar(clave);
    document.querySelector<HTMLElement>(boton)!.click();
    await hasta(
      () =>
        [...document.querySelectorAll('[role="menuitemradio"][aria-checked="true"]')]
          .map(texto)
          .join('|') === rotulo,
      `marcado ${rotulo}`,
    );
    document.querySelector<HTMLElement>(boton)!.click();
    await hasta(
      () => document.querySelectorAll('[role="menuitemradio"]').length === 0,
      'cerrar menú del zoom',
    );
  }
});

test('«Exportar las páginas como imágenes» es «Exportar a…» con PNG ya elegido', async () => {
  for (const [clave, formato] of [
    ['pdf.export.menu', 'docx'],
    ['pdf.tools.images', 'png'],
  ] as const) {
    await abrir();
    await usar(clave);
    await hasta(
      () =>
        texto(dialogo()?.querySelector('h2')) === t('pdf.export.title') &&
        dialogo()?.querySelector('select')?.value === formato,
      `diálogo exportar con ${formato}`,
    );
    cerrar();
  }
});

test('«Descargar» baja el fichero, y con algo escrito lo guarda antes', async () => {
  await abrir();
  await usar('pdf.menu.download');
  await hasta(() => descargas.length === 1, 'la descarga');
  expect(descargas[0]).toContain('a.pdf');

  // Lo escrito en un formulario: si no se deja guardar, no se baja el de antes.
  for (const guardado of [false, true]) {
    descargas = [];
    const nada = { rastro: { atras: [], adelante: [] }, guias: [], reglas: {}, ventanas: {} };
    const cinta = { permisos: TODO, urlDescarga: '/b.pdf', onDescargar: async () => guardado };
    funcionesDePdf(() => ({ cinta, vista: nada }) as unknown as LoQueManda, t)
      .find((x) => x.rotulo === t('pdf.menu.download'))!
      .ejecutar();
    if (guardado) await hasta(() => descargas.length === 1, 'descarga tras guardar');
    else await tick(30);
    expect(descargas).toEqual(guardado ? ['/b.pdf'] : []);
  }
});

test('lo que ahora no haría nada no se ofrece', async () => {
  await abrir();
  const hay = async (clave: DocsKey) => (await buscar(t(clave))).map(rotulo).includes(t(clave));
  expect([await hay('pdf.page.prev'), await hay('pdf.page.next')]).toEqual([false, true]);
  await usar('pdf.page.next');
  await buscarHasta(t('pdf.page.prev'), (salen) =>
    salen.some((o) => rotulo(o) === t('pdf.page.prev')),
  );
});

const enfocado = (): string => {
  const foco = document.activeElement!;
  if (foco instanceof HTMLSelectElement) return texto(foco.selectedOptions[0]);
  return texto(foco.closest('label') ?? foco);
};

for (const { dialogo: d, deVista, panel, claves } of APARTADOS)
  for (const clave of claves.filter((c) => c !== 'pdf.markSearch.title'))
    test(`${d ?? deVista ?? panel}: «${t(clave)}» queda delante`, async () => {
      const visor = await abrir();
      await usar(clave);
      const donde = () => (panel ? visor.querySelector<HTMLElement>('#pdf-panel') : dialogo());
      const delante = () =>
        donde()?.contains(document.activeElement) && enfocado().startsWith(t(clave));
      await hasta(delante, `el foco a «${t(clave)}»`);
      const foco = document.activeElement as HTMLInputElement;
      if (foco.type === 'radio') expect(foco.checked).toBe(true);
      if (foco.matches('summary')) expect(foco.closest('details')!.open).toBe(true);
      if (foco.matches('[role="tab"]')) expect(foco.getAttribute('aria-selected')).toBe('true');
      // Un título no coge el foco de un navegador si no se le dice que puede.
      if (foco.matches('h2, h3')) expect(foco.getAttribute('tabindex')).toBe('-1');
    });

test('lo que aún no está se espera, pero sin quitarle el foco a quien ya hace otra cosa', async () => {
  // «Marcar lo encontrado» no sale hasta que se encuentra algo.
  const marcar = `«${t('pdf.markSearch.title')}»`;
  const aparece = async (visor: HTMLElement) => {
    const resumen = document.createElement('summary');
    resumen.textContent = t('pdf.markSearch.title');
    resumen.tabIndex = 0;
    const plegado = document.createElement('details');
    plegado.append(resumen);
    visor.querySelector('#pdf-panel')!.append(plegado);
    await tick(20);
  };
  let visor = await abrir();
  await usar('pdf.markSearch.title');
  await hasta(() => visor.querySelector('#pdf-panel input[type="search"]'), 'el panel de buscar');
  await aparece(visor);
  await hasta(() => enfocado() === t('pdf.markSearch.title'), `el foco a ${marcar}`);
  for (const isla of islas) render(null, isla);
  document.body.innerHTML = '';

  visor = await abrir();
  await usar('pdf.markSearch.title');
  // Esperamos a que los efectos de este render (panel + observador) ya hayan corrido: en carga
  // alta un `tick(60)` fijo a veces llegaba antes de tiempo.
  await hasta(
    () => document.activeElement?.matches('#pdf-panel input[type="search"]'),
    'el foco inicial en el campo de búsqueda',
  );
  const campo = visor.querySelector<HTMLInputElement>('#pdf-panel input[type="search"]')!;
  campo.focus();
  campo.dispatchEvent(new KeyboardEvent('keydown', { key: 'p', bubbles: true }));
  await aparece(visor);
  expect(document.activeElement === campo).toBe(true);
});

test('un botón se enseña y no se pulsa', () => {
  document.body.innerHTML = '<div><button>Aplanar</button></div>';
  let veces = 0;
  document.querySelector('button')!.addEventListener('click', () => veces++);
  expect(llevarA(document.body, 'Aplanar')).toBe(true);
  expect([document.activeElement?.tagName, veces]).toEqual(['BUTTON', 0]);
  expect(llevarA(document.body, 'Otra cosa')).toBe(false);
  islas = [];
});

test('un título queda arriba, que lo suyo viene detrás; lo demás, a la vista', () => {
  islas = [];
  document.body.innerHTML =
    '<h2>Tamaño</h2><details><summary>Marcar</summary></details><button>Aplanar</button>';
  const como: unknown[] = [];
  const original = Element.prototype.scrollIntoView;
  Element.prototype.scrollIntoView = (o) => void como.push(o);
  try {
    for (const nombre of ['Tamaño', 'Marcar', 'Aplanar']) llevarA(document.body, nombre);
  } finally {
    Element.prototype.scrollIntoView = original;
  }
  expect(como).toEqual([{ block: 'start' }, { block: 'start' }, { block: 'nearest' }]);
});

test('con otra capa en la página, el sitio se busca en el diálogo que se acaba de abrir', async () => {
  await abrir();
  const otra = document.createElement('div');
  otra.setAttribute('role', 'dialog');
  document.body.prepend(otra);
  await usar('pdf.tools.crop');
  await hasta(() => enfocado().startsWith(t('pdf.tools.crop')), 'el foco al recorte');
});

test('los paneles y las acciones del teclado, también por su nombre', async () => {
  const visor = await abrir();
  for (const [, clave] of PANELES) {
    await usar(clave, t('pdf.panel.title'));
    await hasta(
      () =>
        texto(visor.querySelector('#pdf-panel [role="tab"][aria-selected="true"]')).replace(
          /\d+$/,
          '',
        ) === t(clave),
      `pestaña ${t(clave)}`,
    );
  }
  // Al ir a buscar, a escribir ya.
  await usar('pdf.panel.search', t('pdf.panel.title'));
  await hasta(
    () => document.activeElement?.matches('#pdf-panel input[type="search"]'),
    'el foco al campo de búsqueda',
  );
  await usar('pdf.shortcuts.title');
  await hasta(
    () => texto(dialogo()?.querySelector('h2')) === t('pdf.shortcuts.title'),
    'diálogo de atajos',
  );
  expect(texto(dialogo())).toContain(t('pdf.functions.search'));
});

test('Alt+Q abre la lista, como en Foxit', async () => {
  await abrir();
  await hasta(() => {
    if (document.querySelector(PALETA)) return true;
    document.body.dispatchEvent(
      new KeyboardEvent('keydown', { key: 'q', altKey: true, bubbles: true, cancelable: true }),
    );
    return document.querySelector(PALETA);
  }, 'la paleta');
});

test('con un diálogo delante no se ofrece nada que lo deje a medias', async () => {
  await abrir();
  for (const clave of ['pdf.menu.protect', 'pdf.menu.split'] as const) {
    await usar(clave);
    await buscarHasta(t('pdf.menu.tools'), (salen) => salen.length === 0);
    document
      .querySelector(PALETA)!
      .dispatchEvent(
        new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true }),
      );
    await hasta(() => !document.querySelector(PALETA), 'que se cierre la paleta');
    dialogo()!.querySelector<HTMLElement>('h2 + button')!.click();
    await buscarHasta(t('pdf.menu.tools'), (salen) =>
      salen.some((o) => rotulo(o) === t('pdf.menu.tools')),
    );
  }
});

test('lo que el autor no permite se encuentra, y dice por qué no se puede', async () => {
  doc = contenido({
    permisos: { ...TODO, Anotar: false, Copiar: false, SoloConClaveDeDueno: true },
  });
  const visor = await abrir();
  const [una] = await buscar(t('pdf.tool.highlight'));
  expect(texto(una)).toContain(t('pdf.blocked.annotate'));
  una!.click();
  await hasta(
    () => texto(visor.querySelector('[role="status"].flex')).includes(t('pdf.blocked.annotate')),
    'aviso de permiso al anotar',
  );
  expect(visor.querySelector('[data-herramienta]')!.getAttribute('data-herramienta')).toBe('mano');
  // El menú de las medidas, en la cinta, tampoco se abre.
  [...cinta(visor).querySelectorAll<HTMLElement>('[role="tab"]')]
    .find((x) => texto(x) === t('pdf.ribbon.tab.annotate'))!
    .click();
  await hasta(
    () => cinta(visor).querySelector<HTMLButtonElement>(`[aria-label="${t('pdf.measure.more')}"]`),
    'el botón de medidas',
  );
  const medidas = cinta(visor).querySelector<HTMLButtonElement>(
    `[aria-label="${t('pdf.measure.more')}"]`,
  )!;
  expect([medidas.disabled, medidas.title]).toEqual([true, t('pdf.blocked.annotate')]);
  for (const clave of ['pdf.export.menu', 'pdf.tools.images'] as const)
    expect(texto((await buscar(t(clave)))[0])).toContain(t('pdf.blocked.copy'));
});

test('en la bóveda, lo que solo hace el servicio no se ofrece o dice que allí no está', async () => {
  await abrir({
    dialogos: ['pedirFirma'],
    herramientas: [],
    imprimir: false,
    leer: false,
    motivo: 'En la bóveda no',
  } as unknown as NoDisponible);
  expect(await buscar(t('pdf.tools.ocr'))).toEqual([]);
  // El asistente sí: el texto se lo da el dispositivo, avisándolo (ADR 0098).
  expect((await buscar(t('pdf.ai.tab'))).map(rotulo)).toContain(t('pdf.ai.tab'));
  expect(texto((await buscar(t('pdf.menu.requestSignature')))[0])).toContain('En la bóveda no');
});
