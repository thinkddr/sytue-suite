/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las fotos de un producto: añadir de las del sitio, ordenarlas y quitarlas. Quitar una de aquí no la
 * borra del sitio.
 */
import type { JSX } from 'preact';
import { useCallback, useEffect, useState } from 'preact/hooks';
import { Button, EmptyState } from '@sytue/ui';
import type { Locale } from '@sytue/i18n';
import { Orden, mover } from '../editor/propiedades/Orden.js';
import {
  GestorRecursos,
  listarRecursos,
  urlDeRecurso,
  type RecursoSitio,
} from '../editor/recursos/GestorRecursos.js';
import type { Traductor } from './tipos.js';

const MAX_FOTOS = 10;

interface Props {
  siteId: string;
  locale: Locale;
  t: Traductor;
  fotos: string[];
  onChange: (fotos: string[]) => void;
}

export function FotosProducto({ siteId, locale, t, fotos, onChange }: Props): JSX.Element {
  const [recursos, setRecursos] = useState<RecursoSitio[]>([]);
  const [eligiendo, setEligiendo] = useState(false);

  const cargar = useCallback(async () => {
    // Sin la lista no hay miniaturas, pero el orden y los identificadores siguen siendo los suyos.
    setRecursos(await listarRecursos(siteId).catch(() => []));
  }, [siteId]);
  useEffect(() => void cargar(), [cargar]);

  return (
    <fieldset class="border-border rounded-lg border p-4">
      <legend class="sytue-overline text-text-muted px-1">{t('store.photos')}</legend>
      {fotos.length === 0 ? (
        <EmptyState compact headingLevel={3} title={t('store.photos_empty')} />
      ) : (
        <ul class="space-y-2">
          {fotos.map((id, i) => {
            const r = recursos.find((x) => x.id === id);
            const nombre = r?.name ?? t('store.photo_number', { numero: i + 1 });
            return (
              <li key={id} class="flex items-center gap-3">
                <span class="bg-bg-subtle block h-12 w-12 shrink-0 overflow-hidden rounded-md">
                  {r ? (
                    <img
                      src={urlDeRecurso(siteId, r)}
                      alt=""
                      loading="lazy"
                      class="h-full w-full object-cover"
                    />
                  ) : null}
                </span>
                <span class="text-text min-w-0 flex-1 truncate text-sm">{nombre}</span>
                <Orden
                  t={t}
                  nombre={nombre}
                  indice={i}
                  total={fotos.length}
                  onMover={(delta) => onChange(mover(fotos, i, delta))}
                  onQuitar={() => onChange(fotos.filter((x) => x !== id))}
                />
              </li>
            );
          })}
        </ul>
      )}
      <Button
        class="mt-3"
        size="sm"
        variant="secondary"
        disabled={fotos.length >= MAX_FOTOS}
        onClick={() => setEligiendo(true)}
      >
        {t('store.photo_add')}
      </Button>
      {eligiendo ? (
        <GestorRecursos
          siteId={siteId}
          locale={locale}
          tipo="imagen"
          conFotosLibres={false}
          onCambio={cargar}
          onCerrar={() => setEligiendo(false)}
          onElegir={(elegido) => {
            if ('asset' in elegido && !fotos.includes(elegido.asset)) {
              onChange([...fotos, elegido.asset]);
            }
            setEligiendo(false);
          }}
        />
      ) : null}
    </fieldset>
  );
}
