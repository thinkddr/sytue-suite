/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los editores de bloque montados en el editor de verdad: lo que se guarda, el foco, los rótulos y
 * que cada edición sea un paso para deshacer.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, beforeEach, expect, test } from 'bun:test';
import { readFileSync } from 'node:fs';
import { join } from 'node:path';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import {
  validar,
  type DatosRender,
  type Formulario,
  type Nodo,
  type Sitio,
} from '@sytue/pages-render';
import { sitio } from './modelo/sitio-prueba';

if (typeof document === 'undefined') GlobalRegistrator.register();
const { EditorApp } = await import('./EditorApp.js');

const PLANTILLAS = join(import.meta.dir, '../../../../../../services/pages/internal/plantillas');
const leerJson = (ruta: string) =>
  JSON.parse(readFileSync(join(PLANTILLAS, ruta), 'utf8')) as unknown;

const datos: DatosRender = {
  site: {
    id: 'sitio-1',
    slug: 'aurora',
    sites_host: 'aurora.sites.test',
    canonical_host: 'aurora.test',
    hosts: [],
    analytics: false,
  },
  images: {
    'a:foto-1': { file: 'foto.png', ext: 'png', width: 200, height: 200, variants: [] },
  },
  files: { 'a:carta-1': { file: 'carta', name: 'Carta.pdf', bytes: 1000 } },
  fonts: { figtree: { name: 'figtree', fallback: 'sans-serif', scripts: [], faces: [] } },
  forms: {},
  store: null,
  legal: {
    holder_name: '',
    tax_id: '',
    country: 'ES',
    address: { street: '', postal_code: '', city: '', region: '' },
    email: '',
    phone: '',
    registry: '',
    privacy_contact: '',
  },
  origins: { cast: 'https://cast.test', pages: 'https://pages.test' },
  now: '2026-10-04T00:00:00Z',
};

type Ruta = (url: string, init?: RequestInit) => Response | Promise<Response> | undefined;
let host: HTMLElement;
let fetchOriginal: typeof fetch;
let ultimo: Sitio;

beforeEach(() => {
  sessionStorage.clear();
  fetchOriginal = globalThis.fetch;
  host = document.createElement('div');
  document.body.append(host);
});
afterEach(() => {
  render(null, host);
  host.remove();
  globalThis.fetch = fetchOriginal;
});

const esperar = async (condicion: () => unknown, que = 'la condición') => {
  const limite = Date.now() + 4000;
  while (!condicion()) {
    if (Date.now() > limite) throw new Error(`No llegó a cumplirse: ${que}`);
    await act(async () => {
      await new Promise((r) => setTimeout(r, 10));
    });
  }
};

async function abrir(ir: Sitio, extra: Ruta = () => undefined, locale: 'es' | 'en' = 'es') {
  ultimo = ir;
  globalThis.fetch = (async (entrada: string, init?: RequestInit) => {
    const url = String(entrada);
    const propia = await extra(url, init);
    if (propia) return propia;
    if (url.endsWith('/draft') && init?.method === 'PUT') {
      ultimo = (JSON.parse(String(init.body)) as { ir: Sitio }).ir;
      return Response.json({ rev: 2, warnings: [] });
    }
    if (url.endsWith('/draft')) {
      return Response.json({ id: 'sitio-1', slug: 'aurora', name: 'Aurora', ir, rev: 1 });
    }
    if (url.endsWith('/catalog/themes')) return Response.json(leerJson('temas.json'));
    if (url.endsWith('/render-data')) return Response.json(datos);
    return Response.json([]);
  }) as unknown as typeof fetch;
  await act(() => render(<EditorApp siteId="sitio-1" locale={locale} administra />, host));
  await esperar(() => host.querySelector('iframe'), 'abrir el editor');
}

const guardado = async (condicion: (ir: Sitio) => unknown) => {
  await esperar(() => condicion(ultimo), 'el guardado');
  // Lo que se guarda tiene que poder guardarse: el servicio pasa este mismo validador.
  expect(validar(ultimo, { modo: 'borrador' }).filter((p) => p.severity === 'error')).toEqual([]);
  return ultimo;
};
const nodo = (ir: Sitio, id: string): Nodo =>
  ir.pages
    .flatMap((p) => p.sections)
    .flatMap((s) => s.children)
    .find((n) => n.id === id)!;

const nombreDe = (el: Element) =>
  (el.getAttribute('aria-label') ?? el.textContent ?? '').replace(/\s+/g, ' ').trim();
const boton = (texto: string, raiz: ParentNode = document) => {
  const b = [...raiz.querySelectorAll('button')].find((x) => nombreDe(x) === texto);
  if (!b) throw new Error(`No hay botón «${texto}»`);
  return b;
};
/** El control por su rótulo, como lo encuentra un lector de pantalla. */
const campo = <T extends HTMLElement = HTMLInputElement>(
  rotulo: string,
  raiz: ParentNode = document,
): T => {
  for (const el of raiz.querySelectorAll<HTMLElement>('input, select, textarea')) {
    const etiqueta =
      el.getAttribute('aria-label') ??
      (el.id ? raiz.querySelector(`label[for="${el.id}"]`)?.textContent : null) ??
      el.closest('label')?.textContent ??
      '';
    if (etiqueta.replace(/\s+/g, ' ').trim().startsWith(rotulo)) return el as T;
  }
  throw new Error(`No hay control «${rotulo}»`);
};
const panel = () => host.querySelectorAll('aside')[1]!;
const dialogo = () => document.querySelector('[role="dialog"]')!;
const pulsar = (el: HTMLElement) => act(() => el.click());
const escribir = (el: HTMLInputElement | HTMLTextAreaElement, valor: string, salir = true) =>
  act(() => {
    el.value = valor;
    el.dispatchEvent(new Event('input', { bubbles: true }));
    if (salir) el.dispatchEvent(new Event('change', { bubbles: true }));
  });
const elegir = (el: HTMLSelectElement, valor: string) =>
  act(() => {
    el.value = valor;
    el.dispatchEvent(new Event('change', { bubbles: true }));
  });
const teclear = (key: string, extra: KeyboardEventInit = {}, el: EventTarget = window) =>
  act(() => {
    el.dispatchEvent(
      new KeyboardEvent('keydown', { key, bubbles: true, cancelable: true, ...extra }),
    );
  });
const capa = async (texto: string) => {
  const el = [...host.querySelectorAll<HTMLElement>('[role="treeitem"]')].find((x) =>
    x.textContent?.includes(texto),
  );
  if (!el) throw new Error(`No hay capa «${texto}»`);
  await pulsar(el);
};
const seleccionar = async (el: HTMLTextAreaElement, desde: number, hasta: number) => {
  await act(() => {
    el.focus();
    el.setSelectionRange(desde, hasta);
    el.dispatchEvent(new Event('select', { bubbles: true }));
  });
};

function conBloques(...bloques: Nodo[]): Sitio {
  const ir = sitio();
  const [seccion] = ir.pages[0]!.sections;
  ir.pages[0]!.sections[0] = { ...seccion!, children: [...seccion!.children, ...bloques] };
  ir.pages.push({
    ...structuredClone(ir.pages[0]!),
    id: 'pagina0002',
    slug: { es: 'carta', en: 'menu' },
    title: { es: 'Carta', en: 'Menu' },
    sections: [],
  });
  return ir;
}

test('12: negrita y enlace a una parte del texto, y un paso para deshacer cada cosa', async () => {
  await abrir(conBloques());
  await capa('TEXT');
  const area = () => campo<HTMLTextAreaElement>('Texto (es)', panel());
  expect(area().value).toBe('Reunión en Aurora.');
  // Sin selección no hay nada a lo que dar formato, y se dice.
  expect(boton('Cursiva', panel()).disabled).toBe(true);
  expect(panel().textContent).toContain('Selecciona una parte del texto');
  await seleccionar(area(), 0, 7);
  await pulsar(boton('Cursiva', panel()));
  expect(boton('Cursiva', panel()).getAttribute('aria-pressed')).toBe('true');
  await teclear('b', { ctrlKey: true }, area());
  await pulsar(boton('Enlace', panel()));
  const barra = panel();
  await elegir(campo<HTMLSelectElement>('Enlace de «Reunión»', barra), 'page');
  await elegir(campo<HTMLSelectElement>('Página del sitio', barra), 'pagina0002');
  const ir = await guardado((x) => JSON.stringify(x).includes('"link":{"page":"pagina0002"}'));
  const n = nodo(ir, 'texto00001');
  expect(n.type === 'text' && n.content.es).toEqual([
    { text: 'Reunión', italic: true, bold: true, link: { page: 'pagina0002' } },
    { text: ' en ' },
    { text: 'Aurora', bold: true },
    { text: '.' },
  ]);
  // Cuatro cambios, cuatro pasos: el último deja el enlace en la portada.
  await teclear('z', { ctrlKey: true });
  await guardado((x) => JSON.stringify(x).includes('"link":{"page":"pagina0001"}'));
}, 15000);

test('teclear seguido es un solo paso para deshacer', async () => {
  await abrir(conBloques());
  await capa('TEXT');
  const area = () => campo<HTMLTextAreaElement>('Texto (es)', panel());
  for (const texto of ['Reunión en Aurora.!', 'Reunión en Aurora.!!', 'Reunión en Aurora.!!!']) {
    await escribir(area(), texto, false);
  }
  await teclear('z', { ctrlKey: true });
  expect(area().value).toBe('Reunión en Aurora.');
}, 10000);

test('7: un enlace de fuera pasa por el validador; lo peligroso no entra', async () => {
  await abrir(
    conBloques({
      id: 'boton00001',
      type: 'button',
      name: 'Reservar',
      label: { es: 'Reservar', en: 'Book' },
      variant: 'primary',
      action: { page: 'pagina0001' },
    }),
  );
  await capa('Reservar');
  const clase = () => campo<HTMLSelectElement>('Enlace', panel());
  await elegir(clase(), 'url');
  const direccion = () => campo('Dirección', panel());
  for (const mala of [
    'javascript:alert(1)',
    'data:text/html,x',
    'vbscript:x',
    'http://x.test',
    'hola',
  ]) {
    await escribir(direccion(), mala);
    expect(panel().textContent).toContain('Escribe una dirección https://');
    expect(direccion().getAttribute('aria-invalid')).toBe('true');
  }
  await escribir(direccion(), 'ejemplo.test/reservas');
  await pulsar(campo('Abrir en una pestaña nueva', panel()));
  const ir = await guardado((x) => JSON.stringify(x).includes('new_tab'));
  expect(JSON.stringify(ir)).not.toContain('javascript');
  expect(nodo(ir, 'boton00001')).toMatchObject({
    action: { url: 'https://ejemplo.test/reservas', new_tab: true },
  });
  // Documento, sección y página legal se eligen de lo que hay.
  await elegir(clase(), 'file');
  await guardado((x) => JSON.stringify(nodo(x, 'boton00001')).includes('{"file":"carta-1"}'));
  await elegir(clase(), 'section');
  await guardado((x) => JSON.stringify(nodo(x, 'boton00001')).includes('"anchor":"portada"'));
  await elegir(clase(), 'legal');
  const legal = campo<HTMLSelectElement>('Página legal', panel());
  // Sin tienda abierta no se publican las condiciones de venta: no se ofrecen.
  expect([...legal.options].map((o) => o.value)).toEqual(['notice', 'privacy', 'cookies']);
}, 20000);

test('7: el nombre de una sección se comprueba antes de entrar', async () => {
  const ir = conBloques();
  ir.pages[0]!.sections.push({
    ...ir.pages[0]!.sections[0]!,
    id: 'seccion002',
    name: 'Otra',
    anchor: 'otra',
    children: [],
  });
  await abrir(ir);
  await capa('Otra');
  const ancla = () => campo('Nombre de enlace', panel());
  for (const mala of ['portada', 'contenido', 'con espacio', '1a']) {
    await escribir(ancla(), mala);
    expect(panel().textContent).toContain('Ese nombre no es válido');
  }
  await escribir(ancla(), 'Precios');
  await guardado((x) => x.pages[0]!.sections[1]!.anchor === 'precios');
}, 10000);

test('8: el menú se ordena, se renombra y no pierde el foco al mover', async () => {
  await abrir(
    conBloques({
      id: 'menu000001',
      type: 'menu',
      name: 'Principal',
      items: [
        { id: 'item000001', label: { es: 'Inicio', en: 'Home' }, link: { page: 'pagina0001' } },
      ],
      orientation: 'horizontal',
      collapse_below: 'mobile',
    }),
  );
  await pulsar(boton('Páginas'));
  await pulsar([...host.querySelectorAll('button')].find((b) => b.textContent === 'Carta/carta')!);
  await pulsar(boton('Añadir esta página al menú'));
  expect(host.textContent).toContain('Esta página ya está en el menú.');
  await pulsar(
    [...host.querySelectorAll('button')].find((b) => b.textContent?.startsWith('InicioInicio'))!,
  );
  await pulsar(boton('Capas'));
  await capa('Principal');
  const subir = boton('Subir Carta', panel());
  subir.focus();
  await pulsar(subir);
  await esperar(() => nombreDe(document.activeElement!) === 'Bajar Carta', 'el foco en el movido');
  await escribir(campo('Texto', panel()), 'Carta y vinos', false);
  await pulsar(boton('Añadir elemento', panel()));
  await pulsar(boton('Quitar Inicio', panel()));
  const ir = await guardado((x) => JSON.stringify(x).includes('Nuevo elemento'));
  const menu = nodo(ir, 'menu000001');
  expect(menu.type === 'menu' && menu.items.map((i) => [i.label.es, i.link])).toEqual([
    ['Carta y vinos', { page: 'pagina0002' }],
    ['Nuevo elemento', { page: 'pagina0001' }],
  ]);
}, 15000);

const formulario: Formulario = {
  id: 'formul0001',
  type: 'form',
  name: 'Contacto',
  form: 'contacto01',
  layout: {
    direction: 'column',
    gap: 8,
    padding: [0, 0, 0, 0],
    align: 'start',
    justify: 'start',
    wrap: false,
  },
  fields: [
    {
      id: 'campo00001',
      kind: 'text',
      label: { es: 'Nombre', en: 'Name' },
      required: true,
      max_length: 80,
    },
    { id: 'campo00002', kind: 'email', label: { es: 'Correo', en: 'Email' }, required: true },
  ],
  submit: { es: 'Enviar', en: 'Send' },
  success: { es: 'Gracias', en: 'Thanks' },
  consent: { es: 'Acepto', en: 'I agree' },
};

test('9: editar un formulario conserva los identificadores de los campos que ya tenía', async () => {
  await abrir(conBloques(formulario));
  await capa('Contacto');
  await escribir(campo('Rótulo del campo', panel()), 'Nombre y apellidos', false);
  await elegir(campo<HTMLSelectElement>('Tipo de campo', panel()), 'select');
  const opciones = campo<HTMLTextAreaElement>('Opciones', panel());
  expect(opciones.value).toBe('Opción 1\nOpción 2');
  await escribir(opciones, ' Mañana \n\nTarde\nNoche');
  await pulsar(boton('Bajar Nombre y apellidos', panel()));
  await pulsar(boton('Añadir campo', panel()));
  const ir = await guardado((x) => JSON.stringify(x).includes('Texto corto'));
  const f = nodo(ir, 'formul0001') as Formulario;
  expect(f.form).toBe('contacto01');
  expect(f.fields.map((c) => c.id).slice(0, 2)).toEqual(['campo00002', 'campo00001']);
  expect(f.fields[1]).toEqual({
    id: 'campo00001',
    kind: 'select',
    label: { es: 'Nombre y apellidos', en: 'Name' },
    required: true,
    options: [{ es: 'Mañana' }, { es: 'Tarde' }, { es: 'Noche' }],
  });
  expect(f.fields).toHaveLength(3);
  expect(panel().querySelectorAll('select[aria-label="Tipo de campo"] option')).toHaveLength(27);
}, 15000);

test('13: la tabla se edita por celdas y crece con cabecera y filas a la par', async () => {
  await abrir(
    conBloques({
      id: 'tabla00001',
      type: 'table',
      name: 'Horario',
      caption: { es: 'Horario', en: 'Hours' },
      header: [{ es: 'Día', en: 'Day' }],
      rows: [[{ es: 'Lunes', en: 'Monday' }]],
    }),
  );
  await capa('Horario');
  await pulsar(boton('Editar la tabla', panel()));
  const d = dialogo();
  expect(boton('Quitar la columna 1', d).disabled).toBe(true);
  await pulsar(boton('Añadir columna', d));
  await pulsar(boton('Añadir fila', d));
  await escribir(campo('Fila 2, columna 2', d), 'Cerrado', false);
  await escribir(campo('Título de la tabla', d), 'Horario de verano', false);
  expect(d.textContent).toContain('Filas: 2 de 50. Columnas: 2 de 8.');
  const ir = await guardado((x) => JSON.stringify(x).includes('verano'));
  const tabla = nodo(ir, 'tabla00001');
  expect(tabla.type === 'table' && tabla.rows.map((f) => f.map((c) => c.es))).toEqual([
    ['Lunes', '—'],
    ['—', 'Cerrado'],
  ]);
  expect(tabla.type === 'table' && tabla.header.map((c) => c.es)).toEqual(['Día', 'Columna 2']);
  await pulsar(boton('Quitar la columna 1', d));
  await guardado((x) => !JSON.stringify(x).includes('Lunes'));
}, 15000);

test('6: alinear, tamaño y grosor, y volver a lo del tema', async () => {
  await abrir(conBloques());
  await capa('TEXT');
  await pulsar(
    [...panel().querySelectorAll<HTMLElement>('[role="radio"], button')].find(
      (b) => b.textContent === 'Centrado',
    )!,
  );
  await escribir(campo('Tamaño (px)', panel()), '900');
  await elegir(campo<HTMLSelectElement>('Grosor', panel()), '700');
  let ir = await guardado((x) => nodo(x, 'texto00001').style?.text?.weight === 700);
  // 900 px no lo admite el validador: se queda en el tope.
  expect(nodo(ir, 'texto00001').style?.text).toEqual({ align: 'center', size: 160, weight: 700 });
  await elegir(campo<HTMLSelectElement>('Grosor', panel()), '');
  await escribir(campo('Tamaño (px)', panel()), '');
  await pulsar(boton('Del tema', panel()));
  ir = await guardado((x) => nodo(x, 'texto00001').style === undefined);
}, 12000);

test('4: una paleta y una pareja de letras son un paso cada una y no tocan otros colores', async () => {
  const ir = conBloques();
  ir.theme.colors.accent = '#123456';
  await abrir(ir);
  await pulsar(boton('Sitio'));
  await esperar(() => host.textContent?.includes('Bosque'), 'las paletas');
  const temas = leerJson('temas.json') as {
    palettes: { id: string; colors: Record<string, string> }[];
  };
  await pulsar(boton('Bosque'));
  await pulsar(boton('Playfair Display + Source Serif 4'));
  const nuevo = await guardado((x) => x.theme.fonts.heading === 'playfair-display');
  expect(nuevo.theme.colors).toEqual({
    ...ir.theme.colors,
    ...temas.palettes.find((p) => p.id === 'forest')!.colors,
  });
  expect(boton('Bosque').getAttribute('aria-pressed')).toBe('true');
  await teclear('z', { ctrlKey: true });
  await teclear('z', { ctrlKey: true });
  await guardado((x) => x.theme.colors.primary === ir.theme.colors.primary);
}, 15000);

test('5: la biblioteca busca, enseña y sustituye la cabecera avisando', async () => {
  const cabecera = leerJson('secciones/header-1.json');
  const preguntas = leerJson('secciones/faq-1.json');
  await abrir(conBloques(), (url) =>
    url.endsWith('/templates/sections')
      ? Response.json({ header: [cabecera], faq: [preguntas] })
      : undefined,
  );
  await pulsar(boton('Insertar'));
  await pulsar(
    [...host.querySelectorAll('button')].find((b) => b.textContent?.startsWith('Ver secciones'))!,
  );
  await esperar(() => dialogo()?.querySelector('select'), 'la biblioteca');
  const d = dialogo();
  // Se busca en todas las categorías, no solo en la elegida.
  await escribir(campo('Buscar secciones', d), 'cabecera', false);
  await esperar(() => d.querySelector('iframe'), 'la vista previa');
  expect(d.querySelector('iframe')!.getAttribute('sandbox')).toBe('');
  expect(d.textContent).toContain('Sustituye a la actual en todas las páginas');
  await pulsar(boton('Insertar Cabecera', d));
  await esperar(() => !document.querySelector('[role="dialog"]'), 'cerrar la biblioteca');
  const ir = await guardado((x) => x.header !== null);
  expect(ir.header!.id).not.toBe((cabecera as { id: string }).id);
}, 15000);

test('10: copiar, cortar y pegar con el teclado, sin robar el portapapeles de un campo', async () => {
  await abrir(conBloques());
  await capa('IMAGE');
  await teclear('c', { ctrlKey: true });
  expect(host.querySelector('[role="status"]')?.textContent).toContain('Bloque copiado');
  // Escribiendo en un campo, Ctrl+V es del campo.
  await teclear('v', { ctrlKey: true }, campo('Texto alternativo', panel()));
  expect(host.querySelectorAll('[role="treeitem"]')).toHaveLength(3);
  await teclear('v', { ctrlKey: true });
  await guardado((x) => x.pages[0]!.sections[0]!.children.length === 3);
  await pulsar(boton('Cortar', panel()));
  await guardado((x) => x.pages[0]!.sections[0]!.children.length === 2);
}, 12000);

test('10: un bloque bloqueado no se corta ni se borra', async () => {
  const ir = conBloques();
  ir.pages[0]!.sections[0]!.children[1]!.locked = true;
  await abrir(ir);
  await capa('IMAGE');
  expect(boton('Cortar', panel()).disabled).toBe(true);
  await teclear('x', { ctrlKey: true });
  await teclear('Delete');
  expect(host.querySelector('[role="alert"]')?.textContent).toContain('bloqueado');
  expect(host.querySelectorAll('[role="treeitem"]')).toHaveLength(3);
}, 10000);

test('renombrar una capa con Retroceso no la borra, y Suprimir la borra una sola vez', async () => {
  await abrir(conBloques());
  await capa('IMAGE');
  const fila = () => [...host.querySelectorAll<HTMLElement>('[role="treeitem"]')].at(-1)!;
  await teclear('F2', {}, fila());
  await teclear('Backspace', {}, fila().querySelector('input')!);
  expect(host.querySelectorAll('[role="treeitem"]')).toHaveLength(3);
  await teclear('Escape', {}, fila().querySelector('input')!);
  await teclear('Delete', {}, fila());
  expect(host.querySelectorAll('[role="treeitem"]')).toHaveLength(2);
  // Un borrado, un paso: deshacer una vez lo trae de vuelta.
  await teclear('z', { ctrlKey: true });
  expect(host.querySelectorAll('[role="treeitem"]')).toHaveLength(3);
}, 10000);

test('11: un aviso lleva a su página y selecciona su bloque', async () => {
  const ir = conBloques();
  ir.pages[1]!.sections = [
    {
      ...structuredClone(ir.pages[0]!.sections[0]!),
      id: 'seccion009',
      children: [
        {
          id: 'imagen0009',
          type: 'image',
          name: 'Plato',
          src: { asset: 'borrada' },
          alt: { es: '', en: 'Dish' },
          fit: 'cover',
        },
      ],
    },
  ];
  await abrir(ir);
  await pulsar(
    [...host.querySelectorAll('footer button')].find((b) =>
      b.textContent?.startsWith('Avisos'),
    )! as HTMLElement,
  );
  const d = dialogo();
  expect(d.textContent).toContain('La imagen o el documento ya no existe');
  await pulsar(
    [...d.querySelectorAll('button')].find((b) => b.textContent?.includes('alternativo'))!,
  );
  await esperar(() => panel().textContent?.includes('Plato'), 'el bloque elegido');
  expect(document.querySelector('[role="dialog"]')).toBeNull();
}, 10000);

test('18: buscar y reemplazar enseña el resultado, deja excluir y se deshace de una vez', async () => {
  await abrir(conBloques());
  await pulsar(boton('Buscar y reemplazar'));
  const d = dialogo();
  expect(boton('Reemplazar', d).disabled).toBe(true);
  await escribir(campo('Buscar', d), 'aurora', false);
  await escribir(campo('Reemplazar por', d), 'Ocaso', false);
  expect(d.querySelector('ins')?.textContent).toContain('Ocaso');
  const casillas = [...d.querySelectorAll<HTMLInputElement>('li input[type="checkbox"]')];
  await pulsar(casillas[0]!);
  await pulsar(boton('Reemplazar', d));
  const ir = await guardado((x) => JSON.stringify(x).includes('Ocaso'));
  expect(JSON.stringify(ir).match(/Aurora/g)).toHaveLength(1);
  expect(host.querySelector('[role="status"]')?.textContent).toContain('Textos cambiados');
  await teclear('z', { ctrlKey: true });
  await guardado((x) => !JSON.stringify(x).includes('Ocaso'));
}, 12000);

test('3 y 17: subir varios ficheros, contar los que fallan, y usarlo como imagen al compartir', async () => {
  const recursos = [
    { id: 'foto-1', file: 'foto', ext: 'png', name: 'Taller.png', bytes: 2048 },
    { id: 'carta-1', file: 'carta', ext: 'pdf', name: 'Carta.pdf', bytes: 1000 },
  ];
  const borrados: string[] = [];
  await abrir(conBloques(), (url, init) => {
    if (url.includes('/assets?name=')) {
      if (url.includes('rota')) {
        return Response.json({ error: { code: 'invalid_image' } }, { status: 415 });
      }
      recursos.push({ id: 'foto-2', file: 'dos', ext: 'png', name: 'Dos.png', bytes: 10 });
      return Response.json({}, { status: 201 });
    }
    if (init?.method === 'DELETE') {
      borrados.push(url);
      return url.includes('confirm=published')
        ? new Response(null, { status: 204 })
        : Response.json({ error: { code: 'asset_published' } }, { status: 409 });
    }
    return url.endsWith('/assets') ? Response.json(recursos) : undefined;
  });
  await pulsar(boton('Sitio'));
  await pulsar(boton('SEO y Negocio'));
  await pulsar(boton('Elegir imagen'));
  const d = dialogo();
  await esperar(() => d.textContent?.includes('Taller.png'), 'la lista');
  // Para elegir una imagen no se ofrecen los PDF, y el tope está a la vista.
  expect(d.textContent).not.toContain('Carta.pdf');
  expect(d.textContent).toMatch(/hasta 20\s?M/);
  const entrada = d.querySelector<HTMLInputElement>('input[type="file"]')!;
  expect(entrada.accept).toBe('image/jpeg,image/png');
  const ficheros = [
    new File(['x'], 'dos.png', { type: 'image/png' }),
    new File(['x'], 'rota.png', { type: 'image/png' }),
    new File(['<svg/>'], 'dibujo.svg', { type: 'image/svg+xml' }),
  ];
  Object.defineProperty(entrada, 'files', { value: ficheros, configurable: true });
  await act(() => {
    entrada.dispatchEvent(new Event('change', { bubbles: true }));
  });
  await esperar(() => d.textContent?.includes('Subidos: 1'), 'la subida');
  const fallos = d.querySelector('[role="alert"]')!.textContent!;
  expect(fallos).toContain('rota.png');
  expect(fallos).toContain('dibujo.svg');
  // Lo usa la web publicada: se vuelve a preguntar, y solo entonces se borra.
  await pulsar(boton('Eliminar Taller.png', d));
  const confirmar = () =>
    [...document.querySelectorAll('[role="alertdialog"], [role="dialog"]')].at(-1)!;
  await pulsar(boton('Eliminar', confirmar()));
  await esperar(
    () => confirmar().textContent?.includes('La web publicada todavía usa'),
    'el segundo aviso',
  );
  await pulsar(boton('Eliminar', confirmar()));
  await esperar(() => borrados.length === 2, 'el borrado');
  expect(borrados[1]).toEndWith('?confirm=published');
  await pulsar(boton('Usar Dos.png', d));
  const ir = await guardado((x) => x.seo.og_image !== undefined);
  expect(ir.seo.og_image).toEqual({ asset: 'foto-2' });
  expect(host.textContent).toContain('aurora.test');
}, 20000);
