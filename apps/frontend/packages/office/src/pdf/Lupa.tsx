/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La lupa del visor: una ventana que amplía lo que tiene debajo. Va con el ratón, con las
 * flechas o, con el dedo, arrastrándola. Lo que se hace con el ratón le llega al documento, no a
 * ella. Fyne: `lupa.go`.
 */
import { usePointerDrag } from '@sytue/ui';
import type { RefObject } from 'preact';
import { useEffect, useLayoutEffect, useMemo, useRef, useState } from 'preact/hooks';
import type { DocsT } from '../i18n';
import type { Pagina } from './api';
import { conIdsDe } from './CopiaDePagina';
import { pixelEnPuntos } from './mapa';
import { AUMENTOS, useVista } from './vista';

/** Lo que la mueve una flecha, en píxeles; con Mayúsculas, cinco veces más. */
const PASO = 10;

const FLECHAS: Record<string, [number, number]> = {
  ArrowLeft: [-PASO, 0],
  ArrowRight: [PASO, 0],
  ArrowUp: [0, -PASO],
  ArrowDown: [0, PASO],
};

const dentro = (v: number, tope: number): number => Math.min(tope, Math.max(0, v));

export function Lupa(p: {
  scrollRef: RefObject<HTMLDivElement | null>;
  paginas: Pagina[];
  svgs: Record<number, string>;
  zoom: number;
  t: DocsT;
}) {
  const { scrollRef, paginas, svgs, zoom, t } = p;
  const vista = useVista()!;
  const { aumento, papel } = vista;
  const ventana = useRef<HTMLDivElement>(null);
  const ampliada = useRef<HTMLDivElement>(null);
  /** El centro, desde la esquina del desplazador. Empieza en medio de lo que se ve. */
  const en = useRef<[number, number] | null>(null);
  /** La página que tiene debajo o, si está en un hueco, la más cercana. */
  const [n, setN] = useState(0);

  // Sin pasar por el estado: con el puntero se mueve en cada fotograma, y una página puede
  // llevar decenas de miles de trazos.
  const colocar = () => {
    const caja = scrollRef.current;
    const v = ventana.current;
    if (!caja || !v) return;
    const c = caja.getBoundingClientRect();
    const [x, y] = (en.current ??= [c.width / 2, c.height / 2]);
    let cerca = Infinity;
    let hoja: DOMRect | null = null;
    let cual = 0;
    for (const el of caja.querySelectorAll<HTMLElement>('[data-pagina]')) {
      const h = el.firstElementChild!.getBoundingClientRect();
      const d = Math.hypot(
        Math.max(h.left - c.left - x, x - (h.right - c.left), 0),
        Math.max(h.top - c.top - y, y - (h.bottom - c.top), 0),
      );
      if (d < cerca) [cerca, hoja, cual] = [d, h, Number(el.dataset.pagina)];
    }
    if (!hoja) return;
    const marco = v.parentElement!.getBoundingClientRect();
    v.style.left = `${c.left - marco.left + x}px`;
    v.style.top = `${c.top - marco.top + y}px`;
    const dx = v.clientWidth / 2 - (x - (hoja.left - c.left)) * aumento;
    const dy = v.clientHeight / 2 - (y - (hoja.top - c.top)) * aumento;
    ampliada.current!.style.transform = `translate(${dx}px, ${dy}px) scale(${aumento})`;
    setN(cual);
  };
  useLayoutEffect(colocar);

  const mover = (x: number, y: number) => {
    const c = scrollRef.current!.getBoundingClientRect();
    en.current = [dentro(x, c.width), dentro(y, c.height)];
    colocar();
  };
  const ultimas = useRef({ colocar, mover });
  ultimas.current = { colocar, mover };
  useEffect(() => {
    const caja = scrollRef.current;
    if (!caja) return;
    const alMover = (e: PointerEvent) => {
      if (e.pointerType === 'touch') return;
      const c = caja.getBoundingClientRect();
      ultimas.current.mover(e.clientX - c.left, e.clientY - c.top);
    };
    const alDesplazar = () => ultimas.current.colocar();
    caja.addEventListener('pointermove', alMover, { capture: true, passive: true });
    caja.addEventListener('scroll', alDesplazar, { passive: true });
    // Al pasar de una ventana a otra el foco ya está donde se ha pulsado.
    if (!caja.contains(document.activeElement)) ventana.current?.focus({ preventScroll: true });
    return () => {
      caja.removeEventListener('pointermove', alMover, { capture: true });
      caja.removeEventListener('scroll', alDesplazar);
    };
  }, [scrollRef]);

  const dedo = usePointerDrag<[number, number]>({
    onMove: (m) => mover(m.data[0] + m.dxRaw, m.data[1] + m.dyRaw),
  });
  const alPulsar = (e: KeyboardEvent) => {
    const hacia = FLECHAS[e.key];
    const cual = AUMENTOS.indexOf(aumento) + (e.key === '+' ? 1 : -1);
    if (hacia) {
      const veces = e.shiftKey ? 5 : 1;
      const [x, y] = [en.current![0] + hacia[0] * veces, en.current![1] + hacia[1] * veces];
      mover(x, y);
      // En el borde, lo que se mueve es el documento.
      scrollRef.current!.scrollBy(x - en.current![0], y - en.current![1]);
    } else if (e.key === '+' || e.key === '-') {
      if (AUMENTOS[cual]) vista.ponerAumento(AUMENTOS[cual]);
    } else if (e.key === 'Escape') {
      vista.setLupa(false);
      scrollRef.current?.focus({ preventScroll: true });
    } else return;
    e.preventDefault();
    e.stopPropagation();
  };

  const pagina = paginas[n - 1];
  const dibujo = svgs[n] ?? '';
  const svg = useMemo(() => conIdsDe('lupa', dibujo), [dibujo]);
  const [ancho, alto] = pagina ? [pagina.ancho * zoom, pagina.alto * zoom] : [0, 0];
  return (
    // Recortada al visor: por arriba taparía la cinta, que es donde se quita.
    <div class="pointer-events-none absolute inset-0 z-20 overflow-hidden">
      {/* eslint-disable jsx-a11y/no-noninteractive-tabindex, jsx-a11y/no-noninteractive-element-interactions -- con teclado propio (flechas, + y −): `application` es su rol y necesita el foco */}
      <div
        ref={ventana}
        role="application"
        aria-label={`${t('pdf.loupe')}, ${aumento}×`}
        aria-describedby="ayuda-lupa"
        tabIndex={0}
        data-lupa={n}
        class="border-border-strong bg-bg-subtle pointer-events-none absolute h-[200px] w-[320px] -translate-x-1/2 -translate-y-1/2 touch-none overflow-hidden rounded-md border-2 shadow-lg select-none focus:border-[var(--sytue-focus-ring)] focus:outline-none pointer-coarse:pointer-events-auto pointer-coarse:h-[160px] pointer-coarse:w-[240px]"
        onKeyDown={alPulsar}
        onPointerDown={(e) => dedo.iniciarArrastre(e, en.current!)}
        onPointerMove={dedo.onPointerMove}
        onPointerUp={dedo.onPointerUp}
        onPointerCancel={dedo.onPointerCancel}
        onLostPointerCapture={dedo.onLostPointerCapture}
      >
        <div ref={ampliada} class="absolute top-0 left-0 origin-top-left" aria-hidden="true">
          <div
            class="border-border relative border bg-white"
            style={{
              width: `${ancho}px`,
              height: `${alto}px`,
              ...vista.enSuSitio(ancho, alto),
              ...papel.hoja,
            }}
          >
            <div
              class="absolute inset-0 [&>svg]:h-full [&>svg]:w-full"
              style={{
                ...pixelEnPuntos(zoom * aumento, window.devicePixelRatio || 1),
                ...papel.dibujo,
              }}
              // eslint-disable-next-line react/no-danger
              dangerouslySetInnerHTML={{ __html: svg }}
            />
          </div>
        </div>
      </div>
      <p id="ayuda-lupa" hidden>
        {t('pdf.loupe.help')}
      </p>
    </div>
  );
}
