/**
 * FlechasTira — con PUNTERO, la flecha de cada lado de una tira que se desliza y esconde
 * algo por ese lado; corre la tira casi un ancho (`desplazarTira`) y se va al llegar al
 * final. Acompaña a `mascaraScrollX`, que avisa a todos: con ratón no hay gesto de lado
 * —la rueda baja la página— y una pestaña cortada en «F…» bajo el difuminado no decía
 * cómo llegar a lo de detrás. Con el dedo (`pointer-coarse`) no se pinta: se desliza, y
 * un botón en el borde taparía lo que asoma. En Fyne es `ui.flechaTira`.
 *
 * Va JUNTO a la tira, no dentro —se desplazaría con ella y la máscara la borraría—, en un
 * padre con `relative`:
 *
 *   <div class="relative min-w-0">
 *     <div ref={ref} class={cx('overflow-x-auto', mascaraScrollX(antes, queda))} />
 *     <FlechasTira tira={ref} antes={antes} queda={queda} />
 *   </div>
 *
 * Fuera del tabulador y del árbol accesible, como el resto de lo decorativo: con el
 * teclado la tira ya se corre hasta lo enfocado.
 */
import type { JSX, RefObject } from 'preact';
import { cx } from '../lib/cx.js';
import { desplazarTira } from '../lib/scrollX.js';
import { Icon } from './Icon.js';

export interface FlechasTiraProps {
  /** La tira que se desliza: la misma ref de `useScrollRestante`. */
  tira: RefObject<HTMLElement | null>;
  /** Hay contenido escondido a la izquierda. */
  antes: boolean;
  /** Hay contenido escondido a la derecha. */
  queda: boolean;
  /** Fondo de la placa: el de lo que hay detrás de la tira, para que no se vea como un botón aparte. */
  fondo?: string;
}

export function FlechasTira({
  tira,
  antes,
  queda,
  fondo = 'bg-surface',
}: FlechasTiraProps): JSX.Element {
  const flecha = (lado: 'inicio' | 'fin') => (
    <button
      type="button"
      tabIndex={-1}
      aria-hidden="true"
      data-flecha-tira={lado}
      onClick={() => {
        if (tira.current) desplazarTira(tira.current, lado === 'fin' ? 1 : -1);
      }}
      class={cx(
        // 24 px: lo que mide el difuminado, sobre el que se pinta.
        'rounded-control text-text-muted hover:bg-selected hover:text-text absolute top-1/2 z-[1] hidden size-6 -translate-y-1/2 place-items-center transition-colors duration-150 pointer-fine:grid',
        fondo,
        lado === 'inicio' ? 'left-0' : 'right-0',
      )}
    >
      <Icon name={lado === 'inicio' ? 'chevronLeft' : 'chevronRight'} size={16} />
    </button>
  );
  return (
    <>
      {antes && flecha('inicio')}
      {queda && flecha('fin')}
    </>
  );
}
