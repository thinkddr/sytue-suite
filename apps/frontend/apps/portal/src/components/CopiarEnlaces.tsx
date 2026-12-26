/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * «Copiar enlace» en las listas que pinta el servidor (búsqueda y actividad). Una isla por
 * página y no una por fila: los botones llegan ocultos con su enlace en `data-copiar`, y
 * esto los enseña y escucha. Sin JavaScript no hay botón que no haga nada.
 */
import { translate, type Locale } from '@sytue/i18n';
import { copiarAlPortapapeles, ToastProvider, useToast } from '@sytue/ui';
import { useEffect } from 'preact/hooks';
import { useT } from '../i18n/index.js';

export function CopiarEnlaces({ locale }: { locale: Locale }) {
  return (
    <ToastProvider>
      <Escucha locale={locale} />
    </ToastProvider>
  );
}

function Escucha({ locale }: { locale: Locale }): null {
  const t = useT(locale);
  const { notify } = useToast();
  useEffect(() => {
    for (const b of document.querySelectorAll<HTMLElement>('[data-copiar]')) b.hidden = false;
    const alPulsar = async (e: MouseEvent): Promise<void> => {
      const boton = (e.target as Element | null)?.closest<HTMLElement>('[data-copiar]');
      if (!boton) return;
      const url = new URL(boton.dataset['copiar'] ?? '', window.location.href).href;
      notify(
        (await copiarAlPortapapeles(url))
          ? { tone: 'success', title: t('recent.linkCopied') }
          : { tone: 'danger', title: translate(locale, 'ui.copy.failed') },
      );
    };
    const oir = (e: MouseEvent): void => void alPulsar(e);
    document.addEventListener('click', oir);
    return () => document.removeEventListener('click', oir);
  }, [locale, notify, t]);
  return null;
}
