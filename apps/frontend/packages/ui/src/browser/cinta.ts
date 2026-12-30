/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Grabar un `MediaStream` en este equipo con el `MediaRecorder` del navegador: el mensaje
 * de voz de Rooms, la grabación de pantalla y cámara de Cast y la narración de Diapos.
 *
 * El flujo pasa a ser de la cinta, y la cinta lo SUELTA siempre —cámara, micrófono y
 * pantalla—: al terminar, al descartar, si no llega a arrancar y si falla a medias. Que
 * lo hiciera cada llamante es como se queda encendida una luz de cámara.
 */
export interface Cinta {
  /** Para, suelta los dispositivos y entrega lo grabado, en el formato del navegador. */
  terminar: () => Promise<Blob>;
  /** Para, suelta y lo tira. */
  descartar: () => void;
  /** Deja de grabar sin parar: lo que pase hasta `seguir` no queda. */
  pausar: () => void;
  seguir: () => void;
}

export interface OpcionesDeCinta {
  /** Las de `MediaRecorder`: el formato y los ritmos. */
  grabadora?: MediaRecorderOptions;
  /** Cada cuánto entrega un trozo (ms); sin él, todo al final. */
  cada?: number;
  /** Los bytes que van, a cada trozo: para un tope de tamaño. */
  alCrecer?: (bytes: number) => void;
  /** Se paró sola: se dejó de compartir la pantalla, o se desenchufó el micrófono. */
  alPararSola?: () => void;
}

export function grabarFlujo(flujo: MediaStream, o: OpcionesDeCinta = {}): Cinta {
  let suelto = false;
  const soltar = (): void => {
    if (suelto) return;
    suelto = true;
    flujo.getTracks().forEach((p) => p.stop());
  };
  const trozos: Blob[] = [];
  let bytes = 0;
  let pedida = false;
  let cinta: MediaRecorder;
  try {
    cinta = new MediaRecorder(flujo, o.grabadora);
    cinta.addEventListener('dataavailable', (e) => {
      trozos.push(e.data);
      bytes += e.data.size;
      if (!pedida) o.alCrecer?.(bytes);
    });
    cinta.addEventListener('stop', () => {
      soltar();
      if (!pedida) o.alPararSola?.();
    });
    cinta.start(o.cada);
  } catch (error) {
    soltar();
    throw error;
  }
  return {
    async terminar() {
      pedida = true;
      // Si ya se había parado sola no hay `stop` que esperar.
      if (cinta.state !== 'inactive') {
        const parada = new Promise<void>((listo) => {
          cinta.addEventListener('stop', () => listo(), { once: true });
        });
        cinta.stop();
        await parada;
      }
      soltar();
      return new Blob(trozos, { type: cinta.mimeType });
    },
    descartar() {
      pedida = true;
      if (cinta.state !== 'inactive') cinta.stop();
      soltar();
    },
    // En otro estado `MediaRecorder` lanza, y no hay nada que pausar ni que seguir.
    pausar() {
      if (cinta.state === 'recording') cinta.pause();
    },
    seguir() {
      if (cinta.state === 'paused') cinta.resume();
    },
  };
}
