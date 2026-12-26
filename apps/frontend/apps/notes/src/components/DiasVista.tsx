// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos
/*
 * Las vistas del diario que miran más de un día: Semana (siete columnas, una en el
 * teléfono), Mes (la rejilla de lunes a domingo), Días (el diario seguido, del más reciente
 * hacia atrás) y «Este día» (el mismo día de años anteriores). Y la agenda del día, leída de
 * Sytue Calendar.
 *
 * Las notas aquí se LEEN: una línea cada una, y pulsarla la abre en su día, que es donde
 * vive el editor; así no hay un segundo editor que mantener. Mover una nota de día es
 * soltar su asa, en la lista del día, sobre la barra de semana (`zonaDeDia`).
 */
import type { JSX } from 'preact';
import { useEffect, useRef, useState } from 'preact/hooks';
import { Button, Icon, SkeletonRows, cx, EmptyState } from '@sytue/ui';
import { intlTag, type Locale } from '@sytue/i18n';
import type { DailyDay, Note } from '@sytue/api-clients';
import type { T } from '../i18n/index.js';
import {
  diaLocal,
  desplazarDia,
  mesDe,
  resumenNota,
  semanaDe,
  terminada,
  TIPO_ARRASTRE_NOTA,
} from '../client/diario.js';
import { ventanaLocal } from '../client/agenda.js';
import * as api from '../client/notesApi.js';
import { CargaDePagina, FalloDePagina, FILAS_CARGA_PAGINA } from './EstadosPagina.js';

export type VistaDiario = 'day' | 'week' | 'month' | 'days';
export const VISTAS_DIARIO: readonly VistaDiario[] = ['day', 'week', 'month', 'days'];

/** Tramo de la vista Días por petición; «Días anteriores» trae otro. */
const TRAMO_DIAS = 14;
/** Las líneas que enseña un día en la rejilla del mes. */
const LINEAS_DEL_MES = 3;

const fecha = (dia: string) => new Date(`${dia}T12:00:00`);

interface ZonaDeDia {
  onDragOver?: (e: DragEvent) => void;
  onDrop?: (e: DragEvent) => void;
}

/** Lo que hace falta para que un día acepte una nota soltada encima. */
export function zonaDeDia(
  dia: string,
  onMoverADia?: (noteId: string, dia: string) => void,
): ZonaDeDia {
  if (!onMoverADia) return {};
  return {
    onDragOver: (e: DragEvent) => {
      if (!e.dataTransfer?.types.includes(TIPO_ARRASTRE_NOTA)) return;
      e.preventDefault();
      e.dataTransfer.dropEffect = 'move';
    },
    onDrop: (e: DragEvent) => {
      const id = e.dataTransfer?.getData(TIPO_ARRASTRE_NOTA);
      if (!id) return;
      e.preventDefault();
      onMoverADia(id, dia);
    },
  };
}

/** Abre una nota en su día: la elegida, no solo el día. */
type AbrirNota = (note: Note) => void;

function FilaNota({ t, note, onNota }: { t: T; note: Note; onNota: AbrirNota }): JSX.Element {
  const texto = resumenNota(note);
  const linea = (
    <>
      {note.kind === 'todo' ? (
        <span
          class={cx('notes-day-box', note.checked && 'notes-day-box--done')}
          role="img"
          aria-label={t(note.checked ? 'filter.checked' : 'filter.unchecked')}
        />
      ) : (
        <span class="notes-day-dot" aria-hidden="true" />
      )}
      <span
        class={cx(
          'min-w-0 flex-1',
          note.kind === 'todo' && note.checked && 'line-through opacity-60',
        )}
      >
        {texto}
      </span>
    </>
  );
  return (
    <li>
      <button
        type="button"
        class="notes-day-line sytue-focus-ring w-full text-left pointer-coarse:min-h-[max(44px,2.75rem)]"
        onClick={() => onNota(note)}
      >
        {linea}
      </button>
    </li>
  );
}

/** Una nota que es solo un separador no tiene línea que enseñar aquí. */
const conLinea = (day: DailyDay | undefined): Note[] =>
  (day?.notes ?? []).filter((n) => resumenNota(n) !== '');

function ListaDia({
  t,
  day,
  onNota,
  vacio = true,
}: {
  t: T;
  day: DailyDay | undefined;
  onNota: AbrirNota;
  /** Decir «nada todavía» cuando el día está vacío; en la semana se deja en blanco. */
  vacio?: boolean;
}): JSX.Element | null {
  const notas = conLinea(day);
  if (!notas.length) {
    return vacio ? <EmptyState compact title={t('daily.empty')} /> : null;
  }
  return (
    <ul class="flex flex-col">
      {notas.map((n) => (
        <FilaNota key={n.id} t={t} note={n} onNota={onNota} />
      ))}
    </ul>
  );
}

interface VistaProps {
  t: T;
  locale: Locale;
  date: string;
  vista: Exclude<VistaDiario, 'day'>;
  /** Cambia cuando algo del diario cambia, para volver a pedirlo. */
  version: number;
  onDay: (date: string) => void;
  onNota: AbrirNota;
}

const porDia = (r: readonly DailyDay[]) => r.map((d) => [d.date, d] as const);

/** Semana, Mes o Días: varios días con sus notas en una sola petición por tramo. */
export function DiasVista({
  t,
  locale,
  date,
  vista,
  version,
  onDay,
  onNota,
}: VistaProps): JSX.Element {
  const mes = vista === 'month' ? mesDe(date) : null;
  const fijas = vista === 'week' ? semanaDe(date) : mes?.dias;
  // Lo que se mira: la semana o el mes enteros, o «hacia atrás desde este día».
  const clave = `${vista}:${fijas?.[0] ?? date}`;
  const [carga, setCarga] = useState<{ clave: string; dias: Map<string, DailyDay> } | null>(null);
  const [fallo, setFallo] = useState<string | null>(null);
  const [intento, setIntento] = useState(0);
  // «Días anteriores»: cuántos tramos hay a la vista, y si el siguiente está en camino.
  const [mas, setMas] = useState({ clave, tramos: 1, estado: 'listo' });
  const { tramos, estado: masEstado } = mas.clave === clave ? mas : { tramos: 1, estado: 'listo' };
  const claveRef = useRef(clave);
  claveRef.current = clave;
  const fechas =
    fijas ?? Array.from({ length: TRAMO_DIAS * tramos }, (_, i) => desplazarDia(date, -i));
  // El tramo `i` de «Días», del más nuevo al más viejo. El servicio da 31 días como mucho.
  const pedirTramo = (i: number) => {
    const fin = desplazarDia(date, -TRAMO_DIAS * i);
    return api.dailyRange(desplazarDia(fin, 1 - TRAMO_DIAS), fin, true);
  };
  useEffect(() => {
    let vivo = true;
    setFallo(null);
    Promise.all(
      fijas
        ? [api.dailyRange(fijas[0]!, fijas[fijas.length - 1]!, true)]
        : Array.from({ length: tramos }, (_, i) => pedirTramo(i)),
    )
      .then((r) => vivo && setCarga({ clave, dias: new Map(porDia(r.flat())) }))
      .catch(() => vivo && setFallo(clave));
    return () => {
      vivo = false;
    };
    // `tramos` no: «Días anteriores» pide solo el suyo.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [clave, version, intento]);
  const pedirMas = async () => {
    setMas({ clave, tramos, estado: 'pidiendo' });
    try {
      const r = await pedirTramo(tramos);
      if (claveRef.current !== clave) return;
      setCarga((c) =>
        c?.clave === clave ? { clave, dias: new Map([...c.dias, ...porDia(r)]) } : c,
      );
      setMas({ clave, tramos: tramos + 1, estado: 'listo' });
    } catch {
      if (claveRef.current === clave) setMas({ clave, tramos, estado: 'fallo' });
    }
  };
  // Si falla una recarga se queda lo que había: solo es un error sin nada que enseñar.
  const dias = carga?.clave === clave ? carga.dias : null;
  if (!dias && fallo === clave)
    return <FalloDePagina t={t} onReintentar={() => setIntento((n) => n + 1)} />;
  if (!dias) {
    return vista === 'week' ? (
      <div class="notes-week-view" aria-busy="true">
        {fechas.map((dia) => (
          <div key={dia} class="notes-week-col">
            <SkeletonRows rows={FILAS_CARGA_PAGINA} lines={1} />
          </div>
        ))}
      </div>
    ) : (
      <div class="notes-col mt-6" aria-busy="true">
        <CargaDePagina />
      </div>
    );
  }
  const hoy = diaLocal();
  const enPalabras = (dia: string, opciones: Intl.DateTimeFormatOptions) =>
    fecha(dia).toLocaleDateString(intlTag(locale), opciones);
  const cabecera = (dia: string, largo: boolean) => (
    <button
      type="button"
      class={cx('notes-days-head sytue-focus-ring', largo ? 'text-lg' : 'text-sm')}
      aria-current={dia === hoy ? 'date' : undefined}
      onClick={() => onDay(dia)}
    >
      {enPalabras(
        dia,
        largo
          ? { weekday: 'long', day: 'numeric', month: 'long' }
          : { weekday: 'short', day: 'numeric' },
      )}
    </button>
  );
  if (vista === 'week') {
    return (
      <section class="notes-week-view" aria-label={t('daily.view.week')}>
        {fechas.map((dia) => (
          <div key={dia} class="notes-week-col">
            {cabecera(dia, false)}
            <ListaDia t={t} day={dias.get(dia)} onNota={onNota} vacio={false} />
          </div>
        ))}
      </section>
    );
  }
  if (mes) {
    return (
      <section class="notes-month-view" aria-label={t('daily.view.month')}>
        {semanaDe(date).map((dia) => (
          <span key={dia} class="notes-month-name" aria-hidden="true">
            {enPalabras(dia, { weekday: 'short' })}
          </span>
        ))}
        {mes.dias.map((dia, i) => {
          const day = dias.get(dia);
          const notas = conLinea(day);
          const sobran = notas.length - LINEAS_DEL_MES;
          return (
            <button
              key={dia}
              type="button"
              class="notes-month-day sytue-focus-ring"
              // La rejilla empieza en lunes: el día 1 se coloca, y los huecos quedan vacíos.
              style={i === 0 ? { gridColumnStart: mes.huecos + 1 } : undefined}
              aria-current={dia === hoy ? 'date' : dia === date ? 'true' : undefined}
              data-abierto={dia === date ? '' : undefined}
              aria-label={[
                enPalabras(dia, { weekday: 'long', day: 'numeric', month: 'long' }),
                day?.total ? t('daily.marks', { total: day.total, pending: day.pending }) : '',
              ]
                .filter(Boolean)
                .join('. ')}
              onClick={() => onDay(dia)}
            >
              <span class="notes-month-number">{Number(dia.slice(8))}</span>
              {day?.total ? <span class="notes-month-dot" /> : null}
              {notas.slice(0, LINEAS_DEL_MES).map((n) => (
                <span
                  key={n.id}
                  class={cx('notes-month-line', terminada(n) && 'line-through opacity-60')}
                >
                  {resumenNota(n, 60)}
                </span>
              ))}
              {sobran > 0 ? <span class="notes-month-more">+{sobran}</span> : null}
            </button>
          );
        })}
      </section>
    );
  }
  // Días: solo los que tienen algo, como un diario seguido; el abierto, siempre.
  const conAlgo = fechas.filter((d) => d === date || dias.has(d));
  return (
    <section class="notes-col notes-days-view" aria-label={t('daily.view.days')}>
      {conAlgo.map((dia) => (
        <div key={dia} class="notes-days-entry">
          {cabecera(dia, true)}
          <ListaDia t={t} day={dias.get(dia)} onNota={onNota} />
        </div>
      ))}
      <div class="-ml-2 flex items-center gap-2">
        <Button
          variant="ghost"
          size="sm"
          loading={masEstado === 'pidiendo'}
          onClick={() => void pedirMas()}
        >
          {t(masEstado === 'fallo' ? 'common.retry' : 'daily.more')}
        </Button>
        <span role="status" class="text-danger-text text-sm">
          {masEstado === 'fallo' ? t('error.loadFailed') : ''}
        </span>
      </div>
    </section>
  );
}

/** «Este día»: el mismo día de años anteriores, solo si hay algo que enseñar. */
export function EsteDia({
  t,
  locale,
  date,
  onDay,
  onNota,
}: {
  t: T;
  locale: Locale;
  date: string;
  onDay: (date: string) => void;
  onNota: AbrirNota;
}): JSX.Element | null {
  const [dias, setDias] = useState<DailyDay[]>([]);
  useEffect(() => {
    let vivo = true;
    setDias([]);
    api
      .thisDay(date)
      .then((r) => vivo && setDias(r))
      .catch(() => undefined);
    return () => {
      vivo = false;
    };
  }, [date]);
  if (!dias.length) return null;
  return (
    <section class="notes-col" aria-label={t('onThisDay.title')}>
      <div class="notes-this-day">
        <h3 class="notes-group">{t('onThisDay.title')}</h3>
        {dias.map((d) => (
          <div key={d.date} class="notes-days-entry">
            <button
              type="button"
              class="notes-days-head sytue-focus-ring text-base"
              onClick={() => onDay(d.date)}
            >
              {fecha(d.date).toLocaleDateString(intlTag(locale), { dateStyle: 'long' })}
            </button>
            <ListaDia t={t} day={d} onNota={onNota} />
          </div>
        ))}
      </div>
    </section>
  );
}

/** La agenda del día desde Sytue Calendar. Sin eventos (o sin Calendar), nada. */
export function AgendaDia({
  t,
  locale,
  date,
  version,
  onCrearNotaReunion,
}: {
  t: T;
  locale: Locale;
  date: string;
  version: number;
  /** Crea en un clic una nota de reunión preestructurada para ese evento del calendario. */
  onCrearNotaReunion?: ((evento: api.EventoAgenda) => void) | undefined;
}): JSX.Element | null {
  const [eventos, setEventos] = useState<api.EventoAgenda[]>([]);
  useEffect(() => {
    let vivo = true;
    const { from, to } = ventanaLocal(date);
    api
      .agenda(date, from, to)
      .then((r) => vivo && setEventos(r))
      .catch(() => vivo && setEventos([]));
    return () => {
      vivo = false;
    };
  }, [date, version]);
  if (!eventos.length) return null;
  const hora = (iso: string) =>
    new Date(iso).toLocaleTimeString(intlTag(locale), { hour: '2-digit', minute: '2-digit' });
  return (
    <ul class="notes-agenda" aria-label={t('agenda.title')}>
      {eventos.map((e) => (
        <li key={e.id + e.start} class="notes-agenda-item group">
          <span class="bg-primary/70 h-4 w-[3px] shrink-0 rounded-full" aria-hidden="true" />
          <span class="notes-agenda-time min-w-[2.75rem]">
            {e.allDay ? t('agenda.allDay') : hora(e.start)}
          </span>
          {e.url ? (
            <a
              class="sytue-focus-ring min-w-0 flex-1 truncate rounded-sm font-medium hover:underline"
              href={e.url}
            >
              {e.name}
            </a>
          ) : (
            <span class="min-w-0 flex-1 truncate font-medium">{e.name}</span>
          )}
          {onCrearNotaReunion ? (
            <button
              type="button"
              onClick={() => onCrearNotaReunion(e)}
              title={t('agenda.createNote')}
              aria-label={`${t('agenda.createNote')}: ${e.name}`}
              class="text-text-subtle hover:bg-surface hover:text-text sytue-focus-ring inline-flex h-6 shrink-0 items-center justify-center gap-1 rounded-md px-1.5 text-xs font-medium opacity-0 transition-opacity duration-150 group-focus-within:opacity-100 group-hover:opacity-100 pointer-coarse:min-h-[max(44px,2.75rem)] pointer-coarse:min-w-[max(44px,2.75rem)] pointer-coarse:opacity-100"
            >
              <Icon name="pen" size={14} aria-hidden="true" />
              <span class="max-sm:sr-only">{t('agenda.createNote')}</span>
            </button>
          ) : null}
        </li>
      ))}
    </ul>
  );
}
