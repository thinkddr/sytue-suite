/**
 * «Fotos que se repiten»: ráfagas y reintentos del mismo momento, agrupados.
 *
 * SE PROPONE, NO SE EJECUTA. Cada grupo enseña sus fotos y quien mira elige con
 * cuál se queda; las demás van a la papelera, de donde todavía se recuperan.
 * «Quedarme con las sugeridas» pregunta antes con el número y se deshace entero: sin eso
 * es exactamente cómo se pierde la única foto buena de una ráfaga.
 *
 * El grupo desaparece de la lista al resolverlo, sin recargar: lo que queda en
 * pantalla son las decisiones que faltan. Descartar uno se recuerda en este dispositivo.
 */
import type { ComponentChildren, JSX } from 'preact';
import { useEffect, useMemo, useState } from 'preact/hooks';
import {
  Badge,
  Button,
  DURACION_DESHACER,
  EmptyState,
  enTandas,
  formatBytes,
  Icon,
  cx,
  useConfirm,
  useToast,
} from '@sytue/ui';
import type { SytueUser } from '@sytue/auth';
import { formatDateTime, type Locale } from '@sytue/i18n';
import {
  alaPapelera,
  duplicadas,
  guardarAjustesOrganizacion,
  obtenerAjustesOrganizacion,
  restaurar,
  textoAlternativo,
  urlDeVariante,
  type AjustesOrganizacion,
  type Foto,
  type GrupoRepetido,
} from '../client/photosApi.js';
import { useT, type T } from '../i18n/index.js';
import { textoDeFallo } from '../lib/fallo.js';
import { mejorDeGrupo } from '../lib/mejorRepetida.js';
import { claveDeGrupo, conDescarte, leerTextos, useApunte } from '../lib/personal.js';
import { Comparar } from './Comparar.js';
import { conAvisos, FalloDeCarga, useAvisoDeFallo } from './Fallo.js';
import { Cabecera, Marco, PAGINA } from './Marco.js';
import { Marcable, MenuDeOpciones } from './MenuDeOpciones.js';
import { EsqueletoDuplicadas } from './Esqueletos.js';

export const Duplicadas = conAvisos(Repetidas);

function Repetidas({
  locale,
  user,
  hubBaseUrl,
}: {
  locale: Locale;
  user: SytueUser;
  hubBaseUrl: string;
}): JSX.Element {
  const t = useT(locale);
  // Los grupos como llegaron, y aparte lo que se ha tirado: deshacer es sacarlo de ahí, y
  // el grupo vuelve a su sitio con sus fotos en su orden.
  const [recibidos, setRecibidos] = useState<GrupoRepetido[] | null>(null);
  const [tiradas, setTiradas] = useState<ReadonlySet<string>>(new Set());
  const [descartados, cambiarDescartados] = useApunte('repetidas-descartadas', user.id, leerTextos);
  const [conDescartados, setConDescartados] = useState(false);
  const [fallo, setFallo] = useState<unknown>(null);
  const avisarFallo = useAvisoDeFallo(locale);
  const toast = useToast();
  const { confirmar, dialogo } = useConfirm();
  const [trabajando, setTrabajando] = useState(false);
  /** El grupo que se mira lado a lado. */
  const [comparando, setComparando] = useState<Grupo | null>(null);
  const [ajustes, setAjustes] = useState<AjustesOrganizacion | null>(null);
  const [guardandoAjustes, setGuardandoAjustes] = useState(false);

  const cambiarExclusionLote = async (excluir: boolean) => {
    setGuardandoAjustes(true);
    try {
      const nuevos = await guardarAjustesOrganizacion(excluir);
      setAjustes(nuevos);
    } catch (e) {
      avisarFallo(e);
    } finally {
      setGuardandoAjustes(false);
    }
  };

  const cargar = () => {
    setFallo(null);
    duplicadas()
      .then((g) => {
        setTiradas(new Set());
        setRecibidos(g);
      })
      .catch(setFallo);
  };
  useEffect(() => {
    cargar();
    obtenerAjustesOrganizacion()
      .then(setAjustes)
      .catch(() => {});
  }, []);

  const todos = useMemo(
    () =>
      (recibidos ?? []).flatMap((g): Grupo[] => {
        const items = g.items.filter((f) => !tiradas.has(f.id));
        // Con una sola ya no se repite nada.
        return items.length > 1 ? [{ clave: claveDeGrupo(items.map((f) => f.id)), items }] : [];
      }),
    [recibidos, tiradas],
  );
  const grupos = todos.filter((g) => !descartados.includes(g.clave));
  const aparte = todos.filter((g) => descartados.includes(g.clave));

  /** A la papelera, con «Deshacer». De los grupos salen solo las que se tiraron de verdad. */
  const tirar = async (sobran: readonly Foto[]) => {
    if (trabajando || sobran.length === 0) return;
    setTrabajando(true);
    const { hechos, fallidos, errores } = await enTandas(sobran, (f) => alaPapelera(f.id));
    setTrabajando(false);
    const ids = hechos.map((f) => f.id);
    setTiradas((s) => new Set([...s, ...ids]));
    if (fallidos.length > 0)
      toast.notify({
        tone: 'danger',
        title: t('gallery.trashFailed', { count: fallidos.length }),
        description: textoDeFallo(locale, errores[0]),
      });
    if (ids.length === 0) return;
    toast.notify({
      tone: 'success',
      title: t('gallery.trashed', { count: ids.length }),
      duration: DURACION_DESHACER,
      action: {
        label: t('gallery.undo'),
        onClick: () =>
          void enTandas(ids, restaurar).then((v) => {
            const vueltas = new Set(v.hechos);
            setTiradas((s) => new Set([...s].filter((x) => !vueltas.has(x))));
            if (v.fallidos.length > 0)
              toast.notify({
                tone: 'danger',
                title: t('gallery.restoreFailed', { count: v.fallidos.length }),
              });
          }),
      },
    });
  };
  const quedarse = (grupo: Grupo, elegida: Foto) =>
    tirar(grupo.items.filter((f) => f.id !== elegida.id));
  const quedarseConLasSugeridas = async () => {
    const sobran = grupos.flatMap((g) => {
      const mejor = mejorDeGrupo(g.items);
      return g.items.filter((f) => f.id !== mejor?.id);
    });
    const si = await confirmar({
      mensaje: t('dup.keepAllConfirm', { count: sobran.length }),
      confirmLabel: t('dup.keepAllBest'),
      tone: 'danger',
    });
    if (si) await tirar(sobran);
  };

  const proponer = (clave: string) =>
    cambiarDescartados((antes) => antes.filter((c) => c !== clave));
  const descartar = (clave: string) => {
    cambiarDescartados((antes) => conDescarte(antes, clave));
    toast.notify({
      tone: 'success',
      title: t('dup.dismissed'),
      duration: DURACION_DESHACER,
      action: { label: t('gallery.undo'), onClick: () => proponer(clave) },
    });
  };

  return (
    <Marco
      user={user}
      hubBaseUrl={hubBaseUrl}
      locale={locale}
      title={t('dup.title')}
      activa="duplicates"
      cabecera={
        <Cabecera
          titulo={t('dup.title')}
          acciones={
            ajustes?.canManageAiBatch ? (
              <MenuDeOpciones rotulo={t('gallery.options')}>
                <Marcable
                  puesta={ajustes.excludeAiBatch}
                  disabled={guardandoAjustes}
                  onClick={() => void cambiarExclusionLote(!ajustes.excludeAiBatch)}
                >
                  {t('aiBatch.excludeOrg')}
                </Marcable>
              </MenuDeOpciones>
            ) : null
          }
        />
      }
    >
      <div class={cx(PAGINA, 'flex min-h-full flex-col')}>
        <p class="text-text-muted mb-4 max-w-2xl text-sm">{t('dup.explain')}</p>
        {ajustes?.excludeAiBatch ? (
          <p class="text-text-muted mb-4 text-xs">{t('aiBatch.excludedHint')}</p>
        ) : null}
        {fallo !== null ? (
          <FalloDeCarga locale={locale} fallo={fallo} alReintentar={cargar} />
        ) : recibidos === null ? (
          <EsqueletoDuplicadas />
        ) : (
          <>
            {grupos.length === 0 ? (
              <EmptyState
                class="flex-1"
                title={t('dup.empty.title')}
                description={t('dup.empty.description')}
                spot="emptyPhotos"
              />
            ) : (
              <>
                <div class="mb-3 flex flex-wrap items-center justify-between gap-2">
                  <p role="status" class="text-text-muted text-sm">
                    {t('dup.count', { count: grupos.length })}
                  </p>
                  {grupos.length > 1 ? (
                    <Button
                      variant="secondary"
                      size="sm"
                      leadingIcon={<Icon name="check" />}
                      disabled={trabajando}
                      onClick={() => void quedarseConLasSugeridas()}
                    >
                      {t('dup.keepAllBest')}
                    </Button>
                  ) : null}
                </div>
                <ul class="flex flex-col gap-6">
                  {grupos.map((g) => (
                    <GrupoDeRepetidas
                      key={g.clave}
                      t={t}
                      locale={locale}
                      grupo={g}
                      trabajando={trabajando}
                      alComparar={() => setComparando(g)}
                      alQuedarse={(f) => void quedarse(g, f)}
                    >
                      <Button
                        variant="ghost"
                        size="sm"
                        leadingIcon={<Icon name="dosPaginas" />}
                        disabled={trabajando}
                        onClick={() => setComparando(g)}
                      >
                        {t('gallery.compare')}
                      </Button>
                      <Button
                        variant="ghost"
                        size="sm"
                        leadingIcon={<Icon name="close" />}
                        disabled={trabajando}
                        onClick={() => descartar(g.clave)}
                      >
                        {t('dup.dismiss')}
                      </Button>
                      <p class="text-text-subtle text-xs">
                        {t('dup.trashRest', { count: g.items.length - 1 })}
                      </p>
                    </GrupoDeRepetidas>
                  ))}
                </ul>
              </>
            )}
            {aparte.length > 0 ? (
              <div class="mt-6 flex flex-col items-start gap-4">
                <Button
                  variant="ghost"
                  size="sm"
                  aria-expanded={conDescartados}
                  onClick={() => setConDescartados((v) => !v)}
                >
                  {conDescartados
                    ? t('dup.hideDismissed')
                    : t('dup.showDismissed', { count: aparte.length })}
                </Button>
                {conDescartados ? (
                  <ul class="flex w-full flex-col gap-6">
                    {aparte.map((g) => (
                      <GrupoDeRepetidas key={g.clave} t={t} locale={locale} grupo={g}>
                        <Button
                          variant="secondary"
                          size="sm"
                          leadingIcon={<Icon name="undo" />}
                          onClick={() => proponer(g.clave)}
                        >
                          {t('dup.restoreGroup')}
                        </Button>
                      </GrupoDeRepetidas>
                    ))}
                  </ul>
                ) : null}
              </div>
            ) : null}
          </>
        )}
        {comparando !== null ? (
          <Comparar
            t={t}
            locale={locale}
            fotos={comparando.items}
            alCerrar={() => setComparando(null)}
            alQuedarse={(_, sobran) => {
              setComparando(null);
              void tirar(sobran);
            }}
          />
        ) : null}
        {dialogo}
      </div>
    </Marco>
  );
}

/** Un grupo con las fotos que quedan de él y el nombre con el que se descarta. */
interface Grupo {
  clave: string;
  items: readonly Foto[];
}

/**
 * Un grupo: cada foto con lo que hace falta para decidir (tamaño, peso y la hora con
 * segundos, que son de la misma ráfaga) y debajo sus mandos. Sin `alQuedarse`, está
 * descartado y solo se enseña.
 */
function GrupoDeRepetidas({
  t,
  locale,
  grupo,
  trabajando = false,
  alComparar,
  alQuedarse,
  children,
}: {
  t: T;
  locale: Locale;
  grupo: Grupo;
  trabajando?: boolean;
  alComparar?: () => void;
  alQuedarse?: (elegida: Foto) => void;
  children: ComponentChildren;
}): JSX.Element {
  const mejor = alQuedarse ? mejorDeGrupo(grupo.items)?.id : undefined;
  return (
    <li class="border-border rounded-md border p-3">
      <ul class="flex flex-wrap gap-3">
        {grupo.items.map((f) => {
          const imagen = (
            <img
              src={urlDeVariante(f.id, 'miniatura')}
              alt={alComparar ? '' : textoAlternativo(f)}
              width={f.width}
              height={f.height}
              loading="lazy"
              decoding="async"
              class="bg-bg-subtle h-40 w-40 rounded-sm object-cover"
            />
          );
          return (
            <li key={f.id} class="relative w-40">
              {alComparar ? (
                <button
                  type="button"
                  aria-haspopup="dialog"
                  aria-label={`${t('gallery.compare')}: ${textoAlternativo(f)}`}
                  disabled={trabajando}
                  class="sytue-focus-ring block cursor-pointer rounded-sm"
                  onClick={alComparar}
                >
                  {imagen}
                </button>
              ) : (
                imagen
              )}
              {f.id === mejor ? (
                <Badge tone="info" class="absolute start-1 top-1 shadow-[var(--shadow-xs)]">
                  {t('dup.best')}
                </Badge>
              ) : null}
              <p class="text-text-muted mt-1 text-xs tabular-nums">
                {f.width} × {f.height} · {formatBytes(locale, f.sizeBytes)}
                <br />
                {formatDateTime(locale, f.takenAt, { dateStyle: 'medium', timeStyle: 'medium' })}
              </p>
              {alQuedarse ? (
                <Button
                  variant={f.id === mejor ? 'primary' : 'secondary'}
                  size="sm"
                  class={cx('mt-2 w-full', trabajando && 'opacity-60')}
                  disabled={trabajando}
                  onClick={() => alQuedarse(f)}
                >
                  {t('dup.keep')}
                </Button>
              ) : null}
            </li>
          );
        })}
      </ul>
      <div class="mt-2 flex flex-wrap items-center gap-2">{children}</div>
    </li>
  );
}
