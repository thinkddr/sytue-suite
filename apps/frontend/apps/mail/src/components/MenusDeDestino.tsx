/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los dos menús con los que se archiva correo, los mismos en el lector y en la barra de
 * lote: a qué carpeta va y qué etiquetas lleva.
 */
import type { JSX } from 'preact';
import { useEffect, useId, useRef, useState } from 'preact/hooks';
import { EmptyState, Icon, Input, MenuItem, MenuSeparator } from '@sytue/ui';
import type { Label, Mailbox } from '../client/mailApi.js';
import type { T } from '../i18n/index.js';
import { ordenarDestinos } from '../lib/buscarTexto.js';
import { Glyph } from './glyphs.js';
import { labelDot, mailboxLabel } from './utils.js';

/** Con más carpetas que estas se ofrece filtrarlas. */
const CARPETAS_A_LA_VISTA = 8;

export function MenuDeCarpetas({
  t,
  carpetas,
  onElegir,
}: {
  t: T;
  carpetas: readonly Mailbox[];
  onElegir: (carpeta: Mailbox) => void;
}): JSX.Element {
  const id = useId();
  const lista = useRef<HTMLDivElement>(null);
  const [filtro, setFiltro] = useState('');
  const conFiltro = carpetas.length > CARPETAS_A_LA_VISTA;
  // El menú enfoca su primera acción al abrirse; aquí lo primero es escribir. Con el dedo
  // no: subiría el teclado y taparía las carpetas.
  useEffect(() => {
    if (!conFiltro || window.matchMedia?.('(pointer: coarse)').matches) return;
    const vez = setTimeout(() => document.getElementById(id)?.focus(), 0);
    return () => clearTimeout(vez);
  }, [conFiltro, id]);
  const nombres = carpetas.map((c) => mailboxLabel(t, c.name, c.role));
  const orden = ordenarDestinos(nombres, filtro);
  return (
    <>
      {conFiltro ? (
        <div class="p-1">
          <Input
            id={id}
            type="search"
            value={filtro}
            placeholder={t('move.filter')}
            aria-label={t('move.filter')}
            onInput={(e) => setFiltro(e.currentTarget.value)}
            onKeyDown={(e) => {
              if (e.key === 'Enter' && orden.length > 0) {
                e.preventDefault();
                onElegir(carpetas[orden[0]!]!);
              } else if (e.key === 'ArrowDown') {
                e.preventDefault();
                e.stopPropagation();
                lista.current?.querySelector<HTMLElement>('[role="menuitem"]')?.focus();
              }
            }}
          />
        </div>
      ) : null}
      {/* Acotado: puede haber muchas carpetas; el menú hace scroll. */}
      <div ref={lista} class="max-h-72 overflow-y-auto">
        {orden.map((i) => (
          <MenuItem
            key={carpetas[i]!.id}
            icon={<Glyph name="folder" />}
            onClick={() => onElegir(carpetas[i]!)}
          >
            {nombres[i]}
          </MenuItem>
        ))}
        {orden.length === 0 ? (
          <div role="status">
            <EmptyState compact title={t('goTo.empty')} />
          </div>
        ) : null}
      </div>
    </>
  );
}

/** Si la llevan todos los mensajes, alguno o ninguno. */
export type EstadoDeEtiqueta = true | false | 'mixed';

export function MenuDeEtiquetas({
  t,
  etiquetas,
  estado,
  onAlternar,
  onCrear,
}: {
  t: T;
  etiquetas: readonly Label[];
  estado: (id: string) => EstadoDeEtiqueta;
  /** `poner` a false solo si la llevaban todos. */
  onAlternar: (id: string, poner: boolean) => void;
  /** Abre el diálogo de etiquetas. Sin conexión no hay. */
  onCrear?: (() => void) | undefined;
}): JSX.Element {
  return (
    <>
      <div class="max-h-72 min-w-[220px] overflow-y-auto">
        {etiquetas.length === 0 ? (
          <p class="text-text-subtle px-3 py-2 text-sm">{t('reader.noLabelsYet')}</p>
        ) : (
          etiquetas.map((l) => {
            const la = estado(l.id);
            return (
              <MenuItem
                key={l.id}
                role="menuitemcheckbox"
                aria-checked={la}
                onClick={() => onAlternar(l.id, la !== true)}
              >
                <span class="flex min-w-0 flex-1 items-center gap-2">
                  <span
                    class="h-2.5 w-2.5 shrink-0 rounded-full"
                    style={{ background: labelDot(l.color) }}
                    aria-hidden="true"
                  />
                  <span class="flex-1 truncate">{l.name}</span>
                  {la ? (
                    <Icon
                      name={la === 'mixed' ? 'minus' : 'check'}
                      size={16}
                      class="text-primary-text"
                    />
                  ) : null}
                </span>
              </MenuItem>
            );
          })
        )}
      </div>
      {onCrear ? (
        <>
          <MenuSeparator />
          <MenuItem icon={<Icon name="plus" size={16} />} onClick={onCrear}>
            {t('labels.emptyAction')}
          </MenuItem>
        </>
      ) : null}
    </>
  );
}
