/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La vista dividida: el mismo documento en varias ventanas, cada una con su página y su zoom.
 * El documento, sus dibujos y lo que se le hace siguen siendo uno; aquí solo está por dónde se
 * mira. Una es la activa: a ella va lo que mandan la cinta, los paneles y el teclado. En cuatro van
 * como en una hoja de cálculo: las de una fila se desplazan juntas a lo alto, las de una columna a
 * lo ancho, y el zoom es uno.
 * Fyne: `ventanas.go`.
 */
import { useCallback, useRef, useState } from 'preact/hooks';
import { anclar, type Ancla } from './anclaZoom';
import type { Pagina } from './api';
import type { Ajuste, Sitio } from './visor';

/** Cómo se parte la vista; vacío, no se parte. */
export type Division = '' | 'lados' | 'altos' | 'cuatro';
export const DIVISIONES: readonly Division[] = ['', 'lados', 'altos', 'cuatro'];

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

const paginaDe = (n: Node | null): number => {
  const el = n instanceof Element ? n : n?.parentElement;
  return Number(el?.closest<HTMLElement>('[data-pagina]')?.dataset.pagina ?? 0);
};

/**
 * La página que cruza `centro` (coordenada vertical del desplazador). Usa búsqueda binaria para no
 * leer `offsetTop`/`offsetHeight` de todas las hojas en cada fotograma de scroll. Si hay dos hojas
 * a la misma altura (vista doble), prefiere la que ya se miraba (`actual`).
 */
export function hojaEn(
  hojas: ArrayLike<HTMLElement>,
  centro: number,
  actual: number,
): number | null {
  const n = hojas.length;
  if (n === 0) return null;
  const cruza = (h: HTMLElement): boolean =>
    h.offsetTop <= centro && h.offsetTop + h.offsetHeight >= centro;
  let lo = 0;
  let hi = n - 1;
  let hallada = -1;
  while (lo <= hi) {
    const mid = (lo + hi) >>> 1;
    const h = hojas[mid]!;
    const top = h.offsetTop;
    if (centro < top) {
      hi = mid - 1;
    } else if (centro > top + h.offsetHeight) {
      lo = mid + 1;
    } else {
      hallada = mid;
      break;
    }
  }
  // En vista doble con alturas distintas en la misma fila, una hoja más baja a la derecha
  // puede quedar por encima de `centro` mientras su pareja de la izquierda sí lo cruza.
  if (hallada < 0) {
    for (let i = Math.min(n - 1, lo); i >= Math.max(0, lo - 2); i--) {
      if (cruza(hojas[i]!)) {
        hallada = i;
        break;
      }
    }
  }
  if (hallada < 0) return null;
  let desde = hallada;
  while (desde > 0 && cruza(hojas[desde - 1]!)) desde--;
  let hasta = hallada;
  while (hasta + 1 < n && cruza(hojas[hasta + 1]!)) hasta++;
  for (let i = desde; i <= hasta; i++) {
    const num = Number(hojas[i]!.dataset.pagina);
    if (num === actual) return num;
  }
  return Number(hojas[desde]!.dataset.pagina);
}

/**
 * Las páginas con el dibujo puesto: las que caben en la ventana y unas `vecinas` a cada lado. Con
 * un libro de 285 puesto entero, el navegador llegaba a los 6 GB. Donde se escribe o hay texto
 * seleccionado no se quita. Los campos y lo hallado siguen en todas, para llegar a ellos.
 */
export function lasPuestas(
  v: Ventana,
  paginas: readonly Pagina[],
  vecinas: number,
  altoVentana = window.innerHeight,
): (n: number) => boolean {
  // La vista se puede girar: cuenta el lado corto. Y la página de la ventana es la de en medio.
  const alto = Math.min(...paginas.map((p) => Math.min(p.ancho, p.alto))) * v.zoom;
  const cerca = Math.ceil(altoVentana / 2 / alto) * (v.dosPaginas ? 2 : 1) + vecinas;
  const s = document.getSelection();
  const cogidas = s && !s.isCollapsed ? [paginaDe(s.anchorNode), paginaDe(s.focusNode)] : [0, 0];
  const [desde, hasta] = [Math.min(...cogidas), Math.max(...cogidas)];
  const enfocada = paginaDe(document.activeElement);
  return (n) =>
    Math.abs(n - v.pagina) <= cerca || n === enfocada || (desde > 0 && n >= desde && n <= hasta);
}

type Eje = 'scrollTop' | 'scrollLeft';
/** Lo que en cuatro es de todas. */
const DE_TODAS = ['zoom', 'ajuste', 'encuadre', 'dosPaginas'] as const;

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
  /** Los de todas, por su `id`. */
  const suyos = useRef(new Map<number, HTMLDivElement>()).current;

  /** Cambia la activa o, si se dice, otra. */
  const cambiar = useCallback(
    (cambio: Cambio, id?: number) => {
      setEstado((e) => {
        const idx = e.lista.findIndex((x) => x.id === (id ?? e.activa));
        const v = e.lista[idx];
        if (!v) return e;
        const suyo = typeof cambio === 'function' ? cambio(v) : cambio;
        // En cuatro, la pareja de fila comparte altura y zoom: llevar su página en el mismo
        // `setEstado` evita un segundo repintado entero cuando llega su evento `scroll`.
        const parejaFila =
          e.division === 'cuatro' && 'pagina' in suyo ? e.lista[idx ^ 1] : undefined;
        // Lo mismo no vuelve a pintar el documento: al desplazarse llega en cada fotograma.
        if (
          Object.entries(suyo).every(([k, x]) => v[k as keyof Ventana] === x) &&
          (!parejaFila || parejaFila.pagina === suyo.pagina)
        ) {
          return e;
        }
        const deTodas = Object.fromEntries(
          DE_TODAS.filter((k) => e.division === 'cuatro' && k in suyo).map((k) => [k, suyo[k]]),
        );
        const conLaSuya = (x: Ventana) => {
          const cont = suyos.get(x.id);
          return 'zoom' in deTodas && cont ? { ancla: anclaEn(cont) } : {};
        };
        return {
          ...e,
          lista: e.lista.map((x) => {
            if (x === v) return { ...v, ...suyo };
            const mas =
              x === parejaFila && suyo.pagina !== undefined ? { pagina: suyo.pagina } : {};
            return { ...x, ...deTodas, ...mas, ...conLaSuya(x) };
          }),
        };
      });
    },
    [suyos],
  );
  const activar = useCallback(
    (id: number) => {
      scrollRef.current = suyos.get(id) ?? null;
      setEstado((e) => (e.activa === id ? e : { ...e, activa: id }));
    },
    [suyos],
  );
  /** La que se abre empieza donde está la activa; al dejar de dividir se queda la activa. */
  const dividir = useCallback((como: Division) => {
    const cont = scrollRef.current;
    const ancla = cont && anclaEn(cont);
    setEstado((e) => {
      const esta = e.lista.find((v) => v.id === e.activa)!;
      const id = Math.max(...e.lista.map((v) => v.id)) + 1;
      const otra = (i: number): Ventana => ({ ...esta, id: id + i, ancla, desde: esta.pagina });
      let { lista } = e;
      if (como === '') lista = [esta];
      else if (como === 'cuatro') {
        // Ajustado a una no lo está a las demás, que miden otra cosa.
        lista = [esta, otra(0), otra(1), otra(2)].map((v) => ({ ...v, ajuste: 'libre' }));
      } else if (lista.length === 1) lista = [esta, otra(0)];
      else if (lista.length === 4) {
        const enfrente = lista[lista.indexOf(esta) ^ 3]; // la que no va con ella en nada
        lista = lista.filter((v) => v === esta || v === enfrente);
      }
      return { ...e, division: como, lista };
    });
  }, []);
  /** Antes de lo que mueve las hojas en todas: cada una sigue en la que mira. */
  const anclar = useCallback(() => {
    setEstado((e) => ({
      ...e,
      lista: e.lista.map((v) => {
        const cont = suyos.get(v.id);
        return cont ? { ...v, ancla: anclaEnLaPagina(cont, v.pagina) } : v;
      }),
    }));
  }, [suyos]);
  // Lo que otra le ha puesto a cada una: su aviso de que se ha desplazado no se devuelve. Cortaría un
  // desplazamiento animado, que ya va más allá.
  const puesto = useRef(new Map<HTMLElement, Partial<Record<Eje, number>>>()).current;
  /** En cuatro, al desplazarse una lleva a la de su fila a lo alto y a la de su columna a lo ancho. */
  const llevar = (id: number) => {
    if (division !== 'cuatro') return;
    const i = lista.findIndex((v) => v.id === id);
    const de = suyos.get(id);
    for (const [k, eje] of [
      [i ^ 1, 'scrollTop'],
      [i ^ 2, 'scrollLeft'],
    ] as const) {
      const a = suyos.get(lista[k]!.id);
      const prev = de ? puesto.get(de) : undefined;
      if (!de || !a || prev?.[eje] === de[eje]) continue;
      // Si el otro eje no ha cambiado, no tocar la ventana perpendicular ni provocar reflujo.
      if (a[eje] === de[eje]) {
        if (prev?.[eje] !== undefined) puesto.set(de, { ...prev, [eje]: undefined });
        continue;
      }
      a[eje] = de[eje];
      puesto.set(de, { ...prev, [eje]: undefined });
      puesto.set(a, { ...puesto.get(a), [eje]: a[eje] });
    }
  };
  const ponerPagina = useCallback((pagina: number) => cambiar({ pagina }), [cambiar]);

  return {
    division,
    dividir,
    lista,
    activa: lista.find((v) => v.id === activa)!,
    activar,
    cambiar,
    anclar,
    ponerPagina,
    llevar,
    scrollRef,
    suyos,
  };
}
export type Ventanas = ReturnType<typeof useVentanas>;
