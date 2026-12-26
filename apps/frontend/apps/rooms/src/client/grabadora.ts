/* SPDX-License-Identifier: Apache-2.0 */
/**
 * Graba un mensaje de voz y lo deja en WAV (`lib/voz.ts`). El micrófono se abre al empezar
 * y lo suelta la cinta común al terminar o descartar, pase lo que pase con la conversión.
 */
import { grabarFlujo } from '@sytue/ui/browser/cinta';
import { aPcm16, MUESTREO_VOZ, nombreDeVoz, TIPO_VOZ, wavDe } from '../lib/voz.js';

export interface Grabacion {
  readonly flujo: MediaStream;
  /** Para, suelta el micrófono y entrega el fichero. */
  terminar: () => Promise<File>;
  /** Para y lo tira. */
  descartar: () => void;
}

/** ¿Este navegador puede grabar? */
export const puedeGrabar = (): boolean =>
  typeof MediaRecorder === 'function' &&
  typeof OfflineAudioContext === 'function' &&
  typeof navigator.mediaDevices?.getUserMedia === 'function';

export async function empezarAGrabar(): Promise<Grabacion> {
  const flujo = await navigator.mediaDevices.getUserMedia({ audio: true });
  const cinta = grabarFlujo(flujo);
  const desde = new Date();
  return {
    flujo,
    terminar: async () => aWav(await cinta.terminar(), desde),
    descartar: cinta.descartar,
  };
}

/** Lo grabado —en el formato de cada navegador— a WAV mono de 16 kHz. */
async function aWav(crudo: Blob, desde: Date): Promise<File> {
  // El contexto fija el muestreo: al descodificar ya remuestrea.
  const audio = await new OfflineAudioContext(1, 1, MUESTREO_VOZ).decodeAudioData(
    await crudo.arrayBuffer(),
  );
  const mezcla = new Float32Array(audio.length);
  for (let c = 0; c < audio.numberOfChannels; c++) {
    const canal = audio.getChannelData(c);
    for (let i = 0; i < mezcla.length; i++) mezcla[i]! += canal[i]! / audio.numberOfChannels;
  }
  if (mezcla.length === 0) throw new Error('empty');
  return new File([wavDe(aPcm16(mezcla))], nombreDeVoz(desde), { type: TIPO_VOZ });
}
