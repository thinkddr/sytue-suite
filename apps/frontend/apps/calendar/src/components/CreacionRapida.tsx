/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * CREACIÓN RÁPIDA: al pulsar o pintar un hueco, un panel pegado a él con lo mínimo —el
 * título— y «Más opciones» para el formulario entero, que se abre con lo ya escrito.
 *
 * No es modal: con algo escrito, pulsar fuera no lo tira, y pulsar otro hueco se lleva el
 * panel (y el título) a él. Vacío, sí se cierra. En el teléfono no se usa: ahí el hueco
 * abre el formulario, que ocupa la pantalla entera con el teclado puesto.
 */
import type { JSX } from 'preact';
import { useEffect, useRef, useState } from 'preact/hooks';
import { Button, Input, useUltimo } from '@sytue/ui';
import type { Locale } from '@sytue/i18n';
import { formatWhen } from '../lib/search.js';
import type { T } from '../i18n/index.js';
import { useAnclado } from './useAnclado.js';

/** El hueco pulsado: su rango y dónde está en pantalla. */
export interface Hueco {
  start: Date;
  end: Date;
  anchor: DOMRect;
}

export function CreacionRapida({
  t,
  locale,
  hueco,
  calendario,
  onGuardar,
  onMas,
  onClose,
}: {
  t: T;
  locale: Locale;
  hueco: Hueco;
  /** En qué calendario se guarda; solo se dice si hay más de uno. */
  calendario?: string | undefined;
  /** Rechaza si no se pudo guardar: el panel sigue abierto con lo escrito. */
  onGuardar: (titulo: string) => Promise<void>;
  onMas: (titulo: string) => void;
  onClose: () => void;
}): JSX.Element {
  const panelRef = useRef<HTMLDivElement>(null);
  const pos = useAnclado(panelRef, hueco.anchor);
  const [titulo, setTitulo] = useState('');
  const [guardando, setGuardando] = useState(false);
  const tituloRef = useUltimo(titulo);
  const cerrarRef = useUltimo(onClose);

  // `pointerdown`, no `mousedown`: ver EventPopover (el toque que lo abre acaba después).
  useEffect(() => {
    const antes = document.activeElement as HTMLElement | null;
    const fuera = (e: PointerEvent): void => {
      if (panelRef.current?.contains(e.target as Node)) return;
      if (!tituloRef.current.trim()) cerrarRef.current();
    };
    // Escape cierra esto y nada más: no llega a los atajos del calendario.
    const escape = (e: KeyboardEvent): void => {
      if (e.key !== 'Escape') return;
      e.stopPropagation();
      cerrarRef.current();
    };
    const panel = panelRef.current;
    panel?.addEventListener('keydown', escape);
    document.addEventListener('pointerdown', fuera, true);
    return () => {
      panel?.removeEventListener('keydown', escape);
      document.removeEventListener('pointerdown', fuera, true);
      antes?.focus?.({ preventScroll: true });
    };
  }, [tituloRef, cerrarRef]);

  // Al abrir y al pasar a otro hueco, se escribe directamente.
  const colocado = pos !== null;
  useEffect(() => {
    if (colocado) panelRef.current?.querySelector('input')?.focus({ preventScroll: true });
  }, [colocado, hueco]);

  async function guardar(): Promise<void> {
    if (guardando || !titulo.trim()) return;
    setGuardando(true);
    try {
      await onGuardar(titulo.trim());
    } catch {
      setGuardando(false);
    }
  }

  return (
    <div
      ref={panelRef}
      role="dialog"
      aria-label={t('event.newTitle')}
      class="sytue-popover-surface border-border fixed w-80 max-w-[calc(100vw-16px)] rounded-xl border p-3 shadow-[var(--shadow-lg)]"
      style={{
        top: `${pos?.top ?? hueco.anchor.bottom}px`,
        left: `${pos?.left ?? hueco.anchor.left}px`,
        zIndex: 'var(--z-popover)',
        // Hasta medirlo no se enseña: saltaría.
        visibility: pos ? 'visible' : 'hidden',
      }}
    >
      <form
        class="flex flex-col gap-2"
        onSubmit={(e) => {
          e.preventDefault();
          void guardar();
        }}
      >
        <Input
          value={titulo}
          maxLength={500}
          placeholder={t('event.titlePlaceholder')}
          aria-label={t('event.title')}
          onInput={(e) => setTitulo(e.currentTarget.value)}
        />
        <p class="text-text-muted text-xs tabular-nums">
          {formatWhen(t, locale, hueco.start, hueco.end, false)}
          {calendario ? <span class="block truncate">{calendario}</span> : null}
        </p>
        <div class="flex flex-wrap items-center justify-end gap-2">
          <Button variant="ghost" size="sm" disabled={guardando} onClick={() => onMas(titulo)}>
            {t('quick.more')}
          </Button>
          <Button
            type="submit"
            variant="primary"
            size="sm"
            loading={guardando}
            disabled={!titulo.trim()}
          >
            {t('common.save')}
          </Button>
        </div>
      </form>
    </div>
  );
}
