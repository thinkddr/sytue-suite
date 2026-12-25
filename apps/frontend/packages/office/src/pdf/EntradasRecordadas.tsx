/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Recordar lo que se escribe en los formularios: encenderlo, ver lo que hay y quitarlo.
 */
import { Checkbox, Icon } from '@sytue/ui';
import { useId, useReducer, useRef } from 'preact/hooks';
import type { DocsT } from '../i18n';
import {
  conNumeros,
  guardarEntradas,
  leerEntradas,
  sinEntrada,
  type Entradas,
} from './entradasDeFormulario';

export function EntradasRecordadas({ t }: { t: DocsT }) {
  const nota = useId();
  const caja = useRef<HTMLDetailsElement>(null);
  const [, redibujar] = useReducer((n: number) => n + 1, 0);
  // Guardar el formulario, o hacerlo en otra pestaña, lo cambia: se lee cada vez.
  const e = leerEntradas();
  const poner = (nuevas: Entradas | null) => {
    guardarEntradas(nuevas);
    redibujar(0);
  };
  const quitar = (texto: string, i: number) => {
    if (e) poner(sinEntrada(e, texto));
    // El botón pulsado se va: el teclado sigue en el de al lado.
    requestAnimationFrame(() => {
      const quedan = caja.current?.querySelectorAll('button');
      (quedan?.[Math.min(i, quedan.length - 1)] ?? caja.current?.querySelector('summary'))?.focus();
    });
  };
  return (
    <div class="flex flex-col gap-1">
      <label class="text-text flex items-center gap-2 text-xs">
        <Checkbox
          checked={e !== null}
          aria-describedby={nota}
          onChange={(ev) => poner(ev.currentTarget.checked ? { numeros: false, lista: [] } : null)}
        />
        {t('pdf.fields.remember')}
      </label>
      <p id={nota} class="text-text-muted text-2xs m-0 ps-6">
        {t('pdf.fields.remember.note')}
      </p>
      {e && (
        <div class="flex flex-col gap-1 ps-6">
          <label class="text-text flex items-center gap-2 text-xs">
            <Checkbox
              checked={e.numeros}
              onChange={(ev) => poner(conNumeros(e, ev.currentTarget.checked))}
            />
            {t('pdf.fields.remember.numbers')}
          </label>
          <details ref={caja} class="border-border rounded-md border">
            <summary class="text-text sytue-focus-ring cursor-pointer rounded-md px-2 py-1.5 text-xs font-medium pointer-coarse:py-0 pointer-coarse:leading-[max(44px,2.75rem)]">
              {t('pdf.fields.remember.list')}
              <span class="text-text-subtle ms-1 tabular-nums">{e.lista.length}</span>
            </summary>
            <ul class="m-0 max-h-48 list-none overflow-auto px-2 pb-2">
              {e.lista.map(({ texto }, i) => (
                <li key={texto} class="flex items-center gap-1">
                  <span class="text-text min-w-0 flex-1 truncate text-xs" title={texto}>
                    {texto}
                  </span>
                  <button
                    type="button"
                    title={t('pdf.stamp.forget', { name: texto })}
                    aria-label={t('pdf.stamp.forget', { name: texto })}
                    onClick={() => quitar(texto, i)}
                    class="sytue-focus-ring text-text-muted hover:text-text grid h-8 w-8 shrink-0 place-items-center rounded-md"
                  >
                    <Icon name="close" size={14} />
                  </button>
                </li>
              ))}
            </ul>
          </details>
        </div>
      )}
    </div>
  );
}
