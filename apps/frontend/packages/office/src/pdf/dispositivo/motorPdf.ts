/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * EL MOTOR DE PDF EN EL DISPOSITIVO (ADR 0086, «Firmar en el dispositivo», tercera
 * entrega).
 *
 * Para un PDF de la bóveda el servicio de Docs no puede dibujar ni editar nada: no ve
 * el fichero. Así que aquí corre el MISMO motor (`apps/nucleo/pdf`) compilado a
 * WebAssembly (`apps/nucleo/cmd/pdf-wasm`), servido como un módulo más del núcleo de
 * cliente (`/api/client-core/?module=pdf`, con su manifiesto y su huella SHA-256, como
 * `office` y `mail`) y ejecutado en un worker por `PqcRuntime`. Se carga SOLO cuando el
 * estudio de la bóveda abre un PDF (`import()` dinámico): el estudio del servidor y el
 * resto de la app no lo descargan nunca.
 *
 * El módulo no tiene red, ni claves, ni almacenamiento. Los bytes entran y salen por
 * `postMessage`; cifrarlos y guardarlos en la bóveda es cosa de quien llama. Ni el PDF
 * ni nada de él sale de este dispositivo por aquí: lo único que se pide a la red son
 * los tres ficheros del módulo (manifiesto, `wasm_exec.js` y `core.wasm`), que no
 * llevan nada del documento.
 */
import { informeDeDatos, type InformeDeDatos } from '../hojas';
import { comentariosTraidos, type ComentariosTraidos } from '../intercambio';
import { ErrorPDF, type Contenido, type EscaneosMejorados } from '../api';
import type { ComoSeDibuja } from '../visor';
import type { DibujarRecuadro } from './pades';

/** Lo que una operación que cambia el documento devuelve. */
export interface EdicionLocal {
  /** El documento nuevo (o el JSON/XFDF de una lectura del formulario). */
  datos: Uint8Array<ArrayBuffer>;
  tipo: string;
  /** La edición quitó (`perdido`) o rebajó (`rebajado`) la marca PDF/A. */
  pdfa?: 'perdido' | 'rebajado' | undefined;
  /** Comprimir: bytes antes, después y ahorro en %. */
  antes?: number | undefined;
  despues?: number | undefined;
  ahorro?: number | undefined;
  importados?: number | undefined;
  /** Traer comentarios: qué se hizo con cada uno. */
  comentarios?: ComentariosTraidos | undefined;
  /** Entre formularios y una hoja: lo que entró y lo que no. */
  informe?: InformeDeDatos | undefined;
  /** Propiedades: lleva un XMP que no se entiende y sigue diciendo lo de antes. */
  xmp?: boolean | undefined;
  /** Buscar y reemplazar: cuántos fragmentos cambiaron. */
  reemplazos?: number | undefined;
  /** Editar: letras que salieron con la fuente de sustitución. */
  letrasSustituidas?: number | undefined;
  /** De un texto pasado a PDF, si algún carácter no se ha podido escribir. */
  letrasPerdidas?: boolean | undefined;
  /** Convertir en trazados: las que siguen siendo texto. */
  letrasComoTexto?: number | undefined;
  /** Censurar: imágenes quitadas enteras tras confirmarlo. */
  imagenesQuitadas?: number | undefined;
  /** Pasar a grises: las páginas donde queda algo en color. */
  conColor?: string | undefined;
  /** Mejorar escaneos: en qué páginas. */
  escaneos?: EscaneosMejorados | undefined;
  /** Tras una numeración Bates, el número que sigue. */
  siguiente?: string | undefined;
}

/** El motor, tal y como lo usa el estudio de la bóveda. Sustituible en pruebas. */
export interface MotorPdf {
  /** Abre un PDF (el motor se queda con una COPIA) y devuelve su id y su contenido. */
  abrir: (pdf: Uint8Array, clave?: string) => Promise<{ doc: string; contenido: Contenido }>;
  /**
   * La ficha con que se abre (`clave`) un PDF cifrado para un certificado: con el
   * `.p12` y su contraseña, que no salen del motor ni se guardan.
   */
  certificado: (pdf: Uint8Array, pkcs12: Uint8Array, clavePkcs12: string) => Promise<string>;
  /** Dibuja un lote de páginas («1-4») en SVG: número de página → SVG. */
  render: (
    doc: string,
    paginas: string,
    escala: number,
    /** `firma`: como estaba al firmarlo con esa, contada desde uno. */
    como?: ComoSeDibuja & { firma?: number },
  ) => Promise<Record<number, string>>;
  anotar: (doc: string, campos: Record<string, string>, autor: string) => Promise<EdicionLocal>;
  /** `datos` es el XFDF o el FDF de `importar-datos` o `importar-comentarios`. */
  formulario: (
    doc: string,
    campos: Record<string, string>,
    nombre: string,
    datos?: Uint8Array,
  ) => Promise<EdicionLocal>;
  /**
   * `reunir` los datos de unos PDF sin abrir (`ficheros`) en una hoja, o `repartir` y
   * `mirar-hoja`, que llevan una (`datos`) al documento abierto.
   */
  hoja: (
    doc: string,
    campos: Record<string, string>,
    nombre: string,
    lleva: { ficheros?: { nombre: string; datos: Uint8Array }[]; datos?: Uint8Array },
  ) => Promise<EdicionLocal>;
  /** Un PDF nuevo: `imagenes-a-pdf`, `texto-a-pdf` o `plantilla` (con `campos`). */
  crear: (
    op: string,
    ficheros: Uint8Array[],
    campos?: Record<string, string>,
  ) => Promise<EdicionLocal>;
  /**
   * `combinar` (varios, en su orden), `extraer` (o reordenar), `borrar`, `rotar` y las
   * capas de un documento (`marca-agua`, `fondo`, `numerar`, `bates`, `encabezado`, `pie`),
   * las dos primeras también con una imagen o un PDF en `fichero`.
   */
  paginas: (
    docs: string[],
    campos: Record<string, string>,
    fichero?: Uint8Array,
  ) => Promise<EdicionLocal>;
  herramienta: (doc: string, campos: Record<string, string>) => Promise<EdicionLocal>;
  /** `proteger` (AES-256), `desproteger`, `metadatos`, `sanear` y `redactar`. */
  proteger: (doc: string, campos: Record<string, string>) => Promise<EdicionLocal>;
  /**
   * `analizar` y buscar sin aplicar (JSON); `texto`, `buscar-reemplazar` con
   * `aplicar=1`, `imagen` (con `fichero`, o sin él para quitarla), `capas`, `indice`,
   * `adjuntar` (el `fichero` que se incrusta) y `quitar-adjunto`.
   */
  editar: (
    doc: string,
    campos: Record<string, string>,
    fichero?: Uint8Array,
  ) => Promise<EdicionLocal>;
  /** Compara dos documentos abiertos: el JSON de `/pdf/compare`. */
  comparar: (a: string, b: string, campos: Record<string, string>) => Promise<unknown>;
  /** El texto de cada página con su posición (`/pdf/text`). */
  texto: (doc: string) => Promise<unknown>;
  /** El informe de las firmas, sin anclas de confianza (`anclas: false`). */
  verificar: (doc: string) => Promise<unknown>;
  /** Dibuja el recuadro visible de una firma: sus objetos PDF (`pades.ts`). */
  firma: DibujarRecuadro;
  /** Un fichero incrustado, en bytes opacos. */
  adjunto: (doc: string, nombre: string, cual?: number) => Promise<Uint8Array<ArrayBuffer>>;
  /** Un vídeo, un sonido… de una página, por su `id`. */
  multimedia: (doc: string, id: string) => Promise<Uint8Array<ArrayBuffer>>;
  cerrar: (doc: string) => Promise<void>;
  /** Para el worker y borra la memoria del motor. */
  apagar: () => void;
}

/** Lo que `PqcRuntime` hace con el módulo: solo `invoke` y `close`. */
export interface EjecutorModulo {
  invoke: <T>(request: Record<string, unknown>, signal?: AbortSignal) => Promise<T>;
  close: () => void;
}

const codificar = (campos: Record<string, string>) =>
  new TextEncoder().encode(JSON.stringify(campos));

type Respuesta = Record<string, unknown> & {
  error?: { codigo?: string; mensaje?: string; params?: Record<string, string> };
};

/**
 * Los errores del motor llegan como el `ErrorPDF` del estudio, con el mismo código que
 * daría el servicio (`pdf_invalidates_signatures`, `pdf_password_required`…): así los
 * enseñan `mensajeDeError` e `invalidaFirmas` sin saber de dónde vienen.
 */
const fallo = (codigo: string, mensaje = codigo, detalles?: Record<string, string>) =>
  new ErrorPDF(mensaje, codigo, undefined, detalles);

function comprobar<T extends Respuesta>(r: T): T {
  if (r.error) throw fallo(r.error.codigo ?? 'pdf_failed', r.error.mensaje ?? '', r.error.params);
  return r;
}

function edicion(r: Respuesta): EdicionLocal {
  comprobar(r);
  if (!(r.body instanceof Uint8Array)) throw fallo('pdf_failed');
  const numero = (v: unknown) => (typeof v === 'number' ? v : undefined);
  return {
    datos: new Uint8Array(r.body),
    tipo: typeof r.content_type === 'string' ? r.content_type : 'application/pdf',
    pdfa: r.pdfa === 'perdido' || r.pdfa === 'rebajado' ? r.pdfa : undefined,
    antes: numero(r.antes),
    despues: numero(r.despues),
    ahorro: numero(r.ahorro),
    importados: numero(r.importados),
    comentarios: comentariosTraidos(r.comentarios),
    informe: typeof r.informe === 'string' ? informeDeDatos(r.informe) : undefined,
    xmp: r.xmp === true ? true : undefined,
    reemplazos: numero(r.reemplazos),
    letrasSustituidas: numero(r.letras_sustituidas),
    letrasPerdidas: r.letras_perdidas === true ? true : undefined,
    letrasComoTexto: numero(r.letras_como_texto),
    imagenesQuitadas: numero(r.imagenes_quitadas),
    conColor: typeof r.con_color === 'string' ? r.con_color : undefined,
    escaneos: r.escaneos ? (r.escaneos as EscaneosMejorados) : undefined,
    siguiente: typeof r.siguiente === 'string' ? r.siguiente : undefined,
  };
}

/** El cuerpo JSON de una lectura (`comparar`, `texto`, `verificar`). */
function json(r: Respuesta): unknown {
  comprobar(r);
  if (!(r.body instanceof Uint8Array)) throw fallo('pdf_failed');
  return JSON.parse(new TextDecoder().decode(r.body)) as unknown;
}

/** El motor sobre un ejecutor del módulo `pdf` (el worker de `PqcRuntime`). */
export function motorSobre(ejecutor: EjecutorModulo): MotorPdf {
  const llamar = (operation: string, peticion: Record<string, unknown>) =>
    ejecutor.invoke<Respuesta>({ operation, ...peticion });
  const fichero = async (cual: Record<string, unknown>) => {
    const r = comprobar(await llamar('pdf.adjunto', cual));
    if (!(r.body instanceof Uint8Array)) throw fallo('pdf_failed');
    return new Uint8Array(r.body);
  };
  return {
    async abrir(pdf, clave) {
      // Una copia propia: el worker borra lo que recibe al terminar, y quien llama
      // decide cuándo borra la suya.
      const r = comprobar(
        await llamar('pdf.abrir', { pdf: pdf.slice(), ...(clave ? { clave } : {}) }),
      );
      if (typeof r.doc !== 'string' || !(r.contenido instanceof Uint8Array))
        throw fallo('pdf_failed');
      return {
        doc: r.doc,
        contenido: JSON.parse(new TextDecoder().decode(r.contenido)) as Contenido,
      };
    },
    async certificado(pdf, pkcs12, clavePkcs12) {
      const r = comprobar(
        await llamar('pdf.certificado', {
          pdf: pdf.slice(),
          pkcs12: pkcs12.slice(),
          clave_p12: clavePkcs12,
        }),
      );
      if (typeof r.clave !== 'string' || r.clave === '') throw fallo('pdf_failed');
      return r.clave;
    },
    async render(doc, paginas, escala, { firma = 0, ...como } = {}) {
      const r = comprobar(
        await llamar('pdf.render', {
          doc,
          campos: codificar({
            paginas,
            escala: String(escala),
            ...como,
            ...(firma > 0 && { firma: String(firma) }),
          }),
        }),
      );
      if (!(r.body instanceof Uint8Array)) throw fallo('pdf_failed');
      const lote = JSON.parse(new TextDecoder().decode(r.body)) as {
        paginas: Record<string, string>;
      };
      const out: Record<number, string> = {};
      for (const [n, svg] of Object.entries(lote.paginas)) out[Number(n)] = svg;
      return out;
    },
    anotar: async (doc, campos, autor) =>
      edicion(await llamar('pdf.anotar', { doc, autor, campos: codificar(campos) })),
    formulario: async (doc, campos, nombre, datos) =>
      edicion(
        await llamar('pdf.formulario', {
          doc,
          nombre,
          campos: codificar(campos),
          ...(datos ? { datos: datos.slice() } : {}),
        }),
      ),
    hoja: async (doc, campos, nombre, lleva) =>
      edicion(await llamar('pdf.hoja', { doc, nombre, campos: codificar(campos), ...lleva })),
    crear: async (op, ficheros, campos) =>
      edicion(
        await llamar('pdf.crear', {
          op,
          ...(ficheros.length > 0 || !campos
            ? { ficheros: ficheros.map((datos) => ({ datos })) }
            : {}),
          ...(campos ? { campos: codificar(campos) } : {}),
        }),
      ),
    paginas: async (docs, campos, fichero) =>
      edicion(
        await llamar('pdf.paginas', {
          docs,
          campos: codificar(campos),
          ...(fichero ? { fichero: fichero.slice() } : {}),
        }),
      ),
    herramienta: async (doc, campos) =>
      edicion(await llamar('pdf.herramienta', { doc, campos: codificar(campos) })),
    proteger: async (doc, campos) =>
      edicion(await llamar('pdf.proteger', { doc, campos: codificar(campos) })),
    // El motor lee el fichero del campo que corresponde a la operación
    // (`pdf.EditOperationFile`): `adjunto` al adjuntar o poner un vídeo, `imagen` en lo demás.
    editar: async (doc, campos, fichero) =>
      edicion(
        await llamar('pdf.editar', {
          doc,
          campos: codificar(campos),
          ...(fichero
            ? {
                [campos.op === 'adjuntar' || campos.op === 'poner-multimedia'
                  ? 'adjunto'
                  : 'imagen']: fichero.slice(),
              }
            : {}),
        }),
      ),
    comparar: async (a, b, campos) =>
      json(await llamar('pdf.comparar', { docs: [a, b], campos: codificar(campos) })),
    texto: async (doc) => json(await llamar('pdf.texto', { doc })),
    verificar: async (doc) => json(await llamar('pdf.verificar', { doc })),
    async firma(recuadro) {
      const campos = new TextEncoder().encode(JSON.stringify(recuadro));
      const { objetos } = comprobar(await llamar('pdf.firma', { campos }));
      if (!Array.isArray(objetos) || !objetos.every((o) => o instanceof Uint8Array))
        throw fallo('pdf_failed');
      return objetos;
    },
    adjunto: (doc, nombre, cual) => fichero({ doc, nombre, ...(cual ? { cual } : {}) }),
    multimedia: (doc, multimedia) => fichero({ doc, multimedia }),
    async cerrar(doc) {
      await llamar('pdf.cerrar', { doc }).catch(() => undefined);
    },
    apagar: () => ejecutor.close(),
  };
}

/**
 * El motor del navegador: carga `PqcRuntime` (y con él el worker y el wasm) SOLO al
 * llamarse. Vive mientras viva `signal`.
 */
export async function motorDelNavegador(signal: AbortSignal): Promise<MotorPdf> {
  const { PqcRuntime } = await import('@sytue/offline/pqc/runtime');
  const ejecutor = new PqcRuntime({ signal, assertOpen: () => signal.throwIfAborted() }, 'pdf');
  return motorSobre(ejecutor);
}
