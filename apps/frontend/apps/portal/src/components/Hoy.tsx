/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La tarjeta «Hoy» de la portada: la agenda —de hoy, de mañana o de lo que queda de
 * semana— y el correo sin leer (docs/design.md §2.4: el Hub es la rejilla de apps MÁS las
 * tarjetas de resumen). Cada parte falla por su lado, y la tarjeta lo dice sin dejar la
 * otra a oscuras.
 */
import { formatDate, formatTime, translate, type Locale } from '@sytue/i18n';
import { appUrl } from '@sytue/config';
import {
  Badge,
  Button,
  Card,
  Icon,
  ProductIcon,
  SectionHeader,
  SegmentedControl,
  Skeleton,
  cx,
  useAhora,
} from '@sytue/ui';
import { useEffect, useState } from 'preact/hooks';
import { useT } from '../i18n/index.js';
import { claveLocal } from '../lib/activity.js';
import {
  agendaPorDias,
  ALCANCES,
  cuentaAtras,
  enlaceDeReunion,
  eventosDeMas,
  haTerminado,
  marcasDeLaAgenda,
  ordenarEventos,
  rangoDe,
  rotuloDeHost,
  rutaDelEvento,
  type Alcance,
  type CorreoDeHoy,
  type EstadoDelEvento,
  type EventoDeHoy,
} from '../lib/hoy.js';
import type { Sustitutas } from '../lib/lanzador.js';

/** Lo que contesta `/api/hoy`; cada parte, `null` cuando su fuente no contesta. */
interface Agenda {
  eventos: EventoDeHoy[] | null;
  /** Cuántos hay en total: el BFF corta. */
  total: number;
  parcial: boolean;
}
interface Correo {
  unread: number;
  ultimos?: CorreoDeHoy[];
}

const VACIO = {
  hoy: 'today.noEvents',
  manana: 'today.empty.manana',
  semana: 'today.empty.semana',
} as const satisfies Record<Alcance, string>;
const SIN_AGENDA: Agenda = { eventos: null, total: 0, parcial: false };
const FILA = 'hover:bg-bg-subtle focus-visible:bg-bg-subtle transition-colors duration-150';
const PIE = cx(
  FILA,
  'border-border text-text marco:py-2 flex items-center gap-3 border-t px-4 py-2.5 text-sm',
  'pointer-coarse:min-h-[max(44px,2.75rem)]',
);
/** Rooms, para decir su nombre en vez de una dirección. */
const HOST_DE_ROOMS = new URL(appUrl('rooms', '/')).host;

export function Hoy({
  locale,
  org,
  sustitutas,
  hrefCalendario,
  hrefCorreo,
}: {
  locale: Locale;
  org: string | null | undefined;
  sustitutas: Sustitutas;
  hrefCalendario: string;
  hrefCorreo: string;
}) {
  const t = useT(locale);
  const rotulos: Record<Alcance, string> = {
    hoy: translate(locale, 'widgets.today'),
    manana: translate(locale, 'widgets.tomorrow'),
    semana: t('today.scope.semana'),
  };
  const ahora = useAhora();
  const [alcance, setAlcance] = useState<Alcance>('hoy');
  // `undefined` = cargando.
  const [agenda, setAgenda] = useState<Agenda | undefined>(undefined);
  const [correo, setCorreo] = useState<Correo | null>(null);
  // Una pestaña abierta toda la noche enseñaría la agenda de ayer: al cambiar de día se
  // vuelve a pedir.
  const hoy = claveLocal(ahora);

  useEffect(() => {
    const controller = new AbortController();
    const { from, to, dias } = rangoDe(alcance, new Date(), locale);
    const query = new URLSearchParams({ from, to, dia: dias[0], hasta: dias[1] });
    if (alcance === 'semana') query.set('semana', '1');
    // El correo no cambia al mirar otro día: solo se pide con el de hoy.
    if (alcance !== 'hoy') query.set('solo', 'agenda');
    setAgenda(undefined);
    fetch(`/api/hoy?${query}`, { credentials: 'include', signal: controller.signal })
      .then((res) => (res.ok ? (res.json() as Promise<Agenda & { correo: Correo | null }>) : null))
      .then((data) => {
        if (controller.signal.aborted) return;
        setAgenda(
          data
            ? {
                eventos: data.eventos ? ordenarEventos(data.eventos) : null,
                total: data.total,
                parcial: data.parcial,
              }
            : SIN_AGENDA,
        );
        if (alcance === 'hoy') setCorreo(data?.correo ?? null);
      })
      .catch(() => {
        if (!controller.signal.aborted) setAgenda(SIN_AGENDA);
      });
    return () => controller.abort();
  }, [alcance, hoy, locale]);

  const eventos = agenda?.eventos ?? [];
  const dias =
    alcance === 'semana' ? agendaPorDias(eventos, hoy) : [{ dia: '', eventos: [...eventos] }];
  const enOrden = dias.flatMap((d) => d.eventos);
  // «Siguiente» es el próximo de verdad: mirando solo mañana no se sabe si hoy queda alguno.
  const marcas = alcance === 'manana' ? [] : marcasDeLaAgenda(enOrden, ahora);
  const manana = rangoDe('manana', ahora, locale).dias[0];
  const deMas = agenda?.eventos ? eventosDeMas(agenda.total, agenda.eventos.length) : 0;

  return (
    <section aria-label={t('today.title')} class="min-w-0">
      <Card class="overflow-hidden">
        <SectionHeader
          title={t('today.title')}
          actions={
            <a
              href={hrefCalendario}
              class="text-primary-text sytue-focus-ring -my-1 inline-flex items-center rounded-sm py-1 text-sm font-medium hover:underline pointer-coarse:-my-2.5 pointer-coarse:min-h-[max(44px,2.75rem)]"
            >
              {t('today.openCalendar')}
            </a>
          }
        />
        <div class="border-border border-b px-3 py-2">
          <SegmentedControl<Alcance>
            size="sm"
            rejilla={3}
            aria-label={t('today.scope')}
            valor={alcance}
            onChange={setAlcance}
            opciones={ALCANCES.map((a) => ({ valor: a, rotulo: rotulos[a] }))}
          />
        </div>
        {/* El cuerpo va A SANGRE y por eso no es un `CardBody`: su `px-4 py-4` gana a un
            `p-0` añadido (dos utilidades del mismo elemento las ordena la hoja, no la
            cadena), así que las filas iban 16 px hacia dentro del título, con los filetes y
            el fondo del puntero sin llegar al borde. */}
        <div aria-busy={agenda === undefined}>
          {agenda === undefined ? (
            <div class="flex flex-col gap-2 p-4">
              <Skeleton width="70%" height="0.875rem" />
              <Skeleton width="55%" height="0.875rem" />
            </div>
          ) : agenda.eventos === null ? (
            <p class="text-text-muted px-4 py-3 text-sm">{t('today.unavailable')}</p>
          ) : (
            <>
              {/* Un calendario que no contestó deja la agenda a medias: se dice encima, para
                  que un día «tranquilo» no lo parezca. Entero y no en una línea recortada: un
                  aviso que acaba en «…» no avisa. */}
              {agenda.parcial ? (
                <p role="status" class="border-border text-warning-text border-b px-4 py-2 text-xs">
                  {t('today.partial')}
                </p>
              ) : null}
              {eventos.length === 0 ? (
                <p class="text-text-muted px-4 py-3 text-sm">{t(VACIO[alcance])}</p>
              ) : (
                // La hora es una COLUMNA de la lista (`subgrid`), tan ancha como su rótulo
                // más largo: en `w-12` fijos «Todo el día» no cabía y bajaba a dos renglones,
                // y en alemán o en francés, a tres. La tercera es la de «Unirse».
                <ul class="divide-border grid grid-cols-[max-content_minmax(0,1fr)_auto] divide-y">
                  {dias.flatMap(({ dia, eventos: suyos }) => [
                    ...(dia
                      ? [
                          <li
                            key={dia}
                            class="bg-bg-subtle text-text-muted col-span-3 min-w-0 px-4 py-1.5 text-xs font-semibold first-letter:uppercase"
                          >
                            {dia === hoy
                              ? rotulos.hoy
                              : dia === manana
                                ? rotulos.manana
                                : formatDate(locale, `${dia}T12:00:00`, {
                                    weekday: 'long',
                                    day: 'numeric',
                                    month: 'long',
                                  })}
                          </li>,
                        ]
                      : []),
                    ...suyos.map((e) => (
                      <FilaDeEvento
                        // Un evento que se repite sale varias veces en la semana con el
                        // mismo id: la clave es la ocurrencia.
                        key={`${e.id} ${e.start}`}
                        locale={locale}
                        evento={e}
                        ahora={ahora}
                        marca={marcas[enOrden.indexOf(e)] ?? null}
                        // Cada evento abre ESE evento en Calendar. Con Calendar sustituido
                        // por otra aplicación, esa aplicación, como «Ver el calendario».
                        href={
                          sustitutas['calendar']?.href ??
                          appUrl('calendar', rutaDelEvento(e), org ?? undefined)
                        }
                      />
                    )),
                  ])}
                </ul>
              )}
              {/* Lo que no cabe se cuenta y lleva a Calendar, en el pie y con la misma forma
                  que la línea del correo. */}
              {deMas > 0 ? (
                <a href={hrefCalendario} class={PIE}>
                  <ProductIcon appKey="calendar" size={20} class="shrink-0" />
                  <span class="min-w-0 flex-1 truncate">{t('today.more', { count: deMas })}</span>
                </a>
              ) : null}
            </>
          )}
          {/* El correo, al pie: el número es lo que se mira. Debajo, los tres últimos. */}
          {correo !== null ? (
            <a href={hrefCorreo} class={PIE}>
              <ProductIcon appKey="mail" size={20} class="shrink-0" />
              <span class="min-w-0 flex-1 truncate">
                {correo.unread > 0
                  ? t('today.unread', { count: correo.unread })
                  : t('today.inboxZero')}
              </span>
            </a>
          ) : null}
          {correo?.ultimos?.length && !sustitutas['mail'] ? (
            <ul class="pb-1.5">
              {correo.ultimos.map((c) => (
                <li key={c.hilo}>
                  <a
                    href={appUrl(
                      'mail',
                      `/?thread=${encodeURIComponent(c.hilo)}`,
                      org ?? undefined,
                    )}
                    class={cx(FILA, 'flex min-w-0 flex-col py-1.5 pr-4 pl-12 text-sm')}
                  >
                    <span class="text-text truncate font-medium" title={c.remitente}>
                      {c.remitente || t('today.noSender')}
                    </span>
                    <span class="text-text-muted truncate" title={c.asunto}>
                      {c.asunto || t('today.noSubject')}
                    </span>
                  </a>
                </li>
              ))}
            </ul>
          ) : null}
        </div>
      </Card>
    </section>
  );
}

function FilaDeEvento({
  locale,
  evento: e,
  ahora,
  marca,
  href,
}: {
  locale: Locale;
  evento: EventoDeHoy;
  ahora: Date;
  marca: EstadoDelEvento | null;
  href: string;
}) {
  const t = useT(locale);
  const pasado = haTerminado(e, ahora);
  const reunion = pasado ? null : enlaceDeReunion(e.reunion);
  const donde =
    reunion && (reunion.host === HOST_DE_ROOMS ? 'Sytue Rooms' : rotuloDeHost(reunion.host));
  const lugar = e.location && !/^https?:/i.test(e.location) ? e.location : '';
  const titulo = e.summary || t('today.untitled');
  const falta = marca === 'siguiente' ? cuentaAtras(e.start, ahora) : null;
  return (
    <li class={cx('col-span-3 grid min-w-0 grid-cols-subgrid', pasado && 'opacity-60')}>
      <a
        href={href}
        aria-current={marca === 'ahora' ? 'time' : undefined}
        class={cx(
          FILA,
          'grid grid-cols-subgrid items-baseline gap-x-3 px-4 py-2 focus-visible:outline-none',
          'pointer-coarse:min-h-[max(44px,2.75rem)] pointer-coarse:content-center',
          reunion ? 'col-span-3 min-w-0 sm:col-span-2' : 'col-span-3 min-w-0',
        )}
      >
        <span class="text-text-muted min-w-12 text-xs whitespace-nowrap tabular-nums">
          {e.allDay ? t('today.allDay') : formatTime(locale, e.start)}
        </span>
        <span
          class={cx('col-span-2 flex min-w-0 items-baseline gap-3', reunion && 'sm:col-span-1')}
        >
          <span class="flex min-w-0 flex-col">
            <span class="text-text truncate text-sm" title={e.summary}>
              {titulo}
            </span>
            {/* A dónde lleva «Unirse», a la vista: el enlace lo ha podido poner otra persona.
                Con él, el lugar va detrás, y no quitándole sitio al título. */}
            {donde ? (
              <span class="text-text-muted truncate text-xs">
                {lugar ? `${donde} · ${lugar}` : donde}
              </span>
            ) : null}
          </span>
          {/* El lugar, apagado y detrás: cede antes que el título. */}
          {lugar && !donde ? (
            <span
              class="text-text-muted max-w-[40%] min-w-0 shrink-0 truncate text-xs"
              title={lugar}
            >
              {lugar}
            </span>
          ) : null}
          {marca ? (
            <Badge
              tone={marca === 'ahora' ? 'primary' : 'neutral'}
              class="ml-auto shrink-0 self-center"
            >
              {marca === 'ahora' ? (
                t('today.now')
              ) : falta ? (
                <>
                  <span class="sr-only">{t('today.next')}: </span>
                  {t(falta.unidad === 'minute' ? 'today.inMinutes' : 'today.inHours', {
                    count: falta.valor,
                  })}
                </>
              ) : (
                t('today.next')
              )}
            </Badge>
          ) : null}
        </span>
      </a>
      {/* FUERA del enlace de la fila: un enlace dentro de otro no es HTML válido. En el
          teléfono baja a su línea: a su lado, el título se quedaba en tres palabras. */}
      {reunion ? (
        <span class="flex min-w-0 items-center pr-3 max-sm:col-span-2 max-sm:col-start-2 max-sm:pb-2">
          <Button
            size="sm"
            variant="secondary"
            href={reunion.href}
            target="_blank"
            rel="noopener noreferrer"
            aria-label={t('today.joinAria', {
              title: titulo,
              host: donde === 'Sytue Rooms' ? donde : reunion.host,
            })}
            leadingIcon={<Icon name="video" size={14} />}
          >
            {t('today.join')}
          </Button>
        </span>
      ) : null}
    </li>
  );
}
