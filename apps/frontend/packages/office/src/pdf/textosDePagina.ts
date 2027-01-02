/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los textos de las páginas, con la herramienta de editar texto puesta: lo que se les hace a
 * los elegidos, el que se está escribiendo y el que se añade.
 *
 * Lo escrito no es del documento hasta que se guarda, y se guarda al salir de él o al cambiar
 * la letra de una parte. Mientras tanto se puede seguir escribiendo, y si no se ha podido
 * guardar, sigue abierto.
 */
import { useCallback, useEffect, useMemo, useRef, useState } from 'preact/hooks';
import type { docsT } from '../i18n';
import type { Contenido, Pagina } from './api';
import { rectEnPDF, type Caja } from './comentarios';
import { useDePagina, type DePagina, type Elegidos, type RefEnPagina } from './dePagina';
import type { FuentePdf } from './fuente';

export type Alinear = 'izquierda' | 'centro' | 'derecha' | 'justificado';

/** Cómo son unas letras. */
export interface Letra {
  /** En puntos. */
  tamano: number;
  /** `#rrggbb`; sin él, no es uno liso. */
  color?: string;
  fuente?: string;
  negrita?: boolean;
  cursiva?: boolean;
  remate?: boolean;
  ancho_fijo?: boolean;
  /** Los puntos que va por encima de su renglón: una llamada de nota, un exponente. */
  subida?: number;
  /** Los puntos de más que hay detrás de cada letra. */
  entre_letras?: number;
  /** Lo ancha que va, en tanto por ciento; sin él, como es. */
  ancho_letra?: number;
  subrayado?: boolean;
  tachado?: boolean;
}

/** Las de un trozo: desde donde acaba el anterior hasta `hasta`, en caracteres Unicode. */
export interface Tramo extends Letra {
  hasta: number;
}

/** Un bloque de texto de una página (`TextoDePagina` del motor). */
export interface TextoDePagina extends DePagina, Letra {
  /** Con un salto de línea entre párrafos y un tabulador tras el punto de una lista. */
  texto: string;
  /** Lo que ocupa en la página, en puntos del PDF. */
  rect: [number, number, number, number];
  /** Lo que mide derecho, con el mismo centro. */
  ancho: number;
  alto: number;
  /** Grados como el reloj, según se ve la hoja. */
  giro?: number;
  interlineado: number;
  /** Los puntos de más que hay entre dos párrafos, y en cada espacio. */
  entre_parrafos?: number;
  entre_palabras?: number;
  alinear: Alinear;
  /** Por qué no se puede reescribir. */
  solo_mover?: 'letras' | 'escritura';
  /** Si no va todo con la misma letra. */
  tramos?: readonly Tramo[];
  /** Si todos sus párrafos son de una lista, su viñeta o el primero de sus números. */
  lista?: string;
  /**
   * Los enlazados son un solo texto, que sigue de uno en otro: `cadena` es el `id` del
   * primero, `pagina_cadena` su página si está en otra, y `lugar`, cuál es este, desde 1.
   */
  cadena?: string;
  pagina_cadena?: number;
  lugar?: number;
}

export interface CambioDeLetra {
  tamano?: number;
  color?: string;
  negrita?: boolean;
  cursiva?: boolean;
  subrayado?: boolean;
  tachado?: boolean;
  /** Solo de una parte: encima o debajo de su renglón y más pequeña, o como las demás. */
  posicion?: 'superindice' | 'subindice' | 'normal';
  /** Otra letra, con remates o sin ellos. */
  fuente?: 'sans' | 'remate';
  entre_letras?: number;
  ancho_letra?: number;
}

/** Lo que separa sus letras, sus palabras, sus renglones y sus párrafos (`EspaciadoDeTexto`). */
export interface Espaciado extends Pick<CambioDeLetra, 'entre_letras' | 'ancho_letra'> {
  /** Lo que baja cada renglón, en veces el cuerpo de la letra. */
  renglones?: number;
  entre_parrafos?: number;
  entre_palabras?: number;
}

/** Lo que se hace con los bloques enteros. */
export type HacerConTextos = 'unir' | 'partir' | 'enlazar' | 'soltar' | 'trazar';

/** Lo que se les hace a los elegidos (`CambioDeTextoPuesto` del motor). */
export interface CambioDeTexto extends CambioDeLetra, Espaciado {
  /** Lo que se corren, en puntos del PDF. */
  mover?: [number, number];
  ancho?: number;
  alinear?: Alinear;
  /** La viñeta o el primero de los números de cada párrafo; con «no», dejan de ser una lista. */
  lista?: string;
  quitar?: boolean;
  hacer?: HacerConTextos;
  /** Por qué caracteres se parte; sin ellos, por párrafos o por renglones. */
  en?: readonly number[];
}

/** Un texto y cómo va cada parte. */
export interface Escrito {
  texto: string;
  tramos: readonly Tramo[];
}

/** El texto que se está escribiendo. */
export interface Borrador {
  /** El mismo mientras está abierto, aunque se guarde por el camino. */
  clave: number;
  /** Con el `id` vacío, uno nuevo; sin anchura, llega hasta donde haga falta. */
  bloque: TextoDePagina;
  /** Crece cada vez que hay que volver a pintar lo escrito: ha cambiado sin teclear. */
  version: number;
  /** Dónde se ha pulsado para abrirlo; sin él, se sigue por el final. */
  punto?: { x: number; y: number } | undefined;
}

/** Referencias elegidas en orden, sea en una sola página o en varias. */
export function refsDe(e: Elegidos | null): readonly RefEnPagina[] {
  if (!e) return [];
  if (e.enPaginas) return e.enPaginas;
  return e.ids.map((id) => ({ pagina: e.pagina, id }));
}

/** Los `id` elegidos en una página concreta. */
export function idsEnPagina(e: Elegidos | null, pagina: number): readonly string[] {
  if (!e) return [];
  if (e.enPaginas) return e.enPaginas.filter((r) => r.pagina === pagina).map((r) => r.id);
  return e.pagina === pagina ? e.ids : [];
}

/** Si la selección actual abarca bloques de más de una página. */
export function enVariasPaginas(e: Elegidos | null): boolean {
  if (!e?.enPaginas || e.enPaginas.length < 2) return false;
  const primera = e.enPaginas[0]!.pagina;
  return e.enPaginas.some((r) => r.pagina !== primera);
}

/** Construye `Elegidos` desde una lista ordenada de referencias (sin `enPaginas` si van en una). */
export function elegidosDe(refs: readonly RefEnPagina[]): Elegidos | null {
  const vistas = new Set<string>();
  const unicas: RefEnPagina[] = [];
  for (const r of refs) {
    const k = `${r.pagina}:${r.id}`;
    if (vistas.has(k)) continue;
    vistas.add(k);
    unicas.push(r);
  }
  if (unicas.length === 0) return null;
  const primera = unicas[0]!.pagina;
  if (unicas.every((r) => r.pagina === primera)) {
    return { pagina: primera, ids: unicas.map((r) => r.id) };
  }
  const ultima = unicas.at(-1)!.pagina;
  return {
    pagina: ultima,
    ids: unicas.filter((r) => r.pagina === ultima).map((r) => r.id),
    enPaginas: unicas,
  };
}

export interface Textos {
  /** Los de una página; sin definir, aún no se saben. */
  de: (pagina: number) => readonly TextoDePagina[] | undefined;
  /** Todos los textos cargados de todas las páginas. */
  todos?: () => readonly TextoDePagina[];
  /** Los que se ven son los del documento de antes de guardar: no se tocan todavía. */
  viejos: boolean;
  elegidos: Elegidos | null;
  elegir: (e: Elegidos | null) => void;
  /** Cambia los elegidos o, escribiendo, el que está abierto; con `parte`, solo esos caracteres. */
  cambiar: (cambio: CambioDeTexto, parte?: readonly [number, number]) => Promise<boolean>;
  /** Mueve cada bloque elegido en la página a su destino (alinear / repartir). */
  acomodar?: (movimientos: readonly { id: string; mover: [number, number] }[]) => Promise<boolean>;
  /** Deja de escribir y parte ese texto por ahí. */
  partir: (en: number) => Promise<boolean>;
  borrador: Borrador | null;
  escribir: (bloque: TextoDePagina, punto?: Borrador['punto']) => void;
  /**
   * Suelta lo que hubiera y abre uno nuevo en esa caja de la hoja. Sin anchura es que se ha
   * pulsado ahí: solo si no había nada que soltar.
   */
  nuevo: (pagina: Pagina, caja: Caja) => void;
  /** Lo que hay escrito ahora mismo. */
  escrito: () => Escrito;
  anotar: (e: Escrito) => void;
  /** Hay algo escrito que no está en el documento. */
  hayCambios: () => boolean;
  /**
   * Guarda lo escrito y deja elegido lo que se diga; sin decirlo, el mismo. Falso si no se ha
   * guardado: sigue abierto.
   */
  cerrar: (luego?: Elegidos | null) => Promise<boolean>;
  /** Deja el texto como estaba. */
  cancelar: () => void;
  /** Se ha pulsado fuera de todos. */
  soltar: () => void;
}

/** Los del motor: la primera línea base va a 0,9 cuerpos de arriba, y la última, a 0,25 de abajo. */
export const SOBRE_LA_BASE = 0.9;
export const BAJO_LA_BASE = 0.25;
const INTERLINEADO_NUEVO = 1.2;
/** Y lo que encoge, sube y baja un índice (`encogeIndice`, `emSuperior` y `emInferior`). */
const ENCOGE = 0.6;
const SUBE = { superindice: 0.33, subindice: -0.15 };

/** El texto como lo deja el motor (`limpiarTexto`): las cuentas de caracteres van sobre él. */
export const limpio = (texto: string): string =>
  texto
    .normalize('NFC')
    .replace(/\r\n?|[\u2028\u2029]/g, '\n')
    .replaceAll('\u00a0', ' ')
    // eslint-disable-next-line no-control-regex -- son los que quita
    .replace(/[\u0000-\u0008\u000b-\u001f\u007f-\u009f\u200b\ufeff\u00ad\ufffd]/g, '');

/** Sus caracteres Unicode, que son lo que cuenta el motor. */
export const letrasEn = (texto: string): string[] => Array.from(texto);
export const cuantos = (texto: string): number => letrasEn(texto).length;

/** Los tramos de un bloque, que solo los dice si son varios. */
export const tramosDe = (b: TextoDePagina): readonly Tramo[] =>
  b.tramos ?? [{ ...soloLetra(b), hasta: cuantos(b.texto) }];

function soloLetra(l: Letra): Letra {
  const { tamano, color, fuente, negrita, cursiva, remate, ancho_fijo } = l;
  const { entre_letras, ancho_letra, subrayado, tachado } = l;
  const forma = { tamano, color, fuente, negrita, cursiva, remate, ancho_fijo };
  return { ...forma, entre_letras, ancho_letra, subrayado, tachado } as Letra;
}

/** Esa letra, cambiada, en un texto de ese cuerpo. */
export function conCambio<T extends Letra>(l: T, c: CambioDeLetra, em = l.tamano): T {
  const { fuente, posicion, ...resto } = c;
  if (posicion)
    return enPosicion(conCambio(l, { ...resto, ...(fuente ? { fuente } : {}) }), posicion, em);
  const crece = (c.tamano ?? l.tamano) / l.tamano;
  return {
    ...l,
    ...(l.subida ? { subida: l.subida * crece } : {}),
    ...(l.entre_letras ? { entre_letras: l.entre_letras * crece } : {}),
    ...resto,
    ...(fuente ? { fuente: undefined, remate: fuente === 'remate', ancho_fijo: false } : {}),
  };
}

/** La que ya era un índice no encoge otra vez, y al dejar de serlo vuelve al cuerpo del texto. */
function enPosicion<T extends Letra>(
  l: T,
  posicion: NonNullable<CambioDeLetra['posicion']>,
  em: number,
): T {
  const { subida, ...resto } = l;
  const era = Math.abs(subida ?? 0) > 0.05 * em;
  if (posicion === 'normal') return { ...resto, tamano: era ? em : l.tamano } as T;
  return { ...l, tamano: era ? l.tamano : ENCOGE * l.tamano, subida: SUBE[posicion] * em };
}

/** Los tramos con otra letra de un carácter a otro. */
export function tramosCon(
  tramos: readonly Tramo[],
  desde: number,
  hasta: number,
  cambio: CambioDeLetra,
  em?: number,
): Tramo[] {
  const out: Tramo[] = [];
  let ini = 0;
  for (const tr of tramos) {
    const a = Math.min(Math.max(desde, ini), tr.hasta);
    const b = Math.max(Math.min(hasta, tr.hasta), a);
    if (a > ini) out.push({ ...tr, hasta: a });
    if (b > a) out.push({ ...conCambio(tr, cambio, em), hasta: b });
    if (tr.hasta > b) out.push(tr);
    ini = tr.hasta;
  }
  return out;
}

/** Lo que tienen en común las letras de un trozo; en lo que no coinciden, sin definir. */
export function letraComun(letras: readonly Letra[]): Partial<Letra> {
  const [primera, ...resto] = letras;
  if (!primera) return {};
  const igual = <K extends keyof Letra>(k: K) =>
    resto.every((l) => (l[k] || undefined) === (primera[k] || undefined)) ? primera[k] : undefined;
  return {
    tamano: igual('tamano'),
    color: igual('color'),
    negrita: letras.every((l) => l.negrita),
    cursiva: letras.every((l) => l.cursiva),
    subrayado: letras.every((l) => l.subrayado),
    tachado: letras.every((l) => l.tachado),
    subida: letras.every((l) => Math.sign(l.subida ?? 0) === Math.sign(primera.subida ?? 0))
      ? primera.subida
      : undefined,
  } as Partial<Letra>;
}

const centesimas = (v: number): number => Math.round(v * 100) / 100;

/** El espaciado de unos bloques y de esas letras suyas; en lo que no coinciden, sin definir. */
export function espaciadoDe(
  bloques: readonly TextoDePagina[],
  letras: readonly Letra[],
): { [k in keyof Espaciado]: number | undefined } {
  const comun = <T>(xs: readonly T[], de: (x: T) => number): number | undefined => {
    const [primero, ...resto] = xs.map((x) => centesimas(de(x)));
    return resto.every((v) => v === primero) ? primero : undefined;
  };
  return {
    renglones: comun(bloques, (b) => b.interlineado / b.tamano),
    entre_parrafos: comun(bloques, (b) => b.entre_parrafos ?? 0),
    entre_letras: comun(letras, (l) => l.entre_letras ?? 0),
    entre_palabras: comun(bloques, (b) => b.entre_palabras ?? 0),
    ancho_letra: comun(letras, (l) => l.ancho_letra ?? 100),
  };
}

/** Lo que cambia es del texto entero, aunque solo haya una parte seleccionada. */
export const esDeTodo = (c: CambioDeTexto): boolean =>
  c.alinear !== undefined ||
  c.renglones !== undefined ||
  c.entre_parrafos !== undefined ||
  c.entre_palabras !== undefined;

/** El de un texto que se añade, si no es el de siempre. */
function espaciadoNuevo(b: TextoDePagina): Espaciado {
  const renglones = b.interlineado / b.tamano;
  return {
    ...(Math.abs(renglones - INTERLINEADO_NUEVO) > 1e-6 ? { renglones } : {}),
    ...(b.entre_parrafos ? { entre_parrafos: b.entre_parrafos } : {}),
    ...(b.entre_letras ? { entre_letras: b.entre_letras } : {}),
    ...(b.entre_palabras ? { entre_palabras: b.entre_palabras } : {}),
    ...(b.ancho_letra ? { ancho_letra: b.ancho_letra } : {}),
  };
}

/** Las letras de esos caracteres; sin ninguno, las de donde está el cursor. */
export function letrasDe(tramos: readonly Tramo[], desde: number, hasta: number): readonly Tramo[] {
  const suyas = tramos.filter(
    (tr, i) => tr.hasta > desde && (tramos[i - 1]?.hasta ?? 0) < Math.max(hasta, desde + 1),
  );
  return suyas.length > 0 ? suyas : tramos.slice(-1);
}

/** Cómo queda un bloque entero con ese cambio, mientras el motor no lo dice. */
function bloqueCon(b: TextoDePagina, c: CambioDeTexto): TextoDePagina {
  const { mover: _, quitar: __, alinear, ancho, renglones, ...resto } = c;
  const { entre_parrafos, entre_palabras, ...letra } = resto;
  const tamano = c.tamano ?? b.tamano;
  const crece = tamano / b.tamano;
  // Lo que ocupa se queda como está: es lo que dice dónde empieza.
  return {
    ...conCambio(b, letra),
    interlineado: renglones ? renglones * tamano : b.interlineado * crece,
    entre_parrafos: entre_parrafos ?? (b.entre_parrafos ?? 0) * crece,
    entre_palabras: entre_palabras ?? (b.entre_palabras ?? 0) * crece,
    ...(alinear ? { alinear } : {}),
    ...(ancho ? { ancho } : {}),
  };
}

/**
 * Cuáles son ahora los que antes eran `ids`: los que ocupan su puesto en el orden de pintado.
 * Si no hay los mismos —uno movido se junta con su vecino, uno partido son dos—, el que empieza
 * más cerca de donde quedó cada uno.
 */
export function reencontrar(
  antes: readonly TextoDePagina[],
  ids: readonly string[],
  ahora: readonly TextoDePagina[],
  mover: readonly [number, number] = [0, 0],
): TextoDePagina[] {
  const out = new Set<TextoDePagina>();
  for (const id of ids) {
    const puesto = antes.findIndex((x) => x.id === id);
    const era = antes[puesto];
    if (!era) continue;
    let suyo = ahora[puesto];
    if (ahora.length !== antes.length) {
      const lejos = (x: TextoDePagina) =>
        Math.hypot(x.rect[0] - era.rect[0] - mover[0], x.rect[3] - era.rect[3] - mover[1]);
      suyo = ahora.toSorted((x, y) => lejos(x) - lejos(y))[0];
      if (suyo && lejos(suyo) > 2 * era.tamano) suyo = undefined;
    }
    if (suyo) out.add(suyo);
  }
  return [...out];
}

/** Los que no estaban igual antes: el que sale de unir varios, o los trozos de uno. */
export const losNuevos = (
  antes: readonly TextoDePagina[],
  ahora: readonly TextoDePagina[],
): TextoDePagina[] => {
  const como = (x: TextoDePagina) => `${x.rect.map(Math.round).join()} ${x.texto}`;
  const habia = new Set(antes.map(como));
  return ahora.filter((x) => !habia.has(como(x)));
};

/** Los ajustes de los textos nuevos: los últimos que se han puesto. */
type Ajustes = Required<Pick<Letra, 'tamano' | 'color' | 'negrita' | 'cursiva' | 'remate'>> &
  Pick<Letra, 'subrayado' | 'tachado'> & {
    alinear: Alinear;
  };
const DE_SERIE: Ajustes = {
  tamano: 12,
  color: '#000000',
  negrita: false,
  cursiva: false,
  remate: false,
  alinear: 'izquierda',
};

const NADA: Escrito = { texto: '', tramos: [] };

export function useTextos(p: {
  /** Con la herramienta puesta; sin ella no se pide nada. */
  activa: boolean;
  fuente: FuentePdf;
  clave: string;
  contenido: Contenido | null;
  paginaActual: number;
  trabajando: boolean;
  aplicar: (cuerpo: Record<string, unknown>, mensaje: string) => Promise<boolean>;
  onError: (mensaje: string) => void;
  /** Se ha dejado la herramienta y lo escrito no se ha podido guardar: hay que volver. */
  onVolver: () => void;
  t: ReturnType<typeof docsT>;
}): Textos {
  const { activa, fuente, clave, contenido, paginaActual, aplicar, onError, t } = p;
  const leer = useCallback(
    (paginas: string) => fuente.textos(paginas, clave || undefined).then((r) => r.textos ?? []),
    [fuente, clave],
  );
  const onNoLeido = useCallback(() => onError(t('pdf.edit.failed')), [onError, t]);
  const { de, todas, alDia, viejos, elegidos, elegir, guardar } = useDePagina<TextoDePagina>({
    activa,
    contenido,
    paginaActual,
    leer,
    onNoLeido,
    aplicar,
  });

  const [borrador, setBorrador] = useState<Borrador | null>(null);
  // El de ahora mismo, y lo escrito en él: se lee al guardar, no al pintar, y cada tecla no
  // vuelve a pintar el documento entero.
  const abierto = useRef<Borrador | null>(null);
  const escrito = useRef<Escrito>(NADA);
  const guardado = useRef('');
  const claves = useRef(0);
  const ajustes = useRef(DE_SERIE);
  const cola = useRef<Promise<unknown>>(Promise.resolve());
  const vivo = useRef({ elegidos, guardar, quieto: false });
  vivo.current = { elegidos, guardar, quieto: viejos || p.trabajando };

  const acciones = useMemo(() => {
    const abrir = (b: Borrador | null) => {
      abierto.current = b;
      setBorrador(b);
    };
    /** Un guardado detrás de otro: cada uno parte de lo que dejó el anterior. */
    const enCola = <T>(hacer: () => Promise<T>): Promise<T> => {
      const este = cola.current.then(hacer);
      cola.current = este.catch(() => undefined);
      return este;
    };
    const hayCambios = () =>
      abierto.current !== null &&
      (abierto.current.bloque.id
        ? escrito.current.texto !== guardado.current
        : escrito.current.texto.trim() !== '');

    /** Guarda el abierto, con otra letra si se dice, y deja elegido `luego`. */
    const guardarAbierto = async (
      cambio: CambioDeTexto = {},
      parte?: readonly [number, number],
      luego?: Elegidos | null,
    ): Promise<boolean> => {
      const b = abierto.current;
      if (!b) return true;
      const { bloque } = b;
      const { pagina, id } = bloque;
      const { texto } = escrito.current;
      const antes = alDia(pagina);
      if (!antes) return false; // se está volviendo a leer
      // Si el documento ha cambiado por otro lado, ese `id` puede ser ya de otro.
      const este =
        antes.find((x) => x.id === id && x.texto === bloque.texto) ??
        antes.find((x) => x.texto === bloque.texto);
      if (id && !este) {
        onError(t('pdf.error.apply'));
        return false;
      }
      const datos = este
        ? {
            pagina,
            ids: [este.id],
            ...(texto !== bloque.texto ? { texto } : {}),
            ...cambio,
            ...(parte ? { desde: parte[0], hasta: parte[1] } : {}),
          }
        : {
            pagina,
            rect: bloque.rect,
            texto,
            tamano: bloque.tamano,
            color: bloque.color,
            negrita: bloque.negrita,
            cursiva: bloque.cursiva,
            fuente: bloque.remate ? 'remate' : 'sans',
            alinear: bloque.alinear,
            ...(bloque.subrayado ? { subrayado: true } : {}),
            ...(bloque.tachado ? { tachado: true } : {}),
            ...espaciadoNuevo(bloque),
          };
      const quitado = texto.trim() === '';
      let suyo: TextoDePagina | undefined;
      const bien = await vivo.current.guardar(
        { op: este ? 'editar-bloque' : 'poner-texto', datos },
        t('pdf.saved.annotated'),
        pagina,
        (ahora) => {
          // El nuevo se pinta el último.
          if (!quitado) suyo = este ? reencontrar(antes, [este.id], ahora)[0] : ahora.at(-1);
          if (luego === undefined) return suyo ? [suyo] : [];
          if (luego?.pagina !== pagina) return [];
          const quedan = quitado ? antes.filter((x) => x !== este) : antes;
          return reencontrar(quedan, luego.ids, ahora);
        },
      );
      if (!bien) return false;
      if (luego && luego.pagina !== pagina) elegir(luego);
      guardado.current = texto;
      // Lo que se siga escribiendo va sobre el de ahora.
      if (suyo && abierto.current?.clave === b.clave) abrir({ ...abierto.current, bloque: suyo });
      return true;
    };

    const cambiarAbierto = async (cambio: CambioDeTexto, parte?: readonly [number, number]) => {
      if (cambio.quitar) {
        const { current: loEscrito } = escrito;
        escrito.current = NADA;
        const bien = await cerrar(null);
        if (!bien) escrito.current = loEscrito;
        return bien;
      }
      const b = abierto.current;
      if (!b) return false;
      // Uno nuevo va todo con la misma letra: para cambiar una parte, antes tiene que estar.
      if (!b.bloque.id && parte && !(await guardarAbierto())) return false;
      const este = abierto.current;
      if (!este) return false;
      const antes = { bloque: este.bloque, tramos: escrito.current.tramos };
      const [desde, hasta] = parte ?? [0, Infinity];
      escrito.current = {
        ...escrito.current,
        tramos: tramosCon(antes.tramos, desde, hasta, cambio, este.bloque.tamano),
      };
      abrir({
        ...este,
        version: este.version + 1,
        bloque: parte ? este.bloque : bloqueCon(este.bloque, cambio),
      });
      if (!este.bloque.id) return true;
      if (await guardarAbierto(cambio, parte)) return true;
      if (abierto.current?.clave === este.clave) {
        escrito.current = { ...escrito.current, tramos: antes.tramos };
        abrir({ ...abierto.current, version: abierto.current.version + 1, bloque: antes.bloque });
      }
      return false;
    };

    const cerrar = (luego?: Elegidos | null) =>
      enCola(async () => {
        const b = abierto.current;
        if (!b) return true;
        const { texto } = escrito.current;
        if (hayCambios()) {
          if (!(await guardarAbierto({}, undefined, luego))) return false;
        } else if (luego !== undefined) elegir(luego);
        // Lo que se haya tecleado mientras se guardaba sigue abierto.
        if (abierto.current?.clave === b.clave && escrito.current.texto === texto) abrir(null);
        return true;
      });

    const cambiar = async (cambio: CambioDeTexto, parte?: readonly [number, number]) => {
      const { tamano, color, negrita, cursiva, fuente: letra, alinear } = cambio;
      const { subrayado, tachado } = cambio;
      const nuevos = { tamano, color, negrita, cursiva, subrayado, tachado, alinear };
      ajustes.current = {
        ...ajustes.current,
        ...(Object.fromEntries(
          Object.entries(nuevos).filter(([, v]) => v !== undefined),
        ) as Partial<Ajustes>),
        ...(letra ? { remate: letra === 'remate' } : {}),
      };
      if (abierto.current) {
        return cambio.quitar ? cambiarAbierto(cambio) : enCola(() => cambiarAbierto(cambio, parte));
      }
      const { elegidos: estos } = vivo.current;
      return estos !== null && cambiarEstos(estos, cambio);
    };

    const cambiarEstos = async (estos: Elegidos, cambio: CambioDeTexto): Promise<boolean> => {
      if (enVariasPaginas(estos)) {
        const refs = refsDe(estos);
        if (cambio.hacer === 'enlazar') {
          const antes = alDia(estos.pagina);
          if (!antes) return false;
          const primero = refs[0]!;
          const bien = await vivo.current.guardar(
            {
              op: 'editar-bloque',
              datos: {
                pagina: primero.pagina,
                paginas: refs.map((r) => r.pagina),
                ids: refs.map((r) => r.id),
                ...cambio,
              },
            },
            t('pdf.saved.annotated'),
            estos.pagina,
            (ahora) => reencontrar(antes, estos.ids, ahora),
          );
          return bien !== null;
        }
        // Resto de cambios (soltar, quitar, trazar, estilo): página a página en el orden elegido.
        const porPagina = new Map<number, string[]>();
        for (const r of refs) {
          const lista = porPagina.get(r.pagina) ?? [];
          lista.push(r.id);
          porPagina.set(r.pagina, lista);
        }
        for (const [pagina, ids] of porPagina) {
          const antes = alDia(pagina);
          if (!antes) return false;
          const bien = await vivo.current.guardar(
            { op: 'editar-bloque', datos: { pagina, ids, ...cambio } },
            t('pdf.saved.annotated'),
            pagina,
            (ahora) => {
              if (cambio.quitar || cambio.hacer === 'trazar') return [];
              return reencontrar(antes, ids, ahora, cambio.mover);
            },
          );
          if (bien === null) return false;
        }
        return true;
      }
      const antes = alDia(estos.pagina);
      if (!antes) return false;
      const bien = await vivo.current.guardar(
        { op: 'editar-bloque', datos: { pagina: estos.pagina, ids: estos.ids, ...cambio } },
        t('pdf.saved.annotated'),
        estos.pagina,
        (ahora) => {
          if (cambio.quitar || cambio.hacer === 'trazar') return [];
          if (cambio.hacer === 'unir' || cambio.hacer === 'partir') return losNuevos(antes, ahora);
          return reencontrar(antes, estos.ids, ahora, cambio.mover);
        },
      );
      return bien !== null;
    };

    const acomodar = (movimientos: readonly { id: string; mover: [number, number] }[]) =>
      enCola(async () => {
        const { elegidos: estos } = vivo.current;
        if (!estos || enVariasPaginas(estos)) return false;
        const utiles = movimientos.filter(
          ({ mover: [dx, dy] }) => Math.abs(dx) > 1e-6 || Math.abs(dy) > 1e-6,
        );
        if (utiles.length === 0) return true;
        // Si todos los bloques elegidos se corren exactamente lo mismo, basta un solo guardado.
        const [primero] = utiles;
        const mismoSalto =
          utiles.length === estos.ids.length &&
          utiles.every(
            ({ mover: [dx, dy] }) =>
              Math.abs(dx - primero!.mover[0]) < 1e-6 && Math.abs(dy - primero!.mover[1]) < 1e-6,
          );
        if (mismoSalto) return cambiarEstos(estos, { mover: primero!.mover });
        // Cada bloque con desplazamiento propio: uno a uno, reencontrando el resto tras cada paso.
        const pagina = estos.pagina;
        const deltas = new Map(utiles.map((m) => [m.id, m.mover]));
        let actuales = [...estos.ids];
        let pendientes = utiles.map((m) => m.id);
        while (pendientes.length > 0) {
          const antes = alDia(pagina);
          if (!antes) return false;
          const id = pendientes[0]!;
          const mover = deltas.get(id)!;
          let mapaIds = new Map<string, string>();
          const bien = await vivo.current.guardar(
            { op: 'editar-bloque', datos: { pagina, ids: [id], mover } },
            t('pdf.saved.annotated'),
            pagina,
            (ahora) => {
              mapaIds = new Map();
              const quedan: TextoDePagina[] = [];
              for (const k of actuales) {
                const paso = k === id ? mover : ([0, 0] as const);
                const hallado = reencontrar(antes, [k], ahora, paso)[0];
                if (hallado) {
                  mapaIds.set(k, hallado.id);
                  quedan.push(hallado);
                }
              }
              return quedan;
            },
          );
          if (bien === null) return false;
          const siguienteDeltas = new Map<string, [number, number]>();
          for (const restoId of pendientes.slice(1)) {
            const nuevoId = mapaIds.get(restoId);
            if (nuevoId) siguienteDeltas.set(nuevoId, deltas.get(restoId)!);
          }
          deltas.clear();
          for (const [k, v] of siguienteDeltas) deltas.set(k, v);
          actuales = actuales
            .map((k) => mapaIds.get(k))
            .filter((k): k is string => k !== undefined);
          pendientes = [...siguienteDeltas.keys()];
        }
        return true;
      });

    const partir = (en: number) =>
      enCola(async () => {
        const { texto } = escrito.current;
        if (hayCambios() && !(await guardarAbierto())) return false;
        const suyo = abierto.current?.bloque;
        // Lo que se haya tecleado mientras se guardaba sigue abierto.
        if (!suyo?.id || escrito.current.texto !== texto) return false;
        abrir(null);
        return cambiarEstos({ pagina: suyo.pagina, ids: [suyo.id] }, { hacer: 'partir', en: [en] });
      });

    const soltar = () => {
      if (abierto.current) void cerrar(null);
      else elegir(null);
    };
    const quieto = () => abierto.current !== null || vivo.current.quieto;
    const empezar = (bloque: TextoDePagina, punto?: Borrador['punto']) => {
      escrito.current = { texto: bloque.texto, tramos: tramosDe(bloque) };
      guardado.current = limpio(bloque.texto);
      claves.current += 1;
      abrir({ clave: claves.current, bloque, version: 0, punto });
    };

    return {
      cambiar,
      acomodar,
      partir,
      cerrar,
      hayCambios,
      escribir: (bloque: TextoDePagina, punto?: Borrador['punto']) => {
        if (quieto() || bloque.solo_mover) return;
        elegir({ pagina: bloque.pagina, ids: [bloque.id] });
        empezar(bloque, punto);
      },
      nuevo: (pagina: Pagina, caja: Caja) => {
        const ocupado = quieto();
        const habia = vivo.current.elegidos !== null;
        soltar();
        // El clic que suelta lo elegido, o guarda lo escrito, no añade otro.
        if (ocupado || (habia && caja.ancho === 0)) return;
        const { alinear, ...letra } = ajustes.current;
        const alto = (SOBRE_LA_BASE + BAJO_LA_BASE) * letra.tamano;
        empezar({
          ...letra,
          id: '',
          pagina: pagina.numero - 1,
          texto: '',
          // Un clic lo pone a su altura; un arrastre, desde donde empezó.
          rect: rectEnPDF(pagina, { ...caja, y: caja.y - (caja.ancho > 0 ? 0 : alto / 2), alto }),
          ancho: caja.ancho,
          alto,
          interlineado: INTERLINEADO_NUEVO * letra.tamano,
          // Sin anchura no hay columna en la que alinearlo.
          alinear: caja.ancho > 0 ? alinear : 'izquierda',
        });
      },
      escrito: () => escrito.current,
      anotar: (e: Escrito) => {
        escrito.current = e;
      },
      cancelar: () => abrir(null),
      soltar,
    };
  }, [alDia, elegir, onError, t]);

  // Con otra herramienta, lo escrito se guarda; si no se puede, no se pierde.
  const volver = useRef(p.onVolver);
  volver.current = p.onVolver;
  useEffect(() => {
    if (!activa && abierto.current)
      void acciones.cerrar(null).then((bien) => bien || volver.current());
  }, [activa, acciones]);

  return { de, todos: todas, viejos, elegidos, elegir, borrador, ...acciones };
}
