/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Grupo «Citas y bibliografía» del ribbon (solo kind document). Mismo patrón que
 * las notas al pie/leyendas/correspondencia (BLUEPRINT.md §6.3): elementos HTML
 * con atributos data-* + acciones del ribbon + un paso de GENERACIÓN.
 *
 * EL HTML ES EL MODELO, así que todo estado persistente vive EMBEBIDO en el folio:
 *  - Fuentes y estilo de cita: en el valor de la propia sección (fuentes.ts).
 *  - Cita: marcador <span data-citation="id" contenteditable="false">(Autor, año)</span>
 *    insertado en el caret (citationHtml, fuente única del formato).
 *  - Bibliografía: <section data-bibliography> con las fuentes CITADAS, en el estilo
 *    elegido (APA, MLA, Chicago, ISO 690 o IEEE). Se (re)genera al pedirlo; si ya existe se
 *    reescribe EN SU SITIO (como el TDC). Al regenerar, refresca también el texto de
 *    cada cita desde su fuente (por si se editó autor/año).
 *
 * La lógica no trivial (formatear cita/entrada APA, construir la lista) es pura y
 * vive en ../../bibliography (con self-test); aquí solo el pegamento con el DOM.
 */
import type { JSX } from 'preact';
import { useEffect, useState } from 'preact/hooks';
import { Button, useToast } from '@sytue/ui';
import { executeEditingCommand } from '@sytue/ui/browser/editing';
import type { DocsT } from '../../../i18n';
import type { EditorContext } from '../../types';
import { useT } from '../../context';
import { getEditorRoot } from '../../canvas/exec';
import { EditorIcon } from '../../icons';
import {
  RibbonButton,
  RibbonGroup,
  RibbonSelect,
  usePopover,
  useBloqueado,
  FIELD_CLASS as RIBBON_FIELD,
} from '../primitives';
import { CLASE_POPOVER } from '../popovers';
import {
  buildBibliographyList,
  citationHtml,
  citationText,
  escapeHtml,
  esEstiloDeCita,
  ESTILOS_DE_CITA,
  NOMBRE_DE_ESTILO,
  numerosDeCita,
} from '../../bibliography';
import type { EstiloDeCita, Source, SourceType } from '../../bibliography';
import { conDeshacer } from '../../canvas/historia';
import { escribirFuentes, leerFuentes, seccionBibliografia, type Fuentes } from '../../fuentes';

// El anillo canónico vive en `@sytue/ui/styles.css` (.sytue-focus-ring): una sola
// definición para toda la suite, en vez de la copia que cada fichero perdía a su manera.
const FOCUS_RING = 'sytue-focus-ring';

/* Trigger 28×28 (misma receta que Correspondencia/Insertar: primitives no exporta la const). */
const TRIGGER_CLASS =
  'inline-flex h-7 w-7 items-center justify-center rounded-sm text-text-muted ' +
  'hover:bg-bg-subtle hover:text-text aria-expanded:bg-selected aria-expanded:text-text ' +
  'disabled:pointer-events-none disabled:opacity-40 ' +
  FOCUS_RING;

const PANEL_CLASS =
  `${CLASE_POPOVER} fixed z-[var(--z-popover)] mt-1 rounded-md border border-border ` +
  'sytue-menu-surface p-2 shadow-[var(--shadow-lg)]';

const FIELD_CLASS = `${RIBBON_FIELD} w-full`;

const ACTION_CLASS =
  'h-6 w-full rounded-sm border border-border bg-surface px-2 text-xs text-text hover:bg-bg-subtle ' +
  'disabled:pointer-events-none disabled:opacity-40 ' +
  FOCUS_RING;

/* ---------- Pegamento con el folio (el HTML ES el modelo) ---------- */

const CITATION_SELECTOR = 'span[data-citation]';

/** El autosave escucha `input` en el root; las mutaciones manuales lo emiten. */
function emitInput(root: HTMLElement): void {
  root.dispatchEvent(new Event('input', { bubbles: true }));
}

const TYPES: readonly SourceType[] = ['libro', 'articulo', 'web'];

/** Escribe las fuentes y el estilo en un paso de deshacer y dispara el autosave. */
function guardarFuentes(root: HTMLElement, f: Fuentes): void {
  conDeshacer(root, () => escribirFuentes(root, f));
  emitInput(root);
}

/** Id estable «src-N» saltando los ocupados (mismo criterio que fn-N/cap-N/h-N). */
function nextSourceId(sources: Source[]): string {
  let n = 0;
  for (const s of sources) {
    const m = /^src-(\d+)$/.exec(s.id);
    if (m) n = Math.max(n, Number(m[1]));
  }
  return `src-${n + 1}`;
}

/** Inserta el marcador de cita en el caret vivo del folio (como insertMergeField). */
function insertCitation(source: Source, f: Fuentes): void {
  const root = getEditorRoot();
  if (!root) return;
  if (!root.contains(document.activeElement)) root.focus({ preventScroll: true });
  try {
    // IEEE cita por número: el que ya tenga la fuente o el siguiente.
    const n = numerosDeCita(f.fuentes, [...idsCitados(root), source.id]).get(source.id) ?? 1;
    executeEditingCommand('insertHTML', citationHtml(source, f.estilo, n));
  } catch {
    /* navegador sin soporte: no-op */
  }
}

/** Los ids citados en el folio, en orden y con repeticiones. */
const idsCitados = (root: HTMLElement): string[] =>
  Array.from(root.querySelectorAll(CITATION_SELECTOR)).map(
    (el) => el.getAttribute('data-citation') ?? '',
  );

/** Reescribe las citas que ya estén, por si cambió su fuente o el estilo. */
function refrescarCitas(root: HTMLElement, { fuentes, estilo }: Fuentes): void {
  const byId = new Map(fuentes.map((s) => [s.id, s] as const));
  const numeros = numerosDeCita(fuentes, idsCitados(root));
  root.querySelectorAll<HTMLElement>(CITATION_SELECTOR).forEach((el) => {
    const id = el.getAttribute('data-citation') ?? '';
    const s = byId.get(id);
    const texto = s && citationText(s, estilo, numeros.get(id));
    if (texto && el.textContent !== texto) el.textContent = texto;
  });
}

/**
 * (Re)genera la bibliografía: refresca el texto de cada cita desde su fuente y
 * reconstruye <section data-bibliography> con las fuentes citadas, en el estilo
 * elegido. Si la sección ya existe se reescribe en su sitio; si no, se coloca al
 * final (antes de las notas al pie, que son el cierre del folio). Devuelve el nº
 * de fuentes listadas (para el aviso). Un paso de deshacer; emite `input`.
 */
export function rebuildBibliography(root: HTMLElement, f: Fuentes, t: DocsT): number {
  const section = conDeshacer(root, () => {
    refrescarCitas(root, f);
    // El encabezado y el aviso de «sin fuentes» acaban DENTRO del folio: son texto
    // visible del documento, así que salen del catálogo como cualquier otro rótulo.
    const entries = buildBibliographyList(f.fuentes, idsCitados(root), f.estilo);
    const sec = seccionBibliografia(root); // en su sitio, como el TDC, con sus fuentes
    sec.innerHTML =
      `<p><b>${escapeHtml(t('bib.heading'))}</b></p>` +
      (entries || `<p style="color:#64748b"><i>${escapeHtml(t('bib.empty'))}</i></p>`);
    return sec;
  });
  emitInput(root);
  return section.querySelectorAll('[data-bib-entry]').length;
}

/* ---------- Popover compartido (Escape + clic fuera) ---------- */

/** En una lista de fuentes el «[1]» de IEEE no dice de quién es: se enseña el autor. */
const estiloDeMuestra = (e: EstiloDeCita): EstiloDeCita => (e === 'ieee' ? 'apa' : e);

/* ---------- Gestor de fuentes (CRUD) ---------- */

const BLANK_DRAFT: Source = {
  id: '',
  type: 'libro',
  author: '',
  title: '',
  year: '',
  publisher: '',
};

/** Clave de catálogo con el nombre del tipo de fuente. */
const TYPE_KEY: Record<SourceType, 'bib.type.book' | 'bib.type.article' | 'bib.type.web'> = {
  libro: 'bib.type.book',
  articulo: 'bib.type.article',
  web: 'bib.type.web',
};

/** Rótulo del campo «publisher» según el tipo (editorial/revista/sitio). */
function publisherLabel(t: DocsT, type: SourceType): string {
  if (type === 'libro') return t('bib.field.publisher');
  return type === 'articulo' ? t('bib.field.journal') : t('bib.field.site');
}

function FuentesPopover({
  datos,
  onChange,
}: {
  datos: Fuentes;
  onChange: (next: Fuentes) => void;
}): JSX.Element {
  const sources = datos.fuentes;
  const bloqueado = useBloqueado('bibSources');
  const { open, setOpen, rootRef } = usePopover();
  const t = useT();
  // Borrador del formulario; id === '' = fuente nueva, si no se está editando esa.
  const [draft, setDraft] = useState<Source>(BLANK_DRAFT);

  const setField = (patch: Partial<Source>): void => setDraft((d) => ({ ...d, ...patch }));
  const editando = draft.id !== '';

  const guardar = (): void => {
    const root = getEditorRoot();
    if (!root || draft.title.trim() === '') return;
    const clean: Source = { ...draft, id: draft.id || nextSourceId(sources) };
    const next = editando
      ? sources.map((s) => (s.id === clean.id ? clean : s))
      : [...sources, clean];
    guardarFuentes(root, { ...datos, fuentes: next });
    onChange({ ...datos, fuentes: next });
    setDraft(BLANK_DRAFT);
  };

  const borrar = (id: string): void => {
    const root = getEditorRoot();
    if (!root) return;
    const next = sources.filter((s) => s.id !== id);
    guardarFuentes(root, { ...datos, fuentes: next });
    onChange({ ...datos, fuentes: next });
    if (draft.id === id) setDraft(BLANK_DRAFT);
  };

  return (
    <div ref={rootRef} class="relative">
      <button
        type="button"
        class={TRIGGER_CLASS}
        aria-label={t('bib.sources.manage')}
        title={t('bib.sources.manage')}
        aria-haspopup="true"
        aria-expanded={open}
        disabled={bloqueado}
        aria-pressed={sources.length > 0}
        onMouseDown={(e) => e.preventDefault()}
        onClick={() => setOpen(!open)}
      >
        <EditorIcon name="book" />
      </button>
      {open && (
        <div
          role="group"
          aria-label={t('bib.sources')}
          class={`${PANEL_CLASS} w-80 max-w-[calc(100vw-16px)]`}
        >
          <div class="text-text pb-1 text-xs font-medium">{t('bib.sources')}</div>

          {sources.length > 0 && (
            <ul class="border-border mb-2 max-h-40 list-none overflow-auto border-b pb-1.5">
              {sources.map((s) => (
                <li key={s.id} class="flex items-center gap-1.5 py-0.5">
                  <button
                    type="button"
                    class={
                      'hover:bg-bg-subtle min-w-0 flex-1 rounded-sm px-1.5 py-1 text-left ' +
                      FOCUS_RING
                    }
                    title={t('bib.source.edit', { name: s.title || s.author })}
                    onClick={() => setDraft(s)}
                  >
                    <span class="text-text block truncate text-xs">
                      {s.title || t('bib.source.untitled')}
                    </span>
                    <span class="sytue-meta-dense block truncate">
                      {citationText(s, estiloDeMuestra(datos.estilo))} · {t(TYPE_KEY[s.type])}
                    </span>
                  </button>
                  <button
                    type="button"
                    class={
                      'text-text-muted inline-flex h-6 w-6 shrink-0 items-center justify-center rounded-sm ' +
                      'hover:bg-bg-subtle hover:text-danger-text ' +
                      FOCUS_RING
                    }
                    aria-label={t('bib.source.delete', { name: s.title || s.author })}
                    title={t('bib.source.delete.title')}
                    onClick={() => borrar(s.id)}
                  >
                    <EditorIcon name="trash" size="md" />
                  </button>
                </li>
              ))}
            </ul>
          )}

          <div class="sytue-meta-dense pb-1">
            {editando ? t('bib.form.edit') : t('bib.form.add')}
          </div>
          <div class="grid gap-1.5">
            <select
              class={`${FIELD_CLASS} cursor-pointer`}
              aria-label={t('bib.type')}
              value={draft.type}
              onChange={(e) => setField({ type: e.currentTarget.value as SourceType })}
            >
              {/* El parámetro NO se llama `t`: ensombrecería la `t` de traducción. */}
              {TYPES.map((type) => (
                <option key={type} value={type}>
                  {t(TYPE_KEY[type])}
                </option>
              ))}
            </select>
            <input
              class={FIELD_CLASS}
              aria-label={t('bib.field.author')}
              placeholder={t('bib.field.author.placeholder')}
              value={draft.author}
              onInput={(e) => setField({ author: e.currentTarget.value })}
            />
            <input
              class={FIELD_CLASS}
              aria-label={t('bib.field.title')}
              placeholder={t('bib.field.title')}
              value={draft.title}
              onInput={(e) => setField({ title: e.currentTarget.value })}
            />
            <div class="grid grid-cols-2 gap-1.5">
              <input
                class={FIELD_CLASS}
                aria-label={t('bib.field.year')}
                placeholder={t('bib.field.year')}
                inputMode="numeric"
                value={draft.year}
                onInput={(e) => setField({ year: e.currentTarget.value })}
              />
              <input
                class={FIELD_CLASS}
                aria-label={publisherLabel(t, draft.type)}
                placeholder={publisherLabel(t, draft.type)}
                value={draft.publisher}
                onInput={(e) => setField({ publisher: e.currentTarget.value })}
              />
            </div>
            {draft.type === 'web' && (
              <input
                class={FIELD_CLASS}
                aria-label={t('common.url')}
                placeholder="URL"
                value={draft.url ?? ''}
                onInput={(e) => setField({ url: e.currentTarget.value })}
              />
            )}
            <div class="flex gap-1.5 pt-0.5">
              {editando && (
                <button type="button" class={ACTION_CLASS} onClick={() => setDraft(BLANK_DRAFT)}>
                  {t('action.cancel')}
                </button>
              )}
              <button
                type="button"
                class={ACTION_CLASS}
                disabled={draft.title.trim() === ''}
                onClick={guardar}
              >
                {editando ? t('bib.form.update') : t('bib.form.add')}
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}

/* ---------- Insertar cita ---------- */

function InsertarCitaPopover({ datos }: { datos: Fuentes }): JSX.Element {
  const sources = datos.fuentes;
  const bloqueado = useBloqueado('bibCite');
  const { open, setOpen, rootRef } = usePopover();
  const t = useT();

  return (
    <div ref={rootRef} class="relative">
      <button
        type="button"
        class={TRIGGER_CLASS}
        aria-label={t('bib.cite')}
        title={t('bib.cite')}
        aria-haspopup="true"
        aria-expanded={open}
        disabled={bloqueado || sources.length === 0}
        onMouseDown={(e) => e.preventDefault()} // conserva el caret del folio
        onClick={() => setOpen(!open)}
      >
        <EditorIcon name="citation" />
      </button>
      {open && (
        // onMouseDown solo evita perder el foco del lienzo; cada fuente es un <button>.
        // eslint-disable-next-line jsx-a11y/no-noninteractive-element-interactions
        <div
          role="group"
          aria-label={t('bib.cite')}
          class={`${PANEL_CLASS} max-h-64 w-64 overflow-auto`}
          onMouseDown={(e) => e.preventDefault()}
        >
          <div class="sytue-meta-dense px-1 pb-1">{t('bib.cite.atCursor')}</div>
          {sources.map((s) => (
            <button
              key={s.id}
              type="button"
              class={
                'hover:bg-bg-subtle flex w-full flex-col items-start rounded-sm px-2 py-1 text-left ' +
                FOCUS_RING
              }
              title={t('bib.cite.source', { name: s.title || s.author })}
              onClick={() => {
                insertCitation(s, datos);
                setOpen(false);
              }}
            >
              <span class="text-text max-w-full min-w-0 truncate text-xs">
                {s.title || t('bib.source.untitled')}
              </span>
              <span class="sytue-meta-dense">{citationText(s, estiloDeMuestra(datos.estilo))}</span>
            </button>
          ))}
        </div>
      )}
    </div>
  );
}

/** Guarda el estilo y, si ya hay citas o bibliografía, las reescribe con él. */
export function cambiarEstilo(root: HTMLElement, f: Fuentes, t: DocsT): void {
  conDeshacer(root, () => {
    escribirFuentes(root, f);
    refrescarCitas(root, f);
    if (root.querySelector('[data-bib-entry]')) rebuildBibliography(root, f, t);
  });
  emitInput(root);
}

/** El estilo de cita como lista de botones, para la hoja del teléfono. */
export function EstiloDeCitaCuerpo(p: { ctx: EditorContext; close: () => void }): JSX.Element {
  const { t } = p.ctx;
  const datos = leerFuentes(getEditorRoot());
  return (
    <div role="group" aria-label={t('bib.style')} class="grid grid-cols-2 gap-2">
      {ESTILOS_DE_CITA.map((v) => (
        <Button
          key={v}
          variant="secondary"
          aria-pressed={datos.estilo === v}
          onClick={() => {
            const root = getEditorRoot();
            if (root) cambiarEstilo(root, { ...datos, estilo: v }, t);
            p.close();
          }}
        >
          {NOMBRE_DE_ESTILO[v]}
        </Button>
      ))}
    </div>
  );
}

/* ---------- El grupo ---------- */

export function CitasBibliografiaGroup({ ctx }: { ctx: EditorContext }): JSX.Element {
  const [datos, setDatos] = useState<Fuentes>({ estilo: 'apa', fuentes: [] });
  const toast = useToast();

  // Lee las fuentes embebidas al montar y al re-aplicarse el contenido (carga,
  // adopción remota, restauración de versión) — como CorrespondenciaGroup.
  useEffect(() => {
    setDatos(leerFuentes(getEditorRoot()));
  }, [ctx.contentEpoch]);

  const t = ctx.t;

  const actualizar = (): void => {
    const root = getEditorRoot();
    if (!root) return;
    const n = rebuildBibliography(root, datos, t);
    seccionBibliografia(root).scrollIntoView({ block: 'nearest' });
    toast.notify({
      tone: 'success',
      title: n > 0 ? t('bib.updated', { count: n }) : t('bib.updated.none'),
    });
  };

  return (
    <RibbonGroup label={t('bib.group')}>
      <FuentesPopover datos={datos} onChange={setDatos} />
      <InsertarCitaPopover datos={datos} />
      {/* Cambiar de estilo rehace a la vez las citas y la bibliografía que ya estén. */}
      <RibbonSelect
        commandId="citationStyle"
        width={92}
        value={datos.estilo}
        options={ESTILOS_DE_CITA.map((v) => ({ value: v, label: NOMBRE_DE_ESTILO[v] }))}
        onSelect={(v) => {
          const root = getEditorRoot();
          if (!root || !esEstiloDeCita(v)) return;
          const next = { ...datos, estilo: v };
          setDatos(next);
          cambiarEstilo(root, next, t);
        }}
      />
      <RibbonButton commandId="bibUpdate" icon="bibliography" onAction={actualizar} />
    </RibbonGroup>
  );
}
