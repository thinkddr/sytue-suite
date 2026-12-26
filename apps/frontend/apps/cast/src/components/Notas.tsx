/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Notas privadas del vídeo que se está viendo, cada una con el minuto en que se empezó a
 * escribir. Se quedan en este dispositivo (lib/notas.ts) y se exportan a un .txt.
 */
import type { JSX } from 'preact';
import { useEffect, useId, useRef, useState } from 'preact/hooks';
import { Button, EmptyState, Icon, IconButton, Textarea, useConfirm, useToast } from '@sytue/ui';
import { translate, type Locale } from '@sytue/i18n';
import type { T } from '../i18n/index.js';
import { descargar } from '../client/descargar.js';
import { nombreDeDescarga } from '../lib/conversiones.js';
import { duracion } from '../lib/formato.js';
import {
  MAX_NOTA,
  MAX_NOTAS,
  aTexto,
  guardarNotas,
  leerNotas,
  ponerNota,
  type Nota,
} from '../lib/notas.js';

export function Notas({
  t,
  locale,
  persona,
  video,
  titulo,
  segundo,
  saltar,
}: {
  t: T;
  locale: Locale;
  persona: string;
  video: string;
  titulo: string;
  /** Por dónde va el vídeo. */
  segundo: () => number;
  saltar: (s: number) => void;
}): JSX.Element {
  const id = useId();
  const toast = useToast();
  const { confirmar, dialogo } = useConfirm();
  const campo = useRef<HTMLTextAreaElement>(null);
  const [notas, setNotas] = useState<Nota[]>([]);
  const [texto, setTexto] = useState('');
  // El minuto de la nota es el de la primera letra: al acabar de escribir, el vídeo ya va
  // por otro sitio. `editando` es la que se cambia, que conserva el suyo.
  const [en, setEn] = useState<number | null>(null);
  const [editando, setEditando] = useState<string | null>(null);

  useEffect(() => setNotas(leerNotas(persona, video)), [persona, video]);

  /** Las guarda y dice si pudo; si no cabe, lo escrito sigue en el campo. */
  const poner = (nuevas: Nota[]): boolean => {
    if (!guardarNotas(persona, video, nuevas)) {
      toast.notify({ tone: 'danger', title: t('notes.saveError') });
      return false;
    }
    setNotas(nuevas);
    return true;
  };
  const limpiar = (): void => {
    setTexto('');
    setEn(null);
    setEditando(null);
  };
  const alEnviar = (e: Event): void => {
    e.preventDefault();
    if (!texto.trim()) return;
    // Lo último guardado y no lo pintado: otra pestaña ha podido añadir la suya.
    const actuales = leerNotas(persona, video);
    if (!editando && actuales.length >= MAX_NOTAS) {
      toast.notify({ tone: 'warning', title: t('notes.full', { count: MAX_NOTAS }) });
      return;
    }
    const nota: Nota = {
      id: editando ?? crypto.randomUUID(),
      s: Math.floor(en ?? segundo()),
      texto,
    };
    if (poner(ponerNota(actuales, nota))) limpiar();
  };
  const borrar = async (n: Nota): Promise<void> => {
    const si = await confirmar({
      titulo: t('notes.deleteTitle'),
      mensaje: n.texto,
      confirmLabel: t('comments.delete'),
      tone: 'danger',
    });
    if (!si) return;
    if (poner(leerNotas(persona, video).filter((x) => x.id !== n.id)) && editando === n.id) {
      limpiar();
    }
  };

  return (
    <section aria-labelledby={`${id}-titulo`} class="flex flex-col gap-3">
      <div class="flex flex-wrap items-center justify-between gap-2">
        <h2 id={`${id}-titulo`} class="text-text text-base font-semibold">
          {t('notes.title')}
        </h2>
        {notas.length ? (
          <Button
            size="sm"
            variant="ghost"
            leadingIcon={<Icon name="download" size={16} />}
            onClick={() =>
              descargar(
                new Blob([aTexto(titulo, notas)], { type: 'text/plain;charset=utf-8' }),
                nombreDeDescarga(titulo, '.txt'),
              )
            }
          >
            {t('notes.export')}
          </Button>
        ) : null}
      </div>
      <p class="text-text-muted text-xs">{t('notes.hint')}</p>
      <form onSubmit={alEnviar} class="flex flex-col gap-2">
        <label for={`${id}-campo`} class="sr-only">
          {t('notes.placeholder')}
        </label>
        <Textarea
          ref={campo}
          id={`${id}-campo`}
          rows={2}
          value={texto}
          maxLength={MAX_NOTA}
          placeholder={t('notes.placeholder')}
          onInput={(e) => {
            const v = e.currentTarget.value;
            setTexto(v);
            if (!v.trim() && !editando) setEn(null);
            else if (en === null) setEn(segundo());
          }}
          onKeyDown={(e) => {
            if (e.key === 'Enter' && (e.ctrlKey || e.metaKey) && !e.isComposing) alEnviar(e);
          }}
        />
        <div class="flex items-center justify-end gap-2">
          {en === null ? null : (
            <span class="text-text-muted mr-auto text-xs tabular-nums">{duracion(en * 1000)}</span>
          )}
          {editando ? (
            <Button type="button" size="sm" variant="ghost" onClick={limpiar}>
              {translate(locale, 'ui.cancel')}
            </Button>
          ) : null}
          <Button type="submit" size="sm" variant="secondary" disabled={!texto.trim()}>
            {editando ? translate(locale, 'ui.save') : t('notes.add')}
          </Button>
        </div>
      </form>
      {notas.length === 0 ? (
        <EmptyState compact title={t('notes.empty')} />
      ) : (
        <ol class="flex flex-col">
          {notas.map((n) => {
            const minuto = duracion(n.s * 1000);
            return (
              <li
                key={n.id}
                class="border-border-subtle flex items-start gap-3 border-t py-2 first:border-t-0"
              >
                <button
                  type="button"
                  class="sytue-focus-ring text-primary-text rounded-sm py-1 text-sm font-semibold tabular-nums hover:underline pointer-coarse:min-h-[max(44px,2.75rem)] pointer-coarse:min-w-[max(44px,2.75rem)]"
                  aria-label={t('watch.jumpTo', { time: minuto })}
                  onClick={() => saltar(n.s)}
                >
                  {minuto}
                </button>
                <p class="text-text min-w-0 flex-1 py-1 text-sm break-words whitespace-pre-wrap">
                  {n.texto}
                </p>
                <IconButton
                  label={t('notes.edit', { time: minuto })}
                  size="sm"
                  onClick={() => {
                    setEditando(n.id);
                    setTexto(n.texto);
                    setEn(n.s);
                    campo.current?.focus();
                  }}
                >
                  <Icon name="pen" size={16} />
                </IconButton>
                <IconButton
                  label={t('notes.delete', { time: minuto })}
                  size="sm"
                  onClick={() => void borrar(n)}
                >
                  <Icon name="trash" size={16} />
                </IconButton>
              </li>
            );
          })}
        </ol>
      )}
      {dialogo}
    </section>
  );
}
