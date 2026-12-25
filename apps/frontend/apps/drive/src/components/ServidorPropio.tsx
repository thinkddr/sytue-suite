/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * «Lo que sigue en el servidor» (ADR 0091): lo personal de quien ya está en la
 * bóveda que el servidor sigue sirviendo —porque lo comparte, o porque no se
 * capturó— o que cambió después de capturarlo.
 *
 * Sin esta vista, al empezar la bóveda la persona perdía de vista lo que comparte:
 * la web pinta solo la bóveda, y con ello se iba la forma de dejar de compartirlo.
 * Por eso vive FUERA de la puerta de la bóveda (ContenidoDrive.tsx) y habla solo
 * con el BFF: quien no puede abrir la bóveda (sin PRF, o tras soltar) tiene que
 * poder retirar un acceso igual.
 *
 * Abre y descarga por `path` con lo que ya existe (/api/files, /api/content) y
 * revoca con DELETE /api/shares?id=, que la valla deja pasar siempre: quitar un
 * acceso nunca añade datos.
 */
import { useCallback, useEffect, useState } from 'preact/hooks';
import { Badge, Button, SectionHeader, Spinner, useToast, withBase } from '@sytue/ui';
import { useI18n } from '@sytue/i18n/preact';
import type { DriveResource } from '@sytue/api-clients';
import { useT, type T } from '../i18n';
import { Glyph } from './glyphs';
import { drive, FileIcon, type ServidorItem } from './FileBrowser.js';

type Compartido = ServidorItem['shares'][number];

/** Enlace de descarga por ruta, con el prefijo de la app: un `href` no pasa por el
 *  parche de `fetch` que prefija las llamadas a /api/. */
const descarga = (path: string) =>
  withBase(import.meta.env.BASE_URL, `/api/content?path=${encodeURIComponent(path)}`);

/** Con quién se comparte, en algo que una persona reconozca (el BFF le pone cara). */
function quien(t: T, s: Compartido): string {
  if (s.kind === 'link') return t('servidor.link');
  return s.name || s.email || s.subject;
}

export function ServidorPropio() {
  const { locale } = useI18n(),
    t = useT(locale),
    toast = useToast();
  const [items, setItems] = useState<ServidorItem[] | null>(null);
  const [fallo, setFallo] = useState(false);
  const [revocando, setRevocando] = useState<string | null>(null);
  // Las carpetas abiertas, de la de arriba a la de ahora: «Volver» quita la última.
  const [abiertas, setAbiertas] = useState<{ path: string; name: string }[]>([]);

  const cargar = useCallback(async () => {
    setFallo(false);
    try {
      setItems(await drive.serverItems());
    } catch {
      setFallo(true);
    }
  }, []);
  useEffect(() => {
    void cargar();
  }, [cargar]);

  const dejarDeCompartir = async (id: string) => {
    setRevocando(id);
    try {
      await drive.revokeShare(id);
      toast.notify({ tone: 'success', title: t('servidor.stopped') });
      // Se vuelve a leer y no se quita a mano: al revocar, algo puede dejar de estar
      // compartido y pasar a «cambiado», o salir de la lista.
      await cargar();
    } catch {
      toast.notify({ tone: 'danger', title: t('servidor.stopFailed') });
    } finally {
      setRevocando(null);
    }
  };

  // Mientras carga no se pinta nada: fuera de la bóveda la lista siempre está vacía y
  // un esqueleto que luego desaparece solo sería ruido.
  if (fallo)
    return (
      <section class="border-border flex flex-wrap items-center gap-3 border-t px-6 py-4">
        <p class="text-text-muted text-sm">{t('servidor.loadFailed')}</p>
        <Button variant="secondary" size="sm" onClick={() => void cargar()}>
          {t('files.retry')}
        </Button>
      </section>
    );
  if (!items || items.length === 0) return null;

  const abierta = abiertas.at(-1);
  return (
    <section class="border-border border-t" data-servidor-propio>
      <SectionHeader
        level={2}
        icon={<Glyph name="building" size={18} />}
        title={t('servidor.title')}
        subtitle={t('servidor.subtitle')}
      />
      {abierta ? (
        <CarpetaDelServidor
          key={abierta.path}
          carpeta={abierta}
          t={t}
          onVolver={() => setAbiertas((a) => a.slice(0, -1))}
          onAbrir={(c) => setAbiertas((a) => [...a, c])}
        />
      ) : (
        <ul class="px-3 pb-6 max-sm:px-1">
          {items.map((it) => {
            const recurso: DriveResource = {
              id: it.id,
              path: it.path,
              name: it.name,
              isDirectory: it.kind === 'folder',
            };
            return (
              <li key={it.id} class="border-border/60 flex flex-col gap-1.5 border-b px-3 py-2">
                <div class="relative flex items-center gap-3">
                  <FileIcon resource={recurso} size={36} />
                  <span class="min-w-0 flex-1">
                    {it.kind === 'folder' && it.path ? (
                      <button
                        type="button"
                        onClick={() => setAbiertas([{ path: it.path, name: it.name }])}
                        title={t('files.openFolder', { name: it.name })}
                        class="text-text sytue-focus-ring block max-w-full truncate rounded text-left font-medium hover:underline pointer-coarse:after:absolute pointer-coarse:after:inset-0 pointer-coarse:after:content-['']"
                      >
                        {it.name}
                      </button>
                    ) : (
                      <span class="text-text block truncate font-medium">{it.name}</span>
                    )}
                    <span class="sytue-meta mt-0.5 flex flex-wrap items-center gap-1.5">
                      {it.path ? <span class="truncate">{it.path}</span> : null}
                      {it.shared ? <Badge tone="primary">{t('servidor.shared')}</Badge> : null}
                      {it.cambiado ? <Badge tone="warning">{t('servidor.changed')}</Badge> : null}
                    </span>
                  </span>
                  {it.kind === 'file' && it.path ? (
                    <a
                      href={descarga(it.path)}
                      download={it.name}
                      aria-label={t('action.downloadName', { name: it.name })}
                      title={t('action.download')}
                      class="text-text-muted hover:bg-bg-subtle hover:text-text sytue-focus-ring rounded-control relative flex h-8 w-8 shrink-0 items-center justify-center transition-colors duration-150 pointer-coarse:min-h-[max(44px,2.75rem)] pointer-coarse:min-w-[max(44px,2.75rem)]"
                    >
                      <Glyph name="download" size={16} />
                    </a>
                  ) : null}
                </div>
                {it.enBoveda ? (
                  <p class="text-text-muted pl-12 text-sm">{t('servidor.inVault')}</p>
                ) : null}
                {it.shares.length > 0 ? (
                  <ul class="flex flex-col gap-1 pl-12">
                    {it.shares.map((s) => (
                      <li key={s.id} class="flex flex-wrap items-center gap-2 text-sm">
                        <Glyph name={s.kind === 'link' ? 'link' : 'users'} size={14} />
                        <span class="text-text min-w-0 truncate">{quien(t, s)}</span>
                        <span class="text-text-muted">
                          {t(s.permission === 'edit' ? 'shared.perm.edit' : 'shared.perm.view')}
                        </span>
                        <Button
                          variant="secondary"
                          size="sm"
                          disabled={revocando !== null}
                          onClick={() => void dejarDeCompartir(s.id)}
                        >
                          {revocando === s.id ? <Spinner size={14} /> : null}
                          {t('servidor.stopSharing')}
                        </Button>
                      </li>
                    ))}
                  </ul>
                ) : null}
              </li>
            );
          })}
        </ul>
      )}
    </section>
  );
}

/** Dentro de una carpeta del servidor: la lista de siempre (/api/files), por páginas. */
function CarpetaDelServidor({
  carpeta,
  t,
  onVolver,
  onAbrir,
}: {
  carpeta: { path: string; name: string };
  t: T;
  onVolver: () => void;
  onAbrir: (c: { path: string; name: string }) => void;
}) {
  const [contenido, setContenido] = useState<DriveResource[] | null>(null);
  const [cursor, setCursor] = useState<string | undefined>();
  const [fallo, setFallo] = useState(false);

  const leer = useCallback(
    async (desde?: string) => {
      setFallo(false);
      try {
        const pagina = await drive.list(carpeta.path, desde);
        setContenido((antes) => (desde && antes ? [...antes, ...pagina.items] : pagina.items));
        setCursor(pagina.nextCursor);
      } catch {
        setFallo(true);
      }
    },
    [carpeta.path],
  );
  useEffect(() => {
    void leer();
  }, [leer]);

  return (
    <div class="px-3 pb-6 max-sm:px-1">
      <div class="flex items-center gap-2 px-3 py-2">
        <Button variant="secondary" size="sm" onClick={onVolver}>
          {t('servidor.back')}
        </Button>
        <span class="text-text truncate font-medium">{carpeta.name}</span>
      </div>
      {fallo ? (
        <div class="flex items-center gap-3 px-3 py-2">
          <p class="text-text-muted text-sm">{t('files.error.network')}</p>
          <Button variant="secondary" size="sm" onClick={() => void leer()}>
            {t('files.retry')}
          </Button>
        </div>
      ) : contenido === null ? (
        <div class="px-3 py-2">
          <Spinner size={16} />
        </div>
      ) : contenido.length === 0 ? (
        <p class="text-text-muted px-3 py-2 text-sm">{t('files.empty.title')}</p>
      ) : (
        <ul>
          {contenido.map((r) => (
            <li
              key={r.id ?? r.path}
              class="border-border/60 relative flex items-center gap-3 border-b px-3 py-2"
            >
              <FileIcon resource={r} size={32} />
              {r.isDirectory ? (
                <button
                  type="button"
                  onClick={() => onAbrir({ path: r.path, name: r.name })}
                  title={t('files.openFolder', { name: r.name })}
                  class="text-text sytue-focus-ring min-w-0 flex-1 truncate rounded text-left font-medium hover:underline pointer-coarse:after:absolute pointer-coarse:after:inset-0 pointer-coarse:after:content-['']"
                >
                  {r.name}
                </button>
              ) : (
                <>
                  <span class="text-text min-w-0 flex-1 truncate">{r.name}</span>
                  <a
                    href={descarga(r.path)}
                    download={r.name}
                    aria-label={t('action.downloadName', { name: r.name })}
                    title={t('action.download')}
                    class="text-text-muted hover:bg-bg-subtle hover:text-text sytue-focus-ring rounded-control relative flex h-8 w-8 shrink-0 items-center justify-center transition-colors duration-150 pointer-coarse:min-h-[max(44px,2.75rem)] pointer-coarse:min-w-[max(44px,2.75rem)]"
                  >
                    <Glyph name="download" size={16} />
                  </a>
                </>
              )}
            </li>
          ))}
        </ul>
      )}
      {cursor && !fallo ? (
        <div class="px-3 py-2">
          <Button variant="secondary" size="sm" onClick={() => void leer(cursor)}>
            {t('files.loadMore')}
          </Button>
        </div>
      ) : null}
    </div>
  );
}
