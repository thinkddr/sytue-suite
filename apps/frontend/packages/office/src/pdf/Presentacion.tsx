/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El PDF, página a página y a toda la pantalla, para enseñarlo. Mismas teclas que la
 * presentación de Diapos; al salir se vuelve a la página que se estaba viendo. Cada página
 * entra con el efecto que diga el documento y, si dice cuánto se queda, pasa sola. Fyne:
 * `presentacion.go`.
 */
import { createPortal } from 'preact';
import { useEffect, useLayoutEffect, useRef, useState } from 'preact/hooks';
import { Icon, useUltimo, type IconName } from '@sytue/ui';
import type { DocsT } from '../i18n';
import type { Pagina } from './api';
import { CopiaDePagina } from './CopiaDePagina';
import { pixelEnPuntos } from './mapa';
import { comoClip, fotograma } from './efectosDePagina';

/** Tras pasar con la rueda, una calma: el panel táctil manda decenas de giros por gesto. */
const CALMA_DE_RUEDA = 350;

/** Quien pide menos movimiento no ve los efectos, y las páginas no pasan solas. */
export const menosMovimiento = (): boolean =>
  window.matchMedia?.('(prefers-reduced-motion: reduce)').matches ?? false;

export function Presentacion({
  t,
  paginas,
  svgs,
  inicial,
  onPedir,
  onSalir,
}: {
  t: DocsT;
  paginas: Pagina[];
  svgs: Record<number, string>;
  inicial: number;
  /** Que se dibuje esta página, si no lo está. */
  onPedir: (n: number) => void;
  onSalir: (n: number) => void;
}) {
  const [n, setN] = useState(Math.min(inicial, paginas.length));
  // La que se va, mientras dura el efecto de la que entra.
  const [seVa, setSeVa] = useState<number | null>(null);
  const [quieto] = useState(menosMovimiento);
  const [parada, setParada] = useState(false);
  const raiz = useRef<HTMLDivElement>(null);
  const rueda = useRef(0);
  const salir = useUltimo(() => onSalir(n));
  const pedir = useUltimo(onPedir);
  const ir = (a: number) => {
    const otra = Math.min(Math.max(a, 1), paginas.length);
    if (otra === n) return;
    const tr = paginas[otra - 1]?.transicion;
    setSeVa(!quieto && tr?.estilo && tr.segundos && svgs[otra] ? n : null);
    setN(otra);
  };
  const p = paginas[n - 1];
  const seVe = Boolean(svgs[n]);

  useLayoutEffect(() => {
    const tr = p?.transicion;
    const capa = (k: number | null) =>
      raiz.current?.querySelector<HTMLElement>(`[data-capa="${k}"]`)?.style;
    const [entra, sale] = [capa(n), capa(seVa)];
    if (seVa === null || !tr?.segundos || !entra || !sale) return;
    const dura = tr.segundos * 1000;
    const empieza = performance.now();
    let id = 0;
    const pintar = () => {
      const va = Math.min(1, (performance.now() - empieza) / dura);
      const f = fotograma(tr, va);
      const mover = ({ dx, dy, escala }: typeof f.entra) =>
        `translate(${dx * 100}%, ${dy * 100}%) scale(${escala})`;
      entra.transform = mover(f.entra);
      sale.transform = mover(f.sale);
      entra.opacity = String(f.opacidad);
      entra.clipPath = f.recorte ? comoClip(f.recorte, innerWidth, innerHeight) : '';
      sale.zIndex = f.saleDelante ? '1' : '';
      if (va < 1) id = requestAnimationFrame(pintar);
      else setSeVa(null);
    };
    pintar();
    return () => {
      cancelAnimationFrame(id);
      for (const e of [entra, sale])
        Object.assign(e, { transform: '', opacity: '', clipPath: '', zIndex: '' });
    };
  }, [n, seVa, p]);

  const siguiente = useUltimo(() => ir(n + 1));
  const espera = p?.transicion?.espera;
  useEffect(() => {
    if (!espera || quieto || parada || seVa !== null || !seVe) return;
    const reloj = setTimeout(() => siguiente.current(), espera * 1000);
    return () => clearTimeout(reloj);
  }, [n, espera, quieto, parada, seVa, seVe, siguiente]);

  useEffect(() => {
    pedir.current(n);
    // La siguiente, antes de que se pida: pasar de página no debe enseñar un hueco.
    if (n < paginas.length) pedir.current(n + 1);
  }, [n, pedir, paginas.length]);

  useEffect(() => {
    const el = raiz.current;
    if (!el) return;
    const previo = document.activeElement as HTMLElement | null;
    el.focus();
    // Si el navegador no la da, la capa fija ya cubre la ventana.
    void el.requestFullscreen?.().catch(() => undefined);
    const alCambiar = () => {
      if (!document.fullscreenElement) salir.current();
    };
    document.addEventListener('fullscreenchange', alCambiar);
    return () => {
      document.removeEventListener('fullscreenchange', alCambiar);
      if (document.fullscreenElement) void document.exitFullscreen().catch(() => undefined);
      if (previo?.isConnected) previo.focus();
    };
  }, [salir]);

  const alPulsar = (e: KeyboardEvent) => {
    if (e.key === 'Tab') {
      // El foco no sale de aquí: lo de detrás no se ve.
      const botones = [...raiz.current!.querySelectorAll<HTMLElement>('button:not(:disabled)')];
      const i = botones.indexOf(document.activeElement as HTMLElement);
      e.preventDefault();
      botones.at((i + (e.shiftKey ? -1 : 1) + botones.length) % botones.length)?.focus();
      return;
    }
    // Intro y Espacio sobre un botón son de ese botón.
    const enBoton = (e.target as Element).closest('button') !== null;
    const destino: Record<string, number> = {
      ArrowRight: n + 1,
      ArrowDown: n + 1,
      PageDown: n + 1,
      ArrowLeft: n - 1,
      ArrowUp: n - 1,
      PageUp: n - 1,
      Backspace: n - 1,
      Home: 1,
      End: paginas.length,
      ...(enBoton ? {} : { ' ': n + 1, Enter: n + 1 }),
    };
    if (e.key === 'Escape') onSalir(n);
    else if (e.key in destino && !e.ctrlKey && !e.metaKey && !e.altKey) ir(destino[e.key]!);
    else return;
    e.preventDefault();
    e.stopPropagation();
  };

  if (!p) return null;
  return createPortal(
    // eslint-disable-next-line jsx-a11y/no-noninteractive-element-interactions -- clic y rueda pasan de página como en cualquier presentación; el teclado y los botones hacen lo mismo
    <div
      ref={raiz}
      role="dialog"
      aria-modal="true"
      aria-label={t('slides.present')}
      tabIndex={-1}
      class="sytue-safe-fullscreen fixed inset-0 flex items-center justify-center overflow-hidden bg-black outline-none"
      style={{ zIndex: 'var(--z-modal)' }}
      onKeyDown={alPulsar}
      onClick={(e) => {
        if (!(e.target as Element).closest('[data-mandos]')) ir(n + 1);
      }}
      onWheel={(e) => {
        if (e.deltaY === 0 || e.timeStamp - rueda.current < CALMA_DE_RUEDA) return;
        rueda.current = e.timeStamp;
        ir(n + (e.deltaY > 0 ? 1 : -1));
      }}
    >
      {[...(seVa === null ? [] : [seVa]), n].map((k) => {
        const pagina = paginas[k - 1]!;
        const svg = svgs[k];
        return (
          <div
            key={k}
            data-capa={k}
            aria-hidden={k === n ? undefined : true}
            // En su capa, la página se dibuja una vez y no en cada instante del efecto.
            class="absolute inset-0 grid place-items-center bg-black will-change-transform"
          >
            <div
              data-diapositiva={k}
              class="relative grid max-h-full max-w-full place-items-center bg-white text-sm text-black"
              style={{
                ...pixelEnPuntos(
                  Math.min(innerWidth / pagina.ancho, innerHeight / pagina.alto),
                  window.devicePixelRatio || 1,
                ),
                width: `min(100%, calc(100dvh * ${pagina.ancho / pagina.alto}))`,
                aspectRatio: `${pagina.ancho} / ${pagina.alto}`,
              }}
            >
              {svg ? (
                <CopiaDePagina sitio="pase" svg={svg} />
              ) : (
                t(svg === '' ? 'pdf.page.failed' : 'pdf.page.loading')
              )}
            </div>
          </div>
        );
      })}
      <div
        data-mandos
        role="group"
        aria-label={t('pdf.ribbon.group.page')}
        class="absolute bottom-[max(0.75rem,var(--sytue-safe-bottom,0px))] z-10 flex items-center gap-1 rounded-lg bg-black/85 px-2 py-1 text-white"
      >
        <Mando
          rotulo={t('pdf.page.prev')}
          icono="chevronLeft"
          apagado={n <= 1}
          onClick={() => ir(n - 1)}
        />
        <span class="min-w-16 text-center text-sm tabular-nums" role="status">
          {n} / {paginas.length}
        </span>
        <Mando
          rotulo={t('pdf.page.next')}
          icono="chevronRight"
          apagado={n >= paginas.length}
          onClick={() => ir(n + 1)}
        />
        {!quieto && paginas.some((x) => x.transicion?.espera) && (
          <Mando
            rotulo={t(parada ? 'slides.presenter.resume' : 'slides.presenter.pause')}
            icono={parada ? 'play' : 'pause'}
            onClick={() => setParada(!parada)}
          />
        )}
        <Mando rotulo={t('slides.present.exit')} icono="close" onClick={() => onSalir(n)} />
      </div>
    </div>,
    document.body,
  );
}

export function Mando({
  rotulo,
  icono,
  apagado,
  onClick,
}: {
  rotulo: string;
  icono: IconName;
  apagado?: boolean;
  onClick: () => void;
}) {
  return (
    <button
      type="button"
      title={rotulo}
      aria-label={rotulo}
      disabled={apagado}
      onClick={onClick}
      class="sytue-focus-ring grid h-11 w-11 place-items-center rounded-full hover:bg-white/15 disabled:opacity-40"
    >
      <Icon name={icono} size={18} />
    </button>
  );
}
