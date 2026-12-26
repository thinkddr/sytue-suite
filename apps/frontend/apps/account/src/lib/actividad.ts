/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La actividad de la cuenta, por grupos, con las IP que no habían salido antes y como CSV.
 */
import { csvCell } from '@sytue/config/csv';

export interface Suceso {
  id: number;
  kind: string;
  at: string;
  ip?: string;
}

export const GRUPOS = [
  'entradas',
  'credenciales',
  'dos_pasos',
  'apps',
  'equipos',
  'otros',
] as const;
export type Grupo = (typeof GRUPOS)[number];

const GRUPO: Record<string, Grupo> = {
  signin: 'entradas',
  signin_locked: 'entradas',
  password_changed: 'credenciales',
  recovery_changed: 'credenciales',
  username_changed: 'credenciales',
  mfa_enabled: 'dos_pasos',
  mfa_disabled: 'dos_pasos',
  recovery_codes: 'dos_pasos',
  passkey_added: 'dos_pasos',
  passkey_removed: 'dos_pasos',
  passkey_renamed: 'dos_pasos',
  app_password_created: 'apps',
  app_password_revoked: 'apps',
  sessions_closed: 'equipos',
  device_trusted: 'equipos',
  device_removed: 'equipos',
};

/** El grupo de una clase; una que aún no se conoce va a «otros»: filtrar no la esconde. */
export function grupoDe(kind: string): Grupo {
  return Object.hasOwn(GRUPO, kind) ? (GRUPO[kind] as Grupo) : 'otros';
}

/** Los grupos que hay de verdad en la lista, en su orden y con cuántos lleva cada uno. */
export function gruposPresentes(sucesos: readonly Suceso[]): { grupo: Grupo; cuantos: number }[] {
  return GRUPOS.map((grupo) => ({
    grupo,
    cuantos: sucesos.filter((s) => grupoDe(s.kind) === grupo).length,
  })).filter((g) => g.cuantos > 0);
}

/**
 * La red de una dirección, para comparar: en IPv6 los primeros 64 bits. Un móvil o un
 * portátil cambian los otros 64 cada pocas horas por privacidad, y compararlos enteros
 * señalaría cada entrada desde la propia casa.
 */
export function redDe(ip: string): string {
  if (!ip.includes(':')) return ip;
  // Una IPv4 escrita como IPv6 (`::ffff:1.2.3.4`) es la IPv4.
  const v4 = /^::ffff:(\d+\.\d+\.\d+\.\d+)$/i.exec(ip)?.[1];
  if (v4) return v4;
  const [antes = '', despues] = ip.toLowerCase().split('%')[0]!.split('::');
  const izquierda = antes.split(':').filter(Boolean);
  const derecha = (despues ?? '').split(':').filter(Boolean);
  const huecos = despues === undefined ? 0 : Math.max(0, 8 - izquierda.length - derecha.length);
  return [...izquierda, ...Array.from({ length: huecos }, () => '0'), ...derecha]
    .slice(0, 4)
    .map((g) => g.replace(/^0+(?=.)/, ''))
    .join(':');
}

/**
 * Los inicios de sesión desde una dirección que no sale en ningún suceso MÁS ANTIGUO de la
 * lista. Es lo único que se puede afirmar: la lista son 90 días y 50 sucesos, y una IP
 * cambia por estar de viaje o porque la compañía la renueva. Sin nada más antiguo con que
 * comparar no se marca ninguno: el primero de la lista siempre sería «nuevo».
 */
export function entradasDesdeIpNueva(sucesos: readonly Suceso[]): Set<number> {
  const nuevas = new Set<number>();
  const vistas = new Set<string>();
  // El orden es el de la fecha, no el de llegada; con una fecha ilegible, el de llegada.
  const antiguosPrimero = [...sucesos]
    .reverse()
    .sort((a, b) => Date.parse(a.at) - Date.parse(b.at) || 0);
  for (const s of antiguosPrimero) {
    if (!s.ip) continue;
    const red = redDe(s.ip);
    if (s.kind === 'signin' && vistas.size > 0 && !vistas.has(red)) nuevas.add(s.id);
    vistas.add(red);
  }
  return nuevas;
}

/**
 * Fecha, suceso e IP, y nada más: es lo que dice la nota que hay junto al botón. La fecha
 * va en ISO 8601 y UTC para que una hoja de cálculo la ordene. Con la marca de orden de
 * bytes, que es lo que hace que Excel lea bien las tildes.
 */
export function csvDeActividad(
  cabecera: readonly [string, string, string],
  sucesos: readonly Suceso[],
  rotulo: (kind: string) => string,
): string {
  const fecha = (iso: string): string => {
    const d = new Date(iso);
    return Number.isNaN(d.getTime()) ? iso : d.toISOString();
  };
  const filas = sucesos.map((s) => [fecha(s.at), rotulo(s.kind), s.ip ?? '']);
  return `\uFEFF${[cabecera, ...filas].map((f) => `${f.map(csvCell).join(',')}\r\n`).join('')}`;
}
