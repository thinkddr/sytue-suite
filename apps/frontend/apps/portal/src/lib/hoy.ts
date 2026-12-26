/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La tarjeta «Hoy» del Hub: los límites del día en la zona horaria de la
 * persona y el orden de la agenda (todo el día primero, luego por hora).
 */
import type { Locale } from '@sytue/i18n';
import { claveLocal } from './activity.js';

export interface EventoDeHoy {
  id: string;
  summary: string;
  start: string;
  end?: string;
  allDay: boolean;
  location?: string;
  /** El enlace de la videollamada, ya pasado por `enlaceDeReunion`. */
  reunion?: string;
}

/** Un correo sin leer de la tarjeta. Remitente y asunto los escribió otra persona: son texto. */
export interface CorreoDeHoy {
  hilo: string;
  remitente: string;
  asunto: string;
}

/** `https://`, un host de letras y cifras (nada de `usuario@`) y el resto en ASCII sin lo
 *  que iCalendar usa de separador. Lo que no encaja no se ofrece: el evento lo ha podido
 *  escribir otra persona. El mismo patrón está en `api.EnlaceDeReunion`. */
const REUNION =
  /^https:\/\/([a-z0-9](?:[a-z0-9.-]*[a-z0-9])?(?::\d{1,5})?)(?:[/?#][\x21\x23-\x2b\x2d-\x3a\x3d\x3f-\x5b\x5d-\x7e]*)?$/i;

/** El destino de «Unirse»: el enlace y a dónde va, o null si no es uno que se deba abrir. */
export function enlaceDeReunion(
  crudo: string | null | undefined,
): { href: string; host: string } | null {
  if (!crudo || crudo.length > 512) return null;
  const m = REUNION.exec(crudo);
  return m ? { href: crudo, host: m[1]!.toLowerCase() } : null;
}

/** El host como se enseña. Uno larguísimo se recorta por DELANTE: lo que dice de quién es
 *  va al final, y recortado por detrás «meet.google.com.malo.example» engañaría. */
export function rotuloDeHost(host: string): string {
  return host.length > 28 ? `…${host.slice(-27)}` : host;
}

/** Lo que enseña la tarjeta: el día, el siguiente o lo que queda de semana. */
export type Alcance = 'hoy' | 'manana' | 'semana';
export const ALCANCES: readonly Alcance[] = ['hoy', 'manana', 'semana'];

/** Los idiomas de la suite cuya semana empieza en domingo (CLDR: Portugal, Malta e
 *  Islandia); en los demás, en lunes. A mano porque no todos los navegadores dan
 *  `Intl.Locale.getWeekInfo`; el test los compara con el motor. */
export const SEMANA_EN_DOMINGO: readonly Locale[] = ['pt', 'mt', 'is'];

/**
 * De cuándo a cuándo es cada alcance en la zona horaria de la persona: los instantes que
 * se le piden a Calendar y los días naturales, que es como se comparan los eventos de
 * todo el día. Se suman DÍAS y no 24 horas: el del cambio de hora tiene 23 o 25.
 * «Esta semana» es lo que queda de ella, desde hoy.
 */
export function rangoDe(
  alcance: Alcance,
  ahora: Date,
  locale: Locale,
): { from: string; to: string; dias: [string, string] } {
  const dia = (n: number): Date =>
    new Date(ahora.getFullYear(), ahora.getMonth(), ahora.getDate() + n);
  const primero = SEMANA_EN_DOMINGO.includes(locale) ? 0 : 1;
  const quedan = 7 - ((ahora.getDay() - primero + 7) % 7);
  const [a, b] = alcance === 'hoy' ? [0, 1] : alcance === 'manana' ? [1, 2] : [0, quedan];
  return {
    from: dia(a).toISOString(),
    to: dia(b).toISOString(),
    dias: [claveLocal(dia(a)), claveLocal(dia(b))],
  };
}

/** `AAAA-MM-DD` de un evento de todo el día, que llega con guiones, sin ellos o como instante. */
const diaEscrito = (s: string): string => s.replace(/^(\d{4})-?(\d{2})-?(\d{2}).*$/s, '$1-$2-$3');

/**
 * Si un evento es de esos días. Solo puede sobrar uno de todo el día: Calendar los guarda
 * en UTC, y al este de Greenwich el de ayer pisa las primeras horas de hoy.
 */
export function esDeEsosDias(e: EventoDeHoy, [desde, hasta]: readonly [string, string]): boolean {
  if (!e.allDay) return true;
  const inicio = diaEscrito(e.start);
  const fin = e.end ? diaEscrito(e.end) : '';
  return inicio < hasta && (fin > inicio ? fin > desde : inicio >= desde);
}

/** La agenda cortada por día, para «Esta semana». Lo que empezó antes va en el primero. */
export function agendaPorDias(
  eventos: readonly EventoDeHoy[],
  desde: string,
): { dia: string; eventos: EventoDeHoy[] }[] {
  const dias = new Map<string, EventoDeHoy[]>();
  for (const e of eventos) {
    const suyo = e.allDay ? diaEscrito(e.start) : claveLocal(new Date(e.start));
    const dia = suyo < desde ? desde : suyo;
    dias.set(dia, [...(dias.get(dia) ?? []), e]);
  }
  return [...dias.keys()].sort().map((dia) => ({ dia, eventos: ordenarEventos(dias.get(dia)!) }));
}

/** Cuánto falta para que empiece, redondeado hacia arriba en minutos: «en 12 min». `null`
 *  si ya ha empezado o falta un día o más, que es cuando la hora dice más que la cuenta. */
export function cuentaAtras(
  inicio: string,
  ahora: Date,
): { valor: number; unidad: 'minute' | 'hour' } | null {
  const minutos = Math.ceil((new Date(inicio).getTime() - ahora.getTime()) / 60_000);
  if (!(minutos > 0) || minutos >= 24 * 60) return null;
  if (minutos < 60) return { valor: minutos, unidad: 'minute' };
  return { valor: Math.round(minutos / 60), unidad: 'hour' };
}

/** Todo el día delante; el resto por hora de inicio. No muta la lista. */
export function ordenarEventos(eventos: readonly EventoDeHoy[]): EventoDeHoy[] {
  return [...eventos].sort((a, b) => {
    if (a.allDay !== b.allDay) return a.allDay ? -1 : 1;
    return a.start.localeCompare(b.start);
  });
}

/** Un evento ya terminado a `ahora` se apaga en la lista, pero no desaparece. */
export function haTerminado(e: EventoDeHoy, ahora: Date): boolean {
  if (e.allDay || !e.end) return false;
  const fin = new Date(e.end).getTime();
  return !Number.isNaN(fin) && fin < ahora.getTime();
}

/**
 * Dónde está un evento respecto a `ahora`: ya terminado (`pasado`), en curso
 * (`ahora`) o por empezar (`siguiente`). Uno de todo el día no está «en curso» ni
 * «por venir»: dura el día entero y marcarlo no dice nada, así que es `null`. Sin
 * fin, un evento empezado tampoco es nada (no se sabe si sigue; `haTerminado`
 * tampoco lo da por pasado).
 */
export type EstadoDelEvento = 'pasado' | 'ahora' | 'siguiente';

export function estadoDelEvento(e: EventoDeHoy, ahora: Date): EstadoDelEvento | null {
  if (e.allDay) return null;
  const inicio = new Date(e.start).getTime();
  if (Number.isNaN(inicio)) return null;
  const t = ahora.getTime();
  if (inicio > t) return 'siguiente';
  if (haTerminado(e, ahora)) return 'pasado';
  return e.end ? 'ahora' : null;
}

/**
 * Lo que la tarjeta marca de cada evento de la lista (en su orden): «Ahora» en los
 * que están en curso y «Siguiente» SOLO en el primero que falta por empezar. Los
 * demás por venir, igual que los pasados y los de todo el día, sin marca.
 */
export function marcasDeLaAgenda(
  eventos: readonly EventoDeHoy[],
  ahora: Date,
): ('ahora' | 'siguiente' | null)[] {
  let haySiguiente = false;
  return eventos.map((e) => {
    const estado = estadoDelEvento(e, ahora);
    if (estado === 'ahora') return 'ahora';
    if (estado !== 'siguiente' || haySiguiente) return null;
    haySiguiente = true;
    return 'siguiente';
  });
}

/** Cuántos eventos del día quedan fuera de la tarjeta (el «+N más en Calendar»). */
export function eventosDeMas(total: number | undefined, mostrados: number): number {
  return Math.max((total ?? mostrados) - mostrados, 0);
}

/** Los eventos que caben en la tarjeta «Hoy». Es el `api.MaxEventosHoy` de las nativas. */
export const MAX_EVENTOS = 6;
/** Los que caben en «Esta semana» (`api.MaxEventosSemana`): seis no dan ni para dos días. */
export const MAX_EVENTOS_SEMANA = 20;

/**
 * Lo que el BFF devuelve de la agenda: los primeros `tope` por hora de inicio,
 * cuántos había en total (para el «+N más») y si falta algún calendario (`parcial`).
 * Si no contestó NINGUNO de los calendarios no hay agenda que enseñar: `null`, que
 * la tarjeta pinta como «no disponible» y no como un día vacío.
 */
export function recortarAgenda(
  eventos: readonly EventoDeHoy[],
  fallidos: number,
  calendarios: number,
  tope: number = MAX_EVENTOS,
): { eventos: EventoDeHoy[]; total: number; parcial: boolean } | null {
  if (calendarios > 0 && fallidos >= calendarios) return null;
  const ordenados = [...eventos].sort((a, b) => a.start.localeCompare(b.start));
  return { eventos: ordenados.slice(0, tope), total: eventos.length, parcial: fallidos > 0 };
}

/**
 * La ruta, dentro de Calendar, que abre ESTE evento: la vista de día en su fecha
 * (`?date=<inicio>`, y `all_day=1` si es de todo el día), que es el enlace de evento que
 * Calendar atiende al montarse (`fechaDelEnlace`). Se compone con el inicio de la
 * INSTANCIA y no con `/events/{id}`: ese resuelve el evento maestro, y una repetición de
 * una serie llevaría al día de la primera.
 *
 * Un día completo puede llegar como `20260909` (iCalendar); Calendar lo quiere con
 * guiones, así que se normaliza aquí.
 */
export function rutaDelEvento(e: EventoDeHoy): string {
  const compacto = /^(\d{4})(\d{2})(\d{2})$/.exec(e.start);
  const date = compacto ? `${compacto[1]}-${compacto[2]}-${compacto[3]}` : e.start;
  const qs = new URLSearchParams({ date });
  if (e.allDay) qs.set('all_day', '1');
  return `/?${qs}`;
}
