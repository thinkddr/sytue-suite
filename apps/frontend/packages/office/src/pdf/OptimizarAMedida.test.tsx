/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Comprimir «a medida»: que se ofrezca lo que el documento tiene, con lo que pesa, y que se mande
 * justo lo elegido.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, beforeEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import { formatBytes } from '@sytue/ui';
import { documentLocale } from '@sytue/i18n';
import { docsT } from '../i18n';
import type { Contenido } from './api';
import { PasoContext, type PasoEnCurso } from './camposDeDialogo';
import { FuenteContext, type FuentePdf } from './fuente';
import type { LoOptimizable } from './optimizar';
import { Dialogos } from './Paneles';

if (typeof document === 'undefined') GlobalRegistrator.register();

const t = docsT('es');
const kb = (n: number) => formatBytes(documentLocale(), n * 1024);
const miles = (n: number) => n.toLocaleString(documentLocale());
const HAY: LoOptimizable = {
  bytes: 9000,
  color: { cuantas: 1200, bytes: 4096, ppp: 300 },
  gris: { cuantas: 0, bytes: 0 },
  lineas: { cuantas: 2, bytes: 1024 },
  fuentes: [
    { nombre: 'Entera', bytes: 3072, sobran: 1024, sacable: true },
    { nombre: 'Otra', bytes: 2048, sobran: 1024 },
  ],
  descartes: [
    { que: 'comentarios', cuantos: 1500 },
    { que: 'etiquetas', cuantos: 1 },
  ],
};
let hay: () => Promise<LoOptimizable>;
let leidas: unknown[];
let mandado: Record<string, unknown>[];
let host: HTMLDivElement;
const fuente = {
  espacio: () => Promise.reject(new Error('no')),
  optimizable: (clave?: string) => {
    leidas.push(clave);
    return hay();
  },
} as unknown as FuentePdf;

const quieto = () => act(async () => void (await new Promise((r) => setTimeout(r, 5))));
const abrir = async (paso: PasoEnCurso | null = null, clave = 'secreta') => {
  act(() =>
    render(
      <FuenteContext.Provider value={fuente}>
        <PasoContext.Provider value={paso}>
          <Dialogos
            dialogo="herramientas"
            onCerrar={() => undefined}
            t={t}
            contenido={{ paginas: [], total: 1, permisos: {}, huella: {} } as unknown as Contenido}
            path="/a.pdf"
            clave={clave}
            onAplicar={(cuerpo) => {
              mandado.push(cuerpo);
              return Promise.resolve(false);
            }}
            trabajando={false}
            svgs={{}}
            onRestaurada={() => undefined}
            paginaActual={1}
          />
        </PasoContext.Provider>
      </FuenteContext.Provider>,
      host,
    ),
  );
  await quieto();
};
const nivel = (cual: string) => elegir(t('pdf.tools.level'), cual);
/** El `select` de ese nombre: el suelto, o el de ese grupo. */
const mando = (rotulo: string, grupo?: string) => {
  const donde = grupo
    ? [...document.querySelectorAll('fieldset')].find((f) =>
        f.querySelector('legend')!.textContent!.startsWith(grupo),
      )!
    : document;
  return [...donde.querySelectorAll('select')].find((s) =>
    (s.getAttribute('aria-label') ?? s.closest('label')?.textContent)?.startsWith(rotulo),
  );
};
const elegir = async (rotulo: string, valor: string, grupo?: string) => {
  const s = mando(rotulo, grupo)!;
  act(() => {
    s.value = valor;
    s.dispatchEvent(new Event('change', { bubbles: true }));
  });
  await quieto();
};
const casilla = (rotulo: string) =>
  [...document.querySelectorAll('label')]
    .find((x) => x.textContent === rotulo)
    ?.querySelector('input');
const casillas = () =>
  [...document.querySelectorAll('fieldset label')]
    .filter((x) => x.querySelector('input'))
    .map((x) => x.textContent);
const comprimir = async () => {
  const b = [...document.querySelectorAll('button')].find(
    (x) => x.textContent === t('pdf.tools.compress.run'),
  )!;
  act(() => b.click());
  await quieto();
  return mandado.at(-1)!;
};
const grupos = () => [...document.querySelectorAll('legend')].map((l) => l.textContent);
const RESOLUCION = t('pdf.optimize.resolution');
const CALIDAD = t('pdf.optimize.quality');
const COLOR = t('pdf.optimize.color');
const LINEAS = t('pdf.optimize.line');

beforeEach(() => {
  hay = () => Promise.resolve(HAY);
  [leidas, mandado] = [[], []];
  host = document.createElement('div');
  document.body.appendChild(host);
});
afterEach(() => {
  act(() => render(null, host));
  host.remove();
});

test('solo se mira el documento al pedirlo, y sale lo que tiene con lo que pesa', async () => {
  await abrir();
  expect(leidas).toEqual([]);
  let dalo!: (x: LoOptimizable) => void;
  hay = () => new Promise((r) => (dalo = r));
  await nivel('a-medida');
  expect(leidas).toEqual(['secreta']);
  expect(document.querySelector('[role=status]')!.textContent).toBe(t('pdf.working'));
  dalo(HAY);
  await quieto();
  expect(document.body.textContent).toContain(t('pdf.tools.level.custom'));
  expect(grupos()).toEqual([
    `${COLOR} · ${miles(1200)} · ${kb(4)} · hasta 300 ppp`,
    `${LINEAS} · 2 · ${kb(1)}`,
    t('pdf.space.fonts'),
    t('pdf.optimize.discard'),
  ]);
  expect(casillas()).toEqual([
    `${t('pdf.optimize.subset')} · ${kb(2)}`,
    `Entera · ${kb(3)}`,
    `${t('pdf.panel.comments')} · ${miles(1500)}`,
    t('pdf.optimize.tags'),
  ]);
  // Una de blanco y negro no lleva calidad: no se guarda con pérdida.
  expect(mando(CALIDAD, LINEAS)).toBeUndefined();
});

test('parte del nivel que había, y se manda lo elegido', async () => {
  await abrir(null, '');
  await nivel('fuerte');
  await nivel('a-medida');
  expect(leidas).toEqual([undefined]);
  expect(await comprimir()).toMatchObject({
    op: 'comprimir',
    campos: { nivel: 'a-medida' },
    datos: {
      color: { ppp: 150, desde: 165, calidad: 70 },
      gris: { ppp: 150, desde: 165, calidad: 70 },
      lineas: { ppp: 300 },
      solo_letras_usadas: true,
      sin_fuente: [],
      quitar: [],
    },
  });
  expect(document.body.textContent).toContain(t('pdf.optimize.above', { dpi: '165 ppp' }));

  await elegir(RESOLUCION, '96', COLOR);
  // Al cambiarla ya no vale el umbral de aquel nivel.
  expect(document.body.textContent).toContain(t('pdf.optimize.above', { dpi: '144 ppp' }));
  await elegir(CALIDAD, '50', COLOR);
  await elegir(RESOLUCION, '', LINEAS);
  for (const x of [
    `${t('pdf.optimize.subset')} · ${kb(2)}`,
    `Entera · ${kb(3)}`,
    t('pdf.optimize.tags'),
  ])
    act(() => casilla(x)!.click());
  await quieto();
  expect((await comprimir()).datos).toEqual({
    color: { ppp: 96, calidad: 50 },
    gris: { ppp: 150, desde: 165, calidad: 70 },
    lineas: {},
    solo_letras_usadas: false,
    sin_fuente: ['Entera'],
    quitar: ['etiquetas'],
  });
  act(() => casilla(`Entera · ${kb(3)}`)!.click());
  act(() => casilla(t('pdf.optimize.tags'))!.click());
  await elegir(RESOLUCION, '', COLOR);
  await elegir(CALIDAD, '', COLOR);
  expect((await comprimir()).datos).toMatchObject({ color: {}, sin_fuente: [], quitar: [] });

  // Desde otro nivel se vuelve a empezar, y fuera de «a medida» no viaja nada de esto.
  await nivel('equilibrada');
  expect(await comprimir()).not.toHaveProperty('datos');
  await nivel('a-medida');
  expect((await comprimir()).datos).toMatchObject({ color: { calidad: 82 }, lineas: {} });
});

test('si no se puede mirar, se ofrece todo sin números; y si no hay nada, nada', async () => {
  hay = () => Promise.reject(new Error('red'));
  await abrir();
  await nivel('a-medida');
  expect(grupos()).toHaveLength(5);
  expect(casillas()).toHaveLength(12);
  expect(casillas().join('')).not.toMatch(/\d/);
  act(() => render(null, host));
  const nada = { cuantas: 0, bytes: 0 };
  hay = () =>
    Promise.resolve({
      bytes: 9,
      color: nada,
      gris: nada,
      lineas: nada,
      fuentes: [],
      descartes: [],
    });
  await abrir();
  await nivel('a-medida');
  expect(grupos()).toEqual([]);
});

test('de las fuentes sale solo lo que se puede hacer', async () => {
  const [entera, otra] = HAY.fuentes as [LoOptimizable['fuentes'][0], LoOptimizable['fuentes'][0]];
  const con = async (fuentes: LoOptimizable['fuentes']) => {
    act(() => render(null, host));
    hay = () => Promise.resolve({ ...HAY, fuentes, descartes: [] });
    await abrir();
    await nivel('a-medida');
    return [casillas(), document.querySelectorAll('details').length];
  };
  expect(await con([{ ...entera, sobran: 0 }])).toEqual([[`Entera · ${kb(3)}`], 1]);
  expect(await con([otra])).toEqual([[`${t('pdf.optimize.subset')} · ${kb(1)}`], 0]);
});

test('en una acción no se mira ningún documento, y vuelve lo que se guardó', async () => {
  const datos = { color: { ppp: 200 }, quitar: ['capas'], solo_letras_usadas: false };
  const campos = { nivel: 'a-medida' };
  await abrir({ op: 'comprimir', titulo: 'x', guardar: true, campos, datos });
  expect(leidas).toEqual([]);
  expect(grupos()).toHaveLength(5);
  expect(mando(RESOLUCION, COLOR)!.value).toBe('200');
  expect(mando(CALIDAD, COLOR)!.value).toBe('');
  expect(casilla(t('pdf.optimize.layers'))!.checked).toBe(true);
  expect(casilla(t('pdf.optimize.links'))!.checked).toBe(false);
  expect(casilla(t('pdf.optimize.subset'))!.checked).toBe(false);
  expect((await comprimir()).datos).toMatchObject({ ...datos, gris: {}, lineas: {} });
});
