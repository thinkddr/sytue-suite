/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El recorte sobre el lienzo: el marco, sus asas y sus guías, y la línea de enderezar. Mover y
 * cambiar de tamaño es la misma cuenta con el puntero y con las flechas (`editor/marco.ts`).
 */
import type { CSSProperties, JSX, RefObject } from 'preact';
import { useEffect, useRef, useState } from 'preact/hooks';
import { cx, usePointerDrag } from '@sytue/ui';
import { GUIAS, lineasDeGuia, type Guia } from '../editor/guias.js';
import {
  conLado,
  DENTRO,
  encogida,
  ESQUINAS,
  FUERA,
  LADOS,
  moverMarco,
  type GestoDeMarco,
} from '../editor/marco.js';
import type { Rect } from '../editor/cuadriculas.js';
import { piezaDe } from '../editor/marcoDeImagen.js';
import type { Punto } from '../editor/pincelada.js';
import { conProporcion, type Lienzo, type Marco } from '../editor/proporcion.js';
import { cabeEnUnMarco, LANCZOS } from '../editor/lienzo.js';
import { enderezadaPor, esDeImprimir, PPP_DE_OFICIO, type Unidad } from '../editor/medidas.js';
import type { Cobertura, OrdenDeMarco } from '../editor/nucleo.js';
import type { Receta } from '../editor/receta.js';
import type { T } from '../i18n/index.js';
import { cajaEnMesa, enLaFoto } from '../lib/puntero.js';
import type { AyudasVivas } from './useAyudas.js';
import type { MarcoVivo } from './useMarco.js';

/** Donde la ayuda del panel explica cómo se maneja; el marco apunta a ella. */
export const ID_AYUDA_DEL_MARCO = 'editor-marco-ayuda';

const ENTERO: Marco = { x: 0, y: 0, w: 1, h: 1 };
/** Recortar por el marco entero no quita ni pone nada. */
const esEntero = (m: Marco) => [m.x, m.y, m.w - 1, m.h - 1].every((v) => Math.abs(v) <= 0.001);
/** Un toque sin arrastrar no es un marco. */
const esNada = (m: Marco) => m.w < 0.01 || m.h < 0.01;

interface Gesto {
  que: GestoDeMarco | 'dibujar';
  antes: Marco;
  origen: { x: number; y: number };
}

/** Lo que mide un marco de verdad, en píxeles. */
export interface Medida {
  ancho: number;
  alto: number;
}

/**
 * El recorte sobre `lienzo`. El marco se guarda en FRACCIONES del lienzo (0..1, o más si se le deja
 * salirse de la foto), que es lo que sobrevive a cualquier tamaño de pantalla.
 */
export function useRecorte(
  lienzo: RefObject<HTMLElement | null>,
  /** La foto con su geometría: sin ella no hay qué recortar. */
  fuente: HTMLCanvasElement | null,
  { mide, ppp: suyos, cambiar }: Pick<MarcoVivo, 'mide' | 'ppp' | 'cambiar'>,
  /** A qué se pega el marco; sin él, a nada. */
  iman?: Pick<AyudasVivas, 'punto' | 'entero' | 'hoja'>,
) {
  /** `null`: no se está recortando. */
  const [marco, setMarco] = useState<Marco | null>(null);
  // Lo que se elige se conserva entre recortes. La proporción fija: `null` es libre.
  const [elegida, setElegida] = useState<number | 'original' | null>(null);
  const [guia, setGuia] = useState<Guia>('tercios');
  const [fuera, setFuera] = useState(false);
  /** A cuántos píxeles se deja lo recortado; `null`, los que tenga. */
  const [medida, setMedida] = useState<Medida | null>(null);
  /** En qué se escriben las medidas. */
  const [unidad, setUnidad] = useState<Unidad>('px');
  // El marco que dejó la persona: probar proporciones parte siempre de él. Encajándolas una
  // dentro de otra, el marco encogía con cada botón.
  const base = useRef<Marco>(ENTERO);
  /** Cuánto se encoge la foto en su hueco: se vuelve a mirar al soltar, y no tirando. */
  const [encaje, setEncaje] = useState(encogida(ENTERO));
  const dejar = (m: Marco): Marco => {
    base.current = m;
    setEncaje(encogida(m));
    return m;
  };

  const forma = fuente ? fuente.width / fuente.height : null;
  const razonDe = (cual: typeof elegida) => (cual === 'original' ? forma : cual);
  const proporcion = medida ? medida.ancho / medida.alto : razonDe(elegida);
  const limites = fuera ? FUERA : DENTRO;
  const [ancho, alto] = mide;

  const medir = (): Lienzo => {
    const { ancho = 0, alto = 0 } = lienzo.current ? cajaEnMesa(lienzo.current) : {};
    return { ancho, alto };
  };
  const fraccion = (e: PointerEvent) => {
    const dentro = (v: number) => Math.min(limites[1], Math.max(limites[0], v));
    const [x, y] = enLaFoto(lienzo.current!, e);
    return { x: dentro(x), y: dentro(y) };
  };
  /** El mayor marco de esa proporción que cabe en la base, en su centro. */
  const encajado = (p: number | null): Marco => {
    const b = base.current;
    if (p === null || !fuente) return b;
    const de = { ancho: fuente.width, alto: fuente.height };
    const m = conProporcion(b, p, de, { x: b.x, y: b.y }, limites);
    return { ...m, x: b.x + (b.w - m.w) / 2, y: b.y + (b.h - m.h) / 2 };
  };
  // Girar la foto a medio recortar le cambia la forma, y el 1:1 dejaría de ser cuadrado.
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
        const { antes, que } = data;
        const va = (d: Punto) => moverMarco(antes, que, ...d, proporcion, medidas, limites);
        const d: Punto = [dxRaw / medidas.ancho, dyRaw / medidas.alto];
        const nuevo = va(iman ? pegado(iman, e, antes, que, va(d)) : d);
        siSigue(() => nuevo);
        return;
      }
      const { origen } = data;
      const p = esquina(e, fraccion(e));
      const bruto = {
        x: Math.min(origen.x, p.x),
        y: Math.min(origen.y, p.y),
        w: Math.abs(p.x - origen.x),
        h: Math.abs(p.y - origen.y),
      };
      siSigue(() =>
        proporcion === null ? bruto : conProporcion(bruto, proporcion, medidas, origen, limites),
      );
    },
    onEnd: ({ antes }) => siSigue((m) => dejar(esNada(m) ? antes : m)),
    onCancel: ({ antes }) => siSigue(() => antes),
  });

  /** Una de las esquinas del que se dibuja; con la forma fija, por donde vaya el puntero. */
  const esquina = (e: PointerEvent, p: Gesto['origen']): Gesto['origen'] => {
    if (proporcion !== null || !iman) return p;
    const [x, y] = iman.punto(e, [p.x, p.y]);
    return { x, y };
  };
  /** Lo que tiene que moverse para quedar pegado, si ya va por `m`. */
  const pegado = (
    i: NonNullable<typeof iman>,
    e: PointerEvent,
    antes: Marco,
    que: GestoDeMarco,
    m: Marco,
  ): Punto => {
    if (que === 'mover') {
      const [w, h] = i.hoja;
      const suya = [antes.x * w, antes.y * h, (antes.x + antes.w) * w, (antes.y + antes.h) * h];
      return i.entero(e, { caja: suya as unknown as Rect, claves: [] }, [
        m.x - antes.x,
        m.y - antes.y,
      ]);
    }
    /** El lado o la esquina de la que se tira, o la de enfrente. */
    const en = ({ x, y, w, h }: Marco, suya: boolean): Punto => [
      x + (que.includes('o') === suya ? 0 : w),
      y + (que.startsWith('n') === suya ? 0 : h),
    ];
    const [x, y] = i.punto(
      e,
      en(m, true),
      proporcion === null
        ? { ejes: [/[eo]/.test(que), /^[ns]/.test(que)] }
        : { recta: en(m, false) },
    );
    const [x0, y0] = en(antes, true);
    return [x - x0, y - y0];
  };

  const cancelar = () => setMarco(null);
  const enPixeles = (m: Marco): Medida => ({
    ancho: Math.max(1, Math.round(m.w * ancho)),
    alto: Math.max(1, Math.round(m.h * alto)),
  });
  const otraMedida =
    !!medida && !!marco && (medida.ancho !== ancho || medida.alto !== alto || !esEntero(marco));
  const queda = medida ?? (marco && enPixeles(marco));
  const cabe = !queda || cabeEnUnMarco(queda.ancho, queda.alto);
  const aplicable = marco !== null && (otraMedida || !esEntero(marco)) && !esNada(marco) && cabe;
  const ppp = suyos || PPP_DE_OFICIO;
  const aplicar = () => {
    if (!marco || !aplicable) return;
    const ordenes: OrdenDeMarco[] = [];
    if (!esEntero(marco)) {
      const [x, y] = [Math.round(marco.x * ancho), Math.round(marco.y * alto)];
      ordenes.push({ que: 'ventana', x, y, ...enPixeles(marco) });
    }
    if (medida) {
      // Escrita en centímetros, hay que decir además a cuántos puntos por pulgada se imprime.
      const suyo = esDeImprimir(unidad) ? ppp : 0;
      ordenes.push({ que: 'tamanyo', ...medida, modo: LANCZOS, ppp: suyo });
    }
    cambiar(ordenes);
    cancelar();
  };
  /** Cambia lo que manda en la forma del marco, y lo encaja. */
  const conForma = (p: number | null) => {
    if (marco) setMarco(encajado(p));
  };
  const elegirProporcion = (cual: typeof elegida) => {
    setElegida(cual);
    setMedida(null);
    conForma(razonDe(cual));
  };
  const ponerMedida = (cual: Medida | null) => {
    setMedida(cual);
    conForma(cual ? cual.ancho / cual.alto : razonDe(elegida));
  };
  const alLado = (m: Marco, lado: 'w' | 'h', px: number, p: number | null) =>
    conLado(m, lado, px, p, { ancho, alto }, limites);
  return {
    lienzo,
    /** Con la foto aún en camino no hay qué girar ni qué recortar. */
    hayFoto: fuente !== null,
    recortando: marco !== null,
    marco,
    entero: marco !== null && esEntero(marco),
    aplicable,
    cabe,
    proporcion,
    elegida: medida ? null : elegida,
    alternar: () => {
      dejar(ENTERO);
      setMarco(marco || !fuente ? null : encajado(proporcion));
    },
    cancelar,
    elegirProporcion,
    /** Lo ancho pasa a ser lo alto. */
    tumbar: () => {
      if (medida) ponerMedida({ ancho: medida.alto, alto: medida.ancho });
      else if (proporcion !== null) elegirProporcion(1 / proporcion);
      else if (marco) {
        const es = enPixeles(marco);
        setMarco(dejar(alLado(alLado(marco, 'w', es.alto, null), 'h', es.ancho, null)));
      }
    },
    guia,
    setGuia,
    otraGuia: () => setGuia(GUIAS[(GUIAS.indexOf(guia) + 1) % GUIAS.length]!),
    fuera,
    /** Con el marco suelto, la foto se ve más pequeña: hace falta sitio alrededor. */
    encaje: fuera && marco ? encaje : 1,
    dejarFuera: (si: boolean) => {
      setFuera(si);
      if (si || !marco) return;
      // Lo que asomaba se vuelve a meter.
      const [x, y] = [Math.max(0, marco.x), Math.max(0, marco.y)];
      const w = Math.min(1, marco.x + marco.w) - x;
      const h = Math.min(1, marco.y + marco.h) - y;
      dejar(w > 0 && h > 0 ? { x, y, w, h } : ENTERO);
      setMarco(encajado(proporcion));
    },
    /** Lo que mide la foto entera y lo que hay dentro del marco, en píxeles de la de verdad. */
    mide,
    dentro: marco ? enPixeles(marco) : null,
    ponerLado: (lado: 'w' | 'h', px: number) => {
      if (marco) setMarco(dejar(alLado(marco, lado, px, proporcion)));
    },
    unidad,
    setUnidad,
    ppp,
    medida,
    ponerMedida,
    /** El marco, justo alrededor de lo que hay seleccionado. */
    aLoSeleccionado: (coge: Cobertura) => {
      const p = piezaDe(coge, 1, 1);
      if (!marco || !p) return;
      setElegida(null);
      setMedida(null);
      setMarco(dejar({ x: p.cx - p.w / 2, y: p.cy - p.h / 2, w: p.w, h: p.h }));
    },
    aplicar,
    /** Con el foco en el marco: flechas, Mayús con flechas e Intro. Escape lo suelta fuera. */
    alTeclear: (e: KeyboardEvent) => {
      if (!marco) return;
      const dx = e.key === 'ArrowLeft' ? -0.01 : e.key === 'ArrowRight' ? 0.01 : 0;
      const dy = e.key === 'ArrowUp' ? -0.01 : e.key === 'ArrowDown' ? 0.01 : 0;
      if (dx !== 0 || dy !== 0) {
        e.preventDefault();
        const que = e.shiftKey ? 'se' : 'mover';
        setMarco(dejar(moverMarco(marco, que, dx, dy, proporcion, medir(), limites)));
      } else if (e.key === 'Enter') {
        e.preventDefault();
        aplicar();
      }
    },
    /** Los manejadores de lo que envuelve al lienzo. */
    gestos: {
      onPointerDown: (e: PointerEvent) => {
        if (!marco) return;
        const en = fraccion(e);
        const asa =
          e.target instanceof Element
            ? e.target.closest<HTMLElement>('[data-asa]')?.dataset.asa
            : undefined;
        const dentro =
          en.x >= marco.x &&
          en.x <= marco.x + marco.w &&
          en.y >= marco.y &&
          en.y <= marco.y + marco.h;
        const que = (asa ?? (dentro && !esEntero(marco) ? 'mover' : 'dibujar')) as Gesto['que'];
        gesto.iniciarArrastre(e, {
          que,
          antes: marco,
          origen: que === 'dibujar' ? esquina(e, en) : en,
        });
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

/**
 * Enderezar trazando una línea sobre algo que tendría que quedar recto. `alMedir` recibe los grados a
 * los que hay que dejar la foto.
 */
export function useNivel(
  lienzo: RefObject<HTMLElement | null>,
  receta: Receta,
  [ancho, alto]: MarcoVivo['mide'],
  alMedir: (grados: number) => void,
) {
  /** `null`: no se está trazando. Sin puntos, aún no se ha empezado. */
  const [linea, setLinea] = useState<readonly [number, number, number, number] | [] | null>(null);
  const hasta = (e: PointerEvent, de: { x: number; y: number }) => {
    return [de.x, de.y, ...enLaFoto(lienzo.current!, e)] as const;
  };
  const gesto = usePointerDrag<{ x: number; y: number }>({
    onMove: ({ data }, e) => setLinea(hasta(e, data)),
    onEnd: (data, e) => {
      const [x0, y0, x1, y1] = hasta(e, data);
      const [dx, dy] = [(x1 - x0) * ancho, (y1 - y0) * alto];
      // Un toque no dice hacia dónde: se sigue esperando la línea.
      if (Math.hypot(dx, dy) < 0.02 * Math.max(ancho, alto)) {
        setLinea([]);
        return;
      }
      setLinea(null);
      alMedir(Math.round(10 * enderezadaPor(receta, dx, dy)) / 10);
    },
    onCancel: () => setLinea([]),
  });
  return {
    linea,
    trazando: linea !== null,
    alternar: () => setLinea((l) => (l ? null : [])),
    soltar: () => setLinea(null),
    gestos: {
      onPointerDown: (e: PointerEvent) => {
        const [, , x, y] = hasta(e, { x: 0, y: 0 });
        gesto.iniciarArrastre(e, { x, y });
      },
      onPointerMove: gesto.onPointerMove,
      onPointerUp: gesto.onPointerUp,
      onPointerCancel: gesto.onPointerCancel,
      onLostPointerCapture: gesto.onLostPointerCapture,
    },
  };
}
export type NivelVivo = ReturnType<typeof useNivel>;

/** Blancas con sombra negra: se ven sobre una foto clara y sobre una oscura. */
function Lineas({
  lineas,
  ...resto
}: {
  /** Los puntos de cada una, en partes de la caja. */
  lineas: readonly (readonly (readonly [number, number])[])[];
  [dato: `data-${string}`]: string;
}): JSX.Element {
  const d = lineas
    .map((l) => l.map(([x, y], i) => `${i === 0 ? 'M' : 'L'}${x} ${y}`).join(''))
    .join('');
  return (
    <svg
      {...resto}
      aria-hidden="true"
      viewBox="0 0 1 1"
      preserveAspectRatio="none"
      class="pointer-events-none absolute inset-0 h-full w-full overflow-visible"
      fill="none"
    >
      <path d={d} vector-effect="non-scaling-stroke" stroke="rgba(0,0,0,0.35)" stroke-width="3" />
      <path d={d} vector-effect="non-scaling-stroke" stroke="rgba(255,255,255,0.75)" />
    </svg>
  );
}

/** Lo que va encima del lienzo: el marco del recorte, o la cuadrícula o la línea de enderezar. */
export function SobreElLienzo({
  t,
  recorte,
  nivel,
  cuadricula,
}: {
  t: T;
  recorte: RecorteVivo;
  nivel?: NivelVivo;
  cuadricula: boolean;
}): JSX.Element | null {
  if (nivel?.linea) {
    const [x0, y0, x1, y1] = nivel.linea;
    return x0 === undefined ? null : (
      <Lineas
        data-nivel=""
        lineas={[
          [
            [x0, y0!],
            [x1!, y1!],
          ],
        ]}
      />
    );
  }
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
  const { fuera, guia, dentro } = recorte;
  return (
    <>
      {/* La sombra se queda dentro de la foto, o de lo que alcanza el marco si puede salirse: sin
          recortarla oscurecía el panel entero. Es además lo que recoge el puntero ahí fuera. */}
      <div
        aria-hidden="true"
        class={cx(
          'absolute overflow-hidden',
          fuera ? '-inset-full' : 'pointer-events-none inset-0',
        )}
      >
        <div class={cx('absolute', fuera ? 'inset-1/3' : 'inset-0')}>
          <div
            class="absolute border-2 border-white shadow-[0_0_0_9999px_rgba(0,0,0,0.55)]"
            style={caja}
          >
            <Lineas data-guia={guia} lineas={lineasDeGuia(guia, dentro!.ancho, dentro!.alto)} />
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
