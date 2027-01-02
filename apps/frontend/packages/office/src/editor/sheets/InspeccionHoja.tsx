/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La ventana de inspección, al pie de la hoja: lo que valen las celdas que se vigilan, de
 * cualquier hoja, mientras se trabaja en otra parte.
 */
import type { JSX } from 'preact';
import { Button, EmptyState, IconButton } from '@sytue/ui';
import { useT } from '../context';
import { EditorIcon } from '../icons';

export interface CeldaVigilada {
  hoja: number;
  nombreHoja: string;
  ref: string;
  /** El nombre definido que la nombra a ella sola. */
  nombre: string;
  valor: string;
  /** '' si no tiene o si la protección la oculta. */
  formula: string;
  /** En una hoja oculta: se ve lo que vale, pero no se puede ir. */
  oculta: boolean;
}

export function InspeccionHoja(p: {
  celdas: readonly CeldaVigilada[];
  soloLectura: boolean;
  onIr: (x: CeldaVigilada) => void;
  onAnadir: () => void;
  onQuitar: (x: CeldaVigilada) => void;
  onCerrar: () => void;
}): JSX.Element {
  const t = useT();
  const cab = 'text-text-muted px-2 py-1 text-start text-xs font-medium';
  const td = 'max-w-0 truncate px-2 py-0.5';
  return (
    <section
      aria-label={t('sheet.watch')}
      class="border-border bg-surface flex max-h-52 shrink-0 flex-col border-t text-sm"
    >
      <div class="flex items-center gap-2 px-2 py-1">
        <h2 class="text-text m-0 min-w-0 flex-1 truncate text-sm font-semibold">
          {t('sheet.watch')}
        </h2>
        {!p.soloLectura && (
          <Button size="sm" variant="ghost" onClick={p.onAnadir}>
            {t('sheet.watch.add')}
          </Button>
        )}
        <IconButton size="md" label={t('action.close')} onClick={p.onCerrar}>
          <EditorIcon name="close" size="md" />
        </IconButton>
      </div>
      {p.celdas.length === 0 ? (
        <EmptyState compact title={t('sheet.watch.empty')} />
      ) : (
        <div class="min-h-0 overflow-auto">
          <table class="w-full table-fixed border-collapse">
            <thead class="bg-surface sticky top-0">
              <tr>
                <th class={cab}>{t('sheet.hf.sheet')}</th>
                <th class={`${cab} w-20`}>{t('mobile.cell')}</th>
                <th class={`${cab} max-sm:hidden`}>{t('common.name')}</th>
                <th class={cab}>{t('common.value')}</th>
                <th class={`${cab} max-sm:hidden`}>{t('cf.formula')}</th>
                {!p.soloLectura && <th class="w-10 pointer-coarse:w-12" aria-hidden="true" />}
              </tr>
            </thead>
            <tbody>
              {p.celdas.map((x) => (
                <tr key={`${x.hoja}!${x.ref}`} class="border-border hover:bg-bg-subtle border-t">
                  <td class={td}>{x.nombreHoja}</td>
                  <td class={td}>
                    <button
                      type="button"
                      class="text-primary-text sytue-focus-ring disabled:text-text-muted cursor-pointer rounded-sm underline underline-offset-2 disabled:cursor-default disabled:no-underline"
                      disabled={x.oculta}
                      onClick={() => p.onIr(x)}
                    >
                      {x.ref}
                    </button>
                  </td>
                  <td class={`${td} max-sm:hidden`}>{x.nombre}</td>
                  <td class={`${td} text-text font-medium`} title={x.valor}>
                    {x.valor}
                  </td>
                  <td class={`${td} text-text-muted max-sm:hidden`} title={x.formula}>
                    {x.formula}
                  </td>
                  {!p.soloLectura && (
                    <td class="px-1">
                      <IconButton
                        label={t('sheet.watch.remove', { ref: x.ref })}
                        onClick={() => p.onQuitar(x)}
                      >
                        <EditorIcon name="close" size="md" />
                      </IconButton>
                    </td>
                  )}
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </section>
  );
}
