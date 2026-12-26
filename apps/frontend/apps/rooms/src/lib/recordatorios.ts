/* SPDX-License-Identifier: Apache-2.0 */
/**
 * «Recordarme este mensaje»: un aviso en este navegador a la hora elegida.
 *
 * Se guarda solo DÓNDE está el mensaje y cuándo avisar, nunca lo que dice: el aviso lleva
 * hasta él y es el historial, ya descifrado, quien lo enseña. El servicio no se entera, y
 * por eso solo avisa con Rooms abierta: lo que venció cerrada sale al volver a abrirla.
 *
 * Gemelo en Fyne: recordatorios.go, con los mismos casos (testdata/compartido.json).
 */
import { leerLocal, ponerLocal } from './local.js';
import { schedulePresets } from './schedule.js';

export interface Recordatorio {
  /** El canal, el mensaje y el instante (epoch ms). */
  canal: string;
  mensaje: string;
  cuando: number;
}

export const CLAVE_RECORDATORIOS = 'recordatorios';
export const SIN_RECORDATORIOS: readonly Recordatorio[] = Object.freeze([]);
const HORA = 3_600_000;

export interface OpcionDeRecordatorio {
  key: 'remind.in1h' | 'remind.in3h' | 'schedule.tomorrow' | 'schedule.monday';
  at: number;
}

/** Cuándo se puede pedir: en una hora, en tres, mañana y el lunes a las 9. */
export function opcionesDeRecordatorio(ahora: number = Date.now()): OpcionDeRecordatorio[] {
  return [
    { key: 'remind.in1h', at: ahora + HORA },
    { key: 'remind.in3h', at: ahora + 3 * HORA },
    ...schedulePresets(ahora).map(({ key, at }) => ({ key, at })),
  ];
}

/** Uno por mensaje, por orden de hora: pedirlo otra vez lo cambia de hora. */
export function conRecordatorio(
  lista: readonly Recordatorio[],
  nuevo: Recordatorio,
): Recordatorio[] {
  return [...sinRecordatorio(lista, nuevo.mensaje), nuevo].sort((a, b) => a.cuando - b.cuando);
}

export function sinRecordatorio(lista: readonly Recordatorio[], mensaje: string): Recordatorio[] {
  return lista.filter((r) => r.mensaje !== mensaje);
}

/** Los que ya toca avisar y los que siguen esperando. */
export function repartir(
  lista: readonly Recordatorio[],
  ahora: number,
): { vencidos: Recordatorio[]; quedan: Recordatorio[] } {
  return {
    vencidos: lista.filter((r) => r.cuando <= ahora),
    quedan: lista.filter((r) => r.cuando > ahora),
  };
}

/** Lo guardado, descartando lo que no tenga su forma. */
export function leerRecordatorios(): Recordatorio[] {
  const v = leerLocal<unknown>(CLAVE_RECORDATORIOS, SIN_RECORDATORIOS);
  if (!Array.isArray(v)) return [];
  return (v as Partial<Recordatorio>[]).filter(
    (r): r is Recordatorio =>
      typeof r?.canal === 'string' && typeof r.mensaje === 'string' && typeof r.cuando === 'number',
  );
}

export function guardarRecordatorios(lista: readonly Recordatorio[]): void {
  ponerLocal(CLAVE_RECORDATORIOS, lista);
}
