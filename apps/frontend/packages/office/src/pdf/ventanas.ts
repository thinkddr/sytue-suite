/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La vista dividida: el mismo documento en varias ventanas, cada una con su página y su zoom.
 * El documento, sus dibujos y lo que se le hace siguen siendo uno; aquí solo está por dónde se
 * mira. Una es la activa: a ella va lo que mandan la cinta, los paneles y el teclado.
 * Fyne: `ventanas.go`.
 */
import { useCallback, useRef, useState } from 'preact/hooks';
import { anclar, type Ancla } from './anclaZoom';
import type { Pagina } from './api';
import type { Ajuste, Sitio } from './visor';

/** Cómo se parte la vista; vacío, no se parte. */
export type Division = '' | 'lados' | 'altos';
export const DIVISIONES: readonly Division[] = ['', 'lados', 'altos'];

/** Por dónde se mira el documento en una ventana. */
export interface Ventana {
  id: number;
  zoom: number;
  ajuste: Ajuste;
  /** Sube cada vez que se pide un ajuste, aunque sea el que ya hay. */
  encuadre: number;
  // Dos hojas por fila. No se guarda en la URL: es una preferencia de lectura de este rato, no
  // del documento.
  dosPaginas: boolean;
  pagina: number;
  /** Lo que no se mueve al cambiar el zoom; en la que se abre al dividir, lo que se veía. */
  ancla: Ancla | null;
  /** La página que se veía al abrirla dividiendo; 0, la que se abre con el documento. */
  desde: number;
}

/** Las hojas dibujadas, en su orden. */
export const hojasDe = (cont: HTMLElement): HTMLElement[] => [
  ...cont.querySelectorAll<HTMLElement>('[data-pagina]'),
];

/** Lo que hay bajo el cursor o, sin él, arriba y en medio. */
export function anclaEn(
  cont: HTMLElement,
  punto?: { clientX: number; clientY: number },
): Ancla | null {
  const caja = cont.getBoundingClientRect();
  return anclar(
    cont,
    hojasDe(cont),
    punto ? punto.clientX - caja.left : cont.clientWidth / 2,
    punto ? punto.clientY - caja.top : 0,
  );
}

/** Lo mismo, de la página que se mira, para que siga siendo esa aunque cambien las filas. */
export function anclaEnLaPagina(cont: HTMLElement, pagina: number): Ancla | null {
  const hojas = hojasDe(cont);
  const hoja = hojas.findIndex((h) => Number(h.dataset.pagina) === pagina);
  const ancla = hoja < 0 ? null : anclar(cont, [hojas[hoja]!], cont.clientWidth / 2, 0);
  return ancla && { ...ancla, hoja, seMira: true };
}

/** El menor zoom, al alejar y al ajustar: una ventana puede quedar más estrecha que su margen. */
export const ZOOM_MINIMO = 0.15;

const paginaDe = (n: Node | null): number => {
  const el = n instanceof Element ? n : n?.parentElement;
  return Number(el?.closest<HTMLElement>('[data-pagina]')?.dataset.pagina ?? 0);
};

/**
 * Las páginas con el dibujo puesto: las que caben en la ventana y unas pocas alrededor. Con un
 * libro de 285 puesto entero, el navegador llegaba a los 6 GB. Donde se escribe o hay texto
 * seleccionado no se quita. Los campos y lo hallado siguen en todas, para llegar a ellos.
 */
export function lasPuestas(v: Ventana, paginas: readonly Pagina[]): (n: number) => boolean {
  // La vista se puede girar: cuenta el lado corto.
  const alto = Math.min(...paginas.map((p) => Math.min(p.ancho, p.alto))) * v.zoom;
  const cerca = Math.ceil(window.innerHeight / alto) * (v.dosPaginas ? 2 : 1) + 4;
  const s = document.getSelection();
  const cogidas = s && !s.isCollapsed ? [paginaDe(s.anchorNode), paginaDe(s.focusNode)] : [0, 0];
  const [desde, hasta] = [Math.min(...cogidas), Math.max(...cogidas)];
  const enfocada = paginaDe(document.activeElement);
  return (n) =>
    Math.abs(n - v.pagina) <= cerca || n === enfocada || (desde > 0 && n >= desde && n <= hasta);
}

type Cambio = Partial<Ventana> | ((v: Ventana) => Partial<Ventana>);

export function useVentanas(sitio: Sitio | undefined) {
  const [{ division, lista, activa }, setEstado] = useState<{
    division: Division;
    lista: readonly Ventana[];
    /** Su `id`. */
    activa: number;
  }>(() => ({
    division: '',
    lista: [
      {
        id: 0,
        zoom: sitio?.zoom ?? 1,
        ajuste: sitio?.ajuste ?? 'ancho',
        encuadre: 0,
        dosPaginas: false,
        pagina: 1,
        ancla: null,
        desde: 0,
      },
    ],
    activa: 0,
  }));
  /** El desplazador de la activa. */
  const scrollRef = useRef<HTMLDivElement>(null);

  /** Cambia la activa o, si se dice, otra. */
  const cambiar = useCallback((cambio: Cambio, id?: number) => {
    setEstado((e) => {
      const v = e.lista.find((x) => x.id === (id ?? e.activa));
      if (!v) return e;
      const suyo = typeof cambio === 'function' ? cambio(v) : cambio;
      // Lo mismo no vuelve a pintar el documento: al desplazarse llega en cada fotograma.
      if (Object.entries(suyo).every(([k, x]) => v[k as keyof Ventana] === x)) return e;
      return { ...e, lista: e.lista.map((x) => (x === v ? { ...v, ...suyo } : x)) };
    });
  }, []);
  const activar = useCallback((id: number, cont: HTMLDivElement | null) => {
    scrollRef.current = cont;
    setEstado((e) => (e.activa === id ? e : { ...e, activa: id }));
  }, []);
  /** La que se abre empieza donde está la activa; al dejar de dividir se queda la activa. */
  const dividir = useCallback((como: Division) => {
    const cont = scrollRef.current;
    const ancla = cont && anclaEn(cont);
    setEstado((e) => {
      const esta = e.lista.find((v) => v.id === e.activa)!;
      if (como === '') return { ...e, division: como, lista: [esta] };
      const id = Math.max(...e.lista.map((v) => v.id)) + 1;
      const lista =
        e.lista.length > 1 ? e.lista : [esta, { ...esta, id, ancla, desde: esta.pagina }];
      return { ...e, division: como, lista };
    });
  }, []);
  const ponerPagina = useCallback((pagina: number) => cambiar({ pagina }), [cambiar]);

  return {
    division,
    dividir,
    lista,
    activa: lista.find((v) => v.id === activa)!,
    activar,
    cambiar,
    ponerPagina,
    scrollRef,
  };
}
export type Ventanas = ReturnType<typeof useVentanas>;
