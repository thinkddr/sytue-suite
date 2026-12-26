/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Dos documentos uno al lado del otro: lo que dice el motor que cambia, puesto como lo gasta la
 * pantalla (qué hay en cada página, en qué fila está), y las cuentas de dónde cae cada fila. Las
 * páginas se cuentan desde uno.
 */
import { semantic } from '@sytue/config';
import type { DocsKey, DocsT } from '../i18n';
import { rectEnSVG, type Pagina } from './api';
import { claveDeTipo } from './tipos';

/** El de la izquierda y el de la derecha. */
export type Lado = 'a' | 'b';
export const LADOS = ['a', 'b'] as const satisfies readonly Lado[];
export type Zona = [number, number, number, number];
export type Hace = 'quitado' | 'anadido' | 'cambiado' | 'movido';

export interface LadoDelCambio {
  texto?: string;
  /** Donde no dice nada, una zona sin anchura: por donde iría. */
  sitios?: { pagina: number; zonas: Zona[] }[];
}

/** Los tipos son los del JSON de `pdf.CompararLado`. */
export interface CambioComparado {
  /** `dibujo`: rayas, colores o tipo de letra. Uno por fila, sin texto. */
  tipo: 'texto' | 'imagen' | 'campo' | 'comentario' | 'dibujo';
  hace: Hace;
  /** En la cabecera o en el pie. */
  adorno?: boolean;
  /** El nombre del campo del formulario. */
  campo?: string;
  /** La del comentario, como la llama la norma: `Highlight`. */
  clase?: string;
  /** Lo que lo rodea, igual en los dos. */
  antes?: string;
  despues?: string;
  a: LadoDelCambio;
  b: LadoDelCambio;
}

export interface FilaComparada {
  a?: number;
  b?: number;
  cambios?: number;
  /** La que está sola no tiene nada del otro documento. Si no, es que el texto ocupa más. */
  nueva?: boolean;
}

export interface ComparacionLado {
  paginas_a: number;
  paginas_b: number;
  leidas?: number;
  filas: FilaComparada[];
  cambios: CambioComparado[];
  hay_mas?: boolean;
  sin_texto_a?: number[];
  sin_texto_b?: number[];
  /** De cuántas filas solo se ha comparado lo que dicen. */
  sin_dibujos?: number;
  /** Las páginas del primero, si es una versión que se firmó. */
  hojas_a?: Pagina[];
  iguales: boolean;
}

/** Por lo que se filtra. Cada cambio es de una y solo de una. */
export const CLASES = [
  { id: 'texto', clave: 'pdf.dialog.comparar.modo.texto' },
  { id: 'imagen', clave: 'pdf.space.images' },
  { id: 'campo', clave: 'pdf.panel.fields' },
  { id: 'comentario', clave: 'pdf.panel.comments' },
  { id: 'dibujo', clave: 'pdf.compare.drawings' },
  { id: 'adorno', clave: 'group.headerFooter' },
  { id: 'movido', clave: 'pdf.compare.moved' },
  { id: 'pagina', clave: 'pdf.panel.pages' },
] as const satisfies readonly { id: string; clave: DocsKey }[];
export type Clase = (typeof CLASES)[number]['id'];

export interface Cambio extends Omit<CambioComparado, 'tipo'> {
  tipo: CambioComparado['tipo'] | 'pagina';
  filtro: Clase;
  /** Las filas en que está cada lado; sin sitio, ninguna. */
  filas: Record<Lado, number | undefined>;
}

export interface Cotejo extends Omit<ComparacionLado, 'cambios'> {
  cambios: Cambio[];
  /** La fila de cada página. */
  filaDe: Record<Lado, ReadonlyMap<number, number>>;
  /** Lo que hay en cada página, con su número de orden. */
  enPagina: Record<Lado, ReadonlyMap<number, { cual: number; zonas: Zona[] }[]>>;
}

const AL_REVES: Record<Hace, Hace> = {
  quitado: 'anadido',
  anadido: 'quitado',
  cambiado: 'cambiado',
  movido: 'movido',
};

/** Lo mismo con los dos documentos cambiados de sitio. */
const delReves = (r: ComparacionLado): ComparacionLado => ({
  ...r,
  paginas_a: r.paginas_b,
  paginas_b: r.paginas_a,
  sin_texto_a: r.sin_texto_b ?? [],
  sin_texto_b: r.sin_texto_a ?? [],
  filas: r.filas.map(({ a, b, ...f }) => ({ ...f, ...(b && { a: b }), ...(a && { b: a }) })),
  cambios: r.cambios.map((c) => ({ ...c, hace: AL_REVES[c.hace], a: c.b, b: c.a })),
});

/** El lado que se mira primero: donde está lo que se dice, que en lo quitado es el de antes. */
export const principal = (c: Pick<Cambio, 'hace' | 'filas'>): Lado => {
  const lado = c.hace === 'quitado' ? 'a' : 'b';
  return c.filas[lado] === undefined ? (lado === 'a' ? 'b' : 'a') : lado;
};

const enFilas = ({ filas: { a, b } }: Cambio) => [a, b].filter((f) => f !== undefined);

/** Qué página va con cuál, «1-1 0-2 2-3», para compararlas por su aspecto. */
export const parejasDe = (filas: readonly FilaComparada[]): string =>
  filas.map(({ a = 0, b = 0 }) => `${a}-${b}`).join(' ');

export function cotejar(comparado: ComparacionLado, alReves = false): Cotejo {
  const r = alReves ? delReves(comparado) : comparado;
  const filaDe = { a: new Map<number, number>(), b: new Map<number, number>() };
  r.filas.forEach((f, i) => {
    for (const l of LADOS) if (f[l]) filaDe[l].set(f[l], i);
  });
  const filaDelLado = (c: CambioComparado, l: Lado) => filaDe[l].get(c[l].sitios?.[0]?.pagina ?? 0);
  const cambios: Cambio[] = r.cambios.map((c) => ({
    ...c,
    filtro: c.adorno ? 'adorno' : c.hace === 'movido' ? 'movido' : c.tipo,
    filas: { a: filaDelLado(c, 'a'), b: filaDelLado(c, 'b') },
  }));
  // Una página en blanco que está solo en uno no tiene nada que cambie: se dice ella.
  r.filas.forEach((f, i) => {
    if (!f.nueva || f.cambios) return;
    const l = f.a ? 'a' : 'b';
    const suya: Cambio = {
      tipo: 'pagina',
      filtro: 'pagina',
      hace: l === 'a' ? 'quitado' : 'anadido',
      a: {},
      b: {},
      [l]: { sitios: [{ pagina: f[l]!, zonas: [] }] },
      filas: { a: undefined, b: undefined, [l]: i },
    };
    const detras = cambios.findIndex((c) => Math.min(...enFilas(c)) > i);
    cambios.splice(detras < 0 ? cambios.length : detras, 0, suya);
  });
  type Marcadas = Map<number, { cual: number; zonas: Zona[] }[]>;
  const enPagina: Record<Lado, Marcadas> = { a: new Map(), b: new Map() };
  cambios.forEach((c, cual) => {
    for (const l of LADOS) {
      for (const { pagina, zonas } of c[l].sitios ?? []) {
        const suyas = enPagina[l].get(pagina) ?? [];
        suyas.push({ cual, zonas });
        enPagina[l].set(pagina, suyas);
      }
    }
  });
  return { ...r, cambios, filaDe, enPagina };
}

/** Las páginas de un lado en las que está, sin repetir. */
export const paginasDelCambio = (c: Cambio, l: Lado): number[] => [
  ...new Set((c[l].sitios ?? []).map((s) => s.pagina)),
];

/** Lo que se ha movido, o cambia de una fila a otra, no se ve entero de una vez. */
export const estaEnDosFilas = ({ hace, filas: { a, b } }: Cambio): boolean =>
  (hace === 'movido' || hace === 'cambiado') && a !== undefined && b !== undefined && a !== b;

/**
 * Cómo se marca cada cosa: el color, que es el mismo en el papel blanco, en el sepia y en el
 * oscuro (más de 3:1 en los tres), y una raya distinta para quien no lo distinga.
 */
export const MARCAS: Record<
  Hace,
  { color: string; raya: 'tachado' | 'solid' | 'dashed' | 'dotted'; clave: DocsKey; clase: string }
> = {
  quitado: {
    color: semantic.danger.base,
    raya: 'tachado',
    clave: 'pdf.compare.removed',
    clase: 'text-danger-text',
  },
  anadido: {
    color: semantic.success.base,
    raya: 'solid',
    clave: 'pdf.compare.added',
    clase: 'text-success-text',
  },
  cambiado: {
    color: semantic.warning.base,
    raya: 'dashed',
    clave: 'pdf.compare.changed',
    clase: 'text-warning-text',
  },
  movido: {
    color: semantic.info.base,
    raya: 'dotted',
    clave: 'pdf.compare.moved',
    clase: 'text-info-text',
  },
};

/** De qué es, si no es texto del documento. */
export function claveDeCambio(c: Cambio): DocsKey | null {
  if (c.tipo === 'imagen') return 'drawing.node.image';
  if (c.tipo === 'campo') return 'common.field';
  if (c.tipo === 'comentario') return claveDeTipo(c.clase ?? '');
  if (c.tipo === 'dibujo') return 'pdf.compare.drawings';
  return c.adorno ? 'group.headerFooter' : null;
}

/** El cambio en una frase, para quien no ve la página. */
export function enUnaFrase(c: Cambio, t: DocsT): string {
  if (c.tipo === 'pagina') {
    return t(c.hace === 'quitado' ? 'pdf.compare.pageRemoved' : 'pdf.compare.pageAdded');
  }
  const tipo = claveDeCambio(c);
  const [de, a] = [c.a.texto, c.b.texto];
  const dice = c.hace === 'cambiado' ? [de, a].filter(Boolean).join(' → ') : a || de;
  return [[t(MARCAS[c.hace].clave), tipo && t(tipo)].filter(Boolean).join(' · '), c.campo, dice]
    .filter(Boolean)
    .join(': ');
}

/* --- Dónde cae cada fila --------------------------------------------------- */

export interface Medidas {
  /** Píxeles por punto en cada fila: el mismo para sus dos páginas. */
  escalas: number[];
  /** Dónde empieza cada una; al final, dónde acaba la última. */
  cimas: number[];
  /** Lo que ocupa el nombre de la página, encima de ella. */
  rotulo: number;
}

/**
 * Cada fila llena el ancho de la columna con la página más ancha de las dos, así que una apaisada
 * se ve entera y las dos de una fila se ven del mismo tamaño.
 */
export function medir(
  filas: readonly FilaComparada[],
  paginas: Record<Lado, readonly Pick<Pagina, 'ancho' | 'alto'>[]>,
  { ancho, rotulo, hueco }: { ancho: number; rotulo: number; hueco: number },
): Medidas {
  const escalas: number[] = [];
  const cimas = [0];
  for (const f of filas) {
    const suyas = LADOS.map((l) => paginas[l][(f[l] ?? 0) - 1]).filter((p) => p !== undefined);
    const escala = ancho / Math.max(1, ...suyas.map((p) => p.ancho));
    escalas.push(escala);
    cimas.push(cimas.at(-1)! + rotulo + hueco + escala * Math.max(0, ...suyas.map((p) => p.alto)));
  }
  return { escalas, cimas, rotulo };
}

/** Las filas que asoman entre esas dos alturas: desde la primera, y hasta sin contar la última. */
export function filasEntre({ cimas }: Medidas, desde: number, hasta: number): [number, number] {
  const n = cimas.length - 1;
  let ini = 0;
  while (ini < n - 1 && cimas[ini + 1]! <= desde) ini++;
  let fin = ini;
  while (fin < n && cimas[fin]! < hasta) fin++;
  return [ini, fin];
}

/** Un punto del documento que no cambia de sitio al cambiar el tamaño: el rótulo no se amplía. */
export interface Punto {
  fila: number;
  /** Píxeles dentro del rótulo, y puntos de la página por debajo de él. */
  delRotulo: number;
  puntos: number;
}

export function puntoEn(m: Medidas, y: number): Punto {
  const [fila] = filasEntre(m, y, y);
  const dentro = y - m.cimas[fila]!;
  const delRotulo = Math.min(dentro, m.rotulo);
  return { fila, delRotulo, puntos: (dentro - delRotulo) / (m.escalas[fila] ?? 1) };
}

export const alturaDe = (m: Medidas, { fila, delRotulo, puntos }: Punto): number =>
  (m.cimas[fila] ?? 0) + delRotulo + puntos * (m.escalas[fila] ?? 1);

/** La caja que junta esas zonas de una página, en puntos y desde arriba a la izquierda. */
export function cajaDe(
  p: Pagina,
  zonas: readonly Zona[],
): { x: number; y: number; ancho: number; alto: number } | null {
  if (zonas.length === 0) return null;
  const cajas = zonas.map((z) => rectEnSVG(p, z));
  const x = Math.min(...cajas.map((c) => c.x));
  const y = Math.min(...cajas.map((c) => c.y));
  return {
    x,
    y,
    ancho: Math.max(...cajas.map((c) => c.x + c.ancho)) - x,
    alto: Math.max(...cajas.map((c) => c.y + c.alto)) - y,
  };
}
