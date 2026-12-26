/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * LAS CAPAS EN EL PANEL «EDITAR»: lo que pide cada opción —el motor lee ese mismo `cambio`
 * (`CambioDeCapas`, en `apps/nucleo/pdf/edit_operation.go`)— y que tras cada una la lista es la
 * del documento nuevo, con el foco donde estaba.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, beforeEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { useEffect, useState } from 'preact/hooks';
import { act } from 'preact/test-utils';
import { docsT } from '../i18n';
import type { AnalisisEdicion, CapaDocumento, Contenido } from './api';
import { FuenteContext, type FuentePdf } from './fuente';
import { Editar } from './Paneles';

if (typeof document === 'undefined') GlobalRegistrator.register();

const t = docsT('es');
let host: HTMLDivElement;
let pedidos: { op: string; campos: Record<string, string> }[];
/** Lo que el documento tiene tras lo que se pida, o «no» si falla. */
let despues: CapaDocumento[] | 'no';
let capas: CapaDocumento[] | null;
/** Las lecturas que esperan, si se piden despacio. */
let esperan: (() => void)[] | null;
let otraPagina: () => void;
let otroDocumento: () => void;

const tres = (): CapaDocumento[] => [
  { id: 5, nombre: 'Fondo', visible: true, baja: true },
  { id: 6, nombre: 'Cotas', visible: false, grupo: 'Plano', sube: true, baja: true },
  { id: 7, nombre: '', visible: true, nivel: 1, bloqueada: true, sube: true },
];

const fuente = {
  analizarEdicion: async () => {
    const suyo = { fragmentos: [], num_imagenes: 0, capas, avisos: [] } as AnalisisEdicion;
    if (esperan) await new Promise<void>((r) => esperan!.push(r));
    if (!capas) throw new Error('red');
    return suyo;
  },
} as unknown as FuentePdf;

function Panel() {
  const [contenido, setContenido] = useState({} as Contenido);
  const [pagina, setPagina] = useState(1);
  useEffect(() => {
    otraPagina = () => setPagina(2);
    otroDocumento = () => setContenido({} as Contenido);
  }, []);
  return (
    <FuenteContext.Provider value={fuente}>
      <Editar
        t={t}
        contenido={contenido}
        path="/a.pdf"
        clave=""
        pagina={pagina}
        trabajando={false}
        onEditarEnPagina={() => undefined}
        onAplicar={(cuerpo) => {
          pedidos.push(cuerpo as (typeof pedidos)[number]);
          if (despues === 'no') return Promise.resolve(false);
          capas = despues;
          setContenido({} as Contenido);
          return Promise.resolve(true);
        }}
      />
    </FuenteContext.Provider>
  );
}

const calma = () => act(() => new Promise((r) => setTimeout(r, 0)));
const pulsar = async (que: string) => {
  const b = [...document.querySelectorAll<HTMLElement>('button,[role=menuitem]')]
    .reverse()
    .find((x) => (x.getAttribute('aria-label') ?? x.textContent) === que);
  if (!b) throw new Error(`no hay «${que}»`);
  await act(async () => {
    b.focus();
    b.click();
  });
  await calma();
};
const opciones = (v: string) => t('pdf.layer.options', { v });
const enElMenu = () =>
  [...document.querySelectorAll<HTMLButtonElement>('[role=menuitem]')].map(
    (x) => `${x.disabled ? '-' : ''}${x.textContent}`,
  );
const casillas = () => [...host.querySelectorAll<HTMLInputElement>('input[type=checkbox]')];
const cambios = () => pedidos.map((p) => JSON.parse(p.campos.cambio!) as unknown);

beforeEach(async () => {
  pedidos = [];
  capas = tres();
  despues = tres();
  esperan = null;
  host = document.createElement('div');
  document.body.appendChild(host);
  act(() => render(<Panel />, host));
  await calma();
});
afterEach(() => {
  act(() => render(null, host));
  document.body.innerHTML = '';
});

test('la lista: cuáles se ven, de quién cuelgan y las que no se dejan', () => {
  const filas = [...host.querySelector('fieldset')!.children].map((x) => x.textContent);
  expect(filas.slice(1, 4)).toEqual(['Fondo', 'PlanoCotas', t('pdf.edit.layerUnnamed')]);
  // La de un grupo, un paso más adentro que su título; y la que cuelga de otra.
  const sangrias = [...host.querySelectorAll('fieldset p, fieldset label')].map(
    (x) => /ps-\d+/.exec((x.tagName === 'P' ? x : x.parentElement!).className)?.[0] ?? '',
  );
  expect(sangrias).toEqual(['', '', 'ps-4', 'ps-4', '']);
  expect(casillas().map((c) => [c.checked, c.disabled])).toEqual([
    [true, false],
    [false, false],
    [true, true],
  ]);
});

test('el título de un grupo sale una vez, aunque tenga varias', async () => {
  capas = [...tres().slice(0, 2), { id: 8, nombre: 'Muros', visible: true, grupo: 'Plano' }];
  await act(async () => otraPagina());
  await calma();
  const filas = [...host.querySelector('fieldset')!.children].map((x) => x.textContent);
  expect(filas.slice(1, 4)).toEqual(['Fondo', 'PlanoCotas', 'Muros']);
});

test('ver u ocultar una no olvida lo que se cambió antes', async () => {
  despues = tres().map((c) => ({ ...c, visible: true }));
  await act(async () => casillas()[1]!.click());
  await calma();
  await act(async () => casillas()[0]!.click());
  await calma();
  expect(pedidos.map((p) => p.campos.visibles)).toEqual(['5,6,7', '6,7']);
  expect(document.activeElement).toBe(casillas()[0]!);
});

test('mover, juntar y borrar, con el foco en la que toca', async () => {
  await pulsar(opciones('Fondo'));
  expect(document.querySelectorAll('[role=separator]')).toHaveLength(1);
  expect(enElMenu()).toEqual([
    t('file.rename'),
    `-${t('common.moveUp')}`,
    t('common.moveDown'),
    t('pdf.layer.deleteAll'),
    t('pdf.layer.mergeWith', { v: 'Cotas' }),
    t('pdf.layer.mergeWith', { v: t('pdf.edit.layerUnnamed') }),
  ]);
  const [a, b, c] = tres();
  despues = [b!, a!, c!];
  await pulsar(t('common.moveDown'));
  expect(enElMenu()).toEqual([]);
  expect(document.activeElement?.getAttribute('aria-label')).toBe(opciones('Fondo'));
  await pulsar(opciones('Fondo'));
  // La que se junta deja de estar, y al reescribirse el documento otra puede llevar su número:
  // el foco pasa a la que queda en su sitio.
  despues = [{ ...b!, id: 5 }, c!];
  await pulsar(t('pdf.layer.mergeWith', { v: 'Cotas' }));
  expect(document.activeElement?.getAttribute('aria-label')).toBe(
    opciones(t('pdf.edit.layerUnnamed')),
  );
  await pulsar(opciones('Cotas'));
  despues = [c!];
  await pulsar(t('pdf.layer.deleteAll'));
  expect(cambios()).toEqual([
    { capas: [5], hacer: 'mover', pasos: 1 },
    { capas: [5], hacer: 'juntar', con: 6 },
    { capas: [5], hacer: 'borrar' },
  ]);
  // Con una sola no hay con cuál juntarla.
  await pulsar(opciones(t('pdf.edit.layerUnnamed')));
  expect(enElMenu()).toEqual([
    t('file.rename'),
    t('common.moveUp'),
    `-${t('common.moveDown')}`,
    t('pdf.layer.deleteAll'),
  ]);
  expect(document.querySelector('[role=separator]')).toBeNull();
  await pulsar(t('common.moveUp'));
  expect(cambios().at(-1)).toEqual({ capas: [7], hacer: 'mover', pasos: -1 });
});

test('renombrar pregunta el nombre, y el mismo o ninguno no cambia nada', async () => {
  const responder = async (nombre: string, guardar = true) => {
    await pulsar(opciones('Cotas'));
    await pulsar(t('file.rename'));
    const campo = document.querySelector<HTMLInputElement>('#sytue-prompt')!;
    expect(campo.value).toBe('Cotas');
    await act(async () => {
      campo.value = nombre;
      campo.dispatchEvent(new Event('input', { bubbles: true }));
    });
    // El diálogo va en el idioma de la suite; primero se cancela y al final se guarda.
    const botones = [...campo.closest('[role=dialog]')!.querySelectorAll('button')];
    await act(async () => botones.at(guardar ? -1 : -2)!.click());
    await calma();
  };
  await responder(' Cotas ');
  await responder('Otra', false);
  expect(pedidos).toEqual([]);
  await responder(' Medidas ');
  expect(cambios()).toEqual([{ capas: [6], hacer: 'renombrar', nombre: 'Medidas' }]);
});

test('aplanar quita la lista', async () => {
  expect(host.textContent).toContain(t('pdf.layer.flattenHint'));
  despues = [];
  await pulsar(t('pdf.layer.flatten'));
  expect(cambios()).toEqual([{ hacer: 'aplanar' }]);
  expect(host.querySelector('fieldset')).toBeNull();
});

test('mientras se lee el documento nuevo no se toca con los números del de antes', async () => {
  esperan = [];
  await pulsar(opciones('Fondo'));
  await pulsar(t('common.moveDown'));
  expect(casillas().map((c) => c.disabled)).toEqual([true, true, true]);
  await pulsar(opciones('Cotas'));
  expect(enElMenu().filter((x) => !x.startsWith('-'))).toEqual([]);
  await act(async () => esperan!.shift()!());
  await calma();
  expect(casillas().map((c) => c.disabled)).toEqual([false, false, true]);
});

test('el foco no se mueve si está en otro sitio, ni después si no se pudo', async () => {
  const otro = document.createElement('input');
  document.body.appendChild(otro);
  esperan = [];
  await pulsar(opciones('Fondo'));
  await pulsar(t('common.moveDown'));
  otro.focus();
  await act(async () => esperan!.shift()!());
  await calma();
  expect(document.activeElement).toBe(otro);

  esperan = null;
  // Ni con un cambio de otra cosa que venga luego, tras uno que salió o que no.
  for (const como of [tres(), 'no'] as const) {
    despues = como;
    await pulsar(opciones('Cotas'));
    await pulsar(t('common.moveDown'));
    (document.activeElement as HTMLElement).blur();
    capas = tres();
    await act(async () => otroDocumento());
    await calma();
    expect(document.activeElement).toBe(document.body);
  }
});

test('en otra página se vuelve a mirar, y lo que no se puede se dice', async () => {
  capas = null;
  esperan = [];
  await act(async () => otraPagina());
  expect(host.textContent).toBe(t('pdf.edit.loading'));
  await act(async () => esperan!.shift()!());
  await calma();
  expect(host.textContent).toBe(t('pdf.edit.failed'));
});
