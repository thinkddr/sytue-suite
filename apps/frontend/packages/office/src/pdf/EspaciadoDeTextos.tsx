/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que separa los renglones, los párrafos, las letras y las palabras de los textos elegidos, y
 * lo anchas que van sus letras. Escribiendo, las letras son las seleccionadas.
 */
import { cx, Popover } from '@sytue/ui';
import { EditorIcon } from '../editor/icons';
import type { docsT, DocsKey } from '../i18n';
import { BOTON_EN_PAGINA, NumeroEnPagina } from './cajaMovil';
import type { Espaciado } from './textosDePagina';

/** Cada casilla, con los límites del motor (`EspaciadoDeTexto.validar`). */
const CASILLAS: { que: keyof Espaciado; clave: DocsKey; min: number; max: number; paso: number }[] =
  [
    { que: 'renglones', clave: 'paragraph.lineHeight', min: 0.5, max: 10, paso: 0.1 },
    { que: 'entre_parrafos', clave: 'pdf.block.spacing.paragraphs', min: 0, max: 1000, paso: 1 },
    { que: 'entre_letras', clave: 'pdf.block.spacing.letters', min: -200, max: 200, paso: 0.1 },
    { que: 'entre_palabras', clave: 'pdf.block.spacing.words', min: -200, max: 200, paso: 0.5 },
    { que: 'ancho_letra', clave: 'pdf.block.spacing.width', min: 10, max: 500, paso: 5 },
  ];

export function EspaciadoDeTextos(p: {
  t: ReturnType<typeof docsT>;
  /** El de ahora; en lo que no va todo igual, sin definir. */
  es: { [k in keyof Espaciado]: number | undefined };
  quieto: boolean;
  onCambiar: (cambio: Espaciado) => void;
}) {
  const { t, es } = p;
  const nombre = t('pdf.block.spacing');
  return (
    <Popover
      label={nombre}
      trigger={(tp) => (
        <button
          type="button"
          {...tp}
          title={nombre}
          aria-label={nombre}
          class={cx(BOTON_EN_PAGINA, 'grid shrink-0 place-items-center')}
        >
          <EditorIcon name="lineHeight" size="md" />
        </button>
      )}
    >
      {/* Es parte de la barra: con el foco aquí, el texto que se escribe no se lo lleva. */}
      <div class="grid gap-2 text-sm" data-opciones-en-pagina>
        {CASILLAS.map(({ que, clave, ...limites }) => (
          <label key={que} class="flex items-center justify-between gap-4">
            {t(clave)}
            <NumeroEnPagina
              {...limites}
              valor={es[que] === undefined ? '' : String(es[que])}
              rotulo={t(clave)}
              quieto={p.quieto}
              onNumero={(v) => v !== es[que] && p.onCambiar({ [que]: v })}
            />
          </label>
        ))}
      </div>
    </Popover>
  );
}
