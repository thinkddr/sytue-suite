/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Paletas y parejas de tipografías de un clic, y la fuente de los títulos y los textos por separado.
 * Todo sale del catálogo que sirve la propia suite: ninguna fuente viene de un tercero. Cada elección
 * es un solo paso para deshacer.
 */

import { useEffect, useId, useState } from 'preact/hooks';
import type { JSX } from 'preact';
import type { Tema } from '@sytue/pages-render';
import { Button, EmptyState, FieldGroup, Select, Skeleton } from '@sytue/ui';
import { ruta } from '../../lib/rutas.js';
import type { ClaveMensaje } from '../../i18n/index.js';
import { TACTIL, traductorDe, type ContextoEditor } from '../contexto';

export interface Paleta {
  id: string;
  name: string;
  colors: Record<string, string>;
}
interface Pareja {
  id: string;
  heading: string;
  body: string;
}

export const PALETAS = ['editorial', 'modern', 'warm', 'dark_slate', 'forest'] as const;

/** «source-serif-4» → «Source Serif 4»: el nombre propio de la letra, que no se traduce. */
export const nombreFuente = (id: string): string =>
  id
    .split('-')
    .map((p) =>
      p.length <= 3 && p !== 'pro' && !/\d/.test(p)
        ? p.toUpperCase()
        : p[0]?.toUpperCase() + p.slice(1),
    )
    .join(' ');

interface SelectorTemaProps {
  ctx: Pick<ContextoEditor, 'locale' | 'ir' | 'datosRender'>;
  onActualizarTema: (tema: Partial<Tema>) => void;
}

export function SelectorTema({ ctx, onActualizarTema }: SelectorTemaProps): JSX.Element {
  const t = traductorDe(ctx.locale);
  const id = useId();
  const { colors, fonts } = ctx.ir.theme;
  const [temas, setTemas] = useState<{ palettes: Paleta[]; font_pairs: Pareja[] } | null>(null);
  const [error, setError] = useState(false);
  const [intento, setIntento] = useState(0);
  useEffect(() => {
    const control = new AbortController();
    setError(false);
    fetch(ruta('/api/catalog/themes'), { signal: control.signal })
      .then((r) => (r.ok ? r.json() : Promise.reject(new Error('http'))))
      .then((d: { palettes?: Paleta[]; font_pairs?: Pareja[] }) => {
        // Los dos son obligatorios en el catálogo: sin ellos es un servicio que no se entiende, y el
        // panel tiene que seguir dejando elegir colores y letras a mano.
        if (!d.palettes || !d.font_pairs) throw new Error('forma');
        setTemas({ palettes: d.palettes, font_pairs: d.font_pairs });
      })
      .catch(() => !control.signal.aborted && setError(true));
    return () => control.abort();
  }, [intento]);

  // Las familias que el servicio publica; la que ya usa el sitio sale aunque no esté en la lista.
  const familias = [
    ...new Set([...Object.keys(ctx.datosRender.fonts), fonts.heading, fonts.body]),
  ].sort((a, b) => a.localeCompare(b));
  const opcion =
    'sytue-focus-ring border-border hover:bg-bg-subtle aria-pressed:border-primary aria-pressed:bg-selected flex w-full items-center gap-2 rounded-lg border p-2 text-left text-xs ' +
    TACTIL;

  return (
    <div class="flex flex-col gap-4">
      {error ? (
        <EmptyState
          compact
          headingLevel={4}
          tone="error"
          title={t('editor.theme.load_error')}
          action={
            <Button size="sm" variant="secondary" onClick={() => setIntento(intento + 1)}>
              {t('store.retry')}
            </Button>
          }
        />
      ) : !temas ? (
        <Skeleton class="h-32 w-full" />
      ) : (
        <>
          <section aria-labelledby={`${id}-paletas`}>
            <h4 id={`${id}-paletas`} class="text-text-muted mb-2 text-xs font-semibold">
              {t('editor.theme.palettes')}
            </h4>
            <ul class="flex flex-col gap-1">
              {temas.palettes.map((p) => (
                <li key={p.id}>
                  <button
                    type="button"
                    class={opcion}
                    aria-pressed={Object.entries(p.colors).every(([k, v]) => colors[k] === v)}
                    onClick={() => onActualizarTema({ colors: { ...colors, ...p.colors } })}
                  >
                    <span class="flex" aria-hidden="true">
                      {['background', 'primary', 'text', 'muted'].map((k) => (
                        <span
                          key={k}
                          class="border-border -ml-1 h-5 w-5 rounded-full border first:ml-0"
                          style={{ background: p.colors[k] }}
                        />
                      ))}
                    </span>
                    {PALETAS.some((x) => x === p.id)
                      ? t(`editor.theme.palette.${p.id}` as ClaveMensaje)
                      : p.name}
                  </button>
                </li>
              ))}
            </ul>
          </section>
          <section aria-labelledby={`${id}-letras`}>
            <h4 id={`${id}-letras`} class="text-text-muted mb-2 text-xs font-semibold">
              {t('editor.theme.fonts')}
            </h4>
            <ul class="flex flex-col gap-1">
              {temas.font_pairs.map((p) => (
                <li key={p.id}>
                  <button
                    type="button"
                    class={opcion}
                    aria-pressed={fonts.heading === p.heading && fonts.body === p.body}
                    onClick={() =>
                      onActualizarTema({ fonts: { heading: p.heading, body: p.body } })
                    }
                  >
                    {p.heading === p.body
                      ? nombreFuente(p.heading)
                      : `${nombreFuente(p.heading)} + ${nombreFuente(p.body)}`}
                  </button>
                </li>
              ))}
            </ul>
          </section>
        </>
      )}
      <div class="grid grid-cols-2 gap-2">
        {(['heading', 'body'] as const).map((k) => (
          <FieldGroup key={k} label={t(`editor.theme.font.${k}`)} htmlFor={`${id}-${k}`}>
            <Select
              id={`${id}-${k}`}
              size="sm"
              class={`w-full ${TACTIL}`}
              value={fonts[k]}
              onChange={(e) =>
                onActualizarTema({ fonts: { ...fonts, [k]: e.currentTarget.value } })
              }
            >
              {familias.map((f) => (
                <option key={f} value={f}>
                  {nombreFuente(f)}
                </option>
              ))}
            </Select>
          </FieldGroup>
        ))}
      </div>
    </div>
  );
}
