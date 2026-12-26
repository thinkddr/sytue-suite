/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las plantillas en el formulario: elegir una arriba, que lo rellena, y guardar lo escrito
 * como plantilla al final. Se guardan en este dispositivo (lib/preferencias.ts).
 */
import type { JSX } from 'preact';
import { useState } from 'preact/hooks';
import { Button, FieldGroup, Icon, Input, Select } from '@sytue/ui';
import { MAX_NOMBRE, type Plantilla } from '../lib/preferencias.js';
import type { T } from '../i18n/index.js';

export function ElegirPlantilla({
  t,
  plantillas,
  onAplicar,
  onQuitar,
}: {
  t: T;
  plantillas: readonly Plantilla[];
  onAplicar: (p: Plantilla) => void;
  onQuitar: (p: Plantilla) => void;
}): JSX.Element {
  const [nombre, setNombre] = useState('');
  const puesta = plantillas.find((p) => p.nombre === nombre);
  return (
    <FieldGroup label={t('templates.label')} htmlFor="ev-plantilla">
      <div class="flex items-center gap-2">
        <div class="min-w-0 flex-1">
          <Select
            id="ev-plantilla"
            value={puesta ? nombre : ''}
            onChange={(e) => {
              const elegida = plantillas.find((p) => p.nombre === e.currentTarget.value);
              setNombre(elegida?.nombre ?? '');
              if (elegida) onAplicar(elegida);
            }}
          >
            <option value="">{t('templates.none')}</option>
            {plantillas.map((p) => (
              <option key={p.nombre} value={p.nombre}>
                {p.nombre}
              </option>
            ))}
          </Select>
        </div>
        {puesta ? (
          <Button
            variant="ghost"
            iconOnly
            aria-label={t('templates.remove', { name: puesta.nombre })}
            title={t('templates.remove', { name: puesta.nombre })}
            leadingIcon={<Icon name="trash" size={16} />}
            onClick={() => {
              setNombre('');
              onQuitar(puesta);
            }}
          />
        ) : null}
      </div>
    </FieldGroup>
  );
}

export function GuardarPlantilla({
  t,
  sugerido,
  onGuardar,
}: {
  t: T;
  /** El título del evento, que suele ser el nombre de la plantilla. */
  sugerido: string;
  /** Falso si no cabe: el nombre escrito se queda. */
  onGuardar: (nombre: string) => boolean;
}): JSX.Element {
  const [nombre, setNombre] = useState<string | null>(null);
  if (nombre === null)
    return (
      <Button
        variant="ghost"
        size="sm"
        class="self-start"
        leadingIcon={<Icon name="copies" size={16} />}
        onClick={() => setNombre(sugerido.slice(0, MAX_NOMBRE))}
      >
        {t('templates.save')}
      </Button>
    );
  const guardar = (): void => {
    const limpio = nombre.trim();
    if (limpio && onGuardar(limpio)) setNombre(null);
  };
  return (
    <FieldGroup label={t('templates.name')} htmlFor="ev-plantilla-nombre">
      <div class="flex flex-wrap items-center gap-2">
        <div class="min-w-40 flex-1">
          <Input
            id="ev-plantilla-nombre"
            value={nombre}
            maxLength={MAX_NOMBRE}
            // Se abre para escribir en él, y el botón que lo abrió ya no está.
            ref={(el: HTMLInputElement | null) => {
              if (el && document.activeElement === document.body) el.focus();
            }}
            onInput={(e) => setNombre(e.currentTarget.value)}
            onKeyDown={(e) => {
              if (e.key === 'Enter') {
                e.preventDefault();
                guardar();
              }
            }}
          />
        </div>
        <Button variant="secondary" size="sm" disabled={!nombre.trim()} onClick={guardar}>
          {t('common.save')}
        </Button>
        <Button variant="ghost" size="sm" onClick={() => setNombre(null)}>
          {t('common.cancel')}
        </Button>
      </div>
    </FieldGroup>
  );
}
