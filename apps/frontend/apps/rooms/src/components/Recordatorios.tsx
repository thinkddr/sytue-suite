/* SPDX-License-Identifier: Apache-2.0 */
/**
 * Recordatorios — poner, quitar y avisar de los mensajes que se pidió recordar en este
 * navegador (`lib/recordatorios.ts`): el gancho que lleva la cuenta, el diálogo que pregunta
 * cuándo y el panel con los pendientes.
 */
import type { JSX } from 'preact';
import { useEffect, useMemo, useRef, useState } from 'preact/hooks';
import { Button, EmptyState, Icon, IconButton, Input, Modal, useUltimo } from '@sytue/ui';
import { formatTime, type Locale } from '@sytue/i18n';
import { formatSchedule, toLocalValue } from '../lib/schedule.js';
import {
  CLAVE_RECORDATORIOS,
  conRecordatorio,
  guardarRecordatorios,
  leerRecordatorios,
  opcionesDeRecordatorio,
  repartir,
  SIN_RECORDATORIOS,
  sinRecordatorio,
  type Recordatorio,
} from '../lib/recordatorios.js';
import { useLocal } from '../lib/local.js';
import type { T } from '../i18n/index.js';
import { TrashGlyph } from './glyphs.js';

/** Los pendientes de este navegador. `avisar` recibe cada uno una vez, al vencer; con
 *  `listo` en false (los canales aún no han llegado) espera, para poder decir de dónde es. */
export function useRecordatorios(
  avisar: (r: Recordatorio) => void,
  listo = true,
): {
  lista: readonly Recordatorio[];
  mensajes: ReadonlySet<string>;
  poner: (r: Recordatorio) => void;
  quitar: (mensaje: string) => void;
} {
  const [lista] = useLocal<readonly Recordatorio[]>(CLAVE_RECORDATORIOS, SIN_RECORDATORIOS);
  const avisarRef = useUltimo(avisar);
  // Una mirada cada pocos segundos y no un temporizador por aviso: con el equipo dormido
  // un `setTimeout` largo se retrasa, y otra pestaña puede haberlo dado ya.
  useEffect(() => {
    if (!listo || lista.length === 0) return;
    const mirar = (): void => {
      const { vencidos, quedan } = repartir(leerRecordatorios(), Date.now());
      if (vencidos.length === 0) return;
      guardarRecordatorios(quedan);
      for (const r of vencidos) avisarRef.current(r);
    };
    mirar();
    const reloj = window.setInterval(mirar, 5000);
    return () => window.clearInterval(reloj);
  }, [listo, lista, avisarRef]);
  const mensajes = useMemo(() => new Set(lista.map((r) => r.mensaje)), [lista]);
  return {
    lista,
    mensajes,
    poner: (r) => guardarRecordatorios(conRecordatorio(leerRecordatorios(), r)),
    quitar: (m) => guardarRecordatorios(sinRecordatorio(leerRecordatorios(), m)),
  };
}

/** «¿Cuándo?»: las cuatro horas de siempre o una fecha. */
export function DialogoRecordatorio({
  onClose,
  onElegir,
  locale,
  t,
}: {
  onClose: () => void;
  onElegir: (cuando: number) => void;
  locale: Locale;
  t: T;
}): JSX.Element {
  // El reloj se lee al abrir: las opciones no cambian mientras se elige.
  const [ahora] = useState(() => Date.now());
  const [fecha, setFecha] = useState('');
  const primera = useRef<HTMLButtonElement>(null);
  useEffect(() => primera.current?.focus(), []);
  const elegida = fecha ? new Date(fecha).getTime() : NaN;
  return (
    <Modal open onClose={onClose} title={t('remind.title')} size="sm">
      <div class="flex flex-col gap-1">
        {opcionesDeRecordatorio(ahora).map((o, i) => (
          <button
            key={o.key}
            ref={i === 0 ? primera : null}
            type="button"
            onClick={() => onElegir(o.at)}
            class="text-text hover:bg-bg-subtle sytue-focus-ring rounded-control px-3 py-2 text-left text-sm pointer-coarse:min-h-[max(44px,2.75rem)]"
          >
            {o.key === 'schedule.tomorrow' || o.key === 'schedule.monday'
              ? t(o.key, { time: formatTime(locale, o.at) })
              : t(o.key)}
          </button>
        ))}
        <form
          class="border-border mt-2 flex flex-wrap items-end gap-2 border-t pt-3"
          onSubmit={(e) => {
            e.preventDefault();
            if (elegida > Date.now()) onElegir(elegida);
          }}
        >
          <label class="text-text-muted min-w-0 flex-1 text-xs">
            {t('composer.customDateTime')}
            <Input
              type="datetime-local"
              class="mt-1"
              value={fecha}
              min={toLocalValue(ahora)}
              onInput={(e) => setFecha(e.currentTarget.value)}
            />
          </label>
          <Button type="submit" size="sm" disabled={!(elegida > ahora)}>
            {t('action.save')}
          </Button>
        </form>
        {elegida > ahora ? (
          <p class="sytue-meta" role="status">
            {formatSchedule(locale, fecha)}
          </p>
        ) : null}
        <p class="text-text-muted mt-2 text-xs">{t('remind.help')}</p>
      </div>
    </Modal>
  );
}

/** Los pendientes, por orden de hora. No dice qué pone el mensaje: no se guarda. */
export function PanelDeRecordatorios({
  lista,
  canales,
  onIr,
  onQuitar,
  onClose,
  locale,
  t,
}: {
  lista: readonly Recordatorio[];
  /** Id de canal -> su nombre tal como se enseña («#ventas», «Ana»). */
  canales: Readonly<Record<string, string>>;
  onIr: (r: Recordatorio) => void;
  onQuitar: (mensaje: string) => void;
  onClose: () => void;
  locale: Locale;
  t: T;
}): JSX.Element {
  return (
    <aside
      class="sytue-sheet-corners border-border bg-surface marco:overflow-clip flex h-full w-full shrink-0 flex-col border-l md:w-[var(--rooms-rhs-width)] md:[--sytue-sheet-bl:0px] md:[--sytue-sheet-tl:0px]"
      aria-label={t('remind.list')}
    >
      <header class="bg-header text-header-fg flex h-14 shrink-0 items-center justify-between gap-2 px-4">
        <h2 class="text-md text-header-fg leading-tight font-semibold">{t('remind.list')}</h2>
        <IconButton
          size="lg"
          tone="header"
          label={t('action.closeNamed', { name: t('remind.list') })}
          showTitle={false}
          title={t('action.close')}
          onClick={onClose}
        >
          <Icon name="close" size={18} />
        </IconButton>
      </header>
      <div class="min-h-0 flex-1 overflow-y-auto py-2">
        <p class="text-text-muted px-4 pb-2 text-xs">{t('remind.help')}</p>
        {lista.length === 0 ? (
          <EmptyState class="py-4" title={t('remind.empty')} spot="emptyChat" />
        ) : (
          <ul>
            {lista.map((r) => {
              const cuando = formatSchedule(locale, toLocalValue(r.cuando));
              return (
                <li
                  key={r.mensaje}
                  class="border-border flex items-center gap-2 border-b px-2 py-1 last:border-b-0"
                >
                  <button
                    type="button"
                    title={t('message.goTo')}
                    onClick={() => onIr(r)}
                    class="hover:bg-bg-subtle sytue-focus-ring rounded-control min-w-0 flex-1 px-2 py-2 text-left pointer-coarse:min-h-[max(44px,2.75rem)]"
                  >
                    <span class="text-text block truncate text-sm font-semibold">{cuando}</span>
                    <span class="sytue-meta block truncate">
                      {canales[r.canal] ?? t('drafts.unknownChannel')}
                    </span>
                  </button>
                  <IconButton
                    size="sm"
                    label={`${t('remind.cancel')}: ${cuando}`}
                    showTitle={false}
                    title={t('remind.cancel')}
                    onClick={() => onQuitar(r.mensaje)}
                  >
                    <TrashGlyph size={14} />
                  </IconButton>
                </li>
              );
            })}
          </ul>
        )}
      </div>
    </aside>
  );
}
