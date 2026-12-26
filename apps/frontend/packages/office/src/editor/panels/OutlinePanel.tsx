/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Panel «Esquema» (BLUEPRINT.md §6.4): lista de los títulos del lienzo con
 * sangría por nivel, clicable para desplazarse a cada uno. Se refresca al
 * abrirse, en cada transición del guardado a «saved» y cuando el contenido se
 * reemplaza por debajo (adopción remota o restauración de versión).
 *
 * Una sección se pliega (solo aquí: el folio no cambia) y se sube o se baja entera, con sus
 * subtítulos, cambiándola por la hermana de al lado. Mover es un comando (`moveSection`): se
 * guarda, se coedita y se deshace como los demás.
 */
import type { JSX } from 'preact';
import { useCallback, useEffect, useRef, useState } from 'preact/hooks';
import { IconButton } from '@sytue/ui';
import { getEditorRoot } from '../canvas/exec';
import { titulosDe, vecinaDe } from '../canvas/ordenes';
import { EditorIcon } from '../icons';
import type { EditorContext } from '../types';

interface OutlineItem {
  /** Nivel del título: 1..6 (h1..h6). */
  level: number;
  text: string;
  el: HTMLElement;
  /** ¿Tiene títulos por debajo que plegar? */
  hijos: boolean;
  sube: boolean;
  baja: boolean;
}

/** Sangría por nivel (§6.4). */
const INDENT = ['', 'pl-0', 'pl-3', 'pl-6', 'pl-8', 'pl-10', 'pl-12'];

const ROW_BTN =
  'block min-w-0 flex-1 truncate rounded-sm py-1 pr-1 pl-1 text-left text-sm text-text hover:bg-bg-subtle ' +
  'pointer-coarse:min-h-[max(44px,2.75rem)] sytue-focus-ring-inner';

export function OutlinePanel({ ctx }: { ctx: EditorContext }): JSX.Element {
  const t = ctx.t;
  const [items, setItems] = useState<OutlineItem[]>([]);
  const [plegados, setPlegados] = useState<ReadonlySet<HTMLElement>>(new Set());
  const listaRef = useRef<HTMLUListElement>(null);

  const refresh = useCallback((): void => {
    const root = getEditorRoot();
    const els = root === null ? [] : titulosDe(root);
    const nivel = (el: HTMLElement | undefined): number => Number(el?.tagName.charAt(1) ?? 0);
    setItems(
      els.map((el, i) => ({
        level: nivel(el),
        text: (el.textContent ?? '').trim() || t('outline.untitled'),
        el,
        hijos: nivel(els[i + 1]) > nivel(el),
        sube: vecinaDe(el, true) !== null,
        baja: vecinaDe(el, false) !== null,
      })),
    );
  }, [t]);

  // Al abrir y en cada reemplazo del contenido. El setTimeout(0) da margen a
  // que el lienzo registre su root cuando panel y página montan a la vez.
  useEffect(() => {
    const timer = window.setTimeout(refresh, 0);
    return () => window.clearTimeout(timer);
  }, [ctx.contentEpoch, refresh]);

  // En cada transición del guardado a 'saved' (§6.4).
  const prevSaveRef = useRef(ctx.save);
  useEffect(() => {
    const before = prevSaveRef.current;
    prevSaveRef.current = ctx.save;
    if (ctx.save === 'saved' && before !== 'saved') refresh();
  }, [ctx.save, refresh]);

  const goTo = (item: OutlineItem): void => {
    if (!item.el.isConnected) {
      refresh(); // el DOM cambió por debajo: se rehace la lista en vez de saltar a un nodo suelto
      return;
    }
    item.el.scrollIntoView({
      block: 'start',
      behavior: matchMedia('(prefers-reduced-motion: reduce)').matches ? 'auto' : 'smooth',
    });
  };

  const plegar = (el: HTMLElement): void =>
    setPlegados((antes) => {
      const s = new Set(antes);
      if (!s.delete(el)) s.add(el);
      return s;
    });

  const mover = (item: OutlineItem, arriba: boolean): void => {
    const root = getEditorRoot();
    const n = root ? titulosDe(root).indexOf(item.el) : -1;
    if (n < 0) {
      refresh();
      return;
    }
    ctx.exec('moveSection', `${n}:${arriba ? 'up' : 'down'}`);
    refresh();
    // El foco sigue a la sección: subir tres veces son tres pulsaciones, no tres búsquedas.
    window.setTimeout(() => {
      const root2 = getEditorRoot();
      const i = root2 ? titulosDe(root2).indexOf(item.el) : -1;
      const fila = listaRef.current?.querySelector(`[data-n="${i}"]`);
      const botones = [
        ...(fila?.querySelectorAll<HTMLButtonElement>('[data-mover] button:not(:disabled)') ?? []),
      ];
      (botones[arriba ? 0 : botones.length - 1] ?? fila?.querySelector('button'))?.focus();
    }, 0);
  };

  if (items.length === 0) {
    return <p class="text-text-muted p-3 text-sm">{t('outline.empty')}</p>;
  }

  // Lo que queda a la vista: nada por debajo de un título plegado, hasta el siguiente de su nivel.
  const visibles: { item: (typeof items)[number]; n: number }[] = [];
  for (let n = 0, tapa = 7; n < items.length; n++) {
    const item = items[n]!;
    if (item.level > tapa) continue;
    tapa = item.hijos && plegados.has(item.el) ? item.level : 7;
    visibles.push({ item, n });
  }

  return (
    <nav aria-label={t('outline.label')} class="px-1 py-3">
      <ul ref={listaRef} class="flex flex-col gap-px">
        {visibles.map(({ item, n }) => {
          const plegado = plegados.has(item.el);
          return (
            <li
              key={n}
              data-n={n}
              class={`group hover:bg-bg-subtle flex items-center rounded-sm ${INDENT[item.level] ?? ''}`}
            >
              {item.hijos ? (
                <IconButton
                  size="sm"
                  label={t('outline.fold', { name: item.text })}
                  aria-expanded={!plegado}
                  onClick={() => plegar(item.el)}
                >
                  <EditorIcon name={plegado ? 'chevronRight' : 'chevronDown'} size="sm" />
                </IconButton>
              ) : (
                <span aria-hidden="true" class="w-6 shrink-0 pointer-coarse:w-11" />
              )}
              <button
                type="button"
                class={`${ROW_BTN} ${item.level === 1 ? 'font-medium' : ''}`}
                title={item.text}
                onClick={() => goTo(item)}
              >
                {item.text}
              </button>
              {!ctx.soloLectura && (item.sube || item.baja) && (
                // Con ratón asoman al pasar o al llegar con el teclado; con el dedo, siempre.
                <span
                  data-mover
                  class="flex shrink-0 opacity-0 group-focus-within:opacity-100 group-hover:opacity-100 pointer-coarse:opacity-100"
                >
                  <IconButton
                    size="sm"
                    label={`${t('common.moveUp')}: ${item.text}`}
                    disabled={!item.sube}
                    onClick={() => mover(item, true)}
                  >
                    <EditorIcon name="chevronUp" size="sm" />
                  </IconButton>
                  <IconButton
                    size="sm"
                    label={`${t('common.moveDown')}: ${item.text}`}
                    disabled={!item.baja}
                    onClick={() => mover(item, false)}
                  >
                    <EditorIcon name="chevronDown" size="sm" />
                  </IconButton>
                </span>
              )}
            </li>
          );
        })}
      </ul>
    </nav>
  );
}
