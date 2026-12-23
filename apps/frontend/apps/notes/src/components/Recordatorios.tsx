/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * «Recordatorios»: los míos en todas las notas, los que ya pasaron, los de hoy y los que
 * vienen. El servicio solo sabe de qué nota es cada uno —una cifrada no le deja ver ni el
 * título—, así que los nombres los pone quien llama con las notas ya leídas. Pulsar la fila
 * abre la nota; pulsar la fecha, el diálogo para cambiarla o quitarla.
 */
import type { JSX } from 'preact';
import { Icon } from '@sytue/ui';
import type { Note, Reminder } from '@sytue/api-clients';
import type { T } from '../i18n/index.js';
import { resumenNota } from '../client/diario.js';
import { porCuando, type GrupoDeRecordatorios } from '../client/recordatorios.js';
import { RecordatorioEnFila } from './NoteCard.js';
import { CargaDePagina, FalloDePagina, PaginaConTitulo, VacioDePagina } from './EstadosPagina.js';

const ROTULO = {
  vencidos: 'reminders.overdue',
  hoy: 'daily.today',
  proximos: 'reminders.upcoming',
} as const satisfies Record<GrupoDeRecordatorios, string>;

export function PanelRecordatorios({
  t,
  recordatorios,
  notas,
  cuadernoDe,
  colorDe,
  fallo = false,
  onReintentar,
  onAbrir,
  onCambiar,
}: {
  t: T;
  /** null mientras carga. */
  recordatorios: readonly Reminder[] | null;
  /** Las notas de esos recordatorios, en claro las que se pueden leer. */
  notas: ReadonlyMap<string, Note>;
  cuadernoDe: (notebookId: string) => string;
  colorDe?: (notebookId: string) => string | undefined;
  fallo?: boolean;
  onReintentar: () => void;
  /** Abre la nota dentro de la app; `false` si no puede, y se sigue el enlace. */
  onAbrir: (h: { id: string; notebook_id: string }) => boolean;
  onCambiar: (n: Note) => void;
}): JSX.Element {
  const nombreDe = (r: Reminder): string => {
    const n = notas.get(r.note_id);
    if (n?.content_cipher && !n.title && !n.content) return t('reminders.locked');
    return (n && resumenNota(n, 140)) || t('note.untitled');
  };
  return (
    <PaginaConTitulo titulo={t('reminders.title')}>
      {fallo ? (
        <FalloDePagina t={t} onReintentar={onReintentar} />
      ) : recordatorios === null ? (
        <CargaDePagina />
      ) : recordatorios.length === 0 ? (
        <VacioDePagina frase={t('reminders.empty')} pista={t('reminders.emptyHint')} icono="bell" />
      ) : (
        porCuando(recordatorios).map(({ grupo, lista }) => (
          <section key={grupo} class="notes-group-block" aria-label={t(ROTULO[grupo])}>
            <h3 class="notes-group notes-group--fila">
              <span class={grupo === 'vencidos' ? 'notes-overdue' : 'notes-group-label'}>
                {t(ROTULO[grupo])}
              </span>
            </h3>
            <ul class="notes-rows">
              {lista.map((r) => {
                const n = notas.get(r.note_id);
                const color = colorDe?.(r.notebook_id);
                const cuaderno = cuadernoDe(r.notebook_id);
                return (
                  <li key={r.note_id} class="notes-row">
                    <span class="notes-stream-glyph">
                      <Icon name="bell" size={14} />
                    </span>
                    <a
                      href={`?notebook=${encodeURIComponent(r.notebook_id)}&note=${encodeURIComponent(r.note_id)}`}
                      class="text-text sytue-focus-ring min-w-0 flex-1 rounded-sm text-base pointer-coarse:min-h-[max(44px,2.75rem)]"
                      onClick={(e) => {
                        if (e.button || e.metaKey || e.ctrlKey || e.shiftKey || e.altKey) return;
                        if (onAbrir({ id: r.note_id, notebook_id: r.notebook_id }))
                          e.preventDefault();
                      }}
                    >
                      <span class="block truncate">{nombreDe(r)}</span>
                      {cuaderno ? (
                        <span class="text-text-subtle flex items-center gap-1.5 text-xs">
                          {color ? (
                            <span
                              aria-hidden="true"
                              class="notes-group-dot"
                              style={{ background: color }}
                            />
                          ) : null}
                          <span class="truncate">{cuaderno}</span>
                        </span>
                      ) : null}
                    </a>
                    <RecordatorioEnFila
                      t={t}
                      r={r}
                      {...(n ? { onClick: () => onCambiar(n) } : {})}
                    />
                  </li>
                );
              })}
            </ul>
          </section>
        ))
      )}
    </PaginaConTitulo>
  );
}
