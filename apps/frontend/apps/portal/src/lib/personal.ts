/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que cada persona deja a su gusto en la portada: el orden de las apps y las que no
 * quiere ver, lo que fija o quita de «Reciente», sus últimas búsquedas y los relojes de
 * otras zonas. Se guarda en este navegador, por persona Y organización: no viaja a ningún
 * servidor y al cambiar de organización no se mezcla.
 *
 * Las reglas son puras y su gemelo de Fyne es `apps/fyne/apps/hub/personal.go`; los dos
 * leen los mismos casos de `testdata/portada.json`.
 */
import { plegar } from '@sytue/i18n';
import type { ProductKey } from '@sytue/config';

const RAIZ = 'sytue-one:portada:';

export type Cajon = 'apps' | 'reciente' | 'busquedas' | 'relojes';

/** De quién son los ajustes: la persona y la organización de la sesión. */
export interface Dueno {
  sujeto: string;
  org?: string | null | undefined;
}

const claveDe = (cajon: Cajon, { sujeto, org }: Dueno): string =>
  `${RAIZ}${cajon}:${sujeto}:${org ?? ''}`;

/** Lo guardado, o null. Es del navegador: puede ser de otra versión o estar a medias, así
 *  que quien lo lee pasa siempre por su `leer…`, que descarta lo que no encaje. */
function leer(cajon: Cajon, de: Dueno): unknown {
  try {
    return JSON.parse(localStorage.getItem(claveDe(cajon, de)) ?? 'null');
  } catch {
    return null;
  }
}

function guardar(cajon: Cajon, de: Dueno, valor: unknown): void {
  try {
    localStorage.setItem(claveDe(cajon, de), JSON.stringify(valor));
  } catch {
    // Sin almacenamiento, el cambio vale lo que dure la página.
  }
}

const textos = (v: unknown, tope: number): string[] =>
  Array.isArray(v)
    ? v.filter((x): x is string => typeof x === 'string' && x !== '').slice(0, tope)
    : [];

const objeto = (v: unknown): Record<string, unknown> =>
  typeof v === 'object' && v !== null ? (v as Record<string, unknown>) : {};

// — Las apps del lanzador —

export interface OrdenDeApps {
  /** El orden elegido. Una app que no esté aquí es nueva y va detrás. */
  orden: string[];
  ocultas: string[];
}

export const leerOrden = (de: Dueno): OrdenDeApps => {
  const v = objeto(leer('apps', de));
  return { orden: textos(v['orden'], 100), ocultas: textos(v['ocultas'], 100) };
};
export const guardarOrden = (de: Dueno, v: OrdenDeApps): void => guardar('apps', de, v);

/**
 * Las apps en el orden de la persona. Las que no están en él —una nueva, o una que antes
 * no se desplegaba— salen detrás en el suyo de siempre: un orden guardado no esconde nada.
 */
export function ordenarApps(claves: readonly string[], orden: readonly string[]): string[] {
  const elegidas = orden.filter((k, i) => claves.includes(k) && orden.indexOf(k) === i);
  return [...elegidas, ...claves.filter((k) => !elegidas.includes(k))];
}

/** `clave` cambiada de sitio con la de al lado; en un extremo, la lista igual. */
export function moverApp(claves: readonly string[], clave: string, paso: -1 | 1): string[] {
  const i = claves.indexOf(clave);
  const j = i + paso;
  const salida = [...claves];
  if (i < 0 || j < 0 || j >= salida.length) return salida;
  [salida[i], salida[j]] = [salida[j]!, salida[i]!];
  return salida;
}

// — Lo reciente —

/** Un elemento fijado: solo lo que hace falta para enseñarlo y abrirlo, nada de su contenido. */
export interface Fijado {
  id: string;
  source: ProductKey;
  title: string;
  url: string;
}
export interface RecientesMios {
  fijados: Fijado[];
  /** Los que la persona ha quitado de la lista, por `claveReciente`. */
  quitados: string[];
}

export const MAX_FIJADOS = 10;
/** Lo reciente se renueva solo: pasado este número, los más viejos ya no salen igualmente. */
export const MAX_QUITADOS = 200;

export const claveReciente = (x: { source: string; id: string }): string => `${x.source}:${x.id}`;

export const leerRecientes = (de: Dueno): RecientesMios => {
  const v = objeto(leer('reciente', de));
  const fijados = Array.isArray(v['fijados']) ? v['fijados'] : [];
  return {
    fijados: fijados
      .map(objeto)
      .filter((f) => ['id', 'source', 'title', 'url'].every((k) => typeof f[k] === 'string'))
      // La dirección la guardó esta página, pero el almacén lo puede escribir cualquier
      // guion del dominio: solo se abre lo que es una página.
      .filter((f) => /^(https?:\/\/|\/(?!\/))/.test(f['url'] as string))
      .map((f) => ({
        id: f['id'] as string,
        source: f['source'] as ProductKey,
        title: f['title'] as string,
        url: f['url'] as string,
      }))
      .slice(0, MAX_FIJADOS),
    quitados: textos(v['quitados'], MAX_QUITADOS),
  };
};
export const guardarRecientes = (de: Dueno, v: RecientesMios): void => guardar('reciente', de, v);

/** Fija un elemento (el último, el primero) o, si ya lo estaba, lo suelta. */
export function alternarFijado(v: RecientesMios, x: Fijado): RecientesMios {
  const clave = claveReciente(x);
  const resto = v.fijados.filter((f) => claveReciente(f) !== clave);
  if (resto.length < v.fijados.length) return { ...v, fijados: resto };
  return {
    fijados: [{ id: x.id, source: x.source, title: x.title, url: x.url }, ...resto].slice(
      0,
      MAX_FIJADOS,
    ),
    quitados: v.quitados.filter((q) => q !== clave),
  };
}

/** Quita un elemento de la lista. Al elemento no le pasa nada: solo deja de salir aquí. */
export function quitarReciente(v: RecientesMios, x: { source: string; id: string }): RecientesMios {
  const clave = claveReciente(x);
  return {
    fijados: v.fijados.filter((f) => claveReciente(f) !== clave),
    quitados: [clave, ...v.quitados.filter((q) => q !== clave)].slice(0, MAX_QUITADOS),
  };
}

/** Lo contrario de `quitarReciente`, sobre lo que haya AHORA: «Deshacer» un aviso no se
 *  lleva por delante lo que se haya quitado o fijado después. */
export function devolverReciente(v: RecientesMios, x: Fijado, fijado: boolean): RecientesMios {
  const clave = claveReciente(x);
  if (fijado && !v.fijados.some((f) => claveReciente(f) === clave)) return alternarFijado(v, x);
  return { ...v, quitados: v.quitados.filter((k) => k !== clave) };
}

/**
 * Lo que se enseña: los fijados delante —con el título y la fecha de ahora si el Hub los
 * trae—, y detrás lo reciente sin repetirlos ni enseñar lo quitado.
 */
export function componerRecientes<T extends { source: string; id: string }>(
  recientes: readonly T[],
  { fijados, quitados }: RecientesMios,
): { fijados: (T | Fijado)[]; resto: T[]; quitados: number } {
  const deFijados = new Set(fijados.map(claveReciente));
  const fuera = new Set(quitados);
  return {
    fijados: fijados.map((f) => recientes.find((r) => claveReciente(r) === claveReciente(f)) ?? f),
    resto: recientes.filter(
      (r) => !deFijados.has(claveReciente(r)) && !fuera.has(claveReciente(r)),
    ),
    quitados: recientes.filter((r) => fuera.has(claveReciente(r))).length,
  };
}

// — Las búsquedas recientes —

export const MAX_BUSQUEDAS = 8;

export const leerBusquedas = (de: Dueno): string[] => textos(leer('busquedas', de), MAX_BUSQUEDAS);
export const guardarBusquedas = (de: Dueno, v: string[]): void => guardar('busquedas', de, v);

/** La lista con una búsqueda más, la primera; la misma sin acentos ni mayúsculas no se repite. */
export function conBusqueda(lista: readonly string[], escrita: string): string[] {
  const q = escrita.trim().replace(/\s+/g, ' ');
  const largo = Array.from(q).length;
  if (largo < 2 || largo > 120) return [...lista];
  return [q, ...lista.filter((x) => plegar(x) !== plegar(q))].slice(0, MAX_BUSQUEDAS);
}

/**
 * Lo que se ha buscado dice mucho de quien busca: en un equipo compartido no puede quedar
 * para el siguiente. Al cerrar sesión se borra lo de todos (`de` null); al entrar, lo de
 * cualquiera que no sea quien entra, por si el otro cerró el navegador sin salir.
 */
export function olvidarBusquedas(de: Dueno | null): void {
  try {
    const mias = de && `${RAIZ}busquedas:${de.sujeto}:`;
    for (const k of Object.keys(localStorage)) {
      if (k.startsWith(`${RAIZ}busquedas:`) && !(mias && k.startsWith(mias))) {
        localStorage.removeItem(k);
      }
    }
  } catch {
    // Nada que borrar sin almacenamiento.
  }
}

// — Los relojes —

export const MAX_RELOJES = 4;

export const leerRelojes = (de: Dueno): string[] =>
  textos(leer('relojes', de), MAX_RELOJES).filter((z) => desfaseDeDia(z, new Date(0)) !== null);
export const guardarRelojes = (de: Dueno, v: string[]): void => guardar('relojes', de, v);

/** La ciudad de una zona IANA: «America/Argentina/Buenos_Aires» → «Buenos Aires». */
export const ciudadDe = (zona: string): string =>
  (zona.split('/').at(-1) ?? zona).replaceAll('_', ' ');

/** -1, 0 o 1: si allí es ayer, hoy o mañana respecto a quien mira; null si la zona no existe. */
export function desfaseDeDia(zona: string, ahora: Date): -1 | 0 | 1 | null {
  try {
    const dia = (timeZone?: string): string =>
      new Intl.DateTimeFormat('en-CA', {
        year: 'numeric',
        month: '2-digit',
        day: '2-digit',
        ...(timeZone === undefined ? {} : { timeZone }),
      }).format(ahora);
    const [alli, aqui] = [dia(zona), dia()];
    return alli === aqui ? 0 : alli < aqui ? -1 : 1;
  } catch {
    return null;
  }
}
