/*
 * Quién es cada identificador (SOLO servidor: habla con Sytue ID con la sesión de quien mira).
 *
 * El control-plane guarda el `sub` de quien despliega, entra o hace algo, que es un UUID: sin
 * esto, el equipo, la auditoría y los despliegues enseñaban «8f3a-…» donde va una persona.
 */
import type { APIContext } from 'astro';
import { crearDirectorio } from '@sytue/auth/server';
import { bff } from './auth.js';
import type { Caras } from './types.js';

const directorio = crearDirectorio(bff, import.meta.env);

const UUID = /^[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$/i;

type Contexto = Pick<APIContext, 'request' | 'cookies' | 'url'>;

/** Nombre y correo de los identificadores que se sepan. Los demás no salen en el resultado. */
export async function caras(ctx: Contexto, subs: readonly string[]): Promise<Caras> {
  const pedidos = [...new Set(subs)].filter((s) => UUID.test(s));
  if (pedidos.length === 0) return {};
  // La agenda es UNA petición; solo quien no salga en ella (se fue, o la organización pasa
  // de quinientas personas) se pregunta suelto.
  const agenda = new Map(
    (await directorio.agenda(ctx as APIContext)).map((p) => [p.userId, p] as const),
  );
  const faltan = agenda.size > 0 ? pedidos.filter((s) => !agenda.has(s)).slice(0, 50) : [];
  const sueltas = await directorio.resolverPersonas(ctx as APIContext, faltan);
  return Object.fromEntries(
    pedidos.flatMap((s) => {
      const p = agenda.get(s) ?? sueltas.get(s);
      return p ? [[s, { name: p.name || p.email, email: p.email }]] : [];
    }),
  );
}

/**
 * Lo que se escribe en «Persona (correo o id)» como identificador: el control-plane no sabe
 * de correos, y filtrar por uno devolvía siempre una lista vacía.
 */
export async function subDe(ctx: Contexto, escrito: string): Promise<string> {
  if (!escrito.includes('@')) return escrito;
  const p = await directorio.resolverPersona(ctx as APIContext, escrito);
  return p?.userId ?? escrito;
}
