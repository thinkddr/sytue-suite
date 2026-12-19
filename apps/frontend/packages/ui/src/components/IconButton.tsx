/**
 * IconButton — botón CUADRADO de solo icono para cromo denso: carriles, cabeceras de
 * panel, barras de estado y filas de lista.
 *
 * `Button iconOnly` no baja de `h-8` (32 px) porque su suelo es el objetivo táctil de una
 * acción principal. El cromo del editor necesita 24 y 28, así que cada sitio se escribió
 * la suya: 14 constantes (`RAIL_BTN`, `NAV_BTN`, `ROW_BTN`, `TRASH_BTN`, `ZOOM_BTN`,
 * `ICON_BTN`…) que son la MISMA receta con la talla cambiada, más las copias inline. Y
 * copiar clases no copia el anillo de foco doble ni el estado `aria-pressed`: cada copia
 * perdía algo distinto por el camino, que es como el editor acabó con tres anillos de foco.
 *
 * 24 px es el suelo, no una elección estética: WCAG 2.5.8 (AA) exige un objetivo de al
 * menos 24×24 CSS px. Por eso `sm` es exactamente eso y no hay talla menor.
 *
 * `label` es obligatorio a propósito: un botón sin texto que tampoco tiene nombre
 * accesible es invisible para un lector de pantalla, y en TypeScript un campo opcional
 * es un campo que la mitad de los sitios olvida.
 *
 * docs/design.md §2.3, §4.3.
 */
import type { AnchorHTMLAttributes, ButtonHTMLAttributes, JSX } from 'preact';
import { cx } from '../lib/cx.js';
import { Tooltip } from './Tooltip.js';

/**
 * Las tres tallas del cromo denso (`sm`, `md`, `lg`) y `xl`, la de los mandos SOBRE UNA
 * FOTO (las flechas de un visor): 48 px, que se encuentran de un vistazo sobre cualquier
 * imagen y superan el 44 del dedo sin pedirle nada al puntero.
 */
export type IconButtonSize = 'sm' | 'md' | 'lg' | 'xl';

/**
 * - `default`: sobre superficie clara (paneles, listas).
 * - `danger`: solo tiñe el HOVER; en reposo un botón destructivo no debe gritar.
 * - `header`: sobre la BANDA de cabecera (`bg-header`). Sus velos son los tokens de cromo,
 *   no los de superficie: un `hover:bg-bg-subtle` sobre la banda de tinta pinta un velo
 *   claro y deja el icono a 1,1:1 — el defecto que ya costó una ronda entera de auditoría.
 * - `media`: SOBRE UNA FOTO O UN VÍDEO (las flechas de un visor). Lo de debajo no es del
 *   tema —una foto es blanca o negra en los tres—, así que el botón trae su propio fondo:
 *   un fondo negro al 60 % con el icono en blanco. Sobre el peor caso, una foto blanca, el
 *   fondo queda en gris 102 y el icono a 5,7:1; sobre cualquier otra, más. Los tokens de
 *   superficie no sirven aquí: `surface` es translúcida en el tema traslúcido.
 *   Y un FILETE blanco al 40 %: sobre una foto negra la placa negra se funde con ella
 *   (medido: 1:1 contra la foto) y del botón solo quedaba el glifo; con el filete el borde
 *   queda a 3,7:1 sobre negro, el 3:1 de WCAG 1.4.11.
 * - `subtle`: DENTRO de otro control (el aspa de un `Tag`). El glifo va apagado y solo se
 *   enciende al pasar: un aspa azul en cada chip de una fila de diez pesa más que las
 *   etiquetas. El velo es `border`, porque el chip ya está pintado en `bg-subtle` y un
 *   velo de ese mismo tono no se vería.
 */
export type IconButtonTone = 'default' | 'danger' | 'header' | 'media' | 'subtle';

export interface IconButtonProps extends Omit<
  ButtonHTMLAttributes<HTMLButtonElement>,
  'size' | 'label'
> {
  /** Nombre accesible. Obligatorio: el icono no dice nada a quien no lo ve. */
  label: string;
  size?: IconButtonSize;
  tone?: IconButtonTone;
  /**
   * Estado de conmutador. Emite `aria-pressed` y el relleno de seleccionado — los dos,
   * porque el color por sí solo no comunica estado (WCAG 1.4.1).
   */
  pressed?: boolean;
  /**
   * Muestra el `label` también como ayuda visible (`Tooltip`) al pasar el puntero o al
   * enfocar. Antes era un `title`, que no se ve con el teclado ni con el dedo
   * (WCAG 1.4.13) y aparece tarde y con el estilo del sistema.
   */
  showTitle?: boolean;
  /**
   * Destino: renderiza un `<a>` con el mismo aspecto, igual que `Button` y por lo mismo:
   * lo que navega es un enlace —se abre en otra pestaña y se anuncia como tal—, y sin
   * esto un icono que navega acababa siendo un `Button iconOnly`, con otro radio que los
   * de al lado.
   */
  href?: string;
  /** Con `href`: el nombre con el que el navegador guarda lo enlazado (`<a download>`). */
  download?: string;
  children: JSX.Element | JSX.Element[];
}

/**
 * Las tres tallas del cromo denso, y el mínimo táctil encima.
 *
 * 24 px cumple WCAG 2.5.8 y con un ratón está bien; con la yema de un dedo, no.
 * `pointer-coarse:` sube el objetivo a 44 px —la guía de Apple— SOLO donde el
 * puntero es grueso, para no engordar el cromo del editor en escritorio. Se
 * decide por el puntero y no por el ancho: un portátil táctil grande lo necesita
 * y un móvil con ratón conectado no.
 */
const SIZE: Record<IconButtonSize, string> = {
  // `h-6` son 1.5rem: 24 px con la raíz de 16 de la suite, pero menos en cuanto la
  // base de letra baja (con 1 rem en 14 px eran 21, y así se midió el 2026-09-14 en
  // Notepads: deshacer y rehacer de 21×21). El suelo va en px para que la talla
  // cumpla WCAG 2.5.8 con cualquier raíz.
  sm: 'h-6 w-6 min-h-[24px] min-w-[24px] pointer-coarse:min-h-[max(44px,2.75rem)] pointer-coarse:min-w-[max(44px,2.75rem)]',
  // 28 y 32 px: `h-7` y `h-8` son 1.75rem y 2rem, con la raíz de 16 de la suite
  // (`tema.Rem` en la nativa). Los números de estos comentarios salen de esa raíz:
  // copiarlos de una raíz que ya no es la de la suite es la fosilización que tuvo el
  // esqueleto de la bandeja de Mail con su `h-[83px]`.
  md: 'h-7 w-7 pointer-coarse:min-h-[max(44px,2.75rem)] pointer-coarse:min-w-[max(44px,2.75rem)]', // 28 px
  lg: 'h-8 w-8 pointer-coarse:min-h-[max(44px,2.75rem)] pointer-coarse:min-w-[max(44px,2.75rem)]', // 32 px
  // 48 px con cualquier raíz y con cualquier puntero: pasa ya del suelo táctil.
  xl: 'h-12 w-12 min-h-[48px] min-w-[48px]',
};

const base =
  'inline-flex shrink-0 items-center justify-center rounded-control ' +
  'transition-colors duration-150 ease-[var(--ease-standard)] select-none ' +
  'disabled:pointer-events-none disabled:opacity-40 ' +
  'focus-visible:outline-none ' +
  // El anillo canónico. Aquí iba uno doble porque el latón de entonces solo medía 2,81:1
  // sobre marfil, por debajo del 3:1 que exige WCAG 1.4.11 — y en tema oscuro sí pasa,
  // que es exactamente lo que hace que un fallo así sobreviva a la revisión.
  'sytue-focus-ring';

const TONE: Record<IconButtonTone, string> = {
  default: 'text-primary-text hover:bg-selected hover:text-primary-text',
  danger: 'text-primary-text hover:bg-bg-subtle hover:text-danger-text',
  header: 'text-primary-text hover:bg-chrome-hover active:bg-chrome-active',
  subtle: 'text-text-muted hover:bg-border hover:text-text',
  media:
    'border border-white/40 bg-black/60 text-white hover:border-white/60 hover:bg-black/75 active:bg-black/85',
};

export function IconButton({
  label,
  size = 'md',
  tone = 'default',
  pressed,
  showTitle = true,
  href,
  disabled,
  class: className,
  children,
  ...rest
}: IconButtonProps): JSX.Element {
  const klass = cx(
    base,
    SIZE[size],
    TONE[tone],
    pressed && (tone === 'header' ? 'bg-chrome-active' : 'bg-selected text-text'),
    className,
  );
  const nombre = { 'aria-label': label };
  const conAyuda = (control: JSX.Element): JSX.Element =>
    showTitle ? <Tooltip label={label}>{control}</Tooltip> : control;
  // Variante ENLACE, como la de `Button`: un `<a>` no entiende `disabled`, así que
  // inerte es sin `href` (fuera de la tabulación) y con `aria-disabled`.
  if (href !== undefined) {
    const anchorRest = rest as unknown as Omit<
      AnchorHTMLAttributes<HTMLAnchorElement>,
      'href' | 'role'
    >;
    if (disabled) {
      return conAyuda(
        <a
          aria-disabled="true"
          {...nombre}
          class={cx(klass, 'pointer-events-none opacity-40')}
          {...anchorRest}
          role={rest.role}
        >
          {children}
        </a>,
      );
    }
    return conAyuda(
      <a href={href} {...nombre} class={klass} {...anchorRest}>
        {children}
      </a>,
    );
  }
  return conAyuda(
    <button
      type="button"
      disabled={disabled}
      {...nombre}
      {...(pressed === undefined ? {} : { 'aria-pressed': pressed })}
      class={klass}
      {...rest}
    >
      {children}
    </button>,
  );
}
