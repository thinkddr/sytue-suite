/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * «Mis bases»: la lista de bases a las que se tiene acceso y el alta de una nueva.
 * La búsqueda filtra en el navegador (la lista ya está entera) por nombre y
 * descripción con la regla `plegar` de la suite: «cafe» encuentra «Café». Las favoritas y
 * el orden (por fecha o por nombre) son de quien mira y de su dispositivo.
 *
 * Una base nueva puede nacer de una plantilla: sus tablas se crean detrás, una a una
 * (`lib/plantillas.ts`); si algo falla a medias, la base se queda y se dice.
 */
import type { JSX } from 'preact';
import { useCallback, useEffect, useMemo, useState } from 'preact/hooks';
import { MatrixStorageGate } from '@sytue/shell/vault';
import {
  Badge,
  Button,
  CardIcon,
  EmptyState,
  FieldGroup,
  Icon,
  Input,
  Select,
  Skeleton,
  IconButton,
  marcarAppLista,
} from '@sytue/ui';
import { formatDate, type Locale } from '@sytue/i18n';
import type { SytueUser } from '@sytue/auth';
import type { BasesBase } from '@sytue/api-clients/bases';
import { Marco } from '../components/Marco.js';
import { useT } from '../i18n/index.js';
import { cliente, mensajeDeError } from '../lib/api.js';
import { filtrarBases, ordenarBases } from '../lib/actividad.js';
import { tonoDeBase } from '../lib/aspecto.js';
import {
  crearPlantilla,
  PLANTILLAS,
  ROTULO_DE_PLANTILLA,
  type Plantilla,
} from '../lib/plantillas.js';
import {
  alternarEn,
  generalesDe,
  guardarGenerales,
  leerGenerales,
  type OrdenBases,
  type RecuerdosGenerales,
} from '../lib/recuerdos.js';
import { CopiaAMedias } from '../lib/copiar.js';
import { ruta } from '../lib/rutas.js';

interface Props {
  locale: Locale;
  user: SytueUser;
  hubBaseUrl: string;
}

/** El fallo del servicio que hay detrás de una plantilla a medias. */
const causaDe = (e: unknown): unknown => (e instanceof CopiaAMedias ? e.causa : e);

export function BasesApp(props: Props): JSX.Element {
  return (
    <MatrixStorageGate
      actor={props.user.id}
      tenant={props.user.tenant}
      locale={props.locale}
      product="bases"
    >
      <BasesAppBody {...props} />
    </MatrixStorageGate>
  );
}

function BasesAppBody({ locale, user, hubBaseUrl }: Props): JSX.Element {
  const t = useT(locale);
  const [bases, setBases] = useState<BasesBase[]>([]);
  const [cargando, setCargando] = useState(true);
  const [error, setError] = useState('');
  const [nombre, setNombre] = useState('');
  const [creando, setCreando] = useState(false);
  const [permiso, setPermiso] = useState('*');
  const [soloFavoritas, setSoloFavoritas] = useState(false);
  const filtrado = permiso !== '*' || soloFavoritas;
  const [q, setQ] = useState('');
  const [plantilla, setPlantilla] = useState<Plantilla | ''>('');
  const [generales, setGenerales] = useState(() => generalesDe(null));
  const vistas = useMemo(() => {
    const favoritas = new Set(generales.favoritas);
    return ordenarBases(
      filtrarBases(bases, q).filter(
        (b) =>
          (permiso === '*' || (b.role ?? '') === permiso) &&
          (!soloFavoritas || favoritas.has(b.id)),
      ),
      generales.favoritas,
      generales.orden,
    );
  }, [bases, q, generales, permiso, soloFavoritas]);

  // Al montar y no al pintar en el servidor, que no tiene almacenamiento.
  useEffect(() => setGenerales(leerGenerales(user.id)), [user.id]);
  const recordar = (parcial: Partial<RecuerdosGenerales>): void => {
    const nuevos = { ...generales, ...parcial };
    setGenerales(nuevos);
    guardarGenerales(user.id, nuevos);
  };

  const cargar = useCallback(async () => {
    setCargando(true);
    setError('');
    try {
      setBases(await cliente().listBases());
    } catch (e) {
      setError(mensajeDeError(e, t));
    } finally {
      setCargando(false);
    }
  }, [t]);

  useEffect(() => {
    void cargar();
  }, [cargar]);

  // `sytue:app-ready`: la lista de bases ya está pintada (o su fallo). Lo que se
  // presupuesta en vez del LCP y lo que espera la bóveda para abrirse detrás.
  useEffect(() => {
    if (!cargando) marcarAppLista();
  }, [cargando]);

  async function crear(e: Event): Promise<void> {
    e.preventDefault();
    const limpio = nombre.trim();
    if (!limpio || creando) return;
    setCreando(true);
    setError('');
    try {
      const b = await cliente().createBase(limpio);
      if (plantilla) {
        try {
          await crearPlantilla(cliente(), b.id, plantilla, t);
        } catch (err) {
          await cargar();
          setNombre('');
          setError(`${t('template.partial', { name: limpio })} ${mensajeDeError(causaDe(err), t)}`);
          setCreando(false);
          return;
        }
      }
      window.location.assign(ruta(`/base/${b.id}`));
    } catch (err) {
      setError(mensajeDeError(err, t));
      setCreando(false);
    }
  }

  return (
    <Marco user={user} hubBaseUrl={hubBaseUrl} locale={locale} activa="bases">
      <div class="mx-auto flex max-w-4xl flex-col gap-6 p-4 md:p-6">
        <h1 class="text-text text-2xl font-semibold">{t('bases.title')}</h1>

        <form
          class="border-border-subtle flex flex-wrap items-end gap-3 border-b pb-6"
          onSubmit={(e) => void crear(e)}
        >
          <FieldGroup label={t('bases.newName')} htmlFor="nueva-base" class="min-w-0 flex-1">
            <Input
              id="nueva-base"
              value={nombre}
              maxLength={120}
              autoComplete="off"
              onInput={(e) => setNombre(e.currentTarget.value)}
            />
          </FieldGroup>
          <FieldGroup label={t('template.label')} htmlFor="plantilla-base" class="max-sm:w-full">
            <Select
              id="plantilla-base"
              value={plantilla}
              onChange={(e) => setPlantilla(e.currentTarget.value as Plantilla | '')}
            >
              <option value="">{t('template.none')}</option>
              {PLANTILLAS.map((x) => (
                <option key={x} value={x}>
                  {t(ROTULO_DE_PLANTILLA[x])}
                </option>
              ))}
            </Select>
          </FieldGroup>
          <Button
            type="submit"
            leadingIcon={<Icon name="plus" size={16} />}
            loading={creando}
            disabled={!nombre.trim()}
          >
            {t('bases.create')}
          </Button>
        </form>

        {error ? (
          <p role="alert" class="text-danger-text text-sm">
            {error}
            {!cargando && !bases.length && (
              <Button variant="secondary" onClick={() => void cargar()}>
                {t('report.retry')}
              </Button>
            )}
          </p>
        ) : null}

        <section aria-labelledby="lista-bases" aria-busy={cargando}>
          <h2 id="lista-bases" class="sr-only">
            {t('bases.listLabel')}
          </h2>
          {cargando ? (
            <div class="flex flex-col gap-2">
              <Skeleton height="5rem" />
              <Skeleton height="5rem" />
            </div>
          ) : bases.length === 0 && !error ? (
            <EmptyState
              icon="database"
              title={t('bases.empty.title')}
              description={t('bases.empty.body')}
            />
          ) : (
            <div class="flex flex-col gap-3">
              {bases.length > 1 || q || filtrado ? (
                <div role="search" class="flex flex-wrap items-center gap-2">
                  <Input
                    class="min-w-0 flex-1 basis-56"
                    type="search"
                    value={q}
                    aria-label={t('bases.search')}
                    placeholder={t('bases.search')}
                    leadingIcon={<Icon name="search" size={16} />}
                    onInput={(e) => setQ(e.currentTarget.value)}
                  />
                  <Select
                    class="w-auto"
                    aria-label={t('bases.order')}
                    value={generales.orden}
                    onChange={(e) => recordar({ orden: e.currentTarget.value as OrdenBases })}
                  >
                    <option value="fecha">{t('bases.order.date')}</option>
                    <option value="nombre">{t('bases.order.name')}</option>
                  </Select>
                  <Select
                    class="w-auto"
                    aria-label={t('share.role')}
                    value={permiso}
                    onChange={(e) => setPermiso(e.currentTarget.value)}
                  >
                    <option value="*">{t('share.role')}</option>
                    {(['owner', 'editor', 'commenter', 'viewer'] as const).map((r) => (
                      <option key={r} value={r}>
                        {t(`role.${r}`)}
                      </option>
                    ))}
                    <option value="">{t('bases.partial')}</option>
                  </Select>
                  <Button
                    variant="ghost"
                    aria-pressed={soloFavoritas}
                    aria-label={t('bases.favoritesOnly')}
                    onClick={() => setSoloFavoritas(!soloFavoritas)}
                  >
                    {soloFavoritas ? '♥' : '♡'} {t('bases.favoritesOnly')}
                  </Button>
                  <span class="text-text-muted text-sm" role="status">
                    {vistas.length} / {bases.length}
                  </span>
                  {(q || filtrado) && (
                    <Button
                      variant="ghost"
                      onClick={() => {
                        setQ('');
                        setSoloFavoritas(false);
                        setPermiso('*');
                      }}
                    >
                      {t('report.clearSelection')}
                    </Button>
                  )}
                </div>
              ) : null}
              {vistas.length === 0 && (q.trim() || filtrado) ? (
                <p role="status" class="text-text-muted text-sm">
                  {q.trim() ? t('bases.noMatches', { q: q.trim() }) : t('grid.noMatches')}
                </p>
              ) : null}
              <ul class="flex flex-col gap-2">
                {vistas.map((b) => (
                  // El corazón va al lado del enlace, no dentro: un botón en un enlace no
                  // se puede pulsar con el teclado sin seguirlo.
                  <li key={b.id} class="relative">
                    <a
                      href={ruta(`/base/${b.id}`)}
                      class="border-border bg-surface hover:bg-bg-subtle sytue-focus-ring flex w-full min-w-0 items-center gap-3 rounded-lg border p-4 pe-14"
                    >
                      <CardIcon tone={tonoDeBase(b.id)} class="h-10 w-10 rounded-lg">
                        <Icon name="database" size={20} />
                      </CardIcon>
                      <span class="flex min-w-0 flex-1 flex-col gap-1">
                        <span class="text-text truncate font-semibold" title={b.name}>
                          {b.name}
                        </span>
                        {b.description ? (
                          <span class="text-text-muted line-clamp-2 text-sm" title={b.description}>
                            {b.description}
                          </span>
                        ) : null}
                        <span class="text-text-muted text-sm">
                          {t('bases.updated', { date: formatDate(locale, b.updated_at) })}
                          {b.host_org ? ` · ${t('bases.external', { org: b.host_org })}` : ''}
                        </span>
                      </span>
                      <Badge tone={b.role === 'owner' ? 'primary' : 'neutral'} class="shrink-0">
                        {b.role ? t(`role.${b.role}`) : t('bases.partial')}
                      </Badge>
                    </a>
                    <IconButton
                      class="absolute end-2 top-1/2 -translate-y-1/2"
                      label={t('bases.favorite', { name: b.name })}
                      showTitle
                      aria-pressed={generales.favoritas.includes(b.id)}
                      onClick={() => recordar({ favoritas: alternarEn(generales.favoritas, b.id) })}
                    >
                      <Icon
                        name="corazon"
                        size={18}
                        class={
                          generales.favoritas.includes(b.id)
                            ? 'text-primary-text fill-current'
                            : 'text-text-muted'
                        }
                      />
                    </IconButton>
                  </li>
                ))}
              </ul>
            </div>
          )}
        </section>
      </div>
    </Marco>
  );
}
