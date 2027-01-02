/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * NotebookTree — el árbol de cuadernos de la barra lateral.
 *
 * Es un `tree` de verdad (roles ARIA `tree`/`treeitem`, `aria-level`,
 * `aria-expanded`), no una lista con sangría: un lector de pantalla tiene que
 * poder decir «nivel 2 de 3, contraído», que es lo único que orienta cuando no
 * se ve la sangría.
 *
 * Los cuadernos que la organización comparte y los publicados llevan su distintivo
 * a la vista, junto al nombre: saber quién puede leer lo que se está escribiendo no
 * es un detalle que deba costar un clic.
 */
import type { JSX } from 'preact';
import { colorDeUsuario } from '@sytue/config';
import { useEffect, useRef, useState } from 'preact/hooks';
import { Icon, MenuItem, SIDEBAR_ACTION_CLASS, SidebarItem, cx, usePointerDrag } from '@sytue/ui';
import type { Note, Notebook } from '@sytue/api-clients';
import type { T } from '../i18n/index.js';
import { Glyph, type GlyphName } from './glyphs.js';
import { MenuDeAcciones } from './MenuDeAcciones.js';
import { resumenNota, terminada } from '../client/diario.js';
import { colocarCuaderno, ordenDeCuaderno, type ColocacionCuaderno } from '../client/cuadernos.js';

/**
 * El anillo del CROMO, no el global: este árbol vive en el menú de tinta, y el azul
 * de `sytue-focus-ring` mide 2,67:1 contra el cuaderno activo (`sidebar-active`),
 * por debajo del 3:1 de WCAG 1.4.11. Es el mismo que llevan `SidebarItem` y
 * `SidebarAction`.
 */
const ANILLO_CROMO = 'sytue-focus-ring-chrome focus-visible:outline-none';

/**
 * «Nuevo cuaderno dentro» y «ajustes»: la acción del carril (24 px, anillo del
 * cromo). Eran `p-1` alrededor de un icono de 13: 20×20, medido en producción.
 * `-my-[2px]` devuelve los 4 px que crece, así que la fila mide lo mismo que antes.
 */
const ACCION_DE_CUADERNO = cx(SIDEBAR_ACTION_CLASS, '-my-[2px]');

/** El «…» de un cuaderno: el mismo en el árbol y en «Favoritos». */
export interface AccionesDeCuaderno {
  eliminar?: (nb: Notebook) => (() => void) | undefined;
  onSettings: (nb: Notebook) => void;
  onNewChild: (nb: Notebook) => void;
  /** «Mover cuaderno a…»: lo mismo que arrastrar, sin arrastrar (teclado, lector, dedo). */
  onMoveNotebook?: (nb: Notebook) => void;
  /** Si a ESTE se le ofrece «Mover cuaderno a…»; sin él, a todo el que no sea de solo lectura. */
  puedeMoverCuaderno?: (nb: Notebook) => boolean;
  /** «Duplicar cuaderno», con sus notas; sin él (sin red) no se ofrece. */
  onDuplicateNotebook?: (nb: Notebook) => void;
  /** Los ids de los cuadernos favoritos, en el orden en que se añadieron. */
  favoritos?: readonly string[];
  onFavorito?: (nb: Notebook) => void;
}

interface Props extends AccionesDeCuaderno {
  t: T;
  notebooks: Notebook[];
  activo: string | null;
  /**
   * Cuántas notas hay CARGADAS del cuaderno abierto. Sin ella, el contador de
   * ese cuaderno se queda con la cifra que trajo el servidor al abrirlo.
   */
  notasDelActivo?: number;
  bloqueado?: boolean;
  notasActivas?: Note[];
  notaSeleccionada?: string | null;
  onSelect: (nb: Notebook) => void;
  /** Los plegados de la última vez; a partir de ahí los lleva el árbol y los cuenta. */
  plegados?: ReadonlySet<string>;
  onPlegados?: (plegados: ReadonlySet<string>) => void;
  onUnlock?: (nb: Notebook) => void;
  /** Cierra el cuaderno cifrado que está abierto. */
  onLock?: () => void;
  onSelectNota?: (id: string) => void;
  onMoveNoteToNotebook?: (noteId: string, targetNotebookId: string) => void;
  onReorderNotebook?: (draggedId: string, targetId: string, lado: ColocacionCuaderno) => void;
}

interface ArrastreArbol {
  tipo: 'notebook' | 'note';
  id: string;
  titulo: string;
  pointerId: number;
  x0: number;
  y0: number;
}

/** Distintivo de visibilidad. `personal` no lleva: es el caso normal. */
const MARCA: Partial<Record<Notebook['visibility'], GlyphName>> = {
  private: 'notebook',
  organization: 'link',
  public: 'link',
};

export function NotebookTree({
  t,
  notebooks,
  activo,
  notasDelActivo,
  bloqueado,
  notasActivas,
  notaSeleccionada,
  onSelect,
  plegados,
  onPlegados,
  onUnlock,
  onLock,
  onSelectNota,
  onMoveNoteToNotebook,
  onReorderNotebook,
  ...acciones
}: Props): JSX.Element {
  // Contraídos y no expandidos: un árbol recién abierto se ve entero, que es lo
  // que espera quien acaba de crear un cuaderno dentro de otro.
  const [cerrados, setCerrados] = useState<ReadonlySet<string>>(() => new Set(plegados));
  const arbol = useRef<HTMLUListElement>(null);
  const plegar = (s: ReadonlySet<string>) => {
    setCerrados(s);
    onPlegados?.(s);
  };
  // Abrir un cuaderno que está dentro de uno plegado lo despliega: si no, se abriría uno
  // que el árbol no enseña. Solo al abrirlo; plegarlo después con él dentro se respeta.
  useEffect(() => {
    const s = new Set(cerrados);
    const vistos = new Set<string>();
    let padre = notebooks.find((n) => n.id === activo)?.parent_id;
    while (padre && !vistos.has(padre)) {
      vistos.add(padre);
      s.delete(padre);
      const id: string = padre;
      padre = notebooks.find((n) => n.id === id)?.parent_id;
    }
    if (s.size !== cerrados.size) plegar(s);
    // eslint-disable-next-line react-hooks/exhaustive-deps -- solo al cambiar de cuaderno
  }, [activo]);
  // La única fila a la que llega Tab: por la que se iba con las flechas o, si ya no se ve,
  // el cuaderno abierto o el primero.
  const [parada, setParada] = useState<string | null>(null);
  const [arrastrando, setArrastrando] = useState<(ArrastreArbol & { x: number; y: number }) | null>(
    null,
  );

  const limpiarDestino = (): void => {
    document
      .querySelectorAll('[data-notebook-drop]')
      .forEach((el) => el.removeAttribute('data-notebook-drop'));
  };
  const destino = (data: ArrastreArbol, x: number, y: number) => {
    limpiarDestino();
    const fila = document
      .elementsFromPoint(x, y)
      .map((el) => el.closest<HTMLElement>('[data-notebook-id]'))
      .find((el) => el && el.dataset.notebookId !== data.id);
    const nb = notebooks.find((n) => n.id === fila?.dataset.notebookId);
    if (!fila || !nb || nb.read_only) return null;
    if (data.tipo === 'note') {
      if (!onMoveNoteToNotebook || nb.encrypted || nb.id === activo) return null;
      fila.setAttribute('data-notebook-drop', 'inside');
      return { nb, lado: 'inside' as const };
    }
    const caja = fila.getBoundingClientRect();
    const fraccion = (y - caja.top) / caja.height;
    const lado: ColocacionCuaderno =
      fraccion < 0.25 ? 'before' : fraccion > 0.75 ? 'after' : 'inside';
    if (!onReorderNotebook || !colocarCuaderno(notebooks, data.id, nb.id, lado)) return null;
    fila.setAttribute('data-notebook-drop', lado);
    return { nb, lado };
  };
  const arrastre = usePointerDrag<ArrastreArbol>({
    scrollContainer: () => arbol.current?.closest<HTMLElement>('.overflow-y-auto') ?? null,
    onMove: ({ data, dxRaw, dyRaw, clientX, clientY }) => {
      if (Math.hypot(dxRaw, dyRaw) < 4) return;
      destino(data, clientX, clientY);
      setArrastrando({ ...data, x: clientX, y: clientY });
    },
    onEnd: (data, e) => {
      const drop =
        Math.hypot(e.clientX - data.x0, e.clientY - data.y0) >= 4
          ? destino(data, e.clientX, e.clientY)
          : null;
      limpiarDestino();
      setArrastrando(null);
      if (!drop) return;
      if (data.tipo === 'note') onMoveNoteToNotebook?.(data.id, drop.nb.id);
      else onReorderNotebook?.(data.id, drop.nb.id, drop.lado);
    },
    onCancel: () => {
      limpiarDestino();
      setArrastrando(null);
    },
  });
  /**
   * El asa de arrastre. Con `sangria` (la de la fila, una longitud CSS) y ratón, va FUERA
   * de lo que se lee, en el hueco de su izquierda: solo se ve al señalar la fila y no
   * tiene por qué quitarle al nombre los 30 px que ocupaba invisible. Con el dedo sigue
   * en la fila.
   */
  const asa = (
    tipo: ArrastreArbol['tipo'],
    id: string,
    titulo: string,
    sangria?: string,
    tabIndex = 0,
  ) => (
    <button
      type="button"
      tabIndex={tabIndex}
      data-mantiene-nav
      aria-label={`${t(tipo === 'notebook' ? 'notebook.move' : 'history.move')}: ${titulo}`}
      title={t(tipo === 'notebook' ? 'notebook.move' : 'history.move')}
      class={cx(
        ANILLO_CROMO,
        'notes-tree-grip text-sidebar-fg-muted hover:text-sidebar-fg grid size-6 shrink-0 cursor-grab touch-none place-items-center rounded-sm select-none active:cursor-grabbing pointer-coarse:size-11',
        sangria !== undefined &&
          'pointer-fine:absolute pointer-fine:top-1/2 pointer-fine:w-4 pointer-fine:-translate-y-1/2',
      )}
      {...(sangria !== undefined ? { style: { left: `calc(${sangria} - 1.25rem)` } } : {})}
      onClick={(e) => e.stopPropagation()}
      onPointerDown={(e) => {
        if (e.button === 0)
          arrastre.iniciarArrastre(e, {
            tipo,
            id,
            titulo,
            pointerId: e.pointerId,
            x0: e.clientX,
            y0: e.clientY,
          });
      }}
      onPointerMove={arrastre.onPointerMove}
      onPointerUp={arrastre.onPointerUp}
      onPointerCancel={arrastre.onPointerCancel}
      onLostPointerCapture={arrastre.onLostPointerCapture}
      onKeyDown={(e) => {
        e.stopPropagation();
        if (e.key === 'Escape' && arrastrando) {
          e.stopPropagation();
          arrastre.cancelarArrastre();
        }
        if (tipo !== 'notebook' || !e.altKey || !['ArrowUp', 'ArrowDown'].includes(e.key)) return;
        const nb = notebooks.find((n) => n.id === id);
        const hermanos = notebooks
          .filter((n) => (n.parent_id ?? null) === (nb?.parent_id ?? null))
          .sort(ordenDeCuaderno);
        const indice = hermanos.findIndex((n) => n.id === id);
        const target = hermanos[indice + (e.key === 'ArrowUp' ? -1 : 1)];
        if (target) {
          e.preventDefault();
          e.stopPropagation();
          onReorderNotebook?.(id, target.id, e.key === 'ArrowUp' ? 'before' : 'after');
        }
      }}
    >
      <Glyph name="drag" size={16} />
    </button>
  );

  const hijosDe = (padre: string | null) =>
    notebooks.filter((n) => (n.parent_id ?? null) === padre).sort(ordenDeCuaderno);

  /**
   * Cuántas notas tiene un cuaderno.
   *
   * EN EL ABIERTO SE CUENTAN LAS QUE HAY, no las que decía el servidor al cargar.
   * `note_count` es un número aparte que había que acordarse de subir al crear,
   * bajar al borrar, y otra vez al deshacer y al rehacer cada una de las dos —y
   * solo se tocaba al MOVER notas entre cuadernos—. Medido el 2026-09-11 con
   * siete notas: el árbol decía 1 y la lista de al lado, 7.
   *
   * Derivarlo de lo que ya está cargado es lo que hace que no pueda volver a
   * desincronizarse: no hay dos verdades que mantener iguales, hay una. Los
   * cuadernos que NO están abiertos siguen con la cifra del servidor, que es la
   * buena mientras no se tocan.
   */
  /** Solo el cuaderno abierto puede tener su clave en memoria: los demás están cerrados. */
  const abierto = (nb: Notebook) => activo === nb.id && !bloqueado;

  const cuantas = (nb: Notebook): number =>
    nb.id === activo && notasDelActivo !== undefined ? notasDelActivo : nb.note_count;

  const alternar = (id: string) => {
    const s = new Set(cerrados);
    if (!s.delete(id)) s.add(id);
    plegar(s);
  };

  const aLaVista: string[] = [];
  const recorrer = (padre: string | null) => {
    for (const nb of hijosDe(padre)) {
      aLaVista.push(nb.id);
      if (!cerrados.has(nb.id)) recorrer(nb.id);
    }
  };
  recorrer(null);
  const tabulable = [parada, activo].find((id) => id !== null && aLaVista.includes(id));
  const conTab = tabulable ?? aLaVista[0];
  const irAFila = (id: string | undefined) => {
    if (!id) return;
    [...(arbol.current?.querySelectorAll<HTMLElement>('[role="treeitem"]') ?? [])]
      .find((f) => f.dataset.notebookId === id)
      ?.focus();
  };

  // Sin un solo cuaderno dentro de otro no hay flechas que alinear: el hueco de la flecha
  // (21 px) se queda para el nombre.
  const plano = notebooks.every((n) => !n.parent_id);

  const rama = (nb: Notebook, nivel: number): JSX.Element => {
    const hijos = hijosDe(nb.id);
    const cerrado = cerrados.has(nb.id);
    // La del `SidebarItem` en el primer nivel: el punto de color cae bajo los iconos de
    // «Hoy» o «Tareas» y el nombre empieza donde empiezan sus rótulos.
    const sangria = `calc(var(--sytue-nav-pad) + ${(nivel - 1) * 0.85}rem)`;
    return (
      // `min-w-0`: este `li` es hijo de un `ul` con `display:grid`, y un elemento de
      // rejilla trae `min-width: auto` —se niega a encoger por debajo de su
      // contenido—. Con un título de cuaderno largo eso saca la fila de la barra
      // lateral en vez de dejar que el `truncate` del span haga su trabajo: el
      // barrido de escritorio lo midió en +43px en las cuatro ventanas. Mismo
      // motivo que en `RibbonSelect` y en la fila de pestañas de Fotos.
      <li key={nb.id} role="none" class="min-w-0">
        <div
          role="treeitem"
          aria-level={nivel}
          aria-selected={activo === nb.id}
          aria-expanded={hijos.length > 0 ? !cerrado : undefined}
          tabIndex={conTab === nb.id ? 0 : -1}
          onFocus={() => setParada(nb.id)}
          onClick={() => onSelect(nb)}
          // El asa de una nota (arrastre de puntero, NoteCanvas) la suelta aquí.
          {...(onMoveNoteToNotebook && !nb.encrypted && !nb.read_only
            ? { 'data-drop-notebook': nb.id }
            : {})}
          data-notebook-id={nb.id}
          data-drag-source={
            arrastrando?.tipo === 'notebook' && arrastrando.id === nb.id ? 'true' : undefined
          }
          onKeyDown={(e) => {
            // La tecla es de la fila, no de sus botones: Intro en el «…» abre el menú.
            if (e.target !== e.currentTarget || e.altKey || e.ctrlKey || e.metaKey) return;
            const i = aLaVista.indexOf(nb.id);
            const destino = {
              ArrowUp: i - 1,
              ArrowDown: i + 1,
              Home: 0,
              End: aLaVista.length - 1,
            }[e.key];
            if (destino !== undefined) {
              e.preventDefault();
              irAFila(aLaVista[destino]);
            } else if (e.key === 'Enter' || e.key === ' ') {
              e.preventDefault();
              onSelect(nb);
            } else if (e.key === 'ArrowRight' && cerrado) {
              alternar(nb.id);
            } else if (e.key === 'ArrowLeft' && !cerrado && hijos.length > 0) {
              alternar(nb.id);
            }
          }}
          class={cx(
            'notes-notebook-row group rounded-nav relative flex cursor-pointer items-center gap-2 py-1.5 pr-1 text-base transition-colors duration-150 pointer-coarse:min-h-[max(44px,2.75rem)]',
            ANILLO_CROMO,
            activo === nb.id
              ? 'sytue-nav-current bg-sidebar-active text-sidebar-active-fg [font-weight:var(--sytue-nav-active-weight)]'
              : 'text-sidebar-fg hover:bg-sidebar-hover',
          )}
          style={{ paddingLeft: sangria }}
        >
          {onReorderNotebook && !nb.read_only
            ? asa('notebook', nb.id, nb.title, sangria, conTab === nb.id ? 0 : -1)
            : null}
          {hijos.length > 0 ? (
            <button
              type="button"
              // Expandir una rama NO es haber terminado con el menú: en móvil el
              // drawer se cierra al activar algo dentro, y sin esto desplegar un
              // cuaderno para ver sus hijos lo cerraba antes de poder elegirlos.
              data-mantiene-nav
              // Con el teclado lo hacen → y ←.
              tabIndex={-1}
              aria-label={cerrado ? t('note.expand') : t('note.collapse')}
              onClick={(e) => {
                e.stopPropagation();
                alternar(nb.id);
              }}
              class={cx(ANILLO_CROMO, '-m-1 shrink-0 rounded p-1')}
            >
              <Icon
                name="chevronRight"
                size={16}
                class={cx('transition-transform duration-150', !cerrado && 'rotate-90')}
              />
            </button>
          ) : plano ? null : (
            <span class="w-4 shrink-0" aria-hidden="true" />
          )}

          <MarcaDeCuaderno nb={nb} />

          {/* Hasta DOS líneas, como el rótulo de `SidebarItem`: con `truncate` el
              cuaderno se cortaba a unos diez caracteres a 1280 px («Proyecto d…»). */}
          <span class="line-clamp-2 min-w-0 flex-1 break-words" title={nb.title}>
            {nb.title}
          </span>

          {nb.encrypted ? (
            <button
              type="button"
              tabIndex={conTab === nb.id ? 0 : -1}
              aria-label={t(abierto(nb) ? 'crypto.lockNow' : 'crypto.unlock')}
              title={t(abierto(nb) ? 'crypto.lockNow' : 'crypto.unlock')}
              onClick={(e) => {
                e.stopPropagation();
                if (abierto(nb) && onLock) onLock();
                else if (onUnlock) onUnlock(nb);
                else onSelect(nb);
              }}
              class={cx(ANILLO_CROMO, 'hover:text-sidebar-fg -m-1 rounded p-1')}
            >
              {!abierto(nb) ? (
                // `on-chrome-warning` y no `warning-text`: aquel es el ámbar para PAPEL y sobre
                // la tinta del menú daba 2,07:1 (1,62 en la fila activa), por debajo del 3:1
                // que pide un icono que dice algo. Este es el ámbar del cromo: 7,24:1.
                <Icon name="lock" size={16} class="text-on-chrome-warning shrink-0" />
              ) : (
                <Glyph name="unlock" size={16} class="text-sidebar-fg-muted shrink-0" />
              )}
            </button>
          ) : MARCA[nb.visibility] ? (
            <Glyph
              name={MARCA[nb.visibility]!}
              size={16}
              class="text-sidebar-fg-muted shrink-0"
              aria-label={t(`visibility.${nb.visibility}` as never)}
            />
          ) : null}

          {/* El contador y las acciones comparten sitio con el ratón: las acciones salen
              al pasar por encima o al enfocar y ocupan el hueco del contador, que se
              esconde mientras. Antes cada uno tenía el suyo y el de las acciones, invisible
              casi siempre, le quitaba al nombre 30 px de los 256 del lateral. Con el dedo,
              donde no hay `hover`, van uno al lado del otro y las acciones siempre a la
              vista. */}
          <span class="grid shrink-0 items-center justify-items-end pointer-coarse:flex pointer-coarse:gap-1.5">
            {cuantas(nb) > 0 ? (
              <span class="text-sidebar-fg-muted text-sm tabular-nums [grid-area:1/1] pointer-fine:group-focus-within:invisible pointer-fine:group-hover:invisible">
                {cuantas(nb)}
              </span>
            ) : null}

            <span class="opacity-0 transition-opacity duration-150 [grid-area:1/1] group-focus-within:opacity-100 group-hover:opacity-100 pointer-coarse:opacity-100">
              <MenuDeCuaderno t={t} nb={nb} {...acciones} tabIndex={conTab === nb.id ? 0 : -1} />
            </span>
          </span>
        </div>

        {/* Cerrado con clave, ni una fila: los títulos son justo lo que la clave protege. */}
        {activo === nb.id && !bloqueado && notasActivas && notasActivas.length > 0 && !cerrado ? (
          <ul role="group" class="grid gap-0.5 py-0.5">
            {notasActivas.map((n) => (
              <li key={n.id} role="none" class="min-w-0">
                <div
                  role="button"
                  tabIndex={0}
                  onClick={() => onSelectNota?.(n.id)}
                  onKeyDown={(e) => {
                    if (e.key === 'Enter' || e.key === ' ') {
                      e.preventDefault();
                      onSelectNota?.(n.id);
                    }
                  }}
                  data-drag-source={
                    arrastrando?.tipo === 'note' && arrastrando.id === n.id ? 'true' : undefined
                  }
                  class={cx(
                    'group/nota rounded-nav flex w-full cursor-pointer items-center gap-1.5 py-1 pr-1 text-left text-sm transition-colors duration-150 pointer-coarse:min-h-[44px]',
                    ANILLO_CROMO,
                    notaSeleccionada === n.id
                      ? 'sytue-nav-current bg-sidebar-active/60 text-sidebar-active-fg [font-weight:var(--sytue-nav-active-weight)]'
                      : 'text-sidebar-fg-muted hover:bg-sidebar-hover hover:text-sidebar-fg',
                  )}
                  style={{ paddingLeft: `${0.75 + nivel * 0.85}rem` }}
                >
                  {onMoveNoteToNotebook ? asa('note', n.id, n.title || t('note.untitled')) : null}
                  {n.data?.icon && typeof n.data.icon === 'string' ? (
                    <Glyph
                      name={n.data.icon as GlyphName}
                      size={16}
                      class="text-primary-text shrink-0"
                    />
                  ) : n.kind === 'todo' ? (
                    <Glyph name="todo" size={16} class="text-sidebar-fg-muted shrink-0" />
                  ) : (
                    <Glyph name="note" size={16} class="text-sidebar-fg-muted shrink-0" />
                  )}
                  <span class={cx('min-w-0 flex-1 truncate', terminada(n) && 'line-through')}>
                    {n.title || resumenNota(n, 60) || t('note.untitled')}
                  </span>
                  {n.pinned ? (
                    <Glyph name="pin" size={14} class="text-primary-text shrink-0" />
                  ) : null}
                </div>
              </li>
            ))}
          </ul>
        ) : null}

        {hijos.length > 0 && !cerrado ? (
          <ul role="group">{hijos.map((h) => rama(h, nivel + 1))}</ul>
        ) : null}
      </li>
    );
  };

  return (
    <>
      <ul ref={arbol} role="tree" aria-label={t('sidebar.notebooks')} class="grid gap-0.5">
        {hijosDe(null).map((nb) => rama(nb, 1))}
      </ul>
      {arrastrando ? (
        <div
          aria-hidden="true"
          class="notes-drag-preview border-border bg-surface text-text pointer-events-none fixed z-50 max-w-64 truncate rounded-md border px-3 py-2 text-sm font-medium shadow-sm"
          style={{
            left: `${Math.min(arrastrando.x + 16, window.innerWidth - 160)}px`,
            top: `${arrastrando.y + 12}px`,
          }}
        >
          {arrastrando.titulo}
        </div>
      ) : null}
    </>
  );
}

/** El emoji del cuaderno o su punto de color, en la caja de 20 de los iconos del carril. */
function MarcaDeCuaderno({ nb }: { nb: Notebook }): JSX.Element {
  return nb.emoji ? (
    <span aria-hidden="true" class="w-5 shrink-0 text-center">
      {nb.emoji}
    </span>
  ) : (
    <span aria-hidden="true" class="grid w-5 shrink-0 place-items-center">
      <span
        class="h-2.5 w-2.5 rounded-full"
        style={{ background: colorDeUsuario(nb.color) ?? nb.color }}
      />
    </span>
  );
}

function MenuDeCuaderno({
  t,
  nb,
  tabIndex = 0,
  eliminar,
  onSettings,
  onNewChild,
  onMoveNotebook,
  onDuplicateNotebook,
  puedeMoverCuaderno = (x) => !x.read_only,
  favoritos = [],
  onFavorito,
}: AccionesDeCuaderno & { t: T; nb: Notebook; tabIndex?: number }): JSX.Element {
  const borrar = eliminar?.(nb);
  return (
    <MenuDeAcciones
      label={t('notebook.settings')}
      align="end"
      trigger={(props) => (
        <button
          {...props}
          type="button"
          tabIndex={tabIndex}
          data-mantiene-nav
          class={ACCION_DE_CUADERNO}
          aria-label={t('notebook.settings')}
          onClick={(e) => {
            e.stopPropagation();
            props.onClick();
          }}
        >
          <Icon name="ellipsis" size={16} />
        </button>
      )}
    >
      <MenuItem onClick={() => onNewChild(nb)}>{t('notebook.newChild')}</MenuItem>
      {onMoveNotebook && puedeMoverCuaderno(nb) ? (
        <MenuItem onClick={() => onMoveNotebook(nb)}>{t('notebook.moveTo')}</MenuItem>
      ) : null}
      {onDuplicateNotebook ? (
        <MenuItem onClick={() => onDuplicateNotebook(nb)}>{t('notebook.duplicate')}</MenuItem>
      ) : null}
      {onFavorito ? (
        <MenuItem onClick={() => onFavorito(nb)}>
          {t(favoritos.includes(nb.id) ? 'notebook.unfavourite' : 'notebook.favourite')}
        </MenuItem>
      ) : null}
      <MenuItem onClick={() => onSettings(nb)}>{t('notebook.settings')}</MenuItem>
      {borrar ? (
        <MenuItem danger onClick={borrar}>
          {t('notebook.delete')}
        </MenuItem>
      ) : null}
    </MenuDeAcciones>
  );
}

/**
 * Las filas de «Favoritos», en el orden en que se añadieron. Los que no están en la lista
 * (archivados, sin acceso, aún sin llegar) no se pintan, pero siguen siendo favoritos.
 */
export function CuadernosFavoritos({
  t,
  notebooks,
  activo,
  onSelect,
  ...acciones
}: AccionesDeCuaderno & {
  t: T;
  notebooks: readonly Notebook[];
  activo: string | null;
  onSelect: (nb: Notebook) => void;
}): JSX.Element {
  return (
    <>
      {cuadernosFavoritos(notebooks, acciones.favoritos).map((nb) => (
        <SidebarItem
          key={nb.id}
          icon={<MarcaDeCuaderno nb={nb} />}
          label={nb.title || t('notebook.untitled')}
          active={activo === nb.id}
          // La fila del árbol ya dice cuál es el abierto.
          ariaCurrent={false}
          onClick={() => onSelect(nb)}
          action={<MenuDeCuaderno t={t} nb={nb} {...acciones} />}
        />
      ))}
    </>
  );
}

export const cuadernosFavoritos = (
  notebooks: readonly Notebook[],
  favoritos: readonly string[] = [],
): Notebook[] => favoritos.flatMap((id) => notebooks.find((n) => n.id === id) ?? []);
