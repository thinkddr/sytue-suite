/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los colores (o los iconos del formato condicional) que hay en una columna, para elegir uno: los
 * usan el filtro y el orden por color y por icono.
 */
import type { JSX } from 'preact';
import type { DocsKey } from '../../i18n';
import { useT } from '../context';
import { esIcono } from './filtro';
import { iconSetSvg } from './format';

export function MuestrasDeColor({
  colores,
  actual,
  rotulo,
  alElegir,
}: {
  /** «#rrggbb», o un icono («arrows:2»). */
  colores: readonly string[];
  actual: string | undefined;
  rotulo: string;
  alElegir: (color: string) => void;
}): JSX.Element {
  const t = useT();
  return (
    <div class="flex flex-wrap gap-1" role="radiogroup" aria-label={rotulo}>
      {colores.map((c) => {
        const icono = esIcono(c);
        const nombre = icono ? t(`sheet.icon.${c.replace(':', '.')}` as DocsKey) : c;
        return (
          <button
            key={c}
            type="button"
            role="radio"
            aria-checked={actual === c}
            aria-label={nombre}
            title={nombre}
            class={`flex h-5 w-5 items-center justify-center rounded border ${actual === c ? 'border-primary ring-primary ring-2' : 'border-border'}`}
            onClick={() => alElegir(c)}
            {...(icono
              ? { dangerouslySetInnerHTML: { __html: iconSetSvg(c, true) } }
              : { style: { backgroundColor: c } })}
          />
        );
      })}
    </div>
  );
}
