// Los casos comunes con la app nativa (`mejoras_test.go`): renombrar varios, afinar la
// búsqueda, qué ocupa y qué está repetido, Markdown, CSV, ZIP y comparar versiones.
import { describe, expect, test } from 'bun:test';
import type { Trozo } from '@sytue/ai';
import { fitPrivateDriveName, freePrivateDriveName } from '@sytue/offline/vault/drive';
import { crc32, zipAlmacenado } from '@sytue/ui/browser/zip';
import casos from '../../../../../fyne/apps/drive/testdata/mejoras.json';
import { pasaFiltro, SIN_FILTRO, type FiltroBusqueda } from './busqueda.js';
import { compararTextos } from './comparar.js';
import { duplicadosDe, repartoDe, type Ocupante } from './espacio.js';
import {
  cerrarTexto,
  escribirTabla,
  leerMarkdown,
  leerTabla,
  leerTexto,
  TOPE_FILAS,
} from './lectura.js';
import { ordenDeCambio, renombrarVarios, type ConNombre, type ReglaNombre } from './nombres.js';
import {
  abrirZip,
  ErrorZip,
  extraer,
  MAX_DESCOMPRIMIDO,
  pasaDeRazon,
  rutaSegura,
} from '@sytue/ui/browser/zip-lectura';

const conNombre = (s: string, i: number, quien: string): ConNombre => ({
  id: quien + i,
  padre: 'p',
  nombre: s.slice(2),
  carpeta: s.startsWith('d:'),
});

describe('renombrar varios', () => {
  for (const c of casos.renombrar)
    test(c.nota, () => {
      const filas = renombrarVarios(
        c.elegidos.map((s, i) => conNombre(s, i, 'e')),
        c.ocupados.map((s, i) => conNombre(s, i, 'o')),
        c.regla as ReglaNombre,
      );
      expect(filas.map((f) => f.nuevo)).toEqual(c.nuevos);
      expect(filas.map((f) => f.problema as string)).toEqual(c.problemas);
      expect(ordenDeCambio(filas).map((f) => Number(f.id.slice(1)))).toEqual(c.orden);
    });
});

test('afinar la búsqueda', () => {
  const ahora = new Date(casos.busqueda.ahora);
  for (const c of casos.busqueda.casos as {
    fecha?: string;
    tamano?: string;
    aqui?: boolean;
    en?: string;
    ruta?: string;
    modificado?: string;
    bytes?: number;
    carpeta?: boolean;
    pasa: boolean;
  }[]) {
    const filtro = {
      ...SIN_FILTRO,
      ...(c.fecha ? { fecha: c.fecha } : {}),
      ...(c.tamano ? { tamano: c.tamano } : {}),
      aqui: !!c.aqui,
    } as FiltroBusqueda;
    const el = {
      path: c.ruta ?? '/x',
      isDirectory: !!c.carpeta,
      ...(c.bytes === undefined ? {} : { size: c.bytes }),
      ...(c.modificado ? { modifiedAt: new Date(c.modificado).toISOString() } : {}),
    };
    expect({ ...c, pasa: pasaFiltro(el, filtro, c.en ?? '/', ahora) }).toEqual(c);
  }
});

test('qué ocupa y qué está repetido', () => {
  const e = casos.espacio;
  const ficheros = e.ficheros.map((f): Ocupante => ({
    path: f.ruta,
    name: f.ruta.slice(f.ruta.lastIndexOf('/') + 1),
    isDirectory: false,
    size: f.bytes,
    modifiedAt: f.modificado,
    checksum: f.suma,
  }));
  const r = repartoDe(ficheros);
  expect(r.total).toBe(e.total);
  expect(r.mayores.slice(0, e.mayores.length).map((x) => x.path)).toEqual(e.mayores);
  expect(r.tipos.map((t) => `${t.tipo}:${t.bytes}:${t.cuantos}`)).toEqual(e.tipos);
  expect(duplicadosDe(ficheros).map((g) => g.map((x) => x.path))).toEqual(e.duplicados);
});

const plano = (ts: Trozo[]): string =>
  ts.map((t) => (t.negrita ? `[${t.texto}]` : t.cursiva ? `/${t.texto}/` : t.texto)).join('');

test('Markdown con formato, sin HTML ni nada que se cargue', () => {
  for (const c of casos.markdown)
    expect(
      leerMarkdown(c.texto).map((b) =>
        b.tipo === 'raya'
          ? 'raya'
          : b.tipo === 'codigo'
            ? 'codigo:' + b.texto.replaceAll('\n', '|')
            : b.tipo === 'li'
              ? `li${b.nivel}${b.marca}:${plano(b.trozos)}`
              : `${b.tipo}:${plano(b.trozos)}`,
      ),
    ).toEqual(c.bloques);
  // Un megabyte hecho para que buscarle marcas no acabe nunca.
  const inicio = performance.now();
  leerMarkdown('['.repeat(1_000_000));
  leerMarkdown('# ' + '#'.repeat(500_000) + 'x');
  expect(performance.now() - inicio).toBeLessThan(2000);
});

test('un CSV como tabla y el listado como CSV', () => {
  for (const c of casos.tabla) expect(leerTabla(c.texto).filas).toEqual(c.filas);
  const larga = leerTabla('a\n'.repeat(TOPE_FILAS + 5));
  expect(larga.filas).toHaveLength(TOPE_FILAS);
  expect(larga.recortada).toBe(true);
  expect(escribirTabla(casos.csv.filas)).toBe(casos.csv.texto);
});

test('un texto vuelve a guardarse como estaba escrito', () => {
  for (const c of casos.forma) {
    const { texto, forma } = leerTexto(new TextEncoder().encode(c.fichero));
    expect({ texto, ...forma }).toEqual({ texto: c.texto, bom: c.bom, crlf: c.crlf });
    expect(cerrarTexto(texto, forma)).toBe(c.fichero);
  }
  expect(() => leerTexto(new Uint8Array([0x61, 0xe9, 0x62]))).toThrow();
});

test('comparar dos versiones línea a línea', () => {
  const marca = { igual: ' ', quitada: '-', anadida: '+' };
  for (const c of casos.comparar)
    expect(compararTextos(c.antes, c.despues).map((l) => marca[l.tipo] + l.texto)).toEqual(
      c.lineas,
    );
});

describe('un ZIP por dentro', () => {
  const texto = (b: Uint8Array): string => new TextDecoder().decode(b);
  /** Un ZIP con una entrada deflate, cuyo índice declara `declara` bytes. */
  async function comprimido(nombre: string, datos: Uint8Array<ArrayBuffer>, declara: number) {
    const crudo = new Uint8Array(
      await new Response(
        new Blob([datos]).stream().pipeThrough(new CompressionStream('deflate-raw')),
      ).arrayBuffer(),
    );
    const n = new TextEncoder().encode(nombre),
      local = new DataView(new ArrayBuffer(30)),
      central = new DataView(new ArrayBuffer(46)),
      fin = new DataView(new ArrayBuffer(22));
    local.setUint32(0, 0x04034b50, true);
    local.setUint16(8, 8, true);
    local.setUint16(26, n.length, true);
    central.setUint32(0, 0x02014b50, true);
    central.setUint16(10, 8, true);
    central.setUint32(16, crc32(datos), true);
    central.setUint32(20, crudo.length, true);
    central.setUint32(24, declara, true);
    central.setUint16(28, n.length, true);
    fin.setUint32(0, 0x06054b50, true);
    fin.setUint16(8, 1, true);
    fin.setUint16(10, 1, true);
    fin.setUint32(12, 46 + n.length, true);
    fin.setUint32(16, 30 + n.length + crudo.length, true);
    return new Blob([local.buffer, n, crudo, central.buffer, n, fin.buffer]);
  }
  const motivo = (p: Promise<unknown>): Promise<string> =>
    p.then(
      () => 'sin fallo',
      (e: unknown) => (e instanceof ErrorZip ? e.motivo : String(e)),
    );

  test('las rutas no salen de la carpeta', () => {
    for (const [mala, buena] of Object.entries(casos.rutasZip))
      expect(rutaSegura(mala)).toBe(buena);
  });
  test('la razón de compresión', () => {
    for (const c of casos.razonZip) expect(pasaDeRazon(c.comprimido, c.salida)).toBe(c.pasa);
  });
  test('se lista y se saca lo que arma la propia Drive, y lo comprimido', async () => {
    const suyo = await zipAlmacenado([
      { ruta: 'Fotos/' },
      { ruta: 'Fotos/a.txt', datos: new Blob(['hola']), fecha: new Date(2026, 3, 5, 10, 20, 30) },
    ]);
    const entradas = await abrirZip(suyo);
    expect(entradas.map((e) => [e.ruta, e.carpeta, e.tamano])).toEqual([
      ['Fotos', true, 0],
      ['Fotos/a.txt', false, 4],
    ]);
    expect(entradas[1]!.fecha?.getFullYear()).toBe(2026);
    expect(texto(await extraer(suyo, entradas[1]!))).toBe('hola');
    const datos = new TextEncoder().encode('ñandú '.repeat(5000));
    const z = await comprimido('../fuera.txt', datos, datos.length);
    const [e] = await abrirZip(z);
    expect(e!.ruta).toBe('fuera.txt');
    expect(await extraer(z, e!)).toEqual(datos);
  });
  test('el que miente, la bomba y el que no es un ZIP se paran', async () => {
    const ceros = new Uint8Array(3 * 1024 * 1024);
    const bomba = await comprimido('bomba', ceros, ceros.length);
    expect(await motivo(extraer(bomba, (await abrirZip(bomba))[0]!))).toBe('grande');
    const miente = await comprimido('miente', ceros, 10);
    expect(await motivo(extraer(miente, (await abrirZip(miente))[0]!))).toBe('ilegible');
    const enorme = await comprimido('enorme', new Uint8Array(10), MAX_DESCOMPRIMIDO + 1);
    expect(await motivo(extraer(enorme, (await abrirZip(enorme))[0]!))).toBe('grande');
    expect(await motivo(abrirZip(new Blob(['no es un zip'])))).toBe('ilegible');
    expect(await motivo(abrirZip(new Blob([])))).toBe('ilegible');
  });
});

test('los nombres del disco se ajustan a los de Drive, y uno cogido lleva número', () => {
  for (const c of casos.ajustar) expect(fitPrivateDriveName(c.de)).toBe(c.ajustado);
  for (const c of casos.libres)
    expect(freePrivateDriveName(c.de, new Set(c.cogidos))).toBe(c.libre);
});
