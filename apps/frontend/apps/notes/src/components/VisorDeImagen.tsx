/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Una imagen de la nota a pantalla completa. Se cierra con Escape (el del `<dialog>`), con
 * el aspa, pulsando fuera o con «atrás» en el teléfono; pulsar la imagen la pone a su
 * tamaño real, para leer un plano o una captura, y otra vez la ajusta.
 */
import type { JSX } from 'preact';
import { useEffect, useRef, useState } from 'preact/hooks';
import { createPortal } from 'preact';
import { Icon, IconButton, cx, useMobileBack } from '@sytue/ui';
import type { T } from '../i18n/index.js';

export function VisorDeImagen({
  t,
  src,
  alt,
  onCerrar,
}: {
  t: T;
  src: string;
  alt: string;
  onCerrar: () => void;
}): JSX.Element {
  const ref = useRef<HTMLDialogElement>(null);
  const [real, setReal] = useState(false);
  useMobileBack(true, onCerrar);
  useEffect(() => {
    const d = ref.current;
    if (d && !d.open) d.showModal?.();
  }, []);
  return createPortal(
    <dialog
      ref={ref}
      onClose={onCerrar}
      aria-label={alt || t('note.imageView')}
      data-notes-editor-tools
      class="m-0 h-dvh max-h-none w-screen max-w-none bg-transparent p-0 backdrop:bg-black/80"
    >
      {/* Pulsar el fondo cierra; quien no usa ratón tiene Escape y el aspa. */}
      {/* eslint-disable-next-line jsx-a11y/no-static-element-interactions, jsx-a11y/click-events-have-key-events */}
      <div
        class={cx('h-full w-full overflow-auto p-4', !real && 'grid place-items-center')}
        onClick={(e) => {
          if (e.target === e.currentTarget) onCerrar();
        }}
      >
        <button
          type="button"
          class={cx(
            'sytue-focus-ring block rounded-md',
            real ? 'mx-auto w-max cursor-zoom-out' : 'cursor-zoom-in',
          )}
          aria-pressed={real}
          aria-label={t('note.imageRealSize')}
          onClick={() => setReal((v) => !v)}
        >
          <img
            src={src}
            alt={alt}
            class={cx(
              'block rounded-md',
              real ? 'max-w-none' : 'max-h-[calc(100dvh-2rem)] max-w-full object-contain',
            )}
          />
        </button>
      </div>
      <IconButton
        label={t('common.close')}
        onClick={onCerrar}
        class="bg-surface border-border fixed top-[max(1rem,env(safe-area-inset-top))] right-4 border"
      >
        <Icon name="close" size={18} />
      </IconButton>
    </dialog>,
    document.body,
  );
}
