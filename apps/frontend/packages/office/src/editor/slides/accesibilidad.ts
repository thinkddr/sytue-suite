/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El comprobador de accesibilidad de Diapos: lo que deja fuera a quien oye la presentación con un
 * lector de pantalla o ve poco. Lo de dentro de un texto —contraste, tablas, enlaces— lo mira el
 * de los documentos (`../accesibilidad.ts`); aquí va lo que es de una diapositiva: su título, sus
 * objetos sin describir, el orden en que se leen, la letra pequeña y los subtítulos.
 *
 * Lo que tiene arreglo sin preguntar nada se arregla con un clic (`corregirAviso`). El
 * contraste se mide contra lo que hay de verdad detrás del texto, también una foto (fondos.ts).
 *
 * El patrón y las disposiciones que se usan se revisan una vez, y no en cada diapositiva que los
 * lleva: sus avisos llevan `patron`, y `diapo` es el id de la disposición o, en el patrón, vacío.
 *
 * Los casos (`test/vectores/diapos-accesibilidad.json`) los recorre también la app nativa
 * (`apps/fyne/diapos/accesibilidad.go`).
 */
import { contraste, leerColor, revisarAccesibilidad } from '../accesibilidad';
import type { Slide, SlideBox, SlideLayout, SlidesModel } from '../types';
import { textoPlano } from './cast';
import { applyLayoutBoxes, layoutEditBoxes, layoutOfSlide } from './disenos';
import { fondoImagen } from './estilo';
import { coloresDetras, PAPEL, type Parte, type Pixeles } from './fondos';
import { conEstilo, type Aspecto } from './reutilizar';
import { sanitizeTracks } from './subtitulos';
import { altDe, conAlternativa, esAdorno } from './textoAlt';
import { seEscribe, tintaDeForma } from './textoForma';

export type TipoDeAviso =
  | 'sinTitulo' // la diapositiva no tiene título
  | 'tituloRepetido' // se llama igual que otra de antes
  | 'sinAlternativa' // una imagen, un gráfico o un botón sin texto alternativo
  | 'ordenDeLectura' // algo se lee antes que lo que tiene encima
  | 'contraste'
  | 'textoPequeno'
  | 'tablaSinCabecera'
  | 'enlaceSinTexto'
  | 'sinSubtitulos'; // un vídeo sin subtítulos

export interface Aviso {
  tipo: TipoDeAviso;
  /** El id de la diapositiva y, si es de una de sus cajas, el de la caja. */
  diapo: string;
  caja?: string;
  /** Es del patrón (`diapo` vacío) o de la disposición `diapo`. */
  patron?: true;
  /** El texto con que se reconoce. */
  texto: string;
  /** Se arregla con un clic. */
  arreglo: boolean;
}

/** Lo que hace falta para saber cómo se ve. */
export interface Vista {
  aspecto: (m: SlidesModel, s: Slide) => Aspecto;
  /** El alto de la diapositiva en px del escenario (960 de ancho). */
  alto: number;
  pixeles: (src: string) => Pixeles | null;
}

/** Por debajo de 12 puntos no se lee proyectado (1 px del escenario es 1 pt de la diapositiva). */
export const TALLA_MINIMA = 12;
/** La de un párrafo que no dice la suya. */
const TALLA_DE_SERIE = 20;
/** Un texto molesta si no se lee sobre esta parte de lo que tiene detrás. */
const PARTE_QUE_MOLESTA = 0.25;
type Rgb = readonly [number, number, number];
const RGB_NEGRO: Rgb = [0, 0, 0];
const RGB_PAPEL: Rgb = [255, 255, 255];
/** Lo que se toleran dos cajas que se tocan, en % del lienzo. */
const ROCE = 1;

const reTitulo = /^\s*<h[1-6][\s>]/i;
const reTalla = /(font-size\s*:\s*)([\d.]+)(px|pt)/gi;

const corta = (s: string): string => {
  const cs = Array.from(s);
  return cs.length > 60 ? `${cs.slice(0, 60).join('')}…` : s;
};
const primerBloque = (html: string): string =>
  textoPlano(html.split(/<\/(?:p|div|li|h[1-6])>/i)[0] ?? '');

/** La caja que titula la diapositiva: la primera que empieza por un encabezado con texto. */
const cajaDelTitulo = (s: Slide): SlideBox | undefined =>
  s.boxes.find((b) => seEscribe(b) && reTitulo.test(b.html) && primerBloque(b.html) !== '');

/** La caja de la que hacer el título si no hay: la más alta que empieza por un párrafo. */
const candidata = (s: Slide): SlideBox | undefined =>
  s.boxes
    .filter((b) => seEscribe(b) && /^\s*<p[\s>]/i.test(b.html) && primerBloque(b.html) !== '')
    .sort((a, b) => a.y - b.y)[0];

/** ¿Se lee algo al llegar a ella? */
const seLee = (b: SlideBox): boolean => {
  if (seEscribe(b) && textoPlano(b.html) !== '') return true;
  return b.kind === 'media' || (conAlternativa(b) && !esAdorno(b));
};

const comun = (a: number, la: number, b: number, lb: number): number =>
  Math.min(a + la, b + lb) - Math.max(a, b);
const seTocan = (a: SlideBox, b: SlideBox): boolean =>
  comun(a.x, a.w, b.x, b.w) > ROCE && comun(a.y, a.h, b.y, b.h) > ROCE;

/** ¿Debería leerse `b` antes que `a`? Está entera encima o, si son dos textos, en la misma fila a
 *  su izquierda. */
function vaAntes(b: SlideBox, a: SlideBox): boolean {
  if (!seLee(a) || !seLee(b)) return false;
  if (b.y + b.h <= a.y + ROCE && comun(a.x, a.w, b.x, b.w) > ROCE) return true;
  return (
    seEscribe(a) &&
    seEscribe(b) &&
    b.x + b.w <= a.x + ROCE &&
    comun(a.y, a.h, b.y, b.h) > Math.min(a.h, b.h) / 2
  );
}

/** La primera caja que se lee después de algo que tiene debajo; el título puede ir el primero
 *  esté donde esté. */
function tarde(s: Slide): SlideBox | undefined {
  const titulo = cajaDelTitulo(s);
  return s.boxes.find((b, j) => s.boxes.some((a, i) => i < j && a !== titulo && vaAntes(b, a)));
}

/** Las cajas en el orden en que se ven, sin cambiar cuál tapa a cuál; `null` si no se puede. */
function enOrden(s: Slide): SlideBox[] | null {
  const titulo = cajaDelTitulo(s);
  const quedan = [...s.boxes];
  const out: SlideBox[] = [];
  while (quedan.length > 0) {
    const k = quedan.findIndex((a, i) =>
      quedan.every(
        (b, j) =>
          i === j ||
          !(
            (j < i && seTocan(a, b)) ||
            (a !== titulo && !(i < j && seTocan(a, b)) && vaAntes(b, a))
          ),
      ),
    );
    if (k < 0) return null;
    out.push(...quedan.splice(k, 1));
  }
  return out;
}

/** Dónde están unas cajas: las suyas, las que tienen debajo y el fondo. */
interface Sitio {
  cajas: readonly SlideBox[];
  debajo: readonly SlideBox[];
  aspecto: Aspecto;
  imagen?: string | undefined;
}

/** Los tres sitios: una diapositiva, una disposición y el patrón. */
function sitioDe(m: SlidesModel, vista: Vista, d: Slide | SlideLayout | null): Sitio {
  const patron = m.master?.boxes ?? [];
  const i = d ? m.slides.indexOf(d) : -1;
  if (d && i >= 0) {
    const s = m.slides[i]!;
    const diseno = layoutOfSlide(m, i);
    const debajo = [...(diseno?.hideMaster ? [] : patron), ...(diseno?.decor ?? [])];
    return {
      cajas: s.boxes,
      debajo: s.hideMaster ? [] : debajo,
      aspecto: vista.aspecto(m, s),
      imagen: fondoImagen(s),
    };
  }
  const l = d as SlideLayout | null;
  return {
    cajas: l ? layoutEditBoxes(l) : patron,
    debajo: l && !l.hideMaster ? patron : [],
    aspecto: vista.aspecto(m, { id: '', boxes: [] }),
  };
}

/** Lo que hay detrás del texto de la caja `k`; nada si no se sabe. */
const fondosDe = (s: Sitio, k: number, vista: Vista): Parte[] =>
  coloresDetras(
    s.cajas[k]!,
    [...s.debajo, ...s.cajas.slice(0, k)],
    { bg: s.aspecto.bg, imagen: s.imagen },
    vista.alto,
    vista.pixeles,
  );

/** Lo que el comprobador de los documentos ve en el texto de una caja, con su tinta y su fondo. */
function delTexto(html: string, tinta: string, fondo: string | null): [TipoDeAviso, string][] {
  // Los tamaños en puntos, que es lo que son: `../accesibilidad.ts` toma el px por 0,75 pt.
  const puntos = html.replace(reTalla, (_, d: string, n: string) => `${d}${n}pt`);
  const doc = new DOMParser().parseFromString(
    `<div style="font-size:${TALLA_DE_SERIE}pt;color:${tinta};background-color:${fondo ?? PAPEL}">${puntos}</div>`,
    'text/html',
  );
  return revisarAccesibilidad(doc.body).flatMap((h): [TipoDeAviso, string][] =>
    h.tipo === 'tablaSinCabecera' ||
    h.tipo === 'enlaceSinTexto' ||
    (h.tipo === 'contraste' && fondo !== null)
      ? [[h.tipo, h.texto]]
      : [],
  );
}

const tintaDe = (b: SlideBox, a: Aspecto): string =>
  b.kind === 'shape' ? tintaDeForma(b.fill, a.ink) : a.ink;

/** El nombre con el que se comparan dos títulos. */
const llave = (s: string): string => s.toLowerCase();

/** La parte de lo que tiene detrás sobre la que no se lee, y el primer texto que no. */
function noSeLee(html: string, tinta: string, fondos: readonly Parte[]): [number, string] {
  let [parte, texto] = [0, ''];
  for (const f of fondos) {
    const malo = delTexto(html, tinta, f.color).find(([t]) => t === 'contraste');
    if (!malo) continue;
    parte += f.parte;
    texto ||= malo[1];
  }
  return [parte, texto];
}

/** Las disposiciones que lleva alguna diapositiva, en su orden. */
const disenosEnUso = (m: SlidesModel): SlideLayout[] =>
  (m.master?.layouts ?? []).filter((l) => m.slides.some((s) => !s.hideMaster && s.layout === l.id));

/** Todo lo que se puede mejorar: lo del patrón y las disposiciones, y diapositiva a diapositiva. */
export function revisarDiapos(m: SlidesModel, vista: Vista): Aviso[] {
  const out: Aviso[] = [];
  const vistos = new Set<string>();
  type Apuntar = (tipo: TipoDeAviso, texto: string, arreglo: boolean, b?: SlideBox) => void;
  /** Lo que es de cada caja, esté donde esté. */
  const deCajas = (s: Sitio, apuntar: Apuntar): void =>
    s.cajas.forEach((b, k) => {
      if (conAlternativa(b) && !esAdorno(b) && altDe(b) === '')
        apuntar('sinAlternativa', '', b.kind === 'image', b);
      if (b.kind === 'media' && b.mediaType !== 'audio' && sanitizeTracks(b.tracks).length === 0)
        apuntar('sinSubtitulos', '', false, b);
      if (!seEscribe(b) || textoPlano(b.html) === '') return;
      for (const [, , n] of b.html.matchAll(reTalla)) {
        if (Number(n) >= TALLA_MINIMA) continue;
        apuntar('textoPequeno', textoPlano(b.html), true, b);
        break;
      }
      const tinta = tintaDe(b, s.aspecto);
      const yaVisto = new Set<TipoDeAviso>();
      for (const [tipo, texto] of delTexto(b.html, tinta, null)) {
        if (!yaVisto.has(tipo)) apuntar(tipo, texto, tipo !== 'enlaceSinTexto', b);
        yaVisto.add(tipo);
      }
      const [parte, texto] = noSeLee(b.html, tinta, fondosDe(s, k, vista));
      if (parte >= PARTE_QUE_MOLESTA) apuntar('contraste', texto, true, b);
    });
  const delPatron =
    (diapo: string): Apuntar =>
    (tipo, texto, arreglo, b) =>
      void out.push({
        tipo,
        diapo,
        ...(b && { caja: b.id }),
        patron: true,
        texto: corta(texto),
        arreglo,
      });
  const seVe = (s: Slide, i: number): boolean => !s.hideMaster && !layoutOfSlide(m, i)?.hideMaster;
  if (m.slides.some(seVe)) deCajas(sitioDe(m, vista, null), delPatron(''));
  for (const l of disenosEnUso(m)) deCajas(sitioDe(m, vista, l), delPatron(l.id));

  for (const s of m.slides) {
    const apuntar: Apuntar = (tipo, texto, arreglo, b) => {
      out.push({ tipo, diapo: s.id, ...(b && { caja: b.id }), texto: corta(texto), arreglo });
    };
    const titulo = cajaDelTitulo(s);
    if (!titulo) {
      const b = candidata(s);
      apuntar('sinTitulo', b ? primerBloque(b.html) : '', b !== undefined, b);
    } else {
      const texto = primerBloque(titulo.html);
      if (vistos.has(llave(texto))) apuntar('tituloRepetido', texto, true, titulo);
      vistos.add(llave(texto));
    }
    const desordenada = tarde(s);
    if (desordenada) {
      const texto = textoPlano(desordenada.html) || altDe(desordenada);
      apuntar('ordenDeLectura', texto, enOrden(s) !== null, desordenada);
    }
    const sitio = sitioDe(m, vista, s);
    // Con un fondo suyo, lo del patrón que en las demás se lee puede no leerse aquí.
    if (sitio.imagen || (s.bg && s.bg !== 'transparent')) {
      const aqui: Sitio = { ...sitio, cajas: sitio.debajo, debajo: [] };
      aqui.cajas.some((b, k) => {
        if (!seEscribe(b) || textoPlano(b.html) === '') return false;
        const [parte, texto] = noSeLee(b.html, tintaDe(b, sitio.aspecto), fondosDe(aqui, k, vista));
        const enElPatron = out.some((a) => a.patron && a.tipo === 'contraste' && a.caja === b.id);
        if (parte < PARTE_QUE_MOLESTA || enElPatron) return false;
        apuntar('contraste', texto, false);
        return true;
      });
    }
    deCajas(sitio, apuntar);
  }
  return out;
}

/** El texto de la caja con una tinta que se lee sobre lo que tiene detrás: primero solo cambia los
 *  colores que no llegan, después los quita todos y, si con ninguna se lee —una foto con claros y
 *  oscuros—, le pone detrás su propio color. */
export function legible(html: string, tinta: string, fondos: readonly Parte[]): string {
  const conFondo = fondos.map((f) => ({ papel: leerColor(f.color) ?? RGB_PAPEL, parte: f.parte }));
  const suma = (f: (papel: Rgb) => number): number =>
    conFondo.reduce((n, x) => n + x.parte * f(x.papel), 0);
  const falla = (c: Rgb): number => suma((p) => (contraste(c, p) < 4.5 ? 1 : 0));
  const [negro, blanco] = [RGB_NEGRO, RGB_PAPEL];
  const claro =
    falla(blanco) < falla(negro) ||
    (falla(blanco) === falla(negro) &&
      suma((p) => contraste(blanco, p)) > suma((p) => contraste(negro, p)));
  const [mejor, peor] = claro ? ['#FFFFFF', '#000000'] : ['#000000', '#FFFFFF'];
  const seVe = (h: string): boolean => noSeLee(h, tinta, fondos)[0] < PARTE_QUE_MOLESTA;
  const retocado = html.replace(
    /([;"'\s])color\s*:\s*([^;"']+)/gi,
    (todo, antes: string, v: string) => {
      const c = leerColor(v);
      return c && falla(c) >= PARTE_QUE_MOLESTA ? `${antes}color:${mejor}` : todo;
    },
  );
  if (seVe(retocado)) return retocado;
  const sinColores = html
    .replace(/([;"'\s])(?:background-color|background|color)\s*:\s*[^;"']+;?/gi, '$1')
    .replace(/\sstyle="\s*"/gi, '');
  const deUno = conEstilo(sinColores, `color:${mejor}`);
  return seVe(deUno) ? deUno : conEstilo(sinColores, `color:${mejor};background-color:${peor}`);
}

/** El texto con « (n)» al final de su primer encabezado. */
function conNumero(html: string, n: number): string {
  const fin = html.search(/(?:<\/(?!h[1-6])[^>]*>|<br[^>]*>|\s)*<\/h[1-6]>/i);
  return fin < 0 ? html : `${html.slice(0, fin)} (${n})${html.slice(fin)}`;
}

/** La primera fila de la primera tabla sin cabecera, de cabecera. */
const conCabecera = (html: string): string =>
  html.replace(/<table\b[\s\S]*?<\/tr>/gi, (t) => t.replace(/<(\/?)td\b/gi, '<$1th'));

/** Lo que cambia de la presentación con el aviso corregido; `null` si ya no está o no tiene
 *  arreglo. */
export function corregirAviso(
  m: SlidesModel,
  a: Aviso,
  vista: Vista,
): Partial<Pick<SlidesModel, 'slides' | 'master'>> | null {
  if (!a.arreglo) return null;
  if (a.patron) {
    const l = m.master?.layouts?.find((x) => x.id === a.diapo);
    if (!m.master || (a.diapo !== '' && !l)) return null;
    const sitio = sitioDe(m, vista, l ?? null);
    const boxes = cajasCorregidas(m, a, sitio, vista);
    if (!boxes) return null;
    if (!l) return { master: { ...m.master, boxes } };
    const layouts = m.master.layouts!.map((x) => (x === l ? applyLayoutBoxes(l, boxes) : x));
    return { master: { ...m.master, layouts } };
  }
  const s = m.slides.find((x) => x.id === a.diapo);
  if (!s) return null;
  const boxes =
    a.tipo === 'ordenDeLectura' ? enOrden(s) : cajasCorregidas(m, a, sitioDe(m, vista, s), vista);
  return boxes && { slides: m.slides.map((x) => (x === s ? { ...x, boxes } : x)) };
}

function cajasCorregidas(m: SlidesModel, a: Aviso, sitio: Sitio, vista: Vista): SlideBox[] | null {
  const k = sitio.cajas.findIndex((b) => b.id === a.caja);
  const b = sitio.cajas[k];
  if (!b) return null;
  const cambiar = (nueva: SlideBox): SlideBox[] => sitio.cajas.map((x, j) => (j === k ? nueva : x));
  switch (a.tipo) {
    case 'sinAlternativa': {
      const { alt: _sin, ...resto } = b;
      return cambiar({ ...resto, decorative: true });
    }
    case 'sinTitulo':
      return cambiar({
        ...b,
        html: b.html.replace(
          /^\s*<p(\s[^>]*)?>([\s\S]*?)<\/p>/i,
          (_, atr: string | undefined, dentro: string) =>
            `<h1${atr ?? ''}>${conEstilo(dentro, `font-size:${TALLA_DE_SERIE}px`)}</h1>`,
        ),
      });
    case 'tituloRepetido': {
      const titulos = new Set(
        m.slides.map((x) => llave(primerBloque(cajaDelTitulo(x)?.html ?? ''))),
      );
      const base = primerBloque(b.html);
      let n = 2;
      while (titulos.has(llave(`${base} (${n})`))) n++;
      return cambiar({ ...b, html: conNumero(b.html, n) });
    }
    case 'textoPequeno':
      return cambiar({
        ...b,
        html: b.html.replace(reTalla, (todo, d: string, n: string) =>
          Number(n) < TALLA_MINIMA ? `${d}${TALLA_MINIMA}px` : todo,
        ),
      });
    case 'tablaSinCabecera':
      return cambiar({ ...b, html: conCabecera(b.html) });
    case 'contraste': {
      const fondos = fondosDe(sitio, k, vista);
      return fondos.length === 0
        ? null
        : cambiar({ ...b, html: legible(b.html, tintaDe(b, sitio.aspecto), fondos) });
    }
    default:
      return null;
  }
}
