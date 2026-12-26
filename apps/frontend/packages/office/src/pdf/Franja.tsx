/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La franja de lo que está en marcha —leer en voz alta, bajar solo, dibujar el recorte—:
 * qué pasa y con qué se para. Mismo aspecto que las de `PdfApp` (campos, censura).
 */
import type { ComponentChildren } from 'preact';
import { cx, Icon, type IconName } from '@sytue/ui';

export function Franja({
  texto,
  acciones,
  class: cls,
  children,
}: {
  texto: string;
  acciones: { rotulo: string; icono: IconName; onClick: () => void; apagado?: boolean }[];
  class?: string;
  children?: ComponentChildren;
}) {
  return (
    <div
      class={cx(
        'sytue-no-print bg-bg-subtle text-text border-border flex flex-wrap items-center justify-between gap-x-3 gap-y-1 border-b px-4 py-1.5 text-sm',
        cls,
      )}
    >
      <span role="status">{texto}</span>
      <span class="flex flex-wrap items-center gap-1.5">
        {children}
        {acciones.map((a) => (
          <button
            key={a.icono}
            type="button"
            title={a.rotulo}
            aria-label={a.rotulo}
            disabled={a.apagado}
            onClick={a.onClick}
            class="sytue-focus-ring rounded-control hover:bg-selected grid h-8 w-8 place-items-center disabled:opacity-40"
          >
            <Icon name={a.icono} size={16} />
          </button>
        ))}
      </span>
    </div>
  );
}

export function SelectorDeFranja({
  rotulo,
  ayuda,
  valor,
  opciones,
  onValor,
}: {
  rotulo: string;
  ayuda?: string;
  valor: string;
  opciones: (readonly [string, string])[];
  onValor: (v: string) => void;
}) {
  return (
    <select
      aria-label={rotulo}
      title={ayuda ? `${rotulo}. ${ayuda}` : rotulo}
      value={valor}
      onChange={(e) => onValor(e.currentTarget.value)}
      class="border-border bg-surface text-text sytue-focus-ring max-w-40 rounded-md border px-2 py-1 text-xs"
    >
      {opciones.map(([v, texto]) => (
        <option key={v} value={v}>
          {texto}
        </option>
      ))}
    </select>
  );
}
