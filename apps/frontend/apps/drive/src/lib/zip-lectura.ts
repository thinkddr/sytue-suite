/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Mirar un ZIP por dentro y sacar ficheros, en la página y sin dependencias: el índice se
 * lee a mano y se descomprime con el `DecompressionStream` del navegador.
 *
 * El ZIP es hostil. Lo que dice su índice no se cree: se cuentan los bytes según salen y
 * se corta al pasar de lo declarado, del tope o de una razón de compresión que ningún
 * fichero de verdad alcanza («bomba» ZIP), se comprueba el CRC, y ninguna ruta sale de la
 * carpeta donde se extrae («zip slip»). Los mismos topes y las mismas rutas que la nativa
 * (`apps/fyne/apps/drive/zipdentro.go`, casos de `testdata/mejoras.json`).
 */
import { crc32, RutasZip } from '@sytue/ui/browser/zip';

export const MAX_ENTRADAS = 5000;
/** Lo que se descomprime de una vez, en memoria: una entrada o el ZIP entero. */
export const MAX_DESCOMPRIMIDO = 256 * 1024 * 1024;
/** Deflate no pasa de unas 1032 veces; un texto muy repetitivo ronda 100. */
export const MAX_RAZON = 200;
/** Por debajo de esto la razón no dice nada: un megabyte de ceros es inofensivo. */
const RAZON_DESDE = 1024 * 1024;

export type FalloZip = 'ilegible' | 'grande' | 'cifrado';
export class ErrorZip extends Error {
  constructor(readonly motivo: FalloZip) {
    super('drive_zip_' + motivo);
    this.name = 'ErrorZip';
  }
}

export interface EntradaLeida {
  /** Ya saneada: relativa, con «/», sin `..` ni letras de unidad. */
  ruta: string;
  carpeta: boolean;
  tamano: number;
  fecha?: Date;
  cifrada: boolean;
  /** Dónde está dentro del ZIP. */
  readonly pos: { local: number; comprimido: number; metodo: number; crc: number };
}

/**
 * La ruta de una entrada, segura para extraer: `..`, `.` y segmentos vacíos fuera, «\»
 * como «/», y cada segmento con las reglas del ZIP que se arma al descargar. Vacía si no
 * queda nada.
 */
export function rutaSegura(nombre: string): string {
  return nombre
    .replaceAll('\\', '/')
    .replace(/^[A-Za-z]:/, '')
    .split('/')
    .map((x) => x.trim())
    .filter((x) => x !== '' && x !== '.' && x !== '..')
    .map((x) => RutasZip.segmento(x))
    .join('/');
}

function textoDe(bytes: Uint8Array): string {
  try {
    return new TextDecoder('utf-8', { fatal: true }).decode(bytes);
  } catch {
    // Un ZIP antiguo de Windows, sin UTF-8: se ven los nombres aunque baile algún acento.
    return new TextDecoder('windows-1252').decode(bytes);
  }
}

export function pasaDeRazon(comprimido: number, salida: number): boolean {
  return salida > RAZON_DESDE && salida > comprimido * MAX_RAZON;
}

/** Lee el índice (sin descomprimir nada). Lanza {@link ErrorZip} si no es un ZIP sano. */
export async function abrirZip(zip: Blob): Promise<EntradaLeida[]> {
  const ilegible = (): never => {
    throw new ErrorZip('ilegible');
  };
  const cola = Math.max(0, zip.size - 22 - 0xffff),
    fin = new DataView(await zip.slice(cola).arrayBuffer());
  let i = fin.byteLength - 22;
  while (i >= 0 && fin.getUint32(i, true) !== 0x06054b50) i--;
  if (i < 0) return ilegible();
  const cuantas = fin.getUint16(i + 10, true),
    tamano = fin.getUint32(i + 12, true),
    posicion = fin.getUint32(i + 16, true);
  if (cuantas > MAX_ENTRADAS) throw new ErrorZip('grande');
  // ZIP64 (más de 4 GiB) se marca con unos: aquí no cabría de ningún modo.
  if (posicion === 0xffffffff || tamano === 0xffffffff) throw new ErrorZip('grande');
  if (posicion + tamano > cola + i) return ilegible();
  const bytes = new Uint8Array(await zip.slice(posicion, posicion + tamano).arrayBuffer()),
    vista = new DataView(bytes.buffer),
    out: EntradaLeida[] = [];
  let p = 0;
  for (let n = 0; n < cuantas; n++) {
    if (p + 46 > bytes.length || vista.getUint32(p, true) !== 0x02014b50) return ilegible();
    const nombreLargo = vista.getUint16(p + 28, true),
      siguiente =
        p + 46 + nombreLargo + vista.getUint16(p + 30, true) + vista.getUint16(p + 32, true);
    if (siguiente > bytes.length) return ilegible();
    const nombre = textoDe(bytes.subarray(p + 46, p + 46 + nombreLargo)),
      ruta = rutaSegura(nombre),
      hora = vista.getUint16(p + 12, true),
      dia = vista.getUint16(p + 14, true);
    if (ruta)
      out.push({
        ruta,
        carpeta: /[/\\]$/.test(nombre),
        tamano: vista.getUint32(p + 24, true),
        ...(dia
          ? {
              fecha: new Date(
                1980 + (dia >> 9),
                ((dia >> 5) & 15) - 1,
                dia & 31,
                hora >> 11,
                (hora >> 5) & 63,
                (hora & 31) * 2,
              ),
            }
          : {}),
        cifrada: (vista.getUint16(p + 8, true) & 1) !== 0,
        pos: {
          local: vista.getUint32(p + 42, true),
          comprimido: vista.getUint32(p + 20, true),
          metodo: vista.getUint16(p + 10, true),
          crc: vista.getUint32(p + 16, true),
        },
      });
    p = siguiente;
  }
  return out;
}

/** Saca una entrada. `maximo` es lo que queda del tope cuando se sacan varias. */
export async function extraer(
  zip: Blob,
  entrada: EntradaLeida,
  maximo = MAX_DESCOMPRIMIDO,
  signal?: AbortSignal,
): Promise<Uint8Array<ArrayBuffer>> {
  const { local, comprimido, metodo, crc } = entrada.pos;
  if (entrada.cifrada) throw new ErrorZip('cifrado');
  if (entrada.tamano > maximo || pasaDeRazon(comprimido, entrada.tamano))
    throw new ErrorZip('grande');
  if (metodo !== 0 && metodo !== 8) throw new ErrorZip('ilegible');
  const cab = new DataView(await zip.slice(local, local + 30).arrayBuffer());
  if (cab.byteLength < 30 || cab.getUint32(0, true) !== 0x04034b50) throw new ErrorZip('ilegible');
  const desde = local + 30 + cab.getUint16(26, true) + cab.getUint16(28, true),
    trozo = zip.slice(desde, desde + comprimido);
  if (trozo.size !== comprimido) throw new ErrorZip('ilegible');
  const salida = new Uint8Array(entrada.tamano);
  let n = 0;
  try {
    const lector = (
      metodo === 0
        ? trozo.stream()
        : trozo.stream().pipeThrough(new DecompressionStream('deflate-raw'))
    ).getReader();
    for (;;) {
      signal?.throwIfAborted();
      const { done, value } = await lector.read();
      if (done) break;
      // Más de lo que el índice decía: miente, y no se sigue descomprimiendo.
      if (n + value.length > salida.length) {
        await lector.cancel().catch(() => undefined);
        throw new ErrorZip('ilegible');
      }
      salida.set(value, n);
      n += value.length;
    }
  } catch (error) {
    signal?.throwIfAborted();
    if (error instanceof ErrorZip) throw error;
    throw new ErrorZip('ilegible');
  }
  if (n !== salida.length || crc32(salida) !== crc) throw new ErrorZip('ilegible');
  return salida;
}
