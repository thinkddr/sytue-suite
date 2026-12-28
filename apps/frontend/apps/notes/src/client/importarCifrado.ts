/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * REIMPORTAR UN CUADERNO CIFRADO (.onex / HTML nativo) EN EL CLIENTE.
 *
 * El servidor y el BFF rechazan cualquier volcado cifrado (zero-knowledge: nunca
 * reciben la contraseña ni descifran una copia del usuario, ver `onexGuard.ts` y
 * `backup_guard.go`). Aquí el navegador:
 *
 *   1. Reconoce y valida estrictamente el volcado cifrado en local (mismas reglas
 *      que `model.LeerNativoTransferencia` y `ValidateEncryptedBackup`, sin claves
 *      duplicadas ni campos desconocidos ni restos en claro).
 *   2. Verifica la contraseña del volcado y descifra cada nota en memoria para
 *      enseñar la vista previa saneada antes de escribir nada.
 *   3. Al confirmar, crea un cuaderno cifrado NUEVO con sal y clave nuevas, resella
 *      cada nota con la nueva clave (IV nuevo por nota) y las sube por el endpoint
 *      cifrado existente (`POST /api/notebooks/{id}/encrypted-notes`).
 */
import { parse } from 'lossless-json';
import { enTandas, saneaHtmlDeDocumento } from '@sytue/ui';
import { ESQUEMA_ADJUNTO } from '@sytue/ui/browser/bloques-de-notas';
import type {
  Note,
  NoteInput,
  NoteKind,
  NoteVisibility,
  Notebook,
  NotebookInput,
  NotebookLayout,
} from '@sytue/api-clients';
import {
  desempaquetar,
  empaquetar,
  type ClaroDeNota,
  type ClaveConBytes,
  type NotesCrypto,
} from './crypto.js';
import { EncryptedBackupUnavailable, formatoImportable } from './onexGuard.js';
import { conClientId } from './cola.js';

const MAX_IMPORT_BYTES = 32 * 1024 * 1024;
const MAX_CIPHER_LEN = 16 * 1024 * 1024;
const MIN_KDF_ITERATIONS = 210_000;
const MAX_KDF_ITERATIONS = 10_000_000;
const APERTURA_VOLCADO_HTML = '<script type="application/json" id="sytue-notepads-volcado">';
const CONSERVAR_PREVIEW = { conservar: ['input'], esquemas: [ESQUEMA_ADJUNTO] } as const;

const CLAVES_RAIZ = new Set(['formato', 'version', 'exportado_en', 'notebook', 'notas']);
const CLAVES_CRYPTO = new Set(['v', 'kdf', 'salt', 'iterations', 'check']);
const CLAVES_CUADERNO = new Set([
  'id',
  'owner_sub',
  'parent_id',
  'title',
  'emoji',
  'color',
  'layout',
  'visibility',
  'indexable',
  'encrypted',
  'crypto',
  'room_id',
  'public_token',
  'position',
  'created_at',
  'updated_at',
  'daily_date',
  'archived_at',
  'note_count',
  'read_only',
  'edit_requested',
]);
const CLAVES_NOTA = new Set([
  'id',
  'notebook_id',
  'owner_sub',
  'kind',
  'title',
  'content',
  'content_cipher',
  'data',
  'data_json',
  'x',
  'y',
  'col',
  'position',
  'width',
  'group_id',
  'collapsed',
  'checked',
  'pinned',
  'checked_at',
  'cancelled_at',
  'visibility',
  'indexable',
  'states',
  'links',
  'created_at',
  'updated_at',
  'repeated_into',
]);
const TIPOS_NOTA = new Set<NoteKind>([
  'text',
  'todo',
  'image',
  'file',
  'link',
  'color',
  'launcher',
  'crossref',
  'doc',
  'drive',
  'event',
  'room',
]);
const DISPOSICIONES = new Set<NotebookLayout>(['tree', 'free', 'columns', 'list']);
const VISIBILIDADES = new Set<NoteVisibility>(['private', 'personal', 'organization', 'public']);
const RE_HEX = /^#[0-9a-fA-F]{6}$/;

/** Una nota del volcado cifrado ya validada en su sobre externo. */
export interface NotaEnVolcadoCifrado {
  kind: NoteKind;
  content_cipher: string;
  x: number;
  y: number;
  col: number;
  position: number;
  width: number;
  collapsed: boolean;
  checked: boolean;
  pinned: boolean;
  cancelled_at?: string;
  created_at?: string;
  updated_at?: string;
}

/** Volcado `.onex` (o HTML nativo) de un cuaderno cifrado, validado en local. */
export interface VolcadoCifrado {
  notebook: {
    title: string;
    emoji: string;
    color: string;
    layout: NotebookLayout;
    visibility: NoteVisibility;
    created_at?: string;
    updated_at?: string;
  };
  crypto: NotesCrypto;
  notas: NotaEnVolcadoCifrado[];
}

/** Nota descifrada lista para resellarse con la clave del nuevo cuaderno. */
export interface NotaCifradaDescifrada {
  origen: NotaEnVolcadoCifrado;
  claro: ClaroDeNota;
}

/** Estado necesario para confirmar la importación tras la vista previa local. */
export interface DatosImportacionCifrada {
  archivo: VolcadoCifrado;
  notas: NotaCifradaDescifrada[];
  descartadasPrevias: number;
  claveDestino: CryptoKey;
  cryptoDestino: NotesCrypto;
  /** Los bytes de `claveDestino`, para el llavero; se borran al guardarlos. */
  bytesDestino?: ClaveConBytes['bytes'];
}

/** Lo mínimo del cliente HTTP que necesita la importación cifrada. */
export interface ServicioImportacionCifrada {
  createNotebook: (input: NotebookInput) => Promise<Notebook>;
  createNote: (notebookId: string, input: NoteInput) => Promise<Note>;
}

const normalizarClave = (k: string): string =>
  k.toLowerCase().replaceAll('ſ', 's').replaceAll('K', 'k');

function esObjeto(v: unknown): v is Record<string, unknown> {
  return Boolean(v && typeof v === 'object' && !Array.isArray(v));
}

function leerCampoUnico(obj: Record<string, unknown>, nombre: string): unknown {
  const halladas = Object.keys(obj).filter((k) => normalizarClave(k) === nombre);
  if (halladas.length > 1) throw new EncryptedBackupUnavailable();
  return halladas.length ? obj[halladas[0]!] : undefined;
}

function soloClavesPermitidas(
  obj: Record<string, unknown>,
  permitidas: ReadonlySet<string>,
): boolean {
  const vistas = new Set<string>();
  for (const k of Object.keys(obj)) {
    const n = normalizarClave(k);
    if (!permitidas.has(n) || vistas.has(n)) return false;
    vistas.add(n);
  }
  return true;
}

function enteroSeguro(v: unknown, porDefecto = 0): number | null {
  if (v === undefined || v === null) return porDefecto;
  const n = Number(v);
  return Number.isSafeInteger(n) ? n : null;
}

function textoOpcional(v: unknown): string | null {
  if (v === undefined || v === null) return '';
  return typeof v === 'string' ? v : null;
}

function extraerVolcadoHTML(raw: string): string | null {
  const i = raw.indexOf(APERTURA_VOLCADO_HTML);
  if (i < 0) return null;
  const inicio = i + APERTURA_VOLCADO_HTML.length;
  const fin = raw.indexOf('</script>', inicio);
  if (fin < 0) return null;
  return raw.slice(inicio, fin).trim();
}

function validarCrypto(raw: unknown): NotesCrypto | null {
  if (!esObjeto(raw) || !soloClavesPermitidas(raw, CLAVES_CRYPTO)) return null;
  const v = enteroSeguro(leerCampoUnico(raw, 'v'), -1);
  const kdf = leerCampoUnico(raw, 'kdf');
  const salt = leerCampoUnico(raw, 'salt');
  const iterations = enteroSeguro(leerCampoUnico(raw, 'iterations'), -1);
  const check = leerCampoUnico(raw, 'check');
  if (v !== 1 || kdf !== 'PBKDF2-SHA256') return null;
  if (iterations === null || iterations < MIN_KDF_ITERATIONS || iterations > MAX_KDF_ITERATIONS)
    return null;
  if (typeof salt !== 'string' || salt.length < 16 || salt.length > 256) return null;
  if (typeof check !== 'string' || check.length === 0 || check.length > 1024) return null;
  return { v: 1, kdf: 'PBKDF2-SHA256', salt, iterations, check };
}

function validarDataPublica(raw: unknown): boolean {
  if (raw === undefined || raw === null) return true;
  if (!esObjeto(raw)) return false;
  for (const [k, v] of Object.entries(raw)) {
    if (k !== 'client_id') return false;
    if (v != null && (typeof v !== 'string' || v === '' || new TextEncoder().encode(v).length > 64))
      return false;
  }
  return true;
}

function validarNotaCifrada(raw: unknown): NotaEnVolcadoCifrado {
  if (!esObjeto(raw) || !soloClavesPermitidas(raw, CLAVES_NOTA))
    throw new EncryptedBackupUnavailable();
  const cipher = leerCampoUnico(raw, 'content_cipher');
  if (typeof cipher !== 'string' || !cipher.startsWith('encv1:') || cipher.length > MAX_CIPHER_LEN)
    throw new EncryptedBackupUnavailable();
  const title = textoOpcional(leerCampoUnico(raw, 'title'));
  const content = textoOpcional(leerCampoUnico(raw, 'content'));
  const dataJson = textoOpcional(leerCampoUnico(raw, 'data_json'));
  const links = leerCampoUnico(raw, 'links');
  const states = leerCampoUnico(raw, 'states');
  const groupId = leerCampoUnico(raw, 'group_id');
  const repeatedInto = leerCampoUnico(raw, 'repeated_into');
  if (
    title !== '' ||
    content !== '' ||
    dataJson !== '' ||
    (Array.isArray(links) && links.length > 0) ||
    (links != null && !Array.isArray(links)) ||
    (Array.isArray(states) && states.length > 0) ||
    (states != null && !Array.isArray(states)) ||
    groupId != null ||
    repeatedInto != null ||
    !validarDataPublica(leerCampoUnico(raw, 'data'))
  ) {
    throw new EncryptedBackupUnavailable();
  }
  const kindRaw = textoOpcional(leerCampoUnico(raw, 'kind'));
  const kind = (kindRaw || 'text') as NoteKind;
  if (!TIPOS_NOTA.has(kind)) throw new EncryptedBackupUnavailable();
  const x = enteroSeguro(leerCampoUnico(raw, 'x'));
  const y = enteroSeguro(leerCampoUnico(raw, 'y'));
  const col = enteroSeguro(leerCampoUnico(raw, 'col'));
  const position = enteroSeguro(leerCampoUnico(raw, 'position'));
  const width = enteroSeguro(leerCampoUnico(raw, 'width'));
  if (x === null || y === null || col === null || position === null || width === null)
    throw new EncryptedBackupUnavailable();
  if (width !== 0 && (width < 80 || width > 1200)) throw new EncryptedBackupUnavailable();
  const collapsed = leerCampoUnico(raw, 'collapsed');
  const checked = leerCampoUnico(raw, 'checked');
  const pinned = leerCampoUnico(raw, 'pinned');
  if (
    (collapsed != null && typeof collapsed !== 'boolean') ||
    (checked != null && typeof checked !== 'boolean') ||
    (pinned != null && typeof pinned !== 'boolean')
  ) {
    throw new EncryptedBackupUnavailable();
  }
  const cancelledAt = textoOpcional(leerCampoUnico(raw, 'cancelled_at'));
  const createdAt = textoOpcional(leerCampoUnico(raw, 'created_at'));
  const updatedAt = textoOpcional(leerCampoUnico(raw, 'updated_at'));
  if (cancelledAt === null || createdAt === null || updatedAt === null)
    throw new EncryptedBackupUnavailable();
  if (Boolean(checked) && Boolean(cancelledAt)) throw new EncryptedBackupUnavailable();
  return {
    kind,
    content_cipher: cipher,
    x,
    y,
    col,
    position,
    width,
    collapsed: Boolean(collapsed),
    checked: Boolean(checked),
    pinned: Boolean(pinned),
    ...(cancelledAt ? { cancelled_at: cancelledAt } : {}),
    ...(createdAt ? { created_at: createdAt } : {}),
    ...(updatedAt ? { updated_at: updatedAt } : {}),
  };
}

/**
 * Inspecciona un fichero en local ANTES de enviarlo al servidor.
 *
 * - Devuelve `null` si no es un volcado cifrado (p. ej. Markdown, ZIP, Evernote o
 *   `.onex` en claro), para que siga el camino habitual.
 * - Devuelve `VolcadoCifrado` si es un `.onex` (o HTML nativo) cifrado limpio y
 *   listo para pedir la contraseña y descifrarse en local.
 * - Lanza `EncryptedBackupUnavailable` si es un volcado cifrado con restos en claro,
 *   claves ambiguas, campos desconocidos o estructura incompatible.
 */
export function leerVolcadoCifrado(datos: Uint8Array, nombre = ''): VolcadoCifrado | null {
  if (datos.byteLength > MAX_IMPORT_BYTES) throw new Error('backup too large');
  if (formatoImportable(datos, nombre) !== 'onex') return null;

  let texto: string;
  try {
    texto = new TextDecoder('utf-8', { fatal: true }).decode(datos);
  } catch {
    return null;
  }

  const embebido = extraerVolcadoHTML(texto);
  const fuente = embebido ?? texto;

  let doc: unknown;
  try {
    doc = parse(fuente, undefined, {
      onDuplicateKey: () => {
        throw new EncryptedBackupUnavailable();
      },
    });
  } catch (err) {
    if (err instanceof EncryptedBackupUnavailable) throw err;
    return null;
  }
  if (!esObjeto(doc)) return null;

  const bookRaw = leerCampoUnico(doc, 'notebook');
  if (!esObjeto(bookRaw)) return null;

  const encryptedRaw = leerCampoUnico(bookRaw, 'encrypted');
  const notasRaw = leerCampoUnico(doc, 'notas');
  if (encryptedRaw !== true) {
    if (Array.isArray(notasRaw)) {
      for (const item of notasRaw) {
        if (esObjeto(item)) {
          const cipher = leerCampoUnico(item, 'content_cipher');
          if (cipher != null && cipher !== '') throw new EncryptedBackupUnavailable();
        }
      }
    }
    return null;
  }

  if (!soloClavesPermitidas(doc, CLAVES_RAIZ)) throw new EncryptedBackupUnavailable();
  if (
    leerCampoUnico(doc, 'formato') !== 'sytue.notepads' ||
    enteroSeguro(leerCampoUnico(doc, 'version'), -1) !== 1
  ) {
    throw new EncryptedBackupUnavailable();
  }
  if (!soloClavesPermitidas(bookRaw, CLAVES_CUADERNO)) throw new EncryptedBackupUnavailable();
  if (
    leerCampoUnico(bookRaw, 'parent_id') != null ||
    Boolean(leerCampoUnico(bookRaw, 'room_id')) ||
    Boolean(leerCampoUnico(bookRaw, 'daily_date')) ||
    leerCampoUnico(bookRaw, 'archived_at') != null
  ) {
    throw new EncryptedBackupUnavailable();
  }

  const crypto = validarCrypto(leerCampoUnico(bookRaw, 'crypto'));
  if (!crypto) throw new EncryptedBackupUnavailable();

  const title = (textoOpcional(leerCampoUnico(bookRaw, 'title')) ?? '').trim();
  const emoji = (textoOpcional(leerCampoUnico(bookRaw, 'emoji')) ?? '').trim();
  const colorRaw = textoOpcional(leerCampoUnico(bookRaw, 'color')) ?? '';
  const layoutRaw = textoOpcional(leerCampoUnico(bookRaw, 'layout')) ?? '';
  const visRaw = textoOpcional(leerCampoUnico(bookRaw, 'visibility')) ?? '';
  const createdAt = textoOpcional(leerCampoUnico(bookRaw, 'created_at'));
  const updatedAt = textoOpcional(leerCampoUnico(bookRaw, 'updated_at'));
  if (
    !title ||
    Array.from(title).length > 200 ||
    Array.from(emoji).length > 16 ||
    createdAt === null ||
    updatedAt === null
  ) {
    throw new EncryptedBackupUnavailable();
  }

  const color = RE_HEX.test(colorRaw) ? colorRaw : '#86198f';
  const layout: NotebookLayout = DISPOSICIONES.has(layoutRaw as NotebookLayout)
    ? (layoutRaw as NotebookLayout)
    : 'tree';
  const visibility: NoteVisibility = VISIBILIDADES.has(visRaw as NoteVisibility)
    ? (visRaw as NoteVisibility)
    : 'personal';

  if (notasRaw != null && !Array.isArray(notasRaw)) throw new EncryptedBackupUnavailable();
  const notas: NotaEnVolcadoCifrado[] = [];
  for (const item of notasRaw ?? []) {
    notas.push(validarNotaCifrada(item));
  }

  return {
    notebook: {
      title,
      emoji,
      color,
      layout,
      visibility,
      ...(createdAt ? { created_at: createdAt } : {}),
      ...(updatedAt ? { updated_at: updatedAt } : {}),
    },
    crypto,
    notas,
  };
}

/**
 * Descifra en local todas las notas del volcado para mostrarlas en la vista previa
 * (saneadas) y dejarlas preparadas para resellarlas con la clave del nuevo cuaderno.
 */
export async function descifrarVolcadoCifrado(
  archivo: VolcadoCifrado,
  claveOrigen: CryptoKey,
): Promise<{
  notebook: Notebook;
  notasPreview: Note[];
  notasParaImportar: NotaCifradaDescifrada[];
  descartadas: number;
}> {
  const notasPreview: Note[] = [];
  const notasParaImportar: NotaCifradaDescifrada[] = [];
  let descartadas = 0;

  for (let i = 0; i < archivo.notas.length; i++) {
    const origen = archivo.notas[i]!;
    const claro = await desempaquetar(claveOrigen, origen.content_cipher, false);
    if (!claro || claro.links_json !== undefined) {
      descartadas++;
      continue;
    }
    notasParaImportar.push({ origen, claro });
    notasPreview.push({
      id: `preview-${i}`,
      notebook_id: 'preview',
      owner_sub: '',
      kind: origen.kind,
      title: claro.title,
      content: saneaHtmlDeDocumento(claro.content, CONSERVAR_PREVIEW),
      data: claro.data ?? {},
      x: origen.x,
      y: origen.y,
      col: origen.col,
      position: origen.position,
      width: origen.width || 260,
      collapsed: origen.collapsed,
      checked: origen.checked,
      pinned: origen.pinned,
      ...(origen.cancelled_at ? { cancelled_at: origen.cancelled_at } : {}),
      created_at: origen.created_at ?? '',
      updated_at: origen.updated_at ?? '',
    });
  }

  const notebook = {
    id: 'preview',
    owner_sub: '',
    title: archivo.notebook.title,
    emoji: archivo.notebook.emoji,
    color: archivo.notebook.color,
    layout: archivo.notebook.layout,
    visibility: archivo.notebook.visibility === 'private' ? 'private' : 'personal',
    indexable: false,
    encrypted: true,
    position: 0,
    note_count: notasPreview.length,
    created_at: archivo.notebook.created_at ?? '',
    updated_at: archivo.notebook.updated_at ?? '',
  } as Notebook;

  return { notebook, notasPreview, notasParaImportar, descartadas };
}

/**
 * Crea el nuevo cuaderno cifrado con sus parámetros recién derivados, resella cada
 * nota con la nueva clave (IV aleatorio por nota) y las sube al endpoint cifrado.
 */
export async function importarVolcadoCifrado(
  datos: DatosImportacionCifrada,
  api: ServicioImportacionCifrada,
): Promise<{ notebook: Notebook; importadas: number; descartadas: number }> {
  const { archivo, notas, descartadasPrevias, claveDestino, cryptoDestino } = datos;
  const cuaderno = await api.createNotebook({
    title: archivo.notebook.title,
    emoji: archivo.notebook.emoji,
    color: archivo.notebook.color,
    layout: archivo.notebook.layout,
    // Como `duplicar.ts`: privado sigue privado y el resto entra como personal,
    // nunca publicado ni compartido por sorpresa al restaurar una copia.
    visibility: archivo.notebook.visibility === 'private' ? 'private' : 'personal',
    indexable: false,
    encrypted: true,
    crypto: cryptoDestino,
  });

  const { hechos, fallidos } = await enTandas(notas, async ({ origen, claro }) => {
    const content_cipher = await empaquetar(claveDestino, claro);
    const input: NoteInput = conClientId(
      {
        kind: origen.kind,
        title: '',
        content: '',
        content_cipher,
        cipher_version: 2,
        expected_crypto: cryptoDestino,
        data: {},
        x: origen.x,
        y: origen.y,
        col: origen.col,
        position: origen.position,
        ...(origen.width >= 80 && origen.width <= 1200 ? { width: origen.width } : {}),
        collapsed: origen.collapsed,
        checked: origen.checked,
        ...(!origen.checked && origen.cancelled_at ? { cancelled: true } : {}),
        pinned: origen.pinned,
        indexable: false,
        links: [],
      },
      crypto.randomUUID(),
    );
    await api.createNote(cuaderno.id, input);
  });

  return {
    notebook: cuaderno,
    importadas: hechos.length,
    descartadas: descartadasPrevias + fallidos.length,
  };
}
