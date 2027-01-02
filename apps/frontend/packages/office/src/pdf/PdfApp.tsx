/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Sytue PDF — visor y editor. Cuarto tipo de Sytue Docs.
 *
 * EL LIENZO ES SVG, NO UNA IMAGEN, y de ahí salen tres cosas que un visor de
 * mapa de bits no puede dar:
 *
 *   - el texto del documento es TEXTO del DOM: se selecciona con el ratón, se
 *     copia, lo lee un lector de pantalla y se puede buscar. Resaltar es tomar
 *     los rectángulos de la selección del navegador, que es exactamente lo que
 *     hace un visor de escritorio;
 *   - el zoom no pierde calidad ni obliga a volver a pedir la página;
 *   - la capa de anotaciones comparte sistema de coordenadas con el documento,
 *     así que una marca cae donde el usuario la puso a cualquier aumento.
 *
 * Las páginas se piden por LOTES según se va llegando a ellas: un expediente de
 * trescientas páginas no cabe en una respuesta, y pedir de una en una vuelve a
 * subir el fichero por cada una.
 *
 * TODO lo pide a una FUENTE (`fuente.ts`): la del servidor por la ruta de Drive, que
 * es la de siempre, o la del dispositivo con el PDF de la bóveda (ADR 0086), que
 * dibuja, edita y guarda con el motor en WebAssembly sin que el servidor vea nada. Con
 * la del dispositivo, lo que solo hace el servidor (pedir firma, reconocer texto) sale
 * apagado con su motivo, y firmar es el diálogo del dispositivo.
 */
import { createPortal } from 'preact';
import {
  useCallback,
  useContext,
  useEffect,
  useLayoutEffect,
  useMemo,
  useRef,
  useState,
} from 'preact/hooks';
import { appUrl, driveFolderUrl } from '@sytue/config';
import { abrirPaleta } from '@sytue/shell';
import { docsT, type DocsKey } from '../i18n';
// Alias: en este fichero `r` ya nombra la respuesta de varias llamadas al API.
import { r as ruta } from '../lib/rutas';
import { descargarBlob, imprimirPdfBlob } from '../lib/blob';
import { nombreDePagina, paginaComoImagen } from './imagenes';
import { documentLocale, type Locale } from '@sytue/i18n';
import { SE_ENSENAN, destinosEnOrden } from './destinos';
import { comoSeEscribe, destinoEscrito } from './enlaces';
import { cuadrosDeSeleccion, huecoDeTexto, type Cuadro } from './seleccionTexto';
import { alturaDe, bastan, mide, pulsar, vaPorLinea, vaPorPuntos, type Punto } from './porPuntos';
import { DibujoPorPuntos, EtiquetaDeMedida } from './DibujoPorPuntos';
import {
  densidadDe,
  ESCALA_EN_PAPEL,
  escalaDeImagen,
  escalaDeLoDibujado,
  escalaQueFalta,
  letrasDe,
  PIXEL_EN_PAPEL,
  pixelEnPuntos,
  TOPE_PINTADAS_EN_PAPEL,
} from './mapa';
import { guardarCasilla } from './cajaMovil';
import { ComentariosEnPagina, type ComentarioDePagina } from './ComentariosEnPagina';
import { conIdsDe } from './CopiaDePagina';
import { VistaComparada, type Comparado } from './VistaComparada';
import { esRespuesta, gruposDe, rectEnPDF, type CambioDeComentario } from './comentarios';
import {
  FranjaDeCensura,
  margenDe,
  useCensura,
  zonaEn,
  ZonasDeCensura,
  type EnCensura,
} from './Censura';
import { ordenDePaginas } from './aspectoDeCensura';
import {
  conFuentesDeReserva,
  hayFuentesFaltantes,
  paginaPintadaConLetrasFueraDeJuego,
} from './fuentesSvg';
import {
  api,
  firmas,
  pendienteDe,
  quienFirma,
  aPDF,
  lineasDeTexto,
  resumenDeComentarios,
  textoDelPdf,
  colorARGB,
  pideContrasena,
  pideCertificado,
  invalidaFirmas,
  imagenIlegibleAlCensurar,
  rectEnSVG,
  puedeAnotar,
  puedeModificar,
  puedeImprimir,
  rangosQueFaltan,
  type AccionConNombre,
  type AnotacionNueva,
  type DestinoConNombre,
  type SitioDeDestino,
  type ZonaDeArticulo,
  type Campo,
  type Enlace,
  type Multimedia,
  type Contenido,
  type Fragmento,
  type Pagina,
  type PeticionFirma,
  textoParaLeer,
} from './api';
import {
  DialogosDelEditor,
  Spinner,
  useDedo,
  usePointerDrag,
  confirmarEnEditor,
  enCampoDeTexto,
  haySuperposicionAbierta,
  marcarAppLista,
  preguntarEnEditor,
  ShortcutsModal,
} from '@sytue/ui';
import { FranjaDeArticulos, useArticulos, ZonasDeArticulo, type EnArticulos } from './Articulos';
import { enMedio } from './anclaZoom';
import { accionDeTecla, gruposDeAtajos, type AccionVisor } from './atajos';
import { avisosDelCambio, mensajeDeError } from './errores';
import { leerBase64 } from '../lib/base64';
import { textosDeLTV } from './verificacion';
import { BarritaDeLectura } from './BarritaDeLectura';
import { BarraHerramientas, type Herramienta, type NoDisponible, type PropsDeCinta } from './Barra';
import { Funciones, useLlevarAlApartado } from './Funciones';
import {
  PanelLateral,
  Dialogos,
  MAX_ADJUNTO_BYTES,
  problemaDeCampo,
  type Dialogo,
  type PanelActivo,
} from './Paneles';
import { FuenteContext, fuenteDelServidor, type FuentePdf } from './fuente';
import {
  losQueNoEstaban,
  loQueSeCrea,
  opcionesEscritas,
  type CambioDeCampo,
  type CampoDuplicado,
  type CampoElegido,
  type TipoCampoNuevo,
} from './campos';
import { textoDelAhorro } from './EspacioDelDocumento';
import { CamposAEditar, type EdicionDeCampos } from './CamposAEditar';
import { ImagenesEnPagina } from './ImagenesEnPagina';
import { useAccesibilidad, useDe, type Accesibilidad } from './accesibilidad';
import { EtiquetasEnPagina, IrALaEtiqueta } from './EtiquetasEnPagina';
import {
  FranjaDeMultimedia,
  MultimediaAEditar,
  useEdicionDeMultimedia,
  type EdicionDeMultimedia,
} from './MultimediaAEditar';
import { MultimediaEnPagina, type SacarMultimedia } from './MultimediaEnPagina';
import { textoCercano, TextosEnPagina } from './TextosEnPagina';
import { FranjaDeTintas, TintasDeLaHoja } from './TintasEnPagina';
import { SIN_TINTAS } from './vistaEnTintas';
import { useTextos, type Textos } from './textosDePagina';
import { TIPOS_DE_IMAGEN, TOPE_DE_FORMAS, useObjetos, type Objetos } from './objetosDePagina';
import { ObjetosEnPagina } from './ObjetosEnPagina';
import { COMO_VIENEN } from './OrdenDeComentarios';
import { CamposEnPagina, camposPorPagina, type CampoEnSitio } from './CamposEnPagina';
import type { Zona } from './censurarBusqueda';
import type { RepasoEnPantalla } from './PanelDeRepaso';
import { pasada, RastroDeGoma } from './goma';
import { anotacionDeMarca, esMarca, PreviaDeMarca, sitioDeMarca } from './marcasDeRellenar';
import { Refluido, useColumna, verEnLaHoja } from './Refluido';
import type { Correccion } from './repaso';
import { OrdenDeCampos } from './OrdenDeCampos';
import { RepetirCampos } from './RepetirCampos';
import { PASO_DE_LETRA, PIXELES_POR_PUNTO } from './columna';
import { useDelRelleno, useRelleno, type Relleno } from './relleno';
import {
  paginaEscrita,
  rotuloConNumero,
  RotulosContext,
  rotulosQueDicen,
  useNombreDePagina,
} from './rotulos';
import { MandosDeVista } from './MandosDeVista';
import { CajasDePagina, Cuadricula, GuiasDePagina } from './ReglasDelVisor';
import { anclaEn, anclaEnLaPagina, hojasDe, lasPuestas } from './ventanas';
import { VentanaDeHojas, VistaDividida } from './VistaDividida';
import {
  pedirSello,
  Resaltes,
  Senalado,
  useVista,
  useVistaPdf,
  VistaContext,
  type VistaPdf,
} from './vista';
import { conSuTrazo } from './trazoDeHerramienta';
import { useLectura } from '../voz/lectura';
import type { VerSitio } from './leidoDelDocumento';
import {
  acotarZoom,
  comoRangos,
  margenesDe,
  PASO_DE_ZOOM,
  type ComoSeDibuja,
  type QueSeImprime,
} from './visor';
import { comoSeAbre } from './comoSeAbre';
import { CalibrarEscala } from './CalibrarEscala';
import { Franja } from './Franja';
import { necesitaPdfParaImprimir, type OpcionesDeImprimir } from './ImprimirPaginas';
import {
  escalaDelPlano,
  escalaEfectivaDePagina,
  formatearEscala,
  medidaViva,
  separadorDecimal,
  textoDeEscalaDePagina,
  type UnidadCalibracion,
} from './medidas';

/** Cuántas páginas se dibujan de golpe. Alineado con el tope del servicio. */
const LOTE = 4;
/** Lo que cambia el documento sin que se vea: lo dibujado sigue valiendo. */
const SIN_REPINTAR = [
  'etiquetar',
  'etiquetas',
  'apertura',
  'cambiar-articulo',
  'cambiar-destino',
  'quitar-acciones',
  'escala-pagina',
];

/** Las páginas que se ven, aunque sea en parte. */
const lasQueSeVen = (cont: HTMLElement): number[] =>
  hojasDe(cont)
    .filter(
      (h) =>
        h.offsetTop < cont.scrollTop + cont.clientHeight &&
        h.offsetTop + h.offsetHeight > cont.scrollTop,
    )
    .map((h) => Number(h.dataset.pagina));

/** Lo que hay que volver a dibujar tras guardar, y lo que se ve, ya de camino. */
interface Cambio {
  dibujos: Promise<Record<string, string> | null>;
  /** Solo estas; sin decirlo, todas. */
  tocadas?: ReadonlySet<number>;
  /** Se avisa al leer el nuevo contenido (p. ej. remapeo de marcas sin guardar al reordenar páginas). */
  trasLeer?: ((nuevo: Contenido) => void) | undefined;
}

const lasMismasHojas = (a: Contenido | null, b: Contenido): boolean =>
  a?.paginas.length === b.paginas.length &&
  a.paginas.every((p, i) => p.ancho === b.paginas[i]!.ancho && p.alto === b.paginas[i]!.alto);

/** Siempre la misma: con otra lista el formulario se da por releído. */
const SIN_CAMPOS: Campo[] = [];
const NINGUNO: number[] = [];
const SIN_ANOTACIONES: ComentarioDePagina[] = [];
const SIN_RECTS: [number, number, number, number][] = [];
const SIN_ENLACES: (Enlace & { cual: number })[] = [];
const SIN_DIRECCIONES: Enlace[] = [];
const SIN_MULTIMEDIA: Multimedia[] = [];

/** Cuántas páginas por delante se piden antes de llegar a ellas. */
const ANTICIPO = 2;

/**
 * Hasta cuántas páginas se mandan a la impresora de una vez. Imprimir monta TODAS las
 * hojas en el DOM a la vez, y un escaneo son megas de imagen por página: con cientos, la
 * pestaña se queda sin memoria antes de abrir el diálogo. Pasado el tope se avisa y se
 * imprimen las primeras; para el resto está «Descargar» y el programa de cada uno.
 */
const TOPE_IMPRESION = 300;

/** Una hoja lista para el papel: el número y su dibujo. */
interface HojaImpresa {
  pagina: Pagina;
  svg: string;
}

export interface PdfAppProps {
  /** Ruta del fichero en Drive. */
  path: string;
  locale: Locale;
  /** Nombre de quien anota, para firmar los comentarios. */
  autor: string;
  /** Carpeta de Drive desde la que se abrió, si vino de allí. */
  volverA?: string | undefined;
  /**
   * De dónde sale el documento (`fuente.ts`). Sin ella, el Drive del servidor por la
   * ruta; con la del dispositivo, el PDF de la bóveda (ADR 0086).
   */
  fuente?: FuentePdf | undefined;
  /** Lo que aquí no se puede hacer, apagado y con su motivo (la bóveda). */
  noDisponible?: NoDisponible | undefined;
  /** Firmar con otro diálogo (el del dispositivo, con el PDF de la bóveda). */
  onFirmar?: (() => void) | undefined;
  /** De quién es lo que este dispositivo recuerda del visor (`editor/recuerdos.ts`). */
  persona?: string | undefined;
  /** Se abre para repasar lo dudoso del OCR. */
  repasar?: boolean | undefined;
}

/** Si ese cambio pone algo que, con los comentarios ocultos, no se ve. */
const poneComentario = ({ op, campos }: Record<string, unknown>): boolean =>
  op === 'anotar' ||
  op === 'importar-comentarios' ||
  (op === 'adjuntar' && (campos as { pagina?: unknown } | undefined)?.pagina !== undefined);

export function PdfApp({
  path,
  locale,
  autor,
  volverA,
  fuente: fuentePedida,
  noDisponible,
  onFirmar,
  persona,
  repasar = false,
}: PdfAppProps) {
  const t = useMemo(() => docsT(locale), [locale]);
  const fuenteServidor = useMemo(() => fuenteDelServidor(path), [path]);
  const fuente = fuentePedida ?? fuenteServidor;
  // De un PDF de la bóveda no se apunta el sitio: su nombre quedaría en claro en el navegador.
  const vistaPdf = useVistaPdf(persona ?? '', fuente.local ? '' : path);
  useLlevarAlApartado(vistaPdf, t);
  const { anotarCambio, seguir } = vistaPdf;
  const recordado = vistaPdf.sitio !== undefined;

  const [contenido, setContenido] = useState<Contenido | null>(null);
  const ultimoLeido = useRef<Contenido | null>(null);
  /** Cómo se llama cada página, si no es por su número. */
  const rotulos = useMemo(() => rotulosQueDicen(contenido?.rotulos), [contenido]);
  const [svgs, setSvgs] = useState<Record<number, string>>({});
  const [textos, setTextos] = useState<(Fragmento[] | null)[] | null>(null);
  const [clave, setClave] = useState('');
  const [pideClave, setPideClave] = useState(false);
  // Cifrado PARA un certificado (Adobe.PubSec): se pide el `.p12`, no una contraseña.
  const [pideCert, setPideCert] = useState(false);
  const [error, setError] = useState('');
  const [aviso, setAviso] = useState('');
  const [cargando, setCargando] = useState(true);
  const [trabajando, setTrabajando] = useState(false);
  const vistaDeComentarios = useState(COMO_VIENEN);

  const { ventanas } = vistaPdf;
  // Lo que se mira es la ventana activa; sin dividir la vista, la única.
  const { zoom, ajuste, dosPaginas, pagina: paginaActual } = ventanas.activa;
  const { scrollRef, cambiar: cambiarVentana, ponerPagina: setPaginaActual, dividir } = ventanas;
  const [herramienta, setHerramienta] = useState<Herramienta>('mano');
  const { trazoDe } = vistaPdf;
  const trazo = useMemo(() => trazoDe(herramienta), [trazoDe, herramienta]);
  const { color, grosor } = trazo;
  /** Ampliar un recuadro es solo mirar: las hojas siguen como con la mano. */
  const enLasHojas = herramienta === 'ampliar' ? 'mano' : herramienta;
  const coger = (h: Herramienta) => {
    vistaPdf.cogida(h);
    setHerramienta(h);
  };
  const [escalasPorPagina, setEscalasPorPagina] = useState<Record<number, string>>({});
  const [escalaGlobal, setEscalaGlobal] = useState<string | null>(null);
  const [alcanceEscala, setAlcanceEscala] = useState<'pagina' | 'todas'>('pagina');
  const [calibracion, setCalibracion] = useState<{ pagina: number; distPt: number } | null>(null);
  const [altura, setAltura] = useState('');
  const [dialogo, setDialogo] = useState<Dialogo>(null);
  const [comparado, setComparado] = useState<Comparado | null>(null);
  // El campo de firma vacío desde el que se abrió «Firmar»: la firma va dentro.
  const [campoAFirmar, setCampoAFirmar] = useState<Campo | null>(null);
  const [panel, setPanel] = useState<PanelActivo>(repasar ? 'repaso' : 'miniaturas');
  /** Con su panel entre los demás desde que se pide repasar. */
  const [conRepaso, setConRepaso] = useState(repasar);
  const [conImprenta, setConImprenta] = useState(false);
  const [conAcciones, setConAcciones] = useState(false);
  // Que ya se puso como el documento pide abrirse (ver `cargar`).
  const yaAbierto = useRef(false);
  // Debajo de `lg` el panel no cabe al lado del documento y se abre encima. Sin
  // esto, buscar, los comentarios y los campos del formulario no existían en un
  // móvil: la barra lateral se ocultaba y no había forma de sacarla.
  const [panelAbierto, setPanelAbierto] = useState(repasar);
  // La hoja de atajos de teclado («?»): los de un visor de escritorio, que nadie descubría solo.
  const [atajosAbiertos, setAtajosAbiertos] = useState(false);
  // Campos marcados y todavía sin crear. Como las zonas de censura, van en DOS
  // pasos: aquí se ven sobre el documento y solo al aplicar se escriben.
  const [camposNuevos, setCamposNuevos] = useState<CampoMarcado[]>([]);
  const [tipoCampo, setTipoCampo] = useState<TipoCampoNuevo>('texto');
  /** Ruta de la copia que dejó la última operación, para poder abrirla. */
  const [copia, setCopia] = useState('');
  /** Cuántas palabras hay que repasar en la copia que se acaba de reconocer. */
  const [dudosas, setDudosas] = useState({ en: '', cuantas: '' });
  /** La petición de firma pendiente que alguien me ha hecho sobre ESTE PDF. */
  const [peticion, setPeticion] = useState<PeticionFirma | undefined>(undefined);
  // «Bloquear» pide confirmación en la propia franja (ADR 0059).
  const [bloqueando, setBloqueando] = useState(false);
  /** El firmado que no se llegó a entregar: se ofrece reintentar. */
  const [sinEntregar, setSinEntregar] = useState('');
  /** Mientras se piden las hojas que faltan para imprimir: cuántas hay ya de cuántas. */
  const [preparando, setPreparando] = useState<{ hechas: number; total: number } | null>(null);
  /** Las hojas montadas para el papel. Solo existen entre pedir imprimir y `afterprint`. */
  const [paraImprimir, setParaImprimir] = useState<HojaImpresa[] | null>(null);

  const pidiendo = useRef(new Set<number>());
  // La impresión lee las hojas YA dibujadas desde aquí y no desde el estado: es una
  // tarea larga (varias peticiones seguidas) y el `svgs` de su cierre se quedaría viejo.
  const svgsRef = useRef(svgs);
  svgsRef.current = svgs;
  const imprimiendo = useRef(false);
  const columna = useColumna({
    t,
    vista: vistaPdf,
    contenido,
    fuente,
    clave,
    scrollRef,
    paginaActual,
    onPagina: setPaginaActual,
    onEntrar: () => {
      setHerramienta('mano');
      setComentariosElegidos([]);
      dividir('');
    },
    onAviso: setAviso,
  });
  // Lo de la imprenta tapa el dibujo: al ponerse a cambiar algo, o sin hojas que ver, se deja.
  const { tintas } = vistaPdf;
  useEffect(() => {
    if (enLasHojas !== 'mano' || columna.puesta) tintas.poner(SIN_TINTAS);
  }, [enLasHojas, columna.puesta, tintas]);

  /* --- Carga inicial ----------------------------------------------------- */

  /** Las que tienen el dibujo de antes de un cambio: se ve hasta que llegue el suyo. */
  const vencidas = useRef(new Set<number>());
  const repintadas = useRef(new Set<string>());
  /** Lo dibujado ya no vale, ni lo que se esté dibujando. */
  const olvidarDibujos = useCallback(() => {
    pidiendo.current = new Set();
    vencidas.current = new Set();
    repintadas.current.clear();
    setSvgs({});
  }, []);
  /** Lo mismo, y mientras se vuelven a dibujar se ve el de antes: todas, o las que se digan. */
  const vencerDibujos = useCallback(
    (nuevos: Record<string, string> = {}, tocadas?: ReadonlySet<number>) => {
      pidiendo.current = new Set();
      repintadas.current.clear();
      for (const n of tocadas ?? Object.keys(svgsRef.current)) vencidas.current.add(Number(n));
      for (const n of Object.keys(nuevos)) vencidas.current.delete(Number(n));
      setSvgs((hay) => ({ ...hay, ...nuevos }));
    },
    [],
  );

  const cargar = useCallback(
    async (conClave: string, cambio?: Cambio) => {
      setCargando(true);
      setError('');
      try {
        const [c, nuevos] = await Promise.all([
          fuente.contenido(conClave || undefined),
          cambio?.dibujos,
        ]);
        // El documento y sus dibujos, de golpe: enseñar uno con lo del otro parpadea.
        if (cambio && nuevos && lasMismasHojas(ultimoLeido.current, c)) {
          vencerDibujos(nuevos, cambio.tocadas);
        } else if (cambio) olvidarDibujos();
        // Al abrirlo, no cada vez que se vuelve a leer tras un cambio.
        if (!yaAbierto.current) {
          yaAbierto.current = true;
          const { panel: suPanel, ...como } = comoSeAbre(c.apertura, recordado);
          cambiarVentana(como);
          if (suPanel && !repasar) setPanel(suPanel);
          // Una cartera PDF se abre por sus ficheros: su página es solo la portada.
          if (c.portfolio && c.adjuntos?.length) setPanel('adjuntos');
        }
        cambio?.trasLeer?.(c);
        ultimoLeido.current = c;
        setContenido(c);
        setPideClave(false);
        setPideCert(false);
        setClave(conClave);
      } catch (e) {
        if (pideContrasena(e)) {
          setPideClave(true);
        } else if (pideCertificado(e)) {
          setPideCert(true);
        } else {
          setError(mensajeDeError(e, t, 'pdf.error.open'));
          // Tras guardar, lo que se sabe del documento es de antes aunque no llegue lo nuevo.
          if (cambio) olvidarDibujos();
          setContenido((c) => c && { ...c });
        }
      } finally {
        setCargando(false);
      }
    },
    [fuente, t, recordado, repasar, olvidarDibujos, vencerDibujos, cambiarVentana],
  );

  useEffect(() => {
    void cargar('');
  }, [cargar]);

  // El `.p12` y su contraseña se usan UNA vez, aquí, para sacar la ficha de este
  // documento; lo que se guarda (en `clave`, como una contraseña) es la ficha.
  const abrirConCertificado = useCallback(
    async (pkcs12: string, clavePkcs12: string) => {
      setCargando(true);
      setError('');
      let ficha: string;
      try {
        ficha = await fuente.certificado(pkcs12, clavePkcs12);
      } catch (e) {
        setError(mensajeDeError(e, t, 'pdf.error.open'));
        setCargando(false);
        return;
      }
      await cargar(ficha);
    },
    [fuente, cargar, t],
  );

  // Si alguien me pide firmar este PDF, la franja lo dice. Un fallo aquí no
  // estorba a abrir el documento: sin la lista, simplemente no hay franja. Con el PDF
  // en la bóveda no hay peticiones: el servicio no puede leer lo que se firmaría.
  useEffect(() => {
    if (fuente.local) return;
    firmas
      .listar()
      .then((ps) => setPeticion(pendienteDe(ps, path)))
      .catch(() => setPeticion(undefined));
  }, [path, fuente]);

  /** Entrega el firmado a quien lo pidió. */
  const entregar = useCallback(
    async (p: PeticionFirma, firmado: string) => {
      const nombre = quienFirma(p, 'received');
      try {
        await firmas.entregar(p.id, firmado);
        setPeticion(undefined);
        setSinEntregar('');
        setAviso(t('pdf.signatureRequest.delivered', { name: nombre }));
      } catch (e) {
        setSinEntregar(firmado);
        setError(
          `${t('pdf.signatureRequest.notDelivered', { name: nombre })} ${mensajeDeError(e, t, 'pdf.error.apply')}`,
        );
      }
    },
    [t],
  );

  const { sinComentarios, setSinComentarios } = vistaPdf;
  const { finas } = vistaPdf.reglas;
  const seDibuja = useMemo<ComoSeDibuja>(
    () => ({
      ...(sinComentarios && { anotaciones: 'comentarios-ocultos' }),
      ...(finas && { lineas: 'finas' }),
    }),
    [sinComentarios, finas],
  );
  useEffect(() => vencerDibujos(), [vencerDibujos, seDibuja]);

  /* --- Dibujo por lotes -------------------------------------------------- */

  const pedirLote = useCallback(
    async (desde: number, ultima = desde + LOTE - 1) => {
      if (!contenido) return;
      const hasta = Math.min(ultima, contenido.total);
      const enCurso = pidiendo.current;
      const faltan: number[] = [];
      for (let n = desde; n <= hasta; n++) {
        const falta = svgs[n] === undefined || vencidas.current.has(n);
        if (falta && !enCurso.has(n)) faltan.push(n);
      }
      if (faltan.length === 0) return;
      faltan.forEach((n) => enCurso.add(n));
      try {
        const lote = `${faltan[0]}-${faltan[faltan.length - 1]}`;
        const r = await fuente.render(lote, 1, clave, seDibuja);
        if (enCurso !== pidiendo.current) return;
        faltan.forEach((n) => vencidas.current.delete(n));
        setSvgs((prev) => {
          const out = { ...prev };
          for (const [n, svg] of Object.entries(r.paginas)) out[Number(n)] = svg;
          // Una página que el motor no supo dibujar no se reintenta sin fin: se
          // marca con cadena vacía y la interfaz enseña el hueco.
          for (const n of faltan) if (r.paginas[String(n)] === undefined) out[n] = '';
          return out;
        });
      } catch (e) {
        setError(mensajeDeError(e, t, 'pdf.error.render'));
      } finally {
        faltan.forEach((n) => enCurso.delete(n));
      }
    },
    [contenido, fuente, clave, svgs, t, seDibuja],
  );

  // En un texto: así cambia con las páginas y no con el zoom.
  const seMiran = ventanas.lista.map((v) => v.pagina).join();
  useEffect(() => {
    if (!contenido || columna.puesta) return;
    // Tras un cambio no queda ninguna dibujada, y la que se mira no tiene por qué ser la primera.
    for (const n of seMiran.split(',')) void pedirLote(Math.max(1, Number(n) - 1));
    void pedirLote(1);
  }, [contenido, pedirLote, columna.puesta, seMiran]);

  const dedo = useDedo();

  // Si alguna página pintada trae caracteres fuera de nuestro juego (Liberation), miramos una vez
  // por documento si declara fuentes sin incrustar para pintar esos tramos con las del equipo.
  const [sinIncrustar, setSinIncrustar] = useState(false);
  const fuentesMiradas = useRef<Contenido | null>(null);
  useEffect(() => {
    setSinIncrustar(false);
    fuentesMiradas.current = null;
  }, [contenido]);
  useEffect(() => {
    if (!contenido || fuentesMiradas.current === contenido) return;
    if (!Object.values(svgs).some(paginaPintadaConLetrasFueraDeJuego)) return;
    fuentesMiradas.current = contenido;
    let vivo = true;
    void fuente.fuentes(clave || undefined).then(
      (r) => {
        if (vivo && hayFuentesFaltantes(r.fuentes)) setSinIncrustar(true);
      },
      () => undefined,
    );
    return () => {
      vivo = false;
    };
  }, [contenido, svgs, fuente, clave]);

  const svgsMostrados = useMemo(() => {
    const out: Record<number, string> = {};
    for (const [k, svg] of Object.entries(svgs)) {
      out[Number(k)] = conFuentesDeReserva(svg, { sinIncrustar });
    }
    return out;
  }, [svgs, sinIncrustar]);

  /** Para lo que las enseña por su cuenta. */
  const dibujarSueltas = useCallback(
    async (paginas: string, aEscala: number) => {
      const r = await fuente.render(paginas, aEscala, clave || undefined);
      const out: Record<string, string> = {};
      for (const [k, svg] of Object.entries(r.paginas)) {
        out[k] = conFuentesDeReserva(svg, { sinIncrustar });
      }
      return { paginas: out };
    },
    [fuente, clave, sinIncrustar],
  );

  // Una página que viene pintada se vuelve a pedir con más detalle al ampliarla, también con la
  // lupa, cuando el zoom se queda quieto. Mientras llega se ve la que había.
  const deLetra = columna.puesta ? vistaPdf.letra * PIXELES_POR_PUNTO : 0;
  const deLupa = vistaPdf.lupa ? vistaPdf.aumento : 1;
  useEffect(() => {
    const reloj = setTimeout(() => {
      const cerca = ventanas.lista.flatMap((v) =>
        [v.pagina, v.pagina + 1, v.pagina - 1].map((n) => [n, deLetra || v.zoom * deLupa] as const),
      );
      for (const [n, ampliada] of cerca) {
        const antes = svgsRef.current[n] ?? '';
        const escala = escalaQueFalta(antes, ampliada, window.devicePixelRatio || 1);
        const cual = `${n}:${escala}:${antes.length}`;
        if (escala === 0 || repintadas.current.has(cual)) continue;
        repintadas.current.add(cual);
        // Si falla, la página ya se ve: solo con menos detalle.
        void fuente.render(String(n), escala, clave, seDibuja).then(
          (r) =>
            setSvgs((hay) => {
              const nueva = r.paginas[String(n)];
              return nueva && hay[n] === antes ? { ...hay, [n]: nueva } : hay;
            }),
          () => undefined,
        );
      }
    }, 250);
    return () => clearTimeout(reloj);
  }, [svgs, ventanas.lista, deLetra, deLupa, fuente, clave, seDibuja]);

  // `sytue:app-ready`: el documento (o su fallo, o la petición de contraseña) ya está en
  // pantalla. Sin la marca, la bóveda esperaba los 5 s de `cuandoAppLista` para abrirse.
  useEffect(() => {
    if (!cargando) marcarAppLista();
  }, [cargando]);

  // Solo hay una columna: dividirla es volver a la página.
  useEffect(() => {
    if (ventanas.division) columna.aLaPagina();
    // eslint-disable-next-line react-hooks/exhaustive-deps -- solo al pedirlo
  }, [ventanas.division]);

  const pedirAlrededor = (n: number) => {
    void pedirLote(Math.max(1, n - 1));
    void pedirLote(Math.min(contenido?.total ?? 1, n + ANTICIPO));
  };

  /** En la columna no hay hojas que dibujar: solo la miniatura de la que se lee, si se ve. */
  const alLeer = (n: number) => {
    setPaginaActual(n);
    const seVe = panelAbierto || window.matchMedia('(min-width: 64rem)').matches;
    if (panel === 'miniaturas' && seVe) void pedirLote(n);
  };

  const cambiarZoom = (delta: number, punto?: { clientX: number; clientY: number }) => {
    if (columna.puesta) return vistaPdf.cambiarLetra(Math.sign(delta) * PASO_DE_LETRA);
    // Lo que hay bajo el cursor, o arriba y en medio, no se mueve.
    const ancla = scrollRef.current && anclaEn(scrollRef.current, punto);
    cambiarVentana((v) => ({
      ajuste: 'libre',
      zoom: acotarZoom(v.zoom + delta),
      ancla,
    }));
  };

  /**
   * Lleva a una página. ÚNICA puerta: la usan el número de la barra, los
   * botones de anterior/siguiente, las miniaturas, el índice y los enlaces
   * internos del documento, así que lo que se compruebe aquí vale para todos.
   *
   * Se acota AQUÍ y no en cada llamante porque el campo de la barra deja
   * escribir cualquier cosa —vaciarlo da `NaN`, y «999» de un documento de
   * doce— y entonces no había hoja que buscar: el visor no se movía y tampoco
   * decía nada, que se lee como que la navegación está rota.
   *
   * `callado`: sin animarlo ni apuntarlo para volver (seguir la lectura, reponer el sitio).
   * `altura`: a cuántos puntos del borde de arriba de la hoja.
   */
  const irAPagina = (n: number, callado = false, altura = 0) => {
    const cont = scrollRef.current;
    if (!cont || !contenido) return;
    const destino = Math.min(Math.max(Math.trunc(n) || 1, 1), contenido.total);
    if (columna.puesta) {
      columna.irA(destino);
      if (!callado) vistaPdf.salto(paginaActual, destino);
      return alLeer(destino);
    }
    const hoja = cont.querySelector<HTMLElement>(`[data-pagina="${destino}"]`);
    // `offsetTop` es relativo al ancestro POSICIONADO, y el contenedor lo es
    // (`relative`, más abajo): sin eso medía desde el <body> y se colaban la
    // topbar y la barra de herramientas, así que ir a una página aterrizaba
    // unos 120 px más abajo y el número de página iba adelantado.
    // EL `smooth` SE CONSULTA, no se da por hecho. La regla global de
    // `prefers-reduced-motion` de theme.css pone `scroll-behavior: auto`, pero eso
    // NO alcanza a un `behavior` pedido explícitamente desde JavaScript: el valor
    // de la llamada gana al de la hoja. Así que quien tiene activado el ajuste
    // —por vértigo o migraña— recibía igual el desplazamiento animado cada vez que
    // salta de página, que en un documento largo es un barrido entero.
    const sinMovimiento = callado || window.matchMedia('(prefers-reduced-motion: reduce)').matches;
    if (hoja) {
      const baja = vistaPdf.giro === 0 ? altura * zoom : 0;
      const top = hoja.offsetTop - 12 + baja;
      cont.scrollTo({
        top,
        behavior: sinMovimiento ? 'auto' : 'smooth',
        ...(ajuste === 'libre' ? {} : { left: enMedio(cont) }),
      });
    }
    if (!callado) vistaPdf.salto(paginaActual, destino);
    setPaginaActual(destino);
    void pedirLote(destino);
  };

  /** Lo que se está viendo: la página y a qué altura empieza. `irAPagina` lleva justo ahí. */
  const sitioQueSeVe = (): SitioDeDestino => {
    const cont = scrollRef.current;
    const hoja = cont?.querySelector<HTMLElement>(`[data-pagina="${paginaActual}"]`);
    const baja = cont && hoja ? (cont.scrollTop + 12 - hoja.offsetTop) / zoom : 0;
    const alto = contenido?.paginas[paginaActual - 1]?.alto ?? 0;
    const altura = columna.puesta || vistaPdf.giro !== 0 ? 0 : Math.min(Math.max(baja, 0), alto);
    return { pagina: paginaActual - 1, altura: Math.round(altura * 10) / 10 };
  };

  /* --- Artículos ---------------------------------------------------------- */

  /** Cómo se veía antes de empezar a leer uno. */
  const antesDeLeer = useRef({ ajuste, zoom });
  const [aLaZona, setALaZona] = useState<ZonaDeArticulo | null>(null);
  // Con el zoom ya puesto, que es cuando se sabe dónde queda.
  useLayoutEffect(() => {
    const cont = scrollRef.current;
    const p = aLaZona && contenido?.paginas[aLaZona.pagina];
    if (cont && p) verEnLaHoja(cont, p, { pagina: p.numero, caja: aLaZona.rect, parte: 0 });
    // eslint-disable-next-line react-hooks/exhaustive-deps -- solo al ir a una
  }, [aLaZona]);
  const articulos = useArticulos({
    contenido,
    onVer: (zona, primera) => {
      const p = contenido?.paginas[zona.pagina];
      if (primera) {
        antesDeLeer.current = { ajuste, zoom };
        vistaPdf.salto(paginaActual, zona.pagina + 1);
      }
      setPanelAbierto(false);
      setHerramienta('mano');
      if (!p) return irAPagina(zona.pagina + 1, true);
      columna.aLaPagina({ pagina: p.numero, caja: zona.rect, parte: 0 });
      vistaPdf.girar(0);
      // Al ancho de la ventana, sin agrandar de más una columna estrecha.
      const ancho = (scrollRef.current?.clientWidth ?? 0) - 48;
      cambiarVentana({
        ajuste: 'libre',
        zoom: Math.min(2, acotarZoom(ancho / rectEnSVG(p, zona.rect).ancho)),
        ancla: null,
      });
      setALaZona({ ...zona });
      setPaginaActual(p.numero);
      void pedirLote(p.numero);
    },
    onDejar: () => {
      const cont = scrollRef.current;
      cambiarVentana({ ...antesDeLeer.current, ancla: cont && anclaEn(cont) });
    },
    onMarcar: (si) => {
      setPanelAbierto(false);
      setHerramienta(si ? 'articulo' : 'mano');
    },
  });

  /** Lo que alguien ha tecleado como página: el nombre que lleva impreso o su número. */
  const noEstaba = useRef('');
  const irAEscrita = (escrito: string) => {
    const n = paginaEscrita(escrito, rotulos);
    if (n !== null) {
      // Encontrada, ya no viene a cuento decir que la de antes no estaba.
      setAviso((a) => (a === noEstaba.current ? '' : a));
      irAPagina(n);
    } else if (escrito.trim() !== '') {
      noEstaba.current = t('pdf.page.unknown', { name: escrito.trim() });
      setAviso(noEstaba.current);
    }
  };

  /* --- Aplicar cambios --------------------------------------------------- */

  const mirada = useRef(paginaActual);
  mirada.current = paginaActual;
  /** Vuelve a dibujar lo que se ve, con el detalle que tenga; nulo si no se puede. */
  const redibujar = useCallback(
    async (tocadas?: ReadonlySet<number>): Cambio['dibujos'] => {
      const seVen = scrollRef.current ? lasQueSeVen(scrollRef.current) : [];
      if (seVen.length === 0) seVen.push(mirada.current);
      const suyas = seVen.filter((n) => tocadas?.has(n) ?? true).slice(0, LOTE);
      if (suyas.length === 0) return {};
      const detalle = Math.max(...suyas.map((n) => escalaDeLoDibujado(svgsRef.current[n])));
      try {
        const lote = `${suyas[0]}-${suyas.at(-1)}`;
        return (await fuente.render(lote, detalle, clave, seDibuja)).paginas;
      } catch {
        return null;
      }
    },
    [fuente, clave, seDibuja, scrollRef],
  );
  const reordenarCensuraRef = useRef<((orden: readonly number[]) => void) | null>(null);
  const ejecutarYa = useCallback(
    async (
      cuerpoPedido: Record<string, unknown>,
      mensaje: string,
      alFallar?: (e: unknown) => void | boolean,
    ): Promise<boolean> => {
      let cuerpo = cuerpoPedido;
      for (;;) {
        setTrabajando(true);
        setError('');
        try {
          const antes = ultimoLeido.current;
          const r = await fuente.aplicar({ clave: clave || undefined, ...cuerpo });
          const deCopia = r.copia ? t('pdf.saved.copy', { name: nombreDe(r.path) }) : mensaje;
          // Reconocer cuenta lo que hizo, y hay que decirlo: de un expediente de
          // veinte páginas se pueden reconocer doce y saltar ocho por no tener
          // imagen, y sin este aviso las dos cosas se anuncian igual —«guardado»—
          // y nadie va a revisar las que faltan.
          const partes: string[] = [];
          if (typeof r.ocrPaginas === 'number') {
            partes.push(t('pdf.saved.ocr', { count: r.ocrPaginas }));
            if (r.ocrSinImagen) partes.push(t('pdf.saved.ocr.skipped', { count: r.ocrSinImagen }));
            void api.repasar(r.path, '', clave || undefined).then(
              ({ paginas, siguiente }) => {
                const n = paginas.reduce((suma, p) => suma + p.palabras.length, 0);
                const cuantas = n > 0 ? `${n}${siguiente >= 0 ? '+' : ''}` : '';
                setDudosas({ en: r.path, cuantas });
              },
              () => undefined,
            );
          }
          // Lo que salió distinto de lo pedido se dice: letras con otra fuente,
          // imágenes de la zona que se quitaron enteras.
          if (r.letrasSustituidas) {
            partes.push(t('pdf.saved.lettersSubstituted', { count: r.letrasSustituidas }));
          }
          if (r.letrasComoTexto)
            partes.push(t('pdf.saved.lettersKept', { count: r.letrasComoTexto }));
          if (r.imagenesQuitadas) {
            partes.push(t('pdf.saved.imagesRemoved', { count: r.imagenesQuitadas }));
          }
          if (typeof r.ahorro === 'number') partes.push(textoDelAhorro(t, locale, r));
          const { enderezadas, limpias } = r.escaneos ?? {};
          if (enderezadas) partes.push(t('pdf.saved.straightened', { pages: enderezadas }));
          if (limpias) partes.push(t('pdf.saved.whitened', { pages: limpias }));
          if (cuerpo.op === 'editar-imagen' && (r.reemplazos ?? 0) > 1)
            partes.push(t('pdf.saved.imagePages', { count: r.reemplazos ?? 0 }));
          partes.push(...avisosDelCambio(r, t));
          // La validación a largo plazo dice lo que reunió y, sobre todo, lo que no.
          if (r.ltv) for (const x of textosDeLTV(r.ltv, locale)) partes.push(t(x.clave, x.vars));
          // Traer comentarios sin decir cuántos no deja ver que no ha entrado ninguno.
          if (r.comentarios) {
            const { nuevos, actualizados, iguales, omitidos } = r.comentarios;
            partes.push(t('pdf.comments.imported', { nuevos, actualizados, iguales }));
            if (omitidos > 0) partes.push(t('pdf.comments.omitted', { n: omitidos }));
          }
          partes.push(deCopia);
          if (sinComentarios && poneComentario(cuerpo)) partes.push(t('pdf.comments.hidden'));
          const dicho = partes.filter(Boolean).join(' · ');
          setAviso(dicho);
          // La copia se guarda con otro nombre y en Drive: sin la ruta aquí, el
          // aviso decía que existía y no había forma de llegar a ella salvo salir
          // a buscarla a mano, que es justo lo que nadie quiere hacer.
          setCopia(r.copia ? r.path : '');
          // Firmar con una petición pendiente de ESTE PDF la entrega sola: es lo que
          // se había pedido, y un segundo paso a mano es el que se olvida.
          const firmando = cuerpo.op === 'firmar' || cuerpo.op === 'firmar-certificado';
          if (firmando && r.copia && peticion) await entregar(peticion, r.path);
          // El fichero cambió: se vuelve a leer todo, y a la vez se dibuja lo que se ve.
          if (!r.copia) {
            const trasLeer =
              cuerpo.op === 'paginas' && antes
                ? (despues: Contenido) => {
                    const orden = ordenDePaginas(
                      cuerpo.campos as Record<string, unknown> | undefined,
                      antes.total,
                      antes.paginas,
                      despues.total,
                    );
                    if (orden) reordenarCensuraRef.current?.(orden);
                  }
                : undefined;
            let cambio: Cambio | undefined;
            if (cuerpo.op === 'corregir-texto') {
              // Se ve lo mismo, pero lo que se selecciona y se busca es otro texto.
              const tocadas = new Set((cuerpo.datos as Correccion[]).map((c) => c.pagina + 1));
              cambio = { tocadas, dibujos: redibujar(tocadas) };
            } else if (!SIN_REPINTAR.includes(String(cuerpo.op))) {
              cambio = { dibujos: redibujar(), trasLeer };
            } else if (trasLeer) {
              cambio = { dibujos: Promise.resolve(null), trasLeer };
            }
            await cargar(clave, cambio);
            if (cambio) setTextos(null);
            void anotarCambio(fuente, dicho);
          }
          return true;
        } catch (e) {
          // Firmado y sin poder anexarse: se pregunta, y solo con un sí se repite
          // permitiendo que las firmas se pierdan. Nunca en silencio.
          if (
            invalidaFirmas(e) &&
            !(cuerpo.campos as Record<string, unknown> | undefined)?.invalidar_firmas
          ) {
            setTrabajando(false);
            const seguir = await confirmarEnEditor({
              mensaje: t('pdf.signatures.invalidate.confirm'),
              confirmLabel: t('pdf.signatures.invalidate.apply'),
              tone: 'danger',
            });
            if (!seguir) return false;
            const campos = (cuerpo.campos as Record<string, unknown> | undefined) ?? {};
            cuerpo = { ...cuerpo, campos: { ...campos, invalidar_firmas: '1' } };
            continue;
          }
          // Una imagen de la zona que no se puede censurar píxel a píxel: solo se
          // quita entera, y eso se pregunta. Nunca se deja en su sitio.
          if (
            imagenIlegibleAlCensurar(e) &&
            !(cuerpo.campos as Record<string, unknown> | undefined)?.imagenes_ilegibles
          ) {
            setTrabajando(false);
            const seguir = await confirmarEnEditor({
              mensaje: t('pdf.redact.unreadable.confirm'),
              confirmLabel: t('pdf.redact.unreadable.apply'),
              tone: 'danger',
            });
            if (!seguir) return false;
            const campos = (cuerpo.campos as Record<string, unknown> | undefined) ?? {};
            cuerpo = { ...cuerpo, campos: { ...campos, imagenes_ilegibles: 'quitar' } };
            continue;
          }
          if (alFallar?.(e) !== true) setError(mensajeDeError(e, t, 'pdf.error.apply'));
          return false;
        } finally {
          setTrabajando(false);
        }
      }
    },
    [fuente, clave, cargar, t, locale, peticion, entregar, anotarCambio, redibujar, sinComentarios],
  );
  const turno = useRef<Promise<unknown>>(Promise.resolve());
  /** De uno en uno: cada cambio parte de lo que guardó el anterior, y dos a la vez se pisarían. */
  const ejecutar = useCallback(
    (...cambio: Parameters<typeof ejecutarYa>): Promise<boolean> => {
      const este = turno.current.then(() => ejecutarYa(...cambio));
      turno.current = este.catch(() => undefined);
      return este;
    },
    [ejecutarYa],
  );

  /* --- Rellenar el formulario ---------------------------------------------- */

  const camposDelDocumento = contenido?.campos ?? SIN_CAMPOS;
  const relleno = useRelleno(camposDelDocumento, fuente, clave);
  const [resaltar, setResaltar] = useState(true);
  const enPaginas = useMemo(() => camposPorPagina(camposDelDocumento), [camposDelDocumento]);
  // Para rellenar, también los que un botón puede enseñar.
  const alRellenar = useMemo(() => camposPorPagina(camposDelDocumento, true), [camposDelDocumento]);
  const sinGuardar = useDelRelleno(relleno, relleno.hayCambios);
  // El campo que tiene que coger el foco cuando se dibuje su página.
  const [enfocar, setEnfocar] = useState<number | null>(null);

  const rellenoDeAhora = useRef(relleno);
  rellenoDeAhora.current = relleno;
  const turnoDelRelleno = useRef<Promise<unknown>>(Promise.resolve());
  /**
   * Guarda lo escrito en el formulario. Sin nada escrito, no hace nada y va bien. Se sigue
   * escribiendo mientras: si se pide otra vez, lo nuevo se guarda detrás.
   */
  const guardarRelleno = useCallback((): Promise<boolean> => {
    const este = turnoDelRelleno.current.then(async () => {
      const r = rellenoDeAhora.current;
      if (!r.hayCambios()) return true;
      const datos = r.cambios();
      r.guardando(datos);
      const mas = Object.entries({ ocultar: r.ocultos(), imagenes: r.imagenes() })
        .filter(([, v]) => Object.keys(v).length > 0)
        .map(([k, v]) => [k, JSON.stringify(v)]);
      const hecho = await ejecutar(
        { op: 'rellenar', datos, ...(mas.length > 0 && { campos: Object.fromEntries(mas) }) },
        t('pdf.saved.filled'),
        r.rechazar,
      );
      if (hecho) r.recordar(datos);
      else r.guardando(null);
      return hecho;
    });
    turnoDelRelleno.current = este.catch(() => undefined);
    return este;
  }, [ejecutar, t]);

  const conElRelleno = useCallback(
    async (cuerpo: Record<string, unknown>, mensaje: string): Promise<boolean> =>
      (await guardarRelleno()) && ejecutar(cuerpo, mensaje),
    [guardarRelleno, ejecutar],
  );
  const textosDePagina = useTextos({
    activa: herramienta === 'bloque',
    fuente,
    clave,
    contenido,
    paginaActual,
    trabajando,
    aplicar: conElRelleno,
    onError: setError,
    onVolver: useCallback(() => setHerramienta('bloque'), []),
    t,
  });
  const { cerrar: guardarTexto, hayCambios: hayTexto } = textosDePagina;

  /** Lo mismo desde un panel, que necesita el documento como queda. */
  const desdeUnPanel = useCallback(
    async (
      cuerpo: Record<string, unknown>,
      mensaje: string,
      alFallar: (e: unknown) => void,
    ): Promise<Contenido | null> => {
      if (await guardarRelleno())
        return (await ejecutar(cuerpo, mensaje, alFallar)) ? ultimoLeido.current : null;
      alFallar(undefined);
      return null;
    },
    [guardarRelleno, ejecutar],
  );
  const etiquetas = useAccesibilidad({
    activa: panel === 'accesibilidad',
    fuente,
    clave,
    contenido,
    aplicar: desdeUnPanel,
    t,
  });
  const guardarRepaso = useRef<(() => Promise<boolean>) | null>(null);
  const [hayRepaso, setHayRepaso] = useState(false);
  const { guardar: guardarEtiquetas, hayCambios: hayEtiquetas } = etiquetas;
  const etiquetaEscrita = useDe(etiquetas, (e) => e.hayEscrito);
  // La que se elige en su panel se enseña sobre la página.
  const etiquetaVista = useDe(etiquetas, (e) => (e.visita > 0 ? e.elegido : null));
  const visitas = useDe(etiquetas, (e) => e.visita);
  useEffect(() => {
    const e = etiquetaVista;
    if (e && e.pagina >= 0) columna.aLaPagina({ pagina: e.pagina + 1, caja: e.caja, parte: 0 });
    // eslint-disable-next-line react-hooks/exhaustive-deps -- cada vez que se pide verla
  }, [visitas]);

  /** Guarda lo escrito, en la página, en un panel o en el formulario. Sin nada escrito, va bien. */
  const guardarLoEscrito = useCallback(
    async (): Promise<boolean> =>
      (await guardarTexto()) &&
      (await guardarEtiquetas()) &&
      (await (guardarRepaso.current?.() ?? true)) &&
      guardarRelleno(),
    [guardarTexto, guardarEtiquetas, guardarRelleno],
  );

  /**
   * Aplica un cambio, y antes guarda lo escrito en la página o en el formulario: lo que se
   * hace es sobre lo que se está viendo, no sobre el documento de antes de escribir. Devuelve
   * si llegó a aplicarse: quien pierda algo al hacerlo —las marcas de censura— necesita
   * saberlo para no tirarlo tras un fallo.
   */
  const aplicar = useCallback(
    async (
      cuerpo: Record<string, unknown>,
      mensaje: string,
      alFallar?: (e: unknown) => void | boolean,
    ): Promise<boolean> => (await guardarLoEscrito()) && ejecutar(cuerpo, mensaje, alFallar),
    [guardarLoEscrito, ejecutar],
  );

  const censura = useCensura({
    t,
    fuente,
    clave,
    contenido,
    conHerramienta: herramienta === 'censura',
    onAplicar: aplicar,
    onFallo: (e) => setError(mensajeDeError(e, t, 'pdf.error.apply')),
    onHecha: () => setHerramienta('mano'),
  });
  reordenarCensuraRef.current = censura.reordenar;
  const { soltar: soltarCensura } = censura;

  // Índices por página calculados una vez al cambiar el contenido: con cuatro ventanas abiertas
  // evita volver a filtrar anotaciones, enlaces y multimedia por cada hoja en cada desplazamiento.
  const anotacionesPorPagina = useMemo(() => {
    const mapa = new Map<number, ComentarioDePagina[]>();
    for (const [cual, a] of (contenido?.anotaciones ?? []).entries()) {
      if (sinComentarios && a.tipo !== 'Redact') continue;
      const lista = mapa.get(a.pagina);
      const item = { ...a, cual };
      if (lista) lista.push(item);
      else mapa.set(a.pagina, [item]);
    }
    return mapa;
  }, [contenido, sinComentarios]);

  const camposNuevosPorPagina = useMemo(() => {
    const mapa = new Map<number, [number, number, number, number][]>();
    for (const c of camposNuevos) {
      const lista = mapa.get(c.pagina);
      if (lista) lista.push(c.rect);
      else mapa.set(c.pagina, [c.rect]);
    }
    return mapa;
  }, [camposNuevos]);

  const enlacesPorPagina = useMemo(() => {
    const mapa = new Map<number, (Enlace & { cual: number })[]>();
    for (const [cual, e] of (contenido?.enlaces ?? []).entries()) {
      const lista = mapa.get(e.pagina);
      const item = { ...e, cual };
      if (lista) lista.push(item);
      else mapa.set(e.pagina, [item]);
    }
    return mapa;
  }, [contenido]);

  const direccionesPorPagina = useMemo(() => {
    const mapa = new Map<number, Enlace[]>();
    for (const e of contenido?.direcciones ?? []) {
      const lista = mapa.get(e.pagina);
      if (lista) lista.push(e);
      else mapa.set(e.pagina, [e]);
    }
    return mapa;
  }, [contenido]);

  const multimediaPorPagina = useMemo(() => {
    const mapa = new Map<number, Multimedia[]>();
    for (const m of contenido?.multimedia ?? []) {
      const lista = mapa.get(m.pagina);
      if (lista) lista.push(m);
      else mapa.set(m.pagina, [m]);
    }
    return mapa;
  }, [contenido]);

  /** Lo que se hace con el documento tal como se ve: antes, lo escrito se guarda. */
  const conLoEscrito = (hacer: () => void) => {
    if (!relleno.hayCambios() && !hayTexto() && !hayEtiquetas() && !hayRepaso) return hacer();
    void guardarLoEscrito().then((ok) => ok && hacer());
  };

  // Cerrar la pestaña con algo escrito y sin guardar se pregunta.
  useEffect(() => {
    const escribiendo = textosDePagina.borrador !== null || etiquetaEscrita || hayRepaso;
    if (!sinGuardar && !escribiendo) return;
    const avisar = (e: BeforeUnloadEvent) => {
      if (sinGuardar || hayTexto() || hayEtiquetas() || hayRepaso) e.preventDefault();
    };
    window.addEventListener('beforeunload', avisar);
    return () => window.removeEventListener('beforeunload', avisar);
  }, [sinGuardar, textosDePagina.borrador, hayTexto, etiquetaEscrita, hayEtiquetas, hayRepaso]);

  const soltarEnfocar = useCallback(() => setEnfocar(null), []);
  const seRellena =
    contenido !== null &&
    contenido.xfa !== 'dinamico' &&
    (contenido.permisos.RellenarCampos || !contenido.permisos.SoloConClaveDeDueno);
  const reconocer = fuente.local ? undefined : () => conLoEscrito(() => setDialogo('herramientas'));
  /** Enseña eso de una página, y aparta el panel si la tapaba. */
  const verEnSuPagina = (pagina: number, caja?: Zona) => {
    const cont = scrollRef.current;
    const sitio = { pagina, caja, parte: 0 };
    if (columna.puesta) columna.aLaPagina(sitio);
    else if (cont) verEnLaHoja(cont, contenido?.paginas[pagina - 1], sitio);
    setPanelAbierto(false);
  };
  const senalar: VerSitio = (s) => {
    vistaPdf.setSenalado(s);
    if (s) verEnSuPagina(s.pagina + 1, s.rect);
  };
  const seRepasa =
    contenido !== null && !fuente.local && puedeModificar(contenido.permisos) && conRepaso;
  const repaso: RepasoEnPantalla | undefined = seRepasa
    ? {
        aplicar: desdeUnPanel,
        guardar: guardarRepaso,
        onPendiente: setHayRepaso,
        onDibujar: (n) => void pedirLote(n, n),
        onVer: verEnSuPagina,
      }
    : undefined;
  const firmarCampo = (c: Campo) =>
    conLoEscrito(() => {
      setCampoAFirmar(c);
      setDialogo('firmar');
    });

  /**
   * Tras volver a una versión anterior: el fichero de Drive es otro, así que se lee
   * todo de nuevo, como tras aplicar un cambio. Lo dibujado era de la versión que
   * se acaba de dejar y mezclarlo con la nueva enseñaría un documento que no existe.
   */
  const restaurada = useCallback(
    async (version: number) => {
      setDialogo(null);
      setCopia('');
      soltarCensura();
      setCamposNuevos([]);
      olvidarDibujos();
      setTextos(null);
      await cargar(clave);
      setAviso(t('pdf.versions.restored', { version }));
    },
    [cargar, clave, t, olvidarDibujos, soltarCensura],
  );

  const anotar = useCallback(
    async (anots: AnotacionNueva[]) =>
      anots.length > 0 &&
      (await aplicar(
        { op: 'anotar', datos: anots.map((a) => ({ ...a, autor })) },
        t('pdf.saved.annotated'),
      )),
    [aplicar, autor, t],
  );
  const comentar = useCallback(
    async (anots: AnotacionNueva[]) => {
      const puesto = await anotar(anots.map((a) => conSuTrazo(a, trazo)));
      // Con el lápiz se escribe: cada raya es un comentario, y no se suelta a la primera.
      if (puesto && !seguir && herramienta !== 'lapiz')
        setHerramienta((h) => (h === herramienta ? 'mano' : h));
    },
    [anotar, trazo, seguir, herramienta],
  );

  const borrarTrazos = useCallback(
    (p: ReturnType<typeof pasada>) =>
      void aplicar({ op: 'borrar-trazos', datos: [p] }, t('pdf.saved.annotated')),
    [aplicar, t],
  );

  /* --- Cambiar un comentario ----------------------------------------------- */

  // Los elegidos en una página, por su número en `contenido.anotaciones`: cambiar uno no
  // cambia el orden, así que siguen siendo ellos tras guardar.
  const [comentariosElegidos, setComentariosElegidos] = useState<readonly number[]>([]);
  const soltarComentarios = useCallback(
    () => setComentariosElegidos((antes) => (antes.length > 0 ? [] : antes)),
    [],
  );
  const gruposDeComentarios = useMemo(() => gruposDe(contenido?.anotaciones ?? []), [contenido]);
  const elegirComentario = useCallback(
    (cual: number | null, conOtros = false) => {
      const de = (n: number) => contenido?.anotaciones?.[n]?.pagina;
      setComentariosElegidos((antes) => {
        if (cual === null) return antes.length > 0 ? [] : antes;
        const suyos = gruposDeComentarios[cual] ?? [cual];
        if (!conOtros || de(antes[0] ?? cual) !== de(cual)) return suyos;
        const otros = antes.filter((n) => !suyos.includes(n));
        return antes.includes(cual) ? otros : [...otros, ...suyos];
      });
    },
    [contenido, gruposDeComentarios],
  );
  useLayoutEffect(() => {
    if (enLasHojas !== 'mano') soltarComentarios();
  }, [enLasHojas, soltarComentarios]);
  // No se cambia lo que no se ve: ir a uno o coger la goma los vuelve a enseñar. Antes de pintar:
  // llegando después, desharía un «Ocultar» pulsado entretanto.
  useLayoutEffect(() => {
    if (herramienta === 'goma' || comentariosElegidos.length > 0) setSinComentarios(false);
  }, [herramienta, comentariosElegidos, setSinComentarios]);
  useEffect(() => {
    if (sinComentarios) soltarComentarios();
  }, [sinComentarios, soltarComentarios]);
  const cambiarComentarios = useCallback(
    (cambios: ({ indice: number } & CambioDeComentario)[]) =>
      aplicar({ op: 'cambiar-comentario', datos: cambios }, t('pdf.saved.annotated')),
    [aplicar, t],
  );
  const borrarComentarios = useCallback(
    async (indices: readonly number[]) => {
      const hecho = await aplicar(
        { op: 'borrar-anotacion', campos: { indices: indices.join(',') } },
        t('pdf.saved.annotated'),
      );
      if (!hecho) return;
      soltarComentarios();
      // Se ha ido lo que tenía el foco: el teclado sigue en el documento.
      scrollRef.current?.focus({ preventScroll: true });
    },
    [aplicar, soltarComentarios, scrollRef, t],
  );

  /* --- Adjuntar un fichero a una página ------------------------------------ */

  // Dónde va el fichero que se está eligiendo: el selector se abre al pulsar en
  // la página y el fichero llega después, en su `onChange`.
  const adjuntoDonde = useRef<{ pagina: number; x: number; y: number } | null>(null);
  const entradaAdjunto = useRef<HTMLInputElement>(null);
  const adjuntarEnPagina = useCallback((pagina: number, x: number, y: number) => {
    adjuntoDonde.current = { pagina, x, y };
    entradaAdjunto.current?.click();
  }, []);
  const adjuntarElegido = useCallback(
    (f: File) => {
      const donde = adjuntoDonde.current;
      adjuntoDonde.current = null;
      if (!donde) return;
      if (f.size > MAX_ADJUNTO_BYTES) {
        setError(t('pdf.attachments.tooLarge', { name: f.name }));
        return;
      }
      void leerBase64(f)
        .then((adjunto) =>
          aplicar(
            {
              op: 'adjuntar',
              campos: { nombre: f.name, pagina: donde.pagina, x: donde.x, y: donde.y, autor },
              adjunto,
            },
            t('pdf.saved.attached'),
          ),
        )
        .catch(() => setError(t('pdf.error.apply')));
    },
    [aplicar, autor, t],
  );

  /* --- Crear campos de formulario ----------------------------------------- */

  /**
   * Marca un campo y pregunta cómo se llama.
   *
   * El nombre se pide AQUÍ y no después porque es lo que ve quien rellena y lo
   * que sale al exportar las respuestas: `texto1` obliga a adivinar. Se puede
   * dejar vacío —entonces el motor lo numera— para marcar veinte casillas
   * seguidas sin contestar veinte veces.
   */
  const marcarCampo = useCallback(
    async (pagina: number, rect: [number, number, number, number]) => {
      // Los botones que se llaman igual son las opciones de una pregunta: el siguiente suele
      // ser otra de la misma.
      const grupo = tipoCampo === 'opcion' && camposNuevos.findLast((c) => c.tipo === 'opcion');
      const nombre = await preguntarEnEditor({
        mensaje: t('pdf.field.name.ask'),
        permitirVacio: true,
        valor: grupo ? grupo.nombre : '',
      });
      if (nombre === null) return; // cancelar no marca nada
      const conOpciones = tipoCampo === 'desplegable' || tipoCampo === 'lista';
      const pregunta = PREGUNTAS[tipoCampo];
      const escrito = pregunta
        ? await preguntarEnEditor({ mensaje: t(pregunta), permitirVacio: true })
        : '';
      if (escrito === null) return;
      setCamposNuevos((prev) => [
        ...prev,
        {
          pagina,
          rect,
          tipo: tipoCampo,
          nombre: nombre.trim(),
          ...(conOpciones ? { opciones: opcionesEscritas(escrito, ';') } : {}),
          ...(tipoCampo === 'opcion' ? { opcion: escrito.trim() } : {}),
          ...(tipoCampo === 'boton' || tipoCampo === 'codigo' ? { valor: escrito.trim() } : {}),
        },
      ]);
    },
    [tipoCampo, camposNuevos, t],
  );

  /** Los destinos con nombre a los que puede ir un enlace. Sin poder leerlos, se enlaza igual. */
  const leidos = useRef<{ de: Contenido; hay: DestinoConNombre[] } | null>(null);
  const destinosConNombre = useCallback(async () => {
    if (!contenido?.destinos) return [];
    if (leidos.current?.de !== contenido) {
      const r = await fuente.destinos(clave || undefined).catch(() => null);
      if (!r) return [];
      leidos.current = { de: contenido, hay: r.destinos };
    }
    return leidos.current.hay;
  }, [contenido, fuente, clave]);

  /**
   * Pone un enlace en la zona marcada, o cambia el que hay: `cual` es su número en
   * `contenido.enlaces`. Al cambiar, dejarlo vacío lo quita.
   */
  const enlazar = useCallback(
    async (
      donde: { pagina: number; rect: [number, number, number, number] } | { cual: number },
    ) => {
      const cambiado = 'cual' in donde ? contenido?.enlaces?.[donde.cual] : undefined;
      const conNombre = await destinosConNombre();
      const escrito = await preguntarEnEditor({
        mensaje: t(cambiado ? 'pdf.link.ask.edit' : 'pdf.link.ask'),
        valor: cambiado ? comoSeEscribe(cambiado, rotulos, conNombre) : '',
        permitirVacio: cambiado !== undefined,
        ...(conNombre.length > 0 && {
          elegir: {
            rotulo: `${t('pdf.dest.title')}${conNombre.length > SE_ENSENAN ? ` (${SE_ENSENAN} / ${contenido?.destinos})` : ''}`,
            opciones: destinosEnOrden(conNombre, '', 'nombre', locale)
              .slice(0, SE_ENSENAN)
              .map((d) => `#${d.nombre}`),
          },
        }),
      });
      if (escrito === null) return;
      const quitar = escrito.trim() === '';
      const datos =
        'cual' in donde
          ? quitar
            ? { quitar: [donde.cual] }
            : { cambiar: [{ indice: donde.cual, ...destinoEscrito(escrito, rotulos, conNombre) }] }
          : { poner: [{ ...donde, ...destinoEscrito(escrito, rotulos, conNombre) }] };
      if ('poner' in datos && quitar) return;
      await aplicar({ op: 'enlaces', datos }, t('pdf.links.saved'));
    },
    [contenido, rotulos, destinosConNombre, aplicar, locale, t],
  );

  /**
   * Se lleva un trozo de la página como imagen.
   *
   * No toca el documento: es para sacar una tabla o un detalle de un plano y
   * pegarlo en un correo. Va al PORTAPAPELES, que es donde se quiere, y solo si
   * eso no se puede se descarga —así el caso normal es un pegar y no un fichero
   * más en Descargas—.
   *
   * Se rasteriza desde el SVG que ya está en pantalla, salvo con las líneas finas, que son
   * solo de la pantalla.
   */
  const recortar = useCallback(
    async (numero: number, rect: [number, number, number, number]) => {
      const total = contenido?.total;
      const pagina = contenido?.paginas.find((p) => p.numero === numero);
      const svg = svgsMostrados[numero];
      if (!pagina || total === undefined || svg === undefined) return;
      if (vistaPdf.cortando) {
        // Es la zona que se queda al recortar: se vuelve al diálogo con sus márgenes.
        vistaPdf.ponerRecorte({ margenes: margenesDe(pagina, rect) });
        setHerramienta('mano');
        setDialogo('herramientas');
        return;
      }
      const { x, y, ancho, alto } = rectEnSVG(pagina, rect);
      try {
        const { anotaciones = '' } = seDibuja;
        const como = finas
          ? conFuentesDeReserva(
              (await fuente.render(String(numero), 1, clave, { anotaciones })).paginas[
                String(numero)
              ] ?? '',
              { sinIncrustar },
            )
          : svg;
        const blob = await paginaComoImagen(como ?? '', pagina.ancho, pagina.alto, {
          formato: 'png',
          recorte: [x, y, ancho, alto],
        });
        // `write` no existe en todos los navegadores y el permiso puede estar
        // denegado: el fallo NO puede perder el recorte, por eso se descarga.
        try {
          await navigator.clipboard.write([new ClipboardItem({ 'image/png': blob })]);
          setAviso(t('pdf.snapshot.copied'));
        } catch {
          descargarBlob(blob, nombreDePagina(t('pdf.snapshot.file'), numero, total, 'png'));
          setAviso(t('pdf.snapshot.downloaded'));
        }
      } catch {
        setAviso(t('pdf.snapshot.failed'));
      }
    },
    // eslint-disable-next-line react-hooks/exhaustive-deps -- de la vista, solo si se recorta
    [contenido, svgsMostrados, sinIncrustar, fuente, clave, seDibuja, vistaPdf.cortando, t],
  );

  /** Escribe los campos marcados. Deja copia: el original de un impreso que
   *  alguien va a rellenar sigue siendo el que vale. */
  const crearCampos = useCallback(async () => {
    if (camposNuevos.length === 0) return;
    const hecho = await aplicar(
      {
        op: 'crear-campos',
        datos: camposNuevos.map((c, i) => ({
          ...loQueSeCrea(c.tipo, c.valor, contenido?.campos ?? [], locale),
          // Sin nombre, uno por orden: el motor los desambigua igualmente, pero
          // un `texto3` en la exportación no le dice nada a nadie. Las opciones sin
          // nombre son de la misma pregunta.
          nombre: c.nombre || (c.tipo === 'opcion' ? c.tipo : `${c.tipo}${i + 1}`),
          pagina: c.pagina,
          rect: c.rect,
          opciones: c.opciones,
          opcion: c.opcion,
          valor: c.valor,
        })),
        sufijo: t('pdf.suffix.form'),
      },
      t('pdf.saved.fieldsCreated'),
    );
    if (hecho) setCamposNuevos([]);
  }, [camposNuevos, contenido, aplicar, t, locale]);

  /* --- Cambiar los campos que ya están ------------------------------------- */

  const [ordenando, setOrdenando] = useState(false);
  const [repitiendo, setRepitiendo] = useState<CampoDuplicado[] | null>(null);
  const [camposElegidos, setCamposElegidos] = useState<CampoElegido[]>([]);
  // La misma lista vacía no repinta.
  const soltarCampos = useCallback(() => setCamposElegidos((v) => (v.length > 0 ? [] : v)), []);
  useEffect(() => {
    if (herramienta !== 'campo') soltarCampos();
  }, [herramienta, soltarCampos]);
  const cambiarCampo = useCallback(
    async (cambios: CambioDeCampo[]) => {
      const hecho = await aplicar(
        { op: 'cambiar-campos', datos: cambios },
        t('pdf.saved.fieldsChanged'),
      );
      if (!hecho) return false;
      const nombre = cambios[0]?.nuevo_nombre;
      if (cambios.some((c) => c.borrar)) {
        soltarCampos();
        scrollRef.current?.focus({ preventScroll: true });
      } else if (nombre) setCamposElegidos((v) => v.map((c) => ({ ...c, nombre: nombre.trim() })));
      return true;
    },
    [aplicar, soltarCampos, scrollRef, t],
  );
  // Tras duplicar quedan elegidos los nuevos.
  const antesDeDuplicar = useRef<Campo[] | null>(null);
  useEffect(() => {
    if (!antesDeDuplicar.current) return;
    const nuevos = losQueNoEstaban(antesDeDuplicar.current, camposDelDocumento);
    if (nuevos.length === 0) return; // antes se guarda lo escrito
    antesDeDuplicar.current = null;
    setCamposElegidos(nuevos);
  }, [camposDelDocumento]);
  const duplicarCampos = (datos: CampoDuplicado[]) => {
    antesDeDuplicar.current = camposDelDocumento;
    void aplicar({ op: 'duplicar-campos', datos }, t('pdf.saved.fieldsCreated')).then((hecho) => {
      if (!hecho) antesDeDuplicar.current = null;
    });
  };

  /* --- Las imágenes y las formas de las páginas ------------------------------ */

  // Escaneada, o de solo dibujos: no hay en qué pulsar. Si no se ha podido leer, ya se dice.
  const sinTexto = !error && textosDePagina.de(paginaActual - 1)?.length === 0;

  const deLasPaginas = { fuente, clave, contenido, paginaActual, aplicar, onError: setError, t };
  const imagenes = useObjetos({
    ...deLasPaginas,
    activa: herramienta === 'imagen',
    conFormas: false,
  });
  const objetos = useObjetos({
    ...deLasPaginas,
    activa: herramienta === 'objetos',
    conFormas: true,
  });
  // Sin nada elegido, o al ponerse a escribir en uno, «Elegir varios» se apaga.
  const hayElegidos =
    !textosDePagina.borrador &&
    (comentariosElegidos.length > 0 ||
      camposElegidos.length > 0 ||
      (imagenes.elegidos ?? objetos.elegidos ?? textosDePagina.elegidos) !== null);
  const { setVarios } = vistaPdf;
  useLayoutEffect(() => {
    if (!hayElegidos) setVarios(false);
  }, [hayElegidos, setVarios]);
  const cuantasFormas =
    objetos.de(paginaActual - 1)?.reduce((n, o) => n + (o.tipo === undefined ? 0 : 1), 0) ?? 0;
  const medios = useEdicionDeMultimedia({ contenido, paginaActual, aplicar, onError: setError, t });
  // Dónde va la que se está eligiendo: el fichero llega después, en su `onChange`.
  const imagenDonde = useRef<{
    pagina: number;
    rect: [number, number, number, number];
  } | null>(null);
  const entradaImagen = useRef<HTMLInputElement>(null);
  const anadirImagen = (pagina: number, rect: [number, number, number, number]) => {
    imagenDonde.current = { pagina, rect };
    entradaImagen.current?.click();
  };
  /** Sin decir dónde: en el centro de la página que se mira, a la mitad de su tamaño. */
  const anadirImagenEnElCentro = () => {
    const p = contenido?.paginas[paginaActual - 1];
    if (!p) return;
    const caja = { x: p.ancho / 4, y: p.alto / 4, ancho: p.ancho / 2, alto: p.alto / 2 };
    anadirImagen(p.numero - 1, rectEnPDF(p, caja));
  };

  /** Un texto nuevo sin decir dónde, para quien no puede pulsar en la página. */
  const anadirTextoEnElCentro = () => {
    const p = contenido?.paginas[paginaActual - 1];
    if (p) textosDePagina.nuevo(p, { x: p.ancho / 4, y: p.alto / 2, ancho: p.ancho / 2, alto: 0 });
  };

  /* --- Imprimir ---------------------------------------------------------- */

  /**
   * Imprime el documento ENTERO. Ctrl+P a secas imprimía la página del navegador, y de
   * ella solo las hojas ya dibujadas: la carga va por lotes según se llega a ellas, así
   * que de un contrato de veinte páginas abierto en la primera salían cuatro. Aquí se
   * piden las que faltan, en lotes como los de la pantalla y diciendo por dónde va, se
   * monta una hoja por página en un contenedor que solo existe en papel y entonces sí se
   * llama a `print`.
   *
   * No se le pasa el fichero al visor PDF del navegador: Sytue PDF dibuja él, y lo que
   * sale en papel tiene que ser lo mismo que se ve.
   *
   * Con `elegidas`, solo esas páginas, en el orden del documento; con `ver`, sin los
   * comentarios: las de la pantalla los llevan, así que se piden todas otra vez. Y también
   * `comoImagen`, para la impresora que no saca bien las letras o los dibujos.
   */
  const imprimir = useCallback(
    async (
      elegidas?: number[],
      ver: QueSeImprime = '',
      comoImagen = false,
      opciones?: OpcionesDeImprimir,
    ) => {
      if (!contenido || imprimiendo.current) return;
      // En papel sale lo escrito, así que primero se guarda; el efecto de abajo sigue.
      if (relleno.hayCambios() || hayTexto()) {
        if (await guardarLoEscrito()) setImprimirAlVolver({ elegidas, ver, comoImagen, opciones });
        return;
      }
      // El atajo tampoco salta lo que el documento prohíbe: el botón apagado con su
      // motivo no sirve de nada si Ctrl+P lo imprime igual.
      if (!puedeImprimir(contenido.permisos)) {
        setError(t('pdf.blocked.print'));
        return;
      }
      if (necesitaPdfParaImprimir(opciones) && fuente.prepararImpresion) {
        imprimiendo.current = true;
        setTrabajando(true);
        setError('');
        try {
          const campos: Record<string, string> = {};
          if (opciones?.marcadores && opciones.marcadores.length > 0) {
            campos.marcadores = opciones.marcadores.join(',');
          } else if (elegidas && elegidas.length > 0) {
            campos.paginas = comoRangos(elegidas);
          }
          if (ver) campos.anotaciones = ver;
          if (comoImagen) campos.imagen = '1';
          if (opciones?.marcas) {
            campos.marcas = '1';
            if (opciones.sangrado !== undefined) campos.sangrado = String(opciones.sangrado);
          }
          if (opciones?.sobreimpresion) campos.sobreimpresion = '1';
          const blob = await fuente.prepararImpresion(campos, clave || undefined);
          imprimirPdfBlob(blob, nombreDe(path).replace(/\.pdf$/i, ''));
        } catch (e) {
          setError(mensajeDeError(e, t, 'pdf.error.render'));
        } finally {
          imprimiendo.current = false;
          setTrabajando(false);
        }
        return;
      }
      let solo = new Set(elegidas ?? contenido.paginas.map((p) => p.numero));
      if (solo.size > TOPE_IMPRESION) {
        const seguir = await confirmarEnEditor({
          mensaje: t('pdf.print.tooLong', { total: contenido.total, max: TOPE_IMPRESION }),
          confirmLabel: t('pdf.menu.print'),
        });
        if (!seguir) return;
        solo = new Set([...solo].sort((a, b) => a - b).slice(0, TOPE_IMPRESION));
      }
      const total = solo.size;
      imprimiendo.current = true;
      const dibujadas: Record<number, string> =
        ver || comoImagen || sinComentarios || finas
          ? {}
          : Object.fromEntries(
              Object.entries(svgsRef.current).filter(([n]) => !vencidas.current.has(Number(n))),
            );
      const rangos = rangosQueFaltan(dibujadas, contenido.total, LOTE, solo);
      const escala = comoImagen ? escalaDeImagen(total) : 1;
      let hechas = total - rangos.reduce((n, [a, b]) => n + b - a + 1, 0);
      setPreparando({ hechas, total });
      try {
        for (const [desde, hasta] of rangos) {
          const r = await fuente.render(`${desde}-${hasta}`, escala, clave, {
            anotaciones: ver,
            ...(comoImagen && { pintada: '1' as const }),
          });
          // Como en pantalla: la que el motor no supo dibujar sale en blanco, no detiene
          // la impresión de las demás.
          for (let n = desde; n <= hasta; n++) dibujadas[n] = r.paginas[String(n)] ?? '';
          hechas += hasta - desde + 1;
          setPreparando({ hechas, total });
        }
        // En papel hay más puntos que en pantalla: las que vienen pintadas, con más detalle.
        const pintadas = Object.keys(dibujadas)
          .map(Number)
          .filter((n) => !comoImagen && solo.has(n) && densidadDe(dibujadas[n]!) > 0)
          .slice(0, TOPE_PINTADAS_EN_PAPEL);
        for (const n of pintadas) {
          const r = await fuente.render(String(n), ESCALA_EN_PAPEL, clave, { anotaciones: ver });
          dibujadas[n] = r.paginas[String(n)] ?? dibujadas[n]!;
        }
        setParaImprimir(
          contenido.paginas
            .filter((p) => solo.has(p.numero))
            .map((p) => ({
              pagina: p,
              svg: conFuentesDeReserva(dibujadas[p.numero] ?? '', { sinIncrustar }),
            })),
        );
      } catch (e) {
        setError(mensajeDeError(e, t, 'pdf.error.render'));
      } finally {
        imprimiendo.current = false;
        setPreparando(null);
      }
    },
    [
      contenido,
      fuente,
      clave,
      path,
      t,
      relleno,
      hayTexto,
      guardarLoEscrito,
      sinComentarios,
      finas,
      sinIncrustar,
    ],
  );

  const [imprimirAlVolver, setImprimirAlVolver] = useState<{
    elegidas: number[] | undefined;
    ver: QueSeImprime;
    comoImagen: boolean;
    opciones?: OpcionesDeImprimir | undefined;
  } | null>(null);
  useEffect(() => {
    if (!imprimirAlVolver) return;
    setImprimirAlVolver(null);
    void imprimir(
      imprimirAlVolver.elegidas,
      imprimirAlVolver.ver,
      imprimirAlVolver.comoImagen,
      imprimirAlVolver.opciones,
    );
  }, [imprimirAlVolver, imprimir]);

  // Con las hojas ya en el DOM (los efectos corren tras pintar), al papel. Se desmontan
  // al acabar: son una copia de todo el documento y en pantalla no pintan nada.
  useEffect(() => {
    if (!paraImprimir) return;
    const fin = () => setParaImprimir(null);
    window.addEventListener('afterprint', fin);
    // Las letras de las hojas, antes que el papel: una que no ha cargado sale en blanco.
    let sigue = true;
    const letras = paraImprimir.flatMap((h) => letrasDe(h.svg));
    void Promise.all(
      'fonts' in document
        ? letras.map((l) => document.fonts.load(`12px "${l}"`, '\ue000').catch(() => []))
        : [],
    ).then(() => {
      if (sigue) window.print();
    });
    return () => {
      sigue = false;
      window.removeEventListener('afterprint', fin);
    };
  }, [paraImprimir]);

  const lectura = useLectura({
    t,
    locale,
    declarado: contenido?.huella.Idioma,
    // Desde la página que se mira hasta el final: empezar por la 1 obligaría a escuchar todo lo
    // ya leído para llegar a donde se va.
    onTextos: async () => ({
      textos: ((await cargarTexto()) ?? []).map((p) => textoParaLeer(p ?? [])),
      desde: paginaActual - 1,
    }),
    onDice: (pagina, _, nueva) => nueva && irAPagina(pagina + 1, true),
    // Un escaneo sin OCR no tiene nada que leer, y callarse se toma por un fallo.
    onSinTexto: () => setAviso(t('pdf.speak.noText')),
    onAviso: setAviso,
  });

  /* --- El modo lectura ----------------------------------------------------- */

  const desdeDonde = useRef<Element | null>(null);
  const soloLaHoja = (si: boolean) => {
    if (si) {
      desdeDonde.current = document.activeElement;
      coger('mano');
      setPanelAbierto(false);
    }
    vistaPdf.setSoloLaHoja(si);
    // El botón que lo puso deja de verse: el foco pasa a la hoja, donde las flechas la mueven, y al
    // salir vuelve a él.
    setTimeout(() => {
      const a = desdeDonde.current;
      const vuelve = !si && a instanceof HTMLElement && a !== document.body && a.isConnected;
      (vuelve ? a : scrollRef.current)?.focus({ preventScroll: true });
    });
  };
  vistaPdf.acciones.current.soloLaHoja = () => {
    if (contenido) soloLaHoja(!vistaPdf.soloLaHoja);
  };
  // Lo que pide otra herramienta o un panel no se vería.
  const { setSoloLaHoja } = vistaPdf;
  useEffect(() => {
    if (herramienta !== 'mano' || panelAbierto) setSoloLaHoja(false);
  }, [herramienta, panelAbierto, setSoloLaHoja]);

  /* --- Teclado ------------------------------------------------------------ */

  /** Lo que hace cada atajo, y la función del mismo nombre en la paleta. */
  const hacer = (accion: AccionVisor): void => {
    switch (accion) {
      // Ctrl+P es el documento, no la página del navegador con cuatro hojas y la cinta.
      case 'imprimir':
        void imprimir();
        break;
      case 'guardar':
        void guardarLoEscrito();
        break;
      case 'buscar':
        setPanel('buscar');
        setPanelAbierto(true);
        break;
      case 'acercar':
      case 'alejar':
        cambiarZoom(accion === 'alejar' ? -PASO_DE_ZOOM : PASO_DE_ZOOM);
        break;
      case 'ancho':
        if (!columna.puesta) cambiarVentana({ ajuste: 'ancho' });
        break;
      // Escape suelta la herramienta ANTES que cerrar el panel: quien acaba de
      // marcar algo sin querer quiere volver a la mano, no perder la vista.
      case 'soltar':
        if (vistaPdf.soloLaHoja) soloLaHoja(false);
        else if (vistaPdf.bajada !== null) vistaPdf.setBajada(null);
        else if (herramienta === 'ampliar') setHerramienta('mano');
        else if (lectura.leyendo) lectura.parar();
        else if (articulos.siguiendo) articulos.dejar();
        else if (camposElegidos.length > 0) soltarCampos();
        else if (textosDePagina.borrador) textosDePagina.cancelar();
        else if (textosDePagina.elegidos) textosDePagina.elegir(null);
        else if (imagenes.elegidos) imagenes.elegir(null);
        else if (objetos.elegidos) objetos.elegir(null);
        else if (comentariosElegidos.length > 0) soltarComentarios();
        else if (herramienta !== 'mano') setHerramienta('mano');
        else setPanelAbierto(false);
        break;
      case 'siguiente':
      case 'anterior':
        irAPagina(paginaActual + (accion === 'siguiente' ? 1 : -1));
        break;
      case 'primera':
      case 'ultima':
        if (contenido) irAPagina(accion === 'primera' ? 1 : contenido.total);
        break;
      case 'ayuda':
        setAtajosAbiertos(true);
        break;
      case 'funciones':
        abrirPaleta();
        break;
      case 'irA':
        // «Ir a la página» de cualquier visor: el número sin buscar el campo de la cinta,
        // que solo está a la vista en «Ver».
        if (contenido) {
          void preguntarEnEditor({
            mensaje: t('pdf.shortcuts.goTo'),
            valor: rotulos?.[paginaActual - 1]?.trim() || String(paginaActual),
            validar: (v) =>
              paginaEscrita(v, rotulos) === null ? t('pdf.page.unknown', { name: v }) : null,
          }).then((v) => {
            if (v !== null) irAEscrita(v);
          });
        }
        break;
      case 'atras':
      case 'adelante':
      case 'deshacer':
      case 'hallazgoSiguiente':
      case 'hallazgoAnterior':
      case 'buscarEnVarios':
      case 'soloLaHoja':
        vistaPdf.hacer(accion);
        break;
      default:
        accion satisfies never;
    }
  };

  // Los atajos que cualquiera trae aprendidos de un visor de escritorio. Ctrl+F
  // es el que más importa: el buscador del NAVEGADOR solo encuentra lo que hay
  // dibujado, y aquí solo están dibujadas las páginas por las que se ha pasado,
  // así que sin esto decía «no encontrado» sobre un documento que sí lo tenía.
  // Al pintar y no un fotograma después: hasta entonces, Escape soltaría lo de antes.
  useLayoutEffect(() => {
    const alPulsar = (e: KeyboardEvent) => {
      // La tabla de `atajos.ts` es también la de la hoja de «?».
      const accion = accionDeTecla(e, enCampoDeTexto(e.target));
      if (accion === null) return;
      // Pasar página con el teclado, como en cualquier visor de escritorio. Sin
      // ratón, la única forma de llegar a la página 40 era escribir el número en la
      // barra. El desplazamiento por defecto se cancela a propósito —salta media
      // pantalla, no una hoja— que es justo lo que se espera aquí.
      const deHojas =
        accion === 'siguiente' ||
        accion === 'anterior' ||
        accion === 'primera' ||
        accion === 'ultima';
      if (deHojas && !contenido) return;
      // «?», Escape o Inicio y Fin con un diálogo o un menú delante son de esa capa (puede ser
      // un campo de búsqueda que aún no tiene el foco), y la hoja ya abierta no se reabre.
      if ((deHojas || accion === 'ayuda' || accion === 'soltar') && haySuperposicionAbierta())
        return;
      if (accion !== 'soltar') e.preventDefault();
      hacer(accion);
    };
    document.addEventListener('keydown', alPulsar);
    return () => document.removeEventListener('keydown', alPulsar);
    // `paginaActual` y `contenido` entran en las dependencias porque el manejador
    // los LEE: sin ellas se quedaba con los del primer render y «página
    // siguiente» siempre llevaba a la dos. Lo elegido, por lo mismo: Escape soltaba
    // la herramienta antes que el campo o la imagen.
    // `irAPagina` no es un `useCallback`: se recrea en cada render, así que
    // meterla aquí volvería a registrar el listener del teclado en TODOS. Lo que
    // esa función lee —`contenido` y la ref del scroll— ya está cubierto.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [
    herramienta,
    paginaActual,
    contenido,
    imprimir,
    guardarLoEscrito,
    vistaPdf.bajada,
    lectura.leyendo,
    camposElegidos,
    comentariosElegidos,
    soltarComentarios,
    imagenes.elegidos,
    objetos.elegidos,
    textosDePagina.elegidos,
    textosDePagina.borrador,
    columna.puesta,
  ]);

  /* --- Buscar ------------------------------------------------------------ */

  const cargarTexto = useCallback(async () => {
    if (textos) return textos;
    try {
      const r = await fuente.texto(clave || undefined);
      setTextos(r.paginas);
      return r.paginas;
    } catch {
      return null;
    }
  }, [textos, fuente, clave]);

  /* --- El texto fuera del PDF: descargarlo, copiar una página y el resumen --- */

  const nombreTxt = (sufijo = '') =>
    `${(descarga.nombre ?? 'documento').replace(/\.pdf$/i, '')}${sufijo}.txt`;

  const descargarTexto = async () => {
    const paginas = await cargarTexto();
    if (!paginas) {
      setAviso(t('pdf.ai.noText'));
      return;
    }
    descargarBlob(
      new Blob([textoDelPdf(paginas)], { type: 'text/plain;charset=utf-8' }),
      nombreTxt(),
    );
  };

  const copiarPagina = async () => {
    const paginas = await cargarTexto();
    const texto = lineasDeTexto(paginas?.[paginaActual - 1] ?? []).join('\n');
    if (texto === '') {
      setAviso(t('pdf.page.noText'));
      return;
    }
    try {
      await navigator.clipboard.writeText(texto);
      setAviso(t('pdf.text.copied'));
    } catch {
      setAviso(t('pdf.snapshot.failed'));
    }
  };

  const descargarResumen = () => {
    const resumen = resumenDeComentarios(contenido?.anotaciones ?? [], {
      pagina: (n) => t('pdf.page.n', { n: rotuloConNumero(rotulos, n) }),
      tipo: (k) => t(`pdf.kind.${k}` as DocsKey),
      anonimo: t('pdf.comments.anonymous'),
    });
    if (resumen === '') {
      setAviso(t('pdf.comments.empty'));
      return;
    }
    descargarBlob(
      new Blob([resumen], { type: 'text/plain;charset=utf-8' }),
      nombreTxt(` - ${t('pdf.panel.comments')}`),
    );
  };

  /* --- Render ------------------------------------------------------------ */

  if (pideClave) {
    return <PideContrasena t={t} onEnviar={(c) => void cargar(c)} error={error} />;
  }
  if (pideCert) {
    return (
      <PideCertificado
        t={t}
        onEnviar={(p12, c) => void abrirConCertificado(p12, c)}
        error={error}
        trabajando={cargando}
      />
    );
  }
  if (cargando && !contenido) {
    return (
      <div class="text-text-muted flex h-full items-center justify-center gap-3 text-sm">
        <Spinner size={16} label={t('pdf.loading')} />
        {t('pdf.loading')}
      </div>
    );
  }
  if (!contenido) {
    return (
      <div class="flex h-full flex-col overflow-y-auto p-6 text-center">
        <div class="m-auto flex flex-col items-center gap-3">
          <p class="text-danger-text max-w-sm text-sm">{error || t('pdf.error.open')}</p>
          {/* Casi todo lo que trae aquí es pasajero —la red, el servicio—, así que
              reintentar tiene que estar a un clic y no obligar a recargar. */}
          <div class="flex flex-wrap items-center justify-center gap-3">
            <button
              type="button"
              onClick={() => void cargar(clave)}
              disabled={cargando}
              class="bg-primary sytue-focus-ring rounded-control px-3 py-1.5 text-sm font-medium text-[var(--sytue-on-primary)] hover:bg-[var(--sytue-primary-hover)] disabled:opacity-40"
            >
              {t('pdf.retry')}
            </button>
            {/* Al Hub, igual que el «<» de la barra: iba a `ruta('/')`, la lista
                genérica, y encima el rótulo decía «Volver a Sytue Docus» desde un
                error de CertiPDF. */}
            <a
              class="text-accent-text text-sm underline"
              href={volverA ? driveFolderUrl(volverA) : appUrl('one')}
            >
              {volverA ? t('pdf.backToDrive') : t('pdf.back')}
            </a>
          </div>
        </div>
      </div>
    );
  }

  const descarga = fuente.descarga();
  const paginaEnCurso = contenido.paginas[paginaActual - 1];
  const escalaTexto = textoDeEscalaDePagina(paginaEnCurso, escalasPorPagina, escalaGlobal, locale);
  const planEscala = escalaDelPlano(paginaEnCurso);
  const escalaSobreescrita =
    (paginaEnCurso !== undefined && paginaEnCurso.numero in escalasPorPagina) ||
    escalaGlobal !== null;
  const escalaDelPlanoTexto =
    planEscala !== undefined && !escalaSobreescrita
      ? formatearEscala(planEscala, locale)
      : undefined;
  const cambiarEscala = (valor: string) => {
    if (alcanceEscala === 'todas') {
      setEscalaGlobal(valor);
      setEscalasPorPagina({});
    } else {
      setEscalasPorPagina((antes) => ({ ...antes, [paginaActual]: valor }));
    }
  };
  const guardarEscalaEnPdf = async (
    pagina: number,
    valor: number,
    todas: boolean,
    unidad?: UnidadCalibracion,
  ): Promise<boolean> => {
    const ok = await aplicar(
      {
        op: 'escala-pagina',
        datos: { escala: valor, ...(unidad ? { unidad } : {}) },
        campos: todas ? {} : { pagina: String(pagina) },
      },
      t('pdf.measure.savedScale'),
    );
    if (ok) {
      if (todas) {
        setEscalaGlobal(null);
        setEscalasPorPagina({});
      } else {
        setEscalasPorPagina((antes) => {
          const resto = { ...antes };
          delete resto[pagina];
          return resto;
        });
      }
    }
    return ok;
  };
  const aplicarCalibracion = async (
    escalaCalc: number,
    unidad: UnidadCalibracion,
    todas: boolean,
    guardarEnPdf: boolean,
  ): Promise<boolean> => {
    const pag = calibracion?.pagina ?? paginaActual;
    const texto = formatearEscala(escalaCalc, locale);
    if (guardarEnPdf) {
      const ok = await guardarEscalaEnPdf(pag, escalaCalc, todas, unidad);
      if (ok) coger('medida');
      return ok;
    }
    if (todas) {
      setEscalaGlobal(texto);
      setEscalasPorPagina({});
    } else {
      setEscalasPorPagina((antes) => ({ ...antes, [pag]: texto }));
    }
    coger('medida');
    return true;
  };
  const cinta: PropsDeCinta = {
    t,
    volverA,
    herramienta,
    onHerramienta: coger,
    escala: escalaTexto,
    onEscala: cambiarEscala,
    escalaDelPlano: escalaDelPlanoTexto,
    alcanceEscala,
    onAlcanceEscala: setAlcanceEscala,
    onCalibrar: () => coger(herramienta === 'calibrar' ? 'mano' : 'calibrar'),
    onGuardarEscala: () => {
      const valor = escalaEfectivaDePagina(paginaEnCurso, escalasPorPagina, escalaGlobal);
      void guardarEscalaEnPdf(paginaActual, valor, alcanceEscala === 'todas');
    },
    color,
    onColor: (c) => vistaPdf.ponerTrazo(herramienta, { color: c }),
    grosor,
    onGrosor: (g) => vistaPdf.ponerTrazo(herramienta, { grosor: g }),
    dosPaginas,
    onDosPaginas: (dos) =>
      cambiarVentana((v) => ({
        dosPaginas: dos,
        ancla: scrollRef.current && anclaEnLaPagina(scrollRef.current, v.pagina),
      })),
    leyendo: lectura.leyendo,
    onLeer: lectura.alternar,
    zoom: columna.puesta ? vistaPdf.letra : zoom,
    ajuste,
    onZoom: cambiarZoom,
    onPonerZoom: (z) => cambiarZoom(z - zoom),
    onAjuste: (a) => cambiarVentana((v) => ({ ajuste: a, encuadre: v.encuadre + 1 })),
    pagina: paginaActual,
    total: contenido.total,
    onIrA: irAPagina,
    onIrAEscrita: irAEscrita,
    // Con el PDF de la bóveda, firmar es el diálogo del dispositivo (el `.p12` de la
    // persona en el navegador), no el que manda el certificado al servicio.
    onDialogo: (d, apartado) => {
      conLoEscrito(() => {
        if (d === 'firmar' && onFirmar) return onFirmar();
        setCampoAFirmar(null);
        setDialogo(d);
        vistaPdf.setApartado(apartado ?? null);
      });
    },
    permisos: contenido.permisos,
    trabajando: trabajando || preparando !== null,
    progreso: preparando
      ? t('pdf.print.preparing', { n: preparando.hechas, total: preparando.total })
      : undefined,
    urlDescarga: descarga.url,
    nombreDescarga: descarga.nombre,
    onDescargar:
      sinGuardar || textosDePagina.borrador || etiquetaEscrita || hayRepaso
        ? guardarLoEscrito
        : undefined,
    onImprimir: () => void imprimir(),
    onExportar: (enImagenes = false) =>
      conLoEscrito(() => vistaPdf.setDialogo(enImagenes ? 'enImagenes' : 'exportar')),
    onDescargarTexto: () => void descargarTexto(),
    onResumenComentarios: descargarResumen,
    onCopiarPagina: () => void copiarPagina(),
    conCajas: contenido.paginas.some((x) => x.cajas),
    panelAbierto,
    onPanelAbierto: setPanelAbierto,
    noDisponible,
  };
  const verPanel = (cual: PanelActivo, apartado?: DocsKey) => {
    setPanel(cual);
    setPanelAbierto(true);
    vistaPdf.setApartado(apartado ?? null);
  };
  const verImprenta = () => {
    setDialogo(null);
    setConImprenta(true);
    verPanel('imprenta');
  };
  const verAcciones = () => {
    setDialogo(null);
    setConAcciones(true);
    verPanel('acciones');
  };
  const vista = (
    <div
      data-suelo-tactil
      class="bg-bg-subtle relative flex h-full min-h-0 flex-col overflow-hidden"
    >
      {/* Lo que cambia sin que nadie lo pida: en qué página se está al desplazarse y que se
          trabaja en algo. Una región viva SIEMPRE presente —una que aparece con su texto ya
          dentro no se anuncia—; los errores y los avisos tienen la suya más abajo. */}
      <div class="sr-only" role="status" aria-live="polite">
        {preparando
          ? t('pdf.print.preparing', { n: preparando.hechas, total: preparando.total })
          : trabajando
            ? t('pdf.working')
            : t('pdf.page.n', { n: rotuloConNumero(rotulos, paginaActual) })}
      </div>
      <div class={vistaPdf.soloLaHoja ? 'hidden' : 'contents'}>
        <BarraHerramientas {...cinta} />
      </div>
      {vistaPdf.soloLaHoja && (
        <BarritaDeLectura t={t} cinta={cinta} onSalir={() => soloLaHoja(false)} />
      )}
      {/* Con un diálogo delante no: abrir otro lo dejaría a medias. */}
      {!dialogo && !vistaPdf.dialogo && (
        <Funciones
          t={t}
          cinta={cinta}
          vista={vistaPdf}
          onPanel={verPanel}
          onImprenta={verImprenta}
          onAcciones={verAcciones}
          onAccion={hacer}
          onAviso={setAviso}
        />
      )}

      {(error || aviso) && (
        // Un fallo interrumpe («alert») y un «guardado» no («status»): anunciar
        // el error como estado deja a quien usa un lector de pantalla operando
        // sobre un documento que no se guardó sin enterarse hasta mucho después.
        <div
          role={error ? 'alert' : 'status'}
          class={`sytue-no-print flex flex-wrap items-center justify-between gap-3 px-4 py-2 text-sm ${
            error ? 'bg-danger-bg text-danger-text' : 'bg-success-bg text-success-text'
          }`}
        >
          {/* Se reparte al lado de sus acciones: en un teléfono, «Cerrar» en su propia línea eran
              50 px más de franja tapando la hoja. */}
          <span class="max-w-max flex-1 basis-40">{error || aviso}</span>
          <span class="flex items-center gap-3">
            {/* Junto al aviso del cambio que se desharía, no de cualquier otro. */}
            {!error && vistaPdf.cambio?.aviso === aviso && (
              <button
                type="button"
                disabled={trabajando}
                class="sytue-focus-ring rounded px-2 py-0.5 text-xs font-medium underline disabled:opacity-40"
                onClick={() => vistaPdf.hacer('deshacer')}
              >
                {t('action.undo')}
              </button>
            )}
            {!error && sinComentarios && aviso.endsWith(t('pdf.comments.hidden')) && (
              <button
                type="button"
                class="sytue-focus-ring rounded px-2 py-0.5 text-xs font-medium underline"
                onClick={() => setSinComentarios(false)}
              >
                {t('comments.show')}
              </button>
            )}
            {copia && (
              <a
                class="sytue-focus-ring rounded px-2 py-0.5 text-xs font-medium underline"
                href={ruta(`/pdf?path=${encodeURIComponent(copia)}`)}
              >
                {t('pdf.saved.open')}
              </a>
            )}
            {copia === dudosas.en && dudosas.cuantas && (
              <a
                class="sytue-focus-ring rounded px-2 py-0.5 text-xs font-medium underline"
                href={ruta(`/pdf?path=${encodeURIComponent(copia)}&repasar=1`)}
              >
                {`${t('pdf.ocr.review')} (${dudosas.cuantas})`}
              </a>
            )}
            <button
              type="button"
              class="sytue-focus-ring rounded px-2 py-0.5 text-xs underline"
              onClick={() => {
                setError('');
                setAviso('');
                setCopia('');
              }}
            >
              {t('pdf.dismiss')}
            </button>
          </span>
        </div>
      )}

      {peticion && (
        <div
          role="status"
          class="sytue-no-print bg-info-bg text-info-text flex flex-wrap items-center justify-between gap-3 px-4 py-2 text-sm"
        >
          <span class="min-w-0">
            {t('pdf.signatureRequest.banner', { name: quienFirma(peticion, 'received') })}
            {peticion.message && (
              <span class="text-text-muted block text-xs">{peticion.message}</span>
            )}
            {peticion.external && (
              <span class="block text-xs">
                {t('pdf.signatureRequest.externalNote', {
                  name: quienFirma(peticion, 'received'),
                })}
              </span>
            )}
          </span>
          <span class="flex flex-wrap items-center gap-2">
            {peticion.external && bloqueando && (
              <>
                <span class="text-xs">
                  {t('pdf.signatureRequest.blockConfirm', {
                    name: quienFirma(peticion, 'received'),
                  })}
                </span>
                <button
                  type="button"
                  class="sytue-focus-ring rounded px-2 py-1 text-xs font-medium underline"
                  onClick={() => {
                    const nombre = quienFirma(peticion, 'received');
                    void firmas
                      .bloquear(peticion.id)
                      .then(() => {
                        setPeticion(undefined);
                        setAviso(t('pdf.signatureRequest.blocked', { name: nombre }));
                      })
                      .catch((e: unknown) => setError(mensajeDeError(e, t, 'pdf.error.apply')))
                      .finally(() => setBloqueando(false));
                  }}
                >
                  {t('pdf.signatureRequest.block')}
                </button>
                <button
                  type="button"
                  class="sytue-focus-ring rounded px-2 py-1 text-xs underline"
                  onClick={() => setBloqueando(false)}
                >
                  {t('pdf.cancel')}
                </button>
              </>
            )}
            {peticion.external && !bloqueando && (
              <button
                type="button"
                class="sytue-focus-ring rounded px-2 py-1 text-xs underline"
                aria-expanded={false}
                onClick={() => setBloqueando(true)}
              >
                {t('pdf.signatureRequest.block')}
              </button>
            )}
            {sinEntregar && (
              <button
                type="button"
                class="sytue-focus-ring rounded px-2 py-1 text-xs underline"
                onClick={() => void entregar(peticion, sinEntregar)}
              >
                {t('pdf.signatureRequest.retry')}
              </button>
            )}
            <button
              type="button"
              class="sytue-focus-ring rounded px-2 py-1 text-xs underline"
              onClick={() =>
                void firmas
                  .rechazar(peticion.id)
                  .then(() => {
                    setPeticion(undefined);
                    setAviso(t('pdf.signatureRequest.declined'));
                  })
                  .catch((e: unknown) => setError(mensajeDeError(e, t, 'pdf.error.apply')))
              }
            >
              {t('pdf.signatureRequest.decline')}
            </button>
            <button
              type="button"
              class="bg-primary sytue-focus-ring rounded-control px-3 py-1 text-xs font-medium text-[var(--sytue-on-primary)]"
              onClick={() =>
                conLoEscrito(() => {
                  if (onFirmar) return onFirmar();
                  setCampoAFirmar(null);
                  setDialogo('firmar');
                })
              }
            >
              {t('pdf.signatureRequest.sign')}
            </button>
          </span>
        </div>
      )}

      {sinGuardar && (
        <div
          role="status"
          class="sytue-no-print bg-info-bg text-info-text flex flex-wrap items-center justify-between gap-3 px-4 py-2 text-sm"
        >
          <span>{t('pdf.fill.pending')}</span>
          <span class="flex items-center gap-2">
            <button
              type="button"
              disabled={trabajando}
              class="sytue-focus-ring rounded px-2 py-1 text-xs underline disabled:opacity-40"
              onClick={relleno.descartar}
            >
              {t('pdf.fill.discard')}
            </button>
            <button
              type="button"
              disabled={trabajando}
              class="bg-primary sytue-focus-ring rounded-control px-3 py-1 text-xs font-medium text-[var(--sytue-on-primary)] hover:bg-[var(--sytue-primary-hover)] disabled:opacity-40"
              onClick={() => void guardarRelleno()}
            >
              {t('pdf.fields.save')}
            </button>
          </span>
        </div>
      )}

      {(herramienta === 'campo' || camposNuevos.length > 0) && (
        <div
          role="status"
          class="sytue-no-print bg-bg-subtle text-text flex flex-wrap items-center justify-between gap-3 px-4 py-2 text-sm"
        >
          <span>
            {camposNuevos.length > 0
              ? t('pdf.field.pending', { count: camposNuevos.length })
              : t(
                  enPaginas.size > 0
                    ? dedo
                      ? 'pdf.field.hint.touch'
                      : 'pdf.field.hint'
                    : 'pdf.field.pending',
                  { count: 0 },
                )}
          </span>
          <span class="flex flex-wrap items-center gap-2">
            {enPaginas.size > 0 && (
              <button
                type="button"
                class="sytue-focus-ring rounded px-2 py-1 text-xs underline"
                onClick={() => setOrdenando(true)}
              >
                {t('pdf.field.order')}
              </button>
            )}
            <label class="flex items-center gap-1.5 text-xs">
              {t('pdf.field.type')}
              <select
                class="border-border bg-surface text-text sytue-focus-ring rounded-md border px-2 py-1 text-xs"
                value={tipoCampo}
                onChange={(e) => setTipoCampo(e.currentTarget.value as TipoCampoNuevo)}
              >
                {TIPOS_CAMPO.map((o) => (
                  <option key={o.valor} value={o.valor}>
                    {t(o.clave)}
                  </option>
                ))}
              </select>
            </label>
            <button
              type="button"
              disabled={camposNuevos.length === 0}
              class="sytue-focus-ring rounded px-2 py-1 text-xs underline disabled:opacity-40"
              onClick={() => setCamposNuevos([])}
            >
              {t('pdf.field.clear')}
            </button>
            <button
              type="button"
              disabled={trabajando || camposNuevos.length === 0}
              class="bg-primary sytue-focus-ring rounded-control px-3 py-1 text-xs font-medium text-[var(--sytue-on-primary)] hover:bg-[var(--sytue-primary-hover)] disabled:opacity-40"
              onClick={() => void crearCampos()}
            >
              {t('pdf.field.apply')}
            </button>
          </span>
        </div>
      )}

      {herramienta === 'imagen' && (
        <div
          role="status"
          class="sytue-no-print bg-bg-subtle text-text flex flex-wrap items-center justify-between gap-3 px-4 py-2 text-sm"
        >
          <span>{t('pdf.image.hint')}</span>
          <button
            type="button"
            disabled={trabajando}
            class="bg-primary sytue-focus-ring rounded-control px-3 py-1 text-xs font-medium text-[var(--sytue-on-primary)] hover:bg-[var(--sytue-primary-hover)] disabled:opacity-40"
            onClick={anadirImagenEnElCentro}
          >
            {t('insert.image')}…
          </button>
        </div>
      )}

      {herramienta === 'multimedia' && (
        <FranjaDeMultimedia edicion={medios} trabajando={trabajando} t={t} />
      )}

      {herramienta === 'objetos' && (
        <p
          role="status"
          class="sytue-no-print bg-bg-subtle text-text flex flex-wrap gap-x-3 px-4 py-2 text-sm"
        >
          <span>{t('pdf.objects.hint')}</span>
          {cuantasFormas >= TOPE_DE_FORMAS && (
            <span class="text-warning-text">
              {t('pdf.objects.many', { count: TOPE_DE_FORMAS })}
            </span>
          )}
        </p>
      )}

      {herramienta === 'bloque' && (
        <div
          role="status"
          class="sytue-no-print bg-bg-subtle text-text flex flex-wrap items-center justify-between gap-3 px-4 py-2 text-sm"
        >
          <span class="flex flex-wrap gap-x-3">
            <span>{t(dedo ? 'pdf.block.hint.touch' : 'pdf.block.hint')}</span>
            {sinTexto && <span class="text-warning-text">{t('pdf.edit.noText')}</span>}
          </span>
          <button
            type="button"
            disabled={trabajando}
            class="bg-primary sytue-focus-ring rounded-control px-3 py-1 text-xs font-medium text-[var(--sytue-on-primary)] hover:bg-[var(--sytue-primary-hover)] disabled:opacity-40"
            onClick={anadirTextoEnElCentro}
          >
            {t('pdf.block.new')}
          </button>
        </div>
      )}

      <FranjaDeCensura
        t={t}
        censura={censura}
        conHerramienta={herramienta === 'censura'}
        trabajando={trabajando}
      />

      <FranjaDeTintas tintas={vistaPdf.tintas} locale={locale} t={t} />

      <FranjaDeArticulos
        t={t}
        articulos={articulos}
        pagina={contenido.paginas[paginaActual - 1]}
        conHerramienta={herramienta === 'articulo'}
        onAplicar={aplicar}
        trabajando={trabajando}
      />

      {herramienta === 'calibrar' && (
        <Franja
          texto={t('pdf.measure.calibrateHint')}
          acciones={[{ rotulo: t('pdf.cancel'), icono: 'close', onClick: () => coger('mano') }]}
        />
      )}

      <MandosDeVista
        t={t}
        locale={locale}
        vista={vistaPdf}
        path={path}
        nombre={(descarga.nombre ?? path).replace(/^.*\//, '').replace(/\.pdf$/i, '')}
        clave={clave}
        contenido={contenido}
        svgs={svgsMostrados}
        paginaActual={paginaActual}
        zoom={zoom}
        ajuste={ajuste}
        onIrA={irAPagina}
        columna={columna}
        scrollRef={scrollRef}
        herramienta={herramienta}
        onHerramienta={coger}
        lectura={lectura}
        autor={autor}
        // Por lotes enteros: la cuadrícula pide las suyas de golpe, una a una.
        onPedir={(n) => void pedirLote(n - ((n - 1) % LOTE))}
        onAplicar={aplicar}
        trabajando={trabajando}
        onAviso={setAviso}
        onError={setError}
        onRestaurada={restaurada}
        sinGuardar={sinGuardar}
        onImprimir={(ns, ver, comoImagen, opciones) => void imprimir(ns, ver, comoImagen, opciones)}
        onBuscador={() => setPanel('buscar')}
      />

      {/* Con clave: sin ella, la franja de un aviso que sale encima se quedaba con este nodo, y
          el documento volvía a empezar desde arriba. */}
      <div key="documento" class="sytue-no-print flex min-h-0 flex-1">
        <div class={vistaPdf.soloLaHoja ? 'hidden' : 'contents'}>
          <PanelLateral
            t={t}
            panel={panel === 'repaso' && !repaso ? 'miniaturas' : panel}
            onPanel={setPanel}
            contenido={contenido}
            svgs={svgsMostrados}
            paginaActual={paginaActual}
            sitio={sitioQueSeVe}
            articulos={articulos}
            onIrA={(n, callado, altura) => {
              irAPagina(n, callado, altura);
              // En un móvil el panel tapa el documento: llevar a una página y
              // dejarlo abierto encima es enseñar la página que no se ve.
              setPanelAbierto(false);
            }}
            onCargarTexto={cargarTexto}
            vistaDeComentarios={vistaDeComentarios}
            onElegirComentario={(cual, conOtros) => {
              const a = contenido.anotaciones?.[cual];
              if (a) columna.aLaPagina({ pagina: a.pagina + 1, caja: a.rect, parte: 0 });
              setHerramienta('mano');
              elegirComentario(cual, conOtros || vistaPdf.varios);
            }}
            onEditarEnPagina={(con) => {
              setHerramienta(con);
              setPanelAbierto(false);
            }}
            accesibilidad={{
              acc: etiquetas,
              soloLectura: !puedeModificar(contenido.permisos),
              onReconocer: reconocer,
            }}
            repaso={repaso}
            onVerSitio={conImprenta ? senalar : undefined}
            onVerEnTintas={() => {
              setHerramienta('mano');
              columna.aLaPagina();
            }}
            onVerAccion={conAcciones ? senalar : undefined}
            onMarcar={(marcas) => {
              const [m] = marcas;
              if (m) columna.aLaPagina({ pagina: m.pagina + 1, caja: m.rect, parte: 0 });
              censura.marcar(marcas);
            }}
            onAnotar={(a) => void anotar(a)}
            onAplicar={aplicar}
            onComparado={setComparado}
            onGuardarAntes={guardarLoEscrito}
            trabajando={trabajando}
            path={path}
            clave={clave}
            autor={autor}
            abierto={panelAbierto}
            onCerrar={() => setPanelAbierto(false)}
            formulario={{
              relleno,
              onGuardar: () => void guardarRelleno(),
              onIrA: (c) => {
                irAPagina(c.pagina + 1);
                const s = [...(c.sitios ?? []), ...(c.ocultos ?? [])].find((x) =>
                  relleno.seVe(c, x),
                );
                columna.aLaPagina({ pagina: c.pagina + 1, caja: s?.rect, parte: 0 });
                setPanelAbierto(false);
                setHerramienta('mano');
                setEnfocar(s?.orden ?? null);
              },
              // En la bóveda firma otro diálogo, que aún no firma dentro de un campo.
              onFirmar: onFirmar ? undefined : firmarCampo,
              resaltar,
              onResaltar: setResaltar,
            }}
          />
        </div>

        <VistaDividida ventanas={ventanas} enColumna={columna.puesta} t={t}>
          {(v) => {
            // En la que no es la activa se ve lo mismo, sin lo que se está haciendo.
            const activa = v === ventanas.activa;
            const altoVentana =
              ventanas.division === 'cuatro' || ventanas.division === 'altos'
                ? window.innerHeight / 2
                : window.innerHeight;
            const puesta = lasPuestas(
              v,
              contenido.paginas,
              ventanas.division === 'cuatro' ? 1 : 2,
              altoVentana,
            );
            return (
              <VentanaDeHojas
                ventana={v}
                vista={vistaPdf}
                contenido={contenido}
                svgs={svgsMostrados}
                enColumna={columna.puesta}
                herramienta={activa || herramienta === 'ampliar' ? herramienta : 'mano'}
                onVer={pedirAlrededor}
                onZoom={cambiarZoom}
                onPulsar={guardarCasilla}
                // Pulsar fuera de los comentarios elegidos los suelta.
                onSoltar={(e) => {
                  const en = e.target as Element;
                  if (en.closest('[data-se-elige],[data-opciones-en-pagina]')) return;
                  // Con el dedo hay que desplazar el documento para llegar al siguiente.
                  if (vistaPdf.varios) return;
                  soltarComentarios();
                  soltarCampos();
                  imagenes.elegir(null);
                  medios.elegir(null);
                  objetos.elegir(null);
                  textosDePagina.soltar();
                }}
                t={t}
              >
                {columna.puesta ? (
                  <Refluido
                    t={t}
                    vista={vistaPdf}
                    columna={columna}
                    contenido={contenido}
                    svgs={svgsMostrados}
                    onDibujar={(n) => void pedirLote(n, n)}
                    onPagina={alLeer}
                    onIrA={irAPagina}
                    onReconocer={reconocer}
                  />
                ) : (
                  <div
                    // Las hojas del documento: lo que dibujan sobre ellas es contenido, no cromo.
                    data-sin-tactil
                    class={`grid w-max min-w-full justify-center gap-6 ${
                      v.dosPaginas
                        ? // Cada una junto a la otra, midan lo que midan.
                          'grid-cols-2 items-start [&>*:nth-child(even)]:justify-self-start [&>*:nth-child(odd)]:justify-self-end'
                        : 'grid-cols-1 items-center'
                    }`}
                  >
                    {contenido.paginas.map((p) => (
                      <Hoja
                        key={p.numero}
                        pagina={p}
                        svg={puesta(p.numero) ? svgsMostrados[p.numero] : undefined}
                        ventana={v.id}
                        zoom={v.zoom}
                        herramienta={activa ? enLasHojas : 'mano'}
                        color={color}
                        grosor={grosor}
                        escala={escalaEfectivaDePagina(p, escalasPorPagina, escalaGlobal)}
                        escalaEn={(puntoPdf) =>
                          escalaEfectivaDePagina(p, escalasPorPagina, escalaGlobal, puntoPdf)
                        }
                        locale={locale}
                        onCalibrar={(distPt) => setCalibracion({ pagina: p.numero, distPt })}
                        altura={altura}
                        onAltura={setAltura}
                        anotaciones={anotacionesPorPagina.get(p.numero - 1) ?? SIN_ANOTACIONES}
                        comentarios={activa ? comentariosElegidos : NINGUNO}
                        onElegirComentario={
                          puedeAnotar(contenido.permisos) ? elegirComentario : undefined
                        }
                        onCambiarComentarios={cambiarComentarios}
                        onBorrarComentarios={(cuales) => void borrarComentarios(cuales)}
                        trabajando={trabajando}
                        censura={censura}
                        campos={camposNuevosPorPagina.get(p.numero - 1) ?? SIN_RECTS}
                        rellenables={(enLasHojas === 'mano' ? alRellenar : enPaginas).get(
                          p.numero - 1,
                        )}
                        formulario={{
                          relleno,
                          resaltar,
                          apagado: !seRellena,
                          enfocar: activa ? enfocar : null,
                          onEnfocado: soltarEnfocar,
                          onFirmar: onFirmar || trabajando ? undefined : firmarCampo,
                          onPedir: hacer,
                        }}
                        // Los de un XFA dinámico salen de su plantilla: no están en el PDF.
                        edicionDeCampos={
                          contenido.xfa === 'dinamico'
                            ? undefined
                            : {
                                todos: contenido.campos ?? [],
                                total: contenido.total,
                                elegidos: camposElegidos,
                                onElegir: setCamposElegidos,
                                onCambiar: cambiarCampo,
                                onDuplicar: duplicarCampos,
                                onRepetir: setRepitiendo,
                                locale,
                              }
                        }
                        imagenes={imagenes}
                        objetos={objetos}
                        onImagen={(rect) => anadirImagen(p.numero - 1, rect)}
                        textos={textosDePagina}
                        enlaces={enlacesPorPagina.get(p.numero - 1) ?? SIN_ENLACES}
                        direcciones={direccionesPorPagina.get(p.numero - 1) ?? SIN_DIRECCIONES}
                        multimedia={multimediaPorPagina.get(p.numero - 1) ?? SIN_MULTIMEDIA}
                        sacarMultimedia={(id) => fuente.multimedia(id, clave || undefined)}
                        medios={medios}
                        etiquetas={activa && panel === 'accesibilidad' ? etiquetas : undefined}
                        onElegirEtiqueta={(id) => {
                          etiquetas.elegir(id, false);
                          // En un móvil lo que se le cambia está en el panel.
                          setPanelAbierto(true);
                        }}
                        onEnlace={(rect) => void enlazar({ pagina: p.numero - 1, rect })}
                        onCambiarEnlace={(cual) => void enlazar({ cual })}
                        onIrA={irAPagina}
                        onAnotar={(a) => void comentar(a)}
                        onGoma={borrarTrazos}
                        articulos={articulos}
                        onCampo={(rect) => void marcarCampo(p.numero - 1, rect)}
                        onRecorte={(n, r) => void recortar(n, r)}
                        onAdjunto={adjuntarEnPagina}
                        t={t}
                      />
                    ))}
                  </div>
                )}
              </VentanaDeHojas>
            );
          }}
        </VistaDividida>
      </div>

      {censura.dialogo}
      <IrALaEtiqueta etiquetas={etiquetas} ventana={scrollRef} />
      <input
        ref={entradaAdjunto}
        type="file"
        hidden
        tabIndex={-1}
        data-adjuntar-en-pagina
        onChange={(e) => {
          const f = (e.target as HTMLInputElement).files?.[0];
          (e.target as HTMLInputElement).value = ''; // volver a elegir el MISMO fichero
          if (f) adjuntarElegido(f);
        }}
      />
      <input
        ref={entradaImagen}
        type="file"
        accept={TIPOS_DE_IMAGEN}
        hidden
        tabIndex={-1}
        data-anadir-imagen
        onChange={(e) => {
          const f = e.currentTarget.files?.[0];
          e.currentTarget.value = ''; // volver a elegir el MISMO fichero
          const donde = imagenDonde.current;
          if (f && donde) void imagenes.poner(donde.pagina, donde.rect, f);
        }}
      />
      {calibracion && (
        <CalibrarEscala
          t={t}
          locale={locale}
          distPt={calibracion.distPt}
          totalPaginas={contenido.total}
          trabajando={trabajando}
          onAplicar={aplicarCalibracion}
          onCerrar={() => setCalibracion(null)}
        />
      )}
      {ordenando && (
        <OrdenDeCampos
          t={t}
          enPaginas={enPaginas}
          total={contenido.total}
          paginaActual={paginaActual}
          onAplicar={aplicar}
          onCerrar={() => setOrdenando(false)}
          trabajando={trabajando}
        />
      )}
      {repitiendo && (
        <RepetirCampos
          t={t}
          campos={repitiendo}
          total={contenido.total}
          onAplicar={aplicar}
          onCerrar={() => setRepitiendo(null)}
          trabajando={trabajando}
        />
      )}
      <Dialogos
        dialogo={dialogo}
        onCerrar={() => {
          setDialogo(null);
          setCampoAFirmar(null);
        }}
        campoAFirmar={dialogo === 'firmar' ? campoAFirmar : null}
        onRepasar={
          puedeModificar(contenido.permisos)
            ? () => {
                setDialogo(null);
                setConRepaso(true);
                setPanel('repaso');
                setPanelAbierto(true);
              }
            : undefined
        }
        onImprenta={verImprenta}
        onAcciones={verAcciones}
        t={t}
        contenido={contenido}
        path={path}
        clave={clave}
        onAplicar={aplicar}
        trabajando={trabajando}
        svgs={svgsMostrados}
        locale={locale}
        onRestaurada={(v) => void restaurada(v)}
        paginaActual={paginaActual}
        onComparado={(c) => {
          setDialogo(null);
          setComparado(c);
        }}
      />
      {comparado && (
        <VistaComparada
          comparado={comparado}
          ruta={path}
          contenido={contenido}
          dibujar={dibujarSueltas}
          onSalir={() => setComparado(null)}
          locale={locale}
          t={t}
        />
      )}

      {paraImprimir && <HojasParaImprimir hojas={paraImprimir} />}

      {/* Lo que usan las anotaciones para pedir su texto: sin esto montado,
          `preguntarEnEditor` se cae al diálogo del navegador. */}
      <DialogosDelEditor />

      <ShortcutsModal
        open={atajosAbiertos}
        title={t('pdf.shortcuts.title')}
        groups={gruposDeAtajos(t)}
        onClose={() => setAtajosAbiertos(false)}
      />
    </div>
  );
  // Los paneles y los diálogos piden a la misma fuente que el estudio (`fuente.ts`).
  return (
    <FuenteContext.Provider value={fuente}>
      <VistaContext.Provider value={vistaPdf}>
        <RotulosContext.Provider value={rotulos}>{vista}</RotulosContext.Provider>
      </VistaContext.Provider>
    </FuenteContext.Provider>
  );
}

/* ------------------------------------------------------------------------ */

/**
 * El documento en papel: una hoja por página, cada una en su folio.
 *
 * En pantalla no existe (`hidden`) y en la hoja de impresión de la suite es lo único
 * que queda: la cinta, el panel y las franjas llevan `sytue-no-print`. Cada hoja ocupa
 * el ancho del folio sin pasarse de su alto —en papel, `100dvh` es el alto del folio—,
 * con la proporción de su página, así que una apaisada no se parte en dos.
 *
 * `@page` sin margen: el documento ya trae los suyos, y con margen el navegador añade
 * además la URL y la fecha en las esquinas, que no son del documento.
 *
 * Va colgado directamente de `<body>` y no dentro de la app: el marco de la suite mide
 * `100dvh` con `overflow: hidden`, y en papel eso recorta todo lo que pase del primer
 * folio —de veinte hojas salía una—. Por eso, al imprimir, lo demás del `<body>` se
 * apaga entero.
 *
 * Los recursos de cada SVG (`clipPath`, patrones…) llevan identificadores del motor que
 * son los mismos que los de la copia de pantalla. Un `url(#…)` va al PRIMERO del
 * documento, que es el de pantalla, apagado en papel: con un prefijo propio la hoja usa
 * los suyos.
 */
function HojasParaImprimir({ hojas }: { hojas: HojaImpresa[] }) {
  return createPortal(
    <div class="sytue-solo-print hidden" data-impresion aria-hidden="true">
      <style>
        {
          '@page { margin: 0; } @media print { body > :not([data-impresion]) { display: none !important; } }'
        }
      </style>
      {hojas.map(({ pagina, svg }) => (
        <div
          key={pagina.numero}
          data-hoja-impresa={pagina.numero}
          class="mx-auto break-inside-avoid break-after-page overflow-hidden bg-white [&>svg]:h-full [&>svg]:w-full"
          style={{
            ...PIXEL_EN_PAPEL,
            width: `min(100%, calc(100dvh * ${pagina.ancho / pagina.alto}))`,
            aspectRatio: `${pagina.ancho} / ${pagina.alto}`,
          }}
          // eslint-disable-next-line react/no-danger
          dangerouslySetInnerHTML={{ __html: conIdsDe('papel', svg) }}
        />
      ))}
    </div>,
    document.body,
  );
}

const TIPOS_CAMPO: { valor: TipoCampoNuevo; clave: DocsKey }[] = [
  { valor: 'texto', clave: 'pdf.field.kind.text' },
  { valor: 'numero', clave: 'valid.kind.number' },
  { valor: 'fecha', clave: 'valid.kind.date' },
  { valor: 'casilla', clave: 'pdf.field.kind.check' },
  { valor: 'opcion', clave: 'pdf.field.kind.radio' },
  { valor: 'desplegable', clave: 'pdf.field.kind.select' },
  { valor: 'lista', clave: 'valid.kind.list' },
  { valor: 'boton', clave: 'pdf.field.kind.button' },
  { valor: 'imagen', clave: 'slides.box.image' },
  { valor: 'firma', clave: 'pdf.field.kind.signature' },
  { valor: 'codigo', clave: 'pdf.field.kind.code' },
];

/** Lo que se pregunta al marcar un campo, además de su nombre. */
const PREGUNTAS: Partial<Record<TipoCampoNuevo, DocsKey>> = {
  desplegable: 'pdf.field.choices.ask',
  lista: 'pdf.field.choices.ask',
  opcion: 'pdf.field.value',
  boton: 'pdf.field.caption',
  codigo: 'pdf.code.ask',
};

interface CampoMarcado {
  pagina: number;
  rect: [number, number, number, number];
  tipo: TipoCampoNuevo;
  /** Lo que escribió quien lo marcó; vacío = se numera al crearlo. */
  nombre: string;
  /** Las de una lista o un desplegable. */
  opciones?: string[];
  /** Lo que vale un botón de opción; vacío, su número en el grupo. */
  opcion?: string;
  /** El texto de un botón o de un código. */
  valor?: string;
}

/** Una página: el documento dibujado y, encima, la capa donde se anota. */
export function Hoja({
  pagina,
  svg,
  ventana,
  zoom,
  herramienta,
  color,
  grosor,
  anotaciones,
  escala,
  escalaEn,
  locale = 'es',
  onCalibrar,
  altura,
  onAltura,
  censura,
  campos,
  rellenables,
  formulario,
  edicionDeCampos,
  imagenes,
  objetos,
  onImagen,
  textos,
  enlaces,
  direcciones,
  multimedia,
  medios,
  sacarMultimedia,
  etiquetas,
  onElegirEtiqueta,
  onEnlace,
  onCambiarEnlace,
  comentarios,
  onElegirComentario,
  onCambiarComentarios,
  onBorrarComentarios,
  trabajando,
  onIrA,
  onAnotar,
  onGoma,
  articulos,
  onCampo,
  onRecorte,
  onAdjunto,
  t,
}: {
  pagina: Pagina;
  svg: string | undefined;
  /** Con la vista dividida, la misma página puede estar en varias. */
  ventana: number;
  zoom: number;
  herramienta: Herramienta;
  color: string;
  grosor: number;
  /** La del plano que se mide, 1:escala. */
  escala: number;
  /** Escala 1:N en un punto concreto de la página (en coordenadas PDF, respetando `/VP`). */
  escalaEn?: ((puntoPdf?: readonly [number, number]) => number) | undefined;
  /** Idioma activo para formateo decimal de mediciones. */
  locale?: string;
  /** Se llama al soltar un segmento de calibración con su longitud en puntos PDF. */
  onCalibrar?: ((distPt: number) => void) | undefined;
  /** La del próximo volumen, como se escribe. */
  altura: string;
  onAltura: (a: string) => void;
  anotaciones: ComentarioDePagina[];
  /** Los elegidos, que pueden ser de otra página. */
  comentarios: readonly number[];
  /** Sin él, el documento no se deja comentar y no se eligen. */
  onElegirComentario: ((cual: number | null, conOtros?: boolean) => void) | undefined;
  onCambiarComentarios: (cambios: ({ indice: number } & CambioDeComentario)[]) => Promise<boolean>;
  onBorrarComentarios: (cuales: readonly number[]) => void;
  trabajando: boolean;
  censura: EnCensura;
  articulos: EnArticulos;
  campos: [number, number, number, number][];
  /** Los campos del formulario que hay en esta página, y cómo va lo escrito en ellos. */
  rellenables?: readonly CampoEnSitio[] | undefined;
  formulario?:
    | {
        relleno: Relleno;
        resaltar: boolean;
        apagado: boolean;
        enfocar: number | null;
        onEnfocado: () => void;
        onFirmar?: ((c: Campo) => void) | undefined;
        onPedir: (que: AccionConNombre) => void;
      }
    | undefined;
  /** Sin ella, los campos que hay no se pueden cambiar. */
  edicionDeCampos?: EdicionDeCampos | undefined;
  /** Las del documento, con su herramienta puesta. */
  imagenes: Objetos;
  objetos: Objetos;
  /** Añadir una en esa caja, en puntos del PDF. */
  onImagen: (rect: [number, number, number, number]) => void;
  textos: Textos;
  /** Con su número en `contenido.enlaces`, que es como se le pide al motor cambiarlo. */
  enlaces: (Enlace & { cual: number })[];
  direcciones: Enlace[];
  multimedia: Multimedia[];
  /** Ponerlos, moverlos y quitarlos, con su herramienta. */
  medios: EdicionDeMultimedia;
  sacarMultimedia: SacarMultimedia;
  /** Con su panel puesto, las de accesibilidad. */
  etiquetas?: Accesibilidad | undefined;
  onElegirEtiqueta?: ((id: string) => void) | undefined;
  onEnlace: (rect: [number, number, number, number]) => void;
  onCambiarEnlace: (cual: number) => void;
  onIrA: (n: number) => void;
  onAnotar: (a: AnotacionNueva[]) => void;
  onGoma: (p: ReturnType<typeof pasada>) => void;
  onCampo: (rect: [number, number, number, number]) => void;
  onRecorte: (pagina: number, rect: [number, number, number, number]) => void;
  /** Adjuntar un fichero donde se pulsó: la página (desde 1) y la esquina, en puntos. */
  onAdjunto?: ((pagina: number, x: number, y: number) => void) | undefined;
  t: ReturnType<typeof docsT>;
}) {
  const nombre = useNombreDePagina();
  const rotulos = useContext(RotulosContext);
  const hojaRef = useRef<HTMLDivElement>(null);
  const conSusIds = useMemo(
    () => (svg && ventana ? conIdsDe(`ventana${ventana}`, svg) : (svg ?? '')),
    [svg, ventana],
  );
  const [trazo, setTrazo] = useState<[number, number][]>([]);
  const [arrastre, setArrastre] = useState<{
    x0: number;
    y0: number;
    x1: number;
    y1: number;
  } | null>(null);
  const dibujandoRef = useRef(false);
  /** Había un comentario elegido al pulsar. */
  const soltabaRef = useRef(false);
  const vista = useVista();

  const ancho = pagina.ancho * zoom;
  const alto = pagina.alto * zoom;

  const esTrazo = herramienta === 'lapiz' || herramienta === 'goma';
  const escalaEnPuntoSvg = (pt?: Punto): number =>
    escalaEn ? escalaEn(pt ? aPDF(pagina, pt[0], pt[1]) : undefined) : escala;

  /** Coordenadas del ratón → coordenadas del SVG de la página. Lo que no es a mano alzada cae
   * en las guías y en la cuadrícula. */
  const enSVG = (ev: PointerEvent): [number, number] => {
    const caja = hojaRef.current?.getBoundingClientRect();
    if (!caja) return [0, 0];
    const [x, y] = [(ev.clientX - caja.left) / zoom, (ev.clientY - caja.top) / zoom];
    const [dx, dy] = (!esTrazo && vista?.iman(pagina.numero, zoom, [[x, y]])) || [0, 0];
    return [x + dx, y + dy];
  };

  const esLinea = vaPorLinea(herramienta);
  const marcaTexto = MARCA_DE_TEXTO[herramienta] !== undefined;
  const porPuntos = vaPorPuntos(herramienta);
  // Las esquinas pulsadas de lo que se dibuja por puntos, en el SVG de la página, y con qué
  // herramienta: al cambiarla se empieza de nuevo. No con un efecto, que llega después de
  // pintar y se llevaba la primera esquina de quien pulsa deprisa.
  const [dibujo, setDibujo] = useState<{ de: Herramienta; puntos: Punto[] }>({
    de: herramienta,
    puntos: [],
  });
  const puntos = dibujo.de === herramienta ? dibujo.puntos : [];
  const setPuntos = (p: Punto[]) => setDibujo({ de: herramienta, puntos: p });
  const campoAlturaRef = useRef<HTMLInputElement>(null);
  /** Acaba el dibujo. Dice que no si a la figura le falta algo por escribir. */
  const terminar = (hechos: Punto[]): boolean => {
    const vale = bastan(herramienta, hechos);
    if (vale && herramienta === 'volumen' && !alturaDe(altura)) {
      // La base ya está: falta escribir la altura.
      setPuntos(hechos);
      campoAlturaRef.current?.focus();
      return false;
    }
    setPuntos([]);
    if (!vale) return true;
    onAnotar([
      {
        pagina: pagina.numero - 1,
        tipo: herramienta,
        puntos: hechos.map(([x, y]) => aPDF(pagina, x, y)),
        color: colorARGB(color),
        opacidad: 1,
        grosor,
        ...(mide(herramienta)
          ? { escala: escalaEnPuntoSvg(hechos[0]), decimal: separadorDecimal(locale) }
          : {}),
        ...(herramienta === 'volumen' ? { altura: alturaDe(altura) } : {}),
      },
    ]);
    return true;
  };
  // Las herramientas de texto NO dibujan: marcan lo SELECCIONADO, y para
  // seleccionar hay que llegar al texto, que está debajo de esta capa. Con la
  // capa interceptando el puntero el arrastre no seleccionaba nada y resaltar,
  // subrayar y tachar no hacían absolutamente nada.
  const capaInteractiva = herramienta !== 'mano' && !marcaTexto;

  // RECHAZO DE LA PALMA. Es LA diferencia entre poder anotar un PDF con lápiz en
  // un iPad y no poder: al escribir, la mano descansa sobre la pantalla y genera
  // un puntero `touch` que dibuja una raya atravesando la página. Ningún visor
  // serio deja que eso pase.
  //
  // La regla: en cuanto se ha visto un lápiz, el dedo deja de dibujar. No se
  // mira solo el evento en curso porque la palma suele tocar ANTES que la punta
  // —se apoya la mano y luego se escribe—, así que hace falta recordarlo. El
  // dedo sigue sirviendo para desplazar y para hacer zoom, que es lo que se
  // espera de él cuando hay un lápiz en la mano.
  const huboLapizRef = useRef(false);

  /**
   * Presiones del trazo en curso (0..1). Se acumulan aparte de los puntos
   * porque el grosor de una anotación /Ink es UNO para todo el trazo: la
   * especificación pone el ancho en /BS /W, no por vértice.
   *
   * ponytail: presión media por trazo, no por punto. Se nota al apretar —que es
   * lo que se espera de un lápiz— sin partir el trazo en segmentos. Si hace
   * falta el trazo que engorda y adelgaza DENTRO de una línea, hay que emitir la
   * apariencia como relleno y no como polilínea, y eso es otra pieza.
   */
  const presionesRef = useRef<number[]>([]);

  /** Si este puntero debe dibujar. El ratón siempre; el dedo solo sin lápiz. */
  const puedeDibujar = (ev: PointerEvent): boolean => {
    if (ev.pointerType === 'pen') {
      huboLapizRef.current = true;
      return true;
    }
    return !(ev.pointerType === 'touch' && huboLapizRef.current);
  };

  const onDown = (ev: PointerEvent) => {
    if (!capaInteractiva || !puedeDibujar(ev)) return;
    if (porPuntos) {
      const q = pulsar(herramienta, puntos, enSVG(ev), 4 / zoom);
      if (!q.fin) setPuntos(q.puntos);
      // El navegador llevaría detrás el foco a la página, y es de la altura que se pide.
      else if (!terminar(q.puntos)) ev.preventDefault();
      return;
    }
    if (!gesto.iniciarArrastre(ev, null)) return;
    dibujandoRef.current = true;
    soltabaRef.current = comentarios.length > 0;
    if (soltabaRef.current) onElegirComentario?.(null); // el gesto no sube hasta quien lo suelta
    const [x, y] = enSVG(ev);
    presionesRef.current = [];
    if (esTrazo) {
      anotarPresion(ev);
      setTrazo([[x, y]]);
    } else setArrastre({ x0: x, y0: y, x1: x, y1: y });
  };

  const onMove = (ev: PointerEvent) => {
    if (!dibujandoRef.current || !puedeDibujar(ev)) return;
    if (!esTrazo) {
      const [x, y] = enSVG(ev);
      setArrastre((a) => (a ? { ...a, x1: x, y1: y } : a));
      return;
    }
    // Un lápiz muestrea muy por encima de la frecuencia de refresco, y el
    // navegador ENTREGA UN SOLO `pointermove` con los intermedios guardados.
    // Sin pedirlos, un trazo rápido sale como una poligonal de cuatro tramos en
    // vez de una curva. `getCoalescedEvents` no existe en todos los motores, de
    // ahí la comprobación.
    const puntos = typeof ev.getCoalescedEvents === 'function' ? ev.getCoalescedEvents() : [ev];
    const usados = puntos.length > 0 ? puntos : [ev];
    usados.forEach(anotarPresion);
    setTrazo((p) => [...p, ...usados.map(enSVG)]);
  };

  /**
   * Guarda la presión SOLO del lápiz. Un ratón y un dedo declaran 0,5 fijo —lo
   * manda la especificación de eventos de puntero para un dispositivo sin
   * sensor—, así que promediarlos con las de un lápiz haría que el grosor
   * cambiase según con qué se hubiera empezado el trazo.
   */
  const anotarPresion = (ev: { pointerType?: string; pressure?: number }): void => {
    if (ev.pointerType !== 'pen') return;
    const p = ev.pressure ?? 0;
    if (p > 0) presionesRef.current.push(p);
  };

  /**
   * Grosor del trazo que se acaba de soltar. Con lápiz, la presión media mueve
   * el grosor elegido entre la mitad y el doble; sin lápiz, se respeta tal cual.
   *
   * El 0,5 de referencia es la presión «normal» de la especificación: apretar
   * por encima engorda, rozar adelgaza, y quien no aprieta nada obtiene
   * exactamente el grosor que eligió en la barra.
   */
  const grosorDelTrazo = (): number => {
    const n = presionesRef.current.length;
    if (n === 0) return grosor;
    const media = presionesRef.current.reduce((a, b) => a + b, 0) / n;
    const factor = Math.min(2, Math.max(0.5, media / 0.5));
    return Math.round(grosor * factor * 10) / 10;
  };

  /**
   * La zona por censurar que se ha tocado. Su diálogo se abre con el clic y no al soltar: con el
   * dedo, el clic viene después, caería en el fondo del diálogo y lo cerraría.
   */
  const censuraTocadaRef = useRef(-1);

  const onUp = (puntero: string) => {
    if (!dibujandoRef.current) return;
    dibujandoRef.current = false;
    const rgb = colorARGB(color);

    if (herramienta === 'goma') {
      if (trazo.length > 0) onGoma(pasada(pagina, trazo, grosor));
    } else if (esTrazo && trazo.length > 1) {
      const puntos = trazo.map(([x, y]) => aPDF(pagina, x, y));
      onAnotar([
        {
          pagina: pagina.numero - 1,
          tipo: 'tinta',
          trazos: [puntos],
          color: rgb,
          opacidad: 1,
          grosor: grosorDelTrazo(),
        },
      ]);
    } else if (arrastre && esMarca(herramienta)) {
      // Con un comentario elegido, un clic fuera solo lo suelta.
      const { x0, y0, x1, y1 } = arrastre;
      if (!soltabaRef.current || Math.hypot(x1 - x0, y1 - y0) > 4 / zoom) {
        const sitio = sitioDeMarca(herramienta, arrastre, vista?.medidasDeMarca.current ?? {});
        onAnotar([anotacionDeMarca(pagina, herramienta, sitio, rgb, grosor)]);
      }
    } else if (arrastre) {
      const [ax, ay] = aPDF(pagina, arrastre.x0, arrastre.y0);
      const [bx, by] = aPDF(pagina, arrastre.x1, arrastre.y1);
      const rect: [number, number, number, number] = [
        Math.min(ax, bx),
        Math.min(ay, by),
        Math.max(ax, bx),
        Math.max(ay, by),
      ];
      // La línea se decide ANTES que la caja: una línea en diagonal también
      // tiene ancho y alto, y mirando primero el tamaño de la caja las tres
      // herramientas de línea acababan dibujando un rectángulo — que además no
      // es lo que la previsualización enseñaba mientras se arrastraba.
      const largo = Math.hypot(bx - ax, by - ay);
      if (esLinea) {
        // Un clic sin arrastrar no es una línea: sin este mínimo, rozar la
        // página dejaba una anotación de longitud cero imposible de ver y de
        // quitar salvo desde el panel de comentarios.
        if (herramienta === 'calibrar') {
          if (largo >= 2) onCalibrar?.(largo);
        } else if (largo >= 2 && herramienta === 'llamada') {
          // De lo que señala a donde va su texto.
          void preguntarEnEditor({ mensaje: t('pdf.prompt.text') }).then((texto) => {
            if (!texto?.trim()) return;
            onAnotar([
              {
                pagina: pagina.numero - 1,
                tipo: 'llamada',
                puntos: [
                  [ax, ay],
                  [bx, by],
                ],
                color: rgb,
                opacidad: 1,
                grosor: 1,
                texto,
                tamano: 11,
              },
            ]);
          });
        } else if (largo >= 2) {
          onAnotar([
            {
              pagina: pagina.numero - 1,
              tipo: herramienta,
              puntos: [
                [ax, ay],
                [bx, by],
              ],
              color: rgb,
              opacidad: 1,
              grosor,
              // La medida la escribe el motor, a la escala del plano en el punto de inicio.
              ...(mide(herramienta)
                ? {
                    escala: escalaEnPuntoSvg([arrastre.x0, arrastre.y0]),
                    decimal: separadorDecimal(locale),
                  }
                : {}),
            },
          ]);
        }
      } else if (herramienta === 'adjunto') {
        // Un clic basta: el clip va con su esquina de arriba a la izquierda donde
        // se pulsó, como en Foxit.
        onAdjunto?.(pagina.numero, ax, ay);
      } else if (herramienta === 'enlace') {
        if (rect[2] - rect[0] > 2 && rect[3] - rect[1] > 2) onEnlace(rect);
      } else if (herramienta === 'multimedia') {
        if (rect[2] - rect[0] > 2 && rect[3] - rect[1] > 2) medios.poner(pagina.numero - 1, rect);
      } else if (herramienta === 'articulo') {
        if (rect[2] - rect[0] > 2 && rect[3] - rect[1] > 2)
          articulos.poner({ pagina: pagina.numero - 1, rect });
      } else if (herramienta === 'censura') {
        // Un toque sobre una es para cambiarla.
        const quieto = Math.hypot(arrastre.x1 - arrastre.x0, arrastre.y1 - arrastre.y0) * zoom < 6;
        const cual = quieto
          ? zonaEn(censura.zonas, pagina, [arrastre.x0, arrastre.y0], margenDe(puntero, zoom))
          : -1;
        if (cual >= 0) censuraTocadaRef.current = cual;
        else if (rect[2] - rect[0] > 2 && rect[3] - rect[1] > 2)
          censura.marcar([{ pagina: pagina.numero - 1, rect }]);
      } else if (herramienta === 'campo') {
        if (rect[2] - rect[0] > 2 && rect[3] - rect[1] > 2) onCampo(rect);
      } else if (herramienta === 'imagen') {
        if (rect[2] - rect[0] > 2 && rect[3] - rect[1] > 2) onImagen(rect);
      } else if (herramienta === 'bloque') {
        // Un clic no dice cuánto ocupa: el texto llega hasta donde haga falta. Se suelta lo
        // elegido aquí y no al pulsar, que con el dedo puede ser desplazar el documento.
        // Con poco zoom, tocar unos píxeles por debajo de un renglón fino lo elige en vez de abrir otro.
        const [x, y] = [Math.min(arrastre.x0, arrastre.x1), Math.min(arrastre.y0, arrastre.y1)];
        const ancho = Math.abs(arrastre.x1 - arrastre.x0);
        const clic = ancho * zoom < 12;
        if (clic && !textos.borrador && !textos.viejos) {
          const suyo = textoCercano(
            textos.de(pagina.numero - 1) ?? [],
            pagina,
            [arrastre.x0, arrastre.y0],
            zoom,
            puntero,
          );
          if (suyo) {
            textos.elegir({ pagina: pagina.numero - 1, ids: [suyo.id] });
            setTrazo([]);
            setArrastre(null);
            return;
          }
        }
        textos.nuevo(pagina, clic ? { x, y, ancho: 0, alto: 0 } : { x, y, ancho, alto: 0 });
      } else if (herramienta === 'recorte') {
        if (rect[2] - rect[0] > 2 && rect[3] - rect[1] > 2) onRecorte(pagina.numero, rect);
      } else if (rect[2] - rect[0] > 2 && rect[3] - rect[1] > 2) {
        void anotacionDeCaja(herramienta, pagina.numero - 1, rect, rgb, grosor, t, vista).then(
          onAnotar,
        );
      }
    }
    setTrazo([]);
    setArrastre(null);
  };

  const gesto = usePointerDrag<null>({
    onMove: (_, e) => onMove(e),
    onEnd: (_, e) => onUp(e.pointerType),
    onCancel: () => {
      dibujandoRef.current = false;
      presionesRef.current = [];
      setTrazo([]);
      setArrastre(null);
    },
  });

  /** Marcar lo SELECCIONADO. */
  const marcarSeleccion = (ev: Event) => {
    const sel = window.getSelection();
    const caja = hojaRef.current?.getBoundingClientRect();
    const tipo = MARCA_DE_TEXTO[herramienta];
    if (!sel || !caja || !tipo) return;
    const base = {
      pagina: pagina.numero - 1,
      tipo,
      color: colorARGB(color),
      opacidad: herramienta === 'resaltar' ? 0.4 : 1,
      grosor,
    };
    if (herramienta === 'insertar') {
      if (!(ev instanceof MouseEvent)) return;
      const [x, y] = huecoDeTexto(ev.clientX, ev.clientY);
      const donde = aPDF(pagina, (x - caja.left) / zoom, (y - caja.top) / zoom);
      sel.removeAllRanges();
      void preguntarEnEditor({ mensaje: t('pdf.prompt.insertText') }).then((texto) => {
        if (texto?.trim()) onAnotar([{ ...base, puntos: [donde], texto }]);
      });
      return;
    }
    if (sel.isCollapsed) return;
    const cuadros = cuadrosDeSeleccion(sel, hojaRef.current!).map(([x0, y0, x1, y1]): Cuadro => {
      const [ax, ay] = aPDF(pagina, (x0 - caja.left) / zoom, (y0 - caja.top) / zoom);
      const [bx, by] = aPDF(pagina, (x1 - caja.left) / zoom, (y1 - caja.top) / zoom);
      return [Math.min(ax, bx), Math.min(ay, by), Math.max(ax, bx), Math.max(ay, by)];
    });
    if (cuadros.length === 0) return;
    if (herramienta === 'reemplazar') {
      void preguntarEnEditor({ mensaje: t('pdf.prompt.replaceText') }).then((texto) => {
        sel.removeAllRanges();
        if (texto?.trim()) onAnotar([{ ...base, cuadros, texto }]);
      });
      return;
    }
    onAnotar([{ ...base, cuadros }]);
    sel.removeAllRanges();
  };

  // La marca de texto se engancha con listeners nativos y no con props de JSX
  // por dos motivos, y el segundo es el que importa: `keyup` cubre la selección
  // CON TECLADO (mayúsculas + flechas), que es la única forma de resaltar sin
  // ratón. Con solo `onMouseUp` la herramienta no existiría para quien navega
  // con el teclado.
  const marcarSeleccionRef = useRef(marcarSeleccion);
  marcarSeleccionRef.current = marcarSeleccion;
  useEffect(() => {
    const hoja = hojaRef.current;
    if (!hoja || !marcaTexto) return;
    const alSoltar = (ev: Event) => marcarSeleccionRef.current(ev);
    hoja.addEventListener('mouseup', alSoltar);
    hoja.addEventListener('keyup', alSoltar);
    return () => {
      hoja.removeEventListener('mouseup', alSoltar);
      hoja.removeEventListener('keyup', alSoltar);
    };
  }, [marcaTexto]);

  return (
    <div class="flex flex-col items-center gap-1.5" data-pagina={pagina.numero}>
      <div
        ref={hojaRef}
        class="border-border relative border bg-white shadow-sm [contain:layout_style]"
        style={{
          width: `${ancho}px`,
          height: `${alto}px`,
          ...vista?.enSuSitio(ancho, alto),
          ...vista?.papel.hoja,
        }}
      >
        {svg === undefined ? (
          <div class="text-text-subtle absolute inset-0 flex items-center justify-center text-xs">
            {t('pdf.page.loading')}
          </div>
        ) : svg === '' ? (
          <div class="text-text-subtle absolute inset-0 flex items-center justify-center px-6 text-center text-xs">
            {t('pdf.page.failed')}
          </div>
        ) : (
          // El SVG entra en el DOM y no en un <img> a propósito: dentro del
          // documento su texto se puede seleccionar y copiar, y las fuentes
          // incrustadas cargan. En un <img> nada de eso ocurre. El que no se ve no se maqueta: con
          // páginas densas, ponerlos al desplazarse daba tirones de un cuarto de segundo. Tampoco
          // sirve al navegador para sujetar el desplazamiento: sigue con las medidas del zoom de
          // antes, y al cambiarlo daba un salto.
          <div
            class="absolute inset-0 [contain:layout_style_paint] [content-visibility:auto] [overflow-anchor:none] [&>svg]:h-full [&>svg]:w-full"
            data-dibujo
            style={{ ...pixelEnPuntos(zoom, window.devicePixelRatio || 1), ...vista?.papel.dibujo }}
            // eslint-disable-next-line react/no-danger
            dangerouslySetInnerHTML={{ __html: conSusIds }}
          />
        )}

        {svg && vista && (
          <TintasDeLaHoja
            tintas={vista.tintas}
            pagina={pagina}
            zoom={zoom}
            giro={vista.giro}
            locale={documentLocale()}
            t={t}
          />
        )}
        {svg && <Cuadricula pagina={pagina} />}
        {svg && <CajasDePagina {...{ pagina, zoom, t }} />}
        <Resaltes pagina={pagina} />
        <Senalado pagina={pagina} />
        <GuiasDePagina pagina={pagina} zoom={zoom} seCogen={herramienta === 'mano'} t={t} />

        {/* Los enlaces del documento, encima del dibujo y DEBAJO de la capa de
            anotaciones: son elementos HTML de verdad —un <a> y un <button>— para
            que el teclado los alcance con el tabulador y el lector de pantalla
            los anuncie, cosa que un <rect> con onClick no da. Solo existen con la
            mano activa: con una herramienta de dibujo en curso, un enlace bajo el
            trazo se lo comería. */}
        {!capaInteractiva &&
          [...enlaces, ...direcciones].map((e, i) => {
            const c = rectEnSVG(pagina, e.rect);
            const caja = {
              left: `${(c.x / pagina.ancho) * 100}%`,
              top: `${(c.y / pagina.alto) * 100}%`,
              width: `${(c.ancho / pagina.ancho) * 100}%`,
              height: `${(c.alto / pagina.alto) * 100}%`,
            };
            const clase =
              'absolute rounded-[2px] hover:bg-accent/10 focus-visible:bg-accent/10 sytue-focus-ring';
            return e.url ? (
              <a
                key={`e${i}`}
                href={e.url}
                target="_blank"
                // El documento lo aporta quien llama y puede venir de cualquier
                // parte: sin `noopener` la página abierta puede reescribir esta
                // por `window.opener`, que es la variante clásica del engaño.
                rel="noopener noreferrer nofollow"
                style={caja}
                class={clase}
                title={e.url}
              >
                <span class="sr-only">{t('pdf.link.external', { url: e.url })}</span>
              </a>
            ) : (
              <button
                key={`e${i}`}
                type="button"
                onClick={() => onIrA(e.destino + 1)}
                style={caja}
                class={clase}
                title={t('pdf.link.internal', { n: nombre(e.destino + 1) })}
              >
                <span class="sr-only">{t('pdf.link.internal', { n: nombre(e.destino + 1) })}</span>
              </button>
            );
          })}

        {/* Los campos del formulario se rellenan aquí mismo, con la mano y la página ya
            dibujada: sin ella no se sabe en qué se escribe. */}
        {herramienta === 'mano' && svg && rellenables && formulario && (
          <CamposEnPagina
            {...formulario}
            pagina={pagina}
            zoom={zoom}
            campos={rellenables}
            onIrA={onIrA}
            problema={(c) => problemaDeCampo(c, formulario.relleno, t)}
            t={t}
          />
        )}

        {porPuntos && (
          <DibujoPorPuntos
            pagina={pagina}
            herramienta={herramienta}
            puntos={puntos}
            color={color}
            grosor={grosor}
            zoom={zoom}
            donde={enSVG}
            onPuntos={setPuntos}
            onTerminar={() => terminar(puntos)}
            altura={altura}
            onAltura={onAltura}
            campoAltura={campoAlturaRef}
            escala={escala}
            escalaEn={escalaEnPuntoSvg}
            locale={locale}
            t={t}
          />
        )}

        {/* Con la mano, los comentarios se eligen, se mueven y se cambian; y con las marcas, que
            se corrigen según se ponen. */}
        {(herramienta === 'mano' || esMarca(herramienta)) && onElegirComentario && !vista?.giro && (
          <ComentariosEnPagina
            pagina={pagina}
            zoom={zoom}
            comentarios={anotaciones}
            elegidos={comentarios}
            onElegir={onElegirComentario}
            onCambiar={onCambiarComentarios}
            onBorrar={onBorrarComentarios}
            trabajando={trabajando}
            t={t}
          />
        )}

        {herramienta === 'multimedia' && (
          <MultimediaAEditar
            pagina={pagina}
            zoom={zoom}
            medios={multimedia}
            edicion={medios}
            trabajando={trabajando}
            t={t}
          />
        )}

        {/* Encima de los comentarios: su recuadro también es una anotación. */}
        {herramienta === 'mano' && (
          <MultimediaEnPagina pagina={pagina} medios={multimedia} sacar={sacarMultimedia} t={t} />
        )}

        {etiquetas && (
          <EtiquetasEnPagina
            pagina={pagina}
            etiquetas={etiquetas}
            dibujada={Boolean(svg)}
            onElegir={herramienta === 'mano' ? onElegirEtiqueta : undefined}
            t={t}
          />
        )}

        {/* Con la de campos, los que ya están se mueven, se estiran y se cambian. */}
        {herramienta === 'campo' && rellenables && edicionDeCampos && (
          <CamposAEditar
            pagina={pagina}
            zoom={zoom}
            campos={rellenables}
            {...edicionDeCampos}
            trabajando={trabajando}
            t={t}
          />
        )}

        {/* Con la de imágenes, las que hay se mueven, se estiran y se cambian. */}
        {herramienta === 'imagen' && svg && (
          <ImagenesEnPagina
            pagina={pagina}
            zoom={zoom}
            objetos={imagenes}
            trabajando={trabajando}
            t={t}
          />
        )}
        {/* Aunque la página se esté volviendo a pintar: lo elegido y el foco no se pierden. */}
        {herramienta === 'objetos' && svg !== '' && (
          <ObjetosEnPagina
            pagina={pagina}
            zoom={zoom}
            objetos={objetos}
            trabajando={trabajando}
            t={t}
          />
        )}

        {/* Con la de texto, igual. Lo que se está escribiendo no se quita mientras la página se
            vuelve a pintar. */}
        {herramienta === 'bloque' &&
          (svg || textos.borrador?.bloque.pagina === pagina.numero - 1) && (
            <TextosEnPagina
              pagina={pagina}
              zoom={zoom}
              svg={svg}
              textos={textos}
              trabajando={trabajando}
              t={t}
            />
          )}

        {/* Con la herramienta de enlaces, los que hay se ven y se pulsan para cambiarlos. */}
        {herramienta === 'enlace' &&
          enlaces.map((e) => {
            const c = rectEnSVG(pagina, e.rect);
            const rotulo = t('pdf.link.edit', { dest: comoSeEscribe(e, rotulos) });
            return (
              <button
                key={`k${e.cual}`}
                type="button"
                onClick={() => onCambiarEnlace(e.cual)}
                style={{
                  left: `${(c.x / pagina.ancho) * 100}%`,
                  top: `${(c.y / pagina.alto) * 100}%`,
                  width: `${(c.ancho / pagina.ancho) * 100}%`,
                  height: `${(c.alto / pagina.alto) * 100}%`,
                }}
                class="border-accent bg-accent/10 hover:bg-accent/20 sytue-focus-ring absolute z-10 rounded-[2px] border"
                title={rotulo}
                aria-label={rotulo}
              />
            );
          })}

        <ZonasDeArticulo t={t} articulos={articulos} pagina={pagina} />
        <ZonasDeCensura t={t} censura={censura} pagina={pagina} conRaton={herramienta === 'mano'} />

        {/* Capa de anotaciones: mismo sistema de coordenadas que la página. */}
        <svg
          class={`absolute inset-0 h-full w-full ${
            !capaInteractiva
              ? 'pointer-events-none'
              : herramienta === 'bloque'
                ? 'cursor-text'
                : 'cursor-crosshair'
          }`}
          // `touch-action: none` mientras se dibuja, y solo entonces: sin esto,
          // el primer milímetro de un trazo con el dedo o con lápiz lo entiende
          // el navegador como desplazar la página, cancela el puntero y el trazo
          // se pierde. Dibujar en una tableta era imposible. Con la de texto no se dibuja: se
          // toca donde se va a escribir, y arrastrar sigue siendo desplazar el documento.
          style={capaInteractiva && herramienta !== 'bloque' ? { touchAction: 'none' } : undefined}
          viewBox={`0 0 ${pagina.ancho} ${pagina.alto}`}
          onPointerDown={onDown}
          onPointerMove={gesto.onPointerMove}
          onPointerUp={gesto.onPointerUp}
          onPointerCancel={gesto.onPointerCancel}
          onLostPointerCapture={gesto.onLostPointerCapture}
          onClick={() => {
            const cual = censuraTocadaRef.current;
            censuraTocadaRef.current = -1;
            if (cual >= 0) censura.abrir(cual);
          }}
          aria-hidden="true"
        >
          {/* Los campos marcados, con el aspecto que van a tener: quien prepara
              un impreso necesita ver dónde caen ANTES de escribirlos. */}
          {campos.map((r, i) => {
            const c = rectEnSVG(pagina, r);
            return (
              <rect
                key={`c${i}`}
                x={c.x}
                y={c.y}
                width={c.ancho}
                height={c.alto}
                fill="var(--color-accent)"
                fill-opacity={0.14}
                stroke="var(--color-accent)"
                stroke-width={1}
              />
            );
          })}
          {anotaciones.map((a, i) => {
            if (esRespuesta(a)) return null;
            const c = rectEnSVG(pagina, a.rect);
            return (
              <rect
                key={i}
                x={c.x}
                y={c.y}
                width={c.ancho}
                height={c.alto}
                fill="none"
                stroke="var(--color-accent)"
                stroke-width={0.6}
                stroke-dasharray="3 2"
                opacity={0.45}
              >
                <title>{a.texto || a.tipo}</title>
              </rect>
            );
          })}
          {herramienta === 'goma' && trazo.length > 0 && (
            <RastroDeGoma trazo={trazo} grosor={grosor} />
          )}
          {herramienta === 'lapiz' && trazo.length > 1 && (
            <polyline
              points={trazo.map(([x, y]) => `${x},${y}`).join(' ')}
              fill="none"
              stroke={color}
              stroke-width={grosor}
              stroke-linecap="round"
              stroke-linejoin="round"
            />
          )}
          {arrastre && esMarca(herramienta) && (
            <PreviaDeMarca marca={herramienta} gesto={arrastre} color={color} grosor={grosor} />
          )}
          {arrastre && herramienta !== 'adjunto' && !esMarca(herramienta) && (
            <PrevisualizacionCaja
              arrastre={arrastre}
              herramienta={herramienta}
              color={color}
              grosor={grosor}
            />
          )}
        </svg>
        {arrastre &&
          (mide(herramienta) || herramienta === 'calibrar') &&
          Math.hypot(arrastre.x1 - arrastre.x0, arrastre.y1 - arrastre.y0) >= 0.5 && (
            <EtiquetaDeMedida
              lectura={medidaViva(
                herramienta,
                [
                  [arrastre.x0, arrastre.y0],
                  [arrastre.x1, arrastre.y1],
                ],
                escalaEnPuntoSvg([arrastre.x0, arrastre.y0]),
                locale,
              )}
              x={arrastre.x1 * zoom}
              y={arrastre.y1 * zoom}
            />
          )}
      </div>
      <span class="text-text-subtle text-xs tabular-nums">{nombre(pagina.numero)}</span>
    </div>
  );
}

/** Las herramientas que marcan texto y la anotación que ponen. */
const MARCA_DE_TEXTO: Partial<Record<Herramienta, string>> = {
  resaltar: 'resaltado',
  subrayar: 'subrayado',
  ondular: 'ondulado',
  tachar: 'tachado',
  reemplazar: 'sustitucion',
  insertar: 'insercion',
};

function PrevisualizacionCaja({
  arrastre,
  herramienta,
  color,
  grosor,
}: {
  arrastre: { x0: number; y0: number; x1: number; y1: number };
  herramienta: Herramienta;
  color: string;
  grosor: number;
}) {
  const x = Math.min(arrastre.x0, arrastre.x1);
  const y = Math.min(arrastre.y0, arrastre.y1);
  const w = Math.abs(arrastre.x1 - arrastre.x0);
  const h = Math.abs(arrastre.y1 - arrastre.y0);
  if (vaPorLinea(herramienta)) {
    // De qué círculo es lo que se mide: entero al medir su área, y fino con un diámetro o un radio.
    const largo = Math.hypot(w, h);
    const medio = herramienta === 'diametro';
    const calibrando = herramienta === 'calibrar';
    return (
      <>
        {(medio || herramienta === 'radio' || herramienta === 'circulo') && (
          <circle
            cx={medio ? x + w / 2 : arrastre.x0}
            cy={medio ? y + h / 2 : arrastre.y0}
            r={medio ? largo / 2 : largo}
            fill="none"
            stroke={color}
            stroke-width={herramienta === 'circulo' ? grosor : 0.5}
          />
        )}
        <line
          x1={arrastre.x0}
          y1={arrastre.y0}
          x2={arrastre.x1}
          y2={arrastre.y1}
          stroke={calibrando ? 'var(--color-accent)' : color}
          stroke-width={herramienta === 'circulo' ? 0.5 : calibrando ? 1.5 : grosor}
          stroke-dasharray={calibrando ? '4 2' : undefined}
          stroke-linecap="round"
        />
      </>
    );
  }
  if (herramienta === 'elipse') {
    return (
      <ellipse
        cx={x + w / 2}
        cy={y + h / 2}
        rx={w / 2}
        ry={h / 2}
        fill="none"
        stroke={color}
        stroke-width={grosor}
      />
    );
  }
  if (herramienta === 'zona')
    return <rect x={x} y={y} width={w} height={h} fill={color} fill-opacity={0.4} />;
  return (
    <rect
      x={x}
      y={y}
      width={w}
      height={h}
      fill={herramienta === 'censura' ? '#111111' : 'none'}
      stroke={herramienta === 'censura' ? '#111111' : color}
      stroke-width={grosor}
    />
  );
}

/**
 * Traduce la herramienta de caja a la anotación que le corresponde.
 *
 * Asíncrona porque tres de las herramientas piden un texto, y pedirlo con
 * `window.prompt` pintaba los botones en el idioma del sistema operativo en vez
 * del de la aplicación. Esto no es un componente y no tiene dónde montar un
 * diálogo, así que usa el registrador imperativo de `@sytue/ui`: el árbol monta
 * `DialogosDelEditor` una vez y aquí se pide la promesa.
 */
async function anotacionDeCaja(
  herramienta: Herramienta,
  pagina: number,
  rect: [number, number, number, number],
  color: [number, number, number],
  grosor: number,
  t: ReturnType<typeof docsT>,
  vista: VistaPdf | null,
): Promise<AnotacionNueva[]> {
  const base = { pagina, rect, color, opacidad: 1, grosor };
  switch (herramienta) {
    case 'nota': {
      const texto = (await preguntarEnEditor({ mensaje: t('pdf.prompt.note') })) ?? '';
      if (!texto.trim()) return [];
      return [{ ...base, tipo: 'nota', texto }];
    }
    case 'texto': {
      const texto = (await preguntarEnEditor({ mensaje: t('pdf.prompt.text') })) ?? '';
      if (!texto.trim()) return [];
      return [{ ...base, tipo: 'texto', texto, tamano: 11 }];
    }
    case 'sello': {
      const sello = await pedirSello(vista, t);
      if (!sello) return [];
      const { texto, imagen } = sello;
      const suyo = imagen
        ? { imagen: imagen.slice(imagen.indexOf(',') + 1), texto }
        : { etiqueta: texto };
      return [{ ...base, tipo: 'sello', ...suyo }];
    }
    case 'zona':
      return [{ ...base, tipo: 'resaltado' }];
    case 'elipse':
      return [{ ...base, tipo: 'elipse' }];
    default:
      return [{ ...base, tipo: 'rectangulo' }];
  }
}

function PideContrasena({
  t,
  onEnviar,
  error,
}: {
  t: ReturnType<typeof docsT>;
  onEnviar: (clave: string) => void;
  error: string;
}) {
  const [valor, setValor] = useState('');
  const campoRef = useRef<HTMLInputElement>(null);
  // El foco se pone al montar en vez de con `autoFocus`: el atributo lo mueve
  // ANTES de que la página termine de anunciarse, y un lector de pantalla se
  // salta el título y la explicación de por qué se pide la contraseña.
  useEffect(() => campoRef.current?.focus(), []);

  return (
    <div class="flex h-full w-full flex-col overflow-y-auto px-6 py-4">
      <form
        class="m-auto flex w-full max-w-sm flex-col items-center gap-4"
        onSubmit={(e) => {
          e.preventDefault();
          onEnviar(valor);
        }}
      >
        <h1 class="text-text text-lg font-semibold">{t('pdf.password.title')}</h1>
        <p class="text-text-muted text-center text-sm">{t('pdf.password.help')}</p>
        <input
          type="password"
          ref={campoRef}
          value={valor}
          onInput={(e) => setValor((e.target as HTMLInputElement).value)}
          class="border-border bg-surface text-text sytue-focus-ring w-full rounded-md border px-3 py-2 text-sm"
          placeholder={t('pdf.password.placeholder')}
          aria-label={t('pdf.password.placeholder')}
        />
        {error && <p class="text-danger-text text-sm">{error}</p>}
        <button
          type="submit"
          class="bg-primary sytue-focus-ring rounded-control w-full px-3 py-2 text-sm font-medium text-[var(--sytue-on-primary)] hover:bg-[var(--sytue-primary-hover)]"
        >
          {t('pdf.password.open')}
        </button>
      </form>
    </div>
  );
}

/**
 * Un PDF cifrado para unos certificados (el «Proteger con certificado» de Acrobat y
 * Foxit): se abre con el `.p12` de uno de ellos y su contraseña. Mismo aspecto que
 * la contraseña; lo que cambia es lo que se pide.
 */
function PideCertificado({
  t,
  onEnviar,
  error,
  trabajando,
}: {
  t: ReturnType<typeof docsT>;
  onEnviar: (pkcs12: string, clave: string) => void;
  error: string;
  trabajando: boolean;
}) {
  const [pkcs12, setPkcs12] = useState('');
  const [valor, setValor] = useState('');
  const campoRef = useRef<HTMLInputElement>(null);
  // Como en la contraseña: el foco al montar, no con `autoFocus`.
  useEffect(() => campoRef.current?.focus(), []);

  return (
    <div class="flex h-full w-full flex-col overflow-y-auto px-6 py-4">
      <form
        class="m-auto flex w-full max-w-sm flex-col items-center gap-4"
        onSubmit={(e) => {
          e.preventDefault();
          if (pkcs12 !== '') onEnviar(pkcs12, valor);
        }}
      >
        <h1 class="text-text text-lg font-semibold">{t('pdf.certificate.title')}</h1>
        <p class="text-text-muted text-center text-sm">{t('pdf.certificate.help')}</p>
        <label class="text-text-muted flex w-full flex-col gap-1 text-xs">
          {t('pdf.dialog.firmar.p12')}
          <input
            type="file"
            ref={campoRef}
            accept=".p12,.pfx"
            onChange={(e) => {
              const f = (e.target as HTMLInputElement).files?.[0];
              if (f) void leerBase64(f).then(setPkcs12);
            }}
            class="sytue-focus-ring text-xs"
          />
        </label>
        <label class="text-text-muted flex w-full flex-col gap-1 text-xs">
          {t('pdf.dialog.firmar.p12Clave')}
          <input
            type="password"
            value={valor}
            autocomplete="off"
            onInput={(e) => setValor((e.target as HTMLInputElement).value)}
            class="border-border bg-surface text-text sytue-focus-ring w-full rounded-md border px-3 py-2 text-sm"
          />
        </label>
        {error && <p class="text-danger-text text-sm">{error}</p>}
        <button
          type="submit"
          disabled={pkcs12 === '' || trabajando}
          class="bg-primary sytue-focus-ring rounded-control w-full px-3 py-2 text-sm font-medium text-[var(--sytue-on-primary)] hover:bg-[var(--sytue-primary-hover)] disabled:opacity-50"
        >
          {t('pdf.password.open')}
        </button>
      </form>
    </div>
  );
}

function nombreDe(path: string): string {
  const partes = path.split('/').filter(Boolean);
  return partes[partes.length - 1] ?? path;
}
