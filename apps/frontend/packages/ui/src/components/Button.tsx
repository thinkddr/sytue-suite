/**
 * Button — boton canonico. Variantes primary/secondary/ghost/danger; tamaños
 * xs/sm/md/lg; estados icon, loading, disabled. Foco visible, aria-busy en loading.
 * La talla mínima es 24px (`xs`, el suelo de WCAG 2.5.8); de `sm` en adelante, >= 32px.
 * docs/design.md §9.
 */
import type { AnchorHTMLAttributes, ButtonHTMLAttributes, JSX } from 'preact';
import { cx } from '../lib/cx.js';
import { Spinner } from './Spinner.js';

export type ButtonVariant = 'primary' | 'secondary' | 'ghost' | 'danger' | 'danger-ghost';
/** `xs` es el botón del CROMO denso (ribbon, paneles laterales), donde `sm` = 32 px es
 *  demasiado alto y por eso cada panel se hacía el suyo. 24 px es el suelo de WCAG 2.5.8:
 *  no hay ni habrá talla menor. */
export type ButtonSize = 'xs' | 'sm' | 'md' | 'lg';

export interface ButtonProps extends Omit<
  ButtonHTMLAttributes<HTMLButtonElement>,
  'size' | 'icon' | 'loading'
> {
  variant?: ButtonVariant;
  size?: ButtonSize;
  loading?: boolean;
  /** Boton solo-icono (cuadrado); requiere aria-label. */
  iconOnly?: boolean;
  /** Icono al inicio. */
  leadingIcon?: JSX.Element;
  /** Icono al final. */
  trailingIcon?: JSX.Element;
  fullWidth?: boolean;
  /**
   * El rótulo es una FRASE y no un verbo: salta de línea y el botón crece en vez de
   * salirse de la pantalla. Es la excepción a `whitespace-nowrap` (ver `base`), que
   * pide que salte la fila y no el rótulo: eso deja de bastar cuando un solo rótulo
   * mide más que la fila entera de un teléfono. «Vorerst bei den bisherigen E-Mails
   * bleiben», en la puerta de la bóveda de Mail, desbordaba 7 px en 320 (barrido
   * móvil del 2026-11-24); el francés es más largo todavía. El alto de la talla
   * queda como mínimo, así que con una línea el botón mide lo mismo que los demás.
   */
  multilinea?: boolean;
  /**
   * Destino: renderiza un `<a>` con EXACTAMENTE el mismo aspecto.
   *
   * Existe porque «botón que navega» es un control real y frecuente, y sin esto se
   * reinventaba a mano: 14 sitios con 4 recetas distintas, la mayoría anchors con las
   * clases de `variant="secondary"` copiadas y ya divergidas. Copiar clases no copia el
   * anillo de foco doble ni los estados, así que cada copia perdía algo por el camino.
   *
   * Un enlace no es un botón: navega, se puede abrir en otra pestaña y el lector de
   * pantalla lo anuncia como enlace. Por eso se renderiza `<a>` de verdad, no un
   * `<button>` con `onClick={() => location.assign(...)}`.
   */
  href?: string;
  target?: string;
  rel?: string;
  /** Con `href`: el `download` del `<a>` (un instalador en Descargas). */
  download?: boolean | string;
}

const base =
  // `whitespace-nowrap` NO es decoración. Un botón tiene alto fijo (`h-8`…) y un
  // rótulo que salta de línea no cabe en él: se sale por arriba y por abajo. En el
  // ERP, al abrir el formulario lateral la barra de la lista se estrecha y
  // «Exportar CSV» salía en tres líneas e «Importar CSV o facturas» en cuatro, con
  // el texto fuera del botón. Si no hay sitio, que salte la FILA, no el rótulo. La
  // excepción es `multilinea`, que cambia a la vez el alto fijo por uno mínimo.
  //
  // `max-w-full`: y si es UN botón el que no cabe en su caja —no hay fila que saltar—,
  // no se sale de ella: su rótulo acaba en «…» (ver `rotulo` más abajo). En un teléfono,
  // «Nutzungsbedingungen und Datenschutzerklärung…» en la acción de un estado vacío se
  // salía por los DOS lados de la pantalla (va centrada) y el principio no se alcanzaba
  // ni desplazando. No lleva `min-w-0`: en una fila que no envuelve los botones siguen
  // sin encoger, como siempre, y una barra con desplazamiento sigue desplazando.
  // `rounded-control`: 4 px en «Marco» y «Carril», compartidos por toda la suite.
  'inline-flex max-w-full items-center justify-center whitespace-nowrap rounded-control font-semibold ' +
  'transition-colors duration-150 ease-[var(--ease-standard)] select-none ' +
  'focus-visible:outline-none ' +
  // Anillo de foco con hueco (AA): 1px del color de la superficie y 2px de anillo,
  // así se ve sobre cualquier relleno —el azul del primario incluido— y en cualquier
  // tema.
  'sytue-focus-ring-inset';

// bg-border como fondo de pulsación: un paso más marcado que el hover en claro
// y en oscuro (surface-sunken coincide con el hover en tema oscuro y no se ve).
//
// SIN SOMBRA. Los rellenos llevaban `shadow-xs`, que sobre superficies planas y
// hairlines de 1px —el registro del sistema— leía como relieve prestado de otra época:
// un botón sólido con acento propio ya se distingue del fondo sin necesidad de flotar.
// Y fuera el `active:translate-y-px` de la clase base: el empujón físico al pulsar
// afectaba a TODOS los botones de la suite, desplaza el texto un píxel en cada clic y
// el cambio de relleno de `active:` ya da la respuesta táctil. Dos técnicas para decir
// lo mismo, y la que se queda es la que no mueve nada de sitio.
const variants: Record<ButtonVariant, string> = {
  primary:
    'sytue-btn-primary bg-primary text-[var(--sytue-on-primary)] hover:bg-[var(--sytue-primary-hover)] active:bg-[var(--sytue-primary-active)]',
  // CONTORNO, no el relleno primario. Lo fue desde los tres temas del 2026-10-04, y la
  // auditoría del 2026-11-24 lo encontró por todas partes: dos o tres botones del mismo
  // verde azulado juntos (Cancelar/Guardar, Duplicar/Editar, Ordenar/Nuevo/Subir) y la
  // acción principal sin distinguirse. `text` sobre `surface` pasa de 13:1 en los dos
  // temas y `border-strong` es el contorno de control (≥3:1). Su espejo nativo es
  // `ui.Secundario` (apps/fyne/ui/boton.go): se cambian a la vez.
  secondary: 'bg-surface text-text border border-border-strong hover:bg-bg-subtle active:bg-border',
  ghost: 'bg-transparent text-primary-text hover:bg-selected active:bg-selected-active',
  // Blanco y no `on-primary`: aquel es el rótulo del relleno PRIMARIO, y en oscuro es casi
  // negro. Sobre el rojo de peligro daría 3,7:1; el blanco, 5,1:1 en los tres temas.
  danger:
    'sytue-btn-primary bg-danger text-white hover:bg-[var(--sytue-danger-hover)] active:bg-[var(--sytue-danger-active)]',
  // El peligro SIN relleno: la acción destructiva que no debe ser lo primero que se ve
  // —«Eliminar» en cada fila de una tabla, al pie de una hoja—. Tinta de peligro, sin
  // caja en reposo y el velo de peligro con el puntero o apretado; el relleno rojo de
  // `danger` se queda para la confirmación. No existía, y se escribía a mano como
  // `variant="ghost" class="text-danger-text"`, que NO pintaba rojo: `text-primary-text`
  // va detrás en la hoja y le ganaba, así que 22 «Eliminar» salían del color de un
  // enlace. La otra salida era `danger` a secas: dos botones rojos macizos por fila en
  // la tabla de Plataforma. En Fyne es el `Destructivo` de `ui.Boton`, con estos tokens.
  'danger-ghost': 'bg-transparent text-danger-text hover:bg-danger-bg active:bg-danger-bg-active',
};

/**
 * `pointer-coarse:min-h-[max(44px,2.75rem)]` — 44 px con el dedo, y solo con el dedo.
 *
 * Un botón de 32 px se pulsa bien con un ratón y se falla con la yema: la guía de
 * Apple pide 44 y es la vara que se aplicó en el repaso de las doce apps. Pero
 * subirlo también en escritorio rompería la densidad, que es criterio de la casa
 * —sobrio y denso—, así que la talla depende del PUNTERO y no del ancho de la
 * pantalla: un portátil táctil de 15 pulgadas necesita el objetivo grande, y un
 * móvil con teclado y ratón conectados, no.
 *
 * No se hace con un `::after` invisible que agrande solo la zona pulsable. Es lo
 * que suele recomendarse y aquí sería peor: en una fila de acciones con `gap-0.5`,
 * las áreas de dos botones vecinos se solaparían cinco píxeles por lado, y tocar
 * el borde de uno activaría el otro. Un fallo así se diagnostica fatal.
 *
 * `max(44px,2.75rem)` Y NO `min-h-11`, que es lo que había. `11` son 2.75rem, y
 * eso solo mide 44 px con la base de letra en 16, la de la suite. Si la persona la
 * baja a 14 —un ajuste de accesibilidad corriente—, el objetivo queda en 38,5 px,
 * por debajo del mínimo que esta regla existe para garantizar. Justo a quien reduce el
 * tamaño de letra, que suele ser quien más precisión necesita.
 *
 * El `max` conserva la otra mitad: a quien SUBE la base a 20, `2.75rem` son 55 px
 * y se respetan. 44 es un suelo, nunca un techo. Es la misma forma que la regla
 * de los campos de formulario en `styles.css`, y por el mismo motivo.
 */
const sizes: Record<ButtonSize, string> = {
  // El gap va en la TALLA y no en la base: dos utilidades `gap-*` en el mismo elemento
  // se resuelven por el orden de la hoja generada, no por el de la cadena de clases, así
  // que un `gap-1` local no habría ganado de forma fiable al `gap-2` de la base.
  // Suelo de 24 px en px por lo mismo que IconButton `sm`: `h-6` son 1.5rem y bajan
  // de 24 en cuanto baja la base de letra (con 1 rem en 14 px se midió
  // «Apagar»/«Encender» del ERP en 52×21).
  xs: 'h-6 min-h-[24px] gap-1 px-2 text-xs pointer-coarse:min-h-[max(44px,2.75rem)]',
  sm: 'h-8 gap-2 px-3 text-sm pointer-coarse:min-h-[max(44px,2.75rem)]',
  md: 'h-9 gap-2 px-4 text-base pointer-coarse:min-h-[max(44px,2.75rem)]',
  // `lg` LLEVA LA RESERVA COMO LOS DEMÁS. Se había dejado fuera dando por hecho
  // que `h-11` ya eran los 44px del dedo, y solo lo son con la base de letra en
  // 16: cuando la suite tenía 1 rem en 14 px, 2.75rem eran 38,5 (medido en el
  // portal en un teléfono: el CTA principal, 38,5px de alto).
  lg: 'h-11 gap-2 px-5 text-md pointer-coarse:min-h-[max(44px,2.75rem)]',
};

// Los de solo icono necesitan además el ANCHO: un botón alto y estrecho se sigue
// fallando, porque el dedo yerra en los dos ejes.
const iconSizes: Record<ButtonSize, string> = {
  xs: 'h-6 w-6 min-h-[24px] min-w-[24px] p-0 pointer-coarse:min-h-[max(44px,2.75rem)] pointer-coarse:min-w-[max(44px,2.75rem)]',
  sm: 'h-8 w-8 p-0 pointer-coarse:min-h-[max(44px,2.75rem)] pointer-coarse:min-w-[max(44px,2.75rem)]',
  md: 'h-9 w-9 p-0 pointer-coarse:min-h-[max(44px,2.75rem)] pointer-coarse:min-w-[max(44px,2.75rem)]',
  lg: 'h-11 w-11 p-0 pointer-coarse:min-h-[max(44px,2.75rem)] pointer-coarse:min-w-[max(44px,2.75rem)]',
};

// `multilinea`: el rótulo puede saltar de línea, así que el alto fijo de la talla pasa
// a mínimo (`h-9` → `min-h-9`) y hay relleno vertical para la segunda línea. Se
// sustituyen las clases y no se añaden encima: dos utilidades del mismo tipo se
// resuelven por la hoja generada, no por el orden de la cadena (ver `sizes`). Y van
// escritas enteras, no compuestas: Tailwind solo genera las clases que lee en el código.
const baseMultilinea = base.replace('whitespace-nowrap', 'whitespace-normal text-center');
const altoMinimo: Record<ButtonSize, string> = {
  // `xs` ya lleva su suelo en px (`min-h-[24px]`, ver `sizes`): se queda tal cual.
  xs: 'py-1.5',
  sm: 'min-h-8 py-1.5',
  md: 'min-h-9 py-1.5',
  lg: 'min-h-11 py-1.5',
};
const multilineaDe = (size: ButtonSize): string =>
  `${altoMinimo[size]} ${sizes[size].replace(/(^|\s)h-\S+\s*/, '$1')}`;

export function Button({
  variant = 'primary',
  size = 'md',
  loading = false,
  iconOnly = false,
  leadingIcon,
  trailingIcon,
  fullWidth = false,
  multilinea = false,
  disabled,
  type = 'button',
  href,
  class: cls,
  children,
  ...rest
}: ButtonProps): JSX.Element {
  const inerte = disabled || loading;
  const variasLineas = multilinea && !iconOnly;
  // La alineación que traiga quien llama SUSTITUYE al `justify-center` de la casa. Un
  // botón a todo el ancho con el rótulo a un lado y el galón al otro (el selector de
  // vista de Bases) pasa `justify-between`, y no ganaba: va antes que `justify-center`
  // en la hoja, que es quien decide entre dos utilidades de la misma propiedad.
  // `justify-start` sí ganaba —va después—, de pura casualidad alfabética.
  const cimiento = variasLineas ? baseMultilinea : base;
  const alineado = typeof cls === 'string' && /(?:^|\s)justify-/.test(cls);
  const klass = cx(
    alineado ? cimiento.replace(' justify-center', '') : cimiento,
    variants[variant],
    iconOnly ? iconSizes[size] : variasLineas ? multilineaDe(size) : sizes[size],
    // Cargando ≠ deshabilitado: el botón ocupado se atenúa menos y muestra
    // cursor de espera; el deshabilitado real queda al 50 % sin puntero.
    loading ? 'cursor-wait opacity-75' : 'disabled:pointer-events-none disabled:opacity-50',
    fullWidth && 'w-full',
    cls,
  );
  // `iconOnly` es la GEOMETRÍA (cuadrada), que es lo que dice su tipo y lo único
  // para lo que se usa. Antes también descartaba los hijos, y eso dejaba VACÍO a
  // todo el que pasa el icono como contenido en vez de por `leadingIcon`: la X de
  // cada modal de la suite, el botón de enviar de Rooms, el menú móvil y el
  // conmutador de tema del sitio público. Salían con su `aria-label` intacto
  // —así que el teclado y el lector de pantalla funcionaban— y sin nada dibujado,
  // que es justo el fallo que ninguna revisión visual detecta si nunca abre ese
  // modal. Quien no quiera texto, que no lo pase.
  //
  // El rótulo de TEXTO va en su propio `<span>`: `text-overflow` no actúa sobre el texto
  // suelto de un contenedor flex, y sin él un botón más ancho que su caja no podía
  // acabar en «…» (ver `max-w-full` en `base`). Con sitio no cambia nada: el `<span>`
  // mide lo que su texto. Solo el texto a secas —lo que devuelve `t()`—: unos hijos con
  // icono o con varias piezas ya traen su propia maqueta y se dejan como están. El nombre
  // accesible sigue siendo el rótulo entero. En Fyne, `botonRenderer.rotular`.
  const esTexto = typeof children === 'string' || typeof children === 'number';
  const rotulo =
    esTexto && !iconOnly && !variasLineas ? (
      <span class="min-w-0 truncate">{children}</span>
    ) : (
      children
    );
  const inner = (
    <>
      {loading ? <Spinner size={size === 'lg' ? 20 : size === 'xs' ? 12 : 16} /> : leadingIcon}
      {rotulo}
      {!loading && trailingIcon}
    </>
  );

  // Variante ENLACE. Un `<a>` no entiende `disabled`: quitarle el `href` es lo que de
  // verdad lo saca de la navegación y del orden de tabulación, y `aria-disabled` es lo
  // que se lo cuenta al lector de pantalla. Poner `disabled` a secas no haría nada.
  if (href !== undefined) {
    const anchorRest = rest as unknown as Omit<
      AnchorHTMLAttributes<HTMLAnchorElement>,
      'href' | 'role'
    >;
    if (inerte) {
      return (
        <a
          aria-disabled="true"
          aria-busy={loading ? 'true' : undefined}
          class={cx(klass, 'pointer-events-none opacity-50')}
          {...anchorRest}
          role={rest.role}
        >
          {inner}
        </a>
      );
    }
    return (
      <a href={href} aria-busy={loading ? 'true' : undefined} class={klass} {...anchorRest}>
        {inner}
      </a>
    );
  }

  return (
    <button
      type={type}
      class={klass}
      disabled={inerte}
      aria-busy={loading ? 'true' : undefined}
      {...rest}
    >
      {inner}
    </button>
  );
}
