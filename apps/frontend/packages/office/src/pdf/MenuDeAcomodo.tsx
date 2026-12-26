/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El menú «Alinear» de lo elegido en una página: campos, imágenes, formas o comentarios.
 */
import { cx, Dropdown, Icon, MenuItem, MenuSeparator } from '@sytue/ui';
import { Fragment } from 'preact';
import type { docsT } from '../i18n';
import type { Acomodo, ACOMODOS } from './acomodar';
import { BOTON_EN_PAGINA } from './cajaMovil';

export function MenuDeAcomodo(p: {
  t: ReturnType<typeof docsT>;
  grupos: typeof ACOMODOS;
  /** Cuántas cajas hay elegidas: repartir pide tres. */
  cuantas: number;
  quieto: boolean;
  onAcomodar: (como: Acomodo) => void;
}) {
  const { t } = p;
  return (
    <Dropdown
      align="start"
      label={t('slides.arrange.align')}
      trigger={(tp) => (
        <button
          type="button"
          {...tp}
          disabled={p.quieto}
          class={cx(BOTON_EN_PAGINA, 'flex shrink-0 items-center gap-1')}
        >
          {t('slides.arrange.align')}
          <Icon name="chevronDown" size={12} />
        </button>
      )}
    >
      {(cerrar) =>
        p.grupos.map((g, i) => (
          <Fragment key={i}>
            {i > 0 && <MenuSeparator />}
            {g.ops.map(([op, clave]) => (
              <MenuItem
                key={op}
                size="sm"
                disabled={p.cuantas < g.minimo}
                onClick={() => {
                  cerrar();
                  p.onAcomodar(op);
                }}
              >
                {t(clave)}
              </MenuItem>
            ))}
          </Fragment>
        ))
      }
    </Dropdown>
  );
}
