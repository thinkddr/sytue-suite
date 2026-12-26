/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La hora de otras zonas, junto al saludo: para no llamar a Tokio de madrugada. Las que
 * elige la persona, en este navegador.
 */
import { listTimeZones, zoneLabel } from '@sytue/api-clients/zonas';
import { formatTime, translate, type Locale } from '@sytue/i18n';
import { Button, FieldGroup, Icon, IconButton, Modal, Select, useAhora } from '@sytue/ui';
import { useEffect, useState } from 'preact/hooks';
import { useT } from '../i18n/index.js';
import {
  ciudadDe,
  desfaseDeDia,
  guardarRelojes,
  leerRelojes,
  MAX_RELOJES,
  type Dueno,
} from '../lib/personal.js';

export function Relojes({ locale, dueno }: { locale: Locale; dueno: Dueno }) {
  const t = useT(locale);
  const ahora = useAhora();
  const [zonas, setZonas] = useState<string[]>([]);
  const [abierto, setAbierto] = useState(false);
  // Al montar y no al pintar: el servidor no sabe qué relojes tiene este navegador.
  useEffect(() => setZonas(leerRelojes(dueno)), [dueno]);

  function poner(nuevas: string[]): void {
    setZonas(nuevas);
    guardarRelojes(dueno, nuevas);
  }

  return (
    <div class="mt-2 flex flex-wrap items-center gap-x-4 gap-y-1">
      {zonas.length > 0 ? (
        <ul aria-label={t('clocks.title')} class="flex flex-wrap gap-x-4 gap-y-1">
          {zonas.map((z) => (
            <li key={z} class="text-text-muted text-sm">
              {ciudadDe(z)}{' '}
              <span class="text-text font-medium tabular-nums">
                {formatTime(locale, ahora, { timeStyle: 'short', timeZone: z })}
              </span>
              <Dia zona={z} ahora={ahora} locale={locale} />
            </li>
          ))}
        </ul>
      ) : null}
      <button
        type="button"
        onClick={() => setAbierto(true)}
        class="text-text-muted hover:text-text sytue-focus-ring inline-flex items-center gap-1.5 rounded-sm py-0.5 text-sm font-medium pointer-coarse:min-h-[max(44px,2.75rem)]"
      >
        <Icon name="clock" size={14} />
        {t('clocks.title')}
      </button>
      {abierto ? (
        <DialogoDeRelojes
          locale={locale}
          zonas={zonas}
          onChange={poner}
          onClose={() => setAbierto(false)}
        />
      ) : null}
    </div>
  );
}

function Dia({ zona, ahora, locale }: { zona: string; ahora: Date; locale: Locale }) {
  const t = useT(locale);
  const d = desfaseDeDia(zona, ahora);
  return d ? (
    <span class="text-xs">
      {' '}
      {d > 0 ? translate(locale, 'widgets.tomorrow') : t('activity.yesterday')}
    </span>
  ) : null;
}

function DialogoDeRelojes({
  locale,
  zonas,
  onChange,
  onClose,
}: {
  locale: Locale;
  zonas: string[];
  onChange: (z: string[]) => void;
  onClose: () => void;
}) {
  const t = useT(locale);
  const [elegida, setElegida] = useState('');
  const quedan = listTimeZones().filter((z) => !zonas.includes(z));
  const lleno = zonas.length >= MAX_RELOJES;
  return (
    <Modal
      open
      onClose={onClose}
      title={t('clocks.title')}
      size="sm"
      footer={<Button onClick={onClose}>{translate(locale, 'action.done')}</Button>}
    >
      {zonas.length > 0 ? (
        <ul class="divide-border mb-4 divide-y">
          {zonas.map((z) => (
            <li key={z} class="flex items-center gap-2 py-1.5">
              <span class="text-text min-w-0 flex-1 truncate text-sm" title={z}>
                {zoneLabel(z)}
              </span>
              <IconButton
                label={t('clocks.remove', { city: ciudadDe(z) })}
                onClick={() => onChange(zonas.filter((x) => x !== z))}
              >
                <Icon name="close" />
              </IconButton>
            </li>
          ))}
        </ul>
      ) : null}
      {lleno ? (
        <p role="status" class="text-text-muted text-sm">
          {t('clocks.full', { count: MAX_RELOJES })}
        </p>
      ) : (
        <form
          class="flex items-end gap-2"
          onSubmit={(e) => {
            e.preventDefault();
            if (!elegida) return;
            onChange([...zonas, elegida]);
            setElegida('');
          }}
        >
          <div class="min-w-0 flex-1">
            <FieldGroup label={t('clocks.zone')} htmlFor="reloj-zona">
              <Select
                id="reloj-zona"
                value={elegida}
                onChange={(e) => setElegida(e.currentTarget.value)}
              >
                <option value="">—</option>
                {quedan.map((z) => (
                  <option key={z} value={z}>
                    {zoneLabel(z)}
                  </option>
                ))}
              </Select>
            </FieldGroup>
          </div>
          <Button type="submit" variant="secondary" disabled={!elegida}>
            {t('clocks.addButton')}
          </Button>
        </form>
      )}
    </Modal>
  );
}
