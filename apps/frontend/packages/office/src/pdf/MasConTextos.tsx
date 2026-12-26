/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El menú «Más» de los textos elegidos: unirlos, partirlos, enlazarlos y convertirlos en
 * trazados. Escribiendo en uno solo se parte por el cursor.
 */
import { cx, Dropdown, Icon, MenuItem, MenuSeparator } from '@sytue/ui';
import type { docsT, DocsKey } from '../i18n';
import { BOTON_EN_PAGINA } from './cajaMovil';
import {
  BAJO_LA_BASE,
  cuantos,
  SOBRE_LA_BASE,
  type HacerConTextos,
  type TextoDePagina,
} from './textosDePagina';

/** Tiene más de un renglón. */
const conRenglones = (x: TextoDePagina): boolean =>
  x.alto > (SOBRE_LA_BASE + BAJO_LA_BASE) * x.tamano + x.interlineado / 2;

/** Lo que se puede hacer con esos. */
export function loQueCabe(elegidos: readonly TextoDePagina[]): Set<HacerConTextos> {
  const out = new Set<HacerConTextos>(['trazar']);
  const [uno] = elegidos;
  if (elegidos.length > 1) out.add('unir');
  if (elegidos.length > 1 && elegidos.every((x) => !x.solo_mover)) out.add('enlazar');
  // De un solo renglón no hay por dónde, salvo escribiendo en él.
  if (elegidos.length === 1 && uno && conRenglones(uno)) out.add('partir');
  if (elegidos.some((x) => x.cadena)) out.add('soltar');
  return out;
}

const HACER: [HacerConTextos, DocsKey][] = [
  ['unir', 'pdf.block.join'],
  ['partir', 'pdf.block.split'],
  ['enlazar', 'pdf.block.link'],
  ['soltar', 'pdf.block.unlink'],
];

export function MasConTextos(p: {
  t: ReturnType<typeof docsT>;
  elegidos: readonly TextoDePagina[];
  /** Escribiendo, el texto y dónde está el cursor. */
  escribiendo?: { texto: string; en: number } | undefined;
  quieto: boolean;
  onHacer: (hacer: HacerConTextos) => void;
  onPartirAqui: (en: number) => void;
}) {
  const { t, escribiendo } = p;
  const cabe = loQueCabe(p.elegidos);
  return (
    <Dropdown
      align="start"
      label={t('ribbon.more')}
      trigger={(tp) => (
        <button
          type="button"
          {...tp}
          disabled={p.quieto}
          class={cx(BOTON_EN_PAGINA, 'flex shrink-0 items-center gap-1')}
        >
          {t('ribbon.more')}
          <Icon name="chevronDown" size={12} />
        </button>
      )}
    >
      {(cerrar) => {
        const punto = (clave: DocsKey, puede: boolean, hacer: () => void) => (
          <MenuItem
            key={clave}
            size="sm"
            disabled={!puede}
            onClick={() => {
              cerrar();
              hacer();
            }}
          >
            {t(clave)}
          </MenuItem>
        );
        if (escribiendo) {
          const { texto, en } = escribiendo;
          return punto('pdf.block.splitHere', en > 0 && en < cuantos(texto), () =>
            p.onPartirAqui(en),
          );
        }
        return (
          <>
            {HACER.map(([op, clave]) => punto(clave, cabe.has(op), () => p.onHacer(op)))}
            <MenuSeparator />
            {punto('pdf.block.outline', cabe.has('trazar'), () => p.onHacer('trazar'))}
            <p class="text-text-muted max-w-64 px-2.5 pb-1.5 text-xs">
              {t('pdf.block.outline.hint')}
            </p>
          </>
        );
      }}
    </Dropdown>
  );
}
