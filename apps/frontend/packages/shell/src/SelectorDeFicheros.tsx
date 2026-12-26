/**
 * SelectorDeFicheros — selector de fichero de Sytue Drive compartido.
 *
 * Extraído de DrivePickerModal de Mail y Rooms (PAGES-PLAN.md §14).
 * Navega el árbol de carpetas contra el BFF (/api/drive-files) y permite
 * elegir un fichero adjuntándolo por referencia o enlace.
 *
 * Accesible, keyset pagination, estados explícitos de carga/error/vacío.
 */
import type { JSX } from 'preact';
import { useCallback, useEffect, useState } from 'preact/hooks';
import { Button, EmptyState, formatBytes, Icon, Modal, Spinner, useToast, Glifo } from '@sytue/ui';
import type { Locale } from '@sytue/i18n';

/** Ítem devuelto por el BFF: carpeta navegable o fichero adjuntable. */
export interface PickerItem {
  id?: string;
  name: string;
  isDirectory: boolean;
  path: string;
  size?: number;
  contentType?: string;
  link?: string;
}

export interface SelectorDeFicherosTextos {
  pickTitle: string;
  cancel: string;
  path: string;
  myDrive: string;
  loading: string;
  loadMore: string;
  emptyFolder: string;
  byReference?: string;
  loadFailed: string;
  loadMoreFailed?: string;
  retry: string;
  sessionExpired: string;
  sessionExpiredHelp: string;
  signInAgain: string;
  checkConnection: string;
}

/** Una página de una carpeta: lo que contesta el BFF o la fuente propia (`listar`). */
export interface PaginaDeFicheros {
  items: PickerItem[];
  nextCursor?: string | undefined;
}

export interface SelectorDeFicherosProps {
  onClose: () => void;
  /**
   * El fichero elegido. Si devuelve una promesa (bajar y descifrar el fichero, en Mail
   * con la bóveda), el fichero muestra que se está trayendo y no se puede elegir otro
   * hasta que acabe; quien elige cierra el selector si le ha ido bien.
   */
  onPick: (item: PickerItem) => void | Promise<void>;
  textos: SelectorDeFicherosTextos;
  locale: Locale;
  apiEndpoint?: string;
  /**
   * Otra fuente que el BFF: el Drive de la bóveda, que se lista descifrando en el
   * navegador (Mail). Lo que lance con `status: 401` cuenta como sesión caducada; con
   * `description`, esa frase sustituye a la de revisar la conexión. Con `aviso: true`
   * no es un fallo sino algo que pasa y acaba (una fusión de la organización): se pinta
   * su `description` sola, sin tono de error, con «Reintentar» para cuando acabe.
   */
  listar?: ((path: string, cursor?: string) => Promise<PaginaDeFicheros>) | undefined;
}

function FolderGlyph({ size = 16, class: cls }: { size?: number; class?: string }): JSX.Element {
  return (
    <Glifo
      d="M3.5 6.5A1.5 1.5 0 0 1 5 5h4.4l2 2.5H19a1.5 1.5 0 0 1 1.5 1.5v9A1.5 1.5 0 0 1 19 19.5H5a1.5 1.5 0 0 1-1.5-1.5ZM3.5 10.5h17"
      size={size}
      class={cls}
    />
  );
}

function FileGlyph({ size = 16, class: cls }: { size?: number; class?: string }): JSX.Element {
  return (
    <Glifo size={size} class={cls}>
      <path d="M13.5 3.5H7A1.5 1.5 0 0 0 5.5 5v14A1.5 1.5 0 0 0 7 20.5h10a1.5 1.5 0 0 0 1.5-1.5V8.5ZM13.5 3.5V8.5h5" />
    </Glifo>
  );
}

/** Segmentos de la ruta actual para las migas de pan. */
function segments(path: string): { name: string; path: string }[] {
  const acc: { name: string; path: string }[] = [];
  let cur = '';
  for (const part of path.split('/').filter(Boolean)) {
    cur += `/${part}`;
    acc.push({ name: decodeURIComponent(part), path: cur });
  }
  return acc;
}

export function SelectorDeFicheros({
  onClose,
  onPick,
  textos,
  locale,
  apiEndpoint = '/api/drive-files',
  listar,
}: SelectorDeFicherosProps): JSX.Element {
  const toast = useToast();
  const [path, setPath] = useState('/');
  const [items, setItems] = useState<PickerItem[] | null>(null);
  const [nextCursor, setNextCursor] = useState<string | null>(null);
  const [loadingMore, setLoadingMore] = useState(false);
  const [error, setError] = useState<'session' | 'network' | 'aviso' | null>(null);
  const [errorDescription, setErrorDescription] = useState<string | null>(null);
  const [eligiendo, setEligiendo] = useState<string | null>(null);

  const elegir = async (it: PickerItem): Promise<void> => {
    if (eligiendo !== null) return;
    const trayendo = onPick(it);
    if (!trayendo) return;
    setEligiendo(it.path);
    try {
      await trayendo;
    } catch {
      // Quien elige ya ha dicho qué ha fallado; aquí solo se suelta la fila.
    } finally {
      setEligiendo(null);
    }
  };

  const fetchPage = useCallback(
    async (target: string, cursor?: string): Promise<PaginaDeFicheros> => {
      if (listar) return listar(target, cursor);
      const q = `path=${encodeURIComponent(target)}${cursor ? `&cursor=${encodeURIComponent(cursor)}` : ''}`;
      const res = await fetch(`${apiEndpoint}?${q}`, {
        credentials: 'include',
        headers: { accept: 'application/json' },
      });
      if (!res.ok) {
        const err = new Error(String(res.status)) as Error & { status: number };
        err.status = res.status;
        throw err;
      }
      return (await res.json()) as PaginaDeFicheros;
    },
    [apiEndpoint, listar],
  );

  const load = useCallback(
    async (target: string) => {
      setItems(null);
      setNextCursor(null);
      setError(null);
      setErrorDescription(null);
      try {
        const page = await fetchPage(target);
        setItems(page.items);
        setNextCursor(page.nextCursor ?? null);
      } catch (e) {
        const fallo = e as { status?: number; description?: unknown; aviso?: unknown };
        const description = typeof fallo.description === 'string' ? fallo.description : null;
        setError(
          fallo.status === 401
            ? 'session'
            : fallo.aviso === true && description
              ? 'aviso'
              : 'network',
        );
        setErrorDescription(description);
      }
    },
    [fetchPage],
  );

  const loadMore = useCallback(async () => {
    if (!nextCursor || loadingMore) return;
    setLoadingMore(true);
    try {
      const page = await fetchPage(path, nextCursor);
      setItems((prev) => [...(prev ?? []), ...page.items]);
      setNextCursor(page.nextCursor ?? null);
    } catch {
      if (textos.loadMoreFailed) {
        toast.notify({ tone: 'danger', title: textos.loadMoreFailed });
      }
    } finally {
      setLoadingMore(false);
    }
  }, [path, nextCursor, loadingMore, fetchPage, toast, textos.loadMoreFailed]);

  useEffect(() => {
    void load(path);
  }, [path, load]);

  const crumbs = segments(path);

  return (
    <Modal
      open
      onClose={onClose}
      title={textos.pickTitle}
      footer={
        <Button variant="ghost" onClick={onClose}>
          {textos.cancel}
        </Button>
      }
    >
      <nav aria-label={textos.path} class="mb-2 flex flex-wrap items-center gap-0.5 text-base">
        <button
          type="button"
          onClick={() => setPath('/')}
          aria-current={path === '/' ? 'location' : undefined}
          class="hover:bg-bg-subtle sytue-focus-ring rounded-control px-2 py-1 font-medium whitespace-nowrap transition-colors duration-150"
        >
          {textos.myDrive}
        </button>
        {crumbs.map((c) => (
          <span key={c.path} class="flex min-w-0 items-center gap-0.5">
            <Icon name="chevronRight" size={14} class="text-text-subtle shrink-0" />
            <button
              type="button"
              onClick={() => setPath(c.path)}
              aria-current={c.path === path ? 'location' : undefined}
              title={c.name}
              class="hover:bg-bg-subtle sytue-focus-ring rounded-control truncate px-2 py-1 font-medium transition-colors duration-150"
            >
              {c.name}
            </button>
          </span>
        ))}
      </nav>

      <div class="border-border h-72 overflow-y-auto rounded-md border">
        {items === null && !error ? (
          <div class="grid h-full place-items-center" aria-busy="true">
            <Spinner size={20} />
            <span class="sr-only" role="status">
              {textos.loading}
            </span>
          </div>
        ) : error === 'aviso' ? (
          <div class="grid h-full place-items-center p-4 text-center">
            <EmptyState
              title={errorDescription ?? ''}
              action={
                <Button variant="secondary" size="sm" onClick={() => void load(path)}>
                  {textos.retry}
                </Button>
              }
            />
          </div>
        ) : error ? (
          <div class="grid h-full place-items-center p-4 text-center">
            <EmptyState
              title={error === 'session' ? textos.sessionExpired : textos.loadFailed}
              description={
                errorDescription ??
                (error === 'session' ? textos.sessionExpiredHelp : textos.checkConnection)
              }
              tone="error"
              action={
                error === 'session' ? (
                  <Button size="sm" onClick={() => location.reload()}>
                    {textos.signInAgain}
                  </Button>
                ) : (
                  <Button variant="secondary" size="sm" onClick={() => void load(path)}>
                    {textos.retry}
                  </Button>
                )
              }
            />
          </div>
        ) : items && items.length === 0 ? (
          <div class="grid h-full place-items-center p-4">
            <p class="text-text-muted text-base">{textos.emptyFolder}</p>
          </div>
        ) : (
          <>
            <ul>
              {items!.map((it) =>
                it.isDirectory ? (
                  <li key={it.path}>
                    <button
                      type="button"
                      onClick={() => setPath(it.path)}
                      class="border-border-subtle hover:bg-bg-subtle focus-visible:bg-bg-subtle text-primary-text flex w-full items-center gap-2.5 border-b px-3 py-2 text-left transition-colors duration-150 focus-visible:outline-none pointer-coarse:min-h-[max(44px,2.75rem)]"
                    >
                      <FolderGlyph size={16} class="shrink-0" />
                      <span class="text-text min-w-0 flex-1 truncate font-medium" title={it.name}>
                        {it.name}
                      </span>
                      <Icon name="chevronRight" size={14} class="text-text-subtle shrink-0" />
                    </button>
                  </li>
                ) : (
                  <li key={it.path}>
                    <button
                      type="button"
                      disabled={(!it.id && !it.link) || eligiendo !== null}
                      aria-busy={eligiendo === it.path ? 'true' : undefined}
                      onClick={() => void elegir(it)}
                      class="border-border-subtle hover:bg-bg-subtle focus-visible:bg-bg-subtle text-text-muted flex w-full items-center gap-2.5 border-b px-3 py-2 text-left transition-colors duration-150 focus-visible:outline-none disabled:opacity-50 pointer-coarse:min-h-[max(44px,2.75rem)]"
                    >
                      <FileGlyph size={16} class="shrink-0" />
                      <span class="text-text min-w-0 flex-1 truncate" title={it.name}>
                        {it.name}
                      </span>
                      {eligiendo === it.path ? (
                        <Spinner size={14} class="shrink-0" />
                      ) : (
                        <span class="sytue-meta shrink-0 tabular-nums">
                          {it.size ? formatBytes(locale, it.size) : ''}
                        </span>
                      )}
                    </button>
                  </li>
                ),
              )}
            </ul>
            {nextCursor !== null ? (
              <div class="flex justify-center py-3">
                <Button
                  variant="secondary"
                  size="sm"
                  loading={loadingMore}
                  onClick={() => void loadMore()}
                >
                  {textos.loadMore}
                </Button>
              </div>
            ) : null}
          </>
        )}
      </div>
      {textos.byReference ? (
        <p class="text-text-subtle mt-2 text-sm">{textos.byReference}</p>
      ) : null}
    </Modal>
  );
}
