/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Traer un .ics de un fichero: el que da otro calendario al exportar, o el evento suelto
 * que llega adjunto. El fichero se parte aquí en un recurso por UID —la serie y sus
 * excepciones van juntas, que es como las guarda CalDAV— y cada uno se escribe tal cual,
 * con su repetición, sus avisos y su zona.
 *
 * Entra SIN invitados ni organizador: guardar un evento con ellos hace que el servicio
 * mande invitaciones, y traerse el calendario viejo no puede escribir a cien personas.
 * Por lo mismo se quitan los avisos por correo (VALARM con ACTION:EMAIL).
 *
 * Las fechas entran con su zona IANA: Outlook las exporta con el nombre de Windows
 * («TZID=Romance Standard Time»), que solo se entiende junto a su VTIMEZONE.
 *
 * Fyne hace lo mismo en `apps/fyne/calendario/importar.go`.
 */
import { icsCompleto } from './icsDescarga.js';
import { zonaDeWindows } from '@sytue/api-clients/zonas';

/** Un evento del fichero, listo para guardar. */
export interface EventoDeFichero {
  uid: string;
  titulo: string;
  ical: string;
}

/** Diez años de agenda pesan menos; más grande no es un calendario. */
export const MAX_ICS_IMPORTADO = 10 * 1024 * 1024;
export const MAX_EVENTOS_IMPORTADOS = 5000;

const SOBRAN = /^(?:ORGANIZER|ATTENDEE)[;:]/i;

/** Las líneas lógicas (RFC 5545 §3.1): cada una con sus continuaciones tal cual venían. */
function lineas(texto: string): string[] {
  const out: string[] = [];
  for (const l of texto.replace(/^\uFEFF/, '').split(/\r\n|\n|\r/)) {
    if (/^[ \t]/.test(l) && out.length) out[out.length - 1] += `\r\n${l}`;
    else if (l) out.push(l);
  }
  return out;
}

const desplegada = (l: string): string => l.replace(/\r\n[ \t]/g, '');

/** Una fecha del evento hasta su TZID (1), que va entre comillas (2) o no (3). */
const ZONA =
  /^((?:DTSTART|DTEND|RECURRENCE-ID|EXDATE|RDATE)(?:;[^=;:"]+=(?:"[^"]*"|[^";:])*)*?;TZID=)(?:"([^"]*)"|([^";:]*))/i;

/**
 * La línea con el TZID de Windows de una fecha cambiado por su IANA, plegada a 75. Las
 * demás, y las de una zona que no se conoce, tal cual.
 */
function conZonaIana(l: string): string {
  const plana = desplegada(l);
  const m = ZONA.exec(plana);
  const iana = zonaDeWindows((m?.[2] ?? m?.[3] ?? '').trim());
  if (!m || !iana) return l;
  const nueva = m[1]! + iana + plana.slice(m[0].length);
  return nueva.match(/^.{1,75}|.{1,74}/g)!.join('\r\n ');
}

/**
 * Los bloques BEGIN:X…END:X de `nombre` que hay en `ls`, con todo lo de dentro. Uno sin
 * cerrar (un fichero cortado) no se cuenta.
 */
function bloques(ls: readonly string[], nombre: string): string[][] {
  const out: string[][] = [];
  let actual: string[] | null = null;
  for (const l of ls) {
    const s = l.trimEnd().toUpperCase();
    if (s === `BEGIN:${nombre}`) actual = [];
    actual?.push(l);
    if (s === `END:${nombre}` && actual) {
      out.push(actual);
      actual = null;
    }
  }
  return out;
}

/** El valor de una propiedad del propio VEVENT, no la de una VALARM de dentro. */
function valor(vevent: readonly string[], propiedad: string): string | undefined {
  const re = new RegExp(`^${propiedad}(?:;[^:]*)?:(.*)$`, 'i');
  for (const l of vevent) {
    if (/^BEGIN:VALARM/i.test(l)) return undefined;
    const m = re.exec(desplegada(l));
    if (m) return m[1]!.trim();
  }
  return undefined;
}

/**
 * El VEVENT sin a quién avisar —ni personas invitadas, ni avisos por correo— y con sus
 * fechas en zonas IANA.
 */
function sinCorreos(vevent: readonly string[]): string[] {
  const porCorreo = bloques(vevent, 'VALARM').filter((a) =>
    a.some((l) => /^ACTION:EMAIL\s*$/i.test(desplegada(l))),
  );
  const fuera = new Set(porCorreo.flat());
  return vevent.filter((l) => !SOBRAN.test(l) && !fuera.has(l)).map(conZonaIana);
}

/** Los eventos de un .ics, uno por UID. Vacío si no es un calendario o no trae ninguno. */
export function eventosDeFichero(texto: string): EventoDeFichero[] {
  const ls = lineas(texto);
  const zonas = new Map(
    bloques(ls, 'VTIMEZONE').map((z) => {
      const id = z.map((l) => /^TZID(?:;[^:]*)?:(.*)$/i.exec(desplegada(l))?.[1]).find(Boolean);
      return [id?.trim() ?? '', z.join('\r\n')] as const;
    }),
  );
  const porUid = new Map<string, string[][]>();
  for (const bruto of bloques(ls, 'VEVENT')) {
    const vevent = sinCorreos(bruto);
    let uid = valor(vevent, 'UID');
    if (!uid) {
      uid = `${crypto.randomUUID()}@calendar.sytue.eu`;
      vevent.splice(1, 0, `UID:${uid}`);
    }
    porUid.set(uid, [...(porUid.get(uid) ?? []), vevent]);
  }
  return [...porUid].slice(0, MAX_EVENTOS_IMPORTADOS).map(([uid, vevents]) => {
    const cuerpo = vevents.map((v) => v.join('\r\n')).join('\r\n');
    // La de Windows ya no la nombra nadie: sus fechas han pasado a IANA.
    const usadas = [...zonas].filter(
      ([id]) => id && !zonaDeWindows(id) && desplegada(cuerpo).includes(id),
    );
    // La serie va delante de sus excepciones, y su título es el del recurso.
    const maestro = vevents.find((v) => valor(v, 'RECURRENCE-ID') === undefined) ?? vevents[0]!;
    return {
      uid,
      titulo: (valor(maestro, 'SUMMARY') ?? '').replace(/\\([,;\\])/g, '$1'),
      ical: icsCompleto([...usadas.map(([, z]) => z), cuerpo].join('\r\n')),
    };
  });
}
