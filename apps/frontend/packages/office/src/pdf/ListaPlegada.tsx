/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las listas que van plegadas bajo el índice —los destinos con nombre y los artículos—: se leen
 * al abrirlas, y cada cosa lleva su menú.
 */
import { Dropdown, Icon, IconButton, InlineHelp, MenuItem } from '@sytue/ui';
import type { ComponentChildren, RefObject } from 'preact';
import { useEffect, useLayoutEffect, useRef, useState } from 'preact/hooks';
import type { DocsT } from '../i18n';
import { mensajeDeError } from './errores';

interface Seccion {
  caja: RefObject<HTMLDivElement | null>;
  fallo: unknown;
  setAbierto: (si: boolean) => void;
}

/** Lo leído se vuelve a leer con `leer` o `documento` nuevos. */
export function useListaPlegada<T>(leer: () => Promise<T>, documento: unknown) {
  const [abierto, setAbierto] = useState(false);
  const [leido, setLeido] = useState<T | null>(null);
  const [fallo, setFallo] = useState<unknown>(null);
  const caja = useRef<HTMLDivElement>(null);
  // Tras un cambio la lista es otra: el foco va al que se llama así o, si no, a su sitio.
  const tras = useRef<{ nombre: string | undefined; lugar: number } | null>(null);

  useEffect(() => {
    if (!abierto) return undefined;
    let sigue = true;
    setFallo(null);
    leer().then(
      (d) => sigue && setLeido(d),
      (e: unknown) => sigue && setFallo(e),
    );
    return () => {
      sigue = false;
    };
  }, [abierto, documento, leer]);

  const enfocar = (nombre: string | undefined, lugar: number) => {
    const menus = [...(caja.current?.querySelectorAll<HTMLElement>('[data-menu]') ?? [])];
    const ahi = menus[Math.min(lugar, menus.length - 1)];
    const suyo = ahi?.dataset.menu === nombre ? ahi : menus.find((m) => m.dataset.menu === nombre);
    (suyo ?? ahi ?? caja.current?.querySelector<HTMLElement>('[data-poner]'))?.focus();
  };
  useLayoutEffect(() => {
    const a = tras.current;
    tras.current = null;
    if (a && document.activeElement === document.body) enfocar(a.nombre, a.lugar);
  }, [leido]);

  /** Lo que se le hace a uno, que después se llamará así. */
  const aplicar = async (
    hacer: () => Promise<boolean>,
    nombre: string | undefined,
    lugar: number,
  ) => {
    tras.current = { nombre, lugar };
    if (!(await hacer())) tras.current = null;
  };
  const seccion: Seccion = { caja, fallo, setAbierto };
  return { leido, enfocar, aplicar, seccion };
}

export function ListaPlegada({
  t,
  titulo,
  total,
  ayuda,
  seccion,
  children,
}: {
  t: DocsT;
  titulo: string;
  total: number;
  ayuda: string;
  seccion: Seccion;
  children: ComponentChildren;
}) {
  return (
    <details
      class="border-border mt-1 rounded-md border"
      onToggle={(e) => seccion.setAbierto(e.currentTarget.open)}
    >
      <summary class="text-text sytue-focus-ring cursor-pointer rounded-md px-2 py-1.5 text-xs font-medium pointer-coarse:py-0 pointer-coarse:leading-[max(44px,2.75rem)]">
        {titulo}
        {total > 0 && <span class="text-text-subtle ml-1 tabular-nums">{total}</span>}
      </summary>
      <div ref={seccion.caja} class="flex flex-col gap-2 px-2 pb-2">
        <p class="text-text-muted text-2xs m-0">{ayuda}</p>
        {seccion.fallo !== null && (
          <InlineHelp tone="danger">
            {mensajeDeError(seccion.fallo, t, 'pdf.error.open')}
          </InlineHelp>
        )}
        {children}
      </div>
    </details>
  );
}

export function FilaConMenu({
  nombre,
  pagina,
  detalle,
  onIr,
  opciones,
  menu,
  trabajando,
}: {
  nombre: string;
  /** Desde 0; -1 si no lleva a ninguna. */
  pagina: number;
  detalle: string;
  onIr: () => void;
  /** Cómo se llama su menú, y lo que lleva; lo último lo quita. */
  opciones: string;
  menu: { rotulo: string; hacer: () => Promise<void> | void }[];
  trabajando: boolean;
}) {
  const clase = 'flex min-w-0 flex-1 flex-col rounded px-2 py-1 text-left text-xs';
  const dentro = (
    <>
      <span class="flex items-baseline justify-between gap-2">
        <span class="min-w-0 truncate" title={nombre}>
          {nombre}
        </span>
        {pagina >= 0 && (
          <span class="text-text-subtle text-2xs shrink-0 tabular-nums">{pagina + 1}</span>
        )}
      </span>
      {detalle && <span class="text-text-subtle text-2xs">{detalle}</span>}
    </>
  );
  return (
    <li class="flex items-center gap-1">
      {pagina >= 0 ? (
        <button
          type="button"
          onClick={onIr}
          class={`${clase} text-text hover:bg-bg-subtle sytue-focus-ring justify-center pointer-coarse:min-h-[max(44px,2.75rem)]`}
        >
          {dentro}
        </button>
      ) : (
        <span class={`${clase} text-text-subtle`}>{dentro}</span>
      )}
      <Dropdown
        cierraAlElegir
        label={opciones}
        trigger={(tp) => (
          <IconButton {...tp} size="sm" data-menu={nombre} label={opciones}>
            <Icon name="ellipsis" size={14} />
          </IconButton>
        )}
      >
        {menu.map((m, i) => (
          <MenuItem
            key={m.rotulo}
            size="sm"
            danger={i === menu.length - 1}
            aria-disabled={trabajando || undefined}
            class={trabajando ? 'opacity-40' : undefined}
            onClick={() => {
              if (!trabajando) void m.hacer();
            }}
          >
            {m.rotulo}
          </MenuItem>
        ))}
      </Dropdown>
    </li>
  );
}
