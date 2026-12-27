/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * UN DIÁLOGO NO SE CIERRA SI LO QUE SE PIDIÓ NO SE HIZO: sigue con lo escrito y dice por qué
 * en el pie, que no se desplaza. Hasta el 2026-12-22 proteger, organizar, comprimir, firmar y
 * reconocer texto se cerraban igual, y había que volver a escribirlo todo.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, beforeEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import { docsT } from '../i18n';
import { ErrorPDF, type Contenido } from './api';
import { mensajeDeError } from './errores';
import { Dialogos, type Aplicar, type Dialogo } from './Paneles';

if (typeof document === 'undefined') GlobalRegistrator.register();

const t = docsT('es');
const FALLO = new Error('red');
const DICHO = mensajeDeError(FALLO, t, 'pdf.error.apply');
let host: HTMLDivElement;
let pedidos: Record<string, unknown>[];
let cerrado: number;
let suprimidos: number;
/** Cómo acaba lo que se pida: hecho, con un fallo, o con un «no» a la pregunta de las firmas. */
let acaba: 'bien' | 'falla' | 'no';

const onAplicar: Aplicar = (cuerpo, _mensaje, alFallar) => {
  pedidos.push(cuerpo);
  if (acaba === 'falla' && alFallar?.(FALLO) === true) suprimidos++;
  return Promise.resolve(acaba === 'bien');
};
const abrir = (dialogo: Dialogo): void =>
  void act(() =>
    render(
      <Dialogos
        dialogo={dialogo}
        onCerrar={() => void cerrado++}
        t={t}
        contenido={
          {
            paginas: [],
            total: 9,
            indice: null,
            campos: null,
            permisos: {},
            huella: {},
          } as unknown as Contenido
        }
        path="/PDF/Contrato.pdf"
        clave=""
        onAplicar={onAplicar}
        trabajando={false}
        svgs={{}}
        onRestaurada={() => undefined}
        paginaActual={1}
      />,
      host,
    ),
  );

beforeEach(() => {
  pedidos = [];
  cerrado = 0;
  suprimidos = 0;
  acaba = 'falla';
  host = document.createElement('div');
  document.body.appendChild(host);
});
afterEach(() => {
  act(() => render(null, host));
  host.remove();
});

const campo = (selector: string): HTMLInputElement => {
  const c = document.querySelector<HTMLInputElement>(selector);
  if (!c) throw new Error(`no hay ${selector}`);
  return c;
};
const escribir = (selector: string, valor: string): Promise<void> =>
  act(async () => {
    const c = campo(selector);
    c.value = valor;
    c.dispatchEvent(new Event('input', { bubbles: true }));
  });
const enviar = (): Promise<void> =>
  act(async () => {
    document
      .querySelector('form')!
      .dispatchEvent(new Event('submit', { bubbles: true, cancelable: true }));
  });
const pulsar = (rotulo: string): Promise<void> =>
  act(async () => {
    const b = [...document.querySelectorAll('button')].find(
      (x) => x.textContent?.trim() === rotulo,
    );
    if (!b) throw new Error(`no hay botón «${rotulo}»`);
    b.click();
  });
/** Lo que se avisa, y si va fuera del cuerpo que se desplaza. */
const avisos = (): string[] =>
  [...document.querySelectorAll('[role="alert"]')]
    .filter((a) => !a.closest('.overflow-y-auto'))
    .map((a) => a.textContent?.trim() ?? '');

test('proteger: si falla, la contraseña sigue escrita y el fallo se dice en el pie', async () => {
  abrir('proteger');
  expect(avisos()).toEqual([]);
  await escribir('input[type="password"]', 'Secreta-1');
  await enviar();
  expect(pedidos).toHaveLength(1);
  expect(cerrado).toBe(0);
  expect(suprimidos).toBe(1);
  expect(campo('input[type="password"]').value).toBe('Secreta-1');
  expect(avisos()).toEqual([DICHO]);
  // Los botones siguen en el pie, y volver a aplicar manda lo mismo y cierra.
  expect(
    document.querySelector('button[type="submit"][form]')?.closest('.overflow-y-auto'),
  ).toBeNull();
  acaba = 'bien';
  await enviar();
  expect(pedidos[1]).toEqual(pedidos[0]!);
  expect(cerrado).toBe(1);
  expect(avisos()).toEqual([]);
});

test('herramientas, que no tiene botones en el pie, también lo dice', async () => {
  abrir('herramientas');
  await pulsar(t('pdf.tools.compress.run'));
  expect(pedidos.map((p) => p.op)).toEqual(['comprimir']);
  expect(cerrado).toBe(0);
  expect(avisos()).toEqual([DICHO]);
});

test('decir que no a la pregunta de las firmas deja el diálogo como estaba, sin fallo', async () => {
  acaba = 'no';
  abrir('proteger');
  await escribir('input[type="password"]', 'Secreta-1');
  await enviar();
  expect(pedidos).toHaveLength(1);
  expect(cerrado).toBe(0);
  expect(campo('input[type="password"]').value).toBe('Secreta-1');
  expect(avisos()).toEqual([]);
});

test('otro diálogo no se abre con el fallo del anterior', async () => {
  abrir('proteger');
  await escribir('input[type="password"]', 'Secreta-1');
  await enviar();
  expect(avisos()).toHaveLength(1);
  abrir('organizar');
  expect(avisos()).toEqual([]);
});

test('mejorar escaneos manda lo elegido, y si no había nada que mejorar lo dice sin cerrarse', async () => {
  const elegir = (rotulo: string, valor: string): Promise<void> =>
    act(async () => {
      const c = [...document.querySelectorAll('label')]
        .find((l) => l.textContent?.startsWith(rotulo))!
        .querySelector('select')!;
      c.value = valor;
      c.dispatchEvent(new Event('change', { bubbles: true }));
    });
  abrir('herramientas');
  await pulsar(t('pdf.tools.scans'));
  expect(pedidos[0]).toEqual({
    op: 'escaneos',
    campos: { enderezar: '1', papel: '2', motas: '1' },
    sufijo: 'mejorado',
  });
  expect(cerrado).toBe(0);
  expect(avisos()).toEqual([DICHO]);

  await elegir('Blanquear el papel', '0');
  await elegir('Quitar las motas', '0');
  const boton = () =>
    [...document.querySelectorAll('button')].find(
      (b) => b.textContent?.trim() === t('pdf.tools.scans'),
    )!;
  expect(boton().disabled).toBe(false);
  // Sin nada que hacer no se pide.
  const enderezar = [...document.querySelectorAll('label')].find(
    (l) => l.textContent?.trim() === t('pdf.tools.scans.straighten'),
  );
  await act(async () => enderezar!.querySelector('input')!.click());
  expect(boton().disabled).toBe(true);
  await elegir('Quitar las motas', '3');
  await pulsar(t('pdf.tools.scans'));
  expect(pedidos[1]).toMatchObject({ campos: { papel: '0', motas: '3' } });
  expect(pedidos[1]!.campos).not.toHaveProperty('enderezar');
});

test('los tres avisos del texto reconocido y los escaneos tienen su frase', () => {
  const frase = (codigo: string) =>
    mensajeDeError(new ErrorPDF('en inglés', codigo, 422), t, 'pdf.error.apply');
  expect(frase('pdf_scans_none')).toBe(t('pdf.error.scansNone'));
  expect(frase('pdf_scans_fine')).toBe(t('pdf.error.scansFine'));
  expect(frase('pdf_ocr_changed')).toBe(t('pdf.error.ocr.changed'));
});
