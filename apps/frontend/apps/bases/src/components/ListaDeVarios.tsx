/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Marcar varios de una lista: las opciones de una selección múltiple o los registros de
 * un enlace. La usan el selector de una celda y la ficha del registro. En un enlace cuya
 * tabla se puede escribir, lo que se busca y no está se crea sin salir de aquí: antes
 * había que cerrar, cambiar de tabla, darlo de alta y volver a empezar.
 */
import type { JSX } from 'preact';
import { useState } from 'preact/hooks';
import { contiene, plegar } from '@sytue/i18n';
import { Button, Checkbox, EmptyState, Icon, Input } from '@sytue/ui';
import type { T } from '../i18n/index.js';
import { alternar } from '../lib/ficha.js';
import type { OpcionEnlace } from './Rejilla.js';

/** A partir de cuántas opciones la lista lleva su búsqueda. */
const UMBRAL_BUSQUEDA = 8;

/** Crea en la tabla enlazada el registro de ese nombre; un texto es por qué no se pudo. */
export type CrearEnlazado = (nombre: string) => Promise<OpcionEnlace | string>;

export function ListaDeVarios(p: {
  t: T;
  /** El nombre del campo, para la búsqueda. */
  nombre: string;
  opciones: OpcionEnlace[];
  marcados: string[];
  /** Cómo se llama uno marcado que no está entre las opciones. */
  etiquetaDe?: (id: string) => string;
  onMarcar: (ids: string[]) => void;
  /** Sin ella no se ofrece crear. */
  onCrear?: CrearEnlazado | undefined;
}): JSX.Element {
  const { t, marcados, onCrear } = p;
  const [q, setQ] = useState('');
  const [creando, setCreando] = useState(false);
  const [error, setError] = useState('');
  const orden = p.opciones.map((o) => o.id);
  // Lo marcado que no está entre las opciones (un valor que ya no es opción, un enlace más
  // allá de los que se cargan) se enseña también: se ve y se puede desmarcar.
  const todas = [
    ...p.opciones,
    ...marcados
      .filter((id) => !orden.includes(id))
      .map((id) => ({ id, etiqueta: p.etiquetaDe?.(id) ?? id })),
  ];
  const limpio = q.trim();
  const vistas = todas.filter((o) => contiene(o.etiqueta, limpio));
  const existe = todas.some((o) => plegar(o.etiqueta) === plegar(limpio));

  async function crear(): Promise<void> {
    if (!onCrear || creando) return;
    setCreando(true);
    setError('');
    const r = await onCrear(limpio);
    setCreando(false);
    if (typeof r === 'string') {
      setError(r);
      return;
    }
    p.onMarcar([...marcados, r.id]);
    setQ('');
  }

  return (
    <div class="flex min-w-0 flex-col gap-1.5">
      {todas.length > UMBRAL_BUSQUEDA || onCrear ? (
        <Input
          type="search"
          leadingIcon={<Icon name="search" size={16} />}
          aria-label={t('record.search', { name: p.nombre })}
          placeholder={t('record.search', { name: p.nombre })}
          value={q}
          onInput={(e) => setQ(e.currentTarget.value)}
        />
      ) : null}
      {todas.length === 0 ? (
        <EmptyState compact title={t('pick.none')} />
      ) : (
        <ul class="flex max-h-56 flex-col gap-1 overflow-y-auto">
          {vistas.map((o) => (
            <li key={o.id}>
              <Checkbox
                label={o.etiqueta}
                checked={marcados.includes(o.id)}
                onChange={(e) =>
                  p.onMarcar(alternar(marcados, o.id, e.currentTarget.checked, orden))
                }
              />
            </li>
          ))}
        </ul>
      )}
      {todas.length > 0 && vistas.length === 0 ? (
        <p class="text-text-muted text-sm" role="status">
          {t('record.noMatches')}
        </p>
      ) : null}
      {onCrear && limpio && !existe ? (
        <div>
          <Button
            variant="secondary"
            size="sm"
            class="max-w-full"
            loading={creando}
            leadingIcon={<Icon name="plus" size={14} />}
            onClick={() => void crear()}
          >
            <span class="truncate">{t('pick.create', { name: limpio })}</span>
          </Button>
        </div>
      ) : onCrear && todas.length === 0 ? (
        <p class="text-text-muted text-xs">{t('pick.createHelp')}</p>
      ) : null}
      {error ? (
        <p role="alert" class="text-danger-text text-sm">
          {error}
        </p>
      ) : null}
    </div>
  );
}
