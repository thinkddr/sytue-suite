/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * «Efectos de texto», en Docus y en Diapos: la galería de texto decorativo, donde cada muestra ya
 * se ve como quedará, y debajo el contorno, la sombra y el resplandor, cada uno con su color. Al
 * final, la raya del subrayado y del tachado. Lo que se escribe está en `efectos.ts` y en `rayas.ts`.
 */
import type { JSX } from 'preact';
import { useState } from 'preact/hooks';
import { cx } from '@sytue/ui';
import { efectosDelCursor, rayasDelCursor } from '../canvas/ordenes';
import { MUESTRAS_DE_EFECTO, type EfectoSuelto, type MuestraDeEfecto } from '../efectos';
import { cssDeRaya, RAYAS, type ClaseDeRaya } from '../rayas';
import type { EditorContext } from '../types';
import { Casilla } from './docus/cuerpos';
import { RibbonPopover } from './emergente';
import { CONTENT_PALETTE, RibbonColorSwatch } from './primitives';

const FOCUS_RING = 'sytue-focus-ring';
const PALETA = ['transparent', ...CONTENT_PALETTE] as const;
const SUELTOS: readonly EfectoSuelto[] = ['outline', 'shadow', 'glow'];
const NOMBRE_DE_RAYA = {
  single: 'border.style.solid',
  double: 'border.style.double',
  thick: 'border.width.thick',
  dotted: 'border.style.dotted',
  dashed: 'border.style.dashed',
  wavy: 'pdf.tool.squiggle',
} as const satisfies Record<ClaseDeRaya, string>;

export function EfectosButton({ ctx }: { ctx: EditorContext }): JSX.Element {
  return (
    <RibbonPopover
      commandId="textEffect"
      icon="textEffects"
      label={ctx.t('format.textEffects')}
      clase="w-60"
      render={() => <EfectosDeTexto ctx={ctx} />}
    />
  );
}

export function EfectosDeTexto({ ctx }: { ctx: EditorContext }): JSX.Element {
  const { t } = ctx;
  const [puestos, setPuestos] = useState(efectosDelCursor);
  const poner = (valor: string): void => {
    ctx.exec('textEffect', valor);
    setPuestos(efectosDelCursor());
  };
  /** Una muestra se dice por lo que lleva: «Contorno, Sombra, Color #DC2626». */
  const nombre = (m: MuestraDeEfecto): string =>
    [
      m.contorno && t('format.effect.outline'),
      m.sombra && t(m.sombra.startsWith('0 0') ? 'format.effect.glow' : 'format.effect.shadow'),
      t('palette.color', { hex: (m.contorno || m.color).slice(-7) }),
    ]
      .filter(Boolean)
      .join(', ');
  return (
    <div class="flex w-full min-w-0 flex-col gap-2">
      <div role="group" aria-label={t('format.textEffects')} class="grid grid-cols-4 gap-1">
        {MUESTRAS_DE_EFECTO.map((m) => (
          <button
            key={m.id}
            type="button"
            aria-label={nombre(m)}
            title={nombre(m)}
            aria-pressed={puestos.muestra === m.id}
            class={cx(
              'border-border aria-pressed:border-accent flex h-12 items-center justify-center rounded-sm border',
              'aria-pressed:border-2',
              FOCUS_RING,
            )}
            // El papel es blanco también en el tema oscuro, como el folio.
            style={{ backgroundColor: CONTENT_PALETTE[3] }}
            onMouseDown={(e) => e.preventDefault()}
            onClick={() => poner(m.id)}
          >
            <span
              aria-hidden="true"
              class="text-2xl font-bold"
              style={`color:${m.color};-webkit-text-stroke:${m.contorno || '0'};text-shadow:${m.sombra || 'none'}`}
            >
              A
            </span>
          </button>
        ))}
      </div>
      <button
        type="button"
        class={cx(
          'text-text hover:bg-bg-subtle flex h-8 w-full items-center rounded-sm px-2 text-left text-sm',
          'pointer-coarse:h-auto pointer-coarse:min-h-[max(44px,2.75rem)]',
          FOCUS_RING,
        )}
        onMouseDown={(e) => e.preventDefault()}
        onClick={() => poner('none')}
      >
        {t('format.effect.none')}
      </button>
      <div class="border-border flex flex-col gap-1 border-t pt-2">
        {SUELTOS.map((e) => (
          <div key={e} class="flex items-center justify-between gap-2 px-2">
            <span class="text-text text-sm">{t(`format.effect.${e}`)}</span>
            <RibbonColorSwatch
              commandId="textEffect"
              label={t(`format.effect.${e}`)}
              icon="textColor"
              color={puestos[e]}
              palette={PALETA}
              onPick={(c) => poner(`${e}:${c === 'transparent' ? '' : c}`)}
            />
          </div>
        ))}
      </div>
      <Rayas ctx={ctx} />
    </div>
  );
}

/** Cómo es la raya del subrayado, con su color, y el tachado doble. */
function Rayas({ ctx }: { ctx: EditorContext }): JSX.Element {
  const { t } = ctx;
  const [puestas, setPuestas] = useState(rayasDelCursor);
  const poner = (orden: 'underlineStyle' | 'doubleStrike', valor?: string): void => {
    ctx.exec(orden, valor);
    setPuestas(rayasDelCursor());
  };
  return (
    <div class="border-border flex flex-col gap-1 border-t pt-2">
      <span class="text-text px-2 text-sm">{t('format.underlineStyle')}</span>
      <div role="group" aria-label={t('format.underlineStyle')} class="grid grid-cols-6 gap-1">
        {RAYAS.map((clase) => (
          <button
            key={clase}
            type="button"
            aria-label={t(NOMBRE_DE_RAYA[clase])}
            title={t(NOMBRE_DE_RAYA[clase])}
            aria-pressed={puestas.clase === clase}
            class={cx(
              'border-border aria-pressed:border-accent text-text flex h-8 items-center justify-center rounded-sm border',
              'aria-pressed:border-2 pointer-coarse:h-11',
              FOCUS_RING,
            )}
            onMouseDown={(e) => e.preventDefault()}
            onClick={() => poner('underlineStyle', clase)}
          >
            <u
              aria-hidden="true"
              class="underline-offset-2"
              style={cssDeRaya({ clase, color: '' })}
            >
              ab
            </u>
          </button>
        ))}
      </div>
      <div class="flex items-center justify-between gap-2 px-2">
        <span class="text-text text-sm">{t('pdf.objects.line')}</span>
        <RibbonColorSwatch
          commandId="underlineStyle"
          label={t('pdf.objects.line')}
          icon="textColor"
          color={puestas.color}
          palette={PALETA}
          onPick={(c) => poner('underlineStyle', `color:${c === 'transparent' ? '' : c}`)}
        />
      </div>
      <div class="px-2">
        <Casilla
          texto={t('format.doubleStrike')}
          marcada={puestas.tachadoDoble}
          alCambiar={() => poner('doubleStrike')}
        />
      </div>
    </div>
  );
}
