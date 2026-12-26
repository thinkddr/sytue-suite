/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Ver (/cast/watch/<id>): el reproductor (bajo demanda o directo), el título, quién
 * lo subió y cuándo, la descripción, Compartir, Descargar si procede (el original y
 * las conversiones a otros formatos: DownloadDialog), Gestionar si se puede, y debajo
 * los comentarios; en directo, el chat al lado.
 *
 * La ficha llega del servidor (con la sesión o, sin ella, la pública); lo que hace
 * falta para reproducir —las URL firmadas de /media o el token de LiveKit— se pide
 * desde aquí, porque caduca y no debe quedarse en una página cacheada.
 *
 * Un vídeo que aún no se puede ver (subiendo, procesando, programado, terminado a
 * falta de la grabación) se pinta con su estado y la página se sondea sola: cuando
 * pasa a listo o a directo, empieza a reproducirse sin recargar.
 */
import type { JSX } from 'preact';
import { useEffect, useRef, useState } from 'preact/hooks';
import {
  Avatar,
  Button,
  Dropdown,
  EmptyState,
  Icon,
  MenuItem,
  ShortcutsModal,
  Spinner,
  cx,
  esAtajoDeApp,
  useSondeo,
  withBase,
} from '@sytue/ui';
import { useAtajosDeApp } from '@sytue/shell';
import { formatDate, formatTime, translate, type Locale } from '@sytue/i18n';
import type { SytueUser } from '@sytue/auth';
import { useT, type T } from '../i18n/index.js';
import { Marco } from '../components/Marco.js';
import { Fallo, useEnLinea } from '../components/Estados.js';
import { Player } from '../components/Player.js';
import { LivePlayer } from '../components/LivePlayer.js';
import { ChatPanel } from '../components/ChatPanel.js';
import { Comments } from '../components/Comments.js';
import { Diapositivas } from '../components/Diapositivas.js';
import { ShareDialog } from '../components/ShareDialog.js';
import { BotonDespues, useDespues } from '../components/Despues.js';
import { Notas } from '../components/Notas.js';
import { Siguiente } from '../components/Siguiente.js';
import { DownloadDialog } from '../components/DownloadDialog.js';
import { Capitulos, ConMarcas } from '../components/ConMarcas.js';
import { useModeracion, type Moderacion } from '../components/Moderacion.js';
import { ICONO_VISIBILIDAD } from '../components/VideoCard.js';
import { reproducir, video as pedirVideo } from '../client/castApi.js';
import { gruposDeAtajos } from '../lib/atajos.js';
import { trasAcabar } from '../lib/despues.js';
import { tipoDeFallo, type TipoDeFallo } from '../lib/fallo.js';
import { conNombre, nombreDeDescarga } from '../lib/conversiones.js';
import { ruta, urlDeMedia } from '../lib/rutas.js';
import { capitulosDe, inicioDeUrl } from '../lib/marcas.js';
import type { Reproduccion, Video } from '../lib/tipos.js';

interface Props {
  locale: Locale;
  user: SytueUser | null;
  hubBaseUrl: string;
  wsBase: string;
  inicial: Video | null;
  fallo: TipoDeFallo | null;
}

const entrar = (): void => {
  window.location.assign(
    withBase(
      import.meta.env.BASE_URL,
      `/auth/login?returnTo=${encodeURIComponent(location.pathname + location.search)}`,
    ),
  );
};

/**
 * `Marco` es quien pone el proveedor de avisos, y la denuncia y el bloqueo los usan:
 * por eso la página va DENTRO, en `Pagina`.
 */
export function WatchApp(props: Props): JSX.Element {
  return (
    <Marco user={props.user} hubBaseUrl={props.hubBaseUrl} locale={props.locale} activa={null}>
      <Pagina {...props} />
    </Marco>
  );
}

function Pagina({ locale, user, wsBase, inicial, fallo }: Props): JSX.Element {
  const t = useT(locale);
  const enLinea = useEnLinea();
  const conSesion = user !== null;
  const [v, setV] = useState<Video | null>(inicial);
  const [play, setPlay] = useState<Reproduccion | null>(null);
  const [falloPlay, setFalloPlay] = useState<TipoDeFallo | null>(null);
  const [espectadores, setEspectadores] = useState<number | null>(
    inicial?.live?.viewers_now ?? null,
  );
  const [compartir, setCompartir] = useState(false);
  const [descargar, setDescargar] = useState(false);
  const moderacion = useModeracion(t, locale, conSesion);
  // El `<video>` de la grabación, para saltar al capítulo de una diapositiva.
  const elVideo = useRef<HTMLVideoElement | null>(null);
  // El «?t=» del enlace con que se llegó: el vídeo empieza ahí.
  const [inicio] = useState(() =>
    typeof location === 'undefined'
      ? null
      : inicioDeUrl(new URL(location.href).searchParams.get('t')),
  );
  // El segundo en que se pulsó «Compartir», para «Empezar en…».
  const [segundo, setSegundo] = useState(0);
  // Llegar desde «Ver después»: suena solo, que es lo que se pidió al ponerlo en la cola.
  const [deLaCola] = useState(
    () => typeof location !== 'undefined' && new URL(location.href).searchParams.has('cola'),
  );
  const [cine, setCine] = useState(false);
  const [cola, ponerCola] = useDespues(user?.id ?? null);
  const [siguiente, setSiguiente] = useState<Video | null>(null);
  // Al acabar: fuera de la cola, y el que toca. Los que ya no existen o ya no se pueden
  // ver se saltan sin decir nada; sin red, no se sigue.
  const alAcabar = async (): Promise<void> => {
    if (!v || !cola.length) return;
    let { cola: resto, siguiente: id } = trasAcabar(cola, v.id);
    ponerCola(resto);
    while (id) {
      try {
        setSiguiente(await pedirVideo(id, true));
        return;
      } catch (e) {
        if (tipoDeFallo(e, navigator.onLine) !== 'sinPermiso') return;
        ({ cola: resto, siguiente: id } = trasAcabar(resto, id));
        ponerCola(resto);
      }
    }
  };
  useAtajosDeApp(gruposDeAtajos(t));
  // Una marca de la descripción, de un capítulo o de un comentario: el vídeo salta allí
  // y suena, y la página sube hasta él si se estaba leyendo más abajo.
  const saltar = (s: number): void => {
    const el = elVideo.current;
    if (!el) return;
    el.currentTime = s;
    void el.play().catch(() => undefined);
    el.scrollIntoView?.({ block: 'nearest' });
  };

  const reproducible = v?.status === 'ready' || v?.status === 'live';

  useEffect(() => {
    if (!v || !reproducible) return;
    setFalloPlay(null);
    reproducir(v.id, conSesion)
      .then(setPlay)
      .catch((e) => setFalloPlay(tipoDeFallo(e, navigator.onLine)));
    // Solo cuando cambia QUÉ se reproduce (listo ↔ directo), no en cada sondeo.
    // oxlint-disable-next-line react-hooks/exhaustive-deps
  }, [v?.id, v?.status]);

  // Mientras no se puede ver, o en directo (para el contador sin sesión), se sondea.
  const sondear = Boolean(v) && (!reproducible || (v?.status === 'live' && !conSesion));
  useSondeo(
    () => {
      if (!v) return;
      pedirVideo(v.id, conSesion)
        .then((nuevo) => {
          setV(nuevo);
          if (nuevo.live) setEspectadores(nuevo.live.viewers_now);
        })
        .catch(() => undefined);
    },
    v?.status === 'live' ? 15_000 : 8_000,
    sondear && enLinea,
  );

  if (!v) {
    return (
      <div class="mx-auto w-full max-w-[1280px] px-4 py-10 sm:px-6">
        <Fallo
          t={t}
          tipo={!enLinea ? 'offline' : (fallo ?? 'error')}
          reintentar={() => location.reload()}
        />
      </div>
    );
  }

  const enDirecto = v.status === 'live';
  const poster = urlDeMedia(play?.poster_url ?? v.poster_url);
  const descarga = urlDeMedia(play?.download_url);

  const esMio = user?.id === v.owner.sub;
  const enCine = cine && !enDirecto;

  return (
    <>
      <div
        class={cx(
          'mx-auto grid w-full max-w-[1440px] gap-6 px-4 pt-4 pb-[max(1rem,var(--sytue-safe-bottom))] sm:px-6 sm:py-6',
          enDirecto && 'lg:grid-cols-[minmax(0,1fr)_22rem]',
          enCine && 'lg:max-w-none lg:px-0 lg:pt-0',
        )}
      >
        <div
          class={cx('mx-auto flex w-full min-w-0 flex-col gap-4', enCine && 'lg:max-w-none!')}
          // Bajo demanda, el reproductor no pasa del alto de la ventana menos lo
          // justo para ver el título debajo: un 16:9 a todo el ancho de 1280 mide
          // 720 y dejaba el título fuera de la pantalla.
          style={enDirecto ? undefined : { maxWidth: ANCHO_DEL_VIDEO }}
        >
          {/* El reproductor, o lo que se ve en su lugar. En el teléfono va de borde a
              borde de la hoja y sin esquinas, como en la nativa: a 390 de ancho, los 16
              de cada lado eran un vídeo más pequeño para nada. */}
          <div class="max-sm:-mx-4 max-sm:-mt-4 max-sm:*:rounded-none max-sm:*:border-x-0">
            {!reproducible ? (
              <Pendiente t={t} video={v} poster={poster} />
            ) : falloPlay ? (
              <div class="bg-surface-sunken rounded-card flex aspect-video items-center justify-center">
                <Fallo t={t} tipo={falloPlay} reintentar={() => setV({ ...v })} />
              </div>
            ) : !play ? (
              <div class="rounded-card flex aspect-video items-center justify-center bg-black">
                <Spinner label={t('player.loading')} class="text-white" />
              </div>
            ) : enDirecto && play.live ? (
              <LivePlayer
                t={t}
                conexion={play.live}
                titulo={v.title}
                espectadores={espectadores}
                renovar={() =>
                  reproducir(v.id, conSesion)
                    .then((p) => p.live ?? null)
                    .catch(() => null)
                }
              />
            ) : (
              <Player
                t={t}
                hls={urlDeMedia(play.hls_url)}
                webm={urlDeMedia(play.webm_url)}
                poster={poster}
                duracionMs={play.duration_ms ?? v.duration_ms}
                titulo={v.title}
                reanudar={user && !enDirecto ? { persona: user.id, video: v.id } : null}
                inicio={inicio}
                autoplay={deLaCola}
                capitulos={capitulosDe(v.description)}
                teclasDePagina
                cine={{ activo: cine, alternar: () => setCine(!cine) }}
                alAcabar={user ? () => void alAcabar() : undefined}
                alApagar={() => setSiguiente(null)}
                encima={
                  siguiente ? (
                    <Siguiente
                      t={t}
                      locale={locale}
                      titulo={siguiente.title}
                      seguir={() => location.assign(ruta(`/watch/${siguiente.id}?cola=1`))}
                      cancelar={() => setSiguiente(null)}
                    />
                  ) : null
                }
                alVideo={(el) => {
                  elVideo.current = el;
                }}
                // En modo cine, a todo el ancho y sin pasar del alto de la ventana.
                class={cx(
                  enCine &&
                    'lg:aspect-auto! lg:h-[min(56.25vw,calc(100dvh-var(--spacing-topbar)-5rem))] lg:rounded-none!',
                )}
              />
            )}
          </div>

          {/* Lo de debajo conserva su ancho en modo cine: un renglón de 2000 px no se lee. */}
          <div
            class={cx('flex w-full min-w-0 flex-col gap-4', enCine && 'lg:mx-auto lg:px-6')}
            style={enCine ? { maxWidth: ANCHO_DEL_VIDEO } : undefined}
          >
            {v.kind === 'live' && reproducible ? (
              <Diapositivas
                t={t}
                videoId={v.id}
                conSesion={conSesion}
                enDirecto={enDirecto}
                activo={enLinea}
                saltar={(ms) => {
                  const el = elVideo.current;
                  if (el) el.currentTime = ms / 1000;
                }}
              />
            ) : null}

            <div class="flex flex-col gap-3">
              <h1 class="sytue-h3 text-text break-words">{v.title}</h1>
              <div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
                <div class="flex min-w-0 items-center gap-3">
                  <Avatar name={v.owner.name || '?'} size="md" />
                  <div class="min-w-0">
                    <p class="text-text truncate text-sm font-semibold">
                      {v.owner.name || t('card.untitledOwner')}
                    </p>
                    {/* `overflow-hidden`: recorta el punto con que empieza cada renglón de
                      `Metadatos`. */}
                    <p class="text-text-muted overflow-hidden text-xs">
                      <Metadatos t={t} locale={locale} video={v} />
                    </p>
                  </div>
                </div>
                <div class="flex flex-wrap gap-2">
                  <Button
                    variant="secondary"
                    leadingIcon={<Icon name="link" size={16} />}
                    onClick={() => {
                      setSegundo(enDirecto ? 0 : (elVideo.current?.currentTime ?? 0));
                      setCompartir(true);
                    }}
                  >
                    {t('watch.share')}
                  </Button>
                  {/* Con sesión, el menú con el original y las conversiones; sin ella no
                    se convierte (el servicio pide a alguien), así que el original va
                    directo, con su nombre. */}
                  {descarga && conSesion ? (
                    <Button
                      variant="secondary"
                      aria-haspopup="dialog"
                      aria-expanded={descargar}
                      leadingIcon={<Icon name="download" size={16} />}
                      onClick={() => setDescargar(true)}
                    >
                      {t('watch.download')}
                    </Button>
                  ) : descarga ? (
                    <Button
                      variant="secondary"
                      href={conNombre(descarga, nombreDeDescarga(v.title, ''))}
                      leadingIcon={<Icon name="download" size={16} />}
                    >
                      {t('watch.download')}
                    </Button>
                  ) : null}
                  {v.can.edit ? (
                    <Button
                      variant="secondary"
                      href={ruta(`/manage/${v.id}`)}
                      leadingIcon={<Icon name="settings" size={16} />}
                    >
                      {t('watch.manage')}
                    </Button>
                  ) : null}
                  {user && v.status === 'ready' ? (
                    <BotonDespues t={t} persona={user.id} video={v} />
                  ) : null}
                  {esMio ? null : (
                    <Denunciar t={t} video={v} moderacion={moderacion} conSesion={conSesion} />
                  )}
                </div>
              </div>
              {v.description ? (
                <Descripcion
                  t={t}
                  texto={v.description}
                  saltar={!enDirecto && play && !falloPlay ? saltar : undefined}
                />
              ) : null}
            </div>

            {user && v.status === 'ready' ? (
              <div class="border-border border-t pt-6">
                <Notas
                  t={t}
                  locale={locale}
                  persona={user.id}
                  video={v.id}
                  titulo={v.title}
                  segundo={() => elVideo.current?.currentTime ?? 0}
                  saltar={saltar}
                />
              </div>
            ) : null}

            {enDirecto ? null : (
              <div class="border-border border-t pt-6">
                <Comments
                  t={t}
                  locale={locale}
                  videoId={v.id}
                  conSesion={conSesion}
                  activos={v.comments_enabled}
                  entrar={entrar}
                  miSub={user?.id ?? null}
                  moderacion={moderacion}
                  saltar={play && !falloPlay ? saltar : undefined}
                  segundo={play && !falloPlay ? () => elVideo.current?.currentTime ?? 0 : undefined}
                />
              </div>
            )}
          </div>
        </div>

        {enDirecto ? (
          <aside class="min-w-0 lg:sticky lg:top-6 lg:h-[calc(100dvh-var(--spacing-topbar)-3rem)]">
            <ChatPanel
              t={t}
              locale={locale}
              videoId={v.id}
              wsBase={wsBase}
              conSesion={conSesion}
              activo={v.chat_enabled}
              puedeModerar={v.can.moderate}
              miSub={user?.id ?? null}
              alEspectadores={setEspectadores}
              entrar={entrar}
              moderacion={moderacion}
            />
          </aside>
        ) : null}
      </div>
      <ShareDialog
        t={t}
        video={v}
        segundo={segundo}
        abierto={compartir}
        cerrar={() => setCompartir(false)}
      />
      {descarga && conSesion ? (
        <DownloadDialog
          t={t}
          locale={locale}
          video={v}
          original={descarga}
          abierto={descargar}
          cerrar={() => setDescargar(false)}
        />
      ) : null}
      {moderacion.dialogos}
      {user ? null : <HojaPublica t={t} locale={locale} />}
    </>
  );
}

/** El ancho del reproductor: el que deja el título a la vista debajo. */
const ANCHO_DEL_VIDEO = 'min(72rem, calc((100dvh - var(--spacing-topbar) - 11rem) * 16 / 9))';

/**
 * «?» para quien mira sin haber entrado: la hoja de la suite es de la Shell, que aquí no
 * hay. Solo las teclas de esta página; ⌘K y lo demás de la suite no existen sin sesión.
 */
function HojaPublica({ t, locale }: { t: T; locale: Locale }): JSX.Element {
  const [abierta, setAbierta] = useState(false);
  useEffect(() => {
    const oir = (e: KeyboardEvent): void => {
      if (e.key !== '?' || e.defaultPrevented || !esAtajoDeApp(e)) return;
      e.preventDefault();
      setAbierta(true);
    };
    window.addEventListener('keydown', oir);
    return () => window.removeEventListener('keydown', oir);
  }, []);
  return (
    <ShortcutsModal
      open={abierta}
      title={translate(locale, 'shell.shortcuts.title')}
      groups={gruposDeAtajos(t)}
      onClose={() => setAbierta(false)}
    />
  );
}

/**
 * «Denunciar»: el vídeo, a quien lo publica y —con sesión— bloquearle. Un menú y no
 * tres botones: son acciones poco frecuentes junto a Compartir y Descargar.
 */
function Denunciar({
  t,
  video: v,
  moderacion,
  conSesion,
}: {
  t: T;
  video: Video;
  moderacion: Moderacion;
  conSesion: boolean;
}): JSX.Element {
  const nombre = v.owner.name || t('card.untitledOwner');
  return (
    <Dropdown
      align="end"
      label={t('report.action')}
      trigger={(props) => (
        <Button variant="secondary" leadingIcon={<Icon name="danger" size={16} />} {...props}>
          {t('report.action')}
        </Button>
      )}
    >
      {(cerrar) => (
        <>
          <MenuItem
            onClick={() => {
              cerrar();
              moderacion.denunciar({ kind: 'video', videoId: v.id });
            }}
          >
            {t('report.title.video')}
          </MenuItem>
          <MenuItem
            onClick={() => {
              cerrar();
              moderacion.denunciar({ kind: 'person', videoId: v.id, target: v.owner.sub, nombre });
            }}
          >
            {t('report.title.person', { name: nombre })}
          </MenuItem>
          {conSesion ? (
            <MenuItem
              danger
              onClick={() => {
                cerrar();
                void moderacion.bloquear(v.id, v.owner.sub, nombre);
              }}
            >
              {t('block.action', { name: nombre })}
            </MenuItem>
          ) : null}
        </>
      )}
    </Dropdown>
  );
}

function Metadatos({ t, locale, video: v }: { t: T; locale: Locale; video: Video }): JSX.Element {
  const partes: JSX.Element[] = [];
  if (v.status === 'live' && v.live?.started_at) {
    partes.push(
      <span>{t('watch.liveSince', { time: formatTime(locale, v.live.started_at) })}</span>,
    );
  } else {
    partes.push(<span>{t('watch.views', { count: v.views })}</span>);
    const fecha = v.published_at ?? v.created_at;
    partes.push(
      <time dateTime={fecha}>
        {v.kind === 'live'
          ? t('watch.recorded', { date: formatDate(locale, v.live?.started_at ?? fecha) })
          : t('watch.published', { date: formatDate(locale, fecha) })}
      </time>,
    );
  }
  partes.push(
    <span class="inline-flex items-center gap-1">
      <Icon name={ICONO_VISIBILIDAD[v.visibility]} size={12} />
      {t(`visibility.${v.visibility}`)}
    </span>,
  );
  // El punto va DELANTE de cada parte —también de la primera— en un hueco de ancho fijo,
  // y la fila se corre ese ancho a la izquierda: el que abre cada renglón cae fuera y lo
  // recorta el `overflow-hidden` del párrafo. Con el punto solo entre partes, en el
  // teléfono la fila partía y el segundo renglón empezaba por «· Organización».
  return (
    <span class="-ms-3.5 flex flex-wrap items-center">
      {partes.map((p, i) => (
        <span key={i} class="inline-flex items-center">
          <span aria-hidden="true" class="w-3.5 shrink-0 text-center">
            ·
          </span>
          {p}
        </span>
      ))}
    </span>
  );
}

function Descripcion({
  t,
  texto,
  saltar,
}: {
  t: T;
  texto: string;
  /** Sin él (en directo, o sin reproductor todavía) las marcas son texto. */
  saltar?: ((segundos: number) => void) | undefined;
}): JSX.Element {
  const [abierta, setAbierta] = useState(false);
  const larga = texto.length > 280 || texto.split('\n').length > 4;
  const capitulos = saltar ? capitulosDe(texto) : [];
  return (
    <div class="bg-bg-subtle border-border-subtle rounded-card border px-4 py-3">
      <p
        class={cx(
          'text-text text-sm break-words whitespace-pre-wrap',
          !abierta && larga && 'line-clamp-4',
        )}
      >
        <ConMarcas t={t} texto={texto} saltar={saltar} />
      </p>
      {larga ? (
        <button
          type="button"
          class="sytue-focus-ring text-text mt-1 inline-flex items-center rounded-sm text-sm font-semibold hover:underline pointer-coarse:min-h-[max(44px,2.75rem)]"
          aria-expanded={abierta}
          onClick={() => setAbierta(!abierta)}
        >
          {abierta ? t('watch.less') : t('watch.more')}
        </button>
      ) : null}
      {capitulos.length && saltar ? (
        <Capitulos t={t} capitulos={capitulos} saltar={saltar} />
      ) : null}
    </div>
  );
}

/** Lo que se ve en el sitio del reproductor mientras el vídeo no se puede ver. */
function Pendiente({
  t,
  video: v,
  poster,
}: {
  t: T;
  video: Video;
  poster: string | null;
}): JSX.Element {
  const clave =
    v.status === 'failed'
      ? 'failed'
      : v.status === 'scheduled'
        ? 'scheduled'
        : v.status === 'ended'
          ? 'ended'
          : v.status === 'uploading'
            ? 'uploading'
            : 'processing';
  const icono = clave === 'failed' ? 'warning' : clave === 'scheduled' ? 'clock' : 'video';
  return (
    <div class="border-border bg-surface-sunken rounded-card relative flex aspect-video items-center justify-center overflow-hidden border">
      {poster ? (
        <img src={poster} alt="" class="absolute inset-0 h-full w-full object-cover opacity-20" />
      ) : null}
      <div class="relative">
        <EmptyState
          illustration={
            clave === 'processing' || clave === 'uploading' ? (
              <Spinner size={32} />
            ) : (
              <Icon name={icono} size={40} />
            )
          }
          title={t(`watch.${clave}.title`)}
          description={t(`watch.${clave}.description`)}
          {...(clave === 'failed' && v.can.edit
            ? {
                action: (
                  <Button variant="secondary" href={ruta('/upload')}>
                    {t('nav.upload')}
                  </Button>
                ),
              }
            : {})}
        />
      </div>
    </div>
  );
}
