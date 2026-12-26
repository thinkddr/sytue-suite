/**
 * GET /api/contacts?q= — a quién invitar, de la libreta de quien pregunta. Proxy BFF
 * (cookie de sesión) hacia el servicio Go Sytue Contacts (GET /api/v1/contacts?q=, el
 * mismo JWT de Sytue ID). Devuelve { contacts: [{ name, email }] }, una entrada por
 * dirección con la principal delante, y solo lee: ni invita ni toca la libreta.
 *
 * Best-effort, como la de Mail: si Contacts rechaza o no responde, la lista va vacía y el
 * campo sigue siendo un campo de texto.
 */
import type { APIRoute } from 'astro';
import { respuestaSinSesion, serverEnv } from '@sytue/auth/server';
import { getApiSession } from '../../lib/session.js';
import { json } from '../../lib/caldav.js';

export const prerender = false;

const env = serverEnv(import.meta.env);
const CONTACTS_BASE_URL =
  env.SYTUE_CONTACTS_INTERNAL_URL ?? env.SYTUE_CONTACTS_BASE_URL ?? 'https://contacts.sytue.eu';

const MAX_SUGERENCIAS = 8;

interface FichaDelServicio {
  formatted_name?: string;
  emails?: { email?: string; is_primary?: boolean }[];
}

export const GET: APIRoute = async (ctx) => {
  const session = await getApiSession(ctx);
  if (!session) return respuestaSinSesion();

  const q = (ctx.url.searchParams.get('q') ?? '').trim();
  if (q.length < 2) return json({ contacts: [] });

  try {
    const params = new URLSearchParams({ q, limit: String(MAX_SUGERENCIAS) });
    const res = await fetch(`${CONTACTS_BASE_URL}/api/v1/contacts?${params}`, {
      headers: { authorization: `Bearer ${session.accessToken}`, accept: 'application/json' },
    });
    if (!res.ok) return json({ contacts: [] });
    const { contacts = [] } = (await res.json()) as { contacts?: FichaDelServicio[] };
    const porCorreo = new Map<string, { name: string; email: string }>();
    for (const c of contacts) {
      const correos = [...(c.emails ?? [])].sort(
        (a, b) => Number(b.is_primary ?? false) - Number(a.is_primary ?? false),
      );
      for (const e of correos) {
        const email = (e.email ?? '').trim();
        if (email && !porCorreo.has(email.toLowerCase()))
          porCorreo.set(email.toLowerCase(), { name: (c.formatted_name ?? '').trim(), email });
      }
    }
    return json({ contacts: [...porCorreo.values()].slice(0, MAX_SUGERENCIAS) });
  } catch {
    return json({ contacts: [] });
  }
};
