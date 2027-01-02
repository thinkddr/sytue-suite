/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Mirar la foto en una mesa: ampliar con la rueda, con dos dedos o con la lupa, recorrerla y girarla. No
 * toca la foto. Las cuentas son las de `lib/mirada.ts`.
 *
 * Con cualquier herramienta: la rueda amplía, y con Alt gira; el botón del medio, o la barra espaciadora
 * y arrastrar, la recorren.
 */
import type { RefObject } from 'preact';
import { useEffect, useLayoutEffect, useRef, useState } from 'preact/hooks';
import { usePointerDrag, useUltimo } from '@sytue/ui';
import type { Punto } from '../editor/pincelada.js';
import {
  ampliada,
  corrida,
  DE_ENTRADA,
  deCiento,
  deMesa,
  entera,
  girada,
  mirandoA,
  porCiento,
  type Hueco,
  type Mirada,
} from '../lib/mirada.js';

/** Hasta que se sabe lo que mide. */
const SIN_MEDIR: Hueco = { ancho: 1, alto: 1, sitio: [1, 1], escala: 1 };
/** Lo que se amplía con cada pulsación de un botón, y con cada toque de la lupa. */
export const DE_UNA_VEZ = 1.5;
const TOQUE = 2;
/** Lo que se anda antes de que un toque sea arrastrar, en píxeles. */
const SIN_QUERER = 3;

type Cambio = (v: Mirada, h: Hueco) => Mirada;
type Trozo = readonly [number, number, number, number];
type Gesto =
  | { que: 'correr'; de: Mirada }
  /** La lupa: arrastrar de lado amplía desde donde se pulsó, y con Mayús marca a qué acercarse. */
  | { que: 'lupa'; de: Mirada; en: Punto; marca: boolean; movido: boolean };

// En SSR (Astro `client:load`) no existe `window`: 1 hasta hidratar y medir la mesa.
const densidad = (): number => (typeof window === 'undefined' ? 1 : window.devicePixelRatio || 1);

/** ¿Es del mando que tiene el foco, y no de la mesa, la barra espaciadora? */
const esDeUnMando = (mesa: Element | null): boolean => {
  const a = document.activeElement;
  if (!a || a === document.body) return false;
  // Con el foco que deja el ratón en un botón, la barra es de la mesa; con el del teclado, suya.
  if (a.matches(':focus-visible')) return true;
  const dialogo = a.closest('[role="dialog"], [role="alertdialog"]');
  return a.closest('[role="menu"]') !== null || (dialogo !== null && !dialogo.contains(mesa));
};

export function useMirada({
  lado,
  forma,
  recta = false,
  lupa = false,
  espacio = false,
  alPellizcar,
}: {
  /** Lo que mide de ancho la foto de verdad, en píxeles. */
  lado: number;
  /** Con otra forma se empieza a mirar de nuevo. */
  forma: unknown;
  /** Mientras tanto, sin girar. */
  recta?: boolean;
  /** Se está ampliando con la herramienta. */
  lupa?: boolean;
  /** La barra espaciadora, que solo puede ser de una de las mesas. */
  espacio?: boolean;
  /** Un segundo dedo deshace lo que hubiera empezado el primero. */
  alPellizcar?: () => void;
}) {
  const escenario = useRef<HTMLDivElement>(null);
  const refHueco = useRef<HTMLDivElement>(null);
  const [suya, setSuya] = useState<Mirada>(DE_ENTRADA);
  const [hueco, setHueco] = useState<Hueco>(SIN_MEDIR);
  /** Lo que se marca con la lupa, en píxeles de la mesa. */
  const [marca, setMarca] = useState<Trozo | null>(null);
  const [conBarra, setConBarra] = useState(false);
  const vista = recta && suya.giro !== 0 ? { ...suya, giro: 0 } : suya;

  const medir = (): Hueco => {
    const [r, s] = [refHueco, { current: refHueco.current?.parentElement }].map((x) =>
      x.current?.getBoundingClientRect(),
    );
    return r && s && r.width > 0
      ? {
          ancho: r.width,
          alto: r.height,
          sitio: [s.width, s.height],
          escala: r.width / Math.max(1, lado),
        }
      : SIN_MEDIR;
  };
  const ultimo = useUltimo({ medir, recta });
  const [cambiar] = useState(() => (como: Cambio) => {
    const { medir: mide, recta: sinGiro } = ultimo.current;
    const h = mide();
    setSuya((v) => {
      if (!sinGiro) return como(v, h);
      return { ...como({ ...v, giro: 0 }, h), giro: v.giro };
    });
  });
  useLayoutEffect(() => {
    const el = refHueco.current;
    if (!el) return;
    const mirar = () => {
      const h = ultimo.current.medir();
      setHueco((x) => (JSON.stringify(x) === JSON.stringify(h) ? x : h));
    };
    mirar();
    const observador = new ResizeObserver(mirar);
    observador.observe(el);
    observador.observe(el.parentElement!);
    return () => observador.disconnect();
  }, [forma, lado, ultimo]);
  useEffect(() => cambiar((v, h) => entera(h, v.giro)), [forma, cambiar]);

  /** Un punto de la pantalla, en píxeles desde el centro del hueco. */
  const en = (x: number, y: number): Punto => {
    const r = refHueco.current!.getBoundingClientRect();
    return [x - r.left - r.width / 2, y - r.top - r.height / 2];
  };

  useLayoutEffect(() => {
    const el = escenario.current;
    // A mano y no con `onWheel`: Preact lo pone pasivo en algunos navegadores, y entonces
    // la página se desplaza por detrás.
    const rueda = (e: WheelEvent) => {
      if (!refHueco.current?.offsetWidth) return;
      e.preventDefault();
      const p = en(e.clientX, e.clientY);
      cambiar((v, h) =>
        e.altKey
          ? girada(v, h, v.giro + e.deltaY / 20, p)
          : ampliada(v, h, v.z * Math.exp(-e.deltaY / 400), p),
      );
    };
    el?.addEventListener('wheel', rueda, { passive: false });
    return () => el?.removeEventListener('wheel', rueda);
  }, [cambiar]);

  useEffect(() => {
    if (!espacio) return;
    const barra = (e: KeyboardEvent) => {
      if (e.code !== 'Space' || (e.type === 'keydown' && esDeUnMando(escenario.current))) return;
      // Ni baja la página ni pulsa el botón de la herramienta.
      e.preventDefault();
      setConBarra(e.type === 'keydown');
    };
    const soltarla = () => setConBarra(false);
    window.addEventListener('keydown', barra);
    window.addEventListener('keyup', barra);
    window.addEventListener('blur', soltarla);
    return () => {
      window.removeEventListener('keydown', barra);
      window.removeEventListener('keyup', barra);
      window.removeEventListener('blur', soltarla);
    };
  }, [espacio]);

  const trozo = (de: Punto, e: PointerEvent): Trozo => [...de, ...en(e.clientX, e.clientY)];
  const arrastre = usePointerDrag<Gesto>({
    botones: [0, 1],
    onMove: ({ data: g, dxRaw, dyRaw }, e) => {
      if (g.que === 'correr') {
        cambiar((v, h) => corrida({ ...g.de, giro: v.giro }, h, dxRaw, dyRaw));
        return;
      }
      g.movido ||= Math.hypot(dxRaw, dyRaw) >= SIN_QUERER;
      if (!g.movido) return;
      if (g.marca) setMarca(trozo(g.en, e));
      else cambiar((_, h) => ampliada(g.de, h, g.de.z * Math.exp(dxRaw / 150), g.en));
    },
    onEnd: (g, e) => {
      setMarca(null);
      if (g.que !== 'lupa') return;
      if (!g.movido) {
        cambiar((v, h) => ampliada(v, h, e.altKey ? v.z / TOQUE : v.z * TOQUE, g.en));
      } else if (g.marca) {
        const [x0, y0, x1, y1] = trozo(g.en, e);
        const mide = [Math.abs(x1 - x0), Math.abs(y1 - y0)] as const;
        cambiar((v, h) => {
          const k = Math.min(...mide.map((x, i) => h.sitio[i]! / Math.max(1, x)));
          return mirandoA(h, deMesa(v, h, [(x0 + x1) / 2, (y0 + y1) / 2]), v.z * k, v.giro);
        });
      }
    },
    onCancel: () => setMarca(null),
  });

  const dedos = useRef(new Map<number, Punto>());
  const pellizco = useRef<{ desde: Mirada; d: number; en: Punto } | null>(null);
  const entreDedos = (): { d: number; en: Punto } => {
    const [a, b] = [...dedos.current.values()] as [Punto, Punto];
    return {
      d: Math.max(1, Math.hypot(a[0] - b[0], a[1] - b[1])),
      en: en((a[0] + b[0]) / 2, (a[1] + b[1]) / 2),
    };
  };
  const soltar = (e: PointerEvent) => {
    dedos.current.delete(e.pointerId);
    // Con otros dos dedos distintos pegaría un salto.
    pellizco.current = null;
  };
  /** ¿Se sale de la mesa por algún lado? */
  const seSale = (): boolean => {
    const h = medir();
    const va = corrida(vista, h, 1e6, 1e6);
    return va.x > 0 || va.y > 0;
  };

  return {
    vista,
    hueco,
    cambiar,
    escenario: escenario as RefObject<HTMLDivElement>,
    refHueco: refHueco as RefObject<HTMLDivElement>,
    /** Con la barra pulsada, arrastrar la recorre. */
    paseando: conBarra,
    /** De esquina a esquina, en píxeles desde el centro del hueco. */
    marca,
    porCiento: porCiento(vista.z, hueco, densidad()),
    aCiento: (p: number) => cambiar((v, h) => ampliada(v, h, deCiento(p, h, densidad()))),
    /** Lo que ocupa cada píxel de la foto, en los de la pantalla. */
    alPixel: hueco.escala * vista.z,
    entera: () => cambiar((v, h) => entera(h, v.giro)),
    gestos: {
      onPointerDownCapture: (e: PointerEvent) => {
        if (e.pointerType !== 'touch') {
          if (e.button !== 1 && (e.button !== 0 || !conBarra)) return;
          // El botón del medio, además, desplazaría la página.
          e.preventDefault();
          e.stopPropagation();
          arrastre.iniciarArrastre(e, { que: 'correr', de: vista });
          return;
        }
        dedos.current.set(e.pointerId, [e.clientX, e.clientY]);
        if (dedos.current.size === 1) return;
        // El tercero tampoco dibuja.
        e.stopPropagation();
        if (dedos.current.size > 2) return;
        pellizco.current = { desde: vista, ...entreDedos() };
        // Lo que llevaba el primero se queda ahí.
        arrastre.cancelarArrastre();
        alPellizcar?.();
      },
      onPointerMoveCapture: (e: PointerEvent) => {
        if (!dedos.current.has(e.pointerId)) return;
        dedos.current.set(e.pointerId, [e.clientX, e.clientY]);
        const p = pellizco.current;
        if (!p || dedos.current.size !== 2) return;
        const { d, en: a } = entreDedos();
        cambiar((v, h) =>
          corrida(
            ampliada({ ...p.desde, giro: v.giro }, h, (p.desde.z * d) / p.d, p.en),
            h,
            a[0] - p.en[0],
            a[1] - p.en[1],
          ),
        );
        e.stopPropagation();
      },
      onPointerUpCapture: soltar,
      onPointerCancelCapture: soltar,
      onPointerDown: (e: PointerEvent) => {
        // Los mandos de encima (el zoom, las asas) son suyos.
        if (e.target instanceof Element && e.target.closest('button, [data-tarjeta]')) return;
        if (e.defaultPrevented || (e.pointerType === 'mouse' && e.button !== 0)) return;
        if (lupa) {
          const g = {
            que: 'lupa',
            de: vista,
            en: en(e.clientX, e.clientY),
            movido: false,
          } as const;
          arrastre.iniciarArrastre(e, { ...g, marca: e.shiftKey });
        } else if (seSale()) arrastre.iniciarArrastre(e, { que: 'correr', de: vista });
      },
      onPointerMove: arrastre.onPointerMove,
      onPointerUp: arrastre.onPointerUp,
      onPointerCancel: arrastre.onPointerCancel,
      onLostPointerCapture: arrastre.onLostPointerCapture,
    },
  };
}
export type MiradaViva = ReturnType<typeof useMirada>;
