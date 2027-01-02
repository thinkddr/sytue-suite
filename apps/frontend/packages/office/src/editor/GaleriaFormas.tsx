/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La galería de formas: todas por grupos. Es la misma en la cinta de Diapos, de Calcus y de
 * Docus, en el editor de dibujos y en el móvil; quien la monta dice qué se hace con la elegida.
 */
import { iconoDeForma, sinAjustes } from '@sytue/escena';
import type { FormaDeGaleria } from '@sytue/escena';
import { Glifo } from '@sytue/ui';
import type { JSX } from 'preact';
import { useT } from './context';
import { GALERIA_FORMAS } from './formas';
import { EditorIcon } from './icons';
import type { EditorIconName } from './icons';
import { RibbonPopover } from './ribbon/emergente';

/** El icono de una forma: el suyo, o su propio dibujo en pequeño. */
export function IconoForma({ id, size = 22 }: { id: FormaDeGaleria; size?: number }): JSX.Element {
  const d = iconoDeForma(id);
  return d === '' ? (
    <EditorIcon name={id as EditorIconName} size={size} />
  ) : (
    <Glifo d={d} size={size} />
  );
}

export function GaleriaFormas({
  activa,
  rotulo,
  onElegir,
  disabled = false,
  tactil = false,
  sinLineas = false,
}: {
  /** La que está puesta, si se está cambiando una. */
  activa?: string | undefined;
  /** Lo que hace el botón, a partir del nombre de la forma; por defecto, el nombre. */
  rotulo?: (nombre: string) => string;
  onElegir: (id: FormaDeGaleria) => void;
  disabled?: boolean;
  /** En el móvil los botones son del tamaño del dedo y la hoja ya se desplaza sola. */
  tactil?: boolean;
  /** Sin la línea y la flecha fina, que no llevan ni relleno ni texto. */
  sinLineas?: boolean;
}): JSX.Element {
  const t = useT();
  const puesta = activa === undefined ? undefined : sinAjustes(activa); // retocada es la misma
  const boton = tactil
    ? 'border-border bg-bg-subtle min-h-[max(44px,2.75rem)] min-w-[max(44px,2.75rem)] rounded-lg border'
    : 'h-8 w-8 rounded-sm';
  return (
    <div
      class={
        tactil
          ? 'flex flex-col gap-3'
          : 'flex max-h-[min(70vh,34rem)] w-68 flex-col gap-2 overflow-y-auto'
      }
    >
      {GALERIA_FORMAS.filter((g) => !sinLineas || g.grupo !== 'lines').map((g) => (
        <div key={g.grupo} role="group" aria-label={t(g.labelKey)}>
          <p class="text-text-muted m-0 mb-1 text-xs">{t(g.labelKey)}</p>
          <div class={tactil ? 'flex flex-wrap gap-1.5' : 'grid grid-cols-8 gap-0.5'}>
            {g.formas.map((f) => {
              const nombre = t(f.labelKey);
              return (
                <button
                  key={f.id}
                  type="button"
                  class={
                    `sytue-focus-ring inline-flex items-center justify-center ${boton} ` +
                    (puesta === f.id
                      ? 'bg-selected text-text'
                      : 'text-text hover:bg-bg-subtle disabled:opacity-50')
                  }
                  aria-label={rotulo ? rotulo(nombre) : nombre}
                  title={nombre}
                  aria-pressed={puesta === undefined ? undefined : puesta === f.id}
                  disabled={disabled}
                  onMouseDown={(e) => e.preventDefault()}
                  onClick={() => onElegir(f.id)}
                >
                  <IconoForma id={f.id} />
                </button>
              );
            })}
          </div>
        </div>
      ))}
    </div>
  );
}

/** El botón que pone otra forma en el sitio de una, con su texto, su tamaño y sus colores. */
export function CambiarForma({
  forma,
  onCambiar,
}: {
  forma: string | undefined;
  onCambiar: (id: FormaDeGaleria) => void;
}): JSX.Element {
  const t = useT();
  return (
    <RibbonPopover
      icon="arrange"
      label={t('slides.shape.change')}
      render={({ close }) => (
        <GaleriaFormas
          sinLineas
          activa={forma ?? 'rect'}
          rotulo={(kind) => t('shape.changeTo', { kind: kind.toLowerCase() })}
          onElegir={(id) => {
            onCambiar(id);
            close();
          }}
        />
      )}
    />
  );
}
