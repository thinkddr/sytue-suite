/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El mensaje de estado propio («De vacaciones») con su caducidad («Quitar dentro de»).
 * Lo comparten el menú de cuenta de todas las apps y la cabecera de Sytue Rooms: es UN
 * estado, no dos.
 *
 * El Hub guarda la presencia lo que dura un latido (~45 s) y no sabe de caducidades: el
 * plazo lo lleva el dispositivo. Por eso aquí se recuerda el mensaje con su hora, quien
 * tenga una app abierta lo renueva, y si se cierra todo se va solo. Cada app web vive en
 * su propio dominio, así que cada una recuerda lo que se puso en ella.
 */

/** Opción de «Quitar dentro de» que se ofrece al fijar el mensaje. */
export type StatusExpiry = 'never' | '30m' | '1h' | 'today' | 'week';

/** Las opciones del menú, en orden; la etiqueta la pone quien pinta. */
export const EXPIRY_OPTIONS: readonly StatusExpiry[] = ['never', '30m', '1h', 'today', 'week'];

/** Lo que admite el Hub, en bytes; el campo corta en 100 caracteres. */
export const MAX_ESTADO_BYTES = 140;

/**
 * Instante (epoch ms) en que caduca según la opción, o null si «No quitar». «Hoy» es la
 * próxima medianoche LOCAL; «Esta semana», la del próximo lunes (fin de la semana laboral
 * europea). `setDate`/`setHours` respetan el huso y los cambios de hora.
 */
export function expiryAt(choice: StatusExpiry, now: number = Date.now()): number | null {
  switch (choice) {
    case 'never':
      return null;
    case '30m':
      return now + 30 * 60_000;
    case '1h':
      return now + 60 * 60_000;
    case 'today': {
      const end = new Date(now);
      end.setHours(24, 0, 0, 0);
      return end.getTime();
    }
    case 'week': {
      const end = new Date(now);
      end.setHours(24, 0, 0, 0);
      while (end.getDay() !== 1) end.setDate(end.getDate() + 1);
      return end.getTime();
    }
  }
}

/** El mensaje que se puso aquí; `caduca` null es «No quitar». */
export interface EstadoPropio {
  texto: string;
  caduca: number | null;
}

const clave = (sujeto: string): string => `sytue:estado:${sujeto}`;

/** El guardado por Rooms antes de compartirse; se lee una vez y se muda. */
const CLAVE_ANTERIOR = 'sytue-rooms:custom-status';

/** El mensaje guardado de esta persona, o null si no hay o ya caducó (y entonces lo borra). */
export function leerEstado(sujeto: string, now: number = Date.now()): EstadoPropio | null {
  try {
    const crudo = localStorage.getItem(clave(sujeto));
    if (crudo === null) return mudarAnterior(sujeto, now);
    const v = JSON.parse(crudo) as Partial<EstadoPropio> | null;
    const caduca = typeof v?.caduca === 'number' ? v.caduca : null;
    if (typeof v?.texto !== 'string' || !v.texto || (caduca !== null && now >= caduca)) {
      localStorage.removeItem(clave(sujeto));
      return null;
    }
    return { texto: v.texto, caduca };
  } catch {
    return null;
  }
}

function mudarAnterior(sujeto: string, now: number): EstadoPropio | null {
  const crudo = localStorage.getItem(CLAVE_ANTERIOR);
  if (crudo === null) return null;
  localStorage.removeItem(CLAVE_ANTERIOR);
  const v = JSON.parse(crudo) as { status?: unknown; expiresAt?: unknown } | null;
  if (typeof v?.status !== 'string' || !v.status) return null;
  const caduca = typeof v.expiresAt === 'number' ? v.expiresAt : null;
  localStorage.setItem(clave(sujeto), JSON.stringify({ texto: v.status, caduca }));
  return leerEstado(sujeto, now);
}

/** Guarda el mensaje de esta persona; null (o vacío) lo quita. */
export function guardarEstado(sujeto: string, estado: EstadoPropio | null): void {
  try {
    if (!estado?.texto) localStorage.removeItem(clave(sujeto));
    else localStorage.setItem(clave(sujeto), JSON.stringify(estado));
  } catch {
    // Sin almacenamiento, el mensaje vive lo que dure la página.
  }
}

/** La presencia propia tal y como la ve el Hub ahora; `viva` es que hay una sin caducar. */
export interface PresenciaViva {
  viva: boolean;
  mensaje: string;
}

/** Lo último que mandó esta página; `adoptado` es que no se puso aquí. */
export interface EstadoAnunciado {
  texto: string;
  adoptado: boolean;
}

/**
 * Qué mensaje mandar en el próximo latido, con los mismos casos que la nativa
 * (`apps/fyne/sesion/testdata/estado.json`); `vivo` null es que no se ha podido preguntar. Sin esto cada app publicaba el suyo —casi
 * siempre vacío— y borraba el que se hubiera puesto en otra.
 *
 * - En el primero (`previo` null) manda el que se puso aquí; si no hay, el que esté vivo,
 *   que lo puso otra app y no hay que pisarlo.
 * - Después, si lo vivo ya no es lo último que mandó esta página, lo ha cambiado —o
 *   quitado— la persona en otro sitio: se adopta y el de aquí se olvida.
 * - Uno adoptado se renueva mientras siga vivo y se va con quien lo puso, que es quien
 *   sabe cuándo caduca. Uno propio que ya caducó llega aquí como `propio` null.
 */
export function decidirEstado(
  vivo: PresenciaViva | null,
  propio: EstadoPropio | null,
  previo: EstadoAnunciado | null,
): EstadoAnunciado & { olvidar: boolean } {
  // Sin poder preguntar, el que se puso en otra app se queda como estaba.
  if (!vivo && !propio && previo?.adoptado) return { ...previo, olvidar: false };
  const cambiado =
    previo !== null &&
    vivo?.viva === true &&
    vivo.mensaje !== previo.texto &&
    vivo.mensaje !== propio?.texto; // otra pestaña de esta misma app: sigue siendo de aquí
  if (propio && !cambiado) return { texto: propio.texto, adoptado: false, olvidar: false };
  if (vivo?.viva && (previo === null || cambiado || previo.adoptado)) {
    return { texto: vivo.mensaje, adoptado: vivo.mensaje !== '', olvidar: cambiado };
  }
  return { texto: '', adoptado: false, olvidar: false };
}

/** Lo que recorta el Hub: 140 bytes, sin partir un emoji. */
export function recortarEstado(texto: string): string {
  const codificador = new TextEncoder();
  let bytes = 0;
  let salida = '';
  for (const c of texto.trim()) {
    bytes += codificador.encode(c).length;
    if (bytes > MAX_ESTADO_BYTES) break;
    salida += c;
  }
  return salida;
}

/**
 * Aviso dentro de la página de que la persona ha cambiado su estado: en Rooms el menú de
 * cuenta y la cabecera enseñan lo mismo, y el que late tiene que enterarse.
 */
export const EVENTO_ESTADO = 'sytue:estado';

export interface CambioDeEstado {
  presencia: 'online' | 'away' | 'dnd' | 'offline';
  texto: string;
}

export function anunciarEstado(cambio: CambioDeEstado): void {
  if (typeof document === 'undefined') return;
  document.dispatchEvent(new CustomEvent(EVENTO_ESTADO, { detail: cambio }));
}
