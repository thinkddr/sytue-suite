/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que hay copiado, para hacer un PDF de ello: un texto, unas imágenes o un PDF.
 */
import type { DocsKey } from '../i18n';
import { leerBase64 } from '../lib/base64';
import { ErrorPDF } from './api';
import { ERRORES } from './errores';

export type Copiado = { pdf?: File; texto?: string; imagenes?: File[] };

/**
 * Manda el texto, porque una hoja de cálculo o un documento copian además una imagen de lo mismo.
 * Un fichero copiado de una carpeta también trae texto en algunos sistemas, pero solo su nombre.
 */
export function deLoCopiado(texto: string, ficheros: File[]): Copiado {
  const pdf = ficheros.find((f) => f.type === 'application/pdf');
  if (pdf) return { pdf };
  const nombres = ficheros.map((f) => f.name).join('\n');
  if (texto.trim() !== '' && texto.trim().replaceAll('\r\n', '\n') !== nombres) return { texto };
  return { imagenes: ficheros.filter((f) => f.type.startsWith('image/')) };
}

/** Lo que trae un «pegar». */
export const enLoPegado = (datos: DataTransfer): Copiado =>
  deLoCopiado(datos.getData('text/plain'), Array.from(datos.files));

/** Lo que hay en el portapapeles; el navegador pregunta antes, y puede negarse. */
export async function enElPortapapeles(): Promise<Copiado> {
  // Un navegador que no deja leer imágenes puede dejar leer el texto.
  if (!navigator.clipboard.read) return deLoCopiado(await navigator.clipboard.readText(), []);
  let texto = '';
  const imagenes: File[] = [];
  for (const cosa of await navigator.clipboard.read()) {
    const tipo = cosa.types.find((x) => x.startsWith('image/'));
    if (cosa.types.includes('text/plain')) texto += await (await cosa.getType('text/plain')).text();
    if (tipo) imagenes.push(new File([await cosa.getType(tipo)], '', { type: tipo }));
  }
  return deLoCopiado(texto, imagenes);
}

const VACIO = 'vacio';

/** Nada de lo copiado sirve: ni un texto, ni una imagen, ni un PDF. */
export const nadaCopiado = () => new Error(VACIO);

/** El PDF de unas imágenes o de un texto, hecho en el servidor; `mas`, qué se hace con él. */
async function pedir(
  { texto, imagenes = [] }: Copiado,
  mas: { nombre: string } | { suelto: true },
): Promise<Response> {
  if (!texto && imagenes.length === 0) throw nadaCopiado();
  const deImagenes = async (f: File) => `data:${f.type};base64,${await leerBase64(f)}`;
  const lleva = texto ? { texto } : { imagenes: await Promise.all(imagenes.map(deImagenes)) };
  const r = await fetch('/api/pdf-escanear', {
    method: 'POST',
    credentials: 'include',
    headers: { 'content-type': 'application/json' },
    body: JSON.stringify({ ...lleva, ...mas }),
  });
  if (!r.ok) {
    const c = (await r.json().catch(() => ({}))) as { error?: string };
    throw new Error(c.error ?? 'fallo');
  }
  return r;
}

/** Lo deja en Drive con ese nombre. `incompleto`: algún carácter no se ha podido escribir. */
export const guardarLoCopiado = async (copiado: Copiado, nombre: string) =>
  (await (await pedir(copiado, { nombre })).json()) as { path: string; incompleto?: boolean };

/** Lo devuelve, sin guardarlo. */
export async function hacerPdf(copiado: Copiado): Promise<{ pdf: Blob; incompleto: boolean }> {
  if (copiado.pdf) return { pdf: copiado.pdf, incompleto: false };
  const r = await pedir(copiado, { suelto: true });
  return { pdf: await r.blob(), incompleto: r.headers.has('x-sytue-letras-perdidas') };
}

/** Por qué no se ha podido pegar. */
export function falloDeLoCopiado(e: unknown): DocsKey {
  const { name, message } = e as Error;
  if (name === 'NotAllowedError') return 'sheet.msg.clipboardDenied';
  if (message === VACIO) return 'pdf.open.clipboardEmpty';
  const codigo = e instanceof ErrorPDF ? e.codigo : message;
  return ERRORES[codigo ?? ''] ?? 'pdf.open.clipboardFailed';
}
