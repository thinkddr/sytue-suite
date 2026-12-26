/* SPDX-License-Identifier: Apache-2.0 */
/**
 * «Estás silenciado»: con el micrófono de la llamada cerrado, mide AQUÍ si se está hablando.
 *
 * Mide una copia de la pista de la llamada, que sigue cerrada: por ella no sale nada. Quien
 * entró sin micrófono no tiene pista y no recibe el aviso: abrirle uno para esto encendería
 * el piloto de un micrófono que decidió no usar.
 */
import { useEffect, useState } from 'preact/hooks';
import { medirSilenciado, SILENCIADO_INICIAL } from '../lib/enLlamada.js';
import { medirNivel } from '@sytue/ui/browser/nivelMicro';

/** ¿Hay que avisar ahora? `activo` = en la llamada, silenciado y con el aviso encendido. */
export function useSilenciado(
  activo: boolean,
  pistaDeLaLlamada: () => MediaStreamTrack | undefined,
): boolean {
  const [avisa, setAvisa] = useState(false);
  useEffect(() => {
    const pista = activo ? pistaDeLaLlamada() : undefined;
    if (pista?.readyState !== 'live') return;
    const copia = pista.clone();
    copia.enabled = true;
    let estado = SILENCIADO_INICIAL;
    const parar = medirNivel(new MediaStream([copia]), (nivel) => {
      const r = medirSilenciado(estado, nivel, performance.now());
      estado = r.estado;
      setAvisa(r.avisa);
    });
    return () => {
      parar();
      copia.stop();
      setAvisa(false);
    };
    // La pista se mira al silenciar: cambia de objeto con cada reconexión.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [activo]);
  return avisa;
}
