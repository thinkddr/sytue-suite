/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import { parseGuests, parseOrganizer } from './ical.js';

/**
 * A quién escribe «Escribir a las personas invitadas»: el organizador y los invitados del
 * evento, cada dirección una vez (sin mirar mayúsculas) y SIN la mía, que no me voy a
 * escribir a mí. Sin `ical`, o si solo estoy yo, nadie.
 */
export function destinatariosDe(ical: string | undefined, yo: string | undefined): string[] {
  if (!ical) return [];
  const mio = (yo ?? '').trim().toLowerCase();
  const vistos = new Set<string>(mio ? [mio] : []);
  const out: string[] = [];
  const organizador = parseOrganizer(ical);
  for (const email of [organizador?.email, ...parseGuests(ical).map((g) => g.email)]) {
    const e = email?.trim();
    if (!e || vistos.has(e.toLowerCase())) continue;
    vistos.add(e.toLowerCase());
    out.push(e);
  }
  return out;
}

/**
 * El redactor de Mail con ellos de destinatarios y el título del evento de asunto: la raíz
 * de Mail con `action=compose`, que es lo que abre el redactor (`api.RutaRedactar` en
 * Fyne, `enlaceRedactar` en Contacts). Sin título, sin asunto.
 */
export function enlaceEscribir(mailBase: string, destinatarios: string[], asunto: string): string {
  const q = new URLSearchParams({ action: 'compose', to: destinatarios.join(', ') });
  if (asunto.trim()) q.set('subject', asunto.trim());
  return `${mailBase}/?${q.toString()}`;
}
