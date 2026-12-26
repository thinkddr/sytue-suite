/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * «Buscar»: en TODAS las notas indexables, la misma búsqueda que federa el Hub. Con la caja
 * vacía ofrece lo último que se buscó (client/recuerdos.ts) y, con resultados, tres filtros
 * sobre lo que ya ha llegado (client/busqueda.ts), sin volver a preguntar.
 */
import type { JSX } from 'preact';
import { useMemo, useRef, useState } from 'preact/hooks';
import {
  Button,
  Checkbox,
  EmptyState,
  FieldGroup,
  Icon,
  IconButton,
  Input,
  Select,
  Spinner,
} from '@sytue/ui';
import type { NoteHit, NoteKind } from '@sytue/api-clients';
import type { NotesMessageKey, T } from '../i18n/index.js';
import {
  DIAS_DE_FILTRO,
  SIN_FILTRO,
  filtrarHits,
  type FiltroBusqueda,
} from '../client/busqueda.js';
import type { Hashtag } from '../client/notesApi.js';
import { ListaDeHits } from './Archivo.js';

/** Dónde está la búsqueda: la que se pinta depende de esto, no de si hay resultados. */
export type EstadoBusqueda = 'buscando' | 'listo' | 'fallo';

const TIPO: Record<NoteKind, NotesMessageKey> = {
  text: 'note.newText',
  todo: 'note.newTodo',
  image: 'note.newImage',
  file: 'editor.file',
  link: 'note.newLink',
  launcher: 'note.newLink',
  color: 'note.newColor',
  crossref: 'note.fromNotes',
  doc: 'note.fromDocs',
  drive: 'note.fromDrive',
  event: 'note.fromCalendar',
  room: 'note.fromRooms',
};
const FECHA = { 7: 'search.last7', 30: 'search.last30', 365: 'search.last365' } as const;

const ID_CAJA = 'notes-buscar';

export function PanelBusqueda({
  t,
  inicial,
  hashtags,
  resultados,
  estado,
  onBuscar,
  recientes,
  onRecientes,
  colorDe,
  onAbrir,
}: {
  t: T;
  inicial: string;
  hashtags: Hashtag[];
  resultados: NoteHit[];
  estado: EstadoBusqueda;
  onBuscar: (q: string, archivados: boolean) => void;
  /** Lo último que se buscó y encontró algo, lo más nuevo primero. */
  recientes: readonly string[];
  /** Las que quedan tras quitar una, o ninguna. */
  onRecientes: (lista: string[]) => void;
  colorDe: (notebookId: string) => string | undefined;
  onAbrir: (h: NoteHit) => boolean;
}): JSX.Element {
  const [q, setQ] = useState(inicial);
  const [archivados, setArchivados] = useState(false);
  // La última búsqueda lanzada, con su casilla: lo que se buscó, no lo que hay
  // escrito. Es lo que se resalta en los resultados y lo que repite «Reintentar»
  // (`b.Buscada` en Fyne).
  const [lanzada, setLanzada] = useState({ q: inicial, archivados: false });
  const [filtro, setFiltro] = useState<FiltroBusqueda>(SIN_FILTRO);
  const buscada = lanzada.q;
  const lanzar = (consulta: string, conArchivados: boolean) => {
    setLanzada({ q: consulta, archivados: conArchivados });
    onBuscar(consulta, conArchivados);
  };
  const vistos = useMemo(() => filtrarHits(resultados, filtro, Date.now()), [resultados, filtro]);
  const lista = useRef<HTMLUListElement>(null);
  const irALaCaja = () => document.getElementById(ID_CAJA)?.focus();
  const quitarReciente = (i: number) => {
    onRecientes(recientes.filter((_, j) => j !== i));
    // El foco, a la que ocupa su sitio; sin ninguna, a la caja.
    requestAnimationFrame(() => {
      const aspas = lista.current?.querySelectorAll<HTMLElement>('[data-quitar]');
      const sigue = aspas?.[Math.min(i, aspas.length - 1)];
      if (sigue) sigue.focus();
      else irALaCaja();
    });
  };
  const hayResultados = estado === 'listo' && resultados.length > 0;
  return (
    <div class="notes-col notes-page">
      <div class="notes-page-head">
        <h2 class="notes-page-title">{t('sidebar.search')}</h2>
      </div>
      {/* La misma línea que la captura del día: se escribe sobre una raya, sin caja. */}
      <form
        onSubmit={(e) => {
          e.preventDefault();
          lanzar(q, archivados);
        }}
        class="notes-capture"
      >
        <span class="notes-stream-glyph mt-0!">
          <Icon name="search" size={16} />
        </span>
        <Input
          id={ID_CAJA}
          type="search"
          value={q}
          autofocus
          aria-label={t('search.placeholder')}
          placeholder={t('search.placeholder')}
          class="notes-capture-input"
          onInput={(e) => setQ((e.target as HTMLInputElement).value)}
        />
        <Button type="submit" variant="ghost" size="sm">
          {t('search.title')}
        </Button>
      </form>
      <div class="mt-3 mb-4 flex flex-wrap items-center justify-between gap-x-4 gap-y-1">
        <Checkbox
          label={t('archive.includeInSearch')}
          checked={archivados}
          onChange={(e) => {
            const si = (e.target as HTMLInputElement).checked;
            setArchivados(si);
            lanzar(q, si);
          }}
        />
        <p class="sytue-meta">{t('search.hint')}</p>
      </div>
      {/* Los hashtags de las notas, del más usado al menos: pulsar uno es buscarlo. */}
      {hashtags.length > 0 && (
        <div class="notes-seg mb-4" role="group" aria-label={t('search.hashtags')}>
          {hashtags.map((h) => (
            <button
              key={h.tag}
              type="button"
              class="notes-seg-item"
              aria-pressed={buscada === `#${h.tag}`}
              onClick={() => {
                setQ(`#${h.tag}`);
                lanzar(`#${h.tag}`, archivados);
              }}
            >
              #{h.tag}
              <span class="notes-seg-count">{h.count}</span>
            </button>
          ))}
        </div>
      )}
      {q === '' && recientes.length > 0 ? (
        <section class="mb-4" aria-labelledby="notes-buscar-recientes">
          <div class="flex items-center justify-between gap-2">
            <h3 id="notes-buscar-recientes" class="sytue-meta">
              {t('search.recent')}
            </h3>
            <Button
              size="sm"
              variant="ghost"
              onClick={() => {
                onRecientes([]);
                irALaCaja();
              }}
            >
              {t('search.clearRecent')}
            </Button>
          </div>
          <ul ref={lista} class="notes-rows">
            {recientes.map((r, i) => (
              <li key={r} class="flex items-center gap-1">
                <button
                  type="button"
                  class="notes-row sytue-focus-ring min-w-0 flex-1 text-left pointer-coarse:min-h-[max(44px,2.75rem)]"
                  onClick={() => {
                    setQ(r);
                    lanzar(r, archivados);
                    // La fila se va con la lista.
                    irALaCaja();
                  }}
                >
                  <span class="notes-stream-glyph">
                    <Icon name="clock" size={18} />
                  </span>
                  <span class="text-text min-w-0 flex-1 truncate text-base">{r}</span>
                </button>
                <IconButton
                  data-quitar
                  label={t('search.removeRecent', { query: r })}
                  onClick={() => quitarReciente(i)}
                >
                  <Icon name="close" size={16} />
                </IconButton>
              </li>
            ))}
          </ul>
        </section>
      ) : null}
      {hayResultados ? (
        <Filtros t={t} hits={resultados} filtro={filtro} onFiltro={setFiltro} />
      ) : null}
      {/* Lo que dice la búsqueda se anuncia: buscando, cuántos o el fallo. */}
      <div role="status" aria-live="polite" class="mb-2">
        {estado === 'buscando' ? (
          <p class="text-text-muted flex items-center gap-2 text-base">
            <Spinner size={16} />
            {t('search.searching')}
          </p>
        ) : estado === 'fallo' ? null : resultados.length === 0 ? (
          <EmptyState compact icon="search" title={t('search.empty')} />
        ) : vistos.length === 0 ? (
          <EmptyState
            compact
            icon="search"
            title={t('search.noneFiltered')}
            action={
              <Button size="sm" variant="secondary" onClick={() => setFiltro(SIN_FILTRO)}>
                {t('filter.clear')}
              </Button>
            }
          />
        ) : (
          <p class="sytue-meta">{t('search.results', { count: vistos.length })}</p>
        )}
      </div>
      {estado === 'fallo' ? (
        <div role="alert" class="grid justify-items-start gap-2">
          <p class="text-danger-text text-base">{t('search.failed')}</p>
          <Button
            size="sm"
            variant="secondary"
            onClick={() => lanzar(lanzada.q, lanzada.archivados)}
          >
            {t('common.retry')}
          </Button>
        </div>
      ) : hayResultados && vistos.length > 0 ? (
        <ListaDeHits hits={vistos} consulta={buscada} colorDe={colorDe} onAbrir={onAbrir} />
      ) : null}
    </div>
  );
}

/** Cuaderno, tipo y fecha. Los dos primeros solo ofrecen lo que hay en los resultados. */
function Filtros({
  t,
  hits,
  filtro,
  onFiltro,
}: {
  t: T;
  hits: readonly NoteHit[];
  filtro: FiltroBusqueda;
  onFiltro: (f: FiltroBusqueda) => void;
}): JSX.Element {
  // Una búsqueda nueva conserva los filtros: el puesto se sigue ofreciendo, y con su nombre,
  // aunque ya no salga. Sin él el desplegable diría «Todos» estando puesto.
  const nombres = useRef(new Map<string, string>());
  for (const h of hits) nombres.current.set(h.notebook_id, h.notebook);
  const cuadernos = [...new Set([...hits.map((h) => h.notebook_id), filtro.cuaderno])]
    .filter(Boolean)
    .map((id) => [id, nombres.current.get(id) || t('notebook.untitled')] as const)
    .toSorted((a, b) => a[1].localeCompare(b[1]));
  const tipos = [...new Set([...hits.map((h) => h.kind), filtro.tipo as NoteKind])].filter(
    (k) => k in TIPO,
  );
  const poner = (f: Partial<FiltroBusqueda>) => onFiltro({ ...filtro, ...f });
  return (
    <div class="mb-4 grid grid-cols-2 gap-2 sm:grid-cols-3">
      <FieldGroup label={t('noteInfo.notebook')} htmlFor="notes-buscar-cuaderno">
        <Select
          id="notes-buscar-cuaderno"
          value={filtro.cuaderno}
          onChange={(e) => poner({ cuaderno: e.currentTarget.value })}
        >
          <option value="">{t('search.anyNotebook')}</option>
          {cuadernos.map(([id, nombre]) => (
            <option key={id} value={id}>
              {nombre}
            </option>
          ))}
        </Select>
      </FieldGroup>
      <FieldGroup label={t('search.kind')} htmlFor="notes-buscar-tipo">
        <Select
          id="notes-buscar-tipo"
          value={filtro.tipo}
          onChange={(e) => poner({ tipo: e.currentTarget.value })}
        >
          <option value="">{t('search.anyKind')}</option>
          {tipos.map((k) => (
            <option key={k} value={k}>
              {t(TIPO[k])}
            </option>
          ))}
        </Select>
      </FieldGroup>
      <FieldGroup label={t('noteInfo.edited')} htmlFor="notes-buscar-fecha">
        <Select
          id="notes-buscar-fecha"
          value={String(filtro.dias)}
          onChange={(e) => poner({ dias: Number(e.currentTarget.value) })}
        >
          <option value="0">{t('search.anyDate')}</option>
          {DIAS_DE_FILTRO.map((d) => (
            <option key={d} value={String(d)}>
              {t(FECHA[d])}
            </option>
          ))}
        </Select>
      </FieldGroup>
    </div>
  );
}
