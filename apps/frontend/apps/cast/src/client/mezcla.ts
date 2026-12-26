/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que se graba, en un solo flujo: `MediaRecorder` solo guarda una imagen y un sonido.
 * La cámara va en la esquina de la pantalla compartida, y el micrófono sumado al sonido
 * de esa pantalla.
 */
import type { Abiertas } from './useFuentes.js';

/** La cámara ocupa un quinto del ancho, con un margen de un cincuentavo. */
export function sitioDeCamara(
  ancho: number,
  alto: number,
  camAncho: number,
  camAlto: number,
): { x: number; y: number; w: number; h: number } {
  const margen = Math.round(ancho / 50);
  const w = Math.round(ancho / 5);
  const h = Math.round((w * (camAlto || 9)) / (camAncho || 16));
  return { x: ancho - w - margen, y: alto - h - margen, w, h };
}

function reproducir(pista: MediaStreamTrack): HTMLVideoElement {
  const v = document.createElement('video');
  v.muted = true;
  v.srcObject = new MediaStream([pista]);
  void v.play();
  return v;
}

/** El flujo que se graba y cómo desmontar lo que se montó para hacerlo. */
export function mezclar(a: Abiertas): { flujo: MediaStream; cerrar: () => void } {
  const cierres: (() => void)[] = [];
  const pistas: MediaStreamTrack[] = [];

  if (a.pantalla && a.camara) {
    const fondo = reproducir(a.pantalla);
    const cara = reproducir(a.camara);
    const lienzo = document.createElement('canvas');
    const { width = 1920, height = 1080 } = a.pantalla.getSettings();
    lienzo.width = width;
    lienzo.height = height;
    const ctx = lienzo.getContext('2d')!;
    const latido = new Worker(new URL('./latido.worker.ts', import.meta.url), { type: 'module' });
    latido.onmessage = () => {
      // La ventana compartida puede cambiar de tamaño: se encaja sin deformarla.
      const escala = Math.min(
        width / (fondo.videoWidth || width),
        height / (fondo.videoHeight || height),
      );
      const w = (fondo.videoWidth || width) * escala;
      const h = (fondo.videoHeight || height) * escala;
      ctx.fillStyle = '#000';
      ctx.fillRect(0, 0, width, height);
      ctx.drawImage(fondo, (width - w) / 2, (height - h) / 2, w, h);
      const s = sitioDeCamara(width, height, cara.videoWidth, cara.videoHeight);
      ctx.drawImage(cara, s.x, s.y, s.w, s.h);
    };
    pistas.push(...lienzo.captureStream(30).getVideoTracks());
    cierres.push(() => {
      latido.terminate();
      fondo.srcObject = null;
      cara.srcObject = null;
    });
  } else {
    const unica = a.pantalla ?? a.camara;
    if (unica) pistas.push(unica);
  }

  if (a.micro && a.sonido) {
    const audio = new AudioContext();
    const salida = audio.createMediaStreamDestination();
    for (const p of [a.micro, a.sonido]) {
      audio.createMediaStreamSource(new MediaStream([p])).connect(salida);
    }
    pistas.push(...salida.stream.getAudioTracks());
    cierres.push(() => void audio.close());
  } else {
    const unico = a.micro ?? a.sonido;
    if (unico) pistas.push(unico);
  }

  return { flujo: new MediaStream(pistas), cerrar: () => cierres.forEach((f) => f()) };
}
