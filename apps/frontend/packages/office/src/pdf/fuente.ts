/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * DE DÓNDE SALE EL DOCUMENTO QUE TRABAJA EL ESTUDIO.
 *
 * El estudio de CertiPDF (`PdfApp`, los paneles y los diálogos) pedía cada cosa al BFF
 * por la ruta del fichero en el Drive del servidor (`api.ts`): el contenido, las páginas
 * dibujadas, el texto, aplicar un cambio, verificar, comparar, las versiones… Con el
 * Drive de la persona en la bóveda (ADR 0086) eso no puede ser —el servidor no ve el
 * PDF—, y el estudio de la bóveda tenía que rehacer a mano lo que necesitaba, así que se
 * quedaba sin proteger, censurar, sellos, campos, índice, comparar, versiones, imprimir
 * ni leer en voz alta.
 *
 * Ahora el estudio habla con una FUENTE: la del servidor (`fuenteDelServidor`, la de
 * siempre, que llama al BFF con la ruta) o la del dispositivo
 * (`dispositivo/fuenteLocal.ts`: el motor de PDF en WebAssembly y la bóveda). Los
 * paneles y diálogos la toman del contexto (`useFuentePdf`); sin contexto, la del
 * servidor, así que todo lo que no sabe de esto sigue igual.
 *
 * `local` dice que no hay servidor que valga: lo que solo hace él (pedir firma,
 * reconocer texto, abrir con la aplicación oficial) no se ofrece. El asistente sí: el
 * texto lo saca el dispositivo y viaja con la pregunta, avisándolo (ADR 0098).
 */
import type { ZonasEncontradas } from './censurarBusqueda';
import type { CapaPuesta, ComoSeDibuja } from './visor';
import { createContext } from 'preact';
import { useContext, useMemo } from 'preact/hooks';
import type { FileVersionPage } from '@sytue/api-clients';
import {
  api,
  ErrorPDF,
  versiones,
  type AccionesDelDocumento,
  type AnalisisEdicion,
  type Coincidencia,
  type ComparacionVisual,
  type Contenido,
  type DiferenciaVisual,
  type EspacioDelDocumento,
  type FuenteDelDocumento,
  type FormularioCalculado,
  type Fragmento,
  type InformeArchivo,
  type Articulo,
  type DestinosDelDocumento,
  type MarcaDeCensura,
  type DivisionPedida,
  type DivisionPropuesta,
  type MarcadoresPropuestos,
  type CamposDeLoMarcado,
  type OpcionesDeExportar,
  type Recuento,
  type TextoMarcado,
  type PropuestaCampo,
} from './api';
import type { InformeDeAccesibilidad } from './accesibilidad';
import type { ComparacionLado } from './comparado';
import type { InformeDeImprenta, OpcionesDeImprenta } from './imprenta';
import type { OpcionesDeTintas, TintasDeLaPagina } from './tintas';
import type { LoOptimizable } from './optimizar';
import type { PaginaRefluida } from './columna';
import type { ObjetoDePagina } from './objetosDePagina';
import type { TextoDePagina } from './textosDePagina';
import type { InformeVerificacion } from './verificacion';
import type { Encargo, ResultadoDeEncargo } from './encadenar';
import type { Turno } from './documentosDeTanda';
import type { DatosDeFormularios, DocumentoOmitido, PeticionDeDatos } from './hojas';
import { generarPdfDesdePlantilla, type OpcionesPlantillaPdf } from './crear';
import { hacerPdf, type Copiado } from './portapapeles';
import { r } from '../lib/rutas';

/** Lo que contesta aplicar un cambio (el cuerpo de `/api/pdf-aplicar`). */
export type ResultadoAplicar = Awaited<ReturnType<typeof api.aplicar>>;

/** Otro documento: su ruta o, si la fuente es del dispositivo, un fichero del equipo. */
export interface OtroPdf {
  de: string | File;
  /** Su contraseña, si la pide. */
  clave?: string;
}

/** Con qué se compara: otro documento, o este como se firmó (la firma, contada desde uno). */
export type ConQue = OtroPdf | { firma: number };

/** Lo que hace falta de un documento para enseñar sus páginas. */
export type HojasDe = Pick<Contenido, 'paginas' | 'rotulos'>;

export interface CopiaComentada extends Pick<Encargo, 'sufijo' | 'firmados'> {
  alReves: boolean;
  /** Cómo se dice cada cosa, en JSON. */
  rotulos: string;
}

/** El documento con el que se compara el abierto: para enseñarlo, y lo que cambia del uno al otro. */
export interface Comparador {
  /** Por lo que dicen. El abierto es el primero; si es con lo que se firmó, el segundo. */
  comparar: () => Promise<{ otro: HojasDe; resultado: ComparacionLado }>;
  render: (paginas: string, escala: number) => Promise<{ paginas: Record<string, string> }>;
  /** Por los píxeles de esas parejas (`parejasDe`); `alReves`, con los dos cambiados de sitio. */
  visual: (parejas: string, tolerancia: number, alReves: boolean) => Promise<ComparacionVisual>;
  /** La de una sola pareja, con su imagen. */
  visualDePagina: (
    pareja: string,
    tolerancia: number,
    alReves: boolean,
  ) => Promise<{ pagina: DiferenciaVisual }>;
  /** Una copia del segundo —el abierto, `alReves` o con lo que se firmó— con cada cambio comentado. */
  comentado: (o: CopiaComentada) => Promise<ResultadoDeEncargo>;
  /** Ya no hace falta. */
  soltar: () => void;
}

export interface FuentePdf {
  /** Sin servidor (la bóveda): lo que solo hace el servidor no se ofrece. */
  readonly local: boolean;
  contenido: (clave?: string) => Promise<Contenido>;
  /**
   * Abrir con certificado (Adobe.PubSec): el `.p12` en base64 y su contraseña → la
   * ficha que desde entonces se pasa como `clave`, igual que una contraseña.
   */
  certificado: (pkcs12: string, clavePkcs12: string) => Promise<string>;
  /** Un lote de páginas («1-4») en SVG: número de página → SVG. */
  render: (
    paginas: string,
    escala: number,
    clave?: string,
    como?: ComoSeDibuja,
  ) => Promise<{ paginas: Record<string, string> }>;
  texto: (clave?: string) => Promise<{ paginas: (Fragmento[] | null)[] }>;
  /** Un PDF de lo copiado, sin guardarlo; `incompleto`: con algún carácter que no se escribe. */
  hacerPdf: (copiado: Copiado) => Promise<{ pdf: Blob; incompleto: boolean }>;
  /** Un PDF nuevo desde una plantilla del motor, sin guardarlo. */
  crearDesdePlantilla?: (opciones: OpcionesPlantillaPdf) => Promise<Blob>;
  /** El cuerpo de `/api/pdf-aplicar` sin `path`: dónde queda lo decide la fuente. */
  aplicar: (cuerpo: Record<string, unknown>) => Promise<ResultadoAplicar>;
  /** Pasa un documento de la misma fuente por varias operaciones, y lo deja en una copia. */
  encadenar: (encargo: Encargo) => Promise<ResultadoDeEncargo>;
  /** Los PDF de esas rutas; una carpeta, acabada en «/», son todos los suyos. */
  pdfsDe: (rutas: string[]) => Promise<{ rutas: string[]; omitidos: DocumentoOmitido[] }>;
  verificar: (clave?: string) => Promise<InformeVerificacion>;
  analizarEdicion: (pagina: number, clave?: string) => Promise<AnalisisEdicion>;
  /** Las imágenes de esas páginas («3-6»). */
  imagenes: (paginas: string, clave?: string) => Promise<{ imagenes: ObjetoDePagina[] | null }>;
  /** Las imágenes y las formas. */
  objetos: (paginas: string, clave?: string) => Promise<{ objetos: ObjetoDePagina[] | null }>;
  textos: (paginas: string, clave?: string) => Promise<{ textos: TextoDePagina[] | null }>;
  /** Lo que dicen esas páginas («3,4,5»), para leerlo en una columna. */
  refluido: (paginas: string, clave?: string) => Promise<{ paginas: PaginaRefluida[] | null }>;
  /** Las palabras de esas páginas —vacío, de todas— y, si se da, las de un texto seleccionado. */
  contar: (
    paginas: string,
    texto: string,
    clave?: string,
  ) => Promise<{ paginas: Recuento; seleccion?: Recuento }>;
  /** Lo resaltado, subrayado y tachado, en una lista escrita con esas palabras. */
  textoMarcado: (campos: CamposDeLoMarcado, clave?: string) => Promise<TextoMarcado>;
  /** Las etiquetas del documento y lo que les falta. */
  accesibilidad: (clave?: string) => Promise<InformeDeAccesibilidad>;
  comprobarArchivo: (clave?: string) => Promise<InformeArchivo>;
  optimizable: (clave?: string) => Promise<LoOptimizable>;
  comprobarImprenta: (campos: OpcionesDeImprenta, clave?: string) => Promise<InformeDeImprenta>;
  /** Una página separada en planchas. */
  tintas: (campos: OpcionesDeTintas, clave?: string) => Promise<TintasDeLaPagina>;
  buscarTexto: (
    busqueda: Record<string, unknown>,
    clave?: string,
  ) => Promise<{ coincidencias: Coincidencia[] | null }>;
  buscarZonas: (busqueda: Record<string, unknown>, clave?: string) => Promise<ZonasEncontradas>;
  /** Lo mismo en otro documento, de la misma fuente o del equipo. */
  buscarEnOtro: (turno: Turno, busqueda: Record<string, unknown>) => Promise<ZonasEncontradas>;
  /** Texto limpio por página (0-based), para el índice de texto completo (`op=texto-paginas`). */
  textoPorPagina?: (turno: Turno, clave?: string) => Promise<{ paginas: string[] }>;
  capasPuestas: (clave?: string) => Promise<{ capas: CapaPuesta[] | null }>;
  proponerIndice: (clave?: string) => Promise<MarcadoresPropuestos>;
  /** En qué ficheros quedaría dividido por tamaño, o por sus páginas en blanco. */
  proponerDivision: (division: DivisionPedida, clave?: string) => Promise<DivisionPropuesta>;
  destinos: (clave?: string) => Promise<DestinosDelDocumento>;
  acciones: (clave?: string) => Promise<AccionesDelDocumento>;
  censuraPendiente: (clave?: string) => Promise<{ marcas: MarcaDeCensura[] }>;
  articulos: (clave?: string) => Promise<{ articulos: Articulo[] }>;
  espacio: (clave?: string) => Promise<EspacioDelDocumento>;
  /** Las fuentes que usa, y cuáles no van dentro. */
  fuentes: (clave?: string) => Promise<{ fuentes: FuenteDelDocumento[] }>;
  /** Esas páginas (vacío, todas) en Word, Excel, PowerPoint, HTML o texto. No guarda nada. */
  exportar: (paginas: string, opciones: OpcionesDeExportar, clave?: string) => Promise<Blob>;
  /** Prepara un PDF para imprimir con marcas, sangrado, sobreimpresión o marcadores (`op=imprimir`). */
  prepararImpresion?: (campos: Record<string, string>, clave?: string) => Promise<Blob>;
  exportarDatos: (clave?: string) => Promise<Blob>;
  exportarComentarios: (clave?: string) => Promise<Blob>;
  /** Los datos de varios formularios a una hoja de cálculo, y al revés. No guarda nada. */
  hojaDeDatos: (peticion: PeticionDeDatos, clave?: string) => Promise<DatosDeFormularios>;
  detectarCampos: (
    pagina: number,
    clave?: string,
  ) => Promise<{ propuestas: PropuestaCampo[] | null }>;
  /** Los totales del formulario con lo escrito y aún sin guardar. */
  calcular: (valores: Record<string, string>, clave?: string) => Promise<FormularioCalculado>;
  /** `cual`: de los que se llaman igual, cuál (`Adjunto.cual`). */
  adjunto: (nombre: string, clave?: string, cual?: number) => Promise<Blob>;
  /** `id`: `Multimedia.id`. */
  multimedia: (id: string, clave?: string) => Promise<Blob>;
  /** `clave`: la del documento abierto. */
  compararCon: (que: ConQue, clave?: string) => Comparador;
  versiones: {
    listar: (cursor?: string) => Promise<FileVersionPage>;
    restaurar: (version: number) => Promise<unknown>;
    /** Dónde se ve una versión archivada (el servidor la sirve por su URL)… */
    enlace?: (version: number) => string;
    /** …o cómo abrirla aquí (la bóveda la descifra en memoria). */
    abrir?: (version: number) => Promise<void>;
  };
  /** Dónde se baja el documento tal como está y con qué nombre, si la URL no lo dice. */
  descarga: () => { url: string; nombre?: string | undefined };
}

/** La fuente de siempre: el BFF, con la ruta del fichero en el Drive del servidor. */
export function fuenteDelServidor(path: string): FuentePdf {
  return {
    local: false,
    contenido: (clave) => api.contenido(path, clave),
    certificado: async (pkcs12, clavePkcs12) =>
      (await api.certificado(path, pkcs12, clavePkcs12)).clave,
    render: (paginas, escala, clave, como) => api.render(path, paginas, escala, clave, como),
    texto: (clave) => api.texto(path, clave),
    hacerPdf,
    crearDesdePlantilla: generarPdfDesdePlantilla,
    aplicar: (cuerpo) => api.aplicar({ path, ...cuerpo }),
    encadenar: (encargo) => api.encadenar(encargo),
    pdfsDe: (rutas) => api.pdfsDe(rutas),
    verificar: (clave) => api.verificar(path, clave),
    analizarEdicion: (pagina, clave) => api.analizarEdicion(path, pagina, clave),
    imagenes: (paginas, clave) => api.imagenes(path, paginas, clave),
    objetos: (paginas, clave) => api.objetos(path, paginas, clave),
    textos: (paginas, clave) => api.textos(path, paginas, clave),
    refluido: (paginas, clave) => api.refluido(path, paginas, clave),
    contar: (paginas, texto, clave) => api.contar(path, paginas, texto, clave),
    textoMarcado: (campos, clave) => api.textoMarcado(path, campos, clave),
    accesibilidad: (clave) => api.accesibilidad(path, clave),
    comprobarArchivo: (clave) => api.comprobarArchivo(path, clave),
    optimizable: (clave) => api.optimizable(path, clave),
    comprobarImprenta: (campos, clave) => api.comprobarImprenta(path, campos, clave),
    tintas: (campos, clave) => api.tintas(path, campos, clave),
    buscarTexto: (busqueda, clave) => api.buscarTexto(path, busqueda, clave),
    buscarZonas: (busqueda, clave) => api.buscarZonas(path, busqueda, clave),
    buscarEnOtro: ({ ruta, fichero }, busqueda) =>
      api.buscarZonas(ruta, busqueda, undefined, fichero),
    textoPorPagina: ({ ruta, fichero }, clave) =>
      api.textoPorPagina(ruta, ruta === path && !fichero ? clave : undefined, fichero),
    capasPuestas: (clave) => api.capasPuestas(path, clave),
    proponerIndice: (clave) => api.proponerIndice(path, clave),
    proponerDivision: (division, clave) => api.proponerDivision(path, division, clave),
    destinos: (clave) => api.destinos(path, clave),
    acciones: (clave) => api.acciones(path, clave),
    censuraPendiente: (clave) => api.censuraPendiente(path, clave),
    articulos: (clave) => api.articulos(path, clave),
    espacio: (clave) => api.espacio(path, clave),
    fuentes: (clave) => api.fuentes(path, clave),
    exportar: (paginas, opciones, clave) => api.exportar(path, paginas, opciones, clave),
    prepararImpresion: (campos, clave) => api.imprimir(path, campos, clave),
    exportarDatos: (clave) => api.exportarDatos(path, clave),
    exportarComentarios: (clave) => api.exportarComentarios(path, clave),
    hojaDeDatos: (peticion, clave) => api.hojaDeDatos(path, peticion, clave),
    detectarCampos: (pagina, clave) => api.detectarCampos(path, pagina, clave),
    calcular: (valores, clave) => api.calcular(path, valores, clave),
    adjunto: (nombre, clave, cual) => api.adjunto(path, nombre, clave, cual),
    multimedia: (id, clave) => api.multimedia(path, id, clave),
    compararCon: (que, clave) => compararEnElServidor(path, que, clave),
    versiones: {
      listar: (cursor) => versiones.listar(path, cursor),
      restaurar: (version) => versiones.restaurar(path, version),
      enlace: (version) => r(versiones.rutaDeVersion(path, version)),
    },
    descarga: () => ({ url: r(`/api/pdf-descargar?path=${encodeURIComponent(path)}`) }),
  };
}

/** Lo que mide cada página de lo que se firmó viene con lo que cambia. */
export const conSusHojas = (resultado: ComparacionLado) => ({
  otro: { paginas: resultado.hojas_a ?? [] },
  resultado,
});

function compararEnElServidor(path: string, que: ConQue, propia = ''): Comparador {
  const firmado = 'firma' in que;
  const de = firmado ? path : que.de;
  if (typeof de !== 'string') throw new ErrorPDF('download_failed', 'download_failed', 404);
  const suya = (!firmado && que.clave) || propia;
  const dos = (alReves: boolean) => {
    if (firmado) return { path, firma: que.firma, clave: propia };
    if (alReves) return { path: de, path2: path, clave: suya, clave2: propia };
    return { path, path2: de, clave: propia, clave2: suya };
  };
  return {
    comparar: async () => {
      if (firmado) return conSusHojas(await api.compararLado(dos(false)));
      const [otro, resultado] = await Promise.all([
        api.contenido(de, suya),
        api.compararLado(dos(false)),
      ]);
      return { otro, resultado };
    },
    render: (paginas, escala) =>
      api.render(de, paginas, escala, suya, firmado ? { firma: que.firma } : {}),
    visual: (parejas, tolerancia, alReves) =>
      api.compararVisual<ComparacionVisual>({ ...dos(alReves), parejas, tolerancia }),
    visualDePagina: (parejas, tolerancia, alReves) =>
      api.compararVisual<{ pagina: DiferenciaVisual }>({ ...dos(alReves), parejas, tolerancia }),
    comentado: async ({ alReves, rotulos, ...copia }) => {
      const { anotaciones } = await api.cambiosComoComentarios(dos(alReves), rotulos);
      const pasos = [{ op: 'anotar', datos: anotaciones }];
      const segundo = alReves ? { ruta: path, clave: propia } : { ruta: de, clave: suya };
      return api.encadenar({ ...copia, ...segundo, pasos });
    },
    soltar: () => undefined,
  };
}

/** La fuente del estudio que se está pintando; sin ella, la del servidor. */
export const FuenteContext = createContext<FuentePdf | null>(null);

/**
 * La fuente para un panel o un diálogo del estudio del documento `path`: la del
 * contexto si el estudio puso una, y si no, la del servidor por esa ruta.
 */
export function useFuentePdf(path: string): FuentePdf {
  const delContexto = useContext(FuenteContext);
  const delServidor = useMemo(() => fuenteDelServidor(path), [path]);
  return delContexto ?? delServidor;
}
