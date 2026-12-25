/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Un ZIP sin compresión (método 0, «almacenado») armado en el navegador.
 *
 * Existe para lo que la bóveda cifra —la descarga en lote de Drive y los adjuntos de un
 * correo—: ningún servicio ve esos ficheros, así que el ZIP se arma aquí con los que ya se
 * han descifrado en la página. Sin comprimir porque casi todo lo que se guarda o se adjunta
 * ya va comprimido (PDF, JPEG, vídeo, .docx) y comprimir otra vez en el hilo de la página
 * gasta CPU para ganar poco; y sin dependencias, porque un empaquetador de terceros es más
 * superficie que este centenar de líneas.
 *
 * Sin ZIP64: quien llama acota el total muy por debajo de 4 GiB y las entradas por
 * debajo de 65.535, y aquí se comprueba igualmente antes de escribir una cabecera que
 * no cabría en sus 32 bits.
 */

/** Una entrada: un fichero con sus bytes, o una carpeta (sin `datos`, ruta acabada en «/»). */
export interface EntradaZip {
  ruta: string;
  datos?: Blob;
  fecha?: Date;
}

const TABLA_CRC = (() => {
  const tabla = new Uint32Array(256);
  for (let n = 0; n < 256; n++) {
    let c = n;
    for (let k = 0; k < 8; k++) c = c & 1 ? 0xedb88320 ^ (c >>> 1) : c >>> 1;
    tabla[n] = c >>> 0;
  }
  return tabla;
})();

/** CRC-32 de ZIP (el de IEEE 802.3, polinomio reflejado 0xEDB88320). */
export function crc32(bytes: Uint8Array): number {
  let c = 0xffffffff;
  for (let i = 0; i < bytes.length; i++) c = TABLA_CRC[(c ^ bytes[i]!) & 0xff]! ^ (c >>> 8);
  return (c ^ 0xffffffff) >>> 0;
}

/** Fecha y hora de MS-DOS, en hora local como la escriben los compresores habituales. */
function horaDos(fecha: Date | undefined): { hora: number; dia: number } {
  const f = fecha && !Number.isNaN(fecha.getTime()) ? fecha : new Date();
  if (f.getFullYear() < 1980) return { hora: 0, dia: (1 << 5) | 1 };
  return {
    hora: (f.getHours() << 11) | (f.getMinutes() << 5) | (f.getSeconds() >> 1),
    dia: ((Math.min(f.getFullYear(), 2107) - 1980) << 9) | ((f.getMonth() + 1) << 5) | f.getDate(),
  };
}

const MAX_32 = 0xffffffff;
/** Bit 11 de las banderas: el nombre va en UTF-8 (sin él, cada sistema lo lee a su modo). */
const UTF8 = 0x0800;

/**
 * Arma el ZIP. Cada fichero se lee una vez para su CRC y sus bytes se ponen a cero en
 * cuanto se calcula (son contenido descifrado); el ZIP guarda el `Blob`, no una copia.
 * `comprobar` se llama entre entradas para cortar si la vista se cerró o se canceló.
 */
export async function zipAlmacenado(entradas: EntradaZip[], comprobar?: () => void): Promise<Blob> {
  if (entradas.length > 0xffff) throw new RangeError('zip: demasiadas entradas');
  const codificador = new TextEncoder();
  const partes: BlobPart[] = [];
  const central: Uint8Array<ArrayBuffer>[] = [];
  let posicion = 0;
  for (const entrada of entradas) {
    comprobar?.();
    const carpeta = !entrada.datos;
    const nombre = codificador.encode(
      carpeta && !entrada.ruta.endsWith('/') ? entrada.ruta + '/' : entrada.ruta,
    );
    if (nombre.length > 0xffff) throw new RangeError('zip: nombre demasiado largo');
    let crc = 0,
      tamano = 0;
    if (entrada.datos) {
      const bytes = new Uint8Array(await entrada.datos.arrayBuffer());
      crc = crc32(bytes);
      tamano = bytes.length;
      bytes.fill(0);
    }
    if (tamano > MAX_32 || posicion > MAX_32) throw new RangeError('zip: pasa de 4 GiB');
    const { hora, dia } = horaDos(entrada.fecha);
    const local = new DataView(new ArrayBuffer(30));
    local.setUint32(0, 0x04034b50, true);
    local.setUint16(4, carpeta ? 20 : 10, true);
    local.setUint16(6, UTF8, true);
    local.setUint16(8, 0, true);
    local.setUint16(10, hora, true);
    local.setUint16(12, dia, true);
    local.setUint32(14, crc, true);
    local.setUint32(18, tamano, true);
    local.setUint32(22, tamano, true);
    local.setUint16(26, nombre.length, true);
    local.setUint16(28, 0, true);
    partes.push(local.buffer, nombre);
    if (entrada.datos) partes.push(entrada.datos);

    const cabecera = new DataView(new ArrayBuffer(46));
    cabecera.setUint32(0, 0x02014b50, true);
    cabecera.setUint16(4, 20, true);
    cabecera.setUint16(6, carpeta ? 20 : 10, true);
    cabecera.setUint16(8, UTF8, true);
    cabecera.setUint16(10, 0, true);
    cabecera.setUint16(12, hora, true);
    cabecera.setUint16(14, dia, true);
    cabecera.setUint32(16, crc, true);
    cabecera.setUint32(20, tamano, true);
    cabecera.setUint32(24, tamano, true);
    cabecera.setUint16(28, nombre.length, true);
    // Atributo externo de MS-DOS: 0x10 marca la carpeta para quien no mira la «/» final.
    cabecera.setUint32(38, carpeta ? 0x10 : 0, true);
    cabecera.setUint32(42, posicion, true);
    central.push(new Uint8Array(cabecera.buffer), nombre);
    posicion += 30 + nombre.length + tamano;
  }
  comprobar?.();
  const tamanoCentral = central.reduce((suma, parte) => suma + parte.length, 0);
  if (posicion + tamanoCentral > MAX_32) throw new RangeError('zip: pasa de 4 GiB');
  const fin = new DataView(new ArrayBuffer(22));
  fin.setUint32(0, 0x06054b50, true);
  fin.setUint16(8, entradas.length, true);
  fin.setUint16(10, entradas.length, true);
  fin.setUint32(12, tamanoCentral, true);
  fin.setUint32(16, posicion, true);
  return new Blob([...partes, ...central, fin.buffer], { type: 'application/zip' });
}

/**
 * Nombres dentro del ZIP: un segmento por nombre, sin nada que un descompresor pueda leer
 * como otra ruta. El nombre lo pone quien sube el fichero o quien manda el correo, y un
 * «../../.bashrc» o un «C:\…» no pueden escapar de la carpeta donde se descomprime
 * (zip slip). Y como Drive deja dos «Acta.pdf» en sitios que aquí acaban en la misma
 * carpeta (dos seleccionados de búsquedas distintas), el segundo pasa a «Acta (2).pdf»
 * en vez de pisar al primero al descomprimir.
 *
 * Las reglas son las del ZIP que arma Fyne en el dispositivo (`DriveZipPath` y
 * `UniqueDriveZipNames` de `apps/nucleo/storage/drive_zip.go`): controles y «:» pasan a
 * «_», igual que lo demás que Windows no admite (su explorador se salta esas entradas al
 * descomprimir, y el fichero falta sin más), y dos nombres chocan si son iguales en NFC y
 * sin mayúsculas, que es como los juntan Windows y macOS al descomprimir. Aquí además «/» y
 * «\» de un nombre pasan a «_»: un nombre es un solo segmento, nunca una subcarpeta.
 */
export class RutasZip {
  private usadas = new Set<string>();

  static segmento(nombre: string): string {
    // eslint-disable-next-line no-control-regex -- quitar controles es justo lo que se busca
    const limpio = nombre.replace(/[/\\:\u0000-\u001f\u007f]/g, '_').trim();
    return !limpio || limpio === '.' || limpio === '..' ? '_' : limpio;
  }

  /** La ruta libre para `nombre` dentro de `padre` («» es la raíz; si no, acaba en «/»). */
  unica(padre: string, nombre: string): string {
    const base = paraWindows(RutasZip.segmento(nombre));
    const punto = base.lastIndexOf('.');
    const [raiz, extension] = punto > 0 ? [base.slice(0, punto), base.slice(punto)] : [base, ''];
    for (let n = 1; ; n++) {
      const ruta = padre + (n === 1 ? base : `${raiz} (${n})${extension}`);
      const clave = ruta.normalize('NFC').toLocaleLowerCase('und');
      if (!this.usadas.has(clave)) {
        this.usadas.add(clave);
        return ruta;
      }
    }
  }
}

/**
 * Un segmento que Windows puede guardar: lo que no admite y el punto final pasan a «_», y
 * un nombre de dispositivo («CON.txt») lleva uno antes de la extensión.
 */
function paraWindows(segmento: string): string {
  return segmento
    .replace(/[<>"|?*]/g, '_')
    .replace(/\.$/, '_')
    .replace(/^(con|prn|aux|nul|com[1-9]|lpt[1-9])(?= *(?:\.|$))/i, '$1_');
}

/** El nombre del ZIP: el de lo que empaqueta (una carpeta, el asunto) o `porDefecto`. */
export function nombreDelZip(nombre?: string, porDefecto = 'sytue-drive'): string {
  const base = nombre ? RutasZip.segmento(nombre).replace(/\.zip$/i, '') : '';
  return (base || porDefecto) + '.zip';
}
