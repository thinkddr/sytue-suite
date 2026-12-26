/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * VersionsDialog — historial de versiones de un fichero de Sytue Drive. Lista las
 * versiones (la ACTUAL primero, luego las archivadas más nueva primero) con su
 * autor, fecha y tamaño, y permite «Descargar esta versión» y «Restaurar» (hace
 * actual una versión anterior de forma NO destructiva: la actual pasa a ser una
 * versión más). Antes de restaurar se confirma EN LA FILA diciendo la consecuencia
 * real (qué contenido queda vivo y qué no se pierde). El presentador privado usa
 * sólo su repositorio verificado y cancela sus trabajos al cerrar el diálogo.
 * La vista antigua conserva el BFF con cookie httpOnly y sus restricciones de
 * permisos; un fallo del repositorio privado nunca activa esa ruta.
 *
 * Idioma: lo publica <SytueShell> en el contexto de i18n a partir del locale que
 * negoció el servidor; aquí solo se LEE (`useI18n`), nunca se detecta. Este
 * diálogo lo monta el explorador —no una página—, y por eso no llega por props.
 */
import { useCallback, useEffect, useRef, useState } from 'preact/hooks';
import {
  Button,
  Modal,
  Spinner,
  EmptyState,
  InlineHelp,
  VersionList,
  formatVersionDate,
  useToast,
  cx,
  withBase,
} from '@sytue/ui';
import { useI18n } from '@sytue/i18n/preact';
import { avisoDeFallo } from '@sytue/shell/vault';
import type { DriveResource } from '@sytue/api-clients';
import { useT, type T } from '../i18n';
import { Glyph } from './glyphs';
import { toVersion, type FileVersion, type RawVersion } from '../lib/versions';
import { MAX_TEXTO, useOptionalPrivateDrive } from '../client/private-browser.js';
import { compararTextos, type LineaComparada } from '../lib/comparar.js';
import { leerTexto } from '../lib/lectura.js';
import { previewKind } from './FileBrowser.js';

/** Error con el código de estado HTTP del BFF (401 = sesión caducada). */
class BffError extends Error {
  constructor(public readonly status: number) {
    super(`bff_${status}`);
  }
}

async function bffJson<T>(input: RequestInfo, init?: RequestInit): Promise<T> {
  const res = await fetch(input, { credentials: 'include', ...init });
  if (!res.ok) throw new BffError(res.status);
  return (await res.json()) as T;
}

/** Href de descarga: la versión actual va por ruta; las archivadas por id+versión. */
function downloadHref(item: DriveResource, v: FileVersion): string {
  if (v.isCurrent)
    return withBase(import.meta.env.BASE_URL, `/api/content?path=${encodeURIComponent(item.path)}`);
  return withBase(
    import.meta.env.BASE_URL,
    `/api/version-content?id=${encodeURIComponent(item.id ?? '')}&version=${v.version}`,
  );
}

export function VersionsDialog({
  item,
  onClose,
  onRestored,
}: {
  item: DriveResource;
  onClose: () => void;
  // Tras restaurar: el explorador recarga la carpeta (el contenido actual cambió).
  onRestored: () => void;
}) {
  const toast = useToast();
  const { locale } = useI18n();
  const t = useT(locale);
  const privateData = useOptionalPrivateDrive();
  const lifetimeRef = useRef<AbortController | null>(null);
  const [versions, setVersions] = useState<FileVersion[] | null>(null);
  const [nextCursor, setNextCursor] = useState<string | null>(null);
  const [error, setError] = useState(false);
  const [loadingMore, setLoadingMore] = useState(false);
  // Versión en curso de restauración (deshabilita el resto de acciones).
  const [restoring, setRestoring] = useState<number | null>(null);
  // Versión con la confirmación abierta: restaurar cambia el contenido vivo del
  // archivo, así que antes se dice EXACTAMENTE qué va a pasar (y qué no).
  const [confirming, setConfirming] = useState<number | null>(null);

  const load = useCallback(
    async (cursor?: string, signal = lifetimeRef.current?.signal) => {
      if (!signal || signal.aborted) return;
      if (!item.id) {
        setError(true);
        return;
      }
      if (cursor) setLoadingMore(true);
      else {
        setVersions(null);
        setError(false);
      }
      try {
        const q = `id=${encodeURIComponent(item.id)}${cursor ? `&cursor=${encodeURIComponent(cursor)}` : ''}`;
        const page = privateData
          ? await privateData.versions(item.id, cursor, signal)
          : await bffJson<{ versions: FileVersion[] | RawVersion[]; nextCursor?: string }>(
              `/api/versions?${q}`,
              { signal },
            );
        if (signal.aborted) return;
        // El BFF ya mapea a camelCase; el segundo map es idempotente y defensivo.
        const mapped = (page.versions as FileVersion[]).map((v) =>
          'sizeBytes' in v ? v : toVersion(v as RawVersion),
        );
        setVersions((prev) => (cursor ? [...(prev ?? []), ...mapped] : mapped));
        setNextCursor(page.nextCursor ?? null);
      } catch {
        if (signal.aborted) return;
        if (!cursor) setError(true);
        else toast.notify({ tone: 'danger', title: t('versions.loadMoreError') });
      } finally {
        if (!signal.aborted) setLoadingMore(false);
      }
    },
    [item.id, privateData, toast, t],
  );

  useEffect(() => {
    const controller = new AbortController();
    lifetimeRef.current = controller;
    void load(undefined, controller.signal);
    return () => {
      controller.abort();
      if (lifetimeRef.current === controller) lifetimeRef.current = null;
    };
  }, [load]);

  const onRestore = async (v: FileVersion) => {
    const signal = lifetimeRef.current?.signal;
    if (!signal || signal.aborted || !item.id || restoring !== null) return;
    setRestoring(v.version);
    try {
      if (privateData) await privateData.restoreVersion(item.id, v.version, signal);
      else
        await bffJson('/api/versions', {
          signal,
          method: 'POST',
          headers: { 'content-type': 'application/json' },
          body: JSON.stringify({ id: item.id, version: v.version }),
        });
      if (signal.aborted) return;
      toast.notify({
        tone: 'success',
        title: t('versions.restored', { name: item.name, version: v.version }),
      });
      setConfirming(null);
      onRestored();
    } catch (e) {
      if (signal.aborted) return;
      // Con la bóveda, una fusión en curso no deja restaurar: se dice como la puerta.
      toast.notify(
        avisoDeFallo(e, locale, {
          tone: 'danger',
          title:
            e instanceof BffError && e.status === 403
              ? t('versions.restoreDenied')
              : t('versions.restoreFailed'),
        }),
      );
      setRestoring(null);
    }
  };

  // «Comparar»: qué cambió entre una versión y la actual, línea a línea. Solo textos y solo
  // en la bóveda, que es quien los descifra aquí. Sustituye a la lista en el mismo diálogo.
  const [comparada, setComparada] = useState<{
    version: number;
    lineas: LineaComparada[] | null;
  } | null>(null);
  const comparable = !!privateData && previewKind(item) === 'text';
  const comparar = async (v: FileVersion) => {
    const signal = lifetimeRef.current?.signal;
    if (!privateData || !signal || signal.aborted) return;
    setComparada({ version: v.version, lineas: null });
    try {
      const [antes, ahora] = await Promise.all(
        [v.version, undefined].map(async (n) =>
          leerTexto(await (await privateData.blob(item, MAX_TEXTO, signal, n)).arrayBuffer()),
        ),
      );
      if (!signal.aborted)
        setComparada({ version: v.version, lineas: compararTextos(antes!.texto, ahora!.texto) });
    } catch {
      if (signal.aborted) return;
      setComparada(null);
      toast.notify({ tone: 'danger', title: t('versions.compareFailed') });
    }
  };

  // Solo hay versiones anteriores si la lista trae algo más que la actual.
  const hasHistory = (versions?.length ?? 0) > 1;
  const currentVersion = versions?.find((v) => v.isCurrent)?.version;

  return (
    <Modal
      open
      onClose={onClose}
      title={t('versions.title', { name: item.name })}
      footer={
        <>
          {comparada ? (
            <Button variant="secondary" onClick={() => setComparada(null)}>
              {t('versions.compareBack')}
            </Button>
          ) : null}
          <Button onClick={onClose}>{t('versions.close')}</Button>
        </>
      }
    >
      {comparada ? (
        <Comparacion t={t} version={comparada.version} lineas={comparada.lineas} />
      ) : versions === null && !error ? (
        <div class="grid h-40 place-items-center" aria-busy="true">
          <Spinner size={22} />
          <span class="sr-only" role="status">
            {t('versions.loading')}
          </span>
        </div>
      ) : error ? (
        <div class="grid h-40 place-items-center p-4 text-center">
          <div>
            <p class="text-text-muted text-base">{t('versions.loadError')}</p>
            <Button variant="secondary" size="sm" class="mt-2" onClick={() => void load()}>
              {t('versions.retry')}
            </Button>
          </div>
        </div>
      ) : (
        <>
          {/* Qué es una versión y cuánto dura, antes de la lista: nadie debería
              tener que deducirlo de los números. */}
          <InlineHelp tone="neutral" class="mb-3" title={t('versions.helpTitle')}>
            {t('versions.helpBody')}
          </InlineHelp>

          {!hasHistory ? (
            <EmptyState
              class="py-6"
              title={t('versions.emptyTitle')}
              description={t('versions.emptyBody')}
              icon="clock"
            />
          ) : null}
          <VersionList
            versions={versions!}
            locale={locale}
            versionLabel={(v) => t('versions.version', { version: v.version })}
            currentLabel={t('versions.current')}
            actions={(v) => (
              <>
                {/* Descarga por <a> (attachment del BFF), como el resto del explorador. */}
                {privateData ? (
                  <Button
                    variant="ghost"
                    size="sm"
                    aria-label={t('versions.downloadAria', { version: v.version })}
                    title={t('versions.downloadTitle')}
                    onClick={() => {
                      const signal = lifetimeRef.current?.signal;
                      if (!signal || signal.aborted) return;
                      void privateData
                        .download(item, signal, v.isCurrent ? undefined : v.version)
                        .catch(() => {
                          if (!signal.aborted)
                            toast.notify({ tone: 'danger', title: t('error.connection') });
                        });
                    }}
                  >
                    <Glyph name="download" size={16} />
                  </Button>
                ) : (
                  <a
                    href={downloadHref(item, v)}
                    download={item.name}
                    rel="noopener"
                    aria-label={t('versions.downloadAria', { version: v.version })}
                    title={t('versions.downloadTitle')}
                    class={cx(
                      'text-text-muted hover:bg-bg-subtle hover:text-text active:bg-surface-sunken sytue-focus-ring-inner rounded-control flex h-8 w-8 items-center justify-center transition-colors duration-150 pointer-coarse:min-h-[max(44px,2.75rem)] pointer-coarse:min-w-[max(44px,2.75rem)]',
                    )}
                  >
                    <Glyph name="download" size={16} />
                  </a>
                )}
                {comparable && !v.isCurrent && confirming !== v.version ? (
                  <Button
                    variant="ghost"
                    size="sm"
                    aria-label={t('versions.compareAria', { version: v.version })}
                    onClick={() => void comparar(v)}
                  >
                    {t('versions.compare')}
                  </Button>
                ) : null}
                {!v.isCurrent && confirming !== v.version ? (
                  <Button
                    variant="secondary"
                    size="sm"
                    disabled={restoring !== null}
                    onClick={() => setConfirming(v.version)}
                  >
                    {t('versions.restore')}
                  </Button>
                ) : null}
              </>
            )}
            /* Confirmación EN LA FILA (no un modal encima de otro) con la
               consecuencia real: qué contenido pasa a estar vivo y qué NO
               se pierde. Cada variante es una FRASE ENTERA del catálogo: en
               alemán el verbo se va al final y trocearla la rompería. */
            below={(v) =>
              confirming === v.version ? (
                <div class="border-border bg-bg-subtle mt-2.5 rounded-md border p-3">
                  <p class="text-text text-sm leading-relaxed">
                    {v.createdAt
                      ? t('versions.confirmDated', {
                          name: item.name,
                          version: v.version,
                          date: formatVersionDate(locale, v.createdAt),
                        })
                      : t('versions.confirm', { name: item.name, version: v.version })}
                  </p>
                  <p class="text-text-muted mt-1 text-sm leading-relaxed">
                    {currentVersion !== undefined
                      ? t('versions.confirmKeepCurrent', { version: currentVersion })
                      : t('versions.confirmKeep')}
                  </p>
                  <div class="mt-3 flex items-center gap-2">
                    <Button
                      size="sm"
                      loading={restoring === v.version}
                      onClick={() => void onRestore(v)}
                    >
                      {t('versions.confirmCta')}
                    </Button>
                    <Button
                      variant="ghost"
                      size="sm"
                      disabled={restoring !== null}
                      onClick={() => setConfirming(null)}
                    >
                      {t('versions.cancel')}
                    </Button>
                  </div>
                </div>
              ) : null
            }
          />
          {nextCursor !== null ? (
            <div class="flex justify-center pt-3">
              <Button
                variant="ghost"
                size="sm"
                loading={loadingMore}
                onClick={() => void load(nextCursor)}
              >
                {t('versions.loadMore')}
              </Button>
            </div>
          ) : null}
        </>
      )}
    </Modal>
  );
}

/** Las líneas con su signo, no solo su color: «−» lo que se quitó y «+» lo que se añadió. */
function Comparacion({
  t,
  version,
  lineas,
}: {
  t: T;
  version: number;
  lineas: LineaComparada[] | null;
}) {
  if (!lineas)
    return (
      <p class="text-text-muted flex items-center gap-2 py-8" role="status">
        <Spinner size={18} />
        {t('versions.loading')}
      </p>
    );
  return (
    <>
      <p class="text-text mb-2 text-base font-medium">{t('versions.compareTitle', { version })}</p>
      {lineas.every((l) => l.tipo === 'igual') ? (
        <p class="text-text-muted text-base">{t('versions.compareSame')}</p>
      ) : (
        <div
          class="border-border max-h-[50dvh] overflow-auto rounded-md border font-mono text-sm"
          // oxlint-disable-next-line jsx-a11y/no-noninteractive-tabindex -- un cuadro con desplazamiento propio necesita el foco para recorrerse con las flechas
          tabIndex={0}
          role="group"
          aria-label={t('versions.compareTitle', { version })}
        >
          {lineas.map((l, i) => (
            <div
              key={i}
              data-drive-linea={l.tipo}
              class={cx(
                'flex gap-2 px-2 py-0.5 break-words whitespace-pre-wrap',
                l.tipo === 'quitada' && 'bg-danger-bg text-danger-text',
                l.tipo === 'anadida' && 'bg-success-bg text-success-text',
              )}
            >
              <span class="w-3 shrink-0 select-none" aria-hidden="true">
                {l.tipo === 'quitada' ? '−' : l.tipo === 'anadida' ? '+' : ' '}
              </span>
              {l.tipo === 'igual' ? null : (
                <span class="sr-only">
                  {t(l.tipo === 'quitada' ? 'versions.lineRemoved' : 'versions.lineAdded')}:{' '}
                </span>
              )}
              <span class="min-w-0 flex-1">{l.texto || ' '}</span>
            </div>
          ))}
        </div>
      )}
    </>
  );
}
