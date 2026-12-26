/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los problemas del validador puestos en su sitio: a qué bloque, página o ajuste pertenece cada uno,
 * para poder ir hasta él. Se añade lo que el validador no puede saber: una imagen o un documento que
 * ya no están entre los ficheros del sitio.
 */

import type {
  CodigoProblema,
  DatosRender,
  Id,
  Idioma,
  Nodo,
  Problema,
  Seccion,
  Sitio,
} from '@sytue/pages-render';
import { mapearSitio } from './textos';

export interface AvisoDiseno {
  codigo: CodigoProblema | 'recurso_falta';
  /** Con un error, el borrador no se guarda; con un aviso, sí. */
  grave: boolean;
  ruta: string;
  /** El idioma del texto que falta, si es de un idioma. */
  idioma: Idioma | null;
  pagina: Id | null;
  /** El bloque afectado. Sin bloque, es de la página, del sitio o de un componente guardado. */
  nodo: Id | null;
  nombre: string;
  zona: 'bloque' | 'pagina' | 'sitio' | 'componente';
}

const RE_IDIOMA = /\/([a-z]{2})$/;

/** Sigue la ruta (JSON Pointer) hasta el problema, apuntando la última página y el último bloque. */
export function situar(
  ir: Sitio,
  ruta: string,
): Pick<AvisoDiseno, 'pagina' | 'nodo' | 'nombre' | 'zona'> {
  const pasos = ruta.split('/').slice(1);
  const lugar = {
    pagina: null as Id | null,
    nodo: null as Id | null,
    nombre: '',
    zona: 'sitio' as AvisoDiseno['zona'],
  };
  let actual: unknown = ir;
  for (const [i, paso] of pasos.entries()) {
    if (!actual || typeof actual !== 'object') break;
    actual = (actual as Record<string, unknown>)[paso.replaceAll('~1', '/').replaceAll('~0', '~')];
    if (!actual || typeof actual !== 'object') break;
    if (i === 1 && pasos[0] === 'pages') {
      const pagina = actual as Sitio['pages'][number];
      Object.assign(lugar, { pagina: pagina.id, zona: 'pagina' });
      lugar.nombre = pagina.title[ir.languages.default] || pagina.id;
    } else if (i === 1 && pasos[0] === 'components') {
      Object.assign(lugar, { zona: 'componente' });
      lugar.nombre = (actual as Sitio['components'][number]).name;
    } else if (lugar.zona !== 'componente' && 'type' in actual && 'id' in actual) {
      const nodo = actual as Nodo | Seccion;
      Object.assign(lugar, { nodo: nodo.id, zona: 'bloque' });
      lugar.nombre = (nodo.type !== 'icon' && nodo.name) || nodo.type;
    }
  }
  return lugar;
}

export function avisosDeDiseno(
  ir: Sitio,
  problemas: readonly Problema[],
  datos: Pick<DatosRender, 'images' | 'files'>,
): AvisoDiseno[] {
  const avisos: AvisoDiseno[] = problemas.map((p) => ({
    codigo: p.code,
    grave: p.severity === 'error',
    ruta: p.path,
    idioma: (RE_IDIOMA.exec(p.path)?.[1] as Idioma | undefined) ?? null,
    ...situar(ir, p.path),
  }));
  const falta = (ruta: string): void => {
    avisos.push({
      codigo: 'recurso_falta',
      grave: false,
      ruta,
      idioma: null,
      ...situar(ir, ruta),
    });
  };
  mapearSitio(ir, {
    imagen: (v, lugar) => {
      if ('asset' in v && !(`a:${v.asset}` in datos.images)) falta(lugar.ruta);
      return v;
    },
    enlace: (v, lugar) => {
      if ('file' in v && !(`a:${v.file}` in datos.files)) falta(lugar.ruta);
      return v;
    },
  });
  // Primero lo que impide guardar; dentro de cada grupo, el orden del diseño.
  return avisos.sort((a, b) => Number(b.grave) - Number(a.grave));
}

/** Los ficheros del sitio que usa el diseño: no se pueden borrar sin dejar un hueco. */
export function recursosEnUso(ir: Sitio): Set<string> {
  const usados = new Set<string>();
  mapearSitio(ir, {
    imagen: (v) => {
      if ('asset' in v) usados.add(v.asset);
      return v;
    },
    enlace: (v) => {
      if ('file' in v) usados.add(v.file);
      return v;
    },
  });
  return usados;
}
