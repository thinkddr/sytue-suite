// SPDX-License-Identifier: Apache-2.0
import type { JSX } from 'preact';
import { useMemo, useState } from 'preact/hooks';
import type { Note } from '@sytue/api-clients';
import { aCsv } from '@sytue/config/csv';
import { plegar, formatDate, type Locale } from '@sytue/i18n';
import { Modal, Input, Select, Button, copiarAlPortapapeles, useToast } from '@sytue/ui';
import { estadisticas, textoDeNota, PALABRAS_POR_MINUTO } from '../client/extracto.js';
import { markdownParaCopiar, textoParaCopiar } from '../client/copiarNota.js';
import { estaProtegida, estaMarcada, CLAVE_OBJETIVO, CLAVE_PLANTILLA } from '../client/marcas.js';
import { hashtagsDe } from '../client/hashtags.js';
import type { T } from '../i18n/index.js';
import { adjuntosDe } from './adjuntos-texto.js';

const filtros = [
  'filter.all',
  'notebook.titles',
  'notebook.bodies',
  'notebook.untagged',
  'note.untitled',
  'note.protected',
  'template.own',
  'note.wordGoal',
  'note.wordGoalReached',
  'note.attachments',
  'noteInfo.links',
  'search.hashtags',
  'focus.pinned',
  'filter.unchecked',
  'filter.checked',
  'tasks.cancelled',
] as const;
const ordenes = [
  'orden.updated',
  'orden.created',
  'orden.title',
  'noteInfo.words',
  'noteInfo.characters',
  'note.attachments',
  'noteInfo.links',
  'note.wordGoal',
] as const;

export function revisar(notas: readonly Note[]) {
  const titulos = new Set<string>(),
    cuerpos = new Set<string>(),
    repetidos = new Set<string>(),
    copias = new Set<string>();
  const filas = notas.map((n) => {
    const texto = textoDeNota(n.content ?? '');
    const titulo = plegar(n.title?.trim() ?? '');
    if (titulo && titulos.has(titulo)) repetidos.add(titulo);
    if (texto && cuerpos.has(texto)) copias.add(texto);
    titulos.add(titulo);
    cuerpos.add(texto);
    const adjuntos = adjuntosDe(n);
    const meta = Number(n.data?.[CLAVE_OBJETIVO]) || 0;
    const { palabras, caracteres } = estadisticas(texto);
    const enlaces = n.links?.length ?? 0;
    const pendiente = Math.max(0, meta - palabras);
    const etiquetas = hashtagsDe([n.title ?? '', n.content ?? '']);
    const buscar = plegar([titulo, texto, ...adjuntos.map((a) => a.name)].join(' '));
    return {
      n,
      titulo,
      texto,
      buscar,
      meta,
      pendiente,
      palabras,
      caracteres,
      enlaces,
      archivos: adjuntos.length,
      etiquetas,
    };
  });
  return filas.map((f) => {
    const { n, meta, pendiente, etiquetas } = f;
    const tarea = n.kind === 'todo';
    return {
      ...f,
      cumple: [
        true,
        repetidos.has(f.titulo),
        copias.has(f.texto),
        !n.states?.length && !etiquetas.length,
        !f.titulo,
        estaProtegida(n.data),
        estaMarcada(n.data, CLAVE_PLANTILLA),
        meta > 0 && pendiente > 0,
        meta > 0 && !pendiente,
        f.archivos > 0,
        f.enlaces > 0,
        etiquetas.length > 0,
        n.pinned,
        tarea && !n.cancelled_at && !n.checked,
        tarea && !n.cancelled_at && n.checked,
        tarea && !!n.cancelled_at,
      ],
    };
  });
}
export function Revision({
  notas,
  t,
  locale,
  onAbrir,
  onClose,
  onSeleccionar,
}: {
  notas: readonly Note[];
  t: T;
  locale: Locale;
  onAbrir: (id: string) => void;
  onClose: () => void;
  onSeleccionar?: ((ids: Set<string>) => void) | undefined;
}): JSX.Element {
  const [q, buscar] = useState(''),
    [f, filtrar] = useState(0),
    [o, ordenar] = useState(0),
    [inverso, invertir] = useState(false),
    [inicio, paginar] = useState(0);
  const toast = useToast();
  const filas = useMemo(() => revisar(notas), [notas]);
  const palabras = plegar(q).split(/\s+/).filter(Boolean);
  const vistos = filas.filter((x) => x.cumple[f] && palabras.every((w) => x.buscar.includes(w)));
  vistos.sort((a, b) => {
    const diferencia = () => {
      switch (o) {
        case 0:
          return Date.parse(b.n.updated_at) - Date.parse(a.n.updated_at);
        case 1:
          return Date.parse(b.n.created_at) - Date.parse(a.n.created_at);
        case 2:
          return a.titulo.localeCompare(b.titulo, locale);
        case 3:
          return b.palabras - a.palabras;
        case 4:
          return b.caracteres - a.caracteres;
        case 5:
          return b.archivos - a.archivos;
        case 6:
          return b.enlaces - a.enlaces;
        default:
          return b.pendiente - a.pendiente;
      }
    };
    return (inverso ? -1 : 1) * diferencia();
  });
  const desde = inicio < vistos.length ? inicio : 0;
  const total = vistos.reduce((s, x) => s + x.palabras, 0);
  const caracteres = vistos.reduce((s, x) => s + x.caracteres, 0);
  const adjuntos = vistos.reduce((s, x) => s + x.archivos, 0);
  const enlaces = vistos.reduce((s, x) => s + x.enlaces, 0);
  const meta = vistos.reduce((s, x) => s + x.meta, 0);
  const faltan = vistos.reduce((s, x) => s + x.pendiente, 0);
  const tareas = vistos.filter((x) => x.n.kind === 'todo' && !x.n.cancelled_at);
  const nombre = (x: (typeof vistos)[number]) =>
    x.n.title?.trim() || x.texto.slice(0, 80) || t('note.untitled');
  const copiar = async (tipo: 'md' | 'txt' | 'csv' | 'indice') => {
    try {
      const contenido =
        tipo === 'csv'
          ? aCsv([
              [
                t('notebook.title'),
                t('noteInfo.words'),
                t('noteInfo.characters'),
                t('note.attachments'),
                t('noteInfo.links'),
                t('note.wordGoal'),
                t('noteInfo.created'),
                t('noteInfo.edited'),
              ],
              ...vistos.map((x) => [
                nombre(x),
                x.palabras,
                x.caracteres,
                x.archivos,
                x.enlaces,
                x.meta,
                x.n.created_at,
                x.n.updated_at,
              ]),
            ])
          : tipo === 'indice'
            ? vistos.map(nombre).join('\n')
            : (
                await Promise.all(
                  vistos.map(({ n }) =>
                    (tipo === 'md' ? markdownParaCopiar : textoParaCopiar)(
                      n.title ?? '',
                      n.content ?? '',
                    ),
                  ),
                )
              ).join('\n\n---\n\n');
      if (await copiarAlPortapapeles(contenido)) {
        toast.notify({
          tone: 'success',
          title: t(
            tipo === 'csv'
              ? 'editor.csvCopied'
              : tipo === 'md'
                ? 'note.markdownCopied'
                : 'note.textCopied',
          ),
        });
        return;
      }
    } catch {
      /* El mismo aviso si el navegador rechaza la copia. */
    }
    toast.notify({ tone: 'danger', title: t('note.copyFailed') });
  };
  return (
    <Modal open size="lg" title={t('notebook.review')} onClose={onClose}>
      <div class="grid min-w-0 gap-3">
        <Input
          type="search"
          aria-label={t('filter.placeholder')}
          placeholder={t('filter.placeholder')}
          value={q}
          onInput={(e) => {
            buscar(e.currentTarget.value);
            paginar(0);
          }}
        />
        <div class="flex flex-wrap gap-2">
          <Select
            aria-label={t('filter.placeholder')}
            value={String(f)}
            onChange={(e) => {
              filtrar(Number(e.currentTarget.value));
              paginar(0);
            }}
          >
            {filtros.map((k, i) => (
              <option value={i} key={k}>
                {t(k)} · {filas.filter((x) => x.cumple[i]).length}
              </option>
            ))}
          </Select>
          <Select
            aria-label={t('orden.label')}
            value={String(o)}
            onChange={(e) => {
              ordenar(Number(e.currentTarget.value));
              paginar(0);
            }}
          >
            {ordenes.map((k, i) => (
              <option value={i} key={k}>
                {t(k)}
              </option>
            ))}
          </Select>
          <Button
            size="sm"
            variant="secondary"
            onClick={() => {
              invertir(!inverso);
              paginar(0);
            }}
          >
            {t('orden.label')} {inverso !== (o === 2) ? '↑' : '↓'}
          </Button>
          <Button
            size="sm"
            variant="ghost"
            onClick={() => {
              buscar('');
              filtrar(0);
              ordenar(0);
              invertir(false);
              paginar(0);
            }}
          >
            {t('filter.clear')}
          </Button>
        </div>
        <div role="status" class="bg-bg-subtle grid gap-1 rounded-lg p-3 text-sm tabular-nums">
          <strong>{t('filter.shown', { count: vistos.length, total: filas.length })}</strong>
          <p>
            {t('noteInfo.words')} {total} · {t('noteInfo.characters')} {caracteres} ·{' '}
            {t('noteInfo.readingValue', { count: Math.ceil(total / PALABRAS_POR_MINUTO) })}
          </p>
          <p>
            {t('note.attachments')} {adjuntos} · {t('noteInfo.links')} {enlaces}
          </p>
          {meta > 0 ? (
            <p>
              {t('note.wordGoal')} ·{' '}
              {t('note.wordGoalProgress', { count: meta - faltan, goal: meta })}
            </p>
          ) : null}
          {tareas.length ? (
            <p>
              {t('tasks.title')} · {tareas.filter((x) => x.n.checked).length}/{tareas.length}
            </p>
          ) : null}
        </div>
        {vistos.length ? (
          <>
            <div class="flex flex-wrap gap-1">
              {onSeleccionar ? (
                <Button size="sm" onClick={() => onSeleccionar(new Set(vistos.map((x) => x.n.id)))}>
                  {t('select.all')}
                </Button>
              ) : null}
              {(['indice', 'txt', 'md', 'csv'] as const).map((tipo) => (
                <Button key={tipo} size="sm" variant="ghost" onClick={() => void copiar(tipo)}>
                  {tipo === 'indice'
                    ? t('editor.copy') + ' · ' + t('note.outline')
                    : t(
                        tipo === 'csv'
                          ? 'editor.copyCsv'
                          : tipo === 'md'
                            ? 'note.copyMarkdown'
                            : 'note.copyText',
                      )}
                </Button>
              ))}
            </div>
            <ul class="divide-border-subtle divide-y">
              {vistos.slice(desde, desde + 20).map((x) => (
                <li key={x.n.id}>
                  <button
                    type="button"
                    class="hover:bg-bg-subtle sytue-focus-ring grid w-full gap-1 rounded-md p-2 text-start"
                    onClick={() => onAbrir(x.n.id)}
                  >
                    <strong class="truncate">{nombre(x)}</strong>
                    <span class="text-text-muted text-xs">
                      {formatDate(locale, o === 1 ? x.n.created_at : x.n.updated_at)} ·{' '}
                      {x.meta
                        ? t('note.wordGoalProgress', { count: x.palabras, goal: x.meta })
                        : t('noteInfo.words') + ' ' + x.palabras}{' '}
                      · {t('noteInfo.characters')} {x.caracteres} · {t('note.attachments')}{' '}
                      {x.archivos} · {t('noteInfo.links')} {x.enlaces}
                    </span>
                  </button>
                </li>
              ))}
            </ul>
            {vistos.length > 20 ? (
              <div class="flex items-center justify-between">
                <Button size="sm" disabled={!desde} onClick={() => paginar(desde - 20)}>
                  {t('find.previous')}
                </Button>
                {desde + 1}–{Math.min(desde + 20, vistos.length)}
                <Button
                  size="sm"
                  disabled={desde + 20 >= vistos.length}
                  onClick={() => paginar(desde + 20)}
                >
                  {t('find.next')}
                </Button>
              </div>
            ) : null}
          </>
        ) : (
          <p>{t('filter.noMatches')}</p>
        )}
      </div>
    </Modal>
  );
}
