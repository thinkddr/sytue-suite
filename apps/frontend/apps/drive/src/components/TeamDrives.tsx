/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * TeamDrivesView — «Unidades de equipo» de Sytue Drive: unidades propiedad de la
 * ORGANIZACIÓN (no de un usuario), con acceso por MEMBRESÍA y por ROL (Lector <
 * Editor < Gestor). Lista mis unidades, crea nuevas, abre una para navegar su
 * contenido (crear carpeta / subir / descargar / eliminar según el rol) y —solo un
 * Gestor— renombra/archiva la unidad y administra sus miembros.
 *
 * La raíz es una página de AJUSTES (SettingsShell/SettingsSection): explica en una
 * frase la diferencia con «Mi unidad» (la propiedad es de la organización) y cuenta
 * cada rol por lo que PERMITE HACER, no por su nombre. El detalle de una unidad
 * sigue siendo un explorador de archivos.
 *
 * Isla Preact: habla SOLO con el BFF de esta app (/api/team-drives,
 * /api/team-drive-content, /api/team-drive-members) por cookie de sesión httpOnly;
 * la verja deny-by-default y por rol la impone el servicio Go (no-miembro → 404,
 * rol insuficiente → 403). El access token NUNCA llega al cliente. Componentes
 * canónicos @sytue/ui; sobrio, claro/oscuro, sin UI ad-hoc.
 *
 * Idioma: lo publica <SytueShell> en el contexto de i18n a partir del locale que negoció
 * el SERVIDOR (`src/middleware.ts`). Aquí solo se LEE (`useI18n`): detectarlo en el
 * cliente desajustaría la hidratación. Los tamaños se formatean con ese locale
 * (docs/CONVENTIONS.md §13.1).
 */
import { useCallback, useEffect, useRef, useState } from 'preact/hooks';
import {
  Button,
  Icon,
  EmptyState,
  FieldHint,
  Modal,
  Input,
  Select,
  FieldGroup,
  SettingsShell,
  SettingsSection,
  Skeleton,
  SkeletonRows,
  useToast,
  cx,
  withBase,
  Migas,
} from '@sytue/ui';
import type { Locale } from '@sytue/i18n';
import { useI18n } from '@sytue/i18n/preact';
import { useT, type T, type DriveMessageKey } from '../i18n';
import { Glyph } from './glyphs';
import { SelectorOrden, useOrdenRecordado } from './SelectorOrden';
import { ordenarRecursos, parametrosDeOrden, type Orden } from '../lib/orden';
import { primerosNombres } from '../lib/subida';
import { formatBytes } from '@sytue/ui';
import { PreviewDialog, previewKind } from './FileBrowser';
import type { DriveResource } from '@sytue/api-clients';

// --- tipos ---------------------------------------------------------------

type Role = 'viewer' | 'editor' | 'manager';

interface TeamDrive {
  id: string;
  name: string;
  role: Role;
  archived_at?: string | null;
}

interface TeamNode {
  id: string;
  name: string;
  isDirectory: boolean;
  size?: number;
  contentType?: string;
  modifiedAt?: string;
}

interface Member {
  subject: string;
  role: Role;
}

/** Error con código HTTP del BFF, para distinguir 401 (sesión) / 403 / 404 / 409. */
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

const api = {
  list: () => bffJson<{ items: TeamDrive[] }>('/api/team-drives').then((r) => r.items),
  create: (name: string) =>
    bffJson<TeamDrive>('/api/team-drives', {
      method: 'POST',
      headers: { 'content-type': 'application/json' },
      body: JSON.stringify({ name }),
    }),
  rename: (id: string, name: string) =>
    bffJson<TeamDrive>('/api/team-drives', {
      method: 'POST',
      headers: { 'content-type': 'application/json' },
      body: JSON.stringify({ id, name }),
    }),
  setArchived: (id: string, archived: boolean) =>
    bffJson<TeamDrive>('/api/team-drives', {
      method: 'POST',
      headers: { 'content-type': 'application/json' },
      body: JSON.stringify({ id, archived }),
    }),
  // El orden lo aplica el servicio (keyset por columna) y va también con el cursor: el
  // cursor lleva su orden y seguirlo con otro es un 400.
  children: (id: string, folder?: string, cursor?: string, orden?: Orden) => {
    const qs = new URLSearchParams({ id });
    if (folder) qs.set('folder', folder);
    if (cursor) qs.set('cursor', cursor);
    const p = orden ? parametrosDeOrden(orden) : null;
    if (p) {
      qs.set('orden', p.orden);
      qs.set('sentido', p.sentido);
    }
    return bffJson<{ role: Role; canWrite: boolean; items: TeamNode[]; nextCursor?: string }>(
      `/api/team-drive-content?${qs.toString()}`,
    );
  },
  createFolder: (id: string, name: string, parentId?: string) =>
    bffJson<{ resource: TeamNode }>(`/api/team-drive-content?id=${encodeURIComponent(id)}`, {
      method: 'POST',
      headers: { 'content-type': 'application/json' },
      body: JSON.stringify(parentId ? { name, parent_id: parentId } : { name }),
    }),
  upload: (id: string, folder: string | undefined, file: File) => {
    const qs = new URLSearchParams({ id, name: file.name, type: file.type || '' });
    if (folder) qs.set('folder', folder);
    return bffJson<{ resource: TeamNode }>(`/api/team-drive-content?${qs.toString()}`, {
      method: 'PUT',
      headers: { 'content-type': 'application/octet-stream' },
      body: file,
    });
  },
  trash: (id: string, node: TeamNode) => {
    const key = node.isDirectory ? 'folder' : 'file';
    return bffJson<{ ok: true }>(
      `/api/team-drive-content?id=${encodeURIComponent(id)}&${key}=${encodeURIComponent(node.id)}`,
      { method: 'DELETE', headers: { 'content-type': 'application/octet-stream' } },
    );
  },
  /** Lo que hay en la papelera de la unidad (solo para quien puede escribir en ella). */
  papelera: (id: string) =>
    bffJson<{ items: TeamNode[] }>(
      `/api/team-drive-content?id=${encodeURIComponent(id)}&papelera=1`,
    ).then((r) => r.items),
  restaurar: (id: string, node: TeamNode) =>
    bffJson<{ resource: TeamNode }>(
      `/api/team-drive-content?id=${encodeURIComponent(id)}&restaurar=${encodeURIComponent(node.id)}${node.isDirectory ? '&carpeta=1' : ''}`,
      { method: 'POST', headers: { 'content-type': 'application/octet-stream' } },
    ).then((r) => r.resource),
  members: (id: string) =>
    bffJson<{ members: Member[] }>(`/api/team-drive-members?id=${encodeURIComponent(id)}`).then(
      (r) => r.members,
    ),
  putMember: (id: string, subject: string, role: Role) =>
    bffJson<Member>(`/api/team-drive-members?id=${encodeURIComponent(id)}`, {
      method: 'POST',
      headers: { 'content-type': 'application/json' },
      body: JSON.stringify({ subject, role }),
    }),
  removeMember: (id: string, subject: string) =>
    bffJson<{ ok: true }>(
      `/api/team-drive-members?id=${encodeURIComponent(id)}&subject=${encodeURIComponent(subject)}`,
      { method: 'DELETE', headers: { 'content-type': 'application/octet-stream' } },
    ),
};

/**
 * Un nodo de unidad de equipo visto como recurso de Drive.
 *
 * Solo para poder REUTILIZAR el diálogo de vista previa, que habla ese tipo. El
 * `path` va vacío a propósito: en una unidad de equipo el fichero se pide por
 * identificador, no por ruta, y dejar aquí una ruta inventada haría que el
 * diálogo ofreciera enlaces que llevan a un 404.
 */
function comoRecurso(node: TeamNode): DriveResource {
  return {
    id: node.id,
    name: node.name,
    path: '',
    isDirectory: node.isDirectory,
    ...(node.size !== undefined ? { size: node.size } : {}),
    ...(node.contentType !== undefined ? { contentType: node.contentType } : {}),
    ...(node.modifiedAt !== undefined ? { modifiedAt: node.modifiedAt } : {}),
  };
}

function downloadHref(id: string, fileId: string): string {
  return withBase(
    import.meta.env.BASE_URL,
    `/api/team-drive-content?id=${encodeURIComponent(id)}&file=${encodeURIComponent(fileId)}`,
  );
}

/** `t` + locale de la isla; el proveedor lo pone <SytueShell> desde el SSR. */
function useTeamT(): { t: T; locale: Locale } {
  const { locale } = useI18n();
  return { t: useT(locale), locale };
}

/** Nombre del rol. */
const ROLE_LABEL: Record<Role, DriveMessageKey> = {
  manager: 'team.role.manager',
  editor: 'team.role.editor',
  viewer: 'team.role.viewer',
};

/** El rol contado por lo que PERMITE HACER, no por su nombre: en segunda persona
 *  para el rol propio («puedes…») y en tercera al elegírselo a otra persona
 *  («podrá…»). Dos claves y no un `replace` sobre el texto: cambiar la persona de
 *  un verbo con una sustitución de cadena solo funciona en español. */
const ROLE_CAN: Record<Role, DriveMessageKey> = {
  viewer: 'team.roleCan.viewer',
  editor: 'team.roleCan.editor',
  manager: 'team.roleCan.manager',
};
const ROLE_WILL: Record<Role, DriveMessageKey> = {
  viewer: 'team.roleWill.viewer',
  editor: 'team.roleWill.editor',
  manager: 'team.roleWill.manager',
};

function canWrite(role: Role): boolean {
  return role === 'editor' || role === 'manager';
}

/** Tamaño legible; el separador decimal lo pone el idioma («1,5 MB» / «1.5 MB»).
 *  Las unidades (B, KB, MB…) son símbolos y NO se traducen. */
function formatSize(locale: Locale, bytes?: number): string {
  return bytes === undefined ? '—' : formatBytes(locale, bytes);
}

// --- distintivos ---------------------------------------------------------

/* Un solo juego de tokens, los de superficie clara. Hubo un `chrome` para la
 * variante sobre la cabecera grafito —ahí `text-muted` y `primary-text` no
 * llegaban a 3:1—; con la cabecera en crema esa rama se quedó sin llamadas. */
function RoleBadge({ role, t }: { role: Role; t: T }) {
  const label = t(ROLE_LABEL[role]);
  return (
    <span
      class={cx(
        'inline-flex shrink-0 items-center gap-1 rounded-sm border px-2 py-0.5 text-xs font-medium',
        role === 'manager'
          ? 'border-primary/40 text-primary-text'
          : role === 'editor'
            ? 'border-border text-text-muted'
            : 'border-border text-text-subtle',
      )}
      title={t('team.roleBadgeTitle', { role: label })}
    >
      {label}
    </span>
  );
}

function ArchivedBadge({ t }: { t: T }) {
  return (
    <span
      class={cx(
        'inline-flex shrink-0 items-center gap-1 rounded-sm border px-2 py-0.5 text-xs font-medium',
        'border-border text-text-subtle',
      )}
      title={t('team.archivedBadgeTitle')}
    >
      <Glyph name="lock" size={12} />
      {t('team.archivedBadge')}
    </span>
  );
}

// --- vista raíz: lista de unidades + crear -------------------------------

export function TeamDrivesView() {
  const toast = useToast();
  const { t } = useTeamT();
  const [drives, setDrives] = useState<TeamDrive[] | null>(null);
  const [error, setError] = useState<'session' | 'network' | null>(null);
  const [open, setOpen] = useState<TeamDrive | null>(null);
  const [createOpen, setCreateOpen] = useState(false);
  const [newName, setNewName] = useState('');
  const [creating, setCreating] = useState(false);

  const load = useCallback(async () => {
    setDrives(null);
    setError(null);
    try {
      setDrives(await api.list());
    } catch (e) {
      setError(e instanceof BffError && e.status === 401 ? 'session' : 'network');
    }
  }, []);

  useEffect(() => {
    void load();
  }, [load]);

  const onCreate = async () => {
    const name = newName.trim();
    if (!name || creating) return;
    setCreating(true);
    try {
      const created = await api.create(name);
      toast.notify({ tone: 'success', title: t('team.created', { name }) });
      setCreateOpen(false);
      setNewName('');
      await load();
      setOpen(created);
    } catch {
      toast.notify({ tone: 'danger', title: t('team.createFailed') });
    } finally {
      setCreating(false);
    }
  };

  if (open) {
    return (
      <TeamDriveDetail
        key={open.id}
        drive={open}
        onBack={() => {
          setOpen(null);
          void load();
        }}
      />
    );
  }

  return (
    <div class="h-full overflow-y-auto">
      <SettingsShell
        title={t('team.title')}
        // La frase que separa esto de «Mi unidad»: aquí la propiedad es de la
        // ORGANIZACIÓN. Es la única diferencia que cambia decisiones reales.
        description={t('team.description')}
        actions={
          <Button leadingIcon={<Icon name="plus" size={16} />} onClick={() => setCreateOpen(true)}>
            {t('team.new')}
          </Button>
        }
      >
        <SettingsSection title={t('team.listTitle')} description={t('team.listDescription')}>
          {drives === null && !error ? (
            <TeamDriveListSkeleton />
          ) : error ? (
            <EmptyState
              title={t(error === 'session' ? 'team.error.sessionTitle' : 'team.error.listTitle')}
              description={t(error === 'session' ? 'team.error.sessionBody' : 'team.error.network')}
              tone="error"
              action={
                error === 'session' ? (
                  <Button size="sm" onClick={() => location.reload()}>
                    {t('team.error.sessionCta')}
                  </Button>
                ) : (
                  <Button variant="secondary" size="sm" onClick={() => void load()}>
                    {t('team.retry')}
                  </Button>
                )
              }
            />
          ) : drives && drives.length === 0 ? (
            <EmptyState
              title={t('team.empty.title')}
              description={t('team.empty.body')}
              spot="emptyDrive"
              action={
                <Button
                  size="sm"
                  leadingIcon={<Icon name="plus" size={16} />}
                  onClick={() => setCreateOpen(true)}
                >
                  {t('team.empty.cta')}
                </Button>
              }
            />
          ) : (
            <ul class="divide-border/60 border-border divide-y rounded-md border">
              {drives!.map((d) => (
                <li
                  key={d.id}
                  class="group hover:bg-bg-subtle relative flex items-center gap-3 px-3 py-2.5 transition-colors duration-150"
                >
                  <span class="text-text-muted grid h-9 w-9 shrink-0 place-items-center">
                    <Glyph name="users" size={22} />
                  </span>
                  <span class="min-w-0 flex-1">
                    <button
                      type="button"
                      onClick={() => setOpen(d)}
                      title={t('team.openTitle', { name: d.name })}
                      class="text-text sytue-focus-ring block max-w-full truncate rounded text-left font-medium hover:underline pointer-coarse:after:absolute pointer-coarse:after:inset-0 pointer-coarse:after:content-['']"
                    >
                      {d.name}
                    </button>
                    <span class="sytue-meta mt-0.5 block">{t(ROLE_CAN[d.role])}</span>
                    {/* En el teléfono las insignias bajan aquí, bajo la meta: a la
                        derecha, con «Abrir», no le dejaban sitio al nombre. */}
                    <span class="mt-1.5 flex flex-wrap gap-1.5 sm:hidden">
                      {d.archived_at ? <ArchivedBadge t={t} /> : null}
                      <RoleBadge role={d.role} t={t} />
                    </span>
                  </span>
                  <span class="flex shrink-0 items-center gap-3 max-sm:hidden">
                    {d.archived_at ? <ArchivedBadge t={t} /> : null}
                    <RoleBadge role={d.role} t={t} />
                  </span>
                  <Button variant="ghost" size="sm" class="relative" onClick={() => setOpen(d)}>
                    {t('team.open')}
                  </Button>
                </li>
              ))}
            </ul>
          )}
        </SettingsSection>
      </SettingsShell>

      <Modal
        open={createOpen}
        onClose={() => setCreateOpen(false)}
        title={t('team.create.title')}
        footer={
          <>
            <Button variant="ghost" onClick={() => setCreateOpen(false)}>
              {t('team.create.cancel')}
            </Button>
            <Button onClick={() => void onCreate()} loading={creating} disabled={!newName.trim()}>
              {t('team.create.submit')}
            </Button>
          </>
        }
      >
        <FieldGroup label={t('team.create.nameLabel')} htmlFor="team-drive-name">
          <Input
            id="team-drive-name"
            value={newName}
            placeholder={t('team.create.namePlaceholder')}
            aria-describedby="team-drive-name-hint"
            onInput={(e) => setNewName(e.currentTarget.value)}
            onKeyDown={(e) => {
              if (e.key === 'Enter') void onCreate();
            }}
          />
          <FieldHint id="team-drive-name-hint">{t('team.create.nameHint')}</FieldHint>
        </FieldGroup>
        <p class="text-text-muted mt-3 text-sm leading-relaxed">{t('team.create.note')}</p>
      </Modal>
    </div>
  );
}

// --- detalle de una unidad: navegación + miembros ------------------------

function TeamDriveDetail({ drive, onBack }: { drive: TeamDrive; onBack: () => void }) {
  const toast = useToast();
  const { t, locale } = useTeamT();
  // Pila de carpetas navegadas (sin la raíz): breadcrumb + carpeta actual.
  const [stack, setStack] = useState<{ id: string; name: string }[]>([]);
  const [items, setItems] = useState<TeamNode[] | null>(null);
  const [nextCursor, setNextCursor] = useState<string | null>(null);
  const [loadingMore, setLoadingMore] = useState(false);
  const [error, setError] = useState<'denied' | 'network' | null>(null);
  const [busy, setBusy] = useState(false);
  const [name, setName] = useState(drive.name);
  const [archivedAt, setArchivedAt] = useState<string | null>(drive.archived_at ?? null);

  const [newFolderOpen, setNewFolderOpen] = useState(false);
  const [folderName, setFolderName] = useState('');
  const [pendingDelete, setPendingDelete] = useState<TeamNode | null>(null);
  const [renameOpen, setRenameOpen] = useState(false);
  const [renameValue, setRenameValue] = useState(drive.name);
  const [membersOpen, setMembersOpen] = useState(false);
  const [papeleraAbierta, setPapeleraAbierta] = useState(false);
  const [uploading, setUploading] = useState(false);
  const fileInput = useRef<HTMLInputElement>(null);

  const role = drive.role;
  const writable = canWrite(role);
  const isManager = role === 'manager';
  const currentFolder = stack.length > 0 ? stack[stack.length - 1]!.id : undefined;
  const epochRef = useRef(0);
  // El mismo orden recordado que «Mi unidad»; cambiarlo vuelve a pedir la carpeta.
  const { orden, ordenarPor, leido: ordenLeido } = useOrdenRecordado();

  const load = useCallback(
    async (folder?: string) => {
      const e = ++epochRef.current;
      setItems(null);
      setNextCursor(null);
      setError(null);
      try {
        const page = await api.children(drive.id, folder, undefined, orden);
        if (epochRef.current !== e) return;
        // El servicio pagina por `lower(name)`: «informe 10» antes que «informe 2» y la
        // «Á» detrás de la «z». Si la carpeta ha llegado entera, se ordena como «Mi unidad».
        setItems(page.nextCursor ? page.items : ordenarRecursos(page.items, orden, locale));
        setNextCursor(page.nextCursor ?? null);
      } catch (err) {
        if (epochRef.current !== e) return;
        // 403/404: se revocó tu acceso o la unidad dejó de existir (deny-by-default).
        setError(
          err instanceof BffError && (err.status === 403 || err.status === 404)
            ? 'denied'
            : 'network',
        );
      }
    },
    [drive.id, orden, locale],
  );

  useEffect(() => {
    if (ordenLeido) void load(currentFolder);
  }, [load, currentFolder, ordenLeido]);

  const loadMore = useCallback(async () => {
    if (!nextCursor || loadingMore) return;
    setLoadingMore(true);
    const e = epochRef.current;
    try {
      const page = await api.children(drive.id, currentFolder, nextCursor, orden);
      if (epochRef.current !== e) return;
      setItems((prev) => [...(prev ?? []), ...page.items]);
      setNextCursor(page.nextCursor ?? null);
    } catch {
      toast.notify({ tone: 'danger', title: t('team.loadMoreFailed') });
    } finally {
      setLoadingMore(false);
    }
  }, [drive.id, currentFolder, nextCursor, orden, loadingMore, toast, t]);

  const openFolder = (node: TeamNode) => setStack((s) => [...s, { id: node.id, name: node.name }]);
  const goToDepth = (depth: number) => setStack((s) => s.slice(0, depth));

  // Vista previa: la misma que en el resto de Drive. Antes pulsar un fichero
  // aquí lo DESCARGABA, así que la misma acción hacía cosas distintas según la
  // superficie en la que estuvieras.
  const [preview, setPreview] = useState<TeamNode | null>(null);

  const onOpen = (node: TeamNode) => {
    // Sin vista previa para ese tipo, se conserva lo de siempre: descargar. Es
    // mejor que abrir un diálogo vacío para decir que no se puede enseñar.
    if (previewKind(comoRecurso(node))) setPreview(node);
    else onDownload(node);
  };

  const onDownload = (node: TeamNode) => {
    const a = document.createElement('a');
    a.href = downloadHref(drive.id, node.id);
    a.download = node.name;
    a.rel = 'noopener';
    a.click();
  };

  const onCreateFolder = async () => {
    const n = folderName.trim();
    if (!n || busy) return;
    setBusy(true);
    try {
      await api.createFolder(drive.id, n, currentFolder);
      toast.notify({ tone: 'success', title: t('team.newFolder.created', { name: n }) });
      setNewFolderOpen(false);
      setFolderName('');
      await load(currentFolder);
    } catch (e) {
      toast.notify({
        tone: 'danger',
        title: t(
          e instanceof BffError && e.status === 403
            ? 'team.newFolder.denied'
            : 'team.newFolder.failed',
        ),
      });
    } finally {
      setBusy(false);
    }
  };

  const onUpload = async (e: Event) => {
    const input = e.currentTarget as HTMLInputElement;
    const files = Array.from(input.files ?? []);
    input.value = '';
    if (files.length === 0) return;
    setUploading(true);
    const fallidos: string[] = [];
    let sinSitio = false;
    for (const file of files) {
      try {
        await api.upload(drive.id, currentFolder, file);
      } catch (e) {
        fallidos.push(file.name);
        sinSitio ||= e instanceof BffError && e.status === 507;
      }
    }
    const failed = fallidos.length;
    setUploading(false);
    // Plurales por `Intl.PluralRules` (formas del catálogo), no por `length === 1`.
    if (failed === 0) {
      toast.notify({ tone: 'success', title: t('team.upload.done', { count: files.length }) });
    } else {
      toast.notify({
        tone: 'danger',
        title: t(sinSitio ? 'files.upload.quota' : 'team.upload.partial', {
          uploaded: files.length - failed,
          count: files.length,
        }),
        description: primerosNombres(fallidos, (count) => t('files.upload.andMore', { count })),
      });
    }
    await load(currentFolder);
  };

  const onDelete = async (node: TeamNode) => {
    setBusy(true);
    try {
      await api.trash(drive.id, node);
      toast.notify({
        tone: 'success',
        title: t('team.delete.done', { name: node.name }),
        action: { label: t('files.delete.undo'), onClick: () => void restaurar(node) },
      });
      await load(currentFolder);
    } catch {
      toast.notify({ tone: 'danger', title: t('team.delete.failed') });
    } finally {
      setBusy(false);
      setPendingDelete(null);
    }
  };

  /** Lo saca de la papelera de la unidad; `true` si salió. */
  const restaurar = async (node: TeamNode): Promise<boolean> => {
    try {
      const { name: como } = await api.restaurar(drive.id, node);
      toast.notify({ tone: 'success', title: t('trash.restored', { name: como }) });
      await load(currentFolder);
      return true;
    } catch {
      toast.notify({ tone: 'danger', title: t('trash.restoreFailed') });
      return false;
    }
  };

  const onRename = async () => {
    const n = renameValue.trim();
    if (!n || busy) return;
    if (n === name) {
      setRenameOpen(false);
      return;
    }
    setBusy(true);
    try {
      const updated = await api.rename(drive.id, n);
      setName(updated.name);
      toast.notify({ tone: 'success', title: t('team.rename.done', { name: updated.name }) });
      setRenameOpen(false);
    } catch (e) {
      toast.notify({
        tone: 'danger',
        title: t(
          e instanceof BffError && e.status === 403 ? 'team.rename.denied' : 'team.rename.failed',
        ),
      });
    } finally {
      setBusy(false);
    }
  };

  const onToggleArchive = async () => {
    const next = !archivedAt;
    setBusy(true);
    try {
      const updated = await api.setArchived(drive.id, next);
      setArchivedAt(updated.archived_at ?? null);
      toast.notify({
        tone: 'success',
        title: t(next ? 'team.archive.done' : 'team.unarchive.done'),
      });
    } catch {
      toast.notify({ tone: 'danger', title: t('team.archive.failed') });
    } finally {
      setBusy(false);
    }
  };

  return (
    <div class="flex h-full flex-col">
      {/* Cabecera de la unidad: volver + nombre + rol/estado. */}
      <div class="bg-surface text-text border-border flex flex-wrap items-center gap-x-3 gap-y-2 border-b px-4 py-2.5 sm:px-6">
        <button
          type="button"
          onClick={onBack}
          class="text-text/80 hover:bg-surface-sunken hover:text-text sytue-focus-ring rounded-control inline-flex items-center gap-1 px-2 py-1 text-sm font-medium transition-colors duration-150 pointer-coarse:min-h-[max(44px,2.75rem)]"
        >
          <Icon name="chevronLeft" size={14} />
          {t('team.back')}
        </button>
        <Migas
          label={t('team.breadcrumb')}
          galonInicial
          acotar="max-w-[40vw]"
          migas={[
            { clave: '', nombre: name, onIr: () => goToDepth(0) },
            ...stack.map((s, i) => ({ clave: s.id, nombre: s.name, onIr: () => goToDepth(i + 1) })),
          ]}
          class="grow flex-wrap"
        />

        {/* A todo el ancho en el teléfono, para que lo que no cabe baje a otra fila: con
            `shrink-0` se salía por la derecha. */}
        <div class="ml-auto flex flex-wrap items-center gap-2 max-sm:w-full sm:shrink-0">
          <SelectorOrden orden={orden} onOrdenar={ordenarPor} t={t} />
          {archivedAt ? <ArchivedBadge t={t} /> : null}
          <RoleBadge role={role} t={t} />
          {writable ? (
            <>
              <Button
                variant="secondary"
                size="sm"
                onClick={() => setNewFolderOpen(true)}
                disabled={busy}
              >
                {t('team.newFolder')}
              </Button>
              <Button
                variant="primary"
                size="sm"
                onClick={() => fileInput.current?.click()}
                disabled={busy}
                loading={uploading}
                leadingIcon={<Icon name="plus" size={16} />}
              >
                {t('team.upload')}
              </Button>
              <input
                ref={fileInput}
                type="file"
                multiple
                class="hidden"
                onChange={(e) => void onUpload(e)}
                aria-hidden="true"
                tabIndex={-1}
              />
              <Button variant="ghost" size="sm" onClick={() => setPapeleraAbierta(true)}>
                {t('trash.title')}
              </Button>
            </>
          ) : null}
          {isManager ? (
            <>
              <Button
                variant="secondary"
                size="sm"
                onClick={() => setMembersOpen(true)}
                disabled={busy}
              >
                {t('team.members')}
              </Button>
              <Button
                variant="ghost"
                size="sm"
                onClick={() => {
                  setRenameValue(name);
                  setRenameOpen(true);
                }}
                disabled={busy}
              >
                {t('team.rename')}
              </Button>
              <Button
                variant="ghost"
                size="sm"
                onClick={() => void onToggleArchive()}
                disabled={busy}
              >
                {t(archivedAt ? 'team.unarchive' : 'team.archive')}
              </Button>
            </>
          ) : null}
        </div>
      </div>

      {/* Contenido de la carpeta actual. */}
      <div class="min-h-0 flex-1 overflow-y-auto">
        {items === null && !error ? (
          <TeamDriveListSkeleton />
        ) : error ? (
          <div class="grid h-full place-items-center p-6">
            <EmptyState
              title={t(error === 'denied' ? 'team.detail.deniedTitle' : 'team.detail.loadTitle')}
              description={t(error === 'denied' ? 'team.detail.deniedBody' : 'team.error.network')}
              tone="error"
              action={
                error === 'denied' ? (
                  <Button variant="secondary" size="sm" onClick={onBack}>
                    {t('team.detail.backCta')}
                  </Button>
                ) : (
                  <Button variant="secondary" size="sm" onClick={() => void load(currentFolder)}>
                    {t('team.retry')}
                  </Button>
                )
              }
            />
          </div>
        ) : items && items.length === 0 ? (
          <div class="grid h-full place-items-center p-6">
            <EmptyState
              title={t('team.folder.emptyTitle')}
              description={t(writable ? 'team.folder.emptyWritable' : 'team.folder.emptyReadonly')}
              spot="emptyDrive"
              action={
                writable ? (
                  <Button
                    size="sm"
                    leadingIcon={<Icon name="plus" size={16} />}
                    onClick={() => fileInput.current?.click()}
                  >
                    {t('team.folder.uploadCta')}
                  </Button>
                ) : undefined
              }
            />
          </div>
        ) : (
          <>
            <ul class="px-3 pb-2 max-sm:px-1">
              {items!.map((node) => (
                <li
                  key={node.id}
                  class="group border-border/60 hover:bg-bg-subtle relative flex items-center gap-3 border-b px-3 py-2 transition-colors duration-150"
                >
                  <span
                    class={cx(
                      'grid h-9 w-9 shrink-0 place-items-center',
                      node.isDirectory ? 'text-primary-text' : 'text-text-muted',
                    )}
                  >
                    <Glyph name={node.isDirectory ? 'folder' : 'file'} size={22} />
                  </span>
                  <span class="min-w-0 flex-1">
                    <button
                      type="button"
                      onClick={() => (node.isDirectory ? openFolder(node) : onOpen(node))}
                      title={t(node.isDirectory ? 'team.item.open' : 'team.item.preview', {
                        name: node.name,
                      })}
                      class="text-text sytue-focus-ring block max-w-full truncate rounded text-left font-medium hover:underline pointer-coarse:after:absolute pointer-coarse:after:inset-0 pointer-coarse:after:content-['']"
                    >
                      {node.name}
                    </button>
                    <span class="sytue-meta mt-0.5 block truncate tabular-nums">
                      {node.isDirectory ? t('team.folder.label') : formatSize(locale, node.size)}
                    </span>
                  </span>
                  {!node.isDirectory ? (
                    <button
                      type="button"
                      onClick={() => onDownload(node)}
                      title={t('team.item.download', { name: node.name })}
                      aria-label={t('team.item.download', { name: node.name })}
                      class="text-text-muted hover:bg-bg hover:text-text sytue-focus-ring rounded-control relative grid shrink-0 place-items-center p-1.5 opacity-0 transition-[opacity,color] duration-150 group-hover:opacity-100 focus-visible:opacity-100 pointer-coarse:min-h-[max(44px,2.75rem)] pointer-coarse:min-w-[max(44px,2.75rem)] pointer-coarse:opacity-100"
                    >
                      <Glyph name="download" size={18} />
                    </button>
                  ) : null}
                  {writable ? (
                    <button
                      type="button"
                      onClick={() => setPendingDelete(node)}
                      disabled={busy}
                      title={t('team.item.delete', { name: node.name })}
                      aria-label={t('team.item.delete', { name: node.name })}
                      class="text-text-muted hover:bg-danger-bg hover:text-danger-text sytue-focus-ring rounded-control relative grid shrink-0 place-items-center p-1.5 opacity-0 transition-[opacity,color] duration-150 group-hover:opacity-100 focus-visible:opacity-100 disabled:pointer-events-none disabled:opacity-40 pointer-coarse:min-h-[max(44px,2.75rem)] pointer-coarse:min-w-[max(44px,2.75rem)] pointer-coarse:enabled:opacity-100"
                    >
                      <Glyph name="trash" size={18} />
                    </button>
                  ) : null}
                </li>
              ))}
            </ul>
            {nextCursor !== null ? (
              <div class="flex justify-center py-4">
                <Button
                  variant="secondary"
                  size="sm"
                  loading={loadingMore}
                  onClick={() => void loadMore()}
                >
                  {t('team.loadMore')}
                </Button>
              </div>
            ) : null}
          </>
        )}
      </div>

      {/* Nueva carpeta */}
      <Modal
        open={newFolderOpen}
        onClose={() => setNewFolderOpen(false)}
        title={t('team.newFolder.title')}
        footer={
          <>
            <Button variant="ghost" onClick={() => setNewFolderOpen(false)}>
              {t('team.create.cancel')}
            </Button>
            <Button
              onClick={() => void onCreateFolder()}
              loading={busy}
              disabled={!folderName.trim()}
            >
              {t('team.create.submit')}
            </Button>
          </>
        }
      >
        <FieldGroup label={t('team.newFolder.label')} htmlFor="team-folder-name">
          <Input
            id="team-folder-name"
            value={folderName}
            placeholder={t('team.newFolder.placeholder')}
            onInput={(e) => setFolderName(e.currentTarget.value)}
            onKeyDown={(e) => {
              if (e.key === 'Enter') void onCreateFolder();
            }}
          />
        </FieldGroup>
      </Modal>

      {/* Renombrar unidad */}
      <Modal
        open={renameOpen}
        onClose={() => setRenameOpen(false)}
        title={t('team.rename.title')}
        footer={
          <>
            <Button variant="ghost" onClick={() => setRenameOpen(false)}>
              {t('team.create.cancel')}
            </Button>
            <Button onClick={() => void onRename()} loading={busy} disabled={!renameValue.trim()}>
              {t('team.rename')}
            </Button>
          </>
        }
      >
        <FieldGroup label={t('team.rename.label')} htmlFor="team-rename">
          <Input
            id="team-rename"
            value={renameValue}
            onInput={(e) => setRenameValue(e.currentTarget.value)}
            onKeyDown={(e) => {
              if (e.key === 'Enter') void onRename();
            }}
          />
        </FieldGroup>
      </Modal>

      {/* Confirmar borrado */}
      <Modal
        open={pendingDelete !== null}
        onClose={() => setPendingDelete(null)}
        title={t(pendingDelete?.isDirectory ? 'team.delete.folderTitle' : 'team.delete.fileTitle')}
        size="sm"
        footer={
          <>
            <Button variant="ghost" onClick={() => setPendingDelete(null)} disabled={busy}>
              {t('team.create.cancel')}
            </Button>
            <Button
              variant="danger"
              loading={busy}
              onClick={() => pendingDelete && void onDelete(pendingDelete)}
            >
              {t('team.delete.cta')}
            </Button>
          </>
        }
      >
        <p class="text-text-muted text-base">
          {t('team.delete.body', { name: pendingDelete?.name ?? '' })}
        </p>
      </Modal>

      {papeleraAbierta ? (
        <PapeleraDialog
          driveId={drive.id}
          restaurar={restaurar}
          onClose={() => setPapeleraAbierta(false)}
        />
      ) : null}

      {/* Administración de miembros (solo gestor) */}
      {membersOpen ? (
        <MembersDialog driveId={drive.id} driveName={name} onClose={() => setMembersOpen(false)} />
      ) : null}

      {/*
        La MISMA vista previa que en «Mi unidad» y en «Compartido conmigo»: el
        PDF lo dibuja Sytue PDF y la ofimática la pinta el visor de Docs. Se le
        pasan `drive`+`file` porque el contenido de una unidad de equipo está
        aislado por unidad (RLS) y no se alcanza por la ruta de la personal.
      */}
      {preview ? (
        <PreviewDialog
          item={comoRecurso(preview)}
          drive={drive.id}
          file={preview.id}
          inlineSrc={`${downloadHref(drive.id, preview.id)}&disposition=inline`}
          onClose={() => setPreview(null)}
          onDownload={() => onDownload(preview)}
        />
      ) : null}
    </div>
  );
}

// --- la papelera de la unidad --------------------------------------------

/**
 * Lo que se ha tirado en la unidad, para devolverlo. «Enviar a la papelera de la unidad»
 * no tenía dónde mirar después: a los 30 días se borraba sin que nadie pudiera sacarlo.
 */
function PapeleraDialog({
  driveId,
  restaurar,
  onClose,
}: {
  driveId: string;
  restaurar: (node: TeamNode) => Promise<boolean>;
  onClose: () => void;
}) {
  const { t, locale } = useTeamT();
  const [items, setItems] = useState<TeamNode[] | null>(null);
  const [error, setError] = useState(false);
  const [busy, setBusy] = useState(false);

  const load = useCallback(async () => {
    setItems(null);
    setError(false);
    try {
      setItems(await api.papelera(driveId));
    } catch {
      setError(true);
    }
  }, [driveId]);
  useEffect(() => {
    void load();
  }, [load]);

  const onRestaurar = async (node: TeamNode) => {
    setBusy(true);
    if (await restaurar(node)) setItems((prev) => (prev ?? []).filter((x) => x.id !== node.id));
    setBusy(false);
  };

  return (
    <Modal open onClose={onClose} title={t('trash.title')}>
      {error ? (
        <EmptyState
          title={t('trash.errorTitle')}
          description={t('team.error.network')}
          tone="error"
          action={
            <Button variant="secondary" size="sm" onClick={() => void load()}>
              {t('team.retry')}
            </Button>
          }
        />
      ) : items === null ? (
        <TeamDriveListSkeleton />
      ) : items.length === 0 ? (
        <EmptyState title={t('trash.emptyTitle')} description={t('trash.emptyBody')} />
      ) : (
        <ul class="divide-border/60 divide-y" data-drive-papelera-unidad="">
          {items.map((node) => (
            <li key={node.id} class="flex items-center gap-3 py-2">
              <span class="text-text-muted grid h-9 w-9 shrink-0 place-items-center">
                <Glyph name={node.isDirectory ? 'folder' : 'file'} size={22} />
              </span>
              <span class="min-w-0 flex-1">
                <span class="text-text block truncate font-medium" title={node.name}>
                  {node.name}
                </span>
                <span class="sytue-meta mt-0.5 block truncate tabular-nums">
                  {node.isDirectory ? t('team.folder.label') : formatSize(locale, node.size)}
                </span>
              </span>
              <Button
                variant="secondary"
                size="sm"
                disabled={busy}
                onClick={() => void onRestaurar(node)}
              >
                {t('trash.restore')}
              </Button>
            </li>
          ))}
        </ul>
      )}
    </Modal>
  );
}

// --- diálogo de miembros -------------------------------------------------

const ROLES: Role[] = ['viewer', 'editor', 'manager'];

function MembersDialog({
  driveId,
  driveName,
  onClose,
}: {
  driveId: string;
  driveName: string;
  onClose: () => void;
}) {
  const toast = useToast();
  const { t } = useTeamT();
  const [members, setMembers] = useState<Member[] | null>(null);
  const [error, setError] = useState(false);
  const [subject, setSubject] = useState('');
  const [role, setRole] = useState<Role>('viewer');
  const [busy, setBusy] = useState(false);

  const load = useCallback(async () => {
    setMembers(null);
    setError(false);
    try {
      setMembers(await api.members(driveId));
    } catch {
      setError(true);
    }
  }, [driveId]);

  useEffect(() => {
    void load();
  }, [load]);

  /** El motivo concreto que devolvió el servicio manda sobre el genérico. */
  const failTitle = (e: unknown, fallback: DriveMessageKey) =>
    t(
      e instanceof BffError && e.status === 409
        ? 'team.member.lastManager'
        : e instanceof BffError && e.status === 403
          ? 'team.member.denied'
          : fallback,
    );

  const onAdd = async () => {
    const s = subject.trim();
    if (!s || busy) return;
    setBusy(true);
    try {
      await api.putMember(driveId, s, role);
      toast.notify({
        tone: 'success',
        title: t('team.member.added', { subject: s, role: t(ROLE_LABEL[role]) }),
      });
      setSubject('');
      await load();
    } catch (e) {
      toast.notify({ tone: 'danger', title: failTitle(e, 'team.member.addFailed') });
    } finally {
      setBusy(false);
    }
  };

  const onChangeRole = async (m: Member, next: Role) => {
    if (next === m.role || busy) return;
    setBusy(true);
    try {
      await api.putMember(driveId, m.subject, next);
      await load();
    } catch (e) {
      toast.notify({ tone: 'danger', title: failTitle(e, 'team.member.roleFailed') });
    } finally {
      setBusy(false);
    }
  };

  const onRemove = async (m: Member) => {
    setBusy(true);
    try {
      await api.removeMember(driveId, m.subject);
      await load();
    } catch (e) {
      toast.notify({ tone: 'danger', title: failTitle(e, 'team.member.removeFailed') });
    } finally {
      setBusy(false);
    }
  };

  return (
    <Modal open onClose={onClose} title={t('team.member.title', { name: driveName })}>
      <div class="space-y-4">
        {/* Añadir miembro */}
        <div class="border-border bg-bg-subtle flex flex-wrap items-end gap-2 rounded-lg border p-3">
          <FieldGroup
            label={t('team.member.subjectLabel')}
            htmlFor="member-subject"
            class="min-w-40 flex-1 max-sm:basis-full"
          >
            <Input
              id="member-subject"
              value={subject}
              placeholder={t('team.member.subjectPlaceholder')}
              onInput={(e) => setSubject(e.currentTarget.value)}
              onKeyDown={(e) => {
                if (e.key === 'Enter') void onAdd();
              }}
            />
          </FieldGroup>
          <FieldGroup
            label={t('team.member.roleLabel')}
            htmlFor="member-role"
            class="w-40 max-sm:w-full"
          >
            <Select
              id="member-role"
              value={role}
              aria-describedby="member-role-hint"
              onChange={(e) => setRole(e.currentTarget.value as Role)}
            >
              {ROLES.map((r) => (
                <option key={r} value={r}>
                  {t(ROLE_LABEL[r])}
                </option>
              ))}
            </Select>
          </FieldGroup>
          <Button
            class="max-sm:w-full"
            onClick={() => void onAdd()}
            loading={busy}
            disabled={!subject.trim()}
          >
            {t('team.member.add')}
          </Button>
          <FieldHint id="member-role-hint" class="basis-full">
            {t(ROLE_WILL[role])}
          </FieldHint>
        </div>

        {/* Lista de miembros */}
        {members === null && !error ? (
          <div class="space-y-2 py-2" aria-busy="true">
            {Array.from({ length: 3 }).map((_, i) => (
              <Skeleton key={i} height="2.25rem" />
            ))}
          </div>
        ) : error ? (
          <div class="text-text-muted flex items-center justify-between gap-3 py-4 text-sm">
            <span>{t('team.member.loadFailed')}</span>
            <Button variant="secondary" size="sm" onClick={() => void load()}>
              {t('team.retry')}
            </Button>
          </div>
        ) : (
          <ul class="divide-border border-border divide-y overflow-hidden rounded-lg border">
            {members!.map((m) => (
              <li
                key={m.subject}
                class="flex items-center gap-3 px-3 py-2 max-sm:flex-wrap max-sm:gap-y-1"
              >
                <span
                  class="text-text min-w-0 flex-1 truncate text-sm font-medium max-sm:basis-full"
                  title={m.subject}
                >
                  {m.subject}
                </span>
                <Select
                  class="max-sm:flex-1"
                  aria-label={t('team.member.roleAria', { subject: m.subject })}
                  value={m.role}
                  onChange={(e) => void onChangeRole(m, e.currentTarget.value as Role)}
                  disabled={busy}
                >
                  {ROLES.map((r) => (
                    <option key={r} value={r}>
                      {t(ROLE_LABEL[r])}
                    </option>
                  ))}
                </Select>
                <button
                  type="button"
                  onClick={() => void onRemove(m)}
                  disabled={busy}
                  title={t('team.member.remove', { subject: m.subject })}
                  aria-label={t('team.member.remove', { subject: m.subject })}
                  class="text-text-muted hover:bg-danger-bg hover:text-danger-text sytue-focus-ring rounded-control grid shrink-0 place-items-center p-1.5 transition-colors duration-150 disabled:pointer-events-none disabled:opacity-40 pointer-coarse:min-h-[max(44px,2.75rem)] pointer-coarse:min-w-[max(44px,2.75rem)]"
                >
                  <Glyph name="trash" size={16} />
                </button>
              </li>
            ))}
          </ul>
        )}
        {members !== null && members.length > 0 ? (
          <p class="sytue-meta">{t('team.member.note')}</p>
        ) : null}
      </div>
    </Modal>
  );
}

// --- esqueleto de carga --------------------------------------------------

function TeamDriveListSkeleton() {
  const { t } = useTeamT();
  return (
    <SkeletonRows
      class="px-3 max-sm:px-1"
      rows={6}
      lead="tile"
      label={t('team.loading')}
      meta={[{ width: '60px', height: '1.1rem' }]}
    />
  );
}
