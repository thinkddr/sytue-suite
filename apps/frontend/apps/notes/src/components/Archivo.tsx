/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las dos vistas que cruzan cuadernos sin ser una búsqueda: «Fijadas» (lo que
 * se fijó arriba en cualquier cuaderno) y «Archivo» (los cuadernos que salieron
 * del árbol sin borrarse). La lista de resultados es la de la búsqueda.
 */
import type { JSX } from 'preact';
import { useRef } from 'preact/hooks';
import { Button, IconButton, Resaltado, cx } from '@sytue/ui';
import type { Notebook, NoteHit } from '@sytue/api-clients';
import type { T } from '../i18n/index.js';
import { Glyph } from './glyphs.js';
import { CargaDePagina, FalloDePagina, PaginaConTitulo, VacioDePagina } from './EstadosPagina.js';

/**
 * Filas de notas de varios cuadernos: título y fragmento, y lleva a la nota. Con
 * `consulta` (la búsqueda), lo buscado sale resaltado.
 */
export function ListaDeHits({
  hits,
  consulta = '',
  colorDe,
  onAbrir,
  accion,
}: {
  hits: readonly NoteHit[];
  consulta?: string;
  /** El color (ya resuelto) del cuaderno de cada nota: su punto, como en el lateral. */
  colorDe?: (notebookId: string) => string | undefined;
  /**
   * Abre la nota dentro de la app, sin recargar la página. Devuelve `false` si no
   * puede (un cuaderno que no está en el árbol) y entonces se sigue el enlace. Con
   * Ctrl, Mayús o la rueda el enlace se abre aparte, como cualquier enlace.
   */
  onAbrir?: (h: NoteHit) => boolean;
  /** Lo que lleve cada fila al final, fuera del enlace. */
  accion?: (h: NoteHit, i: number) => JSX.Element | null;
}): JSX.Element {
  return (
    <ul class="notes-rows">
      {hits.map((h, i) => {
        // Una nota sin título es su propio texto, no el nombre de su cuaderno.
        const titulo = h.title || h.snippet.split('\n')[0]!.trim() || h.notebook;
        const fragmento = h.title ? h.snippet : '';
        const color = colorDe?.(h.notebook_id);
        return (
          <li key={h.id} class={accion && 'flex items-start gap-1'}>
            <a
              href={`?notebook=${encodeURIComponent(h.notebook_id)}&note=${encodeURIComponent(h.id)}`}
              class={cx('notes-row sytue-focus-ring', accion && 'min-w-0 flex-1')}
              onClick={(e) => {
                if (!onAbrir || e.button !== 0 || e.metaKey || e.ctrlKey || e.shiftKey || e.altKey)
                  return;
                if (onAbrir(h)) e.preventDefault();
              }}
            >
              <span class="notes-stream-glyph">
                {h.kind === 'todo' || h.kind === 'link' ? (
                  <Glyph name={h.kind} size={18} />
                ) : (
                  <span class="notes-stream-bullet" aria-hidden="true" />
                )}
              </span>
              <span class="min-w-0 flex-1">
                <span class="text-text block truncate text-base">
                  <Resaltado texto={titulo} consulta={consulta} />
                </span>
                {fragmento ? (
                  <span class="sytue-meta line-clamp-2 block">
                    <Resaltado texto={fragmento} consulta={consulta} />
                  </span>
                ) : null}
              </span>
              {h.notebook ? (
                <span class="text-text-subtle flex max-w-40 shrink-0 items-center gap-1.5 pt-0.5 text-xs">
                  {color ? (
                    <span
                      aria-hidden="true"
                      class="notes-group-dot"
                      style={{ background: color }}
                    />
                  ) : null}
                  <span class="truncate">{h.notebook}</span>
                </span>
              ) : null}
            </a>
            {accion?.(h, i)}
          </li>
        );
      })}
    </ul>
  );
}

/**
 * «Fijadas»: las notas fijadas de todos los cuadernos visibles. Con su título desde el
 * principio: filas en gris mientras llegan, el vacío con la chincheta y qué hacer, o el
 * fallo con «Reintentar».
 */
export function PanelFijadas({
  t,
  hits,
  fallo = false,
  onReintentar,
  colorDe,
  onAbrir,
  puedeDesfijar = () => true,
  onDesfijar,
}: {
  t: T;
  /** null mientras carga. */
  hits: NoteHit[] | null;
  colorDe?: (notebookId: string) => string | undefined;
  /** No han llegado: se dice, no se enseña «no hay notas fijadas». */
  fallo?: boolean;
  onReintentar?: () => void;
  onAbrir?: (h: NoteHit) => boolean;
  /** Si en su cuaderno se puede escribir. */
  puedeDesfijar?: (h: NoteHit) => boolean;
  onDesfijar?: (h: NoteHit) => void;
}): JSX.Element {
  const titulo = useRef<HTMLHeadingElement>(null);
  return (
    <PaginaConTitulo titulo={t('focus.pinned')} tituloRef={titulo}>
      {fallo && onReintentar ? (
        <FalloDePagina t={t} onReintentar={onReintentar} />
      ) : hits === null ? (
        <CargaDePagina />
      ) : hits.length === 0 ? (
        <VacioDePagina
          frase={t('pinned.empty')}
          pista={t('pinned.emptyHint')}
          glifo={<Glyph name="pin" size={32} />}
        />
      ) : (
        <ListaDeHits
          hits={hits}
          {...(colorDe ? { colorDe } : {})}
          {...(onAbrir ? { onAbrir } : {})}
          {...(onDesfijar
            ? {
                accion: (h: NoteHit, i: number) =>
                  puedeDesfijar(h) ? (
                    <IconButton
                      data-desfijar
                      label={`${t('note.unpin')}: ${h.title || h.snippet.split('\n')[0]!.trim() || h.notebook}`}
                      onClick={() => {
                        onDesfijar(h);
                        // Su fila se va: el foco, a la que ocupa su sitio o al título.
                        requestAnimationFrame(() => {
                          const quedan = document.querySelectorAll<HTMLElement>('[data-desfijar]');
                          (quedan[Math.min(i, quedan.length - 1)] ?? titulo.current)?.focus();
                        });
                      }}
                    >
                      <Glyph name="pin" size={16} class="text-primary-text" />
                    </IconButton>
                  ) : null,
              }
            : {})}
        />
      )}
    </PaginaConTitulo>
  );
}

/** «Archivo»: la cabeza de cada rama archivada, para abrirla o devolverla al árbol. */
export function PanelArchivo({
  t,
  cuadernos,
  userId,
  onAbrir,
  onDesarchivar,
}: {
  t: T;
  cuadernos: Notebook[];
  /** Solo el dueño devuelve un cuaderno; a los demás el servicio les dice 404. */
  userId: string;
  onAbrir: (nb: Notebook) => void;
  onDesarchivar: (nb: Notebook) => void;
}): JSX.Element {
  if (cuadernos.length === 0)
    return (
      <PaginaConTitulo titulo={t('archive.title')}>
        <VacioDePagina
          frase={t('archive.empty')}
          pista={t('archive.emptyHint')}
          glifo={<Glyph name="archive" size={32} />}
        />
      </PaginaConTitulo>
    );
  return (
    <div class="notes-col notes-page">
      <div class="notes-page-head">
        <h2 class="notes-page-title">{t('archive.title')}</h2>
      </div>
      <ul class="notes-rows">
        {cuadernos.map((nb) => (
          <li key={nb.id} class="notes-row items-center">
            <span class="notes-stream-glyph mt-0!">
              <Glyph name="notebook" size={18} />
            </span>
            <button
              type="button"
              class="text-text sytue-focus-ring min-w-0 flex-1 truncate rounded-sm text-left text-base pointer-coarse:min-h-[max(44px,2.75rem)]"
              onClick={() => onAbrir(nb)}
            >
              {nb.title}
            </button>
            <span class="text-text-subtle shrink-0 text-xs tabular-nums">{nb.note_count}</span>
            {nb.owner_sub === userId ? (
              <span class="notes-row-actions">
                <Button size="xs" variant="ghost" onClick={() => onDesarchivar(nb)}>
                  {t('archive.unarchive')}
                </Button>
              </span>
            ) : null}
          </li>
        ))}
      </ul>
    </div>
  );
}
