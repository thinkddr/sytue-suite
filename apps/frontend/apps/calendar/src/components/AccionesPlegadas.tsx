/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que la vista rápida hace sin abrir el formulario: copiar el evento a otro día y
 * cambiarle el color. Cada una se despliega en el sitio, de una en una; plegadas ocupan
 * una línea, que es lo que deben ocupar en una tarjeta para leer.
 */
import type { JSX } from 'preact';
import { useState } from 'preact/hooks';
import { Button, FieldGroup, Icon, Input } from '@sytue/ui';
import type { Locale } from '@sytue/i18n';
import { parseAttendees, parseColor } from '../lib/ical.js';
import type { T } from '../i18n/index.js';
import type { GridEvent } from './CalendarGrid.js';
import { ColorSwatches } from './CalendarModal.js';
import { addDays, dayMonthLabel, eventInstant, parseDateInput, parseTzid } from './dates.js';

export function AccionesPlegadas({
  t,
  locale,
  event,
  talla,
  onDuplicarEn,
  onColor,
}: {
  t: T;
  locale: Locale;
  event: GridEvent;
  talla?: 'sm' | undefined;
  onDuplicarEn?: ((event: GridEvent, dia: Date) => void) | undefined;
  onColor?: ((event: GridEvent, color: string) => void) | undefined;
}): JSX.Element {
  const [abierta, setAbierta] = useState<'copia' | 'color' | null>(null);
  const [fecha, setFecha] = useState('');
  // El color se elige y luego se guarda: con las flechas se pasa por todos, y guardar en
  // cada paso serían ocho escrituras del mismo evento.
  const guardado = parseColor(event.ical) ?? '';
  const [color, setColor] = useState(guardado);
  const size = talla ? { size: talla } : {};
  const inicio = eventInstant(event.start, parseTzid(event.ical));
  const dia = parseDateInput(fecha);
  const boton = (cual: 'copia' | 'color', glifo: 'copies' | 'highlighter', rotulo: string) => (
    <Button
      variant="ghost"
      {...size}
      aria-expanded={abierta === cual}
      leadingIcon={<Icon name={glifo} size={16} />}
      onClick={() => setAbierta((a) => (a === cual ? null : cual))}
    >
      {rotulo}
    </Button>
  );
  return (
    <div class="border-border-subtle mt-3 flex flex-col gap-2 border-t pt-2.5">
      <div class="flex flex-wrap items-center gap-1">
        {onDuplicarEn && inicio ? boton('copia', 'copies', t('popover.duplicateTo')) : null}
        {onColor ? boton('color', 'highlighter', t('popover.colour')) : null}
      </div>
      {abierta === 'copia' && onDuplicarEn && inicio ? (
        <div class="flex flex-col gap-2">
          <div class="flex flex-wrap items-center gap-2">
            {/* La fecha a la vista: «una semana después» de qué día no se adivina. */}
            {([1, 7] as const).map((n) => (
              <Button
                key={n}
                variant="secondary"
                {...size}
                onClick={() => onDuplicarEn(event, addDays(inicio, n))}
              >
                {t(n === 1 ? 'popover.duplicateNextDay' : 'popover.duplicateNextWeek', {
                  date: dayMonthLabel(locale, addDays(inicio, n)),
                })}
              </Button>
            ))}
          </div>
          <form
            class="flex items-end gap-2"
            onSubmit={(e) => {
              e.preventDefault();
              if (dia) onDuplicarEn(event, dia);
            }}
          >
            <div class="min-w-0 flex-1">
              <FieldGroup label={t('shortcuts.goToDateField')} htmlFor="copia-fecha">
                <Input
                  id="copia-fecha"
                  type="date"
                  value={fecha}
                  onInput={(e) => setFecha(e.currentTarget.value)}
                />
              </FieldGroup>
            </div>
            <Button type="submit" variant="secondary" {...size} disabled={!dia}>
              {t('popover.duplicate')}
            </Button>
          </form>
          {parseAttendees(event.ical).length > 0 ? (
            <p class="sytue-meta">{t('popover.duplicateNoGuests')}</p>
          ) : null}
        </div>
      ) : null}
      {abierta === 'color' && onColor ? (
        <div class="flex flex-col items-start gap-2">
          <span id="popover-color" class="sr-only">
            {t('popover.colour')}
          </span>
          <ColorSwatches
            t={t}
            value={color}
            onChange={setColor}
            allowNone
            labelledBy="popover-color"
          />
          <Button
            variant="secondary"
            {...size}
            disabled={color === guardado}
            onClick={() => onColor(event, color)}
          >
            {t('common.save')}
          </Button>
        </div>
      ) : null}
    </div>
  );
}
