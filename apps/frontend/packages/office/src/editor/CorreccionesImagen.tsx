/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las correcciones de la imagen elegida: brillo, contraste y recolorear. Son las mismas en la barra
 * de una imagen de Docus y en el panel de Diapos y de Calcus; cada uno pone sus clases.
 */
import { RECOLOREAR, leerCorreccion, textoCorreccion } from '@sytue/escena';
import type { Correccion, Recolorear } from '@sytue/escena';
import type { JSX } from 'preact';
import { useT } from './context';

const COLOR = {
  gray: 'image.tone.gray',
  sepia: 'image.tone.sepia',
  mono: 'image.tone.mono',
} as const;

export function CorreccionesImagen(props: {
  tone: string | undefined;
  onChange: (tone: string | undefined) => void;
  campo: string;
  boton: string;
}): JSX.Element {
  const t = useT();
  const c: Correccion = leerCorreccion(props.tone) ?? { brillo: 0, contraste: 0 };
  const lado = (clave: 'brillo' | 'contraste', rotulo: string): JSX.Element => (
    <label class="flex items-center gap-1">
      {rotulo}
      <input
        type="number"
        min="-100"
        max="100"
        step="5"
        class={`${props.campo} w-14`}
        value={c[clave]}
        onChange={(e) => {
          const n = Number(e.currentTarget.value);
          if (Number.isFinite(n)) props.onChange(textoCorreccion({ ...c, [clave]: n }));
        }}
      />
    </label>
  );
  return (
    <span
      role="group"
      aria-label={t('image.tone')}
      class="text-text-muted flex items-center gap-2 text-xs"
    >
      {lado('brillo', t('image.tone.brightness'))}
      {lado('contraste', t('image.tone.contrast'))}
      <label class="flex items-center gap-1">
        {t('image.tone.color')}
        <select
          class={props.campo}
          value={c.color ?? ''}
          onChange={(e) => {
            const { color: _antes, ...luz } = c;
            const color = e.currentTarget.value as Recolorear | '';
            props.onChange(textoCorreccion(color === '' ? luz : { ...luz, color }));
          }}
        >
          <option value="">{t('image.tone.none')}</option>
          {RECOLOREAR.map((r) => (
            <option key={r} value={r}>
              {t(COLOR[r])}
            </option>
          ))}
        </select>
      </label>
      <button
        type="button"
        class={props.boton}
        aria-label={`${t('image.tone')}: ${t('image.crop.reset')}`}
        disabled={props.tone === undefined}
        onClick={() => props.onChange(undefined)}
      >
        {t('image.crop.reset')}
      </button>
    </span>
  );
}
