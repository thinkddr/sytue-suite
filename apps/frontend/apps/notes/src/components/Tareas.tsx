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
  Dropdown,
  EmptyState,
  FieldGroup,
  Icon,
  IconButton,
  Input,
  MenuItem,
  Modal,
  SkeletonRows,
  cx,
} from '@sytue/ui';
import { contiene, intlTag, type Locale } from '@sytue/i18n';
import type { Task, TaskState } from '../client/notesApi.js';
import type { T } from '../i18n/index.js';
import { diaLocal, terminada, vecesTrasladada } from '../client/diario.js';
import { FalloDePagina, VacioDePagina } from './EstadosPagina.js';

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
                  <li key={x.id} class="notes-row">
                    <span class="notes-stream-glyph">
                      <Checkbox
                        checked={x.checked}
                        aria-label={x.title || t('note.untitled')}
                        onChange={(e) =>
                          onCambio(x, { checked: (e.target as HTMLInputElement).checked })
                        }
                        class="border-border h-4 w-4 shrink-0 rounded accent-[var(--sytue-primary)]"
                      />
                    </span>
                    <button
                      type="button"
                      onClick={() => onAbrir(x)}
                      class={cx(
                        'sytue-focus-ring text-text min-w-0 flex-1 truncate rounded-sm text-left text-base',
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
                      <Dropdown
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
                      </Dropdown>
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

/** «Posponer»: mañana con un clic, o el día que se elija. */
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
