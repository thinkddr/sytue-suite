/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las etiquetas del documento sobre su página: la caja del elemento elegido en el panel
 * «Accesibilidad» y, si se pide, las de todos los de primer nivel con el orden en que se leen.
 */
import { cx } from '@sytue/ui';
import type { CSSProperties } from 'preact';
import { useEffect } from 'preact/hooks';
import type { docsT } from '../i18n';
import { nombreDeTipo, useDe, type Accesibilidad, type ElementoAccesible } from './accesibilidad';
import { rectEnSVG, type Pagina } from './api';

/** Desplaza lo justo para que se vea la caja, centrada si cabe. A la vista ya, no se mueve. */
export function traerALaVista(ventana: HTMLElement, caja: DOMRect): void {
  const v = ventana.getBoundingClientRect();
  const falta = (desde: number, largo: number, vDesde: number, vLargo: number): number => {
    const d = desde - vDesde;
    if (d >= 0 && d + Math.min(largo, vLargo / 2) <= vLargo) return 0;
    return d - Math.max(12, (vLargo - largo) / 2);
  };
  const top = falta(caja.top, caja.height, v.top, v.height);
  const left = falta(caja.left, caja.width, v.left, v.width);
  if (top !== 0 || left !== 0) ventana.scrollBy({ top, left });
}

/** Al elegir uno en el panel, la página va a él. */
export function IrALaEtiqueta(p: {
  etiquetas: Accesibilidad;
  ventana: { current: HTMLElement | null };
}): null {
  const visita = useDe(p.etiquetas, (e) => e.visita);
  const { ventana } = p;
  useEffect(() => {
    const caja = ventana.current?.querySelector('[data-etiqueta-elegida]');
    if (ventana.current && caja) traerALaVista(ventana.current, caja.getBoundingClientRect());
  }, [visita, ventana]);
  return null;
}

export function EtiquetasEnPagina({
  pagina,
  etiquetas,
  dibujada,
  onElegir,
  t,
}: {
  pagina: Pagina;
  etiquetas: Accesibilidad;
  /** Sin dibujar no se ponen todas: un documento largo tiene miles. */
  dibujada: boolean;
  /** Sin ella —con una herramienta de dibujo puesta— solo se ven. */
  onElegir?: ((id: string) => void) | undefined;
  t: ReturnType<typeof docsT>;
}) {
  const n = pagina.numero - 1;
  const elegido = useDe(etiquetas, (e) => (e.elegido?.pagina === n ? e.elegido : null));
  const suyos = useDe(etiquetas, (e) => e.bloques?.get(n));
  const en = (caja: ElementoAccesible['caja']): CSSProperties => {
    const c = rectEnSVG(pagina, caja);
    return {
      left: `${(c.x / pagina.ancho) * 100}%`,
      top: `${(c.y / pagina.alto) * 100}%`,
      width: `${(c.ancho / pagina.ancho) * 100}%`,
      height: `${(c.alto / pagina.alto) * 100}%`,
    };
  };
  return (
    <>
      {(dibujada ? (suyos ?? []) : []).map(({ e, n: orden, caja }) => {
        const rotulo = `${orden}. ${nombreDeTipo(e.tipo, t)}`;
        return (
          <button
            key={e.id}
            type="button"
            // Con el teclado se recorren en la lista del panel: aquí serían cientos de paradas.
            tabIndex={-1}
            data-etiqueta={e.id}
            title={rotulo}
            aria-label={rotulo}
            disabled={!onElegir}
            onClick={() => onElegir?.(e.id)}
            style={en(caja)}
            class={cx(
              'border-accent/60 absolute z-20 border',
              onElegir ? 'hover:bg-accent/15' : 'pointer-events-none',
            )}
          >
            <span class="bg-primary text-2xs text-on-primary pointer-events-none absolute top-0 right-full mr-0.5 rounded-full px-1 leading-3.5 font-semibold tabular-nums">
              {orden}
            </span>
          </button>
        );
      })}
      {elegido && (
        <span
          data-etiqueta-elegida
          aria-hidden="true"
          class="border-accent bg-accent/10 pointer-events-none absolute z-20 border-2"
          style={en(elegido.caja)}
        />
      )}
    </>
  );
}
