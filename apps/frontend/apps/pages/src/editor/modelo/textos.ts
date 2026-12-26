/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Recorrido del IR guiado por la tabla de campos de `@sytue/pages-render` (la misma que usa el
 * validador): un solo sitio que sabe dónde hay textos, enlaces e imágenes. Escrito a mano, con un
 * `switch` por tipo, un bloque nuevo se quedaría fuera de «buscar y reemplazar» sin que nadie lo
 * viera. Lo que no cambia conserva su referencia: así se sabe si hubo cambios sin comparar textos.
 */

import {
  CAMPOS_NODO,
  CAMPOS_OBJETO,
  type Enlace,
  type Id,
  type ImagenRef,
  type Nodo,
  type Seccion,
  type Sitio,
  type Textos,
  type TextosRicos,
} from '@sytue/pages-render';

/** Dónde está lo que se visita: su página y su bloque (los más cercanos) y su ruta en el IR. */
export interface Lugar {
  pagina: Id | null;
  nodo: Id | null;
  ruta: string;
}

export interface Visita {
  textos?: (v: Textos, lugar: Lugar) => Textos;
  ricos?: (v: TextosRicos, lugar: Lugar) => TextosRicos;
  enlace?: (v: Enlace, lugar: Lugar) => Enlace;
  imagen?: (v: ImagenRef, lugar: Lugar) => ImagenRef;
}

type Objeto = Record<string, unknown>;
type Tabla = Readonly<Record<string, string>>;
const OBJETOS = CAMPOS_OBJETO as unknown as Readonly<Record<string, Tabla>>;
const NODOS = CAMPOS_NODO as unknown as Readonly<Record<string, Tabla>>;

function campos(v: Objeto, tabla: Tabla, visita: Visita, lugar: Lugar): Objeto {
  let salida = v;
  for (const [clave, descriptor] of Object.entries(tabla)) {
    // Un `slug` es una dirección, no un texto: cambiarlo rompería enlaces de fuera.
    if (clave === 'slug' || v[clave] === undefined) continue;
    const nuevo = mapear(v[clave], descriptor, visita, {
      ...lugar,
      ruta: `${lugar.ruta}/${clave}`,
    });
    if (nuevo !== v[clave]) {
      if (salida === v) salida = { ...v };
      salida[clave] = nuevo;
    }
  }
  return salida;
}

function lista<T>(v: readonly T[], fn: (x: T, i: number) => T): readonly T[] {
  const nueva = v.map(fn);
  return nueva.some((x, i) => x !== v[i]) ? nueva : v;
}

function mapear(v: unknown, descriptor: string, visita: Visita, lugar: Lugar): unknown {
  if (v === null || v === undefined) return v;
  const [cabeza = '', ...resto] = descriptor
    .replace(/!$/, '')
    .replace(/\|null$/, '')
    .split(':');
  const hijo = resto.join(':');
  switch (cabeza) {
    case 'textos':
      return visita.textos ? visita.textos(v, lugar) : v;
    case 'ricos': {
      let ricos = v as TextosRicos;
      const { enlace } = visita;
      if (enlace) {
        ricos = mapaDe(ricos as Record<string, NonNullable<TextosRicos['es']>>, (tramos) =>
          lista(tramos, (t) => {
            if (!t.link) return t;
            const link = enlace(t.link, lugar);
            return link === t.link ? t : { ...t, link };
          }),
        ) as TextosRicos;
      }
      return visita.ricos ? visita.ricos(ricos, lugar) : ricos;
    }
    case 'u':
      if (hijo === 'enlace' && visita.enlace) return visita.enlace(v as Enlace, lugar);
      if (hijo === 'imagen' && visita.imagen) return visita.imagen(v as ImagenRef, lugar);
      return v;
    case 'fondo':
      return typeof v === 'string'
        ? v
        : campos(v as Objeto, OBJETOS.fondo_imagen ?? {}, visita, lugar);
    case 'nodo': {
      const nodo = v as Nodo | Seccion;
      return campos(v as Objeto, NODOS[nodo.type] ?? {}, visita, { ...lugar, nodo: nodo.id });
    }
    case 'o':
      return campos(
        v as Objeto,
        OBJETOS[hijo] ?? {},
        visita,
        hijo === 'pagina' ? { ...lugar, pagina: (v as { id: Id }).id } : lugar,
      );
    case 'a':
      return lista(v as unknown[], (x, i) =>
        mapear(x, hijo, visita, { ...lugar, ruta: `${lugar.ruta}/${i}` }),
      );
    case 'm':
      return mapaDe(v as Objeto, (x, k) =>
        mapear(x, hijo, visita, { ...lugar, ruta: `${lugar.ruta}/${k}` }),
      );
    default:
      return v;
  }
}

function mapaDe<T>(v: Record<string, T>, fn: (x: T, k: string) => unknown): Record<string, T> {
  let salida = v;
  for (const [k, x] of Object.entries(v)) {
    const nuevo = fn(x, k) as T;
    if (nuevo !== x) {
      if (salida === v) salida = { ...v };
      salida[k] = nuevo;
    }
  }
  return salida;
}

/** Cambia los textos, enlaces e imágenes de todo el sitio, componentes guardados incluidos. */
export function mapearSitio(ir: Sitio, visita: Visita): Sitio {
  return mapear(ir, 'o:sitio', visita, { pagina: null, nodo: null, ruta: '' }) as Sitio;
}

/** Lo mismo, en un bloque suelto con todo lo que cuelga de él. */
export function mapearNodo<T extends Nodo | Seccion>(nodo: T, visita: Visita): T {
  return mapear(nodo, 'nodo', visita, { pagina: null, nodo: null, ruta: '' }) as T;
}
