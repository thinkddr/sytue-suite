/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las reglas del visor, la cuadrícula y las guías que se sacan de ellas. Miden la página que
 * se está mirando, desde su esquina de arriba a la izquierda. Fyne: `guias.go`.
 */
import { cx, usePointerDrag } from '@sytue/ui';
import { documentLocale } from '@sytue/i18n';
import type { RefObject } from 'preact';
import { useLayoutEffect, useMemo, useRef, useState } from 'preact/hooks';
import type { DocsT } from '../i18n';
import { CAJAS_DE_PAGINA, rectEnSVG, type CajaDePagina, type Pagina } from './api';
import { ROTULO_DE_CAJA } from './RecorteAyudado';
import {
  CUADRICULA,
  divisiones,
  medidaEscrita,
  PASO_DE_GUIA,
  PUNTOS,
  type Eje,
  type Guia,
  type Unidad,
} from './reglas';
import { useVista } from './vista';

/** Lo que mide la banda, en píxeles. */
export const GRUESO_DE_REGLA = 24;
const GRUESO = `${GRUESO_DE_REGLA}px`;
/** La hoja no cambia con el tema, y su papel puede ser blanco o de noche: tonos que se ven en los dos. */
const COLOR_DE_GUIA = '#00838f';
const COLOR_DE_CUADRICULA = '#6b7780';

/** Las rayas de una regla, desde donde empieza la página. */
function Rayas(p: { largo: number; unidad: Unidad; zoom: number; vertical: boolean }) {
  const { largo, unidad, zoom, vertical } = p;
  return useMemo(() => {
    const { cada, partes } = divisiones(unidad, zoom);
    const paso = (cada * PUNTOS[unidad] * zoom) / partes;
    const numeros: { en: number; n: number }[] = [];
    let rayas = '';
    for (let i = 0; i * paso <= largo * zoom + 0.01; i++) {
      const en = Math.round(i * paso * 100) / 100;
      const alto = i % partes === 0 ? GRUESO_DE_REGLA : (i % partes) * 2 === partes ? 10 : 6;
      rayas += vertical
        ? `M${GRUESO_DE_REGLA} ${en}h${-alto}`
        : `M${en} ${GRUESO_DE_REGLA}v${-alto}`;
      if (i % partes === 0) numeros.push({ en, n: (i / partes) * cada });
    }
    const [ancho, alto] = vertical
      ? [GRUESO_DE_REGLA, largo * zoom]
      : [largo * zoom, GRUESO_DE_REGLA];
    return (
      <>
        <rect width={ancho} height={alto} fill="var(--color-surface)" />
        <path d={rayas} stroke="currentColor" stroke-width={1} fill="none" />
        {numeros.map(({ en, n }) => (
          <text key={n} x={vertical ? 2 : en + 3} y={vertical ? en + 10 : 9}>
            {n}
          </text>
        ))}
      </>
    );
  }, [largo, unidad, zoom, vertical]);
}

/** Las dos bandas y la esquina, sobre el desplazador, que les deja sitio (`GRUESO_DE_REGLA`). */
export function ReglasDelVisor(p: {
  scrollRef: RefObject<HTMLDivElement | null>;
  pagina: Pagina;
  zoom: number;
  t: DocsT;
}) {
  const { scrollRef, pagina, zoom, t } = p;
  const vista = useVista()!;
  const { unidad } = vista.reglas;
  const deArriba = useRef<SVGGElement>(null);
  const deLado = useRef<SVGGElement>(null);
  /** Por dónde cae la que se está sacando, en píxeles desde la esquina del desplazador. */
  const [saca, setSaca] = useState<{ eje: Eje; en: number } | null>(null);

  // Al desplazar solo se corren las rayas: sin volver a pintarlas.
  useLayoutEffect(() => {
    const caja = scrollRef.current;
    if (!caja) return;
    const colocar = () => {
      const hoja = caja.querySelector(`[data-pagina="${pagina.numero}"] > div`);
      if (!hoja) return;
      const [h, c] = [hoja.getBoundingClientRect(), caja.getBoundingClientRect()];
      deArriba.current?.setAttribute('transform', `translate(${h.left - c.left} 0)`);
      deLado.current?.setAttribute('transform', `translate(0 ${h.top - c.top})`);
    };
    colocar();
    caja.addEventListener('scroll', colocar, { passive: true });
    const mide = new ResizeObserver(colocar);
    mide.observe(caja);
    if (caja.firstElementChild) mide.observe(caja.firstElementChild);
    return () => {
      caja.removeEventListener('scroll', colocar);
      mide.disconnect();
    };
  }, [scrollRef, pagina.numero, zoom]);

  /** La guía que quedaría soltándola ahí, en la página que haya debajo. */
  const donde = (eje: Eje, x: number, y: number): (Omit<Guia, 'id'> & { px: number }) | null => {
    const caja = scrollRef.current?.getBoundingClientRect();
    if (!caja || x < caja.left || x > caja.right || y < caja.top || y > caja.bottom) return null;
    for (const el of scrollRef.current!.querySelectorAll<HTMLElement>('[data-pagina]')) {
      const h = el.firstElementChild!.getBoundingClientRect();
      if (x < h.left || x > h.right || y < h.top || y > h.bottom) continue;
      const en = vista.guiaEn((eje === 'x' ? x - h.left : y - h.top) / zoom, zoom);
      const origen = eje === 'x' ? h.left - caja.left : h.top - caja.top;
      return { pagina: Number(el.dataset.pagina), eje, en, px: origen + en * zoom };
    }
    return null;
  };
  const gesto = usePointerDrag<Eje>({
    onMove: (m) => {
      const g = donde(m.data, m.clientX, m.clientY);
      setSaca(g && { eje: g.eje, en: g.px });
    },
    onEnd: (eje, e) => {
      setSaca(null);
      const g = donde(eje, e.clientX, e.clientY);
      if (g) vista.ponerGuia({ pagina: g.pagina, eje, en: g.en });
    },
    onCancel: () => setSaca(null),
  });
  /** Con el teclado sale en medio de lo que se ve de la página, y el foco va a ella. */
  const enMedio = (eje: Eje) => {
    const caja = scrollRef.current!;
    const c = caja.getBoundingClientRect();
    const hoja = caja.querySelector(`[data-pagina="${pagina.numero}"] > div`)!;
    const h = hoja.getBoundingClientRect();
    const [desde, hasta, origen] =
      eje === 'x'
        ? [Math.max(c.left, h.left), Math.min(c.right, h.right), h.left]
        : [Math.max(c.top, h.top), Math.min(c.bottom, h.bottom), h.top];
    const en = vista.guiaEn(((desde + hasta) / 2 - origen) / zoom, zoom);
    vista.ponerGuia({ pagina: pagina.numero, eje, en, enfocar: true });
  };

  // De la de arriba salen las horizontales y de la de la izquierda, las verticales.
  const banda = (eje: Eje) => (
    <button
      type="button"
      aria-label={t(eje === 'y' ? 'pdf.ruler.top' : 'pdf.ruler.left')}
      title={t(eje === 'y' ? 'pdf.ruler.top' : 'pdf.ruler.left')}
      data-regla={eje}
      class={cx(
        // Con el dedo se coge desde un poco más adentro: la banda es más fina que él.
        "sytue-focus-ring-inner border-border bg-bg-subtle text-text-muted absolute z-10 block touch-none border-0 border-solid text-[9px] tabular-nums pointer-coarse:after:absolute pointer-coarse:after:top-0 pointer-coarse:after:left-0 pointer-coarse:after:content-['']",
        eje === 'y'
          ? 'right-0 cursor-row-resize border-b pointer-coarse:after:h-[max(44px,2.75rem)] pointer-coarse:after:w-full'
          : 'bottom-0 cursor-col-resize border-r pointer-coarse:after:h-full pointer-coarse:after:w-[max(44px,2.75rem)]',
      )}
      style={
        eje === 'y'
          ? { top: '0', left: GRUESO, height: GRUESO }
          : { left: '0', top: GRUESO, width: GRUESO }
      }
      onPointerDown={(e) => gesto.iniciarArrastre(e, eje)}
      onPointerMove={gesto.onPointerMove}
      onPointerUp={gesto.onPointerUp}
      onPointerCancel={gesto.onPointerCancel}
      onLostPointerCapture={gesto.onLostPointerCapture}
      onClick={(e) => {
        if (e.detail === 0) enMedio(eje);
      }}
    >
      <svg
        class="absolute inset-0 h-full w-full overflow-hidden"
        fill="currentColor"
        aria-hidden="true"
      >
        <g ref={eje === 'y' ? deArriba : deLado}>
          <Rayas
            largo={eje === 'y' ? pagina.ancho : pagina.alto}
            unidad={unidad}
            zoom={zoom}
            vertical={eje === 'x'}
          />
        </g>
      </svg>
    </button>
  );
  return (
    <div data-sin-tactil class="contents">
      {banda('y')}
      {banda('x')}
      <span
        class="border-border bg-bg-subtle text-text-muted absolute top-0 left-0 z-10 flex items-center justify-center border-r border-b text-[9px]"
        style={{ width: GRUESO, height: GRUESO }}
        aria-hidden="true"
      >
        {unidad}
      </span>
      {saca && (
        <span
          data-guia-saliendo
          class={cx(
            'pointer-events-none absolute z-10',
            saca.eje === 'x' ? 'bottom-0 w-px' : 'right-0 h-px',
          )}
          style={{
            background: COLOR_DE_GUIA,
            ...(saca.eje === 'x'
              ? { left: `${GRUESO_DE_REGLA + saca.en}px`, top: GRUESO }
              : { top: `${GRUESO_DE_REGLA + saca.en}px`, left: GRUESO }),
          }}
        />
      )}
    </div>
  );
}

/** La cuadrícula, sobre el dibujo de la página. */
export function Cuadricula({ pagina }: { pagina: Pagina }) {
  const vista = useVista();
  const { ancho, alto } = pagina;
  const unidad = vista && vista.giro === 0 && vista.reglas.cuadricula ? vista.reglas.unidad : null;
  const rayas = useMemo(() => {
    if (!unidad) return null;
    const { paso, fuertes } = CUADRICULA[unidad];
    const hechas = ['', ''];
    for (const [largo, raya] of [
      [ancho, (en: number) => `M${en} 0V${alto}`],
      [alto, (en: number) => `M0 ${en}H${ancho}`],
    ] as const)
      for (let i = 1; i * paso < largo; i++) hechas[i % fuertes === 0 ? 1 : 0] += raya(i * paso);
    return hechas;
  }, [ancho, alto, unidad]);
  if (!rayas) return null;
  return (
    <svg
      class="pointer-events-none absolute inset-0 h-full w-full"
      viewBox={`0 0 ${ancho} ${alto}`}
      aria-hidden="true"
      data-cuadricula
    >
      {rayas.map((d, i) => (
        <path
          key={i}
          d={d}
          stroke={COLOR_DE_CUADRICULA}
          stroke-width={1}
          stroke-opacity={i === 0 ? 0.2 : 0.45}
          vector-effect="non-scaling-stroke"
        />
      ))}
    </svg>
  );
}

/** Cada una con su color, su trazo y la esquina de su nombre. */
const COMO_SE_VE: Record<CajaDePagina, { color: string; rayas: string; esquina: string }> = {
  recorte: { color: '#b26a00', rayas: '12 4 2 4', esquina: 'top-0 left-0' },
  corte: { color: '#2e9e4f', rayas: '', esquina: 'top-0 right-0' },
  sangrado: { color: '#2f7fe0', rayas: '8 4', esquina: 'bottom-0 left-0' },
  arte: { color: '#d64545', rayas: '2 3', esquina: 'right-0 bottom-0' },
};

/** Las que tiene puestas la página. La sangre puede salirse de lo que se ve. */
export function CajasDePagina({ pagina, zoom, t }: { pagina: Pagina; zoom: number; t: DocsT }) {
  const vista = useVista();
  const { ancho, alto, cajas } = pagina;
  if (!cajas || !vista || vista.giro !== 0 || !vista.reglas.cajas) return null;
  return (
    <div class="pointer-events-none absolute inset-0" data-cajas>
      <svg
        class="absolute inset-0 h-full w-full overflow-visible"
        viewBox={`0 0 ${ancho} ${alto}`}
        aria-hidden="true"
      >
        {CAJAS_DE_PAGINA.map((x) => {
          const suya = cajas[x];
          if (!suya) return null;
          const { ancho: width, alto: height, ...en } = rectEnSVG(pagina, suya);
          return (
            <rect
              key={x}
              data-caja={x}
              {...{ ...en, width, height }}
              fill="none"
              stroke={COMO_SE_VE[x].color}
              stroke-width={2}
              stroke-dasharray={COMO_SE_VE[x].rayas}
              vector-effect="non-scaling-stroke"
            />
          );
        })}
      </svg>
      {CAJAS_DE_PAGINA.map((x) => {
        const suya = cajas[x];
        if (!suya) return null;
        // El nombre, dentro de su caja y de lo que se ve.
        const r = rectEnSVG(pagina, suya);
        const [izq, arriba] = [Math.max(0, r.x), Math.max(0, r.y)];
        return (
          <div
            key={x}
            class="absolute"
            style={{
              left: `${izq * zoom}px`,
              top: `${arriba * zoom}px`,
              width: `${Math.max(0, Math.min(ancho, r.x + r.ancho) - izq) * zoom}px`,
              height: `${Math.max(0, Math.min(alto, r.y + r.alto) - arriba) * zoom}px`,
            }}
          >
            <span
              class={cx(
                'bg-surface text-text text-2xs absolute max-w-1/2 truncate border px-1',
                COMO_SE_VE[x].esquina,
              )}
              style={{ borderColor: COMO_SE_VE[x].color }}
            >
              {t(ROTULO_DE_CAJA[x])}
            </span>
          </div>
        );
      })}
    </div>
  );
}

const FLECHAS: Record<Eje, Record<string, number>> = {
  x: { ArrowLeft: -1, ArrowRight: 1 },
  y: { ArrowUp: -1, ArrowDown: 1 },
};

/** Las guías de esa página. Solo se cogen con la mano: con otra herramienta se dibuja. */
export function GuiasDePagina(p: { pagina: Pagina; zoom: number; seCogen: boolean; t: DocsT }) {
  const vista = useVista();
  if (!vista || vista.giro !== 0) return null;
  return (
    <>
      {vista.guias
        .filter((g) => g.pagina === p.pagina.numero)
        .map((g) => (
          <GuiaPuesta key={g.id} {...p} g={g} />
        ))}
    </>
  );
}

function GuiaPuesta(p: { pagina: Pagina; zoom: number; seCogen: boolean; t: DocsT; g: Guia }) {
  const { g, zoom, t } = p;
  const vista = useVista()!;
  const { unidad } = vista.reglas;
  const vertical = g.eje === 'x';
  const largo = vertical ? p.pagina.ancho : p.pagina.alto;
  const [en, setEn] = useState(g.en);
  const ultima = useRef(g.en);
  const llevar = (x: number) => {
    ultima.current = x;
    setEn(x);
  };
  // Antes de pintar: llegando después, se llevaría lo que ya se estuviera arrastrando.
  useLayoutEffect(() => llevar(g.en), [g.en]);
  const yo = useRef<HTMLDivElement>(null);
  // En cuanto aparece, para que la flecha que se pulse a continuación ya sea suya.
  useLayoutEffect(() => {
    if (g.enfocar) yo.current?.focus({ preventScroll: true });
  }, [g.enfocar]);

  const gesto = usePointerDrag<number>({
    escala: zoom,
    onMove: (m) => llevar(vista.guiaEn(m.data + (vertical ? m.dxRaw : m.dyRaw), zoom)),
    // Sacarla de la página la quita.
    onEnd: () =>
      vista.moverGuia(g.id, ultima.current < 0 || ultima.current > largo ? null : ultima.current),
    onCancel: () => llevar(g.en),
  });
  const alPulsar = (e: KeyboardEvent) => {
    const hacia = FLECHAS[g.eje][e.key];
    if (hacia !== undefined) {
      const paso = PASO_DE_GUIA[unidad] * (e.shiftKey ? 10 : 1);
      vista.moverGuia(g.id, Math.min(largo, Math.max(0, g.en + hacia * paso)));
    } else if (e.key === 'Delete' || e.key === 'Backspace') {
      yo.current?.closest<HTMLElement>('[role="region"]')?.focus({ preventScroll: true });
      vista.moverGuia(g.id, null);
    } else return;
    e.preventDefault();
    e.stopPropagation();
  };
  const medida = medidaEscrita(en, unidad, documentLocale());
  return (
    <div
      ref={yo}
      role="slider"
      tabIndex={p.seCogen ? 0 : -1}
      aria-label={t(vertical ? 'pdf.guide.x' : 'pdf.guide.y')}
      aria-orientation={vertical ? 'horizontal' : 'vertical'}
      aria-valuemin={0}
      aria-valuemax={Math.round(largo)}
      aria-valuenow={Math.round(en)}
      aria-valuetext={medida}
      title={t('pdf.guide.keys')}
      data-guia={g.eje}
      class={cx(
        // Con el dedo se coge del asa: la guía entera taparía media página al desplazarla.
        'group absolute outline-none pointer-coarse:pointer-events-none',
        vertical
          ? 'inset-y-0 w-[9px] -translate-x-1/2 cursor-col-resize'
          : 'inset-x-0 flex h-[9px] -translate-y-1/2 cursor-row-resize',
        !p.seCogen && 'pointer-events-none',
      )}
      style={{ [vertical ? 'left' : 'top']: `${(en / largo) * 100}%` }}
      onPointerDown={(e) => gesto.iniciarArrastre(e, g.en)}
      onPointerMove={gesto.onPointerMove}
      onPointerUp={gesto.onPointerUp}
      onPointerCancel={gesto.onPointerCancel}
      onLostPointerCapture={gesto.onLostPointerCapture}
      onKeyDown={alPulsar}
    >
      <span
        class={cx('absolute', vertical ? 'inset-y-0 left-1/2 w-px' : 'inset-x-0 top-1/2 h-px')}
        style={{ background: COLOR_DE_GUIA }}
      />
      <span
        class={cx(
          'sticky flex w-max touch-none items-center justify-center',
          vertical ? 'top-0' : 'left-0',
          p.seCogen &&
            'pointer-coarse:pointer-events-auto pointer-coarse:h-[max(44px,2.75rem)] pointer-coarse:min-w-[max(44px,2.75rem)]',
          vertical ? 'pointer-coarse:-ml-[18px]' : 'pointer-coarse:-mt-[18px]',
        )}
      >
        <span
          class={cx(
            'border-border bg-surface text-text m-1 rounded border px-1 text-[10px] whitespace-nowrap tabular-nums shadow-sm',
            'invisible group-hover:visible group-focus-visible:visible pointer-coarse:visible',
          )}
        >
          {medida}
        </span>
      </span>
    </div>
  );
}
