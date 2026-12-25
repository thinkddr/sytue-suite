/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El diálogo pequeño de un ajuste con pocas opciones («Tamaño del texto», «Bloquear por
 * inactividad»): se aplica al pulsar, para verlo detrás, y el pie solo cierra.
 */
import type { JSX } from 'preact';
import { Button, Modal, Radio } from '@sytue/ui';
import type { T } from '../i18n/index.js';

export function UnaDeVarias<V extends string | number>({
  t,
  titulo,
  opciones,
  valor,
  onElegir,
  onClose,
}: {
  t: T;
  titulo: string;
  opciones: readonly (readonly [valor: V, rotulo: string])[];
  valor: V;
  onElegir: (v: V) => void;
  onClose: () => void;
}): JSX.Element {
  return (
    <Modal
      open
      size="sm"
      title={titulo}
      onClose={onClose}
      footer={<Button onClick={onClose}>{t('common.done')}</Button>}
    >
      <div role="radiogroup" aria-label={titulo} class="grid">
        {opciones.map(([v, rotulo]) => (
          <Radio
            key={v}
            name="notes-una-de-varias"
            label={rotulo}
            checked={v === valor}
            onChange={() => onElegir(v)}
          />
        ))}
      </div>
    </Modal>
  );
}
