/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import { crc32 } from '@sytue/ui/browser/zip';

export type EntradaLeida = { nombre: string; datos: Uint8Array; carpeta: boolean; utf8: boolean };

/**
 * Un lector de ZIP mínimo, como lee un descompresor: del directorio central al final del
 * fichero, y de cada entrada central a su cabecera local, que tiene que decir lo mismo.
 * Cada fichero se comprueba con su CRC. Solo para pruebas: lo usan las del ZIP y las del
 * navegador de la bóveda (`client/private-browser.test.ts`).
 */
export function leerZip(bytes: Uint8Array): EntradaLeida[] {
  const v = new DataView(bytes.buffer, bytes.byteOffset, bytes.byteLength),
    fin = bytes.length - 22,
    texto = new TextDecoder('utf-8', { fatal: true });
  if (v.getUint32(fin, true) !== 0x06054b50) throw new Error('sin fin de directorio central');
  const n = v.getUint16(fin + 10, true);
  let p = v.getUint32(fin + 16, true);
  if (p + v.getUint32(fin + 12, true) !== fin) throw new Error('el directorio central no cuadra');
  const salida: EntradaLeida[] = [];
  for (let i = 0; i < n; i++) {
    if (v.getUint32(p, true) !== 0x02014b50) throw new Error(`entrada central ${i} rota`);
    const banderas = v.getUint16(p + 8, true),
      metodo = v.getUint16(p + 10, true),
      crc = v.getUint32(p + 16, true),
      tam = v.getUint32(p + 20, true),
      largoNombre = v.getUint16(p + 28, true),
      atributos = v.getUint32(p + 38, true),
      local = v.getUint32(p + 42, true),
      nombre = texto.decode(bytes.subarray(p + 46, p + 46 + largoNombre));
    if (metodo !== 0 || v.getUint32(p + 24, true) !== tam) throw new Error('no es «almacenado»');
    if (v.getUint32(local, true) !== 0x04034b50) throw new Error(`cabecera local de ${nombre}`);
    if (
      v.getUint32(local + 14, true) !== crc ||
      v.getUint32(local + 18, true) !== tam ||
      texto.decode(bytes.subarray(local + 30, local + 30 + v.getUint16(local + 26, true))) !==
        nombre
    )
      throw new Error(`la cabecera local de ${nombre} no dice lo mismo que la central`);
    const desde = local + 30 + v.getUint16(local + 26, true) + v.getUint16(local + 28, true),
      datos = bytes.slice(desde, desde + tam);
    if (crc32(datos) !== crc) throw new Error(`CRC de ${nombre}`);
    salida.push({
      nombre,
      datos,
      carpeta: nombre.endsWith('/') && (atributos & 0x10) !== 0,
      utf8: (banderas & 0x0800) !== 0,
    });
    p += 46 + largoNombre + v.getUint16(p + 30, true) + v.getUint16(p + 32, true);
  }
  return salida;
}
