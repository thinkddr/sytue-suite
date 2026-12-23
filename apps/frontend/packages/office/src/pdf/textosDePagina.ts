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
import { useDePagina, type DePagina, type Elegidos } from './dePagina';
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
  alinear: Alinear;
  /** Por qué no se puede reescribir. */
  solo_mover?: 'letras' | 'escritura';
  /** Si no va todo con la misma letra. */
  tramos?: readonly Tramo[];
}

export interface CambioDeLetra {
  tamano?: number;
  color?: string;
  negrita?: boolean;
  cursiva?: boolean;
  /** Otra letra, con remates o sin ellos. */
  fuente?: 'sans' | 'remate';
}

/** Lo que se les hace a los elegidos (`CambioDeTextoPuesto` del motor). */
export interface CambioDeTexto extends CambioDeLetra {
  /** Lo que se corren, en puntos del PDF. */
  mover?: [number, number];
  ancho?: number;
  alinear?: Alinear;
  quitar?: boolean;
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

export interface Textos {
  /** Los de una página; sin definir, aún no se saben. */
  de: (pagina: number) => readonly TextoDePagina[] | undefined;
  /** Los que se ven son los del documento de antes de guardar: no se tocan todavía. */
  viejos: boolean;
  elegidos: Elegidos | null;
  elegir: (e: Elegidos | null) => void;
  /** Cambia los elegidos o, escribiendo, el que está abierto; con `parte`, solo esos caracteres. */
  cambiar: (cambio: CambioDeTexto, parte?: readonly [number, number]) => Promise<boolean>;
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
  return { tamano, color, fuente, negrita, cursiva, remate, ancho_fijo } as Letra;
}

/** Esa letra, cambiada. */
export function conCambio<T extends Letra>(l: T, c: CambioDeLetra): T {
  const { fuente, ...resto } = c;
  return {
    ...l,
    ...resto,
    ...(c.tamano && l.subida ? { subida: (l.subida * c.tamano) / l.tamano } : {}),
    ...(fuente ? { fuente: undefined, remate: fuente === 'remate', ancho_fijo: false } : {}),
  };
}

/** Los tramos con otra letra de un carácter a otro. */
export function tramosCon(
  tramos: readonly Tramo[],
  desde: number,
  hasta: number,
  cambio: CambioDeLetra,
): Tramo[] {
  const out: Tramo[] = [];
  let ini = 0;
  for (const tr of tramos) {
    const a = Math.min(Math.max(desde, ini), tr.hasta);
    const b = Math.max(Math.min(hasta, tr.hasta), a);
    if (a > ini) out.push({ ...tr, hasta: a });
    if (b > a) out.push({ ...conCambio(tr, cambio), hasta: b });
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
  } as Partial<Letra>;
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
  const { mover: _, quitar: __, alinear, ancho, ...letra } = c;
  // Lo que ocupa se queda como está: es lo que dice dónde empieza.
  return {
    ...conCambio(b, letra),
    interlineado: (b.interlineado * (c.tamano ?? b.tamano)) / b.tamano,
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

/** Los ajustes de los textos nuevos: los últimos que se han puesto. */
type Ajustes = Required<Pick<Letra, 'tamano' | 'color' | 'negrita' | 'cursiva' | 'remate'>> & {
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
  const { de, alDia, viejos, elegidos, elegir, guardar } = useDePagina<TextoDePagina>({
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
        tramos: tramosCon(antes.tramos, desde, hasta, cambio),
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
      const nuevos = { tamano, color, negrita, cursiva, alinear };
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
      const antes = estos && alDia(estos.pagina);
      if (!antes) return false;
      const bien = await vivo.current.guardar(
        { op: 'editar-bloque', datos: { ...estos, ...cambio } },
        t('pdf.saved.annotated'),
        estos.pagina,
        (ahora) => (cambio.quitar ? [] : reencontrar(antes, estos.ids, ahora, cambio.mover)),
      );
      return bien !== null;
    };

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

  return { de, viejos, elegidos, elegir, borrador, ...acciones };
}
