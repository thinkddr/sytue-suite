/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los dos diálogos entre los formularios y una hoja: qué piden y qué cuentan.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterAll, afterEach, beforeEach, expect, spyOn, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import { DialogosDelEditor } from '@sytue/ui';
import { docsT } from '../i18n';
import { ErrorPDF } from './api';
import { FuenteContext, type FuentePdf } from './fuente';
import { informeDeDatos, type InformeDeDatos, type PeticionDeDatos } from './hojas';
import { loQueNoEntro, RepartirDatos, ReunirDatos } from './HojasDeDatos';
import * as imagenes from './imagenes';

if (typeof document === 'undefined') GlobalRegistrator.register();

const t = docsT('es');
let host: HTMLDivElement;
let pedidos: PeticionDeDatos[];
let informe: Partial<InformeDeDatos>;
let contesta: (p: PeticionDeDatos) => string;
const bajar = spyOn(imagenes, 'descargarBlob');
// Todos los ficheros corren en el mismo proceso: sin reponerlo, los siguientes no descargan.
afterAll(() => bajar.mockRestore());

beforeEach(() => {
  pedidos = [];
  informe = {};
  contesta = () => 'x';
  bajar.mockReset();
  bajar.mockImplementation(() => undefined);
  host = document.createElement('div');
  document.body.appendChild(host);
});
afterEach(() => {
  act(() => render(null, host));
  document.body.innerHTML = '';
});

const fuente = {
  hojaDeDatos: async (p: PeticionDeDatos) => {
    pedidos.push(p);
    const datos = new Blob([contesta(p)]);
    return { datos, informe: { ...informeDeDatos(null), ...informe } };
  },
} as unknown as FuentePdf;

function montar(Dialogo: typeof ReunirDatos): void {
  const p = { t, path: '/Impresos/alta.pdf', clave: '', onCerrar: () => undefined };
  act(() =>
    render(
      <FuenteContext.Provider value={fuente}>
        <Dialogo {...p} />
        <DialogosDelEditor />
      </FuenteContext.Provider>,
      host,
    ),
  );
}
const quieto = () => act(async () => void (await new Promise((r) => setTimeout(r, 5))));
const boton = (rotulo: string) =>
  [...document.querySelectorAll('button')].find((b) => b.textContent?.trim() === rotulo)!;
async function pulsar(rotulo: string): Promise<void> {
  act(() => boton(rotulo).click());
  await quieto();
}
async function elegir(f: File): Promise<void> {
  const entrada = document.querySelector<HTMLInputElement>('input[type=file]')!;
  Object.defineProperty(entrada, 'files', { value: [f], configurable: true });
  act(() => void entrada.dispatchEvent(new Event('change', { bubbles: true })));
  await quieto();
}
/** Elegir la hoja y esperar a que se lea y se mire. */
async function elegirHoja(): Promise<void> {
  const antes = pedidos.length;
  await elegir(new File(['a'], 'gente.csv'));
  for (let i = 0; i < 200 && pedidos.length === antes; i++) await quieto();
  await quieto();
}
async function poner(control: string, valor: string): Promise<void> {
  const c = document.querySelector<HTMLInputElement>(control)!;
  act(() => {
    c.value = valor;
    c.dispatchEvent(new Event(c.tagName === 'SELECT' ? 'change' : 'input', { bubbles: true }));
  });
}
const contado = () =>
  [...document.querySelectorAll('[role=status] p, [role=status] li')].map((x) => x.textContent);

test('reunir pide los PDF escritos y los elegidos, y descarga la hoja', async () => {
  informe = { documentos: 2, campos: 3, omitidos: [{ nombre: 'c.pdf', motivo: 'pdf_no_fields' }] };
  montar(ReunirDatos);
  await poner('textarea', ' /Impresos/ \n\n/b.pdf\n');
  const suelto = new File(['%PDF'], 'suelto.pdf');
  await elegir(suelto);
  await poner('select', 'xlsx');
  await pulsar(t('pdf.menu.download'));
  expect(pedidos).toMatchObject([
    {
      campos: { op: 'reunir', formato: 'xlsx', firmado: 'Firmado', fichero: 'Archivo' },
      rutas: ['/Impresos/', '/b.pdf'],
      ficheros: [suelto],
    },
  ]);
  expect(pedidos[0]!.campos.idioma).toBeTruthy();
  expect(bajar.mock.calls.map((c) => c[1])).toEqual(['datos.xlsx']);
  expect(contado()).toEqual([
    'Documentos: 2. Campos: 3.',
    'c.pdf: Este documento no tiene campos de formulario.',
  ]);

  // Si ninguno da una fila, no hay hoja que bajar.
  informe = { documentos: 0 };
  await pulsar(t('pdf.menu.download'));
  expect(bajar).toHaveBeenCalledTimes(1);
  await poner('textarea', '');
  expect(boton(t('pdf.menu.download')).disabled).toBe(false); // queda el del equipo
});

test('repartir enseña lo que trae la hoja y pregunta antes de perder unas firmas', async () => {
  montar(RepartirDatos);
  expect(boton(t('pdf.menu.download')).disabled).toBe(true);
  contesta = () => '{"columnas":["nombre","","otra"],"filas":4,"sobrantes":["otra"]}';
  await elegirHoja();
  expect(pedidos).toMatchObject([{ campos: { op: 'mirar-hoja' }, hoja: 'YQ==' }]);
  expect(contado()[0]).toBeUndefined();
  expect(document.querySelector('[role=status]')!.textContent).toBe(
    'Filas: 4. Columnas que son campos: 2. No son de ningún campo: otra.',
  );
  expect([...document.querySelectorAll('option')].map((o) => o.textContent)).toEqual([
    t('pdf.data.fill.number'),
    'nombre',
    'otra',
  ]);

  await poner('select', 'nombre');
  informe = { documentos: 4 };
  await pulsar(t('pdf.menu.download'));
  expect(pedidos[1]).toMatchObject({ campos: { op: 'repartir', columna: 'nombre', unir: '' } });
  expect(bajar.mock.calls.at(-1)![1]).toBe('alta - formulario.zip');

  // Unidos, el documento firmado deja de estarlo.
  const casilla = document.querySelector<HTMLInputElement>('input[type=checkbox]')!;
  act(() => casilla.click());
  contesta = (p) => {
    if (p.campos.invalidar_firmas) return 'x';
    throw new ErrorPDF('x', 'pdf_invalidates_signatures', 409);
  };
  await pulsar(t('pdf.menu.download'));
  expect(bajar).toHaveBeenCalledTimes(1);
  await pulsar(t('pdf.signatures.invalidate.apply'));
  expect(pedidos.slice(2).map((p) => p.campos.invalidar_firmas)).toEqual([undefined, '1']);
  expect(bajar.mock.calls.at(-1)![1]).toBe('alta - formulario.pdf');

  // Si ni así, se dice y no se vuelve a preguntar.
  contesta = () => {
    throw new ErrorPDF('x', 'pdf_invalidates_signatures', 409);
  };
  await pulsar(t('pdf.menu.download'));
  await pulsar(t('pdf.signatures.invalidate.apply'));
  expect(boton(t('pdf.signatures.invalidate.apply'))).toBeUndefined();
  expect(document.querySelector('[role=alert]')?.textContent).toBeTruthy();
});

test('un error de la hoja se dice con su número, y lo que no entró, con su fila y su campo', async () => {
  montar(RepartirDatos);
  contesta = () => {
    throw new ErrorPDF('x', 'pdf_sheet_too_many_rows', 422, { max: '500' });
  };
  await elegirHoja();
  expect(document.body.textContent).toContain('La hoja tiene más de 500 filas.');
  expect(boton(t('pdf.menu.download')).disabled).toBe(true);

  const dicho = loQueNoEntro(
    {
      ...informeDeDatos(null),
      omitidos: [{ nombre: 'a.pdf', motivo: 'otro' }],
      rechazados: [
        { campo: 'nif', filas: '2-3', motivo: 'formato', aviso: 'NIF mal escrito' },
        { campo: 'fecha', filas: '2', motivo: 'formato' },
        { campo: 'talla', filas: '4', motivo: 'opcion' },
        { campo: 'cp', filas: '5', motivo: 'largo' },
      ],
      sobrantes: ['x', 'y'],
      mas: 7,
    },
    t,
  );
  expect(dicho).toEqual([
    `a.pdf: ${t('pdf.error.unreadable')}`,
    'Filas 2-3 · nif: NIF mal escrito',
    'Filas 2 · fecha: No tiene el formato que pide el formulario.',
    'Filas 4 · talla: No es ninguna de sus opciones.',
    'Filas 5 · cp: Tiene más letras de las que admite.',
    'No son de ningún campo: x, y.',
    'Avisos que no se muestran: 7.',
  ]);
});
