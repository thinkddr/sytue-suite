/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los efectos con que una página entra al presentar (ISO 32000-1 §12.4.4), instante a
 * instante. Las dos páginas llenan la pantalla y todo va en fracciones de ella. Fyne:
 * `transiciones.go`, que tiene que decir lo mismo.
 */
import type { Transicion } from './api';

/** [x, y, ancho, alto]. */
export type Trozo = [number, number, number, number];

interface Capa {
  /** Cuánto está corrida. */
  dx: number;
  dy: number;
  escala: number;
}

export interface Fotograma {
  /** Lo que se ve de la que entra; sin él, entera. */
  recorte?: Trozo[];
  /** Lo opaca que es la que entra. */
  opacidad: number;
  entra: Capa;
  sale: Capa;
  /** La que se va pasa por delante de la que entra. */
  saleDelante: boolean;
}

/** Bandas de «Blinds», y celdas a lo ancho y a lo alto de «Dissolve» y «Glitter». */
const BANDAS = 8;
const CELDAS = [32, 20] as const;

/** Hacia dónde va, con la `y` hacia abajo. */
const RUMBO: Record<number, [number, number]> = {
  0: [1, 0],
  90: [0, -1],
  180: [-1, 0],
  270: [0, 1],
};

const quieta: Capa = { dx: 0, dy: 0, escala: 1 };
const corrida = ([x, y]: [number, number], cuanto: number, escala = 1): Capa => ({
  dx: x * cuanto,
  dy: y * cuanto,
  escala,
});

/** Un número de 0 a 1 que parece al azar, y siempre el mismo para la misma celda. */
const azar = (i: number): number => {
  const x = Math.sin((i + 1) * 12.9898) * 43758.5453;
  return x - Math.floor(x);
};

function celdas(seVe: (x: number, y: number, i: number) => boolean): Trozo[] {
  const [columnas, filas] = CELDAS;
  const out: Trozo[] = [];
  for (let f = 0; f < filas; f++)
    for (let c = 0; c < columnas; c++)
      if (seVe((c + 0.5) / columnas, (f + 0.5) / filas, f * columnas + c))
        out.push([c / columnas, f / filas, 1 / columnas, 1 / filas]);
  return out;
}

const tumbar = ([x, y, a, b]: Trozo): Trozo => [y, x, b, a];

/** Cómo se ven las dos páginas en `t`, de 0 a 1. */
export function fotograma(tr: Transicion, t: number): Fotograma {
  const f: Fotograma = { opacidad: 1, entra: quieta, sale: quieta, saleDelante: false };
  const rumbo = RUMBO[tr.grados ?? 0] ?? [0, 0];
  const recorte = (trozos: Trozo[]): Fotograma => ({
    ...f,
    recorte: tr.vertical ? trozos.map(tumbar) : trozos,
  });
  switch (tr.estilo) {
    case 'Split':
      return recorte(
        tr.hacia_fuera
          ? [[0, (1 - t) / 2, 1, t]]
          : [
              [0, 0, 1, t / 2],
              [0, 1 - t / 2, 1, t / 2],
            ],
      );
    case 'Blinds':
      return recorte(
        Array.from({ length: BANDAS }, (_, i): Trozo => [0, i / BANDAS, 1, t / BANDAS]),
      );
    case 'Box':
      return recorte(
        tr.hacia_fuera
          ? [[(1 - t) / 2, (1 - t) / 2, t, t]]
          : [
              [0, 0, 1, t / 2],
              [0, 1 - t / 2, 1, t / 2],
              [0, t / 2, t / 2, 1 - t],
              [1 - t / 2, t / 2, t / 2, 1 - t],
            ],
      );
    case 'Wipe': {
      const [x, y] = rumbo;
      return recorte([[x < 0 ? 1 - t : 0, y < 0 ? 1 - t : 0, x === 0 ? 1 : t, y === 0 ? 1 : t]]);
    }
    case 'Dissolve':
      return recorte(celdas((_x, _y, i) => azar(i) < t));
    case 'Glitter': {
      // Una banda de celdas sueltas que cruza la página.
      const [x, y] = tr.grados === 315 ? [0.5, 0.5] : rumbo;
      return recorte(celdas((cx, cy, i) => (cx * x + cy * y) * 0.7 + azar(i) * 0.3 < t));
    }
    case 'Push':
      return { ...f, entra: corrida(rumbo, t - 1), sale: corrida(rumbo, t) };
    case 'Cover':
      return { ...f, entra: corrida(rumbo, t - 1) };
    case 'Uncover':
      return { ...f, sale: corrida(rumbo, t), saleDelante: true };
    case 'Fly': {
      const escala = tr.escala || 1;
      if (tr.grados === -1 && escala === 1) return { ...f, opacidad: t }; // sin adónde ir
      return tr.hacia_fuera
        ? { ...f, sale: corrida(rumbo, t, 1 + (escala - 1) * t), saleDelante: true }
        : { ...f, entra: corrida(rumbo, t - 1, escala + (1 - escala) * t) };
    }
    default:
      return { ...f, opacidad: t };
  }
}

/** El `clip-path` de esos trozos en una caja de ese tamaño. */
export const comoClip = (trozos: Trozo[], ancho: number, alto: number): string =>
  `path('${trozos
    .map(([x, y, a, b]) => `M${x * ancho} ${y * alto}h${a * ancho}v${b * alto}h${-a * ancho}z`)
    .join('')}M0 0z')`;

/** Quien pide menos movimiento no ve los efectos, y las páginas no pasan solas. */
export const menosMovimiento = (): boolean =>
  window.matchMedia?.('(prefers-reduced-motion: reduce)').matches ?? false;

/**
 * Lleva las dos capas por el efecto, instante a instante, y las deja sin tocar al acabar o al
 * pararlo con lo que devuelve. Sin `sale`, la que entra lo hace sobre lo que haya debajo.
 */
export function correrEfecto(
  tr: Transicion,
  { entra, sale }: { entra: HTMLElement; sale: HTMLElement | null },
  medida: () => { ancho: number; alto: number },
  alAcabar: () => void,
  curva: (t: number) => number = (t) => t,
): () => void {
  const dura = (tr.segundos ?? 0) * 1000;
  const empieza = performance.now();
  let id = 0;
  const limpiar = (): void => {
    for (const e of [entra, sale])
      if (e) Object.assign(e.style, { transform: '', opacity: '', clipPath: '', zIndex: '' });
  };
  const mover = ({ dx, dy, escala }: Capa): string =>
    `translate(${dx * 100}%, ${dy * 100}%) scale(${escala})`;
  const pintar = (): void => {
    const va = Math.min(1, (performance.now() - empieza) / dura);
    const f = fotograma(tr, curva(va));
    const { ancho, alto } = medida();
    entra.style.transform = mover(f.entra);
    entra.style.opacity = String(f.opacidad);
    entra.style.clipPath = f.recorte ? comoClip(f.recorte, ancho, alto) : '';
    if (sale) {
      sale.style.transform = mover(f.sale);
      sale.style.zIndex = f.saleDelante ? '1' : '';
    }
    if (va < 1) {
      id = requestAnimationFrame(pintar);
      return;
    }
    limpiar();
    alAcabar();
  };
  pintar();
  return () => {
    cancelAnimationFrame(id);
    limpiar();
  };
}
