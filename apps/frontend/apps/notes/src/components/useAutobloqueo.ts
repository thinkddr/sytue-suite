/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * «Bloquear por inactividad»: pasados los minutos sin teclas, clics, toques ni
 * desplazamiento, llama a `bloquear`. Compara la HORA de lo último, no cuenta: con el equipo
 * suspendido o la pestaña en segundo plano los temporizadores se paran y la hora no.
 */
import { useEffect } from 'preact/hooks';
import { useUltimo } from '@sytue/ui';

/** Si no se ha podido (sin red, un conflicto, algo a medias), se vuelve a intentar. */
const REINTENTO = 60_000;
const SENALES = ['keydown', 'pointerdown', 'touchstart', 'wheel', 'scroll'] as const;

export function useAutobloqueo(
  /** 0 si no hay nada que bloquear o no se quiere. */
  minutos: number,
  /** Guarda lo pendiente y bloquea; `false` si no ha podido. */
  bloquear: () => boolean | Promise<boolean>,
): void {
  const ultimo = useUltimo(bloquear);
  useEffect(() => {
    if (minutos === 0) return;
    const plazo = minutos * 60_000;
    let hasta = Date.now() + plazo;
    let intentando = false;
    let vivo = true;
    let reloj: ReturnType<typeof setTimeout> | undefined;
    const armar = () => {
      clearTimeout(reloj);
      if (vivo) reloj = setTimeout(() => void comprobar(), Math.max(0, hasta - Date.now()));
    };
    const comprobar = async () => {
      if (intentando) return;
      if (Date.now() < hasta) {
        armar();
        return;
      }
      intentando = true;
      const hecho = await Promise.resolve(ultimo.current()).catch(() => false);
      intentando = false;
      hasta = Date.now() + (hecho ? plazo : REINTENTO);
      armar();
    };
    const alTocar = () => {
      // Lo primero que se toca al volver puede llegar antes que el temporizador: ya es tarde.
      if (Date.now() >= hasta) void comprobar();
      else hasta = Math.max(hasta, Date.now() + plazo);
    };
    const alVolver = () => void comprobar();
    for (const s of SENALES)
      document.addEventListener(s, alTocar, { capture: true, passive: true });
    document.addEventListener('visibilitychange', alVolver);
    window.addEventListener('focus', alVolver);
    armar();
    return () => {
      vivo = false;
      clearTimeout(reloj);
      for (const s of SENALES) document.removeEventListener(s, alTocar, { capture: true });
      document.removeEventListener('visibilitychange', alVolver);
      window.removeEventListener('focus', alVolver);
    };
  }, [minutos, ultimo]);
}
