/**
 * Mandar (o volver a mandar) el enlace que verifica el correo de acceso, a la propia
 * dirección de la persona. Proxy hacia `POST /api/v1/me/email/verify/send` de Sytue ID.
 */
import type { APIRoute } from 'astro';
import { proxyId } from '../../../lib/bff.js';

export const prerender = false;

export const POST: APIRoute = async (ctx) =>
  proxyId(ctx, '/api/v1/me/email/verify/send', { method: 'POST' });
