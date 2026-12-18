/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Un fichero binario (un `.p12`, una imagen, un FDF) que viaja en un cuerpo JSON: el
 * navegador lo lee en base64 y quien lo recibe —el BFF o el motor del dispositivo— lo
 * vuelve a tener en bytes. Las dos mitades viven aquí para que las dos puntas digan lo
 * mismo: sin la cabecera `data:` al leer, y con ella o sin ella al decodificar.
 */

/**
 * bytes → base64. A trozos: `String.fromCharCode(...bytes)` con una página entera
 * desborda la pila de argumentos y falla justo con los documentos grandes.
 */
export function bytesABase64(bytes: Uint8Array): string {
  let binario = '';
  const paso = 0x8000;
  for (let i = 0; i < bytes.length; i += paso) {
    binario += String.fromCharCode(...bytes.subarray(i, i + paso));
  }
  return btoa(binario);
}

/** Fichero → base64 sin la cabecera `data:`, que es lo que esperan el BFF y el motor. */
export function leerBase64(f: Blob): Promise<string> {
  return new Promise((res, rej) => {
    const r = new FileReader();
    // `readAsDataURL` deja SIEMPRE una cadena en `result`; el tipo dice
    // `string | ArrayBuffer | null` porque el mismo campo sirve a
    // `readAsArrayBuffer`. Se comprueba en vez de convertir: `String()` sobre un
    // ArrayBuffer daría «[object ArrayBuffer]» y el BFF recibiría eso como PDF.
    r.onload = () => res(typeof r.result === 'string' ? (r.result.split(',')[1] ?? '') : '');
    r.onerror = () => rej(new Error('no se pudo leer el fichero'));
    r.readAsDataURL(f);
  });
}

/**
 * base64 (o una dataURL entera) → bytes. Lo que no es base64 lanza, como `atob`: quien
 * llama decide con qué código se rechaza.
 */
export function base64ABytes(b64: string): Uint8Array<ArrayBuffer> {
  const bin = atob(b64.slice(b64.indexOf(',') + 1));
  const out = new Uint8Array(bin.length);
  for (let i = 0; i < bin.length; i++) out[i] = bin.charCodeAt(i);
  return out;
}
