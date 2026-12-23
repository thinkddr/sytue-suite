/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El póster: cuánto se amplía, en qué papel, cuánto se repite en las hojas vecinas y qué
 * lleva cada una para montarlas. Fyne: `poster.go`.
 */
import { Checkbox } from '@sytue/ui';
import type { DocsT } from '../i18n';
import type { Pagina } from './api';
import { CAMPO, Etiquetado } from './camposDeDialogo';
import { hojasDePoster, PAPELES, PUNTOS_POR_MM, type Papel } from './visor';

export interface Poster {
  escala: string;
  papel: Papel | '';
  solape: string;
  marcas: boolean;
  rotulo: boolean;
}

export const POSTER: Poster = {
  escala: '200',
  papel: 'a4',
  solape: '5',
  marcas: true,
  rotulo: true,
};

/** Los campos que entiende el motor (`PageLayoutFields`). */
export function camposDelPoster(p: Poster, t: DocsT, nombre: string): Record<string, string> {
  return {
    escala: p.escala,
    ...(p.papel ? { papel: PAPELES[p.papel].join(',') } : {}),
    solape: String(Number(p.solape) * PUNTOS_POR_MM),
    ...(p.marcas ? { marcas: '1' } : {}),
    ...(p.rotulo
      ? {
          rotulo: t('pdf.poster.label', {
            name: nombre,
            page: '{pagina}',
            row: '{fila}',
            column: '{columna}',
          }),
        }
      : {}),
  };
}

export function OpcionesDePoster({
  t,
  poster,
  onPoster,
  paginas,
}: {
  t: DocsT;
  poster: Poster;
  onPoster: (p: Poster) => void;
  /** Las que se amplían; `null` si no se sabe cómo son. */
  paginas: Pagina[] | null;
}) {
  const poner = (algo: Partial<Poster>) => onPoster({ ...poster, ...algo });
  const hojas = paginas?.reduce(
    (n, p) =>
      n +
      hojasDePoster(
        p.ancho,
        p.alto,
        Number(poster.escala) / 100,
        poster.papel ? PAPELES[poster.papel] : [p.ancho, p.alto],
        Number(poster.solape) * PUNTOS_POR_MM,
      ),
    0,
  );
  return (
    <>
      <div class="grid grid-cols-1 gap-3 sm:grid-cols-3">
        <Etiquetado rotulo={t('pdf.poster.scale')}>
          <input
            type="number"
            required
            min={10}
            max={2000}
            value={poster.escala}
            onInput={(e) => poner({ escala: e.currentTarget.value })}
            class={CAMPO}
          />
        </Etiquetado>
        <Etiquetado rotulo={t('pdf.poster.paper')}>
          <select
            value={poster.papel}
            onChange={(e) => poner({ papel: e.currentTarget.value as Papel | '' })}
            class={CAMPO}
          >
            <option value="a4">{t('layout.size.a4')}</option>
            <option value="a3">A3</option>
            <option value="carta">{t('layout.size.letter')}</option>
            <option value="">{t('pdf.poster.samePaper')}</option>
          </select>
        </Etiquetado>
        <Etiquetado rotulo={t('pdf.poster.overlap')}>
          <input
            type="number"
            required
            min={0}
            max={35}
            value={poster.solape}
            onInput={(e) => poner({ solape: e.currentTarget.value })}
            class={CAMPO}
          />
        </Etiquetado>
      </div>
      {(['marcas', 'rotulo'] as const).map((k) => (
        <label key={k} class="text-text-muted flex items-center gap-2 text-xs">
          <Checkbox checked={poster[k]} onChange={(e) => poner({ [k]: e.currentTarget.checked })} />
          {t(k === 'marcas' ? 'pdf.poster.marks' : 'pdf.poster.labels')}
        </label>
      ))}
      <p class="text-text-muted min-h-4 text-xs" role="status">
        {hojas && Number.isFinite(hojas) ? t('pdf.poster.count', { total: hojas }) : ''}
      </p>
    </>
  );
}
