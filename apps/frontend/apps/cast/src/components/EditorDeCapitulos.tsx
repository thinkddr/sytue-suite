/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los capítulos, uno por uno, en vez de a mano en la descripción. Siguen viviendo en
 * ella —no hay otro sitio donde guardarlos—, así que cada gesto cambia solo su línea
 * (lib/marcas.ts) y se guarda con el botón de siempre, junto a lo demás.
 */
import type { JSX } from 'preact';
import { useId, useState } from 'preact/hooks';
import { Button, FieldGroup, Icon, IconButton, Input } from '@sytue/ui';
import type { T } from '../i18n/index.js';
import { duracion } from '../lib/formato.js';
import { capitulosDe, lineasDeCapitulo, ponerCapitulo, quitarCapitulo } from '../lib/marcas.js';

export function EditorDeCapitulos({
  t,
  descripcion,
  max,
  cambiar,
  segundo,
  saltar,
}: {
  t: T;
  descripcion: string;
  /** Lo más que admite la descripción. */
  max: number;
  cambiar: (descripcion: string) => void;
  /** Por dónde va el vídeo de la página; null si no hay ninguno. */
  segundo: (() => number) | null;
  saltar: (s: number) => void;
}): JSX.Element {
  const id = useId();
  const [titulo, setTitulo] = useState('');
  const [largo, setLargo] = useState(false);
  const capitulos = lineasDeCapitulo(descripcion);

  const poner = (nueva: string): boolean => {
    setLargo(nueva.length > max);
    if (nueva.length > max) return false;
    cambiar(nueva);
    return true;
  };
  const anadir = (): void => {
    if (!segundo || !titulo.trim()) return;
    if (poner(ponerCapitulo(descripcion, segundo(), titulo, t('chapters.start')))) setTitulo('');
  };

  return (
    <section aria-labelledby={`${id}-t`} class="flex flex-col gap-3">
      <div>
        <h3 id={`${id}-t`} class="text-text text-sm font-semibold">
          {t('watch.chapters')}
        </h3>
        <p class="text-text-muted text-xs">{t('chapters.hint')}</p>
      </div>
      {capitulos.length ? (
        <ol class="flex flex-col gap-2">
          {capitulos.map((c, i) => {
            const minuto = duracion(c.segundos * 1000);
            return (
              <li key={i} class="flex items-center gap-2">
                <button
                  type="button"
                  disabled={!segundo}
                  class="sytue-focus-ring text-primary-text min-w-12 rounded-sm text-left text-sm font-semibold tabular-nums hover:underline pointer-coarse:min-h-[max(44px,2.75rem)]"
                  aria-label={t('watch.jumpTo', { time: minuto })}
                  onClick={() => saltar(c.segundos)}
                >
                  {minuto}
                </button>
                <Input
                  // Sin controlar y al salir del campo: a media palabra, el título vacío
                  // dejaría de ser un capítulo y la fila desaparecería bajo el cursor.
                  key={c.titulo}
                  defaultValue={c.titulo}
                  maxLength={200}
                  aria-label={t('chapters.titleField', { time: minuto })}
                  class="min-w-0 flex-1"
                  onChange={(e) => {
                    const campo = e.currentTarget;
                    if (
                      !campo.value.trim() ||
                      !poner(ponerCapitulo(descripcion, c.segundos, campo.value, ''))
                    ) {
                      campo.value = c.titulo;
                    }
                  }}
                  onKeyDown={(e) => {
                    // Enter guardaría el formulario con el título de antes.
                    if (e.key !== 'Enter') return;
                    e.preventDefault();
                    e.currentTarget.blur();
                  }}
                />
                <IconButton
                  label={t('chapters.remove', { title: c.titulo })}
                  onClick={() => poner(quitarCapitulo(descripcion, c.segundos))}
                >
                  <Icon name="trash" size={16} />
                </IconButton>
              </li>
            );
          })}
        </ol>
      ) : null}
      {capitulos.length && !capitulosDe(descripcion).length ? (
        <p class="text-warning-text text-xs" role="status">
          {t('chapters.invalid')}
        </p>
      ) : null}
      {segundo ? (
        <div class="flex flex-wrap items-end gap-2">
          <FieldGroup label={t('chapters.new')} htmlFor={`${id}-n`} class="min-w-0 flex-1 basis-48">
            <Input
              id={`${id}-n`}
              value={titulo}
              maxLength={200}
              onInput={(e) => setTitulo(e.currentTarget.value)}
              onKeyDown={(e) => {
                if (e.key !== 'Enter') return;
                e.preventDefault();
                anadir();
              }}
            />
          </FieldGroup>
          <Button
            type="button"
            variant="secondary"
            disabled={!titulo.trim()}
            leadingIcon={<Icon name="plus" size={16} />}
            onClick={anadir}
          >
            {t('chapters.addHere')}
          </Button>
        </div>
      ) : null}
      {largo ? (
        <p class="text-danger-text text-xs" role="alert">
          {t('chapters.tooLong')}
        </p>
      ) : null}
    </section>
  );
}
