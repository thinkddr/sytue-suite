/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las medidas que se usan menos, en un menú con su nombre: seis dibujos más en la cinta no dirían
 * cuál es cuál. El botón enseña la que está puesta. Fyne: `menudemedidas.go`.
 */
import { cx, Dropdown, Icon, MenuItem, type IconName } from '@sytue/ui';
import type { DocsKey, DocsT } from '../i18n';
import type { Herramienta } from './Barra';

export function MenuDeMedidas(p: {
  t: DocsT;
  medidas: readonly { id: Herramienta; clave: DocsKey; icono: unknown }[];
  puesta: Herramienta;
  deshabilitado: boolean;
  onHerramienta: (h: Herramienta) => void;
}) {
  const { t } = p;
  const puesta = p.medidas.find((h) => h.id === p.puesta);
  const titulo = puesta ? t(puesta.clave) : t('pdf.measure.more');
  return (
    <Dropdown
      align="start"
      label={t('pdf.measure.more')}
      trigger={(tp) => (
        <button
          type="button"
          {...tp}
          disabled={p.deshabilitado}
          title={p.deshabilitado ? t('pdf.blocked.annotate') : titulo}
          aria-label={titulo}
          class={cx(
            'sytue-focus-ring rounded-control flex h-8 shrink-0 items-center gap-0.5 px-1.5 transition disabled:cursor-not-allowed disabled:opacity-40',
            puesta ? 'bg-selected text-text' : 'text-text hover:bg-bg-subtle',
          )}
        >
          <Icon name={(puesta ?? p.medidas[0]!).icono as IconName} size={16} />
          <Icon name="chevronDown" size={12} />
        </button>
      )}
    >
      {(cerrar) =>
        p.medidas.map((h) => (
          <MenuItem
            key={h.id}
            size="sm"
            role="menuitemradio"
            aria-checked={h.id === p.puesta}
            onClick={() => {
              cerrar();
              p.onHerramienta(h.id);
            }}
          >
            <Icon name={h.icono as IconName} size={16} />
            <span class="flex-1">{t(h.clave)}</span>
          </MenuItem>
        ))
      }
    </Dropdown>
  );
}
