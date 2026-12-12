/* SPDX-License-Identifier: Apache-2.0 */
import { useCallback, useEffect, useLayoutEffect, useMemo, useRef, useState } from 'preact/hooks';
import {
  BotonFlotante,
  BulkActionBar,
  Button,
  DURACION_DESHACER,
  EmptyState,
  Icon,
  Input,
  MenuItem,
  Migas,
  Modal,
  SectionHeader,
  SegmentedControl,
  ShortcutsModal,
  Spinner,
  cx,
  enTandas,
  idsDelRango,
  marcarAppLista,
  useToast,
  useUltimo,
  type VirtualListHandle,
} from '@sytue/ui';
import { useI18n } from '@sytue/i18n/preact';
import type { DriveResource } from '@sytue/api-clients';
import { MatrixSecurityError, PrivateDriveError } from '@sytue/offline/matrix';
import { usePrivateDrive, ZipDemasiadoGrande } from '../client/private-browser.js';
import { useT, type DriveMessageKey } from '../i18n/index.js';
import { accionDeEvento, gruposDeAtajos, type AccionAtajo } from '../lib/atajos.js';
import { agruparPorFecha } from '../lib/grupos-fecha.js';
import {
  esOrdenDelServicio,
  guardarVista,
  leerVista,
  ordenarRecursos,
  type Vista,
} from '../lib/orden.js';
import { FILTROS_TIPO, filtrarPorTipo, migasDe, vecinoDe, type FiltroTipo } from '../lib/tipos.js';
import { Glyph } from './glyphs.js';
import { SelectorOrden, useOrdenRecordado } from './SelectorOrden.js';
import { VersionsDialog } from './VersionsDialog.js';
import {
  collectDropEntries,
  FileGrid,
  FileIcon,
  FileList,
  FileListSkeleton,
  formatDate,
  formatSize,
  MoveDialog,
  previewKind,
  RECENT_GROUP_TITLE,
  TrashView,
  type UploadEntry,
} from './FileBrowser.js';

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

const ROTULO_TIPO: Record<FiltroTipo, DriveMessageKey> = {
  todo: 'files.type.all',
  carpetas: 'files.type.folders',
  documentos: 'files.type.documents',
  pdf: 'files.type.pdf',
  imagenes: 'files.type.images',
  media: 'files.type.media',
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
    [more, setMore] = useState(false);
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
  const [loteMover, setLoteMover] = useState<DriveResource[] | null>(null),
    [lotePapelera, setLotePapelera] = useState(false);
  // «Mostrar en su carpeta»: qué marcar y llevar a la vista cuando llegue la carpeta.
  const revelarRef = useRef<{ carpeta: string; id: string } | null>(null);
  const listaRef = useRef<VirtualListHandle>(null);
  // Ficheros del sistema arrastrados encima: el velo de «Suelta aquí para subir». Se
  // cuentan las entradas y salidas, porque los hijos disparan `dragleave` al entrar en
  // ellos y el velo parpadeaba.
  const [arrastrando, setArrastrando] = useState(false);
  const profundidadRef = useRef(0);
  // La subida en curso: «Subiendo 2/5: acta.pdf», con su barra.
  const [subida, setSubida] = useState<{ current: number; total: number; name: string } | null>(
    null,
  );
  // `sytue:app-ready`: la carpeta ya enseña sus archivos (o por qué no).
  useEffect(() => {
    if (items !== null || failed) marcarAppLista();
  }, [items, failed]);
  const [preview, setPreview] = useState<DriveResource | null>(null),
    [moving, setMoving] = useState<DriveResource | null>(null);
  const [versions, setVersions] = useState<DriveResource | null>(null);
  const [edit, setEdit] = useState<{ kind: 'create' | 'rename'; item?: DriveResource } | null>(
      null,
    ),
    [name, setName] = useState('');
  const requestsRef = useRef<AbortSignal | null>(null);
  const fetchingRef = useRef(false);
  const inputRef = useRef<HTMLInputElement>(null);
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
          setPreview(await data.resolve(initial.get('preview')!, signal));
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
      if (!signal.aborted) toast.notify({ tone: 'danger', title: t('files.loadMoreFailed') });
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
    const filtrados = filtrarPorTipo(items, tipo);
    // «Recientes», por días («Hoy», «Ayer»…), como en el Drive de servidor: era una
    // lista plana donde lo de esta mañana y lo del mes pasado se veían iguales.
    if (section === 'recent') return enTramosDeFecha(filtrados, t);
    return {
      items: ordena ? ordenarRecursos(filtrados, orden, locale) : filtrados,
      tramos: undefined,
    };
  }, [items, tipo, section, ordena, orden, locale, t]);
  const visibles = vistos?.items ?? null,
    tramos = vistos?.tramos;
  // Un orden que no es el del servicio necesita la carpeta entera: con media carpeta,
  // «los más grandes» serían los más grandes de lo cargado. Son las filas de metadatos
  // del repositorio local (páginas de 500), no los ficheros.
  useEffect(() => {
    if (ordena && cursor && !more && !esOrdenDelServicio(orden)) void loadMore();
  }, [ordena, cursor, more, orden, loadMore]);
  const filtrar = (f: FiltroTipo) => {
    setTipo(f);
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
    void data
      .download(item)
      .catch(() => toast.notify({ tone: 'danger', title: t('preview.failed') }));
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
  const toggleFavorite = (item: DriveResource) => {
    if (busy || !item.id) return;
    setBusy(true);
    void data.api
      .setFavorite(item, !favoriteIds.has(item.id))
      .then(reload)
      .catch(() => toast.notify({ tone: 'danger', title: t('files.favorite.failed') }))
      .finally(() => setBusy(false));
  };
  const remove = (item: DriveResource) => {
    if (busy) return;
    setBusy(true);
    void data.api
      .remove(item.path)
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
                  .catch(() => toast.notify({ tone: 'danger', title: t('files.delete.failed') }));
            },
          },
        });
      })
      .catch(() => toast.notify({ tone: 'danger', title: t('files.delete.failed') }))
      .finally(() => setBusy(false));
  };
  // Los atajos de la hoja de Drive que tienen sentido aquí: buscar, subir, nueva carpeta,
  // la propia hoja, «v» para cambiar de vista y los de la selección (Supr, F2, ⌘A; Escape
  // la vacía desde `BulkActionBar`). El oyente se enlaza una vez y lee lo último por
  // `useUltimo`, como el del Drive de servidor.
  const alPulsarAtajo = useUltimo((e: KeyboardEvent): void => {
    const puedeCrear = section === 'my' && initialized && !busy;
    const accion = accionDeEvento(e, { offline: false });
    const una = seleccionados.length === 1 ? seleccionados[0] : undefined;
    if (accion === 'help') setAtajosOpen(true);
    else if (accion === 'toggleView') cambiarVista(vista === 'list' ? 'grid' : 'list');
    else if (accion === 'selectAll' && seleccionables.length > 0)
      setSelected(new Set(seleccionables));
    else if (accion === 'trash' && !busy && seleccionados.length > 1) setLotePapelera(true);
    else if (accion === 'trash' && !busy && una) remove(una);
    else if (accion === 'rename' && !busy && una) {
      setName(una.name);
      setEdit({ kind: 'rename', item: una });
    } else if (accion === 'search' && section === 'my')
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
  async function upload(entries: UploadEntry[]) {
    if (busy || !initialized || section !== 'my' || !entries.length) return;
    setBusy(true);
    try {
      const made = new Set<string>();
      for (const [i, entry] of entries.entries()) {
        setSubida({ current: i + 1, total: entries.length, name: entry.file.name });
        let target = path;
        for (const part of entry.dir.split('/').filter(Boolean)) {
          if (part === '.' || part === '..') throw new MatrixSecurityError('reference');
          target = join(target, part);
          if (!made.has(target)) {
            // Existing folders are reused; a file or a conflict never becomes a guessed destination.
            try {
              const found = await data.resolve(target);
              if (!found.isDirectory) throw new MatrixSecurityError('reference');
            } catch (error) {
              if (!(error instanceof PrivateDriveError) || error.reason !== 'not_found')
                throw error;
              await data.api.createFolder(target);
            }
            made.add(target);
          }
        }
        await data.api.upload(join(target, entry.file.name), entry.file);
      }
      reload();
      toast.notify({ tone: 'success', title: t('files.upload.done', { count: entries.length }) });
    } catch {
      toast.notify({ tone: 'danger', title: t('shared.uploadFailed') });
      reload();
    } finally {
      setSubida(null);
      setBusy(false);
    }
  }
  // «Papelera» con varios marcados (confirmado antes): de uno en uno, con el «Deshacer»
  // de siempre para lo que llegó a irse.
  async function papeleraLote() {
    const lote = seleccionados;
    if (busy || lote.length === 0) return;
    setBusy(true);
    const { hechos, fallidos } = await enTandas(lote, (it) => data.api.remove(it.path), 1);
    setBusy(false);
    setLotePapelera(false);
    limpiarSeleccion();
    reload();
    if (fallidos.length > 0) {
      toast.notify({ tone: 'danger', title: t('files.batch.trashFailed') });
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
    const { hechos, fallidos } = await enTandas(
      lote,
      (it) => data.api.restore(it.id!, it.isDirectory ? 'folder' : 'file'),
      1,
    );
    toast.notify(
      fallidos.length === 0
        ? { tone: 'success', title: t('files.batch.restored', { count: hechos.length }) }
        : { tone: 'danger', title: t('files.batch.restorePartial', { count: fallidos.length }) },
    );
    reload();
  }
  async function save() {
    if (!edit || busy || !name.trim()) return;
    setBusy(true);
    try {
      if (edit.kind === 'create') await data.api.createFolder(join(path, name));
      else if (edit.item) await data.api.rename(edit.item.path, name);
      setEdit(null);
      reload();
    } catch {
      toast.notify({
        tone: 'danger',
        title: t(edit.kind === 'create' ? 'files.newFolder.failed' : 'files.rename.failed'),
      });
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
      onMove={setMoving}
      onDelete={remove}
      onVersions={setVersions}
      favoriteIds={favoriteIds}
      onToggleFavorite={busy ? undefined : toggleFavorite}
      selectedIds={selected}
      selectionActive={nSel > 0}
      onToggleSelect={(item, i, shift) => toggleSelect(item, desde + i, shift)}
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
  return (
    <div
      class="relative flex h-full min-h-[60dvh] flex-col"
      onDragEnter={(event) => {
        if (!conFicheros(event) || !puedeSubir) return;
        event.preventDefault();
        profundidadRef.current += 1;
        if (!busy) setArrastrando(true);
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
        void collectDropEntries(event.dataTransfer)
          .then(upload)
          .catch(() => toast.notify({ tone: 'danger', title: t('shared.uploadFailed') }));
      }}
    >
      {/* El velo de «Suelta aquí para subir», el del Drive de servidor: sin él, soltar
          ficheros encima de la bóveda funcionaba sin que nada lo dijera. Decorativo: la
          subida la anuncia su barra. `pointer-events-none`: el drop llega al contenedor. */}
      {arrastrando ? (
        <div
          class="border-primary bg-bg pointer-events-none absolute inset-2 z-20 grid place-items-center rounded-xl border-2 border-dashed"
          aria-hidden="true"
          data-drive-velo
        >
          <div class="text-text flex flex-col items-center gap-2">
            <span class="text-primary-text grid h-12 w-12 place-items-center">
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
        <div class="flex flex-wrap items-center justify-between gap-3 p-4">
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
          <div class="flex flex-wrap items-center gap-2">
            {/* «Ordenar» donde no hay cabeceras de columna: en la cuadrícula y en la
                lista del teléfono (sus cabeceras de tamaño y fecha no se ven). */}
            {ordena ? (
              <div class={cx(vista === 'list' && 'md:hidden')}>
                <SelectorOrden orden={orden} onOrdenar={ordenarPor} t={t} />
              </div>
            ) : null}
            {/* «Actualizar», no «Reintentar»: el botón está siempre en la barra, y con el rótulo
                del reintento una carpeta sana parecía haber fallado. */}
            <Button variant="secondary" disabled={busy || !initialized} onClick={refresh}>
              {t('files.refresh')}
            </Button>
            {selectorVista}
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
              <MenuItem
                icon={<Glyph name="folder" size={16} />}
                onClick={() => {
                  setName('');
                  setEdit({ kind: 'create' });
                }}
              >
                {t('files.newFolder.title')}
              </MenuItem>
            </>
          }
        />
      ) : null}
      {section === 'my' ? (
        <div class="px-4 pb-4">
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
        </div>
      ) : null}
      {items && (items.length > 0 || tipo !== 'todo') ? (
        // En el teléfono, UNA fila que se desliza (`data-scroll-x`, el desplazamiento a
        // propósito de design.md §3.3) y no dos: «Vídeo y audio» caía solo a un segundo
        // renglón, otra barra más antes de la primera fila. Desde `sm:` envuelve como
        // estaba, que ahí caben todos.
        <div
          class={cx(
            'flex gap-1 px-4 pb-3 max-sm:overflow-x-auto sm:flex-wrap',
            section !== 'my' && 'pt-3',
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
              onClick={() => filtrar(f)}
            >
              {t(ROTULO_TIPO[f])}
            </Button>
          ))}
        </div>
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
          <div class="ml-auto flex flex-wrap items-center gap-2">
            <Button
              variant="secondary"
              size="sm"
              leadingIcon={<Glyph name="folderMove" size={16} />}
              disabled={busy}
              onClick={() => setLoteMover(seleccionados)}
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
            <Button
              variant="danger"
              size="sm"
              leadingIcon={<Glyph name="trash" size={16} />}
              disabled={busy}
              onClick={() => {
                if (nSel === 1) remove(seleccionados[0]!);
                else setLotePapelera(true);
              }}
            >
              {t('files.selection.trash')}
            </Button>
          </div>
        </BulkActionBar>
      ) : null}
      {/* La subida, fichero a fichero: «Subiendo 2/5: acta.pdf» con su barra. Antes solo
          se apagaba el «+» y, con muchos ficheros, nada decía cuánto faltaba. */}
      {subida ? (
        <div
          class="border-border bg-bg-subtle border-b px-4 py-2"
          role="status"
          aria-live="polite"
          aria-label={t('files.uploadProgress.aria', {
            current: subida.current,
            total: subida.total,
          })}
        >
          <div class="text-text flex items-center gap-3 text-sm">
            <Spinner size={16} />
            <span class="min-w-0 truncate">
              {t('files.uploadProgress.text', {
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
      ) : null}
      <input
        ref={inputRef}
        type="file"
        multiple
        hidden
        onChange={(event) => {
          const files = Array.from(event.currentTarget.files ?? []);
          event.currentTarget.value = '';
          void upload(files.map((file) => ({ file, dir: '' })));
        }}
      />
      {data.session.uploadFailed ? (
        <p class="text-danger-text px-4 text-sm" role="alert">
          {t('shared.uploadFailed')}{' '}
          <Button
            variant="ghost"
            disabled={busy}
            onClick={() => {
              void data.session.resume().catch(() => {});
            }}
          >
            {t('files.retry')}
          </Button>
        </p>
      ) : null}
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
      ) : !items ? (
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
        />
      ) : visibles && visibles.length === 0 ? (
        <EmptyState
          spot="emptySearch"
          title={t('files.type.empty')}
          action={
            <Button variant="secondary" size="sm" onClick={() => filtrar('todo')}>
              {t('files.type.all')}
            </Button>
          }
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
          onMove={setMoving}
          onDelete={remove}
          onVersions={setVersions}
        />
      )}
      {edit ? (
        <Modal
          open
          onClose={() => {
            if (!busy) setEdit(null);
          }}
          title={t(
            edit.kind === 'create'
              ? 'files.newFolder.title'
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
      {moving ? (
        <MoveDialog
          item={moving}
          onClose={() => setMoving(null)}
          onMoved={() => {
            setMoving(null);
            reload();
          }}
        />
      ) : null}
      {loteMover && loteMover.length > 0 ? (
        <MoveDialog
          item={loteMover[0]!}
          items={loteMover}
          onClose={() => setLoteMover(null)}
          onMoved={() => {
            setLoteMover(null);
            limpiarSeleccion();
            reload();
          }}
        />
      ) : null}
      {/* Varios a la papelera de una vez: se confirma, como en el Drive de servidor. */}
      <Modal
        open={lotePapelera}
        onClose={() => {
          if (!busy) setLotePapelera(false);
        }}
        title={t('files.batch.trashTitle')}
        size="sm"
        footer={
          <>
            <Button variant="ghost" disabled={busy} onClick={() => setLotePapelera(false)}>
              {t('files.cancel')}
            </Button>
            <Button variant="danger" loading={busy} onClick={() => void papeleraLote()}>
              {t('files.batch.trashCta')}
            </Button>
          </>
        }
      >
        <p class="text-text-muted text-base">{t('files.batch.trashBody', { count: nSel })}</p>
      </Modal>
      {preview ? (
        <PrivatePreview
          item={preview}
          onClose={() => setPreview(null)}
          onDownload={download}
          anterior={vecinoDe(visibles ?? [], preview, -1)}
          siguiente={vecinoDe(visibles ?? [], preview, 1)}
          posicion={posicionEn(visibles ?? [], preview)}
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
}
function PrivatePreview({
  item,
  onClose,
  onDownload,
  anterior,
  siguiente,
  onCambiar,
  posicion,
}: {
  item: DriveResource;
  onClose: () => void;
  onDownload: (item: DriveResource) => void;
  /** Los ficheros de al lado en la lista que se ve: ← y → pasan de uno a otro. */
  anterior?: DriveResource | null;
  siguiente?: DriveResource | null;
  onCambiar?: (item: DriveResource) => void;
  /** «3 de 12» entre los ficheros de la lista (las carpetas no cuentan). */
  posicion?: { current: number; total: number } | null;
}) {
  const data = usePrivateDrive(),
    { locale } = useI18n(),
    t = useT(locale),
    kind = previewKind(item),
    // Lo que tiene visor (texto, imagen, PDF). Lo demás no se descifra para nada: se
    // enseña su ficha. Antes se quedaba en «No se pudo abrir», como si fallara.
    conVisor = kind === 'text' || kind === 'image' || kind === 'pdf';
  const [url, setURL] = useState<string | null>(null),
    [text, setText] = useState<string | null>(null),
    [failed, setFailed] = useState(false);
  useEffect(() => {
    let live = true,
      owned: string | undefined;
    const controller = new AbortController();
    setFailed(false);
    setURL(null);
    setText(null);
    if (!conVisor) return;
    void (async () => {
      try {
        if (kind === 'text') {
          const blob = await data.blob(item, 1_000_000, controller.signal),
            value = new TextDecoder('utf-8', { fatal: true }).decode(await blob.arrayBuffer());
          if (live) setText(value);
        } else if (kind === 'image' || kind === 'pdf') {
          owned = await data.blobURL(item, 32 * 1024 * 1024, controller.signal);
          if (live) setURL(owned);
          else data.releaseURL(owned);
        }
      } catch {
        if (live) setFailed(true);
      }
    })();
    return () => {
      live = false;
      controller.abort();
      if (owned) data.releaseURL(owned);
    };
  }, [data, item, kind, conVisor]);
  // ← y → pasan al fichero de al lado sin cerrar: mirar diez fotos eran diez «abrir y
  // cerrar». `useLayoutEffect` engancha la escucha al montar el diálogo sin esperar al
  // siguiente fotograma (en CI o con pulsaciones rápidas `useEffect` puede llegar tarde).
  useLayoutEffect(() => {
    const onKey = (e: KeyboardEvent): void => {
      if (e.altKey || e.ctrlKey || e.metaKey) return;
      const destino = e.key === 'ArrowLeft' ? anterior : e.key === 'ArrowRight' ? siguiente : null;
      if (!destino || !onCambiar) return;
      e.preventDefault();
      onCambiar(destino);
    };
    document.addEventListener('keydown', onKey);
    return () => document.removeEventListener('keydown', onKey);
  }, [anterior, siguiente, onCambiar]);
  return (
    <Modal
      open
      size="lg"
      title={item.name}
      onClose={onClose}
      footer={
        <>
          {onCambiar ? (
            <>
              <Button
                variant="ghost"
                disabled={!anterior}
                onClick={() => anterior && onCambiar(anterior)}
              >
                {t('preview.prev')}
              </Button>
              <Button
                variant="ghost"
                disabled={!siguiente}
                onClick={() => siguiente && onCambiar(siguiente)}
              >
                {t('preview.next')}
              </Button>
            </>
          ) : null}
          <Button variant="secondary" onClick={() => onDownload(item)}>
            {t('action.download')}
          </Button>
        </>
      }
    >
      {posicion && posicion.total > 1 ? (
        <p class="sytue-meta mb-2 tabular-nums" data-drive-posicion>
          {t('preview.position', posicion)}
        </p>
      ) : null}
      {!conVisor ? (
        // La ficha: icono, nombre, tamaño y fecha, y por qué no hay vista previa, con
        // «Descargar» abajo. La misma que la de la app nativa.
        <div class="flex flex-col items-center gap-3 py-8 text-center" data-drive-ficha>
          <FileIcon resource={item} size={64} />
          <p class="text-text max-w-full text-base font-semibold break-words">{item.name}</p>
          <p class="sytue-meta tabular-nums">
            {[formatSize(locale, item.size), item.modifiedAt && formatDate(locale, item.modifiedAt)]
              .filter(Boolean)
              .join(' · ')}
          </p>
          <p class="text-text-muted max-w-sm">{t('preview.unsupported')}</p>
        </div>
      ) : failed ? (
        <p role="alert">{t('preview.failed')}</p>
      ) : text !== null ? (
        <pre class="max-h-[65dvh] overflow-auto break-words whitespace-pre-wrap">{text}</pre>
      ) : url && kind === 'image' ? (
        <img src={url} alt={item.name} class="mx-auto max-h-[65dvh] max-w-full object-contain" />
      ) : url && kind === 'pdf' ? (
        <iframe src={url} title={item.name} sandbox="" class="h-[65dvh] w-full" />
      ) : (
        <p class="flex items-center gap-2" role="status">
          <Spinner size={18} />
          {t('preview.loading')}
        </p>
      )}
    </Modal>
  );
}
