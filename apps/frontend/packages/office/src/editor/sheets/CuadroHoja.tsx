/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El armazón de los cuadros de la hoja (DialogosHoja.tsx, EncabezadoHoja.tsx).
 */
import type { ComponentChildren, JSX } from 'preact';
import { useId } from 'preact/hooks';
import { Button, Modal } from '@sytue/ui';
import { useT } from '../context';

/** El armazón: título, formulario y sus dos salidas. */
export function Cuadro(p: {
  titulo: string;
  /** El ancho; sin él, el de un formulario de una columna. */
  size?: 'sm' | 'md';
  aceptar?: string;
  apagado?: boolean;
  onClose: () => void;
  /** Sin él es solo de mirar: el pie lleva Cerrar. */
  onAceptar?: () => void;
  /** La acción principal va en el cuerpo: Cerrar no compite con ella. */
  accionDentro?: boolean;
  children: ComponentChildren;
}): JSX.Element {
  const t = useT();
  const id = useId();
  return (
    <Modal
      open
      onClose={p.onClose}
      title={p.titulo}
      size={p.size ?? 'sm'}
      footer={
        p.onAceptar ? (
          <>
            <Button variant="ghost" onClick={p.onClose}>
              {t('action.cancel')}
            </Button>
            <Button type="submit" form={id} disabled={p.apagado === true}>
              {p.aceptar ?? t('action.ok')}
            </Button>
          </>
        ) : (
          <Button variant={p.accionDentro ? 'ghost' : 'primary'} onClick={p.onClose}>
            {t('action.close')}
          </Button>
        )
      }
    >
      <form
        id={id}
        class="flex flex-col gap-4"
        onSubmit={(e) => {
          e.preventDefault();
          if (!p.apagado) p.onAceptar?.();
        }}
      >
        {p.children}
      </form>
    </Modal>
  );
}
