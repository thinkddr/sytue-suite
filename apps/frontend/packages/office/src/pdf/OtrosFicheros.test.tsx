/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que «Organizar» junta con el abierto: lo escrito, lo pegado y el marcador de cada uno.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, beforeEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import { docsT } from '../i18n';
import type { Contenido } from './api';
import { FuenteContext, type FuentePdf } from './fuente';
import { Dialogos } from './Paneles';
import { hacerPdf, type Copiado } from './portapapeles';

if (typeof document === 'undefined') GlobalRegistrator.register();

const t = docsT('es');
const portapapelesReal = Object.getOwnPropertyDescriptor(navigator, 'clipboard');
let host: HTMLDivElement;
let pedidos: Record<string, unknown>[];
let copiados: Copiado[];
let hacer: (c: Copiado) => Promise<{ pdf: Blob; incompleto: boolean }>;

async function hasta(cond: () => boolean): Promise<void> {
  const fin = Date.now() + 3000;
  while (!cond() && Date.now() < fin) await act(() => new Promise((r) => setTimeout(r, 5)));
  expect(cond()).toBe(true);
}

beforeEach(() => {
  [pedidos, copiados] = [[], []];
  hacer = async (c) => ({ pdf: c.pdf ?? new Blob(['%PDF-hecho']), incompleto: false });
  host = document.createElement('div');
  document.body.append(host);
  const contenido = { paginas: [{ numero: 1, ancho: 600, alto: 800, rotacion: 0 }], total: 1 };
  act(() =>
    render(
      <FuenteContext.Provider
        value={{ hacerPdf: (c: Copiado) => (copiados.push(c), hacer(c)) } as unknown as FuentePdf}
      >
        <Dialogos
          dialogo="organizar"
          t={t}
          contenido={contenido as unknown as Contenido}
          path="/Casos/Acta 1.2.pdf"
          clave=""
          onAplicar={(cuerpo) => (pedidos.push(cuerpo), Promise.resolve(true))}
          onCerrar={() => undefined}
          trabajando={false}
          svgs={{}}
          onRestaurada={() => undefined}
          paginaActual={1}
        />
      </FuenteContext.Provider>,
      host,
    ),
  );
});
afterEach(() => {
  act(() => render(null, host));
  document.body.innerHTML = '';
  if (portapapelesReal) Object.defineProperty(navigator, 'clipboard', portapapelesReal);
});

const dice = (clave: Parameters<typeof t>[0]): boolean =>
  document.body.textContent.includes(t(clave));
const area = (): HTMLTextAreaElement => document.querySelector('textarea')!;
/** Los campos de los marcadores: el fichero de cada uno y lo que pone. */
const campos = (): HTMLInputElement[] =>
  [...document.querySelectorAll('fieldset label input')].filter(
    (c): c is HTMLInputElement =>
      (c as HTMLInputElement).placeholder === t('pdf.combine.noBookmark'),
  );
const marcadores = (): string[] =>
  campos().map((c) => `${c.closest('label')!.textContent}=${c.value}`);
const escribir = (c: HTMLInputElement | HTMLTextAreaElement, valor: string): void =>
  void act(() => {
    c.value = valor;
    c.dispatchEvent(new Event('input', { bubbles: true }));
  });
const elegir = (op: 'combinar' | 'insertar' | 'reemplazar'): void =>
  void act(() => {
    const radio = [...document.querySelectorAll<HTMLInputElement>('input[type=radio]')].find(
      (r) => r.closest('label')!.textContent === t(`pdf.op.${op}`),
    )!;
    radio.checked = true;
    radio.dispatchEvent(new Event('change', { bubbles: true }));
  });
const aplicar = async (): Promise<Record<string, unknown>> => {
  const antes = pedidos.length;
  act(() => {
    document
      .querySelector('form')!
      .dispatchEvent(new Event('submit', { bubbles: true, cancelable: true }));
  });
  await hasta(() => pedidos.length > antes);
  return pedidos.at(-1)!;
};
const pegar = (texto: string, ficheros: File[], en: EventTarget = document.body): boolean => {
  const e = new Event('paste', { bubbles: true, cancelable: true });
  Object.assign(e, { clipboardData: { getData: () => texto, files: ficheros } });
  let sigue = true;
  act(() => void (sigue = en.dispatchEvent(e)));
  return sigue;
};
const foto = new File(['foto'], 'image.png', { type: 'image/png' });

test('cada fichero entra con el marcador que se le ponga, o sin él', async () => {
  elegir('combinar');
  expect(campos()).toEqual([]); // sin ningún otro no hay nada que combinar
  escribir(area(), '/Anexos/Plano norte.PDF\n\n /Fotos/recibo.jpg ');
  expect(marcadores()).toEqual([
    'Acta 1.2.pdf=Acta 1.2',
    'Plano norte.PDF=Plano norte',
    'recibo.jpg=recibo',
  ]);
  escribir(campos()[1]!, 'Plano');
  escribir(campos()[2]!, '');
  // Mover una línea se lleva su marcador.
  escribir(area(), '/Fotos/recibo.jpg\n/Anexos/Plano norte.PDF');
  expect(marcadores().slice(1)).toEqual(['recibo.jpg=', 'Plano norte.PDF=Plano']);
  expect(await aplicar()).toMatchObject({
    op: 'paginas',
    campos: { op: 'combinar' },
    rutas: ['/Fotos/recibo.jpg', '/Anexos/Plano norte.PDF'],
    marcadores: ['Acta 1.2', '', 'Plano'],
  });
});

test('lo del portapapeles es un fichero más, donde se deje', async () => {
  Object.defineProperty(navigator, 'clipboard', {
    value: { readText: () => Promise.resolve('Hola') },
    configurable: true,
  });
  elegir('combinar');
  escribir(area(), '/b.pdf');
  const boton = [...document.querySelectorAll('button')].find(
    (b) => b.textContent === t('pdf.open.clipboard'),
  )!;
  act(() => boton.click());
  await hasta(() => area().value === '/b.pdf\nportapapeles');
  // Otro con el mismo nombre lleva su número, y un PDF copiado se queda con el suyo.
  expect(pegar('', [foto])).toBe(false);
  await hasta(() => area().value.endsWith('\nportapapeles 2'));
  const pdf = new File(['%PDF-copiado'], 'suelto.pdf', { type: 'application/pdf' });
  expect(pegar('suelto.pdf', [pdf], area())).toBe(false);
  await hasta(() => area().value.endsWith('\nsuelto.pdf'));
  expect(copiados).toEqual([{ texto: 'Hola' }, { imagenes: [foto] }, { pdf }]);

  escribir(area(), 'suelto.pdf\n/b.pdf\nportapapeles 2');
  const cuerpo = await aplicar();
  expect(cuerpo.rutas).toEqual([
    { pdf: btoa('%PDF-copiado') },
    '/b.pdf',
    { pdf: btoa('%PDF-hecho') },
  ]);
  expect(cuerpo.marcadores).toEqual(['Acta 1.2', 'suelto', 'b', 'portapapeles 2']);
});

test('un texto se pega donde se está escribiendo; en otra parte es un fichero', async () => {
  // Mientras no se junta con otros, nada de esto.
  expect(pegar('Hola', [])).toBe(true);
  elegir('reemplazar');
  expect(pegar('/b.pdf', [], area())).toBe(true);
  expect(copiados).toEqual([]);
  expect(pegar('Hola', [])).toBe(false);
  await hasta(() => area().value === 'portapapeles');
  // Los marcadores son de combinar.
  expect(campos()).toEqual([]);
  const cuerpo = await aplicar();
  expect(cuerpo.rutas).toEqual([{ pdf: btoa('%PDF-hecho') }]);
  expect(cuerpo).not.toHaveProperty('marcadores');
});

test('dice qué letras faltan, y por qué no se ha podido pegar', async () => {
  elegir('combinar');
  hacer = async () => ({ pdf: new Blob(['%PDF']), incompleto: true });
  pegar('Hola 🎉', []);
  pegar('Hola', []); // hasta que acabe el primero, no hace nada
  await hasta(() => dice('pdf.open.clipboardLetters'));
  expect(area().value).toBe('portapapeles');
  expect(copiados.length).toBe(1);
  hacer = () => Promise.reject(new Error('vacio'));
  pegar('', []);
  await hasta(() => dice('pdf.open.clipboardEmpty'));
  expect(dice('pdf.open.clipboardLetters')).toBe(false);
  hacer = () => Promise.reject(new DOMException('no', 'NotAllowedError'));
  pegar('x', []);
  await hasta(() => dice('sheet.msg.clipboardDenied'));
  expect(area().value).toBe('portapapeles');
  hacer = async () => ({ pdf: new Blob(['%PDF']), incompleto: false });
  pegar('x', []);
  await hasta(() => area().value === 'portapapeles\nportapapeles 2');
  expect(dice('sheet.msg.clipboardDenied')).toBe(false);
});

test('de lo copiado hace un PDF el servidor, y un PDF ya lo es', async () => {
  const real = globalThis.fetch;
  const pedido: unknown[] = [];
  globalThis.fetch = (async (_: unknown, o?: RequestInit) => {
    pedido.push(JSON.parse(o!.body as string));
    return new Response('%PDF-hecho', { headers: { 'x-sytue-letras-perdidas': 'true' } });
  }) as typeof fetch;
  try {
    const pdf = new File(['%PDF'], 'a.pdf', { type: 'application/pdf' });
    expect(await hacerPdf({ pdf })).toEqual({ pdf, incompleto: false });
    const hecho = await hacerPdf({ texto: 'Hola 🎉' });
    expect([await hecho.pdf.text(), hecho.incompleto]).toEqual(['%PDF-hecho', true]);
    expect(pedido).toEqual([{ texto: 'Hola 🎉', suelto: true }]);
  } finally {
    globalThis.fetch = real;
  }
});
