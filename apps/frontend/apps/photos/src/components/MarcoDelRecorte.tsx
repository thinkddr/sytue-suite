/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El recorte sobre el lienzo: el marco, sus asas y los tercios. Mover y cambiar de tamaño
 * es la misma cuenta con el puntero y con las flechas (`editor/marco.ts`).
 */
import type { CSSProperties, JSX, RefObject } from 'preact';
import { useEffect, useRef, useState } from 'preact/hooks';
import { cx, usePointerDrag } from '@sytue/ui';
import { ESQUINAS, LADOS, moverMarco, type GestoDeMarco } from '../editor/marco.js';
import { conProporcion, type Lienzo, type Marco } from '../editor/proporcion.js';
import type { Receta } from '../editor/receta.js';
import type { T } from '../i18n/index.js';

/** Donde la ayuda del panel explica cómo se maneja; el marco apunta a ella. */
export const ID_AYUDA_DEL_MARCO = 'editor-marco-ayuda';

const ENTERO: Marco = { x: 0, y: 0, w: 1, h: 1 };
/** Recortar por el marco entero no quita nada. */
const esEntero = (m: Marco) => m.w >= 0.999 && m.h >= 0.999;
/** Un toque sin arrastrar no es un marco. */
const esNada = (m: Marco) => m.w < 0.01 || m.h < 0.01;

interface Gesto {
  que: GestoDeMarco | 'dibujar';
  antes: Marco;
  origen: { x: number; y: number };
}

/**
 * El recorte sobre `lienzo`. El marco se guarda en FRACCIONES del lienzo (0..1), que es lo
 * que la receta espera y lo que sobrevive a cualquier tamaño de pantalla.
 */
export function useRecorte(
  lienzo: RefObject<HTMLElement | null>,
  /** La foto con su geometría: sin ella no hay qué recortar. */
  fuente: HTMLCanvasElement | null,
  cambiar: (como: (r: Receta) => Receta) => void,
) {
  /** `null`: no se está recortando. */
  const [marco, setMarco] = useState<Marco | null>(null);
  // Proporción fija del recorte (null = libre). Se conserva entre recortes.
  const [proporcion, setProporcion] = useState<number | null>(null);
  // El marco que dejó la persona: probar proporciones parte siempre de él. Encajándolas una
  // dentro de otra, el marco encogía con cada botón.
  const base = useRef<Marco>(ENTERO);

  const medir = (): Lienzo => {
    const r = lienzo.current?.getBoundingClientRect();
    return { ancho: r?.width ?? 0, alto: r?.height ?? 0 };
  };
  const fraccion = (e: PointerEvent) => {
    const r = lienzo.current!.getBoundingClientRect();
    return {
      x: Math.min(1, Math.max(0, (e.clientX - r.left) / r.width)),
      y: Math.min(1, Math.max(0, (e.clientY - r.top) / r.height)),
    };
  };
  /** El mayor marco de esa proporción que cabe en la base, en su centro. */
  const encajado = (p: number | null): Marco => {
    const b = base.current;
    if (p === null || !fuente) return b;
    const m = conProporcion(b, p, { ancho: fuente.width, alto: fuente.height }, { x: b.x, y: b.y });
    return { ...m, x: b.x + (b.w - m.w) / 2, y: b.y + (b.h - m.h) / 2 };
  };
  // Girar la foto a medio recortar le cambia la forma, y el 1:1 dejaría de ser cuadrado.
  const forma = fuente ? fuente.width / fuente.height : null;
  useEffect(() => {
    setMarco((m) => (m === null || forma === null ? null : encajado(proporcion)));
    // eslint-disable-next-line react-hooks/exhaustive-deps -- solo al cambiar de forma
  }, [forma]);

  /** Escape puede soltar el recorte con el dedo aún puesto: el gesto ya no lo devuelve. */
  const siSigue = (nuevo: (m: Marco) => Marco) => setMarco((m) => (m === null ? null : nuevo(m)));
  const gesto = usePointerDrag<Gesto>({
    onMove: ({ data, dxRaw, dyRaw }, e) => {
      const medidas = medir();
      if (data.que !== 'dibujar') {
        const { ancho, alto } = medidas;
        const { antes, que } = data;
        siSigue(() => moverMarco(antes, que, dxRaw / ancho, dyRaw / alto, proporcion, medidas));
        return;
      }
      const p = fraccion(e);
      const { origen } = data;
      const bruto = {
        x: Math.min(origen.x, p.x),
        y: Math.min(origen.y, p.y),
        w: Math.abs(p.x - origen.x),
        h: Math.abs(p.y - origen.y),
      };
      siSigue(() =>
        proporcion === null ? bruto : conProporcion(bruto, proporcion, medidas, origen),
      );
    },
    onEnd: ({ antes }) =>
      siSigue((m) => {
        base.current = esNada(m) ? antes : m;
        return base.current;
      }),
    onCancel: ({ antes }) => siSigue(() => antes),
  });

  const cancelar = () => setMarco(null);
  const aplicable = marco !== null && !esEntero(marco) && !esNada(marco);
  const aplicar = () => {
    if (!marco || !aplicable) return;
    const params = { x: marco.x, y: marco.y, ancho: marco.w, alto: marco.h };
    cambiar((r) => ({ ...r, pasos: [...r.pasos, { tipo: 'recorte', params }] }));
    cancelar();
  };
  return {
    lienzo,
    /** Con la foto aún en camino no hay qué girar ni qué recortar. */
    hayFoto: fuente !== null,
    recortando: marco !== null,
    marco,
    entero: marco !== null && esEntero(marco),
    aplicable,
    proporcion,
    alternar: () => {
      base.current = ENTERO;
      setMarco(marco || !fuente ? null : encajado(proporcion));
    },
    cancelar,
    elegirProporcion: (p: number | null) => {
      setProporcion(p);
      if (marco) setMarco(encajado(p));
    },
    aplicar,
    /** Con el foco en el marco: flechas, Mayús con flechas e Intro. Escape lo suelta fuera. */
    alTeclear: (e: KeyboardEvent) => {
      if (!marco) return;
      const dx = e.key === 'ArrowLeft' ? -0.01 : e.key === 'ArrowRight' ? 0.01 : 0;
      const dy = e.key === 'ArrowUp' ? -0.01 : e.key === 'ArrowDown' ? 0.01 : 0;
      if (dx !== 0 || dy !== 0) {
        e.preventDefault();
        base.current = moverMarco(marco, e.shiftKey ? 'se' : 'mover', dx, dy, proporcion, medir());
        setMarco(base.current);
      } else if (e.key === 'Enter') {
        e.preventDefault();
        aplicar();
      }
    },
    /** Los manejadores de lo que envuelve al lienzo. */
    gestos: {
      onPointerDown: (e: PointerEvent) => {
        if (!marco) return;
        const origen = fraccion(e);
        const asa =
          e.target instanceof Element
            ? e.target.closest<HTMLElement>('[data-asa]')?.dataset.asa
            : undefined;
        const dentro =
          origen.x >= marco.x &&
          origen.x <= marco.x + marco.w &&
          origen.y >= marco.y &&
          origen.y <= marco.y + marco.h;
        const que = (asa ?? (dentro && !esEntero(marco) ? 'mover' : 'dibujar')) as Gesto['que'];
        gesto.iniciarArrastre(e, { que, antes: marco, origen });
      },
      onPointerMove: gesto.onPointerMove,
      onPointerUp: gesto.onPointerUp,
      onPointerCancel: gesto.onPointerCancel,
      onLostPointerCapture: gesto.onLostPointerCapture,
    },
  };
}
export type RecorteVivo = ReturnType<typeof useRecorte>;

const CURSOR: Record<Exclude<GestoDeMarco, 'mover'>, string> = {
  n: 'cursor-ns-resize',
  s: 'cursor-ns-resize',
  e: 'cursor-ew-resize',
  o: 'cursor-ew-resize',
  no: 'cursor-nwse-resize',
  se: 'cursor-nwse-resize',
  ne: 'cursor-nesw-resize',
  so: 'cursor-nesw-resize',
};
const sitio = (asa: string): CSSProperties => ({
  left: asa.includes('o') ? '0%' : asa.includes('e') ? '100%' : '50%',
  top: asa.startsWith('n') ? '0%' : asa.startsWith('s') ? '100%' : '50%',
});

/** Lo que va encima del lienzo: el marco del recorte o la cuadrícula de enderezar. */
export function SobreElLienzo({
  t,
  recorte,
  cuadricula,
}: {
  t: T;
  recorte: RecorteVivo;
  cuadricula: boolean;
}): JSX.Element | null {
  if (recorte.marco) return <MarcoDelRecorte t={t} recorte={recorte} marco={recorte.marco} />;
  if (!cuadricula) return null;
  // Blanca con sombra negra: se ve sobre una foto clara y sobre una oscura.
  return (
    <div
      aria-hidden="true"
      data-cuadricula=""
      class="pointer-events-none absolute inset-0 grid grid-cols-6 grid-rows-6 overflow-hidden"
    >
      {Array.from({ length: 36 }, (_, i) => (
        <span
          key={i}
          class="border-r border-b border-white/60 shadow-[1px_1px_0_rgba(0,0,0,0.35)]"
        />
      ))}
    </div>
  );
}

function MarcoDelRecorte({
  t,
  recorte,
  marco,
}: {
  t: T;
  recorte: RecorteVivo;
  marco: Marco;
}): JSX.Element {
  const suyo = useRef<HTMLDivElement>(null);
  // Al entrar, el foco va al marco para que las flechas lo muevan; al salir vuelve a donde
  // estaba, si no se ha ido ya a otro sitio.
  useEffect(() => {
    const el = suyo.current;
    const antes = document.activeElement;
    el?.focus({ preventScroll: true });
    return () => {
      const ahora = document.activeElement;
      if (antes instanceof HTMLElement && (!ahora || ahora === document.body || ahora === el))
        antes.focus({ preventScroll: true });
    };
  }, []);
  const caja = {
    left: `${marco.x * 100}%`,
    top: `${marco.y * 100}%`,
    width: `${marco.w * 100}%`,
    height: `${marco.h * 100}%`,
  };
  // Con proporción fija solo valen las esquinas: un lado suelto la rompería.
  const asas = recorte.proporcion === null ? [...LADOS, ...ESQUINAS] : ESQUINAS;
  return (
    <>
      {/* La sombra se queda dentro de la foto: sin recortarla oscurecía el panel entero. */}
      <div aria-hidden="true" class="pointer-events-none absolute inset-0 overflow-hidden">
        <div
          class="absolute border-2 border-white shadow-[0_0_0_9999px_rgba(0,0,0,0.55)]"
          style={caja}
        >
          <div data-tercios="" class="absolute inset-0 grid grid-cols-3 grid-rows-3">
            {Array.from({ length: 9 }, (_, i) => (
              <span
                key={i}
                class={cx(
                  'border-white/60 shadow-[1px_1px_0_rgba(0,0,0,0.35)]',
                  i % 3 < 2 && 'border-r',
                  i < 6 && 'border-b',
                )}
              />
            ))}
          </div>
        </div>
      </div>
      {/* oxlint-disable-next-line jsx-a11y/no-noninteractive-element-interactions -- es un mando propio: se mueve con las flechas, y la ayuda del panel lo dice */}
      <div
        ref={suyo}
        role="group"
        // oxlint-disable-next-line jsx-a11y/no-noninteractive-tabindex -- sin foco no habría forma de moverlo con el teclado
        tabIndex={0}
        aria-label={t('editor.cropFrame')}
        aria-describedby={ID_AYUDA_DEL_MARCO}
        onKeyDown={recorte.alTeclear}
        class={cx('sytue-focus-ring absolute', !recorte.entero && 'cursor-move')}
        style={caja}
      >
        {asas.map((asa) => (
          <span
            key={asa}
            data-asa={asa}
            class={cx(
              'absolute grid size-6 -translate-x-1/2 -translate-y-1/2 place-items-center pointer-coarse:size-[max(44px,2.75rem)]',
              CURSOR[asa],
            )}
            style={sitio(asa)}
          >
            <span class="size-2.5 rounded-full bg-white shadow-[0_0_2px_rgba(0,0,0,0.8)]" />
          </span>
        ))}
      </div>
    </>
  );
}
