/**
 * EventModal — crear/editar un evento con el design system Sytue (Modal + Form de
 * @sytue/ui). Guarda via BFF CalDAV (el servidor genera el .ics) en el calendario
 * destino elegido; al editar, cambiar de calendario mueve el evento. Permite
 * borrar eventos existentes. docs/design.md §9.
 */
import type { JSX } from 'preact';
import type { Locale } from '@sytue/i18n';
import { useEffect, useMemo, useState } from 'preact/hooks';
import {
  Badge,
  Button,
  FieldGroup,
  Icon,
  Input,
  Select,
  Textarea,
  Switch,
  Modal,
  useToast,
  describedBy,
  Tag,
} from '@sytue/ui';
import {
  saveEvent,
  deleteEvent,
  bookResource,
  createConference,
  type Calendar,
  type EventInput,
  type Recurrence,
  type RecurrenceScope,
} from '../client/calendarApi.js';
import {
  buildAlarm,
  buildRRule,
  guestPartstats,
  normalizeWeekdays,
  parseGuests,
  parseOrganizer,
  parseReminders,
  posicionesMensuales,
  REMINDER_PRESETS,
  WEEKDAYS,
  WORKWEEK,
  type Weekday,
} from '../lib/ical.js';
import { GUEST_TONE, GuestList, guestStatusLabel } from './GuestList.js';
import {
  applyRecurringEdit,
  applyRecurringDelete,
  permiteSiguientes,
  type RecurTarget,
} from '../lib/recurrence.js';
import { ScopeDialog } from './ScopeDialog.js';
import { AsistenteEvento } from './AsistenteEvento.js';
import type { EventoPropuesto } from '../lib/ai.js';
import { ColorSwatches } from './CalendarModal.js';
import type { GridEvent } from './CalendarGrid.js';
import { solapes } from '../lib/solapes.js';
import { correosDe } from '../lib/invitados.js';
import {
  conNombre,
  DURACIONES_RAPIDAS,
  guardarPlantillas,
  leerPlantillas,
  MAX_PLANTILLAS,
  type Plantilla,
} from '../lib/preferencias.js';
import { etiquetaDuracion, etiquetaIntervalo, etiquetaPosicion } from './repeticion.js';
import { CampoInvitado } from './CampoInvitado.js';
import { ElegirPlantilla, GuardarPlantilla } from './Plantillas.js';
import { FindTimePanel } from './FindTimePanel.js';
import { ResourcePicker, type BookingStatus } from './ResourcePicker.js';
import {
  addDays,
  finExclusivo,
  shiftEnd,
  timeLabel,
  toDatetimeLocal,
  weekdayLongLabels,
  weekdayNarrowLabels,
  withLocalDate,
} from './dates.js';
import {
  browserZone,
  listTimeZones,
  zoneLabel,
  instantFromZonedWallClock,
} from '@sytue/api-clients/zonas';
import type { T } from '../i18n/index.js';

/**
 * 'WEEKDAYS' = «cada día laborable», que se guarda como semanal de lunes a viernes.
 * 'CUSTOM' = la regla que trae el evento y el formulario no sabe editar (`rruleRaw`).
 */
type RepeatFreq = '' | Recurrence['freq'] | 'WEEKDAYS' | 'CUSTOM';
type RepeatEnd = 'never' | 'count' | 'until';

export interface EditingEvent {
  /** href existente (edicion) o null (creacion). */
  href: string | null;
  etag?: string | undefined;
  uid?: string | undefined;
  summary: string;
  start: Date;
  end?: Date | undefined;
  allDay?: boolean | undefined;
  /** Zona horaria IANA del evento (del DTSTART;TZID); por defecto la del navegador. */
  tzid?: string | undefined;
  location?: string | undefined;
  description?: string | undefined;
  recurrence?: Recurrence | undefined;
  /**
   * RRULE tal cual (sin «RRULE:») si el formulario no la sabe editar (BYMONTH, BYSETPOS…):
   * «Repetir» dice «Personalizada» y solo deja conservarla o quitarla.
   */
  rruleRaw?: string | undefined;
  /** Color del evento (hex #RRGGBB); vacio => hereda el del calendario. */
  color?: string | undefined;
  /** URL de la videollamada del evento (RFC 7986 CONFERENCE). */
  conferenceUrl?: string | undefined;
  /** Emails de los invitados existentes (para reabrir el modal). */
  invitees?: string[] | undefined;
  /** Bloques VALARM crudos del evento original (recordatorios + passthrough). */
  alarms?: string[] | undefined;
  /** URL del calendario al que pertenece el evento (edicion). */
  calendarUrl?: string | undefined;
  /** «Mostrar como» guardado (TRANSP); sin él, ocupado. */
  transp?: 'OPAQUE' | 'TRANSPARENT' | undefined;
  /** iCal crudo del maestro (para el recorte por alcance de una serie). */
  ical?: string | undefined;
  /** Solo lectura: el evento viene de una suscripción ICS externa. Se muestra en
   * modo consulta (campos deshabilitados, sin Guardar/Eliminar). */
  readOnly?: boolean | undefined;
}

interface Props {
  t: T;
  locale: Locale;
  open: boolean;
  /** Calendarios del usuario (selector de destino). */
  calendars: Calendar[];
  editing: EditingEvent | null;
  /**
   * Recordatorio que trae un evento NUEVO (minutos antes; null, ninguno), de los
   * ajustes de Calendar. Al editar uno que ya existe manda lo que tenga guardado.
   */
  recordatorioPorDefecto?: number | null | undefined;
  /**
   * Los eventos que la vista ya tiene cargados, para avisar de «Coincide con…». Sin
   * ellos no se avisa (el formulario abierto desde otra pantalla no sabe qué hay).
   */
  ocupados?: readonly GridEvent[] | undefined;
  /** Correo de quien usa la app: lo que ha rechazado no cuenta como choque. */
  miCorreo?: string | undefined;
  /** URL del calendario elegido en Ajustes para los eventos nuevos; sin él, el del servicio. */
  calendarioPorDefecto?: string | undefined;
  /** De quién son las plantillas guardadas en este dispositivo; sin él, no se ofrecen. */
  userId?: string | undefined;
  onClose: () => void;
  onSaved: () => void;
}

export function EventModal({
  t,
  locale,
  open,
  calendars,
  editing,
  recordatorioPorDefecto = null,
  ocupados,
  miCorreo,
  calendarioPorDefecto,
  userId = '',
  onClose,
  onSaved,
}: Props): JSX.Element | null {
  const toast = useToast();
  // Destino por defecto: el calendario del evento (edicion), el elegido en Ajustes o el
  // del servicio. El elegido puede haberse borrado o ser ya de solo lectura.
  const defaultUrl =
    (
      calendars.find((c) => c.url === calendarioPorDefecto) ??
      calendars.find((c) => c.isDefault) ??
      calendars[0]
    )?.url ?? '';
  const [calUrl, setCalUrl] = useState(editing?.calendarUrl ?? defaultUrl);
  const [summary, setSummary] = useState(editing?.summary ?? '');
  const [start, setStart] = useState(() => toDatetimeLocal(editing?.start ?? new Date()));
  const [end, setEnd] = useState(() =>
    toDatetimeLocal(editing?.end ?? editing?.start ?? new Date()),
  );
  const [allDay, setAllDay] = useState(Boolean(editing?.allDay));
  // Zona horaria del evento: por defecto la del navegador (zona de visualización).
  const [tzid, setTzid] = useState(editing?.tzid ?? browserZone());
  const [location, setLocation] = useState(editing?.location ?? '');
  // Videollamada del evento. La sala la crea Rooms y aquí solo se guarda su enlace:
  // el evento no «contiene» la reunión, la referencia (RFC 7986 CONFERENCE).
  const [conferenceUrl, setConferenceUrl] = useState(editing?.conferenceUrl ?? '');
  const [conferenceBusy, setConferenceBusy] = useState(false);
  // UID generado en esta sesión del modal, si hizo falta uno. Lo comparten la reserva
  // de recursos y la videollamada: son dos cosas que se ligan AL MISMO evento.
  const [draftUid, setDraftUid] = useState('');
  const [conferenceError, setConferenceError] = useState(false);
  const [description, setDescription] = useState(editing?.description ?? '');
  const [color, setColor] = useState(editing?.color ?? '');
  const [showAs, setShowAs] = useState<'OPAQUE' | 'TRANSPARENT'>(editing?.transp ?? 'OPAQUE');
  // Panel «buscar hueco» (asistente de programacion): plegado por defecto.
  const [findTimeOpen, setFindTimeOpen] = useState(false);
  const [repeatFreq, setRepeatFreq] = useState<RepeatFreq>(repeatFreqOf(editing));
  const [repeatEnd, setRepeatEnd] = useState<RepeatEnd>(repeatEndOf(editing?.recurrence));
  const [repeatCount, setRepeatCount] = useState(String(editing?.recurrence?.count ?? 4));
  const [repeatUntil, setRepeatUntil] = useState(editing?.recurrence?.until ?? '');
  // Días de una semanal. null = sin tocar: el del inicio, como la regla sin BYDAY.
  const [repeatDays, setRepeatDays] = useState<Weekday[] | null>(repeatDaysOf(editing));
  // «Cada 2 semanas», y la mensual por posición («2TU», «-1»; '', el mismo día del mes).
  const [repeatInterval, setRepeatInterval] = useState(String(editing?.recurrence?.interval ?? 1));
  const [repeatPos, setRepeatPos] = useState(editing?.recurrence?.posicion ?? '');
  const [plantillas, setPlantillas] = useState<Plantilla[]>(() => leerPlantillas(userId));
  const [invitees, setInvitees] = useState<string[]>(editing?.invitees ?? []);
  const [inviteeDraft, setInviteeDraft] = useState('');
  const [inviteeError, setInviteeError] = useState<string | null>(null);
  // Salas y recursos a reservar (patrón resource-calendar): IDs elegidos + su estado
  // confirmado tras guardar (aceptada/rechazada). La disponibilidad en vivo y el anti
  // doble-reserva atómico los resuelve el servicio Go.
  const [resourceIds, setResourceIds] = useState<string[]>([]);
  const [bookingStatus, setBookingStatus] = useState<Record<string, BookingStatus>>({});
  // Recordatorios editables (minutos antes) + VALARM no editables (passthrough).
  const [reminders, setReminders] = useState<number[]>(() =>
    recordatoriosIniciales(editing, recordatorioPorDefecto),
  );
  const [passthroughAlarms, setPassthroughAlarms] = useState<string[]>(
    () => parseReminders((editing?.alarms ?? []).join('\r\n')).passthrough,
  );
  // Alcance pendiente al editar/borrar una serie recurrente (this/following/all).
  const [scopePrompt, setScopePrompt] = useState<{
    op: 'edit' | 'delete';
    edited?: EventInput;
    rule?: Recurrence | undefined;
  } | null>(null);
  // Accion en curso: solo el boton pulsado muestra loading; el resto se
  // deshabilita para un estado ocupado coherente.
  const [busy, setBusy] = useState<false | 'save' | 'delete'>(false);
  const [summaryError, setSummaryError] = useState<string | null>(null);
  /**
   * Vuelca lo que propuso el asistente en el formulario. NO GUARDA: de eso se
   * encarga quien pulsa «Guardar» después de mirarlo.
   *
   * Lo que el asistente no diga NO SE TOCA. Si alguien ya tenía escrito el
   * lugar y la frase no lo menciona, borrarlo sería perder trabajo hecho a mano
   * por no haber sabido leerlo.
   */
  const aplicarPropuesta = (p: EventoPropuesto): void => {
    setSummary(p.titulo ?? summary);
    setSummaryError(null);
    if (p.inicio !== undefined) {
      const nuevoInicio = toDatetimeLocal(new Date(p.inicio));
      // El fin ARRASTRA al inicio conservando la duración, igual que al mover la
      // hora a mano: sin esto, mover el inicio al jueves deja el fin el martes.
      setEnd(
        p.fin !== undefined ? toDatetimeLocal(new Date(p.fin)) : shiftEnd(start, nuevoInicio, end),
      );
      setStart(nuevoInicio);
      setEndError(null);
    } else if (p.fin !== undefined) {
      setEnd(toDatetimeLocal(new Date(p.fin)));
      setEndError(null);
    }
    if (p.lugar !== undefined) setLocation(p.lugar);
    if (p.descripcion !== undefined) setDescription(p.descripcion);
  };

  const [endError, setEndError] = useState<string | null>(null);
  // Lista IANA (nativa) con etiqueta + offset actual; calculada una vez.
  const tzOptions = useMemo(
    () => listTimeZones().map((z) => ({ value: z, label: zoneLabel(z) })),
    [],
  );
  // Instantes reales (tz-correctos) del inicio/fin elegidos: la disponibilidad de
  // recursos y la reserva usan el MISMO instante que persiste el evento.
  const startInstant = useMemo(() => localInstant(start, tzid, allDay), [start, tzid, allDay]);
  // En día completo el campo dice el ÚLTIMO día; la franja real acaba al empezar el
  // siguiente (sin esto, reservar un día suelto pedía una franja vacía).
  const endInstant = useMemo(
    () => localInstant(allDay ? finExclusivo(start, end) : end || start, tzid, allDay),
    [end, start, tzid, allDay],
  );
  // «Coincide con…»: solo con hora y solo si este evento ocupa; uno «disponible» o de
  // día completo no choca con nada, por la misma regla que el free/busy del servicio.
  const choques = useMemo(
    () =>
      allDay || showAs === 'TRANSPARENT' || !ocupados
        ? []
        : solapes(ocupados, startInstant, endInstant, { uid: editing?.uid, correo: miCorreo }),
    [ocupados, startInstant, endInstant, allDay, showAs, editing?.uid, miCorreo],
  );

  // Al (re)abrir, sincroniza el formulario con el evento en edicion.
  useEffect(() => {
    if (!open) return;
    setCalUrl(editing?.calendarUrl ?? '');
    setSummary(editing?.summary ?? '');
    setStart(toDatetimeLocal(editing?.start ?? new Date()));
    setEnd(toDatetimeLocal(editing?.end ?? editing?.start ?? new Date()));
    setAllDay(Boolean(editing?.allDay));
    setTzid(editing?.tzid ?? browserZone());
    setLocation(editing?.location ?? '');
    setConferenceUrl(editing?.conferenceUrl ?? '');
    setConferenceError(false);
    setDescription(editing?.description ?? '');
    setColor(editing?.color ?? '');
    setShowAs(editing?.transp ?? 'OPAQUE');
    setFindTimeOpen(false);
    setRepeatFreq(repeatFreqOf(editing));
    setRepeatEnd(repeatEndOf(editing?.recurrence));
    setRepeatCount(String(editing?.recurrence?.count ?? 4));
    setRepeatUntil(editing?.recurrence?.until ?? '');
    setRepeatDays(repeatDaysOf(editing));
    setRepeatInterval(String(editing?.recurrence?.interval ?? 1));
    setRepeatPos(editing?.recurrence?.posicion ?? '');
    setPlantillas(leerPlantillas(userId));
    setInvitees(editing?.invitees ?? []);
    setInviteeDraft('');
    setInviteeError(null);
    setResourceIds([]);
    setBookingStatus({});
    setSummaryError(null);
    setEndError(null);
    const parsed = parseReminders((editing?.alarms ?? []).join('\r\n'));
    setReminders(recordatoriosIniciales(editing, recordatorioPorDefecto));
    setPassthroughAlarms(parsed.passthrough);
    setScopePrompt(null);
    // El recordatorio por defecto se lee al abrir; cambiarlo con el modal abierto no
    // debe pisar lo que la persona ya ha tocado.
    // oxlint-disable-next-line react-hooks/exhaustive-deps
  }, [open, editing]);

  // Si los calendarios llegan con el modal ya abierto, fija el destino por
  // defecto sin resetear el resto del formulario.
  useEffect(() => {
    if (open && !calUrl && defaultUrl) setCalUrl(defaultUrl);
  }, [open, calUrl, defaultUrl]);

  const isEdit = Boolean(editing?.href);
  // Al editar, la respuesta que ya dio cada invitado y quién organiza: se ven en las
  // píldoras y sobre ellas. Los añadidos ahora no tienen respuesta y no la enseñan.
  const respuestas = useMemo(
    () =>
      new Map(
        (editing?.ical ? parseGuests(editing.ical) : []).map((g) => [
          g.email.toLowerCase(),
          g.status,
        ]),
      ),
    [editing?.ical],
  );
  const organizer = useMemo(
    () => (editing?.ical ? parseOrganizer(editing.ical) : null),
    [editing?.ical],
  );
  // Solo lectura (suscripción ICS): consulta sin edición. Un <fieldset disabled>
  // nativo deshabilita TODOS los controles del formulario de una vez.
  const readOnly = Boolean(editing?.readOnly);

  /**
   * Añade a la lista los correos de `raw`: uno, o una lista pegada entera. Lo que no es
   * un correo se queda en el campo, con el error, para corregirlo en vez de perderlo.
   */
  function addInvitee(raw: string): void {
    const { correos, resto } = correosDe(raw);
    if (correos.length) setInvitees((list) => sinRepetir(list, correos));
    setInviteeDraft(resto);
    setInviteeError(resto ? t('event.guestInvalid') : null);
  }

  function removeInvitee(email: string): void {
    setInvitees((list) => list.filter((e) => e !== email));
  }

  /**
   * Cambiar el inicio ARRASTRA el fin conservando la duración, como Apple Calendar
   * y Google Calendar. Sin esto, mover una reunión de las 10:00 a las 12:00 dejaba
   * el fin en las 11:00 y el evento se guardaba terminando antes de empezar: el
   * `min` del campo no valida un valor que ya estaba escrito, y aquí no hay envío
   * nativo de formulario que lo bloquee.
   */
  function changeStart(next: string): void {
    setEnd(shiftEnd(start, next, end));
    setStart(next);
    if (endError) setEndError(null);
    // «El segundo martes» sigue al evento: movido al jueves 19, es el tercer jueves.
    if (repeatPos) setRepeatPos(mismaPosicion(repeatPos, new Date(next)));
  }

  /** Los botones de duración: el fin, a `minutos` del inicio. */
  function changeDuration(minutos: number): void {
    const d = new Date(start);
    if (Number.isNaN(d.getTime())) return;
    setEnd(toDatetimeLocal(new Date(d.getTime() + minutos * 60_000)));
    setEndError(null);
  }

  /**
   * Rellena el formulario con una plantilla. Como el asistente, lo que la plantilla no
   * dice no se toca, y no guarda nada: la fecha la pone quien la usa.
   */
  function aplicarPlantilla(p: Plantilla): void {
    if (p.titulo) {
      setSummary(p.titulo);
      setSummaryError(null);
    }
    setAllDay(p.todoElDia);
    const inicio = new Date(start);
    if (p.todoElDia) {
      // En día completo el campo «Fin» dice el último día.
      setEnd(toDatetimeLocal(addDays(inicio, Math.max(1, Math.round(p.duracion / 1440)) - 1)));
      setEndError(null);
    } else changeDuration(p.duracion);
    if (p.lugar) setLocation(p.lugar);
    if (p.descripcion) setDescription(p.descripcion);
    if (p.invitados.length) setInvitees((list) => sinRepetir(list, p.invitados));
    if (p.recordatorios.length) setReminders([...p.recordatorios]);
  }

  function guardarLista(lista: Plantilla[]): void {
    setPlantillas(lista);
    guardarPlantillas(userId, lista);
  }

  /** «Guardar como plantilla»: lo que hay escrito ahora mismo, sin fecha ni repetición. */
  function guardarPlantilla(nombre: string): boolean {
    const minutos = (new Date(end).getTime() - new Date(start).getTime()) / 60_000;
    const lista = conNombre(
      plantillas,
      {
        nombre,
        titulo: summary.trim(),
        duracion: allDay
          ? (Math.max(0, Math.round(minutos / 1440)) + 1) * 1440
          : Math.max(0, Math.round(minutos) || 0),
        todoElDia: allDay,
        lugar: location,
        descripcion: description,
        invitados: sinRepetir(invitees, correosDe(inviteeDraft).correos),
        recordatorios: [...reminders],
      },
      MAX_PLANTILLAS,
    );
    const cabe = lista.some((p) => p.nombre === nombre);
    if (cabe) guardarLista(lista);
    toast.notify(
      cabe
        ? { tone: 'success', title: t('templates.saved', { name: nombre }) }
        : { tone: 'warning', title: t('sets.full') },
    );
    return cabe;
  }

  function addReminder(): void {
    setReminders((list) => [...list, 10]);
  }
  function setReminderAt(i: number, minutes: number): void {
    setReminders((list) => list.map((m, j) => (j === i ? minutes : m)));
  }
  function removeReminderAt(i: number): void {
    setReminders((list) => list.filter((_, j) => j !== i));
  }

  /**
   * UID estable del evento: el de edición, el ya generado en esta sesión, o uno nuevo.
   * Que sea el mismo para todo lo que se ligue al evento es la condición de que la
   * videollamada y la reserva de recursos apunten al evento que se acaba guardando.
   */
  function ensureUid(): string {
    if (editing?.uid) return editing.uid;
    if (draftUid) return draftUid;
    const nuevo = `${crypto.randomUUID()}@calendar.sytue.eu`;
    setDraftUid(nuevo);
    return nuevo;
  }

  /**
   * Añade la videollamada. El UID tiene que ser el MISMO que se enviará al guardar,
   * porque es lo que liga la sala al evento: si aquí se generase uno y al guardar otro,
   * cada reapertura crearía una sala distinta y el enlace repartido dejaría de servir.
   */
  async function handleAddConference(): Promise<void> {
    if (conferenceBusy) return;
    setConferenceBusy(true);
    setConferenceError(false);
    try {
      const uid = ensureUid();
      const { url } = await createConference(
        uid,
        summary.trim() || t('event.conferenceDefaultSummary'),
      );
      setConferenceUrl(url);
    } catch {
      setConferenceError(true);
    } finally {
      setConferenceBusy(false);
    }
  }

  async function handleSave(): Promise<void> {
    if (!calUrl) {
      toast.notify({ tone: 'danger', title: t('toast.selectCalendar') });
      return;
    }
    // Validacion inline (no toast): error junto al campo, docs/design.md §5.3.
    if (!summary.trim()) {
      setSummaryError(t('event.titleRequired'));
      document.getElementById('ev-summary')?.focus();
      return;
    }
    // Fin anterior al inicio: el `min` del campo marca el valor como inválido pero
    // no impide guardarlo (esto no es un envío nativo), y el evento acababa en el
    // calendario con duración negativa, invisible en la rejilla.
    // En día completo cuentan las fechas: la hora que arrastran los campos no se ve.
    const finAntes = allDay
      ? end !== '' && end.slice(0, 10) < start.slice(0, 10)
      : Date.parse(end) < Date.parse(start);
    if (finAntes) {
      setEndError(t('event.endBeforeStart'));
      document.getElementById('ev-end')?.focus();
      return;
    }
    // Consume lo tecleado y no confirmado; aborta si algo no es un correo.
    const draft = correosDe(inviteeDraft);
    if (draft.resto) {
      setInviteeError(t('event.guestInvalid'));
      document.getElementById('ev-invitee')?.focus();
      return;
    }
    const finalInvitees = sinRepetir(invitees, draft.correos);
    const custom = repeatFreq === 'CUSTOM';
    const recurrence = buildRecurrence(
      repeatFreq,
      repeatEnd,
      repeatCount,
      repeatUntil,
      repeatDays,
      weekdayOf(start),
      repeatInterval,
      repeatPos,
    );
    const rruleRaw = custom ? editing?.rruleRaw : undefined;
    // Sin tocar «Repetir», el BFF conserva la RRULE guardada byte a byte (rehacerla
    // desde el formulario normaliza el UNTIL y quita lo que no entiende, como WKST).
    const recurrenceUnchanged =
      isEdit &&
      (custom ||
        (!editing?.rruleRaw && sameRecurrence(recurrence, editing?.recurrence, weekdayOf(start))));
    const repeticion: Pick<EventInput, 'recurrence' | 'rruleRaw' | 'recurrenceUnchanged'> = {
      ...(recurrence ? { recurrence } : {}),
      ...(rruleRaw ? { rruleRaw } : {}),
      ...(recurrenceUnchanged ? { recurrenceUnchanged } : {}),
    };
    // Las respuestas que ya dieron los invitados viajan con el evento: guardar no las
    // devuelve a «sin responder».
    const partstats = guestPartstats(editing?.ical);
    // VALARM = recordatorios editados (minutos antes) + los no editables preservados.
    const alarms = [...reminders.map((m) => buildAlarm(m, summary.trim())), ...passthroughAlarms];
    // El campo «Fin» de un día completo es el último día; el DTEND es exclusivo (RFC 5545
    // §3.6.1): «8 → 10 nov» guarda DTEND=20261111 y un día suelto, el día siguiente.
    const finGuardado = allDay ? finExclusivo(start, end) : end;

    // Editar una INSTANCIA de serie recurrente: preguntar el alcance y aplicar el
    // split (this/following/all) en vez del PUT directo, para no corromper la serie.
    if (isEdit && (editing?.recurrence || editing?.rruleRaw)) {
      const edited: EventInput = {
        summary: summary.trim(),
        start,
        allDay,
        ...(allDay ? {} : { tzid }),
        ...(finGuardado ? { end: finGuardado } : {}),
        ...(location ? { location } : {}),
        ...(description ? { description } : {}),
        ...(color ? { color } : {}),
        ...(conferenceUrl ? { conferenceUrl } : {}),
        transp: showAs,
        ...(finalInvitees.length ? { attendees: finalInvitees, partstats } : {}),
        ...(alarms.length ? { alarms } : {}),
        ...(rruleRaw ? { rruleRaw } : {}),
        ...(recurrenceUnchanged ? { recurrenceUnchanged } : {}),
      };
      setScopePrompt({ op: 'edit', edited, rule: recurrence });
      return;
    }

    setBusy('save');
    // UID del evento: al reservar recursos hace falta uno estable que enlace evento↔
    // reserva. En edición ya existe; en creación con recursos se genera aquí y se
    // envía en el .ics para que ambos compartan identidad.
    const bookingUid =
      editing?.uid ??
      (resourceIds.length > 0 || conferenceUrl || draftUid ? ensureUid() : undefined);
    const eventInput: EventInput = {
      summary: summary.trim(),
      start,
      allDay,
      ...(allDay ? {} : { tzid }),
      ...(bookingUid ? { uid: bookingUid } : {}),
      ...(finGuardado ? { end: finGuardado } : {}),
      ...(location ? { location } : {}),
      ...(description ? { description } : {}),
      ...(color ? { color } : {}),
      ...(conferenceUrl ? { conferenceUrl } : {}),
      transp: showAs,
      ...repeticion,
      ...(finalInvitees.length ? { attendees: finalInvitees, partstats } : {}),
      ...(alarms.length ? { alarms } : {}),
    };
    // Mover de calendario = crear en el destino (mismo UID) y borrar el original.
    // Primero se crea: si el borrado falla queda un duplicado, nunca se pierde.
    const moveFrom =
      editing?.href && editing.calendarUrl && calUrl !== editing.calendarUrl ? editing.href : null;
    try {
      if (moveFrom) {
        await saveEvent({ calendarUrl: calUrl, eventInput });
        await deleteEvent(moveFrom);
      } else {
        await saveEvent({
          calendarUrl: calUrl,
          eventInput,
          ...(editing?.href ? { href: editing.href } : {}),
          ...(editing?.etag ? { etag: editing.etag } : {}),
        });
      }
      const bookingToast = await bookSelectedResources(bookingUid, recurrence, rruleRaw);
      toast.notify(
        bookingToast ?? {
          tone: 'success',
          title: t(isEdit ? 'toast.eventUpdated' : 'toast.eventCreated'),
        },
      );
      onSaved();
      onClose();
    } catch {
      toast.notify({ tone: 'danger', title: t('cal.error.saveEvent') });
    } finally {
      setBusy(false);
    }
  }

  /**
   * Reserva los recursos elegidos para el evento recién guardado (por su UID). El
   * servicio Go comprueba la disponibilidad de forma ATÓMICA y responde aceptada/
   * rechazada; devuelve un toast de resumen si algo quedó ocupado, o null (éxito).
   */
  async function bookSelectedResources(
    uid: string | undefined,
    recurrence: Recurrence | undefined,
    rruleRaw?: string,
  ): Promise<{ tone: 'success' | 'warning'; title: string } | null> {
    if (!uid || resourceIds.length === 0) return null;
    const rrule = recurrence ? buildRRule(recurrence).replace(/^RRULE:/, '') : rruleRaw;
    const statuses: Record<string, BookingStatus> = {};
    await Promise.all(
      resourceIds.map(async (id) => {
        try {
          const { status } = await bookResource(id, {
            uid,
            summary: summary.trim(),
            start: startInstant.toISOString(),
            end: endInstant.toISOString(),
            ...(allDay ? { all_day: true } : { tzid }),
            ...(rrule ? { rrule } : {}),
          });
          statuses[id] = status;
        } catch {
          statuses[id] = 'declined'; // conservador: sin confirmación, no dar por reservada
        }
      }),
    );
    setBookingStatus(statuses);
    const booked = resourceIds.filter((id) => statuses[id] === 'accepted').length;
    const busy = resourceIds.filter((id) => statuses[id] === 'declined').length;
    // Plantillas completas del catálogo, anidadas: la forma plural de «reservado»
    // y el orden de la frase no son los mismos en las cinco lenguas.
    const bookedLabel = t('booking.booked', { count: booked });
    if (busy > 0) {
      return {
        tone: 'warning',
        title: t('booking.savedBusy', {
          booked: bookedLabel,
          busy: t('booking.busy', { count: busy }),
        }),
      };
    }
    return { tone: 'success', title: t('booking.saved', { booked: bookedLabel }) };
  }

  async function handleDelete(): Promise<void> {
    if (!editing?.href) return;
    // Serie recurrente: preguntar el alcance del borrado (this/following/all).
    if (editing.recurrence || editing.rruleRaw) {
      setScopePrompt({ op: 'delete' });
      return;
    }
    setBusy('delete');
    try {
      await deleteEvent(editing.href);
      toast.notify({ tone: 'success', title: t('toast.eventDeleted') });
      onSaved();
      onClose();
    } catch {
      toast.notify({ tone: 'danger', title: t('cal.error.deleteEvent') });
    } finally {
      setBusy(false);
    }
  }

  /** Ejecuta la edición/borrado por alcance elegido en el ScopeDialog. */
  async function performScoped(scope: RecurrenceScope): Promise<void> {
    const prompt = scopePrompt;
    if (!prompt || !editing?.href) return;
    const cal = calendars.find((c) => c.url === editing.calendarUrl);
    const target: RecurTarget = {
      calendarId: cal?.id ?? '',
      calendarUrl: editing.calendarUrl ?? '',
      uid: editing.uid ?? '',
      href: editing.href,
      etag: editing.etag,
      masterIcal: editing.ical ?? '',
      recurrenceId: editing.start,
      allDay: Boolean(editing.allDay),
    };
    setBusy(prompt.op === 'delete' ? 'delete' : 'save');
    try {
      if (prompt.op === 'delete') await applyRecurringDelete(target, scope);
      else await applyRecurringEdit(target, scope, prompt.edited!, prompt.rule);
      toast.notify({
        tone: 'success',
        title: prompt.op === 'delete' ? t('toast.eventDeleted') : t('toast.eventUpdated'),
      });
      onSaved();
      onClose();
    } catch {
      toast.notify({
        tone: 'danger',
        title: prompt.op === 'delete' ? t('toast.eventDeleteFailed') : t('toast.eventSaveFailed'),
      });
    } finally {
      setBusy(false);
      setScopePrompt(null);
    }
  }

  return (
    <>
      <Modal
        open={open}
        onClose={onClose}
        title={
          readOnly ? t('event.viewTitle') : isEdit ? t('event.editTitle') : t('event.newTitle')
        }
        size="md"
        footer={
          readOnly ? (
            <Button variant="secondary" onClick={onClose}>
              {t('common.close')}
            </Button>
          ) : (
            <>
              {/* «Eliminar» a la izquierda en escritorio (`md:mr-auto`); en el teléfono,
                  sola arriba y la pareja Cancelar | Guardar debajo (el pie del Modal). */}
              {isEdit ? (
                <Button
                  variant="danger"
                  class="md:mr-auto"
                  onClick={() => void handleDelete()}
                  loading={busy === 'delete'}
                  disabled={busy !== false}
                >
                  {t('common.delete')}
                </Button>
              ) : null}
              <Button variant="secondary" onClick={onClose} disabled={busy !== false}>
                {t('common.cancel')}
              </Button>
              <Button
                variant="primary"
                onClick={() => void handleSave()}
                loading={busy === 'save'}
                disabled={busy !== false}
              >
                {t('common.save')}
              </Button>
            </>
          )
        }
      >
        {readOnly ? <p class="text-text-muted mb-3 text-sm">{t('event.readOnlyNotice')}</p> : null}
        {/* fieldset disabled: deshabilita nativamente todos los controles en modo consulta. */}
        <fieldset disabled={readOnly} class="m-0 flex min-w-0 flex-col gap-4 border-0 p-0">
          {/* El asistente va ARRIBA DEL TODO porque es el atajo al formulario
              entero, no un campo más: se escribe la frase, se rellenan cinco
              campos y se revisa hacia abajo. En consulta no hay nada que
              rellenar y no se pinta. */}
          {readOnly ? null : <AsistenteEvento t={t} onPropuesta={aplicarPropuesta} />}
          {!isEdit && plantillas.length > 0 ? (
            <ElegirPlantilla
              t={t}
              plantillas={plantillas}
              onAplicar={aplicarPlantilla}
              onQuitar={(p) => {
                guardarLista(plantillas.filter((x) => x.nombre !== p.nombre));
                toast.notify({
                  tone: 'success',
                  title: t('templates.removed', { name: p.nombre }),
                });
              }}
            />
          ) : null}
          <FieldGroup
            label={t('event.title')}
            htmlFor="ev-summary"
            required
            {...(summaryError ? { error: summaryError } : {})}
          >
            <Input
              id="ev-summary"
              value={summary}
              placeholder={t('event.titlePlaceholder')}
              invalid={Boolean(summaryError)}
              aria-describedby={describedBy('ev-summary', undefined, summaryError ?? undefined)}
              onInput={(e) => {
                setSummary(e.currentTarget.value);
                if (summaryError) setSummaryError(null);
              }}
            />
          </FieldGroup>
          <FieldGroup label={t('event.calendar')} htmlFor="ev-calendar">
            <Select
              id="ev-calendar"
              value={calUrl}
              onChange={(e) => setCalUrl(e.currentTarget.value)}
            >
              {calendars.map((c) => (
                <option key={c.url} value={c.url}>
                  {c.displayName}
                </option>
              ))}
            </Select>
          </FieldGroup>
          <div class="border-border bg-bg-subtle rounded-md border px-3 py-2">
            <Switch
              checked={allDay}
              onChange={() => setAllDay((v) => !v)}
              label={t('event.allDay')}
            />
          </div>
          <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
            <FieldGroup label={t('event.start')} htmlFor="ev-start">
              <Input
                id="ev-start"
                type={allDay ? 'date' : 'datetime-local'}
                value={allDay ? start.slice(0, 10) : start}
                onInput={(e) =>
                  changeStart(
                    allDay ? withLocalDate(start, e.currentTarget.value) : e.currentTarget.value,
                  )
                }
              />
            </FieldGroup>
            <FieldGroup
              label={t('event.end')}
              htmlFor="ev-end"
              {...(endError ? { error: endError } : {})}
            >
              <Input
                id="ev-end"
                type={allDay ? 'date' : 'datetime-local'}
                value={allDay ? end.slice(0, 10) : end}
                // Restricción nativa: el selector no ofrece un fin anterior al inicio.
                min={allDay ? start.slice(0, 10) : start}
                invalid={Boolean(endError)}
                aria-describedby={describedBy('ev-end', undefined, endError ?? undefined)}
                onInput={(e) => {
                  setEnd(
                    allDay ? withLocalDate(end, e.currentTarget.value) : e.currentTarget.value,
                  );
                  if (endError) setEndError(null);
                }}
              />
            </FieldGroup>
          </div>
          {/* La duración de un toque: lo normal es saber cuánto dura, no a qué hora acaba. */}
          {!allDay ? (
            <div
              role="group"
              aria-label={t('event.duration')}
              class="-mt-2 flex flex-wrap items-center gap-1"
            >
              <span aria-hidden="true" class="sytue-meta mr-1">
                {t('event.duration')}
              </span>
              {DURACIONES_RAPIDAS.map((m) => {
                const puesta = Date.parse(end) - Date.parse(start) === m * 60_000;
                return (
                  <Button
                    key={m}
                    size="xs"
                    variant={puesta ? 'primary' : 'secondary'}
                    aria-pressed={puesta}
                    class="tabular-nums pointer-coarse:min-w-[max(44px,2.75rem)]"
                    onClick={() => changeDuration(m)}
                  >
                    {etiquetaDuracion(t, m)}
                  </Button>
                );
              })}
            </div>
          ) : null}
          {/* «Coincide con…»: un aviso, no un veto. Debajo de las horas, que es lo que
              se toca para arreglarlo; `status` para que el lector lo diga al cambiar. */}
          {choques.length > 0 ? (
            <p role="status" class="text-warning-text flex items-start gap-1.5 text-sm">
              <Icon name="warning" size={16} class="mt-0.5 shrink-0" />
              <span>
                {choques.length === 1
                  ? t('event.overlaps', {
                      title: choques[0]!.evento.summary || t('event.untitled'),
                      time: `${timeLabel(locale, choques[0]!.inicio)}–${timeLabel(locale, choques[0]!.fin)}`,
                    })
                  : t('event.overlapsMore', {
                      title: choques[0]!.evento.summary || t('event.untitled'),
                      time: `${timeLabel(locale, choques[0]!.inicio)}–${timeLabel(locale, choques[0]!.fin)}`,
                      count: choques.length - 1,
                    })}
              </span>
            </p>
          ) : null}
          {/* Zona horaria del evento: solo con hora (los de día completo son flotantes). */}
          {!allDay ? (
            <FieldGroup label={t('event.timeZone')} htmlFor="ev-tz">
              <Select id="ev-tz" value={tzid} onChange={(e) => setTzid(e.currentTarget.value)}>
                {tzOptions.map((o) => (
                  <option key={o.value} value={o.value}>
                    {o.label}
                  </option>
                ))}
              </Select>
            </FieldGroup>
          ) : null}
          {/* «Mostrar como»: lo que ven los demás al buscar hueco contigo. Un evento
              «disponible» sigue en tu agenda pero no te ocupa la hora. */}
          <FieldGroup label={t('event.showAs')} htmlFor="ev-show-as" help={t('event.showAsHint')}>
            <Select
              id="ev-show-as"
              value={showAs}
              onChange={(e) =>
                setShowAs(e.currentTarget.value === 'TRANSPARENT' ? 'TRANSPARENT' : 'OPAQUE')
              }
            >
              <option value="OPAQUE">{t('event.showAsBusy')}</option>
              <option value="TRANSPARENT">{t('event.showAsFree')}</option>
            </Select>
          </FieldGroup>
          {/* Buscar hueco (asistente de programacion): huecos libres comunes en la
              franja laboral; al elegir uno, fija el inicio/fin del evento. */}
          {!allDay ? (
            <div class="flex flex-col gap-2">
              {/* Discreto y a la izquierda, bajo las horas: es una ayuda para
                  elegirlas, no una acción del evento; como caja de ancho completo
                  parecía otro campo del formulario. */}
              <Button
                type="button"
                variant="ghost"
                size="sm"
                class="self-start"
                aria-expanded={findTimeOpen}
                leadingIcon={<Icon name="search" size={16} />}
                onClick={() => setFindTimeOpen((v) => !v)}
              >
                {findTimeOpen ? t('event.findTimeHide') : t('event.findTimeShow')}
              </Button>
              {findTimeOpen ? (
                <FindTimePanel
                  t={t}
                  locale={locale}
                  anchorStart={new Date(start)}
                  durationMin={durationMinutesOf(start, end)}
                  tzid={tzid}
                  onPick={(s, e) => {
                    setStart(toDatetimeLocal(s));
                    setEnd(toDatetimeLocal(e));
                    setFindTimeOpen(false);
                  }}
                />
              ) : null}
            </div>
          ) : null}
          <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
            <FieldGroup label={t('event.repeat')} htmlFor="ev-repeat">
              <Select
                id="ev-repeat"
                value={repeatFreq}
                onChange={(e) => setRepeatFreq(e.currentTarget.value as RepeatFreq)}
              >
                <option value="">{t('event.repeatNever')}</option>
                {editing?.rruleRaw ? (
                  // Una regla que el formulario no sabe editar: se conserva o se quita,
                  // nunca se reescribe a medias.
                  <option value="CUSTOM">{t('event.repeatCustom')}</option>
                ) : (
                  <>
                    <option value="DAILY">{t('event.repeatDaily')}</option>
                    <option value="WEEKLY">{t('event.repeatWeekly')}</option>
                    <option value="MONTHLY">{t('event.repeatMonthly')}</option>
                    <option value="YEARLY">{t('event.repeatYearly')}</option>
                    <option value="WEEKDAYS">{t('event.repeatWeekdays')}</option>
                  </>
                )}
              </Select>
            </FieldGroup>
            {repeatFreq && repeatFreq !== 'CUSTOM' ? (
              <FieldGroup label={t('event.repeatEnds')} htmlFor="ev-repeat-end">
                <Select
                  id="ev-repeat-end"
                  value={repeatEnd}
                  onChange={(e) => setRepeatEnd(e.currentTarget.value as RepeatEnd)}
                >
                  <option value="never">{t('event.repeatEndNever')}</option>
                  <option value="count">{t('event.repeatEndCount')}</option>
                  <option value="until">{t('event.repeatEndUntil')}</option>
                </Select>
              </FieldGroup>
            ) : null}
          </div>
          {repeatFreq && repeatFreq !== 'CUSTOM' && repeatFreq !== 'WEEKDAYS' ? (
            <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
              {/* La frase entera, debajo y en vivo: «Cada 2 semanas» no se confunde con
                  «2 veces por semana». */}
              <FieldGroup
                label={t('event.repeatInterval')}
                htmlFor="ev-repeat-interval"
                help={etiquetaIntervalo(t, repeatFreq, intervaloDe(repeatInterval))}
              >
                <Input
                  id="ev-repeat-interval"
                  type="number"
                  min={1}
                  max={99}
                  value={repeatInterval}
                  aria-describedby={describedBy('ev-repeat-interval', 'help', undefined)}
                  onInput={(e) => setRepeatInterval(e.currentTarget.value)}
                />
              </FieldGroup>
              {repeatFreq === 'MONTHLY' ? (
                <FieldGroup label={t('event.repeatOn')} htmlFor="ev-repeat-pos">
                  <Select
                    id="ev-repeat-pos"
                    value={repeatPos}
                    onChange={(e) => setRepeatPos(e.currentTarget.value)}
                  >
                    {opcionesMensuales(start, repeatPos).map((pos) => (
                      <option key={pos} value={pos}>
                        {etiquetaPosicion(t, locale, pos, new Date(start).getDate() || 1)}
                      </option>
                    ))}
                  </Select>
                </FieldGroup>
              ) : null}
            </div>
          ) : null}
          {repeatFreq === 'WEEKLY' ? (
            <WeekdayPicker
              t={t}
              locale={locale}
              selected={repeatDays ?? [weekdayOf(start)]}
              onChange={setRepeatDays}
            />
          ) : null}
          {repeatFreq && repeatFreq !== 'CUSTOM' && repeatEnd === 'count' ? (
            <FieldGroup label={t('event.repeatCount')} htmlFor="ev-repeat-count">
              <Input
                id="ev-repeat-count"
                type="number"
                min={1}
                value={repeatCount}
                onInput={(e) => setRepeatCount(e.currentTarget.value)}
              />
            </FieldGroup>
          ) : null}
          {repeatFreq && repeatFreq !== 'CUSTOM' && repeatEnd === 'until' ? (
            <FieldGroup label={t('event.repeatUntil')} htmlFor="ev-repeat-until">
              <Input
                id="ev-repeat-until"
                type="date"
                min={start.slice(0, 10)}
                value={repeatUntil}
                onInput={(e) => setRepeatUntil(e.currentTarget.value)}
              />
            </FieldGroup>
          ) : null}
          <FieldGroup label={t('event.location')} htmlFor="ev-location">
            <Input
              id="ev-location"
              value={location}
              placeholder={t('event.locationPlaceholder')}
              onInput={(e) => setLocation(e.currentTarget.value)}
            />
          </FieldGroup>
          {/* Videollamada: una sala de Sytue Rooms ligada a ESTE evento. Se guarda en la
              propiedad CONFERENCE (RFC 7986), que es la que hace que Apple Calendar y
              Outlook pinten «Unirse» al sincronizar por CalDAV — en LOCATION la URL
              sería solo texto. Un clic, sin formularios ni elegir proveedor. */}
          <div class="flex flex-col gap-1.5">
            <span class="text-text text-sm font-semibold">{t('event.conference')}</span>
            {conferenceUrl ? (
              <div class="border-border-subtle flex items-center justify-between gap-2 rounded-md border px-3 py-2">
                <a
                  href={conferenceUrl}
                  target="_blank"
                  rel="noreferrer"
                  class="text-primary-text min-w-0 flex-1 truncate text-sm underline underline-offset-2"
                >
                  {conferenceUrl}
                </a>
                <Button
                  size="sm"
                  variant="ghost"
                  onClick={() => setConferenceUrl('')}
                  aria-label={t('event.conferenceRemoveAria')}
                >
                  {t('common.remove')}
                </Button>
              </div>
            ) : (
              <div class="flex flex-col gap-1">
                <div>
                  <Button
                    size="sm"
                    variant="secondary"
                    onClick={() => void handleAddConference()}
                    disabled={conferenceBusy}
                  >
                    {conferenceBusy ? t('event.conferenceCreating') : t('event.conferenceAdd')}
                  </Button>
                </div>
                <span class="sytue-meta">{t('event.conferenceHint')}</span>
                {conferenceError ? (
                  <span role="alert" class="text-danger-text text-xs">
                    {t('event.conferenceError')}
                  </span>
                ) : null}
              </div>
            )}
          </div>
          <ResourcePicker
            t={t}
            titulo={t('event.resources')}
            start={startInstant}
            end={endInstant}
            selected={resourceIds}
            onChange={setResourceIds}
            status={bookingStatus}
          />
          <div class="flex flex-col gap-1.5">
            <span id="ev-color-label" class="text-text text-sm font-semibold">
              {t('common.colour')}
            </span>
            <ColorSwatches
              t={t}
              value={color}
              onChange={setColor}
              allowNone
              labelledBy="ev-color-label"
            />
          </div>
          <FieldGroup
            label={t('event.guests')}
            htmlFor="ev-invitee"
            {...(inviteeError ? { error: inviteeError } : {})}
          >
            {organizer && invitees.length > 0 ? (
              <div class="mb-2">
                <GuestList t={t} organizer={organizer} guests={[]} large />
              </div>
            ) : null}
            {invitees.length > 0 ? (
              <ul class="mb-2 flex flex-wrap gap-1.5" aria-label={t('event.guestsAdded')}>
                {invitees.map((email) => {
                  const respuesta = respuestas.get(email.toLowerCase());
                  return (
                    <li key={email} class="flex max-w-full min-w-0">
                      <Tag
                        maxWidth="max-w-[16rem]"
                        trailing={
                          respuesta ? (
                            <Badge tone={GUEST_TONE[respuesta]}>
                              {guestStatusLabel(t, respuesta)}
                            </Badge>
                          ) : undefined
                        }
                        onRemove={() => removeInvitee(email)}
                        removeLabel={t('event.guestRemove', { email })}
                      >
                        {email}
                      </Tag>
                    </li>
                  );
                })}
              </ul>
            ) : null}
            <CampoInvitado
              t={t}
              id="ev-invitee"
              value={inviteeDraft}
              yaEstan={invitees}
              invalid={Boolean(inviteeError)}
              describedby={describedBy('ev-invitee', undefined, inviteeError ?? undefined)}
              onValue={(v) => {
                setInviteeDraft(v);
                if (inviteeError) setInviteeError(null);
              }}
              onAnadir={addInvitee}
            />
          </FieldGroup>
          <FieldGroup label={t('event.description')} htmlFor="ev-description">
            <Textarea
              id="ev-description"
              rows={4}
              value={description}
              placeholder={t('event.descriptionPlaceholder')}
              onInput={(e) => setDescription(e.currentTarget.value)}
            />
          </FieldGroup>
          <FieldGroup label={t('event.reminders')} htmlFor="ev-reminder-add">
            {reminders.length > 0 ? (
              <ul class="mb-2 flex flex-col gap-2" aria-label={t('event.remindersList')}>
                {reminders.map((minutes, i) => (
                  <li key={i} class="flex items-center gap-2">
                    <ReminderRow
                      t={t}
                      minutes={minutes}
                      index={i}
                      onChange={(m) => setReminderAt(i, m)}
                      onRemove={() => removeReminderAt(i)}
                    />
                  </li>
                ))}
              </ul>
            ) : (
              <p class="text-text-subtle mb-2 text-sm">{t('event.remindersNone')}</p>
            )}
            <Button
              id="ev-reminder-add"
              type="button"
              variant="secondary"
              size="sm"
              leadingIcon={<Icon name="plus" size={16} />}
              onClick={addReminder}
            >
              {t('event.reminderAdd')}
            </Button>
          </FieldGroup>
          {userId && !readOnly ? (
            <GuardarPlantilla t={t} sugerido={summary.trim()} onGuardar={guardarPlantilla} />
          ) : null}
        </fieldset>
      </Modal>
      <ScopeDialog
        t={t}
        open={scopePrompt !== null}
        op={scopePrompt?.op ?? 'edit'}
        conSiguientes={
          scopePrompt?.op !== 'edit' || permiteSiguientes(scopePrompt.edited?.rruleRaw)
        }
        busy={busy !== false}
        onConfirm={(scope) => void performScoped(scope)}
        onClose={() => setScopePrompt(null)}
      />
    </>
  );
}

const UNIT_FACTOR = { minutes: 1, hours: 60, days: 1440 } as const;
type ReminderUnit = keyof typeof UNIT_FACTOR;

/** ¿`m` minutos coincide con un preset (para mostrar el selector, no el editor)? */
function isPreset(m: number): boolean {
  return REMINDER_PRESETS.includes(m);
}

/**
 * Los recordatorios con los que se abre el formulario: los del evento si los tiene y,
 * si es NUEVO y no trae ninguno, el de los ajustes. Un duplicado también es nuevo
 * (href null) pero ya trae sus alarmas: esas mandan.
 */
export function recordatoriosIniciales(
  editing: EditingEvent | null,
  porDefecto: number | null,
): number[] {
  if (editing && !editing.href && !editing.alarms?.length && porDefecto !== null) {
    return [porDefecto];
  }
  return parseReminders((editing?.alarms ?? []).join('\r\n')).minutes;
}

export function reminderLabel(t: T, minutes: number): string {
  if (minutes === 0) return t('reminder.atTime');
  if (minutes % 10080 === 0) return t('reminder.weeks', { count: minutes / 10080 });
  if (minutes % 1440 === 0) return t('reminder.days', { count: minutes / 1440 });
  if (minutes % 60 === 0) return t('reminder.hours', { count: minutes / 60 });
  return t('reminder.minutes', { count: minutes });
}

/** Descompone minutos en {cantidad, unidad} para el editor personalizado. */
function decompose(m: number): { value: number; unit: ReminderUnit } {
  if (m > 0 && m % 1440 === 0) return { value: m / 1440, unit: 'days' };
  if (m > 0 && m % 60 === 0) return { value: m / 60, unit: 'hours' };
  return { value: m, unit: 'minutes' };
}

/**
 * Fila de un recordatorio: preset o personalizado (cantidad + unidad) + quitar.
 *
 * Cada control va en su `<div>` con las clases de la fila: `Select` pone su `class` en
 * el `<select>` y no en el envoltorio que participa en el flex, y `Input` suma `w-full`
 * (que gana a `w-20`). Con las clases puestas en el control, el personalizado aplastaba
 * el selector a 44 px y sacaba del diálogo la unidad y el aspa de quitar.
 *
 * En el teléfono, el personalizado parte en dos líneas: el selector entero arriba y
 * cantidad, unidad y quitar debajo. En una sola le quedaban 4 px a «Personalizado».
 */
function ReminderRow({
  t,
  minutes,
  index,
  onChange,
  onRemove,
}: {
  t: T;
  minutes: number;
  index: number;
  onChange: (m: number) => void;
  onRemove: () => void;
}): JSX.Element {
  const preset = isPreset(minutes);
  const { value, unit } = decompose(minutes);
  return (
    <div class="flex flex-1 flex-wrap items-center gap-2">
      <div class={preset ? 'min-w-0 flex-1' : 'min-w-0 flex-1 max-md:basis-full'}>
        <Select
          aria-label={t('event.reminderSelect', { index: index + 1 })}
          value={preset ? String(minutes) : 'custom'}
          onChange={(e) => {
            const v = e.currentTarget.value;
            onChange(v === 'custom' ? (preset ? 45 : minutes) : Number(v));
          }}
        >
          {REMINDER_PRESETS.map((presetMinutes) => (
            <option key={presetMinutes} value={String(presetMinutes)}>
              {reminderLabel(t, presetMinutes)}
            </option>
          ))}
          <option value="custom">{t('event.reminderCustom')}</option>
        </Select>
      </div>
      {!preset ? (
        <>
          <div class="w-20 shrink-0">
            <Input
              type="number"
              min={0}
              aria-label={t('event.reminderAmount', { index: index + 1 })}
              value={String(value)}
              onInput={(e) =>
                onChange(Math.max(0, Number(e.currentTarget.value) || 0) * UNIT_FACTOR[unit])
              }
            />
          </div>
          <div class="shrink-0 max-md:min-w-0 max-md:flex-1">
            <Select
              aria-label={t('event.reminderUnit', { index: index + 1 })}
              value={unit}
              onChange={(e) => onChange(value * UNIT_FACTOR[e.currentTarget.value as ReminderUnit])}
            >
              <option value="minutes">{t('event.unitMinutes')}</option>
              <option value="hours">{t('event.unitHours')}</option>
              <option value="days">{t('event.unitDays')}</option>
            </Select>
          </div>
        </>
      ) : null}
      <button
        type="button"
        aria-label={t('event.reminderRemove', { index: index + 1 })}
        onClick={onRemove}
        class="text-text-muted hover:bg-danger-bg hover:text-danger-text sytue-focus-ring rounded-control grid h-8 w-8 shrink-0 place-items-center transition-colors pointer-coarse:h-11 pointer-coarse:w-11"
      >
        <Icon name="close" size={16} />
      </button>
    </div>
  );
}

/** `lista` con los `nuevos` al final, sin repetir (sin mirar mayúsculas). */
function sinRepetir(lista: readonly string[], nuevos: readonly string[]): string[] {
  const estan = new Set(lista.map((e) => e.toLowerCase()));
  return [...lista, ...nuevos.filter((e) => !estan.has(e.toLowerCase()))];
}

/** El «cada N» del campo: de 1 a 99, y 1 mientras no haya un número. */
function intervaloDe(v: string): number {
  return Math.min(99, Math.max(1, parseInt(v, 10) || 1));
}

/**
 * Lo que ofrece una mensual que empieza en `start`: el mismo día, y las posiciones en que
 * cae. La que trae la regla se ofrece siempre: una serie importada puede no empezar en su
 * propia posición, y no ofrecerla sería cambiarla sin decirlo.
 */
function opcionesMensuales(start: string, actual: string): string[] {
  const d = new Date(start);
  const opciones = ['', ...(Number.isNaN(d.getTime()) ? [] : posicionesMensuales(d))];
  return opciones.includes(actual) ? opciones : [...opciones, actual];
}

/** La posición `pos` llevada a otra fecha; '' si esa fecha no tiene una así. */
function mismaPosicion(pos: string, d: Date): string {
  if (Number.isNaN(d.getTime())) return pos;
  const hay = posicionesMensuales(d);
  if (pos === '-1') return hay.includes('-1') ? '-1' : '';
  const ordinal = hay.find((p) => !p.startsWith('-'));
  const ultima = hay.find((p) => p.startsWith('-') && p !== '-1');
  return (pos.startsWith('-') ? (ultima ?? ordinal) : (ordinal ?? ultima)) ?? '';
}

/**
 * Convierte una fecha-hora local del formulario (datetime-local o date, hora-de-pared
 * en `tzid`) al instante real (UTC). Para eventos de día completo (flotantes) usa las
 * 00:00 UTC del día. Es el MISMO instante que persiste el evento, así la
 * disponibilidad y la reserva de recursos cuadran con lo que se guarda.
 */
function localInstant(local: string, tzid: string, allDay: boolean): Date {
  const m = local.match(/^(\d{4})-(\d{2})-(\d{2})(?:T(\d{2}):(\d{2}))?/);
  if (!m) return new Date(local);
  const [, y, mo, d, h, mi] = m;
  if (allDay) return new Date(Date.UTC(Number(y), Number(mo) - 1, Number(d)));
  return instantFromZonedWallClock(
    Number(y),
    Number(mo),
    Number(d),
    Number(h ?? '0'),
    Number(mi ?? '0'),
    0,
    tzid,
  );
}

/** Minutos entre dos datetime-local; 60 por defecto si falta el fin o es <= inicio. */
function durationMinutesOf(start: string, end: string): number {
  const min = (new Date(end).getTime() - new Date(start).getTime()) / 60_000;
  return Number.isFinite(min) && min >= 15 ? Math.round(min) : 60;
}

/** Valor inicial de «Repetir»: la regla que entiende, «Personalizada» o ninguna. */
function repeatFreqOf(editing: EditingEvent | null | undefined): RepeatFreq {
  const rec = editing?.recurrence;
  if (rec) return isWorkweek(rec) ? 'WEEKDAYS' : rec.freq;
  return editing?.rruleRaw ? 'CUSTOM' : '';
}

/** Días elegidos al abrir: los del BYDAY de una semanal, o null (el del inicio). */
function repeatDaysOf(editing: EditingEvent | null | undefined): Weekday[] | null {
  const rec = editing?.recurrence;
  return rec?.freq === 'WEEKLY' && rec.byday?.length ? [...rec.byday] : null;
}

/** La regla es «cada día laborable»: semanal, cada semana, de lunes a viernes. */
function isWorkweek(rec: Recurrence): boolean {
  return (
    rec.freq === 'WEEKLY' &&
    (rec.interval ?? 1) === 1 &&
    (rec.byday ?? []).join(',') === WORKWEEK.join(',')
  );
}

/** El día de la semana (BYDAY) de un datetime-local del formulario. */
function weekdayOf(value: string): Weekday {
  const d = new Date(value);
  const i = Number.isNaN(d.getTime()) ? 0 : (d.getDay() + 6) % 7;
  return WEEKDAYS[i]!;
}

/**
 * Misma regla (lo que el formulario sabe expresar de ella). Un BYDAY de un solo día,
 * el del inicio, es la semanal sin BYDAY (`buildRecurrence` lo quita): sin esto, una
 * «FREQ=WEEKLY;BYDAY=MO» de otro cliente se reescribía al cambiar solo el título.
 */
export function sameRecurrence(
  a: Recurrence | undefined,
  b: Recurrence | undefined,
  startDay: Weekday,
): boolean {
  if (!a || !b) return !a && !b;
  const dias = (r: Recurrence) => {
    const d = (r.byday ?? []).join(',');
    return d === startDay ? '' : d;
  };
  return (
    a.freq === b.freq &&
    (a.interval ?? 1) === (b.interval ?? 1) &&
    dias(a) === dias(b) &&
    (a.posicion ?? '') === (b.posicion ?? '') &&
    (a.count ?? 0) === (b.count ?? 0) &&
    (a.until ?? '') === (b.until ?? '')
  );
}

/** Deriva el modo de fin del selector desde una Recurrence existente. */
function repeatEndOf(rec: Recurrence | undefined): RepeatEnd {
  if (rec?.count) return 'count';
  if (rec?.until) return 'until';
  return 'never';
}

/**
 * Ensambla la Recurrence a enviar, o undefined si el evento no se repite (o su regla
 * es la «Personalizada», que viaja aparte como `rruleRaw`).
 */
export function buildRecurrence(
  freq: RepeatFreq,
  end: RepeatEnd,
  count: string,
  until: string,
  days: readonly Weekday[] | null = null,
  startDay: Weekday = 'MO',
  interval = '1',
  posicion = '',
): Recurrence | undefined {
  if (!freq || freq === 'CUSTOM') return undefined;
  const rec: Recurrence = freq === 'WEEKDAYS' ? { freq: 'WEEKLY', byday: [...WORKWEEK] } : { freq };
  // «Cada día laborable» es siempre cada semana.
  if (freq !== 'WEEKDAYS' && intervaloDe(interval) > 1) rec.interval = intervaloDe(interval);
  if (freq === 'MONTHLY' && posicion) rec.posicion = posicion;
  if (freq === 'WEEKLY' && days?.length) {
    const byday = normalizeWeekdays(days);
    // Solo el día del inicio es la semanal de siempre: sin BYDAY, la regla sigue al
    // evento si luego se cambia de día.
    if (byday.length && !(byday.length === 1 && byday[0] === startDay)) rec.byday = byday;
  }
  if (end === 'count') rec.count = Math.max(1, parseInt(count, 10) || 1);
  else if (end === 'until' && until) rec.until = until;
  return rec;
}

/**
 * «Se repite el»: las siete iniciales de la semana como botones que se encienden y se
 * apagan (`aria-pressed`). El lector de pantalla oye el nombre entero del día. El último
 * día encendido no se apaga: una semanal sin días no es una regla.
 */
function WeekdayPicker({
  t,
  locale,
  selected,
  onChange,
}: {
  t: T;
  locale: Locale;
  selected: readonly Weekday[];
  onChange: (days: Weekday[]) => void;
}): JSX.Element {
  const narrow = weekdayNarrowLabels(locale);
  const long = weekdayLongLabels(locale);
  return (
    <div class="flex flex-col gap-1.5">
      <span id="ev-repeat-days" class="text-text text-sm font-semibold">
        {t('event.repeatOn')}
      </span>
      <div role="group" aria-labelledby="ev-repeat-days" class="flex flex-wrap gap-1">
        {WEEKDAYS.map((day, i) => {
          const on = selected.includes(day);
          return (
            <Button
              key={day}
              size="sm"
              iconOnly
              variant={on ? 'primary' : 'ghost'}
              aria-pressed={on}
              aria-label={long[i]}
              title={long[i]}
              onClick={() => {
                if (on && selected.length === 1) return;
                onChange(
                  normalizeWeekdays(on ? selected.filter((d) => d !== day) : [...selected, day]),
                );
              }}
            >
              {narrow[i]}
            </Button>
          );
        })}
      </div>
    </div>
  );
}
