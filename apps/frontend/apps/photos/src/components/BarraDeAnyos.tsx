/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La barra de años de la galería: saltar a 2019 sin desplazarse por siete años de
 * fotos con la rueda. Cada año es un botón con `aria-pressed`, y «Recientes»
 * vuelve al principio de la línea. Con un año elegido salen sus doce meses, y el campo
 * de fecha del final lleva a un día suelto.
 *
 * En móvil cada fila es UNA que se desliza de lado (scrollX de @sytue/ui): con diez
 * años plegados en tres filas, la barra se comería la primera pantalla de fotos.
 */
import type { ComponentChildren, JSX } from 'preact';
import {
  Button,
  cx,
  FILA_UNICA_EN_MOVIL,
  Input,
  FlechasTira,
  mascaraScrollX,
  useScrollRestante,
} from '@sytue/ui';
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
  const vacia = anyos.length < 2 && (anyos[0]?.count ?? 0) <= UNA_PAGINA;
  // Los años llegan después del primer pintado: hasta entonces la fila no
  // existe, y sin `depende` el observador no se volvería a enlazar.
  const { ref, queda, antes } = useScrollRestante<HTMLDivElement>(!vacia);
  const anyo = activo.slice(0, 4);
  const meses = useScrollRestante<HTMLDivElement>(anyo !== '');
  if (vacia) return null;
  return (
    <nav aria-label={t('gallery.jumpToYear')} class="mb-4 flex flex-col gap-1">
      <div class="relative">
        <div
          ref={ref}
          data-scroll-x
          class={cx(
            'flex flex-wrap items-center gap-1',
            FILA_UNICA_EN_MOVIL,
            mascaraScrollX(antes, queda),
          )}
        >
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
            class="w-auto shrink-0 text-sm pointer-coarse:min-h-[max(44px,2.75rem)]"
          />
        </div>
        <FlechasTira tira={ref} antes={antes} queda={queda} fondo="bg-bg" />
      </div>
      {anyo ? (
        <div class="relative">
          <div
            ref={meses.ref}
            data-scroll-x
            role="group"
            aria-label={t('gallery.jumpToMonth')}
            class={cx(
              'flex flex-wrap items-center gap-1',
              FILA_UNICA_EN_MOVIL,
              mascaraScrollX(meses.antes, meses.queda),
            )}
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
          <FlechasTira tira={meses.ref} antes={meses.antes} queda={meses.queda} fondo="bg-bg" />
        </div>
      ) : null}
    </nav>
  );
}
