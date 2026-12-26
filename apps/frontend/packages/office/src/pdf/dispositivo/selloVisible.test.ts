/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * «Firmar en el dispositivo» (ADR 0086), segunda vuelta: el SELLO DE TIEMPO (PAdES
 * B-T) y la firma VISIBLE.
 *
 * El sello: a la autoridad solo le llega el SHA-256 del VALOR DE LA FIRMA (32 bytes) y
 * el token va como atributo no firmado; un token que no sella esa firma no entra. La
 * autoridad de estas pruebas fabrica el TSTInfo aquí mismo; la de verdad es
 * `openssl ts -reply` en `firmado-en-el-dispositivo-visible-con-sello.pdf` del corpus
 * de Go, que verifican `pdfverificar_corpus_test.go` (firma Y sello de confianza) y
 * Poppler (`pdfsig`), y que también se comprueba abajo.
 *
 * La visible: el mismo dibujo que el servidor (`objetoAparienciaFirma`), en la página
 * y el recuadro elegidos.
 */
import { expect, test } from 'bun:test';
import {
  cadenaOctetos,
  conjunto,
  contexto,
  enteroDER,
  hijo,
  hijos,
  leerNodo,
  nulo,
  oidDER,
  secuencia,
  tlv,
} from './der';
import { leerPkcs12 } from './pkcs12';
import {
  DocumentoPdf,
  ErrorPdf,
  Lector,
  buscar,
  esCadena,
  leerTextoPDF,
  serializar,
  type Obj,
} from './pdfObjetos';
import {
  cabeEnWinAnsi,
  firmarPdfConDetalle,
  verificarFirmas,
  type FirmaVisible,
  type RecuadroDeFirma,
} from './pades';
import {
  ErrorSello,
  OID_SELLO,
  comprobarSello,
  leerSello,
  pedirSelloAlServidor,
  selloDisponible,
} from './sello';
import { rectFirma } from '../firmaPosicion';
import { colocarFirma, motivoFirmaLocal } from './firmarEnBoveda';

const CORPUS = new URL('../../../../../../nucleo/pdf/testdata/pdf/', import.meta.url);
const P12 = new URL('../../../../../../../apps/nucleo/pkcs12/testdata/', import.meta.url);
const leer = async (base: URL, nombre: string) =>
  new Uint8Array(await Bun.file(new URL(nombre, base)).arrayBuffer());
const latin1 = (b: Uint8Array) => Array.from(b, (c) => String.fromCharCode(c)).join('');
const ascii = (s: string) => Uint8Array.from(s, (c) => c.charCodeAt(0));
const sha256 = async (b: Uint8Array) =>
  new Uint8Array(await crypto.subtle.digest('SHA-256', b.slice()));
const fecha = new Date('2026-11-23T10:00:00Z');

/** Un TimeStampToken con la estructura de RFC 3161 que sella `huella` a las 10:00:30. */
function tokenDePrueba(huella: Uint8Array, alg: string = OID_SELLO.sha256) {
  const info = secuencia(
    enteroDER(1),
    oidDER('1.2.3.4.1'),
    secuencia(secuencia(oidDER(alg), nulo()), cadenaOctetos(huella)),
    enteroDER(7),
    tlv(0x18, ascii('20261123100030Z')),
  );
  const firmado = secuencia(
    enteroDER(3),
    conjunto(),
    secuencia(oidDER(OID_SELLO.tstInfo), tlv(contexto(0), cadenaOctetos(info))),
    conjunto(),
  );
  return secuencia(oidDER(OID_SELLO.firmado), tlv(contexto(0), firmado));
}

/** El valor de la firma del ÚLTIMO SignerInfo del PDF (lo que se sella). */
function valorDeLaUltimaFirma(pdf: Uint8Array<ArrayBuffer>): Uint8Array<ArrayBuffer> {
  let p = -1;
  for (let i = buscar(pdf, '/ByteRange'); i >= 0; i = buscar(pdf, '/ByteRange', i + 1)) p = i;
  const rango = new Lector(pdf, p + '/ByteRange'.length).objeto() as { v: string }[];
  const hex = new Lector(pdf, Number(rango[1]!.v)).objeto();
  if (!esCadena(hex)) throw new Error('sin /Contents');
  const ci = leerNodo(hex.v.slice());
  const sd = hijo(hijo(ci, 1, contexto(0)), 0);
  const firmantes = hijos(sd);
  const campos = hijos(hijo(firmantes[firmantes.length - 1]!, 0));
  const ultimo = campos[campos.length - 1]!;
  return campos[campos.length - (ultimo.etiqueta === contexto(1) ? 2 : 1)]!.valor.slice();
}

test('con sello: solo viaja la huella del valor de la firma y el token la cubre (B-T)', async () => {
  const id = await leerPkcs12(await leer(P12, 'moderno.p12'), 'secreta');
  const original = await leer(CORPUS, 'sin-firmas.pdf');
  const pedidas: Uint8Array[] = [];
  const r = await firmarPdfConDetalle(original, id, {
    fecha,
    sello: async (huella) => {
      pedidas.push(huella.slice());
      return tokenDePrueba(huella);
    },
  });
  // Una sola petición, de 32 bytes, que es EL SHA-256 del valor de la firma.
  expect(pedidas).toHaveLength(1);
  expect(pedidas[0]!).toHaveLength(32);
  expect(pedidas[0]!).toEqual(await sha256(valorDeLaUltimaFirma(r.datos)));
  // Ni el documento ni su resumen: la huella no es el SHA-256 del PDF.
  expect(pedidas[0]!).not.toEqual(await sha256(original));
  expect(r.sello?.toISOString()).toBe('2026-11-23T10:00:30.000Z');
  expect(r.selloFallido).toBe(false);
  const [firma] = await verificarFirmas(r.datos);
  expect(firma).toMatchObject({
    firmante: 'EMPRESA DE PRUEBAS SL',
    integra: true,
    cubreTodo: true,
  });
  expect(firma!.sello).toEqual({ fecha: new Date('2026-11-23T10:00:30Z'), cubreFirma: true });
  // Lo que se firmó antes del sello sigue siendo lo mismo: el anexo no lo toca.
  expect(r.datos.subarray(0, original.length)).toEqual(original);
});

test('un sello de otra firma, o una autoridad caída, dejan la firma válida SIN sello', async () => {
  const id = await leerPkcs12(await leer(P12, 'moderno.p12'), 'secreta');
  const original = await leer(CORPUS, 'sin-firmas.pdf');
  for (const sello of [
    async () => tokenDePrueba(new Uint8Array(32).fill(7)),
    async (h: Uint8Array) => tokenDePrueba(h, '2.16.840.1.101.3.4.2.2'),
    async () => {
      throw new ErrorSello('la autoridad no dio el sello (502)');
    },
    async () => ascii('no es un token'),
  ]) {
    const r = await firmarPdfConDetalle(original, id, { fecha, sello });
    expect(r.sello).toBeNull();
    expect(r.selloFallido).toBe(true);
    const [firma] = await verificarFirmas(r.datos);
    expect(firma).toEqual({ firmante: 'EMPRESA DE PRUEBAS SL', integra: true, cubreTodo: true });
    expect(latin1(r.datos)).not.toContain('no es un token');
  }
  // Cortar es cortar: no se firma sin sello a escondidas.
  const corte = new AbortController();
  const cortado = await firmarPdfConDetalle(original, id, {
    fecha,
    signal: corte.signal,
    sello: async () => {
      corte.abort();
      throw new DOMException('cortado', 'AbortError');
    },
  }).catch((e: unknown) => e);
  expect(cortado).toBeInstanceOf(DOMException);
});

test('el token de una autoridad de verdad (openssl ts) del corpus cubre la firma', async () => {
  const pdf = await leer(CORPUS, 'firmado-en-el-dispositivo-visible-con-sello.pdf');
  const [firma] = await verificarFirmas(pdf);
  expect(firma).toMatchObject({
    firmante: 'EMPRESA DE PRUEBAS SL',
    integra: true,
    cubreTodo: true,
  });
  expect(firma!.sello?.cubreFirma).toBe(true);
  // Y es visible: tiene recuadro y su apariencia dice quién y cuándo.
  const texto = latin1(pdf);
  expect(texto).toContain('(Firmado por EMPRESA DE PRUEBAS SL) Tj');
  expect(texto).toContain('(2026-11-23 10:00 UTC) Tj');
});

test('leerSello y comprobarSello: la hora y qué huella; lo demás se rechaza', async () => {
  const h = await sha256(ascii('firma'));
  const t = tokenDePrueba(h);
  expect(leerSello(t).huella).toEqual(h);
  expect(comprobarSello(t, h).toISOString()).toBe('2026-11-23T10:00:30.000Z');
  expect(() => comprobarSello(t, new Uint8Array(32))).toThrow(ErrorSello);
  expect(() => comprobarSello(tokenDePrueba(h, '1.3.14.3.2.26'), h)).toThrow(ErrorSello);
  expect(() => leerSello(ascii('basura'))).toThrow(ErrorSello);
  expect(motivoFirmaLocal(new ErrorSello('x'))).toBe('fallo');
});

test('el cliente del BFF manda SOLO {resumen} en base64 y lee el token', async () => {
  const llamadas: { url: string; init: RequestInit | undefined }[] = [];
  const h = await sha256(ascii('firma'));
  const token = tokenDePrueba(h);
  const falso = (async (url: string, init?: RequestInit) => {
    llamadas.push({ url, init });
    if (init?.method === 'POST')
      return Response.json({ token: btoa(String.fromCharCode(...token)) });
    return Response.json({ disponible: true, autoridad: 'tsa.example' });
  }) as unknown as typeof fetch;
  expect(await selloDisponible(undefined, falso)).toEqual({
    disponible: true,
    autoridad: 'tsa.example',
  });
  expect(await pedirSelloAlServidor(falso)(h)).toEqual(token);
  const post = llamadas.find((l) => l.init?.method === 'POST')!;
  expect(post.url).toBe('/api/pdf-sello');
  expect(JSON.parse(String(post.init!.body))).toEqual({
    resumen: btoa(String.fromCharCode(...h)),
  });
  // Nada que no sea una huella SHA-256 sale de aquí.
  await expect(pedirSelloAlServidor(falso)(new Uint8Array(64))).rejects.toThrow(ErrorSello);
  // Sin autoridad (o sin saberlo), no hay sello: la pantalla lo dice.
  const sin = (async () => new Response('', { status: 404 })) as unknown as typeof fetch;
  expect(await selloDisponible(undefined, sin)).toEqual({ disponible: false, autoridad: '' });
  const caido = (async () => {
    throw new TypeError('red');
  }) as unknown as typeof fetch;
  expect((await selloDisponible(undefined, caido)).disponible).toBe(false);
});

test('firma visible: la página y el recuadro elegidos, con la apariencia del servidor', async () => {
  const id = await leerPkcs12(await leer(P12, 'clasico.p12'), 'secreta');
  const original = await leer(CORPUS, 'sin-firmas.pdf');
  const paginas = await (await DocumentoPdf.abrir(original)).paginas();
  expect(paginas).toHaveLength(2);
  const rect = rectFirma('abajoIzquierda', paginas[1]!.caja);
  const trazos: [number, number][][] = [
    [
      [rect[0] + 10, rect[1] + 40],
      [rect[0] + 60, rect[1] + 50],
      [rect[0] + 120, rect[1] + 30],
    ],
  ];
  const r = await firmarPdfConDetalle(original, id, {
    fecha,
    visible: { pagina: 2, rect, trazos },
  });
  const anexo = latin1(r.datos.subarray(original.length));
  // El widget cuelga de la página 2, con su recuadro (no el 0 0 0 0 de la invisible).
  expect(anexo).toContain(`/P ${paginas[1]!.n} 0 R`);
  expect(anexo).toContain(`/Rect [${rect.join(' ')}]`);
  expect(anexo).not.toContain('/Rect [0 0 0 0]');
  // El dibujo: fondo, borde, la rúbrica en coordenadas de SU caja y el texto.
  expect(anexo).toContain('/Subtype /Form /FormType 1 /BBox [0 0 240 74]');
  expect(anexo).toContain('/BaseFont /Helvetica /Encoding /WinAnsiEncoding');
  expect(anexo).toContain('q 0.98 0.98 0.97 rg 0 0 240 74 re f');
  expect(anexo).toContain('10 40 m 60 50 l 120 30 l\nS');
  expect(anexo).toContain('(Firmado por EMPRESA DE PRUEBAS SL) Tj');
  expect(anexo).toContain('(2026-11-23 10:00 UTC) Tj');
  // La página 2 reescrita lleva la anotación, y el PDF se vuelve a leer y verifica.
  const doc = await DocumentoPdf.abrir(r.datos);
  const pagina2 = await doc.objeto(paginas[1]!.n);
  expect(pagina2 instanceof Map && Array.isArray(pagina2.get('Annots'))).toBe(true);
  expect(await verificarFirmas(r.datos)).toEqual([
    { firmante: 'EMPRESA DE PRUEBAS SL', integra: true, cubreTodo: true },
  ]);

  // Un nombre con paréntesis y fuera de WinAnsi no rompe el flujo.
  const raro = await firmarPdfConDetalle(original, id, {
    fecha,
    nombre: 'Ana (Δ) \\ Pérez',
    visible: { pagina: 1, rect: rectFirma('arribaDerecha', paginas[0]!.caja) },
  });
  expect(latin1(raro.datos)).toContain('(Firmado por Ana \\(?\\) \\\\ P\xe9rez) Tj');

  // Fuera de la página, o en una que no existe: se dice, no se escribe nada raro.
  for (const visible of [
    { pagina: 3, rect },
    { pagina: 1, rect: [-50, -50, 10, 10] as [number, number, number, number] },
    { pagina: 1, rect: [10, 10, 10.5, 80] as [number, number, number, number] },
  ]) {
    const e = await firmarPdfConDetalle(original, id, { fecha, visible }).catch((x: unknown) => x);
    expect(e).toBeInstanceOf(ErrorPdf);
    expect(motivoFirmaLocal(e)).toBe('pagina');
  }
});

test('en una página girada la firma cae donde se ve y sale derecha', async () => {
  const id = await leerPkcs12(await leer(P12, 'moderno.p12'), 'secreta');
  // Un A4 vertical con un /Rotate que hereda del árbol y un recorte propio.
  const objetos = [
    '<</Type /Catalog /Pages 2 0 R>>',
    '<</Type /Pages /Kids [3 0 R] /Count 1 /Rotate -270 /MediaBox [0 0 595 842]>>',
    '<</Type /Page /Parent 2 0 R /CropBox [20 30 900 800]>>',
  ];
  let pdf = '%PDF-1.7\n';
  const sitios = objetos.map((o, i) => {
    const en = pdf.length;
    pdf += `${i + 1} 0 obj\n${o}\nendobj\n`;
    return `${String(en).padStart(10, '0')} 00000 n \n`;
  });
  const xref = pdf.length;
  pdf += `xref\n0 4\n0000000000 65535 f \n${sitios.join('')}trailer\n<</Size 4 /Root 1 0 R>>\nstartxref\n${xref}\n%%EOF\n`;
  const original = ascii(pdf);
  const [pagina] = await (await DocumentoPdf.abrir(original)).paginas();
  expect(pagina).toEqual({ n: 3, caja: [20, 30, 595, 800], rotacion: 90 });

  const [visible] = await colocarFirma(original, {
    pagina: 1,
    posicion: 'abajoIzquierda',
    trazos: [
      [
        [0, 0],
        [480, 148],
      ],
    ],
  });
  expect(visible!.rect).toEqual([465, 86, 539, 326]);
  const r = await firmarPdfConDetalle(original, id, { fecha, visible });
  const anexo = latin1(r.datos.subarray(original.length));
  // La caja es la de la hoja como se ve, y la /Matrix la gira a su sitio.
  expect(anexo).toContain('/BBox [0 0 240 74] /Matrix [0 1 -1 0 74 0]');
  expect(anexo).toContain('0 74 m 240 0 l\nS');
  expect(anexo).toContain('/MK <</R 90>>');
  expect((await verificarFirmas(r.datos))[0]).toMatchObject({ integra: true, cubreTodo: true });
});

/** Un PDF de tabla clásica con las páginas que se digan (lo que añade cada una a su diccionario). */
function conPaginas(...hojas: string[]): Uint8Array<ArrayBuffer> {
  const kids = hojas.map((_, i) => `${i + 3} 0 R`).join(' ');
  const objetos = [
    '<</Type /Catalog /Pages 2 0 R>>',
    `<</Type /Pages /Kids [${kids}] /Count ${hojas.length} /MediaBox [0 0 595 842]>>`,
    ...hojas.map((h) => `<</Type /Page /Parent 2 0 R ${h}>>`),
  ];
  let pdf = '%PDF-1.7\n';
  const sitios = objetos.map((o, i) => {
    const en = pdf.length;
    pdf += `${i + 1} 0 obj\n${o}\nendobj\n`;
    return `${String(en).padStart(10, '0')} 00000 n \n`;
  });
  const n = objetos.length + 1;
  const xref = pdf.length;
  pdf += `xref\n0 ${n}\n0000000000 65535 f \n${sitios.join('')}trailer\n<</Size ${n} /Root 1 0 R>>\nstartxref\n${xref}\n%%EOF\n`;
  return ascii(pdf);
}

const APAISADA = '/MediaBox [0 0 842 595]';

test('en varias páginas es una sola firma: el campo en la primera y su dibujo, sellado, en las demás', async () => {
  const id = await leerPkcs12(await leer(P12, 'moderno.p12'), 'secreta');
  const original = conPaginas('', '', '/Rotate 90', APAISADA, '/MediaBox [0 0 200 300]');
  const sitios = await colocarFirma(original, {
    pagina: 4,
    paginas: '5,1-3',
    posicion: 'abajoDerecha',
  });
  // En el orden del documento, cada una en su hoja: girada, sale tumbada; si no cabe, encoge.
  expect(sitios.map((v) => v.pagina)).toEqual([1, 2, 3, 5]);
  expect(sitios[0]!.rect).toEqual(sitios[1]!.rect);
  const [visible, ...copias] = sitios;
  const r = await firmarPdfConDetalle(original, id, { fecha, visible, copias });
  const firmas = await verificarFirmas(r.datos);
  expect(firmas).toHaveLength(1);
  expect(firmas[0]).toMatchObject({ integra: true, cubreTodo: true });

  const doc = await DocumentoPdf.abrir(r.datos);
  const anotacion = async (pagina: number) => {
    const hoja = (await doc.objeto((await doc.paginas())[pagina - 1]!.n)) as Map<string, Obj>;
    const suyas = (await doc.resolver(hoja.get('Annots'))) as Obj[] | null;
    expect(suyas?.length ?? 0).toBeLessThan(2);
    return suyas ? ((await doc.resolver(suyas[0])) as Map<string, Obj>) : null;
  };
  const dice = (d: Map<string, Obj> | null, k: string) => serializar(d!.get(k)!);
  const campo = await anotacion(1);
  expect(dice(campo, 'Subtype')).toBe('/Widget');
  const aps = [dice(campo, 'AP')];
  for (const [i, pagina] of [2, 3, 5].entries()) {
    const copia = await anotacion(pagina);
    expect(dice(copia, 'Subtype')).toBe('/Stamp');
    expect(dice(copia, 'F')).toBe('644');
    expect(copia!.has('FT') || copia!.has('T') || copia!.has('V')).toBe(false);
    expect((copia!.get('Rect') as { v: string }[]).map((n) => Number(n.v))).toEqual(
      copias[i]!.rect,
    );
    expect(leerTextoPDF(copia!.get('Contents')!)).toBe(
      'Copia de la firma Sytue_Firma1: Firmado por EMPRESA DE PRUEBAS SL',
    );
    aps.push(dice(copia, 'AP'));
  }
  expect(await anotacion(4)).toBeNull();
  // El dibujo va una vez por tamaño y giro: el de la primera es el de la segunda.
  expect(aps[1]).toBe(aps[0]!);
  expect(new Set(aps).size).toBe(3);
  expect(latin1(r.datos).split('/Subtype /Form')).toHaveLength(4);
});

test('qué páginas: todas, solo las apaisadas como se ven, repetidas, o ninguna', async () => {
  const original = conPaginas('', APAISADA, `${APAISADA} /Rotate 270`, '/Rotate 90');
  const cuales = async (paginas: string) =>
    (await colocarFirma(original, { pagina: 1, paginas, posicion: 'abajoCentro' })).map(
      (v) => v.pagina,
    );
  expect(await cuales('')).toEqual([1, 2, 3, 4]);
  expect(await cuales(':apaisadas')).toEqual([2, 4]);
  expect(await cuales('3,1,3')).toEqual([1, 3]);
  for (const [mal, motivo] of [
    ['9', 'pagina'],
    ['dos', 'pagina'],
    ['1:apaisadas', 'ninguna'],
  ] as const) {
    const e = await cuales(mal).catch((x: unknown) => x);
    expect((e as ErrorPdf).motivo).toBe(motivo);
  }
});

test('una página del revés lleva su propio dibujo', async () => {
  const id = await leerPkcs12(await leer(P12, 'moderno.p12'), 'secreta');
  const original = conPaginas('', '/Rotate 180');
  const [visible, ...copias] = await colocarFirma(original, {
    pagina: 1,
    paginas: '',
    posicion: 'abajoCentro',
  });
  const r = await firmarPdfConDetalle(original, id, { fecha, visible, copias });
  const anexo = latin1(r.datos.subarray(original.length));
  expect(anexo.split('/Subtype /Form')).toHaveLength(3);
  expect(anexo).toContain('/Matrix [-1 0 0 -1 240 74]');
});

test('una copia no cae en una página que no hay, ni en una con otra generación', async () => {
  const id = await leerPkcs12(await leer(P12, 'moderno.p12'), 'secreta');
  const motivo = (pdf: Uint8Array<ArrayBuffer>, copias: FirmaVisible[]) =>
    firmarPdfConDetalle(pdf, id, { fecha, visible: { pagina: 1, rect: [9, 9, 99, 40] }, copias })
      .then(() => 'firmado')
      .catch((e: unknown) => (e as ErrorPdf).motivo);
  const pdf = conPaginas('', '');
  expect(await motivo(pdf, [{ pagina: 2, rect: [9, 9, 99, 40] }])).toBe('firmado');
  expect(await motivo(pdf, [{ pagina: 3, rect: [9, 9, 99, 40] }])).toBe('pagina');
  expect(await motivo(pdf, [{ pagina: 2, rect: [590, 9, 680, 40] }])).toBe('pagina');
  const suelta = await colocarFirma(pdf, { pagina: 3, posicion: 'abajoCentro' }).catch(
    (e: unknown) => motivoFirmaLocal(e),
  );
  expect(suelta).toBe('pagina');
  // El anexo la reescribiría con la generación 0, y lo que apunta a ella se quedaría colgando.
  const partes = latin1(pdf).split(' 00000 n ');
  const otra = `${partes.slice(0, 4).join(' 00000 n ')} 00001 n ${partes.slice(4).join(' 00000 n ')}`;
  const deOtra = ascii(otra.replace('4 0 obj', '4 1 obj').replace('4 0 R]', '4 1 R]'));
  expect(await motivo(deOtra, [])).toBe('firmado');
  expect(await motivo(deOtra, [{ pagina: 2, rect: [9, 9, 99, 40] }])).toBe('ilegible');
});

test('sobre un documento ya firmado, repetir el dibujo se pregunta; en una sola página, no', async () => {
  const id = await leerPkcs12(await leer(P12, 'moderno.p12'), 'secreta');
  const original = conPaginas('', '');
  const [visible, ...copias] = await colocarFirma(original, {
    pagina: 1,
    paginas: '',
    posicion: 'abajoIzquierda',
  });
  const una = (await firmarPdfConDetalle(original, id, { fecha, visible })).datos;
  // Otra firma en una sola página no toca la de antes.
  const otra = (await firmarPdfConDetalle(una, id, { fecha, visible })).datos;
  expect((await verificarFirmas(otra)).map((v) => v.integra)).toEqual([true, true]);
  const motivo = await firmarPdfConDetalle(una, id, { fecha, visible, copias }).catch(
    (e: unknown) => motivoFirmaLocal(e),
  );
  expect(motivo).toBe('invalidaFirmas');
  const si = await firmarPdfConDetalle(una, id, {
    fecha,
    visible,
    copias,
    invalidarFirmas: true,
  });
  expect((await verificarFirmas(si.datos)).map((v) => v.integra)).toEqual([true, true]);
  // Sin recuadro no hay nada que repetir.
  const sin = await firmarPdfConDetalle(una, id, { fecha, copias });
  expect(latin1(sin.datos)).not.toContain('Copia de la firma');
});

test('un recuadro nuevo tras una certificación se pregunta; invisible, se firma', async () => {
  const id = await leerPkcs12(await leer(P12, 'moderno.p12'), 'secreta');
  const original = await leer(CORPUS, 'certificacion-p2-con-segunda-firma.pdf');
  const [visible] = await colocarFirma(original, { pagina: 1, posicion: 'arribaDerecha' });
  const motivo = await firmarPdfConDetalle(original, id, { fecha, visible }).catch((e: unknown) =>
    motivoFirmaLocal(e),
  );
  expect(motivo).toBe('invalidaFirmas');
  const si = await firmarPdfConDetalle(original, id, { fecha, visible, invalidarFirmas: true });
  expect((await verificarFirmas(si.datos)).at(-1)?.cubreTodo).toBe(true);
  const sin = await firmarPdfConDetalle(original, id, { fecha });
  expect((await verificarFirmas(sin.datos)).at(-1)?.cubreTodo).toBe(true);
  // Sin /P vale 2, el de por defecto: pregunta, no se cierra del todo.
  const sinP = ascii(latin1(original).replace('/P 2', '    '));
  const deSerie = await firmarPdfConDetalle(sinP, id, { fecha, visible }).catch((e: unknown) =>
    motivoFirmaLocal(e),
  );
  expect(deSerie).toBe('invalidaFirmas');
});

test('con el motor, el recuadro es el suyo; si falla, el de siempre', async () => {
  const id = await leerPkcs12(await leer(P12, 'clasico.p12'), 'secreta');
  const original = await leer(CORPUS, 'sin-firmas-flujos.pdf');
  const [pagina] = await (await DocumentoPdf.abrir(original)).paginas();
  const visible = { pagina: 1, rect: rectFirma('abajoIzquierda', pagina!.caja) };
  const pedido: RecuadroDeFirma[] = [];
  const r = await firmarPdfConDetalle(original, id, {
    fecha,
    nombre: 'Νίκος',
    visible,
    dibujar: async (q) => {
      pedido.push(q);
      return [
        ascii(
          `<</Type /XObject /Subtype /Form /BBox [0 0 1 1] /F ${q.primero + 1} 0 R /Length 3>>\nstream\nq Q\nendstream`,
        ),
        new Uint8Array([...ascii('<</Length 3>>\nstream\n'), 0, 200, 255, ...ascii('\nendstream')]),
      ];
    },
  });
  expect(pedido).toEqual([
    {
      nombre: 'Νίκος',
      fecha,
      rect: visible.rect,
      trazos: [],
      giro: 0,
      primero: pedido[0]!.primero,
    },
  ]);
  // Los dos objetos entran con su número y la tabla los encuentra, byte a byte.
  const { primero } = pedido[0]!;
  const doc = await DocumentoPdf.abrir(r.datos);
  expect(doc.maxObjeto()).toBeGreaterThan(primero);
  const anexo = latin1(r.datos.subarray(original.length));
  expect(anexo).toContain(`/AP <</N ${primero} 0 R>>`);
  expect(anexo).toContain(
    `\n${primero + 1} 0 obj\n<</Length 3>>\nstream\n\u0000\u00c8\u00ff\nendstream`,
  );
  expect(anexo).not.toContain('Firmado por');
  expect((await verificarFirmas(r.datos))[0]).toMatchObject({ integra: true, cubreTodo: true });

  // Un motor que no llega a cargar no impide firmar.
  const sin = await firmarPdfConDetalle(original, id, {
    fecha,
    visible,
    dibujar: () => Promise.reject(new Error('sin red')),
  });
  expect(latin1(sin.datos)).toContain('(Firmado por EMPRESA DE PRUEBAS SL) Tj');
  expect(cabeEnWinAnsi('Ana Pérez')).toBe(true);
  expect(cabeEnWinAnsi('Łukasz')).toBe(false);
});

test('la firma invisible sigue siendo la de siempre (por defecto)', async () => {
  const id = await leerPkcs12(await leer(P12, 'moderno.p12'), 'secreta');
  const original = await leer(CORPUS, 'sin-firmas-flujos.pdf');
  const r = await firmarPdfConDetalle(original, id, { fecha });
  const anexo = latin1(r.datos.subarray(original.length));
  expect(anexo).toContain('/Rect [0 0 0 0]');
  expect(anexo).toContain('/BBox [0 0 0 0] /Length 0');
  expect(anexo).not.toContain('Firmado por');
  expect(r.sello).toBeNull();
  expect(r.selloFallido).toBe(false);
});
