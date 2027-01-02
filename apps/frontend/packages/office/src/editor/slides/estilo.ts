/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El estilo de los objetos de una diapositiva que se guarda en el modelo: grosor y tipo de
 * trazo, opacidad, sombra, volteo, márgenes y alineación del texto, recorte de una imagen,
 * imagen de fondo, enlace web y duraciones. Todo es opcional y lo que no se entiende se
 * ignora al pintar, así que una presentación anterior se ve como siempre.
 *
 * La app nativa tiene las mismas reglas en `apps/fyne/diapos/estilo.go` y las dos cumplen
 * los vectores de `test/vectores/diapos-funciones.json`.
 */
import { bordesSuaves, filtroDe, filtroResplandor, idDentro, idSuave } from '@sytue/escena';
import { hrefSeguro } from '../enlace-seguro';
import { clampCrop } from '../images';
import type { ImageCrop } from '../images';
import type { Slide, SlideAnim, SlideBox, SlideConnector, SlideDash } from '../types';

const acotar = (n: number, lo: number, hi: number): number => Math.min(hi, Math.max(lo, n));
const num = (v: unknown): number | undefined =>
  typeof v === 'number' && Number.isFinite(v) ? v : undefined;
/** Centésimas, como los caminos de los SVG. */
const r2 = (n: number): number => Math.round(n * 100) / 100;

/** Copia de `o` con `k` puesto a `v`, o sin la clave si es `undefined`: lo que vale lo de
 *  serie no se escribe, y así una presentación sin nada nuevo se guarda como siempre. */
export function con<T extends object, K extends keyof T>(o: T, k: K, v: T[K] | undefined): T {
  const { [k]: _antes, ...resto } = o;
  return (v === undefined ? resto : { ...resto, [k]: v }) as T;
}

/* ---------- Trazo ---------- */

export const GROSOR_MIN = 0.5;
export const GROSOR_MAX = 24;
/** Los que ofrece el menú, en px del escenario (1 px = 1 pt del .pptx). */
export const GROSORES: readonly number[] = [1, 2, 3, 4, 6, 8, 12];
/** El de serie de una forma cerrada, de la línea y la flecha, y de un conector. */
export const grosorDeSerie = (forma?: string): number =>
  forma === 'line' || forma === 'arrow' ? 3 : 2;

export function grosorDe(v: unknown, serie: number): number {
  const n = num(v);
  return n === undefined || n <= 0 ? serie : acotar(n, GROSOR_MIN, GROSOR_MAX);
}

/** Los tipos de trazo en múltiplos del grosor: raya, hueco… Son los de OOXML. */
const RAYAS: Record<SlideDash, readonly number[]> = {
  dash: [4, 3],
  dot: [1, 3],
  dashDot: [4, 3, 1, 3],
};
export const TRAZOS: readonly SlideDash[] = ['dash', 'dot', 'dashDot'];

export const trazoDe = (v: unknown): SlideDash | undefined =>
  TRAZOS.find((d) => d === v) ?? undefined;

/** El `stroke-dasharray` de ese trazo con ese grosor; `undefined` si es continuo. */
export function rayasDe(v: unknown, grosor: number): string | undefined {
  const d = trazoDe(v);
  return d && RAYAS[d].map((n) => r2(n * grosor)).join(' ');
}

/** Lo que hay que meter hacia dentro el dibujo de una forma para que un borde más grueso
 *  que el de serie no se salga de la caja (con el de serie, 0). */
export const margenDeTrazo = (grosor: number): number => Math.max(0, grosor / 2 - 1);

/* ---------- Volteo ---------- */

/** Solo se voltean las imágenes y las formas: un texto del revés no se lee. */
export const seVoltea = (b: Pick<SlideBox, 'kind'>): boolean =>
  b.kind === 'image' || b.kind === 'shape';

function estiloVolteo(b: Pick<SlideBox, 'kind' | 'flipH' | 'flipV'>): { scale?: string } {
  if (!seVoltea(b) || (b.flipH !== true && b.flipV !== true)) return {};
  return { scale: `${b.flipH === true ? -1 : 1} ${b.flipV === true ? -1 : 1}` };
}

/** Voltea las cajas `ids`, cada una sobre su centro. Pura. */
export function voltearCajas(
  boxes: SlideBox[],
  ids: readonly string[],
  eje: 'h' | 'v',
): SlideBox[] {
  const sel = new Set(ids);
  const k = eje === 'h' ? 'flipH' : 'flipV';
  return boxes.map((b) =>
    sel.has(b.id) && seVoltea(b) ? con(b, k, b[k] === true ? undefined : true) : b,
  );
}

/* ---------- Opacidad y sombra ---------- */

export function opacidadDe(b: Pick<SlideBox, 'opacity'>): number {
  const n = num(b.opacity);
  return n === undefined ? 1 : acotar(n, 0, 1);
}

/** La sombra: hacia abajo, difuminada, de la tinta al 35 %. Es una sola en toda la suite
 *  (px del escenario); `export_slides.go` escribe la misma en el .pptx. */
export const SOMBRA = { dy: 4, difuminado: 8, color: '#0A0A0A', alfa: '59' } as const;

/** Estilo CSS de la opacidad, las correcciones, los efectos, la sombra y el volteo. El filtro
 *  de los bordes suaves, la sombra interior y el bisel lo pone el dibujo (caja.tsx). Va en el CONTENIDO de la caja y no en
 *  el marco que se posiciona: los tiradores no se reflejan ni se apagan, y las animaciones
 *  (que animan la opacidad y el `transform` del marco) se suman a lo suyo. */
export function estiloContenido(
  b: Pick<
    SlideBox,
    'kind' | 'opacity' | 'shadow' | 'flipH' | 'flipV' | 'tone' | 'glow' | 'soft' | 'inner' | 'bevel'
  >,
): { opacity?: number; filter?: string; scale?: string } {
  const o = opacidadDe(b);
  const v = estiloVolteo(b);
  // El reflejo se aplica después del filtro: del revés, la sombra tiene que salir hacia
  // arriba para que acabe cayendo hacia abajo.
  const dy = seVoltea(b) && b.flipV === true ? -SOMBRA.dy : SOMBRA.dy;
  const suave = bordesSuaves(b.soft);
  const dentro = idDentro(b.inner, b.bevel);
  const filter = [
    ...(b.kind === 'image' ? [filtroDe(b.tone)] : []),
    ...(seVoltea(b)
      ? [
          dentro === '' ? '' : `url(#${dentro})`,
          suave === undefined ? '' : `url(#${idSuave(suave)})`,
          filtroResplandor(b.glow),
        ]
      : []),
    ...(b.shadow === true
      ? [`drop-shadow(0 ${dy}px ${SOMBRA.difuminado / 2}px ${SOMBRA.color}${SOMBRA.alfa})`]
      : []),
  ]
    .filter((f) => f !== '')
    .join(' ');
  return {
    ...(o < 1 ? { opacity: o } : {}),
    ...(filter === '' ? {} : { filter }),
    ...v,
  };
}

/* ---------- Texto de la caja ---------- */

export const MARGEN_MAX = 120;
/** El margen de serie: `px-1` del escenario, y nada arriba ni abajo. */
export const MARGEN_LADOS = 4;
/** Los que ofrece el menú; `undefined` es el de serie. */
export const MARGENES: readonly (number | undefined)[] = [undefined, 0, 8, 16, 24, 40];

export function margenDe(b: Pick<SlideBox, 'pad'>): number | undefined {
  const n = num(b.pad);
  return n === undefined ? undefined : acotar(n, 0, MARGEN_MAX);
}

export const verticalDe = (v: unknown): 'middle' | 'bottom' | undefined =>
  v === 'middle' || v === 'bottom' ? v : undefined;

/** Estilo CSS del bloque de texto. `align-content` coloca el contenido de un bloque sin
 *  volverlo flexible: los párrafos siguen siendo párrafos y se edita igual. */
export function estiloTexto(b: Pick<SlideBox, 'pad' | 'valign'>): {
  padding?: string;
  alignContent?: string;
} {
  const pad = margenDe(b);
  const v = verticalDe(b.valign);
  return {
    ...(pad === undefined ? {} : { padding: `${pad}px` }),
    ...(v === undefined ? {} : { alignContent: v === 'middle' ? 'safe center' : 'safe end' }),
  };
}

/* ---------- Recorte ---------- */

/** El recorte saneado, o `undefined` si no quita nada. */
export function recorteDe(b: Pick<SlideBox, 'crop'>): ImageCrop | undefined {
  if (!b.crop || typeof b.crop !== 'object') return undefined;
  const c = clampCrop(b.crop);
  return c.t > 0 || c.r > 0 || c.b > 0 || c.l > 0 ? c : undefined;
}

export interface Rect {
  x: number;
  y: number;
  w: number;
  h: number;
}

/**
 * Dónde se pinta una imagen de `nat` px dentro de una caja de `caja` px: `ventana` es lo que
 * se ve (el trozo recortado, entero y centrado, como `object-fit: contain`) e `imagen` es la
 * imagen completa respecto a la ventana, que la recorta. Sin recorte, las dos coinciden.
 */
export function encuadre(
  nat: { w: number; h: number },
  caja: { w: number; h: number },
  crop: ImageCrop | undefined,
): { ventana: Rect; imagen: Rect } {
  const c = crop ?? { t: 0, r: 0, b: 0, l: 0 };
  const nw = Math.max(1, nat.w) * (1 - c.l - c.r);
  const nh = Math.max(1, nat.h) * (1 - c.t - c.b);
  const k = Math.min(caja.w / nw, caja.h / nh);
  const w = nw * k;
  const h = nh * k;
  const W = Math.max(1, nat.w) * k;
  const H = Math.max(1, nat.h) * k;
  return {
    ventana: { x: r2((caja.w - w) / 2), y: r2((caja.h - h) / 2), w: r2(w), h: r2(h) },
    imagen: { x: r2(-c.l * W), y: r2(-c.t * H), w: r2(W), h: r2(H) },
  };
}

/**
 * La caja después de recortar: la imagen no cambia de escala ni de sitio en la diapositiva,
 * y la caja se ciñe a lo que queda, como en PowerPoint. `sw`/`sh` son los px del escenario.
 */
export function recortarCaja(
  b: SlideBox,
  nat: { w: number; h: number },
  crop: ImageCrop,
  sw: number,
  sh: number,
): SlideBox {
  const caja = { w: (b.w / 100) * sw, h: (b.h / 100) * sh };
  const { ventana, imagen } = encuadre(nat, caja, recorteDe(b));
  const c = clampCrop(crop);
  // Con la caja volteada, lo que se quita por la izquierda del original sale por la derecha.
  const izq = b.flipH === true ? c.r : c.l;
  const arr = b.flipV === true ? c.b : c.t;
  const antes = recorteDe(b) ?? { t: 0, r: 0, b: 0, l: 0 };
  const izq0 = b.flipH === true ? antes.r : antes.l;
  const arr0 = b.flipV === true ? antes.b : antes.t;
  const w = imagen.w * (1 - c.l - c.r);
  const h = imagen.h * (1 - c.t - c.b);
  // Lo que se mueve el centro va en los ejes de la caja: si está girada, se gira con ella.
  const dx = ventana.x + (izq - izq0) * imagen.w + w / 2 - caja.w / 2;
  const dy = ventana.y + (arr - arr0) * imagen.h + h / 2 - caja.h / 2;
  const g = ((num(b.rot) ?? 0) * Math.PI) / 180;
  const cx = (b.x / 100) * sw + caja.w / 2 + dx * Math.cos(g) - dy * Math.sin(g);
  const cy = (b.y / 100) * sh + caja.h / 2 + dx * Math.sin(g) + dy * Math.cos(g);
  const r3 = (n: number): number => Math.round(n * 1000) / 1000;
  return con(
    {
      ...b,
      x: r3(((cx - w / 2) / sw) * 100),
      y: r3(((cy - h / 2) / sh) * 100),
      w: r3((w / sw) * 100),
      h: r3((h / sh) * 100),
    },
    'crop',
    recorteDe({ crop: c }),
  );
}

/* ---------- Imagen de fondo ---------- */

/** Una imagen incrustada que se puede pintar de fondo: solo mapa de bits y en base64, así
 *  que no hay nada que descargar ni nada que escape de la función `url()` del CSS. */
const IMAGEN_INCRUSTADA = /^data:image\/(?:png|jpeg|webp|gif);base64,[A-Za-z0-9+/]+={0,2}$/;
export const fondoImagen = (s: Pick<Slide, 'bgImage'>): string | undefined =>
  typeof s.bgImage === 'string' && IMAGEN_INCRUSTADA.test(s.bgImage) ? s.bgImage : undefined;

/* ---------- Enlace web ---------- */

const ENLACE_MAX = 2000;

/** El enlace que se puede guardar y abrir, tal como está escrito, o `undefined`. Exige las
 *  barras de una web (`https:algo` no es nada) y no admite caracteres de control. */
export function enlaceWeb(v: unknown): string | undefined {
  if (typeof v !== 'string' || v.length > ENLACE_MAX) return undefined;
  const t = v.trim();
  // eslint-disable-next-line no-control-regex -- se buscan justo esos
  if (/[\s\u0000-\u001f\u007f\\]/.test(t)) return undefined;
  if (!/^(?:https?:\/\/[^/?#]|mailto:[^?])/i.test(t)) return undefined;
  return hrefSeguro(t) === null ? undefined : t;
}

/** Lo que escribe una persona: con esquema, tal cual; una dirección de correo, `mailto:`; un
 *  dominio, `https://`. Cualquier otra cosa, `undefined`. */
export function enlaceEscrito(texto: string): string | undefined {
  const t = texto.trim();
  if (/^[^\s@/:?#]+@[^\s@/:?#]+\.[^\s@/:?#]+$/.test(t)) return enlaceWeb(`mailto:${t}`);
  if (/^[^\s@/:?#]+\.[^\s@/:?#.]{2,}(?::\d+)?(?:[/?#]\S*)?$/.test(t))
    return enlaceWeb(`https://${t}`);
  return enlaceWeb(t);
}

/* ---------- Tiempos ---------- */

export const DUR_MIN = 100;
export const DUR_MAX = 20_000;
export const TRANSICION_MAX = 5000;
export const AVANCE_MAX = 3600;

const ms = (v: unknown, lo: number, hi: number): number | undefined => {
  const n = num(v);
  return n === undefined || n <= 0 ? undefined : Math.round(acotar(n, lo, hi));
};
/** Duración propia de una animación en ms, o `undefined` si lleva la de su efecto. */
export const duracionDe = (a: Pick<SlideAnim, 'dur'>): number | undefined =>
  ms(a.dur, DUR_MIN, DUR_MAX);
/** Retardo de una animación en ms (0 si no lleva). */
export const retardoDe = (a: Pick<SlideAnim, 'delay'>): number => ms(a.delay, 1, DUR_MAX) ?? 0;
/** Duración de la transición en ms, o `undefined` si es la de serie. */
export const transicionMsDe = (s: Pick<Slide, 'transitionMs'>): number | undefined =>
  ms(s.transitionMs, DUR_MIN, TRANSICION_MAX);
/** Segundos ensayados de una diapositiva (décimas), o `undefined` si no tiene. */
export function avanceDe(s: Pick<Slide, 'advance'>): number | undefined {
  const n = num(s.advance);
  return n === undefined || n <= 0 ? undefined : Math.round(acotar(n, 0.1, AVANCE_MAX) * 10) / 10;
}

/* ---------- Igualar tamaño y copiar formato ---------- */

/** Iguala el ancho, el alto o los dos de las cajas `ids` a los de `ref` (la primera que se
 *  eligió). Cada una conserva su esquina superior izquierda. Pura. */
export function igualarTamano(
  boxes: SlideBox[],
  ids: readonly string[],
  ref: string,
  que: 'w' | 'h' | 'wh',
): SlideBox[] {
  const r = boxes.find((b) => b.id === ref);
  if (!r) return boxes;
  const sel = new Set(ids);
  return boxes.map((b) =>
    sel.has(b.id) && b.id !== ref
      ? { ...b, ...(que === 'h' ? {} : { w: r.w }), ...(que === 'w' ? {} : { h: r.h }) }
      : b,
  );
}

/** Lo que copia «Copiar formato»: el aspecto, nunca el contenido, el sitio ni el enlace. */
const ASPECTO = [
  'fill',
  'stroke',
  'strokeWidth',
  'dash',
  'valign',
  'pad',
  'opacity',
  'shadow',
  'tone',
  'glow',
  'soft',
  'reflect',
  'inner',
  'bevel',
] as const;
/** Lo que solo tiene sentido en algunas clases de caja. */
const DE_FORMA = new Set<string>(['fill', 'stroke', 'strokeWidth', 'dash']);
const DE_TEXTO = new Set<string>(['valign', 'pad']);
const DE_IMAGEN = new Set<string>(['tone']);
const DE_OBJETO = new Set<string>(['glow', 'soft', 'reflect', 'inner', 'bevel']);
const esObjeto = (clase: string): boolean => clase === 'image' || clase === 'shape';

export interface FormatoCopiado {
  /** La clase de la caja de la que sale. */
  clase: string;
  /** Sus valores; los que no lleva están a `undefined` y se quitan en el destino. */
  valores: Pick<SlideBox, (typeof ASPECTO)[number]>;
  /** El estilo en línea común del texto (letra, color, alineación), si es de texto. */
  texto?: EstiloDeTexto;
}

/** Estilo del texto de una caja que se puede llevar a otra (slides/formato.ts). */
export interface EstiloDeTexto {
  /** Del bloque: alineación e interlineado. */
  bloque: Record<string, string>;
  /** De los caracteres: color, fuente, tamaño, negrita… */
  letra: Record<string, string>;
}

export function copiarFormato(b: SlideBox): FormatoCopiado {
  return {
    clase: b.kind ?? 'text',
    valores: Object.fromEntries(ASPECTO.map((k) => [k, b[k]])) as FormatoCopiado['valores'],
  };
}

/** Pone el aspecto copiado en una caja. Entre clases distintas solo pasa lo que las dos
 *  tienen: opacidad y sombra, y los efectos entre una imagen y una forma. Pura. */
export function pegarFormato(b: SlideBox, f: FormatoCopiado): SlideBox {
  const clase = b.kind ?? 'text';
  let out = b;
  for (const k of ASPECTO) {
    if (DE_FORMA.has(k) && (clase !== 'shape' || f.clase !== 'shape')) continue;
    if (DE_OBJETO.has(k) && !(esObjeto(clase) && esObjeto(f.clase))) continue;
    if (DE_IMAGEN.has(k) && (clase !== 'image' || f.clase !== 'image')) continue;
    if (DE_TEXTO.has(k) && (clase !== 'text' || f.clase !== 'text')) continue;
    out = con(out, k, f.valores[k]);
  }
  return out;
}

/** Campos del trazo de un conector, saneados: lo que no vale no se guarda. */
export function trazoDeConector(
  o: Record<string, unknown>,
): Pick<SlideConnector, 'strokeWidth' | 'dash'> {
  const n = num(o['strokeWidth']);
  const d = trazoDe(o['dash']);
  return {
    ...(n !== undefined && n > 0 ? { strokeWidth: acotar(n, GROSOR_MIN, GROSOR_MAX) } : {}),
    ...(d ? { dash: d } : {}),
  };
}

/** El aspecto que un marcador de un diseño puede llevar, saneado: lo hereda la diapositiva
 *  que nace de él. */
export function aspectoDeMarcador(
  o: Record<string, unknown>,
): Pick<SlideBox, 'valign' | 'pad' | 'opacity' | 'shadow'> {
  const valign = verticalDe(o['valign']);
  const pad = num(o['pad']);
  const opacity = num(o['opacity']);
  return {
    ...(valign ? { valign } : {}),
    ...(pad === undefined ? {} : { pad: acotar(pad, 0, MARGEN_MAX) }),
    ...(opacity === undefined || opacity >= 1 ? {} : { opacity: acotar(opacity, 0, 1) }),
    ...(o['shadow'] === true ? { shadow: true as const } : {}),
  };
}
