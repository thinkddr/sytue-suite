/**
 * Las passkeys registradas. El alta vive en el navegador (WebAuthn); aquí solo se
 * listan, con `?unlock_ways=1`: Sytue ID dice de cada una si es lo último que abre los
 * datos cifrados (`last_unlock_way`), que es lo que decide el aviso al quitarla. Solo lo
 * calcula si se le pide, porque la misma lista la carga la portada del portal en cada
 * visita y ahí no hace falta leer los sobres de la clave.
 */
import type { APIRoute } from 'astro';
import { proxyId } from '../../lib/bff.js';

export const prerender = false;

export const GET: APIRoute = async (ctx) =>
  proxyId(ctx, '/api/v1/webauthn/credentials?unlock_ways=1');
