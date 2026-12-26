/* SPDX-License-Identifier: Apache-2.0 */
/**
 * Dentro de una llamada: las teclas, el reloj y el aviso de «estás silenciado».
 *
 * Gemelo en Fyne: enllamada.go, con los mismos casos (testdata/compartido.json).
 */

/** Ajustes de este navegador (`local.ts`). */
export const CLAVE_AVISO_SILENCIADO = 'aviso-silenciado';
export const CLAVE_PULSAR_HABLAR = 'pulsar-para-hablar';

export type AccionDeLlamada = 'micro' | 'camara' | 'mano';

export interface TeclaDeLlamada {
  key: string;
  ctrlKey: boolean;
  metaKey: boolean;
  altKey: boolean;
  repeat: boolean;
}

/** M, V y H a secas. Con un modificador la tecla es del navegador o del sistema. */
export function accionDeTecla(e: TeclaDeLlamada): AccionDeLlamada | null {
  if (e.ctrlKey || e.metaKey || e.altKey || e.repeat) return null;
  switch (e.key.toLowerCase()) {
    case 'm':
      return 'micro';
    case 'v':
      return 'camara';
    case 'h':
      return 'mano';
    default:
      return null;
  }
}

/** `4:05`, `1:02:09`: lo que lleva la llamada. */
export function relojDeLlamada(segundos: number): string {
  const s = Math.max(0, Math.floor(segundos));
  const dos = (n: number): string => String(n).padStart(2, '0');
  const h = Math.floor(s / 3600);
  const m = Math.floor((s % 3600) / 60);
  return h > 0 ? `${h}:${dos(m)}:${dos(s % 60)}` : `${m}:${dos(s % 60)}`;
}

/** Nivel (0-1) desde el que se da por hecho que alguien habla y no que teclea lejos. */
const NIVEL_VOZ = 0.12;
/** Lo que hay que hablar para avisar, lo que se enseña el aviso y cada cuánto se repite. */
const HABLANDO_MS = 400;
const PAUSA_MS = 300;
const VISIBLE_MS = 5000;
const CADA_MS = 30_000;

/** Lo que recuerda el aviso entre dos medidas del micrófono. */
export interface EstadoSilenciado {
  desde: number | null;
  ultimaVoz: number;
  avisado: number | null;
}

export const SILENCIADO_INICIAL: Readonly<EstadoSilenciado> = Object.freeze({
  desde: null,
  ultimaVoz: 0,
  avisado: null,
});

/** Una medida más: el estado siguiente y si el aviso está a la vista. */
export function medirSilenciado(
  e: Readonly<EstadoSilenciado>,
  nivel: number,
  ahora: number,
): { estado: EstadoSilenciado; avisa: boolean } {
  let { desde, ultimaVoz, avisado } = e;
  if (nivel >= NIVEL_VOZ) {
    desde ??= ahora;
    ultimaVoz = ahora;
  } else if (ahora - ultimaVoz > PAUSA_MS) {
    desde = null;
  }
  if (
    desde !== null &&
    ahora - desde >= HABLANDO_MS &&
    (avisado === null || ahora - avisado >= CADA_MS)
  ) {
    avisado = ahora;
  }
  return {
    estado: { desde, ultimaVoz, avisado },
    avisa: avisado !== null && ahora - avisado < VISIBLE_MS,
  };
}
