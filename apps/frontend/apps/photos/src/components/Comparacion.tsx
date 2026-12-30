/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Comparar lo editado con la foto sin ajustes ni capas: entera (se cambia una por otra) o
 * con una cortina que se arrastra. En las dos se conservan la geometría y el retoque:
 * recortada contra sin recortar no se puede comparar nada.
 */
import type { JSX } from 'preact';
import { useEffect, useLayoutEffect, useRef, useState } from 'preact/hooks';
import { Icon, IconButton, usePointerDrag } from '@sytue/ui';
import { tieneCapas } from '../editor/motor.js';
import { sinCapas, type Receta } from '../editor/receta.js';
import type { T } from '../i18n/index.js';
import { andadoEn, cajaEnMesa } from '../lib/puntero.js';

type Modo = 'original' | 'cortina' | null;

export function useComparacion(receta: Receta, recortando: boolean) {
  const [elegido, setElegido] = useState<Modo>(null);
  const [posicion, setPosicion] = useState(50);
  // El marco del recorte y la cortina se arrastran en el mismo sitio.
  useEffect(() => {
    if (recortando) setElegido((m) => (m === 'cortina' ? null : m));
  }, [recortando]);
  const hayColor = tieneCapas(receta);
  const modo = hayColor ? elegido : null;
  return {
    modo,
    posicion,
    setPosicion,
    /** Sin ajustes ni capas las dos mitades serían la misma foto. */
    hayColor,
    recortando,
    /** La receta que enseña el lienzo. */
    vista: (r: Receta): Receta => (modo === 'original' ? sinCapas(r) : r),
    /** Encender una apaga la otra. */
    alternar: (m: Exclude<Modo, null>) => {
      if (!hayColor) return;
      if (m === 'cortina') setPosicion(50);
      setElegido(modo === m ? null : m);
    },
  };
}
export type ComparacionViva = ReturnType<typeof useComparacion>;

export function MandosDeComparar({ t, c }: { t: T; c: ComparacionViva }): JSX.Element {
  return (
    <>
      <IconButton
        label={t('editor.compare')}
        pressed={c.modo === 'original'}
        aria-keyshortcuts={'\\'}
        onClick={() => c.alternar('original')}
        disabled={!c.hayColor}
      >
        <Icon name="ojo" />
      </IconButton>
      <IconButton
        label={t('editor.split')}
        pressed={c.modo === 'cortina'}
        onClick={() => c.alternar('cortina')}
        disabled={!c.hayColor || c.recortando}
      >
        <Icon name="dosPaginas" />
      </IconButton>
    </>
  );
}

/** La mitad izquierda, sin color, sobre el lienzo, y el asa que mueve la línea. */
export function Cortina({
  t,
  c,
  fuente,
}: {
  t: T;
  c: ComparacionViva;
  /** La foto con su geometría y sin color. */
  fuente: HTMLCanvasElement | null;
}): JSX.Element | null {
  const lienzo = useRef<HTMLCanvasElement>(null);
  const puesta = c.modo === 'cortina' && fuente !== null;
  useLayoutEffect(() => {
    const copia = lienzo.current;
    if (!puesta || !copia || !fuente) return;
    copia.width = fuente.width;
    copia.height = fuente.height;
    copia.getContext('2d')?.drawImage(fuente, 0, 0);
  }, [puesta, fuente]);
  const poner = (v: number) => c.setPosicion(Math.round(Math.max(0, Math.min(100, v))));
  const arrastre = usePointerDrag<number>({
    onMove: ({ data, dxRaw, dyRaw }) => {
      const caja = lienzo.current && cajaEnMesa(lienzo.current);
      if (caja && caja.ancho > 0) poner(data + andadoEn(caja, dxRaw, dyRaw)[0] * 100);
    },
    onCancel: poner,
  });
  if (!puesta) return null;
  const { posicion } = c;
  return (
    <>
      <canvas
        ref={lienzo}
        aria-hidden="true"
        class="pointer-events-none absolute inset-0 h-full w-full"
        style={{ clipPath: `inset(0 ${100 - posicion}% 0 0)` }}
      />
      <div
        role="slider"
        tabIndex={0}
        aria-label={t('editor.splitHandle')}
        aria-orientation="horizontal"
        aria-valuemin={0}
        aria-valuemax={100}
        aria-valuenow={posicion}
        class="sytue-focus-ring absolute inset-y-0 grid w-[max(44px,2.75rem)] -translate-x-1/2 cursor-ew-resize touch-none place-items-center"
        style={{ left: `${posicion}%` }}
        onPointerDown={(e: PointerEvent) => arrastre.iniciarArrastre(e, posicion)}
        onPointerMove={arrastre.onPointerMove}
        onPointerUp={arrastre.onPointerUp}
        onPointerCancel={arrastre.onPointerCancel}
        onLostPointerCapture={arrastre.onLostPointerCapture}
        onKeyDown={(e) => {
          const nueva = {
            ArrowLeft: posicion - 5,
            ArrowDown: posicion - 5,
            ArrowRight: posicion + 5,
            ArrowUp: posicion + 5,
            Home: 0,
            End: 100,
          }[e.key];
          if (nueva === undefined) return;
          e.preventDefault();
          poner(nueva);
        }}
      >
        {/* Blanca con sombra: se ve sobre una foto clara y sobre una oscura. */}
        <span class="col-start-1 row-start-1 h-full w-0.5 bg-white shadow-[0_0_3px_rgba(0,0,0,0.7)]" />
        <span class="col-start-1 row-start-1 grid size-7 place-items-center rounded-full bg-white text-black shadow-[0_0_3px_rgba(0,0,0,0.7)]">
          <Icon name="swap" size={14} class="rotate-90" />
        </span>
      </div>
    </>
  );
}
