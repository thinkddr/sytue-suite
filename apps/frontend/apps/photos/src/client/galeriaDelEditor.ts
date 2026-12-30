/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las otras fotos que se le pueden poner a la que se edita. Una del servicio lleva solo fotos
 * del servicio, que es quien la pinta al exportar; una cifrada, solo cifradas, que se abren
 * aquí y no salen del navegador.
 */
import { crudaDe, pixelesDe } from '../editor/geometria.js';
import type { Plano } from '../editor/plano.js';
import { huella, recetaVacia, type Paso } from '../editor/receta.js';
import type { T } from '../i18n/index.js';
import type { FotoDeGaleria, GaleriaCifrada } from './galeriaCifrada.js';
import { buscarCifradas } from './galeriaCifrada.js';
import { MAXIMO_A_LA_VISTA } from './driveCifrado.js';
import {
  ErrorDeFotos,
  foto,
  lineaDeTiempo,
  obtenerReceta,
  urlDeVariante,
  urlDeVarianteCon,
} from './photosApi.js';
import { DriveEnBoveda, subirFotos } from './subida.js';

/** Lo que hace falta saber de una para ponerla. */
export interface FotoDeOtra {
  id: string;
  nombre: string;
  /** Lo que mide sin editar. */
  ancho: number;
  alto: number;
}

export interface GaleriaDelEditor {
  /** Los píxeles de una sin editar, de `lado` como mucho; `null` si ya no está. */
  abrir: (id: string, lado: number) => Promise<Plano | null>;
  /** Una y lo que tiene hecho ahora; `null` si ya no está. */
  una: (id: string) => Promise<{ foto: FotoDeOtra; edicion: readonly Paso[] } | null>;
  /** Una página de la galería, de la más reciente a la más antigua. */
  buscar: (texto: string, cursor?: string) => Promise<PaginaDeOtras>;
  /** Sube una imagen a la galería, o `SubidaFallida`. */
  subir: (fichero: File) => Promise<FotoDeOtra>;
  miniatura: (id: string) => string | undefined;
}
/** Una imagen que no se ha podido subir: su mensaje es para la persona. */
export class SubidaFallida extends Error {}

export interface PaginaDeOtras {
  items: FotoDeOtra[];
  nextCursor?: string;
}

async function enPixeles(blob: Blob, lado: number): Promise<Plano> {
  const bm = await createImageBitmap(blob, { imageOrientation: 'from-image' });
  try {
    return pixelesDe(crudaDe(bm, lado));
  } finally {
    bm.close();
  }
}

const sinEstar = (e: unknown): null => {
  if (e instanceof ErrorDeFotos && e.status === 404) return null;
  throw e;
};

export function galeriaDelServicio(t: T): GaleriaDelEditor {
  const deServicio = (f: { id: string; name: string; width: number; height: number }) => ({
    id: f.id,
    nombre: f.name,
    ancho: f.width,
    alto: f.height,
  });
  return {
    abrir: async (id, lado) => {
      const url = urlDeVarianteCon(id, 'previa', await huella(recetaVacia()));
      const res = await fetch(url, { credentials: 'include' });
      if (res.status === 404) return null;
      if (!res.ok) throw new ErrorDeFotos(res.status);
      return enPixeles(await res.blob(), lado);
    },
    una: (id) =>
      Promise.all([foto(id), obtenerReceta(id)]).then(
        ([f, { recipe }]) => ({ foto: deServicio(f), edicion: recipe.pasos }),
        sinEstar,
      ),
    buscar: async (texto, cursor) => {
      const { items, nextCursor } = await lineaDeTiempo(cursor, 100, texto);
      return { items: items.map(deServicio), ...(nextCursor ? { nextCursor } : {}) };
    },
    subir: async (fichero) => {
      let enBoveda = false;
      const { fotos } = await subirFotos([fichero], () => undefined, {
        // Su Drive ya no admite escrituras: cifrada, el servicio no podría pintarla.
        cifrado: () => {
          enBoveda = true;
          return Promise.reject(new DriveEnBoveda());
        },
      });
      if (fotos[0]) return deServicio(fotos[0]);
      throw new SubidaFallida(
        enBoveda ? t('editor.photoVault') : t('gallery.uploadFailed', { name: fichero.name }),
      );
    },
    miniatura: (id) => urlDeVariante(id, 'miniatura'),
  };
}

/** Cuántas cifradas se enseñan cada vez: su miniatura hay que descifrarla. */
const POR_PAGINA = 60;

/** Lo que hace falta de la galería cifrada abierta (`useGaleriaCifrada`). */
export interface GaleriaAbierta {
  galeria: Pick<GaleriaCifrada, 'original'> | null;
  indice: { fotos: readonly FotoDeGaleria[] } | null;
  url: (f: FotoDeGaleria) => string | undefined;
  pedir: (fotos: readonly FotoDeGaleria[]) => void;
  /** `tomada` es cuándo se hizo, si el fichero ya no lo dice. */
  subir: (fichero: File, tomada?: string) => Promise<FotoDeGaleria>;
}

/** `viva` se lee en cada llamada: el índice cambia con el editor abierto. */
export function galeriaDeLaBoveda(t: T, viva: () => GaleriaAbierta): GaleriaDelEditor {
  const deBoveda = (f: FotoDeGaleria): FotoDeOtra => ({
    id: f.id,
    nombre: f.entrada.nombre || f.nombre,
    ancho: f.entrada.ancho,
    alto: f.entrada.alto,
  });
  // Una recién subida se usa antes de que el índice se entere.
  const subidas = new Map<string, FotoDeGaleria>();
  const hallar = (id: string) => viva().indice?.fotos.find((f) => f.id === id) ?? subidas.get(id);
  return {
    abrir: async (id, lado) => {
      const [f, { galeria }] = [hallar(id), viva()];
      return f && galeria ? enPixeles(await galeria.original(f), lado) : null;
    },
    // Editar una cifrada guarda otra versión de ella: no hay pasos que copiar.
    una: (id) => {
      const f = hallar(id);
      if (f) viva().pedir([f]);
      return Promise.resolve(f ? { foto: deBoveda(f), edicion: [] } : null);
    },
    buscar: (texto, cursor) => {
      const de = Number(cursor ?? 0);
      const todas = buscarCifradas(viva().indice?.fotos ?? [], texto).filter(
        (f) => f.bytes <= MAXIMO_A_LA_VISTA,
      );
      const items = todas.slice(de, de + POR_PAGINA);
      viva().pedir(items);
      return Promise.resolve({
        items: items.map(deBoveda),
        ...(de + POR_PAGINA < todas.length ? { nextCursor: String(de + POR_PAGINA) } : {}),
      });
    },
    subir: async (fichero) => {
      try {
        const f = await viva().subir(fichero);
        subidas.set(f.id, f);
        return deBoveda(f);
      } catch {
        throw new SubidaFallida(t('gallery.uploadFailed', { name: fichero.name }));
      }
    },
    miniatura: (id) => {
      const f = hallar(id);
      return f && viva().url(f);
    },
  };
}
