/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las imágenes de la nota a pantalla completa. Se cierra con Escape (el del `<dialog>`), con
 * el aspa, pulsando fuera o con «atrás» en el teléfono; pulsar la imagen la pone a su
 * tamaño real, para leer un plano o una captura, y otra vez la ajusta.
 *
 * Con varias se pasa de una a otra con los botones, ← y →, o deslizando el dedo, sin dar la
 * vuelta. A tamaño real las flechas y el dedo desplazan la imagen, que es para lo que está.
 */
import type { JSX } from 'preact';
import { useEffect, useRef, useState } from 'preact/hooks';
import { createPortal } from 'preact';
import { Icon, IconButton, cx, useMobileBack } from '@sytue/ui';
import type { T } from '../i18n/index.js';
import { Glyph } from './glyphs.js';

export interface ImagenDelVisor {
  src: string;
  alt: string;
  /** Solo un adjunto se descarga: la imagen de otro sitio la tiene ese sitio. */
  descarga?: { href: string; nombre: string } | null;
}

/** Lo que hay que arrastrar el dedo para pasar de imagen. */
const DESLIZAR = 48;

const placa = 'bg-surface border-border border aria-disabled:opacity-40';

export function VisorDeImagen({
  t,
  imagenes,
  inicial = 0,
  onCerrar,
}: {
  t: T;
  imagenes: readonly ImagenDelVisor[];
  inicial?: number;
  onCerrar: () => void;
}): JSX.Element | null {
  const ref = useRef<HTMLDialogElement>(null);
  const [cual, setCual] = useState(inicial);
  const [real, setReal] = useState(false);
  const desde = useRef<{ x: number; y: number } | null>(null);
  useMobileBack(true, onCerrar);
  useEffect(() => {
    const d = ref.current;
    if (d && !d.open) d.showModal?.();
  }, []);
  const i = Math.min(cual, imagenes.length - 1);
  const imagen = imagenes[i];
  if (!imagen) return null;
  const varias = imagenes.length > 1;
  const ir = (n: number) => {
    if (n < 0 || n >= imagenes.length) return;
    setCual(n);
    setReal(false);
  };
  // Por `close()`, que es quien devuelve el foco a lo que abrió el visor.
  const cerrar = () => {
    if (ref.current?.open && ref.current.close) ref.current.close();
    else onCerrar();
  };
  return createPortal(
    <dialog
      ref={ref}
      // Escrito aunque el elemento ya lo sea: es como la suite sabe que el teclado es de esta
      // capa, y sin ello el Escape cerraba también el diálogo de debajo.
      // eslint-disable-next-line jsx-a11y/no-redundant-roles
      role="dialog"
      onClose={onCerrar}
      aria-label={imagen.alt || t('note.imageView')}
      data-notes-editor-tools
      class="m-0 h-dvh max-h-none w-screen max-w-none bg-transparent p-0 backdrop:bg-black/80"
      onKeyDown={(e) => {
        if (real || e.altKey || e.ctrlKey || e.metaKey || e.shiftKey) return;
        const paso = e.key === 'ArrowLeft' ? -1 : e.key === 'ArrowRight' ? 1 : 0;
        if (!paso) return;
        e.preventDefault();
        ir(i + paso);
      }}
    >
      {/* Pulsar el fondo cierra; quien no usa ratón tiene Escape y el aspa. */}
      {/* eslint-disable-next-line jsx-a11y/no-static-element-interactions, jsx-a11y/click-events-have-key-events */}
      <div
        class={cx(
          'h-full w-full overflow-auto p-4',
          !real && 'grid place-items-center',
          // Que el navegador no se quede con el gesto de lado, salvo a tamaño real.
          varias && !real && 'touch-pan-y',
        )}
        onClick={(e) => {
          if (e.target === e.currentTarget) cerrar();
        }}
        onPointerDown={(e) => {
          desde.current =
            varias && !real && e.pointerType !== 'mouse' ? { x: e.clientX, y: e.clientY } : null;
        }}
        onPointerCancel={() => (desde.current = null)}
        onPointerUp={(e) => {
          const d = desde.current;
          desde.current = null;
          if (!d) return;
          const dx = e.clientX - d.x;
          if (Math.abs(dx) >= DESLIZAR && Math.abs(dx) > Math.abs(e.clientY - d.y))
            ir(i + (dx < 0 ? 1 : -1));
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
            src={imagen.src}
            alt={imagen.alt}
            draggable={false}
            class={cx(
              'block rounded-md',
              real
                ? 'max-w-none'
                : cx(
                    'max-w-full object-contain',
                    varias || imagen.descarga
                      ? 'max-h-[calc(100dvh-9rem)]'
                      : 'max-h-[calc(100dvh-2rem)]',
                  ),
            )}
          />
        </button>
      </div>
      <IconButton
        label={t('common.close')}
        onClick={cerrar}
        class={cx(placa, 'fixed top-[max(1rem,env(safe-area-inset-top))] right-4')}
      >
        <Icon name="close" size={18} />
      </IconButton>
      {varias || imagen.descarga ? (
        <div class="fixed bottom-[max(1rem,env(safe-area-inset-bottom))] left-1/2 flex -translate-x-1/2 items-center gap-2">
          {varias ? (
            // `aria-disabled` y no `disabled`: en la última, el botón se llevaría el foco y
            // las flechas del teclado dejarían de llegar.
            <IconButton
              label={t('note.imagePrevious')}
              aria-disabled={i === 0}
              onClick={() => ir(i - 1)}
              class={placa}
            >
              <Icon name="chevronLeft" size={18} />
            </IconButton>
          ) : null}
          <span
            role="status"
            class={cx(
              varias &&
                'bg-surface text-text border-border rounded-md border px-2.5 py-1 text-sm tabular-nums',
            )}
          >
            {varias ? t('find.count', { current: i + 1, total: imagenes.length }) : null}
          </span>
          {varias ? (
            <IconButton
              label={t('note.imageNext')}
              aria-disabled={i === imagenes.length - 1}
              onClick={() => ir(i + 1)}
              class={placa}
            >
              <Icon name="chevronRight" size={18} />
            </IconButton>
          ) : null}
          {imagen.descarga ? (
            <IconButton
              label={t('note.downloadAttachment')}
              href={imagen.descarga.href}
              download={imagen.descarga.nombre}
              class={placa}
            >
              <Glyph name="download" size={18} />
            </IconButton>
          ) : null}
        </div>
      ) : null}
    </dialog>,
    document.body,
  );
}
