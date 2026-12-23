/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Panel lateral y diálogos de Sytue PDF.
 *
 * EL PANEL ES DONDE SE REVISA UN DOCUMENTO DE VERDAD. Los comentarios se leen en
 * lista, no cazando globitos por las páginas; los campos de un formulario se
 * rellenan seguidos, no buscando el siguiente recuadro; y las firmas se
 * comprueban de una ojeada. Un visor que solo enseña páginas obliga a hacer todo
 * eso a mano.
 *
 * LOS DIÁLOGOS DICEN LO QUE VAN A HACER ANTES DE HACERLO, incluido lo que no
 * tiene vuelta atrás. Censurar destruye contenido, aplanar quita los campos y
 * proteger cambia quién puede abrir el fichero: enterarse después no sirve.
 */
import { createContext, createPortal, type ComponentChildren } from 'preact';
import { useContext, useEffect, useRef, useState } from 'preact/hooks';
import {
  Button,
  EmptyState,
  Icon,
  InlineHelp,
  Input,
  Modal,
  Spinner,
  cx,
  useConfirm,
  useMobileBack,
  Checkbox,
  formatBytes,
} from '@sytue/ui';
import { contiene, documentLocale, type Locale } from '@sytue/i18n';
import { bloquesDe, textoPlano, type Bloque } from '@sytue/ai';
import type { DocsKey, docsT } from '../i18n';
import { descargarBlob, nombreDePagina, paginaComoImagen, type FormatoImagen } from './imagenes';
import {
  aPDF,
  api,
  firmas,
  pendienteDe,
  rubrica,
  rectEnSVG,
  rgbAColor,
  tramosDelIndice,
  type AnotacionLeida,
  type AnalisisEdicion,
  type Campo,
  type Contenido,
  type EstadoOCR,
  type Fragmento,
  type Adjunto,
  type Portfolio,
  type Coincidencia,
  type PropuestaCampo,
  type Marcador,
  type SitioDeDestino,
  type Pagina,
  type IncumplimientoArchivo,
  type InformeArchivo,
} from './api';
import { ArticulosDelDocumento, type EnArticulos } from './Articulos';
import { DestinosConNombre } from './DestinosConNombre';
import { EspacioDelDocumento } from './EspacioDelDocumento';
import { FuentesDelDocumento } from './FuentesDelDocumento';
import { CapasDelDocumento } from './CapasDelDocumento';
import { PAGINAS_POR_OCR } from './encadenar';
import { mensajeDeError } from './errores';
import { useFuentePdf, type Comparador } from './fuente';
import { CrearDesdeTitulos, enfocar, PonerPaginaDeIndice } from './IndiceDesdeTitulos';
import { FormularioDeVistaInicial } from './VistaInicial';
import { SIN_BUSQUEDA } from './busqueda';
import { useVista } from './vista';
import { ListaDeHallazgos, ResaltarHallazgos } from './ResaltarHallazgos';
import { CapasPuestas } from './CapasPuestas';
import { FicheroDeCapa, type FicheroElegido } from './FicheroDeCapa';
import { OpcionesDeCapa } from './OpcionesDeCapa';
import { useAplicarYCerrar, usePaso } from './camposDeDialogo';
import { RecorteAyudado } from './RecorteAyudado';
import { admiteFichero, camposDeCapa, TOPE_DE_PAGINAS, type Capa, type CapaPuesta } from './visor';
import { subirPdf } from './crear';
import {
  esInicial,
  esPdf,
  ficherosDeCartera,
  idDeAdjunto,
  lineasDeColumnas,
  porCarpetas,
} from './portfolio.js';
import {
  FlechasTira,
  mascaraScrollX,
  revelarEnTira,
  useScrollRestante,
  useTablist,
  type Tablist,
} from '@sytue/ui';
import { r } from '../lib/rutas.js';
import { leerBase64 } from '../lib/base64';
import { certificadosEnPEM } from '../lib/certificados';
import { HERRAMIENTAS_NACIONALES, LISTA_DE_CONFIANZA_UE, herramientaDe } from './firmaNacional.js';
import { extractoLegible, sinCapaDeTexto as esEscaneo } from './extracto.js';
import {
  POSICIONES_FIRMA,
  aFracciones,
  giroParaFirmar,
  cajaParaFirmar,
  escalarRecuadro,
  moverRecuadro,
  recuadroArrastrado,
  rectElegido,
  trazosAPagina,
  type EleccionFirma,
  type Fracciones,
  type Rect,
} from './firmaPosicion.js';
import { PedirFirma } from './PedirFirma';
import { LienzoDeFirma } from './LienzoDeFirma';
import { TamanoDePaginas } from './TamanoDePaginas';
import { Versiones } from './Versiones';
import { Comparar } from './Comparar';
import type { Comparado } from './VistaComparada';
import { CopiaDePagina } from './CopiaDePagina';
import { selloDisponible, type SelloDisponible } from './dispositivo/sello';
import {
  avisoDeListaUE,
  claveDelPieDeRevocacion,
  claveDeMotivo,
  claveDeVeredicto,
  fechaCorta,
  lineasDeRevocacion,
  rangoDePaginas,
  textoDeFuente,
  tonoDeVeredicto,
  type FirmaVerificada,
  type InformeVerificacion,
} from './verificacion.js';
import { conOpcionDeLista, elegidasDeLista, reparoDeValor, type Reparo } from './campos.js';
import { useDelRelleno, type Relleno } from './relleno';
import { useNombreDePagina } from './rotulos';
import {
  marcasDe,
  PATRONES_CENSURA,
  type MarcaCensura,
  type PatronCensura,
  type ZonasEncontradas,
} from './censurarBusqueda';
import {
  camposDeInsertar,
  camposDeReemplazar,
  ORIGENES_INSERTAR,
  type OrigenInsertar,
} from './insertar';
import { cuerpoDeIntercambio, TIPOS_INTERCAMBIO } from './intercambio';
import { ReunirDatos, RepartirDatos } from './HojasDeDatos';
import {
  esLegible,
  juntar,
  MAX_PAGINAS,
  nombreDeIdioma,
  opcionesDeIdioma,
  paginasALeer,
  paginasAReconocer,
  type PaginaLeida,
} from './ocr.js';
import { TextoDeComentario } from './ComentariosEnPagina';
import { ListaDeMultimedia } from './MultimediaEnPagina';
import { PanelDeAccesibilidad, type AccesibilidadEnPantalla } from './PanelDeAccesibilidad';
import type { SitioDeImprenta } from './imprenta';
import { PanelDeImprenta } from './PanelDeImprenta';
import { PanelDeRepaso, type RepasoEnPantalla } from './PanelDeRepaso';
import { MejorarEscaneos } from './MejorarEscaneos';
import { claveDeTipo } from './tipos';

/** Pestaña activa del panel lateral. */
export type PanelActivo =
  | 'miniaturas'
  | 'indice'
  | 'adjuntos'
  | 'comentarios'
  | 'campos'
  | 'firmas'
  | 'editar'
  | 'accesibilidad'
  | 'repaso'
  | 'imprenta'
  | 'buscar'
  | 'asistente';

// Censurar NO está aquí: se marca sobre el documento con la herramienta de la
// barra, como en cualquier editor, y no escribiendo números de página a ciegas
// en un formulario.
export type Dialogo =
  | null
  | 'organizar'
  | 'cartera'
  | 'capas'
  | 'proteger'
  | 'firmar'
  | 'pedirFirma'
  | 'comparar'
  | 'herramientas'
  | 'versiones';

/** Devuelve si el cambio se llegó a aplicar. `alFallar` recibe el error de un
 *  cambio que no se aplicó, para quien tenga algo que señalar (un campo). */
export type Aplicar = (
  cuerpo: Record<string, unknown>,
  mensaje: string,
  alFallar?: (e: unknown) => void,
) => Promise<boolean>;

/**
 * Propone los campos de un impreso y los crea si se aceptan.
 *
 * NO se crean solos. La heurística es geométrica —rayas, cajas y cuadraditos—,
 * acierta lo bastante para ahorrar el trabajo de dibujar veinte rectángulos a
 * mano y falla lo bastante como para que aprobar a ciegas estropee un
 * documento: una tabla tiene celdas que parecen campos. Se enseña lo que
 * propone, con su etiqueta, y decide quien prepara el formulario.
 */
function DetectarCampos({
  path,
  clave,
  pagina,
  onAplicar,
  t,
}: {
  path: string;
  clave: string;
  pagina: number;
  onAplicar: Aplicar;
  t: ReturnType<typeof docsT>;
}) {
  const [props, setProps] = useState<PropuestaCampo[] | null>(null);
  const [buscando, setBuscando] = useState(false);
  const [error, setError] = useState('');
  const fuente = useFuentePdf(path);

  const buscar = (): void => {
    setBuscando(true);
    setError('');
    void fuente
      .detectarCampos(pagina, clave || undefined)
      .then((r) => setProps(r.propuestas ?? []))
      .catch(() => setError(t('pdf.detect.failed')))
      .finally(() => setBuscando(false));
  };

  const crear = (): void => {
    if (!props?.length) return;
    void onAplicar(
      {
        op: 'crear-campos',
        datos: props.map((p, i) => ({
          tipo: p.tipo,
          // La etiqueta de al lado es el mejor nombre que hay: «DNI» dice algo
          // y «texto3» obliga a adivinar al rellenar y al leer las respuestas.
          nombre: p.etiqueta || `${p.tipo}${i + 1}`,
          pagina: p.pagina,
          rect: p.rect,
        })),
        sufijo: t('pdf.suffix.form'),
      },
      t('pdf.saved.fieldsCreated'),
    );
  };

  return (
    <div class="flex flex-col gap-2 p-1">
      <p class="text-text-subtle text-xs">{t('pdf.fields.empty')}</p>
      <p class="sytue-meta-dense">{t('pdf.detect.help')}</p>
      {error !== '' && <p class="text-danger-text text-2xs">{error}</p>}

      {props === null ? (
        <button
          type="button"
          disabled={buscando}
          onClick={buscar}
          class="border-border text-text sytue-focus-ring rounded-control self-start border px-2 py-1.5 text-xs disabled:opacity-40"
        >
          {buscando ? t('pdf.detect.searching') : t('pdf.detect.run', { n: String(pagina) })}
        </button>
      ) : props.length === 0 ? (
        <p class="text-text-subtle text-2xs">{t('pdf.detect.none')}</p>
      ) : (
        <>
          <p class="text-text text-xs">{t('pdf.detect.found', { count: props.length })}</p>
          <ul class="m-0 max-h-56 list-none space-y-1 overflow-auto p-0">
            {props.map((p, i) => (
              <li key={i} class="bg-bg-subtle flex justify-between gap-2 rounded-sm px-2 py-1">
                <span class="text-text text-2xs min-w-0 truncate">
                  {p.etiqueta || t('pdf.detect.unnamed')}
                </span>
                <span class="text-text-subtle text-2xs shrink-0">
                  {t(claveDeTipoCampo(p.tipo))}
                </span>
              </li>
            ))}
          </ul>
          <div class="flex gap-2">
            <button
              type="button"
              onClick={crear}
              class="bg-primary sytue-focus-ring rounded-control px-3 py-1.5 text-xs font-medium text-[var(--sytue-on-primary)] hover:bg-[var(--sytue-primary-hover)]"
            >
              {t('pdf.detect.create')}
            </button>
            <button
              type="button"
              onClick={() => setProps(null)}
              class="border-border text-text sytue-focus-ring rounded-control border px-2 py-1.5 text-xs"
            >
              {t('action.cancel')}
            </button>
          </div>
        </>
      )}
    </div>
  );
}

/** Nombre del tipo propuesto, con los mismos rótulos que usa el resto. */
function claveDeTipoCampo(tipo: string): DocsKey {
  switch (tipo) {
    case 'casilla':
      return 'pdf.field.kind.check';
    case 'desplegable':
      return 'pdf.field.kind.select';
    case 'firma':
      return 'pdf.field.kind.signature';
    default:
      return 'pdf.field.kind.text';
  }
}

/** Lo más grande que se adjunta, como en el motor (`pdf.MaxAttachmentBytes`). */
export const MAX_ADJUNTO_BYTES = 25 << 20;

/**
 * Los ficheros que el PDF lleva dentro.
 *
 * Existe porque una factura electrónica ES esto: un PDF con su XML incrustado
 * (Factur-X, ZUGFeRD). Sin panel, ese XML está en el documento, ocupa su tamaño
 * y no hay forma de sacarlo.
 *
 * En una cartera PDF (`portfolio`) los ficheros son el documento y su página es
 * una portada: van por carpetas, con las columnas que puso su autor y en su orden
 * (`portfolio.ts`). Un PDF de dentro se abre aquí dejando una copia en la carpeta
 * PDF de Drive, que es como se abre lo que no está en Drive; con el PDF en la
 * bóveda no se ofrece, porque esa copia saldría de ella.
 *
 * Y aquí se adjunta y se quita, como en cualquier lector de escritorio. Las dos
 * cosas se quedan en el mismo fichero (Drive guarda la versión de antes); quitar
 * reescribe el documento entero para que los bytes del adjunto desaparezcan de
 * verdad, no solo de la lista.
 */
function Adjuntos({
  adjuntos,
  portfolio,
  path,
  clave,
  onAplicar,
  trabajando,
  t,
}: {
  adjuntos: Adjunto[];
  portfolio: Portfolio | null | undefined;
  path: string;
  clave: string;
  onAplicar: Aplicar;
  trabajando: boolean;
  t: ReturnType<typeof docsT>;
}) {
  const nombre = useNombreDePagina();
  const [bajando, setBajando] = useState('');
  const [abriendo, setAbriendo] = useState('');
  const [error, setError] = useState('');
  const fuente = useFuentePdf(path);
  const { confirmar, dialogo } = useConfirm();
  const entrada = useRef<HTMLInputElement>(null);

  const adjuntar = (f: File): void => {
    setError('');
    if (f.size > MAX_ADJUNTO_BYTES) {
      setError(t('pdf.attachments.tooLarge', { name: f.name }));
      return;
    }
    void leerBase64(f)
      .then((adjunto) =>
        onAplicar({ op: 'adjuntar', campos: { nombre: f.name }, adjunto }, t('pdf.saved.attached')),
      )
      .catch(() => setError(t('pdf.error.apply')));
  };

  const quitar = (a: Adjunto): void => {
    void (async () => {
      const ok = await confirmar({
        titulo: t('pdf.attachments.remove.title'),
        mensaje: t('pdf.attachments.remove.confirm', { name: a.nombre }),
        confirmLabel: t('pdf.attachments.remove'),
        tone: 'danger',
      });
      if (!ok) return;
      // Con el nombre y cuál de los que se llaman igual, como al extraerlo: en una
      // cartera puede haber un `informe.pdf` en cada carpeta.
      void onAplicar(
        { op: 'quitar-adjunto', campos: { nombre: a.nombre, cual: a.cual ?? 0 } },
        t('pdf.saved.attachmentRemoved'),
      );
    })();
  };

  const anadir = (
    <>
      <button
        type="button"
        disabled={trabajando}
        onClick={() => entrada.current?.click()}
        class="border-border text-text sytue-focus-ring text-2xs rounded-control self-start border px-2 py-1 disabled:opacity-40"
      >
        {t('pdf.attachments.add')}
      </button>
      <input
        ref={entrada}
        type="file"
        hidden
        tabIndex={-1}
        onChange={(e) => {
          const f = (e.target as HTMLInputElement).files?.[0];
          (e.target as HTMLInputElement).value = ''; // volver a elegir el MISMO fichero
          if (f) adjuntar(f);
        }}
      />
      {dialogo}
    </>
  );

  // Va DEBAJO de la lista, como «Añadir» en cualquier otra: arriba empujaría las
  // fichas, que son lo que se viene a mirar.
  if (adjuntos.length === 0) {
    return (
      <div class="flex flex-col">
        <p class="text-text-subtle p-3 text-xs">{t('pdf.attachments.empty')}</p>
        {error !== '' && <p class="text-danger-text text-2xs px-3 pb-2">{error}</p>}
        <div class="px-3">{anadir}</div>
      </div>
    );
  }

  const bajar = (a: Adjunto): void => {
    setBajando(idDeAdjunto(a));
    setError('');
    void fuente
      .adjunto(a.nombre, clave || undefined, a.cual)
      .then((blob) => descargarBlob(blob, a.nombre))
      .catch(() => setError(t('pdf.attachments.failed', { name: a.nombre })))
      .finally(() => setBajando(''));
  };

  const abrir = (a: Adjunto): void => {
    setAbriendo(idDeAdjunto(a));
    setError('');
    void fuente
      .adjunto(a.nombre, clave || undefined, a.cual)
      .then((blob) => subirPdf(a.nombre, blob))
      .then((ruta) => {
        location.href = r(`/pdf?path=${encodeURIComponent(ruta)}`);
      })
      .catch(() => {
        setError(t('pdf.open.failed'));
        setAbriendo('');
      });
  };

  const locale = documentLocale();
  const ocupado = bajando !== '' || abriendo !== '' || trabajando;
  const boton =
    'border-border text-text sytue-focus-ring text-2xs rounded-control border px-2 py-1 disabled:opacity-40';
  const ficha = (a: Adjunto) => (
    <li key={idDeAdjunto(a)} class="border-border rounded-md border p-2">
      <p class="text-text truncate text-xs font-medium" title={a.nombre}>
        {a.nombre}
      </p>
      {esInicial(a, portfolio) && (
        <p class="text-primary-text text-2xs font-medium">{t('pdf.portfolio.initial')}</p>
      )}
      {a.descripcion && <p class="sytue-meta-dense truncate">{a.descripcion}</p>}
      <p class="sytue-meta-dense">
        {formatBytes(locale, a.tamano_bytes)}
        {a.tipo ? ` · ${a.tipo}` : ''}
        {a.pagina >= 0 ? ` · ${t('pdf.page.n', { n: nombre(a.pagina + 1) })}` : ''}
      </p>
      {lineasDeColumnas(a, portfolio?.columnas, locale).map((linea) => (
        <p key={linea} class="sytue-meta-dense truncate" title={linea}>
          {linea}
        </p>
      ))}
      <div class="mt-1.5 flex flex-wrap gap-1.5">
        <button type="button" disabled={ocupado} onClick={() => bajar(a)} class={boton}>
          {bajando === idDeAdjunto(a) ? t('pdf.attachments.saving') : t('pdf.attachments.save')}
        </button>
        {!fuente.local && esPdf(a) && (
          <button
            type="button"
            disabled={ocupado}
            onClick={() => abrir(a)}
            title={t('pdf.attachments.openHint')}
            class={boton}
          >
            {abriendo === idDeAdjunto(a) ? t('pdf.working') : t('pdf.attachments.open')}
          </button>
        )}
        <button
          type="button"
          disabled={ocupado}
          onClick={() => quitar(a)}
          class="border-border text-danger-text sytue-focus-ring text-2xs rounded-control border px-2 py-1 disabled:opacity-40"
        >
          {t('pdf.attachments.remove')}
        </button>
      </div>
    </li>
  );

  return (
    <div class="flex flex-col gap-1.5">
      {portfolio && <p class="text-text-subtle text-2xs px-1">{t('pdf.portfolio.note')}</p>}
      {error !== '' && <p class="text-danger-text text-2xs px-1">{error}</p>}
      {porCarpetas(adjuntos, portfolio).map((g) => (
        <section key={g.carpeta} class="flex flex-col gap-1.5">
          {g.carpeta !== '' && (
            <h3
              class="text-text-subtle text-2xs m-0 mt-1 truncate px-1 font-medium"
              title={g.carpeta}
            >
              {g.carpeta.split('/').join(' › ')}
            </h3>
          )}
          {g.adjuntos.length === 0 ? (
            <p class="text-text-subtle text-2xs m-0 px-1">{t('pdf.portfolio.emptyFolder')}</p>
          ) : (
            <ul class="m-0 flex list-none flex-col gap-1.5 p-0">{g.adjuntos.map(ficha)}</ul>
          )}
        </section>
      ))}
      {anadir}
    </div>
  );
}

/**
 * El índice del documento: lo que hace utilizable un informe de doscientas
 * páginas. La sangría por nivel es lo que lo distingue de una lista.
 *
 * Un marcador cuyo destino no se pudo resolver (`pagina < 0`) se ENSEÑA igual,
 * sin ser pulsable: el documento sí dice que ahí hay un capítulo, y esconderlo
 * dejaría un índice con huecos que nadie sabría explicar.
 */
function Indice({
  marcadores,
  paginaActual,
  total,
  onIrA,
  onAplicar,
  trabajando,
  path,
  clave,
  destinos,
  articulos,
  t,
}: {
  marcadores: Marcador[];
  paginaActual: number;
  total: number;
  onIrA: (n: number, callado?: boolean, altura?: number) => void;
  onAplicar: Aplicar;
  trabajando: boolean;
  path: string;
  clave: string;
  destinos: { documento: Contenido; total: number; sitio: () => SitioDeDestino };
  articulos: EnArticulos;
  t: ReturnType<typeof docsT>;
}) {
  // `null` = modo lectura. Editar arranca con una COPIA: cancelar tiene que
  // dejar el índice como estaba sin haber tocado el documento.
  const [borrador, setBorrador] = useState<Marcador[] | null>(null);
  // Lo que hay que saber de un índice propuesto.
  const [notas, setNotas] = useState<string[]>([]);

  const cambiar = (i: number, parche: Partial<Marcador>): void =>
    setBorrador((b) => b?.map((m, j) => (j === i ? { ...m, ...parche } : m)) ?? null);

  // Una vez puestas se quedan: al quitar el último se puede poner otro.
  const seVen = useRef({ destinos: false, articulos: false });
  const { documento } = destinos;
  seVen.current.destinos ||= destinos.total > 0 || borrador !== null;
  seVen.current.articulos ||= (documento.articulos ?? 0) > 0 || borrador !== null;
  // Con `key` son los mismos con el índice en edición o sin ella, y no se pliegan al cambiar.
  const conNombre = seVen.current.destinos && (
    <DestinosConNombre
      key="destinos"
      {...destinos}
      {...{ t, path, clave, paginaActual, onIrA, onAplicar, trabajando }}
    />
  );
  const losArticulos = seVen.current.articulos && (
    <ArticulosDelDocumento
      key="articulos"
      total={documento.articulos ?? 0}
      {...{ t, path, clave, documento, articulos, onAplicar, trabajando }}
    />
  );

  if (borrador === null) {
    // Un marcador sin destino (`pagina: -1`) no se puede escribir: se le pone la primera
    // página en vez de dejarlo caer, que sería perderlo en silencio al guardar.
    const editables = marcadores.map((m) => ({ ...m, pagina: Math.max(m.pagina, 0) }));
    return (
      <div class="flex flex-col gap-1 p-1">
        {marcadores.length === 0 ? (
          <p class="text-text-subtle p-2 text-xs">{t('pdf.outline.empty')}</p>
        ) : (
          <ul class="m-0 flex list-none flex-col gap-0.5 p-0">
            {marcadores.map((m, i) => (
              <li key={i}>
                {m.pagina >= 0 ? (
                  <button
                    type="button"
                    onClick={() => onIrA(m.pagina + 1, false, m.altura)}
                    // La sangría va en estilo y no en clase porque el nivel es un dato
                    // del documento: una clase por nivel obligaría a inventar un tope.
                    style={{ paddingInlineStart: `${0.5 + Math.min(m.nivel, 6) * 0.75}rem` }}
                    class="text-text hover:bg-bg-subtle sytue-focus-ring flex w-full items-baseline justify-between gap-2 rounded px-2 py-1 text-left text-xs"
                  >
                    <span class="min-w-0 truncate">{m.titulo}</span>
                    <span class="text-text-subtle text-2xs shrink-0 tabular-nums">
                      {m.pagina + 1}
                    </span>
                  </button>
                ) : (
                  <span
                    style={{ paddingInlineStart: `${0.5 + Math.min(m.nivel, 6) * 0.75}rem` }}
                    class="text-text-subtle flex w-full px-2 py-1 text-xs"
                    title={t('pdf.outline.noTarget')}
                  >
                    <span class="min-w-0 truncate">{m.titulo}</span>
                  </span>
                )}
              </li>
            ))}
          </ul>
        )}
        <button
          type="button"
          onClick={() => {
            setBorrador(editables);
            setNotas([]);
          }}
          class="border-border text-text hover:bg-bg-subtle sytue-focus-ring rounded-control mt-1 border px-2 py-1.5 text-xs font-medium"
        >
          {t(marcadores.length === 0 ? 'pdf.outline.create' : 'pdf.outline.edit')}
        </button>
        <CrearDesdeTitulos
          t={t}
          path={path}
          clave={clave}
          marcadores={editables}
          total={total}
          trabajando={trabajando}
          onPropuesta={(p) => {
            setBorrador(p.marcadores);
            setNotas(p.notas);
          }}
        />
        {marcadores.length > 0 && (
          <PonerPaginaDeIndice t={t} total={total} trabajando={trabajando} onAplicar={onAplicar} />
        )}
        {conNombre}
        {losArticulos}
      </div>
    );
  }

  return (
    <div class="flex flex-col gap-1 p-1">
      {notas.length > 0 && (
        // El botón que lo ha pedido ya no está: el foco pasa a lo que se ha hallado.
        <div
          tabIndex={-1}
          ref={enfocar}
          class="text-text-muted sytue-focus-ring flex flex-col gap-1 rounded px-1 text-xs"
        >
          {notas.map((n) => (
            <p key={n} class="m-0">
              {n}
            </p>
          ))}
        </div>
      )}
      <ul class="m-0 flex list-none flex-col gap-1 p-0">
        {borrador.map((m, i) => (
          <li
            key={i}
            style={{ paddingInlineStart: `${Math.min(m.nivel, 6) * 0.6}rem` }}
            // En el móvil los botones miden 44 px y al título le quedaban cinco letras.
            class="flex items-center gap-1 max-lg:flex-wrap"
          >
            <input
              value={m.titulo}
              title={m.titulo}
              onInput={(e) => cambiar(i, { titulo: (e.target as HTMLInputElement).value })}
              placeholder={t('pdf.outline.titlePlaceholder')}
              aria-label={t('pdf.outline.titlePlaceholder')}
              class="border-border bg-surface text-text sytue-focus-ring min-w-0 flex-1 rounded border px-1.5 py-1 text-xs max-lg:basis-full"
            />
            {/* La página es un número y se escribe: el que ordena un índice de
                cien entradas no quiere navegar a cada una para fijarla. */}
            <input
              type="number"
              min={1}
              max={total}
              value={m.pagina + 1}
              onInput={(e) => {
                const n = Number((e.target as HTMLInputElement).value);
                // La altura era de la página de antes.
                if (Number.isFinite(n))
                  cambiar(i, { pagina: Math.min(Math.max(n, 1), total) - 1, altura: undefined });
              }}
              aria-label={t('pdf.outline.pageLabel')}
              class="border-border bg-surface text-text sytue-focus-ring w-12 shrink-0 rounded border px-1 py-1 text-xs tabular-nums"
            />
            <button
              type="button"
              onClick={() => cambiar(i, { nivel: Math.max(m.nivel - 1, 0) })}
              disabled={m.nivel === 0}
              title={t('pdf.outline.outdent')}
              aria-label={t('pdf.outline.outdent')}
              class="text-text-muted hover:bg-bg-subtle sytue-focus-ring shrink-0 rounded px-1.5 py-1 text-xs disabled:opacity-30"
            >
              ⇤
            </button>
            <button
              type="button"
              // El primero no puede sangrarse: un hijo sin padre encima no existe
              // en el árbol, y el motor lo corregiría por su cuenta. Sin fila
              // anterior el nivel del padre es -1, que deja el botón apagado.
              onClick={() =>
                cambiar(i, { nivel: Math.min(m.nivel + 1, (borrador[i - 1]?.nivel ?? -1) + 1) })
              }
              disabled={i === 0 || m.nivel > (borrador[i - 1]?.nivel ?? -1)}
              title={t('pdf.outline.indent')}
              aria-label={t('pdf.outline.indent')}
              class="text-text-muted hover:bg-bg-subtle sytue-focus-ring shrink-0 rounded px-1.5 py-1 text-xs disabled:opacity-30"
            >
              ⇥
            </button>
            <button
              type="button"
              onClick={() => setBorrador((b) => b?.filter((_, j) => j !== i) ?? null)}
              title={t('pdf.outline.remove')}
              aria-label={t('pdf.outline.remove')}
              class="text-danger-text hover:bg-bg-subtle sytue-focus-ring shrink-0 rounded px-1.5 py-1 text-xs"
            >
              ✕
            </button>
          </li>
        ))}
      </ul>

      <button
        type="button"
        onClick={() =>
          setBorrador((b) => [
            ...(b ?? []),
            // El nuevo hereda el nivel del anterior: al listar los capítulos de
            // una sección seguida, sangrar cada uno a mano sería el trabajo.
            { titulo: '', pagina: paginaActual - 1, nivel: b?.[b.length - 1]?.nivel ?? 0 },
          ])
        }
        class="border-border text-text hover:bg-bg-subtle sytue-focus-ring rounded-control border px-2 py-1.5 text-xs font-medium"
      >
        {t('pdf.outline.addHere', { n: String(paginaActual) })}
      </button>

      <div class="flex gap-1">
        <button
          type="button"
          disabled={trabajando}
          onClick={() => {
            // Los sin título se caen aquí y no en el motor, para que lo que se
            // guarda sea lo que se ve.
            const limpio = borrador.filter((m) => m.titulo.trim() !== '');
            void onAplicar(
              { op: 'indice', datos: limpio, sufijo: t('pdf.suffix.outline') },
              t('pdf.saved.outline'),
            ).then((ok) => {
              if (ok) setBorrador(null);
            });
          }}
          class="bg-primary sytue-focus-ring rounded-control flex-1 px-2 py-1.5 text-xs font-medium text-[var(--sytue-on-primary)] hover:bg-[var(--sytue-primary-hover)] disabled:opacity-40"
        >
          {t('pdf.outline.save')}
        </button>
        <button
          type="button"
          onClick={() => setBorrador(null)}
          class="border-border text-text hover:bg-bg-subtle sytue-focus-ring rounded-control border px-2 py-1.5 text-xs"
        >
          {t('pdf.outline.cancel')}
        </button>
      </div>
      {/* Guardar deja copia: perder el índice que traía un documento ajeno no se
          recupera de otra forma. Decirlo antes, no después. */}
      <p class="text-text-subtle text-2xs px-1">{t('pdf.outline.savesCopy')}</p>
      {conNombre}
      {losArticulos}
    </div>
  );
}

/* ========================================================================== */
/*  Panel lateral                                                             */
/* ========================================================================== */

export function PanelLateral({
  t,
  panel,
  onPanel,
  contenido,
  svgs,
  paginaActual,
  sitio,
  articulos,
  onIrA,
  onCargarTexto,
  onAplicar,
  trabajando,
  path,
  clave,
  abierto,
  onCerrar,
  onMarcar,
  formulario,
  onElegirComentario,
  onEditarEnPagina,
  accesibilidad,
  repaso,
  onVerSitio,
  onVerEnTintas,
  onComparado,
}: {
  t: ReturnType<typeof docsT>;
  panel: PanelActivo;
  onPanel: (p: PanelActivo) => void;
  path: string;
  clave: string;
  contenido: Contenido;
  svgs: Record<number, string>;
  paginaActual: number;
  /** Lo que se está viendo, para darle un nombre. */
  sitio: () => SitioDeDestino;
  articulos: EnArticulos;
  onIrA: (n: number, callado?: boolean, altura?: number) => void;
  onCargarTexto: () => Promise<(Fragmento[] | null)[] | null>;
  onAplicar: Aplicar;
  trabajando: boolean;
  /** Solo cuenta por debajo de `lg`: más arriba el panel es una columna fija. */
  abierto: boolean;
  onCerrar: () => void;
  /** Marcas de censura que salen de buscar: se suman a las dibujadas. */
  onMarcar: (marcas: MarcaCensura[]) => void;
  /** Rellenar el formulario, lo mismo aquí que sobre la página. */
  formulario: FormularioEnPantalla;
  /** Elegirlo en su página, para moverlo o cambiarlo ahí. */
  onElegirComentario: (cual: number) => void;
  /** Con la herramienta de imágenes, sobre la página. */
  onEditarEnPagina: (herramienta: 'bloque' | 'imagen' | 'objetos') => void;
  accesibilidad: AccesibilidadEnPantalla;
  /** Repasar lo dudoso del OCR, si se ha pedido. */
  repaso?: RepasoEnPantalla | undefined;
  /** Si se ha pedido comprobarlo para imprenta, enseña un sitio de los que señala. */
  onVerSitio?: ((sitio: SitioDeImprenta | null) => void) | undefined;
  /** Se van a ver las hojas como saldrán impresas. */
  onVerEnTintas: () => void;
  /** Lo que sale de comparar lo que se firmó con lo que hay. */
  onComparado?: ((c: Comparado) => void) | undefined;
}) {
  useMobileBack(abierto, onCerrar, { anchoMaximo: '64rem', nivel: 1 });
  // Con el PDF en la bóveda no hay asistente: le mandaría al servidor el texto que
  // la bóveda existe para no enseñarle (ADR 0086).
  const fuente = useFuentePdf(path);
  const { local } = fuente;

  // Un documento escaneado no tiene ni una letra que buscar (ver `sinCapaDeTexto`).
  // Sin decirlo, buscar contestaba «0 resultados» para siempre.
  const sinCapaDeTexto = esEscaneo(contenido.paginas);

  const pestanas: { id: PanelActivo; clave: DocsKey; n: number }[] = [
    { id: 'miniaturas', clave: 'pdf.panel.pages', n: contenido.total },
    // Siempre presente, tenga índice o no: aquí es donde se CREA, y un escaneo
    // —la mitad de lo que se abre aquí— es justo el que no lo trae.
    { id: 'indice', clave: 'pdf.panel.outline', n: contenido.indice?.length ?? 0 },
    // Siempre, como el índice y por lo mismo: aquí es donde se ADJUNTA, y el PDF
    // al que se le quiere poner un fichero es justo el que todavía no lleva ninguno.
    {
      id: 'adjuntos',
      // En una cartera PDF los adjuntos son el documento: se llaman como ella.
      clave: contenido.portfolio ? 'pdf.panel.portfolio' : 'pdf.panel.attachments',
      n: (contenido.adjuntos?.length ?? 0) + (contenido.multimedia?.length ?? 0),
    },
    {
      id: 'comentarios',
      clave: 'pdf.panel.comments',
      n: (contenido.anotaciones ?? []).filter((a) => !a.grupo).length,
    },
    { id: 'campos', clave: 'pdf.panel.fields', n: contenido.campos?.length ?? 0 },
    { id: 'firmas', clave: 'pdf.panel.signatures', n: contenido.firmas?.length ?? 0 },
    { id: 'editar', clave: 'pdf.panel.edit', n: 0 },
    { id: 'accesibilidad', clave: 'accessibility.title', n: 0 },
    // Solo cuando se ha pedido: la mayoría de los documentos no tienen nada que repasar.
    ...(repaso ? [{ id: 'repaso' as const, clave: 'pdf.ocr.review.tab' as DocsKey, n: 0 }] : []),
    ...(onVerSitio ? [{ id: 'imprenta' as const, clave: 'pdf.press' as DocsKey, n: 0 }] : []),
    { id: 'buscar', clave: 'pdf.panel.search', n: 0 },
    // El asistente va EL ÚLTIMO. ANTES SE OCULTABA EN LOS ESCANEOS, porque sin
    // capa de texto no tenía de qué hablar; ahora es justo donde más sirve: la
    // pestaña ofrece leerlo con IA y a partir de ahí funciona igual que sobre un
    // PDF con texto. Un escaneo es la mitad de lo que se abre aquí.
    ...(local ? [] : [{ id: 'asistente' as const, clave: 'pdf.ai.tab' as DocsKey, n: 0 }]),
  ];

  // El aviso de que la tira de pestañas sigue: sin él, una fila que se desliza
  // parece terminar en el borde del panel. Por los dos lados y, con puntero, con las
  // flechas que la corren: la quinta pestaña se quedaba en «F…» bajo el difuminado.
  const {
    ref: refPestanas,
    queda: quedaPestanas,
    antes: antesPestanas,
  } = useScrollRestante<HTMLDivElement>();
  // Hay paneles que se abren desde otro sitio, y su pestaña puede no caber.
  useEffect(() => {
    const tira = refPestanas.current;
    const suya = tira?.querySelector<HTMLElement>('[aria-selected="true"]');
    if (tira && suya) revelarEnTira(tira, suya);
  }, [panel, abierto, refPestanas]);
  // Roving tabindex, flechas y enlace pestaña-panel (@sytue/ui): ver `useTablist`.
  const tl = useTablist(
    pestanas.map((p) => p.id),
    panel,
    onPanel,
  );

  return (
    <>
      {abierto && (
        // Tocar fuera cierra, que es lo que espera cualquiera con un panel
        // encima del contenido. Solo existe donde el panel flota.
        <button
          type="button"
          class="sytue-fade-in fixed inset-0 bg-[var(--sytue-overlay)] lg:hidden"
          style={{ zIndex: 'var(--z-overlay)' }}
          aria-label={t('pdf.close')}
          onClick={onCerrar}
        />
      )}
      <aside
        id="pdf-panel"
        aria-label={t('pdf.panel.title')}
        // El z sale de los tokens y no de la escala de Tailwind: la topbar de la Shell
        // es `sticky` a `--z-topbar` (1040) y mide 56 px, así que con `z-40` este cajón
        // —que es `inset-y-0`, o sea que arranca en y=0— se dibujaba DEBAJO de ella en
        // móvil y su botón de cerrar, de 44 px, quedaba entero tapado e inalcanzable.
        // Mismo patrón que el drawer de AppShell.
        class={`sytue-popover-surface sytue-sheet-corners border-border marco:overflow-clip flex w-72 shrink-0 flex-col border-r [--sytue-sheet-br:0px] [--sytue-sheet-tl:0px] [--sytue-sheet-tr:0px] max-lg:fixed max-lg:inset-y-0 max-lg:left-0 max-lg:z-[var(--z-modal)] max-lg:pt-[var(--sytue-safe-top,0px)] max-lg:pb-[var(--sytue-safe-bottom,0px)] max-lg:pl-[var(--sytue-safe-left,0px)] max-lg:shadow-xl max-lg:[--sytue-sheet-bl:0px] ${
          abierto ? '' : 'max-lg:hidden'
        }`}
      >
        <div class="border-border flex items-center justify-between border-b pr-1 pl-3 lg:hidden">
          <span class="text-text text-xs font-medium">{t('pdf.panel.title')}</span>
          <button
            type="button"
            onClick={onCerrar}
            aria-label={t('pdf.close')}
            class="text-text-muted hover:text-text sytue-focus-ring flex h-11 w-11 items-center justify-center rounded"
          >
            <Icon name="close" size={18} />
          </button>
        </div>
        {/* SE DESLIZA, no se reparte. Con `flex-1` los ocho rótulos —nueve con
            el asistente— no caben en los 288 px del panel: el ancho mínimo de cada
            botón es su texto, así que la fila desbordaba y «Buscar» se salía por
            el borde, en escritorio igual que en el teléfono. Cortar el texto con
            puntos suspensivos deja rótulos ilegibles de cuatro letras, así que se
            arrastra, como la cinta y como la tira de pestañas del editor. */}
        <div class="relative">
          {/* eslint-disable-next-line jsx-a11y/interactive-supports-focus -- el tablist no se enfoca: lo hace su pestaña activa (roving) */}
          <div
            ref={refPestanas}
            data-scroll-x
            class={cx(
              'border-border flex overflow-x-auto border-b',
              mascaraScrollX(antesPestanas, quedaPestanas),
            )}
            role="tablist"
            aria-label={t('pdf.panel.title')}
            onKeyDown={tl.onKeyDown}
          >
            {pestanas.map((p) => (
              <button
                key={p.id}
                type="button"
                {...tl.tab(p.id)}
                class={`sytue-focus-ring text-2xs shrink-0 px-2.5 py-2 font-medium whitespace-nowrap transition ${
                  panel === p.id
                    ? 'border-accent text-text border-b-2'
                    : 'text-text-muted hover:text-text border-b-2 border-transparent'
                }`}
              >
                {t(p.clave)}
                {p.n > 0 && <span class="text-text-subtle ml-1 tabular-nums">{p.n}</span>}
              </button>
            ))}
          </div>
          <FlechasTira
            tira={refPestanas}
            antes={antesPestanas}
            queda={quedaPestanas}
            fondo="bg-[var(--sytue-menu-surface)]"
          />
        </div>

        <div {...tl.panel} class="min-h-0 flex-1 overflow-auto p-2">
          {panel === 'indice' && (
            <Indice
              marcadores={contenido.indice ?? []}
              paginaActual={paginaActual}
              total={contenido.total}
              onIrA={onIrA}
              onAplicar={onAplicar}
              trabajando={trabajando}
              path={path}
              clave={clave}
              destinos={{ documento: contenido, total: contenido.destinos ?? 0, sitio }}
              articulos={articulos}
              t={t}
            />
          )}
          {panel === 'adjuntos' && (
            <>
              <Adjuntos
                adjuntos={contenido.adjuntos ?? []}
                portfolio={contenido.portfolio}
                path={path}
                clave={clave}
                onAplicar={onAplicar}
                trabajando={trabajando}
                t={t}
              />
              <ListaDeMultimedia
                medios={contenido.multimedia ?? []}
                sacar={(id) => fuente.multimedia(id, clave || undefined)}
                onIrA={onIrA}
                onQuitar={
                  trabajando
                    ? undefined
                    : (m) =>
                        void onAplicar(
                          { op: 'quitar-multimedia', campos: { multimedia: m.id } },
                          t('pdf.saved.objectRemoved'),
                        )
                }
                t={t}
              />
            </>
          )}
          {panel === 'miniaturas' && (
            <Miniaturas
              contenido={contenido}
              svgs={svgs}
              actual={paginaActual}
              onIrA={onIrA}
              t={t}
            />
          )}
          {panel === 'comentarios' && (
            <Comentarios
              contenido={contenido}
              path={path}
              clave={clave}
              onIrA={onIrA}
              onElegir={onElegirComentario}
              onAplicar={onAplicar}
              t={t}
              trabajando={trabajando}
            />
          )}
          {panel === 'campos' && (
            <Campos
              contenido={contenido}
              path={path}
              clave={clave}
              pagina={paginaActual}
              formulario={formulario}
              onAplicar={onAplicar}
              t={t}
              trabajando={trabajando}
            />
          )}
          {panel === 'firmas' && (
            <Firmas
              contenido={contenido}
              t={t}
              path={path}
              clave={clave}
              onAplicar={onAplicar}
              trabajando={trabajando}
              onComparado={onComparado}
            />
          )}
          {panel === 'editar' && (
            <Editar
              t={t}
              contenido={contenido}
              path={path}
              clave={clave}
              pagina={paginaActual}
              onAplicar={onAplicar}
              onEditarEnPagina={onEditarEnPagina}
              trabajando={trabajando}
            />
          )}
          {panel === 'accesibilidad' && (
            <PanelDeAccesibilidad
              {...accesibilidad}
              locale={documentLocale()}
              onIrA={onIrA}
              t={t}
            />
          )}
          {panel === 'repaso' && repaso && (
            <PanelDeRepaso
              {...repaso}
              path={path}
              clave={clave}
              contenido={contenido}
              svgs={svgs}
              paginaActual={paginaActual}
              t={t}
            />
          )}
          {panel === 'imprenta' && onVerSitio && (
            <PanelDeImprenta
              fuente={fuente}
              clave={clave}
              contenido={contenido}
              onVer={onVerSitio}
              pagina={paginaActual}
              onVerEnTintas={onVerEnTintas}
              onAplicar={onAplicar}
              trabajando={trabajando}
              locale={documentLocale()}
              t={t}
            />
          )}
          {panel === 'asistente' && !local && (
            <Asistente
              onCargarTexto={onCargarTexto}
              sinCapaDeTexto={sinCapaDeTexto}
              contenido={contenido}
              svgs={svgs}
              pagina={paginaActual}
              t={t}
            />
          )}
          {panel === 'buscar' && (
            <Buscar
              contenido={contenido}
              onIrA={onIrA}
              sinCapaDeTexto={sinCapaDeTexto}
              path={path}
              clave={clave}
              onAplicar={onAplicar}
              onMarcar={onMarcar}
              trabajando={trabajando}
              paginaActual={paginaActual}
              t={t}
            />
          )}
        </div>
      </aside>
    </>
  );
}

export function Miniaturas({
  contenido,
  svgs,
  actual,
  onIrA,
  t,
}: {
  contenido: Contenido;
  svgs: Record<number, string>;
  actual: number;
  onIrA: (n: number) => void;
  t: ReturnType<typeof docsT>;
}) {
  const nombre = useNombreDePagina();
  const lista = useRef<HTMLUListElement>(null);
  // Con el puntero dentro, quien manda es la persona: está mirando o arrastrando la
  // tira, y moverla bajo el ratón le quitaría la fila que iba a pulsar.
  const punteroDentroRef = useRef(false);
  // LA TIRA ACOMPAÑA A LA PÁGINA QUE SE LEE, como en Acrobat o Vista Previa: al bajar
  // por un documento largo la miniatura marcada se quedaba fuera de la vista. `nearest`
  // no mueve nada si ya se ve, y `scrollIntoView` desplaza sin tocar el foco, que sigue
  // donde estaba (en el documento, en la barra…).
  useEffect(() => {
    if (punteroDentroRef.current) return;
    const fila = lista.current?.querySelector<HTMLElement>(`[data-pagina="${actual}"]`);
    fila?.scrollIntoView?.({
      block: 'nearest',
      behavior: matchMedia('(prefers-reduced-motion: reduce)').matches ? 'auto' : 'smooth',
    });
  }, [actual]);
  return (
    <ul
      ref={lista}
      class="flex flex-col gap-2"
      onPointerEnter={() => {
        punteroDentroRef.current = true;
      }}
      onPointerLeave={() => {
        punteroDentroRef.current = false;
      }}
    >
      {contenido.paginas.map((p) => (
        <li key={p.numero}>
          <button
            type="button"
            data-pagina={p.numero}
            onClick={() => onIrA(p.numero)}
            aria-current={actual === p.numero}
            class={`sytue-focus-ring flex w-full gap-2 rounded-md p-1.5 text-left transition ${
              actual === p.numero ? 'bg-selected ring-border-strong ring-1' : 'hover:bg-bg-subtle'
            }`}
          >
            <span
              class="border-border relative block w-16 shrink-0 overflow-hidden border bg-white"
              style={{ aspectRatio: `${p.ancho} / ${p.alto}` }}
            >
              {svgs[p.numero] ? <CopiaDePagina sitio="mini" svg={svgs[p.numero]!} /> : null}
            </span>
            <span class="min-w-0 flex-1">
              <span class="text-text block truncate text-xs font-medium tabular-nums">
                {nombre(p.numero)}
              </span>
              {/* El extracto es lo que permite RECONOCER una página sin verla:
                  la portada, el anexo, la que hay que quitar. Solo el de las
                  páginas que el motor llegó a leer: de las demás no se sabe, y
                  «sin texto» sería mentir. */}
              {/* En la página actual, atenuado y no sutil: sobre `bg-selected` el sutil
                  se queda en 4,4:1 en oscuro (axe, certipdf-dark-1280, 2026-11-25), y la
                  paleta solo garantiza el atenuado sobre una fila seleccionada. */}
              {p.extracto !== undefined && (
                <span
                  class={`${actual === p.numero ? 'text-text-muted' : 'text-text-subtle'} text-2xs mt-0.5 line-clamp-3 block`}
                >
                  {extractoLegible(p.extracto) ?? t('pdf.page.noText')}
                </span>
              )}
            </span>
          </button>
        </li>
      ))}
    </ul>
  );
}

function Comentarios({
  contenido,
  path,
  clave,
  onIrA,
  onElegir,
  onAplicar,
  t,
  trabajando,
}: {
  contenido: Contenido;
  path: string;
  clave: string;
  onIrA: (n: number) => void;
  onElegir: (cual: number) => void;
  onAplicar: Aplicar;
  t: ReturnType<typeof docsT>;
  trabajando: boolean;
}) {
  const nombre = useNombreDePagina();
  const anots = contenido.anotaciones ?? [];
  // Antes de cualquier `return` condicional: aplanar funde las anotaciones en la
  // página y no se deshace, así que se pregunta con el diálogo de la casa.
  const { confirmar, dialogo: dialogoAplanar } = useConfirm();
  // Índice del comentario que se está respondiendo, y el borrador del texto.
  const [respondiendo, setRespondiendo] = useState<number | null>(null);
  const [replica, setReplica] = useState('');
  // El que se está corrigiendo: un comentario o una respuesta.
  const [corrigiendo, setCorrigiendo] = useState<number | null>(null);
  const corregir = (i: number) => (
    <TextoDeComentario
      t={t}
      texto={anots[i]?.texto ?? ''}
      trabajando={trabajando}
      onCerrar={() => setCorrigiendo(null)}
      onGuardar={(texto) =>
        void onAplicar(
          { op: 'cambiar-comentario', datos: [{ indice: i, texto }] },
          t('pdf.saved.annotated'),
        ).then((ok) => ok && setCorrigiendo(null))
      }
    />
  );
  const [busqueda, setBusqueda] = useState('');
  const [soloAbiertos, setSoloAbiertos] = useState(false);
  // Las respuestas se pintan DENTRO de su comentario, no como filas sueltas: es
  // lo que convierte una lista de notas en una conversación que se sigue.
  const replicasDe = new Map<number, number[]>();
  anots.forEach((a, i) => {
    if (a.respuesta_a === undefined || a.grupo) return;
    replicasDe.set(a.respuesta_a, [...(replicasDe.get(a.respuesta_a) ?? []), i]);
  });
  // Se filtra por lo que se ve —el texto y quién lo escribió—: con cuarenta
  // comentarios, la segunda vuelta es buscar los que quedan, no leerlos todos.
  // El índice `i` sigue siendo el REAL: filtrar la vista no puede cambiar a qué
  // comentario apunta responder o borrar.
  const visible = (a: AnotacionLeida): boolean => {
    if (soloAbiertos && (a.estado === 'Accepted' || a.estado === 'Completed')) return false;
    if (busqueda.trim() === '') return true;
    const q = busqueda.trim().toLowerCase();
    return contiene(a.texto ?? '', q) || contiene(a.autor ?? '', q);
  };
  // Un comentario cuya RÉPLICA casa con la búsqueda también sale: si no, buscar
  // una palabra escondería el hilo entero donde se dijo.
  const casaElHilo = (i: number): boolean =>
    visible(anots[i]!) || (replicasDe.get(i) ?? []).some((j) => visible(anots[j]!));

  if (anots.length === 0) {
    return (
      <>
        <p class="text-text-subtle p-3 text-xs">{t('pdf.comments.empty')}</p>
        <IntercambioDeComentarios {...{ path, clave, onAplicar, trabajando, t }} />
      </>
    );
  }
  const hilos = anots.map((_, i) => i).filter((i) => anots[i]?.respuesta_a === undefined);
  const mostrados = hilos.filter(casaElHilo);
  return (
    <>
      <div class="mb-1.5 flex flex-col gap-1">
        <input
          type="search"
          value={busqueda}
          onInput={(e) => setBusqueda((e.target as HTMLInputElement).value)}
          placeholder={t('pdf.comments.filter')}
          aria-label={t('pdf.comments.filter')}
          class="border-border bg-surface text-text sytue-focus-ring rounded border px-2 py-1 text-xs"
        />
        <label class="text-text-muted text-2xs flex items-center gap-1.5">
          <Checkbox
            checked={soloAbiertos}
            onChange={(e) => setSoloAbiertos((e.target as HTMLInputElement).checked)}
          />
          {t('pdf.comments.onlyOpen')}
        </label>
        {/* Cuántos se están viendo de cuántos hay: sin esto, un filtro que deja
            la lista corta se confunde con un documento con pocos comentarios. */}
        {mostrados.length !== hilos.length && (
          <span class="text-text-subtle text-2xs">
            {t('pdf.comments.showing', {
              n: String(mostrados.length),
              total: String(hilos.length),
            })}
          </span>
        )}
      </div>
      <ul class="flex flex-col gap-1.5">
        {anots.map((a, i) =>
          // Una respuesta ya sale bajo su comentario: repetirla arriba haría que
          // cada réplica se leyera dos veces.
          a.respuesta_a !== undefined || !casaElHilo(i) ? null : (
            <li key={i} class="border-border rounded-md border p-2">
              <div class="flex items-start gap-2">
                <span
                  class="mt-1 h-2.5 w-2.5 shrink-0 rounded-full"
                  style={{ backgroundColor: rgbAColor(a.color) }}
                  aria-hidden="true"
                />
                <div class="min-w-0 flex-1">
                  <p class="text-text-muted text-2xs">
                    {a.autor || t('pdf.comments.anonymous')} ·{' '}
                    {t('pdf.page.n', { n: nombre(a.pagina + 1) })}
                  </p>
                  {corrigiendo === i ? (
                    corregir(i)
                  ) : (
                    <p class="text-text mt-0.5 text-xs break-words whitespace-pre-wrap">
                      {a.texto || t(claveDeTipo(a.tipo))}
                    </p>
                  )}
                  {/* El estado va junto al comentario y no en un icono aparte:
                      revisar cuarenta es mirar cuáles quedan, y eso se hace de
                      un barrido por la columna. */}
                  {a.estado !== undefined && a.estado !== 'None' && (
                    <span
                      class={`text-2xs mt-1 inline-block rounded px-1.5 py-0.5 ${
                        a.estado === 'Accepted' || a.estado === 'Completed'
                          ? 'bg-success-bg text-success-text'
                          : 'bg-bg-subtle text-text-muted'
                      }`}
                    >
                      {t(`pdf.comments.state.${a.estado}`)}
                    </span>
                  )}
                </div>
              </div>
              <div class="mt-1.5 flex flex-wrap gap-2">
                <button
                  type="button"
                  class="text-primary-text sytue-focus-ring text-2xs rounded underline"
                  onClick={() => {
                    onIrA(a.pagina + 1);
                    onElegir(i);
                  }}
                >
                  {t('pdf.comments.goto')}
                </button>
                <button
                  type="button"
                  disabled={trabajando}
                  class="text-primary-text sytue-focus-ring text-2xs rounded underline disabled:opacity-40"
                  onClick={() => setCorrigiendo(corrigiendo === i ? null : i)}
                >
                  {t('pdf.comment.edit')}
                </button>
                <button
                  type="button"
                  disabled={trabajando}
                  class="text-danger-text sytue-focus-ring text-2xs rounded underline disabled:opacity-40"
                  onClick={() =>
                    void onAplicar(
                      { op: 'borrar-anotacion', campos: { indices: String(i) } },
                      t('pdf.saved.annotated'),
                    )
                  }
                >
                  {t('pdf.comments.delete')}
                </button>
                <button
                  type="button"
                  disabled={trabajando}
                  class="text-primary-text sytue-focus-ring text-2xs rounded underline disabled:opacity-40"
                  onClick={() => {
                    setRespondiendo(respondiendo === i ? null : i);
                    setReplica('');
                  }}
                >
                  {t('pdf.comments.reply')}
                </button>
                {/* Un `select` y no cuatro botones: son estados excluyentes y en
                    un teléfono cuatro no caben en la fila. */}
                <select
                  disabled={trabajando}
                  value={a.estado ?? 'None'}
                  onChange={(e) => {
                    void onAplicar(
                      {
                        op: 'marcar',
                        campos: { indice: i + 1, estado: (e.target as HTMLSelectElement).value },
                      },
                      t('pdf.saved.marked'),
                    );
                  }}
                  aria-label={t('pdf.comments.state.label')}
                  class="border-border bg-surface text-text-muted sytue-focus-ring text-2xs ml-auto rounded border px-1 py-0.5 disabled:opacity-40"
                >
                  {(['None', 'Accepted', 'Rejected', 'Cancelled', 'Completed'] as const).map(
                    (e) => (
                      <option key={e} value={e}>
                        {t(`pdf.comments.state.${e}`)}
                      </option>
                    ),
                  )}
                </select>
              </div>

              {(replicasDe.get(i) ?? []).map((j) => (
                <div key={j} class="border-border mt-1.5 ml-3 border-l pl-2">
                  <p class="text-text-muted text-2xs">
                    {anots[j]?.autor || t('pdf.comments.anonymous')}
                  </p>
                  {corrigiendo === j ? (
                    corregir(j)
                  ) : (
                    <p class="text-text mt-0.5 text-xs break-words whitespace-pre-wrap">
                      {anots[j]?.texto}
                    </p>
                  )}
                  <button
                    type="button"
                    disabled={trabajando}
                    class="text-primary-text sytue-focus-ring text-2xs block rounded underline disabled:opacity-40"
                    onClick={() => setCorrigiendo(corrigiendo === j ? null : j)}
                  >
                    {t('pdf.comment.edit')}
                  </button>
                </div>
              ))}

              {respondiendo === i && (
                <form
                  class="mt-1.5 flex flex-col gap-1"
                  onSubmit={(e) => {
                    e.preventDefault();
                    if (replica.trim() === '') return;
                    void onAplicar(
                      // 1-based: es lo que el motor espera y lo que el usuario ve.
                      { op: 'responder', campos: { indice: i + 1, texto: replica.trim() } },
                      t('pdf.saved.replied'),
                    ).then((ok) => {
                      if (ok) {
                        setRespondiendo(null);
                        setReplica('');
                      }
                    });
                  }}
                >
                  <textarea
                    required
                    rows={2}
                    autofocus
                    value={replica}
                    onInput={(e) => setReplica((e.target as HTMLTextAreaElement).value)}
                    placeholder={t('pdf.comments.replyPlaceholder')}
                    aria-label={t('pdf.comments.replyPlaceholder')}
                    class="border-border bg-surface text-text sytue-focus-ring rounded border px-1.5 py-1 text-xs"
                  />
                  <button
                    type="submit"
                    disabled={trabajando || replica.trim() === ''}
                    class="bg-primary sytue-focus-ring text-2xs self-start rounded px-2 py-1 font-medium text-[var(--sytue-on-primary)] hover:bg-[var(--sytue-primary-hover)] disabled:opacity-40"
                  >
                    {t('pdf.comments.send')}
                  </button>
                </form>
              )}
            </li>
          ),
        )}
      </ul>
      {/* Aplanar deja las anotaciones DIBUJADAS y ya no editables ni borrables.
          Es lo que se hace antes de mandar un documento fuera: quien lo reciba
          ve exactamente lo mismo aunque su visor no pinte anotaciones. */}
      <button
        type="button"
        disabled={trabajando}
        class="border-border text-text sytue-focus-ring rounded-control mt-2 border px-2 py-1.5 text-xs disabled:opacity-40"
        onClick={() => {
          void (async () => {
            const ok = await confirmar({
              mensaje: t('pdf.comments.flatten.confirm'),
              confirmLabel: t('pdf.comments.flatten'),
              tone: 'danger',
            });
            if (ok) {
              void onAplicar(
                { op: 'aplanar-anotaciones', sufijo: t('pdf.suffix.flattened') },
                t('pdf.saved.flattened'),
              );
            }
          })();
        }}
      >
        {t('pdf.comments.flatten')}
      </button>
      <IntercambioDeComentarios exportar {...{ path, clave, onAplicar, trabajando, t }} />
      {dialogoAplanar}
    </>
  );
}

/**
 * Llevar y traer los comentarios sin el documento: es como revisan varios un mismo PDF,
 * cada uno en su copia y con su lector. Los que ya están no se repiten.
 */
function IntercambioDeComentarios({
  path,
  clave,
  exportar = false,
  onAplicar,
  trabajando,
  t,
}: {
  path: string;
  clave: string;
  /** Hay comentarios que llevarse. */
  exportar?: boolean;
  onAplicar: Aplicar;
  trabajando: boolean;
  t: ReturnType<typeof docsT>;
}) {
  const fuente = useFuentePdf(path);
  const entrada = useRef<HTMLInputElement>(null);
  const boton =
    'border-border text-text sytue-focus-ring rounded-control border px-2 py-1.5 text-xs disabled:opacity-40';
  return (
    <div class="mt-2 flex flex-col gap-1.5">
      <div class="flex flex-wrap gap-2">
        {exportar && (
          <button
            type="button"
            disabled={trabajando}
            class={boton}
            onClick={() => {
              const nombre = (path.split('/').pop() ?? '').replace(/\.pdf$/i, '');
              void fuente
                .exportarComentarios(clave || undefined)
                .then((b) => descargarBlob(b, `${nombre}.fdf`))
                .catch(() => undefined);
            }}
          >
            {t('pdf.comments.export')}
          </button>
        )}
        <button
          type="button"
          disabled={trabajando}
          class={boton}
          onClick={() => entrada.current?.click()}
        >
          {t('pdf.comments.import')}
        </button>
      </div>
      <p class="text-text-subtle text-2xs">{t('pdf.comments.exchange')}</p>
      <input
        ref={entrada}
        type="file"
        accept={TIPOS_INTERCAMBIO}
        hidden
        tabIndex={-1}
        onChange={(e) => {
          const f = (e.target as HTMLInputElement).files?.[0];
          (e.target as HTMLInputElement).value = ''; // volver a elegir el MISMO fichero
          if (!f) return;
          void cuerpoDeIntercambio(f, comoDataURL).then((datos) =>
            onAplicar({ op: 'importar-comentarios', ...datos }, ''),
          );
        }}
      />
    </div>
  );
}

/** Lo que comparten el panel y la página para rellenar. */
export interface FormularioEnPantalla {
  relleno: Relleno;
  onGuardar: () => void;
  /** Llevar a un campo: a su página y, si se puede rellenar en ella, a él. */
  onIrA: (c: Campo) => void;
  /** Firmar dentro de un campo de firma vacío. Sin ella (la bóveda), no se ofrece. */
  onFirmar?: ((c: Campo) => void) | undefined;
  /** Pintar en la página de color lo que se puede rellenar. */
  resaltar: boolean;
  onResaltar: (si: boolean) => void;
}

function Campos({
  contenido,
  path,
  clave,
  pagina,
  formulario: { relleno, onGuardar, onIrA, onFirmar, resaltar, onResaltar },
  onAplicar,
  t,
  trabajando,
}: {
  contenido: Contenido;
  path: string;
  clave: string;
  /** Página que se está mirando: es sobre la que se propone. */
  pagina: number;
  formulario: FormularioEnPantalla;
  onAplicar: Aplicar;
  t: ReturnType<typeof docsT>;
  trabajando: boolean;
}) {
  const campos = (contenido.campos ?? []).filter((c) => c.tipo !== 'boton');
  // Los botones «Borrar» del propio impreso: su ResetForm hace lo que en Acrobat.
  const botonesRestablecer = (contenido.campos ?? []).filter(
    (c) => c.tipo === 'boton' && c.restablece,
  );
  const entradaDatos = useRef<HTMLInputElement>(null);
  const [hoja, setHoja] = useState<'reunir' | 'repartir' | null>(null);
  const fuente = useFuentePdf(path);
  // Antes de cualquier `return` condicional: aplanar destruye los campos
  // editables y se pregunta con el diálogo de la casa, no con el del navegador.
  const { confirmar, dialogo: dialogoAplanar } = useConfirm();

  // Un impreso SIN campos es justo donde la detección vale: es el caso de la
  // solicitud en papel escaneada, que tiene rayas y cuadraditos y ni un campo.
  if (campos.length === 0) {
    return <DetectarCampos path={path} clave={clave} pagina={pagina} onAplicar={onAplicar} t={t} />;
  }
  const puede = contenido.permisos.RellenarCampos || !contenido.permisos.SoloConClaveDeDueno;
  const nombres = new Set<string>();
  const deLaHoja = { t, path, clave, onCerrar: () => setHoja(null) };

  return (
    <form
      class="flex flex-col gap-2"
      onFocusOut={relleno.dejar}
      onSubmit={(e) => {
        e.preventDefault();
        onGuardar();
      }}
    >
      {!puede && (
        <p class="text-warning-text bg-warning-bg text-2xs rounded p-2">{t('pdf.blocked.fill')}</p>
      )}
      {contenido.xfa === 'dinamico' && (
        <InlineHelp tone="warning" live="off">
          {t('pdf.fields.xfaDynamic')}
        </InlineHelp>
      )}
      <label class="text-text flex items-center gap-2 text-xs">
        <Checkbox
          checked={resaltar}
          onChange={(e) => onResaltar((e.target as HTMLInputElement).checked)}
        />
        {t('pdf.fields.highlight')}
      </label>
      {campos.map((c, i) => {
        const repetido = nombres.has(c.nombre);
        nombres.add(c.nombre);
        return (
          <CampoVivo
            key={i}
            // Dos campos pueden llamarse igual: es el mismo valor en dos controles.
            id={`campo-${c.nombre}${repetido ? `-${i}` : ''}`}
            campo={c}
            relleno={relleno}
            onIrA={() => onIrA(c)}
            onFirmar={onFirmar && !trabajando ? () => onFirmar(c) : undefined}
            t={t}
          />
        );
      })}
      <div class="mt-1 flex gap-2">
        <button
          type="submit"
          disabled={trabajando}
          class="bg-primary sytue-focus-ring rounded-control flex-1 px-2 py-1.5 text-xs font-medium text-[var(--sytue-on-primary)] hover:bg-[var(--sytue-primary-hover)] disabled:opacity-40"
        >
          {t('pdf.fields.save')}
        </button>
        <button
          type="button"
          disabled={trabajando}
          onClick={() => {
            void fuente
              .exportarDatos(clave || undefined)
              .then((b) => descargarBlob(b, 'datos.xfdf'))
              .catch(() => undefined);
          }}
          class="border-border text-text sytue-focus-ring rounded-control border px-2 py-1.5 text-xs disabled:opacity-40"
        >
          {t('pdf.fields.export')}
        </button>
        <button
          type="button"
          disabled={trabajando}
          onClick={() => entradaDatos.current?.click()}
          class="border-border text-text sytue-focus-ring rounded-control border px-2 py-1.5 text-xs disabled:opacity-40"
        >
          {t('pdf.fields.import')}
        </button>
        <input
          ref={entradaDatos}
          type="file"
          accept={TIPOS_INTERCAMBIO}
          hidden
          tabIndex={-1}
          onChange={(e) => {
            const f = (e.target as HTMLInputElement).files?.[0];
            (e.target as HTMLInputElement).value = ''; // volver a elegir el MISMO fichero
            if (!f) return;
            void cuerpoDeIntercambio(f, comoDataURL).then((datos) =>
              onAplicar(
                { op: 'importar-datos', ...datos, sufijo: t('pdf.suffix.form') },
                t('pdf.fields.imported'),
                relleno.rechazar,
              ),
            );
          }}
        />
        <button
          type="button"
          disabled={trabajando}
          onClick={() => {
            void (async () => {
              const ok = await confirmar({
                titulo: t('pdf.fields.flatten.title'),
                mensaje: t('pdf.fields.flatten.confirm'),
                confirmLabel: t('pdf.fields.flatten'),
                tone: 'danger',
              });
              if (ok) {
                void onAplicar({ op: 'aplanar-formulario', sufijo: t('pdf.suffix.flattened') }, '');
              }
            })();
          }}
          class="border-border text-text sytue-focus-ring rounded-control border px-2 py-1.5 text-xs disabled:opacity-40"
        >
          {t('pdf.fields.flatten')}
        </button>
      </div>
      {/* Debajo de las acciones: «Restablecer» y los botones «Borrar» del propio
          impreso, cuyo ResetForm hace lo que en Acrobat. */}
      <div class="flex flex-wrap gap-2">
        {[
          { rotulo: t('pdf.fields.reset'), accion: {} },
          ...botonesRestablecer.map((b) => ({
            rotulo: b.etiqueta || b.sitios?.[0]?.rotulo || b.nombre.split('.').pop() || b.nombre,
            accion: b.restablece,
          })),
        ].map(({ rotulo, accion }, i) => (
          <button
            key={i}
            type="button"
            disabled={trabajando}
            onClick={() => relleno.restablecer(accion)}
            class="border-border text-text sytue-focus-ring rounded-control border px-2 py-1.5 text-xs disabled:opacity-40"
          >
            {rotulo}
          </button>
        ))}
        {(['reunir', 'repartir'] as const).map((que) => (
          <button
            key={que}
            type="button"
            disabled={trabajando}
            onClick={() => setHoja(que)}
            class="border-border text-text sytue-focus-ring rounded-control border px-2 py-1.5 text-xs disabled:opacity-40"
          >
            {t(que === 'reunir' ? 'pdf.data.gather' : 'pdf.data.fill')}
          </button>
        ))}
      </div>
      {dialogoAplanar}
      {hoja === 'reunir' && <ReunirDatos {...deLaHoja} />}
      {hoja === 'repartir' && <RepartirDatos {...deLaHoja} />}
    </form>
  );
}

/** Un campo del panel con lo escrito en él: se redibuja solo cuando cambia el suyo. */
function CampoVivo({
  relleno,
  ...p
}: { relleno: Relleno } & Omit<
  Parameters<typeof CampoEditable>[0],
  'valor' | 'onValor' | 'problema'
>) {
  return (
    <CampoEditable
      {...p}
      valor={useDelRelleno(relleno, () => relleno.valor(p.campo))}
      onValor={(v) => relleno.poner(p.campo, v)}
      problema={useDelRelleno(relleno, () => problemaDeCampo(p.campo, relleno, p.t))}
    />
  );
}

export function CampoEditable({
  campo,
  valor,
  onValor,
  onIrA,
  onFirmar,
  problema = '',
  id = `campo-${campo.nombre}`,
  t,
}: {
  id?: string;
  campo: Campo;
  valor: string;
  onValor: (v: string) => void;
  onIrA: () => void;
  /** En un campo de firma vacío: abrir «Firmar» con la firma dentro de él. */
  onFirmar?: (() => void) | undefined;
  /** Por qué no vale lo escrito, o vacío (`problemaDeCampo`). */
  problema?: string;
  t: ReturnType<typeof docsT>;
}) {
  const nombre = useNombreDePagina();
  const etiqueta = campo.etiqueta || campo.nombre;
  const pista = campo.formato?.ejemplo
    ? t('pdf.fields.hint', { example: campo.formato.ejemplo })
    : '';
  const ayuda = problema || pista ? `${id}-ayuda` : undefined;
  const comun =
    'border-border bg-surface text-text sytue-focus-ring w-full rounded-md border px-2 py-1 text-xs disabled:opacity-50' +
    (problema ? ' border-danger-text' : '');

  return (
    <div>
      <label for={id} class="text-text-muted text-2xs flex items-baseline justify-between gap-2">
        <span class="truncate">
          {etiqueta}
          {campo.obligatorio && <span class="text-danger-text ml-0.5">*</span>}
        </span>
        <button
          type="button"
          class="text-primary-text sytue-focus-ring shrink-0 underline"
          onClick={onIrA}
        >
          {t('pdf.page.n', { n: nombre(campo.pagina + 1) })}
        </button>
      </label>
      {campo.tipo === 'firma' ? (
        // Un campo de firma no se escribe: se firma, como en Foxit al pulsarlo. Ya
        // firmado, se dice; vacío, se ofrece firmar en él.
        campo.firma?.firmado ? (
          <p id={id} class="text-success-text text-xs">
            {t('pdf.fields.signed')}
          </p>
        ) : (
          <button
            id={id}
            type="button"
            disabled={!onFirmar || campo.solo_lectura}
            onClick={onFirmar}
            data-firmar-campo={campo.nombre}
            class="border-border text-text sytue-focus-ring w-full rounded-md border px-2 py-1 text-xs hover:bg-[var(--sytue-bg-subtle)] disabled:opacity-50"
          >
            {t('pdf.fields.signHere')}
          </button>
        )
      ) : campo.tipo === 'lista' && campo.multiple ? (
        // Varias a la vez: una casilla por opción. `valor` las lleva una por línea,
        // en el orden de la lista, que es como las lee y las escribe el motor.
        <div id={id} role="group" aria-label={etiqueta} class="mt-0.5 flex flex-col gap-1">
          {(campo.opciones ?? []).map((o) => (
            <label key={o} class="text-text flex items-center gap-2 text-xs">
              <Checkbox
                checked={elegidasDeLista(valor).includes(o)}
                disabled={campo.solo_lectura}
                onChange={(e) =>
                  onValor(
                    conOpcionDeLista(
                      campo.opciones ?? [],
                      valor,
                      o,
                      (e.target as HTMLInputElement).checked,
                    ),
                  )
                }
              />
              {o}
            </label>
          ))}
        </div>
      ) : campo.tipo === 'casilla' || (campo.tipo === 'opcion' && !campo.opciones?.length) ? (
        <label class="text-text mt-0.5 flex items-center gap-2 text-xs">
          <Checkbox
            id={id}
            checked={valor !== '' && valor !== 'Off'}
            disabled={campo.solo_lectura}
            onChange={(e) => onValor((e.target as HTMLInputElement).checked ? 'si' : '')}
          />
          {t('pdf.fields.checked')}
        </label>
      ) : campo.tipo === 'lista' ||
        (campo.tipo === 'desplegable' && !campo.editable) ||
        campo.tipo === 'opcion' ? (
        // Un grupo de radio con opciones es elegir una entre varias, igual que una
        // lista: como casilla solo se podía marcar la primera.
        <select
          id={id}
          value={valor}
          disabled={campo.solo_lectura}
          onChange={(e) => onValor((e.target as HTMLSelectElement).value)}
          class={comun}
        >
          <option value="">{t('pdf.fields.choose')}</option>
          {(campo.opciones ?? []).map((o) => (
            <option key={o} value={o}>
              {o}
            </option>
          ))}
        </select>
      ) : campo.varias_lineas ? (
        <textarea
          id={id}
          rows={3}
          value={valor}
          maxLength={campo.max_longitud || undefined}
          disabled={campo.solo_lectura}
          onInput={(e) => onValor((e.target as HTMLTextAreaElement).value)}
          aria-invalid={problema ? true : undefined}
          aria-describedby={ayuda}
          class={comun}
        />
      ) : (
        <>
          <input
            id={id}
            // Un desplegable en el que también se escribe.
            {...(campo.editable
              ? { list: `${id}-opciones` }
              : campo.contrasena
                ? { type: 'password' }
                : { type: 'text' })}
            value={valor}
            maxLength={campo.max_longitud || undefined}
            // Un campo calculado lo pone el motor al rellenar: escribir en él no sirve.
            disabled={campo.solo_lectura || campo.calculado}
            onInput={(e) => onValor((e.target as HTMLInputElement).value)}
            aria-invalid={problema ? true : undefined}
            aria-describedby={ayuda}
            class={comun}
          />
          {campo.editable && (
            <datalist id={`${id}-opciones`}>
              {(campo.opciones ?? []).map((o) => (
                <option key={o} value={o} />
              ))}
            </datalist>
          )}
        </>
      )}
      {problema ? (
        <p id={ayuda} role="alert" class="text-danger-text text-2xs mt-0.5">
          {problema}
        </p>
      ) : (
        pista && (
          <p id={ayuda} class="text-text-muted text-2xs mt-0.5">
            {pista}
          </p>
        )
      )}
    </div>
  );
}

/** Por qué no vale lo escrito en un campo, o vacío: lo que dijo el motor o, solo de lo que
 *  se ha cambiado, lo que se ve venir. De un valor que ya traía el documento no se avisa:
 *  sería pedir arreglar lo que nadie tocó. */
export function problemaDeCampo(
  c: Campo,
  relleno: Pick<Relleno, 'valor' | 'cambiado' | 'rechazo'>,
  t: ReturnType<typeof docsT>,
): string {
  const rechazo = relleno.rechazo();
  if (rechazo?.campo === c.nombre) return rechazo.aviso || t('pdf.fields.invalid');
  const reparo = relleno.cambiado(c) ? reparoDeValor(c.formato, relleno.valor(c)) : null;
  return reparo ? textoDeReparo(reparo, c, t) : '';
}

/** El aviso al vuelo, con el rango en el número del idioma de la pantalla. */
function textoDeReparo(reparo: Reparo, campo: Campo, t: ReturnType<typeof docsT>): string {
  const n = (v: number | undefined) => (v === undefined ? '' : v.toLocaleString(documentLocale()));
  const rango = { min: n(campo.formato?.minimo), max: n(campo.formato?.maximo) };
  switch (reparo) {
    case 'formato':
      return t('pdf.fields.invalid.format');
    case 'rango':
      return t('pdf.fields.invalid.range', rango);
    case 'minimo':
      return t('pdf.fields.invalid.min', rango);
    case 'maximo':
      return t('pdf.fields.invalid.max', rango);
  }
}

export function Firmas({
  contenido,
  t,
  path,
  clave,
  onAplicar,
  trabajando,
  onComparado,
}: {
  contenido: Contenido;
  t: ReturnType<typeof docsT>;
  path: string;
  clave: string;
  onAplicar: Aplicar;
  trabajando: boolean;
  /** Lo que sale de comparar lo que se firmó con lo que hay. */
  onComparado: ((c: Comparado) => void) | undefined;
}) {
  const firmas = contenido.firmas ?? [];
  const [informe, setInforme] = useState<InformeVerificacion | null>(null);
  const [estado, setEstado] = useState<'listo' | 'trabajando' | 'error'>('listo');
  /** La firma con la que se está comparando, contada desde uno; 0, ninguna. */
  const [comparando, setComparando] = useState(0);
  const [alComparar, setAlComparar] = useState('');
  const enCurso = useRef<Comparador | null>(null);
  const fuente = useFuentePdf(path);

  // Otro documento, otro informe: el de uno no puede quedar pegado al siguiente. Y
  // el mismo documento vuelto a leer (tras añadirle la validación a largo plazo)
  // tampoco: el informe de antes ya no dice lo que hay dentro.
  useEffect(() => {
    setInforme(null);
    setEstado('listo');
    setComparando(0);
    setAlComparar('');
    // Lo que se estuviera comparando ya no es de este, o ya no se mira.
    return () => {
      enCurso.current = null;
    };
  }, [path, contenido]);

  // Con el PDF en la bóveda no: la revocación se pregunta desde el servidor, que no
  // ve el documento (ADR 0086).
  const ltv = !fuente.local && (
    <ValidacionLargoPlazo t={t} onAplicar={onAplicar} trabajando={trabajando} />
  );

  // Verificar cuesta —cada firma resume el fichero entero—, así que es un botón
  // y no algo que corra al abrir el panel.
  const verificar = () => {
    setEstado('trabajando');
    fuente
      .verificar(clave || undefined)
      .then((r) => {
        setInforme(r);
        setEstado('listo');
      })
      .catch(() => setEstado('error'));
  };

  const compararConFirma = async (firma: number) => {
    const con = fuente.compararCon({ firma }, clave);
    enCurso.current = con;
    setComparando(firma);
    setAlComparar('');
    try {
      const r = await con.comparar();
      if (enCurso.current !== con) return;
      setComparando(0);
      onComparado?.({ con, nombre: t('pdf.compare.signed'), firmado: true, ...r });
    } catch (e) {
      if (enCurso.current !== con) return;
      setComparando(0);
      setAlComparar(mensajeDeError(e, t, 'pdf.compare.failed'));
    }
  };

  if (informe?.firmas?.length) {
    // Con la lista de la UE activada, su línea dice de cuándo es la copia (o que
    // aún no hay ninguna y no se ha usado) en lugar del «sin lista de confianza».
    const listaUE = avisoDeListaUE(informe.lista_ue, documentLocale());
    const fuera = informe.lista_ue?.fuera ?? [];
    return (
      <div class="flex flex-col gap-2">
        {informe.firmas.map((f, i) => (
          <FirmaVerificadaFicha
            key={i}
            f={f}
            t={t}
            onQueHaCambiado={
              onComparado && f.cambios.alcance !== 'ninguno'
                ? () => void compararConFirma(i + 1)
                : null
            }
            comparando={comparando === i + 1}
          />
        ))}
        {alComparar !== '' && (
          <p role="alert" class="text-danger-text text-xs">
            {alComparar}
          </p>
        )}
        {listaUE ? (
          <p class="text-text-muted text-2xs">{t(listaUE.clave, listaUE.vars)}</p>
        ) : (
          !informe.anclas && <p class="text-text-muted text-2xs">{t('pdf.verify.noAnchors')}</p>
        )}
        {fuera.length > 0 && (
          <p class="text-text-muted text-2xs">
            {t('pdf.verify.euList.out', { countries: fuera.join(', ') })}
          </p>
        )}
        <p class="text-text-subtle border-border text-2xs mt-1 border-t pt-2">
          {t(claveDelPieDeRevocacion(informe))}
        </p>
        {ltv}
      </div>
    );
  }

  return (
    <div class="flex flex-col gap-2">
      {firmas.length === 0 ? (
        <p class="text-text-subtle p-3 text-xs">{t('pdf.signatures.empty')}</p>
      ) : (
        <>
          {firmas.map((f, i) => (
            <div key={i} class="border-border rounded-md border p-2">
              <p class="text-text text-xs font-medium">{f.nombre || t('pdf.signatures.unnamed')}</p>
              {f.motivo && <p class="text-text-muted text-2xs">{f.motivo}</p>}
              {f.fecha && <p class="text-text-subtle text-2xs">{f.fecha}</p>}
              {/* Lo que de verdad hay que mirar: si la firma cubre el fichero
                  ENTERO. Si no, alguien añadió algo DESPUÉS de firmar y eso no
                  está firmado — que es el truco para colar una cláusula. */}
              <p class={`text-2xs mt-1 ${f.cubre_todo ? 'text-success-text' : 'text-danger-text'}`}>
                {f.cubre_todo ? t('pdf.signatures.covers') : t('pdf.signatures.partial')}
              </p>
            </div>
          ))}
          <Button
            size="sm"
            variant="primary"
            onClick={verificar}
            disabled={estado === 'trabajando'}
          >
            {estado === 'trabajando' ? t('pdf.verify.running') : t('pdf.verify.run')}
          </Button>
          {estado === 'error' && (
            <p role="alert" class="text-danger-text text-xs">
              {t('pdf.verify.error')}
            </p>
          )}
          <p class="text-text-subtle border-border text-2xs mt-1 border-t pt-2">
            {t('pdf.signatures.disclaimer')}
          </p>
          {ltv}
        </>
      )}
    </div>
  );
}

/**
 * «Añadir validación a largo plazo», el botón de Acrobat y de Foxit: el servicio
 * anexa la cadena y la revocación de cada firma en un /DSS (PAdES B-LT) y, si hay
 * autoridad de sellado y se pide, un sello de documento que lo cubre (B-LTA). Lo
 * firmado no cambia —todo va detrás—, así que se queda en el mismo fichero.
 */
function ValidacionLargoPlazo({
  t,
  onAplicar,
  trabajando,
}: {
  t: ReturnType<typeof docsT>;
  onAplicar: Aplicar;
  trabajando: boolean;
}) {
  const [sello, setSello] = useState<SelloDisponible | null>(null);
  const [sellar, setSellar] = useState(false);

  // Si hay autoridad de sellado se sabe ANTES de pulsar: sin ella, la casilla no sale.
  useEffect(() => {
    const vida = new AbortController();
    void selloDisponible(vida.signal).then((s) => {
      if (!vida.signal.aborted) setSello(s);
    });
    return () => vida.abort();
  }, []);

  return (
    <section class="border-border flex flex-col gap-2 border-t pt-3">
      <h3 class="text-text text-xs font-medium">{t('pdf.ltv.title')}</h3>
      <p class="text-text-muted text-2xs">{t('pdf.ltv.help')}</p>
      {sello?.disponible && (
        <label class="text-text flex items-center gap-2 text-xs">
          <Checkbox
            checked={sellar}
            onChange={(e) => setSellar((e.target as HTMLInputElement).checked)}
          />
          {t('pdf.ltv.stamp', { authority: sello.autoridad })}
        </label>
      )}
      <Button
        size="sm"
        variant="secondary"
        disabled={trabajando}
        onClick={() =>
          void onAplicar(
            { op: 'validacion', ...(sellar ? { campos: { sellar: '1' } } : {}) },
            t('pdf.saved.annotated'),
          )
        }
      >
        {t('pdf.ltv.run')}
      </Button>
    </section>
  );
}

/** Una firma con su veredicto, el porqué y lo que se comprobó. El veredicto va
 *  en texto —no solo en color— y encabeza la ficha. */
function FirmaVerificadaFicha({
  f,
  t,
  onQueHaCambiado,
  comparando,
}: {
  f: FirmaVerificada;
  t: ReturnType<typeof docsT>;
  onQueHaCambiado: (() => void) | null;
  comparando: boolean;
}) {
  const locale = documentLocale();
  const tono = tonoDeVeredicto(f.veredicto);
  const color =
    tono === 'ok' ? 'text-success-text' : tono === 'peligro' ? 'text-danger-text' : 'text-text';
  const paginas = f.cambios.paginas ?? [];
  const comentarios = f.cambios.comentarios ?? [];
  // Quién respalda al firmante y a la autoridad del sello: la confianza sin su
  // porqué no deja distinguir unas anclas propias de la lista de la UE.
  const fuente = f.confianza === 'confiable' ? textoDeFuente(f.fuente_confianza) : null;
  const fuenteSello =
    f.sello?.integro && f.sello.confianza === 'confiable' ? textoDeFuente(f.sello.fuente) : null;
  return (
    <div class="border-border rounded-md border p-2">
      <p class={`text-xs font-medium ${color}`}>{t(claveDeVeredicto(f.veredicto))}</p>
      <p class="text-text text-xs font-medium break-words">
        {f.nombre || f.firmante?.sujeto || t('pdf.signatures.unnamed')}
      </p>
      {(f.motivos ?? []).map((m) => (
        <p key={m} class="text-text-muted text-2xs mt-0.5">
          {t(claveDeMotivo(m))}
        </p>
      ))}
      {f.firmante && (
        <>
          <p class="text-text-muted text-2xs mt-1 break-words">
            {t('pdf.verify.certificate', { subject: f.firmante.sujeto, issuer: f.firmante.emisor })}
          </p>
          <p class="text-text-subtle text-2xs">
            {t('pdf.verify.validity', {
              from: fechaCorta(f.firmante.desde, locale),
              to: fechaCorta(f.firmante.hasta, locale),
            })}
          </p>
        </>
      )}
      {fuente && (
        <p class="text-text-subtle text-2xs break-words">
          {t('pdf.verify.trust', { source: t(fuente.clave, fuente.vars) })}
        </p>
      )}
      {fuente && f.nivel === 'cualificada' && (
        <p class="text-text-muted text-2xs">{t('pdf.verify.qualified')}</p>
      )}
      {fuente && f.fuente_confianza?.copia_caducada && (
        <p class="text-text-muted text-2xs">
          {t('pdf.verify.source.stale', { country: f.fuente_confianza.pais ?? '' })}
        </p>
      )}
      <p class="text-text-subtle text-2xs">
        {f.sello?.integro
          ? t('pdf.verify.timestamp', {
              authority: f.sello.autoridad ?? '',
              date: fechaCorta(f.sello.fecha, locale),
            })
          : t('pdf.verify.noTimestamp')}
      </p>
      {fuenteSello && (
        <p class="text-text-subtle text-2xs break-words">
          {t('pdf.verify.trustTimestamp', { source: t(fuenteSello.clave, fuenteSello.vars) })}
        </p>
      )}
      {lineasDeRevocacion(f, locale).map((l) => (
        <p
          key={l.clave}
          class={`text-2xs ${l.tono === 'peligro' ? 'text-danger-text' : 'text-text-subtle'}`}
        >
          {t(l.clave, l.vars)}
        </p>
      ))}
      {f.cambios.alcance === 'permitidos' && comentarios.length === 0 && (
        <p class="text-text-subtle text-2xs">{t('pdf.verify.changesAllowed')}</p>
      )}
      {comentarios.length > 0 && (
        <p class="text-text-subtle text-2xs">
          {t('pdf.verify.changesComments', { pages: rangoDePaginas(comentarios) })}
        </p>
      )}
      {paginas.length > 0 && (
        <p class="text-danger-text text-2xs">
          {t('pdf.verify.changesPages', { pages: rangoDePaginas(paginas) })}
        </p>
      )}
      {(f.cambios.objetos ?? 0) > 0 && (
        <p class="text-danger-text text-2xs">{t('pdf.verify.changesObjects')}</p>
      )}
      {onQueHaCambiado && (
        <button
          type="button"
          onClick={onQueHaCambiado}
          disabled={comparando}
          class="border-border hover:bg-bg-subtle sytue-focus-ring rounded-control mt-2 flex min-h-[24px] items-center gap-1.5 border px-2 py-1 text-xs disabled:opacity-60"
        >
          {comparando && <Spinner size={12} />}
          {t('pdf.compare.sinceSigned')}
        </button>
      )}
    </div>
  );
}

/**
 * El asistente de CertiPDF: preguntar sobre el documento sin leerlo entero.
 *
 * REUTILIZA EL TEXTO DE LA BÚSQUEDA. `onCargarTexto` ya extrae el texto por
 * páginas —es lo que hace que buscar funcione— y pedirlo otra vez por otro
 * camino sería extraer dos veces el mismo PDF para la misma sesión.
 *
 * NO TOCA EL DOCUMENTO. Aquí no hay «aplicar»: un contrato o una factura no se
 * reescriben porque un modelo lo sugiera, y el resto del panel sí escribe. La
 * respuesta se lee y se copia; lo que se firma sigue siendo lo que hay.
 *
 * LA CITA DE PÁGINA ES PARTE DE LA RESPUESTA. Se le pide al modelo que diga en
 * qué página está lo que afirma: sobre un documento que se va a firmar, una
 * respuesta sin dónde comprobarla no sirve de nada.
 */
function Asistente({
  onCargarTexto,
  sinCapaDeTexto,
  contenido,
  svgs,
  pagina,
  t,
}: {
  onCargarTexto: () => Promise<(Fragmento[] | null)[] | null>;
  /** Un escaneo: no hay letras que extraer, hay que mirarlas. */
  sinCapaDeTexto: boolean;
  contenido: Contenido;
  svgs: Record<number, string>;
  pagina: number;
  t: ReturnType<typeof docsT>;
}) {
  const [pregunta, setPregunta] = useState('');
  /** El texto sacado del escaneo, si se ha leído. Vacío = aún no. */
  const [leido, setLeido] = useState('');
  const [leyendo, setLeyendo] = useState(0);
  const [respuesta, setRespuesta] = useState<Bloque[] | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);

  const preguntar = async (instruccion: string, accion: string): Promise<void> => {
    if (busy) return;
    setBusy(true);
    setError(null);
    setRespuesta(null);
    try {
      // En un escaneo el contexto es lo que se leyó con IA; en un PDF normal,
      // la capa de texto que ya extrae la búsqueda.
      if (sinCapaDeTexto) {
        if (leido === '') {
          setError(t('pdf.ai.readFirst'));
          return;
        }
        await preguntarCon(leido.slice(0, MAX_CONTEXTO_PDF), instruccion, accion);
        return;
      }
      const paginas = await onCargarTexto();
      if (!paginas) {
        setError(t('pdf.ai.failed'));
        return;
      }
      // El texto va CON EL NÚMERO DE PÁGINA delante, que es lo que permite luego
      // citarla. Y acotado: un PDF de trescientas páginas no cabe en el contexto
      // y mandarlo entero solo consigue que lo corte el servidor por su cuenta.
      let contexto = '';
      for (const [i, frags] of paginas.entries()) {
        const texto = (frags ?? [])
          .map((f) => f.texto)
          .join(' ')
          .trim();
        if (texto === '') continue;
        contexto += `\n\n[página ${i + 1}]\n${texto}`;
        if (contexto.length > MAX_CONTEXTO_PDF) break;
      }
      if (contexto.trim() === '') {
        setError(t('pdf.ai.noText'));
        return;
      }
      await preguntarCon(contexto.slice(0, MAX_CONTEXTO_PDF), instruccion, accion);
    } catch {
      setError(t('pdf.ai.failed'));
    } finally {
      setBusy(false);
    }
  };

  /** El envío en sí. Lo comparten el PDF con texto y el escaneo ya leído. */
  const preguntarCon = async (
    contexto: string,
    instruccion: string,
    accion: string,
  ): Promise<void> => {
    const res = await fetch('/docs/api/ai', {
      method: 'POST',
      headers: { 'content-type': 'application/json' },
      body: JSON.stringify({
        action: accion,
        instruction: instruccion,
        context: contexto,
        kind: 'pdf',
        modo: 'calidad',
      }),
    });
    const cuerpo: unknown = res.ok ? await res.json() : null;
    const salida =
      cuerpo !== null && typeof cuerpo === 'object' && 'text' in cuerpo
        ? String(cuerpo.text).trim()
        : '';
    if (salida === '') setError(t('pdf.ai.failed'));
    else setRespuesta(bloquesDe(salida));
  };

  /**
   * Leer el escaneo: cada página se rasteriza y se le pide al modelo que la
   * transcriba.
   *
   * UNA LLAMADA DE VISIÓN POR PÁGINA, Y SE PAGA, así que `paginasALeer` acota y
   * empieza por donde está mirando quien pregunta. Se leen en serie y no en
   * paralelo: doce peticiones de visión a la vez es lo que hace que el servicio
   * devuelva 429 y se pierdan las doce.
   */
  const leerEscaneo = async (): Promise<void> => {
    if (busy) return;
    setBusy(true);
    setError(null);
    setRespuesta(null);
    const paginas = paginasALeer(contenido.total, pagina);
    const salida: PaginaLeida[] = [];
    try {
      for (const [i, n] of paginas.entries()) {
        setLeyendo(Math.round(((i + 1) / paginas.length) * 100));
        const svg = svgs[n];
        const meta = contenido.paginas.find((x) => x.numero === n);
        if (!svg || !meta) continue;
        // JPEG y no PNG: es un escaneo, o sea una fotografía, y el PNG de una
        // página completa pesa varias veces más sin leerse mejor.
        const blob = await paginaComoImagen(svg, meta.ancho, meta.alto, {
          formato: 'jpeg',
          escala: 2,
        });
        const b64 = await base64De(blob);
        const res = await fetch('/docs/api/ai', {
          method: 'POST',
          headers: { 'content-type': 'application/json' },
          body: JSON.stringify({
            action: 'transcribir',
            instruction: INSTRUCCION_OCR,
            context: '',
            kind: 'pdf',
            modo: 'calidad',
            imagen: b64,
            imagenTipo: 'image/jpeg',
          }),
        });
        const cuerpo: unknown = res.ok ? await res.json() : null;
        const texto =
          cuerpo !== null && typeof cuerpo === 'object' && 'text' in cuerpo
            ? String(cuerpo.text)
            : '';
        salida.push({ pagina: n, texto });
      }
      const junto = juntar(salida);
      if (!esLegible(junto)) {
        setError(t('pdf.ai.unreadable'));
        return;
      }
      setLeido(junto);
    } catch {
      setError(t('pdf.ai.failed'));
    } finally {
      setLeyendo(0);
      setBusy(false);
    }
  };

  return (
    <div class="flex flex-col gap-2">
      <p class="text-text-muted text-xs">{t('pdf.ai.hint')}</p>

      {/* EN UN ESCANEO, LEER ES EL PRIMER PASO Y SE DICE LO QUE CUESTA. Una
          pantalla que dispara doce consultas de pago sin avisar es una factura
          sorpresa; con el aviso, quien lo pulsa sabe a qué atenerse. */}
      {sinCapaDeTexto ? (
        <div class="border-border bg-bg-subtle flex flex-col gap-2 rounded-md border p-2">
          <p class="text-text-muted text-xs">{t('pdf.ai.readHint', { n: MAX_PAGINAS })}</p>
          {leido === '' ? (
            <Button size="sm" variant="primary" disabled={busy} onClick={() => void leerEscaneo()}>
              {leyendo > 0 ? t('pdf.ai.reading', { n: leyendo }) : t('pdf.ai.read')}
            </Button>
          ) : (
            <p class="text-success-text text-xs">{t('pdf.ai.readDone')}</p>
          )}
        </div>
      ) : null}

      <div class="flex flex-wrap gap-1">
        <Button
          size="sm"
          variant="secondary"
          disabled={busy}
          onClick={() => void preguntar(INSTRUCCION_RESUMEN, 'resumir')}
        >
          {t('pdf.ai.summarize')}
        </Button>
        <Button
          size="sm"
          variant="secondary"
          disabled={busy}
          onClick={() => void preguntar(INSTRUCCION_CLAVES, 'claves')}
        >
          {t('pdf.ai.key')}
        </Button>
      </div>
      <form
        class="flex gap-1"
        onSubmit={(e) => {
          e.preventDefault();
          const q = pregunta.trim();
          if (q !== '') void preguntar(`${INSTRUCCION_PREGUNTA}\n\nPregunta: ${q}`, 'preguntar');
        }}
      >
        <Input
          value={pregunta}
          placeholder={t('pdf.ai.askPlaceholder')}
          aria-label={t('pdf.ai.ask')}
          disabled={busy}
          onInput={(e) => setPregunta(e.currentTarget.value)}
        />
        <Button type="submit" size="sm" variant="primary" disabled={busy || pregunta.trim() === ''}>
          {t('pdf.ai.ask')}
        </Button>
      </form>

      {busy && (
        <p class="text-text-muted flex items-center gap-2 py-3 text-xs">
          <Spinner size={16} />
          {t('pdf.ai.working')}
        </p>
      )}
      {error !== null && (
        <p role="alert" class="text-danger-text text-xs">
          {error}
        </p>
      )}
      {respuesta !== null && (
        <div class="text-text flex flex-col gap-1.5 text-xs">
          {respuesta.map((b, i) => (
            <p
              key={i}
              class={b.tipo === 'li' ? 'flex gap-1.5' : b.tipo === 'p' ? '' : 'font-semibold'}
            >
              {b.tipo === 'li' && <span aria-hidden="true">•</span>}
              <span class="min-w-0">
                {b.trozos.map((tr, j) =>
                  tr.negrita ? (
                    <strong key={j}>{tr.texto}</strong>
                  ) : tr.cursiva ? (
                    <em key={j}>{tr.texto}</em>
                  ) : (
                    <span key={j}>{tr.texto}</span>
                  ),
                )}
              </span>
            </p>
          ))}
          <Button
            size="sm"
            variant="ghost"
            class="self-start"
            onClick={() => void navigator.clipboard.writeText(textoPlano(respuesta))}
          >
            {t('pdf.ai.copy')}
          </Button>
        </div>
      )}
    </div>
  );
}

/** Tope del texto que se manda. Un PDF largo no cabe y cortarlo aquí es honesto. */
const MAX_CONTEXTO_PDF = 60000;

/**
 * Blob → base64 sin la cabecera `data:`, que es lo que espera el BFF.
 *
 * Se comprueba el tipo en vez de convertir: `readAsDataURL` deja siempre una
 * cadena, pero el campo sirve también a `readAsArrayBuffer` y un `String()`
 * sobre un ArrayBuffer daría «[object ArrayBuffer]» y se mandaría eso como
 * imagen. Es el mismo descuido que ya se arregló en el lienzo de firma.
 */
function base64De(b: Blob): Promise<string> {
  return new Promise((res, rej) => {
    const r = new FileReader();
    r.onload = () => res(typeof r.result === 'string' ? (r.result.split(',')[1] ?? '') : '');
    r.onerror = () => rej(new Error('no se pudo leer la página'));
    r.readAsDataURL(b);
  });
}

/**
 * Lo que se le pide al modelo por cada página del escaneo.
 *
 * TRANSCRIBIR, NO RESUMIR: esto es la capa de texto que el documento no tiene, y
 * lo que salga de aquí es lo que luego se resume y se cita. Y se le prohíbe
 * rellenar lo ilegible, porque un escaneo torcido o con una mancha invita a
 * completar la frase: en un contrato, una cláusula inventada con aire de segura
 * es peor que un hueco.
 */
const INSTRUCCION_OCR =
  'Transcribe literalmente el texto de esta página escaneada, respetando el orden de lectura y los saltos de párrafo. ' +
  'No resumas, no corrijas y no completes lo que no se lea: marca lo ilegible con […]. ' +
  'Si la página no tiene texto, responde con una cadena vacía. Devuelve solo la transcripción.';

const INSTRUCCION_RESUMEN =
  'Resume este documento en un párrafo, en su mismo idioma. Di lo que dice, no de qué trata. Conserva los datos concretos (partes, fechas, importes, plazos). Devuelve solo el resumen.';

const INSTRUCCION_CLAVES =
  'Lista los puntos clave de este documento en como mucho ocho puntos, en su mismo idioma: partes, obligaciones, importes, fechas y plazos. Empieza cada punto con «- » y cita la página entre paréntesis. Devuelve solo la lista.';

const INSTRUCCION_PREGUNTA =
  'Responde a la pregunta usando SOLO este documento, en el idioma de la pregunta. Cita la página entre paréntesis. Si el documento no lo dice, responde exactamente que el documento no lo dice: no lo deduzcas ni lo completes con lo que sueles saber.';

/** Cuántas apariciones se enseñan en la lista; las demás se marcan igual. */
const MAX_LISTA_CENSURA = 200;

/**
 * «Buscar y censurar» de Foxit: el texto del buscador y los datos personales que se
 * marquen, en todo el documento. Lo encontrado se revisa en la lista —cada aparición con
 * su casilla— y pasa a ser marcas de censura sobre las páginas, las mismas que se dibujan
 * a mano: aquí no se destruye nada.
 */
function BuscarParaCensurar({
  consulta,
  buscar,
  onIrA,
  onMarcar,
  trabajando,
  t,
}: {
  consulta: string;
  buscar: (b: Record<string, unknown>) => Promise<ZonasEncontradas>;
  onIrA: (n: number) => void;
  onMarcar: (marcas: MarcaCensura[]) => void;
  trabajando: boolean;
  t: ReturnType<typeof docsT>;
}) {
  const nombre = useNombreDePagina();
  const [patrones, setPatrones] = useState<readonly PatronCensura[]>([]);
  const [entera, setEntera] = useState(false);
  const [buscando, setBuscando] = useState(false);
  const [hallado, setHallado] = useState<ZonasEncontradas | null>(null);
  const [descartadas, setDescartadas] = useState<ReadonlySet<number>>(new Set());
  const [fallo, setFallo] = useState(false);

  const pedir = () => {
    setBuscando(true);
    setFallo(false);
    setDescartadas(new Set());
    void buscar({
      textos: consulta.trim() === '' ? [] : [consulta],
      patrones,
      palabra_entera: entera,
    })
      .then(setHallado)
      .catch(() => {
        setHallado(null);
        setFallo(true);
      })
      .finally(() => setBuscando(false));
  };
  const encontradas = hallado?.coincidencias ?? [];
  const sinTexto = hallado?.sin_texto?.length ?? 0;
  const alto = 'flex min-h-[24px] items-center pointer-coarse:min-h-[max(44px,2.75rem)]';
  const casilla = `${alto} text-text gap-1.5 text-2xs`;

  return (
    <details class="border-border rounded-md border p-2" data-buscar-censurar>
      <summary class="text-text sytue-focus-ring cursor-pointer rounded text-xs leading-6 pointer-coarse:leading-[max(44px,2.75rem)]">
        {t('pdf.redactSearch.title')}
      </summary>
      <div class="mt-2 flex flex-col gap-1.5">
        <p class="text-text-subtle text-2xs">{t('pdf.redactSearch.help')}</p>
        {PATRONES_CENSURA.map((p) => (
          <label key={p} class={casilla}>
            <Checkbox
              checked={patrones.includes(p)}
              onChange={() =>
                setPatrones((ya) => (ya.includes(p) ? ya.filter((x) => x !== p) : [...ya, p]))
              }
            />
            {t(`pdf.redactSearch.${p}`)}
          </label>
        ))}
        <label class={casilla}>
          <Checkbox
            checked={entera}
            onChange={(e) => setEntera((e.target as HTMLInputElement).checked)}
          />
          {t('pdf.redactSearch.word')}
        </label>
        <button
          type="button"
          disabled={buscando || trabajando || (consulta.trim() === '' && patrones.length === 0)}
          onClick={pedir}
          class="border-border text-text sytue-focus-ring text-2xs rounded-control self-start border px-2 py-1 disabled:opacity-40"
        >
          {buscando ? t('pdf.replace.checking') : t('pdf.redactSearch.find')}
        </button>
        {fallo && (
          <p class="text-danger-text text-2xs" role="alert">
            {t('pdf.error.apply')}
          </p>
        )}
        {hallado && encontradas.length === 0 && (
          <div role="status">
            <EmptyState compact title={t('pdf.replace.none')} />
          </div>
        )}
        {/* Lo que no se ha podido mirar se dice: creer que se ha buscado en todo es la
            forma de mandar un nombre sin tapar. */}
        {sinTexto > 0 && (
          <InlineHelp tone="warning">{t('pdf.redactSearch.scanned', { n: sinTexto })}</InlineHelp>
        )}
        {hallado?.hay_mas && <InlineHelp tone="warning">{t('pdf.redactSearch.more')}</InlineHelp>}
        {encontradas.length > 0 && (
          <>
            <ul class="m-0 max-h-40 list-none space-y-1 overflow-auto p-0">
              {encontradas.slice(0, MAX_LISTA_CENSURA).map((c, i) => (
                <li key={i} class="bg-bg-subtle flex items-center gap-1.5 rounded-sm px-2 py-1">
                  <label class={`${alto} min-w-[24px]`}>
                    <Checkbox
                      checked={!descartadas.has(i)}
                      aria-label={`${t('pdf.page.n', { n: nombre(c.pagina + 1) })}: ${c.texto}`}
                      onChange={() =>
                        setDescartadas((ya) => {
                          const s = new Set(ya);
                          if (!s.delete(i)) s.add(i);
                          return s;
                        })
                      }
                    />
                  </label>
                  <button
                    type="button"
                    onClick={() => onIrA(c.pagina + 1)}
                    class="sytue-focus-ring text-primary-text text-2xs min-h-[24px] shrink-0 rounded underline"
                  >
                    {t('pdf.page.n', { n: nombre(c.pagina + 1) })}
                  </button>
                  <span class="text-text text-2xs min-w-0 truncate">{c.texto}</span>
                </li>
              ))}
              {encontradas.length > MAX_LISTA_CENSURA && (
                <li class="text-text-subtle text-2xs">+{encontradas.length - MAX_LISTA_CENSURA}</li>
              )}
            </ul>
            <button
              type="button"
              disabled={trabajando || descartadas.size === encontradas.length}
              onClick={() => {
                onMarcar(marcasDe(encontradas, descartadas));
                setHallado(null);
              }}
              class="bg-primary sytue-focus-ring rounded-control self-start px-3 py-1.5 text-xs font-medium text-[var(--sytue-on-primary)] hover:bg-[var(--sytue-primary-hover)] disabled:opacity-40"
            >
              {t('pdf.redactSearch.mark', { n: encontradas.length - descartadas.size })}
            </button>
          </>
        )}
      </div>
    </details>
  );
}

function Buscar({
  onIrA,
  sinCapaDeTexto,
  path,
  clave,
  onAplicar,
  onMarcar,
  trabajando,
  paginaActual,
  contenido,
  t,
}: {
  onIrA: (n: number) => void;
  sinCapaDeTexto: boolean;
  path: string;
  clave: string;
  onAplicar: Aplicar;
  onMarcar: (marcas: MarcaCensura[]) => void;
  trabajando: boolean;
  paginaActual: number;
  contenido: Contenido;
  t: ReturnType<typeof docsT>;
}) {
  const nombre = useNombreDePagina();
  const vista = useVista()!;
  const { busqueda, setBusqueda } = vista;
  const consulta = busqueda.texto;
  // Reemplazar cuelga de la búsqueda porque es la misma pregunta: primero se ve
  // qué hay, luego se decide qué cambiar.
  const [reemplazo, setReemplazo] = useState('');
  const [coincidencias, setCoincidencias] = useState<Coincidencia[] | null>(null);
  const [revisando, setRevisando] = useState(false);
  const campoRef = useRef<HTMLInputElement>(null);
  const fuente = useFuentePdf(path);

  // El foco entra en el campo al abrir la pestaña. Es lo que hace que Ctrl+F
  // sirva de algo: sin esto había que ir a buscar el recuadro con el ratón.
  useEffect(() => campoRef.current?.focus(), []);
  useEffect(() => () => setBusqueda(SIN_BUSQUEDA), [setBusqueda]);

  /** Pide qué cambiaría, sin cambiar nada. */
  const revisar = (): void => {
    if (consulta.trim() === '') return;
    setRevisando(true);
    void fuente
      .buscarTexto({ buscar: consulta, reemplazar: reemplazo }, clave || undefined)
      .then((r) => setCoincidencias(r.coincidencias ?? []))
      .catch(() => setCoincidencias([]))
      .finally(() => setRevisando(false));
  };

  const aplicarReemplazo = (): void => {
    void onAplicar(
      {
        op: 'reemplazar-texto',
        busqueda: { buscar: consulta, reemplazar: reemplazo },
        sufijo: t('pdf.suffix.edited'),
      },
      t('pdf.replace.done'),
    ).then(() => setCoincidencias(null));
  };

  const apretadas = (coincidencias ?? []).filter((c) => !c.cabe).length;

  return (
    <div class="flex flex-col gap-2">
      <input
        ref={campoRef}
        type="search"
        value={consulta}
        placeholder={t('pdf.search.placeholder')}
        aria-label={t('pdf.search.placeholder')}
        onInput={(e) => setBusqueda({ ...busqueda, texto: e.currentTarget.value, cual: undefined })}
        class="border-border bg-surface text-text sytue-focus-ring w-full rounded-md border px-2 py-1.5 text-xs"
      />
      <ResaltarHallazgos
        t={t}
        busqueda={busqueda}
        onBusqueda={setBusqueda}
        buscar={(b) => fuente.buscarZonas(b, clave || undefined)}
        contenido={contenido}
        paginaActual={paginaActual}
        onIrA={onIrA}
      />
      <button
        type="button"
        onClick={() => vista.setDialogo('buscarEnVarios')}
        class="border-border text-text sytue-focus-ring text-2xs rounded-control self-start border px-2 py-1 pointer-coarse:min-h-[max(44px,2.75rem)]"
      >
        {t('pdf.many.open')}
      </button>
      {sinCapaDeTexto && (
        <p class="text-warning-text bg-warning-bg text-2xs rounded p-2">
          {t('pdf.search.scanned')}
        </p>
      )}

      {/* Reemplazar en TODO el documento. Va aquí y no en un diálogo aparte
          porque es la misma pregunta que buscar, con una respuesta más. */}
      <details class="border-border rounded-md border p-2">
        <summary class="text-text sytue-focus-ring cursor-pointer rounded text-xs leading-6 pointer-coarse:leading-[max(44px,2.75rem)]">
          {t('pdf.replace.title')}
        </summary>
        <div class="mt-2 flex flex-col gap-1.5">
          <input
            type="text"
            value={reemplazo}
            placeholder={t('pdf.replace.placeholder')}
            aria-label={t('pdf.replace.placeholder')}
            onInput={(e) => setReemplazo((e.target as HTMLInputElement).value)}
            class="border-border bg-surface text-text sytue-focus-ring w-full rounded-md border px-2 py-1.5 text-xs"
          />
          <button
            type="button"
            disabled={revisando || trabajando || consulta.trim() === ''}
            onClick={revisar}
            class="border-border text-text sytue-focus-ring text-2xs rounded-control self-start border px-2 py-1 disabled:opacity-40"
          >
            {revisando ? t('pdf.replace.checking') : t('pdf.replace.check')}
          </button>

          {coincidencias !== null && coincidencias.length === 0 && (
            <p class="text-text-subtle text-2xs">{t('pdf.replace.none')}</p>
          )}
          {coincidencias !== null && coincidencias.length > 0 && (
            <>
              <p class="text-text text-2xs">
                {t('pdf.replace.found', { count: coincidencias.length })}
              </p>
              {/* Sin reflujo, un texto más largo se aprieta hasta que se nota.
                  Decirlo ANTES es la única forma honesta de ofrecer esto. */}
              {apretadas > 0 && (
                <p class="text-warning-text bg-warning-bg text-2xs rounded p-2">
                  {t('pdf.replace.tight', { count: apretadas })}
                </p>
              )}
              <ul class="m-0 max-h-40 list-none space-y-1 overflow-auto p-0">
                {coincidencias.slice(0, 40).map((c, i) => (
                  <li key={i} class="bg-bg-subtle rounded-sm px-2 py-1">
                    <button
                      type="button"
                      onClick={() => onIrA(c.pagina + 1)}
                      class="sytue-focus-ring text-primary-text text-2xs rounded underline"
                    >
                      {t('pdf.page.n', { n: nombre(c.pagina + 1) })}
                    </button>
                    <p class="text-text-subtle text-2xs truncate line-through">{c.antes}</p>
                    <p class={`text-2xs truncate ${c.cabe ? 'text-text' : 'text-warning-text'}`}>
                      {c.despues}
                    </p>
                  </li>
                ))}
              </ul>
              <button
                type="button"
                disabled={trabajando}
                onClick={aplicarReemplazo}
                class="bg-primary sytue-focus-ring rounded-control self-start px-3 py-1.5 text-xs font-medium text-[var(--sytue-on-primary)] hover:bg-[var(--sytue-primary-hover)] disabled:opacity-40"
              >
                {t('pdf.replace.apply', { count: coincidencias.length })}
              </button>
            </>
          )}
        </div>
      </details>
      <BuscarParaCensurar
        consulta={consulta}
        buscar={(b) => fuente.buscarZonas(b, clave || undefined)}
        onIrA={onIrA}
        onMarcar={onMarcar}
        trabajando={trabajando}
        t={t}
      />
      <ListaDeHallazgos t={t} anotaciones={contenido.anotaciones ?? []} onIrA={onIrA} />
    </div>
  );
}

/* ========================================================================== */
/*  Editar el contenido (ola P5)                                              */
/* ========================================================================== */

/**
 * Panel de edición: lo que hay en la página y sus herramientas, que es donde se cambia. Lo
 * PRIMERO, lo que no se podrá: que es una imagen, o que lleva una que no se sabe pintar.
 */
export function Editar({
  t,
  contenido,
  path,
  clave,
  pagina,
  onAplicar,
  onEditarEnPagina,
  trabajando,
}: {
  t: ReturnType<typeof docsT>;
  contenido: Contenido;
  path: string;
  clave: string;
  pagina: number;
  onAplicar: Aplicar;
  onEditarEnPagina: (herramienta: 'bloque' | 'imagen' | 'objetos') => void;
  trabajando: boolean;
}) {
  // Lo de esta página, o que no se pudo. Tras un cambio se sigue viendo lo de antes, sin poder
  // tocarlo, hasta que llega lo nuevo: si se quitara, el foco se perdería.
  const [mirado, setMirado] = useState<{
    pagina: number;
    contenido: Contenido;
    analisis: AnalisisEdicion | null;
  }>();
  const fuente = useFuentePdf(path);

  useEffect(() => {
    let vivo = true;
    void fuente
      .analizarEdicion(pagina, clave || undefined)
      .catch(() => null)
      .then((analisis) => {
        if (vivo) setMirado({ pagina, contenido, analisis });
      });
    return () => {
      vivo = false;
    };
  }, [fuente, pagina, clave, contenido]);

  if (mirado?.pagina !== pagina)
    return <p class="text-text-subtle p-3 text-xs">{t('pdf.edit.loading')}</p>;
  const { analisis } = mirado;
  if (!analisis) return <p class="text-text-subtle p-3 text-xs">{t('pdf.edit.failed')}</p>;

  const capas = analisis.capas ?? [];

  return (
    <div class="flex flex-col gap-3">
      {(analisis.avisos ?? []).flatMap((a) => {
        // Sin imágenes no es una escaneada: está en blanco, o es un dibujo.
        const clave =
          a === 'avisoSinTexto' && analisis.num_imagenes === 0 ? 'pdf.edit.noText' : AVISOS[a];
        return clave ? (
          <p key={a} class="text-warning-text bg-warning-bg text-2xs rounded p-2">
            {t(clave)}
          </p>
        ) : (
          []
        );
      })}

      {capas.length > 0 && (
        <CapasDelDocumento
          t={t}
          capas={capas}
          onAplicar={onAplicar}
          // Los números de las capas son los del documento que se leyó.
          trabajando={trabajando || mirado.contenido !== contenido}
        />
      )}

      <FilaDeEditar boton={t('pdf.tool.block')} onClick={() => onEditarEnPagina('bloque')}>
        {t('pdf.block.hint')}
      </FilaDeEditar>
      <FilaDeEditar boton={t('pdf.tool.image')} onClick={() => onEditarEnPagina('imagen')}>
        {t('pdf.edit.images')}: {analisis.num_imagenes}
      </FilaDeEditar>
      <FilaDeEditar boton={t('pdf.tool.objects')} onClick={() => onEditarEnPagina('objetos')}>
        {t('pdf.objects.hint')}
      </FilaDeEditar>
    </div>
  );
}

/** Lo que se cambia en la propia página, y el botón que pone su herramienta. */
function FilaDeEditar(p: { boton: string; onClick: () => void; children: ComponentChildren }) {
  return (
    <div class="border-border flex items-center justify-between gap-2 rounded-md border p-2 text-xs">
      <span class="text-text-muted">{p.children}</span>
      <button
        type="button"
        class="border-border text-text sytue-focus-ring text-2xs rounded-control shrink-0 border px-2 py-1"
        onClick={p.onClick}
      >
        {p.boton}
      </button>
    </div>
  );
}

/** Los avisos del motor que cuentan aquí: los demás son de cambiar el texto renglón a renglón. */
const AVISOS: Record<string, DocsKey> = {
  avisoSinTexto: 'pdf.edit.warn.noText',
  avisoImagenSinPintar: 'pdf.edit.warn.imageFormat',
};

/* ========================================================================== */
/*  Diálogos                                                                  */
/* ========================================================================== */

interface PropsDeDialogos {
  onCerrar: () => void;
  t: ReturnType<typeof docsT>;
  contenido: Contenido;
  path: string;
  clave: string;
  onAplicar: Aplicar;
  trabajando: boolean;
  /** Las páginas ya dibujadas. Exportar a imagen rasteriza ESTAS, sin volver a
   *  pedirlas: el navegador ya las tiene. */
  svgs: Record<number, string>;
  /** Tras volver a una versión anterior: el visor tiene que leer el documento otra vez. */
  onRestaurada: (version: number) => void;
  /** El idioma de las fechas del historial: esta isla no cuelga del contexto de la Shell. */
  locale?: Locale | undefined;
  /** El campo de firma vacío en el que se firma, si se abrió «Firmar» desde él. */
  campoAFirmar?: Campo | null | undefined;
  /** La página que se está mirando: insertar propone poner lo nuevo detrás de ella. */
  paginaActual: number;
  /** Repasar lo que se reconoció, si el documento se deja cambiar. */
  onRepasar?: (() => void) | undefined;
  /** Comprobarlo para imprenta, en su panel. */
  onImprenta?: (() => void) | undefined;
  /** Lo que sale de compararlo con otro. */
  onComparado?: ((c: Comparado) => void) | undefined;
}

export function Dialogos({ dialogo, ...p }: PropsDeDialogos & { dialogo: Dialogo }) {
  // Con `key`, un diálogo no se abre con el fallo del anterior.
  return dialogo && <DialogoAbierto key={dialogo} dialogo={dialogo} {...p} />;
}

function DialogoAbierto({
  dialogo,
  onCerrar,
  t,
  contenido,
  path,
  clave,
  onAplicar,
  trabajando,
  svgs,
  onRestaurada,
  locale,
  campoAFirmar,
  paginaActual,
  onRepasar,
  onImprenta,
  onComparado,
}: PropsDeDialogos & { dialogo: NonNullable<Dialogo> }) {
  // El pie del diálogo, donde las herramientas con formulario ponen «Cancelar» y
  // «Aplicar» (`BotonesDialogo`, por un portal): al final del cuerpo, en el teléfono
  // quedaban fuera de la vista. Las que no llevan esos botones no tienen pie.
  const [pie, setPie] = useState<HTMLDivElement | null>(null);
  // Todas cierran al salir bien. Si no, el diálogo se queda con lo escrito y el fallo se
  // dice en el pie, que se ve aunque el cuerpo esté desplazado.
  const { fallo, aplicar } = useAplicarYCerrar(t, onAplicar, onCerrar);
  const paso = usePaso();
  const conPie =
    dialogo === 'organizar' ||
    dialogo === 'cartera' ||
    dialogo === 'capas' ||
    dialogo === 'proteger' ||
    dialogo === 'firmar';

  // El `Modal` del sistema en vez de una capa propia: trae el foco atrapado
  // dentro, Escape, cerrar al pulsar fuera y —lo que más se notaba— DEVOLVER el
  // foco al botón que lo abrió. Con la capa a mano, cerrar «Proteger» con el
  // teclado dejaba el foco al principio de la página, tras el documento entero.
  return (
    <Modal
      open
      onClose={onCerrar}
      // «Firmar», como el menú que lo abre: el de la herramienta decía «Firmar con
      // certificado» también en «A mano» y «Desde imagen».
      title={
        paso?.titulo ??
        (dialogo === 'firmar' ? t('pdf.menu.sign') : t(`pdf.dialog.${dialogo}.title`))
      }
      size={dialogo === 'herramientas' ? 'lg' : 'md'}
      {...(conPie || fallo !== ''
        ? {
            footer: (
              <div class="flex w-full min-w-0 flex-col gap-2">
                {fallo !== '' && <InlineHelp tone="danger">{fallo}</InlineHelp>}
                {conPie && <div ref={setPie} />}
              </div>
            ),
          }
        : {})}
    >
      <PieDeHerramienta.Provider value={conPie ? pie : null}>
        <div class="text-sm">
          {paso?.guardar && (
            <p class="text-text-muted mb-3 text-xs">{t('pdf.actions.step.note')}</p>
          )}
          {dialogo === 'organizar' && (
            <Organizar
              t={t}
              total={contenido.total}
              actual={paginaActual}
              indice={contenido.indice ?? []}
              onAplicar={aplicar}
              onCerrar={onCerrar}
              trabajando={trabajando}
            />
          )}
          {dialogo === 'cartera' && (
            <CrearCartera t={t} onAplicar={aplicar} onCerrar={onCerrar} trabajando={trabajando} />
          )}
          {dialogo === 'capas' && (
            <Capas
              t={t}
              path={path}
              clave={clave}
              total={contenido.total}
              onAplicar={aplicar}
              onCerrar={onCerrar}
              trabajando={trabajando}
            />
          )}
          {dialogo === 'proteger' && (
            <Proteger
              t={t}
              path={path}
              clave={clave}
              contenido={contenido}
              onAplicar={aplicar}
              onCerrar={onCerrar}
              trabajando={trabajando}
            />
          )}
          {dialogo === 'firmar' && (
            <Firmar
              t={t}
              path={path}
              paginas={contenido.paginas}
              svgs={svgs}
              onAplicar={aplicar}
              onCerrar={onCerrar}
              trabajando={trabajando}
              campo={campoAFirmar ?? undefined}
            />
          )}
          {dialogo === 'pedirFirma' && <PedirFirma t={t} path={path} onCerrar={onCerrar} />}
          {dialogo === 'comparar' && onComparado && (
            <Comparar t={t} path={path} clave={clave} onComparado={onComparado} />
          )}
          {dialogo === 'versiones' && (
            <Versiones
              t={t}
              locale={locale}
              path={path}
              firmado={(contenido.firmas?.length ?? 0) > 0}
              onRestaurada={onRestaurada}
            />
          )}
          {dialogo === 'herramientas' && (
            <Herramientas
              t={t}
              path={path}
              clave={clave}
              onAplicar={aplicar}
              onCerrar={onCerrar}
              onRepasar={onRepasar}
              onImprenta={onImprenta}
              trabajando={trabajando}
              paginas={contenido.paginas}
              svgs={svgs}
            />
          )}
        </div>
      </PieDeHerramienta.Provider>
    </Modal>
  );
}

/**
 * Una opción de un control segmentado: un radio nativo oculto (`sr-only`) dentro de su
 * etiqueta, que es lo que se ve. Las flechas, el foco y lo que anuncia el lector de
 * pantalla los pone el navegador, y el aro lo pinta la etiqueta con su clase
 * `sytue-focus-ring-…-within`. Lo comparten «Organizar» y la posición de la firma.
 */
function OpcionSegmento({
  name,
  value,
  checked,
  onChange,
  class: cls,
  children,
}: {
  name: string;
  value?: string;
  checked: boolean;
  onChange: () => void;
  class: string;
  children: ComponentChildren;
}) {
  return (
    <label class={cls}>
      <input
        type="radio"
        name={name}
        value={value}
        class="sr-only"
        checked={checked}
        onChange={onChange}
      />
      {children}
    </label>
  );
}

/** Las operaciones de «Organizar», en su orden. */
const OPS_ORGANIZAR = ['extraer', 'borrar', 'rotar', 'combinar', 'insertar', 'reemplazar'] as const;

function Organizar({
  t,
  total,
  actual,
  indice,
  onAplicar,
  onCerrar,
  trabajando,
}: {
  t: ReturnType<typeof docsT>;
  total: number;
  actual: number;
  indice: Marcador[];
  onAplicar: Aplicar;
  onCerrar: () => void;
  trabajando: boolean;
}) {
  // En una acción, lo que se hace con cualquier documento: girarlo.
  const paso = usePaso();
  const [op, setOp] = useState<(typeof OPS_ORGANIZAR)[number]>(paso ? 'rotar' : 'extraer');
  const [origen, setOrigen] = useState<OrigenInsertar>('blank');
  const [tras, setTras] = useState(String(actual));
  const [cuantas, setCuantas] = useState('1');
  const [paginas, setPaginas] = useState(paso?.campos.paginas ?? '');
  const [grados, setGrados] = useState(Number(paso?.campos.grados ?? 90));
  // Insertar de ficheros y reemplazar: cuáles de sus páginas; vacío, todas.
  const [de, setDe] = useState('');
  const [conservar, setConservar] = useState(false);
  // Rutas de Drive de los PDF que se añaden DETRÁS del actual, una por línea.
  // Combinar no usa `paginas`: no se elige qué páginas, van todas y en el orden
  // en que se escriben, que es lo que hace predecible el resultado.
  const [otros, setOtros] = useState('');
  const rutas = otros
    .split('\n')
    .map((r) => r.trim())
    .filter((r) => r !== '');
  const tramos = tramosDelIndice(paso ? [] : indice, total);
  const conAlgunas = op === 'reemplazar' || (op === 'insertar' && origen === 'files');
  const conFicheros = op === 'combinar' || conAlgunas;
  const conPaginas = op === 'insertar' ? origen === 'copy' : op !== 'combinar';

  return (
    <form
      id={FORM_HERRAMIENTA}
      class="flex flex-col gap-3"
      onSubmit={(e) => {
        e.preventDefault();
        void onAplicar(
          {
            op: 'paginas',
            campos: {
              op,
              ...(op === 'insertar'
                ? camposDeInsertar(origen, tras, cuantas, paginas, de)
                : op === 'reemplazar'
                  ? camposDeReemplazar(paginas, de, conservar)
                  : op === 'combinar'
                    ? {}
                    : { paginas }),
              ...(op === 'rotar' ? { grados } : {}),
            },
            ...(conFicheros ? { rutas } : {}),
            sufijo: t(`pdf.suffix.${op}`),
          },
          '',
        );
      }}
    >
      {!paso && <p class="text-text-muted text-xs">{t('pdf.dialog.organizar.help', { total })}</p>}
      {/*
        Rejilla y no una fila: con la cuarta opción, en un teléfono de 320 px
        quedaban unos 58 px por botón —menos de 45 para el texto— y «Combinar» en
        alemán es «Zusammenführen». El alemán es el idioma de palabras más largas
        de los cinco y el que rompe estas filas. Dos por línea en el móvil, cuatro
        a partir de `sm`, e «Insertar» y «Reemplazar» en la fila de abajo.
      */}
      <fieldset hidden={paso !== null} class="grid grid-cols-2 gap-2 sm:grid-cols-4">
        <legend class="sr-only">{t('pdf.dialog.organizar.op')}</legend>
        {OPS_ORGANIZAR.map((o) => (
          <OpcionSegmento
            key={o}
            name="op"
            checked={op === o}
            onChange={() => setOp(o)}
            class={`sytue-focus-ring-within flex-1 cursor-pointer rounded-md border px-2 py-1.5 text-center text-xs ${
              op === o
                ? 'border-border-strong bg-selected text-text'
                : 'border-border text-text-muted'
            }`}
          >
            {t(`pdf.op.${o}`)}
          </OpcionSegmento>
        ))}
      </fieldset>
      {op === 'insertar' && (
        <>
          <label class="text-text-muted flex flex-col gap-1 text-xs">
            {t('pdf.insert.what')}
            <select
              value={origen}
              onChange={(e) => setOrigen((e.target as HTMLSelectElement).value as OrigenInsertar)}
              class="border-border bg-surface text-text sytue-focus-ring rounded-md border px-2 py-1.5 text-sm"
            >
              {ORIGENES_INSERTAR.map((o) => (
                <option key={o} value={o}>
                  {t(`pdf.insert.${o}`)}
                </option>
              ))}
            </select>
          </label>
          <label class="text-text-muted flex flex-col gap-1 text-xs">
            {t('pdf.insert.after')}
            <input
              required
              type="number"
              min={0}
              max={total}
              value={tras}
              onInput={(e) => setTras((e.target as HTMLInputElement).value)}
              class="border-border bg-surface text-text sytue-focus-ring rounded-md border px-2 py-1.5 text-sm"
            />
            <span class="text-text-subtle text-2xs">{t('pdf.insert.afterHint')}</span>
          </label>
          {origen === 'blank' && (
            <label class="text-text-muted flex flex-col gap-1 text-xs">
              {t('pdf.insert.count')}
              <input
                required
                type="number"
                min={1}
                max={100}
                value={cuantas}
                onInput={(e) => setCuantas((e.target as HTMLInputElement).value)}
                class="border-border bg-surface text-text sytue-focus-ring rounded-md border px-2 py-1.5 text-sm"
              />
            </label>
          )}
        </>
      )}
      {conPaginas && (
        <label class="text-text-muted flex flex-col gap-1 text-xs">
          {t(op === 'reemplazar' ? 'pdf.insert.replaced' : 'pdf.dialog.organizar.pages')}
          <input
            required={op !== 'rotar'}
            value={paginas}
            onInput={(e) => setPaginas((e.target as HTMLInputElement).value)}
            placeholder="1,3,5-8"
            class="border-border bg-surface text-text sytue-focus-ring rounded-md border px-2 py-1.5 text-sm"
          />
          {op === 'rotar' && (
            <span class="text-text-subtle text-2xs">{t('pdf.insert.fromHint')}</span>
          )}
          {/* Partir un libro por capítulos es lo que se quiere el 90 % de las
              veces que se divide, y contar a mano dónde empieza cada uno en un
              documento de doscientas páginas es el trabajo entero. */}
          {tramos.length > 1 && (
            <div class="mt-1 flex flex-col gap-1">
              <span class="text-text-subtle text-2xs">{t('pdf.split.byOutline')}</span>
              <div class="flex flex-wrap gap-1">
                {tramos.map((tr) => (
                  <button
                    key={tr.rango}
                    type="button"
                    onClick={() => setPaginas(tr.rango)}
                    title={`${tr.titulo} · ${tr.rango}`}
                    class={`border-border text-text-muted hover:bg-bg-subtle sytue-focus-ring text-2xs max-w-[14rem] truncate rounded border px-1.5 py-1 ${
                      paginas === tr.rango ? 'bg-selected text-text' : ''
                    }`}
                  >
                    {tr.titulo}
                    <span class="text-text-subtle ml-1 tabular-nums">{tr.rango}</span>
                  </button>
                ))}
              </div>
            </div>
          )}
        </label>
      )}
      {conFicheros && (
        // Combinar no pregunta páginas: van todas. Lo que necesita son los OTROS
        // ficheros, y el orden lo da el propio texto —el actual va primero—, así
        // que reordenar es mover una línea.
        <label class="text-text-muted flex flex-col gap-1 text-xs">
          {t(
            op === 'insertar'
              ? 'pdf.insert.filesList'
              : op === 'reemplazar'
                ? 'pdf.insert.newList'
                : 'pdf.dialog.organizar.others',
          )}
          <textarea
            required
            rows={3}
            value={otros}
            onInput={(e) => setOtros((e.target as HTMLTextAreaElement).value)}
            placeholder={'/Documentos/anexo-1.pdf\n/Fotos/recibo.jpg'}
            class="border-border bg-surface text-text sytue-focus-ring rounded-md border px-2 py-1.5 font-mono text-sm"
          />
          {op === 'combinar' && (
            <span class="text-text-subtle text-2xs">
              {t('pdf.dialog.organizar.othersHint', { n: rutas.length })}
            </span>
          )}
        </label>
      )}
      {conAlgunas && (
        <label class="text-text-muted flex flex-col gap-1 text-xs">
          {t('pdf.insert.from')}
          <input
            value={de}
            onInput={(e) => setDe((e.target as HTMLInputElement).value)}
            placeholder="1,3,5-8"
            class="border-border bg-surface text-text sytue-focus-ring rounded-md border px-2 py-1.5 text-sm"
          />
          <span class="text-text-subtle text-2xs">{t('pdf.insert.fromHint')}</span>
        </label>
      )}
      {op === 'reemplazar' && (
        <label class="text-text-muted flex items-center gap-2 text-xs">
          <Checkbox
            checked={conservar}
            onChange={(e) => setConservar((e.target as HTMLInputElement).checked)}
          />
          {t('pdf.insert.keep')}
        </label>
      )}
      {op === 'rotar' && (
        <label class="text-text-muted flex flex-col gap-1 text-xs">
          {t('pdf.dialog.organizar.degrees')}
          <select
            value={String(grados)}
            onChange={(e) => setGrados(Number((e.target as HTMLSelectElement).value))}
            class="border-border bg-surface text-text sytue-focus-ring rounded-md border px-2 py-1.5 text-sm"
          >
            <option value="90">90°</option>
            <option value="180">180°</option>
            <option value="270">270°</option>
          </select>
        </label>
      )}
      <p class="text-text-subtle text-2xs">{t('pdf.dialog.copyNote')}</p>
      <BotonesDialogo t={t} onCerrar={onCerrar} trabajando={trabajando} />
    </form>
  );
}

/**
 * «Crear → Portfolio PDF» de Foxit: el documento abierto y los ficheros de Drive que se
 * escriben, de cualquier tipo y tal cual, en una cartera nueva. Una línea sin «/» delante
 * es una carpeta de la cartera para los que la siguen (`ficherosDeCartera`). La portada
 * y las columnas van en el idioma de quien la crea —el motor no traduce— y se abre el
 * documento actual. En la bóveda no se ofrece: el servidor no ve sus ficheros.
 */
function CrearCartera({
  t,
  onAplicar,
  onCerrar,
  trabajando,
}: {
  t: ReturnType<typeof docsT>;
  onAplicar: Aplicar;
  onCerrar: () => void;
  trabajando: boolean;
}) {
  const [lista, setLista] = useState('');
  const cartera = ficherosDeCartera(lista);
  return (
    <form
      id={FORM_HERRAMIENTA}
      class="flex flex-col gap-3"
      onSubmit={(e) => {
        e.preventDefault();
        void onAplicar(
          {
            op: 'cartera',
            ...cartera,
            campos: {
              inicial: 1,
              titulo: t('pdf.portfolio.new.title'),
              aviso: t('pdf.portfolio.new.notice'),
              columnas: JSON.stringify([
                t('pdf.portfolio.col.name'),
                t('pdf.portfolio.col.description'),
                t('pdf.portfolio.col.modified'),
                t('pdf.portfolio.col.size'),
              ]),
            },
            sufijo: t('pdf.suffix.cartera'),
          },
          '',
        );
      }}
    >
      {/* Sin `required`: el documento abierto solo ya es una cartera. */}
      <label class="text-text-muted flex flex-col gap-1 text-xs">
        {t('pdf.dialog.cartera.files')}
        <textarea
          rows={5}
          value={lista}
          onInput={(e) => setLista((e.target as HTMLTextAreaElement).value)}
          placeholder={'/Documentos/anexo-1.pdf\nFacturas\n/Facturas/marzo.pdf\n/Fotos/recibo.jpg'}
          class="border-border bg-surface text-text sytue-focus-ring rounded-md border px-2 py-1.5 font-mono text-sm"
        />
        <span class="text-text-subtle text-2xs">
          {t('pdf.dialog.cartera.hint', { n: cartera.rutas.length })}
        </span>
      </label>
      <p class="text-text-subtle text-2xs">{t('pdf.dialog.copyNote')}</p>
      <BotonesDialogo t={t} onCerrar={onCerrar} trabajando={trabajando} />
    </form>
  );
}

function Capas({
  t,
  path,
  clave,
  total,
  onAplicar,
  onCerrar,
  trabajando,
}: {
  t: ReturnType<typeof docsT>;
  onAplicar: Aplicar;
  onCerrar: () => void;
  trabajando: boolean;
  total: number;
  path: string;
  clave: string;
}) {
  const paso = usePaso();
  const { op: queCapa, texto: escrito = '', nombre, ...suyas } = paso?.campos ?? {};
  const [opciones, setOpciones] = useState<Record<string, string>>(suyas);
  const [op, setOp] = useState<Capa>((queCapa as Capa | undefined) ?? 'marca-agua');
  const [texto, setTexto] = useState(escrito);
  const [fichero, setFichero] = useState<FicheroElegido | null>(
    nombre === undefined ? null : { nombre, datos: paso?.fichero ?? '' },
  );
  const [deFichero, setDeFichero] = useState(nombre !== undefined);
  const [cambiando, setCambiando] = useState<string>();
  const conFichero = deFichero && admiteFichero(op);

  // Lo que tenía pasa al formulario, y sus páginas, que se miran en el documento.
  const cambiar = (c: CapaPuesta | null) => {
    setCambiando(c?.id);
    if (!c?.campos) {
      // Para añadir una nueva no vale el fichero que ya llevaba la otra.
      setFichero((f) => (f?.datos ? f : null));
      return;
    }
    const { texto: escrito, nombre, ...resto } = c.campos;
    setDeFichero(nombre !== undefined);
    setFichero(nombre === undefined ? null : { nombre });
    setOp(c.clase as Capa);
    setTexto(escrito ?? '');
    setOpciones({ ...resto, paginas: c.paginas });
  };

  return (
    <form
      id={FORM_HERRAMIENTA}
      class="flex flex-col gap-3"
      onSubmit={(e) => {
        e.preventDefault();
        void onAplicar(
          {
            op: 'paginas',
            campos: {
              op,
              ...(conFichero ? { nombre: fichero?.nombre } : { texto }),
              ...camposDeCapa(op, opciones, conFichero),
              ...(cambiando ? { sustituye: cambiando } : {}),
            },
            ...(conFichero && fichero?.datos ? { fichero: fichero.datos } : {}),
            sufijo: t('pdf.suffix.stamped'),
          },
          '',
        );
      }}
    >
      {!paso && (
        <CapasPuestas
          t={t}
          path={path}
          clave={clave}
          trabajando={trabajando}
          cambiando={cambiando}
          onCambiar={cambiar}
          onQuitar={(ids) =>
            void onAplicar(
              {
                op: 'paginas',
                campos: { op: 'quitar-capas', capas: ids.join(',') },
                sufijo: t('pdf.suffix.unstamped'),
              },
              '',
            )
          }
        />
      )}
      {cambiando && (
        <p class="text-text-subtle text-2xs" role="status">
          {t('pdf.dialog.capas.changeNote')}
        </p>
      )}
      <label class="text-text-muted flex flex-col gap-1 text-xs">
        {t('pdf.dialog.capas.what')}
        <select
          value={op}
          onChange={(e) => setOp((e.target as HTMLSelectElement).value as Capa)}
          class="border-border bg-surface text-text sytue-focus-ring rounded-md border px-2 py-1.5 text-sm"
        >
          <option value="marca-agua">{t('pdf.op.watermark')}</option>
          <option value="fondo">{t('pdf.op.background')}</option>
          <option value="numerar">{t('pdf.op.number')}</option>
          <option value="bates">{t('pdf.op.bates')}</option>
          <option value="encabezado">{t('pdf.op.header')}</option>
          <option value="pie">{t('pdf.op.footer')}</option>
        </select>
      </label>
      {admiteFichero(op) && (
        <label class="text-text-muted flex flex-col gap-1 text-xs">
          {t('pdf.dialog.capas.source')}
          <select
            value={deFichero ? 'fichero' : 'texto'}
            onChange={(e) => setDeFichero(e.currentTarget.value === 'fichero')}
            class="border-border bg-surface text-text sytue-focus-ring rounded-md border px-2 py-1.5 text-sm"
          >
            <option value="texto">{t('pdf.dialog.capas.text')}</option>
            <option value="fichero">{t('pdf.dialog.capas.file')}</option>
          </select>
        </label>
      )}
      {conFichero ? (
        <FicheroDeCapa
          t={t}
          fichero={fichero}
          onFichero={(f) => {
            setFichero(f);
            setOpciones((o) => ({ ...o, hoja: '' }));
          }}
          hoja={opciones.hoja ?? ''}
          onHoja={(hoja) => setOpciones((o) => ({ ...o, hoja }))}
        />
      ) : (
        <label class="text-text-muted flex flex-col gap-1 text-xs">
          {op === 'numerar' || op === 'bates'
            ? t('pdf.dialog.capas.prefix')
            : t('pdf.dialog.capas.text')}
          <input
            required={op !== 'numerar' && op !== 'bates'}
            value={texto}
            onInput={(e) => setTexto((e.target as HTMLInputElement).value)}
            class="border-border bg-surface text-text sytue-focus-ring rounded-md border px-2 py-1.5 text-sm"
          />
        </label>
      )}
      {/* La diferencia entre los dos no está en el nombre sino en el resultado:
          por eso se dice ANTES de aplicarlo, no después. */}
      {admiteFichero(op) && (
        <p class="text-text-subtle text-2xs">
          {t(op === 'fondo' ? 'pdf.dialog.capas.backgroundNote' : 'pdf.dialog.capas.watermarkNote')}
        </p>
      )}
      <OpcionesDeCapa
        t={t}
        op={op}
        conFichero={conFichero}
        // De qué documentos serán no se sabe.
        total={paso ? TOPE_DE_PAGINAS : total}
        campos={opciones}
        onOpciones={setOpciones}
      />
      <p class="text-text-subtle text-2xs">{t('pdf.dialog.copyNote')}</p>
      <BotonesDialogo t={t} onCerrar={onCerrar} trabajando={trabajando} />
    </form>
  );
}

const PERMISOS = ['imprimir', 'copiar', 'modificar', 'anotar', 'rellenar', 'ensamblar'] as const;

/**
 * Las dos maneras de proteger, como en Acrobat y Foxit: con contraseña, o «con
 * certificado», que cifra el documento para unas personas concretas y lo abre cada
 * una con su `.p12`, sin una contraseña que haya que hacer llegar.
 */
type ModoProteger = 'contrasena' | 'certificado';
/**
 * Las pestañas de modo de los diálogos del PDF —firmar, proteger, comparar—: una tira que
 * se desliza, como las del panel lateral y `Tabs` de @sytue/ui. En el teléfono las cuatro
 * de «Firmar» no caben y, encogidas, partían el rótulo en dos líneas («A / mano»,
 * «Con mi aplicación / oficial»). Pareja en Fyne: `certipdf.pestanasDeModo`.
 */
function PestanasDeModo<M extends string>({
  modos,
  modo,
  tl,
  etiqueta,
  t,
}: {
  modos: readonly { id: M; clave: DocsKey }[];
  modo: M;
  tl: Tablist<M>;
  etiqueta: string;
  t: ReturnType<typeof docsT>;
}) {
  // Como la del panel: difuminado por los dos lados y, con puntero, sus flechas
  // («Con mi ap…» se cortaba en el diálogo de firmar del teléfono).
  const { ref, queda, antes } = useScrollRestante<HTMLDivElement>();
  return (
    <div class="relative">
      {/* eslint-disable-next-line jsx-a11y/interactive-supports-focus -- el tablist no se enfoca: lo hace su pestaña activa (roving) */}
      <div
        ref={ref}
        data-scroll-x
        class={cx(
          'border-border flex gap-1 overflow-x-auto border-b pb-2',
          mascaraScrollX(antes, queda),
        )}
        role="tablist"
        aria-label={etiqueta}
        onKeyDown={tl.onKeyDown}
      >
        {modos.map((m) => (
          <button
            key={m.id}
            type="button"
            {...tl.tab(m.id)}
            class={cx(
              'sytue-focus-ring rounded-control shrink-0 px-2.5 py-1 text-xs font-medium whitespace-nowrap transition-colors',
              modo === m.id
                ? 'bg-selected text-primary-text'
                : 'text-text-muted hover:bg-bg-subtle hover:text-text',
            )}
          >
            {t(m.clave)}
          </button>
        ))}
      </div>
      <FlechasTira
        tira={ref}
        antes={antes}
        queda={queda}
        fondo="bg-[var(--sytue-panel-surface,var(--sytue-surface))]"
      />
    </div>
  );
}

const MODOS_PROTEGER: { id: ModoProteger; clave: DocsKey }[] = [
  { id: 'contrasena', clave: 'pdf.dialog.proteger.modo.contrasena' },
  { id: 'certificado', clave: 'pdf.dialog.proteger.modo.certificado' },
];

/** Un destinatario: el fichero por su nombre (lo que la persona reconoce) y su PEM. */
interface Destinatario {
  nombre: string;
  pem: string;
}

function Proteger({
  t,
  path,
  clave,
  contenido,
  onAplicar,
  onCerrar,
  trabajando,
}: {
  t: ReturnType<typeof docsT>;
  path: string;
  clave: string;
  contenido: Contenido;
  onAplicar: Aplicar;
  onCerrar: () => void;
  trabajando: boolean;
}) {
  const [modo, setModo] = useState<ModoProteger>('contrasena');
  const [usuario, setUsuario] = useState('');
  const [dueno, setDueno] = useState('');
  const [destinatarios, setDestinatarios] = useState<Destinatario[]>([]);
  const [noEsCertificado, setNoEsCertificado] = useState('');
  const paso = usePaso();
  const [permitidos, setPermitidos] = useState<string[]>(
    paso?.campos.permisos?.split(',') ?? [...PERMISOS],
  );
  const tl = useTablist(
    MODOS_PROTEGER.map((m) => m.id),
    modo,
    setModo,
  );

  const anadirDestinatarios = (ficheros: File[]) => {
    setNoEsCertificado('');
    for (const f of ficheros) {
      void f.arrayBuffer().then((b) => {
        const pem = certificadosEnPEM(new Uint8Array(b));
        if (pem === null) {
          setNoEsCertificado(f.name);
          return;
        }
        // El mismo certificado dos veces sería un sobre repetido: se queda uno.
        setDestinatarios((prev) =>
          prev.some((d) => d.pem === pem) ? prev : [...prev, { nombre: f.name, pem }],
        );
      });
    }
  };

  const propiedades = (
    <PropiedadesDelDocumento
      t={t}
      contenido={contenido}
      onAplicar={onAplicar}
      trabajando={trabajando}
    />
  );
  if (paso?.op === 'metadatos') return propiedades;

  return (
    <div class="flex flex-col gap-4">
      {contenido.cifrado && !paso && (
        <div class="bg-info-bg text-info-text flex items-center justify-between gap-3 rounded-md p-2 text-xs">
          <span>{t('pdf.dialog.proteger.already')}</span>
          <button
            type="button"
            disabled={trabajando}
            onClick={() =>
              void onAplicar({ op: 'desproteger', sufijo: t('pdf.suffix.unprotected') }, '')
            }
            class="sytue-focus-ring shrink-0 underline"
          >
            {t('pdf.dialog.proteger.remove')}
          </button>
        </div>
      )}

      <form
        id={FORM_HERRAMIENTA}
        class="flex flex-col gap-3"
        onSubmit={(e) => {
          e.preventDefault();
          if (modo === 'certificado' && destinatarios.length === 0) return;
          const permisos = permitidos.join(',');
          void onAplicar(
            {
              op: 'proteger',
              // Una cosa u otra: el motor rechaza las dos a la vez.
              campos:
                modo === 'certificado'
                  ? { certificados: destinatarios.map((d) => d.pem).join(''), permisos }
                  : { usuario, dueno, permisos },
              sufijo: t('pdf.suffix.protected'),
            },
            '',
          );
        }}
      >
        {!paso && (
          <PestanasDeModo
            modos={MODOS_PROTEGER}
            modo={modo}
            tl={tl}
            etiqueta={t('pdf.dialog.proteger.title')}
            t={t}
          />
        )}

        <div {...(paso ? {} : tl.panel)} class="flex flex-col gap-3">
          {paso?.guardar ? (
            <p class="text-text text-xs">{t('pdf.actions.password.later')}</p>
          ) : modo === 'contrasena' ? (
            <>
              <label class="text-text-muted flex flex-col gap-1 text-xs">
                {t('pdf.dialog.proteger.userPassword')}
                <input
                  type="password"
                  autocomplete="new-password"
                  required={paso !== null && dueno === ''}
                  value={usuario}
                  onInput={(e) => setUsuario((e.target as HTMLInputElement).value)}
                  class="border-border bg-surface text-text sytue-focus-ring rounded-md border px-2 py-1.5 text-sm"
                />
                <span class="text-text-subtle text-2xs">{t('pdf.dialog.proteger.userHelp')}</span>
              </label>
              <label class="text-text-muted flex flex-col gap-1 text-xs">
                {t('pdf.dialog.proteger.ownerPassword')}
                <input
                  type="password"
                  value={dueno}
                  onInput={(e) => setDueno((e.target as HTMLInputElement).value)}
                  class="border-border bg-surface text-text sytue-focus-ring rounded-md border px-2 py-1.5 text-sm"
                />
              </label>
            </>
          ) : (
            <div class="flex flex-col gap-2">
              <label class="text-text-muted flex flex-col gap-1 text-xs">
                {t('pdf.dialog.proteger.recipients')}
                {/* `required` mientras no haya ninguno: sin destinatarios no hay a
                    quién cifrárselo, y lo dice el propio navegador al aplicar. */}
                <input
                  type="file"
                  multiple
                  accept=".cer,.crt,.pem,.der"
                  required={destinatarios.length === 0}
                  onChange={(e) => {
                    const input = e.target as HTMLInputElement;
                    anadirDestinatarios(Array.from(input.files ?? []));
                    // Vacío, para poder volver a elegir uno que se acaba de quitar.
                    input.value = '';
                  }}
                  class="sytue-focus-ring text-xs"
                />
                <span class="text-text-subtle text-2xs">
                  {t('pdf.dialog.proteger.recipientsHelp')}
                </span>
              </label>
              {noEsCertificado !== '' && (
                <p role="alert" class="text-danger-text text-2xs">
                  {t('pdf.dialog.proteger.notCertificate', { v: noEsCertificado })}
                </p>
              )}
              {destinatarios.length > 0 && (
                <ul class="flex flex-col gap-1" data-destinatarios>
                  {destinatarios.map((d) => (
                    <li
                      key={d.pem}
                      class="border-border text-text flex items-center justify-between gap-2 rounded-md border px-2 py-1 text-xs"
                    >
                      <span class="truncate">{d.nombre}</span>
                      <button
                        type="button"
                        aria-label={t('pdf.dialog.proteger.removeRecipient', { v: d.nombre })}
                        onClick={() =>
                          setDestinatarios((prev) => prev.filter((x) => x.pem !== d.pem))
                        }
                        class="text-text-muted hover:text-text sytue-focus-ring flex h-7 w-7 shrink-0 items-center justify-center rounded"
                      >
                        <Icon name="close" size={14} />
                      </button>
                    </li>
                  ))}
                </ul>
              )}
            </div>
          )}
        </div>
        <fieldset class="flex flex-wrap gap-2">
          <legend class="text-text-muted mb-1 text-xs">{t('pdf.dialog.proteger.allow')}</legend>
          {PERMISOS.map((p) => (
            <label key={p} class="text-text flex items-center gap-1.5 text-xs">
              <Checkbox
                checked={permitidos.includes(p)}
                onChange={(e) =>
                  setPermitidos((prev) =>
                    (e.target as HTMLInputElement).checked
                      ? [...prev, p]
                      : prev.filter((x) => x !== p),
                  )
                }
              />
              {t(`pdf.permission.${p}`)}
            </label>
          ))}
        </fieldset>
        {/* La verdad, dicha antes y no en la letra pequeña. */}
        <p class="text-warning-text bg-warning-bg text-2xs rounded p-2">
          {t(
            modo === 'certificado' ? 'pdf.dialog.proteger.certTruth' : 'pdf.dialog.proteger.truth',
          )}
        </p>
        <BotonesDialogo t={t} onCerrar={onCerrar} trabajando={trabajando} />
      </form>

      {!paso && (
        <div class="border-border border-t pt-3">
          <p class="text-text-muted mb-2 text-xs">{t('pdf.dialog.proteger.metadata')}</p>
          <ul class="text-text-subtle text-2xs mb-2">
            {contenido.huella.Autor && (
              <li>{t('pdf.meta.author', { v: contenido.huella.Autor })}</li>
            )}
            {contenido.huella.Creador && (
              <li>{t('pdf.meta.creator', { v: contenido.huella.Creador })}</li>
            )}
            {contenido.huella.ConJS && <li class="text-warning-text">{t('pdf.meta.js')}</li>}
            {contenido.huella.ConAdjuntos && <li>{t('pdf.meta.attachments')}</li>}
            {contenido.huella.ParaLaWeb && <li>{t('pdf.meta.web')}</li>}
          </ul>
          <button
            type="button"
            disabled={trabajando}
            onClick={() => void onAplicar({ op: 'sanear', sufijo: t('pdf.suffix.cleaned') }, '')}
            class="border-border text-text sytue-focus-ring rounded-control border px-2 py-1.5 text-xs disabled:opacity-40"
          >
            {t('pdf.dialog.proteger.clean')}
          </button>

          {propiedades}

          <FuentesDelDocumento t={t} path={path} clave={clave} />

          <FormularioDeVistaInicial
            t={t}
            contenido={contenido}
            onAplicar={onAplicar}
            trabajando={trabajando}
          />
        </div>
      )}
    </div>
  );
}

/**
 * Título, autor, asunto y palabras clave. Corregir NO es lo mismo que borrar: un PDF que sale
 * de Word lleva «Documento1» y el nombre de quien lo escribió, y lo que hace falta la mayoría
 * de las veces es arreglarlo, no vaciarlo. En una acción, lo vacío no se toca: es para
 * documentos que no se están viendo.
 */
function PropiedadesDelDocumento({
  t,
  contenido,
  onAplicar,
  trabajando,
}: {
  t: ReturnType<typeof docsT>;
  contenido: Contenido;
  onAplicar: Aplicar;
  trabajando: boolean;
}) {
  const paso = usePaso();
  const { Titulo, Autor, Asunto, Palabras } = contenido.huella;
  const suyas = (paso?.datos ?? {}) as Record<string, string>;
  return (
    <form
      class={cx('flex flex-col gap-1.5', !paso && 'mt-3')}
      onSubmit={(e) => {
        e.preventDefault();
        const f = e.currentTarget;
        const v = (n: string): string =>
          (f.elements.namedItem(n) as HTMLInputElement | null)?.value ?? '';
        void onAplicar(
          {
            op: 'metadatos',
            datos: Object.fromEntries(
              ['titulo', 'autor', 'asunto', 'palabras']
                .map((n) => [n, v(n)])
                .filter(([, escrito]) => !paso || escrito !== ''),
            ),
          },
          t('pdf.meta.saved'),
        );
      }}
    >
      <p class="text-text-muted text-xs">{t('pdf.meta.editTitle')}</p>
      {(
        [
          ['titulo', 'pdf.meta.field.title', Titulo],
          ['autor', 'pdf.meta.field.author', Autor],
          ['asunto', 'pdf.meta.field.subject', Asunto],
          ['palabras', 'pdf.meta.field.keywords', Palabras],
        ] as [string, DocsKey, string | undefined][]
      ).map(([nombre, clave, valor]) => (
        <label key={nombre} class="text-text-muted text-2xs flex flex-col gap-0.5">
          {t(clave)}
          <input
            name={nombre}
            type="text"
            defaultValue={(paso ? suyas[nombre] : valor) ?? ''}
            class="border-border bg-surface text-text sytue-focus-ring rounded-md border px-2 py-1 text-xs"
          />
        </label>
      ))}
      <p class="text-text-subtle text-2xs">
        {t(paso ? 'pdf.actions.emptyKeeps' : 'pdf.meta.emptyClears')}
      </p>
      <button
        type="submit"
        disabled={trabajando}
        class="border-border text-text sytue-focus-ring rounded-control self-start border px-2 py-1.5 text-xs disabled:opacity-40"
      >
        {t('pdf.meta.save')}
      </button>
    </form>
  );
}

/**
 * Qué hacer cuando el certificado NO está en un fichero.
 *
 * Es el caso más común en Europa: el certificado vive en el sistema, en una
 * tarjeta o en el documento de identidad, y desde el navegador no hay forma de
 * usarlo —no existe ninguna interfaz web que abra el almacén del sistema—. Así
 * que se dice, se enlaza la aplicación oficial del país y se vuelve aquí con el
 * PDF ya firmado.
 *
 * Se sugiere la del país de quien está delante, y debajo quedan las demás: quien
 * trabaja con dos países no tiene que buscarlas fuera.
 */
function CertificadoDelSistema({ t }: { t: ReturnType<typeof docsT> }) {
  const propia = herramientaDe(typeof navigator === 'undefined' ? undefined : navigator.language);
  const otras = HERRAMIENTAS_NACIONALES.filter((h) => h.pais !== propia?.pais);
  return (
    <details class="border-border bg-bg-subtle rounded-md border px-2.5 py-2">
      <summary class="text-text sytue-focus-ring cursor-pointer text-xs font-medium">
        {t('pdf.dialog.firmar.sistema.title')}
      </summary>
      <p class="text-text-muted mt-1.5 text-xs text-pretty">
        {t('pdf.dialog.firmar.sistema.help')}
      </p>
      {propia && (
        <a
          href={propia.url}
          target="_blank"
          rel="noreferrer"
          class="text-primary-text sytue-focus-ring mt-2 inline-flex items-center gap-1 rounded-sm text-xs font-medium underline"
        >
          {propia.nombre}
          <Icon name="link" size={12} />
        </a>
      )}
      <ul class="mt-2 flex flex-wrap gap-x-3 gap-y-1">
        {otras.map((h) => (
          <li key={h.pais}>
            <a
              href={h.url}
              target="_blank"
              rel="noreferrer"
              class="text-text-muted hover:text-text sytue-focus-ring text-2xs rounded-sm underline"
            >
              {h.pais} · {h.nombre}
            </a>
          </li>
        ))}
      </ul>
      <p class="text-text-subtle text-2xs mt-2 text-pretty">
        {t('pdf.dialog.firmar.sistema.otros')}{' '}
        <a
          href={LISTA_DE_CONFIANZA_UE}
          target="_blank"
          rel="noreferrer"
          class="sytue-focus-ring rounded-sm underline"
        >
          {t('pdf.dialog.firmar.sistema.lista')}
        </a>
      </p>
    </details>
  );
}

/** La función que deja el puente de la aplicación de escritorio. */
type FirmarNativo = (pdf: Blob, nombre: string) => Promise<boolean>;

/** El nombre del fichero a partir de su ruta en Drive. */
function nombreDeRuta(ruta: string): string {
  const n = ruta.split('/').filter(Boolean).pop() ?? 'documento.pdf';
  return n.toLowerCase().endsWith('.pdf') ? n : `${n}.pdf`;
}

/**
 * Firmar con la aplicación oficial del país, sin salir del flujo.
 *
 * POR QUÉ ASÍ Y NO INVOCANDO EL PROGRAMA. Desde una página no se puede lanzar
 * una aplicación de escritorio: el único que expone un protocolo de invocación
 * es AutoFirma —`afirma://` con un servlet de intercambio cifrado propio—, y las
 * otras seis son programas que abren un fichero y ya. Un botón que solo funciona
 * en un país no es una integración, es una excepción.
 *
 * Así que se hace lo que de verdad funciona con las siete: bajar el documento,
 * firmarlo con el programa de tu país y devolverlo aquí. Los tres pasos están a
 * la vista, el enlace ya lleva a la aplicación que toca, y el PDF firmado vuelve
 * al visor por el MISMO camino que usa la app de escritorio cuando el sistema le
 * pide abrir un fichero. En escritorio, además, basta con abrir el firmado con
 * CertiPDF: el círculo se cierra solo.
 */
function ConLaAplicacionOficial({ t, path }: { t: ReturnType<typeof docsT>; path: string }) {
  const [subiendo, setSubiendo] = useState(false);
  const [error, setError] = useState(false);
  const [lanzada, setLanzada] = useState(false);
  const propia = herramientaDe(typeof navigator === 'undefined' ? undefined : navigator.language);
  // La aplicación de escritorio deja esta función cuando inyecta su puente. En
  // el navegador no existe, y entonces los tres pasos de abajo son el camino.
  const nativo =
    typeof window === 'undefined'
      ? undefined
      : (window as unknown as { sytueFirmarNativo?: FirmarNativo }).sytueFirmarNativo;

  /** Baja el documento y se lo pasa a la aplicación de firma del sistema. */
  async function firmarConLaApp(): Promise<void> {
    if (!nativo) return;
    setSubiendo(true);
    setError(false);
    try {
      const res = await fetch(`/api/pdf-descargar?path=${encodeURIComponent(path)}`, {
        credentials: 'include',
      });
      if (!res.ok) throw new Error('descarga');
      const abierta = await nativo(await res.blob(), nombreDeRuta(path));
      if (!abierta) throw new Error('no abrió');
      setLanzada(true);
    } catch {
      setError(true);
    } finally {
      setSubiendo(false);
    }
  }

  async function devolver(f: File | undefined): Promise<void> {
    if (!f) return;
    setSubiendo(true);
    setError(false);
    try {
      const res = await fetch(`/api/pdf-abrir?name=${encodeURIComponent(f.name)}`, {
        method: 'POST',
        credentials: 'include',
        headers: { 'content-type': 'application/octet-stream' },
        body: f,
      });
      const j = (await res.json()) as { path?: string };
      if (!res.ok || !j.path) throw new Error('no se pudo abrir');
      // Si alguien había pedido firmar ESTE documento, lo firmado fuera se le entrega
      // igual que lo firmado aquí. Un fallo no impide abrirlo: la petición sigue
      // pendiente sobre el original, con su franja y su «Firmar».
      const pendiente = pendienteDe(await firmas.listar().catch(() => null), path);
      if (pendiente) await firmas.entregar(pendiente.id, j.path).catch(() => undefined);
      // `r()`, no la ruta a mano: `/pdf` es la raíz del host, no la de esta app
      // (`/docs/pdf`), y era el mismo 404 documentado en `../lib/rutas.ts`.
      location.href = r(`/pdf?path=${encodeURIComponent(j.path)}`);
    } catch {
      setError(true);
      setSubiendo(false);
    }
  }

  return (
    <div class="flex flex-col gap-3">
      {nativo && (
        <div class="border-border bg-bg-subtle flex flex-col gap-1.5 rounded-md border p-2.5">
          <button
            type="button"
            disabled={subiendo}
            onClick={() => void firmarConLaApp()}
            class="bg-primary sytue-focus-ring-inset rounded-control inline-flex h-9 items-center justify-center px-4 text-xs font-semibold text-[var(--sytue-on-primary)] hover:bg-[var(--sytue-primary-hover)] disabled:opacity-60"
          >
            {subiendo ? t('pdf.working') : t('pdf.dialog.firmar.oficial.conMiApp')}
          </button>
          <span class="text-text-subtle text-2xs text-pretty">
            {lanzada
              ? t('pdf.dialog.firmar.oficial.lanzada')
              : t('pdf.dialog.firmar.oficial.conMiAppHelp')}
          </span>
        </div>
      )}
      <ol class="text-text-muted flex list-decimal flex-col gap-2 pl-4 text-xs">
        <li>
          <a
            href={r(`/api/pdf-descargar?path=${encodeURIComponent(path)}`)}
            class="text-primary-text sytue-focus-ring rounded-sm underline"
          >
            {t('pdf.dialog.firmar.oficial.paso1')}
          </a>
        </li>
        <li>
          {t('pdf.dialog.firmar.oficial.paso2')}{' '}
          {propia && (
            <a
              href={propia.url}
              target="_blank"
              rel="noreferrer"
              class="text-primary-text sytue-focus-ring rounded-sm font-medium underline"
            >
              {propia.nombre}
            </a>
          )}
        </li>
        <li>{t('pdf.dialog.firmar.oficial.paso3')}</li>
      </ol>
      <label class="border-border text-text-muted hover:bg-bg-subtle sytue-focus-ring-within flex cursor-pointer flex-col items-center gap-1 rounded-md border border-dashed px-3 py-4 text-xs">
        <Icon name="download" size={18} />
        {subiendo ? t('pdf.working') : t('pdf.dialog.firmar.oficial.devolver')}
        <input
          type="file"
          accept="application/pdf,.pdf"
          class="sr-only"
          disabled={subiendo}
          onChange={(e) => void devolver((e.target as HTMLInputElement).files?.[0])}
        />
      </label>
      {error && <p class="text-danger-text text-2xs">{t('pdf.dialog.firmar.oficial.error')}</p>}
      <CertificadoDelSistema t={t} />
    </div>
  );
}

type ModoDeFirma = 'mano' | 'imagen' | 'certificado' | 'oficial';

/**
 * Dónde cae la firma visible: cuatro posiciones y la página en pequeño con el
 * recuadro encima, para VER dónde va antes de firmar —una firma no se mueve
 * después—.
 *
 * Radios nativos dentro de etiquetas, como `ChoiceCard`: las flechas, el foco y
 * lo que anuncia el lector de pantalla los pone el navegador. La miniatura es
 * decorativa (`aria-hidden`): lo que cuenta ya lo dice el radio marcado.
 */
function PosicionDeFirma({
  t,
  posicion,
  onCambio,
  pagina,
  svg,
  rect,
  caja: cajaPDF,
  onDibujo,
}: {
  t: ReturnType<typeof docsT>;
  posicion: EleccionFirma;
  onCambio: (p: EleccionFirma) => void;
  pagina: Pagina | undefined;
  svg: string | undefined;
  rect: Rect;
  /** La caja sobre la que se coloca (la de la página o la común): el dibujo no sale de ella. */
  caja: Rect | undefined;
  onDibujo: (r: Rect) => void;
}) {
  const caja = pagina ? rectEnSVG(pagina, rect) : undefined;
  const claseOpcion = (marcada: boolean) =>
    cx(
      // `max(44px,2.75rem)` y no `min-h-11`: con la base de letra en 14 px, `11`
      // son 38,5 px, por debajo del dedo (como en `Button`).
      'sytue-focus-ring-inset-within rounded-control flex min-h-8 cursor-pointer items-center border px-2 py-1 text-xs transition-colors max-sm:min-h-[max(44px,2.75rem)] pointer-coarse:min-h-[max(44px,2.75rem)]',
      marcada
        ? 'border-primary bg-selected text-text font-medium'
        : 'border-border bg-surface text-text-muted hover:bg-bg-subtle hover:text-text',
    );
  return (
    <fieldset class="flex flex-col gap-1.5">
      <legend class="text-text-muted mb-1.5 text-xs">{t('pdf.dialog.firmar.posicion')}</legend>
      <div class="flex items-start gap-3">
        <div class="grid min-w-0 flex-1 grid-cols-2 gap-1" data-posiciones-firma>
          {POSICIONES_FIRMA.map((p) => (
            <OpcionSegmento
              key={p}
              name="posicion-firma"
              value={p}
              checked={posicion === p}
              onChange={() => onCambio(p)}
              class={claseOpcion(posicion === p)}
            >
              {t(`pdf.dialog.firmar.posicion.${p}`)}
            </OpcionSegmento>
          ))}
          {/* La quinta, a lo ancho: no es una esquina más sino otra manera de elegir. */}
          <OpcionSegmento
            name="posicion-firma"
            value="dibujada"
            checked={posicion === 'dibujada'}
            onChange={() => onCambio('dibujada')}
            class={cx('col-span-2 min-w-0', claseOpcion(posicion === 'dibujada'))}
          >
            {t('pdf.dialog.firmar.posicion.dibujada')}
          </OpcionSegmento>
        </div>
        {pagina && caja && (
          <span
            aria-hidden="true"
            data-miniatura-firma
            class="border-border relative block w-20 shrink-0 overflow-hidden border bg-white"
            style={{ aspectRatio: `${pagina.ancho} / ${pagina.alto}` }}
          >
            {svg ? <CopiaDePagina sitio="firma" svg={svg} /> : null}
            <span
              data-recuadro-firma
              class="border-primary bg-primary/15 absolute block rounded-sm border"
              style={{
                left: `${(caja.x / pagina.ancho) * 100}%`,
                top: `${(caja.y / pagina.alto) * 100}%`,
                width: `${(caja.ancho / pagina.ancho) * 100}%`,
                height: `${(caja.alto / pagina.alto) * 100}%`,
              }}
            />
          </span>
        )}
      </div>
      {posicion === 'dibujada' && pagina && cajaPDF && (
        <DibujarRecuadro
          t={t}
          pagina={pagina}
          svg={svg}
          caja={cajaPDF}
          rect={rect}
          onCambio={onDibujo}
        />
      )}
    </fieldset>
  );
}

/**
 * La página en grande para DIBUJAR el recuadro de la firma: se arrastra de una
 * esquina a la otra (ratón, dedo o lápiz) y, con el teclado, las flechas lo
 * mueven y + y − lo agrandan o encogen. La proporción va fija, la de la rúbrica,
 * y nunca se sale del papel (`firmaPosicion.ts`).
 *
 * Vive DENTRO del diálogo de firmar en vez de cerrarlo para señalar en el visor:
 * así lo ya dibujado en el lienzo —o el certificado cargado— no se pierde.
 *
 * Todo se calcula en coordenadas del dibujo de la página (las del SVG) y se pasa a
 * las del PDF con `aPDF`, que ya sabe de /Rotate.
 */
function DibujarRecuadro({
  t,
  pagina,
  svg,
  caja,
  rect,
  onCambio,
}: {
  t: ReturnType<typeof docsT>;
  pagina: Pagina;
  svg: string | undefined;
  caja: Rect;
  rect: Rect;
  onCambio: (r: Rect) => void;
}) {
  const ref = useRef<HTMLDivElement | null>(null);
  const inicioRef = useRef<[number, number] | null>(null);
  const enSVG = rectEnSVG(pagina, rect);

  const puntoPDF = (e: PointerEvent): [number, number] => {
    const el = ref.current;
    if (!el) return [0, 0];
    const r = el.getBoundingClientRect();
    const fx = r.width > 0 ? (e.clientX - r.left) / r.width : 0;
    const fy = r.height > 0 ? (e.clientY - r.top) / r.height : 0;
    return aPDF(
      pagina,
      Math.min(1, Math.max(0, fx)) * pagina.ancho,
      Math.min(1, Math.max(0, fy)) * pagina.alto,
    );
  };

  // Un paso de teclado es un 1 % de la hoja (un 10 % con Mayúsculas), en la
  // dirección de la PANTALLA: en una página girada no coincide con la del PDF.
  const mover = (sx: number, sy: number) => {
    const [ax, ay] = aPDF(pagina, 0, 0);
    const [bx, by] = aPDF(pagina, sx, sy);
    onCambio(moverRecuadro(caja, rect, bx - ax, by - ay));
  };

  return (
    <div class="mt-2 flex flex-col gap-1.5">
      <p id="ayuda-dibujar-firma" class="text-text-subtle text-2xs text-pretty">
        {t('pdf.dialog.firmar.dibujar.ayuda')}
      </p>
      {/* eslint-disable jsx-a11y/no-noninteractive-tabindex, jsx-a11y/no-noninteractive-element-interactions -- un área de dibujo con teclado propio (flechas, + y −): `application` es su rol y necesita el foco */}
      <div
        ref={ref}
        role="application"
        tabIndex={0}
        aria-label={t('pdf.dialog.firmar.posicion.dibujada')}
        aria-describedby="ayuda-dibujar-firma"
        data-dibujar-firma
        class="border-border sytue-focus-ring relative block w-full max-w-64 cursor-crosshair touch-none self-center overflow-hidden border bg-white"
        style={{ aspectRatio: `${pagina.ancho} / ${pagina.alto}` }}
        onPointerDown={(e) => {
          e.preventDefault();
          e.currentTarget.setPointerCapture?.(e.pointerId);
          e.currentTarget.focus();
          const p = puntoPDF(e);
          inicioRef.current = p;
          onCambio(recuadroArrastrado(caja, p, p, pagina.rotacion));
        }}
        onPointerMove={(e) => {
          const inicio = inicioRef.current;
          if (!inicio) return;
          onCambio(recuadroArrastrado(caja, inicio, puntoPDF(e), pagina.rotacion));
        }}
        onPointerUp={() => {
          inicioRef.current = null;
        }}
        onPointerCancel={() => {
          inicioRef.current = null;
        }}
        onKeyDown={(e) => {
          const paso = (e.shiftKey ? 0.1 : 0.01) * Math.max(pagina.ancho, pagina.alto);
          const movs: Record<string, [number, number]> = {
            ArrowLeft: [-paso, 0],
            ArrowRight: [paso, 0],
            ArrowUp: [0, -paso],
            ArrowDown: [0, paso],
          };
          const m = movs[e.key];
          if (m) mover(m[0], m[1]);
          else if (e.key === '+' || e.key === '=')
            onCambio(escalarRecuadro(caja, rect, 1.1, pagina.rotacion));
          else if (e.key === '-' || e.key === '−')
            onCambio(escalarRecuadro(caja, rect, 1 / 1.1, pagina.rotacion));
          else return;
          e.preventDefault();
        }}
      >
        {svg ? (
          <CopiaDePagina sitio="firma-dibujada" svg={svg} class="pointer-events-none" />
        ) : null}
        <span
          aria-hidden="true"
          data-recuadro-dibujado
          class="border-primary bg-primary/15 pointer-events-none absolute block rounded-sm border-2"
          style={{
            left: `${(enSVG.x / pagina.ancho) * 100}%`,
            top: `${(enSVG.y / pagina.alto) * 100}%`,
            width: `${(enSVG.ancho / pagina.ancho) * 100}%`,
            height: `${(enSVG.alto / pagina.alto) * 100}%`,
          }}
        />
      </div>
      {/* eslint-enable jsx-a11y/no-noninteractive-tabindex, jsx-a11y/no-noninteractive-element-interactions */}
    </div>
  );
}

/**
 * Firmar un PDF de las tres maneras en que se firma de verdad.
 *
 * LAS DOS PRIMERAS NO SON LO MISMO QUE LA TERCERA, y la interfaz lo dice: una
 * rúbrica dibujada o escaneada es una firma MANUSCRITA digitalizada, que vale
 * para el «conforme» de un albarán; la que aguanta ante un tercero es la de
 * certificado, que es la única que deja una firma electrónica verificable.
 */
export function Firmar({
  t,
  path,
  paginas,
  svgs,
  onAplicar,
  onCerrar,
  trabajando,
  campo,
}: {
  t: ReturnType<typeof docsT>;
  path: string;
  /** Para colocar la firma con el tamaño real de la página y enseñarla. */
  paginas: Pagina[];
  svgs: Record<number, string>;
  onAplicar: Aplicar;
  onCerrar: () => void;
  trabajando: boolean;
  /**
   * Un campo de firma vacío del documento: la firma va DENTRO, en su sitio y con
   * su tamaño, y con lo que pida (sus motivos, certificar o no). Solo con
   * certificado: dibujar una rúbrica no firma el campo.
   */
  campo?: Campo | undefined;
}) {
  const semilla = campo?.firma;
  const [modo, setModo] = useState<ModoDeFirma>(campo ? 'certificado' : 'mano');
  const [trazos, setTrazos] = useState<[number, number][][]>([]);
  const [imagen, setImagen] = useState('');
  const [pkcs12, setPkcs12] = useState('');
  const [clavePkcs12, setClavePkcs12] = useState('');
  const [certificado, setCertificado] = useState('');
  const [clavePrivada, setClavePrivada] = useState('');
  // Con motivo fijo, el primero de los del formulario: es el que pondría el motor.
  const [motivo, setMotivo] = useState(
    semilla?.motivo_fijo && semilla.motivos?.length ? semilla.motivos[0]! : '',
  );
  const [lugar, setLugar] = useState('');
  const [pagina, setPagina] = useState(1);
  const [visible, setVisible] = useState(true);
  const [todas, setTodas] = useState(false);
  const [bloquearElegido, setBloquear] = useState(false);
  // El campo decide si certifica (su /MDP): la casilla lo enseña y no se toca.
  const bloqueoDelCampo = semilla?.certifica === undefined ? undefined : semilla.certifica > 0;
  const bloquear = bloqueoDelCampo ?? bloquearElegido;
  const [posicion, setPosicion] = useState<EleccionFirma>(POSICIONES_FIRMA[0]!);
  // El recuadro dibujado, en fracciones de la caja: sigue en su sitio aunque se
  // cambie de página o de «firmar en todas».
  const [dibujo, setDibujo] = useState<Fracciones | null>(null);
  // «Recordar mi firma»: si hay una guardada se pone sola en el lienzo y la casilla
  // sale marcada; desmarcarla y firmar la olvida. Nunca se guarda sin la casilla.
  const [recordar, setRecordar] = useState(false);
  const [guardada, setGuardada] = useState(false);
  useEffect(() => {
    let vivo = true;
    void rubrica.leer().then((t) => {
      if (!vivo || !t) return;
      setGuardada(true);
      setRecordar(true);
      // Solo si aún no se ha empezado a dibujar: no se pisa lo que ya está en el lienzo.
      setTrazos((actuales) => (actuales.length === 0 ? t : actuales));
    });
    return () => {
      vivo = false;
    };
  }, []);
  // El mismo recuadro para las tres vías que dejan marca (mano, imagen y
  // certificado): elegir el sitio y que luego cada una lo pusiera donde quisiera
  // sería peor que no dejar elegir.
  const cajaVisible = cajaParaFirmar(paginas, pagina, todas);
  const giro = giroParaFirmar(paginas, pagina);
  const rectVisible = campo ? campo.rect : rectElegido(posicion, cajaVisible, dibujo, giro);

  const leerTexto = (f: File | undefined, set: (v: string) => void) => {
    if (!f) return;
    void f.text().then(set);
  };
  const leerBinario = (f: File | undefined, set: (v: string) => void) => {
    if (!f) return;
    void leerBase64(f).then(set);
  };

  const listo =
    modo === 'mano'
      ? trazos.some((x) => x.length > 1)
      : modo === 'imagen'
        ? imagen !== ''
        : modo === 'oficial'
          ? false // aquí no se firma: se firma fuera y se vuelve con el PDF.
          : pkcs12 !== '' || (certificado !== '' && clavePrivada !== '');

  const modos: { id: ModoDeFirma; clave: DocsKey }[] = campo
    ? [{ id: 'certificado', clave: 'pdf.dialog.firmar.modo.certificado' }]
    : [
        { id: 'mano', clave: 'pdf.dialog.firmar.modo.mano' },
        { id: 'imagen', clave: 'pdf.dialog.firmar.modo.imagen' },
        { id: 'certificado', clave: 'pdf.dialog.firmar.modo.certificado' },
        { id: 'oficial', clave: 'pdf.dialog.firmar.modo.oficial' },
      ];
  const tl = useTablist(
    modos.map((m) => m.id),
    modo,
    setModo,
  );

  return (
    <form
      id={FORM_HERRAMIENTA}
      class="flex flex-col gap-3"
      onSubmit={(e) => {
        e.preventDefault();
        const rect: Rect = visible ? rectVisible : [0, 0, 0, 0];
        const comun = {
          Motivo: motivo,
          Lugar: lugar,
          Pagina: pagina - 1,
          Rect: rect,
          Bloquear: bloquear,
          // En el campo, la página y el recuadro los pone el motor: son los suyos.
          ...(campo ? { Campo: campo.nombre } : {}),
        };
        if (modo === 'certificado') {
          void onAplicar(
            {
              op: 'firmar-certificado',
              ...(pkcs12 ? { pkcs12, clavePkcs12 } : { certificado, clavePrivada }),
              datos: comun,
              sufijo: t('pdf.suffix.signed'),
            },
            '',
          );
          return;
        }
        if (modo === 'mano') {
          // Mejor esfuerzo y sin esperar: recordar la firma no puede retrasar ni
          // impedir firmar este documento.
          if (recordar) void rubrica.guardar(trazos);
          else if (guardada) void rubrica.olvidar();
        }
        void onAplicar(
          {
            op: 'firmar',
            ...(modo === 'imagen' ? { imagen } : {}),
            datos: {
              pagina: pagina - 1,
              rect,
              color: [0.12, 0.16, 0.22],
              grosor: 1.6,
              todas_las_paginas: todas,
              ...(modo === 'mano' ? { trazos: trazosAPagina(trazos, 480, 148, rect) } : {}),
            },
            sufijo: t('pdf.suffix.signed'),
          },
          '',
        );
      }}
    >
      <PestanasDeModo modos={modos} modo={modo} tl={tl} etiqueta={t('pdf.menu.sign')} t={t} />

      {campo && (
        <div class="flex flex-col gap-1" data-firma-en-campo={campo.nombre}>
          <p class="text-text text-xs">
            {t('pdf.dialog.firmar.enCampo', { campo: campo.etiqueta || campo.nombre })}
          </p>
          {(semilla?.certifica ?? 0) > 0 && (
            <p class="text-text-muted text-2xs">{t('pdf.dialog.firmar.campoCertifica')}</p>
          )}
          {semilla?.bloquea && (
            <p class="text-text-muted text-2xs">{t('pdf.dialog.firmar.campoBloquea')}</p>
          )}
          {semilla?.exige_sello && (
            <p class="text-text-muted text-2xs">{t('pdf.dialog.firmar.campoSello')}</p>
          )}
        </div>
      )}

      <div {...tl.panel} class="flex flex-col gap-3">
        {modo === 'mano' && (
          <div class="flex flex-col gap-2">
            <p class="text-text-muted text-xs">{t('pdf.dialog.firmar.dibuja')}</p>
            <LienzoDeFirma
              trazos={trazos}
              onCambio={setTrazos}
              etiqueta={t('pdf.dialog.firmar.modo.mano')}
            />
            <button
              type="button"
              onClick={() => setTrazos([])}
              class="text-text-muted hover:text-text sytue-focus-ring self-start rounded-sm text-xs underline"
            >
              {t('pdf.dialog.firmar.limpiar')}
            </button>
            <label class="text-text flex flex-col gap-0.5 text-xs">
              <span class="flex items-center gap-1.5">
                <Checkbox
                  checked={recordar}
                  onChange={(e) => setRecordar((e.target as HTMLInputElement).checked)}
                  data-recordar-firma
                />
                {t('pdf.dialog.firmar.recordar')}
              </span>
              <span class="text-text-subtle text-2xs ml-5 text-pretty">
                {t(
                  guardada
                    ? 'pdf.dialog.firmar.recordar.guardada'
                    : 'pdf.dialog.firmar.recordar.help',
                )}
              </span>
            </label>
          </div>
        )}

        {modo === 'imagen' && (
          <label class="text-text-muted flex flex-col gap-1 text-xs">
            {t('pdf.dialog.firmar.imagen')}
            <input
              type="file"
              accept="image/png,image/jpeg"
              onChange={(e) => leerBinario((e.target as HTMLInputElement).files?.[0], setImagen)}
              class="sytue-focus-ring text-xs"
            />
            <span class="text-text-subtle text-2xs">{t('pdf.dialog.firmar.imagenHelp')}</span>
          </label>
        )}

        {modo === 'oficial' && <ConLaAplicacionOficial t={t} path={path} />}

        {modo === 'certificado' && (
          <div class="flex flex-col gap-3">
            <p class="text-text-muted text-xs">{t('pdf.dialog.firmar.help')}</p>
            <label class="text-text-muted flex flex-col gap-1 text-xs">
              {t('pdf.dialog.firmar.p12')}
              <input
                type="file"
                accept=".p12,.pfx"
                onChange={(e) => leerBinario((e.target as HTMLInputElement).files?.[0], setPkcs12)}
                class="sytue-focus-ring text-xs"
              />
              <span class="text-text-subtle text-2xs">{t('pdf.dialog.firmar.p12Help')}</span>
            </label>
            {pkcs12 !== '' ? (
              <label class="text-text-muted flex flex-col gap-1 text-xs">
                {t('pdf.dialog.firmar.p12Clave')}
                <input
                  type="password"
                  value={clavePkcs12}
                  autocomplete="off"
                  onInput={(e) => setClavePkcs12((e.target as HTMLInputElement).value)}
                  class="border-border bg-surface text-text sytue-focus-ring rounded-md border px-2 py-1.5 text-sm"
                />
              </label>
            ) : (
              <>
                <label class="text-text-muted flex flex-col gap-1 text-xs">
                  {t('pdf.dialog.firmar.cert')}
                  <input
                    type="file"
                    accept=".pem,.crt,.cer"
                    onChange={(e) =>
                      leerTexto((e.target as HTMLInputElement).files?.[0], setCertificado)
                    }
                    class="sytue-focus-ring text-xs"
                  />
                </label>
                <label class="text-text-muted flex flex-col gap-1 text-xs">
                  {t('pdf.dialog.firmar.key')}
                  <input
                    type="file"
                    accept=".pem,.key"
                    onChange={(e) =>
                      leerTexto((e.target as HTMLInputElement).files?.[0], setClavePrivada)
                    }
                    class="sytue-focus-ring text-xs"
                  />
                  <span class="text-text-subtle text-2xs">{t('pdf.dialog.firmar.keyHelp')}</span>
                </label>
              </>
            )}
            <CertificadoDelSistema t={t} />
            {/* `min-w-0` y `w-full`: el tamaño propio de un `<input>` no dejaba encoger las
                columnas y «Lugar» se salía 42 px del panel en el teléfono, donde además van
                una debajo de otra. */}
            <div class="flex gap-2 max-sm:flex-col">
              <label class="text-text-muted flex min-w-0 flex-1 flex-col gap-1 text-xs">
                {t('pdf.dialog.firmar.reason')}
                {semilla?.motivo_fijo ? (
                  // Solo vale uno de los del formulario; sin ninguno, la firma no
                  // puede decir motivo y no hay nada que elegir.
                  <select
                    value={motivo}
                    disabled={!semilla.motivos?.length}
                    onChange={(e) => setMotivo((e.target as HTMLSelectElement).value)}
                    class="border-border bg-surface text-text sytue-focus-ring w-full rounded-md border px-2 py-1.5 text-sm disabled:opacity-50"
                  >
                    {(semilla.motivos ?? []).map((m) => (
                      <option key={m} value={m}>
                        {m}
                      </option>
                    ))}
                  </select>
                ) : (
                  <input
                    value={motivo}
                    list={semilla?.motivos?.length ? 'motivos-del-campo' : undefined}
                    onInput={(e) => setMotivo((e.target as HTMLInputElement).value)}
                    class="border-border bg-surface text-text sytue-focus-ring w-full rounded-md border px-2 py-1.5 text-sm"
                  />
                )}
                {!semilla?.motivo_fijo && semilla?.motivos?.length ? (
                  <datalist id="motivos-del-campo">
                    {semilla.motivos.map((m) => (
                      <option key={m} value={m} />
                    ))}
                  </datalist>
                ) : null}
              </label>
              <label class="text-text-muted flex min-w-0 flex-1 flex-col gap-1 text-xs">
                {t('pdf.dialog.firmar.place')}
                <input
                  value={lugar}
                  onInput={(e) => setLugar((e.target as HTMLInputElement).value)}
                  class="border-border bg-surface text-text sytue-focus-ring w-full rounded-md border px-2 py-1.5 text-sm"
                />
              </label>
            </div>
          </div>
        )}
      </div>

      {/* Por debajo de `sm`, una debajo de otra: en fila, a 360, eran tres columnas con
          el rótulo partido en tres renglones. En un campo, el sitio es el suyo. */}
      {!campo && (
        <div class="flex items-start gap-2 max-sm:flex-col sm:items-center sm:gap-4">
          <label class="text-text flex items-center gap-1.5 text-xs">
            <Checkbox
              checked={visible}
              onChange={(e) => setVisible((e.target as HTMLInputElement).checked)}
              data-firma-visible
            />
            {t('pdf.dialog.firmar.visible')}
          </label>
          {visible && (
            <label class="text-text flex items-center gap-1.5 text-xs">
              <Checkbox
                checked={todas}
                onChange={(e) => setTodas((e.target as HTMLInputElement).checked)}
              />
              {t('pdf.dialog.firmar.allPages')}
            </label>
          )}
          {visible && !todas && (
            <label class="text-text-muted flex items-center gap-1.5 text-xs">
              {t('pdf.dialog.firmar.page')}
              <input
                type="number"
                min={1}
                value={pagina}
                onInput={(e) => setPagina(Number((e.target as HTMLInputElement).value))}
                class="border-border bg-surface text-text sytue-focus-ring w-16 rounded-md border px-1.5 py-1 text-xs"
              />
            </label>
          )}
        </div>
      )}

      {!campo && visible && modo !== 'oficial' && (
        <PosicionDeFirma
          t={t}
          posicion={posicion}
          onCambio={setPosicion}
          pagina={paginas[pagina - 1] ?? paginas[0]}
          svg={svgs[(paginas[pagina - 1] ?? paginas[0])?.numero ?? 1]}
          rect={rectVisible}
          caja={cajaVisible}
          onDibujo={(r) => {
            if (cajaVisible) setDibujo(aFracciones(cajaVisible, r, giro));
          }}
        />
      )}

      {modo === 'certificado' && (
        <label class="text-text flex flex-col gap-0.5 text-xs">
          <span class="flex items-center gap-1.5">
            <Checkbox
              checked={bloquear}
              disabled={bloqueoDelCampo !== undefined}
              onChange={(e) => setBloquear((e.target as HTMLInputElement).checked)}
            />
            {t('pdf.dialog.firmar.lock')}
          </span>
          <span class="text-text-subtle text-2xs ml-5 text-pretty">
            {t('pdf.dialog.firmar.lockHelp')}
          </span>
        </label>
      )}

      <p class="text-warning-text bg-warning-bg text-2xs rounded p-2">
        {modo === 'certificado'
          ? t('pdf.dialog.firmar.truth')
          : t('pdf.dialog.firmar.truthManuscrita')}
      </p>
      <BotonesDialogo t={t} onCerrar={onCerrar} trabajando={trabajando || !listo} />
    </form>
  );
}

/**
 * Reconocer texto de un escaneo (OCR).
 *
 * La sección se PREGUNTA antes de pintarse, y por dos motivos distintos que se
 * ven igual desde fuera: puede que el servidor no tenga servicio de
 * reconocimiento (ADR-0034), y puede que el documento ya tenga texto en todas
 * sus páginas. En los dos casos lo correcto es no ofrecer el botón: proponer una
 * herramienta que va a fallar —o que duplicaría la capa de texto— es peor que no
 * proponerla.
 */
function Reconocer({
  t,
  path,
  onAplicar,
  onRepasar,
  trabajando,
}: {
  t: ReturnType<typeof docsT>;
  path: string;
  onAplicar: Aplicar;
  onRepasar?: (() => void) | undefined;
  trabajando: boolean;
}) {
  const [estado, setEstado] = useState<EstadoOCR | null>(null);
  // Vacío = la primera opción: el idioma de quien lo usa, si está instalado.
  const paso = usePaso();
  const [elegido, setElegido] = useState(paso?.campos.idiomas ?? '');
  const [paginas, setPaginas] = useState('');
  // Qué páginas reconocer. Vacío = las que no tienen texto, que es lo que quiere
  // quien pulsa el botón sobre un escaneo. Se puede escribir porque el motor
  // solo hace 25 por tanda —cada una es un segundo largo de CPU compartida— y
  // sin esto un expediente de sesenta páginas se quedaba a medias sin forma de
  // continuar; y porque una página con una capa de texto MALA de un OCR ajeno
  // no cuenta como «sin texto» y así se puede rehacer.

  useEffect(() => {
    let vivo = true;
    void api
      .estadoOCR(path)
      .then((e) => vivo && setEstado(e))
      .catch(() => vivo && setEstado(null));
    return () => {
      vivo = false;
    };
  }, [path]);

  // Lo reconocido se repasa aunque ahora no haya con qué reconocer más.
  const repasar = onRepasar && !!estado?.paginas_reconocidas?.length && (
    <Button size="sm" variant="secondary" class="self-start" onClick={onRepasar}>
      {t('pdf.ocr.review')}
    </Button>
  );
  if (!estado?.disponible) return repasar || null;

  const sinTexto = estado.paginas_sin_texto ?? [];
  const otraVez = sinTexto.length === 0 ? (estado.paginas_reconocidas ?? []) : [];
  const cuantas = sinTexto.length || otraVez.length;
  const pedidas = paginasAReconocer(paginas, otraVez);
  const opciones = opcionesDeIdioma(estado.idiomas ?? [], documentLocale());
  const idiomas = elegido || opciones[0];

  return (
    <section class="border-border flex flex-col gap-2 border-t pt-4">
      <h3 class="text-text text-sm font-medium">{t('pdf.tools.ocr')}</h3>
      {cuantas === 0 && !paso ? (
        <p class="text-text-muted text-2xs">{t('pdf.tools.ocr.alreadyText')}</p>
      ) : (
        <>
          {!paso && (
            <p class="text-text-muted text-2xs">
              {t(otraVez.length > 0 ? 'pdf.tools.ocr.again' : 'pdf.tools.ocr.help', {
                n: String(cuantas),
              })}
            </p>
          )}
          {cuantas > PAGINAS_POR_OCR && !paso && (
            <p class="text-warning-text bg-warning-bg text-2xs rounded p-2">
              {t('pdf.tools.ocr.batch', { max: String(PAGINAS_POR_OCR) })}
            </p>
          )}
          {opciones.length > 0 && (
            <label class="text-text-muted flex flex-col gap-1 text-xs">
              {t('pdf.tools.ocr.languages')}
              <select
                value={idiomas}
                onChange={(e) => setElegido((e.target as HTMLSelectElement).value)}
                class="border-border bg-surface text-text sytue-focus-ring rounded-md border px-2 py-1.5 text-sm"
              >
                {opciones.map((o) => (
                  <option key={o} value={o}>
                    {nombreDeIdioma(o)}
                  </option>
                ))}
              </select>
              <span class="text-text-subtle text-2xs">{t('pdf.tools.ocr.languagesHelp')}</span>
            </label>
          )}
          {!paso && (
            <label class="text-text-muted flex flex-col gap-1 text-xs">
              {t('pdf.tools.ocr.pages')}
              <input
                type="text"
                value={paginas}
                onInput={(e) => setPaginas((e.target as HTMLInputElement).value)}
                placeholder={t('pdf.tools.ocr.pagesExample')}
                class="border-border bg-surface text-text sytue-focus-ring rounded-md border px-2 py-1.5 text-sm"
              />
              <span class="text-text-subtle text-2xs">{t('pdf.tools.ocr.pagesHelp')}</span>
            </label>
          )}
          <button
            type="button"
            disabled={trabajando}
            onClick={() =>
              void onAplicar(
                {
                  op: 'reconocer-texto',
                  campos: {
                    ...(idiomas ? { idiomas } : {}),
                    // Vacío NO se manda: el motor distingue «no me dijeron nada»
                    // —y elige las páginas sin texto— de una lista vacía.
                    ...(pedidas ? { paginas: pedidas } : {}),
                  },
                  sufijo: t('pdf.suffix.recognised'),
                },
                '',
              )
            }
            class="bg-primary sytue-focus-ring rounded-control self-start px-3 py-1.5 text-xs font-medium text-[var(--sytue-on-primary)] hover:bg-[var(--sytue-primary-hover)] disabled:opacity-40"
          >
            {t('pdf.tools.ocr.run')}
          </button>
          <p class="text-text-subtle text-2xs">{t('pdf.tools.ocr.note')}</p>
        </>
      )}
      {repasar}
    </section>
  );
}

/**
 * Exportar las páginas como imágenes (PNG o JPEG).
 *
 * Solo se ofrecen las páginas YA dibujadas: el visor las pide bajo demanda, así
 * que en un documento de trescientas solo están las vistas. Decirlo —«N de M»—
 * evita la sorpresa de descargar tres imágenes de un expediente entero, que es
 * lo que pasaría callándolo.
 */
function ExportarImagenes({
  t,
  nombre,
  paginas,
  svgs,
}: {
  t: ReturnType<typeof docsT>;
  nombre: string;
  paginas: Pagina[];
  svgs: Record<number, string>;
}) {
  const [formato, setFormato] = useState<FormatoImagen>('png');
  const [yendo, setYendo] = useState(false);
  const [error, setError] = useState(false);

  const listas = paginas.filter((p) => typeof svgs[p.numero] === 'string');
  if (listas.length === 0) return null;

  const exportar = async () => {
    setYendo(true);
    setError(false);
    try {
      for (const p of listas) {
        const svg = svgs[p.numero];
        if (!svg) continue;
        const blob = await paginaComoImagen(svg, p.ancho, p.alto, { formato });
        descargarBlob(blob, nombreDePagina(nombre, p.numero, paginas.length, formato));
      }
    } catch {
      setError(true);
    } finally {
      setYendo(false);
    }
  };

  return (
    <section class="border-border flex flex-col gap-2 border-t pt-4">
      <h3 class="text-text text-sm font-medium">{t('pdf.tools.images')}</h3>
      <p class="text-text-muted text-2xs">
        {t('pdf.tools.images.help', { n: String(listas.length), total: String(paginas.length) })}
      </p>
      <select
        value={formato}
        onChange={(e) => setFormato((e.target as HTMLSelectElement).value as FormatoImagen)}
        class="border-border bg-surface text-text sytue-focus-ring self-start rounded-md border px-2 py-1.5 text-sm"
        aria-label={t('pdf.tools.images.format')}
      >
        <option value="png">PNG</option>
        <option value="jpeg">JPEG</option>
      </select>
      <button
        type="button"
        disabled={yendo}
        onClick={() => void exportar()}
        class="border-border text-text sytue-focus-ring rounded-control self-start border px-3 py-1.5 text-xs disabled:opacity-40"
      >
        {t('pdf.tools.images.run')}
      </button>
      {error && <p class="text-danger-text text-xs">{t('pdf.tools.images.error')}</p>}
    </section>
  );
}

/** El nombre del fichero sin ruta ni extensión, que es la base de las imágenes. */
function baseDeNombre(path: string): string {
  const hoja = path.split('/').pop() ?? 'documento';
  return hoja.replace(/\.pdf$/i, '') || 'documento';
}

/**
 * Comprimir, recortar y preparar para archivo.
 *
 * Comprimir enseña el AHORRO al terminar, no un «listo»: quien abre esto lo hace
 * para que el fichero pese menos, así que lo único que quiere saber es cuánto
 * menos pesa — y si no bajó, también hay que decirlo.
 */
function Herramientas({
  t,
  path,
  clave,
  onAplicar,
  onCerrar,
  onRepasar,
  onImprenta,
  trabajando,
  paginas,
  svgs,
}: {
  t: ReturnType<typeof docsT>;
  path: string;
  clave: string;
  onAplicar: Aplicar;
  onCerrar: () => void;
  onRepasar?: (() => void) | undefined;
  onImprenta?: (() => void) | undefined;
  trabajando: boolean;
  paginas: Pagina[];
  svgs: Record<number, string>;
}) {
  const fuente = useFuentePdf(path);
  const vista = useVista();
  const paso = usePaso();
  const [nivel, setNivel] = useState(paso?.campos.nivel ?? 'equilibrada');
  const [paraLaWeb, setParaLaWeb] = useState(paso?.campos.web === '1');
  // En una acción solo está lo del paso.
  const se = (que: string) => !paso || paso.op === que;
  const suyos = paso?.campos.margenes ?? 'auto';
  const [propios, setPropios] = useState(suyos === 'auto' ? '20,20,20,20' : suyos);
  const [margenes, setMargenes] =
    vista && !paso ? [vista.margenes, vista.setMargenes] : [propios, setPropios];
  const [informe, setInforme] = useState<InformeArchivo | null>(null);
  const [idioma, setIdioma] = useState(paso?.campos.idioma ?? 'es-ES');

  const claveNivel: Record<string, DocsKey> = {
    'sin-perdida': 'pdf.tools.level.lossless',
    equilibrada: 'pdf.tools.level.balanced',
    fuerte: 'pdf.tools.level.strong',
  };

  const archivar = (
    <div class="mt-1 flex items-end gap-2">
      <label class="text-text-muted text-2xs flex flex-1 flex-col gap-1">
        {t('pdf.tools.archive.lang')}
        <input
          value={idioma}
          onInput={(e) => setIdioma((e.target as HTMLInputElement).value)}
          class="border-border bg-surface text-text sytue-focus-ring rounded-md border px-2 py-1 text-xs"
        />
      </label>
      <button
        type="button"
        disabled={trabajando}
        onClick={() =>
          void onAplicar(
            {
              op: 'archivo',
              campos: { nivel: '2B', idioma },
              sufijo: t('pdf.suffix.archived'),
            },
            '',
          )
        }
        class="bg-primary sytue-focus-ring rounded-control px-3 py-1.5 text-xs font-medium text-[var(--sytue-on-primary)] hover:bg-[var(--sytue-primary-hover)] disabled:opacity-40"
      >
        {t('pdf.tools.archive.run')}
      </button>
    </div>
  );

  return (
    <div class="flex flex-col gap-5">
      {se('comprimir') && (
        <section class="flex flex-col gap-2">
          <h3 class="text-text text-sm font-medium">{t('pdf.tools.compress')}</h3>
          <select
            value={nivel}
            onChange={(e) => setNivel(e.currentTarget.value)}
            class="border-border bg-surface text-text sytue-focus-ring rounded-md border px-2 py-1.5 text-sm"
            aria-label={t('pdf.tools.level')}
          >
            <option value="sin-perdida">{t('pdf.tools.lossless')}</option>
            <option value="equilibrada">{t('pdf.tools.balanced')}</option>
            <option value="fuerte">{t('pdf.tools.strong')}</option>
          </select>
          <p class="text-text-subtle text-2xs">
            {t(claveNivel[nivel] ?? 'pdf.tools.level.balanced')}
          </p>
          <label class="text-text-muted flex items-center gap-2 text-xs">
            <Checkbox
              checked={paraLaWeb}
              onChange={(e) => setParaLaWeb((e.target as HTMLInputElement).checked)}
            />
            {t('pdf.tools.compress.web')}
          </label>
          <button
            type="button"
            disabled={trabajando}
            onClick={() =>
              void onAplicar(
                {
                  op: 'comprimir',
                  campos: { nivel, ...(paraLaWeb && { web: '1' }) },
                  sufijo: t('pdf.suffix.compressed'),
                },
                '',
              )
            }
            class="bg-primary sytue-focus-ring rounded-control self-start px-3 py-1.5 text-xs font-medium text-[var(--sytue-on-primary)] hover:bg-[var(--sytue-primary-hover)] disabled:opacity-40"
          >
            {t('pdf.tools.compress.run')}
          </button>
          {!paso && <EspacioDelDocumento t={t} path={path} clave={clave} />}
        </section>
      )}

      {se('recortar') && (
        <section class="border-border flex flex-col gap-2 border-t pt-4">
          <h3 class="text-text text-sm font-medium">{t('pdf.tools.crop')}</h3>
          <label class="text-text-muted flex flex-col gap-1 text-xs">
            {t('pdf.tools.crop.margins')}
            <input
              value={margenes}
              onInput={(e) => setMargenes((e.target as HTMLInputElement).value)}
              placeholder="20,20,20,20"
              class="border-border bg-surface text-text sytue-focus-ring rounded-md border px-2 py-1.5 text-sm"
            />
            <span class="text-text-subtle text-2xs">{t('pdf.tools.crop.help')}</span>
          </label>
          <RecorteAyudado
            t={t}
            total={paginas.length}
            margenes={margenes}
            onAplicar={onAplicar}
            onCerrar={onCerrar}
            trabajando={trabajando}
          />
        </section>
      )}

      {!paso && (
        <section class="border-border flex flex-col gap-2 border-t pt-4">
          <h3 class="text-text text-sm font-medium">{t('pdf.tools.gray')}</h3>
          <p class="text-text-muted text-2xs">{t('pdf.tools.gray.help')}</p>
          <button
            type="button"
            disabled={trabajando}
            onClick={() => void onAplicar({ op: 'grises', sufijo: t('pdf.suffix.gray') }, '')}
            class="border-border text-text sytue-focus-ring rounded-control self-start border px-3 py-1.5 text-xs disabled:opacity-40 max-sm:min-h-[max(44px,2.75rem)] pointer-coarse:min-h-[max(44px,2.75rem)]"
          >
            {t('pdf.tools.gray.run')}
          </button>
        </section>
      )}

      {se('escaneos') && (
        <MejorarEscaneos
          t={t}
          total={paginas.length}
          onAplicar={onAplicar}
          trabajando={trabajando}
        />
      )}

      {se('tamano') && (
        <TamanoDePaginas t={t} paginas={paginas} onAplicar={onAplicar} trabajando={trabajando} />
      )}

      {/* Reconocer texto necesita el servicio de OCR: con el PDF en la bóveda, no. */}
      {!fuente.local && se('reconocer-texto') && (
        <Reconocer
          t={t}
          path={path}
          onAplicar={onAplicar}
          onRepasar={onRepasar}
          trabajando={trabajando}
        />
      )}

      {!paso && (
        <ExportarImagenes t={t} nombre={baseDeNombre(path)} paginas={paginas} svgs={svgs} />
      )}

      {se('archivo') && (
        <section class="border-border flex flex-col gap-2 border-t pt-4">
          <h3 class="text-text text-sm font-medium">{t('pdf.tools.archive')}</h3>
          <p class="text-text-muted text-2xs">{t('pdf.tools.archive.help')}</p>
          {paso ? (
            archivar
          ) : (
            <button
              type="button"
              disabled={trabajando}
              onClick={() => {
                void fuente
                  .comprobarArchivo()
                  .then(setInforme)
                  .catch(() => setInforme(null));
              }}
              class="border-border text-text sytue-focus-ring rounded-control self-start border px-3 py-1.5 text-xs disabled:opacity-40"
            >
              {t('pdf.tools.archive.check')}
            </button>
          )}
          {informe && (
            <div class="flex flex-col gap-1">
              <p class={`text-xs ${informe.se_puede ? 'text-success-text' : 'text-warning-text'}`}>
                {informe.cumple_pdfa
                  ? t('pdf.tools.archive.ok')
                  : informe.se_puede
                    ? t('pdf.tools.archive.fixable')
                    : t('pdf.tools.archive.notYet')}
              </p>
              {(informe.problemas ?? []).map((pr) => (
                <p key={pr.codigo} class="text-text-subtle text-2xs">
                  {pr.arreglable && informe.se_puede ? '\u2713 ' : '\u2022 '}
                  {t(claveDeProblema(pr))}
                  {pr.detalle ? ` (${pr.detalle})` : ''}
                </p>
              ))}
              {informe.se_puede && archivar}
            </div>
          )}
        </section>
      )}

      {onImprenta && (
        <section class="border-border flex flex-col gap-2 border-t pt-4">
          <h3 class="text-text text-sm font-medium">{t('pdf.press')}</h3>
          <p class="text-text-muted text-2xs">{t('pdf.press.help')}</p>
          <Button size="sm" variant="secondary" class="self-start" onClick={onImprenta}>
            {t('pdf.press.open')}
          </Button>
        </section>
      )}

      {!paso && (
        <section class="border-border flex flex-col gap-2 border-t pt-4">
          <h3 class="text-text text-sm font-medium">{t('pdf.links.fromText')}</h3>
          <p class="text-text-muted text-xs">{t('pdf.links.fromText.help')}</p>
          <button
            type="button"
            disabled={trabajando}
            onClick={() =>
              void onAplicar({ op: 'enlaces', datos: { direcciones: true } }, t('pdf.links.saved'))
            }
            class="border-border text-text sytue-focus-ring rounded-control self-start border px-2 py-1.5 text-xs disabled:opacity-40"
          >
            {t('pdf.links.fromText')}
          </button>
        </section>
      )}
    </div>
  );
}

/** Códigos de incumplimiento del motor, traducidos. */
function claveDeProblema({ codigo, arreglable }: IncumplimientoArchivo): DocsKey {
  if (codigo === 'fuenteSinIncrustar' && arreglable) return 'pdf.archive.fontLookalike';
  const conocidos: Record<string, DocsKey> = {
    cifrado: 'pdf.archive.encrypted',
    fuenteSinIncrustar: 'pdf.archive.fontNotEmbedded',
    conJavaScript: 'pdf.archive.javascript',
    conAdjuntos: 'pdf.archive.attachments',
    conAccionDeApertura: 'pdf.archive.openAction',
    sinMetadatosXMP: 'pdf.archive.noXMP',
    sinEstructura: 'pdf.archive.noStructure',
    sinIdioma: 'pdf.archive.noLang',
    imagenSinAlternativo: 'pdf.archive.noAltText',
  };
  return conocidos[codigo] ?? 'pdf.archive.other';
}

/** Dónde van los botones de la herramienta abierta: el pie de `Dialogos`. */
const PieDeHerramienta = createContext<Element | null>(null);

/** El `id` del formulario de la herramienta abierta: el `submit` vive en el pie, fuera de
 *  él, y lo envía con `form`. Solo hay una abierta a la vez. */
const FORM_HERRAMIENTA = 'pdf-herramienta';

function BotonesDialogo({
  t,
  onCerrar,
  trabajando,
}: {
  t: ReturnType<typeof docsT>;
  onCerrar: () => void;
  trabajando: boolean;
}) {
  const pie = useContext(PieDeHerramienta);
  // Los de la suite, en el pie del diálogo (con `form`, que es lo que los ata a su
  // formulario desde fuera), a partes iguales en el teléfono. Eran dos botones propios
  // de 30 px al final del cuerpo, que en el teléfono quedaban fuera de la vista.
  const botones = (
    <div class="flex flex-wrap justify-end gap-2 max-md:items-stretch max-md:[&>*]:flex-[1_1_calc(50%_-_0.25rem)] max-md:[&>button]:min-h-11">
      <Button type="button" variant="ghost" onClick={onCerrar}>
        {t('pdf.cancel')}
      </Button>
      <Button type="submit" form={FORM_HERRAMIENTA} disabled={trabajando}>
        {t('pdf.apply')}
      </Button>
    </div>
  );
  return pie ? createPortal(botones, pie) : botones;
}

/** El fichero como dataURL, para los binarios que viajan en un cuerpo JSON. */
function comoDataURL(f: Blob): Promise<string> {
  return new Promise((resolver, rechazar) => {
    const lector = new FileReader();
    lector.onload = () =>
      typeof lector.result === 'string'
        ? resolver(lector.result)
        : rechazar(new Error('no se pudo leer el fichero'));
    lector.onerror = () => rechazar(lector.error ?? new Error('no se pudo leer el fichero'));
    lector.readAsDataURL(f);
  });
}
