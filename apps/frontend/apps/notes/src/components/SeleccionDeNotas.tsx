/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * ELEGIR VARIAS NOTAS del cuaderno para moverlas, etiquetarlas, fijarlas o eliminarlas de
 * una vez. Es la misma lista en las cuatro formas del cuaderno —lista, columnas, lienzo y
 * árbol—: con casillas, sin arrastres ni editor que se abran al querer marcar. Mayús + clic
 * marca el tramo, como en Drive; Escape o el aspa de la barra salen.
 */
import type { JSX } from 'preact';
import { useId, useRef } from 'preact/hooks';
import { BulkActionBar, Button, Checkbox, Icon, cx, marcarConTramo } from '@sytue/ui';
import { colorDeUsuario } from '@sytue/config';
import type { Note } from '@sytue/api-clients';
import type { T } from '../i18n/index.js';
import { resumenNota, terminada } from '../client/diario.js';
import { estaProtegida } from '../client/marcas.js';
import { sePuedenJuntar } from '../client/partes.js';
import { VacioDePagina } from './EstadosPagina.js';
import { Glyph } from './glyphs.js';

export function SeleccionDeNotas({
  t,
  titulo,
  notas,
  marcadas,
  onMarcadas,
  onCerrar,
  ocupado,
  onMover,
  onEtiquetar,
  onJuntar,
  onFijar,
  onEliminar,
}: {
  t: T;
  titulo: string;
  /** Las que se ven en el cuaderno, en su orden y en claro. */
  notas: readonly Note[];
  marcadas: ReadonlySet<string>;
  onMarcadas: (m: ReadonlySet<string>) => void;
  onCerrar: () => void;
  /** Hay una acción en marcha: las demás esperan. */
  ocupado: boolean;
  /** Sin él (cuaderno cifrado, o único) no se ofrece mover. */
  onMover?: (() => void) | undefined;
  onEtiquetar: () => void;
  /** «Juntar en una nota»: las marcadas, en el orden en que se ven. */
  onJuntar: () => void;
  onFijar: (fijar: boolean) => void;
  onEliminar: () => void;
}): JSX.Element {
  const ancla = useRef(-1);
  const elegidas = notas.filter((n) => marcadas.has(n.id));
  const todas = notas.length > 0 && elegidas.length === notas.length;
  const fijadas = elegidas.length > 0 && elegidas.every((n) => n.pinned);
  const juntables = sePuedenJuntar(elegidas);
  const ayudaJuntar = useId();
  return (
    <div class="flex min-h-full flex-col">
      <BulkActionBar
        class="sticky top-0 z-10"
        count={elegidas.length}
        countLabel={t('select.count', { count: elegidas.length })}
        onClear={onCerrar}
      >
        {onMover ? (
          <Button size="sm" variant="ghost" disabled={ocupado} onClick={onMover}>
            {t('note.moveTo')}
          </Button>
        ) : null}
        <Button size="sm" variant="ghost" disabled={ocupado} onClick={onEtiquetar}>
          {t('tags.apply')}
        </Button>
        {/* Inerte y no `disabled`: así se llega con el tabulador a saber por qué no se puede. */}
        <Button
          size="sm"
          variant="ghost"
          disabled={ocupado}
          aria-disabled={!juntables}
          aria-describedby={juntables ? undefined : ayudaJuntar}
          title={juntables ? undefined : t('select.mergeHint')}
          class={cx(!juntables && 'cursor-not-allowed opacity-60')}
          leadingIcon={<Glyph name="combinar" size={16} />}
          onClick={() => juntables && onJuntar()}
        >
          <span class="max-sm:sr-only">{t('select.merge')}</span>
        </Button>
        <span id={ayudaJuntar} class="sr-only">
          {t('select.mergeHint')}
        </span>
        <Button size="sm" variant="ghost" disabled={ocupado} onClick={() => onFijar(!fijadas)}>
          {t(fijadas ? 'note.unpin' : 'note.pin')}
        </Button>
        <Button size="sm" variant="ghost" disabled={ocupado} onClick={onEliminar}>
          {t('common.delete')}
        </Button>
      </BulkActionBar>
      <div class="notes-col notes-page">
        <div class="notes-page-head">
          <h2 class="notes-page-title">{titulo}</h2>
          <Button size="sm" variant="ghost" onClick={onCerrar}>
            {t('common.done')}
          </Button>
        </div>
        {notas.length === 0 ? (
          <VacioDePagina frase={t('select.empty')} glifo={<Glyph name="note" size={32} />} />
        ) : (
          <>
            <Checkbox
              label={t('select.all')}
              checked={todas}
              onChange={() => onMarcadas(todas ? new Set() : new Set(notas.map((n) => n.id)))}
            />
            <ul class="notes-rows mt-2" aria-label={t('select.start')}>
              {notas.map((n, i) => (
                <li key={n.id}>
                  <label
                    class={cx(
                      'notes-row cursor-pointer select-none pointer-coarse:min-h-[max(44px,2.75rem)]',
                      marcadas.has(n.id) && 'bg-selected',
                    )}
                  >
                    <span class="notes-stream-glyph">
                      <Checkbox
                        checked={marcadas.has(n.id)}
                        aria-label={resumenNota(n, 80) || t('note.untitled')}
                        onClick={(e: MouseEvent) => {
                          const r = marcarConTramo(marcadas, notas, i, ancla.current, e.shiftKey);
                          ancla.current = r.ancla;
                          onMarcadas(r.marcadas);
                        }}
                      />
                    </span>
                    <span
                      class={cx(
                        'text-text min-w-0 flex-1 truncate text-base',
                        terminada(n) && 'text-text-muted line-through',
                      )}
                    >
                      {resumenNota(n, 140) || t('note.untitled')}
                    </span>
                    {n.states?.map((s) => (
                      <span
                        key={s.state_id}
                        role="img"
                        aria-label={`${s.tag_name}: ${s.name}`}
                        class="mt-1.5 inline-block h-2 w-2 shrink-0 rounded-full"
                        style={{ background: colorDeUsuario(s.color) ?? s.color }}
                      />
                    ))}
                    {estaProtegida(n.data) ? (
                      <Icon
                        name="lock"
                        size={16}
                        class="text-text-subtle mt-0.5 shrink-0"
                        aria-label={t('note.protected')}
                      />
                    ) : null}
                    {n.pinned ? (
                      <Glyph
                        name="pin"
                        size={16}
                        class="text-primary-text mt-0.5 shrink-0"
                        aria-label={t('focus.pinned')}
                      />
                    ) : null}
                  </label>
                </li>
              ))}
            </ul>
          </>
        )}
      </div>
    </div>
  );
}
