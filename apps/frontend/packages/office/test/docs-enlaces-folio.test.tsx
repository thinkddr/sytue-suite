/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Pulsar un enlace en el folio de Docus: tabla de contenidos, índices de figuras/tablas,
 * marcadores, notas al pie/final, referencias cruzadas y direcciones externas —tanto
 * editando como en solo lectura—, sin romper la selección al arrastrar ni la brocha.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
if (!GlobalRegistrator.isRegistered) GlobalRegistrator.register();

import { afterEach, beforeEach, describe, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import { ToastProvider } from '@sytue/ui';
import { alternarBrocha, desarmarBrocha } from '../src/editor/brocha';
import { PageCanvas } from '../src/editor/canvas/PageCanvas';
import { exec, getEditorRoot } from '../src/editor/canvas/exec';
import type { EditorContext } from '../src/editor/types';
import { docsT } from '../src/i18n';
import { htmlDeVistaCompartida } from '../src/lib/enlaceClave';

const t = docsT('es');
const nada = (): void => {};

let host: HTMLElement;
let desplazados: Element[];
let abiertas: [string, string | undefined, string | undefined][];
let scrollOrig: typeof Element.prototype.scrollIntoView;
let openOrig: typeof window.open;

beforeEach(() => {
  host = document.createElement('div');
  document.body.appendChild(host);
  desplazados = [];
  abiertas = [];
  scrollOrig = Element.prototype.scrollIntoView;
  Element.prototype.scrollIntoView = function (this: Element) {
    desplazados.push(this);
  };
  openOrig = window.open;
  window.open = ((url?: string | URL, target?: string, features?: string) => {
    abiertas.push([String(url ?? ''), target, features]);
    return null;
  }) as typeof window.open;
});

afterEach(() => {
  desarmarBrocha();
  Element.prototype.scrollIntoView = scrollOrig;
  window.open = openOrig;
  render(null, host);
  host.remove();
});

async function montar(
  html: string,
  { soloLectura = false }: { soloLectura?: boolean } = {},
): Promise<HTMLElement> {
  const ctx = {
    doc: { id: 'doc-1', kind: 'document', title: 'Guía' },
    kind: 'document',
    locale: 'es',
    t,
    title: 'Guía',
    content: html,
    contentEpoch: 1,
    connection: 'online',
    onContentInput: nada,
    exec: nada,
    ui: { panel: null, ruler: false, zoom: 100, formFill: false, track: false },
    setUi: nada,
    pageSetup: { margin: 96, landscape: false },
    setPageSetup: nada,
    stats: { words: 0, pages: 1, page: 1 },
    reportStats: nada,
    peers: [],
    peerCursors: [],
    sendCursor: nada,
    cursorDots: { aPuntos: () => null, aOffsets: () => null },
    soloLectura,
  } as unknown as EditorContext;
  await act(() =>
    render(
      <ToastProvider>
        <PageCanvas ctx={ctx} />
      </ToastProvider>,
      host,
    ),
  );
  return getEditorRoot()!;
}

function elegir(a: Node, ao: number, b: Node = a, bo = ao): void {
  const r = document.createRange();
  r.setStart(a, ao);
  r.setEnd(b, bo);
  const sel = document.getSelection()!;
  sel.removeAllRanges();
  sel.addRange(r);
}

function pulsar(el: Element, init: MouseEventInit = {}): MouseEvent {
  const ev = new MouseEvent('click', {
    bubbles: true,
    cancelable: true,
    button: 0,
    ...init,
  });
  el.dispatchEvent(ev);
  return ev;
}

describe('enlaces pulsados en el folio de Docus', () => {
  test('pulsar un enlace de la tabla de contenidos lleva al título destino al editar', async () => {
    const page = await montar(
      '<p>Inicio</p><h1>Introducción</h1><p>Texto</p><h2>Detalles</h2><p>Más texto</p>',
    );
    elegir(page.firstChild!.firstChild!, 0);
    exec('insertToc');
    const enlaces = Array.from(page.querySelectorAll<HTMLAnchorElement>('nav[data-toc] a[href]'));
    expect(enlaces.map((a) => a.getAttribute('href'))).toEqual(['#h-1', '#h-2']);

    // Clic normal (sin Ctrl/⌘): lleva al h2 y coloca el cursor al principio.
    const ev = pulsar(enlaces[1]!);
    expect(ev.defaultPrevented).toBe(true);
    const destino = page.querySelector('h2')!;
    expect(desplazados).toEqual([destino]);
    const sel = document.getSelection();
    expect(sel?.isCollapsed).toBe(true);
    expect(destino.contains(sel?.anchorNode ?? null)).toBe(true);
  });

  test('marcadores, referencias cruzadas, notas y enlaces con acento navegan al pulsar', async () => {
    const page = await montar(
      '<p><a href="#Introducci%C3%B3n">Ir</a> · <a data-xref="cap-1" href="#cap-1">Figura 1</a> · ' +
        '<sup data-footnote-ref="1" id="fnref-1"><a href="#fn-1">1</a></sup></p>' +
        '<h1 id="Introducción">Introducción</h1>' +
        '<p data-caption="figura" id="cap-1">Figura 1. Esquema</p>' +
        '<section data-footnotes=""><ol><li id="fn-1" value="1">Nota <a href="#fnref-1">↩</a></li></ol></section>',
    );
    const [aIntro, aXref, aFn, aVuelta] = Array.from(page.querySelectorAll('a[href]'));

    pulsar(aIntro!);
    pulsar(aXref!);
    pulsar(aFn!);
    pulsar(aVuelta!);

    expect(desplazados).toEqual([
      page.querySelector('#Introducción')!,
      page.querySelector('#cap-1')!,
      page.querySelector('#fn-1')!,
      page.querySelector('#fnref-1')!,
    ]);
  });

  test('un enlace externo se abre en otra pestaña y uno peligroso nunca se abre', async () => {
    const page = await montar(
      '<p><a href="https://sytue.eu/guia">Guía</a> · <a href="mailto:hola@sytue.eu">Correo</a></p>',
    );
    const [web, correo] = Array.from(page.querySelectorAll('a[href]'));
    pulsar(web!);
    pulsar(correo!);
    expect(abiertas).toEqual([
      ['https://sytue.eu/guia', '_blank', 'noopener,noreferrer'],
      ['mailto:hola@sytue.eu', '_blank', 'noopener,noreferrer'],
    ]);

    // Inyección posterior sobre el DOM: abrirEnlace vuelve a comprobar el esquema.
    const malo = document.createElement('a');
    malo.setAttribute('href', 'javascript:alert(1)');
    malo.textContent = 'malo';
    page.firstChild!.appendChild(malo);
    pulsar(malo);
    expect(abiertas).toHaveLength(2);
  });

  test('en solo lectura pulsar un enlace del índice también lleva al destino', async () => {
    const page = await montar(
      '<nav data-toc=""><ol><li><a href="#h-1">Uno</a></li></ol></nav><h1 id="h-1">Uno</h1>',
      { soloLectura: true },
    );
    pulsar(page.querySelector('nav a')!);
    expect(desplazados).toEqual([page.querySelector('#h-1')!]);
  });

  test('arrastrar para seleccionar, Mayús+clic o la brocha armada no navegan salvo con Ctrl/⌘', async () => {
    const page = await montar(
      '<p>Ver <a href="#h-1">Capítulo uno</a></p><h1 id="h-1">Capítulo uno</h1>',
    );
    const a = page.querySelector('a')!;
    const texto = a.firstChild!;

    // Selección activa sobre el enlace (tras arrastrar): clic normal no navega.
    elegir(texto, 0, texto, 8);
    pulsar(a);
    expect(desplazados).toEqual([]);

    // Ctrl+clic sí fuerza la navegación.
    pulsar(a, { ctrlKey: true });
    expect(desplazados).toEqual([page.querySelector('#h-1')!]);

    // Mayús+clic (extender selección) no navega.
    desplazados = [];
    elegir(texto, 0);
    pulsar(a, { shiftKey: true });
    expect(desplazados).toEqual([]);

    // Con la brocha armada, el clic normal no navega para poder pintar formato.
    elegir(page.firstChild!.firstChild!, 0, page.firstChild!.firstChild!, 2);
    alternarBrocha();
    elegir(texto, 0);
    pulsar(a);
    expect(desplazados).toEqual([]);
    desarmarBrocha();
  });

  test('la vista compartida conserva los enlaces internos dentro del marco y abre fuera los externos', () => {
    const salida = htmlDeVistaCompartida(
      '<!doctype html><html><head><title>Doc</title></head><body>' +
        '<nav data-toc=""><ol><li><a href="#h-1">Uno</a></li></ol></nav>' +
        '<p><a href="https://sytue.eu">Web</a></p><h1 id="h-1">Uno</h1></body></html>',
    );
    expect(salida).toContain('<head><base target="_blank">');
    expect(salida).toContain('<a target="_self" href="#h-1">Uno</a>');
    expect(salida).toContain('<a href="https://sytue.eu">Web</a>');
  });
});
