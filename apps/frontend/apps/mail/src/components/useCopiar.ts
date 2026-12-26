/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import { copiarAlPortapapeles, useToast } from '@sytue/ui';
import { useI18n } from '@sytue/i18n/preact';

/** Safari solo deja copiar dentro del clic: se le da la promesa y no el texto ya leído. */
async function copiarCuandoLlegue(texto: Promise<string>): Promise<boolean> {
  try {
    const blob = texto.then((leido) => new Blob([leido], { type: 'text/plain' }));
    await navigator.clipboard.write([new ClipboardItem({ 'text/plain': blob })]);
    return true;
  } catch {
    // Sin eso, como siempre; y si lo que falló fue leerlo, el fallo es de quien lo pidió.
    return copiarAlPortapapeles(await texto);
  }
}

/** Copia y dice si se pudo, con las palabras de toda la suite. */
export function useCopiar(): (texto: string | Promise<string>) => Promise<void> {
  const toast = useToast();
  const { t } = useI18n();
  return async (texto) => {
    const bien = await (typeof texto === 'string'
      ? copiarAlPortapapeles(texto)
      : copiarCuandoLlegue(texto));
    toast.notify(
      bien
        ? { tone: 'success', title: t('ui.copy.copied') }
        : { tone: 'danger', title: t('ui.copy.failed') },
    );
  };
}
