/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Renombrar varios de una vez: qué nombre le queda a cada uno y cuáles chocan, ANTES de
 * tocar nada. La app nativa lo decide igual (`apps/fyne/apps/drive/nombres.go`) y las dos
 * leen los mismos casos de `apps/fyne/apps/drive/testdata/mejoras.json`.
 */

/** Lo que se le hace a cada nombre. La extensión de un fichero nunca se toca. */
export type ReglaNombre =
  | { modo: 'reemplazar'; buscar: string; por: string }
  | { modo: 'prefijo'; texto: string }
  | { modo: 'numerar'; texto: string; desde: number };

export interface ConNombre {
  id: string;
  /** La carpeta que lo contiene: dos «acta.pdf» en carpetas distintas no chocan. */
  padre: string;
  nombre: string;
  carpeta: boolean;
}

/** `igual`: se queda como está. `invalido` y `repetido` impiden aplicarlo. */
export type ProblemaNombre = '' | 'igual' | 'invalido' | 'repetido';

export interface NombreNuevo extends ConNombre {
  nuevo: string;
  problema: ProblemaNombre;
}

/** Las reglas de `driveName` (@sytue/offline) y `storage.ValidDriveName`: las dos validan
 *  al guardar; aquí se mira antes para decirlo en la vista previa. */
export function nombreValido(nombre: string): boolean {
  const n = nombre.trim();
  return (
    n !== '' &&
    n !== '.' &&
    n !== '..' &&
    new TextEncoder().encode(n).length <= 255 &&
    // eslint-disable-next-line no-control-regex -- los controles son justo lo que se rechaza
    !/[/\\\u0000-\u001f]/.test(n)
  );
}

/** «acta.final.pdf» → «acta.final» y «.pdf». Una carpeta no tiene extensión. */
export function partirNombre(nombre: string, carpeta: boolean): [string, string] {
  const punto = carpeta ? -1 : nombre.lastIndexOf('.');
  return punto > 0 ? [nombre.slice(0, punto), nombre.slice(punto)] : [nombre, ''];
}

const clave = (x: { padre: string; carpeta: boolean }, nombre: string): string =>
  `${x.padre}\n${x.carpeta ? 'd' : 'f'}\n${nombre}`;

/**
 * Los nombres que quedan, en el orden de `elegidos`. `ocupados` son los demás de sus
 * carpetas (los elegidos pueden venir dentro, no estorban).
 */
export function renombrarVarios(
  elegidos: readonly ConNombre[],
  ocupados: readonly ConNombre[],
  regla: ReglaNombre,
): NombreNuevo[] {
  const cifras = Math.max(
    2,
    String((regla.modo === 'numerar' ? regla.desde : 0) + elegidos.length - 1).length,
  );
  const filas = elegidos.map((x, i): NombreNuevo => {
    const [base, ext] = partirNombre(x.nombre, x.carpeta);
    let nuevo = x.nombre;
    if (regla.modo === 'prefijo') nuevo = regla.texto + x.nombre;
    else if (regla.modo === 'numerar')
      nuevo = `${regla.texto.trim()} ${String(regla.desde + i).padStart(cifras, '0')}`.trim() + ext;
    else if (regla.buscar !== '') nuevo = base.replaceAll(regla.buscar, () => regla.por) + ext;
    nuevo = nuevo.trim();
    return {
      ...x,
      nuevo,
      problema: nuevo === x.nombre ? 'igual' : nombreValido(nuevo) ? '' : 'invalido',
    };
  });
  const suyos = new Set(elegidos.map((x) => x.id));
  const cogidos = new Set(ocupados.filter((x) => !suyos.has(x.id)).map((x) => clave(x, x.nombre)));
  // Los que no se mueven también ocupan su nombre.
  for (const f of filas) if (f.problema !== '') cogidos.add(clave(f, f.nombre));
  const veces = new Map<string, number>();
  for (const f of filas)
    if (f.problema === '') veces.set(clave(f, f.nuevo), (veces.get(clave(f, f.nuevo)) ?? 0) + 1);
  for (const f of filas)
    if (f.problema === '' && (cogidos.has(clave(f, f.nuevo)) || veces.get(clave(f, f.nuevo))! > 1))
      f.problema = 'repetido';
  // Un repetido se queda con su nombre, que entonces puede estorbar a otro. Se ordena para
  // saberlo: lo que no encuentra turno (o un «a» → «b» con «b» → «a») también choca.
  const turnos = new Set(ordenDeCambio(filas).map((f) => f.id));
  for (const f of filas) if (f.problema === '' && !turnos.has(f.id)) f.problema = 'repetido';
  return filas;
}

/**
 * En qué orden aplicarlos para que ninguno caiga sobre un nombre que otro todavía no ha
 * soltado: «foto 01» → «foto 02» espera a que «foto 02» se vaya.
 */
export function ordenDeCambio(filas: readonly NombreNuevo[]): NombreNuevo[] {
  const cogidos = new Set(filas.map((f) => clave(f, f.nombre)));
  let faltan = filas.filter((f) => f.problema === '');
  const orden: NombreNuevo[] = [];
  for (;;) {
    const quedan: NombreNuevo[] = [];
    for (const f of faltan) {
      if (cogidos.has(clave(f, f.nuevo))) {
        quedan.push(f);
        continue;
      }
      cogidos.delete(clave(f, f.nombre));
      cogidos.add(clave(f, f.nuevo));
      orden.push(f);
    }
    if (quedan.length === faltan.length) return orden;
    faltan = quedan;
  }
}
