/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El motor de Go en el navegador (ADR 0106): el mismo que exporta en el servicio, en un worker
 * y descargado la primera vez que hace falta. Uno por página; `cerrarNucleo` devuelve su
 * memoria.
 */
import type { PqcRuntime } from '@sytue/offline/pqc/runtime';
import type { FicheroDePinceles } from './biblioteca.js';
import type { Enmarcada } from './cambioDeMarco.js';
import { pixelesDe, type Fuente } from './geometria.js';
import { enTodas, fotosDe, LA_DE_PARTIDA, MAX_FOTOS as MAX_OTRAS, miraAtras } from './otras.js';
import type { Dibujo, Punta } from './pintura.js';
import type { Punto } from './pincelada.js';
import type { Plano } from './plano.js';
import type { RGB } from './color.js';
import {
  sinCapas,
  soloGeometria,
  soloRetoque,
  type Mascara,
  type Paso,
  type Receta,
  type TipoPaso,
} from './receta.js';
import type { AsaDeFigura } from './trazado.js';
import type { Trozo } from './transformacion.js';

interface Nucleo {
  motor: Promise<PqcRuntime>;
  fin: AbortController;
  /** Las fotos que tiene, de la más antigua a la última usada. */
  fotos: Map<Fuente, { id: string; puesta: Promise<unknown> }>;
  /** Las que llevan sus capas, por su identificador en la galería. */
  otras: Map<string, Otra>;
}

/** Cómo está una foto que lleva una capa: con lo que mide, ya puesta. */
export type EstadoDeFoto = 'viene' | 'falta' | 'falla' | readonly [number, number];

interface Otra {
  entera: boolean;
  estado: EstadoDeFoto;
  /** Se cumple cuando se sabe cómo ha quedado. */
  puesta: Promise<void>;
}

/**
 * La de ahora, la de antes (deshacer un recorte la vuelve a pedir), una de margen y, para
 * retocarla, la de partida en sus dos tamaños: el de siempre y el de mientras se licúa.
 */
const MAX_FOTOS = 5;

/** El lado de las otras mientras se edita: el de la previa del servicio. */
const LADO_DE_OTRA = 2048;

let nucleo: Nucleo | null = null;
let ids = 0;

/** De dónde salen las fotos que llevan las capas: lo dice el editor que está abierto. */
export interface FuenteDeFotos {
  /**
   * Una sin editar, de `lado` píxeles como mucho; con `LA_DE_PARTIDA`, la que se edita. `null` si
   * ya no está.
   */
  abrir: (id: string, lado: number) => Promise<Plano | null>;
  /** Se ha sabido algo de una: lo pintado antes ya no vale. */
  alCambiar: () => void;
}
let galeria: FuenteDeFotos | null = null;

export function usarFotosDe(fuente: FuenteDeFotos | null): void {
  galeria = fuente;
}

function abrir(): Nucleo {
  const fin = new AbortController();
  const { signal } = fin;
  const motor = import('@sytue/offline/pqc/runtime').then(
    (x) => new x.PqcRuntime({ signal, assertOpen: () => signal.throwIfAborted() }, 'photos'),
  );
  return { motor, fin, fotos: new Map(), otras: new Map() };
}

export function cerrarNucleo(): void {
  nucleo?.fin.abort();
  nucleo = null;
}

/** Una petición; si falla, lo que tuviera se ha perdido con él, y se empieza de cero. */
async function con<V>(hacer: (motor: PqcRuntime, n: Nucleo) => Promise<V>): Promise<V> {
  const n = (nucleo ??= abrir());
  try {
    return await hacer(await n.motor, n);
  } catch (error) {
    if (nucleo === n) cerrarNucleo();
    throw error;
  }
}

export const estadoDeFoto = (id: string): EstadoDeFoto | undefined => nucleo?.otras.get(id)?.estado;

/** La que falló se vuelve a pedir la próxima vez que se pinte. */
export function otraVez(id: string): void {
  nucleo?.otras.delete(id);
  galeria?.alCambiar();
}

/**
 * Le lleva al núcleo una de las fotos de la galería. No se espera: mientras viene se pinta sin
 * ella. La que falla no se vuelve a pedir sola, que sería para siempre.
 */
function traer(n: Nucleo, motor: PqcRuntime, id: string, entera: boolean): Otra {
  const ya = n.otras.get(id);
  if (ya && (!entera || (ya.entera && ya.estado !== 'falla'))) return ya;
  const otra: Otra = { entera, estado: ya?.estado ?? 'viene', puesta: Promise.resolve() };
  n.otras.set(id, otra);
  otra.puesta = (async () => {
    try {
      const plano = await galeria?.abrir(id, entera ? Infinity : LADO_DE_OTRA);
      if (plano) {
        const { width: ancho, height: alto, data } = plano;
        await motor.invoke({
          operation: 'photos.poner',
          foto: DE_OTRA + id,
          pixeles: new Uint8Array(data.buffer),
          ancho,
          alto,
          anchoorigen: ancho,
          altoorigen: alto,
        });
        otra.estado = [ancho, alto];
      } else otra.estado = 'falta';
    } catch {
      otra.estado = 'falla';
    }
    if (n === nucleo) galeria?.alCambiar();
  })();
  return otra;
}

/** Lo mismo que `DeOtra`, en `apps/nucleo/photos/mesa`. */
const DE_OTRA = 'otra:';

/** Las de una receta; con `enteras` se esperan, y si una no llega no hay foto que valga. */
async function lasDe(n: Nucleo, motor: PqcRuntime, r: Receta, enteras: boolean): Promise<void> {
  const son = [...fotosDe(r), ...(miraAtras(enTodas(r)) ? [LA_DE_PARTIDA] : [])];
  for (const id of n.otras.keys()) {
    if (n.otras.size + son.length <= MAX_OTRAS) break;
    if (son.includes(id)) continue;
    n.otras.delete(id);
    void motor.invoke({ operation: 'photos.quitar', foto: DE_OTRA + id }).catch(() => undefined);
  }
  const otras = son.map((id) => traer(n, motor, id, enteras));
  if (!enteras) return;
  await Promise.all(otras.map((o) => o.puesta));
  if (otras.some((o) => o.estado === 'falla')) throw new Error('falta una de las fotos que lleva');
}

/** La foto que se edita es otra: la de antes ya no vale para lo que mira atrás. */
export const otraDePartida = (): void => void nucleo?.otras.delete(LA_DE_PARTIDA);

const enBytes = (r: object): Uint8Array => new TextEncoder().encode(JSON.stringify(r));

/** Una petición sobre una foto, que se le manda la primera vez. */
const pedir = <V>(
  operation: string,
  fuente: Fuente,
  receta: Receta,
  lado: number,
  enteras = false,
  mas: Readonly<Record<string, unknown>> = {},
): Promise<V> =>
  con(async (motor, n) => {
    let foto = n.fotos.get(fuente);
    if (foto) n.fotos.delete(fuente);
    else {
      const { width: ancho, height: alto, data } = pixelesDe(fuente);
      const [anchoorigen, altoorigen] = fuente.origen;
      const id = `foto${(ids += 1)}`;
      const pixeles = new Uint8Array(data.buffer);
      foto = {
        id,
        puesta: motor.invoke({
          operation: 'photos.poner',
          foto: id,
          pixeles,
          ancho,
          alto,
          anchoorigen,
          altoorigen,
        }),
      };
      const [vieja] = n.fotos;
      if (vieja && n.fotos.size >= MAX_FOTOS) {
        n.fotos.delete(vieja[0]);
        void motor.invoke({ operation: 'photos.quitar', foto: vieja[1].id }).catch(() => undefined);
      }
    }
    n.fotos.set(fuente, foto);
    await foto.puesta;
    await lasDe(n, motor, receta, enteras);
    return motor.invoke<V>({
      operation,
      foto: foto.id,
      receta: enBytes(receta),
      lado: Number.isFinite(lado) ? lado : 0,
      ...mas,
    });
  });

const planoCon = (width: number, height: number, p: Uint8Array): Plano => ({
  width,
  height,
  data: new Uint8ClampedArray(p.buffer, p.byteOffset, p.length),
});

async function pedirPlano(...que: Parameters<typeof pedir>): Promise<Plano> {
  const p = await pedir<{ pixeles: Uint8Array; ancho: number; alto: number }>(...que);
  return planoCon(p.ancho, p.alto, p.pixeles);
}

/** Las capas de la receta sobre `fuente`, reducida a `lado` como mucho. */
export const pintarEnNucleo = (fuente: Fuente, r: Receta, lado = Infinity): Promise<Plano> =>
  pedirPlano('photos.pintar', fuente, r, lado);

/** A todo tamaño, y con todas las fotos que lleva. */
export const pintarEnteraEnNucleo = (fuente: Fuente, r: Receta): Promise<Plano> =>
  pedirPlano('photos.pintar', fuente, r, Infinity, true);

/** La foto de partida con el retoque de la receta, sin geometría ni capas. */
export const retocarEnNucleo = (cruda: Fuente, r: Receta): Promise<Plano> =>
  pedirPlano('photos.retocar', cruda, soloRetoque(r), Infinity);

/** Una foto ya retocada, con la geometría de la receta y `lado` de largo como mucho. */
export const encuadrarEnNucleo = (foto: Fuente, r: Receta, lado: number): Promise<Plano> =>
  pedirPlano('photos.encuadrar', foto, soloGeometria(r), lado, false, {
    anchofoto: foto.real[0],
    altofoto: foto.real[1],
  });

/** Un cambio de marco (`encuadrar.Orden`, en Go), en píxeles del marco de la foto de verdad. */
export type OrdenDeMarco =
  | { que: 'ventana'; x: number; y: number; ancho: number; alto: number; relleno?: RGB }
  | { que: 'tamanyo'; ancho: number; alto: number; modo: number; ppp: number }
  | { que: 'girar'; grados: number }
  | { que: 'espejar'; eje: 'h' | 'v' }
  | { que: 'revelar' };

/** La receta con otro marco, y lo que lleva encima —y lo seleccionado— donde estaba. */
export const marcoEnNucleo = async (
  { receta, seleccion }: Enmarcada,
  [anchofoto, altofoto]: Fuente['real'],
  orden: OrdenDeMarco,
): Promise<Enmarcada> =>
  JSON.parse(
    await con((motor) =>
      motor.invoke<string>({
        operation: 'photos.marco',
        receta: enBytes(receta),
        anchofoto,
        altofoto,
        orden: enBytes({ ...orden, seleccion }),
      }),
    ),
  ) as Enmarcada;

/** Lo que no es transparente del marco, en los píxeles del de verdad; con lados cero, nada. */
export const visibleEnNucleo = async (fuente: Fuente, r: Receta): Promise<Trozo> => {
  const [anchofoto, altofoto] = fuente.real;
  const [x, y, w, h] = await pedir<number[]>('photos.visible', fuente, r, Infinity, false, {
    anchofoto,
    altofoto,
  });
  return { x: x!, y: y!, w: w!, h: h! };
};

/** Lo que se enseña encima de una forma: su camino, en su caja, y las asas de lo que se le mueve. */
export interface MandosDeFigura {
  camino: string;
  asas: readonly AsaDeFigura[];
}
export const figuraEnNucleo = async (
  paso: Paso,
  [anchofoto, altofoto]: readonly [number, number],
): Promise<MandosDeFigura> =>
  JSON.parse(
    await con((motor) =>
      motor.invoke<string>({
        operation: 'photos.figura',
        receta: enBytes({ version: 1, pasos: [paso] }),
        anchofoto,
        altofoto,
      }),
    ),
  ) as MandosDeFigura;

/** Un paso de una receta, con lo que mide el marco, y una orden. */
const conFormas = async <V>(
  operation: string,
  pasos: readonly Paso[],
  [ancho, alto]: Punto,
  mas: Readonly<Record<string, Uint8Array>> = {},
): Promise<V> =>
  JSON.parse(
    await con((motor) =>
      motor.invoke<string>({
        operation,
        receta: enBytes({ version: 1, pasos }),
        anchofoto: Math.round(ancho),
        altofoto: Math.round(alto),
        ...mas,
      }),
    ),
  ) as V;

/** Lo que se les pide a los nudos: `trazado.Orden`, en Go, donde se cuenta qué es cada cosa. */
export interface OrdenDeNudos {
  que:
    | 'mover'
    | 'asa'
    | 'tirar'
    | 'anyadir'
    | 'quitar'
    | 'recta'
    | 'soltar'
    | 'partir'
    | 'romper'
    | 'cerrar'
    | 'unir'
    | 'coser'
    | 'alisar'
    | 'revertir'
    | 'clase'
    | 'alinear'
    | 'repartir'
    | 'llevar'
    | 'seguir'
    | 'otra'
    | 'pegar';
  cuales?: readonly number[];
  nudo?: number;
  asa?: 0 | 1;
  en?: Punto;
  va?: Punto;
  llega?: Punto;
  clase?: number;
  recto?: boolean;
  suelto?: boolean;
  fijas?: boolean;
  ajusta?: boolean;
  como?: number;
  eje?: 0 | 1;
  lado?: -1 | 0 | 1;
  marco?: boolean;
  de?: Readonly<Record<string, number>>;
  a?: Readonly<Record<string, number>>;
  curva?: { nudos: readonly number[]; cerrada?: boolean };
  sola?: boolean;
  cose?: number;
  iman?: ImanDeNudos;
}
/** A qué se pegan (`trazado.ImanDeNudos`). */
export interface ImanDeNudos {
  nudos: boolean;
  trazo: boolean;
  todos: boolean;
  asas: boolean;
  obra: boolean;
  cerca: number;
  fuera?: Punto;
}
export interface GuiaDeNudos {
  de: Punto;
  a: Punto;
  clase: 'ancho' | 'alto' | 'trazo' | 'obra' | 'igual';
}
/** Cómo quedan las capas, qué nudos hay que dejar elegidos y a qué se ha pegado. `null`, una que ya no está. */
export interface HechoConNudos {
  pasos: readonly (Paso | null)[];
  cuales: readonly number[];
  guias: readonly GuiaDeNudos[];
  en?: Punto;
}
export async function ordenarEnNucleo(
  pasos: readonly Paso[],
  hoja: Punto,
  orden: OrdenDeNudos,
  otras: readonly Paso[] = [],
): Promise<HechoConNudos> {
  const sale = await conFormas<HechoConNudos>('photos.nudos', pasos, hoja, {
    otras: enBytes({ version: 1, pasos: otras }),
    orden: enBytes(orden),
  });
  return { ...sale, pasos: sale.pasos.map((p) => (p?.tipo ? p : null)) };
}

/** Lo que se hace con varias formas (`trazado.Junta`). */
export interface Junta {
  que:
    | 'curvas'
    | 'sumar'
    | 'restar'
    | 'cruzar'
    | 'excluir'
    | 'dividir'
    | 'componer'
    | 'separar'
    | 'fundir';
  op?: number;
  clave?: number;
  lineas?: boolean;
}
/** Las capas que quedan en su lugar; `nada`, ninguna, y `nocabe`, demasiadas curvas para una receta. */
export const juntarEnNucleo = (
  pasos: readonly Paso[],
  hoja: Punto,
  junta: Junta,
): Promise<Paso[] | 'nada' | 'nocabe'> =>
  conFormas('photos.juntar', pasos, hoja, { orden: enBytes(junta) });

/** Las formas compuestas con su caja alrededor de lo que llevan dentro. */
export const cenyirEnNucleo = (pasos: readonly Paso[], hoja: Punto): Promise<Paso[]> =>
  conFormas('photos.cenyir', pasos, hoja);

/** Lo que dice un código QR, en los campos de los que sale (`trazado.DatosQR`, en Go). */
export interface DatosDeQR {
  tipo: string;
  campos: Readonly<Record<string, string>>;
}
export const leerQR = async (texto: string): Promise<DatosDeQR> =>
  JSON.parse(
    await con((motor) => motor.invoke<string>({ operation: 'photos.leerqr', texto })),
  ) as DatosDeQR;

/** El texto de un código con esos campos, los que no valen, y si cabe en uno. */
export const escribirQR = async (
  datos: DatosDeQR,
  nivel: number,
): Promise<{ texto: string; malos: readonly string[]; cabe: boolean }> =>
  JSON.parse(
    await con((motor) =>
      motor.invoke<string>({ operation: 'photos.qr', datos: enBytes(datos), nivel }),
    ),
  ) as { texto: string; malos: readonly string[]; cabe: boolean };

/**
 * Algo que se le hace a una malla, a una perspectiva, a unas anclas o a una vista: lo mismo que
 * `deformar.Orden`, en Go, donde se cuenta qué es cada cosa.
 */
export interface OrdenDeForma {
  que:
    | 'anyadir'
    | 'partir'
    | 'quitar'
    | 'mover'
    | 'asa'
    | 'tirar'
    | 'agudo'
    | 'igualar'
    | 'reiniciar'
    | 'esquina'
    | 'caras'
    | 'girar'
    | 'espejar'
    | 'mirar';
  x?: number;
  y?: number;
  dx?: number;
  dy?: number;
  cuales?: readonly number[];
  asa?: number;
  cerca?: readonly [number, number];
  fuente?: boolean;
  suelto?: boolean;
  recto?: boolean;
  iman?: boolean;
  agudo?: boolean;
  filas?: boolean;
  caras?: number;
  cuartos?: number;
  eje?: 'h' | 'v';
}

/** La capa con lo que diga la orden, o igual si eso no se puede hacer. */
export const deformarEnNucleo = async (paso: Paso, orden: OrdenDeForma): Promise<Paso> =>
  JSON.parse(
    await con((motor) =>
      motor.invoke<string>({
        operation: 'photos.deformar',
        paso: enBytes(paso),
        orden: enBytes(orden),
      }),
    ),
  ) as Paso;

/**
 * Lo que se ve de frente en una vista, con lo que hay debajo de ella (`debajo`) y sin lo que lleva
 * dentro, de `lado` como mucho; y lo que mediría con la foto de verdad.
 */
export async function deFrenteEnNucleo(
  fuente: Fuente,
  debajo: Receta,
  paso: Paso,
  lado: number,
): Promise<{ plano: Plano; medidas: readonly [number, number] }> {
  const p = await pedir<{
    pixeles: Uint8Array;
    ancho: number;
    alto: number;
    anchofoto: number;
    altofoto: number;
  }>('photos.defrente', fuente, debajo, lado, false, { paso: enBytes({ ...paso, pasos: [] }) });
  const k = fuente.real[0] / fuente.origen[0];
  return {
    plano: planoCon(p.ancho, p.alto, p.pixeles),
    medidas: [Math.round(p.anchofoto * k), Math.round(p.altofoto * k)],
  };
}

/** Un JPEG o un PNG con los puntos por pulgada a los que se imprime. */
export const conPPP = (datos: Uint8Array, ppp: number): Promise<Uint8Array> =>
  con((motor) => motor.invoke({ operation: 'photos.conppp', datos, ppp }));

/** Una malla de licuar: por filas, dónde ha ido a parar cada nudo, en partes de la foto. */
export interface Malla {
  ancho: number;
  alto: number;
  /** De dos en dos, x e y. */
  puntos: Float32Array;
  /** Lo congelado que está cada uno, de 0 a 255. */
  hielo: Uint8Array;
}

/** La de los pasos de licuar de una receta, con `casillas` en el lado largo de la foto. */
export async function mallaEnNucleo(cruda: Fuente, r: Receta, casillas: number): Promise<Malla> {
  const m = await pedir<Omit<Malla, 'puntos'> & { puntos: Uint8Array }>(
    'photos.malla',
    cruda,
    soloRetoque(r),
    casillas,
  );
  return { ...m, puntos: new Float32Array(m.puntos.slice().buffer) };
}

/** Cuánto coge una máscara de cada píxel, de 0 a 255. */
export interface Cobertura {
  width: number;
  height: number;
  data: Uint8Array;
}

/** La foto sin capas, y encima una que solo es esa máscara. */
const conEsa = (r: Receta, mascara: Mascara): Receta => {
  const sola = sinCapas(r);
  return { ...sola, pasos: [...sola.pasos, { tipo: 'invertir', mascara }] };
};

export async function coberturaEnNucleo(
  fuente: Fuente,
  r: Receta,
  mascara: Mascara,
  lado: number,
): Promise<Cobertura> {
  const p = await pedir<{ pixeles: Uint8Array; ancho: number; alto: number }>(
    'photos.cobertura',
    fuente,
    conEsa(r, mascara),
    lado,
  );
  return { width: p.ancho, height: p.alto, data: p.pixeles };
}

// Lo que sigue rodea algo de la foto sin capas. Los puntos, los que se dan y los que vuelven, van
// de dos en dos y en fracciones del marco; ninguno es que no hay nada que rodear.

/** La línea de lo que coge una máscara. */
export const contornoEnNucleo = (fuente: Fuente, r: Receta, k: Mascara): Promise<number[]> =>
  pedir('photos.contorno', fuente, conEsa(r, k), Infinity);

/** La de lo que más destaca. */
export const sujetoEnNucleo = (fuente: Fuente, r: Receta): Promise<number[]> =>
  pedir('photos.sujeto', fuente, sinCapas(r), Infinity);

/** La de lo que hay en la caja de dos esquinas. */
export const objetoEnNucleo = (
  fuente: Fuente,
  r: Receta,
  camino: readonly number[],
): Promise<number[]> =>
  pedir('photos.objeto', fuente, sinCapas(r), Infinity, false, { camino: [...camino] });

/** La de una pincelada que se para en los bordes; `radio`, en partes del lado largo del marco. */
export const pasadaEnNucleo = (
  fuente: Fuente,
  r: Receta,
  camino: readonly number[],
  radio: number,
): Promise<number[]> =>
  pedir('photos.pasada', fuente, sinCapas(r), Infinity, false, { camino: [...camino], radio });

/** El camino por los bordes entre dos puntos. */
export const imanEnNucleo = (
  fuente: Fuente,
  r: Receta,
  camino: readonly number[],
): Promise<number[]> =>
  pedir('photos.iman', fuente, sinCapas(r), Infinity, false, { camino: [...camino] });

/** Las ondas de una foto; `ondas` es cuántas hay de lado a lado, con la de cero en el centro. */
export interface Espectro {
  plano: Plano;
  ondas: number;
}

export async function espectroEnNucleo(fuente: Fuente, r: Receta): Promise<Espectro> {
  const e = await pedir<{ pixeles: Uint8Array; lado: number; ondas: number }>(
    'photos.espectro',
    fuente,
    r,
    Infinity,
  );
  return { plano: planoCon(e.lado, e.lado, e.pixeles), ondas: e.ondas };
}

/** Los visores que son una imagen: los mismos que en `apps/nucleo/photos/visores`, donde se cuentan. */
export type Visor = 'onda' | 'intensidad' | 'desfile' | 'vector' | 'densidad';

/** Los tonos o los colores de una foto con su receta, o los de lo que coja `coge`. */
export const visorEnNucleo = (
  fuente: Fuente,
  r: Receta,
  lado: number,
  cual: Visor,
  ganancia: number,
  coge?: Cobertura | null,
): Promise<Plano> =>
  pedirPlano('photos.visor', fuente, r, lado, false, {
    cual,
    ganancia,
    ...(coge ? { coge: coge.data, anchocoge: coge.width } : {}),
  });

/** Dónde deja de entenderse la fórmula de una capa, o `null`. */
export async function falloDeFormula(
  tipo: TipoPaso,
  texto: string,
  espacio = 0,
): Promise<{ linea: number; columna: number } | null> {
  // Aplicar una foto sin fórmula es ponerla tal cual.
  if (!texto && tipo === 'aplicar') return null;
  const pide = { operation: 'photos.formula', tipo, texto, espacio };
  const mal = await con((motor) => motor.invoke<{ linea: number; columna: number }>(pide));
  return mal.linea > 0 ? mal : null;
}

/** Un trazo de prueba de un pincel, en negro y de esas medidas. */
export async function muestraEnNucleo(
  { punta, radio, dureza }: { punta: Punta; radio: number; dureza: number },
  ancho: number,
  alto: number,
): Promise<Plano> {
  const pide = { operation: 'photos.muestra', punta: enBytes(punta), radio, dureza, ancho, alto };
  const p = await con((motor) => motor.invoke<{ pixeles: Uint8Array }>(pide));
  return planoCon(ancho, alto, p.pixeles);
}

/** Lo que se ve de una receta donde coge la máscara, sin lo que sobra; `null` si no coge nada. */
export async function recorteEnNucleo(
  fuente: Fuente,
  r: Receta,
  mascara: Mascara,
  lado: number,
): Promise<Plano | null> {
  const p = await pedir<{ pixeles: Uint8Array; ancho: number; alto: number } | null>(
    'photos.recorte',
    fuente,
    r,
    lado,
    true,
    { mascara: enBytes(conEsa(r, mascara)) },
  );
  return p && planoCon(p.ancho, p.alto, p.pixeles);
}

/** Lo mayor que puede medir la imagen de la que se saca una forma. */
export const LADO_DE_FORMA = 1024;

/**
 * El pincel con esa imagen de más: un dibujo de su punta (`cual`: 0 la principal, y desde el 1 las que
 * lleva dentro) o, con `papel`, la textura. Con `color` lleva los suyos; si no, lo oscuro pinta.
 */
export const formaEnNucleo = (
  punta: Punta,
  cual: number,
  { width: ancho, height: alto, data }: Plano,
  como: { color?: boolean; papel?: boolean } = {},
): Promise<Punta> =>
  con(async (motor) => {
    const pixeles = new Uint8Array(data.slice().buffer);
    const pide = { punta: enBytes(punta), cual, ancho, alto, pixeles, ...como };
    return JSON.parse(await motor.invoke<string>({ operation: 'photos.forma', ...pide })) as Punta;
  });

/** Un dibujo, para enseñarlo: en negro si no lleva su color. */
export async function dibujoEnNucleo(d: Dibujo, lado: number): Promise<Plano> {
  const pide = { operation: 'photos.dibujo', punta: enBytes({ dibujos: [d] }), lado };
  const p = await con((motor) =>
    motor.invoke<{ pixeles: Uint8Array; ancho: number; alto: number }>(pide),
  );
  return planoCon(p.ancho, p.alto, p.pixeles);
}

const MAX_PINCELES = 64 << 20;

/** Los pinceles de un fichero, de los de aquí o ABR; `null` si no se entiende. */
export async function pincelesDe(fichero: File): Promise<FicheroDePinceles | null> {
  if (fichero.size === 0 || fichero.size > MAX_PINCELES) return null;
  const datos = new Uint8Array(await fichero.arrayBuffer());
  const s = await con((motor) => motor.invoke<string>({ operation: 'photos.pinceles', datos }));
  return s ? (JSON.parse(s) as FicheroDePinceles) : null;
}

/** Los ficheros de tabla que se leen y se escriben, y lo mayor que puede medir uno. */
export const FORMATOS_DE_LUT = ['cube', '3dl', 'csp', 'look'] as const;
export type FormatoDeLUT = (typeof FORMATOS_DE_LUT)[number];
const MAX_LUT = 16 << 20;

/** La tabla de un fichero, o `null` si no se entiende. */
export async function tablaDeLUT(fichero: File): Promise<string | null> {
  if (fichero.size === 0 || fichero.size > MAX_LUT) return null;
  const datos = new Uint8Array(await fichero.arrayBuffer());
  const pide = { operation: 'photos.leerlut', nombre: fichero.name, datos };
  return (await con((motor) => motor.invoke<string>(pide))) || null;
}

/** El fichero de lo que hace una receta con los colores, y las capas que no caben en él. */
export const lutDe = (
  receta: Receta,
  formato: FormatoDeLUT,
  titulo: string,
): Promise<{ fichero: Uint8Array<ArrayBuffer>; fuera: { tipo: TipoPaso; nombre: string }[] }> =>
  con((motor) =>
    motor.invoke({ operation: 'photos.lut', receta: enBytes(receta), formato, titulo }),
  );

/**
 * Una tarea a la vez: mientras hay una en marcha se guarda solo la última que se pida, que es
 * la que cuenta al arrastrar un mando.
 */
export function deUnaEnUna(): (tarea: () => Promise<void>) => void {
  let enMarcha = false;
  let siguiente: (() => Promise<void>) | null = null;
  return (tarea) => {
    siguiente = tarea;
    if (enMarcha) return;
    enMarcha = true;
    void (async () => {
      while (siguiente) {
        const esta: () => Promise<void> = siguiente;
        siguiente = null;
        await esta();
      }
      enMarcha = false;
    })();
  };
}
