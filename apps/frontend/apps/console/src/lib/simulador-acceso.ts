/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Qué harían las reglas de acceso ante una entrada concreta, y por qué. Es el
 * porte de `EvaluateAccess` (services/id/internal/domain/accesspolicy.go), que es
 * quien decide de verdad: aquí solo se enseña. Los casos de las dos pruebas salen
 * del MISMO JSON (`testdata/evaluate_access.json`), así que un cambio en el servicio
 * que no llegue aquí pone una de las dos en rojo.
 */
import type { AccessAction, AccessPolicy } from './types.js';

/** Lo que mira el servicio de una regla (sin fechas ni autoría). */
export type ReglaEvaluable = Omit<AccessPolicy, 'createdAt' | 'updatedAt'>;

export interface IntentoDeAcceso {
  userId: string;
  groupIds: readonly string[];
  ip: string;
  /** client_id de la aplicación; '' = no se sabe cuál es. */
  clientId: string;
  trustedDevice: boolean;
  now: Date;
}

/** La primera condición que hace que una regla no cuente. */
export type MotivoNoAplica =
  'desactivada' | 'exenta' | 'persona' | 'red' | 'app' | 'dispositivo' | 'horario';

export interface PasoDeRegla {
  regla: ReglaEvaluable;
  /** Ausente = la regla se cumple. */
  motivo?: MotivoNoAplica;
}

export interface ResultadoDeAcceso {
  accion: AccessAction;
  /** La regla que decide; null = ninguna restringe y se entra con normalidad. */
  decide: ReglaEvaluable | null;
  /** Todas, en el orden en que se miran. */
  pasos: PasoDeRegla[];
}

const SEVERIDAD: Record<AccessAction, number> = { allow: 0, require_mfa: 1, block: 2 };

export function evaluarAcceso(
  reglas: readonly ReglaEvaluable[],
  intento: IntentoDeAcceso,
): ResultadoDeAcceso {
  const ordenadas = [...reglas].sort((a, b) => a.priority - b.priority);
  let accion: AccessAction = 'allow';
  let decide: ReglaEvaluable | null = null;
  const pasos = ordenadas.map((regla): PasoDeRegla => {
    const motivo = porQueNoAplica(regla, intento);
    if (motivo) return { regla, motivo };
    // Solo si restringe MÁS: a igualdad se queda la primera, como en el servicio.
    if (SEVERIDAD[regla.action] > SEVERIDAD[accion]) {
      accion = regla.action;
      decide = regla;
    }
    return { regla };
  });
  return { accion, decide, pasos };
}

function porQueNoAplica(r: ReglaEvaluable, i: IntentoDeAcceso): MotivoNoAplica | undefined {
  if (!r.enabled) return 'desactivada';
  if (esta(r.excludeUsers, i.userId) || algunoEn(r.excludeGroups, i.groupIds)) return 'exenta';
  const paraTodos = r.includeUsers.length === 0 && r.includeGroups.length === 0;
  if (!paraTodos && !esta(r.includeUsers, i.userId) && !algunoEn(r.includeGroups, i.groupIds)) {
    return 'persona';
  }
  if (!casaRed(r, i.ip)) return 'red';
  if (r.clientIds.length > 0 && !esta(r.clientIds, i.clientId)) return 'app';
  if (r.requireTrustedDevice && i.trustedDevice) return 'dispositivo';
  if (!casaHorario(r, i.now)) return 'horario';
  return undefined;
}

const esta = (lista: readonly string[], v: string): boolean => v !== '' && lista.includes(v);

const algunoEn = (lista: readonly string[], valores: readonly string[]): boolean =>
  lista.some((x) => esta(valores, x));

/** Una IP que no se entiende no está en ningún rango: con «fuera de» sí aplica. */
function casaRed(r: ReglaEvaluable, ip: string): boolean {
  if (r.ipRanges.length === 0) return true;
  const dentro = r.ipRanges.some((rango) => ipEnRango(ip, rango));
  return r.ipNegate ? !dentro : dentro;
}

function casaHorario(r: ReglaEvaluable, ahora: Date): boolean {
  // `daysMask` es un campo de bits: el bit 0 es el domingo, como `getUTCDay`.
  if (r.daysMask !== 0 && (r.daysMask & (1 << ahora.getUTCDay())) === 0) return false;
  if (r.startMinute < 0 || r.endMinute < 0 || r.startMinute === r.endMinute) return true;
  const m = ahora.getUTCHours() * 60 + ahora.getUTCMinutes();
  return r.startMinute < r.endMinute
    ? m >= r.startMinute && m < r.endMinute
    : m >= r.startMinute || m < r.endMinute;
}

// --- Direcciones IP, con las reglas de `net/netip` ------------------------------

interface Ip {
  bits: 32 | 128;
  valor: bigint;
}

function leerV4(s: string): bigint | null {
  const partes = s.split('.');
  if (partes.length !== 4) return null;
  let valor = 0n;
  for (const p of partes) {
    // Sin ceros delante: `netip` los rechaza (en otros sitios significan octal).
    if (!/^(0|[1-9]\d{0,2})$/.test(p) || Number(p) > 255) return null;
    valor = (valor << 8n) | BigInt(p);
  }
  return valor;
}

/** Lee una dirección sin zona. `null` = no es una dirección. */
export function leerIp(s: string): Ip | null {
  if (!s.includes(':')) {
    const v4 = leerV4(s);
    return v4 === null ? null : { bits: 32, valor: v4 };
  }
  // La cola puede ir en notación IPv4 (`::ffff:10.0.0.1`): son sus dos últimos grupos.
  let texto = s;
  const ultimo = s.slice(s.lastIndexOf(':') + 1);
  if (ultimo.includes('.')) {
    const v4 = leerV4(ultimo);
    if (v4 === null) return null;
    texto = `${s.slice(0, s.length - ultimo.length)}${(v4 >> 16n).toString(16)}:${(v4 & 0xffffn).toString(16)}`;
  }
  const mitades = texto.split('::');
  if (mitades.length > 2) return null;
  const grupos = (parte: string) => (parte === '' ? [] : parte.split(':'));
  const antes = grupos(mitades[0] ?? '');
  const despues = grupos(mitades[1] ?? '');
  const faltan = 8 - antes.length - despues.length;
  if (mitades.length === 1 ? faltan !== 0 : faltan < 1) return null;
  const todos = [
    ...antes,
    ...Array<string>(mitades.length === 1 ? 0 : faltan).fill('0'),
    ...despues,
  ];
  let valor = 0n;
  for (const g of todos) {
    if (!/^[0-9a-f]{1,4}$/i.test(g)) return null;
    valor = (valor << 16n) | BigInt(`0x${g}`);
  }
  return { bits: 128, valor };
}

/** Si una IP cae en un rango CIDR. Las de una familia no están en los de la otra. */
export function ipEnRango(ip: string, cidr: string): boolean {
  const corte = cidr.lastIndexOf('/');
  const largo = cidr.slice(corte + 1);
  if (corte < 0 || !/^(0|[1-9]\d{0,2})$/.test(largo)) return false;
  const base = leerIp(cidr.slice(0, corte));
  const dir = leerIp(ip);
  if (!base || !dir || base.bits !== dir.bits || Number(largo) > base.bits) return false;
  const resto = BigInt(base.bits - Number(largo));
  return base.valor >> resto === dir.valor >> resto;
}
