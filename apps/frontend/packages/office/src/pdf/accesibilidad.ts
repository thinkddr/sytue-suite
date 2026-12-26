/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las etiquetas de un PDF: lo que se encuentra quien lo lee con un lector de pantalla, lo que
 * le falta y cómo se corrige. Las lee y las escribe el motor (`pdfaccesible.go`); aquí se
 * recorren, se dice adónde va cada cosa al moverla y se guarda lo escrito.
 *
 * El `id` de un elemento es su camino en el árbol («0.2.1»), así que cambia al mover o quitar
 * otro: los cambios van de uno en uno y después de uno de esos se vuelve a leer.
 */
import { useUltimo } from '@sytue/ui';
import { useEffect, useLayoutEffect, useRef, useState } from 'preact/hooks';
import type { DocsKey, docsT } from '../i18n';
import { ErrorPDF, type Contenido } from './api';
import { mensajeDeError } from './errores';
import type { FuentePdf } from './fuente';

export interface ElementoAccesible {
  id: string;
  /** El estándar: «P», «H1», «Figure»… */
  tipo: string;
  prof: number;
  /** Desde cero, o -1 si no está en ninguna. */
  pagina: number;
  /** Lo que ocupa en ella: [x0, y0, x1, y1] en puntos del PDF. */
  caja: [number, number, number, number];
  /** Lo que dice él, sin lo de los que lleva dentro. */
  texto?: string;
  alt?: string;
  idioma?: string;
  /** Es parte de una tabla, de una lista o de un formulario: no cambia de tipo. */
  fijo?: boolean;
  /** Lleva un enlace o un campo de formulario, él o lo que tiene dentro. */
  interactivo?: boolean;
}

export interface ProblemaAccesible {
  codigo: string;
  /** Desde cero, o -1 si es de todo el documento. */
  pagina: number;
  elemento?: string;
  detalle?: string;
}

export interface InformeDeAccesibilidad {
  etiquetado: boolean;
  idioma: string;
  titulo: string;
  problemas: ProblemaAccesible[];
  /** En orden de lectura. */
  elementos: ElementoAccesible[];
  /** Hay más de los que se dicen. */
  recortado?: boolean;
}

export interface CambioDeElemento {
  id: string;
  tipo?: string;
  alt?: string;
  /** Es un adorno: deja de leerse. */
  adorno?: boolean;
  /** Al lado de cuál se pone, y a qué lado. */
  junto?: string;
  donde?: 'delante' | 'detras';
}

export interface CambiosDeEtiquetas {
  titulo?: string;
  idioma?: string;
  elementos?: CambioDeElemento[];
}

/** Lo que dice el motor que falta, en el orden en que se enseña. */
export const PROBLEMAS: Readonly<Record<string, DocsKey>> = {
  sinTitulo: 'pdf.access.noTitle',
  sinIdioma: 'pdf.archive.noLang',
  lecturaProhibida: 'pdf.access.noReading',
  paginaSinTexto: 'pdf.access.imageOnly',
  textoIlegible: 'pdf.access.illegible',
  imagenSinAlternativo: 'pdf.archive.noAltText',
  campoSinNombre: 'pdf.access.fieldName',
  contenidoSinEtiquetar: 'pdf.access.unmarked',
  anotacionSinEtiquetar: 'pdf.access.unmarkedAnnots',
  sinOrdenDeTabulador: 'pdf.access.tabOrder',
  tituloSaltado: 'pdf.access.heading',
  tablaMalFormada: 'pdf.access.table',
  tablaSinCabecera: 'pdf.access.tableHeader',
  tablaIrregular: 'pdf.access.tableRows',
  listaMalFormada: 'pdf.access.list',
  sinMarcadores: 'pdf.access.noBookmarks',
};

/** Los que se dicen en pantalla de cada tipo; de los demás, su etiqueta tal cual. */
const NOMBRES: Readonly<Record<string, DocsKey>> = {
  P: 'group.paragraph',
  H1: 'style.h1',
  H2: 'style.h2',
  H3: 'style.h3',
  H4: 'style.h4',
  H5: 'style.h5',
  H6: 'style.h6',
  BlockQuote: 'style.quote',
  Caption: 'pdf.access.type.caption',
  Code: 'scripts.code',
  Figure: 'group.image',
  Formula: 'cf.formula',
  Note: 'pdf.access.type.note',
  Div: 'pdf.access.type.group',
  Table: 'settings.table',
  TR: 'common.row',
  TH: 'pdf.access.type.headerCell',
  TD: 'mobile.cell',
  L: 'smartart.list',
  LI: 'pdf.access.type.listItem',
  Link: 'group.link',
  Form: 'common.field',
  Annot: 'drawing.comment.label',
  TOC: 'group.index',
  Document: 'pdf.access.type.document',
};

/** Los que puede ser un trozo suelto. Una celda solo es de encabezado o no. */
const SUELTOS = 'P H1 H2 H3 H4 H5 H6 BlockQuote Caption Code Figure Formula Note Div'.split(' ');
const CELDAS = ['TH', 'TD'];

export function nombreDeTipo(tipo: string, t: ReturnType<typeof docsT>): string {
  const clave = NOMBRES[tipo];
  return clave ? t(clave) : tipo;
}

/** Qué se le puede poner, con el suyo entre ellos. */
export function tiposPara(e: ElementoAccesible): readonly string[] {
  if (e.fijo) return [e.tipo];
  const suyos = CELDAS.includes(e.tipo) ? CELDAS : SUELTOS;
  return suyos.includes(e.tipo) ? suyos : [e.tipo, ...suyos];
}

export const seDescribe = (e: ElementoAccesible): boolean =>
  e.tipo === 'Figure' || e.tipo === 'Formula';

export const padreDe = (id: string): string => id.slice(0, Math.max(0, id.lastIndexOf('.')));
const hermanoDe = (id: string, n: number): string => {
  const padre = padreDe(id);
  return padre === '' ? String(n) : `${padre}.${n}`;
};
const puestoDe = (id: string): number => Number(id.slice(id.lastIndexOf('.') + 1));

/** Dónde acaba lo que lleva dentro el que está en ese puesto de la lista. */
function finDe(elementos: readonly ElementoAccesible[], i: number): number {
  let j = i + 1;
  while (j < elementos.length && elementos[j]!.prof > elementos[i]!.prof) j++;
  return j;
}

/** Lo que dice un elemento, o lo que se dice en vez de enseñarlo; si nada, lo de dentro. */
export function queDice(elementos: readonly ElementoAccesible[], i: number): string {
  const e = elementos[i];
  if (!e) return '';
  if (e.alt || e.texto) return e.alt || e.texto || '';
  let todo = '';
  // Con unos pocos basta para saber cuál es: un documento entero lleva miles.
  for (const x of elementos.slice(i + 1, i + 40)) {
    if (x.prof <= e.prof || todo.length > 80) break;
    todo += ` ${x.alt || x.texto || ''}`;
  }
  return todo.replace(/\s+/g, ' ').trim();
}

/** Lo que no sale de su padre, y lo que solo lleva lo suyo dentro. */
const ATADOS = 'Document TR TH TD THead TBody TFoot LI Lbl LBody TOCI'.split(' ');
const SOLO_LO_SUYO = 'Table TR THead TBody TFoot L TOC'.split(' ');

/**
 * Al subirlo o bajarlo, al lado de cuál va: del hermano de antes o del de después y, si no hay,
 * de su padre. `null` si no se puede.
 */
export function haciaDonde(
  { elementos, recortado }: InformeDeAccesibilidad,
  id: string,
  sentido: -1 | 1,
): Required<Pick<CambioDeElemento, 'junto' | 'donde'>> | null {
  const i = elementos.findIndex((x) => x.id === id);
  const e = elementos[i];
  if (!e || e.tipo === 'Document') return null;
  const donde = sentido < 0 ? 'delante' : 'detras';
  const hermano = hermanoDe(id, puestoDe(id) + sentido);
  if (elementos.some((x) => x.id === hermano)) return { junto: hermano, donde };
  // Detrás del último que se dice puede haber más.
  if (sentido > 0 && recortado && finDe(elementos, i) === elementos.length) return null;
  const padre = padreDe(id);
  const abuelo = elementos.find((x) => x.id === padreDe(padre));
  if (!abuelo || ATADOS.includes(e.tipo) || SOLO_LO_SUYO.includes(abuelo.tipo)) return null;
  return { junto: padre, donde };
}

/** El `id` que tiene en su sitio nuevo lo que se ha puesto al lado de `junto`. */
export function puestoNuevo(id: string, junto: string, donde: 'delante' | 'detras'): string {
  const n = traducir(junto, id, null);
  return donde === 'delante' ? n : hermanoDe(n, puestoDe(n) + 1);
}

/**
 * El mismo elemento en otra lectura del documento, por lo que ocupa: si ha cambiado por otro
 * lado (al deshacer, o en otra ventana), con su `id` puede haber otro.
 */
export function elMismo(
  id: string,
  antes: readonly ElementoAccesible[],
  ahora: readonly ElementoAccesible[],
): string | undefined {
  const e = antes.find((x) => x.id === id);
  if (!e) return undefined;
  const ocupa = (x: ElementoAccesible) => `${x.pagina} ${x.caja.join(' ')}`;
  const suyos = ahora.filter((x) => ocupa(x) === ocupa(e));
  return (suyos.find((x) => x.id === id) ?? suyos.find((x) => x.tipo === e.tipo))?.id;
}

/** Cómo se llama ahora un elemento, tras sacar `quitado` y ponerlo en `puesto` (o en ninguno). */
export function traducir(id: string, quitado: string, puesto: string | null): string {
  if (puesto !== null && (id === quitado || id.startsWith(`${quitado}.`))) {
    return puesto + id.slice(quitado.length);
  }
  const mover = (x: string, sitio: string, cuanto: -1 | 1): string => {
    const padre = padreDe(sitio);
    const delante = padre === '' ? '' : `${padre}.`;
    if (!x.startsWith(delante)) return x;
    const [suyo = '', ...resto] = x.slice(delante.length).split('.');
    const n = Number(suyo);
    // Al sacarlo suben los de detrás; al ponerlo bajan él y los de detrás.
    if (cuanto < 0 ? n <= puestoDe(sitio) : n < puestoDe(sitio)) return x;
    return delante + [n + cuanto, ...resto].join('.');
  };
  const sin = mover(id, quitado, -1);
  return puesto === null ? sin : mover(sin, puesto, 1);
}

/** La siguiente imagen a la que le falta la descripción, dando la vuelta al llegar al final. */
export function siguienteSinDescribir(
  { elementos, problemas }: InformeDeAccesibilidad,
  desde: string | null,
  escritas: ReadonlyMap<string, string> = new Map(),
): string | null {
  const faltan = new Set(
    problemas.filter((x) => x.codigo === 'imagenSinAlternativo').map((x) => x.elemento),
  );
  const falta = (e: ElementoAccesible) =>
    faltan.has(e.id) && !(escritas.get(e.id) ?? e.alt ?? '').trim();
  const aqui = elementos.findIndex((x) => x.id === desde);
  const orden = [...elementos.slice(aqui + 1), ...elementos.slice(0, Math.max(0, aqui))];
  return orden.find(falta)?.id ?? null;
}

/** Los que solo juntan a otros: en la página se enseña lo que llevan. */
const GRUPOS = 'Document DocumentFragment Part Art Sect Div NonStruct Private'.split(' ');

/**
 * Un adorno no se lee. Una celda sí, o su fila dejaría de cuadrar; y un apartado entero no lo
 * es: de un clic se perdería todo lo que lleva. Ni lo que lleva un enlace o un campo.
 */
export const puedeSerAdorno = (elementos: readonly ElementoAccesible[], i: number): boolean => {
  const e = elementos[i];
  return e !== undefined && !e.interactivo && !CELDAS.includes(e.tipo) && !junta(elementos, i);
};
const junta = (elementos: readonly ElementoAccesible[], i: number): boolean => {
  const e = elementos[i]!;
  return GRUPOS.includes(e.tipo) && (elementos[i + 1]?.prof ?? 0) > e.prof;
};

export interface Bloque {
  e: ElementoAccesible;
  /** Por dónde va en la lectura de su página, desde uno. */
  n: number;
  /** Lo que ocupa en esa página, que puede no ser la primera en la que está. */
  caja: ElementoAccesible['caja'];
}

/** Los de primer nivel de cada página, numerados en el orden en que se leen. */
export function bloquesPorPagina(
  elementos: readonly ElementoAccesible[],
): ReadonlyMap<number, Bloque[]> {
  const out = new Map<number, Bloque[]>();
  let bloque: ElementoAccesible | null = null;
  const ocupa = (e: ElementoAccesible, { pagina, caja }: ElementoAccesible) => {
    if (pagina < 0) return;
    const suyos = out.get(pagina) ?? [];
    out.set(pagina, suyos);
    const ya = suyos.at(-1);
    if (ya?.e !== e) {
      suyos.push({ e, n: suyos.length + 1, caja });
      return;
    }
    const [a, b, c, d] = ya.caja;
    ya.caja = [
      Math.min(a, caja[0]),
      Math.min(b, caja[1]),
      Math.max(c, caja[2]),
      Math.max(d, caja[3]),
    ];
  };
  elementos.forEach((e, i) => {
    // Una tabla o una lista que sigue en otra página se ve también en ella: por lo que lleva.
    if (bloque && e.prof > bloque.prof) return ocupa(bloque, e);
    bloque = junta(elementos, i) ? null : e;
    if (bloque) ocupa(e, e);
  });
  return out;
}

/**
 * El informe con lo escrito ya puesto, y sin los problemas que eso arregla. De tipo se cambia,
 * pero lo que eso arregla hay que leerlo; y lo que cambia de sitio, entero.
 */
export function conCambios(
  i: InformeDeAccesibilidad,
  c: CambiosDeEtiquetas,
): InformeDeAccesibilidad {
  const de = new Map((c.elementos ?? []).map((x) => [x.id, x]));
  const elementos = i.elementos.map((e) => {
    const { tipo = e.tipo, alt = e.alt ?? '' } = de.get(e.id) ?? {};
    return de.has(e.id) ? { ...e, tipo, alt } : e;
  });
  const { titulo = i.titulo, idioma = i.idioma } = c;
  const problemas = i.problemas.filter(
    (x) =>
      !(x.codigo === 'imagenSinAlternativo' && de.get(x.elemento ?? '')?.alt) &&
      !(x.codigo === 'sinTitulo' && c.titulo) &&
      !(x.codigo === 'sinIdioma' && c.idioma),
  );
  // Y los que se le ponen al quitarlo.
  if (c.titulo === '') problemas.push({ codigo: 'sinTitulo', pagina: -1 });
  if (c.idioma === '') problemas.push({ codigo: 'sinIdioma', pagina: -1 });
  for (const e of elementos)
    if (de.get(e.id)?.alt === '' && e.pagina >= 0)
      problemas.push({ codigo: 'imagenSinAlternativo', pagina: e.pagina, elemento: e.id });
  return { ...i, titulo, idioma, elementos, problemas };
}

/** Lo escrito en el panel y todavía sin guardar. */
interface Escrito {
  titulo?: string | undefined;
  idioma?: string | undefined;
  /** Por el `id` de cada imagen. */
  alt: Map<string, string>;
}

export interface EstadoDeEtiquetas {
  informe: InformeDeAccesibilidad | null;
  elegido: ElementoAccesible | null;
  /** Cuenta las veces que se ha pedido ver el elegido: la página va a él. */
  visita: number;
  leyendo: boolean;
  /** Por qué no se ha podido leer. */
  fallo: string;
  /** Se está cambiando algo de sitio: hasta que se lea, los `id` no valen. */
  moviendo: boolean;
  etiquetando: boolean;
  hayEscrito: boolean;
  /** Con las cajas puestas en la página, los de cada una. */
  bloques: ReadonlyMap<number, Bloque[]> | null;
}

interface Con {
  fuente: FuentePdf;
  clave: string;
  /**
   * Da el documento como queda, o `null`. `alFallar` se llama si no se ha podido; si la persona
   * ha dicho que no, no.
   */
  aplicar: (
    cuerpo: Record<string, unknown>,
    mensaje: string,
    alFallar: (e: unknown) => void,
  ) => Promise<Contenido | null>;
  t: ReturnType<typeof docsT>;
}

/**
 * Vive fuera de los componentes, y cada uno mira lo suyo (`useDe`): elegir un elemento no vuelve
 * a pintar el documento entero, que puede tener cientos de páginas.
 */
function crearEtiquetas(con: { readonly current: Con }) {
  let estado: EstadoDeEtiquetas = {
    informe: null,
    elegido: null,
    visita: 0,
    leyendo: false,
    fallo: '',
    moviendo: false,
    etiquetando: false,
    hayEscrito: false,
    bloques: null,
  };
  const oyentes = new Set<() => void>();
  const poner = (mas: Partial<EstadoDeEtiquetas>): void => {
    const antes = estado;
    estado = { ...antes, ...mas };
    if (estado.bloques && estado.informe !== antes.informe)
      estado.bloques = bloquesPorPagina(estado.informe?.elementos ?? []);
    for (const oir of oyentes) oir();
  };

  const escrito: Escrito = { alt: new Map() };
  let cola: Promise<unknown> = Promise.resolve();
  /** Los cambios van de uno en uno: cada uno parte de lo que dejó el anterior. */
  const enCola = <T>(hacer: () => Promise<T>): Promise<T> => {
    const este = cola.then(hacer);
    cola = este.catch(() => undefined);
    return este;
  };
  let lectura = 0;
  /** Los documentos que han dejado los cambios de aquí, que ya se ocupan de leer lo suyo. */
  const propios = new WeakSet<Contenido>();

  /** `seguir` dice cómo se llama ahora un elemento, si sigue estando. */
  const releer = async (
    seguir: (id: string, nuevo: InformeDeAccesibilidad) => string | undefined = (id, nuevo) =>
      elMismo(id, estado.informe?.elementos ?? [], nuevo.elementos),
  ): Promise<void> => {
    const esta = ++lectura;
    poner({ leyendo: true });
    try {
      const { fuente, clave } = con.current;
      const nuevo = await fuente.accesibilidad(clave || undefined);
      if (esta !== lectura) return;
      const suyo = estado.elegido && seguir(estado.elegido.id, nuevo);
      const elegido = nuevo.elementos.find((x) => x.id === suyo) ?? null;
      escrito.alt = new Map(
        [...escrito.alt].flatMap(([id, texto]) => {
          const ahora = seguir(id, nuevo);
          return ahora === undefined ? [] : [[ahora, texto]];
        }),
      );
      poner({ informe: nuevo, elegido, fallo: '' });
      poner({ hayEscrito: hayCambios() });
    } catch (e) {
      if (esta === lectura) poner({ fallo: mensajeDeError(e, con.current.t, 'pdf.error.open') });
    } finally {
      if (esta === lectura) poner({ leyendo: false });
    }
  };

  /** De lo escrito, lo que de verdad cambia algo. */
  const porGuardar = (): CambiosDeEtiquetas => {
    const { titulo, idioma, alt } = escrito;
    const { informe: i } = estado;
    if (!i) return {};
    const elementos =
      alt.size === 0
        ? []
        : i.elementos.flatMap((e) => {
            const nuevo = alt.get(e.id)?.trim();
            return nuevo === undefined || nuevo === (e.alt ?? '') ? [] : [{ id: e.id, alt: nuevo }];
          });
    return {
      ...(titulo !== undefined && titulo.trim() !== i.titulo ? { titulo: titulo.trim() } : {}),
      ...(idioma !== undefined && idioma !== i.idioma ? { idioma } : {}),
      ...(elementos.length > 0 ? { elementos } : {}),
    };
  };
  const hayCambios = (): boolean => Object.keys(porGuardar()).length > 0;

  const aplicar = async (
    cuerpo: Record<string, unknown>,
    mensaje: DocsKey,
  ): Promise<{ bien: boolean; falla: boolean; error?: unknown }> => {
    let falla = false;
    let error: unknown;
    const queda = await con.current.aplicar(cuerpo, con.current.t(mensaje), (e) => {
      falla = true;
      error = e;
    });
    if (queda) propios.add(queda);
    return { bien: queda !== null, falla, error };
  };

  /** Guarda lo escrito y, con ello, ese cambio. */
  const mandar = async (mas?: CambioDeElemento, conTitulo = false): Promise<boolean> => {
    const mandado = { ...escrito, alt: [...escrito.alt] };
    const datos = porGuardar();
    if (conTitulo) datos.titulo ??= estado.informe?.titulo ?? '';
    if (mas) {
      const todos = datos.elementos ?? [];
      const suyo = todos.find((x) => x.id === mas.id);
      datos.elementos = [...todos.filter((x) => x !== suyo), { ...suyo, ...mas }];
    }
    const nada = Object.keys(datos).length === 0;
    const { bien, falla, error } = nada
      ? { bien: true, falla: false, error: undefined }
      : await aplicar({ op: 'etiquetas', datos }, 'pdf.access.saved');
    if (bien && !nada && estado.informe) {
      const informe = conCambios(estado.informe, datos);
      const elegido = informe.elementos.find((x) => x.id === estado.elegido?.id) ?? null;
      poner({ informe, elegido });
    }
    if (!falla) {
      // Guardado, o ha dicho que no a perder las firmas: se queda lo del documento. Lo que se
      // haya tecleado mientras tanto sigue pendiente.
      if (escrito.titulo === mandado.titulo) escrito.titulo = undefined;
      if (escrito.idioma === mandado.idioma) escrito.idioma = undefined;
      for (const [id, x] of mandado.alt) if (escrito.alt.get(id) === x) escrito.alt.delete(id);
      poner({ hayEscrito: hayCambios() });
    }
    // Las que se leyeron ya no son las que hay.
    if (error instanceof ErrorPDF && error.codigo === 'pdf_tag_missing') await releer();
    return bien;
  };

  /**
   * Un cambio que no mueve nada: los `id` siguen valiendo y no hay que esperar a leerlo. Lo que
   * se escribe no hace falta ni volver a leerlo: qué deja de faltar ya se sabe.
   */
  const suelto = (mas?: CambioDeElemento, conTitulo = false): Promise<boolean> =>
    enCola(async () => {
      const bien = await mandar(mas, conTitulo);
      if (bien && mas) void releer();
      return bien;
    });
  /** Uno que sí: con el elegido, y hasta que se lee no se toca nada más. */
  const deSitio = (
    hacer: (informe: InformeDeAccesibilidad, id: string) => Promise<void>,
  ): Promise<void> =>
    enCola(async () => {
      const { informe, elegido } = estado;
      if (!informe || !elegido) return;
      poner({ moviendo: true });
      await hacer(informe, elegido.id).finally(() => poner({ moviendo: false }));
    });

  const elegir = (id: string, ver = true): void => {
    const elegido = estado.informe?.elementos.find((x) => x.id === id) ?? null;
    poner({ elegido, visita: estado.visita + (ver ? 1 : 0) });
  };

  return {
    estado: () => estado,
    oir: (oyente: () => void) => {
      oyentes.add(oyente);
      return () => void oyentes.delete(oyente);
    },
    /** El documento es otro: se leen las suyas, si no lo ha hecho ya el cambio que lo dejó así. */
    alCambiar: (contenido: Contenido) =>
      enCola(async () => {
        if (!propios.has(contenido)) await releer();
      }),
    releer: () => enCola(() => releer()),
    hayCambios,
    escrito: () => escrito,
    /** Lo escrito en un campo, sin guardarlo todavía. */
    escribir: (que: 'titulo' | 'idioma' | { alt: string }, texto: string) => {
      if (typeof que === 'string') escrito[que] = texto;
      else escrito.alt.set(que.alt, texto);
      poner({ hayEscrito: true });
    },
    /** Guarda lo escrito. Sin nada escrito, espera a lo que se esté guardando y va bien. */
    guardar: () => suelto(),
    /** Que el título que ya tiene se anuncie en vez del nombre del fichero. */
    anunciarTitulo: () => suelto(undefined, true),
    cambiarTipo: (id: string, tipo: string) => suelto({ id, tipo }),
    /** `ver`: que la página vaya a él. */
    elegir,
    /** La siguiente imagen sin describir, y guarda lo escrito en esta. */
    siguiente: () => {
      const { informe, elegido } = estado;
      const otra = informe && siguienteSinDescribir(informe, elegido?.id ?? null, escrito.alt);
      void suelto();
      if (otra) elegir(otra);
    },
    /** Sube o baja el elegido. */
    mover: (sentido: -1 | 1) =>
      deSitio(async (informe, id) => {
        const sitio = haciaDonde(informe, id, sentido);
        if (!sitio || !(await mandar({ id, ...sitio }))) return;
        const puesto = puestoNuevo(id, sitio.junto, sitio.donde);
        await releer((x) => traducir(x, id, puesto));
        poner({ visita: estado.visita + 1 });
      }),
    /** El elegido deja de leerse, y se elige el que viene detrás. */
    quitar: () =>
      deSitio(async ({ elementos, recortado }, id) => {
        if (!(await mandar({ id, adorno: true }))) return;
        const i = elementos.findIndex((x) => x.id === id);
        await releer((x, nuevo) => {
          if (x !== id) return traducir(x, id, null);
          // El que lo llevaba se quita con él si se queda sin nada.
          const suyos = finDe(elementos, i) - i;
          const mas = recortado ? 0 : elementos.length - nuevo.elementos.length - suyos;
          return nuevo.elementos[Math.min(i - Math.max(0, mas), nuevo.elementos.length - 1)]?.id;
        });
      }),
    etiquetar: (idioma: string, rehacer: boolean) =>
      enCola(async () => {
        poner({ etiquetando: true });
        const campos = { idioma, ...(rehacer ? { rehacer: '1' } : {}) };
        const { bien } = await aplicar({ op: 'etiquetar', campos }, 'pdf.access.tagged');
        if (bien) await releer(() => undefined);
        poner({ etiquetando: false });
      }),
    ponerCajas: (si: boolean) =>
      poner({ bloques: si ? bloquesPorPagina(estado.informe?.elementos ?? []) : null }),
  };
}

export type Accesibilidad = ReturnType<typeof crearEtiquetas>;

/** Lo que un componente mira de ellas: solo se vuelve a pintar si eso cambia. */
export function useDe<T>(acc: Accesibilidad, mirar: (e: EstadoDeEtiquetas) => T): T {
  const ver = () => mirar(acc.estado());
  const [valor, poner] = useState(ver);
  const ultimo = useUltimo(ver);
  useLayoutEffect(() => {
    const oir = () => poner(ultimo.current);
    oir();
    return acc.oir(oir);
  }, [acc, ultimo]);
  return valor;
}

/** Con su panel puesto (`activa`), las lee cada vez que el documento cambia. */
export function useAccesibilidad({
  activa,
  contenido,
  ...con
}: Con & { activa: boolean; contenido: Contenido | null }): Accesibilidad {
  const ultimo = useUltimo(con);
  const [acc] = useState(() => crearEtiquetas(ultimo));
  const leido = useRef<Contenido | null>(null);
  useEffect(() => {
    if (!activa || !contenido || leido.current === contenido) return;
    leido.current = contenido;
    void acc.alCambiar(contenido);
  }, [activa, contenido, acc]);
  return acc;
}
