/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Qué ocupa más y qué está repetido. Se calcula en el dispositivo con los metadatos ya
 * descifrados —el tamaño y la huella SHA-256 del contenido—, sin bajar ni un fichero y sin
 * que salga nada. La nativa cuenta igual (`apps/fyne/apps/drive/espacio.go`), con los
 * casos de su `testdata/mejoras.json`.
 */
import type { DriveResource } from '@sytue/api-clients';
import { tipoDe } from './tipos.js';

/** Un fichero con lo que hace falta para contarlo. */
export type Ocupante = DriveResource & { checksum?: string };

export const MAYORES = 50;
export type TipoArchivo = ReturnType<typeof tipoDe>;

export interface Reparto {
  tipo: TipoArchivo;
  bytes: number;
  cuantos: number;
}

const tamano = (x: { size?: number }): number => x.size ?? 0;
const porNombre = (a: { path: string }, b: { path: string }): number =>
  a.path < b.path ? -1 : a.path > b.path ? 1 : 0;

export function repartoDe(ficheros: readonly Ocupante[]): {
  total: number;
  mayores: Ocupante[];
  tipos: Reparto[];
} {
  const tipos = new Map<TipoArchivo, Reparto>();
  let total = 0;
  for (const f of ficheros) {
    const tipo = tipoDe(f),
      r = tipos.get(tipo) ?? { tipo, bytes: 0, cuantos: 0 };
    r.bytes += tamano(f);
    r.cuantos++;
    total += tamano(f);
    tipos.set(tipo, r);
  }
  return {
    total,
    mayores: ficheros
      .filter((f) => tamano(f) > 0)
      .sort((a, b) => tamano(b) - tamano(a) || porNombre(a, b))
      .slice(0, MAYORES),
    tipos: [...tipos.values()].sort(
      (a, b) => b.bytes - a.bytes || (a.tipo < b.tipo ? -1 : a.tipo > b.tipo ? 1 : 0),
    ),
  };
}

/**
 * Los grupos de ficheros con el MISMO contenido (misma huella y mismo tamaño), de más a
 * menos espacio repetido. En cada grupo, el más antiguo va primero: es el que se propone
 * conservar. Los vacíos no cuentan: son todos iguales y no ocupan.
 */
export function duplicadosDe(ficheros: readonly Ocupante[]): Ocupante[][] {
  const grupos = new Map<string, Ocupante[]>();
  for (const f of ficheros) {
    if (!f.checksum || tamano(f) <= 0) continue;
    const k = `${f.checksum}:${tamano(f)}`;
    grupos.set(k, [...(grupos.get(k) ?? []), f]);
  }
  const fecha = (x: Ocupante): number => (x.modifiedAt ? new Date(x.modifiedAt).getTime() : 0);
  return [...grupos.values()]
    .filter((g) => g.length > 1)
    .map((g) => g.sort((a, b) => fecha(a) - fecha(b) || porNombre(a, b)))
    .sort((a, b) => sobraEn(b) - sobraEn(a) || porNombre(a[0]!, b[0]!));
}

/** Lo que se recuperaría dejando uno solo. */
export const sobraEn = (grupo: readonly Ocupante[]): number =>
  grupo.length ? tamano(grupo[0]!) * (grupo.length - 1) : 0;
