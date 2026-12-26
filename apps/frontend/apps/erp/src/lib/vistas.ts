/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las vistas guardadas de una lista (búsqueda, estado, orden y filtro, con un nombre) y las
 * columnas que cada cual quiere ver. Son de la persona, en su organización y en este
 * dispositivo: no cambian lo que ve nadie más. Espejo en `apps/fyne/apps/erp/recuerdos.go`,
 * con la misma forma y los mismos casos (`testdata/recuerdos.json`).
 *
 * El catálogo cambia con cada versión: un campo o un estado que ya no existe se deja fuera
 * al USAR lo guardado, sin borrarlo ni romper la lista.
 */
import type { Campo, Modelo } from '../components/tipos.js';

/** Un filtro por UN campo, por igualdad. `texto` es cómo se lee (el nombre del contacto). */
export interface FiltroCampo {
  campo: string;
  valor: string;
  texto: string;
}

export const SIN_FILTRO: FiltroCampo = { campo: '', valor: '', texto: '' };

export interface Vista {
  nombre: string;
  q: string;
  estado: string;
  orden: string;
  asc: boolean;
  filtro: FiltroCampo;
}

export const MAX_VISTAS = 20;

function cadena(v: unknown): string {
  return typeof v === 'string' ? v : '';
}

/** Lee lo guardado sin fiarse: lo que no sea una vista con nombre se ignora. */
export function vistasDe(crudo: string | null): Vista[] {
  let datos: unknown;
  try {
    datos = JSON.parse(crudo ?? '[]');
  } catch {
    return [];
  }
  if (!Array.isArray(datos)) return [];
  const out: Vista[] = [];
  for (const d of datos as unknown[]) {
    if (!d || typeof d !== 'object') continue;
    const v = d as Record<string, unknown>;
    const f = (v.filtro && typeof v.filtro === 'object' ? v.filtro : {}) as Record<string, unknown>;
    const nombre = cadena(v.nombre).trim();
    if (nombre === '' || out.some((o) => o.nombre === nombre)) continue;
    out.push({
      nombre,
      q: cadena(v.q),
      estado: cadena(v.estado),
      orden: cadena(v.orden),
      asc: v.asc === true,
      filtro: { campo: cadena(f.campo), valor: cadena(f.valor), texto: cadena(f.texto) },
    });
  }
  return out.slice(0, MAX_VISTAS);
}

/** Guarda `v` con su nombre: si ya había una que se llama así, la sustituye en su sitio. */
export function conVista(vistas: readonly Vista[], v: Vista): Vista[] {
  const i = vistas.findIndex((o) => o.nombre === v.nombre);
  if (i >= 0) return vistas.map((o, j) => (j === i ? v : o));
  return [...vistas, v].slice(-MAX_VISTAS);
}

/** ¿Se puede ordenar por esa columna? Las propias del registro y los campos del modelo. */
function ordenable(modelo: Modelo, clave: string): boolean {
  return (
    ['ref', 'estado', 'etiqueta', 'creado'].includes(clave) ||
    modelo.campos.some((c) => c.clave === clave)
  );
}

/** La vista con lo que hoy existe en el catálogo; el resto se deja como sin poner. */
export function vistaAplicable(v: Vista, modelo: Modelo): Vista {
  return {
    ...v,
    estado: modelo.estados?.some((e) => e.valor === v.estado) ? v.estado : '',
    orden: ordenable(modelo, v.orden) ? v.orden : '',
    asc: ordenable(modelo, v.orden) && v.asc,
    filtro: modelo.campos.some((c) => c.clave === v.filtro.campo) ? v.filtro : SIN_FILTRO,
  };
}

/**
 * Los campos por los que se puede acotar. La comparación es de igualdad, así que quedan
 * fuera los textos largos y las horas exactas: nadie acierta con ellas.
 */
export function camposFiltrables(modelo: Modelo): Campo[] {
  return modelo.campos.filter(
    (c) =>
      !['texto_largo', 'fechahora'].includes(c.tipo) &&
      !['tpv_huella', 'tpv_operacion', 'externo_id'].includes(c.clave),
  );
}

/** Las columnas que se pueden enseñar: las de siempre, delante, y los demás campos. */
export function columnasPosibles(modelo: Modelo): string[] {
  const resto = modelo.campos
    .filter((c) => c.tipo !== 'texto_largo' && !modelo.lista.includes(c.clave))
    .map((c) => c.clave);
  return [...modelo.lista, ...resto];
}

/** Lee las columnas elegidas; vacío es «las de siempre». */
export function columnasGuardadas(crudo: string | null): string[] {
  try {
    const datos: unknown = JSON.parse(crudo ?? '[]');
    return Array.isArray(datos) ? datos.filter((c): c is string => typeof c === 'string') : [];
  } catch {
    return [];
  }
}

/**
 * Las columnas de la tabla, en el orden del catálogo. Sin nada elegido —o si de lo elegido
 * ya no existe ninguna—, las de siempre: una tabla sin columnas no es una lista.
 */
export function columnasVisibles(modelo: Modelo, elegidas: readonly string[]): string[] {
  const quedan = columnasPosibles(modelo).filter((c) => elegidas.includes(c));
  return quedan.length > 0 ? quedan : modelo.lista;
}

/** La clave de `localStorage`: persona, organización y modelo. */
export function claveRecuerdo(
  que: 'vistas' | 'columnas',
  user: { id: string; tenant?: string | undefined },
  modelo: string,
): string {
  return `sytue.erp.${que}:${user.id}:${user.tenant ?? ''}:${modelo}`;
}

export function leerRecuerdo(clave: string): string | null {
  try {
    return localStorage.getItem(clave);
  } catch {
    return null; // sin almacenamiento, como si no hubiera nada guardado
  }
}

/** false si no se pudo guardar: «Vista guardada» no se dice si no es verdad. */
export function guardarRecuerdo(clave: string, valor: readonly unknown[]): boolean {
  try {
    if (valor.length === 0) localStorage.removeItem(clave);
    else localStorage.setItem(clave, JSON.stringify(valor));
    return true;
  } catch {
    return false;
  }
}
