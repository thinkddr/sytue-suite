/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los estilos propios en el folio: ponerlos, crearlos con el formato de lo elegido, cambiarlos —y con
 * ellos todo lo que los usa— y borrarlos. Lo que es un estilo, y lo que hace a un párrafo, está en
 * estilosPropios.ts; el gemelo de Fyne es `docus/estilospropios.go`.
 */
import {
  ATRIBUTO_ESTILO,
  absorberLetra,
  aislar,
  comun,
  cssDeEstilo,
  declaracionesDe,
  enOrden,
  escribirCss,
  esEstiloBase,
  estiloDeBloque,
  estiloPorId,
  estilosDe,
  formatoDeBloque,
  letraDeTexto,
  ponerCapaDeEstilos,
  ponerEstilo,
  quitarDeTramo,
  reaplicarEstilos,
  repiteLetra,
  siguienteDe,
  sinEstilo,
  porVestir,
  vestirDeSiempre,
  type EstiloPropio,
  type TipoDeEstilo,
} from '../estilosPropios';
import { closestInRoot, dispatchInput, getEditorRoot, placeCaretIn, rangoVivo } from './exec';
import { conDeshacer } from './historia';
import {
  conservandoSeleccion,
  parrafos,
  seleccionar,
  textosDelRango,
  textosElegidos,
} from './ordenes';
import { ajenasDe } from './seccionesProtegidas';

const TRAMO = `span[${ATRIBUTO_ESTILO}]`;
const BLOQUE = 'p,h1,h2,h3,h4,h5,h6,blockquote,li';

/** Los párrafos elegidos que admiten el estilo: un elemento de lista, solo los propios. */
const admiten = (es: readonly EstiloPropio[], id: string): HTMLElement[] =>
  parrafos().filter(
    (p) =>
      p.tagName !== 'LI' ||
      (estiloPorId(es, id) !== undefined && (id === 'p' || !esEstiloBase(id))) ||
      (id === 'p' && p.hasAttribute(ATRIBUTO_ESTILO)),
  );

/** `exec('heading' | 'paragraphStyle')`: da a lo elegido un estilo, propio o de siempre. Uno de
 *  carácter va al texto, que lo pierde si ya lo llevaba todo. */
export function ponerEstiloElegido(root: HTMLElement, valor: string): boolean {
  const es = estilosDe(root);
  if (estiloPorId(es, valor)?.type === 'c') return ponerEstiloDeTexto(es, valor, true);
  const id = estiloPorId(es, valor) || esEstiloBase(valor) ? valor : 'p';
  const ps = admiten(es, id);
  ponerEnParrafos(ps, es, id);
  return ps.length > 0;
}

function ponerEnParrafos(
  ps: readonly HTMLElement[],
  es: readonly EstiloPropio[],
  id: string,
): HTMLElement[] {
  const vacio = ps.length === 1 && !ps[0]!.textContent; // el cursor está en el propio bloque
  const out = conservandoSeleccion(() => ps.map((p) => ponerEstilo(p, es, id)));
  if (vacio) placeCaretIn(out[0]);
  return out;
}

/** Da al texto elegido (o a la palabra del cursor) un estilo de carácter en lugar del que llevara.
 *  El formato puesto a mano de lo mismo que dice el estilo se va; el resto se queda. */
function ponerEstiloDeTexto(es: readonly EstiloPropio[], id: string, alterna: boolean): boolean {
  const textos = textosElegidos();
  const [primero, ultimo] = [textos[0], textos.at(-1)];
  if (!primero || !ultimo) return false;
  const quitar =
    alterna &&
    textos.every((t) => t.parentElement?.closest(TRAMO)?.getAttribute(ATRIBUTO_ESTILO) === id);
  const dice = declaracionesDe(es, id);
  for (const t of textos) {
    soltar(t, es, quitar ? [] : dice.map(([k]) => k));
    if (quitar) continue;
    const previo = t.previousSibling;
    if (
      previo instanceof HTMLElement &&
      previo.matches(TRAMO) &&
      textos.includes(previo.lastChild as Text)
    ) {
      previo.append(t); // el navegador parte el texto en trozos: un solo tramo para los que van seguidos
      continue;
    }
    const span = document.createElement('span');
    span.setAttribute(ATRIBUTO_ESTILO, id);
    if (dice.length > 0) span.setAttribute('style', escribirCss(dice));
    t.replaceWith(span);
    span.append(t);
  }
  seleccionar(primero, 0, ultimo, ultimo.length);
  return true;
}

/** Deja sin estilo de carácter el texto elegido, para «Borrar formato». */
export function quitarEstiloDeTexto(): void {
  const root = getEditorRoot();
  const r = rangoVivo();
  if (!root || !r || r.collapsed) return;
  if (!textosDelRango(r).some(({ n }) => n.parentElement?.closest(TRAMO))) return;
  conDeshacer(root, () => {
    const textos = textosElegidos();
    const es = estilosDe(root);
    textos.forEach((t) => soltar(t, es, []));
    seleccionar(textos[0]!, 0, textos.at(-1)!, textos.at(-1)!.length);
    dispatchInput();
  });
}

/** Saca un texto de su estilo de carácter y de lo que solo le da formato de las propiedades `props`. */
function soltar(t: Text, es: readonly EstiloPropio[], props: readonly string[]): void {
  for (let e = t.parentElement; e && !e.matches(`${BLOQUE},td,th,div`);) {
    const padre: HTMLElement | null = e.parentElement;
    if (e.matches(TRAMO)) {
      aislar(e, t);
      quitarDeTramo(e, es);
    } else if (props.length > 0 && repiteLetra(e, props)) {
      aislar(e, t);
      e.replaceWith(...Array.from(e.childNodes));
    }
    e = padre;
  }
}

/* ---------- Mirar ---------- */

/** El estilo de carácter bajo el cursor, si lo lleva también el otro extremo de lo elegido; ''. */
export function estiloDeTextoDelCursor(): string {
  const r = rangoVivo();
  const de = (n: Node | undefined): string =>
    closestInRoot(n, TRAMO)?.getAttribute(ATRIBUTO_ESTILO) ?? '';
  const id = de(r?.startContainer);
  return id === de(r?.endContainer) ? id : '';
}

/** El estilo del párrafo del cursor, propio o de siempre. */
export function estiloDeParrafoDelCursor(): string {
  const root = getEditorRoot();
  const p = parrafos()[0];
  return root && p ? estiloDeBloque(estilosDe(root), p) : 'p';
}

/** El CSS de lo elegido con el que nace un estilo de ese tipo: de uno de párrafo, lo del bloque y la
 *  letra que comparte su texto; de uno de carácter, la que comparte lo elegido. */
export function formatoParaEstilo(tipo: TipoDeEstilo): string {
  if (tipo === 'p') {
    const p = parrafos()[0];
    return p ? formatoDeBloque(p) : '';
  }
  const r = rangoVivo();
  if (!r) return '';
  const textos = r.collapsed
    ? [r.startContainer].filter((n) => n instanceof Text)
    : textosDelRango(r).map(({ n }) => n);
  return cssDeEstilo(escribirCss(comun(textos.map(letraDeTexto))), 'c');
}

/* ---------- Cambiar los estilos ---------- */

/** Pone o cambia un estilo del documento, y con él todo lo que lo usa. Con `estrenar` lo lleva además
 *  lo elegido; con `tomado`, el párrafo del que salió su formato deja de llevarlo a mano. */
export function guardarEstilo(
  s: EstiloPropio,
  { estrenar, tomado }: { estrenar: boolean; tomado: boolean },
): void {
  cambiarEstilos(
    (antes) =>
      enOrden(estiloPorId(antes, s.id) ? antes.map((e) => (e.id === s.id ? s : e)) : [...antes, s]),
    (es, ajena) => {
      if (s.type === 'c') {
        if (estrenar) ponerEstiloDeTexto(es, s.id, false);
        return;
      }
      let ps = admiten(es, s.id);
      const elPrimero = ps[0] && !ajena(ps[0]) ? 0 : -1;
      ps = ps.filter((p) => !ajena(p));
      if (estrenar) ps = ponerEnParrafos(ps, es, s.id);
      const origen = ps[elPrimero];
      if (tomado && origen && estiloDeBloque(es, origen) === s.id)
        conservandoSeleccion(() => absorberLetra(origen));
    },
  );
}

export function borrarEstilo(id: string): void {
  cambiarEstilos((antes) => sinEstilo(antes, id));
}

/** Deja otros estilos en UN paso de deshacer. Lo que hay dentro de una sección protegida de otra
 *  persona se queda como estaba. */
function cambiarEstilos(
  nuevos: (antes: EstiloPropio[]) => EstiloPropio[],
  despues?: (es: readonly EstiloPropio[], ajena: (el: Element) => boolean) => void,
): void {
  const root = getEditorRoot();
  if (!root) return;
  conDeshacer(root, () => {
    const ajenas = ajenasDe(root);
    const ajena = (el: Element): boolean => ajenas.some((a) => a.contains(el));
    const antes = estilosDe(root);
    const es = nuevos(estilosDe(root));
    conservandoSeleccion(() => {
      ponerCapaDeEstilos(root, es);
      reaplicarEstilos(root, antes, es, ajena);
    });
    despues?.(es, ajena);
    dispatchInput();
  });
}

/**
 * Tras un Intro al final de un párrafo con estilo propio, el nuevo lleva el que dice «Estilo del
 * párrafo siguiente» o, sin decirlo, el mismo: detrás de un título, el navegador abre uno normal.
 */
export function trasNuevoParrafo(root: HTMLElement): void {
  const nuevo = closestInRoot(rangoVivo()?.startContainer, BLOQUE);
  const previo = nuevo?.previousElementSibling;
  if (!nuevo || nuevo.textContent !== '' || !previo?.hasAttribute(ATRIBUTO_ESTILO)) return;
  const es = estilosDe(root);
  const s = estiloPorId(es, previo.getAttribute(ATRIBUTO_ESTILO) ?? '');
  if (s?.type !== 'p') return;
  const id = siguienteDe(s);
  if (estiloDeBloque(es, nuevo) === id && nuevo.hasAttribute(ATRIBUTO_ESTILO)) return;
  conDeshacer(root, () => placeCaretIn(ponerEstilo(nuevo, es, id)));
}

/** Lo que acaba de llegar al folio (pegado, una lista deshecha, un párrafo tras una tabla) sin la
 *  letra de los estilos de siempre que el documento cambia, la coge. */
export function vestirLoNuevo(root: HTMLElement): void {
  const es = estilosDe(root);
  const ajenas = ajenasDe(root);
  const ajena = (el: Element): boolean => ajenas.some((a) => a.contains(el));
  if (porVestir(root, es).every(ajena)) return;
  conDeshacer(root, () => vestirDeSiempre(root, es, ajena));
}
