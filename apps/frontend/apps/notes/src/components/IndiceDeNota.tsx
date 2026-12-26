/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El índice que se abre al leer la hoja de un árbol: un botón por título, el apartado en que
 * se está marcado, y copiar el enlace a uno.
 */
import type { JSX } from 'preact';
import { useEffect, useState } from 'preact/hooks';
import { Icon, IconButton, cx, useLongPress } from '@sytue/ui';
import type { T } from '../i18n/index.js';

export interface EntradaDeIndice {
  /** El `id` del encabezado en la página (`h-<slug>`). */
  id: string;
  nivel: number;
  texto: string;
}

/** Lo que tiene que asomar un título por arriba para contar como «ya se ha llegado». */
const MARGEN = 32;

/** El último título que ha pasado por arriba y, al final de la nota, el último de todos. */
export function apartadoActual(ids: readonly string[]): string | null {
  const titulos = ids.flatMap((id) => document.getElementById(id) ?? []);
  let caja: HTMLElement | null = titulos[0]?.parentElement ?? null;
  while (caja && !/auto|scroll/.test(getComputedStyle(caja).overflowY)) caja = caja.parentElement;
  const marco = caja ?? document.scrollingElement;
  if (!marco) return null;
  if (marco.scrollTop > 0 && marco.scrollTop + marco.clientHeight >= marco.scrollHeight - 2)
    return titulos.at(-1)?.id ?? null;
  const arriba = (caja?.getBoundingClientRect().top ?? 0) + MARGEN;
  return titulos.filter((el) => el.getBoundingClientRect().top <= arriba).at(-1)?.id ?? null;
}

export function IndiceDeNota({
  t,
  encabezados,
  onCopiarEnlace,
}: {
  t: T;
  encabezados: readonly EntradaDeIndice[];
  /** «Copiar enlace a este título»; sin él (cuaderno cifrado) no se ofrece. */
  onCopiarEnlace?: ((slug: string) => void) | undefined;
}): JSX.Element {
  const [actual, setActual] = useState<string | null>(null);
  useEffect(() => {
    let cuadro = 0;
    const mirar = () => {
      cancelAnimationFrame(cuadro);
      cuadro = requestAnimationFrame(() => setActual(apartadoActual(encabezados.map((h) => h.id))));
    };
    mirar();
    // En captura: se desplaza el panel de la nota, no la página, y `scroll` no sube.
    document.addEventListener('scroll', mirar, { capture: true, passive: true });
    window.addEventListener('resize', mirar);
    return () => {
      cancelAnimationFrame(cuadro);
      document.removeEventListener('scroll', mirar, true);
      window.removeEventListener('resize', mirar);
    };
  }, [encabezados]);
  // Con el dedo no hay «encima» que enseñe el botón: se mantiene pulsada la fila.
  const mantener = useLongPress<string>(onCopiarEnlace);
  return (
    <nav class="notes-sheet-outline" aria-label={t('note.outline')}>
      {encabezados.map((h) => {
        const slug = h.id.slice('h-'.length);
        return (
          <div key={h.id} class="group/titulo flex min-w-0 items-center">
            <button
              type="button"
              aria-current={actual === h.id ? 'location' : undefined}
              onPointerDown={(e) => mantener.iniciar(e, slug)}
              onClickCapture={mantener.onClickCapture}
              onContextMenuCapture={mantener.onContextMenuCapture}
              onClick={() =>
                document
                  .getElementById(h.id)
                  ?.scrollIntoView?.({ behavior: 'smooth', block: 'start' })
              }
              style={{ paddingLeft: `${Math.max(0, h.nivel - 1) * 0.75 + 0.375}rem` }}
              class={cx(
                'hover:bg-surface hover:text-text sytue-focus-ring flex min-w-0 flex-1 items-center truncate rounded-sm border-l-2 py-1 pr-2 text-left transition-colors duration-150 pointer-coarse:min-h-[max(44px,2.75rem)] pointer-coarse:select-none',
                actual === h.id
                  ? 'border-primary text-text font-semibold'
                  : 'text-text-muted border-transparent',
              )}
            >
              <span class="truncate">{h.texto}</span>
            </button>
            {onCopiarEnlace ? (
              <IconButton
                size="sm"
                label={`${t('note.copyHeadingLink')}: ${h.texto}`}
                onClick={() => onCopiarEnlace(slug)}
                class="opacity-0 transition-opacity duration-150 group-focus-within/titulo:opacity-100 group-hover/titulo:opacity-100 pointer-coarse:hidden"
              >
                <Icon name="link" size={16} />
              </IconButton>
            ) : null}
          </div>
        );
      })}
    </nav>
  );
}
