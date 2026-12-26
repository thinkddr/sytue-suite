/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * En qué orden se miran las fotos de UN álbum y cómo se busca en él. Las fotos ya están
 * cargadas, así que las dos cosas se hacen aquí y no cambian nada en el servidor: quien
 * abre el álbum compartido lo sigue viendo como se añadió.
 *
 * Fyne aplica la MISMA regla en `apps/fyne/apps/photos/orden_fotos.go`, con los mismos
 * casos en `testdata/album.json`.
 */
import { intlTag, type Locale } from '@sytue/i18n';
import { coincide } from './personal.js';

export const ORDENES_FOTOS = ['anyadidas', 'nuevas', 'antiguas', 'nombre'] as const;
export type OrdenFotos = (typeof ORDENES_FOTOS)[number];

interface FotoOrdenable {
  id: string;
  name: string;
  takenAt: string;
}

const porId = (a: FotoOrdenable, b: FotoOrdenable) => (a.id < b.id ? -1 : a.id > b.id ? 1 : 0);

/** Sin fecha legible, la más antigua, como el `time.Time{}` de Fyne. */
const instante = (f: FotoOrdenable): number => Date.parse(f.takenAt) || Number.MIN_SAFE_INTEGER;

/** Ordena una copia; «añadidas» es el orden en que las da el servicio. */
export function ordenarFotos<F extends FotoOrdenable>(
  fotos: readonly F[],
  orden: OrdenFotos,
  locale: Locale,
): F[] {
  if (orden === 'anyadidas') return [...fotos];
  if (orden === 'nombre') {
    const col = new Intl.Collator(intlTag(locale), { sensitivity: 'base', numeric: true });
    return [...fotos].sort((a, b) => col.compare(a.name.trim(), b.name.trim()) || porId(a, b));
  }
  const sentido = orden === 'nuevas' ? -1 : 1;
  return [...fotos].sort((a, b) => sentido * (instante(a) - instante(b)) || porId(a, b));
}

/** Las que casan con lo escrito por nombre, descripción o etiquetas. */
export function buscarEnAlbum<
  F extends {
    name: string;
    description?: string | undefined;
    tags?: readonly string[] | undefined;
  },
>(fotos: readonly F[], texto: string): F[] {
  return fotos.filter((f) => coincide(texto, [f.name, f.description ?? '', ...(f.tags ?? [])]));
}

/** El orden guardado de cada álbum: `{"<id>":"nuevas"}`. El de siempre no se guarda. */
export function leerOrdenesDeFotos(guardado: string | null): Record<string, OrdenFotos> {
  try {
    const v = JSON.parse(guardado || '{}') as unknown;
    if (typeof v !== 'object' || v === null || Array.isArray(v)) return {};
    return Object.fromEntries(
      Object.entries(v).filter(
        ([, o]) => o !== 'anyadidas' && (ORDENES_FOTOS as readonly unknown[]).includes(o),
      ),
    ) as Record<string, OrdenFotos>;
  } catch {
    return {};
  }
}

/** Los órdenes con el de `album` cambiado; el de siempre borra la entrada. */
export function conOrden(
  antes: Record<string, OrdenFotos>,
  album: string,
  orden: OrdenFotos,
): Record<string, OrdenFotos> {
  const resto = Object.fromEntries(Object.entries(antes).filter(([id]) => id !== album));
  return orden === 'anyadidas' ? resto : { ...resto, [album]: orden };
}
