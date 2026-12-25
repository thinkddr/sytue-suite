/**
 * ContactsApp — isla raíz de Sytue Contacts. Monta la Sytue Shell y, debajo, el
 * AppShell canónico (sidebar de libretas + lista filtrable de contactos + ficha).
 * Crear/editar/eliminar vía ContactModal -> BFF CardDAV (servicio Go Sytue
 * Contacts). Estética Sytue, modo claro/oscuro. docs/CONVENTIONS.md §1, §5.
 */
import { Fragment, type JSX } from 'preact';
import { useCallback, useEffect, useMemo, useRef, useState } from 'preact/hooks';
import { SytueShell, ImportData, LinkedServices, pideCrear } from '@sytue/shell';
import { MatrixStorageGate } from '@sytue/shell/vault';
import { useConnectivity } from '@sytue/offline/preact';
import {
  AppShell,
  Sidebar,
  SidebarSection,
  SidebarItem,
  Avatar,
  Button,
  Dropdown,
  FieldGroup,
  Input,
  Icon,
  MenuItem,
  Modal,
  Radio,
  Skeleton,
  Spinner,
  List,
  ListItem,
  VirtualList,
  type VirtualListHandle,
  ShortcutsModal,
  EmptyState,
  SectionHeader,
  cx,
  describedBy,
  useBarraUnica,
  useConfirm,
  useToast,
  useLongPress,
  BulkActionBar,
  withBase,
  BotonFlotante,
  esAtajoDeApp,
  Checkbox,
  Glifo,
  useUltimo,
  Resaltado,
  useEnHoja,
  MenuSeparator,
  marcarAppLista,
} from '@sytue/ui';
import type { SytueUser } from '@sytue/auth';
import { appUrl } from '@sytue/config';
import { contiene, intlTag, type Locale } from '@sytue/i18n';
import { useT, type T } from '../i18n/index.js';
import { BirthdaysModal } from './BirthdaysModal.js';
import { proximosCumpleanos } from '../client/cumpleanos.js';
import { apellidoDe, fichaBuscable } from '../client/busqueda.js';
import { casa, leerConsulta } from '../client/consulta.js';
import { conToda } from '../client/papeleraEntera.js';
import {
  anotarDistintos,
  anotarVisto,
  claveDeGrupo,
  leerDistintos,
  leerVistos,
} from '../client/recuerdos.js';
import {
  claveDeOrden,
  guardarOrden,
  leerOrden,
  ordenar,
  type OrdenLista,
} from '../client/orden.js';
import {
  filasDeGrupos,
  gruposPorOrganizacion,
  listaConCabeceras,
  type FilaLista,
} from '../client/iniciales.js';
import {
  batchFavorite,
  batchGroupMembers,
  batchTrash,
  createAddressBook,
  createGroup,
  deleteAddressBook,
  deleteContact,
  deleteGroup,
  importCsv,
  listAddressBooks,
  listContacts,
  sincronizarDirectorio,
  listFavorites,
  listGroups,
  listTrash,
  photoUrl,
  purgeContact,
  renameAddressBook,
  restoreContact,
  saveContact,
  toggleFavorite,
  updateGroup,
  type AddressBook,
  type Contact,
  type ContactGroup,
  type ContactInput,
  type TrashItem,
} from '../client/contactsApi.js';
import { buildMergeInput, unionValues } from '../client/merge.js';
import { parseVcardDetails } from '../lib/vcard.js';
import { findDuplicateGroups } from '../client/duplicates.js';
import { downloadVcf, exportFilename, hasEmbeddedPhoto, importVcf } from '../client/vcard.js';
import { getAccessToken } from '@sytue/auth/client';
import { ContactModal, type EditingContact } from './ContactModal.js';
import { ContactDetail, FavoriteToggle } from './ContactDetail.js';
import {
  correosDe,
  correosParaCopiar,
  enlaceCorreoATodos,
  enlaceRedactar,
  enlaceReunion,
  telefonosParaCopiar,
} from '../client/seleccion.js';
import { avisarPapelera } from './avisoPapelera.js';
import { accionDeAtajo, accionDeFlecha, filaDestino, gruposDeAtajos } from './hojaDeAtajos.js';

interface Props {
  user: SytueUser;
  hubBaseUrl: string;
  /** Idioma ya negociado en el servidor (middleware). Nunca se detecta aquí. */
  locale: Locale;
}

/* Casilla de selección: 16 px de dibujo dentro de una zona de toque de 36 px.
   A 16 px, en el móvil el dedo falla la casilla y lo que ocurre entonces es que
   se abre la ficha, que no era lo que se pedía (WCAG 2.5.8 pide 24 px; la HIG de
   Apple, 44). El margen negativo compensa el relleno para no mover nada de sitio,
   y el envoltorio es un <label> de verdad: es el navegador quien reenvía a la
   casilla lo que se toca en el margen, sin manejadores de más. */
const CHECKBOX_HIT =
  '-m-2.5 grid shrink-0 cursor-pointer place-items-center p-2.5 pointer-coarse:-m-3.5 pointer-coarse:p-3.5';
const CHECKBOX_CLASS = 'border-border h-4 w-4 cursor-pointer accent-[var(--sytue-primary)]';

/** La lista y el buscador, para que el teclado los encuentre (`/`, foco de la fila). */
export const CONTACT_LIST_ID = 'contacts-list';
export const CONTACT_SEARCH_ID = 'contacts-search';

/**
 * Normaliza un UID a su forma desnuda (sin el prefijo urn:uuid:), que es como el
 * backend guarda contacts.uid y como devuelve los favoritos. La vCard servida por
 * CardDAV puede traer el UID con prefijo (p. ej. contactos importados de CSV):
 * así el cruce por UID entre la lista y el conjunto de favoritos es fiable.
 */
function cleanUid(uid: string): string {
  return uid.toLowerCase().startsWith('urn:uuid:') ? uid.slice(9) : uid;
}

export function ContactsApp(props: Props): JSX.Element {
  if (!props.user.id) return <ContactsAppBody {...props} />;
  return (
    <MatrixStorageGate
      actor={props.user.id}
      tenant={props.user.tenant}
      locale={props.locale}
      product="contacts"
    >
      <ContactsAppBody {...props} />
    </MatrixStorageGate>
  );
}

function ContactsAppBody({ user, hubBaseUrl, locale }: Props): JSX.Element {
  const t = useT(locale);
  const offline = useConnectivity() === 'offline';
  const [books, setBooks] = useState<AddressBook[]>([]);
  const [activeBook, setActiveBook] = useState<AddressBook | null>(null);
  const [contacts, setContacts] = useState<Contact[]>([]);
  const [selected, setSelected] = useState<Contact | null>(null);
  const [query, setQuery] = useState('');
  const [loadingBooks, setLoadingBooks] = useState(true);
  const [loadingContacts, setLoadingContacts] = useState(false);
  const [booksError, setBooksError] = useState(false);
  const [contactsError, setContactsError] = useState(false);
  // Contador de reintentos: relanza el efecto de carga de libretas conservando
  // su guarda de desmontaje.
  const [booksAttempt, setBooksAttempt] = useState(0);
  const [modal, setModal] = useState<{ open: boolean; editing: EditingContact | null }>({
    open: false,
    editing: null,
  });
  // Grupos (etiquetas) de la libreta activa y filtro de lista por etiqueta.
  const [groups, setGroups] = useState<ContactGroup[]>([]);
  const [groupsError, setGroupsError] = useState(false);
  const [loadingGroups, setLoadingGroups] = useState(false);
  const [activeGroupId, setActiveGroupId] = useState<string | null>(null);
  // Alta o cambio de nombre de una etiqueta: `editing` null = alta.
  const [labelModal, setLabelModal] = useState<{
    open: boolean;
    editing: ContactGroup | null;
    /** «Crear etiqueta…» desde una ficha o la selección: a quién se le pone al crearla. */
    para?: string[];
  }>({
    open: false,
    editing: null,
  });
  // Alta o cambio de nombre de una LIBRETA: `editing` null = alta. El servicio
  // soportaba crear/renombrar/borrar libretas desde el primer día (igual que las
  // etiquetas); la interfaz solo sabía listar la que ya hubiera.
  const [addressBookModal, setAddressBookModal] = useState<{
    open: boolean;
    editing: AddressBook | null;
  }>({ open: false, editing: null });
  // Superviviente de una fusión «Combinar con…» en curso (abre la MergeModal).
  const [mergeFor, setMergeFor] = useState<Contact | null>(null);
  // Candidatos acotados a un grupo de duplicados (null = toda la libreta).
  const [mergeScope, setMergeScope] = useState<Contact[] | null>(null);
  // Modal de revisión de duplicados abierto.
  const [reviewingDups, setReviewingDups] = useState(false);
  // Grupos que alguien ya miró y no eran la misma persona, y las últimas fichas abiertas.
  const [distintos, setDistintos] = useState<string[]>(() => leerDistintos(user.id));
  const [vistos, setVistos] = useState<string[]>(() => leerVistos(user.id));
  // UID de los contactos destacados del usuario (cross-libreta) + filtro activo.
  const [favorites, setFavorites] = useState<Set<string>>(new Set());
  const [favFilter, setFavFilter] = useState(false);
  // «Ordenar por apellido» (client/orden.ts): de quien mira, en este navegador.
  const [orden, setOrden] = useState<OrdenLista>(() => leerOrden(user.id));
  // Modal de papelera abierto.
  const [trashOpen, setTrashOpen] = useState(false);
  // Próximos cumpleaños, del vCard de cada contacto; el contador es a 30 días.
  const [birthdaysOpen, setBirthdaysOpen] = useState(false);
  const cumpleanos = useMemo(() => proximosCumpleanos(contacts, new Date()), [contacts]);
  const cumpleanosPronto = cumpleanos.filter((c) => c.dias <= 30).length;
  // Multiselección: href de los contactos marcados (checkbox por fila). El
  // ancla de shift-click recuerda la última fila pulsada para seleccionar rangos.
  const [selection, setSelection] = useState<Set<string>>(new Set());
  const anchorRef = useRef<number | null>(null);
  // En el teléfono las casillas no se pintan en cada fila: se entra en el modo de
  // selección manteniendo el dedo sobre un contacto o con «Seleccionar» del menú «…»
  // (la vía que no depende del gesto, para el teclado y el lector de pantalla). Con
  // algo marcado también se está en él; `seleccionando` lo mantiene sin nada marcado.
  const [seleccionando, setSeleccionando] = useState(false);
  const enSeleccion = seleccionando || selection.size > 0;
  // Por debajo de 768 —donde la lista y la ficha no caben juntas—, tocar una fila en el
  // modo de selección la marca en vez de abrirla, como en Fotos y en Mail.
  const enHoja = useEnHoja();
  // Contacto pedido por enlace (/contacts/{id}, el del buscador global de la suite):
  // su libreta se abre en vez de la primera y su ficha, al cargar la lista.
  const enlace = useRef<{ book: string; uid: string } | null>(null);
  // La primera lista de contactos ya llegó (o falló): para `sytue:app-ready`.
  const contactosLlegaron = useRef(false);

  // La conectividad puede caer con una edición abierta. Contacts degrada a
  // lectura, así que cierra todos los flujos que escriben y limpia su selección.
  useEffect(() => {
    if (!offline) return;
    setModal({ open: false, editing: null });
    setLabelModal({ open: false, editing: null });
    setAddressBookModal({ open: false, editing: null });
    setMergeFor(null);
    setMergeScope(null);
    setReviewingDups(false);
    setTrashOpen(false);
    setSelection(new Set());
    setSeleccionando(false);
    anchorRef.current = null;
  }, [offline]);

  useEffect(() => {
    let active = true;
    setLoadingBooks(true);
    setBooksError(false);
    // El enlace sale de la URL al leerlo: refrescar no lo reaplica, y un reintento de
    // la carga lo conserva en la ref.
    const pedido = new URLSearchParams(window.location.search);
    const uid = pedido.get('uid');
    if (uid) {
      enlace.current = { book: pedido.get('book') ?? '', uid };
      window.history.replaceState(null, '', window.location.pathname);
    }
    // La libreta «Organización» se pone al día ANTES de listar, para que quien
    // acaba de entrar en la empresa aparezca sin que nadie haga nada. Si falla
    // —el directorio caído, sin permiso— no se dice nada y se sigue: la agenda
    // propia tiene que abrirse igual.
    void sincronizarDirectorio()
      .then(() => listAddressBooks())
      .then(({ addressBooks }) => {
        if (!active) return;
        setBooks(addressBooks);
        const slug = enlace.current?.book;
        setActiveBook(
          addressBooks.find((b) => slug && b.url.replace(/\/+$/, '').endsWith(`/${slug}`)) ??
            addressBooks[0] ??
            null,
        );
      })
      .catch(() => active && setBooksError(true))
      .finally(() => active && setLoadingBooks(false));
    return () => {
      active = false;
    };
  }, [booksAttempt]);

  // «Nuevo contacto» desde el lanzador o la paleta de Sytue One: abre el formulario en
  // blanco cuando ya hay libreta donde guardarlo. La orden se consume al leerla.
  useEffect(() => {
    if (activeBook && !offline && pideCrear()) setModal({ open: true, editing: null });
  }, [activeBook, offline]);

  /** Vacía la selección y sale del modo de selección del teléfono. */
  function clearSelection(): void {
    setSelection(new Set());
    setSeleccionando(false);
    anchorRef.current = null;
  }

  // `reload*` son los de siempre (botones, avisos); `cargar*` devuelven la promesa
  // para que tirar para actualizar sepa cuándo ha terminado.
  function reload(): void {
    void cargarContactos();
  }

  function cargarContactos(): Promise<void> {
    if (!activeBook) return Promise.resolve();
    clearSelection(); // una recarga de la lista invalida la selección por href
    setLoadingContacts(true);
    setContactsError(false);
    return listContacts(activeBook.url)
      .then(({ contacts: list }) => {
        // El orden alfabético depende del idioma (diéresis, ñ, acentos): se
        // compara con el locale del usuario, no con uno fijo.
        const sorted = [...list].sort((a, b) =>
          a.fullName.localeCompare(b.fullName, intlTag(locale)),
        );
        setContacts(sorted);
        const enlazado = enlace.current && sorted.find((c) => c.uid === enlace.current?.uid);
        enlace.current = null;
        // La ficha sigue al dato fresco (etag incluido) tras editar/importar/
        // combinar; si el contacto ya no existe, se deselecciona.
        setSelected(
          (sel) => enlazado || (sel ? (sorted.find((c) => c.href === sel.href) ?? null) : null),
        );
      })
      .catch(() => {
        setContacts([]);
        setContactsError(true);
      })
      .finally(() => {
        contactosLlegaron.current = true;
        setLoadingContacts(false);
      });
  }

  // `sytue:app-ready`: la libreta ya enseña sus contactos (o no hay libreta, o falló
  // la carga). Lo que se presupuesta en vez del LCP y lo que espera la bóveda.
  useEffect(() => {
    if (loadingBooks || loadingContacts) return;
    if (contactosLlegaron.current || booksError || !activeBook) marcarAppLista();
  }, [loadingBooks, loadingContacts, booksError, activeBook]);

  function reloadGroups(): void {
    void cargarEtiquetas();
  }

  function cargarEtiquetas(): Promise<void> {
    if (!activeBook) {
      setGroups([]);
      return Promise.resolve();
    }
    setLoadingGroups(true);
    setGroupsError(false);
    return listGroups(activeBook.url)
      .then(({ groups: list }) => setGroups(list))
      .catch(() => {
        setGroups([]);
        setGroupsError(true);
      })
      .finally(() => setLoadingGroups(false));
  }

  function reloadFavorites(): void {
    void cargarDestacados();
  }

  function cargarDestacados(): Promise<void> {
    return listFavorites()
      .then(({ uids }) => setFavorites(new Set(uids)))
      .catch(() => setFavorites(new Set()));
  }

  // Los destacados son del USUARIO, no de la libreta: `listFavorites()` no recibe
  // la libreta activa. Iban en el efecto de abajo, que corre dos veces al arrancar
  // —una con `activeBook` aún a null y otra cuando la libreta resuelve—, y como
  // `reloadFavorites` no tiene la guarda `if (!activeBook) return` de `reload` y
  // `reloadGroups`, GET /api/favorites salía dos veces idéntico (medido en prod:
  // t+331 ms y t+387 ms, la única petición duplicada de las 18 del arranque).
  // eslint-disable-next-line react-hooks/exhaustive-deps
  useEffect(() => reloadFavorites(), []);

  useEffect(() => {
    setSelected(null);
    setActiveGroupId(null); // las etiquetas son por libreta
    reload();
    reloadGroups();
    // Solo se recarga al cambiar la libreta activa (su URL), no por la
    // identidad de `reload`.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [activeBook?.url]);

  // Tirar para actualizar (`usePullToRefresh` del shell): sin nadie que lo absorba,
  // el gesto recarga la página entera y se pierde la ficha abierta, la etiqueta y
  // la búsqueda. Aquí se recargan en sitio la lista, las etiquetas y los
  // destacados; `reload` ya hace que la ficha siga al dato fresco. Si falló la
  // carga de libretas se reintenta esa. Sin conexión no se absorbe: la recarga
  // vaciaría la lista con un error, y la de la página la sirve la caché offline.
  const alRefrescar = useUltimo((ev: Event) => {
    if (offline) return;
    ev.preventDefault();
    if (booksError || !activeBook) {
      setBooksAttempt((n) => n + 1);
      return;
    }
    const detalle = (ev as CustomEvent<{ esperar?: (p: Promise<unknown>) => void } | null>).detail;
    detalle?.esperar?.(
      Promise.allSettled([cargarContactos(), cargarEtiquetas(), cargarDestacados()]),
    );
  });
  useEffect(() => {
    const oyente = (ev: Event) => alRefrescar.current(ev);
    window.addEventListener('sytue:refresh', oyente);
    return () => window.removeEventListener('sytue:refresh', oyente);
  }, [alRefrescar]);

  /**
   * Destaca o quita el destacado de un contacto (por UID). Actualización
   * optimista del conjunto con reversión; el error lo notifica la ficha.
   */
  async function toggleFav(contact: Contact): Promise<void> {
    const uid = cleanUid(contact.uid);
    const has = favorites.has(uid);
    // Con la estrella en cada fila hay varios destacados en vuelo a la vez: cada uno
    // cambia y revierte SOLO su UID sobre el estado de ese momento, no sobre la
    // instantánea de este cierre, que desharía en pantalla los aciertos de los otros.
    const poner = (on: boolean) =>
      setFavorites((prev) => {
        const n = new Set(prev);
        if (on) n.add(uid);
        else n.delete(uid);
        return n;
      });
    poner(!has);
    try {
      await toggleFavorite(uid, !has);
    } catch (err) {
      poner(has); // revertir
      throw err;
    }
  }

  /**
   * Asigna o quita la etiqueta al contacto (toggle sobre members, MEMBER por
   * UID). Actualización optimista con reversión; el error lo notifica la ficha
   * (useToast solo está disponible bajo la Sytue Shell).
   */
  async function toggleGroupMembership(group: ContactGroup, contact: Contact): Promise<void> {
    const has = group.members.includes(contact.uid);
    const members = has
      ? group.members.filter((uid) => uid !== contact.uid)
      : [...group.members, contact.uid];
    const prev = groups;
    setGroups((gs) => gs.map((g) => (g.id === group.id ? { ...g, members } : g)));
    try {
      const saved = await updateGroup({ id: group.id, name: group.name, members });
      setGroups((gs) => gs.map((g) => (g.id === group.id ? { ...g, ...saved } : g)));
    } catch (err) {
      setGroups(prev);
      throw err;
    }
  }

  /**
   * Fusiona `loser` dentro de `survivor` (ambos de la libreta activa). Orden
   * ATÓMICO, NUNCA invertido:
   *  1) saveContact del superviviente (PUT con If-Match). Si falla —p.ej. 412
   *     por etag viejo, que el BFF reenvía como error genérico—, se recarga el
   *     estado fresco del servidor y se reintenta UNA vez con el etag nuevo,
   *     re-uniendo también los datos frescos de ambas tarjetas.
   *  2) Re-apuntar las etiquetas del perdedor al superviviente (MEMBER por
   *     UID, updateGroup) ANTES de borrar, para no dejar membresías huérfanas.
   *  3) deleteContact del perdedor.
   * Si (2)/(3) fallan tras el PUT, el perdedor queda como duplicado (estado
   * seguro, sin pérdida de datos): se devuelve 'duplicate' para avisar con
   * toast. Si (1) falla, se propaga el error y no se ha tocado nada.
   */
  async function performMerge(
    survivor: Contact,
    loser: Contact,
    merged: ContactInput,
  ): Promise<'merged' | 'duplicate'> {
    if (!activeBook) throw new Error('sin libreta activa');
    const bookUrl = activeBook.url;
    try {
      try {
        await saveContact({
          addressBookUrl: bookUrl,
          // baseVcard = tarjeta del superviviente: conserva sus campos no
          // proyectados (PHOTO/BDAY/ADR/X-*…) al reconstruir la vCard fusionada.
          contactInput: { ...merged, baseVcard: survivor.vcard },
          href: survivor.href,
          ...(survivor.etag ? { etag: survivor.etag } : {}),
        });
      } catch {
        const { contacts: fresh } = await listContacts(bookUrl);
        const freshSurvivor = fresh.find((c) => c.uid === survivor.uid);
        if (!freshSurvivor) throw new Error('el contacto superviviente ya no existe');
        const freshLoser = fresh.find((c) => c.uid === loser.uid) ?? loser;
        await saveContact({
          addressBookUrl: bookUrl,
          contactInput: {
            ...merged,
            emails: unionValues(merged.emails, freshSurvivor.emails, freshLoser.emails),
            phones: unionValues(merged.phones, freshSurvivor.phones, freshLoser.phones),
            baseVcard: freshSurvivor.vcard,
          },
          href: freshSurvivor.href,
          ...(freshSurvivor.etag ? { etag: freshSurvivor.etag } : {}),
        });
      }
      try {
        for (const g of groups) {
          if (!g.members.includes(loser.uid)) continue;
          const members = g.members.filter((uid) => uid !== loser.uid);
          if (!members.includes(survivor.uid)) members.push(survivor.uid);
          await updateGroup({ id: g.id, name: g.name, members });
        }
        await deleteContact(loser.href);
      } catch {
        return 'duplicate';
      }
      return 'merged';
    } finally {
      // Refleja el resultado real en lista, ficha y etiquetas pase lo que pase.
      reload();
      reloadGroups();
    }
  }

  const activeGroup = groups.find((g) => g.id === activeGroupId) ?? null;
  // Los miembros cargados de la etiqueta activa, para su menú (correo y .vcf). Con un
  // Set y memorizado: un `includes` por contacto era O(n·m) en cada pulsación.
  const activeMembers = useMemo(() => {
    if (!activeGroup) return [];
    const set = new Set(activeGroup.members);
    return contacts.filter((c) => set.has(c.uid));
  }, [activeGroup, contacts]);
  // La raíz de Mail con la org de la sesión (ADR 0056), como el «Enviar correo» de la ficha.
  const mailBase = appUrl('mail', '', user.tenant);
  const calendarBase = appUrl('calendar', '', user.tenant);
  // Las acciones de la etiqueta y de la libreta activas (solo con red): en el escritorio,
  // cada una en su botón de la cabecera; en el teléfono, dentro del «…» de la lista.
  const accionesEtiqueta = useAccionesEtiqueta({
    t,
    group: !offline ? activeGroup : null,
    members: activeMembers,
    mailBase,
    calendarBase,
    onRename: () => setLabelModal({ open: true, editing: activeGroup }),
    onDeleted: () => {
      setActiveGroupId(null);
      reloadGroups();
    },
  });
  const accionesLibreta = useAccionesLibreta({
    t,
    book: !offline ? activeBook : null,
    onRename: () => setAddressBookModal({ open: true, editing: activeBook }),
    onDeleted: () => setBooksAttempt((n) => n + 1),
  });

  // Lo que mira la búsqueda, sacado del vCard UNA vez por carga y no en cada tecla.
  const fichas = useMemo(() => {
    const etiquetas = new Map<string, string[]>();
    for (const g of groups)
      for (const uid of g.members) etiquetas.set(uid, [...(etiquetas.get(uid) ?? []), g.name]);
    return new Map(contacts.map((c) => [c.href, fichaBuscable(c, etiquetas.get(c.uid) ?? [])]));
  }, [contacts, groups]);
  // El apellido de cada uno, para ordenar: del vCard, solo si hace falta.
  const apellidos = useMemo(
    () =>
      orden === 'apellido'
        ? new Map(contacts.map((c) => [c.href, apellidoDe(c.vcard)]))
        : new Map<string, string>(),
    [contacts, orden],
  );

  const consulta = useMemo(() => leerConsulta(query), [query]);
  const filtrados = useMemo(() => {
    const memberSet = activeGroup ? new Set(activeGroup.members) : null;
    if (!query.trim() && !memberSet && !favFilter) return contacts;
    return contacts.filter(
      (c) =>
        (!favFilter || favorites.has(cleanUid(c.uid))) &&
        (!memberSet || memberSet.has(c.uid)) &&
        casa(fichas.get(c.href)!, consulta),
    );
  }, [contacts, query, consulta, activeGroup, favFilter, favorites, fichas]);

  // Cabeceras A–Z (client/iniciales.ts), solo con la libreta entera a la vista: con
  // búsqueda, etiqueta o destacados la lista es un resultado y no hace falta situarse.
  // `filtered` queda en el orden en que se ve (lo que no empieza por letra, al final) y
  // todo lo demás —cursor, j/k, selección por rango— sigue hablando en sus índices: las
  // cabeceras solo existen para la lista virtual, que traduce con `filaDe`.
  const conCabeceras = !query.trim() && !activeGroup && !favFilter;
  const lista = useMemo(() => {
    // Por organización, agrupada también con un filtro puesto: ahí la cabecera no sitúa,
    // dice de qué empresa es cada uno, que es lo que se ha pedido ver.
    if (orden === 'organizacion') {
      const org = (c: Contact): string => c.organization ?? '';
      const porOrg = ordenar(filtrados, org, (c) => c.fullName, locale);
      return filasDeGrupos(gruposPorOrganizacion(porOrg, org, t('list.noOrganization')));
    }
    const clave = (c: Contact): string =>
      claveDeOrden(c.fullName, apellidos.get(c.href) ?? '', orden);
    const enOrden =
      orden === 'apellido' ? ordenar(filtrados, clave, (c) => c.fullName, locale) : filtrados;
    return listaConCabeceras(enOrden, clave, locale, conCabeceras);
  }, [filtrados, locale, conCabeceras, orden, apellidos, t]);
  const filtered = lista.items;

  // Clave estable por fila para el virtualizador (es su clave de caché de
  // medidas: si cambia en cada render, remide todo y el scroll salta).
  const rowKey = useCallback(
    (index: number) => {
      const fila = lista.filas[index];
      if (!fila) return index;
      return fila.tipo === 'cabecera'
        ? `cabecera:${fila.inicial}`
        : (lista.items[fila.indice]?.href ?? index);
    },
    [lista],
  );
  const esCabecera = useCallback(
    (index: number) => lista.filas[index]?.tipo === 'cabecera',
    [lista],
  );
  // La fila mide 48 (avatar de 32 y `py-2`) y la cabecera 28 (`pt-3`, la línea de
  // `text-xs` y `pb-1`). El virtualizador mide el DOM igualmente.
  const altoDeFila = useCallback(
    (index: number) => (lista.filas[index]?.tipo === 'cabecera' ? 28 : 48),
    [lista],
  );

  // ---- Teclado (hojaDeAtajos.ts) ----
  //
  // La lista es de tabulación itinerante: UNA parada de Tab (la fila del cursor) y
  // las flechas para recorrerla, como un listbox. Antes eran tres paradas por
  // contacto —casilla, fila y estrella— y ninguna flecha: 1.000 contactos eran 3.000
  // pulsaciones de Tab. La casilla y la estrella siguen con el puntero y el lector
  // de pantalla, y con el teclado son `x` y `s`.
  const [cursor, setCursor] = useState(0);
  const cursorFila = filtered.length > 0 ? Math.min(cursor, filtered.length - 1) : -1;
  const listaRef = useRef<VirtualListHandle>(null);
  // La fila a enfocar cuando el virtualizador la pinte: lejos de la ventana aún no
  // existe en el DOM, y es su `ref` quien recoge el foco al montarse.
  const focoPendiente = useRef<number | null>(null);
  const [atajosOpen, setAtajosOpen] = useState(false);

  // El cursor sigue a la ficha abierta (clic, cumpleaños, enlace): Tab entra en la
  // lista por el contacto que se está viendo, no por el primero. Solo al cambiar de
  // ficha: con `filtered` de dependencia, destacar con «s» otra fila (que rehace el
  // filtro) devolvía el cursor a la ficha con el foco aún en la fila.
  useEffect(() => {
    if (!selected) return;
    const i = filtered.findIndex((c) => c.href === selected.href);
    if (i >= 0) setCursor(i);
    // oxlint-disable-next-line react-hooks/exhaustive-deps
  }, [selected?.href]);

  /** El botón que abre la ficha de la fila `i`, si está pintada. */
  function botonDeFila(i: number): HTMLElement | null {
    return document.querySelector<HTMLElement>(
      `#${CONTACT_LIST_ID} [data-fila="${i}"] [data-abrir]`,
    );
  }

  /** La fila que tiene el foco (el botón, la casilla o la estrella), o null. */
  function filaEnfocada(): number | null {
    const activo = document.activeElement;
    const fila =
      activo instanceof HTMLElement && activo.isConnected
        ? activo.closest(`#${CONTACT_LIST_ID} [data-fila]`)
        : null;
    const n = fila ? Number(fila.getAttribute('data-fila')) : Number.NaN;
    return Number.isInteger(n) ? n : null;
  }

  function irAFila(i: number): void {
    setCursor(i);
    const boton = botonDeFila(i);
    if (boton) {
      focoPendiente.current = null;
      boton.focus();
      return;
    }
    focoPendiente.current = i;
    listaRef.current?.scrollToIndex(lista.filaDe[i] ?? i, { align: 'auto' });
  }

  /** La estrella de un contacto: la de su fila si es la enfocada, si no la de la ficha. */
  function estrellaDe(href: string, fila: number | null): HTMLElement | null {
    const botones = [...document.querySelectorAll<HTMLElement>('[data-estrella-contacto]')].filter(
      (b) => b.getAttribute('data-estrella-contacto') === href,
    );
    const enLaFila =
      fila === null ? undefined : botones.find((b) => b.closest(`[data-fila="${fila}"]`));
    return enLaFila ?? botones[0] ?? null;
  }

  // El manejador se registra UNA vez y lee el estado fresco por ref: si dependiera
  // de la lista, cada recarga reengancharía el listener (como en Mail).
  const atajosRef = useRef<(e: KeyboardEvent) => void>(() => undefined);
  // Los avisos de la Shell para lo que hace un atajo («#» y su «Deshacer»): este cuerpo
  // está FUERA de la Shell y `useToast` solo vale dentro; `PuenteDeAvisos` lo trae.
  const avisosDeAtajos = useRef<ReturnType<typeof useToast> | null>(null);
  const ponerAvisosDeAtajos = useCallback((avisos: ReturnType<typeof useToast>) => {
    avisosDeAtajos.current = avisos;
  }, []);
  atajosRef.current = (e: KeyboardEvent): void => {
    // `esAtajoDeApp` ya calla con un campo, un modificador de sistema o una capa
    // abierta; la hoja se cuenta aparte por si aún no ha pintado su diálogo.
    if (atajosOpen || !esAtajoDeApp(e)) return;
    const accion = accionDeAtajo(e.key);
    if (!accion) return;
    const enFila = focoPendiente.current ?? filaEnfocada();
    const abierta = selected ? filtered.findIndex((c) => c.href === selected.href) : -1;
    // Sobre quién actúan e, s y x: la fila con el foco; si no, la ficha abierta.
    const indice = enFila ?? (abierta >= 0 ? abierta : null);
    const objetivo = enFila === null ? selected : (filtered[enFila] ?? null);
    switch (accion) {
      // «?» abre la hoja, que es donde se aprenden los demás. Shift incluido: en un
      // teclado español el signo lo pide, y no es un modificador de sistema.
      case 'ayuda':
        e.preventDefault();
        setAtajosOpen(true);
        return;
      case 'buscar':
        // preventDefault o Firefox se queda con su búsqueda rápida.
        e.preventDefault();
        document.getElementById(CONTACT_SEARCH_ID)?.focus();
        return;
      // «n» es también lo que pulsa el menú nativo («Contacto → Nuevo contacto ⌘N»).
      // Sin libreta activa tampoco: el botón «Nuevo contacto» está apagado y guardar
      // fallaría (como `escribe` en Fyne).
      case 'nuevo':
        if (offline || !activeBook) return;
        e.preventDefault();
        openCreate();
        return;
      case 'siguiente':
      case 'anterior': {
        // Sin foco en la lista ni ficha abierta, la primera j aterriza en el cursor
        // en vez de saltárselo (como en Gmail).
        const desde = enFila !== null || abierta >= 0;
        const base = enFila ?? (abierta >= 0 ? abierta : cursorFila);
        const destino = filaDestino(accion, base, filtered.length, desde);
        if (destino === null) return;
        e.preventDefault();
        irAFila(destino);
        // Con una ficha abierta, la ficha sigue al cursor: leer una libreta de
        // corrido es j, j, j, sin Intro entre medias.
        const siguiente = filtered[destino];
        if (selected && siguiente && siguiente.href !== selected.href) setSelected(siguiente);
        return;
      }
      case 'editar':
        if (offline || !activeBook || !objetivo) return;
        e.preventDefault();
        openEdit(objetivo);
        return;
      case 'destacar': {
        if (offline || !objetivo) return;
        const estrella = estrellaDe(objetivo.href, enFila);
        if (!estrella) return;
        e.preventDefault();
        estrella.click();
        return;
      }
      case 'marcar':
        if (indice === null) return;
        e.preventDefault();
        toggleRow(indice, false);
        return;
      // «#» como en Gmail: el contacto de la fila o de la ficha a la papelera, con el
      // «Deshacer» del aviso (la papelera queda lejos y un atajo se pulsa sin querer).
      case 'papelera':
        if (offline || !objetivo) return;
        e.preventDefault();
        void tirarAtajo(objetivo);
        return;
      default:
    }
  };

  async function tirarAtajo(c: Contact): Promise<void> {
    const toast = avisosDeAtajos.current;
    if (!toast) return;
    const lote = [cleanUid(c.uid)];
    try {
      const { trashed } = await batchTrash(lote);
      if (selected?.href === c.href) setSelected(null);
      avisarPapelera(toast, t, { title: t('batch.trashed', { count: 1 }) }, lote, trashed, reload);
      reload();
    } catch {
      toast.notify({
        tone: 'danger',
        title: t('common.actionFailed'),
        description: t('common.tryAgainSoon'),
      });
    }
  }

  useEffect(() => {
    const onKey = (e: KeyboardEvent): void => atajosRef.current(e);
    document.addEventListener('keydown', onKey);
    return () => document.removeEventListener('keydown', onKey);
  }, []);

  /** ↑ ↓ Inicio Fin con el foco en una fila: mueven el cursor sin abrir la ficha. */
  function teclaDeLista(e: KeyboardEvent): void {
    if (e.altKey || e.ctrlKey || e.metaKey || e.shiftKey) return;
    const accion = accionDeFlecha(e.key);
    const fila = e.target instanceof HTMLElement ? e.target.closest('[data-fila]') : null;
    if (!accion || !fila) return;
    const destino = filaDestino(accion, Number(fila.getAttribute('data-fila')), filtered.length);
    if (destino === null) return;
    e.preventDefault();
    irAFila(destino);
  }

  // Grupos de posibles duplicados en la libreta cargada (nombre/correo/teléfono).
  const duplicateGroups = useMemo(
    () => findDuplicateGroups(contacts).filter((g) => !distintos.includes(claveDeGrupo(g))),
    [contacts, distintos],
  );

  // «Vistos recientemente»: se anota al abrir una ficha, y solo salen los que siguen aquí.
  const abiertoUid = selected?.uid;
  useEffect(() => {
    if (abiertoUid) setVistos((v) => anotarVisto(user.id, v, abiertoUid));
  }, [abiertoUid, user.id]);
  const vistosAqui = useMemo(
    () => vistos.flatMap((uid) => contacts.find((c) => c.uid === uid) ?? []),
    [vistos, contacts],
  );

  // Contactos seleccionados (por href) y sus UID (para las acciones en lote).
  const selectedContacts = useMemo(
    () => contacts.filter((c) => selection.has(c.href)),
    [contacts, selection],
  );
  const selectedUids = useMemo(
    () => selectedContacts.map((c) => cleanUid(c.uid)),
    [selectedContacts],
  );
  // Estado del «seleccionar todo» (sobre lo filtrado): todo / parcial (indeterminate).
  const allFilteredSelected = filtered.length > 0 && filtered.every((c) => selection.has(c.href));
  const someFilteredSelected = !allFilteredSelected && filtered.some((c) => selection.has(c.href));

  /** Marca/desmarca una fila; con shift extiende el rango desde el ancla previo. */
  function toggleRow(index: number, shiftKey: boolean): void {
    setSelection((prev) => {
      const next = new Set(prev);
      if (shiftKey && anchorRef.current !== null) {
        const a = anchorRef.current;
        const [lo, hi] = a < index ? [a, index] : [index, a];
        for (let i = lo; i <= hi; i += 1) {
          const h = filtered[i]?.href;
          if (h) next.add(h);
        }
      } else {
        const h = filtered[index]?.href;
        if (h) {
          if (next.has(h)) next.delete(h);
          else next.add(h);
        }
        anchorRef.current = index;
      }
      return next;
    });
  }

  /** Selecciona (o deselecciona) todas las filas visibles del filtro actual. */
  function toggleSelectAll(): void {
    setSelection((prev) => {
      const next = new Set(prev);
      if (allFilteredSelected) filtered.forEach((c) => next.delete(c.href));
      else filtered.forEach((c) => next.add(c.href));
      return next;
    });
    anchorRef.current = null;
  }

  /** URL del avatar si la vCard trae foto embebida; si no, undefined (iniciales). */
  function avatarSrc(c: Contact): string | undefined {
    return hasEmbeddedPhoto(c.vcard) ? photoUrl(cleanUid(c.uid), c.etag) : undefined;
  }

  /** Lista, destacados y etiquetas otra vez: lo que puede cambiar una acción en lote. */
  function refreshAll(): void {
    reload();
    reloadFavorites();
    reloadGroups();
  }

  /** Ejecuta una acción en lote y refresca lista/estado; el error lo avisa BatchBar. */
  async function runBatch(fn: () => Promise<unknown>): Promise<void> {
    await fn();
    refreshAll();
  }

  // Abre la fusión sobre un grupo de duplicados: superviviente = 1.º, candidatos
  // acotados al resto del grupo. Reutiliza la MergeModal existente.
  function pickDuplicateGroup(group: Contact[]): void {
    setReviewingDups(false);
    setMergeScope(group.slice(1));
    setMergeFor(group[0] ?? null);
  }

  function openCreate(): void {
    setModal({ open: true, editing: { href: null, fullName: '', emails: [], phones: [] } });
  }

  /**
   * «Duplicar»: el formulario de uno NUEVO con los datos de este. Sin `href` ni `uid` se
   * guarda aparte; la vCard de base lleva lo que el formulario no enseña (la foto).
   */
  function openDuplicate(c: Contact): void {
    setModal({
      open: true,
      editing: {
        href: null,
        fullName: c.fullName,
        emails: c.emails,
        phones: c.phones,
        organization: c.organization,
        vcard: c.vcard,
      },
    });
  }

  /** Guarda solo la nota: el resto de la ficha va tal cual, en la vCard de base. */
  async function guardarNota(c: Contact, note: string): Promise<void> {
    if (!activeBook) throw new Error('sin libreta activa');
    const d = parseVcardDetails(c.vcard);
    await saveContact({
      addressBookUrl: activeBook.url,
      contactInput: {
        uid: c.uid,
        fullName: c.fullName,
        emails: c.emails,
        phones: c.phones,
        emailsDetailed: d.emails,
        phonesDetailed: d.phones,
        note,
        baseVcard: c.vcard,
      },
      href: c.href,
      ...(c.etag ? { etag: c.etag } : {}),
    });
    reload();
  }

  /** La dirección que abre esta ficha: la misma `?book=&uid=` que ya leía la app. */
  function enlaceDeFicha(c: Contact): string {
    const book = activeBook?.url.replace(/\/+$/, '').split('/').pop() ?? '';
    const q = new URLSearchParams({ ...(book ? { book } : {}), uid: c.uid });
    return `${appUrl('contacts', '', user.tenant)}/?${q.toString()}`;
  }

  function openEdit(c: Contact): void {
    setModal({
      open: true,
      editing: {
        href: c.href,
        etag: c.etag,
        uid: c.uid,
        fullName: c.fullName,
        emails: c.emails,
        phones: c.phones,
        organization: c.organization,
        vcard: c.vcard,
      },
    });
  }

  const favCount = useMemo(
    () => contacts.reduce((n, c) => (favorites.has(cleanUid(c.uid)) ? n + 1 : n), 0),
    [contacts, favorites],
  );

  // Recuento de la lista. Se compone con claves de catálogo (plural por
  // `Intl.PluralRules`, nunca `n === 1 ? … : …`) y el nombre de la etiqueta
  // activa entra por interpolación: concatenar «X de Y» con « · etiqueta» a
  // mano no sobrevive a un cambio de orden de palabras.
  // El filtro de destacados cuenta como filtro: sin él, la vista «Destacados»
  // decía «1.234 contactos» mientras enseñaba cinco.
  const countSummary =
    query || activeGroup || favFilter
      ? t('list.countFiltered', { shown: filtered.length, count: contacts.length })
      : t('list.count', { count: contacts.length });

  const sidebar = (
    <Sidebar
      // Sin «Nuevo contacto» en la cabecera: es el «+» flotante, en todos los anchos (ver
      // el `BotonFlotante` de abajo). Producto pidió un solo control (2026-11-25).
      // «Trae tus contactos»: importar un CSV ya estaba, pero traerlos directamente de
      // Google o Microsoft —que es lo que casi todo el mundo quiere— solo se podía desde
      // la consola de administración.
      footer={
        <div class="space-y-2">
          <LinkedServices
            service="contacts"
            basePath={import.meta.env.BASE_URL}
            labels={{
              create: t('nav.newContact'),
              title: t('form.fullName'),
              text: t('field.note'),
              organization: t('field.organization'),
              email: t('field.email'),
              phone: t('field.phone'),
            }}
          />
          <ImportData domains={['contacts']} onFinished={reload} />
        </div>
      }
    >
      <SidebarSection title={t('nav.views')}>
        <SidebarItem
          label={t('nav.starred')}
          {...(favCount ? { count: favCount } : {})}
          active={favFilter}
          icon={<StarGlyph filled={favFilter} />}
          // Toggle: pulsar «Destacados» activo quita el filtro.
          onClick={() => setFavFilter((v) => !v)}
        />
        <SidebarItem
          label={t('nav.birthdays')}
          {...(cumpleanosPronto ? { count: cumpleanosPronto } : {})}
          icon={<CakeGlyph />}
          onClick={() => setBirthdaysOpen(true)}
        />
        {!offline ? (
          <SidebarItem
            label={t('nav.trash')}
            icon={<TrashGlyph />}
            onClick={() => setTrashOpen(true)}
          />
        ) : null}
      </SidebarSection>
      {vistosAqui.length > 0 ? (
        <SidebarSection title={t('nav.recent')}>
          {vistosAqui.slice(0, 5).map((c) => (
            <SidebarItem
              key={c.href}
              label={c.fullName}
              active={selected?.href === c.href}
              icon={<Avatar name={c.fullName} size="xs" />}
              onClick={() => setSelected(c)}
            />
          ))}
        </SidebarSection>
      ) : null}
      <SidebarSection title={t('nav.addressBooks')}>
        {loadingBooks ? (
          <div class="flex justify-center py-4">
            <Spinner class="text-sidebar-fg-muted" />
          </div>
        ) : booksError ? (
          <div class="text-sidebar-fg-muted px-2.5 py-1 text-sm">
            <p>{t('nav.booksError')}</p>
            <button
              type="button"
              class="text-sidebar-fg sytue-focus-ring-chrome mt-1 rounded-sm font-semibold underline-offset-2 hover:underline focus-visible:outline-none"
              onClick={() => setBooksAttempt((n) => n + 1)}
            >
              {t('common.retry')}
            </button>
          </div>
        ) : (
          <>
            {books.length === 0 ? (
              <p class="text-sidebar-fg-muted px-2.5 py-1 text-sm">{t('nav.booksEmpty')}</p>
            ) : (
              books.map((b) => (
                <SidebarItem
                  key={b.url}
                  label={b.displayName}
                  active={activeBook?.url === b.url}
                  icon={<Icon name="user" size={18} />}
                  onClick={() => setActiveBook(b)}
                />
              ))
            )}
            {!offline ? (
              <SidebarItem
                label={t('nav.newAddressBook')}
                icon={<Icon name="plus" size={18} />}
                onClick={() => setAddressBookModal({ open: true, editing: null })}
              />
            ) : null}
          </>
        )}
      </SidebarSection>
      {activeBook ? (
        <SidebarSection title={t('nav.labels')}>
          {loadingGroups ? (
            <div class="flex justify-center py-4">
              <Spinner class="text-sidebar-fg-muted" />
            </div>
          ) : groupsError ? (
            <div class="text-sidebar-fg-muted px-2.5 py-1 text-sm">
              <p>{t('nav.labelsError')}</p>
              <button
                type="button"
                class="text-sidebar-fg sytue-focus-ring-chrome mt-1 rounded-sm font-semibold underline-offset-2 hover:underline focus-visible:outline-none"
                onClick={reloadGroups}
              >
                {t('common.retry')}
              </button>
            </div>
          ) : (
            <>
              {groups.length === 0 ? (
                <p class="text-sidebar-fg-muted px-2.5 py-1 text-sm">{t('nav.labelsEmpty')}</p>
              ) : (
                groups.map((g) => (
                  <SidebarItem
                    key={g.id}
                    label={g.name}
                    count={g.members.length}
                    active={activeGroupId === g.id}
                    icon={<TagGlyph />}
                    // Toggle: pulsar la etiqueta activa quita el filtro.
                    onClick={() => setActiveGroupId((id) => (id === g.id ? null : g.id))}
                  />
                ))
              )}
              {!offline ? (
                <SidebarItem
                  label={t('nav.newLabel')}
                  icon={<Icon name="plus" size={18} />}
                  onClick={() => setLabelModal({ open: true, editing: null })}
                />
              ) : null}
            </>
          )}
        </SidebarSection>
      ) : null}
    </Sidebar>
  );

  // Tocar una fila marca en vez de abrir: el modo de selección, en el teléfono.
  const marcaAlTocar = enSeleccion && enHoja;

  const mantenerContacto = useLongPress<string>((href) => {
    const i = filtered.findIndex((c) => c.href === href);
    if (i >= 0) toggleRow(i, false);
  });
  const { cancelar: cancelarSeleccionContacto } = mantenerContacto;
  useEffect(() => cancelarSeleccionContacto(), [filtered, cancelarSeleccionContacto]);

  const listPanel = (
    <section class="flex h-full flex-col" aria-label={t('list.region')}>
      {/* Cabecera de lista en BLANCO (SectionHeader, estilo Mattermost): el color
          del producto vive en la topbar y el menú lateral, no sobre el contenido.

          En el teléfono la barra ya dice «Contactos» y de la cabecera solo queda el «…»:
          va en la fila del buscador, que le cede lo que pida —importando se ensancha con
          la cuenta—, y no en una franja vacía para él. En Fyne, `filaBuscador`. */}
      <ConBarraUnica>
        {(unica) => (
          <div
            class={cx(
              unica &&
                'border-border marco:max-md:px-4 max-md:grid max-md:grid-cols-[minmax(0,1fr)_auto] max-md:items-center max-md:gap-x-2 max-md:border-b max-md:p-3',
            )}
          >
            <SectionHeader
              class={cx(
                unica && 'max-md:col-start-2 max-md:row-start-1 max-md:border-b-0 max-md:p-0',
              )}
              // Titula la vista entera: es el h1 de la pagina (la ficha va en h2).
              level={1}
              title={t('list.title')}
              // «Contactos» ya lo dice la barra del teléfono: ahí quedan solo las acciones.
              repiteLaBarra
              actions={
                <div class="flex shrink-0 items-center gap-1.5">
                  {/* Renombrar y eliminar la etiqueta, junto a la vista que filtra por
                ella: el servicio y el BFF lo servían desde el primer día y la
                interfaz solo sabía crearlas. En el teléfono, las dos van en el «…»:
                tres botones de icono juntos no dejaban ver cuál era cuál. */}
                  <BotonDeAcciones
                    acciones={accionesEtiqueta}
                    class="max-md:hidden"
                    // A 16, como el `user` de la libreta que va al lado.
                    icono={<TagGlyph size={16} />}
                  />
                  <BotonDeAcciones
                    acciones={accionesLibreta}
                    class="max-md:hidden"
                    icono={<Icon name="user" size={16} />}
                  />
                  {/* En el teléfono «Revisar duplicados» va dentro de «…». */}
                  {!offline && duplicateGroups.length > 0 ? (
                    <Button
                      variant="secondary"
                      size="sm"
                      class="max-md:hidden"
                      onClick={() => setReviewingDups(true)}
                    >
                      {t('list.reviewDuplicates', { count: duplicateGroups.length })}
                    </Button>
                  ) : null}
                  <VcardToolbar
                    t={t}
                    contacts={contacts}
                    orden={orden}
                    onCambiarOrden={(otro) => {
                      setOrden(otro);
                      guardarOrden(user.id, otro);
                    }}
                    onFiltrar={setQuery}
                    addressBookUrl={activeBook?.url ?? null}
                    addressBookId={activeBook?.id ?? null}
                    onImported={reload}
                    offline={offline}
                    onSeleccionar={
                      !offline && !enSeleccion && contacts.length > 0
                        ? () => setSeleccionando(true)
                        : undefined
                    }
                    onDuplicados={
                      !offline && duplicateGroups.length > 0
                        ? {
                            count: duplicateGroups.length,
                            abrir: () => setReviewingDups(true),
                          }
                        : undefined
                    }
                    grupos={[accionesEtiqueta, accionesLibreta].filter(
                      (a): a is AccionesDeMenu => a !== null,
                    )}
                  />
                </div>
              }
            />
            {/* En el teléfono con Marco, al margen del título y de las filas (16). */}
            <div
              class={cx('border-border marco:max-md:px-4 border-b p-3', unica && 'max-md:contents')}
            >
              <Input
                id={CONTACT_SEARCH_ID}
                type="search"
                placeholder={t('list.search')}
                aria-label={t('list.search')}
                leadingIcon={<Icon name="search" size={16} />}
                value={query}
                onInput={(e) => setQuery(e.currentTarget.value)}
              />
              {!loadingContacts && contacts.length > 0 ? (
                // mt-3 y no mt-2: la zona de toque de la casilla se estira 10 px hacia
                // arriba y con 8 px de hueco pisaba el borde del buscador. (Con el dedo, 14:
                // muerde 2 de los 44 del campo, que no se notan.)
                <div class="marco:max-md:px-0 mt-3 flex min-w-0 items-center gap-2.5 px-0.5 max-md:col-span-2">
                  <label class={cx(CHECKBOX_HIT, !enSeleccion && 'max-md:hidden')}>
                    <Checkbox
                      class={CHECKBOX_CLASS}
                      aria-label={t('list.selectAll')}
                      checked={allFilteredSelected}
                      indeterminate={someFilteredSelected}
                      onChange={toggleSelectAll}
                    />
                  </label>
                  {/* role=status: al escribir en el buscador, quien usa lector de
                pantalla no tenía forma de saber cuántos quedaban. */}
                  <p class="sytue-meta tabular-nums" role="status">
                    {activeGroup
                      ? t('list.countWithLabel', { summary: countSummary, label: activeGroup.name })
                      : countSummary}
                  </p>
                  {/* La salida del modo de selección mientras no hay nada marcado: con algo
                marcado sale la barra del lote, que trae su aspa (y Escape). */}
                  {seleccionando && selection.size === 0 ? (
                    <Button
                      variant="ghost"
                      size="sm"
                      class="ml-auto md:hidden"
                      onClick={clearSelection}
                    >
                      {t('common.cancel')}
                    </Button>
                  ) : null}
                </div>
              ) : null}
            </div>
          </div>
        )}
      </ConBarraUnica>
      {!offline && selectedContacts.length > 0 ? (
        <BatchBar
          t={t}
          count={selectedContacts.length}
          uids={selectedUids}
          contacts={selectedContacts}
          mailBase={mailBase}
          calendarBase={calendarBase}
          groups={groups}
          onCrearEtiqueta={() => setLabelModal({ open: true, editing: null, para: selectedUids })}
          onRun={runBatch}
          onRefresh={refreshAll}
          onClear={clearSelection}
        />
      ) : null}
      {/* Sin scroll propio: quien desplaza es la VirtualList de dentro (necesita
          ser ella el contenedor de scroll para saber qué ventana pintar). Las
          otras ramas —esqueleto, error, vacío— caben de sobra en el panel. */}
      <div class="flex min-h-0 flex-1 flex-col" aria-busy={loadingContacts}>
        {loadingContacts ? (
          <ContactListSkeleton />
        ) : contactsError || booksError ? (
          <EmptyState
            class="h-full"
            title={t('list.errorTitle')}
            description={t('list.errorDescription')}
            tone="error"
            action={
              <Button
                variant="secondary"
                size="sm"
                onClick={() => (booksError ? setBooksAttempt((n) => n + 1) : reload())}
              >
                {t('common.retry')}
              </Button>
            }
          />
        ) : filtered.length === 0 ? (
          // Cada filtro explica lo SUYO y ofrece su salida: en «Destacados» sin
          // destacados se leía «tu libreta está vacía» —con la libreta llena— y
          // el único botón creaba un contacto que tampoco iba a salir ahí.
          <EmptyState
            class="h-full"
            title={t('list.emptyTitle')}
            description={
              query
                ? t('list.emptySearch')
                : activeGroup
                  ? t('list.emptyLabel', { label: activeGroup.name })
                  : favFilter
                    ? t('list.emptyStarred')
                    : t('list.emptyBook')
            }
            spot={query ? 'emptySearch' : 'emptyContacts'}
            action={
              query ? (
                <Button variant="secondary" size="sm" onClick={() => setQuery('')}>
                  {t('list.clearSearch')}
                </Button>
              ) : activeGroup ? (
                <Button variant="secondary" size="sm" onClick={() => setActiveGroupId(null)}>
                  {t('list.clearFilter')}
                </Button>
              ) : favFilter ? (
                <Button variant="secondary" size="sm" onClick={() => setFavFilter(false)}>
                  {t('list.clearFilter')}
                </Button>
              ) : offline ? undefined : (
                <Button
                  variant="primary"
                  size="sm"
                  leadingIcon={<Icon name="plus" />}
                  onClick={openCreate}
                >
                  {t('nav.newContact')}
                </Button>
              )
            }
          />
        ) : (
          // VIRTUALIZADA. Una libreta corporativa son miles de tarjetas y aquí se
          // pintaba UNA FILA POR CONTACTO: 2.000 contactos medían 25.601 elementos
          // de DOM y 2.000 <img> de avatar en el primer render. Con VirtualList
          // solo existe la ventana visible + overscan, así que el coste deja de
          // depender del tamaño de la libreta. Es la misma receta de la casa que
          // ya usan el directorio de la consola, Drive, Docs y Rooms.
          <VirtualList<FilaLista>
            items={lista.filas}
            estimateSize={altoDeFila}
            getItemKey={rowKey}
            isSeparator={esCabecera}
            id={CONTACT_LIST_ID}
            aria-label={t('list.title')}
            // El hueco del «+» flotante al final: el último contacto se baja por encima.
            class="sytue-reserva-flotante min-h-0 flex-1"
            handleRef={listaRef}
            // La fila del cursor no se desmonta al desplazar: es la parada de Tab.
            keepMounted={lista.filaDe[cursorFila] ?? -1}
            onKeyDown={teclaDeLista}
            renderItem={(fila) => {
              if (fila.tipo === 'cabecera') {
                // Alineada con la casilla: el `border-l-2 px-3` de las filas, con banda
                // sutil de 28 px para separar visualmente cada sección alfabética.
                return (
                  <div class="sytue-overline sytue-contacts-letter marco:max-md:border-l-0 marco:max-md:px-4 flex h-7 items-center border-l-2 border-l-transparent px-3">
                    <span class="truncate">{fila.inicial}</span>
                  </div>
                );
              }
              const index = fila.indice;
              const c = filtered[index];
              if (!c) return null;
              const isSelected = selected?.href === c.href;
              const subtitle = c.emails[0] ?? c.organization ?? c.phones[0];
              const parada = index === cursorFila ? 0 : -1;
              return (
                <div
                  data-fila={index}
                  class={cx(
                    'group marco:max-md:border-l-0 marco:max-md:px-4 marco:max-md:py-3 flex items-center gap-3 border-l-2 px-3 py-2 text-base transition-colors duration-150',
                    isSelected
                      ? 'border-l-primary bg-selected'
                      : 'hover:bg-bg-subtle border-l-transparent',
                    selection.has(c.href) && 'border-l-primary bg-selected',
                  )}
                >
                  {/* La casilla va SUELTA del botón que abre la ficha (patrón del
                      directorio de la consola): antes iba dentro de la fila
                      clicable y hacía falta un data-select y dos
                      stopPropagation para que marcar a alguien no abriera además
                      su ficha. Como hermanos, el problema no existe. */}
                  {/* En el teléfono, solo en el modo de selección: una casilla por fila
                      era el escritorio metido en una pantalla de 390. */}
                  <label class={cx(CHECKBOX_HIT, !enSeleccion && 'max-md:hidden')}>
                    <Checkbox
                      class={CHECKBOX_CLASS}
                      tabIndex={parada}
                      checked={selection.has(c.href)}
                      aria-label={t('list.select', { name: c.fullName })}
                      onClick={(e) => toggleRow(index, (e as unknown as MouseEvent).shiftKey)}
                    />
                  </label>
                  {/* <button> de verdad: Enter y Espacio los da el navegador, sin
                      manejador de teclado propio. Anillo de foco interior (DS
                      §3.7): el global de 3 px lo recorta el overflow del panel. */}
                  <button
                    type="button"
                    data-abrir
                    tabIndex={parada}
                    ref={(el) => {
                      if (el && focoPendiente.current === index) {
                        focoPendiente.current = null;
                        el.focus();
                      }
                    }}
                    onFocus={() => setCursor(index)}
                    class="sytue-focus-ring-inner marco:max-md:gap-3 flex min-w-0 flex-1 items-center gap-2.5 rounded-md text-left pointer-coarse:min-h-[max(44px,2.75rem)]"
                    aria-current={isSelected ? 'true' : undefined}
                    // En el modo de selección del teléfono la fila marca: lo dice como
                    // un conmutador, y la casilla de al lado sigue ahí para quien la busque.
                    aria-pressed={marcaAlTocar ? selection.has(c.href) : undefined}
                    onPointerDown={(e) => mantenerContacto.iniciar(e, c.href)}
                    onClickCapture={mantenerContacto.onClickCapture}
                    onContextMenuCapture={mantenerContacto.onContextMenuCapture}
                    onClick={() => (marcaAlTocar ? toggleRow(index, false) : setSelected(c))}
                  >
                    {/* Squircle en el teléfono sin la casilla, que le deja su sitio, y en
                        Marco; con la casilla, Carril conserva el círculo (Fyne:
                        `OcultarCasilla || tema.EsMarco()`, `contactos/fila.go`). */}
                    <Avatar
                      name={c.fullName}
                      src={avatarSrc(c)}
                      size="sm"
                      squircle={enSeleccion ? 'marco' : 'mobile'}
                    />
                    <span class="flex min-w-0 flex-1 flex-col">
                      <span class="text-text truncate font-medium" title={c.fullName}>
                        <Resaltado texto={c.fullName} consulta={consulta.texto} />
                      </span>
                      {subtitle ? (
                        <span class="text-text-muted truncate text-sm" title={subtitle}>
                          <Resaltado texto={subtitle} consulta={consulta.texto} />
                        </span>
                      ) : null}
                    </span>
                  </button>
                  {/* Destacar sin abrir la ficha: hermano del botón, como la casilla.
                      Sin red la fila solo enseña la estrella de quien ya lo está. */}
                  {!offline ? (
                    <FavoriteToggle
                      row
                      tabIndex={parada}
                      t={t}
                      contact={c}
                      active={favorites.has(cleanUid(c.uid))}
                      onToggle={toggleFav}
                    />
                  ) : favorites.has(cleanUid(c.uid)) ? (
                    <span class="text-warning-text shrink-0" title={t('list.starredTitle')}>
                      <StarGlyph filled size={14} />
                    </span>
                  ) : null}
                </div>
              );
            }}
          />
        )}
      </div>
    </section>
  );

  return (
    <SytueShell
      currentApp="contacts"
      user={user}
      hubBaseUrl={hubBaseUrl}
      accessToken={getAccessToken}
      locale={locale}
    >
      <PuenteDeAvisos alTener={ponerAvisosDeAtajos} />
      {/* La topbar global ya la pinta la Sytue Shell: el AppShell ocupa el resto del viewport. */}
      <AppShell
        topbar={null}
        class="h-[calc(100dvh-var(--spacing-topbar))]!"
        sidebar={sidebar}
        // En <768px la lista y la ficha no caben a la vez: la shell muestra una
        // u otra, y sin contacto elegido se queda en la lista.
        detailOpen={Boolean(selected)}
        onBack={() => setSelected(null)}
        title={activeBook?.displayName ?? t('list.title')}
        secondaryPanelResize={{
          label: activeBook?.displayName ?? t('list.title'),
          storageKey: 'sytue.contacts.panel-width',
        }}
        secondaryPanel={listPanel}
      >
        <ContactDetail
          t={t}
          locale={locale}
          contact={selected}
          groups={groups}
          onToggleGroup={offline ? undefined : toggleGroupMembership}
          onEdit={offline ? undefined : openEdit}
          onMerge={!offline && contacts.length > 1 ? setMergeFor : undefined}
          onCompartir={(c, texto) =>
            window.open(
              enlaceRedactar(mailBase, { subject: c.fullName, body: texto }),
              '_blank',
              'noopener',
            )
          }
          onCreate={!offline && activeBook ? openCreate : undefined}
          libreta={contacts}
          onAbrir={setSelected}
          onVerOrganizacion={(org) => {
            setQuery(`org:"${org.replaceAll('"', '')}"`);
            // En el teléfono la ficha tapa la lista: sin soltarla, no se vería nada.
            if (enHoja) setSelected(null);
          }}
          onDuplicar={!offline && activeBook ? openDuplicate : undefined}
          onNota={!offline && activeBook ? guardarNota : undefined}
          onCrearEtiqueta={
            offline
              ? undefined
              : (c) => setLabelModal({ open: true, editing: null, para: [cleanUid(c.uid)] })
          }
          enlace={enlaceDeFicha}
          isFavorite={selected ? favorites.has(cleanUid(selected.uid)) : false}
          onToggleFavorite={offline ? undefined : toggleFav}
          onChanged={offline ? undefined : reload}
          readOnly={offline}
          org={user.tenant}
        />
      </AppShell>
      {/* «Nuevo contacto» es el «+» flotante, abajo a la derecha y en todos los anchos: al
          alcance del pulgar en el teléfono, donde el menú lateral es un cajón cerrado, y
          el mismo sitio en escritorio. Sin red no se ofrece; sin libreta, apagado, como
          lo estaba el botón del menú. */}
      {offline ? null : (
        <BotonFlotante label={t('nav.newContact')} disabled={!activeBook} onClick={openCreate} />
      )}

      <ContactModal
        t={t}
        open={modal.open}
        addressBookUrl={activeBook?.url ?? null}
        editing={modal.editing}
        libreta={contacts}
        onAbrir={(c) => {
          setModal({ open: false, editing: null });
          setSelected(c);
        }}
        onClose={() => setModal({ open: false, editing: null })}
        onSaved={reload}
      />
      <LabelModal
        t={t}
        open={labelModal.open}
        editing={labelModal.editing}
        addressBookUrl={activeBook?.url ?? null}
        onClose={() => setLabelModal({ open: false, editing: null })}
        para={labelModal.para}
        onSaved={reloadGroups}
      />
      <AddressBookModal
        t={t}
        open={addressBookModal.open}
        editing={addressBookModal.editing}
        onClose={() => setAddressBookModal({ open: false, editing: null })}
        onSaved={() => setBooksAttempt((n) => n + 1)}
      />
      <MergeModal
        t={t}
        survivor={mergeFor}
        candidates={
          mergeFor ? (mergeScope ?? contacts.filter((c) => c.href !== mergeFor.href)) : []
        }
        onClose={() => {
          setMergeFor(null);
          setMergeScope(null);
        }}
        onMerge={performMerge}
      />
      <DuplicatesModal
        t={t}
        open={reviewingDups}
        groups={duplicateGroups}
        onClose={() => setReviewingDups(false)}
        onPick={pickDuplicateGroup}
        onDistintos={(g) => setDistintos((d) => anotarDistintos(user.id, d, g))}
      />
      <ShortcutsModal
        open={atajosOpen}
        title={t('shortcuts.title')}
        groups={gruposDeAtajos(t)}
        onClose={() => setAtajosOpen(false)}
      />
      <BirthdaysModal
        t={t}
        locale={locale}
        open={birthdaysOpen}
        cumpleanos={cumpleanos}
        onClose={() => setBirthdaysOpen(false)}
        onOpen={(c) => {
          setBirthdaysOpen(false);
          setSelected(c);
        }}
      />
      <TrashModal
        t={t}
        open={trashOpen}
        onClose={() => setTrashOpen(false)}
        onChanged={() => {
          reload();
          reloadFavorites();
        }}
      />
    </SytueShell>
  );
}

/**
 * Acciones de libreta: Importar/Exportar en vCard y CSV (Google Contacts /
 * Outlook). Vive dentro de la Sytue Shell para poder usar useToast.
 *  - Importar vCard: parte el .vcf y manda cada tarjeta entera al servicio.
 *  - Importar CSV: envía el texto al BFF; el servicio Go detecta el dialecto,
 *    salta filas inválidas y deduplica por correo (una sola llamada).
 *  - Exportar vCard: descarga la libreta cargada como .vcf multi-tarjeta.
 *  - Exportar CSV: descarga TODOS los contactos del usuario (GET /api/export-csv).
 *
 * En el teléfono (por debajo de 768) no es el botón «Importar / Exportar» con texto, que
 * era el escritorio metido en la cabecera: es un «…» con lo de la lista que no cabe en
 * ella —«Seleccionar», «Revisar duplicados»— y debajo lo de importar y exportar.
 */
const FILTROS_INCOMPLETOS = [
  ['-has:email', 'list.withoutEmail'],
  ['-has:phone', 'list.withoutPhone'],
  ['-has:label', 'list.withoutLabel'],
] as const;

/**
 * Lo que cambia bajo la barra única del teléfono. Es un componente porque la barra la pone
 * `SytueShell`, que `ContactsAppBody` monta: llamado allí, el hook diría siempre que no.
 */
function ConBarraUnica({ children }: { children: (unica: boolean) => JSX.Element }): JSX.Element {
  return children(useBarraUnica());
}

function VcardToolbar({
  t,
  contacts,
  addressBookUrl,
  addressBookId,
  onImported,
  offline,
  onSeleccionar,
  onDuplicados,
  grupos = [],
  orden,
  onCambiarOrden,
  onFiltrar,
}: {
  t: T;
  contacts: Contact[];
  /** El orden de la libreta y cómo cambiarlo («Ordenar por apellido»). */
  orden: OrdenLista;
  onCambiarOrden: (orden: OrdenLista) => void;
  /** Escribe un operador en el buscador («Sin correo» es `-has:email`). */
  onFiltrar: (consulta: string) => void;
  addressBookUrl: string | null;
  /** Id REST de la libreta: el alta de una tarjeta entera va por la API, no por CardDAV. */
  addressBookId: string | null;
  onImported: () => void;
  offline: boolean;
  /** Entrar en el modo de selección (solo en el «…» del teléfono). Sin él, no se ofrece. */
  onSeleccionar?: (() => void) | undefined;
  /** Los duplicados, que en el teléfono pasan del botón de la cabecera al «…». */
  onDuplicados?: { count: number; abrir: () => void } | undefined;
  /** Las acciones de la etiqueta y de la libreta: en el teléfono, un grupo cada una. */
  grupos?: readonly AccionesDeMenu[] | undefined;
}): JSX.Element {
  const toast = useToast();
  const vcfRef = useRef<HTMLInputElement>(null);
  const csvRef = useRef<HTMLInputElement>(null);
  const [importing, setImporting] = useState(false);
  // Avance REAL de la importación de vCard: el total se conoce antes de la
  // primera escritura. Antes solo había un spinner mudo durante los cinco
  // minutos que tardan 2.000 tarjetas, sin forma de saber si seguía viva.
  // El CSV no lo necesita: va en UNA petición al servicio Go.
  const [vcfProgress, setVcfProgress] = useState<{ done: number; total: number } | null>(null);

  function reportImport(imported: number, skipped: number, kind: 'vCard' | 'CSV'): void {
    if (imported > 0) {
      toast.notify({
        tone: kind === 'vCard' && skipped > 0 ? 'warning' : 'success',
        title: t('io.imported', { count: imported }),
        ...(skipped
          ? {
              description: t(kind === 'vCard' ? 'io.vcardUnconfirmed' : 'io.skipped', {
                count: skipped,
              }),
            }
          : {}),
      });
      onImported();
    } else if (kind === 'vCard' && skipped > 0) {
      toast.notify({
        tone: 'danger',
        title: t('io.vcardUnconfirmed', { count: skipped }),
      });
    } else {
      toast.notify({
        tone: 'danger',
        title: t('io.noneImported'),
        description: kind === 'CSV' ? t('io.noneImportedCsv') : t('io.noneImportedVcard'),
      });
    }
  }

  async function onVcf(input: HTMLInputElement): Promise<void> {
    const file = input.files?.[0];
    input.value = ''; // permite reimportar el mismo fichero
    if (!file) return;
    // Sin id REST no se puede mandar el alta, aunque exista una URL CardDAV.
    if (!addressBookId) {
      toast.notify({ tone: 'danger', title: t('io.missingBookId') });
      return;
    }
    setImporting(true);
    try {
      const { imported, failed } = await importVcf(
        addressBookId,
        await file.text(),
        (done, total) => setVcfProgress({ done, total }),
      );
      reportImport(imported, failed, 'vCard');
    } catch {
      toast.notify({ tone: 'danger', title: t('io.vcardReadFailed') });
    } finally {
      setImporting(false);
      setVcfProgress(null);
    }
  }

  async function onCsv(input: HTMLInputElement): Promise<void> {
    const file = input.files?.[0];
    input.value = '';
    if (!file || !addressBookUrl) return;
    setImporting(true);
    try {
      const { imported, skipped } = await importCsv(addressBookUrl, await file.text());
      reportImport(imported, skipped, 'CSV');
    } catch {
      toast.notify({
        tone: 'danger',
        title: t('io.csvFailed'),
        description: t('io.csvFailedHint'),
      });
    } finally {
      setImporting(false);
    }
  }

  // El propio botón lleva la cuenta: es donde mira quien acaba de pulsarlo, y el
  // `aria-busy` del Button ya está puesto. role=status para que el avance también se
  // anuncie sin robar el foco. Una función y no un elemento: lo pintan dos botones.
  const progreso = (): JSX.Element | null =>
    vcfProgress ? (
      <span class="tabular-nums" role="status">
        {t('io.importProgress', vcfProgress)}
      </span>
    ) : null;

  /** Importar y exportar: lo mismo en el menú del escritorio y en el «…» del teléfono. */
  const accionesIo = (cerrar: () => void): JSX.Element => (
    <>
      {/* El orden de la libreta: por nombre (lo de siempre) o por apellido. Ofrece el
          otro, que es lo que hace al pulsarlo. */}
      <MenuItem
        onClick={() => {
          cerrar();
          onCambiarOrden(orden === 'nombre' ? 'apellido' : 'nombre');
        }}
      >
        {t(orden === 'nombre' ? 'list.sortByLastName' : 'list.sortByFirstName')}
      </MenuItem>
      {orden === 'organizacion' ? null : (
        <MenuItem
          onClick={() => {
            cerrar();
            onCambiarOrden('organizacion');
          }}
        >
          {t('list.groupByOrganization')}
        </MenuItem>
      )}
      <MenuSeparator />
      {/* Las fichas a medias. Escriben su operador en el buscador en vez de ser un filtro
          aparte: se ve qué se ha pedido, se combina y se quita borrándolo. */}
      {FILTROS_INCOMPLETOS.map(([operador, clave]) => (
        <MenuItem
          key={operador}
          disabled={contacts.length === 0}
          onClick={() => {
            cerrar();
            onFiltrar(operador);
          }}
        >
          {t(clave)}
        </MenuItem>
      ))}
      <MenuSeparator />
      <MenuItem
        disabled={offline || !addressBookUrl}
        onClick={() => {
          cerrar();
          vcfRef.current?.click();
        }}
      >
        {t('io.importVcard')}
      </MenuItem>
      <MenuItem
        disabled={offline || !addressBookUrl}
        onClick={() => {
          cerrar();
          csvRef.current?.click();
        }}
      >
        {t('io.importCsv')}
      </MenuItem>
      <MenuItem
        disabled={contacts.length === 0}
        onClick={() => {
          cerrar();
          downloadVcf(
            t('io.exportFilename'),
            contacts.map((c) => c.vcard),
          );
        }}
      >
        {t('io.exportVcard')}
      </MenuItem>
      <MenuItem
        disabled={offline}
        onClick={() => {
          cerrar();
          window.location.assign(withBase(import.meta.env.BASE_URL, '/api/export-csv'));
        }}
      >
        {t('io.exportCsv')}
      </MenuItem>
    </>
  );

  return (
    <>
      <input
        ref={vcfRef}
        type="file"
        accept=".vcf,text/vcard"
        class="hidden"
        aria-hidden="true"
        tabindex={-1}
        onChange={(e) => void onVcf(e.currentTarget)}
      />
      <input
        ref={csvRef}
        type="file"
        accept=".csv,text/csv"
        class="hidden"
        aria-hidden="true"
        tabindex={-1}
        onChange={(e) => void onCsv(e.currentTarget)}
      />
      {/* Dos menús con las mismas acciones y uno solo a la vista: el oculto lleva
          `display: none`, así que tampoco está en el orden de Tab ni lo lee nadie. */}
      <Dropdown
        class="max-md:hidden"
        label={t('io.menuLabel')}
        align="end"
        trigger={(props) => (
          <Button
            variant="secondary"
            size="sm"
            loading={importing}
            disabled={importing}
            trailingIcon={<Icon name="chevronDown" size={14} />}
            {...props}
          >
            {progreso() ?? t('io.button')}
          </Button>
        )}
      >
        {(cerrar) => accionesIo(cerrar)}
      </Dropdown>
      <Dropdown
        class="md:hidden"
        label={t('list.moreActions')}
        align="end"
        trigger={(props) => {
          // Importando, el «…» se apaga como el botón del escritorio y, con la cuenta de
          // la vCard, la enseña.
          const cuenta = progreso();
          return cuenta ? (
            <Button variant="ghost" size="sm" loading disabled {...props}>
              {cuenta}
            </Button>
          ) : (
            <Button
              variant="ghost"
              size="sm"
              iconOnly
              loading={importing}
              disabled={importing}
              aria-label={t('list.moreActions')}
              title={t('list.moreActions')}
              leadingIcon={<Icon name="ellipsis" size={16} />}
              {...props}
            />
          );
        }}
      >
        {(cerrar) => (
          <>
            {onSeleccionar ? (
              <MenuItem
                onClick={() => {
                  cerrar();
                  onSeleccionar();
                }}
              >
                {t('list.selectMode')}
              </MenuItem>
            ) : null}
            {onDuplicados ? (
              <MenuItem
                onClick={() => {
                  cerrar();
                  onDuplicados.abrir();
                }}
              >
                {t('list.reviewDuplicates', { count: onDuplicados.count })}
              </MenuItem>
            ) : null}
            {onSeleccionar || onDuplicados ? <MenuSeparator /> : null}
            {grupos.map((g) => (
              <Fragment key={g.rotulo}>
                {/* Un grupo con su nombre: «Cambiar nombre» y «Eliminar» de la etiqueta
                    y de la libreta se leen distintos aunque digan lo mismo. */}
                <div role="group" aria-label={g.rotulo}>
                  <div
                    aria-hidden="true"
                    class="text-text-subtle px-3 pt-1.5 pb-0.5 text-xs font-medium"
                  >
                    {g.rotulo}
                  </div>
                  {g.elementos(cerrar)}
                </div>
                <MenuSeparator />
              </Fragment>
            ))}
            {accionesIo(cerrar)}
          </>
        )}
      </Dropdown>
    </>
  );
}

/** Pasa los avisos de la Shell a quien vive fuera de ella. */
function PuenteDeAvisos({
  alTener,
}: {
  alTener: (avisos: ReturnType<typeof useToast>) => void;
}): null {
  const toast = useToast();
  useEffect(() => alTener(toast), [toast, alTener]);
  return null;
}

/** «Copiar los correos»: el principal de cada uno, sin repetir y sin tope. */
async function copiarCorreos(
  toast: ReturnType<typeof useToast>,
  t: T,
  contactos: Contact[],
): Promise<void> {
  const correos = correosParaCopiar(contactos);
  if (correos.length === 0) {
    toast.notify({ tone: 'info', title: t('batch.noEmail') });
    return;
  }
  try {
    await navigator.clipboard.writeText(correos.join(', '));
    toast.notify({ tone: 'success', title: t('batch.emailsCopied') });
  } catch {
    toast.notify({ tone: 'danger', title: t('detail.copyFailed') });
  }
}

/**
 * «Enviar correo a todos»: abre el redactor de Sytue Mail con un correo por persona
 * (el principal) en «Para». Lo usan la barra de selección y el menú de la etiqueta.
 * Sin ningún correo no abre un redactor vacío: lo dice; y si había más de los que
 * caben en el enlace, avisa de que van los primeros.
 */
function enviarCorreoATodos(
  toast: ReturnType<typeof useToast>,
  t: T,
  contactos: Contact[],
  mailBase: string,
): void {
  const { correos, recortado } = correosDe(contactos);
  if (correos.length === 0) {
    toast.notify({ tone: 'info', title: t('batch.noEmail') });
    return;
  }
  if (recortado)
    toast.notify({ tone: 'warning', title: t('batch.emailCapped', { count: correos.length }) });
  window.open(enlaceCorreoATodos(mailBase, correos), '_blank', 'noopener');
}

/** «Crear una reunión con todos»: Calendar con la gente ya invitada, como el correo. */
function reunirATodos(
  toast: ReturnType<typeof useToast>,
  t: T,
  contactos: Contact[],
  calendarBase: string,
  titulo?: string,
): void {
  const { correos, recortado } = correosDe(contactos);
  if (correos.length === 0) {
    toast.notify({ tone: 'info', title: t('batch.noEmail') });
    return;
  }
  if (recortado)
    toast.notify({ tone: 'warning', title: t('batch.emailCapped', { count: correos.length }) });
  window.open(enlaceReunion(calendarBase, correos, titulo), '_blank', 'noopener');
}

async function copiarTelefonos(
  toast: ReturnType<typeof useToast>,
  t: T,
  contactos: Contact[],
): Promise<void> {
  const telefonos = telefonosParaCopiar(contactos);
  if (telefonos.length === 0) {
    toast.notify({ tone: 'info', title: t('batch.noPhone') });
    return;
  }
  try {
    await navigator.clipboard.writeText(telefonos.join(', '));
    toast.notify({ tone: 'success', title: t('batch.phonesCopied') });
  } catch {
    toast.notify({ tone: 'danger', title: t('detail.copyFailed') });
  }
}

/**
 * Las acciones de la etiqueta o de la libreta activas, para pintarlas en su botón (en el
 * escritorio, `LabelActions` y `BookActions`) o como un grupo del «…» de la lista (en el
 * teléfono, donde los dos botones sueltos en la cabecera no cabían junto al «…»).
 */
export interface AccionesDeMenu {
  /** «Acciones de la etiqueta», «Acciones de la libreta»: el nombre del botón o del grupo. */
  rotulo: string;
  ocupado: boolean;
  /** Los elementos del menú; `cerrar` lo cierra antes de actuar. */
  elementos: (cerrar: () => void) => JSX.Element;
  /** El diálogo de confirmar el borrado, montado una vez donde se pinten. */
  dialogo: JSX.Element | null;
}

/**
 * LabelActions — cambiar el nombre y eliminar la etiqueta por la que se está
 * filtrando. Eliminarla NO tiene vuelta atrás (no hay papelera de etiquetas), así
 * que pregunta; los contactos no se tocan y el diálogo lo dice. Vive bajo la
 * Sytue Shell para poder usar useToast (mismo motivo que VcardToolbar). Sin etiqueta,
 * nada.
 */
export function useAccionesEtiqueta({
  t,
  group,
  members,
  mailBase,
  calendarBase,
  onRename,
  onDeleted,
}: {
  t: T;
  group: ContactGroup | null;
  /** Los contactos de la libreta que llevan la etiqueta. */
  members: Contact[];
  mailBase: string;
  calendarBase: string;
  onRename: () => void;
  onDeleted: () => void;
}): AccionesDeMenu | null {
  const toast = useToast();
  const { confirmar, dialogo } = useConfirm();
  const [busy, setBusy] = useState(false);
  if (!group) return null;
  const etiqueta = group;

  async function remove(): Promise<void> {
    const ok = await confirmar({
      titulo: t('label.delete'),
      mensaje: t('label.deleteConfirm', { label: etiqueta.name }),
      confirmLabel: t('label.delete'),
      tone: 'danger',
    });
    if (!ok) return;
    setBusy(true);
    try {
      await deleteGroup(etiqueta.id);
      toast.notify({ tone: 'success', title: t('label.deleted') });
      onDeleted();
    } catch {
      toast.notify({
        tone: 'danger',
        title: t('label.deleteFailed'),
        description: t('common.tryAgainSoon'),
      });
    } finally {
      setBusy(false);
    }
  }

  return {
    rotulo: t('label.actions'),
    ocupado: busy,
    dialogo,
    elementos: (close) => (
      <>
        {/* Lo que se hace CON la etiqueta, antes de lo que se le hace a ella. */}
        <MenuItem
          disabled={members.length === 0}
          onClick={() => {
            close();
            enviarCorreoATodos(toast, t, members, mailBase);
          }}
        >
          {t('batch.emailAll')}
        </MenuItem>
        <MenuItem
          disabled={members.length === 0}
          onClick={() => {
            close();
            reunirATodos(toast, t, members, calendarBase, etiqueta.name);
          }}
        >
          {t('batch.meeting')}
        </MenuItem>
        <MenuItem
          disabled={members.length === 0}
          onClick={() => {
            close();
            downloadVcf(
              exportFilename(etiqueta.name),
              members.map((c) => c.vcard),
            );
          }}
        >
          {t('batch.exportVcf')}
        </MenuItem>
        <MenuItem
          onClick={() => {
            close();
            onRename();
          }}
        >
          {t('label.rename')}
        </MenuItem>
        <MenuItem
          danger
          onClick={() => {
            close();
            void remove();
          }}
        >
          {t('label.delete')}
        </MenuItem>
      </>
    ),
  };
}

/** El botón de las acciones de la etiqueta, con su menú (`useAccionesEtiqueta`). */
export function LabelActions(
  props: Parameters<typeof useAccionesEtiqueta>[0] & { group: ContactGroup; class?: string },
): JSX.Element {
  const acciones = useAccionesEtiqueta(props);
  return (
    <BotonDeAcciones
      acciones={acciones}
      class={props.class}
      // A 16, como el `user` de BookActions que va al lado.
      icono={<TagGlyph size={16} />}
    />
  );
}

/**
 * BookActions — cambiar el nombre y eliminar la libreta activa. Sin `id` (el
 * BFF no pudo emparejar el id REST con la libreta CardDAV) no se ofrece nada:
 * mejor no mostrar el botón que mostrarlo y que falle. La libreta por defecto
 * tampoco se puede borrar (el servicio la protege); si lo es, solo se ofrece
 * renombrar. Mismo patrón que LabelActions.
 */
export function useAccionesLibreta({
  t,
  book,
  onRename,
  onDeleted,
}: {
  t: T;
  book: AddressBook | null;
  onRename: () => void;
  onDeleted: () => void;
}): AccionesDeMenu | null {
  const toast = useToast();
  const { confirmar, dialogo } = useConfirm();
  const [busy, setBusy] = useState(false);
  if (!book?.id) return null;
  const libreta = book;
  const id = book.id;

  async function remove(): Promise<void> {
    const ok = await confirmar({
      titulo: t('book.delete'),
      mensaje: t('book.deleteConfirm', { book: libreta.displayName }),
      confirmLabel: t('book.delete'),
      tone: 'danger',
    });
    if (!ok) return;
    setBusy(true);
    try {
      await deleteAddressBook(id);
      toast.notify({ tone: 'success', title: t('book.deleted') });
      onDeleted();
    } catch {
      toast.notify({
        tone: 'danger',
        title: t('book.deleteFailed'),
        description: t('common.tryAgainSoon'),
      });
    } finally {
      setBusy(false);
    }
  }

  return {
    rotulo: t('book.actions'),
    ocupado: busy,
    dialogo,
    elementos: (close) => (
      <>
        <MenuItem
          onClick={() => {
            close();
            onRename();
          }}
        >
          {t('book.rename')}
        </MenuItem>
        {!libreta.isDefault ? (
          <MenuItem
            danger
            onClick={() => {
              close();
              void remove();
            }}
          >
            {t('book.delete')}
          </MenuItem>
        ) : null}
      </>
    ),
  };
}

/** El botón fantasma de solo icono con el menú de unas acciones, y su diálogo. */
function BotonDeAcciones({
  acciones,
  icono,
  class: cls,
}: {
  acciones: AccionesDeMenu | null;
  icono: JSX.Element;
  class?: string | undefined;
}): JSX.Element | null {
  if (!acciones) return null;
  return (
    <>
      <Dropdown
        {...(cls ? { class: cls } : {})}
        label={acciones.rotulo}
        align="end"
        trigger={({ onClick, ...aria }) => (
          <Button
            {...aria}
            onClick={onClick}
            variant="ghost"
            size="sm"
            iconOnly
            disabled={acciones.ocupado}
            aria-label={acciones.rotulo}
            title={acciones.rotulo}
            leadingIcon={icono}
          />
        )}
      >
        {acciones.elementos}
      </Dropdown>
      {acciones.dialogo}
    </>
  );
}

/** Icono de etiqueta (24-grid, envoltorio `Glifo`): @sytue/ui aún no expone un glifo
 *  «tag», así que va inline (mismo patrón que VideoGlyph en Chat). */
function TagGlyph({ size = 18 }: { size?: number }): JSX.Element {
  return (
    <Glifo size={size}>
      <path d="M20.6 13.4 12 22l-9-9V3h10l7.6 7.6a2 2 0 0 1 0 2.8Z" />
      <path d="M7.5 7.5h.01" />
    </Glifo>
  );
}

/** Estrella «destacado» (24-grid, envoltorio `Glifo`). Rellena si `filled`. Glifo inline:
 *  @sytue/ui no expone «star» (mismo patrón que TagGlyph). */
/** Tarta con una vela: mismo lenguaje que los otros glifos (rejilla 24, envoltorio `Glifo`). */
function CakeGlyph({ size = 18 }: { size?: number }): JSX.Element {
  return (
    <Glifo size={size}>
      <path d="M4 20h16M4 20v-7a2 2 0 0 1 2-2h12a2 2 0 0 1 2 2v7M4 15.5c1.5 1.5 3 1.5 4.5 0s3-1.5 4.5 0 3 1.5 4.5 0 2-1 2.5-.5" />
      <path d="M12 11V8M12 5.5a1 1 0 1 0 0-.01" />
    </Glifo>
  );
}

function StarGlyph({ filled, size = 18 }: { filled: boolean; size?: number }): JSX.Element {
  return (
    <Glifo
      d="M12 3.6L14.4 9.3L20.6 9.8L15.9 13.9L17.3 19.9L12 16.7L6.7 19.9L8.1 13.9L3.4 9.8L9.6 9.3Z"
      size={size}
      fill={filled ? 'currentColor' : undefined}
    />
  );
}

/** Papelera (24-grid, envoltorio `Glifo`). Glifo inline (@sytue/ui no expone «trash»). */
function TrashGlyph({ size = 18 }: { size?: number }): JSX.Element {
  return (
    <Glifo size={size}>
      <path d="M3 6h18" />
      <path d="M8 6V4a1 1 0 0 1 1-1h6a1 1 0 0 1 1 1v2" />
      <path d="M19 6l-1 14a2 2 0 0 1-2 2H8a2 2 0 0 1-2-2L5 6" />
      <path d="M10 11v6M14 11v6" />
    </Glifo>
  );
}

/**
 * LabelModal — alta de una etiqueta (grupo) en la libreta activa y cambio de
 * nombre de una existente (`editing`). El PUT del servicio reemplaza también la
 * pertenencia, así que al renombrar se reenvían SUS miembros: mandar [] dejaría
 * la etiqueta vacía. Vive bajo la Sytue Shell para usar useToast (mismo motivo
 * que VcardToolbar).
 */
function LabelModal({
  t,
  open,
  editing,
  para,
  addressBookUrl,
  onClose,
  onSaved,
}: {
  t: T;
  open: boolean;
  editing: ContactGroup | null;
  /** Los UID a los que se les pone la etiqueta recién creada. */
  para?: string[] | undefined;
  addressBookUrl: string | null;
  onClose: () => void;
  onSaved: () => void;
}): JSX.Element {
  const toast = useToast();
  const [name, setName] = useState('');
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState<string | undefined>(undefined);

  // Al (re)abrir: el nombre actual si se renombra, vacío si es un alta.
  useEffect(() => {
    if (!open) return;
    setName(editing?.name ?? '');
    setError(undefined);
  }, [open, editing]);

  async function handleSave(): Promise<void> {
    const trimmed = name.trim();
    if (!trimmed) {
      setError(t('label.nameRequired'));
      return;
    }
    if (!editing && !addressBookUrl) return;
    setSaving(true);
    try {
      if (editing) {
        await updateGroup({ id: editing.id, name: trimmed, members: editing.members });
        toast.notify({ tone: 'success', title: t('label.renamed') });
      } else if (addressBookUrl) {
        const nueva = await createGroup(addressBookUrl, trimmed);
        // Si esto falla la etiqueta ya existe: se dice que no se pudo PONER, no que no se
        // pudo crear, o quien reintenta acaba con dos.
        const puesta = para?.length
          ? await batchGroupMembers(nueva.id, para, true).then(
              () => true,
              () => false,
            )
          : true;
        toast.notify(
          puesta
            ? {
                tone: 'success',
                title: para?.length ? t('batch.addedTo', { label: trimmed }) : t('label.created'),
              }
            : {
                tone: 'danger',
                title: t('detail.labelFailed'),
                description: t('common.tryAgainSoon'),
              },
        );
      }
      onSaved();
      onClose();
    } catch {
      toast.notify({
        tone: 'danger',
        title: editing ? t('label.renameFailed') : t('label.createFailed'),
        description: t('common.tryAgainSoon'),
      });
    } finally {
      setSaving(false);
    }
  }

  return (
    <Modal
      open={open}
      onClose={onClose}
      title={editing ? t('label.renameTitle') : t('label.newTitle')}
      size="sm"
      dismissable={!saving}
      footer={
        <>
          <Button variant="secondary" onClick={onClose} disabled={saving}>
            {t('common.cancel')}
          </Button>
          <Button
            variant="primary"
            onClick={() => void handleSave()}
            loading={saving}
            disabled={saving}
          >
            {editing ? t('common.save') : t('common.create')}
          </Button>
        </>
      }
    >
      <FieldGroup label={t('common.name')} htmlFor="g-name" required {...(error ? { error } : {})}>
        <Input
          id="g-name"
          value={name}
          placeholder={t('label.namePlaceholder')}
          autocomplete="off"
          invalid={Boolean(error)}
          aria-describedby={describedBy('g-name', undefined, error)}
          onInput={(e) => {
            setName(e.currentTarget.value);
            setError(undefined);
          }}
          onKeyDown={(e: KeyboardEvent) => {
            if (e.key === 'Enter') {
              e.preventDefault();
              void handleSave();
            }
          }}
        />
      </FieldGroup>
    </Modal>
  );
}

/**
 * AddressBookModal — alta de una libreta y cambio de nombre de una existente
 * (`editing`). Mismo patrón que LabelModal: el servicio soportaba
 * crear/renombrar/borrar libretas (`/api/v1/address-books`) desde el primer
 * día; la interfaz solo sabía listar la que ya hubiera.
 */
function AddressBookModal({
  t,
  open,
  editing,
  onClose,
  onSaved,
}: {
  t: T;
  open: boolean;
  editing: AddressBook | null;
  onClose: () => void;
  onSaved: () => void;
}): JSX.Element {
  const toast = useToast();
  const [name, setName] = useState('');
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState<string | undefined>(undefined);

  useEffect(() => {
    if (!open) return;
    setName(editing?.displayName ?? '');
    setError(undefined);
  }, [open, editing]);

  async function handleSave(): Promise<void> {
    const trimmed = name.trim();
    if (!trimmed) {
      setError(t('book.nameRequired'));
      return;
    }
    setSaving(true);
    try {
      if (editing) {
        if (!editing.id) throw new Error('sin id REST');
        await renameAddressBook(editing.id, trimmed);
        toast.notify({ tone: 'success', title: t('book.renamed') });
      } else {
        await createAddressBook(trimmed);
        toast.notify({ tone: 'success', title: t('book.created') });
      }
      onSaved();
      onClose();
    } catch {
      toast.notify({
        tone: 'danger',
        title: editing ? t('book.renameFailed') : t('book.createFailed'),
        description: t('common.tryAgainSoon'),
      });
    } finally {
      setSaving(false);
    }
  }

  return (
    <Modal
      open={open}
      onClose={onClose}
      title={editing ? t('book.renameTitle') : t('book.newTitle')}
      size="sm"
      dismissable={!saving}
      footer={
        <>
          <Button variant="secondary" onClick={onClose} disabled={saving}>
            {t('common.cancel')}
          </Button>
          <Button
            variant="primary"
            onClick={() => void handleSave()}
            loading={saving}
            disabled={saving}
          >
            {editing ? t('common.save') : t('common.create')}
          </Button>
        </>
      }
    >
      <FieldGroup label={t('common.name')} htmlFor="b-name" required {...(error ? { error } : {})}>
        <Input
          id="b-name"
          value={name}
          placeholder={t('book.namePlaceholder')}
          autocomplete="off"
          invalid={Boolean(error)}
          aria-describedby={describedBy('b-name', undefined, error)}
          onInput={(e) => {
            setName(e.currentTarget.value);
            setError(undefined);
          }}
          onKeyDown={(e: KeyboardEvent) => {
            if (e.key === 'Enter') {
              e.preventDefault();
              void handleSave();
            }
          }}
        />
      </FieldGroup>
    </Modal>
  );
}

/**
 * DuplicatesModal — lista los grupos de posibles duplicados detectados en la
 * libreta (fichas que comparten nombre, correo o teléfono). «Combinar» en un
 * grupo abre la MergeModal existente acotada a ese grupo. Vive bajo la Sytue
 * Shell (mismo patrón que las demás modales de esta app).
 */
function DuplicatesModal({
  t,
  open,
  groups,
  onClose,
  onPick,
  onDistintos,
}: {
  t: T;
  open: boolean;
  groups: Contact[][];
  onClose: () => void;
  onPick: (group: Contact[]) => void;
  /** «No son la misma persona»: el grupo deja de proponerse en este navegador. */
  onDistintos: (group: Contact[]) => void;
}): JSX.Element {
  return (
    <Modal
      open={open}
      onClose={onClose}
      title={t('duplicates.title')}
      size="md"
      footer={
        <>
          <Button variant="secondary" onClick={onClose}>
            {t('common.close')}
          </Button>
        </>
      }
    >
      {groups.length === 0 ? (
        <EmptyState compact title={t('duplicates.empty')} />
      ) : (
        <div class="flex flex-col gap-3">
          <p class="text-text-muted text-sm">{t('duplicates.description')}</p>
          <ul class="flex flex-col gap-2">
            {groups.map((group) => (
              <li
                key={group.map((c) => c.href).join('|')}
                class="border-border flex flex-col gap-2 rounded-md border p-3"
              >
                {/* Los nombres, a lo ancho y encima de las acciones: son lo que hay que leer
                    para decidir, y en la misma línea se quedaban en dos sílabas. */}
                <div class="flex min-w-0 items-center gap-2.5">
                  <div class="flex -space-x-2">
                    {group.slice(0, 3).map((c) => (
                      <Avatar key={c.href} name={c.fullName} size="sm" />
                    ))}
                  </div>
                  <div class="min-w-0">
                    <p
                      class="text-text truncate text-sm font-medium"
                      title={group.map((c) => c.fullName).join(', ')}
                    >
                      {group.map((c) => c.fullName).join(', ')}
                    </p>
                    <p class="sytue-meta truncate">
                      {group[0]?.emails[0] ??
                        group[0]?.phones[0] ??
                        group[0]?.organization ??
                        t('duplicates.cards', { count: group.length })}
                    </p>
                  </div>
                </div>
                <div class="flex flex-wrap items-center justify-end gap-1.5">
                  <Button variant="ghost" size="sm" onClick={() => onDistintos(group)}>
                    {t('duplicates.notSame')}
                  </Button>
                  <Button variant="secondary" size="sm" onClick={() => onPick(group)}>
                    {t('duplicates.merge')}
                  </Button>
                </div>
              </li>
            ))}
          </ul>
        </div>
      )}
    </Modal>
  );
}

/**
 * MergeModal — «Combinar con…»: fusiona dos contactos de la MISMA libreta
 * (candidates ya viene acotado a la libreta activa, sin el superviviente).
 * Paso 1: buscador + lista para elegir el 2.º contacto (el que se eliminará).
 * Paso 2: confirmación con elección de nombre/organización si difieren
 * (superviviente por defecto) y resumen del resultado. Vive bajo la Sytue
 * Shell para poder usar useToast (mismo motivo que VcardToolbar/LabelModal).
 */
function MergeModal({
  t,
  survivor,
  candidates,
  onClose,
  onMerge,
}: {
  t: T;
  survivor: Contact | null;
  candidates: Contact[];
  onClose: () => void;
  onMerge: (
    survivor: Contact,
    loser: Contact,
    merged: ContactInput,
  ) => Promise<'merged' | 'duplicate'>;
}): JSX.Element {
  const toast = useToast();
  const [loser, setLoser] = useState<Contact | null>(null);
  const [search, setSearch] = useState('');
  const [keepName, setKeepName] = useState<'survivor' | 'loser'>('survivor');
  const [keepOrg, setKeepOrg] = useState<'survivor' | 'loser'>('survivor');
  const [busy, setBusy] = useState(false);

  const open = survivor !== null;

  // Al (re)abrir, vuelta al paso de selección con las elecciones por defecto.
  useEffect(() => {
    if (!open) return;
    setLoser(null);
    setSearch('');
    setKeepName('survivor');
    setKeepOrg('survivor');
  }, [open]);

  const q = search.trim().toLowerCase();
  const options = q
    ? candidates.filter((c) => contiene(c.fullName, q) || c.emails.some((e) => contiene(e, q)))
    : candidates;

  const merged =
    survivor && loser
      ? buildMergeInput(survivor, loser, {
          ...(keepName === 'loser' ? { fullName: loser.fullName } : {}),
          ...(keepOrg === 'loser' && loser.organization
            ? { organization: loser.organization }
            : {}),
        })
      : null;

  async function handleMerge(): Promise<void> {
    if (!survivor || !loser || !merged) return;
    setBusy(true);
    try {
      const outcome = await onMerge(survivor, loser, merged);
      if (outcome === 'merged') {
        toast.notify({
          tone: 'success',
          title: t('merge.done'),
          description: t('merge.doneDescription', {
            loser: loser.fullName,
            survivor: merged.fullName,
          }),
        });
      } else {
        toast.notify({
          tone: 'warning',
          title: t('merge.partial'),
          description: t('merge.partialDescription', {
            loser: loser.fullName,
            survivor: merged.fullName,
          }),
        });
      }
      onClose();
    } catch {
      toast.notify({
        tone: 'danger',
        title: t('merge.failed'),
        description: t('merge.failedHint'),
      });
    } finally {
      setBusy(false);
    }
  }

  return (
    <Modal
      open={open}
      onClose={onClose}
      title={loser ? t('merge.confirmTitle') : t('merge.selectTitle')}
      size="md"
      dismissable={!busy}
      footer={
        loser ? (
          <>
            <Button variant="secondary" onClick={() => setLoser(null)} disabled={busy}>
              {t('common.back')}
            </Button>
            <Button
              variant="primary"
              onClick={() => void handleMerge()}
              loading={busy}
              disabled={busy}
            >
              {t('merge.confirm')}
            </Button>
          </>
        ) : (
          <Button variant="secondary" onClick={onClose}>
            {t('common.cancel')}
          </Button>
        )
      }
    >
      {survivor && loser && merged ? (
        <div class="flex flex-col gap-4">
          {/* Frase completa desde el catálogo: el orden de «X se añade a Y» no
              es el mismo en las cinco lenguas, así que no se concatena. */}
          <p class="text-text text-base">
            {t('merge.explain', { loser: loser.fullName, survivor: survivor.fullName })}
          </p>
          {survivor.fullName.trim() !== loser.fullName.trim() ? (
            <fieldset class="flex flex-col gap-1.5">
              <legend class="text-text-muted mb-1.5 text-sm font-medium">
                {t('merge.keepName')}
              </legend>
              <Radio
                name="merge-name"
                label={survivor.fullName}
                checked={keepName === 'survivor'}
                onChange={() => setKeepName('survivor')}
              />
              <Radio
                name="merge-name"
                label={loser.fullName}
                checked={keepName === 'loser'}
                onChange={() => setKeepName('loser')}
              />
            </fieldset>
          ) : null}
          {survivor.organization &&
          loser.organization &&
          survivor.organization !== loser.organization ? (
            <fieldset class="flex flex-col gap-1.5">
              <legend class="text-text-muted mb-1.5 text-sm font-medium">
                {t('merge.keepOrganization')}
              </legend>
              <Radio
                name="merge-org"
                label={survivor.organization}
                checked={keepOrg === 'survivor'}
                onChange={() => setKeepOrg('survivor')}
              />
              <Radio
                name="merge-org"
                label={loser.organization}
                checked={keepOrg === 'loser'}
                onChange={() => setKeepOrg('loser')}
              />
            </fieldset>
          ) : null}
          <p class="border-border text-text-muted border-t pt-3 text-sm">
            {t('merge.result', {
              emails: t('merge.resultEmails', { count: merged.emails.length }),
              phones: t('merge.resultPhones', { count: merged.phones.length }),
            })}
          </p>
        </div>
      ) : (
        <div class="flex flex-col gap-3">
          <Input
            type="search"
            placeholder={t('merge.searchPlaceholder')}
            aria-label={t('merge.searchLabel')}
            leadingIcon={<Icon name="search" size={16} />}
            value={search}
            onInput={(e) => setSearch(e.currentTarget.value)}
          />
          {options.length === 0 ? (
            <p class="text-text-muted py-6 text-center text-sm">
              {candidates.length === 0 ? t('merge.noCandidates') : t('merge.noMatches')}
            </p>
          ) : (
            <div class="border-border max-h-80 overflow-y-auto rounded-md border">
              <List selectable label={t('merge.listLabel')}>
                {options.map((c, index) => (
                  <ListItem
                    key={c.href}
                    index={index}
                    class="sytue-focus-ring-inner"
                    onClick={() => setLoser(c)}
                    onKeyDown={(e: KeyboardEvent) => {
                      if (e.key === 'Enter' || e.key === ' ') {
                        e.preventDefault();
                        setLoser(c);
                      }
                    }}
                    leading={<Avatar name={c.fullName} size="sm" />}
                    title={<span title={c.fullName}>{c.fullName}</span>}
                    subtitle={
                      (c.emails[0] ?? c.organization) ? (
                        <span title={c.emails[0] ?? c.organization}>
                          {c.emails[0] ?? c.organization}
                        </span>
                      ) : undefined
                    }
                  />
                ))}
              </List>
            </div>
          )}
        </div>
      )}
    </Modal>
  );
}

/**
 * TrashModal — papelera del usuario: lista los contactos borrados y permite
 * RESTAURAR o ELIMINAR DEFINITIVAMENTE (con confirmación en línea). Reusa el
 * soft-delete existente del backend. Vive bajo la Sytue Shell (useToast).
 */
function TrashModal({
  t,
  open,
  onClose,
  onChanged,
}: {
  t: T;
  open: boolean;
  onClose: () => void;
  onChanged: () => void;
}): JSX.Element {
  const toast = useToast();
  const [items, setItems] = useState<TrashItem[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState(false);
  const [busyId, setBusyId] = useState<string | null>(null);
  const [confirmId, setConfirmId] = useState<string | null>(null);
  const [busca, setBusca] = useState('');
  // Lo que se está haciendo con la papelera ENTERA; mientras tanto no se toca ninguna fila.
  const [entera, setEntera] = useState<'restaurar' | 'vaciar' | null>(null);
  const { confirmar, dialogo } = useConfirm();
  // Sube con «Reintentar»: vuelve a pedir la papelera sin cerrar el diálogo.
  const [intento, setIntento] = useState(0);

  useEffect(() => {
    if (!open) return;
    setConfirmId(null);
    setBusca('');
    setLoading(true);
    setError(false);
    listTrash()
      .then((res) => setItems(res.items))
      .catch(() => setError(true))
      .finally(() => setLoading(false));
  }, [open, intento]);

  /** «Restaurar todo» y «Vaciar la papelera». Vaciar no tiene vuelta atrás: pregunta. */
  async function conLaEntera(que: 'restaurar' | 'vaciar'): Promise<void> {
    if (
      que === 'vaciar' &&
      !(await confirmar({
        titulo: t('trash.emptyAll'),
        mensaje: t('trash.emptyAllConfirm'),
        confirmLabel: t('trash.emptyAll'),
        tone: 'danger',
      }))
    )
      return;
    setEntera(que);
    try {
      const { hechos, fallidos } = await conToda(
        listTrash,
        que === 'vaciar' ? purgeContact : restoreContact,
      );
      toast.notify(
        fallidos > 0
          ? {
              tone: 'warning',
              title: t('trash.allPartial', { count: fallidos }),
              description: t('common.tryAgainSoon'),
            }
          : {
              tone: 'success',
              title:
                que === 'vaciar' ? t('trash.emptied') : t('trash.allRestored', { count: hechos }),
            },
      );
    } catch {
      toast.notify({
        tone: 'danger',
        title: t('common.actionFailed'),
        description: t('common.tryAgainSoon'),
      });
    } finally {
      setEntera(null);
      setIntento((n) => n + 1);
      onChanged();
    }
  }

  const q = busca.trim();
  const visibles = q
    ? items.filter((it) =>
        [it.formatted_name, it.primary_email, it.organization].some((v) => contiene(v ?? '', q)),
      )
    : items;

  async function restore(it: TrashItem): Promise<void> {
    setBusyId(it.id);
    try {
      await restoreContact(it.id);
      setItems((xs) => xs.filter((x) => x.id !== it.id));
      onChanged();
      toast.notify({ tone: 'success', title: t('trash.restored') });
    } catch {
      toast.notify({
        tone: 'danger',
        title: t('trash.restoreFailed'),
        description: t('common.tryAgain'),
      });
    } finally {
      setBusyId(null);
    }
  }

  async function purge(it: TrashItem): Promise<void> {
    setBusyId(it.id);
    try {
      await purgeContact(it.id);
      setItems((xs) => xs.filter((x) => x.id !== it.id));
      setConfirmId(null);
      onChanged();
      toast.notify({ tone: 'success', title: t('trash.purged') });
    } catch {
      toast.notify({
        tone: 'danger',
        title: t('trash.purgeFailed'),
        description: t('common.tryAgain'),
      });
    } finally {
      setBusyId(null);
    }
  }

  return (
    <Modal
      open={open}
      onClose={onClose}
      title={t('trash.title')}
      size="md"
      dismissable={entera === null}
      footer={
        <>
          {items.length > 0 && !loading ? (
            <>
              <Button
                variant="danger"
                class="md:mr-auto"
                loading={entera === 'vaciar'}
                disabled={entera !== null || busyId !== null}
                onClick={() => void conLaEntera('vaciar')}
              >
                {t('trash.emptyAll')}
              </Button>
              <Button
                variant="secondary"
                loading={entera === 'restaurar'}
                disabled={entera !== null || busyId !== null}
                onClick={() => void conLaEntera('restaurar')}
              >
                {t('trash.restoreAll')}
              </Button>
            </>
          ) : null}
          <Button variant="secondary" onClick={onClose}>
            {t('common.close')}
          </Button>
        </>
      }
    >
      {loading ? (
        <div class="flex justify-center py-8">
          <Spinner class="text-text-muted" label={t('trash.loading')} />
        </div>
      ) : error ? (
        <EmptyState
          compact
          tone="error"
          title={t('trash.loadFailed')}
          action={
            <Button variant="secondary" size="sm" onClick={() => setIntento((n) => n + 1)}>
              {t('common.retry')}
            </Button>
          }
        />
      ) : items.length === 0 ? (
        <EmptyState compact icon="trash" title={t('trash.empty')} />
      ) : (
        <div class="flex flex-col gap-2">
          <p class="text-text-muted text-sm">{t('trash.description')}</p>
          <Input
            type="search"
            value={busca}
            aria-label={t('trash.search')}
            placeholder={t('trash.search')}
            leadingIcon={<Icon name="search" size={16} />}
            onInput={(e) => setBusca(e.currentTarget.value)}
          />
          {visibles.length === 0 ? (
            <EmptyState compact icon="search" title={t('merge.noMatches')} />
          ) : null}
          <ul class="flex flex-col gap-2">
            {visibles.map((it) => (
              <li
                key={it.id}
                // En el teléfono, la persona entera arriba y las acciones debajo: en una
                // fila, «Restaurar» y «Eliminar» dejaban el nombre en 102 px y la
                // confirmación lo hacía desaparecer (no se veía a quién se borraba).
                class="border-border flex items-center justify-between gap-3 rounded-md border p-3 max-md:flex-wrap max-md:gap-2"
              >
                <div class="flex min-w-0 items-center gap-2.5 max-md:basis-full">
                  <Avatar name={it.formatted_name} size="sm" />
                  <div class="min-w-0">
                    <p class="text-text truncate text-sm font-medium" title={it.formatted_name}>
                      {it.formatted_name}
                    </p>
                    <p class="sytue-meta truncate">{it.primary_email ?? it.organization ?? '—'}</p>
                  </div>
                </div>
                {confirmId === it.id ? (
                  <div class="flex shrink-0 items-center gap-1.5 max-md:w-full">
                    <span class="text-text-muted text-xs max-md:mr-auto">
                      {t('trash.confirmPurge')}
                    </span>
                    <Button
                      variant="danger"
                      size="sm"
                      id="trash-purge-confirm"
                      loading={busyId === it.id}
                      disabled={busyId !== null || entera !== null}
                      onClick={() => void purge(it)}
                    >
                      {t('trash.confirmYes')}
                    </Button>
                    <Button
                      variant="secondary"
                      size="sm"
                      disabled={busyId !== null || entera !== null}
                      onClick={() => {
                        setConfirmId(null);
                        requestAnimationFrame(() =>
                          document.getElementById(`trash-del-${it.id}`)?.focus(),
                        );
                      }}
                    >
                      {t('trash.confirmNo')}
                    </Button>
                  </div>
                ) : (
                  <div class="flex shrink-0 items-center gap-1.5 max-md:w-full max-md:justify-end">
                    <Button
                      variant="secondary"
                      size="sm"
                      loading={busyId === it.id}
                      disabled={busyId !== null || entera !== null}
                      onClick={() => void restore(it)}
                    >
                      {t('trash.restore')}
                    </Button>
                    <Button
                      variant="ghost"
                      size="sm"
                      id={`trash-del-${it.id}`}
                      disabled={busyId !== null || entera !== null}
                      onClick={() => {
                        setConfirmId(it.id);
                        requestAnimationFrame(() =>
                          document.getElementById('trash-purge-confirm')?.focus(),
                        );
                      }}
                    >
                      {t('common.delete')}
                    </Button>
                  </div>
                )}
              </li>
            ))}
          </ul>
        </div>
      )}
      {dialogo}
    </Modal>
  );
}

/**
 * BatchBar — barra contextual de acciones EN LOTE sobre los contactos marcados
 * (multiselección). Aparece solo con selección; anuncia el conteo (aria-live) y
 * ofrece papelera, destacar/quitar destacado y añadir/quitar de etiqueta en lote.
 * Cada acción llama al BFF (una consulta `uid = ANY` en el servicio Go). Vive bajo
 * la Sytue Shell para usar useToast.
 */
export function BatchBar({
  t,
  count,
  uids,
  contacts,
  mailBase,
  calendarBase,
  groups,
  onCrearEtiqueta,
  onRun,
  onRefresh,
  onClear,
}: {
  t: T;
  count: number;
  uids: string[];
  /** Los marcados, enteros: el correo y la vCard de cada uno. */
  contacts: Contact[];
  mailBase: string;
  calendarBase: string;
  groups: ContactGroup[];
  /** «Crear etiqueta…» con los marcados dentro. */
  onCrearEtiqueta: () => void;
  onRun: (fn: () => Promise<unknown>) => Promise<void>;
  /** Vuelve a traer lista, destacados y etiquetas (tras deshacer, con la barra ya cerrada). */
  onRefresh: () => void;
  onClear: () => void;
}): JSX.Element {
  const toast = useToast();
  const [busy, setBusy] = useState(false);

  async function act(fn: () => Promise<unknown>, okTitle: string): Promise<void> {
    setBusy(true);
    try {
      await onRun(fn);
      toast.notify({ tone: 'success', title: okTitle });
    } catch {
      toast.notify({
        tone: 'danger',
        title: t('common.actionFailed'),
        description: t('common.tryAgainSoon'),
      });
    } finally {
      setBusy(false);
    }
  }

  // A la papelera, con «Deshacer» en el aviso: el lote es donde más fácil se tira de
  // más (un «seleccionar todo» con el filtro equivocado) y la papelera queda lejos.
  async function trash(): Promise<void> {
    const lote = [...uids];
    setBusy(true);
    try {
      // Lo que el servicio dice que tiró, no los marcados: con eso se compara al deshacer.
      let tirados = 0;
      await onRun(async () => {
        ({ trashed: tirados } = await batchTrash(lote));
      });
      avisarPapelera(toast, t, { title: t('batch.trashed', { count }) }, lote, tirados, onRefresh);
    } catch {
      toast.notify({
        tone: 'danger',
        title: t('common.actionFailed'),
        description: t('common.tryAgainSoon'),
      });
    } finally {
      setBusy(false);
    }
  }

  return (
    // `BulkActionBar` de @sytue/ui y no una barra propia: la de aquí era un
    // `role="region"` con cada acción como parada de tabulación suelta —seis para
    // salir de ella con el teclado— y sin forma de soltar la selección con
    // Escape. La compartida es una `Toolbar`: una sola parada, flechas para
    // moverse dentro y Escape para vaciar, que es como ya funcionaba Sytue Mail.
    // El recuento sigue saliendo de una clave con formas de plural: en inglés y
    // alemán el sustantivo no lleva «s» final y el participio no concuerda.
    <BulkActionBar
      count={count}
      countLabel={t('batch.selected', { count })}
      label={t('batch.region')}
      onClear={onClear}
    >
      <div class="flex-1" />
      {/* Lo que se hace CON la selección y no le cambia nada: no espera a `busy`. */}
      <Button
        variant="secondary"
        size="sm"
        onClick={() => enviarCorreoATodos(toast, t, contacts, mailBase)}
      >
        {t('batch.emailAll')}
      </Button>
      <Button
        variant="secondary"
        size="sm"
        onClick={() =>
          downloadVcf(
            t('io.exportFilename'),
            contacts.map((c) => c.vcard),
          )
        }
      >
        {t('batch.exportVcf')}
      </Button>
      {/* Las direcciones, para pegarlas donde haga falta (otra herramienta, un CCO
          largo): «Enviar correo a todos» abre Mail y se queda en las que caben. */}
      <Button variant="secondary" size="sm" onClick={() => void copiarCorreos(toast, t, contacts)}>
        {t('batch.copyEmails')}
      </Button>
      <Button
        variant="secondary"
        size="sm"
        onClick={() => void copiarTelefonos(toast, t, contacts)}
      >
        {t('batch.copyPhones')}
      </Button>
      <Button
        variant="secondary"
        size="sm"
        onClick={() => reunirATodos(toast, t, contacts, calendarBase)}
      >
        {t('batch.meeting')}
      </Button>
      <Button
        variant="secondary"
        size="sm"
        disabled={busy}
        onClick={() => void act(() => batchFavorite(uids, true), t('batch.starred', { count }))}
      >
        {t('batch.star')}
      </Button>
      <Button
        variant="secondary"
        size="sm"
        disabled={busy}
        onClick={() => void act(() => batchFavorite(uids, false), t('batch.unstarred'))}
      >
        {t('batch.unstar')}
      </Button>
      <Dropdown
        label={t('batch.addToLabel')}
        align="end"
        trigger={(props) => (
          <Button
            variant="secondary"
            size="sm"
            disabled={busy}
            trailingIcon={<Icon name="chevronDown" size={14} />}
            {...props}
          >
            {t('batch.addToLabel')}
          </Button>
        )}
      >
        {groups.map((g) => (
          <MenuItem
            key={g.id}
            onClick={() =>
              void act(
                () => batchGroupMembers(g.id, uids, true),
                t('batch.addedTo', { label: g.name }),
              )
            }
          >
            <span class="truncate">{g.name}</span>
          </MenuItem>
        ))}
        {/* Dentro del menú, como en la ficha: también es la primera etiqueta de quien no
            tiene ninguna, y otro botón suelto era una fila más de barra. */}
        <MenuItem onClick={onCrearEtiqueta}>{t('label.createAndAdd')}</MenuItem>
      </Dropdown>
      {groups.length > 0 ? (
        <Dropdown
          label={t('batch.removeFromLabel')}
          align="end"
          trigger={(props) => (
            <Button
              variant="secondary"
              size="sm"
              disabled={busy}
              trailingIcon={<Icon name="chevronDown" size={14} />}
              {...props}
            >
              {t('batch.removeFromLabel')}
            </Button>
          )}
        >
          {groups.map((g) => (
            <MenuItem
              key={g.id}
              onClick={() =>
                void act(
                  () => batchGroupMembers(g.id, uids, false),
                  t('batch.removedFrom', { label: g.name }),
                )
              }
            >
              <span class="truncate">{g.name}</span>
            </MenuItem>
          ))}
        </Dropdown>
      ) : null}
      <Button variant="danger" size="sm" disabled={busy} onClick={() => void trash()}>
        {t('batch.toTrash')}
      </Button>
    </BulkActionBar>
  );
}

/** Esqueleto de carga con el mismo ritmo (avatar 32px + dos líneas) que los ítems reales. */
function ContactListSkeleton(): JSX.Element {
  return (
    <div aria-hidden="true">
      {Array.from({ length: 6 }, (_, i) => (
        <div key={i} class="flex items-center gap-3 px-3 py-2">
          <Skeleton circle width="2rem" height="2rem" />
          <div class="flex min-w-0 flex-1 flex-col gap-1.5 py-0.5">
            <Skeleton width={i % 2 ? '55%' : '70%'} height="0.75rem" />
            <Skeleton width={i % 2 ? '80%' : '65%'} height="0.625rem" />
          </div>
        </div>
      ))}
    </div>
  );
}
