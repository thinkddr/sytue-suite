/**
 * EventPopover — tarjeta de VISTA RÁPIDA de un evento. Al hacer clic en un evento
 * (en cualquier vista) se abre junto a él en vez de saltar directo al modal:
 * muestra título, hora (o «todo el día»), lugar y descripción con el color del
 * evento, y ofrece «Editar» (abre el EventModal completo) y «Eliminar». Los
 * eventos de solo lectura (suscripciones ICS) no muestran esas acciones. «Descargar
 * .ics» sale en todos los que traen su `ical`, de solo lectura incluidos.
 *
 * No modal (contextual): se ancla al rectángulo del evento con posición `fixed`
 * (evita el recorte de las celdas `overflow-hidden` del mes, donde el Popover
 * en-flujo de @sytue/ui no cabe). Cierra con Escape o clic fuera; gestiona el
 * foco (entra al abrir, vuelve al disparador al cerrar por teclado), atrapa el
 * Tab y navega las acciones con flechas. role="dialog". Solo Tailwind/tokens
 * @sytue/ui — hairline 1px, sin sombras pesadas ni degradados (anti AI-slop).
 *
 * En el escritorio es un popover de la suite (la superficie, el radio y la sombra del
 * `Popover` de @sytue/ui). En el TELÉFONO no cabe junto al evento —un evento de la vista
 * de mes mide 40 px en una pantalla de 390— y se presenta como la hoja de los diálogos
 * (`Modal`): el título del evento como título, el detalle en el cuerpo y las acciones en
 * el pie, a todo el ancho. Mismo contenido, mismas acciones (barrido de diálogos,
 * 2026-10-16).
 */
import type { JSX } from 'preact';
import type { Locale } from '@sytue/i18n';
import { useLayoutEffect, useMemo, useRef, useState } from 'preact/hooks';
import {
  Button,
  Icon,
  cx,
  limitesViewport,
  observarViewport,
  useMobileBack,
  useUltimo,
  Modal,
  useEnHoja,
  useToast,
} from '@sytue/ui';
import { EventNotes } from './EventNotes.js';
import { GuestList } from './GuestList.js';
import {
  parseGuests,
  parseOrganizer,
  parseRecurrence,
  parseTransp,
  tieneRepeticion,
  WORKWEEK,
  type GuestStatus,
} from '../lib/ical.js';
import { descargarIcs } from '../lib/icsDescarga.js';
import type { GridEvent } from './CalendarGrid.js';
import { eventInstant, parseTzid } from './dates.js';
import { formatWhen } from '../lib/search.js';
import type { T } from '../i18n/index.js';

interface Props {
  /** Traductor ya atado al idioma de la petición; baja del padre. */
  t: T;
  locale: Locale;
  event: GridEvent | null;
  /** Rectángulo (viewport) del elemento del evento pulsado; ancla del popover. */
  anchor: DOMRect | null;
  /** Color de reserva si el evento no trae el de su calendario. */
  accentColor: string;
  onClose: () => void;
  onEdit: (event: GridEvent) => void;
  onDelete: (event: GridEvent) => void;
  /** Duplicar: el mismo evento, sin identidad, en el modal de creación. */
  onDuplicate?: ((event: GridEvent) => void) | undefined;
  /**
   * Responder a la invitación desde AQUÍ.
   *
   * El servicio acepta el PARTSTAT desde hace tiempo y solo se podía responder
   * desde la bandeja de invitaciones — pero quien abre una invitación casi nunca
   * viene de la bandeja: viene de ver el hueco en su semana y pulsarlo. Al llegar
   * aquí no había nada que responder, así que había que salir, buscar la bandeja y
   * encontrar el mismo evento otra vez.
   *
   * Opcional: sin él no se pinta nada, y así el popover sigue sirviendo donde no
   * hay invitación que contestar.
   */
  onResponder?: (event: GridEvent, status: 'accepted' | 'tentative' | 'declined') => void;
  /**
   * Lo que ya ha contestado quien mira (de su ATTENDEE en el .ics). Su botón sale
   * pulsado y es el único primario: si los tres salen iguales, no se sabe si la
   * respuesta se guardó ni cuál fue. «pending» o sin dato: ninguno marcado.
   */
  respuesta?: GuestStatus | undefined;
  /**
   * El nombre del calendario del evento. Lo pone el padre solo cuando hay más de uno:
   * con un solo calendario, decir de cuál es no dice nada.
   */
  calendario?: string | undefined;
  /**
   * El redactor de Mail con el organizador y los invitados (sin quien mira) y el título
   * de asunto. Lo pone el padre solo si hay a quién escribir; sin él, no hay botón.
   */
  escribir?: string | undefined;
}

/**
 * La línea «se repite» de la vista rápida. Una regla de las que crea el formulario se
 * llama como su opción («Semanalmente», «Cada día laborable…»); cualquier otra —cada dos
 * semanas, el segundo lunes de cada mes— es «Se repite con una pauta personalizada»,
 * porque decir «Semanalmente» de algo que va cada dos semanas sería mentir. null: no se
 * repite.
 */
export function repeticionDe(t: T, ical: string | undefined): string | null {
  if (!ical || !tieneRepeticion(ical)) return null;
  const rec = parseRecurrence(ical);
  if (!rec || (rec.interval ?? 1) > 1) return t('popover.repeatsCustom');
  if (rec.freq === 'WEEKLY' && (rec.byday ?? []).join(',') === WORKWEEK.join(',')) {
    return t('event.repeatWeekdays');
  }
  switch (rec.freq) {
    case 'DAILY':
      return t('event.repeatDaily');
    case 'WEEKLY':
      return t('event.repeatWeekly');
    case 'MONTHLY':
      return t('event.repeatMonthly');
    default:
      return t('event.repeatYearly');
  }
}

/**
 * Aspecto de un botón de «¿vas a ir?»: pulsado (`aria-pressed`), primario y con la
 * marca ✓ solo el de la respuesta dada. El principal relleno ya se distingue del
 * secundario de contorno, pero solo por el color; la marca lo dice sin él (WCAG
 * 1.4.1), como el ✓ de la respuesta en Fyne. Sin respuesta, los tres secundarios: un
 * «Sí» primario sin pulsar se leería como «ya has dicho que sí».
 */
function aspectoRespuesta(
  estado: 'accepted' | 'tentative' | 'declined',
  respuesta: GuestStatus | undefined,
): { variant: 'primary' | 'secondary'; 'aria-pressed': boolean; leadingIcon?: JSX.Element } {
  if (estado !== respuesta) return { variant: 'secondary', 'aria-pressed': false };
  return {
    variant: 'primary',
    'aria-pressed': true,
    leadingIcon: <Icon name="check" size={16} />,
  };
}

const MARGIN = 8; // margen mínimo al borde del viewport
const GAP = 6; // separación evento↔popover
const WIDTH = 320; // ancho fijo (w-80): base de medida para el volteo horizontal

// Mismos focusables que el Modal/Popover de @sytue/ui: extremos del atrapado de Tab.
const FOCUSABLE =
  'a[href],button:not([disabled]),textarea:not([disabled]),input:not([disabled]),select:not([disabled]),[tabindex]:not([tabindex="-1"])';

/**
 * Línea de «cuándo» del evento pulsado. Resuelve sus instantes a la zona de
 * visualización (honra el TZID) y delega el TEXTO en `formatWhen`, la misma
 * plantilla del catálogo que usa el resultado de búsqueda.
 */
function whenLabel(t: T, locale: Locale, event: GridEvent): string {
  const tz = parseTzid(event.ical);
  const start = eventInstant(event.start, tz);
  if (!start) return '';
  const end = event.end ? eventInstant(event.end, tz) : null;
  return formatWhen(t, locale, start, end, /^\d{8}$/.test(event.start));
}

/**
 * Los detalles del evento en texto plano, para pegarlos en un correo o en un chat:
 * título, cuándo, repetición, lugar y videollamada, uno por línea, y la descripción tras
 * una línea en blanco. Lo que el evento no tiene no deja línea vacía.
 */
export function textoDetalles(t: T, locale: Locale, event: GridEvent): string {
  const cabeza = [
    event.summary || t('event.untitled'),
    whenLabel(t, locale, event),
    repeticionDe(t, event.ical),
    event.location?.trim(),
    event.conferenceUrl?.trim(),
  ].filter((s): s is string => Boolean(s));
  const descripcion = event.description?.trim();
  return descripcion ? `${cabeza.join('\n')}\n\n${descripcion}` : cabeza.join('\n');
}

export function EventPopover({
  t,
  locale,
  event,
  anchor,
  accentColor,
  onClose,
  onEdit,
  onDelete,
  onDuplicate,
  onResponder,
  respuesta,
  calendario,
  escribir,
}: Props): JSX.Element | null {
  const panelRef = useRef<HTMLDivElement>(null);
  // Elemento a devolver el foco al cerrar por teclado; sí por Esc/X, no por clic
  // fuera (robaría el foco de donde el usuario acaba de pulsar) ni al ir al modal.
  const restoreRef = useRef<HTMLElement | null>(null);
  const shouldRestoreRef = useRef(true);
  // onClose vía ref: el efecto se enlaza solo a la identidad del evento y siempre
  // invoca el callback más reciente aunque el padre re-renderice.
  const onCloseRef = useUltimo(onClose);

  const [pos, setPos] = useState<{ top: number; left: number } | null>(null);
  // En el teléfono, la hoja de los diálogos: el foco, Escape y el cierre los lleva `Modal`.
  const enHoja = useEnHoja();
  const toast = useToast();
  // Quién organiza y qué ha contestado cada invitado: del iCalendar crudo, que es
  // lo único que trae el evento de la rejilla. Una vez por evento, no en cada
  // render (el popover se repinta al recolocarse).
  const ical = event?.ical;
  const organizer = useMemo(() => (ical ? parseOrganizer(ical) : null), [ical]);
  const guests = useMemo(() => (ical ? parseGuests(ical) : []), [ical]);
  // «Atrás» cierra la vista rápida; en la hoja lo hace el `Modal`.
  useMobileBack(Boolean(event && anchor) && !enHoja, onClose);

  // Coloca el panel: preferentemente bajo el evento y alineado a su izquierda;
  // voltea arriba si no cabe y se acota al viewport. Mide el panel ya montado.
  useLayoutEffect(() => {
    if (!event || !anchor) {
      setPos(null);
      return;
    }
    const colocar = (): void => {
      const panel = panelRef.current;
      const v = limitesViewport(MARGIN);
      if (panel) {
        panel.style.maxWidth = `${v.width}px`;
        panel.style.maxHeight = `${v.height}px`;
      }
      const h = panel?.offsetHeight ?? 0;
      const w = panel?.offsetWidth ?? WIDTH;
      const left = Math.max(v.left, Math.min(anchor.left, v.right - w));

      let top = Math.max(v.top, anchor.bottom + GAP);
      if (top + h > v.bottom) {
        const above = anchor.top - GAP - h;
        top = above >= v.top ? above : Math.max(v.top, v.bottom - h);
      }
      setPos({ top, left });
    };
    colocar();
    // Las notas vinculadas llegan después de abrir: su carga puede aumentar la
    // ficha y obliga a volver a encajarla, igual que un cambio de orientación.
    const observer = new ResizeObserver(colocar);
    if (panelRef.current) observer.observe(panelRef.current);
    const dejarDeObservar = observarViewport(colocar);
    return () => {
      observer.disconnect();
      dejarDeObservar();
    };
  }, [event, anchor]);

  // Foco de entrada, cierre por Esc/clic fuera/scroll, atrapado de Tab, flechas y
  // retorno de foco. Se re-arma con cada evento distinto (identidad de `event`).
  useLayoutEffect(() => {
    if (!event || enHoja) return;
    restoreRef.current = (document.activeElement as HTMLElement | null) ?? null;
    shouldRestoreRef.current = true;

    const close = (restore: boolean): void => {
      shouldRestoreRef.current = restore;
      onCloseRef.current();
    };
    const onKeyDown = (e: KeyboardEvent): void => {
      const panel = panelRef.current;
      if (!panel) return;
      if (e.key === 'Escape') {
        e.stopPropagation();
        close(true);
        return;
      }
      const nodes = Array.from(panel.querySelectorAll<HTMLElement>(FOCUSABLE));
      if (nodes.length === 0) return;
      const first = nodes[0]!;
      const last = nodes[nodes.length - 1]!;
      if (e.key === 'Tab') {
        if (e.shiftKey && document.activeElement === first) {
          e.preventDefault();
          last.focus();
        } else if (!e.shiftKey && document.activeElement === last) {
          e.preventDefault();
          first.focus();
        }
        return;
      }
      // Flechas: navegación circular entre las acciones (accesibilidad de diálogo).
      if (
        e.key === 'ArrowDown' ||
        e.key === 'ArrowRight' ||
        e.key === 'ArrowUp' ||
        e.key === 'ArrowLeft'
      ) {
        const i = nodes.indexOf(document.activeElement as HTMLElement);
        if (i === -1) return;
        e.preventDefault();
        const fwd = e.key === 'ArrowDown' || e.key === 'ArrowRight';
        nodes[(i + (fwd ? 1 : nodes.length - 1)) % nodes.length]!.focus();
      }
    };
    const onPointerDown = (e: PointerEvent): void => {
      if (!panelRef.current?.contains(e.target as Node)) close(false);
    };
    const onScroll = (e: Event): void => {
      // Leer una ficha alta no la desancla: solo un scroll de fuera la cierra.
      if (e.target instanceof Node && panelRef.current?.contains(e.target)) return;
      close(false);
    };

    document.addEventListener('keydown', onKeyDown, true);
    // `pointerdown` y NO `mousedown`: en semana/día la vista rápida se abre desde
    // el `pointerup` de la rejilla, y en táctil el navegador aún emite después el
    // `mousedown` de compatibilidad de ESE MISMO toque. Con `mousedown` el
    // popover se cerraba a los milisegundos de abrirse en cualquier móvil, sin
    // que se llegara a leer nada. El `pointerdown` que lo abrió ya pasó cuando se
    // engancha este oyente, así que solo cierra el toque SIGUIENTE.
    document.addEventListener('pointerdown', onPointerDown, true);
    // Un scroll de la rejilla desancla el popover: ciérralo (sin robar foco).
    window.addEventListener('scroll', onScroll, true);

    // Foco de entrada en el propio diálogo (lee su aria-label); `preventScroll`
    // evita que el foco dispare el listener de scroll y lo cierre al instante.
    panelRef.current?.focus({ preventScroll: true });

    return () => {
      document.removeEventListener('keydown', onKeyDown, true);
      document.removeEventListener('pointerdown', onPointerDown, true);
      window.removeEventListener('scroll', onScroll, true);
      if (shouldRestoreRef.current) restoreRef.current?.focus?.({ preventScroll: true });
    };
    // Solo la identidad del evento (y la presentación) re-arma el ciclo; el resto son
    // refs estables.
  }, [event, enHoja, onCloseRef]);

  if (!event || !anchor) return null;

  const color = event.color ?? accentColor;
  const when = whenLabel(t, locale, event);
  // «Disponible»: se dice en el detalle, porque en la rejilla se ve igual que cualquier
  // otro y es lo que explica que nadie te lo cuente como ocupado.
  const libre = parseTransp(event.ical) === 'TRANSPARENT';
  const repeticion = repeticionDe(t, event.ical);
  // Las dos líneas con glifo: la repetición, bajo el «cuándo» que matiza, y el
  // calendario, tras el lugar. El glifo dice qué es cada una sin rótulo a la vista
  // (el `<dt>` oculto lo dice al lector de pantalla) y va en la COLUMNA DEL PUNTO —el
  // hueco de 10 px más `gap-2` que el texto tiene a su izquierda—, para que todos los
  // textos del detalle empiecen en la misma línea. En el panel esa columna queda fuera
  // del `pl-[18px]` del detalle; en la hoja es la del punto del «cuándo».
  const conGlifo = (
    clave: 'repeticion' | 'calendario',
    glifo: 'rotate' | 'calendar',
    rotulo: string,
    texto: string,
    hoja: boolean,
  ): JSX.Element => (
    <div class={cx('text-text-muted min-w-0', hoja ? 'text-sm' : 'text-xs')}>
      <dt class="sr-only">{rotulo}</dt>
      <dd data-linea={clave} class={cx('flex min-w-0 items-center gap-2', !hoja && '-ml-[18px]')}>
        <span class="flex w-2.5 shrink-0 justify-center">
          <Icon name={glifo} size={hoja ? 14 : 12} class="shrink-0" />
        </span>
        <span class="truncate" title={texto}>
          {texto}
        </span>
      </dd>
    </div>
  );
  const readOnly = Boolean(event.readOnly);
  const titulo = event.summary || t('event.untitled');
  // Llevarse el evento fuera (a otro calendario, a alguien de fuera de la organización):
  // el .ics tal cual lo guarda el servidor, también el de una suscripción de solo
  // lectura. Sin `ical` no hay nada fiel que guardar y el botón no sale.
  const conIcs = Boolean(event.ical?.trim());
  const botonIcs = (size?: 'sm'): JSX.Element | null =>
    conIcs ? (
      <Button
        variant="ghost"
        {...(size ? { size } : {})}
        leadingIcon={<Icon name="download" size={16} />}
        onClick={() => descargarIcs(event.summary, event.ical)}
      >
        {t('popover.downloadIcs')}
      </Button>
    ) : null;
  // «Copiar detalles»: el evento en texto plano al portapapeles, para pegarlo en un
  // correo o un chat sin copiar cada línea a mano. El panel sigue abierto: copiar no
  // acaba con lo que se estaba mirando.
  async function copiarDetalles(ev: GridEvent): Promise<void> {
    try {
      await navigator.clipboard.writeText(textoDetalles(t, locale, ev));
      toast.notify({ tone: 'success', title: t('popover.detailsCopied') });
    } catch {
      toast.notify({ tone: 'danger', title: t('popover.copyFailed') });
    }
  }
  // Las acciones de la hoja, en el pie del diálogo: «Eliminar» arriba y la pareja
  // Duplicar | Editar debajo, con el principal abajo a la derecha.
  const acciones = (): JSX.Element =>
    readOnly ? (
      <>
        {botonIcs()}
        {onDuplicate ? (
          <Button
            variant="secondary"
            onClick={() => {
              shouldRestoreRef.current = false;
              onDuplicate(event);
            }}
          >
            {t('popover.copyToMine')}
          </Button>
        ) : null}
      </>
    ) : (
      <>
        <Button
          variant="danger"
          class="md:mr-auto"
          onClick={() => {
            shouldRestoreRef.current = false;
            onDelete(event);
          }}
        >
          {t('common.delete')}
        </Button>
        {botonIcs()}
        {onDuplicate ? (
          <Button
            variant="secondary"
            onClick={() => {
              shouldRestoreRef.current = false;
              onDuplicate(event);
            }}
          >
            {t('popover.duplicate')}
          </Button>
        ) : null}
        <Button
          variant="primary"
          onClick={() => {
            shouldRestoreRef.current = false; // el foco pasa al modal
            onEdit(event);
          }}
        >
          {t('common.edit')}
        </Button>
      </>
    );

  if (enHoja) {
    return (
      <Modal
        open
        onClose={onClose}
        title={titulo}
        size="sm"
        footer={readOnly && !onDuplicate && !conIcs ? undefined : acciones()}
      >
        <div class="flex flex-col gap-3">
          <dl class="flex flex-col gap-1.5">
            {when ? (
              <div class="text-text-muted flex items-center gap-2 text-sm tabular-nums">
                <span
                  class="h-2.5 w-2.5 shrink-0 rounded-full"
                  style={{ backgroundColor: color }}
                  aria-hidden="true"
                />
                <dt class="sr-only">{t('popover.when')}</dt>
                <dd>{when}</dd>
              </div>
            ) : null}
            {repeticion
              ? conGlifo('repeticion', 'rotate', t('event.repeat'), repeticion, true)
              : null}
            {libre ? (
              <div class="text-text-muted text-sm">
                <dt class="sr-only">{t('event.showAs')}</dt>
                <dd>{t('popover.showsAsFree')}</dd>
              </div>
            ) : null}
            {event.location ? (
              <div class="text-text-muted text-sm break-words">
                <dt class="sr-only">{t('popover.location')}</dt>
                <dd>{event.location}</dd>
              </div>
            ) : null}
            {calendario
              ? conGlifo('calendario', 'calendar', t('event.calendar'), calendario, true)
              : null}
            {event.description ? (
              <div class="text-text text-sm break-words">
                <dt class="sr-only">{t('popover.description')}</dt>
                <dd class="whitespace-pre-line">{event.description}</dd>
              </div>
            ) : null}
          </dl>
          <GuestList t={t} organizer={organizer} guests={guests} large />
          {escribir ? (
            <div class="flex">
              <Button
                href={escribir}
                target="_blank"
                rel="noreferrer"
                variant="ghost"
                leadingIcon={<Icon name="mail" size={16} />}
              >
                {t('popover.emailGuests')}
              </Button>
            </div>
          ) : null}
          {event.conferenceUrl ? (
            <Button
              href={event.conferenceUrl}
              target="_blank"
              rel="noreferrer"
              variant="primary"
              fullWidth
              leadingIcon={<Icon name="video" size={16} aria-hidden="true" />}
            >
              {t('popover.join')}
            </Button>
          ) : null}
          <EventNotes t={t} eventUid={event.uid} summary={event.summary} />
          {onResponder ? (
            <div class="border-border-subtle flex flex-col gap-2 border-t pt-3">
              <span class="sytue-meta">{t('popover.respond')}</span>
              <div class="grid grid-cols-3 gap-2" role="group" aria-label={t('popover.respond')}>
                {(['accepted', 'tentative', 'declined'] as const).map((estado) => (
                  <Button
                    key={estado}
                    {...aspectoRespuesta(estado, respuesta)}
                    onClick={() => onResponder(event, estado)}
                  >
                    {t(
                      estado === 'accepted'
                        ? 'popover.yes'
                        : estado === 'tentative'
                          ? 'popover.maybe'
                          : 'popover.no',
                    )}
                  </Button>
                ))}
              </div>
            </div>
          ) : null}
          {readOnly ? <p class="sytue-meta">{t('popover.readOnly')}</p> : null}
          {/* Al final del cuerpo y a su ancho, como «Descargar .ics» en Fyne: está a
              mano sin competir con las acciones del pie. */}
          <div class="flex">
            <Button
              variant="ghost"
              leadingIcon={<Icon name="copies" size={16} />}
              onClick={() => void copiarDetalles(event)}
            >
              {t('popover.copyDetails')}
            </Button>
          </div>
        </div>
      </Modal>
    );
  }

  return (
    <div
      ref={panelRef}
      role="dialog"
      aria-modal="false"
      aria-label={t('popover.details', { title: event.summary || t('event.untitledLong') })}
      tabIndex={-1}
      class={cx(
        'sytue-popover-surface border-border fixed w-80 max-w-[calc(100vw-16px)]',
        'max-h-[calc(100dvh-16px)] overflow-x-hidden overflow-y-auto overscroll-contain',
        'rounded-xl border shadow-[var(--shadow-lg)] focus-visible:outline-none',
      )}
      style={{
        top: `${pos?.top ?? anchor.bottom + GAP}px`,
        left: `${pos?.left ?? anchor.left}px`,
        zIndex: 'var(--z-popover)',
        // Invisible hasta medir/colocar (evita el salto), pero ya en el DOM para medir.
        visibility: pos ? 'visible' : 'hidden',
      }}
    >
      <div class="h-[3px] w-full shrink-0" style={{ backgroundColor: color }} aria-hidden="true" />
      <div class="p-4">
        <div class="flex items-start gap-2.5">
          <span
            class="mt-1 h-2.5 w-2.5 shrink-0 rounded-full"
            style={{ backgroundColor: color }}
            aria-hidden="true"
          />
          <h2 class="text-text min-w-0 flex-1 text-[15px] leading-snug font-semibold break-words">
            {event.summary || t('event.untitled')}
          </h2>
          <Button
            variant="ghost"
            size="sm"
            iconOnly
            aria-label={t('popover.copyDetails')}
            title={t('popover.copyDetails')}
            onClick={() => void copiarDetalles(event)}
            class="-mt-0.5 shrink-0"
            leadingIcon={<Icon name="copies" size={16} />}
          />
          <Button
            variant="ghost"
            size="sm"
            iconOnly
            aria-label={t('common.close')}
            onClick={onClose}
            class="-mt-0.5 -mr-1 shrink-0"
            leadingIcon={<Icon name="close" size={16} />}
          />
        </div>

        <dl class="mt-2 flex flex-col gap-1.5 pl-[18px]">
          {when ? (
            <div class="text-text-muted text-xs tabular-nums">
              <dt class="sr-only">{t('popover.when')}</dt>
              <dd>{when}</dd>
            </div>
          ) : null}
          {repeticion
            ? conGlifo('repeticion', 'rotate', t('event.repeat'), repeticion, false)
            : null}
          {libre ? (
            <div class="text-text-muted text-xs">
              <dt class="sr-only">{t('event.showAs')}</dt>
              <dd>{t('popover.showsAsFree')}</dd>
            </div>
          ) : null}
          {event.location ? (
            <div class="text-text-muted min-w-0 text-xs">
              <dt class="sr-only">{t('popover.location')}</dt>
              <dd class="truncate" title={event.location}>
                {event.location}
              </dd>
            </div>
          ) : null}
          {calendario
            ? conGlifo('calendario', 'calendar', t('event.calendar'), calendario, false)
            : null}
          {event.conferenceUrl ? (
            <div class="min-w-0 text-xs">
              <dt class="sr-only">{t('popover.conference')}</dt>
              <dd>
                {/* «Unirse» ANTES que el resto del detalle: cuando llega la hora, entrar
                  es lo único que se quiere hacer con el evento. */}
                <a
                  href={event.conferenceUrl}
                  target="_blank"
                  rel="noreferrer"
                  class="bg-primary sytue-focus-ring rounded-control mt-1 inline-flex items-center gap-1.5 px-3 py-1.5 text-xs font-semibold text-[var(--sytue-on-primary)] shadow-[var(--shadow-xs)] transition-colors duration-150 hover:bg-[var(--sytue-primary-hover)] pointer-coarse:min-h-[max(44px,2.75rem)]"
                >
                  <Icon name="video" size={14} aria-hidden="true" />
                  {t('popover.join')}
                </a>
              </dd>
            </div>
          ) : null}
          {event.description ? (
            <div class="sytue-meta min-w-0">
              <dt class="sr-only">{t('popover.description')}</dt>
              <dd class="line-clamp-3 break-words">{event.description}</dd>
            </div>
          ) : null}
        </dl>

        {/* Quién organiza y qué ha contestado cada uno, bajo el detalle: es lo que se
          mira para saber si la reunión sigue en pie. */}
        {organizer || guests.length > 0 ? (
          <div class="mt-2.5 pl-[18px]">
            <GuestList t={t} organizer={organizer} guests={guests} />
            {/* Escribirles a todos de una vez, sin copiar las direcciones una a una: el
              redactor de Mail en otra pestaña, con el título de asunto. */}
            {escribir ? (
              <Button
                href={escribir}
                target="_blank"
                rel="noreferrer"
                variant="ghost"
                // `xs`, el cuerpo del detalle, y en varias líneas si hace falta: en el
                // `w-72` del panel la frase entera no cabe en `sm` y acababa en «…».
                size="xs"
                multilinea
                class="mt-1.5 -ml-2"
                leadingIcon={<Icon name="mail" size={14} />}
              >
                {t('popover.emailGuests')}
              </Button>
            ) : null}
          </div>
        ) : null}

        {/* Las notas vinculadas (Sytue Notepads) van pegadas al detalle y ANTES de las
          acciones: son contexto de la reunión —el acta, el guion—, no una acción
          que se ejecute sobre el evento. Se pinta sola si no hay Notes detrás. */}
        <EventNotes t={t} eventUid={event.uid} summary={event.summary} />

        {/* Responder va ANTES de editar y borrar, y también en los eventos de solo
          lectura: la invitación de otro no se edita, pero sí se contesta — y
          contestarla es justo lo único que se puede hacer con ella. */}
        {onResponder ? (
          <div
            class="border-border mt-3 flex flex-wrap items-center gap-2 border-t pt-2.5"
            role="group"
            aria-label={t('popover.respond')}
          >
            <span class="sytue-meta w-full">{t('popover.respond')}</span>
            {(['accepted', 'tentative', 'declined'] as const).map((estado) => (
              <Button
                key={estado}
                {...aspectoRespuesta(estado, respuesta)}
                size="sm"
                onClick={() => {
                  shouldRestoreRef.current = false;
                  onResponder(event, estado);
                }}
              >
                {t(
                  estado === 'accepted'
                    ? 'popover.yes'
                    : estado === 'tentative'
                      ? 'popover.maybe'
                      : 'popover.no',
                )}
              </Button>
            ))}
          </div>
        ) : null}

        {readOnly ? (
          <div class="border-border mt-3 flex flex-wrap items-center gap-2 border-t pt-2.5">
            <p class="sytue-meta w-full">{t('popover.readOnly')}</p>
            {/* Con el evento de otro solo cabe copiártelo o llevártelo en .ics. La
              exportación a .ics del calendario entero vive en el menú «⋮» del
              calendario, en la barra lateral. */}
            {onDuplicate ? (
              <Button
                variant="secondary"
                size="sm"
                onClick={() => {
                  shouldRestoreRef.current = false;
                  onDuplicate(event);
                }}
              >
                {t('popover.copyToMine')}
              </Button>
            ) : null}
            {botonIcs('sm')}
          </div>
        ) : (
          // `flex-wrap`: tres botones con la etiqueta larga de algunos idiomas
          // («Elimina» catalán, «Löschen» alemán) no caben en los 288px fijos del
          // popover en una sola fila, y sin envolver se salían por el borde.
          <div class="border-border mt-3 flex flex-wrap items-center gap-2 border-t pt-2.5">
            <Button
              variant="primary"
              size="sm"
              onClick={() => {
                shouldRestoreRef.current = false; // el foco pasa al modal
                onEdit(event);
              }}
            >
              {t('common.edit')}
            </Button>
            {onDuplicate ? (
              <Button
                variant="secondary"
                size="sm"
                onClick={() => {
                  shouldRestoreRef.current = false;
                  onDuplicate(event);
                }}
              >
                {t('popover.duplicate')}
              </Button>
            ) : null}
            <Button
              variant="danger"
              size="sm"
              onClick={() => {
                shouldRestoreRef.current = false;
                onDelete(event);
              }}
            >
              {t('common.delete')}
            </Button>
            {botonIcs('sm')}
          </div>
        )}
      </div>
    </div>
  );
}
