/**
 * Un álbum: su cuadrícula (las mismas teselas que la galería), el visor con los
 * mandos de «usar como portada» y «quitar del álbum», la selección para hacer lo mismo
 * con varias, añadir fotos desde aquí, el pase, renombrarlo, compartirlo con
 * personas de la organización o por enlace, y borrarlo con el diálogo de la casa:
 * las fotos se quedan, así que no es destructivo de verdad.
 */
import type { JSX } from 'preact';
import { useEffect, useMemo, useRef, useState } from 'preact/hooks';
import {
  BotonFlotante,
  Button,
  CopyField,
  DURACION_DESHACER,
  EmptyState,
  enTandas,
  Icon,
  IconButton,
  Input,
  marcarAppLista,
  marcarConTramo,
  MenuItem,
  MenuSeparator,
  useConfirm,
  cx,
  usePrompt,
  useToast,
  withBase,
} from '@sytue/ui';
import { translate, type Locale } from '@sytue/i18n';
import { CompartirConPersonas } from '@sytue/shell';
import {
  alaPapelera,
  album as pedirAlbum,
  anyadirAlAlbum,
  borrarAlbum,
  compartirAlbum,
  dejarDeCompartirAlbum,
  enlaceDelAlbum,
  fotosDelAlbum,
  marcarFavorita,
  ponerPortada,
  quitarDelAlbum,
  renombrarAlbum,
  restaurar,
  urlDeZip,
  type Album,
  type Foto,
} from '../client/photosApi.js';
import { useT } from '../i18n/index.js';
import { accionDelTeclado } from '../lib/atajos.js';
import { apuntarAlbumBorrado } from '../lib/albumBorrado.js';
import { ponerConsulta } from '../lib/busquedaEnUrl.js';
import { enfocarFoto, useVolverALaFoto } from '../lib/enfocarFoto.js';
import { conFavoritas, planFavoritas } from '../lib/favoritasEnLote.js';
import {
  buscarEnAlbum,
  conOrden,
  leerOrdenesDeFotos,
  ordenarFotos,
  ORDENES_FOTOS,
  type OrdenFotos,
} from '../lib/ordenFotos.js';
import { useApunte } from '../lib/personal.js';
import { conReceta, type RecetaCambiada } from '../lib/recetasEnLote.js';
import { posicionVisor } from '../lib/posicionVisor.js';
import { ESCALA, useVista } from '../lib/vista.js';
import { esPortada, mandoPortada, tituloRenombrado } from '../lib/edicionAlbum.js';
import { RUTA, rutaEnLaGaleria } from '../lib/ruta.js';
import { CAMPO_TACTIL } from '../lib/tactil.js';
import { conAvisos, FalloDeCarga, useAvisoDeFallo } from './Fallo.js';
import { textoDeFallo } from '../lib/fallo.js';
import { Cabecera, Marco, PAGINA } from './Marco.js';
import { GrupoDeMenu, Marcable, MenuDeOpciones } from './MenuDeOpciones.js';
import type { SytueUser } from '@sytue/auth';
import { AnyadirAlAlbum } from './AnyadirAlAlbum.js';
import {
  BarraDeLote,
  MandoDeLote,
  MenuDeAjustes,
  MenuDeAlbumes,
  useAjustesEnLote,
  useAlbumesDeMenu,
} from './Lote.js';
import { Comparar, MAX_COMPARAR } from './Comparar.js';
import { conDescritas, useEtiquetasEnLote, useFavoritasEnLote } from './EnLote.js';
import { ROTULO_ORDEN, SinAciertos } from './HerramientasDeAlbum.js';
import { EstadoDeSubida, useSubida } from './Subida.js';
import { alTeclearEnGaleria, Miniatura } from './PhotosApp.js';
import { Visor } from './Visor.js';
import { descargar } from '../lib/descargar.js';
import { nombreDeZip, planDeZip, prefijoDeAlbum } from '../lib/descargaZip.js';
import { EsqueletoFilas } from './Esqueletos.js';

export const AlbumView = conAvisos(VistaDeAlbum);

function VistaDeAlbum({
  locale,
  id,
  user,
  hubBaseUrl,
}: {
  locale: Locale;
  id: string;
  user: SytueUser;
  hubBaseUrl: string;
}): JSX.Element {
  const { confirmar, dialogo: dialogoConfirmar } = useConfirm();
  const { preguntar, dialogo: dialogoPreguntar } = usePrompt();
  const t = useT(locale);
  const [al, setAl] = useState<Album | null>(null);
  const [fotos, setFotos] = useState<Foto[] | null>(null);
  // Por id y no por posición: el orden y la búsqueda cambian la lista bajo el visor.
  const [abierta, setAbierta] = useState<string | null>(null);
  useVolverALaFoto(abierta);
  // La vuelta del editor trae la foto que se editó: a la vista, y fuera de la barra.
  useEffect(() => {
    if (!fotos) return;
    const consulta = new URLSearchParams(window.location.search);
    const editada = consulta.get('foto');
    if (!editada) return;
    consulta.delete('foto');
    ponerConsulta(`?${consulta.toString()}`);
    enfocarFoto(editada);
  }, [fotos]);
  const [fallo, setFallo] = useState<unknown>(null);
  const avisarFallo = useAvisoDeFallo(locale);
  const [aviso, setAviso] = useState<string | null>(null);
  // El enlace que no se pudo copiar, para copiarlo a mano.
  const [enlace, setEnlace] = useState<string | null>(null);
  const cajaDelEnlace = useRef<HTMLDivElement>(null);
  useEffect(() => {
    const valor = cajaDelEnlace.current?.querySelector('code');
    if (enlace && valor) window.getSelection()?.selectAllChildren(valor);
  }, [enlace]);
  // «Compartir con personas»: para ver o para editar (lo añadido se copia a su Drive).
  const [conPersonas, setConPersonas] = useState(false);
  const toast = useToast();
  const { vista } = useVista(user.id);
  // El visor se abrió con «Pase»: empieza a pasar solo.
  const [enPase, setEnPase] = useState(false);
  const [anyadiendo, setAnyadiendo] = useState(false);

  // ---- Lo que se ve: el orden elegido para ESTE álbum y lo que casa con lo buscado ----
  // El visor, las flechas, el pase y el tramo con Mayús recorren `visibles`. La portada, el
  // enlace y la descarga del álbum son del álbum entero y no lo miran.
  const [ordenes, cambiarOrdenes] = useApunte('orden-fotos', user.id, leerOrdenesDeFotos);
  const orden = ordenes[id] ?? 'anyadidas';
  const [busca, setBusca] = useState('');
  const visibles = useMemo(
    () => buscarEnAlbum(ordenarFotos(fotos ?? [], orden, locale), busca),
    [fotos, orden, busca, locale],
  );

  // ---- Selección: la misma que en la galería, sobre las fotos del álbum ----
  const [seleccion, setSeleccion] = useState<ReadonlySet<string> | null>(null);
  const ancla = useRef(-1);
  const [ocupada, setOcupada] = useState(false);
  const deMenu = useAlbumesDeMenu();
  const [comparando, setComparando] = useState<Foto[] | null>(null);
  const marcadas = seleccion ? (fotos ?? []).filter((f) => seleccion.has(f.id)) : [];
  const alCambiarReceta = (cambiadas: readonly RecetaCambiada[]) =>
    setFotos((l) => l && l.map((f) => conReceta(f, cambiadas)));
  const ajustes = useAjustesEnLote({ t, locale, alCambiar: alCambiarReceta });
  const etiquetas = useEtiquetasEnLote({
    t,
    locale,
    preguntar,
    alCambiar: (c) => setFotos((l) => l && conDescritas(l, c)),
  });
  const favoritas = useFavoritasEnLote(t, async (ids, valor) => {
    const { hechos, fallidos } = await enTandas(ids, (x) => marcarFavorita(x, valor));
    setFotos((l) => l && conFavoritas(l, new Set(hechos), valor, false));
    return fallidos;
  });
  const planDeCorazon = planFavoritas(marcadas, seleccion ?? new Set());
  const favoritasDeLasMarcadas = async () => {
    if (marcadas.length === 0 || favoritas.ocupado) return;
    dejarMarcadas(await favoritas.cambiar(planDeCorazon.ids, planDeCorazon.valor));
  };
  const cambiarFavorita = async (f: Foto, valor: boolean) => {
    try {
      await marcarFavorita(f.id, valor);
      setFotos((l) => l && conFavoritas(l, new Set([f.id]), valor, false));
    } catch (e) {
      avisarFallo(e);
    }
  };
  const dejarMarcadas = (ids: readonly string[]) => {
    if (ids.length > 0) {
      setSeleccion(new Set(ids));
      return;
    }
    ajustes.olvidar();
    ancla.current = -1;
    setSeleccion(null);
  };
  const alternar = (i: number, mayus: boolean) => {
    const r = marcarConTramo(seleccion ?? new Set<string>(), visibles, i, ancla.current, mayus);
    ancla.current = r.ancla;
    setSeleccion(r.marcadas);
  };
  const empezarSeleccion = (i?: number) => {
    const id = i === undefined ? undefined : visibles[i]?.id;
    ancla.current = id ? (i ?? -1) : -1;
    setSeleccion(new Set(id ? [id] : []));
  };
  const marcarTodas = () => {
    ancla.current = -1;
    setSeleccion(new Set(visibles.map((f) => f.id)));
  };
  const reordenar = (o: OrdenFotos) => {
    ancla.current = -1;
    cambiarOrdenes((antes) => conOrden(antes, id, o));
  };
  /** Lo que deja de verse deja de estar marcado: no se quita del álbum algo que no se ve. */
  const buscar = (texto: string) => {
    ancla.current = -1;
    setBusca(texto);
    const quedan = new Set(buscarEnAlbum(fotos ?? [], texto).map((f) => f.id));
    setSeleccion((s) => s && new Set([...s].filter((x) => quedan.has(x))));
  };
  // Las teclas de la selección, como en la galería; con un menú o un diálogo, son suyas.
  const alPulsar = useRef<(e: KeyboardEvent) => void>(() => undefined);
  alPulsar.current = (e) => {
    if (abierta !== null || visibles.length === 0) return;
    switch (accionDelTeclado(e)) {
      case 'salirDeSeleccion':
        if (seleccion !== null) dejarMarcadas([]);
        return;
      case 'marcarTodo':
        e.preventDefault();
        marcarTodas();
        return;
      case 'papelera':
        if (marcadas.length > 0 && !ocupada) void quitarDeAqui();
        return;
      case 'favorita':
        void favoritasDeLasMarcadas();
        return;
      default:
    }
  };
  useEffect(() => {
    const oir = (e: KeyboardEvent) => alPulsar.current(e);
    window.addEventListener('keydown', oir);
    return () => window.removeEventListener('keydown', oir);
  }, []);

  /** Lo quitado, a su sitio: el álbum se vuelve a pedir, que es quien sabe el orden. */
  const volverAMeter = async (ids: string[]) => {
    try {
      await anyadirAlAlbum(id, ids);
      setFotos(await fotosDelAlbum(id));
    } catch (e) {
      avisarFallo(e);
    }
  };
  /**
   * Quita las marcadas, unas pocas a la vez. Lo que falla se queda marcado: quitar lo que
   * ya no está no hace nada, así que se puede repetir. Dice cuáles salieron.
   */
  const quitarMarcadas = async (): Promise<string[]> => {
    setOcupada(true);
    const { hechos, fallidos, errores } = await enTandas(marcadas, (f) => quitarDelAlbum(id, f.id));
    setOcupada(false);
    const fuera = new Set(hechos.map((f) => f.id));
    setFotos((l) => l && l.filter((f) => !fuera.has(f.id)));
    dejarMarcadas(fallidos.map((f) => f.id));
    if (fallidos.length > 0) {
      toast.notify({
        tone: 'danger',
        title: t('gallery.batchFailed', { count: fallidos.length }),
        description: textoDeFallo(locale, errores[0]),
      });
    }
    return [...fuera];
  };
  const quitarDeAqui = async () => {
    const fuera = await quitarMarcadas();
    if (fuera.length === 0) return;
    toast.notify({
      tone: 'success',
      title: t('album.removedCount', { count: fuera.length }),
      duration: DURACION_DESHACER,
      action: { label: t('gallery.undo'), onClick: () => void volverAMeter(fuera) },
    });
  };
  const otros = (deMenu.albumes ?? []).filter((a) => a.id !== id);
  /**
   * Primero entran en el otro y después salen de este: a medias, están en los dos.
   * Deshacer las devuelve aquí y las saca del otro, menos las que ya estaban en él: por eso
   * se miran antes. En el álbum de otra persona no hay vuelta: lo añadido se copió a su Drive.
   */
  const pasarA = async (destino: string) => {
    const otro = otros.find((a) => a.id === destino);
    if (!otro || marcadas.length === 0) return;
    let yaEstaban: ReadonlySet<string> | null = null;
    setOcupada(true);
    try {
      if (!otro.compartidoPor) yaEstaban = new Set((await fotosDelAlbum(otro.id)).map((f) => f.id));
      await anyadirAlAlbum(
        otro.id,
        marcadas.map((f) => f.id),
      );
    } catch (e) {
      avisarFallo(e);
      return;
    } finally {
      setOcupada(false);
    }
    const fuera = await quitarMarcadas();
    if (fuera.length > 0)
      toast.notify({
        tone: 'success',
        title: t('album.movedCount', { count: fuera.length, title: otro.title }),
        ...(yaEstaban
          ? {
              duration: DURACION_DESHACER,
              action: {
                label: t('gallery.undo'),
                onClick: () =>
                  void deshacerPase(
                    otro.id,
                    fuera,
                    fuera.filter((x) => !yaEstaban.has(x)),
                  ),
              },
            }
          : {}),
      });
  };
  const deshacerPase = async (otro: string, ids: string[], porQuitar: string[]) => {
    await volverAMeter(ids);
    const { fallidos } = await enTandas(porQuitar, (x) => quitarDelAlbum(otro, x));
    if (fallidos.length > 0)
      toast.notify({
        tone: 'danger',
        title: t('gallery.batchFailed', { count: fallidos.length }),
      });
  };

  /**
   * Las que sobran al comparar, a la papelera. Restaurarlas las devuelve también al álbum:
   * la papelera no las saca de él, solo deja de enseñarlas.
   */
  const tirar = async (sobran: readonly Foto[]) => {
    const { hechos, fallidos, errores } = await enTandas(sobran, (f) => alaPapelera(f.id));
    if (fallidos.length > 0)
      toast.notify({
        tone: 'danger',
        title: t('gallery.trashFailed', { count: fallidos.length }),
        description: textoDeFallo(locale, errores[0]),
      });
    if (hechos.length === 0) return;
    const fuera = new Set(hechos.map((f) => f.id));
    setFotos((l) => l && l.filter((f) => !fuera.has(f.id)));
    dejarMarcadas([]);
    toast.notify({
      tone: 'success',
      title: t('gallery.trashed', { count: hechos.length }),
      description: t('gallery.trashedStays', { count: hechos.length }),
      duration: DURACION_DESHACER,
      action: {
        label: t('gallery.undo'),
        onClick: () =>
          void enTandas(hechos, (f) => restaurar(f.id)).then(async (v) => {
            if (v.fallidos.length > 0)
              toast.notify({
                tone: 'danger',
                title: t('gallery.restoreFailed', { count: v.fallidos.length }),
              });
            await fotosDelAlbum(id).then(setFotos).catch(avisarFallo);
          }),
      },
    });
  };

  // ---- Subir a este álbum ----
  /** Lo subido, dentro. Si no entra, «Reintentar» repite solo esto: ya está subido. */
  const meterSubidas = async (ids: string[]) => {
    try {
      // El servicio admite mil por petición.
      for (let i = 0; i < ids.length; i += 1000) await anyadirAlAlbum(id, ids.slice(i, i + 1000));
    } catch (e) {
      toast.notify({
        tone: 'danger',
        title: t('album.uploadedNotAdded'),
        description: textoDeFallo(locale, e),
        action: {
          label: translate(locale, 'action.retry'),
          onClick: () => void meterSubidas(ids),
        },
      });
      return;
    }
    toast.notify({
      tone: 'success',
      title: t('gallery.addedToAlbum', { count: ids.length, title: al?.title ?? '' }),
    });
    await fotosDelAlbum(id).then(setFotos).catch(avisarFallo);
  };
  const subida = useSubida({
    t,
    locale,
    quieta: abierta !== null || al === null,
    avisar: setAviso,
    alSubir: async (nuevas) => {
      await meterSubidas(nuevas.map((f) => f.id));
      return true;
    },
  });

  const cargar = () => {
    setFallo(null);
    Promise.all([pedirAlbum(id), fotosDelAlbum(id)])
      .then(([a, f]) => {
        setAl(a);
        setFotos(f);
      })
      .catch(setFallo);
  };
  // eslint-disable-next-line react-hooks/exhaustive-deps
  useEffect(cargar, [id]);
  // `sytue:app-ready`: el álbum con sus fotos (o su fallo) ya está pintado.
  useEffect(() => {
    if ((al !== null && fotos !== null) || fallo !== null) marcarAppLista();
  }, [al, fotos, fallo]);

  /** Renombrar: el diálogo de la casa con el título de ahora escrito. */
  const renombrar = async () => {
    if (!al) return;
    const nuevo = tituloRenombrado(
      al.title,
      await preguntar({
        titulo: t('album.rename'),
        mensaje: t('album.renamePrompt'),
        valor: al.title,
      }),
    );
    if (nuevo === null) return;
    try {
      setAl(await renombrarAlbum(id, nuevo));
      toast.notify({ tone: 'success', title: t('album.renamed') });
    } catch (e) {
      avisarFallo(e);
    }
  };

  /**
   * Elegir portada desde el visor: es la foto que se está mirando, que es como se
   * decide cuál representa al álbum. Antes la portada era siempre la primera que
   * entró, sin forma de cambiarla. El resultado se dice también DENTRO del visor
   * (`avisar`), como en Fyne: la cabecera del álbum queda detrás del modal y mientras
   * está abierto ni se ve ni se anuncia.
   */
  const portada = async (foto: Foto, avisar: (texto: string) => void) => {
    if (!al || esPortada(al, foto.id)) return;
    try {
      setAl(await ponerPortada(id, al.title, foto.id));
      setAviso(t('album.coverSet'));
      avisar(t('album.coverSet'));
    } catch (e) {
      // Solo dentro del visor: un aviso fuera quedaría detrás del modal.
      avisar(textoDeFallo(locale, e));
    }
  };

  const quitar = async (foto: Foto) => {
    try {
      await quitarDelAlbum(id, foto.id);
    } catch (e) {
      avisarFallo(e);
      return;
    }
    // El visor sigue por la siguiente; se cierra solo si no quedan.
    const i = visibles.findIndex((f) => f.id === foto.id);
    setAbierta((a) => (a === foto.id ? ((visibles[i + 1] ?? visibles[i - 1])?.id ?? null) : a));
    setFotos((f) => (f ?? []).filter((x) => x.id !== foto.id));
    toast.notify({
      tone: 'success',
      title: t('album.removedCount', { count: 1 }),
      duration: DURACION_DESHACER,
      action: { label: t('gallery.undo'), onClick: () => void volverAMeter([foto.id]) },
    });
  };

  /**
   * El servicio solo guarda la huella del enlace, así que no puede volver a
   * darlo: compartir un álbum ya compartido crea uno NUEVO y el anterior deja de
   * valer (FILE-10, decisión del dueño). Antes de eso se pregunta.
   */
  const compartir = async () => {
    if (al?.shared) {
      const ok = await confirmar({
        mensaje: t('album.newLinkConfirm'),
        confirmLabel: t('album.newLink'),
        tone: 'danger',
      });
      if (!ok) return;
    }
    try {
      const { token } = await compartirAlbum(id);
      setAl((a) => (a ? { ...a, shared: true } : a));
      await copiar(token);
    } catch (e) {
      avisarFallo(e);
    }
  };

  const copiar = async (token: string) => {
    const nuevo = enlaceDelAlbum(token);
    try {
      await navigator.clipboard.writeText(nuevo);
      setAviso(t('album.linkCopied'));
      setEnlace(null);
    } catch {
      // Sin permiso de portapapeles —o sin HTTPS— se ENSEÑA el enlace para
      // copiarlo a mano: quedarse callado dejaría a la persona sin nada.
      setAviso(null);
      setEnlace(nuevo);
    }
  };

  const dejarDeCompartir = async () => {
    const ok = await confirmar({
      mensaje: t('album.unshareConfirm'),
      confirmLabel: t('album.unshare'),
      tone: 'danger',
    });
    if (!ok) return;
    try {
      await dejarDeCompartirAlbum(id);
      // La clave se QUITA en vez de ponerse a `undefined`: con
      // `exactOptionalPropertyTypes`, «ausente» y «undefined» no son lo mismo.
      setAl((a) => {
        if (!a) return a;
        const { shared: _apagado, ...resto } = a;
        return resto;
      });
      setAviso(null);
      setEnlace(null);
      toast.notify({ tone: 'success', title: t('album.unshared') });
    } catch (e) {
      avisarFallo(e);
    }
  };

  const borrar = async () => {
    // El diálogo del sistema de diseño y no `confirm()`: aquel pinta sus botones
    // en el idioma del sistema operativo y sin la estética de la casa.
    const ok = await confirmar({
      mensaje: t('albums.deleteConfirm'),
      confirmLabel: t('albums.delete'),
      tone: 'danger',
    });
    if (!ok) return;
    try {
      await borrarAlbum(id);
      // Se dice en la lista, que es la página que queda; el título no va en la URL.
      apuntarAlbumBorrado(al?.title ?? '');
      // Con `RUTA` y no relativo («albums»): resolvía igual contra el directorio
      // de la página, pero era el único enlace interno que se le escapaba a la
      // verja de ruta.test.ts —y con la org en el path, `${RUTA}…` es quien
      // conserva el segmento sin importar desde qué URL se pulse.
      window.location.href = `${RUTA}albums`;
    } catch (e) {
      avisarFallo(e);
    }
  };

  /**
   * Refrescar la lista tras describir una foto con Sytue AI.
   *
   * EL VISOR SOLO PINTA EL BOTÓN SI RECIBE ESTA PROP, así que sin ella la misma
   * foto se podía describir desde la línea de tiempo pero no desde un álbum:
   * dos comportamientos según por dónde llegues, y el que faltaba era el del
   * texto alternativo. Guardar lo hace el visor; esto solo actualiza la lista de
   * aquí para que el `alt` de las miniaturas cambie sin recargar.
   */
  const describir = (f: Foto, description: string, tags: string[]): void => {
    setFotos((l) => (l ?? []).map((x) => (x.id === f.id ? { ...x, description, tags } : x)));
  };

  const descargarFotos = (cuales: readonly Foto[]) => {
    if (!al || cuales.length === 0) return;
    const zip = planDeZip(
      cuales.map((f) => f.id),
      cuales,
    );
    if (zip.ficheros.length === 0) return;
    try {
      descargar(
        urlDeZip(
          zip.ficheros,
          nombreDeZip(prefijoDeAlbum(al.title, t('gallery.zipName')), new Date()),
        ),
      );
    } catch (e) {
      avisarFallo(e);
      return;
    }
    setAviso(
      zip.fuera > 0
        ? `${t('gallery.downloadingZip', { count: zip.ficheros.length })} · ${t('gallery.downloadCapped', { count: zip.fuera })}`
        : t('gallery.downloadingZip', { count: zip.ficheros.length }),
    );
  };

  // Lo que recorre el visor. Editar la descripción puede sacar a la foto de lo buscado: no
  // se cierra por eso, se sigue por el álbum entero.
  const foto = abierta === null ? undefined : fotos?.find((f) => f.id === abierta);
  const recorrido = visibles.some((f) => f.id === abierta) ? visibles : (fotos ?? []);
  const i = recorrido.findIndex((f) => f.id === abierta);

  return (
    <Marco
      user={user}
      hubBaseUrl={hubBaseUrl}
      locale={locale}
      title={t('nav.albums')}
      activa="albums"
      flotante={
        <BotonFlotante
          label={t('album.addPhotos')}
          disabled={!al || fotos === null}
          onClick={() => setAnyadiendo(true)}
        />
      }
      cabecera={
        <Cabecera
          volver={{ href: `${RUTA}albums`, rotulo: t('albums.back') }}
          titulo={al?.title ?? ''}
          {...(fotos ? { detalle: t('gallery.photoCount', { count: fotos.length }) } : {})}
          // UNA acción a la vista —compartir con personas, que es para lo que se abre un
          // álbum además de mirarlo— y las demás en el menú: eran nueve botones seguidos.
          acciones={
            <>
              {/* Con una sola foto no hay nada que buscar. */}
              {fotos && fotos.length > 1 ? (
                <div class="max-md:w-full md:w-56">
                  <Input
                    type="search"
                    value={busca}
                    onInput={(e) => buscar((e.target as HTMLInputElement).value)}
                    placeholder={t('album.search')}
                    aria-label={t('album.search')}
                    leadingIcon={<Icon name="search" size={16} />}
                    class={CAMPO_TACTIL}
                  />
                </div>
              ) : null}
              <Button
                variant="primary"
                size="sm"
                leadingIcon={<Icon name="users" />}
                disabled={!al}
                onClick={() => setConPersonas(true)}
              >
                {translate(locale, 'sharePeople.open')}
              </Button>
              <MenuDeOpciones rotulo={t('gallery.options')}>
                {fotos && fotos.length > 0 ? (
                  <>
                    <MenuItem
                      icon={<Icon name="check" size={16} />}
                      onClick={() => (seleccion === null ? empezarSeleccion() : dejarMarcadas([]))}
                    >
                      {t(seleccion === null ? 'gallery.select' : 'gallery.cancelSelection')}
                    </MenuItem>
                    <MenuItem
                      icon={<Icon name="play" size={16} />}
                      disabled={visibles.length < 2}
                      onClick={() => {
                        setEnPase(true);
                        setAbierta(visibles[0]?.id ?? null);
                      }}
                    >
                      {t('viewer.slideshow')}
                    </MenuItem>
                  </>
                ) : null}
                <MenuItem
                  icon={<Icon name="upload" size={16} />}
                  disabled={!al || fotos === null || subida.subida !== null}
                  onClick={subida.elegir}
                >
                  {t('album.upload')}
                </MenuItem>
                {/* El álbum entero en UN ZIP con los originales, como «Descargar» de la
                    selección: antes había que ir a la galería y marcarlas una a una. */}
                <MenuItem
                  icon={<Icon name="download" size={16} />}
                  disabled={!al || !fotos || fotos.length === 0}
                  onClick={() => descargarFotos(fotos ?? [])}
                >
                  {t('album.download')}
                </MenuItem>
                <MenuSeparator />
                <MenuItem
                  icon={<Icon name="link" size={16} />}
                  disabled={!al}
                  onClick={() => void compartir()}
                >
                  {al?.shared ? t('album.newLink') : t('album.share')}
                </MenuItem>
                {al?.shared ? (
                  <MenuItem
                    icon={<Icon name="close" size={16} />}
                    onClick={() => void dejarDeCompartir()}
                  >
                    {t('album.unshare')}
                  </MenuItem>
                ) : null}
                <MenuItem
                  icon={<Icon name="pen" size={16} />}
                  disabled={!al}
                  onClick={() => void renombrar()}
                >
                  {t('album.rename')}
                </MenuItem>
                {fotos && fotos.length > 1 ? (
                  <>
                    <MenuSeparator />
                    <GrupoDeMenu rotulo={t('albums.sort.label')}>
                      {ORDENES_FOTOS.map((o) => (
                        <Marcable key={o} puesta={orden === o} onClick={() => reordenar(o)}>
                          {t(ROTULO_ORDEN[o])}
                        </Marcable>
                      ))}
                    </GrupoDeMenu>
                  </>
                ) : null}
                <MenuSeparator />
                <MenuItem
                  danger
                  icon={<Icon name="trash" size={16} />}
                  disabled={!al}
                  onClick={() => void borrar()}
                >
                  {t('albums.delete')}
                </MenuItem>
              </MenuDeOpciones>
            </>
          }
        />
      }
    >
      {/* `min-h-full`: soltar un fichero en el hueco de debajo de las fotos también vale. */}
      <div class={cx(PAGINA, 'min-h-full')} {...subida.zona}>
        {subida.selector}
        {enlace ? (
          <div ref={cajaDelEnlace} class="mb-4">
            <CopyField label={t('album.shared')} value={enlace} labelWidth="sm" />
          </div>
        ) : null}
        <EstadoDeSubida t={t} subida={subida} aviso={aviso} />
        {seleccion !== null && fotos ? (
          <BarraDeLote
            t={t}
            locale={locale}
            cuantas={seleccion.size}
            bytes={marcadas.reduce((n, f) => n + f.sizeBytes, 0)}
            todas={visibles.length > 0 && visibles.every((f) => seleccion.has(f.id))}
            alSalir={() => dejarMarcadas([])}
            alElegirTodas={marcarTodas}
            alInvertir={() =>
              setSeleccion(new Set(visibles.flatMap((f) => (seleccion.has(f.id) ? [] : [f.id]))))
            }
            quitar={{
              icono: 'minus',
              rotulo: t('albums.remove'),
              ocupado: ocupada,
              alPulsar: () => void quitarDeAqui(),
            }}
            mas={
              <>
                <MenuSeparator />
                <MenuDeAjustes
                  t={t}
                  ajustes={ajustes}
                  marcadas={marcadas}
                  alAcabar={dejarMarcadas}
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
                  onClick={() =>
                    void etiquetas.etiquetar(marcadas).then((no) => no && dejarMarcadas(no))
                  }
                >
                  {t('gallery.tagSelected')}
                </MenuItem>
              </>
            }
          >
            <MenuDeAlbumes
              t={t}
              locale={locale}
              rotulo={t('album.moveTo')}
              disabled={seleccion.size === 0 || ocupada}
              alAbrir={deMenu.cargar}
              secciones={[
                {
                  clave: 'otros',
                  estado: deMenu.estado,
                  albumes: otros.map((a) => ({
                    id: a.id,
                    titulo: a.compartidoPor ? `${a.title} · ${a.compartidoPor}` : a.title,
                  })),
                  alElegir: (destino) => void pasarA(destino),
                },
              ]}
            />
            <MandoDeLote
              icono={
                <Icon
                  name="corazon"
                  {...(marcadas.length > 0 && !planDeCorazon.valor ? { fill: 'currentColor' } : {})}
                />
              }
              rotulo={t(
                marcadas.length > 0 && !planDeCorazon.valor
                  ? 'gallery.unfavorite'
                  : 'gallery.favorite',
              )}
              disabled={marcadas.length === 0}
              loading={favoritas.ocupado}
              onClick={() => void favoritasDeLasMarcadas()}
            />
            <MandoDeLote
              icono={<Icon name="download" />}
              rotulo={t('gallery.downloadSelected')}
              disabled={seleccion.size === 0}
              onClick={() => descargarFotos(marcadas)}
            />
          </BarraDeLote>
        ) : null}
        {fallo !== null ? (
          <FalloDeCarga locale={locale} fallo={fallo} alReintentar={cargar} />
        ) : fotos === null ? (
          <EsqueletoFilas />
        ) : fotos.length === 0 ? (
          <EmptyState
            spot="emptyPhotos"
            title={t('album.empty')}
            action={
              <Button
                variant="primary"
                leadingIcon={<Icon name="plus" />}
                onClick={() => setAnyadiendo(true)}
              >
                {t('album.addPhotos')}
              </Button>
            }
            secondaryAction={
              <Button
                variant="secondary"
                leadingIcon={<Icon name="upload" />}
                disabled={subida.subida !== null}
                onClick={subida.elegir}
              >
                {t('album.upload')}
              </Button>
            }
          />
        ) : visibles.length === 0 ? (
          <SinAciertos
            t={t}
            titulo={t('gallery.noResults.title', { query: busca.trim() })}
            alBorrar={() => buscar('')}
          />
        ) : (
          // oxlint-disable-next-line jsx-a11y/no-noninteractive-element-interactions -- las teselas son los botones y las paradas de Tab; la lista solo recoge sus flechas
          <ul
            class="filas"
            style={{ '--fila-escala': ESCALA[vista.tamanyo] }}
            onKeyDown={alTeclearEnGaleria}
          >
            {visibles.map((f, i) => (
              <Miniatura
                key={f.id}
                foto={f}
                t={t}
                onOpen={() => setAbierta(f.id)}
                onFavorite={() => void cambiarFavorita(f, !f.favorite)}
                {...(seleccion !== null
                  ? {
                      seleccionada: seleccion.has(f.id),
                      onToggle: (mayus: boolean) => alternar(i, mayus),
                    }
                  : { onMantener: () => empezarSeleccion(i) })}
              />
            ))}
          </ul>
        )}
        {foto ? (
          <Visor
            foto={foto}
            persona={user.id}
            album={id}
            paseInicial={enPase}
            onReceta={(c) => alCambiarReceta([c])}
            t={t}
            locale={locale}
            onClose={() => {
              setAbierta(null);
              setEnPase(false);
            }}
            vecinas={[recorrido[i - 1], recorrido[i + 1]]}
            posicion={posicionVisor(i, recorrido.length)}
            onIr={(a) => setAbierta(recorrido[a]?.id ?? null)}
            onPrev={i > 0 ? () => setAbierta(recorrido[i - 1]!.id) : undefined}
            onNext={i < recorrido.length - 1 ? () => setAbierta(recorrido[i + 1]!.id) : undefined}
            onFavorite={(f, v) => void cambiarFavorita(f, v)}
            onDescribe={describir}
            onVerEnGaleria={(f) => {
              window.location.href = rutaEnLaGaleria(f);
            }}
            accion={(avisar) => (
              <>
                {/* En la que ya es la portada dice que lo es y va `aria-disabled`: no es
                    un conmutador (pulsarlo otra vez no quita nada) y no se apaga del
                    todo, porque un botón `disabled` se salta con el tabulador y el
                    lector de pantalla no lo anuncia (`mandoPortada`). */}
                {(() => {
                  const mando = mandoPortada(al, foto.id);
                  return (
                    <IconButton
                      label={t(mando.clave)}
                      size="lg"
                      aria-disabled={mando.apagado ? 'true' : undefined}
                      class={mando.apagado ? 'opacity-40' : undefined}
                      disabled={!al}
                      onClick={() => void portada(foto, avisar)}
                    >
                      <Icon name="image" />
                    </IconButton>
                  );
                })()}
                <Button
                  variant="ghost"
                  size="sm"
                  leadingIcon={<Icon name="minus" />}
                  title={t('albums.remove')}
                  onClick={() => void quitar(foto)}
                >
                  <span class="max-md:sr-only">{t('albums.remove')}</span>
                </Button>
              </>
            )}
          />
        ) : null}
        {comparando ? (
          <Comparar
            t={t}
            locale={locale}
            fotos={comparando}
            alCerrar={() => setComparando(null)}
            alQuedarse={(_, sobran) => {
              setComparando(null);
              void tirar(sobran);
            }}
          />
        ) : null}
        {anyadiendo && al && fotos ? (
          <AnyadirAlAlbum
            t={t}
            locale={locale}
            album={al}
            dentro={new Set(fotos.map((f) => f.id))}
            alCerrar={() => setAnyadiendo(false)}
            alAnyadir={(cuantas) => {
              toast.notify({
                tone: 'success',
                title: t('gallery.addedToAlbum', { count: cuantas, title: al.title }),
              });
              // Se vuelve a pedir: en qué sitio caen lo decide el servicio.
              fotosDelAlbum(id).then(setFotos).catch(avisarFallo);
            }}
          />
        ) : null}
        {conPersonas && al ? (
          <CompartirConPersonas
            endpoint={withBase(
              import.meta.env.BASE_URL,
              `/api/people?album=${encodeURIComponent(id)}`,
            )}
            nombre={al.title}
            niveles={['read', 'write']}
            locale={locale}
            onClose={() => setConPersonas(false)}
          />
        ) : null}
        {dialogoConfirmar}
        {dialogoPreguntar}
      </div>
    </Marco>
  );
}
