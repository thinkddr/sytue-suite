/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las páginas que cruzan cuadernos —Fijadas, Archivo, Papelera, Tareas y «Compartido
 * conmigo»— mientras no tienen filas: su título desde el principio, filas en gris al
 * cargar, el vacío con glifo y pista, y el fallo con «Reintentar».
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { expect, test } from 'bun:test';
import { render, type JSX } from 'preact';
import { translate } from '@sytue/i18n';
import { PanelArchivo, PanelFijadas } from './Archivo.js';
import { PanelCompartidas } from './Compartidas.js';
import { PanelPapelera } from './Papelera.js';
import { PanelTareas } from './Tareas.js';

if (typeof document === 'undefined') GlobalRegistrator.register();

const t = ((k: string) => k) as never;
const nada = (): void => undefined;

function pintar(vista: JSX.Element): HTMLElement {
  const raiz = document.createElement('div');
  render(vista, raiz);
  return raiz;
}

const tareas = (extra: Partial<Parameters<typeof PanelTareas>[0]>) => (
  <PanelTareas
    t={t}
    locale="es"
    estado="open"
    tareas={[]}
    onEstado={nada}
    onAbrir={nada}
    onCambio={nada}
    onPosponer={nada}
    onManana={nada}
    onHoy={nada}
    {...extra}
  />
);
const compartidas = (extra: Partial<Parameters<typeof PanelCompartidas>[0]>) => (
  <PanelCompartidas
    t={t}
    locale="es"
    notas={[]}
    abierta={null}
    onAbrir={nada}
    onCambio={nada}
    {...extra}
  />
);
const papelera = (extra: Partial<Parameters<typeof PanelPapelera>[0]>) => (
  <PanelPapelera t={t} notes={[]} onRestore={nada} onPurge={nada} onVaciar={nada} {...extra} />
);

// PEDIDO (2026-12-05, «Aplica 20 mejoras visuales y de funcionalidades en notepads,
// calendar, drive y en mail»): mejora visual de la carga. Fijadas devolvía `null` (la
// página en blanco, sin título) y la Papelera no tenía estado de carga (enseñaba «vacía»
// antes de saberlo). Guarda el título y las filas en gris de las dos.
test('Fijadas y la Papelera cargan con su título y filas en gris', () => {
  for (const [titulo, vista] of [
    ['focus.pinned', <PanelFijadas key="fijadas" t={t} hits={null} />],
    ['trash.title', papelera({ notes: null })],
  ] as const) {
    const raiz = pintar(vista);
    expect(raiz.querySelector('h2')?.textContent).toBe(titulo);
    expect(raiz.querySelector('[aria-busy="true"]')).not.toBeNull();
  }
});

// PEDIDO (2026-12-05, «Aplica 20 mejoras visuales y de funcionalidades en notepads,
// calendar, drive y en mail»): mejora visual de los vacíos. Eran una frase gris sola;
// ahora llevan el glifo de su destino del menú y, debajo, qué hacer para que aparezca
// algo. Las tareas hechas y «Compartido conmigo» no tienen pista: no dependen de ti.
test('las páginas vacías llevan el glifo de su destino y la pista', () => {
  const casos: [string, JSX.Element, string, string | null][] = [
    ['fijadas', <PanelFijadas key="fijadas" t={t} hits={[]} />, 'pinned.empty', 'pinned.emptyHint'],
    [
      'archivo',
      <PanelArchivo
        key="archivo"
        t={t}
        cuadernos={[]}
        userId="ada"
        onAbrir={nada}
        onDesarchivar={nada}
      />,
      'archive.empty',
      'archive.emptyHint',
    ],
    ['papelera', papelera({}), 'trash.empty', 'trash.emptyHint'],
    ['tareas', tareas({}), 'tasks.empty.open', 'tasks.emptyHint'],
    ['tareas hechas', tareas({ estado: 'done' }), 'tasks.empty.done', null],
    // «Compartido conmigo» saca sus frases del catálogo común.
    ['compartidas', compartidas({}), translate('es', 'sharedWithMe.empty'), null],
  ];
  for (const [nombre, vista, frase, pista] of casos) {
    const raiz = pintar(vista);
    const h3 = raiz.querySelector('h3');
    expect([nombre, h3?.textContent]).toEqual([nombre, frase]);
    // El glifo va antes del título, a 32 como el de cualquier vacío de página.
    expect([
      nombre,
      h3?.previousElementSibling?.querySelector('svg')?.getAttribute('width'),
    ]).toEqual([nombre, '32']);
    expect([nombre, h3?.nextElementSibling?.textContent ?? null]).toEqual([nombre, pista]);
  }
});

// PEDIDO (2026-12-05, «Aplica 20 mejoras visuales y de funcionalidades en notepads,
// calendar, drive y en mail»): mejora de funciones. Un fallo al pedir Fijadas, la
// Papelera, Tareas o «Compartido conmigo» se pintaba como «no hay nada»; ahora lo dice
// en tono de error y «Reintentar» vuelve a pedir la página. Guarda el aviso y el botón.
test('una página que no ha cargado lo dice y ofrece reintentar', () => {
  let veces = 0;
  const otra = (): void => {
    veces++;
  };
  const casos: [string, JSX.Element][] = [
    ['fijadas', <PanelFijadas key="fijadas" t={t} hits={[]} fallo onReintentar={otra} />],
    ['papelera', papelera({ fallo: true, onReintentar: otra })],
    ['tareas', tareas({ fallo: true, onReintentar: otra })],
    ['compartidas', compartidas({ fallo: true, onReintentar: otra })],
  ];
  for (const [nombre, vista] of casos) {
    const raiz = pintar(vista);
    const aviso = raiz.querySelector('[role="alert"]');
    expect([nombre, aviso?.querySelector('h3')?.textContent]).toEqual([nombre, 'error.loadFailed']);
    const boton = aviso?.querySelector('button');
    expect([nombre, boton?.textContent]).toEqual([nombre, 'common.retry']);
    boton?.click();
  }
  expect(veces).toBe(casos.length);
});
