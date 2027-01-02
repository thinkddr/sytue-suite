/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * «Saltar a una fecha»: ir a 2019 sin desplazarse por siete años de fotos con la rueda.
 * Cada año es un botón con `aria-pressed`, y «Recientes» vuelve al principio de la línea.
 * Con un año elegido salen sus doce meses, y el campo de fecha lleva a un día suelto.
 *
 * Va en un diálogo que se abre desde el menú de la galería. Era una fila encima de las
 * fotos, siempre a la vista para algo que se hace de vez en cuando.
 */
import type { ComponentChildren, JSX } from 'preact';
import { Button, Input } from '@sytue/ui';
import { formatDate, type Locale } from '@sytue/i18n';
import type { AnyoDeGaleria } from '../client/photosApi.js';
import type { useT } from '../i18n/index.js';
import { conInicial } from '../lib/agrupar.js';

export interface BarraDeAnyosProps {
  t: ReturnType<typeof useT>;
  locale: Locale;
  anyos: readonly AnyoDeGaleria[];
  /** Adónde se saltó: `AAAA`, `AAAA-MM`, `AAAA-MM-DD` o vacío, desde lo más reciente. */
  activo: string;
  onElegir: (desde: string) => void;
}

/** Lo que cabe en la primera página: con menos, y de un solo año, no hay adónde saltar. */
const UNA_PAGINA = 100;
/** Si hay adónde saltar: sin eso, el menú no lo ofrece. */
export const haySaltos = (anyos: readonly AnyoDeGaleria[]): boolean =>
  anyos.length > 1 || (anyos[0]?.count ?? 0) > UNA_PAGINA;
const MESES = Array.from({ length: 12 }, (_, i) => String(i + 1).padStart(2, '0'));

function Salto({
  puesto,
  title,
  alPulsar,
  children,
}: {
  puesto: boolean;
  title?: string;
  alPulsar: () => void;
  children: ComponentChildren;
}): JSX.Element {
  return (
    <Button
      variant={puesto ? 'secondary' : 'ghost'}
      size="sm"
      aria-pressed={puesto}
      {...(title ? { title } : {})}
      class="tabular-nums"
      onClick={alPulsar}
    >
      {children}
    </Button>
  );
}

export function BarraDeAnyos({ t, locale, anyos, activo, onElegir }: BarraDeAnyosProps) {
  if (!haySaltos(anyos)) return null;
  const anyo = activo.slice(0, 4);
  return (
    <nav aria-label={t('gallery.jumpToYear')} class="flex flex-col gap-3">
      <div class="flex flex-wrap items-center gap-1">
        <Salto puesto={activo === ''} alPulsar={() => onElegir('')}>
          {t('gallery.latest')}
        </Salto>
        {anyos.map((a) => (
          <Salto
            key={a.year}
            puesto={anyo === String(a.year)}
            title={t('gallery.photoCount', { count: a.count })}
            alPulsar={() => onElegir(String(a.year))}
          >
            {String(a.year)}
          </Salto>
        ))}
      </div>
      {anyo ? (
        <div
          role="group"
          aria-label={t('gallery.jumpToMonth')}
          class="border-border grid grid-cols-4 gap-1 border-t pt-3"
        >
          {MESES.map((m) => (
            <Salto
              key={m}
              puesto={activo.slice(0, 7) === `${anyo}-${m}`}
              alPulsar={() => onElegir(`${anyo}-${m}`)}
            >
              {conInicial(
                formatDate(locale, `${anyo}-${m}-01T00:00:00Z`, {
                  month: 'short',
                  timeZone: 'UTC',
                }),
                locale,
              )}
            </Salto>
          ))}
        </div>
      ) : null}
      <Input
        type="date"
        aria-label={t('gallery.jumpToDate')}
        title={t('gallery.jumpToDate')}
        value={activo.length === 10 ? activo : ''}
        // Al teclear un año, el navegador da por buenos 0002, 0020 y 0201 antes de llegar
        // a 2019: con el mínimo, esos no son válidos y la galería no salta a ellos.
        min="1826-01-01"
        max={`${new Date().getFullYear()}-12-31`}
        onChange={(e) => {
          const campo = e.currentTarget;
          if (campo.value && campo.validity.valid) onElegir(campo.value);
        }}
        class="text-sm pointer-coarse:min-h-[max(44px,2.75rem)]"
      />
    </nav>
  );
}
