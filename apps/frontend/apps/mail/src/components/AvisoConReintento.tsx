/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import type { JSX } from 'preact';
import { Button, InlineHelp } from '@sytue/ui';
import { useI18n } from '@sytue/i18n/preact';
import type { T } from '../i18n/index.js';

/** Algo no ha cargado: qué, si es que no hay red, y volver a pedirlo sin salir de ahí. */
export function AvisoConReintento({
  t,
  texto,
  alReintentar,
  class: clase,
}: {
  t: T;
  texto: string;
  alReintentar: () => void;
  class?: string;
}): JSX.Element {
  const tc = useI18n().t;
  const sinRed = typeof navigator !== 'undefined' && navigator.onLine === false;
  return (
    <InlineHelp tone="danger" {...(clase ? { class: clase } : {})}>
      <span class="flex flex-wrap items-center justify-between gap-2">
        <span role="alert">
          {sinRed ? `${tc('offline.status')}. ` : null}
          {texto}
        </span>
        <Button
          size="sm"
          variant="secondary"
          class="pointer-coarse:min-h-[max(44px,2.75rem)]"
          onClick={alReintentar}
        >
          {t('common.retry')}
        </Button>
      </span>
    </InlineHelp>
  );
}
