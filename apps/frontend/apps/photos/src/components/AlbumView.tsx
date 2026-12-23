/**
 * Un álbum: su cuadrícula (las mismas teselas que la galería), el visor con los
 * mandos de «usar como portada» y «quitar del álbum», la selección para hacer lo mismo
 * con varias, añadir fotos desde aquí, el pase, renombrarlo, compartirlo con
 * personas de la organización o por enlace, y borrarlo con el diálogo de la casa:
 * las fotos se quedan, así que no es destructivo de verdad.
 */
import type { JSX } from 'preact';
import { useEffect, useRef, useState } from 'preact/hooks';
import {
  Button,
  DURACION_DESHACER,
  EmptyState,
  enTandas,
  esAtajoDeApp,
  Icon,
  IconButton,
  marcarAppLista,
  marcarConTramo,
  MenuSeparator,
  useConfirm,
  usePrompt,
  useToast,
  withBase,
} from '@sytue/ui';
import { translate, type Locale } from '@sytue/i18n';
import { CompartirConPersonas } from '@sytue/shell';
import {
  album as pedirAlbum,
  albumesParaAnyadir,
  anyadirAlAlbum,
  borrarAlbum,
  compartirAlbum,
  dejarDeCompartirAlbum,
  enlaceDelAlbum,
  fotosDelAlbum,
  ponerPortada,
  quitarDelAlbum,
  renombrarAlbum,
  urlDeZip,
  type Album,
  type Foto,
} from '../client/photosApi.js';
import { useT } from '../i18n/index.js';
import { conReceta, type RecetaCambiada } from '../lib/recetasEnLote.js';
import { posicionVisor } from '../lib/posicionVisor.js';
import { ESCALA, useVista } from '../lib/vista.js';
import { esPortada, mandoPortada, tituloRenombrado } from '../lib/edicionAlbum.js';
import { RUTA } from '../lib/ruta.js';
import { conAvisos, FalloDeCarga, useAvisoDeFallo } from './Fallo.js';
import { textoDeFallo } from '../lib/fallo.js';
import { Marco, PAGINA } from './Marco.js';
import type { SytueUser } from '@sytue/auth';
import { AnyadirAlAlbum } from './AnyadirAlAlbum.js';
import {
  BarraDeLote,
  MandoDeLote,
  MenuDeAjustes,
  MenuDeAlbumes,
  useAjustesEnLote,
} from './Lote.js';
import { alTeclearEnGaleria, Miniatura } from './PhotosApp.js';
import { descargar, Filete, Visor } from './Visor.js';
import { nombreDeZip, planDeZip, prefijoDeAlbum } from '../lib/descargaZip.js';
import { Nav } from './Nav.js';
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
  const [abierta, setAbierta] = useState<number | null>(null);
  const [fallo, setFallo] = useState<unknown>(null);
  const avisarFallo = useAvisoDeFallo(locale);
  const [aviso, setAviso] = useState('');
  // «Compartir con personas»: para ver o para editar (lo añadido se copia a su Drive).
  const [conPersonas, setConPersonas] = useState(false);
  const toast = useToast();
  const { vista } = useVista(user.id);
  // El visor se abrió con «Pase»: empieza a pasar solo.
  const [enPase, setEnPase] = useState(false);
  const [anyadiendo, setAnyadiendo] = useState(false);

  // ---- Selección: la misma que en la galería, sobre las fotos del álbum ----
  const [seleccion, setSeleccion] = useState<ReadonlySet<string> | null>(null);
  const ancla = useRef(-1);
  const [ocupada, setOcupada] = useState(false);
  const [otros, setOtros] = useState<Album[] | null>(null);
  const marcadas = seleccion ? (fotos ?? []).filter((f) => seleccion.has(f.id)) : [];
  const alCambiarReceta = (cambiadas: readonly RecetaCambiada[]) =>
    setFotos((l) => l && l.map((f) => conReceta(f, cambiadas)));
  const ajustes = useAjustesEnLote({ t, locale, alCambiar: alCambiarReceta });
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
    const r = marcarConTramo(seleccion ?? new Set<string>(), fotos ?? [], i, ancla.current, mayus);
    ancla.current = r.ancla;
    setSeleccion(r.marcadas);
  };
  const empezarSeleccion = (i?: number) => {
    const id = i === undefined ? undefined : fotos?.[i]?.id;
    ancla.current = id ? (i ?? -1) : -1;
    setSeleccion(new Set(id ? [id] : []));
  };
  // Escape sale de la selección, como en la galería; con un menú o un diálogo, es suyo.
  const alPulsar = useRef<(e: KeyboardEvent) => void>(() => undefined);
  alPulsar.current = (e) => {
    if (e.key === 'Escape' && seleccion !== null && abierta === null && esAtajoDeApp(e))
      dejarMarcadas([]);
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
  const cargarOtros = () => {
    if (otros === null)
      void albumesParaAnyadir()
        .then((l) => setOtros(l.filter((a) => a.id !== id)))
        .catch(() => setOtros([]));
  };
  /** Primero entran en el otro y después salen de este: a medias, están en los dos. */
  const pasarA = async (destino: string) => {
    const otro = otros?.find((a) => a.id === destino);
    if (!otro || marcadas.length === 0) return;
    setOcupada(true);
    try {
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
      });
  };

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
      setFotos((f) => (f ?? []).filter((x) => x.id !== foto.id));
      setAbierta(null);
    } catch (e) {
      avisarFallo(e);
    }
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
    const enlace = enlaceDelAlbum(token);
    try {
      await navigator.clipboard.writeText(enlace);
      setAviso(t('album.linkCopied'));
    } catch {
      // Sin permiso de portapapeles —o sin HTTPS— se ENSEÑA el enlace para
      // copiarlo a mano: quedarse callado dejaría a la persona sin nada.
      setAviso(enlace);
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
      setAviso('');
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

  return (
    <Marco user={user} hubBaseUrl={hubBaseUrl} locale={locale} title={al?.title ?? t('nav.albums')}>
      <div class={PAGINA}>
        <Nav t={t} locale={locale} activa="albums" />
        <header class="mb-4 flex flex-wrap items-center gap-2">
          <Button
            href={`${RUTA}albums`}
            variant="ghost"
            size="sm"
            leadingIcon={<Icon name="chevronLeft" />}
          >
            {t('albums.back')}
          </Button>
          <h1 class="truncate text-lg font-semibold">{al?.title ?? ''}</h1>
          {fotos ? (
            <span class="text-text-muted text-sm">
              {t('albums.count', { count: fotos.length })}
            </span>
          ) : null}
          {/* UNA acción principal —compartir con personas, que es para lo que se
              abre un álbum además de mirarlo—, las demás de fantasma y borrar
              aparte, tras un filete y sin gritar: eran cuatro botones seguidos, dos
              de ellos rellenos y del mismo peso. */}
          <span class="ml-auto flex flex-wrap items-center gap-1">
            {aviso ? (
              <span
                role="status"
                aria-live="polite"
                class="text-text-muted max-w-xs truncate text-xs"
              >
                {aviso}
              </span>
            ) : null}
            <Button
              variant="ghost"
              size="sm"
              leadingIcon={<Icon name="plus" />}
              disabled={!al || fotos === null}
              onClick={() => setAnyadiendo(true)}
            >
              {t('album.addPhotos')}
            </Button>
            {fotos && fotos.length > 0 ? (
              <>
                <Button
                  variant="ghost"
                  size="sm"
                  leadingIcon={<Icon name="check" />}
                  aria-pressed={seleccion !== null}
                  onClick={() => (seleccion === null ? empezarSeleccion() : dejarMarcadas([]))}
                >
                  <span class="max-md:sr-only">{t('gallery.select')}</span>
                </Button>
                <Button
                  variant="ghost"
                  size="sm"
                  leadingIcon={<Icon name="play" />}
                  disabled={fotos.length < 2}
                  onClick={() => {
                    setEnPase(true);
                    setAbierta(0);
                  }}
                >
                  <span class="max-md:sr-only">{t('viewer.slideshow')}</span>
                </Button>
              </>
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
            <Button
              variant="ghost"
              size="sm"
              leadingIcon={<Icon name="link" />}
              disabled={!al}
              onClick={() => void compartir()}
            >
              {al?.shared ? t('album.newLink') : t('album.share')}
            </Button>
            {al?.shared ? (
              <Button variant="ghost" size="sm" onClick={() => void dejarDeCompartir()}>
                {t('album.unshare')}
              </Button>
            ) : null}
            <Button
              variant="ghost"
              size="sm"
              leadingIcon={<Icon name="pen" />}
              disabled={!al}
              onClick={() => void renombrar()}
            >
              <span class="max-md:sr-only">{t('album.rename')}</span>
            </Button>
            {/* El álbum entero en UN ZIP con los originales, como «Descargar» de la
                selección: antes había que ir a la galería y marcarlas una a una. */}
            <Button
              variant="ghost"
              size="sm"
              leadingIcon={<Icon name="download" />}
              disabled={!al || !fotos || fotos.length === 0}
              onClick={() => descargarFotos(fotos ?? [])}
            >
              <span class="max-md:sr-only">{t('album.download')}</span>
            </Button>
            <Filete />
            <IconButton
              label={t('albums.delete')}
              tone="danger"
              size="lg"
              disabled={!al}
              onClick={() => void borrar()}
            >
              <Icon name="trash" />
            </IconButton>
          </span>
        </header>
        {seleccion !== null && fotos ? (
          <BarraDeLote
            t={t}
            locale={locale}
            cuantas={seleccion.size}
            bytes={marcadas.reduce((n, f) => n + f.sizeBytes, 0)}
            todas={fotos.length > 0 && fotos.every((f) => seleccion.has(f.id))}
            alSalir={() => dejarMarcadas([])}
            alElegirTodas={() => setSeleccion(new Set(fotos.map((f) => f.id)))}
            alInvertir={() =>
              setSeleccion(new Set(fotos.flatMap((f) => (seleccion.has(f.id) ? [] : [f.id]))))
            }
            quitar={{
              icono: 'minus',
              rotulo: t('albums.remove'),
              ocupado: ocupada,
              alPulsar: () => void quitarDeAqui(),
            }}
            mas={(cerrar) => (
              <>
                <MenuSeparator />
                <MenuDeAjustes
                  t={t}
                  ajustes={ajustes}
                  marcadas={marcadas}
                  cerrar={cerrar}
                  alAcabar={dejarMarcadas}
                />
              </>
            )}
          >
            <MenuDeAlbumes
              rotulo={t('album.moveTo')}
              disabled={seleccion.size === 0 || ocupada}
              alAbrir={cargarOtros}
              secciones={[
                {
                  clave: 'otros',
                  albumes: (otros ?? []).map((a) => ({
                    id: a.id,
                    titulo: a.compartidoPor ? `${a.title} · ${a.compartidoPor}` : a.title,
                  })),
                  alElegir: (destino) => void pasarA(destino),
                },
              ]}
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
          />
        ) : (
          // oxlint-disable-next-line jsx-a11y/no-noninteractive-element-interactions -- las teselas son los botones y las paradas de Tab; la lista solo recoge sus flechas
          <ul
            class="filas"
            style={{ '--fila-escala': ESCALA[vista.tamanyo] }}
            onKeyDown={alTeclearEnGaleria}
          >
            {fotos.map((f, i) => (
              <Miniatura
                key={f.id}
                foto={f}
                t={t}
                onOpen={() => setAbierta(i)}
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
        {abierta !== null && fotos?.[abierta] ? (
          <Visor
            foto={fotos[abierta]}
            persona={user.id}
            paseInicial={enPase}
            onReceta={(c) => alCambiarReceta([c])}
            t={t}
            locale={locale}
            onClose={() => {
              setAbierta(null);
              setEnPase(false);
            }}
            vecinas={[fotos[abierta - 1], fotos[abierta + 1]]}
            posicion={posicionVisor(abierta, fotos.length)}
            onIr={setAbierta}
            onPrev={abierta > 0 ? () => setAbierta(abierta - 1) : undefined}
            onNext={abierta < fotos.length - 1 ? () => setAbierta(abierta + 1) : undefined}
            onDescribe={describir}
            accion={(avisar) => (
              <>
                {/* En la que ya es la portada dice que lo es y va `aria-disabled`: no es
                    un conmutador (pulsarlo otra vez no quita nada) y no se apaga del
                    todo, porque un botón `disabled` se salta con el tabulador y el
                    lector de pantalla no lo anuncia (`mandoPortada`). */}
                {(() => {
                  const mando = mandoPortada(al, fotos[abierta]!.id);
                  return (
                    <IconButton
                      label={t(mando.clave)}
                      size="lg"
                      aria-disabled={mando.apagado ? 'true' : undefined}
                      class={mando.apagado ? 'opacity-40' : undefined}
                      disabled={!al}
                      onClick={() => void portada(fotos[abierta]!, avisar)}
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
                  onClick={() => void quitar(fotos[abierta]!)}
                >
                  <span class="max-md:sr-only">{t('albums.remove')}</span>
                </Button>
              </>
            )}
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
