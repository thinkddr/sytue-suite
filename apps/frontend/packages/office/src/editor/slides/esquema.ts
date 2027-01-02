/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La vista de esquema: el texto de la presentación, sin nada más, para escribirla o
 * reordenarla de corrido. Cada caja de texto es una lista de RENGLONES —uno por párrafo o
 * elemento de lista, con su nivel— que se edita como texto plano, un tabulador por nivel.
 *
 * Al volver al HTML solo se toca lo que cambió: un renglón intacto conserva el suyo letra a
 * letra, y en uno tocado las letras nuevas toman el formato de donde se escriben. Por eso se
 * recorre como texto y no por el DOM, igual que al buscar (buscar.ts). Módulo puro; los casos
 * (`test/vectores/diapos-esquema.json`) los recorre también la app nativa
 * (`apps/fyne/diapos/esquema.go`).
 */
import { ATRIBUTO_ECUACION } from '../ecuaciones';
import type { Slide, SlideBox } from '../types';
import { escapar, letras, TROZO } from './buscar';
import { textoPlano } from './cast';
import { borrarDiapo } from './secciones';

/** Niveles de lista que admite un renglón, los de PowerPoint. */
export const MAX_NIVEL = 8;
/** Un salto de línea DENTRO del párrafo (Mayús+Intro): en el texto plano, un carácter a la vista. */
export const SALTO = '↵';

export interface Renglon {
  /** 0 = párrafo; de 1 en adelante, la profundidad del elemento de lista. */
  nivel: number;
  texto: string;
}

/** Una lista abierta. Dos renglones son de la misma si comparten este objeto. */
interface Lista {
  etiqueta: string;
  abre: string;
}
interface Bloque {
  etiqueta: string;
  /** La etiqueta de apertura tal cual, con sus atributos. */
  abre: string;
  dentro: string;
  listas: readonly Lista[];
}

const PARRAFO = /^(?:p|div|h[1-6])$/;
const LISTA = /^(?:ul|ol)$/;
const EN_LINEA =
  /^(?:a|abbr|b|bdi|bdo|br|cite|code|del|em|font|i|ins|kbd|mark|q|s|samp|small|span|strike|strong|sub|sup|u|var)$/;

/**
 * Los párrafos y elementos de lista de una caja, en orden; `null` si lleva algo que no son
 * renglones (una tabla, una imagen, una ecuación…): esa caja se lee en el esquema y no se escribe.
 */
function leerBloques(html: string): Bloque[] | null {
  const out: Bloque[] = [];
  const listas: Lista[] = [];
  let abierto: Bloque | null = null;
  // Texto suelto, fuera de todo párrafo: el primer renglón que deja el navegador al escribir.
  let suelto = false;
  const cerrar = (): void => {
    if (abierto) out.push(abierto);
    abierto = null;
    suelto = false;
  };
  const abrir = (etiqueta: string, abre: string): void => {
    abierto = { etiqueta, abre, dentro: '', listas: [...listas] };
  };
  const meter = (crudo: string): boolean => {
    if (!abierto) {
      if (listas.length > 0) return false;
      abrir('p', '<p>');
      suelto = true;
    }
    abierto!.dentro += crudo;
    return true;
  };
  for (const crudo of html.match(TROZO) ?? []) {
    const m = /^<(\/?)([a-z][a-z0-9]*)/i.exec(crudo);
    if (!m) {
      if (crudo.startsWith('<!')) return null;
      if (!abierto && crudo.trim() === '') continue;
      if (!meter(crudo)) return null;
      continue;
    }
    const cierra = m[1] === '/';
    const etiqueta = m[2]!.toLowerCase();
    if (EN_LINEA.test(etiqueta)) {
      // Lo que se lee de una ecuación no es lo que se escribe de ella.
      if (crudo.includes(ATRIBUTO_ECUACION) || !meter(crudo)) return null;
    } else if (LISTA.test(etiqueta)) {
      if (abierto && !suelto && (abierto as Bloque).etiqueta !== 'li') return null;
      cerrar();
      if (!cierra) listas.push({ etiqueta, abre: crudo });
      else if (listas.pop()?.etiqueta !== etiqueta) return null;
    } else if (etiqueta === 'li' || PARRAFO.test(etiqueta)) {
      if (suelto) cerrar();
      if (cierra) {
        // El `</li>` de uno con una lista dentro llega con el renglón ya cerrado.
        if (abierto ? (abierto as Bloque).etiqueta !== etiqueta : etiqueta !== 'li') return null;
        cerrar();
      } else {
        if (abierto || (etiqueta === 'li') !== listas.length > 0) return null;
        abrir(etiqueta, crudo);
      }
    } else return null;
  }
  if (suelto) cerrar();
  return abierto || listas.length > 0 ? null : out;
}

function escribirBloques(bloques: readonly Bloque[]): string {
  let out = '';
  // Las listas abiertas y si en cada una hay un elemento sin cerrar, que aloja a su sublista.
  const abiertas: { lista: Lista; elemento: boolean }[] = [];
  const cerrarHasta = (n: number): void => {
    while (abiertas.length > n) {
      const { lista, elemento } = abiertas.pop()!;
      out += `${elemento ? '</li>' : ''}</${lista.etiqueta}>`;
    }
  };
  for (const b of bloques) {
    let comunes = 0;
    while (abiertas[comunes] && abiertas[comunes]!.lista === b.listas[comunes]) comunes++;
    cerrarHasta(comunes);
    if (b.listas.length === 0) {
      out += `${b.abre}${b.dentro}</${b.etiqueta}>`;
      continue;
    }
    if (comunes === b.listas.length && abiertas[comunes - 1]!.elemento) out += '</li>';
    for (const lista of b.listas.slice(comunes)) {
      out += lista.abre;
      abiertas.push({ lista, elemento: false });
    }
    out += b.abre + b.dentro;
    abiertas.at(-1)!.elemento = true;
  }
  cerrarHasta(0);
  return out;
}

/** Una etiqueta (`letras` null) o un trozo de texto de un renglón, y dónde empieza en él. */
interface Pieza {
  crudo: string;
  letras: string[] | null;
  en: number;
  /** El `<br>` del final, que no se ve: solo da alto a un renglón vacío. */
  hueco?: true;
}

function piezasDe(dentro: string): { piezas: Pieza[]; texto: string[] } {
  const piezas: Pieza[] = (dentro.match(TROZO) ?? []).map((crudo) => {
    if (/^<br\b/i.test(crudo)) return { crudo, letras: [SALTO], en: 0 };
    const etiqueta = crudo.length > 1 && crudo.startsWith('<');
    return {
      crudo,
      letras: etiqueta ? null : Array.from(letras(crudo).replace(/[\t\n\r]/g, ' ')),
      en: 0,
    };
  });
  const ultima = piezas.findLast((p) => p.letras);
  if (ultima && /^<br\b/i.test(ultima.crudo)) {
    ultima.letras = [];
    ultima.hueco = true;
  }
  const texto: string[] = [];
  for (const p of piezas) {
    p.en = texto.length;
    texto.push(...(p.letras ?? []));
  }
  return { piezas, texto };
}

const aHtml = (cs: readonly string[]): string => escapar(cs.join('')).replaceAll(SALTO, '<br>');

/** El HTML de un renglón con el texto cambiado, tocando solo las letras que difieren. */
function conTexto(dentro: string, nuevo: string): string {
  const { piezas, texto: viejo } = piezasDe(dentro);
  const n = Array.from(nuevo);
  const tope = Math.min(viejo.length, n.length);
  let desde = 0;
  while (desde < tope && viejo[desde] === n[desde]) desde++;
  let cola = 0;
  while (cola < tope - desde && viejo.at(-1 - cola) === n.at(-1 - cola)) cola++;
  const hasta = viejo.length - cola;
  if (desde === hasta && n.length === viejo.length) return dentro;
  // Lo nuevo va con el formato de la primera letra que sustituye o, si no sustituye ninguna,
  // con el de la que tiene delante.
  const conLetras = (p: Pieza): boolean => (p.letras?.length ?? 0) > 0;
  let donde = piezas.findIndex(
    (p) =>
      conLetras(p) &&
      (hasta > desde || desde === 0
        ? p.en <= desde && desde < p.en + p.letras!.length
        : p.en < desde && desde <= p.en + p.letras!.length),
  );
  if (donde < 0) donde = piezas.findIndex((p) => p.hueco);
  if (donde < 0) {
    // Vacío y sin hueco: dentro de las etiquetas que haya abiertas.
    const fin = piezas.findIndex((p) => p.crudo.startsWith('</'));
    donde = fin < 0 ? piezas.length : fin;
    piezas.splice(donde, 0, { crudo: '', letras: [], en: 0 });
  }
  const hayHueco = piezas.some((p, i) => p.hueco && i !== donde);
  let por = aHtml(n.slice(desde, n.length - cola));
  if (n.length === 0) por = hayHueco ? '' : '<br>';
  const out = piezas.map((p, i) => {
    if (!p.letras) return p.crudo;
    const intacta = p.en >= hasta || p.en + p.letras.length <= desde;
    if (i !== donde) {
      return intacta
        ? p.crudo
        : aHtml([
            ...p.letras.slice(0, Math.max(0, desde - p.en)),
            ...p.letras.slice(Math.max(0, hasta - p.en)),
          ]);
    }
    return (
      aHtml(p.letras.slice(0, Math.max(0, desde - p.en))) +
      por +
      aHtml(p.letras.slice(Math.max(0, hasta - p.en)))
    );
  });
  // Un salto al final necesita otro detrás para verse, como en el navegador.
  return out.join('') + (n.at(-1) === SALTO && !hayHueco ? '<br>' : '');
}

const renglonDe = (b: Bloque): Renglon => ({
  nivel: b.listas.length,
  texto: piezasDe(b.dentro).texto.join(''),
});

/** Los renglones de una caja; `null` si lleva algo que no son renglones. */
export const renglonesDe = (html: string): Renglon[] | null =>
  leerBloques(html)?.map(renglonDe) ?? null;

const iguales = (a: Renglon | undefined, b: Renglon | undefined): boolean =>
  !!a && !!b && a.nivel === b.nivel && a.texto === b.texto;

/** La etiqueta de apertura de un renglón que se copia: sin su número ni sus marcas propias. */
const sinMarcas = (abre: string): string =>
  abre.replace(/\s(?:value|id|data-[\w-]+)=(?:"[^"]*"|'[^']*')/gi, '');

function conNivel(base: Bloque, nivel: number, previo: Bloque | undefined): Bloque {
  if (nivel === base.listas.length) return base;
  let listas = base.listas.slice(0, nivel);
  if (listas.length < nivel) {
    // Entra en la lista del de arriba, y lo que falte es una sublista del mismo tipo.
    listas = (previo?.listas ?? []).slice(0, nivel);
    const etiqueta = listas.at(-1)?.etiqueta ?? 'ul';
    while (listas.length < nivel) listas.push({ etiqueta, abre: `<${etiqueta}>` });
  }
  const etiqueta = nivel > 0 ? 'li' : base.etiqueta === 'li' ? 'p' : base.etiqueta;
  if (etiqueta === base.etiqueta) return { ...base, listas };
  return {
    ...base,
    etiqueta,
    abre: sinMarcas(base.abre).replace(/^<[a-z0-9]+/i, `<${etiqueta}`),
    listas,
  };
}

const VACIO: Bloque = { etiqueta: 'p', abre: '<p>', dentro: '<br>', listas: [] };

/** El HTML de una caja con estos renglones. Los que no cambian no se tocan. */
export function conRenglones(html: string, nuevos: readonly Renglon[]): string {
  const bloques = leerBloques(html);
  if (!bloques) return html;
  const viejos = bloques.map(renglonDe);
  const tope = Math.min(viejos.length, nuevos.length);
  let desde = 0;
  while (desde < tope && iguales(viejos[desde], nuevos[desde])) desde++;
  let cola = 0;
  while (cola < tope - desde && iguales(viejos.at(-1 - cola), nuevos.at(-1 - cola))) cola++;
  const quitados = bloques.slice(desde, bloques.length - cola);
  const puestos = nuevos.slice(desde, nuevos.length - cola);
  if (quitados.length === 0 && puestos.length === 0) return html;
  const out = bloques.slice(0, desde);
  puestos.forEach((r, j) => {
    const nivel = Math.min(r.nivel, MAX_NIVEL);
    // Cada uno sale del que sustituye. Al partir un renglón, los de más salen del último; al
    // juntar varios, el último sale de todos los que quedan: así nadie pierde su formato.
    let base = quitados[Math.min(j, quitados.length - 1)];
    let copia = j >= quitados.length;
    if (base && j === puestos.length - 1 && quitados.length > puestos.length)
      base = {
        ...base,
        dentro: quitados
          .slice(j)
          .map((b) => b.dentro)
          .join(''),
      };
    if (!base) {
      base = out.at(-1) ?? bloques[desde] ?? VACIO;
      copia = true;
    }
    const b = conNivel(base, nivel, out.at(-1));
    out.push({
      ...b,
      ...(copia ? { abre: sinMarcas(b.abre) } : {}),
      dentro: conTexto(b.dentro, r.texto),
    });
  });
  return escribirBloques([...out, ...bloques.slice(bloques.length - cola)]);
}

/** Los renglones como texto plano: un tabulador por nivel. */
export const valorDe = (rs: readonly Renglon[]): string =>
  rs.map((r) => '\t'.repeat(r.nivel) + r.texto).join('\n');

export const leerValor = (valor: string): Renglon[] =>
  valor.split('\n').map((l) => {
    const nivel = /^\t*/.exec(l)![0].length;
    return {
      nivel: Math.min(nivel, MAX_NIVEL),
      texto: l.slice(nivel).replace(/[\t\r]/g, ' '),
    };
  });

/* ---------- La diapositiva ---------- */

const esTexto = (b: SlideBox): boolean => b.kind === undefined || b.kind === 'text';
const vacia = (b: SlideBox): boolean => textoPlano(b.html) === '';

/** Las cajas de texto de una diapositiva, con la del título (si la tiene) delante. */
export function cajasDeEsquema(s: Slide): { titulo: SlideBox | undefined; resto: SlideBox[] } {
  const cajas = s.boxes.filter(esTexto);
  const titulos = cajas.filter((b) => /^\s*<h[1-6][\s>]/i.test(b.html));
  const titulo = titulos.find((b) => !vacia(b)) ?? titulos[0];
  return { titulo, resto: cajas.filter((b) => b !== titulo) };
}

const conCaja = (s: Slide, boxId: string, html: string): Slide => ({
  ...s,
  boxes: s.boxes.map((b) => (b.id === boxId && b.html !== html ? { ...b, html } : b)),
});

const conValor = (s: Slide, boxId: string, valor: string): Slide => {
  const b = s.boxes.find((x) => x.id === boxId);
  return b ? conCaja(s, boxId, conRenglones(b.html, leerValor(valor))) : s;
};

/** Cambia el texto de una caja por el del esquema. */
export const escribirEnEsquema = (
  slides: readonly Slide[],
  i: number,
  boxId: string,
  valor: string,
): Slide[] => slides.map((s, k) => (k === i ? conValor(s, boxId, valor) : s));

/** Una diapositiva recién creada con ese título y sin los textos de muestra de su diseño. */
function conTitulo(nueva: Slide, titulo: string): Slide {
  const c = cajasDeEsquema(nueva);
  let s = nueva;
  for (const b of c.resto) s = conValor(s, b.id, '');
  return c.titulo ? conValor(s, c.titulo.id, titulo) : s;
}

/**
 * Intro en el título: lo de detrás del cursor es el título de una diapositiva nueva. Con el
 * cursor delante de todo, la nueva va antes, en blanco, y esta se queda como estaba.
 */
export function partirDiapo(
  slides: readonly Slide[],
  i: number,
  boxId: string,
  antes: string,
  despues: string,
  nueva: Slide,
): Slide[] {
  const delante = antes === '' && despues !== '';
  const out = delante ? [...slides] : escribirEnEsquema(slides, i, boxId, antes);
  out.splice(delante ? i : i + 1, 0, conTitulo(nueva, delante ? '' : despues));
  return out;
}

/**
 * Mayús+Tabulador en un párrafo: pasa a ser el título de una diapositiva nueva, que se lleva
 * los renglones que tenía debajo en su caja (si el diseño tiene dónde ponerlos).
 */
export function ascender(
  slides: readonly Slide[],
  i: number,
  boxId: string,
  linea: number,
  nueva: Slide,
): Slide[] | null {
  const caja = slides[i]?.boxes.find((b) => b.id === boxId);
  const bloques = caja && leerBloques(caja.html);
  const suyo = bloques?.[linea];
  if (!caja || !bloques || !suyo || suyo.listas.length > 0) return null;
  let s = conTitulo(nueva, renglonDe(suyo).texto);
  const debajo = bloques.slice(linea + 1);
  const cuerpo = cajasDeEsquema(s).resto[0];
  if (debajo.length > 0 && cuerpo) s = conCaja(s, cuerpo.id, escribirBloques(debajo));
  const quedan = [...bloques.slice(0, linea), ...(cuerpo ? [] : debajo)];
  const html =
    quedan.length > 0
      ? escribirBloques(quedan)
      : escribirBloques([{ ...suyo, dentro: conTexto(suyo.dentro, '') }]);
  const out = slides.map((x, k) => (k === i ? conCaja(x, boxId, html) : x));
  out.splice(i + 1, 0, s);
  return out;
}

/** ¿No lleva más que texto? Es lo que se puede juntar con la de delante, o borrar sin preguntar. */
const soloTexto = (s: Slide): boolean =>
  s.boxes.every(esTexto) && !s.connectors?.length && !s.notes && !s.narration && !s.bgImage;

/**
 * Tabulador en el título: la diapositiva entera pasa a ser texto de la de delante, detrás de lo
 * que tuviera. `null` si perdería algo (imágenes, notas…) o si no hay dónde ponerlo.
 */
export function degradar(slides: readonly Slide[], i: number): Slide[] | null {
  const s = slides[i];
  const previa = slides[i - 1];
  if (!s || !previa || !soloTexto(s)) return null;
  const destino = cajasDeEsquema(previa).resto.at(-1);
  const suyos = destino && leerBloques(destino.html);
  if (!destino || !suyos) return null;
  const { titulo, resto } = cajasDeEsquema(s);
  const nuevos: Bloque[] = [];
  for (const b of titulo ? [titulo, ...resto] : resto) {
    const bloques = leerBloques(b.html);
    if (!bloques) return null;
    if (vacia(b)) continue;
    // El título deja de serlo: su texto, sin la letra grande.
    if (b === titulo)
      nuevos.push(...bloques.map((x) => ({ ...VACIO, dentro: conTexto('', renglonDe(x).texto) })));
    else nuevos.push(...bloques);
  }
  const html = escribirBloques([...(vacia(destino) && nuevos.length > 0 ? [] : suyos), ...nuevos]);
  const out = slides.map((x, k) => (k === i - 1 ? conCaja(x, destino.id, html) : x));
  return borrarDiapo(out, i);
}

/** Retroceso en un título vacío: quita la diapositiva si no tenía nada. */
export function borrarSiVacia(slides: readonly Slide[], i: number): Slide[] | null {
  const s = slides[i];
  if (!s || slides.length <= 1 || !soloTexto(s) || !s.boxes.every(vacia)) return null;
  return borrarDiapo([...slides], i);
}
