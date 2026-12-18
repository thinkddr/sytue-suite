/* SPDX-License-Identifier: Apache-2.0 */
/**
 * UN DRIVE DE LA BÓVEDA EN MEMORIA, para las pruebas de «Guardar en Drive» y
 * «Adjuntar de Drive» con el correo en la bóveda. Contesta como el repositorio de
 * verdad (`PrivateDriveRepository`): filas con `id`, `name`, `size_bytes` y
 * `content_type`; las carpetas en cada página y los ficheros por páginas.
 */
import type { RepositorioMail } from './driveCifrado.js';
import { DriveDeLaBoveda, type DriveAbierto } from './driveDeLaBoveda.js';

export interface NodoFalso {
  id: string;
  name: string;
  parent: string;
  folder: boolean;
  type: string;
  data: Uint8Array<ArrayBuffer>;
}

export interface DriveFalso {
  repositorio: RepositorioMail;
  nodos: Map<string, NodoFalso>;
  carpeta: (padre: string, nombre: string) => string;
  fichero: (padre: string, nombre: string, contenido: string, tipo?: string) => string;
  /** Lo que hay en una carpeta, por nombre. */
  en: (padre: string) => string[];
  /** Las veces que se ha pedido cada cosa. */
  pedidas: string[];
}

export function driveFalso(porPagina = 50): DriveFalso {
  const nodos = new Map<string, NodoFalso>();
  const pedidas: string[] = [];
  let n = 0;
  const nuevo = (
    padre: string,
    nombre: string,
    carpeta: boolean,
    tipo = '',
    datos?: Uint8Array,
  ) => {
    const id = `${carpeta ? 'c' : 'f'}${++n}`;
    nodos.set(id, {
      id,
      name: nombre,
      parent: padre,
      folder: carpeta,
      type: tipo,
      data: new Uint8Array(datos ?? new Uint8Array()),
    });
    return id;
  };
  nodos.set('raiz', {
    id: 'raiz',
    name: '',
    parent: '',
    folder: true,
    type: '',
    data: new Uint8Array(),
  });
  const fila = (x: NodoFalso): Record<string, unknown> =>
    x.folder
      ? { id: x.id, name: x.name }
      : { id: x.id, name: x.name, size_bytes: x.data.byteLength, content_type: x.type };
  const hijos = (padre: string): NodoFalso[] =>
    [...nodos.values()].filter((x) => x.parent === padre && x.id !== 'raiz');

  const repositorio = {
    root: () => {
      pedidas.push('root');
      return Promise.resolve(fila(nodos.get('raiz')!));
    },
    children: (id: string, cursor = '') => {
      pedidas.push(`children:${id}:${cursor}`);
      const todos = hijos(id);
      const ficheros = todos.filter((x) => !x.folder);
      const desde = Number(cursor || 0);
      const hasta = desde + porPagina;
      return Promise.resolve({
        folders: todos.filter((x) => x.folder).map(fila),
        files: ficheros.slice(desde, hasta).map(fila),
        next_cursor: hasta < ficheros.length ? String(hasta) : '',
      });
    },
    createFolder: (padre: string, nombre: string) => {
      pedidas.push(`createFolder:${nombre}`);
      return Promise.resolve(fila(nodos.get(nuevo(padre, nombre, true))!));
    },
    upload: async (padre: string, nombre: string, tipo: string, datos: Blob) => {
      pedidas.push(`upload:${nombre}`);
      const bytes = new Uint8Array(await datos.arrayBuffer());
      return fila(nodos.get(nuevo(padre, nombre, false, tipo, bytes))!);
    },
    file: (id: string) => {
      pedidas.push(`file:${id}`);
      const x = nodos.get(id);
      if (!x || x.folder) return Promise.reject(new Error('not_found'));
      return Promise.resolve(fila(x));
    },
    download: async (
      id: string,
      sink: { write: (b: Uint8Array<ArrayBuffer>) => Promise<void>; commit: () => Promise<void> },
    ) => {
      pedidas.push(`download:${id}`);
      const x = nodos.get(id);
      if (!x) throw new Error('not_found');
      await sink.write(x.data.slice());
      await sink.commit();
      return {};
    },
  } as unknown as RepositorioMail;

  return {
    repositorio,
    nodos,
    pedidas,
    carpeta: (padre, nombre) => nuevo(padre, nombre, true),
    fichero: (padre, nombre, contenido, tipo = 'text/plain') =>
      nuevo(padre, nombre, false, tipo, new TextEncoder().encode(contenido)),
    en: (padre) => hijos(padre).map((x) => x.name),
  };
}

/** El Drive abierto sobre `falso`. */
export const abierto = (falso: DriveFalso): DriveAbierto => ({
  repositorio: falso.repositorio,
  signal: new AbortController().signal,
  cerrar: async () => {},
});

/** El Drive de la bóveda de la cuenta, sobre `falso` (o lo que diga `abrir`). */
export function driveDeLaBovedaFalso(
  falso: DriveFalso,
  opciones: { enBoveda?: boolean; abrir?: () => Promise<DriveAbierto> } = {},
): DriveDeLaBoveda & { aperturas: () => number } {
  let aperturas = 0;
  const drive = new DriveDeLaBoveda('ana', 'org', {
    enBoveda: () => Promise.resolve(opciones.enBoveda ?? true),
    abrir: async () => {
      aperturas++;
      return opciones.abrir ? opciones.abrir() : abierto(falso);
    },
  });
  return Object.assign(drive, { aperturas: () => aperturas });
}
