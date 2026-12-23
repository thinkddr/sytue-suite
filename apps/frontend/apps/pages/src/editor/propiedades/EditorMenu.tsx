/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los elementos de un menú: texto, destino y orden. Un solo nivel, que es lo que se publica; los
 * subelementos que ya hubiera se conservan sin tocarlos.
 */

import type { JSX } from 'preact';
import { LIMITES, nuevoId, type ElementoMenu, type Id, type Sitio } from '@sytue/pages-render';
import { Button, EmptyState, Input, Select } from '@sytue/ui';
import { TACTIL, enIdioma, traductorDe, type ContextoEditor } from '../contexto';
import { elementosDePaginas } from '../modelo/operaciones';
import { Orden, mover } from './Orden';
import { SelectorEnlace } from './SelectorEnlace';

interface EditorMenuProps {
  ctx: ContextoEditor;
  items: ElementoMenu[];
  onCambiar: (items: ElementoMenu[], tecleo?: boolean) => void;
}

export function EditorMenu({ ctx, items, onCambiar }: EditorMenuProps): JSX.Element {
  const t = traductorDe(ctx.locale);
  const enMenu = new Set(items.flatMap((it) => ('page' in it.link ? [it.link.page] : [])));
  const libres = ctx.ir.pages.filter((p) => !enMenu.has(p.id));
  const lleno = items.length >= LIMITES.elementosMenu;
  const cambiar = (i: number, parche: Partial<ElementoMenu>, tecleo = false) =>
    onCambiar(
      items.map((it, j) => (j === i ? { ...it, ...parche } : it)),
      tecleo,
    );

  return (
    <div class="flex flex-col gap-2">
      <h4 class="text-text-muted text-xs">{t('editor.menu.title')}</h4>
      {items.length === 0 ? (
        <EmptyState compact headingLevel={4} icon="menu" title={t('editor.menu.empty')} />
      ) : (
        <ol class="flex flex-col gap-2">
          {items.map((it, i) => {
            const nombre = enIdioma(it.label, ctx) || t('editor.menu.new_item');
            return (
              <li key={it.id} class="border-border flex flex-col gap-2 rounded-lg border p-2">
                <div class="flex items-center gap-1">
                  <Input
                    size="sm"
                    class={`min-w-0 flex-1 ${TACTIL}`}
                    aria-label={t('editor.menu.text')}
                    value={it.label[ctx.idioma] ?? ''}
                    onInput={(e) =>
                      cambiar(
                        i,
                        { label: { ...it.label, [ctx.idioma]: e.currentTarget.value } },
                        true,
                      )
                    }
                  />
                  <Orden
                    t={t}
                    nombre={nombre}
                    indice={i}
                    total={items.length}
                    onMover={(d) => onCambiar(mover(items, i, d))}
                    onQuitar={() => onCambiar(items.filter((x) => x.id !== it.id))}
                  />
                </div>
                <SelectorEnlace
                  ctx={ctx}
                  valor={it.link}
                  onCambiar={(link) => link && cambiar(i, { link })}
                />
              </li>
            );
          })}
        </ol>
      )}
      {lleno ? (
        <p class="text-text-muted text-xs">{t('editor.max', { max: LIMITES.elementosMenu })}</p>
      ) : (
        <>
          {libres.length > 0 ? (
            <Select
              size="sm"
              class={`w-full ${TACTIL}`}
              aria-label={t('editor.menu.add_page')}
              value=""
              onChange={(e) => {
                const pagina = libres.find((p) => p.id === e.currentTarget.value);
                if (pagina)
                  onCambiar([...items, ...elementosDePaginas([pagina], ctx.ir.languages.default)]);
              }}
            >
              <option value="">{t('editor.menu.add_page')}</option>
              {libres.map((p) => (
                <option key={p.id} value={p.id}>
                  {enIdioma(p.title, ctx) || p.id}
                </option>
              ))}
            </Select>
          ) : null}
          <Button
            size="sm"
            variant="secondary"
            onClick={() =>
              onCambiar([
                ...items,
                {
                  id: nuevoId(),
                  label: { [ctx.idioma]: t('editor.menu.new_item') },
                  link: { page: ctx.ir.pages[0]?.id ?? '' },
                },
              ])
            }
          >
            {t('editor.menu.add')}
          </Button>
        </>
      )}
    </div>
  );
}

/** El menú principal: el primero de la cabecera, y si no hay, el primero del sitio. */
export function menuPrincipal(ir: Sitio): { id: Id; items: ElementoMenu[] } | null {
  type Con = { type: string; children?: unknown[] };
  const buscar = (nodos: readonly unknown[]): { id: Id; items: ElementoMenu[] } | null => {
    for (const nodo of nodos as (Con | null)[]) {
      if (!nodo) continue;
      if (nodo.type === 'menu') return nodo as unknown as { id: Id; items: ElementoMenu[] };
      const dentro = nodo.children ? buscar(nodo.children) : null;
      if (dentro) return dentro;
    }
    return null;
  };
  return buscar([ir.header, ...ir.pages.flatMap((p) => p.sections), ir.footer]);
}
