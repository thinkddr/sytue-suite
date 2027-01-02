/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que se ve de más mientras se edita una vista de frente: con qué se acaba, y cómo se mira a otro
 * lado en una foto de 360°.
 */
import type { JSX } from 'preact';
import { Button, useConfirm, usePointerDrag } from '@sytue/ui';
import type { Punto } from '../editor/pincelada.js';
import type { Paso } from '../editor/receta.js';
import type { T } from '../i18n/index.js';
import { andadoEn, cajaEnMesa, type CajaDeFoto } from '../lib/puntero.js';
import type { MesaViva } from './useMesa.js';

type Vista = NonNullable<MesaViva['deFrente']>;

export function BarraDeFrente({ t, vista }: { t: T; vista: Vista }): JSX.Element {
  const { confirmar, dialogo } = useConfirm();
  const cancelar = async () => {
    const si =
      !vista.sucia ||
      (await confirmar({
        mensaje: t('editor.leaveConfirm'),
        confirmLabel: t('editor.leave'),
        tone: 'danger',
      }));
    if (si) vista.salir();
  };
  return (
    <div class="bg-surface border-border-subtle absolute inset-x-3 top-3 z-10 mx-auto flex w-fit max-w-full items-center gap-2 rounded-md border py-1 pr-1 pl-3 text-sm shadow-[var(--shadow-xs)]">
      <span class="truncate">{t('editor.editingFlat')}</span>
      <Button variant="ghost" size="sm" onClick={() => void cancelar()}>
        {t('common.cancel')}
      </Button>
      <Button variant="primary" size="sm" onClick={vista.terminar}>
        {t('editor.flatDone')}
      </Button>
      {dialogo}
    </div>
  );
}

const FLECHAS: Record<string, Punto> = {
  ArrowLeft: [1, 0],
  ArrowRight: [-1, 0],
  ArrowUp: [0, 1],
  ArrowDown: [0, -1],
};

/** Arrastrar la foto, o las flechas, para mirar a otro lado. */
export function MirarAOtroLado({ t, vista }: { t: T; vista: Vista }): JSX.Element | null {
  const { mirar, paso } = vista;
  const arrastre = usePointerDrag<{ de: Paso; caja: CajaDeFoto }>({
    onMove: ({ data: { de, caja }, dxRaw, dyRaw }) => {
      const [dx, dy] = andadoEn(caja, dxRaw, dyRaw);
      mirar?.(de, { dx, dy });
    },
  });
  if (!mirar) return null;
  return (
    // oxlint-disable-next-line jsx-a11y/no-noninteractive-element-interactions -- es un mando propio: se mira a otro lado con las flechas, y su nombre lo dice
    <div
      role="group"
      // oxlint-disable-next-line jsx-a11y/no-noninteractive-tabindex -- sin foco no habría forma de moverlo con el teclado
      tabIndex={0}
      aria-label={t('editor.lookAround')}
      class="sytue-focus-ring absolute inset-0 cursor-grab touch-none active:cursor-grabbing"
      onPointerDown={(e) => {
        if (e.pointerType === 'mouse' && e.button !== 0) return;
        e.stopPropagation();
        arrastre.iniciarArrastre(e, { de: paso, caja: cajaEnMesa(e.currentTarget) });
      }}
      onPointerMove={arrastre.onPointerMove}
      onPointerUp={arrastre.onPointerUp}
      onPointerCancel={arrastre.onPointerCancel}
      onLostPointerCapture={arrastre.onLostPointerCapture}
      onKeyDown={(e) => {
        const d = FLECHAS[e.key];
        if (!d) return;
        e.preventDefault();
        e.stopPropagation();
        const cuanto = e.shiftKey ? 0.25 : 0.05;
        mirar(paso, { dx: d[0] * cuanto, dy: d[1] * cuanto });
      }}
    />
  );
}
