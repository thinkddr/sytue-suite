/**
 * PhotosApp — la línea de tiempo de Sytue Photos.
 *
 * Monta la Sytue Shell (barra superior, conmutador de aplicaciones) y debajo la
 * cuadrícula de fotos agrupada por mes, de la más reciente a la más antigua.
 */
import type { JSX, TargetedKeyboardEvent } from 'preact';
import { useCallback, useEffect, useMemo, useRef, useState } from 'preact/hooks';
import {
  Button,
  DURACION_DESHACER,
  BotonFlotante,
  EmptyState,
  enTandas,
  Icon,
  MenuItem,
  MenuSeparator,
  Modal,
  ShortcutsModal,
  Spinner,
  cx,
  usePrompt,
  useToast,
  marcarConTramo,
  moverFocoEnRejilla,
  useLongPress,
  useUltimo,
  marcarAppLista,
} from '@sytue/ui';
import { formatDateTime, translate, type Locale } from '@sytue/i18n';
import {
  alaPapelera,
  anyadirAlAlbum,
  crearAlbum,
  describirFoto,
  foto as pedirFoto,
  restaurar,
  guardarDescripcion,
  lineaDeTiempo,
  anyosDeLaGaleria,
  type AnyoDeGaleria,
  marcarFavorita,
  terminosRelacionados,
  textoAlternativo,
  urlDeExportacion,
  urlDeZip,
  urlDeFoto,
  type Foto,
} from '../client/photosApi.js';
import { buscarCifradas } from '../client/galeriaCifrada.js';
import {
  FotosCifradas,
  MiniaturaCifrada,
  useAccionesCifradas,
  useDriveCifrado,
  useGaleriaCifrada,
} from './FotosCifradas.js';
import { mezclarLinea, type ElementoLinea } from '../lib/lineaMezclada.js';
import { BarraDeAnyos, haySaltos } from './BarraDeAnyos.js';
import { Recuerdos } from './Recuerdos.js';
import { agrupar } from '../lib/agrupar.js';
import { conPropuestas } from '../lib/etiquetas.js';
import { conReceta, type RecetaCambiada } from '../lib/recetasEnLote.js';
import { AGRUPACIONES, ESCALA, TAMANYOS, useVista, type Vista } from '../lib/vista.js';
import { planDeDescarga, programarDescarga } from '../lib/descargaEnLote.js';
import { descargar } from '../lib/descargar.js';
import { nombreDeZip, planDeZip } from '../lib/descargaZip.js';
import { conFavoritas, planFavoritas, unLoteALaVez } from '../lib/favoritasEnLote.js';
import {
  deshacerTirada,
  reponer,
  tirada,
  tirarSinRepetir,
  type GaleriaViva,
  type Tirada,
} from '../lib/deshacer.js';
import { sinResultados } from '../lib/sinResultados.js';
import { TOPE_DESCRIBIR } from '../lib/respuestaIA.js';
import { posicionVisor } from '../lib/posicionVisor.js';
import { accionDelTeclado, gruposDeAtajos } from '../lib/atajos.js';
import { conBusqueda, ponerConsulta, saltoPedido } from '../lib/busquedaEnUrl.js';
import { enfocarFoto, useVolverALaFoto } from '../lib/enfocarFoto.js';
import { anotarBusqueda, leerTextos, useApunte } from '../lib/personal.js';
import { estiloDeTesela } from '../lib/filas.js';
import { EsqueletoFilas } from './Esqueletos.js';
import { diaDe, RUTA, rutaEnLaGaleria } from '../lib/ruta.js';
import { tituloSugerido } from '../lib/tituloAlbum.js';
import { useT } from '../i18n/index.js';
import {
  avisoDeAnyadidas,
  BarraDeLote,
  MandoDeLote,
  MenuDeAjustes,
  MenuDeAlbumes,
  useAjustesEnLote,
  useAlbumesDeMenu,
} from './Lote.js';
import { useEtiquetasEnLote, useFavoritasEnLote } from './EnLote.js';
import { EstadoDeSubida, useSubida } from './Subida.js';
import { Buscador } from './Buscador.js';
import { Comparar, MAX_COMPARAR } from './Comparar.js';
import { MarcaDeSeleccion } from './MarcaDeSeleccion.js';
import { GrupoDeMenu, Marcable, MenuDeOpciones } from './MenuDeOpciones.js';
import { Visor } from './Visor.js';
import { VisorCifrado } from './VisorCifrado.js';
import { conAvisos, FalloDeCarga, useAvisoDeFallo } from './Fallo.js';
import { textoDeFallo } from '../lib/fallo.js';
import { Cabecera, Marco, PAGINA } from './Marco.js';
import type { SytueUser } from '@sytue/auth';
import { MatrixStorageGate } from '@sytue/shell/vault';

interface Props {
  locale: Locale;
  user: SytueUser;
  hubBaseUrl: string;
  /**
   * La MISMA vista con el filtro de favoritas puesto. No es una pantalla
   * aparte: la búsqueda, la selección múltiple, el visor y la subida son los de
   * siempre, y duplicarlos para enseñar menos fotos sería mantener dos.
   */
  soloFavoritas?: boolean;
}

/**
 * Los avisos de la galería son los toasts de la casa, y la galería vive POR ENCIMA de
 * la Sytue Shell que monta `Marco`: sin un proveedor aquí, `useToast` caería en el que
 * no pinta nada. `conAvisos` pone el proveedor; el de la shell, anidado, se suma a este
 * y no abre otra cola.
 */
export const PhotosApp = conAvisos(function PhotosAppWithGate(props: Props): JSX.Element {
  return (
    <MatrixStorageGate
      actor={props.user.id}
      tenant={props.user.tenant}
      locale={props.locale}
      product="photos"
    >
      <Galeria {...props} />
    </MatrixStorageGate>
  );
});

function Galeria({ locale, user, hubBaseUrl, soloFavoritas = false }: Props): JSX.Element {
  const t = useT(locale);
  const toast = useToast();
  const { preguntar, dialogo: dialogoPreguntar } = usePrompt();
  const [fotos, setFotos] = useState<Foto[]>([]);
  const [cursor, setCursor] = useState<string | undefined>(undefined);
  const [cargando, setCargando] = useState(true);
  // La búsqueda escrita que aún no se ha pedido (espera los 250 ms del temporizador).
  const [pendiente, setPendiente] = useState(false);
  const [fin, setFin] = useState(false);
  // `error` es el aviso ya traducido que va en la línea de `role="alert"`; `fallo`,
  // la página de la línea de tiempo que no llegó. Sin fotos, `fallo` ocupa la
  // pantalla con su salida; con fotos, solo dice qué pasó y deja reintentar.
  const [error, setError] = useState<string | null>(null);
  const [fallo, setFallo] = useState<unknown>(null);
  const avisarFallo = useAvisoDeFallo(locale);
  const centinela = useRef<HTMLDivElement>(null);
  // Por id y no por posición: tirar una o buscar cambia la lista bajo el visor.
  const [abierta, setAbierta] = useState<string | null>(null);
  const [texto, setTexto] = useState('');
  // Términos alternativos con los que Sytue AI amplía una búsqueda que no
  // encuentra nada. Se declaran AQUÍ y no junto a la función que los pide:
  // `cargarMas` los usa, y en JavaScript una constante de bloque no existe
  // antes de su línea.
  const [tambien, setTambien] = useState<string[]>([]);
  /**
   * Los años con fotos (barra de saltar) y adónde se saltó: un año, un mes o un día
   * (`AAAA`, `AAAA-MM`, `AAAA-MM-DD`); vacío es «desde lo último».
   */
  const [anyos, setAnyos] = useState<AnyoDeGaleria[]>([]);
  const [desde, setDesde] = useState('');
  /** Cuenta los saltos: pulsar otra vez el año ya elegido con la galería vacía recarga. */
  const [salto, setSalto] = useState(0);
  const [ampliando, setAmpliando] = useState(false);
  const generacion = useRef(0);
  // El Drive de la bóveda (ADR 0086): a donde van las fotos si el del servidor ya no
  // admite escrituras, y de donde se listan aparte (`FotosCifradas`).
  const cifrado = useDriveCifrado(user.id, user.tenant);
  // Su índice cifrado (ADR 0086): las fotos de ahí entran en la línea de tiempo, en
  // favoritas y en la búsqueda, leídas y escritas solo en el navegador.
  const viva = useGaleriaCifrada(cifrado);
  const accionesCifradas = useAccionesCifradas(viva, locale);
  const [abiertaCifrada, setAbiertaCifrada] = useState<string | null>(null);
  useVolverALaFoto(abierta ?? abiertaCifrada);
  // Un recuerdo se mira con las fotos de SU año, no con la línea de tiempo.
  const [recuerdo, setRecuerdo] = useState<{ fotos: Foto[]; id: string; pase: boolean } | null>(
    null,
  );
  // Lo hecho a cada foto y lo tirado, para las que no están en la línea: los recuerdos
  // llegan aparte y seguían enseñando la foto de antes.
  const [retoques, setRetoques] = useState<Readonly<Record<string, Partial<Foto>>>>({});
  const [tiradas, setTiradas] = useState<ReadonlySet<string>>(new Set());
  const retocar = (id: string, parte: Partial<Foto>) => {
    setFotos((l) => l.map((x) => (x.id === id ? { ...x, ...parte } : x)));
    setRetoques((r) => ({ ...r, [id]: { ...r[id], ...parte } }));
  };
  const alDia = (f: Foto): Foto | null => (tiradas.has(f.id) ? null : { ...f, ...retoques[f.id] });
  const [recientes, cambiarRecientes] = useApunte('busquedas', user.id, leerTextos);
  /** Con Intro o al abrir un resultado: lo que solo se tecleó de paso no es una búsqueda. */
  const apuntarBusqueda = () => {
    if (texto.trim()) cambiarRecientes((antes) => anotarBusqueda(antes, texto));
  };
  const [aviso, setAviso] = useState<string | null>(null);
  // Cómo la mira esta persona: tamaño, agrupación y pase, recordados en este navegador.
  const { vista, cambiar: cambiarVista } = useVista(user.id);
  // Selección múltiple: null = fuera del modo; dentro, los ids marcados, del servidor y
  // cifrados. Las acciones en lote (álbum, papelera) reutilizan las mismas llamadas que
  // el visor hace de una en una: el servicio no tiene un «borrar varios» y no hace
  // falta para unas decenas de fotos.
  const [seleccion, setSeleccion] = useState<Set<string> | null>(null);
  const cancelarDescarga = useRef<(() => void) | null>(null);
  const pararDescarga = useCallback(() => {
    cancelarDescarga.current?.();
    cancelarDescarga.current = null;
  }, []);
  useEffect(() => pararDescarga, [pararDescarga]);
  // El ancla de Mayús + clic: el id de la última marcada SIN Mayús. Va por id y no por
  // posición porque `fotos` cambia en pleno modo selección (quitar una favorita en su
  // vista, deshacer una tirada) y una posición guardada apuntaría a otra foto. Va en
  // una ref porque no pinta nada y cambia en el mismo clic que la selección.
  const ancla = useRef<string | null>(null);
  const ajustes = useAjustesEnLote({
    t,
    locale,
    alCambiar: (cambiadas) => setFotos((l) => l.map((f) => conReceta(f, cambiadas))),
  });
  const salirDeSeleccion = () => {
    pararDescarga();
    ajustes.olvidar();
    setSeleccion(null);
    ancla.current = null;
  };
  /** Lo que salió bien deja de estar marcado; con todo hecho, se sale. */
  const dejarMarcadas = (ids: readonly string[]) => {
    if (ids.length === 0) salirDeSeleccion();
    else setSeleccion(new Set(ids));
  };
  /**
   * Entra en el modo selección; con una foto, ya marcada y de ancla. Es lo que hace
   * mantener pulsada una tesela en el móvil, como en Google Photos: ahí no hay casilla
   * que asome al pasar por encima y buscar «Seleccionar» arriba es un viaje.
   */
  const empezarSeleccion = (id?: string) => {
    const esta = id !== undefined && elementos.some((e) => e.id === id);
    ancla.current = esta ? id : null;
    setSeleccion(esta ? new Set([id]) : new Set());
  };
  const marcarTodas = () => {
    ancla.current = null;
    setSeleccion(new Set(elementos.map((e) => e.id)));
  };
  const deMenu = useAlbumesDeMenu();
  // ---- Teclado (lib/atajos.ts) ----
  //
  // La tabla dice qué hace cada tecla y la hoja de «?» la cuenta. El manejador se
  // registra UNA vez y lee el estado fresco por ref, como en Contacts.
  const [atajosAbiertos, setAtajosAbiertos] = useState(false);
  const [saltando, setSaltando] = useState(false);
  const atajosRef = useRef<(e: KeyboardEvent) => void>(() => undefined);
  atajosRef.current = (e: KeyboardEvent): void => {
    // `accionDelTeclado`: con un menú o un diálogo abiertos, la tecla es SUYA. Sin esto,
    // cerrar «Álbum nuevo» con Escape se llevaba también la selección. El visor es
    // un `<dialog>` nativo sin `role`, que `esAtajoDeApp` no ve: se cuenta aparte,
    // y con él abierto el teclado es de sus atajos.
    if (
      abierta !== null ||
      abiertaCifrada !== null ||
      recuerdo !== null ||
      atajosAbiertos ||
      saltando
    )
      return;
    switch (accionDelTeclado(e)) {
      case 'salirDeSeleccion':
        if (seleccion !== null) salirDeSeleccion();
        return;
      // Marca lo cargado, entrando en la selección si hace falta. Sin fotos, es del navegador.
      case 'marcarTodo':
        if (elementos.length === 0) return;
        e.preventDefault();
        marcarTodas();
        return;
      case 'papelera':
        if (!e.repeat) void tirarSeleccion();
        return;
      case 'favorita':
        if (!e.repeat) void favoritasDeLaSeleccion();
        return;
      // «u» añade fotos: el atajo que pulsa el menú nativo de la app de escritorio.
      case 'subir':
        if (subida.subida !== null) return;
        e.preventDefault();
        subida.elegir();
        return;
      // «/» al buscador. Sin el `preventDefault` la barra se escribiría dentro.
      case 'buscar': {
        const campo = document.getElementById(ID_BUSCADOR) as HTMLInputElement | null;
        if (!campo) return;
        e.preventDefault();
        campo.focus();
        campo.select();
        return;
      }
      // «?» abre la hoja, que es donde se aprenden los demás. Shift incluido: en un
      // teclado español el signo lo pide, y no es un modificador de sistema.
      case 'ayuda':
        e.preventDefault();
        setAtajosAbiertos(true);
        return;
      default:
    }
  };
  useEffect(() => {
    const alPulsar = (e: KeyboardEvent): void => atajosRef.current(e);
    window.addEventListener('keydown', alPulsar);
    return () => window.removeEventListener('keydown', alPulsar);
  }, []);
  /**
   * Marca o desmarca una foto; con Mayús, añade el tramo desde el ancla. El tramo se
   * cuenta sobre `elementos`, que es el orden en que se ven (los meses la parten, no la
   * reordenan), así que cruza meses igual que en Google Photos.
   */
  const alternar = (id: string, mayus: boolean) => {
    const desdeId = ancla.current;
    const r = marcarConTramo(
      seleccion ?? new Set<string>(),
      elementos,
      elementos.findIndex((f) => f.id === id),
      desdeId === null ? -1 : elementos.findIndex((f) => f.id === desdeId),
      mayus,
    );
    ancla.current = elementos[r.ancla]?.id ?? null;
    setSeleccion(r.marcadas);
  };
  /** Lo que la selección le añade a una tesela: marcarla, o mantenerla para empezar. */
  const enSeleccion = (id: string) =>
    seleccion !== null
      ? { seleccionada: seleccion.has(id), onToggle: (mayus: boolean) => alternar(id, mayus) }
      : { onMantener: () => empezarSeleccion(id) };
  /** Marca (o desmarca, si ya estaban todas) las fotos de un grupo. */
  const alternarGrupo = (ids: string[]) =>
    setSeleccion((prev) => {
      const s = new Set(prev);
      const todas = ids.every((id) => s.has(id));
      for (const id of ids) {
        if (todas) s.delete(id);
        else s.add(id);
      }
      return s;
    });
  // Se limita y espacia el lote; el navegador puede bloquear peticiones.
  // Un enlace pulsado no confirma que el archivo se haya guardado.
  const descargarSeleccion = async () => {
    if (!seleccion) return;
    // Las cifradas no entran en el ZIP, que lo arma el servidor: se descifran aquí y se
    // guardan sueltas. Las que no salgan se quedan marcadas.
    let quedan: string[] = [];
    if (cifradasMarcadas.length > 0) {
      setAviso(t('gallery.encrypted.downloading', { count: cifradasMarcadas.length }));
      quedan = await accionesCifradas.descargar(cifradasMarcadas);
      setAviso(null);
      dejarMarcadas([...marcadas.map((f) => f.id), ...quedan]);
      if (marcadas.length === 0) return;
    }
    const delServidor = new Set(marcadas.map((f) => f.id));
    // Varias fotos van en UN ZIP con los originales: una sola descarga, sin goteo
    // ni el tope de 25. Una sola sigue siendo la foto suelta, que no pide abrir nada.
    if (delServidor.size > 1) {
      const zip = planDeZip([...delServidor], fotos);
      if (zip.ficheros.length > 0) {
        pararDescarga();
        try {
          descargar(urlDeZip(zip.ficheros, nombreDeZip(t('gallery.zipName'), new Date())));
        } catch (e) {
          avisarFallo(e);
          return;
        }
        dejarMarcadas(quedan);
        setAviso(
          zip.fuera > 0
            ? `${t('gallery.downloadingZip', { count: zip.ficheros.length })} · ${t('gallery.downloadCapped', { count: zip.fuera })}`
            : t('gallery.downloadingZip', { count: zip.ficheros.length }),
        );
        return;
      }
    }
    const plan = planDeDescarga([...delServidor]);
    if (plan.ahora.length === 0) return;
    pararDescarga();
    let iniciadas = 0;
    const iniciar = (id: string) => {
      try {
        descargar(urlDeExportacion(id, 'jpeg'));
      } catch (e) {
        avisarFallo(e);
        return;
      }
      iniciadas++;
      // Solo sale de la selección cuando se pide: cancelar el goteo conserva
      // las pendientes y otro lote no vuelve a pedir las mismas primeras fotos.
      setSeleccion((prev) => {
        if (prev === null || !prev.has(id)) return prev;
        const pendientes = new Set(prev);
        pendientes.delete(id);
        return pendientes;
      });
      setAviso(
        plan.fuera > 0
          ? `${t('gallery.downloading', { count: iniciadas })} · ${t('gallery.downloadCapped', { count: plan.fuera })}`
          : t('gallery.downloading', { count: iniciadas }),
      );
    };
    // La primera petición conserva el gesto de la persona. Las demás quedan
    // registradas para cancelarlas al reemplazar el lote, salir o desmontar.
    cancelarDescarga.current = programarDescarga(plan.ahora, iniciar, {
      programar: (accion, espera) => window.setTimeout(accion, espera),
      cancelar: (id) => window.clearTimeout(id),
    });
  };
  /**
   * Marcar favorita cambia la lista AL VOLVER la llamada, no antes: en la vista
   * de favoritas, desmarcar saca la foto de la lista, y hacerlo optimista la
   * haría desaparecer para reaparecer si la llamada falla.
   */
  const cambiarFavorita = async (f: Foto, valor: boolean) => {
    if (soloFavoritas && !valor) {
      // Aquí quitar el corazón se lleva la foto: con el «Deshacer» de las tandas, y el visor
      // sigue por la siguiente.
      const sigue = vecinaDe(f.id);
      const no = await favoritas.cambiar([f.id], false);
      if (no.length > 0)
        toast.notify({ tone: 'danger', title: t('gallery.favoriteFailed', { count: 1 }) });
      else setAbierta((a) => (a === f.id ? sigue : a));
      return;
    }
    try {
      await marcarFavorita(f.id, valor);
      retocar(f.id, { favorite: valor });
    } catch (e) {
      avisarFallo(e);
    }
  };
  /** La que se enseña al irse esta: la siguiente o, si era la última, la anterior. */
  const vecinaDe = (id: string): string | null => {
    const i = fotos.findIndex((f) => f.id === id);
    return (fotos[i + 1] ?? fotos[i - 1])?.id ?? null;
  };

  /** Las que salieron de Favoritas, con el sitio que tenían, por si se deshace. */
  const sacadas = useRef(new Map<string, Tirada<Foto>>());
  const fotosVivas = useUltimo(fotos);
  /** Pone el corazón en la lista, con las que el servicio aceptó. */
  const aplicarFavorita = (ids: readonly string[], valor: boolean) => {
    const hechas = new Set(ids);
    if (soloFavoritas && !valor) {
      const tanda = tirada(fotosVivas.current, hechas, generacion.current);
      for (const id of ids) sacadas.current.set(id, tanda);
    } else if (soloFavoritas) {
      const tandas = new Set(ids.flatMap((id) => sacadas.current.get(id) ?? []));
      setFotos((l) =>
        [...tandas]
          // Con otra búsqueda en pantalla, la lista ya no es la de donde salieron.
          .filter((x) => x.generacion === generacion.current)
          .reduce(
            (v, x) =>
              reponer(
                v,
                x.fotos.filter((f) => hechas.has(f.id)),
                x.orden,
              ),
            l,
          ),
      );
    }
    setFotos((l) => conFavoritas(l, hechas, valor, soloFavoritas));
    setRetoques((r) => ({
      ...r,
      ...Object.fromEntries(ids.map((id) => [id, { ...r[id], favorite: valor }])),
    }));
  };
  /** Del servidor y cifradas a la vez: cada una se cambia donde vive. */
  const favoritas = useFavoritasEnLote(t, async (ids, valor) => {
    const suyas = new Set(ids);
    const cifradas = (viva.indice?.fotos ?? []).filter((f) => suyas.delete(f.id));
    const { hechos, fallidos } = await enTandas([...suyas], (id) => marcarFavorita(id, valor));
    const noCifradas = cifradas.length > 0 ? await accionesCifradas.favorita(cifradas, valor) : [];
    aplicarFavorita(hechos, valor);
    return [...fallidos, ...noCifradas];
  });

  /**
   * El corazón de la barra de selección: marca lo que falte o, si todas lo son ya,
   * las quita. Una llamada por foto que cambia (el servicio no tiene lote), a la
   * vez como la papelera, y la lista cambia con las que volvieron bien.
   */
  const favoritasEnVuelo = useRef(false);
  const favoritasDeLaSeleccion = () =>
    unLoteALaVez(favoritasEnVuelo, async () => {
      if (!seleccion || seleccion.size === 0) return;
      const { valor, ids } = planFavoritas(elementos.map(conCorazon), seleccion);
      const no = await favoritas.cambiar(ids, valor);
      dejarMarcadas(no);
      if (no.length > 0) setError(t('gallery.favoriteFailed', { count: no.length }));
    });

  const etiquetas = useEtiquetasEnLote({
    t,
    locale,
    preguntar,
    alCambiar: (cambiadas) => {
      for (const { id, ...parte } of cambiadas) retocar(id, parte);
    },
  });

  /** Álbum nuevo con lo marcado: se crea y se le añaden las fotos de una vez. */
  const albumDeLaSeleccion = async () => {
    if (marcadas.length === 0) return;
    const titulo = await preguntar({
      titulo: t('gallery.newAlbumTitle'),
      mensaje: t('gallery.newAlbumPrompt', { count: marcadas.length }),
      confirmLabel: t('gallery.newAlbumCreate'),
      // Propuesto con lo que Sytue AI vio en esas fotos, y editable: llega
      // escrito en el campo, no puesto por detrás. Si no hay nada claro viene
      // vacío, que es como estaba antes.
      valor: tituloSugerido(marcadas),
    });
    if (titulo === null || titulo.trim() === '') return;
    try {
      const album = await crearAlbum(titulo.trim());
      await anyadirAlAlbum(
        album.id,
        marcadas.map((f) => f.id),
      );
      // La lista de álbumes cacheada se queda vieja: se tira para que la próxima
      // vez que se abra el selector traiga el nuevo.
      deMenu.olvidar();
      toast.notify(avisoDeAnyadidas(t, marcadas.length, album));
      dejarMarcadas(cifradasMarcadas.map((f) => f.id));
    } catch (e) {
      avisarFallo(e);
    }
  };
  const anyadirSeleccionA = async (albumId: string) => {
    const al = deMenu.albumes?.find((a) => a.id === albumId);
    if (!al || marcadas.length === 0) return;
    try {
      await anyadirAlAlbum(
        al.id,
        marcadas.map((f) => f.id),
      );
      toast.notify(avisoDeAnyadidas(t, marcadas.length, al));
      // Una foto cifrada no cabe en un álbum del servidor: se queda marcada, para llevarla
      // a uno cifrado.
      dejarMarcadas(cifradasMarcadas.map((f) => f.id));
    } catch (e) {
      // En un álbum de otra persona lo añadido se copia a su Drive: si no cabe, el
      // aviso lo dice (507 → `sharedAlbum.quotaFull`, en `textoDeFallo`).
      avisarFallo(e);
    }
  };
  /** Un recuerdo, a un álbum: se propone su fecha, que es lo que tienen en común. */
  const albumDelRecuerdo = async (suyas: Foto[]) => {
    const titulo = await preguntar({
      titulo: t('gallery.newAlbumTitle'),
      mensaje: t('gallery.newAlbumPrompt', { count: suyas.length }),
      confirmLabel: t('gallery.newAlbumCreate'),
      valor: suyas[0]
        ? formatDateTime(locale, suyas[0].takenAt, { dateStyle: 'long', timeZone: 'UTC' })
        : '',
    });
    if (!titulo?.trim()) return;
    try {
      const album = await crearAlbum(titulo.trim());
      await anyadirAlAlbum(
        album.id,
        suyas.map((f) => f.id),
      );
      deMenu.olvidar();
      toast.notify(avisoDeAnyadidas(t, suyas.length, album));
    } catch (e) {
      avisarFallo(e);
    }
  };
  /** Las cifradas marcadas, a un álbum cifrado: el elegido o uno nuevo. */
  const cifradasAlAlbum = async (elegido?: { id: string; titulo: string }) => {
    const album = elegido ?? (await accionesCifradas.crearAlbum());
    if (!album) return;
    const no = await accionesCifradas.album(cifradasMarcadas, album.id, true);
    const hechas = cifradasMarcadas.length - no.length;
    if (hechas > 0)
      toast.notify({
        tone: 'success',
        title: t('gallery.addedToAlbum', { count: hechas, title: album.titulo }),
      });
    dejarMarcadas([...marcadas.map((f) => f.id), ...no]);
  };
  const [describiendoLote, setDescribiendoLote] = useState<{
    hechas: number;
    total: number;
  } | null>(null);
  const pararLote = useRef(false);

  /**
   * Describir lo marcado con Sytue AI.
   *
   * DE UNA EN UNA Y EN SERIE, no en paralelo. Cada foto es una llamada de
   * visión: cincuenta a la vez se llevan por delante el límite del servicio de
   * IA y gastan el presupuesto de golpe, además de dejar sin asistente al resto
   * de la suite mientras dura.
   *
   * LAS QUE YA TIENEN DESCRIPCIÓN SE SALTAN. Volver a describirlas costaría lo
   * mismo que la primera vez para acabar con un texto parecido, y quien pulsa
   * esto sobre un álbum entero no está pidiendo pagar dos veces.
   *
   * Se puede parar a mitad: lo descrito hasta ahí ya está guardado, porque cada
   * foto se guarda en cuanto vuelve y no al final.
   */
  const describirSeleccion = async () => {
    if (!seleccion || describiendoLote) return;
    const pendientes = fotos.filter((f) => seleccion.has(f.id) && !f.description?.trim());
    if (pendientes.length === 0) {
      setAviso(t('gallery.describeNothing'));
      return;
    }
    const lote = pendientes.slice(0, TOPE_DESCRIBIR);
    pararLote.current = false;
    setDescribiendoLote({ hechas: 0, total: lote.length });
    let hechas = 0;
    for (const f of lote) {
      if (pararLote.current) break;
      try {
        const { description, tags } = await describirFoto(f.id);
        // Sumadas a las que tenga: las puestas a mano no se pierden por describirla.
        const todas = conPropuestas((await pedirFoto(f.id)).tags ?? [], tags);
        await guardarDescripcion(f.id, description, todas);
        retocar(f.id, { description, tags: todas });
        hechas++;
      } catch (e) {
        // Una foto que falla no para el lote: lo que se pidió fue describir el
        // álbum, no describirlo entero o nada.
        setError(
          String(e).includes('ai_not_configured')
            ? t('viewer.describeUnavailable')
            : t('viewer.describeFailed'),
        );
      }
      setDescribiendoLote({ hechas, total: lote.length });
    }
    setDescribiendoLote(null);
    // El progreso va en línea mientras dura; lo acabado, en el toast.
    toast.notify({
      tone: 'success',
      title: t('gallery.described', { count: hechas }),
      ...(pendientes.length > TOPE_DESCRIBIR
        ? { description: t('gallery.describeCapped', { count: TOPE_DESCRIBIR }) }
        : {}),
    });
  };

  /**
   * Lo que el «Deshacer» mira al pulsarlo, no lo de cuando se tiró: en sus 10 s se
   * puede buscar otra cosa o salir de la galería, y entonces la lista ya no es esa.
   */
  const galeriaViva = useRef<GaleriaViva>({ montada: true, generacion: 0 });
  useEffect(() => {
    const viva = galeriaViva.current;
    viva.montada = true;
    return () => {
      viva.montada = false;
    };
  }, []);
  // Las búsquedas suben `generacion` fuera del render: se lee en cada pulsación.
  const vistaAhora = () => {
    galeriaViva.current.generacion = generacion.current;
    return galeriaViva;
  };

  /**
   * Saca de la galería lo que el servicio aceptó y lo dice en un toast de 10 s con
   * «Deshacer». NO se pregunta antes: ir a la papelera es reversible (design §5.4), y
   * el botón deshace ESTA tanda —se la lleva en su cierre—, no la última que se tiró.
   */
  const avisarTirada = (hechas: ReadonlySet<string>, deFuera: readonly Foto[] = []) => {
    if (hechas.size === 0) return;
    const enLinea = tirada(fotos, hechas, generacion.current);
    // Las de un recuerdo pueden no estar cargadas en la línea: también se devuelven.
    const estan = new Set(enLinea.fotos.map((f) => f.id));
    const sueltas = deFuera.filter((f) => hechas.has(f.id) && !estan.has(f.id));
    const tanda = { ...enLinea, fotos: [...enLinea.fotos, ...sueltas] };
    setFotos((l) => l.filter((f) => !hechas.has(f.id)));
    setTiradas((s) => new Set([...s, ...hechas]));
    toast.notify({
      tone: 'success',
      title: t('gallery.trashed', { count: hechas.size }),
      description: t('gallery.trashedStays', { count: hechas.size }),
      duration: DURACION_DESHACER,
      action: { label: t('gallery.undo'), onClick: () => void deshacer(tanda) },
    });
  };
  const deshacer = async (tanda: Tirada<Foto>) => {
    const enLinea = new Set(tanda.orden);
    const { devueltas, fallidas } = await deshacerTirada(
      tanda,
      async (id) => {
        await restaurar(id);
        setTiradas((s) => new Set([...s].filter((x) => x !== id)));
      },
      vistaAhora(),
      // Una que no estaba en la línea vuelve a su recuerdo, no al final de la galería.
      (c) => setFotos((l) => c(l).filter((f) => enLinea.has(f.id) || l.includes(f))),
    );
    if (fallidas > 0)
      toast.notify({ tone: 'danger', title: t('gallery.restoreFailed', { count: fallidas }) });
    else if (devueltas > 0)
      toast.notify({ tone: 'success', title: t('gallery.restored', { count: devueltas }) });
  };

  // Sin la pregunta de antes nada frena un segundo toque mientras la primera llamada
  // sigue en vuelo: se manda cada foto una sola vez.
  const tirandoYa = useRef(new Set<string>());
  const aLaPapeleraUnaVez = (ids: readonly string[]) =>
    tirarSinRepetir(ids, alaPapelera, tirandoYa.current);

  /** Desde el visor, una: se sigue mirando la siguiente. */
  const tirarUna = (f: Foto, sigue: string | null, mirar: (otra: string | null) => void) =>
    aLaPapeleraUnaVez([f.id]).then(({ nuevas, hechas, fallo: f1 }) => {
      if (nuevas.length === 0) return;
      if (f1) {
        avisarFallo(f1.reason);
        return;
      }
      mirar(sigue);
      avisarTirada(hechas, [f]);
    });

  const tirarSeleccion = async () => {
    if (!seleccion || seleccion.size === 0) return;
    // Las cifradas primero, porque preguntan: diciendo que no, no se tira ninguna.
    let noCifradas: string[] = [];
    if (cifradasMarcadas.length > 0) {
      const r = await accionesCifradas.tirar(cifradasMarcadas);
      if (r === null) return;
      noCifradas = r;
    }
    const { nuevas: ids, hechas } = await aLaPapeleraUnaVez(marcadas.map((f) => f.id));
    if (ids.length === 0 && marcadas.length > 0) return;
    dejarMarcadas([...ids.filter((id) => !hechas.has(id)), ...noCifradas]);
    avisarTirada(hechas);
    if (hechas.size < ids.length)
      setError(t('gallery.trashFailed', { count: ids.length - hechas.size }));
  };
  /** Lo que solo entiende el servidor deja fuera las cifradas, y se dice. */
  const avisarCifradasFuera = () => {
    if (cifradasMarcadas.length > 0)
      toast.notify({
        tone: 'info',
        title: t('gallery.encryptedSkipped', { count: cifradasMarcadas.length }),
      });
  };
  const [comparando, setComparando] = useState<Foto[] | null>(null);
  const subida = useSubida({
    t,
    locale,
    boveda: cifrado,
    quieta: abierta !== null || abiertaCifrada !== null || recuerdo !== null,
    avisar: setAviso,
    alSubir: async () => {
      // La línea de tiempo se vuelve a pedir desde el principio: las fotos nuevas
      // caen donde les toque por fecha, no arriba por haber llegado las últimas.
      generacion.current++;
      // En la fecha a la que se había saltado: subir no tiene por qué mover la vista.
      const inicio = texto.trim() ? undefined : desde;
      const pagina = await lineaDeTiempo(undefined, 100, texto, soloFavoritas, [], inicio);
      setFotos(pagina.items);
      setCursor(pagina.nextCursor);
      setFin(!pagina.nextCursor);
      setAbierta(null);
      // Las fotos subidas pueden ser de un año que la barra aún no tenía.
      anyosDeLaGaleria(soloFavoritas)
        .then(setAnyos)
        .catch(() => {});
      return false;
    },
  });
  /**
   * «Añadir fotos» es LA acción principal de la galería: el «+» flotante, abajo a la
   * derecha y en todos los anchos, como «Redactar» en Mail (producto, 2026-11-25). Era
   * el botón relleno de la barra, y en el teléfono solo su icono.
   */
  const flotante = (
    <BotonFlotante
      label={t('gallery.add')}
      disabled={subida.subida !== null}
      onClick={subida.elegir}
    />
  );
  /**
   * En la galería VACÍA va además con su rótulo en el estado vacío: ahí es la única cosa
   * que se puede hacer, y un «+» suelto no dice qué añade.
   */
  const botonAnyadir = (
    <Button
      variant="primary"
      leadingIcon={<Icon name="plus" />}
      disabled={subida.subida !== null}
      onClick={subida.elegir}
    >
      {t('gallery.add')}
    </Button>
  );
  const estadoSubida = <EstadoDeSubida t={t} subida={subida} aviso={aviso} />;

  /**
   * El agrupado por mes se calcula UNA vez por lista y no en cada render.
   *
   * Sin esto, marcar una foto —que solo cambia un `Set`— recorría las miles de
   * la línea de tiempo para volver a partirlas en meses y a formatear cada
   * rótulo. En una galería grande eso se siente al pulsar, que es justo donde
   * no se puede notar nada.
   */
  const cifradas = useMemo(() => {
    const todas = viva.indice?.fotos ?? [];
    const suyas = soloFavoritas ? todas.filter((f) => f.entrada.favorita) : todas;
    return texto.trim()
      ? buscarCifradas(suyas, texto, (iso) =>
          formatDateTime(locale, new Date(iso), {
            month: 'long',
            year: 'numeric',
            timeZone: 'UTC',
          }),
        )
      : suyas;
  }, [viva.indice, soloFavoritas, texto, locale]);
  const elementos = useMemo(
    () => mezclarLinea(fotos, cifradas, { fin, desde, busqueda: texto.trim() !== '' }),
    [fotos, cifradas, fin, desde, texto],
  );
  // Lo marcado, por clase: unas se cambian en el servidor y otras solo en la bóveda.
  const marcadas = useMemo(
    () => (seleccion ? fotos.filter((f) => seleccion.has(f.id)) : []),
    [fotos, seleccion],
  );
  const cifradasALaVista = useMemo(
    () => elementos.flatMap((e) => (e.tipo === 'cifrada' ? [e.foto] : [])),
    [elementos],
  );
  const cifradasMarcadas = useMemo(
    () => (seleccion ? cifradasALaVista.filter((f) => seleccion.has(f.id)) : []),
    [cifradasALaVista, seleccion],
  );
  const { pedir: pedirMiniaturas } = viva;
  useEffect(() => pedirMiniaturas(cifradasALaVista), [pedirMiniaturas, cifradasALaVista]);
  const grupos = useMemo(
    () => agrupar(elementos, locale, vista.agrupar),
    [elementos, locale, vista.agrupar],
  );
  /** La posición de cada foto en la lista, para abrir el visor sin recorrerla. */
  const posiciones = useMemo(() => new Map(fotos.map((f, i) => [f.id, i])), [fotos]);

  /** De qué línea es la página que se está pidiendo: la misma no se pide dos veces. */
  const enVuelo = useRef<number | null>(null);
  /** Pide la página siguiente y devuelve las suyas. */
  const cargarMas = useCallback(async (): Promise<Foto[]> => {
    setPendiente(false);
    const gen = generacion.current;
    if (fin || enVuelo.current === gen) return [];
    enVuelo.current = gen;
    setCargando(true);
    try {
      // Sin cursor y con una fecha elegida, la primera página empieza en ella.
      const inicio = texto.trim() ? undefined : desde;
      const pagina = await lineaDeTiempo(cursor, 100, texto, soloFavoritas, tambien, inicio);
      // Si la búsqueda cambió mientras llegaba esta página, es de otra línea.
      if (gen !== generacion.current) return [];
      // La búsqueda, a la barra de direcciones: recargar o volver del editor no la pierde.
      if (cursor === undefined) ponerConsulta(conBusqueda(window.location.search, texto));
      setFotos((previas) => [...previas, ...pagina.items]);
      setCursor(pagina.nextCursor);
      if (!pagina.nextCursor) setFin(true);
      setError(null);
      setFallo(null);
      return pagina.items;
    } catch (e) {
      if (gen !== generacion.current) return [];
      setFallo(e);
      setError(textoDeFallo(locale, e));
      return [];
    } finally {
      // Si no es suya la que está en vuelo, hay otra línea cargando: la acaba ella.
      if (enVuelo.current === gen) {
        enVuelo.current = null;
        setCargando(false);
      }
    }
  }, [cursor, fin, texto, soloFavoritas, tambien, desde, locale]);
  const reintentar = () => {
    setFallo(null);
    setError(null);
    void cargarMas();
  };

  useEffect(() => {
    void cargarMas();
    // Solo la primera página: las siguientes las pide el centinela.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  // `sytue:app-ready`: la primera página de la línea de tiempo ya está pintada (o su
  // fallo). Lo que se presupuesta en vez del LCP y lo que espera la bóveda.
  useEffect(() => {
    if (!cargando) marcarAppLista();
  }, [cargando]);

  // La barra de años se pide aparte y sin bloquear la galería: si falla, la
  // galería sigue y simplemente no hay barra.
  useEffect(() => {
    anyosDeLaGaleria(soloFavoritas)
      .then(setAnyos)
      .catch(() => setAnyos([]));
  }, [soloFavoritas]);

  /**
   * Saltar a un año, un mes o un día: la línea empieza de nuevo, vacía y sin cursor, y
   * su primera página la sitúa `desde=` en la foto más reciente de esa fecha. Al seguir
   * bajando se entra en las anteriores con la paginación de siempre.
   */
  const saltarA = (nuevo: string) => {
    if (nuevo === desde && fotos.length > 0) return;
    generacion.current++;
    setPendiente(true);
    // Cargando YA, como al montar: la lista vacía deja el centinela a la vista y el
    // observador, que se vuelve a enlazar con el nuevo `cargarMas`, pediría la misma
    // primera página que el efecto de abajo, y la galería saldría duplicada.
    setCargando(true);
    setDesde(nuevo);
    setSalto((n) => n + 1);
    setFotos([]);
    setCursor(undefined);
    setFin(false);
    setAbierta(null);
    window.scrollTo({ top: 0 });
  };
  useEffect(() => {
    // Por el contador y no por la fecha: elegir la misma con la galería vacía no
    // cambia `desde`, y la marca de cargando se quedaría puesta para siempre.
    if (salto === 0) return;
    void cargarMas();
    // Solo tras un salto: `cargarMas` se recrea con cada cursor.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [salto]);

  /**
   * «Ver en la galería»: la línea en el día de la foto, y en cuanto aparece, a la vista y
   * con el foco. Un día de boda no cabe en una página: se cargan hasta cinco más, y si
   * tampoco está, se queda en la fecha.
   */
  const porEncontrar = useRef<{ id: string; paginas: number } | null>(null);
  /** El salto ya pide la página: el temporizador de la búsqueda no la pide otra vez. */
  const sinTemporizador = useRef(false);
  const verEnGaleria = (f: { id: string; takenAt: string }) => {
    if (soloFavoritas) {
      window.location.href = rutaEnLaGaleria(f);
      return;
    }
    porEncontrar.current = { id: f.id, paginas: 5 };
    setRecuerdo(null);
    setAbierta(null);
    setAbiertaCifrada(null);
    setAviso(null);
    if (texto !== '' || tambien.length > 0) sinTemporizador.current = true;
    setTexto('');
    setTambien((l) => (l.length > 0 ? [] : l));
    ponerConsulta(conBusqueda(window.location.search, ''));
    saltarA(diaDe(f.takenAt));
  };
  useEffect(() => {
    const busca = porEncontrar.current;
    if (!busca || cargando || pendiente || abierta !== null || recuerdo !== null) return;
    if (enfocarFoto(busca.id)) {
      porEncontrar.current = null;
      return;
    }
    if (!fin && busca.paginas > 0 && fallo === null) {
      busca.paginas--;
      void cargarMas();
      return;
    }
    // La bóveda abre a su ritmo: una cifrada puede llegar después que la línea entera.
    if (!cifrado.enBoveda || viva.indice !== null || viva.fallo) porEncontrar.current = null;
  }, [
    elementos,
    cargando,
    pendiente,
    abierta,
    recuerdo,
    fin,
    fallo,
    cargarMas,
    cifrado.enBoveda,
    viva.indice,
    viva.fallo,
  ]);

  /**
   * Ampliar la búsqueda con Sytue AI.
   *
   * SOLO A PETICIÓN, y solo se ofrece cuando la búsqueda literal no encuentra
   * nada. Ampliar siempre gastaría una llamada por búsqueda para no mejorar las
   * que ya funcionan, y quien busca «playa» y ve sus fotos de la playa no está
   * pidiendo nada más.
   *
   * Esto NO es buscar por significado de verdad: eso pediría vectorizar lo
   * escrito con el mismo modelo que vectorizó las fotos. Es preguntarle al
   * modelo de texto de qué otras formas se dice, y buscar también esas.
   */
  const ampliarBusqueda = async () => {
    if (ampliando || !texto.trim()) return;
    setAmpliando(true);
    try {
      const terminos = await terminosRelacionados(texto);
      if (terminos.length === 0) {
        setAviso(t('gallery.searchWiderNone'));
        return;
      }
      generacion.current++;
      setPendiente(true);
      setTambien(terminos);
      setFotos([]);
      setCursor(undefined);
      setFin(false);
      setAviso(t('gallery.searchWiderWith', { terms: terminos.join(', ') }));
    } catch {
      setAviso(t('gallery.searchWiderNone'));
    } finally {
      setAmpliando(false);
    }
  };

  /** Al cambiar la búsqueda se empieza otra línea: vacía, sin cursor y sin fin. */
  const buscar = (nuevo: string) => {
    generacion.current++;
    // Escribir otra cosa descarta lo ampliado: los alternativos eran de la
    // consulta anterior y arrastrarlos daría resultados que nadie pidió.
    setTambien([]);
    setAviso(null);
    // Buscar es en toda la galería: la fecha a la que se saltó deja de valer.
    if (nuevo.trim()) setDesde('');
    // Al borrarla sale ya de la barra de direcciones; al escribirla entra con sus aciertos.
    else ponerConsulta(conBusqueda(window.location.search, ''));
    porEncontrar.current = null;
    // Solo si cambia: con el mismo texto el efecto del temporizador no corre y la
    // marca se quedaría puesta.
    if (nuevo !== texto) setPendiente(true);
    setTexto(nuevo);
    setFotos([]);
    setCursor(undefined);
    setFin(false);
    setAbierta(null);
  };
  // `?q=`: una etiqueta pulsada en un álbum o en las parecidas trae aquí a buscarla. En un
  // efecto y no al crear el estado, que en el servidor no conoce la barra de direcciones.
  // `?desde=&foto=`: «Ver en la galería» desde otra página; se quita de la barra al leerlo.
  useEffect(() => {
    const salto = saltoPedido(window.location.search);
    if (salto) {
      ponerConsulta(salto.resto);
      porEncontrar.current = salto.foto ? { id: salto.foto, paginas: 5 } : null;
      saltarA(salto.desde);
      return;
    }
    const q = new URLSearchParams(window.location.search).get('q');
    if (q?.trim()) buscar(q);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);
  const primeraBusqueda = useRef(true);
  useEffect(() => {
    if (primeraBusqueda.current) {
      primeraBusqueda.current = false;
      return;
    }
    if (sinTemporizador.current) {
      sinTemporizador.current = false;
      return;
    }
    const id = setTimeout(() => void cargarMas(), 250);
    return () => clearTimeout(id);
    // Solo cuando cambia el texto o lo que amplía; `cargarMas` se recrea con
    // cada cursor.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [texto, tambien]);

  /**
   * Carga infinita con IntersectionObserver y no con un listener de scroll: el
   * observador no corre en cada píxel desplazado, así que no compite con el
   * hilo que está pintando las imágenes que acaban de entrar.
   *
   * `rootMargin` generoso a propósito: pedir la página siguiente cuando el
   * centinela ya se ve deja un hueco en blanco mientras llega. Se pide una
   * pantalla antes.
   */
  useEffect(() => {
    const nodo = centinela.current;
    // Con un fallo el centinela se queda quieto: volvería a pedir la misma página
    // cada vez que acabase la anterior, en bucle. La salida es «Reintentar».
    if (!nodo || fin || fallo !== null) return;
    const obs = new IntersectionObserver(
      (entradas) => {
        if (entradas[0]?.isIntersecting && !cargando) void cargarMas();
      },
      { rootMargin: '800px' },
    );
    obs.observe(nodo);
    return () => obs.disconnect();
  }, [cargarMas, cargando, fin, fallo]);

  const titulo = t(soloFavoritas ? 'nav.favorites' : 'nav.photos');
  if (!cargando && !pendiente && elementos.length === 0 && !error && !texto) {
    return (
      <Marco
        user={user}
        hubBaseUrl={hubBaseUrl}
        locale={locale}
        title={titulo}
        activa={soloFavoritas ? 'favorites' : 'photos'}
        cabecera={<Cabecera titulo={titulo} />}
        flotante={flotante}
      >
        <div class={cx(PAGINA, 'flex h-full flex-col')} {...subida.zona}>
          {subida.selector}
          {estadoSubida}
          <FotosCifradas locale={locale} persona={user.id} cifrado={cifrado} viva={viva} />
          <EmptyState
            class="h-full"
            title={t(soloFavoritas ? 'favorites.empty.title' : 'gallery.empty.title')}
            description={t(
              soloFavoritas ? 'favorites.empty.description' : 'gallery.empty.description',
            )}
            spot="emptyPhotos"
            // En Favoritas no se añade nada: se marcan las que ya hay, y están en Fotos.
            action={
              soloFavoritas ? (
                <Button variant="primary" href={RUTA} leadingIcon={<Icon name="image" />}>
                  {t('favorites.browse')}
                </Button>
              ) : (
                botonAnyadir
              )
            }
          />
        </div>
      </Marco>
    );
  }

  const posicion = abierta === null ? -1 : (posiciones.get(abierta) ?? -1);
  const mirada = fotos[posicion];
  const delRecuerdo = (recuerdo?.fotos ?? []).flatMap((f) => alDia(f) ?? []);
  const enElRecuerdo = delRecuerdo.findIndex((f) => f.id === recuerdo?.id);
  const irEnElRecuerdo = (i: number) => {
    const f = delRecuerdo[i];
    if (f) setRecuerdo((x) => x && { ...x, id: f.id });
  };
  const retocarReceta = (f: Foto, c: RecetaCambiada) => {
    const { huella, width, height } = conReceta(f, [c]);
    retocar(f.id, { ...(huella ? { huella } : {}), width, height });
  };

  return (
    <Marco
      user={user}
      hubBaseUrl={hubBaseUrl}
      locale={locale}
      title={titulo}
      activa={soloFavoritas ? 'favorites' : 'photos'}
      cabecera={
        <Cabecera
          titulo={titulo}
          acciones={
            <>
              {/* Se saltó a una fecha: la vuelta a lo último, a mano. */}
              {desde !== '' && !texto.trim() ? (
                <Button
                  variant="secondary"
                  size="sm"
                  leadingIcon={<Icon name="undo" />}
                  onClick={() => saltarA('')}
                >
                  {t('gallery.latest')}
                </Button>
              ) : null}
              <Buscador
                t={t}
                id={ID_BUSCADOR}
                texto={texto}
                recientes={recientes}
                alBuscar={buscar}
                alConfirmar={apuntarBusqueda}
                alBorrarRecientes={() => cambiarRecientes(() => [])}
              />
              <OpcionesDeGaleria
                t={t}
                vista={vista}
                onCambiar={cambiarVista}
                alSeleccionar={
                  elementos.length > 0 && seleccion === null ? () => empezarSeleccion() : null
                }
                // Solo mirando la línea entera: con una búsqueda o una selección en
                // marcha, saltar de año descolocaría lo que se está haciendo.
                alSaltar={
                  haySaltos(anyos) && !texto.trim() && seleccion === null
                    ? () => setSaltando(true)
                    : null
                }
                // Solo con una búsqueda hecha Y con aciertos: es el punto donde la
                // búsqueda literal se queda corta —solo saca lo que alguien escribió— y
                // esos aciertos sirven de punto de partida para llegar a las que nadie
                // describió. Sin resultados no hay de dónde partir.
                parecidas={
                  texto.trim() && fotos.length > 0 && seleccion === null
                    ? `${RUTA}similar?ids=${encodeURIComponent(
                        fotos
                          .slice(0, 12)
                          .map((f) => f.id)
                          .join(','),
                      )}`
                    : null
                }
                alVerAtajos={() => setAtajosAbiertos(true)}
              />
            </>
          }
        />
      }
      flotante={flotante}
    >
      <div class={cx(PAGINA, 'max-sm:px-2')} {...subida.zona}>
        {subida.selector}
        {seleccion !== null ? (
          <BarraDeLote
            t={t}
            locale={locale}
            cuantas={seleccion.size}
            bytes={
              marcadas.reduce((n, f) => n + f.sizeBytes, 0) +
              cifradasMarcadas.reduce((n, f) => n + f.bytes, 0)
            }
            todas={elementos.length > 0 && elementos.every((e) => seleccion.has(e.id))}
            parcial={!fin}
            alSalir={salirDeSeleccion}
            alElegirTodas={marcarTodas}
            alInvertir={() =>
              setSeleccion(new Set(elementos.flatMap((e) => (seleccion.has(e.id) ? [] : [e.id]))))
            }
            quitar={{
              icono: 'trash',
              rotulo: t('viewer.delete'),
              alPulsar: () => void tirarSeleccion(),
            }}
            mas={
              <>
                <MenuSeparator />
                <MenuDeAjustes
                  t={t}
                  ajustes={ajustes}
                  marcadas={marcadas}
                  alAcabar={(fallidas) => {
                    avisarCifradasFuera();
                    dejarMarcadas(fallidas);
                  }}
                />
                <MenuItem
                  icon={<Icon name="dosPaginas" size={16} />}
                  disabled={marcadas.length < 2 || marcadas.length > MAX_COMPARAR}
                  onClick={() => setComparando(marcadas)}
                >
                  {t('gallery.compare')}
                </MenuItem>
                <MenuItem
                  icon={<Icon name="tag" size={16} />}
                  disabled={marcadas.length === 0 || etiquetas.ocupado}
                  onClick={() => {
                    void etiquetas.etiquetar(marcadas).then((no) => {
                      if (no === null) return;
                      avisarCifradasFuera();
                      dejarMarcadas(no);
                    });
                  }}
                >
                  {t('gallery.tagSelected')}
                </MenuItem>
                <MenuSeparator />
                <MenuItem
                  icon={<Icon name="text" size={16} />}
                  disabled={marcadas.length === 0 || describiendoLote !== null}
                  onClick={() => {
                    avisarCifradasFuera();
                    void describirSeleccion();
                  }}
                >
                  {t('gallery.describeSelected')}
                </MenuItem>
                {/* El mismo icono que «Fotos parecidas» en el visor: es la misma pregunta. */}
                <MenuItem
                  icon={<Icon name="image" size={16} />}
                  disabled={marcadas.length === 0}
                  onClick={() => {
                    window.location.href = `${RUTA}similar?ids=${encodeURIComponent(
                      marcadas
                        .slice(0, 12)
                        .map((f) => f.id)
                        .join(','),
                    )}`;
                  }}
                >
                  {t('gallery.moreLikeThese')}
                </MenuItem>
              </>
            }
          >
            <MenuDeAlbumes
              t={t}
              locale={locale}
              rotulo={t('albums.addTo')}
              disabled={seleccion.size === 0}
              alAbrir={deMenu.cargar}
              secciones={[
                ...(marcadas.length > 0
                  ? [
                      {
                        clave: 'servidor',
                        estado: deMenu.estado,
                        nuevo: {
                          rotulo: t('gallery.newAlbum'),
                          alElegir: () => void albumDeLaSeleccion(),
                        },
                        albumes: (deMenu.albumes ?? []).map((a) => ({
                          id: a.id,
                          titulo: a.compartidoPor ? `${a.title} · ${a.compartidoPor}` : a.title,
                        })),
                        alElegir: (id: string) => void anyadirSeleccionA(id),
                      },
                    ]
                  : []),
                ...(cifradasMarcadas.length > 0
                  ? [
                      {
                        clave: 'cifrados',
                        icono: 'lock' as const,
                        nuevo: {
                          rotulo: t('gallery.encrypted.newAlbum'),
                          alElegir: () => void cifradasAlAlbum(),
                        },
                        albumes: viva.indice?.albumes ?? [],
                        alElegir: (id: string) =>
                          void cifradasAlAlbum(viva.indice?.albumes.find((a) => a.id === id)),
                      },
                    ]
                  : []),
              ]}
            />
            {/* Dice lo que hará, como el corazón de una foto: si todas lo son ya,
                quitarlas (y el corazón va lleno); si falta alguna, marcarlas. */}
            {(() => {
              const quitar =
                seleccion.size > 0 && !planFavoritas(elementos.map(conCorazon), seleccion).valor;
              return (
                <MandoDeLote
                  icono={<Icon name="corazon" {...(quitar ? { fill: 'currentColor' } : {})} />}
                  rotulo={t(quitar ? 'gallery.unfavorite' : 'gallery.favorite')}
                  disabled={seleccion.size === 0}
                  loading={favoritas.ocupado}
                  onClick={() => void favoritasDeLaSeleccion()}
                />
              );
            })()}
            <MandoDeLote
              icono={<Icon name="download" />}
              rotulo={t('gallery.downloadSelected')}
              disabled={seleccion.size === 0}
              onClick={() => void descargarSeleccion()}
            />
            {/* Describir se empieza en «Más acciones», pero parar tiene que estar a mano
                MIENTRAS corre: gasta dinero por foto, y quien se arrepiente a la décima no
                debería tener que cerrar la pestaña. */}
            {describiendoLote ? (
              <MandoDeLote
                icono={<Icon name="text" />}
                rotulo={t('gallery.describeStop')}
                onClick={() => {
                  pararLote.current = true;
                }}
              >
                {t('gallery.describing', {
                  done: describiendoLote.hechas,
                  total: describiendoLote.total,
                })}
                {' · '}
                {t('gallery.describeStop')}
              </MandoDeLote>
            ) : null}
          </BarraDeLote>
        ) : null}
        {estadoSubida}
        {fallo !== null && fotos.length === 0 ? (
          <FalloDeCarga locale={locale} fallo={fallo} alReintentar={reintentar} class="mb-6" />
        ) : error ? (
          <p class="text-danger-text mb-4 flex flex-wrap items-center gap-2 text-sm" role="alert">
            {error}
            {fallo !== null ? (
              <Button variant="secondary" size="sm" onClick={reintentar}>
                {translate(locale, 'action.retry')}
              </Button>
            ) : null}
          </p>
        ) : null}

        {/* El Drive de la bóveda: abrirlo, por qué no abre y lo que no incluye a sus
            fotos (que van en la línea de tiempo, entre las demás). */}
        <FotosCifradas locale={locale} persona={user.id} cifrado={cifrado} viva={viva} />
        {/* Solo en la galería de todas y sin búsqueda: un recuerdo entre los
            resultados de «playa» no es un recuerdo, es ruido. */}
        {!soloFavoritas && !texto.trim() ? (
          <Recuerdos
            locale={locale}
            alDia={alDia}
            onAbrir={(suyas, i, pase) => {
              const f = suyas[i];
              if (f) setRecuerdo({ fotos: suyas, id: f.id, pase });
            }}
            onGuardar={(suyas) => void albumDelRecuerdo(suyas)}
          />
        ) : null}

        {/* Una búsqueda sin aciertos es un estado vacío, no una galería en blanco:
            dice qué se buscó y ofrece salir de ahí. «Borrar búsqueda» devuelve el foco
            al buscador, que es donde se va a escribir otra cosa. Ampliar solo se
            ofrece aquí: hacerlo siempre gastaría una llamada por búsqueda sin
            mejorar las que ya funcionan. */}
        {(() => {
          const vacio = sinResultados({
            texto,
            cargando,
            pendiente,
            fotos: elementos.length,
            error: error !== null,
            tambien: tambien.length,
          });
          if (!vacio) return null;
          return (
            <EmptyState
              class="mb-6"
              spot="emptySearch"
              title={t('gallery.noResults.title', { query: vacio.consulta })}
              description={t(
                vacio.ampliar ? 'gallery.searchWiderHint' : 'gallery.noResults.description',
              )}
              action={
                <div class="flex flex-wrap items-center justify-center gap-2">
                  <Button
                    variant="secondary"
                    size="sm"
                    leadingIcon={<Icon name="close" />}
                    onClick={() => {
                      buscar('');
                      document.getElementById(ID_BUSCADOR)?.focus();
                    }}
                  >
                    {t('gallery.clearSearch')}
                  </Button>
                  {vacio.ampliar ? (
                    <Button
                      variant="ghost"
                      size="sm"
                      leadingIcon={<Icon name="search" />}
                      disabled={ampliando}
                      onClick={() => void ampliarBusqueda()}
                    >
                      {t('gallery.searchWider')}
                    </Button>
                  ) : null}
                </div>
              }
            />
          );
        })()}

        {/* La PRIMERA carga (o la de otra búsqueda, que empieza la línea vacía): el
            esqueleto con un mes y sus filas, al mismo alto de fila. La rueda del pie
            queda para las páginas siguientes, cuando ya hay fotos encima. También
            mientras se escribe (`pendiente`): la línea se vacía al teclear y la página
            no se pide hasta 250 ms después; sin esto la galería se quedaba en blanco
            ese rato y el esqueleto parpadeaba con cada tecla. */}
        {(cargando || pendiente) && elementos.length === 0 ? (
          <section class="mb-8">
            <EsqueletoFilas mes cuantas={18} />
          </section>
        ) : null}

        {/* Un solo oyente para todos los meses: las flechas pasan de uno a otro. */}
        {/* oxlint-disable-next-line jsx-a11y/no-static-element-interactions -- las teselas son los botones y las paradas de Tab; el contenedor solo recoge sus flechas */}
        <div onKeyDown={alTeclearEnGaleria}>
          {grupos.map((grupo, n) => (
            <section key={grupo.clave} class="mb-8">
              {/* `sticky`: el mes se queda arriba mientras se recorre, que es lo que
              permite saber dónde estás en una galería de miles. Opaca y del color
              de la hoja: pegada tapa las fotos, y suelta no pinta una banda (con
              `bg-bg`, donde la hoja no es el lienzo —el traslúcido con el cromo de
              color—, sale una franja de otro gris). En Carril no hay hoja que pinte y
              el fondo es el lienzo: `bg-bg`, como `ui.FondoHoja`. */}
              <h2
                class={cx(
                  // `flex-wrap`: seleccionando, en un teléfono, el mes, el recuento y
                  // «Seleccionar el mes» no caben en una línea y encogían los tres a la
                  // vez, cada uno partido en dos renglones. Ahí el recuento baja entero
                  // a su renglón y el botón se queda arriba, al final (ver más abajo).
                  'text-text bg-bg sticky z-10 flex flex-wrap items-center gap-x-3 gap-y-0.5 py-2 text-sm font-semibold',
                  'sytue-photos-month-header',
                  // Bajo la barra de selección cuando está: si no, el mes se escondía detrás.
                  // Su alto: 12 de relleno, 2 de borde y los 32 de un mando —44 con el dedo—.
                  seleccion !== null ? 'top-[2.875rem] pointer-coarse:top-[3.625rem]' : 'top-0',
                )}
              >
                <span class="whitespace-nowrap">{grupo.titulo}</span>
                {(() => {
                  const aproximadas = grupo.fotos.filter((e) =>
                    e.tipo === 'servidor' ? !e.foto.takenAtFromExif : !e.foto.entrada.exif,
                  ).length;
                  const recuentos = [
                    // El último grupo puede seguir en la página que falta: contarlo a medias
                    // sería decir un número falso.
                    ...(fin || n < grupos.length - 1
                      ? [t('gallery.photoCount', { count: grupo.fotos.length })]
                      : []),
                    ...(aproximadas > 0 ? [t('gallery.approxCount', { count: aproximadas })] : []),
                  ];
                  return recuentos.length > 0 ? (
                    <span
                      class={cx(
                        'text-text-muted text-xs font-normal',
                        seleccion !== null && 'max-sm:order-last max-sm:basis-full',
                      )}
                    >
                      {recuentos.join(' · ')}
                    </span>
                  ) : null;
                })()}
                {seleccion !== null ? (
                  <BotonDelGrupo
                    ids={grupo.fotos.map((e) => e.id)}
                    porMes={vista.agrupar === 'mes'}
                    seleccion={seleccion}
                    onToggle={alternarGrupo}
                    t={t}
                  />
                ) : null}
              </h2>
              {/* Filas justificadas (`.filas`, en styles/app.css): cada foto con su
                proporción, y la fila crece con la pantalla. */}
              <ul class="filas" style={{ '--fila-escala': ESCALA[vista.tamanyo] }}>
                {grupo.fotos.map((e) =>
                  e.tipo === 'cifrada' ? (
                    <MiniaturaCifrada
                      key={`cifrada-${e.id}`}
                      foto={e.foto}
                      url={viva.url(e.foto)}
                      locale={locale}
                      onOpen={() => {
                        apuntarBusqueda();
                        setAbiertaCifrada(e.id);
                      }}
                      onFavorite={() =>
                        void accionesCifradas.favorita([e.foto], !e.foto.entrada.favorita)
                      }
                      {...enSeleccion(e.id)}
                    />
                  ) : (
                    <Miniatura
                      key={e.id}
                      foto={e.foto}
                      t={t}
                      onOpen={() => {
                        apuntarBusqueda();
                        setAbierta(e.id);
                      }}
                      onFavorite={() => void cambiarFavorita(e.foto, !e.foto.favorite)}
                      {...enSeleccion(e.id)}
                    />
                  ),
                )}
              </ul>
            </section>
          ))}
        </div>

        <div ref={centinela} class="flex h-16 items-center justify-center">
          {cargando && fotos.length > 0 ? <Spinner /> : null}
        </div>

        {dialogoPreguntar}
        {accionesCifradas.dialogo}

        {comparando ? (
          <Comparar
            t={t}
            locale={locale}
            fotos={comparando}
            alCerrar={() => setComparando(null)}
            alQuedarse={(_, sobran) => {
              setComparando(null);
              void aLaPapeleraUnaVez(sobran.map((f) => f.id)).then(({ hechas, fallo: f }) => {
                if (f) avisarFallo(f.reason);
                salirDeSeleccion();
                avisarTirada(hechas);
              });
            }}
          />
        ) : null}

        {abiertaCifrada !== null ? (
          <VisorCifrado
            locale={locale}
            persona={user.id}
            viva={viva}
            acciones={accionesCifradas}
            fotos={cifradasALaVista}
            inicial={abiertaCifrada}
            alPasar={setAbiertaCifrada}
            onVerEnGaleria={texto.trim() ? verEnGaleria : undefined}
            alCerrar={() => setAbiertaCifrada(null)}
          />
        ) : null}

        <Modal
          open={saltando}
          size="sm"
          title={t('gallery.jumpToDate')}
          onClose={() => setSaltando(false)}
        >
          <BarraDeAnyos
            t={t}
            locale={locale}
            anyos={anyos}
            activo={desde}
            onElegir={(cuando) => {
              saltarA(cuando);
              // Con el año solo se sigue: falta elegir el mes, si se quiere.
              if (cuando.length !== 4) setSaltando(false);
            }}
          />
        </Modal>

        <ShortcutsModal
          open={atajosAbiertos}
          title={t('shortcuts.title')}
          groups={gruposDeAtajos(t, 'galeria')}
          onClose={() => setAtajosAbiertos(false)}
        />

        {mirada ? (
          <Visor
            foto={mirada}
            persona={user.id}
            onBuscar={buscar}
            onReceta={(c) => retocarReceta(mirada, c)}
            onFavorite={(f, v) => void cambiarFavorita(f, v)}
            onDescribe={(f, description, tags) => retocar(f.id, { description, tags })}
            t={t}
            locale={locale}
            onClose={() => setAbierta(null)}
            onDelete={(f) =>
              void tirarUna(f, vecinaDe(f.id), (otra) => setAbierta((a) => (a === f.id ? otra : a)))
            }
            onVerEnGaleria={texto.trim() ? verEnGaleria : undefined}
            vecinas={[fotos[posicion - 1], fotos[posicion + 1]]}
            posicion={posicionVisor(posicion, fotos.length, !fin)}
            onIr={(i) => setAbierta(fotos[i]?.id ?? null)}
            onPrev={posicion > 0 ? () => setAbierta(fotos[posicion - 1]!.id) : undefined}
            onNext={
              posicion < fotos.length - 1
                ? () => setAbierta(fotos[posicion + 1]!.id)
                : !fin
                  ? () =>
                      void cargarMas().then(([primera]) => {
                        if (primera) setAbierta(primera.id);
                      })
                  : undefined
            }
          />
        ) : null}

        {recuerdo && delRecuerdo[enElRecuerdo] ? (
          <Visor
            foto={delRecuerdo[enElRecuerdo]}
            persona={user.id}
            paseInicial={recuerdo.pase}
            onBuscar={(etiqueta) => {
              setRecuerdo(null);
              buscar(etiqueta);
            }}
            onReceta={(c) => retocarReceta(delRecuerdo[enElRecuerdo]!, c)}
            onFavorite={(f, v) => void cambiarFavorita(f, v)}
            onDescribe={(f, description, tags) => retocar(f.id, { description, tags })}
            t={t}
            locale={locale}
            onClose={() => setRecuerdo(null)}
            onDelete={(f) => {
              const otra = delRecuerdo[enElRecuerdo + 1] ?? delRecuerdo[enElRecuerdo - 1];
              void tirarUna(f, otra?.id ?? null, (id) =>
                setRecuerdo((x) => (x && id ? { ...x, id: x.id === f.id ? id : x.id } : null)),
              );
            }}
            onVerEnGaleria={verEnGaleria}
            vecinas={[delRecuerdo[enElRecuerdo - 1], delRecuerdo[enElRecuerdo + 1]]}
            posicion={posicionVisor(enElRecuerdo, delRecuerdo.length)}
            onIr={irEnElRecuerdo}
            onPrev={enElRecuerdo > 0 ? () => irEnElRecuerdo(enElRecuerdo - 1) : undefined}
            onNext={
              enElRecuerdo < delRecuerdo.length - 1
                ? () => irEnElRecuerdo(enElRecuerdo + 1)
                : undefined
            }
          />
        ) : null}
      </div>
    </Marco>
  );
}

/** De un elemento de la línea, lo que mira el corazón de la barra. */
const conCorazon = (e: ElementoLinea<Foto>): { id: string; favorite: boolean } => ({
  id: e.id,
  favorite: e.tipo === 'servidor' ? e.foto.favorite : e.foto.entrada.favorita,
});

/**
 * Lo que lleva el menú de la galería: elegir varias, saltar a una fecha, cómo se ven las
 * fotos y los atajos. Eran tres botones y una fila de años encima de las fotos.
 */
function OpcionesDeGaleria({
  t,
  vista,
  onCambiar,
  alSeleccionar,
  alSaltar,
  parecidas,
  alVerAtajos,
}: {
  t: ReturnType<typeof useT>;
  vista: Vista;
  onCambiar: (parte: Partial<Vista>) => void;
  /** `null`: ahora no hay nada que elegir. */
  alSeleccionar: (() => void) | null;
  /** `null`: no hay adónde saltar. */
  alSaltar: (() => void) | null;
  /** Adónde lleva «Y las que se parecen» de lo buscado; `null`, no toca. */
  parecidas: string | null;
  alVerAtajos: () => void;
}): JSX.Element {
  return (
    <MenuDeOpciones rotulo={t('gallery.options')}>
      {alSeleccionar ? (
        <MenuItem icon={<Icon name="check" size={16} />} onClick={alSeleccionar}>
          {t('gallery.select')}
        </MenuItem>
      ) : null}
      {alSaltar ? (
        <MenuItem icon={<Icon name="calendar" size={16} />} onClick={alSaltar}>
          {t('gallery.jumpToDate')}
        </MenuItem>
      ) : null}
      {parecidas ? (
        <MenuItem icon={<Icon name="image" size={16} />} href={parecidas}>
          {t('gallery.likeTheseResults')}
        </MenuItem>
      ) : null}
      {alSeleccionar || alSaltar || parecidas ? <MenuSeparator /> : null}
      <GrupoDeMenu rotulo={t('gallery.tileSize')}>
        {TAMANYOS.map((x) => (
          <Marcable key={x} puesta={vista.tamanyo === x} onClick={() => onCambiar({ tamanyo: x })}>
            {t(`gallery.tile_${x}`)}
          </Marcable>
        ))}
      </GrupoDeMenu>
      <MenuSeparator />
      <GrupoDeMenu rotulo={t('gallery.groupBy')}>
        {AGRUPACIONES.map((x) => (
          <Marcable key={x} puesta={vista.agrupar === x} onClick={() => onCambiar({ agrupar: x })}>
            {t(`gallery.group_${x}`)}
          </Marcable>
        ))}
      </GrupoDeMenu>
      <MenuSeparator />
      <MenuItem icon={<Icon name="teclado" size={16} />} onClick={alVerAtajos}>
        {t('shortcuts.title')}
      </MenuItem>
    </MenuDeOpciones>
  );
}
/** El buscador de la galería: «Borrar búsqueda» le devuelve el foco. */
const ID_BUSCADOR = 'photos-busqueda';

/** El mando de «marcar el mes entero» (o el día, o el año), que también dice si ya lo está. */
function BotonDelGrupo({
  ids,
  porMes,
  seleccion,
  onToggle,
  t,
}: {
  ids: string[];
  porMes: boolean;
  seleccion: Set<string>;
  onToggle: (ids: string[]) => void;
  t: ReturnType<typeof useT>;
}): JSX.Element {
  const todas = ids.every((id) => seleccion.has(id));
  const rotulo = porMes
    ? todas
      ? 'gallery.unselectMonth'
      : 'gallery.selectMonth'
    : todas
      ? 'gallery.unselectGroup'
      : 'gallery.selectGroup';
  return (
    // El `Button` de la casa, en su talla de cromo denso. El `<h2>` va en versalitas
    // y el botón las heredaría: se le quitan.
    <Button
      variant="ghost"
      size="xs"
      aria-pressed={todas}
      // `max-sm:ml-auto`: en el teléfono va al final de la línea del mes. Con el dedo,
      // sus 44 se comen el `py-2` de la cabecera, que va pegada arriba, y no la agrandan.
      class="tracking-normal whitespace-nowrap normal-case max-sm:ml-auto pointer-coarse:relative pointer-coarse:-my-2"
      onClick={() => onToggle(ids)}
    >
      {t(rotulo)}
    </Button>
  );
}

/**
 * Lo que va SOBRE UNA FOTO en una tesela: negro al 60 % con la tinta en blanco.
 *
 * Son literales y no tokens de rol a propósito. Un token cambia con el tema y lo
 * de debajo no: una foto es blanca o negra en los tres. Sobre el peor caso —una
 * foto blanca— el disco queda en gris 102 y el blanco a 5,7:1. Con el 30 % y el
 * 40 % que había, el corazón medía 2,1:1 y 2,9:1 ahí, por debajo del 3:1 que pide
 * WCAG 1.4.11 para un icono. Es el mismo par que el tono `media` de `IconButton`,
 * que es el de las flechas del visor.
 */
const SOBRE_FOTO = 'bg-black/60 text-white';

/**
 * El `onKeyDown` de una galería de filas justificadas: las flechas van de foto en foto
 * por su sitio en pantalla (cada fila tiene las suyas, así que no hay «columnas» que
 * contar), Inicio y Fin a la primera y a la última. Sirve igual para un `<ul class="filas">`
 * que para un contenedor con varios meses.
 */
export function alTeclearEnGaleria(e: TargetedKeyboardEvent<HTMLElement>): void {
  moverFocoEnRejilla(e, [...e.currentTarget.querySelectorAll<HTMLElement>('[data-foto-tesela]')]);
}

/**
 * Una tesela de las filas justificadas (`.filas`, en styles/app.css).
 *
 * EL HUECO SE RESERVA ANTES DE QUE LLEGUE LA IMAGEN. Sin eso, cada miniatura que
 * carga empuja a las de abajo y la galería da saltos mientras se desplaza: es el
 * defecto más visible de una galería y el más fácil de evitar. Lo reserva la
 * proporción de la foto, que viene del servidor con ella (`estiloDeTesela`).
 *
 * CON SU PROPORCIÓN, y no cuadrada. Fue cuadrada porque en una REJILLA la
 * proporción real dejaba filas de alturas distintas, con una banda en blanco bajo
 * las fotos más bajas. En filas justificadas ese problema no existe —en una fila
 * todas miden lo mismo de alto— y lo que se gana es la foto entera: medido con una
 * biblioteca de proporciones corrientes, el cuadrado enseñaba el 70 % de cada foto.
 * `object-cover` se queda para las únicas que se acotan, las extremas.
 *
 * EL RECORTE VA EN EL BOTÓN, NO EN EL `<li>`. Con `overflow-hidden` en el `<li>`,
 * el aro de foco del botón —una sombra por fuera— se recortaba entero: se podía
 * recorrer la galería con el tabulador sin ver por dónde se iba. El aro lleva
 * hueco (`-inset`) para que se distinga del anillo de una foto marcada, que es
 * del mismo azul.
 *
 * `loading="lazy"` y `decoding="async"`: en una galería de miles, decodificar en
 * el hilo principal lo bloquea justo cuando se está desplazando.
 */
export function Miniatura({
  foto,
  t,
  onOpen,
  seleccionada,
  onToggle,
  onMantener,
  onFavorite,
  fija,
}: {
  foto: Foto;
  t: ReturnType<typeof useT>;
  onOpen: () => void;
  /** Se ve, pero no se puede marcar: por qué («ya está en el álbum»). */
  fija?: string;
  /**
   * En modo selección la tesela marca y desmarca en vez de abrir; `mayus` dice si el
   * clic llevaba Mayús, que marca el tramo desde la anterior.
   */
  seleccionada?: boolean;
  onToggle?: (mayus: boolean) => void;
  /** Mantener pulsada la tesela (táctil) entra en el modo selección con ella marcada. */
  onMantener?: (() => void) | undefined;
  /** Marcar favorita sin abrir la foto; sin él, la tesela solo la enseña. */
  onFavorite?: (() => void) | undefined;
}): JSX.Element {
  const seleccionando = onToggle !== undefined;
  const mantener = useLongPress<undefined>(seleccionando ? undefined : onMantener);
  return (
    <li
      style={estiloDeTesela(foto)}
      class={cx('group bg-bg-subtle relative rounded-sm', seleccionada && 'ring-primary ring-2')}
    >
      <button
        type="button"
        // `aria-disabled` y no `disabled`: se llega con el teclado y se oye por qué.
        aria-disabled={fija ? 'true' : undefined}
        onClick={(e) => {
          if (fija) return;
          if (onToggle) onToggle(e.shiftKey);
          else onOpen();
        }}
        // Mayús + clic, sin más, también extiende la selección de TEXTO del navegador
        // por los títulos de los meses que hay en medio; aquí la tecla es de las fotos.
        onMouseDown={(e) => {
          if (seleccionando && e.shiftKey) e.preventDefault();
        }}
        onPointerDown={(e) => mantener.iniciar(e, undefined)}
        onClickCapture={mantener.onClickCapture}
        onContextMenuCapture={mantener.onContextMenuCapture}
        {...(seleccionando ? {} : { 'aria-haspopup': 'dialog' as const })}
        data-foto-tesela={foto.id}
        // Al llegar con las flechas, que la cabecera pegajosa del mes (y la barra de
        // selección, si está) no tape la foto enfocada.
        class="sytue-focus-ring-inset block h-full w-full scroll-mt-24 overflow-hidden rounded-sm"
        title={
          fija ?? (foto.description?.trim() ? `${foto.name} — ${foto.description}` : foto.name)
        }
        aria-label={
          fija
            ? `${foto.name} — ${fija}`
            : seleccionando
              ? t('gallery.selectTile', { name: foto.name })
              : t('gallery.open', { name: foto.name })
        }
        {...(seleccionando ? { 'aria-pressed': seleccionada === true } : {})}
      >
        <img
          src={urlDeFoto(foto, 'miniatura')}
          alt={textoAlternativo(foto)}
          width={foto.width}
          height={foto.height}
          loading="lazy"
          decoding="async"
          class={cx(
            'h-full w-full object-cover transition-[opacity,transform] duration-150 group-hover:scale-[1.02]',
            seleccionada && 'opacity-70 group-hover:scale-100',
            fija && 'opacity-40 group-hover:scale-100',
          )}
        />
      </button>
      {seleccionando ? (
        <MarcaDeSeleccion puesta={seleccionada === true || fija !== undefined} />
      ) : null}
      {/* Con ratón, la casilla de elegir asoma al pasar: «Seleccionar» está en el menú, y
          empezar por la foto que se quiere es lo que se hace casi siempre. Fuera del
          tabulador: con el teclado están Ctrl+A y el menú, y una parada más por foto
          haría la galería el doble de larga. */}
      {onMantener && !seleccionando ? (
        <button
          type="button"
          tabIndex={-1}
          onClick={onMantener}
          aria-label={t('gallery.selectTile', { name: foto.name })}
          class="absolute top-0 left-0 size-9 opacity-0 group-hover:opacity-100 pointer-coarse:hidden"
        >
          <MarcaDeSeleccion puesta={false} />
        </button>
      ) : null}
      {/* El corazón se ve SIEMPRE si está marcada y solo al pasar por encima si
          no: en una galería, un mando en cada tesela es ruido, pero saber cuáles
          son favoritas de un vistazo es justo lo que se busca.
          CON EL DEDO, SOLO EL DE LAS FAVORITAS (`pointer-coarse:hidden` en las
          demás): ahí no hay «pasar por encima», y un corazón hueco en cada tesela
          era ruido y le robaba el toque a la foto (invisible, peor: se pulsaba sin
          verse). Marcar una favorita con el dedo va por el visor o la barra de
          selección, como en las apps nativas (`apps/fyne/apps/photos`).
          EL OBJETIVO MIDE 32, NO 44. El fondo que se ve mide 24; el botón le suma
          4 px de aire por cada lado y va pegado a la esquina. Con 44 no cabe: en
          un teléfono de 390 la fila más baja mide 98, el centro de la foto queda
          a 49 del borde y un objetivo de 44 llegaría a 5 px de él —quien toca la
          foto para abrirla la marcaría—; en uno de 320 la fila mide 79 y lo
          pisaría. Con 32 quedan 17 y 7 px de margen. */}
      {onFavorite && !seleccionando ? (
        <button
          type="button"
          onClick={onFavorite}
          aria-label={t(foto.favorite ? 'gallery.unfavorite' : 'gallery.favorite')}
          aria-pressed={foto.favorite}
          class={cx(
            'group/corazon sytue-focus-ring rounded-control absolute bottom-0 left-0 p-1',
            !foto.favorite &&
              'opacity-0 group-hover:opacity-100 focus-visible:opacity-100 pointer-coarse:hidden',
          )}
        >
          <span
            class={cx(
              'rounded-control block p-1 transition-colors duration-150 group-hover/corazon:bg-black/75 group-active/corazon:bg-black/85',
              SOBRE_FOTO,
            )}
          >
            <Icon name="corazon" size={16} {...(foto.favorite ? { fill: 'currentColor' } : {})} />
          </span>
        </button>
      ) : null}
      {!foto.takenAtFromExif ? (
        // La foto está colocada por su fecha de SUBIDA. Decirlo evita que una
        // descarga vieja parezca de hoy sin explicación.
        // Solo al pasar o enfocar: en una galería subida desde el móvil TODAS las
        // fotos la llevaban y una marca en cada tesela deja de decir nada. El dato
        // sigue a la vista en la cabecera del mes (cuántas van por fecha de subida).
        // `bg-surface-raised`, que es opaca en los tres temas: `bg-surface/80` es
        // casi transparente en el traslúcido y la marca se perdía sobre la foto.
        <span
          class="bg-surface-raised text-text-subtle pointer-events-none absolute right-1 bottom-1 rounded px-1 text-[10px] opacity-0 transition-opacity group-focus-within:opacity-100 group-hover:opacity-100"
          title={t('gallery.noExifDate')}
        >
          ~
        </span>
      ) : null}
    </li>
  );
}
