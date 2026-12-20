/**
 * Tabs — navegacion segmentada dentro de una vista. tablist/tab/tabpanel,
 * flechas para moverse, aria-selected. docs/design.md §9.
 */
import type { ComponentChildren, JSX } from 'preact';
import { useEffect, useId, useRef, useState } from 'preact/hooks';
import { cx } from '../lib/cx.js';
import { mascaraScrollX, useScrollRestante } from '../lib/scrollX.js';

export interface TabItem {
  id: string;
  label: string;
  icon?: JSX.Element;
  content: ComponentChildren;
}

export interface TabsProps {
  items: TabItem[];
  /** Pestaña activa inicial (id). */
  defaultTab?: string;
  /**
   * Pestaña activa CONTROLADA (id). Con ella manda quien llama: el componente solo avisa por
   * `onChange`. Hace falta cuando la pestaña vive también fuera del componente —el `#hash` de
   * la URL— y `defaultTab` (solo el valor inicial) no basta para leerlo tras hidratar.
   */
  value?: string;
  /** Se llama con el id de la pestaña elegida, por clic o por teclado. */
  onChange?: (id: string) => void;
  /** Nombre accesible de la tira de pestañas, cuando la vista tiene más de un grupo. */
  label?: string;
  class?: string;
}

export function Tabs({
  items,
  defaultTab,
  value,
  onChange,
  label,
  class: cls,
}: TabsProps): JSX.Element {
  const baseId = useId();
  const [interna, setInterna] = useState(defaultTab ?? items[0]?.id ?? '');
  const active = value ?? interna;
  const setActive = (id: string) => {
    setInterna(id);
    onChange?.(id);
  };
  // La tira avisa de lo que no cabe con el difuminado de la casa (`lib/scrollX`), por el
  // lado que lo esconda. No lo llevaba: a 1280, ocho pestañas en una hoja de 640 acababan
  // justo en el hueco entre dos y nada decía que seguían otras tres —sin barra a la vista
  // (`data-scroll-x` no la pinta en reposo), «Registro» y «Ajustes» no existían—.
  // `depende`: el número de pestañas cambia lo que mide la tira sin cambiar su caja.
  const { ref: tiraRef, queda, antes } = useScrollRestante<HTMLDivElement>(items.length);
  // La pestaña activa, a la vista dentro de la tira que se desliza: en el teléfono, seis
  // pestañas miden 582 px en 342 y la elegida podía quedar fuera. Solo al CAMBIAR: al
  // montar, `scrollIntoView` desplazaría la PÁGINA hasta unas pestañas que estuvieran más
  // abajo. Es un ref y no un estado: como estado, ponerlo a cierto repintaba, el efecto
  // volvía a correr —ya «montado»— y desplazaba igual, nada más cargar.
  const montadaRef = useRef(false);
  useEffect(() => {
    const pestana = document.getElementById(`${baseId}-tab-${active}`);
    if (montadaRef.current) {
      pestana?.scrollIntoView?.({ block: 'nearest', inline: 'nearest' });
      return;
    }
    montadaRef.current = true;
    // Al montar se corre solo la TIRA, que no mueve la página: la pestaña que llega
    // elegida —por `defaultTab` o por el `#hash`— no se queda escondida al otro lado.
    const el = tiraRef.current;
    if (!el || !pestana || el.scrollWidth <= el.clientWidth) return;
    const caja = el.getBoundingClientRect();
    const p = pestana.getBoundingClientRect();
    if (p.left < caja.left || p.right > caja.right) {
      el.scrollLeft += p.left - caja.left - (caja.width - p.width) / 2;
    }
  }, [active, baseId, tiraRef]);

  const onKeyDown = (e: KeyboardEvent, index: number) => {
    let nextIndex: number;
    if (e.key === 'ArrowRight') nextIndex = (index + 1) % items.length;
    else if (e.key === 'ArrowLeft') nextIndex = (index - 1 + items.length) % items.length;
    else if (e.key === 'Home') nextIndex = 0;
    else if (e.key === 'End') nextIndex = items.length - 1;
    else return;
    e.preventDefault();
    const next = items[nextIndex];
    if (next) {
      setActive(next.id);
      document.getElementById(`${baseId}-tab-${next.id}`)?.focus();
    }
  };

  return (
    <div class={cls}>
      {/* La tira se DESLIZA en horizontal en vez de estirar la vista. Cinco
          pestañas de texto largo («Admins globales») no caben en 360px, y un
          `flex` a secas empuja el ancho del documento entero: la página se puede
          desplazar de lado y todo se lee cortado, cabecera incluida.

          `data-scroll-x` marca el desplazamiento como deliberado para la
          auditoría de móvil (test/e2e/mobile-audit.mjs), y `shrink-0` en cada
          pestaña evita lo otro que pasa al estrechar: que el rótulo se parta en
          dos líneas en vez de dejarse deslizar. Aquí es seguro dar overflow —a
          diferencia de la fila de grupos del ribbon de Docs— porque una pestaña
          no abre ningún popover que el `overflow-y:auto` de rebote pudiera
          recortar.

          `scroll-px-8`: la pestaña que se elige no se queda pegada al canto, debajo
          del difuminado (24 px), sino 32 px antes, y la siguiente asoma. Con ratón, la
          tira entera se alcanza así, a clics, sin rueda horizontal. */}
      <div
        ref={tiraRef}
        role="tablist"
        aria-label={label}
        data-scroll-x
        class={cx(
          'border-border marco:gap-2 marco:border-b-0 marco:py-1 flex scroll-px-8 gap-1 overflow-x-auto border-b max-md:gap-2 max-md:border-b-0 max-md:py-1',
          mascaraScrollX(antes, queda),
        )}
        aria-orientation="horizontal"
      >
        {items.map((item, i) => {
          const selected = item.id === active;
          return (
            <button
              key={item.id}
              id={`${baseId}-tab-${item.id}`}
              role="tab"
              type="button"
              aria-selected={selected}
              aria-controls={`${baseId}-panel-${item.id}`}
              tabIndex={selected ? 0 : -1}
              onClick={() => setActive(item.id)}
              onKeyDown={(e) => onKeyDown(e, i)}
              class={cx(
                // En Carril conserva la pestaña subrayada clásica; en estilos modernized
                // (Marco en escritorio y móvil) adopta píldoras redondeadas suaves.
                'inline-flex shrink-0 items-center gap-2 border-b-2 px-3 py-2.5 text-base font-medium whitespace-nowrap pointer-coarse:min-h-[max(44px,2.75rem)]',
                'marco:rounded-full marco:border marco:px-3.5 marco:py-1.5 marco:text-sm max-md:rounded-full max-md:border max-md:px-3.5 max-md:py-1.5 max-md:text-sm',
                // `sytue-focus-ring-inner` es exactamente este box-shadow (styles.css
                // §focus): se escribía a mano aquí, en el componente canónico de
                // pestañas, que es justo desde donde se copia al resto.
                'sytue-focus-ring-inner transition-colors duration-150',
                // La activa con el subrayado de «estás aquí» en Carril y píldora
                // destacada en estilos modernized.
                selected
                  ? 'text-text border-indicator marco:bg-selected marco:border-border-strong marco:font-semibold max-md:bg-selected max-md:border-border-strong max-md:font-semibold'
                  : 'text-text-muted hover:border-border-strong hover:text-text marco:bg-surface-raised marco:border-border-subtle marco:hover:bg-bg-subtle max-md:bg-surface-raised max-md:border-border-subtle border-transparent',
              )}
            >
              {item.icon}
              {item.label}
            </button>
          );
        })}
      </div>
      {items.map((item) => (
        <div
          key={item.id}
          id={`${baseId}-panel-${item.id}`}
          role="tabpanel"
          aria-labelledby={`${baseId}-tab-${item.id}`}
          hidden={item.id !== active}
          tabIndex={0}
          class="sytue-focus-ring-inner pt-4"
        >
          {item.id === active ? item.content : null}
        </div>
      ))}
    </div>
  );
}
