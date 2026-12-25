/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El cuaderno como tablero (client/tablero.ts): una columna por estado de la etiqueta
 * elegida. Una nota se mueve arrastrando su asa, con ratón o dedo, o desde «⋯» de su
 * tarjeta, que vale igual con teclado y lector de pantalla (WCAG 2.5.7). Pulsar su título la
 * abre en el cuaderno.
 */
import type { JSX } from 'preact';
import { useRef, useState } from 'preact/hooks';
import {
  Button,
  EmptyState,
  Icon,
  IconButton,
  MenuItem,
  Select,
  cx,
  usePointerDrag,
} from '@sytue/ui';
import { colorDeUsuario } from '@sytue/config';
import type { Note, Tag } from '@sytue/api-clients';
import type { T } from '../i18n/index.js';
import { resumenNota, terminada } from '../client/diario.js';
import { extracto } from '../client/extracto.js';
import { columnasDe, estadoDe } from '../client/tablero.js';
import { Glyph } from './glyphs.js';
import { MenuDeAcciones } from './MenuDeAcciones.js';

/** Lo que hay que mover el puntero para que sea arrastrar y no pulsar. */
const UMBRAL = 4;

export function TableroDeNotas({
  t,
  tag,
  tags,
  notas,
  soloLectura,
  onEtiqueta,
  onMover,
  onAbrir,
  onCerrar,
}: {
  t: T;
  tag: Tag;
  tags: readonly Tag[];
  /** Las notas del cuaderno, en claro y en su orden. */
  notas: readonly Note[];
  soloLectura: boolean;
  onEtiqueta: (id: string) => void;
  onMover: (n: Note, estado: string | null) => void;
  onAbrir: (n: Note) => void;
  onCerrar: () => void;
}): JSX.Element {
  const columnas = columnasDe(tag, notas, t('board.none'));
  const panel = useRef<HTMLDivElement>(null);
  const [destino, setDestino] = useState<string | null>(null);
  const [volando, setVolando] = useState<{ nombre: string; x: number; y: number } | null>(null);
  const [aviso, setAviso] = useState('');
  const nombreDe = (n: Note) => resumenNota(n, 80) || t('note.untitled');

  const mover = (n: Note, estado: string | null) => {
    if (estadoDe(n, tag) === estado) return;
    onMover(n, estado);
    const nombre = columnas.find((c) => c.estado === estado)?.nombre ?? '';
    setAviso(t('move.done', { name: nombre }));
  };
  /** La columna bajo el puntero, por su clave (`''`, la de sin etiqueta). */
  const columnaEn = (x: number, y: number): string | null =>
    document
      .elementsFromPoint(x, y)
      .map((e) => e.closest<HTMLElement>('[data-notes-column]'))
      .find((e) => e && panel.current?.contains(e))?.dataset.notesColumn ?? null;
  const soltar = () => {
    setDestino(null);
    setVolando(null);
  };
  const arrastre = usePointerDrag<{ nota: Note; x0: number; y0: number }>({
    scrollContainer: () => panel.current,
    onMove: ({ data, clientX, clientY, dxRaw, dyRaw }) => {
      if (Math.hypot(dxRaw, dyRaw) < UMBRAL) return;
      setDestino(columnaEn(clientX, clientY));
      setVolando({ nombre: nombreDe(data.nota), x: clientX, y: clientY });
    },
    onCancel: soltar,
    onEnd: ({ nota, x0, y0 }, e) => {
      soltar();
      if (Math.hypot(e.clientX - x0, e.clientY - y0) < UMBRAL) return;
      const clave = columnaEn(e.clientX, e.clientY);
      if (clave !== null) mover(nota, clave || null);
    },
  });

  return (
    <div class="flex min-h-full flex-col gap-3 px-4 py-4 sm:px-6">
      <div class="flex flex-wrap items-center gap-2">
        <Select
          size="sm"
          class="w-auto max-w-full"
          aria-label={t('board.tag')}
          value={tag.id}
          onChange={(e) => onEtiqueta(e.currentTarget.value)}
        >
          {tags.map((x) => (
            <option key={x.id} value={x.id}>
              {x.name}
            </option>
          ))}
        </Select>
        <Button size="sm" variant="ghost" onClick={onCerrar}>
          {t('board.close')}
        </Button>
      </div>
      <div
        ref={panel}
        data-scroll-x
        class="flex flex-1 items-stretch gap-3 overflow-x-auto pb-2 max-sm:snap-x max-sm:snap-mandatory"
      >
        {columnas.map((c) => (
          <section
            key={c.estado ?? ''}
            data-notes-column={c.estado ?? ''}
            aria-label={`${c.nombre}: ${t('notebook.notes', { count: c.notas.length })}`}
            class={cx(
              'border-border-subtle bg-bg-subtle/50 flex min-h-48 w-72 shrink-0 flex-col gap-2 rounded-lg border p-3 max-sm:w-[min(82vw,18rem)] max-sm:snap-start',
              destino === (c.estado ?? '') && 'ring-primary bg-selected/35 ring-2 ring-inset',
            )}
          >
            <h3 class="text-text flex items-center gap-2 text-sm font-semibold">
              {c.color ? (
                <span
                  aria-hidden="true"
                  class="h-2.5 w-2.5 shrink-0 rounded-full"
                  style={{ background: colorDeUsuario(c.color) ?? c.color }}
                />
              ) : null}
              <span class="min-w-0 flex-1 truncate" title={c.nombre}>
                {c.nombre}
              </span>
              <span class="text-text-muted text-xs font-medium tabular-nums" aria-hidden="true">
                {c.notas.length}
              </span>
            </h3>
            {c.notas.length === 0 ? (
              <EmptyState
                compact
                headingLevel={4}
                title={t('board.empty')}
                class="border-border-subtle flex-1 rounded-md border border-dashed"
              />
            ) : (
              <ul class="flex flex-col gap-2">
                {c.notas.map((n) => {
                  const nombre = nombreDe(n);
                  return (
                    <li
                      key={n.id}
                      class="border-border-subtle bg-surface flex min-w-0 items-start gap-1 rounded-md border p-2"
                    >
                      {soloLectura ? null : (
                        <IconButton
                          size="sm"
                          // Sin tabulación: con el teclado se mueve desde «⋯».
                          tabIndex={-1}
                          label={`${t('history.move')}: ${nombre}`}
                          class="shrink-0 cursor-grab touch-none select-none active:cursor-grabbing"
                          onPointerDown={(e) =>
                            arrastre.iniciarArrastre(e, { nota: n, x0: e.clientX, y0: e.clientY })
                          }
                          onPointerMove={arrastre.onPointerMove}
                          onPointerUp={arrastre.onPointerUp}
                          onPointerCancel={arrastre.onPointerCancel}
                          onLostPointerCapture={arrastre.onLostPointerCapture}
                        >
                          <Glyph name="drag" size={16} />
                        </IconButton>
                      )}
                      <button
                        type="button"
                        class="text-text sytue-focus-ring min-w-0 flex-1 rounded-sm py-0.5 text-left text-sm pointer-coarse:min-h-[max(44px,2.75rem)]"
                        onClick={() => onAbrir(n)}
                      >
                        <span
                          class={cx(
                            'line-clamp-3 font-medium break-words',
                            terminada(n) && 'text-text-muted line-through',
                          )}
                        >
                          {nombre}
                        </span>
                        {n.title && n.content ? (
                          <span class="sytue-meta line-clamp-2 block">
                            {extracto(n.content, 120)}
                          </span>
                        ) : null}
                      </button>
                      {soloLectura ? null : (
                        <MenuDeAcciones
                          class="shrink-0"
                          align="end"
                          label={`${t('common.more')}: ${nombre}`}
                          trigger={(props) => (
                            <IconButton
                              {...props}
                              size="sm"
                              label={`${t('common.more')}: ${nombre}`}
                            >
                              <Icon name="ellipsis" size={16} />
                            </IconButton>
                          )}
                        >
                          {columnas
                            .filter((x) => x.estado !== c.estado)
                            .map((x) => (
                              <MenuItem
                                key={x.estado ?? ''}
                                size="sm"
                                onClick={() => mover(n, x.estado)}
                              >
                                {t('board.moveTo', { name: x.nombre })}
                              </MenuItem>
                            ))}
                        </MenuDeAcciones>
                      )}
                    </li>
                  );
                })}
              </ul>
            )}
          </section>
        ))}
      </div>
      {volando ? (
        <div
          aria-hidden="true"
          class="border-border bg-surface text-text pointer-events-none fixed z-50 max-w-64 truncate rounded-md border px-3 py-2 text-sm font-medium shadow-sm"
          style={{
            left: `${Math.max(8, Math.min(volando.x + 12, window.innerWidth - 272))}px`,
            top: `${Math.max(8, Math.min(volando.y + 12, window.innerHeight - 52))}px`,
          }}
        >
          {volando.nombre}
        </div>
      ) : null}
      <p class="sr-only" role="status" aria-live="polite">
        {aviso}
      </p>
    </div>
  );
}
