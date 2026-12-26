/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las celdas, filas, columnas y el título de una tabla. Va en un diálogo ancho porque en el panel no
 * caben ocho columnas; cada cambio entra en el diseño al momento, así que cerrar no pierde nada.
 */

import { useState } from 'preact/hooks';
import type { JSX } from 'preact';
import { LIMITES, type Tabla, type Textos } from '@sytue/pages-render';
import { Button, Icon, IconButton, Input, Modal } from '@sytue/ui';
import { TACTIL, traductorDe, type ContextoEditor } from '../contexto';

export type PartesTabla = Pick<Tabla, 'caption' | 'header' | 'rows'>;

/** Añade o quita una columna en la cabecera y en todas las filas a la vez, que van a la par. */
export function conColumna(tabla: PartesTabla, quitar: number | null, nueva: Textos): PartesTabla {
  const una = (celdas: Textos[], vacia: Textos) =>
    quitar === null ? [...celdas, vacia] : celdas.filter((_, i) => i !== quitar);
  return {
    ...tabla,
    header: una(tabla.header, nueva),
    rows: tabla.rows.map((f) =>
      una(f, Object.fromEntries(Object.keys(nueva).map((k) => [k, '—']))),
    ),
  };
}

interface EditorTablaProps {
  ctx: ContextoEditor;
  nodo: Tabla;
  onCambiar: (parche: Partial<PartesTabla>, tecleo?: boolean) => void;
}

export function EditorTabla({ ctx, nodo, onCambiar }: EditorTablaProps): JSX.Element {
  const t = traductorDe(ctx.locale);
  const [abierto, setAbierto] = useState(false);
  const { idioma } = ctx;
  const columnas = nodo.header.length;
  const nueva = (texto: string): Textos => ({ [ctx.ir.languages.default]: texto });
  const celda = (valor: Textos, etiqueta: string, poner: (v: Textos) => void) => (
    <Input
      size="sm"
      class={`w-full min-w-28 ${TACTIL}`}
      aria-label={etiqueta}
      value={valor[idioma] ?? ''}
      onInput={(e) => poner({ ...valor, [idioma]: e.currentTarget.value })}
    />
  );

  return (
    <>
      <Button size="sm" variant="secondary" onClick={() => setAbierto(true)}>
        {t('editor.table.edit')}
      </Button>
      <Modal
        open={abierto}
        onClose={() => setAbierto(false)}
        title={t('editor.table.edit')}
        size="xl"
        footer={<Button onClick={() => setAbierto(false)}>{t('editor.done')}</Button>}
      >
        <div class="flex flex-col gap-3">
          <label class="text-text flex flex-col gap-1 text-sm">
            {t('editor.table.caption')}
            <Input
              value={nodo.caption[idioma] ?? ''}
              onInput={(e) =>
                onCambiar({ caption: { ...nodo.caption, [idioma]: e.currentTarget.value } }, true)
              }
            />
          </label>
          <p class="text-text-muted text-sm" role="status">
            {t('editor.table.size', {
              filas: nodo.rows.length,
              max_filas: LIMITES.filasTabla,
              columnas,
              max_columnas: LIMITES.columnasTabla,
            })}
          </p>
          <div class="overflow-x-auto">
            <table class="text-sm">
              <thead>
                <tr>
                  {nodo.header.map((h, c) => (
                    <th key={c} scope="col" class="p-1 align-bottom font-normal">
                      <span class="flex items-center gap-1">
                        {celda(h, t('editor.table.header', { columna: c + 1 }), (v) =>
                          onCambiar({ header: nodo.header.map((x, i) => (i === c ? v : x)) }, true),
                        )}
                        <IconButton
                          size="sm"
                          tone="danger"
                          label={t('editor.table.remove_column', { n: c + 1 })}
                          disabled={columnas === 1}
                          onClick={() => onCambiar(conColumna(nodo, c, {}))}
                        >
                          <Icon name="trash" size={14} />
                        </IconButton>
                      </span>
                    </th>
                  ))}
                </tr>
              </thead>
              <tbody>
                {nodo.rows.map((fila, f) => (
                  <tr key={f}>
                    {fila.map((v, c) => (
                      <td key={c} class="p-1">
                        {celda(v, t('editor.table.cell', { fila: f + 1, columna: c + 1 }), (n) =>
                          onCambiar(
                            {
                              rows: nodo.rows.map((r, i) =>
                                i === f ? r.map((x, j) => (j === c ? n : x)) : r,
                              ),
                            },
                            true,
                          ),
                        )}
                      </td>
                    ))}
                    <td class="p-1">
                      <IconButton
                        size="sm"
                        tone="danger"
                        label={t('editor.table.remove_row', { n: f + 1 })}
                        disabled={nodo.rows.length === 1}
                        onClick={() => onCambiar({ rows: nodo.rows.filter((_, i) => i !== f) })}
                      >
                        <Icon name="trash" size={14} />
                      </IconButton>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
          <div class="flex flex-wrap gap-2">
            <Button
              variant="secondary"
              disabled={nodo.rows.length >= LIMITES.filasTabla}
              onClick={() => onCambiar({ rows: [...nodo.rows, nodo.header.map(() => nueva('—'))] })}
            >
              {t('editor.table.add_row')}
            </Button>
            <Button
              variant="secondary"
              disabled={columnas >= LIMITES.columnasTabla}
              onClick={() =>
                onCambiar(
                  conColumna(nodo, null, nueva(t('editor.table.column', { n: columnas + 1 }))),
                )
              }
            >
              {t('editor.table.add_column')}
            </Button>
          </div>
        </div>
      </Modal>
    </>
  );
}
