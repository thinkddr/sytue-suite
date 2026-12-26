/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La cabeza del panel de comentarios: en qué orden salen y cuáles. Fyne: `ordencomentarios.go`.
 */
import { Checkbox } from '@sytue/ui';
import type { Locale } from '@sytue/i18n';
import type { DocsKey, DocsT } from '../i18n';
import type { AnotacionLeida } from './api';
import {
  abrenHilo,
  agruparComentarios,
  CON_FILTRO,
  dichoEnElHilo,
  ORDENES,
  VISTOS,
  type FiltroDeComentarios,
  type OrdenDeComentarios as Orden,
} from './listaDeComentarios';

/** En qué orden y cuáles se ven. Es del documento abierto: cambiar de panel no lo pierde. */
export interface VistaDeComentarios {
  orden: Orden;
  filtro: FiltroDeComentarios;
}
export const COMO_VIENEN: VistaDeComentarios = { orden: 'pagina', filtro: {} };

const LISTA =
  'border-border bg-surface text-text sytue-focus-ring w-full rounded border px-1.5 py-1 text-xs';

/** Lo elegido que ya no está —se borró su último comentario— no filtra. */
export function filtroQueVale(
  filtro: FiltroDeComentarios,
  opciones: Record<string, [string, string][]>,
): FiltroDeComentarios {
  const vale = { ...filtro };
  for (const campo of CON_FILTRO) {
    if (!opciones[campo]!.some(([clave]) => clave === vale[campo])) delete vale[campo];
  }
  return vale;
}

/** Lo que hay para elegir en cada filtro: solo lo que tiene el documento. */
export function opcionesDeFiltro(
  anots: readonly AnotacionLeida[],
  t: DocsT,
  locale: Locale,
  yo: string,
): Record<(typeof CON_FILTRO)[number], [string, string][]> {
  const de = (campo: Orden, cuales: readonly number[]) =>
    agruparComentarios(anots, cuales, campo, t, locale).map((g): [string, string] => [
      g.clave,
      g.titulo,
    ]);
  const hilos = abrenHilo(anots);
  const vistos = Object.entries(VISTOS).map(([k, clave]): [string, string] => [k, t(clave)]);
  return {
    autor: de('autor', [...hilos, ...[...dichoEnElHilo(anots).values()].flat()]),
    tipo: de('tipo', hilos),
    estado: [...de('estado', hilos), ...(yo ? vistos : [])],
    color: de('color', hilos),
  };
}

export function OrdenDeComentarios({
  t,
  orden,
  onOrden,
  filtro,
  onFiltro,
  opciones,
  visibles,
  total,
}: {
  t: DocsT;
  orden: Orden;
  onOrden: (o: Orden) => void;
  filtro: FiltroDeComentarios;
  onFiltro: (f: FiltroDeComentarios) => void;
  opciones: Record<(typeof CON_FILTRO)[number], [string, string][]>;
  visibles: number;
  total: number;
}) {
  const nombres = Object.fromEntries(ORDENES) as Record<Orden, DocsKey>;
  const elegidos = CON_FILTRO.filter((c) => filtro[c] !== undefined).length;
  return (
    <div class="mb-1.5 flex flex-col gap-1">
      <input
        type="search"
        value={filtro.texto ?? ''}
        onInput={(e) => onFiltro({ ...filtro, texto: e.currentTarget.value })}
        placeholder={t('pdf.comments.filter')}
        aria-label={t('pdf.comments.filter')}
        class="border-border bg-surface text-text sytue-focus-ring rounded border px-2 py-1 text-xs"
      />
      {total > 1 && (
        <>
          <label class="text-text-muted text-2xs flex items-center gap-1.5">
            <span class="shrink-0">{t('list.sort.label')}</span>
            <select
              value={orden}
              onChange={(e) => onOrden(e.currentTarget.value as Orden)}
              class={LISTA}
            >
              {ORDENES.map(([id, clave]) => (
                <option key={id} value={id}>
                  {t(clave)}
                </option>
              ))}
            </select>
          </label>
          <details class="text-2xs">
            <summary class="text-text-muted sytue-focus-ring cursor-pointer rounded pointer-coarse:leading-[max(44px,2.75rem)]">
              {t('pivot.zone.filters')}
              {elegidos > 0 && ` (${elegidos})`}
            </summary>
            <div class="flex flex-col gap-1 pt-1">
              {CON_FILTRO.map((campo) => (
                <label key={campo} class="text-text-muted flex flex-col gap-0.5">
                  {t(nombres[campo])}
                  <select
                    // El que no tiene nombre —«Sin firmar»— tiene la clave vacía.
                    value={filtro[campo] === undefined ? '' : `=${filtro[campo]}`}
                    onChange={(e) => {
                      const { [campo]: _, ...sin } = filtro;
                      const clave = e.currentTarget.value;
                      onFiltro(clave ? { ...sin, [campo]: clave.slice(1) } : sin);
                    }}
                    class={LISTA}
                  >
                    <option value="">{t('list.scope.all')}</option>
                    {opciones[campo].map(([clave, titulo]) => (
                      <option key={clave} value={`=${clave}`}>
                        {titulo}
                      </option>
                    ))}
                  </select>
                </label>
              ))}
            </div>
          </details>
        </>
      )}
      <label class="text-text-muted text-2xs flex items-center gap-1.5">
        <Checkbox
          checked={filtro.soloAbiertos ?? false}
          onChange={(e) =>
            onFiltro({ ...filtro, soloAbiertos: (e.target as HTMLInputElement).checked })
          }
        />
        {t('pdf.comments.onlyOpen')}
      </label>
      {/* Cuántos se están viendo de cuántos hay: sin esto, un filtro que deja
          la lista corta se confunde con un documento con pocos comentarios. */}
      {visibles !== total && (
        <p role="status" class="text-text-subtle text-2xs flex flex-wrap items-center gap-2">
          {t('pdf.comments.showing', { n: String(visibles), total: String(total) })}
          <button
            type="button"
            class="text-primary-text sytue-focus-ring rounded underline"
            onClick={() => onFiltro({})}
          >
            {t('pdf.fields.reset')}
          </button>
        </p>
      )}
    </div>
  );
}
