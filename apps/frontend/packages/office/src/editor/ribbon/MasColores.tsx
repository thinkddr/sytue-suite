/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que va debajo de una paleta: los últimos colores que se han puesto de fuera de ella, uno
 * cualquiera —con el selector del navegador o escrito— y el cuentagotas, donde lo hay (Chromium).
 */
import { Icon } from '@sytue/ui';
import type { JSX } from 'preact';
import { useT } from '../context';
import { leerColores, recordarColor } from '../recuerdos';
import { ColorField } from '../slides/TemaPanel';
import { normalizeHex } from '../slides/temas';

type ConCuentagotas = { EyeDropper?: new () => { open: () => Promise<{ sRGBHex: string }> } };

export function MasColores(props: {
  color: string;
  palette: readonly string[];
  onPick: (color: string) => void;
}): JSX.Element {
  const t = useT();
  const { palette } = props;
  const EyeDropper = (globalThis as ConCuentagotas).EyeDropper;
  const recientes = leerColores().filter((c) => !palette.includes(c));
  const elegir = (c: string): void => {
    if (!palette.includes(c)) recordarColor(c);
    props.onPick(c);
  };
  const mirar = async (): Promise<void> => {
    try {
      const hex = normalizeHex((await new EyeDropper!().open()).sRGBHex);
      if (hex) elegir(hex);
    } catch {
      // Escape: no ha elegido ninguno.
    }
  };

  return (
    <>
      {recientes.length > 0 && (
        <div role="group" aria-label={t('palette.recent')}>
          <p class="text-text-muted text-2xs m-0 mb-1">{t('palette.recent')}</p>
          <div class="grid grid-cols-6 gap-1">
            {recientes.map((c) => (
              <button
                key={c}
                type="button"
                class="border-border sytue-focus-ring h-6 w-6 rounded-[3px] border"
                style={{ backgroundColor: c }}
                aria-label={t('palette.color', { hex: c })}
                title={t('palette.color', { hex: c })}
                onClick={() => elegir(c)}
              />
            ))}
          </div>
        </div>
      )}
      <div>
        <p class="text-text-muted text-2xs m-0 mb-1" aria-hidden="true">
          {t('palette.more')}
        </p>
        <div class="flex items-center gap-1">
          <ColorField
            label={t('palette.more')}
            sinRotulo
            value={normalizeHex(props.color) ?? '#000000'}
            onChange={elegir}
          />
          {EyeDropper && (
            <button
              type="button"
              class="text-text-muted hover:bg-bg-subtle hover:text-text sytue-focus-ring inline-flex h-6 w-6 items-center justify-center rounded-sm"
              aria-label={t('palette.eyedropper')}
              title={t('palette.eyedropper')}
              onClick={() => void mirar()}
            >
              <Icon name="cuentagotas" size={16} />
            </button>
          )}
        </div>
      </div>
    </>
  );
}
