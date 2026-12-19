/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * ConMarcas — un texto (la descripción, un comentario) con sus marcas de tiempo
 * pulsables: «a partir del 12:05» salta allí. Sin `saltar` (un directo, la página sin
 * reproductor) el texto sale tal cual. Y Capitulos, el índice de la descripción.
 */
import type { JSX } from 'preact';
import type { T } from '../i18n/index.js';
import { duracion } from '../lib/formato.js';
import { trozosDe, type Capitulo } from '../lib/marcas.js';

const MARCA =
  'sytue-focus-ring text-primary-text rounded-sm font-medium tabular-nums hover:underline';

export function ConMarcas({
  t,
  texto,
  saltar,
}: {
  t: T;
  texto: string;
  saltar?: ((segundos: number) => void) | undefined;
}): JSX.Element {
  if (!saltar) return <>{texto}</>;
  return (
    <>
      {trozosDe(texto).map((p, i) =>
        p.segundos === undefined ? (
          p.texto
        ) : (
          <button
            key={i}
            type="button"
            class={MARCA}
            aria-label={t('watch.jumpTo', { time: p.texto })}
            onClick={() => saltar(p.segundos!)}
          >
            {p.texto}
          </button>
        ),
      )}
    </>
  );
}

/** «Capítulos»: cada uno con su marca y su título, y pulsarlo lleva allí. */
export function Capitulos({
  t,
  capitulos,
  saltar,
}: {
  t: T;
  capitulos: readonly Capitulo[];
  saltar: (segundos: number) => void;
}): JSX.Element {
  return (
    <nav aria-label={t('watch.chapters')} class="border-border-subtle mt-3 border-t pt-3">
      <h2 class="text-text text-sm font-semibold">{t('watch.chapters')}</h2>
      <ol class="mt-1.5 flex flex-col gap-0.5">
        {capitulos.map((c) => (
          <li key={c.segundos}>
            <button
              type="button"
              class="sytue-focus-ring hover:bg-surface-sunken flex w-full items-center gap-3 rounded-md px-2 py-1.5 text-left text-sm transition-colors duration-150 motion-reduce:transition-none pointer-coarse:min-h-[max(44px,2.75rem)]"
              onClick={() => saltar(c.segundos)}
            >
              <span class="bg-selected text-primary-text min-w-[3.5rem] shrink-0 rounded-sm px-1.5 py-0.5 text-center font-mono text-xs font-semibold tabular-nums">
                {duracion(c.segundos * 1000)}
              </span>
              <span class="text-text min-w-0 break-words">{c.titulo}</span>
            </button>
          </li>
        ))}
      </ol>
    </nav>
  );
}
