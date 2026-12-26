/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El tanto por ciento de la cinta, que al pulsarlo da a elegir otro o un ajuste. Fyne: `menudezoom.go`.
 */
import { Dropdown, Icon, MenuItem, MenuSeparator } from '@sytue/ui';
import type { DocsKey, DocsT } from '../i18n';
import { porCiento, ZOOMS, zoomDe, type Ajuste } from './visor';

const AJUSTES: readonly [Exclude<Ajuste, 'libre'>, DocsKey][] = [
  ['ancho', 'pdf.zoom.width'],
  ['pagina', 'pdf.zoom.page'],
  ['contenido', 'pdf.zoom.visible'],
];

export function MenuDeZoom(p: {
  t: DocsT;
  zoom: number;
  ajuste: Ajuste;
  onZoom: (zoom: number) => void;
  onAjuste: (a: Ajuste) => void;
}) {
  const { t } = p;
  const ahora = porCiento(p.zoom);
  const punto = (id: string, texto: string, puesto: boolean, hacer: () => void) => (
    <MenuItem key={id} size="sm" role="menuitemradio" aria-checked={puesto} onClick={hacer}>
      <span class="flex-1">{texto}</span>
      {puesto && <Icon name="check" size={14} />}
    </MenuItem>
  );
  return (
    <Dropdown
      align="start"
      label={t('pdf.ribbon.group.zoom')}
      trigger={(tp) => (
        <button
          type="button"
          {...tp}
          title={t('pdf.ribbon.group.zoom')}
          aria-label={`${t('pdf.ribbon.group.zoom')}: ${ahora}%`}
          class="text-text-muted hover:bg-bg-subtle sytue-focus-ring h-7 w-12 shrink-0 rounded-md text-center text-xs tabular-nums"
        >
          {ahora}%
        </button>
      )}
    >
      {(cerrar) => {
        const y = (hacer: () => void) => () => {
          cerrar();
          hacer();
        };
        return (
          <>
            {ZOOMS.map((n) =>
              punto(
                String(n),
                n === 100 ? `100 % · ${t('pdf.initial.actual')}` : `${n} %`,
                p.ajuste === 'libre' && n === ahora,
                y(() => p.onZoom(zoomDe(n))),
              ),
            )}
            <MenuSeparator />
            {AJUSTES.map(([a, clave]) =>
              punto(
                a,
                t(clave),
                p.ajuste === a,
                y(() => p.onAjuste(a)),
              ),
            )}
          </>
        );
      }}
    </Dropdown>
  );
}
