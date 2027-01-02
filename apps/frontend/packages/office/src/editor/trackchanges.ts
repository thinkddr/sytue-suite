/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Control de cambios (track changes) — núcleo PURO (BLUEPRINT.md §3, encargo
 * «modo control de cambios»). EL HTML ES EL MODELO: una edición rastreada se
 * marca en el propio HTML del folio con `<ins data-track …>` (inserción) o
 * `<del data-track …>` (borrado), con autoría escapada y color por autor inline
 * (viaja en el HTML, sin registro externo). Aquí solo funciones sin DOM: generar
 * la marca (escapando el dato del autor, frontera de confianza) y NORMALIZAR
 * marcas adyacentes del mismo autor (colapsa una racha en una sola marca). El
 * pegamento DOM vivo (interceptar beforeinput, mover el caret) vive en
 * canvas/exec.ts: hornea las marcas con insertionHtml/deletionHtml y funde las
 * contiguas sobre nodos VIVOS (coalesceMark, O(1) y sin mover el caret); esta
 * mergeAdjacentTrackMarks es la especificación PURA de esa fusión (string→string),
 * cubierta por test/trackchanges.test.ts.
 *
 * Aquí viven además la PERSISTENCIA del modo por documento (una sentinela invisible al
 * frente del HTML — el modo VIVE en el contenido, que ES el modelo, y viaja con el
 * autosave) y cómo se LISTAN y se RESUELVEN las marcas (aceptar/rechazar), también las
 * que deja la comparación de documentos.
 */

// peerColor es una función PURA (hash → token de la paleta de marca) y no arrastra
// DOM ni estado, así que reutilizarla aquí respeta el carácter puro de este núcleo
// y deja UNA sola fuente de verdad para «autor → color»: el mismo autor sale del
// mismo color en su caret, su avatar de cabecera y sus marcas de control de cambios.
import { saneaHtmlDeDocumento } from '@sytue/ui';
import { peerColor } from './state/cursors';
import { BORRADO, conFormatoDe, INSERTADO, sinMarca } from './trackhojas';

/** Autor de una marca de rastreo: nombre visible + id estable (sub de sesión). */
export interface TrackAuthor {
  name: string;
  id: string;
}

const HTML_ESCAPES: Record<string, string> = {
  '&': '&amp;',
  '<': '&lt;',
  '>': '&gt;',
  '"': '&quot;',
  "'": '&#39;',
};

/** Escapa datos del usuario antes de inyectarlos en el HTML (anti-XSS). */
function escapeHtml(text: string): string {
  return text.replace(/[&<>"']/g, (ch) => HTML_ESCAPES[ch] ?? ch);
}

/**
 * Color de marca estable derivado del id del autor: un token de la paleta de
 * marca (`--sytue-avatar-1..6`), NO un matiz arbitrario. Distingue autores sin
 * registro de identidad y va inline en cada marca para sobrevivir a la recarga.
 * Delega en peerColor para que el color coincida con el caret y el avatar del
 * mismo autor, y para no salirse de Graphite & Brass sobre el folio.
 */
export function authorColor(id: string): string {
  return peerColor(id);
}

/** Atributos comunes de una marca: bandera `data-track`, autoría escapada, sello
 *  de tiempo y color por autor (variable CSS inline que consume editor.css). */
function trackAttrs(author: TrackAuthor, ts: number): string {
  return (
    ` data-track data-author="${escapeHtml(author.name)}"` +
    ` data-author-id="${escapeHtml(author.id)}" data-ts="${ts}"` +
    ` style="--sytue-track:${authorColor(author.id)}"`
  );
}

/** `<ins data-track …>texto</ins>` con el texto escapado; '' si el texto es vacío. */
export function insertionHtml(text: string, author: TrackAuthor, ts: number): string {
  return text === '' ? '' : `<ins${trackAttrs(author, ts)}>${escapeHtml(text)}</ins>`;
}

/** `<del data-track …>texto</del>` con el texto escapado; '' si el texto es vacío. */
export function deletionHtml(text: string, author: TrackAuthor, ts: number): string {
  return text === '' ? '' : `<del${trackAttrs(author, ts)}>${escapeHtml(text)}</del>`;
}

/** Marca un elemento como insertado o borrado ENTERO: lo que un `<ins>` no puede envolver. El color va
 *  en su atributo, que el `style` es suyo. Gemelo de `AutorDeMarcas.enNodo` (marcas_html.go). */
export function marcarNodo(
  el: HTMLElement,
  tipo: 'ins' | 'del',
  autor: TrackAuthor,
  ts: number,
): void {
  ponerMarca(el, 'data-track-nodo', tipo, autor, ts);
}

/** Marca un bloque como cambiado de formato: `antes` es su HTML de entonces. */
export function marcarAntes(el: HTMLElement, antes: string, autor: TrackAuthor, ts: number): void {
  ponerMarca(el, 'data-track-antes', antes, autor, ts);
}

function ponerMarca(
  el: HTMLElement,
  clave: string,
  valor: string,
  autor: TrackAuthor,
  ts: number,
): void {
  el.setAttribute(clave, valor);
  el.setAttribute('data-author', autor.name);
  el.setAttribute('data-author-id', autor.id);
  el.setAttribute('data-ts', String(ts));
  el.setAttribute('data-track-color', /avatar-([1-6])/.exec(authorColor(autor.id))?.[1] ?? '1');
}

/** Si el elemento es una inserción de ese autor aún sin aceptar: borrarlo es retirarlo. */
export const esInsercionDe = (el: HTMLElement, autor: TrackAuthor): boolean =>
  el.getAttribute('data-track-nodo') === 'ins' && el.getAttribute('data-author-id') === autor.id;

/** `data-author-id` de una cadena de atributos, o null si no lo trae. */
function authorId(attrs: string): string | null {
  return /\sdata-author-id="([^"]*)"/.exec(attrs)?.[1] ?? null;
}

/** `data-track-movido` de una cadena de atributos, o '' si no lo trae. */
const movimiento = (attrs: string): string =>
  /\sdata-track-movido="([^"]*)"/.exec(attrs)?.[1] ?? '';

/**
 * Colapsa rachas de marcas de rastreo ADYACENTES (sin nada entre medias) del
 * mismo tipo (`<ins>`/`<ins>` o `<del>`/`<del>`) y mismo autor en una sola marca,
 * conservando los atributos de la PRIMERA (su `data-ts` = inicio de la racha).
 * Es conservador: solo toca marcas `data-track` de contenido de texto plano (las
 * del MVP no anidan elementos); cualquier otra cosa —texto suelto entre marcas,
 * marcas de distinto autor, `<ins>`/`<del>` sin `data-track`, contenido con
 * etiquetas— pasa intacto. Función pura (string→string): la usa el pegamento DOM
 * como especificación y la cubre el self-test.
 */
export function mergeAdjacentTrackMarks(html: string): string {
  const mark = /<(ins|del)\b([^>]*)>([^<]*)<\/\1>/g;
  let out = '';
  let lastIndex = 0;
  // Marca ABIERTA (aún sin emitir) con la que podría fundirse la siguiente si es
  // contigua, del mismo tipo y autor. id=null ⇒ no rastreada (nunca funde).
  let open: { tag: string; attrs: string; id: string | null; content: string } | null = null;
  const flush = (): void => {
    if (open) out += `<${open.tag}${open.attrs}>${open.content}</${open.tag}>`;
    open = null;
  };
  for (let m = mark.exec(html); m !== null; m = mark.exec(html)) {
    const [full, tag, attrs, content] = m as unknown as [string, string, string, string];
    const gap = html.slice(lastIndex, m.index); // texto entre la marca previa y esta
    const id = /\sdata-track\b/.test(attrs) ? authorId(attrs) : null;
    if (
      open &&
      gap === '' &&
      id !== null &&
      open.tag === tag &&
      open.id === id &&
      movimiento(open.attrs) === movimiento(attrs)
    ) {
      open.content += content; // contigua + mismo tipo + mismo autor ⇒ fundir
    } else {
      flush();
      out += gap;
      open = { tag, attrs, id, content };
    }
    lastIndex = m.index + full.length;
  }
  flush();
  return out + html.slice(lastIndex);
}

/* ---------- Persistencia del MODO por documento (round-trip en el HTML) ---------- */

/**
 * Sentinela invisible que marca el documento como «en control de cambios». Va al
 * FRENTE del HTML persistido (comentario HTML: ni se renderiza ni cuenta como
 * palabra) para que el modo VIVA en el contenido —que ES el modelo— y viaje con
 * el autosave, la colaboración y las versiones. NO entra al DOM editable:
 * PageCanvas lo retira al cargar y lo antepone al guardar, así el usuario no lo
 * borra al teclear. Resuelve que el `data-track` del root no sobreviva al
 * innerHTML (los atributos del propio root no se serializan con `.innerHTML`).
 */
export const TRACK_SENTINEL = '<!--sytue-track-->';

/** Antepone la sentinela del modo al HTML cuando el control de cambios está activo. */
export const withTrackFlag = (html: string, on: boolean): string =>
  on ? TRACK_SENTINEL + html : html;

/** Separa la sentinela del modo del frente del HTML persistido (round-trip de `on`). */
export const readTrackFlag = (html: string): { on: boolean; html: string } =>
  html.startsWith(TRACK_SENTINEL)
    ? { on: true, html: html.slice(TRACK_SENTINEL.length) }
    : { on: false, html };

/* ---------- Marcas del folio: listarlas y resolverlas ----------
 *
 * Hay tres, y las listan y resuelven igual este fichero y `marcas_html.go` (la app nativa y el
 * servicio), con los mismos vectores (`test/vectores/docus-comparar.json`):
 *
 *   - `<ins|del data-track …>texto</ins|del>`: texto insertado o borrado, con su formato;
 *   - `data-track-nodo="ins|del"` en un elemento: insertado o borrado ENTERO (un párrafo, una fila
 *     de una tabla, una imagen), que un `<ins>` no puede envolver;
 *   - `data-track-antes="<p …>…</p>"` en un bloque: le ha cambiado el formato, y así era.
 *
 * Lo que ha cambiado de sitio es un borrado y una inserción con el mismo `data-track-movido`: resolver una
 * resuelve las dos.
 *
 * Las dos últimas las escribe la comparación de documentos (`comparar.go`) y, con el modo encendido,
 * las ecuaciones y las imágenes, la segunda, y las órdenes de formato (`canvas/formatoRastreado.ts`), la
 * tercera. Trabajan sobre nodos vivos y en orden de documento; el pegamento con el folio es
 * canvas/exec.ts.
 */

export type TipoDeCambio = 'insert' | 'delete' | 'format';

/** Un cambio rastreado localizado en el documento (una fila del panel de revisión). */
export interface TrackedChange {
  /** Ordinal 0-based entre las marcas, en orden de documento. */
  id: number;
  type: TipoDeCambio;
  /** Nombre del autor, tal cual: se pinta como texto. */
  author: string;
  /** Extracto del texto de la marca; '' si no tiene (una raya, una imagen sin descripción). */
  text: string;
  el: HTMLElement;
  /** Las marcas que se han movido con ella, ella incluida; sin poner si no se ha movido. */
  juntas?: TrackedChange[];
}

const MARCAS = 'ins[data-track],del[data-track],[data-track-nodo],[data-track-antes]';

function tipoDeMarca(el: HTMLElement): TipoDeCambio | null {
  if (el.matches(INSERTADO)) return 'insert';
  if (el.matches(BORRADO)) return 'delete';
  return el.getAttribute('data-track-antes') ? 'format' : null;
}

/** Los cambios rastreados de `raiz` en orden de documento; `id` es su sitio en la lista. */
export function listTrackedChanges(raiz: ParentNode): TrackedChange[] {
  const out: TrackedChange[] = [];
  const movidas = new Map<string, TrackedChange[]>();
  raiz.querySelectorAll<HTMLElement>(MARCAS).forEach((el) => {
    const type = tipoDeMarca(el);
    if (!type) return;
    const cambio: TrackedChange = {
      id: out.length,
      type,
      author: el.getAttribute('data-author') ?? '',
      text: el.textContent || (el.getAttribute('alt') ?? ''),
      el,
    };
    out.push(cambio);
    const movimiento = el.getAttribute('data-track-movido');
    if (!movimiento) return;
    cambio.juntas = movidas.get(movimiento) ?? [];
    cambio.juntas.push(cambio);
    movidas.set(movimiento, cambio.juntas);
  });
  return out;
}

/** Dónde se lee suelto lo que solo vale dentro de una tabla. */
const DENTRO_DE: Record<string, [string, string]> = {
  td: ['<table><tbody><tr>', '</tr></tbody></table>'],
  th: ['<table><tbody><tr>', '</tr></tbody></table>'],
  tr: ['<table><tbody>', '</tbody></table>'],
  tbody: ['<table>', '</table>'],
  thead: ['<table>', '</table>'],
  tfoot: ['<table>', '</table>'],
  caption: ['<table>', '</table>'],
};

/** El bloque que describe `data-track-antes`, saneado: viene de un documento compartido. */
export function bloqueDeAntes(html: string): HTMLElement | null {
  const etiqueta = (/^<([a-z0-9]+)/i.exec(html)?.[1] ?? '').toLowerCase();
  if (!etiqueta) return null;
  const [abre, cierra] = DENTRO_DE[etiqueta] ?? ['', ''];
  const t = document.createElement('template');
  t.innerHTML = saneaHtmlDeDocumento(abre + html + cierra);
  let el = t.content.firstElementChild;
  if (abre) while (el && el.localName !== etiqueta) el = el.firstElementChild;
  if (!(el instanceof HTMLElement) || (!abre && t.content.childNodes.length !== 1)) return null;
  sinMarca(el); // una marca no trae otra dentro
  return el;
}

/** Deja el bloque como era, con el formato de cada tramo y con lo que se haya insertado o borrado desde
 *  entonces, que sigue marcado. Si el texto ya es otro sin marcas que lo digan, vuelve solo el formato
 *  del bloque. */
function reponerFormato(el: HTMLElement, antes: string): void {
  const viejo = bloqueDeAntes(antes);
  if (!viejo) return;
  if (!viejo.firstChild || !conFormatoDe(viejo, el))
    viejo.replaceChildren(...Array.from(el.childNodes));
  el.replaceWith(viejo);
}

const DE_FORMATO =
  /^(?:span|font|b|strong|i|em|u|s|strike|sub|sup|a|mark|code|small|big|ins|del|abbr|cite|q|kbd|samp|var|tt|label|time|data)$/;

/** Lo que no es nada sin sus elementos. */
const CONTENEDOR = /^(?:ul|ol|table|thead|tbody|tfoot)$/;

const vacio = (el: Element): boolean =>
  CONTENEDOR.test(el.localName)
    ? !el.firstElementChild && !el.textContent?.trim()
    : !el.firstChild && DE_FORMATO.test(el.localName);

/** Quita los elementos de formato que se quedan vacíos al irse lo que envolvían, y la lista o la
 *  tabla que se queda sin su último elemento. */
export function podar(el: Element | null): void {
  while (el && vacio(el)) {
    const padre: Element | null = el.parentElement;
    el.remove();
    el = padre;
  }
}

/**
 * Acepta o rechaza un cambio. Aceptar deja lo insertado y lo de ahora, y quita lo borrado; rechazar,
 * lo contrario. Lo que ha cambiado de sitio se resuelve entero.
 */
export function resolveTrackedChange(cambio: TrackedChange, accept: boolean): void {
  (cambio.juntas ?? [cambio]).forEach((c) => {
    if (tipoDeMarca(c.el)) resolver(c, accept); // si no, ya se resolvió con otra
  });
}

function resolver({ el, type }: TrackedChange, accept: boolean): void {
  if (type === 'format') {
    const antes = el.getAttribute('data-track-antes') ?? '';
    sinMarca(el);
    if (!accept) reponerFormato(el, antes);
  } else if (accept !== (type === 'insert')) {
    const padre = el.parentElement;
    el.remove();
    podar(padre);
  } else if (el.hasAttribute('data-track-nodo')) {
    sinMarca(el);
  } else {
    el.replaceWith(...Array.from(el.childNodes));
  }
}
