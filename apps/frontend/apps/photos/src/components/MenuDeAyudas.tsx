/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El imán y el menú de lo que se ve de las ayudas, al lado del zoom.
 */
import type { JSX } from 'preact';
import { Dropdown, Icon, IconButton, MenuItem, MenuSeparator } from '@sytue/ui';
import { AYUDAS_A_LA_VISTA, type AyudaALaVista } from '../editor/catalogo-ayudas.js';
import type { T } from '../i18n/index.js';
import { Marcable } from './MenuDeOpciones.js';
import type { AyudasVivas } from './useAyudas.js';

export function MenuDeAyudas({
  t,
  a,
  alAbrir,
}: {
  t: T;
  a: AyudasVivas;
  alAbrir: (cual: 'ayudas' | 'iman') => void;
}): JSX.Element {
  return (
    <>
      <IconButton
        label={t('editor.snapping')}
        aria-keyshortcuts=";"
        size="sm"
        pressed={a.prefs.iman.si}
        onClick={a.alternarIman}
      >
        <Icon name="iman" size={16} />
      </IconButton>
      <Dropdown
        label={t('editor.aids')}
        align="end"
        side="top"
        cierraAlElegir
        trigger={(props) => (
          <IconButton {...props} label={t('editor.aids')} size="sm">
            <Icon name="guias" size={16} />
          </IconButton>
        )}
      >
        {a.deFrente ? null : (
          <>
            {(Object.keys(AYUDAS_A_LA_VISTA) as AyudaALaVista[]).map((k) => (
              <Marcable key={k} puesta={a.ver[k]} onClick={() => a.alternar(k)}>
                {t(AYUDAS_A_LA_VISTA[k])}
              </Marcable>
            ))}
            <MenuSeparator />
            <MenuItem onClick={() => alAbrir('ayudas')}>{t('editor.aidsOptions')}</MenuItem>
          </>
        )}
        <MenuItem onClick={() => alAbrir('iman')}>{t('editor.snapOptions')}</MenuItem>
      </Dropdown>
    </>
  );
}
