/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * NotesApp — isla raíz de Sytue Notepads. Monta la Sytue Shell y, debajo, el
 * AppShell canónico: árbol de cuadernos a la izquierda, lienzo a la derecha.
 *
 * TRES DECISIONES QUE EXPLICAN EL RESTO DEL FICHERO
 *
 * 1. La CLAVE de un cuaderno cifrado vive solo en memoria y solo mientras la
 *    pestaña está abierta. No va a `localStorage` ni a `sessionStorage`: son
 *    legibles por cualquier script de la página, y guardar ahí la llave de lo
 *    que se acaba de cifrar vaciaría el cifrado de contenido.
 * 2. Se guarda al SALIR de la nota, no en cada tecla. Un lienzo de cuarenta
 *    notas con guardado por pulsación son cuarenta conversaciones abiertas con
 *    el servicio para escribir una frase.
 * 3. Los cambios se pintan ANTES de que el servicio conteste (actualización
 *    optimista) y se revierten si falla. Arrastrar una nota y verla volver medio
 *    segundo después es peor que no arrastrarla.
 */
import type { JSX } from 'preact';
import { useCallback, useEffect, useLayoutEffect, useMemo, useState, useRef } from 'preact/hooks';
import {
  CompartirConPersonas,
  FranjaPeticion,
  LinkedServices,
  SytueShell,
  abrirHojaDeAtajos,
  genteDeLaOrganizacion,
  pideCrear,
  useAtajosDeApp,
  type NivelCompartido,
} from '@sytue/shell';
import { useConnectivity } from '@sytue/offline/preact';
import {
  AppShell,
  Button,
  EmptyState,
  Icon,
  IconButton,
  Input,
  MenuItem,
  MenuSeparator,
  Modal,
  Sidebar,
  SidebarItem,
  SidebarSection,
  SidebarAction,
  SIDEBAR_ACTION_CLASS,
  cx,
  useConfirm,
  useToast,
  esAtajoDeApp,
  enCampoDeTexto,
  enTandas,
  haySuperposicionAbierta,
  useBarraUnica,
  useDedo,
  useMobileBack,
  copiarAlPortapapeles,
  useUltimo,
  withBase,
  marcarAppLista,
} from '@sytue/ui';
import { esCuentaPersonal, type SytueUser } from '@sytue/auth';
import { MARCA_ORG, RE_SLUG_ORG, colorDeUsuario, rutaConOrg } from '@sytue/config';
import { contiene, translate, type Locale } from '@sytue/i18n';
import { useI18n } from '@sytue/i18n/preact';
import type {
  Note,
  NoteInput,
  NoteKind,
  NoteState,
  Notebook,
  NotebookInput,
  Reminder,
  Tag,
  TrashedNote,
} from '@sytue/api-clients';
import { useT } from '../i18n/index.js';
import {
  abrirContenidoNota,
  lectorDeNotas,
  cifrarContenidoNota,
  migrarNotasCifradas,
  datosPublicos,
  NoteDataPrecisionError,
} from '../client/notesEncrypted.js';
import * as api from '../client/notesApi.js';
import { getAccessToken } from '@sytue/auth/client';
import {
  DESTINO_POR_ORIGEN,
  FORMATOS_EXPORT,
  type Elegible,
  type FormatoExport,
  type OrigenSuite,
} from '../client/notesApi.js';
import { NoteCanvas, type ClaroPorNota } from './NoteCanvas.js';
import type { NoteAttachment } from './NoteCard.js';
import {
  CuadernosFavoritos,
  NotebookTree,
  cuadernosFavoritos,
  type AccionesDeCuaderno,
} from './NotebookTree.js';
import { Revision } from './Revision.js';
import { ArchivosDelCuaderno } from './ArchivosDelCuaderno.js';
import { ReemplazarEnCuaderno } from './ReemplazarEnCuaderno.js';
import { UnaDeVarias } from './UnaDeVarias.js';
import { useAutobloqueo } from './useAutobloqueo.js';
import { useVariasNotas } from './useVariasNotas.js';
import { NotebookSettings } from './NotebookSettings.js';
import { MoverNotaModal } from './MoverNotaModal.js';
import { RecordatorioModal } from './RecordatorioModal.js';
import { ORDENES, esOrden, ordenarNotas, type Orden } from '../client/orden.js';
import { PASO_CASCADA } from '../client/libre.js';
import { BacklinksPanel } from './BacklinksPanel.js';
import { NoteInfo } from './NoteInfo.js';
import { VersionesNota, type ClaroDeVersion } from './VersionesNota.js';
import { NotasSoloLectura } from './PublicNotebook.js';
import { EsqueletoCuaderno, EsqueletoCuadernos } from './Esqueletos.js';
import { NoteTree } from './NoteTree.js';
import { PanelCompartidas } from './Compartidas.js';
import { PanelPapelera } from './Papelera.js';
import { PanelBusqueda, type EstadoBusqueda } from './PanelBusqueda.js';
import type { Captura } from '../client/captura.js';
import { sincronizarEnlaces, urlDeNota, type DestinoInterno } from '../client/enlaces.js';
import { Historial, type Accion } from '../client/historial.js';
import type { FuentesDeEnlace } from './LinkTool.js';
import { EncryptedBackupUnavailable } from '../client/onexGuard.js';
import { principioDe, type VistaPrevia } from './VistaPreviaEnlace.js';
import { AbrirRapido } from './AbrirRapido.js';
import { PassphraseDialog } from './PassphraseDialog.js';
import { ConflictoNota, type VersionDeNota } from './ConflictoNota.js';
import {
  Versiones,
  conVersion,
  datosDeCopia,
  esConflicto,
  mismoContenido,
} from '../client/conflicto.js';
import { SuitePicker } from './SuitePicker.js';
import { TagsModal } from './TagsModal.js';
import { Glyph, type GlyphName } from './glyphs.js';
import { MenuDeAcciones } from './MenuDeAcciones.js';
import { IconPickerModal } from './IconPickerModal.js';
import { NotebookDashboard } from './NotebookDashboard.js';
import { NuevaTareaModal, PanelTareas, PosponerModal, type DestinoDeTarea } from './Tareas.js';
import { PanelRecordatorios } from './Recordatorios.js';
import { SeleccionDeNotas } from './SeleccionDeNotas.js';
import { TableroDeNotas } from './TableroDeNotas.js';
import type { RichTextProps } from './RichText.js';
import { adjuntosDe } from './adjuntos-texto.js';
import {
  CLAVE_PLANTILLA,
  CLAVE_PROTEGIDA,
  conMarca,
  estaMarcada,
  estaProtegida,
} from '../client/marcas.js';
import { enlazarMenciones } from '../client/menciones.js';
import { cifradoDisponible, type ClaveConBytes } from '../client/crypto.js';
import { Llaves } from '../client/llaves.js';
import { SinCifrar, duplicarCuaderno } from '../client/duplicar.js';
import {
  descifrarVolcadoCifrado,
  importarVolcadoCifrado,
  leerVolcadoCifrado,
  type DatosImportacionCifrada,
  type VolcadoCifrado,
} from '../client/importarCifrado.js';
import { conEstado } from '../client/tablero.js';
import { textoParaCopiar } from '../client/copiarNota.js';
import { notasRecordadas, rotuloRecordatorio } from '../client/recordatorios.js';
import { SIN_RECORRIDO, pasoDe, visitar, type Lugar } from '../client/recorrido.js';
import {
  MINUTOS_DE_BLOQUEO,
  ORDEN_DEL_DIARIO,
  TAMANOS_DE_TEXTO,
  alternarFavorito,
  anotarOrden,
  anotarReciente,
  anotarTablero,
  conBusqueda,
  olvidarRama,
  guardarAutobloqueo,
  guardarBusquedas,
  guardarPlantillas,
  guardarPlegados,
  guardarTamano,
  leerAutobloqueo,
  leerBusquedas,
  leerFavoritos,
  leerOrdenes,
  leerPlantillas,
  leerPlegados,
  leerRecientes,
  leerTableros,
  leerTamano,
  plantillasAlDia,
  type Reciente,
} from '../client/recuerdos.js';
import { atajosDeNotepads } from './atajos-app.js';
import { DiasVista, EsteDia, type VistaDiario } from './DiasVista.js';
import { FalloDePagina } from './EstadosPagina.js';
import {
  atajoDiario,
  cuadernosDelArbol,
  desplazarDia,
  diaLocal,
  enfocarNotas,
  repartirEnNota,
  resumenNota,
  type Enfoque,
} from '../client/diario.js';
import {
  CANAL,
  claveAlmacen,
  PREFIJO_DIA,
  conClientId,
  descartar,
  diaSinConexion,
  encolar,
  esFalloDeRed,
  olvidarNotas,
  guardarCuadernos,
  guardarNotas,
  leerCuadernos,
  leerNotas,
  pendientes,
  vaciar,
  type CapturaPendiente,
} from '../client/cola.js';
import { contenidoPlantilla, datosDePlantilla, rellenarPlantilla } from '../client/plantillas.js';
import { intlTag } from '@sytue/i18n';
import { PanelArchivo, PanelFijadas } from './Archivo.js';
import { enArbol as cuadernosEnArbol, raicesArchivadas } from '../client/archivo.js';
import {
  colocarCuaderno,
  destinosDeCuaderno,
  moverCuadernoA,
  type CambioCuaderno,
  type ColocacionCuaderno,
  ramaDe,
} from '../client/cuadernos.js';
import { reponerFamilia } from '../client/arbol.js';

interface Props {
  user: SytueUser;
  hubBaseUrl: string;
  /** Idioma ya negociado en el servidor (middleware). Nunca se detecta aquí. */
  locale: Locale;
  /**
   * URL pública de esta app CON la org de la sesión (ADR 0056), para componer
   * los enlaces entre notas. El enlace público de un cuaderno (`/p/<token>`) no
   * sale de aquí: NotebookSettings lo compone sin org, que es para anónimos.
   */
  publicBase: string;
  /** Cuaderno y nota que pide la URL (deep-link del Hub o de Rooms). */
  notebookInicial?: string | undefined;
  notaInicial?: string | undefined;
  /** Slug del título al que llegar dentro de la nota (`?h=`). */
  anclaInicial?: string | undefined;
  /**
   * `<tipo>:<id>` de un objeto de la suite con el que la nota debe nacer
   * vinculada. Se llega así desde «escribir una nota para este evento» de Sytue
   * Calendar y desde «guardar en Notes» de Sytue Rooms.
   */
  vinculoInicial?: string | undefined;
  rotuloInicial?: string | undefined;
  /** Nota compartida conmigo que pide la URL (`?shared=`, el aviso `notes.shared`). */
  compartidaInicial?: string | undefined;
}

/** Los que salen de un selector contra otra app de la suite. */
const TIPOS_DE_LA_SUITE: {
  origen: OrigenSuite;
  kind: NoteKind;
  label: string;
  glyph: GlyphName;
}[] = [
  { origen: 'drive', kind: 'drive', label: 'note.fromDrive', glyph: 'file' },
  { origen: 'docs', kind: 'doc', label: 'note.fromDocs', glyph: 'file' },
  { origen: 'calendar', kind: 'event', label: 'note.fromCalendar', glyph: 'note' },
  { origen: 'rooms', kind: 'room', label: 'note.fromRooms', glyph: 'link' },
  // La referencia a otra NOTA va la última y separada del resto por lo que es:
  // las cuatro de arriba traen algo de fuera, esta teje el cuaderno consigo
  // mismo. Es la mitad que faltaba de «qué apunta aquí».
  { origen: 'notes', kind: 'crossref', label: 'note.fromNotes', glyph: 'notebook' },
];

/** Quita las claves `undefined` de un parche: con el spread, un `undefined`
 *  explícito PISA el valor bueno, que es justo lo contrario de «no lo toques». */
function limpiar<T extends object>(patch: T): Partial<T> {
  return Object.fromEntries(Object.entries(patch).filter(([, v]) => v !== undefined)) as Partial<T>;
}

/** Dónde está una nota en su cuaderno: lo que hay que mandar para devolverla a su sitio. */
const sitioDe = (n: Note): PosicionDeNota => ({
  x: n.x,
  y: n.y,
  col: n.col,
  position: n.position,
  group_id: n.group_id ?? null,
});

/** El estado que una nota tiene de una etiqueta, o null. */
const estadoDe = (n: Note, tagId: string): string | null =>
  n.states?.find((s) => s.tag_id === tagId)?.state_id ?? null;

/** Qué tipo de nota nace de cada destino que puede llegar por `?link=`. */
const TIPO_POR_DESTINO: Record<string, NoteKind> = {
  calendar_event: 'event',
  room_channel: 'room',
  room_message: 'room',
  docs_document: 'doc',
  drive_file: 'drive',
  note: 'crossref',
  notebook: 'crossref',
};

type Vista =
  'notebook' | 'search' | 'trash' | 'shared' | 'tasks' | 'pinned' | 'reminders' | 'archive';
/** Las páginas que se piden al entrar y pueden no llegar. */
type PaginaQueCarga = Extract<Vista, 'pinned' | 'trash' | 'tasks' | 'shared' | 'reminders'>;

interface ParcheDeNota {
  /** Convertir una línea de texto en tarea o al revés (`convertirNota`, client/diario.ts). */
  kind?: 'text' | 'todo' | undefined;
  title?: string | undefined;
  content?: string | undefined;
  checked?: boolean | undefined;
  /** Cancelar (true) o reactivar (false) una tarea. */
  cancelled?: boolean | undefined;
  pinned?: boolean | undefined;
  collapsed?: boolean | undefined;
  data?: Record<string, unknown> | undefined;
}
/** Lo que pide «Buscar»: el máximo del servicio, para que sus filtros tengan de dónde. */
const TODO_LO_QUE_CABE = 100;
interface PosicionDeNota {
  x: number;
  y: number;
  col: number;
  position: number;
  group_id?: string | null;
}
/** `historial: false` cuando la llamada VIENE de deshacer o rehacer. */
interface OpcionesDeAccion {
  historial?: boolean;
  /** Guardado, lo dice con «Deshacer»; y cómo se deshace, si no es volver a lo de antes. */
  aviso?: { titulo: string; deshacer: () => void | Promise<void> };
  /** Agrupa en una sola entrada de deshacer los guardados de una misma edición. */
  fusion?: string;
}

/** Un guardado que ha chocado con el de otro dispositivo, a la espera de decidir. */
interface ConflictoAbierto {
  id: string;
  notebookId: string;
  kind: 'text' | 'todo';
  /** La nota de pantalla sobre la que se editó. */
  vista: Note;
  /** Lo de aquí, listo para mandar (cifrado si el cuaderno lo está). */
  input: NoteInput;
  /** Lo de aquí, en claro. */
  mia: { title: string; content: string; data: Record<string, unknown> };
  /** La versión del servidor, y su texto en claro. */
  otra: Note;
  otraClaro: VersionDeNota;
}

export function NotesApp(props: Props): JSX.Element {
  // The view consumes the shell providers; a new identity also clears pending notices and drafts.
  return (
    <SytueShell
      key={JSON.stringify([props.user.id, props.user.tenant])}
      currentApp="notes"
      user={props.user}
      hubBaseUrl={props.hubBaseUrl}
      accessToken={getAccessToken}
      locale={props.locale}
    >
      <NotesView {...props} />
    </SytueShell>
  );
}

function NotesView({
  user,
  locale,
  publicBase,
  notebookInicial,
  notaInicial,
  anclaInicial,
  vinculoInicial,
  rotuloInicial,
  compartidaInicial,
}: Props): JSX.Element {
  const t = useT(locale);
  // Lo que dice igual toda la suite, del catálogo común.
  const tc = useI18n().t;
  const toast = useToast();
  const { confirmar, dialogo: confirmacion } = useConfirm();
  const offline = useConnectivity() === 'offline';

  const [notebooks, setNotebooks] = useState<Notebook[]>([]);
  const [activo, setActivo] = useState<Notebook | null>(null);
  const [notes, setNotes] = useState<Note[]>([]);
  const [tags, setTags] = useState<Tag[]>([]);
  const [vista, setVista] = useState<Vista>(compartidaInicial ? 'shared' : 'notebook');
  const [cargandoArbol, setCargandoArbol] = useState(true);
  const [reordenandoCuadernos, setReordenandoCuadernos] = useState(false);
  const [reordenandoNotas, setReordenandoNotas] = useState(false);
  const [capturaHost, setCapturaHost] = useState<HTMLDivElement | null>(null);
  // Lo que se pega con varias líneas sobre una lista entra por la captura (una nota por línea).
  const pegarEnCaptura = useRef<((texto: string) => boolean) | null>(null);
  const [cargandoNotas, setCargandoNotas] = useState(false);
  const [errorArbol, setErrorArbol] = useState(false);
  // El cuaderno abierto cuyas notas no han llegado; `intentoNotas` sube para volver a pedirlas.
  const [falloNotas, setFalloNotas] = useState<string | null>(null);
  const [intentoNotas, setIntentoNotas] = useState(0);
  // Las notas del primer cuaderno ya llegaron (o no había ninguno que abrir).
  const notasLlegaron = useRef(false);
  const [seleccionada, setSeleccionada] = useState<string | null>(notaInicial ?? null);
  // El título al que llegar dentro de la nota elegida: viene de un enlace con
  // `h=`. Se consume una vez pintada la nota, y se olvida.
  const [ancla, setAncla] = useState<string | null>(anclaInicial ?? null);
  const [filtro, setFiltro] = useState('');
  const [enfoque, setEnfoque] = useState<Enfoque>('all');
  // Día, Semana o Días en un diario. `versionDiario` sube con cada cambio que las
  // otras vistas del diario no ven pasar (mover a otro día, crear un evento).
  const [vistaDiario, setVistaDiario] = useState<VistaDiario>('day');
  const [versionDiario, setVersionDiario] = useState(0);
  const [openingDay, setOpeningDay] = useState(false);
  const captureDraftsRef = useRef(new Map<string, string>());
  const cuadernoCifrado = activo?.encrypted ? activo.id : null;
  useLayoutEffect(() => {
    // También purga el borrador anterior a activar el cifrado: no puede reaparecer
    // si el cuaderno vuelve después a texto sin cifrar.
    for (const nb of notebooks) {
      if (nb.encrypted) captureDraftsRef.current.delete(nb.id);
    }
    if (cuadernoCifrado) captureDraftsRef.current.delete(cuadernoCifrado);
  }, [notebooks, cuadernoCifrado]);
  useLayoutEffect(() => () => captureDraftsRef.current.clear(), []);
  const openingDayRef = useRef(false);
  const activeId = useRef(activo?.id);
  activeId.current = activo?.id;
  const [filtroEstado, setFiltroEstado] = useState<string | null>(null);
  const [resultados, setResultados] = useState<api.NoteHit[]>([]);
  // Lo que se está enseñando: buscando, los resultados o un fallo. Un fallo NO es
  // «no se ha encontrado nada»: decirlo así es afirmar algo que no se ha mirado.
  const [estadoBusqueda, setEstadoBusqueda] = useState<EstadoBusqueda>('listo');
  // La respuesta de una búsqueda vieja no pisa la de la última.
  const ultimaBusqueda = useRef(0);
  // null mientras llegan: la página pinta sus filas en gris, no «está vacía».
  const [papelera, setPapelera] = useState<TrashedNote[] | null>(null);
  const [fijadas, setFijadas] = useState<api.NoteHit[] | null>(null);
  // La página que no ha podido cargar (Fijadas, Papelera, Tareas o «Compartido
  // conmigo»): pinta el fallo con «Reintentar» en vez de decir que no hay nada.
  const [falloPagina, setFalloPagina] = useState<PaginaQueCarga | null>(null);
  // Los #hashtags de las notas, y la consulta con la que se abre «Buscar notas»
  // (vacía desde la barra lateral, `#plan` al pulsar un hashtag).
  const [hashtags, setHashtags] = useState<api.Hashtag[]>([]);
  const [consulta, setConsulta] = useState('');
  // «Compartido conmigo»: las notas sueltas que me han dado, y la que tengo abierta.
  const [compartidas, setCompartidas] = useState<api.SharedNote[] | null>(null);
  const [compartidaAbierta, setCompartidaAbierta] = useState<string | null>(
    compartidaInicial ?? null,
  );
  // «Tareas»: las de todos los cuadernos en un estado; null mientras carga.
  const [estadoTareas, setEstadoTareas] = useState<api.TaskState>('open');
  const [tareas, setTareas] = useState<api.Task[] | null>(null);
  // La tarea que se está posponiendo (diálogo «Posponer»).
  const [aPosponer, setAPosponer] = useState<Note | null>(null);
  // Ocultar las tareas terminadas o verlas tachadas. Preferencia de quien mira.
  const [ocultarTerminadas, setOcultarTerminadas] = useState(() => {
    try {
      return localStorage.getItem('sytue.notes.ocultarTerminadas') === '1';
    } catch {
      return false;
    }
  });
  const cambiarOcultarTerminadas = useCallback((v: boolean) => {
    setOcultarTerminadas(v);
    try {
      localStorage.setItem('sytue.notes.ocultarTerminadas', v ? '1' : '0');
    } catch {
      // Sin almacenamiento vale para esta sesión.
    }
  }, []);
  // El diálogo de «Compartir con personas» abierto: de un cuaderno o de una nota.
  const [compartirCon, setCompartirCon] = useState<{
    endpoint: string;
    nombre: string;
    niveles: readonly NivelCompartido[];
  } | null>(null);

  // Cifrado: la clave del cuaderno abierto y los contenidos ya descifrados. Viven solo
  // mientras está abierto; quien recuerda la clave de una vez para otra es el llavero.
  const [claveGuardada, setClave] = useState<CryptoKey | null>(null);
  const [claroGuardado, setClaro] = useState<ClaroPorNota>({});
  const cryptoScope = JSON.stringify([
    user.id,
    user.tenant,
    activo?.id,
    activo?.encrypted,
    activo?.crypto,
  ]);
  const cryptoScopeRef = useRef(cryptoScope);
  cryptoScopeRef.current = cryptoScope;
  const claveScope = useRef('');
  const clave = claveScope.current === cryptoScope ? claveGuardada : null;
  const claveRef = useRef(clave);
  claveRef.current = clave;
  const claro = useMemo<ClaroPorNota>(() => (clave ? claroGuardado : {}), [clave, claroGuardado]);
  // De qué clave, y de las notas de qué cuaderno, es `claro`: hasta entonces la pantalla
  // está cargando, y no enseñando un cuaderno cerrado que se abre un instante después.
  const [claroDe, setClaroDe] = useState<{ key: CryptoKey; leido: string | null } | null>(null);
  const [leerNota] = useState(lectorDeNotas);

  // El llavero (client/llaves.ts): el cuaderno cifrado, ya buscado en este equipo o
  // buscándose en la cuenta, por su `cryptoScope`.
  const llaves = useMemo(() => new Llaves(user.id, user.tenant), [user.id, user.tenant]);
  const cifradoActivo =
    activo?.encrypted && activo.crypto ? { id: activo.id, crypto: activo.crypto } : null;
  const [mirado, setMirado] = useState('');
  const [buscando, setBuscando] = useState('');
  const busqueda = useRef<AbortController | null>(null);
  const dejarDeBuscar = () => {
    busqueda.current?.abort();
    setBuscando('');
    setMirado(cryptoScope);
  };
  // La clave de un cuaderno recién cifrado, importado o duplicado, hasta que se abre.
  const recien = useRef<{ salt: string; key: CryptoKey } | null>(null);
  // El cuaderno que se abrió por su candado: si el llavero no puede, se pide la contraseña.
  const porCandado = useRef<string | null>(null);

  const [migracion, setMigracion] = useState<{
    key: CryptoKey;
    scope: string;
    /** `checking`: mirando si hay algo que cifrar. Casi nunca, y no se anuncia. */
    estado: 'checking' | 'pending' | 'done' | 'failed';
  } | null>(null);
  const migracionAbort = useRef<AbortController | null>(null);
  useEffect(
    () => () => {
      cryptoScopeRef.current = '';
      claveRef.current = null;
      migracionAbort.current?.abort();
    },
    [],
  );
  const migrando = Boolean(
    activo?.encrypted &&
    clave &&
    !activo.read_only &&
    (migracion?.key !== clave || migracion.scope !== cryptoScope || migracion.estado !== 'done'),
  );
  const [pidiendoClave, setPidiendoClave] = useState(false);

  // Diálogos.
  const [ajustes, setAjustes] = useState<{ nb: Notebook | null; parentId?: string | null } | null>(
    null,
  );
  const [editorEtiquetas, setEditorEtiquetas] = useState(false);
  const [selector, setSelector] = useState<{
    origen: OrigenSuite;
    para: 'nota' | 'compartir';
  } | null>(null);
  const [notaAEtiquetar, setNotaAEtiquetar] = useState<Note | null>(null);
  const [notaConEnlaces, setNotaConEnlaces] = useState<Note | null>(null);
  const [notaConInfo, setNotaConInfo] = useState<Note | null>(null);
  const [notaConVersiones, setNotaConVersiones] = useState<Note | null>(null);
  // Mis recordatorios, por nota: el indicador de cada fila y el diálogo que los pone.
  const [recordatorios, setRecordatorios] = useState<Record<string, Reminder>>({});
  const [notaARecordar, setNotaARecordar] = useState<Note | null>(null);
  const cargarRecordatorios = useCallback(() => {
    // Sin ellos la app sigue: solo falta el indicador.
    void api
      .listReminders()
      .then((rs) => setRecordatorios(Object.fromEntries(rs.map((r) => [r.note_id, r]))))
      .catch(() => {});
  }, []);
  useEffect(cargarRecordatorios, [cargarRecordatorios]);

  // Deshacer y rehacer a nivel de cuaderno: crear, editar, mover y eliminar. El
  // historial vive en un ref —es una máquina de estado propia— y `marca` solo
  // sirve para volver a pintar los botones cuando cambia.
  const historial = useRef(new Historial());
  const [, setMarca] = useState(0);
  const tocarHistorial = () => setMarca((m) => m + 1);
  // Las inversas se ejecutan más tarde, cuando las funciones de abajo ya son
  // otras (dependen de `notes`): se llama siempre a la versión más reciente.
  const ultimas = useRef<{
    editar: (id: string, patch: ParcheDeNota, opts?: OpcionesDeAccion) => Promise<void>;
    mover: (id: string, pos: PosicionDeNota, opts?: OpcionesDeAccion) => void;
    moverACuaderno: (note: Note, destino: Notebook, opts?: OpcionesDeAccion) => void;
    borrar: (id: string, opts?: OpcionesDeAccion) => void;
    ponerEstado: (id: string, tagId: string, stateId: string | null) => Promise<void>;
  } | null>(null);
  // Lo que trae un `.onex` (o un Markdown, un ZIP, un `.enex`) antes de decidir
  // si entra. Guarda el fichero crudo porque es lo que se importa: la vista es un
  // ensayo, no la fuente.
  const [vistaPrevia, setVistaPrevia] = useState<{
    volcado: Uint8Array<ArrayBuffer>;
    nombre: string;
    notebook: Notebook;
    notas: Note[];
    descartadas: number;
    cifrado?: DatosImportacionCifrada;
  } | null>(null);
  const [volcadoCifradoPendiente, setVolcadoCifradoPendiente] = useState<{
    volcado: Uint8Array<ArrayBuffer>;
    nombre: string;
    archivo: VolcadoCifrado;
    generacion: number;
  } | null>(null);
  const [importacionIncierta, setImportacionIncierta] = useState<{
    vista: NonNullable<typeof vistaPrevia>;
    revisada: boolean;
  } | null>(null);
  const importacionInciertaRef = useRef<typeof importacionIncierta>(null);
  const [importando, setImportando] = useState(false);
  const importacionEnCurso = useRef(false);
  const importacionVigente = useRef(true);
  const generacionVistaPrevia = useRef(0);
  useEffect(() => {
    const vigente = importacionVigente;
    const generacion = generacionVistaPrevia;
    vigente.current = true;
    return () => {
      vigente.current = false;
      generacion.current++;
    };
  }, []);
  const [notaACompartir, setNotaACompartir] = useState<Note | null>(null);
  // «Nueva tarea» desde «Tareas».
  const [nuevaTarea, setNuevaTarea] = useState(false);
  // «Recordatorios»: las notas de los míos, para poder decir su título. null, cargando.
  const [notasConAviso, setNotasConAviso] = useState<ReadonlyMap<string, Note> | null>(null);
  // «Seleccionar notas»: las marcadas; null, no se está eligiendo.
  const [marcadas, setMarcadas] = useState<ReadonlySet<string> | null>(null);
  const [loteOcupado, setLoteOcupado] = useState(false);
  const [moviendoLote, setMoviendoLote] = useState(false);
  const [etiquetandoLote, setEtiquetandoLote] = useState(false);
  // El tablero del cuaderno se deja un momento para leer una de sus notas.
  const [fueraDelTablero, setFueraDelTablero] = useState(false);
  // Los diálogos del «…» del cuaderno, y su «Modo concentración».
  const [dialogo, setDialogo] = useState<DialogoDeCuaderno | null>(null);
  const [concentrado, setConcentrado] = useState(false);
  useEffect(() => {
    setMarcadas(null);
    setFueraDelTablero(false);
    setDialogo(null);
  }, [activo?.id, vista]);
  // De qué cuaderno son las `notes` de ahora: al cambiar, durante un momento siguen siendo
  // las del anterior.
  const [cuadernoLeido, setCuadernoLeido] = useState<string | null>(null);

  const bloqueado = Boolean(activo?.encrypted && !clave);
  const abriendo =
    cifradoActivo !== null &&
    cifradoDisponible() &&
    (clave ? claroDe?.key !== clave || claroDe.leido !== cuadernoLeido : mirado !== cryptoScope);
  /** Las notas aún no se pueden enseñar: no han llegado, o se están abriendo. */
  const cargando = cargandoNotas || abriendo;

  // --- Captura sin conexión -------------------------------------------------

  // Persona y organización: ver claveAlmacen. `user.id` sigue siendo el `sub` para owner_sub.
  const almacen = claveAlmacen(user.id, user.tenant);
  // Lo que recuerda este aparato (client/recuerdos.ts).
  const [recientes, setRecientes] = useState<Reciente[]>(() => leerRecientes(almacen));
  const [plantillas, setPlantillas] = useState<Reciente[]>(() => leerPlantillas(almacen));
  const [tableros, setTableros] = useState(() => leerTableros(almacen));
  const [favoritos, setFavoritos] = useState(() => leerFavoritos(almacen));
  const [busquedas, setBusquedas] = useState(() => leerBusquedas(almacen));
  const [plegados] = useState(() => leerPlegados(almacen));
  const [ordenes, setOrdenes] = useState(() => leerOrdenes(almacen));
  const [tamano, setTamano] = useState(() => leerTamano(almacen));
  const [autobloqueo, setAutobloqueo] = useState(() => leerAutobloqueo(almacen));
  const [recorrido, setRecorrido] = useState(SIN_RECORRIDO);
  // La nota a la que se ha LLEGADO (un enlace, «Ir a», un recordatorio), no la que se toca
  // de pasada: se lleva a la vista y cuenta como abierta aunque el cuaderno sea una lista.
  const llegada = useRef<string | null>(null);
  // Se vuelve a un cuaderno con «Atrás» o «Adelante»: a donde se dejó, aunque haya nota.
  const volviendo = useRef(false);
  const [cola, setCola] = useState<CapturaPendiente[]>([]);
  const [errorCola, setErrorCola] = useState(false);
  const refrescarCola = useCallback(
    () =>
      pendientes(almacen)
        .then((entries) => {
          setCola(entries);
          setErrorCola(false);
        })
        .catch(() => setErrorCola(typeof indexedDB !== 'undefined')),
    [almacen],
  );
  // La versión más reciente: la llaman efectos e intervalos montados antes.
  const vaciarRef = useRef<() => Promise<void>>(() => Promise.resolve());

  // --- Carga ---------------------------------------------------------------

  const eliminados = useRef(new Set<string>());
  const cargarArbol = useCallback(async () => {
    setCargandoArbol(true);
    try {
      // Sin red, la última lista que llegó: es lo que permite leer sin conexión.
      const recibida = await api.listNotebooks().then(
        (l) => l,
        async (err: unknown) => {
          const guardada = await leerCuadernos(almacen).catch(() => null);
          if (!guardada) throw err;
          return guardada;
        },
      );
      const lista = recibida.filter((n) => !eliminados.current.has(n.id));
      void guardarCuadernos(almacen, lista).catch(() => undefined);
      setNotebooks(lista);
      // Aquí y no al empezar: mientras se reintenta, el carril sigue diciendo qué pasa.
      setErrorArbol(false);
      setActivo((prev) => {
        if (prev) return lista.find((n) => n.id === prev.id) ?? prev;
        return lista.find((n) => n.id === notebookInicial) ?? cuadernosEnArbol(lista)[0] ?? null;
      });
      return lista;
    } catch {
      setErrorArbol(true);
      return null;
    } finally {
      setCargandoArbol(false);
    }
  }, [notebookInicial, almacen]);

  // `sytue:app-ready`: el cuaderno ya enseña sus notas (o no hay cuaderno, o falló
  // el árbol). Lo que se presupuesta en vez del LCP y lo que espera la bóveda.
  useEffect(() => {
    if (cargandoArbol || cargandoNotas) return;
    if (notasLlegaron.current || errorArbol || !activo) marcarAppLista();
  }, [cargandoArbol, cargandoNotas, errorArbol, activo]);

  useEffect(() => {
    void cargarArbol();
    void api
      .listTags()
      .then(setTags)
      .catch(() => undefined);
  }, [cargarArbol]);

  // Al cambiar de cuaderno: fuera la clave y fuera lo descifrado. Conservarlos
  // dejaría texto en claro de un cuaderno en la memoria de otro.
  useEffect(() => {
    setClave(null);
    setClaro({});
    historial.current = new Historial();
    setEnfoque('all');
    // Y fuera las notas del anterior: si las de este no llegan, quedaban bajo su título.
    setNotes([]);
  }, [activo?.id, almacen]);
  useEffect(() => {
    setFalloNotas(null);
    // El día provisional (sin red, aún sin cuaderno) no tiene nada que leer.
    if (!activo || activo.id.startsWith(PREFIJO_DIA)) {
      setCargandoNotas(false);
      return;
    }
    let vivo = true;
    const id = activo.id;
    setCargandoNotas(true);
    api
      .listNotes(id)
      .then((n) => {
        if (!vivo || eliminados.current.has(id)) return;
        void guardarNotas(almacen, id, n).catch(() => undefined);
        setNotes(n);
        setCuadernoLeido(id);
      })
      .catch(async () => {
        // Sin red, lo que se leyó la última vez que se abrió este cuaderno.
        const guardadas = await leerNotas(almacen, id).catch(() => null);
        if (!vivo) return;
        if (guardadas) {
          setNotes(guardadas);
          setCuadernoLeido(id);
        } else setFalloNotas(id);
      })
      .finally(() => {
        if (!vivo) return;
        notasLlegaron.current = true;
        setCargandoNotas(false);
      });
    return () => {
      vivo = false;
    };
    // Solo el id: guardar los ajustes del cuaderno da otro objeto y volvería a pedirlas.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [activo?.id, almacen, intentoNotas]);
  // Lo que se captura mientras tanto demuestra que el servicio contesta: se piden las demás.
  // Solo al pasar de ninguna a alguna: si vuelve a fallar, el error y su botón siguen ahí.
  const hayNotas = notes.length > 0;
  useEffect(() => {
    if (hayNotas && falloNotas) setIntentoNotas((n) => n + 1);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [hayNotas]);

  // El cuaderno cifrado se abre solo si el llavero tiene su clave. Va detrás del efecto que
  // suelta la clave del cuaderno anterior, y a la vez que se piden las notas.
  useEffect(() => {
    if (!cifradoActivo || claveRef.current) return;
    const scope = cryptoScope;
    const control = new AbortController();
    busqueda.current = control;
    const abrirCon = (key: CryptoKey) => {
      porCandado.current = null;
      claveScope.current = scope;
      setClave(key);
      setPidiendoClave(false);
    };
    if (recien.current?.salt === cifradoActivo.crypto.salt) {
      abrirCon(recien.current.key);
      recien.current = null;
      setMirado(scope);
      return;
    }
    void (async () => {
      const aqui = await llaves.delEquipo(cifradoActivo);
      if (control.signal.aborted) return;
      let key = aqui.key;
      setMirado(scope);
      if (aqui.preguntar) {
        setBuscando(scope);
        key = await llaves.deLaCuenta(cifradoActivo, control.signal);
        if (control.signal.aborted) return;
        setBuscando('');
      }
      if (key) abrirCon(key);
      else if (porCandado.current === cifradoActivo.id) setPidiendoClave(true);
      porCandado.current = null;
    })();
    return () => control.abort();
    // `cryptoScope` es el cuaderno con su cifrado: otro objeto con lo mismo no busca otra vez.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [cryptoScope, llaves]);

  // La vista descifrada solo vive en memoria. El original del servidor se
  // conserva intacto hasta que el CAS confirma su migración completa.
  useEffect(() => {
    if (!clave) return;
    let vivo = true;
    const scope = cryptoScope;
    void Promise.all(
      notes.map((n) =>
        leerNota(clave, n).then(
          ({ claro: abierta }) => [n.id, abierta] as const,
          // Un legado incompatible permanece cerrado y conservado.
          () => null,
        ),
      ),
    ).then((leidas) => {
      if (!vivo || cryptoScopeRef.current !== scope || claveRef.current !== clave) return;
      setClaro(Object.fromEntries(leidas.filter((l) => l !== null)));
      setClaroDe({ key: clave, leido: cuadernoLeido });
    });
    return () => {
      vivo = false;
    };
  }, [clave, notes, cryptoScope, cuadernoLeido, leerNota]);

  useEffect(() => {
    if (!clave || !activo?.encrypted || !activo.crypto || activo.read_only || cargandoNotas) return;
    const scope = cryptoScope,
      id = activo.id,
      params = activo.crypto;
    const controller = new AbortController();
    migracionAbort.current = controller;
    const current = () =>
      !controller.signal.aborted && cryptoScopeRef.current === scope && claveRef.current === clave;
    setMigracion({ key: clave, scope, estado: 'checking' });
    // Con las notas recién leídas basta para saber si hay algo que cifrar. Solo si lo hay
    // se piden otra vez: antes se leía y se descifraba dos veces cada cuaderno al abrirlo.
    const alDia =
      cuadernoLeido === id
        ? Promise.all(
            notes.map((n) =>
              leerNota(clave, n).then(
                ({ claro: abierta, migrar }) =>
                  !migrar && abierta.links_json === undefined && !n.links?.length,
                () => false,
              ),
            ),
          ).then((listas) => listas.every(Boolean))
        : Promise.resolve(false);
    void alDia
      .then((nadaQueHacer) => {
        if (nadaQueHacer || !current()) return;
        setMigracion({ key: clave, scope, estado: 'pending' });
        return migrarNotasCifradas(clave, params, {
          current,
          list: async () => {
            const lista = await api.listNotes(id, controller.signal);
            if (current()) setNotes(lista);
            return lista;
          },
          save: (noteId, input) => api.migrateEncryptedContent(noteId, input, controller.signal),
          accept: (n) => {
            if (current()) setNotes((prev) => prev.map((old) => (old.id === n.id ? n : old)));
          },
        });
      })
      .then(() => {
        if (current()) setMigracion({ key: clave, scope, estado: 'done' });
      })
      .catch(() => {
        if (!current()) return;
        setMigracion({ key: clave, scope, estado: 'failed' });
        toast.notify({ tone: 'danger', title: t('crypto.migrationFailed') });
      });
    return () => {
      controller.abort();
    };
    // Una nueva respuesta de notas no debe repetir un POST incierto.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [clave, cryptoScope, cargandoNotas, cuadernoLeido]);

  // --- Escrituras ----------------------------------------------------------

  /** Prepara el cuerpo de una nota respetando el cifrado del cuaderno. */
  const conCifrado = useCallback(
    async (
      base: NoteInput,
      titulo: string,
      contenido: string,
      original?: ClaroPorNota[string],
    ): Promise<NoteInput | null> => {
      if (!activo?.encrypted) return { ...base, title: titulo, content: contenido };
      if (!clave) return null;
      const scope = cryptoScope;
      const cuerpo = {
        ...(await cifrarContenidoNota(clave, base, titulo, contenido, original)),
        expected_crypto: activo.crypto!,
      };
      return cryptoScopeRef.current === scope && claveRef.current === clave ? cuerpo : null;
    },
    [activo?.encrypted, activo?.crypto, clave, cryptoScope],
  );

  const creandoNota = useRef(false);
  const [notaAConfigurarIcono, setNotaAConfigurarIcono] = useState<Note | null>(null);

  /**
   * Crea una nota en el cuaderno abierto: la nota, `true` si ha quedado en la cola sin
   * conexión, `false` si no se ha podido. Con `sinIr` no se pasa a ella: se crea desde el
   * editor de otra, y elegirla lo cerraría con lo que se estaba escribiendo.
   */
  const nuevaNota = useCallback(
    async (
      kind: NoteKind = 'text',
      extras: Partial<NoteInput> = {},
      titulo = '',
      contenido = '',
      original?: ClaroPorNota[string],
      sinIr = false,
    ): Promise<Note | boolean> => {
      if (!activo || creandoNota.current || activo.read_only || migrando) return false;
      creandoNota.current = true;
      const scope = cryptoScope;
      const current = () =>
        cryptoScopeRef.current === scope && (!activo.encrypted || claveRef.current === clave);
      // Sin red, o en el día provisional, la nota va a la cola y sale al volver la
      // conexión. El `client_id` va SIEMPRE: si la red cae con la petición ya
      // enviada, el reintento no la duplica.
      const encolarla = async (input: NoteInput) => {
        if (!current()) return false;
        await encolar(almacen, {
          client_id: String(input.data?.client_id),
          ...(activo.id.startsWith(PREFIJO_DIA)
            ? { date: activo.daily_date ?? diaLocal(), title: activo.title }
            : { notebook_id: activo.id }),
          input,
          at: Date.now(),
        });
        if (!current()) return false;
        await refrescarCola();
        if (!offline) void vaciarRef.current();
        return true;
      };
      try {
        const base: NoteInput = {
          kind,
          col: notes.length % 3,
          // En el lienzo libre, lo nuevo aparece escalonado para que no se apile
          // todo en la esquina superior izquierda.
          x: 24 + (notes.length % 6) * PASO_CASCADA,
          y: 24 + (notes.length % 6) * PASO_CASCADA,
          ...extras,
        };
        const cifrado = await conCifrado(base, titulo, contenido, original);
        if (!cifrado) {
          setPidiendoClave(true);
          return false;
        }
        const cuerpo = conClientId(cifrado, crypto.randomUUID());
        if (offline || activo.id.startsWith(PREFIJO_DIA)) return await encolarla(cuerpo);
        const nueva = await api.createNote(activo.id, cuerpo).catch((err: unknown) => {
          if (esFalloDeRed(err)) return null;
          throw err;
        });
        if (!current()) return false;
        if (!nueva) return await encolarla(cuerpo);
        if (activeId.current !== activo.id) return nueva;
        setNotes((prev) => [...prev, nueva]);
        if (!sinIr) setSeleccionada(nueva.id);
        historial.current.registrar({
          etiqueta: t('history.create'),
          deshacer: async () => {
            await api.deleteNote(nueva.id);
            setNotes((prev) => prev.filter((n) => n.id !== nueva.id));
          },
          rehacer: async () => {
            await api.restoreNote(nueva.id);
            setNotes((prev) => [...prev, nueva]);
          },
        });
        tocarHistorial();
        if (activo.encrypted) {
          setClaro((prev) => ({
            ...prev,
            [nueva.id]: { ...original, title: titulo, content: contenido, data: base.data ?? {} },
          }));
        }
        return nueva;
      } catch {
        if (!current()) return false;
        toast.notify({ tone: 'danger', title: t('note.saveFailed') });
        return false;
      } finally {
        creandoNota.current = false;
      }
    },
    [
      activo,
      notes.length,
      conCifrado,
      toast,
      t,
      offline,
      almacen,
      refrescarCola,
      migrando,
      cryptoScope,
      clave,
    ],
  );

  const crearNota = useCallback(
    async (
      kind?: NoteKind,
      extras?: Partial<NoteInput>,
      titulo?: string,
      contenido?: string,
      original?: ClaroPorNota[string],
    ): Promise<boolean> => Boolean(await nuevaNota(kind, extras, titulo, contenido, original)),
    [nuevaNota],
  );

  // Lo que se suelta o se pega sobre el cuaderno. La posición solo llega desde
  // el lienzo libre; en un cuaderno cifrado `crearNota` ya pide la clave.
  const capturar = useCallback(
    (c: Captura, posicion?: { x: number; y: number }) =>
      c.kind === 'link'
        ? crearNota('link', { ...posicion, data: c.data }, c.title)
        : crearNota('text', { ...posicion }, '', c.content),
    [crearNota],
  );

  const edicionesRef = useRef(new Map<string, { notice?: string }>());
  // `avisarConDeshacer`, que se declara más abajo y aquí ya hace falta.
  const avisarRef = useRef<((titulo: string, paso: Accion) => void) | null>(null);

  // --- Conflictos: la misma nota guardada desde otro dispositivo (ConflictoNota) ---
  const versiones = useRef(new Versiones());
  const [conflicto, setConflicto] = useState<ConflictoAbierto | null>(null);
  const [resolviendo, setResolviendo] = useState(false);
  const [reinicios, setReinicios] = useState<Record<string, number>>({});
  // Las notas cuya tarjeta se está cerrando por «Ver la otra»: su editor guarda al
  // desmontarse lo que tenía escrito, y eso es justo lo que se acaba de descartar.
  const descartando = useRef(new Set<string>());
  useEffect(() => setConflicto(null), [activo?.id, cryptoScope]);

  /** La versión del servidor de la nota, y su texto en claro para enseñarla. */
  const leerOtra = useCallback(
    async (
      cuaderno: string,
      id: string,
    ): Promise<{ otra: Note; otraClaro: VersionDeNota } | null> => {
      const otra = (await api.listNotes(cuaderno)).find((n) => n.id === id);
      if (!otra) return null;
      let otraClaro: VersionDeNota = { title: otra.title ?? '', content: otra.content ?? '' };
      const k = claveRef.current;
      if (otra.content_cipher) {
        otraClaro = { title: '', content: '' };
        if (k) {
          try {
            const { claro: c } = await abrirContenidoNota(k, otra);
            otraClaro = { title: c.title, content: c.content };
          } catch {
            /* Si no se abre, se enseña vacía: decidir sigue siendo posible. */
          }
        }
      }
      return { otra, otraClaro };
    },
    [],
  );
  useLayoutEffect(
    () => () => {
      for (const edit of edicionesRef.current.values()) {
        if (edit.notice) toast.dismiss(edit.notice);
      }
      edicionesRef.current.clear();
    },
    [cryptoScope, clave, toast],
  );
  /** Si la nota está protegida; entonces lo dice, que es por lo que no pasa nada. */
  const frenaProtegida = useCallback(
    (id: string): boolean => {
      if (!estaProtegida(claro[id]?.data ?? notes.find((n) => n.id === id)?.data)) return false;
      toast.notify({ tone: 'warning', title: t('note.protectedHint') });
      return true;
    },
    [notes, claro, toast, t],
  );

  const editarNota = useCallback(
    async (id: string, patch: ParcheDeNota, opts: OpcionesDeAccion = {}) => {
      const note = notes.find((n) => n.id === id);
      if (!note || !activo || migrando || (activo.encrypted && !claro[id])) return;
      if (patch.content !== undefined && descartando.current.has(id)) return;
      // Protegida: su título, su texto y su tipo no cambian por ninguna vía —la tarjeta, el
      // árbol, deshacer— hasta quitarle la protección, que va en el propio `data`.
      if (
        (patch.title !== undefined || patch.content !== undefined || patch.kind !== undefined) &&
        (patch.data === undefined || estaProtegida(patch.data)) &&
        frenaProtegida(id)
      )
        return;
      const scope = cryptoScope;
      const previa = edicionesRef.current.get(id);
      if (previa?.notice) toast.dismiss(previa.notice);
      const intento: { notice?: string } = {};
      edicionesRef.current.set(id, intento);
      const current = () =>
        cryptoScopeRef.current === scope &&
        (!activo.encrypted || claveRef.current === clave) &&
        edicionesRef.current.get(id) === intento;
      const enClaro = claro[id];
      const titulo = patch.title ?? enClaro?.title ?? note.title ?? '';
      const contenido = patch.content ?? enClaro?.content ?? note.content ?? '';

      const checked = patch.cancelled ? false : (patch.checked ?? note.checked);
      const { cancelled, ...resto } = patch;
      let cuerpo: NoteInput | null;
      try {
        cuerpo = await conCifrado(
          {
            kind: patch.kind ?? note.kind,
            data: patch.data ?? enClaro?.data ?? note.data ?? {},
            checked,
            ...(cancelled === undefined ? {} : { cancelled }),
            pinned: patch.pinned ?? note.pinned,
            collapsed: patch.collapsed ?? note.collapsed,
            // Los enlaces a otras notas que hay en el texto se vuelven `links[]`:
            // es lo que alimenta «qué apunta aquí». En un cuaderno cifrado no: el
            // rótulo del enlace es texto en claro y saldría del cifrado.
            links: activo.encrypted
              ? (note.links ?? [])
              : sincronizarEnlaces(note, contenido, publicBase),
            ...(note.visibility ? { visibility: note.visibility } : {}),
          },
          titulo,
          contenido,
          enClaro,
        );
      } catch (err) {
        if (!current()) return;
        toast.notify({
          tone: 'danger',
          title: t(
            err instanceof NoteDataPrecisionError ? 'crypto.dataReviewRequired' : 'note.saveFailed',
          ),
        });
        return;
      }
      if (!current()) return;
      if (!cuerpo) {
        setPidiendoClave(true);
        return;
      }
      const input = cuerpo;

      // Optimista: se pinta ya y se revierte si el servicio dice que no. En un
      // cuaderno cifrado el texto va a `claro` y NO al estado de la nota: ahí solo
      // viven los campos que el servidor sí conoce.
      // Cancelar quita la marca de hecha (el servicio rechaza las dos a la vez).
      const enEstado = activo.encrypted
        ? {
            kind: patch.kind,
            pinned: patch.pinned,
            collapsed: patch.collapsed,
            content_cipher: input.content_cipher,
            data: input.data,
          }
        : resto;
      setNotes((prev) =>
        prev.map((n) => {
          if (n.id !== id) return n;
          const nueva = { ...n, ...limpiar(enEstado), checked } as Note;
          if (cancelled === true) nueva.cancelled_at = new Date().toISOString();
          if (cancelled === false || patch.checked) delete nueva.cancelled_at;
          return nueva;
        }),
      );
      if (activo.encrypted) {
        setClaro((prev) => ({
          ...prev,
          [id]: {
            ...enClaro,
            title: titulo,
            content: contenido,
            data: patch.data ?? enClaro?.data ?? {},
          },
        }));
      }

      let pendiente = false;
      const guardar = () =>
        versiones.current.enCola(id, async () => {
          if (!current() || pendiente) return;
          pendiente = true;
          try {
            // Se manda la versión sobre la que se editó: si otro dispositivo ha guardado
            // entretanto, el servicio no la pisa y responde 409.
            const base = versiones.current.base(note);
            let actualizada: Note;
            try {
              actualizada = await api.updateNote(id, activo.id, conVersion(input, base));
            } catch (error) {
              if (!esConflicto(error)) throw error;
              const leida = await leerOtra(activo.id, id);
              if (!leida) throw error;
              if (!mismoContenido(base, leida.otra)) {
                // Un conflicto de verdad: se pregunta. Lo escrito sigue en pantalla.
                if (!current()) return;
                if (intento.notice) toast.dismiss(intento.notice);
                edicionesRef.current.delete(id);
                setConflicto({
                  id,
                  notebookId: activo.id,
                  kind: (patch.kind ?? note.kind) === 'todo' ? 'todo' : 'text',
                  vista: note,
                  input,
                  mia: {
                    title: titulo,
                    content: contenido,
                    data: patch.data ?? enClaro?.data ?? note.data ?? {},
                  },
                  ...leida,
                });
                return;
              }
              // Lo otro no tocó nada de lo que se guarda aquí (se movió la nota, por
              // ejemplo): no hay nada que preguntar, se guarda sobre la versión nueva.
              actualizada = await api.updateNote(id, activo.id, conVersion(input, leida.otra));
            }
            versiones.current.guardada(note, actualizada);
            if (!current()) return;
            setNotes((prev) => prev.map((n) => (n.id === id ? actualizada : n)));
            // Una tarea que repite, recién hecha (o deshecha): el servicio ha creado (o
            // retirado) la siguiente y le ha mudado los recordatorios, sean de quien sean.
            // Se traen las dos cosas.
            if (actualizada.repeated_into) {
              const lista = await api.listNotes(activo.id);
              if (!current()) return;
              setNotes(lista);
              cargarRecordatorios();
            }
            if (opts.historial !== false) {
              // Lo que había ANTES, para volver: título y contenido en claro (que en
              // un cuaderno cifrado viven en `claro`) y las tres marcas.
              const previo: ParcheDeNota = {
                ...(patch.kind === undefined ? {} : { kind: note.kind as 'text' | 'todo' }),
                title: enClaro?.title ?? note.title ?? '',
                content: enClaro?.content ?? note.content ?? '',
                checked: note.checked,
                ...(cancelled === undefined ? {} : { cancelled: Boolean(note.cancelled_at) }),
                pinned: note.pinned,
                collapsed: note.collapsed,
                data: enClaro?.data ?? note.data ?? {},
              };
              const paso = historial.current.registrar(
                {
                  etiqueta: t('history.edit'),
                  deshacer:
                    opts.aviso?.deshacer ??
                    (() => ultimas.current?.editar(id, previo, { historial: false })),
                  rehacer: () => ultimas.current?.editar(id, patch, { historial: false }),
                },
                opts.fusion,
              );
              tocarHistorial();
              if (opts.aviso) avisarRef.current?.(opts.aviso.titulo, paso);
            }
            if (intento.notice) toast.dismiss(intento.notice);
            edicionesRef.current.delete(id);
          } catch (error) {
            if (!current()) return;
            // Una conversión que no llega se deshace entera: su título y su texto salen del
            // tipo nuevo, y en el de antes no se leerían como lo que eran.
            if (patch.kind !== undefined) {
              setNotes((prev) => prev.map((n) => (n.id === id ? note : n)));
              if (activo.encrypted && enClaro) setClaro((prev) => ({ ...prev, [id]: enClaro }));
            } else {
              // Keep the unsaved text and attachments in memory; only saved metadata rolls back.
              setNotes((prev) =>
                prev.map((n) => {
                  if (n.id !== id) return n;
                  const draft = activo.encrypted
                    ? {
                        ...note,
                        ...limpiar({ content_cipher: input.content_cipher, data: input.data }),
                      }
                    : {
                        ...note,
                        title: titulo,
                        content: contenido,
                        ...limpiar({ data: patch.data ?? note.data }),
                      };
                  if (activo.encrypted || patch.data !== undefined) delete draft.data_json;
                  return draft;
                }),
              );
            }
            if (intento.notice) toast.dismiss(intento.notice);
            intento.notice = toast.notify({
              tone: 'danger',
              title: t('note.saveFailed'),
              // Only a missing route is known not to have accepted this write.
              ...(error instanceof api.NotesApiError && error.status === 404
                ? { action: { label: t('common.retry'), onClick: () => void guardar() } }
                : {}),
            });
          } finally {
            pendiente = false;
          }
        });
      await guardar();
    },
    [
      notes,
      activo,
      claro,
      conCifrado,
      toast,
      t,
      publicBase,
      cargarRecordatorios,
      migrando,
      cryptoScope,
      clave,
      leerOtra,
      frenaProtegida,
    ],
  );

  /** «Quedarme con la mía»: lo de aquí, sobre la versión del otro. */
  const quedarmeConLaMia = useCallback(async () => {
    const c = conflicto;
    if (!c || resolviendo) return;
    setResolviendo(true);
    try {
      const hecha = await versiones.current.enCola(c.id, () =>
        api.updateNote(c.id, c.notebookId, conVersion(c.input, c.otra)),
      );
      versiones.current.guardada(c.vista, hecha);
      // Un guardado de esta nota que esperase en la cola ya no es el vigente: no sale.
      edicionesRef.current.delete(c.id);
      if (activeId.current === c.notebookId)
        setNotes((prev) => prev.map((n) => (n.id === c.id ? hecha : n)));
      setConflicto(null);
    } catch (err) {
      // Un tercero ha vuelto a guardar mientras se decidía: se enseña la de ahora.
      const leida = esConflicto(err) ? await leerOtra(c.notebookId, c.id).catch(() => null) : null;
      if (leida) setConflicto((x) => (x && x.id === c.id ? { ...x, ...leida } : x));
      else toast.notify({ tone: 'danger', title: t('note.saveFailed') });
    } finally {
      setResolviendo(false);
    }
  }, [conflicto, resolviendo, leerOtra, toast, t]);

  /** «Ver la otra»: la del otro pasa a ser la nota; lo de aquí se descarta. */
  const adoptarLaOtra = useCallback((c: ConflictoAbierto) => {
    descartando.current.add(c.id);
    // Preact pinta en una microtarea: el desmontaje del editor ya ha pasado.
    setTimeout(() => descartando.current.delete(c.id), 0);
    versiones.current.olvidar(c.id);
    edicionesRef.current.delete(c.id);
    if (activeId.current === c.notebookId)
      setNotes((prev) => prev.map((n) => (n.id === c.id ? c.otra : n)));
    setReinicios((r) => ({ ...r, [c.id]: (r[c.id] ?? 0) + 1 }));
    setConflicto(null);
  }, []);

  /** «Guardar las dos»: la del otro se queda en la nota y la de aquí, en una nueva. */
  const guardarLasDos = useCallback(async () => {
    const c = conflicto;
    if (!c || resolviendo) return;
    setResolviendo(true);
    adoptarLaOtra(c);
    try {
      const hecha = await crearNota(
        c.kind,
        { data: datosDeCopia(c.mia.data) },
        t('conflict.copyTitle', { title: c.mia.title.trim() || t('note.untitled') }),
        c.mia.content,
      );
      if (hecha) toast.notify({ tone: 'success', title: t('conflict.keptBoth') });
    } finally {
      setResolviendo(false);
    }
  }, [conflicto, resolviendo, adoptarLaOtra, crearNota, toast, t]);

  /**
   * Volver a una versión del historial: un guardado normal con su texto y sus datos, que
   * cifra si toca, avisa si otro dispositivo guardó entretanto y queda en el «Deshacer».
   * El editor se vuelve a montar para enseñarla (como al adoptar la otra en un conflicto).
   */
  const restaurarVersion = useCallback(
    async (nota: Note, v: ClaroDeVersion) => {
      if (frenaProtegida(nota.id)) return;
      await editarNota(nota.id, { title: v.title, content: v.content, data: v.data });
      setReinicios((r) => ({ ...r, [nota.id]: (r[nota.id] ?? 0) + 1 }));
      toast.notify({ tone: 'success', title: t('versions.restored') });
    },
    [editarNota, frenaProtegida, toast, t],
  );

  // El «Deshacer» del aviso de eliminar o mover: deshace ESE paso, no el último,
  // porque entre el aviso y la pulsación puede haber pasado otra cosa. Y en ESE
  // historial: al cambiar de cuaderno se estrena otro, y el aviso, que sigue a la
  // vista, tiene que seguir deshaciendo lo que anuncia (Fyne hace lo mismo).
  // Quien registra el paso antes de que conteste el servidor pasa el historial
  // en el que lo registró: al volver la respuesta puede que ya sea otro.
  const avisarConDeshacer = useCallback(
    (titulo: string, paso: Accion, h: Historial = historial.current) => {
      toast.notify({
        tone: 'success',
        title: titulo,
        action: {
          label: t('history.undo'),
          onClick: () => {
            void h
              .deshacerEsta(paso)
              .then((hecho) => {
                if (hecho)
                  toast.notify({
                    tone: 'success',
                    title: t('history.undone', { action: paso.etiqueta }),
                  });
              })
              .catch(() => toast.notify({ tone: 'danger', title: t('note.saveFailed') }))
              .finally(tocarHistorial);
          },
        },
      });
    },
    [toast, t],
  );

  avisarRef.current = avisarConDeshacer;

  /**
   * Lo mismo para lo que se hace fuera del cuaderno abierto —Tareas, Archivo, un
   * recordatorio—: se deshace desde su aviso y no entra en el historial de ESTE cuaderno.
   */
  const avisarConVuelta = useCallback(
    (titulo: string, vuelta: () => Promise<void>) => {
      const suelto = new Historial();
      const paso = suelto.registrar({
        etiqueta: titulo,
        deshacer: vuelta,
        rehacer: () => undefined,
      });
      avisarConDeshacer(titulo, paso, suelto);
    },
    [avisarConDeshacer],
  );

  /**
   * Hace algo con el cuaderno `id`. Si no está en la lista se vuelve a pedir una vez, que
   * puede ser nuevo; y si sigue sin estar se dice: pulsar y que no pase nada no es respuesta.
   */
  const conCuaderno = useCallback(
    (id: string, hacer: (nb: Notebook) => void) => {
      const sabido = notebooks.find((n) => n.id === id);
      if (sabido) {
        hacer(sabido);
        return;
      }
      void (async () => {
        const lista = offline ? null : await cargarArbol();
        const nb = lista?.find((n) => n.id === id);
        if (nb) hacer(nb);
        else
          toast.notify({
            tone: 'danger',
            title: t(offline ? 'common.offline' : lista ? 'note.notebookGone' : 'error.loadFailed'),
          });
      })();
    },
    [notebooks, offline, cargarArbol, toast, t],
  );

  // Seguir un enlace a otra nota sin recargar: mismo cuaderno o cambio de
  // cuaderno, y luego el título si venía uno.
  const navegarA = useCallback(
    (d: DestinoInterno) =>
      conCuaderno(d.notebook, (nb) => {
        if (nb.id !== activeId.current) setActivo(nb);
        setVista('notebook');
        // En la semana o el mes la nota es una línea: para llegar a ella hay que abrir el día.
        setVistaDiario('day');
        llegada.current = d.note;
        setSeleccionada(d.note);
        setAncla(d.h ?? null);
      }),
    [conCuaderno],
  );
  // La de ahora: el «Abrir» de un aviso se pulsa cuando la lista de cuadernos ya es otra.
  const navegarRef = useUltimo(navegarA);
  const abrirDesdeAviso = useCallback(
    (cuaderno: string, nota: string) => ({
      label: t('common.open'),
      onClick: () => navegarRef.current({ notebook: cuaderno, note: nota }),
    }),
    [navegarRef, t],
  );

  const guardarRecordatorio = useCallback(
    async (nota: Note, input: api.ReminderInput | null) => {
      try {
        const poner = async (r: api.ReminderInput) => {
          const puesto = await api.setReminder(nota.id, r);
          setRecordatorios((prev) => ({ ...prev, [nota.id]: puesto }));
          return puesto;
        };
        if (input) {
          const r = await poner(input);
          toast.notify({
            tone: 'success',
            title: t('reminder.saved', { when: rotuloRecordatorio(r, intlTag(locale)) }),
          });
        } else {
          const antes = recordatorios[nota.id];
          await api.deleteReminder(nota.id);
          setRecordatorios((prev) =>
            Object.fromEntries(Object.entries(prev).filter(([id]) => id !== nota.id)),
          );
          const quitado = t('reminder.removed');
          if (antes)
            avisarConVuelta(quitado, async () => {
              const { due_at, all_day, rrule = '', after_days = 0, tzid } = antes;
              await poner({ due_at, all_day, rrule, after_days, tzid });
            });
          else toast.notify({ tone: 'success', title: quitado });
        }
        setNotaARecordar(null);
      } catch {
        toast.notify({ tone: 'danger', title: t('reminder.failed') });
      }
    },
    [toast, t, locale, recordatorios, avisarConVuelta],
  );

  const moverNota = useCallback(
    (id: string, pos: PosicionDeNota, opts: OpcionesDeAccion = {}) => {
      const antes = notes;
      const previa = notes.find((n) => n.id === id);
      setNotes((prev) => prev.map((n) => (n.id === id ? { ...n, ...pos } : n)));
      void api.moveNote(id, pos).catch(() => {
        setNotes(antes);
        toast.notify({ tone: 'danger', title: t('note.saveFailed') });
      });
      if (opts.historial !== false && previa) {
        const sitio: PosicionDeNota = {
          x: previa.x,
          y: previa.y,
          col: previa.col,
          position: previa.position,
          group_id: previa.group_id ?? null,
        };
        historial.current.registrar({
          etiqueta: t('history.move'),
          deshacer: () => ultimas.current?.mover(id, sitio, { historial: false }),
          rehacer: () => ultimas.current?.mover(id, pos, { historial: false }),
        });
        tocarHistorial();
      }
    },
    [notes, toast, t],
  );

  const reordenarNotas = useCallback(
    (destinos: Note[]) => {
      if (
        !destinos.length ||
        reordenandoNotas ||
        offline ||
        bloqueado ||
        activo?.read_only ||
        migrando
      )
        return;
      const antes = notes.filter((n) => destinos.some((d) => d.id === n.id));
      const posicion = (n: Note): PosicionDeNota => ({
        x: n.x,
        y: n.y,
        col: n.col,
        position: n.position,
        group_id: n.group_id ?? null,
      });
      const pintar = (lista: Note[]) =>
        setNotes((prev) =>
          prev.map((n) => {
            const destino = lista.find((d) => d.id === n.id);
            return destino ? { ...n, ...posicion(destino) } : n;
          }),
        );
      const aplicar = async (nuevas: Note[], anteriores: Note[]): Promise<void> => {
        pintar(nuevas);
        const intentadas = new Set<string>();
        try {
          for (const n of nuevas) {
            // La respuesta puede perderse después de aplicar el cambio en el servidor.
            intentadas.add(n.id);
            await api.moveNote(n.id, posicion(n));
          }
        } catch (err) {
          let falloAlRevertir = false;
          for (const n of anteriores.filter((a) => intentadas.has(a.id)).reverse()) {
            await api.moveNote(n.id, posicion(n)).catch(() => {
              falloAlRevertir = true;
            });
          }
          if (falloAlRevertir && activo) {
            const reales = await api.listNotes(activo.id).catch(() => null);
            pintar(reales ?? anteriores);
          } else pintar(anteriores);
          throw err;
        }
      };
      const repetir = async (nuevas: Note[], anteriores: Note[]): Promise<void> => {
        setReordenandoNotas(true);
        try {
          await aplicar(nuevas, anteriores);
        } finally {
          setReordenandoNotas(false);
        }
      };
      void repetir(destinos, antes)
        .then(() => {
          if (activeId.current !== activo?.id) return;
          historial.current.registrar({
            etiqueta: t('history.move'),
            deshacer: () => repetir(antes, destinos),
            rehacer: () => repetir(destinos, antes),
          });
          tocarHistorial();
        })
        .catch(() => toast.notify({ tone: 'danger', title: t('note.saveFailed') }));
    },
    [notes, activo, reordenandoNotas, offline, bloqueado, migrando, toast, t],
  );

  const borrarNota = useCallback(
    (id: string, opts: OpcionesDeAccion = {}) => {
      const antes = notes;
      const borrada = notes.find((n) => n.id === id);
      if (frenaProtegida(id)) return;
      setNotes((prev) => prev.filter((n) => n.id !== id));
      const origen = activeId.current;
      let paso: Accion | null = null;
      const hist = historial.current;
      if (opts.historial !== false && borrada) {
        // Deshacer un borrado es sacar la nota de la papelera: vuelve con el
        // mismo id y en el mismo sitio, sin pasar por la pantalla de papelera.
        paso = hist.registrar({
          etiqueta: t('history.delete'),
          deshacer: async () => {
            await api.restoreNote(id);
            // Si ya se mira otro cuaderno, la nota vuelve al suyo, no a este.
            if (activeId.current !== origen) return;
            setNotes((prev) => (prev.some((n) => n.id === id) ? prev : [...prev, borrada]));
          },
          rehacer: () => ultimas.current?.borrar(id, { historial: false }),
        });
        tocarHistorial();
      }
      void api
        .deleteNote(id)
        .then(() => {
          // Que se vea adónde ha ido y que tiene vuelta, sin ir a buscar el botón.
          if (paso) avisarConDeshacer(t('note.trashed'), paso, hist);
        })
        .catch(() => {
          setNotes(antes);
          toast.notify({ tone: 'danger', title: t('note.saveFailed') });
        });
    },
    [notes, frenaProtegida, toast, t, avisarConDeshacer],
  );

  // Mover a otro cuaderno: la nota (y sus agrupadas) desaparece de aquí en el
  // acto y el servidor la coloca al final del destino. Deshacer la trae de vuelta.
  const [notaAMover, setNotaAMover] = useState<Note | null>(null);
  const [cuadernoAMover, setCuadernoAMover] = useState<Notebook | null>(null);
  // «Exportar…» de una nota: el mismo endpoint del cuaderno con `?note=`, así
  // que hereda formatos, saneado y nombre de fichero sin código nuevo.
  const [notaAExportar, setNotaAExportar] = useState<Note | null>(null);
  const moverACuaderno = useCallback(
    (note: Note, destino: Notebook, opts: OpcionesDeAccion = {}) => {
      const origen = activo;
      if (!origen) return;
      const antes = notes;
      // La familia: la nota y todo lo agrupado bajo ella, a cualquier nivel.
      const familia = new Set<string>([note.id]);
      for (let cambio = true; cambio;) {
        cambio = false;
        for (const n of notes) {
          if (n.group_id && familia.has(n.group_id) && !familia.has(n.id)) {
            familia.add(n.id);
            cambio = true;
          }
        }
      }
      const reponer = () => {
        if (activeId.current === origen.id)
          setNotes((prev) => reponerFamilia(prev, antes, familia));
      };
      const contar = (delta: number) =>
        setNotebooks((prev) =>
          prev.map((nb) =>
            nb.id === origen.id
              ? { ...nb, note_count: Math.max(0, nb.note_count - delta * familia.size) }
              : nb.id === destino.id
                ? { ...nb, note_count: Math.max(0, nb.note_count + delta * familia.size) }
                : nb,
          ),
        );
      setNotes((prev) => prev.filter((n) => !familia.has(n.id)));
      contar(1);
      void api
        .moveNoteToNotebook(note.id, destino.id)
        .then(() => {
          const hecho = t('move.done', { name: destino.title });
          if (opts.historial === false || activeId.current !== origen.id) {
            toast.notify({ tone: 'success', title: hecho });
          } else {
            const paso = historial.current.registrar({
              etiqueta: t('history.move'),
              deshacer: async () => {
                await api.moveNoteToNotebook(note.id, origen.id);
                reponer();
                contar(-1);
              },
              rehacer: () => ultimas.current?.moverACuaderno(note, destino, { historial: false }),
            });
            tocarHistorial();
            avisarConDeshacer(hecho, paso);
          }
        })
        .catch(() => {
          reponer();
          contar(-1);
          toast.notify({ tone: 'danger', title: t('move.failed') });
        });
    },
    [activo, notes, toast, t, avisarConDeshacer],
  );

  const duplicarNota = useCallback(
    (note: Note) => {
      const enClaro = claro[note.id];
      // La copia se hace para cambiarla: no nace protegida, ni es otra plantilla.
      const datos = conMarca(
        conMarca(enClaro?.data ?? note.data, CLAVE_PROTEGIDA, false),
        CLAVE_PLANTILLA,
        false,
      );
      void crearNota(
        note.kind,
        {
          data: datos,
          links: note.links ?? [],
          col: note.col,
          x: note.x + 20,
          y: note.y + 20,
        },
        enClaro?.title ?? note.title ?? '',
        enClaro?.content ?? note.content ?? '',
        enClaro,
      );
    },
    [claro, crearNota],
  );

  /**
   * «Llevar a una nota nueva»: lo seleccionado, con sus imágenes, a una nota al lado de la
   * suya; el editor deja en el sitio el enlace que se le devuelve.
   */
  const llevarANotaNueva =
    (note: Note): NonNullable<RichTextProps['onNotaNueva']> =>
    async ({ html }) => {
      if (!activo) return null;
      const { titulo, contenido } = repartirEnNota(html);
      const suyos = adjuntosDe({ data: claro[note.id]?.data ?? note.data ?? null }).filter((a) =>
        contenido.includes(`adjunto:${a.id}`),
      );
      const nueva = await nuevaNota(
        'text',
        {
          ...(note.group_id ? { group_id: note.group_id } : {}),
          ...(suyos.length > 0 ? { data: { attachments: suyos } } : {}),
        },
        titulo,
        contenido,
        undefined,
        true,
      );
      if (typeof nueva === 'boolean') return null;
      return {
        url: urlDeNota(publicBase, activo.id, nueva.id),
        label: titulo || t('note.untitled'),
      };
    };

  /** «Duplicar cuaderno», con sus notas y al lado del original (client/duplicar.ts). */
  const [duplicando, setDuplicando] = useState(false);
  const duplicarElCuaderno = async (nb: Notebook) => {
    if (duplicando) return;
    setDuplicando(true);
    toast.notify({ tone: 'info', title: t('notebook.duplicating', { name: nb.title }) });
    try {
      const mio = notebooks.some((x) => x.id === nb.parent_id && x.owner_sub === user.id);
      const r = await duplicarCuaderno(
        nb,
        t('notebook.copyOf', { name: nb.title || t('notebook.untitled') }),
        mio ? (nb.parent_id ?? null) : null,
        api,
      );
      if (nb.crypto && r.cuaderno.crypto) {
        // La copia lleva la misma contraseña: se abre con lo que ya se sabe.
        if (claveRef.current && cifradoActivo?.id === nb.id)
          recien.current = { salt: r.cuaderno.crypto.salt, key: claveRef.current };
        void llaves.copiar(
          { id: nb.id, crypto: nb.crypto },
          { id: r.cuaderno.id, crypto: r.cuaderno.crypto },
        );
      }
      await cargarArbol();
      setActivo(r.cuaderno);
      setVista('notebook');
      toast.notify(
        r.fallidas > 0
          ? { tone: 'warning', title: t('notebook.duplicatedPartly', { count: r.fallidas }) }
          : { tone: 'success', title: t('notebook.duplicated') },
      );
    } catch (err) {
      toast.notify({
        tone: 'danger',
        title: t(
          err instanceof SinCifrar ? 'notebook.duplicateLocked' : 'notebook.duplicateFailed',
        ),
      });
    } finally {
      setDuplicando(false);
    }
  };

  // La descarga NO pasa por fetch: se navega a la URL del BFF, que responde con
  // `Content-Disposition` y la cookie de sesión viaja sola por ser mismo origen.
  // Traerlo por fetch obligaría a tener el PDF entero en memoria, fabricar un
  // blob y un enlace temporal, y luego revocarlo — tres pasos para hacer lo que
  // el navegador ya hace.
  const exportar = useCallback(
    (notebookId: string, formato: FormatoExport, ver: boolean, noteId?: string) => {
      const url = api.urlExport(notebookId, formato, ver, noteId);
      if (ver) {
        // `noopener` aunque sea nuestro propio origen: la pestaña abre un PDF, y
        // dejarle `window.opener` es dar una referencia que no necesita.
        window.open(url, '_blank', 'noopener');
        return;
      }
      window.location.href = url;
    },
    [],
  );

  // Importar SIEMPRE enseña antes lo que trae. Un volcado llega por correo o de
  // una copia de hace meses y quien lo abre no sabe de qué cuaderno es: crear uno
  // para averiguarlo deja basura en la cuenta, y borrarla después no es simétrico
  // —se va a la papelera y cuenta para la retención—.
  // Importar SIEMPRE enseña antes lo que trae, y lo enseña ENTERO: un volcado
  // llega por correo o de una copia de hace meses, y «Mudanza, 40 notas» no dice
  // si es la copia buena. Se pinta el cuaderno tal como quedaría —el servicio
  // devuelve el ensayo saneado, no el fichero— y se decide viéndolo.
  const importar = useCallback(
    async (fichero: File) => {
      if (importacionEnCurso.current || importacionInciertaRef.current) return;
      const generacion = ++generacionVistaPrevia.current;
      try {
        if (fichero.size > 32 * 1024 * 1024) throw new Error('backup too large');
        // El fichero viaja en bytes, sin pasarlo a texto: un ZIP es binario. Se lee
        // una vez y se guarda tal cual: lo que se previsualiza es lo que se importa.
        const volcado = new Uint8Array(await fichero.arrayBuffer());
        const nombre = fichero.name;
        if (
          !importacionVigente.current ||
          importacionEnCurso.current ||
          importacionInciertaRef.current ||
          generacionVistaPrevia.current !== generacion
        )
          return;
        const archivoCifrado = leerVolcadoCifrado(volcado, nombre);
        if (archivoCifrado) {
          setVolcadoCifradoPendiente({ volcado, nombre, archivo: archivoCifrado, generacion });
          return;
        }
        const vista = await api.previsualizarVolcado(volcado, nombre);
        if (
          importacionVigente.current &&
          !importacionEnCurso.current &&
          !importacionInciertaRef.current &&
          generacionVistaPrevia.current === generacion
        )
          setVistaPrevia({ volcado, nombre, ...vista });
      } catch (err) {
        if (importacionVigente.current && generacionVistaPrevia.current === generacion)
          toast.notify({
            tone: 'danger',
            title: t(
              err instanceof EncryptedBackupUnavailable
                ? 'crypto.migrationFailed'
                : 'import.failed',
            ),
          });
      }
    },
    [toast, t],
  );

  const confirmarImportacion = useCallback(async () => {
    const vp = vistaPrevia;
    if (
      !vp ||
      importacionEnCurso.current ||
      (importacionInciertaRef.current &&
        (!importacionInciertaRef.current.revisada ||
          importacionInciertaRef.current.vista.volcado !== vp.volcado))
    )
      return;
    importacionEnCurso.current = true;
    generacionVistaPrevia.current++;
    setImportando(true);
    setVistaPrevia(null);
    try {
      const r = vp.cifrado
        ? await importarVolcadoCifrado(vp.cifrado, api)
        : await api.importarVolcado(vp.volcado, vp.nombre);
      if (!importacionVigente.current) return;
      importacionInciertaRef.current = null;
      setImportacionIncierta(null);
      await cargarArbol();
      if (!importacionVigente.current) return;
      if (vp.cifrado && r.notebook.crypto) {
        // Su contraseña se acaba de escribir para importarlo.
        const { claveDestino, bytesDestino } = vp.cifrado;
        recien.current = { salt: r.notebook.crypto.salt, key: claveDestino };
        if (bytesDestino)
          void llaves.recordar({ id: r.notebook.id, crypto: r.notebook.crypto }, bytesDestino);
      }
      setActivo(r.notebook);
      setVista('notebook');
      // Lo descartado se dice SIEMPRE que lo haya: una importación que se come
      // notas en silencio deja un hueco que se descubre semanas después, cuando
      // ya no hay fichero al que volver.
      toast.notify({
        tone: r.descartadas > 0 ? 'warning' : 'success',
        title:
          r.descartadas > 0
            ? // `count` y no `ok`: la forma plural la elige `selectPlural` mirando
              // SIEMPRE `vars.count` (packages/i18n/translate.ts). Con otro nombre
              // la cantidad se interpolaba pero el plural caía en `other`, así que
              // «1 nota importada» salía como «1 notas importadas».
              t('import.someSkipped', { count: r.importadas, skipped: r.descartadas })
            : t('import.done', { count: r.importadas }),
      });
    } catch {
      if (!importacionVigente.current) return;
      // A failed response can follow a partial or complete remote import. Keep
      // the exact source and require a deliberate review before another attempt.
      const incierta = { vista: vp, revisada: false };
      importacionInciertaRef.current = incierta;
      setImportacionIncierta(incierta);
      void cargarArbol();
      toast.notify({ tone: 'warning', title: t('import.resultUnknown') });
    } finally {
      importacionEnCurso.current = false;
      if (importacionVigente.current) setImportando(false);
    }
  }, [vistaPrevia, cargarArbol, llaves, toast, t]);

  const guardarCuaderno = useCallback(
    async (input: NotebookInput, claveNueva?: ClaveConBytes) => {
      try {
        const previo = ajustes?.nb ?? null;
        const nb = previo
          ? await api.updateNotebook(previo.id, input)
          : await api.createNotebook(input);
        if (claveNueva && nb.crypto) {
          recien.current = { salt: nb.crypto.salt, key: claveNueva.key };
          void llaves.recordar({ id: nb.id, crypto: nb.crypto }, claveNueva.bytes);
        }
        // Al publicar un cuaderno (o crear uno ya público), el diálogo sigue
        // abierto con el token recién acuñado para copiar el enlace sin reabrirlo.
        const recienPublicado =
          nb.visibility === 'public' &&
          Boolean(nb.public_token) &&
          (!previo || previo.visibility !== 'public' || !previo.public_token);
        setAjustes(recienPublicado ? { nb } : null);
        await cargarArbol();
        setActivo(nb);
      } catch (err) {
        toast.notify({
          tone: 'danger',
          title:
            err instanceof api.NotesApiError && err.code === 'notebook_owner_only'
              ? t('notebook.ownerOnly')
              : t('note.saveFailed'),
        });
      }
    },
    [ajustes, cargarArbol, llaves, toast, t],
  );

  // --- La barra de direcciones converge a la canónica (ADR 0056) -----------
  // La vuelta del login aterriza en la forma que el middleware sirve POR DENTRO
  // (`/notes?__org=acme&link=…`): sirve, pero la marca `__org` es plomería del
  // middleware y no debe quedarse en la barra —ni perderse cuando más abajo se
  // limpia la query—. Aquí se reescribe UNA vez a la forma con org
  // (`/notes/acme/?link=…`), conservando query y hash.
  useEffect(() => {
    const marca = new URLSearchParams(window.location.search).get(MARCA_ORG);
    if (!marca || !RE_SLUG_ORG.test(marca)) return;
    const base = import.meta.env.BASE_URL.replace(/\/+$/, '');
    if (!window.location.pathname.startsWith(`${base}/`)) return;
    const query = new URLSearchParams(window.location.search);
    query.delete(MARCA_ORG);
    const qs = query.toString();
    window.history.replaceState(
      null,
      '',
      rutaConOrg(base, marca, window.location.pathname.slice(base.length) || '/') +
        (qs ? `?${qs}` : '') +
        window.location.hash,
    );
  }, []);

  // Llegada desde otra app con «crea una nota para esto». Se hace UNA vez y en
  // cuanto hay cuaderno donde ponerla; `creadoDesdeVinculo` evita que un segundo
  // render —o volver atrás en el historial— duplique la nota.
  const [vinculoConsumido, setVinculoConsumido] = useState(false);
  useEffect(() => {
    if (!vinculoInicial || vinculoConsumido || !activo || bloqueado) return;
    const sep = vinculoInicial.indexOf(':');
    if (sep <= 0) return;
    const targetKind = vinculoInicial.slice(0, sep);
    const targetId = vinculoInicial.slice(sep + 1);
    if (!targetKind || !targetId) return;
    setVinculoConsumido(true);
    void crearNota(
      TIPO_POR_DESTINO[targetKind] ?? 'crossref',
      {
        links: [
          {
            target_kind: targetKind as api.NoteLinkTarget,
            target_id: targetId,
            label: rotuloInicial ?? '',
          },
        ],
      },
      rotuloInicial ?? '',
    );
    // La URL se limpia para que recargar no vuelva a crear la nota.
    window.history.replaceState(null, '', window.location.pathname);
  }, [vinculoInicial, vinculoConsumido, activo, bloqueado, rotuloInicial, crearNota]);

  // «Nueva nota» desde el lanzador o la paleta de Sytue One. Aquí una nota nace escrita, sin
  // formulario, así que se pregunta antes: el enlace lo puede haber escrito cualquiera, y
  // crearla sin más dejaría una nota en un cuaderno que quizá ven otros. En nativo,
  // `preguntarNueva` (apps/fyne/apps/notes/entrante.go).
  useEffect(() => {
    if (!activo || activo.read_only || !pideCrear()) return;
    void confirmar({
      titulo: t('note.new'),
      mensaje: activo.title,
      confirmLabel: t('capture.add'),
    }).then((si) => {
      if (si) void crearNota('text');
    });
  }, [activo, confirmar, crearNota, t]);

  // --- Etiquetas y sus atajos ---------------------------------------------

  /** Pone el estado de una etiqueta en una nota; si no se puede, lo deja como estaba y lanza. */
  const ponerEstado = useCallback(
    async (noteId: string, tagId: string, stateId: string | null) => {
      const tag = tags.find((x) => x.id === tagId);
      const antes = notes.find((n) => n.id === noteId)?.states;
      const pintar = (states: Note['states']) =>
        setNotes((prev) => prev.map((n) => (n.id === noteId ? { ...n, states: states ?? [] } : n)));
      // Se pinta ya, como el resto de cambios: soltar una tarjeta en otra columna del
      // tablero y verla volver medio segundo parecería que no ha valido.
      if (tag) pintar(conEstado(antes, tag, stateId));
      try {
        await api.setNoteState(noteId, tagId, stateId);
        if (activo) {
          const lista = await api.listNotes(activo.id);
          if (activeId.current === activo.id) setNotes(lista);
        }
      } catch (err) {
        if (tag) pintar(antes);
        throw err;
      }
    },
    [activo, notes, tags],
  );

  const marcarEstado = useCallback(
    async (noteId: string, tagId: string, stateId: string | null) => {
      const nota = notes.find((n) => n.id === noteId);
      const previo = nota ? estadoDe(nota, tagId) : null;
      const hist = historial.current;
      try {
        await ponerEstado(noteId, tagId, stateId);
        if (!nota || previo === stateId) return;
        hist.registrar({
          etiqueta: t('history.tag'),
          deshacer: () => ultimas.current?.ponerEstado(noteId, tagId, previo),
          rehacer: () => ultimas.current?.ponerEstado(noteId, tagId, stateId),
        });
        tocarHistorial();
      } catch (err) {
        toast.notify({
          tone: 'danger',
          title:
            err instanceof api.NotesApiError && err.code === 'notebook_owner_only'
              ? t('notebook.ownerOnly')
              : t('note.saveFailed'),
        });
      }
    },
    [notes, ponerEstado, toast, t],
  );

  // Un carácter con una nota seleccionada aplica el estado de ese atajo. Se
  // ignora mientras se escribe: `esAtajoDeApp` de @sytue/ui ya distingue «la app
  // interpreta esta tecla» de «alguien está escribiendo».
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (!seleccionada || e.metaKey || e.ctrlKey || e.altKey) return;
      const activoEl = document.activeElement;
      if (
        activoEl instanceof HTMLElement &&
        (activoEl.isContentEditable ||
          activoEl.tagName === 'INPUT' ||
          activoEl.tagName === 'TEXTAREA')
      ) {
        return;
      }
      for (const tag of tags) {
        const estado = tag.states.find((s) => s.shortcut && s.shortcut === e.key);
        if (estado?.id) {
          e.preventDefault();
          void marcarEstado(seleccionada, tag.id, estado.id);
          return;
        }
      }
    };
    document.addEventListener('keydown', onKey);
    return () => document.removeEventListener('keydown', onKey);
  }, [seleccionada, tags, marcarEstado]);

  // «n» crea una nota: es el atajo que pulsa el menú nativo de la app de
  // escritorio («Nota → Nueva nota ⌘N») y el que espera quien viene de
  // cualquier otra app de notas. Solo con un cuaderno abierto y editable.
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.key !== 'n' || !esAtajoDeApp(e) || !activo || bloqueado || offline) return;
      e.preventDefault();
      void crearNota('text');
    };
    document.addEventListener('keydown', onKey);
    return () => document.removeEventListener('keydown', onKey);
  }, [activo, bloqueado, offline, crearNota]);

  // La hoja de «?» de la suite enseña también los de Notepads (atajos-app.ts): los de
  // arriba y abajo, y las teclas de los estados de etiqueta de quien la abre.
  useAtajosDeApp(atajosDeNotepads(t, tags));

  // Ctrl/⌘+P o Ctrl/⌘+O abren «Ir a», también desde dentro de una nota: es el
  // atajo que espera quien viene de otra app de notas o de un editor de código. Ganarle al
  // «imprimir» y al «abrir» del navegador es lo que hacen las apps de notas.
  const [irA, setIrA] = useState(false);
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (!(e.metaKey || e.ctrlKey) || e.altKey || e.shiftKey) return;
      const k = e.key.toLowerCase();
      if (k !== 'p' && k !== 'o') return;
      e.preventDefault();
      setIrA(true);
    };
    document.addEventListener('keydown', onKey);
    return () => document.removeEventListener('keydown', onKey);
  }, []);

  // --- Selector de la suite ------------------------------------------------

  const alElegirDeLaSuite = useCallback(
    (elegido: Elegible) => {
      const sel = selector;
      setSelector(null);
      if (!sel) return;
      if (sel.para === 'compartir') {
        const nota = notaACompartir;
        if (!nota || !activo || activo.encrypted || nota.notebook_id !== activo.id) return;
        void api
          .compartirEnSala({
            channel_id: elegido.id,
            notebook_id: activo.id,
            note_id: nota.id,
            title: nota.title ?? '',
          })
          .then(() =>
            toast.notify({ tone: 'success', title: t('share.sent', { channel: elegido.name }) }),
          )
          .catch(() => toast.notify({ tone: 'danger', title: t('share.failed') }));
        setNotaACompartir(null);
        return;
      }
      const kind = TIPOS_DE_LA_SUITE.find((x) => x.origen === sel.origen)!.kind;
      void crearNota(
        kind,
        {
          data: elegido.url ? { url: elegido.url } : {},
          links: [
            {
              target_kind: DESTINO_POR_ORIGEN[sel.origen],
              target_id: elegido.id,
              label: elegido.name,
              ...(elegido.url ? { url: elegido.url } : {}),
            },
          ],
        },
        elegido.name,
      );
    },
    [selector, notaACompartir, activo, crearNota, toast, t],
  );

  // --- Vista ---------------------------------------------------------------

  // Orden de lectura (client/orden.ts), el de cada cuaderno; los días del diario comparten
  // uno. Quien aún no lo ha elegido en este ve el que antes valía para todos, que ya solo
  // se lee.
  const [ordenDeAntes] = useState<Orden>(() => {
    const guardado =
      typeof localStorage === 'undefined' ? null : localStorage.getItem('sytue.notes.orden');
    return esOrden(guardado) ? guardado : 'manual';
  });
  const claveDeOrden = activo?.daily_date ? ORDEN_DEL_DIARIO : activo?.id;
  const ordenPropio = (claveDeOrden && ordenes[claveDeOrden]) || null;
  const orden = esOrden(ordenPropio) ? ordenPropio : ordenDeAntes;
  const cambiarOrden = useCallback(
    (o: Orden) => {
      if (claveDeOrden) setOrdenes(anotarOrden(almacen, claveDeOrden, o));
    },
    [almacen, claveDeOrden],
  );

  const verCompartidas = useCallback(() => {
    setVista('shared');
    setCompartidas(null);
    setFalloPagina(null);
    void api
      .listShared()
      .then(setCompartidas)
      .catch(() => {
        setCompartidas([]);
        setFalloPagina('shared');
      });
  }, []);
  useEffect(() => {
    if (compartidaInicial) verCompartidas();
  }, [compartidaInicial, verCompartidas]);

  /**
   * Guardar una nota compartida conmigo con edición. Solo título, contenido y la
   * casilla: el servicio no deja cambiar nada más a quien la tiene por compartida, y
   * aquí no se le ofrece.
   */
  const editarCompartida = useCallback(
    async (nota: api.SharedNote, patch: ParcheDeNota) => {
      const titulo = patch.title ?? nota.title ?? '';
      const contenido = patch.content ?? nota.content ?? '';
      const antes = compartidas;
      setCompartidas((ls) =>
        (ls ?? []).map((n) =>
          n.id === nota.id ? ({ ...n, ...limpiar(patch) } as api.SharedNote) : n,
        ),
      );
      try {
        const hecha = await api.updateNote(nota.id, nota.notebook_id, {
          kind: nota.kind,
          title: titulo,
          content: contenido,
          data: patch.data ?? nota.data ?? {},
          checked: patch.checked ?? nota.checked,
          links: sincronizarEnlaces(nota, contenido, publicBase),
        });
        setCompartidas((ls) => (ls ?? []).map((n) => (n.id === nota.id ? { ...n, ...hecha } : n)));
        // Una tarea que repite: la siguiente también se comparte conmigo.
        if (hecha.repeated_into) {
          void api
            .listShared()
            .then(setCompartidas)
            .catch(() => {});
          cargarRecordatorios();
        }
      } catch {
        setCompartidas(antes);
        toast.notify({ tone: 'danger', title: t('note.saveFailed') });
      }
    },
    [compartidas, publicBase, toast, t, cargarRecordatorios],
  );

  /** «Compartir con personas» de una nota: solo quien la escribió, fuera de un cifrado. */
  const compartirNota = useCallback(
    (n: Note) =>
      n.owner_sub === user.id && activo && !activo.encrypted && !offline
        ? {
            rotulo: translate(locale, 'sharePeople.open'),
            onClick: () =>
              setCompartirCon({
                endpoint: withBase(
                  import.meta.env.BASE_URL,
                  `/api/people?note=${encodeURIComponent(n.id)}`,
                ),
                nombre: n.title || t('note.untitled'),
                niveles: ['read', 'write'],
              }),
          }
        : null,
    [user.id, activo, offline, locale, t],
  );

  /**
   * Las notas del cuaderno abierto tal como se pueden ENSEÑAR fuera del lienzo
   * (el árbol de la barra lateral, «Ir a»). Cerrado, ninguna: un cuaderno cifrado
   * aún sin migrar trae del servidor el título en claro de sus filas antiguas, y
   * listarlas era enseñarlo sin pedir la clave. Abierto, con lo descifrado encima,
   * que las ya migradas llegan con el título vacío.
   */
  const notasEnClaro = useMemo<Note[]>(
    () =>
      bloqueado
        ? []
        : notes.map((n) => {
            const enClaro = claro[n.id];
            return enClaro
              ? {
                  ...n,
                  title: enClaro.title,
                  content: enClaro.content,
                  ...(enClaro.data ? { data: enClaro.data } : {}),
                }
              : n;
          }),
    [notes, claro, bloqueado],
  );

  // Lo que deja el enfoque (y «ocultar completadas»), antes del filtro de texto y estado.
  const enfocadas = useMemo(
    () => enfocarNotas(notes, enfoque, ocultarTerminadas),
    [notes, enfoque, ocultarTerminadas],
  );
  const notasVisibles = useMemo(() => {
    const q = filtro.trim().toLowerCase();
    const filtradas = enfocadas.filter((n) => {
      if (filtroEstado && !n.states?.some((s) => s.state_id === filtroEstado)) return false;
      if (!q) return true;
      const enClaro = claro[n.id];
      const texto = bloqueado
        ? ''
        : `${enClaro?.title ?? n.title ?? ''} ${enClaro?.content ?? n.content ?? ''}`;
      return contiene(texto, q);
    });
    return ordenarNotas(filtradas, orden, locale);
  }, [enfocadas, filtro, filtroEstado, claro, orden, locale, bloqueado]);

  // El filtro deja sin nada un cuaderno que SÍ tiene notas: el vacío tiene que
  // decirlo y ofrecer quitarlo, no fingir que el cuaderno está vacío. Cuentan las
  // que deja el enfoque: si esas ya son cero, quitarlo volvería al mismo vacío.
  const quitarFiltro =
    enfocadas.length > 0 && notasVisibles.length === 0 && (filtro.trim() !== '' || filtroEstado)
      ? () => {
          setFiltro('');
          setFiltroEstado(null);
        }
      : undefined;

  const buscar = useCallback(
    async (q: string, archivados = false) => {
      setVista('search');
      const esta = ++ultimaBusqueda.current;
      setEstadoBusqueda('buscando');
      try {
        const hits = await api.search(q, archivados, TODO_LO_QUE_CABE);
        if (esta !== ultimaBusqueda.current) return;
        // Solo lo que ha encontrado algo: repetir lo que no sale no sirve de nada.
        if (hits.length > 0 && q.trim().length >= 2)
          setBusquedas((prev) => {
            const lista = conBusqueda(prev, q);
            guardarBusquedas(almacen, lista);
            return lista;
          });
        setResultados(hits);
        setEstadoBusqueda('listo');
      } catch {
        if (esta !== ultimaBusqueda.current) return;
        setResultados([]);
        setEstadoBusqueda('fallo');
      }
    },
    [almacen],
  );

  // Los hashtags se piden al entrar en la búsqueda, no al arrancar: es donde se ven.
  useEffect(() => {
    if (vista !== 'search') return;
    void api
      .hashtags()
      .then(setHashtags)
      .catch(() => setHashtags([]));
  }, [vista]);

  // PULSAR UN HASHTAG PINTADO EN UNA NOTA (client/hashtags.ts) ABRE SU BÚSQUEDA.
  // Se escucha aquí, en captura y para todo el documento, y no en cada tarjeta:
  // el hashtag sale en filas, hojas y tarjetas, y pulsarlo no debe llegar a la
  // nota, que con un clic se abre para editar.
  useEffect(() => {
    const alPulsar = (e: MouseEvent) => {
      const tag = (e.target as Element | null)?.closest<HTMLElement>('a[data-hashtag]')?.dataset
        .hashtag;
      if (!tag) return;
      e.preventDefault();
      e.stopPropagation();
      setConsulta(`#${tag}`);
      void buscar(`#${tag}`);
    };
    document.addEventListener('click', alPulsar, true);
    return () => document.removeEventListener('click', alPulsar, true);
  }, [buscar]);

  const tituloDia = (date: string) =>
    new Date(`${date}T12:00:00`).toLocaleDateString(intlTag(locale), {
      day: 'numeric',
      month: 'long',
      year: 'numeric',
    });

  const verTareas = useCallback((estado: api.TaskState) => {
    setVista('tasks');
    setEstadoTareas(estado);
    setTareas(null);
    setFalloPagina(null);
    void api
      .listTasks(estado)
      .then(setTareas)
      .catch(() => {
        setTareas([]);
        setFalloPagina('tasks');
      });
  }, []);

  /** «Fijadas»: las de todos los cuadernos, pedidas cada vez que se entra. */
  const verFijadas = useCallback(() => {
    setVista('pinned');
    setFijadas(null);
    setFalloPagina(null);
    void api
      .pinnedNotes()
      .then(setFijadas)
      .catch(() => {
        setFijadas([]);
        setFalloPagina('pinned');
      });
  }, []);

  /** «Recordatorios»: los míos y las notas de las que son, que traen su título. */
  const verRecordatorios = useCallback(() => {
    setVista('reminders');
    setNotasConAviso(null);
    setFalloPagina(null);
    void (async () => {
      const rs = await api.listReminders();
      setRecordatorios(Object.fromEntries(rs.map((r) => [r.note_id, r])));
      setNotasConAviso(await notasRecordadas(rs, (id) => api.listNotes(id)));
    })().catch(() => {
      setNotasConAviso(new Map());
      setFalloPagina('reminders');
    });
  }, []);

  /** «Papelera»: pedida cada vez que se entra, con sus filas en gris mientras llega. */
  const verPapelera = useCallback(() => {
    setVista('trash');
    setPapelera(null);
    setFalloPagina(null);
    void api
      .listTrash()
      .then(setPapelera)
      .catch(() => {
        setPapelera([]);
        setFalloPagina('trash');
      });
  }, []);

  const estadoTareasRef = useUltimo(estadoTareas);
  /** Marcar, cancelar o reactivar desde «Tareas»: la nota entera, como en su cuaderno. */
  /** Cambia las marcas de una nota de cualquier cuaderno, sin tocar su texto. */
  const guardarMarcas = useCallback(
    async (
      n: Note,
      p: { checked?: boolean; cancelled?: boolean; pinned?: boolean },
    ): Promise<Note> => {
      if (n.content_cipher && (n.links?.length ?? 0) > 0)
        throw new Error('notes: encrypted links require v3');
      const hecha = await api.updateNote(n.id, n.notebook_id, {
        kind: n.kind,
        title: n.title ?? '',
        content: n.content ?? '',
        data: n.content_cipher ? datosPublicos(n.data) : (n.data ?? {}),
        ...(n.content_cipher
          ? {
              content_cipher: n.content_cipher,
              cipher_version: 2 as const,
              expected_crypto: (await api.getNotebook(n.notebook_id)).crypto!,
            }
          : {}),
        checked: p.cancelled ? false : (p.checked ?? n.checked),
        ...(p.cancelled === undefined ? {} : { cancelled: p.cancelled }),
        pinned: p.pinned ?? n.pinned,
        collapsed: n.collapsed,
        links: n.links ?? [],
        ...(n.visibility ? { visibility: n.visibility } : {}),
      });
      // Su cuaderno puede ser el abierto: al volver a él tiene que verse igual que aquí.
      if (activeId.current === n.notebook_id)
        setNotes((prev) => prev.map((y) => (y.id === n.id ? hecha : y)));
      if (hecha.repeated_into) cargarRecordatorios();
      return hecha;
    },
    [cargarRecordatorios],
  );

  /** Dejar de fijar desde «Fijadas». El resultado solo trae un resumen: la nota se lee antes. */
  const desfijar = async (h: api.NoteHit) => {
    const sitio = fijadas?.findIndex((x) => x.id === h.id) ?? -1;
    const volver = () =>
      setFijadas((ls) => (!ls || ls.some((x) => x.id === h.id) ? ls : ls.toSpliced(sitio, 0, h)));
    const poner = async (pinned: boolean) => {
      const n = (await api.listNotes(h.notebook_id)).find((x) => x.id === h.id);
      if (!n) throw new Error('notes: la nota ya no está');
      await guardarMarcas(n, { pinned });
    };
    setFijadas((ls) => ls && ls.filter((x) => x.id !== h.id));
    try {
      await poner(false);
      avisarConVuelta(t('pinned.removed'), async () => {
        await poner(true);
        volver();
      });
    } catch {
      volver();
      toast.notify({ tone: 'danger', title: t('note.saveFailed') });
    }
  };

  const releerEtiquetas = async () => {
    // Guardada está: si la lista no vuelve a llegar, no es que no se haya guardado.
    const lista = await api.listTags().catch(() => null);
    if (lista) setTags(lista);
  };
  const copiarDeNota = async (texto: string, hecho: 'note.linkCopied' | 'note.textCopied') => {
    const ok = await copiarAlPortapapeles(texto);
    toast.notify(
      ok ? { tone: 'success', title: t(hecho) } : { tone: 'danger', title: t('note.copyFailed') },
    );
  };

  const cambiarTarea = useCallback(
    async (x: api.Task, patch: { checked?: boolean; cancelled?: boolean }) => {
      const guardar = guardarMarcas;
      try {
        const actualizada = await guardar(x, patch);
        // Una repetición puede añadir otra pendiente o retirar su siguiente.
        if (actualizada.repeated_into) setTareas(await api.listTasks(estadoTareas));
        else setTareas((ls) => (ls ?? []).filter((n) => n.id !== x.id));
        avisarConVuelta(
          t(
            patch.cancelled
              ? 'tasks.cancelledOne'
              : patch.checked
                ? 'tasks.completed'
                : 'tasks.reopened',
          ),
          async () => {
            const { cancelled_at: _otra, ...resto } = { ...x, ...actualizada };
            await guardar(resto, { checked: x.checked, cancelled: Boolean(x.cancelled_at) });
            // La lista se pide otra vez: es la que sabe en qué sitio va, con varias deshechas.
            const lista = await api.listTasks(estadoTareas).catch(() => null);
            if (estadoTareasRef.current !== estadoTareas) return;
            setTareas((ls) => lista ?? [x, ...(ls ?? []).filter((n) => n.id !== x.id)]);
          },
        );
      } catch (err) {
        toast.notify({
          tone: 'danger',
          title:
            err instanceof api.NotesApiError && err.code === 'notebook_owner_only'
              ? t('notebook.ownerOnly')
              : t('note.saveFailed'),
        });
      }
    },
    [toast, t, estadoTareas, estadoTareasRef, guardarMarcas, avisarConVuelta],
  );

  const posponer = async (nota: Note, date: string) => {
    setAPosponer(null);
    // «Hoy» de una tarea atrasada: sigue pendiente y a la vista, solo cambia de sitio.
    const aHoy = date === diaLocal();
    const diaDe =
      (nota as Partial<api.Task>).daily_date ??
      notebooks.find((n) => n.id === nota.notebook_id)?.daily_date;
    // Lo que colgaba de ella se va y vuelve con ella.
    const releer = () => {
      const id = activeId.current;
      if (id) void api.listNotes(id).then((ns) => activeId.current === id && setNotes(ns));
      void cargarArbol();
    };
    try {
      const dia = await api.postponeTask(nota.id, date, tituloDia(date));
      setNotes((prev) => prev.filter((n) => n.id !== nota.id));
      setTareas(
        (ls) =>
          ls &&
          (aHoy
            ? ls.map((n) =>
                n.id === nota.id
                  ? { ...n, daily_date: date, notebook_id: dia.id, notebook: dia.title }
                  : n,
              )
            : ls.filter((n) => n.id !== nota.id)),
      );
      avisarConVuelta(
        aHoy ? t('task.movedToday') : t('task.postponed', { date: tituloDia(date) }),
        async () => {
          if (diaDe) await api.postponeTask(nota.id, diaDe, tituloDia(diaDe));
          else await api.moveNoteToNotebook(nota.id, nota.notebook_id);
          await api.moveNote(nota.id, sitioDe(nota));
          releer();
          const estado = estadoTareasRef.current;
          const lista = await api.listTasks(estado).catch(() => null);
          if (lista && estadoTareasRef.current === estado) setTareas((ls) => ls && lista);
        },
      );
      releer();
    } catch {
      toast.notify({ tone: 'danger', title: t('task.postponeFailed') });
    }
  };

  /** «Nueva tarea» desde «Tareas»: en un día del diario o en un cuaderno. */
  const crearTarea = async (titulo: string, destino: DestinoDeTarea): Promise<boolean> => {
    try {
      const nb =
        'dia' in destino
          ? await api.dailyNotebook(destino.dia, tituloDia(destino.dia), false)
          : notebooks.find((n) => n.id === destino.cuaderno);
      if (!nb) return false;
      const nueva = await api.createNote(
        nb.id,
        conClientId({ kind: 'todo', title: titulo }, crypto.randomUUID()),
      );
      setNotebooks((prev) => (prev.some((n) => n.id === nb.id) ? prev : [...prev, nb]));
      if (activeId.current === nb.id) setNotes((prev) => [...prev, nueva]);
      toast.notify({
        tone: 'success',
        title: t('tasks.added', { name: nb.title }),
        action: abrirDesdeAviso(nb.id, nueva.id),
      });
      setEstadoTareas('open');
      // La tarea ya está hecha: si la lista no vuelve a llegar, se queda la que había.
      void api
        .listTasks('open')
        .then(setTareas)
        .catch(() => undefined);
      return true;
    } catch {
      toast.notify({ tone: 'danger', title: t('note.saveFailed') });
      return false;
    }
  };

  /**
   * El color con el que el lateral pinta un cuaderno, para el punto de las filas de
   * otras vistas (Tareas, Fijadas, la búsqueda): así se reconoce de dónde es cada cosa.
   */
  const colorDeCuaderno = (id: string): string | undefined => {
    const nb = notebooks.find((n) => n.id === id);
    return nb && (colorDeUsuario(nb.color) ?? nb.color);
  };

  const abrirTarea = (x: api.Task) => navegarA({ notebook: x.notebook_id, note: x.id });

  /**
   * Soltar una nota sobre un día: abre (o crea) ese diario sin ir a él y mueve allí la
   * nota. Si la nota está en pantalla va por `moverACuaderno`, que trae deshacer; si
   * viene de la vista Semana o Días, directamente.
   */
  const moverADia = async (noteId: string, date: string) => {
    if (offline || !activo) return;
    try {
      const nb = await api.dailyNotebook(date, tituloDia(date), false);
      if (nb.id === activo.id) return;
      setNotebooks((prev) => (prev.some((n) => n.id === nb.id) ? prev : [...prev, nb]));
      const enPantalla = notes.find((n) => n.id === noteId);
      if (enPantalla) {
        moverACuaderno(enPantalla, nb);
      } else {
        // De otro día de los que se ven: hay que saber de cuál antes de moverla, para volver.
        const abierto = activo.daily_date ?? diaLocal();
        const dias = await api
          .dailyRange(desplazarDia(abierto, -15), desplazarDia(abierto, 15), true)
          .catch(() => []);
        const estaba = dias.flatMap((d) => d.notes ?? []).find((n) => n.id === noteId);
        await api.moveNoteToNotebook(noteId, nb.id);
        const hecho = t('move.done', { name: nb.title });
        if (estaba)
          avisarConVuelta(hecho, async () => {
            await api.moveNoteToNotebook(noteId, estaba.notebook_id);
            await api.moveNote(noteId, sitioDe(estaba));
            setVersionDiario((v) => v + 1);
          });
        else toast.notify({ tone: 'success', title: hecho });
      }
      setVersionDiario((v) => v + 1);
    } catch {
      toast.notify({ tone: 'danger', title: t('move.failed') });
    }
  };

  /**
   * «Añadir al calendario»: un evento de día completo en el calendario por defecto, el
   * día del diario (u hoy), enlazado a la nota con `calendar_event` como el selector.
   * No en un cuaderno cifrado: el título del evento sacaría el texto del cifrado.
   */
  const crearEventoDeNota = async (note: Note) => {
    if (!activo || activo.encrypted || offline) return;
    try {
      const link = await api.crearEvento(
        activo.daily_date || diaLocal(),
        resumenNota(note, 200) || t('note.untitled'),
      );
      const hecha = await api.updateNote(note.id, activo.id, {
        kind: note.kind,
        title: note.title ?? '',
        content: note.content ?? '',
        data: note.data ?? {},
        checked: note.checked,
        pinned: note.pinned,
        collapsed: note.collapsed,
        links: [...(note.links ?? []), link],
        ...(note.visibility ? { visibility: note.visibility } : {}),
      });
      setNotes((prev) => prev.map((n) => (n.id === note.id ? hecha : n)));
      setVersionDiario((v) => v + 1);
      const { url } = link;
      toast.notify({
        tone: 'success',
        title: t('event.created'),
        ...(url
          ? {
              action: {
                label: t('note.openIn', { app: 'Sytue Calendar' }),
                onClick: () => window.open(url, '_blank', 'noopener'),
              },
            }
          : {}),
      });
    } catch {
      toast.notify({ tone: 'danger', title: t('event.failed') });
    }
  };

  const abrirDia = async (date: string) => {
    if (openingDayRef.current) return;
    const title = tituloDia(date);
    if (offline) {
      // Sin red: el día que ya se conozca, o uno provisional donde capturar.
      setFiltro('');
      setFiltroEstado(null);
      setEnfoque('all');
      setVista('notebook');
      setActivo(diaSinConexion(notebooks, user.id, date, title));
      return;
    }
    openingDayRef.current = true;
    setOpeningDay(true);
    try {
      const nb = await api.dailyNotebook(date, title, date === diaLocal());
      setNotebooks((prev) =>
        prev.some((n) => n.id === nb.id)
          ? prev.map((n) => (n.id === nb.id ? nb : n))
          : [...prev, nb],
      );
      setFiltro('');
      setFiltroEstado(null);
      setEnfoque('all');
      setVista('notebook');
      setActivo(nb);
      // Reabrir hoy puede traer pendientes nuevos, aunque el id no cambie.
      if (activeId.current === nb.id) {
        const loaded = await api.listNotes(nb.id);
        if (activeId.current === nb.id) setNotes(loaded);
      }
      void cargarArbol();
    } catch {
      toast.notify({ tone: 'danger', title: t('error.loadFailed') });
    } finally {
      openingDayRef.current = false;
      setOpeningDay(false);
    }
  };
  const abrirDiaRef = useRef(abrirDia);
  abrirDiaRef.current = abrirDia;
  const diaActivo = vista === 'notebook' ? activo?.daily_date : undefined;

  // Los atajos del diario: ⌘D hoy, ⌘⇧←/→ el día de al lado y ⌘K la captura.
  // En fase de CAPTURA para adelantarse al ⌘K del buscador global, que cede si este
  // ya lo atendió (`defaultPrevented`). Dentro de un campo no se roba nada: ahí ⌘⇧←
  // selecciona y ⌘K es el enlace del editor; con la captura enfocada, el segundo ⌘K
  // va al buscador.
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      const a = atajoDiario(e);
      if (!a || haySuperposicionAbierta()) return;
      if (a === 'today') {
        e.preventDefault();
        void abrirDiaRef.current(diaLocal());
        return;
      }
      if (!diaActivo || enCampoDeTexto(e.target)) return;
      // Una captura inerte (sin red, guardando, bloqueado) no se lleva el ⌘K: que
      // lo atienda el buscador global en vez de no hacer nada.
      const campo = document.querySelector<HTMLInputElement>('input[name="capture"]');
      if (a === 'capture' && (!campo || campo.disabled)) return;
      e.preventDefault();
      if (a === 'capture') {
        campo?.focus();
      } else {
        void abrirDiaRef.current(desplazarDia(diaActivo, a === 'previous' ? -1 : 1));
      }
    };
    document.addEventListener('keydown', onKey, true);
    return () => document.removeEventListener('keydown', onKey, true);
  }, [diaActivo]);

  /** Archiva o devuelve una rama; el árbol se relee porque cambia la rama entera. */
  const archivar = async (nb: Notebook, si: boolean) => {
    const abierto = activo?.id === nb.id;
    try {
      await api.archiveNotebook(nb.id, si);
      avisarConVuelta(t(si ? 'archive.done' : 'archive.restored'), async () => {
        await api.archiveNotebook(nb.id, !si);
        const lista = await cargarArbol();
        const devuelto = lista?.find((n) => n.id === nb.id);
        if (!si || !abierto || !devuelto) return;
        setActivo(devuelto);
        setVista('notebook');
      });
      const lista = await cargarArbol();
      // Después de releer, no antes: si el cuaderno llegó por enlace (?notebook=),
      // cargarArbol lo volvería a elegir al ver el activo vacío.
      if (si && abierto) setActivo(cuadernosEnArbol(lista ?? [])[0] ?? null);
    } catch {
      toast.notify({ tone: 'danger', title: t(si ? 'archive.failed' : 'archive.unarchiveFailed') });
    }
  };

  /**
   * Archivar o devolver desde ajustes: solo el dueño y nunca un diario. Devolver,
   * solo la cabeza de una rama: un hijo con el padre aún archivado colgaría de uno
   * que no se ve. El servicio también lo niega.
   */
  const puedeArchivar = (nb: Notebook) =>
    nb.owner_sub === user.id &&
    !nb.daily_date &&
    (!nb.archived_at || raicesArchivadas(notebooks).some((r) => r.id === nb.id));

  const puedeAdministrarCuaderno = (nb: Notebook) =>
    (user.id !== '' && nb.owner_sub === user.id) ||
    (nb.visibility === 'organization' &&
      user.tenant !== '' &&
      !esCuentaPersonal(user) &&
      (user.roles.includes('owner') || user.roles.includes('admin')));

  // «Mover cuaderno a…»: lo mismo en el «…» de la página y en el de la fila del
  // árbol (y en Fyne, `puedeMoverCuaderno`). Un día del diario no se mueve.
  const puedeMoverCuaderno = (nb: Notebook) =>
    !nb.read_only && !nb.daily_date && puedeAdministrarCuaderno(nb);

  vaciarRef.current = async () => {
    if (offline) return;
    const tocados = await vaciar(almacen, {
      createNote: api.createNote,
      dailyNotebook: api.dailyNotebook,
      hoy: diaLocal(),
    }).catch(() => null);
    await refrescarCola();
    if (!tocados?.size || !activo) return;
    if (activo.id.startsWith(PREFIJO_DIA)) {
      // El día ya existe en el servicio: se abre el de verdad.
      if (tocados.has(activo.id)) void abrirDia(activo.daily_date ?? diaLocal());
    } else if (tocados.has(activo.id)) {
      const id = activo.id;
      void api.listNotes(id).then((n) => activeId.current === id && setNotes(n));
    }
    void cargarArbol();
  };

  // La cola se sigue mostrando mientras el replay está pausado.
  useEffect(() => {
    void refrescarCola();
    if (typeof BroadcastChannel === 'undefined') return;
    const canal = new BroadcastChannel(CANAL);
    canal.onmessage = () => void refrescarCola();
    return () => canal.close();
  }, [refrescarCola]);
  useEffect(() => {
    if (offline) return;
    void vaciarRef.current();
  }, [offline]);

  // Soltar una nota sobre un cuaderno del árbol la lleva allí: desde la lista de notas
  // de la barra lateral y desde el asa de una nota del lienzo, con dedo o ratón.
  const moverNotaACuaderno = (noteId: string, targetNbId: string) => {
    const target = notebooks.find((n) => n.id === targetNbId);
    const note = notes.find((n) => n.id === noteId);
    if (
      offline ||
      bloqueado ||
      migrando ||
      activo?.encrypted ||
      activo?.read_only ||
      !target ||
      !note ||
      target.encrypted ||
      target.read_only ||
      targetNbId === activo?.id
    )
      return;
    moverACuaderno(note, target);
  };

  const colocarUnCuaderno = (id: string, destino: string, lado: ColocacionCuaderno): void =>
    aplicarPlanDeCuadernos(colocarCuaderno(notebooks, id, destino, lado));
  // «Mover cuaderno a…»: el mismo plan que arrastrar, al final del padre elegido.
  const moverUnCuadernoA = (id: string, padre: string | null): void =>
    aplicarPlanDeCuadernos(moverCuadernoA(notebooks, id, padre));
  const aplicarPlanDeCuadernos = (plan: CambioCuaderno[] | null): void => {
    if (offline || reordenandoCuadernos) return;
    if (!plan?.length) return;
    if (
      plan.some(
        ({ notebook: nb, input }) =>
          (nb.parent_id ?? null) !== input.parent_id && !puedeAdministrarCuaderno(nb),
      )
    ) {
      toast.notify({ tone: 'danger', title: t('notebook.ownerOnly') });
      return;
    }
    setReordenandoCuadernos(true);
    setNotebooks((lista) =>
      lista.map((nb) => {
        const cambio = plan.find((p) => p.notebook.id === nb.id);
        return cambio
          ? { ...nb, parent_id: cambio.input.parent_id ?? null, position: cambio.input.position! }
          : nb;
      }),
    );
    void (async () => {
      try {
        const actualizados: Notebook[] = [];
        for (const cambio of plan)
          actualizados.push(await api.updateNotebook(cambio.notebook.id, cambio.input));
        setNotebooks((lista) => lista.map((nb) => actualizados.find((n) => n.id === nb.id) ?? nb));
      } catch {
        toast.notify({ tone: 'danger', title: t('move.failed') });
        await cargarArbol();
      } finally {
        setReordenandoCuadernos(false);
      }
    })();
  };

  /** «Bloquear ahora», desde la barra, desde el árbol o por inactividad. */
  const bloquear = () => {
    migracionAbort.current?.abort();
    dejarDeBuscar();
    if (cifradoActivo) void llaves.bloquear(cifradoActivo);
    claveRef.current = null;
    historial.current = new Historial();
    setClave(null);
    setClaro({});
    // También sueltan la clave, y con ella lo que se leyó con ella.
    setClaroDe(null);
    setMigracion(null);
    // Lo que tenía a la vista texto de sus notas se cierra con él.
    setDialogo(null);
    setConcentrado(false);
    setNotaConInfo(null);
    setNotaConVersiones(null);
    setNotaConEnlaces(null);
  };
  const alternarFavorita = (nb: Notebook) => setFavoritos(alternarFavorito(almacen, nb.id));
  /** Abrir un cuaderno, sin nota: se vuelve a donde se dejó, no a la última nota buscada. */
  const irACuaderno = (nb: Notebook) => {
    if (nb.id !== activo?.id) llegada.current = null;
    setActivo(nb);
    setVista('notebook');
  };
  const borrando = useRef(false);
  const borrarCuaderno = async (nb: Notebook) => {
    if (borrando.current || offline || !user.id || user.id !== nb.owner_sub || nb.read_only) return;
    borrando.current = true;
    try {
      const ids = ramaDe(notebooks, nb.id);
      if (
        activo &&
        ids.has(activo.id) &&
        (conflicto || loteOcupado || importando || !(await asentar()))
      ) {
        toast.notify({ tone: 'warning', title: t('note.saveFailed') });
        return;
      }
      const rama = notebooks.filter((n) => ids.has(n.id));
      const title = nb.title || t('notebook.untitled');
      const count = rama.reduce(
        (total, n) => total + (n.id === cuadernoLeido ? notes.length : n.note_count),
        0,
      );
      const detalle = [
        t('notebook.deleteConfirm', { title }),
        t('quickOpen.notebooks') + ' · ' + ids.size,
        t('notebook.notes', { count }),
      ];
      const hijos = rama.filter((n) => n.id !== nb.id);
      if (hijos.length)
        detalle.push(
          hijos
            .slice(0, 4)
            .map((n) => n.title || t('notebook.untitled'))
            .join(', ') + (hijos.length > 4 ? '…' : ''),
        );
      if (rama.some((n) => n.encrypted)) detalle.push(t('move.encrypted'));
      if (
        cola.some((c) =>
          c.notebook_id
            ? ids.has(c.notebook_id)
            : c.date && rama.some((n) => n.daily_date === c.date),
        ) ||
        rama.some((n) => captureDraftsRef.current.get(n.id)?.trim()) ||
        (activo && ids.has(activo.id) && borradorCifrado.current)
      ) {
        toast.notify({ tone: 'warning', title: t('capture.pending') });
        return;
      }
      if (
        !(await confirmar({
          titulo: t('notebook.delete'),
          mensaje: detalle.join(' · '),
          confirmLabel: t('common.delete'),
          tone: 'danger',
        }))
      )
        return;
      await api.deleteNotebook(nb.id);
      for (const n of rama)
        if (n.encrypted && n.crypto) void llaves.bloquear({ id: n.id, crypto: n.crypto });
      for (const id of ids) {
        eliminados.current.add(id);
        void olvidarNotas(almacen, id).catch(() => undefined);
      }
      const datos = olvidarRama(almacen, ids);
      setRecientes(datos.recientes);
      setFavoritos(datos.favoritos);
      setPlantillas(datos.plantillas);
      setTableros(datos.tableros);
      setOrdenes(datos.ordenes);
      const quedan = notebooks.filter((n) => !ids.has(n.id));
      setNotebooks((prev) => prev.filter((n) => !ids.has(n.id)));
      void guardarCuadernos(almacen, quedan).catch(() => undefined);
      setAjustes((prev) => (prev?.nb && ids.has(prev.nb.id) ? null : prev));
      const visibles = cuadernosEnArbol(quedan);
      setActivo((prev) =>
        prev && ids.has(prev.id)
          ? (visibles.find((n) => n.id === nb.parent_id) ?? visibles[0] ?? null)
          : prev,
      );
      toast.notify({ tone: 'success', title: t('notebook.deleted', { title }) });
      await cargarArbol();
    } catch (err) {
      toast.notify({
        tone: 'danger',
        title:
          err instanceof api.NotesApiError && err.code === 'notebook_owner_only'
            ? t('notebook.ownerOnly')
            : t('note.saveFailed'),
      });
    } finally {
      borrando.current = false;
    }
  };
  const eliminar = (nb: Notebook) =>
    !offline && !migrando && !nb.read_only && user.id && user.id === nb.owner_sub
      ? () => void borrarCuaderno(nb)
      : undefined;
  /** Lo que ofrece el «…» de un cuaderno en el carril, en el árbol y en «Favoritos». */
  const accionesDeCuaderno: AccionesDeCuaderno = {
    eliminar,
    onSettings: (nb) => setAjustes({ nb }),
    onNewChild: (nb) => setAjustes({ nb: null, parentId: nb.id }),
    ...(offline || duplicando
      ? {}
      : { onDuplicateNotebook: (nb: Notebook) => void duplicarElCuaderno(nb) }),
    ...(offline || reordenandoCuadernos
      ? {}
      : { onMoveNotebook: setCuadernoAMover, puedeMoverCuaderno }),
    favoritos,
    onFavorito: alternarFavorita,
  };
  const cuadernosALaVista = cuadernosDelArbol(cuadernosEnArbol(notebooks), user.id);

  const sidebar = (
    <Sidebar
      footer={
        <LinkedServices
          service="notes"
          basePath={import.meta.env.BASE_URL}
          labels={{
            create: t('note.new'),
            title: t('note.titlePlaceholder'),
            text: t('note.newText'),
            add: t('capture.add'),
          }}
        />
      }
    >
      <SidebarSection>
        <SidebarItem
          icon={<Icon name="calendar" size={16} />}
          label={t('daily.today')}
          active={vista === 'notebook' && activo?.daily_date === diaLocal()}
          onClick={() => void abrirDia(diaLocal())}
        />
        <SidebarItem
          icon={<Icon name="check" size={16} />}
          label={t('tasks.title')}
          active={vista === 'tasks'}
          onClick={() => verTareas('open')}
        />
        <SidebarItem
          icon={<Icon name="bell" size={16} />}
          label={t('reminders.title')}
          active={vista === 'reminders'}
          onClick={verRecordatorios}
        />
        <SidebarItem
          icon={<Glyph name="pin" size={16} />}
          label={t('focus.pinned')}
          active={vista === 'pinned'}
          onClick={verFijadas}
        />
        <SidebarItem
          icon={<Icon name="search" size={16} />}
          label={t('sidebar.search')}
          active={vista === 'search'}
          onClick={() => {
            setConsulta('');
            void buscar('');
          }}
        />
      </SidebarSection>

      {cuadernosFavoritos(cuadernosALaVista, favoritos).length > 0 ? (
        <SidebarSection title={t('sidebar.favourites')}>
          <CuadernosFavoritos
            t={t}
            notebooks={cuadernosALaVista}
            activo={vista === 'notebook' ? (activo?.id ?? null) : null}
            onSelect={irACuaderno}
            {...accionesDeCuaderno}
          />
        </SidebarSection>
      ) : null}

      {/* «Nuevo cuaderno» e «importar» son ACCIONES del encabezado, no cuadernos:
          como items de la lista se leían como dos cuadernos más. Importar cuelga
          de nuevo cuaderno porque es lo mismo con otro origen. */}
      <SidebarSection
        title={t('sidebar.notebooks')}
        actions={
          <>
            <SidebarAction
              label={t('sidebar.newNotebook')}
              icon={<Icon name="plus" size={16} />}
              onClick={() => setAjustes({ nb: null, parentId: null })}
            />
            {/* El <input> va oculto y no `display:none` —eso lo saca del orden de
                tabulación— sino con `sr-only`, así que se sigue pudiendo llegar
                con el teclado; el anillo de foco lo pinta el <label> que lo envuelve. */}
            <label
              class={cx(
                SIDEBAR_ACTION_CLASS,
                // El aro va en el <label> cuando el <input> de dentro tiene el foco
                // (`-within`), en el blanco del cromo (`-chrome`).
                'sytue-focus-ring-within sytue-focus-ring-chrome cursor-pointer',
              )}
              title={t('import.label')}
            >
              <Glyph name="upload" size={16} />
              <span class="sr-only">{t('import.label')}</span>
              <input
                type="file"
                accept=".onex,.md,.markdown,.txt,.zip,.enex,application/vnd.sytue.notepads+json,application/json,text/markdown,application/zip"
                class="sr-only"
                disabled={importando || importacionIncierta !== null}
                onChange={(e) => {
                  const input = e.currentTarget;
                  const f = input.files?.[0];
                  // El valor se limpia SIEMPRE: sin esto, elegir el mismo fichero
                  // dos veces seguidas no dispara `change` y el segundo intento
                  // parece que no hace nada.
                  input.value = '';
                  if (f) void importar(f);
                }}
              />
            </label>
          </>
        }
      >
        {/* `SidebarSection` ya abre su propio <ul>, así que lo que cuelgue aquí
            tiene que ser <li>: un <ul> suelto dentro de otro es HTML inválido y
            los lectores de pantalla dejan de contar los elementos. */}
        <li>
          {errorArbol ? (
            <div class="grid justify-items-start gap-1 px-2 pb-2" role="status">
              <p class="text-sidebar-fg-muted text-base">
                {t(offline ? 'common.offline' : 'error.loadFailed')}
              </p>
              <Button
                size="sm"
                variant="secondary"
                loading={cargandoArbol}
                onClick={() => void cargarArbol()}
              >
                {t('common.retry')}
              </Button>
            </div>
          ) : null}
          {/* El esqueleto, solo sin nada que enseñar: releer la lista con los cuadernos ya
              puestos desmontaba el árbol, y con él lo plegado y el foco. */}
          {notebooks.length === 0 && (cargandoArbol || errorArbol) ? (
            errorArbol ? null : (
              <EsqueletoCuadernos />
            )
          ) : (
            <NotebookTree
              t={t}
              notebooks={cuadernosALaVista}
              activo={activo?.id ?? null}
              plegados={plegados}
              onPlegados={(s) => guardarPlegados(almacen, s)}
              {...(activo && !cargandoNotas ? { notasDelActivo: notes.length } : {})}
              bloqueado={bloqueado}
              {...(activo?.layout === 'tree' ? { notasActivas: notasEnClaro } : {})}
              notaSeleccionada={seleccionada}
              onSelect={irACuaderno}
              {...accionesDeCuaderno}
              onUnlock={(nb) => {
                // El de otro cuaderno lo abre: el llavero puede tener ya su clave.
                if (nb.id === activo?.id) setPidiendoClave(true);
                else porCandado.current = nb.id;
                setActivo(nb);
              }}
              onLock={bloquear}
              onSelectNota={setSeleccionada}
              {...(!offline && !bloqueado && !migrando && !activo?.encrypted && !activo?.read_only
                ? { onMoveNoteToNotebook: moverNotaACuaderno }
                : {})}
              {...(!offline && !reordenandoCuadernos
                ? { onReorderNotebook: colocarUnCuaderno }
                : {})}
            />
          )}
        </li>
      </SidebarSection>

      {/* Lo que se visita de tarde en tarde va al final y sin rótulo: arriba se queda
          lo de cada día (hoy, tareas, fijadas, buscar) y en medio, los cuadernos. */}
      <SidebarSection>
        <SidebarItem
          icon={<Icon name="users" size={16} />}
          label={translate(locale, 'sharedWithMe.title')}
          active={vista === 'shared'}
          onClick={() => {
            setCompartidaAbierta(null);
            verCompartidas();
          }}
        />
        <SidebarItem
          icon={<Icon name="tag" size={16} />}
          label={t('sidebar.tags')}
          onClick={() => setEditorEtiquetas(true)}
        />
        <SidebarItem
          icon={<Glyph name="archive" size={16} />}
          label={t('archive.title')}
          active={vista === 'archive'}
          onClick={() => setVista('archive')}
        />
        <SidebarItem
          icon={<Glyph name="trash" size={16} />}
          label={t('sidebar.trash')}
          active={vista === 'trash'}
          onClick={verPapelera}
        />
      </SidebarSection>
    </Sidebar>
  );

  // La vista por defecto: árbol a la izquierda, nota a la derecha. El árbol va
  // en el panel secundario del AppShell —el mismo sitio que la lista de hilos
  // en Mail— y en móvil se alternan lista y detalle con el botón de volver.
  ultimas.current = {
    editar: editarNota,
    mover: moverNota,
    borrar: borrarNota,
    moverACuaderno,
    ponerEstado,
  };

  const deshacer = useCallback(async () => {
    try {
      const a = await historial.current.deshacer();
      if (a) toast.notify({ tone: 'success', title: t('history.undone', { action: a.etiqueta }) });
    } catch {
      toast.notify({ tone: 'danger', title: t('note.saveFailed') });
    }
    tocarHistorial();
  }, [toast, t]);

  const rehacer = useCallback(async () => {
    try {
      const a = await historial.current.rehacer();
      if (a) toast.notify({ tone: 'success', title: t('history.redone', { action: a.etiqueta }) });
    } catch {
      toast.notify({ tone: 'danger', title: t('note.saveFailed') });
    }
    tocarHistorial();
  }, [toast, t]);

  // Ctrl+Z y Ctrl+Shift+Z (o Ctrl+Y) sobre el cuaderno. DENTRO de un campo o del
  // editor de una nota no: ahí deshace el navegador, letra a letra, que es lo
  // que se espera.
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (!(e.metaKey || e.ctrlKey)) return;
      const t = e.target;
      if (
        t instanceof HTMLElement &&
        (t.isContentEditable || t.closest('input, textarea, [contenteditable]'))
      )
        return;
      const k = e.key.toLowerCase();
      if (k === 'z' && !e.shiftKey) {
        e.preventDefault();
        void deshacer();
      } else if ((k === 'z' && e.shiftKey) || k === 'y') {
        e.preventDefault();
        void rehacer();
      }
    };
    document.addEventListener('keydown', onKey);
    return () => document.removeEventListener('keydown', onKey);
  }, [deshacer, rehacer]);

  // Dos formas de mirar el cuaderno que no son la suya: eligiendo notas y como tablero.
  const eligiendo = vista === 'notebook' && activo && !bloqueado ? marcadas : null;
  const etiquetaTablero =
    vista === 'notebook' && activo && !bloqueado && !eligiendo && !fueraDelTablero
      ? tags.find((x) => x.id === tableros[activo.id])
      : undefined;
  const verTablero = (etiqueta: string | null) => {
    if (!activo) return;
    setTableros(anotarTablero(almacen, activo.id, etiqueta));
    setFueraDelTablero(false);
  };
  const enArbol =
    vista === 'notebook' && activo?.layout === 'tree' && !eligiendo && !etiquetaTablero;

  // La ficha de un enlace a otra nota: del cuaderno abierto, al instante; de otro,
  // con su lista de notas, que se pide una vez por cuaderno y se guarda aquí.
  const notasDeOtros = useRef(new Map<string, Promise<Note[]>>());
  const previa = useCallback(
    async (d: DestinoInterno): Promise<VistaPrevia | null> => {
      let lista: Note[] = notes;
      if (d.notebook !== activo?.id) {
        let p = notasDeOtros.current.get(d.notebook);
        if (!p) {
          p = api.listNotes(d.notebook).catch(() => {
            notasDeOtros.current.delete(d.notebook);
            return [];
          });
          notasDeOtros.current.set(d.notebook, p);
        }
        lista = await p;
      }
      const n = lista.find((x) => x.id === d.note);
      if (!n) return null;
      const c = claro[n.id];
      if (n.content_cipher && !c) return { titulo: '', texto: '', cifrada: true };
      return {
        titulo: c?.title ?? n.title ?? '',
        texto: principioDe(c?.content ?? n.content ?? ''),
      };
    },
    [notes, activo, claro],
  );

  // Lo que la herramienta de enlaces del editor (y su `[[`) puede ofrecer: las notas de
  // este cuaderno con su contenido (para los títulos), y la búsqueda para el resto. Y la
  // gente para el «@», salvo en un cuaderno cifrado: el servicio no lee su texto y la
  // mención no avisaría a nadie.
  const fuentesDeEnlace: FuentesDeEnlace | undefined = activo
    ? {
        notas: notes,
        notebookId: activo.id,
        publicBase,
        buscar: api.search,
        claro,
        previa,
        cifrado: activo.encrypted,
        ...(activo.encrypted ? {} : { personas: genteDeLaOrganizacion, hashtags: api.hashtags }),
      }
    : undefined;

  // Atrás y adelante (client/recorrido.ts), los recientes de «Ir a» y las plantillas
  // propias se ponen al día con lo que se abre. Solo con las notas de ESTE cuaderno ya
  // leídas: antes, `notes` son aún las del anterior.
  useEffect(() => {
    if (vista !== 'notebook' || !activo || cuadernoLeido !== activo.id) return;
    const elegida = notes.find((n) => n.id === seleccionada && n.notebook_id === activo.id);
    const arbol = activo.layout === 'tree';
    setRecorrido((r) => visitar(r, { cuaderno: activo.id, nota: elegida?.id ?? null }, !arbol));
    // De un cuaderno cifrado, solo el cuaderno: esto se guarda en claro.
    const nota =
      elegida && !activo.encrypted && (arbol || llegada.current === elegida.id) ? elegida : null;
    const r: Reciente = nota
      ? { cuaderno: activo.id, nota: nota.id, titulo: resumenNota(nota, 80) }
      : { cuaderno: activo.id, titulo: activo.title };
    setRecientes((prev) => {
      const [primero] = prev;
      const igual =
        primero?.cuaderno === r.cuaderno && primero.nota === r.nota && primero.titulo === r.titulo;
      return igual ? prev : anotarReciente(almacen, r);
    });
    if (activo.encrypted) return;
    const suyas = notes
      .filter((n) => estaMarcada(n.data, CLAVE_PLANTILLA))
      .map((n) => ({ cuaderno: activo.id, nota: n.id, titulo: resumenNota(n, 80) }));
    setPlantillas((prev) => {
      const lista = plantillasAlDia(prev, activo.id, suyas);
      if (JSON.stringify(lista) === JSON.stringify(prev)) return prev;
      guardarPlantillas(almacen, lista);
      return lista;
    });
  }, [vista, activo, cuadernoLeido, notes, seleccionada, almacen]);

  // La nota a la que se ha llegado se lleva a la vista en cuanto está pintada.
  useEffect(() => {
    if (ancla || !seleccionada || llegada.current !== seleccionada) return;
    if (!notes.some((n) => n.id === seleccionada)) return;
    const id = requestAnimationFrame(() => {
      document
        .querySelector(`[data-note-id="${CSS.escape(seleccionada)}"]`)
        ?.scrollIntoView({ block: 'nearest' });
    });
    return () => cancelAnimationFrame(id);
    // Al llegar, no cada vez que cambian las notas: escribiendo movería la página.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [seleccionada, cuadernoLeido, etiquetaTablero?.id]);

  const existeLugar = (l: Lugar) =>
    notebooks.some((n) => n.id === l.cuaderno) &&
    (l.cuaderno !== activo?.id || l.nota === null || notes.some((n) => n.id === l.nota));
  // Desde otra página (Tareas, la búsqueda), «atrás» es volver al cuaderno que se dejó.
  const atras =
    vista === 'notebook'
      ? pasoDe(recorrido, -1, existeLugar)
      : recorrido.lugares[recorrido.i]
        ? recorrido
        : null;
  const adelante = pasoDe(recorrido, 1, existeLugar);
  const irAlLugar = useUltimo((destino: typeof atras) => {
    const l = destino?.lugares[destino.i];
    const nb = l && notebooks.find((n) => n.id === l.cuaderno);
    if (!destino || !l || !nb) return;
    if (nb.id !== activo?.id || vista !== 'notebook') volviendo.current = true;
    setRecorrido(destino);
    setActivo(nb);
    setVista('notebook');
    llegada.current = l.nota;
    setSeleccionada(l.nota);
  });
  const pasos = useUltimo({ atras, adelante });
  useEffect(() => {
    // Con Mayús: Alt+flechas a solas es el atrás del navegador y mover una nota.
    const onKey = (e: KeyboardEvent) => {
      if (!e.altKey || !e.shiftKey || e.metaKey || e.ctrlKey) return;
      if (e.key !== 'ArrowLeft' && e.key !== 'ArrowRight') return;
      if (enCampoDeTexto(e.target) || haySuperposicionAbierta()) return;
      const destino = e.key === 'ArrowLeft' ? pasos.current.atras : pasos.current.adelante;
      if (!destino) return;
      e.preventDefault();
      e.stopPropagation();
      irAlLugar.current(destino);
    };
    document.addEventListener('keydown', onKey, true);
    return () => document.removeEventListener('keydown', onKey, true);
  }, [irAlLugar, pasos]);
  const nombreDeLugar = (r: typeof atras): string | null => {
    const l = r?.lugares[r.i];
    if (!l) return null;
    const n = l.nota ? notasEnClaro.find((x) => x.id === l.nota) : undefined;
    const visto = recientes.find((x) => x.cuaderno === l.cuaderno && x.nota === l.nota);
    return (
      (n && resumenNota(n, 40)) ||
      visto?.titulo ||
      notebooks.find((x) => x.id === l.cuaderno)?.title ||
      t('notebook.untitled')
    );
  };

  /** Las plantillas propias que se ofrecen: las sabidas y, en un cifrado abierto, las suyas. */
  const plantillasPropias = useMemo<Reciente[]>(
    () =>
      activo?.encrypted
        ? [
            ...plantillas,
            ...notasEnClaro
              .filter((n) => estaMarcada(n.data, CLAVE_PLANTILLA))
              .map((n) => ({ cuaderno: activo.id, nota: n.id, titulo: resumenNota(n, 80) })),
          ]
        : plantillas,
    [plantillas, activo?.encrypted, activo?.id, notasEnClaro],
  );
  const usarPlantilla = async (p: Reciente): Promise<boolean> => {
    let origen: Note | undefined;
    try {
      const suyas = p.cuaderno === activo?.id ? notasEnClaro : await api.listNotes(p.cuaderno);
      origen = suyas.find((n) => n.id === p.nota);
    } catch {
      toast.notify({ tone: 'danger', title: t('error.loadFailed') });
      return false;
    }
    if (!origen || !estaMarcada(origen.data, CLAVE_PLANTILLA)) {
      // Se borró o dejó de serlo en otro sitio: se olvida, en vez de ofrecerla otra vez.
      const lista = plantillas.filter((x) => x.nota !== p.nota);
      guardarPlantillas(almacen, lista);
      setPlantillas(lista);
      toast.notify({ tone: 'warning', title: t('template.gone') });
      return false;
    }
    const datos = conMarca(conMarca(origen.data, CLAVE_PLANTILLA, false), CLAVE_PROTEGIDA, false);
    const deHoy = datosDePlantilla(intlTag(locale), activo?.title ?? '');
    return crearNota(
      'text',
      { data: datos },
      rellenarPlantilla(origen.title ?? '', deHoy, false),
      rellenarPlantilla(origen.content ?? '', deHoy, true),
    );
  };

  // --- El adjunto que se quita ----------------------------------------------
  const datosDeAhora = useUltimo(
    (id: string) => claro[id]?.data ?? notes.find((n) => n.id === id)?.data ?? {},
  );
  const quitarAdjunto = (note: Note, a: NoteAttachment) => {
    const datos = datosDeAhora.current(note.id);
    const lista = adjuntosDe({ data: datos });
    const sitio = lista.findIndex((x) => x.id === a.id);
    if (sitio < 0) return;
    void editarNota(
      note.id,
      { data: { ...datos, attachments: lista.filter((x) => x.id !== a.id) } },
      {
        aviso: {
          titulo: t('note.attachmentRemoved', { name: a.name }),
          // Sobre los datos de AHORA: mientras tanto pueden haber llegado otros archivos.
          deshacer: async () => {
            const hoy = datosDeAhora.current(note.id);
            const otros = adjuntosDe({ data: hoy }).filter((x) => x.id !== a.id);
            await ultimas.current?.editar(
              note.id,
              { data: { ...hoy, attachments: otros.toSpliced(sitio, 0, a) } },
              { historial: false },
            );
          },
        },
      },
    );
  };

  // --- Bloquear el cuaderno cifrado -----------------------------------------

  /**
   * Cierra el editor abierto y espera a lo que quede por guardar. `false` si algo no llega
   * (sin red, un conflicto) o si se ha vuelto a escribir mientras tanto.
   */
  const asentar = useCallback(async (): Promise<boolean> => {
    const editor = () =>
      document.querySelector<HTMLElement>('[data-note-id] [contenteditable="true"]');
    // Un título a medio cambiar se guarda al soltarlo.
    if (enCampoDeTexto(document.activeElement)) (document.activeElement as HTMLElement).blur();
    const id = editor()?.closest<HTMLElement>('[data-note-id]')?.dataset.noteId;
    // La tarjeta guarda su borrador al desmontarse.
    if (id) setReinicios((r) => ({ ...r, [id]: (r[id] ?? 0) + 1 }));
    for (let i = 0; i < 100; i++) {
      await new Promise((seguir) => setTimeout(seguir, i === 0 ? 0 : 100));
      const enMarcha = [...edicionesRef.current.values()];
      if (enMarcha.length > 0) {
        if (enMarcha.every((e) => e.notice)) return false;
        continue;
      }
      // Una nota vacía se vuelve a abrir sola en el árbol: ahí no hay nada que guardar.
      const abierto = editor();
      if (!abierto?.textContent?.trim() && !abierto?.querySelector('img, table, input'))
        return true;
    }
    return false;
  }, []);

  const cifradoAbierto = Boolean(activo?.encrypted && clave);
  // Lo escrito en la captura de un cifrado no se guarda en ningún sitio: bloquear lo perdería.
  const borradorCifrado = useRef(false);
  useEffect(() => {
    borradorCifrado.current = false;
  }, [activo?.id, bloqueado]);
  useAutobloqueo(cifradoAbierto ? autobloqueo : 0, async () => {
    const enMedio = () =>
      migrando || importando || loteOcupado || conflicto !== null || borradorCifrado.current;
    const llave = claveRef.current;
    if (enMedio() || !(await asentar()) || enMedio()) return false;
    if (claveRef.current !== llave) return true;
    bloquear();
    toast.notify({ tone: 'info', title: t('crypto.autoLocked') });
    return true;
  });

  const puedeEscribir =
    Boolean(activo) && !offline && !activo?.read_only && !bloqueado && !migrando;
  /** «Crear la nota «…»» de «Ir a»: en el cuaderno abierto o, si no se puede, en el día de hoy. */
  const [recienCreada, setRecienCreada] = useState<string | null>(null);
  const abrirNueva = (nueva: Note) => {
    // Un filtro puesto, o el tablero, la esconderían nada más crearla.
    setFiltro('');
    setFiltroEstado(null);
    setEnfoque('all');
    setFueraDelTablero(true);
    setVista('notebook');
    setVistaDiario('day');
    llegada.current = nueva.id;
    setSeleccionada(nueva.id);
    // «Ir a» devuelve el foco al cerrarse; el editor abierto antes lo perdería, y se cerraría.
    setTimeout(() => setRecienCreada(nueva.id), 60);
  };
  const crearDesdeIrA = async (titulo: string): Promise<boolean> => {
    if (puedeEscribir && activo) {
      const nueva = await nuevaNota('text', {}, titulo);
      if (typeof nueva === 'boolean') return nueva;
      abrirNueva(nueva);
      return true;
    }
    try {
      const hoy = diaLocal();
      const nb = await api.dailyNotebook(hoy, tituloDia(hoy), false);
      const nueva = await api.createNote(
        nb.id,
        conClientId({ kind: 'text', title: titulo }, crypto.randomUUID()),
      );
      setNotebooks((prev) => (prev.some((n) => n.id === nb.id) ? prev : [...prev, nb]));
      setActivo(nb);
      abrirNueva(nueva);
      return true;
    } catch {
      toast.notify({ tone: 'danger', title: t('note.saveFailed') });
      return false;
    }
  };
  const varias = useVariasNotas({
    t,
    activo,
    notes,
    claro,
    puedeEscribir,
    publicBase,
    conCifrado,
    versiones,
    leerOtra,
    setNotes,
    setClaro,
    historial,
    tocarHistorial,
    avisarConDeshacer,
    confirmar,
    asentar,
  });

  // --- Varias notas a la vez (SeleccionDeNotas) -----------------------------
  // Las marcadas que se ven: lo que cuenta la barra es a lo que afecta.
  const elegidas = eligiendo ? notasVisibles.filter((n) => eligiendo.has(n.id)) : [];
  /** Las que enseñan la selección y el tablero: las visibles, en su orden y en claro. */
  const notasDeLista =
    eligiendo || etiquetaTablero
      ? ordenarNotas(
          notasEnClaro.filter((n) => notasVisibles.some((v) => v.id === n.id)),
          orden,
          locale,
        )
      : [];
  const juntarElegidas = async () => {
    const lista = notasDeLista.flatMap((n) =>
      eligiendo?.has(n.id) ? (notes.find((x) => x.id === n.id) ?? []) : [],
    );
    setLoteOcupado(true);
    try {
      if (await varias.juntar(lista)) setMarcadas(null);
    } finally {
      setLoteOcupado(false);
    }
  };
  /** Hace algo con cada una, vuelve a leer el cuaderno y dice cuántas no han podido. */
  const enLote = async (lista: readonly Note[], hacer: (n: Note) => Promise<unknown>) => {
    if (!activo) return [];
    const id = activo.id;
    setLoteOcupado(true);
    try {
      const { hechos, fallidos } = await enTandas(lista, hacer);
      const reales = await api.listNotes(id).catch(() => null);
      if (reales && activeId.current === id) setNotes(reales);
      if (fallidos.length > 0)
        toast.notify({ tone: 'danger', title: t('select.failed', { count: fallidos.length }) });
      return hechos;
    } finally {
      setLoteOcupado(false);
    }
  };
  const moverElegidas = async (destino: Notebook) => {
    const origen = activo;
    if (!origen) return;
    // Lo agrupado bajo una nota va con ella: moverlo aparte lo sacaría de su grupo.
    const padres = new Map(notes.map((n) => [n.id, n.group_id]));
    const vaConOtra = (n: Note) => {
      for (let g = n.group_id; g; g = padres.get(g)) if (eligiendo?.has(g)) return true;
      return false;
    };
    const hechas = await enLote(
      elegidas.filter((n) => !vaConOtra(n)),
      (n) => api.moveNoteToNotebook(n.id, destino.id),
    );
    void cargarArbol();
    if (hechas.length === 0) return;
    setMarcadas(null);
    const mover = async (a: string, volver: boolean) => {
      const { fallidos, errores } = await enTandas(hechas, async (n) => {
        await api.moveNoteToNotebook(n.id, a);
        if (volver) await api.moveNote(n.id, sitioDe(n));
      });
      const reales = await api.listNotes(origen.id);
      if (activeId.current === origen.id) setNotes(reales);
      void cargarArbol();
      if (fallidos.length > 0) throw errores[0];
    };
    const paso = historial.current.registrar({
      etiqueta: t('history.move'),
      deshacer: () => mover(origen.id, true),
      rehacer: () => mover(destino.id, false),
    });
    tocarHistorial();
    avisarConDeshacer(t('select.moved', { count: hechas.length, name: destino.title }), paso);
  };
  const eliminarElegidas = async () => {
    const origen = activo?.id;
    const libres = elegidas.filter((n) => !estaProtegida(claro[n.id]?.data ?? n.data));
    if (libres.length < elegidas.length)
      toast.notify({
        tone: 'warning',
        title: t('select.protectedKept', { count: elegidas.length - libres.length }),
      });
    const hechas = await enLote(libres, (n) => api.deleteNote(n.id));
    if (hechas.length === 0) return;
    setMarcadas(null);
    const repetir = async (hacer: (id: string) => Promise<unknown>) => {
      const { fallidos, errores } = await enTandas(hechas, (n) => hacer(n.id));
      if (origen && activeId.current === origen) setNotes(await api.listNotes(origen));
      if (fallidos.length > 0) throw errores[0];
    };
    const paso = historial.current.registrar({
      etiqueta: t('history.delete'),
      deshacer: () => repetir(api.restoreNote),
      rehacer: () => repetir(api.deleteNote),
    });
    tocarHistorial();
    avisarConDeshacer(t('select.trashed', { count: hechas.length }), paso);
  };
  /** Pone un estado en las elegidas; deshacer devuelve a cada una el suyo de ESA etiqueta. */
  const etiquetarElegidas = async (tagId: string, stateId: string | null) => {
    const origen = activo?.id;
    const antes = new Map(elegidas.map((n) => [n.id, estadoDe(n, tagId)]));
    const hechas = await enLote(
      elegidas.filter((n) => antes.get(n.id) !== stateId),
      (n) => api.setNoteState(n.id, tagId, stateId),
    );
    if (hechas.length === 0) return;
    const repetir = async (cual: (id: string) => string | null) => {
      const { fallidos, errores } = await enTandas(hechas, (n) =>
        api.setNoteState(n.id, tagId, cual(n.id)),
      );
      if (origen && activeId.current === origen) setNotes(await api.listNotes(origen));
      if (fallidos.length > 0) throw errores[0];
    };
    const paso = historial.current.registrar({
      etiqueta: t('history.tag'),
      deshacer: () => repetir((id) => antes.get(id) ?? null),
      rehacer: () => repetir(() => stateId),
    });
    tocarHistorial();
    avisarConDeshacer(t('select.tagged', { count: hechas.length }), paso);
  };
  const fijarElegidas = async (pinned: boolean) => {
    const lista = elegidas.filter((n) => n.pinned !== pinned);
    setLoteOcupado(true);
    try {
      await enTandas(lista, (n) => editarNota(n.id, { pinned }, { historial: false }));
    } finally {
      setLoteOcupado(false);
    }
    const poner = (v: boolean) => async () => {
      await enTandas(lista, async (n) =>
        ultimas.current?.editar(n.id, { pinned: v }, { historial: false }),
      );
    };
    historial.current.registrar({
      etiqueta: t('history.edit'),
      deshacer: poner(!pinned),
      rehacer: poner(pinned),
    });
    tocarHistorial();
  };

  // Abrir un resultado (búsqueda, fijadas, recordatorios) sin recargar la página: el
  // cuaderno y la nota, como un enlace interno. Siempre lo atiende: seguir el enlace
  // recargaría la app para acabar en la misma lista de cuadernos.
  const abrirHit = useCallback(
    (h: { id: string; notebook_id: string }): boolean => {
      navegarA({ notebook: h.notebook_id, note: h.id });
      return true;
    },
    [navegarA],
  );

  useEffect(() => {
    if (!ancla || !seleccionada || !notes.some((n) => n.id === seleccionada)) return;
    // Al siguiente pintado, que es cuando el `id` del título existe en el DOM.
    const id = requestAnimationFrame(() => {
      document.getElementById(`h-${ancla}`)?.scrollIntoView({ block: 'start', behavior: 'smooth' });
      setAncla(null);
    });
    return () => cancelAnimationFrame(id);
  }, [ancla, seleccionada, notes]);
  // Un cuaderno del que no ha llegado nada: el error, no el vacío ni las del anterior.
  const sinNotas = !cargandoNotas && falloNotas !== null && falloNotas === activo?.id;
  const notaSeleccionada = enArbol
    ? (notasVisibles.find((n) => n.id === seleccionada) ?? null)
    : null;

  // Un día y un cuaderno en lista son PÁGINAS: su título lo escribe la página y sus
  // acciones caben al lado, sin barra encima. La barra se queda donde las notas ocupan
  // todo el ancho (columnas, lienzo libre, árbol) y en un cuaderno cifrado, que
  // necesita a la vista el botón del candado.
  const enDia =
    vista === 'notebook' &&
    !!activo &&
    !activo.encrypted &&
    !eligiendo &&
    !etiquetaTablero &&
    (Boolean(activo.daily_date) || activo.layout === 'list');

  // --- Modo concentración ---------------------------------------------------
  const puedeConcentrarse =
    vista === 'notebook' &&
    Boolean(activo) &&
    !bloqueado &&
    !eligiendo &&
    !sinNotas &&
    // En la semana y el mes no hay notas abiertas, y en un árbol hace falta una.
    !(activo?.daily_date && vistaDiario !== 'day') &&
    !(enArbol && !notaSeleccionada);
  useEffect(() => {
    if (concentrado && !puedeConcentrarse) setConcentrado(false);
  }, [concentrado, puedeConcentrarse]);
  useMobileBack(concentrado, () => setConcentrado(false), { nivel: 1 });
  const alternarConcentracion = useUltimo((si = !concentrado): boolean => {
    if (si === concentrado || (si && !puedeConcentrarse)) return false;
    setConcentrado(si);
    // Escribiendo, el cursor no se mueve. Si no, el foco estaba en un botón que se esconde.
    requestAnimationFrame(() => {
      if (enCampoDeTexto(document.activeElement)) return;
      document.querySelector<HTMLElement>(si ? '[data-notes-salir]' : '[data-notes-mas]')?.focus();
    });
    return true;
  });
  useEffect(() => {
    const alAtajo = (e: KeyboardEvent) => {
      if (!(e.metaKey || e.ctrlKey) || !e.shiftKey || e.altKey) return;
      if (e.key.toLowerCase() !== 'f' || haySuperposicionAbierta()) return;
      if (alternarConcentracion.current()) e.preventDefault();
    };
    // Escape, el último: el editor, un menú o un diálogo tienen antes el suyo.
    const alEscape = (e: KeyboardEvent) => {
      if (e.key !== 'Escape' || e.defaultPrevented) return;
      if (enCampoDeTexto(e.target) || haySuperposicionAbierta()) return;
      if (alternarConcentracion.current(false)) e.preventDefault();
    };
    document.addEventListener('keydown', alAtajo, true);
    document.addEventListener('keydown', alEscape);
    return () => {
      document.removeEventListener('keydown', alAtajo, true);
      document.removeEventListener('keydown', alEscape);
    };
  }, [alternarConcentracion]);

  // --- Dónde se dejó cada cuaderno ------------------------------------------
  // En memoria y por esta sesión. Llegar a una nota concreta, o un filtro, mandan más.
  const lienzoRef = useRef<HTMLDivElement>(null);
  const posiciones = useRef(new Map<string, number>());
  // El cuaderno cuya posición ya se ha repuesto: hasta entonces no se apunta la de ahora,
  // que al cambiar de cuaderno es un cero de paso.
  const repuesto = useRef<string | null>(null);
  const hayFiltro = filtro.trim() !== '' || filtroEstado !== null || enfoque !== 'all';
  const recordable =
    vista === 'notebook' &&
    activo &&
    cuadernoLeido === activo.id &&
    !cargandoNotas &&
    !bloqueado &&
    !eligiendo &&
    !enArbol
      ? activo.id
      : null;
  useLayoutEffect(() => {
    repuesto.current = null;
    const caja = lienzoRef.current;
    if (!recordable || !caja) return;
    const deVuelta = volviendo.current;
    volviendo.current = false;
    const aUnaNota =
      !deVuelta && (ancla !== null || (seleccionada && llegada.current === seleccionada));
    const sitio = aUnaNota || hayFiltro ? 0 : (posiciones.current.get(recordable) ?? 0);
    let cuadro = 0;
    let quedan = 30;
    const ir = () => {
      if (sitio > 0) caja.scrollTop = sitio;
      // Lo cifrado se abre un momento después: hasta entonces no hay a dónde bajar.
      if (caja.scrollTop < sitio - 1 && quedan-- > 0) cuadro = requestAnimationFrame(ir);
      else repuesto.current = recordable;
    };
    ir();
    return () => cancelAnimationFrame(cuadro);
    // Solo al llegar al cuaderno, no cada vez que se filtra o se elige una nota.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [recordable]);
  const anotarPosicion = (e: Event) => {
    const id = repuesto.current;
    if (!id || id !== recordable || hayFiltro || e.target !== e.currentTarget) return;
    const mapa = posiciones.current;
    mapa.delete(id);
    mapa.set(id, (e.currentTarget as HTMLElement).scrollTop);
    if (mapa.size > 20) mapa.delete([...mapa.keys()][0]!);
  };

  /** Una nota de «Archivos del cuaderno»: se quita lo que la escondería y se va a ella. */
  const irANota = (id: string) => {
    setDialogo(null);
    if (!notasVisibles.some((n) => n.id === id)) {
      setFiltro('');
      setFiltroEstado(null);
      setEnfoque('all');
      cambiarOcultarTerminadas(false);
    }
    setFueraDelTablero(true);
    setVistaDiario('day');
    llegada.current = id;
    setSeleccionada(id);
    requestAnimationFrame(() =>
      document
        .querySelector(`[data-note-id="${CSS.escape(id)}"]`)
        ?.scrollIntoView({ block: 'nearest' }),
    );
  };

  const barraDe = (variante: 'barra' | 'dia') =>
    activo ? (
      <BarraDeCuaderno
        t={t}
        notebook={activo}
        tags={tags}
        filtro={filtro}
        filtroEstado={filtroEstado}
        bloqueado={bloqueado}
        offline={offline}
        onFiltro={setFiltro}
        onFiltroEstado={setFiltroEstado}
        aLaVista={{ count: notasVisibles.length, total: enfocadas.length }}
        onDialogo={setDialogo}
        puedeReemplazar={puedeEscribir && notes.length > 0}
        {...(puedeConcentrarse
          ? { onConcentrarse: () => void alternarConcentracion.current(true) }
          : {})}
        favorito={favoritos.includes(activo.id)}
        onFavorito={() => alternarFavorita(activo)}
        orden={orden}
        onOrden={cambiarOrden}
        onNueva={() => void crearNota('text')}
        onAjustes={() => setAjustes({ nb: activo })}
        onBorrarCuaderno={eliminar(activo)}
        {...(!offline && !reordenandoCuadernos && puedeMoverCuaderno(activo)
          ? { onMoverCuaderno: () => setCuadernoAMover(activo) }
          : {})}
        {...(activo.owner_sub === user.id && !offline
          ? {
              compartir: {
                rotulo: translate(locale, 'sharePeople.open'),
                onClick: () =>
                  setCompartirCon({
                    endpoint: withBase(
                      import.meta.env.BASE_URL,
                      `/api/people?notebook=${encodeURIComponent(activo.id)}`,
                    ),
                    nombre: activo.title,
                    niveles: ['read', 'write'],
                  }),
              },
            }
          : {})}
        deshacer={historial.current.siguienteDeshacer?.etiqueta ?? null}
        rehacer={historial.current.siguienteRehacer?.etiqueta ?? null}
        onDeshacer={() => void deshacer()}
        onRehacer={() => void rehacer()}
        onExportar={(formato, ver) => exportar(activo.id, formato, ver)}
        atras={nombreDeLugar(atras)}
        adelante={nombreDeLugar(adelante)}
        onAtras={() => irAlLugar.current(atras)}
        onAdelante={() => irAlLugar.current(adelante)}
        onIrA={() => setIrA(true)}
        {...(offline || bloqueado || migrando || activo.read_only || notes.length === 0
          ? {}
          : { onSeleccionar: () => setMarcadas(new Set()) })}
        {...(bloqueado || etiquetaTablero || !tags[0]
          ? {}
          : { onTablero: () => verTablero(tableros[activo.id] ?? tags[0]!.id) })}
        {...(offline || duplicando || activo.daily_date
          ? {}
          : { onDuplicar: () => void duplicarElCuaderno(activo) })}
        onDesbloquear={() => setPidiendoClave(true)}
        onBloquear={bloquear}
        variante={variante}
      />
    ) : null;

  return (
    <>
      {confirmacion}
      {importacionIncierta ? (
        <div
          role="alert"
          class="text-warning-text flex flex-wrap items-center gap-2 px-4 py-2 text-sm"
        >
          <span>{t('import.resultUnknown')}</span>
          <Button
            variant="ghost"
            size="xs"
            disabled={importando}
            onClick={() => void cargarArbol()}
          >
            {t('import.reviewNotebooks')}
          </Button>
          <Button
            variant="ghost"
            size="xs"
            disabled={importando}
            onClick={() => {
              generacionVistaPrevia.current++;
              const revisada = { ...importacionIncierta, revisada: true };
              importacionInciertaRef.current = revisada;
              setImportacionIncierta(revisada);
              setVistaPrevia(importacionIncierta.vista);
            }}
          >
            {t('import.reviewedReopen')}
          </Button>
        </div>
      ) : null}
      {cola.length > 0 || errorCola ? (
        <div role="status" class="text-text-muted flex items-center gap-2 px-4 py-2 text-sm">
          <span>{t(errorCola ? 'note.saveFailed' : 'capture.replayPaused')}</span>
          <Button variant="ghost" size="xs" onClick={() => void refrescarCola()}>
            {t('common.retry')}
          </Button>
        </div>
      ) : null}
      {bloqueado && buscando === cryptoScope ? (
        <p role="status" class="text-text-muted px-4 py-2 text-sm">
          {tc('vault.gateOpeningBody')}
        </p>
      ) : null}
      {migrando && (migracion?.estado === 'pending' || migracion?.estado === 'failed') ? (
        <p role="status" class="text-text-muted px-4 py-2 text-sm">
          {t(migracion.estado === 'failed' ? 'crypto.migrationFailed' : 'crypto.migrating')}
        </p>
      ) : null}
      {/* La topbar global la pinta la Sytue Shell: el AppShell ocupa el resto. */}
      <AppShell
        topbar={null}
        // Concentrarse es una clase y no otro árbol: el editor abierto no se vuelve a montar.
        class={cx('h-[calc(100dvh-var(--spacing-topbar))]!', concentrado && 'notes-concentrado')}
        sidebar={sidebar}
        // El título lo escribe la página una sola vez: en un día, en un
        // cuaderno en lista y en Tareas, Fijadas, Buscar, Archivo y Papelera. Aquí solo
        // va el del cuaderno que tiene barra (columnas, lienzo libre, árbol, cifrado).
        {...(vista === 'notebook' && activo && !enDia ? { title: activo.title } : {})}
        {...(enArbol && activo
          ? {
              secondaryPanelResize: { label: activo.title, storageKey: 'sytue.notes.panel-width' },
              secondaryPanel: (
                <NoteTree
                  t={t}
                  locale={locale}
                  notes={notasVisibles}
                  cargando={cargando}
                  onReintentar={sinNotas ? () => setIntentoNotas((n) => n + 1) : undefined}
                  claro={claro}
                  bloqueado={bloqueado}
                  soloLectura={offline || activo?.read_only === true || migrando}
                  seleccionada={seleccionada}
                  onSelect={setSeleccionada}
                  onNueva={() => void crearNota('text')}
                  onQuitarFiltro={quitarFiltro}
                  onNuevaDentro={(padre) => void crearNota('text', { group_id: padre.id })}
                  onSacar={(n) =>
                    moverNota(n.id, {
                      x: n.x,
                      y: n.y,
                      col: n.col,
                      position: n.position,
                      group_id: null,
                    })
                  }
                  onToggle={(n, collapsed) => void editarNota(n.id, { collapsed })}
                  // Renombrar es `editarNota` con el título y nada más: esa función ya
                  // respeta el cifrado del cuaderno —en uno cifrado el título viaja
                  // DENTRO del paquete, no en la columna—, pinta optimista y deja el
                  // paso registrado para deshacer.
                  onRenombrar={(n, titulo) => void editarNota(n.id, { title: titulo })}
                  onDuplicate={duplicarNota}
                  {...(activo && !activo.encrypted && notebooks.length > 1
                    ? { onMoveTo: setNotaAMover }
                    : {})}
                  {...(activo && !activo.encrypted ? { onExport: setNotaAExportar } : {})}
                  onTogglePin={(n) => void editarNota(n.id, { pinned: !n.pinned })}
                  {...(activo && !activo.encrypted
                    ? {
                        onShare: (n: Note) => {
                          setNotaACompartir(n);
                          setSelector({ origen: 'rooms', para: 'compartir' });
                        },
                      }
                    : {})}
                  onTags={setNotaAEtiquetar}
                  onBacklinks={setNotaConEnlaces}
                  onInfo={setNotaConInfo}
                  onCopiarEnlace={(n) =>
                    void copiarDeNota(urlDeNota(publicBase, n.notebook_id, n.id), 'note.linkCopied')
                  }
                  onCopiarTexto={(n) =>
                    void textoParaCopiar(
                      claro[n.id]?.title ?? n.title ?? '',
                      claro[n.id]?.content ?? n.content ?? '',
                    ).then((texto) => copiarDeNota(texto, 'note.textCopied'))
                  }
                  onVersions={setNotaConVersiones}
                  onDelete={borrarNota}
                  onIcon={setNotaAConfigurarIcono}
                  recordatorios={recordatorios}
                  {...(offline ? {} : { onReminder: setNotaARecordar })}
                  compartir={compartirNota}
                />
              ),
              detailOpen: Boolean(notaSeleccionada),
              onBack: () => setSeleccionada(null),
            }
          : {})}
      >
        <div
          class="flex h-full min-h-0 flex-col"
          style={{ '--notes-texto': TAMANOS_DE_TEXTO[tamano] }}
        >
          {offline ? (
            <p class="bg-warning-bg text-warning-text px-4 py-1.5 text-base" role="status">
              {t('common.offline')}
            </p>
          ) : null}

          {vista === 'notebook' && activo && !offline ? (
            <FranjaPeticion
              endpoint={`/api/edit-requests?id=${encodeURIComponent(activo.id)}`}
              soloLectura={activo.read_only === true}
              puedeConceder={activo.owner_sub === user.id}
              pedida={activo.edit_requested === true}
              mensaje={translate(locale, 'readOnly.sharedWithYou', { name: activo.title })}
              locale={locale}
              concedido="notes.access.granted"
              recurso={activo.id}
              alConceder={() => void cargarArbol()}
            />
          ) : null}

          {vista === 'notebook' && activo ? (
            <>
              {concentrado ? (
                <div data-notes-editor-tools class="flex shrink-0 justify-end px-3 py-2">
                  <Button
                    size="sm"
                    variant="ghost"
                    data-notes-salir
                    class="pointer-coarse:min-h-[max(44px,2.75rem)]"
                    leadingIcon={<Icon name="close" size={16} />}
                    onClick={() => void alternarConcentracion.current(false)}
                  >
                    {t('note.focusExit')}
                  </Button>
                </div>
              ) : null}
              {enDia || eligiendo ? null : barraDe('barra')}
              <div ref={lienzoRef} class="min-h-0 flex-1 overflow-auto" onScroll={anotarPosicion}>
                {/* En árbol el panel es UNA nota: ni captura ni filtros encima de ella
                    (las notas nuevas nacen en la lista de la izquierda). */}
                {enArbol || eligiendo || etiquetaTablero ? null : (
                  <NotebookDashboard
                    key={`${cryptoScope}:${bloqueado}`}
                    captureContainer={capturaHost}
                    pegarRef={pegarEnCaptura}
                    acciones={enDia ? barraDe('dia') : undefined}
                    t={t}
                    locale={locale}
                    notebook={activo}
                    notes={cargando ? [] : notes}
                    initialDraft={
                      activo.encrypted ? '' : (captureDraftsRef.current.get(activo.id) ?? '')
                    }
                    notasPropiasCargadas={!cargandoNotas && activo.owner_sub === user.id}
                    onDraft={(text) => {
                      // Un borrador cifrado sólo vive en la captura abierta: cerrar la
                      // clave o cambiar su ámbito desmonta también ese texto en claro.
                      if (!activo.encrypted) captureDraftsRef.current.set(activo.id, text);
                      else borradorCifrado.current = text.trim() !== '';
                    }}
                    disabled={activo.read_only === true || bloqueado || cargando || migrando}
                    openingDay={openingDay}
                    pendientes={cola.filter((c) =>
                      c.notebook_id
                        ? c.notebook_id === activo.id
                        : c.date !== undefined && c.date === activo.daily_date,
                    )}
                    onDescartar={(id) => void descartar(almacen, id).then(refrescarCola)}
                    enfoque={enfoque}
                    onEnfoque={setEnfoque}
                    hideFinished={ocultarTerminadas}
                    onHideFinished={cambiarOcultarTerminadas}
                    onDay={(date) => void abrirDia(date)}
                    onCarry={() => void abrirDia(diaLocal())}
                    onCapture={(input) =>
                      crearNota(input.kind ?? 'text', input, input.title ?? '', input.content ?? '')
                    }
                    onTemplate={(p) =>
                      crearNota('text', {}, t(`template.${p}`), contenidoPlantilla(p, t))
                    }
                    plantillas={plantillasPropias}
                    onPlantillaPropia={usarPlantilla}
                    vista={vistaDiario}
                    onVista={setVistaDiario}
                    {...(offline || activo.read_only || activo.encrypted
                      ? {}
                      : { onMoverADia: (id: string, dia: string) => void moverADia(id, dia) })}
                    version={versionDiario + notes.length}
                  />
                )}
                {/* En árbol lo dice la columna de las notas, que en el teléfono es lo que
                    se ve: dos veces el mismo error no. */}
                {sinNotas && !enArbol ? (
                  <FalloDePagina t={t} onReintentar={() => setIntentoNotas((n) => n + 1)} />
                ) : null}
                {eligiendo ? (
                  <SeleccionDeNotas
                    t={t}
                    titulo={activo.title}
                    notas={notasDeLista}
                    marcadas={eligiendo}
                    onMarcadas={setMarcadas}
                    onCerrar={() => setMarcadas(null)}
                    ocupado={loteOcupado}
                    onMover={
                      !activo.encrypted && notebooks.length > 1
                        ? () => setMoviendoLote(true)
                        : undefined
                    }
                    onEtiquetar={() => setEtiquetandoLote(true)}
                    onJuntar={() => void juntarElegidas()}
                    onFijar={(v) => void fijarElegidas(v)}
                    onEliminar={() => void eliminarElegidas()}
                  />
                ) : etiquetaTablero && cargando ? (
                  <EsqueletoCuaderno forma="tarjetas" />
                ) : etiquetaTablero ? (
                  <TableroDeNotas
                    t={t}
                    tag={etiquetaTablero}
                    tags={tags}
                    notas={notasDeLista}
                    soloLectura={offline || activo.read_only === true || migrando}
                    onEtiqueta={verTablero}
                    onMover={(n, estado) => void marcarEstado(n.id, etiquetaTablero.id, estado)}
                    onAbrir={(n) => {
                      llegada.current = n.id;
                      setSeleccionada(n.id);
                      setFueraDelTablero(true);
                    }}
                    onCerrar={() => verTablero(null)}
                  />
                ) : sinNotas && notes.length === 0 ? null : activo.daily_date &&
                  vistaDiario !== 'day' ? (
                  <DiasVista
                    t={t}
                    locale={locale}
                    date={activo.daily_date}
                    vista={vistaDiario}
                    version={versionDiario + notes.length}
                    onDay={(d) => {
                      setVistaDiario('day');
                      void abrirDia(d);
                    }}
                    onNota={(n) => navegarA({ notebook: n.notebook_id, note: n.id })}
                  />
                ) : enArbol && !notaSeleccionada && !(cargando && seleccionada) ? (
                  // Abierta desde un enlace o una tarea, la nota elegida aún no ha
                  // llegado: la hoja en gris (la carga del lienzo), no «elige una nota»
                  // para saltar a la nota un instante después. Como `lienzo.go`.
                  <div class="grid h-full place-items-center p-6">
                    {/* Como el panel vacío de Mail y de Contacts: la ilustración de la
                        casa, no un glifo de 40, y el botón de crear que la frase ofrece
                        («…o crea una nueva»). Era el único de los tres sin ninguno. */}
                    <EmptyState
                      title={t('tree.pick')}
                      description={t('tree.pickHint')}
                      spot="emptyNotes"
                      action={
                        <Button
                          variant="primary"
                          size="sm"
                          leadingIcon={<Icon name="plus" />}
                          onClick={() => void crearNota('text')}
                        >
                          {t('note.new')}
                        </Button>
                      }
                    />
                  </div>
                ) : (
                  <NoteCanvas
                    // Bloquear o cambiar de ámbito retira también la sesión local
                    // y los rangos del editor, aunque el foco siga en una herramienta.
                    key={`${cryptoScope}:${bloqueado}`}
                    reinicios={reinicios}
                    t={t}
                    // En árbol el panel principal es UNA nota a todo el ancho: la
                    // disposición de lista con una sola nota es exactamente eso, y
                    // así no hay una segunda tarjeta que mantener.
                    notebook={enArbol ? { ...activo, layout: 'list' } : activo}
                    llenar={enArbol}
                    notes={enArbol && notaSeleccionada ? [notaSeleccionada] : notasVisibles}
                    allNotes={notes}
                    ordenOcupado={reordenandoNotas}
                    onReorder={(cambios) => {
                      cambiarOrden('manual');
                      reordenarNotas(cambios);
                    }}
                    cargando={cargando}
                    onQuitarFiltro={enArbol ? undefined : quitarFiltro}
                    claro={claro}
                    bloqueado={bloqueado}
                    soloLectura={offline || activo?.read_only === true || migrando}
                    onCaptura={(c, pos) => void capturar(c, pos)}
                    onPegarLineas={(texto) => pegarEnCaptura.current?.(texto) ?? false}
                    seleccionada={seleccionada}
                    onSelect={setSeleccionada}
                    onChange={(id, patch, opts) => void editarNota(id, patch, opts)}
                    onMove={(id, pos) => {
                      cambiarOrden('manual');
                      moverNota(id, pos);
                    }}
                    onDelete={borrarNota}
                    onDuplicate={duplicarNota}
                    {...(activo && !activo.encrypted && notebooks.length > 1
                      ? { onMoveTo: setNotaAMover }
                      : {})}
                    {...(activo && !activo.encrypted && !activo.read_only && !offline
                      ? { onPostpone: setAPosponer }
                      : {})}
                    {...(activo && !activo.encrypted ? { onExport: setNotaAExportar } : {})}
                    onTogglePin={(n) => void editarNota(n.id, { pinned: !n.pinned })}
                    {...(activo && !activo.encrypted
                      ? {
                          onShare: (n: Note) => {
                            setNotaACompartir(n);
                            setSelector({ origen: 'rooms', para: 'compartir' });
                          },
                        }
                      : {})}
                    onTags={setNotaAEtiquetar}
                    onBacklinks={setNotaConEnlaces}
                    onInfo={setNotaConInfo}
                    onVersions={setNotaConVersiones}
                    onNuevaDentro={(padre) => void crearNota('text', { group_id: padre.id })}
                    onSacar={(n) =>
                      moverNota(n.id, {
                        x: n.x,
                        y: n.y,
                        col: n.col,
                        position: n.position,
                        group_id: null,
                      })
                    }
                    onIcon={setNotaAConfigurarIcono}
                    recordatorios={recordatorios}
                    {...(offline ? {} : { onReminder: setNotaARecordar })}
                    compartir={compartirNota}
                    onCreateFirst={() => void crearNota('text')}
                    {...(puedeEscribir
                      ? {
                          onDividir: (n: Note) => void varias.dividir(n.id),
                          onPasarCasillas: (n: Note) => void varias.pasarCasillas(n.id),
                          onQuitarAdjunto: quitarAdjunto,
                        }
                      : {})}
                    escribirEn={recienCreada}
                    estadoFiltrado={filtroEstado}
                    onFiltrarEstado={(s) => setFiltroEstado(filtroEstado === s ? null : s)}
                    {...(fuentesDeEnlace ? { enlaces: fuentesDeEnlace } : {})}
                    onNavigate={navegarA}
                    onNotaNueva={llevarANotaNueva}
                    {...(activo.encrypted || offline || activo.read_only
                      ? {}
                      : { onCrearEvento: (n: Note) => void crearEventoDeNota(n) })}
                    {...(activo.daily_date && !activo.encrypted && !offline && !activo.read_only
                      ? { onSoltarEnDia: (id: string, dia: string) => void moverADia(id, dia) }
                      : {})}
                    {...(!activo.encrypted && !offline && !activo.read_only
                      ? { onSoltarEnCuaderno: moverNotaACuaderno }
                      : {})}
                  />
                )}
                {activo.daily_date &&
                vistaDiario === 'day' &&
                !eligiendo &&
                !etiquetaTablero &&
                !concentrado ? (
                  <EsteDia
                    t={t}
                    locale={locale}
                    date={activo.daily_date}
                    onDay={(d) => void abrirDia(d)}
                    onNota={(n) => navegarA({ notebook: n.notebook_id, note: n.id })}
                  />
                ) : null}
              </div>
              {enArbol ? null : (
                <div
                  ref={setCapturaHost}
                  class="notes-capture-dock border-border-subtle bg-surface shrink-0 border-t empty:hidden"
                />
              )}
            </>
          ) : vista === 'search' ? (
            <PanelBusqueda
              // Otra consulta de entrada es otra búsqueda: se monta de nuevo con ella escrita.
              key={consulta}
              t={t}
              inicial={consulta}
              hashtags={hashtags}
              resultados={resultados}
              estado={estadoBusqueda}
              onBuscar={(q, archivados) => void buscar(q, archivados)}
              recientes={busquedas}
              onRecientes={(lista) => {
                setBusquedas(lista);
                guardarBusquedas(almacen, lista);
              }}
              colorDe={colorDeCuaderno}
              onAbrir={abrirHit}
            />
          ) : vista === 'pinned' ? (
            <PanelFijadas
              t={t}
              hits={fijadas}
              fallo={falloPagina === 'pinned'}
              onReintentar={verFijadas}
              puedeDesfijar={(h) =>
                !offline && notebooks.find((n) => n.id === h.notebook_id)?.read_only !== true
              }
              onDesfijar={(h) => void desfijar(h)}
              colorDe={colorDeCuaderno}
              onAbrir={abrirHit}
            />
          ) : vista === 'reminders' ? (
            <PanelRecordatorios
              t={t}
              recordatorios={notasConAviso && Object.values(recordatorios)}
              notas={
                // Lo que se puede leer aquí: las del cuaderno cifrado que esté abierto.
                new Map([
                  ...(notasConAviso ?? []),
                  ...notasEnClaro
                    .filter((n) => notasConAviso?.has(n.id))
                    .map((n) => [n.id, n] as const),
                ])
              }
              cuadernoDe={(id) => notebooks.find((n) => n.id === id)?.title ?? ''}
              colorDe={colorDeCuaderno}
              fallo={falloPagina === 'reminders'}
              onReintentar={verRecordatorios}
              onAbrir={abrirHit}
              onCambiar={setNotaARecordar}
            />
          ) : vista === 'archive' ? (
            <PanelArchivo
              t={t}
              cuadernos={raicesArchivadas(notebooks)}
              userId={user.id}
              onAbrir={(nb) => {
                setActivo(nb);
                setVista('notebook');
              }}
              onDesarchivar={(nb) => void archivar(nb, false)}
            />
          ) : vista === 'trash' ? (
            <PanelPapelera
              t={t}
              notes={papelera}
              fallo={falloPagina === 'trash'}
              onReintentar={verPapelera}
              onVaciar={() => {
                if (!papelera) return;
                void confirmar({
                  titulo: t('trash.emptyAll'),
                  mensaje: t('trash.emptyAllConfirm', { count: papelera.length }),
                  confirmLabel: t('trash.emptyAll'),
                  tone: 'danger',
                }).then(async (ok) => {
                  if (!ok) return;
                  const ids = papelera.map((n) => n.id);
                  const hechas = await Promise.allSettled(ids.map((id) => api.purgeNote(id)));
                  const fallidas = new Set(ids.filter((_, i) => hechas[i]?.status === 'rejected'));
                  setPapelera((p) => (p ?? []).filter((n) => fallidas.has(n.id)));
                  toast.notify(
                    fallidas.size === 0
                      ? { tone: 'success', title: t('trash.emptied', { count: ids.length }) }
                      : { tone: 'danger', title: t('trash.emptyFailed', { count: fallidas.size }) },
                  );
                });
              }}
              onRestore={(n) => {
                void api
                  .restoreNote(n.id)
                  .then(() => {
                    setPapelera((p) => (p ?? []).filter((x) => x.id !== n.id));
                    toast.notify({
                      tone: 'success',
                      title: t('trash.restored', {
                        name: n.notebook_title || t('notebook.untitled'),
                      }),
                      action: abrirDesdeAviso(n.notebook_id, n.id),
                    });
                    const id = activeId.current;
                    if (id === n.notebook_id)
                      void api
                        .listNotes(id)
                        .then((ns) => activeId.current === id && setNotes(ns))
                        .catch(() => undefined);
                  })
                  .catch(() => toast.notify({ tone: 'danger', title: t('trash.restoreFailed') }));
              }}
              onLeer={async (n) => {
                // Solo con su cuaderno abierto hay clave; y lo descifrado no sale de aquí.
                if (!n.content_cipher) return n;
                const llave = activeId.current === n.notebook_id ? claveRef.current : null;
                if (!llave) return n;
                const { claro: abierta } = await abrirContenidoNota(llave, n);
                const { content_cipher: _cifrado, ...resto } = n;
                return {
                  ...resto,
                  title: abierta.title,
                  content: abierta.content,
                  data: abierta.data ?? {},
                };
              }}
              onPurge={({ id }) => {
                void confirmar({
                  titulo: t('trash.purge'),
                  mensaje: t('trash.purgeConfirm'),
                  confirmLabel: t('trash.purge'),
                  tone: 'danger',
                }).then((ok) => {
                  if (!ok) return;
                  void api
                    .purgeNote(id)
                    .then(() => {
                      setPapelera((p) => (p ?? []).filter((n) => n.id !== id));
                      toast.notify({ tone: 'success', title: t('trash.emptied', { count: 1 }) });
                    })
                    .catch(() =>
                      toast.notify({ tone: 'danger', title: t('trash.emptyFailed', { count: 1 }) }),
                    );
                });
              }}
            />
          ) : vista === 'tasks' ? (
            <PanelTareas
              t={t}
              locale={locale}
              estado={estadoTareas}
              tareas={tareas}
              fallo={falloPagina === 'tasks'}
              onReintentar={() => verTareas(estadoTareas)}
              onEstado={verTareas}
              onAbrir={abrirTarea}
              onCambio={(x, patch) => void cambiarTarea(x, patch)}
              onPosponer={setAPosponer}
              onNueva={offline ? undefined : () => setNuevaTarea(true)}
              onManana={(x) => void posponer(x, desplazarDia(diaLocal(), 1))}
              onHoy={(x) => void posponer(x, diaLocal())}
              colorDe={colorDeCuaderno}
            />
          ) : vista === 'shared' ? (
            <PanelCompartidas
              t={t}
              locale={locale}
              notas={compartidas}
              fallo={falloPagina === 'shared'}
              onReintentar={verCompartidas}
              abierta={compartidaAbierta}
              onAbrir={setCompartidaAbierta}
              onCambio={(n, patch) => void editarCompartida(n, patch)}
            />
          ) : (
            <div class="grid h-full place-items-center p-6">
              <EmptyState
                title={t('empty.noNotebooks.title')}
                description={t('empty.noNotebooks.body')}
                spot="emptyNotes"
                action={
                  <Button onClick={() => setAjustes({ nb: null, parentId: null })}>
                    {t('sidebar.newNotebook')}
                  </Button>
                }
              />
            </div>
          )}
        </div>
      </AppShell>

      {dialogo === 'revision' && activo && !bloqueado && cuadernoLeido === activo.id ? (
        <Revision
          t={t}
          locale={locale}
          notas={notasEnClaro}
          onAbrir={irANota}
          onClose={() => setDialogo(null)}
          onSeleccionar={
            offline || migrando || activo.read_only
              ? undefined
              : (ids) => {
                  setDialogo(null);
                  setFiltro('');
                  setFiltroEstado(null);
                  setEnfoque('all');
                  cambiarOcultarTerminadas(false);
                  setVistaDiario('day');
                  setMarcadas(ids);
                }
          }
        />
      ) : null}
      {dialogo === 'archivos' && activo && !bloqueado ? (
        <ArchivosDelCuaderno
          t={t}
          locale={locale}
          notas={notasEnClaro}
          onAbrir={irANota}
          onClose={() => setDialogo(null)}
        />
      ) : null}
      {dialogo === 'reemplazar' && activo && !bloqueado ? (
        <ReemplazarEnCuaderno
          t={t}
          notas={notasEnClaro}
          onReemplazar={async (...a) => {
            setLoteOcupado(true);
            try {
              return await varias.reemplazar(...a);
            } finally {
              setLoteOcupado(false);
            }
          }}
          onClose={() => setDialogo(null)}
        />
      ) : null}
      {dialogo === 'tamano' ? (
        <UnaDeVarias
          t={t}
          titulo={t('note.textSize')}
          opciones={[
            ['s', t('note.textSmall')],
            ['m', t('note.textNormal')],
            ['l', t('note.textLarge')],
            ['xl', t('note.textLarger')],
          ]}
          valor={tamano}
          onElegir={(v) => {
            setTamano(v);
            guardarTamano(almacen, v);
          }}
          onClose={() => setDialogo(null)}
        />
      ) : null}
      {dialogo === 'autobloqueo' ? (
        <UnaDeVarias
          t={t}
          titulo={t('crypto.autoLock')}
          opciones={MINUTOS_DE_BLOQUEO.map((m) => [
            m,
            m === 0 ? t('crypto.autoLockNever') : t('crypto.autoLockAfter', { count: m }),
          ])}
          valor={autobloqueo}
          onElegir={(v) => {
            setAutobloqueo(v);
            guardarAutobloqueo(almacen, v);
          }}
          onClose={() => setDialogo(null)}
        />
      ) : null}
      {compartirCon ? (
        <CompartirConPersonas
          endpoint={compartirCon.endpoint}
          nombre={compartirCon.nombre}
          niveles={compartirCon.niveles}
          locale={locale}
          onClose={() => setCompartirCon(null)}
        />
      ) : null}
      {ajustes ? (
        <NotebookSettings
          t={t}
          notebook={ajustes.nb}
          parentId={ajustes.parentId ?? null}
          puedeCambiarAcceso={!ajustes.nb || puedeAdministrarCuaderno(ajustes.nb)}
          onClose={() => setAjustes(null)}
          onSave={guardarCuaderno}
          {...(ajustes.nb && puedeArchivar(ajustes.nb)
            ? {
                archivado: Boolean(ajustes.nb.archived_at),
                onArchive: () => {
                  const nb = ajustes.nb!;
                  setAjustes(null);
                  void archivar(nb, !nb.archived_at);
                },
              }
            : {})}
          {...(ajustes.nb && eliminar(ajustes.nb) ? { onDelete: eliminar(ajustes.nb)! } : {})}
        />
      ) : null}

      {/* Formato de la nota que se exporta. Los mismos cinco del cuaderno: no hay
          razón para que una nota suelta salga en menos sitios que su cuaderno. */}
      <Modal
        open={notaAExportar !== null}
        onClose={() => setNotaAExportar(null)}
        title={t('note.export')}
        size="sm"
      >
        <ul class="border-border divide-border/60 divide-y rounded-md border">
          {FORMATOS_EXPORT.map((f) => (
            <li key={f.id}>
              <button
                type="button"
                class="hover:bg-bg-subtle sytue-focus-ring-inner text-text flex w-full items-center justify-between px-3 py-2 text-left text-sm pointer-coarse:min-h-[max(44px,2.75rem)]"
                onClick={() => {
                  if (activo && notaAExportar) exportar(activo.id, f.id, f.ver, notaAExportar.id);
                  setNotaAExportar(null);
                }}
              >
                <span>{t(`export.${f.id}`)}</span>
                <span class="text-text-subtle text-xs uppercase">{f.id}</span>
              </button>
            </li>
          ))}
        </ul>
      </Modal>

      <RecordatorioModal
        t={t}
        nota={notaARecordar}
        actual={notaARecordar ? recordatorios[notaARecordar.id] : undefined}
        onClose={() => setNotaARecordar(null)}
        onSave={(input) => {
          if (notaARecordar) void guardarRecordatorio(notaARecordar, input);
        }}
        onRemove={() => {
          if (notaARecordar) void guardarRecordatorio(notaARecordar, null);
        }}
      />
      <AbrirRapido
        open={irA}
        t={t}
        cuadernos={notebooks}
        notas={notasEnClaro}
        buscar={api.search}
        recientes={recientes}
        aqui={
          vista === 'notebook'
            ? { cuaderno: activo?.id ?? null, nota: enArbol ? seleccionada : null }
            : { cuaderno: null, nota: null }
        }
        crearEn={
          offline
            ? null
            : puedeEscribir && activo
              ? activo.title || t('notebook.untitled')
              : tituloDia(diaLocal())
        }
        onCrear={crearDesdeIrA}
        onClose={() => setIrA(false)}
        onPick={(o) => {
          if (o.tipo === 'nota') {
            navegarA({ notebook: o.notebookId, note: o.id });
            return;
          }
          const nb = notebooks.find((n) => n.id === o.notebookId);
          if (nb) {
            setActivo(nb);
            setVista('notebook');
          }
        }}
      />

      <MoverNotaModal
        nota={notaAMover}
        cuadernos={cuadernosEnArbol(notebooks).filter((nb) => nb.id !== activo?.id)}
        onClose={() => setNotaAMover(null)}
        onPick={(destino) => {
          if (notaAMover && destino) moverACuaderno(notaAMover, destino);
          setNotaAMover(null);
        }}
        t={t}
      />
      <MoverNotaModal
        abierto={moviendoLote}
        cuadernos={cuadernosEnArbol(notebooks).filter((nb) => nb.id !== activo?.id)}
        onClose={() => setMoviendoLote(false)}
        onPick={(destino) => {
          setMoviendoLote(false);
          if (destino) void moverElegidas(destino);
        }}
        t={t}
      />
      <MoverNotaModal
        abierto={cuadernoAMover !== null}
        titulo={t('notebook.moveTo')}
        vacio={t('notebook.noTarget')}
        {...(cuadernoAMover?.parent_id ? { raiz: t('notebook.toRoot') } : {})}
        cifradosApagados={false}
        cuadernos={
          cuadernoAMover
            ? destinosDeCuaderno(
                cuadernosDelArbol(cuadernosEnArbol(notebooks), user.id),
                cuadernoAMover.id,
              )
            : []
        }
        onClose={() => setCuadernoAMover(null)}
        onPick={(destino) => {
          if (cuadernoAMover) moverUnCuadernoA(cuadernoAMover.id, destino?.id ?? null);
          setCuadernoAMover(null);
        }}
        t={t}
      />
      {pidiendoClave && cifradoActivo ? (
        <PassphraseDialog
          t={t}
          modo="abrir"
          params={cifradoActivo.crypto}
          onClose={() => setPidiendoClave(false)}
          onKey={(key, _params, _destino, bytes) => {
            if (cryptoScopeRef.current !== cryptoScope) {
              bytes.fill(0);
              return;
            }
            dejarDeBuscar();
            claveScope.current = cryptoScope;
            setClave(key);
            setPidiendoClave(false);
            void llaves.recordar(cifradoActivo, bytes);
          }}
        />
      ) : null}
      {volcadoCifradoPendiente ? (
        <PassphraseDialog
          t={t}
          modo="abrir"
          rekey
          params={volcadoCifradoPendiente.archivo.crypto}
          onClose={() => {
            generacionVistaPrevia.current++;
            setVolcadoCifradoPendiente(null);
          }}
          onKey={(claveOrigen, cryptoDestino, claveDestino, bytesDestino) => {
            const pendiente = volcadoCifradoPendiente;
            setVolcadoCifradoPendiente(null);
            if (!cryptoDestino || !claveDestino) return;
            void descifrarVolcadoCifrado(pendiente.archivo, claveOrigen).then(
              (vista) => {
                if (
                  importacionVigente.current &&
                  !importacionEnCurso.current &&
                  !importacionInciertaRef.current &&
                  generacionVistaPrevia.current === pendiente.generacion
                ) {
                  setVistaPrevia({
                    volcado: pendiente.volcado,
                    nombre: pendiente.nombre,
                    notebook: vista.notebook,
                    notas: vista.notasPreview,
                    descartadas: vista.descartadas,
                    cifrado: {
                      archivo: pendiente.archivo,
                      notas: vista.notasParaImportar,
                      descartadasPrevias: vista.descartadas,
                      claveDestino,
                      cryptoDestino,
                      bytesDestino,
                    },
                  });
                }
              },
              () => {
                if (
                  importacionVigente.current &&
                  generacionVistaPrevia.current === pendiente.generacion
                )
                  toast.notify({ tone: 'danger', title: t('import.failed') });
              },
            );
          }}
        />
      ) : null}

      {selector ? (
        <SuitePicker
          t={t}
          origen={selector.origen}
          onClose={() => {
            setSelector(null);
            setNotaACompartir(null);
          }}
          onPick={alElegirDeLaSuite}
        />
      ) : null}

      {editorEtiquetas ? (
        <TagsModal
          t={t}
          tags={tags}
          onClose={() => setEditorEtiquetas(false)}
          onSave={async (input, id) => {
            await api.saveTag(input, id);
            await releerEtiquetas();
          }}
          onDelete={async (id) => {
            await api.deleteTag(id);
            await releerEtiquetas();
          }}
        />
      ) : null}

      {notaAEtiquetar ? (
        <AplicarEtiquetas
          t={t}
          // La de ahora, no la de cuando se abrió: al poner un estado se ve puesto.
          estados={(notes.find((n) => n.id === notaAEtiquetar.id) ?? notaAEtiquetar).states ?? []}
          tags={tags}
          onClose={() => setNotaAEtiquetar(null)}
          onSet={(tagId, stateId) => void marcarEstado(notaAEtiquetar.id, tagId, stateId)}
        />
      ) : null}

      {etiquetandoLote ? (
        <AplicarEtiquetas
          t={t}
          // Los que llevan TODAS: pulsar uno puesto lo quita de todas.
          estados={(elegidas[0]?.states ?? []).filter((s) =>
            elegidas.every((n) => n.states?.some((x) => x.state_id === s.state_id)),
          )}
          tags={tags}
          ocupado={loteOcupado}
          onClose={() => setEtiquetandoLote(false)}
          onSet={(tagId, stateId) => void etiquetarElegidas(tagId, stateId)}
        />
      ) : null}

      {nuevaTarea ? (
        <NuevaTareaModal
          t={t}
          cuadernos={cuadernosEnArbol(notebooks).filter(
            (nb) => !nb.encrypted && !nb.read_only && !nb.daily_date,
          )}
          onClose={() => setNuevaTarea(false)}
          onCrear={crearTarea}
        />
      ) : null}

      {aPosponer ? (
        <PosponerModal
          t={t}
          abierto
          manana={desplazarDia(diaLocal(), 1)}
          onClose={() => setAPosponer(null)}
          onPick={(date) => void posponer(aPosponer, date)}
        />
      ) : null}

      {notaConEnlaces ? (
        <BacklinksPanel
          t={t}
          note={notasEnClaro.find((n) => n.id === notaConEnlaces.id) ?? notaConEnlaces}
          vecinas={notasEnClaro}
          onEnlazar={
            offline || activo?.read_only || migrando
              ? undefined
              : (de) =>
                  void editarNota(de.id, {
                    content: enlazarMenciones(
                      de.content ?? '',
                      notasEnClaro.find((n) => n.id === notaConEnlaces.id)?.title ?? '',
                      urlDeNota(publicBase, notaConEnlaces.notebook_id, notaConEnlaces.id),
                    ),
                  })
          }
          onAbrir={(n) => {
            setNotaConEnlaces(null);
            navegarA({ notebook: n.notebook_id, note: n.id });
          }}
          onClose={() => setNotaConEnlaces(null)}
        />
      ) : null}

      {notaConInfo ? (
        <NoteInfo
          t={t}
          locale={locale}
          note={notaConInfo}
          // Lo descifrado en memoria, si lo hay: una nota cifrada sin su claro no se
          // cuenta (`null`), y el diálogo lo dice en vez de enseñar un cero.
          titulo={claro[notaConInfo.id]?.title ?? notaConInfo.title ?? ''}
          contenido={
            claro[notaConInfo.id]?.content ??
            (notaConInfo.content_cipher ? null : (notaConInfo.content ?? ''))
          }
          cuaderno={notebooks.find((c) => c.id === notaConInfo.notebook_id)?.title ?? ''}
          onClose={() => setNotaConInfo(null)}
        />
      ) : null}

      {notaConVersiones ? (
        <VersionesNota
          t={t}
          locale={locale}
          note={notaConVersiones}
          clave={activo?.encrypted ? clave : null}
          ahora={(() => {
            const n = notasEnClaro.find((x) => x.id === notaConVersiones.id) ?? notaConVersiones;
            return { title: n.title ?? '', content: n.content ?? '' };
          })()}
          onRestaurar={(v) => restaurarVersion(notaConVersiones, v)}
          onClose={() => setNotaConVersiones(null)}
        />
      ) : null}

      {conflicto ? (
        <ConflictoNota
          t={t}
          mia={conflicto.mia}
          otra={conflicto.otraClaro}
          ocupado={resolviendo}
          onMia={() => void quedarmeConLaMia()}
          onOtra={() => adoptarLaOtra(conflicto)}
          onLasDos={() => void guardarLasDos()}
          onClose={() => setConflicto(null)}
        />
      ) : null}

      {vistaPrevia ? (
        <Modal
          open
          size="lg"
          title={t('import.label')}
          onClose={() => {
            generacionVistaPrevia.current++;
            setVistaPrevia(null);
          }}
          footer={
            <>
              {/* «Cancelar» fantasma, como en `ConfirmDialog`: relleno, competía con
                  «Importar». */}
              <Button
                variant="ghost"
                onClick={() => {
                  generacionVistaPrevia.current++;
                  setVistaPrevia(null);
                }}
              >
                {t('common.cancel')}
              </Button>
              <Button onClick={() => void confirmarImportacion()}>{t('import.action')}</Button>
            </>
          }
        >
          <div class="grid gap-3">
            <div class="grid gap-1">
              <p class="text-text flex items-center gap-2 text-lg font-semibold">
                {vistaPrevia.notebook.emoji ? (
                  <span aria-hidden="true">{vistaPrevia.notebook.emoji}</span>
                ) : null}
                {vistaPrevia.notebook.title || t('notebook.untitled')}
              </p>
              <p class="sytue-meta">
                {t('import.preview.count', { count: vistaPrevia.notas.length })}
              </p>
              {/* Lo que NO va a entrar se dice ANTES de importar, que es cuando
                  todavía se puede no hacerlo o ir a arreglar el fichero. */}
              {vistaPrevia.descartadas > 0 ? (
                <p class="text-warning-text text-base" role="alert">
                  {t('import.preview.discarded', { count: vistaPrevia.descartadas })}
                </p>
              ) : null}
            </div>
            <NotasSoloLectura t={t} notes={vistaPrevia.notas} />
          </div>
        </Modal>
      ) : null}

      {notaAConfigurarIcono ? (
        <IconPickerModal
          nota={notaAConfigurarIcono}
          onClose={() => setNotaAConfigurarIcono(null)}
          onPick={(icono) => {
            if (notaAConfigurarIcono) {
              const dataActual =
                claro[notaAConfigurarIcono.id]?.data ?? notaAConfigurarIcono.data ?? {};
              void editarNota(notaAConfigurarIcono.id, {
                data: { ...dataActual, icon: icono || undefined },
              });
            }
            setNotaAConfigurarIcono(null);
          }}
          t={t}
        />
      ) : null}
    </>
  );
}

/** Los diálogos que abre el «…» del cuaderno. */
type DialogoDeCuaderno = 'revision' | 'archivos' | 'reemplazar' | 'tamano' | 'autobloqueo';

/** Barra del cuaderno: crear, filtrar, ajustes y candado. */
function BarraDeCuaderno({
  t,
  notebook,
  tags,
  filtro,
  filtroEstado,
  orden,
  bloqueado,
  offline,
  onFiltro,
  onFiltroEstado,
  onOrden,
  onNueva,
  onBorrarCuaderno,
  onAjustes,
  onMoverCuaderno,
  compartir,
  onExportar,
  deshacer,
  rehacer,
  onDeshacer,
  onRehacer,
  onDesbloquear,
  onBloquear,
  atras,
  adelante,
  onAtras,
  onAdelante,
  onIrA,
  onSeleccionar,
  onTablero,
  onDuplicar,
  aLaVista,
  onDialogo,
  puedeReemplazar,
  onConcentrarse,
  favorito,
  onFavorito,
  variante = 'barra',
}: {
  t: ReturnType<typeof useT>;
  notebook: Notebook;
  tags: Tag[];
  filtro: string;
  filtroEstado: string | null;
  orden: Orden;
  bloqueado: boolean;
  offline: boolean;
  onFiltro: (v: string) => void;
  onFiltroEstado: (v: string | null) => void;
  onOrden: (v: Orden) => void;
  onNueva: () => void;
  onBorrarCuaderno?: (() => void) | undefined;
  onAjustes: () => void;
  /** «Mover cuaderno a…»; sin él (solo lectura, sin red) no se ofrece. */
  onMoverCuaderno?: () => void;
  /** «Compartir con personas»: solo su dueño. Con su rótulo, del catálogo común. */
  compartir?: { rotulo: string; onClick: () => void };
  /** Etiqueta de lo siguiente que se puede deshacer o rehacer; null si nada. */
  deshacer: string | null;
  rehacer: string | null;
  onDeshacer: () => void;
  onRehacer: () => void;
  onExportar: (formato: FormatoExport, ver: boolean) => void;
  onDesbloquear: () => void;
  onBloquear: () => void;
  /** Adónde llevan «Atrás» y «Adelante» (client/recorrido.ts); null si a ningún sitio. */
  atras: string | null;
  adelante: string | null;
  onAtras: () => void;
  onAdelante: () => void;
  /** «Ir a»: con el dedo no hay Ctrl+P que la abra. */
  onIrA: () => void;
  onSeleccionar?: () => void;
  onTablero?: () => void;
  onDuplicar?: () => void;
  /** Cuántas deja el filtro, y de cuántas. */
  aLaVista: { count: number; total: number };
  onDialogo: (d: DialogoDeCuaderno) => void;
  puedeReemplazar: boolean;
  /** «Modo concentración»; sin él (bloqueado, la semana) no se ofrece. */
  onConcentrarse?: () => void;
  favorito: boolean;
  onFavorito: () => void;
  /**
   * `barra`: la tira sobre el cuaderno. `dia`: en un día y en un cuaderno en lista no
   * hay tira —el título lo escribe la página— y lo mismo cabe en tres botones al lado.
   */
  variante?: 'barra' | 'dia';
}): JSX.Element {
  // En el teléfono, con la barra única, el nombre del cuaderno ya lo dice la barra de
  // la app (el `title` del AppShell): repetido en la franja eran dos títulos iguales
  // uno bajo otro, y las acciones caían a un segundo renglón. Por debajo de 768 el `h2`
  // se queda para el lector de pantalla y las acciones van solas, a la derecha: lo que
  // hace `repiteLaBarra` en `SectionHeader` y `RepiteLaBarra` en la franja nativa.
  const repiteLaBarra = useBarraUnica();
  const dedo = useDedo();
  // El filtro permanece abierto al pasar a otra herramienta o nota. Colapsarlo
  // en blur mueve el destino entre pointerdown y click, especialmente en móvil.
  // El mismo botón lo cierra y limpia la consulta sin perder su propio foco.
  const [filtrando, setFiltrando] = useState(false);
  const filtroAbierto = filtrando || Boolean(filtro);
  const estadoFiltrado = tags
    .flatMap((tag) => tag.states)
    .find((s) => filtroEstado !== null && s.id === filtroEstado);
  const controlFiltro = (
    <div
      role="group"
      aria-label={t('filter.placeholder')}
      class={cx(
        'inline-flex shrink-0 items-center gap-1',
        // Abierto, en el teléfono va en su propia línea, la última, a todo el ancho: con
        // los 176 px de escritorio el rótulo se leía «Filtrar las nota» (2026-12-20). Lo
        // demás de la barra se queda en la suya, sin moverse. La cuenta, debajo del campo.
        filtroAbierto &&
          cx(
            'max-sm:order-last max-sm:w-full max-sm:flex-wrap',
            variante === 'dia' ? 'sm:max-w-[50vw]' : 'sm:max-w-full',
          ),
      )}
    >
      <IconButton
        label={filtroAbierto ? t('common.close') : t('filter.placeholder')}
        aria-expanded={filtroAbierto}
        onClick={() => {
          if (filtroAbierto) {
            onFiltro('');
            setFiltrando(false);
          } else setFiltrando(true);
        }}
      >
        <Icon name={filtroAbierto ? 'close' : 'search'} size={16} />
      </IconButton>
      {filtroAbierto ? (
        <Input
          type="search"
          size="sm"
          value={filtro}
          // eslint-disable-next-line jsx-a11y/no-autofocus -- la lupa abre el campo y le entrega el foco
          autoFocus={filtrando}
          aria-label={t('filter.placeholder')}
          placeholder={t('filter.placeholder')}
          class="min-w-0 max-sm:flex-1 sm:w-36 pointer-coarse:min-h-[max(44px,2.75rem)]"
          onInput={(e) => onFiltro(e.currentTarget.value)}
          onKeyDown={(e) => {
            if (e.key !== 'Escape') return;
            e.preventDefault();
            e.stopPropagation();
            // La lupa es el mismo botón que el aspa: sigue ahí cuando el campo se va.
            e.currentTarget
              .closest('[role="group"]')
              ?.querySelector<HTMLElement>('button')
              ?.focus();
            onFiltro('');
            setFiltrando(false);
          }}
        />
      ) : null}
      <span
        role="status"
        class={cx(
          'sytue-meta whitespace-nowrap empty:sr-only',
          filtroAbierto && 'max-sm:w-full max-sm:px-1',
        )}
      >
        {filtro.trim() || filtroEstado ? t('filter.shown', aLaVista) : ''}
      </span>
    </div>
  );
  const rotuloMas = estadoFiltrado
    ? `${t('common.more')}. ${t('tags.filterBy')}: ${estadoFiltrado.name}`
    : t('common.more');
  const iconoMas = (
    <span class="relative inline-flex">
      <Icon name="ellipsis" size={16} />
      {estadoFiltrado ? (
        <span
          aria-hidden="true"
          class="bg-indicator absolute -top-1 -right-1 h-[8px] w-[8px] rounded-full"
        />
      ) : null}
    </span>
  );

  // Los tres menús, con un icono por disparador: la barra dice qué cuaderno es y deja
  // escribir; los rótulos («Orden propio», «Filtrar por etiqueta», «Exportar») la
  // convertían en una fila de texto azul más larga que el título.
  const itemsOrden = (close?: () => void) =>
    ORDENES.map((o) => (
      <MenuItem
        key={o}
        {...(orden === o ? { icon: <Icon name="check" size={16} /> } : {})}
        onClick={() => {
          close?.();
          onOrden(o);
        }}
      >
        {t(`orden.${o}`)}
      </MenuItem>
    ));
  const itemsEtiquetas = () => [
    <MenuItem key="todas" onClick={() => onFiltroEstado(null)}>
      {t('tags.filterBy')}: {t('filter.all')}
    </MenuItem>,
    ...tags.flatMap((tag) =>
      tag.states.map((s) => (
        <MenuItem
          key={s.id}
          onClick={() => onFiltroEstado(s.id ?? null)}
          icon={
            filtroEstado === s.id ? (
              <Icon name="check" size={16} />
            ) : (
              <span
                aria-hidden="true"
                class="inline-block h-2.5 w-2.5 rounded-full"
                style={{ background: colorDeUsuario(s.color) ?? s.color }}
              />
            )
          }
        >
          {tag.name}: {s.name}
        </MenuItem>
      )),
    ),
  ];
  const itemsAcciones = (cerrar: () => void) => (
    <>
      {deshacer ? (
        <MenuItem
          onClick={() => {
            cerrar();
            onDeshacer();
          }}
        >
          {t('history.undoOf', { action: deshacer })}
        </MenuItem>
      ) : null}
      {rehacer ? (
        <MenuItem
          onClick={() => {
            cerrar();
            onRehacer();
          }}
        >
          {t('history.redoOf', { action: rehacer })}
        </MenuItem>
      ) : null}
      {deshacer || rehacer ? <MenuSeparator /> : null}
      {atras !== null ? (
        <MenuItem
          onClick={() => {
            cerrar();
            onAtras();
          }}
        >
          <span class="block max-w-64 truncate">{`${t('nav.back')}: ${atras}`}</span>
        </MenuItem>
      ) : null}
      {adelante !== null ? (
        <MenuItem
          onClick={() => {
            cerrar();
            onAdelante();
          }}
        >
          <span class="block max-w-64 truncate">{`${t('nav.forward')}: ${adelante}`}</span>
        </MenuItem>
      ) : null}
      <MenuItem
        onClick={() => {
          cerrar();
          onIrA();
        }}
      >
        {t('quickOpen.title')}
      </MenuItem>
      <MenuSeparator />
      {onSeleccionar ? (
        <MenuItem
          onClick={() => {
            cerrar();
            onSeleccionar();
          }}
        >
          {t('select.start')}
        </MenuItem>
      ) : null}
      {onTablero ? (
        <MenuItem
          onClick={() => {
            cerrar();
            onTablero();
          }}
        >
          {t('board.open')}
        </MenuItem>
      ) : null}
      {puedeReemplazar ? (
        <MenuItem
          onClick={() => {
            cerrar();
            onDialogo('reemplazar');
          }}
        >
          {t('replaceAll.title')}
        </MenuItem>
      ) : null}
      {bloqueado ? null : (
        <MenuItem
          onClick={() => {
            cerrar();
            onDialogo('revision');
          }}
        >
          {t('notebook.review')}
        </MenuItem>
      )}
      {bloqueado ? null : (
        <MenuItem
          onClick={() => {
            cerrar();
            onDialogo('archivos');
          }}
        >
          {t('notebook.files')}
        </MenuItem>
      )}
      {onSeleccionar || onTablero || !bloqueado ? <MenuSeparator /> : null}
      {itemsOrden()}
      {tags.length > 0 ? <MenuSeparator /> : null}
      {tags.length > 0 ? itemsEtiquetas() : null}
      <MenuSeparator />
      <MenuItem
        onClick={() => {
          cerrar();
          onDialogo('tamano');
        }}
      >
        {t('note.textSize')}
      </MenuItem>
      {onConcentrarse ? (
        <MenuItem
          onClick={() => {
            cerrar();
            onConcentrarse();
          }}
        >
          {t('note.focusMode')}
        </MenuItem>
      ) : null}
      <MenuSeparator />
      {compartir ? (
        <MenuItem
          onClick={() => {
            cerrar();
            compartir.onClick();
          }}
        >
          {compartir.rotulo}
        </MenuItem>
      ) : null}
      {onMoverCuaderno ? (
        <MenuItem
          onClick={() => {
            cerrar();
            onMoverCuaderno();
          }}
        >
          {t('notebook.moveTo')}
        </MenuItem>
      ) : null}
      {onDuplicar ? (
        <MenuItem
          onClick={() => {
            cerrar();
            onDuplicar();
          }}
        >
          {t('notebook.duplicate')}
        </MenuItem>
      ) : null}
      <MenuItem
        onClick={() => {
          cerrar();
          onFavorito();
        }}
      >
        {t(favorito ? 'notebook.unfavourite' : 'notebook.favourite')}
      </MenuItem>
      {notebook.encrypted ? (
        <MenuItem
          onClick={() => {
            cerrar();
            onDialogo('autobloqueo');
          }}
        >
          {t('crypto.autoLock')}
        </MenuItem>
      ) : null}
      <MenuItem
        onClick={() => {
          cerrar();
          onAjustes();
        }}
      >
        {t('notebook.settings')}
      </MenuItem>
      {onBorrarCuaderno ? (
        <MenuItem
          danger
          onClick={() => {
            cerrar();
            onBorrarCuaderno();
          }}
        >
          {t('notebook.delete')}
        </MenuItem>
      ) : null}
      {/* La hoja de «?» (atajos-app.ts), también a la vista: quien no sabe que «?» la abre
          no la encuentra. Con el dedo no hay teclado al que enseñársela. */}
      {dedo ? null : (
        <>
          <MenuSeparator />
          <MenuItem
            onClick={() => {
              cerrar();
              abrirHojaDeAtajos();
            }}
          >
            {t('editor.shortcuts')}
          </MenuItem>
        </>
      )}
    </>
  );
  /* EXPORTAR ES UN DERECHO, no una opción escondida en los ajustes: el artículo 20 del
     RGPD da derecho a recibir los propios datos, y un derecho que hay que buscar en un
     modal se ejerce menos. Por eso tiene su botón, también en un día. */
  const exportar = (
    <MenuDeAcciones
      label={t('export.label')}
      align="end"
      trigger={(props) => (
        <IconButton {...props} label={t('export.label')}>
          <Glyph name="download" size={16} />
        </IconButton>
      )}
    >
      {FORMATOS_EXPORT.map((f) => (
        <MenuItem key={f.id} onClick={() => onExportar(f.id, false)}>
          {t(`export.${f.id}` as never)}
        </MenuItem>
      ))}
      <MenuSeparator />
      {/* Ver y descargar son dos cosas. Solo el PDF se abre en la pestaña: lo pinta el
          visor del navegador, que es un proceso aparte sin acceso a la página. El HTML
          lleva contenido del cuaderno y darle este origen sería darle el de la sesión. */}
      <MenuItem onClick={() => onExportar('pdf', true)}>{t('export.view')}</MenuItem>
    </MenuDeAcciones>
  );

  if (variante === 'dia') {
    return (
      <div class="contents" data-notes-editor-tools>
        {filtroAbierto || filtroEstado || !notebook.daily_date ? controlFiltro : null}
        {exportar}
        <MenuDeAcciones
          label={t('common.more')}
          align="end"
          trigger={(props) => (
            <IconButton {...props} label={rotuloMas} data-notes-mas>
              {iconoMas}
            </IconButton>
          )}
        >
          {itemsAcciones}
        </MenuDeAcciones>
      </div>
    );
  }

  return (
    <div
      data-notes-editor-tools
      class={cx(
        'notes-notebook-toolbar border-border-subtle flex shrink-0 flex-wrap items-center justify-between gap-3 border-b px-4 py-3 sm:px-6',
        repiteLaBarra && 'max-md:justify-end max-md:py-2',
      )}
    >
      <h2
        class={cx(
          'text-text flex min-w-0 flex-1 basis-40 items-center gap-2 text-lg font-semibold',
          repiteLaBarra && 'max-md:sr-only',
        )}
      >
        {notebook.emoji ? <span aria-hidden="true">{notebook.emoji}</span> : null}
        <span class="truncate" title={notebook.title}>
          {notebook.title}
        </span>
      </h2>
      <div class="flex min-w-0 flex-wrap items-center gap-1">
        {notebook.encrypted ? (
          <Button
            size="sm"
            variant="ghost"
            data-notes-editor-exit
            onClick={bloqueado ? onDesbloquear : onBloquear}
            leadingIcon={<Icon name="lock" size={16} />}
          >
            {bloqueado ? t('crypto.unlock') : t('crypto.lockNow')}
          </Button>
        ) : null}
        {controlFiltro}
        {exportar}
        <MenuDeAcciones
          label={t('common.more')}
          align="end"
          trigger={(props) => (
            <IconButton {...props} label={rotuloMas} data-notes-mas>
              {iconoMas}
            </IconButton>
          )}
        >
          {itemsAcciones}
        </MenuDeAcciones>
        <Button
          size="sm"
          class="ms-2"
          disabled={bloqueado || offline || notebook.read_only}
          leadingIcon={<Icon name="plus" size={16} />}
          onClick={onNueva}
        >
          {t('note.new')}
        </Button>
      </div>
    </div>
  );
}

/** Aplica estados de etiqueta a una nota, o a varias. Un estado por etiqueta, excluyentes. */
function AplicarEtiquetas({
  t,
  estados,
  tags,
  ocupado = false,
  onClose,
  onSet,
}: {
  t: ReturnType<typeof useT>;
  /** Los que ya lleva la nota (o todas las elegidas). */
  estados: readonly NoteState[];
  tags: Tag[];
  /** Se están poniendo en varias notas: hasta que acabe no se cambia otra cosa. */
  ocupado?: boolean;
  onClose: () => void;
  onSet: (tagId: string, stateId: string | null) => void;
}): JSX.Element {
  const puesto = (tagId: string) => estados.find((s) => s.tag_id === tagId)?.state_id ?? null;
  return (
    <Modal
      open
      onClose={onClose}
      size="sm"
      title={t('tags.apply')}
      footer={
        <Button variant="ghost" onClick={onClose}>
          {t('common.close')}
        </Button>
      }
    >
      {tags.length === 0 ? (
        <EmptyState compact icon="tag" title={t('tags.none')} />
      ) : (
        <ul class="grid gap-2.5">
          {tags.map((tag) => (
            <li key={tag.id}>
              <p class="text-text mb-1 text-base font-medium">{tag.name}</p>
              <div class="flex flex-wrap gap-1">
                {tag.states.map((s) => {
                  const marcado = puesto(tag.id) === s.id;
                  return (
                    <button
                      key={s.id}
                      type="button"
                      aria-pressed={marcado}
                      disabled={ocupado}
                      onClick={() => onSet(tag.id, marcado ? null : (s.id ?? null))}
                      style={
                        marcado
                          ? { background: colorDeUsuario(s.color) ?? s.color, color: '#fff' }
                          : undefined
                      }
                      class={cx(
                        'sytue-focus-ring rounded-control border px-2.5 py-1 text-base transition-colors duration-150',
                        marcado ? 'border-transparent' : 'border-border hover:bg-bg-subtle',
                      )}
                    >
                      {s.emoji ? `${s.emoji} ` : ''}
                      {s.name}
                    </button>
                  );
                })}
              </div>
            </li>
          ))}
        </ul>
      )}
    </Modal>
  );
}
