/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El panel «Accesibilidad» y las cajas de la página: que se pueda hacer todo con el teclado, que
 * cada cosa vaya a su elemento y que un documento que no se deja cambiar se vea sin tocarse.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, beforeEach, describe, expect, test } from 'bun:test';
import { render } from 'preact';
import { useLayoutEffect } from 'preact/hooks';
import { act } from 'preact/test-utils';
import { DialogosDelEditor } from '@sytue/ui';
import { docsT } from '../i18n';
import {
  useAccesibilidad,
  type Accesibilidad,
  type CambiosDeEtiquetas,
  type InformeDeAccesibilidad,
} from './accesibilidad';
import type { Contenido, Pagina } from './api';
import { Arbol, nodo } from './etiquetasDePrueba';
import { EtiquetasEnPagina, IrALaEtiqueta, traerALaVista } from './EtiquetasEnPagina';
import type { FuentePdf } from './fuente';
import { PanelDeAccesibilidad } from './PanelDeAccesibilidad';

if (typeof document === 'undefined') GlobalRegistrator.register();

const t = docsT('es');
const hoja = (numero: number, mas: Partial<Pagina> = {}) =>
  ({ numero, ancho: 400, alto: 800, rotacion: 0, caja: [0, 0, 400, 800], ...mas }) as Pagina;

let acc: Accesibilidad;
let arbol: Arbol;
let leer: () => Promise<InformeDeAccesibilidad>;
let pedido: Record<string, unknown>[];
let idas: number[];
let reconocer: number;
let soloLectura: boolean;
let contenido: Contenido;
let paginas: Pagina[];
let conMano: boolean;
let dibujadas: boolean;
let ventana: { current: HTMLElement | null };
let host: HTMLDivElement;
const alto = Object.getOwnPropertyDescriptor(HTMLElement.prototype, 'clientHeight');

function Estudio() {
  const etiquetas = useAccesibilidad({
    activa: true,
    fuente: { accesibilidad: () => leer() } as unknown as FuentePdf,
    clave: '',
    contenido,
    aplicar: async (cuerpo) => {
      pedido.push(cuerpo);
      if (cuerpo.op === 'etiquetas') arbol.aplicar(cuerpo.datos as CambiosDeEtiquetas);
      else arbol.raices.push(nodo('H1', 'Etiquetado'));
      contenido = {} as Contenido;
      pintar();
      return contenido;
    },
    t,
  });
  useLayoutEffect(() => {
    acc = etiquetas;
  });
  return (
    <>
      <DialogosDelEditor />
      <PanelDeAccesibilidad
        acc={etiquetas}
        soloLectura={soloLectura}
        onReconocer={() => reconocer++}
        locale="es"
        onIrA={(n) => idas.push(n)}
        t={t}
      />
      <IrALaEtiqueta etiquetas={etiquetas} ventana={ventana} />
      {paginas.map((p) => (
        <div key={p.numero} data-hoja={p.numero}>
          <EtiquetasEnPagina
            pagina={p}
            etiquetas={etiquetas}
            dibujada={dibujadas}
            onElegir={conMano ? (id) => acc.elegir(id, false) : undefined}
            t={t}
          />
        </div>
      ))}
    </>
  );
}
const pintar = () => render(<Estudio />, host);
const quieto = () => act(async () => new Promise((r) => setTimeout(r, 20)));
const abrir = async () => {
  await act(pintar);
  await quieto();
};
const uno = <E extends HTMLElement = HTMLElement>(q: string): E => host.querySelector<E>(q)!;
const todos = (q: string) => [...host.querySelectorAll<HTMLElement>(q)];
const boton = (texto: string) =>
  todos('button').find((b) => (b.getAttribute('aria-label') ?? b.textContent)?.includes(texto));
const pulsar = async (e: HTMLElement | undefined) => {
  await act(() => e!.click());
  await quieto();
};
const tecla = async (e: HTMLElement, key: string, mas: KeyboardEventInit = {}) => {
  let seguir = true;
  await act(() => {
    seguir = e.dispatchEvent(
      new KeyboardEvent('keydown', { key, bubbles: true, cancelable: true, ...mas }),
    );
  });
  await quieto();
  return seguir;
};
const escribir = async (e: HTMLInputElement | HTMLTextAreaElement, valor: string) =>
  act(() => {
    e.value = valor;
    e.dispatchEvent(new Event('input', { bubbles: true }));
  });
const elegir = async (e: HTMLSelectElement, valor: string) =>
  act(() => {
    e.value = valor;
    e.dispatchEvent(new Event('change', { bubbles: true }));
  });
const salir = async (e: HTMLElement) => {
  await act(() => {
    e.dispatchEvent(new FocusEvent('blur'));
  });
  await quieto();
};
/** Lo que se ha mandado cambiar desde la última vez. */
const mandado = () => pedido.splice(0).map((x) => x.datos ?? x.campos);
const lista = () => uno('[role=tree]');
/** El que dice el lector de pantalla que está puesto. */
const puesto = () => {
  const e = document.getElementById(lista().getAttribute('aria-activedescendant') ?? '');
  // Se comparan los `id`: al fallar, escribir el elemento entero no acaba nunca.
  expect(todos('[aria-selected=true]').map((x) => x.id)).toEqual(e ? [e.id] : []);
  return e?.textContent;
};

beforeEach(() => {
  Object.defineProperty(HTMLElement.prototype, 'clientHeight', {
    configurable: true,
    get: () => 600,
  });
  host = document.createElement('div');
  document.body.append(host);
  arbol = new Arbol([
    nodo('Document', [
      nodo('H1', 'Acta'),
      nodo('Sect', [nodo('P', 'uno'), nodo('Figure')]),
      nodo('Table', [nodo('TR', [nodo('TH', 'a'), nodo('TD', 'b')])]),
      nodo('Figure', '', { pagina: 1 }),
    ]),
  ]);
  leer = () => Promise.resolve(arbol.informe());
  pedido = [];
  idas = [];
  reconocer = 0;
  soloLectura = false;
  contenido = {} as Contenido;
  paginas = [];
  conMano = true;
  dibujadas = true;
  ventana = { current: null };
});
afterEach(() => {
  render(null, host);
  host.remove();
  if (alto) Object.defineProperty(HTMLElement.prototype, 'clientHeight', alto);
  else Reflect.deleteProperty(HTMLElement.prototype, 'clientHeight');
});

describe('el panel', () => {
  test('mientras se lee lo dice, y si no se puede se repite', async () => {
    let fallar = (_: Error) => {};
    leer = () => new Promise((_, no) => (fallar = no));
    await abrir();
    expect(uno('[role=status]').textContent).toBe('Leyendo el documento…');
    await act(() => fallar(new Error('sin red')));
    await quieto();
    expect(uno('[role=alert]').textContent).not.toBe('');
    leer = () => Promise.resolve(arbol.informe());
    await pulsar(boton('Reintentar'));
    expect(uno('[role=alert]') === null).toBe(true);
    expect(lista() === null).toBe(false);
  });

  test('sin etiquetar se etiqueta, en el idioma que se diga', async () => {
    arbol = new Arbol([]);
    arbol.idioma = '';
    await abrir();
    expect(host.textContent).toContain(t('pdf.archive.noStructure'));
    expect(uno('[data-campo=titulo]') === null).toBe(true);
    expect(lista() === null).toBe(true);
    expect(host.textContent).not.toContain(t('accessibility.ok'));
    const idioma = uno<HTMLSelectElement>('[data-campo=idioma]');
    expect(idioma.value).toBe('es');
    await elegir(idioma, 'pt');
    await pulsar(boton(t('pdf.access.tag')));
    expect(mandado()).toEqual([{ idioma: 'pt' }]);
    expect(host.textContent).not.toContain(t('pdf.archive.noStructure'));
    expect(lista().textContent).toContain('Etiquetado');
  });

  test('volver a etiquetar se pregunta', async () => {
    await abrir();
    await pulsar(boton(t('pdf.access.retag')));
    const dialogo = () => document.querySelector('[role=alertdialog],[role=dialog]');
    expect(dialogo()!.textContent).toContain(t('pdf.access.retagAsk'));
    // Los suyos: cerrar, cancelar y seguir.
    const enDialogo = (n: number) => [...dialogo()!.querySelectorAll('button')].at(n);
    await pulsar(enDialogo(1));
    expect(mandado()).toEqual([]);
    await pulsar(boton(t('pdf.access.retag')));
    await pulsar(enDialogo(2));
    expect(mandado()).toEqual([{ idioma: 'es', rehacer: '1' }]);
  });

  test('el título y el idioma se guardan al salir, si han cambiado', async () => {
    await abrir();
    const titulo = uno<HTMLInputElement>('[data-campo=titulo]');
    expect(titulo.value).toBe('Acta');
    await salir(titulo);
    expect(mandado()).toEqual([]);
    await escribir(titulo, 'Acta de hoy');
    await tecla(titulo, 'Enter');
    expect(mandado()).toEqual([{ titulo: 'Acta de hoy' }]);
    await escribir(titulo, 'Acta de ayer');
    await salir(titulo);
    expect(mandado()).toEqual([{ titulo: 'Acta de ayer' }]);
    const idioma = uno<HTMLSelectElement>('[data-campo=idioma]');
    await elegir(idioma, 'fr');
    expect(mandado()).toEqual([]);
    await salir(idioma);
    expect(mandado()).toEqual([{ idioma: 'fr' }]);
    expect(idioma.value).toBe('fr');
  });

  test('lo que falta va junto, y de cada sitio se va a su elemento o a su página', async () => {
    const con = arbol.informe();
    con.titulo = '';
    con.problemas.push(
      { codigo: 'sinTitulo', pagina: -1 },
      { codigo: 'paginaSinTexto', pagina: 4 },
      { codigo: 'tituloSaltado', pagina: 0, elemento: '0.0', detalle: 'H3' },
      { codigo: 'sinEstructura', pagina: -1 },
      { codigo: 'algoNuevo', pagina: -1 },
    );
    leer = () => Promise.resolve(con);
    await abrir();
    const grupos = todos('[data-problema]').map((x) => x.dataset.problema);
    expect(grupos).toEqual([
      'sinTitulo',
      'paginaSinTexto',
      'imagenSinAlternativo',
      'tituloSaltado',
    ]);
    expect(host.textContent).not.toContain(t('accessibility.ok'));
    expect(host.textContent).toContain(t('pdf.access.byHand'));
    // Uno de todo el documento no tiene sitios que desplegar: lleva a su campo.
    expect(uno('[data-problema=sinTitulo] [aria-expanded]') === null).toBe(true);
    await pulsar(uno('[data-problema=sinTitulo] button'));
    expect((document.activeElement as HTMLElement).dataset.campo).toBe('titulo');

    const abre = (codigo: string) => pulsar(uno(`[data-problema=${codigo}] [aria-expanded]`));
    const sitios = (codigo: string) => todos(`[data-problema=${codigo}] li button`);
    await abre('imagenSinAlternativo');
    expect(sitios('imagenSinAlternativo').map((x) => x.textContent)).toEqual([
      'Página 1',
      'Página 2',
    ]);
    const { visita } = acc.estado();
    await pulsar(sitios('imagenSinAlternativo')[1]);
    expect(acc.estado().elegido!.id).toBe('0.3');
    expect(acc.estado().visita).toBe(visita + 1);
    expect(document.activeElement!.tagName).toBe('TEXTAREA');
    await abre('imagenSinAlternativo');
    expect(sitios('imagenSinAlternativo')).toHaveLength(0);

    await abre('tituloSaltado');
    expect(sitios('tituloSaltado')[0]!.textContent).toBe('Página 1 · ActaTítulo 3');
    await abre('paginaSinTexto');
    await pulsar(sitios('paginaSinTexto')[0]);
    expect(idas).toEqual([5]);
    await pulsar(boton(t('pdf.tools.ocr')));
    expect(reconocer).toBe(1);
  });

  test('con título, lo que falta es que se anuncie', async () => {
    const con = arbol.informe();
    con.problemas = [{ codigo: 'sinTitulo', pagina: -1 }];
    leer = () => Promise.resolve(con);
    await abrir();
    expect(uno('[data-problema=sinTitulo]')!.textContent).toContain(t('pdf.access.titleHidden'));
    await pulsar(uno('[data-problema=sinTitulo] button'));
    expect(mandado()).toEqual([{ titulo: 'Acta' }]);
  });

  test('sin nada que falte se dice, y no que esté bien del todo', async () => {
    leer = () => Promise.resolve({ ...arbol.informe(), problemas: [] });
    await abrir();
    expect(host.textContent).toContain(t('accessibility.ok'));
    expect(host.textContent).toContain(t('pdf.access.byHand'));
    expect(boton(t('pdf.access.next')) === undefined).toBe(true);
  });

  test('de los miles de sitios de un problema se enseñan los primeros, y se dice', async () => {
    const con = arbol.informe();
    con.problemas = Array.from({ length: 900 }, (_, pagina) => ({
      codigo: 'contenidoSinEtiquetar',
      pagina,
    }));
    leer = () => Promise.resolve({ ...con, recortado: true });
    await abrir();
    expect(uno('[data-problema] [aria-expanded]').textContent).toContain('900');
    await pulsar(uno('[data-problema] [aria-expanded]'));
    expect(todos('[data-problema] li button')).toHaveLength(200);
    expect(uno('[data-problema]').textContent).toContain(t('pdf.access.many', { count: 200 }));
    expect(uno('section[aria-label="Orden de lectura"]').textContent).toContain(
      t('pdf.access.many', { count: con.elementos.length }),
    );
  });
});

describe('el orden de lectura', () => {
  test('es un árbol: cada uno dice su nivel, cuántos son y cuál es', async () => {
    await abrir();
    const filas = todos('[role=treeitem]').map((x) =>
      ['level', 'posinset', 'setsize'].map((q) => x.getAttribute(`aria-${q}`)).join(' '),
    );
    expect(filas.slice(0, 5)).toEqual(['1 1 1', '2 1 4', '2 2 4', '3 1 2', '3 2 2']);
    expect(todos('[role=listitem]').filter((x) => lista().contains(x))).toHaveLength(0);
    expect(todos('[role=treeitem]')[2]!.textContent).toBe('Sectuno');
    expect(lista().getAttribute('aria-activedescendant')).toBeNull();
  });

  test('con el teclado se recorre entero', async () => {
    await abrir();
    const va = async (...teclas: string[]) => {
      for (const x of teclas) expect(`${x} ${await tecla(lista(), x)}`).toBe(`${x} false`);
      return puesto();
    };
    expect(await va('ArrowDown')).toBe('DocumentoActa uno a b');
    expect(await va('ArrowUp')).toBe('DocumentoActa uno a b');
    expect(await va('ArrowDown', 'ArrowDown')).toBe('Sectuno');
    expect(await va('ArrowRight')).toBe('Párrafouno');
    expect(await va('ArrowRight')).toBe('Párrafouno');
    expect(await va('ArrowDown', 'ArrowLeft')).toBe('Sectuno');
    expect(await va('End')).toBe('Imagen');
    expect(await va('ArrowDown')).toBe('Imagen');
    expect(await va('PageUp')).toBe('DocumentoActa uno a b');
    expect(await va('PageDown')).toBe('Imagen');
    expect(await va('Home', 'ArrowLeft')).toBe('DocumentoActa uno a b');
    // Las que no son suyas siguen su camino.
    expect(await tecla(lista(), 'Tab')).toBe(true);
    expect(await tecla(lista(), 'End', { ctrlKey: true })).toBe(true);
    expect(puesto()).toBe('DocumentoActa uno a b');
  });

  test('Alt con las flechas mueve el elegido, y sigue siendo el elegido', async () => {
    await abrir();
    expect(await tecla(lista(), 'ArrowDown', { altKey: true })).toBe(false);
    expect(await tecla(lista(), 'ArrowLeft', { altKey: true })).toBe(true);
    expect(mandado()).toEqual([]);
    await pulsar(todos('[role=treeitem]').find((x) => x.textContent === 'Párrafouno'));
    await tecla(lista(), 'ArrowUp', { altKey: true });
    expect(mandado()).toEqual([{ elementos: [{ id: '0.1.0', junto: '0.1', donde: 'delante' }] }]);
    expect(puesto()).toBe('Párrafouno');
    expect(acc.estado().elegido!.id).toBe('0.1');
    await pulsar(boton(t('common.moveUp')));
    await pulsar(boton(t('common.moveDown')));
    expect(mandado()).toEqual([
      { elementos: [{ id: '0.1', junto: '0.0', donde: 'delante' }] },
      { elementos: [{ id: '0.0', junto: '0.1', donde: 'detras' }] },
    ]);
    expect(puesto()).toBe('Párrafouno');
  });
});

describe('el elegido', () => {
  const describir = () => uno<HTMLTextAreaElement>('textarea');

  test('una imagen se describe, y se guarda al salir, con Ctrl+Intro o al pasar a otra', async () => {
    await abrir();
    await pulsar(boton(t('pdf.access.next')));
    expect(document.activeElement === describir()).toBe(true);
    await escribir(describir(), 'Un mapa');
    // La lista ya lo dice.
    expect(puesto()).toBe('ImagenUn mapa');
    await tecla(describir(), 'Enter');
    expect(mandado()).toEqual([]);
    await tecla(describir(), 'Enter', { ctrlKey: true });
    expect(mandado()).toEqual([{ elementos: [{ id: '0.1.1', alt: 'Un mapa' }] }]);
    expect(uno('[data-problema=imagenSinAlternativo] [aria-expanded]').textContent).toMatch(/1$/);
    await escribir(describir(), 'Un mapa del río');
    await salir(describir());
    expect(mandado()).toEqual([{ elementos: [{ id: '0.1.1', alt: 'Un mapa del río' }] }]);
    await pulsar(boton(t('pdf.access.next')));
    expect(describir().value).toBe('');
    expect(acc.estado().elegido!.id).toBe('0.3');
    await escribir(describir(), 'Una torre');
    // No queda otra: no hay a cuál pasar.
    await salir(describir());
    expect(boton(t('pdf.access.next')) === undefined).toBe(true);
    expect(todos('[data-problema]')).toHaveLength(0);
  });

  test('su tipo y si es un adorno, solo donde vale', async () => {
    await abrir();
    const elige = (texto: string) =>
      pulsar(todos('[role=treeitem]').find((x) => x.textContent === texto));
    const tipo = () => todos('select').at(-1) as HTMLSelectElement;
    await elige('Tablaa b');
    expect(tipo().disabled).toBe(true);
    await elige('Celdab');
    expect([...tipo().options].map((x) => x.value)).toEqual(['TH', 'TD']);
    expect(boton(t('pdf.access.decorative')) === undefined).toBe(true);
    expect((boton(t('common.moveDown')) as HTMLButtonElement).disabled).toBe(true);
    expect((boton(t('common.moveUp')) as HTMLButtonElement).disabled).toBe(false);
    expect(describir() === null).toBe(true);
    await elegir(tipo(), 'TH');
    await quieto();
    expect(mandado()).toEqual([{ elementos: [{ id: '0.2.0.1', tipo: 'TH' }] }]);
    await elige('Párrafouno');
    await pulsar(boton(t('pdf.access.decorative')));
    expect(mandado()).toEqual([{ elementos: [{ id: '0.1.0', adorno: true }] }]);
    expect(puesto()).toBe('Imagen');
  });

  test('en un documento que no se deja cambiar se ve todo y no se toca nada', async () => {
    soloLectura = true;
    const con = arbol.informe();
    con.problemas.push(
      { codigo: 'sinTitulo', pagina: -1 },
      { codigo: 'sinIdioma', pagina: -1 },
      { codigo: 'paginaSinTexto', pagina: 4 },
    );
    leer = () => Promise.resolve(con);
    await abrir();
    await pulsar(todos('[role=treeitem]').at(-1));
    for (const clave of [
      'pdf.access.retag',
      'pdf.access.next',
      'pdf.access.decorative',
      'common.moveUp',
      'pdf.tools.ocr',
      'pdf.apply',
    ] as const)
      expect(`${clave} ${boton(t(clave)) === undefined}`).toBe(`${clave} true`);
    expect(uno('[data-problema=sinIdioma] button') === null).toBe(true);
    expect(describir().readOnly).toBe(true);
    expect(uno<HTMLInputElement>('[data-campo=titulo]').readOnly).toBe(true);
    expect(todos('select').every((x) => (x as HTMLSelectElement).disabled)).toBe(true);
    await tecla(lista(), 'ArrowUp', { altKey: true });
    expect(mandado()).toEqual([]);
    render(null, host);
    leer = () => Promise.resolve(new Arbol([]).informe());
    await abrir();
    expect(uno('[data-campo=idioma]') === null).toBe(true);
    expect(boton(t('pdf.access.tag')) === undefined).toBe(true);
  });
});

describe('en la página', () => {
  const cajas = (n: number) => todos(`[data-hoja="${n}"] [data-etiqueta]`);
  const sitio = ({ style: s }: HTMLElement) =>
    [s.left, s.top, s.width, s.height].map((x) => Number(parseFloat(x).toFixed(3)));

  test('la caja del elegido, donde está; las demás, si se piden, y se eligen pulsándolas', async () => {
    paginas = [hoja(1), hoja(2)];
    await abrir();
    expect(uno('[data-etiqueta],[data-etiqueta-elegida]') === null).toBe(true);
    await pulsar(todos('[role=treeitem]')[1]);
    const suya = todos('[data-etiqueta-elegida]');
    expect(suya.map((x) => x.closest<HTMLElement>('[data-hoja]')!.dataset.hoja)).toEqual(['1']);
    // [50 680 150 690] en una hoja de 400 × 800, con el cero arriba.
    expect(sitio(suya[0]!)).toEqual([12.5, 13.75, 25, 1.25]);

    await pulsar(uno('input[type=checkbox]'));
    expect(cajas(1).map((x) => x.getAttribute('aria-label'))).toEqual([
      '1. Título 1',
      '2. Párrafo',
      '3. Imagen',
      '4. Tabla',
    ]);
    expect(cajas(2).map((x) => x.textContent)).toEqual(['1']);
    const { visita } = acc.estado();
    await pulsar(cajas(1)[3]);
    expect(puesto()).toBe('Tablaa b');
    expect(acc.estado().visita).toBe(visita);
    await pulsar(uno('input[type=checkbox]'));
    expect(uno('[data-etiqueta]') === null).toBe(true);
    expect(uno('[data-etiqueta-elegida]') === null).toBe(false);
  });

  test('en una hoja girada, girada; sin dibujar o con otra herramienta no estorban', async () => {
    paginas = [hoja(1, { ancho: 800, alto: 400, rotacion: 90 })];
    await abrir();
    await pulsar(todos('[role=treeitem]')[1]);
    expect(sitio(uno('[data-etiqueta-elegida]'))).toEqual([85, 12.5, 1.25, 25]);
    acc.ponerCajas(true);
    conMano = false;
    await abrir();
    expect(cajas(1).every((x) => (x as HTMLButtonElement).disabled)).toBe(true);
    expect(cajas(1)[0]!.classList.contains('pointer-events-none')).toBe(true);
    dibujadas = false;
    await abrir();
    expect(cajas(1)).toHaveLength(0);
  });

  test('la página va al que se elige en el panel, y no se mueve si ya se ve', async () => {
    const caja = (x: number, y: number, w: number, h: number) => new DOMRect(x, y, w, h);
    const v = document.createElement('div');
    const pasos: unknown[] = [];
    v.scrollBy = ((x: ScrollToOptions) => pasos.push(x)) as typeof v.scrollBy;
    v.getBoundingClientRect = () => caja(100, 50, 600, 400);
    traerALaVista(v, caja(150, 60, 100, 50));
    expect(pasos).toEqual([]);
    traerALaVista(v, caja(150, 1050, 100, 50));
    traerALaVista(v, caja(900, 60, 100, 50));
    // Más alta que la ventana: se enseña desde arriba.
    traerALaVista(v, caja(150, 1050, 100, 4000));
    expect(pasos.splice(0)).toEqual([
      { top: 825, left: 0 },
      { top: 0, left: 550 },
      { top: 988, left: 0 },
    ]);

    paginas = [hoja(1)];
    ventana = { current: v };
    v.append(host);
    document.body.append(v);
    await abrir();
    const lejos = Element.prototype.getBoundingClientRect;
    Element.prototype.getBoundingClientRect = function () {
      return this.hasAttribute('data-etiqueta-elegida')
        ? caja(150, 1050, 100, 50)
        : lejos.call(this);
    };
    try {
      await pulsar(todos('[role=treeitem]')[1]);
      expect(pasos).toEqual([{ top: 825, left: 0 }]);
    } finally {
      Element.prototype.getBoundingClientRect = lejos;
      v.remove();
    }
  });
});
