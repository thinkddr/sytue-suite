/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * «Archivos del cuaderno»: los adjuntos de todas sus notas juntos, de la nota más reciente a
 * la más antigua. Sale de las notas que ya están cargadas —en un cuaderno cifrado, de lo
 * descifrado en memoria—: no pide nada ni guarda nada.
 */
import type { JSX } from 'preact';
import { useMemo, useState } from 'preact/hooks';
import { EmptyState, IconButton, Icon, Modal, SegmentedControl, formatBytes } from '@sytue/ui';
import type { Locale } from '@sytue/i18n';
import type { Note } from '@sytue/api-clients';
import type { T } from '../i18n/index.js';
import { resumenNota } from '../client/diario.js';
import { Glyph } from './glyphs.js';
import type { NoteAttachment } from './NoteCard.js';
import { adjuntosDe, descargaDe, esImagenEnLinea } from './adjuntos-texto.js';
import { VisorDeImagen } from './VisorDeImagen.js';

type Cuales = 'todos' | 'imagenes' | 'otros';

export function ArchivosDelCuaderno({
  t,
  locale,
  notas,
  onAbrir,
  onClose,
}: {
  t: T;
  locale: Locale;
  /** Las del cuaderno abierto, ya legibles. */
  notas: readonly Note[];
  /** Cierra y va a la nota. */
  onAbrir: (id: string) => void;
  onClose: () => void;
}): JSX.Element {
  const [cuales, setCuales] = useState<Cuales>('todos');
  const [ampliada, setAmpliada] = useState<string | null>(null);
  const todos = useMemo(
    () =>
      [...notas]
        .sort((a, b) => (b.updated_at ?? '').localeCompare(a.updated_at ?? ''))
        .flatMap((nota) =>
          adjuntosDe(nota).map((a) => ({
            a,
            nota,
            clave: `${nota.id}:${a.id}`,
            imagen: esImagenEnLinea(a),
            descarga: descargaDe(a),
          })),
        ),
    [notas],
  );
  const vistos = todos.filter((x) => cuales === 'todos' || x.imagen === (cuales === 'imagenes'));
  const imagenes = vistos.filter((x) => x.imagen && x.descarga);
  return (
    <Modal open size="lg" title={t('notebook.files')} onClose={onClose}>
      {todos.length === 0 ? (
        <EmptyState
          compact
          title={t('files.empty')}
          description={t('files.emptyHint')}
          illustration={<Glyph name="file" size={32} />}
        />
      ) : (
        <div class="grid gap-3">
          <SegmentedControl<Cuales>
            aria-label={t('notebook.files')}
            valor={cuales}
            onChange={setCuales}
            opciones={[
              { valor: 'todos', rotulo: t('files.all') },
              { valor: 'imagenes', rotulo: t('files.images') },
              { valor: 'otros', rotulo: t('files.other') },
            ]}
          />
          {vistos.length === 0 ? <EmptyState compact title={t('find.none')} /> : null}
          <ul class="grid grid-cols-2 gap-3 sm:grid-cols-3">
            {vistos.map((x) => (
              <li
                key={x.clave}
                class="border-border flex min-w-0 flex-col overflow-hidden rounded-lg border"
              >
                <Miniatura
                  t={t}
                  a={x.a}
                  src={x.imagen ? (x.descarga?.href ?? null) : null}
                  onAmpliar={() => setAmpliada(x.clave)}
                />
                <div class="grid min-w-0 gap-0.5 px-2.5 pt-2">
                  <span class="text-text truncate text-sm font-medium" title={x.a.name}>
                    {x.a.name}
                  </span>
                  <span class="text-text-muted truncate text-xs">
                    {formatBytes(locale, x.a.size)} · {rotuloDe(t, x.nota)}
                  </span>
                </div>
                <div class="mt-auto flex items-center justify-end gap-0.5 p-1">
                  <IconButton
                    label={`${t('note.open')}: ${rotuloDe(t, x.nota)}`}
                    onClick={() => onAbrir(x.nota.id)}
                  >
                    <Icon name="arrowUpRight" size={16} />
                  </IconButton>
                  {x.descarga ? (
                    <IconButton
                      label={`${t('note.downloadAttachment')}: ${x.a.name}`}
                      href={x.descarga.href}
                      download={x.descarga.nombre}
                    >
                      <Glyph name="download" size={16} />
                    </IconButton>
                  ) : null}
                </div>
              </li>
            ))}
          </ul>
        </div>
      )}
      {ampliada !== null ? (
        <VisorDeImagen
          t={t}
          imagenes={imagenes.map((x) => ({
            src: x.descarga!.href,
            alt: x.a.name,
            descarga: x.descarga,
          }))}
          inicial={Math.max(
            0,
            imagenes.findIndex((x) => x.clave === ampliada),
          )}
          onCerrar={() => setAmpliada(null)}
        />
      ) : null}
    </Modal>
  );
}

const rotuloDe = (t: T, n: Note): string => resumenNota(n, 60) || t('note.untitled');

/** La imagen, que se amplía al pulsarla, o el icono de lo que no se puede ver. */
function Miniatura({
  t,
  a,
  src,
  onAmpliar,
}: {
  t: T;
  a: NoteAttachment;
  src: string | null;
  onAmpliar: () => void;
}): JSX.Element {
  if (!src)
    return (
      <span class="bg-bg-subtle text-text-subtle grid h-28 place-items-center">
        <Glyph name="file" size={28} />
      </span>
    );
  return (
    <button
      type="button"
      class="sytue-focus-ring-inner bg-bg-subtle block h-28 w-full cursor-zoom-in"
      aria-label={`${t('note.openImage')}: ${a.name}`}
      onClick={onAmpliar}
    >
      <img src={src} alt="" loading="lazy" class="h-full w-full object-cover" />
    </button>
  );
}
