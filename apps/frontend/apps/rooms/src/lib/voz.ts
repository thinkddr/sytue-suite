/* SPDX-License-Identifier: Apache-2.0 */
/**
 * Mensajes de voz. Lo grabado viaja como un adjunto normal, en WAV PCM de 16 bits, mono y a
 * 16 kHz: es lo único que reproducen todos los navegadores y la app nativa sin un códec, y
 * una versión sin actualizar lo enseña como el fichero de audio que es.
 *
 * Gemelo en Fyne: voz.go, con los mismos casos (testdata/compartido.json).
 */
export const MUESTREO_VOZ = 16_000;
export const TIPO_VOZ = 'audio/wav';
/** Cinco minutos: unos 10 MB. */
export const TOPE_VOZ_S = 300;

/** El fichero WAV de esas muestras (cabecera de 44 bytes y el PCM en little-endian). */
export function wavDe(pcm: Int16Array, muestreo = MUESTREO_VOZ): Uint8Array<ArrayBuffer> {
  const bytes = new Uint8Array(44 + pcm.length * 2);
  const v = new DataView(bytes.buffer);
  const texto = (en: number, s: string): void => {
    for (let i = 0; i < s.length; i++) v.setUint8(en + i, s.charCodeAt(i));
  };
  texto(0, 'RIFF');
  v.setUint32(4, 36 + pcm.length * 2, true);
  texto(8, 'WAVEfmt ');
  v.setUint32(16, 16, true);
  v.setUint16(20, 1, true); // PCM
  v.setUint16(22, 1, true); // mono
  v.setUint32(24, muestreo, true);
  v.setUint32(28, muestreo * 2, true);
  v.setUint16(32, 2, true);
  v.setUint16(34, 16, true);
  texto(36, 'data');
  v.setUint32(40, pcm.length * 2, true);
  for (let i = 0; i < pcm.length; i++) v.setInt16(44 + i * 2, pcm[i]!, true);
  return bytes;
}

/** De coma flotante (-1…1) a 16 bits, recortando lo que se salga. */
export function aPcm16(f: Float32Array): Int16Array {
  return Int16Array.from(f, (x) => Math.round(Math.min(1, Math.max(-1, x)) * 32_767));
}

/** `audio-2026-12-22-0905.wav`: «audio» se entiende igual en casi todos los idiomas de la suite, y el nombre lo ve quien lo recibe. */
export function nombreDeVoz(d: Date): string {
  const dos = (n: number): string => String(n).padStart(2, '0');
  return `audio-${d.getFullYear()}-${dos(d.getMonth() + 1)}-${dos(d.getDate())}-${dos(d.getHours())}${dos(d.getMinutes())}.wav`;
}
