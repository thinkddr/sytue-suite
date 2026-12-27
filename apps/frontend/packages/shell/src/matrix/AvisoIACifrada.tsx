/* SPDX-License-Identifier: Apache-2.0 */
/**
 * LO QUE SALE DEL CIFRADO AL USAR SYTUE AI, dicho donde se usa (ADR 0098).
 *
 * Con la bóveda, el servidor no puede leer lo guardado, y Sytue AI es un servicio: para
 * contestar tiene que recibir el contenido. Quien lo tiene en claro es este dispositivo, y
 * lo manda solo cuando la persona lo pide, nunca al abrir ni en segundo plano. Este aviso
 * va SIEMPRE junto al mando que lo manda, en las tres apps que lo ofrecen (Drive, CertiPDF
 * y Photos), con el mismo texto del catálogo común.
 */
import type { JSX } from 'preact';
import { translate, type Locale } from '@sytue/i18n';
import { cx, Icon } from '@sytue/ui';

export function AvisoIACifrada({
  locale,
  class: clase,
}: {
  locale: Locale;
  class?: string | undefined;
}): JSX.Element {
  return (
    <p class={cx('text-text-muted flex items-start gap-2 text-xs', clase)} data-ia-cifrada>
      <Icon name="lock" size={14} class="mt-0.5 shrink-0" />
      <span>{translate(locale, 'vault.aiNote')}</span>
    </p>
  );
}
