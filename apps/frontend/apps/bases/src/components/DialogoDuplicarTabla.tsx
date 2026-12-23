/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Duplicar una tabla: su nombre y si se lleva los registros. Los campos, los valores por
 * defecto, las fórmulas y las vistas van siempre (`lib/copiar.ts`).
 */
import type { JSX } from 'preact';
import { useState } from 'preact/hooks';
import { Button, Checkbox, FieldGroup, Input, Modal } from '@sytue/ui';
import type { T } from '../i18n/index.js';

export function DialogoDuplicarTabla(p: {
  t: T;
  tabla: string;
  ocupado: boolean;
  onDuplicar: (nombre: string, conRegistros: boolean) => void;
  onCerrar: () => void;
}): JSX.Element {
  const { t } = p;
  const [nombre, setNombre] = useState(() => t('view.copyName', { name: p.tabla }).slice(0, 120));
  const [registros, setRegistros] = useState(true);
  const limpio = nombre.trim();
  return (
    <Modal
      open
      size="sm"
      onClose={p.onCerrar}
      title={t('table.duplicate')}
      footer={
        <>
          <Button variant="ghost" onClick={p.onCerrar}>
            {t('common.cancel')}
          </Button>
          <Button type="submit" form="form-duplicar-tabla" disabled={!limpio} loading={p.ocupado}>
            {t('table.duplicate')}
          </Button>
        </>
      }
    >
      <form
        id="form-duplicar-tabla"
        class="flex flex-col gap-4"
        onSubmit={(e) => {
          e.preventDefault();
          if (limpio && !p.ocupado) p.onDuplicar(limpio, registros);
        }}
      >
        <FieldGroup label={t('table.namePrompt')} htmlFor="duplicar-nombre" required>
          <Input
            id="duplicar-nombre"
            value={nombre}
            maxLength={120}
            onInput={(e) => setNombre(e.currentTarget.value)}
          />
        </FieldGroup>
        <Checkbox
          label={t('table.withRecords')}
          checked={registros}
          onChange={(e) => setRegistros(e.currentTarget.checked)}
        />
        <p class="text-text-muted text-xs">{t('table.duplicateHelp')}</p>
      </form>
    </Modal>
  );
}
