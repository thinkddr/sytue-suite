/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El relleno degradado, debajo de la paleta de una forma: hacia dónde va y, si ya lo lleva, sus dos
 * colores y su ángulo. Uno con más paradas —de Office o de LibreOffice— las conserva. Elegir un
 * color de la paleta lo quita.
 */
import { conExtremo, leerDegradado, orientarDegradado, sanearDegradado } from '@sytue/escena';
import type { JSX } from 'preact';
import { useT } from '../context';
import { ColorField } from '../slides/TemaPanel';

const HACIA = [
  [0, 'gradient.right'],
  [90, 'gradient.down'],
  [45, 'gradient.downRight'],
  [135, 'gradient.downLeft'],
  ['radial', 'gradient.center'],
] as const;

/** Un relleno como `background` de CSS, para su muestra. */
export function cssDe(relleno: string): string {
  const d = leerDegradado(relleno);
  if (!d) return relleno;
  const paradas = d.paradas.map((p) => `${p.color} ${p.en}%`).join(', ');
  return d.radial
    ? `radial-gradient(circle farthest-corner, ${paradas})`
    : `linear-gradient(${d.giro + 90}deg, ${paradas})`; // en CSS, 0 es hacia arriba
}

export function Degradados(props: {
  valor: string;
  onPick: (relleno: string) => void;
}): JSX.Element {
  const t = useT();
  const { onPick } = props;
  const valor = sanearDegradado(props.valor) ?? props.valor;
  const d = leerDegradado(valor);
  return (
    <div role="group" aria-label={t('gradient.label')} class="flex flex-col gap-1.5">
      <p class="text-text-muted text-2xs m-0" aria-hidden="true">
        {t('gradient.label')}
      </p>
      <div class="flex gap-1">
        {HACIA.map(([hacia, clave]) => {
          const suyo = orientarDegradado(valor, hacia);
          return (
            <button
              key={clave}
              type="button"
              class="border-border sytue-focus-ring aria-pressed:outline-primary h-6 w-6 rounded-[3px] border aria-pressed:outline-2"
              style={{ background: cssDe(suyo) }}
              aria-label={t(clave)}
              title={t(clave)}
              aria-pressed={valor === suyo}
              onClick={() => onPick(suyo)}
            />
          );
        })}
      </div>
      {d && (
        <>
          <ColorField
            label={t('gradient.from')}
            value={d.paradas[0]!.color}
            onChange={(c) => onPick(conExtremo(valor, 0, c))}
          />
          <ColorField
            label={t('gradient.to')}
            value={d.paradas.at(-1)!.color}
            onChange={(c) => onPick(conExtremo(valor, 1, c))}
          />
          {!d.radial && (
            <label class="text-text-muted flex items-center gap-1 text-xs">
              {t('gradient.angle')}
              <input
                type="number"
                min="0"
                max="359"
                class="border-border bg-surface text-text sytue-focus-ring h-6 w-16 rounded-sm border px-1 text-xs"
                value={d.giro}
                onChange={(e) => {
                  const g = Number.parseInt(e.currentTarget.value, 10);
                  if (Number.isNaN(g)) e.currentTarget.value = String(d.giro);
                  else onPick(orientarDegradado(valor, g));
                }}
              />
            </label>
          )}
        </>
      )}
    </div>
  );
}
