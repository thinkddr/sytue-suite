/**
 * El envoltorio de una isla con piezas de `@sytue/ui` que traen texto propio, como «Copiar».
 *
 * Sin el idioma por contexto esas piezas lo leen de `<html lang>`, que en el servidor no hay:
 * salían en inglés, y al hidratar se corregía el texto pero no los atributos, así que el
 * lector de pantalla seguía diciendo «Copy Endpoint».
 */
import type { ComponentChildren } from 'preact';
import { I18nProvider } from '@sytue/i18n/preact';
import type { Locale } from '@sytue/i18n';
import { ToastProvider } from '@sytue/ui';

export default function Isla({
  locale,
  children,
}: {
  locale: Locale;
  children: ComponentChildren;
}) {
  return (
    <I18nProvider locale={locale}>
      <ToastProvider>{children}</ToastProvider>
    </I18nProvider>
  );
}
