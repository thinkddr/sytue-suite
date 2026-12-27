/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * EL ESTUDIO DE UN PDF DE LA BÓVEDA (ADR 0086): `/pdf?path=` con el Drive en la bóveda
 * abre el fichero de la bóveda descifrado EN MEMORIA, para verlo, editarlo y firmarlo en
 * el dispositivo, con el repositorio de verdad (`PrivateDriveRepository`) sobre el
 * almacén sintético de sus pruebas. Lo que se fija: que la bóveda no se abre sola ni el
 * motor se carga antes de abrir; que lo que necesita al servicio sale apagado y
 * explicado; que las páginas las dibuja el motor del dispositivo en el lienzo del
 * estudio; que anotar, rellenar y organizar dejan versión nueva o fichero nuevo CIFRADOS
 * en la bóveda; que ningún cuerpo de ninguna petición lleva el PDF (ni al firmar con
 * sello, donde al BFF solo le llega la huella de 32 bytes); que al almacén solo le llega
 * texto cifrado; y que sin motor se cae al visor del navegador.
 *
 * El motor aquí es uno FALSO (`motorFalso`): el de verdad es Go compilado a wasm y tiene
 * sus pruebas en `apps/nucleo/pdf/device_session_test.go`; lo que se prueba aquí es el
 * estudio que lo usa.
 */
import { readFileSync } from 'node:fs';
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, beforeEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import { translate } from '@sytue/i18n';
import { confirmarEnEditor, DialogosDelEditor } from '@sytue/ui';
import type { PrivateDriveRepository } from '@sytue/offline/matrix';
import type { DiarioDeDrive } from '@sytue/offline/vault/drive';
import { privateDriveWriteFixture } from '../../../offline/src/matrix/private-drive-fixture.js';
import { docsT } from '../i18n';
import {
  cadenaOctetos,
  conjunto,
  contexto,
  enteroDER,
  nulo,
  oidDER,
  secuencia,
  tlv,
} from './dispositivo/der';
import { OID_SELLO } from './dispositivo/sello';
import { verificarFirmas } from './dispositivo/pades';
import { DocumentoPdf } from './dispositivo/pdfObjetos';
import type { EdicionLocal, MotorPdf } from './dispositivo/motorPdf';
import { ErrorPDF, type Contenido } from './api';

import { EstudioBoveda, EstudioPdf, type CrearMotor } from './EstudioBoveda';
import { DialogoFirmar, FirmarEnDispositivo } from './FirmarEnDispositivo';

if (typeof document === 'undefined') GlobalRegistrator.register();

const t = docsT('es');
const CORPUS = new URL('../../../../../nucleo/pdf/testdata/pdf/', import.meta.url);
const P12 = new URL('../../../../../../apps/nucleo/pkcs12/testdata/', import.meta.url);
const leer = async (base: URL, nombre: string) =>
  new Uint8Array(await Bun.file(new URL(nombre, base)).arrayBuffer());
const latin1 = (b: Uint8Array) => Array.from(b, (c) => String.fromCharCode(c)).join('');
const tick = (ms = 0): Promise<void> => new Promise((r) => setTimeout(r, ms));
async function hasta(cond: () => boolean, ms = 4000): Promise<void> {
  const fin = Date.now() + ms;
  while (!cond()) {
    if (Date.now() > fin) throw new Error(`no llega: ${cond}`);
    await act(() => tick(5));
  }
}

/** Las dos páginas en el lienzo; las miniaturas llevan el mismo dibujo. */
const dibujadas = () =>
  host.querySelectorAll('[data-herramienta] [data-pagina-motor]').length === 2;

/** Un token RFC 3161 que sella `huella` (la autoridad de prueba del BFF). */
function token(huella: Uint8Array): Uint8Array {
  const info = secuencia(
    enteroDER(1),
    oidDER('1.2.3.4.1'),
    secuencia(secuencia(oidDER(OID_SELLO.sha256), nulo()), cadenaOctetos(huella)),
    enteroDER(9),
    tlv(
      0x18,
      Uint8Array.from('20261123100030Z', (c) => c.charCodeAt(0)),
    ),
  );
  return secuencia(
    oidDER(OID_SELLO.firmado),
    tlv(
      contexto(0),
      secuencia(
        enteroDER(3),
        conjunto(),
        secuencia(oidDER(OID_SELLO.tstInfo), tlv(contexto(0), cadenaOctetos(info))),
        conjunto(),
      ),
    ),
  );
}

const fetchOriginal = globalThis.fetch;
// happy-dom no carga páginas en un iframe y lo dice por consola: el visor del navegador
// no es lo que se prueba aquí (se mira su `src`).
const errorOriginal = console.error;
/** Todo lo que el navegador mandó por la red, para comprobar que no viaja el PDF. */
let enviado: { url: string; cuerpo: string }[] = [];

/** El cuerpo de una petición, sea del tipo que sea, en latin1 (para buscar `%PDF`). */
async function cuerpoDe(body: BodyInit | null | undefined): Promise<string> {
  if (body === undefined || body === null) return '';
  if (typeof body === 'string') return body;
  return latin1(new Uint8Array(await new Response(body).arrayBuffer()));
}

/** Lo que el motor falso «protegió»: pide su contraseña (`abre-me`) para abrirlo. */
const MARCA_PROTEGIDO = /\n%proteger \{[^\n]*"op":"proteger"[^\n]*\n/g;
const protegido = (b: Uint8Array) => new RegExp(MARCA_PROTEGIDO.source).test(latin1(b));
const deLatin1 = (s: string) => Uint8Array.from(s, (c) => c.charCodeAt(0));
/**
 * Lo que el motor falso trata como cifrado PARA un certificado (Adobe.PubSec): pide el
 * certificado y se abre con la ficha que da `certificado` con la contraseña `secreta`.
 */
const MARCA_CERTIFICADO = '\n%cifrado-para-certificado\n';
const FICHA = 'certificado:ficha-de-prueba';
const paraCertificado = (b: Uint8Array) => latin1(b).includes(MARCA_CERTIFICADO);

/**
 * Un motor FALSO con el contrato de `MotorPdf`: lee las páginas con el lector del
 * firmador (`DocumentoPdf`), dibuja un SVG por página y «edita» añadiendo al final un
 * comentario con la operación y sus campos, para poder comprobar qué llegó a la bóveda.
 * Lo «protegido» pide su contraseña al abrir, y «desproteger» le quita la marca.
 */
function motorFalso(registro: { abierto: number; llamadas: string[] }): CrearMotor {
  return async () => {
    const docs = new Map<string, Uint8Array>();
    let n = 0;
    const editar = (doc: string, que: string, campos: Record<string, string>): EdicionLocal => {
      registro.llamadas.push(`${que} ${JSON.stringify(campos)}`);
      const marca = new TextEncoder().encode(`\n%${que} ${JSON.stringify(campos)}\n`);
      const antes = docs.get(doc)!;
      const datos = new Uint8Array(antes.length + marca.length);
      datos.set(antes);
      datos.set(marca, antes.length);
      return { datos, tipo: 'application/pdf' };
    };
    const motor: MotorPdf = {
      async abrir(pdf, clave) {
        if (protegido(pdf) && clave !== 'abre-me')
          throw new ErrorPDF('pdf_password_required', 'pdf_password_required');
        if (paraCertificado(pdf) && clave !== FICHA)
          throw new ErrorPDF('pdf_certificate_required', 'pdf_certificate_required');
        registro.abierto++;
        const doc = `f${++n}`;
        docs.set(doc, pdf.slice());
        const paginas = await (await DocumentoPdf.abrir(pdf)).paginas();
        const relleno = /%formulario \{[^\n]*"valores":"(\{[^\n]*\})"/.exec(latin1(pdf));
        const valor = relleno
          ? ((JSON.parse(JSON.parse(`"${relleno[1]}"`) as string) as Record<string, string>)
              .nombre ?? '')
          : '';
        const contenido = {
          paginas: paginas.map((p, i) => ({
            numero: i + 1,
            ancho: p.caja[2] - p.caja[0],
            alto: p.caja[3] - p.caja[1],
            rotacion: 0,
            caja: p.caja,
          })),
          total: paginas.length,
          indice: [],
          enlaces: [],
          adjuntos: [],
          anotaciones: [],
          campos: [
            {
              nombre: 'nombre',
              tipo: 'texto',
              valor,
              pagina: 0,
              rect: [10, 10, 100, 30],
              obligatorio: false,
              solo_lectura: false,
            },
          ],
          firmas: [],
          cifrado: protegido(pdf),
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
        } as unknown as Contenido;
        return { doc, contenido };
      },
      async certificado(pdf, pkcs12, clavePkcs12) {
        registro.llamadas.push(`certificado ${pkcs12.length}`);
        if (!paraCertificado(pdf))
          throw new ErrorPDF('pdf_not_certificate_encrypted', 'pdf_not_certificate_encrypted');
        if (clavePkcs12 !== 'secreta')
          throw new ErrorPDF('pdf_certificate_password', 'pdf_certificate_password');
        return FICHA;
      },
      firma: () => Promise.reject(new Error('aquí no se dibuja')),
      async render(_doc, paginas, _escala, { anotaciones, lineas } = {}) {
        const como = [anotaciones, lineas].filter(Boolean).join(' ');
        if (como) registro.llamadas.push(`render ${paginas} ${como}`);
        const [a, b] = paginas.split('-').map(Number);
        const out: Record<number, string> = {};
        for (let i = a!; i <= (b ?? a)!; i++)
          out[i] =
            `<svg xmlns="http://www.w3.org/2000/svg" data-pagina-motor="${i}"><text>página ${i}</text></svg>`;
        return out;
      },
      anotar: async (doc, campos) => editar(doc, 'anotar', campos),
      formulario: async (doc, campos) => editar(doc, 'formulario', campos),
      crear: async (op) => ({
        datos: new TextEncoder().encode(`%PDF ${op}`),
        tipo: 'application/pdf',
      }),
      hoja: async (doc, campos) => editar(doc, 'hoja', campos),
      paginas: async (ds, campos) => editar(ds[0]!, `paginas-${ds.length}`, campos),
      async herramienta(doc, campos) {
        if (campos.op === 'comprobar-archivo') {
          const problemas = [
            { codigo: 'fuenteSinIncrustar', detalle: 'Arial', bloqueante: true, arreglable: true },
            { codigo: 'sinEstructura', bloqueante: true },
          ];
          const informe = { cumple_pdfa: false, se_puede: true, cumple_pdfua: false, problemas };
          return {
            datos: new TextEncoder().encode(JSON.stringify(informe)),
            tipo: 'application/json',
          };
        }
        return {
          ...editar(doc, 'herramienta', campos),
          ...(campos.op === 'escaneos'
            ? { escaneos: { enderezadas: '1', limpias: '1-2' }, letrasComoTexto: 3 }
            : { conColor: '2' }),
        };
      },
      async proteger(doc, campos) {
        if (campos.op !== 'desproteger') return editar(doc, 'proteger', campos);
        registro.llamadas.push(`desproteger ${doc}`);
        return {
          datos: deLatin1(latin1(docs.get(doc)!).replace(MARCA_PROTEGIDO, '\n')),
          tipo: 'application/pdf',
        };
      },
      async editar(doc, campos) {
        if (campos.op === 'acciones') {
          const acciones = latin1(docs.get(doc)!).includes('quitar-acciones')
            ? []
            : [{ id: 'c1', tipo: 'JavaScript', donde: 'documento', evento: 'abrir', pagina: -1 }];
          const lista = { acciones, total: acciones.length, saltos: 0 };
          return { datos: new TextEncoder().encode(JSON.stringify(lista)), tipo: '' };
        }
        if (campos.op !== 'analizar') return editar(doc, 'editar', campos);
        const vacio = { fragmentos: [], num_imagenes: 0, capas: [], avisos: [] };
        return { datos: new TextEncoder().encode(JSON.stringify(vacio)), tipo: 'application/json' };
      },
      async comparar(a, b, campos) {
        registro.llamadas.push(`comparar ${a} ${b} ${JSON.stringify(campos)}`);
        const sitios = [{ pagina: 1, zonas: [[10, 700, 60, 712]] }];
        return {
          paginas_a: 2,
          paginas_b: 2,
          filas: [
            { a: 1, b: 1, cambios: 1 },
            { a: 2, b: 2 },
          ],
          cambios: [
            {
              tipo: 'texto',
              hace: 'cambiado',
              a: { texto: 'precio viejo', sitios },
              b: { texto: 'precio nuevo', sitios },
            },
          ],
          iguales: false,
        };
      },
      async texto(doc) {
        registro.llamadas.push(`texto ${doc}`);
        return { paginas: [[{ texto: 'Acta de la reunión', x: 10, y: 700, tamano: 12 }], []] };
      },
      verificar: async () => ({ firmas: [], anclas: false }),
      adjunto: async () => new Uint8Array(),
      multimedia: async () => new Uint8Array(),
      cerrar: async (doc) => {
        docs.delete(doc);
      },
      apagar: () => undefined,
    };
    return motor;
  };
}
let selloConfigurado = true;
let estadoDrive: Record<string, unknown> | null = null;
let host: HTMLElement;

beforeEach(() => {
  console.error = (...x: unknown[]) => {
    if (!String(x[0]).includes('Iframe page loading is disabled')) errorOriginal(...x);
  };
  enviado = [];
  selloConfigurado = true;
  estadoDrive = null;
  globalThis.fetch = (async (input: RequestInfo | URL, init?: RequestInit) => {
    const url = typeof input === 'string' ? input : input.toString();
    enviado.push({ url, cuerpo: await cuerpoDe(init?.body) });
    if (url.includes('/api/drive-cifrado/') && url.includes('/migration'))
      return estadoDrive ? Response.json(estadoDrive) : new Response('', { status: 404 });
    if (url === '/api/pdf-sello' && init?.method === 'POST') {
      const { resumen } = JSON.parse(String(init.body)) as { resumen: string };
      const huella = Uint8Array.from(atob(resumen), (c) => c.charCodeAt(0));
      return Response.json({ token: btoa(String.fromCharCode(...token(huella))) });
    }
    if (url === '/api/pdf-sello')
      return selloConfigurado
        ? Response.json({ disponible: true, autoridad: 'tsa.example' })
        : Response.json({ disponible: false, autoridad: '' });
    if (url === '/docs/api/ai') return Response.json({ text: 'Trata de una reunión.' });
    // El estudio del servidor: que se note si se monta.
    return new Promise<Response>(() => undefined);
  }) as typeof fetch;
  host = document.createElement('div');
  document.body.appendChild(host);
});

afterEach(() => {
  act(() => render(null, host));
  host.remove();
  document.body.innerHTML = '';
  globalThis.fetch = fetchOriginal;
  console.error = errorOriginal;
});

const boton = (nombre: string) =>
  [...document.querySelectorAll('button')].find((b) => b.textContent?.trim() === nombre);
/** Un botón que NO es una pestaña de la cinta («Firmar» es las dos cosas). */
const botonDeAccion = (nombre: string) =>
  [...document.querySelectorAll('button')].find(
    (b) => b.textContent?.trim() === nombre && b.getAttribute('role') !== 'tab',
  );
/** Una pestaña (de la cinta o del panel) por cómo empieza su rótulo: llevan contador. */
const pestana = (texto: string) =>
  [...document.querySelectorAll<HTMLButtonElement>('[role="tab"]')].find((b) =>
    b.textContent?.trim().startsWith(texto),
  )!;

/** El control de un rótulo, por su `for`. */
function control<T extends HTMLElement>(rotulo: string): T {
  const label = [...document.querySelectorAll('label')].find((l) =>
    l.textContent?.startsWith(rotulo),
  )!;
  return document.getElementById(label.htmlFor) as T;
}

/** Un diario de Drive sin nada pendiente: lo que deja la reanudación de abrir. */
const diarioVacio = (): DiarioDeDrive => ({
  pendientes: [],
  uploadFailed: false,
  events: new EventTarget(),
  resume: () => Promise.resolve(),
});

/** Una bóveda de verdad con `/Contratos/Acta.pdf`. */
async function bovedaConActa(diario: DiarioDeDrive = diarioVacio()) {
  const f = await privateDriveWriteFixture();
  const repositorio: PrivateDriveRepository = f.open();
  await repositorio.initialize(f.state);
  const raiz = String((await repositorio.root()).id);
  const carpeta = String((await repositorio.createFolder(raiz, 'Contratos')).id);
  const pdf = await leer(CORPUS, 'sin-firmas.pdf');
  await repositorio.upload(
    carpeta,
    'Acta.pdf',
    'application/pdf',
    new Blob([pdf], { type: 'application/pdf' }),
  );
  let abierta = 0;
  // Cada apertura con su vida, como la puerta de verdad: cerrar un estudio no corta otro.
  const abrirDrive = async () => {
    abierta++;
    const vida = new AbortController();
    return {
      repository: repositorio,
      signal: vida.signal,
      diario,
      reanudado: Promise.resolve(),
      close: async () => vida.abort(),
    };
  };

  return { f, repositorio, carpeta, pdf, abrirDrive, abiertas: () => abierta };
}

test('con el Drive en la bóveda, /pdf?path= es el estudio de la bóveda (y si no, el de siempre)', async () => {
  const { privateDriveWriteFixture: fixture } =
    await import('../../../offline/src/matrix/private-drive-fixture.js');
  const f = await fixture();
  try {
    estadoDrive = f.state as unknown as Record<string, unknown>;
    act(() => {
      render(
        <EstudioPdf
          path="/Contratos/Acta.pdf"
          locale="es"
          autor="Ana"
          actor="owner"
          tenant="acme"
        />,
        host,
      );
    });
    await hasta(() => host.querySelector('[data-estudio-boveda]') !== null);
    expect(host.textContent).toContain(t('pdf.vault.help'));
    // La bóveda no se abre sola.
    expect(boton(t('pdf.device.open'))).toBeDefined();
    // Lo que necesita al servicio, apagado y explicado.
    expect(host.textContent).toContain(t('pdf.vault.serverOnly'));
    const apagados = [...host.querySelectorAll('[data-solo-servidor] button')];
    expect(apagados.map((b) => b.textContent)).toContain(t('pdf.menu.requestSignature'));
    expect(apagados.every((b) => (b as HTMLButtonElement).disabled)).toBe(true);
    // Nada pidió el PDF al servidor.
    expect(enviado.some((e) => e.url.startsWith('/api/pdf') && e.url !== '/api/pdf-sello')).toBe(
      false,
    );
  } finally {
    await f.close();
  }

  act(() => render(null, host));
  estadoDrive = null;
  act(() => {
    render(
      <EstudioPdf path="/PDF/Contrato.pdf" locale="es" autor="Ana" actor="owner" tenant="acme" />,
      host,
    );
  });
  await hasta(() => enviado.some((e) => e.url.includes('/api/pdf') && !e.url.includes('sello')));
  expect(host.querySelector('[data-estudio-boveda]')).toBeNull();
});

test('abre el PDF de la bóveda en memoria, lo dibuja el motor del dispositivo, lo firma con sello y nada en claro sale', async () => {
  const { f, repositorio, pdf, abrirDrive, abiertas } = await bovedaConActa();
  const motor = { abierto: 0, llamadas: [] as string[] };
  let motores = 0;
  const crear = motorFalso(motor);
  try {
    act(() => {
      render(
        <EstudioBoveda
          path="/Contratos/Acta.pdf"
          locale="es"
          actor="owner"
          tenant="acme"
          abrirDrive={abrirDrive}
          crearMotor={(signal) => {
            motores++;
            return crear(signal);
          }}
        />,
        host,
      );
    });
    await act(() => tick(10));
    // Ni la bóveda ni el motor se abren solos.
    expect(abiertas()).toBe(0);
    expect(motores).toBe(0);
    act(() => boton(t('pdf.device.open'))!.click());
    // Las dos páginas, dibujadas por el motor en el lienzo del estudio (no un iframe).
    await hasta(dibujadas);
    expect(motores).toBe(1);
    expect(host.querySelector('[data-lienzo-boveda]')).not.toBeNull();
    expect(host.querySelector('[data-visor-boveda]')).toBeNull();
    expect(host.querySelector('[data-pagina="2"] [data-pagina-motor="2"]')).not.toBeNull();
    // Lo que aquí no se hace, apagado y con su motivo en la cinta.
    act(() => pestana(t('pdf.menu.sign')).click());
    const pedir = boton(t('pdf.menu.requestSignature'))!;
    expect(pedir.disabled).toBe(true);
    expect(pedir.getAttribute('title')).toBe(t('pdf.vault.unavailable'));
    act(() => pestana(t('pdf.menu.organize')).click());
    const descarga = [...host.querySelectorAll('a')].find(
      (a) => a.textContent === t('pdf.menu.download'),
    )!;
    expect(descarga.getAttribute('download')).toBe('Acta.pdf');
    expect(descarga.getAttribute('href')).toStartWith('blob:');

    // Firmar (la cinta abre el diálogo del dispositivo): dice ANTES que habrá sello y
    // de quién, y ofrece certificar.
    act(() => pestana(t('pdf.menu.sign')).click());
    await act(async () => {
      botonDeAccion(t('pdf.menu.sign'))!.click();
      await tick(10);
    });
    await hasta(() => document.querySelector('[data-sello="si"]') !== null);
    expect(document.querySelector('[data-certificar]')).not.toBeNull();
    expect(document.querySelector('[data-firma-protegido]')).toBeNull();
    expect(document.body.textContent).toContain(
      t('pdf.device.stamp.on', { authority: 'tsa.example' }),
    );
    // El `.p12`, su contraseña y un recuadro visible en la página 2.
    const fichero = control<HTMLInputElement>(t('pdf.dialog.firmar.p12'));
    const p12 = await leer(P12, 'moderno.p12');
    Object.defineProperty(fichero, 'files', {
      value: [new File([p12], 'yo.p12', { type: 'application/x-pkcs12' })],
    });
    await act(async () => {
      fichero.dispatchEvent(new Event('change', { bubbles: true }));
      await tick(20);
    });
    const clave = control<HTMLInputElement>(t('pdf.dialog.firmar.p12Clave'));
    act(() => {
      clave.value = 'secreta';
      clave.dispatchEvent(new Event('input', { bubbles: true }));
    });
    act(() => boton(t('pdf.device.appearance.visible'))!.click());
    expect(document.querySelector('[data-firma-visible]')).not.toBeNull();
    const pagina = control<HTMLInputElement>(t('pdf.dialog.firmar.page'));
    expect(pagina.getAttribute('max')).toBe('2');
    act(() => {
      pagina.value = '2';
      pagina.dispatchEvent(new Event('input', { bubbles: true }));
    });
    const firmar = [...document.querySelectorAll('button')].filter(
      (b) => b.textContent?.trim() === t('pdf.device.sign'),
    );
    act(() => firmar[firmar.length - 1]!.click());
    await hasta(() => (document.body.textContent ?? '').includes(t('pdf.vault.openSigned')));
    expect(document.body.textContent).toContain(
      t('pdf.device.signedStamped', { name: 'Acta (firmado).pdf' }),
    );
    const abrirFirmado = [...host.querySelectorAll('a')].find(
      (a) => a.textContent === t('pdf.vault.openSigned'),
    )!;
    expect(decodeURIComponent(abrirFirmado.getAttribute('href') ?? '')).toContain(
      '/pdf?path=/Contratos/Acta (firmado).pdf',
    );

    // Al BFF del sello solo le llegó {resumen} de 32 bytes; a nadie, el PDF.
    const sellos = enviado.filter((e) => e.url === '/api/pdf-sello' && e.cuerpo);
    expect(sellos).toHaveLength(1);
    const cuerpo = JSON.parse(sellos[0]!.cuerpo) as Record<string, string>;
    expect(Object.keys(cuerpo)).toEqual(['resumen']);
    expect(atob(cuerpo.resumen!)).toHaveLength(32);
    for (const e of enviado) expect(e.cuerpo).not.toContain('%PDF');

    // El firmado está en la bóveda, verifica, es visible y lleva el sello.
    const { files } = await repositorio.children(
      String((await repositorio.children(String((await repositorio.root()).id))).folders[0]!.id),
    );
    const firmado = files.find((x) => x.name === 'Acta (firmado).pdf')!;
    const { collectPrivateDriveFile } = await import('@sytue/offline/vault/drive');
    const blob = await collectPrivateDriveFile({
      size: firmado.size_bytes,
      maximum: 1 << 24,
      type: 'application/pdf',
      run: (sink) => repositorio.download(String(firmado.id), sink),
    });
    const bytes = new Uint8Array(await blob.arrayBuffer());
    expect(bytes.subarray(0, pdf.length)).toEqual(pdf);
    const [v] = await verificarFirmas(bytes);
    expect(v).toMatchObject({ integra: true, cubreTodo: true });
    expect(v!.sello?.cubreFirma).toBe(true);
    expect(latin1(bytes)).toContain('(Firmado por EMPRESA DE PRUEBAS SL) Tj');
    expect(latin1(bytes)).not.toContain('/Subtype /Stamp');

    // Al almacén (el servidor) solo le llega texto cifrado.
    const enClaro = ['%PDF-', 'ETSI.CAdES', 'EMPRESA DE PRUEBAS', 'Acta (firmado)', 'Firmado por'];
    expect(f.blobs.size).toBeGreaterThan(0);
    for (const cifrado of f.blobs.values())
      for (const x of enClaro) expect(latin1(cifrado)).not.toContain(x);
    for (const registro of f.records.values())
      for (const x of enClaro) expect(JSON.stringify(registro)).not.toContain(x);
  } finally {
    await repositorio.close();
    await f.close();
  }
}, 30_000);

test('en la portada, la pregunta sale en su cuadro y no en el del navegador', async () => {
  act(() => render(<FirmarEnDispositivo t={t} locale="es" actor="owner" tenant="acme" />, host));
  await act(() => tick(20));
  let dicho: boolean | null = null;
  act(
    () =>
      void confirmarEnEditor({ mensaje: '¿Seguro?', confirmLabel: 'Sí' }).then((v) => (dicho = v)),
  );
  await hasta(() => (document.body.textContent ?? '').includes('¿Seguro?'));
  act(() => boton('Sí')!.click());
  await hasta(() => dicho === true);
  act(() => render(null, host));
});

test('en varias páginas firma una vez, y repetirlo sobre un documento firmado se pregunta antes', async () => {
  selloConfigurado = false;
  const idioma = document.documentElement.lang;
  document.documentElement.lang = 'es';
  const { f, repositorio, carpeta } = await bovedaConActa();
  const { collectPrivateDriveFile } = await import('@sytue/offline/vault/drive');
  const fila = async (nombre: string) =>
    (await repositorio.children(carpeta)).files.find((x) => x.name === nombre);
  const bytes = async (nombre: string) => {
    const una = (await fila(nombre))!;
    const blob = await collectPrivateDriveFile({
      size: una.size_bytes,
      maximum: 1 << 24,
      type: 'application/pdf',
      run: (sink) => repositorio.download(String(una.id), sink),
    });
    return new Uint8Array(await blob.arrayBuffer());
  };
  const firmar = () => boton(t('pdf.device.sign'))!;
  const paginas = () => document.querySelector<HTMLInputElement>('input[placeholder="1,3,5-8"]');
  const escribir = (el: HTMLInputElement, valor: string) =>
    act(() => {
      el.value = valor;
      el.dispatchEvent(new Event('input', { bubbles: true }));
    });
  /** El diálogo sobre un PDF de la carpeta, con su .p12, visible y en varias páginas. */
  const abrir = async (nombre: string, hecho: (n: string) => void) => {
    const id = String((await fila(nombre))!.id);
    act(() => render(null, host));
    act(() =>
      render(
        <>
          <DialogosDelEditor />
          <DialogoFirmar
            t={t}
            pdf={{ id, nombre, ruta: `/Contratos/${nombre}`, modificado: null }}
            drive={{ repository: repositorio, signal: new AbortController().signal }}
            paginas={2}
            onCerrar={() => undefined}
            onFirmado={(x) => hecho(x.nombre)}
          />
        </>,
        host,
      ),
    );
    await hasta(() => document.querySelector('[data-sello="no"]') !== null);
    const p12 = control<HTMLInputElement>(t('pdf.dialog.firmar.p12'));
    Object.defineProperty(p12, 'files', {
      value: [new File([await leer(P12, 'moderno.p12')], 'yo.p12')],
    });
    act(() => void p12.dispatchEvent(new Event('change', { bubbles: true })));
    escribir(control<HTMLInputElement>(t('pdf.dialog.firmar.p12Clave')), 'secreta');
    await hasta(() => !firmar().disabled);
    act(() => boton(t('pdf.device.appearance.visible'))!.click());
    expect(paginas()).toBeNull();
    act(() => document.querySelector<HTMLInputElement>('[data-varias-paginas]')!.click());
    expect(document.body.textContent).toContain(t('pdf.dialog.firmar.somePagesCert'));
  };
  try {
    let nombre = '';
    await abrir('Acta.pdf', (n) => (nombre = n));
    // Con una página que no hay no se firma; vacío, en todas.
    escribir(paginas()!, '3');
    expect(firmar().disabled).toBe(true);
    // Lo que quedara escrito ahí no cuenta si se vuelve a una sola.
    act(() => document.querySelector<HTMLInputElement>('[data-varias-paginas]')!.click());
    expect(firmar().disabled).toBe(false);
    act(() => document.querySelector<HTMLInputElement>('[data-varias-paginas]')!.click());
    expect(firmar().disabled).toBe(true);
    escribir(paginas()!, '');
    act(() => firmar().click());
    await hasta(() => nombre !== '');
    expect(nombre).toBe('Acta (firmado).pdf');
    const una = await bytes(nombre);
    expect(await verificarFirmas(una)).toHaveLength(1);
    expect(latin1(una).split('/Subtype /Stamp')).toHaveLength(2);

    // Otra vez, sobre el firmado: se pregunta; con un no, no se escribe nada y sigue abierto.
    let otra = '';
    await abrir('Acta (firmado).pdf', (n) => (otra = n));
    const pregunta = t('pdf.signatures.invalidate.confirm');
    const preguntado = () => (document.body.textContent ?? '').includes(pregunta);
    act(() => firmar().click());
    await hasta(preguntado);
    const cuadro = [...document.querySelectorAll('[role="dialog"], [role="alertdialog"]')].find(
      (d) => d.textContent?.includes(pregunta) && !d.querySelector('[data-firma-visible]'),
    )!;
    const no = [...cuadro.querySelectorAll('button')].find(
      (b) => b.textContent?.trim() === t('pdf.cancel'),
    )!;
    act(() => no.click());
    await hasta(() => !preguntado());
    expect(otra).toBe('');
    expect((await repositorio.children(carpeta)).files).toHaveLength(2);
    expect(firmar().disabled).toBe(false);
    act(() => firmar().click());
    await hasta(preguntado);
    act(() => boton(t('pdf.signatures.invalidate.apply'))!.click());
    await hasta(() => otra !== '');
    const dos = await verificarFirmas(await bytes(otra));
    expect(dos.map((v) => v.integra)).toEqual([true, true]);
  } finally {
    document.documentElement.lang = idioma;
    act(() => render(null, host));
    await repositorio.close();
    await f.close();
  }
}, 60_000);

test('sin motor, el visor del navegador (verlo, bajarlo y firmarlo); y sin autoridad de sellado, lo dice antes de firmar', async () => {
  selloConfigurado = false;
  const { f, repositorio, abrirDrive } = await bovedaConActa();
  try {
    act(() => {
      render(
        <EstudioBoveda
          path="/Contratos/Acta.pdf"
          locale="es"
          actor="owner"
          tenant="acme"
          abrirDrive={abrirDrive}
          crearMotor={() => Promise.reject(new Error('crypto_runtime_unavailable'))}
        />,
        host,
      );
    });
    act(() => boton(t('pdf.device.open'))!.click());
    await hasta(() => host.querySelector('[data-visor-boveda]') !== null);
    const visor = host.querySelector<HTMLIFrameElement>('[data-visor-boveda]')!;
    expect(visor.getAttribute('src')).toStartWith('blob:');
    expect(visor.getAttribute('title')).toBe('Acta.pdf');
    expect(host.textContent).toContain(t('pdf.vault.engineUnavailable'));
    expect(host.querySelector('[data-lienzo-boveda]')).toBeNull();
    // Sin motor no se organiza: apagado y explicado, como antes.
    const apagados = [...host.querySelectorAll<HTMLButtonElement>('[data-solo-servidor] button')];
    expect(apagados.map((b) => b.textContent)).toContain(t('pdf.menu.organize'));
    expect(apagados.every((b) => b.disabled)).toBe(true);
    const descarga = [...host.querySelectorAll('a')].find(
      (a) => a.textContent === t('pdf.menu.download'),
    )!;
    expect(descarga.getAttribute('download')).toBe('Acta.pdf');
    act(() => boton(t('pdf.menu.sign'))!.click());
    await hasta(() => document.querySelector('[data-sello="no"]') !== null);
    expect(document.body.textContent).toContain(t('pdf.device.stamp.off'));
    // La invisible sigue siendo la opción por defecto.
    expect(document.querySelector('[data-firma-visible]')).toBeNull();
  } finally {
    await repositorio.close();
    await f.close();
  }
}, 30_000);

// Abrir el Drive de la bóveda reanuda el diario de Drive del dispositivo, y CertiPDF no
// decía nada de lo que dejaba sin subir. Ahora el estudio lo dice con la franja de Drive.
// VISTO EN ROJO (2026-12-14), sobre el estudio anterior: «Expected: "Por subir a Drive:
// Anexo.pdf" Received: undefined».
test('lo que el diario de Drive deja sin subir sale en el estudio de la bóveda, y «Reintentar» lo reanuda', async () => {
  let reanudaciones = 0;
  const events = new EventTarget();
  const diario: DiarioDeDrive = {
    pendientes: [{ nombre: 'Anexo.pdf', tamano: 4, fusion: true }],
    uploadFailed: false,
    events,
    resume: () => {
      reanudaciones++;
      diario.pendientes = [];
      events.dispatchEvent(new Event('change'));
      return Promise.resolve();
    },
  };
  const { f, repositorio, abrirDrive } = await bovedaConActa(diario);
  try {
    act(() => {
      render(
        <EstudioBoveda
          path="/Contratos/Acta.pdf"
          locale="es"
          actor="owner"
          tenant="acme"
          abrirDrive={abrirDrive}
          crearMotor={() => Promise.reject(new Error('crypto_runtime_unavailable'))}
        />,
        host,
      );
    });
    act(() => boton(t('pdf.device.open'))!.click());
    await hasta(() => host.querySelector('[data-visor-boveda]') !== null);
    expect(host.querySelector('[data-drive-en-espera-nombres]')?.textContent).toBe(
      translate('es', 'vault.driveUploadsPending', { names: 'Anexo.pdf' }),
    );
    const reintentar = [...host.querySelectorAll('[data-drive-en-espera] button')].find(
      (b) => b.textContent?.trim() === 'Reintentar',
    )!;
    act(() => (reintentar as HTMLButtonElement).click());
    await hasta(() => host.querySelector('[data-drive-en-espera]') === null);
    expect(reanudaciones).toBe(1);
    expect(host.querySelector('[data-drive-en-espera]')).toBeNull();
  } finally {
    await repositorio.close();
    await f.close();
  }
}, 30_000);

// Con el motor del navegador, que es lo normal, el estudio es `PdfApp` y la cabecera del
// estudio de la bóveda se quita: la franja iba dentro de ella, asomaba un instante al
// abrir y desaparecía antes de que nadie la leyera. La prueba de arriba solo veía el
// visor sin motor. Ahora la franja va fuera de la cabecera y sigue encima del estudio,
// sin perder lo ocultado.
// VISTO EN ROJO (2026-12-14), con la franja dentro de la cabecera: «Expected: "Por subir
// a Drive: Anexo.pdf" Received: undefined» con el estudio ya pintado.
test('con el motor del dispositivo, la franja del diario de Drive sigue encima del estudio', async () => {
  let reanudaciones = 0;
  const events = new EventTarget();
  const diario: DiarioDeDrive = {
    pendientes: [{ nombre: 'Anexo.pdf', tamano: 4, fusion: true }],
    uploadFailed: false,
    events,
    resume: () => {
      reanudaciones++;
      diario.pendientes = [];
      events.dispatchEvent(new Event('change'));
      return Promise.resolve();
    },
  };
  const { f, repositorio, abrirDrive } = await bovedaConActa(diario);
  const motor = { abierto: 0, llamadas: [] as string[] };
  try {
    act(() => {
      render(
        <EstudioBoveda
          path="/Contratos/Acta.pdf"
          locale="es"
          actor="owner"
          tenant="acme"
          abrirDrive={abrirDrive}
          crearMotor={motorFalso(motor)}
        />,
        host,
      );
    });
    act(() => boton(t('pdf.device.open'))!.click());
    await hasta(dibujadas);
    expect(host.querySelector('[data-lienzo-boveda]')).not.toBeNull();
    expect(host.querySelector('[data-drive-en-espera-nombres]')?.textContent).toBe(
      translate('es', 'vault.driveUploadsPending', { names: 'Anexo.pdf' }),
    );
    const reintentar = [...host.querySelectorAll('[data-drive-en-espera] button')].find(
      (b) => b.textContent?.trim() === 'Reintentar',
    )!;
    act(() => (reintentar as HTMLButtonElement).click());
    await hasta(() => host.querySelector('[data-drive-en-espera]') === null);
    expect(reanudaciones).toBe(1);
    // El estudio sigue abierto: reanudar el diario no lo cierra.
    expect(host.querySelector('[data-lienzo-boveda]')).not.toBeNull();
  } finally {
    await repositorio.close();
    await f.close();
  }
}, 30_000);

test('anota, rellena y organiza en el dispositivo: versión nueva o fichero nuevo, cifrados, y el PDF no sale', async () => {
  const { f, repositorio, pdf, abrirDrive } = await bovedaConActa();
  const motor = { abierto: 0, llamadas: [] as string[] };
  try {
    act(() => {
      render(
        <EstudioBoveda
          path="/Contratos/Acta.pdf"
          locale="es"
          actor="owner"
          tenant="acme"
          autor="Ana"
          abrirDrive={abrirDrive}
          crearMotor={motorFalso(motor)}
        />,
        host,
      );
    });
    act(() => boton(t('pdf.device.open'))!.click());
    await hasta(dibujadas);
    const carpeta = String(
      (await repositorio.children(String((await repositorio.root()).id))).folders[0]!.id,
    );
    const acta = async () =>
      (await repositorio.children(carpeta)).files.find((x) => x.name === 'Acta.pdf')!;
    const { collectPrivateDriveFile } = await import('@sytue/offline/vault/drive');
    const leerDeBoveda = async (fila: Record<string, unknown>) =>
      latin1(
        new Uint8Array(
          await (
            await collectPrivateDriveFile({
              size: fila.size_bytes,
              maximum: 1 << 24,
              type: 'application/pdf',
              run: (sink) => repositorio.download(String(fila.id), sink),
            })
          ).arrayBuffer(),
        ),
      );
    const id = String((await acta()).id);

    // RELLENAR: el panel de campos del estudio; versión nueva del MISMO fichero.
    act(() => pestana(t('pdf.panel.fields')).click());
    await hasta(() => host.querySelector('#campo-nombre') !== null);
    const campo = host.querySelector<HTMLInputElement>('#campo-nombre')!;
    act(() => {
      campo.value = 'Ana Perez';
      campo.dispatchEvent(new Event('input', { bubbles: true }));
    });
    act(() => boton(t('pdf.fields.save'))!.click());
    await hasta(() => (host.textContent ?? '').includes(t('pdf.saved.filled')));
    expect(String((await acta()).id)).toBe(id);
    expect(await leerDeBoveda(await acta())).toContain(
      '%formulario {"op":"rellenar","valores":"{\\"nombre\\":\\"Ana Perez\\"}"}',
    );
    expect((await repositorio.versions(id)).versions.length).toBeGreaterThanOrEqual(2);
    // Y el estudio vuelve a abrir lo guardado: el campo ya trae el valor.
    await hasta(() => host.querySelector<HTMLInputElement>('#campo-nombre')?.value === 'Ana Perez');
    expect(host.querySelector<HTMLInputElement>('#campo-nombre')?.value).toBe('Ana Perez');

    // ANOTAR: un rectángulo con la herramienta de la cinta, sobre la página 1.
    act(() => pestana(t('pdf.ribbon.tab.annotate')).click());

    act(() =>
      host.querySelector<HTMLButtonElement>(`[aria-label="${t('pdf.tool.rect')}"]`)!.click(),
    );
    const capa = host.querySelector<SVGSVGElement>('[data-pagina="1"] svg[aria-hidden="true"]')!;
    const puntero = (tipo: string, x: number, y: number) =>
      new PointerEvent(tipo, {
        bubbles: true,
        clientX: x,
        clientY: y,
        pointerId: 7,
        isPrimary: true,
        button: 0,
        pointerType: 'mouse',
      });
    act(() => {
      capa.dispatchEvent(puntero('pointerdown', 10, 10));
    });
    await act(async () => {
      capa.dispatchEvent(puntero('pointermove', 80, 60));
      await tick(40);
    });
    act(() => {
      capa.dispatchEvent(puntero('pointerup', 80, 60));
    });
    await hasta(() => motor.llamadas.some((l) => l.startsWith('anotar')));
    const anotado = motor.llamadas.find((l) => l.startsWith('anotar'))!;
    expect(anotado).toContain('"op":"poner"');
    expect(anotado).toContain('\\"tipo\\":\\"rectangulo\\"');
    expect(anotado).toContain('\\"autor\\":\\"Ana\\"');
    await hasta(() => (host.textContent ?? '').includes(t('pdf.saved.annotated')));
    expect(await leerDeBoveda(await acta())).toContain('%anotar {"op":"poner"');

    const sinMedir = (await acta()).size_bytes;
    // MEDIR: un área por puntos, a la escala escrita en la cinta. La primera esquina se
    // pulsa nada más coger la herramienta, sin esperar a que la pantalla se asiente.
    const escala = host.querySelector<HTMLInputElement>(
      `input[aria-label="${t('pdf.measure.scale')}"]`,
    )!;
    act(() => {
      escala.value = '50';
      escala.dispatchEvent(new Event('input', { bubbles: true }));
    });
    host.querySelector<HTMLButtonElement>(`[aria-label="${t('pdf.tool.area')}"]`)!.click();
    await Promise.resolve();
    const lienzo = () =>
      host.querySelector<SVGSVGElement>(
        '[data-pagina="1"] svg[aria-hidden="true"]:not([data-por-puntos])',
      )!;
    lienzo().dispatchEvent(puntero('pointerdown', 10, 10));
    lienzo().dispatchEvent(puntero('pointerup', 10, 10));
    await tick(40);
    for (const [x, y] of [
      [90, 10],
      [90, 70],
    ] as const) {
      act(() => {
        lienzo().dispatchEvent(puntero('pointerdown', x, y));
        lienzo().dispatchEvent(puntero('pointerup', x, y));
      });
    }
    expect(host.querySelectorAll('[data-por-puntos] circle')).toHaveLength(3);
    act(() => {
      document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true }));
    });
    await hasta(() => motor.llamadas.some((l) => l.includes('\\"tipo\\":\\"area\\"')));
    const medida = motor.llamadas.find((l) => l.includes('\\"tipo\\":\\"area\\"'))!;
    expect(medida).toContain('\\"escala\\":50');
    expect(medida).not.toContain('etiqueta');
    // Solo se descarga con la medida ya guardada: con el guardado a medias, la fila leída
    // antes dice un tamaño y lo que se descarga es la versión siguiente, más larga.
    for (let i = 0; i < 200 && (await acta()).size_bytes === sinMedir; i++)
      await act(() => tick(20));
    expect(await leerDeBoveda(await acta())).toContain('area');
    await act(() => tick(40)); // el estudio vuelve a abrir lo guardado

    // ORGANIZAR: el diálogo del estudio; girar deja un fichero NUEVO a su lado.
    act(() => pestana(t('pdf.menu.organize')).click());
    const organizar = [...host.querySelectorAll('button')].filter(
      (b) => b.textContent?.trim() === t('pdf.menu.organize') && b.getAttribute('role') !== 'tab',
    );
    act(() => organizar[0]!.click());
    await hasta(() => document.querySelector('#pdf-herramienta') !== null);
    const girar = [...document.querySelectorAll('label')].find(
      (l) => l.textContent?.trim() === t('pdf.op.rotar'),
    )!;
    act(() => girar.querySelector('input')!.click());
    const paginas = document.querySelector<HTMLInputElement>(
      '#pdf-herramienta input[placeholder="1,3,5-8"]',
    )!;
    act(() => {
      paginas.value = '1';
      paginas.dispatchEvent(new Event('input', { bubbles: true }));
    });
    await act(async () => {
      document.querySelector<HTMLFormElement>('#pdf-herramienta')!.requestSubmit();
      await tick(10);
    });
    await hasta(() =>
      (host.textContent ?? '').includes(t('pdf.saved.copy', { name: 'Acta (girado).pdf' })),
    );
    const girado = (await repositorio.children(carpeta)).files.find(
      (x) => x.name === 'Acta (girado).pdf',
    )!;
    expect(await leerDeBoveda(girado)).toContain(
      '%paginas-1 {"op":"rotar","paginas":"1","grados":"90"}',
    );
    const abrirCopia = [...host.querySelectorAll('a')].find(
      (a) => a.textContent === t('pdf.saved.open'),
    )!;
    expect(decodeURIComponent(abrirCopia.getAttribute('href') ?? '')).toContain(
      '/pdf?path=/Contratos/Acta (girado).pdf',
    );
    // EN GRISES: otro fichero, y se dice en qué páginas queda color.
    act(() => boton(t('pdf.menu.tools'))!.click());
    await hasta(() => boton(t('pdf.tools.gray.run')) !== undefined);
    act(() => boton(t('pdf.tools.gray.run'))!.click());
    const quedaColor = t('pdf.saved.stillColor', { pages: '2' });
    await hasta(() => (host.textContent ?? '').includes(quedaColor));
    expect(host.textContent).toContain(quedaColor);
    expect(
      (await repositorio.children(carpeta)).files.some((x) => x.name === 'Acta (en grises).pdf'),
    ).toBe(true);
    // Y MEJORAR ESCANEOS. Reconocer el texto no se hace aquí, así que repasarlo no se ofrece.
    act(() => boton(t('pdf.menu.tools'))!.click());
    await hasta(() => boton(t('pdf.tools.scans')) !== undefined);
    expect(boton(t('pdf.ocr.review'))).toBeUndefined();
    act(() => boton(t('pdf.tools.scans'))!.click());
    const enderezadas = t('pdf.saved.straightened', { pages: '1' });
    await hasta(() => (host.textContent ?? '').includes(enderezadas));
    expect(host.textContent).toContain(t('pdf.saved.whitened', { pages: '1-2' }));
    // Lo que el motor cuente se dice, sea cual sea la operación.
    expect(host.textContent).toContain(t('pdf.saved.lettersKept', { count: 3 }));
    expect(
      (await repositorio.children(carpeta)).files.some((x) => x.name === 'Acta (mejorado).pdf'),
    ).toBe(true);
    // LA COPIA PDF/A se ofrece aunque el documento no cumpla, si al hacerla se arregla.
    act(() => boton(t('pdf.menu.tools'))!.click());
    await hasta(() => boton(t('pdf.tools.archive.check')) !== undefined);
    expect(boton(t('pdf.tools.archive.run'))).toBeUndefined();
    act(() => boton(t('pdf.tools.archive.check'))!.click());
    await hasta(() => boton(t('pdf.tools.archive.run')) !== undefined);
    const informe = host.ownerDocument.body.textContent;
    expect(informe).toContain(t('pdf.tools.archive.fixable'));
    expect(informe).toContain(`\u2713 ${t('pdf.archive.fontLookalike')} (Arial)`);
    expect(informe).toContain(`\u2022 ${t('pdf.archive.noStructure')}`);
    // El original sigue con su nombre: girar no lo tocó.
    expect(await leerDeBoveda(await acta())).not.toContain('%paginas');

    // NADA de esto fue por la red: ni el PDF ni lo que se le hizo, y ni una llamada al
    // estudio del servidor.
    expect(enviado.some((e) => /\/api\/pdf(-aplicar)?$/.test(e.url))).toBe(false);
    for (const e of enviado) {
      expect(e.cuerpo).not.toContain('%PDF');
      expect(e.cuerpo).not.toContain(latin1(pdf.subarray(0, 64)));
      expect(e.cuerpo).not.toContain('Ana Perez');
    }
    // Y al almacén, solo cifrado.
    const enClaro = ['%PDF-', '%formulario', '%anotar', 'Ana Perez', 'Acta (girado)', 'rectangulo'];
    for (const cifrado of f.blobs.values())
      for (const x of enClaro) expect(latin1(cifrado)).not.toContain(x);
    for (const registro of f.records.values())
      for (const x of enClaro) expect(JSON.stringify(registro)).not.toContain(x);
  } finally {
    await repositorio.close();
    await f.close();
  }
}, 30_000);

/** Arrastra con el puntero sobre la capa de la página 1 (la herramienta elegida). */
async function arrastrarEnLaPagina1(): Promise<void> {
  const capa = host.querySelector<SVGSVGElement>('[data-pagina="1"] svg[aria-hidden="true"]')!;
  const puntero = (tipo: string, x: number, y: number) =>
    new PointerEvent(tipo, {
      bubbles: true,
      clientX: x,
      clientY: y,
      pointerId: 9,
      isPrimary: true,
      button: 0,
      pointerType: 'mouse',
    });
  act(() => {
    capa.dispatchEvent(puntero('pointerdown', 10, 10));
  });
  await act(async () => {
    capa.dispatchEvent(puntero('pointermove', 90, 50));
    await tick(40);
  });
  act(() => {
    capa.dispatchEvent(puntero('pointerup', 90, 50));
  });
}

/** Rellena un control de un diálogo por el comienzo de su rótulo y manda su formulario. */
function escribirEn(rotulo: string, valor: string): void {
  const label = [...document.querySelectorAll('label')].find((l) =>
    l.textContent?.trim().startsWith(rotulo),
  )!;
  const campo = label.querySelector('input')!;
  act(() => {
    campo.value = valor;
    campo.dispatchEvent(new Event('input', { bubbles: true }));
  });
}

async function enviarHerramienta(): Promise<void> {
  await act(async () => {
    document.querySelector<HTMLFormElement>('#pdf-herramienta')!.requestSubmit();
    await tick(10);
  });
}

test('la cuarta entrega en el dispositivo: proteger, censurar, sellos, comparar, versiones, imprimir y leer; y un PDF protegido se abre con su contraseña y se firma', async () => {
  const { f, repositorio, pdf, abrirDrive } = await bovedaConActa();
  const motor = { abierto: 0, llamadas: [] as string[] };
  // Lo que el navegador haría con la voz, la impresora y una pestaña nueva.
  const dicho: string[] = [];
  const abiertas: string[] = [];
  let impresiones = 0;
  const g = globalThis as unknown as Record<string, unknown>;
  const antes = {
    voz: g.speechSynthesis,
    frase: g.SpeechSynthesisUtterance,
    print: window.print,
    open: window.open,
  };
  g.speechSynthesis = { speak: (u: { text: string }) => dicho.push(u.text), cancel: () => {} };
  g.SpeechSynthesisUtterance = class {
    lang = '';
    onend: (() => void) | null = null;
    onerror: (() => void) | null = null;
    constructor(readonly text: string) {}
  };
  window.print = () => {
    impresiones++;
  };
  window.open = ((u: string) => (abiertas.push(u), null)) as typeof window.open;
  const carpeta = String(
    (await repositorio.children(String((await repositorio.root()).id))).folders[0]!.id,
  );
  const fichero = async (nombre: string) =>
    (await repositorio.children(carpeta)).files.find((x) => x.name === nombre);
  const { collectPrivateDriveFile } = await import('@sytue/offline/vault/drive');
  const leerDeBoveda = async (fila: Record<string, unknown>) =>
    latin1(
      new Uint8Array(
        await (
          await collectPrivateDriveFile({
            size: fila.size_bytes,
            maximum: 1 << 24,
            type: 'application/pdf',
            run: (sink) => repositorio.download(String(fila.id), sink),
          })
        ).arrayBuffer(),
      ),
    );
  try {
    act(() => {
      render(
        <EstudioBoveda
          path="/Contratos/Acta.pdf"
          locale="es"
          actor="owner"
          tenant="acme"
          autor="Ana"
          abrirDrive={abrirDrive}
          crearMotor={motorFalso(motor)}
        />,
        host,
      );
    });
    act(() => boton(t('pdf.device.open'))!.click());
    await hasta(dibujadas);
    // Solo lo que de verdad necesita al servidor sigue apagado: pedir firma, crear una
    // cartera con ficheros de Drive y el OCR.
    const apagados = [...host.querySelectorAll('[data-solo-servidor] button')].map(
      (b) => b.textContent,
    );
    expect(apagados).toEqual([
      t('pdf.menu.requestSignature'),
      t('pdf.menu.portfolio'),
      t('pdf.tools.ocr'),
    ]);
    // El asistente está (ADR 0098): dice lo que sale del cifrado y no manda nada hasta que
    // se le pregunta; entonces va el texto, nunca el PDF ni su ruta.
    const alAsistente = () => enviado.filter((e) => e.url === '/docs/api/ai');
    act(() => pestana(t('pdf.ai.tab')).click());
    await hasta(() => host.querySelector('[data-ia-cifrada]') !== null);
    expect(alAsistente()).toEqual([]);
    act(() => boton(t('pdf.ai.summarize'))!.click());
    await hasta(() => (host.textContent ?? '').includes('Trata de una reunión.'));
    expect(alAsistente()).toHaveLength(1);
    const pregunta = JSON.parse(alAsistente()[0]!.cuerpo) as Record<string, unknown>;
    expect(pregunta.context).toContain('Acta de la reunión');
    expect(Object.keys(pregunta).sort()).toEqual([
      'action',
      'context',
      'instruction',
      'kind',
      'modo',
    ]);
    expect(alAsistente()[0]!.cuerpo).not.toContain('Contratos');

    // PROTEGER: AES-256 en el motor; deja una copia «(protegido)» cifrada en la bóveda.
    act(() => pestana(t('pdf.menu.sign')).click());
    act(() => botonDeAccion(t('pdf.menu.protect'))!.click());
    await hasta(() => document.querySelector('#pdf-herramienta') !== null);
    escribirEn(t('pdf.dialog.proteger.userPassword'), 'abre-me');
    await enviarHerramienta();
    const nombreProtegido = `Acta (${t('pdf.suffix.protected')}).pdf`;
    await hasta(() =>
      (host.textContent ?? '').includes(t('pdf.saved.copy', { name: nombreProtegido })),
    );
    expect(motor.llamadas.at(-1)).toStartWith('proteger {"usuario":"abre-me"');
    expect(motor.llamadas.at(-1)).toContain('"op":"proteger"');

    expect(await leerDeBoveda((await fichero(nombreProtegido))!)).toContain('%proteger');

    // CENSURAR: la herramienta de la cinta marca la zona; aplicarla deja copia.
    act(() => pestana(t('pdf.menu.sign')).click());
    act(() =>
      host.querySelector<HTMLButtonElement>(`[aria-label="${t('pdf.tool.redact')}"]`)!.click(),
    );
    await arrastrarEnLaPagina1();
    await hasta(() => (host.textContent ?? '').includes(t('pdf.redact.pending', { count: 1 })));
    // Antes, la marca se puede dejar en el propio documento: la anota el motor de aquí.
    act(() => boton(t('pdf.redact.save'))!.click());
    await hasta(() => (host.textContent ?? '').includes(t('pdf.saved.redactMarks')));
    expect(motor.llamadas.find((l) => l.includes('"op":"censura"'))).toMatch(
      /^anotar .*"anotaciones":"\[\{\\"pagina\\":0,\\"rect\\":\[/,
    );
    act(() => boton(t('pdf.redact.apply'))!.click());
    await hasta(
      () =>
        [...document.querySelectorAll('button')].filter(
          (b) => b.textContent?.trim() === t('pdf.redact.apply'),
        ).length > 1,
    );
    const confirmarCensura = [...document.querySelectorAll('button')].filter(
      (b) => b.textContent?.trim() === t('pdf.redact.apply'),
    );
    act(() => confirmarCensura[confirmarCensura.length - 1]!.click());
    const nombreCensurado = `Acta (${t('pdf.suffix.redacted')}).pdf`;
    await hasta(() => motor.llamadas.some((l) => l.includes('"op":"redactar"')));
    expect(motor.llamadas.find((l) => l.includes('"op":"redactar"'))).toContain('"areas":"[{');
    await hasta(() =>
      (host.textContent ?? '').includes(t('pdf.saved.copy', { name: nombreCensurado })),
    );

    // SELLOS Y MARCAS DE AGUA: el diálogo de capas, por `paginas` y con copia.
    act(() => pestana(t('pdf.menu.organize')).click());
    act(() => botonDeAccion(t('pdf.menu.stamp'))!.click());
    await hasta(() => document.querySelector('#pdf-herramienta') !== null);
    escribirEn(t('pdf.dialog.capas.text'), 'BORRADOR');
    await enviarHerramienta();
    await hasta(() => motor.llamadas.some((l) => l.includes('"op":"marca-agua"')));
    expect(motor.llamadas.find((l) => l.includes('"op":"marca-agua"'))).toStartWith(
      'paginas-1 {"op":"marca-agua","texto":"BORRADOR"}',
    );
    const nombreSellado = `Acta (${t('pdf.suffix.stamped')}).pdf`;
    await hasta(() =>
      (host.textContent ?? '').includes(t('pdf.saved.copy', { name: nombreSellado })),
    );

    // COMPARAR con otro PDF de la bóveda, por su ruta: descifrado aquí y comparado aquí.
    act(() => pestana(t('pdf.menu.organize')).click());
    act(() => botonDeAccion(t('pdf.menu.compare'))!.click());
    await hasta(() => (document.body.textContent ?? '').includes(t('pdf.dialog.comparar.path')));
    escribirEn(t('pdf.dialog.comparar.path'), `/Contratos/${nombreCensurado}`);
    await act(async () => {
      document.querySelector<HTMLFormElement>('[role="dialog"] form')!.requestSubmit();
      await tick(10);
    });
    await hasta(() => (document.body.textContent ?? '').includes('precio viejo → precio nuevo'));
    expect(document.body.textContent).toContain('precio viejo → precio nuevo');
    expect(motor.llamadas.find((l) => l.startsWith('comparar '))).toEndWith('{"modo":"lado"}');
    act(() => {
      document.activeElement!.dispatchEvent(
        new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }),
      );
    });
    await hasta(() => !(document.body.textContent ?? '').includes('precio nuevo'));
    expect(document.body.textContent).not.toContain('precio nuevo');

    // LEER EN VOZ ALTA: el texto lo da el motor; IMPRIMIR: las hojas del motor, al papel.
    act(() => pestana(t('ribbon.tab.view')).click());
    const leerBoton = host.querySelector<HTMLButtonElement>(`[title="${t('pdf.speak.start')}"]`)!;
    expect(leerBoton.disabled).toBe(false);
    act(() => leerBoton.click());
    await hasta(() => dicho.length > 0);
    expect(dicho[0]).toContain('Acta de la reunión');
    act(() => pestana(t('pdf.menu.organize')).click());
    const imprimir = botonDeAccion(t('pdf.menu.print'))!;
    expect(imprimir.disabled).toBe(false);
    act(() => imprimir.click());
    await hasta(() => impresiones === 1);
    expect(document.querySelectorAll('[data-hoja-impresa]').length).toBe(2);
    window.dispatchEvent(new Event('afterprint'));
    act(() => botonDeAccion(t('pdf.print.some'))!.click());
    const que = document.querySelector<HTMLSelectElement>(
      '[role="dialog"] select:has(option[value="sin-comentarios"])',
    )!;
    act(() => {
      que.value = 'sin-comentarios';
      que.dispatchEvent(new Event('change', { bubbles: true }));
    });
    act(() => que.form!.requestSubmit());
    await hasta(() => impresiones === 2);
    expect(motor.llamadas).toContain('render 1-1 sin-comentarios');
    window.dispatchEvent(new Event('afterprint'));

    // VERSIONES: el historial del repositorio cifrado; abrir una la descifra en un `blob:`.
    act(() => pestana(t('pdf.panel.fields')).click());
    await hasta(() => host.querySelector('#campo-nombre') !== null);
    const campo = host.querySelector<HTMLInputElement>('#campo-nombre')!;
    act(() => {
      campo.value = 'Ana Perez';
      campo.dispatchEvent(new Event('input', { bubbles: true }));
    });
    act(() => boton(t('pdf.fields.save'))!.click());
    await hasta(() => (host.textContent ?? '').includes(t('pdf.saved.filled')));
    act(() => pestana(t('pdf.menu.organize')).click());
    act(() => botonDeAccion(t('pdf.menu.versions'))!.click());
    const abrirV1 = await (async () => {
      const sel = `[aria-label="${t('pdf.versions.openAria', { version: 1 })}"]`;
      await hasta(() => document.querySelector(sel) !== null);
      return document.querySelector<HTMLButtonElement>(sel)!;
    })();
    expect(abrirV1.tagName).toBe('BUTTON');
    await act(async () => {
      abrirV1.click();
      await tick(30);
    });
    await hasta(() => abiertas.length === 1);
    expect(abiertas[0]).toStartWith('blob:');
    act(() =>
      document
        .querySelector<HTMLButtonElement>(
          `[aria-label="${t('pdf.versions.restoreAria', { version: 1 })}"]`,
        )!
        .click(),
    );
    await hasta(() => boton(t('pdf.versions.restore')) !== undefined);
    const restaurar = [...document.querySelectorAll('button')].filter(
      (b) => b.textContent?.trim() === t('pdf.versions.restore'),
    );
    act(() => restaurar[restaurar.length - 1]!.click());
    await hasta(() =>
      (host.textContent ?? '').includes(t('pdf.versions.restored', { version: 1 })),
    );
    expect(await leerDeBoveda((await fichero('Acta.pdf'))!)).not.toContain('%formulario');

    // NADA salió: ni el PDF, ni sus contraseñas, ni lo que se le hizo.
    expect(enviado.some((e) => /\/api\/pdf(-aplicar|-versiones)?$/.test(e.url))).toBe(false);
    for (const e of enviado) {
      expect(e.cuerpo).not.toContain('%PDF');
      expect(e.cuerpo).not.toContain(latin1(pdf.subarray(0, 64)));
      expect(e.cuerpo).not.toContain('abre-me');
      expect(e.cuerpo).not.toContain('BORRADOR');
    }
    const enClaro = ['%PDF-', '%proteger', 'abre-me', 'BORRADOR', '%paginas', 'Ana Perez'];
    for (const cifrado of f.blobs.values())
      for (const x of enClaro) expect(latin1(cifrado)).not.toContain(x);
    for (const registro of f.records.values())
      for (const x of enClaro) expect(JSON.stringify(registro)).not.toContain(x);

    // UN PDF PROTEGIDO: el estudio pide su contraseña, lo abre con ella y lo firma
    // reescrito sin ella (lo dice antes).
    act(() => render(null, host));
    act(() => {
      render(
        <EstudioBoveda
          path={`/Contratos/${nombreProtegido}`}
          locale="es"
          actor="owner"
          tenant="acme"
          abrirDrive={abrirDrive}
          crearMotor={motorFalso(motor)}
        />,
        host,
      );
    });
    act(() => boton(t('pdf.device.open'))!.click());
    await hasta(() => (host.textContent ?? '').includes(t('pdf.password.title')));

    const clavePdf = host.querySelector<HTMLInputElement>('input[type="password"]')!;
    act(() => {
      clavePdf.value = 'abre-me';
      clavePdf.dispatchEvent(new Event('input', { bubbles: true }));
    });
    act(() => boton(t('pdf.password.open'))!.click());
    await hasta(dibujadas);
    act(() => pestana(t('pdf.menu.sign')).click());
    await act(async () => {
      botonDeAccion(t('pdf.menu.sign'))!.click();
      await tick(20);
    });
    await hasta(() => document.querySelector('[data-firma-protegido]') !== null);
    expect(document.body.textContent).toContain(t('pdf.device.protectedNote'));
    const p12 = control<HTMLInputElement>(t('pdf.dialog.firmar.p12'));
    Object.defineProperty(p12, 'files', {
      value: [new File([await leer(P12, 'moderno.p12')], 'yo.p12')],
    });
    await act(async () => {
      p12.dispatchEvent(new Event('change', { bubbles: true }));
      await tick(20);
    });
    const claveP12 = control<HTMLInputElement>(t('pdf.dialog.firmar.p12Clave'));
    act(() => {
      claveP12.value = 'secreta';
      claveP12.dispatchEvent(new Event('input', { bubbles: true }));
    });
    // Certificarlo, de paso: /DocMDP con /P 1 y /Perms en el catálogo.
    act(() => document.querySelector<HTMLInputElement>('[data-certificar]')!.click());
    await hasta(() => document.querySelector('[data-sello="si"]') !== null);
    const firmar = [...document.querySelectorAll('button')].filter(
      (b) => b.textContent?.trim() === t('pdf.device.sign'),
    );
    act(() => firmar[firmar.length - 1]!.click());
    await hasta(() => (document.body.textContent ?? '').includes(t('pdf.vault.openSigned')));
    expect(motor.llamadas.some((l) => l.startsWith('desproteger '))).toBe(true);
    const firmadoNombre = `Acta (${t('pdf.suffix.protected')}) (firmado).pdf`;
    const firmado = await leerDeBoveda((await fichero(firmadoNombre))!);
    expect(firmado).not.toMatch(new RegExp(MARCA_PROTEGIDO.source));

    expect(firmado).toContain('/TransformMethod /DocMDP');
    expect(firmado).toContain('/Perms');
    const [v] = await verificarFirmas(deLatin1(firmado));
    expect(v).toMatchObject({ integra: true, cubreTodo: true });
  } finally {
    g.speechSynthesis = antes.voz;
    g.SpeechSynthesisUtterance = antes.frase;
    window.print = antes.print;
    window.open = antes.open;
    await repositorio.close();
    await f.close();
  }
}, 60_000);

test('un PDF cifrado para un certificado pide el .p12, se abre en el dispositivo con la ficha y el .p12 no sale', async () => {
  const { f, repositorio, carpeta, pdf, abrirDrive } = await bovedaConActa();
  const motor = { abierto: 0, llamadas: [] as string[] };
  try {
    const cifrado = new Uint8Array([...pdf, ...deLatin1(MARCA_CERTIFICADO)]);
    await repositorio.upload(
      carpeta,
      'Cifrado.pdf',
      'application/pdf',
      new Blob([cifrado], { type: 'application/pdf' }),
    );
    act(() => {
      render(
        <EstudioBoveda
          path="/Contratos/Cifrado.pdf"
          locale="es"
          actor="owner"
          tenant="acme"
          abrirDrive={abrirDrive}
          crearMotor={motorFalso(motor)}
        />,
        host,
      );
    });
    act(() => boton(t('pdf.device.open'))!.click());
    // Pide el certificado, no una contraseña.
    await hasta(() => (host.textContent ?? '').includes(t('pdf.certificate.title')));
    expect(host.textContent).not.toContain(t('pdf.password.title'));
    const abrir = boton(t('pdf.password.open'))!;
    expect(abrir.disabled).toBe(true);

    const p12 = await leer(P12, 'moderno.p12');
    const fichero = host.querySelector<HTMLInputElement>('input[type="file"]')!;
    Object.defineProperty(fichero, 'files', { value: [new File([p12], 'yo.p12')] });
    await act(async () => {
      fichero.dispatchEvent(new Event('change', { bubbles: true }));
      await tick(20);
    });
    await hasta(() => !boton(t('pdf.password.open'))!.disabled);
    const clave = host.querySelector<HTMLInputElement>('input[type="password"]')!;
    const escribir = (v: string) =>
      act(() => {
        clave.value = v;
        clave.dispatchEvent(new Event('input', { bubbles: true }));
      });

    // La contraseña del `.p12` mal: se dice eso, y el formulario sigue.
    escribir('otra');
    act(() => boton(t('pdf.password.open'))!.click());
    await hasta(() => (host.textContent ?? '').includes(t('pdf.error.certificatePassword')));
    expect(host.textContent).toContain(t('pdf.certificate.title'));

    escribir('secreta');
    act(() => boton(t('pdf.password.open'))!.click());
    await hasta(dibujadas);
    expect(motor.llamadas.filter((l) => l === `certificado ${p12.length}`)).toHaveLength(2);

    // Ni el `.p12` ni su contraseña salieron del dispositivo.
    const enBase64 = btoa(latin1(p12));
    for (const e of enviado) {
      expect(e.cuerpo).not.toContain(enBase64.slice(0, 64));
      expect(e.cuerpo).not.toContain(latin1(p12.slice(0, 64)));
      expect(e.cuerpo).not.toContain('secreta');
    }
  } finally {
    await repositorio.close();
    await f.close();
  }
}, 30_000);

test('proteger con certificado: los destinatarios en PEM (un .cer en DER también), sin repetir, y lo que no es un certificado se dice', async () => {
  const { f, repositorio, abrirDrive } = await bovedaConActa();
  const motor = { abierto: 0, llamadas: [] as string[] };
  try {
    act(() => {
      render(
        <EstudioBoveda
          path="/Contratos/Acta.pdf"
          locale="es"
          actor="owner"
          tenant="acme"
          abrirDrive={abrirDrive}
          crearMotor={motorFalso(motor)}
        />,
        host,
      );
    });
    act(() => boton(t('pdf.device.open'))!.click());
    await hasta(dibujadas);
    act(() => pestana(t('pdf.menu.sign')).click());
    act(() => botonDeAccion(t('pdf.menu.protect'))!.click());
    await hasta(() => document.querySelector('#pdf-herramienta') !== null);
    act(() =>
      [...document.querySelectorAll<HTMLButtonElement>('[role="tab"]')]
        .find((b) => b.textContent === t('pdf.dialog.proteger.modo.certificado'))!
        .click(),
    );
    expect(document.body.textContent).toContain(t('pdf.dialog.proteger.certTruth'));

    // Sin destinatarios no se manda nada.
    await enviarHerramienta();
    expect(motor.llamadas.some((l) => l.startsWith('proteger '))).toBe(false);

    const pem = new TextDecoder().decode(await leer(CORPUS, 'anclas/empresa-pruebas.crt'));
    const der = Uint8Array.from(atob(pem.replace(/-----[A-Z ]+-----|\s/g, '')), (c) =>
      c.charCodeAt(0),
    );
    const elegir = async (ficheros: File[]) => {
      const input = document.querySelector<HTMLInputElement>(
        '#pdf-herramienta input[type="file"]',
      )!;
      Object.defineProperty(input, 'files', { value: ficheros, configurable: true });
      await act(async () => {
        input.dispatchEvent(new Event('change', { bubbles: true }));
        await tick(20);
      });
    };
    await elegir([new File(['hola'], 'notas.txt')]);
    await hasta(() =>
      (document.body.textContent ?? '').includes(
        t('pdf.dialog.proteger.notCertificate', { v: 'notas.txt' }),
      ),
    );
    // El mismo certificado en PEM y en DER es UN destinatario.
    await elegir([new File([pem], 'ana.pem'), new File([der], 'ana.cer')]);
    await hasta(() => document.querySelectorAll('[data-destinatarios] li').length > 0);
    expect(document.querySelectorAll('[data-destinatarios] li')).toHaveLength(1);

    await enviarHerramienta();
    await hasta(() => motor.llamadas.some((l) => l.startsWith('proteger ')));
    const llamada = motor.llamadas.find((l) => l.startsWith('proteger '))!;
    const campos = JSON.parse(llamada.slice('proteger '.length)) as Record<string, string>;
    expect(campos.op).toBe('proteger');
    expect(campos.certificados?.match(/BEGIN CERTIFICATE/g)).toHaveLength(1);
    expect(campos.usuario).toBeUndefined();
    expect(campos.permisos).toBe('imprimir,copiar,modificar,anotar,rellenar,ensamblar');
  } finally {
    await repositorio.close();
    await f.close();
  }
}, 30_000);

test('las acciones del documento se leen y se quitan en el dispositivo', async () => {
  const { f, repositorio, abrirDrive } = await bovedaConActa();
  const motor = { abierto: 0, llamadas: [] as string[] };
  try {
    act(() => {
      render(
        <EstudioBoveda
          path="/Contratos/Acta.pdf"
          locale="es"
          actor="owner"
          tenant="acme"
          abrirDrive={abrirDrive}
          crearMotor={motorFalso(motor)}
        />,
        host,
      );
    });
    act(() => boton(t('pdf.device.open'))!.click());
    await hasta(dibujadas);
    act(() => pestana(t('pdf.menu.organize')).click());
    act(() => botonDeAccion(t('pdf.menu.tools'))!.click());
    await hasta(() => boton(t('pdf.actions.doc.open')) !== undefined);
    act(() => boton(t('pdf.actions.doc.open'))!.click());
    await hasta(() => boton(t('pdf.actions.doc.removeJs')) !== undefined);
    act(() => boton(t('pdf.actions.doc.removeJs'))!.click());
    await hasta(() => (host.textContent ?? '').includes(t('pdf.actions.doc.empty')));
    expect(motor.llamadas).toContain(
      'editar {"op":"quitar-acciones","cambio":"{\\"tipos\\":[\\"JavaScript\\"]}"}',
    );
    expect(enviado.some((x) => x.cuerpo.includes('%PDF'))).toBe(false);
  } finally {
    await repositorio.close();
    await f.close();
  }
}, 30_000);

test('una ruta que no está en la bóveda se dice con su estado vacío', async () => {
  const { f, repositorio, abrirDrive } = await bovedaConActa();
  try {
    act(() => {
      render(
        <EstudioBoveda
          path="/Contratos/Otro.pdf"
          locale="es"
          actor="owner"
          tenant="acme"
          abrirDrive={abrirDrive}
        />,
        host,
      );
    });
    act(() => boton(t('pdf.device.open'))!.click());
    await hasta(() => (host.textContent ?? '').includes(t('pdf.vault.notFound.title')));
    expect(host.textContent).toContain(t('pdf.vault.notFound.description'));
    expect(host.querySelector('[data-visor-boveda]')).toBeNull();
  } finally {
    await repositorio.close();
    await f.close();
  }
});

test('el estudio y Pdf.astro contienen el alto dentro del marco en pantallas cortas', () => {
  act(() => {
    render(
      <EstudioBoveda path="/PDF/Auditoria-no-borrar.pdf" locale="de" actor="owner" tenant="acme" />,
      host,
    );
  });
  const raiz = host.querySelector<HTMLElement>('[data-estudio-boveda]');
  expect(raiz).not.toBeNull();
  expect(raiz!.className).toContain('relative');
  expect(raiz!.className).toContain('overflow-y-auto');

  const pdfAstro = readFileSync(new URL('../vistas/Pdf.astro', import.meta.url), 'utf8');
  expect(pdfAstro).toContain('relative h-[calc(100dvh-var(--spacing-topbar)');
  expect(pdfAstro).toContain('overflow-hidden');
});
