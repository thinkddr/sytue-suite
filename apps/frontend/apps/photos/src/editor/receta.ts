/**
 * La RECETA de edición, en el navegador — el mismo contrato que
 * services/syphotos/internal/domain/receta.go, calcado a propósito.
 *
 * DOS IMPLEMENTACIONES, UN CONTRATO. El navegador previsualiza sobre una copia
 * reducida para responder al instante; el servidor exporta aplicando la misma
 * receta al original. Si las dos interpretan un paso de forma distinta, lo que
 * se descarga no es lo que se vio: el peor fallo posible en un editor. Por eso
 * aquí no hay «lo que haga la librería»: son los mismos tipos, los mismos
 * rangos y la misma huella, y hay tests de paridad con vectores generados por
 * el propio Go.
 *
 * LA HUELLA NOMBRA LAS DERIVADAS. `huella()` tiene que dar exactamente lo que da
 * `Receta.Huella()` en Go —misma serialización canónica, mismo redondeo, mismo
 * hash, mismos doce hexadecimales— o el cliente pediría un fichero que el
 * servidor guardó con otro nombre.
 */
import {
  cadena,
  COLOR,
  conControl,
  curva,
  efectoCanonico,
  estadoCanonico,
  etiquetaMala,
  fusionCanonica,
  letrero,
  limites,
  MAX_EFECTOS,
  EN_EL_MARCO,
  MAX_ESTADOS,
  MAX_NIVELES,
  MAX_PARTES,
  numerosDe,
  objeto,
  paramsDe,
  primero,
  validaEfecto,
  validaEstado,
  validaFusion,
  validaParadas,
  validaParams,
  varios,
  type Efecto,
  type Estado,
  type Fusion,
  type Limites,
} from './compuestas.js';
import { validaArchivo, type Captura, type Historia } from './archivo.js';
import { ayudasCanonicas, validaAyudas, type Ayudas } from './ayudas.js';
import { DE_LIENZO_MAS, RANGOS_DE_LIENZO, validaLienzo } from './lienzo.js';
import { conFormula, DE_MAS, RANGOS_DE_FILTROS, validaPuntos } from './filtros-de-go.js';
import { conTodo, DE_IMAGEN, enTodas, RANGOS_DE_OTRAS, validaFoto, validaFotos } from './otras.js';
import {
  costeDe,
  DE_TRAZO,
  puntaCanonica,
  trazoCanonico,
  validaPintura,
  validaPuntas as validaPuntasDePincel,
  validaTrazo,
  type MasDeUnTrazo,
  type Punta,
} from './pintura.js';
import { DE_FORMA_MAS, validaForma } from './deformar.js';
import {
  curvaCanonica,
  deTrazado,
  esCompuesta,
  MAX_NUDOS_DE_CURVA,
  nudosDe,
  RANGOS_DE_TRAZADO,
  validaTrazado,
  type Curva,
} from './trazado.js';
import {
  DE_CAPA_MAS,
  DE_RETOQUE_MAS,
  esContenedor,
  RANGOS_DE_RETOQUE,
  RETOQUE,
  validaPincel,
} from './retoques.js';
import {
  honduraDe,
  MAX_HONDO_MASCARA,
  RANGOS_DE_SELECCION,
  validaSelecciones,
  validaSuSitio,
  type Seleccion,
} from './selecciones.js';
export { MAX_NIVELES, MAX_PUNTOS_CURVA } from './compuestas.js';

export const VERSION_RECETA = 1;

/** Los tipos de paso; qué hace cada uno, en `model/receta.go`, en el mismo orden. */
export type TipoPaso = keyof typeof RANGOS;

/**
 * Una pasada del pincel. Con radio cero es una ZONA, lo de dentro de la línea que cierran sus
 * puntos: así un lazo y un pincel son la misma máscara.
 */
export interface Trazo extends MasDeUnTrazo {
  radio: number;
  dureza: number;
  borrar?: boolean;
  /** Por parejas x, y, en 0..1 de la foto de partida. Por dónde pasa lo dice `camino`. */
  puntos?: readonly number[];
}

export type TipoMascara = keyof typeof RANGOS_MASCARA;

/**
 * Dónde se nota una capa, en coordenadas de la foto de PARTIDA: recortar o girar después no
 * la mueve de lo que tapaba.
 */
export interface Mascara {
  tipo: TipoMascara;
  params?: Record<string, number>;
  /** Solo el pincel, con las puntas de los que no sean redondos sin más. */
  trazos?: readonly Trazo[];
  puntas?: readonly Punta[];
  invertida?: boolean;
  /** Una curva de lo que sale a lo que tapa. */
  puntos?: readonly number[];
  /** Las de una compuesta; `op` es cómo se junta cada una con las de antes. */
  partes?: readonly Mascara[];
  op?: Operacion;
  oculta?: boolean;
  /** La capa de una silueta. */
  pasos?: readonly Paso[];
  /** La mueve, gira o estira entera, como se pone una foto encima: `x`, `y`, `ancho`… */
  sitio?: Record<string, number>;
}

/** Entre las partes de una máscara compuesta, además de sumar, que es no ponerla. */
export const OPERACIONES = ['restar', 'cortar', 'xor'] as const;
/** Estas no la juntan con las de antes: la cambian donde caen. */
export const RETOQUES_DE_MASCARA = ['afinar', 'difuminar'] as const;
export type Operacion = (typeof OPERACIONES | typeof RETOQUES_DE_MASCARA)[number];

/** Los modos de fusión, además del normal, que es no ponerlo. */
export const MEZCLAS = [
  'multiplicar',
  'trama',
  'superponer',
  'luzsuave',
  'luzfuerte',
  'luzlineal',
  'sobreexponer',
  'subexponer',
  'oscurecer',
  'aclarar',
  'diferencia',
  'exclusion',
  'sumar',
  'restar',
  'tono',
  'saturacion',
  'color',
  'luminosidad',
  'quemalineal',
  'colormasoscuro',
  'colormasclaro',
  'luzviva',
  'luzfocal',
  'mezcladura',
  'dividir',
  'media',
  'negacion',
  'reflejo',
  'brillo',
  'contranegado',
  // Quita lo de debajo, tanto como tape la capa.
  'borrar',
] as const;
export type Mezcla = (typeof MEZCLAS)[number];

export interface Paso {
  tipo: TipoPaso;
  /** Todos los de `RANGOS` y, si acaso, alguno de `opcionalesDe`. */
  params?: Record<string, number>;
  /** Solo el espejo: «h» o «v». */
  eje?: 'h' | 'v';
  /** Los de una curva, por parejas x, y, o los números de un filtro (`NUMEROS_DE_PASO`). */
  puntos?: readonly number[];
  /** Lo que escribe un texto, o la fórmula de un filtro que la lleva. */
  texto?: string;
  /**
   * La de color de un LUT, en base64: `LADO_TABLA`³ colores de tres bytes, con el rojo
   * cambiando primero, que es el orden de un fichero .cube.
   */
  tabla?: string;
  /** «normal» solo se le pone a un grupo: aislado, pero sin más fusión que tapar. */
  mezcla?: Mezcla | 'normal';
  mascara?: Mascara;
  oculto?: boolean;

  /** Las capas de dentro de un grupo, o lo que hace una de retoque. */
  pasos?: Paso[];
  /** Solo se ve donde hay algo en la primera de debajo que no se recorta. */
  recorta?: boolean;
  efectos?: readonly Efecto[];
  fusion?: Fusion;
  /** Los colores de un degradado: sitio, rojo, verde, azul y opacidad de cada uno. */
  paradas?: readonly number[];

  // Lo que no cambia ni un píxel.
  nombre?: string;
  /** De qué color va marcada, de 1 a 7. */
  etiqueta?: number;
  bloqueo?: boolean;
  /** Lo que se mueve no se pega a ella. */
  siniman?: boolean;
  /** El de las que cambian a la vez, menos en lo que dice `propios`. */
  enlace?: string;
  propios?: readonly string[];
  /** Por cada estado guardado, si en él se ve. */
  vistas?: Record<string, boolean>;

  /** Otra de la galería, y lo que llevaba hecho al ponerla (`otras.ts`). */
  foto?: string;
  edicion?: Paso[];

  /** Los de una capa de pintura (`pintura.ts`). */
  trazos?: readonly Trazo[];
  puntas?: readonly Punta[];

  // De una forma (`trazado.ts`).
  figura?: string;
  curvas?: readonly Curva[];
  /** Los colores del degradado de su línea. */
  paradaslinea?: readonly number[];
}

export interface Receta {
  version: number;
  pasos: Paso[];
  estados?: readonly Estado[];
  selecciones?: readonly Seleccion[];
  ayudas?: Ayudas;
  // Lo que no es cómo se ve la foto, y no cuenta para la huella (`archivo.ts`).
  capturas?: readonly Captura[];
  historia?: Historia;
}

const BIPOLAR = { valor: [-1, 1] } as const;

/** Rangos admitidos por parámetro, idénticos a `rangos` en Go. */
export const RANGOS = limites({
  // Geometría.
  recorte: { x: [0, 1], y: [0, 1], ancho: [0, 1], alto: [0, 1] },
  giro: { grados: [0, 270] },
  espejo: {},
  enderezar: { grados: [-45, 45] },
  perspectiva: { vertical: [-1, 1], horizontal: [-1, 1] },
  ...RANGOS_DE_LIENZO,
  // Retoque.
  clonar: { dx: [-1, 1], dy: [-1, 1] },
  corregir: { dx: [-1, 1], dy: [-1, 1] },
  ojosrojos: { x: [0, 1], y: [0, 1], radio: [0.001, 0.25] },
  lente: { distorsion: [-1, 1], rojocian: [-1, 1], azulamarillo: [-1, 1], esquinas: [-1, 1] },
  // Luz y color.
  exposicion: { valor: [-5, 5] },
  contraste: BIPOLAR,
  luces: BIPOLAR,
  sombras: BIPOLAR,
  blancos: BIPOLAR,
  negros: BIPOLAR,
  temperatura: BIPOLAR,
  tinte: BIPOLAR,
  intensidad: BIPOLAR,
  saturacion: BIPOLAR,
  niveles: {
    canal: [0, 3],
    negro: [0, 1],
    blanco: [0, 1],
    gamma: [0.1, 10],
    salidanegro: [0, 1],
    salidablanco: [0, 1],
  },
  curvas: { canal: [0, 3] },
  tsl: { banda: [0, 6], tono: [-180, 180], saturacion: [-1, 1], luminosidad: [-1, 1] },
  equilibrio: { rango: [0, 2], rojo: [-1, 1], verde: [-1, 1], azul: [-1, 1] },
  byn: { rojo: [-2, 3], verde: [-2, 3], azul: [-2, 3] },
  mezclador: {
    canal: [1, 3],
    rojo: [-2, 2],
    verde: [-2, 2],
    azul: [-2, 2],
    constante: [-1, 1],
  },
  degradado: {
    r0: [0, 1],
    g0: [0, 1],
    b0: [0, 1],
    r1: [0, 1],
    g1: [0, 1],
    b1: [0, 1],
    r2: [0, 1],
    g2: [0, 1],
    b2: [0, 1],
  },
  virado: {
    tonosombras: [0, 360],
    satsombras: [0, 1],
    tonoluces: [0, 360],
    satluces: [0, 1],
    balance: [-1, 1],
  },
  filtro: { ...COLOR, densidad: [0, 1] },
  invertir: {},
  posterizar: { niveles: [2, 64] },
  umbral: { valor: [0, 1] },
  vineta: { valor: [-1, 1], radio: [0, 1], suavidad: [0, 1] },
  grano: { valor: [0, 1], tamanyo: [1, 8] },
  colorselectivo: {
    gama: [0, 8],
    cian: [-1, 1],
    magenta: [-1, 1],
    amarillo: [-1, 1],
    negro: [-1, 1],
  },
  lut: {},
  semitono: { tamanyo: [0.002, 0.1], angulo: [-180, 180], suavidad: [0, 1] },
  // Los que miran alrededor; los radios, en fracción del lado largo.
  claridad: BIPOLAR,
  textura: BIPOLAR,
  neblina: BIPOLAR,
  ruido: { valor: [0, 1] },
  nitidez: { cantidad: [0, 5], radio: [0, 0.02], umbral: [0, 1] },
  desenfoque: { radio: [0, 0.1] },
  movimiento: { radio: [0, 0.1], angulo: [-180, 180] },
  pasoalto: { radio: [0, 0.1] },
  resplandor: { cantidad: [0, 1], radio: [0, 0.1], umbral: [0, 1] },
  pixelar: { tamanyo: [0.001, 0.2] },
  desenfoquelente: { radio: [0, 0.1], brillo: [0, 1] },
  desenfoqueradial: { modo: [0, 1], cantidad: [0, 1], x: EN_EL_MARCO, y: EN_EL_MARCO },
  relieve: { radio: [0, 0.02], angulo: [-180, 180], cantidad: [0, 5] },
  bordes: { radio: [0, 0.02], cantidad: [0, 5] },
  deformar: { modo: [0, 2], x: EN_EL_MARCO, y: EN_EL_MARCO, radio: [0.001, 2], cantidad: [-1, 1] },
  halos: { cantidad: [0, 1], tono: [0, 360], amplitud: [1, 180] },
  // Lo que se pone encima, en fracción del marco ya recortado y girado.
  relleno: COLOR,
  rampa: {
    modo: [0, 3],
    angulo: [-180, 180],
    inicio: [0, 1],
    fin: [0, 1],
    r0: [0, 1],
    g0: [0, 1],
    b0: [0, 1],
    o0: [0, 1],
    r1: [0, 1],
    g1: [0, 1],
    b1: [0, 1],
    o1: [0, 1],
  },
  forma: {
    ...COLOR,
    figura: [0, 3],
    x: EN_EL_MARCO,
    y: EN_EL_MARCO,
    ancho: [-40, 40],
    alto: [-40, 40],
    grosor: [0, 4],
  },
  texto: {
    ...COLOR,
    x: EN_EL_MARCO,
    y: EN_EL_MARCO,
    tamanyo: [0.0001, 20],
    fuente: [0, 2],
    angulo: [-180, 180],
  },
  grupo: {},
  pintura: {},
  antes: {},
  ...RANGOS_DE_FILTROS,
  ...RANGOS_DE_OTRAS,
  ...RANGOS_DE_RETOQUE,
  ...RANGOS_DE_TRAZADO,
});

export const RANGOS_MASCARA = limites({
  lineal: { x0: [-1, 2], y0: [-1, 2], x1: [-1, 2], y1: [-1, 2] },
  radial: {
    x: [-1, 2],
    y: [-1, 2],
    rx: [0.001, 2],
    ry: [0.001, 2],
    angulo: [-180, 180],
    difuminado: [0, 1],
  },
  luces: { min: [0, 1], max: [0, 1], suavidad: [0, 1] },
  color: { tono: [0, 360], amplitud: [1, 180], suavidad: [0, 1] },
  pincel: {},
  /**
   * Lo que brilla un canal: 0 la luminancia, 1 el rojo, 2 el verde, 3 el azul, 4 la opacidad, del
   * 5 al 8 las tintas y del 9 al 11 los de Lab.
   */
  canal: { canal: [0, 11] },
  /** El detalle de entre dos tamaños. */
  banda: { fino: [0, 0.05], grueso: [0, 0.1], cantidad: [0, 20] },
  compuesta: {},
  ...RANGOS_DE_SELECCION,
});

const OPACIDAD: Limites = { opacidad: [0, 1] };
/** `interior`: la opacidad de lo suyo, sin sus efectos. `canales`: 1 rojo, 2 verde y 4 azul. */
const DE_CAPA: Limites = { ...OPACIDAD, interior: [0, 1], canales: [1, 7] };
const DE_RAMPA: Limites = {
  ...DE_CAPA,
  dx: EN_EL_MARCO,
  dy: EN_EL_MARCO,
  escala: [0.002, 200],
  escalay: [0.002, 200],
};

/**
 * El contorno y la sombra de una forma o un texto. Las distancias, en fracción del lado largo
 * del marco.
 */
export const EFECTOS: Limites = {
  borde: [0, 1],
  rb: [0, 1],
  gb: [0, 1],
  bb: [0, 1],
  sombra: [0, 1],
  sombraradio: [0, 2],
  sombradistancia: [0, 4],
  sombraangulo: [-180, 180],
  rs: [0, 1],
  gs: [0, 1],
  bs: [0, 1],
};

/** Los que un paso puede llevar o no; el que falta vale 0, menos la opacidad, que vale 1. */
export function opcionalesDe(p: Paso): Limites {
  if (esDeGeometria(p)) return DE_LIENZO_MAS[p.tipo] ?? {};
  if (esDeRetoque(p)) return { ...OPACIDAD, ...DE_RETOQUE_MAS[p.tipo] };
  if (p.tipo === 'forma' || p.tipo === 'texto') return { ...DE_CAPA, ...EFECTOS };
  if (p.tipo === 'imagen') return { ...DE_CAPA, ...DE_IMAGEN };
  if (p.tipo === 'trazado') return { ...DE_CAPA, ...deTrazado(p.figura) };
  return p.tipo === 'rampa'
    ? DE_RAMPA
    : { ...DE_CAPA, ...DE_MAS[p.tipo], ...DE_FORMA_MAS[p.tipo], ...DE_CAPA_MAS[p.tipo] };
}

/** Difuminado: cuánto se deshace el borde de todo lo pintado. */
const OPCIONALES_DE_PINCEL: Limites = { difuminado: [0, 1] };

/** Lo que se le hace a cualquiera, en este orden; qué es cada una, en `model/compuestas.go`. */
export const OPCIONALES_DE_MASCARA: Limites = {
  crecer: [-1, 1],
  redondo: [0, 1],
  contorno: [0, 1],
  alineacion: [0, 2],
  alisado: [0, 1],
  suavizado: [0, 1],
  refinado: [0, 1],
  rampa: [-1, 1],
  densidad: [0, 1],
  alcance: [0, 1],
  original: [0, 1],
};

/** De la receta ENTERA: en la bóveda una receta es un registro de 40 KB. */
export const MAX_PUNTOS_PINCEL = 2000;
export const MAX_TEXTO = 500;
/** Lo que se teclea en un campo, como se puede guardar: vacío no, se queda un espacio. */
export const textoGuardable = (tecleado: string): string =>
  tecleado.replaceAll(/[^\P{Cc}\n]/gu, '') || ' ';
export const LADO_TABLA = 17;
/** Lo que descuenta un LUT de los puntos del pincel, que es lo que ocupa. */
export const PUNTOS_DE_TABLA = 1000;

const GEOMETRIA: readonly TipoPaso[] = [
  'recorte',
  'giro',
  'espejo',
  'enderezar',
  'perspectiva',
  'tamanyo',
  'lienzo',
];

/** Mueve píxeles de sitio en vez de cambiar su color. */
export const esDeGeometria = (p: Paso): boolean => GEOMETRIA.includes(p.tipo);
/** Arregla un trozo de la foto de partida. */
export const esDeRetoque = (p: Paso): boolean => RETOQUE.includes(p.tipo);
/** Una capa: ni geometría ni retoque. */
export const esCapa = (p: Paso): boolean => !esDeGeometria(p) && !esDeRetoque(p);

const CONTENIDO: readonly TipoPaso[] = [
  'relleno',
  'rampa',
  'forma',
  'texto',
  'grupo',
  'nubes',
  'imagen',
  'copia',
  'pintura',
  'antes',
  'trazado',
];
/** Pone algo encima, con su silueta, en vez de cambiar lo que hay. */
export const esContenido = (p: Paso): boolean => CONTENIDO.includes(p.tipo);

/** La receta sin sus capas: la foto recortada, girada y retocada. */
export const sinCapas = (r: Receta): Receta => ({
  ...r,
  pasos: r.pasos.filter((p) => !esCapa(p)),
});

/** Solo lo que mueve la foto entera. */
export const soloGeometria = (r: Receta): Receta => ({
  version: r.version,
  pasos: r.pasos.filter(esDeGeometria),
});

/** Solo el retoque de la foto, y el que se ve. */
export const soloRetoque = (r: Receta): Receta => ({
  version: r.version,
  pasos: r.pasos.filter((p) => esDeRetoque(p) && !p.oculto),
});

/** Todas, también las de dentro de los grupos. */
export const conLasDeDentro = (pasos: readonly Paso[]): Paso[] =>
  pasos.flatMap((p) => (p.pasos ? [p, ...conLasDeDentro(p.pasos)] : [p]));

/** Los trazos de una máscara y los de sus partes. */
export const trazosDe = (k: Mascara | undefined): readonly Trazo[] =>
  k ? [...(k.trazos ?? []), ...(k.partes ?? []).flatMap(trazosDe)] : [];

export const opacidadDe = (p: Paso): number => p.params?.opacidad ?? 1;

/** Lo que ocupa lo pintado en una máscara, en puntos de pincel. */
const costeDeMascara = (k: Mascara | undefined): number =>
  k ? (k.partes ?? []).reduce((n, x) => n + costeDeMascara(x), costeDe(k.trazos, k.puntas)) : 0;

/**
 * Los puntos de pincel que gasta, de `MAX_PUNTOS_PINCEL`, también dentro de las otras fotos. Un
 * LUT cuenta como mil, y lo que lleva una punta, por lo que ocupa (`pintura.ts`).
 */
export const puntosDePincel = (r: Receta): number =>
  conTodo(enTodas(r)).reduce(
    (n, p) =>
      n + costeDeMascara(p.mascara) + costeDe(p.trazos, p.puntas) + (p.tabla ? PUNTOS_DE_TABLA : 0),
    0,
  );

/** ¿Es lo de dentro de una línea cerrada, y no una pincelada? */
export const esZona = (t: Trazo): boolean => t.radio === 0;

/** Los colores de la tabla de un LUT, tres bytes cada uno; `null` si no se entiende. */
export function coloresDe(p: Paso): Uint8Array | null {
  try {
    const s = atob(p.tabla ?? '');
    // Volver a escribirla: la misma tabla escrita de dos maneras serían dos huellas.
    if (s.length !== 3 * LADO_TABLA ** 3 || btoa(s) !== p.tabla) return null;
    return Uint8Array.from(s, (c) => c.charCodeAt(0));
  } catch {
    return null;
  }
}

export const MAX_PASOS = 256;

export function recetaVacia(): Receta {
  return { version: VERSION_RECETA, pasos: [] };
}

/** `parte`: es una de las de una compuesta. */
function validaMascara(k: Mascara, opcionales: Limites, parte = false): string | null {
  const esperados = RANGOS_MASCARA[k.tipo] as Limites | undefined;
  if (!esperados) return `máscara desconocida «${k.tipo}»`;
  const mal =
    validaParams(`máscara ${k.tipo}`, k.params ?? {}, esperados, opcionales) ??
    (k.tipo !== 'pincel' && (k.trazos?.length || k.puntas?.length)
      ? 'solo el pincel lleva trazos'
      : null) ??
    validaPuntasDePincel(k.puntas, MEZCLAS) ??
    primero(k.trazos ?? [], (t) => validaTrazo(t, DE_TRAZO, k.puntas?.length ?? 0, MEZCLAS)) ??
    curva('la curva de una máscara', k.puntos);
  if (mal) return mal;
  if (!parte && (k.op || k.oculta)) return 'la operación es entre las partes de una compuesta';
  if (k.op && ![...OPERACIONES, ...RETOQUES_DE_MASCARA].includes(k.op)) {
    return `operación de máscara «${k.op}»`;
  }
  if (!parte && honduraDe(k) > MAX_HONDO_MASCARA) {
    return `más de ${MAX_HONDO_MASCARA} máscaras, una dentro de otra`;
  }
  const suyo = validaSuSitio(k, esContenido, validaPaso);
  if (suyo) return suyo;
  if (k.tipo !== 'compuesta') return k.partes ? 'solo la compuesta lleva partes' : null;
  if ((k.partes?.length ?? 0) > MAX_PARTES) return `hasta ${MAX_PARTES} partes`;
  return primero(k.partes ?? [], (x) => validaMascara(x, opcionalesDeMascara(x.tipo), true));
}

export const opcionalesDeMascara = (tipo: TipoMascara): Limites =>
  tipo === 'pincel' ? { ...OPCIONALES_DE_MASCARA, ...OPCIONALES_DE_PINCEL } : OPCIONALES_DE_MASCARA;

function validaDonde(p: Paso): string | null {
  const k = p.mascara;
  if (esDeRetoque(p)) {
    const { nada, pincel } = { nada: {}, pincel: OPCIONALES_DE_PINCEL };
    return validaPincel(p, (x, con) =>
      validaMascara(x, { nada, pincel, todo: opcionalesDeMascara(x.tipo) }[con]),
    );
  }
  if (!k) return p.tipo === 'copia' ? 'a una copia le falta qué copia' : null;
  return validaMascara(k, opcionalesDeMascara(k.tipo));
}

/**
 * ¿Puede ir `d` dentro de `p`? En una capa de retoque va el retoque, menos el objetivo, y en una
 * proyección, lo de una foto suelta: eso y las capas; en una forma compuesta, formas.
 */
export function admite(p: Paso, d: Paso): boolean {
  const deRetoque = esDeRetoque(d) && d.tipo !== 'lente';
  if (p.tipo === 'retoque') return deRetoque;
  if (p.tipo === 'proyeccion') return deRetoque || (esCapa(d) && d.tipo !== 'proyeccion');
  if (p.tipo === 'trazado') return esCompuesta(p) && d.tipo === 'trazado';
  return esContenedor(p) && esCapa(d);
}

/** Lo que una capa lleva además de sus parámetros. */
function validaCapa(p: Paso, nivel: number): string | null {
  if (!esCapa(p) && (p.recorta || p.efectos || p.fusion || p.pasos)) {
    return `${p.tipo} no es una capa: ni se recorta, ni lleva efectos`;
  }
  const vistas = Object.keys(p.vistas ?? {});
  const propios = p.propios ?? [];
  const efectos = p.efectos ?? [];
  if (propios.length > MAX_PARTES || vistas.length > MAX_ESTADOS) {
    return 'una capa lleva demasiado';
  }
  if (efectos.length > MAX_EFECTOS) return `${efectos.length} efectos`;
  if (efectos.length > 0 && !esContenido(p)) return `${p.tipo} no tiene silueta: no lleva efectos`;
  const mal =
    primero([p.nombre, p.enlace, ...propios, ...vistas], (s) => letrero('un nombre', s)) ??
    etiquetaMala(p.etiqueta) ??
    primero(efectos, (e) => validaEfecto(e, MEZCLAS)) ??
    (p.fusion ? validaFusion(p.fusion) : null);
  if (mal) return mal;
  if (!esContenedor(p) && p.tipo !== 'proyeccion')
    return p.pasos ? `${p.tipo} no es un grupo` : null;
  if (nivel >= MAX_NIVELES) return `más de ${MAX_NIVELES} grupos, uno dentro de otro`;
  return primero(p.pasos ?? [], (d) =>
    admite(p, d) ? validaPaso(d, nivel + 1) : `${d.tipo} no va dentro de ${p.tipo}`,
  );
}

/**
 * Valida un paso: existe, sus parámetros están en rango y no falta ninguno.
 * Devuelve el motivo o `null` si es válido. Las mismas reglas que Go, con los mismos casos
 * (`apps/nucleo/photos/model/testdata/recetas.json`).
 */
export function validaPaso(p: Paso, nivel = 0): string | null {
  const esperados = RANGOS[p.tipo] as Limites | undefined;
  if (!esperados) return `paso desconocido «${p.tipo}»`;
  if (p.tipo === 'espejo' && p.eje !== 'h' && p.eje !== 'v') {
    return `el espejo necesita eje «h» o «v»`;
  }
  const params = p.params ?? {};
  const mal = validaParams(p.tipo, params, esperados, opcionalesDe(p));
  if (mal) return mal;
  if (esDeGeometria(p) && (p.mezcla || p.mascara || p.oculto)) {
    return `${p.tipo} es de geometría: ni mezcla, ni máscara, ni se oculta`;
  }
  if (p.mezcla === 'normal' ? p.tipo !== 'grupo' : p.mezcla && !MEZCLAS.includes(p.mezcla)) {
    return `modo de fusión «${p.mezcla}»`;
  }
  return (
    validaDonde(p) ??
    validaCapa(p, nivel) ??
    validaPintura(p, MEZCLAS) ??
    validaFoto(p, validaPaso) ??
    validaLoSuyo(p, params)
  );
}

/** Lo que solo se le pide a algunos. */
function validaLoSuyo(p: Paso, params: Record<string, number>): string | null {
  if (p.paradas) {
    if (!['rampa', 'degradado', 'trazado'].includes(p.tipo)) return `${p.tipo} no lleva degradado`;
    const mal = validaParadas(p.paradas);
    if (mal) return mal;
  }
  const trazado = validaTrazado(p);
  if (trazado !== undefined) return trazado;
  if (p.tipo === 'recorte') {
    const { x = 0, y = 0, ancho = 0, alto = 0 } = params;
    if (x + ancho > 1.0000001 || y + alto > 1.0000001) return 'el recorte se sale del lienzo';
    if (ancho <= 0 || alto <= 0) return 'el recorte no puede tener lado cero';
  }
  const lienzo = validaLienzo(p.tipo, params);
  if (lienzo) return lienzo;
  if (p.tipo === 'curvas') {
    const mal = p.puntos?.length ? curva('una curva', p.puntos) : 'a curvas le faltan los puntos';
    if (mal) return mal;
  } else {
    const suya = validaForma(p);
    const mal = suya === undefined ? validaPuntos(p.tipo, p.puntos) : suya;
    if (mal) return mal;
  }
  if (p.tipo === 'texto' || conFormula(p.tipo) || (p.tipo === 'aplicar' && p.texto)) {
    const largo = Array.from(p.texto ?? '').length;
    if (largo < 1 || largo > MAX_TEXTO) return `un texto lleva de 1 a ${MAX_TEXTO} caracteres`;
    if (conControl(p.texto!)) return 'un texto no lleva caracteres de control';
  } else if (p.texto) return `${p.tipo} no lleva texto`;
  if (p.tipo === 'lut') {
    if (!coloresDe(p)) return `un LUT son ${LADO_TABLA}³ colores en base64`;
  } else if (p.tabla) return `${p.tipo} no lleva tabla`;
  return null;
}

export function validaReceta(r: Receta): string | null {
  if (!(r.version > 0 && r.version <= VERSION_RECETA)) {
    return `versión de receta ${r.version} (esta compilación entiende hasta la ${VERSION_RECETA})`;
  }
  const pasos = conTodo(enTodas(r)).length;
  if (pasos > MAX_PASOS) return `${pasos} pasos; el máximo es ${MAX_PASOS}`;
  const estados = r.estados ?? [];
  if (estados.length > MAX_ESTADOS) return `${estados.length} estados de capas`;
  const mal =
    primero(estados, (e) => validaEstado(e, (x) => x in RANGOS)) ??
    validaSelecciones(r.selecciones, (k) => validaMascara(k, opcionalesDeMascara(k.tipo))) ??
    primero(r.pasos.entries(), ([i, p]) => {
      const m = validaPaso(p);
      return m && `paso ${i}: ${m}`;
    });
  if (mal) return mal;
  const ayudas = validaAyudas(r.ayudas);
  if (ayudas) return ayudas;
  const archivo = validaArchivo(r, validaReceta, validaPaso);
  if (archivo) return archivo;
  const fotos = validaFotos(r);
  if (fotos) return fotos;
  const puntos = puntosDePincel(r);
  if (puntos > MAX_PUNTOS_PINCEL) {
    return `${puntos} puntos de pincel; el máximo es ${MAX_PUNTOS_PINCEL}`;
  }
  const nudos = nudosDeReceta(r);
  if (nudos > MAX_NUDOS_DE_CURVA) {
    return `${nudos} nudos de curvas; el máximo es ${MAX_NUDOS_DE_CURVA}`;
  }
  return null;
}

/** Los nudos de todas sus curvas, las de las máscaras y las capturas también. */
const nudosDeReceta = (r: Receta): number => nudosDe(conTodo(enTodas(r)));
/** ¿Se pasa de nudos por lo que se le ha hecho? Una que ya se pasaba se deja cambiar mientras no crezca. */
export const conNudosDeMas = (r: Receta, antes: Receta): boolean =>
  nudosDeReceta(r) > Math.max(MAX_NUDOS_DE_CURVA, nudosDeReceta(antes));

const mascaraCanonica = (k: Mascara): string =>
  objeto({
    tipo: cadena(k.tipo),
    params: paramsDe(k.params),
    puntos: numerosDe(k.puntos),
    invertida: k.invertida && 'true',
    oculta: k.oculta && 'true',
    op: k.op && cadena(k.op),
    trazos: varios(k.trazos, trazoCanonico),
    puntas: varios(k.puntas, puntaCanonica),
    partes: varios(k.partes, mascaraCanonica),
    pasos: varios(k.pasos, pasoCanonico),
    sitio: paramsDe(k.sitio),
  });

/** Dos pasos con la misma hacen lo mismo y se llaman igual. */
export const pasoCanonico = (p: Paso): string =>
  objeto({
    tipo: cadena(p.tipo),
    eje: p.eje && cadena(p.eje),
    texto: p.texto && cadena(p.texto),
    tabla: p.tabla && cadena(p.tabla),
    mezcla: p.mezcla && cadena(p.mezcla),
    nombre: p.nombre && cadena(p.nombre),
    enlace: p.enlace && cadena(p.enlace),
    oculto: p.oculto && 'true',
    recorta: p.recorta && 'true',
    bloqueo: p.bloqueo && 'true',
    siniman: p.siniman && 'true',
    params: paramsDe(p.params),
    puntos: numerosDe(p.puntos),
    paradas: numerosDe(p.paradas),
    propios: varios(p.propios, cadena),
    pasos: varios(p.pasos, pasoCanonico),
    foto: p.foto && cadena(p.foto),
    figura: p.figura && cadena(p.figura),
    curvas: varios(p.curvas, curvaCanonica),
    paradaslinea: numerosDe(p.paradaslinea),
    edicion: varios(p.edicion, pasoCanonico),
    trazos: varios(p.trazos, trazoCanonico),
    puntas: varios(p.puntas, puntaCanonica),
    etiqueta: !!p.etiqueta && String(p.etiqueta),
    vistas:
      Object.keys(p.vistas ?? {}).length > 0 &&
      objeto(Object.fromEntries(Object.entries(p.vistas!).map(([n, v]) => [n, String(v)]))),
    mascara: p.mascara && mascaraCanonica(p.mascara),
    efectos: varios(p.efectos, efectoCanonico),
    fusion: p.fusion && fusionCanonica(p.fusion),
  });

/**
 * Serialización canónica, byte a byte la de Go: `json.Marshal` de un mapa ordena las claves
 * alfabéticamente, los números van como cadenas de seis decimales, sin espacios, y lo que
 * falta no se escribe. Cualquier desviación es una huella distinta y una derivada
 * duplicada.
 */
export const canonica = (r: Receta): string =>
  objeto({
    pasos: `[${r.pasos.map(pasoCanonico).join(',')}]`,
    version: String(r.version),
    estados: varios(r.estados, estadoCanonico),
    selecciones: varios(r.selecciones, (s) =>
      objeto({ nombre: cadena(s.nombre), mascara: mascaraCanonica(s.mascara) }),
    ),
    ayudas: ayudasCanonicas(r.ayudas),
  });

/** SHA-256 de la forma canónica, primeros doce hexadecimales: igual que Go. */
export async function huella(r: Receta): Promise<string> {
  const datos = new TextEncoder().encode(canonica(r));
  const suma = await crypto.subtle.digest('SHA-256', datos);
  return [...new Uint8Array(suma)]
    .map((b) => b.toString(16).padStart(2, '0'))
    .join('')
    .slice(0, 12);
}
