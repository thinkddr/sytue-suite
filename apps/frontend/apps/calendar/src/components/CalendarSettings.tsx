/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
/**
 * CalendarSettings — la página de AJUSTES de Sytue Calendar (design.md §8.4).
 *
 * Mismo marco que la de Mail (`SettingsShell` + `SettingsSection`): tres temas que se
 * explican solos —cómo nace un evento, la jornada y lo que enseña la vista—. No hay
 * botón de guardar: cada control es un valor de pocos y se guarda al elegirlo, como la
 * ventana de deshacer de Mail; el calendario lo aplica en cuanto se vuelve a él.
 *
 * Fyne pinta la misma página (apps/fyne/calendario/ajustes.go) con las mismas claves.
 */
import type { JSX } from 'preact';
import { useMemo } from 'preact/hooks';
import { Button, Icon, Select, SettingsSection, SettingsShell, Switch } from '@sytue/ui';
import type { T } from '../i18n/index.js';
import type { Locale } from '@sytue/i18n';
import type { Calendar } from '../client/calendarApi.js';
import {
  DIAS_VISTA,
  DURACIONES,
  FORMATOS_HORA,
  PRIMEROS_DIAS,
  RECORDATORIOS,
  type AjustesCalendario,
  type FormatoHora,
  type PrimerDia,
} from '../lib/preferencias.js';
import { hourLabel, weekdayLongLabels } from './dates.js';
import { reminderLabel } from './EventModal.js';
import { etiquetaDuracion } from './repeticion.js';
import { browserZone, listTimeZones, zoneLabel } from '@sytue/api-clients/zonas';

export { etiquetaDuracion };

interface Props {
  t: T;
  locale: Locale;
  ajustes: AjustesCalendario;
  /** Los calendarios donde puede nacer un evento: los propios y los compartidos con permiso. */
  calendars: readonly Calendar[];
  onChange: (ajustes: AjustesCalendario) => void;
  onClose: () => void;
}

const FORMATO: Record<
  FormatoHora,
  'settings.timeFormatAuto' | 'settings.timeFormat24' | 'settings.timeFormat12'
> = {
  auto: 'settings.timeFormatAuto',
  '24': 'settings.timeFormat24',
  '12': 'settings.timeFormat12',
};

const HORAS = Array.from({ length: 25 }, (_, h) => h);

export function CalendarSettings({
  t,
  locale,
  ajustes,
  calendars,
  onChange,
  onClose,
}: Props): JSX.Element {
  const poner = (cambio: Partial<AjustesCalendario>): void => onChange({ ...ajustes, ...cambio });
  const valor = (e: Event): string => (e.currentTarget as HTMLSelectElement).value;
  // El eje, la agenda y esta página dicen la hora igual: la que se elige aquí abajo.
  const etiquetaHora = (h: number): string => hourLabel(locale, h);
  const dias = weekdayLongLabels(locale);
  const zonas = useMemo(() => listTimeZones().filter((z) => z !== browserZone()), []);

  return (
    <SettingsShell
      level={2}
      title={t('settings.title')}
      description={t('settings.description')}
      actions={
        <Button
          variant="secondary"
          size="sm"
          leadingIcon={<Icon name="chevronLeft" size={16} />}
          onClick={onClose}
        >
          {t('settings.back')}
        </Button>
      }
    >
      <SettingsSection
        title={t('settings.eventsTitle')}
        description={t('settings.eventsDescription')}
      >
        <div class="grid gap-4 sm:grid-cols-2">
          <label class="flex flex-col gap-1.5">
            <span class="text-text text-sm font-semibold">{t('settings.duration')}</span>
            <Select
              data-ajuste="duracion"
              value={String(ajustes.duracion)}
              onChange={(e: Event) => poner({ duracion: Number(valor(e)) })}
            >
              {DURACIONES.map((m) => (
                <option key={m} value={String(m)}>
                  {etiquetaDuracion(t, m)}
                </option>
              ))}
            </Select>
          </label>
          <label class="flex flex-col gap-1.5">
            <span class="text-text text-sm font-semibold">{t('settings.reminder')}</span>
            <Select
              data-ajuste="recordatorio"
              value={ajustes.recordatorio === null ? '' : String(ajustes.recordatorio)}
              onChange={(e: Event) => {
                const v = valor(e);
                poner({ recordatorio: v === '' ? null : Number(v) });
              }}
            >
              <option value="">{t('settings.reminderNone')}</option>
              {RECORDATORIOS.map((m) => (
                <option key={m} value={String(m)}>
                  {reminderLabel(t, m)}
                </option>
              ))}
            </Select>
          </label>
          <label class="flex flex-col gap-1.5">
            <span class="text-text text-sm font-semibold">{t('settings.defaultCalendar')}</span>
            <Select
              data-ajuste="calendario"
              // El elegido puede haberse borrado: entonces manda el de la cuenta.
              value={calendars.some((c) => c.id === ajustes.calendario) ? ajustes.calendario : ''}
              onChange={(e: Event) => poner({ calendario: valor(e) })}
            >
              <option value="">{t('settings.defaultCalendarAuto')}</option>
              {calendars.map((c) =>
                c.id ? (
                  <option key={c.id} value={c.id}>
                    {c.displayName}
                  </option>
                ) : null,
              )}
            </Select>
          </label>
        </div>
      </SettingsSection>

      <SettingsSection title={t('settings.workTitle')} description={t('settings.workDescription')}>
        <div class="grid gap-4 sm:grid-cols-2">
          <label class="flex flex-col gap-1.5">
            <span class="text-text text-sm font-semibold">{t('settings.workStart')}</span>
            <Select
              data-ajuste="inicioLaboral"
              value={String(ajustes.inicioLaboral)}
              onChange={(e: Event) => poner({ inicioLaboral: Number(valor(e)) })}
            >
              {/* Solo las horas antes del fin: una jornada al revés no se puede elegir. */}
              {HORAS.filter((h) => h < ajustes.finLaboral).map((h) => (
                <option key={h} value={String(h)}>
                  {etiquetaHora(h)}
                </option>
              ))}
            </Select>
          </label>
          <label class="flex flex-col gap-1.5">
            <span class="text-text text-sm font-semibold">{t('settings.workEnd')}</span>
            <Select
              data-ajuste="finLaboral"
              value={String(ajustes.finLaboral)}
              onChange={(e: Event) => poner({ finLaboral: Number(valor(e)) })}
            >
              {HORAS.filter((h) => h > ajustes.inicioLaboral).map((h) => (
                <option key={h} value={String(h)}>
                  {etiquetaHora(h)}
                </option>
              ))}
            </Select>
          </label>
        </div>
      </SettingsSection>

      <SettingsSection title={t('settings.viewTitle')} description={t('settings.viewDescription')}>
        <div class="mb-4 grid gap-4 sm:grid-cols-2">
          <label class="flex flex-col gap-1.5">
            <span class="text-text text-sm font-semibold">{t('settings.timeFormat')}</span>
            <Select
              data-ajuste="formatoHora"
              value={ajustes.formatoHora}
              onChange={(e: Event) => poner({ formatoHora: valor(e) as FormatoHora })}
            >
              {FORMATOS_HORA.map((f) => (
                <option key={f} value={f}>
                  {t(FORMATO[f])}
                </option>
              ))}
            </Select>
          </label>
          <label class="flex flex-col gap-1.5">
            <span class="text-text text-sm font-semibold">{t('settings.firstDay')}</span>
            <Select
              data-ajuste="primerDia"
              value={String(ajustes.primerDia)}
              onChange={(e: Event) => poner({ primerDia: Number(valor(e)) as PrimerDia })}
            >
              {PRIMEROS_DIAS.map((d) => (
                <option key={d} value={String(d)}>
                  {dias[(d + 6) % 7]}
                </option>
              ))}
            </Select>
          </label>
          <label class="flex flex-col gap-1.5">
            <span class="text-text text-sm font-semibold">{t('settings.extraZone')}</span>
            <Select
              data-ajuste="zonaExtra"
              value={ajustes.zonaExtra}
              onChange={(e: Event) => poner({ zonaExtra: valor(e) })}
            >
              <option value="">{t('settings.extraZoneNone')}</option>
              {zonas.map((z) => (
                <option key={z} value={z}>
                  {zoneLabel(z)}
                </option>
              ))}
            </Select>
          </label>
          <label class="flex flex-col gap-1.5">
            <span class="text-text text-sm font-semibold">{t('settings.daysView')}</span>
            <Select
              data-ajuste="diasVista"
              value={String(ajustes.diasVista)}
              onChange={(e: Event) => poner({ diasVista: Number(valor(e)) })}
            >
              {DIAS_VISTA.map((n) => (
                <option key={n} value={String(n)}>
                  {t('findTime.windowDays', { count: n })}
                </option>
              ))}
            </Select>
          </label>
        </div>
        <div class="flex flex-col gap-3">
          <Switch
            data-ajuste="finesDeSemana"
            label={t('settings.weekends')}
            checked={ajustes.finesDeSemana}
            onChange={(e: Event) =>
              poner({ finesDeSemana: (e.currentTarget as HTMLInputElement).checked })
            }
          />
          <Switch
            data-ajuste="numeroSemana"
            label={t('settings.weekNumbers')}
            checked={ajustes.numeroSemana}
            onChange={(e: Event) =>
              poner({ numeroSemana: (e.currentTarget as HTMLInputElement).checked })
            }
          />
          <Switch
            data-ajuste="rechazados"
            label={t('settings.declined')}
            checked={ajustes.rechazados}
            onChange={(e: Event) =>
              poner({ rechazados: (e.currentTarget as HTMLInputElement).checked })
            }
          />
        </div>
      </SettingsSection>
    </SettingsShell>
  );
}
