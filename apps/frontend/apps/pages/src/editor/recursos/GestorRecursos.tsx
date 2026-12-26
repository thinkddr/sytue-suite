/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Imágenes y documentos del sitio: subir, elegir y eliminar, y las fotos libres del catálogo. Lo usan
 * el editor (imágenes, enlaces a un documento, imagen al compartir) y la ficha de un producto.
 */

import { useCallback, useEffect, useRef, useState } from 'preact/hooks';
import type { JSX } from 'preact';
import {
  Button,
  ConfirmDialog,
  EmptyState,
  Icon,
  IconButton,
  Input,
  Modal,
  SegmentedControl,
  Skeleton,
  enTandas,
  formatBytes,
} from '@sytue/ui';
import { contiene, type Locale } from '@sytue/i18n';
import { ruta } from '../../lib/rutas.js';
import { leerFallo } from '../../lib/ficha.js';
import { traductorDe } from '../contexto';

/** El mismo tope y los mismos tipos que el servicio, que es quien manda. */
const MAX_BYTES = 20 * 1024 * 1024;
const TIPOS = { imagen: ['image/jpeg', 'image/png'], documento: ['application/pdf'] };

export interface RecursoSitio {
  id: string;
  file: string;
  ext: string;
  name: string;
  bytes: number;
}

interface FotoLibre {
  id: string;
  fichero: string;
  etiquetas?: string[];
  alt: { es?: string; en?: string };
}

export type Elegido = { asset: string } | { library: string };

interface GestorProps {
  siteId: string;
  locale: Locale;
  /** Qué se está eligiendo: con `documento` solo salen los PDF. */
  tipo: 'imagen' | 'documento';
  /** Las fotos libres solo valen dentro del diseño; un producto guarda ficheros propios. */
  conFotosLibres?: boolean;
  onElegir: (elegido: Elegido) => void;
  onCerrar: () => void;
  /** Se ha subido o eliminado algo. */
  onCambio?: () => void | Promise<void>;
}

const url = (siteId: string, resto: string) =>
  ruta(`/api/sites/${encodeURIComponent(siteId)}/${resto}`);

export const urlDeRecurso = (siteId: string, r: Pick<RecursoSitio, 'file' | 'ext'>): string =>
  url(siteId, `files/${encodeURIComponent(`${r.file}.${r.ext}`)}`);

export async function listarRecursos(siteId: string): Promise<RecursoSitio[]> {
  const res = await fetch(url(siteId, 'assets'));
  if (!res.ok) throw new Error(String(res.status));
  return ((await res.json()) as RecursoSitio[] | null) ?? [];
}

export function GestorRecursos({
  siteId,
  locale,
  tipo,
  conFotosLibres = tipo === 'imagen',
  onElegir,
  onCerrar,
  onCambio,
}: GestorProps): JSX.Element {
  const t = traductorDe(locale);
  const entrada = useRef<HTMLInputElement>(null);
  const [vista, setVista] = useState<'propios' | 'libres'>('propios');
  const [recursos, setRecursos] = useState<RecursoSitio[] | null>(null);
  const [fotos, setFotos] = useState<FotoLibre[] | null>(null);
  const [error, setError] = useState(false);
  const [busqueda, setBusqueda] = useState('');
  const [subiendo, setSubiendo] = useState<{ hechos: number; total: number } | null>(null);
  const [resultado, setResultado] = useState<{ subidos: number; fallos: string[] } | null>(null);
  const [aBorrar, setABorrar] = useState<{ recurso: RecursoSitio; publicado: boolean } | null>(
    null,
  );
  const [borrando, setBorrando] = useState(false);
  const [avisoBorrado, setAvisoBorrado] = useState('');

  const cargar = useCallback(async () => {
    setError(false);
    try {
      setRecursos(await listarRecursos(siteId));
    } catch {
      setError(true);
    }
  }, [siteId]);
  useEffect(() => void cargar(), [cargar]);

  useEffect(() => {
    if (vista !== 'libres' || fotos) return;
    setError(false);
    fetch(ruta('/api/catalog/library'))
      .then((r) => (r.ok ? (r.json() as Promise<FotoLibre[]>) : Promise.reject(new Error('http'))))
      .then(setFotos)
      .catch(() => setError(true));
  }, [vista, fotos]);

  const max = formatBytes(locale, MAX_BYTES);
  const motivo = (nombre: string, codigo: string): string => {
    if (codigo === 'file_too_large') return t('editor.files.err_large', { nombre, max });
    if (
      codigo === 'unsupported_media_type' ||
      codigo === 'invalid_image' ||
      codigo === 'decode_error'
    )
      return t('editor.files.err_type', { nombre });
    return t('editor.files.err_generic', { nombre });
  };

  /** Sube un fichero; `null` si ha ido bien, o el código del fallo. */
  const subirUno = async (f: File): Promise<string | null> => {
    if (f.size > MAX_BYTES) return 'file_too_large';
    if (![...TIPOS.imagen, ...TIPOS.documento].includes(f.type)) return 'unsupported_media_type';
    try {
      const res = await fetch(url(siteId, `assets?name=${encodeURIComponent(f.name)}`), {
        method: 'POST',
        headers: { 'content-type': f.type },
        body: f,
      });
      return res.ok ? null : (await leerFallo(res)).code;
    } catch {
      return '';
    }
  };

  const subir = async (ficheros: File[]) => {
    if (ficheros.length === 0) return;
    setResultado(null);
    setVista('propios');
    let hechos = 0;
    setSubiendo({ hechos, total: ficheros.length });
    const fallos: string[] = [];
    // De uno en uno falla uno sin llevarse a los demás; dos a la vez, que son ficheros grandes.
    const { hechos: subidos } = await enTandas(
      ficheros,
      async (f) => {
        const codigo = await subirUno(f);
        setSubiendo({ hechos: ++hechos, total: ficheros.length });
        if (codigo === null) return;
        fallos.push(motivo(f.name, codigo));
        throw new Error(codigo);
      },
      2,
    );
    setSubiendo(null);
    setResultado({ subidos: subidos.length, fallos });
    if (subidos.length > 0) {
      await cargar();
      await onCambio?.();
    }
  };

  const borrar = async () => {
    if (!aBorrar) return;
    setBorrando(true);
    setAvisoBorrado('');
    try {
      const res = await fetch(
        url(siteId, `assets/${aBorrar.recurso.id}${aBorrar.publicado ? '?confirm=published' : ''}`),
        { method: 'DELETE' },
      );
      if (!res.ok) {
        const { code } = await leerFallo(res);
        // Solo lo usa la web publicada: se vuelve a preguntar diciendo qué dejará de verse.
        if (code === 'asset_published') return setABorrar({ ...aBorrar, publicado: true });
        setAvisoBorrado(
          t(code === 'asset_in_use' ? 'editor.files.in_use' : 'editor.files.delete_error'),
        );
        return setABorrar(null);
      }
      setABorrar(null);
      await cargar();
      await onCambio?.();
    } catch {
      setAvisoBorrado(t('editor.files.delete_error'));
      setABorrar(null);
    } finally {
      setBorrando(false);
    }
  };

  const propios = recursos?.filter(
    (r) => (r.ext === 'pdf') === (tipo === 'documento') && contiene(r.name, busqueda),
  );
  const libres = fotos?.filter((f) =>
    contiene([f.alt.es, f.alt.en, ...(f.etiquetas ?? [])].join(' '), busqueda),
  );
  const hayPropios = recursos?.some((r) => (r.ext === 'pdf') === (tipo === 'documento'));
  const lista = vista === 'propios' ? propios : libres;
  const tarjeta =
    'sytue-focus-ring border-border hover:border-primary flex w-full flex-col overflow-hidden rounded-lg border text-left';

  return (
    <Modal open onClose={onCerrar} title={t('editor.files.title')} size="lg">
      <div class="flex flex-col gap-3">
        <div class="flex flex-wrap items-center gap-2">
          {conFotosLibres ? (
            <SegmentedControl
              aria-label={t('editor.files.title')}
              opciones={[
                { valor: 'propios', rotulo: t('editor.files.mine') },
                { valor: 'libres', rotulo: t('editor.files.library') },
              ]}
              valor={vista}
              onChange={setVista}
            />
          ) : null}
          <Input
            type="search"
            aria-label={t('editor.files.search')}
            placeholder={t('editor.files.search')}
            value={busqueda}
            onInput={(e) => setBusqueda(e.currentTarget.value)}
            class="min-w-40 flex-1"
          />
          <input
            ref={entrada}
            type="file"
            multiple
            hidden
            accept={TIPOS[tipo].join(',')}
            onChange={(e) => {
              const ficheros = [...(e.currentTarget.files ?? [])];
              e.currentTarget.value = '';
              void subir(ficheros);
            }}
          />
          <Button onClick={() => entrada.current?.click()} disabled={subiendo !== null}>
            {t('editor.files.upload')}
          </Button>
        </div>
        <p class="text-text-muted text-sm">{t('editor.files.help', { max })}</p>

        <div role="status">
          {subiendo ? (
            <p class="text-text text-sm">
              {t('editor.files.uploading', { hechos: subiendo.hechos, total: subiendo.total })}
            </p>
          ) : null}
          {resultado && resultado.subidos > 0 ? (
            <p class="text-success-text text-sm">
              {t('editor.files.uploaded', { count: resultado.subidos })}
            </p>
          ) : null}
        </div>
        {resultado && resultado.fallos.length > 0 ? (
          <ul role="alert" class="text-danger-text list-disc pl-5 text-sm">
            {resultado.fallos.map((f, i) => (
              <li key={i}>{f}</li>
            ))}
          </ul>
        ) : null}
        {avisoBorrado ? (
          <p role="alert" class="text-danger-text text-sm">
            {avisoBorrado}
          </p>
        ) : null}

        {error ? (
          <EmptyState
            compact
            tone="error"
            title={t('editor.files.load_error')}
            action={
              <Button
                variant="secondary"
                onClick={() =>
                  vista === 'propios'
                    ? void cargar()
                    : (setError(false), setFotos(null), setVista('propios'))
                }
              >
                {t('store.retry')}
              </Button>
            }
          />
        ) : !lista ? (
          <Skeleton class="h-40 w-full" />
        ) : lista.length === 0 ? (
          vista === 'propios' && !hayPropios ? (
            <EmptyState
              compact
              icon="image"
              title={t('editor.files.empty')}
              description={t('editor.files.empty_help')}
            />
          ) : (
            <EmptyState compact icon="search" title={t('editor.no_match', { q: busqueda })} />
          )
        ) : (
          <ul class="grid grid-cols-2 gap-3 sm:grid-cols-4">
            {vista === 'propios'
              ? propios!.map((r) => (
                  <li key={r.id} class="relative">
                    <button
                      type="button"
                      class={tarjeta}
                      aria-label={t('editor.files.use', { nombre: r.name })}
                      onClick={() => onElegir({ asset: r.id })}
                    >
                      {r.ext === 'pdf' ? (
                        <span class="bg-bg-subtle flex h-24 w-full items-center justify-center">
                          <Icon name="audit" size={32} />
                        </span>
                      ) : (
                        <img
                          src={urlDeRecurso(siteId, r)}
                          alt=""
                          loading="lazy"
                          class="bg-bg-subtle h-24 w-full object-contain"
                        />
                      )}
                      <span class="text-text w-full truncate px-2 pt-1 text-xs">{r.name}</span>
                      <span class="text-text-muted px-2 pb-1 text-xs">
                        {formatBytes(locale, r.bytes)}
                      </span>
                    </button>
                    <span class="bg-surface rounded-control absolute top-1 right-1">
                      <IconButton
                        size="sm"
                        tone="danger"
                        label={t('editor.files.delete', { nombre: r.name })}
                        onClick={() => setABorrar({ recurso: r, publicado: false })}
                      >
                        <Icon name="trash" size={14} />
                      </IconButton>
                    </span>
                  </li>
                ))
              : libres!.map((f) => {
                  const nombre = (locale === 'es' ? f.alt.es : f.alt.en) || f.id;
                  return (
                    <li key={f.id}>
                      <button
                        type="button"
                        class={tarjeta}
                        aria-label={t('editor.files.use', { nombre })}
                        onClick={() => onElegir({ library: f.id })}
                      >
                        <img
                          src={ruta(`/api/catalog/files/${encodeURIComponent(f.fichero)}`)}
                          alt=""
                          loading="lazy"
                          class="bg-bg-subtle h-24 w-full object-cover"
                        />
                        <span class="text-text w-full truncate px-2 py-1 text-xs">{nombre}</span>
                      </button>
                    </li>
                  );
                })}
          </ul>
        )}
      </div>
      <ConfirmDialog
        open={aBorrar !== null}
        onClose={() => setABorrar(null)}
        onConfirm={() => void borrar()}
        title={t('editor.files.delete_title')}
        confirmLabel={t('editor.pages.delete_confirm_button')}
        cancelLabel={t('store.cancel')}
        tone="danger"
        busy={borrando}
      >
        {t(aBorrar?.publicado ? 'editor.files.published_body' : 'editor.files.delete_body', {
          nombre: aBorrar?.recurso.name ?? '',
        })}
      </ConfirmDialog>
    </Modal>
  );
}
