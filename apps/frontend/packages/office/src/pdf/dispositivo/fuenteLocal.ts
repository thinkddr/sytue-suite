/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * LA FUENTE DEL DISPOSITIVO: el estudio entero sobre un PDF de la bóveda (ADR 0086,
 * cuarta entrega).
 *
 * Es la `FuentePdf` del estudio (`../fuente.ts`) hecha con el motor de PDF en
 * WebAssembly (`motorPdf.ts`) y el repositorio cifrado de la bóveda: el estudio de
 * siempre (`PdfApp`, sus paneles y diálogos) pide el contenido, las páginas, el texto,
 * aplicar un cambio, verificar, comparar o las versiones, y aquí se contesta SIN el
 * servidor. El PDF solo existe en claro en la memoria de esta pestaña y del worker del
 * motor; lo que se guarda vuelve cifrado (`editarEnBoveda.ts`).
 *
 * - El contenido abre los bytes en el motor UNA vez por contraseña: un PDF protegido
 *   pide la suya con la pantalla de siempre (`pdf_password_required`), y el motor la
 *   guarda con el documento para lo que venga después.
 * - Aplicar es `aplicarEnDispositivo` + `guardarPdfEnBoveda`: versión nueva del mismo
 *   fichero (y se vuelve a abrir) o fichero nuevo a su lado, con su ruta para abrirlo.
 * - Comparar abre el otro PDF por su ruta de la bóveda, descifrado aquí; se queda
 *   abierto mientras se recorre la comparación página a página.
 * - Las versiones son las del repositorio cifrado: se listan, se abre una (descifrada
 *   en un `blob:` local) y se restaura.
 * - Lo que solo hace el servidor (reconocer texto, pedir firma, el asistente) no está:
 *   `local: true`, y el estudio no lo ofrece.
 */
import type { LoOptimizable } from '../optimizar';
import { toFileVersion, type RawVersion } from '@sytue/api-clients';
import type { PrivateDriveRepository } from '@sytue/offline/matrix';
import { collectPrivateDriveFile } from '@sytue/offline/vault/drive';
import {
  ErrorPDF,
  type AnalisisEdicion,
  type Coincidencia,
  type Contenido,
  type EspacioDelDocumento,
  type FuenteDelDocumento,
  type FormularioCalculado,
  type Fragmento,
  type InformeArchivo,
  type Articulo,
  type DestinosDelDocumento,
  type AccionesDelDocumento,
  type MarcaDeCensura,
  type DivisionPropuesta,
  type MarcadoresPropuestos,
  type Recuento,
  type TextoMarcado,
  type PropuestaCampo,
} from '../api';
import type { ZonasEncontradas } from '../censurarBusqueda';
import type { CapaPuesta } from '../visor';
import {
  conSusHojas,
  type Comparador,
  type FuentePdf,
  type OtroPdf,
  type ResultadoAplicar,
} from '../fuente';
import type { ComparacionLado } from '../comparado';
import type { InformeDeAccesibilidad } from '../accesibilidad';
import type { InformeDeImprenta } from '../imprenta';
import type { TintasDeLaPagina } from '../tintas';
import type { PaginaRefluida } from '../columna';
import type { ObjetoDePagina } from '../objetosDePagina';
import type { TextoDePagina } from '../textosDePagina';
import type { InformeVerificacion } from '../verificacion';
import { camposDePlantilla } from '../crear';
import { nadaCopiado } from '../portapapeles';
import { esCarpeta, informeDeDatos, porNombre, type DocumentoOmitido } from '../hojas';
import { convertidoDe, encadenar } from '../encadenar';
import { aplicarEnDispositivo, camposDe, limpiarSufijo } from './aplicarLocal';
import { guardarPdfEnBoveda, descifrarPdfDeBoveda } from './editarEnBoveda';
import {
  MAX_PDF_LOCAL,
  abrirFicheroDeBoveda,
  abrirPdfDeBoveda,
  bajarPdf,
  pdfsDeCarpeta,
  type PdfDeBoveda,
} from './firmarEnBoveda';
import type { MotorPdf } from './motorPdf';
import { base64ABytes } from '../../lib/base64';

/** Lo que la fuente usa del repositorio de Drive de la bóveda. */
export type RepositorioEstudio = Pick<
  PrivateDriveRepository,
  | 'recent'
  | 'file'
  | 'download'
  | 'children'
  | 'upload'
  | 'root'
  | 'versions'
  | 'downloadVersion'
  | 'restoreVersion'
>;

/** Una fuente del dispositivo: la del estudio, y cómo soltarla al salir. */
export interface FuenteLocal extends FuentePdf {
  /** Los bytes en claro del documento tal como está ahora (para firmarlo). */
  datos: () => Uint8Array<ArrayBuffer>;
  /** La contraseña con la que se abrió, si la pidió. */
  clave: () => string;
  /**
   * El documento reescrito SIN su contraseña (`desproteger`), para firmarlo: anexar a
   * un PDF cifrado exigiría cifrar la firma con su clave, y el servidor también firma
   * reescribiendo. Los bytes son de quien llama.
   */
  sinProteccion: () => Promise<Uint8Array<ArrayBuffer>>;
  /** Cierra los documentos del motor y borra los bytes en claro. */
  cerrar: () => Promise<void>;
}

const decodificar = <T>(datos: Uint8Array): T => JSON.parse(new TextDecoder().decode(datos)) as T;

export function fuenteLocal(options: {
  motor: MotorPdf;
  repositorio: RepositorioEstudio;
  signal: AbortSignal;
  pdf: PdfDeBoveda;
  /** Los bytes en claro: la fuente se queda con ellos y los borra al cerrar. */
  datos: Uint8Array<ArrayBuffer>;
  /** Quien anota, para firmar los comentarios. */
  autor: string;
  /** Abre una URL en otra pestaña (una versión descifrada); sustituible en pruebas. */
  abrirUrl?: ((url: string) => void) | undefined;
}): FuenteLocal {
  const { motor, repositorio, signal, pdf } = options;
  const carpeta = pdf.ruta.replace(/\/[^/]*$/, '');
  let datos = options.datos;
  let url = URL.createObjectURL(new Blob([datos], { type: 'application/pdf' }));
  let doc: string | null = null;
  let clave = '';
  let contenido: Contenido | null = null;
  /** El otro documento de una comparación, abierto mientras se recorre. */
  let otro: { cual: OtroPdf; abierto: ReturnType<MotorPdf['abrir']> } | null = null;

  const abierto = (): string => {
    if (!doc) throw new ErrorPDF('pdf_not_open', 'pdf_not_open');
    return doc;
  };

  /** Abre `bytes` en el motor con `conClave` y suelta el documento anterior. */
  const abrir = async (bytes: Uint8Array<ArrayBuffer>, conClave: string) => {
    const r = await motor.abrir(bytes, conClave || undefined);
    const anterior = doc;
    doc = r.doc;
    contenido = r.contenido;
    clave = conClave;
    if (anterior) await motor.cerrar(anterior);
    return r.contenido;
  };

  /** El documento cambió (versión nueva o restaurada): se abre lo nuevo. */
  const sustituir = async (bytes: Uint8Array<ArrayBuffer>) => {
    await abrir(bytes, clave);
    const viejo = datos;
    datos = bytes;
    URL.revokeObjectURL(url);
    url = URL.createObjectURL(new Blob([datos], { type: 'application/pdf' }));
    if (viejo !== bytes) viejo.fill(0);
  };

  const datosDe = async (de: string | File): Promise<Uint8Array<ArrayBuffer>> => {
    if (typeof de !== 'string') {
      if (de.size > MAX_PDF_LOCAL) throw new ErrorPDF('too_large', 'too_large', 413);
      return new Uint8Array(await de.arrayBuffer());
    }
    const encontrado = await abrirPdfDeBoveda(repositorio, de.trim(), signal);
    if (!encontrado) throw new ErrorPDF('download_failed', 'download_failed', 404);
    return encontrado.datos;
  };

  /** Otro PDF, de la bóveda por su ruta o del equipo, abierto en el motor. */
  const abrirOtroPdf = async ({ de, clave: suya }: OtroPdf) => {
    const bytes = await datosDe(de);
    try {
      return await motor.abrir(bytes, suya || undefined);
    } finally {
      bytes.fill(0);
    }
  };
  const abrirOtro = async (ruta: string, fichero?: File): Promise<string> => {
    const abrirImagen = async (bytes: Uint8Array<ArrayBuffer>): Promise<string> => {
      let hecho: Awaited<ReturnType<MotorPdf['crear']>> | undefined;
      try {
        hecho = await motor.crear('imagenes-a-pdf', [bytes]);
        return (await motor.abrir(hecho.datos)).doc;
      } finally {
        bytes.fill(0);
        hecho?.datos.fill(0);
      }
    };
    if (fichero) {
      if (fichero.size > MAX_PDF_LOCAL) throw new ErrorPDF('too_large', 'too_large', 413);
      const bytes = new Uint8Array(await fichero.arrayBuffer());
      const esImagen =
        fichero.type.startsWith('image/') ||
        /\.(jpe?g|png|gif|webp|bmp|tiff?)$/i.test(fichero.name);
      if (esImagen) return abrirImagen(bytes);
      try {
        return (await motor.abrir(bytes)).doc;
      } finally {
        bytes.fill(0);
      }
    }
    const encontrado = await abrirFicheroDeBoveda(repositorio, ruta.trim(), signal);
    if (!encontrado) throw new ErrorPDF('download_failed', 'download_failed', 404);
    if (encontrado.tipo === 'imagen') return abrirImagen(encontrado.datos);
    try {
      return (await motor.abrir(encontrado.datos)).doc;
    } finally {
      encontrado.datos.fill(0);
    }
  };

  const zonasDe = (doc: string, busqueda: Record<string, unknown>) =>
    leerJSON<ZonasEncontradas>(
      motor.editar(doc, { op: 'buscar-zonas', busqueda: JSON.stringify(busqueda) }),
    );

  const soltarOtro = async () => {
    const anterior = otro?.abierto;
    otro = null;
    // Si no se llegó a abrir, no hay nada que cerrar.
    const quedo = await anterior?.catch(() => null);
    if (quedo) await motor.cerrar(quedo.doc);
  };

  const otroAbierto = (cual: OtroPdf): ReturnType<MotorPdf['abrir']> => {
    if (otro?.cual === cual) return otro.abierto;
    const abierto = soltarOtro().then(() => abrirOtroPdf(cual));
    otro = { cual, abierto };
    return abierto;
  };

  /** Los PDF de esas rutas de la bóveda, sin repetir ninguno; una carpeta son los suyos. */
  const filasDeRutas = async (rutas: readonly string[]) => {
    const carpetas = new Map<string, ReturnType<typeof pdfsDeCarpeta>>();
    const out = new Map<unknown, [nombre: string, fila?: Record<string, unknown>]>();
    for (const ruta of rutas) {
      const corte = ruta.lastIndexOf('/') + 1;
      const carpeta = ruta.slice(0, corte);
      const suyos = carpetas.get(carpeta) ?? pdfsDeCarpeta(repositorio, carpeta, signal);
      carpetas.set(carpeta, suyos);
      const filas = (await suyos)?.filter((f) => esCarpeta(ruta) || f.name === ruta.slice(corte));
      if (filas?.length || (filas && esCarpeta(ruta))) {
        for (const fila of filas) out.set(fila.id, [String(fila.name), fila]);
      } else out.set(ruta, [ruta]);
    }
    return out.values();
  };

  const leerJSON = async <T>(r: Promise<{ datos: Uint8Array<ArrayBuffer> }>): Promise<T> => {
    const { datos: bytes } = await r;
    try {
      return decodificar<T>(bytes);
    } finally {
      bytes.fill(0);
    }
  };

  const fuente: FuenteLocal = {
    local: true,
    async contenido(conClave = '') {
      if (doc && contenido && conClave === clave) return contenido;
      return abrir(datos, conClave);
    },
    async certificado(pkcs12, clavePkcs12) {
      let p12: Uint8Array<ArrayBuffer>;
      try {
        p12 = base64ABytes(pkcs12);
      } catch {
        throw new ErrorPDF('missing_certificate', 'missing_certificate', 400);
      }
      try {
        return await motor.certificado(datos, p12, clavePkcs12);
      } finally {
        p12.fill(0);
      }
    },
    async render(paginas, escala, _clave, como) {
      const lote = await motor.render(abierto(), paginas, escala, como);
      const out: Record<string, string> = {};
      for (const [n, svg] of Object.entries(lote)) out[n] = svg;
      return { paginas: out };
    },
    async texto() {
      return (await motor.texto(abierto())) as { paginas: (Fragmento[] | null)[] };
    },
    async hacerPdf({ pdf, texto, imagenes = [] }) {
      if (pdf) return { pdf, incompleto: false };
      const de = texto ? [new Blob([texto])] : imagenes;
      if (de.length === 0) throw nadaCopiado();
      const bytes = await Promise.all(de.map(async (f) => new Uint8Array(await f.arrayBuffer())));
      const hecho = await motor.crear(texto ? 'texto-a-pdf' : 'imagenes-a-pdf', bytes);
      const blob = new Blob([hecho.datos], { type: 'application/pdf' });
      hecho.datos.fill(0);
      return { pdf: blob, incompleto: hecho.letrasPerdidas === true };
    },
    async crearDesdePlantilla(opciones) {
      const hecho = await motor.crear('plantilla', [], camposDePlantilla(opciones));
      const blob = new Blob([hecho.datos], { type: hecho.tipo || 'application/pdf' });
      hecho.datos.fill(0);
      return blob;
    },
    async aplicar(cuerpo): Promise<ResultadoAplicar> {
      const cambio = await aplicarEnDispositivo({
        motor,
        doc: abierto(),
        nombre: pdf.nombre,
        cuerpo,
        autor: options.autor,
        abrirOtro,
      });
      let guardado;
      try {
        guardado = await guardarPdfEnBoveda({
          repositorio,
          id: pdf.id,
          datos: cambio.datos,
          convertido: convertidoDe(
            String(cuerpo.op),
            cuerpo.datos,
            cambio.tipo,
            cuerpo.campos as Record<string, unknown> | undefined,
          ),
          sufijo: cambio.copia ? cambio.sufijo : undefined,
          signal,
        });
      } catch (e) {
        cambio.datos.fill(0);
        throw e;
      }
      if (guardado.nuevo) cambio.datos.fill(0);
      else await sustituir(cambio.datos);
      return {
        path: guardado.nuevo ? `${carpeta}/${guardado.nombre}` : pdf.ruta,
        copia: guardado.nuevo,
        ...(cambio.pdfa ? { pdfa: cambio.pdfa } : {}),
        ...(cambio.importados !== undefined ? { camposImportados: cambio.importados } : {}),
        ...(cambio.comentarios ? { comentarios: cambio.comentarios } : {}),
        ...(cambio.reemplazos !== undefined ? { reemplazos: cambio.reemplazos } : {}),
        ...(cambio.letrasSustituidas ? { letrasSustituidas: cambio.letrasSustituidas } : {}),
        ...(cambio.letrasComoTexto ? { letrasComoTexto: cambio.letrasComoTexto } : {}),
        ...(cambio.imagenesQuitadas ? { imagenesQuitadas: cambio.imagenesQuitadas } : {}),
        ...(cambio.conColor ? { conColor: cambio.conColor } : {}),
        ...(cambio.escaneos ? { escaneos: cambio.escaneos } : {}),
        ...(cambio.xmp ? { metadatosXmp: true } : {}),
        ...(cambio.ahorro !== undefined
          ? { ahorro: cambio.ahorro, bytes: cambio.despues ?? 0 }
          : {}),
      };
    },
    async encadenar({ ruta, fichero, clave: suya = '', sufijo, ...encargo }) {
      const corte = ruta.lastIndexOf('/') + 1;
      let id = pdf.id;
      let original: Uint8Array<ArrayBuffer>;
      if (fichero) original = new Uint8Array(await fichero.arrayBuffer());
      else if (ruta === pdf.ruta) original = datos.slice();
      else {
        const otro = await abrirPdfDeBoveda(repositorio, ruta, signal);
        if (!otro) throw new ErrorPDF('download_failed', 'download_failed', 404);
        ({ id, datos: original } = otro);
      }
      const { numeros, avisos, ...hecho } = await encadenar({
        datos: original,
        ruta,
        clave: suya,
        ...encargo,
        async aplicar(bytes, paso, conClave) {
          const { doc } = await motor.abrir(bytes, conClave || undefined);
          try {
            const { siguiente, pdfa, conColor, xmp, ...sale } = await aplicarEnDispositivo({
              motor,
              doc,
              nombre: ruta.slice(corte),
              cuerpo: { ...paso },
              autor: options.autor,
              abrirOtro,
            });
            bytes.fill(0);
            return {
              datos: sale.datos,
              tipo: sale.tipo,
              siguiente,
              avisos: {
                ...(pdfa ? { pdfa } : {}),
                ...(conColor ? { conColor } : {}),
                ...(xmp ? { metadatosXmp: true } : {}),
              },
            };
          } finally {
            await motor.cerrar(doc);
          }
        },
      });
      try {
        if (hecho.hechos === 0) return { path: ruta, copia: false, numeros, ...avisos };
        const guardado = await guardarPdfEnBoveda({
          repositorio,
          id,
          nombre: fichero && ruta.slice(corte),
          datos: hecho.datos,
          convertido: hecho.convertido,
          sufijo: limpiarSufijo(sufijo) || 'copia',
          signal,
        });
        return { path: ruta.slice(0, corte) + guardado.nombre, copia: true, numeros, ...avisos };
      } finally {
        hecho.datos.fill(0);
      }
    },
    async pdfsDe(rutas) {
      const todas = new Set<string>();
      const omitidos: DocumentoOmitido[] = [];
      for (const ruta of rutas) {
        const suyos = esCarpeta(ruta) ? await pdfsDeCarpeta(repositorio, ruta, signal) : [];
        if (!suyos) omitidos.push({ nombre: ruta, motivo: 'download_failed' });
        else if (!esCarpeta(ruta)) todas.add(ruta);
        else for (const f of suyos.map((x) => String(x.name)).sort(porNombre)) todas.add(ruta + f);
      }
      return { rutas: [...todas], omitidos };
    },
    verificar: async () => (await motor.verificar(abierto())) as InformeVerificacion,
    analizarEdicion: (pagina) =>
      leerJSON<AnalisisEdicion>(
        motor.editar(abierto(), { op: 'analizar', pagina: String(pagina) }),
      ),
    imagenes: (paginas) =>
      leerJSON<{ imagenes: ObjetoDePagina[] | null }>(
        motor.editar(abierto(), { op: 'imagenes', paginas }),
      ),
    objetos: (paginas) =>
      leerJSON<{ objetos: ObjetoDePagina[] | null }>(
        motor.editar(abierto(), { op: 'objetos', paginas }),
      ),
    textos: (paginas) =>
      leerJSON<{ textos: TextoDePagina[] | null }>(
        motor.editar(abierto(), { op: 'textos', paginas }),
      ),
    refluido: (paginas) =>
      leerJSON<{ paginas: PaginaRefluida[] | null }>(
        motor.editar(abierto(), { op: 'refluido', paginas }),
      ),
    contar: (paginas, texto) =>
      leerJSON<{ paginas: Recuento; seleccion?: Recuento }>(
        motor.editar(abierto(), { op: 'contar', paginas, texto }),
      ),
    textoMarcado: (campos) =>
      leerJSON<TextoMarcado>(motor.herramienta(abierto(), { op: 'texto-marcado', ...campos })),
    accesibilidad: () =>
      leerJSON<InformeDeAccesibilidad>(motor.editar(abierto(), { op: 'accesibilidad' })),
    comprobarImprenta: (campos) =>
      leerJSON<InformeDeImprenta>(
        motor.herramienta(abierto(), { ...camposDe({ campos }), op: 'comprobar-imprenta' }),
      ),
    tintas: (campos) =>
      leerJSON<TintasDeLaPagina>(
        motor.herramienta(abierto(), { ...camposDe({ campos }), op: 'tintas' }),
      ),
    comprobarArchivo: () =>
      leerJSON<InformeArchivo>(motor.herramienta(abierto(), { op: 'comprobar-archivo' })),
    optimizable: () => leerJSON<LoOptimizable>(motor.herramienta(abierto(), { op: 'optimizable' })),
    buscarTexto: (busqueda) =>
      leerJSON<{ coincidencias: Coincidencia[] | null }>(
        motor.editar(abierto(), { op: 'buscar-reemplazar', busqueda: JSON.stringify(busqueda) }),
      ),
    buscarZonas: (busqueda) => zonasDe(abierto(), busqueda),
    async buscarEnOtro({ ruta, fichero }, busqueda) {
      const otro = await abrirOtro(ruta, fichero);
      try {
        return await zonasDe(otro, busqueda);
      } finally {
        await motor.cerrar(otro);
      }
    },
    async textoPorPagina({ ruta, fichero }) {
      if (ruta === pdf.ruta && !fichero) {
        return leerJSON<{ paginas: string[] }>(
          motor.herramienta(abierto(), { op: 'texto-paginas' }),
        );
      }
      const otro = await abrirOtro(ruta, fichero);
      try {
        return await leerJSON<{ paginas: string[] }>(
          motor.herramienta(otro, { op: 'texto-paginas' }),
        );
      } finally {
        await motor.cerrar(otro);
      }
    },
    capasPuestas: () =>
      leerJSON<{ capas: CapaPuesta[] | null }>(motor.editar(abierto(), { op: 'capas-puestas' })),
    proponerIndice: () =>
      leerJSON<MarcadoresPropuestos>(motor.editar(abierto(), { op: 'proponer-indice' })),
    proponerDivision: (division) =>
      leerJSON<DivisionPropuesta>(
        motor.editar(abierto(), { op: 'proponer-division', division: JSON.stringify(division) }),
      ),
    acciones: () => leerJSON<AccionesDelDocumento>(motor.editar(abierto(), { op: 'acciones' })),
    censuraPendiente: () =>
      leerJSON<{ marcas: MarcaDeCensura[] }>(motor.editar(abierto(), { op: 'censura-pendiente' })),
    destinos: () => leerJSON<DestinosDelDocumento>(motor.editar(abierto(), { op: 'destinos' })),
    articulos: () =>
      leerJSON<{ articulos: Articulo[] }>(motor.editar(abierto(), { op: 'articulos' })),
    espacio: () => leerJSON<EspacioDelDocumento>(motor.editar(abierto(), { op: 'espacio' })),
    fuentes: () =>
      leerJSON<{ fuentes: FuenteDelDocumento[] }>(motor.editar(abierto(), { op: 'fuentes' })),
    async exportar(paginas, opciones) {
      const campos = { op: 'exportar', paginas, exportar: JSON.stringify(opciones) };
      const r = await motor.editar(abierto(), campos);
      return new Blob([r.datos], { type: r.tipo });
    },
    async prepararImpresion(campos) {
      const r = await motor.paginas([abierto()], { ...campos, op: 'imprimir' });
      const blob = new Blob([r.datos], { type: r.tipo || 'application/pdf' });
      r.datos.fill(0);
      return blob;
    },
    async exportarDatos() {
      const r = await motor.formulario(abierto(), { op: 'exportar-datos' }, pdf.nombre);
      return new Blob([r.datos], { type: r.tipo || 'application/vnd.adobe.xfdf' });
    },
    async exportarComentarios() {
      const campos = { op: 'exportar-comentarios', formato: 'fdf' };
      const r = await motor.formulario(abierto(), campos, pdf.nombre);
      return new Blob([r.datos], { type: r.tipo || 'application/vnd.fdf' });
    },
    async hojaDeDatos({ campos, rutas = [], ficheros = [], hoja }) {
      const omitidos: DocumentoOmitido[] = [];
      const sueltos: { nombre: string; datos: Uint8Array<ArrayBuffer> }[] = [];
      for (const [nombre, fila] of await filasDeRutas(rutas)) {
        try {
          if (!fila) throw new Error('no está');
          sueltos.push({ nombre, datos: await bajarPdf(repositorio, fila, signal) });
        } catch {
          omitidos.push({ nombre, motivo: 'download_failed' });
        }
      }
      for (const f of ficheros) {
        sueltos.push({ nombre: f.name, datos: new Uint8Array(await f.arrayBuffer()) });
      }
      if (campos.op === 'reunir' && sueltos.length === 0) {
        throw new ErrorPDF('download_failed', 'download_failed', 404);
      }
      try {
        const lleva = hoja === undefined ? { ficheros: sueltos } : { datos: base64ABytes(hoja) };
        const r = await motor.hoja(abierto(), { ...campos, clave }, pdf.nombre, lleva);
        const { informe = informeDeDatos(null) } = r;
        informe.omitidos.push(...omitidos);
        return { datos: new Blob([r.datos], { type: r.tipo }), informe };
      } finally {
        for (const s of sueltos) s.datos.fill(0);
      }
    },
    detectarCampos: (pagina) =>
      leerJSON<{ propuestas: PropuestaCampo[] | null }>(
        motor.formulario(abierto(), { op: 'detectar', pagina: String(pagina) }, pdf.nombre),
      ),
    calcular: (valores) =>
      leerJSON<FormularioCalculado>(
        motor.formulario(
          abierto(),
          { op: 'calcular', valores: JSON.stringify(valores) },
          pdf.nombre,
        ),
      ),
    // Bytes opacos: el tipo que declara el documento no decide cómo se sirve.
    adjunto: async (nombre, _clave, cual) =>
      new Blob([await motor.adjunto(abierto(), nombre, cual)], {
        type: 'application/octet-stream',
      }),
    multimedia: async (id) =>
      new Blob([await motor.multimedia(abierto(), id)], { type: 'application/octet-stream' }),
    compararCon(que, clave) {
      // Lo que se firmó está dentro de este: el motor lo saca de él.
      const firma = 'firma' in que ? que.firma : 0;
      const elOtro = async () => ('firma' in que ? abierto() : (await otroAbierto(que)).doc);
      const comparar = async (campos: Record<string, string>, alReves = false) => {
        const [a, b] = [abierto(), await elOtro()];
        return motor.comparar(alReves ? b : a, alReves ? a : b, {
          ...campos,
          ...(firma && { firma: String(firma) }),
        });
      };
      const visual = (parejas: string, tolerancia: number, alReves: boolean) =>
        comparar({ modo: 'visual', parejas, tolerancia: String(tolerancia) }, alReves);
      return {
        comparar: async () => {
          const resultado = (await comparar({ modo: 'lado' })) as ComparacionLado;
          if ('firma' in que) return conSusHojas(resultado);
          return { otro: (await otroAbierto(que)).contenido, resultado };
        },
        render: async (paginas, escala) => ({
          paginas: { ...(await motor.render(await elOtro(), paginas, escala, { firma })) },
        }),
        visual: visual as Comparador['visual'],
        visualDePagina: visual as Comparador['visualDePagina'],
        comentado: async ({ alReves, rotulos, ...copia }) => {
          const campos = { modo: 'lado', salida: 'comentarios', rotulos };
          const { anotaciones } = (await comparar(campos, alReves)) as { anotaciones: unknown[] };
          const pasos = [{ op: 'anotar', datos: anotaciones }];
          if ('firma' in que || alReves) {
            return fuente.encadenar({ ...copia, ruta: pdf.ruta, clave, pasos });
          }
          const { de, clave: suya } = que;
          // Uno del equipo queda junto al abierto.
          const donde =
            typeof de === 'string'
              ? { ruta: de.trim() }
              : { ruta: `${carpeta}/${de.name}`, fichero: de };
          return fuente.encadenar({ ...copia, ...donde, clave: suya, pasos });
        },
        soltar: () => {
          if (otro && otro.cual === que) void soltarOtro();
        },
      };
    },
    versiones: {
      async listar(cursor) {
        const p = await repositorio.versions(pdf.id, cursor ?? '', signal);
        return {
          versions: p.versions.map((v) => toFileVersion(v as RawVersion)),
          ...(p.next_cursor ? { nextCursor: p.next_cursor } : {}),
        };
      },
      async restaurar(version) {
        await repositorio.restoreVersion(pdf.id, version, signal);
        // Lo restaurado es ya el documento: se descifra y se abre lo nuevo.
        await sustituir(await descifrarPdfDeBoveda(repositorio, pdf.id, signal));
        return { ok: true };
      },
      async abrir(version) {
        const fila = (
          await repositorio.versions(pdf.id, String(version + 1), signal)
        ).versions.find((v) => v.version === version);
        if (!fila) throw new ErrorPDF('not_found', 'not_found', 404);
        const blob = await collectPrivateDriveFile({
          size: fila.size_bytes,
          maximum: MAX_PDF_LOCAL,
          type: 'application/pdf',
          run: (sink) => repositorio.downloadVersion(pdf.id, version, sink, signal),
        });
        const enlace = URL.createObjectURL(blob);
        (options.abrirUrl ?? ((u: string) => window.open(u, '_blank', 'noopener')))(enlace);
        // La pestaña nueva ya tiene el `blob:`; aquí no hace falta más que un rato.
        setTimeout(() => URL.revokeObjectURL(enlace), 60_000);
      },
    },
    descarga: () => ({ url, nombre: pdf.nombre }),
    datos: () => datos,
    clave: () => clave,
    sinProteccion: async () => (await motor.proteger(abierto(), { op: 'desproteger' })).datos,
    async cerrar() {
      await soltarOtro();
      if (doc) await motor.cerrar(doc);
      doc = null;
      contenido = null;
      URL.revokeObjectURL(url);
      datos.fill(0);
    },
  };
  return fuente;
}
