/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * «Buscar en la conversación»: la franja con el campo y las flechas. Lo encontrado se
 * enseña bajo la cabecera de cada mensaje, con lo de al lado: dentro del cuerpo no se
 * puede marcar, que va en un marco aislado.
 */
import type { JSX } from 'preact';
import { useEffect } from 'preact/hooks';
import { IconButton, Icon, Input, Spinner } from '@sytue/ui';
import type { T } from '../i18n/index.js';
import { ALREDEDOR, MINIMO_BUSCADO, type Fragmento } from '../lib/buscarTexto.js';

export const ID_BUSCAR_EN_HILO = 'buscar-en-conversacion';

export function FranjaDeBusqueda({
  t,
  consulta,
  total,
  leyendo,
  onConsulta,
  onPaso,
  onClose,
}: {
  t: T;
  consulta: string;
  total: number;
  /** Aún se están leyendo los mensajes que faltaban. */
  leyendo: boolean;
  onConsulta: (consulta: string) => void;
  /** Al mensaje siguiente o al anterior con algo encontrado. */
  onPaso: (siguiente: boolean) => void;
  onClose: () => void;
}): JSX.Element {
  useEffect(() => document.getElementById(ID_BUSCAR_EN_HILO)?.focus(), []);
  const buscando = Array.from(consulta.trim()).length >= MINIMO_BUSCADO;
  return (
    <div class="mt-3 flex flex-wrap items-center gap-2" role="search" aria-label={t('find.action')}>
      <Input
        id={ID_BUSCAR_EN_HILO}
        type="search"
        class="min-w-40 flex-1"
        value={consulta}
        placeholder={t('find.action')}
        aria-label={t('find.action')}
        onInput={(e) => onConsulta(e.currentTarget.value)}
        onKeyDown={(e) => {
          if (e.key === 'Enter') {
            e.preventDefault();
            onPaso(!e.shiftKey);
          } else if (e.key === 'Escape') {
            e.preventDefault();
            e.stopPropagation();
            onClose();
          }
        }}
      />
      <span class="text-text-muted text-sm tabular-nums" role="status">
        {!buscando ? null : leyendo ? (
          <Spinner size={16} label={t('common.loading')} />
        ) : total > 0 ? (
          t('find.matches', { count: total })
        ) : (
          t('find.none')
        )}
      </span>
      <span class="flex items-center">
        <IconButton
          size="sm"
          label={t('find.previous')}
          disabled={total === 0}
          onClick={() => onPaso(false)}
        >
          <Icon name="chevronUp" size={16} />
        </IconButton>
        <IconButton
          size="sm"
          label={t('find.next')}
          disabled={total === 0}
          onClick={() => onPaso(true)}
        >
          <Icon name="chevronDown" size={16} />
        </IconButton>
        <IconButton size="sm" label={t('common.close')} onClick={onClose}>
          <Icon name="close" size={16} />
        </IconButton>
      </span>
    </div>
  );
}

/** Lo encontrado en un mensaje, bajo su cabecera. */
export function FragmentosEncontrados({
  fragmentos,
}: {
  fragmentos: readonly Fragmento[];
}): JSX.Element {
  return (
    <ul class="bg-bg-subtle text-text-muted mx-4 mb-2 flex flex-col gap-1 rounded-md px-3 py-2 text-sm sm:mx-5">
      {fragmentos.map((f, i) => (
        <li key={i} class="[overflow-wrap:anywhere]">
          {Array.from(f.antes).length === ALREDEDOR ? '…' : null}
          {f.antes}
          <strong class="text-text font-bold">{f.coincide}</strong>
          {f.despues}
          {Array.from(f.despues).length === ALREDEDOR ? '…' : null}
        </li>
      ))}
    </ul>
  );
}
