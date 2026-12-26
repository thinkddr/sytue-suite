/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El bucket como carpetas.
 *
 * El control-plane lista UN nivel cada vez: una carpeta llega como una clave acabada en `/`.
 * Los niveles ya abiertos se guardan, para volver atrás sin pedirlos otra vez, y se ponen al
 * día con lo que se sube y se borra desde aquí.
 */
export interface Objeto {
  key: string;
  size: string;
  modified: string;
}

/** Carpeta (acabada en `/`; la raíz es '') → lo que hay en ella. */
export type Niveles = Readonly<Record<string, Objeto[]>>;

export const esCarpeta = (key: string): boolean => key.endsWith('/');

/** La carpeta en la que está una clave: `a/b/c.txt` → `a/b/`, y `a/b/` → `a/`. */
export function carpetaDe(key: string): string {
  const sinBarra = esCarpeta(key) ? key.slice(0, -1) : key;
  return sinBarra.slice(0, sinBarra.lastIndexOf('/') + 1);
}

/** El nombre dentro de su carpeta, sin la barra final. */
export const nombreDe = (key: string): string =>
  key.slice(carpetaDe(key).length).replace(/\/$/, '');

/** Los niveles de una carpeta, de la raíz a ella: `a/b/` → ``, `a/`, `a/b/`. */
export function rutaDe(carpeta: string): string[] {
  const out = [carpeta];
  while (out[0]) out.unshift(carpetaDe(out[0]));
  return out;
}

/** Las carpetas primero, y cada grupo por nombre. La propia carpeta no se lista a sí misma. */
export function ordenar(objetos: readonly Objeto[], carpeta: string): Objeto[] {
  return objetos
    .filter((o) => o.key !== carpeta)
    .sort(
      (a, b) =>
        Number(esCarpeta(b.key)) - Number(esCarpeta(a.key)) ||
        nombreDe(a.key).localeCompare(nombreDe(b.key)),
    );
}

/**
 * Los niveles con un objeto recién subido. Solo toca los que ya se habían abierto: de los
 * demás no se sabe qué hay, y decir «solo esto» sería inventarlo. Si el fichero estrena
 * carpetas, aparecen en los niveles de encima.
 */
export function conSubido(niveles: Niveles, nuevo: Objeto): Niveles {
  const out: Record<string, Objeto[]> = { ...niveles };
  const poner = (o: Objeto) => {
    const nivel = out[carpetaDe(o.key)];
    if (nivel) out[carpetaDe(o.key)] = [o, ...nivel.filter((x) => x.key !== o.key)];
  };
  poner(nuevo);
  for (const carpeta of rutaDe(carpetaDe(nuevo.key))) {
    if (carpeta) poner({ key: carpeta, size: '', modified: '' });
  }
  return out;
}

/** El nivel con lo que el servidor ha encontrado de más, sin repetir lo que ya estaba. */
export function conHallados(
  niveles: Niveles,
  carpeta: string,
  hallados: readonly Objeto[],
): Niveles {
  const nivel = niveles[carpeta] ?? [];
  const estan = new Set(nivel.map((o) => o.key));
  const nuevos = hallados.filter((o) => !estan.has(o.key));
  return nuevos.length ? { ...niveles, [carpeta]: [...nivel, ...nuevos] } : niveles;
}

export function sinBorrado(niveles: Niveles, key: string): Niveles {
  const nivel = niveles[carpetaDe(key)];
  return nivel ? { ...niveles, [carpetaDe(key)]: nivel.filter((o) => o.key !== key) } : niveles;
}
