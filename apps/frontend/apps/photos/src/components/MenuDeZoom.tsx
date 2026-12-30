/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El zoom de la mesa: acercar y alejar, y en el porcentaje, el menú con todo lo que se puede hacer con lo
 * que se ve. Es el de los píxeles de la foto: a 100 %, cada uno es uno de la pantalla.
 */
import type { JSX } from 'preact';
import { formatNumber, type Locale } from '@sytue/i18n';
import { Dropdown, Icon, IconButton, MenuItem, MenuSeparator, type IconName } from '@sytue/ui';
import type { T } from '../i18n/index.js';
import { ampliada, girada, GIRO_DE_CADA_VEZ } from '../lib/mirada.js';
import { Marcable } from './MenuDeOpciones.js';
import { DE_UNA_VEZ, type MiradaViva } from './useMirada.js';

const DE_SIEMPRE = [50, 100, 200, 400, 800] as const;
/** Los píxeles de una página web que hacen una pulgada. */
const PULGADA = 96;

/** «38 %»: con decimales, solo muy de lejos. */
export const enTantos = (locale: Locale, p: number): string =>
  `${formatNumber(locale, p, { maximumFractionDigits: p < 10 ? 1 : 0 })} %`;

export function MenuDeZoom({
  t,
  locale,
  v,
  ppp,
  alAcercar,
  recta,
  tarjetas = [],
}: {
  t: T;
  locale: Locale;
  v: MiradaViva;
  /** Los píxeles por pulgada con los que se imprime. */
  ppp: number;
  /** A lo que se puede acercar: lo seleccionado y la capa elegida. */
  alAcercar: readonly { rotulo: string; va: () => void }[];
  /** Con lo que se está haciendo, no se gira. */
  recta: boolean;
  /** Lo que se puede poner encima de la mesa; en la segunda vista, nada. */
  tarjetas?: readonly { rotulo: string; puesta: boolean; alCambiar: () => void }[];
}): JSX.Element {
  const paso = (k: number) => () => v.cambiar((x, h) => ampliada(x, h, x.z * k));
  const girar = (signo: number) => () =>
    v.cambiar((x, h) => girada(x, h, x.giro + signo * GIRO_DE_CADA_VEZ));
  const ahora = enTantos(locale, v.porCiento);
  const girando: readonly (readonly [string, IconName | null, string | undefined, () => void])[] = [
    [t('editor.rotateViewLeft'), 'rotateLeft', ',', girar(-1)],
    [t('editor.rotateViewRight'), 'rotate', '.', girar(1)],
    [t('editor.straightenView'), null, undefined, () => v.cambiar((x, h) => girada(x, h, 0))],
  ];
  return (
    <>
      <IconButton
        label={t('compare.zoomOut')}
        aria-keyshortcuts="-"
        size="sm"
        onClick={paso(1 / DE_UNA_VEZ)}
      >
        <Icon name="minus" size={16} />
      </IconButton>
      <Dropdown
        label={t('editor.zoom')}
        align="end"
        side="top"
        cierraAlElegir
        trigger={(props) => (
          <button
            {...props}
            type="button"
            aria-label={`${t('editor.zoom')}: ${ahora}`}
            class="sytue-focus-ring text-text-muted hover:bg-bg-subtle min-w-13 rounded-sm px-1 py-1 text-center text-xs tabular-nums pointer-coarse:min-h-[max(44px,2.75rem)]"
          >
            {ahora}
          </button>
        )}
      >
        {(cerrar) => (
          <>
            <MenuItem aria-keyshortcuts="Control+0" onClick={v.entera}>
              {t('viewer.zoomOut')}
            </MenuItem>
            {DE_SIEMPRE.map((p) => (
              <Marcable
                key={p}
                unica
                puesta={Math.round(v.porCiento) === p}
                onClick={() => v.aCiento(p)}
              >
                {enTantos(locale, p)}
              </Marcable>
            ))}
            <MenuItem onClick={() => v.cambiar((x, h) => ampliada(x, h, PULGADA / ppp / h.escala))}>
              {t('editor.printSize')}
            </MenuItem>
            {alAcercar.map(({ rotulo, va }) => (
              <MenuItem key={rotulo} onClick={va}>
                {rotulo}
              </MenuItem>
            ))}
            <MenuSeparator />
            {girando.map(([rotulo, icono, atajo, hace]) => (
              <MenuItem
                key={rotulo}
                aria-keyshortcuts={atajo}
                disabled={recta || (icono === null && v.vista.giro === 0)}
                onClick={hace}
              >
                <Icon name={icono ?? 'nivel'} size={16} class="text-text-muted shrink-0" />
                {rotulo}
              </MenuItem>
            ))}
            {tarjetas.length > 0 ? <MenuSeparator /> : null}
            {tarjetas.map(({ rotulo, puesta, alCambiar }) => (
              <Marcable
                key={rotulo}
                puesta={puesta}
                onClick={() => {
                  // Se abre encima de la mesa, donde está el menú.
                  cerrar();
                  alCambiar();
                }}
              >
                {rotulo}
              </Marcable>
            ))}
          </>
        )}
      </Dropdown>
      <IconButton
        label={t('compare.zoomIn')}
        aria-keyshortcuts="+"
        size="sm"
        onClick={paso(DE_UNA_VEZ)}
      >
        <Icon name="plus" size={16} />
      </IconButton>
    </>
  );
}

/** Lo de encima de la mesa que no es la foto: se cierra, y lo que se pulse en ello es suyo. */
export const TARJETA =
  'bg-surface border-border-subtle absolute z-20 flex flex-col rounded-md border shadow-[var(--shadow-sm)]';
