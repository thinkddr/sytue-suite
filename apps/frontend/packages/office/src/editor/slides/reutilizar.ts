/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * «Reutilizar diapositivas»: llevar diapositivas de otra presentación a esta. Todo entra con ids
 * nuevos —diapositiva, cajas, grupos y conectores—; las notas, la transición y las animaciones
 * van con ellas, y un enlace a otra diapositiva la sigue si también se trae y, si no, se quita.
 * Las secciones vienen si se piden; los comentarios no van en el contenido (anclaDiapo.ts), y la
 * protección es de la otra presentación y se queda en ella.
 *
 * Con el tema de esta presentación, la diapositiva toma su fondo, su tinta, su patrón y la
 * disposición que se llame igual. «Conservar el tema de origen» la deja como se ve allí: su fondo
 * pasa a ser propio, la letra y el color que daba el tema se escriben en el texto, y lo que
 * ponían su patrón y su disposición entra como una disposición más de esta presentación, que
 * tapa el patrón: es lo que hace también importar un .pptx con varios patrones.
 *
 * Módulo puro; los casos (`test/vectores/diapos-reutilizar.json`) los recorre también la app
 * nativa (`apps/fyne/diapos/reutilizar.go`).
 */
import type { Slide, SlideBox, SlideLayout, SlidesModel } from '../types';
import { remapConnectorIds } from './connector';
import { layoutsOf, MAX_LAYOUTS, nextLayoutId, sanitizeLayouts } from './disenos';
import { conSeccion, insertarConSecciones, seccionDe, seccionesDe } from './secciones';
import { normalizeHex } from './temas';
import { seEscribe, tintaDeForma } from './textoForma';

/** El fondo, la tinta y la letra con los que se ve una diapositiva (`slideVisuals`). */
export interface Aspecto {
  bg: string;
  ink: string;
  font?: string;
}

export interface OpcionesReutilizar {
  /** Detrás de qué diapositiva entran (0-based). */
  tras: number;
  /** Conservar el tema de origen. */
  conservar: boolean;
  /** Traer sus secciones; es el nombre de la que toman las que no están en ninguna. */
  secciones?: string | undefined;
  /** El título de la presentación de origen: nombra la disposición que no tiene nombre. */
  titulo: string;
  nuevoId: () => string;
  aspecto: (m: SlidesModel, s: Slide) => Aspecto;
  /** Las disposiciones de serie, para las presentaciones que no llevan las suyas. */
  serie: () => SlideLayout[];
}

/** La letra de los documentos que no eligen otra (`--font-document`). */
const LETRA = 'Figtree';
const PAPEL = '#FFFFFF';

const DE_BLOQUE =
  /^<\/?(?:p|h[1-6]|li|ul|ol|div|blockquote|pre|table|thead|tbody|tfoot|tr|td|th|colgroup|col|caption|figure|figcaption|hr)\b/i;

/** Pone un estilo al texto de cada párrafo; el que ya diga el suyo, manda. */
export function conEstilo(html: string, estilo: string): string {
  if (estilo === '') return html;
  let out = '';
  let dentro = false;
  for (const x of html.match(/<[^>]*>|[^<]+/g) ?? []) {
    if (DE_BLOQUE.test(x)) {
      if (dentro) out += '</span>';
      dentro = false;
    } else if (!dentro && x.trim() !== '' && !/^<br\b/i.test(x)) {
      out += `<span style="${estilo}">`;
      dentro = true;
    }
    out += x;
  }
  return dentro ? `${out}</span>` : out;
}

/** El estilo que hay que escribir en una caja para que se lea en `d` como se leía en `o`. */
function estiloQueFalta(b: SlideBox, o: Aspecto, d: Aspecto): string {
  const tinta = (a: Aspecto): string =>
    (b.kind === 'shape' ? tintaDeForma(b.fill, a.ink) : a.ink).toUpperCase();
  const css: string[] = [];
  if (tinta(o) !== tinta(d)) css.push(`color:${tinta(o)}`);
  if ((o.font ?? LETRA) !== (d.font ?? LETRA)) css.push(`font-family:${o.font ?? LETRA}`);
  return css.join(';');
}

const conLetra = (b: SlideBox, o: Aspecto, d: Aspecto): SlideBox =>
  seEscribe(b) && b.html ? { ...b, html: conEstilo(b.html, estiloQueFalta(b, o, d)) } : b;

/** Una disposición sin sus ids, para saber si ya está. */
const firma = (l: SlideLayout): string =>
  JSON.stringify(
    [l.name, l.boxes, l.decor ?? [], l.connectors ?? [], l.hideMaster ?? false],
    (k, v) => (k === 'id' ? undefined : (v as unknown)),
  );

/** La misma disposición con ids nuevos en lo que lleva. */
const conIds = (l: SlideLayout, id: () => string): SlideLayout => {
  const nuevos = <T extends { id: string }>(xs: readonly T[]): T[] =>
    xs.map((x) => ({ ...x, id: id() }));
  return {
    ...l,
    boxes: nuevos(l.boxes),
    ...(l.decor && { decor: nuevos(l.decor) }),
    ...(l.connectors && { connectors: nuevos(l.connectors) }),
  };
};

const hex = (c: string): string => normalizeHex(c) ?? PAPEL;

/**
 * Las diapositivas `indices` de `origen` (en el orden de allí) detrás de la `tras` de `destino`:
 * lo que cambia en la presentación, cuántas han entrado y en cuál se ha convertido cada una.
 */
export function reutilizar(
  destino: SlidesModel,
  origen: SlidesModel,
  indices: readonly number[],
  op: OpcionesReutilizar,
): Pick<SlidesModel, 'slides' | 'master'> & { n: number; ids: Map<string, string> } {
  const elegidas = [...new Set(indices)]
    .filter((i) => origen.slides[i] !== undefined)
    .sort((a, b) => a - b);
  const pos = Math.min(Math.max(op.tras + 1, 0), destino.slides.length);
  const suyas = layoutsOf(origen.master?.layouts, op.serie);
  const deAqui = layoutsOf(destino.master?.layouts, op.serie);
  let disenos = deAqui;

  const nuevas = elegidas.map((i): Slide => {
    const s = origen.slides[i]!;
    const ids = new Map<string, string>();
    const grupos = new Map<string, string>();
    let boxes = s.boxes.map((b): SlideBox => {
      const { action, groupId, ...resto } = b;
      const id = op.nuevoId();
      ids.set(b.id, id);
      if (groupId !== undefined && !grupos.has(groupId)) grupos.set(groupId, op.nuevoId());
      const a = typeof action === 'number' ? elegidas.indexOf(action - 1) : -1;
      return {
        ...resto,
        id,
        ...(groupId !== undefined ? { groupId: grupos.get(groupId)! } : {}),
        ...(typeof action !== 'number'
          ? action !== undefined && { action }
          : a >= 0 && { action: pos + a + 1 }),
      };
    });
    const { layout, connectors, ...resto } = conSeccion(s, undefined);
    const nueva: Slide = { ...resto, id: op.nuevoId(), boxes };
    if (connectors?.length)
      nueva.connectors = remapConnectorIds(connectors, ids).map((c) => ({
        ...c,
        id: op.nuevoId(),
      }));
    const suya = suyas.find((l) => l.id === layout);
    const igual = suya && deAqui.find((l) => l.name === suya.name);
    if (!op.conservar) return igual ? { ...nueva, layout: igual.id } : nueva;

    const antes = op.aspecto(origen, s);
    const fondo = hex(antes.bg);
    if (
      (!s.bg || s.bg === 'transparent') &&
      fondo !== hex(op.aspecto(destino, { id: '', boxes: [] }).bg)
    )
      nueva.bg = fondo;
    const ahora = op.aspecto(destino, nueva);
    boxes = boxes.map((b) => conLetra(b, antes, ahora));
    nueva.boxes = boxes;

    const decor = s.hideMaster
      ? []
      : [...(suya?.hideMaster ? [] : (origen.master?.boxes ?? [])), ...(suya?.decor ?? [])];
    const lineas = s.hideMaster ? [] : (suya?.connectors ?? []);
    if (decor.length === 0 && lineas.length === 0) {
      // No llevaba nada detrás: que tampoco lo lleve aquí.
      const lleva = [
        ...(igual?.hideMaster ? [] : (destino.master?.boxes ?? [])),
        ...(igual?.decor ?? []),
      ];
      if (lleva.length > 0 || igual?.connectors?.length) nueva.hideMaster = true;
      return igual ? { ...nueva, layout: igual.id } : nueva;
    }
    const pintadas = decor.map((b) => conLetra(b, antes, ahora));
    const [propia] = sanitizeLayouts([
      {
        id: nextLayoutId(disenos),
        name: suya?.name || op.titulo,
        boxes: suya?.boxes ?? [],
        decor: pintadas,
        connectors: lineas,
        hideMaster: true,
      },
    ]);
    const hay = propia && disenos.find((l) => firma(l) === firma(propia));
    if (hay) return { ...nueva, layout: hay.id };
    if (!propia || disenos.length >= MAX_LAYOUTS) {
      // Sin sitio para otra disposición, lo de detrás entra como cajas de la diapositiva.
      nueva.boxes = [...pintadas.map((b) => ({ ...b, id: op.nuevoId() })), ...boxes];
      return { ...nueva, hideMaster: true };
    }
    disenos = [...disenos, conIds(propia, op.nuevoId)];
    return { ...nueva, layout: propia.id };
  });

  const deOrigen = seccionesDe(origen.slides);
  const conSuSeccion =
    op.secciones === undefined || deOrigen.length === 0
      ? nuevas
      : nuevas.map((s, k) => {
          const i = elegidas[k]!;
          const cual = (j: number): number => deOrigen.findLastIndex((x) => x.desde <= j);
          return k > 0 && cual(elegidas[k - 1]!) === cual(i)
            ? s
            : conSeccion(s, seccionDe(origen.slides, i) || op.secciones);
        });
  return {
    slides: insertarConSecciones(destino.slides, pos, conSuSeccion, op.secciones ?? ''),
    ...(disenos !== deAqui
      ? { master: { boxes: destino.master?.boxes ?? [], layouts: disenos } }
      : {}),
    n: nuevas.length,
    ids: new Map(elegidas.map((i, k) => [origen.slides[i]!.id, nuevas[k]!.id])),
  };
}
