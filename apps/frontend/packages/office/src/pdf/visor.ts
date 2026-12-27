/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que CertiPDF calcula sin pantalla: páginas escritas a mano, el organizador, el
 * rastro de por dónde se ha pasado, el sitio en que se dejó cada documento, los sellos y
 * las frases de la lectura. La nativa hace lo mismo en `visorlogica.go`, y las dos pasan
 * los casos de `apps/fyne/apps/certipdf/testdata/visor.json`.
 */
import { rectEnSVG, type Pagina } from './api';
import { LETRA_MAXIMA, LETRA_MINIMA, PIXELES_POR_PUNTO } from './columna';

/* --- Páginas escritas --------------------------------------------------- */

/** Como `MaxSelectedPages` en Go: «1-999999999» no reserva memoria. */
export const TOPE_DE_PAGINAS = 10_000;

/** «1,3,5-8» en números, en el orden escrito; `null` si algo no es una página que haya. */
export function paginasEscritas(texto: string, total: number): number[] | null {
  const out: number[] = [];
  for (const trozo of texto.split(',').map((x) => x.trim())) {
    if (trozo === '') continue;
    const m = /^(\d+)(?:\s*-\s*(\d+))?$/.exec(trozo);
    if (!m) return null;
    const desde = Number(m[1]);
    const hasta = Number(m[2] ?? m[1]);
    if (Math.min(desde, hasta) < 1 || Math.max(desde, hasta) > total) return null;
    if (out.length + Math.abs(hasta - desde) >= TOPE_DE_PAGINAS) return null;
    const paso = hasta < desde ? -1 : 1;
    for (let p = desde; p !== hasta + paso; p += paso) out.push(p);
  }
  return out.length > 0 ? out : null;
}

/** De las escritas, cuáles: lo que el motor lee tras los dos puntos (`PaginasDe` en Go). */
export const CUALES = ['pares', 'impares', 'apaisadas', 'verticales'] as const;
export type Cuales = (typeof CUALES)[number];

/** «1-20:pares» en dos: lo escrito a mano, y cuáles de ellas (vacío, todas). */
export function partesDePaginas(texto: string): [escritas: string, cuales: string] {
  const en = texto.indexOf(':');
  return en < 0 ? [texto, ''] : [texto.slice(0, en), texto.slice(en + 1).trim()];
}

/**
 * Las páginas de «1-20:pares», o todas si no dice cuáles; `null` si no se entiende, y vacío si
 * ninguna es así. Si hojas son menos que el total (en una acción no se sabe de qué documento
 * será) no se sabe cuáles están apaisadas, y no se quita ninguna.
 */
export function paginasPedidas(
  texto: string,
  total: number,
  hojas: readonly { ancho: number; alto: number }[] = [],
): number[] | null {
  const [escritas, cuales] = partesDePaginas(texto);
  const paginas =
    escritas.trim() === ''
      ? Array.from({ length: total }, (_, i) => i + 1)
      : paginasEscritas(escritas, total);
  if (!paginas || !texto.includes(':')) return paginas;
  const tumbada = (n: number, si: boolean): boolean => {
    const hoja = hojas.length < total ? undefined : hojas[n - 1];
    return !hoja || hoja.ancho > hoja.alto === si;
  };
  switch (cuales as Cuales) {
    case 'pares':
      return paginas.filter((n) => n % 2 === 0);
    case 'impares':
      return paginas.filter((n) => n % 2 === 1);
    case 'apaisadas':
      return paginas.filter((n) => tumbada(n, true));
    case 'verticales':
      return paginas.filter((n) => tumbada(n, false));
    default:
      return null;
  }
}

/** Las páginas seguidas de una a otra, como las lee `paginasEscritas`. */
export const rango = (desde: number, hasta: number): string =>
  hasta > desde ? `${desde}-${hasta}` : `${desde}`;

/** Los números, escritos como los lee `paginasEscritas`: lo seguido, en un rango. */
export function comoRangos(paginas: readonly number[]): string {
  const out: string[] = [];
  for (let i = 0; i < paginas.length;) {
    let j = i;
    while (paginas[j + 1] === paginas[j]! + 1) j++;
    out.push(rango(paginas[i]!, paginas[j]!));
    i = j + 1;
  }
  return out.join(',');
}

/* --- Dividir en varios ficheros ----------------------------------------- */

/** Cada trozo es un fichero que se guarda: más de estos es un error al escribir. */
export const TOPE_DE_TROZOS = 50;

const conTope = (trozos: string[]) =>
  trozos.length > 0 && trozos.length <= TOPE_DE_TROZOS ? trozos : null;

/** Cada `n` páginas, un trozo. */
export function trozosCada(n: number, total: number): string[] | null {
  if (!Number.isInteger(n) || n < 1 || Math.ceil(total / n) > TOPE_DE_TROZOS) return null;
  const out: string[] = [];
  for (let desde = 1; desde <= total; desde += n) {
    out.push(rango(desde, Math.min(desde + n - 1, total)));
  }
  return conTope(out);
}

/** Lo que hay entre comas, cada cosa en su fichero. */
export function trozosEscritos(texto: string, total: number): string[] | null {
  const trozos = texto
    .split(',')
    .map((x) => x.trim())
    .filter((x) => x !== '');
  return trozos.every((x) => paginasEscritas(x, total)) ? conTope(trozos) : null;
}

/**
 * Con qué se distingue el fichero de cada trozo: su número, con ceros para que la carpeta
 * los ordene, y su capítulo. Lo limpia igual quien pone el nombre (`limpiarSufijo`).
 */
export function sufijoDeTrozo(n: number, total: number, titulo: string): string {
  const letras = titulo
    .normalize('NFC')
    .replace(/[^\p{L}\p{N} -]/gu, '')
    .replace(/\s+/g, ' ')
    .trim();
  return Array.from(`${String(n).padStart(String(total).length, '0')} ${letras}`)
    .slice(0, 24)
    .join('')
    .trim();
}

/** Las páginas por hoja que sabe repartir el motor. */
export const PAGINAS_POR_HOJA = [2, 4, 6, 8, 9, 16] as const;

/** Lo que sale en el papel además de la página; vacío, todo (`QueSeImprime` del motor). */
export type QueSeImprime = '' | 'sin-comentarios' | 'solo-pagina';

/** Lo que se dibuja: en pantalla, con los comentarios ocultos, sigue lo marcado para censurar. */
export type QueSeDibuja = QueSeImprime | 'comentarios-ocultos';

export interface ComoSeDibuja {
  anotaciones?: QueSeDibuja;
  /** Los trazos de la página, a un píxel, midan lo que midan y se amplíe lo que se amplíe. */
  lineas?: 'finas';
  /** Cada página como una sola imagen, para imprimirla así. */
  pintada?: '1';
}

/** `x`, `y`, ancho y alto, en píxeles de la ventana. */
export type Recuadro = [number, number, number, number];

/** El que hay entre dos puntos, sin salirse de la ventana. */
export function recuadroEntre(
  ventana: { ancho: number; alto: number },
  a: readonly [number, number],
  b: readonly [number, number],
): Recuadro {
  const dentro = (n: number, largo: number) => Math.min(Math.max(n, 0), largo);
  const [ax, bx] = [dentro(a[0], ventana.ancho), dentro(b[0], ventana.ancho)];
  const [ay, by] = [dentro(a[1], ventana.alto), dentro(b[1], ventana.alto)];
  return [Math.min(ax, bx), Math.min(ay, by), Math.abs(ax - bx), Math.abs(ay - by)];
}

/** El zoom con el que ese recuadro llena la ventana; si no se ha llegado a arrastrar, 0. */
export function zoomDeRecuadro(
  zoom: number,
  ventana: { ancho: number; alto: number },
  [, , ancho, alto]: Recuadro,
): number {
  if (Math.max(ancho, alto) < 4) return 0;
  return Math.min(ZOOM_MAXIMO, zoom * Math.min(ventana.ancho / ancho, ventana.alto / alto));
}

export const PUNTOS_POR_MM = 72 / 25.4;

/** Los papeles que se ofrecen, en puntos y de pie. */
export const PAPELES = {
  a4: [595.28, 841.89],
  a3: [841.89, 1190.55],
  a5: [419.53, 595.28],
  carta: [612, 792],
  legal: [612, 1008],
} as const;
export type Papel = keyof typeof PAPELES;

/** Cuántas hojas pide una página ampliada: `CuadriculaDePoster` del motor. */
export function hojasDePoster(
  ancho: number,
  alto: number,
  escala: number,
  papel: readonly [number, number],
  solape: number,
): number {
  const margenes = 36;
  const cuantas = (mide: number, hoja: number) => {
    const avanza = hoja - margenes - solape;
    return avanza <= 0
      ? Infinity
      : Math.max(1, Math.ceil((mide * escala - solape) / avanza - 1e-6));
  };
  const [a, b] = papel;
  return Math.min(cuantas(ancho, a) * cuantas(alto, b), cuantas(ancho, b) * cuantas(alto, a));
}

/* --- Marca de agua, numeración y encabezados ------------------------------ */

export type Capa = 'marca-agua' | 'fondo' | 'numerar' | 'bates' | 'encabezado' | 'pie';

/** Una de las que el documento ya lleva (`CapaPuesta` en Go). */
export interface CapaPuesta {
  /** La nombra en este fichero: tras guardar, es otra. */
  id: string;
  clase: Capa | 'encabezado-y-pie';
  /** O el nombre del fichero; vacío si es una imagen o un color de otro programa. */
  texto: string;
  /** «1-3,7»; vacío, todas. */
  paginas: string;
  cuantas: number;
  /**
   * Con qué se pidió, sin la operación, que es `clase`. Las de otros programas no lo llevan:
   * se quitan, pero no se cambian.
   */
  campos?: Record<string, string>;
}

const POSICIONES = ['izquierda', 'centro', 'derecha'];

/** Las que se hacen también con una imagen o con la página de otro PDF. */
export const admiteFichero = (op: Capa): boolean => op === 'marca-agua' || op === 'fondo';

/**
 * Dónde puede ir cada una: un encabezado va arriba, un pie abajo y una marca, en diagonal. Lo
 * que sale de un fichero va en el centro, y además donde se quiera.
 */
export function posicionesDeCapa(op: Capa, conFichero = false): string[] {
  const arriba = POSICIONES.map((p) => `superior-${p}`);
  const abajo = POSICIONES.map((p) => `inferior-${p}`);
  if (admiteFichero(op) && !conFichero) return [];
  if (op === 'encabezado') return arriba;
  return op === 'pie' ? abajo : [...arriba, ...abajo];
}

/** Las que cuentan: tienen primer número y cifras. */
export const cuentaLaCapa = (op: Capa): boolean => op === 'numerar' || op === 'bates';

/**
 * Lo elegido que esa capa entiende: lo vacío no se manda y el motor pone lo suyo, y lo de
 * otra capa se queda en el diálogo por si se vuelve a ella.
 */
export function camposDeCapa(
  op: Capa,
  campos: Record<string, string>,
  conFichero = false,
): Record<string, string> {
  const suyos = (k: string) =>
    k === 'desde' || k === 'digitos'
      ? cuentaLaCapa(op)
      : k === 'hoja' || k === 'escala' || k === 'giro'
        ? conFichero
        : k === 'capa'
          ? admiteFichero(op)
          : k !== 'tamano' || !conFichero;
  return Object.fromEntries(
    Object.entries(campos)
      .map(([k, v]) => [k, v.trim()] as const)
      .filter(
        ([k, v]) =>
          v !== '' &&
          suyos(k) &&
          (k !== 'posicion' || posicionesDeCapa(op, conFichero).includes(v)),
      ),
  );
}

/* --- El organizador ------------------------------------------------------ */

/** Una página en la cuadrícula. `id` la distingue de su copia. */
export interface Carta {
  id: number;
  pagina: number;
  /** Lo que se le suma a la rotación que ya tenga: 0, 90, 180 o 270. */
  giro: number;
}

export const cartasDe = (mostradas: number): Carta[] =>
  Array.from({ length: mostradas }, (_, i) => ({ id: i + 1, pagina: i + 1, giro: 0 }));

export const girarCartas = (
  cartas: readonly Carta[],
  cuales: ReadonlySet<number>,
  grados: number,
): Carta[] =>
  cartas.map((c) => (cuales.has(c.id) ? { ...c, giro: (c.giro + grados + 360) % 360 } : c));

export const quitarCartas = (cartas: readonly Carta[], cuales: ReadonlySet<number>): Carta[] =>
  cartas.filter((c) => !cuales.has(c.id));

/** Cada copia, detrás de la suya. */
export function duplicarCartas(cartas: readonly Carta[], cuales: ReadonlySet<number>): Carta[] {
  let id = Math.max(0, ...cartas.map((c) => c.id));
  return cartas.flatMap((c) => (cuales.has(c.id) ? [c, { ...c, id: ++id }] : [c]));
}

/** Las elegidas, juntas y en su orden, delante de la que ahora está en `hasta`. */
export function moverCartas(
  cartas: readonly Carta[],
  cuales: ReadonlySet<number>,
  hasta: number,
): Carta[] {
  const quieta = (c: Carta) => !cuales.has(c.id);
  return [
    ...cartas.slice(0, hasta).filter(quieta),
    ...cartas.filter((c) => cuales.has(c.id)),
    ...cartas.slice(hasta).filter(quieta),
  ];
}

/** Las elegidas en orden inverso, cada una en el sitio de otra: si son dos, se intercambian. */
export function invertirCartas(cartas: readonly Carta[], cuales: ReadonlySet<number>): Carta[] {
  const alReves = cartas.filter((c) => cuales.has(c.id));
  return cartas.map((c) => (cuales.has(c.id) ? alReves.pop()! : c));
}

export const cartasCambiadas = (cartas: readonly Carta[], mostradas: number): boolean =>
  cartas.length !== mostradas || cartas.some((c, i) => c.pagina !== i + 1 || c.giro !== 0);

/**
 * Lo que se pide al motor: `extraer` esas páginas, con un giro por página si hay alguno.
 * Las que la cuadrícula no enseña (un documento larguísimo) van detrás, como estaban.
 */
export function camposDeCartas(
  cartas: readonly Carta[],
  mostradas: number,
  total: number,
): Record<string, string> {
  const resto = Array.from({ length: total - mostradas }, (_, i) => mostradas + 1 + i);
  return {
    op: 'extraer',
    paginas: comoRangos([...cartas.map((c) => c.pagina), ...resto]),
    ...(cartas.some((c) => c.giro !== 0)
      ? { grados: [...cartas.map((c) => c.giro), ...resto.map(() => 0)].join(',') }
      : {}),
  };
}

/* --- Volver a donde estabas ---------------------------------------------- */

export interface Rastro {
  atras: readonly number[];
  adelante: readonly number[];
}

export const SIN_RASTRO: Rastro = { atras: [], adelante: [] };

/** Un salto se apunta; pasar a la de al lado, no: el rastro serían todas las páginas. */
export function saltar(r: Rastro, desde: number, hacia: number): Rastro {
  if (Math.abs(hacia - desde) <= 1) return r;
  return { atras: [...r.atras, desde].slice(-50), adelante: [] };
}

/** Un paso atrás o adelante desde `actual`: a qué página, y el rastro que queda. */
export function seguirRastro(
  r: Rastro,
  actual: number,
  haciaAtras: boolean,
): { pagina: number; rastro: Rastro } | null {
  const de = haciaAtras ? r.atras : r.adelante;
  const pagina = de.at(-1);
  if (pagina === undefined) return null;
  return {
    pagina,
    rastro: haciaAtras
      ? { atras: de.slice(0, -1), adelante: [...r.adelante, actual] }
      : { atras: [...r.atras, actual], adelante: de.slice(0, -1) },
  };
}

/* --- Seguir donde se dejó ------------------------------------------------ */

/** `contenido`: al ancho de lo que tiene la página, sin sus márgenes. */
export type Ajuste = 'ancho' | 'pagina' | 'contenido' | 'libre';

/** El zoom va en píxeles por punto; al 100 %, los que tiene un punto a tamaño real. */
export const porCiento = (zoom: number): number => Math.round((zoom / PIXELES_POR_PUNTO) * 100);
export const zoomDe = (porCiento: number): number => (porCiento / 100) * PIXELES_POR_PUNTO;

/** Una ventana puede quedar más estrecha que su margen. */
export const ZOOM_MINIMO = 0.15;
export const ZOOM_MAXIMO = zoomDe(6400);
/** Lo que se acerca o se aleja de una vez. */
export const PASO_DE_ZOOM = zoomDe(10);
export const acotarZoom = (z: number): number => Math.min(ZOOM_MAXIMO, Math.max(ZOOM_MINIMO, z));
/** Los que se ofrecen, en tanto por ciento. */
export const ZOOMS = [50, 75, 100, 125, 150, 200, 400, 800, 1600, 3200, 6400] as const;

export interface Sitio {
  documento: string;
  pagina: number;
  ajuste: Ajuste;
  /** Solo cuenta con el ajuste libre. */
  zoom: number;
  /** Se leía en una columna, con la letra de ese tamaño. */
  columna?: boolean;
  letra?: number;
}

const TOPE_DE_SITIOS = 100;

/** El último, delante. Por el principio y a lo ancho es como se abre: no se apunta. */
export function recordarSitio(lista: readonly Sitio[], s: Sitio): Sitio[] {
  const resto = lista.filter((x) => x.documento !== s.documento);
  const deSerie = s.pagina <= 1 && s.ajuste === 'ancho' && !s.columna;
  return (deSerie ? resto : [s, ...resto]).slice(0, TOPE_DE_SITIOS);
}

/** Lo guardado, si se deja leer: lo escribió esta app, pero quizá otra versión. */
export function leerSitios(v: unknown): Sitio[] {
  if (!Array.isArray(v)) return [];
  return v.filter(
    (x: Partial<Sitio> | null): x is Sitio =>
      typeof x?.documento === 'string' &&
      Number.isInteger(x.pagina) &&
      ['ancho', 'pagina', 'contenido', 'libre'].includes(x.ajuste ?? '') &&
      typeof x.zoom === 'number' &&
      x.zoom >= ZOOM_MINIMO &&
      x.zoom <= ZOOM_MAXIMO &&
      (!x.columna ||
        (typeof x.letra === 'number' && x.letra >= LETRA_MINIMA && x.letra <= LETRA_MAXIMA)),
  );
}

/** A cuánto baja sola la página, en píxeles por segundo. */
export const VELOCIDADES_DE_BAJADA = [12, 24, 40, 64, 100] as const;

/* --- Leer en voz alta ----------------------------------------------------- */

/**
 * El texto, en trozos que se dicen de una vez. Pausar es callar y seguir es repetir el
 * trozo: la voz de un sistema no sabe pararse a medias, y la de Chromium se corta sola
 * en los textos largos.
 */
export function frasesDe(texto: string): string[] {
  const out: string[] = [];
  let frase = '';
  for (const palabra of texto.split(/\s+/)) {
    if (palabra === '') continue;
    frase = frase === '' ? palabra : `${frase} ${palabra}`;
    const largo = Array.from(frase).length;
    if (largo >= 240 || (largo >= 80 && /[.!?…:;]$/.test(palabra))) {
      out.push(frase);
      frase = '';
    }
  }
  if (frase !== '') out.push(frase);
  return out;
}

export const VELOCIDADES_DE_VOZ = [0.75, 1, 1.25, 1.5, 2] as const;

/* --- Sellos --------------------------------------------------------------- */

export const TOPE_DE_SELLOS = 12;
export const LARGO_DE_SELLO = 160;
const RENGLONES_DE_SELLO = 5;

/** Uno propio, tal y como se guarda: con qué se pone y lo que se pregunta al ponerlo. */
export interface SelloPropio {
  /** Lo que va entre corchetes se pregunta cada vez. En uno que es una imagen, su nombre. */
  texto: string;
  /** Como `data:`, ya reducida. */
  imagen?: string;
  fecha?: boolean;
  hora?: boolean;
  nombre?: boolean;
}

/** Lo que se pone: su texto ya compuesto o, si es una imagen, ella y su nombre. */
export type SelloPuesto = Pick<SelloPropio, 'texto' | 'imagen'>;

/** Lo que ocupa como mucho la imagen de un sello, para que quepan todos en lo que guarda un navegador. */
export const IMAGEN_DE_SELLO = { maxLado: 1200, maxBytes: 280 * 1024 };

/** Los guardados; de antes eran solo su texto. */
export const sellosGuardados = (v: unknown): SelloPropio[] =>
  (Array.isArray(v) ? (v as unknown[]) : [])
    .map((x) => (typeof x === 'string' ? { texto: x } : (x as SelloPropio | null)))
    .filter((x): x is SelloPropio => typeof x?.texto === 'string' && x.texto !== '')
    .filter((x) => x.imagen === undefined || /^data:image\/(png|jpeg);base64,/.test(x.imagen));

/** Uno con letras y otro que es una imagen pueden llamarse igual. */
export const mismoSello = (a: SelloPropio, b: SelloPropio): boolean =>
  a.texto === b.texto && !a.imagen === !b.imagen;

/** Sin renglones vacíos ni espacios de más. */
export const renglonesDeSello = (texto: string): string =>
  Array.from(
    texto
      .split('\n')
      .map((x) => x.trim().replace(/\s+/g, ' '))
      .filter((x) => x !== '')
      .slice(0, RENGLONES_DE_SELLO)
      .join('\n'),
  )
    .slice(0, LARGO_DE_SELLO)
    .join('')
    .trim();

/** El sello nuevo, delante de los que ya había. */
export function guardarSello(lista: readonly SelloPropio[], nuevo: SelloPropio): SelloPropio[] {
  const texto = renglonesDeSello(nuevo.texto);
  if (texto === '') return [...lista];
  const este = { ...nuevo, texto };
  return [este, ...lista.filter((s) => !mismoSello(s, este))].slice(0, TOPE_DE_SELLOS);
}

const HUECO = /\[([^[\]\n]*[^[\]\s][^[\]\n]*)\]/g;

/** Lo que pregunta un sello, una vez cada cosa: «N.º de entrada» en «Recibido [N.º de entrada]». */
export const huecosDeSello = (texto: string): string[] => [
  ...new Set(Array.from(renglonesDeSello(texto).matchAll(HUECO), (m) => m[1]!.trim())),
];

/** Lo que se escribe en el PDF: los huecos contestados y, debajo, el nombre y la fecha. */
export const textoDeSello = (
  texto: string,
  datos: ReadonlyMap<string, string>,
  ...debajo: string[]
): string =>
  [
    renglonesDeSello(texto).replace(
      HUECO,
      (todo, hueco: string) => (datos.get(hueco.trim()) ?? '').trim().replace(/\s+/g, ' ') || todo,
    ),
    debajo.filter((x) => x !== '').join(' · '),
  ]
    .filter((x) => x !== '')
    .join('\n');

/* --- Las imágenes de una página --------------------------------------------- */

export interface ImagenDePagina {
  tipo: 'png' | 'jpeg';
  /** En base64, como viene en el dibujo. */
  datos: string;
}

/**
 * Las que lleva dentro el dibujo de una página, sin repetir. No cuenta la página que el
 * motor manda pintada entera (`data-mapa`, ver `mapa.ts`): eso no es una foto del documento.
 */
export function imagenesDelSvg(svg: string): ImagenDePagina[] {
  const out = new Map<string, ImagenDePagina>();
  for (const [etiqueta] of svg.matchAll(/<image\b[^>]*>/g)) {
    if (etiqueta.includes('data-mapa=')) continue;
    const m = /href="data:image\/(png|jpeg);base64,([A-Za-z0-9+/=]+)"/.exec(etiqueta);
    if (m) out.set(m[2]!, { tipo: m[1] as ImagenDePagina['tipo'], datos: m[2]! });
  }
  return [...out.values()];
}

/* --- Recortar -------------------------------------------------------------- */

/** Como `MaxPaginasSinMargenes` en Go: buscar lo blanco de más no cabe en el plazo. */
export const TOPE_SIN_MARGENES = 100;

/**
 * Lo que hay que quitar por cada lado de la página, como se ve, para quedarse con `zona`:
 * «izq,abajo,der,arriba».
 */
export function margenesDe(pagina: Pagina, zona: [number, number, number, number]): string {
  const { x, y, ancho, alto } = rectEnSVG(pagina, zona);
  return [x, pagina.alto - y - alto, pagina.ancho - x - ancho, y]
    .map((lado) => Math.round(Math.max(0, lado) * 10) / 10)
    .join(',');
}

/* --- Buscar ----------------------------------------------------------------- */

/** El primero desde la página que se mira (la suya es desde 0), o el primero de todos. */
export const primerHallazgo = (
  hallazgos: readonly { pagina: number }[],
  paginaActual: number,
): number =>
  Math.max(
    0,
    hallazgos.findIndex((h) => h.pagina + 1 >= paginaActual),
  );

/** Con qué papel se lee. */
export type ModoDeLectura = 'normal' | 'sepia' | 'noche';

/**
 * Un color del documento («#rrggbb») como se ve sobre ese papel, para lo que se escribe
 * encima del dibujo: el del dibujo lo tiñe su filtro. En Fyne, `papel.tenir`.
 */
export function enPapel(color: string, papel: ModoDeLectura): string {
  if (papel === 'normal') return color;
  const c = [1, 3, 5].map((i) => Number.parseInt(color.slice(i, i + 2), 16));
  const hex = (v: number[]) =>
    `#${v
      .map((x) =>
        Math.trunc(Math.min(Math.max(x, 0), 255))
          .toString(16)
          .padStart(2, '0'),
      )
      .join('')}`;
  if (papel === 'sepia') return hex(c.map((v, i) => (v * [0xf4, 0xec, 0xd8][i]! + 127) / 255));
  // `invert(.9) hue-rotate(180deg)`, el filtro del dibujo.
  const [r, g, b] = c.map((v) => Math.trunc((2300 - 8 * v) / 10)) as [number, number, number];
  return hex([
    -0.574 * r + 1.43 * g + 0.144 * b + 0.5,
    0.426 * r + 0.43 * g + 0.144 * b + 0.5,
    0.426 * r + 1.43 * g - 0.856 * b + 0.5,
  ]);
}
