// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos
/**
 * «Tareas»: las tareas de todos los cuadernos en una lista. Se
 * marcan, se cancelan y se posponen sin abrir su cuaderno; pulsar el título lo abre.
 * Se filtran por lo escrito (título o sitio), cada sitio lleva el color de su cuaderno
 * y los días que ya pasaron se marcan «Atrasadas», con «Hoy» para traerlas.
 */
import type { JSX } from 'preact';
import { useState } from 'preact/hooks';
import {
  Button,
  Checkbox,
  EmptyState,
  FieldGroup,
  Icon,
  IconButton,
  Input,
  MenuItem,
  Modal,
  Select,
  SkeletonRows,
  cx,
} from '@sytue/ui';
import { contiene, intlTag, type Locale } from '@sytue/i18n';
import type { Notebook } from '@sytue/api-clients';
import type { Task, TaskState } from '../client/notesApi.js';
import type { T } from '../i18n/index.js';
import { MAX_TITULO_TAREA, diaLocal, terminada, vecesTrasladada } from '../client/diario.js';
import { diaRapido } from '../client/recordatorios.js';
import { FalloDePagina, VacioDePagina } from './EstadosPagina.js';
import { MenuDeAcciones } from './MenuDeAcciones.js';

const ESTADOS = [
  ['open', 'filter.unchecked'],
  ['done', 'filter.checked'],
  ['cancelled', 'tasks.cancelled'],
] as const satisfies readonly (readonly [TaskState, string])[];

export function PanelTareas({
  t,
  locale,
  estado,
  tareas,
  fallo = false,
  onReintentar,
  onEstado,
  onAbrir,
  onCambio,
  onPosponer,
  onManana,
  onHoy,
  onNueva,
  colorDe,
}: {
  t: T;
  locale: Locale;
  estado: TaskState;
  /** null mientras carga. */
  tareas: Task[] | null;
  /** No han llegado: se dice, no se enseña «no hay tareas». */
  fallo?: boolean;
  /** Vuelve a pedir la pestaña que se está viendo. */
  onReintentar?: () => void;
  onEstado: (e: TaskState) => void;
  onAbrir: (t: Task) => void;
  onCambio: (t: Task, patch: { checked?: boolean; cancelled?: boolean }) => void;
  onPosponer: (t: Task) => void;
  onManana: (t: Task) => void;
  /** «Hoy» de una tarea atrasada: la trae al diario de hoy. */
  onHoy: (t: Task) => void;
  /** «Nueva tarea», en el día o el cuaderno que se elija; sin red no se ofrece. */
  onNueva?: (() => void) | undefined;
  /** El color del cuaderno (ya resuelto) para el punto de cada sitio, si se conoce. */
  colorDe?: (notebookId: string) => string | undefined;
}): JSX.Element {
  const hoy = diaLocal();
  // Lo escrito en el filtro: se queda al cambiar de pestaña, como el del cuaderno.
  const [filtro, setFiltro] = useState('');
  // Pendiente en un día que ya pasó: lo que se quedó sin hacer.
  const atrasada = (x: Task) => estado === 'open' && !!x.daily_date && x.daily_date < hoy;
  // Dónde vive cada tarea: su día («Hoy», o la fecha) o su cuaderno. Las de un mismo
  // sitio van bajo un solo rótulo, en vez de repetirlo debajo de cada una.
  const dondeEsta = (x: Task) =>
    x.daily_date
      ? x.daily_date === hoy
        ? t('daily.today')
        : new Date(`${x.daily_date}T12:00:00`).toLocaleDateString(intlTag(locale), {
            weekday: 'long',
            day: 'numeric',
            month: 'long',
          })
      : x.notebook || t('notebook.untitled');
  // El filtro mira el título y el sitio, sin acentos ni mayúsculas (`contiene`).
  const visibles = (tareas ?? []).filter(
    (x) => contiene(x.title ?? '', filtro) || contiene(dondeEsta(x), filtro),
  );
  const grupos: { donde: string; tareas: Task[]; atrasada: boolean; color?: string }[] = [];
  for (const x of visibles) {
    const donde = dondeEsta(x);
    const ultimo = grupos[grupos.length - 1];
    if (ultimo && ultimo.donde === donde) ultimo.tareas.push(x);
    else {
      const color = colorDe?.(x.notebook_id);
      grupos.push({ donde, tareas: [x], atrasada: atrasada(x), ...(color ? { color } : {}) });
    }
  }
  return (
    <div class="notes-col notes-page">
      <div class="notes-page-head">
        <h2 class="notes-page-title">{t('tasks.title')}</h2>
        {onNueva ? (
          <Button
            size="sm"
            variant="secondary"
            class="ms-auto"
            leadingIcon={<Icon name="plus" size={16} />}
            onClick={onNueva}
          >
            {t('tasks.add')}
          </Button>
        ) : null}
        <div class="notes-seg -mr-2" role="group" aria-label={t('tasks.title')}>
          {ESTADOS.map(([e, rotulo]) => (
            <button
              type="button"
              key={e}
              class="notes-seg-item sytue-focus-ring"
              aria-pressed={estado === e}
              onClick={() => onEstado(e)}
            >
              {t(rotulo)}
            </button>
          ))}
        </div>
      </div>
      {fallo && onReintentar ? (
        <FalloDePagina t={t} onReintentar={onReintentar} />
      ) : tareas === null ? (
        <SkeletonRows class="-mx-2" rows={5} />
      ) : tareas.length === 0 ? (
        // El glifo del destino «Tareas» y, en las pendientes, de dónde salen.
        <VacioDePagina
          frase={t(`tasks.empty.${estado}`)}
          icono="check"
          {...(estado === 'open' ? { pista: t('tasks.emptyHint') } : {})}
        />
      ) : (
        <>
          {/* La misma línea que la captura del día y el buscador: sobre una raya. */}
          <div class="notes-capture mb-4">
            <span class="notes-stream-glyph mt-0!">
              <Icon name="search" size={16} />
            </span>
            <Input
              type="search"
              value={filtro}
              aria-label={t('tasks.filter')}
              placeholder={t('tasks.filter')}
              class="notes-capture-input"
              onInput={(e) => setFiltro((e.target as HTMLInputElement).value)}
            />
          </div>
          {grupos.length === 0 ? (
            <EmptyState
              compact
              title={t('tasks.noMatches')}
              action={
                <Button variant="secondary" size="sm" onClick={() => setFiltro('')}>
                  {t('filter.clear')}
                </Button>
              }
            />
          ) : null}
          {grupos.map((g) => (
            <section
              key={`${g.donde}:${g.tareas[0]!.id}`}
              class="notes-group-block"
              aria-label={g.atrasada ? `${g.donde} · ${t('tasks.overdue')}` : g.donde}
            >
              <h3 class="notes-group notes-group--fila">
                {g.color ? (
                  <span
                    aria-hidden="true"
                    class="notes-group-dot"
                    style={{ background: g.color }}
                  />
                ) : null}
                <span class="notes-group-label">{g.donde}</span>
                {g.atrasada ? <span class="notes-overdue">{t('tasks.overdue')}</span> : null}
              </h3>
              <ul class="notes-rows">
                {g.tareas.map((x) => (
                  // Con el dedo los botones de la derecha miden 44: la casilla y el título
                  // van centrados con ellos, no pegados arriba.
                  <li key={x.id} class="notes-row pointer-coarse:items-center">
                    <span class="notes-stream-glyph">
                      <label class="grid shrink-0 cursor-pointer place-items-center pointer-coarse:-m-3 pointer-coarse:p-3">
                        <Checkbox
                          checked={x.checked}
                          aria-label={x.title || t('note.untitled')}
                          onChange={(e) =>
                            onCambio(x, { checked: (e.target as HTMLInputElement).checked })
                          }
                          class="border-border size-5 shrink-0 rounded accent-[var(--sytue-primary)]"
                        />
                      </label>
                    </span>
                    <button
                      type="button"
                      onClick={() => onAbrir(x)}
                      class={cx(
                        'sytue-focus-ring text-text min-w-0 flex-1 truncate rounded-sm text-left text-base pointer-coarse:min-h-[max(44px,2.75rem)]',
                        terminada(x) && 'text-text-muted line-through',
                      )}
                    >
                      {x.title || t('note.untitled')}
                    </button>
                    {vecesTrasladada(x) > 0 && !terminada(x) ? (
                      <span class="notes-carry">
                        {t('task.carried', { count: vecesTrasladada(x) })}
                      </span>
                    ) : null}
                    <span class="notes-row-actions">
                      {/* Atrasada, lo que toca es traerla a hoy; si no, dejarla para mañana. */}
                      {atrasada(x) ? (
                        <Button
                          variant="ghost"
                          size="xs"
                          title={t('task.toToday')}
                          aria-label={t('task.toToday')}
                          onClick={() => onHoy(x)}
                        >
                          {t('daily.today')}
                        </Button>
                      ) : estado === 'open' ? (
                        <Button variant="ghost" size="xs" onClick={() => onManana(x)}>
                          {t('task.tomorrow')}
                        </Button>
                      ) : null}
                      <MenuDeAcciones
                        label={t('common.more')}
                        align="end"
                        trigger={(props) => (
                          <IconButton {...props} label={t('common.more')} size="sm">
                            <Icon name="ellipsis" size={16} />
                          </IconButton>
                        )}
                      >
                        <MenuItem onClick={() => onAbrir(x)}>{t('tasks.openNotebook')}</MenuItem>
                        {estado === 'open' ? (
                          <MenuItem onClick={() => onPosponer(x)}>{t('task.postpone')}</MenuItem>
                        ) : null}
                        <MenuItem onClick={() => onCambio(x, { cancelled: !x.cancelled_at })}>
                          {t(x.cancelled_at ? 'task.reopen' : 'task.cancel')}
                        </MenuItem>
                      </MenuDeAcciones>
                    </span>
                  </li>
                ))}
              </ul>
            </section>
          ))}
        </>
      )}
    </div>
  );
}

/** «Posponer»: mañana, el lunes o en una semana con un clic, o el día que se elija. */
export function PosponerModal({
  t,
  abierto,
  manana,
  onClose,
  onPick,
}: {
  t: T;
  abierto: boolean;
  /** `YYYY-MM-DD` de mañana, que es también el valor inicial del campo. */
  manana: string;
  onClose: () => void;
  onPick: (date: string) => void;
}): JSX.Element {
  const [dia, setDia] = useState(manana);
  return (
    <Modal
      open={abierto}
      onClose={onClose}
      title={t('task.postpone')}
      size="sm"
      footer={
        <>
          <Button variant="secondary" onClick={onClose}>
            {t('common.cancel')}
          </Button>
          <Button disabled={!/^\d{4}-\d{2}-\d{2}$/.test(dia)} onClick={() => onPick(dia)}>
            {t('task.postponeAction')}
          </Button>
        </>
      }
    >
      <div class="grid gap-3">
        <Button variant="secondary" onClick={() => onPick(manana)}>
          {t('task.tomorrow')}
        </Button>
        <Button variant="secondary" onClick={() => onPick(diaRapido('lunes'))}>
          {t('when.nextMonday')}
        </Button>
        <Button variant="secondary" onClick={() => onPick(diaRapido('semana'))}>
          {t('when.in1Week')}
        </Button>
        <FieldGroup label={t('task.postponeDate')} htmlFor="notes-posponer-dia">
          <Input
            id="notes-posponer-dia"
            type="date"
            value={dia}
            min={manana}
            onInput={(e) => setDia(e.currentTarget.value)}
          />
        </FieldGroup>
      </div>
    </Modal>
  );
}

/** Dónde nace una tarea añadida desde «Tareas»: un día del diario o un cuaderno. */
export type DestinoDeTarea = { dia: string } | { cuaderno: string };

/**
 * «Nueva tarea» desde «Tareas»: qué hay que hacer y dónde. Empieza en el día de hoy, que es
 * lo corriente; si no se puede crear, el diálogo sigue abierto con lo escrito.
 */
export function NuevaTareaModal({
  t,
  cuadernos,
  onClose,
  onCrear,
}: {
  t: T;
  /** Donde se puede escribir sin clave: ni cifrados, ni de solo lectura, ni diarios. */
  cuadernos: readonly Notebook[];
  onClose: () => void;
  /** `true` si ha entrado. */
  onCrear: (titulo: string, destino: DestinoDeTarea) => Promise<boolean>;
}): JSX.Element {
  const [titulo, setTitulo] = useState('');
  const [donde, setDonde] = useState('');
  const [dia, setDia] = useState(diaLocal());
  const [guardando, setGuardando] = useState(false);
  const vale = titulo.trim() !== '' && (donde !== '' || /^\d{4}-\d{2}-\d{2}$/.test(dia));
  const crear = async () => {
    if (!vale || guardando) return;
    setGuardando(true);
    const hecha = await onCrear(titulo.trim(), donde ? { cuaderno: donde } : { dia });
    if (hecha) onClose();
    else setGuardando(false);
  };
  return (
    <Modal
      open
      onClose={onClose}
      title={t('tasks.add')}
      size="sm"
      footer={
        <>
          <Button variant="ghost" onClick={onClose}>
            {t('common.cancel')}
          </Button>
          <Button type="submit" form="notes-nueva-tarea" disabled={!vale || guardando}>
            {t('capture.add')}
          </Button>
        </>
      }
    >
      <form
        id="notes-nueva-tarea"
        class="grid gap-3"
        onSubmit={(e) => {
          e.preventDefault();
          void crear();
        }}
      >
        <FieldGroup label={t('note.newTodo')} htmlFor="notes-nueva-tarea-titulo">
          <Input
            id="notes-nueva-tarea-titulo"
            value={titulo}
            maxLength={MAX_TITULO_TAREA}
            autocomplete="off"
            onInput={(e) => setTitulo(e.currentTarget.value)}
          />
        </FieldGroup>
        <FieldGroup label={t('tasks.where')} htmlFor="notes-nueva-tarea-donde">
          <Select
            id="notes-nueva-tarea-donde"
            value={donde}
            onChange={(e) => setDonde(e.currentTarget.value)}
          >
            <option value="">{t('tasks.inDay')}</option>
            {cuadernos.map((nb) => (
              <option key={nb.id} value={nb.id}>
                {nb.title || t('notebook.untitled')}
              </option>
            ))}
          </Select>
        </FieldGroup>
        {donde === '' ? (
          <FieldGroup label={t('task.postponeDate')} htmlFor="notes-nueva-tarea-dia">
            <Input
              id="notes-nueva-tarea-dia"
              type="date"
              value={dia}
              onInput={(e) => setDia(e.currentTarget.value)}
            />
          </FieldGroup>
        ) : null}
      </form>
    </Modal>
  );
}
