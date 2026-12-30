/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las páginas del folio: mide el documento de corrido, lo reparte (paginar.ts) y baja lo que empieza
 * página. El documento NO se toca: su HTML es el modelo, y un nodo de adorno acabaría guardado,
 * rompería el deshacer del navegador y movería el cursor. Todo sale de una hoja de estilos generada,
 * con cada bloque por su sitio (`:nth-child`); las hojas de papel las pinta Paginas.tsx detrás.
 *
 * Un párrafo que se parte lleva delante un flotante sin contenido que solo ocupa la franja entre las
 * dos páginas (`shape-outside`): los renglones que la tocan pasan por debajo, y el navegador sigue
 * componiendo el párrafo como uno. Lo que cambia de página entero baja con su margen; una fila, con
 * el relleno de sus celdas.
 */
import {
  paginar,
  type Corte,
  type HojaDePapel,
  type Margenes,
  type Pagina,
  type Paginado,
  type Renglon,
  type Tramo,
} from './paginar';
import { repartoDe } from './reparto';
import { leerNumeroDePagina, numeroEscrito, valorDeNumero } from '../numeroPagina';
import { margenesPagina, medidasPagina } from '../pagedecor';
import type { PageSetup } from '../types';
import { MARCO } from './cuadros';
import { pageFieldText } from './exec';
import {
  claseDe,
  MARCA,
  REGION,
  regionEn,
  seccionesDe,
  type Clase,
  type Cual,
  type Seccion,
  indiceDeSeccion,
} from './secciones';

/** El hueco entre dos hojas, sobre el lienzo. */
export const HUECO_ENTRE_HOJAS = 24;
/** Lo que separa un encabezado o un pie del texto, y lo menos que lo separa del borde. */
const AIRE_DE_BANDA = 3;
const BORDE_DE_BANDA = 16;

/** La llamada de una nota al pie (las del final van en el texto, donde estén). */
const LLAMADA = 'sup[data-footnote-ref]:not([data-note-class="endnote"])';
/** Lo que vive en el folio y no es texto suyo. */
const APARTE =
  '[data-sytue-page],[data-sytue-watermark],[data-sytue-page-border],[data-sytue-styles],' +
  '[data-doc-header],[data-doc-footer]';

/** Una hoja con su ancho y sus márgenes a los lados. */
export interface Hoja extends HojaDePapel {
  ancho: number;
  izquierda: number;
  derecha: number;
}

/** Un tramo con lo que hay que bajar para que empiece página. */
interface Medido extends Tramo {
  el: HTMLElement;
  /** Qué baja: su margen, el relleno de la celda (texto suelto) o el de las celdas de la fila. */
  como: 'margen' | 'relleno' | 'fila';
  /** Lo que baja con su margen: si encabeza una lista, una cita…, eso, con su marco y su viñeta. */
  caja: HTMLElement;
  /** El aire que tiene encima. */
  aire: number;
  /** Es un cuadro al lado del texto, que no ocupa: lo que baja, lo baja también lo que lo rodea. */
  flota?: boolean;
  /** Dónde empieza `el`. */
  borde: number;
  relleno: number[];
  /** Los títulos de su tabla, que se repiten si empieza página. */
  titulo?: HTMLTableRowElement[];
  celdas?: Medido[][];
}

/** Algo que se repite en una página: un encabezado, un pie o los títulos de una tabla. */
export interface Copia {
  pagina: number;
  x: number;
  y: number;
  ancho: number;
  html: string;
  /** El encabezado o pie del que es copia, por su orden en el folio. */
  region?: number;
}

/** Lo que pinta Paginas.tsx alrededor del texto. */
export interface Vista {
  paginas: Pagina[];
  hojas: Hoja[];
  copias: Copia[];
  /** Los bordes con los que se cierra y se abre una tabla que sigue en otra página. */
  rayas: { x: number; y: number; ancho: number; borde: string }[];
  /** Las páginas a las que llega algo con marco o fondo desde la anterior, y desde qué altura se
   *  tapa: donde acabó lo que se quedó en ella. */
  cruza: { pagina: number; desde: number }[];
  /** Los estilos de la marca de agua y del borde de página, o ''. */
  marca: string;
  borde: string;
}

/** Todo va en sesentaicuatroavos de px, que es en lo que mide el navegador: lo que se redondeara
 *  en cada corte se iría sumando de página en página. */
const exacto = (n: number): number => Math.round(n * 64) / 64;
const px = (n: number): string => `${exacto(n)}px`;
const num = (v: string): number => Number.parseFloat(v) || 0;

/** Lo que nunca lleva texto que se parta. */
const DE_UNA_PIEZA = new Set(
  'IMG,FIGURE,HR,IFRAME,svg,VIDEO,AUDIO,CANVAS,OBJECT,EMBED,math,INPUT,BUTTON,SELECT'.split(','),
);
const BLOQUES = new Set(
  (
    'P,DIV,H1,H2,H3,H4,H5,H6,UL,OL,LI,TABLE,BLOCKQUOTE,PRE,SECTION,NAV,ARTICLE,ASIDE,HEADER,' +
    'FOOTER,DL,DT,DD,ADDRESS,DETAILS'
  ).split(','),
);

/** El camino de un elemento desde el folio, en CSS. Gana a los estilos de contenido. */
export function selector(folio: HTMLElement, el: Element): string {
  let s = '';
  for (let e: Element | null = el; e && e !== folio; e = e.parentElement) {
    let n = 1;
    for (let p = e.previousElementSibling; p; p = p.previousElementSibling) n++;
    s = `>:nth-child(${n})${s}`;
  }
  return `${FOLIO}${s}`;
}
const FOLIO = '.sytue-editor .sytue-page[contenteditable]';

/** La hoja de una página: su alto, su ancho y sus márgenes. */
export function hojaDe(p: PageSetup): Hoja {
  const { w, h } = medidasPagina(p);
  const [arriba, derecha, abajo, izquierda] = margenesPagina(p).map(exacto) as [
    number,
    number,
    number,
    number,
  ];
  return { alto: exacto(h), ancho: exacto(w), arriba, derecha, abajo, izquierda };
}

/** Un encabezado o un pie del folio. */
interface Region {
  el: HTMLElement;
  pie: boolean;
  alto: number;
  /** La página en la que se escribe, si sale en ella; si no, en la primera en la que salga. */
  pagina: number;
  /** En las que sale, con la suya la primera. */
  paginas: number[];
}

class Medidor {
  readonly secciones: Seccion[];
  readonly hojas: Hoja[];
  readonly notas: HTMLElement[];
  readonly regiones: Region[];
  readonly escala: number;
  private readonly cuales = new Map<string, number>();
  private y0 = 0;

  constructor(
    readonly folio: HTMLElement,
    pagina: PageSetup,
  ) {
    this.escala = folio.getBoundingClientRect().width / folio.offsetWidth || 1;
    this.secciones = seccionesDe(folio, pagina);
    this.hojas = this.secciones.map(({ pagina: p, desde }) => ({
      ...hojaDe(p),
      ...(desde !== undefined && { desde }),
    }));
    const campo = folio.querySelector(CAMPO)?.getAttribute('data-page-field');
    this.hojas[0]!.desde = leerNumeroDePagina(campo).desde;
    const llamadas = new Set(
      Array.from(folio.querySelectorAll(LLAMADA), (s) => s.getAttribute('data-footnote-ref')),
    );
    this.notas = Array.from(
      folio.querySelectorAll<HTMLElement>('section[data-footnotes] li[id^="fn-"]'),
    ).filter((li) => llamadas.has(li.id.slice(3)));
    this.notas.forEach((li, i) => this.cuales.set(li.id.slice(3), i));
    this.regiones = Array.from(folio.querySelectorAll<HTMLElement>(REGION), (el) => ({
      el,
      pie: claseDe(el) === 'footer',
      alto: 0,
      pagina: 0,
      paginas: [],
    }));
  }

  /** Con las reglas de base puestas: las bandas que no caben en su margen lo ensanchan.
   *  ponytail: el alto es el que tiene en su sección; heredado por otra más estrecha, no se vuelve
   *  a medir. */
  medirBandas(): void {
    this.y0 = this.folio.getBoundingClientRect().top;
    const altos = new Map<Element | undefined, number>();
    for (const r of this.regiones) altos.set(r.el, (r.alto = r.el.offsetHeight));
    this.secciones.forEach((s, i) => {
      const hoja = this.hojas[i]!;
      const { arriba, abajo } = hoja;
      const con = (primera: boolean, par: boolean): Margenes => {
        const lado = (clase: Clase, margen: number): number => {
          const alto = altos.get(regionEn(s, clase, primera, par));
          return alto === undefined
            ? margen
            : Math.max(margen, alto + AIRE_DE_BANDA + BORDE_DE_BANDA);
        };
        return { arriba: lado('header', arriba), abajo: lado('footer', abajo) };
      };
      const hay = (cual: Cual): boolean => !!(s.regiones.header[cual] ?? s.regiones.footer[cual]);
      Object.assign(hoja, con(false, false));
      if (s.distinta.header || s.distinta.footer) hoja.primera = con(true, false);
      if (hay('even')) hoja.par = con(false, true);
    });
  }

  /** Con las páginas hechas, en cuáles sale cada encabezado y cada pie. */
  colocarBandas(paginas: readonly Pagina[], enPagina: readonly number[]): void {
    const suyas = new Map(this.regiones.map((r) => [r.el, r.paginas]));
    paginas.forEach((p, i) => {
      if (p.blanca) return;
      for (const clase of ['header', 'footer'] as const) {
        const s = this.secciones[p.hoja]!;
        const el = regionEn(s, clase, p.primera, p.numero % 2 === 0);
        if (el) suyas.get(el)?.push(i);
      }
    });
    this.regiones.forEach((r, i) => {
      const quiere = enPagina[i] ?? 0;
      r.pagina = r.paginas.includes(quiere) ? quiere : (r.paginas[0] ?? 0);
    });
  }

  /** Arriba y abajo de una caja, en px del folio. */
  caja(r: DOMRect): Renglon {
    const y = (v: number): number => exacto((v - this.y0) / this.escala);
    return { y: y(r.top), y2: y(r.bottom) };
  }

  /** Donde se cita la nota i. */
  llamadaDe(i: number): Element | null {
    const id = CSS.escape(this.notas[i]!.id.slice(3));
    return this.folio.querySelector(`${LLAMADA.split(':')[0]}[data-footnote-ref="${id}"]`);
  }

  private nota(llamada: Element): number[] {
    const n = this.cuales.get(llamada.getAttribute('data-footnote-ref') ?? '');
    return n === undefined ? [] : [n];
  }

  /** Las notas que se citan en `el`, o solo las de antes de `hasta`. */
  private notasEn(el: Element, hasta?: Element): number[] {
    if (this.notas.length === 0) return [];
    return Array.from(el.querySelectorAll(LLAMADA))
      .filter((s) => !hasta || hasta.compareDocumentPosition(s) & Node.DOCUMENT_POSITION_PRECEDING)
      .flatMap((s) => this.nota(s));
  }

  /** Los tramos de lo que hay dentro de `padre`, desde la altura `y`. */
  hijos(padre: Element, y: number, encabeza?: HTMLElement): Medido[] {
    const out: Medido[] = [];
    let fondo = y;
    let salto: Pick<Tramo, 'salto' | 'hoja'> = {};
    let flotan = 0; // hasta dónde llega lo que flota: una imagen de un párrafo anterior, un cuadro
    for (const el of padre.children) {
      if (!(el instanceof HTMLElement) || el.matches(APARTE)) continue;
      if (!BLOQUES.has(el.tagName) && !DE_UNA_PIEZA.has(el.tagName)) continue;
      const cs = getComputedStyle(el);
      if (cs.display === 'none' || cs.position === 'absolute' || cs.position === 'fixed') continue;
      const r = this.caja(el.getBoundingClientRect());
      if (el.matches(`[data-page-break],${MARCA}`)) {
        // El salto acaba su página: no baja nunca, ni ocupa sitio.
        const quieto = { y: fondo, y2: fondo, aire: 0, borde: fondo, relleno: [] };
        const hoja = this.secciones.findIndex((s) => s.marca === el);
        // Dos seguidos dejan una página en blanco entre medias; un salto y luego una sección, no.
        const vacia = hoja < 0 || salto.hoja !== undefined;
        out.push({ ...quieto, ...(vacia && salto), el, caja: el, como: 'margen' });
        salto = hoja > 0 ? { salto: this.secciones[hoja]!.salto, hoja } : { salto: 'pagina' };
        fondo = r.y2;
        continue;
      }
      const caja = out.length === 0 && encabeza ? encabeza : el;
      const flota = cs.float !== 'none';
      const aire = flota ? num(cs.marginTop) : r.y - fondo;
      const suyos = this.bloque(el, cs, r, aire, caja, r.y < flotan);
      const primero = suyos[0];
      if (!primero) continue;
      if (flota) {
        // Cambia de página con el párrafo que lo rodea, y los dos empiezan a la misma altura.
        primero.unido = true;
        primero.y -= aire;
      }
      if (salto.salto) Object.assign(primero, salto);
      else if (cs.breakBefore === 'page') primero.salto = 'pagina';
      salto = cs.breakAfter === 'page' ? { salto: 'pagina' } : {};
      out.push(...suyos);
      if (flota) {
        // Lo que sigue a un cuadro empieza donde él, no debajo.
        primero.flota = true;
        flotan = Math.max(flotan, r.y2);
        continue;
      }
      fondo = Math.max(fondo, r.y2);
      flotan = Math.max(flotan, ...suyos.map((t) => t.y2).filter((y2) => y2 > r.y2));
    }
    return out;
  }

  /** Lo que cabe en la página más corta. */
  private altoMenor(): number {
    return Math.min(...this.hojas.map((h) => h.alto - h.arriba - h.abajo));
  }

  private bloque(
    el: HTMLElement,
    cs: CSSStyleDeclaration,
    r: Renglon,
    aire: number,
    caja: HTMLElement,
    junto: boolean,
  ): Medido[] {
    if (el instanceof HTMLTableElement) return this.tabla(el, r, aire, caja);
    const base = { el, caja, aire, borde: r.y, relleno: [], como: 'margen' as const };
    const partible =
      !DE_UNA_PIEZA.has(el.tagName) &&
      !el.classList.contains('sytue-cols') &&
      (cs.display === 'block' || cs.display === 'list-item') &&
      cs.float === 'none' &&
      !(el.matches(MARCO) && r.y2 - r.y < this.altoMenor()); // un cuadro de texto va entero
    if (!partible) return [{ ...base, ...r, notas: this.notasEn(el) }];
    const dentro = r.y + num(cs.borderTopWidth) + num(cs.paddingTop);
    const pie = num(cs.borderBottomWidth) + num(cs.paddingBottom);
    const bloque = primerBloque(el);
    const out: Medido[] = [];
    if (!bloque || hayTextoAntes(el, bloque)) {
      const y2 = bloque ? this.caja(bloque.getBoundingClientRect()).y : r.y2 - pie;
      const flotan = flotantesDe(el).map((x) => this.caja(x.getBoundingClientRect()).y2);
      const { siguiente: unido, juntas, sueltas } = repartoDe(el, cs);
      const entero =
        juntas || junto || flotan.length > 0 || el.parentElement?.hasAttribute('data-checklist'); // su casilla es el ::before
      out.push({
        ...base,
        y: dentro,
        y2: Math.max(y2, ...flotan),
        unido,
        sueltas,
        notas: this.notasEn(el, bloque),
        ...(!entero && { renglones: () => this.renglones(el, dentro, y2, bloque) }),
      });
    }
    if (bloque) {
      const suyos = this.hijos(el, dentro, out.length === 0 ? caja : undefined);
      const primero = suyos[0];
      if (primero && out.length === 0) primero.aire = aire;
      out.push(...suyos);
    }
    const ultimo = out.at(-1);
    if (ultimo && bloque) ultimo.y2 += pie;
    return out;
  }

  private tabla(el: HTMLTableElement, r: Renglon, aire: number, caja: HTMLElement): Medido[] {
    const filas = Array.from(el.rows);
    const titulo: HTMLTableRowElement[] = [];
    for (const f of filas) {
      const esTitulo = f.parentElement?.tagName === 'THEAD' || !f.querySelector(':scope>td');
      if (!esTitulo || titulo.length === filas.length - 1) break;
      titulo.push(f);
    }
    const cajas = filas.map((f) => this.caja(f.getBoundingClientRect()));
    const cabecera = titulo.length > 0 ? cajas[titulo.length - 1]!.y2 - r.y : 0;
    // Unos títulos que se comen la página no se repiten.
    const seRepite = cabecera > 0 && cabecera < Math.min(...this.hojas.map((h) => h.alto)) / 3;
    return filas.map((f, i) => {
      const suya = cajas[i]!;
      const relleno = Array.from(f.cells, (c) => num(getComputedStyle(c).paddingTop));
      return {
        y: i === 0 ? r.y : suya.y,
        y2: suya.y2,
        el: f,
        como: i === 0 ? ('margen' as const) : ('fila' as const),
        caja: i === 0 ? caja : f,
        aire: i === 0 ? aire : 0,
        borde: suya.y,
        relleno,
        notas: this.notasEn(f),
        unido: i < titulo.length,
        ...(seRepite && i >= titulo.length && { cabecera, titulo }),
        celdas: Array.from(f.cells, (c, j) => {
          const y = this.caja(c.getBoundingClientRect()).y + relleno[j]!;
          return primerBloque(c) ? this.hijos(c, y) : this.celdaDeTexto(c, y, relleno[j]!);
        }),
      };
    });
  }

  /** Una celda sin párrafos: su texto suelto. */
  private celdaDeTexto(c: HTMLElement, y: number, relleno: number): Medido[] {
    const r = document.createRange();
    r.selectNodeContents(c);
    const y2 = Math.max(y, this.caja(r.getBoundingClientRect()).y2);
    const renglones = (): Renglon[] => this.renglones(c, y, y2);
    const base = { el: c, caja: c, aire: 0, borde: y, relleno: [relleno], notas: this.notasEn(c) };
    return [{ ...base, y, y2, como: 'relleno', renglones }];
  }

  /** Los renglones del texto de `el` (hasta su primer bloque), sin hueco entre uno y otro. */
  private renglones(el: HTMLElement, y: number, y2: number, hasta?: Element): Renglon[] {
    const out: (Renglon & { notas: number[] })[] = [];
    const anadir = (r: DOMRect, aire = 0, notas: number[] = []): void => {
      const c = this.caja(r);
      if (c.y2 - c.y <= 0) return;
      c.y -= aire;
      c.y2 += aire;
      const u = out.at(-1);
      if (u && (c.y + c.y2) / 2 < u.y2 - 1) {
        u.y = Math.min(u.y, c.y);
        u.y2 = Math.max(u.y2, c.y2);
        u.notas.push(...notas);
      } else out.push({ y: c.y, y2: c.y2, notas });
    };
    const rango = document.createRange();
    const andar = (padre: Element): void => {
      // El renglón es más alto que la letra: lo que le falta va mitad arriba, mitad abajo.
      const alto = Number.parseFloat(getComputedStyle(padre).lineHeight);
      for (const n of padre.childNodes) {
        if (n === hasta) return;
        if (n instanceof Text) {
          rango.selectNodeContents(n);
          for (const r of rango.getClientRects())
            anadir(r, alto > 0 ? (alto - r.height / this.escala) / 2 : 0);
        } else if (n instanceof Element) {
          const cs = getComputedStyle(n);
          if (cs.position === 'absolute' || cs.float !== 'none' || cs.display === 'none') continue;
          if (n.matches(LLAMADA)) anadir(n.getBoundingClientRect(), 0, this.nota(n));
          else if (n.tagName !== 'BR' && n.tagName !== 'IMG' && cs.display === 'inline') andar(n);
          else anadir(n.getBoundingClientRect());
        }
      }
    };
    andar(el);
    if (out.length === 0) return out;
    out[0]!.y = y;
    out.at(-1)!.y2 = y2;
    for (let i = 1; i < out.length; i++) {
      const raya = exacto((out[i - 1]!.y2 + out[i]!.y) / 2);
      out[i - 1]!.y2 = raya;
      out[i]!.y = raya;
    }
    return out;
  }
}

const primerBloque = (el: Element): Element | undefined =>
  Array.from(el.children).find((h) => BLOQUES.has(h.tagName) || h.tagName === 'FIGURE');

function hayTextoAntes(el: Element, bloque: Element): boolean {
  for (const n of el.childNodes) {
    if (n === bloque) return false;
    if ((n.textContent ?? '').trim() !== '' || (n instanceof Element && n.matches('img,br')))
      return true;
  }
  return false;
}

const flotantesDe = (el: Element): Element[] =>
  Array.from(el.querySelectorAll('img,figure,[style*="float"]')).filter(
    (x) => getComputedStyle(x).float !== 'none',
  );

/** Lo que cambia aunque no haya cortes: se mide ya con ello puesto. */
function reglasDeBase(m: Medidor): string[] {
  const css = [
    // El papel lo pintan las hojas de detrás, y las de delante no tapan lo que se escribe en el margen.
    `${FOLIO}{background:none!important;box-shadow:none!important;isolation:auto!important}`,
    `${FOLIO}>:is([data-sytue-watermark],[data-sytue-page-border]){display:none!important}`,
    // La marca del salto se ve, y no ocupa.
    `${FOLIO} :is([data-page-break],${MARCA}){margin:0 0 -1px!important;border-top-width:1px!important}`,
  ];
  for (const { el } of m.regiones) {
    const caja = cajaDeHoja(m.hojas, seccionDe(m, el));
    css.push(
      `${selector(m.folio, el)}{left:${px(caja.x)}!important;right:auto!important;` +
        `width:${px(caja.ancho)}!important;box-sizing:border-box}`,
    );
  }
  if (m.notas.length > 0) {
    const lista = m.notas[0]!.parentElement!;
    const seccion = lista.closest('section')!;
    const cs = getComputedStyle(lista);
    const sangria = num(cs.paddingLeft) + num(cs.marginLeft);
    m.notas.forEach((li, i) => {
      const caja = cajaDeHoja(m.hojas, seccionDe(m, m.llamadaDe(i)));
      css.push(
        `${selector(m.folio, li)}{position:absolute;margin:0!important;` +
          `left:${px(caja.x + sangria)};width:${px(caja.ancho - sangria)}}`,
      );
    });
    // Sin ninguna que se quede ahí, la sección no ocupa.
    if (lista.children.length === m.notas.length)
      css.push(
        `${selector(m.folio, seccion)}{margin:0!important;padding:0!important;height:0}`,
        `${selector(m.folio, seccion)}>hr{display:none}`,
      );
  }
  return css;
}

/** Dónde empieza el texto de una sección, en el folio, y lo que mide de ancho. */
function cajaDeHoja(hojas: readonly Hoja[], i: number): { x: number; ancho: number } {
  const h = hojas[i]!;
  return { x: xDeHoja(hojas, i) + h.izquierda, ancho: h.ancho - h.izquierda - h.derecha };
}

/** La sección en la que está algo del folio. */
function seccionDe(m: Medidor, el: Element | null): number {
  return m.secciones.length === 1 ? 0 : indiceDeSeccion(m.folio, el);
}

/** El folio mide lo que la primera sección: lo de las que miden otra cosa se ensancha o se estrecha
 *  con sus márgenes. */
function reglasDeAncho(m: Medidor): string[] {
  const css: string[] = [];
  const base = cajaDeHoja(m.hojas, 0);
  const hijos = Array.from(m.folio.children);
  m.secciones.forEach((s, i) => {
    const caja = cajaDeHoja(m.hojas, i);
    if (!s.marca || (caja.x === base.x && caja.ancho === base.ancho)) return;
    const izquierda = caja.x - base.x;
    const derecha = base.x + base.ancho - caja.x - caja.ancho;
    // La marca de la siguiente cierra esta: es la raya del final de su página.
    const de = hijos.indexOf(s.marca);
    const fin = m.secciones[i + 1]?.marca;
    const a = fin ? hijos.indexOf(fin) + 1 : hijos.length;
    css.push(
      `${FOLIO}>:nth-child(n+${de + 2}):nth-child(-n+${a})` +
        `{margin-left:${px(izquierda)}!important;margin-right:${px(derecha)}!important}`,
    );
    for (const el of hijos.slice(de + 1, a)) {
      if (!(el instanceof HTMLElement)) continue;
      const n = hijos.indexOf(el) + 1;
      const suyo = `${FOLIO}>:nth-child(${n}):nth-child(${n})`;
      if (el.matches(APARTE)) {
        css.push(`${suyo}{margin:0!important}`);
        continue;
      }
      const cs = getComputedStyle(el);
      const tabla = el.tagName === 'TABLE';
      let [ml, mr] = [num(cs.marginLeft), num(cs.marginRight)];
      let ancho = '';
      if (tabla) {
        // Una tabla no se estira sola: la que no tiene su medida, en proporción.
        const w = el.offsetWidth;
        const mide = /px|pt|cm|mm|in/.test(el.style.width) ? w : (w * caja.ancho) / base.ancho;
        ancho = `width:${px(mide)}!important;`;
        if (el.style.marginLeft === 'auto') {
          ml = el.style.marginRight === 'auto' ? (caja.ancho - mide) / 2 : caja.ancho - mide;
          mr = 0;
        }
      } else if (el.matches(MARCO) && el.style.marginLeft === 'auto') {
        ml = (caja.ancho - el.offsetWidth) / 2;
        mr = 0;
      }
      if (ml === 0 && mr === 0 && !tabla) continue;
      css.push(
        `${suyo}{${ancho}margin-left:${px(izquierda + ml)}!important;margin-right:${px(derecha + mr)}!important}`,
      );
    }
  });
  return css;
}

/**
 * Mide el folio, lo reparte y deja puesta su hoja de estilos. `enPagina` dice, por su orden en el
 * folio, en qué página está el encabezado o el pie de verdad: en las demás va su copia.
 */
export function repartirFolio(
  folio: HTMLElement,
  pagina: PageSetup,
  estilo: HTMLStyleElement,
  enPagina: readonly number[] = [],
): Vista {
  const m = new Medidor(folio, pagina);
  const reglasBase = reglasDeBase(m);
  // El alto de antes se queda puesto mientras se mide: sin él, el lienzo saltaría arriba.
  const alto = folio.style.minHeight;
  folio.style.minHeight = `${folio.offsetHeight}px`;
  estilo.textContent = reglasBase.join('\n');
  const anchos = reglasDeAncho(m);
  const base = [...reglasBase, ...anchos].join('\n');
  if (anchos.length > 0) estilo.textContent = base;
  m.medirBandas();
  // De corrido, todo empieza donde el texto de la primera página.
  const h0 = m.hojas[0]!;
  const { arriba: tope } = h0.primera ?? h0;
  const arriba = `${FOLIO}{padding-top:${px(tope)}!important}`;
  if (tope !== hojaDe(pagina).arriba) estilo.textContent = `${base}\n${arriba}`;
  const altos = m.notas.map((li) => {
    const r = m.caja(li.getBoundingClientRect());
    return r.y2 - r.y;
  });
  const tramos = m.hijos(folio, tope);
  const { cortes, paginas, filas } = paginar(tramos, m.hojas, altos, HUECO_ENTRE_HOJAS);

  m.colocarBandas(paginas, enPagina);
  const vista = vistaDe(m, tramos, cortes, paginas);
  const reglas = new Reglas(m, tramos, cortes, filas);
  const fijas = [
    base,
    arriba,
    ...reglasDeNotas(m, paginas, altos, vista.cruza, pagina.color ?? 'var(--editor-page-bg)'),
    ...reglasDeBandas(m, paginas),
    ...reglasDeAnclados(folio, paginas),
    `${FOLIO}{min-height:${px(paginas.at(-1)!.y + paginas.at(-1)!.alto)}!important}`,
  ];
  const poner = (): void => {
    estilo.textContent = [...fijas, ...reglas.poner()].join('\n');
  };
  poner();
  if (reglas.medir()) poner();
  folio.style.minHeight = alto;
  // El lienzo se puede haber movido al cambiar de alto.
  const y0 = folio.getBoundingClientRect().top;
  for (const el of folio.querySelectorAll(CAMPO)) {
    const y = (el.getBoundingClientRect().top - y0) / m.escala;
    ponerNumero(el, paginas[paginaEn(paginas, y)]!.numero, paginas.length);
  }
  return vista;
}

/** El número de página, donde lo haya. */
export const CAMPO = '[data-page-field]';
/** Escribe en un campo el número `numero`, el que le toca a la página ya contado su comienzo. */
export function ponerNumero(el: Element, numero: number, total: number): void {
  // Con formato o comienzo propios, solo el número: «iii de 12» no lo escribe nadie.
  const n = leerNumeroDePagina(el.getAttribute('data-page-field'));
  const suyo =
    valorDeNumero(n) || numero > total
      ? numeroEscrito(numero, { ...n, desde: 1 })
      : pageFieldText(numero, total);
  if (el.textContent !== suyo) el.textContent = suyo;
}

function tramoDe(tramos: readonly Medido[], ruta: readonly number[]): Medido {
  let t = tramos[ruta[0]!]!;
  for (let i = 1; i < ruta.length; i += 2) t = t.celdas![ruta[i]!]![ruta[i + 1]!]!;
  return t;
}

/** Los cortes, en CSS. Se ponen, se mide lo que cada uno se ha ido de la cuenta y se vuelven a poner. */
class Reglas {
  /** Lo que se mide antes de nada: el alto de lo que cada corte parte o baja, y dónde lo parte. */
  private readonly antes: { alto: number; y: number }[];
  private readonly altoDeFila: number[];
  /** Lo que ha bajado de verdad cada corte, y lo que se esperaba que creciera cada fila partida. */
  private readonly puesto: number[] = [];
  private readonly esperado: number[] = [];
  /** Lo que crecen de más al ponerlos: un renglón con letras de varios cuerpos no mide lo que dice. */
  private deMas: number[] = [];
  private deMasEnFila: number[] = [];

  constructor(
    private readonly m: Medidor,
    private readonly tramos: readonly Medido[],
    private readonly cortes: readonly Corte[],
    private readonly filas: Paginado['filas'],
  ) {
    this.altoDeFila = filas.map((f) => this.alto(tramoDe(tramos, f.ruta).el));
    this.antes = cortes.map((c) => {
      const t = tramoDe(tramos, c.ruta);
      const y = c.renglon > 0 ? t.renglones!()[c.renglon]!.y - t.y : 0;
      return { alto: this.alto(t.el), y };
    });
  }

  private alto(el: Element): number {
    return exacto(el.getBoundingClientRect().height / this.m.escala);
  }

  poner(): string[] {
    const { folio } = this.m;
    const css: string[] = [];
    /** Las franjas de cada párrafo partido: de dónde a dónde, desde su borde. */
    const franjas = new Map<Medido, [number, number][]>();
    /** Lo que cada hilo de texto (el del documento o el de una celda) lleva bajado de más. */
    const sobra = new Map([['', 0]]);
    /** Lo que baja el margen de cada uno: el que sigue a un cuadro puede bajar con él y otra vez. */
    const margenes = new Map<Medido, number>();
    this.cortes.forEach((c, i) => {
      const t = tramoDe(this.tramos, c.ruta);
      const hilo = this.hilo(c, sobra);
      let baja = c.baja - sobra.get(hilo)!;
      if (c.renglon > 0) {
        const suyas = franjas.get(t) ?? [];
        const y = this.antes[i]!.y + suyas.reduce((s, [a, b]) => s + b - a, 0);
        // El navegador sube la franja al px entero: se sube aquí, y se cuenta con ello.
        const hasta = Math.ceil(y + baja);
        baja = hasta - y;
        franjas.set(t, [...suyas, [y, hasta]]);
      } else if (t.como === 'margen') {
        for (const x of this.conSuTexto(t, c.ruta)) {
          const suya = (margenes.get(x) ?? 0) + baja;
          margenes.set(x, suya);
          const margen = Math.max(0, x.aire + suya);
          css.push(`${selector(folio, x.caja)}{margin-top:${px(margen)}!important}`);
        }
      } else if (t.como === 'relleno') {
        css.push(`${selector(folio, t.el)}{padding-top:${px(t.relleno[0]! + baja)}!important}`);
      } else {
        baja = Math.round(baja);
        const fila = selector(folio, t.el);
        // Con su alto: si no, una fila más alta que su texto (una etiqueta) se comería la bajada.
        css.push(`${fila}{height:${px(this.antes[i]!.alto + baja)}!important}`);
        t.relleno.forEach((p, j) => {
          css.push(`${fila}>:nth-child(${j + 1}){padding-top:${px(p + baja)}!important}`);
        });
      }
      this.puesto[i] = baja;
      sobra.set(hilo, sobra.get(hilo)! + baja - c.baja + (this.deMas[i] ?? 0));
    });
    for (const [t, fs] of franjas) {
      // Un px por debajo del renglón que se queda: si lo rozara, bajaría también.
      const p = fs.map(([a, b]) => `0 ${px(a + 1)},100% ${px(a + 1)},100% ${px(b)},0 ${px(b)}`);
      css.push(
        `${selector(folio, t.el)}::before{content:''!important;position:static!important;` +
          `float:left;width:100%;height:${px(fs.at(-1)![1])};` +
          `shape-outside:polygon(${p.join(',')});pointer-events:none}`,
      );
    }
    return css;
  }

  /** Los que bajan a la vez: un cuadro no empuja a lo que lo rodea, así que baja también eso. */
  private conSuTexto(t: Medido, ruta: readonly number[]): Medido[] {
    if (!t.flota) return [t];
    const lista =
      ruta.length === 1
        ? this.tramos
        : tramoDe(this.tramos, ruta.slice(0, -2)).celdas![ruta.at(-2)!]!;
    const i = ruta.at(-1)!;
    const fin = lista.findIndex((x, k) => k > i && (!x.flota || x.salto !== undefined));
    if (fin < 0) return lista.slice(i);
    return lista.slice(i, lista[fin]!.salto ? fin : fin + 1);
  }

  /** El hilo de un corte. Al entrar en una fila partida, sus celdas empiezan con lo que sobraba, y
   *  lo que la sigue, con lo que ella crezca de más. */
  private hilo(c: Corte, sobra: Map<string, number>): string {
    const hilo = c.ruta.slice(0, -1).join();
    if (sobra.has(hilo)) return hilo;
    const fila = c.ruta.slice(0, -2).join();
    const j = this.filas.findIndex((f) => f.ruta.join() === fila);
    const padre = this.filas[j]!.ruta.slice(0, -1).join();
    const clave = `fila ${fila}`;
    if (!sobra.has(clave)) {
      const trae = sobra.get(padre) ?? 0;
      sobra.set(clave, trae);
      sobra.set(padre, this.deMasEnFila[j] ?? 0);
      this.esperado[j] = this.filas[j]!.crece - trae;
    }
    sobra.set(hilo, sobra.get(clave)!);
    return hilo;
  }

  /** Con las reglas puestas, mira lo que cada párrafo partido y cada fila han crecido de más. */
  medir(): boolean {
    const total = new Map<Medido, number>();
    this.deMas = this.cortes.map((c, i) => {
      const t = tramoDe(this.tramos, c.ruta);
      if (t.como === 'relleno' || (c.renglon === 0 && t.como === 'margen')) return 0;
      const puesto = (total.get(t) ?? 0) + this.puesto[i]!;
      total.set(t, puesto);
      // Lo que se va, se va una vez: se apunta en el último corte del párrafo.
      const sigue = this.cortes[i + 1];
      if (sigue && tramoDe(this.tramos, sigue.ruta) === t) return 0;
      return this.alto(t.el) - this.antes[i]!.alto - puesto;
    });
    this.deMasEnFila = this.filas.map(
      (f, j) =>
        this.alto(tramoDe(this.tramos, f.ruta).el) - this.altoDeFila[j]! - this.esperado[j]!,
    );
    return [...this.deMas, ...this.deMasEnFila].some((d) => d !== 0);
  }
}

/** Dónde empieza la hoja de una sección, contando con que todas van centradas. */
export const xDeHoja = (hojas: readonly Hoja[], i: number): number =>
  (hojas[0]!.ancho - hojas[i]!.ancho) / 2;

/** Dónde va una banda en una página. */
const sitioDeBanda = (r: Region, p: Pagina): number =>
  r.pie ? p.y + p.alto - p.abajo + AIRE_DE_BANDA : p.y + p.arriba - AIRE_DE_BANDA - r.alto;

function vistaDe(
  m: Medidor,
  tramos: readonly Medido[],
  cortes: readonly Corte[],
  paginas: Pagina[],
): Vista {
  const { folio, hojas } = m;
  const estiloDe = (sel: string): string => folio.querySelector(sel)?.getAttribute('style') ?? '';
  const vista: Vista = {
    paginas,
    hojas,
    copias: [],
    rayas: [],
    cruza: [],
    marca: estiloDe(':scope>[data-sytue-watermark]'),
    borde: estiloDe(':scope>[data-sytue-page-border]'),
  };
  m.regiones.forEach((r, region) => {
    for (const pagina of r.paginas) {
      if (pagina === r.pagina) continue;
      const p = paginas[pagina]!;
      vista.copias.push({
        pagina,
        ...cajaDeHoja(hojas, p.hoja),
        y: sitioDeBanda(r, p),
        html: copiaDe(r.el, p.numero, paginas.length),
        region,
      });
    }
  });
  const partidas: (Vista['rayas'][number] & { pagina: number })[] = [];
  for (const c of cortes) {
    const t = tramoDe(tramos, c.ruta);
    const p = paginas[c.pagina]!;
    const arriba = p.y + p.arriba;
    const desde = arriba + (t.cabecera ?? 0) - c.baja;
    const dentro = c.ruta.length > 1;
    const cruza =
      dentro || t.como === 'fila' || conMarco(folio, c.renglon > 0 ? t.el : t.caja.parentElement!);
    if (!cruza) continue;
    const hueco = vista.cruza.find((x) => x.pagina === c.pagina);
    if (hueco) hueco.desde = Math.max(hueco.desde, desde);
    else vista.cruza.push({ pagina: c.pagina, desde });
    if (!dentro && t.como !== 'fila') continue;
    const fila = tramoDe(tramos, c.ruta.slice(0, 1)).el as HTMLTableRowElement;
    const tabla = fila.closest('table')!;
    const sitio = { x: tabla.offsetLeft, y: arriba, ancho: tabla.offsetWidth };
    const borde = fila.cells[0] ? getComputedStyle(fila.cells[0]).borderTop : '';
    if (!dentro && t.titulo)
      vista.copias.push({
        pagina: c.pagina,
        ...sitio,
        html: copiaDe(tituloDe(tabla, t.titulo), p.numero, paginas.length),
      });
    else if (!hueco || !dentro) vista.rayas.push({ ...sitio, borde });
    if (dentro && !hueco) partidas.push({ pagina: c.pagina, ...sitio, borde });
  }
  // Una fila que sigue en otra página se cierra al pie, debajo de la más larga de sus celdas.
  for (const { pagina, ...raya } of partidas)
    vista.rayas.push({ ...raya, y: vista.cruza.find((x) => x.pagina === pagina)!.desde });
  return vista;
}

/** Si `el` o algo que lo rodea tiene marco o fondo: al partirse, cruza el hueco. */
function conMarco(folio: HTMLElement, el: HTMLElement): boolean {
  for (let e: HTMLElement | null = el; e && e !== folio; e = e.parentElement) {
    const cs = getComputedStyle(e);
    if (num(cs.borderLeftWidth) > 0 || num(cs.borderRightWidth) > 0) return true;
    if (!/^(?:|transparent|rgba\(0, 0, 0, 0\))$/.test(cs.backgroundColor)) return true;
  }
  return false;
}

/** El HTML de una copia: sin identificadores, que ya son del original. */
function copiaDe(el: Element, numero: number, total: number): string {
  const c = el.cloneNode(true) as Element;
  for (const x of c.querySelectorAll(CAMPO)) ponerNumero(x, numero, total);
  for (const x of [c, ...c.querySelectorAll('[id]')]) x.removeAttribute('id');
  c.removeAttribute('data-first-page-different');
  return c.outerHTML;
}

/** Una tabla solo con esas filas, con las columnas como están en la de verdad. */
function tituloDe(
  tabla: HTMLTableElement,
  filas: readonly HTMLTableRowElement[],
): HTMLTableElement {
  const t = tabla.cloneNode(false) as HTMLTableElement;
  t.style.margin = '0';
  t.style.tableLayout = 'fixed';
  t.style.width = '100%';
  const cuerpo = t.createTHead();
  for (const f of filas) {
    const g = f.cloneNode(true) as HTMLTableRowElement;
    g.style.height = px(f.offsetHeight);
    const anchos = Array.from(f.cells, (c) => c.offsetWidth);
    const total = anchos.reduce((s, w) => s + w, 0);
    anchos.forEach((w, i) => (g.cells[i]!.style.width = `${(100 * w) / total}%`));
    cuerpo.append(g);
  }
  return t;
}

/** Las notas al pie, al fondo de la página de su llamada. */
function reglasDeNotas(
  m: Medidor,
  paginas: readonly Pagina[],
  altos: readonly number[],
  cruza: Vista['cruza'],
  papel: string,
): string[] {
  return paginas.flatMap((p, i) => {
    let y = p.yNotas;
    // El marco de una tabla que sigue en la página siguiente pasa por detrás de sus notas.
    const tapa = cruza.some((c) => c.pagina === i + 1)
      ? `;background:${papel};box-shadow:-48px 0 0 ${papel},4px 0 0 ${papel}`
      : '';
    return p.notas.map((n) => {
      const regla = `${selector(m.folio, m.notas[n]!)}{top:${px(y)}${tapa}}`;
      y += altos[n]!;
      return regla;
    });
  });
}

/** Los encabezados y los pies de verdad, cada uno en su página. */
function reglasDeBandas(m: Medidor, paginas: readonly Pagina[]): string[] {
  return m.regiones.map((r) => {
    const donde = selector(m.folio, r.el);
    if (r.paginas.length === 0) return `${donde}{display:none!important}`;
    const y = sitioDeBanda(r, paginas[r.pagina]!);
    return `${donde}{top:${px(y)}!important;bottom:auto!important;z-index:1}`;
  });
}

/** Lo anclado a la página guarda su altura de corrido, sin los huecos entre hojas: se le suman. */
function reglasDeAnclados(folio: HTMLElement, paginas: readonly Pagina[]): string[] {
  const css: string[] = [];
  for (const el of folio.querySelectorAll<HTMLElement>('[style*="absolute"]')) {
    if (el.closest(APARTE)) continue;
    const y = num(el.style.top);
    let i = 0;
    while (i + 1 < paginas.length && paginas[i + 1]!.y - (i + 1) * HUECO_ENTRE_HOJAS <= y) i++;
    if (i > 0) css.push(`${selector(folio, el)}{translate:0 ${px(i * HUECO_ENTRE_HOJAS)}}`);
  }
  return css;
}

/** La página que hay a una altura del folio. */
export function paginaEn(paginas: readonly Pagina[], y: number): number {
  let i = paginas.length - 1;
  while (i > 0 && paginas[i]!.y > y) i--;
  return i;
}
