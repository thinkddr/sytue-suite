/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El nivel del micrófono, medido en este equipo. En Rooms, la previa de la llamada, el
 * aviso de «estás silenciado» y la grabadora de voz; en Cast, la antesala de emitir y de
 * grabar. Solo saca un número; el sonido no se guarda ni sale de aquí.
 */

/** Mide de 0 a 1, cada 50 ms, hasta que se llama a lo que devuelve. */
export function medirNivel(flujo: MediaStream, alMedir: (nivel: number) => void): () => void {
  if (typeof AudioContext !== 'function') return () => undefined;
  const ctx = new AudioContext();
  const analizador = ctx.createAnalyser();
  analizador.fftSize = 512;
  ctx.createMediaStreamSource(flujo).connect(analizador);
  const datos = new Uint8Array(analizador.frequencyBinCount);
  // Un reloj y no `requestAnimationFrame`, que se para con la pestaña detrás: hablando de
  // lo que hay en otra ventana es cuando más se olvida que se está silenciado.
  const reloj = window.setInterval(() => {
    analizador.getByteTimeDomainData(datos);
    let pico = 0;
    for (const v of datos) pico = Math.max(pico, Math.abs(v - 128));
    alMedir(Math.min(1, pico / 64));
  }, 50);
  return () => {
    window.clearInterval(reloj);
    void ctx.close();
  };
}
