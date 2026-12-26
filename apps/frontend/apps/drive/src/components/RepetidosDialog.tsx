/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * «Ya existe»: lo que se sube se llama como otro de la carpeta. Subirlo sin más es una
 * versión nueva del que está, y eso se elige: versión nueva, guardar los dos o no subirlo.
 * Cerrar el diálogo es no subirlo. Pareja de `dialogoRepetido` en la nativa.
 */
import { useState } from 'preact/hooks';
import { Button, Checkbox, Modal } from '@sytue/ui';
import type { DriveResource } from '@sytue/api-clients';
import { useI18n } from '@sytue/i18n/preact';
import { useT } from '../i18n';
import { formatDate, formatSize } from './FileBrowser.js';

export type DecisionRepetido = 'version' | 'ambos' | 'omitir';

export interface PreguntaRepetido {
  file: File;
  existente: DriveResource;
  /** Cuántos más, después de este, también chocan. */
  restantes: number;
  decidir: (que: DecisionRepetido, todos: boolean) => void;
}

export function RepetidosDialog({ file, existente, restantes, decidir }: PreguntaRepetido) {
  const { locale } = useI18n(),
    t = useT(locale),
    [todos, setTodos] = useState(false);
  const info = (bytes: number | undefined, fecha: string | undefined): string =>
    [formatSize(locale, bytes), formatDate(locale, fecha)].filter(Boolean).join(' · ');
  return (
    <Modal
      open
      size="md"
      onClose={() => decidir('omitir', false)}
      title={t('files.repeated.title', { name: file.name })}
      footer={
        <>
          <Button variant="ghost" onClick={() => decidir('omitir', todos)}>
            {t('files.repeated.skip')}
          </Button>
          <Button variant="secondary" onClick={() => decidir('ambos', todos)}>
            {t('files.repeated.both')}
          </Button>
          <Button onClick={() => decidir('version', todos)}>{t('files.repeated.version')}</Button>
        </>
      }
    >
      <p class="text-text text-base leading-relaxed">{t('files.repeated.body')}</p>
      <ul class="text-text-muted mt-3 space-y-1 text-sm tabular-nums">
        <li>
          {t('files.repeated.existing', { info: info(existente.size, existente.modifiedAt) })}
        </li>
        <li>
          {t('files.repeated.incoming', {
            info: info(file.size, new Date(file.lastModified).toISOString()),
          })}
        </li>
      </ul>
      {restantes > 0 ? (
        <Checkbox
          class="mt-4"
          label={t('files.repeated.all', { count: restantes })}
          checked={todos}
          onChange={(e) => setTodos(e.currentTarget.checked)}
        />
      ) : null}
    </Modal>
  );
}
