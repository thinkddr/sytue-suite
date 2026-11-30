/**
 * SectionHeader — cabecera de panel/vista sobre el contenido. Estilo Mattermost:
 * fondo BLANCO con texto oscuro y un hairline inferior (el color del producto vive
 * en el menú lateral y la topbar, no en las cabeceras de contenido). Es el patrón
 * canónico para el título de bandeja/lista/vista de cada app.
 */
import type { ComponentChildren, JSX } from 'preact';
import { cx } from '../lib/cx.js';
import { useBarraUnica } from './BarraMovil.js';

export interface SectionHeaderProps {
  /** Título de la sección. */
  title: ComponentChildren;
  /** Subtítulo/contexto breve bajo el título. */
  subtitle?: ComponentChildren;
  /** Icono o marca a la izquierda del título. */
  icon?: ComponentChildren;
  /** Acciones a la derecha (botones, filtros). */
  actions?: ComponentChildren;
  /**
   * Nivel semántico del encabezado (1–6). Opt-in: por defecto h2 (comportamiento
   * histórico). Usa `level={1}` cuando el SectionHeader titula la página entera,
   * para que exista un único h1 (WCAG 1.3.1/2.4.6). Solo cambia la semántica; el
   * tamaño visual sigue siendo `sytue-h4`.
   */
  level?: 1 | 2 | 3 | 4 | 5 | 6;
  /**
   * El título dice lo mismo que la barra del teléfono (el nombre de la app: «Contactos»
   * bajo «Contactos»). Con la barra única, por debajo de 768 el título se queda solo
   * para el lector de pantalla —el h1 sigue ahí— y, si no hay acciones, la cabecera
   * entera se va; con acciones, quedan ellas solas, alineadas a la derecha.
   */
  repiteLaBarra?: boolean;
  class?: string;
}

export function SectionHeader({
  title,
  subtitle,
  icon,
  actions,
  level = 2,
  repiteLaBarra = false,
  class: cls,
}: SectionHeaderProps): JSX.Element {
  const unica = useBarraUnica();
  const plegar = repiteLaBarra && unica;
  // Etiqueta real (h1..h6); el cast a un intrínseco concreto es seguro (todos
  // comparten atributos) y Preact renderiza la cadena real en runtime.
  const Heading = `h${level}` as 'h2';
  // grow (basis auto), no flex-1 (basis 0): con basis 0 el título se encoge a cero y el
  // salto de línea no llega a producirse.
  //
  // El SUBTÍTULO no decide solo si las acciones bajan. Con basis auto la pieza pide el
  // ancho de su renglón más largo, y un subtítulo de frase entera —el de Plataforma
  // mide 1190 px— echaba las acciones a otra fila hasta a 1280, donde sobra sitio: la
  // cabecera salía en tres pisos. `max-w-xs` le pone techo a lo que PIDE (20rem; quien
  // manda es el título) y `min-w-full` le devuelve lo que OCUPA: un mínimo en porcentaje
  // no cuenta al medir el contenido, así que llena la pieza y se recorta con «…» junto a
  // las acciones. En un teléfono 20rem ya no caben al lado de un botón, y la cabecera
  // sigue partiéndose como antes. En Fyne es `techoSubtitulo`, en `ui.CabeceraApp`.
  const titulo = (
    <div class={cx('min-w-0 grow', plegar && 'max-md:sr-only')}>
      <Heading class="sytue-h4 truncate">{title}</Heading>
      {subtitle ? (
        <p class="text-text-muted max-w-xs min-w-full truncate text-sm">{subtitle}</p>
      ) : null}
    </div>
  );
  return (
    // flex-wrap: en un móvil el título y las acciones no caben en la misma línea
    // —«Nuevo proyecto» junto a «Plantillas» ya se salía 218px de un iPhone SE—,
    // así que las acciones bajan a una segunda fila en vez de empujar la vista.
    <div
      class={cx(
        'border-border bg-surface text-text flex min-h-12 flex-wrap items-center gap-x-3 gap-y-2 border-b px-4 py-2.5',
        plegar && (actions ? 'max-md:min-h-0 max-md:justify-end' : 'max-md:hidden'),
        cls,
      )}
    >
      {icon ? (
        // El icono y el título son UNA pieza de la fila: lo que salta de línea son las
        // acciones. Sueltos, en cuanto el título no cabía a su ancho natural —un nombre
        // largo en un teléfono— era ÉL quien bajaba, y el icono se quedaba solo arriba,
        // con la cabecera en tres pisos. Juntos, el título se recorta al lado de su
        // icono, que es lo que ya hacía `ui.CabeceraApp` en las nativas.
        //
        // Plegada (`repiteLaBarra` en el teléfono) la pieza no crece: el icono sigue
        // pegado a las acciones, a la derecha, como antes.
        <div class={cx('flex min-w-0 grow items-center gap-x-3', plegar && 'max-md:grow-0')}>
          <span class="text-text-muted grid h-5 w-5 shrink-0 place-items-center">{icon}</span>
          {titulo}
        </div>
      ) : (
        titulo
      )}
      {actions ? <div class="flex flex-wrap items-center gap-2">{actions}</div> : null}
    </div>
  );
}
