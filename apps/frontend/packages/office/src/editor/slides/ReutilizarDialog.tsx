/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Diálogo «Reutilizar diapositivas»: otra presentación de quien edita, o un fichero que convierte
 * el servicio, y de ella las diapositivas que se quieran. No guarda nada de la otra: lee su
 * contenido, lo sanea como al abrirla y entrega lo elegido (reutilizar.ts hace el resto). La voz
 * de las elegidas se trae con ellas: es un medio de la otra (lib/medios.ts). Sus secciones y sus
 * hilos abiertos, si se quiere, y solo se ofrece lo que la otra tenga: quien los escribió no los
 * escribió para esta.
 */
import { useCallback, useRef, useState } from 'preact/hooks';
import type { JSX } from 'preact';
import { Button, Checkbox, InlineHelp, Modal, Spinner } from '@sytue/ui';
import type { Locale } from '@sytue/i18n';
import { SelectorDeFicheros, type PaginaDeFicheros } from '@sytue/shell';
import type { Convertido } from '../../lib/comentarios-importados';
import {
  bajarMedio,
  guardarImportados,
  llevarMedios,
  subirMedio,
  type MedioImportado,
} from '../../lib/medios';
import { useT } from '../context';
import { CONTENT_KEY, type CommentItem, type DocStateResponse, type SlidesModel } from '../types';
import { comentariosDeFichero, leerAnclaDiapo } from './anclaDiapo';
import { sanearModelo } from './cargar';
import { tituloDeDiapositiva } from './cast';
import { mediosDe, sinVoces } from './narracion';
import { seccionesDe } from './secciones';

export interface Origen {
  titulo: string;
  model: SlidesModel;
  /** Los hilos de sus diapositivas; ninguno en los de un fichero. */
  comentarios: readonly CommentItem[];
  /** De dónde sale su voz: el documento, o lo que traía el fichero. */
  voces: { docId: string } | { medios: readonly MedioImportado[] };
}

/** Trae a `docId` la voz de las diapositivas elegidas. Devuelve los medios que no. */
function traerVoces(o: Origen, indices: readonly number[], docId: string): Promise<string[]> {
  const { voces } = o;
  const ids = mediosDe(indices.flatMap((i) => o.model.slides[i] ?? []));
  const subir = (audio: Blob): Promise<unknown> => subirMedio(docId, audio);
  return 'docId' in voces
    ? llevarMedios(ids, (id) => bajarMedio(voces.docId, id), subir)
    : guardarImportados(
        voces.medios.filter((m) => ids.includes(m.id)),
        subir,
      );
}

/** Lo que se lee del servicio; con su código, para que se distinga la sesión caducada. */
async function pedir<T>(url: string, init: RequestInit = {}): Promise<T> {
  const res = await fetch(url, { credentials: 'include', ...init });
  if (!res.ok) throw Object.assign(new Error(String(res.status)), { status: res.status });
  return (await res.json()) as T;
}

const leer = (json: string | undefined): SlidesModel => {
  const model = sanearModelo(JSON.parse(json || 'null'));
  if (!model) throw new Error('sin diapositivas');
  return model;
};

/** Las presentaciones de quien edita, menos la que tiene abierta. */
async function listarPresentaciones(actual: string, cursor?: string): Promise<PaginaDeFicheros> {
  const q = new URLSearchParams({ kind: 'presentation', limit: '100', ...(cursor && { cursor }) });
  const d = await pedir<{ documents?: { id: string; title: string }[]; nextCursor?: string }>(
    `/api/documents?${q}`,
  );
  return {
    items: (d.documents ?? [])
      .filter((x) => x.id !== actual)
      .map((x) => ({ id: x.id, name: x.title, path: x.id, isDirectory: false })),
    nextCursor: d.nextCursor,
  };
}

const sinExtension = (n: string): string => n.replace(/\.[^.]+$/, '');

export function ReutilizarDialog(props: {
  /** El documento abierto, que no se ofrece. */
  docId: string;
  locale: Locale;
  /** La miniatura de una diapositiva de otra presentación. */
  mini: (m: SlidesModel, i: number) => JSX.Element;
  /** No se ha podido traer la voz de alguna: entra sin ella. */
  onSinVoz: () => void;
  /** Inserta lo elegido y dice en cuál se ha convertido cada una; `null` si no cabe. */
  onInsertar: (
    origen: Origen,
    indices: number[],
    quiere: { tema: boolean; secciones: boolean },
  ) => ReadonlyMap<string, string> | null;
  /** Lleva los hilos a las diapositivas insertadas. */
  onComentarios: (de: readonly CommentItem[], ids: ReadonlyMap<string, string>) => void;
  onClose: () => void;
}): JSX.Element {
  const t = useT();
  const [eligiendo, setEligiendo] = useState(false);
  const [leyendo, setLeyendo] = useState(false);
  const [fallo, setFallo] = useState(false);
  const [origen, setOrigen] = useState<Origen | null>(null);
  const [marcadas, setMarcadas] = useState<ReadonlySet<number>>(new Set());
  const [conservar, setConservar] = useState(false);
  const [conSecciones, setConSecciones] = useState(false);
  const [conComentarios, setConComentarios] = useState(false);
  const ficheroRef = useRef<HTMLInputElement>(null);

  const { docId } = props;
  const listar = useCallback(
    (_ruta: string, cursor?: string) => listarPresentaciones(docId, cursor),
    [docId],
  );
  const traer = async (de: () => Promise<Origen>): Promise<void> => {
    setLeyendo(true);
    setFallo(false);
    try {
      setOrigen(await de());
      setMarcadas(new Set());
      setEligiendo(false);
    } catch (e) {
      setFallo(true);
      setEligiendo(false);
      throw e;
    } finally {
      setLeyendo(false);
    }
  };
  const deFichero = (f: File): Promise<Origen> =>
    pedir<Convertido>(`/api/import?name=${encodeURIComponent(f.name)}`, {
      method: 'POST',
      headers: { 'content-type': 'application/octet-stream' },
      body: f,
    }).then((c) => {
      if (c.kind !== 'presentation') throw new Error(c.kind);
      return {
        titulo: c.title || sinExtension(f.name),
        model: leer(c.content),
        voces: { medios: c.media ?? [] },
        comentarios: comentariosDeFichero(c.comments ?? []),
      };
    });

  const insertar = async (): Promise<void> => {
    if (!origen) return;
    const indices = [...marcadas];
    setLeyendo(true);
    const mudas = await traerVoces(origen, indices, docId);
    setLeyendo(false);
    const model = { ...origen.model, slides: sinVoces(origen.model.slides, mudas) };
    const quiere = { tema: conservar, secciones: conSecciones && secciones };
    const ids = props.onInsertar({ ...origen, model }, indices, quiere);
    if (!ids) return;
    if (conComentarios && hilos.length > 0) props.onComentarios(hilos, ids);
    if (mudas.length > 0) props.onSinVoz();
    props.onClose();
  };

  const n = origen?.model.slides.length ?? 0;
  const secciones = seccionesDe(origen?.model.slides ?? []).length > 0;
  const hilos = origen?.comentarios ?? [];
  const { slides: diapos, boxes: cajas, master } = origen?.model.protect ?? {};
  const bloqueos = master || diapos?.length || cajas?.length;
  const nombre = (i: number): string =>
    [t('slides.number', { n: i + 1 }), tituloDeDiapositiva(origen?.model.slides[i])]
      .filter(Boolean)
      .join(': ');
  const marca = (i: number): void => {
    const m = new Set(marcadas);
    if (!m.delete(i)) m.add(i);
    setMarcadas(m);
  };

  return (
    <>
      <Modal
        open
        onClose={props.onClose}
        title={t('slides.reuse')}
        size="lg"
        footer={
          <>
            <Button variant="ghost" onClick={props.onClose}>
              {t('action.cancel')}
            </Button>
            <Button
              disabled={!origen || marcadas.size === 0 || leyendo}
              onClick={() => void insertar()}
            >
              {t('action.insert')}
            </Button>
          </>
        }
      >
        <div class="flex flex-col gap-3">
          <p class="text-text-muted text-sm">{t('slides.reuse.intro')}</p>
          <div class="flex flex-wrap items-center gap-2">
            <Button variant="secondary" disabled={leyendo} onClick={() => setEligiendo(true)}>
              {t('list.heading.presentation')}
            </Button>
            <Button
              variant="secondary"
              disabled={leyendo}
              onClick={() => ficheroRef.current?.click()}
            >
              {t('list.new.open')}
            </Button>
            <input
              ref={ficheroRef}
              type="file"
              class="hidden"
              tabIndex={-1}
              aria-hidden="true"
              accept=".pptx,.potx,.odp,.otp"
              onChange={(e) => {
                const f = e.currentTarget.files?.[0];
                e.currentTarget.value = ''; // el mismo fichero se puede volver a elegir
                if (f) void traer(() => deFichero(f)).catch(() => {});
              }}
            />
            {leyendo && (
              <span role="status" class="flex items-center">
                <Spinner size={16} />
                <span class="sr-only">{t('editor.opening')}</span>
              </span>
            )}
          </div>
          {fallo && (
            <div role="alert">
              <InlineHelp tone="danger">{t('import.error.title')}</InlineHelp>
            </div>
          )}
          {origen && (
            <section class="flex flex-col gap-2">
              <h3 class="truncate text-sm font-semibold" title={origen.titulo}>
                {origen.titulo}
              </h3>
              <div class="flex flex-wrap items-center gap-x-4 gap-y-1">
                <Checkbox
                  label={t('slides.present.grid')}
                  checked={marcadas.size === n}
                  onChange={() =>
                    setMarcadas(marcadas.size === n ? new Set() : new Set(Array(n).keys()))
                  }
                />
                <Checkbox
                  label={t('slides.reuse.keepTheme')}
                  checked={conservar}
                  onChange={() => setConservar(!conservar)}
                />
                {secciones && (
                  <Checkbox
                    label={t('slides.reuse.sections')}
                    checked={conSecciones}
                    onChange={() => setConSecciones(!conSecciones)}
                  />
                )}
                {hilos.some((c) => leerAnclaDiapo(c.anchor)) && (
                  <Checkbox
                    label={t('slides.reuse.comments')}
                    checked={conComentarios}
                    onChange={() => setConComentarios(!conComentarios)}
                  />
                )}
              </div>
              {bloqueos && <InlineHelp>{t('slides.reuse.locks')}</InlineHelp>}
              <ul class="border-border grid max-h-96 grid-cols-2 gap-3 overflow-y-auto rounded-sm border p-2 md:grid-cols-3">
                {origen.model.slides.map((s, i) => (
                  <li key={s.id} class="flex min-w-0 flex-col gap-1">
                    {/* La miniatura entera marca la casilla, que es quien lleva el foco. */}
                    <span aria-hidden="true" class="cursor-pointer" onClick={() => marca(i)}>
                      {props.mini(origen.model, i)}
                    </span>
                    <Checkbox
                      label={nombre(i)}
                      checked={marcadas.has(i)}
                      onChange={() => marca(i)}
                    />
                  </li>
                ))}
              </ul>
            </section>
          )}
        </div>
      </Modal>
      {eligiendo && (
        <SelectorDeFicheros
          locale={props.locale}
          listar={listar}
          onClose={() => setEligiendo(false)}
          onPick={(it) =>
            traer(async () => {
              const id = encodeURIComponent(it.id ?? '');
              const [st, hilos] = await Promise.all([
                pedir<DocStateResponse>(`/api/state?id=${id}`),
                // Sin ellos se reutiliza igual.
                pedir<{ comments?: CommentItem[] | null }>(`/api/comments?id=${id}`).catch(() => ({
                  comments: [],
                })),
              ]);
              return {
                titulo: it.name,
                voces: { docId: it.id ?? '' },
                comentarios: hilos.comments ?? [],
                model: leer(st.state.registers[CONTENT_KEY.presentation]?.value as string),
              };
            })
          }
          textos={{
            pickTitle: t('slides.reuse'),
            cancel: t('action.cancel'),
            path: t('list.heading.presentation'),
            myDrive: t('list.heading.presentation'),
            loading: t('list.loading'),
            loadMore: t('ribbon.more'),
            emptyFolder: t('list.empty.title'),
            loadFailed: t('list.error.title'),
            loadMoreFailed: t('list.error.more'),
            retry: t('list.retry'),
            sessionExpired: t('ai.error.unauthenticated'),
            sessionExpiredHelp: '',
            signInAgain: t('list.retry'),
            checkConnection: t('list.error.description'),
          }}
        />
      )}
    </>
  );
}
