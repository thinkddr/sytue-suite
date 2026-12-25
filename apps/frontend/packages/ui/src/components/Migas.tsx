/**
 * Migas — la ruta de carpetas de un explorador: la raíz, los niveles intermedios y el
 * actual (`aria-current="page"`), separados por galones. docs/design.md §2.7.
 *
 * CUANDO NO CABE, PLIEGA. Con una ruta de ocho niveles en un teléfono, el `truncate`
 * de cada segmento los dejaba TODOS en «Pro…», «Doc…», «Con…»: ocho botones de los que
 * no se leía ninguno. Ahora, si la ruta entera no entra en su hueco, se queda en
 * «raíz › … › padre › actual», y el «…» abre un menú con los niveles que esconde. Lo
 * que se lee es justo lo que hace falta: dónde empieza, dónde estás y a dónde subes.
 * Las rutas que caben —casi todas en el escritorio— no cambian al píxel.
 *
 * SI PLEGADA AÚN NO CABE, CEDE EL PADRE ANTES QUE EL ACTUAL. El actual es la carpeta en
 * la que se está: va `shrink-0`, y el padre, con `min-w-0`, absorbe el recorte hasta su
 * suelo («Pr…», `SUELO_EN_EM`). Solo si ni así cabe se le pone al actual el ancho que
 * queda (`topeDelActual`). Antes cedían los dos en proporción y, con un padre largo, un
 * actual corto se quedaba en «P…». La raíz es `whitespace-nowrap` y no cede.
 *
 * Se mide con `ResizeObserver` contra una COPIA invisible de la ruta entera, y no con el
 * desbordamiento del propio `<nav>`: los segmentos llevan `min-w-0` y `truncate`, así
 * que la ruta real nunca desborda —se encoge— y el `scrollWidth` no avisa de nada. La
 * copia va recortada dentro de una caja del tamaño del `<nav>`, para que su ancho no
 * cree desplazamiento lateral en la página.
 *
 * Antes cada vista escribía su ruta a mano (el explorador de Drive, las unidades de
 * equipo); esta es la pieza común. Su par nativo es `ui.Migas` (apps/fyne/ui/migas.go).
 */
import type { JSX } from 'preact';
import { useLayoutEffect, useRef, useState } from 'preact/hooks';
import { useT } from '@sytue/i18n/preact';
import { cx } from '../lib/cx.js';
import { Dropdown, MenuItem } from './Dropdown.js';
import { Icon } from './Icon.js';

/** Un nivel de la ruta. */
export interface Miga {
  /** Identidad estable del nivel (su ruta o su id): la `key` del segmento. */
  clave: string;
  /** Nombre que se pinta, ya decodificado. */
  nombre: string;
  /** Ir a ese nivel. */
  onIr: () => void;
}

export interface MigasProps {
  /** `aria-label` del `<nav>`, ya traducido. */
  label: string;
  /** Los niveles, de la raíz al actual. El último es el actual. */
  migas: Miga[];
  /** Clases del `<nav>`: su sitio en la cabecera de quien lo usa. */
  class?: string;
  /**
   * Tope de ancho de CADA segmento, raíz incluida (`max-w-[40vw]`). Sin él la raíz
   * mide lo que su rótulo y solo se recortan los demás, que es la ruta del explorador.
   */
  acotar?: string;
  /** Un galón también delante de la raíz: la ruta va detrás de un «Volver». */
  galonInicial?: boolean;
}

/** Con menos de cuatro niveles no hay nada que plegar entre la raíz y el padre. */
const MINIMO_PARA_PLEGAR = 4;

/**
 * Lo que se deja de rótulo al padre cuando cede, en `em` de su letra: donde cabe «Pr…»,
 * que aún dice qué carpeta es. Es `SueloMigaEnEm` de `ui.Migas`.
 */
export const SUELO_EN_EM = 2;

/**
 * Lo más que puede medir el botón del actual para que el padre no baje de su suelo, o
 * `null` si no hace falta acotarlo: el padre absorbe él solo lo que falta.
 *
 * `deficit` es lo que la fila visible pide de más sobre su hueco; `padre` y `actual`, lo
 * que piden sus botones; `suelo`, el del padre (`px-2` y `SUELO_EN_EM`), que nunca pasa
 * de lo que el padre pide. Es el reparto de `anchosDeFila` en `ui.Migas`: primero el
 * padre hasta su suelo, luego el actual.
 */
export function topeDelActual(
  deficit: number,
  padre: number,
  actual: number,
  suelo: number,
): number | null {
  const cedible = padre - Math.min(padre, suelo);
  if (deficit <= cedible) return null;
  return Math.max(actual - (deficit - cedible), 0);
}

/**
 * Qué se ve de una ruta de `n` niveles: los índices visibles y los que esconde el «…».
 * Plegada es siempre raíz, «…», padre y actual; sin plegar, todos.
 */
export function pliegueDeMigas(
  n: number,
  plegada: boolean,
): { visibles: number[]; ocultos: number[] } {
  const todos = Array.from({ length: n }, (_, i) => i);
  if (!plegada || n < MINIMO_PARA_PLEGAR) return { visibles: todos, ocultos: [] };
  return { visibles: [0, n - 2, n - 1], ocultos: todos.slice(1, n - 2) };
}

// Con el dedo, 44 de alto sin que crezca la línea que la lleva: lo que gana de relleno lo
// devuelve en margen.
const BASE =
  'hover:bg-surface-sunken active:bg-surface-sunken sytue-focus-ring rounded-control px-2 py-1 transition-colors duration-150 pointer-coarse:-my-[7px] pointer-coarse:py-[11px]';
const tinta = (actual: boolean): string =>
  actual ? 'text-text font-semibold' : 'text-text-muted hover:text-text font-medium';

function Galon(): JSX.Element {
  return <Icon name="chevronRight" size={14} class="text-text/50 shrink-0" />;
}

export function Migas({ label, migas, class: cls, acotar, galonInicial }: MigasProps): JSX.Element {
  const t = useT();
  const navRef = useRef<HTMLElement>(null);
  const medidaRef = useRef<HTMLDivElement>(null);
  const [plegada, setPlegada] = useState(false);
  // Lo que mide la ruta entera, para la base del `<nav>` mientras está plegada.
  const [natural, setNatural] = useState(0);
  const plegable = migas.length >= MINIMO_PARA_PLEGAR;
  // Con un padre que no sea la raíz hay reparto entre padre y actual, y hay que medir.
  const medible = migas.length >= 3;
  const puntosRef = useRef<HTMLSpanElement>(null);
  const [tope, setTope] = useState<number | null>(null);
  // La firma de la ruta: si cambia (se entra en otra carpeta), se vuelve a medir.
  const firma = migas.map((m) => m.nombre).join('\u0000');

  useLayoutEffect(() => {
    const nav = navRef.current;
    const medida = medidaRef.current;
    if (!medible || !nav || !medida) {
      setPlegada(false);
      setTope(null);
      return;
    }
    const medir = (): void => {
      // Medio píxel de holgura: los anchos fraccionarios de la caja de texto.
      const natural = medida.getBoundingClientRect().width;
      const hueco = nav.getBoundingClientRect().width;
      const plegar = plegable && natural - hueco > 0.5;
      setNatural(natural);
      setPlegada(plegar);
      setTope(medirTope(medida, puntosRef.current, migas.length, plegar, natural - hueco));
    };
    medir();
    if (typeof ResizeObserver === 'undefined') return;
    // La copia también: cambia de ancho cuando cargan las fuentes.
    const ro = new ResizeObserver(medir);
    ro.observe(nav);
    ro.observe(medida);
    return () => ro.disconnect();
  }, [plegable, medible, migas.length, firma]);

  const ultimo = migas.length - 1;
  const raizClase = acotar ? cx('truncate', acotar) : 'whitespace-nowrap';
  const segmento = (m: Miga, i: number): JSX.Element => {
    const actual = i === ultimo;
    // El actual no encoge si hay un padre que pueda hacerlo antes (con dos niveles el
    // padre es la raíz, que no cede): su ancho lo acota `tope`, si hace falta.
    const prioritario = actual && i >= 2;
    const boton = (
      <button
        type="button"
        onClick={m.onIr}
        aria-current={actual ? 'page' : undefined}
        title={i === 0 && !acotar ? undefined : m.nombre}
        class={cx(BASE, i === 0 ? raizClase : cx('truncate', acotar), tinta(actual))}
        style={prioritario && tope !== null ? { maxWidth: `${tope}px` } : undefined}
      >
        {m.nombre}
      </button>
    );
    if (i === 0) return boton;
    return (
      <span
        key={m.clave}
        class={cx('flex items-center gap-0.5', prioritario ? 'shrink-0' : 'min-w-0')}
      >
        <Galon />
        {boton}
      </span>
    );
  };

  const { visibles, ocultos } = pliegueDeMigas(migas.length, plegada);
  const raiz = migas[0];
  const nombreOcultos = t('ui.migas.ocultas');

  return (
    <nav
      ref={navRef}
      aria-label={label}
      class={cx('flex min-w-0 items-center gap-0.5 text-base', medible && 'relative', cls)}
      // Plegada, la base `auto` sería la de la ruta corta: en una cabecera `flex-wrap`
      // el `<nav>` subiría a compartir línea, el hueco medido menguaría y la ruta ya no
      // se desplegaría aunque entera cupiese en su línea. Con la base de la ruta entera
      // ocupa el mismo sitio plegada o no, y la medida no se engaña a sí misma.
      style={plegada && natural > 0 ? { flexBasis: `${natural}px` } : undefined}
    >
      {galonInicial ? <Galon /> : null}
      {raiz ? segmento(raiz, 0) : null}
      {ocultos.length > 0 ? (
        <span class="flex shrink-0 items-center gap-0.5">
          <Galon />
          <Dropdown
            align="start"
            label={nombreOcultos}
            trigger={(props) => (
              <button
                type="button"
                {...props}
                aria-label={nombreOcultos}
                title={nombreOcultos}
                class={cx(BASE, 'whitespace-nowrap', tinta(false))}
              >
                …
              </button>
            )}
          >
            {(cerrar) =>
              ocultos.map((i) => {
                const m = migas[i]!;
                return (
                  <MenuItem
                    key={m.clave}
                    onClick={() => {
                      cerrar();
                      m.onIr();
                    }}
                  >
                    <span class="min-w-0 truncate">{m.nombre}</span>
                  </MenuItem>
                );
              })
            }
          </Dropdown>
        </span>
      ) : null}
      {visibles.filter((i) => i > 0).map((i) => segmento(migas[i]!, i))}
      {medible ? (
        // La ruta entera, invisible y sin encoger: su ancho es lo que la ruta pediría, y
        // el de cada nivel (`data-nivel`) y el del «…», lo que pide cada pieza para el
        // reparto entre padre y actual. Fuera del árbol accesible y de la interacción;
        // recortada al `<nav>`.
        <div
          aria-hidden="true"
          class="pointer-events-none invisible absolute inset-0 overflow-hidden"
        >
          <div ref={medidaRef} class="flex w-max items-center gap-0.5">
            {galonInicial ? <Galon /> : null}
            {migas.map((m, i) => (
              <span key={m.clave} data-nivel={i} class="flex shrink-0 items-center gap-0.5">
                {i > 0 ? <Galon /> : null}
                <span
                  class={cx(
                    BASE,
                    'whitespace-nowrap',
                    acotar && cx('truncate', acotar),
                    tinta(i === ultimo),
                  )}
                >
                  {m.nombre}
                </span>
              </span>
            ))}
          </div>
          {plegable ? (
            <span ref={puntosRef} class="inline-flex items-center gap-0.5">
              <Galon />
              <span class={cx(BASE, 'whitespace-nowrap', tinta(false))}>…</span>
            </span>
          ) : null}
        </div>
      ) : null}
    </nav>
  );
}

/**
 * El tope del actual con lo medido en la copia invisible: lo que pide la fila VISIBLE
 * (la copia sin los niveles que esconde el «…», y con el «…»), el botón del padre y el
 * del actual, y el suelo del padre con su letra y su `px-2`. `exceso` es lo que la ruta
 * entera pide de más sobre el hueco.
 */
function medirTope(
  medida: HTMLElement,
  puntos: HTMLElement | null,
  n: number,
  plegada: boolean,
  exceso: number,
): number | null {
  const niveles = [...medida.children].filter((el) => el.hasAttribute('data-nivel'));
  const ancho = (el: Element | null | undefined): number =>
    el ? el.getBoundingClientRect().width : 0;
  const hueco = parseFloat(getComputedStyle(medida).columnGap) || 0;
  let deficit = exceso;
  if (plegada) {
    for (const i of pliegueDeMigas(n, true).ocultos) deficit -= ancho(niveles[i]) + hueco;
    deficit += ancho(puntos) + hueco;
  }
  const padre = niveles[n - 2]?.lastElementChild;
  const actual = ancho(niveles[n - 1]?.lastElementChild);
  // Sin medida (una copia sin maquetar) no se acota: un botón real nunca mide 0, porque
  // lleva su `px-2`.
  if (deficit <= 0.5 || !padre || actual <= 0) return null;
  const estilo = getComputedStyle(padre);
  const em = parseFloat(estilo.fontSize) || 0;
  const px = (parseFloat(estilo.paddingLeft) || 0) + (parseFloat(estilo.paddingRight) || 0);
  return topeDelActual(deficit, ancho(padre), actual, px + SUELO_EN_EM * em);
}
