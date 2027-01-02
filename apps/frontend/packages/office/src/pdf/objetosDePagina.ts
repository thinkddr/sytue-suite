/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los objetos de las páginas —sus imágenes y, con la herramienta de objetos, también sus
 * formas— y lo que se les hace a los elegidos. Tras guardar se vuelven a encontrar por su
 * orden, que es el de pintado.
 */
import { useCallback, useState } from 'preact/hooks';
import type { docsT, DocsKey } from '../i18n';
import { leerBase64 } from '../lib/base64';
import type { Contenido } from './api';
import type { Caja } from './comentarios';
import { useDePagina, type DePagina, type Elegidos } from './dePagina';
import type { FuentePdf } from './fuente';

type Rect = [number, number, number, number];

/** Un paso del trazado de una forma, en puntos de la página (`SegmentoDeTrazado` del motor). */
export interface SegmentoDeTrazado {
  op: 'm' | 'l' | 'c' | 'h';
  puntos?: [number, number][];
}

/** Una imagen o una forma de una página (`ObjetoDePagina` del motor). */
export interface ObjetoDePagina extends DePagina {
  /** Un trazado que se rellena o se traza, o un degradado; una imagen no lo lleva. */
  tipo?: 'forma' | 'degradado';
  /** La caja de lo que se ve de él, en puntos del PDF. */
  rect: Rect;
  /** Ni derecho ni a escuadra: estirarlo de un lado solo lo deforma. */
  torcida?: boolean;
  ancho?: number;
  alto?: number;
  es_mascara?: boolean;
  /** Está también en otras páginas. De una forma no se dice. */
  repetida?: boolean;
  /** No se puede sacar de donde está: ni moverlo ni ponerlo delante o detrás. */
  fija?: boolean;
  /** Fija por estar recortada con letras: admite estrechar el recorte y cambiar la opacidad. */
  recortada_con_texto?: boolean;
  /** `#rrggbb`, o `motivo` si se pinta con un dibujo o un degradado. Sin él, no lleva. */
  relleno?: string;
  trazo?: string;
  /** El de su línea, en puntos. */
  grosor?: number;
  /** De 0 a 1; sin ella, no deja ver nada de lo de debajo. */
  opacidad?: number;
  /** La caja que tendría sin los recortes que le tapan una parte; sin ella, se ve entero. */
  entera?: Rect;
  /** Los pasos del trazado de una forma editable (hasta 200), en puntos de la página. */
  trazado?: SegmentoDeTrazado[];
}

/** Lo que se les hace a los elegidos (`CambioDeObjeto` del motor). */
export interface CambioDeObjeto {
  /** Dónde quedan, todos como uno. */
  rect?: Rect;
  /** O dónde queda cada uno, en el orden en que se eligieron. */
  cajas?: Rect[];
  /** Grados como el reloj, según se ve la página. */
  giro?: number;
  voltear?: 'h' | 'v';
  orden?: 'frente' | 'fondo';
  quitar?: boolean;
  /** De las formas: `#rrggbb`, o `no` para quitárselo. */
  relleno?: string;
  trazo?: string;
  grosor?: number;
  /** Mayor que 0 y hasta 1. */
  opacidad?: number;
  /** La caja de la página por la que se ve uno solo. */
  recorte?: Rect;
  /** Sin los recortes que les tapan una parte. */
  sin_recorte?: boolean;
  /** Trazado sustituido de una forma editable, en puntos de la página. */
  trazado?: SegmentoDeTrazado[];
}

export interface Objetos {
  /** Los de una página; sin definir, aún no se saben. */
  de: (pagina: number) => readonly ObjetoDePagina[] | undefined;
  /** Los que se ven son los del documento de antes de guardar: no se tocan todavía. */
  viejos: boolean;
  elegidos: Elegidos | null;
  elegir: (e: Elegidos | null) => void;
  /** El documento tiene más páginas, donde puede estar lo mismo. */
  hayOtras: boolean;
  /** Los cambios van a todas las páginas donde está en el mismo sitio, hasta elegir otro. */
  enTodas: boolean;
  setEnTodas: (si: boolean) => void;
  /** Del elegido se mueve lo que se ve de él, y no él, hasta elegir otro. */
  recortando: boolean;
  setRecortando: (si: boolean) => void;
  cambiar: (cambio: CambioDeObjeto, fichero?: File) => Promise<boolean>;
  /** Pone una imagen nueva en esa caja y la deja elegida. */
  poner: (pagina: number, rect: Rect, fichero: File) => Promise<boolean>;
}

/** Cuántas formas da el motor de una página: a partir de ahí faltan. */
export const TOPE_DE_FORMAS = 5000;

const esForma = (o: ObjetoDePagina): boolean => o.tipo === 'forma';

/** El valor de todos, si es el mismo. */
const comun = <T>(vs: readonly T[]): T | undefined =>
  vs.every((v) => v === vs[0]) ? vs[0] : undefined;

/** La opacidad de los elegidos, en tanto por ciento; sin definir si no es la misma en todos. */
export const opacidadDe = (elegidos: readonly ObjetoDePagina[]): number | undefined =>
  comun(elegidos.map((o) => Math.round((o.opacidad ?? 1) * 100)));

/** Cómo se pintan las formas elegidas: lo que enseñan y dejan hacer sus controles. */
export interface Aspecto {
  /** `no` si ninguna lo lleva; sin definir si no es un color, o no el mismo en todas. */
  relleno: string | undefined;
  trazo: string | undefined;
  /** Nulo si ninguna tiene línea; sin definir si no es el mismo en todas. */
  grosor: number | undefined | null;
  /** Quitarlo no deja a ninguna sin nada que ver, que el motor lo rechaza. */
  sinRelleno: boolean;
  sinTrazo: boolean;
}

/** Nulo si entre los elegidos no hay ninguna: un degradado no tiene un color que cambiar. */
export function aspectoDe(elegidos: readonly ObjetoDePagina[]): Aspecto | null {
  const formas = elegidos.filter(esForma);
  if (formas.length === 0) return null;
  // El color nuevo es solo para las que ya lo llevan, así que el que se enseña es el de esas.
  const rellenas = formas.filter((f) => f.relleno);
  const trazadas = formas.filter((f) => f.trazo);
  const color = (vs: (string | undefined)[]) => {
    const v = vs.length === 0 ? 'no' : comun(vs);
    return v === 'motivo' ? undefined : v;
  };
  return {
    relleno: color(rellenas.map((f) => f.relleno)),
    trazo: color(trazadas.map((f) => f.trazo)),
    grosor: trazadas.length === 0 ? null : comun(trazadas.map((f) => f.grosor ?? 0)),
    sinRelleno: rellenas.length > 0 && rellenas.every((f) => f.trazo),
    sinTrazo: trazadas.length > 0 && trazadas.every((f) => f.relleno),
  };
}

/**
 * Cuál se elige al pulsar en ese punto de la hoja: el más pequeño de los que hay debajo, así
 * una celda gana al recuadro que la contiene. Lo que mide menos que `holgura` a cada lado se
 * coge también desde al lado —una raya no se acierta— y gana a lo grande que tiene detrás; de
 * varios así, el más cercano. -1 si no hay ninguno.
 */
export function bajoElPuntero(
  cajas: readonly Caja[],
  x: number,
  y: number,
  holgura: number,
): number {
  let mejor = -1;
  let deEse: readonly [number, number, number] = [0, 0, 0];
  // De arriba abajo: de dos iguales, el que se ve.
  for (let i = cajas.length - 1; i >= 0; i--) {
    const c = cajas[i]!;
    const [masX, masY] = [holgura - c.ancho / 2, holgura - c.alto / 2];
    const lejosX = Math.max(c.x - x, x - c.x - c.ancho, 0);
    const lejosY = Math.max(c.y - y, y - c.y - c.alto, 0);
    if (lejosX > Math.max(masX, 0) || lejosY > Math.max(masY, 0)) continue;
    const este = [
      masX > 0 || masY > 0 ? 0 : 1,
      Math.max(lejosX, lejosY),
      c.ancho * c.alto,
    ] as const;
    const k = este.findIndex((v, j) => v !== deEse[j]);
    if (mejor >= 0 && (k < 0 || este[k]! > deEse[k]!)) continue;
    [mejor, deEse] = [i, este];
  }
  return mejor;
}

/** Cuáles quedan enteros dentro de esa caja. */
export const dentroDe = (cajas: readonly Caja[], marco: Caja): number[] =>
  cajas.flatMap((c, i) =>
    c.x >= marco.x &&
    c.y >= marco.y &&
    c.x + c.ancho <= marco.x + marco.ancho &&
    c.y + c.alto <= marco.y + marco.alto
      ? [i]
      : [],
  );

/**
 * Es el fondo: ocupa la página entera. Está debajo de todo lo demás, así que arrastrar en lo
 * que parece vacío lo movería.
 */
export const esFondo = (p: { ancho: number; alto: number }, c: Caja): boolean =>
  c.x <= p.ancho * 0.02 &&
  c.y <= p.alto * 0.02 &&
  c.x + c.ancho >= p.ancho * 0.98 &&
  c.y + c.alto >= p.alto * 0.98;

/** Las de un fichero que el motor sabe leer. */
export const TIPOS_DE_IMAGEN = 'image/png,image/jpeg,image/webp,image/gif,image/bmp,image/tiff';

/**
 * Qué puestos ocupan tras el cambio los que ocupaban `puestos` de `total`, y cuántos quedan.
 * El orden es el de pintado: solo cambia al llevarlas al frente o al fondo.
 */
export function trasElCambio(
  puestos: readonly number[],
  total: number,
  cambio: CambioDeObjeto,
  sustituye: boolean,
): { puestos: number[]; total: number } {
  if (cambio.quitar) return { puestos: [], total: total - puestos.length };
  let quedan = puestos.toSorted((a, b) => a - b);
  // La imagen nueva ocupa el sitio de todas las elegidas.
  if (sustituye) quedan = quedan.slice(0, 1);
  const hay = total - puestos.length + quedan.length;
  if (cambio.orden === 'frente') quedan = quedan.map((_, i) => hay - quedan.length + i);
  if (cambio.orden === 'fondo') quedan = quedan.map((_, i) => i);
  return { puestos: quedan, total: hay };
}

/** Lo que se dice al guardar. */
function loHecho(cambio: CambioDeObjeto, sustituye: boolean, soloImagenes: boolean): DocsKey {
  if (!soloImagenes) return cambio.quitar ? 'pdf.saved.objectRemoved' : 'pdf.saved.objectChanged';
  if (cambio.quitar) return 'pdf.saved.imageRemoved';
  return sustituye ? 'pdf.saved.imageReplaced' : 'pdf.saved.imageChanged';
}

export function useObjetos(p: {
  /** Con la herramienta puesta; sin ella no se pide nada. */
  activa: boolean;
  /** También las formas, y no solo las imágenes. */
  conFormas: boolean;
  fuente: FuentePdf;
  clave: string;
  contenido: Contenido | null;
  paginaActual: number;
  aplicar: (cuerpo: Record<string, unknown>, mensaje: string) => Promise<boolean>;
  onError: (mensaje: string) => void;
  t: ReturnType<typeof docsT>;
}): Objetos {
  const { activa, conFormas, fuente, clave, contenido, paginaActual, aplicar, onError, t } = p;
  const [enTodas, setEnTodas] = useState(false);
  const [recortando, setRecortando] = useState(false);
  const leer = useCallback(
    (paginas: string) =>
      conFormas
        ? fuente.objetos(paginas, clave || undefined).then((r) => r.objetos ?? [])
        : fuente.imagenes(paginas, clave || undefined).then((r) => r.imagenes ?? []),
    [fuente, clave, conFormas],
  );
  const onNoLeido = useCallback(() => onError(t('pdf.edit.failed')), [onError, t]);
  const {
    de,
    viejos,
    elegidos,
    elegir: fijar,
    guardar: guardarLeyendo,
  } = useDePagina<ObjetoDePagina>({
    activa,
    contenido,
    paginaActual,
    leer,
    onNoLeido,
    aplicar,
  });

  /** Guarda un cambio, y los que ocupen esos puestos quedan elegidos. */
  const guardar = useCallback(
    async (
      cuerpo: Record<string, unknown>,
      mensaje: string,
      pagina: number,
      despues: { puestos: number[]; total: number },
      fichero?: File,
    ) => {
      let imagen: string | undefined;
      if (fichero) {
        try {
          imagen = `data:${fichero.type || 'image/x'};base64,${await leerBase64(fichero)}`;
        } catch {
          onError(t('watermark.image.readError'));
          return false;
        }
      }
      const guardadas = await guardarLeyendo(
        imagen ? { ...cuerpo, imagen } : cuerpo,
        mensaje,
        pagina,
        (suyas) =>
          suyas.length === despues.total ? despues.puestos.flatMap((k) => suyas[k] ?? []) : [],
      );
      return guardadas !== null;
    },
    [guardarLeyendo, onError, t],
  );

  const elegir = useCallback(
    (e: Elegidos | null) => {
      const sigue =
        e?.pagina === elegidos?.pagina && e?.ids.some((id) => elegidos?.ids.includes(id));
      if (!sigue) setEnTodas(false);
      setRecortando(false);
      fijar(e);
    },
    [elegidos, fijar],
  );

  const cambiar = useCallback(
    async (cambio: CambioDeObjeto, fichero?: File) => {
      if (!elegidos || viejos) return false;
      const suyos = de(elegidos.pagina) ?? [];
      const cuales = new Set(elegidos.ids);
      const puestos = suyos.flatMap((o, i) => (cuales.has(o.id) ? [i] : []));
      if (puestos.length !== cuales.size) return false;
      return guardar(
        {
          op: 'editar-imagen',
          datos: {
            pagina: elegidos.pagina,
            ids: elegidos.ids,
            ...cambio,
            ...(enTodas && !cambio.trazado ? { en_todas: true } : {}),
          },
        },
        t(
          loHecho(
            cambio,
            fichero !== undefined,
            puestos.every((k) => !suyos[k]!.tipo),
          ),
        ),
        elegidos.pagina,
        trasElCambio(puestos, suyos.length, cambio, fichero !== undefined),
        fichero,
      );
    },
    [elegidos, enTodas, de, viejos, guardar, t],
  );

  const poner = useCallback(
    (pagina: number, rect: Rect, fichero: File) => {
      const total = (viejos ? undefined : de(pagina))?.length ?? 0;
      return guardar(
        { op: 'poner-imagen', datos: rect, campos: { paginas: String(pagina + 1) } },
        t('pdf.saved.imageAdded'),
        pagina,
        { puestos: [total], total: total + 1 }, // encima de todas
        fichero,
      );
    },
    [de, viejos, guardar, t],
  );

  return {
    de,
    viejos,
    elegidos,
    elegir,
    hayOtras: (contenido?.total ?? 0) > 1,
    enTodas,
    setEnTodas,
    recortando: recortando && elegidos?.ids.length === 1,
    setRecortando,
    cambiar,
    poner,
  };
}
