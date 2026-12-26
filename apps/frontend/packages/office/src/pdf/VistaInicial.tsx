/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * «Cómo se abre el documento», en el diálogo de las propiedades. Fyne: `apertura.go`.
 */
import { useState } from 'preact/hooks';
import { Checkbox, InlineHelp } from '@sytue/ui';
import type { DocsKey, DocsT } from '../i18n';
import type { Contenido } from './api';
import { CAMPO, Etiquetado } from './camposDeDialogo';
import type { Aplicar } from './Paneles';
import type { VistaInicial } from './comoSeAbre';

const ZOOMS = ['50', '75', '100', '125', '150', '200', '400'];

const DISPOSICIONES: readonly [string, DocsKey][] = [
  ['una', 'pdf.initial.layout.single'],
  ['continua', 'pdf.initial.layout.continuous'],
  ['dos', 'pdf.initial.layout.two'],
  ['dos-continua', 'pdf.initial.layout.twoContinuous'],
  ['dos-portada', 'pdf.initial.layout.cover'],
  ['dos-portada-continua', 'pdf.initial.layout.coverContinuous'],
];

const PANELES: readonly [string, DocsKey][] = [
  ['ninguno', 'pdf.initial.panel.none'],
  ['marcadores', 'pdf.panel.outline'],
  ['miniaturas', 'pdf.panel.pages'],
  ['adjuntos', 'pdf.panel.attachments'],
  ['capas', 'pdf.edit.layers'],
  ['completa', 'pdf.initial.panel.full'],
];

export function FormularioDeVistaInicial({
  t,
  contenido,
  onAplicar,
  trabajando,
}: {
  t: DocsT;
  contenido: Contenido;
  onAplicar: Aplicar;
  trabajando: boolean;
}) {
  const [v, setV] = useState<VistaInicial>(contenido.apertura ?? { pagina: 0 });
  const poner = (con: Partial<VistaInicial>) => setV((ya) => ({ ...ya, ...con }));
  const elegir = (
    rotulo: string,
    campo: 'zoom' | 'disposicion' | 'panel',
    opciones: readonly (readonly [string, string])[],
  ) => (
    <Etiquetado rotulo={rotulo} class="min-w-40 flex-1">
      <select
        value={v[campo] ?? ''}
        onChange={(e) => poner({ [campo]: e.currentTarget.value })}
        class={CAMPO}
      >
        <option value="">{t('pdf.initial.auto')}</option>
        {opciones.map(([id, texto]) => (
          <option key={id} value={id}>
            {texto}
          </option>
        ))}
      </select>
    </Etiquetado>
  );
  const suyo = v.zoom ?? '';
  const zooms = /^\d+$/.test(suyo) && !ZOOMS.includes(suyo) ? [...ZOOMS, suyo] : ZOOMS;
  return (
    <form
      class="border-border mt-3 flex flex-col gap-2 border-t pt-3"
      onSubmit={(e) => {
        e.preventDefault();
        void onAplicar({ op: 'apertura', datos: v }, t('pdf.initial.saved'));
      }}
    >
      <h3 class="text-text-muted text-xs">{t('pdf.initial.title')}</h3>
      {contenido.apertura?.otra_accion && (
        <InlineHelp tone="warning">{t('pdf.initial.other')}</InlineHelp>
      )}
      <div class="flex flex-wrap gap-2">
        <Etiquetado rotulo={t('pdf.outline.pageLabel')} class="w-24">
          <input
            type="number"
            required
            min={1}
            max={contenido.total}
            step={1}
            defaultValue={v.pagina + 1}
            onInput={(e) => poner({ pagina: Number(e.currentTarget.value) - 1 })}
            class={CAMPO}
          />
        </Etiquetado>
        {elegir(t('pdf.ribbon.group.zoom'), 'zoom', [
          ['pagina', t('pdf.zoom.page')],
          ['ancho', t('pdf.zoom.width')],
          ...zooms.map((z) => [z, z === '100' ? t('pdf.initial.actual') : `${z} %`] as const),
        ])}
        {elegir(
          t('pdf.initial.layout'),
          'disposicion',
          DISPOSICIONES.map(([id, clave]) => [id, t(clave)]),
        )}
        {elegir(
          t('pdf.initial.panel'),
          'panel',
          PANELES.map(([id, clave]) => [id, t(clave)]),
        )}
      </div>
      <label class="text-text flex items-center gap-1.5 text-xs">
        <Checkbox
          checked={v.titulo ?? false}
          onChange={(e) => poner({ titulo: e.currentTarget.checked })}
        />
        {t('pdf.initial.showTitle')}
      </label>
      <button
        type="submit"
        disabled={trabajando}
        class="border-border text-text sytue-focus-ring rounded-control self-start border px-2 py-1.5 text-xs disabled:opacity-40"
      >
        {t('pdf.initial.save')}
      </button>
    </form>
  );
}
