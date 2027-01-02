/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El popover de la cinta y la selección que se guarda al abrirlo. Nacieron en Insertar.tsx;
 * viven aparte desde que Inicio, Referencias y Disposición abren los suyos con las mismas
 * reglas (Escape, clic fuera, apagado en solo lectura).
 */
import type { ComponentChildren, JSX } from 'preact';
import { useEffect, useLayoutEffect, useRef, useState } from 'preact/hooks';
import { useMobileBack } from '@sytue/ui';
import { executeEditingCommand } from '@sytue/ui/browser/editing';
import { getEditorRoot } from '../canvas/exec';
import type { IdComando } from '../comandos';
import { EditorIcon, type EditorIconName } from '../icons';
import { colocarPopovers } from './popovers';
import { POPOVER_SHELL, useBloqueado } from './primitives';

const FOCUS_RING = 'sytue-focus-ring';

/** El disparador de 28×28 de la cinta. */
export const TRIGGER_CLASS =
  'inline-flex h-7 w-7 items-center justify-center rounded-sm text-text-muted ' +
  'hover:bg-bg-subtle hover:text-text ' +
  'disabled:pointer-events-none disabled:opacity-40 ' +
  FOCUS_RING;

/* ---------- Selección capturada e inserción local ---------- */

export interface CapturedSelection {
  /** Range clonado dentro del lienzo; null si no había selección en él. */
  range: Range | null;
  /** Texto plano de esa selección ('' si estaba colapsada). */
  text: string;
}

/** Fotografía la selección actual del lienzo (antes de que un popover con
 *  inputs se lleve el foco y, con él, la selección viva). */
export function captureSelection(): CapturedSelection {
  const root = getEditorRoot();
  const sel = document.getSelection();
  if (!root || !sel || sel.rangeCount === 0) return { range: null, text: '' };
  const range = sel.getRangeAt(0);
  if (!root.contains(range.commonAncestorContainer)) return { range: null, text: '' };
  return { range: range.cloneRange(), text: sel.toString() };
}

/**
 * Restaura la selección capturada y ejecuta insertHTML/insertText en el lienzo.
 * Los caminos execCommand emiten `input` nativo → el autosave se programa solo.
 * ponytail: si nunca hubo selección en el lienzo, focus() deja el caret donde
 * decida el navegador (normalmente la última posición); suficiente en v1.
 */
export function insertCaptured(
  captured: CapturedSelection,
  command: 'insertHTML' | 'insertText',
  payload: string,
): void {
  const root = getEditorRoot();
  if (!root) return;
  root.focus({ preventScroll: true });
  if (captured.range && root.contains(captured.range.commonAncestorContainer)) {
    const sel = document.getSelection();
    if (sel) {
      sel.removeAllRanges();
      sel.addRange(captured.range);
    }
  }
  try {
    executeEditingCommand(command, payload);
  } catch {
    /* navegador sin soporte: no-op */
  }
}

/* ---------- Popover genérico del ribbon ---------- */

interface RibbonPopoverProps {
  icon: EditorIconName;
  label: string; // aria-label + title del disparador y aria-label del panel
  /** Comando del registro que despacha el panel: lo apaga en solo lectura. */
  commandId?: IdComando;
  /** Cuerpo del popover; se monta al abrir (el estado interno nace fresco). */
  /** Clase del panel; por defecto, el ancho de su contenido. */
  clase?: string;
  render: (p: { captured: CapturedSelection; close: () => void }) => ComponentChildren;
}

/** Disparador 28×28 + panel flotante. Captura la selección del lienzo AL ABRIR
 *  y la pasa al cuerpo. Cierre con Escape y clic fuera (patrón §5). */
export function RibbonPopover(props: RibbonPopoverProps): JSX.Element {
  const [open, setOpen] = useState(false);
  useMobileBack(open, () => setOpen(false));
  const [captured, setCaptured] = useState<CapturedSelection>({ range: null, text: '' });
  const rootRef = useRef<HTMLDivElement>(null);
  const bloqueado = useBloqueado(props.commandId);

  // La banda coloca los suyos; el botón también vive fuera de ella, a veces abajo del todo.
  useLayoutEffect(() => {
    if (open && rootRef.current) colocarPopovers(rootRef.current);
  }, [open]);

  useEffect(() => {
    if (!open) return;
    const onDown = (e: MouseEvent): void => {
      if (!rootRef.current?.contains(e.target as Node)) setOpen(false);
    };
    const onKey = (e: KeyboardEvent): void => {
      if (e.key === 'Escape') setOpen(false);
    };
    document.addEventListener('mousedown', onDown);
    document.addEventListener('keydown', onKey);
    return () => {
      document.removeEventListener('mousedown', onDown);
      document.removeEventListener('keydown', onKey);
    };
  }, [open]);

  return (
    <div ref={rootRef} class="relative">
      <button
        type="button"
        class={TRIGGER_CLASS}
        aria-label={props.label}
        title={props.label}
        aria-haspopup="true"
        aria-expanded={open}
        disabled={bloqueado}
        onMouseDown={(e) => e.preventDefault()}
        onClick={() => {
          if (!open) setCaptured(captureSelection());
          setOpen((v) => !v);
        }}
      >
        <EditorIcon name={props.icon} />
      </button>
      {open && (
        <div
          role="group"
          aria-label={props.label}
          class={`${POPOVER_SHELL} left-0 p-2 ${props.clase ?? ''}`}
        >
          {props.render({ captured, close: () => setOpen(false) })}
        </div>
      )}
    </div>
  );
}
