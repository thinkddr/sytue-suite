import type { APIRoute } from 'astro';
import { CalendarClient, JmapClient, bearer, type Event, type Mailbox } from '@sytue/api-clients';
import { respuestaSinSesion, serverEnv } from '@sytue/auth/server';
import { getApiSession } from '../../lib/auth';
import {
  enlaceDeReunion,
  esDeEsosDias,
  MAX_EVENTOS,
  MAX_EVENTOS_SEMANA,
  recortarAgenda,
  type CorreoDeHoy,
  type EventoDeHoy,
} from '../../lib/hoy';

export const prerender = false;

const env = serverEnv(import.meta.env);
const CALENDAR_BASE_URL = env.SYTUE_CALENDAR_BASE_URL ?? 'https://calendar.sytue.eu';
const JMAP_SESSION_URL = env.SYTUE_JMAP_SESSION_URL ?? 'https://mail.sytue.eu/.well-known/jmap';

/**
 * Lo que la portada del Hub enseña de «hoy»: los eventos del día y el correo
 * sin leer. Cada fuente va por su lado y falla por su lado (`null`): un Mail
 * caído no deja la agenda a oscuras. De la agenda van los seis primeros, cuántos
 * hay en total (`total`, para el «+N más») y si falta algún calendario que no
 * contestó (`parcial`): sin eso, un calendario caído parece un día más tranquilo.
 * Los límites los pone el navegador (`from`/`to` y los días, `dia`/`hasta`), que es quien
 * sabe en qué zona horaria vive la persona: hoy, mañana o lo que queda de semana. En la
 * semana caben más eventos (`semana=1`). Con `solo=agenda` no se vuelve a pedir el correo,
 * que no cambia al mirar otro día.
 */
export const GET: APIRoute = async (ctx) => {
  const session = await getApiSession(ctx);
  if (!session) return respuestaSinSesion();
  const from = ctx.url.searchParams.get('from') ?? '';
  const to = ctx.url.searchParams.get('to') ?? '';
  if (!esInstante(from) || !esInstante(to)) return json({ error: 'invalid_range' }, 400);
  const dias = [ctx.url.searchParams.get('dia') ?? '', ctx.url.searchParams.get('hasta') ?? ''];
  if (!dias.every((d) => /^\d{4}-\d{2}-\d{2}$/.test(d)))
    return json({ error: 'invalid_range' }, 400);
  const tope = ctx.url.searchParams.has('semana') ? MAX_EVENTOS_SEMANA : MAX_EVENTOS;
  const auth = bearer(session.accessToken);
  const correoDe = new JmapClient({ sessionUrl: JMAP_SESSION_URL, auth });

  const [agenda, correo] = await Promise.all([
    new CalendarClient({ baseUrl: CALENDAR_BASE_URL, auth })
      .listEventsDetallado({ from, to })
      .then((r) =>
        recortarAgenda(
          r.events.map(resumir).filter((e) => esDeEsosDias(e, [dias[0]!, dias[1]!])),
          r.failed.length,
          r.calendars,
          tope,
        ),
      )
      .catch(() => null),
    ctx.url.searchParams.get('solo') === 'agenda'
      ? null
      : correoDe
          .listMailboxes()
          .then(async (buzones) => {
            const unread = sinLeer(buzones);
            return { unread, ultimos: unread > 0 ? await ultimosSinLeer(correoDe, buzones) : [] };
          })
          .catch(() => null),
  ]);
  return json({
    eventos: agenda?.eventos ?? null,
    total: agenda?.total ?? 0,
    parcial: agenda?.parcial ?? false,
    correo,
  });
};

function resumir(e: Event): EventoDeHoy {
  const reunion = enlaceDeReunion(e.conferenceUrl);
  return {
    id: e.id,
    summary: e.summary,
    start: e.start,
    ...(e.end ? { end: e.end } : {}),
    allDay: Boolean(e.allDay) || /^\d{8}$/.test(e.start) || /^\d{4}-\d{2}-\d{2}$/.test(e.start),
    ...(e.location ? { location: e.location } : {}),
    ...(reunion ? { reunion: reunion.href } : {}),
  };
}

/**
 * Quién y qué de los tres últimos sin leer. Con el correo en el almacenamiento privado de
 * la persona el servicio no puede leerlos y contesta con un error: queda el número, que es
 * lo que había. Aquí no se descifra nada.
 */
async function ultimosSinLeer(jmap: JmapClient, buzones: Mailbox[]): Promise<CorreoDeHoy[]> {
  const mailboxId = buzones.find((m) => m.role === 'inbox')?.id;
  try {
    const correos = await jmap.search('is:unread', {
      limit: 3,
      ...(mailboxId ? { mailboxId } : {}),
    });
    return correos.slice(0, 3).map((c) => ({
      hilo: c.threadId,
      remitente: (c.from[0]?.name?.trim() || c.from[0]?.email || '').slice(0, 120),
      asunto: c.subject.slice(0, 200),
    }));
  } catch {
    return [];
  }
}

/** Los no leídos de la bandeja de entrada; si no hay buzón con ese rol, de todos. */
function sinLeer(buzones: Mailbox[]): number {
  const entrada = buzones.find((m) => m.role === 'inbox');
  if (entrada) return entrada.unreadEmails ?? 0;
  return buzones.reduce((n, m) => n + (m.unreadEmails ?? 0), 0);
}

function esInstante(s: string): boolean {
  return s.length >= 10 && !Number.isNaN(new Date(s).getTime());
}

function json(body: unknown, status = 200): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'content-type': 'application/json; charset=utf-8', 'cache-control': 'no-store' },
  });
}
