/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Edición deliberadamente acotada para teléfonos: contenido, imágenes y enlaces.
 * El diseño completo permanece en el lienzo de escritorio/tableta.
 */

import type { JSX } from 'preact';
import { useEffect } from 'preact/hooks';
import type { Nodo, Seccion } from '@sytue/pages-render';
import { traductorDe, type ContextoEditor } from '../contexto';
import { CampoImagen } from '../paneles/VistaCompartir';
import { EditorTextoRico } from '../propiedades/EditorTextoRico';
import { SelectorEnlace } from '../propiedades/SelectorEnlace';

interface ModoContenidoProps {
  ctx: ContextoEditor;
  /** El bloque al que lleva un aviso: se enseña y recibe el foco. */
  destacado: string | null;
  onActualizar: (id: string, parche: Record<string, unknown>, tecleo?: boolean) => void;
}

function nodosEditables(nodos: Array<Nodo | Seccion>): Nodo[] {
  const salida: Nodo[] = [];
  const visitar = (nodo: Nodo | Seccion) => {
    if (nodo.type !== 'section') salida.push(nodo);
    if (nodo.type === 'section' || nodo.type === 'frame') {
      nodo.children.forEach(visitar);
    }
  };
  nodos.forEach(visitar);
  return salida.filter((nodo) => ['text', 'image', 'button', 'cart_button'].includes(nodo.type));
}

export function ModoContenido({ ctx, destacado, onActualizar }: ModoContenidoProps): JSX.Element {
  const { ir, idioma, paginaId: paginaActivaId } = ctx;
  const t = traductorDe(ctx.locale);
  useEffect(() => {
    if (!destacado) return;
    const li = document.getElementById(`contenido-${destacado}`);
    li?.scrollIntoView({ block: 'center' });
    li?.querySelector<HTMLElement>('textarea, input')?.focus();
  }, [destacado]);
  const pagina = ir.pages.find((candidata) => candidata.id === paginaActivaId) ?? ir.pages[0];
  const nodos = nodosEditables([
    ...(ir.header ? [ir.header] : []),
    ...(pagina?.sections ?? []),
    ...(ir.footer ? [ir.footer] : []),
  ]);

  return (
    <section
      class="bg-bg flex h-full flex-col overflow-y-auto p-4"
      aria-labelledby="modo-contenido-title"
    >
      <div class="mb-4">
        <h2 id="modo-contenido-title" class="text-text text-base font-semibold">
          Modo contenido
        </h2>
        <p class="text-text-muted mt-1 text-sm">
          En el teléfono puedes actualizar textos, imágenes y enlaces. Para cambiar el diseño usa el
          editor en una pantalla grande.
        </p>
      </div>
      <ul class="space-y-3">
        {nodos.map((nodo) => (
          <li key={nodo.id} id={`contenido-${nodo.id}`}>
            <article class="border-border bg-surface rounded-lg border p-3">
              <h3 class="text-text text-sm font-medium">{nodo.name || nodo.type}</h3>
              {nodo.type === 'text' && (
                <EditorTextoRico
                  key={idioma}
                  ctx={ctx}
                  tramos={nodo.content[idioma] ?? []}
                  onCambiar={(tramos, tecleo) =>
                    onActualizar(
                      nodo.id,
                      { content: { ...nodo.content, [idioma]: tramos } },
                      tecleo,
                    )
                  }
                />
              )}
              {nodo.type === 'image' && (
                <>
                  <CampoImagen
                    ctx={ctx}
                    etiqueta={t('editor.files.image')}
                    valor={nodo.src}
                    onCambiar={(src) => src && onActualizar(nodo.id, { src })}
                  />
                  <label class="text-text-muted mt-3 block text-xs font-medium">
                    Texto alternativo ({idioma.toUpperCase()})
                    <input
                      value={nodo.alt[idioma] ?? ''}
                      onInput={(evento) =>
                        onActualizar(
                          nodo.id,
                          { alt: { ...nodo.alt, [idioma]: evento.currentTarget.value } },
                          true,
                        )
                      }
                      class="border-border bg-bg text-text sytue-focus-ring mt-1 block w-full rounded border p-2 text-sm"
                    />
                  </label>
                  <SelectorEnlace
                    ctx={ctx}
                    opcional
                    valor={nodo.link}
                    onCambiar={(link) => onActualizar(nodo.id, { link })}
                  />
                </>
              )}
              {(nodo.type === 'button' || nodo.type === 'cart_button') && (
                <>
                  <label class="text-text-muted mt-3 block text-xs font-medium">
                    Rótulo ({idioma.toUpperCase()})
                    <input
                      value={nodo.label[idioma] ?? ''}
                      onInput={(evento) =>
                        onActualizar(nodo.id, { label: evento.currentTarget.value }, true)
                      }
                      class="border-border bg-bg text-text sytue-focus-ring mt-1 block w-full rounded border p-2 text-sm"
                    />
                  </label>
                  {nodo.type === 'button' && (
                    <SelectorEnlace
                      ctx={ctx}
                      valor={nodo.action}
                      onCambiar={(action) => action && onActualizar(nodo.id, { action })}
                    />
                  )}
                </>
              )}
            </article>
          </li>
        ))}
      </ul>
    </section>
  );
}
