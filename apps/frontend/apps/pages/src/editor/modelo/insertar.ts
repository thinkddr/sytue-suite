/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que entra en el diseño desde fuera de él: la biblioteca de secciones, el portapapeles y la IA.
 * Se adapta al sitio (idiomas, enlaces, imágenes), estrena identificadores y pasa por el validador
 * antes de quedarse.
 */

import {
  validar,
  type Enlace,
  type Id,
  type Nodo,
  type Seccion,
  type Sitio,
  type Textos,
} from '@sytue/pages-render';
import { clonarNodoConNuevosIds, conAnclaLibre, elementosDePaginas } from './operaciones';
import { mapearNodo } from './textos';

/**
 * ¿Se puede guardar lo nuevo igual que lo anterior? Se cuentan los errores en vez de exigir cero:
 * un borrador que ya traía uno no tiene por qué impedir seguir trabajando.
 */
export function empeora(antes: Sitio, despues: Sitio): boolean {
  const errores = (ir: Sitio) =>
    validar(ir, { modo: 'borrador' }).filter((p) => p.severity === 'error').length;
  return errores(despues) > errores(antes);
}

/** Deja solo los idiomas del sitio, y el principal siempre con texto si había alguno. */
function enIdiomasDe(ir: Sitio): <V extends object>(v: V) => V {
  const idiomas = [ir.languages.default, ...ir.languages.others] as string[];
  return (v) => {
    const de = v as Record<string, unknown>;
    const salida: Record<string, unknown> = {};
    for (const idioma of idiomas) if (de[idioma] !== undefined) salida[idioma] = de[idioma];
    const principal = ir.languages.default;
    const otro = de.es ?? de.en ?? Object.values(de)[0];
    if (salida[principal] === undefined && otro !== undefined) salida[principal] = otro;
    return salida as typeof v;
  };
}

/**
 * Copia un bloque para meterlo en `ir`. Con `ajeno` (viene de otro sitio) se quitan además sus
 * imágenes, documentos y productos: son de aquel sitio y aquí no existen.
 */
export function adaptarNodo(ir: Sitio, nodo: Nodo | Seccion, ajeno: boolean): Nodo | Seccion {
  const paginas = new Set(ir.pages.map((p) => p.id));
  const portada: Enlace = { page: ir.pages[0]?.id ?? '' };
  const enlace = (v: Enlace): Enlace => {
    if ('page' in v) return paginas.has(v.page) ? v : portada;
    return ajeno && ('file' in v || 'product' in v) ? portada : v;
  };
  const idiomas = enIdiomasDe(ir);
  const adaptado = mapearNodo(clonarNodoConNuevosIds(sinMenusRotos(ir, nodo, paginas)), {
    textos: idiomas,
    ricos: idiomas,
    enlace,
    ...(ajeno
      ? { imagen: (v) => ('asset' in v ? { placeholder: 'photo' as const } : v) }
      : undefined),
  });
  return ajeno ? conProductosDeAqui(adaptado) : adaptado;
}

/** Un menú de muestra apunta a páginas de su plantilla: aquí lleva a las de este sitio. */
function sinMenusRotos(ir: Sitio, nodo: Nodo | Seccion, paginas: ReadonlySet<Id>): Nodo | Seccion {
  if (nodo.type === 'section' || nodo.type === 'frame') {
    return {
      ...nodo,
      children: nodo.children.map((h) => sinMenusRotos(ir, h, paginas) as Nodo),
    };
  }
  if (nodo.type !== 'menu') return nodo;
  const roto = nodo.items.some((it) => 'page' in it.link && !paginas.has(it.link.page));
  return roto ? { ...nodo, items: elementosDePaginas(ir.pages, ir.languages.default) } : nodo;
}

function conProductosDeAqui(nodo: Nodo | Seccion): Nodo | Seccion {
  if (nodo.type === 'section' || nodo.type === 'frame') {
    return { ...nodo, children: nodo.children.map((h) => conProductosDeAqui(h) as Nodo) };
  }
  return nodo.type === 'product_grid' && 'products' in nodo.source
    ? { ...nodo, source: { all: true } }
    : nodo;
}

/**
 * Mete una sección en una página, detrás de la indicada o al final. Una cabecera o un pie ocupan su
 * sitio en toda la web y sustituyen a los que hubiera.
 */
export function insertarSeccion(
  ir: Sitio,
  paginaId: Id,
  seccion: Seccion,
  { ajeno = false, detrasDe }: { ajeno?: boolean; detrasDe?: Id | null } = {},
): { ir: Sitio; id: Id } {
  const nueva = adaptarNodo(ir, seccion, ajeno) as Seccion;
  if (nueva.kind === 'header') return { ir: { ...ir, header: nueva }, id: nueva.id };
  if (nueva.kind === 'footer') return { ir: { ...ir, footer: nueva }, id: nueva.id };
  const libre = conAnclaLibre(ir, paginaId, nueva);
  return {
    ir: {
      ...ir,
      pages: ir.pages.map((p) => {
        if (p.id !== paginaId) return p;
        const i = p.sections.findIndex((s) => s.id === detrasDe);
        const secciones = [...p.sections];
        secciones.splice(i === -1 ? secciones.length : i + 1, 0, libre);
        return { ...p, sections: secciones };
      }),
    },
    id: libre.id,
  };
}

/** El primer texto de una sección, para nombrarla en una lista. */
export function resumenDe(nodo: Nodo | Seccion, idioma: keyof Textos): string {
  let texto = '';
  mapearNodo(nodo, {
    ricos: (v) => {
      texto ||= (v[idioma] ?? v.es ?? v.en ?? []).map((t) => t.text).join('');
      return v;
    },
  });
  return texto;
}
