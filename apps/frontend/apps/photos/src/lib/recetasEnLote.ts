/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Cambiar la receta de varias fotos (girarlas, pegarles ajustes). El servicio no tiene un
 * lote: es leer y guardar cada una, unas pocas a la vez (`enTandas`). Lo que falla se
 * devuelve para repetirlo, y repetirlo no hace dos veces lo mismo (`recetaPendiente`).
 */
import { enTandas } from '@sytue/ui';
import { recetaPendiente, type Intento } from '../editor/ajustes.js';
import { canonica, validaReceta, type Receta } from '../editor/receta.js';

export interface PuertoDeRecetas {
  obtener: (id: string) => Promise<{ recipe: Receta; fingerprint: string }>;
  guardar: (id: string, receta: Receta) => Promise<{ fingerprint: string }>;
}

/** Cuántos cuartos de vuelta suma una receta: si es impar, ancho y alto se cambian. */
const cuartos = (r: Receta): number =>
  r.pasos.reduce((n, p) => n + (p.tipo === 'giro' ? (p.params?.grados ?? 0) / 90 : 0), 0);

/** La foto de la lista con lo que acaba de cambiar: su huella y, si giró, sus lados. */
export function conReceta<F extends { id: string; width: number; height: number }>(
  foto: F,
  cambiadas: readonly RecetaCambiada[],
): F {
  const c = cambiadas.find((x) => x.id === foto.id);
  if (!c) return foto;
  const girada = (cuartos(c.antes) - cuartos(c.despues)) % 2 !== 0;
  return {
    ...foto,
    huella: c.huella,
    ...(girada ? { width: foto.height, height: foto.width } : {}),
  };
}

/** Una foto cuya receta cambió: con qué huella se pide ahora y cómo deshacerlo. */
export interface RecetaCambiada {
  id: string;
  huella: string;
  antes: Receta;
  despues: Receta;
}

export class RecetasEnLote {
  /** Lo que se intentó y no se sabe si llegó, por acción y foto. */
  private intentos = new Map<string, Intento>();
  constructor(private readonly puerto: PuertoDeRecetas) {}

  /** `accion` distingue los reintentos: repetir «girar» no es el reintento de «pegar». */
  async aplicar(
    accion: string,
    ids: readonly string[],
    cambio: (r: Receta) => Receta,
  ): Promise<{ cambiadas: RecetaCambiada[]; fallidas: string[]; errores: unknown[] }> {
    const cambiadas: RecetaCambiada[] = [];
    const { fallidos, errores } = await enTandas(ids, async (id) => {
      const clave = `${accion}:${id}`;
      const previo = this.intentos.get(clave);
      const { recipe, fingerprint } = await this.puerto.obtener(id);
      const intento = recetaPendiente(recipe, cambio, previo);
      if (intento) {
        this.intentos.set(clave, intento);
        const r = await this.puerto.guardar(id, intento.objetivo);
        cambiadas.push({
          id,
          huella: r.fingerprint,
          antes: recipe,
          despues: intento.objetivo,
        });
      } else if (previo) {
        // El intento anterior sí llegó: se cuenta y se puede deshacer igual.
        cambiadas.push({
          id,
          huella: fingerprint,
          antes: previo.base,
          despues: recipe,
        });
      }
      this.intentos.delete(clave);
    });
    return { cambiadas, fallidas: fallidos, errores };
  }

  /** Al salir de la selección, lo siguiente que se pida es un cambio nuevo. */
  olvidar(): void {
    this.intentos.clear();
  }

  /**
   * Devuelve cada foto a la receta que tenía, salvo las que alguien ha vuelto a editar
   * desde entonces: deshacer no puede llevarse una edición posterior.
   */
  async deshacer(
    hechas: readonly RecetaCambiada[],
  ): Promise<{ devueltas: RecetaCambiada[]; fallidas: number }> {
    const devueltas: RecetaCambiada[] = [];
    const { fallidos } = await enTandas(hechas, async (h) => {
      const { recipe } = await this.puerto.obtener(h.id);
      if (canonica(recipe) !== canonica(h.despues)) throw new Error('receta_cambiada');
      const { fingerprint } = await this.puerto.guardar(h.id, h.antes);
      devueltas.push({ id: h.id, huella: fingerprint, antes: h.despues, despues: h.antes });
    });
    return { devueltas, fallidas: fallidos.length };
  }
}

const CLAVE_AJUSTES = 'sytue.fotos.ajustes';

/**
 * Los ajustes copiados, para pegarlos en otra foto. En `sessionStorage`: cada página de la
 * app es un documento, y copiar en la galería para pegar en un álbum cruza de una a otra.
 * Son números de deslizadores, nada de la foto.
 */
export function copiarAjustes(r: Receta): void {
  try {
    sessionStorage.setItem(CLAVE_AJUSTES, JSON.stringify(r));
  } catch {
    // Sin almacenamiento no hay qué pegar luego; el mando de pegar no sale.
  }
}

export function ajustesCopiados(): Receta | null {
  try {
    const r = JSON.parse(sessionStorage.getItem(CLAVE_AJUSTES) ?? 'null') as Receta | null;
    return r && validaReceta(r) === null ? r : null;
  } catch {
    return null;
  }
}
