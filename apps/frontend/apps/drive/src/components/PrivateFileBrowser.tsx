/* SPDX-License-Identifier: Apache-2.0 */
import { useCallback, useEffect, useMemo, useRef, useState } from 'preact/hooks';
import {
  BotonFlotante,
  BulkActionBar,
  Button,
  DURACION_DESHACER,
  Dropdown,
  EmptyState,
  Icon,
  IconButton,
  Input,
  MenuItem,
  Migas,
  Modal,
  ProgressBar,
  SectionHeader,
  SegmentedControl,
  Select,
  ShortcutsModal,
  Spinner,
  cx,
  enCampoDeTexto,
  enTandas,
  haySuperposicionAbierta,
  idsDelRango,
  marcarAppLista,
  FlechasTira,
  mascaraScrollX,
  useScrollRestante,
  useAvisoAlSalir,
  useToast,
  useUltimo,
  type VirtualListHandle,
} from '@sytue/ui';
import { useI18n } from '@sytue/i18n/preact';
import type { DriveResource } from '@sytue/api-clients';
import { MatrixSecurityError, PrivateDriveError } from '@sytue/offline/matrix';
import { fusionEnCurso } from '@sytue/offline/vault';
import { fitPrivateDriveName, freePrivateDriveName } from '@sytue/offline/vault/drive';
import {
  FranjaDelDiario,
  avisoDeFallo,
  lineasDelDiario,
  textosDelDiario,
} from '@sytue/shell/vault';
import {
  MAX_DESCARGA_BOVEDA,
  usePrivateDrive,
  ZipDemasiadoGrande,
  type Cambio,
  type SubidaEnEspera,
} from '../client/private-browser.js';
import { useT, type DriveMessageKey } from '../i18n/index.js';
import { accionDeEvento, gruposDeAtajos, type AccionAtajo } from '../lib/atajos.js';
import {
  FECHAS_BUSQUEDA,
  filtrando,
  pasaFiltro,
  SIN_FILTRO,
  TAMANOS_BUSQUEDA,
  type FechaBusqueda,
  type FiltroBusqueda,
  type TamanoBusqueda,
} from '../lib/busqueda.js';
import {
  alternarFijada,
  guardarFijadas,
  leerFijadas,
  publicarFijadas,
  type Fijada,
} from '../lib/fijadas.js';
import { agruparPorFecha } from '../lib/grupos-fecha.js';
import { escribirTabla } from '../lib/lectura.js';
import { textoParaResumir } from '../lib/nodes.js';
import { partirNombre, type ConNombre, type NombreNuevo } from '../lib/nombres.js';
import {
  esOrdenDelServicio,
  guardarVista,
  leerVista,
  ordenarRecursos,
  type Vista,
} from '../lib/orden.js';
import { motivoDeFallo, primerosNombres, type MotivoEspera } from '../lib/subida.js';
import {
  admiteSubirCarpeta,
  entradasDeCarpeta,
  entradasDelArrastre,
  type EntradaCarpeta,
} from '../lib/subir-carpeta.js';
import { FILTROS_TIPO, filtrarPorTipo, migasDe, vecinoDe, type FiltroTipo } from '../lib/tipos.js';
import { DetailsDialog } from './DetailsDialog.js';
import { EspacioDialog, type VistaEspacio } from './EspacioDialog.js';
import { Glyph } from './glyphs.js';
import { PrivatePreview, visorDe } from './PrivatePreview.js';
import { RenombrarLoteDialog } from './RenombrarLoteDialog.js';
import { ResumenIA } from './ResumenIA.js';
import {
  RepetidosDialog,
  type DecisionRepetido,
  type PreguntaRepetido,
} from './RepetidosDialog.js';
import { SelectorOrden, useOrdenRecordado } from './SelectorOrden.js';
import { TextoDialog } from './TextoDialog.js';
import { VersionsDialog } from './VersionsDialog.js';
import {
  FileGrid,
  FileList,
  FileListSkeleton,
  MoveDialog,
  MovimientoDrive,
  NuevosDocumentos,
  RECENT_GROUP_TITLE,
  TrashView,
  useMoverArrastrando,
  useNuevoDoc,
} from './FileBrowser.js';

/** Un texto mayor no se descifra entero para resumir solo su principio. */
const MAX_LEER_RESUMEN = 32 * 1024 * 1024;

/** Los atajos que esta vista atiende: los de crear y buscar, la hoja y, desde que la
 *  bóveda selecciona (2026-12-05), los de la selección y el de la vista. */
const ACCIONES_BOVEDA: readonly AccionAtajo[] = [
  'search',
  'upload',
  'newFolder',
  'trash',
  'rename',
  'selectAll',
  'clearSelection',
  'toggleView',
  'help',
];

/** Con menos a la vista la lista no se llena: un filtro sigue mirando páginas. */
const POCOS_VISIBLES = 50;

const ROTULO_TIPO: Record<FiltroTipo, DriveMessageKey> = {
  todo: 'files.type.all',
  carpetas: 'files.type.folders',
  documentos: 'files.type.documents',
  pdf: 'files.type.pdf',
  imagenes: 'files.type.images',
  media: 'files.type.media',
};

/**
 * Los filtros por tipo. En el teléfono, UNA fila que se desliza (`data-scroll-x`, el
 * desplazamiento a propósito de design.md §3.3) y no dos: «Vídeo y audio» caía solo a un
 * segundo renglón, otra barra más antes de la primera fila. Lo que no cabe lo dice el
 * difuminado de la casa: «Imágenes» se cortaba a tijera en el canto. Desde `sm:`
 * envuelve como estaba, que ahí caben todos. Va aparte para tener su propio
 * `useScrollRestante`: la franja aparece y desaparece con la carpeta.
 */
function FiltrosDeTipo({
  t,
  tipo,
  onFiltrar,
  class: cls,
}: {
  t: ReturnType<typeof useT>;
  tipo: FiltroTipo;
  onFiltrar: (f: FiltroTipo) => void;
  class?: string | undefined;
}) {
  const { ref, queda, antes } = useScrollRestante<HTMLDivElement>();
  return (
    <div class="relative">
      <div
        ref={ref}
        class={cx(
          'flex gap-1 px-4 pb-3 max-sm:overflow-x-auto sm:flex-wrap',
          cls,
          mascaraScrollX(antes, queda),
        )}
        role="group"
        aria-label={t('files.type.label')}
        data-scroll-x
      >
        {FILTROS_TIPO.map((f) => (
          <Button
            key={f}
            variant={tipo === f ? 'secondary' : 'ghost'}
            size="xs"
            class="shrink-0"
            aria-pressed={tipo === f}
            onClick={() => onFiltrar(f)}
          >
            {t(ROTULO_TIPO[f])}
          </Button>
        ))}
      </div>
      <FlechasTira tira={ref} antes={antes} queda={queda} />
    </div>
  );
}

const ROTULO_FECHA: Record<FechaBusqueda, DriveMessageKey> = {
  siempre: 'files.search.date.any',
  hoy: 'recent.group.today',
  semana: 'files.search.date.week',
  mes: 'files.search.date.month',
  anio: 'files.search.date.year',
};
const ROTULO_TAMANO: Record<TamanoBusqueda, DriveMessageKey> = {
  todos: 'files.search.size.any',
  pequeno: 'files.search.size.small',
  mediano: 'files.search.size.medium',
  grande: 'files.search.size.large',
};

/** Un fichero que subir y la carpeta en que se pidió (la abierta al elegirlo). */
type Subida = SubidaEnEspera;
/** El nombre de lo que no se subió, con su subcarpeta si venía de una carpeta. */
const nombreDe = ({ entry }: Subida): string =>
  [entry.dir, entry.file?.name].filter(Boolean).join('/');
/** Por qué sigue sin subirse lo que espera; lo de una fusión lo dice la puerta. */
const ROTULO_ESPERA: Record<Exclude<MotivoEspera, 'fusion'>, DriveMessageKey> = {
  red: 'files.waiting.network',
  sitio: 'files.waiting.space',
  fallo: 'files.waiting.failed',
};
const parent = (path: string) => path.slice(0, path.lastIndexOf('/')) || '/';
const join = (path: string, name: string) => (path === '/' ? '/' + name : path + '/' + name);
function remember(item: DriveResource) {
  const url = new URL(window.location.href);
  for (const key of ['path', 'preview', 'file', 'folder', 'mark']) url.searchParams.delete(key);
  if (item.path !== '/' && item.id)
    url.searchParams.set(item.isDirectory ? 'folder' : 'file', item.id);
  window.history.replaceState(null, '', url);
}
/** El orden de «Recientes» con sus tramos de días: los elementos, juntos por tramo, y
 *  dónde empieza cada uno. Sin reordenar dentro del tramo (lib/grupos-fecha.ts). */
function enTramosDeFecha(
  items: readonly DriveResource[],
  titulo: (clave: DriveMessageKey) => string,
): { items: DriveResource[]; tramos: { titulo: string; desde: number }[] } {
  const out: DriveResource[] = [],
    tramos: { titulo: string; desde: number }[] = [];
  for (const g of agruparPorFecha(items)) {
    tramos.push({ titulo: titulo(RECENT_GROUP_TITLE[g.grupo]), desde: out.length });
    out.push(...g.items);
  }
  return { items: out, tramos };
}
/** El sitio de `item` entre los FICHEROS de la lista que se ve («3 de 12»): las carpetas
 *  no se previsualizan, así que tampoco cuentan. */
function posicionEn(
  lista: readonly DriveResource[],
  item: DriveResource,
): { current: number; total: number } | null {
  const ficheros = lista.filter((it) => !it.isDirectory);
  const i = ficheros.findIndex((it) => it.path === item.path);
  return i < 0 ? null : { current: i + 1, total: ficheros.length };
}
/** La imagen que sigue a `item` en la lista, dando la vuelta; null si no hay otra. */
function imagenSiguiente(
  lista: readonly DriveResource[],
  item: DriveResource,
): DriveResource | null {
  const fotos = lista.filter((it) => visorDe(it) === 'image');
  const i = fotos.findIndex((it) => it.path === item.path);
  return i < 0 || fotos.length < 2 ? null : fotos[(i + 1) % fotos.length]!;
}
const conNombre = (it: DriveResource): ConNombre => ({
  id: it.id!,
  padre: parent(it.path),
  nombre: it.name,
  carpeta: it.isDirectory,
});
/** The familiar file rows, backed exclusively by this account's verified private repository. */
export function PrivateFileBrowser({
  section = 'my',
  onOpenFolder,
}: {
  section?: string;
  onOpenFolder?: () => void;
}) {
  const [request, setRequest] = useState(() =>
    typeof window === 'undefined'
      ? null
      : new URL(window.location.href).searchParams.get('request'),
  );
  if (request !== null)
    return (
      <PrivateAccessRequest
        onBack={() => {
          const url = new URL(window.location.href);
          for (const key of ['request', 'path', 'preview', 'file', 'folder'])
            url.searchParams.delete(key);
          url.searchParams.set('section', 'my');
          window.history.replaceState(null, '', url);
          setRequest(null);
          onOpenFolder?.();
        }}
      />
    );
  return section === 'trash' ? (
    <TrashView />
  ) : (
    <PrivateFilesContent key={section} section={section} onOpenFolder={onOpenFolder} />
  );
}
/** Legacy notification links remain explicit while encrypted sharing is pending.
 * The request ID is never treated as a file, a name or an approval capability. */
function PrivateAccessRequest({ onBack }: { onBack: () => void }) {
  const { locale } = useI18n(),
    t = useT(locale);
  return (
    <div class="flex flex-col items-center gap-4 px-6 py-8 text-center">
      <h1 class="sytue-h3">{t('access.request.title')}</h1>
      <p class="text-text-muted max-w-sm">{t('access.request.unavailable')}</p>
      <Button onClick={onBack}>{t('nav.myDrive')}</Button>
    </div>
  );
}
function PrivateFilesContent({
  section,
  onOpenFolder,
}: {
  section: string;
  onOpenFolder?: (() => void) | undefined;
}) {
  const data = usePrivateDrive(),
    { locale } = useI18n(),
    t = useT(locale),
    toast = useToast();
  const [initial] = useState(() =>
    typeof window === 'undefined'
      ? new URLSearchParams()
      : new URL(window.location.href).searchParams,
  );
  const [path, setPath] = useState('/'),
    [initialized, setInitialized] = useState(false);
  const [initialFailed, setInitialFailed] = useState(false),
    [initialAttempt, setInitialAttempt] = useState(0);
  const [items, setItems] = useState<DriveResource[] | null>(null),
    [cursor, setCursor] = useState<string | undefined>();
  const [favoriteIds, setFavoriteIds] = useState<ReadonlySet<string>>(new Set());
  const [failed, setFailed] = useState(false),
    [busy, setBusy] = useState(false),
    [more, setMore] = useState(false),
    [masFallido, setMasFallido] = useState(false);
  const [query, setQuery] = useState(''),
    [search, setSearch] = useState(''),
    [revision, setRevision] = useState(0);
  // «Filtrar por tipo» (lib/tipos.ts): sobre lo cargado, sin otra consulta.
  const [tipo, setTipo] = useState<FiltroTipo>('todo');
  const [atajosOpen, setAtajosOpen] = useState(false);
  // Lista o cuadrícula, y el orden: recordados en este navegador, los mismos que los del
  // Drive de servidor, y leídos tras montar por lo mismo (la isla se pinta también en el
  // servidor). El orden va en el cliente: el servicio no ve los ficheros de la bóveda.
  const [vista, setVistaEstado] = useState<Vista>('list');
  useEffect(() => setVistaEstado(leerVista()), []);
  const cambiarVista = (v: Vista) => {
    setVistaEstado(v);
    guardarVista(v);
  };
  const { orden, ordenarPor } = useOrdenRecordado();
  // La selección (por id) y su ancla para Mayús + clic. Se vacía al cambiar de carpeta,
  // de búsqueda o de filtro: lo marcado que ya no se ve no puede ir a la papelera.
  const [selected, setSelected] = useState<ReadonlySet<string>>(() => new Set());
  const anclaRef = useRef(-1);
  const [lotePapelera, setLotePapelera] = useState<DriveResource[] | null>(null);
  // Lo que se está moviendo, y de dónde salió cada uno: con eso «Deshacer» los devuelve.
  const [moviendo, setMoviendo] = useState<{ items: DriveResource[]; cambios: Cambio[] } | null>(
    null,
  );
  const [renombrando, setRenombrando] = useState<{
    items: DriveResource[];
    ocupados: ConNombre[];
  } | null>(null);
  const [filtro, setFiltro] = useState<FiltroBusqueda>(SIN_FILTRO);
  const [espacio, setEspacio] = useState<VistaEspacio | null>(null),
    [detalles, setDetalles] = useState<DriveResource | null>(null),
    [editando, setEditando] = useState<{ item: DriveResource | null; inicial?: string } | null>(
      null,
    );
  const [pregunta, setPregunta] = useState<PreguntaRepetido | null>(null);
  // «Mostrar en su carpeta»: qué marcar y llevar a la vista cuando llegue la carpeta.
  const revelarRef = useRef<{ carpeta: string; id: string } | null>(null);
  const listaRef = useRef<VirtualListHandle>(null);
  // Ficheros del sistema arrastrados encima: el velo de «Suelta aquí para subir». Se
  // cuentan las entradas y salidas, porque los hijos disparan `dragleave` al entrar en
  // ellos y el velo parpadeaba.
  const [arrastrando, setArrastrando] = useState(false);
  const profundidadRef = useRef(0);
  // La subida en curso: «Subiendo 2/5: acta.pdf», con su barra.
  const [subida, setSubida] = useState<{
    current: number;
    total: number;
    name: string;
    copia?: boolean;
  } | null>(null);
  // Lo que se hace con varios a la vez, y cómo parar lo que está en curso (una subida, una
  // copia o un lote: nunca hay dos, `busy` no deja).
  const [enLote, setEnLote] = useState<{ done: number; total: number } | null>(null);
  const pararRef = useRef<AbortController | null>(null);
  // Lo que no se pudo subir porque una fusión tiene cerrada la organización: espera, con
  // su carpeta, a que la persona lo reintente cuando acabe, sin volver a elegirlo. Antes
  // era «No se pudo subir el archivo» en rojo y lo que faltaba se perdía. Se guarda en
  // los datos de la bóveda abierta (`subidasEnEspera`), que siguen al cambiar de sección;
  // el estado de aquí solo es para volver a pintar.
  const [enEspera, pintarEnEspera] = useState<readonly Subida[]>(() => data.subidasEnEspera);
  const setEnEspera = (
    cambio: (antes: readonly Subida[]) => readonly Subida[],
    motivo: MotivoEspera | null,
  ) => pintarEnEspera(data.cambiarSubidasEnEspera(cambio, motivo));
  const nombresDe = (nombres: readonly string[]) =>
    primerosNombres(nombres, (count) => t('files.upload.andMore', { count }));
  // Y lo que sigue en el diario de la bóveda tras reanudarlo (`session.pendientes`): al
  // abrir Drive se reanuda solo, y lo que no terminaba se devolvía sin que nadie lo
  // mirara, así que la franja no decía nada de ello. Lo que paró la fusión espera con lo
  // de arriba, sin rojo; lo que paró otra cosa es un fallo y se dice en rojo, con sus
  // nombres. Nada sale del diario. Una subida está en un solo sitio (la que chocó y quedó
  // en el diario sale de la espera, ver `upload`), así que no hay nada que emparejar: antes
  // se emparejaba por nombre y tamaño, y eso podía esconder otra que solo coincidiera.
  // La franja es la de `@sytue/shell/vault`, la misma que enseñan Photos y la ofimática
  // cuando reanudan este diario; aquí con los textos de Drive y lo que espera con su
  // fichero delante.
  const lineasDelDiarioDeDrive = lineasDelDiario(
    data.session,
    enEspera.length > 0 ? [nombresDe(enEspera.map(nombreDe))] : [],
  );
  // `sytue:app-ready`: la carpeta ya enseña sus archivos (o por qué no).
  useEffect(() => {
    if (items !== null || failed) marcarAppLista();
  }, [items, failed]);
  const [preview, setPreview] = useState<DriveResource | null>(null);
  const [versions, setVersions] = useState<DriveResource | null>(null);
  // El fichero que se está resumiendo con Sytue AI (ADR 0098).
  const [resumen, setResumen] = useState<DriveResource | null>(null);
  const [edit, setEdit] = useState<{
      kind: 'create' | 'rename';
      item?: DriveResource;
      /** «Nueva carpeta con la selección»: lo que se mete en ella al crearla. */
      dentro?: DriveResource[];
    } | null>(null),
    [name, setName] = useState('');
  const requestsRef = useRef<AbortSignal | null>(null);
  const fetchingRef = useRef(false);
  const panelRef = useRef<HTMLDivElement>(null);
  const inputRef = useRef<HTMLInputElement>(null),
    carpetaRef = useRef<HTMLInputElement>(null);
  // «Subir carpeta», donde el navegador tiene selector de carpetas (en el servidor no hay
  // navegador que mirar: se decide al montar).
  const [conCarpeta, setConCarpeta] = useState(false);
  useEffect(() => setConCarpeta(admiteSubirCarpeta()), []);
  const reload = () => setRevision((value) => value + 1);
  useEffect(() => {
    const controller = new AbortController(),
      signal = controller.signal;
    setInitialFailed(false);
    setFailed(false);
    void (async () => {
      try {
        // Flat views must not reopen a stale folder or file from another section.
        if (section !== 'my') {
          setInitialized(true);
          return;
        }
        const file = initial.get('file'),
          folder = initial.get('folder');
        const item = file
          ? await data.byID('file', file, signal)
          : folder
            ? await data.byID('folder', folder, signal)
            : await data.resolve(initial.get('path') || '/', signal);
        if (signal.aborted) return;
        // Desde Recientes o Destacados, «Mostrar en su carpeta» deja en `mark` el id
        // (nunca la ruta: la bóveda no la saca del navegador) de lo que hay que marcar.
        const marca = initial.get('mark');
        if (marca && item.isDirectory) revelarRef.current = { carpeta: item.path, id: marca };
        setPath(item.isDirectory ? item.path : parent(item.path));
        if (!item.isDirectory) setPreview(item);
        else if (initial.get('preview'))
          setPreview(await data.resolve(initial.get('preview')!, signal, 'file'));
        if (signal.aborted) return;
        remember(item);
        setInitialized(true);
      } catch {
        if (!signal.aborted) {
          setFailed(true);
          setInitialFailed(true);
        }
      }
    })();
    return () => {
      controller.abort();
    };
  }, [data, initial, initialAttempt, section]);
  useEffect(() => {
    const timer = setTimeout(() => setSearch(query), 300);
    return () => clearTimeout(timer);
  }, [query]);
  useEffect(() => {
    const refresh = () => setRevision((value) => value + 1);
    data.session.events.addEventListener('change', refresh);
    return () => data.session.events.removeEventListener('change', refresh);
  }, [data]);
  useEffect(() => {
    // Otro equipo quitó la carpeta justo mientras se ponía algo en ella (`landed`).
    const movido = () =>
      toast.notify({
        tone: 'warning',
        title: t('files.upload.moved', { folder: t('nav.myDrive') }),
      });
    data.session.events.addEventListener('displaced', movido);
    data
      .apartado()
      .then((apartado) => {
        if (!apartado.length) return;
        // Cuáles: los nombres que se sepan, y no más de tres.
        const nombres = apartado.filter(Boolean),
          description = nombres.slice(0, 3).join(', ') + (nombres.length > 3 ? '…' : '');
        toast.notify({ tone: 'warning', title: t('files.aside'), description });
      })
      .catch(() => {});
    return () => data.session.events.removeEventListener('displaced', movido);
  }, [data, t, toast]);
  useEffect(() => {
    if (!initialized) return;
    const controller = new AbortController();
    const signal = AbortSignal.any([controller.signal, data.session.signal]);
    requestsRef.current = signal;
    setItems(null);
    setSelected(new Set());
    anclaRef.current = -1;
    setCursor(undefined);
    setFailed(false);
    fetchingRef.current = false;
    setMore(false);
    setMasFallido(false);
    void (async () => {
      try {
        const favorites = await data.favorites(signal);
        let page: { items: DriveResource[]; nextCursor?: string };
        if (section === 'my')
          page = search.trim()
            ? { items: await data.search(search, signal) }
            : await data.list(path, undefined, signal);
        else if (section === 'recent') page = await data.recent(undefined, signal);
        else if (section === 'favorites') page = { items: favorites };
        else throw new MatrixSecurityError('unsupported');
        if (signal.aborted) return;
        setFavoriteIds(new Set(favorites.flatMap((item) => (item.id ? [item.id] : []))));
        setItems(page.items);
        setCursor(page.nextCursor);
      } catch {
        if (!signal.aborted) setFailed(true);
      }
    })();
    return () => {
      controller.abort();
    };
  }, [data, path, section, search, revision, initialized]);
  const loadMore = useCallback(async () => {
    const signal = requestsRef.current;
    if (
      !cursor ||
      !signal ||
      signal.aborted ||
      fetchingRef.current ||
      (section !== 'my' && section !== 'recent') ||
      (section === 'my' && search.trim())
    )
      return;
    fetchingRef.current = true;
    setMore(true);
    setMasFallido(false);
    try {
      const page =
        section === 'recent'
          ? await data.recent(cursor, signal)
          : await data.list(path, cursor, signal);
      if (!signal.aborted) {
        setItems((old) => [...(old ?? []), ...page.items]);
        setCursor(page.nextCursor);
      }
    } catch {
      if (!signal.aborted) {
        setMasFallido(true); // no se pide sola otra vez: sin red sería un aviso tras otro
        toast.notify({ tone: 'danger', title: t('files.loadMoreFailed') });
      }
    } finally {
      if (!signal.aborted) {
        fetchingRef.current = false;
        setMore(false);
      }
    }
  }, [cursor, section, search, data, path, toast, t]);
  // Ir a una carpeta de la ruta desde las migas, saliendo de la búsqueda.
  const irA = (ruta: string) => {
    setPath(ruta);
    setQuery('');
    void data
      .resolve(ruta)
      .then(remember)
      .catch(() => toast.notify({ tone: 'danger', title: t('files.error.loadTitle') }));
  };
  // «Mostrar en su carpeta» de un resultado de búsqueda, de Recientes o de Destacados:
  // la carpeta que lo contiene, abierta como cualquier otra (y en «Mi unidad»).
  // Al llegar, el elemento queda marcado y a la vista, como en el Drive de servidor y en
  // la app nativa: antes se abría la carpeta y había que buscarlo otra vez en ella.
  const showInFolder = (item: DriveResource) => {
    void data
      .resolve(parent(item.path))
      .then((carpeta) => {
        if (item.id && section === 'my') {
          revelarRef.current = { carpeta: carpeta.path, id: item.id };
          setTipo('todo'); // que el filtro no lo esconda
        }
        open(carpeta, item.id);
      })
      .catch(() => toast.notify({ tone: 'danger', title: t('files.error.loadTitle') }));
  };
  // Las cabeceras ordenan en «Mi unidad» fuera de una búsqueda (ahí manda la relevancia),
  // como en el Drive de servidor.
  const ordena = section === 'my' && !search.trim();
  const vistos = useMemo(() => {
    if (!items) return null;
    const ahora = new Date();
    const filtrados = filtrarPorTipo(items, tipo).filter(
      (x) => section !== 'my' || !search.trim() || pasaFiltro(x, filtro, path, ahora),
    );
    // «Recientes», por días («Hoy», «Ayer»…), como en el Drive de servidor: era una
    // lista plana donde lo de esta mañana y lo del mes pasado se veían iguales.
    if (section === 'recent') return enTramosDeFecha(filtrados, t);
    return {
      items: ordena ? ordenarRecursos(filtrados, orden, locale) : filtrados,
      tramos: undefined,
    };
  }, [items, tipo, section, search, filtro, path, ordena, orden, locale, t]);
  const visibles = vistos?.items ?? null,
    tramos = vistos?.tramos;
  // Un orden que no es el del servicio necesita la carpeta entera: con media carpeta,
  // «los más grandes» serían los más grandes de lo cargado. Son las filas de metadatos
  // del repositorio local (páginas de 500), no los ficheros.
  //
  // Y un filtro por tipo que deja ver pocas mira las páginas que faltan: decía «Nada de este
  // tipo» con los PDF en la segunda. Con pocas filas la lista no desplaza, así que nadie las
  // pediría.
  const faltaMirar = tipo !== 'todo' && (visibles?.length ?? 0) < POCOS_VISIBLES;
  useEffect(() => {
    if (cursor && !more && !masFallido && (faltaMirar || (ordena && !esOrdenDelServicio(orden))))
      void loadMore();
  }, [ordena, cursor, more, masFallido, faltaMirar, orden, loadMore]);
  const filtrar = (f: FiltroTipo) => {
    setTipo(f);
    limpiarSeleccion();
  };
  const afinar = (cambio: Partial<FiltroBusqueda>) => {
    setFiltro((antes) => ({ ...antes, ...cambio }));
    limpiarSeleccion();
  };
  // --- La selección ---
  const seleccionados = useMemo(
    () => (visibles ?? []).filter((it) => it.id && selected.has(it.id)),
    [visibles, selected],
  );
  const nSel = seleccionados.length;
  const seleccionables = useMemo(
    () => (visibles ?? []).flatMap((it) => (it.id ? [it.id] : [])),
    [visibles],
  );
  const todosFavoritos = nSel > 0 && seleccionados.every((it) => it.id && favoriteIds.has(it.id));
  const todoMarcado = seleccionables.length > 0 && seleccionables.every((id) => selected.has(id));
  function limpiarSeleccion() {
    setSelected(new Set());
    anclaRef.current = -1;
  }
  const toggleSelect = (item: DriveResource, index: number, shift: boolean) => {
    if (!item.id) return;
    const id = item.id;
    setSelected((prev) => {
      const next = new Set(prev);
      if (shift && anclaRef.current >= 0) {
        for (const x of idsDelRango(visibles ?? [], anclaRef.current, index)) next.add(x);
      } else {
        if (next.has(id)) next.delete(id);
        else next.add(id);
        anclaRef.current = index;
      }
      return next;
    });
  };
  /** El fichero o la carpeta que tiene el foco del teclado, si lo tiene uno. */
  const conFoco = (): DriveResource | undefined => {
    const el = document.activeElement?.closest<HTMLElement>('[data-drive-fila],[data-drive-item]');
    if (!el || !panelRef.current?.contains(el)) return undefined;
    const { driveItem, driveFila } = el.dataset;
    return driveItem === undefined
      ? visibles?.[Number(driveFila)]
      : visibles?.find((it) => it.path === driveItem);
  };
  const toggleSelectAll = () => {
    setSelected(todoMarcado ? new Set() : new Set(seleccionables));
    anclaRef.current = -1;
  };
  // «Mostrar en su carpeta», al llegar la carpeta: marcado, con el ancla en él, y a la
  // vista. Si no está en lo cargado se pide la página siguiente; si ya no hay, no existe.
  useEffect(() => {
    const r = revelarRef.current;
    if (!r || !visibles || search.trim()) return;
    if (r.carpeta !== path) {
      revelarRef.current = null;
      return;
    }
    const indice = visibles.findIndex((i) => i.id === r.id);
    if (indice < 0) {
      // Todavía la lista de antes (la de la búsqueda, la de otra carpeta): a esperar.
      if (!visibles.length || !visibles.every((i) => parent(i.path) === r.carpeta)) return;
      if (cursor) void loadMore();
      else revelarRef.current = null;
      return;
    }
    revelarRef.current = null;
    setSelected(new Set([r.id]));
    anclaRef.current = indice;
    const ruta = visibles[indice]!.path;
    requestAnimationFrame(() => {
      if (vista === 'list') listaRef.current?.scrollToIndex(indice, { align: 'center' });
      else
        document
          .querySelector(`[data-drive-item="${CSS.escape(ruta)}"]`)
          ?.scrollIntoView({ block: 'nearest' });
    });
  }, [visibles, path, search, cursor, vista, loadMore]);
  // Un fichero se descifra y se entrega tal cual; una carpeta, o varios elegidos, en un
  // ZIP armado aquí (`data.zip`): el del servicio no ve los ficheros de la bóveda.
  const [zipando, setZipando] = useState(false);
  // Las descargas grandes en curso, cada una con su barra y su «Cancelar».
  const [descargas, setDescargas] = useState<
    readonly { controller: AbortController; name: string; parte: number }[]
  >([]);
  const descargarZip = (lote: DriveResource[]) => {
    if (!lote.length || zipando) return;
    setZipando(true);
    void data
      .downloadZip(lote)
      .catch((error: unknown) =>
        toast.notify({
          tone: 'danger',
          title: t(error instanceof ZipDemasiadoGrande ? 'files.zip.tooLarge' : 'files.zip.failed'),
        }),
      )
      .finally(() => setZipando(false));
  };
  const download = (item: DriveResource) => {
    if (item.isDirectory) {
      descargarZip([item]);
      return;
    }
    if ((item.size ?? 0) > MAX_DESCARGA_BOVEDA) {
      toast.notify({ tone: 'warning', title: t('files.download.tooLarge', { name: item.name }) });
      return;
    }
    const controller = new AbortController(),
      total = item.size ?? 0,
      // Lo pequeño sale en un momento: la barra solo parpadearía.
      seVe = total > 16 * 1024 * 1024;
    const poner = (hecho: number) =>
      setDescargas((antes) => [
        ...antes.filter((d) => d.controller !== controller),
        { controller, name: item.name, parte: hecho / total },
      ]);
    if (seVe) poner(0);
    void data
      .download(item, controller.signal, undefined, seVe ? poner : undefined)
      .catch(() => {
        if (!controller.signal.aborted)
          toast.notify({
            tone: 'danger',
            title: t('preview.failed'),
            description: item.name,
          });
      })
      .finally(() => setDescargas((antes) => antes.filter((d) => d.controller !== controller)));
  };
  const open = (item: DriveResource, marca?: string) => {
    if (item.isDirectory) {
      remember(item);
      if (section !== 'my') {
        const url = new URL(window.location.href);
        if (marca) url.searchParams.set('mark', marca);
        url.searchParams.set('section', 'my');
        window.history.replaceState(null, '', url);
        if (onOpenFolder) onOpenFolder();
        else window.location.assign(url);
        return;
      }
      setPath(item.path);
      setQuery('');
    } else {
      remember(item);
      setPreview(item);
    }
  };
  // --- Varios a la vez ---
  /**
   * Un lote, de uno en uno (en la bóveda cada cambio reescribe el mismo árbol cifrado), con
   * su barra y su «Cancelar». Lo que no llegó a intentarse por pararlo se cuenta aparte de
   * lo que falló.
   */
  async function porLotes<T>(items: readonly T[], hacer: (x: T) => Promise<unknown>) {
    const controller = new AbortController();
    pararRef.current = controller;
    setBusy(true);
    let done = 0;
    setEnLote({ done, total: items.length });
    const { hechos, fallidos, errores } = await enTandas(
      items,
      async (x) => {
        controller.signal.throwIfAborted();
        await hacer(x);
        setEnLote({ done: ++done, total: items.length });
      },
      1,
    );
    pararRef.current = null;
    setEnLote(null);
    setBusy(false);
    const malos = errores.filter((e) => e !== controller.signal.reason);
    return { hechos, fallidos, error: malos[0], fallos: malos.length };
  }
  /** Lo que se hizo, lo que no y, si se puede, cómo deshacerlo. */
  function avisarLote(
    r: { hechos: readonly unknown[]; fallidos: readonly unknown[]; error: unknown; fallos: number },
    hecho: string,
    fallo: string,
    cambios: readonly Cambio[] = [],
  ) {
    const parados = r.fallidos.length - r.fallos,
      algo = r.hechos.length > 0;
    const resto = [
      parados > 0 ? t('files.batch.stopped', { count: parados }) : '',
      r.fallos > 0 ? t('files.batch.notDone', { count: r.fallos }) : '',
    ].filter(Boolean);
    const accion =
      cambios.length > 0
        ? {
            duration: DURACION_DESHACER,
            action: { label: t('files.delete.undo'), onClick: () => void deshacer(cambios) },
          }
        : {};
    if (r.fallos === 0) {
      const lineas = [...(algo ? [hecho] : []), ...resto];
      toast.notify({
        tone: resto.length > 0 ? 'info' : 'success',
        title: lineas[0]!,
        ...(lineas.length > 1 ? { description: lineas.slice(1).join(' ') } : {}),
        ...accion,
      });
      return;
    }
    const detalle = [algo ? hecho : '', ...resto].filter(Boolean).join(' ');
    toast.notify({
      ...avisoDeFallo(
        r.error,
        locale,
        { tone: 'danger', title: fallo, description: detalle },
        detalle,
      ),
      ...accion,
    });
  }
  /** Devuelve lo movido o renombrado, empezando por lo último: en una cadena de nombres el
   *  sitio de cada uno lo ocupa el siguiente. Lo que alguien tocó después no se pisa. */
  async function deshacer(cambios: readonly Cambio[]) {
    const r = await porLotes([...cambios].reverse(), (c) => data.revertir(c));
    reload();
    const hecho = t('files.undo.done', { count: r.hechos.length });
    toast.notify(
      r.fallidos.length === 0
        ? { tone: 'success', title: hecho }
        : avisoDeFallo(
            r.error,
            locale,
            {
              tone: 'warning',
              title: t('files.undo.partial', { count: r.fallidos.length }),
              ...(r.hechos.length > 0 ? { description: hecho } : {}),
            },
            r.hechos.length > 0 ? hecho : undefined,
          ),
    );
  }
  async function favoritosLote() {
    const poner = !todosFavoritos,
      kind = (it: DriveResource) => (it.isDirectory ? 'folder' : 'file'),
      lote = seleccionados.filter((it) => it.id && favoriteIds.has(it.id) !== poner);
    if (busy || lote.length === 0) return;
    // Por el repositorio y no por `api.setFavorite`, que avisa del cambio en cada uno y
    // volvía a cargar la carpeta tantas veces como elementos.
    const r = await porLotes(lote, (it) =>
      data.session.repository.setFavorite(kind(it), it.id!, poner, data.session.signal),
    );
    limpiarSeleccion();
    data.session.events.dispatchEvent(new Event('change'));
    avisarLote(
      r,
      t(poner ? 'files.favorite.added' : 'files.favorite.removed', { count: r.hechos.length }),
      t('files.favorite.failed'),
    );
  }
  async function pedirRenombrarLote(lote: DriveResource[]) {
    if (busy) return;
    try {
      // Todo lo que hay en sus carpetas: lo que no está marcado también ocupa su nombre.
      const ocupados: ConNombre[] = [];
      for (const carpeta of new Set(lote.map((it) => parent(it.path))))
        ocupados.push(...(await data.hijos(carpeta)).map(conNombre));
      setRenombrando({ items: lote, ocupados });
    } catch {
      toast.notify({ tone: 'danger', title: t('files.error.loadTitle') });
    }
  }
  async function renombrarLote(filas: NombreNuevo[]) {
    const lote = renombrando?.items ?? [],
      cambios: Cambio[] = [];
    setRenombrando(null);
    const r = await porLotes(filas, async (f) => {
      cambios.push(
        await data.renombrar(
          lote.find((it) => it.id === f.id)!,
          f.nuevo,
        ),
      );
    });
    limpiarSeleccion();
    reload();
    avisarLote(
      r,
      t('files.renameMany.done', { count: r.hechos.length }),
      t('files.rename.failed'),
      cambios,
    );
  }
  async function copiar(item: DriveResource) {
    if (busy) return;
    const controller = new AbortController();
    pararRef.current = controller;
    setBusy(true);
    try {
      await data.copiar(
        item,
        t('files.copy.name', { name: item.name }),
        controller.signal,
        (current, total, name) => setSubida({ current, total, name, copia: true }),
      );
      toast.notify({ tone: 'success', title: t('files.copy.done', { name: item.name }) });
    } catch (error) {
      toast.notify(
        controller.signal.aborted
          ? { tone: 'info', title: t('files.copy.canceled') }
          : avisoDeFallo(error, locale, {
              tone: 'danger',
              title: t(
                error instanceof ZipDemasiadoGrande ? 'files.copy.tooLarge' : 'files.copy.failed',
              ),
            }),
      );
    } finally {
      pararRef.current = null;
      setSubida(null);
      setBusy(false);
      reload();
    }
  }
  /** El listado que se ve, en una hoja de cálculo: se hace y se guarda aquí. */
  async function exportarCsv() {
    try {
      const lista = search.trim()
        ? (visibles ?? [])
        : ordenarRecursos(filtrarPorTipo(await data.hijos(path), tipo), orden, locale);
      const filas = lista.map((it) => [
        it.name,
        it.isDirectory ? t('files.folder') : (it.contentType ?? ''),
        it.size === undefined ? '' : String(it.size),
        it.modifiedAt ?? '',
        it.path,
      ]);
      const cabecera = (
        [
          'files.col.name',
          'details.type',
          'files.col.size',
          'files.col.modified',
          'files.breadcrumb',
        ] as const
      ).map((k) => t(k));
      data.entregarBlob(
        new Blob([escribirTabla([cabecera, ...filas])], { type: 'text/csv;charset=utf-8' }),
        `${path.slice(path.lastIndexOf('/') + 1) || t('nav.myDrive')}.csv`,
      );
    } catch {
      toast.notify({ tone: 'danger', title: t('files.exportCsv.failed') });
    }
  }
  // --- Carpetas fijadas en el menú lateral (lib/fijadas.ts) ---
  const persona = data.session.storage.scope.subject;
  const [fijadas, setFijadas] = useState<readonly string[]>([]);
  useEffect(() => setFijadas(leerFijadas(persona)), [persona]);
  useEffect(() => {
    const controller = new AbortController();
    void (async () => {
      const lista: Fijada[] = [];
      for (const id of fijadas)
        try {
          lista.push({ id, nombre: (await data.byID('folder', id, controller.signal)).name });
        } catch {
          // En la papelera o borrada: no sale, y si vuelve, vuelve.
        }
      if (!controller.signal.aborted) publicarFijadas(lista);
    })();
    return () => controller.abort();
  }, [data, fijadas, revision]);
  // Al cerrar la bóveda sus nombres no se quedan en el menú.
  useEffect(() => {
    const cerrar = () => publicarFijadas([]);
    data.session.signal.addEventListener('abort', cerrar);
    return () => data.session.signal.removeEventListener('abort', cerrar);
  }, [data]);
  const fijar = useMemo(
    () => ({
      ids: new Set(fijadas),
      alternar: (item: DriveResource) => {
        if (!item.id) return;
        const next = alternarFijada(fijadas, item.id);
        guardarFijadas(persona, next);
        setFijadas(next);
      },
    }),
    [fijadas, persona],
  );
  const toggleFavorite = (item: DriveResource) => {
    if (busy || !item.id) return;
    setBusy(true);
    void data.api
      .setFavorite(item, !favoriteIds.has(item.id))
      .then(reload)
      .catch((error: unknown) =>
        toast.notify(
          avisoDeFallo(error, locale, { tone: 'danger', title: t('files.favorite.failed') }),
        ),
      )
      .finally(() => setBusy(false));
  };
  const remove = (item: DriveResource) => {
    if (busy) return;
    setBusy(true);
    void data
      .tirar(item)
      .then(() => {
        reload();
        toast.notify({
          tone: 'success',
          title: t('files.delete.done', { name: item.name }),
          action: {
            label: t('files.delete.undo'),
            onClick: () => {
              if (item.id)
                void data.api
                  .restore(item.id, item.isDirectory ? 'folder' : 'file')
                  .then(reload)
                  .catch((error: unknown) =>
                    // Con la fusión, debajo, que no se deshizo: el aviso con «Deshacer»
                    // ya se fue y sin esto parecía que había vuelto a su sitio.
                    toast.notify(
                      avisoDeFallo(
                        error,
                        locale,
                        { tone: 'danger', title: t('files.delete.failed') },
                        t('files.batch.restorePartial', { count: 1 }),
                      ),
                    ),
                  );
            },
          },
        });
      })
      .catch((error: unknown) =>
        toast.notify(
          avisoDeFallo(error, locale, { tone: 'danger', title: t('files.delete.failed') }),
        ),
      )
      .finally(() => setBusy(false));
  };
  // Los atajos de la hoja de Drive que tienen sentido aquí: buscar, subir, nueva carpeta,
  // la propia hoja, «v» para cambiar de vista y los de la selección (Supr, F2, ⌘A; Escape
  // la vacía desde `BulkActionBar`). El oyente se enlaza una vez y lee lo último por
  // `useUltimo`, como el del Drive de servidor.
  const alPulsarAtajo = useUltimo((e: KeyboardEvent): void => {
    const puedeCrear = section === 'my' && initialized && !busy;
    const accion = accionDeEvento(e, { offline: false });
    // Sin nada marcado, Supr y F2 son del que tiene el foco, como en cualquier explorador:
    // con las flechas se llega a un fichero y la tecla no hacía nada.
    const una = seleccionados.length > 1 ? undefined : (seleccionados[0] ?? conFoco());
    if (accion === 'help') setAtajosOpen(true);
    else if (accion === 'toggleView') cambiarVista(vista === 'list' ? 'grid' : 'list');
    else if (accion === 'selectAll' && seleccionables.length > 0)
      setSelected(new Set(seleccionables));
    else if (accion === 'trash' && !busy && seleccionados.length > 1)
      setLotePapelera(seleccionados);
    else if (accion === 'trash' && !busy && una) {
      // Mantener Supr no va tirando uno tras otro.
      if (!e.repeat) remove(una);
    } else if (accion === 'rename' && !busy && una) {
      setName(una.name);
      setEdit({ kind: 'rename', item: una });
    } else if (accion === 'rename' && !busy && seleccionados.length > 1)
      void pedirRenombrarLote(seleccionados);
    else if (accion === 'search' && section === 'my')
      document.getElementById('drive-private-search')?.focus();
    else if (accion === 'upload' && puedeCrear) inputRef.current?.click();
    else if (accion === 'newFolder' && puedeCrear) {
      setName('');
      setEdit({ kind: 'create' });
    } else return;
    e.preventDefault();
  });
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => alPulsarAtajo.current(e);
    document.addEventListener('keydown', onKey);
    return () => document.removeEventListener('keydown', onKey);
  }, [alPulsarAtajo]);
  // Pegar: una captura o unos ficheros se suben a la carpeta abierta; un texto abre el
  // editor con él, para ponerle nombre antes de guardarlo.
  const alPegar = useUltimo((e: ClipboardEvent): void => {
    if (section !== 'my' || !initialized) return;
    if (enCampoDeTexto(e.target) || haySuperposicionAbierta()) return;
    const files = Array.from(e.clipboardData?.files ?? []);
    if (files.length > 0) {
      e.preventDefault();
      void upload(
        files.map((file, i) => ({
          base: path,
          entry: { file: conNombreDeCaptura(file, i), dir: '' },
        })),
      );
      return;
    }
    const texto = e.clipboardData?.getData('text/plain') ?? '';
    if (!texto.trim()) return;
    e.preventDefault();
    setEditando({ item: null, inicial: texto });
  });
  useEffect(() => {
    const onPaste = (e: ClipboardEvent) => alPegar.current(e);
    document.addEventListener('paste', onPaste);
    return () => document.removeEventListener('paste', onPaste);
  }, [alPegar]);
  /** El navegador llama «image.png» a toda captura: con ese nombre, la segunda sería una
   *  versión de la primera. */
  function conNombreDeCaptura(file: File, i: number): File {
    if (file.name && !/^image\.\w+$/i.test(file.name)) return file;
    const d = new Date(),
      dos = (n: number) => String(n).padStart(2, '0'),
      cuando = `${d.getFullYear()}-${dos(d.getMonth() + 1)}-${dos(d.getDate())} ${dos(d.getHours())}.${dos(d.getMinutes())}.${dos(d.getSeconds())}`,
      ext = /^image\/(\w+)/.exec(file.type)?.[1]?.replace('jpeg', 'jpg') ?? 'png';
    return new File(
      [file],
      `${t('files.paste.capture', { date: cuando })}${i > 0 ? ` (${i + 1})` : ''}.${ext}`,
      { type: file.type },
    );
  }
  async function pegarTexto() {
    const texto = await navigator.clipboard?.readText().catch(() => '');
    if (texto?.trim()) setEditando({ item: null, inicial: texto });
    else toast.notify({ tone: 'info', title: t('files.paste.empty') });
  }
  // Si se va de la sección con la pregunta abierta, lo que choca no se sube.
  const preguntaRef = useUltimo(pregunta);
  useEffect(() => () => preguntaRef.current?.decidir('omitir', true), [preguntaRef]);
  /**
   * Con qué nombre va cada cosa, antes de subir: los del disco se ajustan a lo que admite
   * Drive (`fitPrivateDriveName`), y por cada fichero que se llama como otro de su carpeta
   * se pregunta. Lo que no se quiere subir sale de la lista. Dos del mismo lote nunca se
   * pisan: el segundo lleva un nombre libre.
   */
  async function colocar(
    lote: readonly Subida[],
    signal: AbortSignal,
    preguntar: boolean,
  ): Promise<readonly Subida[]> {
    type Carpeta = { hay: Map<string, DriveResource>; cogidos: Set<string>; puestos: Set<string> };
    const carpetas = new Map<string, Carpeta>();
    const carpetaDe = async (ruta: string): Promise<Carpeta> => {
      let carpeta = carpetas.get(ruta);
      if (!carpeta) {
        const hay = new Map<string, DriveResource>();
        try {
          for (const it of await data.hijos(ruta, signal))
            if (!it.isDirectory) hay.set(it.name.normalize('NFC'), it);
        } catch (error) {
          // La carpeta que se sube todavía no existe: no hay con qué chocar.
          if (!(error instanceof PrivateDriveError) || error.reason !== 'not_found') throw error;
        }
        carpeta = { hay, cogidos: new Set(hay.keys()), puestos: new Set() };
        carpetas.set(ruta, carpeta);
      }
      return carpeta;
    };
    const casos: { base: string; dir: string; file: File | null; nombre: string; en: Carpeta }[] =
      [];
    for (const { base, entry } of lote) {
      const tramos = entry.dir.split('/').filter(Boolean).map(fitPrivateDriveName);
      casos.push({
        base,
        dir: tramos.join('/'),
        file: entry.file,
        nombre: entry.file ? fitPrivateDriveName(entry.file.name) : '',
        en: await carpetaDe(tramos.reduce(join, base)),
      });
    }
    const choca = ({ file, nombre, en }: (typeof casos)[number]) =>
      preguntar && !!file && en.hay.has(nombre) && !en.puestos.has(nombre);
    let restantes = casos.filter(choca).length,
      paraTodos: DecisionRepetido | null = null;
    const out: Subida[] = [];
    for (const caso of casos) {
      const { base, dir, file, en } = caso,
        existente = en.hay.get(caso.nombre);
      let nombre = caso.nombre,
        que: DecisionRepetido = en.puestos.has(nombre) ? 'ambos' : 'version';
      if (!file) {
        out.push({ base, entry: { file, dir } });
        continue;
      }
      if (choca(caso)) {
        restantes--;
        que =
          paraTodos ??
          (await new Promise<DecisionRepetido>((resolve) =>
            setPregunta({
              file,
              existente: existente!,
              restantes,
              decidir: (que, todos) => {
                if (todos) paraTodos = que;
                setPregunta(null);
                resolve(que);
              },
            }),
          ));
        signal.throwIfAborted();
        if (que === 'omitir') continue;
      }
      if (que === 'ambos') nombre = freePrivateDriveName(nombre, en.cogidos);
      en.cogidos.add(nombre);
      en.puestos.add(nombre);
      // Una versión nueva va con el nombre de lo que hay, que puede llevar la tilde en dos.
      if (que === 'version' && existente) nombre = existente.name;
      out.push({
        base,
        entry: {
          dir,
          file:
            nombre === file.name
              ? file
              : new File([file], nombre, { type: file.type, lastModified: file.lastModified }),
        },
      });
    }
    return out;
  }
  // Las subidas van de una en una: lo que se suelta mientras otra (o cualquier otra cosa)
  // está en curso espera su turno. Antes se ignoraba sin decir nada.
  const ocupadoRef = useUltimo(busy);
  const alQuedarLibre = useRef<(() => void)[]>([]);
  useEffect(() => {
    if (!busy) for (const seguir of alQuedarLibre.current.splice(0)) seguir();
  }, [busy]);
  // Al irse de la sección, lo que esperaba sigue.
  useEffect(
    () => () => {
      ocupadoRef.current = false;
      for (const seguir of alQuedarLibre.current.splice(0)) seguir();
    },
    [ocupadoRef],
  );
  useAvisoAlSalir(subida !== null && !subida.copia);
  const turnoRef = useRef<Promise<unknown>>(Promise.resolve());
  function upload(
    pedido: readonly Subida[],
    // Lo que se reintenta y lo que se extrae a una carpeta nueva ya está decidido.
    { preguntar = true, ilegibles = [] }: { preguntar?: boolean; ilegibles?: string[] } = {},
  ): Promise<boolean> {
    if (!initialized || section !== 'my' || pedido.length + ilegibles.length === 0)
      return Promise.resolve(false);
    if (ocupadoRef.current)
      toast.notify({ tone: 'info', title: t('files.upload.queued', { count: pedido.length }) });
    const mia = turnoRef.current.then(async () => {
      while (ocupadoRef.current)
        await new Promise<void>((seguir) => alQuedarLibre.current.push(seguir));
      return subirLote(pedido, preguntar, ilegibles);
    });
    turnoRef.current = mia;
    return mia;
  }
  /** Un fichero a su carpeta, que se crea si falta. Devuelve su ruta en cuanto se sabe. */
  async function subirUno(
    { base, entry }: Subida,
    creadas: Set<string>,
    enRuta: (ruta: string) => void,
    signal: AbortSignal,
  ): Promise<void> {
    let destino = base;
    for (const tramo of entry.dir.split('/').filter(Boolean)) {
      destino = join(destino, tramo);
      if (creadas.has(destino)) continue;
      // Existing folders are reused; a file or a conflict never becomes a guessed destination.
      try {
        await data.resolve(destino, signal, 'folder');
      } catch (error) {
        if (!(error instanceof PrivateDriveError) || error.reason !== 'not_found') throw error;
        await data.api.createFolder(destino);
      }
      creadas.add(destino);
    }
    if (!entry.file) return;
    const ruta = join(destino, entry.file.name);
    enRuta(ruta);
    await data.subir(ruta, entry.file, signal);
  }
  /**
   * Sube `lote` en orden, cada fichero a su carpeta (`base`, la abierta al elegirlo). Un
   * fichero que falla no deja sin subir los demás. Lo que no se subió, sea por lo que sea,
   * pasa a `enEspera` y se dice por qué, con «Reintentar»: nadie tiene que volver a elegir
   * lo que falta. Solo se para antes del final sin red (dos fallos seguidos) o con una
   * fusión en curso (`fusionEnCurso`), que no es un fallo y se dice sin rojo.
   */
  async function subirLote(
    pedido: readonly Subida[],
    preguntar: boolean,
    ilegibles: readonly string[],
  ): Promise<boolean> {
    setBusy(true);
    const controller = new AbortController(),
      { signal } = controller;
    pararRef.current = controller;
    let lote = pedido,
      hechas = 0,
      motivo: MotivoEspera | null = null,
      // El menor que no cupo: los que ocupan lo mismo o más, tampoco.
      noCabe = Infinity,
      seguidos = 0,
      chocada: { subida: Subida; ruta: string } | null = null;
    const faltan: Subida[] = [];
    const creadas = new Set<string>();
    let i = 0;
    try {
      lote = await colocar(pedido, signal, preguntar);
      for (; i < lote.length; i++) {
        signal.throwIfAborted();
        const subida = lote[i]!,
          { file, dir } = subida.entry;
        let ruta = '';
        setSubida({ current: i + 1, total: lote.length, name: file?.name ?? dir });
        if (file && file.size >= noCabe) {
          faltan.push(subida);
          continue;
        }
        try {
          await subirUno(subida, creadas, (r) => (ruta = r), signal);
          hechas++;
          seguidos = 0;
        } catch (error) {
          signal.throwIfAborted();
          faltan.push(subida);
          if (fusionEnCurso(error)) {
            motivo = 'fusion';
            chocada = ruta ? { subida, ruta } : null;
          } else if (motivo !== 'sitio') motivo = motivoDeFallo(error);
          if (motivo === 'sitio' && file) noCabe = Math.min(noCabe, file.size);
          seguidos = motivoDeFallo(error) === 'red' ? seguidos + 1 : 0;
          if (motivo === 'fusion' || seguidos === 2) {
            i++;
            break;
          }
        }
      }
      faltan.push(...lote.slice(i));
    } catch (error) {
      // Cancelado, o ni siquiera se pudo mirar qué hay en la carpeta.
      faltan.push(...lote.slice(i));
      if (!signal.aborted) motivo = fusionEnCurso(error) ? 'fusion' : motivoDeFallo(error);
    }
    // La que chocó con la fusión no espera aquí si quedó a cargo del diario de la bóveda
    // (lo normal: la intención y el fichero cifrado se guardan antes de publicar). La
    // termina cualquier reanudación: «Reintentar» del rojo, otra pestaña o una app que
    // consume el Drive (Photos, la ofimática). Así cada subida está en un solo sitio, y se
    // nombra desde él. En la duda (no se pudo mirar), espera aquí: volver a subir lo que ya
    // está no deja otra versión.
    const enDiario =
      chocada &&
      (await data.subidaEnElDiario(chocada.ruta, chocada.subida.entry.file!).catch(() => false));
    const cancelado = signal.aborted;
    const esperan = cancelado
      ? []
      : enDiario
        ? faltan.filter((x) => x !== chocada!.subida)
        : faltan;
    setEnEspera((antes) => [...antes.filter((x) => !pedido.includes(x)), ...esperan], motivo);
    if (enDiario) await data.session.resume().catch(() => {});
    const total = lote.length + ilegibles.length,
      malos = [...ilegibles, ...faltan.map(nombreDe)];
    // Cancelado no es un fallo: se dice hasta dónde llegó.
    if (cancelado)
      toast.notify({ tone: 'info', title: t('files.upload.canceled', { count: hechas }) });
    else if (malos.length > 0 && motivo !== 'fusion')
      toast.notify({
        tone: 'danger',
        title:
          motivo === 'sitio'
            ? t('files.upload.quota', { uploaded: hechas, count: total })
            : total === 1
              ? t('shared.uploadFailed')
              : t('files.upload.partial', {
                  uploaded: hechas,
                  count: total,
                  failed: malos.length,
                }),
        description: nombresDe(malos),
      });
    else if (malos.length === 0 && lote.length > 0)
      toast.notify({ tone: 'success', title: t('files.upload.done', { count: lote.length }) });
    reload();
    pararRef.current = null;
    setSubida(null);
    setBusy(false);
    ocupadoRef.current = false;
    return !cancelado && malos.length === 0;
  }
  /** Lo que se sacó de un ZIP, a una carpeta nueva con su nombre y junto a él. */
  async function extraerZip(zip: DriveResource, ficheros: EntradaCarpeta[]) {
    setPreview(null);
    try {
      const base = parent(zip.path),
        cogidos = new Set((await data.hijos(base)).map((it) => it.name)),
        carpeta = freePrivateDriveName(partirNombre(zip.name, false)[0], cogidos);
      await upload(
        ficheros.map(({ file, dir }) => ({
          base,
          entry: { file, dir: dir ? `${carpeta}/${dir}` : carpeta },
        })),
        { preguntar: false },
      );
    } catch {
      toast.notify({ tone: 'danger', title: t('shared.uploadFailed') });
    }
  }
  /**
   * Reanuda lo que hay en el diario de la bóveda. Lo que quede, y por qué, lo dice la
   * sesión (`pendientes`, `uploadFailed`) y se pinta con su evento: aquí no se avisa
   * de nada más, y con la fusión todavía en curso no hay rojo.
   */
  async function reanudar() {
    setBusy(true);
    try {
      await data.session.resume();
    } catch {
      // Lo dice la sesión.
    } finally {
      setBusy(false);
    }
  }
  /**
   * «Reintentar» de la franja: primero lo que espera con su fichero y, si eso subió, lo
   * que está en el diario. Lo que espera aquí no está en el diario (ver `upload`), así que
   * el orden ya no evita versiones de más: evita reanudar el diario mientras la fusión
   * sigue cerrando la bóveda, que solo volvería a chocar.
   */
  async function reintentarEspera() {
    if (enEspera.length > 0 && !(await upload(enEspera, { preguntar: false }))) return;
    if (data.session.pendientes.length > 0) await reanudar();
  }
  // «Papelera» con varios marcados (confirmado antes): de uno en uno, con el «Deshacer»
  // de siempre para lo que llegó a irse.
  async function papeleraLote() {
    const lote = lotePapelera;
    if (busy || !lote?.length) return;
    setLotePapelera(null);
    const r = await porLotes(lote, (it) => data.tirar(it)),
      { hechos } = r;
    limpiarSeleccion();
    reload();
    if (r.fallidos.length > 0) {
      // Si la fusión empezó a mitad del lote, o se paró, lo que llegó a la papelera se
      // cuenta debajo del aviso: sin eso parecía que no se había movido nada.
      avisarLote(
        r,
        t('files.batch.trashDone', { count: hechos.length }),
        t('files.batch.trashFailed'),
      );
      return;
    }
    const devolver = hechos.filter((it) => it.id);
    toast.notify({
      tone: 'success',
      title: t('files.batch.trashDone', { count: hechos.length }),
      duration: DURACION_DESHACER,
      ...(devolver.length > 0
        ? {
            action: {
              label: t('files.delete.undo'),
              onClick: () => void deshacerLote(devolver),
            },
          }
        : {}),
    });
  }
  async function deshacerLote(lote: DriveResource[]) {
    const { hechos, fallidos, errores } = await enTandas(
      lote,
      (it) => data.api.restore(it.id!, it.isDirectory ? 'folder' : 'file'),
      1,
    );
    toast.notify(
      fallidos.length === 0
        ? { tone: 'success', title: t('files.batch.restored', { count: hechos.length }) }
        : // Con la fusión, debajo, cuántos siguen en la papelera: el «Deshacer» ya se usó
          // y no hay otro sitio donde decirlo.
          avisoDeFallo(
            errores[0],
            locale,
            {
              tone: 'danger',
              title: t('files.batch.restorePartial', { count: fallidos.length }),
            },
            t('files.batch.restorePartial', { count: fallidos.length }),
          ),
    );
    reload();
  }
  async function save() {
    if (!edit || busy || !name.trim()) return;
    setBusy(true);
    try {
      if (edit.kind === 'create') {
        const { resource: carpeta } = await data.api.createFolder(join(path, name));
        setEdit(null);
        if (edit.dentro?.length) {
          const cambios: Cambio[] = [];
          const r = await porLotes(edit.dentro, async (it) => {
            cambios.push(await data.mover(it, carpeta.path));
          });
          limpiarSeleccion();
          avisarLote(
            r,
            t('files.selection.newFolderDone', { count: r.hechos.length, name: carpeta.name }),
            t('files.batch.moveFailed'),
            cambios,
          );
        }
      } else if (edit.item) {
        const cambio = await data.renombrar(edit.item, name);
        setEdit(null);
        toast.notify({
          tone: 'success',
          title: t('files.rename.done', { name: cambio.nombre?.ahora ?? name }),
          duration: DURACION_DESHACER,
          action: { label: t('files.delete.undo'), onClick: () => void deshacer([cambio]) },
        });
      }
      reload();
    } catch (error) {
      // El diálogo sigue abierto con el nombre escrito: con una fusión, para cuando acabe.
      toast.notify(
        avisoDeFallo(error, locale, {
          tone: 'danger',
          title:
            edit.kind === 'rename' && data.isConflict(error)
              ? t('files.rename.conflict', { name: name.trim() })
              : t(edit.kind === 'create' ? 'files.newFolder.failed' : 'files.rename.failed'),
        }),
      );
    } finally {
      setBusy(false);
    }
  }
  const refresh = () => {
    if (busy || !initialized) return;
    setBusy(true);
    void data.session.repository
      .refresh(data.session.signal)
      .then(reload)
      .catch(() => toast.notify({ tone: 'danger', title: t('files.error.loadTitle') }))
      .finally(() => setBusy(false));
  };
  const nuevoDoc = useNuevoDoc();
  /** Lo arrastrado a una carpeta, con su «Deshacer». */
  async function moverA(rutas: string[], destino: string) {
    const van = (visibles ?? []).filter((it) => rutas.includes(it.path)),
      cambios: Cambio[] = [];
    const r = await porLotes(van, async (it) => {
      cambios.push(await data.mover(it, destino));
    });
    limpiarSeleccion();
    reload();
    avisarLote(
      r,
      t('files.move.done', { count: r.hechos.length }),
      t('files.batch.moveFailed'),
      cambios,
    );
  }
  const arrastre = useMoverArrastrando({
    ruta: path,
    panel: panelRef,
    inactivo: busy || !initialized,
    marcados: seleccionados,
    mover: (rutas, destino) => void moverA(rutas, destino),
    elegir: (item) => setMoviendo({ items: [item], cambios: [] }),
  });
  const puedeSubir = section === 'my' && initialized;
  const conFicheros = (event: DragEvent) => !!event.dataTransfer?.types.includes('Files');
  // La rejilla de la bóveda: sin miniaturas (no se descifra un fichero para pintar una
  // tesela) y, en Recientes, a tramos con su rótulo. `desde` coloca cada tramo en la
  // serie de la selección, la misma que la de la lista.
  const rejilla = (elementos: DriveResource[], desde: number) => (
    <FileGrid
      items={elementos}
      onOpen={open}
      onDownload={download}
      folderDownload
      showLocation={section === 'recent' || section === 'favorites' || !!search.trim()}
      onShowInFolder={
        section === 'recent' || section === 'favorites' || search.trim() ? showInFolder : undefined
      }
      onRename={(item) => {
        setName(item.name);
        setEdit({ kind: 'rename', item });
      }}
      onMove={(item) => setMoviendo({ items: [item], cambios: [] })}
      onCopy={busy ? undefined : (item) => void copiar(item)}
      onDelete={remove}
      onVersions={setVersions}
      onDetails={setDetalles}
      fijar={fijar}
      favoriteIds={favoriteIds}
      onToggleFavorite={busy ? undefined : toggleFavorite}
      selectedIds={selected}
      selectionActive={nSel > 0}
      onToggleSelect={(item, i, shift) => toggleSelect(item, desde + i, shift)}
      onDragItem={arrastre.onDragItem}
      onDropOnFolder={arrastre.onDropOnFolder}
    />
  );
  const selectorVista = (
    <SegmentedControl
      soloIcono
      aria-label={t('files.viewLabel')}
      opciones={[
        { valor: 'list', rotulo: t('files.viewList'), icono: 'menu' },
        { valor: 'grid', rotulo: t('files.viewGrid'), icono: 'grid' },
      ]}
      valor={vista}
      onChange={cambiarVista}
    />
  );
  const pantalla = (
    <div
      ref={panelRef}
      class="relative flex h-full min-h-[60dvh] flex-col"
      onDragEnter={(event) => {
        if (!conFicheros(event) || !puedeSubir) return;
        event.preventDefault();
        profundidadRef.current += 1;
        setArrastrando(true);
      }}
      onDragLeave={(event) => {
        if (!conFicheros(event)) return;
        profundidadRef.current -= 1;
        if (profundidadRef.current <= 0) {
          profundidadRef.current = 0;
          setArrastrando(false);
        }
      }}
      onDragOver={(event) => {
        if (conFicheros(event)) event.preventDefault();
      }}
      onDrop={(event) => {
        profundidadRef.current = 0;
        setArrastrando(false);
        if (!event.dataTransfer?.types.includes('Files')) return;
        event.preventDefault();
        void entradasDelArrastre(event.dataTransfer)
          .then(({ entradas, ilegibles }) =>
            upload(
              entradas.map((entry) => ({ base: path, entry })),
              { ilegibles },
            ),
          )
          .catch(() => toast.notify({ tone: 'danger', title: t('shared.uploadFailed') }));
      }}
    >
      {/* El velo de «Suelta aquí para subir», el del Drive de servidor: sin él, soltar
          ficheros encima de la bóveda funcionaba sin que nada lo dijera. Decorativo: la
          subida la anuncia su barra. `pointer-events-none`: el drop llega al contenedor. */}
      {arrastrando ? (
        <div
          class="sytue-drive-dropzone border-primary pointer-events-none absolute inset-2 z-20 grid place-items-center rounded-xl border-2 border-dashed"
          aria-hidden="true"
          data-drive-velo
        >
          <div class="bg-surface border-primary/40 text-text flex flex-col items-center gap-2 rounded-xl border px-7 py-5 shadow-[var(--shadow-md)]">
            <span class="bg-selected text-primary-text grid h-12 w-12 place-items-center rounded-lg">
              <Glyph name="upload" size={24} />
            </span>
            <span class="text-base font-semibold">{t('files.dropHere')}</span>
          </div>
        </div>
      ) : null}
      {section === 'recent' || section === 'favorites' ? (
        // La cabecera de sección de la casa, como la de la Papelera: su glifo, el título
        // en `sytue-h4` y el renglón que dice qué hay aquí. Era un `<h1>` en `sytue-h3`
        // suelto: más grande que el de las secciones de al lado y sin nada más.
        <SectionHeader
          level={1}
          icon={<Glyph name={section === 'recent' ? 'clock' : 'star'} size={18} />}
          title={t(section === 'recent' ? 'recent.title' : 'favorites.title')}
          // El renglón de ayuda, desde `sm:`. En el teléfono su ancho natural no cabe
          // junto al glifo: bajaba él solo a otra fila, dejaba el glifo suelto arriba
          // y mandaba el botón a una tercera. Sin él, la cabecera es una sola fila.
          subtitle={
            <span class="max-sm:hidden">
              {t(section === 'recent' ? 'recent.subtitle' : 'favorites.subtitle')}
            </span>
          }
          actions={
            <div class="flex items-center gap-2">
              <Button
                variant="secondary"
                size="sm"
                disabled={busy || !initialized}
                onClick={refresh}
              >
                {t('files.refresh')}
              </Button>
              {selectorVista}
            </div>
          }
        />
      ) : (
        <div class="bg-surface text-text border-border flex flex-wrap items-center justify-between gap-x-3 gap-y-2 border-b px-4 py-2.5 sm:px-6">
          {/* La ruta entera con las migas de siempre (las de «Mi unidad» del Drive de
              servidor): antes era «←» y el nombre de la última carpeta, y volver tres
              niveles eran tres clics a ciegas. */}
          <Migas
            label={t('files.breadcrumb')}
            class="min-w-0 grow"
            migas={[
              { clave: '/', nombre: t('nav.myDrive'), onIr: () => irA('/') },
              ...migasDe(path).map((m) => ({
                clave: m.ruta,
                nombre: m.nombre,
                onIr: () => irA(m.ruta),
              })),
            ]}
          />
          <div class="ml-auto flex flex-wrap items-center justify-end gap-2">
            {/* «Ordenar» donde no hay cabeceras de columna: en la cuadrícula y en la
                lista del teléfono (sus cabeceras de tamaño y fecha no se ven). */}
            {ordena ? (
              <div class={cx(vista === 'list' && 'md:hidden')}>
                <SelectorOrden orden={orden} onOrdenar={ordenarPor} t={t} />
              </div>
            ) : null}
            {/* «Actualizar», no «Reintentar»: el botón está siempre en la barra, y con el rótulo
                del reintento una carpeta sana parecía haber fallado. */}
            <Button
              variant="secondary"
              size="sm"
              class="max-sm:hidden"
              disabled={busy || !initialized}
              onClick={refresh}
            >
              {t('files.refresh')}
            </Button>
            {/* En el teléfono, solo su icono: con la palabra, en más de la mitad de los
                idiomas el «⋮» caía él solo a otra fila. */}
            <IconButton
              label={t('files.refresh')}
              class="sm:hidden"
              disabled={busy || !initialized}
              onClick={refresh}
            >
              <Icon name="rotate" size={18} />
            </IconButton>
            {selectorVista}
            <Dropdown
              cierraAlElegir
              label={t('action.more')}
              trigger={(aria) => (
                <IconButton label={t('action.more')} disabled={!initialized} {...aria}>
                  <Glyph name="more" size={18} />
                </IconButton>
              )}
            >
              <MenuItem
                icon={<Icon name="database" size={16} />}
                onClick={() => setEspacio('espacio')}
              >
                {t('files.menu.space')}
              </MenuItem>
              <MenuItem
                icon={<Icon name="copies" size={16} />}
                onClick={() => setEspacio('duplicados')}
              >
                {t('files.menu.duplicates')}
              </MenuItem>
              <MenuItem
                icon={<Glyph name="spreadsheet" size={16} />}
                onClick={() => void exportarCsv()}
              >
                {t('files.menu.exportCsv')}
              </MenuItem>
            </Dropdown>
          </div>
        </div>
      )}
      {/* «Subir» y «Nueva carpeta» son el «+» flotante, abajo a la derecha y en todos
          los anchos, como «Redactar» en Mail: estaban en la fila de arriba y en el
          teléfono quedaban arriba del todo. Solo en «Mi unidad», como estaban. */}
      {section === 'my' ? (
        <BotonFlotante
          label={t('files.new')}
          disabled={busy || !initialized}
          menu={
            <>
              <MenuItem
                icon={<Glyph name="upload" size={16} />}
                onClick={() => inputRef.current?.click()}
              >
                {t('files.upload')}
              </MenuItem>
              {conCarpeta ? (
                <MenuItem
                  icon={<Glyph name="upload" size={16} />}
                  onClick={() => carpetaRef.current?.click()}
                >
                  {t('files.upload.folder')}
                </MenuItem>
              ) : null}
              <MenuItem
                icon={<Glyph name="folder" size={16} />}
                onClick={() => {
                  setName('');
                  setEdit({ kind: 'create' });
                }}
              >
                {t('files.newFolder.title')}
              </MenuItem>
              <MenuItem
                icon={<Glyph name="document" size={16} />}
                onClick={() => setEditando({ item: null })}
              >
                {t('text.new')}
              </MenuItem>
              <MenuItem icon={<Icon name="clip" size={16} />} onClick={() => void pegarTexto()}>
                {t('files.paste.text')}
              </MenuItem>
              <NuevosDocumentos crear={(kind) => void nuevoDoc(kind)} />
            </>
          }
        />
      ) : null}
      {section === 'my' ? (
        <div class="px-4 pt-3 pb-3 sm:px-6">
          {/* Con su lupa, como el buscador de Mail, de Contactos y el de la nativa: sin
              ella era una caja vacía a lo ancho, y solo el rótulo decía que busca. */}
          <Input
            id="drive-private-search"
            type="search"
            value={query}
            aria-label={t('files.searchAria')}
            placeholder={t('files.search')}
            leadingIcon={<Icon name="search" size={16} />}
            onInput={(event) => setQuery(event.currentTarget.value)}
          />
          {/* Afinar lo encontrado: cuándo cambió, cuánto ocupa y si solo aquí. Salen al
              buscar, que es cuando hay tantos que hace falta. */}
          {search.trim() ? (
            <div
              class="mt-2 flex flex-wrap items-center gap-2"
              role="group"
              aria-label={t('files.type.label')}
              data-drive-filtros
            >
              <Select
                class="w-auto max-sm:flex-1"
                aria-label={t('files.search.date')}
                value={filtro.fecha}
                onChange={(e) => afinar({ fecha: e.currentTarget.value as FechaBusqueda })}
              >
                {FECHAS_BUSQUEDA.map((f) => (
                  <option key={f} value={f}>
                    {t(ROTULO_FECHA[f])}
                  </option>
                ))}
              </Select>
              <Select
                class="w-auto max-sm:flex-1"
                aria-label={t('files.col.size')}
                value={filtro.tamano}
                onChange={(e) => afinar({ tamano: e.currentTarget.value as TamanoBusqueda })}
              >
                {TAMANOS_BUSQUEDA.map((f) => (
                  <option key={f} value={f}>
                    {t(ROTULO_TAMANO[f])}
                  </option>
                ))}
              </Select>
              {path !== '/' ? (
                <Button
                  variant={filtro.aqui ? 'secondary' : 'ghost'}
                  size="sm"
                  aria-pressed={filtro.aqui}
                  onClick={() => afinar({ aqui: !filtro.aqui })}
                >
                  {t('files.search.here')}
                </Button>
              ) : null}
              {filtrando(filtro) ? (
                <Button variant="ghost" size="sm" onClick={() => afinar(SIN_FILTRO)}>
                  {t('files.search.clearFilters')}
                </Button>
              ) : null}
            </div>
          ) : null}
        </div>
      ) : null}
      {items && (items.length > 0 || tipo !== 'todo') ? (
        <FiltrosDeTipo
          t={t}
          tipo={tipo}
          onFiltrar={filtrar}
          class={section !== 'my' ? 'pt-3' : undefined}
        />
      ) : null}
      {/* La barra de la selección, la de la suite: Mover, Descargar y Papelera para varios
          a la vez. Escape la vacía. Descargar arma el ZIP aquí, con lo descifrado. */}
      {nSel > 0 ? (
        <BulkActionBar
          count={nSel}
          countLabel={t('files.selection.count', { count: nSel })}
          label={t('files.selection.region')}
          onClear={limpiarSeleccion}
          class="px-4"
        >
          <Button
            variant="secondary"
            size="sm"
            leadingIcon={<Glyph name="folderMove" size={16} />}
            disabled={busy}
            onClick={() => setMoviendo({ items: seleccionados, cambios: [] })}
          >
            {t('files.selection.move')}
          </Button>
          <Button
            variant="secondary"
            size="sm"
            leadingIcon={<Glyph name="download" size={16} />}
            disabled={busy || zipando}
            onClick={() => descargarZip(seleccionados)}
          >
            {t('files.selection.download')}
          </Button>
          <Dropdown
            cierraAlElegir
            label={t('action.more')}
            trigger={({ onClick, ...aria }) => (
              <Button
                variant="secondary"
                size="sm"
                disabled={busy}
                onClick={onClick}
                leadingIcon={<Glyph name="more" size={16} />}
                {...aria}
              >
                {t('action.more')}
              </Button>
            )}
          >
            <MenuItem icon={<Glyph name="star" size={16} />} onClick={() => void favoritosLote()}>
              {t(todosFavoritos ? 'action.removeFavorite' : 'action.addFavorite')}
            </MenuItem>
            <MenuItem
              icon={<Glyph name="pencil" size={16} />}
              onClick={() => {
                if (nSel > 1) void pedirRenombrarLote(seleccionados);
                else {
                  setName(seleccionados[0]!.name);
                  setEdit({ kind: 'rename', item: seleccionados[0]! });
                }
              }}
            >
              {t('action.rename')}
            </MenuItem>
            {/* La carpeta nace en la que está abierta: desde Recientes o una búsqueda no
                  se sabría dónde. */}
            {section === 'my' && !search.trim() ? (
              <MenuItem
                icon={<Glyph name="folder" size={16} />}
                onClick={() => {
                  setName('');
                  setEdit({ kind: 'create', dentro: seleccionados });
                }}
              >
                {t('files.selection.newFolder')}
              </MenuItem>
            ) : null}
          </Dropdown>
          <Button
            variant="danger"
            size="sm"
            leadingIcon={<Glyph name="trash" size={16} />}
            disabled={busy}
            onClick={() => {
              if (nSel === 1) remove(seleccionados[0]!);
              else setLotePapelera(seleccionados);
            }}
          >
            {t('files.selection.trash')}
          </Button>
        </BulkActionBar>
      ) : null}
      {/* La subida, fichero a fichero: «Subiendo 2/5: acta.pdf» con su barra. Antes solo
          se apagaba el «+» y, con muchos ficheros, nada decía cuánto faltaba. */}
      {subida ? (
        <div class="border-border bg-bg-subtle flex items-center gap-3 border-b px-4 py-2">
          <div
            class="min-w-0 flex-1"
            role="status"
            aria-live="polite"
            {...(subida.copia
              ? {}
              : {
                  'aria-label': t('files.uploadProgress.aria', {
                    current: subida.current,
                    total: subida.total,
                  }),
                })}
          >
            <div class="text-text flex items-center gap-3 text-sm">
              <Spinner size={16} />
              <span class="min-w-0 truncate">
                {t(subida.copia ? 'files.copy.progress' : 'files.uploadProgress.text', {
                  current: subida.current,
                  total: subida.total,
                  name: subida.name,
                })}
              </span>
            </div>
            <div class="bg-border mt-1.5 h-1 overflow-hidden rounded-full" aria-hidden="true">
              <div
                class="bg-primary h-full transition-[width] duration-150"
                style={{ width: `${(subida.current / subida.total) * 100}%` }}
              />
            </div>
          </div>
          <Button variant="ghost" size="sm" onClick={() => pararRef.current?.abort()}>
            {t('files.cancel')}
          </Button>
        </div>
      ) : null}
      {descargas.map((d) => (
        <div
          key={d.name}
          class="border-border bg-bg-subtle flex items-center gap-3 border-b px-4 py-2"
          data-drive-descarga
        >
          <div class="min-w-0 flex-1">
            <p class="text-text truncate text-sm">
              {t('files.download.progress', { name: d.name })}
            </p>
            <ProgressBar
              class="mt-1.5"
              label={t('files.download.progress', { name: d.name })}
              value={d.parte}
            />
          </div>
          <Button variant="ghost" size="sm" onClick={() => d.controller.abort()}>
            {t('files.cancel')}
          </Button>
        </div>
      ))}
      {enLote && enLote.total > 1 ? (
        <div
          class="border-border bg-bg-subtle flex items-center gap-3 border-b px-4 py-2"
          data-drive-lote
        >
          <ProgressBar
            class="flex-1"
            label={t('files.selection.region')}
            value={enLote.done / enLote.total}
          />
          <span class="text-text text-sm tabular-nums">{t('files.batch.progress', enLote)}</span>
          <Button variant="ghost" size="sm" onClick={() => pararRef.current?.abort()}>
            {t('files.cancel')}
          </Button>
        </div>
      ) : null}
      {conCarpeta ? (
        <input
          ref={carpetaRef}
          type="file"
          // Preact no tipa `webkitdirectory`; como propiedad del elemento, sí la pone.
          {...{ webkitdirectory: true }}
          hidden
          data-drive-subir-carpeta
          onChange={(event) => {
            const entradas = entradasDeCarpeta(event.currentTarget.files ?? []);
            event.currentTarget.value = '';
            void upload(entradas.map((entry) => ({ base: path, entry })));
          }}
        />
      ) : null}
      <input
        ref={inputRef}
        type="file"
        multiple
        hidden
        onChange={(event) => {
          const files = Array.from(event.currentTarget.files ?? []);
          event.currentTarget.value = '';
          void upload(files.map((file) => ({ base: path, entry: { file, dir: '' } })));
        }}
      />
      {/* Lo que una fusión dejó sin subir: el texto de la puerta, sin tono de error, qué
          espera, «Reintentar» para cuando acabe y «Ocultar» (no borra nada). No se
          repite solo. Lo que espera, solo en «Mi unidad», que es donde se sube; y hasta
          que la carpeta abre (`initialized`) su «Reintentar» no puede parecer que
          funciona. Lo que falló, en rojo, en todas las secciones. */}
      <FranjaDelDiario
        lineas={{
          ...lineasDelDiarioDeDrive,
          espera: section === 'my' ? lineasDelDiarioDeDrive.espera : '',
        }}
        ocupado={busy}
        esperaDisponible={initialized}
        alReintentarEspera={() => void reintentarEspera()}
        alReintentarFallo={() => void reanudar()}
        textos={{
          ...textosDelDiario(t),
          ...(data.motivoEnEspera === 'fusion' || data.session.pendientes.some((p) => p.fusion)
            ? {}
            : { fusion: t(ROTULO_ESPERA[data.motivoEnEspera]) }),
          reintentar: t('files.retry'),
          ocultar: t('files.waiting.hide'),
          fallo: t('shared.uploadFailed'),
          espera: (nombres) => nombres,
        }}
        class="px-4"
      />
      {failed ? (
        <EmptyState
          title={t('files.error.loadTitle')}
          description={t('files.error.network')}
          action={
            <Button
              onClick={() => (initialFailed ? setInitialAttempt((value) => value + 1) : reload())}
            >
              {t('files.retry')}
            </Button>
          }
        />
      ) : !items || (visibles?.length === 0 && more) ? (
        // El esqueleto de la lista —el mismo de la Papelera y el que deja la bóveda al
        // abrir— y no un renglón con una rueda: así la lista no salta al llegar.
        <div role="status" aria-label={t('files.loading')}>
          <FileListSkeleton />
        </div>
      ) : items.length === 0 && search.trim() ? (
        // Una búsqueda sin resultados no es una carpeta vacía: decía «Esta carpeta está
        // vacía» y no dejaba volver más que borrando a mano.
        <EmptyState
          title={t('files.search.emptyTitle', { query: search.trim() })}
          description={t('files.search.emptyBody')}
          spot="emptySearch"
          action={
            <Button variant="secondary" size="sm" onClick={() => setQuery('')}>
              {t('files.search.clear')}
            </Button>
          }
        />
      ) : items.length === 0 ? (
        // Con la ilustración de Drive, como la Papelera vacía y como la nativa: sin
        // ella el vacío eran dos renglones pegados arriba de una hoja en blanco.
        <EmptyState
          spot="emptyDrive"
          title={t(section === 'favorites' ? 'favorites.emptyTitle' : 'files.empty.title')}
          description={t(section === 'favorites' ? 'favorites.emptyBody' : 'files.empty.body')}
          action={
            section === 'my' ? (
              <div class="flex flex-wrap items-center justify-center gap-2">
                <Button
                  size="sm"
                  leadingIcon={<Glyph name="upload" size={16} />}
                  disabled={busy || !initialized}
                  onClick={() => inputRef.current?.click()}
                >
                  {t('files.empty.cta')}
                </Button>
                <Button
                  variant="secondary"
                  size="sm"
                  leadingIcon={<Glyph name="folder" size={16} />}
                  disabled={busy || !initialized}
                  onClick={() => {
                    setName('');
                    setEdit({ kind: 'create' });
                  }}
                >
                  {t('files.new.folder')}
                </Button>
              </div>
            ) : undefined
          }
        />
      ) : visibles && visibles.length === 0 ? (
        <EmptyState
          spot="emptySearch"
          {...(search.trim() && filtrando(filtro)
            ? {
                title: t('files.search.filteredEmpty'),
                action: (
                  <Button variant="secondary" size="sm" onClick={() => afinar(SIN_FILTRO)}>
                    {t('files.search.clearFilters')}
                  </Button>
                ),
              }
            : cursor
              ? {
                  title: t('files.loadMoreFailed'),
                  action: (
                    <Button variant="secondary" size="sm" onClick={() => void loadMore()}>
                      {t('files.loadMore')}
                    </Button>
                  ),
                }
              : {
                  title: t('files.type.empty'),
                  action: (
                    <Button variant="secondary" size="sm" onClick={() => filtrar('todo')}>
                      {t('files.type.all')}
                    </Button>
                  ),
                })}
        />
      ) : vista === 'grid' ? (
        // La rejilla no se virtualiza (columnas fluidas por ancho): se pagina con un
        // «Cargar más», como en el Drive de servidor.
        <div class="sytue-reserva-flotante min-h-0 flex-1 overflow-y-auto px-4 pt-1 pb-4">
          {tramos?.length
            ? tramos.map((tramo, i) => (
                <section key={tramo.titulo} aria-label={tramo.titulo}>
                  <h2 class="sytue-overline text-text-subtle pt-3 pb-2">{tramo.titulo}</h2>
                  {rejilla((visibles ?? []).slice(tramo.desde, tramos[i + 1]?.desde), tramo.desde)}
                </section>
              ))
            : rejilla(visibles ?? items, 0)}
          {cursor && !(section === 'my' && search.trim()) ? (
            <div class="flex justify-center pt-5">
              <Button variant="secondary" size="sm" loading={more} onClick={() => void loadMore()}>
                {t('files.loadMore')}
              </Button>
            </div>
          ) : null}
        </div>
      ) : (
        <FileList
          items={visibles ?? items}
          listaRef={listaRef}
          tramos={tramos}
          {...(ordena ? { orden, onOrdenar: ordenarPor } : {})}
          selectedIds={selected}
          selectionActive={nSel > 0}
          onToggleSelect={toggleSelect}
          onDragItem={arrastre.onDragItem}
          onDropOnFolder={arrastre.onDropOnFolder}
          allSelected={todoMarcado}
          someSelected={nSel > 0 && !todoMarcado}
          onToggleAll={toggleSelectAll}
          onShowInFolder={
            section === 'recent' || section === 'favorites' || search.trim()
              ? showInFolder
              : undefined
          }
          showLocation={section === 'recent' || section === 'favorites' || !!search.trim()}
          favoriteIds={favoriteIds}
          onToggleFavorite={busy ? undefined : toggleFavorite}
          hasMore={!!cursor}
          loadingMore={more}
          onLoadMore={() => void loadMore()}
          onOpen={open}
          onDownload={download}
          folderDownload
          onRename={(item) => {
            setName(item.name);
            setEdit({ kind: 'rename', item });
          }}
          onMove={(item) => setMoviendo({ items: [item], cambios: [] })}
          onCopy={busy ? undefined : (item) => void copiar(item)}
          onDelete={remove}
          onVersions={setVersions}
          onDetails={setDetalles}
          onResumen={setResumen}
          fijar={fijar}
        />
      )}
      {resumen ? (
        <ResumenIA
          t={t}
          locale={locale}
          path={resumen.path}
          nombre={resumen.name}
          leer={async (signal) =>
            textoParaResumir(
              new Uint8Array(
                await (await data.blob(resumen, MAX_LEER_RESUMEN, signal)).arrayBuffer(),
              ),
            )
          }
          onClose={() => setResumen(null)}
        />
      ) : null}
      {edit ? (
        <Modal
          open
          onClose={() => {
            if (!busy) setEdit(null);
          }}
          title={t(
            edit.kind === 'create'
              ? edit.dentro
                ? 'files.selection.newFolder'
                : 'files.newFolder.title'
              : edit.item?.isDirectory
                ? 'files.rename.folderTitle'
                : 'files.rename.fileTitle',
          )}
          footer={
            <>
              <Button variant="secondary" disabled={busy} onClick={() => setEdit(null)}>
                {t('files.cancel')}
              </Button>
              <Button disabled={busy || !name.trim()} onClick={() => void save()}>
                {t(edit.kind === 'create' ? 'files.create' : 'files.rename.cta')}
              </Button>
            </>
          }
        >
          <Input
            value={name}
            aria-label={t(edit.kind === 'create' ? 'files.newFolder.label' : 'files.rename.label')}
            onInput={(event) => setName(event.currentTarget.value)}
            onKeyDown={(event) => {
              if (event.key === 'Enter') {
                event.preventDefault();
                void save();
              }
            }}
          />
        </Modal>
      ) : null}
      {moviendo ? (
        <MoveDialog
          item={moviendo.items[0]!}
          items={moviendo.items}
          onClose={() => setMoviendo(null)}
          mover={async (it, destino) => {
            moviendo.cambios.push(await data.mover(it, destino));
          }}
          deshacer={() => void deshacer(moviendo.cambios)}
          onMoved={() => {
            setMoviendo(null);
            limpiarSeleccion();
            reload();
          }}
        />
      ) : null}
      {renombrando ? (
        <RenombrarLoteDialog
          elegidos={renombrando.items.map(conNombre)}
          ocupados={renombrando.ocupados}
          onClose={() => setRenombrando(null)}
          onAplicar={(filas) => void renombrarLote(filas)}
        />
      ) : null}
      {espacio ? (
        <EspacioDialog
          inicial={espacio}
          revision={revision}
          onClose={() => setEspacio(null)}
          onMostrar={(item) => {
            setEspacio(null);
            showInFolder(item);
          }}
          onPapelera={(items) => {
            setEspacio(null);
            setLotePapelera(items);
          }}
        />
      ) : null}
      {pregunta ? <RepetidosDialog key={pregunta.file.name} {...pregunta} /> : null}
      {/* Varios a la papelera de una vez: se confirma, como en el Drive de servidor. */}
      <Modal
        open={lotePapelera !== null}
        onClose={() => setLotePapelera(null)}
        title={t('files.batch.trashTitle')}
        size="sm"
        footer={
          <>
            <Button variant="ghost" disabled={busy} onClick={() => setLotePapelera(null)}>
              {t('files.cancel')}
            </Button>
            <Button variant="danger" loading={busy} onClick={() => void papeleraLote()}>
              {t('files.batch.trashCta')}
            </Button>
          </>
        }
      >
        <p class="text-text-muted text-base">
          {t('files.batch.trashBody', { count: lotePapelera?.length ?? 0 })}
        </p>
      </Modal>
      {preview ? (
        <PrivatePreview
          item={preview}
          onClose={() => setPreview(null)}
          onDownload={download}
          anterior={vecinoDe(visibles ?? [], preview, -1)}
          siguiente={vecinoDe(visibles ?? [], preview, 1)}
          siguienteImagen={imagenSiguiente(visibles ?? [], preview)}
          posicion={posicionEn(visibles ?? [], preview)}
          onEditar={(item) => {
            setPreview(null);
            setEditando({ item });
          }}
          onExtraer={
            section === 'my' ? (zip, ficheros) => void extraerZip(zip, ficheros) : undefined
          }
          onCambiar={(item) => {
            remember(item);
            setPreview(item);
          }}
        />
      ) : null}
      <ShortcutsModal
        open={atajosOpen}
        title={t('shortcuts.title')}
        groups={gruposDeAtajos(t, undefined, ACCIONES_BOVEDA)}
        onClose={() => setAtajosOpen(false)}
      />
      {editando ? (
        <TextoDialog
          item={editando.item}
          inicial={editando.inicial}
          carpeta={path}
          onClose={() => setEditando(null)}
          onGuardado={reload}
        />
      ) : null}
      {detalles ? (
        <DetailsDialog
          item={detalles}
          cargar={(signal) => data.detalles(detalles, signal)}
          onClose={() => setDetalles(null)}
          onVersions={(item) => {
            setDetalles(null);
            setVersions(item);
          }}
        />
      ) : null}
      {versions ? (
        <VersionsDialog
          item={versions}
          onClose={() => setVersions(null)}
          onRestored={() => {
            setVersions(null);
            reload();
          }}
        />
      ) : null}
    </div>
  );
  return (
    <MovimientoDrive.Provider value={arrastre.movimiento}>{pantalla}</MovimientoDrive.Provider>
  );
}
