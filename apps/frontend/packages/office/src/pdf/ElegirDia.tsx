/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El calendario de un campo de fecha: el del navegador, que ya sabe de idiomas, de teclado y
 * de pantallas táctiles, abierto desde un botón junto al campo.
 */
import { abrirSelectorDeDia, cx, Icon } from '@sytue/ui';
import type { VNode } from 'preact';
import { useRef } from 'preact/hooks';
import type { docsT } from '../i18n';
import type { Campo } from './api';
import { conDia, eligeDia, fechaEscrita } from './fechaDeCampo';

const TECLAS_MOVER = new Set([
  'ArrowUp',
  'ArrowDown',
  'ArrowLeft',
  'ArrowRight',
  'PageUp',
  'PageDown',
  'Home',
  'End',
]);

/** Lo que hace falta para elegir el día de ese campo; nada, si en él no se elige. */
export function useElegirDia(
  c: Campo,
  valor: string,
  onValor: (v: string) => void,
  t: ReturnType<typeof docsT>,
): {
  /** El que abre el calendario: hay que ponerlo donde tenga que salir. */
  entrada: VNode | null;
  boton: (clase: string, apagado?: boolean) => VNode | null;
  /** Alt y flecha abajo, o Escape con el calendario abierto. Dice si era para él. */
  tecla: (e: KeyboardEvent) => boolean;
} {
  const entrada = useRef<HTMLInputElement>(null);
  const antes = useRef({ dia: '', valor: '' });
  const abierto = useRef(false);
  const movido = useRef(false);
  const previo = useRef<HTMLElement | null>(null);
  if (!eligeDia(c)) return { entrada: null, boton: () => null, tecla: () => false };

  const patron = c.formato?.patron ?? '';
  const rotulo = `${c.etiqueta || c.nombre}: ${t('pdf.fields.pickDate')}`;
  const cerrarPicker = () => {
    abierto.current = false;
    movido.current = false;
    const el = entrada.current;
    if (el) {
      el.blur();
      // En Chromium el desplegable nativo de `showPicker()` sigue abierto tras volver al día
      // inicial con el primer Escape: apagar el control un instante lo cierra a la primera.
      if (!el.disabled) {
        el.disabled = true;
        el.disabled = false;
      }
    }
    if (previo.current && previo.current !== el && previo.current.isConnected) {
      previo.current.focus();
    }
  };
  const cancelar = () => {
    const el = entrada.current;
    if (el) el.value = antes.current.dia;
    onValor(antes.current.valor);
    cerrarPicker();
  };
  const abrir = () => {
    // En la que hay escrita, si se entiende.
    const dia = fechaEscrita(patron, valor)?.toISOString().slice(0, 10) ?? '';
    antes.current = { dia, valor };
    abierto.current = true;
    movido.current = false;
    previo.current = document.activeElement instanceof HTMLElement ? document.activeElement : null;
    if (entrada.current) entrada.current.value = dia;
    abrirSelectorDeDia(entrada.current);
  };
  return {
    entrada: (
      <input
        ref={entrada}
        type="date"
        tabIndex={-1}
        aria-label={rotulo}
        data-dia-de={c.nombre}
        // Solo se ve donde no se puede abrir su calendario y hay que escribir en él.
        class="pointer-events-none absolute inset-0 opacity-0 focus:pointer-events-auto focus:z-10 focus:w-max focus:opacity-100"
        onKeyDown={(e) => {
          if (e.key === 'Escape') {
            e.preventDefault();
            e.stopPropagation();
            cancelar();
          } else if (TECLAS_MOVER.has(e.key)) {
            movido.current = true;
          }
        }}
        onBlur={() => {
          abierto.current = false;
          movido.current = false;
        }}
        onChange={(e) => {
          const dia = e.currentTarget.value;
          // Un navegador puede avisar a cada paso: vuelto con Escape al día de partida, lo que
          // había y cerramos el calendario en vez de esperar un segundo Escape.
          if (dia === antes.current.dia) {
            onValor(antes.current.valor);
            if (abierto.current && movido.current) cerrarPicker();
          } else {
            movido.current = true;
            onValor(dia && conDia(patron, antes.current.valor, dia));
          }
        }}
      />
    ),
    boton: (clase, apagado = false) => (
      <button
        type="button"
        disabled={apagado}
        title={t('pdf.fields.pickDate')}
        aria-label={rotulo}
        // El foco sigue en el campo, y con él lo que solo sale mientras se escribe.
        onMouseDown={(e) => e.preventDefault()}
        onClick={abrir}
        class={cx(
          'sytue-focus-ring text-text border-border bg-surface grid shrink-0 place-items-center rounded-md border hover:bg-[var(--sytue-bg-subtle)] disabled:opacity-50',
          clase,
        )}
      >
        <Icon name="calendar" size={14} />
      </button>
    ),
    tecla: (e) => {
      if (abierto.current && e.key === 'Escape') {
        e.preventDefault();
        e.stopPropagation();
        cancelar();
        return true;
      }
      if (!e.altKey || e.key !== 'ArrowDown') return false;
      e.preventDefault();
      abrir();
      return true;
    },
  };
}
