/**
 * TopBar — barra superior global (landmark `banner`, 56px, fija). Slots para
 * marca/logo, zona central (busqueda) y acciones de la derecha (app switcher,
 * notificaciones, presencia, cuenta). El cableado de comportamiento vive en
 * @sytue/shell; este es el contenedor visual canonico. docs/design.md §2.
 */
import type { ComponentChildren, JSX, Ref } from 'preact';
import { useRef } from 'preact/hooks';
import { cx } from '../lib/cx.js';
import type { DestinosBarra } from './BarraMovil.js';
import { Tooltip } from './Tooltip.js';

/**
 * La barra ÚNICA del teléfono (<768px): la topbar acoge la barra de la app
 * (`BarraMovil`) y la suite queda tras una sola entrada. Dos caras de la misma barra:
 *
 *   app    [☰ / ‹]  título o centro  [acciones de la app] [selector] [entrada]
 *   suite  [✕]  marca ▾  buscador  [sin conexión] [campana] [cuenta]
 *
 * La entrada es el avatar de la cuenta, en el sitio exacto del de la topbar de siempre:
 * al tocarla la barra despliega la suite y el avatar se queda donde estaba, así que el
 * segundo toque abre la cuenta. ✕ (o Esc) vuelve a la cara de la app. En ≥768px estas
 * piezas no se pintan y la barra es la de siempre.
 */
export interface TopBarMovil {
  /** Lo que se lee sin título de la app: el nombre de marca del producto («Mail»). */
  titulo: string;
  /**
   * La marca del producto, en el sitio del ☰ cuando la app no tiene menú (ver abajo).
   */
  marca?: ComponentChildren;
  /** El contenido de la entrada a la suite (el avatar de la cuenta, `xs`). */
  entrada: ComponentChildren;
  /**
   * El selector de apps, A LA VISTA en la cara de la app (decisión del dueño,
   * 2026-11-08): plegado tras la entrada, cambiar de app en el teléfono costaba dos
   * toques y nadie lo encontraba. Va justo antes de la entrada.
   */
  selector?: ComponentChildren;
  /**
   * Avisos sin leer con la barra plegada (la campana no se ve): pinta el punto de la
   * entrada, el mismo de la campana, y se añade a su nombre.
   */
  aviso?: { texto: string };
  /**
   * Una pieza de la suite que no se pliega: el estado sin conexión en pequeño, que hay
   * que poder leer yendo por la calle. Va entre las acciones de la app y la entrada.
   */
  estado?: ComponentChildren;
  /** Recibe los huecos donde la app porta su barra (null al desmontar). */
  alDestinos: (d: DestinosBarra | null) => void;
}

export interface TopBarProps {
  /** Marca/logo a la izquierda. */
  brand?: ComponentChildren;
  /** Zona central (p.ej. busqueda global). */
  center?: ComponentChildren;
  /** Acciones a la derecha (app switcher, notificaciones, cuenta). */
  actions?: ComponentChildren;
  /**
   * Pinta la zona de marca como CABECERA DEL CARRIL: del color del menú lateral y, desde
   * 768 px, con su mismo ancho, así que el carril se lee de arriba abajo sin mover la
   * barra de sitio. En una app sin menú lateral queda como esquina de marca. La pide la
   * shell de la suite; el sitio público y las barras sin sesión no la llevan.
   */
  rail?: boolean;
  /** La barra única del teléfono (ver `TopBarMovil`). Sin ella, la de siempre. */
  movil?: TopBarMovil;
  class?: string;
}

export function TopBar({
  brand,
  center,
  actions,
  rail,
  movil,
  class: cls,
}: TopBarProps): JSX.Element {
  const hayMovil = movil !== undefined;
  const headerRef = useRef<HTMLElement>(null);
  // Al escribir en el buscador en móvil (<768px), el campo ocupa la fila entera
  // apartando la marca y las acciones; al salir o pulsar Tab vuelven de inmediato.
  const marcarBusqueda = (si: boolean): void => {
    const h = headerRef.current;
    if (!h) return;
    if (si) h.setAttribute('data-buscando', '');
    else h.removeAttribute('data-buscando');
  };
  const apartable = hayMovil ? 'max-md:in-data-[buscando]:hidden' : undefined;

  return (
    <header
      ref={headerRef}
      role="banner"
      class={cx(
        'sytue-topbar sytue-glass-surface bg-topbar text-topbar-fg shadow-[inset_0_-1px_0_var(--color-border)]',
        'sticky top-0 flex items-center gap-3 px-4 lg:px-6',
        rail && 'sytue-topbar-carril',
        hayMovil && 'max-md:gap-2',
        cls,
      )}
      style={{ height: 'var(--spacing-topbar)', zIndex: 'var(--z-topbar)' }}
      data-barra-unica={hayMovil ? '' : undefined}
    >
      {brand && rail ? (
        <div
          class={cx(
            '-ms-4 flex shrink-0 self-stretch md:w-[var(--spacing-sidebar)] lg:-ms-6',
            apartable,
            hayMovil && 'max-md:ms-0 max-md:[&>div]:px-1',
          )}
        >
          <div class="sytue-esquina-marca bg-sidebar text-sidebar-fg flex w-full items-center gap-2 ps-4 pe-3">
            {brand}
          </div>
        </div>
      ) : brand ? (
        <div class={cx('flex shrink-0 items-center gap-2', apartable)}>{brand}</div>
      ) : null}
      {center ? (
        <div
          class="flex min-w-0 flex-1 justify-center"
          {...(hayMovil
            ? {
                onFocusIn: () => marcarBusqueda(true),
                onFocusOut: (e: FocusEvent) => {
                  const dentro = e.currentTarget as HTMLElement;
                  if (!dentro.contains(e.relatedTarget as Node | null)) marcarBusqueda(false);
                },
                onKeyDown: (e: KeyboardEvent) => {
                  if (e.key === 'Tab') marcarBusqueda(false);
                },
              }
            : {})}
        >
          <div class="flex w-full max-w-[30rem] justify-center">{center}</div>
        </div>
      ) : (
        <div class="flex-1" />
      )}
      {actions ? (
        <div class={cx('flex shrink-0 items-center gap-1', apartable)}>{actions}</div>
      ) : null}
    </header>
  );
}

/** Boton de cromo de la topbar (icon-only, hit area >= 36px). */
export interface TopBarButtonProps extends Omit<
  JSX.HTMLAttributes<HTMLButtonElement>,
  'icon' | 'ref'
> {
  label: string;
  /** Punto/badge superpuesto (p.ej. notificaciones sin leer). */
  indicator?: boolean;
  /** El botón, para devolverle el foco (`ref` no llega a un componente de función). */
  botonRef?: Ref<HTMLButtonElement>;
}

export function TopBarButton({
  label,
  indicator,
  class: cls,
  children,
  botonRef,
  ...rest
}: TopBarButtonProps): JSX.Element {
  // Ayuda visible debajo (la barra está arriba del todo) en vez de `title`, que no se
  // ve con el teclado ni con el dedo.
  return (
    <Tooltip label={label} placement="bottom">
      <button
        {...(botonRef ? { ref: botonRef } : {})}
        type="button"
        aria-label={label}
        class={cx(
          'text-topbar-fg rounded-control relative inline-flex h-9 w-9 items-center justify-center',
          // CON EL DEDO, 44px. La escala de botones ya reserva ese mínimo para
          // puntero grueso, pero este control está escrito a mano y se quedaba en
          // los 31,5px de `h-9`: medido en un teléfono, 32×32 en las once apps.
          'pointer-coarse:min-h-[max(44px,2.75rem)] pointer-coarse:min-w-[max(44px,2.75rem)]',
          // Velo blanco del propio cromo: un gris fijo se vería como un parche sobre
          // la barra de tinta.
          'hover:bg-chrome-hover active:bg-chrome-active transition-colors duration-150',
          // Anillo del cromo, como los items de la sidebar: blanco, porque el azul
          // global no contrasta sobre la tinta (WCAG AA).
          'sytue-focus-ring-chrome focus-visible:outline-none',
          cls,
        )}
        {...rest}
      >
        {children}
        {indicator ? (
          // Sobre la barra clara, un hueco del color de la barra lo separa del icono. Sobre
          // la barra de COLOR (`.sytue-topbar-carril`) el rojo de peligro no llega a 3:1
          // —y con el color de Mail es rojo sobre rojo—: ahí `sytue-aro-carril` le pone el
          // aro del texto del carril, como a las muestras de color (tokens/appearance.css).
          <span
            class="sytue-aro-carril bg-danger absolute top-2 right-2 h-2 w-2 rounded-full ring-2 ring-[var(--sytue-topbar-bg)]"
            aria-hidden="true"
          />
        ) : null}
      </button>
    </Tooltip>
  );
}
