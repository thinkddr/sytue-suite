/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Cliente de Sytue PDF contra su BFF same-origin (`/api/pdf` y
 * `/api/pdf-aplicar`). Aquí viven los tipos que cruzan la frontera y la
 * conversión de coordenadas, que es lo único con miga de todo el fichero.
 */
import type { ZonasEncontradas } from './censurarBusqueda';
import type { CapaPuesta, ComoSeDibuja } from './visor';
import type { InformeDeAccesibilidad } from './accesibilidad';
import type { InformeDeImprenta, OpcionesDeImprenta } from './imprenta';
import type { OpcionesDeTintas, TintasDeLaPagina } from './tintas';
import type { PaginaRefluida } from './columna';
import type { LoOptimizable } from './optimizar';
import type { ObjetoDePagina, SegmentoDeTrazado } from './objetosDePagina';
export type { SegmentoDeTrazado };
import type { TextoDePagina } from './textosDePagina';
import type { Rotulos } from './rotulos';
import type { Encargo, ResultadoDeEncargo } from './encadenar';
import {
  informeDeDatos,
  type DatosDeFormularios,
  type DocumentoOmitido,
  type PeticionDeDatos,
} from './hojas';
import type { VistaInicial } from './comoSeAbre';
import type { ComentariosTraidos } from './intercambio';
import { leerBase64 } from '../lib/base64';
import type { RepasoDeOCR } from './repaso';
import { codigoDeError, type FileVersionPage } from '@sytue/api-clients';
import type { ComparacionLado } from './comparado';
import type { InformeLTV, InformeVerificacion } from './verificacion';

/** `CropBox`, `TrimBox`, `BleedBox` y `ArtBox`. */
export const CAJAS_DE_PAGINA = ['recorte', 'corte', 'sangrado', 'arte'] as const;
export type CajaDePagina = (typeof CAJAS_DE_PAGINA)[number];

/** Zona de escala de medición declarada en el `/VP` de una página (ISO 32000-1 §12.9). */
export interface ViewportDeMedida {
  bbox: [number, number, number, number];
  nombre?: string;
  escala: number;
  rotulo?: string;
  unidad?: string;
}

/** Página tal y como la describe el motor. */
export interface Pagina {
  numero: number;
  ancho: number;
  alto: number;
  rotacion: number;
  /** Lo que se ve de la página, ordenado [x0 y0 x1 y1]: la CropBox recortada a
   *  la MediaBox, o la MediaBox si no hay. Es lo que mide el render. */
  caja: [number, number, number, number];
  /** Las que tiene puestas, cada una por su nombre en el motor, ordenadas como `caja`. Una
   *  igual a la hoja no cuenta. */
  cajas?: Partial<Record<CajaDePagina, [number, number, number, number]>>;
  /** Las primeras palabras, para reconocerla. Vacío: la página no tiene texto.
   *  Ausente: el motor no llegó a leerla (abrir no espera a leerlas todas). */
  extracto?: string;
  /** Cómo entra al presentar; sin ella, de golpe. */
  transicion?: Transicion;
  /** Escala de medición principal de la página (`/VP`), 1:escala; ausente si no declara ninguna. */
  escala?: number;
  /** Zonas de medición (`/VP`) de la página, en el orden del documento. */
  escalas?: ViewportDeMedida[];
}

/** `/Trans` y `/Dur` de una página (Go: `pdf.Transicion`). */
export interface Transicion {
  /** El de la norma: «Split», «Wipe»… Sin él, entra de golpe. */
  estilo?: string;
  segundos?: number;
  /** Las bandas son verticales. */
  vertical?: boolean;
  /** Del centro a los bordes. */
  hacia_fuera?: boolean;
  /** Hacia dónde va, en contra del reloj desde «de izquierda a derecha»; -1, a ningún sitio. */
  grados?: number;
  escala?: number;
  /** Lo que se queda antes de pasar sola. */
  espera?: number;
}

/** En qué empieza y en qué acaba una línea, con los nombres de la norma. */
export type Puntas = [string, string];

/** Cómo se ve un comentario, nuevo o ya puesto (Go: `AspectoDeComentario`). */
export interface AspectoDeComentario {
  guiones?: number[];
  nube?: number;
  puntas?: Puntas;
  /** El grosor del de una forma cerrada o un texto, que puede no llevarlo: 0. */
  borde?: number;
  /** Vacío, ninguno. */
  relleno?: number[];
  /** De un texto: 0 izquierda, 1 centro, 2 derecha. */
  alineacion?: number;
}

export interface AnotacionLeida {
  pagina: number;
  tipo: string;
  rect: [number, number, number, number];
  texto?: string;
  autor?: string;
  fecha?: string;
  /** La misma fecha en ISO 8601; sin ella, no se entiende. */
  cuando?: string;
  color?: [number, number, number];
  /** Los de una línea, una polilínea o un polígono, y el grosor de su trazo. */
  puntos?: [number, number][];
  grosor?: number;
  /** De 0 a 1; sin ella, no deja ver lo de debajo. */
  opacidad?: number;
  /** El de dentro, el de las puntas de una línea o el fondo de un texto. */
  relleno?: [number, number, number];
  guiones?: number[];
  /** Lo que se riza el borde de una forma cerrada, hasta 2. */
  nube?: number;
  puntas?: Puntas;
  /** De un cuadro de texto: el cuerpo de su letra y su alineación, izquierda si no se dice. */
  tamano?: number;
  alineacion?: number;
  /** Quien lo puso no deja moverlo ni cambiarle el aspecto. */
  bloqueado?: boolean;
  /** Ni siquiera se puede soltar. */
  solo_lectura?: boolean;
  /** Índice, en esta misma lista, del comentario al que contesta (/IRT). */
  respuesta_a?: number;
  /** No le contesta: va con él. Los han agrupado, o es el tachado de un texto que se reemplaza. */
  grupo?: boolean;
  /** Estado de revisión (/State), en inglés porque es lo que lee Acrobat. */
  estado?: 'Accepted' | 'Rejected' | 'Cancelled' | 'Completed' | 'None';
  /** Quiénes le han puesto la marca de visto: es de cada uno, y no una decisión. */
  visto_por?: string[];
}

/** Uno de los sitios de un campo en las páginas (`pdfformsitios.go`). */
export interface SitioDeCampo {
  pagina: number;
  rect: [number, number, number, number];
  /** Su turno con el tabulador, en todo el documento. */
  orden: number;
  /** En una casilla o un botón de opción: el valor que marca ESTE sitio… */
  valor?: string;
  /** …cómo se llama su opción cuando no es ese valor, y si el documento lo trae marcado. */
  opcion?: string;
  marcado?: boolean;
  marca?: 'uve' | 'circulo' | 'aspa' | 'rombo' | 'cuadrado' | 'estrella';
  /** Puntos de su letra; sin él, la que quepa. */
  tamano?: number;
  /** Letra y estilo pedidos por `/DA` (o `/DR`), para rellenar con la del campo. */
  fuente?: string;
  negrita?: boolean;
  cursiva?: boolean;
  remate?: boolean;
  ancho_fijo?: boolean;
  color?: string;
  fondo?: string;
  borde?: string;
  /** Grados que está girado respecto a la página, contra el reloj. */
  giro?: number;
  /** El texto de un botón, si no enseña una imagen, y lo que hace al pulsarlo. */
  rotulo?: string;
  accion?: AccionDeBoton;
  /** Dónde va la de un campo de imagen, que es un botón que hace `imagen`. */
  imagen?: HuecoDeImagen;
}

/** El sitio de la imagen en su botón, y cómo se encaja en él (`HuecoDeImagen` del motor). */
export interface HuecoDeImagen {
  /** Ya enseña una. */
  hay?: boolean;
  /** Su parte del botón, en puntos desde la esquina de abajo a la izquierda. */
  en: [number, number, number, number];
  /** Se cambia de tamaño siempre (`A`), si es más grande (`B`), más pequeña (`S`) o nunca. */
  cuando: 'A' | 'B' | 'S' | 'N';
  /** Llena el sitio aunque pierda las proporciones. */
  deforma?: boolean;
  /** Qué parte de lo que sobra queda a la izquierda y debajo. */
  x: number;
  y: number;
}

/** Lo que se le puede pedir al lector, con el nombre de su `AccionVisor`. */
export type AccionConNombre = 'siguiente' | 'anterior' | 'primera' | 'ultima' | 'imprimir';

export interface AccionDeBoton {
  /** Vacío, nada. `otra` no se puede poner: es de quien hizo el impreso. */
  hace: '' | 'restablecer' | 'pagina' | 'web' | 'ocultar' | 'imagen' | AccionConNombre | 'otra';
  /** Los campos que enseña y los que oculta, también si solo es parte de lo que hace. */
  muestra?: string[];
  oculta?: string[];
  url?: string;
  /** Su página, desde 0. */
  destino: number;
  nombrado?: string;
}

/** Lo que valdrían los totales con lo escrito, sin guardar nada. */
export interface FormularioCalculado {
  valores: Record<string, string>;
  /** Con el formato del impreso («1.234,50 €»), los totales y lo cambiado. */
  visibles: Record<string, string>;
}

export interface Campo {
  nombre: string;
  etiqueta?: string;
  tipo: 'texto' | 'casilla' | 'opcion' | 'lista' | 'desplegable' | 'boton' | 'firma';
  valor?: string;
  opciones?: string[];
  pagina: number;
  rect: [number, number, number, number];
  obligatorio: boolean;
  solo_lectura: boolean;
  max_longitud?: number;
  varias_lineas?: boolean;
  contrasena?: boolean;
  /** Cada letra en su casilla: `max_longitud` casillas. */
  peine?: boolean;
  /** 0 a la izquierda, 1 centrado, 2 a la derecha. */
  alineacion?: number;
  /** Un desplegable en el que también se escribe. */
  editable?: boolean;
  /** Su autor no quiere que se revise la ortografía. */
  sin_corrector?: boolean;
  /** Cómo se llama el estado marcado de una casilla. */
  estado_activado?: string;
  /** Dónde está en las páginas. */
  sitios?: SitioDeCampo[];
  /** Dónde está sin que se vea, hasta que un botón lo enseñe. */
  ocultos?: SitioDeCampo[];
  /** Lista que admite varias opciones: `valor` son las elegidas, una por línea. */
  multiple?: boolean;
  /** Su valor sale de otros campos (un total): el motor lo recalcula al rellenar. */
  calculado?: boolean;
  /** Su /DV: lo que deja «Restablecer». Sin él, vacío. */
  por_defecto?: string;
  /** En un botón, su acción ResetForm: qué campos vuelve a su valor por defecto. */
  restablece?: Restablecimiento;
  /** Lo que pide el guion de pulsaciones, formato o validación del impreso. */
  formato?: FormatoCampo;
  /** Ese formato y su cálculo, tal y como se eligen (`pdfformformato.go`). */
  formato_puesto?: FormatoPuesto;
  cuenta?: CuentaDeCampo;
  /** En uno de texto que se dibuja como un código de barras. */
  codigo?: CodigoDeCampo;
  /** En un campo de firma: si ya está firmado y lo que pide para firmarlo. */
  firma?: FirmaDelCampo;
}

/** El formato de un campo de texto. Sin clase, ninguno; `propio` es un guion del
 *  documento que no se sabe cambiar. */
export interface FormatoPuesto {
  clase: '' | 'numero' | 'porcentaje' | 'fecha' | 'hora' | 'especial' | 'propio';
  decimales?: number;
  /** 0 «1,234.56», 1 «1234.56», 2 «1.234,56», 3 «1234,56», 4 «1'234.56». */
  separadores?: number;
  /** Con 2 y 3, entre paréntesis; con 1 y 3, en rojo. */
  negativos?: number;
  moneda?: string;
  moneda_delante?: boolean;
  /** El de la fecha o la hora, o la máscara. */
  patron?: string;
}

/** Lo que calcula un campo con otros. */
export interface CuentaDeCampo {
  operacion: '' | 'suma' | 'producto' | 'media' | 'minimo' | 'maximo' | 'propio';
  /** Un nombre de grupo vale por todos los que cuelgan de él. */
  campos?: string[];
}

/** Lo que dibuja un código de barras (`pdfformcodigo.go`). */
export interface CodigoDeCampo {
  clase: 'qr' | 'pdf417' | 'datamatrix';
  /** La corrección de errores: 0 a 3 en un QR, 0 a 8 en un PDF417. */
  nivel?: number;
  /** Los que lleva, con sus nombres salvo que se diga; sin ellos, `texto`. */
  campos?: string[];
  sin_nombres?: boolean;
  texto?: string;
  /** Lo calcula un guion de otro programa, que se conserva. */
  ajeno?: boolean;
  /** No cabe en su hueco, o sale demasiado pequeño para leerse impreso. */
  aviso?: 'no-cabe' | 'pequeno';
}

/**
 * Un campo de firma, como lo dejó quien hizo el formulario (su /SV y su /Lock).
 * Firmar en él lo hace el motor: aquí solo se ofrece lo que admite.
 */
export interface FirmaDelCampo {
  firmado: boolean;
  /** Los motivos que propone, en su orden; con `motivo_fijo`, solo vale uno de ellos. */
  motivos?: string[];
  motivo_fijo?: boolean;
  /** 1-3: la firma certifica el documento con esos permisos; -1: solo de aprobación. */
  certifica?: number;
  /** Sin sello de tiempo no se firma. */
  exige_sello?: boolean;
  /** Al firmar, otros campos del formulario quedan bloqueados. */
  bloquea?: boolean;
}

/**
 * La acción ResetForm: los campos que nombra (todos si no nombra ninguno) o, con
 * `excepto`, todos menos esos. Un nombre abarca a sus descendientes.
 */
export interface Restablecimiento {
  campos?: string[];
  excepto?: boolean;
}

/**
 * Lo que un campo pide, leído de sus guiones por el motor: con qué se le enseña un
 * ejemplo y con qué se avisa al vuelo. Quien decide al guardar es el motor.
 */
export interface FormatoCampo {
  /** `fecha`, `hora`, `numero`, `porcentaje`, `mascara` o `especial`. */
  clase?: string;
  /** El patrón de Acrobat tal cual («dd/mm/yyyy», «99999999A»). */
  patron?: string;
  /** Un valor que se admite, y cómo se ve si el formato lo cambia. */
  ejemplo?: string;
  /** Expresión regular que todo valor admitido cumple (necesaria, no suficiente). */
  admite?: string;
  minimo?: number;
  maximo?: number;
}

export interface FirmaLeida {
  nombre?: string;
  motivo?: string;
  lugar?: string;
  fecha?: string;
  campo?: string;
  cubre_todo: boolean;
}

export interface Permisos {
  Imprimir: boolean;
  Modificar: boolean;
  Copiar: boolean;
  Anotar: boolean;
  RellenarCampos: boolean;
  Accesibilidad: boolean;
  Ensamblar: boolean;
  ImprimirEnAlta: boolean;
  SoloConClaveDeDueno: boolean;
}

export interface Huella {
  Autor: string;
  Creador: string;
  Productor: string;
  Titulo: string;
  Asunto: string;
  Palabras: string;
  Creado: string;
  Modificado: string;
  ConXMP: boolean;
  ConAdjuntos: boolean;
  ConJS: boolean;
  /** La primera página se ve sin haberlo bajado entero («vista rápida en la web»). */
  ParaLaWeb: boolean;
  /** El que dice el documento («es-ES»), o nada. */
  Idioma: string;
  /** Las que alguien le puso con su nombre, por orden alfabético. */
  Propias?: Propiedad[];
}

/** Una propiedad personalizada del documento. */
export interface Propiedad {
  nombre: string;
  /** Al cambiarla, vacío la quita. */
  valor: string;
}

/** Una entrada del índice del documento (marcadores de /Outlines). */
export interface Marcador {
  titulo: string;
  /** 0-based; -1 si el destino no se pudo resolver. */
  pagina: number;
  nivel: number;
  abierto?: boolean;
  /** A cuántos puntos del borde de arriba de la página, como se ve. */
  altura?: number | undefined;
  /** El `id` del destino con nombre por el que lleva, que así no lo pierde al guardar. */
  nombrado?: string | undefined;
  /** El de su título, «#rrggbb»; sin él, el de siempre. */
  color?: string | undefined;
  negrita?: boolean;
  cursiva?: boolean;
  /** La dirección a la que lleva, YA filtrada (http, https y mailto). */
  web?: string | undefined;
  /** La acción que lleva cuando no es ninguna de las dos cosas: «Launch», «GoToR»… */
  hace?: string | undefined;
  /** Cuál es de los del documento, desde 1: lo que no se le cambia se queda como estaba. */
  era?: number;
}

/** Un sitio del documento al que se llega por su nombre (`pdfdestinos.go`). */
export interface DestinoConNombre {
  /** El nombre como está escrito, que puede no ser texto, en base64. */
  id: string;
  nombre: string;
  /** Desde 0; -1 si no lleva a ninguna. */
  pagina: number;
  altura?: number;
  /** «pagina», «ancho» o un tanto por ciento, como en `VistaInicial`. */
  zoom?: string;
  /** Cuántos lo usan, y si el documento se abre en él. */
  enlaces?: number;
  marcadores?: number;
  apertura?: boolean;
}

export interface DestinosDelDocumento {
  destinos: DestinoConNombre[];
  /** Los que hay, que pueden ser más. */
  total: number;
}

/** Lo que se ve en una zona ya censurada; sin él, un recuadro negro (`pdfredactencima.go`). */
export interface EncimaDeCensura {
  /** «#rrggbb»; vacío, negro; «no», sin recuadro. */
  relleno?: string;
  texto?: string;
  /** «#rrggbb»; vacío, blanco o negro según el relleno. */
  color?: string;
  /** En puntos; 0 o vacío, el que quepa. */
  tamano?: number;
  /** Vacío, centro. */
  alineacion?: 'izquierda' | 'centro' | 'derecha';
  /** Llena la zona con el texto. */
  repetir?: boolean;
  remates?: boolean;
  negrita?: boolean;
}

/** Una zona marcada para censurar que viaja en el fichero (`pdfredactpendientes.go`). */
export interface MarcaDeCensura {
  /** El del comentario; las zonas de una misma marca llevan el mismo. Sin él, es nueva. */
  indice?: number;
  /** Desde 0. */
  pagina: number;
  rect: [number, number, number, number];
  encima?: EncimaDeCensura;
  autor?: string;
}

/** Algo que el documento hace solo o al pulsarlo en un lector que lo ejecute (`pdfacciones.go`). */
export interface AccionDelDocumento {
  id: string;
  /** El de la norma: JavaScript, URI, Launch, SubmitForm…, o FormCalc. */
  tipo: string;
  donde: 'documento' | 'pagina' | 'campo' | 'enlace' | 'comentario' | 'marcador' | 'xfa';
  nombre?: string;
  /** Cuándo ocurre: «abrir», «pulsar», «calcular»… */
  evento: string;
  /** Ocurre sin que nadie toque nada. */
  sola?: boolean;
  /** Desde 0; -1 si no es de ninguna. */
  pagina: number;
  rect?: [number, number, number, number];
  adonde?: string;
  codigo?: string;
  recortado?: boolean;
  /** Lo que pide: «fuera», «ficheros», «programa», «cambia», «imprime», «avisa», «escondido». */
  hace?: string[];
  /** Es un formato, una comprobación o un total que se aplica aquí sin ejecutar su guion. */
  entendida?: boolean;
}

export interface AccionesDelDocumento {
  acciones: AccionDelDocumento[];
  /** Las que hay, que pueden ser más. */
  total: number;
  /** Las que solo mueven por el propio documento, que no van en la lista. */
  saltos: number;
}

/** Un texto que sigue de una zona a otra (`pdfarticulos.go`). Sin zonas, está roto. */
export interface Articulo {
  titulo: string;
  cajas: ZonaDeArticulo[];
}

/** Un trozo de una página, que se cuentan desde 0. */
export interface ZonaDeArticulo {
  pagina: number;
  rect: [number, number, number, number];
}

/** Página desde 0, y a cuántos puntos de su borde de arriba. */
export interface SitioDeDestino {
  pagina: number;
  altura: number;
}

/** Cómo se divide: por lo que puede pesar cada fichero, o por las páginas en blanco. */
export type DivisionPedida = { por: 'tamano'; maximo: number } | { por: 'blancas' };

/** En qué ficheros quedaría (`pdfdividir.go`). Las páginas se cuentan desde cero. */
export interface DivisionPropuesta {
  partes: { desde: number; hasta: number; bytes?: number }[];
  /** Las que no van en ninguno. */
  blancas?: number[];
  /** Saldrían más ficheros de los que se admiten: solo están los primeros. */
  hay_mas?: boolean;
}

/** El índice que saldría de los títulos (`pdftitulosindice.go`). */
export interface MarcadoresPropuestos {
  marcadores: Marcador[];
  /** Los títulos los dicen las etiquetas del autor, no el aspecto de la página. */
  de_etiquetas: boolean;
  /** Las páginas que ha dado tiempo a leer, desde la primera. */
  leidas: number;
  /** Eran demasiados: faltan los de los niveles más hondos. */
  recortado?: boolean;
}

/** Cuánto texto llevan unas páginas (`pdfcontar.go`). */
export interface Recuento {
  paginas: number;
  palabras: number;
  caracteres: number;
  sin_espacios: number;
  lineas: number;
  /** Las palabras de las cabeceras, los pies y los números de página, que no se cuentan. */
  repetidas?: number;
  /** Las páginas a las que no ha dado tiempo. */
  sin_leer?: number;
}

export interface OpcionesDeExportar {
  formato: 'docx' | 'rtf' | 'xlsx' | 'pptx' | 'html' | 'txt' | 'png' | 'jpg' | 'tiff';
  /** Word: cada cosa en su sitio de la hoja; sin él, el texto seguido. */
  como_la_hoja?: boolean;
  /** Excel: qué es cada hoja del libro. */
  hojas?: 'tabla' | 'pagina' | 'una';
  solo_tablas?: boolean;
  sin_imagenes?: boolean;
  /** Los de las hojas del libro y el título de la página web, si el PDF no los dice. */
  nombres?: { tabla?: string; pagina?: string; texto?: string; documento?: string };
  /** De una imagen, los píxeles por pulgada y, en JPEG, la calidad. */
  ppp?: number;
  calidad?: number;
  /** Vacío, a todo color. */
  color?: '' | 'gris' | 'bn';
  /** Todas las páginas en la misma imagen, una debajo de otra. */
  una?: boolean;
  /** En PNG: entrelazado (Adam7) para carga progresiva. */
  entrelazado?: boolean;
  /** Un TIFF por partes: los bytes que lleva hecho, y si detrás va otra. */
  desde?: number;
  sigue?: boolean;
}

export interface CamposDeLoMarcado {
  formato: string;
  /** Lo resaltado, subrayado y tachado, o todos los comentarios en una hoja (CSV). */
  lista?: 'comentarios';
  /** Solo las de esas páginas («2,5-8»); vacío, todas. */
  paginas?: string;
  /** Decide con qué se separan las celdas del CSV. */
  idioma: string;
  /** En JSON (`rotulosDelInforme`). */
  rotulos: string;
}

/** La lista de lo marcado, ya escrita (`pdfmarcado.go`). */
export interface TextoMarcado {
  cuantos: number;
  texto: string;
}

/** Una de las fuentes del documento (`pdffuentesdoc.go`). */
export interface FuenteDelDocumento {
  /** Sin la etiqueta de las que llevan solo unas letras. Vacío si no tiene. */
  nombre: string;
  tipo: string;
  /** El documento lleva sus letras; `parte`, solo las que usa. */
  dentro: boolean;
  parte?: boolean;
  /** Con la que se ve aquí la que no va dentro. */
  parecida?: string;
}

/** Lo que ocupa cada cosa, en bytes del fichero (`pdfespacio.go`). */
export interface EspacioDelDocumento {
  total: number;
  imagenes: number;
  fuentes: number;
  contenido: number;
  adjuntos: number;
  otros: number;
}

/** Zona pulsable de una página: salto interno o dirección externa. */
export interface Enlace {
  pagina: number;
  rect: [number, number, number, number];
  /** Externo, YA filtrado en el servidor (solo http/https/mailto). */
  url?: string;
  /** Página de destino 0-based; -1 si el enlace es externo. */
  destino: number;
  /** El `id` del destino con nombre por el que va, si lo hace por uno. */
  nombrado?: string;
}

/** Un fragmento que casa con la búsqueda, con lo que pasaría al cambiarlo. */
export interface Coincidencia {
  pagina: number;
  id: number;
  antes: string;
  despues: string;
  /** Falso: el texto nuevo va a quedar apretado. Un PDF no tiene reflujo. */
  cabe: boolean;
}

/** Campo que el documento parece pedir, aún sin crear. */
export interface PropuestaCampo {
  tipo: string;
  pagina: number;
  rect: [number, number, number, number];
  etiqueta?: string;
}

/** Fichero incrustado en el PDF (una factura electrónica lleva su XML así). */
export interface Adjunto {
  nombre: string;
  descripcion?: string;
  tamano_bytes: number;
  /** MIME que DECLARA el documento: informativo, no decide cómo se sirve. */
  tipo?: string;
  /** Página donde está pegado, o -1 si cuelga del documento entero. */
  pagina: number;
  /** En un Portfolio: la ruta de su carpeta («» en la raíz)… */
  carpeta?: string;
  /** …y lo que dice de él cada columna, por su clave en `Portfolio.columnas`. */
  valores?: Record<string, string>;
  /**
   * Cuál de los que se llaman igual es (0, el primero, no viene): en una cartera
   * puede haber un `informe.pdf` en cada carpeta. Con el nombre, pide este y no otro.
   */
  cual?: number;
}

/** Una columna de la lista de un Portfolio (`/Collection /Schema`). */
export interface ColumnaPortfolio {
  clave: string;
  nombre: string;
  /**
   * `texto`, `fecha` y `numero` son del documento; `nombre`, `descripcion`,
   * `modificado`, `creado`, `tamano` y `comprimido`, del fichero. Las fechas
   * llegan como las escribió el documento y sin zona («2025-03-01T12:00:00») y
   * los números con punto: se escriben aquí, en el idioma.
   */
  tipo: string;
}

/** Un fichero que una página enseña en un recuadro suyo: un vídeo, un sonido, un modelo 3D. */
export interface Multimedia {
  /** Con él se piden sus bytes; vale mientras el documento no cambie. */
  id: string;
  /** Desde 0. */
  pagina: number;
  rect: [number, number, number, number];
  /** Por sus bytes. Sin ella, no es nada conocido: solo se guarda. */
  clase?: 'video' | 'audio' | '3d' | 'flash';
  tipo?: string;
  nombre: string;
  /** Lo que el documento dice de él a quien no lo ve. */
  texto?: string;
  tamano_bytes?: number;
  /** No va dentro del documento. */
  fuera?: boolean;
  /** Lo pone un enlace o un botón: no se mueve ni se quita por su cuenta. */
  fijo?: boolean;
  /** Es de los que un navegador suele saber reproducir. */
  reproducible?: boolean;
}

/**
 * Un PDF cuyo contenido son los ficheros que lleva dentro (`/Collection`): su
 * página es una portada, y esto dice cómo enseñar sus adjuntos.
 */
export interface Portfolio {
  /** `detalles`, `iconos` u `oculta` (se abre el documento inicial). */
  vista: string;
  /** El `nombre` y el `cual` del adjunto que se abre al empezar. */
  inicial?: string;
  inicial_cual?: number;
  columnas?: ColumnaPortfolio[] | null;
  /** Todas las carpetas, la raíz («») la primera; también las vacías. */
  carpetas: string[];
}

export interface Contenido {
  paginas: Pagina[];
  total: number;
  indice: Marcador[] | null;
  enlaces: Enlace[] | null;
  /** Las direcciones escritas en el texto que no llevan enlace: se pulsan igual, pero no son
   *  del documento y no se cambian. */
  direcciones?: Enlace[] | null;
  adjuntos: Adjunto[] | null;
  /** Solo si el documento es un Portfolio: cómo enseñar sus adjuntos. */
  portfolio?: Portfolio | null;
  multimedia?: Multimedia[] | null;
  anotaciones: AnotacionLeida[] | null;
  campos: Campo[] | null;
  /** Clase de formulario XFA: en uno dinámico las páginas se componen de la
   *  plantilla con sus datos y `campos` son los de esa plantilla. Vacío si no es XFA. */
  xfa?: '' | 'hibrido' | 'dinamico';
  firmas: FirmaLeida[] | null;
  cifrado: boolean;
  permisos: Permisos;
  huella: Huella;
  /** Solo si las páginas tienen otro nombre que su número. */
  rotulos?: Rotulos | null;
  /** Solo si el documento pide abrirse de alguna manera. */
  apertura?: VistaInicial;
  /** Cuántos destinos con nombre tiene, si tiene alguno. */
  destinos?: number;
  /** Y cuántos artículos. */
  articulos?: number;
}

/** Fragmento de texto con su posición, en coordenadas del PDF. */
export interface Fragmento {
  texto: string;
  x: number;
  y: number;
  tamano: number;
}

/** Los dos que se comparan. Con `firma`, uno: lo que se firmó con ella, y como está. */
export interface LosDosPdf {
  path: string;
  path2?: string;
  firma?: number;
  clave?: string;
  clave2?: string;
}

/** Una caja de diferencia, en PUNTOS de página (origen arriba-izquierda). */
export interface RegionVisual {
  x: number;
  y: number;
  ancho: number;
  alto: number;
}

/** Una página en la comparación VISUAL (ver `domain.DiferenciaVisual`). */
export interface DiferenciaVisual {
  /** La del primero, o cero si solo está en el segundo. */
  pagina: number;
  /** La del segundo; sin ella, no hay. */
  pagina_b?: number;
  /** `a` o `b`: la página solo existe en uno de los dos documentos. */
  solo_en?: 'a' | 'b';
  omitida?: boolean;
  motivo?: 'demasiado_grande' | 'ilegible';
  tamanos_distintos?: boolean;
  /** El lienzo comparado, en puntos: la referencia de las regiones. */
  ancho: number;
  alto: number;
  /** A qué escala se comparó de verdad (puede ser menor que la pedida). */
  escala: number;
  pixeles_diferentes: number;
  pixeles_totales: number;
  porcentaje: number;
  regiones: RegionVisual[] | null;
  /** PNG del resaltado en base64; solo cuando se pide UNA página. */
  imagen?: string;
}

export interface ComparacionVisual {
  paginas_a: number;
  paginas_b: number;
  comparadas: number;
  truncado: boolean;
  paginas: DiferenciaVisual[] | null;
  iguales: boolean;
}

/** Anotación que se ENVÍA. Coordenadas del PDF, origen abajo-izquierda. */
export interface AnotacionNueva extends AspectoDeComentario {
  pagina: number;
  tipo: string;
  rect?: [number, number, number, number];
  cuadros?: [number, number, number, number][];
  trazos?: [number, number][][];
  puntos?: [number, number][];
  color: [number, number, number];
  color_interior?: [number, number, number];
  opacidad: number;
  grosor: number;
  texto?: string;
  autor?: string;
  tamano?: number;
  etiqueta?: string;
  /** El fichero de un sello que es una imagen, en base64; su nombre va en `texto`. */
  imagen?: string;
  /** La del plano que se mide, 1:escala; el motor escribe la medida. */
  escala?: number;
  /** La de un volumen, de verdad y en metros. */
  altura?: number;
  /** Separador decimal con el que el motor escribe las medidas (',' o '.'). */
  decimal?: ',' | '.';
}

/** Error del BFF con el código estable del motor, cuando lo trae. */
export class ErrorPDF extends Error {
  constructor(
    message: string,
    readonly codigo?: string,
    readonly estado?: number,
    /** Los `details` del error del servicio, cuando trae datos para la pantalla. */
    readonly detalles?: Record<string, string>,
  ) {
    super(message);
    this.name = 'ErrorPDF';
  }
}

/**
 * `true` si guardar el cambio invalidaría las firmas del documento. El motor ya
 * no reescribe un PDF firmado por su cuenta: lo anexa, y si no puede, lo dice
 * con este código para que se pregunte antes de perderlas.
 */
export function invalidaFirmas(e: unknown): boolean {
  return e instanceof ErrorPDF && e.codigo === 'pdf_invalidates_signatures';
}

/** `true` si en la zona a censurar hay una imagen que solo se puede quitar entera. */
export function imagenIlegibleAlCensurar(e: unknown): boolean {
  return e instanceof ErrorPDF && e.codigo === 'pdf_redaction_unreadable_image';
}

/** `true` si el documento pide una contraseña que aún no tenemos. */
export function pideContrasena(e: unknown): boolean {
  return e instanceof ErrorPDF && e.codigo === 'pdf_password_required';
}

/**
 * `true` si el documento está cifrado PARA un certificado (Adobe.PubSec): no hay
 * contraseña que valga, se abre con el `.p12` de uno de sus destinatarios.
 */
export function pideCertificado(e: unknown): boolean {
  return e instanceof ErrorPDF && e.codigo === 'pdf_certificate_required';
}

/** Lo que contó el servicio de un fallo. */
async function errorDe(res: Response): Promise<ErrorPDF> {
  let mensaje = `HTTP ${res.status}`;
  let codigo: string | undefined;
  let detalles: Record<string, string> | undefined;
  try {
    const j = (await res.json()) as {
      message?: string;
      error?: string | { message?: string };
      details?: Record<string, string>;
    };
    // `error` puede ser el texto del BFF o el sobre de httpx (el 401 sin sesión,
    // `respuestaSinSesion`): un objeto aquí acababa como «[object Object]».
    const delSobre = typeof j.error === 'object' ? j.error?.message : j.error;
    mensaje = j.message ?? delSobre ?? mensaje;
    detalles = j.details;
    // `error` del BFF («download_failed», «too_large») también es un CÓDIGO, no
    // un texto: sin recogerlo aquí acababa impreso tal cual en la pantalla del
    // usuario, que es lo que hacía antes. Y del sobre, su `code`: sin él, la sesión
    // caída no decía «vuelve a entrar» (`pdf.error.session`).
    codigo = codigoDeError(j);
  } catch {
    // respuesta sin JSON: se queda el mensaje genérico
  }
  return new ErrorPDF(mensaje, codigo, res.status, detalles);
}

/** Un fichero del documento o sacado de él, en sus bytes. */
async function pedirFichero(cuerpo: Record<string, unknown>, url = '/api/pdf'): Promise<Blob> {
  const r = await fetch(url, {
    method: 'POST',
    headers: { 'content-type': 'application/json' },
    body: JSON.stringify(cuerpo),
  });
  if (!r.ok) throw await errorDe(r);
  return await r.blob();
}

async function pedir<T>(url: string, cuerpo: unknown): Promise<T> {
  const res = await fetch(url, {
    method: 'POST',
    headers: { 'content-type': 'application/json' },
    body: JSON.stringify(cuerpo),
  });
  const tipo = res.headers.get('content-type') ?? '';
  if (!res.ok) throw await errorDe(res);
  if (tipo.includes('image/svg')) return (await res.text()) as T;
  if (tipo.includes('multipart/form-data')) return (await res.formData()) as T;
  return (await res.json()) as T;
}

/** Fragmento de texto que se puede sustituir, con lo que decide si se puede. */
export interface FragmentoEditable {
  id: number;
  pagina: number;
  texto: string;
  x: number;
  y: number;
  tamano: number;
  ancho_disponible: number;
  fuente_incrustada: boolean;
  subconjunto: boolean;
  /** La fuente no dice qué letras usa: se puede borrar, no reescribir. */
  letras_desconocidas?: boolean;
}

export interface CapaDocumento {
  id: number;
  nombre: string;
  visible: boolean;
  /** Lo hondo que cuelga de otras en la lista, y el título que la abarca. */
  nivel?: number;
  grupo?: string;
  /** Quien la hizo no quiere que se encienda ni se apague. */
  bloqueada?: boolean;
  /** Si se puede mover en la lista. */
  sube?: boolean;
  baja?: boolean;
}

export interface AnalisisEdicion {
  fragmentos: FragmentoEditable[] | null;
  /** Cuántas se ven en la página. */
  num_imagenes: number;
  capas: CapaDocumento[] | null;
  avisos: string[] | null;
}

export interface IncumplimientoArchivo {
  codigo: string;
  detalle?: string;
  bloqueante: boolean;
  /** Lo resuelve la copia PDF/A al hacerla. */
  arreglable?: boolean;
}

export interface InformeArchivo {
  cumple_pdfa: boolean;
  /** Se puede hacer una copia PDF/A, aunque el documento todavía no cumpla. */
  se_puede: boolean;
  cumple_pdfua: boolean;
  problemas: IncumplimientoArchivo[] | null;
}

/**
 * Lo que hace falta para decidir si se ofrece «reconocer texto».
 *
 * `disponible` es del SERVIDOR y no del documento: dice si hay servicio de
 * reconocimiento detrás (ADR-0034). `paginas_sin_texto` es del documento. Se
 * necesitan las dos, y son cosas distintas: un servidor sin OCR y un documento
 * que ya tiene texto llevan al mismo sitio —no enseñar el botón— por motivos
 * que no se parecen en nada.
 */
export type EstadoOCR = {
  paginas_sin_texto: number[] | null;
  /** Las que llevan una capa puesta aquí: reconocerlas otra vez la sustituye. */
  paginas_reconocidas?: number[] | null;
  total: number;
  disponible: boolean;
  idiomas?: string[];
};

/** Las páginas («1-3,7») que se han enderezado y las que se han limpiado; vacío, ninguna. */
export interface EscaneosMejorados {
  enderezadas: string;
  limpias: string;
}

/** Una petición de firma (`pdfpedirfirma.go`), con la otra persona ya resuelta. */
export interface PeticionFirma {
  id: string;
  requester: string;
  requester_name?: string;
  recipient: string;
  recipient_email?: string;
  file_id: string;
  path: string;
  message?: string;
  status: 'pendiente' | 'en_espera' | 'firmada' | 'rechazada' | 'cancelada' | 'caducada';
  created_at: string;
  resolved_at?: string;
  signed_path?: string;
  /**
   * Quien firma es de OTRA organización (ADR 0057). En las recibidas, `path` es la
   * copia en mi unidad —vacía hasta traerla con `firmas.abrir`— y `name` el nombre
   * del fichero. En las pedidas, una firmada sin `signed_path` se trae con
   * `firmas.traer`.
   */
  external?: boolean;
  name?: string;
  /** Quien pide (en las recibidas) o a quien se pidió (en las pedidas). */
  persona?: { email: string; name?: string };
  /**
   * Varias personas en orden (mig. 0034): las de una misma cadena comparten `chain` y
   * firman por `step`, desde 0 (sin él, 0). Solo la del turno está pendiente; las
   * siguientes, `en_espera`.
   */
  chain?: string;
  step?: number;
  /** Cuándo deja de poder firmarse; sin ella, nunca. */
  expires_at?: string;
  remind_every_days?: number;
}

/** Opciones de una petición: confirmar a alguien de fuera, caducidad y recordatorios. */
export interface OpcionesPedirFirma {
  /**
   * La confirmación de sacar el PDF por un enlace de Drive hacia esa persona de otra
   * organización (ADR 0057): el `confirm` de los detalles del 409.
   */
  confirm?: string;
  /** A los cuántos días caduca (0 o sin él, nunca). */
  caducaDias?: number;
  /** Cada cuántos días se le recuerda a quien tiene el turno (0 o sin él, nunca). */
  recordarDias?: number;
}

/**
 * Las pedidas de un fichero, agrupadas: cada cadena junta y en su orden, cada suelta
 * sola; lo más reciente antes. Una cadena se reconoce por su primera persona, que es la
 * de la ruta original (las siguientes cambian de ruta al firmar la anterior).
 */
export function pedidasDe(sent: PeticionFirma[], path: string): PeticionFirma[][] {
  const cadenas = new Map<string, PeticionFirma[]>();
  for (const p of sent) {
    if (!p.chain) continue;
    const c = cadenas.get(p.chain) ?? [];
    c.push(p);
    cadenas.set(p.chain, c);
  }
  const grupos: PeticionFirma[][] = [];
  for (const p of sent) {
    if (!p.chain) {
      if (p.path === path) grupos.push([p]);
      continue;
    }
    const c = (cadenas.get(p.chain) ?? []).sort((a, b) => (a.step ?? 0) - (b.step ?? 0));
    if ((c[0]?.step ?? 0) === 0 && c[0] === p && p.path === path) grupos.push(c);
  }
  return grupos.sort((a, b) => (b[0]?.created_at ?? '').localeCompare(a[0]?.created_at ?? ''));
}

export interface PeticionesFirma {
  received: PeticionFirma[];
  sent: PeticionFirma[];
  /** A quién he bloqueado (ADR 0059): sus peticiones de fuera no me llegan. */
  blocked?: { sub: string; name?: string; created_at: string }[];
}

/** Cómo se enseña a la otra persona: su nombre, su correo o lo que haya. */
export function quienFirma(p: PeticionFirma, lado: 'received' | 'sent'): string {
  return (
    p.persona?.name ||
    p.persona?.email ||
    (lado === 'received' ? (p.requester_name ?? '') : (p.recipient_email ?? ''))
  );
}

/** La pendiente que alguien me ha pedido firmar sobre ESTE fichero, si la hay. */
export function pendienteDe(ps: PeticionesFirma | null, path: string): PeticionFirma | undefined {
  return ps?.received.find((p) => p.status === 'pendiente' && p.path !== '' && p.path === path);
}

/** El nombre del PDF de una petición: de fuera, el suyo aunque no haya ruta. */
export function nombreDePeticion(p: PeticionFirma): string {
  return p.name ?? p.path.slice(p.path.lastIndexOf('/') + 1);
}

/** Los trazos de una rúbrica dibujada, en coordenadas del lienzo de Firmar (480×148). */
export type Trazos = [number, number][][];

/**
 * La rúbrica que la persona pidió recordar («Recordar mi firma»), guardada cifrada
 * en su cuenta (`/api/pdf-rubrica` → Sytue ID). Es una comodidad: si no se puede
 * leer o guardar, se firma igual, así que nada de esto lanza.
 */
export const rubrica = {
  /** La guardada, o null si no hay ninguna (o no se pudo saber). */
  leer: async (): Promise<Trazos | null> => {
    try {
      const r = await fetch('/api/pdf-rubrica', { credentials: 'include' });
      if (!r.ok) return null;
      const cuerpo = (await r.json()) as { trazos?: unknown };
      return Array.isArray(cuerpo.trazos) && cuerpo.trazos.length > 0
        ? (cuerpo.trazos as Trazos)
        : null;
    } catch {
      return null;
    }
  },
  /** Guarda (o sustituye) la rúbrica. true si quedó guardada. */
  guardar: async (trazos: Trazos): Promise<boolean> => {
    try {
      const r = await fetch('/api/pdf-rubrica', {
        method: 'PUT',
        credentials: 'include',
        headers: { 'content-type': 'application/json' },
        body: JSON.stringify({ trazos: redondear(trazos) }),
      });
      return r.ok;
    } catch {
      return false;
    }
  },
  /** La olvida. true si ya no queda ninguna guardada. */
  olvidar: async (): Promise<boolean> => {
    try {
      const r = await fetch('/api/pdf-rubrica', { method: 'DELETE', credentials: 'include' });
      return r.ok;
    } catch {
      return false;
    }
  },
};

/**
 * Una décima de punto del lienzo basta para que el trazo sea el mismo, y el JSON
 * que se cifra y guarda ocupa la mitad. Se acota al lienzo: un puntero capturado
 * puede salirse un poco del recuadro y el servicio rechaza lo que cae fuera.
 */
export function redondear(trazos: Trazos): Trazos {
  const en = (v: number, max: number) => Math.round(Math.min(max, Math.max(0, v)) * 10) / 10;
  return trazos
    .filter((t) => t.length > 0)
    .map((t) => t.map(([x, y]) => [en(x, 480), en(y, 148)] as [number, number]));
}

/**
 * Las versiones del PDF en Drive (`/api/pdf-versiones`). Cada cambio guardado deja
 * la anterior como versión, y restaurar no borra nada: la actual pasa a ser una más.
 */
export const versiones = {
  /** Una página del historial, la actual primero. */
  listar: async (path: string, cursor?: string): Promise<FileVersionPage> => {
    const q = new URLSearchParams({ path });
    if (cursor) q.set('cursor', cursor);
    const r = await fetch(`/api/pdf-versiones?${q}`, { credentials: 'include' });
    if (!r.ok) throw new ErrorPDF(`HTTP ${r.status}`, undefined, r.status);
    return (await r.json()) as FileVersionPage;
  },
  /** Hace actual esa versión. Lanza `ErrorPDF` con el estado (403: solo lectura). */
  restaurar: (path: string, version: number) =>
    pedir<{ ok: boolean }>('/api/pdf-versiones', { path, version }),
  /** Dónde se ve una versión archivada, SIN el prefijo de la app (lo pone `r()`). */
  rutaDeVersion: (path: string, version: number): string =>
    `/api/pdf-versiones?${new URLSearchParams({ path, version: String(version) })}`,
};

export const firmas = {
  listar: async (): Promise<PeticionesFirma> => {
    const r = await fetch('/api/pdf-firmas');
    if (!r.ok) throw new ErrorPDF(`HTTP ${r.status}`, undefined, r.status);
    return (await r.json()) as PeticionesFirma;
  },
  /**
   * Pide firmar `path` a `firmantes`: con una persona, una petición; con varias, una
   * cadena en ese orden. El servicio contesta 409 con quién confirmar si la única
   * persona es de otra organización (ver {@link OpcionesPedirFirma.confirm}).
   */
  pedir: (path: string, firmantes: string[], mensaje: string, o: OpcionesPedirFirma = {}) =>
    pedir<unknown>('/api/pdf-firmas', {
      op: 'pedir',
      path,
      firmantes,
      mensaje,
      confirm: o.confirm ?? '',
      caducaDias: o.caducaDias ?? 0,
      recordarDias: o.recordarDias ?? 0,
    }),
  /** De fuera: trae el PDF a mi unidad y devuelve la petición con su `path`. */
  abrir: (id: string) => pedir<PeticionFirma>('/api/pdf-firmas', { op: 'abrir', id }),
  /** De fuera: trae la copia firmada a mi unidad. */
  traer: (id: string) => pedir<PeticionFirma>('/api/pdf-firmas', { op: 'traer', id }),
  entregar: (id: string, path: string) =>
    pedir<PeticionFirma>('/api/pdf-firmas', { op: 'entregar', id, path }),
  rechazar: (id: string) => pedir<PeticionFirma>('/api/pdf-firmas', { op: 'rechazar', id }),
  cancelar: (id: string) => pedir<{ ok: true }>('/api/pdf-firmas', { op: 'cancelar', id }),
  /** De fuera: bloquea a quien me la pidió (ADR 0059). No se le dice. */
  bloquear: (id: string) => pedir<{ ok: true }>('/api/pdf-firmas', { op: 'bloquear', id }),
  desbloquear: (sub: string) => pedir<{ ok: true }>('/api/pdf-firmas', { op: 'desbloquear', sub }),
};

export const api = {
  contenido: (path: string, clave?: string) =>
    pedir<Contenido>('/api/pdf', { path, op: 'contenido', clave }),

  /**
   * Abre con un certificado un PDF cifrado para él. `pkcs12` es el `.p12` en base64;
   * lo que vuelve es la ficha que se manda después como `clave`, en vez de él.
   */
  certificado: (path: string, pkcs12: string, clavePkcs12: string) =>
    pedir<{ clave: string }>('/api/pdf', { path, op: 'certificado', pkcs12, clavePkcs12 }),

  /** Dibuja un LOTE de páginas: «1-4». Devuelve número de página → SVG. */
  render: (
    path: string,
    paginas: string,
    escala: number,
    clave?: string,
    { anotaciones, lineas, pintada, firma }: ComoSeDibuja & { firma?: number } = {},
  ) =>
    pedir<{ paginas: Record<string, string>; total: number }>('/api/pdf', {
      path,
      op: 'render',
      paginas,
      escala,
      clave,
      ...(anotaciones ? { anotaciones } : {}),
      ...(lineas ? { lineas } : {}),
      ...(firma ? { firma } : {}),
      ...(pintada ? { pintada } : {}),
    }),

  texto: (path: string, clave?: string) =>
    pedir<{ paginas: (Fragmento[] | null)[] }>('/api/pdf', { path, op: 'texto', clave }),

  /** Lo que dice uno y no el otro, con sus sitios, y qué página va con cuál. */
  compararLado: (dos: LosDosPdf) =>
    pedir<ComparacionLado>('/api/pdf', { ...dos, op: 'comparar', modo: 'lado' }),

  /** Lo mismo, como comentarios que ponerle al segundo con la operación de anotar. */
  cambiosComoComentarios: (dos: LosDosPdf, rotulos: string) =>
    pedir<{ anotaciones: unknown[] }>('/api/pdf', {
      ...dos,
      op: 'comparar',
      modo: 'lado',
      salida: 'comentarios',
      rotulos,
    }),

  /** Compara los PÍXELES de esas parejas de páginas; con una sola, da también su resaltado. */
  compararVisual: <T>(dos: LosDosPdf & { parejas: string; tolerancia: number }) =>
    pedir<T>('/api/pdf', { ...dos, op: 'comparar', modo: 'visual' }),

  /** El informe de cada firma: integridad, cambios posteriores, sello y confianza. */
  verificar: (path: string, clave?: string) =>
    pedir<InformeVerificacion>('/api/pdf', { path, op: 'verificar', clave }),

  analizarEdicion: (path: string, pagina: number, clave?: string) =>
    pedir<AnalisisEdicion>('/api/pdf', { path, op: 'analizar-edicion', pagina, clave }),

  /** Las imágenes de esas páginas («3-6»). */
  imagenes: (path: string, paginas: string, clave?: string) =>
    pedir<{ imagenes: ObjetoDePagina[] | null }>('/api/pdf', {
      path,
      op: 'imagenes',
      paginas,
      clave,
    }),

  /** Las imágenes y las formas. */
  objetos: (path: string, paginas: string, clave?: string) =>
    pedir<{ objetos: ObjetoDePagina[] | null }>('/api/pdf', {
      path,
      op: 'objetos',
      paginas,
      clave,
    }),

  /** Los bloques de texto de esas páginas. */
  textos: (path: string, paginas: string, clave?: string) =>
    pedir<{ textos: TextoDePagina[] | null }>('/api/pdf', { path, op: 'textos', paginas, clave }),

  /** Lo que dicen esas páginas («3,4,5»), para leerlo en una columna. */
  refluido: (path: string, paginas: string, clave?: string) =>
    pedir<{ paginas: PaginaRefluida[] | null }>('/api/pdf', {
      path,
      op: 'refluido',
      paginas,
      clave,
    }),

  /** Las palabras de esas páginas —vacío, de todas— y, si se da, las de un texto seleccionado. */
  contar: (path: string, paginas: string, texto: string, clave?: string) =>
    pedir<{ paginas: Recuento; seleccion?: Recuento }>('/api/pdf', {
      path,
      op: 'contar',
      paginas,
      texto,
      clave,
    }),

  /** Lo resaltado, subrayado y tachado, escrito en «txt», «csv» o «md» con esas palabras. */
  textoMarcado: (path: string, campos: CamposDeLoMarcado, clave?: string) =>
    pedir<TextoMarcado>('/api/pdf', { path, op: 'texto-marcado', ...campos, clave }),

  /** Las etiquetas del documento y lo que le falta a quien lo lee sin verlo. */
  accesibilidad: (path: string, clave?: string) =>
    pedir<InformeDeAccesibilidad>('/api/pdf', { path, op: 'accesibilidad', clave }),

  optimizable: (path: string, clave?: string) =>
    pedir<LoOptimizable>('/api/pdf', { path, op: 'optimizable', clave }),
  comprobarArchivo: (path: string, clave?: string) =>
    pedir<InformeArchivo>('/api/pdf', { path, op: 'comprobar-archivo', clave }),

  comprobarImprenta: (path: string, campos: OpcionesDeImprenta, clave?: string) =>
    pedir<InformeDeImprenta>('/api/pdf', { path, op: 'comprobar-imprenta', campos, clave }),

  /** Cuánta tinta de cada una lleva una página, punto a punto (`leerTintas`). */
  tintas: (path: string, campos: OpcionesDeTintas, clave?: string) =>
    pedir<TintasDeLaPagina>('/api/pdf', { path, op: 'tintas', campos, clave }),

  estadoOCR: (path: string, clave?: string) =>
    pedir<EstadoOCR>('/api/pdf', {
      path,
      op: 'estado-ocr',
      clave,
    }),

  /** Las palabras de las que no se fía el reconocedor, en esas páginas («4-20») o en todas. */
  repasar: (path: string, paginas: string, clave?: string) =>
    pedir<RepasoDeOCR>('/api/pdf', { path, op: 'repasar', paginas, clave }),

  /** Qué cambiaría un reemplazo, SIN cambiarlo: la lista se revisa antes. */
  buscarTexto: (path: string, busqueda: Record<string, unknown>, clave?: string) =>
    pedir<{ coincidencias: Coincidencia[] | null }>('/api/pdf', {
      path,
      op: 'buscar-texto',
      busqueda,
      clave,
    }),

  /** Dónde está, letra a letra, lo que se busca para censurarlo. No cambia nada. */
  /** Con `fichero`, en uno del equipo: `path` es solo su nombre. */
  buscarZonas: async (
    path: string,
    busqueda: Record<string, unknown>,
    clave?: string,
    fichero?: File,
  ) =>
    pedir<ZonasEncontradas>('/api/pdf', {
      path,
      op: 'buscar-zonas',
      busqueda,
      clave,
      ...(fichero ? { original: await leerBase64(fichero) } : {}),
    }),

  /** Texto plano de cada página (0-based), para el índice de texto completo (`op=texto-paginas`). */
  textoPorPagina: async (path: string, clave?: string, fichero?: File) =>
    pedir<{ paginas: string[] }>('/api/pdf', {
      path,
      op: 'texto-paginas',
      clave,
      ...(fichero ? { original: await leerBase64(fichero) } : {}),
    }),

  /** Las marcas de agua, encabezados, pies y numeraciones que ya lleva. */
  capasPuestas: (path: string, clave?: string) =>
    pedir<{ capas: CapaPuesta[] | null }>('/api/pdf', { path, op: 'capas-puestas', clave }),

  /** Los marcadores que saldrían de los títulos. No cambia nada. */
  proponerIndice: (path: string, clave?: string) =>
    pedir<MarcadoresPropuestos>('/api/pdf', { path, op: 'proponer-indice', clave }),

  /** En qué ficheros quedaría. No cambia nada. */
  proponerDivision: (path: string, division: DivisionPedida, clave?: string) =>
    pedir<DivisionPropuesta>('/api/pdf', { path, op: 'proponer-division', division, clave }),

  /** Los destinos con nombre, y quién los usa. */
  destinos: (path: string, clave?: string) =>
    pedir<DestinosDelDocumento>('/api/pdf', { path, op: 'destinos', clave }),

  /** Las zonas que alguien marcó para censurar y siguen sin taparse. */
  censuraPendiente: (path: string, clave?: string) =>
    pedir<{ marcas: MarcaDeCensura[] }>('/api/pdf', { path, op: 'censura-pendiente', clave }),

  /** Lo que el documento haría en un lector que ejecute sus acciones. */
  acciones: (path: string, clave?: string) =>
    pedir<AccionesDelDocumento>('/api/pdf', { path, op: 'acciones', clave }),

  /** Los artículos, en el orden en que están. */
  articulos: (path: string, clave?: string) =>
    pedir<{ articulos: Articulo[] }>('/api/pdf', { path, op: 'articulos', clave }),

  /** En qué se va el tamaño del fichero. */
  espacio: (path: string, clave?: string) =>
    pedir<EspacioDelDocumento>('/api/pdf', { path, op: 'espacio', clave }),
  fuentes: (path: string, clave?: string) =>
    pedir<{ fuentes: FuenteDelDocumento[] }>('/api/pdf', { path, op: 'fuentes', clave }),

  /** Esas páginas (vacío, todas) en otro formato. */
  exportar: (path: string, paginas: string, exportar: OpcionesDeExportar, clave?: string) =>
    pedirFichero({ path, op: 'exportar', paginas, exportar, clave }),

  /** Los valores del formulario en XFDF, el formato de intercambio (ISO 19444-1). */
  exportarDatos: (path: string, clave?: string) =>
    pedirFichero({ path, op: 'exportar-datos', clave }),

  /** Los comentarios del documento en FDF, para mandarlos sin él. */
  exportarComentarios: (path: string, clave?: string) =>
    pedirFichero({ path, op: 'exportar-comentarios', clave }),

  /** Los datos de varios formularios a una hoja, y al revés (`/api/pdf-datos`). */
  hojaDeDatos: async (
    path: string,
    { campos, ficheros = [], ...lleva }: PeticionDeDatos,
    clave?: string,
  ): Promise<DatosDeFormularios> => {
    const sueltos = await Promise.all(
      ficheros.map(async (f) => ({ nombre: f.name, datos: await leerBase64(f) })),
    );
    const cuerpo = { path, clave, ...campos, ...lleva, ficheros: sueltos };
    const r = await pedir<FormData>('/api/pdf-datos', cuerpo);
    const informe = informeDeDatos(r.get('informe') as string | null);
    return { datos: r.get('datos') as File, informe };
  },

  /** Campos que el impreso parece pedir. Se PROPONEN: crearlos es otro paso. */
  detectarCampos: (path: string, pagina: number, clave?: string) =>
    pedir<{ propuestas: PropuestaCampo[] | null }>('/api/pdf', {
      path,
      op: 'detectar-campos',
      pagina,
      clave,
    }),

  /** Los totales del formulario con lo escrito y aún sin guardar. */
  calcular: (path: string, valores: Record<string, string>, clave?: string) =>
    pedir<FormularioCalculado>('/api/pdf', { path, op: 'calcular', valores, clave }),

  /** Saca un fichero incrustado. Devuelve el binario tal cual llega. */
  adjunto: (path: string, nombre: string, clave?: string, cual?: number) =>
    pedirFichero({ path, op: 'adjunto', nombre, clave, cual }),

  /** Los bytes de un vídeo, un sonido… de una página, por su `id`. */
  multimedia: (path: string, multimedia: string, clave?: string) =>
    pedirFichero({ path, op: 'adjunto', multimedia, clave }),

  aplicar: (cuerpo: Record<string, unknown>) =>
    pedir<{
      resource?: unknown;
      path: string;
      copia: boolean;
      ahorro?: number;
      bytes?: number;
      /** Resumen del reconocimiento: páginas leídas y saltadas por no tener imagen. */
      ocrPaginas?: number;
      ocrSinImagen?: number;
      /** Campos que encajaron al importar un XFDF. */
      camposImportados?: number;
      /** Lo que se hizo con cada comentario al traerlos. */
      comentarios?: ComentariosTraidos;
      /** Fragmentos cambiados por un reemplazo. */
      reemplazos?: number;
      /** Letras del texto editado que salieron con la fuente de sustitución. */
      letrasSustituidas?: number;
      /** Las que siguen siendo texto al convertirlo en trazados. */
      letrasComoTexto?: number;
      /** Imágenes que una censura quitó enteras, tras confirmarlo. */
      imagenesQuitadas?: number;
      /** Las páginas («1-3,7») donde pasar a grises dejó algo en color. */
      conColor?: string;
      escaneos?: EscaneosMejorados;
      /** Lleva un XMP que no se entiende: otro lector puede enseñar las propiedades de antes. */
      metadatosXmp?: boolean;
      /** Era PDF/A: «perdido» si el cambio no cumplía y se quitó la marca, «rebajado» si bajó de «a» a «b». */
      pdfa?: 'perdido' | 'rebajado';
      /** Lo reunido al añadir la validación a largo plazo (`validacion`). */
      ltv?: InformeLTV;
    }>('/api/pdf-aplicar', cuerpo),

  /** Varias operaciones seguidas sobre un documento, y el resultado en una copia. */
  encadenar: async ({ ruta, fichero, ...encargo }: Encargo) =>
    pedir<ResultadoDeEncargo>('/api/pdf-aplicar', {
      path: ruta,
      ...encargo,
      ...(fichero ? { original: await leerBase64(fichero) } : {}),
    }),

  /** Prepara un PDF listo para imprimir (marcas de corte, sangrado, sobreimpresión o marcadores). */
  imprimir: (path: string, campos: Record<string, string>, clave?: string) =>
    pedirFichero(
      { path, op: 'paginas', destino: 'imprimir', clave, campos: { ...campos, op: 'imprimir' } },
      '/api/pdf-aplicar',
    ),

  /** Los PDF de esas rutas; una carpeta son todos los suyos. */
  pdfsDe: (rutas: string[]) =>
    pedir<{ rutas: string[]; omitidos: DocumentoOmitido[] }>('/api/pdf-datos', {
      op: 'pdfs',
      rutas,
    }),
};

/* --------------------------------------------------------------------------
 * Coordenadas
 *
 * El render entrega la página en coordenadas de SVG —origen arriba-izquierda,
 * Y hacia abajo, y ya con /Rotate aplicado—; el motor de anotaciones espera las
 * del PDF —origen abajo-izquierda, sin rotar—. Convertir mal es el fallo que
 * deja el resaltado media página más arriba, así que la vuelta se escribe UNA
 * vez y se usa en todos los sitios.
 * ------------------------------------------------------------------------ */

/** De coordenadas del SVG dibujado a coordenadas del PDF. */
export function aPDF(p: Pagina, sx: number, sy: number): [number, number] {
  const [x0, y0, x1, y1] = p.caja;
  switch (p.rotacion) {
    case 90:
      return [sy + x0, sx + y0];
    case 180:
      return [x1 - sx, sy + y0];
    case 270:
      return [x1 - sy, y1 - sx];
    default:
      return [sx + x0, y1 - sy];
  }
}

/** De coordenadas del PDF a las del SVG dibujado. Es la inversa exacta. */
export function aSVG(p: Pagina, px: number, py: number): [number, number] {
  const [x0, y0, x1, y1] = p.caja;
  switch (p.rotacion) {
    case 90:
      return [py - y0, px - x0];
    case 180:
      return [x1 - px, py - y0];
    case 270:
      return [y1 - py, x1 - px];
    default:
      return [px - x0, y1 - py];
  }
}

/** Rectángulo del PDF (x0,y0,x1,y1) a caja del SVG {x,y,ancho,alto}. */
export function rectEnSVG(
  p: Pagina,
  r: [number, number, number, number],
): { x: number; y: number; ancho: number; alto: number } {
  const [ax, ay] = aSVG(p, r[0], r[1]);
  const [bx, by] = aSVG(p, r[2], r[3]);
  return {
    x: Math.min(ax, bx),
    y: Math.min(ay, by),
    ancho: Math.abs(bx - ax),
    alto: Math.abs(by - ay),
  };
}

/** `#rrggbb` → componentes 0-1, que es como los quiere el motor. */
export function colorARGB(hex: string): [number, number, number] {
  const n = parseInt(hex.replace('#', ''), 16);
  return [((n >> 16) & 255) / 255, ((n >> 8) & 255) / 255, (n & 255) / 255];
}

/** Componentes 0-1 → `#rrggbb`, para pintar en el navegador. */
export function rgbAColor(c: [number, number, number] | undefined): string {
  if (!c) return '#f9b923';
  const v = (x: number) =>
    Math.max(0, Math.min(255, Math.round(x * 255)))
      .toString(16)
      .padStart(2, '0');
  return `#${v(c[0])}${v(c[1])}${v(c[2])}`;
}

/**
 * Los tramos en que el índice parte el documento.
 *
 * Cada marcador de primer nivel abre un tramo y el siguiente lo cierra; el
 * último llega al final. Es «dividir por marcadores» de Foxit, y sale entero de
 * dos cosas que ya existen —el índice leído y extraer un rango—, así que no
 * necesita ni endpoint ni un ZIP con N ficheros que el navegador bloquearía.
 */
export function tramosDelIndice(
  indice: Marcador[],
  total: number,
): { titulo: string; rango: string }[] {
  // Los que no dicen a qué página van no pueden abrir un tramo.
  const capitulos = indice.filter((m) => m.nivel === 0 && m.pagina >= 0);
  return capitulos.map((m, i) => {
    const desde = m.pagina + 1;
    const siguiente = capitulos[i + 1];
    const hasta = siguiente ? Math.max(desde, siguiente.pagina) : total;
    return { titulo: m.titulo, rango: desde === hasta ? `${desde}` : `${desde}-${hasta}` };
  });
}

/**
 * Junta los fragmentos de una página en texto seguido, para leerlo en voz alta.
 *
 * Un PDF no guarda párrafos: guarda trozos colocados. «Estimado» y «cliente»
 * pueden ser dos fragmentos de la misma línea, y leerlos por separado suena
 * entrecortado —la voz hace una pausa donde no la hay—. Se agrupan por altura y
 * se ordenan por posición, que es como se leería en papel.
 */
export function textoParaLeer(frags: Fragmento[]): string {
  return lineasDeTexto(frags).join('. ');
}

/**
 * Las líneas de una página, en el orden en que se leen en papel: los fragmentos se
 * agrupan por altura y se ordenan por posición (ver `textoParaLeer`, que las une con una
 * pausa para la voz). Es también lo que escriben «Descargar el texto» y «Copiar el texto
 * de la página», una por renglón. Go: `LineasDeTexto` (apps/fyne/apps/certipdf/api.go).
 */
export function lineasDeTexto(frags: Fragmento[]): string[] {
  if (frags.length === 0) return [];
  // Dos fragmentos son de la misma línea si sus bases caen dentro de media
  // altura de letra. Con un umbral fijo, un pie de página de 6 pt y un título de
  // 30 pt no pueden compartir criterio.
  const orden = [...frags].sort((a, b) => b.y - a.y || a.x - b.x);
  const lineas: Fragmento[][] = [];
  for (const f of orden) {
    const ultima = lineas[lineas.length - 1];
    const base = ultima?.[0];
    if (ultima && base && Math.abs(base.y - f.y) <= Math.max(base.tamano, f.tamano) * 0.5) {
      ultima.push(f);
    } else {
      lineas.push([f]);
    }
  }
  return lineas
    .map((l) =>
      [...l]
        .sort((a, b) => a.x - b.x)
        .map((f) => f.texto.trim())
        .filter((t) => t !== '')
        // Sin espacio entre trozos, «Estimado»+«cliente» se leería como una sola
        // palabra inventada.
        .join(' '),
    )
    .filter((l) => l !== '');
}

/**
 * «Descargar el texto»: el de todas las páginas, una línea por renglón y una línea en
 * blanco entre página y página; las que no tienen capa de texto quedan vacías, para que
 * la página siga siendo la misma. Un salto al final.
 */
export function textoDelPdf(paginas: readonly (Fragmento[] | null)[]): string {
  if (paginas.length === 0) return '';
  return `${paginas.map((f) => lineasDeTexto(f ?? []).join('\n')).join('\n\n')}\n`;
}

/** Los rótulos que pide el resumen de comentarios, ya traducidos. */
export interface RotulosResumen {
  pagina: (n: number) => string;
  tipo: (tipo: string) => string;
  anonimo: string;
}

/** De cada comentario, el que abre su hilo: lo que contesta a una respuesta sigue en él. */
export const hilosDe = (anotaciones: readonly AnotacionLeida[]): number[] =>
  anotaciones.map((a, i) => {
    let de = i;
    for (let x = a; x.respuesta_a !== undefined; x = anotaciones[de]!) de = x.respuesta_a;
    return de;
  });

/**
 * «Resumen de comentarios» de Acrobat: por página, cada anotación con texto, su tipo y
 * su autor, y debajo sus respuestas sangradas. Lo que se ve en el panel, para mandarlo
 * por correo o archivarlo sin el PDF. Vacío si no hay ninguno con texto.
 */
export function resumenDeComentarios(
  anotaciones: readonly AnotacionLeida[],
  r: RotulosResumen,
): string {
  const hilos = hilosDe(anotaciones);
  const linea = (a: AnotacionLeida) =>
    `${r.tipo(a.tipo)} · ${a.autor?.trim() || r.anonimo}: ${(a.texto ?? '').trim().replace(/\s*\n\s*/g, ' ')}`.replace(
      /: $/,
      '',
    );
  const conTexto = (a: AnotacionLeida) => (a.texto ?? '').trim() !== '';
  const porPagina = new Map<number, string[]>();
  for (const [i, a] of anotaciones.entries()) {
    if (a.respuesta_a !== undefined) continue;
    const suyos = anotaciones.filter((b, j) => j !== i && conTexto(b) && hilos[j] === i);
    if (suyos.length === 0 && !conTexto(a)) continue;
    porPagina.set(a.pagina, [
      ...(porPagina.get(a.pagina) ?? []),
      linea(a),
      ...suyos.map((b) => `  ↳ ${linea(b)}`),
    ]);
  }
  const bloques = [...porPagina.keys()]
    .sort((a, b) => a - b)
    .map((p) => [r.pagina(p + 1), ...porPagina.get(p)!].join('\n'));
  return bloques.length === 0 ? '' : `${bloques.join('\n\n')}\n`;
}

/**
 * Si este documento se puede imprimir. Es `puedeAnotar` de la cinta con el permiso de
 * imprimir —y `puedeImprimir` de la app nativa—: abierto con la contraseña del dueño no
 * hay restricción ninguna, así que el permiso solo manda cuando NO se tiene esa clave.
 */
export function puedeImprimir(p: Permisos): boolean {
  return p.Imprimir || !p.SoloConClaveDeDueno;
}

/** Lo mismo para llevarse lo que hay dentro. */
export function puedeCopiar(p: Permisos): boolean {
  return p.Copiar || !p.SoloConClaveDeDueno;
}

/** Lo mismo para comentar, y para cambiar o quitar comentarios. */
export function puedeAnotar(p: Permisos): boolean {
  return p.Anotar || !p.SoloConClaveDeDueno;
}

/** Lo mismo para cambiar lo que dice o cómo se lee. */
export function puedeModificar(p: Permisos): boolean {
  return p.Modificar || !p.SoloConClaveDeDueno;
}

/**
 * Los rangos («5-8») que hay que pedir al motor para tener dibujadas de la 1 a la
 * `hasta`, en tramos de como mucho `lote` páginas.
 *
 * Imprimir necesita TODAS las hojas, y en pantalla solo están las que se han visto: la
 * carga va por lotes según se llega a ellas. Se agrupan las seguidas que faltan para no
 * subir el fichero una vez por página, y un hueco corta el tramo para no volver a pedir
 * lo que ya se tiene. Con `solo`, las demás no hacen falta.
 */
export function rangosQueFaltan(
  dibujadas: Record<number, string>,
  hasta: number,
  lote: number,
  solo?: ReadonlySet<number>,
): [number, number][] {
  const out: [number, number][] = [];
  let desde = 0;
  for (let n = 1; n <= hasta + 1; n++) {
    const falta = n <= hasta && dibujadas[n] === undefined && (!solo || solo.has(n));
    if (falta && desde === 0) desde = n;
    if (desde !== 0 && (!falta || n - desde === lote)) {
      out.push([desde, n - 1]);
      desde = falta ? n : 0;
    }
  }
  return out;
}
