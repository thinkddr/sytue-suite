/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * PEGAR EN LA PORTADA: qué se hace de lo copiado y qué se dice cuando no sirve.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, beforeEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import { docsT } from '../i18n';
import { AbrirPdf } from './Abrir';
import { deLoCopiado } from './portapapeles';

if (typeof document === 'undefined') GlobalRegistrator.register();

const t = docsT('es');
async function hasta(cond: () => boolean, ms = 2000): Promise<void> {
  const fin = Date.now() + ms;
  while (!cond() && Date.now() < fin) await new Promise((r) => setTimeout(r, 5));
  expect(cond()).toBe(true);
}

const fetchReal = globalThis.fetch;
const portapapelesReal = Object.getOwnPropertyDescriptor(navigator, 'clipboard');
let pedido: { url: string; cuerpo: unknown }[] = [];
let contesta: () => Response | Promise<Response>;
let host: HTMLElement;

beforeEach(() => {
  [pedido, contesta] = [
    [],
    () => Response.json({ path: '/PDF/portapapeles.pdf', incompleto: true }),
  ];
  globalThis.fetch = (async (url: string, init?: RequestInit) => {
    const cuerpo = typeof init?.body === 'string' ? JSON.parse(init.body) : init?.body;
    pedido.push({ url, cuerpo });
    return contesta();
  }) as unknown as typeof fetch;
  host = document.createElement('div');
  document.body.append(host);
  // Con sus efectos ya hechos: hasta entonces oye el «pegar» la portada de la prueba anterior.
  act(() => render(<AbrirPdf locale="es" />, host));
});
afterEach(() => {
  act(() => render(null, host));
  host.remove();
  globalThis.fetch = fetchReal;
  if (portapapelesReal) Object.defineProperty(navigator, 'clipboard', portapapelesReal);
});

const conPortapapeles = (clipboard: unknown): void =>
  void Object.defineProperty(navigator, 'clipboard', { value: clipboard, configurable: true });
const boton = (clave: Parameters<typeof t>[0]): HTMLButtonElement =>
  [...host.querySelectorAll('button')].find((b) => b.textContent === t(clave))!;
const dice = (clave: Parameters<typeof t>[0]): boolean => host.textContent.includes(t(clave));
const pegar = (texto: string, ficheros: File[], en: EventTarget = document.body): boolean => {
  const e = new Event('paste', { bubbles: true, cancelable: true });
  Object.assign(e, { clipboardData: { getData: () => texto, files: ficheros } });
  return en.dispatchEvent(e);
};
const foto = new File(['foto'], 'foto.png', { type: 'image/png' });

test('manda el texto, salvo que sea el nombre de lo copiado; un PDF, siempre', () => {
  const pdf = new File(['%PDF'], 'a.pdf', { type: 'application/pdf' });
  expect(deLoCopiado('1\t2', [foto])).toEqual({ texto: '1\t2' });
  expect(deLoCopiado('foto.png', [foto])).toEqual({ imagenes: [foto] });
  expect(deLoCopiado(' \n', [foto])).toEqual({ imagenes: [foto] });
  expect(deLoCopiado('a.pdf', [foto, pdf])).toEqual({ pdf });
  expect(deLoCopiado('', [new File(['x'], 'a.zip')])).toEqual({ imagenes: [] });
});

test('el botón lee el portapapeles, y dice qué letras no se han podido escribir', async () => {
  conPortapapeles({
    read: () =>
      Promise.resolve([
        {
          types: ['text/plain', 'image/png'],
          getType: () => Promise.resolve(new Blob(['Hola 🎉'])),
        },
      ]),
  });
  boton('pdf.open.clipboard').click();
  await hasta(() => dice('pdf.open.clipboardLetters'));
  expect(pedido).toEqual([
    { url: '/api/pdf-escanear', cuerpo: { texto: 'Hola 🎉', nombre: 'portapapeles' } },
  ]);
  const enlace = host.querySelector('a')!;
  expect(enlace.getAttribute('href')).toEndWith('/pdf?path=%2FPDF%2Fportapapeles.pdf');
  expect(boton('pdf.open.clipboard').disabled).toBe(false);
});

test('una imagen va como imagen', async () => {
  conPortapapeles({
    read: () =>
      Promise.resolve([
        { types: ['text/html', 'image/png'], getType: () => Promise.resolve(foto) },
      ]),
  });
  boton('pdf.open.clipboard').click();
  await hasta(() => pedido.length === 1);
  expect(pedido[0]!.cuerpo).toEqual({
    imagenes: [`data:image/png;base64,${btoa('foto')}`],
    nombre: 'portapapeles',
  });
});

test('dice por qué no se ha podido', async () => {
  conPortapapeles({ read: () => Promise.resolve([]) });
  boton('pdf.open.clipboard').click();
  await hasta(() => dice('pdf.open.clipboardEmpty'));
  conPortapapeles({ read: () => Promise.reject(new DOMException('', 'NotAllowedError')) });
  boton('pdf.open.clipboard').click();
  await hasta(() => dice('sheet.msg.clipboardDenied'));
  expect(pedido).toEqual([]);
  conPortapapeles({ readText: () => Promise.resolve('مرحبا') });
  contesta = () => Response.json({ error: 'pdf_letter_unavailable' }, { status: 400 });
  boton('pdf.open.clipboard').click();
  await hasta(() => dice('pdf.error.letterUnavailable'));
  contesta = () => Response.json({ error: 'scan_failed' }, { status: 400 });
  boton('pdf.open.clipboard').click();
  await hasta(() => dice('pdf.open.clipboardFailed'));
  expect(dice('pdf.error.letterUnavailable')).toBe(false);
});

test('Ctrl+V en la portada, pero no en un campo ni con un diálogo delante', async () => {
  const campo = document.createElement('input');
  const dialogo = document.createElement('div');
  dialogo.setAttribute('role', 'dialog');
  host.append(campo);
  expect(pegar('lo del campo', [], campo)).toBe(true);
  document.body.append(dialogo);
  pegar('lo del diálogo', []);
  dialogo.remove();
  let seguir = (): void => undefined;
  const enseguida = contesta;
  contesta = () => new Promise((r) => (seguir = () => r(enseguida())));
  expect(pegar('lo de la portada', [foto])).toBe(false);
  await hasta(() => boton('pdf.open.clipboard').disabled && pedido.length === 1);
  pegar('otra vez, sin esperar', []);
  seguir();
  await hasta(() => dice('pdf.open.clipboardLetters'));
  expect(pedido.map((p) => (p.cuerpo as { texto: string }).texto)).toEqual(['lo de la portada']);
  const pdf = new File(['%PDF'], 'mío.pdf', { type: 'application/pdf' });
  contesta = () => Response.json({ error: 'not_a_pdf' }, { status: 415 });
  pegar('mío.pdf', [pdf]);
  await hasta(() => dice('pdf.open.notPdf'));
  expect(pedido[1]).toEqual({ url: '/api/pdf-abrir?name=m%C3%ADo.pdf', cuerpo: pdf });
  expect(dice('pdf.open.clipboardLetters')).toBe(false);
});

test('con la bóveda, abrir, escanear y pegar suben cifrados a /PDF sin tocar el servidor', async () => {
  const subidos: { carpeta: string; nombre: string; tipo: string; bytes: string }[] = [];
  const destinos: string[] = [];
  let driveAbiertos = 0;
  let driveCerrados = 0;
  let motorApagados = 0;
  const creados: string[] = [];
  const carpetas = new Map<string, string>();
  const repositorio = {
    root: async () => ({ id: 'raiz' }),
    children: async (id: string) => ({
      folders:
        id === 'raiz' && carpetas.has('PDF') ? [{ id: carpetas.get('PDF')!, name: 'PDF' }] : [],
      files: id === 'carpeta-pdf' ? subidos.map((s, i) => ({ id: `f${i}`, name: s.nombre })) : [],
      next_cursor: '',
    }),
    createFolder: async (_parent: string, name: string) => {
      carpetas.set(name, 'carpeta-pdf');
      return { id: 'carpeta-pdf', name };
    },
    upload: async (carpeta: string, nombre: string, tipo: string, blob: Blob) => {
      subidos.push({ carpeta, nombre, tipo, bytes: await blob.text() });
      return { id: `id-${subidos.length}`, name: nombre };
    },
  };
  const abrirDrive = async (signal: AbortSignal) => {
    driveAbiertos++;
    return {
      repository: repositorio as never,
      signal,
      close: async () => {
        driveCerrados++;
      },
    } as never;
  };
  const crearMotor = async () =>
    ({
      crear: async (op: string, entradas: Uint8Array[]) => {
        creados.push(`${op}:${entradas.length}`);
        return {
          datos: new TextEncoder().encode(`%PDF-${op}`),
          letrasPerdidas: op === 'texto-a-pdf',
        };
      },
      apagar: () => {
        motorApagados++;
      },
    }) as never;

  act(() =>
    render(
      <AbrirPdf
        locale="es"
        boveda={{ actor: 'ana', tenant: 'acme', abrirDrive, crearMotor }}
        onAbrirRuta={(u) => destinos.push(u)}
      />,
      host,
    ),
  );

  // 1. Abrir un fichero que no es PDF falla sin abrir siquiera la bóveda ni llamar al servidor.
  const noPdf = new File(['hola'], 'falso.pdf', { type: 'application/pdf' });
  const entrada = host.querySelector<HTMLInputElement>('input[accept="application/pdf,.pdf"]')!;
  Object.defineProperty(entrada, 'files', { value: [noPdf], configurable: true });
  entrada.dispatchEvent(new Event('change', { bubbles: true }));
  await hasta(() => dice('pdf.open.notPdf'));
  expect([pedido.length, driveAbiertos]).toEqual([0, 0]);

  // 2. Abrir un PDF válido lo sube a /PDF en la bóveda.
  const valido = new File(['%PDF-1.7\n'], 'contrato.pdf', { type: 'application/pdf' });
  Object.defineProperty(entrada, 'files', { value: [valido], configurable: true });
  entrada.dispatchEvent(new Event('change', { bubbles: true }));
  await hasta(() => destinos.length === 1);
  expect(destinos[0]).toEndWith('/pdf?path=%2FPDF%2Fcontrato.pdf');
  expect(subidos[0]).toEqual({
    carpeta: 'carpeta-pdf',
    nombre: 'contrato.pdf',
    tipo: 'application/pdf',
    bytes: '%PDF-1.7\n',
  });

  // 3. Escanear fotos las convierte con el motor local y sube a /PDF.
  const camara = host.querySelector<HTMLInputElement>('input[accept="image/*"]')!;
  Object.defineProperty(camara, 'files', { value: [foto, foto], configurable: true });
  camara.dispatchEvent(new Event('change', { bubbles: true }));
  await hasta(() => destinos.length === 2);
  expect(destinos[1]).toEndWith(
    `/pdf?path=%2FPDF%2F${encodeURIComponent(t('pdf.open.scanName'))}.pdf`,
  );
  expect(creados).toEqual(['imagenes-a-pdf:2']);

  // 4. Pegar texto lo convierte con el motor local y muestra el aviso si faltan letras.
  pegar('Hola 🎉', []);
  await hasta(() => dice('pdf.open.clipboardLetters'));
  expect(creados).toEqual(['imagenes-a-pdf:2', 'texto-a-pdf:1']);
  // Cero peticiones al servidor, y todo cerrado al terminar.
  expect(pedido).toEqual([]);
  expect([driveAbiertos, driveCerrados, motorApagados]).toEqual([3, 3, 2]);
});
