/* SPDX-License-Identifier: Apache-2.0 */
/**
 * Actividad reciente de «Mi unidad» leída de la bóveda post-cuántica de Drive en el
 * navegador (ADR 0078, ADR 0086).
 *
 * Vive en un módulo aparte cargado con `import()` DESPUÉS del primer pintado, solo cuando
 * el Hub indica que Drive vive en la bóveda (`enDispositivo`): así el paquete inicial del
 * portal no incluye `@sytue/offline` ni el motor de Drive.
 *
 * Solo lectura: abre la bóveda existente sin crearla, sin importarla y sin reanudar el
 * diario del dispositivo (`reanudar: false`), lee los últimos ficheros y la cierra de
 * inmediato (también al desmontar, cambiar de sesión o cerrar sesión).
 */
import { DriveClient, type SearchResult } from '@sytue/api-clients';
import { registerLogoutCleanup } from '@sytue/auth/client';
import { appUrl } from '@sytue/config';
import {
  openConsumerPrivateDrive,
  type ConsumerPrivateDrive,
  type OpenConsumerPrivateDriveOptions,
} from '@sytue/offline/vault/drive';
import { withBase } from '@sytue/ui';

/** Prefijo BFF del portal para la bóveda de Drive (rutas solo GET). */
export const RUTA_DRIVE_CIFRADO = '/api/drive-cifrado';

/** Prefijo con `BASE_URL` (`/one/api/drive-cifrado`). */
export const baseDelBffDrive = (): string =>
  withBase(import.meta.env.BASE_URL ?? '/', RUTA_DRIVE_CIFRADO);

/** Límite por defecto de ficheros recientes, igual que `/api/recent?limit=20`. */
const LIMITE_POR_DEFECTO = 20;

/** Epoch ms de Go `time.Time{}` (`0001-01-01T00:00:00Z`): significa «sin fecha». */
const TIEMPO_CERO_MS = Date.parse('0001-01-01T00:00:00Z');

export interface OpcionesDriveReciente {
  /** El `sub` de la sesión (`session.user.id`). */
  actor: string;
  /** La organización activa de la sesión (`session.user.tenant`). */
  tenant?: string | null | undefined;
  /** Organización para los enlaces a Drive (ADR 0056); por defecto `tenant`. */
  orgEnlace?: string | null | undefined;
  limit?: number | undefined;
  signal?: AbortSignal | undefined;
  /** Sustituible en pruebas. */
  abrir?: ((options: OpenConsumerPrivateDriveOptions) => Promise<ConsumerPrivateDrive>) | undefined;
  /** Sustituible en pruebas (sin `import.meta.env.BASE_URL`). */
  basePath?: string | undefined;
  /** Sustituible en pruebas (sin `window.location.origin`). */
  origin?: string | undefined;
}

interface LecturaActiva {
  readonly abort: () => void;
  readonly done: Promise<void>;
}

const lecturasActivas = new Set<LecturaActiva>();
let cierreRegistrado = false;

function asegurarLimpiezaDeLogout(): void {
  if (cierreRegistrado) return;
  cierreRegistrado = true;
  registerLogoutCleanup(() => cerrarLecturasDriveReciente());
}

/** Aborta cualquier lectura en curso de la bóveda de Drive y espera a que cierre su bóveda. */
export async function cerrarLecturasDriveReciente(): Promise<void> {
  const activas = [...lecturasActivas];
  for (const l of activas) l.abort();
  await Promise.all(activas.map((l) => l.done));
}

function texto(fila: Record<string, unknown>, clave: string): string {
  const valor = fila[clave];
  return typeof valor === 'string' ? valor : '';
}

function marcaTemporal(fila: Record<string, unknown>): number | undefined {
  const raw = texto(fila, 'updated_at');
  if (!raw) return undefined;
  const ms = Date.parse(raw);
  if (Number.isNaN(ms) || ms <= TIEMPO_CERO_MS) return undefined;
  return ms;
}

/**
 * Convierte las filas de `PrivateDriveRepository.recent()` a `SearchResult` de Sytue Hub.
 *
 * El enlace apunta a Drive con el prefijo de organización (ADR 0056) y el identificador
 * opaco del fichero (`/?file=<id>`, lo que entiende `PrivateFileBrowser` y a donde redirige
 * `/drive/files/<id>`): nunca saca el nombre ni la ruta en claro a la URL ni al servidor.
 */
export function mapearRecientesDeDrive(
  items: readonly { row: Record<string, unknown>; path: string }[],
  org?: string | null,
  limit = LIMITE_POR_DEFECTO,
): SearchResult[] {
  const tope = Math.max(1, limit);
  const salida: SearchResult[] = [];
  for (const { row } of items) {
    if (salida.length >= tope) break;
    if (row.deleted_at != null) continue;
    const id = texto(row, 'id');
    const title = texto(row, 'name');
    if (!id || !title) continue;
    const timestamp = marcaTemporal(row);
    const sizeBytes =
      typeof row.size_bytes === 'number' && Number.isFinite(row.size_bytes) && row.size_bytes >= 0
        ? row.size_bytes
        : undefined;
    const icon = texto(row, 'content_type') || undefined;
    salida.push({
      id,
      source: 'drive',
      title,
      url: appUrl('drive', `/?file=${encodeURIComponent(id)}`, org ?? undefined),
      ...(sizeBytes !== undefined ? { sizeBytes } : {}),
      ...(icon !== undefined ? { icon } : {}),
      ...(timestamp !== undefined ? { timestamp } : {}),
    });
  }
  return salida;
}

/**
 * Abre la bóveda existente de Drive en modo solo lectura (`reanudar: false`), lee los
 * ficheros recientes y cierra la bóveda de inmediato al terminar o abortar.
 *
 * Devuelve `null` si falta identidad o la lectura fue abortada; lanza si la bóveda está
 * bloqueada, no existe o falla (quien llama lo silencia y mantiene Drive en el aviso).
 */
export async function leerRecientesDriveBoveda(
  opciones: OpcionesDriveReciente,
): Promise<SearchResult[] | null> {
  if (!opciones.actor || !opciones.tenant) return null;
  if (opciones.signal?.aborted) return null;
  const origin = opciones.origin ?? (typeof window !== 'undefined' ? window.location.origin : '');
  if (!origin) return null;
  asegurarLimpiezaDeLogout();

  const local = new AbortController();
  const onParentAbort = () => local.abort();
  opciones.signal?.addEventListener('abort', onParentAbort, { once: true });

  let resolverDone!: () => void;
  const done = new Promise<void>((resolve) => {
    resolverDone = resolve;
  });
  const activa: LecturaActiva = { abort: () => local.abort(), done };
  lecturasActivas.add(activa);

  const basePath = opciones.basePath ?? baseDelBffDrive();
  const abrir = opciones.abrir ?? openConsumerPrivateDrive;

  let drive: ConsumerPrivateDrive | undefined;
  try {
    drive = await abrir({
      actor: opciones.actor,
      tenant: opciones.tenant,
      basePath,
      source: () => new DriveClient({ baseUrl: origin + basePath }),
      signal: local.signal,
      reanudar: false,
    });
    if (local.signal.aborted) return null;
    const pagina = await drive.repository.recent('', drive.signal);
    if (local.signal.aborted) return null;
    const org = opciones.orgEnlace === undefined ? opciones.tenant : opciones.orgEnlace;
    return mapearRecientesDeDrive(pagina.items, org, opciones.limit ?? LIMITE_POR_DEFECTO);
  } catch (error) {
    if (local.signal.aborted) return null;
    throw error;
  } finally {
    opciones.signal?.removeEventListener('abort', onParentAbort);
    try {
      await drive?.close().catch(() => {});
    } finally {
      lecturasActivas.delete(activa);
      resolverDone();
    }
  }
}
