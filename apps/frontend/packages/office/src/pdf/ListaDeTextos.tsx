/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El menú de las listas de un texto: su viñeta o su numeración. Fyne: `textoslista.go`.
 */
import { cx, Dropdown, Icon, MenuItem, MenuSeparator } from '@sytue/ui';
import { EditorIcon } from '../editor/icons';
import type { docsT, DocsKey } from '../i18n';
import { BOTON_EN_PAGINA } from './cajaMovil';
import { NUMERACIONES, puntoDeLista, SIN_LISTA, VINETAS } from './listasDeTexto';

/** Cómo se llama cada viñeta, que un lector de pantalla no siempre las distingue. */
const VINETA: Record<(typeof VINETAS)[number], DocsKey> = {
  '•': 'pdf.mark.dot',
  '◦': 'pdf.mark.circle',
  '▪': 'pdf.ending.Square',
  '–': 'pdf.mark.line',
};

export function ListaDeTextos(p: {
  t: ReturnType<typeof docsT>;
  /** La de ahora, o nada si no lo es; sin definir, no van todos igual. */
  es: string | undefined;
  quieto: boolean;
  onLista: (lista: string) => void;
}) {
  const { t, es } = p;
  const nombre = t('pdf.block.list');
  return (
    <Dropdown
      align="start"
      label={nombre}
      trigger={(tp) => (
        <button
          type="button"
          {...tp}
          disabled={p.quieto}
          title={nombre}
          aria-label={nombre}
          // Lo que se escribe conserva el foco, y lo seleccionado.
          onMouseDown={(e) => e.preventDefault()}
          class={cx(
            BOTON_EN_PAGINA,
            'flex shrink-0 items-center gap-0.5',
            es && 'bg-bg-subtle text-accent-text',
          )}
        >
          <EditorIcon name={es && /[.)]$/.test(es) ? 'listNumber' : 'listBullet'} size="md" />
          <Icon name="chevronDown" size={12} />
        </button>
      )}
    >
      {(cerrar) => {
        const opcion = (lista: string, muestra: string, rotulo?: string) => (
          <MenuItem
            key={lista}
            size="sm"
            role="menuitemradio"
            aria-checked={es === (lista === SIN_LISTA ? '' : lista)}
            onClick={() => {
              cerrar();
              p.onLista(lista);
            }}
          >
            {rotulo === undefined ? null : (
              <span class="w-4 text-center" aria-hidden="true">
                {muestra}
              </span>
            )}
            <span class="flex-1">{rotulo ?? muestra}</span>
          </MenuItem>
        );
        return (
          <>
            {opcion(SIN_LISTA, '', t('pdf.block.list.none'))}
            <MenuSeparator />
            {VINETAS.map((v) => opcion(v, v, t(VINETA[v])))}
            <MenuSeparator />
            {NUMERACIONES.map((n) => opcion(n, [1, 2, 3].map((k) => puntoDeLista(n, k)).join(' ')))}
          </>
        );
      }}
    </Dropdown>
  );
}
