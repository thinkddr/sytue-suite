/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las primeras páginas de un PDF adjunto, como imágenes.
 *
 * No se le pasa al visor del navegador: un PDF puede llevar JavaScript, formularios que
 * envían y acciones al abrirse, y el de un correo lo manda cualquiera. Aquí lo dibuja el
 * motor de la casa (`apps/nucleo/pdf`, el de CertiPDF y Docs), en un worker sin red, y de
 * él solo salen dibujos. El módulo (unos 17 MiB, que el navegador guarda) se baja la
 * primera vez que alguien pulsa «Ver» en un PDF, no antes.
 */

/** Cuántas páginas se dibujan: para leer más, se descarga. */
export const PAGINAS_DE_MUESTRA = 10;

interface Ejecutor {
  invoke: <T>(peticion: Record<string, unknown>) => Promise<T>;
  close: () => void;
}
type Respuesta = Record<string, unknown> & { error?: unknown };

const motor = async (signal: AbortSignal): Promise<Ejecutor> => {
  const { PqcRuntime } = await import('@sytue/offline/pqc/runtime');
  return new PqcRuntime({ signal, assertOpen: () => signal.throwIfAborted() }, 'pdf');
};

const leer = <T>(r: Respuesta, campo: string): T => {
  const bytes = r[campo];
  if (r.error || !(bytes instanceof Uint8Array)) throw new Error('pdf_failed');
  return JSON.parse(new TextDecoder().decode(bytes)) as T;
};

/** `paginas` son SVG sueltos, para un `<img>`: ahí ni ejecutan nada ni piden nada. */
export async function paginasDePdf(
  pdf: Uint8Array,
  signal: AbortSignal,
  abrirMotor: (signal: AbortSignal) => Promise<Ejecutor> = motor,
): Promise<{ paginas: Blob[]; total: number }> {
  const ejecutor = await abrirMotor(signal);
  try {
    const abierto = await ejecutor.invoke<Respuesta>({ operation: 'pdf.abrir', pdf });
    const { total } = leer<{ total: number }>(abierto, 'contenido');
    const hasta = Math.min(total, PAGINAS_DE_MUESTRA);
    const dibujo = await ejecutor.invoke<Respuesta>({
      operation: 'pdf.render',
      doc: abierto.doc,
      campos: new TextEncoder().encode(JSON.stringify({ paginas: `1-${hasta}`, escala: '1.5' })),
    });
    const { paginas } = leer<{ paginas: Record<string, string> }>(dibujo, 'body');
    return {
      total,
      paginas: Object.entries(paginas)
        .sort(([a], [b]) => Number(a) - Number(b))
        .map(([, svg]) => new Blob([svg], { type: 'image/svg+xml' })),
    };
  } finally {
    ejecutor.close();
  }
}
