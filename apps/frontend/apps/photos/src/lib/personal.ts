/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que cada persona deja apuntado en ESTE navegador: sus búsquedas, sus filtros, los
 * álbumes que tiene arriba, los grupos de repetidas que ya descartó y en qué orden mira
 * cada álbum. Son costumbres de pantalla y no datos: van a `localStorage`, por persona, y
 * no salen de aquí. Fyne guarda el MISMO JSON (`apps/fyne/apps/photos/personal.go`), con
 * los mismos casos en `testdata/personal.json`.
 *
 * Lo que no se entiende se lee como vacío: un JSON a medias no puede dejar la galería sin
 * abrir.
 */
import { plegar } from '@sytue/i18n';
import { useCallback, useLayoutEffect, useState } from 'preact/hooks';
import { DESLIZADORES, type Deslizador } from '../editor/ajustes.js';
import { RANGOS } from '../editor/receta.js';

/** Los nombres con los que se guarda cada cosa: `sytue.fotos.<nombre>.<persona>`. */
export type Apunte =
  | 'orden-fotos'
  | 'repetidas-descartadas'
  | 'filtros'
  | 'busquedas'
  | 'albumes-fijados'
  | 'nota-cifradas'
  | 'ayudas';

const clave = (que: Apunte, persona: string) => `sytue.fotos.${que}.${persona}`;

/** Lo guardado, tal cual; sin almacenamiento (o en el servidor), `null`. */
export function apuntado(que: Apunte, persona: string): string | null {
  try {
    return localStorage.getItem(clave(que, persona));
  } catch {
    return null;
  }
}

export function apuntar(que: Apunte, persona: string, valor: string): void {
  try {
    localStorage.setItem(clave(que, persona), valor);
  } catch {
    // Un navegador sin almacenamiento lo aplica igual; solo no lo recuerda.
  }
}

/**
 * Un apunte de la persona y cómo cambiarlo. Se relee al cambiar: dos pestañas (o la
 * galería y un álbum) apuntan en el mismo sitio y una no puede pisar lo de la otra.
 */
export function useApunte<T>(
  que: Apunte,
  persona: string,
  leer: (guardado: string | null) => T,
): [T, (como: (antes: T) => T) => T] {
  const [valor, setValor] = useState<T>(() => leer(null));
  // Tras montar y no al crear el estado: en el servidor no hay `localStorage`, y lo que se
  // pinta la primera vez tiene que ser lo mismo en los dos sitios.
  useLayoutEffect(() => setValor(leer(apuntado(que, persona))), [que, persona, leer]);
  const cambiar = useCallback(
    (como: (antes: T) => T) => {
      const nuevo = como(leer(apuntado(que, persona)));
      apuntar(que, persona, JSON.stringify(nuevo));
      setValor(nuevo);
      return nuevo;
    },
    [que, persona, leer],
  );
  return [valor, cambiar];
}

export function json(guardado: string | null): unknown {
  try {
    return JSON.parse(guardado || 'null');
  } catch {
    return null;
  }
}

/** Una lista de textos (ids, búsquedas); lo que no sea eso, vacía. */
export function leerTextos(guardado: string | null): string[] {
  const v = json(guardado);
  return Array.isArray(v) ? v.filter((x): x is string => typeof x === 'string' && x !== '') : [];
}

/**
 * ¿Está cada palabra de `texto` en alguno de los campos? Sin mayúsculas ni tildes, y sin
 * exigir que vayan juntas: «mar playa» encuentra «Playa de Zahara» con la etiqueta «mar».
 * Sin texto, todo coincide.
 */
export function coincide(texto: string, campos: readonly string[]): boolean {
  const donde = plegar(campos.join('\n'));
  return plegar(texto)
    .split(/\s+/)
    .every((palabra) => donde.includes(palabra));
}

/** Cuántas búsquedas se recuerdan. */
const MAX_BUSQUEDAS = 8;

/**
 * Las recientes con `texto` delante. Una letra suelta no se apunta —es lo que queda al ir
 * escribiendo— y la que ya estaba sube, con la escritura de ahora.
 */
export function anotarBusqueda(antes: readonly string[], texto: string): string[] {
  const limpio = texto.trim();
  if (Array.from(limpio).length < 2) return [...antes];
  const igual = limpio.toLocaleLowerCase();
  return [limpio, ...antes.filter((b) => b.toLocaleLowerCase() !== igual)].slice(0, MAX_BUSQUEDAS);
}

/** Cómo se nombra un grupo de repetidas: sus ids en orden, da igual cómo venga. */
export const claveDeGrupo = (ids: readonly string[]): string => [...ids].sort().join(',');

/** Cuántos grupos descartados se recuerdan; al pasarse caen los primeros. */
const MAX_DESCARTES = 300;

export const conDescarte = (antes: readonly string[], grupo: string): string[] =>
  [...antes.filter((g) => g !== grupo), grupo].slice(-MAX_DESCARTES);

/**
 * Los fijados delante, cada parte en el orden que ya traía. Un fijado que ya no existe no
 * pinta nada: se queda guardado por si vuelve (un álbum cifrado con la bóveda cerrada).
 */
export function conFijados<A extends { id: string }>(
  ordenados: readonly A[],
  fijados: readonly string[],
): A[] {
  return [
    ...ordenados.filter((a) => fijados.includes(a.id)),
    ...ordenados.filter((a) => !fijados.includes(a.id)),
  ];
}

/** Un filtro propio: un nombre y los cuatro ajustes de color. */
export type FiltroPropio = { nombre: string } & Record<Deslizador, number>;

/** Cuántos filtros propios caben. */
export const MAX_FILTROS = 12;

/**
 * Los filtros guardados. El que no tiene nombre o no cambia nada no es un filtro, y un
 * valor fuera de rango (lo escribió otra versión) se queda en el tope: con él, el servidor
 * rechazaría la receta entera al exportar.
 */
export function leerFiltros(guardado: string | null): FiltroPropio[] {
  const v = json(guardado);
  if (!Array.isArray(v)) return [];
  const filtros: FiltroPropio[] = [];
  for (const crudo of v as unknown[]) {
    if (typeof crudo !== 'object' || crudo === null) continue;
    const f = crudo as Record<string, unknown>;
    const nombre = typeof f.nombre === 'string' ? f.nombre.trim() : '';
    const ajustes = Object.fromEntries(
      DESLIZADORES.map((d) => {
        const [min, max] = RANGOS[d].valor!;
        const n = f[d];
        return [
          d,
          typeof n === 'number' && Number.isFinite(n) ? Math.min(max, Math.max(min, n)) : 0,
        ];
      }),
    ) as Record<Deslizador, number>;
    if (nombre !== '' && DESLIZADORES.some((d) => ajustes[d] !== 0)) {
      filtros.push({ nombre, ...ajustes });
    }
  }
  return filtros.slice(0, MAX_FILTROS);
}
