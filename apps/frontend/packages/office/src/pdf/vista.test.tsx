/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * CÓMO SE MIRA EL DOCUMENTO, con el visor montado de verdad: el papel, el giro, los
 * hallazgos, volver a donde se estaba, deshacer, seguir donde se dejó, bajar solo y
 * presentar. Y lo que más importa: que nada de eso sale en papel. También las imágenes y los
 * textos de sus páginas, con su herramienta.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, beforeEach, describe, expect, spyOn, test } from 'bun:test';
import { render } from 'preact';
import { docsT, type DocsKey } from '../i18n';
import type {
  Contenido,
  Articulo,
  DestinoConNombre,
  FuenteDelDocumento,
  MarcadoresPropuestos,
} from './api';
import type { CambiosDeEtiquetas } from './accesibilidad';
import { Arbol, nodo } from './etiquetasDePrueba';
import { fuenteDelServidor, type FuentePdf } from './fuente';
import { PdfApp } from './PdfApp';
import { ESPERA_AL_ESCRIBIR } from './ResaltarHallazgos';

if (typeof document === 'undefined') GlobalRegistrator.register();

const t = docsT('es');
const tick = (ms = 0): Promise<void> => new Promise((r) => setTimeout(r, ms));
async function hasta(cumple: () => unknown, que: string): Promise<void> {
  for (let i = 0; i < 300; i++) {
    if (cumple()) return;
    await tick(5);
  }
  throw new Error(`no llega: ${que}`);
}

const contenido = (cambios: Partial<Contenido> = {}): Contenido =>
  ({
    paginas: Array.from({ length: 9 }, (_, i) => ({
      numero: i + 1,
      ancho: 600,
      alto: 800,
      rotacion: 0,
      caja: [0, 0, 600, 800],
    })),
    total: 9,
    anotaciones: [{ pagina: 0, tipo: 'nota', rect: [10, 10, 30, 30], texto: 'Hola' }],
    permisos: {
      Imprimir: true,
      Modificar: true,
      Copiar: true,
      Anotar: true,
      RellenarCampos: true,
      Accesibilidad: true,
      Ensamblar: true,
      ImprimirEnAlta: true,
      SoloConClaveDeDueno: false,
    },
    huella: {},
    ...cambios,
  }) as unknown as Contenido;

let doc: Contenido;
let montado: HTMLElement;
let pedidos: { url: string; cuerpo: Record<string, unknown> }[] = [];
let versiones: number[] = [];
let impreso = '';
let sinReleer = false;
/** Cuántas hay en la primera página. */
let formas = 1;
/** Lo que dice el panel de editar. */
let analisis: { num_imagenes: number; avisos: string[] };
/** Lo que tarda en llegar el dibujo de las páginas. */
let sinDibujo: Promise<void> | null = null;
/** Lo que tardan en leerse los objetos. */
let sinObjetos: Promise<void> | null = null;
let falla = false;
/** Sus destinos con nombre. */
let destinos: DestinoConNombre[] = [];
/** Y sus artículos. */
let articulos: Articulo[] = [];
/** El índice que saldría de los títulos. */
let propuesta: MarcadoresPropuestos;
/** Lo que pesa menos al comprimir, en %. */
let ahorro = 0;
/** Si las páginas vienen pintadas, como imagen. */
let pintadas = false;
/** Lo que tarda en guardarse un cambio. */
let sinGuardarse: Promise<void> | null = null;
/** Las palabras dudosas del OCR, por página. */
let dudosas: { pagina: number; palabras: { n: number; texto: string }[] }[] = [];
/** Sus fuentes; con `null`, no se dejan leer. */
let fuentes: FuenteDelDocumento[] | null = [];
/** Las etiquetas de accesibilidad del documento. */
let arbol = new Arbol([]);
const fetchOriginal = globalThis.fetch;
const printOriginal = window.print;

const json = (cuerpo: unknown): Response =>
  new Response(JSON.stringify(cuerpo), { headers: { 'content-type': 'application/json' } });

const anchoOriginal = Object.getOwnPropertyDescriptor(HTMLElement.prototype, 'clientWidth')!;

beforeEach(() => {
  localStorage.clear();
  pedidos = [];
  versiones = [1];
  impreso = '';
  [sinReleer, pintadas] = [false, false];
  formas = 1;
  [sinDibujo, sinObjetos] = [null, null];
  analisis = { num_imagenes: 2, avisos: ['avisoSubconjunto'] };
  falla = false;
  propuesta = { marcadores: [], de_etiquetas: false, leidas: 9 };
  ahorro = 0;
  [fuentes, destinos, articulos] = [[], [], []];
  sinGuardarse = null;
  dudosas = [];
  arbol = new Arbol([nodo('H1', 'Acta'), nodo('Figure'), nodo('Figure')]);
  doc = contenido();
  globalThis.fetch = (async (url: string, init?: RequestInit) => {
    const cuerpo = JSON.parse(String(init?.body ?? '{}')) as Record<string, unknown>;
    if (init?.body) pedidos.push({ url: String(url), cuerpo });
    if (String(url).includes('pdf-firmas')) return json({ received: [], sent: [] });
    if (String(url).includes('pdf-versiones')) {
      if (!init?.body)
        return json({ versions: versiones.map((version, i) => ({ version, isCurrent: i === 0 })) });
      versiones.unshift(versiones[0]! + 1);
      return json({ ok: true });
    }
    if (String(url).includes('pdf-aplicar')) {
      if (falla) return new Response('{}', { status: 500 });
      if (sinGuardarse) await sinGuardarse;
      if (cuerpo.op === 'rellenar') {
        // El motor puede dejar de otra manera lo que se le manda.
        const datos = cuerpo.datos as Record<string, string>;
        doc = {
          ...doc,
          campos: doc.campos!.map((c) => ({
            ...c,
            valor: datos[c.nombre]?.trim() ?? c.valor ?? '',
          })),
        };
      }
      if (cuerpo.op === 'etiquetas') arbol.aplicar(cuerpo.datos as CambiosDeEtiquetas);
      versiones.unshift(versiones[0]! + 1);
      if (cuerpo.op === 'comprimir') return json({ path: '/a.pdf', ahorro, bytes: 2048 });
      if (cuerpo.op === 'reconocer-texto')
        return json({ path: '/a (con texto).pdf', copia: true, ocrPaginas: 2 });
      if (cuerpo.op === 'escaneos')
        return json({
          path: '/a (mejorado).pdf',
          copia: true,
          escaneos: { enderezadas: '1-3', limpias: '' },
        });
      return json({ path: '/a.pdf', ...(cuerpo.op === 'editar-imagen' ? { reemplazos: 3 } : {}) });
    }
    if (cuerpo.op === 'contenido')
      return sinReleer && versiones.length > 1 ? new Response(null, { status: 502 }) : json(doc);
    if (cuerpo.op === 'imagenes')
      return json({
        imagenes: [{ id: '7', pagina: 0, rect: [10, 10, 90, 90], ancho: 8, alto: 8 }],
      });
    if (cuerpo.op === 'objetos') {
      if (sinObjetos) await sinObjetos;
      return json({
        objetos: Array.from({ length: formas }, (_, i) => ({
          id: `${i}`,
          pagina: 0,
          rect: [10, 10, 90, 90],
          tipo: 'forma',
          trazo: '#000000',
          grosor: 1,
        })),
      });
    }
    if (cuerpo.op === 'textos')
      return json({
        textos: [
          {
            id: '7',
            pagina: 0,
            texto: 'Hola',
            rect: [50, 688.5, 150, 700],
            ancho: 100,
            alto: 11.5,
            tamano: 10,
            interlineado: 12,
            alinear: 'izquierda',
          },
        ],
      });
    if (cuerpo.op === 'calcular')
      return json({ valores: { dias: '14' }, visibles: { dias: '14 días' } });
    if (cuerpo.op === 'estado-ocr')
      return json({
        disponible: true,
        idiomas: ['spa'],
        paginas_sin_texto: [1],
        paginas_reconocidas: dudosas.map((p) => p.pagina),
      });
    if (cuerpo.op === 'repasar')
      return json({
        paginas: dudosas.map(({ pagina, palabras }) => ({
          pagina,
          palabras: palabras.map((p) => ({ ...p, rect: [50, 700, 90, 712] })),
        })),
        siguiente: -1,
      });
    if (cuerpo.op === 'accesibilidad') return json(arbol.informe());
    if (cuerpo.op === 'comprobar-imprenta')
      return json({
        paginas: 9,
        limites: { ppp: 225, ppplinea: 550, sangre: 3, margen: 3, tinta: 330 },
        ancho: 210,
        alto: 297,
        tintas: null,
        problemas: [
          {
            codigo: 'imagenBorrosa',
            nivel: 'error',
            veces: 1,
            sitios: [{ pagina: 1, rect: [10, 20, 110, 90], valor: 96 }],
          },
        ],
      });
    if (cuerpo.op === 'acciones')
      return json({
        acciones: [
          {
            id: 'c1',
            tipo: 'JavaScript',
            donde: 'campo',
            nombre: 'total',
            evento: 'validar',
            pagina: 1,
            rect: [10, 20, 110, 90],
            codigo: 'raro();',
          },
        ],
        total: 1,
        saltos: 0,
      });
    if (cuerpo.op === 'proponer-indice') return json(propuesta);
    if (cuerpo.op === 'verificar')
      return json({
        firmas: [{ nombre: 'Ana', veredicto: 'valida', cambios: { alcance: 'otros' } }],
        anclas: true,
      });
    if (cuerpo.op === 'comparar')
      return json({
        paginas_a: 1,
        paginas_b: 9,
        hojas_a: doc.paginas.slice(0, 1),
        filas: [{ a: 1, b: 1 }],
        cambios: [{ tipo: 'texto', hace: 'anadido', a: {}, b: { texto: 'una cláusula' } }],
        iguales: false,
      });
    if (cuerpo.op === 'destinos') return json({ destinos, total: destinos.length });
    if (cuerpo.op === 'articulos') return json({ articulos });
    if (cuerpo.op === 'espacio')
      return json({
        total: 4096,
        imagenes: 3072,
        fuentes: 0,
        contenido: 512,
        adjuntos: 0,
        otros: 512,
      });
    if (cuerpo.op === 'fuentes')
      return fuentes ? json({ fuentes }) : new Response('{}', { status: 500 });
    if (cuerpo.op === 'analizar-edicion') return json(analisis);
    if (cuerpo.op === 'buscar-zonas')
      return json({
        coincidencias: [
          { pagina: 0, zonas: [[10, 700, 60, 712]], texto: 'plazo' },
          { pagina: 4, zonas: [[10, 100, 60, 112]], texto: 'plazo' },
          {
            pagina: 4,
            zonas: [[10, 50, 60, 62]],
            texto: 'plazo',
            antes: 'fin del ',
            despues: ' ya',
          },
          ...((cuerpo.busqueda as { comentarios?: boolean }).comentarios
            ? [{ pagina: 0, zonas: [[10, 10, 30, 30]], texto: 'Hola', comentario: 0 }]
            : []),
          ...((cuerpo.busqueda as { marcadores?: boolean }).marcadores
            ? [{ pagina: -1, zonas: [], texto: 'Plazos', marcador: 0 }]
            : []),
        ],
      });
    if (cuerpo.op === 'render') {
      if (sinDibujo) await sinDibujo;
      const [a, b = a] = String(cuerpo.paginas).split('-').map(Number) as [number, number?];
      const paginas: Record<string, string> = {};
      const mapa = pintadas ? `<image data-mapa="${2 * Number(cuerpo.escala)}"/>` : '';
      const ver =
        (cuerpo.anotaciones ? ` data-ver="${String(cuerpo.anotaciones)}"` : '') +
        (cuerpo.lineas ? ` data-lineas="${String(cuerpo.lineas)}"` : '');
      const v = versiones[0];
      for (let n = a; n <= b; n++)
        paginas[n] =
          `<svg data-n="${n}" data-v="${v}"${ver}><g id="sypdf-h-p${n}"></g>${mapa}</svg>`;
      return json({ paginas, total: doc.total });
    }
    return json({ paginas: [] });
  }) as typeof fetch;
  window.print = () => {
    impreso = document.querySelector('[data-impresion]')?.outerHTML ?? '';
    window.dispatchEvent(new Event('afterprint'));
  };
});

afterEach(() => {
  globalThis.fetch = fetchOriginal;
  window.print = printOriginal;
  Object.defineProperty(HTMLElement.prototype, 'clientWidth', anchoOriginal);
  render(null, montado);
  document.body.innerHTML = '';
});

async function abrir(mas: { repasar?: boolean; fuente?: FuentePdf } = {}): Promise<void> {
  montado = document.createElement('div');
  document.body.appendChild(montado);
  render(<PdfApp path="/a.pdf" locale="es" autor="Ana" persona="ana" {...mas} />, montado);
  await hasta(() => montado.querySelector('[data-pagina="1"] svg[data-n]'), 'la página 1');
}

const texto = (): string => document.body.textContent ?? '';
const boton = (rotulo: string): HTMLButtonElement => {
  const b = [...document.querySelectorAll<HTMLButtonElement>('button')].filter(
    (x) => (x.getAttribute('aria-label') ?? x.textContent?.trim()) === rotulo,
  );
  if (!b.length) throw new Error(`no hay botón «${rotulo}»`);
  return b.at(-1)!;
};
/** El diálogo de una pregunta va en el idioma de la suite: el botón de guardar es el último. */
const guardarPregunta = async (): Promise<void> => {
  const dialogo = document.querySelector('#sytue-prompt')!.closest('[role=dialog]')!;
  [...dialogo.querySelectorAll('button')].at(-1)!.click();
  await tick();
};
const pulsar = async (rotulo: string): Promise<void> => {
  boton(rotulo).click();
  await tick(20);
};
const tecla = async (key: string, o: KeyboardEventInit = {}): Promise<void> => {
  // El visor escucha el teclado desde un efecto, que corre un fotograma después de pintar.
  await tick(60);
  document.body.dispatchEvent(
    new KeyboardEvent('keydown', { key, bubbles: true, cancelable: true, ...o }),
  );
  await tick(20);
};
const escribir = async (campo: HTMLInputElement | HTMLSelectElement, valor: string) => {
  campo.value = valor;
  campo.dispatchEvent(
    new Event(campo.tagName === 'SELECT' ? 'change' : 'input', { bubbles: true }),
  );
  await tick(20);
};
/** Si hay algo así en la página (y no el nodo, que al fallar se imprime entero). */
const hay = (selector: string): boolean => document.querySelector(selector) !== null;
const paginaActual = (): string =>
  document.querySelector<HTMLInputElement>(`input[aria-label="${t('pdf.page.current')}"]`)!.value;
/** La hoja de la página 1 y el dibujo del motor que lleva dentro. */
const hoja = () => montado.querySelector<HTMLElement>('[data-pagina="1"] > div')!;
const dibujo = () => hoja().querySelector<HTMLElement>('svg[data-n]')!.parentElement!;

test('el papel de noche, el giro y lo buscado son de la pantalla: al papel no llegan', async () => {
  await abrir();
  await pulsar(t('ribbon.tab.view'));
  await escribir(
    document.querySelector<HTMLSelectElement>(`select[aria-label="${t('pdf.view.paper')}"]`)!,
    'noche',
  );
  expect(dibujo().getAttribute('style')).toContain('invert');
  await pulsar(t('pdf.view.rotate'));
  expect(hoja().getAttribute('style')).toContain('rotate(90deg)');
  await tecla('f', { ctrlKey: true });
  await escribir(document.querySelector<HTMLInputElement>('input[type="search"]')!, 'plazo');
  await hasta(() => document.querySelector('[data-hallazgo="actual"]'), 'lo hallado');

  await tecla('p', { ctrlKey: true });
  await hasta(() => impreso, 'la impresión');
  expect(impreso).toContain('data-hoja-impresa="9"');
  expect(impreso).not.toMatch(/invert|rotate|sepia|hallazgo|1a1a1a/);
  // El papel se recuerda, y es de quien mira.
  expect(localStorage.getItem('sytue.docs.ana.pdfModo')).toBe('"noche"');
});

describe('la vista dividida', () => {
  const ventanas = () => [...montado.querySelectorAll<HTMLElement>('[data-herramienta]')];
  const activa = () => ventanas().findIndex((v) => v.getAttribute('aria-current') === 'true');
  const barra = () => montado.querySelector<HTMLElement>('[role="separator"][aria-valuenow]');
  const zoom = (v: HTMLElement) =>
    parseFloat(v.querySelector<HTMLElement>('[data-pagina="1"] > div')!.style.width);
  const dividir = async (como: string) => {
    if (!hay('[data-division]')) await pulsar(t('ribbon.tab.view'));
    await escribir(document.querySelector<HTMLSelectElement>('[data-division] select')!, como);
  };
  const activar = async (v: HTMLElement) => {
    v.dispatchEvent(new PointerEvent('pointerdown', { bubbles: true }));
    await tick(20);
  };

  test('el mismo documento en dos sitios, y la cinta y el teclado van al activo', async () => {
    await abrir();
    await tecla('End');
    await hasta(() => hay('[data-pagina="9"] svg[data-n]'), 'la página 9');
    pedidos = [];
    await dividir('lados');
    const [una, otra] = ventanas() as [HTMLElement, HTMLElement];
    expect(activa()).toBe(0);
    // Nada se vuelve a leer ni a dibujar: es lo que ya había.
    expect(otra.querySelector('[data-pagina="9"] svg[data-n]')).not.toBeNull();
    expect(pedidos).toEqual([]);
    // Un `url(#…)` va al primero que se llame así, y el que no se ve no pinta nada.
    await pulsar(t('pdf.loupe'));
    const ids = [...montado.querySelectorAll('[id^="sypdf-"]')].map((x) => x.id);
    expect(new Set(ids).size).toBe(ids.length);
    await pulsar(t('pdf.loupe'));

    await activar(otra);
    expect([ventanas()[0] === una, activa(), paginaActual()]).toEqual([true, 1, '9']);
    const antes = zoom(una);
    await pulsar(t('pdf.zoom.in'));
    await tecla('Home');
    expect([zoom(una), zoom(otra) > antes, paginaActual()]).toEqual([antes, true, '1']);
    await activar(una);
    expect(paginaActual()).toBe('9');

    // Al dejarla queda la activa, y la otra se cierra.
    await dividir('altos');
    expect(barra()!.getAttribute('aria-orientation')).toBe('horizontal');
    await dividir('');
    expect([ventanas().length, ventanas()[0] === una, activa()]).toEqual([1, true, -1]);
  });

  test('lo escrito en un campo se ve en las dos, y sus casillas no se quitan la marca', async () => {
    const sitio = (orden: number, y: number, mas = {}) => ({
      pagina: 0,
      orden,
      rect: [10, y, 100, y + 12] as [number, number, number, number],
      ...mas,
    });
    const suelto = { ...sitio(0, 10), obligatorio: false, solo_lectura: false };
    doc = contenido({
      campos: [
        { ...suelto, nombre: 'nombre', tipo: 'texto', sitios: [sitio(0, 10)] },
        {
          ...suelto,
          nombre: 'sexo',
          tipo: 'opcion',
          opciones: ['a', 'b'],
          sitios: [sitio(1, 40, { valor: 'a' }), sitio(2, 60, { valor: 'b' })],
        },
      ],
    });
    await abrir();
    await dividir('lados');
    const en = (v: HTMLElement, orden: number) =>
      v.querySelector<HTMLInputElement>(`[data-orden="${orden}"]`)!;
    const [una, otra] = ventanas() as [HTMLElement, HTMLElement];
    en(una, 0).focus();
    await escribir(en(una, 0), 'Ada');
    expect(en(otra, 0).value).toBe('Ada');
    en(una, 2).click();
    await tick(20);
    expect([una, otra].map((v) => en(v, 2).checked)).toEqual([true, true]);
    expect(en(una, 2).name).toBe(en(una, 1).name);
  });

  test('con una herramienta, en la que no es la activa solo se mira', async () => {
    await abrir();
    await dividir('lados');
    await pulsar(t('pdf.ribbon.tab.annotate'));
    await pulsar(t('pdf.tool.rect'));
    expect(ventanas().map((v) => v.dataset.herramienta)).toEqual(['rectangulo', 'mano']);
    await activar(ventanas()[1]!);
    expect(ventanas().map((v) => v.dataset.herramienta)).toEqual(['mano', 'rectangulo']);
  });

  test('la barra se mueve con las flechas, y ninguna se queda sin sitio', async () => {
    await abrir();
    await dividir('lados');
    const pulsarEn = async (key: string) => {
      barra()!.dispatchEvent(new KeyboardEvent('keydown', { key, bubbles: true }));
      await tick(20);
      return barra()!.getAttribute('aria-valuenow');
    };
    expect(barra()!.getAttribute('aria-valuenow')).toBe('50');
    expect(await pulsarEn('ArrowLeft')).toBe('45');
    expect(await pulsarEn('ArrowUp')).toBe('45');
    expect(await pulsarEn('End')).toBe('85');
    expect(await pulsarEn('ArrowRight')).toBe('85');
    expect(await pulsarEn('Home')).toBe('15');
  });

  test('en cuatro, las filas van a lo alto y las columnas a lo ancho, con un zoom', async () => {
    await abrir();
    await dividir('cuatro');
    const v = ventanas();
    expect([
      v.length,
      activa(),
      montado.querySelectorAll('[role="separator"][aria-valuenow]').length,
    ]).toEqual([4, 0, 2]);
    const mover = (i: number, arriba: number, izquierda: number) => {
      [v[i]!.scrollTop, v[i]!.scrollLeft] = [arriba, izquierda];
      v[i]!.dispatchEvent(new Event('scroll'));
    };
    const van = () => v.map((x) => [x.scrollTop, x.scrollLeft]);
    mover(3, 700, 40);
    expect(van()).toEqual([
      [0, 0],
      [0, 40],
      [700, 0],
      [700, 40],
    ]);
    // Lo que avisan las que se han movido con ella no la devuelve a donde estaba.
    v[3]!.scrollTop = 760;
    v[2]!.dispatchEvent(new Event('scroll'));
    expect(v[3]!.scrollTop).toBe(760);
    v[3]!.dispatchEvent(new Event('scroll'));
    expect(v[2]!.scrollTop).toBe(760);
    // Y volver a donde la dejó otra también se sigue.
    mover(2, 500, 0);
    mover(2, 760, 0);
    expect(v[3]!.scrollTop).toBe(760);

    const antes = zoom(v[0]!);
    await pulsar(t('pdf.zoom.in'));
    expect(zoom(v[0]!)).toBeGreaterThan(antes);
    expect(new Set(v.map(zoom)).size).toBe(1);

    // Al volver a dos queda la activa y la que iba por otro sitio.
    await activar(v[1]!);
    await dividir('altos');
    expect([ventanas().length, ventanas()[0] === v[1], ventanas()[1] === v[2]]).toEqual([
      2,
      true,
      true,
    ]);
    await activar(v[2]!);
    await dividir('');
    expect([ventanas().length, ventanas()[0] === v[2]]).toEqual([1, true]);
  });

  test('en una columna no la hay, y en un teléfono tampoco', async () => {
    await abrir();
    await dividir('lados');
    await pulsar(t('pdf.view.reflow'));
    await hasta(() => ventanas().length === 1, 'la columna');
    await dividir('lados');
    await hasta(() => ventanas().length === 2, 'las dos ventanas');
    expect(texto()).toContain(t('pdf.view.reflow.leave'));
    render(null, montado);

    const mirar = window.matchMedia;
    window.matchMedia = ((q: string) => ({
      matches: q === '(width < 48rem)',
      media: q,
      addEventListener: () => undefined,
      removeEventListener: () => undefined,
    })) as unknown as typeof window.matchMedia;
    try {
      await abrir();
      await dividir('lados');
      await tick(60);
      expect(ventanas().length).toBe(1);
    } finally {
      window.matchMedia = mirar;
    }
  });
});

test('una dirección escrita se pulsa como un enlace, pero no se ofrece a cambiarla', async () => {
  const en = (y: number, url: string) => ({
    pagina: 0,
    rect: [100, y, 200, y + 20] as [number, number, number, number],
    url,
    destino: -1,
  });
  doc = contenido({
    enlaces: [en(700, 'https://enlace.example')],
    direcciones: [en(600, 'mailto:ana@escrita.example')],
  });
  await abrir();
  const pulsables = () => [...hoja().querySelectorAll('a')].map((a) => a.getAttribute('href'));
  expect(pulsables()).toEqual(['https://enlace.example', 'mailto:ana@escrita.example']);
  expect(montado.querySelectorAll('[data-pagina="2"] a').length).toBe(0);
  await pulsar(t('pdf.ribbon.tab.annotate'));
  await pulsar(t('pdf.tool.link'));
  expect(pulsables()).toEqual([]);
  const cambiables = [...hoja().querySelectorAll('button')].map((b) => b.title);
  expect(cambiables.filter((x) => x.includes('example'))).toEqual([
    t('pdf.link.edit', { dest: 'https://enlace.example' }),
  ]);
});

test('un enlace a un destino con nombre: se elige de los que hay y se guarda por él', async () => {
  destinos = [
    { id: 'Yg==', nombre: 'b', pagina: 3 },
    { id: 'YQ==', nombre: 'a', pagina: 1 },
  ];
  doc = contenido({
    destinos: 2,
    enlaces: [{ pagina: 0, rect: [100, 700, 200, 720], destino: 3, nombrado: 'Yg==' }],
  });
  await abrir();
  await pulsar(t('pdf.ribbon.tab.annotate'));
  await pulsar(t('pdf.tool.link'));
  [...hoja().querySelectorAll('button')].find((b) => b.title.includes('4'))!.click();
  await hasta(() => hay('#sytue-prompt'), 'el diálogo');
  const campo = document.querySelector<HTMLInputElement>('#sytue-prompt')!;
  const elegir = document.querySelector<HTMLSelectElement>('#sytue-prompt-elegir')!;
  expect([campo.value, elegir.value]).toEqual(['#b', '#b']);
  expect([...elegir.options].map((o) => o.value)).toEqual(['', '#a', '#b']);
  elegir.value = '#a';
  elegir.dispatchEvent(new Event('change', { bubbles: true }));
  await hasta(() => campo.value === '#a', 'el elegido en el campo');
  await guardarPregunta();
  await hasta(() => aplicado().length === 1, 'el pedido');
  expect(aplicado()).toMatchObject([
    { op: 'enlaces', datos: { cambiar: [{ indice: 0, destino: 1, nombrado: 'YQ==' }] } },
  ]);
});

test('girar suelta la herramienta, y coger una endereza la vista y lo dice', async () => {
  await abrir();
  expect(hay('[data-comentario]')).toBe(true);
  await pulsar(t('pdf.ribbon.tab.annotate'));
  await pulsar(t('pdf.tool.rect'));
  await pulsar(t('ribbon.tab.view'));
  await pulsar(t('pdf.view.rotate'));
  expect(hoja().getAttribute('style')).toContain('rotate(90deg)');
  // Los comentarios se eligen y se arrastran midiendo sobre la hoja derecha.
  expect(hay('[data-comentario]')).toBe(false);
  await pulsar(t('pdf.ribbon.tab.annotate'));
  await pulsar(t('pdf.tool.rect'));
  await hasta(() => !hoja().getAttribute('style')?.includes('rotate'), 'la vista derecha');
  expect(texto()).toContain(t('pdf.view.straight'));
});

test('F3 va de un hallazgo a otro y da la vuelta; al borrar lo buscado, la hoja queda limpia', async () => {
  await abrir();
  await pulsar(t('ribbon.tab.view'));
  await tecla('f', { ctrlKey: true });
  const campo = document.querySelector<HTMLInputElement>('input[type="search"]')!;
  await escribir(campo, 'plazo');
  await hasta(() => document.querySelector('[data-hallazgo="actual"]'), 'lo hallado');
  expect(pedidos.find((p) => p.cuerpo.op === 'buscar-zonas')?.cuerpo.busqueda).toEqual({
    textos: ['plazo'],
    palabra_entera: false,
    distinguir_mayusculas: false,
    comentarios: false,
    marcadores: false,
    contexto: true,
  });
  expect(texto()).toContain(t('find.position', { index: 1, total: 3 }));
  await tecla('F3');
  expect(texto()).toContain(t('find.position', { index: 2, total: 3 }));
  expect(paginaActual()).toBe('5');
  await tecla('F3', { shiftKey: true });
  await tecla('F3', { shiftKey: true });
  expect(texto()).toContain(t('find.position', { index: 3, total: 3 }));
  await escribir(campo, '');
  await hasta(() => !hay('[data-hallazgo]'), 'la hoja limpia');
});

describe('ocultar los comentarios', () => {
  const lineas = { tipo: 'Ink', rect: [10, 10, 30, 30], texto: 'Hola' };
  const comentarios = () => document.querySelectorAll('[data-comentario]').length;
  const ultimo = () => pedidos.filter((p) => p.cuerpo.op === 'render').at(-1)?.cuerpo.anotaciones;
  const ocultar = async () => {
    await pulsar(t('ribbon.tab.view'));
    await pulsar(t('comments.hide'));
    await hasta(() => ultimo() === 'comentarios-ocultos', 'el dibujo sin ellos');
  };
  /** Vuelven a verse. */
  const seVen = async () => {
    await hasta(() => ultimo() === undefined, 'el dibujo con ellos');
    await pulsar(t('ribbon.tab.view'));
    expect(boton(t('comments.hide')).getAttribute('aria-pressed')).toBe('false');
  };
  beforeEach(() => {
    doc = contenido({ anotaciones: [{ pagina: 0, ...lineas }] } as Partial<Contenido>);
  });

  test('ni se dibujan ni se cogen, y el documento no cambia', async () => {
    await abrir();
    expect(comentarios()).toBe(1);
    document
      .querySelector('[data-comentario]')!
      .dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true }));
    await tick(20);
    await ocultar();
    expect(comentarios()).toBe(0);
    // Al papel van: lo que sale en él se elige al imprimir.
    await tecla('p', { ctrlKey: true });
    await hasta(() => impreso, 'la impresión');
    expect(impreso).toContain('data-n="1"');
    expect(impreso).not.toContain('data-ver');
    await pulsar(t('comments.show'));
    await seVen();
    expect(comentarios()).toBe(1);
    expect(pedidos.some((p) => p.url.includes('pdf-aplicar'))).toBe(false);
    // El que estaba elegido se ha soltado: si no, los habría vuelto a enseñar.
    expect(document.querySelector('[data-comentario][aria-pressed="true"]') === null).toBe(true);
  });

  // VISTO EN ROJO (2026-12-30): con la máquina ocupada, elegir uno los volvía a enseñar después de
  // haber pulsado «Ocultar».
  test('ocultarlos nada más elegir uno los oculta', async () => {
    await abrir();
    await pulsar(t('ribbon.tab.view'));
    const uno = document.querySelector('[data-comentario]')!;
    uno.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true }));
    // Solo microtareas: ya está pintado como elegido y no ha pasado ni un fotograma.
    for (let i = 0; i < 50 && !hay('[data-comentario][aria-pressed="true"]'); i++)
      await Promise.resolve();
    expect(hay('[data-comentario][aria-pressed="true"]')).toBe(true);
    await pulsar(t('comments.hide'));
    await hasta(() => ultimo() === 'comentarios-ocultos', 'el dibujo sin ellos');
    expect(comentarios()).toBe(0);
  });

  test('lo que se estaba dibujando al ocultarlos no vale', async () => {
    await abrir();
    let llega = () => undefined as void;
    sinDibujo = new Promise<void>((r) => (llega = r));
    await tecla('End');
    await hasta(
      () => pedidos.some((p) => p.cuerpo.paginas === '9-9' || p.cuerpo.paginas === '8-9'),
      'la 9',
    );
    sinDibujo = null;
    await pulsar(t('ribbon.tab.view'));
    await pulsar(t('comments.hide'));
    const sinEllos = () => hay('[data-pagina="9"] [data-ver="comentarios-ocultos"]');
    await hasta(sinEllos, 'la 9 sin ellos');
    llega();
    await tick(30);
    expect(sinEllos()).toBe(true);
  });

  test('ir a uno desde la lista los vuelve a enseñar', async () => {
    await abrir();
    await ocultar();
    [...document.querySelectorAll<HTMLElement>('[role="tab"]')]
      .find((x) => x.textContent?.startsWith(t('pdf.panel.comments')))!
      .click();
    await tick(20);
    await pulsar(t('pdf.comments.goto'));
    await seVen();
  });

  test('la goma los enseña, y ocultarlos la suelta', async () => {
    await abrir();
    await ocultar();
    await pulsar(t('pdf.ribbon.tab.annotate'));
    await pulsar(t('drawing.tool.eraser'));
    await seVen();
    await pulsar(t('comments.hide'));
    await tick(20);
    expect(boton(t('comments.show')).getAttribute('aria-pressed')).toBe('true');
    await pulsar(t('pdf.ribbon.tab.annotate'));
    expect(boton(t('drawing.tool.eraser')).getAttribute('aria-pressed')).toBe('false');
  });

  test('encontrar uno los enseña, y mientras no se ven no queda señalado', async () => {
    doc = contenido({
      anotaciones: [
        { pagina: 0, ...lineas },
        // Tapa el segundo «plazo»: es él quien lo ha escrito.
        { pagina: 4, tipo: 'FreeText', rect: [0, 90, 100, 120], texto: 'plazo' },
      ],
    } as Partial<Contenido>);
    await abrir();
    await pulsar(t('ribbon.tab.view'));
    await tecla('f', { ctrlKey: true });
    await escribir(document.querySelector<HTMLInputElement>('input[type="search"]')!, 'plazo');
    const senalados = () => document.querySelectorAll('[data-pagina="5"] [data-hallazgo]').length;
    await hasta(() => senalados() === 2, 'lo hallado');
    await pulsar(t('comments.hide'));
    expect(senalados()).toBe(1);
    await tecla('F3', { shiftKey: true }); // el tercero, que es texto de la página
    await tick(20);
    expect(hay('[data-comentario]')).toBe(false);
    await tecla('F3', { shiftKey: true });
    await hasta(() => senalados() === 2, 'que se vean');
    expect(boton(t('comments.hide')).getAttribute('aria-pressed')).toBe('false');
  });
});

test('las líneas finas son de la pantalla: ni al papel ni a lo recortado llegan, y se recuerdan', async () => {
  const FINAS = t('pdf.view.thinLines');
  const comoSePide = () =>
    pedidos
      .filter((p) => p.cuerpo.op === 'render')
      .map((p) => [p.cuerpo.lineas, p.cuerpo.anotaciones]);
  const seVen = () => hay('[data-pagina="1"] svg[data-lineas="finas"]');
  await abrir();
  await pulsar(t('ribbon.tab.view'));
  await pulsar(t('pdf.view.rotate'));
  pedidos = [];
  await pulsar(FINAS);
  await hasta(seVen, 'la página con las líneas finas');
  expect(new Set(comoSePide().map(String))).toEqual(new Set(['finas,']));
  // Es solo cómo se dibuja: la vista sigue girada.
  expect(hoja().style.transform).toBe('rotate(90deg)');
  expect(boton(FINAS).getAttribute('aria-pressed')).toBe('true');
  await pulsar(t('comments.hide'));
  await hasta(
    () => seVen() && hay('[data-pagina="1"] svg[data-ver="comentarios-ocultos"]'),
    'las dos cosas',
  );
  await pulsar(t('comments.show'));

  await tecla('p', { ctrlKey: true });
  await hasta(() => impreso, 'la impresión');
  expect(impreso).toContain('data-n="9"');
  expect(impreso).not.toContain('data-lineas');

  // Al llevarse un trozo como imagen, tampoco.
  pedidos = [];
  await pulsar(t('pdf.ribbon.tab.form'));
  await pulsar(t('pdf.tool.snapshot'));
  await hasta(seVen, 'la página');
  const caja = { left: 0, top: 0, right: 600, bottom: 800, width: 600, height: 800, x: 0, y: 0 };
  hoja().getBoundingClientRect = () => caja as DOMRect;
  const capa = hoja().querySelector('svg.cursor-crosshair')!;
  for (const [tipo, x] of [
    ['down', 10],
    ['move', 200],
    ['up', 200],
  ] as const) {
    capa.dispatchEvent(
      new PointerEvent(`pointer${tipo}`, { bubbles: true, pointerId: 1, clientX: x, clientY: x }),
    );
    await tick(20);
  }
  await hasta(() => comoSePide().length > 0, 'la página para recortarla');
  expect(comoSePide()).toEqual([[undefined, undefined]]);
  render(null, montado);

  pedidos = [];
  await abrir();
  expect(seVen()).toBe(true);
  await pulsar(t('ribbon.tab.view'));
  await pulsar(FINAS);
  await hasta(() => !seVen(), 'la página como es');
  render(null, montado);
  await abrir();
  expect(seVen()).toBe(false);
});

describe('la lista de lo encontrado', () => {
  const filas = () => [...document.querySelectorAll<HTMLButtonElement>('[data-resultados] button')];
  /** Dónde está y lo que dice cada uno, con un asterisco en el que se mira. */
  const dicen = () =>
    filas().map(
      (f) =>
        [...f.children].map((x) => x.textContent).join('|') +
        (f.getAttribute('aria-current') === 'true' ? '*' : ''),
    );
  const buscarPlazo = async () => {
    await pulsar(t('ribbon.tab.view'));
    await tecla('f', { ctrlKey: true });
    await escribir(document.querySelector<HTMLInputElement>('input[type="search"]')!, 'plazo');
    await hasta(() => filas().length === 3, 'la lista');
  };
  const casilla = async (clave: Parameters<typeof t>[0]) => {
    [...document.querySelectorAll('label')]
      .find((x) => x.textContent === t(clave))!
      .querySelector('input')!
      .click();
    await tick(20);
  };
  const pagina = (n: number) => t('pdf.page.n', { n: String(n) });

  test('es lo mismo que se marca, con lo que lo rodea, y pulsar uno va a él', async () => {
    await abrir();
    await buscarPlazo();
    expect(dicen()).toEqual([
      `${pagina(1)}|plazo*`,
      `${pagina(5)}|plazo`,
      `${pagina(5)}|fin del plazo ya`,
    ]);
    filas()[2]!.click();
    await tick(20);
    expect(paginaActual()).toBe('5');
    expect(dicen()[2]).toEndWith('*');
    expect(texto()).toContain(t('find.position', { index: 3, total: 3 }));
  });

  test('también en los comentarios y los marcadores, y dice en cuál está', async () => {
    await abrir();
    await buscarPlazo();
    await casilla('pdf.search.comments');
    await hasta(() => filas().length === 4, 'el comentario');
    await casilla('pdf.search.bookmarks');
    await hasta(() => filas().length === 5, 'el marcador');
    expect(dicen().slice(3)).toEqual([
      `${pagina(1)} · ${t('pdf.kind.Text')}|Hola`,
      `${t('pdf.panel.outline')}|Plazos`,
    ]);
    // El marcador no lleva a ninguna página: se elige, y no se mueve nada.
    await tecla('End');
    filas()[4]!.click();
    await tick(20);
    expect(paginaActual()).toBe('9');
    expect(texto()).toContain(t('find.position', { index: 5, total: 5 }));
    await tecla('F3');
    expect(paginaActual()).toBe('1');
  });

  test('si cambia el documento se busca otra vez, sin moverse de donde se está', async () => {
    await abrir();
    await cambiar();
    await buscarPlazo();
    filas()[1]!.click();
    await tick(20);
    const cont = document.querySelector<HTMLElement>('[role="region"][data-herramienta]')!;
    let viajes = 0;
    cont.scrollTo = (() => void viajes++) as typeof cont.scrollTo;
    pedidos = [];
    await tecla('z', { ctrlKey: true });
    await hasta(() => pedidos.some((p) => p.cuerpo.op === 'buscar-zonas'), 'otra búsqueda');
    await hasta(() => filas().length === 3, 'la lista nueva');
    expect(dicen()[1]).toEndWith('*');
    await hasta(() => hay('[data-hallazgo="actual"]'), 'la marca');
    await tick(60);
    expect(viajes).toBe(0);
  });
});

test('Ctrl+Mayús+F busca en varios lo que haya en el buscador, y Ctrl+F sigue siendo el suyo', async () => {
  await abrir();
  await tecla('f', { ctrlKey: true });
  await escribir(document.querySelector<HTMLInputElement>('input[type="search"]')!, 'plazo');
  expect(hay('[role=dialog]')).toBe(false);
  await tecla('F', { ctrlKey: true, shiftKey: true });
  const campo = () => document.querySelector<HTMLInputElement>('[role=dialog] input[type=search]')!;
  expect(campo().value).toBe('plazo');
  await pulsar(t('pdf.cancel'));
  await pulsar(t('pdf.many.open'));
  expect(campo().value).toBe('plazo');
  // Con otro diálogo delante, la tecla no lo quita.
  await pulsar(t('pdf.cancel'));
  await tecla('?');
  await tecla('F', { ctrlKey: true, shiftKey: true });
  expect(hay('[role=dialog] input[type=search]')).toBe(false);
  // Cerrado el buscador, lo escrito no se queda.
  await pulsar(t('pdf.close'));
  await pulsar(t('pdf.panel.outline'));
  await tecla('f', { ctrlKey: true });
  expect(document.querySelector<HTMLInputElement>('input[type="search"]')!.value).toBe('');
});

test('abierto desde la lista de varios, busca lo mismo y va al hallazgo que se pulsó', async () => {
  const recibe: unknown[] = [];
  const quien = { postMessage: (m: unknown) => void recibe.push(m) };
  const antes = Object.getOwnPropertyDescriptor(window, 'opener');
  Object.defineProperty(window, 'opener', { configurable: true, value: quien });
  const llega = async (cual: number, source: unknown = quien, origin = location.origin) => {
    const busqueda = {
      texto: 'plazo',
      entera: true,
      exacta: false,
      comentarios: false,
      marcadores: false,
      cual,
    };
    const e = new MessageEvent('message', { data: { sytuePdf: 'buscar', busqueda }, origin });
    Object.defineProperty(e, 'source', { value: source });
    window.dispatchEvent(e);
    await tick(40);
  };
  try {
    await abrir();
    await hasta(() => recibe.length > 0, 'el aviso');
    await pulsar(t('ribbon.tab.view'));
    expect(recibe).toEqual([{ sytuePdf: 'abierto' }]);
    // De otra pestaña o de otro sitio, no.
    await llega(1, {});
    await llega(1, quien, 'https://otro.example');
    expect(hay('input[type="search"]')).toBe(false);
    await llega(1);
    await hasta(() => hay('[data-hallazgo="actual"]'), 'lo hallado');
    expect(texto()).toContain(t('find.position', { index: 2, total: 3 }));
    expect(paginaActual()).toBe('5');
    expect(document.querySelector<HTMLInputElement>('input[type="search"]')!.value).toBe('plazo');
    const pedida = pedidos.findLast((p) => p.cuerpo.op === 'buscar-zonas')?.cuerpo.busqueda;
    expect(pedida).toMatchObject({ textos: ['plazo'], palabra_entera: true });
    // El siguiente que se pulsa allí llega a esta misma pestaña.
    const buscadas = () => pedidos.filter((p) => p.cuerpo.op === 'buscar-zonas').length;
    const van = buscadas();
    const relojes = spyOn(globalThis, 'setTimeout');
    await llega(0);
    await hasta(() => buscadas() > van, 'la segunda búsqueda');
    const plazos = relojes.mock.calls.map(([, ms]) => ms);
    relojes.mockRestore();
    expect(plazos).not.toContain(ESPERA_AL_ESCRIBIR); // que es la de quien escribe
    await hasta(() => texto().includes(t('find.position', { index: 1, total: 3 })), 'el primero');
    expect(paginaActual()).toBe('1');
  } finally {
    if (antes) Object.defineProperty(window, 'opener', antes);
    else delete (window as unknown as Record<string, unknown>).opener;
  }
});

test('Alt con las flechas deshace y rehace el camino', async () => {
  await abrir();
  await pulsar(t('ribbon.tab.view'));
  expect(boton(t('pdf.page.back')).disabled).toBe(true);
  await tecla('End');
  expect(paginaActual()).toBe('9');
  await tecla('ArrowLeft', { altKey: true });
  expect(paginaActual()).toBe('1');
  await tecla('ArrowRight', { altKey: true });
  expect(paginaActual()).toBe('9');
  expect(boton(t('pdf.page.back')).disabled).toBe(false);
});

test('las etiquetas de página: se ven, se va por ellas, y lo que no existe se dice', async () => {
  const paginas = ['i', 'ii', 'iii', '1', '2', 'A-1', 'A-2', 'A-3', ''];
  doc = contenido({ rotulos: { tramos: [], paginas } });
  await abrir();
  await pulsar(t('ribbon.tab.view'));
  const caja = () =>
    document.querySelector<HTMLInputElement>(`input[aria-label="${t('pdf.page.current')}"]`)!;
  const irA = async (v: string) => {
    caja().value = v;
    caja().dispatchEvent(new Event('change', { bubbles: true }));
    await tick(20);
  };
  const anunciada = () => document.querySelector('[role="status"]')!.textContent;
  expect([caja().type, caja().value]).toEqual(['text', 'i']);
  expect(caja().parentElement!.textContent).toBe('(1 / 9)');
  expect(anunciada()).toBe(t('pdf.page.n', { n: 'i (1)' }));

  await irA('a-2');
  expect([caja().value, anunciada()]).toEqual(['A-2', t('pdf.page.n', { n: 'A-2 (7)' })]);
  await irA('1');
  expect(caja().value).toBe('1');
  expect(caja().parentElement!.textContent).toBe('(4 / 9)');
  await irA('9');
  expect(caja().value).toBe('9'); // la que no tiene nombre

  // Una que no existe: se queda donde estaba, la caja vuelve y se dice.
  await irA('xii');
  expect(caja().value).toBe('9');
  await hasta(() => texto().includes(t('pdf.page.unknown', { name: 'xii' })), 'el aviso');
  // Y encontrada una, el aviso ya no viene a cuento.
  await irA('ii');
  expect(texto()).not.toContain('xii');

  // Ctrl+G propone la actual, avisa de la que no existe y se va por el nombre.
  await tecla('g', { ctrlKey: true });
  const campo = document.querySelector<HTMLInputElement>('[role="dialog"] input')!;
  expect(campo.value).toBe('ii');
  await escribir(campo, 'vii');
  expect(document.querySelector('[role="dialog"]')!.textContent).toContain(
    t('pdf.page.unknown', { name: 'vii' }),
  );
  await escribir(campo, 'iii');
  campo.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true }));
  await hasta(() => caja().value === 'iii', 'la página iii');

  // Y al pie de la hoja, en los comentarios y en las miniaturas se llama igual.
  expect(document.querySelector('div[data-pagina="3"] > span')!.textContent).toBe('iii (3)');
  const panel = async (rotulo: string) => {
    // La pestaña lleva detrás cuántos hay.
    [...document.querySelectorAll('button')]
      .find((b) => b.textContent?.startsWith(rotulo))!
      .click();
    await tick(20);
  };
  await panel(t('pdf.panel.comments'));
  expect(document.querySelector('aside')!.textContent).toContain(t('pdf.page.n', { n: 'i (1)' }));
  await panel(t('pdf.panel.pages'));
  expect(document.querySelector('button[data-pagina="8"]')!.textContent).toBe('A-3 (8)');
});

test('el orden y los filtros de los comentarios siguen al volver a su panel', async () => {
  const nota = (autor: string, texto: string) => ({
    pagina: 0,
    tipo: 'Text',
    rect: [0, 0, 9, 9],
    autor,
    texto,
  });
  doc = contenido({
    anotaciones: [nota('Ana', 'uno'), nota('Luis', 'dos'), nota('Luis', 'tres')],
  } as Partial<Contenido>);
  await abrir();
  const panel = async (rotulo: string) => {
    [...document.querySelectorAll<HTMLElement>('[role="tab"]')]
      .find((x) => x.textContent?.startsWith(rotulo))!
      .click();
    await tick(20);
  };
  const lista = (rotulo: string) =>
    [...document.querySelectorAll('aside label')]
      .find((l) => l.textContent!.startsWith(rotulo))!
      .querySelector('select')!;
  const texto = () =>
    document.querySelector<HTMLInputElement>(
      `aside input[aria-label="${t('pdf.comments.filter')}"]`,
    )!;
  const como = () => [
    lista(t('list.sort.label')).value,
    lista(t('pdf.meta.field.author')).value,
    texto().value,
    document.querySelector<HTMLInputElement>('aside label input[type="checkbox"]')!.checked,
    document.querySelectorAll('aside section li').length,
  ];
  await panel(t('pdf.panel.comments'));
  expect(como()).toEqual(['pagina', '', '', false, 3]);
  await escribir(lista(t('pdf.meta.field.author')), '=Luis');
  await escribir(texto(), 't');
  document.querySelector<HTMLInputElement>('aside label input[type="checkbox"]')!.click();
  await tick(20);
  await escribir(lista(t('list.sort.label')), 'color');
  const elegido = ['color', '=Luis', 't', true, 1];
  expect(como()).toEqual(elegido);
  await panel(t('pdf.panel.outline'));
  await panel(t('pdf.panel.comments'));
  expect(como()).toEqual(elegido);

  // Otro documento empieza de nuevo.
  render(null, montado);
  await abrir();
  await panel(t('pdf.panel.comments'));
  expect(como()).toEqual(['pagina', '', '', false, 3]);
});

test('sin etiquetas, o si no dicen nada, la caja es el número', async () => {
  const paginas = Array.from({ length: 9 }, (_, i) => String(i + 1));
  doc = contenido({ rotulos: { tramos: [], paginas } });
  await abrir();
  await pulsar(t('ribbon.tab.view'));
  const caja = document.querySelector<HTMLInputElement>(
    `input[aria-label="${t('pdf.page.current')}"]`,
  )!;
  expect([caja.type, caja.value, caja.parentElement!.textContent]).toEqual(['number', '1', '/ 9']);
  caja.value = '99';
  caja.dispatchEvent(new Event('change', { bubbles: true }));
  await tick(20);
  expect(caja.value).toBe('9');
  // Otra vez a donde ya se está: la caja no se queda con lo escrito.
  caja.value = '50';
  caja.dispatchEvent(new Event('change', { bubbles: true }));
  await tick(20);
  expect(caja.value).toBe('9');
});

/** Un cambio que se guarda en el propio documento. */
async function guardarIndice(): Promise<void> {
  await pulsar(t('pdf.panel.outline'));
  await pulsar(t('pdf.outline.create'));
  await pulsar(t('pdf.outline.save'));
}
async function cambiar(): Promise<void> {
  await guardarIndice();
  await hasta(
    () => [...document.querySelectorAll('button')].some((b) => b.textContent === t('action.undo')),
    'el botón de deshacer',
  );
}

test('tras un cambio se vuelve a dibujar la página que se mira, no solo las primeras', async () => {
  await abrir();
  await tecla('End');
  const ultima = () => hay('[data-pagina="9"] svg[data-n]');
  await hasta(ultima, 'la página 9');
  pedidos = [];
  await cambiar();
  await hasta(() => pedidos.some((p) => p.cuerpo.op === 'contenido'), 'el documento releído');
  await hasta(ultima, 'la página 9 otra vez');
});

describe('al guardar un cambio', () => {
  // Que quepan las nueve: el dibujo de las que quedan lejos no está puesto.
  const alto = window.innerHeight;
  beforeEach(() => void (window.innerHeight = 4000));
  afterEach(() => void (window.innerHeight = alto));

  /** De qué versión es el dibujo de esa página; nada, si está sin dibujar. */
  const version = (n: number) =>
    document.querySelector<HTMLElement>(`[data-pagina="${n}"] svg[data-n]`)?.dataset.v;
  /** Lo que se ha ido viendo en ella hasta que se cumple. */
  const viendo = async (n: number, cumple: () => unknown) => {
    const visto = new Set<string | undefined>();
    const mirar = new MutationObserver(() => visto.add(version(n)));
    mirar.observe(montado, { childList: true, subtree: true, attributes: true });
    await hasta(cumple, 'el cambio');
    mirar.disconnect();
    return visto;
  };
  const conDibujos = async () => {
    await abrir();
    await tecla('End');
    await hasta(() => version(9) === '1', 'la 9');
    await tecla('Home');
    await hasta(() => version(4) === '1', 'la 4');
  };

  test('lo que se ve pasa de un dibujo a otro, y lo demás espera con el de antes', async () => {
    await conDibujos();
    pedidos = [];
    const cambiado = cambiar();
    const visto = await viendo(1, () => version(1) === '2');
    await cambiado;
    expect(visto.has(undefined)).toBe(false);
    // Se dibuja a la vez que se vuelve a leer, y llega con él.
    const alGuardar = pedidos.slice(1, 3).map((p) => p.cuerpo.op);
    expect(alGuardar).toEqual(expect.arrayContaining(['contenido', 'render']));
    expect(version(9)).toBe('1');
    await tecla('End');
    await hasta(() => version(9) === '2', 'la 9, al llegar a ella');
  });

  test('con otras medidas u otro número de páginas, lo dibujado no vale', async () => {
    for (const paginas of [
      contenido().paginas.slice(1),
      contenido().paginas.map((p) => ({ ...p, alto: 700 })),
    ]) {
      doc = contenido();
      versiones = [1];
      await conDibujos();
      doc = contenido({ paginas, total: paginas.length });
      const cambiado = cambiar();
      const visto = await viendo(4, () => version(4) === '2');
      await cambiado;
      expect(visto.has(undefined)).toBe(true);
      render(null, montado);
      montado.remove();
    }
  });

  test('si no se puede releer, no se queda lo de antes', async () => {
    await conDibujos();
    sinReleer = true;
    await guardarIndice();
    await hasta(() => version(1) === '2', 'el dibujo nuevo');
    expect(version(9)).toBeUndefined();
  });

  test('al papel no va un dibujo de antes', async () => {
    await conDibujos();
    await cambiar();
    await hasta(() => version(1) === '2', 'el cambio');
    expect(version(9)).toBe('1');
    await tecla('p', { ctrlKey: true });
    await hasta(() => impreso, 'la impresión');
    expect(impreso).toContain('data-v="2"');
    expect(impreso).not.toContain('data-v="1"');
  });
});

test('deshacer vuelve a la versión de antes, y solo si la vigente es la que dejó el cambio', async () => {
  await abrir();
  await cambiar();
  expect(versiones).toEqual([2, 1]);
  await tecla('z', { ctrlKey: true });
  await hasta(() => texto().includes(t('pdf.undo.done')), 'el aviso');
  expect(pedidos.filter((p) => p.url.includes('pdf-versiones')).map((p) => p.cuerpo)).toEqual([
    { path: '/a.pdf', version: 1 },
  ]);

  await cambiar();
  versiones.unshift(9); // otra persona guardó entre medias
  await tecla('z', { ctrlKey: true });
  await hasta(() => texto().includes(t('pdf.undo.changed')), 'el aviso de que ya no se puede');
  expect(pedidos.filter((p) => p.url.includes('pdf-versiones'))).toHaveLength(1);
});

test('deshacer sobre un documento firmado pregunta antes', async () => {
  await abrir();
  doc = contenido({ firmas: [{}] } as unknown as Partial<Contenido>);
  await cambiar();
  await tecla('z', { ctrlKey: true });
  await hasta(() => texto().includes(t('pdf.versions.confirm.signed')), 'la pregunta');
  await tecla('Escape');
  expect(pedidos.some((p) => p.url.includes('pdf-versiones'))).toBe(false);
});

/** El documento con esos campos de texto, uno encima de otro. */
const conCampos = (...nombres: string[]) =>
  contenido({
    campos: nombres.map((nombre, i) => ({
      nombre,
      etiqueta: nombre,
      tipo: 'texto',
      valor: '',
      pagina: 0,
      rect: [20, 200 + i * 40, 120, 220 + i * 40],
      obligatorio: false,
      solo_lectura: false,
      sitios: [{ pagina: 0, rect: [20, 200 + i * 40, 120, 220 + i * 40], orden: i + 1 }],
    })),
  } as unknown as Partial<Contenido>);

test('con respuestas del formulario sin guardar, deshacer lo dice y no se las lleva', async () => {
  doc = conCampos('nif');
  await abrir();
  await cambiar();
  await hasta(() => montado.querySelector('[data-orden="1"]'), 'el campo');
  const campo = montado.querySelector<HTMLInputElement>('[data-orden="1"]')!;
  campo.value = '12345678Z';
  campo.dispatchEvent(new Event('input', { bubbles: true }));
  await hasta(
    () => texto().includes(t('pdf.fill.pending')),
    'la barra de lo que falta por guardar',
  );
  await tecla('z', { ctrlKey: true });
  expect(pedidos.some((p) => p.url.includes('pdf-versiones'))).toBe(false);
  expect(montado.querySelector<HTMLInputElement>('[data-orden="1"]')!.value).toBe('12345678Z');
});

test('lo que oculta un botón se guarda con lo escrito, y otro lleva a la última página', async () => {
  doc = conCampos('nif', 'ocultar', 'final', 'pasaporte');
  const [, ocultar, final, oculto] = doc.campos!;
  oculto!.ocultos = oculto!.sitios!;
  delete oculto!.sitios;
  ocultar!.tipo = final!.tipo = 'boton';
  ocultar!.sitios![0]!.accion = {
    hace: 'ocultar',
    destino: 0,
    oculta: ['nif'],
    muestra: ['pasaporte'],
  };
  final!.sitios![0]!.accion = { hace: 'ultima', destino: 0 };
  await abrir();
  await pulsar(t('ribbon.tab.view'));
  await hasta(() => montado.querySelector('[data-orden="3"]'), 'los campos');
  montado.querySelector<HTMLElement>('[data-orden="2"]')!.click();
  await hasta(() => montado.querySelector('[data-tapado="nif"]'), 'el campo tapado');
  expect(montado.querySelector('[data-orden="1"]')).toBeNull();
  expect(montado.querySelector('[data-orden="4"]')).not.toBeNull();
  await hasta(() => texto().includes(t('pdf.fill.pending')), 'lo que falta por guardar');
  await tecla('s', { ctrlKey: true });
  await hasta(() => pedidos.some((p) => p.url.includes('pdf-aplicar')), 'guardarlo');
  expect(pedidos.filter((p) => p.url.includes('pdf-aplicar')).map((p) => p.cuerpo)).toMatchObject([
    { op: 'rellenar', datos: {}, campos: { ocultar: '{"pasaporte":false,"nif":true}' } },
  ]);
  await hasta(() => montado.querySelector('[data-orden="1"]'), 'el documento releído');
  montado.querySelector<HTMLElement>('[data-orden="3"]')!.click();
  await hasta(() => paginaActual() === String(doc.total), 'la última página');
});

test('mientras se guarda el formulario se sigue escribiendo, en la página o en el panel', async () => {
  doc = conCampos('nombre', 'nif');
  await abrir();
  await hasta(() => hay('[data-orden="2"]'), 'los campos');
  [...document.querySelectorAll<HTMLElement>('[role="tab"]')]
    .find((x) =>
      (x.getAttribute('aria-label') ?? x.textContent)?.startsWith(t('pdf.panel.fields')),
    )!
    .click();
  const enPanel = () => montado.querySelector<HTMLInputElement>('#campo-nif')!;
  await hasta(enPanel, 'el panel');
  const nombre = montado.querySelector<HTMLInputElement>('[data-orden="1"]')!;
  const guardados = () =>
    pedidos.filter((p) => p.cuerpo.op === 'rellenar').map((p) => p.cuerpo.datos);
  const leidos = () => pedidos.filter((p) => p.cuerpo.op === 'contenido').length;
  /** Lo guardado llega y se vuelve a leer, tantas veces. */
  const dejarQueAcabe = async (soltar: () => void, veces: number) => {
    const antes = leidos();
    soltar();
    await hasta(() => leidos() === antes + veces, 'la relectura');
    await tick(30);
  };
  let soltar = (): void => {};
  const parar = () => (sinGuardarse = new Promise((r) => (soltar = r)));

  parar();
  nombre.focus();
  await escribir(nombre, 'Ana Prado');
  await tecla('s', { ctrlKey: true });
  await hasta(() => guardados().length === 1, 'el guardado');
  expect(nombre.disabled).toBe(false);
  await escribir(nombre, 'Ana Prado R');
  await dejarQueAcabe(soltar, 1);
  expect(montado.querySelector('[data-orden="1"]')).toBe(nombre);
  expect(document.activeElement).toBe(nombre);
  expect(nombre.value).toBe('Ana Prado R');
  expect(texto()).toContain(t('pdf.fill.pending'));

  // Si se pide otra vez antes de que acabe, lo nuevo se guarda detrás. Y no se vuelve al campo
  // del que se ha salido.
  parar();
  await tecla('s', { ctrlKey: true });
  await hasta(() => guardados().length === 2, 'el segundo');
  await escribir(nombre, 'Ana Prado Ruiz');
  enPanel().focus();
  await escribir(enPanel(), '12');
  await tecla('s', { ctrlKey: true });
  await escribir(enPanel(), '123 ');
  await dejarQueAcabe(soltar, 2);
  expect(guardados()).toEqual([
    { nombre: 'Ana Prado' },
    { nombre: 'Ana Prado R' },
    { nombre: 'Ana Prado Ruiz', nif: '123 ' },
  ]);
  expect([nombre.value, enPanel().value]).toEqual(['Ana Prado Ruiz', '123']);
  expect(document.activeElement).toBe(enPanel());
  expect(texto()).not.toContain(t('pdf.fill.pending'));
});

test('la imagen elegida para un campo se guarda con lo escrito', async () => {
  doc = conCampos('foto');
  const c = doc.campos![0]!;
  c.tipo = 'boton';
  Object.assign(c.sitios![0]!, {
    accion: { hace: 'imagen', destino: 0 },
    imagen: { en: [0, 0, 100, 20], cuando: 'A', x: 0.5, y: 0.5 },
  });
  const mapas = globalThis.createImageBitmap;
  globalThis.createImageBitmap = (() =>
    Promise.resolve({ width: 1, height: 1, close: () => undefined })) as never;
  try {
    await abrir();
    await hasta(() => montado.querySelector('[data-imagen-de="foto"]'), 'el campo');
    const entrada = montado.querySelector<HTMLInputElement>('[data-imagen-de="foto"]')!;
    Object.defineProperty(entrada, 'files', { value: [new File(['hola'], 'a.png')] });
    entrada.dispatchEvent(new Event('change', { bubbles: true }));
    await hasta(() => texto().includes(t('pdf.fill.pending')), 'lo que falta por guardar');
    await abrirCampos();
    await hasta(() => hay('#campo-foto'), 'verla en el panel');
    await tecla('s', { ctrlKey: true });
    await hasta(() => pedidos.some((p) => p.url.includes('pdf-aplicar')), 'guardarlo');
  } finally {
    globalThis.createImageBitmap = mapas;
  }
  const { cuerpo } = pedidos.find((p) => p.url.includes('pdf-aplicar'))!;
  expect(cuerpo).toMatchObject({
    op: 'rellenar',
    datos: {},
    campos: { imagenes: `{"foto":"${btoa('hola')}"}` },
  });
  expect(cuerpo).not.toHaveProperty('campos.ocultar');
});

test('la fecha elegida en el panel echa las cuentas', async () => {
  doc = conCampos('cita', 'dias');
  Object.assign(doc.campos![0]!, { formato: { clase: 'fecha', patron: 'dd/mm/yyyy' } });
  doc.campos![1]!.calculado = true;
  await abrir();
  await abrirCampos();
  await hasta(() => hay('#campo-cita'), 'el campo');
  const dia = montado.querySelector<HTMLInputElement>('#campo-cita ~ [data-dia-de="cita"]')!;
  dia.value = '2027-01-07';
  dia.dispatchEvent(new Event('change', { bubbles: true }));
  await hasta(() => texto().includes('14 días'), 'el total');
});

test('«Exportar a…» guarda antes lo escrito en el formulario', async () => {
  doc = conCampos('nif');
  await abrir();
  await hasta(() => montado.querySelector('[data-orden="1"]'), 'el campo');
  const campo = montado.querySelector<HTMLInputElement>('[data-orden="1"]')!;
  campo.value = '12345678Z';
  campo.dispatchEvent(new Event('input', { bubbles: true }));
  await hasta(() => texto().includes(t('pdf.fill.pending')), 'lo que falta por guardar');
  await pulsar(t('pdf.menu.organize'));
  await pulsar(t('pdf.export.menu'));
  await hasta(() => hay('[role="dialog"]'), 'el diálogo');
  expect(document.querySelector('[role="dialog"]')!.textContent).toContain(t('pdf.export.title'));
  expect(pedidos.filter((p) => p.url.includes('pdf-aplicar')).map((p) => p.cuerpo)).toMatchObject([
    { op: 'rellenar', datos: { nif: '12345678Z' } },
  ]);
});

test('sin permiso de copiar no se exporta', async () => {
  const { permisos } = contenido();
  doc = contenido({ permisos: { ...permisos, Copiar: false, SoloConClaveDeDueno: true } });
  await abrir();
  await pulsar(t('pdf.menu.organize'));
  const b = boton(t('pdf.export.menu'));
  expect([b.disabled, b.title]).toEqual([true, t('pdf.blocked.copy')]);
});

const abrirCampos = async (): Promise<void> => {
  [...document.querySelectorAll<HTMLElement>('[role="tab"]')]
    .find((x) =>
      (x.getAttribute('aria-label') ?? x.textContent)?.startsWith(t('pdf.panel.fields')),
    )!
    .click();
  await tick(20);
};

test('lo que se guarda de un formulario se ofrece en otro, si se ha pedido', async () => {
  doc = conCampos('nombre');
  await abrir();
  await cambiar();
  await hasta(() => hay('[data-orden="1"]'), 'el campo');
  await abrirCampos();
  const recordar = () =>
    [...montado.querySelectorAll('label')]
      .find((l) => l.textContent === t('pdf.fields.remember'))
      ?.querySelector('input');
  await hasta(recordar, 'la casilla de recordar');
  recordar()!.click();
  const recordado = () => localStorage.getItem('sytue.docs.ana.pdfEntradas') ?? '';
  const guardarlo = async (valor: string) => {
    await escribir(montado.querySelector<HTMLInputElement>('[data-orden="1"]')!, valor);
    await hasta(() => texto().includes(t('pdf.fill.pending')), 'lo que falta por guardar');
    await pulsar(t('pdf.fields.save'));
  };
  falla = true;
  const antes = pedidos.length;
  await guardarlo('Ana Prado');
  await hasta(() => pedidos.length > antes, 'el intento');
  await tick(20);
  expect(recordado()).not.toContain('Ana Prado');
  falla = false;
  await guardarlo('Eva Soto');
  await hasta(() => recordado().includes('Eva Soto'), 'lo recordado');

  // En el panel, en cuanto se entra en el campo.
  const enPanel = () => montado.querySelector<HTMLInputElement>('#campo-nombre')!;
  expect(enPanel().getAttribute('list')).toBeNull();
  enPanel().focus();
  await escribir(enPanel(), 'ev');
  await hasta(() => hay('datalist'), 'lo que se ofrece');
  expect(
    [...document.querySelectorAll<HTMLOptionElement>('datalist option')].map((o) => o.value),
  ).toEqual(['Eva Soto']);
});

// Lo que se recuerda no va cifrado: de un documento de la bóveda no se apunta nada.
test('en la bóveda no se ofrece recordar lo que se escribe', async () => {
  doc = conCampos('nombre');
  await abrir({ fuente: { ...fuenteDelServidor('/a.pdf'), local: true } });
  await abrirCampos();
  await hasta(() => hay('#campo-nombre'), 'los campos');
  expect(texto()).toContain(t('pdf.fields.highlight'));
  expect(texto()).not.toContain(t('pdf.fields.remember'));
});

test('los campos: con un menú abierto Escape y Fin son suyos, y lo duplicado queda elegido', async () => {
  doc = conCampos('nif', 'nombre');
  await abrir();
  await pulsar(t('pdf.ribbon.tab.form'));
  await pulsar(t('pdf.tool.field'));
  await hasta(() => hay('[data-campo-puesto]'), 'los campos');
  const elegidos = () =>
    [...document.querySelectorAll<SVGElement>('[data-campo-puesto][aria-pressed="true"]')].map(
      (c) => c.dataset.campoPuesto,
    );
  const elegir = async (...nombres: string[]) => {
    for (const nombre of nombres) {
      document
        .querySelector(`[data-campo-puesto="${nombre}"]`)!
        .dispatchEvent(
          new KeyboardEvent('keydown', { key: 'Enter', shiftKey: true, bubbles: true }),
        );
      await tick(20);
    }
  };
  await elegir('nif', 'nombre');
  expect(elegidos()).toEqual(['nif', 'nombre']);
  await pulsar(t('slides.arrange.align'));
  await tecla('End');
  await tecla('Escape');
  expect([hay('[role="menu"]'), elegidos()]).toEqual([false, ['nif', 'nombre']]);

  // Solo se eligen los que salen de duplicar, y si ha salido bien.
  const mover = async (nombre: string, otro: string) => {
    doc = conCampos('nif', 'nombre', 'nif_2', 'nombre_2', otro);
    for (const key of ['Enter', 'ArrowRight']) {
      document
        .querySelector(`[data-campo-puesto="${nombre}"]`)!
        .dispatchEvent(new KeyboardEvent('keydown', { key, bubbles: true }));
      await tick(20);
    }
    await hasta(() => hay(`[data-campo-puesto="${otro}"]`), 'el documento de después');
    await tick(20);
    expect(elegidos()).toEqual([nombre]);
  };
  falla = true;
  await pulsar(t('slides.layout.duplicate'));
  falla = false;
  await tecla('Escape');
  await mover('nif', 'uno más');
  await tecla('Escape');
  await elegir('nif', 'nombre');

  doc = conCampos('nif', 'nombre', 'nif_2', 'nombre_2', 'uno más', 'nif_3', 'nombre_3');
  await pulsar(t('slides.layout.duplicate'));
  await hasta(() => elegidos().includes('nif_3'), 'las copias');
  expect(elegidos()).toEqual(['nif_3', 'nombre_3']);
  expect(pedidos.findLast((p) => p.cuerpo.op === 'duplicar-campos')?.cuerpo.datos).toEqual([
    { nombre: 'nif', sitios: [0] },
    { nombre: 'nombre', sitios: [0] },
  ]);
  await tecla('Escape');
  await mover('nif', 'otro más');
  await tecla('Escape');
  expect([elegidos(), hay('[data-campo-puesto]')]).toEqual([[], true]);
  await tecla('Escape');
  expect(hay('[data-campo-puesto]')).toBe(false);
  await pulsar(t('ribbon.tab.view'));
  expect(paginaActual()).toBe('1');
});

test('se abre donde se dejó, y volver al principio lo olvida', async () => {
  localStorage.setItem(
    'sytue.docs.ana.pdfSitios',
    JSON.stringify([{ documento: '/a.pdf', pagina: 6, ajuste: 'libre', zoom: 2 }]),
  );
  await abrir();
  await pulsar(t('ribbon.tab.view'));
  await hasta(() => paginaActual() === '6', 'la página 6');
  expect(texto()).toContain('150%');
  await tecla('Home');
  await tecla('0', { ctrlKey: true });
  await hasta(() => !localStorage.getItem('sytue.docs.ana.pdfSitios')?.includes('a.pdf'), 'olvido');
});

test('la dirección lleva a una página o a un destino con nombre, antes que donde se dejó', async () => {
  localStorage.setItem(
    'sytue.docs.ana.pdfSitios',
    JSON.stringify([{ documento: '/a.pdf', pagina: 6, ajuste: 'libre', zoom: 2 }]),
  );
  destinos = [
    { id: 'QQ==', nombre: 'Anexo', pagina: 3, altura: 50 },
    { id: 'Qg==', nombre: 'roto', pagina: -1 },
  ];
  window.location.hash = '#page=5';
  try {
    await abrir();
    await pulsar(t('ribbon.tab.view'));
    await hasta(() => paginaActual() === '5', 'la página 5');
    const cont = document.querySelector<HTMLElement>('[role="region"][data-herramienta]')!;
    const tops: number[] = [];
    cont.scrollTo = ((o: ScrollToOptions) => void tops.push(o.top!)) as typeof cont.scrollTo;
    const cambiar = (hash: string) => {
      window.location.hash = hash;
      window.dispatchEvent(new Event('hashchange'));
    };
    cambiar('#nameddest=Anexo');
    await hasta(() => paginaActual() === '4', 'el destino');
    expect(tops.at(-1)).toBe(88); // 50 puntos al doble, menos el aire de encima
    cambiar('#main');
    cambiar('#nameddest=roto');
    await hasta(() => texto().includes(t('pdf.error.destMissing')), 'el aviso');
    expect(paginaActual()).toBe('4');
    render(null, montado);
    await tick(60);
    const antes = pedidos.length;
    cambiar('#nameddest=Anexo');
    expect(pedidos.slice(antes)).toEqual([]);
  } finally {
    window.location.hash = '';
  }
});

test('bajar solo: nunca arranca por su cuenta, y Escape o la rueda lo paran', async () => {
  await abrir();
  const cont = document.querySelector<HTMLElement>('[role="region"][data-herramienta]')!;
  Object.defineProperty(cont, 'scrollHeight', { value: 9000 });
  Object.defineProperty(cont, 'clientHeight', { value: 500 });
  await pulsar(t('ribbon.tab.view'));
  expect(hay(`[aria-label="${t('pdf.autoscroll.stop')}"]`)).toBe(false);
  const antes = cont.scrollTop;
  await pulsar(t('pdf.autoscroll'));
  await hasta(() => cont.scrollTop > antes, 'que baje');
  await pulsar(t('pdf.autoscroll.slower'));
  expect(boton(t('pdf.autoscroll.slower')).disabled).toBe(true);
  await tecla('Escape');
  expect(hay(`[aria-label="${t('pdf.autoscroll.stop')}"]`)).toBe(false);
  await pulsar(t('pdf.autoscroll'));
  await tick(60);
  cont.dispatchEvent(new Event('wheel', { bubbles: true }));
  await tick(20);
  expect(hay(`[aria-label="${t('pdf.autoscroll.stop')}"]`)).toBe(false);
  // Y tocar la hoja, también con la herramienta que no deja que llegue a ella.
  Object.defineProperty(cont, 'clientWidth', { value: 600 });
  await pulsar(t('pdf.zoom.marquee'));
  const parada = cont.scrollTop;
  await pulsar(t('pdf.autoscroll'));
  await hasta(() => cont.scrollTop > parada, 'que vuelva a bajar');
  hoja().dispatchEvent(new PointerEvent('pointerdown', { bubbles: true, pointerId: 1 }));
  await tick(20);
  expect(hay(`[aria-label="${t('pdf.autoscroll.stop')}"]`)).toBe(false);
});

test('la de ampliar es solo mirar: ni endereza la vista ni suelta lo elegido', async () => {
  doc = contenido({
    anotaciones: [{ pagina: 0, tipo: 'Square', rect: [100, 600, 160, 650], texto: 'caja' }],
  } as Partial<Contenido>);
  await abrir();
  const comentario = () => document.querySelector('[data-comentario="0"]')!;
  const elegido = () => comentario().getAttribute('aria-pressed') === 'true';
  comentario().dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true }));
  await tick(20);
  await pulsar(t('ribbon.tab.view'));
  await pulsar(t('pdf.zoom.marquee'));
  await tick(60);
  expect(elegido()).toBe(true);
  // Escape la deja antes que al comentario.
  await tecla('Escape');
  expect([boton(t('pdf.zoom.marquee')).getAttribute('aria-pressed'), elegido()]).toEqual([
    'false',
    true,
  ]);
  await pulsar(t('pdf.view.rotate'));
  await pulsar(t('pdf.zoom.marquee'));
  await tick(60);
  expect(hoja().style.transform).toBe('rotate(90deg)');
});

test('imprimir solo unas páginas: las escritas, y ninguna si no existen', async () => {
  await abrir();
  await pulsar(t('pdf.menu.organize'));
  await pulsar(t('pdf.print.some'));
  const campo = () => document.querySelector<HTMLInputElement>('[role="dialog"] input')!;
  const enviar = () => campo().form!.requestSubmit();
  expect(campo().value).toBe('1');
  await escribir(campo(), '7,2-3');
  pedidos = [];
  enviar();
  await hasta(() => impreso, 'la impresión');
  expect(hay('[role="dialog"]')).toBe(false);
  expect([...impreso.matchAll(/data-hoja-impresa="(\d+)"/g)].map((m) => m[1])).toEqual([
    '2',
    '3',
    '7',
  ]);
  // Al servidor se le pide la que faltaba, no el documento entero.
  expect(pedidos.map((p) => p.cuerpo.paginas)).toEqual(['7-7']);
  impreso = '';
  await pulsar(t('pdf.print.some'));
  await escribir(campo(), '3-40');
  expect(texto()).toContain(t('pdf.pages.invalid', { total: 9 }));
  expect(campo().form!.checkValidity()).toBe(false);

  // Sin los comentarios no valen las de la pantalla: se piden todas, sin ellos.
  await escribir(campo(), '');
  const que = document.querySelector<HTMLSelectElement>(
    '[role="dialog"] select:has(option[value="sin-comentarios"])',
  )!;
  que.value = 'sin-comentarios';
  que.dispatchEvent(new Event('change', { bubbles: true }));
  await tick(5);
  pedidos = [];
  enviar();
  await hasta(() => impreso, 'la impresión sin comentarios');
  expect([...impreso.matchAll(/data-hoja-impresa=/g)]).toHaveLength(9);
  expect(new Set(pedidos.map((p) => p.cuerpo.anotaciones))).toEqual(new Set(['sin-comentarios']));
  expect(pedidos.map((p) => p.cuerpo.paginas)).toEqual(['1-4', '5-8', '9-9']);
});

test('imprimir como imagen: se piden pintadas, con detalle de papel y una sola vez', async () => {
  await abrir();
  await pulsar(t('pdf.menu.organize'));
  await pulsar(t('pdf.print.some'));
  const campo = document.querySelector<HTMLInputElement>('[role="dialog"] input')!;
  await escribir(campo, '1-2');
  const comoImagen = () =>
    [...document.querySelectorAll('[role="dialog"] label')]
      .find((l) => l.textContent?.includes(t('pdf.print.asImage')))!
      .querySelector<HTMLInputElement>('input')!;
  comoImagen().click();
  await tick(5);
  pintadas = true;
  pedidos = [];
  campo.form!.requestSubmit();
  await hasta(() => impreso, 'la impresión como imagen');
  expect([...impreso.matchAll(/data-hoja-impresa=/g)]).toHaveLength(2);
  expect(pedidos.map(({ cuerpo: c }) => [c.op, c.paginas, c.pintada, c.escala])).toEqual([
    ['render', '1-2', '1', 2],
  ]);

  // Con respuestas sin guardar se guardan antes, y sigue siendo como imagen.
  impreso = '';
  doc = conCampos('nombre');
  await cambiar();
  await hasta(() => hay('[data-orden="1"]'), 'el campo');
  await escribir(montado.querySelector<HTMLInputElement>('[data-orden="1"]')!, 'Eva');
  await hasta(() => texto().includes(t('pdf.fill.pending')), 'lo que falta por guardar');
  await pulsar(t('pdf.print.some'));
  comoImagen().click();
  await tick(5);
  pedidos = [];
  document.querySelector<HTMLFormElement>('[role="dialog"] form')!.requestSubmit();
  await hasta(() => impreso, 'la impresión de lo guardado');
  const papel = pedidos.findLast((p) => p.cuerpo.op === 'render')!.cuerpo;
  expect([papel.pintada, papel.escala]).toEqual(['1', 2]);
});

test('presentar: pasa con el teclado y, al salir, el visor queda en esa página', async () => {
  await abrir();
  await pulsar(t('ribbon.tab.view'));
  await pulsar(t('slides.present'));
  const capa = document.querySelector('[data-diapositiva]')!.closest('[role="dialog"]')!;
  const en = async (key: string) => {
    capa.dispatchEvent(new KeyboardEvent('keydown', { key, bubbles: true, cancelable: true }));
    await tick(20);
  };
  await en('ArrowRight');
  await en('PageDown');
  expect(hay('[data-diapositiva="3"]')).toBe(true);
  await en('Escape');
  expect(hay('[data-diapositiva]')).toBe(false);
  expect(paginaActual()).toBe('3');
});

test('el modo lectura: solo el documento y una barrita, hasta que se sale', async () => {
  await abrir();
  const barrita = () =>
    document.querySelector<HTMLElement>(`[role="group"][aria-label="${t('pdf.view.read')}"]`);
  const seVe = (e: Element | null) => e !== null && e.closest('.hidden') === null;
  const cinta = () => document.querySelector('[role="tablist"]');
  const enModo = () => [
    barrita() !== null,
    seVe(cinta()),
    seVe(document.querySelector('#pdf-panel')),
  ];
  expect(enModo()).toEqual([false, true, true]);

  await pulsar(t('ribbon.tab.view'));
  const suyo = boton(t('pdf.view.read'));
  suyo.focus();
  await pulsar(t('pdf.view.read'));
  expect(enModo()).toEqual([true, false, false]);
  // El foco, en el documento: las flechas y AvPág siguen.
  const region = document.querySelector<HTMLElement>('[role="region"][data-herramienta]')!;
  await hasta(() => document.activeElement === region, 'el foco en el documento');

  const enBarrita = (rotulo: string) =>
    barrita()!.querySelector<HTMLButtonElement>(`button[aria-label="${rotulo}"]`)!;
  expect(barrita()!.textContent).toBe('1 / 9');
  expect(enBarrita(t('pdf.page.prev')).disabled).toBe(true);
  enBarrita(t('pdf.page.next')).click();
  await hasta(() => barrita()!.textContent === '2 / 9', 'la página 2');
  enBarrita(t('pdf.page.next')).click();
  await hasta(() => barrita()!.textContent === '3 / 9', 'la página 3');
  enBarrita(t('pdf.page.prev')).click();
  await hasta(() => barrita()!.textContent === '2 / 9', 'otra vez la 2');
  await tecla('End');
  await hasta(() => barrita()!.textContent === '9 / 9', 'la última página');
  expect(enBarrita(t('pdf.page.next')).disabled).toBe(true);
  const ancho = () => Number.parseFloat(hoja().style.width);
  const antes = ancho();
  enBarrita(t('pdf.zoom.in')).click();
  await hasta(() => ancho() > antes, 'más grande');
  enBarrita(t('pdf.zoom.out')).click();
  await hasta(() => Math.abs(ancho() - antes) < 1, 'como estaba');

  // Se sale con su botón, con Escape o con lo que pide el panel u otra herramienta.
  enBarrita(t('pdf.view.read.leave')).click();
  await hasta(() => barrita() === null, 'salir');
  expect(enModo()).toEqual([false, true, true]);
  await hasta(() => document.activeElement === suyo, 'el foco de vuelta');
  await tecla('h', { ctrlKey: true });
  expect(enModo()).toEqual([true, false, false]);
  await tecla('Escape');
  expect(enModo()).toEqual([false, true, true]);
  await tecla('h', { ctrlKey: true });
  await tecla('h', { ctrlKey: true });
  expect(barrita()).toBeNull();
  await tecla('h', { ctrlKey: true });
  await tecla('f', { ctrlKey: true });
  await hasta(() => barrita() === null, 'salir al buscar');
  expect(enModo()).toEqual([false, true, true]);
  // Una herramienta elegida en la paleta de funciones, que pulsa su botón.
  await pulsar(t('ribbon.tab.home'));
  await tecla('h', { ctrlKey: true });
  expect(enModo()[0]).toBe(true);
  await pulsar(t('pdf.tool.highlight'));
  await hasta(() => barrita() === null, 'salir al coger una herramienta');
});

test('el modo lectura suelta la herramienta y el panel que hubiera', async () => {
  await abrir();
  await pulsar(t('pdf.tool.highlight'));
  const region = document.querySelector('[role="region"][data-herramienta]')!;
  expect(region.getAttribute('data-herramienta')).toBe('resaltar');
  await tecla('f', { ctrlKey: true });
  await tecla('h', { ctrlKey: true });
  expect(region.getAttribute('data-herramienta')).toBe('mano');
  expect(hay(`[role="group"][aria-label="${t('pdf.view.read')}"]`)).toBe(true);
  // Al salir, el panel del teléfono no vuelve encima de la página.
  await tecla('Escape');
  expect(document.querySelector('#pdf-panel')!.classList.contains('max-lg:hidden')).toBe(true);
});

test('las imágenes: Escape y pulsar fuera las sueltan antes que la herramienta', async () => {
  await abrir();
  await pulsar(t('pdf.menu.organize'));
  await pulsar(t('pdf.tool.image'));
  await hasta(() => hay('[data-imagen="7"]'), 'la imagen');
  const elegida = () => hay('[data-lo-elegido]');
  const elegir = async () => {
    document
      .querySelector('[data-imagen="7"]')!
      .dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true }));
    await tick(20);
    expect(elegida()).toBe(true);
  };
  await elegir();
  await tecla('Escape');
  expect([elegida(), hay('[data-imagen="7"]')]).toEqual([false, true]);
  await elegir();
  hoja().dispatchEvent(new PointerEvent('pointerdown', { bubbles: true }));
  await tick(20);
  expect([elegida(), hay('[data-imagen="7"]')]).toEqual([false, true]);

  // Cambiarla en varias páginas dice en cuántas.
  await elegir();
  await pulsar(t('slides.order.front'));
  await hasta(() => texto().includes(t('pdf.saved.imagePages', { count: 3 })), 'el aviso');
  expect(texto()).toContain(t('pdf.saved.imageChanged'));

  // El botón añade una en el centro de la página que se mira.
  boton(`${t('insert.image')}…`).click();
  const entrada = document.querySelector<HTMLInputElement>('[data-anadir-imagen]')!;
  const png = new File(['x'], 'x.png', { type: 'image/png' });
  Object.defineProperty(entrada, 'files', { value: [png], configurable: true });
  entrada.dispatchEvent(new Event('change', { bubbles: true }));
  await hasta(() => pedidos.some((x) => x.cuerpo.op === 'poner-imagen'), 'la imagen nueva');
  const { cuerpo } = pedidos.find((x) => x.cuerpo.op === 'poner-imagen')!;
  expect([cuerpo.datos, cuerpo.campos]).toEqual([[150, 200, 450, 600], { paginas: '1' }]);
  const cuando = (op: string) => pedidos.findLastIndex((x) => x.cuerpo.op === op);
  await hasta(() => cuando('imagenes') > cuando('poner-imagen'), 'el documento con ella');
  await tick(20);

  await tecla('Escape');
  await tecla('Escape');
  expect(hay('[data-imagen="7"]')).toBe(false);
});

test('los objetos: con su herramienta, y lo que se escribe en la barra no se pierde', async () => {
  await abrir();
  const visor = montado.querySelector('[data-herramienta]')!;
  await pulsar(t('pdf.menu.organize'));
  await pulsar(t('pdf.tool.objects'));
  await hasta(() => hay('[data-objeto]'), 'los objetos');
  expect(texto()).toContain(t('pdf.objects.hint'));
  expect(texto()).not.toContain('demasiadas formas');
  const elegido = () => hay('[data-lo-elegido]');
  const elegir = async () => {
    document
      .querySelector('[data-objeto]')!
      .dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true }));
    await tick(20);
    expect(elegido()).toBe(true);
  };
  await elegir();
  await tecla('Escape');
  expect([elegido(), hay('[data-objeto]')]).toEqual([false, true]);
  await elegir();
  hoja().dispatchEvent(new PointerEvent('pointerdown', { bubbles: true }));
  await tick(20);
  expect(elegido()).toBe(false);

  // Un grosor a medio escribir: el clic que lo soltaría lo guarda.
  await elegir();
  const grosor = document.querySelector<HTMLInputElement>(
    `input[aria-label="${t('drawing.prop.lineWidth')}"]`,
  )!;
  grosor.focus();
  await escribir(grosor, '4');
  grosor.addEventListener('blur', () => grosor.dispatchEvent(new Event('change')));
  let dibujar!: () => void;
  sinDibujo = new Promise((r) => {
    dibujar = r;
  });
  hoja().dispatchEvent(new PointerEvent('pointerdown', { bubbles: true, cancelable: true }));
  await hasta(() => texto().includes(t('pdf.saved.objectChanged')), 'el aviso');
  // Mientras se vuelve a pintar la página, siguen ahí: con ellos se irían lo elegido y el foco.
  await hasta(
    () => pedidos.slice(-2).some((p) => p.cuerpo.op === 'render'),
    'que se pida el dibujo',
  );
  await tick(20);
  expect(hay('[data-objeto]')).toBe(true);
  dibujar();
  const { cuerpo } = pedidos.find((x) => x.cuerpo.op === 'editar-imagen')!;
  expect(cuerpo.datos).toEqual({ pagina: 0, ids: ['0'], grosor: 4 });
  // Sigue elegido, y el aviso que ha salido encima no vuelve a montar el visor.
  await hasta(elegido, 'lo elegido');
  expect(montado.querySelector('[data-herramienta]') === visor).toBe(true);

  await tecla('Escape');
  await hasta(() => !elegido(), 'que se suelte');
  await tecla('Escape');
  await hasta(() => !hay('[data-objeto]'), 'que se deje la herramienta');
});

// VISTO EN ROJO: Escape lo soltaba y, al acabar de leerse la página, volvía a estar elegido.
test('lo que se suelta mientras se guarda o se vuelve a leer la página se queda suelto', async () => {
  await abrir();
  await pulsar(t('pdf.menu.organize'));
  await pulsar(t('pdf.tool.objects'));
  await hasta(() => hay('[data-objeto]'), 'los objetos');
  const elegido = () => hay('[data-lo-elegido]');
  const veces = (op: string) => pedidos.filter((x) => x.cuerpo.op === op).length;
  /** Elige el objeto y le cambia el grosor. */
  const cambiarlo = async (grosor: string) => {
    document
      .querySelector('[data-objeto]')!
      .dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true }));
    await hasta(elegido, 'lo elegido');
    const campo = document.querySelector<HTMLInputElement>(
      `input[aria-label="${t('drawing.prop.lineWidth')}"]`,
    )!;
    await escribir(campo, grosor);
    campo.dispatchEvent(new Event('change', { bubbles: true }));
  };
  const retener = (): [Promise<void>, () => void] => {
    let seguir!: () => void;
    return [new Promise<void>((r) => (seguir = r)), () => seguir()];
  };

  // Mientras se vuelve a leer.
  let [espera, seguir] = retener();
  sinObjetos = espera;
  let leidas = veces('objetos');
  await cambiarlo('4');
  await hasta(() => veces('objetos') > leidas, 'que se vuelva a leer');
  expect(elegido()).toBe(true);
  await tecla('Escape');
  expect(elegido()).toBe(false);
  seguir();
  await tick(60);
  expect([elegido(), hay('[data-objeto]')]).toEqual([false, true]);

  // Y mientras se guarda.
  [espera, seguir] = retener();
  [sinObjetos, sinGuardarse] = [null, espera];
  leidas = veces('objetos');
  await cambiarlo('5');
  await hasta(() => veces('editar-imagen') === 2, 'el cambio');
  await tecla('Escape');
  expect(elegido()).toBe(false);
  seguir();
  await hasta(() => veces('objetos') > leidas, 'que se vuelva a leer');
  await tick(60);
  expect([elegido(), hay('[data-objeto]')]).toEqual([false, true]);
});

test('una página con más formas de las que se dan lo dice', async () => {
  formas = 5000;
  await abrir();
  await pulsar(t('pdf.menu.organize'));
  await pulsar(t('pdf.tool.objects'));
  await hasta(() => texto().includes(t('pdf.objects.many', { count: 5000 })), 'el aviso');
  // Y no hay un nodo por cada una.
  expect(document.querySelectorAll('[data-objeto]').length).toBe(2);
});

describe('lo que se mide en la pantalla', () => {
  const rectOriginal = Element.prototype.getBoundingClientRect;
  let zoom = 1;
  /** Lo que se ha desplazado el documento. */
  let bajado = 0;
  /** El visor de (0, 0) a (900, 700), y la hoja n, de 600×800 a zoom 1, en (200, 100 + 900·(n−1)). */
  beforeEach(() => {
    [zoom, bajado] = [1, 0];
    Object.defineProperty(HTMLElement.prototype, 'clientWidth', {
      configurable: true,
      get: () => 48 + 600 * zoom,
    });
    Element.prototype.getBoundingClientRect = function (this: Element) {
      const n = Number(this.parentElement?.getAttribute('data-pagina') ?? 0);
      if (n > 0) return new DOMRect(200, 100 + 900 * (n - 1) - bajado, 600 * zoom, 800 * zoom);
      return new DOMRect(0, 0, 900, 700);
    };
  });
  afterEach(() => {
    Element.prototype.getBoundingClientRect = rectOriginal;
  });
  const arrastrar = async (el: Element, ...puntos: [number, number][]): Promise<void> => {
    puntos.forEach(([clientX, clientY], i) =>
      el.dispatchEvent(
        new PointerEvent(i === 0 ? 'pointerdown' : 'pointermove', {
          clientX,
          clientY,
          pointerId: 1,
          isPrimary: true,
          bubbles: true,
          cancelable: true,
        }),
      ),
    );
    await tick(20);
  };
  const soltar = async (el: Element, clientX: number, clientY: number): Promise<void> => {
    el.dispatchEvent(new PointerEvent('pointerup', { clientX, clientY, pointerId: 1 }));
    await tick(20);
  };
  const regla = (eje: string) => document.querySelector(`[data-regla="${eje}"]`)!;
  const guias = (): string[] =>
    [...document.querySelectorAll('[data-guia]')].map(
      (g) =>
        `${g.closest('[data-pagina]')!.getAttribute('data-pagina')} ${g.getAttribute('data-guia')} ${g.getAttribute('aria-valuetext')}`,
    );
  const guia = () => document.querySelector<HTMLElement>('[data-guia]')!;
  const conReglas = async (unidad = 'pt') => {
    localStorage.setItem(
      'sytue.docs.ana.pdfReglas',
      JSON.stringify({ reglas: true, ajustar: true, unidad }),
    );
    await abrir();
    await pulsar(t('ribbon.tab.view'));
    await hasta(() => regla('y')?.querySelector('text'), 'la regla');
  };
  const anotado = () =>
    pedidos
      .filter((x) => x.url.includes('pdf-aplicar'))
      .map((x) => (x.cuerpo.datos as Record<string, unknown>[])[0]);

  test('se ponen desde la cinta, en la unidad que se elija, y se recuerda', async () => {
    await abrir();
    await pulsar(t('ribbon.tab.view'));
    expect([hay('[data-regla]'), hay('[data-cuadricula]')]).toEqual([false, false]);
    await pulsar(t('view.ruler'));
    expect(boton(t('view.ruler')).getAttribute('aria-pressed')).toBe('true');
    const numeros = (eje: string) =>
      [...regla(eje).querySelectorAll('text')].map((x) => x.textContent).slice(0, 3);
    expect(numeros('y')).toEqual(['0', '2', '4']);
    // Empieza en la esquina de la página que se mira.
    expect(regla('y').querySelector('g')!.getAttribute('transform')).toBe('translate(200 0)');
    expect(regla('x').querySelector('g')!.getAttribute('transform')).toBe('translate(0 100)');
    await escribir(
      document.querySelector<HTMLSelectElement>(`select[aria-label="${t('pdf.rulers.unit')}"]`)!,
      'pt',
    );
    expect(numeros('x')).toEqual(['0', '50', '100']);
    await pulsar(t('sheet.gridlines'));
    const fuertes = hoja().querySelectorAll('[data-cuadricula] path')[1]!.getAttribute('d')!;
    expect(fuertes.startsWith('M50 0V800M100 0V800')).toBe(true);
    expect(fuertes.endsWith('M0 750H600')).toBe(true);
    expect(JSON.parse(localStorage.getItem('sytue.docs.ana.pdfReglas')!)).toEqual({
      reglas: true,
      cuadricula: true,
      finas: false,
      cajas: false,
      ajustar: true,
      unidad: 'pt',
    });
    // Es de la pantalla: al papel no llega.
    await tecla('p', { ctrlKey: true });
    await hasta(() => impreso, 'la impresión');
    expect(impreso).toContain('data-hoja-impresa="9"');
    expect(impreso).not.toContain('cuadricula');
  });

  test('un artículo se lee al ancho de la ventana, y al dejarlo se vuelve al zoom de antes', async () => {
    localStorage.setItem(
      'sytue.docs.ana.pdfSitios',
      JSON.stringify([{ documento: '/a.pdf', pagina: 1, ajuste: 'libre', zoom: 0.5 }]),
    );
    articulos = [
      {
        titulo: 'Crónica',
        cajas: [
          { pagina: 0, rect: [100, 200, 500, 700] },
          { pagina: 2, rect: [0, 400, 50, 700] },
        ],
      },
    ];
    doc = contenido({ articulos: 1 });
    await abrir();
    await abrirIndice();
    const seccion = [...document.querySelectorAll('details')].find((d) =>
      d.textContent!.startsWith(t('pdf.article.title')),
    )!;
    seccion.open = true;
    seccion.dispatchEvent(new Event('toggle'));
    await hasta(() => seccion.querySelector('li button'), 'la lista');
    await pulsar(t('ribbon.tab.view'));
    expect(texto()).toMatch(/\D38%/);
    await pulsar(t('pdf.view.rotate'));
    const idas: unknown[] = [];
    const cont = document.querySelector<HTMLElement>('[role="region"][data-herramienta]')!;
    cont.scrollTo = ((x: ScrollToOptions) => idas.push(x.top)) as typeof cont.scrollTo;
    seccion.querySelector<HTMLElement>('li button')!.click();
    // 600 de ancho para una zona de 400.
    await hasta(() => texto().includes('113%') && idas.length > 0, 'la primera zona');
    expect(hoja().getAttribute('style')).not.toContain('rotate');
    expect(document.querySelectorAll('[data-zona-de-articulo]')).toHaveLength(1);
    // Su borde de arriba está a 100 de el de la hoja, que empieza en 100.
    expect(idas).toHaveLength(1);
    await pulsar(t('nav.nextItem'));
    expect([texto().includes('150%'), paginaActual()]).toEqual([true, '3']);
    expect(hay('[data-pagina="3"] [data-zona-de-articulo]')).toBe(true);
    expect(idas).toHaveLength(2);
    await tecla('Escape');
    expect([hay('[data-zona-de-articulo]'), /\D38%/.test(texto())]).toEqual([false, true]);
  });

  test('las zonas de un artículo se marcan arrastrando, y Escape suelta solo la herramienta', async () => {
    await abrir();
    await abrirIndice();
    await pulsar(t('pdf.outline.create'));
    const seccion = [...document.querySelectorAll('details')].find((d) =>
      d.textContent!.startsWith(t('pdf.article.title')),
    )!;
    seccion.open = true;
    seccion.dispatchEvent(new Event('toggle'));
    await hasta(() => !boton(t('pdf.article.add')).disabled, 'la lista');
    await pulsar(t('pdf.article.add'));
    const capa = document.querySelector('[data-pagina="1"] svg.cursor-crosshair')!;
    await arrastrar(capa, [300, 200], [400, 260]);
    await soltar(capa, 400, 260);
    await arrastrar(capa, [300, 200], [301, 201]);
    await soltar(capa, 301, 201);
    expect(document.querySelectorAll('[data-zona-de-articulo]')).toHaveLength(1);
    await tecla('Escape');
    expect(hay('[data-herramienta="articulo"]')).toBe(false);
    await pulsar(t('pdf.article.resume'));
    expect(hay('[data-herramienta="articulo"]')).toBe(true);
    doc = contenido({ articulos: 1 });
    pedidos = [];
    await pulsar(t('action.save'));
    await escribir(document.querySelector<HTMLInputElement>('#sytue-prompt')!, 'Uno');
    await guardarPregunta();
    await hasta(() => !hay('[data-zona-de-articulo]'), 'que se guarde');
    await tick(60);
    // En la página no se ve nada distinto, y no se vuelve a dibujar.
    expect(pedidos.map((x) => x.cuerpo.op)).not.toContain('render');
    expect(pedidos.filter((x) => x.url.includes('pdf-aplicar')).map((x) => x.cuerpo)).toMatchObject(
      [
        {
          op: 'cambiar-articulo',
          datos: { titulo: 'Uno', cajas: [{ pagina: 0, rect: [100, 640, 200, 700] }] },
        },
      ],
    );
    expect(hay('[data-herramienta="articulo"]')).toBe(false);
  });

  test('una guía sale de la regla y cae en la página que hay debajo', async () => {
    await conReglas();
    await arrastrar(regla('y'), [300, 10], [300, 150]);
    expect(document.querySelector<HTMLElement>('[data-guia-saliendo]')!.style.top).toBe('174px');
    expect(guias()).toEqual([]);
    await soltar(regla('y'), 300, 160);
    expect([hay('[data-guia-saliendo]'), guias()]).toEqual([false, ['1 y 60 pt']]);
    // La de la izquierda da las verticales, y fuera de la página no se pone ninguna.
    await arrastrar(regla('x'), [10, 200], [230, 200]);
    await soltar(regla('x'), 230, 200);
    await arrastrar(regla('x'), [10, 200], [150, 200]);
    expect(hay('[data-guia-saliendo]')).toBe(false);
    await soltar(regla('x'), 150, 200);
    // La página sigue por debajo de lo que se ve, pero ahí no se suelta nada.
    await arrastrar(regla('y'), [300, 10], [300, 750]);
    await soltar(regla('y'), 300, 750);
    expect(guias()).toEqual(['1 y 60 pt', '1 x 30 pt']);
    await pulsar(t('pdf.guides.clear'));
    expect(guias()).toEqual([]);
    expect(boton(t('pdf.guides.clear')).disabled).toBe(true);
    // Ni una ni otra cambian el documento.
    expect(anotado()).toEqual([]);
  });

  test('a otro zoom, la guía sale por donde va el puntero', async () => {
    zoom = 0.5;
    await conReglas();
    await arrastrar(regla('y'), [300, 10], [300, 150]);
    expect(document.querySelector<HTMLElement>('[data-guia-saliendo]')!.style.top).toBe('174px');
    await soltar(regla('y'), 300, 150);
    expect(guias()).toEqual(['1 y 100 pt']);
  });

  test('con el teclado se pone, se mueve y se quita', async () => {
    document.documentElement.lang = 'es';
    await conReglas('cm');
    // Quién tiene el foco en el momento en que aparece, que es cuando ya se puede pulsar otra tecla.
    // VISTO EN ROJO (2026-12-30): llegaba después de pintar y, con la máquina ocupada, tarde.
    let alAparecer: Element | null = null;
    const mira = new MutationObserver(() => {
      if (guias().length > 0) alAparecer ??= document.activeElement;
    });
    mira.observe(document.body, { childList: true, subtree: true });
    (regla('x') as HTMLButtonElement).click();
    await hasta(() => alAparecer, 'la guía');
    mira.disconnect();
    // En medio de lo que se ve de la página: de 200 a 800.
    expect(guias()).toEqual(['1 x 10,58 cm']);
    expect(alAparecer as Element | null).toBe(guia());
    expect(document.activeElement).toBe(guia());
    expect(guia().getAttribute('aria-label')).toBe(t('pdf.guide.x'));
    const tecla = async (key: string, shiftKey = false) => {
      const e = new KeyboardEvent('keydown', { key, shiftKey, bubbles: true, cancelable: true });
      guia().dispatchEvent(e);
      await tick(20);
      return e.defaultPrevented;
    };
    expect(await tecla('ArrowRight')).toBe(true);
    expect(await tecla('ArrowLeft', true)).toBe(true);
    expect(guias()).toEqual(['1 x 9,68 cm']);
    // Las otras dos no son suyas: desplazan el documento.
    expect(await tecla('ArrowDown')).toBe(false);
    for (let i = 0; i < 12; i++) await tecla('ArrowLeft', true);
    expect(guias()).toEqual(['1 x 0 cm']);
    await tecla('Delete');
    expect(guias()).toEqual([]);
    expect(document.activeElement?.getAttribute('role')).toBe('region');
  });

  test('se arrastra, y sacarla de la página la quita', async () => {
    await conReglas();
    (regla('y') as HTMLButtonElement).click();
    await tick(60);
    // De 100 a 700 se ven 600 de los 800.
    expect(guias()).toEqual(['1 y 300 pt']);
    await arrastrar(guia(), [300, 400], [300, 425]);
    expect(guias()).toEqual(['1 y 325 pt']);
    await tecla('Escape');
    expect(guias()).toEqual(['1 y 300 pt']);
    await arrastrar(guia(), [300, 400], [300, 350]);
    await soltar(guia(), 300, 350);
    expect(guias()).toEqual(['1 y 250 pt']);
    await arrastrar(guia(), [300, 350], [300, 90]);
    await soltar(guia(), 300, 90);
    expect(guias()).toEqual([]);
  });

  test('lo que se dibuja cae en las guías y en la cuadrícula, si se quiere', async () => {
    await conReglas();
    await arrastrar(regla('x'), [10, 200], [243, 200]);
    await soltar(regla('x'), 243, 200);
    const rectangulo = async (desde: [number, number], hasta: [number, number]) => {
      await pulsar(t('pdf.ribbon.tab.annotate'));
      await pulsar(t('pdf.tool.rect'));
      const capa = document.querySelector('[data-pagina="1"] svg.cursor-crosshair')!;
      const antes = anotado().length;
      await arrastrar(capa, desde, hasta);
      await soltar(capa, ...hasta);
      await hasta_(antes);
      return anotado()[antes]!.rect;
    };
    const hasta_ = (antes: number) => hasta(() => anotado().length > antes, 'el rectángulo');
    // La guía está en 43: 41 cae en ella, y 100 de abajo queda lejos de todo.
    expect(await rectangulo([241, 211], [317, 300])).toEqual([43, 600, 117, 689]);
    await pulsar(t('ribbon.tab.view'));
    await pulsar(t('sheet.gridlines'));
    expect(await rectangulo([241, 211], [317, 302])).toEqual([40, 600, 120, 690]);
    await pulsar(t('ribbon.tab.view'));
    await pulsar(t('pdf.snap'));
    expect(await rectangulo([241, 211], [317, 302])).toEqual([41, 598, 117, 689]);
  });

  test('a mano alzada no se ajusta nada', async () => {
    await conReglas();
    await pulsar(t('sheet.gridlines'));
    await pulsar(t('pdf.ribbon.tab.annotate'));
    await pulsar(t('pdf.tool.pen'));
    const capa = document.querySelector('[data-pagina="1"] svg.cursor-crosshair')!;
    await arrastrar(capa, [241, 211], [262, 233]);
    await soltar(capa, 262, 233);
    await hasta(() => anotado().length, 'el trazo');
    expect(anotado()[0]!.trazos).toEqual([
      [
        [41, 689],
        [62, 667],
      ],
    ]);
  });

  test('la goma manda por dónde ha pasado, y un toque también borra', async () => {
    await conReglas();
    await pulsar(t('pdf.ribbon.tab.annotate'));
    await pulsar(t('drawing.tool.eraser'));
    const capa = document.querySelector('[data-pagina="1"] svg.cursor-crosshair')!;
    await arrastrar(capa, [241, 211], [262, 233]);
    const goma = document.querySelector('[data-goma] circle')!;
    expect(['cx', 'cy', 'r'].map((a) => goma.getAttribute(a))).toEqual(['62', '133', '6']);
    await soltar(capa, 262, 233);
    expect(hay('[data-goma]')).toBe(false);
    await hasta(() => anotado().length === 1, 'lo borrado');
    await arrastrar(capa, [241, 211]);
    await soltar(capa, 241, 211);
    await hasta(() => anotado().length === 2, 'el toque');
    const pasadas = pedidos
      .filter((x) => x.cuerpo.op === 'borrar-trazos')
      .map((x) => x.cuerpo.datos);
    expect(pasadas).toEqual([
      [
        {
          pagina: 0,
          puntos: [
            [41, 689],
            [62, 667],
          ],
          radio: 6,
        },
      ],
      [{ pagina: 0, puntos: [[41, 689]], radio: 6 }],
    ]);
  });

  describe('las marcas de rellenar', () => {
    const conMarca = async (clave: Parameters<typeof t>[0]) => {
      await pulsar(t('pdf.ribbon.tab.form'));
      await pulsar(t(clave));
      return document.querySelector('[data-pagina="1"] svg.cursor-crosshair')!;
    };
    /** De un punto a otro de la página, desde arriba a la izquierda. */
    const poner = async (capa: Element, [x, y]: [number, number], [dx, dy] = [0, 0]) => {
      const van = anotado().length;
      await arrastrar(capa, [200 + x, 100 + y], [200 + x + dx, 100 + y + dy]);
      await soltar(capa, 200 + x + dx, 100 + y + dy);
      await hasta(() => anotado().length > van, 'la marca');
      return anotado()[van]!;
    };

    test('de un clic, centrada; arrastrar da el tamaño, que se queda, y no pierde el color', async () => {
      await abrir();
      const capa = await conMarca('pdf.mark.circle');
      expect(await poner(capa, [100, 200])).toEqual({
        pagina: 0,
        tipo: 'elipse',
        rect: [93, 593, 107, 607],
        color: [17 / 255, 24 / 255, 39 / 255],
        opacidad: 1,
        grosor: 2,
        autor: 'Ana',
      });
      await arrastrar(capa, [300, 300], [330, 340]);
      expect(document.querySelector('[data-marca="aro"] ellipse')!.getAttribute('ry')).toBe('20');
      await soltar(capa, 330, 340);
      await hasta(() => anotado().length === 2, 'la grande');
      expect(anotado()[1]!.rect).toEqual([100, 560, 130, 600]);
      expect((await poner(capa, [300, 300])).rect).toEqual([285, 480, 315, 520]);
      // Cada una guarda la suya, y el color de una es el de todas y de nada más.
      await pulsar(t('pdf.color.red'));
      const punto = await poner(await conMarca('pdf.mark.dot'), [50, 50]);
      expect(punto.rect).toEqual([47, 747, 53, 753]);
      expect(punto.color_interior).toEqual(punto.color as number[]);
      expect(punto.color).toEqual([239 / 255, 68 / 255, 68 / 255]);
      await pulsar(t('pdf.ribbon.tab.annotate'));
      await pulsar(t('pdf.tool.rect'));
      expect(boton(t('pdf.color.amber')).getAttribute('aria-pressed')).toBe('true');
    });

    test('el relleno de las figuras no tapa lo que se rodea', async () => {
      await abrir();
      await pulsar(t('pdf.ribbon.tab.annotate'));
      await pulsar(t('pdf.tool.rect'));
      const relleno = [...document.querySelectorAll<HTMLInputElement>('input[type="color"]')].at(
        -1,
      )!;
      await escribir(relleno, '#00ff00');
      const capa = document.querySelector('[data-pagina="1"] svg.cursor-crosshair')!;
      expect((await poner(capa, [100, 100], [50, 50])).color_interior).toEqual([0, 1, 0]);
      expect(
        (await poner(await conMarca('pdf.mark.circle'), [100, 200])).color_interior,
      ).toBeUndefined();
    });

    test('sobre un comentario se coge, y con él elegido un clic fuera solo lo suelta', async () => {
      doc = contenido({
        anotaciones: [{ pagina: 0, tipo: 'Ink', rect: [90, 590, 110, 610], texto: '' }],
      } as Partial<Contenido>);
      await abrir();
      const capa = await conMarca('pdf.mark.check');
      const puesta = () => document.querySelector('[data-comentario="0"]')!;
      const elegida = () => puesta().getAttribute('aria-pressed') === 'true';
      const elegir = async () => {
        await arrastrar(puesta().querySelector('rect:last-of-type')!, [300, 300]);
        await soltar(puesta().querySelector('rect:last-of-type')!, 300, 300);
        await hasta(elegida, 'elegida');
      };
      await elegir();
      await arrastrar(capa, [500, 500]);
      await soltar(capa, 500, 500);
      expect(elegida()).toBe(false);
      expect(anotado()).toHaveLength(0);
      // Escape la suelta antes que la herramienta.
      await elegir();
      await tecla('Escape');
      expect(elegida()).toBe(false);
      expect(boton(t('pdf.mark.check')).getAttribute('aria-pressed')).toBe('true');
      expect((await poner(capa, [300, 300])).trazos).toHaveLength(1);
      // Arrastrando sí que la pone.
      await elegir();
      expect((await poner(capa, [300, 400], [20, 20])).tipo).toBe('tinta');
    });
  });

  describe('con qué dibuja cada herramienta', () => {
    const capa = () => document.querySelector('[data-pagina="1"] svg.cursor-crosshair')!;
    /** Arrastra con la herramienta puesta y da lo que se ha pedido poner. */
    const dibujar = async () => {
      const van = anotado().length;
      await arrastrar(capa(), [300, 300], [340, 350]);
      await soltar(capa(), 340, 350);
      await hasta(() => anotado().length > van, 'lo dibujado');
      await tick(20);
      return anotado()[van]!;
    };
    const como = (a: Record<string, unknown>) => [a.tipo, a.color, a.opacidad, a.grosor];
    const numero = async (rotulo: string, valor: string, evento: string) => {
      const c = [...document.querySelectorAll<HTMLInputElement>('input')].find(
        (x) => (x.getAttribute('aria-label') ?? x.closest('label')?.textContent) === rotulo,
      )!;
      c.value = valor;
      c.dispatchEvent(new Event(evento, { bubbles: true }));
      await tick(20);
    };
    const coger = async (clave: Parameters<typeof t>[0]) => {
      await pulsar(t('pdf.ribbon.tab.annotate'));
      await pulsar(t(clave));
    };
    const [rojo, ambar] = [
      [239 / 255, 68 / 255, 68 / 255],
      [249 / 255, 185 / 255, 35 / 255],
    ];

    test('cada una guarda lo suyo, y sigue ahí al volver a abrir', async () => {
      await abrir();
      await coger('pdf.tool.rect');
      await pulsar(t('pdf.color.red'));
      await numero(t('pdf.thickness'), '6', 'input');
      await numero(t('pdf.opacity'), '30', 'change');
      expect(como(await dibujar())).toEqual(['rectangulo', rojo, 0.3, 6]);
      await coger('pdf.tool.ellipse');
      expect(como(await dibujar())).toEqual(['elipse', ambar, 1, 2]);
      render(null, montado);
      await abrir();
      await coger('pdf.tool.rect');
      expect(boton(t('pdf.color.red')).getAttribute('aria-pressed')).toBe('true');
      expect(como(await dibujar())).toEqual(['rectangulo', rojo, 0.3, 6]);
    });

    test('las demás medidas salen de su menú, y cada una da al motor lo que necesita', async () => {
      await abrir();
      await pulsar(t('pdf.ribbon.tab.annotate'));
      const menu = () =>
        [...document.querySelectorAll('button[aria-haspopup="menu"]')].find((b) =>
          MEDIDAS.some((c) => t(c) === b.getAttribute('aria-label')),
        ) as HTMLButtonElement;
      const MEDIDAS = [
        'pdf.measure.more',
        'pdf.tool.angle',
        'pdf.tool.diameter',
        'pdf.tool.radius',
        'pdf.tool.arcRadius',
        'pdf.tool.circleArea',
        'pdf.tool.volume',
      ] as const;
      const medir = async (clave: (typeof MEDIDAS)[number]) => {
        menu().click();
        await hasta(() => hay('[role="menuitemradio"]'), 'el menú');
        const filas = [...document.querySelectorAll<HTMLElement>('[role="menuitemradio"]')];
        expect(filas.map((f) => f.textContent)).toEqual(MEDIDAS.slice(1).map((c) => t(c)));
        // Marcada está la que dice el botón, con su dibujo.
        const puesta = filas.filter((f) => f.getAttribute('aria-checked') === 'true');
        const dice = menu().getAttribute('aria-label')!;
        expect(puesta.map((f) => f.textContent)).toEqual(
          dice === t('pdf.measure.more') ? [] : [dice],
        );
        const dibujo = (de: Element) => de.querySelector('svg')!.innerHTML;
        expect(dibujo(menu())).toBe(dibujo(puesta[0] ?? filas[0]!));
        filas.find((f) => f.textContent === t(clave))!.click();
        await hasta(() => menu().getAttribute('aria-label') === t(clave), 'la elegida');
        await hasta(() => !!capa(), 'la capa');
      };
      expect(menu().getAttribute('aria-label')).toBe(t('pdf.measure.more'));
      await numero(t('pdf.measure.scale'), '50', 'input');

      await medir('pdf.tool.circleArea');
      await arrastrar(capa(), [300, 300], [330, 340]);
      const circulo = capa().querySelector('circle:last-of-type')!;
      const linea = capa().querySelector('line:last-of-type')!;
      const de = (el: Element, ...que: string[]) => que.map((q) => Number(el.getAttribute(q)));
      const [cx, cy, r] = de(circulo, 'cx', 'cy', 'r');
      expect([cx, cy]).toEqual(de(linea, 'x1', 'y1'));
      const [x2, y2] = de(linea, 'x2', 'y2');
      expect(r).toBeCloseTo(Math.hypot(x2! - cx!, y2! - cy!), 6);
      expect(r).toBeGreaterThan(10);
      expect(circulo.getAttribute('stroke-width')).toBe('2');
      let van = anotado().length;
      await soltar(capa(), 330, 340);
      await hasta(() => anotado().length > van, 'el círculo');
      expect(anotado()[van]).toMatchObject({ tipo: 'circulo', escala: 50 });
      expect(anotado()[van]!.puntos).toHaveLength(2);
      expect(anotado()[van]).not.toHaveProperty('altura');

      await medir('pdf.tool.diameter');
      await arrastrar(capa(), [300, 300], [330, 340]);
      const [mx, my, mr] = de(capa().querySelector('circle:last-of-type')!, 'cx', 'cy', 'r');
      expect(mr).toBeCloseTo(r! / 2, 6);
      expect(capa().querySelector('circle:last-of-type')!.getAttribute('stroke-width')).toBe('0.5');
      expect([mx, my].map((v) => v!.toFixed(3))).toEqual(
        [(cx! + x2!) / 2, (cy! + y2!) / 2].map((v) => v.toFixed(3)),
      );
      await soltar(capa(), 330, 340);
      await tick(20);

      const esquina = async (x: number, y: number) => {
        await arrastrar(capa(), [x, y]);
        await soltar(capa(), x, y);
      };
      await medir('pdf.tool.angle');
      van = anotado().length;
      for (const [x, y] of [
        [300, 300],
        [360, 300],
        [360, 380],
      ] as const)
        await esquina(x, y);
      await hasta(() => anotado().length > van, 'el ángulo');
      expect(anotado()[van]).toMatchObject({ tipo: 'angulo', escala: 50 });
      expect(anotado()[van]!.puntos).toHaveLength(3);
      expect(hay('[data-por-puntos]')).toBe(false);

      // La base se cierra volviendo a su primera esquina, pero sin altura no hay volumen.
      await medir('pdf.tool.volume');
      van = anotado().length;
      const base = [
        [300, 300],
        [360, 300],
        [360, 380],
        [300, 300],
      ] as const;
      const pasa: boolean[] = [];
      const mirar = (e: Event) => void pasa.push(!e.defaultPrevented);
      document.addEventListener('pointerdown', mirar);
      for (const [x, y] of base) await esquina(x, y);
      document.removeEventListener('pointerdown', mirar);
      // La última no deja que el navegador se lleve el foco a la página.
      expect(pasa).toEqual([true, true, true, false]);
      const altura = () =>
        [...document.querySelectorAll<HTMLInputElement>('label input')].find(
          (x) => x.closest('label')!.textContent === t('pdf.measure.height'),
        )!;
      await hasta(() => document.activeElement === altura(), 'la altura');
      expect(document.querySelectorAll('[data-por-puntos] circle')).toHaveLength(3);
      await escribir(altura(), '2,5');
      altura().dispatchEvent(
        new KeyboardEvent('keydown', { key: 'Enter', bubbles: true, cancelable: true }),
      );
      await hasta(() => anotado().length > van, 'el volumen');
      expect(anotado()[van]).toMatchObject({ tipo: 'volumen', escala: 50, altura: 2.5 });
      expect(anotado()[van]!.puntos).toHaveLength(3);
      // El siguiente ya la lleva.
      for (const [x, y] of base) await esquina(x, y);
      await hasta(() => anotado().length > van + 1, 'el segundo');
      expect(anotado()[van + 1]).toMatchObject({ tipo: 'volumen', altura: 2.5, decimal: ',' });
    });

    test('escala por página, herencia /VP, lectura en vivo al arrastrar, guardado y calibración', async () => {
      const base = contenido();
      doc = contenido({
        paginas: base.paginas.map((p) =>
          p.numero === 1
            ? { ...p, escala: 50 }
            : p.numero === 2
              ? {
                  ...p,
                  escala: 100,
                  escalas: [
                    { bbox: [0, 0, p.ancho, p.alto], escala: 100 },
                    { bbox: [0, 0, 200, 200], escala: 10 },
                  ],
                }
              : p,
        ),
      });
      await abrir();
      await pulsar(t('pdf.ribbon.tab.annotate'));

      const campoEscala = () =>
        document.querySelector<HTMLInputElement>(`input[aria-label="${t('pdf.measure.scale')}"]`)!;
      expect(campoEscala().value).toBe('50');
      expect(document.querySelector('[data-escala-plano]')?.textContent).toBe(
        t('pdf.measure.fromPlan', { n: '50' }),
      );

      // Arrastrar «Medir» enseña la lectura en vivo con coma decimal y envía `decimal: ','`.
      await pulsar(t('pdf.tool.measure'));
      await arrastrar(capa(), [300, 300], [360, 300]);
      const viva = document.querySelector('[data-medida-viva]')?.textContent ?? '';
      expect(viva).toMatch(/,\d+ (?:mm|m)$/);
      const van = anotado().length;
      await soltar(capa(), 360, 300);
      await hasta(() => anotado().length > van, 'la medida');
      expect(anotado()[van]).toMatchObject({ tipo: 'medida', escala: 50, decimal: ',' });

      // Cambiar la escala de la página 1 no pisa la de la página 2, y se guarda con `escala-pagina`.
      await numero(t('pdf.measure.scale'), '25', 'input');
      expect(document.querySelector('[data-escala-plano]')).toBeNull();
      const pedidosAntes = pedidos.length;
      await pulsar(t('pdf.measure.saveToPage'));
      await hasta(
        () => pedidos.slice(pedidosAntes).some((p) => p.cuerpo.op === 'escala-pagina'),
        'guardar escala en /VP',
      );
      const guardado = pedidos.slice(pedidosAntes).find((p) => p.cuerpo.op === 'escala-pagina')!;
      expect(guardado.cuerpo).toMatchObject({
        op: 'escala-pagina',
        datos: { escala: 25 },
        campos: { pagina: '1' },
      });

      // Calibrar escala con una línea conocida: muestra la pista, enseña distancia en papel y abre el diálogo.
      await pulsar(t('pdf.measure.calibrate'));
      expect(texto()).toContain(t('pdf.measure.calibrateHint'));
      await arrastrar(capa(), [300, 300], [372, 300]);
      expect(document.querySelector('[data-medida-viva]')?.textContent).toMatch(/,\d+ mm$/);
      await soltar(capa(), 372, 300);
      await hasta(() => hay('[role="dialog"]'), 'diálogo de calibración');
      const dlg = document.querySelector('[role="dialog"]')!;
      const campoLong = dlg.querySelector<HTMLInputElement>('input[inputmode="decimal"]')!;
      await escribir(campoLong, '5');
      const antesCal = pedidos.length;
      campoLong.form!.requestSubmit();
      await hasta(
        () => pedidos.slice(antesCal).some((p) => p.cuerpo.op === 'escala-pagina'),
        'escala calibrada guardada',
      );
      const cal = pedidos.slice(antesCal).find((p) => p.cuerpo.op === 'escala-pagina')!;
      expect(cal.cuerpo).toMatchObject({
        op: 'escala-pagina',
        campos: { pagina: '1' },
      });
      expect((cal.cuerpo.datos as { escala: number; unidad: string }).unidad).toBe('m');
      expect((cal.cuerpo.datos as { escala: number }).escala).toBeGreaterThan(0);
    });

    test('una zona se resalta como el texto: con lo suyo y dejando ver debajo', async () => {
      await abrir();
      await pulsar(t('pdf.tool.highlightArea'));
      await arrastrar(capa(), [300, 300], [340, 350]);
      const previa = capa().querySelector('rect:last-of-type')!;
      expect(['fill', 'fill-opacity', 'stroke'].map((x) => previa.getAttribute(x))).toEqual([
        '#f9b923',
        '0.4',
        null,
      ]);
      await soltar(capa(), 340, 350);
      await hasta(() => anotado().length === 1, 'lo resaltado');
      const [a] = anotado();
      expect(como(a!)).toEqual(['resaltado', ambar, 0.4, 2]);
      const [x0, y0, x1, y1] = a!.rect as number[];
      expect([x1! - x0! > 0, y1! - y0! > 0]).toEqual([true, true]);
      // Lo suyo no es lo del resaltador de texto.
      await numero(t('pdf.opacity'), '70', 'change');
      await pulsar(t('pdf.tool.highlight'));
      const opacidad = [...document.querySelectorAll<HTMLInputElement>('input')].find(
        (x) =>
          (x.getAttribute('aria-label') ?? x.closest('label')?.textContent) === t('pdf.opacity'),
      )!;
      expect(opacidad.value).toBe('40');
    });

    test('un sello que es una imagen viaja con su nombre y sus bytes', async () => {
      localStorage.setItem(
        'sytue.docs.ana.pdfSellos',
        '[{"texto":"Cuño","imagen":"data:image/png;base64,iVBORw=="}]',
      );
      await abrir();
      await coger('pdf.tool.stamp');
      await arrastrar(capa(), [300, 300], [340, 350]);
      await soltar(capa(), 340, 350);
      await hasta(() => hay('#pdf-sello'), 'el diálogo');
      await pulsar('Cuño');
      await pulsar(t('pdf.stamp.place'));
      await hasta(() => anotado().length === 1, 'el sello');
      const { tipo, texto: nombre, imagen, etiqueta } = anotado()[0]!;
      expect([tipo, nombre, imagen, etiqueta]).toEqual(['sello', 'Cuño', 'iVBORw==', undefined]);
    });

    test('el relleno es de cada figura, y se quita', async () => {
      const sinFondo = () => boton(t('pdf.fill.none')).getAttribute('aria-pressed') === 'true';
      await abrir();
      await coger('pdf.tool.ellipse');
      expect(sinFondo()).toBe(true);
      await numero(t('group.fill'), '#00ff00', 'input');
      expect(sinFondo()).toBe(false);
      expect((await dibujar()).color_interior).toEqual([0, 1, 0]);
      await coger('pdf.tool.rect');
      expect((await dibujar()).color_interior).toBeUndefined();
      await coger('pdf.tool.ellipse');
      await pulsar(t('pdf.fill.none'));
      expect((await dibujar()).color_interior).toBeUndefined();
      // Fuera de su sitio, la opacidad se queda en el tope más cercano.
      await numero(t('pdf.opacity'), '900', 'change');
      expect((await dibujar()).opacidad).toBe(1);
      await numero(t('pdf.opacity'), '-3', 'change');
      expect((await dibujar()).opacidad).toBe(0.01);
    });

    test('el estilo de la línea es de las que la llevan, y solo una forma se riza', async () => {
      const estilo = () =>
        [...document.querySelectorAll('select')].find(
          (x) => x.getAttribute('aria-label') === t('border.style'),
        );
      const elegir = async (v: string) => {
        estilo()!.value = v;
        estilo()!.dispatchEvent(new Event('change', { bubbles: true }));
        await tick(20);
      };
      await abrir();
      await coger('pdf.tool.rect');
      expect(estilo()!.value).toBe('seguida');
      await elegir('guiones');
      expect(estilo()!.value).toBe('guiones');
      expect((await dibujar()).guiones).toEqual([8, 4]);
      await elegir('nube');
      expect((await dibujar()).nube).toBe(1);
      await coger('pdf.tool.line');
      expect([...estilo()!.options].map((o) => o.value)).toEqual(['seguida', 'guiones', 'puntos']);
      await coger('pdf.tool.text');
      expect(estilo()).toBeUndefined();
    });

    test('con la mano se elige para la que se coja', async () => {
      await abrir();
      await pulsar(t('pdf.ribbon.tab.annotate'));
      await pulsar(t('pdf.color.red'));
      await coger('pdf.tool.ellipse');
      expect(como(await dibujar())).toEqual(['elipse', rojo, 1, 2]);
      await coger('pdf.tool.rect');
      expect(como(await dibujar())).toEqual(['rectangulo', ambar, 1, 2]);
    });

    test('sigue puesta tras dibujar; sin la chincheta se vuelve a la mano, y se recuerda', async () => {
      const puesta = (clave: Parameters<typeof t>[0]) =>
        boton(t(clave)).getAttribute('aria-pressed') === 'true';
      await abrir();
      await coger('pdf.tool.rect');
      await dibujar();
      expect([puesta('pdf.tool.keep'), puesta('pdf.tool.rect')]).toEqual([true, true]);
      await pulsar(t('pdf.tool.keep'));
      falla = true;
      await dibujar();
      expect(puesta('pdf.tool.rect')).toBe(true); // no se ha puesto nada
      falla = false;
      await dibujar();
      await hasta(() => !puesta('pdf.tool.rect'), 'la mano');
      render(null, montado);
      await abrir();
      // Con el lápiz se escribe.
      await coger('pdf.tool.pen');
      expect(puesta('pdf.tool.keep')).toBe(false);
      expect((await dibujar()).tipo).toBe('tinta');
      expect(puesta('pdf.tool.pen')).toBe(true);
      await pulsar(t('pdf.tool.keep'));
      expect(puesta('pdf.tool.keep')).toBe(true);
    });

    test('solo se suelta la que acaba de dibujar', async () => {
      const puesta = () => boton(t('pdf.tool.ellipse')).getAttribute('aria-pressed') === 'true';
      await abrir();
      await coger('pdf.tool.rect');
      await pulsar(t('pdf.tool.keep'));
      // La que se coge mientras se guarda se queda.
      let seguirGuardando = () => {};
      sinGuardarse = new Promise((r) => (seguirGuardando = r));
      await dibujar();
      await pulsar(t('pdf.tool.ellipse'));
      const van = versiones.length;
      sinGuardarse = null;
      seguirGuardando();
      await hasta(() => versiones.length > van, 'lo guardado');
      await tick(60);
      expect(puesta()).toBe(true);
      // Y lo que se marca desde el panel va con lo de su marca, y no suelta nada.
      await tecla('f', { ctrlKey: true });
      await escribir(document.querySelector<HTMLInputElement>('input[type="search"]')!, 'plazo');
      await hasta(() => hay('[data-marcar-hallazgos]'), 'el panel');
      const antes = anotado().length;
      document
        .querySelector<HTMLButtonElement>('[data-marcar-hallazgos] button.bg-primary')!
        .click();
      await hasta(() => anotado().length > antes, 'lo marcado');
      expect(como(anotado()[antes]!)).toEqual(['resaltado', ambar, 0.4, 1]);
      await hasta(() => versiones.length > van + 1, 'lo marcado, guardado');
      await tick(60);
      expect(puesta()).toBe(true);
    });
  });

  test('poner uno con los comentarios ocultos avisa, y deja mostrarlos', async () => {
    await abrir();
    await pulsar(t('ribbon.tab.view'));
    await pulsar(t('comments.hide'));
    await cambiar();
    expect(texto()).not.toContain(t('pdf.comments.hidden'));
    await pulsar(t('pdf.ribbon.tab.annotate'));
    await pulsar(t('pdf.tool.pen'));
    const capa = document.querySelector('[data-pagina="1"] svg.cursor-crosshair')!;
    await arrastrar(capa, [241, 211], [262, 233]);
    await soltar(capa, 262, 233);
    await hasta(() => texto().includes(t('pdf.comments.hidden')), 'el aviso');
    await pulsar(t('comments.show'));
    expect(texto()).not.toContain(t('comments.show'));
    await pulsar(t('ribbon.tab.view'));
    expect(boton(t('comments.hide')).getAttribute('aria-pressed')).toBe('false');
  });

  test('se señala dónde hay un comentario, pero no sus respuestas, que no se pintan', async () => {
    const nota = { pagina: 0, tipo: 'Text', rect: [100, 600, 120, 620] };
    doc = contenido({
      anotaciones: [
        { ...nota, texto: 'uno' },
        { ...nota, texto: 'respuesta', respuesta_a: 0 },
        { ...nota, texto: 'del grupo', respuesta_a: 0, grupo: true },
      ],
    } as Partial<Contenido>);
    await abrir();
    const señalados = [...document.querySelectorAll('[data-pagina="1"] rect > title')];
    expect(señalados.map((x) => x.textContent)).toEqual(['uno', 'del grupo']);
  });

  test('«Elegir varios» suma al tocar, no suelta al desplazar y se apaga sin nada elegido', async () => {
    const caja = { pagina: 0, tipo: 'Square', texto: 'caja' };
    doc = contenido({
      anotaciones: [
        { ...caja, rect: [100, 600, 160, 650] },
        { ...caja, rect: [200, 600, 260, 650] },
      ],
    } as Partial<Contenido>);
    await abrir();
    const comentario = (n: number) => document.querySelector(`[data-comentario="${n}"]`)!;
    const elegidos = () =>
      [0, 1].filter((n) => comentario(n).getAttribute('aria-pressed') === 'true');
    const tocar = async (n: number) => {
      const en = comentario(n).querySelector('rect:last-of-type')!;
      await arrastrar(en, [320, 300]);
      await soltar(en, 320, 300);
      en.dispatchEvent(new MouseEvent('click', { bubbles: true }));
      await tick(20);
    };
    const interruptor = () => boton(t('pdf.select.many'));
    await tocar(0);
    expect(elegidos()).toEqual([0]);
    // Con ratón no se ve: ahí está Mayús.
    expect(interruptor().className).toContain('hidden shrink-0 pointer-coarse:inline-block');
    await pulsar(t('pdf.select.many'));
    expect(interruptor().getAttribute('aria-pressed')).toBe('true');
    await tocar(1);
    expect(elegidos()).toEqual([0, 1]);
    const fuera = document.querySelector('[data-herramienta] [data-pagina="1"]')!;
    await arrastrar(fuera, [500, 700]);
    expect(elegidos()).toEqual([0, 1]);
    await tocar(0);
    await tocar(1);
    expect(elegidos()).toEqual([]);
    // Apagado: el siguiente vuelve a ser uno solo.
    await tocar(0);
    expect(interruptor().getAttribute('aria-pressed')).toBe('false');
    await tocar(1);
    expect(elegidos()).toEqual([1]);
    await arrastrar(fuera, [500, 700]);
    expect(elegidos()).toEqual([]);
  });

  test('lo que se mueve cae por cualquiera de sus bordes, y un tirador, por él', async () => {
    doc = contenido({
      anotaciones: [{ pagina: 0, tipo: 'Square', rect: [100, 600, 160, 650], texto: 'caja' }],
    } as Partial<Contenido>);
    await conReglas();
    await arrastrar(regla('x'), [10, 200], [402, 200]);
    await soltar(regla('x'), 402, 200);
    const comentario = () => document.querySelector('[data-comentario="0"]')!;
    comentario().dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true }));
    await tick(20);
    const cogido = () => comentario().querySelector('rect:last-of-type')!;
    // La guía está en 202: su borde derecho, en 160, se queda a dos.
    await arrastrar(cogido(), [320, 300], [360, 300]);
    await soltar(cogido(), 360, 300);
    await hasta(() => anotado().length === 1, 'el movimiento');
    expect(anotado()[0]!.rect).toEqual([142, 600, 202, 650]);
    // Tirando de una esquina manda ella: que el borde de enfrente pase por 140 da igual.
    await arrastrar(regla('x'), [10, 200], [340, 200]);
    await soltar(regla('x'), 340, 200);
    const abajo = document.querySelector('[data-tirador="2"]')!;
    await arrastrar(abajo, [360, 300], [399, 330]);
    await soltar(abajo, 399, 330);
    await hasta(() => anotado().length === 2, 'el estirón');
    expect(anotado()[1]!.rect).toEqual([100, 570, 202, 650]);
  });

  test('una línea cae por cualquiera de sus puntos', async () => {
    const puntos = [
      [100, 400],
      [150, 500],
      [300, 450],
    ];
    doc = contenido({
      anotaciones: [{ pagina: 0, tipo: 'PolyLine', rect: [100, 400, 300, 500], puntos }],
    } as Partial<Contenido>);
    await conReglas();
    await arrastrar(regla('x'), [10, 200], [402, 200]);
    await soltar(regla('x'), 402, 200);
    const comentario = document.querySelector('[data-comentario="0"]')!;
    comentario.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true }));
    await tick(20);
    const cogida = comentario.querySelector('polyline:last-of-type')!;
    await arrastrar(cogida, [350, 400], [400, 400]);
    await soltar(cogida, 400, 400);
    await hasta(() => anotado().length === 1, 'el movimiento');
    expect(anotado()[0]!.rect).toEqual([152, 400, 352, 500]);
    const segundo = document.querySelector('[data-tirador="1"]')!;
    await arrastrar(segundo, [350, 400], [400, 400]);
    await soltar(segundo, 400, 400);
    await hasta(() => anotado().length === 2, 'el estirón');
    expect((anotado()[1]!.puntos as number[][]).map(([x]) => x)).toEqual([100, 202, 300]);
  });

  test('con la vista girada no hay reglas, y pedirlas la endereza', async () => {
    await conReglas();
    (regla('y') as HTMLButtonElement).click();
    await tick(60);
    await pulsar(t('pdf.view.rotate'));
    expect([hay('[data-regla]'), hay('[data-guia]')]).toEqual([false, false]);
    await pulsar(t('sheet.gridlines'));
    expect(hoja().getAttribute('style')).not.toContain('rotate');
    expect([hay('[data-regla]'), hay('[data-guia]'), hay('[data-cuadricula]')]).toEqual([
      true,
      true,
      true,
    ]);
  });

  test('la zona que se dibuja para recortar vuelve al diálogo hecha márgenes', async () => {
    await abrir();
    await pulsar(t('pdf.menu.organize'));
    await pulsar(t('pdf.menu.tools'));
    const deRecortar = (rotulo: DocsKey) =>
      [...document.querySelectorAll('label')]
        .find((x) => x.textContent!.startsWith(t(rotulo)))!
        .querySelector<HTMLInputElement | HTMLSelectElement>('input, select')!;
    await escribir(deRecortar('pdf.crop.box'), 'corte');
    await pulsar(t('pdf.crop.draw'));
    expect(hay('[role=dialog]')).toBe(false);
    const lienzo = '[data-pagina="1"] svg.cursor-crosshair';
    await hasta(() => hay(lienzo), 'dónde dibujar');
    const capa = document.querySelector(lienzo)!;
    // La hoja está en 200,100 y mide 600 × 800.
    await arrastrar(capa, [210, 130], [400, 500], [780, 860]);
    await soltar(capa, 780, 860);
    await hasta(() => hay('[role=dialog]'), 'el diálogo');
    expect(deRecortar('pdf.tools.crop.margins').value).toBe('10,40,20,30');
    expect(deRecortar('pdf.crop.box').value).toBe('corte');
  });

  test('las cajas de cada página se ven con su nombre, y se recuerda', async () => {
    const cajas = () => [...document.querySelectorAll<HTMLElement>('[data-cajas]')];
    await abrir();
    await pulsar(t('ribbon.tab.view'));
    // Sin ninguna puesta no hay nada que ver, y se dice.
    expect(boton(t('pdf.view.boxes')).disabled).toBe(true);
    expect(boton(t('pdf.view.boxes')).title).toBe(t('pdf.view.boxes.none'));
    render(null, montado);

    // La sangre se sale de lo que se ve: su nombre, no.
    doc.paginas[0]!.cajas = { corte: [30, 40, 570, 760], sangrado: [-9, -9, 609, 700] };
    await abrir();
    await pulsar(t('ribbon.tab.view'));
    expect(cajas()).toHaveLength(0);
    await pulsar(t('pdf.view.boxes'));
    expect(boton(t('pdf.view.boxes')).getAttribute('aria-pressed')).toBe('true');
    expect(cajas()).toHaveLength(1);
    const pintadas = [...cajas()[0]!.querySelectorAll('rect')].map((r) => [
      r.dataset.caja,
      ...['x', 'y', 'width', 'height'].map((x) => Number(r.getAttribute(x))),
    ]);
    expect(pintadas).toEqual([
      ['corte', 30, 40, 540, 720],
      ['sangrado', -9, 100, 618, 709],
    ]);
    // Se distinguen sin el color: también por las rayas.
    const rayas = [...cajas()[0]!.querySelectorAll('rect')].map((r) =>
      r.getAttribute('stroke-dasharray'),
    );
    expect(new Set(rayas).size).toBe(2);
    const nombres = [...cajas()[0]!.querySelectorAll('span')];
    expect(nombres.map((x) => x.textContent)).toEqual([
      t('pdf.crop.box.corte'),
      t('pdf.crop.box.sangrado'),
    ]);
    // Cada nombre en su esquina, que si dos cajas casi coinciden no se tapen.
    expect(
      nombres.map((x) =>
        ['top-0', 'right-0', 'bottom-0', 'left-0'].filter((c) => x.classList.contains(c)),
      ),
    ).toEqual([
      ['top-0', 'right-0'],
      ['bottom-0', 'left-0'],
    ]);
    const zoom = () => Number.parseFloat(hoja().style.width) / 600;
    const de = (x: Element) => {
      const { left, top, width, height } = x.parentElement!.style;
      return [left, top, width, height].map((v) => Math.round(Number.parseFloat(v) / zoom()));
    };
    await pulsar(t('pdf.zoom.in'));
    expect(zoom()).not.toBe(1);
    expect(nombres.map(de)).toEqual([
      [30, 40, 540, 720],
      [0, 100, 600, 700],
    ]);
    expect(JSON.parse(localStorage.getItem('sytue.docs.ana.pdfReglas')!).cajas).toBe(true);
    await pulsar(t('pdf.view.rotate'));
    expect(cajas()).toHaveLength(0);
    await pulsar(t('pdf.view.boxes'));
    expect(hoja().getAttribute('style')).not.toContain('rotate');
  });

  describe('la lupa', () => {
    const lupa = () => document.querySelector<HTMLElement>('[data-lupa]')!;
    /** El punto de la página que tiene en su centro, y cuánto lo amplía. */
    const mira = (): number[] => {
      const [dx, dy, veces] = [
        ...(lupa().firstElementChild as HTMLElement).style.transform.matchAll(/-?[\d.]+/g),
      ].map(Number) as [number, number, number];
      return [
        (lupa().clientWidth / 2 - dx) / veces,
        (lupa().clientHeight / 2 - dy) / veces,
        veces,
      ].map((x) => Math.round(x * 100) / 100);
    };
    const donde = () => [lupa().style.left, lupa().style.top];
    const visor = () => document.querySelector<HTMLElement>('[role="region"][data-herramienta]')!;
    const puntero = async (x: number, y: number, pointerType = 'mouse') => {
      hoja().dispatchEvent(
        new PointerEvent('pointermove', { clientX: x, clientY: y, pointerType, bubbles: true }),
      );
      await tick(20);
    };
    const pulsarTecla = async (key: string, shiftKey = false) => {
      const e = new KeyboardEvent('keydown', { key, shiftKey, bubbles: true, cancelable: true });
      lupa().dispatchEvent(e);
      await tick(20);
    };
    const conLupa = async () => {
      await abrir();
      await pulsar(t('ribbon.tab.view'));
      await pulsar(t('pdf.loupe'));
      await hasta(() => lupa()?.querySelector('svg'), 'la lupa');
    };

    test('se pone desde la cinta, en medio de lo que se ve, y amplía lo que tiene debajo', async () => {
      await conLupa();
      expect(boton(t('pdf.loupe')).getAttribute('aria-pressed')).toBe('true');
      expect(document.activeElement).toBe(lupa());
      expect([donde(), mira()]).toEqual([
        ['450px', '350px'],
        [250, 250, 2],
      ]);
      expect(lupa().getAttribute('aria-label')).toBe(`${t('pdf.loupe')}, 2×`);
      expect(lupa().querySelector('svg')!.getAttribute('data-n')).toBe('1');
      expect(lupa().firstElementChild!.getAttribute('aria-hidden')).toBe('true');
      expect(document.getElementById(lupa().getAttribute('aria-describedby')!)!.textContent).toBe(
        t('pdf.loupe.help'),
      );
      await pulsar(t('pdf.loupe'));
      expect(hay('[data-lupa]')).toBe(false);
    });

    test('va con el ratón, y con el documento al desplazarlo', async () => {
      await conLupa();
      await puntero(230, 160);
      expect([donde(), mira()]).toEqual([
        ['230px', '160px'],
        [30, 60, 2],
      ]);
      await puntero(500, 500, 'touch'); // con el dedo se desplaza el documento
      expect(donde()).toEqual(['230px', '160px']);
      bajado = 200;
      visor().dispatchEvent(new Event('scroll'));
      await tick(20);
      expect([donde(), mira()]).toEqual([
        ['230px', '160px'],
        [30, 260, 2],
      ]);
      // Entre dos páginas, la que tenga más cerca.
      bajado = 750;
      visor().dispatchEvent(new Event('scroll'));
      await tick(20);
      expect(lupa().getAttribute('data-lupa')).toBe('1');
      bajado = 800;
      visor().dispatchEvent(new Event('scroll'));
      await tick(20);
      expect(lupa().getAttribute('data-lupa')).toBe('2');
      expect(lupa().querySelector('svg')!.getAttribute('data-n')).toBe('2');
      expect(mira()).toEqual([30, -40, 2]);
      // Y si están una al lado de la otra, igual.
      const segunda = montado.querySelector('[data-pagina="2"] > div')!;
      segunda.getBoundingClientRect = () => new DOMRect(820, 100, 600, 800);
      bajado = 0;
      await puntero(815, 300);
      expect([lupa().getAttribute('data-lupa'), mira()]).toEqual(['2', [-5, 200, 2]]);
    });

    test('con el teclado se mueve, cambia de aumento y se cierra', async () => {
      await conLupa();
      await pulsarTecla('ArrowRight');
      await pulsarTecla('ArrowUp');
      await pulsarTecla('ArrowUp');
      expect(donde()).toEqual(['460px', '330px']);
      await pulsarTecla('ArrowLeft', true);
      await pulsarTecla('ArrowDown', true);
      expect(donde()).toEqual(['410px', '380px']);
      // En el borde, lo que se mueve es el documento.
      const corrido: number[][] = [];
      visor().scrollBy = ((x: number, y: number) => void corrido.push([x, y])) as typeof scrollBy;
      await puntero(410, 695);
      await pulsarTecla('ArrowDown');
      expect([donde(), corrido.at(-1)]).toEqual([
        ['410px', '700px'],
        [0, 5],
      ]);
      for (const [tecla, quiero] of [
        ['+', 3],
        ['+', 4],
        ['+', 6],
        ['+', 8],
        ['+', 8],
        ['-', 6],
      ] as const) {
        await pulsarTecla(tecla);
        expect(mira()[2]).toBe(quiero);
      }
      expect(localStorage.getItem('sytue.docs.ana.pdfLupa')).toBe('6');
      await pulsarTecla('Escape');
      expect(hay('[data-lupa]')).toBe(false);
      expect(document.activeElement).toBe(visor());
    });

    test('el aumento se elige en la cinta y se recuerda', async () => {
      localStorage.setItem('sytue.docs.ana.pdfLupa', '4');
      await conLupa();
      expect(mira()).toEqual([250, 250, 4]);
      const cuanto = () =>
        document.querySelector<HTMLSelectElement>(`select[aria-label="${t('pdf.loupe.zoom')}"]`);
      expect(cuanto()!.value).toBe('4');
      await escribir(cuanto()!, '8');
      expect(mira()).toEqual([250, 250, 8]);
      await puntero(230, 160);
      expect(mira()).toEqual([30, 60, 8]);
      await pulsar(t('pdf.loupe'));
      expect(cuanto()).toBeNull();
    });

    test('con el dedo se lleva arrastrándola', async () => {
      await conLupa();
      await arrastrar(lupa(), [450, 350], [470, 320]);
      await soltar(lupa(), 470, 320);
      expect([donde(), mira()]).toEqual([
        ['470px', '320px'],
        [270, 220, 2],
      ]);
    });

    test('girada y de noche, como se ve', async () => {
      localStorage.setItem('sytue.docs.ana.pdfModo', '"noche"');
      await conLupa();
      await pulsar(t('pdf.view.rotate'));
      const suya = lupa().firstElementChild!.firstElementChild as HTMLElement;
      expect(suya.style.transform).toBe('rotate(90deg)');
      expect((suya.firstElementChild as HTMLElement).style.filter).toContain('invert');
    });

    test('una página que viene pintada se pide con el detalle que pide su aumento', async () => {
      pintadas = true;
      await conLupa();
      const escalas = () =>
        pedidos.filter((x) => x.cuerpo.op === 'render').map((x) => x.cuerpo.escala);
      await tick(300);
      const antes = escalas().length;
      await escribir(
        document.querySelector<HTMLSelectElement>(`select[aria-label="${t('pdf.loupe.zoom')}"]`)!,
        '4',
      );
      await hasta(() => escalas().length > antes, 'la nítida');
      expect(escalas().at(-1)).toBe(2);
      // Y otra vez al cambiar lo que se dibuja.
      await pulsar(t('comments.hide'));
      const nitida = () =>
        pedidos.some(
          (x) => x.cuerpo.anotaciones === 'comentarios-ocultos' && x.cuerpo.escala === 2,
        );
      await hasta(nitida, 'la nítida, sin comentarios');
    });
  });
});

describe('los textos de la página', () => {
  const campo = () => document.querySelector<HTMLElement>('[role="textbox"][contenteditable]');
  const enElBloque = async (key: string) => {
    document
      .querySelector('[data-bloque="7"]')!
      .dispatchEvent(new KeyboardEvent('keydown', { key, bubbles: true, cancelable: true }));
    await tick(20);
  };
  const teclear = async (escrito: string) => {
    campo()!.textContent = escrito;
    campo()!.dispatchEvent(new Event('input', { bubbles: true }));
    await tick(20);
  };
  const aplicados = () =>
    pedidos.filter((x) => x.url.includes('pdf-aplicar')).map((x) => x.cuerpo) as {
      op: string;
      datos: Record<string, unknown>;
    }[];
  const conLaHerramienta = async () => {
    await abrir();
    await pulsar(t('pdf.menu.organize'));
    await pulsar(t('pdf.tool.block'));
    await hasta(() => hay('[data-bloque="7"]'), 'el texto');
  };
  const escribiendo = async (escrito: string) => {
    await conLaHerramienta();
    await enElBloque('Enter');
    await enElBloque('Enter');
    expect(campo()?.textContent).toBe('Hola');
    await teclear(escrito);
  };
  const enLaHoja = async (...puntos: [number, number][]) => {
    const capa = document.querySelector('[data-pagina="1"] svg.cursor-text')!;
    puntos.forEach(([clientX, clientY], i) => {
      const e = { clientX, clientY, pointerId: 1, isPrimary: true, bubbles: true };
      capa.dispatchEvent(new PointerEvent(i === 0 ? 'pointerdown' : 'pointermove', e));
    });
    await tick(20);
    const [clientX, clientY] = puntos.at(-1)!;
    capa.dispatchEvent(new PointerEvent('pointerup', { clientX, clientY, pointerId: 1 }));
    await tick(20);
  };

  test('en una página sin texto se dice, y en las que tienen no', async () => {
    await conLaHerramienta();
    expect(texto()).not.toContain(t('pdf.edit.noText'));
    await tecla('PageDown');
    await hasta(() => texto().includes(t('pdf.edit.noText')), 'que no hay texto');
  });

  test('Escape cierra lo escrito, luego suelta el elegido y luego la herramienta', async () => {
    await escribiendo('Adiós');
    await tecla('Escape');
    expect([campo() === null, hay('[data-texto-elegido]')]).toEqual([true, true]);
    await tecla('Escape');
    expect([hay('[data-texto-elegido]'), hay('[data-bloque]')]).toEqual([false, true]);
    await tecla('Escape');
    expect([hay('[data-bloque]'), aplicados().length]).toEqual([false, 0]);
  });

  test('al ponerse a escribir se apaga «Elegir varios»', async () => {
    await conLaHerramienta();
    await enElBloque('Enter');
    await pulsar(t('pdf.select.many'));
    await pulsar(t('pdf.comment.edit'));
    expect(campo()?.textContent).toBe('Hola');
    await tecla('Escape');
    expect(boton(t('pdf.select.many')).getAttribute('aria-pressed')).toBe('false');
  });

  test('Ctrl+S guarda lo escrito en el mismo documento, y sigue elegido', async () => {
    await escribiendo('Adiós');
    await tecla('s', { ctrlKey: true });
    await hasta(() => !campo() && hay('[data-texto-elegido]'), 'el guardado');
    expect(aplicados()).toMatchObject([
      { op: 'editar-bloque', datos: { pagina: 0, ids: ['7'], texto: 'Adiós' } },
    ]);
    expect(texto()).toContain(t('pdf.saved.annotated'));
  });

  test('si tras guardar no se puede volver a leer el documento, se puede seguir', async () => {
    sinReleer = true;
    await escribiendo('Adiós');
    await tecla('s', { ctrlKey: true });
    await hasta(() => !campo() && hay('[data-texto-elegido]'), 'el guardado');
    expect(texto()).toContain(t('pdf.error.open'));
  });

  test('desde el panel Editar, que no avisa de lo que ya no pasa', async () => {
    await abrir();
    await pulsar(t('pdf.panel.edit'));
    await hasta(() => texto().includes(`${t('pdf.edit.images')}: 2`), 'el panel');
    expect(hay('[class*="bg-warning-bg"]')).toBe(false);
    await pulsar(t('pdf.tool.block'));
    await hasta(() => hay('[data-bloque="7"]'), 'el texto');
  });

  test('el panel Editar no llama imagen a una página que no lleva ninguna', async () => {
    analisis = { num_imagenes: 0, avisos: ['avisoSinTexto'] };
    await abrir();
    await pulsar(t('pdf.panel.edit'));
    await hasta(() => texto().includes(t('pdf.edit.noText')), 'el aviso');
    expect(texto()).not.toContain(t('pdf.edit.warn.noText'));
    analisis = { num_imagenes: 1, avisos: ['avisoSinTexto'] };
    await tecla('PageDown');
    await hasta(() => texto().includes(t('pdf.edit.warn.noText')), 'que es una imagen');
  });

  test('pulsar fuera de la hoja guarda lo escrito', async () => {
    await escribiendo('Adiós');
    hoja().dispatchEvent(new PointerEvent('pointerdown', { bubbles: true }));
    await hasta(() => !campo(), 'el guardado');
    expect(aplicados()).toHaveLength(1);
  });

  test('lo que se haga con el documento va después de lo escrito', async () => {
    await escribiendo('Adiós');
    await tecla('p', { ctrlKey: true });
    await hasta(() => impreso, 'la impresión');
    expect(aplicados()).toHaveLength(1);
  });

  test('abrir un diálogo guarda antes lo escrito', async () => {
    await escribiendo('Adiós');
    await pulsar(t('pdf.menu.stamp'));
    await hasta(() => hay('[role="dialog"]'), 'el diálogo');
    expect([aplicados().length, campo() === null]).toEqual([1, true]);
  });

  test('irse sin guardar avisa solo si hay algo escrito', async () => {
    const seAvisa = () => {
      const e = new Event('beforeunload', { cancelable: true });
      window.dispatchEvent(e);
      return e.defaultPrevented;
    };
    await escribiendo('Hola');
    expect(seAvisa()).toBe(false);
    await teclear('Adiós');
    expect(seAvisa()).toBe(true);
    await tecla('Escape');
    expect(seAvisa()).toBe(false);
  });

  test('pulsar fuera guarda lo escrito y suelta; el siguiente clic añade otro', async () => {
    await escribiendo('Adiós');
    await enLaHoja([200, 300]);
    await hasta(() => !campo(), 'el guardado');
    expect([aplicados().length, hay('[data-texto-elegido]')]).toEqual([1, false]);
    await hasta(() => !boton(t('pdf.block.new')).disabled, 'que se pueda seguir');
    await enLaHoja([200, 300]);
    expect(campo()?.getAttribute('aria-label')).toBe(t('pdf.block.new'));
    await teclear('Nuevo');
    await tecla('s', { ctrlKey: true });
    await hasta(() => aplicados().length === 2, 'el nuevo');
    const { op, datos } = aplicados()[1]!;
    expect([op, datos.texto]).toEqual(['poner-texto', 'Nuevo']);
    const [x0, , x1] = datos.rect as number[];
    expect(x1).toBe(x0!); // un clic no dice la anchura
  });

  test('arrastrar en un hueco le da la anchura, y el botón lo pone en el centro', async () => {
    // Sin medidas, el zoom que ajusta a lo ancho no sale.
    const ancho = { configurable: true, get: () => 900 };
    Object.defineProperty(HTMLElement.prototype, 'clientWidth', ancho);
    await conLaHerramienta();
    // Un clic que tiembla sigue siendo un clic.
    await enLaHoja([200, 300], [206, 302]);
    await teclear('Clic');
    await tecla('s', { ctrlKey: true });
    await hasta(() => aplicados().length === 1, 'el del clic');
    const [izq, , der] = aplicados()[0]!.datos.rect as number[];
    expect(der).toBe(izq!);
    await hasta(() => !boton(t('pdf.block.new')).disabled && !campo(), 'que se pueda seguir');
    pedidos = [];
    await enLaHoja([200, 300], [100, 340]);
    await teclear('Nuevo');
    await tecla('s', { ctrlKey: true });
    await hasta(() => aplicados().length === 1, 'el nuevo');
    const [x0, , x1] = aplicados()[0]!.datos.rect as number[];
    expect(x1! - x0!).toBeGreaterThan(50);
    await hasta(() => !boton(t('pdf.block.new')).disabled && !campo(), 'que se pueda seguir');
    await pulsar(t('pdf.block.new'));
    await teclear('Otro');
    await tecla('s', { ctrlKey: true });
    await hasta(() => aplicados().length === 2, 'el segundo');
    const [a, , b] = aplicados()[1]!.datos.rect as number[];
    expect([a, b]).toEqual([150, 450]);
  });
});

describe('las etiquetas de accesibilidad', () => {
  // Sin alto, la lista no enseña ninguna.
  const alto = Object.getOwnPropertyDescriptor(HTMLElement.prototype, 'clientHeight')!;
  beforeEach(() => {
    const deLaLista = { configurable: true, get: () => 600 };
    Object.defineProperty(HTMLElement.prototype, 'clientHeight', deLaLista);
  });
  afterEach(() => {
    Object.defineProperty(HTMLElement.prototype, 'clientHeight', alto);
  });

  const ops = () => pedidos.map((p) => String(p.cuerpo.op));
  const fila = (n: number) => document.querySelectorAll<HTMLElement>('[role=treeitem]')[n]!;
  const conElPanel = async () => {
    await abrir();
    await pulsar(t('accessibility.title'));
    await hasta(() => hay('[role=treeitem]'), 'el orden de lectura');
  };
  const describir = async (n: number, que: string) => {
    fila(n).click();
    await tick(20);
    await escribir(
      document.querySelector('#pdf-panel textarea') as unknown as HTMLInputElement,
      que,
    );
  };

  test('se leen al abrir su panel, no al abrir el documento', async () => {
    await abrir();
    expect(ops()).not.toContain('accesibilidad');
    await pulsar(t('accessibility.title'));
    await hasta(() => hay('[role=treeitem]'), 'el orden de lectura');
    expect(ops().filter((x) => x === 'accesibilidad')).toHaveLength(1);
    fila(0).click();
    await tick(20);
    expect(hay('[data-pagina="1"] [data-etiqueta-elegida]')).toBe(true);
    // Con otro panel puesto no estorban en la página.
    await pulsar(t('pdf.panel.outline'));
    expect(hay('[data-etiqueta-elegida]')).toBe(false);
  });

  test('cambiarlas no vuelve a dibujar las páginas', async () => {
    await conElPanel();
    fila(1).click();
    await tick(20);
    pedidos = [];
    await pulsar(t('common.moveUp'));
    await hasta(() => ops().filter((x) => x === 'accesibilidad').length === 1, 'lo movido');
    await tick(50);
    expect(ops()).toEqual(['etiquetas', 'contenido', 'accesibilidad']);
    expect(hay('[data-pagina="1"] svg[data-n]')).toBe(true);
    expect(texto()).toContain(t('pdf.access.saved'));
  });

  test('dos cambios seguidos van uno detrás de otro', async () => {
    await conElPanel();
    let soltar = () => {};
    sinGuardarse = new Promise((r) => (soltar = r));
    pedidos = [];
    await describir(1, 'Un mapa');
    await tecla('s', { ctrlKey: true });
    fila(2).click();
    await tick(20);
    await pulsar(t('common.moveUp'));
    expect(ops()).toEqual(['etiquetas']);
    sinGuardarse = null;
    soltar();
    await hasta(() => ops().includes('accesibilidad'), 'lo movido');
    expect(ops()).toEqual(['etiquetas', 'contenido', 'etiquetas', 'contenido', 'accesibilidad']);
    expect(arbol.informe().elementos.map((e) => e.alt)).toEqual([undefined, undefined, 'Un mapa']);
  });

  test('salir de una descripción pulsando «Guardar» del formulario no manda dos cambios a la vez', async () => {
    doc = conCampos('nif');
    await conElPanel();
    await hasta(() => hay('[data-orden="1"]'), 'el campo');
    await escribir(document.querySelector<HTMLInputElement>('[data-orden="1"]')!, '12345678Z');
    await describir(1, 'Un mapa');
    let soltar = () => {};
    sinGuardarse = new Promise((r) => (soltar = r));
    pedidos = [];
    document.querySelector('#pdf-panel textarea')!.dispatchEvent(new FocusEvent('blur'));
    boton(t('pdf.fields.save')).click();
    await tick(50);
    const aplicados = () => pedidos.filter((p) => p.url.includes('pdf-aplicar'));
    expect(aplicados()).toHaveLength(1);
    sinGuardarse = null;
    soltar();
    await hasta(() => arbol.informe().elementos[1]!.alt === 'Un mapa', 'la descripción');
  });

  test('lo escrito se guarda antes de lo que se haga con el documento, o se avisa al irse', async () => {
    const seAvisa = () => {
      const e = new Event('beforeunload', { cancelable: true });
      window.dispatchEvent(e);
      return e.defaultPrevented;
    };
    await conElPanel();
    expect(seAvisa()).toBe(false);
    await describir(1, 'Un mapa');
    await hasta(seAvisa, 'el aviso al irse');
    pedidos = [];
    await pulsar(t('pdf.menu.organize'));
    await pulsar(t('pdf.menu.stamp'));
    await hasta(() => hay('[role="dialog"]'), 'el diálogo');
    expect(ops().slice(0, 2)).toEqual(['etiquetas', 'contenido']);
    expect(seAvisa()).toBe(false);
  });

  test('un documento que no se deja modificar no las deja cambiar', async () => {
    const { permisos } = doc;
    doc = contenido({
      permisos: { ...permisos, Modificar: false, SoloConClaveDeDueno: true },
    });
    await conElPanel();
    fila(1).click();
    await tick(20);
    expect(document.querySelector<HTMLTextAreaElement>('#pdf-panel textarea')!.readOnly).toBe(true);
  });
});

/* --- El índice, la vista inicial y lo que ocupa -------------------------------- */

const pestana = (rotulo: string) =>
  [...document.querySelectorAll('[role="tab"][aria-selected="true"]')].some((x) =>
    (x.getAttribute('aria-label') ?? x.textContent ?? '').startsWith(rotulo),
  );
const abrirIndice = async (): Promise<void> => {
  [...document.querySelectorAll<HTMLElement>('[role="tab"]')]
    .find((x) =>
      (x.getAttribute('aria-label') ?? x.textContent)?.startsWith(t('pdf.panel.outline')),
    )!
    .click();
  await tick(20);
};
const titulos = (): string[] =>
  [
    ...document.querySelectorAll<HTMLInputElement>(
      `input[aria-label="${t('pdf.outline.titlePlaceholder')}"]`,
    ),
  ].map((x) => x.value);
const aplicado = () => pedidos.filter((p) => p.url.includes('pdf-aplicar')).map((p) => p.cuerpo);

test('los títulos se proponen en el editor del índice: nada se guarda hasta pedirlo', async () => {
  await abrir();
  await abrirIndice();
  // Sin títulos se dice, y no se abre nada.
  propuesta = { ...propuesta, leidas: 4 };
  await pulsar(t('pdf.outline.fromTitles'));
  expect(titulos()).toEqual([]);
  expect(texto()).toContain(t('pdf.outline.noTitles'));
  expect(texto()).toContain(t('pdf.outline.partial', { n: '4' }));

  propuesta = {
    marcadores: [
      { titulo: 'Uno', pagina: 1, nivel: 0, altura: 80 },
      { titulo: 'Uno.a', pagina: 2, nivel: 1, altura: 40 },
    ],
    de_etiquetas: true,
    leidas: 9,
    recortado: true,
  };
  await pulsar(t('pdf.outline.fromTitles'));
  expect(titulos()).toEqual(['Uno', 'Uno.a']);
  expect(document.activeElement?.textContent).toBe(
    t('pdf.outline.proposed') + t('pdf.outline.trimmed'),
  );
  expect(aplicado()).toEqual([]);
  // Con otra página, la altura ya no vale.
  const paginas = document.querySelectorAll<HTMLInputElement>(
    `input[aria-label^="${t('pdf.outline.pageLabel')}"]`,
  );
  await escribir(paginas[1]!, '5');
  await pulsar(t('pdf.outline.save'));
  expect(aplicado()).toMatchObject([
    {
      op: 'indice',
      datos: [
        { titulo: 'Uno', pagina: 1, nivel: 0, altura: 80 },
        { titulo: 'Uno.a', pagina: 4, nivel: 1 },
      ],
    },
  ]);
  expect((aplicado()[0]!.datos as object[])[1]).not.toHaveProperty('altura');
});

test('con índice puesto se pregunta si se sustituye o van detrás', async () => {
  const viejo = { titulo: 'Viejo', pagina: 0, nivel: 0, nombrado: 'QQ==' };
  doc = contenido({ indice: [viejo] });
  propuesta = { ...propuesta, marcadores: [{ titulo: 'Nuevo', pagina: 1, nivel: 0 }] };
  await abrir();
  await abrirIndice();
  const pedido = () => pedidos.some((p) => p.cuerpo.op === 'proponer-indice');
  await pulsar(t('pdf.outline.fromTitles'));
  expect(texto()).toContain(t('pdf.outline.already'));
  expect(document.activeElement).toBe(boton(t('pdf.outline.replace')));
  await pulsar(t('pdf.outline.cancel'));
  expect(texto()).not.toContain(t('pdf.outline.already'));
  expect(document.activeElement).toBe(boton(t('pdf.outline.fromTitles')));
  expect(pedido()).toBe(false);
  const suyos = propuesta.marcadores;
  propuesta.marcadores = [];
  await pulsar(t('pdf.outline.fromTitles'));
  await pulsar(t('pdf.outline.replace'));
  expect(texto()).toContain(t('pdf.outline.noTitles'));
  expect(texto()).not.toContain(t('pdf.outline.already'));
  propuesta.marcadores = suyos;

  await pulsar(t('pdf.outline.fromTitles'));
  await pulsar(t('pdf.outline.append'));
  expect(titulos()).toEqual(['Viejo', 'Nuevo']);
  expect(texto()).toContain(t('pdf.outline.proposed'));
  await pulsar(t('pdf.outline.cancel'));
  await pulsar(t('pdf.outline.fromTitles'));
  await pulsar(t('pdf.outline.replace'));
  expect(titulos()).toEqual(['Nuevo']);
  // A mano no hay nada que contar.
  await pulsar(t('pdf.outline.cancel'));
  await pulsar(t('pdf.outline.edit'));
  expect(titulos()).toEqual(['Viejo']);
  expect(texto()).not.toContain(t('pdf.outline.proposed'));
  // El que va por un nombre lo sigue diciendo.
  await pulsar(t('pdf.outline.save'));
  expect(aplicado()).toMatchObject([{ op: 'indice', datos: [viejo] }]);
});

test('los destinos con nombre, si hay alguno o al editar el índice; el nuevo, donde se está', async () => {
  const seccion = () =>
    [...document.querySelectorAll('details')].find((d) =>
      d.textContent!.startsWith(t('pdf.dest.title')),
    );
  doc = contenido({ apertura: { pagina: 0, zoom: '150' } });
  await abrir();
  await abrirIndice();
  expect(seccion()).toBeUndefined();
  await pulsar(t('pdf.outline.create'));
  const suya = seccion()!;
  suya.open = true;
  suya.dispatchEvent(new Event('toggle'));
  const cont = document.querySelector<HTMLElement>('[role="region"][data-herramienta]')!;
  Object.defineProperty(cont, 'scrollTop', { value: 88, configurable: true });
  const poner = t('pdf.dest.add', { n: '1' });
  await hasta(() => !boton(poner).disabled, 'la lista');
  await pulsar(poner);
  await hasta(() => hay('#sytue-prompt'), 'el diálogo');
  await escribir(document.querySelector<HTMLInputElement>('#sytue-prompt')!, 'Aquí');
  doc = contenido({ destinos: 1 });
  destinos = [{ id: 'QQ==', nombre: 'Aquí', pagina: 0 }];
  await guardarPregunta();
  await hasta(() => aplicado().length === 1, 'el pedido');
  // Lo que `irAPagina` baja para llegar a 50 con la hoja al doble.
  expect(aplicado()).toMatchObject([
    { op: 'cambiar-destino', datos: { nombre: 'Aquí', sitio: { pagina: 0, altura: 50 } } },
  ]);
  // Al dejar de editar el índice sigue ahí, y desplegada.
  await hasta(() => suya.textContent!.includes('Aquí'), 'el nuevo');
  await pulsar(t('pdf.outline.cancel'));
  expect(seccion() === suya && suya.open).toBe(true);
});

test('la página de índice se pide donde se diga, y un marcador lleva a su altura', async () => {
  await abrir();
  await abrirIndice();
  expect(texto()).not.toContain(t('pdf.outline.page'));
  render(null, montado);

  doc = contenido({
    indice: [{ titulo: 'Uno', pagina: 0, nivel: 0, altura: 50 }],
    apertura: { pagina: 0, zoom: '150' },
  });
  await abrir();
  await abrirIndice();
  const cont = document.querySelector<HTMLElement>('[role="region"][data-herramienta]')!;
  const tops: number[] = [];
  cont.scrollTo = ((o: ScrollToOptions) => void tops.push(o.top!)) as typeof cont.scrollTo;
  const ir = [...document.querySelectorAll('button')].find((b) => b.textContent?.includes('Uno'))!;
  ir.click();
  await pulsar(t('ribbon.tab.view'));
  await pulsar(t('pdf.view.rotate'));
  ir.click();
  // Con la hoja girada, la altura no dice nada: arriba.
  expect(tops.map(Math.round)).toEqual([88, -12]);

  const tras = document.querySelector<HTMLInputElement>('details input[type="number"]')!;
  expect(tras.value).toBe('0');
  await escribir(tras, '2');
  tras.form!.requestSubmit();
  await hasta(() => aplicado().length === 1, 'el pedido');
  expect(aplicado()).toMatchObject([
    {
      op: 'paginas',
      campos: { op: 'indice', tras: '2', titulo: t('pdf.panel.outline') },
      sufijo: t('pdf.suffix.outline'),
    },
  ]);
});

const APERTURA = { pagina: 4, zoom: '150', disposicion: 'dos-portada', panel: 'marcadores' };

test('se abre como pide el documento, y su título va en la pestaña', async () => {
  document.title = 'a.pdf';
  doc = contenido({
    apertura: { ...APERTURA, titulo: true },
    huella: { Titulo: 'Acta de la junta' } as Contenido['huella'],
  });
  await abrir();
  expect(pestana(t('pdf.panel.outline'))).toBe(true);
  expect(document.title).toBe(`Acta de la junta — ${t('pdf.title')}`);
  await pulsar(t('ribbon.tab.view'));
  await hasta(() => paginaActual() === '5', 'la página 5');
  expect(texto()).toContain('150%');
  expect(boton(t('pdf.view.twoUp')).getAttribute('aria-pressed')).toBe('true');
  // Volver a leerlo tras un cambio no lo devuelve ahí.
  await pulsar(t('pdf.view.twoUp'));
  const lecturas = () => pedidos.filter((p) => p.cuerpo.op === 'contenido').length;
  expect(lecturas()).toBe(1);
  await pulsar(t('pdf.outline.create'));
  await pulsar(t('pdf.outline.addHere', { n: '5' }));
  await escribir(
    document.querySelector<HTMLInputElement>(
      `input[aria-label="${t('pdf.outline.titlePlaceholder')}"]`,
    )!,
    'Uno',
  );
  await pulsar(t('pdf.outline.save'));
  await hasta(() => lecturas() === 2, 'que se relea');
  await tick(20);
  expect(boton(t('pdf.view.twoUp')).getAttribute('aria-pressed')).toBe('false');
  render(null, montado);
  await hasta(() => document.title === 'a.pdf', 'el título de antes');
});

test('lo que se dejó a medias gana: del documento, solo la disposición y el panel', async () => {
  document.title = 'a.pdf';
  localStorage.setItem(
    'sytue.docs.ana.pdfSitios',
    JSON.stringify([{ documento: '/a.pdf', pagina: 6, ajuste: 'libre', zoom: 2 }]),
  );
  const huella = { Titulo: 'Acta de la junta' } as Contenido['huella'];
  doc = contenido({ apertura: APERTURA, huella });
  await abrir();
  await pulsar(t('ribbon.tab.view'));
  await hasta(() => paginaActual() === '6', 'la página 6');
  expect(document.title).toBe('a.pdf'); // el título, solo si lo pide
  expect(texto()).toContain('150%');
  expect(pestana(t('pdf.panel.outline'))).toBe(true);
  expect(boton(t('pdf.view.twoUp')).getAttribute('aria-pressed')).toBe('true');
});

test('cómo se abre se cambia en las propiedades, y lo que no es ir a una página se avisa', async () => {
  doc = contenido({ apertura: { pagina: 2, zoom: '130', otra_accion: true } });
  await abrir();
  await pulsar(t('pdf.menu.sign'));
  await pulsar(t('pdf.menu.protect'));
  const de = (rotulo: string) =>
    [...document.querySelectorAll('label')]
      .find((l) => l.textContent?.startsWith(rotulo))!
      .querySelector<HTMLInputElement | HTMLSelectElement>('input, select')!;
  expect(texto()).toContain(t('pdf.initial.other'));
  expect(de(t('pdf.outline.pageLabel')).value).toBe('3');
  // Su zoom no es de los de la lista, y no se pierde.
  expect(de(t('pdf.ribbon.group.zoom')).value).toBe('130');
  await escribir(de(t('pdf.outline.pageLabel')), '7');
  await escribir(de(t('pdf.initial.layout')), 'dos-portada');
  await escribir(de(t('pdf.initial.panel')), 'completa');
  await pulsar(t('pdf.initial.save'));
  await hasta(() => aplicado().length === 1, 'el pedido');
  expect(aplicado()).toMatchObject([
    {
      op: 'apertura',
      datos: { pagina: 6, zoom: '130', disposicion: 'dos-portada', panel: 'completa' },
    },
  ]);
  await hasta(() => texto().includes(t('pdf.initial.saved')), 'el aviso');
});

test('al comprimir se dice cuánto se gana, y antes en qué se va el espacio', async () => {
  ahorro = 37;
  document.documentElement.lang = 'es';
  await abrir();
  const comprimir = async (web = false) => {
    await pulsar(t('pdf.menu.organize'));
    await pulsar(t('pdf.menu.tools'));
    await hasta(() => texto().includes(t('pdf.space.title')), 'el espacio');
    const filas = [...document.querySelectorAll('[role="dialog"] tr')].map((f) =>
      [...f.children].map((c) => c.textContent?.replace(/\s/g, ' ')),
    );
    expect(filas[0]).toEqual([t('pdf.space.images'), '3,0 KB', '75 %']);
    expect(filas).toHaveLength(5);
    if (web) {
      const casilla = [...document.querySelectorAll('label')].find((l) =>
        l.textContent?.includes(t('pdf.tools.compress.web')),
      );
      casilla!.querySelector('input')!.click();
      await tick(20);
    }
    await pulsar(t('pdf.tools.compress.run'));
  };
  const mandado = () => pedidos.findLast((p) => p.cuerpo.op === 'comprimir')?.cuerpo.campos;
  await comprimir();
  await hasta(() => texto().includes('37'), 'el ahorro');
  expect(mandado()).toEqual({ nivel: 'equilibrada' });
  expect(texto().replace(/\s/g, ' ')).toContain('Ocupa 2,0 KB, un 37 % menos');
  ahorro = 0;
  await comprimir(true);
  await hasta(() => texto().includes(t('pdf.saved.notSmaller')), 'que no ha bajado');
  expect(mandado()).toEqual({ nivel: 'equilibrada', web: '1' });
});

test('comprobar para imprenta abre su pestaña, y lo que señala se ve en la página', async () => {
  await abrir();
  const pestana = () =>
    [...document.querySelectorAll('[role="tab"]')].some((x) => x.textContent === t('pdf.press'));
  expect(pestana()).toBe(false);
  await pulsar(t('pdf.menu.organize'));
  await pulsar(t('pdf.menu.tools'));
  await pulsar(t('pdf.press.open'));
  expect([pestana(), hay('[role="dialog"]')]).toEqual([true, false]);
  await hasta(() => hay('li details li button'), 'lo encontrado');
  const cont = document.querySelector<HTMLElement>('[role="region"][data-herramienta]')!;
  const tops: number[] = [];
  cont.scrollTo = ((o: ScrollToOptions) => void tops.push(o.top!)) as typeof cont.scrollTo;
  const segunda = document.querySelector('[data-pagina="2"]')!.firstElementChild!;
  segunda.getBoundingClientRect = () => new DOMRect(24, 900, 600, 800);
  await pulsar('Página 2 · 96 ppp');
  const marco = () => document.querySelector('[data-pagina="2"] [data-senalado]');
  // Lo de la 2 empieza a 710 de su borde, y se deja algo de aire.
  expect(tops).toEqual([900 + 710 - 24]);
  expect(document.querySelectorAll('[data-senalado]')).toHaveLength(1);
  // Dos puntos por fuera de lo señalado, y con la y hacia abajo.
  const { alto } = doc.paginas[1]!;
  expect(['x', 'y', 'width', 'height'].map((k) => Number(marco()?.getAttribute(k)))).toEqual([
    8,
    alto - 92,
    104,
    74,
  ]);
  // Al dejar el panel deja de señalarse, y la pestaña sigue ahí.
  await pulsar(t('pdf.panel.outline'));
  expect([!!marco(), pestana()]).toEqual([false, true]);
});

test('las acciones se abren desde Herramientas y desde el aviso de Proteger, y se quitan ahí', async () => {
  doc.huella.ConJS = true;
  await abrir();
  const pestana = () =>
    [...document.querySelectorAll('[role="tab"]')].find(
      (x) => x.textContent === t('pdf.actions.doc.title'),
    );
  expect(pestana()).toBeUndefined();
  await pulsar(t('pdf.menu.organize'));
  await pulsar(t('pdf.menu.tools'));
  await pulsar(t('pdf.actions.doc.open'));
  expect([!!pestana(), hay('[role="dialog"]')]).toEqual([true, false]);
  await hasta(() => hay('li pre'), 'el código');
  await pulsar(
    `${t('pdf.view.reflow.onPage')}: JavaScript · Campo · total · Página 2 · ${t('pdf.actions.doc.when.validate')}`,
  );
  expect(document.querySelectorAll('[data-pagina="2"] [data-senalado]')).toHaveLength(1);
  await pulsar(t('pdf.panel.outline'));
  expect([hay('[data-senalado]'), hay('li pre')]).toEqual([false, false]);
  await pulsar(t('pdf.menu.sign'));
  await pulsar(t('pdf.menu.protect'));
  await pulsar(t('pdf.actions.doc.open'));
  expect([hay('[role="dialog"]'), pestana()!.getAttribute('aria-selected')]).toEqual([
    false,
    'true',
  ]);
  await hasta(() => hay('li pre'), 'el código otra vez');
  const leidas = () => pedidos.filter((p) => p.cuerpo.op === 'acciones').length;
  const antes = leidas();
  await pulsar(t('pdf.actions.doc.removeJs'));
  await hasta(() => leidas() > antes, 'la lista de después');
  expect(pedidos.findLast((p) => p.cuerpo.op === 'quitar-acciones')?.cuerpo).toMatchObject({
    datos: { tipos: ['JavaScript'] },
  });
});

describe('los escaneos', () => {
  const mandados = (op: string) => pedidos.filter((p) => p.cuerpo.op === op);
  const dudosa = () => document.querySelector<HTMLInputElement>('form input[maxlength="200"]');

  test('tras reconocer el texto se ofrece repasar la copia, si hay algo dudoso', async () => {
    dudosas = [
      {
        pagina: 0,
        palabras: [
          { n: 1, texto: 'Zaragqza' },
          { n: 4, texto: 'cl' },
        ],
      },
    ];
    await abrir();
    const reconocer = async () => {
      await pulsar(t('pdf.menu.organize'));
      await pulsar(t('pdf.menu.tools'));
      await hasta(() => texto().includes(t('pdf.tools.ocr.run')), 'el OCR');
      await pulsar(t('pdf.tools.ocr.run'));
      await tick(20);
    };
    const enlace = () => document.querySelector('a[href*="repasar=1"]');
    await reconocer();
    await hasta(enlace, 'el enlace');
    expect(mandados('repasar')[0]!.cuerpo.path).toBe('/a (con texto).pdf');
    expect(enlace()!.textContent).toBe('Repasar el texto reconocido (2)');
    expect(enlace()!.getAttribute('href')).toContain(encodeURIComponent('/a (con texto).pdf'));
    dudosas = [];
    await reconocer();
    expect(mandados('repasar')).toHaveLength(2);
    expect(hay('a[href*="repasar=1"]')).toBe(false);
  });

  test('mejorarlos dice qué páginas ha cambiado', async () => {
    await abrir();
    await pulsar(t('pdf.menu.organize'));
    await pulsar(t('pdf.menu.tools'));
    await pulsar(t('pdf.tools.scans'));
    await hasta(() => texto().includes('Páginas enderezadas: 1-3'), 'el aviso');
    expect(texto()).not.toContain('Páginas limpias');
  });

  test('se repasa desde un panel que solo está si se pide, y corregir no redibuja lo demás', async () => {
    dudosas = [
      {
        pagina: 1,
        palabras: [
          { n: 1, texto: 'Zaragqza' },
          { n: 4, texto: 'cl' },
        ],
      },
    ];
    // El panel con el que pide abrirse el documento no quita este.
    doc = contenido({ apertura: { pagina: 0, panel: 'marcadores' } });
    await abrir({ repasar: true });
    await hasta(dudosa, 'la palabra');
    await escribir(dudosa()!, 'Zaragoza');
    const antes = mandados('render').length;
    await tecla('s', { ctrlKey: true });
    await hasta(() => mandados('corregir-texto').length === 1, 'lo corregido');
    expect(mandados('corregir-texto')[0]!.cuerpo.datos).toEqual([
      { pagina: 1, n: 1, era: 'Zaragqza', texto: 'Zaragoza' },
    ]);
    await tick(60);
    expect(
      mandados('render')
        .slice(antes)
        .map((p) => p.cuerpo.paginas),
    ).toEqual(['2-2']);
    expect(mandados('repasar')).toHaveLength(1);
    expect(dudosa()!.value).toBe('Zaragoza');
  });

  test('sin pedirlo no hay panel, y desde las herramientas se pide si hay algo reconocido', async () => {
    dudosas = [{ pagina: 1, palabras: [{ n: 1, texto: 'Zaragqza' }] }];
    await abrir();
    expect(texto()).not.toContain(t('pdf.ocr.review.tab'));
    const tira = document.querySelector<HTMLElement>('#pdf-panel [role=tablist]')!;
    Object.defineProperty(tira, 'scrollWidth', { value: 900 });
    tira.getBoundingClientRect = () => new DOMRect(-600, 0, 300, 40);
    await pulsar(t('pdf.menu.organize'));
    await pulsar(t('pdf.menu.tools'));
    await hasta(() => texto().includes(t('pdf.ocr.review')), 'el botón');
    await pulsar(t('pdf.ocr.review'));
    await hasta(dudosa, 'la palabra');
    expect(hay('[role="dialog"]')).toBe(false);
    // Su pestaña es la última y no cabe: se corre la tira hasta ella.
    expect(tira.querySelector('[aria-selected="true"]')!.textContent).toBe(t('pdf.ocr.review.tab'));
    expect(tira.scrollLeft).toBe(450);
  });

  test('un documento que no se deja modificar no se repasa', async () => {
    const { permisos } = doc;
    doc = contenido({ permisos: { ...permisos, Modificar: false, SoloConClaveDeDueno: true } });
    await abrir({ repasar: true });
    await tick(60);
    expect(mandados('repasar')).toHaveLength(0);
  });
});

test('las fuentes del documento se piden al desplegarlas, y dicen cuáles no van dentro', async () => {
  const lista = () =>
    [...document.querySelectorAll('[role="dialog"] details li')].map((f) =>
      [...f.querySelectorAll('span span, span:last-child')].map((x) => x.textContent),
    );
  const desplegar = async () => {
    if (montado) render(null, montado);
    document.body.innerHTML = '';
    pedidos = [];
    await abrir();
    await pulsar(t('pdf.menu.sign'));
    await pulsar(t('pdf.menu.protect'));
    const resumen = [...document.querySelectorAll('summary')].find(
      (x) => x.textContent === t('pdf.space.fonts'),
    );
    expect(pedidos.filter((p) => p.cuerpo.op === 'fuentes')).toHaveLength(0);
    resumen!.click();
    await tick(20);
  };
  fuentes = [
    { nombre: 'Arial', tipo: 'TrueType', dentro: true },
    { nombre: 'Garamond', tipo: 'Type 1', dentro: true, parte: true },
    { nombre: 'Verdana', tipo: 'TrueType', dentro: false, parecida: 'DejaVu Sans' },
    { nombre: '', tipo: 'CID', dentro: false },
  ];
  await desplegar();
  await hasta(() => lista().length === 4, 'las fuentes');
  expect(lista()).toEqual([
    ['Arial', 'TrueType', t('pdf.fonts.whole')],
    ['Garamond', 'Type 1', t('pdf.fonts.subset')],
    ['Verdana', 'TrueType', t('pdf.fonts.similar', { v: 'DejaVu Sans' })],
    [t('pdf.fonts.unnamed'), 'CID', t('pdf.fonts.missing')],
  ]);
  fuentes = [];
  await desplegar();
  await hasta(() => texto().includes(t('pdf.fonts.none')), 'que no hay');
  // Si no se han podido leer, volver a desplegarlas las pide otra vez.
  fuentes = null;
  await desplegar();
  await hasta(() => texto().includes(t('pdf.error.unreadable')), 'el fallo');
});

test('de una firma se ve qué ha cambiado desde entonces, y al cerrar sigue el documento', async () => {
  doc = contenido({ firmas: [{ nombre: 'Ana', cubre_todo: false }] as never });
  await abrir();
  const pestana = [...document.querySelectorAll<HTMLElement>('#pdf-panel [role=tab]')].find((x) =>
    x.textContent!.startsWith(t('pdf.panel.signatures')),
  )!;
  pestana.click();
  await tick(20);
  await pulsar(t('pdf.verify.run'));
  await pulsar(t('pdf.compare.sinceSigned'));
  const vista = () => document.querySelector(`[role="dialog"]`);
  await hasta(vista, 'la comparación');
  expect(vista()!.getAttribute('aria-label')).toBe(t('pdf.compare.sinceSigned'));
  expect(vista()!.textContent).toContain('una cláusula');
  expect(pedidos.find((p) => p.cuerpo.op === 'comparar')!.cuerpo).toMatchObject({
    path: '/a.pdf',
    firma: 1,
    modo: 'lado',
  });
  vista()!.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }));
  await hasta(() => !vista(), 'que se cierre');
  expect(hay('[data-pagina="1"] svg[data-n]')).toBe(true);
});

test('con el dedo, las franjas de campos y de texto dicen cómo tocar sin «Mayús» ni «doble clic»', async () => {
  const mirar = window.matchMedia;
  window.matchMedia = ((q: string) => ({
    matches: q === '(pointer: coarse)',
    media: q,
    addEventListener: () => undefined,
    removeEventListener: () => undefined,
  })) as unknown as typeof window.matchMedia;
  try {
    doc = contenido({
      campos: [
        {
          nombre: 'n',
          tipo: 'texto',
          pagina: 0,
          rect: [10, 10, 100, 30],
          sitios: [{ pagina: 0, rect: [10, 10, 100, 30], orden: 1 }],
        },
      ] as never,
    });
    await abrir();
    await pulsar(t('pdf.ribbon.tab.form'));
    await pulsar(t('pdf.tool.field'));
    expect(texto()).toContain(t('pdf.field.hint.touch'));
    expect(texto()).not.toContain(t('pdf.field.hint'));
    await pulsar(t('pdf.menu.organize'));
    await pulsar(t('pdf.tool.block'));
    expect(texto()).toContain(t('pdf.block.hint.touch'));
    expect(texto()).not.toContain(t('pdf.block.hint'));
  } finally {
    window.matchMedia = mirar;
  }
});
