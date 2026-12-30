/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que se hace con un fichero ya preparado: bajarlo o mandarlo a imprimir. Aparte del visor de
 * PDF porque también lo usan la portada y el editor, que no lo cargan.
 */

/** Lanza la descarga de un blob con el nombre dado. */
export function descargarBlob(blob: Blob, nombre: string): void {
  const url = URL.createObjectURL(blob);
  const a = document.createElement('a');
  a.href = url;
  a.download = nombre;
  document.body.appendChild(a);
  a.click();
  a.remove();
  // El objeto se libera en el siguiente turno: revocarlo en el mismo cancela la
  // descarga en Safari.
  setTimeout(() => URL.revokeObjectURL(url), 0);
}

/**
 * Envía al diálogo de impresión un PDF ya preparado por el motor (páginas de un PDF, una
 * hoja de Calcus). Si el navegador bloquea imprimir un iframe con PDF, lo descarga
 * para que la persona pueda imprimirlo sin perder lo preparado.
 */
export function imprimirPdfBlob(blob: Blob, nombre: string): void {
  const url = URL.createObjectURL(blob);
  const marco = document.createElement('iframe');
  marco.style.cssText = 'position:fixed;width:0;height:0;border:0;visibility:hidden';
  marco.setAttribute('aria-hidden', 'true');
  marco.dataset.impresionPdf = '1';
  let limpio = false;
  const limpiar = () => {
    if (limpio) return;
    limpio = true;
    marco.remove();
    URL.revokeObjectURL(url);
  };
  marco.onload = () => {
    try {
      const w = marco.contentWindow;
      if (w && typeof w.print === 'function') {
        w.addEventListener?.('afterprint', limpiar, { once: true });
        w.focus?.();
        w.print();
        setTimeout(limpiar, 60_000);
        return;
      }
    } catch {
      // Caer a descarga si el visor integrado impide `print()`.
    }
    limpiar();
    descargarBlob(blob, `${nombre}.pdf`);
  };
  marco.onerror = () => {
    limpiar();
    descargarBlob(blob, `${nombre}.pdf`);
  };
  try {
    document.body.appendChild(marco);
    marco.src = url;
  } catch {
    limpiar();
    descargarBlob(blob, `${nombre}.pdf`);
  }
}
