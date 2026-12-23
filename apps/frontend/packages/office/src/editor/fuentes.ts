/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Dónde guarda el folio las fuentes de la bibliografía y el estilo de cita: en el VALOR de
 * `<section data-bibliography='{"estilo":…,"fuentes":[…]}'>`.
 *
 * Antes iban en un `<script type="application/json" data-sytue-sources>`, que el saneador
 * quita (al abrir en la web y al guardar en el servidor): las fuentes se perdían al recargar
 * y las citas se quedaban sin dueño. Un atributo que el saneador respeta las conserva, y una
 * app sin actualizar ya entiende ese atributo, así que no pasa a solo lectura. El `<script>`
 * de un documento que aún lo tenga se sigue leyendo y se retira al escribir.
 */
import { esEstiloDeCita, type EstiloDeCita, type Source, type SourceType } from './bibliography';

const SCRIPT = 'script[data-sytue-sources]';
export const SECCION_BIBLIOGRAFIA = 'section[data-bibliography]';

const TIPOS: readonly SourceType[] = ['libro', 'articulo', 'web'];

/** Coacción tolerante a texto (un doc antiguo o corrupto no debe romper el editor). */
const str = (v: unknown): string => (typeof v === 'string' ? v : '');

function normalizar(raw: unknown): Source {
  const r = (raw ?? {}) as Record<string, unknown>;
  const url = str(r.url).trim();
  return {
    id: str(r.id),
    type: TIPOS.includes(r.type as SourceType) ? (r.type as SourceType) : 'libro',
    author: str(r.author),
    title: str(r.title),
    year: str(r.year),
    publisher: str(r.publisher),
    ...(url ? { url } : {}),
  };
}

export interface Fuentes {
  estilo: EstiloDeCita;
  fuentes: Source[];
}

/** Las fuentes y el estilo del folio; sin nada, o con el JSON roto, ninguna y APA. */
export function leerFuentes(root: HTMLElement | null): Fuentes {
  const leer = (texto: string | null | undefined): Fuentes | null => {
    if (!texto) return null;
    try {
      const d: unknown = JSON.parse(texto);
      const lista = Array.isArray(d) ? d : (d as { fuentes?: unknown } | null)?.fuentes;
      if (!Array.isArray(lista)) return null;
      const estilo = Array.isArray(d) ? 'apa' : (d as { estilo?: unknown }).estilo;
      return {
        estilo: esEstiloDeCita(estilo) ? estilo : 'apa',
        fuentes: lista.map(normalizar).filter((s) => s.id !== ''),
      };
    } catch {
      return null;
    }
  };
  return (
    leer(root?.querySelector(SECCION_BIBLIOGRAFIA)?.getAttribute('data-bibliography')) ??
    leer(root?.querySelector(SCRIPT)?.textContent) ?? { estilo: 'apa', fuentes: [] }
  );
}

/** La sección de la bibliografía, creada antes de las notas al pie si no la hay. */
export function seccionBibliografia(root: HTMLElement): HTMLElement {
  const ya = root.querySelector<HTMLElement>(SECCION_BIBLIOGRAFIA);
  if (ya) return ya;
  const s = document.createElement('section');
  s.setAttribute('data-bibliography', '');
  root.insertBefore(s, root.querySelector(':scope > section[data-footnotes]'));
  return s;
}

/** Escribe las fuentes y el estilo. No emite `input`: lo hace quien llama. */
export function escribirFuentes(root: HTMLElement, f: Fuentes): void {
  root.querySelectorAll(SCRIPT).forEach((n) => n.remove());
  const ya = root.querySelector<HTMLElement>(SECCION_BIBLIOGRAFIA);
  if (f.fuentes.length === 0 && f.estilo === 'apa') {
    // Sin nada que recordar: la sección vacía sobra; la generada se queda, sin datos.
    if (ya?.childNodes.length) ya.setAttribute('data-bibliography', '');
    else ya?.remove();
    return;
  }
  seccionBibliografia(root).setAttribute('data-bibliography', JSON.stringify(f));
}
