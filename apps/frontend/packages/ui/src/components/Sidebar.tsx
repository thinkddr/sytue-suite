/**
 * Sidebar — navegacion de secciones de la app actual. Colapsable (260 -> 64px).
 * Es el CARRIL: del color elegido de arriba abajo, con texto claro; el ítem activo lleva un
 * velo blanco y la barra ámbar de «estás aquí». Lo que vive dentro toma los tokens
 * del carril por la regla de `bg-sidebar` en tokens/appearance.css.
 * nav + aria-current="page", navegable por teclado. docs/design.md §1.0.1 / §2 / §9.
 */
import { toChildArray, type ComponentChildren, type JSX } from 'preact';
import { useState } from 'preact/hooks';
import { useT } from '@sytue/i18n/preact';
import { cx } from '../lib/cx.js';
import { Badge } from './Badge.js';
import { Icon } from './Icon.js';
import { Tooltip } from './Tooltip.js';

export interface SidebarProps {
  /** Identifica el panel de navegación, también al acotar gestos a este carril. */
  id?: string;
  /** Cabecera (p.ej. logo de la app o selector de workspace). */
  header?: ComponentChildren;
  /** Pie (p.ej. ayuda, version). */
  footer?: ComponentChildren;
  collapsed?: boolean;
  children: ComponentChildren;
  class?: string;
}

export function Sidebar({
  id,
  header,
  footer,
  collapsed = false,
  children,
  class: cls,
}: SidebarProps): JSX.Element {
  const t = useT();
  return (
    <nav
      id={id}
      aria-label={t('ui.mainNav')}
      data-collapsed={collapsed ? 'true' : 'false'}
      class={cx(
        // shrink-0 fija el ancho de token; overflow-hidden evita que el contenido
        // se derrame por los lados durante el colapso (nada de recortes laterales).
        // `sytue-no-print`: al imprimir, el carril de navegación no es contenido.
        // Sin filete a la derecha: el carril es de color y ya se separa del contenido.
        'sytue-no-print bg-sidebar text-sidebar-fg flex h-full shrink-0 flex-col overflow-hidden',
        'transition-[width] duration-150 ease-[var(--ease-standard)]',
        cls,
      )}
      // Aquí se fijaba el primario al escalón 600 para todo lo de dentro, de cuando el
      // menú y el botón principal eran la misma tinta. Con el relleno primario claro del
      // tema oscuro dejaba «Redactar» con rótulo oscuro sobre el 600 (4,1:1): el botón
      // de la cabecera sigue ahora al primario del tema, como fuera del menú.
      style={{
        width: collapsed ? 'var(--spacing-sidebar-collapsed)' : 'var(--spacing-sidebar)',
      }}
    >
      {/* Un botón en la cabecera lleva el aro BLANCO del cromo, como
          `.sytue-focus-ring-chrome`. Solo el HIJO DIRECTO con aro de botón, y no el
          contenedor: la variable se hereda, y Rooms mete aquí su menú de presencia, que se
          abre dentro y es superficie clara. «Crear evento», «Redactar» y «Nuevo contacto»
          ya no van aquí: crear es el «+» flotante (BotonFlotante.tsx), en todos los anchos. */}
      {header ? (
        <div class="px-4 py-3 [&>.sytue-focus-ring-inset]:[--sytue-focus-ring:var(--sytue-chrome-focus)]">
          {header}
        </div>
      ) : null}
      {/* min-h-0 permite que este panel desplace en vez de empujar la sidebar. */}
      {/* `px-4`, el mismo canalón que la topbar y que los contenedores de
          página. En el teléfono esta barra ES el cajón, pegado al borde de la
          pantalla, así que su relleno es todo el aire entre el primer elemento y
          el cristal; alineados, la primera letra de «Redactar» cae bajo la marca
          de arriba en vez de medio centímetro a su izquierda.

          Con `px-2` eran 7px reales —cuando 1 rem eran 14 px; hoy serían 8— y el
          barrido lo sacó en SEIS apps a la vez, todas con la misma medida porque
          todas montan este componente: «Redactar», «Mi unidad», «Nuevo
          contacto», «Hilos», «Buscar notas» y «Plataforma». */}
      {/* `relative`: es un panel que desplaza, y lo que lleva dentro se ancla a él y no
          al documento (ver la nota del `main` de AdminShell). */}
      {/* `overflow-x-hidden`: el lateral solo desplaza en vertical. Con `overflow-y-auto`
          a secas el eje x pasa a `auto` (CSS no deja `visible` frente a un eje que
          desplaza), y una dirección o un rótulo sin `min-w-0` abría una barra horizontal. */}
      <div
        data-sidebar-scroll
        class="relative min-h-0 flex-1 overflow-x-hidden overflow-y-auto px-4 py-2"
      >
        {children}
      </div>
      {/* `empty:hidden`: el pie de Calendar y Contacts es `<ImportData>`, que no pinta nada
          si la organización no ha conectado ningún origen. `footer` es un elemento igual,
          y sin esto quedaba un filete con 15 px de nada debajo (medido el 2026-09-28). */}
      {/* `max-h-[60%] overflow-y-auto`: el pie vive FUERA de la zona que desplaza y el
          carril entero recorta (`overflow-hidden`), así que en una ventana baja el botón
          «Trae tus datos» quedaba cortado y no había manera de llegar a él — −30px POR
          ABAJO (inalcanzable) en Galaxy S24 landscape (780×360), barrido móvil del
          2026-11-03, en Calendar y Contacts. Con el tope al 60 % del carril el pie
          desplaza por dentro cuando no cabe, y lo suyo sigue siendo pulsable; en una
          ventana normal no cabe a propósito y no cambia nada. */}
      {footer ? (
        <div class="sytue-sidebar-footer border-chrome-border max-h-[60%] min-h-0 overflow-x-hidden overflow-y-auto border-t px-4 py-2 empty:hidden">
          {footer}
        </div>
      ) : null}
    </nav>
  );
}

export interface SidebarSectionProps {
  title?: string;
  collapsed?: boolean;
  /**
   * Acciones del encabezado (`SidebarAction`), a la derecha del rótulo:
   * «gestionar carpetas», «nuevo cuaderno», «suscribirse»… Antes cada app las
   * pintaba como un item más de la lista, y se leían como una carpeta más.
   */
  actions?: ComponentChildren;
  /** El rótulo pliega y despliega la sección (chevron, como las categorías de Rooms). */
  collapsible?: boolean;
  /** Solo con `collapsible`: cómo arranca. Ajustes y similares, plegados. */
  defaultOpen?: boolean;
  children: ComponentChildren;
}

export function SidebarSection({
  title,
  collapsed,
  actions,
  collapsible = false,
  defaultOpen = true,
  children,
}: SidebarSectionProps): JSX.Element {
  const [open, setOpen] = useState(defaultOpen);
  const visible = !collapsible || open;
  return (
    <div class="mb-4">
      {title && !collapsed ? (
        // Encabezado de grupo (rol `overline`): mayusculas, tracking y peso del
        // sistema; alineado a la izquierda con el icono de los items. Las acciones
        // van a la derecha en la misma línea, con las medidas que ya usa Calendar.
        <div class="flex items-center justify-between gap-2 pt-1 pr-1 pb-1.5 pl-[var(--sytue-nav-pad)]">
          {collapsible ? (
            <button
              type="button"
              aria-expanded={open}
              // ESTE BOTÓN SOLO PLIEGA Y DESPLIEGA, así que en móvil NO debe
              // cerrar el cajón de navegación. Sin la marca lo cerraba: el
              // delegador de AppShell cierra al pulsar cualquier `button` de
              // dentro, y este es uno. El resultado era que desplegar un grupo
              // —para ver qué hay— hacía desaparecer la barra entera, y había
              // que volver a abrirla para llegar a lo que se acababa de
              // desplegar.
              //
              // Va en el componente compartido y no en cada app: el grupo
              // plegable es de aquí, así que lo heredan las once superficies de
              // una vez. Cerrar al ELEGIR algo se conserva intacto: eso lo
              // deciden los `SidebarItem`, que no llevan esta marca.
              data-mantiene-nav
              onClick={() => setOpen((v) => !v)}
              class={cx(
                // `min-h-[24px] -my-[5px]`: el rótulo solo mide su línea, 14 px, y es un
                // botón (el «Ajustes» de Mail medía 69×14 en producción, 2026-09-21).
                // Crece a los 24 de WCAG 2.5.8 y devuelve los 10 px con el margen, así
                // que la cabecera de la sección mide lo mismo que antes.
                'sytue-overline text-sidebar-fg-muted hover:text-sidebar-fg -my-[5px] -ml-1 inline-flex min-h-[24px] min-w-0 items-center gap-1 rounded-sm pl-1 transition-colors pointer-coarse:-my-[15px] pointer-coarse:min-h-[max(44px,2.75rem)]',
                'sytue-focus-ring-chrome focus-visible:outline-none',
              )}
            >
              <Icon
                name="chevronDown"
                size={14}
                class={cx('shrink-0 transition-transform duration-150', !open && '-rotate-90')}
              />
              <span class="truncate">{title}</span>
            </button>
          ) : (
            <p class="sytue-overline text-sidebar-fg-muted min-w-0 truncate">{title}</p>
          )}
          {actions ? <div class="flex shrink-0 items-center gap-0.5">{actions}</div> : null}
        </div>
      ) : null}
      {visible ? <ul class="flex flex-col gap-0.5">{children}</ul> : null}
    </div>
  );
}

export interface SidebarItemProps {
  href?: string;
  icon?: JSX.Element;
  label: string;
  active?: boolean;
  /**
   * Solo con `active`: `false` lo marca a la vista sin `aria-current="page"`. Para la
   * fila que REPITE otra que ya lo lleva (la Entrada de Sytue dentro de «Todos los
   * buzones de entrada», que es la misma de «Carpetas»): dos «página actual» en el
   * mismo menú confunden al lector de pantalla.
   */
  ariaCurrent?: boolean;
  /** Conteo (no leidos). Texto si no es exacto («50+»). */
  count?: number | string;
  /** Lo que cuenta, para el lector de pantalla, si no son no leídos («3 mensajes»). */
  countLabel?: string;
  collapsed?: boolean;
  /** Sección aún no implementada: visible pero no seleccionable. */
  disabled?: boolean;
  onClick?: (e: MouseEvent) => void;
  /**
   * Acción propia del item, a la derecha y alineada con la del encabezado de
   * sección (refrescar la carpeta que se está viendo, por ejemplo).
   *
   * Va HERMANA del enlace y no dentro: un botón dentro de otro botón es marcado
   * inválido, y el navegador lo desanida por su cuenta dejando el segundo fuera
   * del sitio donde se escribió.
   */
  action?: JSX.Element;
  /**
   * Convierte el item en una rama que se despliega: `aria-expanded`, el chevron al
   * final (después del contador) y, abierta, sus `children` debajo, sangrados hasta
   * el rótulo. Es la fila de Apple Mail con su triángulo: «Todos los buzones de
   * entrada» con la Entrada de cada cuenta, o una cuenta con sus carpetas.
   * `undefined`: un item de los de siempre. Pulsarlo solo pliega y despliega, así
   * que no cierra el cajón en móvil (`data-mantiene-nav`, como el rótulo de
   * `SidebarSection`).
   */
  expanded?: boolean;
  /**
   * Solo con `expanded`: el triángulo va APARTE, como en Apple Mail. Pulsar la fila
   * hace `onClick` —abrir «Todos los buzones de entrada»— y es un destino como
   * cualquier otro (marca `active`, cierra el cajón); el chevron es un botón hermano,
   * en la columna de `action`, con `aria-expanded` y `toggleLabel` por nombre, que
   * pliega y despliega sin cerrar el cajón. Sin él, la fila entera pliega.
   */
  onToggle?: () => void;
  /** Nombre accesible del triángulo de `onToggle`; distinto del de la fila. */
  toggleLabel?: string;
  /** Solo con `expanded`: los items que cuelgan de este, que se pintan si está abierto. */
  children?: ComponentChildren;
  /**
   * Solo con `expanded`: lo que cuelga va con `ml-3` en vez de `ml-7`. Es la cuenta de
   * correo externa con sus carpetas: en el cajón del teléfono la sangría hasta el
   * rótulo se comía el ancho del rótulo y del contador, y la rama ya se distingue por
   * su icono y su chevron.
   */
  compactChildren?: boolean;
  /**
   * El rótulo en UNA línea y, si no cabe, con los puntos suspensivos EN MEDIO,
   * conservando entero el final desde la última «@»: una dirección de correo partida
   * en dos líneas o cortada por el dominio («…@outlook.co») ya no dice de qué cuenta
   * es. Sin «@», `truncate` de siempre. El rótulo entero sigue en el `title` y en el
   * nombre accesible. Es `RecorteEnMedio` de `ui.FilaLateral` en Fyne.
   */
  middleTruncate?: boolean;
}

export function SidebarItem({
  href,
  icon,
  label,
  active,
  ariaCurrent = true,
  count,
  countLabel,
  collapsed,
  disabled = false,
  onClick,
  action,
  expanded,
  onToggle,
  toggleLabel,
  children,
  compactChildren = false,
  middleTruncate = false,
}: SidebarItemProps): JSX.Element {
  // Con `onToggle` la fila es un destino y el triángulo, su propio botón.
  const toggle = expanded !== undefined && onToggle !== undefined && !collapsed;
  const branch = expanded !== undefined && !onToggle;
  // Lo que cuelga, solo si de verdad hay algo: un `[]` de un `map` vacío (una cuenta
  // sin carpetas) dejaba un grupo vacío con su margen.
  const hijos = expanded && !collapsed ? toChildArray(children) : [];
  const content = (
    <>
      {icon ? <span class="grid h-5 w-5 shrink-0 place-items-center">{icon}</span> : null}
      {/* Hasta DOS líneas y después puntos suspensivos, no una: con `truncate` se
          cortaban rótulos fijos de la suite en cuanto el idioma alarga un poco —
          «Buzones compartidos y delegación» de Mail, en alemán, estonio, finés,
          húngaro, irlandés, letón, polaco, búlgaro y griego; «Certificado de firma
          del correo» en cinco más (medido en el frontal a los 260 px del menú,
          2026-09-22)—. `min-w-0` sigue siendo imprescindible: sin él el rótulo
          empuja el icono y el contador fuera del menú. */}
      {!collapsed ? <ItemLabel label={label} middle={middleTruncate} /> : null}
      {!collapsed && count ? (
        <Badge count>
          {countLabel ? (
            <>
              <span aria-hidden="true">{count}</span>
              <span class="sr-only">{countLabel}</span>
            </>
          ) : (
            count
          )}
        </Badge>
      ) : null}
      {/* El chevron de la rama: el mismo `-rotate-90` del rótulo plegable de la
          sección, para que «abierto» se lea igual en todo el carril. */}
      {!collapsed && branch ? (
        <Icon
          name="chevronDown"
          size={14}
          class={cx('shrink-0 transition-transform duration-150', !expanded && '-rotate-90')}
        />
      ) : null}
    </>
  );
  const className = cx(
    // Radio, relleno y barra de señal son tokens de FORMA: píldora sin barra en «Marco»,
    // radio 9 con la barra ámbar en «Carril» (theme.css, «Tokens de forma»).
    // El PESO va en cada estado y no aquí: el del ítem activo es un token de forma, y dos
    // utilidades de `font-weight` en el mismo elemento se resolverían por el orden de la hoja.
    'rounded-nav relative flex items-center gap-2 px-[var(--sytue-nav-pad)] py-2 text-base marco:max-md:rounded-full pointer-coarse:min-h-[max(44px,2.75rem)]',
    'transition-colors duration-150 focus-visible:outline-none',
    // El anillo del CROMO, no el global: sobre el carril el primario de foco no se
    // ve, y ahí el token es blanco.
    'sytue-focus-ring-chrome',
    collapsed && 'justify-center',
    // Con acción, el relleno derecho deja su hueco: si no, un rótulo largo pasa
    // por debajo del botón y el contador queda tapado. El triángulo aparte, igual.
    (action || toggle) && !collapsed && 'pr-9 pointer-coarse:pr-12',
    disabled
      ? 'cursor-not-allowed font-medium opacity-50'
      : active
        ? // La barra ámbar de 3px del item activo (docs/design.md §3.2): el velo blanco
          // solo se distingue del carril por un paso de tono, y la barra es lo que dice
          // «estás aquí» de un vistazo.
          // En «Marco» no hay barra: «estás aquí» lo dicen el velo y la NEGRITA
          // (`--sytue-nav-active-weight`: 650 en Marco, 500 en Carril).
          'sytue-nav-current bg-sidebar-active text-sidebar-active-fg [font-weight:var(--sytue-nav-active-weight)] before:bg-indicator before:absolute before:top-2 before:bottom-2 before:left-0 before:w-[var(--sytue-nav-indicator)] before:rounded-full before:content-[""]'
        : // En reposo, atenuado: sobre el carril todo es blanco, y si los ítems fueran
          // tan blancos como el activo, a este solo lo delataría el velo.
          'text-sidebar-fg-muted hover:bg-sidebar-hover hover:text-sidebar-fg active:bg-sidebar-active/60 font-medium',
  );
  // Solo el rótulo. Aquí se añadía « (próximamente)» a los desactivados, en castellano
  // para los 26 idiomas; que no se puede pulsar ya lo dicen `aria-disabled` y la opacidad.
  // Plegado, el rótulo no se ve: lo dice una ayuda visible a la derecha, que también
  // sale con el foco del teclado (un `title` no). Desplegado basta el `title` para el
  // rótulo recortado.
  const titleAttr = collapsed ? undefined : label;
  const conAyuda = (control: JSX.Element): JSX.Element =>
    collapsed ? (
      <Tooltip label={label} placement="right">
        {control}
      </Tooltip>
    ) : (
      control
    );
  // Una rama se pliega también con las flechas, como un `treeitem`: → despliega y ←
  // pliega; la que no cambia nada no hace nada. Intro y Espacio siguen siendo pulsar.
  const plegar = branch ? onClick : toggle ? onToggle : undefined;
  const onKeyDown = plegar
    ? (e: KeyboardEvent) => {
        if (e.key !== 'ArrowRight' && e.key !== 'ArrowLeft') return;
        e.preventDefault();
        // `onClick` recibe el evento del teclado: quien lo usa solo lo pasa de largo.
        if ((e.key === 'ArrowRight') !== expanded) plegar(e as unknown as MouseEvent);
      }
    : undefined;
  return (
    // `relative` solo cuando hay acción: posicionar por defecto cambiaría el
    // contexto de apilamiento de todos los items de la suite sin necesidad.
    <li class={cx((action || toggle) && !collapsed && 'relative')}>
      {href
        ? conAyuda(
            <a
              href={href}
              aria-current={active && ariaCurrent ? 'page' : undefined}
              aria-disabled={disabled ? 'true' : undefined}
              title={titleAttr}
              class={className}
              onClick={disabled ? (e) => e.preventDefault() : onClick}
            >
              {content}
            </a>,
          )
        : conAyuda(
            <button
              type="button"
              aria-current={active && ariaCurrent ? 'page' : undefined}
              aria-disabled={disabled ? 'true' : undefined}
              aria-expanded={branch ? expanded : undefined}
              data-mantiene-nav={branch ? true : undefined}
              disabled={disabled}
              title={titleAttr}
              class={cx(className, 'w-full text-left')}
              onClick={onClick}
              onKeyDown={onKeyDown}
            >
              {content}
            </button>,
          )}
      {/* `ml-7`: el hueco del icono (`h-5 w-5`) y el `gap-2`, así el icono de lo que
          cuelga cae bajo el rótulo de su rama. */}
      {hijos.length > 0 ? (
        <ul
          role="group"
          class={cx('mt-0.5 flex flex-col gap-0.5', compactChildren ? 'ml-3' : 'ml-7')}
        >
          {hijos}
        </ul>
      ) : null}
      {toggle ? (
        // Arriba y no centrado en alto: abierta, la rama lleva debajo sus hijos dentro
        // del mismo `li`. El `top` centra los 24 px del botón en la fila de 2,375rem.
        <span class="absolute top-[calc((2.375rem-24px)/2)] right-1 pointer-coarse:top-[calc((max(44px,2.75rem)-24px)/2)]">
          <button
            type="button"
            class={SIDEBAR_ACTION_CLASS}
            aria-expanded={expanded}
            aria-label={toggleLabel ?? label}
            title={toggleLabel ?? label}
            data-mantiene-nav
            onClick={onToggle}
          >
            <Icon
              name="chevronDown"
              size={14}
              class={cx('transition-transform duration-150', !expanded && '-rotate-90')}
            />
          </button>
        </span>
      ) : null}
      {action && !collapsed && !toggle ? (
        // `right-1` es el mismo que el `pr-1` del encabezado de sección, y los
        // dos botones miden 24px: así caen en la MISMA columna que la rueda de
        // gestionar carpetas, que es lo que hace que la barra se lea como una
        // rejilla y no como iconos sueltos.
        <span class="absolute top-1/2 right-1 -translate-y-1/2">{action}</span>
      ) : null}
    </li>
  );
}

/**
 * El rótulo de `SidebarItem`. Hasta DOS líneas y después puntos suspensivos; con
 * `middle`, una línea con los puntos en medio y el dominio entero: la cabeza encoge
 * (`min-w-0 truncate`) y la cola no, salvo que no quepa ni con dos letras delante.
 */
function ItemLabel({ label, middle }: { label: string; middle: boolean }): JSX.Element {
  const at = middle ? label.lastIndexOf('@') : -1;
  if (!middle) return <span class="line-clamp-2 min-w-0 flex-1 break-words">{label}</span>;
  if (at <= 0) return <span class="min-w-0 flex-1 truncate">{label}</span>;
  return (
    <span class="flex min-w-0 flex-1 whitespace-nowrap">
      <span class="min-w-0 truncate">{label.slice(0, at)}</span>
      <span class="max-w-[calc(100%-2ch)] shrink-0 truncate">{label.slice(at)}</span>
    </span>
  );
}

/**
 * Clases del botón de acción del encabezado de sección. Exportadas para el caso
 * en que el disparador no puede ser un <button>: un <label> con un
 * <input type="file"> dentro (importar en Notepads).
 *
 * `min-h-[24px] min-w-[24px]` porque `h-6` NO son 24 px: son 1.5rem, y la raíz de
 * la suite está en 14 px. Medían 21×21 en producción (2026-09-21, medidas-web.mjs)
 * en Mail, Calendar, Notepads y Rooms, y dos pegados con `gap-0.5` —suscribirse y
 * crear calendario— no caben en la excepción de separación de WCAG 2.5.8 (AA). Es
 * el mismo suelo en px que ya lleva `IconButton size="sm"`.
 */
export const SIDEBAR_ACTION_CLASS =
  'text-sidebar-fg-muted grid h-6 min-h-[24px] w-6 min-w-[24px] place-items-center rounded-sm transition-colors hover:bg-sidebar-hover hover:text-sidebar-fg disabled:pointer-events-none disabled:opacity-50 sytue-focus-ring-chrome focus-visible:outline-none pointer-coarse:-my-2.5 pointer-coarse:min-h-[max(44px,2.75rem)] pointer-coarse:min-w-[max(44px,2.75rem)]';

export interface SidebarActionProps {
  /** Nombre accesible y tooltip: el botón es solo icono. */
  label: string;
  icon: JSX.Element;
  onClick: () => void;
  disabled?: boolean;
  class?: string;
}

/** Botón de icono para `SidebarSection.actions`: 24px, sobre el rail, sin texto. */
export function SidebarAction({
  label,
  icon,
  onClick,
  disabled = false,
  class: cls,
}: SidebarActionProps): JSX.Element {
  return (
    <button
      type="button"
      aria-label={label}
      title={label}
      disabled={disabled}
      onClick={onClick}
      class={cx(SIDEBAR_ACTION_CLASS, cls)}
    >
      {icon}
    </button>
  );
}
