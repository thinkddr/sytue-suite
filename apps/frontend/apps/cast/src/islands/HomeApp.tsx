/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Inicio (/cast/): mis vídeos, los directos en curso de la organización, lo último
 * de la organización y lo que me han compartido otras personas. Los botones Subir
 * y Emitir arriba; en el móvil, Subir es además el botón flotante.
 */
import type { JSX } from 'preact';
import { useEffect, useState } from 'preact/hooks';
import {
  Button,
  EmptyState,
  Icon,
  IconButton,
  Input,
  Select,
  marcarAppLista,
  useSondeo,
} from '@sytue/ui';
import { CabeceraDePagina } from '../components/Cabecera.js';
import type { Locale } from '@sytue/i18n';
import type { SytueUser } from '@sytue/auth';
import { MatrixStorageGate } from '@sytue/shell/vault';
import { useT, type T } from '../i18n/index.js';
import { Marco } from '../components/Marco.js';
import { CargandoRejilla, Fallo, REJILLA, useEnLinea } from '../components/Estados.js';
import { VideoCard, useVistos } from '../components/VideoCard.js';
import { useDespues } from '../components/Despues.js';
import { BarraDeSeleccion } from '../components/BarraDeSeleccion.js';
import { biblioteca, compartidos } from '../client/castApi.js';
import { videosPorId } from '../client/porId.js';
import { ORDENES, SIN_FILTRO, ordenarVideos, type Filtro } from '../lib/mios.js';
import { empezados, guardar, leer, olvidar } from '../lib/reanudar.js';
import { tipoDeFallo, type TipoDeFallo } from '../lib/fallo.js';
import { ruta } from '../lib/rutas.js';
import { VISIBILIDADES, type Pagina, type Video } from '../lib/tipos.js';

interface Props {
  locale: Locale;
  user: SytueUser;
  hubBaseUrl: string;
}

interface Datos {
  mios: Pagina;
  directos: Video[];
  org: Video[];
  compartidos: Video[];
}

export function HomeApp(props: Props): JSX.Element {
  return (
    <MatrixStorageGate
      actor={props.user.id}
      tenant={props.user.tenant}
      locale={props.locale}
      product="cast"
    >
      <HomeAppBody {...props} />
    </MatrixStorageGate>
  );
}

function HomeAppBody({ locale, user, hubBaseUrl }: Props): JSX.Element {
  const t = useT(locale);
  const enLinea = useEnLinea();
  const visto = useVistos(user.id);
  const [datos, setDatos] = useState<Datos | null>(null);
  const [fallo, setFallo] = useState<TipoDeFallo | null>(null);
  const [q, setQ] = useState('');
  const [mas, setMas] = useState(false);
  const [filtro, setFiltro] = useState<Filtro>(SIN_FILTRO);
  // Lo elegido en «Mis vídeos» (por id); null, no se está eligiendo.
  const [elegidos, setElegidos] = useState<ReadonlySet<string> | null>(null);
  const [cola, ponerCola] = useDespues(user.id);
  const [aMedias, setAMedias] = useState<string[]>([]);
  useEffect(
    () => setAMedias(empezados(leer(user.id), Date.now()).slice(0, MAX_A_MEDIAS)),
    [user.id],
  );
  const olvidarPunto = (ids: readonly string[]): void => {
    guardar(user.id, ids.reduce(olvidar, leer(user.id)));
    setAMedias((x) => x.filter((id) => !ids.includes(id)));
  };
  const seguir = usePorId(aMedias, olvidarPunto);
  // De ocho en ocho: cada ficha es una petición.
  const [todaLaCola, setTodaLaCola] = useState(false);
  const despues = usePorId(todaLaCola ? cola : cola.slice(0, MAX_A_MEDIAS), (ids) =>
    ponerCola(cola.filter((id) => !ids.includes(id))),
  );

  const cargar = async (): Promise<void> => {
    setFallo(null);
    try {
      const [mios, directos, org, comp] = await Promise.all([
        biblioteca('mine', q.trim() ? { q: q.trim() } : {}),
        biblioteca('org', { status: 'live' }),
        biblioteca('org', { status: 'ready' }),
        compartidos().catch(() => ({ videos: [] })),
      ]);
      setDatos({
        mios,
        directos: directos.videos,
        // Lo de la organización que no es mío: lo mío ya está arriba.
        org: org.videos.filter((v) => v.owner.sub !== user.id).slice(0, 8),
        compartidos: comp.videos,
      });
    } catch (e) {
      setFallo(tipoDeFallo(e, navigator.onLine));
    }
  };

  // La búsqueda va al servicio (`q`), con un respiro para no preguntar por letra.
  useEffect(() => {
    const id = setTimeout(() => void cargar(), q ? 250 : 0);
    return () => clearTimeout(id);
    // oxlint-disable-next-line react-hooks/exhaustive-deps
  }, [q]);

  // `sytue:app-ready`: la portada ya enseña sus vídeos (o por qué no). Lo que se
  // presupuesta en vez del LCP y lo que espera la bóveda para abrirse detrás.
  useEffect(() => {
    if (datos || fallo || !enLinea) marcarAppLista();
  }, [datos, fallo, enLinea]);

  // Lo que se procesa o está en directo cambia solo: se refresca cada 20 s.
  const hayVivo =
    datos?.mios.videos.some((v) =>
      ['uploading', 'processing', 'live', 'scheduled'].includes(v.status),
    ) || Boolean(datos?.directos.length);
  // Eligiendo varios, no: la lista cambiaría debajo del dedo.
  useSondeo(() => void cargar(), 20_000, Boolean(hayVivo) && enLinea && !elegidos);

  const masMios = async (): Promise<void> => {
    if (!datos?.mios.next_cursor) return;
    setMas(true);
    try {
      const p = await biblioteca('mine', {
        cursor: datos.mios.next_cursor,
        ...(q.trim() ? { q: q.trim() } : {}),
      });
      setDatos({
        ...datos,
        mios: {
          videos: [...datos.mios.videos, ...p.videos],
          ...(p.next_cursor ? { next_cursor: p.next_cursor } : {}),
        },
      });
    } finally {
      setMas(false);
    }
  };

  const mios = datos ? ordenarVideos(datos.mios.videos, filtro, locale) : [];
  const filtrado = filtro.estado !== '' || filtro.visibilidad !== '';
  const elegir = (id: string): void =>
    setElegidos((x) => {
      const nuevo = new Set(x);
      if (!nuevo.delete(id)) nuevo.add(id);
      return nuevo;
    });

  const vacio =
    datos &&
    !q &&
    seguir.length === 0 &&
    despues.length === 0 &&
    datos.mios.videos.length === 0 &&
    datos.directos.length === 0 &&
    datos.org.length === 0 &&
    datos.compartidos.length === 0;

  return (
    <Marco user={user} hubBaseUrl={hubBaseUrl} locale={locale} activa="home" fab>
      {/* La cabecera va A SANGRE, fuera de la caja centrada: de borde a borde de la hoja
          y con su filete entero, como la de Mail o Drive y como la nativa. Dentro de la
          caja era una franja con sangría propia —el título 16 px más adentro que las
          secciones— y un filete que se quedaba corto por los dos lados. */}
      <CabeceraDePagina
        level={1}
        title={t('home.title')}
        // «Subir» ya no va aquí: es el «+» flotante de `Marco`, en todos los anchos.
        actions={
          <div class="hidden gap-2 sm:flex">
            <Button
              variant="secondary"
              href={ruta('/studio')}
              leadingIcon={<Icon name="emitir" size={16} />}
            >
              {t('nav.studio')}
            </Button>
          </div>
        }
      />
      <div class="mx-auto flex w-full max-w-[1280px] flex-col gap-8 px-4 py-6 sm:px-6">
        {!enLinea && !datos ? (
          <Fallo t={t} tipo="offline" reintentar={() => void cargar()} />
        ) : fallo && !datos ? (
          <Fallo t={t} tipo={fallo} reintentar={() => void cargar()} />
        ) : !datos ? (
          <CargandoRejilla etiqueta={t('player.loading')} />
        ) : vacio ? (
          <EmptyState
            spot="spotUpload"
            title={t('home.empty.title')}
            description={t('home.empty.description')}
            action={
              <div class="flex flex-wrap justify-center gap-2">
                <Button
                  variant="primary"
                  href={ruta('/upload')}
                  leadingIcon={<Icon name="upload" size={16} />}
                >
                  {t('nav.upload')}
                </Button>
                <Button
                  variant="secondary"
                  href={ruta('/studio')}
                  leadingIcon={<Icon name="emitir" size={16} />}
                >
                  {t('nav.studio')}
                </Button>
              </div>
            }
          />
        ) : (
          <>
            {datos.directos.length ? (
              <Seccion t={t} titulo={t('home.liveNow')}>
                <div class={REJILLA}>
                  {datos.directos.map((v) => (
                    <VideoCard key={v.id} t={t} locale={locale} video={v} visto={visto(v.id)} />
                  ))}
                </div>
              </Seccion>
            ) : null}

            {/* Lo de este dispositivo, delante de lo demás: es lo que se venía a hacer. */}
            {seguir.length ? (
              <Seccion t={t} titulo={t('home.continue')}>
                <div class={REJILLA}>
                  {seguir.map((v) => (
                    <VideoCard
                      key={v.id}
                      t={t}
                      locale={locale}
                      video={v}
                      visto={visto(v.id)}
                      accion={
                        <IconButton
                          label={t('home.forget', { title: v.title })}
                          tone="media"
                          class="absolute top-2 right-2 opacity-0 group-hover/tarjeta:opacity-100 focus-visible:opacity-100 pointer-coarse:opacity-100"
                          onClick={() => olvidarPunto([v.id])}
                        >
                          <Icon name="close" size={18} />
                        </IconButton>
                      }
                    />
                  ))}
                </div>
              </Seccion>
            ) : null}
            {despues.length ? (
              <Seccion t={t} titulo={t('later.title')}>
                <div class={REJILLA}>
                  {despues.map((v) => (
                    <VideoCard
                      key={v.id}
                      t={t}
                      locale={locale}
                      video={v}
                      visto={visto(v.id)}
                      persona={user.id}
                    />
                  ))}
                </div>
                {!todaLaCola && cola.length > MAX_A_MEDIAS ? (
                  <Button
                    variant="secondary"
                    class="self-center"
                    onClick={() => setTodaLaCola(true)}
                  >
                    {t('home.more')}
                  </Button>
                ) : null}
              </Seccion>
            ) : null}

            <Seccion
              t={t}
              titulo={t('home.mine')}
              acciones={
                <div class="w-full sm:w-64">
                  <Input
                    type="search"
                    value={q}
                    aria-label={t('home.search')}
                    placeholder={t('home.search')}
                    leadingIcon={<Icon name="search" size={16} />}
                    onInput={(e) => setQ(e.currentTarget.value)}
                    class="w-full"
                  />
                </div>
              }
            >
              {datos.mios.videos.length === 0 ? null : elegidos ? (
                <BarraDeSeleccion
                  t={t}
                  locale={locale}
                  videos={mios}
                  elegidos={elegidos}
                  elegir={setElegidos}
                  terminar={() => setElegidos(null)}
                  alCambiar={() => void cargar()}
                />
              ) : (
                <div class="flex flex-wrap items-center gap-2">
                  <Select
                    aria-label={t('sort.label')}
                    value={filtro.orden}
                    onChange={(e) =>
                      setFiltro({ ...filtro, orden: e.currentTarget.value as Filtro['orden'] })
                    }
                    class="min-w-0 max-sm:flex-[1_1_9rem]"
                  >
                    {ORDENES.map((o) => (
                      <option key={o} value={o}>
                        {t(`sort.${o}`)}
                      </option>
                    ))}
                  </Select>
                  <Select
                    aria-label={t('filter.status')}
                    value={filtro.estado}
                    onChange={(e) =>
                      setFiltro({ ...filtro, estado: e.currentTarget.value as Filtro['estado'] })
                    }
                    class="min-w-0 max-sm:flex-[1_1_9rem]"
                  >
                    <option value="">{t('filter.anyStatus')}</option>
                    {/* Solo los que hay: ofrecer «Con error» sin ninguno es un callejón. */}
                    {[
                      ...new Set([
                        ...datos.mios.videos.map((v) => v.status),
                        ...(filtro.estado ? [filtro.estado] : []),
                      ]),
                    ].map((e) => (
                      <option key={e} value={e}>
                        {t(`status.${e}`)}
                      </option>
                    ))}
                  </Select>
                  <Select
                    aria-label={t('visibility.label')}
                    value={filtro.visibilidad}
                    onChange={(e) =>
                      setFiltro({
                        ...filtro,
                        visibilidad: e.currentTarget.value as Filtro['visibilidad'],
                      })
                    }
                    class="min-w-0 max-sm:flex-[1_1_9rem]"
                  >
                    <option value="">{t('filter.anyVisibility')}</option>
                    {VISIBILIDADES.map((v) => (
                      <option key={v} value={v}>
                        {t(`visibility.${v}`)}
                      </option>
                    ))}
                  </Select>
                  <Button
                    variant="ghost"
                    leadingIcon={<Icon name="check" size={16} />}
                    onClick={() => setElegidos(new Set())}
                    class="sm:ml-auto"
                  >
                    {t('select.start')}
                  </Button>
                </div>
              )}
              {datos.mios.next_cursor && (filtrado || filtro.orden !== 'recientes') ? (
                <p class="text-text-muted text-xs">{t('filter.partial')}</p>
              ) : null}
              {datos.mios.videos.length === 0 ? (
                <p class="text-text-muted text-sm">
                  {q ? t('home.noMatch', { query: q }) : t('home.empty.description')}
                </p>
              ) : mios.length === 0 ? (
                <EmptyState
                  compact
                  title={t('filter.noMatch')}
                  action={
                    <Button
                      variant="secondary"
                      size="sm"
                      onClick={() => setFiltro({ ...SIN_FILTRO, orden: filtro.orden })}
                    >
                      {t('filter.clear')}
                    </Button>
                  }
                />
              ) : (
                <div class={REJILLA}>
                  {mios.map((v) => (
                    <VideoCard
                      key={v.id}
                      t={t}
                      locale={locale}
                      video={v}
                      visto={visto(v.id)}
                      persona={user.id}
                      seleccion={
                        elegidos
                          ? { marcada: elegidos.has(v.id), alternar: () => elegir(v.id) }
                          : null
                      }
                      propia
                    />
                  ))}
                </div>
              )}
              {datos.mios.next_cursor ? (
                <Button
                  variant="secondary"
                  class="self-center"
                  loading={mas}
                  onClick={() => void masMios()}
                >
                  {t('home.more')}
                </Button>
              ) : null}
            </Seccion>

            {datos.compartidos.length ? (
              <Seccion t={t} titulo={t('home.shared')}>
                <div class={REJILLA}>
                  {datos.compartidos.map((v) => (
                    <VideoCard
                      key={v.id}
                      t={t}
                      locale={locale}
                      video={v}
                      visto={visto(v.id)}
                      persona={user.id}
                    />
                  ))}
                </div>
              </Seccion>
            ) : null}

            {datos.org.length ? (
              <Seccion t={t} titulo={t('home.org')}>
                <div class={REJILLA}>
                  {datos.org.map((v) => (
                    <VideoCard
                      key={v.id}
                      t={t}
                      locale={locale}
                      video={v}
                      visto={visto(v.id)}
                      persona={user.id}
                    />
                  ))}
                </div>
              </Seccion>
            ) : null}
          </>
        )}
      </div>
    </Marco>
  );
}

/** Los que caben en «Seguir viendo»: dos filas; más atrás ya no es «seguir». */
const MAX_A_MEDIAS = 8;

/**
 * Las fichas de esos vídeos, en su orden. Los que ya no existen o ya no se pueden ver se
 * olvidan sin decir nada; mientras llegan, o sin red, la fila simplemente no está.
 */
function usePorId(ids: readonly string[], olvidarEsos: (ids: string[]) => void): Video[] {
  const [fichas, setFichas] = useState<ReadonlyMap<string, Video>>(new Map());
  const faltan = ids.filter((id) => !fichas.has(id));
  const clave = faltan.join();
  useEffect(() => {
    if (!clave) return undefined;
    let vivo = true;
    void videosPorId(clave.split(',')).then(({ videos, perdidos }) => {
      if (!vivo) return;
      if (videos.length) {
        setFichas((x) => new Map([...x, ...videos.map((v) => [v.id, v] as const)]));
      }
      if (perdidos.length) olvidarEsos(perdidos);
    });
    return () => {
      vivo = false;
    };
    // Solo cuando falta alguno: `olvidarEsos` se rehace en cada render.
    // oxlint-disable-next-line react-hooks/exhaustive-deps
  }, [clave]);
  return ids.flatMap((id) => fichas.get(id) ?? []);
}

function Seccion({
  titulo,
  acciones,
  children,
}: {
  t: T;
  titulo: string;
  acciones?: JSX.Element;
  children: JSX.Element | (JSX.Element | null)[] | null;
}): JSX.Element {
  return (
    <section class="flex flex-col gap-4">
      <div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
        <h2 class="sytue-h4 text-text">{titulo}</h2>
        {acciones ?? null}
      </div>
      {children}
    </section>
  );
}
