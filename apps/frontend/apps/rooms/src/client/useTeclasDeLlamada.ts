/* SPDX-License-Identifier: Apache-2.0 */
/**
 * El teclado de la llamada: M, V y H para el micrófono, la cámara y la mano, y hablar
 * mientras se mantiene Espacio.
 *
 * Nunca mientras se escribe —el chat de la llamada— ni con un menú o un diálogo delante.
 * Hablar se corta al soltar la tecla y también al perder la ventana el foco, al ocultarse la
 * pestaña o al salir: ahí el `keyup` ya no llega y el micrófono se quedaría abierto.
 */
import { useEffect } from 'preact/hooks';
import { esAtajoDeApp, useUltimo } from '@sytue/ui';
import { accionDeTecla } from '../lib/enLlamada.js';

export interface AccionesDeLlamada {
  micro: () => void;
  camara: () => void;
  mano: () => void;
  /** Abre (`true`) o cierra el micrófono mientras dura la tecla. */
  hablar: (si: boolean) => void;
  /** ¿Está pedido hablar con Espacio y el micrófono está cerrado? */
  puedeHablar: () => boolean;
}

export function useTeclasDeLlamada(activo: boolean, acciones: AccionesDeLlamada): void {
  const teclasRef = useUltimo(acciones);
  useEffect(() => {
    if (!activo) return;
    let hablando = false;
    const callar = (): void => {
      if (!hablando) return;
      hablando = false;
      teclasRef.current.hablar(false);
    };
    const abajo = (e: KeyboardEvent): void => {
      // Ni escribiendo (el chat de la llamada), ni en un menú, ni con un modificador.
      if (e.defaultPrevented || !esAtajoDeApp(e)) return;
      if (e.code === 'Space') {
        // Con un botón enfocado con el teclado, Espacio lo pulsa: es suyo.
        const boton = e.target instanceof Element && e.target.closest('button, a, summary');
        if (hablando) e.preventDefault();
        else if (teclasRef.current.puedeHablar() && !(boton && boton.matches(':focus-visible'))) {
          e.preventDefault();
          hablando = true;
          teclasRef.current.hablar(true);
        }
        return;
      }
      const accion = accionDeTecla(e);
      // Hablando con la tecla, M la dejaría en un estado que nadie ha pedido.
      if (!accion || hablando) return;
      e.preventDefault();
      teclasRef.current[accion]();
    };
    const arriba = (e: KeyboardEvent): void => {
      if (e.code !== 'Space' || !hablando) return;
      // Sin esto, soltarla pulsaría el botón que se tocó con el ratón por última vez.
      e.preventDefault();
      callar();
    };
    const oculta = (): void => {
      if (document.hidden) callar();
    };
    window.addEventListener('keydown', abajo);
    window.addEventListener('keyup', arriba, true);
    window.addEventListener('blur', callar);
    document.addEventListener('visibilitychange', oculta);
    return () => {
      callar();
      window.removeEventListener('keydown', abajo);
      window.removeEventListener('keyup', arriba, true);
      window.removeEventListener('blur', callar);
      document.removeEventListener('visibilitychange', oculta);
    };
  }, [activo, teclasRef]);
}
