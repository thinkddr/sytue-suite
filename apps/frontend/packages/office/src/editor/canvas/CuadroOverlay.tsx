/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El tirador del cuadro de texto del cursor (cuadros.ts): se arrastra a cualquier punto de la página o,
 * con el foco en él, se lleva con las flechas. Como el de una imagen (ImageOverlay.tsx), va fuera del
 * lienzo con zoom, en px de la ventana. El de la app nativa es `apps/fyne/editor/docus/cuadros.go`.
 */
import type { JSX, TargetedKeyboardEvent, TargetedPointerEvent } from 'preact';
import { useEffect, useRef, useState } from 'preact/hooks';
import type { EditorContext } from '../types';
import { margenesPagina, medidasPagina } from '../pagedecor';
import { cuadroDelCursor } from './cuadros';
import { getEditorRoot } from './exec';
import { paginaActual } from './ordenesDeSeccion';
import type { Pagina } from './paginar';
import { sitioDeCuadro, type Flecha } from './sitioDeCuadro';

/** Lo que se mueve con cada flecha, en px de la página; con Ctrl, uno. */
const PASO = 10;
const FLECHAS: Partial<Record<string, readonly [number, number]>> = {
  ArrowLeft: [-1, 0],
  ArrowRight: [1, 0],
  ArrowUp: [0, -1],
  ArrowDown: [0, 1],
};

export function CuadroOverlay({
  ctx,
  paginas,
}: {
  ctx: EditorContext;
  /** Las del folio; sin ellas va de corrido. */
  paginas: readonly Pagina[] | undefined;
}): JSX.Element | null {
  const [, setTick] = useState(0);
  // Lo que se lleva arrastrado, en px de la ventana.
  const [lleva, setLleva] = useState<{ dx: number; dy: number } | null>(null);
  const desdeRef = useRef<{ x: number; y: number } | null>(null);
  const zoom = ctx.ui.zoom / 100;
  const el = ctx.soloLectura ? null : cuadroDelCursor();
  const hay = el !== null;

  useEffect(() => {
    if (!hay) return;
    let cuadro = 0;
    const pintar = (): void => setTick((n) => n + 1);
    // La página se reparte en el cuadro siguiente al cambio (usePaginas), y puede moverlo.
    const otra = (): void => {
      pintar();
      cancelAnimationFrame(cuadro);
      cuadro = requestAnimationFrame(() => {
        cuadro = requestAnimationFrame(pintar);
      });
    };
    const vigia = new ResizeObserver(otra);
    const root = getEditorRoot();
    if (root) vigia.observe(root);
    document.addEventListener('input', otra, true);
    window.addEventListener('scroll', otra, true);
    window.addEventListener('resize', otra);
    return () => {
      cancelAnimationFrame(cuadro);
      vigia.disconnect();
      document.removeEventListener('input', otra, true);
      window.removeEventListener('scroll', otra, true);
      window.removeEventListener('resize', otra);
    };
  }, [hay]);

  const root = getEditorRoot();
  if (!el || !root || el.parentElement !== root) return null;
  const r = el.getBoundingClientRect();

  /** Dónde empieza el texto en la sección de ese bloque, en px del folio, y lo que mide. */
  const texto = (ancla: Element): { x: number; ancho: number } => {
    const cs = getComputedStyle(root);
    const [izq, der] = [parseFloat(cs.paddingLeft) || 0, parseFloat(cs.paddingRight) || 0];
    const p = paginaActual(ctx, ancla);
    if (p === ctx.pageSetup) return { x: izq, ancho: root.clientWidth - izq - der };
    const [, suDer, , suIzq] = margenesPagina(p);
    const { w } = medidasPagina(p);
    return { x: (medidasPagina(ctx.pageSetup).w - w) / 2 + suIzq, ancho: w - suIzq - suDer };
  };
  const soltar = (dx: number, dy: number, flecha?: Flecha): void => {
    const ahora = el.getBoundingClientRect();
    const sitio = sitioDeCuadro(
      root,
      el,
      { x: ahora.left + dx, y: ahora.top + dy },
      zoom,
      texto,
      paginas,
      flecha,
    );
    if (sitio) ctx.exec('textBoxMove', sitio);
    setTick((n) => n + 1);
  };

  const empezar = (e: TargetedPointerEvent<HTMLButtonElement>): void => {
    if (e.button !== 0) return;
    e.preventDefault(); // el cursor sigue en el cuadro
    e.currentTarget.setPointerCapture(e.pointerId);
    desdeRef.current = { x: e.clientX, y: e.clientY };
  };
  const seguir = (e: PointerEvent): void => {
    const de = desdeRef.current;
    if (de) setLleva({ dx: e.clientX - de.x, dy: e.clientY - de.y });
  };
  const acabar = (e: PointerEvent): void => {
    desdeRef.current = null;
    setLleva(null);
    if (lleva && e.type === 'pointerup') soltar(lleva.dx, lleva.dy);
  };
  const conFlechas = (e: TargetedKeyboardEvent<HTMLButtonElement>): void => {
    if (e.key === 'Escape' && desdeRef.current) {
      desdeRef.current = null;
      setLleva(null);
      return;
    }
    const f = FLECHAS[e.key];
    if (!f) return;
    e.preventDefault();
    const paso = (e.ctrlKey || e.metaKey ? 1 : PASO) * zoom;
    soltar(f[0] * paso, f[1] * paso, f[1] ? (f[1] > 0 ? 'baja' : 'sube') : 'lado');
  };

  const rotulo = ctx.t('slides.box.move');
  return (
    <div class="pointer-events-none fixed inset-0 z-[var(--z-popover)]" data-cuadro-tirador>
      {lleva && (
        <div
          aria-hidden="true"
          class="absolute border border-[var(--editor-select)]"
          style={{
            left: `${r.left + lleva.dx}px`,
            top: `${r.top + lleva.dy}px`,
            width: `${r.width}px`,
            height: `${r.height}px`,
          }}
        />
      )}
      <button
        type="button"
        aria-label={rotulo}
        title={rotulo}
        class="sytue-focus-ring pointer-events-auto absolute grid h-6 w-10 -translate-x-1/2 -translate-y-1/2 cursor-move touch-none place-items-center rounded-full"
        style={{
          left: `${r.left + r.width / 2 + (lleva?.dx ?? 0)}px`,
          top: `${r.top + (lleva?.dy ?? 0)}px`,
        }}
        onPointerDown={empezar}
        onPointerMove={seguir}
        onPointerUp={acabar}
        onPointerCancel={acabar}
        onKeyDown={conFlechas}
      >
        <span class="h-2 w-8 rounded-full bg-[var(--editor-select)]" />
      </button>
    </div>
  );
}
