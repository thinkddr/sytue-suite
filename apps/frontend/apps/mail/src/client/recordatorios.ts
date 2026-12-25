/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que hay que leer del buzón para enseñar lo guardado en el dispositivo: los hilos
 * fijados que no venían en la primera página y los envíos que siguen sin respuesta. Se lee
 * con el API del buzón abierto, así que con la bóveda no sale nada de este dispositivo.
 */
import type { EmailSummary } from '@sytue/api-clients';
import type { EmailChange } from './mailApi.js';
import {
  contestado,
  recordatoriosVencidos,
  vencidos,
  type Recordatorio,
  type Seguimiento,
} from './enElDispositivo.js';

type LeerHilo = (hilo: string) => Promise<{ emails: EmailChange[] }>;

/**
 * Los mensajes de Recibidos de cada hilo fijado que no está en `lista`, y los hilos que ya
 * no tienen ninguno ahí (se archivaron): fijar es para Recibidos, y dejarlos apuntados
 * gastaría el tope con filas que no se ven. Uno que no se puede leer se queda como está.
 */
export async function fijadasQueFaltan(
  fijadas: readonly string[],
  lista: readonly EmailSummary[],
  entradaId: string,
  leer: LeerHilo,
): Promise<{ mensajes: EmailChange[]; sobran: string[] }> {
  const presentes = new Set(lista.map((e) => e.threadId));
  const mensajes: EmailChange[] = [];
  const sobran: string[] = [];
  for (const hilo of fijadas) {
    if (presentes.has(hilo)) continue;
    const leido = await leer(hilo).catch(() => null);
    if (!leido) continue;
    const suyos = leido.emails.filter((e) => e.mailboxId === entradaId);
    if (suyos.length > 0) mensajes.push(...suyos);
    else sobran.push(hilo);
  }
  return { mensajes, sobran };
}

/** Quién escribió cada mensaje y cuándo: lo que decide si alguien contestó. */
export const comoMensajes = (emails: readonly EmailSummary[]): { de: string; fecha: string }[] =>
  emails.map((e) => ({ de: e.from[0]?.email ?? '', fecha: e.receivedAt }));

/** Un envío sin respuesta, como se enseña. */
export interface AvisoDeRespuesta extends Seguimiento {
  asunto: string;
}

/**
 * Los seguimientos cuyo plazo pasó y siguen sin respuesta, y los que ya se pueden olvidar:
 * alguien contestó, o la conversación ya no está.
 */
export async function sinRespuesta(
  seguimientos: readonly Seguimiento[],
  propias: readonly string[],
  ahora: number,
  leer: LeerHilo,
): Promise<{ avisos: AvisoDeRespuesta[]; sobran: string[] }> {
  const avisos: AvisoDeRespuesta[] = [];
  const sobran: string[] = [];
  for (const s of vencidos(seguimientos, ahora)) {
    const leido = await leer(s.hilo).catch(() => null);
    if (!leido) continue;
    const [ultimo] = leido.emails;
    if (!ultimo || contestado(s, comoMensajes(leido.emails), propias)) sobran.push(s.hilo);
    else avisos.push({ ...s, asunto: ultimo.subject });
  }
  return { avisos, sobran };
}

/** Un recordatorio cuya fecha llegó, como se enseña. */
export interface AvisoDeRecordatorio extends Recordatorio {
  asunto: string;
}

/** Los recordatorios que ya tocan, y los de hilos que ya no existen, que se olvidan. */
export async function recordatoriosPorVer(
  recordatorios: readonly Recordatorio[],
  ahora: number,
  leer: LeerHilo,
): Promise<{ avisos: AvisoDeRecordatorio[]; sobran: string[] }> {
  const avisos: AvisoDeRecordatorio[] = [];
  const sobran: string[] = [];
  for (const r of recordatoriosVencidos(recordatorios, ahora)) {
    const leido = await leer(r.hilo).catch(() => null);
    if (!leido) continue;
    const [ultimo] = leido.emails;
    if (ultimo) avisos.push({ ...r, asunto: ultimo.subject });
    else sobran.push(r.hilo);
  }
  return { avisos, sobran };
}
